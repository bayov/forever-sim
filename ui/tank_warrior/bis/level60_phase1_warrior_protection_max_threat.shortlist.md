# Shortlist: warrior_protection_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `88e93c786d5ec4179a32`, in 6m26s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 50.1% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 50.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 2.6812, Crit 2.3029, Dodge 2.0221, Parry 1.4866, MeleeHaste 1.0994, Hit 0.5889
- below 8% hit: Hit 6.7523, Crit 4.1889, Expertise 3.6552, Parry 2.2153, MeleeHaste 2.0186, Dodge 1.8531
- above 8% hit: Expertise 1.9760, Crit 1.9239, Dodge 1.6097, Parry 1.4491, MeleeHaste 1.1436, Block 0.3452
- below 440 Defense: Expertise 4.6991, Crit 3.4772, MeleeHaste 2.2694, Parry 1.6777, Dodge 1.6746, Hit 0.6442
- above 440 Defense: Expertise 4.1571, Crit 3.2881, Parry 1.7091, MeleeHaste 1.3634, Dodge 1.2245, Hit 0.4536
- below uncrushable: Expertise 2.8376, Crit 2.7121, MeleeHaste 2.1583, Dodge 2.0773, Parry 1.8303, Block 0.5650
- above uncrushable: Crit 3.4454, Expertise 3.3075, MeleeHaste 1.9756, Dodge 1.7427, Parry 1.6196, Agility 0.3493

## head (41 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 13.8 |  |  |  | 13.8 | 31.9 | 12.8 | 15.9 | 14.4 | 15.6 | 16.2 | top, current |  |
| 2 | Hood of Fractured Halls (278972) | 15.0 |  |  |  | 15.0 | 27.6 | 14.0 | 13.9 | 13.5 | 16.5 | 15.6 | top |  |
| 3 | Helm of Glory (280904) | 17.7 |  |  | 3.4 | 21.1 | 27.3 | 21.2 | 23.2 | 20.6 | 24.6 | 23.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 20.8 |  |  |  | 20.8 | 27.0 | 19.2 | 23.6 | 22.7 | 23.7 | 24.5 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 16.5 |  |  |  | 16.5 | 26.3 | 15.3 | 14.0 | 13.9 | 18.9 | 17.8 | top |  |
| 6 | Greathelm of the Colossus (278258) | 15.3 |  |  |  | 15.3 | 24.9 | 15.4 | 15.1 | 13.3 | 17.1 | 15.7 | top |  |
| 7 | Greathelm of Glory (280910) | 19.1 |  |  | 1.3 | 20.4 | 24.4 | 19.6 | 22.7 | 18.8 | 23.1 | 22.1 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Mask of Festering Madness (278237) | 14.8 |  |  |  | 14.8 | 23.8 | 13.7 | 13.0 | 12.8 | 16.6 | 15.8 | top |  |
| 9 | Helm of the Executioner (22411) | 11.7 |  |  |  | 11.7 | 23.4 | 11.6 | 11.3 | 9.7 | 12.9 | 11.7 | top, guide |  |
| 10 | Helm of the Unbreakable (278315) | 18.6 |  |  |  | 18.6 | 22.7 | 17.7 | 21.2 | 17.7 | 21.1 | 20.3 | top |  |
| 11 | Mask of the Unforgiven (13404) | 7.8 |  |  |  | 7.8 | 22.4 | 6.6 | 9.0 | 7.1 | 8.2 | 8.5 | top, guide |  |
| 12 | Stalwart Helm (250599) | 8.2 |  |  |  | 8.2 | 22.3 | 7.9 | 7.8 | 6.7 | 9.1 | 8.2 | top |  |
| 13 | Crown of Heroism (226860) | 15.1 |  |  | 1.3 | 16.4 | 21.1 | 16.4 | 17.1 | 15.3 | 18.6 | 18.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Helm of Wrath (16963) | 17.8 |  |  |  | 17.8 | 20.7 | 18.0 | 17.3 | 13.3 | 20.5 | 18.7 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 15 | Outlaw's Collar (279253) | 16.0 |  |  |  | 16.0 | 20.4 | 14.9 | 16.1 | 15.5 | 18.4 | 18.6 | top, guide |  |
| 16 | Helm of the Empty Vessel (278432) | 15.6 |  |  |  | 15.6 | 19.5 | 15.1 | 17.4 | 15.4 | 17.6 | 16.9 | top |  |
| 17 | Crown of the Blackmaw (278960) | 14.7 |  |  |  | 14.7 | 19.4 | 14.7 | 15.4 | 13.8 | 17.0 | 16.4 | top |  |
| 18 | Starsong Circlet (278457) | 6.3 |  |  |  | 6.3 | 18.6 | 5.6 | 6.1 | 4.7 | 5.8 | 5.2 | top |  |
| 19 | Faceguard of Heroism (226869) | 14.7 |  |  | 1.3 | 16.0 | 18.6 | 16.2 | 15.8 | 12.9 | 18.2 | 16.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Helm of Valor (16731) | 14.1 |  |  | 1.2 | 15.3 | 17.9 | 15.3 | 14.2 | 13.0 | 17.4 | 16.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Roostkeeper's Visage (278273) | 14.7 |  |  |  | 14.7 | 17.5 | 14.0 | 17.0 | 13.7 | 16.3 | 15.8 | top |  |
| 23 | Dinofrill Casque (280019) | 13.8 |  |  |  | 13.8 | 17.3 | 13.1 | 13.4 | 12.8 | 16.1 | 15.8 | top |  |
| 24 | Mask of the Dreadmother (278936) | 15.1 |  |  |  | 15.1 | 17.0 | 14.6 | 14.5 | 12.5 | 17.2 | 16.2 | top |  |
| 25 | Helm of Narv (2245) | 14.7 |  |  |  | 14.7 | 16.9 | 14.3 | 13.2 | 12.6 | 16.8 | 15.6 | top |  |
| 27 | Howling Peak Helm (279515) | 14.0 |  |  |  | 14.0 | 15.8 | 13.4 | 11.8 | 11.8 | 16.5 | 15.5 | top |  |
| 28 | Warbear Helm (252485) | 13.8 |  |  |  | 13.8 | 16.0 | 13.5 | 12.9 | 12.1 | 15.4 | 14.5 | top |  |
| 35 | Lightforge Helm (16727) | 12.2 |  |  | 0.5 | 12.7 | 15.1 | 12.8 | 11.7 | 10.8 | 14.7 | 13.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Beaststalker's Cap (16677) | 11.7 |  |  | 1.0 | 12.8 | 14.3 | 12.3 | 11.0 | 10.8 | 14.8 | 13.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Savage Gladiator Helm (11729) | 11.4 |  |  | 1.3 | 12.7 | 14.6 | 12.5 | 11.6 | 11.0 | 14.4 | 13.4 | set partner |  |
| 44 | Enchanted Thorium Helm (12620) | 12.2 |  |  |  | 12.2 | 14.2 | 12.3 | 11.8 | 9.3 | 14.1 | 12.9 | guide |  |
| 46 | Shadowcraft Cap (16707) | 11.4 |  |  | 1.0 | 12.4 | 13.9 | 12.0 | 11.0 | 10.9 | 14.1 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Imperial Plate Helm (12427) | 9.7 |  |  | 1.4 | 11.1 | 13.3 | 11.4 | 10.8 | 9.7 | 12.6 | 11.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 86 | Defias Enforcer's Mask (287019) | 9.1 |  |  |  | 9.1 | 11.3 | 8.4 | 11.0 | 9.9 | 9.8 | 9.7 | guide: set not in the sim |  |
| 137 | Coif of Elements (16667) | 5.8 |  |  | 0.5 | 6.3 | 7.6 | 6.5 | 6.0 | 5.2 | 7.2 | 6.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Wildheart Cowl (16720) | 3.8 |  |  | 1.0 | 4.9 | 5.7 | 4.9 | 4.7 | 4.3 | 5.3 | 5.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dreadmist Mask (16698) | 3.0 |  |  | 0.5 | 3.4 | 4.0 | 3.4 | 3.3 | 2.8 | 3.7 | 3.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Crown (16693) | 2.7 |  |  | 0.5 | 3.1 | 3.6 | 3.1 | 3.0 | 2.5 | 3.4 | 3.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Magister's Crown (16686) | 2.2 |  |  | 0.5 | 2.6 | 3.1 | 2.7 | 2.5 | 2.1 | 2.9 | 2.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | The Postmaster's Band (13390) | 2.2 |  |  | 0.2 | 2.3 | 2.7 | 2.4 | 2.2 | 1.8 | 2.6 | 2.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 0.6 |  |  |  | 0.6 | 0.7 | 0.6 | 0.5 | 0.4 | 0.7 | 0.6 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 6.3 |  |  |  | 6.3 | 16.6 | 5.4 | 5.6 | 5.3 | 6.6 | 6.3 | top |  |
| 2 | Locket of Forbidden Love (279498) | 10.7 |  |  |  | 10.7 | 14.9 | 9.1 | 13.8 | 13.0 | 12.1 | 13.4 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 6.2 |  |  |  | 6.2 | 14.5 | 5.3 | 7.2 | 6.6 | 7.0 | 7.6 | top |  |
| 4 | Skywarden Pendant (278298) | 6.6 |  |  |  | 6.6 | 14.1 | 5.7 | 6.4 | 6.4 | 7.3 | 7.4 | top |  |
| 5 | Gorget of Remorse (278475) | 8.3 |  |  |  | 8.3 | 13.6 | 7.5 | 10.9 | 9.6 | 8.7 | 8.9 | top, current |  |
| 6 | Horn of Ve'han (275736) | 3.2 |  |  |  | 3.2 | 11.4 | 2.7 | 3.4 | 2.2 | 3.1 | 2.9 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 8.1 |  |  |  | 8.1 | 9.9 | 7.4 | 10.5 | 8.7 | 8.8 | 8.9 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 9.0 |  |  |  | 9.0 | 10.0 | 8.5 | 7.9 | 8.2 | 10.3 | 9.9 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 3.4 |  |  |  | 3.4 | 10.1 | 3.1 | 3.6 | 3.3 | 3.3 | 3.1 | top, guide |  |
| 10 | Star of Mystaria (12103) | 1.9 |  |  |  | 1.9 | 10.1 | 1.4 | 1.9 | 1.4 | 1.5 | 1.4 | top |  |
| 11 | Pendant of Celerity (22340) | 3.6 |  |  |  | 3.6 | 9.9 | 3.0 | 3.0 | 3.2 | 3.9 | 3.8 | top, guide |  |
| 12 | Riptide Pendant (278933) | 6.8 |  |  |  | 6.8 | 9.7 | 6.5 | 8.3 | 7.6 | 7.5 | 8.0 | top |  |
| 13 | Eskhandar's Collar (18205) | 5.8 |  |  | 1.0 | 6.7 | 9.3 | 6.3 | 8.0 | 7.5 | 7.3 | 7.8 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 2.6 |  |  |  | 2.6 | 9.1 | 2.3 | 2.6 | 2.1 | 2.4 | 2.2 | top |  |
| 15 | Sentimental Locket (276740) | 2.3 |  |  |  | 2.3 | 8.7 | 2.1 | 2.5 | 1.7 | 2.1 | 2.1 | top |  |
| 16 | Nacreous Shell Necklace (22403) | 1.7 |  |  |  | 1.7 | 8.0 | 1.4 | 1.7 | 1.3 | 1.4 | 1.3 | top |  |
| 17 | Oath of Elune (278538) | 7.1 |  |  |  | 7.1 | 7.6 | 6.6 | 7.0 | 5.3 | 7.6 | 6.9 | top |  |
| 18 | King's Covenant (278495) | 0.6 |  |  |  | 0.6 | 7.4 | 0.3 | 0.7 | 0.5 | 0.3 | 0.3 | top |  |
| 19 | Seed of Unreason (278271) | 4.9 |  |  |  | 4.9 | 7.4 | 4.5 | 6.3 | 6.3 | 5.4 | 6.1 | top |  |
| 20 | Whisperchain Amulet (278453) | 4.9 |  |  |  | 4.9 | 7.1 | 4.6 | 6.1 | 4.9 | 5.4 | 6.0 | top |  |
| 21 | Shockseed Amulet (278546) | 4.6 |  |  |  | 4.6 | 7.0 | 4.1 | 5.7 | 5.0 | 4.8 | 5.3 | top |  |
| 22 | Artifact Seeker's Pendant (277202) | 6.1 |  |  |  | 6.1 | 7.0 | 5.9 | 5.8 | 5.5 | 6.8 | 6.5 | top |  |
| 23 | Scout's Medallion (19534) | 6.1 |  |  |  | 6.1 | 6.6 | 5.6 | 5.1 | 5.3 | 7.0 | 6.7 | top |  |
| 24 | Evil Eye Pendant (18381) | 5.8 |  |  |  | 5.8 | 5.9 | 5.2 | 5.0 | 4.6 | 6.9 | 6.8 | top |  |
| 25 | Mark of Fordring (15411) | 4.2 |  |  |  | 4.2 | 6.5 | 3.8 | 5.5 | 5.4 | 4.7 | 5.4 | top, guide |  |
| 26 | Talisman of Evasion (13177) | 5.5 |  |  |  | 5.5 | 5.3 | 4.7 | 4.8 | 3.8 | 6.3 | 5.9 | top |  |
| 27 | Woven Ivy Necklace (19159) | 5.3 |  |  |  | 5.3 | 6.0 | 5.1 | 4.8 | 4.8 | 6.0 | 5.7 | top |  |
| 28 | Prismatic Pendant of the Tiger (12048, suffix 697) | 5.0 |  |  |  | 5.0 | 5.7 | 4.8 | 4.5 | 4.8 | 5.8 | 5.6 | top |  |
| 29 | Conqueror's Medallion (12059) | 4.9 |  |  |  | 4.9 | 5.7 | 4.8 | 4.8 | 4.5 | 5.4 | 5.2 | top |  |
| 30 | Scout's Medallion (19535) | 4.9 |  |  |  | 4.9 | 5.3 | 4.5 | 4.1 | 4.2 | 5.6 | 5.4 | top |  |
| 31 | Emberfury Talisman (12929) | 3.5 |  |  |  | 3.5 | 5.6 | 3.1 | 4.8 | 4.3 | 4.1 | 4.8 | top |  |
| 32 | Sunprism Pendant (20649) | 4.7 |  |  |  | 4.7 | 5.1 | 4.4 | 3.9 | 4.1 | 5.4 | 5.2 | top |  |
| 34 | Granite Necklace of the Tiger (12036, suffix 696) | 4.7 |  |  |  | 4.7 | 5.3 | 4.5 | 4.3 | 4.6 | 5.4 | 5.3 | top |  |
| 44 | Will of the Martyr (17044) | 3.7 |  |  |  | 3.7 | 4.5 | 3.7 | 3.9 | 3.7 | 3.9 | 3.7 | guide |  |
| 54 | Medallion of Grand Marshal Morris (13091) | 2.9 |  |  |  | 2.9 | 2.8 | 2.6 | 3.1 | 1.6 | 3.4 | 3.2 | guide |  |
| 72 | Lei of Lilies (1315) | 1.6 |  |  |  | 1.6 | 1.8 | 1.6 | 1.5 | 1.2 | 1.6 | 1.5 | unvalued: unmodelled use |  |

## shoulder (42 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of Shattered Summits (278915) | 13.4 |  |  |  | 13.4 | 25.3 | 12.9 | 14.8 | 13.6 | 15.4 | 15.5 | top |  |
| 2 | Shoulders of Glory (280903) | 18.1 |  |  | 3.4 | 21.5 | 25.3 | 20.8 | 22.2 | 20.8 | 24.2 | 23.3 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Thundercrest Pauldrons (278297) | 19.8 |  |  |  | 19.8 | 23.7 | 19.0 | 21.2 | 18.6 | 22.8 | 22.0 | top |  |
| 4 | Shoulders of Glory (273946) | 15.8 |  |  | 3.4 | 19.2 | 22.6 | 18.6 | 20.0 | 18.7 | 21.5 | 20.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Pit Lord Pauldrons (278613) | 17.3 |  |  |  | 17.3 | 21.4 | 16.4 | 20.3 | 17.1 | 19.8 | 19.3 | top |  |
| 6 | Pauldrons of Glory (280909) | 16.3 |  |  | 1.3 | 17.6 | 21.1 | 16.9 | 19.6 | 16.5 | 19.9 | 19.1 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Defiler's Plate Spaulders (20212) | 16.2 |  |  | 1.1 | 17.3 | 20.1 | 17.1 | 15.7 | 15.0 | 19.9 | 18.6 | top |  |
| 8 | Spaulders of the King's Hunt (278410) | 11.6 |  |  |  | 11.6 | 19.9 | 10.9 | 10.0 | 9.6 | 13.3 | 12.4 | top |  |
| 9 | Drake Root Pauldrons (278394) | 15.9 |  |  |  | 15.9 | 18.8 | 15.8 | 14.4 | 13.7 | 18.6 | 17.3 | top |  |
| 10 | Darkspear Epaulets (272106) | 15.0 |  |  |  | 15.0 | 18.4 | 14.0 | 14.0 | 14.1 | 17.8 | 17.7 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 15.4 |  |  |  | 15.4 | 18.1 | 15.2 | 13.8 | 13.3 | 18.0 | 16.7 | top |  |
| 12 | Pauldrons of Glory (273950) | 13.7 |  |  | 1.3 | 15.0 | 18.0 | 14.5 | 16.6 | 13.9 | 17.0 | 16.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Lightforge Spaulders (16729) | 10.0 |  |  | 0.5 | 10.5 | 17.9 | 10.3 | 9.7 | 8.7 | 11.8 | 10.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Darkspear Spaulders (272108) | 13.4 |  |  |  | 13.4 | 17.7 | 13.4 | 14.0 | 12.4 | 15.5 | 14.9 | top |  |
| 15 | Deepburn Mantle (278946) | 5.6 |  |  |  | 5.6 | 17.2 | 4.8 | 6.7 | 5.9 | 5.9 | 6.3 | top |  |
| 16 | Spaulders of Lost Paths (278421) | 9.9 |  |  |  | 9.9 | 17.1 | 9.1 | 8.6 | 8.3 | 11.1 | 10.4 | top |  |
| 17 | Pauldrons of Heroism (226867) | 13.2 |  |  | 1.3 | 14.5 | 16.7 | 14.4 | 13.5 | 12.1 | 16.8 | 15.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Spaulders of Heroism (226858) | 13.1 |  |  | 1.3 | 14.4 | 16.7 | 14.3 | 13.1 | 12.4 | 16.6 | 15.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Darkspear Pauldrons (272105) | 13.6 |  |  |  | 13.6 | 16.6 | 12.5 | 12.8 | 13.0 | 16.0 | 16.1 | top |  |
| 20 | Twin Fang Mantle (278660) | 11.6 |  |  |  | 11.6 | 16.5 | 11.2 | 10.9 | 10.5 | 13.0 | 12.3 | top |  |
| 21 | Savage Gladiator Shoulders (277117) | 7.2 |  |  | 1.3 | 8.5 | 16.1 | 8.3 | 8.3 | 7.3 | 9.0 | 8.4 | guide |  |
| 22 | Pauldrons of Zin-Azshari (278526) | 12.7 |  |  |  | 12.7 | 16.0 | 12.3 | 14.2 | 12.6 | 14.5 | 13.9 | top |  |
| 24 | Doomwarden Spaulders (278987) | 12.9 |  |  |  | 12.9 | 15.5 | 12.0 | 15.6 | 12.7 | 14.3 | 14.1 | top |  |
| 26 | Defiler's Leather Shoulders (20194) | 12.5 |  |  | 1.1 | 13.6 | 15.4 | 13.2 | 12.3 | 12.2 | 15.5 | 14.6 | top |  |
| 27 | Truestrike Shoulders (12927) | 5.3 |  |  |  | 5.3 | 15.5 | 4.9 | 5.3 | 4.7 | 5.3 | 4.9 | guide |  |
| 28 | Spaulders of Valor (16733) | 12.1 |  |  | 1.2 | 13.2 | 15.2 | 13.2 | 12.3 | 11.0 | 15.3 | 14.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Mantle of Desire (278968) | 11.3 |  |  |  | 11.3 | 14.7 | 11.7 | 12.2 | 10.5 | 14.1 | 13.0 | top |  |
| 30 | Defiler's Chain Pauldrons (20158) | 11.6 |  |  | 1.1 | 12.7 | 14.2 | 12.2 | 10.9 | 10.8 | 14.7 | 13.8 | top |  |
| 36 | Ebonsteel Spaulders (12557) | 11.4 |  |  |  | 11.4 | 13.5 | 11.5 | 10.2 | 9.4 | 13.5 | 12.3 | guide |  |
| 43 | Shadowcraft Spaulders (16708) | 9.2 |  |  | 1.0 | 10.3 | 12.4 | 9.7 | 8.7 | 9.0 | 11.9 | 11.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Spaulders of Containment (287022) | 8.8 |  |  |  | 8.8 | 11.1 | 8.2 | 10.6 | 9.3 | 9.7 | 9.6 | guide |  |
| 64 | Beaststalker's Mantle (16679) | 8.3 |  |  | 1.0 | 9.3 | 10.5 | 9.1 | 8.2 | 7.8 | 10.7 | 10.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Imperial Plate Shoulders (12428) | 7.1 |  |  | 1.4 | 8.5 | 10.1 | 8.8 | 8.2 | 7.4 | 9.6 | 8.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Sentinel's Pauldrons (250577) | 8.5 |  |  |  | 8.5 | 9.7 | 8.5 | 8.3 | 6.2 | 10.0 | 9.2 | guide |  |
| 84 | Stormshroud Shoulders (15058) | 7.3 |  |  | 0.1 | 7.4 | 9.7 | 6.7 | 8.0 | 6.9 | 8.2 | 8.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 112 | Defias Enforcer's Shoulderpads (276741) | 6.2 |  |  |  | 6.2 | 8.2 | 6.1 | 6.8 | 6.3 | 6.9 | 6.8 | unvalued: set not in the sim |  |
| 128 | Pauldrons of Elements (16669) | 5.5 |  |  | 0.5 | 6.0 | 7.3 | 6.1 | 5.7 | 4.9 | 6.6 | 6.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Wildheart Spaulders (16718) | 2.5 |  |  | 1.0 | 3.6 | 4.1 | 3.6 | 3.3 | 3.0 | 3.9 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Dreadmist Mantle (16701) | 2.8 |  |  | 0.5 | 3.2 | 3.7 | 3.2 | 3.1 | 2.6 | 3.5 | 3.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Magister's Mantle (16689) | 1.5 |  |  | 0.5 | 2.0 | 2.2 | 2.0 | 1.8 | 1.6 | 2.1 | 2.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Devout Mantle (16695) | 1.2 |  |  | 0.5 | 1.6 | 1.9 | 1.7 | 1.5 | 1.4 | 1.8 | 1.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 0.5 |  |  |  | 0.5 | 0.6 | 0.5 | 0.4 | 0.4 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## back (32 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 8.2 |  |  |  | 8.2 | 16.9 | 7.3 | 7.0 | 7.0 | 9.0 | 8.6 | top |  |
| 2 | Eskhandar's Pelt (18204) | 6.1 |  |  | 1.0 | 7.0 | 15.7 | 6.3 | 8.3 | 7.6 | 7.4 | 7.8 | top |  |
| 3 | Cloak of the Unerring (278412) | 7.8 |  |  |  | 7.8 | 15.2 | 7.4 | 7.6 | 7.1 | 8.3 | 7.9 | top, current |  |
| 4 | Regent's Veil (278550) | 6.2 |  |  |  | 6.2 | 13.3 | 5.9 | 6.4 | 4.9 | 6.5 | 6.0 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 9.3 |  |  |  | 9.3 | 11.5 | 8.1 | 12.8 | 10.6 | 10.2 | 10.6 | top |  |
| 6 | Howler's Furs (272414) | 4.3 |  |  |  | 4.3 | 11.2 | 4.0 | 4.4 | 4.0 | 4.2 | 4.0 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 3.9 |  |  |  | 3.9 | 10.7 | 3.6 | 3.7 | 3.0 | 4.0 | 3.6 | top, guide |  |
| 8 | Shifting Cloak (18511) | 8.8 |  |  |  | 8.8 | 9.3 | 7.9 | 7.3 | 7.1 | 10.0 | 9.3 | top, guide |  |
| 9 | Astral Veil (278539) | 2.7 |  |  |  | 2.7 | 9.8 | 2.3 | 2.6 | 2.1 | 2.5 | 2.3 | top |  |
| 10 | Drape of the Black Thorn (278215) | 7.0 |  |  |  | 7.0 | 9.8 | 6.6 | 8.2 | 7.6 | 7.7 | 8.1 | top |  |
| 11 | Phantom Commander Cloak (278259) | 8.1 |  |  |  | 8.1 | 8.8 | 7.5 | 6.6 | 7.4 | 9.6 | 9.3 | top |  |
| 12 | Decayer's Drape (278270) | 2.7 |  |  |  | 2.7 | 9.6 | 2.2 | 2.7 | 2.0 | 2.1 | 1.9 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 7.5 |  |  |  | 7.5 | 8.6 | 7.3 | 6.9 | 6.8 | 8.5 | 8.1 | top |  |
| 14 | Drape of the Black March (278917) | 5.2 |  |  |  | 5.2 | 8.3 | 4.6 | 6.8 | 6.3 | 6.0 | 6.9 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 6.6 |  |  |  | 6.6 | 7.2 | 6.2 | 5.5 | 5.7 | 7.7 | 7.3 | top, guide |  |
| 16 | Fel Cape (279269) | 5.2 |  |  |  | 5.2 | 7.6 | 4.9 | 6.3 | 5.6 | 5.9 | 6.3 | top, guide |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 6.6 |  |  |  | 6.6 | 7.6 | 6.5 | 6.1 | 5.8 | 7.5 | 7.0 | top, guide |  |
| 18 | Cape of the Black Baron (13340) | 6.3 |  |  |  | 6.3 | 7.0 | 5.9 | 5.5 | 6.0 | 7.4 | 7.2 | top |  |
| 19 | Arcanoweave Cloak (272411) | 1.0 |  |  |  | 1.0 | 7.3 | 0.7 | 1.0 | 0.7 | 0.8 | 0.7 | top |  |
| 20 | Cloak of Flames (3475) | 1.0 |  |  |  | 1.0 | 7.2 | 0.7 | 1.1 | 0.8 | 1.0 | 0.9 | top |  |
| 21 | Deathguard's Cloak (20068) | 6.1 |  |  |  | 6.1 | 7.2 | 6.0 | 5.9 | 5.8 | 6.7 | 6.4 | top |  |
| 23 | Chromatic Cloak (18509) | 4.9 |  |  |  | 4.9 | 7.0 | 4.7 | 6.3 | 4.8 | 5.8 | 6.4 | top |  |
| 25 | Predator's Shroud (287044) | 6.1 |  |  |  | 6.1 | 6.9 | 5.8 | 5.5 | 5.3 | 6.8 | 6.4 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 3.2 |  |  |  | 3.2 | 6.8 | 3.1 | 3.0 | 2.4 | 3.3 | 3.0 | guide |  |
| 27 | Blisterbane Wrap (12552) | 5.7 |  |  |  | 5.7 | 6.1 | 5.3 | 4.7 | 4.7 | 6.7 | 6.4 | top |  |
| 28 | Blackveil Cape (11626) | 5.6 |  |  |  | 5.6 | 6.2 | 5.2 | 4.7 | 5.1 | 6.5 | 6.3 | top |  |
| 29 | The Emperor's New Cape (11930) | 5.3 |  |  |  | 5.3 | 5.9 | 5.1 | 4.7 | 4.4 | 6.0 | 5.6 | top |  |
| 30 | Master's Cloak of the Tiger (10249, suffix 696) | 5.1 |  |  |  | 5.1 | 5.8 | 4.8 | 4.6 | 4.8 | 5.9 | 5.7 | top |  |
| 31 | Adventurer's Cape of the Tiger (10258, suffix 696) | 5.1 |  |  |  | 5.1 | 5.8 | 4.8 | 4.6 | 4.8 | 5.9 | 5.7 | top |  |
| 34 | Phantasmal Cloak (18689) | 4.8 |  |  |  | 4.8 | 5.8 | 4.9 | 4.8 | 4.3 | 5.3 | 4.9 | top |  |
| 39 | Shroud of Domination (22337) | 4.5 |  |  |  | 4.5 | 5.6 | 4.7 | 4.8 | 4.4 | 4.9 | 4.7 | top |  |
| 73 | Redoubt Cloak (18495) | 4.0 |  |  |  | 4.0 | 4.3 | 3.8 | 4.1 | 2.6 | 4.5 | 4.2 | guide |  |

## chest (45 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 20.3 |  |  | 3.4 | 23.6 | 40.3 | 22.3 | 26.5 | 23.5 | 25.7 | 24.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 2 | Dynastic Breastplate (279486) | 18.1 |  |  |  | 18.1 | 32.1 | 17.6 | 19.3 | 17.2 | 20.5 | 20.1 | top |  |
| 3 | Scarletfang Vest (278935) | 17.3 |  |  |  | 17.3 | 31.9 | 15.0 | 17.0 | 17.1 | 19.6 | 19.5 | top |  |
| 4 | Chestguard of Glory (280908) | 20.0 |  |  | 1.3 | 21.4 | 31.5 | 21.0 | 20.5 | 17.2 | 24.3 | 22.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Breastplate of Heroism (226862) | 18.1 |  |  | 1.3 | 19.5 | 28.9 | 19.2 | 18.1 | 16.7 | 22.0 | 20.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Vest of the Lightless Sky (278509) | 17.4 |  |  |  | 17.4 | 28.6 | 16.3 | 18.3 | 17.6 | 19.7 | 20.0 | top |  |
| 7 | Warplate of Burden (278452) | 22.7 |  |  |  | 22.7 | 28.5 | 22.3 | 22.2 | 21.6 | 26.8 | 26.1 | top |  |
| 8 | Warden's Resolve (278979) | 24.5 |  |  |  | 24.5 | 28.5 | 24.6 | 24.2 | 20.4 | 27.4 | 25.8 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 17.0 |  |  |  | 17.0 | 25.4 | 16.0 | 15.2 | 15.1 | 19.2 | 18.3 | top |  |
| 10 | Tunic of the Restless (278449) | 15.6 |  |  |  | 15.6 | 25.1 | 14.5 | 13.4 | 12.8 | 17.7 | 16.8 | top |  |
| 11 | Dawn Armor (252483) | 15.6 |  |  |  | 15.6 | 24.8 | 14.0 | 14.3 | 15.0 | 18.4 | 18.5 | top, guide |  |
| 12 | Cuirass of the Broken Oath (278275) | 18.8 |  |  |  | 18.8 | 23.6 | 17.6 | 18.1 | 17.7 | 22.1 | 22.0 | top |  |
| 13 | Convergence Plate (278500) | 18.7 |  |  |  | 18.7 | 23.4 | 18.4 | 20.4 | 18.0 | 21.3 | 20.2 | top |  |
| 14 | Chestguard of Heroism (226872) | 18.8 |  |  | 1.3 | 20.1 | 23.1 | 20.0 | 18.9 | 16.5 | 23.3 | 21.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Furbolg Rib Protector (280084) | 12.2 |  |  |  | 12.2 | 22.9 | 11.3 | 10.5 | 10.1 | 13.8 | 12.9 | top |  |
| 16 | Breastplate of the Chromatic Flight (12895) | 19.3 |  |  |  | 19.3 | 22.5 | 19.2 | 18.1 | 16.0 | 22.8 | 21.2 | top, guide |  |
| 17 | Savage Gladiator Chain (11726) | 16.4 |  |  | 1.3 | 17.7 | 22.8 | 17.0 | 18.3 | 17.5 | 20.4 | 20.4 | top, guide |  |
| 18 | Wildfang Chainmail (278544) | 13.8 |  |  |  | 13.8 | 21.7 | 13.0 | 11.7 | 11.4 | 16.0 | 14.9 | top |  |
| 19 | Onyxia Scale Breastplate (15141) | 16.5 |  |  |  | 16.5 | 20.8 | 16.0 | 16.4 | 15.5 | 19.5 | 19.1 | top |  |
| 20 | Ritualforged Breastplate (280210) | 11.5 |  |  |  | 11.5 | 20.1 | 11.5 | 11.3 | 9.8 | 12.7 | 11.6 | top |  |
| 21 | Burnished Pridescales (280073) | 11.4 |  |  |  | 11.4 | 20.1 | 11.5 | 10.9 | 9.4 | 12.9 | 11.7 | guide |  |
| 22 | Dreambound Husk (278429) | 16.9 |  |  |  | 16.9 | 19.2 | 16.5 | 16.6 | 14.4 | 19.3 | 18.3 | top |  |
| 23 | Breastplate of Valor (16730) | 15.1 |  |  | 1.2 | 16.2 | 19.1 | 16.3 | 14.9 | 13.8 | 18.7 | 17.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Timbermaw Tunic (252484) | 15.0 |  |  |  | 15.0 | 19.1 | 14.4 | 15.4 | 15.4 | 17.3 | 17.5 | top |  |
| 25 | Shadowcraft Tunic (16721) | 11.9 |  |  | 1.0 | 12.9 | 19.0 | 12.0 | 11.0 | 11.2 | 14.7 | 14.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Warhide Vest (278973) | 15.8 |  |  |  | 15.8 | 17.9 | 15.2 | 13.3 | 13.3 | 18.7 | 17.5 | top |  |
| 27 | Ogre Forged Hauberk (18530) | 14.9 |  |  |  | 14.9 | 18.6 | 14.2 | 14.4 | 14.1 | 17.5 | 17.3 | top |  |
| 28 | Ironoak Breastplate (278207) | 15.9 |  |  |  | 15.9 | 18.6 | 16.1 | 15.3 | 11.9 | 18.5 | 16.8 | top |  |
| 34 | Beaststalker's Tunic (16674) | 13.4 |  |  | 1.0 | 14.4 | 16.4 | 14.1 | 12.7 | 12.5 | 16.8 | 15.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ornate Adamantium Breastplate (15413) | 13.8 |  |  |  | 13.8 | 16.3 | 14.0 | 13.1 | 10.2 | 16.4 | 14.9 | guide |  |
| 41 | Lightforge Breastplate (16726) | 12.4 |  |  | 0.5 | 12.9 | 16.3 | 13.1 | 12.7 | 11.3 | 14.9 | 14.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Enchanted Thorium Breastplate (12618) | 13.5 |  |  |  | 13.5 | 15.9 | 13.6 | 13.0 | 10.3 | 15.8 | 14.3 | guide |  |
| 57 | Imperial Plate Chest (12422) | 10.7 |  |  | 1.4 | 12.1 | 14.6 | 12.5 | 11.7 | 10.5 | 13.8 | 12.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Defias Enforcer's Chest (287020) | 12.1 |  |  |  | 12.1 | 13.7 | 11.6 | 10.7 | 10.9 | 14.0 | 13.3 | unvalued: set not in the sim |  |
| 97 | Stormshroud Armor (15056) | 8.1 |  |  | 0.1 | 8.1 | 12.1 | 7.1 | 9.9 | 8.9 | 9.4 | 10.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 101 | Bloodmail Hauberk (14611) | 9.4 |  |  | 1.1 | 10.5 | 12.0 | 10.3 | 9.8 | 8.5 | 11.7 | 10.5 | set partner |  |
| 131 | Cadaverous Armor (14637) | 8.4 |  |  | 0.5 | 8.9 | 10.4 | 8.8 | 8.9 | 8.4 | 9.6 | 8.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 167 | Vest of Elements (16666) | 5.4 |  |  | 0.5 | 5.9 | 7.2 | 6.0 | 5.4 | 4.5 | 6.7 | 5.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Dragonscale Breastplate (8367) | 5.1 |  |  |  | 5.1 | 5.9 | 5.4 | 5.2 | 3.6 | 6.2 | 5.7 | unvalued: unmodelled use |  |
| 200 | Dreadmist Robe (16700) | 4.2 |  |  | 0.5 | 4.6 | 5.5 | 4.6 | 4.4 | 3.6 | 4.7 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Wildheart Vest (16706) | 3.6 |  |  | 1.0 | 4.6 | 5.3 | 4.7 | 4.3 | 3.8 | 5.1 | 4.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Devout Robe (16690) | 2.8 |  |  | 0.5 | 3.3 | 3.8 | 3.3 | 3.1 | 2.6 | 3.6 | 3.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 247 | The Postmaster's Tunic (13388) | 2.8 |  |  | 0.2 | 3.0 | 3.5 | 3.0 | 2.8 | 2.3 | 3.2 | 2.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 253 | Magister's Robes (16688) | 2.2 |  |  | 0.5 | 2.6 | 3.1 | 2.7 | 2.5 | 2.1 | 2.9 | 2.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 0.7 |  |  |  | 0.7 | 0.8 | 0.7 | 0.6 | 0.5 | 0.9 | 0.7 | unvalued: set not in the sim |  |

## wrist (37 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 9.0 |  |  |  | 9.0 | 19.0 | 8.0 | 7.7 | 7.7 | 9.9 | 9.4 | top |  |
| 2 | Destructive Bindings (278948) | 9.8 |  |  |  | 9.8 | 18.8 | 9.2 | 10.5 | 9.1 | 11.7 | 11.0 | top |  |
| 3 | Kindred Bands (278499) | 10.0 |  |  |  | 10.0 | 17.3 | 9.2 | 8.5 | 8.4 | 11.4 | 10.7 | top |  |
| 4 | Armplates of Dominion (278685) | 11.7 |  |  |  | 11.7 | 14.8 | 11.2 | 13.8 | 12.4 | 13.1 | 12.8 | top, current |  |
| 5 | Stillwind's Bindings (278502) | 7.7 |  |  |  | 7.7 | 14.6 | 7.0 | 6.6 | 6.5 | 8.6 | 8.1 | top |  |
| 6 | Battleborn Armbraces (12936) | 5.4 |  |  |  | 5.4 | 14.1 | 4.8 | 6.2 | 5.6 | 6.2 | 6.5 | top, guide |  |
| 7 | Dream Prison Shackles (278507) | 7.3 |  |  |  | 7.3 | 14.0 | 7.1 | 6.9 | 5.2 | 8.3 | 7.4 | top |  |
| 8 | Bracers of Royal Authority (278549) | 8.7 |  |  |  | 8.7 | 13.8 | 8.9 | 8.7 | 7.8 | 9.8 | 9.0 | top |  |
| 9 | Bearclaw Bracers (278322) | 10.0 |  |  |  | 10.0 | 13.6 | 9.8 | 10.9 | 9.9 | 11.5 | 11.4 | top |  |
| 10 | Spike Crested Bracers (280061) | 5.9 |  |  |  | 5.9 | 12.7 | 5.8 | 5.7 | 5.0 | 6.5 | 5.9 | top, guide |  |
| 11 | Bracers of Borrowed Power (280211) | 10.4 |  |  |  | 10.4 | 12.4 | 10.4 | 9.7 | 9.1 | 12.1 | 11.2 | top |  |
| 12 | Gargantuan Wristguards (280010) | 6.2 |  |  |  | 6.2 | 12.3 | 6.0 | 5.9 | 5.2 | 6.7 | 6.1 | top, guide |  |
| 13 | Berserker Bracers (19578) | 10.2 |  |  |  | 10.2 | 12.2 | 10.2 | 9.6 | 9.1 | 11.8 | 11.0 | top |  |
| 14 | Slashclaw Bracers (13211) | 5.1 |  |  |  | 5.1 | 12.0 | 4.7 | 4.5 | 4.2 | 5.7 | 5.3 | top, guide |  |
| 15 | Vambraces of Bound Spirit (278445) | 9.4 |  |  |  | 9.4 | 11.6 | 9.5 | 9.3 | 7.9 | 11.0 | 9.9 | top |  |
| 16 | Blackmist Armguards (12966) | 4.5 |  |  |  | 4.5 | 11.4 | 4.4 | 4.6 | 3.5 | 4.6 | 4.3 | top |  |
| 17 | Forest Stalker's Bracers (19587) | 9.6 |  |  |  | 9.6 | 10.8 | 9.2 | 8.5 | 8.7 | 11.1 | 10.6 | top |  |
| 18 | Bracers of Heroism (226863) | 8.2 |  |  | 1.3 | 9.5 | 11.1 | 9.5 | 8.9 | 8.3 | 10.7 | 10.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Time-Forgotten Bindings (287041) | 4.0 |  |  |  | 4.0 | 10.8 | 3.7 | 3.8 | 3.0 | 4.1 | 3.7 | top |  |
| 20 | Astral Bindings (278300) | 8.8 |  |  |  | 8.8 | 10.6 | 8.1 | 10.8 | 8.8 | 9.6 | 9.6 | top |  |
| 21 | Wristguards of Heroism (226865) | 7.9 |  |  | 1.3 | 9.2 | 10.6 | 9.2 | 8.8 | 7.7 | 10.4 | 9.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Berserker Bracers (19580) | 8.8 |  |  |  | 8.8 | 10.5 | 8.8 | 8.3 | 7.9 | 10.2 | 9.5 | top |  |
| 24 | Vambraces of the Sadist (13400) | 7.2 |  |  |  | 7.2 | 10.1 | 6.9 | 8.1 | 7.3 | 8.4 | 8.5 | top, guide |  |
| 25 | Forest Stalker's Bracers (19589) | 8.4 |  |  |  | 8.4 | 9.4 | 8.0 | 7.4 | 7.6 | 9.7 | 9.3 | top |  |
| 26 | Bands of the Abyss (278435) | 8.3 |  |  |  | 8.3 | 9.3 | 7.9 | 7.2 | 7.5 | 9.6 | 9.2 | top |  |
| 27 | Beaststalker's Bindings (16681) | 7.1 |  |  | 1.0 | 8.1 | 8.9 | 7.7 | 6.9 | 7.0 | 9.4 | 8.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Bracers of Valor (16735) | 6.9 |  |  | 1.2 | 8.1 | 9.3 | 8.1 | 7.7 | 6.8 | 9.2 | 8.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Black Steel Bindings (22205) | 7.7 |  |  |  | 7.7 | 9.0 | 7.6 | 7.0 | 6.6 | 8.9 | 8.2 | top, guide |  |
| 33 | Scarlet Forgemaster's Bindings (284091) | 7.6 |  |  |  | 7.6 | 8.7 | 7.4 | 6.4 | 6.2 | 9.0 | 8.3 | top |  |
| 35 | Lightforge Bracers (16722) | 6.7 |  |  | 0.5 | 7.2 | 8.4 | 7.2 | 6.6 | 6.2 | 8.3 | 7.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Bracers (16710) | 6.2 |  |  | 1.0 | 7.3 | 7.9 | 6.9 | 6.2 | 6.4 | 8.3 | 8.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Imperial Plate Bracers (12425) | 4.8 |  |  | 1.4 | 6.2 | 7.3 | 6.3 | 6.0 | 5.5 | 6.9 | 6.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 108 | Bindings of Elements (16671) | 2.6 |  |  | 0.5 | 3.0 | 5.4 | 3.0 | 2.8 | 2.4 | 3.3 | 3.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Bracers (16714) | 1.5 |  |  | 1.0 | 2.5 | 2.9 | 2.6 | 2.5 | 2.4 | 2.7 | 2.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Dreadmist Bracers (16703) | 1.9 |  |  | 0.5 | 2.3 | 2.7 | 2.3 | 2.2 | 1.9 | 2.5 | 2.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Magister's Bindings (16683) | 1.4 |  |  | 0.5 | 1.9 | 2.2 | 1.8 | 1.8 | 1.5 | 1.8 | 1.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Bracers (16697) | 1.4 |  |  | 0.5 | 1.9 | 2.1 | 1.9 | 1.8 | 1.5 | 2.0 | 1.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 13.4 |  |  |  | 13.4 | 24.5 | 13.0 | 14.3 | 12.8 | 15.0 | 14.7 | top |  |
| 2 | Gauntlets of Glory (280899) | 17.2 |  |  | 3.4 | 20.6 | 24.3 | 19.7 | 21.8 | 20.5 | 23.1 | 22.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Gauntlets of Glory (273945) | 15.1 |  |  | 3.4 | 18.5 | 21.7 | 17.6 | 19.7 | 18.5 | 20.7 | 20.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Gloves of Bitter Service (278464) | 11.4 |  |  |  | 11.4 | 20.2 | 10.3 | 13.4 | 10.7 | 12.3 | 12.1 | top |  |
| 5 | Talons of the Iron Raven (279503) | 16.1 |  |  |  | 16.1 | 19.6 | 14.4 | 19.9 | 17.6 | 18.0 | 18.4 | top |  |
| 6 | Songwood Grasps (278941) | 5.2 |  |  |  | 5.2 | 18.5 | 4.7 | 6.3 | 4.5 | 6.1 | 5.5 | top |  |
| 7 | Handguards of Glory (280905) | 14.6 |  |  | 1.3 | 16.0 | 18.2 | 15.8 | 15.4 | 13.0 | 18.4 | 17.1 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Legionmaster's Handgrips (278988) | 7.7 |  |  |  | 7.7 | 18.2 | 7.0 | 8.6 | 7.3 | 8.1 | 8.3 | top |  |
| 9 | Voone's Vice Grips (13963) | 7.9 |  |  |  | 7.9 | 18.1 | 7.2 | 7.0 | 6.4 | 8.6 | 7.9 | top, guide |  |
| 10 | Gloves of Stolen Divinity (280209) | 14.2 |  |  |  | 14.2 | 17.6 | 13.3 | 14.0 | 14.0 | 16.4 | 16.5 | top |  |
| 11 | Godhunter Grips (278390) | 12.6 |  |  |  | 12.6 | 17.5 | 12.0 | 11.5 | 11.4 | 14.2 | 13.5 | top |  |
| 12 | Huntmaster's Gauntlets (278277) | 13.7 |  |  |  | 13.7 | 17.3 | 13.3 | 15.7 | 13.9 | 15.5 | 14.9 | top |  |
| 13 | Raider Gauntlets (272095) | 14.3 |  |  |  | 14.3 | 17.1 | 14.3 | 13.5 | 12.7 | 16.5 | 15.4 | top |  |
| 14 | Gauntlets of Heroism (226861) | 11.0 |  |  | 1.3 | 12.3 | 16.2 | 12.2 | 13.3 | 12.2 | 14.0 | 13.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Handguards of Glory (273949) | 12.6 |  |  | 1.3 | 13.9 | 15.9 | 13.8 | 13.4 | 11.4 | 15.9 | 14.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 16 | Longwatch Handguards (278205) | 12.7 |  |  |  | 12.7 | 15.6 | 11.7 | 11.8 | 12.3 | 15.3 | 15.4 | top |  |
| 17 | Thunderwake Handguards (278510) | 5.9 |  |  |  | 5.9 | 15.6 | 5.6 | 5.6 | 4.5 | 6.2 | 5.6 | top |  |
| 18 | Raider Gloves (272099) | 13.4 |  |  |  | 13.4 | 15.0 | 12.8 | 11.7 | 12.0 | 15.5 | 14.8 | top |  |
| 19 | Suffocating Gauntlets (278418) | 12.6 |  |  |  | 12.6 | 15.0 | 12.6 | 12.3 | 9.4 | 14.7 | 12.9 | top |  |
| 20 | Mooncrusher Handguards (278924) | 12.4 |  |  |  | 12.4 | 15.0 | 11.6 | 14.8 | 12.2 | 13.8 | 13.6 | top |  |
| 21 | Raider Gauntlets (272096) | 12.2 |  |  |  | 12.2 | 14.6 | 12.3 | 11.5 | 10.9 | 14.2 | 13.2 | top |  |
| 22 | Stronghold Gauntlets (12639) | 10.5 |  |  |  | 10.5 | 14.5 | 10.3 | 11.2 | 10.0 | 12.4 | 12.0 | guide |  |
| 23 | Octofinger Gauntlets (280086) | 8.3 |  |  |  | 8.3 | 14.2 | 7.8 | 7.4 | 5.9 | 9.1 | 7.9 | guide |  |
| 24 | Handguards of Heroism (226870) | 11.4 |  |  | 1.3 | 12.7 | 14.2 | 12.4 | 12.1 | 9.9 | 14.2 | 12.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Starbreaker Gauntlets (278496) | 10.4 |  |  |  | 10.4 | 14.2 | 10.3 | 11.6 | 10.6 | 11.9 | 12.0 | top |  |
| 26 | Chillhowl's Dominion (279493) | 11.7 |  |  |  | 11.7 | 14.0 | 11.9 | 11.6 | 9.7 | 13.6 | 12.5 | top |  |
| 28 | Heavy Thorium Gauntlets (279264) | 12.0 |  |  |  | 12.0 | 13.9 | 12.0 | 12.0 | 9.4 | 14.0 | 12.9 | top, guide |  |
| 29 | Gemcutter's Grips (278918) | 10.1 |  |  |  | 10.1 | 13.7 | 9.9 | 11.4 | 10.5 | 11.5 | 11.6 | top |  |
| 30 | Reiver Claws (13162) | 10.0 |  |  |  | 10.0 | 13.6 | 9.9 | 10.8 | 9.7 | 11.6 | 11.5 | guide |  |
| 31 | Felclaw Gauntlets (278655) | 11.5 |  |  |  | 11.5 | 12.9 | 11.0 | 9.6 | 9.6 | 13.5 | 12.7 | top |  |
| 33 | Grips of Fading Life (278239) | 8.8 |  |  |  | 8.8 | 13.3 | 8.6 | 10.5 | 10.2 | 10.7 | 11.4 | top |  |
| 34 | Raider Gloves (272100) | 11.4 |  |  |  | 11.4 | 12.8 | 10.9 | 10.0 | 10.2 | 13.3 | 12.6 | top |  |
| 40 | Gauntlets of Valor (16737) | 9.5 |  |  | 1.2 | 10.6 | 12.4 | 10.7 | 10.3 | 9.1 | 12.2 | 11.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Stormshroud Gloves (21278) | 3.8 |  |  | 0.1 | 3.9 | 12.2 | 3.3 | 5.0 | 4.5 | 4.3 | 4.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Bloodmail Gauntlets (14615) | 7.7 |  |  | 1.1 | 8.8 | 11.9 | 8.6 | 9.9 | 9.1 | 10.0 | 10.2 | set partner |  |
| 60 | Shadowcraft Gloves (16712) | 8.2 |  |  | 1.0 | 9.3 | 10.4 | 9.0 | 8.4 | 8.4 | 10.5 | 10.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Wraps (16705) | 3.1 |  |  | 0.5 | 3.5 | 10.1 | 3.2 | 3.5 | 2.8 | 3.5 | 3.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Beaststalker's Gloves (16676) | 7.7 |  |  | 1.0 | 8.7 | 9.7 | 8.4 | 7.5 | 7.5 | 10.1 | 9.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Savage Gladiator Grips (11730) | 7.6 |  |  | 1.3 | 8.9 | 10.1 | 8.7 | 8.1 | 7.7 | 10.1 | 9.4 | set partner |  |
| 78 | Imperial Plate Gauntlets (250589) | 6.9 |  |  | 1.4 | 8.3 | 9.9 | 8.5 | 8.0 | 7.3 | 9.3 | 8.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 89 | Gauntlets of Elements (16672) | 3.1 |  |  | 0.5 | 3.5 | 9.6 | 3.3 | 3.3 | 2.8 | 3.8 | 3.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Lightforge Gauntlets (16724) | 7.2 |  |  | 0.5 | 7.6 | 9.3 | 7.9 | 7.4 | 6.6 | 8.8 | 8.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Cadaverous Gloves (14640) | 5.8 |  |  | 0.5 | 6.3 | 7.5 | 6.3 | 6.4 | 6.1 | 6.8 | 6.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 170 | Gloves of Holy Might (867) | 3.8 |  |  |  | 3.8 | 6.0 | 3.4 | 4.9 | 4.7 | 4.4 | 5.0 | guide |  |
| 213 | Magister's Gloves (16684) | 1.7 |  |  | 0.5 | 2.2 | 2.5 | 2.2 | 2.1 | 1.8 | 2.3 | 2.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Gloves (16692) | 1.7 |  |  | 0.5 | 2.2 | 2.5 | 2.2 | 2.1 | 1.8 | 2.3 | 2.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Wildheart Gloves (16717) | 0.9 |  |  | 1.0 | 2.0 | 2.2 | 2.0 | 1.8 | 1.7 | 2.2 | 2.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 260 | Edgemaster's Handguards (14551) | 4.4 |  | -12.9 |  | -8.5 | -7.1 | -9.1 | -6.8 | -7.5 | -7.9 | -7.7 | guide |  |

## waist (45 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 12.6 |  |  |  | 12.6 | 21.6 | 11.7 | 11.4 | 11.2 | 14.0 | 13.3 | top |  |
| 2 | Shattering Star Girdle (278303) | 12.7 |  |  |  | 12.7 | 19.9 | 12.4 | 13.6 | 12.1 | 14.3 | 14.0 | top, current |  |
| 3 | Moonsplitter Cord (278308) | 11.1 |  |  |  | 11.1 | 19.8 | 9.8 | 10.6 | 11.0 | 12.9 | 13.2 | top |  |
| 4 | Girdle of the Drowned (278424) | 9.1 |  |  |  | 9.1 | 17.3 | 9.1 | 8.9 | 7.8 | 10.1 | 9.3 | top |  |
| 5 | Valiant's Waistguard (272403) | 14.7 |  |  |  | 14.7 | 16.9 | 14.3 | 12.9 | 12.9 | 17.3 | 16.3 | top, guide |  |
| 6 | Warbelt of the Wildlord (279497) | 10.1 |  |  |  | 10.1 | 17.2 | 10.1 | 10.2 | 9.1 | 11.0 | 10.2 | top |  |
| 7 | Cord of Ancient Burden (278497) | 14.6 |  |  |  | 14.6 | 15.7 | 13.7 | 13.2 | 11.9 | 17.1 | 16.4 | top |  |
| 8 | Brigam Girdle (13142) | 9.0 |  |  |  | 9.0 | 17.1 | 8.9 | 8.8 | 7.6 | 9.9 | 9.0 | top, guide |  |
| 9 | Fallen World Girdle (278926) | 14.9 |  |  |  | 14.9 | 16.9 | 14.8 | 14.6 | 11.8 | 16.6 | 15.7 | top |  |
| 10 | Darklash Girdle (278951) | 13.5 |  |  |  | 13.5 | 16.8 | 12.6 | 12.9 | 12.8 | 15.9 | 15.8 | top |  |
| 11 | Rootbound Girdle (278240) | 8.6 |  |  |  | 8.6 | 16.0 | 8.3 | 8.1 | 6.1 | 9.7 | 8.7 | top |  |
| 12 | Frost Giant Belt (279517) | 11.8 |  |  |  | 11.8 | 15.9 | 11.7 | 12.8 | 11.7 | 13.5 | 13.4 | top |  |
| 13 | Marksman's Girdle (22232) | 8.7 |  |  |  | 8.7 | 15.7 | 7.9 | 7.1 | 7.4 | 10.1 | 9.6 | top |  |
| 14 | Defiler's Plate Girdle (20204) | 10.0 |  |  | 1.1 | 11.1 | 14.8 | 11.0 | 12.1 | 11.1 | 12.7 | 12.7 | top |  |
| 15 | Belt of Fallen Kingdoms (278513) | 12.1 |  |  |  | 12.1 | 14.6 | 12.1 | 12.1 | 10.0 | 14.0 | 12.8 | top |  |
| 16 | Waistguard of Hidden Splendor (278916) | 9.6 |  |  |  | 9.6 | 14.5 | 9.1 | 11.3 | 10.3 | 11.5 | 12.2 | top |  |
| 17 | Belt of Heroism (226864) | 11.1 |  |  | 1.3 | 12.4 | 14.4 | 12.4 | 11.5 | 10.9 | 14.2 | 13.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Worldbreaker Belt (278989) | 11.0 |  |  |  | 11.0 | 14.3 | 11.2 | 11.5 | 10.5 | 12.7 | 12.2 | top |  |
| 19 | Waistguard of Heroism (226866) | 11.1 |  |  | 1.3 | 12.4 | 14.2 | 12.4 | 12.0 | 10.2 | 14.2 | 13.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Winterhide Cinch (278616) | 10.1 |  |  |  | 10.1 | 14.0 | 9.2 | 13.2 | 11.8 | 11.2 | 11.9 | top |  |
| 22 | Belt of Endless Marches (278256) | 11.5 |  |  |  | 11.5 | 12.7 | 10.9 | 9.4 | 9.9 | 13.7 | 13.0 | top |  |
| 23 | Belt of Valor (16736) | 10.4 |  |  | 1.2 | 11.6 | 13.2 | 11.5 | 11.1 | 9.7 | 13.3 | 12.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Belt of Faded Steps (278416) | 9.6 |  |  |  | 9.6 | 13.2 | 9.4 | 10.8 | 9.8 | 10.9 | 11.0 | top |  |
| 25 | Handcrafted Mastersmith Girdle (13502) | 11.0 |  |  |  | 11.0 | 13.0 | 11.0 | 9.8 | 9.3 | 13.0 | 12.0 | top, guide |  |
| 27 | Omokk's Girth Restrainer (13959) | 9.2 |  |  |  | 9.2 | 12.7 | 9.1 | 10.1 | 9.2 | 10.7 | 10.7 | top, guide |  |
| 29 | Defiler's Chain Girdle (20150) | 8.2 |  |  | 1.1 | 9.3 | 12.4 | 9.0 | 10.4 | 9.8 | 10.4 | 10.6 | top |  |
| 30 | Blackmaw Chain Belt (280067) | 10.8 |  |  |  | 10.8 | 11.7 | 10.0 | 9.0 | 8.6 | 12.4 | 11.4 | top |  |
| 31 | Warpwood Binding (18393) | 9.4 |  |  |  | 9.4 | 12.2 | 8.7 | 9.4 | 9.2 | 11.1 | 11.3 | top |  |
| 32 | Waistguard of the Inexorable (278944) | 9.9 |  |  |  | 9.9 | 12.2 | 10.2 | 9.6 | 8.5 | 11.4 | 10.4 | top |  |
| 33 | Officer's Waistguard (250571) | 10.3 |  |  |  | 10.3 | 12.1 | 10.2 | 9.4 | 9.0 | 11.9 | 11.1 | top, guide |  |
| 34 | Bloodmail Belt (14614) | 9.1 |  |  | 1.1 | 10.3 | 11.7 | 10.1 | 9.4 | 9.2 | 11.7 | 11.0 | top |  |
| 35 | Might of the Timbermaw (19044) | 10.0 |  |  |  | 10.0 | 11.6 | 9.8 | 9.4 | 9.4 | 11.4 | 10.9 | top |  |
| 38 | Lightforge Belt (16723) | 6.4 |  |  | 0.5 | 6.9 | 11.3 | 6.9 | 6.6 | 5.8 | 7.7 | 7.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defiler's Leather Girdle (20190) | 7.3 |  |  | 1.1 | 8.4 | 11.3 | 8.1 | 9.5 | 9.1 | 9.3 | 9.6 | set partner |  |
| 45 | Sentinel's Waistguard (250572) | 9.0 |  |  |  | 9.0 | 10.4 | 9.0 | 9.1 | 6.9 | 10.5 | 9.7 | guide |  |
| 47 | Shadowcraft Belt (16713) | 8.1 |  |  | 1.0 | 9.2 | 10.3 | 8.8 | 8.3 | 8.3 | 10.4 | 9.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Beaststalker's Belt (16680) | 7.0 |  |  | 1.0 | 8.0 | 9.1 | 7.9 | 7.3 | 7.2 | 9.2 | 8.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Imperial Plate Belt (12424) | 6.3 |  |  | 1.4 | 7.7 | 9.1 | 7.9 | 7.5 | 6.8 | 8.6 | 8.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Girdle of Extracted Answers (276742) | 7.1 |  |  |  | 7.1 | 8.7 | 7.3 | 6.9 | 6.1 | 8.1 | 7.4 | guide |  |
| 102 | Cadaverous Belt (14636) | 6.6 |  |  | 0.5 | 7.1 | 8.2 | 6.9 | 7.0 | 6.5 | 7.6 | 7.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 156 | Cord of Elements (16673) | 4.3 |  |  | 0.5 | 4.8 | 5.9 | 4.9 | 4.7 | 4.2 | 5.2 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Wildheart Belt (16716) | 2.2 |  |  | 1.0 | 3.3 | 3.7 | 3.3 | 3.1 | 2.7 | 3.5 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Dreadmist Belt (16702) | 2.1 |  |  | 0.5 | 2.5 | 2.9 | 2.5 | 2.4 | 2.0 | 2.6 | 2.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Magister's Belt (16685) | 1.4 |  |  | 0.5 | 1.9 | 2.2 | 1.9 | 1.8 | 1.5 | 1.9 | 1.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Devout Belt (16696) | 1.0 |  |  | 0.5 | 1.5 | 1.7 | 1.5 | 1.4 | 1.2 | 1.6 | 1.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 20.7 |  |  | 3.4 | 24.1 | 34.6 | 23.8 | 22.6 | 21.2 | 27.0 | 25.3 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 2 | Mortal King Legguards (278486) | 24.2 |  |  |  | 24.2 | 30.9 | 23.0 | 26.5 | 24.7 | 27.9 | 27.7 | top |  |
| 3 | Titanic Leggings (22385) | 13.8 |  |  |  | 13.8 | 30.7 | 13.3 | 14.9 | 13.5 | 15.5 | 15.2 | top, guide |  |
| 4 | Legplates of Glory (273944) | 17.7 |  |  | 3.4 | 21.1 | 29.8 | 20.8 | 19.8 | 18.6 | 23.6 | 22.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Outrider's Plate Legguards (22651) | 17.6 |  |  |  | 17.6 | 28.9 | 17.3 | 18.4 | 16.3 | 19.8 | 19.0 | top |  |
| 6 | Outrider's Chain Leggings (22673) | 18.9 |  |  |  | 18.9 | 28.8 | 17.4 | 17.4 | 17.4 | 22.1 | 21.7 | top |  |
| 7 | Legplates of Predatory Instinct (278411) | 14.5 |  |  |  | 14.5 | 26.8 | 14.5 | 14.0 | 12.2 | 16.2 | 14.7 | top |  |
| 8 | Talusguard Legplates (278920) | 22.7 |  |  |  | 22.7 | 26.5 | 22.8 | 22.7 | 19.1 | 25.3 | 23.8 | top |  |
| 9 | Leggings of the White Summit (278319) | 12.8 |  |  |  | 12.8 | 24.7 | 12.1 | 14.1 | 12.5 | 13.7 | 13.6 | top |  |
| 10 | Dusksong Dungarees (278294) | 19.1 |  |  |  | 19.1 | 23.4 | 17.4 | 20.5 | 19.0 | 21.9 | 22.3 | top |  |
| 11 | Legplates of Valor (16732) | 18.8 |  |  | 1.2 | 19.9 | 23.2 | 19.9 | 19.0 | 17.9 | 22.3 | 21.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Nightsaber Leggings (279488) | 15.1 |  |  |  | 15.1 | 23.0 | 14.1 | 13.1 | 12.8 | 17.1 | 16.1 | top |  |
| 13 | Azerothium Legplates (279265) | 19.4 |  |  |  | 19.4 | 22.9 | 19.3 | 17.7 | 16.7 | 22.5 | 20.8 | top, guide |  |
| 14 | Prestor's Stride (278553) | 14.8 |  |  |  | 14.8 | 22.8 | 13.9 | 12.8 | 12.4 | 17.2 | 16.2 | top |  |
| 15 | Legguards of Glory (280907) | 17.8 |  |  | 1.3 | 19.1 | 22.7 | 19.2 | 19.0 | 15.8 | 22.1 | 20.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 16 | Legguards of Heroism (226868) | 18.4 |  |  | 1.3 | 19.7 | 22.7 | 19.8 | 19.4 | 16.6 | 21.8 | 20.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Cloudkeeper Legplates (14554) | 18.0 |  |  |  | 18.0 | 21.0 | 17.8 | 16.2 | 15.5 | 21.0 | 19.5 | top |  |
| 18 | Outrider's Leather Pants (22740) | 17.0 |  |  |  | 17.0 | 20.6 | 15.9 | 15.9 | 15.7 | 19.7 | 19.4 | top |  |
| 19 | Greatbear Legguards (278958) | 17.7 |  |  |  | 17.7 | 20.5 | 16.5 | 19.1 | 16.6 | 19.9 | 19.5 | top |  |
| 20 | Legplates of Heroism (226859) | 15.8 |  |  | 1.3 | 17.1 | 20.2 | 17.2 | 16.1 | 15.2 | 19.7 | 18.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Undertow Legplates (278932) | 14.1 |  |  |  | 14.1 | 19.7 | 14.1 | 15.6 | 14.4 | 16.7 | 16.8 | top |  |
| 24 | Legguards of the Chromatic Defier (12903) | 16.6 |  |  |  | 16.6 | 18.6 | 16.0 | 14.5 | 14.3 | 19.5 | 18.5 | top |  |
| 25 | Legguards of Glory (273948) | 15.0 |  |  | 1.3 | 16.3 | 19.4 | 16.4 | 16.3 | 13.6 | 18.9 | 17.4 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 26 | Legplates of Vigilance (22328) | 11.8 |  |  |  | 11.8 | 19.3 | 11.3 | 11.3 | 7.9 | 13.6 | 12.4 | guide |  |
| 27 | Leggings of Borrowed Flesh (278436) | 15.2 |  |  |  | 15.2 | 18.5 | 14.2 | 13.9 | 14.4 | 18.4 | 18.3 | top |  |
| 28 | Blademaster Leggings (12963) | 10.0 |  |  |  | 10.0 | 18.5 | 8.6 | 10.5 | 9.2 | 10.7 | 10.5 | guide |  |
| 29 | Legplates of Reinforced Crystal (280024) | 13.9 |  |  |  | 13.9 | 18.3 | 13.8 | 14.5 | 13.0 | 16.0 | 15.5 | guide |  |
| 31 | Direwing Legguards (13075) | 14.6 |  |  |  | 14.6 | 17.2 | 14.5 | 13.1 | 12.5 | 17.1 | 15.9 | top |  |
| 32 | Handcrafted Mastersmith Leggings (13498) | 13.6 |  |  |  | 13.6 | 17.2 | 13.3 | 15.4 | 13.7 | 15.5 | 14.9 | top, guide |  |
| 35 | Savage Gladiator Leggings (11728) | 13.0 |  |  | 1.3 | 14.3 | 16.3 | 14.0 | 12.9 | 12.6 | 16.3 | 15.4 | set partner |  |
| 36 | Lightforge Legplates (16728) | 13.2 |  |  | 0.5 | 13.6 | 16.2 | 13.8 | 12.7 | 11.9 | 15.8 | 14.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Beaststalker's Pants (16678) | 12.5 |  |  | 1.0 | 13.6 | 15.1 | 13.0 | 11.6 | 11.9 | 15.9 | 15.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Leggings of Forgotten Duty (278248) | 13.2 |  |  |  | 13.2 | 15.4 | 12.7 | 14.7 | 11.5 | 14.8 | 14.2 | top |  |
| 55 | Bloodmail Legguards (14612) | 11.4 |  |  | 1.1 | 12.5 | 14.5 | 12.4 | 11.6 | 11.1 | 14.3 | 13.4 | set partner |  |
| 56 | Defias Enforcer's Legguards (276746) | 7.7 |  |  |  | 7.7 | 14.5 | 6.9 | 6.6 | 6.8 | 9.2 | 9.0 | unvalued: set not in the sim |  |
| 59 | Imperial Plate Leggings (12429) | 10.3 |  |  | 1.4 | 11.7 | 14.1 | 12.1 | 11.4 | 10.2 | 13.3 | 12.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 61 | Shadowcraft Pants (16709) | 11.0 |  |  | 1.0 | 12.0 | 13.2 | 11.4 | 10.2 | 10.5 | 13.9 | 13.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Stormshroud Pants (15057) | 7.8 |  |  | 0.1 | 7.9 | 11.8 | 6.8 | 9.7 | 8.8 | 9.1 | 10.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 103 | Krol'dok Warplate Legplates (287013) | 9.5 |  |  |  | 9.5 | 11.1 | 9.6 | 9.2 | 7.1 | 11.1 | 10.1 | unvalued: set not in the sim |  |
| 107 | Cadaverous Leggings (14638) | 8.9 |  |  | 0.5 | 9.4 | 10.9 | 9.2 | 9.3 | 8.6 | 10.1 | 9.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Magister's Leggings (16687) | 3.1 |  |  | 0.5 | 3.5 | 9.5 | 3.3 | 3.4 | 2.8 | 3.5 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Kilt (16719) | 5.6 |  |  | 1.0 | 6.6 | 7.8 | 6.7 | 6.6 | 5.9 | 7.2 | 6.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Kilt of Elements (16668) | 4.0 |  |  | 0.5 | 4.5 | 5.5 | 4.6 | 4.0 | 3.4 | 5.1 | 4.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Dreadmist Leggings (16699) | 3.0 |  |  | 0.5 | 3.5 | 4.0 | 3.5 | 3.3 | 2.8 | 3.7 | 3.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Devout Skirt (16694) | 2.5 |  |  | 0.5 | 3.0 | 3.5 | 3.0 | 2.8 | 2.4 | 3.3 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | The Postmaster's Trousers (13389) | 2.5 |  |  | 0.2 | 2.7 | 3.2 | 2.7 | 2.6 | 2.1 | 3.0 | 2.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (44 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greaves of Glory (280900) | 13.9 |  |  | 3.4 | 17.3 | 21.8 | 17.3 | 18.2 | 16.7 | 19.4 | 19.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 2 | Battleboots of Heroism (226857) | 11.3 |  |  | 1.3 | 12.6 | 21.1 | 12.6 | 12.3 | 10.9 | 13.8 | 12.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Monolith Sabatons (278439) | 12.8 |  |  |  | 12.8 | 21.0 | 12.7 | 12.7 | 9.5 | 14.6 | 13.5 | top |  |
| 4 | Boots of Emerald Lightning (278444) | 11.8 |  |  |  | 11.8 | 20.6 | 10.9 | 10.0 | 9.9 | 13.5 | 12.7 | top |  |
| 5 | Greaves of Glory (273947) | 12.1 |  |  | 3.4 | 15.5 | 19.6 | 15.4 | 16.4 | 15.2 | 17.4 | 17.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Sabatons of Glory (280906) | 14.9 |  |  | 1.3 | 16.3 | 19.2 | 15.8 | 17.6 | 14.5 | 18.5 | 17.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Ashleaf Treads (278409) | 10.2 |  |  |  | 10.2 | 19.1 | 9.8 | 10.5 | 8.2 | 10.9 | 10.2 | top |  |
| 8 | Sabatons of Heroism (226871) | 11.2 |  |  | 1.3 | 12.5 | 18.9 | 12.5 | 12.1 | 10.3 | 13.9 | 12.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Earthshaker Sabatons (278961) | 14.1 |  |  |  | 14.1 | 17.7 | 13.5 | 16.3 | 14.4 | 15.8 | 15.3 | top |  |
| 10 | Summitrider Footpads (278274) | 5.2 |  |  |  | 5.2 | 17.7 | 4.6 | 5.0 | 4.0 | 5.1 | 4.6 | top |  |
| 11 | Pulsewalker Boots (278919) | 13.9 |  |  |  | 13.9 | 17.2 | 13.0 | 13.1 | 13.1 | 16.5 | 16.4 | top |  |
| 12 | Stillwater Striders (278930) | 13.8 |  |  |  | 13.8 | 16.9 | 12.8 | 13.1 | 13.2 | 16.2 | 16.2 | top |  |
| 13 | Bloodmail Boots (14616) | 8.3 |  |  | 1.1 | 9.4 | 16.9 | 9.0 | 8.7 | 8.2 | 10.3 | 9.7 | top |  |
| 14 | Grovewalker Treads (278211) | 9.5 |  |  |  | 9.5 | 16.8 | 8.7 | 8.3 | 8.6 | 10.8 | 10.4 | top |  |
| 15 | Sabatons of Glory (273951) | 12.8 |  |  | 1.3 | 14.2 | 16.8 | 13.8 | 15.4 | 12.7 | 16.1 | 15.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 16 | Rootbreaker Boots (278214) | 14.0 |  |  |  | 14.0 | 16.5 | 13.9 | 12.8 | 12.2 | 16.4 | 15.2 | top |  |
| 17 | Foreststalker Treads (278480) | 12.8 |  |  |  | 12.8 | 15.9 | 11.9 | 12.4 | 12.2 | 14.9 | 14.9 | top |  |
| 18 | Windreaver Greaves (13967) | 8.8 |  |  |  | 8.8 | 15.8 | 8.0 | 7.2 | 7.5 | 10.2 | 9.7 | top, guide |  |
| 19 | Direclaw Greaves (278459) | 11.3 |  |  |  | 11.3 | 15.5 | 11.4 | 12.3 | 11.4 | 13.4 | 13.2 | top |  |
| 20 | Defiler's Plate Greaves (20208) | 11.8 |  |  | 1.1 | 12.9 | 15.1 | 12.9 | 11.8 | 11.3 | 15.0 | 14.0 | top |  |
| 21 | Boots of Hidden Tracks (278503) | 12.2 |  |  |  | 12.2 | 13.4 | 11.5 | 10.1 | 10.6 | 14.4 | 13.7 | top |  |
| 22 | Drudge Boots (21532) | 12.0 |  |  |  | 12.0 | 13.8 | 11.7 | 11.0 | 10.7 | 13.7 | 12.9 | top |  |
| 23 | Ribsteel Footguards (13259) | 11.5 |  |  |  | 11.5 | 13.6 | 11.5 | 10.4 | 9.7 | 13.4 | 12.3 | top, guide |  |
| 24 | Boots of Valor (16734) | 10.2 |  |  | 1.2 | 11.4 | 13.3 | 11.4 | 10.7 | 9.5 | 13.0 | 12.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Defiler's Lamellar Greaves (20181) | 11.2 |  |  |  | 11.2 | 13.2 | 11.2 | 10.1 | 9.7 | 13.2 | 12.3 | top |  |
| 26 | Savage Gladiator Greaves (11731) | 10.1 |  |  | 1.3 | 11.4 | 12.9 | 11.1 | 10.3 | 10.1 | 13.0 | 12.3 | top |  |
| 27 | Sapphiron's Scale Boots (13070) | 10.9 |  |  |  | 10.9 | 13.0 | 11.0 | 10.0 | 9.4 | 12.7 | 11.8 | guide |  |
| 29 | Grimy Metal Boots (18521) | 10.9 |  |  |  | 10.9 | 12.8 | 10.8 | 10.1 | 8.7 | 12.5 | 11.2 | guide |  |
| 30 | Beaststalker's Boots (16675) | 9.8 |  |  | 1.0 | 10.8 | 12.0 | 10.4 | 9.2 | 9.4 | 12.7 | 12.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Shadowcraft Boots (16711) | 8.9 |  |  | 1.0 | 9.9 | 12.7 | 9.3 | 8.4 | 8.7 | 11.4 | 10.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Furbolg Berserker's Boots (287033) | 9.4 |  |  |  | 9.4 | 12.1 | 9.0 | 11.2 | 10.1 | 10.8 | 10.6 | top, guide |  |
| 36 | Defiler's Chain Greaves (20154) | 9.2 |  |  | 1.1 | 10.4 | 11.6 | 10.0 | 9.0 | 8.8 | 11.9 | 11.2 | set partner |  |
| 45 | Defiler's Leather Boots (20186) | 8.9 |  |  | 1.1 | 10.0 | 11.2 | 9.7 | 9.0 | 8.8 | 11.3 | 10.6 | set partner |  |
| 54 | Lightforge Boots (16725) | 8.4 |  |  | 0.5 | 8.9 | 10.7 | 9.1 | 8.4 | 7.4 | 10.1 | 9.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Imperial Plate Boots (12426) | 7.5 |  |  | 1.4 | 8.9 | 10.6 | 9.1 | 8.6 | 7.7 | 10.1 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 124 | Cadaverous Walkers (14641) | 6.3 |  |  | 0.5 | 6.7 | 8.0 | 6.8 | 6.6 | 5.9 | 7.3 | 6.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 157 | Defias Enforcer's Prowlers (287021) | 5.5 |  |  |  | 5.5 | 6.5 | 5.5 | 5.4 | 4.9 | 5.9 | 5.4 | unvalued: set not in the sim |  |
| 158 | Boots of Elements (16670) | 4.8 |  |  | 0.5 | 5.3 | 5.9 | 5.1 | 4.4 | 4.4 | 6.3 | 5.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Sandals (16704) | 3.2 |  |  | 0.5 | 3.6 | 4.2 | 3.6 | 3.5 | 2.9 | 3.9 | 3.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Wildheart Boots (16715) | 2.6 |  |  | 1.0 | 3.6 | 4.1 | 3.7 | 3.4 | 3.0 | 3.9 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | The Postmaster's Treads (13391) | 2.7 |  |  | 0.2 | 2.9 | 3.4 | 2.9 | 2.7 | 2.3 | 3.1 | 2.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 222 | Devout Sandals (16691) | 1.9 |  |  | 0.5 | 2.4 | 2.7 | 2.4 | 2.3 | 1.9 | 2.6 | 2.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Magister's Boots (16682) | 1.6 |  |  | 0.5 | 2.1 | 2.4 | 2.1 | 2.0 | 1.7 | 2.2 | 2.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Stormcloth Boots (10039) | 2.0 |  |  |  | 2.0 | 2.3 | 2.0 | 1.9 | 1.5 | 2.1 | 1.9 | unvalued: set not in the sim |  |

## finger (42 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 7.9 |  |  |  | 7.9 | 18.7 | 7.1 | 7.4 | 7.5 | 8.5 | 8.2 | top |  |
| 2 | Gloomrunner's Ring (278426) | 6.8 |  |  |  | 6.8 | 16.6 | 6.0 | 6.0 | 5.8 | 7.2 | 6.9 | top |  |
| 3 | Don Julio's Band (19325) | 5.5 |  |  |  | 5.5 | 14.0 | 4.8 | 6.8 | 6.1 | 5.7 | 6.2 | top, guide |  |
| 4 | Ring of Last Light (278311) | 6.4 |  |  |  | 6.4 | 14.0 | 5.8 | 7.8 | 7.1 | 6.8 | 7.3 | top |  |
| 5 | Cutthroat's Signet (272408) | 6.0 |  |  |  | 6.0 | 12.7 | 5.3 | 5.2 | 5.2 | 6.6 | 6.3 | top, guide |  |
| 6 | Warden's Signet of Ferocity (275981) | 5.5 |  |  |  | 5.5 | 12.6 | 5.1 | 5.7 | 5.2 | 5.4 | 5.1 | top |  |
| 7 | Basaltus' Seal (278269) | 10.8 |  |  |  | 10.8 | 12.1 | 10.6 | 11.3 | 9.5 | 11.4 | 11.2 | top, current |  |
| 8 | The Uncertain Circle (278945) | 10.3 |  |  |  | 10.3 | 11.9 | 9.1 | 10.8 | 10.6 | 11.7 | 11.7 | top |  |
| 9 | Watcher's Signet of Ferocity (275976) | 4.8 |  |  |  | 4.8 | 11.8 | 4.5 | 5.0 | 4.5 | 4.7 | 4.4 | top |  |
| 10 | Tracker's Signet of Ferocity (275972) | 4.1 |  |  |  | 4.1 | 10.9 | 3.7 | 4.2 | 3.8 | 3.9 | 3.7 | top |  |
| 11 | Band of the Better Half (284716) | 7.9 |  |  |  | 7.9 | 10.1 | 7.1 | 10.6 | 9.5 | 8.4 | 8.7 | top, current |  |
| 12 | Initiate's Signet of Ferocity (275968) | 3.6 |  |  |  | 3.6 | 10.3 | 3.3 | 3.8 | 3.3 | 3.5 | 3.2 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 2.0 |  |  |  | 2.0 | 10.2 | 1.6 | 2.1 | 1.6 | 1.7 | 1.5 | top |  |
| 14 | Signet of Darkhallow (278981) | 2.4 |  |  |  | 2.4 | 10.2 | 1.9 | 2.4 | 1.8 | 1.8 | 1.6 | top |  |
| 15 | Tarnished Elven Ring (18500) | 3.6 |  |  |  | 3.6 | 9.9 | 3.0 | 3.2 | 3.3 | 3.9 | 3.8 | top |  |
| 16 | Ring of Root and Star (278506) | 7.2 |  |  |  | 7.2 | 8.9 | 6.4 | 9.6 | 8.0 | 7.8 | 8.0 | top |  |
| 17 | Blackstone Ring (17713) | 3.0 |  |  |  | 3.0 | 9.6 | 2.6 | 3.1 | 2.8 | 2.8 | 2.6 | top, guide |  |
| 18 | Venomvessel Ring (280015) | 2.4 |  |  |  | 2.4 | 9.4 | 2.0 | 2.4 | 1.9 | 2.1 | 1.9 | top, guide |  |
| 19 | Warden's Signet of Vigilance (275984) | 7.1 |  |  |  | 7.1 | 8.3 | 6.2 | 9.2 | 7.1 | 7.7 | 7.8 | top, guide |  |
| 20 | Watcher's Signet of Vigilance (275980) | 6.6 |  |  |  | 6.6 | 7.8 | 5.7 | 8.8 | 6.7 | 7.2 | 7.4 | top |  |
| 21 | Tracker's Signet of Vigilance (275975) | 6.1 |  |  |  | 6.1 | 7.3 | 5.2 | 8.3 | 6.4 | 6.7 | 6.9 | top |  |
| 22 | Rune Band of Wizardry (22339) | 1.7 |  |  |  | 1.7 | 8.0 | 1.4 | 1.8 | 1.4 | 1.5 | 1.3 | top, guide |  |
| 23 | Myrmidon's Signet (2246) | 6.6 |  |  |  | 6.6 | 7.7 | 6.5 | 6.4 | 6.0 | 7.3 | 6.9 | top, guide |  |
| 24 | Loop of Lingering Echoes (278433) | 5.1 |  |  |  | 5.1 | 7.6 | 4.7 | 6.5 | 6.4 | 5.6 | 6.3 | top |  |
| 25 | Legionnaire's Band (19510) | 6.6 |  |  |  | 6.6 | 7.5 | 6.4 | 6.1 | 6.2 | 7.5 | 7.2 | top |  |
| 26 | Initiate's Signet of Vigilance (275971) | 5.3 |  |  |  | 5.3 | 6.4 | 4.5 | 7.5 | 5.8 | 5.8 | 6.1 | top |  |
| 27 | Nordrassil's Ward (279518) | 6.3 |  |  |  | 6.3 | 7.1 | 6.2 | 6.5 | 4.8 | 7.1 | 6.6 | top |  |
| 28 | Painweaver Band (13098) | 4.6 |  |  |  | 4.6 | 6.9 | 4.2 | 5.8 | 5.4 | 5.1 | 5.7 | top, guide |  |
| 29 | Innervating Band (18701) | 5.9 |  |  |  | 5.9 | 6.4 | 5.5 | 4.9 | 5.2 | 6.8 | 6.6 | top |  |
| 30 | Ring of Violet Diamonds (278921) | 4.6 |  |  |  | 4.6 | 6.0 | 3.9 | 6.8 | 6.2 | 4.9 | 5.3 | top |  |
| 33 | Magma Forged Band (22255) | 5.9 |  |  |  | 5.9 | 6.6 | 5.6 | 5.2 | 5.4 | 6.7 | 6.5 | top |  |
| 34 | Nighthunt Signet (278547) | 5.8 |  |  |  | 5.8 | 6.6 | 5.6 | 5.4 | 5.3 | 6.5 | 6.2 | top |  |
| 35 | Warden's Signet of Brilliance (275982) | 4.3 |  |  |  | 4.3 | 6.6 | 3.9 | 5.5 | 4.9 | 4.8 | 5.4 | top |  |
| 37 | Drakeclaw Band of Agility (10795, suffix 267) | 5.2 |  |  |  | 5.2 | 5.4 | 4.7 | 4.4 | 4.4 | 6.3 | 6.1 | top |  |
| 39 | Legionnaire's Band (19511) | 5.3 |  |  |  | 5.3 | 6.1 | 5.1 | 5.0 | 5.0 | 6.1 | 5.8 | top |  |
| 43 | Queen Guard's Royal Seal (284282) | 5.2 |  |  |  | 5.2 | 6.0 | 5.0 | 4.9 | 4.9 | 5.9 | 5.7 | top |  |
| 44 | Opal Ring of the Tiger (11980, suffix 699) | 5.2 |  |  |  | 5.2 | 5.9 | 4.9 | 4.7 | 5.0 | 6.0 | 5.8 | top |  |
| 47 | Band of Flesh (13373) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.6 | 4.1 | 5.2 | 4.9 | guide |  |
| 49 | Ezra's Seal of Authenticity (276396) | 5.0 |  |  |  | 5.0 | 5.5 | 4.7 | 5.0 | 4.0 | 5.3 | 4.9 | guide |  |
| 55 | Band of the Ogre King (18522) | 4.4 |  |  |  | 4.4 | 5.4 | 4.5 | 4.7 | 4.2 | 4.7 | 4.4 | guide |  |
| 138 | The Postmaster's Seal (13392) | 0.9 |  |  | 0.2 | 1.1 | 1.2 | 1.1 | 1.1 | 0.9 | 1.1 | 1.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 12.8 |  |  | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | top, current |  |
| 2 | Royal Seal of Eldre'Thalas (18466) | 7.8 |  |  |  | 7.8 | 8.6 | 7.7 | 8.1 | 7.4 | 7.9 | 8.0 | top, current |  |
| 3 | Prism of Duality (278304) | 0.7 | -0.1 |  |  | 0.6 | 8.0 | 0.2 | 0.6 | 0.4 | 0.2 | 0.2 | top |  |
| 4 | Left Tusk of Umbrinoth (278990) | 0.6 |  |  |  | 0.6 | 7.4 | 0.3 | 0.7 | 0.5 | 0.3 | 0.3 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 2.9 | 2.0 |  |  | 5.0 | 6.1 | 4.2 | 7.2 | 6.6 | 5.2 | 5.7 | top, guide |  |
| 6 | Smolderweb's Eye (13213) | 0.6 |  |  |  | 0.6 | 6.8 | 0.3 | 0.7 | 0.5 | 0.4 | 0.3 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 1.4 |  |  |  | 1.4 | 6.0 | 1.2 | 1.6 | 1.5 | 1.3 | 1.2 | top, guide |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | top, guide |  |
| 9 | The Hanging Thread (278939) | 4.6 |  |  |  | 4.6 | 5.2 | 4.7 | 4.8 | 3.7 | 4.8 | 4.6 | top |  |
| 10 | Right Tusk of Umbrinoth (280573) | 2.9 |  |  |  | 2.9 | 4.0 | 2.2 | 5.2 | 4.6 | 3.1 | 3.6 | top |  |
| 11 | Heart of Wyrmthalak (22321) | -0.1 | 4.2 |  |  | 4.2 | 4.1 | 4.2 | 4.4 | 4.2 | 4.4 | 4.6 | top, guide |  |
| 12 | Blackhand's Breadth (13965) | 2.3 |  |  |  | 2.3 | 4.2 | 1.9 | 3.5 | 3.3 | 2.7 | 3.4 | top, guide |  |
| 13 | Frostwolf Insignia Rank 6 (17909) | 4.0 |  |  |  | 4.0 | 3.7 | 3.2 | 3.3 | 2.4 | 4.2 | 3.5 | top, unvalued: unmodelled use |  |
| 14 | Onyxia Blood Talisman (18406) | 2.8 |  |  |  | 2.8 | 3.2 | 2.5 | 3.7 | 2.3 | 4.0 | 4.0 | top |  |
| 15 | Seed of Eternity (278208) | 3.4 |  |  |  | 3.4 | 3.4 | 3.1 | 3.6 | 1.9 | 3.9 | 3.7 | top |  |
| 16 | Inverted Stopwatch (278975) | 1.6 |  |  |  | 1.6 | 3.0 | 1.7 | 3.4 | 2.0 | 3.2 | 3.0 | top |  |
| 17 | Cannonball Runner (13382) | 0.3 |  |  |  | 0.3 | 3.4 | 0.1 | 0.3 | 0.2 | 0.2 | 0.1 | top, guide |  |
| 18 | Behemoth Bones (280065) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.7 | 2.8 | 2.6 | 2.5 | top, guide |  |
| 19 | Defender's Grip Stabilizer (272440) | 2.3 |  |  |  | 2.3 | 2.0 | 2.0 | 2.7 | 0.9 | 2.9 | 2.8 | top, guide |  |
| 20 | Scalding Flamehoof (280074) | 2.5 |  |  |  | 2.5 | 2.9 | 2.4 | 2.3 | 2.3 | 2.8 | 2.7 | top, guide |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top |  |
| 22 | Counterattack Lodestone (18537) | 2.2 |  |  |  | 2.2 | 2.7 | 2.2 | 2.4 | 2.5 | 2.3 | 2.2 | top, guide |  |
| 23 | Hand of Justice (11815) | 0.9 | 1.4 |  |  | 2.3 | 2.5 | 2.3 | 2.4 | 2.4 | 2.3 | 2.3 | top, guide |  |
| 24 | Lucky Shovelnose Tuft (280060) | 1.9 |  |  |  | 1.9 | 2.4 | 1.9 | 2.1 | 2.0 | 2.0 | 2.0 | top |  |
| 25 | Defiler's Talisman (20072) | 1.9 |  |  |  | 1.9 | 2.2 | 1.9 | 1.8 | 1.5 | 2.0 | 1.8 | top, unvalued: unmodelled use |  |
| 26 | Vigilance Charm (18370) | 1.7 |  |  |  | 1.7 | 2.1 | 1.8 | 1.9 | 1.8 | 1.8 | 1.8 | top |  |
| 27 | Shen'dralar Relic (277559) | 1.9 |  |  |  | 1.9 | 2.0 | 1.9 | 2.1 | 1.3 | 2.1 | 2.0 | top |  |
| 28 | Jewel of the Guard Captain (270225) | 1.2 |  |  |  | 1.2 | 2.1 | 1.0 | 1.7 | 1.6 | 1.4 | 1.7 | top |  |
| 29 | Smotts' Compass (4130) | 2.0 |  |  |  | 2.0 | 1.9 | 1.6 | 1.7 | 1.2 | 2.1 | 1.7 | guide |  |
| 30 | Mark of Tyranny (13966) | 2.0 |  |  |  | 2.0 | 1.9 | 1.6 | 1.7 | 1.2 | 2.1 | 1.7 | guide |  |
| 31 | Frostwolf Insignia Rank 3 (17906) | 2.0 |  |  |  | 2.0 | 1.9 | 1.6 | 1.7 | 1.2 | 2.1 | 1.7 | top, unvalued: unmodelled use |  |
| 32 | Frostwolf Insignia Rank 4 (17907) | 2.0 |  |  |  | 2.0 | 1.9 | 1.6 | 1.7 | 1.2 | 2.1 | 1.7 | top, unvalued: unmodelled use |  |
| 33 | Frostwolf Insignia Rank 5 (17908) | 2.0 |  |  |  | 2.0 | 1.9 | 1.6 | 1.7 | 1.2 | 2.1 | 1.7 | unvalued: unmodelled use |  |
| 34 | Arena Grand Master (19024) | 2.0 |  |  |  | 2.0 | 1.9 | 1.6 | 1.7 | 1.2 | 2.1 | 1.7 | top, guide: unmodelled use |  |
| 38 | Defiler's Talisman (21115) | 1.6 |  |  |  | 1.6 | 1.8 | 1.6 | 1.5 | 1.2 | 1.6 | 1.5 | unvalued: unmodelled use |  |
| 40 | The Lion Horn of Stormwind (14557) | 1.4 |  |  |  | 1.4 | 1.2 | 1.2 | 1.6 | 0.6 | 1.8 | 1.8 | guide |  |
| 43 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 1.0 | 1.4 | 1.2 | 0.0 | 1.2 | 1.3 | unvalued: unmodelled use |  |
| 47 | Force of Will (11810) | 0.7 | 0.4 |  |  | 1.2 | 1.1 | 1.1 | 1.3 | 0.7 | 1.3 | 1.3 | guide |  |
| 48 | Glimmering Mithril Insignia (10418) | 0.9 |  |  |  | 0.9 | 1.1 | 0.9 | 0.7 | 0.6 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 53 | Hyper-Radiant Flame Reflector (18638) | -0.1 |  |  |  | -0.1 | -0.2 | -0.1 | 0.3 | 0.0 | 0.3 | 0.4 | unvalued: unmodelled use |  |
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

## mainhand (41 of 763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 2.0 | 2.1 | 2.1 |  | 6.2 | 14.4 | 5.8 | 6.3 | 5.8 | 5.9 | 5.7 | top |  |
| 2 | Amalgamation Splitter (280207) | 5.6 | 7.3 |  |  | 12.9 | 13.4 | 12.5 | 11.9 | 12.2 | 13.7 | 13.5 | top, current | yes |
| 3 | Yjn'raathma, Sword of the Still Wind (278224) | 3.7 | 4.7 | -5.6 |  | 2.8 | 9.9 | 2.3 | 2.4 | 2.3 | 2.9 | 2.8 | top |  |
| 4 | Ironfoe (11684) | 0.0 | 21.6 | -12.9 |  | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | top, guide |  |
| 5 | Stormwraith's Talon (278220) | 7.6 |  | -2.5 |  | 5.1 | 7.5 | 4.0 | 7.5 | 6.7 | 5.9 | 6.5 | top |  |
| 6 | Iceblade Hacker (13952) | 0.0 | 33.3 | -26.1 |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | top, guide |  |
| 7 | Quel'Serrar (18348) | 2.0 | 3.0 | 0.2 |  | 5.3 | 5.6 | 5.3 | 5.2 | 4.8 | 5.4 | 5.1 | top, guide |  |
| 8 | Alcor's Sunrazor (14555) | -0.1 | 2.1 | 3.2 |  | 5.2 | 5.2 | 5.3 | 5.5 | 5.3 | 5.5 | 5.6 | top |  |
| 9 | Sacred Glade Talwar (278447) | 5.2 |  | -1.3 |  | 3.9 | 4.6 | 3.7 | 3.5 | 3.6 | 4.6 | 4.4 | top |  |
| 10 | Deceit (228162) | 3.4 |  | 0.7 |  | 4.1 | 4.2 | 3.7 | 3.7 | 3.0 | 4.2 | 3.7 | top |  |
| 11 | Ironwood Blade (279259) | 3.8 |  | -6.4 |  | -2.6 | 4.2 | -2.9 | -2.4 | -3.0 | -2.7 | -2.9 | top, guide |  |
| 12 | Flurry Axe (871) | 0.0 | 15.8 | -11.6 |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top |  |
| 13 | Dreadmire Hatchet (278227) | 3.1 |  | -1.1 |  | 2.0 | 2.7 | 2.1 | 2.2 | 1.9 | 2.2 | 2.1 | top |  |
| 14 | Edge of Obsession (278670) | 5.1 |  | -3.4 |  | 1.7 | 2.2 | 1.3 | 0.8 | 1.1 | 2.6 | 2.4 | top |  |
| 15 | Deathbringer (17068) | 0.0 | 7.1 | -4.6 |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top |  |
| 16 | Felstriker (12590) | 0.0 | 4.8 | -2.6 |  | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | top, guide |  |
| 17 | Pip's Skinner (12709) | 1.4 |  | 0.0 |  | 1.5 | 1.8 | 1.5 | 1.6 | 1.7 | 1.6 | 1.5 | top |  |
| 18 | Beastbreaker (278222) | 2.4 |  | -1.6 |  | 0.8 | 1.3 | 0.8 | 0.9 | 0.7 | 0.9 | 0.8 | top |  |
| 19 | Greenhammer (279261) | 4.9 |  | -10.6 |  | -5.7 | 0.9 | -6.3 | -6.2 | -6.5 | -5.5 | -5.8 | top, guide |  |
| 20 | Deepscar Knucklebreaker (278555) | 3.2 |  | -3.9 |  | -0.6 | 0.7 | -0.8 | 0.1 | -0.1 | -0.3 | -0.1 | top |  |
| 21 | Eskhandar's Right Claw (18203) | 0.0 | 2.5 | -2.8 | 1.0 | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | top |  |
| 22 | Quel'Shalla, the Perfect Darkness (276786) | 2.0 |  | -4.3 |  | -2.3 | -0.4 | -2.7 | -0.9 | -0.7 | -1.9 | -1.0 | top |  |
| 25 | Vis'kag the Bloodletter (17075) | 0.0 | 3.6 | -4.4 |  | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | top |  |
| 30 | Thrash Blade (17705) | 0.0 | 12.8 | -15.1 |  | -2.3 | -2.3 | -2.3 | -2.3 | -2.3 | -2.3 | -2.3 | guide |  |
| 33 | Scaleguard Scimitar (280022) | 5.3 |  | -8.7 |  | -3.3 | -2.6 | -3.4 | -3.2 | -3.6 | -3.2 | -3.3 | guide |  |
| 37 | Krol Blade (2244) | 4.3 |  | -10.0 |  | -5.7 | -3.4 | -6.1 | -4.4 | -4.8 | -5.2 | -4.6 | guide |  |
| 44 | Julie's Dagger (6660) | 0.0 |  | -3.9 |  | -3.9 | -3.9 | -3.9 | -3.9 | -3.9 | -3.9 | -3.9 | unvalued: unmodelled chance on hit |  |
| 47 | Dal'Rend's Sacred Charge (12940) | 3.0 |  | -9.7 |  | -6.7 | -4.7 | -7.1 | -5.5 | -5.7 | -6.3 | -5.6 | guide |  |
| 50 | Cinderedge Crescent (280029) | 3.7 |  | -10.4 |  | -6.7 | -5.3 | -6.9 | -6.1 | -6.4 | -6.4 | -6.2 | guide |  |
| 68 | Silent Fang (13953) | 0.0 |  | -7.4 |  | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | unvalued: unmodelled chance on hit |  |
| 69 | Mirah's Song (15806) | 4.2 |  | -12.5 |  | -8.3 | -7.7 | -8.5 | -8.7 | -8.4 | -7.6 | -7.7 | guide |  |
| 80 | Talon of Tor'Rel (280012) | 1.9 |  | -10.8 |  | -8.8 | -8.5 | -8.8 | -8.7 | -8.8 | -8.7 | -8.9 | guide |  |
| 96 | Enchanted Azsharite Felbane Dagger (10697) | 1.3 |  | -11.0 |  | -9.7 | -9.4 | -9.7 | -9.6 | -9.5 | -9.6 | -9.7 | unvalued: unmodelled use |  |
| 162 | Jang'thraze the Protector (9380) | 0.0 |  | -13.8 |  | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | unvalued: unmodelled use, chance on hit |  |
| 163 | Jang'thraze the Protector (11086) | 0.0 |  | -13.8 |  | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | unvalued: unmodelled use, chance on hit |  |
| 183 | Fist of the Damned (10804) | 0.4 |  | -16.0 |  | -15.6 | -15.7 | -15.7 | -15.6 | -15.9 | -15.6 | -15.6 | unvalued: unmodelled chance on hit |  |
| 192 | Serenity (12781) | 0.0 |  | -17.2 |  | -17.2 | -17.2 | -17.2 | -17.2 | -17.2 | -17.2 | -17.2 | unvalued: unmodelled chance on hit |  |
| 199 | Hurd Smasher (13198) | 0.0 |  | -17.6 |  | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | -17.6 | unvalued: unmodelled chance on hit |  |
| 202 | Demonfork (12621) | 0.0 |  | -17.7 |  | -17.7 | -17.7 | -17.7 | -17.7 | -17.7 | -17.7 | -17.7 | unvalued: unmodelled chance on hit |  |
| 212 | Fist of Stone (17733) | 1.7 |  | -21.3 |  | -19.6 | -19.3 | -19.6 | -19.6 | -20.0 | -19.5 | -19.7 | unvalued: unmodelled chance on hit |  |
| 221 | Fist of Stone (17943) | 0.4 |  | -21.4 |  | -21.1 | -21.0 | -21.1 | -21.1 | -21.2 | -21.0 | -21.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 37.7 |  |  |  | 37.7 | 51.2 | 38.5 | 34.5 | 30.3 | 43.8 | 40.1 | top |  |
| 2 | Evergreen Shield (279262) | 37.6 |  |  |  | 37.6 | 46.5 | 38.3 | 35.7 | 31.6 | 44.0 | 41.3 | top, guide |  |
| 3 | The Immovable Object (19321) | 39.1 |  |  |  | 39.1 | 46.2 | 39.9 | 36.4 | 32.2 | 44.7 | 41.6 | top, current |  |
| 4 | Bulwark of Lost Seasons (278216) | 38.9 |  |  |  | 38.9 | 46.0 | 39.8 | 35.8 | 30.6 | 45.6 | 41.9 | top |  |
| 5 | Barrow Bastion (278992) | 38.4 |  |  |  | 38.4 | 45.0 | 38.8 | 35.1 | 30.0 | 44.7 | 40.8 | top |  |
| 6 | Intricately Runed Shield (18696) | 35.6 |  |  |  | 35.6 | 42.1 | 36.4 | 33.2 | 29.5 | 40.8 | 38.0 | top, guide |  |
| 7 | Barrier Shield (18499) | 35.1 |  |  |  | 35.1 | 41.8 | 35.9 | 32.7 | 28.5 | 40.6 | 37.4 | top, guide |  |
| 8 | Observer's Shield (18485) | 29.7 |  |  |  | 29.7 | 41.6 | 30.2 | 27.1 | 23.8 | 34.4 | 31.5 | top, guide |  |
| 9 | Petrified Bark Shield (18352) | 34.2 |  |  |  | 34.2 | 40.5 | 35.0 | 31.9 | 28.4 | 39.2 | 36.6 | top |  |
| 10 | Bloodfur Bulwark (280063) | 33.9 |  |  |  | 33.9 | 40.4 | 34.6 | 31.4 | 27.2 | 39.2 | 35.8 | top, guide |  |
| 11 | Avalanchion's Stony Hide (18673) | 33.2 |  |  |  | 33.2 | 39.5 | 34.1 | 30.8 | 27.1 | 38.3 | 35.4 | top, guide |  |
| 12 | Dreadguard's Protector (18756) | 32.4 |  |  |  | 32.4 | 39.0 | 33.4 | 30.1 | 26.9 | 37.7 | 34.8 | top, guide |  |
| 13 | Raptorscale Bulwark (280014) | 32.1 |  |  |  | 32.1 | 38.8 | 33.0 | 29.9 | 26.7 | 37.6 | 34.6 | top |  |
| 14 | Fatebound Buckler (279831) | 32.6 |  |  |  | 32.6 | 38.7 | 33.3 | 30.2 | 27.1 | 37.6 | 35.0 | top |  |
| 15 | Triumphant Shield of the Tiger (15687, suffix 699) | 32.1 |  |  |  | 32.1 | 38.2 | 32.7 | 29.3 | 26.8 | 37.7 | 35.0 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 697) | 32.0 |  |  |  | 32.0 | 38.0 | 32.6 | 29.1 | 26.6 | 37.5 | 34.8 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 697) | 32.0 |  |  |  | 32.0 | 38.0 | 32.6 | 29.1 | 26.6 | 37.5 | 34.8 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 697) | 32.0 |  |  |  | 32.0 | 38.0 | 32.6 | 29.1 | 26.6 | 37.5 | 34.8 | top |  |
| 19 | Draconian Deflector (12602) | 31.9 |  |  |  | 31.9 | 37.6 | 32.6 | 29.6 | 25.0 | 37.7 | 34.8 | top, guide |  |
| 20 | Mercurial Guard of the Tiger (10158, suffix 697) | 31.5 |  |  |  | 31.5 | 37.4 | 32.0 | 28.6 | 26.2 | 36.9 | 34.2 | top |  |
| 21 | Darrowshire Strongguard (14002) | 31.3 |  |  |  | 31.3 | 37.2 | 32.1 | 28.8 | 24.8 | 36.7 | 33.7 | top |  |
| 25 | Demon Guard of the Tiger (10366, suffix 696) | 30.7 |  |  |  | 30.7 | 36.5 | 31.3 | 27.9 | 25.5 | 36.0 | 33.3 | top |  |
| 29 | Heroic Guard of the Tiger (15887, suffix 696) | 30.4 |  |  |  | 30.4 | 36.2 | 31.0 | 27.7 | 25.3 | 35.7 | 33.1 | top |  |
| 46 | Blackskull Shield (1169) | 27.7 |  |  |  | 27.7 | 33.7 | 27.8 | 27.3 | 24.1 | 32.4 | 30.3 | guide |  |

## ranged (37 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 2.6 |  |  |  | 2.6 | 9.8 | 2.2 | 2.7 | 2.4 | 2.4 | 2.2 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 2.5 |  |  |  | 2.5 | 9.6 | 2.1 | 2.6 | 2.2 | 2.2 | 2.1 | top |  |
| 3 | Satyr's Bow (18323) | 0.9 |  |  |  | 0.9 | 7.1 | 0.6 | 1.0 | 0.8 | 0.6 | 0.6 | top, guide |  |
| 4 | Blackcrow (12651) | 1.4 |  |  |  | 1.4 | 7.0 | 1.1 | 1.3 | 1.2 | 1.3 | 1.3 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 2.1 |  |  |  | 2.1 | 5.5 | 1.9 | 2.2 | 2.0 | 2.0 | 1.9 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 3.3 |  |  |  | 3.3 | 4.3 | 2.9 | 3.4 | 3.5 | 3.9 | 4.2 | top, guide |  |
| 7 | Eaglehorn Long Bow (13023) | 3.6 |  |  |  | 3.6 | 3.9 | 3.3 | 3.0 | 3.2 | 4.2 | 4.1 | top |  |
| 8 | Bloodseeker (19107) | 3.5 |  |  |  | 3.5 | 3.9 | 3.3 | 3.2 | 3.4 | 4.0 | 3.9 | top, guide |  |
| 9 | Ancient Bone Bow (18680) | 3.3 |  |  |  | 3.3 | 3.5 | 3.0 | 2.6 | 3.0 | 3.9 | 3.8 | top |  |
| 10 | Assassin's Throwing Axe (21135) | 3.3 |  |  |  | 3.3 | 3.5 | 3.0 | 2.6 | 3.0 | 3.9 | 3.8 | top |  |
| 11 | Escape Plan (287026) | 3.3 |  |  |  | 3.3 | 3.5 | 3.0 | 2.6 | 3.0 | 3.9 | 3.8 | top |  |
| 12 | Dragonslayer's Javelin (228165) | 2.6 |  |  |  | 2.6 | 3.9 | 2.4 | 3.3 | 3.1 | 2.9 | 3.2 | top |  |
| 13 | Heartseeking Crossbow (13040) | 3.3 |  |  |  | 3.3 | 3.6 | 3.1 | 2.7 | 2.9 | 3.9 | 3.7 | top |  |
| 14 | Truesight Rifle (280083) | 2.4 |  |  |  | 2.4 | 3.5 | 2.2 | 3.0 | 2.8 | 2.6 | 2.9 | top, guide |  |
| 15 | Gryphonwing Long Bow (13022) | 3.0 |  |  |  | 3.0 | 3.3 | 2.8 | 2.5 | 2.7 | 3.5 | 3.4 | top |  |
| 16 | Guttbuster (13139) | 2.9 |  |  |  | 2.9 | 3.2 | 2.7 | 2.5 | 2.7 | 3.4 | 3.3 | top |  |
| 17 | Carapace Spine Crossbow (18738) | 2.9 |  |  |  | 2.9 | 3.2 | 2.8 | 2.6 | 2.5 | 3.3 | 3.1 | top |  |
| 18 | Archstrike Bow of the Beast (15289, suffix 990031) | 2.8 |  |  |  | 2.8 | 3.2 | 2.7 | 2.6 | 2.5 | 3.1 | 3.0 | top |  |
| 18 | Archstrike Bow of the Tiger (15289, suffix 684) | 2.8 |  |  |  | 2.8 | 3.2 | 2.7 | 2.6 | 2.7 | 3.3 | 3.2 | top |  |
| 19 | Hawkeye Bow of Agility (15296, suffix 168) | 2.7 |  |  |  | 2.7 | 2.9 | 2.5 | 2.1 | 2.4 | 3.2 | 3.1 | top |  |
| 19 | Hawkeye Bow of the Beast (15296, suffix 990031) | 2.8 |  |  |  | 2.8 | 3.2 | 2.7 | 2.6 | 2.5 | 3.1 | 3.0 | top |  |
| 19 | Hawkeye Bow of the Tiger (15296, suffix 682) | 2.7 |  |  |  | 2.7 | 3.0 | 2.5 | 2.4 | 2.5 | 3.1 | 3.0 | top |  |
| 20 | Outrider's Bow (19558) | 2.8 |  |  |  | 2.8 | 3.1 | 2.6 | 2.5 | 2.3 | 3.1 | 2.9 | top |  |
| 21 | Gorewood Bow (16996) | 2.7 |  |  |  | 2.7 | 3.0 | 2.6 | 2.5 | 2.3 | 2.9 | 2.7 | top, guide |  |
| 22 | Ogre Toothpick Shooter (18482) | 2.6 |  |  |  | 2.6 | 2.8 | 2.4 | 2.2 | 2.2 | 3.0 | 2.8 | top |  |
| 23 | Noggle's Razorblade (287076) | 2.4 |  |  |  | 2.4 | 2.7 | 2.3 | 2.0 | 2.3 | 2.9 | 2.8 | top |  |
| 24 | Blasthorn Bow of Agility (15288, suffix 167) | 2.4 |  |  |  | 2.4 | 2.6 | 2.2 | 1.9 | 2.2 | 2.9 | 2.8 | top |  |
| 24 | Blasthorn Bow of the Beast (15288, suffix 990159) | 2.4 |  |  |  | 2.4 | 2.7 | 2.3 | 2.2 | 2.1 | 2.6 | 2.5 | top |  |
| 24 | Blasthorn Bow of the Tiger (15288, suffix 681) | 2.4 |  |  |  | 2.4 | 2.7 | 2.2 | 2.1 | 2.3 | 2.7 | 2.6 | top |  |
| 25 | Quillfire Bow of the Tiger (15295, suffix 681) | 2.4 |  |  |  | 2.4 | 2.7 | 2.2 | 2.1 | 2.3 | 2.7 | 2.6 | top |  |
| 26 | Burnside Rifle of Agility (15324, suffix 167) | 2.4 |  |  |  | 2.4 | 2.6 | 2.2 | 1.9 | 2.2 | 2.9 | 2.8 | top |  |
| 26 | Burnside Rifle of the Beast (15324, suffix 990159) | 2.4 |  |  |  | 2.4 | 2.7 | 2.3 | 2.2 | 2.1 | 2.6 | 2.5 | top |  |
| 26 | Burnside Rifle of the Tiger (15324, suffix 681) | 2.4 |  |  |  | 2.4 | 2.7 | 2.2 | 2.1 | 2.3 | 2.7 | 2.6 | top |  |
| 27 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 2.4 |  |  |  | 2.4 | 2.7 | 2.3 | 2.2 | 2.1 | 2.6 | 2.5 | top |  |
| 28 | Buriza-Do Kyanon (278957) | 2.4 |  |  |  | 2.4 | 2.6 | 2.2 | 1.9 | 2.2 | 2.9 | 2.8 | top |  |
| 29 | Starlight Throwing Knives (278540) | 2.4 |  |  |  | 2.4 | 2.8 | 2.4 | 2.7 | 2.1 | 2.7 | 2.7 | top |  |
| 31 | Ankle Slicers (284587) | 2.3 |  |  |  | 2.3 | 2.7 | 2.3 | 2.3 | 2.1 | 2.4 | 2.2 | top |  |

