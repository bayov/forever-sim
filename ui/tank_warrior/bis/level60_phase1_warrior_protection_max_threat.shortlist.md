# Shortlist: warrior_protection_max_threat

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `08ba5d428f1903a509fb`, in 12m35s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 50.1% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 322.0 (below 440 Defense), miss+dodge+parry+block 50.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 5.1453, Crit 3.7182, MeleeHaste 3.4941, Parry 2.1611, Dodge 1.9261, Hit 0.5320
- below 8% hit: Hit 8.4143, Expertise 7.8768, Crit 3.8569, MeleeHaste 1.2746, Parry 1.0904, Dodge 1.0570
- above 8% hit: Expertise 5.2585, MeleeHaste 4.0888, Crit 3.7831, Parry 2.2077, Dodge 1.8692, Hit 0.7977
- below 440 Defense: Expertise 6.4291, Crit 3.4890, MeleeHaste 2.6879, Parry 0.6245, Dodge 0.5038, Block -0.4414
- above 440 Defense: Expertise 5.8384, Crit 3.1095, MeleeHaste 2.3596, Parry 1.5818, Dodge 1.4132, Hit 0.6902
- below uncrushable: Expertise 4.4919, Crit 3.5328, MeleeHaste 2.9555, Parry 1.8775, Dodge 1.6836, Block 0.6062
- above uncrushable: Expertise 4.3899, Crit 3.6688, MeleeHaste 3.3259, Parry 0.9172, Dodge 0.8863, Hit 0.5371

## head (42 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 18.7 |  |  |  | 18.7 | 35.6 | 19.8 | 17.2 | 17.3 | 18.9 | 18.7 | top, current | yes |
| 2 | Thaloruun, Crown of the Wild King (278488) | 28.4 |  |  |  | 28.4 | 33.0 | 29.0 | 28.2 | 27.7 | 28.4 | 27.1 | top |  |
| 3 | Hood of Fractured Halls (278972) | 17.3 |  |  |  | 17.3 | 32.3 | 18.2 | 15.8 | 17.0 | 18.4 | 16.9 | top |  |
| 4 | Greathelm of Glory (280910) | 25.6 |  |  | 2.2 | 27.8 | 32.0 | 28.5 | 26.9 | 26.4 | 27.2 | 25.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Helm of the Unbreakable (278315) | 25.3 |  |  |  | 25.3 | 30.4 | 26.0 | 25.1 | 24.4 | 24.8 | 23.4 | top |  |
| 6 | Greathelm of the Colossus (278258) | 18.7 |  |  |  | 18.7 | 29.1 | 19.3 | 17.8 | 18.2 | 19.7 | 19.0 | top |  |
| 7 | Crown of the Crescent Hunt (278302) | 17.7 |  |  |  | 17.7 | 28.8 | 18.5 | 14.9 | 16.2 | 18.9 | 16.7 | top |  |
| 8 | Helm of Glory (280904) | 24.9 |  |  | 2.6 | 27.5 | 27.7 | 28.5 | 25.6 | 25.0 | 27.6 | 27.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Helm of the Executioner (22411) | 13.6 |  |  |  | 13.6 | 27.3 | 14.2 | 12.5 | 12.9 | 14.4 | 13.7 | top, guide |  |
| 10 | Mask of Festering Madness (278237) | 16.3 |  |  |  | 16.3 | 26.9 | 17.0 | 14.4 | 15.4 | 17.3 | 15.4 | top |  |
| 11 | Helm of the Empty Vessel (278432) | 21.0 |  |  |  | 21.0 | 26.3 | 21.4 | 21.6 | 20.9 | 21.0 | 20.2 | top |  |
| 12 | Stalwart Helm (250599) | 9.8 |  |  |  | 9.8 | 26.2 | 10.7 | 8.6 | 9.4 | 10.3 | 9.9 | top |  |
| 13 | Mask of the Unforgiven (13404) | 9.8 |  |  |  | 9.8 | 25.4 | 10.6 | 8.1 | 8.5 | 9.7 | 9.1 | top, guide |  |
| 14 | Roostkeeper's Visage (278273) | 20.0 |  |  |  | 20.0 | 23.1 | 20.5 | 19.5 | 19.2 | 19.5 | 18.2 | top |  |
| 15 | Crown of Heroism (226860) | 18.9 |  |  | 1.6 | 20.4 | 22.9 | 20.6 | 19.3 | 18.9 | 21.1 | 20.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Helm of Wrath (16963) | 21.2 |  |  |  | 21.2 | 22.5 | 21.7 | 18.6 | 18.6 | 21.5 | 19.9 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 17 | Starsong Circlet (278457) | 6.6 |  |  |  | 6.6 | 22.2 | 7.1 | 6.0 | 6.0 | 7.1 | 6.5 | top |  |
| 18 | Scarlet Executioner's Guise (284086) | 8.2 |  |  |  | 8.2 | 20.9 | 8.8 | 8.0 | 8.7 | 8.5 | 8.4 | top |  |
| 19 | Crown of the Blackmaw (278960) | 18.7 |  |  |  | 18.7 | 20.9 | 19.0 | 17.5 | 17.2 | 19.3 | 18.8 | top |  |
| 20 | Outlaw's Collar (279253) | 18.9 |  |  |  | 18.9 | 20.5 | 19.1 | 16.9 | 16.7 | 19.6 | 18.2 | top, guide |  |
| 21 | Faceguard of Heroism (226869) | 17.8 |  |  | 1.6 | 19.4 | 20.4 | 19.8 | 17.2 | 17.4 | 19.8 | 18.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Helm of Valor (16731) | 16.3 |  |  | 1.5 | 17.8 | 19.7 | 18.0 | 16.4 | 16.6 | 18.7 | 17.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Mask of the Dreadmother (278936) | 18.1 |  |  |  | 18.1 | 18.5 | 18.7 | 15.8 | 16.4 | 18.5 | 16.7 | top |  |
| 26 | Helm of Narv (2245) | 16.4 |  |  |  | 16.4 | 18.1 | 16.5 | 14.7 | 15.1 | 17.4 | 15.8 | top |  |
| 28 | Warbear Helm (252485) | 15.8 |  |  |  | 15.8 | 18.0 | 15.9 | 14.8 | 15.1 | 16.8 | 15.5 | top |  |
| 29 | Dinofrill Casque (280019) | 16.1 |  |  |  | 16.1 | 17.4 | 16.3 | 14.2 | 14.2 | 16.8 | 15.5 | top |  |
| 31 | Defias Enforcer's Mask (287019) | 12.7 |  |  |  | 12.7 | 16.8 | 12.8 | 13.8 | 13.2 | 12.5 | 12.0 | guide: set not in the sim |  |
| 32 | Savage Gladiator Helm (11729) | 12.8 |  |  | 2.4 | 15.2 | 16.7 | 15.3 | 14.0 | 14.2 | 16.0 | 14.9 | set partner |  |
| 33 | Exalted Helmet of the Tiger (14979, suffix 723) | 15.9 |  |  |  | 15.9 | 16.7 | 16.5 | 14.2 | 15.0 | 16.7 | 15.4 | top |  |
| 36 | Lightforge Helm (16727) | 14.3 |  |  | 0.2 | 14.5 | 16.1 | 14.8 | 13.2 | 13.4 | 15.3 | 14.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Imperial Plate Helm (12427) | 11.8 |  |  | 1.8 | 13.6 | 15.2 | 13.8 | 12.9 | 12.9 | 14.2 | 13.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 42 | Enchanted Thorium Helm (12620) | 14.8 |  |  |  | 14.8 | 15.1 | 15.2 | 12.6 | 12.8 | 15.0 | 13.8 | guide |  |
| 47 | Shadowcraft Cap (16707) | 12.6 |  |  | 1.2 | 13.8 | 14.9 | 14.0 | 12.4 | 12.9 | 14.6 | 13.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Beaststalker's Cap (16677) | 12.7 |  |  | 1.2 | 13.9 | 14.8 | 14.1 | 12.1 | 12.6 | 14.7 | 13.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Coif of Elements (16667) | 6.8 |  |  | 0.2 | 7.0 | 8.0 | 7.1 | 6.5 | 6.5 | 7.4 | 7.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Wildheart Cowl (16720) | 4.5 |  |  | 1.2 | 5.7 | 6.5 | 5.7 | 5.5 | 5.5 | 6.0 | 5.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Mask (16698) | 3.1 |  |  | 0.2 | 3.3 | 4.0 | 3.2 | 3.1 | 3.0 | 3.6 | 3.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Devout Crown (16693) | 2.8 |  |  | 0.2 | 3.0 | 3.6 | 2.9 | 2.8 | 2.7 | 3.2 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Crown (16686) | 2.3 |  |  | 0.2 | 2.5 | 3.0 | 2.5 | 2.3 | 2.3 | 2.7 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | The Postmaster's Band (13390) | 2.3 |  |  | 0.0 | 2.3 | 2.8 | 2.3 | 2.1 | 2.1 | 2.5 | 2.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 0.6 |  |  |  | 0.6 | 0.7 | 0.7 | 0.5 | 0.5 | 0.7 | 0.6 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gorget of Remorse (278475) | 12.4 |  |  |  | 12.4 | 20.6 | 12.6 | 13.9 | 13.4 | 12.0 | 11.7 | top, current | yes |
| 2 | Hunter's Trophy (278980) | 6.5 |  |  |  | 6.5 | 19.5 | 7.0 | 5.5 | 6.3 | 7.0 | 6.1 | top |  |
| 3 | Locket of Forbidden Love (279498) | 15.6 |  |  |  | 15.6 | 18.9 | 15.8 | 15.9 | 14.9 | 15.0 | 14.4 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 7.8 |  |  |  | 7.8 | 16.1 | 8.1 | 6.9 | 7.0 | 7.9 | 7.6 | top |  |
| 5 | Skywarden Pendant (278298) | 7.6 |  |  |  | 7.6 | 15.7 | 8.0 | 6.5 | 7.0 | 7.9 | 7.1 | top |  |
| 6 | Great Bear's Mark (278323) | 12.0 |  |  |  | 12.0 | 15.1 | 12.3 | 12.7 | 12.2 | 11.4 | 10.8 | top |  |
| 7 | Horn of Ve'han (275736) | 3.6 |  |  |  | 3.6 | 13.6 | 4.1 | 2.7 | 3.2 | 3.6 | 3.1 | top, guide |  |
| 8 | Beads of Ogre Might (22150) | 4.2 |  |  |  | 4.2 | 12.7 | 4.4 | 4.0 | 4.4 | 4.4 | 4.2 | top, guide |  |
| 9 | Star of Mystaria (12103) | 1.8 |  |  |  | 1.8 | 12.4 | 2.1 | 1.5 | 1.9 | 2.0 | 1.8 | top |  |
| 10 | Pendant of Celerity (22340) | 3.8 |  |  |  | 3.8 | 11.6 | 4.2 | 3.0 | 3.7 | 4.0 | 3.5 | top, guide |  |
| 11 | Sentimental Locket (276740) | 2.8 |  |  |  | 2.8 | 11.2 | 3.1 | 2.8 | 3.0 | 2.8 | 2.7 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 2.6 |  |  |  | 2.6 | 11.1 | 2.7 | 2.3 | 2.6 | 2.8 | 2.6 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 10.2 |  |  |  | 10.2 | 10.9 | 10.5 | 9.3 | 9.8 | 10.9 | 9.7 | top, guide |  |
| 14 | Riptide Pendant (278933) | 9.5 |  |  |  | 9.5 | 10.7 | 9.6 | 9.5 | 9.1 | 9.6 | 9.6 | top |  |
| 15 | Eskhandar's Collar (18205) | 7.9 |  |  | 1.4 | 9.3 | 10.3 | 9.3 | 9.1 | 8.7 | 9.4 | 9.3 | top |  |
| 16 | Nacreous Shell Necklace (22403) | 1.6 |  |  |  | 1.6 | 9.9 | 1.8 | 1.4 | 1.7 | 1.8 | 1.6 | top |  |
| 17 | King's Covenant (278495) | 0.6 |  |  |  | 0.6 | 9.3 | 0.9 | 0.4 | 0.8 | 0.6 | 0.6 | top |  |
| 18 | Oath of Elune (278538) | 8.1 |  |  |  | 8.1 | 7.6 | 8.2 | 6.0 | 7.0 | 7.9 | 6.6 | top |  |
| 19 | Seed of Unreason (278271) | 7.5 |  |  |  | 7.5 | 8.1 | 7.7 | 7.4 | 7.2 | 7.4 | 7.5 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 7.1 |  |  |  | 7.1 | 8.0 | 7.1 | 6.6 | 6.8 | 7.5 | 6.9 | top |  |
| 21 | Whisperchain Amulet (278453) | 6.3 |  |  |  | 6.3 | 7.4 | 6.3 | 6.2 | 5.4 | 6.2 | 6.2 | top |  |
| 22 | Evil Eye Pendant (18381) | 6.8 |  |  |  | 6.8 | 5.6 | 7.3 | 5.0 | 5.6 | 6.7 | 5.5 | top |  |
| 23 | Shockseed Amulet (278546) | 6.1 |  |  |  | 6.1 | 7.1 | 6.2 | 5.9 | 5.2 | 6.1 | 6.0 | top |  |
| 24 | Scout's Medallion (19534) | 6.5 |  |  |  | 6.5 | 6.8 | 6.6 | 5.6 | 5.9 | 6.9 | 6.0 | top |  |
| 25 | Mark of Fordring (15411) | 6.4 |  |  |  | 6.4 | 6.9 | 6.6 | 6.3 | 6.1 | 6.3 | 6.4 | top, guide |  |
| 26 | Conqueror's Medallion (12059) | 5.9 |  |  |  | 5.9 | 6.7 | 5.9 | 5.6 | 5.8 | 6.2 | 5.8 | top |  |
| 27 | Woven Ivy Necklace (19159) | 6.0 |  |  |  | 6.0 | 6.6 | 6.1 | 5.5 | 5.7 | 6.4 | 5.8 | top |  |
| 28 | Talisman of Evasion (13177) | 6.2 |  |  |  | 6.2 | 4.3 | 6.4 | 3.5 | 4.8 | 5.8 | 4.2 | top |  |
| 29 | Prismatic Pendant of the Tiger (12048, suffix 697) | 6.1 |  |  |  | 6.1 | 6.3 | 6.3 | 5.6 | 6.0 | 6.4 | 5.8 | top |  |
| 30 | Vermilion Necklace of the Tiger (12027, suffix 696) | 5.7 |  |  |  | 5.7 | 6.0 | 6.0 | 5.3 | 5.7 | 6.0 | 5.5 | top |  |
| 31 | Granite Necklace of the Tiger (12036, suffix 696) | 5.7 |  |  |  | 5.7 | 6.0 | 6.0 | 5.3 | 5.7 | 6.0 | 5.5 | top |  |
| 33 | Will of the Martyr (17044) | 4.7 |  |  |  | 4.7 | 5.6 | 4.7 | 4.8 | 4.8 | 5.0 | 4.8 | guide |  |
| 52 | Medallion of Grand Marshal Morris (13091) | 3.9 |  |  |  | 3.9 | 2.6 | 4.1 | 2.4 | 2.7 | 3.4 | 2.7 | guide |  |
| 70 | Lei of Lilies (1315) | 1.6 |  |  |  | 1.6 | 2.1 | 1.5 | 1.5 | 1.4 | 1.7 | 1.6 | unvalued: unmodelled use |  |

## shoulder (43 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 23.2 |  |  | 2.6 | 25.8 | 30.3 | 26.3 | 25.5 | 25.3 | 26.1 | 24.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Thundercrest Pauldrons (278297) | 26.4 |  |  |  | 26.4 | 30.0 | 27.3 | 25.3 | 25.3 | 26.2 | 24.4 | top |  |
| 3 | Pit Lord Pauldrons (278613) | 24.6 |  |  |  | 24.6 | 29.5 | 25.4 | 24.7 | 24.1 | 23.8 | 22.6 | top |  |
| 4 | Pauldrons of Glory (280909) | 22.0 |  |  | 2.2 | 24.2 | 28.1 | 24.8 | 23.7 | 23.2 | 23.7 | 22.4 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Pauldrons of Shattered Summits (278915) | 18.1 |  |  |  | 18.1 | 28.0 | 18.9 | 16.8 | 16.8 | 18.3 | 18.2 | top |  |
| 6 | Shoulders of Glory (273946) | 20.4 |  |  | 2.6 | 23.0 | 27.0 | 23.4 | 22.8 | 22.6 | 23.3 | 22.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Pauldrons of Glory (273950) | 18.4 |  |  | 2.2 | 20.6 | 23.6 | 21.1 | 19.9 | 19.6 | 20.2 | 19.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Defiler's Plate Spaulders (20212) | 18.8 |  |  | 1.5 | 20.3 | 22.0 | 20.7 | 18.5 | 19.0 | 21.3 | 19.9 | top |  |
| 9 | Doomwarden Spaulders (278987) | 18.3 |  |  |  | 18.3 | 21.9 | 18.8 | 18.4 | 17.9 | 17.6 | 16.5 | top |  |
| 10 | Spaulders of the King's Hunt (278410) | 12.5 |  |  |  | 12.5 | 21.9 | 13.1 | 10.6 | 11.4 | 13.4 | 11.9 | top |  |
| 11 | Pauldrons of Zin-Azshari (278526) | 17.3 |  |  |  | 17.3 | 21.5 | 17.7 | 17.7 | 17.2 | 17.3 | 16.7 | top |  |
| 12 | Drake Root Pauldrons (278394) | 18.6 |  |  |  | 18.6 | 20.2 | 19.2 | 16.9 | 17.4 | 19.7 | 18.3 | top |  |
| 13 | Lightforge Spaulders (16729) | 11.5 |  |  | 0.2 | 11.7 | 20.0 | 12.2 | 10.5 | 10.9 | 12.4 | 11.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Savage Gladiator Shoulders (277117) | 8.4 |  |  | 2.4 | 10.8 | 19.9 | 11.1 | 10.2 | 10.5 | 11.3 | 10.9 | top, guide |  |
| 15 | Deepburn Mantle (278946) | 7.1 |  |  |  | 7.1 | 19.6 | 7.5 | 6.4 | 6.4 | 7.2 | 7.1 | top |  |
| 16 | Defiler's Lamellar Spaulders (20184) | 18.0 |  |  |  | 18.0 | 19.5 | 18.5 | 16.2 | 16.8 | 19.0 | 17.6 | top |  |
| 17 | Auroral Epaulets (278607) | 2.6 |  |  |  | 2.6 | 19.2 | 3.2 | 2.0 | 2.7 | 2.8 | 2.6 | top |  |
| 18 | Spaulders of Lost Paths (278421) | 10.5 |  |  |  | 10.5 | 19.1 | 10.9 | 9.0 | 9.7 | 11.2 | 9.9 | top |  |
| 19 | Twin Fang Mantle (278660) | 13.6 |  |  |  | 13.6 | 19.0 | 14.0 | 12.7 | 13.2 | 14.4 | 13.3 | top |  |
| 20 | Truestrike Shoulders (12927) | 6.2 |  |  |  | 6.2 | 18.8 | 6.6 | 5.8 | 6.3 | 6.6 | 6.2 | top, guide |  |
| 21 | Darkspear Spaulders (272108) | 16.6 |  |  |  | 16.6 | 18.7 | 16.8 | 15.4 | 14.9 | 17.2 | 16.6 | top |  |
| 22 | Darkspear Epaulets (272106) | 17.5 |  |  |  | 17.5 | 18.2 | 18.0 | 15.2 | 15.5 | 18.3 | 16.7 | top |  |
| 24 | Spaulders of Heroism (226858) | 15.0 |  |  | 1.6 | 16.6 | 18.1 | 17.0 | 15.1 | 15.4 | 17.5 | 16.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Mantle of Desire (278968) | 16.7 |  |  |  | 16.7 | 15.8 | 17.8 | 15.3 | 15.2 | 16.7 | 16.8 | top |  |
| 26 | Pauldrons of Heroism (226867) | 15.6 |  |  | 1.6 | 17.2 | 17.8 | 17.7 | 15.1 | 15.5 | 17.7 | 16.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 27 | Defiler's Leather Shoulders (20194) | 14.3 |  |  | 1.5 | 15.8 | 17.0 | 16.1 | 14.4 | 14.9 | 16.6 | 15.3 | top |  |
| 29 | Darkspear Pauldrons (272105) | 15.9 |  |  |  | 15.9 | 16.5 | 16.3 | 13.8 | 14.1 | 16.5 | 15.0 | top |  |
| 30 | Spaulders of Valor (16733) | 14.2 |  |  | 1.5 | 15.7 | 16.4 | 16.1 | 13.9 | 14.2 | 16.2 | 15.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Spaulders of Containment (287022) | 12.4 |  |  |  | 12.4 | 16.3 | 12.5 | 13.3 | 12.7 | 12.1 | 11.7 | guide |  |
| 36 | Defiler's Chain Pauldrons (20158) | 12.5 |  |  | 1.5 | 14.0 | 14.9 | 14.3 | 12.2 | 12.7 | 14.8 | 13.4 | set partner |  |
| 40 | Ebonsteel Spaulders (12557) | 13.1 |  |  |  | 13.1 | 14.3 | 13.4 | 11.6 | 11.8 | 13.8 | 12.8 | guide |  |
| 45 | Shadowcraft Spaulders (16708) | 10.0 |  |  | 1.2 | 11.2 | 13.1 | 11.5 | 9.6 | 10.3 | 11.8 | 10.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Imperial Plate Shoulders (12428) | 8.6 |  |  | 1.8 | 10.4 | 11.5 | 10.5 | 9.8 | 9.8 | 10.8 | 10.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Sentinel's Pauldrons (250577) | 10.6 |  |  |  | 10.6 | 10.1 | 11.1 | 8.6 | 8.9 | 10.5 | 9.5 | guide |  |
| 75 | Beaststalker's Mantle (16679) | 9.0 |  |  | 1.2 | 10.2 | 11.0 | 10.3 | 9.0 | 9.2 | 10.8 | 9.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Stormshroud Shoulders (15058) | 8.8 |  |  | 0.3 | 9.2 | 9.0 | 9.1 | 7.2 | 7.7 | 9.0 | 8.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 98 | Defias Enforcer's Shoulderpads (276741) | 8.0 |  |  |  | 8.0 | 9.1 | 8.1 | 7.8 | 7.6 | 8.2 | 8.0 | unvalued: set not in the sim |  |
| 129 | Pauldrons of Elements (16669) | 6.4 |  |  | 0.2 | 6.6 | 7.7 | 6.7 | 6.2 | 6.0 | 7.0 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Wildheart Spaulders (16718) | 2.7 |  |  | 1.2 | 3.9 | 4.4 | 3.9 | 3.6 | 3.6 | 4.1 | 3.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Dreadmist Mantle (16701) | 2.9 |  |  | 0.2 | 3.1 | 3.8 | 3.0 | 2.9 | 2.8 | 3.3 | 3.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Magister's Mantle (16689) | 1.6 |  |  | 0.2 | 1.8 | 2.1 | 1.8 | 1.7 | 1.6 | 1.9 | 1.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Mantle (16695) | 1.3 |  |  | 0.2 | 1.5 | 1.7 | 1.5 | 1.4 | 1.3 | 1.6 | 1.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | 0.5 | 0.5 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## back (32 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 8.6 |  |  |  | 8.6 | 19.3 | 9.2 | 7.2 | 8.1 | 9.2 | 8.1 | top |  |
| 2 | Cloak of the Verdant Conclave (278446) | 14.8 |  |  |  | 14.8 | 18.9 | 15.2 | 15.9 | 15.1 | 13.6 | 12.8 | top |  |
| 3 | Cloak of the Unerring (278412) | 9.2 |  |  |  | 9.2 | 18.2 | 9.6 | 8.7 | 9.3 | 9.8 | 9.1 | top, current | yes |
| 4 | Eskhandar's Pelt (18204) | 8.0 |  |  | 1.4 | 9.4 | 18.1 | 9.7 | 8.9 | 8.9 | 9.5 | 9.4 | top |  |
| 5 | Regent's Veil (278550) | 7.2 |  |  |  | 7.2 | 15.7 | 7.5 | 6.4 | 6.7 | 7.4 | 6.8 | top |  |
| 6 | Howler's Furs (272414) | 5.2 |  |  |  | 5.2 | 13.8 | 5.5 | 5.0 | 5.4 | 5.5 | 5.2 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 4.0 |  |  |  | 4.0 | 12.6 | 4.2 | 3.5 | 3.8 | 4.3 | 4.0 | top, guide |  |
| 8 | Astral Veil (278539) | 2.7 |  |  |  | 2.7 | 11.9 | 2.9 | 2.3 | 2.6 | 2.9 | 2.7 | top |  |
| 9 | Decayer's Drape (278270) | 2.9 |  |  |  | 2.9 | 11.5 | 3.3 | 2.7 | 2.6 | 3.1 | 2.8 | top |  |
| 10 | Drape of the Black Thorn (278215) | 9.4 |  |  |  | 9.4 | 10.5 | 9.4 | 9.1 | 8.7 | 9.5 | 9.4 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 8.7 |  |  |  | 8.7 | 9.6 | 8.9 | 8.1 | 8.4 | 9.2 | 8.5 | top |  |
| 12 | Phantom Commander Cloak (278259) | 9.0 |  |  |  | 9.0 | 9.1 | 9.4 | 7.7 | 8.4 | 9.6 | 8.3 | top |  |
| 13 | Shifting Cloak (18511) | 9.2 |  |  |  | 9.2 | 8.6 | 9.3 | 6.7 | 8.0 | 9.5 | 7.6 | top, guide |  |
| 14 | Cloak of Flames (3475) | 1.0 |  |  |  | 1.0 | 8.9 | 1.3 | 0.7 | 1.1 | 1.1 | 1.1 | top |  |
| 15 | Arcanoweave Cloak (272411) | 1.0 |  |  |  | 1.0 | 8.9 | 1.3 | 0.7 | 1.1 | 1.1 | 1.0 | top |  |
| 16 | Pale Moon Cloak (18734) | 5.3 |  |  |  | 5.3 | 8.9 | 5.4 | 5.4 | 5.2 | 5.5 | 5.3 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 7.5 |  |  |  | 7.5 | 8.4 | 7.6 | 6.9 | 7.1 | 8.0 | 7.3 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 7.4 |  |  |  | 7.4 | 8.4 | 7.5 | 7.2 | 7.4 | 7.8 | 7.3 | top |  |
| 19 | Drape of the Black March (278917) | 7.4 |  |  |  | 7.4 | 8.0 | 7.5 | 6.9 | 6.3 | 7.3 | 7.3 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 3.3 |  |  |  | 3.3 | 7.9 | 3.4 | 3.0 | 3.0 | 3.6 | 3.3 | top, guide |  |
| 21 | Cape of the Black Baron (13340) | 7.4 |  |  |  | 7.4 | 7.6 | 7.7 | 6.6 | 7.1 | 7.8 | 7.0 | top |  |
| 23 | Fel Cape (279269) | 6.8 |  |  |  | 6.8 | 7.7 | 6.7 | 6.3 | 5.8 | 6.8 | 6.7 | top, guide |  |
| 24 | Shadow Prowler's Cloak (22269) | 7.1 |  |  |  | 7.1 | 7.4 | 7.2 | 6.0 | 6.4 | 7.6 | 6.6 | top, guide |  |
| 25 | Predator's Shroud (287044) | 6.7 |  |  |  | 6.7 | 7.5 | 6.8 | 6.1 | 6.3 | 7.2 | 6.5 | top |  |
| 26 | Chromatic Cloak (18509) | 6.5 |  |  |  | 6.5 | 7.4 | 6.5 | 6.2 | 5.5 | 6.4 | 6.3 | top |  |
| 27 | Horseman's Unyielding Shroud (284100) | 5.3 |  |  | 1.1 | 6.4 | 7.4 | 6.4 | 6.4 | 6.4 | 6.7 | 6.5 | top |  |
| 28 | Shroud of Domination (22337) | 6.0 |  |  |  | 6.0 | 7.0 | 6.0 | 6.1 | 6.1 | 6.2 | 6.1 | top |  |
| 29 | Phantasmal Cloak (18689) | 5.9 |  |  |  | 5.9 | 6.9 | 5.9 | 5.8 | 5.8 | 6.2 | 6.0 | top |  |
| 30 | Blackveil Cape (11626) | 6.4 |  |  |  | 6.4 | 6.6 | 6.7 | 5.7 | 6.1 | 6.8 | 6.0 | top |  |
| 31 | Master's Cloak of the Tiger (10249, suffix 696) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | 5.6 | 6.0 | 6.4 | 5.9 | top |  |
| 32 | Adventurer's Cape of the Tiger (10258, suffix 696) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | 5.6 | 6.0 | 6.4 | 5.9 | top |  |
| 71 | Redoubt Cloak (18495) | 4.8 |  |  |  | 4.8 | 4.4 | 4.9 | 3.6 | 3.7 | 4.6 | 3.9 | guide |  |

## chest (45 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 27.2 |  |  | 2.6 | 29.8 | 51.7 | 30.8 | 30.4 | 30.1 | 29.7 | 28.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 21.1 |  |  |  | 21.1 | 39.8 | 22.4 | 19.7 | 20.9 | 21.5 | 19.1 | top |  |
| 3 | Dynastic Breastplate (279486) | 23.1 |  |  |  | 23.1 | 35.7 | 23.8 | 21.4 | 21.3 | 23.7 | 23.1 | top |  |
| 4 | Chestguard of Glory (280908) | 23.8 |  |  | 2.2 | 26.0 | 35.6 | 27.0 | 22.8 | 23.6 | 26.7 | 24.8 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Breastplate of Heroism (226862) | 21.0 |  |  | 1.6 | 22.6 | 32.7 | 23.3 | 20.7 | 21.4 | 23.8 | 22.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Vest of the Lightless Sky (278509) | 22.1 |  |  |  | 22.1 | 31.6 | 22.8 | 20.4 | 20.7 | 22.7 | 21.6 | top |  |
| 7 | Warden's Resolve (278979) | 30.3 |  |  |  | 30.3 | 31.2 | 31.2 | 27.3 | 28.1 | 30.9 | 29.5 | top |  |
| 8 | Warplate of Burden (278452) | 28.8 |  |  |  | 28.8 | 30.6 | 29.9 | 26.5 | 27.1 | 29.8 | 28.4 | top |  |
| 9 | Convergence Plate (278500) | 24.9 |  |  |  | 24.9 | 30.5 | 25.4 | 25.2 | 24.5 | 25.0 | 24.1 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 19.3 |  |  |  | 19.3 | 28.6 | 20.0 | 17.3 | 18.4 | 20.5 | 18.5 | top |  |
| 11 | Tunic of the Restless (278449) | 16.6 |  |  |  | 16.6 | 28.0 | 17.3 | 14.3 | 15.3 | 17.7 | 15.6 | top |  |
| 12 | Dawn Armor (252483) | 18.2 |  |  |  | 18.2 | 26.0 | 19.1 | 15.4 | 16.4 | 18.9 | 17.0 | top, guide |  |
| 13 | Furbolg Rib Protector (280084) | 13.1 |  |  |  | 13.1 | 25.6 | 13.8 | 11.0 | 12.0 | 14.0 | 12.5 | top |  |
| 14 | Savage Gladiator Chain (11726) | 20.7 |  |  | 2.4 | 23.1 | 24.8 | 23.5 | 21.4 | 21.3 | 23.7 | 22.7 | top, guide |  |
| 15 | Chestguard of Heroism (226872) | 22.4 |  |  | 1.6 | 24.0 | 24.7 | 24.7 | 20.9 | 21.5 | 24.6 | 22.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Breastplate of the Chromatic Flight (12895) | 22.9 |  |  |  | 22.9 | 24.1 | 23.6 | 20.1 | 20.7 | 23.8 | 22.0 | top, guide |  |
| 17 | Wildfang Chainmail (278544) | 14.9 |  |  |  | 14.9 | 23.6 | 15.6 | 12.6 | 13.5 | 15.9 | 14.2 | top |  |
| 18 | Ritualforged Breastplate (280210) | 13.7 |  |  |  | 13.7 | 23.5 | 14.2 | 12.9 | 13.3 | 14.5 | 13.9 | top |  |
| 19 | Cuirass of the Broken Oath (278275) | 22.2 |  |  |  | 22.2 | 23.4 | 22.7 | 19.4 | 19.5 | 23.0 | 21.3 | top |  |
| 20 | Burnished Pridescales (280073) | 13.5 |  |  |  | 13.5 | 23.0 | 14.1 | 12.3 | 12.7 | 14.2 | 13.6 | top, guide |  |
| 21 | Dreambound Husk (278429) | 21.2 |  |  |  | 21.2 | 21.5 | 22.0 | 18.8 | 19.6 | 21.5 | 19.7 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 20.2 |  |  |  | 20.2 | 21.7 | 20.8 | 18.3 | 18.4 | 21.0 | 19.9 | top |  |
| 24 | Timbermaw Tunic (252484) | 19.7 |  |  |  | 19.7 | 21.0 | 20.3 | 18.6 | 18.9 | 20.2 | 19.3 | top |  |
| 25 | Breastplate of Valor (16730) | 17.5 |  |  | 1.5 | 18.9 | 20.8 | 19.3 | 17.3 | 17.6 | 19.9 | 18.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Shadowcraft Tunic (16721) | 12.7 |  |  | 1.2 | 13.9 | 20.8 | 14.5 | 11.9 | 12.9 | 14.8 | 13.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ironoak Breastplate (278207) | 18.9 |  |  |  | 18.9 | 19.5 | 19.3 | 16.0 | 16.1 | 19.2 | 17.6 | top |  |
| 30 | Ogre Forged Hauberk (18530) | 18.0 |  |  |  | 18.0 | 19.0 | 18.4 | 16.0 | 16.2 | 18.6 | 17.3 | top |  |
| 32 | Chain of the Dark Elder (278314) | 17.5 |  |  |  | 17.5 | 18.6 | 18.2 | 16.1 | 16.9 | 18.4 | 17.1 | top |  |
| 39 | Beaststalker's Tunic (16674) | 15.1 |  |  | 1.2 | 16.3 | 17.4 | 16.7 | 14.5 | 15.1 | 17.2 | 15.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Ornate Adamantium Breastplate (15413) | 16.7 |  |  |  | 16.7 | 16.8 | 17.3 | 13.9 | 14.1 | 16.9 | 15.6 | guide |  |
| 43 | Lightforge Breastplate (16726) | 15.1 |  |  | 0.2 | 15.3 | 17.1 | 15.6 | 14.1 | 13.9 | 15.9 | 15.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Enchanted Thorium Breastplate (12618) | 16.2 |  |  |  | 16.2 | 16.7 | 16.7 | 13.9 | 14.1 | 16.5 | 15.3 | guide |  |
| 48 | Imperial Plate Chest (12422) | 13.0 |  |  | 1.8 | 14.7 | 16.4 | 15.0 | 13.9 | 13.9 | 15.4 | 14.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Defias Enforcer's Chest (287020) | 13.9 |  |  |  | 13.9 | 14.9 | 14.3 | 12.6 | 13.2 | 14.8 | 13.4 | unvalued: set not in the sim |  |
| 92 | Bloodmail Hauberk (14611) | 10.7 |  |  | 2.1 | 12.8 | 13.1 | 12.8 | 10.8 | 11.7 | 13.0 | 11.8 | set partner |  |
| 115 | Cadaverous Armor (14637) | 10.6 |  |  | 0.5 | 11.1 | 11.9 | 11.2 | 10.3 | 10.9 | 11.3 | 10.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 121 | Stormshroud Armor (15056) | 11.0 |  |  | 0.3 | 11.4 | 10.8 | 11.5 | 9.2 | 9.4 | 10.8 | 10.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 172 | Vest of Elements (16666) | 6.1 |  |  | 0.2 | 6.3 | 7.2 | 6.4 | 5.6 | 5.4 | 6.6 | 6.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Dragonscale Breastplate (8367) | 5.7 |  |  |  | 5.7 | 6.6 | 5.7 | 5.2 | 4.8 | 5.7 | 5.5 | unvalued: unmodelled use |  |
| 207 | Dreadmist Robe (16700) | 4.4 |  |  | 0.2 | 4.7 | 5.8 | 4.6 | 4.4 | 4.0 | 5.0 | 4.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Wildheart Vest (16706) | 3.9 |  |  | 1.2 | 5.1 | 5.7 | 5.0 | 4.7 | 4.6 | 5.3 | 5.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 244 | Devout Robe (16690) | 3.0 |  |  | 0.2 | 3.2 | 3.8 | 3.1 | 2.9 | 2.9 | 3.4 | 3.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 247 | The Postmaster's Tunic (13388) | 2.9 |  |  | 0.0 | 3.0 | 3.6 | 2.9 | 2.7 | 2.6 | 3.2 | 3.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 255 | Magister's Robes (16688) | 2.3 |  |  | 0.2 | 2.6 | 3.0 | 2.5 | 2.3 | 2.3 | 2.7 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | 0.6 | 0.7 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## wrist (39 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 9.5 |  |  |  | 9.5 | 21.7 | 10.1 | 8.0 | 8.9 | 10.2 | 8.9 | top |  |
| 2 | Armplates of Dominion (278685) | 16.7 |  |  |  | 16.7 | 21.2 | 17.1 | 17.7 | 17.2 | 16.5 | 16.0 | top, current | yes |
| 3 | Destructive Bindings (278948) | 13.7 |  |  |  | 13.7 | 20.8 | 14.8 | 11.9 | 12.2 | 13.7 | 13.2 | top |  |
| 4 | Kindred Bands (278499) | 10.7 |  |  |  | 10.7 | 19.1 | 11.2 | 9.0 | 9.8 | 11.4 | 10.1 | top |  |
| 5 | Stillwind's Bindings (278502) | 8.1 |  |  |  | 8.1 | 16.5 | 8.6 | 6.9 | 7.6 | 8.7 | 7.7 | top |  |
| 6 | Bracers of Royal Authority (278549) | 11.0 |  |  |  | 11.0 | 16.4 | 11.4 | 10.6 | 10.8 | 11.5 | 11.2 | top |  |
| 7 | Dream Prison Shackles (278507) | 8.3 |  |  |  | 8.3 | 15.5 | 8.7 | 6.7 | 7.1 | 8.5 | 7.7 | top |  |
| 8 | Battleborn Armbraces (12936) | 7.2 |  |  |  | 7.2 | 15.3 | 7.6 | 6.3 | 6.2 | 7.2 | 7.1 | top, guide |  |
| 9 | Astral Bindings (278300) | 12.5 |  |  |  | 12.5 | 15.2 | 12.8 | 12.7 | 12.3 | 11.9 | 11.2 | top |  |
| 10 | Spike Crested Bracers (280061) | 6.9 |  |  |  | 6.9 | 14.9 | 7.3 | 6.3 | 6.7 | 7.3 | 7.0 | top, guide |  |
| 11 | Bearclaw Bracers (278322) | 13.0 |  |  |  | 13.0 | 14.5 | 13.2 | 12.3 | 11.9 | 13.3 | 13.0 | top |  |
| 12 | Gargantuan Wristguards (280010) | 7.2 |  |  |  | 7.2 | 14.4 | 7.5 | 6.6 | 6.9 | 7.6 | 7.2 | top, guide |  |
| 13 | Blackmist Armguards (12966) | 5.0 |  |  |  | 5.0 | 13.9 | 5.2 | 4.8 | 4.9 | 5.3 | 5.0 | top |  |
| 14 | Slashclaw Bracers (13211) | 5.5 |  |  |  | 5.5 | 13.7 | 5.9 | 4.6 | 5.1 | 5.9 | 5.3 | top, guide |  |
| 15 | Bracers of Borrowed Power (280211) | 12.4 |  |  |  | 12.4 | 13.6 | 12.7 | 11.4 | 11.7 | 13.1 | 12.2 | top |  |
| 16 | Berserker Bracers (19578) | 12.3 |  |  |  | 12.3 | 13.6 | 12.7 | 11.5 | 11.8 | 13.0 | 12.2 | top |  |
| 17 | Time-Forgotten Bindings (287041) | 4.2 |  |  |  | 4.2 | 12.7 | 4.4 | 3.6 | 3.9 | 4.5 | 4.2 | top |  |
| 18 | Bracers of Heroism (226863) | 9.6 |  |  | 1.6 | 11.2 | 12.3 | 11.3 | 10.4 | 10.6 | 11.7 | 11.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Vambraces of Bound Spirit (278445) | 11.6 |  |  |  | 11.6 | 11.4 | 11.8 | 9.2 | 10.0 | 11.6 | 10.2 | top |  |
| 20 | Berserker Bracers (19580) | 10.7 |  |  |  | 10.7 | 11.8 | 11.0 | 10.0 | 10.3 | 11.3 | 10.6 | top |  |
| 21 | Forest Stalker's Bracers (19587) | 11.0 |  |  |  | 11.0 | 11.7 | 11.4 | 9.9 | 10.5 | 11.7 | 10.5 | top |  |
| 22 | Wristguards of Heroism (226865) | 9.3 |  |  | 1.6 | 10.9 | 11.6 | 11.1 | 9.8 | 10.0 | 11.2 | 10.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 27 | Vambraces of the Sadist (13400) | 9.5 |  |  |  | 9.5 | 10.4 | 9.7 | 8.8 | 8.5 | 9.6 | 9.5 | top, guide |  |
| 28 | Bracers of Valor (16735) | 8.1 |  |  | 1.5 | 9.6 | 10.3 | 9.8 | 8.7 | 8.8 | 10.0 | 9.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Forest Stalker's Bracers (19589) | 9.6 |  |  |  | 9.6 | 10.2 | 9.9 | 8.6 | 9.1 | 10.2 | 9.2 | top |  |
| 30 | Bands of the Abyss (278435) | 9.4 |  |  |  | 9.4 | 9.9 | 9.6 | 8.3 | 8.8 | 9.9 | 8.9 | top |  |
| 31 | Black Steel Bindings (22205) | 9.0 |  |  |  | 9.0 | 9.9 | 9.2 | 8.2 | 8.4 | 9.5 | 8.8 | top, guide |  |
| 32 | Deepwell Armguards (278657) | 8.8 |  |  |  | 8.8 | 7.4 | 9.5 | 7.4 | 7.0 | 8.6 | 8.7 | top |  |
| 33 | Beaststalker's Bindings (16681) | 7.6 |  |  | 1.2 | 8.8 | 9.2 | 9.1 | 7.7 | 8.1 | 9.4 | 8.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Gordok Bracers of Power (18533) | 8.3 |  |  |  | 8.3 | 9.3 | 8.5 | 7.9 | 8.0 | 8.6 | 8.4 | top |  |
| 36 | Bracers of Unending Watch (278978) | 8.5 |  |  |  | 8.5 | 6.2 | 9.2 | 7.0 | 6.5 | 8.1 | 8.3 | top |  |
| 40 | Lightforge Bracers (16722) | 7.8 |  |  | 0.2 | 8.1 | 8.9 | 8.2 | 7.4 | 7.5 | 8.5 | 8.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Shadowcraft Bracers (16710) | 6.7 |  |  | 1.2 | 7.9 | 8.2 | 8.1 | 6.9 | 7.3 | 8.4 | 7.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Bracers (12425) | 5.8 |  |  | 1.8 | 7.6 | 8.3 | 7.7 | 7.2 | 7.3 | 7.9 | 7.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 109 | Bindings of Elements (16671) | 2.8 |  |  | 0.2 | 3.0 | 5.7 | 3.1 | 2.6 | 2.7 | 3.2 | 3.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Wildheart Bracers (16714) | 2.0 |  |  | 1.2 | 3.2 | 3.4 | 3.2 | 3.1 | 3.2 | 3.2 | 3.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Dreadmist Bracers (16703) | 1.9 |  |  | 0.2 | 2.2 | 2.6 | 2.1 | 2.0 | 2.0 | 2.3 | 2.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Bindings (16683) | 1.5 |  |  | 0.2 | 1.8 | 2.2 | 1.8 | 1.7 | 1.5 | 1.9 | 1.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Bracers (16697) | 1.5 |  |  | 0.2 | 1.7 | 2.0 | 1.6 | 1.6 | 1.5 | 1.8 | 1.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 22.6 |  |  | 2.6 | 25.1 | 29.9 | 25.7 | 25.2 | 24.9 | 25.3 | 23.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Talons of the Iron Raven (279503) | 23.7 |  |  |  | 23.7 | 29.4 | 24.5 | 24.8 | 24.1 | 22.7 | 21.2 | top |  |
| 3 | Great-Horn Gauntlets (278537) | 17.2 |  |  |  | 17.2 | 27.7 | 17.8 | 16.1 | 16.2 | 17.7 | 17.3 | top |  |
| 4 | Gauntlets of Glory (273945) | 19.9 |  |  | 2.6 | 22.5 | 26.8 | 23.0 | 22.6 | 22.3 | 22.5 | 21.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Gloves of Bitter Service (278464) | 15.9 |  |  |  | 15.9 | 26.6 | 16.7 | 15.3 | 15.5 | 15.3 | 14.3 | top |  |
| 6 | Huntmaster's Gauntlets (278277) | 18.9 |  |  |  | 18.9 | 23.7 | 19.3 | 19.7 | 19.1 | 18.9 | 18.3 | top |  |
| 7 | Songwood Grasps (278941) | 7.7 |  |  |  | 7.7 | 21.1 | 8.8 | 6.3 | 6.5 | 7.5 | 7.6 | top |  |
| 8 | Mooncrusher Handguards (278924) | 17.5 |  |  |  | 17.5 | 21.0 | 18.0 | 17.6 | 17.1 | 16.9 | 15.9 | top |  |
| 9 | Voone's Vice Grips (13963) | 8.3 |  |  |  | 8.3 | 20.9 | 8.8 | 7.1 | 7.8 | 8.9 | 8.1 | top, guide |  |
| 10 | Handguards of Glory (280905) | 17.7 |  |  | 2.2 | 19.9 | 20.2 | 20.5 | 17.4 | 17.8 | 20.2 | 18.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Legionmaster's Handgrips (278988) | 9.6 |  |  |  | 9.6 | 20.2 | 10.2 | 8.7 | 8.4 | 9.8 | 9.5 | top |  |
| 12 | Godhunter Grips (278390) | 14.6 |  |  |  | 14.6 | 19.8 | 15.1 | 13.4 | 14.1 | 15.5 | 14.2 | top |  |
| 13 | Raider Gauntlets (272095) | 17.3 |  |  |  | 17.3 | 19.1 | 17.8 | 16.2 | 16.6 | 18.2 | 17.2 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 17.4 |  |  |  | 17.4 | 18.4 | 17.8 | 15.8 | 16.0 | 18.0 | 16.7 | top |  |
| 15 | Thunderwake Handguards (278510) | 6.2 |  |  |  | 6.2 | 18.2 | 6.6 | 5.4 | 5.8 | 6.7 | 6.2 | top |  |
| 16 | Handguards of Glory (273949) | 15.2 |  |  | 2.2 | 17.4 | 17.7 | 17.9 | 15.3 | 15.7 | 17.7 | 16.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 17 | Gauntlets of Heroism (226861) | 14.4 |  |  | 1.6 | 16.0 | 17.6 | 16.3 | 15.2 | 14.9 | 16.3 | 16.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Raider Gauntlets (272096) | 14.9 |  |  |  | 14.9 | 16.3 | 15.3 | 13.9 | 14.2 | 15.6 | 14.7 | top |  |
| 19 | Raider Gloves (272099) | 15.1 |  |  |  | 15.1 | 16.1 | 15.5 | 13.5 | 14.2 | 16.1 | 14.4 | top |  |
| 20 | Heavy Thorium Gauntlets (279264) | 15.4 |  |  |  | 15.4 | 15.1 | 16.1 | 13.2 | 13.6 | 15.3 | 14.2 | top, guide |  |
| 21 | Suffocating Gauntlets (278418) | 14.8 |  |  |  | 14.8 | 15.4 | 15.2 | 11.8 | 13.9 | 15.9 | 14.4 | top |  |
| 22 | Longwatch Handguards (278205) | 15.1 |  |  |  | 15.1 | 15.2 | 15.7 | 12.9 | 13.4 | 15.7 | 14.2 | top |  |
| 23 | Starbreaker Gauntlets (278496) | 14.1 |  |  |  | 14.1 | 15.6 | 14.3 | 13.6 | 13.3 | 14.3 | 14.2 | top |  |
| 25 | Chillhowl's Dominion (279493) | 14.9 |  |  |  | 14.9 | 15.6 | 15.4 | 13.4 | 13.7 | 15.2 | 14.4 | top |  |
| 27 | Gemcutter's Grips (278918) | 13.6 |  |  |  | 13.6 | 15.1 | 13.8 | 13.1 | 12.8 | 13.7 | 13.6 | top |  |
| 28 | Octofinger Gauntlets (280086) | 8.7 |  |  |  | 8.7 | 15.0 | 8.9 | 6.4 | 7.5 | 8.9 | 7.6 | guide |  |
| 29 | Handguards of Heroism (226870) | 13.2 |  |  | 1.6 | 14.8 | 14.6 | 15.0 | 12.0 | 13.0 | 14.8 | 13.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 32 | Reiver Claws (13162) | 12.9 |  |  |  | 12.9 | 14.3 | 13.1 | 12.0 | 11.6 | 13.2 | 12.9 | guide |  |
| 34 | Gauntlets of Valor (16737) | 11.8 |  |  | 1.5 | 13.3 | 13.9 | 13.7 | 12.1 | 12.4 | 13.6 | 12.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Stormshroud Gloves (21278) | 5.4 |  |  | 0.3 | 5.7 | 13.8 | 6.1 | 5.1 | 5.1 | 5.6 | 5.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Bloodmail Gauntlets (14615) | 10.3 |  |  | 2.1 | 12.4 | 13.5 | 12.6 | 11.9 | 11.5 | 12.5 | 12.4 | set partner |  |
| 40 | Stronghold Gauntlets (12639) | 13.2 |  |  |  | 13.2 | 13.3 | 13.4 | 10.6 | 11.0 | 13.2 | 11.9 | guide |  |
| 57 | Dreadmist Wraps (16705) | 3.1 |  |  | 0.2 | 3.3 | 11.9 | 3.5 | 3.0 | 3.2 | 3.6 | 3.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Savage Gladiator Grips (11730) | 8.5 |  |  | 2.4 | 10.9 | 11.8 | 11.1 | 10.0 | 10.2 | 11.5 | 10.7 | set partner |  |
| 66 | Shadowcraft Gloves (16712) | 9.4 |  |  | 1.2 | 10.6 | 11.4 | 10.9 | 9.7 | 10.1 | 11.2 | 10.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Imperial Plate Gauntlets (250589) | 8.3 |  |  | 1.8 | 10.1 | 11.2 | 10.2 | 9.6 | 9.6 | 10.5 | 10.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Gauntlets of Elements (16672) | 3.3 |  |  | 0.2 | 3.5 | 10.9 | 3.9 | 3.0 | 3.3 | 3.8 | 3.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Lightforge Gauntlets (16724) | 8.8 |  |  | 0.2 | 9.1 | 10.1 | 9.3 | 8.5 | 8.6 | 9.5 | 9.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Beaststalker's Gloves (16676) | 8.3 |  |  | 1.2 | 9.6 | 10.0 | 9.8 | 8.3 | 8.7 | 10.1 | 9.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Cadaverous Gloves (14640) | 7.4 |  |  | 0.5 | 7.9 | 8.9 | 8.0 | 7.8 | 8.0 | 8.2 | 8.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 176 | Gloves of Holy Might (867) | 5.6 |  |  |  | 5.6 | 5.9 | 5.8 | 5.3 | 5.0 | 5.5 | 5.6 | guide |  |
| 219 | Magister's Gloves (16684) | 1.8 |  |  | 0.2 | 2.0 | 2.4 | 2.0 | 1.9 | 1.8 | 2.2 | 2.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Gloves (16692) | 1.8 |  |  | 0.2 | 2.0 | 2.4 | 2.0 | 1.9 | 1.8 | 2.2 | 2.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Wildheart Gloves (16717) | 1.1 |  |  | 1.2 | 2.3 | 2.3 | 2.3 | 2.1 | 2.1 | 2.3 | 2.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 260 | Edgemaster's Handguards (14551) | 7.2 |  | -44.4 |  | -37.3 | -34.4 | -37.1 | -36.3 | -36.9 | -37.8 | -38.0 | guide |  |

## waist (44 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 14.2 |  |  |  | 14.2 | 24.7 | 14.8 | 12.7 | 13.6 | 15.1 | 13.6 | top |  |
| 2 | Shattering Star Girdle (278303) | 16.0 |  |  |  | 16.0 | 21.9 | 16.3 | 15.0 | 14.8 | 16.5 | 16.0 | top, current | yes |
| 3 | Moonsplitter Cord (278308) | 13.2 |  |  |  | 13.2 | 21.1 | 13.9 | 11.2 | 11.9 | 13.6 | 12.4 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 12.5 |  |  |  | 12.5 | 20.7 | 12.8 | 12.1 | 12.4 | 13.1 | 12.6 | top |  |
| 5 | Girdle of the Drowned (278424) | 10.9 |  |  |  | 10.9 | 20.2 | 11.4 | 10.2 | 10.5 | 11.5 | 11.1 | top |  |
| 6 | Brigam Girdle (13142) | 10.6 |  |  |  | 10.6 | 20.0 | 11.0 | 9.9 | 10.2 | 11.2 | 10.7 | top, guide |  |
| 7 | Winterhide Cinch (278616) | 14.9 |  |  |  | 14.9 | 18.7 | 15.1 | 15.8 | 14.8 | 14.5 | 14.3 | top |  |
| 8 | Fallen World Girdle (278926) | 18.1 |  |  |  | 18.1 | 17.9 | 18.6 | 15.7 | 16.2 | 18.3 | 17.2 | top |  |
| 9 | Valiant's Waistguard (272403) | 16.9 |  |  |  | 16.9 | 18.0 | 17.5 | 15.0 | 15.8 | 17.9 | 16.3 | top, guide |  |
| 10 | Cord of Ancient Burden (278497) | 17.1 |  |  |  | 17.1 | 16.1 | 17.9 | 13.8 | 14.8 | 17.3 | 15.0 | top |  |
| 11 | Rootbound Girdle (278240) | 9.7 |  |  |  | 9.7 | 17.8 | 10.2 | 7.9 | 8.3 | 9.9 | 9.0 | top |  |
| 12 | Frost Giant Belt (279517) | 15.6 |  |  |  | 15.6 | 17.3 | 16.0 | 15.0 | 14.7 | 16.0 | 15.8 | top |  |
| 13 | Marksman's Girdle (22232) | 9.4 |  |  |  | 9.4 | 17.2 | 10.1 | 7.7 | 8.7 | 10.0 | 8.8 | top |  |
| 14 | Darklash Girdle (278951) | 15.9 |  |  |  | 15.9 | 16.7 | 16.2 | 13.9 | 14.0 | 16.5 | 15.1 | top |  |
| 15 | Wildkeeper's Cord (278204) | 4.0 |  |  |  | 4.0 | 16.5 | 4.3 | 3.4 | 3.9 | 4.3 | 4.0 | top |  |
| 16 | Defiler's Plate Girdle (20204) | 13.3 |  |  | 1.5 | 14.8 | 16.1 | 15.1 | 14.1 | 13.8 | 15.0 | 14.8 | top |  |
| 17 | Worldbreaker Belt (278989) | 14.5 |  |  |  | 14.5 | 16.1 | 14.9 | 13.9 | 13.9 | 15.0 | 14.7 | top |  |
| 18 | Belt of Heroism (226864) | 13.1 |  |  | 1.6 | 14.6 | 15.9 | 14.9 | 13.5 | 13.8 | 15.4 | 14.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Belt of Fallen Kingdoms (278513) | 15.1 |  |  |  | 15.1 | 14.6 | 15.5 | 11.9 | 13.1 | 15.0 | 13.1 | top |  |
| 20 | Waistguard of Heroism (226866) | 13.5 |  |  | 1.6 | 15.1 | 15.4 | 15.5 | 13.2 | 13.6 | 15.3 | 14.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Waistband of Ala'ro (278320) | 6.0 |  |  |  | 6.0 | 14.9 | 6.2 | 5.3 | 5.5 | 6.5 | 6.0 | top |  |
| 22 | Belt of Valor (16736) | 12.8 |  |  | 1.5 | 14.3 | 14.5 | 14.7 | 12.6 | 13.0 | 14.5 | 13.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Belt of Faded Steps (278416) | 12.8 |  |  |  | 12.8 | 14.3 | 13.0 | 12.3 | 12.0 | 13.1 | 12.9 | top |  |
| 24 | Waistguard of Hidden Splendor (278916) | 13.1 |  |  |  | 13.1 | 13.9 | 13.3 | 11.8 | 11.0 | 13.0 | 13.0 | top |  |
| 25 | Handcrafted Mastersmith Girdle (13502) | 12.8 |  |  |  | 12.8 | 13.9 | 13.2 | 11.5 | 11.8 | 13.5 | 12.6 | top, guide |  |
| 27 | Bloodmail Belt (14614) | 10.7 |  |  | 2.1 | 12.7 | 13.7 | 13.0 | 11.8 | 12.2 | 13.4 | 12.5 | top |  |
| 28 | Defiler's Chain Girdle (20150) | 11.0 |  |  | 1.5 | 12.5 | 13.6 | 12.6 | 12.0 | 11.7 | 12.6 | 12.5 | top |  |
| 29 | Omokk's Girth Restrainer (13959) | 12.2 |  |  |  | 12.2 | 13.4 | 12.5 | 11.5 | 11.2 | 12.4 | 12.3 | top, guide |  |
| 30 | Belt of Endless Marches (278256) | 12.5 |  |  |  | 12.5 | 12.8 | 12.9 | 10.5 | 11.3 | 13.3 | 11.7 | top |  |
| 31 | Might of the Timbermaw (19044) | 12.1 |  |  |  | 12.1 | 13.3 | 12.5 | 11.4 | 11.9 | 12.8 | 11.9 | top |  |
| 32 | Officer's Waistguard (250571) | 12.1 |  |  |  | 12.1 | 13.3 | 12.4 | 11.1 | 11.4 | 12.7 | 11.9 | guide |  |
| 35 | Lightforge Belt (16723) | 7.6 |  |  | 0.2 | 7.9 | 12.7 | 8.2 | 7.3 | 7.5 | 8.3 | 7.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Defiler's Leather Girdle (20190) | 10.0 |  |  | 1.5 | 11.5 | 12.5 | 11.7 | 11.1 | 10.8 | 11.6 | 11.5 | set partner |  |
| 41 | Sentinel's Waistguard (250572) | 11.5 |  |  |  | 11.5 | 11.1 | 12.0 | 9.6 | 9.9 | 11.4 | 10.4 | guide |  |
| 47 | Shadowcraft Belt (16713) | 9.3 |  |  | 1.2 | 10.5 | 11.3 | 10.7 | 9.6 | 10.0 | 11.1 | 10.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Imperial Plate Belt (12424) | 7.6 |  |  | 1.8 | 9.4 | 10.5 | 9.5 | 9.0 | 9.0 | 9.8 | 9.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 76 | Beaststalker's Belt (16680) | 8.1 |  |  | 1.2 | 9.4 | 9.9 | 9.6 | 8.5 | 8.8 | 9.8 | 9.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Girdle of Extracted Answers (276742) | 8.5 |  |  |  | 8.5 | 9.8 | 8.6 | 8.1 | 8.1 | 9.0 | 8.6 | guide |  |
| 94 | Cadaverous Belt (14636) | 8.1 |  |  | 0.5 | 8.5 | 9.2 | 8.6 | 7.8 | 8.3 | 8.7 | 8.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 151 | Cord of Elements (16673) | 5.4 |  |  | 0.2 | 5.6 | 6.4 | 5.8 | 5.4 | 5.3 | 5.9 | 5.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Wildheart Belt (16716) | 2.4 |  |  | 1.2 | 3.6 | 4.0 | 3.5 | 3.4 | 3.3 | 3.8 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Dreadmist Belt (16702) | 2.2 |  |  | 0.2 | 2.4 | 2.9 | 2.4 | 2.3 | 2.1 | 2.6 | 2.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Magister's Belt (16685) | 1.5 |  |  | 0.2 | 1.8 | 2.1 | 1.8 | 1.7 | 1.5 | 1.9 | 1.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Belt (16696) | 1.1 |  |  | 0.2 | 1.3 | 1.5 | 1.3 | 1.2 | 1.2 | 1.4 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mortal King Legguards (278486) | 32.3 |  |  |  | 32.3 | 38.0 | 33.1 | 31.9 | 31.3 | 32.4 | 31.0 | top |  |
| 2 | Legplates of Glory (280901) | 24.2 |  |  | 2.6 | 26.7 | 37.8 | 27.6 | 24.6 | 25.5 | 28.1 | 26.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Titanic Leggings (22385) | 18.3 |  |  |  | 18.3 | 35.5 | 19.4 | 17.1 | 17.7 | 18.8 | 18.5 | top, guide |  |
| 4 | Outrider's Plate Legguards (22651) | 22.1 |  |  |  | 22.1 | 32.6 | 22.7 | 20.7 | 20.7 | 22.8 | 22.2 | top |  |
| 5 | Legplates of Glory (273944) | 20.6 |  |  | 2.6 | 23.2 | 32.3 | 23.9 | 21.4 | 22.1 | 24.4 | 22.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Legplates of Predatory Instinct (278411) | 17.3 |  |  |  | 17.3 | 31.3 | 18.0 | 16.0 | 16.6 | 18.2 | 17.5 | top |  |
| 7 | Outrider's Chain Leggings (22673) | 21.7 |  |  |  | 21.7 | 30.4 | 22.5 | 18.6 | 19.5 | 22.7 | 20.6 | top |  |
| 8 | Talusguard Legplates (278920) | 28.4 |  |  |  | 28.4 | 29.1 | 29.2 | 25.3 | 27.0 | 29.2 | 27.8 | top |  |
| 9 | Dusksong Dungarees (278294) | 24.2 |  |  |  | 24.2 | 28.7 | 24.7 | 23.6 | 22.9 | 24.1 | 22.3 | top |  |
| 10 | Leggings of the White Summit (278319) | 16.1 |  |  |  | 16.1 | 28.7 | 16.6 | 15.5 | 15.5 | 16.7 | 16.2 | top |  |
| 11 | Cloudkeeper Legplates (14554) | 20.9 | 4.6 |  |  | 25.5 | 27.3 | 26.1 | 23.5 | 24.1 | 26.7 | 25.0 | top |  |
| 12 | Greatbear Legguards (278958) | 23.2 |  |  |  | 23.2 | 26.3 | 23.8 | 22.1 | 22.1 | 22.9 | 21.0 | top |  |
| 13 | Legplates of Valor (16732) | 22.9 |  |  | 1.5 | 24.3 | 26.1 | 24.9 | 22.8 | 23.5 | 25.3 | 24.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Legguards of Glory (280907) | 22.4 |  |  | 2.2 | 24.6 | 23.8 | 25.4 | 20.3 | 21.7 | 24.5 | 22.0 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 15 | Nightsaber Leggings (279488) | 16.1 |  |  |  | 16.1 | 25.2 | 16.6 | 13.8 | 14.8 | 17.2 | 15.2 | top |  |
| 16 | Legguards of Heroism (226868) | 22.6 |  |  | 1.6 | 24.2 | 25.1 | 24.8 | 22.1 | 22.6 | 24.7 | 23.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Azerothium Legplates (279265) | 22.7 |  |  |  | 22.7 | 24.9 | 23.2 | 20.7 | 21.2 | 23.9 | 22.3 | top, guide |  |
| 18 | Prestor's Stride (278553) | 16.0 |  |  |  | 16.0 | 24.8 | 16.6 | 13.5 | 14.5 | 17.1 | 15.2 | top |  |
| 19 | Handcrafted Mastersmith Leggings (13498) | 18.8 |  |  |  | 18.8 | 23.2 | 19.3 | 19.4 | 19.0 | 18.8 | 18.2 | top, guide |  |
| 20 | Dreadspun Legwraps (278934) | 9.3 |  |  |  | 9.3 | 22.6 | 9.6 | 8.7 | 8.4 | 9.4 | 9.1 | top |  |
| 21 | Legplates of Heroism (226859) | 19.1 |  |  | 1.6 | 20.7 | 22.5 | 21.2 | 19.2 | 19.7 | 21.7 | 20.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Legguards of Glory (273948) | 18.9 |  |  | 2.2 | 21.1 | 20.4 | 21.8 | 17.4 | 18.6 | 21.0 | 18.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 24 | Undertow Legplates (278932) | 19.4 |  |  |  | 19.4 | 20.9 | 20.0 | 18.3 | 17.9 | 19.7 | 19.5 | top |  |
| 25 | Outrider's Leather Pants (22740) | 19.5 |  |  |  | 19.5 | 20.8 | 19.8 | 17.1 | 17.3 | 20.4 | 18.5 | top |  |
| 26 | Legplates of Vigilance (22328) | 14.0 |  |  |  | 14.0 | 20.7 | 14.8 | 10.6 | 11.3 | 13.8 | 12.2 | guide |  |
| 27 | Legguards of the Chromatic Defier (12903) | 18.6 |  |  |  | 18.6 | 19.7 | 19.1 | 16.3 | 17.1 | 19.6 | 17.6 | top |  |
| 28 | Legplates of Reinforced Crystal (280024) | 17.5 |  |  |  | 17.5 | 19.6 | 17.8 | 16.4 | 16.0 | 18.1 | 17.6 | guide |  |
| 29 | Leggings of Forgotten Duty (278248) | 17.9 |  |  |  | 17.9 | 19.1 | 18.6 | 16.6 | 16.6 | 17.4 | 16.1 | top |  |
| 30 | Blademaster Leggings (12963) | 12.2 |  |  |  | 12.2 | 18.8 | 12.5 | 8.8 | 10.7 | 11.7 | 10.1 | guide |  |
| 33 | Savage Gladiator Leggings (11728) | 14.8 |  |  | 2.4 | 17.3 | 18.6 | 17.6 | 15.8 | 16.2 | 18.1 | 16.8 | set partner |  |
| 39 | Lightforge Legplates (16728) | 15.8 |  |  | 0.2 | 16.0 | 17.5 | 16.4 | 14.7 | 15.0 | 16.8 | 15.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Bloodmail Legguards (14612) | 13.4 |  |  | 2.1 | 15.4 | 16.8 | 15.7 | 14.3 | 14.7 | 16.2 | 15.2 | set partner |  |
| 51 | Defias Enforcer's Legguards (276746) | 8.4 |  |  |  | 8.4 | 16.2 | 9.0 | 6.8 | 7.8 | 9.0 | 7.9 | unvalued: set not in the sim |  |
| 52 | Beaststalker's Pants (16678) | 14.1 |  |  | 1.2 | 15.3 | 15.8 | 15.8 | 13.3 | 14.1 | 16.1 | 14.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Leggings (12429) | 12.5 |  |  | 1.8 | 14.2 | 15.9 | 14.5 | 13.5 | 13.5 | 14.9 | 14.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Shadowcraft Pants (16709) | 11.9 |  |  | 1.2 | 13.1 | 13.6 | 13.4 | 11.3 | 11.9 | 13.9 | 12.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Cadaverous Leggings (14638) | 10.8 |  |  | 0.5 | 11.3 | 12.4 | 11.3 | 10.4 | 11.0 | 11.6 | 10.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 102 | Krol'dok Warplate Legplates (287013) | 11.6 |  |  |  | 11.6 | 11.6 | 11.9 | 9.7 | 9.9 | 11.6 | 10.7 | unvalued: set not in the sim |  |
| 114 | Stormshroud Pants (15057) | 10.8 |  |  | 0.3 | 11.1 | 10.6 | 11.2 | 9.0 | 9.1 | 10.6 | 10.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 116 | Magister's Leggings (16687) | 3.2 |  |  | 0.2 | 3.4 | 11.1 | 3.5 | 3.0 | 3.2 | 3.6 | 3.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Wildheart Kilt (16719) | 6.7 |  |  | 1.2 | 7.9 | 9.1 | 8.0 | 7.8 | 7.7 | 8.3 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Kilt of Elements (16668) | 4.5 |  |  | 0.2 | 4.8 | 5.3 | 4.9 | 4.2 | 4.0 | 5.0 | 4.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Dreadmist Leggings (16699) | 3.2 |  |  | 0.2 | 3.4 | 4.1 | 3.3 | 3.1 | 3.0 | 3.6 | 3.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Skirt (16694) | 2.7 |  |  | 0.2 | 2.9 | 3.5 | 2.8 | 2.7 | 2.6 | 3.1 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | The Postmaster's Trousers (13389) | 2.7 |  |  | 0.0 | 2.7 | 3.3 | 2.6 | 2.5 | 2.4 | 2.9 | 2.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (45 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 13.5 |  |  | 1.6 | 15.0 | 24.8 | 15.5 | 14.2 | 14.5 | 15.8 | 15.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Earthshaker Sabatons (278961) | 19.4 |  |  |  | 19.4 | 24.7 | 19.8 | 20.4 | 19.6 | 19.2 | 18.5 | top |  |
| 3 | Sabatons of Glory (280906) | 19.8 |  |  | 2.2 | 22.0 | 24.5 | 22.6 | 20.8 | 20.6 | 21.6 | 20.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 4 | Monolith Sabatons (278439) | 15.8 |  |  |  | 15.8 | 24.0 | 16.7 | 13.6 | 14.1 | 15.8 | 14.7 | top |  |
| 5 | Boots of Emerald Lightning (278444) | 12.7 |  |  |  | 12.7 | 22.7 | 13.4 | 10.7 | 11.6 | 13.6 | 12.0 | top |  |
| 6 | Greaves of Glory (280900) | 18.0 |  |  | 2.6 | 20.5 | 22.6 | 20.9 | 19.6 | 19.3 | 21.1 | 20.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 7 | Ashleaf Treads (278409) | 12.4 |  |  |  | 12.4 | 22.4 | 13.0 | 10.9 | 11.4 | 12.6 | 11.6 | top |  |
| 8 | Sabatons of Heroism (226871) | 13.1 |  |  | 1.6 | 14.7 | 21.5 | 15.0 | 13.3 | 13.5 | 15.2 | 14.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Sabatons of Glory (273951) | 17.0 |  |  | 2.2 | 19.2 | 21.5 | 19.7 | 18.3 | 18.1 | 18.9 | 17.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 10 | Summitrider Footpads (278274) | 5.3 |  |  |  | 5.3 | 21.2 | 5.7 | 4.6 | 5.1 | 5.7 | 5.3 | top |  |
| 11 | Bloodmail Boots (14616) | 9.5 |  |  | 2.1 | 11.5 | 20.3 | 12.0 | 10.5 | 11.1 | 12.1 | 11.3 | top |  |
| 12 | Greaves of Glory (273947) | 15.8 |  |  | 2.6 | 18.4 | 20.1 | 18.7 | 17.6 | 17.3 | 18.8 | 18.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 13 | Grovewalker Treads (278211) | 10.9 |  |  |  | 10.9 | 19.1 | 11.6 | 9.5 | 10.5 | 11.5 | 10.4 | top |  |
| 14 | Rootbreaker Boots (278214) | 16.5 |  |  |  | 16.5 | 17.9 | 16.9 | 15.0 | 15.5 | 17.4 | 16.2 | top |  |
| 15 | Furbolg Berserker's Boots (287033) | 13.9 |  |  |  | 13.9 | 17.4 | 14.3 | 14.7 | 14.2 | 13.6 | 13.2 | top, guide |  |
| 16 | Windreaver Greaves (13967) | 9.5 |  |  |  | 9.5 | 17.4 | 10.2 | 7.8 | 8.7 | 10.1 | 8.9 | top, guide |  |
| 17 | Pulsewalker Boots (278919) | 16.3 |  |  |  | 16.3 | 17.0 | 16.7 | 14.2 | 14.4 | 17.0 | 15.5 | top |  |
| 18 | Stillwater Striders (278930) | 16.1 |  |  |  | 16.1 | 16.9 | 16.5 | 14.1 | 14.3 | 16.8 | 15.3 | top |  |
| 19 | Direclaw Greaves (278459) | 15.5 |  |  |  | 15.5 | 16.7 | 16.0 | 14.6 | 14.5 | 15.7 | 15.6 | top |  |
| 20 | Defiler's Plate Greaves (20208) | 13.9 |  |  | 1.5 | 15.4 | 16.5 | 15.7 | 14.0 | 14.4 | 16.1 | 15.1 | top |  |
| 21 | Foreststalker Treads (278480) | 15.0 |  |  |  | 15.0 | 15.9 | 15.2 | 13.2 | 13.3 | 15.6 | 14.3 | top |  |
| 22 | Drudge Boots (21532) | 13.7 |  |  |  | 13.7 | 15.1 | 13.9 | 12.6 | 13.0 | 14.5 | 13.2 | top |  |
| 23 | Savage Gladiator Greaves (11731) | 11.5 |  |  | 2.4 | 13.9 | 14.9 | 14.2 | 12.7 | 13.1 | 14.6 | 13.5 | top |  |
| 24 | Ribsteel Footguards (13259) | 13.2 |  |  |  | 13.2 | 14.6 | 13.4 | 11.9 | 12.1 | 14.0 | 12.9 | top, guide |  |
| 25 | Boots of Valor (16734) | 11.9 |  |  | 1.5 | 13.4 | 14.5 | 13.6 | 12.1 | 12.2 | 13.9 | 13.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Defiler's Lamellar Greaves (20181) | 13.2 |  |  |  | 13.2 | 14.2 | 13.7 | 11.9 | 12.3 | 13.9 | 13.0 | top |  |
| 27 | Sapphiron's Scale Boots (13070) | 12.9 |  |  |  | 12.9 | 14.1 | 13.2 | 11.7 | 12.0 | 13.6 | 12.7 | guide |  |
| 28 | Boots of Hidden Tracks (278503) | 13.2 |  |  |  | 13.2 | 13.6 | 13.6 | 11.2 | 12.0 | 14.1 | 12.3 | top |  |
| 29 | Battlechaser's Greaves (12555) | 13.0 |  |  |  | 13.0 | 14.0 | 13.4 | 11.7 | 12.2 | 13.7 | 12.7 | top |  |
| 31 | Shadowcraft Boots (16711) | 9.6 |  |  | 1.2 | 10.8 | 13.5 | 11.1 | 9.3 | 9.9 | 11.4 | 10.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Grimy Metal Boots (18521) | 12.9 |  |  |  | 12.9 | 13.2 | 13.1 | 10.7 | 11.7 | 13.1 | 11.9 | guide |  |
| 35 | Beaststalker's Boots (16675) | 10.7 |  |  | 1.2 | 11.9 | 12.3 | 12.2 | 10.2 | 10.8 | 12.6 | 11.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defiler's Leather Boots (20186) | 10.0 |  |  | 1.5 | 11.4 | 12.4 | 11.6 | 10.4 | 10.7 | 12.1 | 11.1 | set partner |  |
| 41 | Defiler's Chain Greaves (20154) | 10.0 |  |  | 1.5 | 11.5 | 12.3 | 11.7 | 10.1 | 10.4 | 12.2 | 11.0 | set partner |  |
| 45 | Imperial Plate Boots (12426) | 9.1 |  |  | 1.8 | 10.8 | 12.0 | 11.0 | 10.3 | 10.3 | 11.3 | 10.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 55 | Lightforge Boots (16725) | 9.9 |  |  | 0.2 | 10.1 | 11.5 | 10.2 | 9.4 | 9.4 | 10.7 | 10.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Cadaverous Walkers (14641) | 7.3 |  |  | 0.5 | 7.8 | 9.1 | 7.8 | 7.5 | 7.4 | 8.2 | 7.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 141 | Defias Enforcer's Prowlers (287021) | 6.5 |  |  |  | 6.5 | 7.7 | 6.5 | 6.4 | 6.4 | 6.9 | 6.6 | unvalued: set not in the sim |  |
| 168 | Boots of Elements (16670) | 5.4 |  |  | 0.2 | 5.6 | 5.6 | 5.8 | 4.7 | 4.9 | 5.9 | 5.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Wildheart Boots (16715) | 2.8 |  |  | 1.2 | 4.0 | 4.5 | 3.9 | 3.7 | 3.6 | 4.2 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Sandals (16704) | 3.3 |  |  | 0.2 | 3.5 | 4.3 | 3.4 | 3.3 | 3.2 | 3.8 | 3.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | The Postmaster's Treads (13391) | 2.8 |  |  | 0.0 | 2.9 | 3.5 | 2.8 | 2.7 | 2.6 | 3.1 | 2.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 226 | Devout Sandals (16691) | 2.0 |  |  | 0.2 | 2.2 | 2.7 | 2.2 | 2.1 | 2.0 | 2.4 | 2.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Stormcloth Boots (10039) | 2.0 |  |  |  | 2.0 | 2.5 | 2.0 | 1.9 | 1.8 | 2.2 | 2.0 | unvalued: set not in the sim |  |
| 232 | Magister's Boots (16682) | 1.7 |  |  | 0.2 | 1.9 | 2.3 | 1.9 | 1.8 | 1.7 | 2.0 | 1.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (38 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 9.4 |  |  |  | 9.4 | 22.5 | 10.1 | 8.5 | 9.6 | 9.9 | 9.1 | top |  |
| 2 | Gloomrunner's Ring (278426) | 7.1 |  |  |  | 7.1 | 19.4 | 7.5 | 6.0 | 6.8 | 7.6 | 6.7 | top |  |
| 3 | Band of the Better Half (284716) | 12.2 |  |  |  | 12.2 | 16.6 | 12.4 | 14.0 | 13.3 | 11.7 | 11.5 | top, current | yes |
| 4 | Ring of Last Light (278311) | 8.7 |  |  |  | 8.7 | 16.1 | 9.0 | 8.5 | 8.3 | 8.8 | 8.7 | top |  |
| 5 | Don Julio's Band (19325) | 7.3 |  |  |  | 7.3 | 16.0 | 7.6 | 6.9 | 6.8 | 7.3 | 7.3 | top, guide |  |
| 6 | The Uncertain Circle (278945) | 13.0 |  |  |  | 13.0 | 15.9 | 13.3 | 13.0 | 12.9 | 13.0 | 11.7 | top |  |
| 7 | Warden's Signet of Ferocity (275981) | 6.6 |  |  |  | 6.6 | 15.6 | 6.8 | 6.5 | 6.8 | 6.9 | 6.6 | top |  |
| 8 | Watcher's Signet of Ferocity (275976) | 5.7 |  |  |  | 5.7 | 14.6 | 6.0 | 5.6 | 6.0 | 6.1 | 5.8 | top |  |
| 9 | Cutthroat's Signet (272408) | 6.3 |  |  |  | 6.3 | 14.5 | 6.7 | 5.3 | 6.0 | 6.8 | 5.9 | top, guide |  |
| 10 | Ring of Root and Star (278506) | 10.9 |  |  |  | 10.9 | 14.2 | 11.1 | 11.7 | 11.1 | 10.2 | 9.6 | top |  |
| 11 | Basaltus' Seal (278269) | 13.8 |  |  |  | 13.8 | 13.9 | 14.1 | 12.7 | 13.2 | 13.8 | 13.2 | top, current | yes |
| 12 | Tracker's Signet of Ferocity (275972) | 4.8 |  |  |  | 4.8 | 13.5 | 5.0 | 4.7 | 5.0 | 5.1 | 4.8 | top |  |
| 13 | Initiate's Signet of Ferocity (275968) | 4.2 |  |  |  | 4.2 | 12.8 | 4.4 | 4.1 | 4.4 | 4.5 | 4.2 | top |  |
| 14 | Warden's Signet of Vigilance (275984) | 10.4 |  |  |  | 10.4 | 12.7 | 10.6 | 10.4 | 9.9 | 9.5 | 8.7 | top, guide |  |
| 15 | Band of the Bound Wyrm (278395) | 2.0 |  |  |  | 2.0 | 12.6 | 2.2 | 1.7 | 2.0 | 2.1 | 2.0 | top |  |
| 16 | Signet of Darkhallow (278981) | 2.4 |  |  |  | 2.4 | 12.5 | 2.7 | 2.2 | 2.3 | 2.6 | 2.3 | top |  |
| 17 | Watcher's Signet of Vigilance (275980) | 9.9 |  |  |  | 9.9 | 12.1 | 10.1 | 10.0 | 9.5 | 9.0 | 8.2 | top |  |
| 18 | Blackstone Ring (17713) | 3.6 |  |  |  | 3.6 | 12.0 | 3.9 | 3.5 | 3.8 | 3.8 | 3.6 | top, guide |  |
| 19 | Tarnished Elven Ring (18500) | 3.9 |  |  |  | 3.9 | 11.7 | 4.3 | 3.1 | 3.7 | 4.0 | 3.5 | top |  |
| 20 | Tracker's Signet of Vigilance (275975) | 9.3 |  |  |  | 9.3 | 11.6 | 9.5 | 9.5 | 9.0 | 8.4 | 7.7 | top |  |
| 21 | Venomvessel Ring (280015) | 2.3 |  |  |  | 2.3 | 11.5 | 2.5 | 2.1 | 2.3 | 2.5 | 2.3 | guide |  |
| 22 | Ring of Violet Diamonds (278921) | 7.9 |  |  |  | 7.9 | 11.0 | 8.1 | 9.3 | 8.8 | 7.3 | 7.2 | top |  |
| 23 | Initiate's Signet of Vigilance (275971) | 8.4 |  |  |  | 8.4 | 10.6 | 8.6 | 8.8 | 8.3 | 7.5 | 6.9 | top |  |
| 24 | Rune Band of Wizardry (22339) | 1.7 |  |  |  | 1.7 | 9.9 | 1.9 | 1.5 | 1.7 | 1.8 | 1.7 | guide |  |
| 25 | Signet of the Soulless Rider (284102) | 3.7 |  |  | 1.1 | 4.8 | 9.3 | 5.1 | 5.0 | 5.2 | 5.0 | 4.9 | set partner |  |
| 26 | Myrmidon's Signet (2246) | 7.7 |  |  |  | 7.7 | 8.8 | 7.7 | 7.4 | 7.5 | 8.2 | 7.6 | top, guide |  |
| 27 | Legionnaire's Band (19510) | 7.8 |  |  |  | 7.8 | 8.6 | 8.0 | 7.3 | 7.7 | 8.3 | 7.6 | top |  |
| 30 | Loop of Lingering Echoes (278433) | 7.7 |  |  |  | 7.7 | 8.3 | 7.9 | 7.6 | 7.4 | 7.6 | 7.7 | top |  |
| 31 | Nordrassil's Ward (279518) | 7.9 |  |  |  | 7.9 | 7.7 | 8.1 | 6.6 | 6.8 | 7.8 | 7.0 | top |  |
| 32 | Nighthunt Signet (278547) | 6.7 |  |  |  | 6.7 | 7.5 | 6.9 | 6.3 | 6.5 | 7.1 | 6.5 | top |  |
| 33 | Magma Forged Band (22255) | 6.7 |  |  |  | 6.7 | 7.3 | 6.9 | 6.1 | 6.5 | 7.2 | 6.4 | top |  |
| 34 | Painweaver Band (13098) | 6.4 |  |  |  | 6.4 | 7.1 | 6.4 | 6.2 | 5.8 | 6.4 | 6.4 | top, guide |  |
| 36 | Drakeclaw Band of the Tiger (10795, suffix 694) | 6.6 |  |  |  | 6.6 | 6.2 | 6.9 | 5.6 | 6.1 | 6.6 | 5.9 | top |  |
| 39 | Band of the Ogre King (18522) | 5.5 |  |  |  | 5.5 | 6.6 | 5.5 | 5.7 | 5.6 | 5.8 | 5.6 | guide |  |
| 44 | Band of Flesh (13373) | 5.4 |  |  |  | 5.4 | 6.4 | 5.4 | 5.2 | 5.2 | 5.8 | 5.4 | guide |  |
| 53 | Ezra's Seal of Authenticity (276396) | 5.9 |  |  |  | 5.9 | 5.9 | 6.0 | 4.9 | 5.4 | 5.9 | 5.1 | guide |  |
| 139 | The Postmaster's Seal (13392) | 1.0 |  |  | 0.0 | 1.0 | 1.3 | 0.9 | 0.9 | 0.9 | 1.1 | 1.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Adaptive Combat Assistant (272437) | 5.7 | 6.5 |  |  | 12.2 | 15.2 | 12.3 | 13.6 | 12.9 | 11.4 | 11.3 | top, guide |  |
| 2 | Cannonball Runner (13382) | 0.3 | 7.3 |  |  | 7.6 | 11.5 | 7.7 | 7.5 | 7.7 | 7.6 | 7.6 | top, guide |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 10.7 |  |  | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | top |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 10.7 |  |  | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | top, guide |  |
| 5 | Prism of Duality (278304) | 0.6 | 0.2 |  |  | 0.8 | 10.3 | 1.1 | 0.6 | 1.0 | 0.9 | 0.8 | top |  |
| 6 | Royal Seal of Eldre'Thalas (18466) | 9.9 |  |  |  | 9.9 | 10.0 | 10.1 | 9.7 | 10.1 | 10.1 | 10.0 | top, current | yes |
| 7 | Left Tusk of Umbrinoth (278990) | 0.6 |  |  |  | 0.6 | 9.3 | 0.9 | 0.4 | 0.8 | 0.6 | 0.6 | top |  |
| 8 | Right Tusk of Umbrinoth (280573) | 5.7 |  |  |  | 5.7 | 8.7 | 5.8 | 7.1 | 6.4 | 4.9 | 4.8 | top |  |
| 9 | Smolderweb's Eye (13213) | 0.6 |  |  |  | 0.6 | 8.5 | 0.8 | 0.4 | 0.7 | 0.6 | 0.6 | top, guide |  |
| 10 | Blackhand's Breadth (13965) | 3.7 | 4.3 |  |  | 8.0 | 8.2 | 8.1 | 7.8 | 7.4 | 7.9 | 8.0 | top, current | yes |
| 11 | Rune of the Guard Captain (19120) | 1.8 |  |  |  | 1.8 | 7.5 | 2.1 | 1.8 | 2.1 | 1.9 | 1.9 | top, guide |  |
| 12 | The Hanging Thread (278939) | 5.6 |  |  |  | 5.6 | 6.9 | 5.6 | 5.9 | 5.5 | 5.7 | 5.4 | top |  |
| 13 | Inverted Stopwatch (278975) | 5.2 |  |  |  | 5.2 | 1.9 | 6.1 | 4.0 | 3.5 | 4.4 | 5.0 | top |  |
| 14 | Heart of Wyrmthalak (22321) | -0.0 | 6.0 |  |  | 6.0 | 5.9 | 6.0 | 5.9 | 5.9 | 6.0 | 6.0 | top, guide |  |
| 15 | Vigilance Charm (18370) | 2.5 | 2.8 |  |  | 5.3 | 5.6 | 5.3 | 5.4 | 5.5 | 5.3 | 5.3 | top |  |
| 16 | Behemoth Bones (280065) | 3.6 | 1.6 |  |  | 5.2 | 5.6 | 5.3 | 5.3 | 5.5 | 5.3 | 5.2 | top, guide |  |
| 17 | Arena Grand Master (19024) | 1.9 | 3.1 |  |  | 5.0 | 4.1 | 4.9 | 3.6 | 4.5 | 4.8 | 4.0 | top, guide |  |
| 18 | Infernal Lasso (219345) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top |  |
| 19 | Defiler's Talisman (20072) | 1.9 | 2.5 |  |  | 4.4 | 4.9 | 4.3 | 4.3 | 4.2 | 4.5 | 4.4 | top |  |
| 20 | Onyxia Blood Talisman (18406) | 4.3 |  |  |  | 4.3 | 1.9 | 4.7 | 1.6 | 2.8 | 3.7 | 2.3 | top |  |
| 21 | Seed of Eternity (278208) | 4.3 |  |  |  | 4.3 | 3.2 | 4.6 | 2.9 | 3.1 | 3.9 | 3.2 | top |  |
| 22 | The Lion Horn of Stormwind (14557) | 2.2 | 2.1 |  |  | 4.3 | 3.0 | 4.6 | 3.2 | 3.4 | 3.9 | 3.4 | top, guide |  |
| 23 | Lucky Shovelnose Tuft (280060) | 2.7 | 1.0 |  |  | 3.8 | 4.2 | 3.8 | 3.9 | 4.0 | 3.8 | 3.8 | top |  |
| 24 | Defender's Grip Stabilizer (272440) | 3.6 | -0.0 |  |  | 3.5 | 1.5 | 4.0 | 1.8 | 2.1 | 2.8 | 2.0 | top, guide |  |
| 25 | Defiler's Talisman (21115) | 1.6 | 1.9 |  |  | 3.5 | 3.9 | 3.4 | 3.4 | 3.3 | 3.6 | 3.5 | top |  |
| 26 | Frostwolf Insignia Rank 6 (17909) | 3.9 |  |  |  | 3.9 | 2.1 | 3.7 | 1.0 | 2.8 | 3.4 | 1.8 | top, unvalued: unmodelled use |  |
| 27 | Counterattack Lodestone (18537) | 3.1 |  |  |  | 3.1 | 3.5 | 3.2 | 3.3 | 3.4 | 3.2 | 3.2 | top, guide |  |
| 28 | Scalding Flamehoof (280074) | 2.9 |  |  |  | 2.9 | 3.2 | 3.0 | 2.7 | 2.8 | 3.1 | 2.8 | guide |  |
| 29 | Mark of Tyranny (13966) | 1.9 | 0.9 |  |  | 2.8 | 1.9 | 2.8 | 1.4 | 2.3 | 2.6 | 1.8 | guide |  |
| 43 | Smotts' Compass (4130) | 1.9 |  |  |  | 1.9 | 1.1 | 1.9 | 0.5 | 1.4 | 1.7 | 0.9 | guide |  |
| 44 | Frostwolf Insignia Rank 3 (17906) | 1.9 |  |  |  | 1.9 | 1.1 | 1.9 | 0.5 | 1.4 | 1.7 | 0.9 | unvalued: unmodelled use |  |
| 45 | Frostwolf Insignia Rank 4 (17907) | 1.9 |  |  |  | 1.9 | 1.1 | 1.9 | 0.5 | 1.4 | 1.7 | 0.9 | unvalued: unmodelled use |  |
| 46 | Frostwolf Insignia Rank 5 (17908) | 1.9 |  |  |  | 1.9 | 1.1 | 1.9 | 0.5 | 1.4 | 1.7 | 0.9 | unvalued: unmodelled use |  |
| 52 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 1.8 | 1.1 | 1.4 | 0.9 | 0.9 | 0.9 | unvalued: unmodelled use |  |
| 56 | Hand of Justice (11815) | 1.3 | 0.0 |  |  | 1.3 | 1.4 | 1.3 | 1.4 | 1.4 | 1.3 | 1.3 | guide |  |
| 59 | Force of Will (11810) | 1.1 | 0.0 |  |  | 1.1 | 0.5 | 1.3 | 0.6 | 0.7 | 0.9 | 0.7 | guide |  |
| 73 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.2 | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 76 | Hyper-Radiant Flame Reflector (18638) | -0.0 |  |  |  | -0.0 | -0.1 | -0.0 | -0.1 | -0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 79 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 114 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (41 of 763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Yjn'raathma, Sword of the Still Wind (278224) | 3.8 | 7.3 | 2.5 |  | 13.6 | 22.5 | 14.0 | 13.0 | 13.5 | 13.9 | 13.4 | top |  |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 2.0 | 2.5 | 6.5 |  | 11.0 | 21.6 | 11.2 | 10.7 | 11.1 | 11.2 | 11.0 | top |  |
| 3 | Ironfoe (11684) | 0.0 | 25.3 | -8.0 |  | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | top, guide |  |
| 4 | Stormwraith's Talon (278220) | 11.2 |  | 1.9 |  | 13.1 | 16.7 | 13.3 | 14.0 | 13.2 | 12.6 | 12.1 | top |  |
| 5 | Amalgamation Splitter (280207) | 6.0 | 10.3 |  |  | 16.2 | 16.6 | 16.4 | 15.4 | 15.7 | 16.7 | 15.8 | top, current | yes |
| 6 | Iceblade Hacker (13952) | 0.0 | 49.9 | -36.3 |  | 13.6 | 13.6 | 13.6 | 13.6 | 13.6 | 13.6 | 13.6 | top, guide |  |
| 7 | Dreadmire Hatchet (278227) | 4.1 |  | 5.4 |  | 9.5 | 10.3 | 9.6 | 9.7 | 9.7 | 9.7 | 9.6 | top |  |
| 8 | Deathbringer (17068) | 0.0 | 9.1 | 1.1 |  | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | top |  |
| 9 | Deepscar Knucklebreaker (278555) | 4.5 |  | 4.7 |  | 9.2 | 9.7 | 9.2 | 9.1 | 9.0 | 9.2 | 9.2 | top |  |
| 10 | Ironwood Blade (279259) | 4.4 |  | -4.1 |  | 0.3 | 9.1 | 0.6 | 0.2 | 0.5 | 0.6 | 0.4 | top, guide |  |
| 11 | Sacred Glade Talwar (278447) | 6.2 |  | 2.0 |  | 8.2 | 8.8 | 8.4 | 7.8 | 8.1 | 8.6 | 8.0 | top |  |
| 12 | Greenhammer (279261) | 5.0 |  | -4.9 |  | 0.1 | 8.5 | 0.4 | -0.6 | -0.1 | 0.5 | -0.1 | top, guide |  |
| 13 | Beastbreaker (278222) | 3.0 |  | 4.9 |  | 7.9 | 8.4 | 7.9 | 7.9 | 8.0 | 8.0 | 7.9 | top |  |
| 14 | Edge of Obsession (278670) | 5.5 |  | 2.5 |  | 8.0 | 8.2 | 8.2 | 7.2 | 7.6 | 8.4 | 7.6 | top |  |
| 15 | Eskhandar's Right Claw (18203) | 0.0 | 4.8 | 2.1 | 1.4 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 16 | Alcor's Sunrazor (14555) | -0.0 | 4.7 | 2.4 |  | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.2 | 7.2 | top |  |
| 17 | Deceit (228162) | 3.4 |  | 3.4 |  | 6.8 | 6.4 | 6.7 | 5.3 | 6.2 | 6.7 | 5.8 | top |  |
| 18 | Vis'kag the Bloodletter (17075) | 0.0 | 4.7 | 1.6 |  | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | top |  |
| 19 | Quel'Serrar (18348) | 2.1 | 3.0 | -0.1 |  | 5.0 | 5.6 | 4.9 | 4.9 | 4.8 | 5.2 | 5.0 | top, guide |  |
| 20 | Teebu's Blazing Longsword (1728) | 0.0 | 7.9 | -3.3 |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | top |  |
| 21 | Felstriker (12590) | 0.0 | 5.4 | -1.1 |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top, guide |  |
| 22 | Rumination (278218) | 2.5 |  | 1.4 |  | 3.9 | 4.2 | 4.0 | 4.1 | 4.2 | 4.0 | 4.0 | top |  |
| 26 | Thrash Blade (17705) | 0.0 | 15.0 | -13.4 |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | guide |  |
| 32 | Blade of Senseless Slaughter (284101) | 4.8 |  | -6.7 | 1.1 | -0.7 | -0.1 | -0.6 | -0.8 | -0.7 | -0.5 | -0.8 | set partner |  |
| 41 | Scaleguard Scimitar (280022) | 6.6 |  | -10.0 |  | -3.3 | -2.8 | -3.3 | -3.4 | -3.3 | -3.1 | -3.3 | guide |  |
| 50 | Talon of Tor'Rel (280012) | 2.5 |  | -7.2 |  | -4.7 | -4.3 | -4.7 | -4.7 | -4.7 | -4.6 | -4.7 | guide |  |
| 60 | Krol Blade (2244) | 6.3 |  | -11.7 |  | -5.4 | -4.8 | -5.3 | -5.6 | -5.9 | -5.5 | -5.4 | guide |  |
| 61 | Dal'Rend's Sacred Charge (12940) | 4.7 |  | -10.1 |  | -5.4 | -5.1 | -5.3 | -5.6 | -5.9 | -5.6 | -5.4 | guide |  |
| 62 | Mirah's Song (15806) | 5.2 |  | -10.6 |  | -5.4 | -5.2 | -5.2 | -5.8 | -5.5 | -5.2 | -5.6 | guide |  |
| 63 | Cinderedge Crescent (280029) | 4.9 |  | -10.8 |  | -5.9 | -5.2 | -5.9 | -6.0 | -6.2 | -5.8 | -5.9 | guide |  |
| 86 | Silent Fang (13953) | 0.0 |  | -7.4 |  | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | -7.4 | unvalued: unmodelled chance on hit |  |
| 87 | Julie's Dagger (6660) | 0.0 |  | -7.5 |  | -7.5 | -7.5 | -7.5 | -7.5 | -7.5 | -7.5 | -7.5 | unvalued: unmodelled chance on hit |  |
| 148 | Hurd Smasher (13198) | 0.0 |  | -11.7 |  | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | unvalued: unmodelled chance on hit |  |
| 156 | Enchanted Azsharite Felbane Dagger (10697) | 1.9 |  | -15.0 |  | -13.1 | -12.9 | -13.1 | -13.0 | -12.9 | -13.1 | -13.1 | unvalued: unmodelled use |  |
| 162 | Fist of Stone (17733) | 1.7 |  | -16.0 |  | -14.3 | -13.8 | -14.4 | -14.4 | -14.5 | -14.1 | -14.3 | unvalued: unmodelled chance on hit |  |
| 164 | Serenity (12781) | 0.0 |  | -13.9 |  | -13.9 | -13.9 | -13.9 | -13.9 | -13.9 | -13.9 | -13.9 | unvalued: unmodelled chance on hit |  |
| 167 | Demonfork (12621) | 0.0 |  | -14.1 |  | -14.1 | -14.1 | -14.1 | -14.1 | -14.1 | -14.1 | -14.1 | unvalued: unmodelled chance on hit |  |
| 173 | Jang'thraze the Protector (9380) | 0.0 |  | -14.8 |  | -14.8 | -14.8 | -14.8 | -14.8 | -14.8 | -14.8 | -14.8 | unvalued: unmodelled use, chance on hit |  |
| 174 | Jang'thraze the Protector (11086) | 0.0 |  | -14.8 |  | -14.8 | -14.8 | -14.8 | -14.8 | -14.8 | -14.8 | -14.8 | unvalued: unmodelled use, chance on hit |  |
| 186 | Fist of the Damned (10804) | 0.5 |  | -16.5 |  | -15.9 | -16.2 | -15.8 | -16.2 | -16.1 | -16.0 | -16.1 | unvalued: unmodelled chance on hit |  |
| 188 | Fist of Stone (17943) | 0.4 |  | -16.4 |  | -16.0 | -16.0 | -16.0 | -16.0 | -16.0 | -16.0 | -16.0 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 44.8 |  |  |  | 44.8 | 54.4 | 46.5 | 39.3 | 40.7 | 46.5 | 45.0 | top |  |
| 2 | The Immovable Object (19321) | 47.0 |  |  |  | 47.0 | 48.8 | 48.4 | 42.1 | 43.3 | 48.7 | 47.3 | top, current | yes |
| 3 | Bulwark of Lost Seasons (278216) | 46.7 |  |  |  | 46.7 | 47.3 | 48.5 | 40.4 | 41.6 | 48.1 | 46.0 | top |  |
| 4 | Evergreen Shield (279262) | 45.6 |  |  |  | 45.6 | 47.7 | 47.0 | 40.5 | 41.0 | 47.1 | 45.8 | top, guide |  |
| 5 | Barrow Bastion (278992) | 45.4 |  |  |  | 45.4 | 45.5 | 46.9 | 38.3 | 40.2 | 46.5 | 43.9 | top |  |
| 6 | Intricately Runed Shield (18696) | 43.0 |  |  |  | 43.0 | 44.4 | 44.4 | 38.5 | 39.7 | 44.5 | 43.3 | top, guide |  |
| 7 | Observer's Shield (18485) | 35.2 |  |  |  | 35.2 | 44.4 | 36.7 | 30.9 | 32.0 | 36.6 | 35.4 | top, guide |  |
| 8 | Barrier Shield (18499) | 42.1 |  |  |  | 42.1 | 43.1 | 43.6 | 36.4 | 39.5 | 44.3 | 42.7 | top, guide |  |
| 9 | Petrified Bark Shield (18352) | 41.5 |  |  |  | 41.5 | 42.5 | 42.9 | 37.2 | 38.4 | 42.9 | 41.8 | top |  |
| 10 | Bloodfur Bulwark (280063) | 40.1 |  |  |  | 40.1 | 41.5 | 41.4 | 34.6 | 37.5 | 42.4 | 40.7 | top, guide |  |
| 11 | Avalanchion's Stony Hide (18673) | 39.7 |  |  |  | 39.7 | 41.4 | 40.9 | 35.4 | 36.3 | 41.2 | 39.9 | top, guide |  |
| 12 | Dreadguard's Protector (18756) | 39.5 |  |  |  | 39.5 | 41.4 | 40.9 | 35.6 | 36.5 | 41.0 | 39.8 | top, guide |  |
| 13 | Fatebound Buckler (279831) | 39.3 |  |  |  | 39.3 | 40.9 | 40.6 | 35.2 | 36.3 | 40.8 | 39.4 | top |  |
| 14 | Raptorscale Bulwark (280014) | 39.2 |  |  |  | 39.2 | 40.1 | 40.7 | 34.3 | 35.8 | 40.5 | 38.8 | top |  |
| 15 | Draconian Deflector (12602) | 38.7 |  |  |  | 38.7 | 38.4 | 40.3 | 33.1 | 34.2 | 39.6 | 37.8 | top, guide |  |
| 16 | Triumphant Shield of the Tiger (15687, suffix 699) | 38.7 |  |  |  | 38.7 | 40.0 | 40.2 | 34.4 | 35.6 | 40.2 | 38.6 | top |  |
| 17 | Skullflame Shield (1168) | 36.5 | 2.3 |  |  | 38.7 | 40.1 | 40.1 | 34.4 | 35.1 | 40.0 | 38.9 | top |  |
| 18 | Masterwork Shield of the Tiger (10271, suffix 697) | 38.5 |  |  |  | 38.5 | 39.7 | 39.9 | 34.1 | 35.3 | 40.0 | 38.4 | top |  |
| 19 | Hyperion Shield of the Tiger (10367, suffix 697) | 38.5 |  |  |  | 38.5 | 39.7 | 39.9 | 34.1 | 35.3 | 40.0 | 38.4 | top |  |
| 20 | Exalted Shield of the Tiger (14982, suffix 697) | 38.5 |  |  |  | 38.5 | 39.7 | 39.9 | 34.1 | 35.3 | 40.0 | 38.4 | top |  |
| 21 | Mercurial Guard of the Tiger (10158, suffix 697) | 37.9 |  |  |  | 37.9 | 39.1 | 39.3 | 33.6 | 34.8 | 39.4 | 37.8 | top |  |
| 23 | Crest of Retribution (13375) | 37.0 |  |  |  | 37.0 | 38.4 | 38.3 | 32.4 | 34.4 | 38.8 | 37.4 | top |  |
| 24 | Blackskull Shield (1169) | 34.9 |  |  |  | 34.9 | 38.8 | 36.1 | 32.5 | 32.6 | 35.5 | 34.3 | guide |  |

## ranged (28 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 3.0 |  |  |  | 3.0 | 12.1 | 3.3 | 2.8 | 3.2 | 3.2 | 3.0 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 2.7 |  |  |  | 2.7 | 11.9 | 3.0 | 2.5 | 2.9 | 2.9 | 2.8 | top |  |
| 3 | Satyr's Bow (18323) | 1.0 |  |  |  | 1.0 | 8.9 | 1.2 | 0.8 | 1.1 | 1.0 | 1.0 | top, guide |  |
| 4 | Blackcrow (12651) | 1.5 |  |  |  | 1.5 | 8.5 | 1.7 | 1.1 | 1.5 | 1.6 | 1.4 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 2.5 |  |  |  | 2.5 | 6.9 | 2.7 | 2.5 | 2.7 | 2.7 | 2.5 | top, guide |  |
| 6 | Bloodseeker (19107) | 4.3 |  |  |  | 4.3 | 4.5 | 4.4 | 4.0 | 4.2 | 4.5 | 4.1 | top, guide |  |
| 7 | Precisely Calibrated Boomstick (2100) | 4.1 |  |  |  | 4.1 | 4.2 | 4.3 | 3.6 | 3.6 | 4.2 | 3.9 | top, guide |  |
| 8 | Dragonslayer's Javelin (228165) | 3.8 |  |  |  | 3.8 | 4.2 | 3.8 | 3.7 | 3.5 | 3.7 | 3.7 | top |  |
| 9 | Eaglehorn Long Bow (13023) | 3.9 |  |  |  | 3.9 | 4.0 | 4.0 | 3.3 | 3.6 | 4.2 | 3.6 | top |  |
| 10 | Ancient Bone Bow (18680) | 3.6 |  |  |  | 3.6 | 3.5 | 3.7 | 3.0 | 3.3 | 3.8 | 3.2 | top |  |
| 11 | Assassin's Throwing Axe (21135) | 3.6 |  |  |  | 3.6 | 3.5 | 3.7 | 3.0 | 3.3 | 3.8 | 3.2 | top |  |
| 12 | Escape Plan (287026) | 3.6 |  |  |  | 3.6 | 3.5 | 3.7 | 3.0 | 3.3 | 3.8 | 3.2 | top |  |
| 13 | Heartseeking Crossbow (13040) | 3.6 |  |  |  | 3.6 | 3.7 | 3.6 | 3.0 | 3.3 | 3.8 | 3.3 | top |  |
| 14 | Starlight Throwing Knives (278540) | 3.6 |  |  |  | 3.6 | 3.3 | 3.8 | 3.2 | 3.4 | 3.4 | 3.2 | top |  |
| 15 | Truesight Rifle (280083) | 3.3 |  |  |  | 3.3 | 3.7 | 3.4 | 3.2 | 3.0 | 3.3 | 3.3 | top, guide |  |
| 16 | Archstrike Bow of the Tiger (15289, suffix 684) | 3.4 |  |  |  | 3.4 | 3.6 | 3.6 | 3.2 | 3.4 | 3.6 | 3.3 | top |  |
| 17 | Hawkeye Bow of the Beast (15296, suffix 990031) | 3.2 |  |  |  | 3.2 | 3.6 | 3.2 | 2.9 | 3.0 | 3.4 | 3.0 | top |  |
| 17 | Hawkeye Bow of the Tiger (15296, suffix 682) | 3.2 |  |  |  | 3.2 | 3.3 | 3.3 | 2.9 | 3.1 | 3.4 | 3.0 | top |  |
| 18 | Guttbuster (13139) | 3.3 |  |  |  | 3.3 | 3.4 | 3.5 | 2.9 | 3.2 | 3.5 | 3.1 | top |  |
| 19 | Gryphonwing Long Bow (13022) | 3.2 |  |  |  | 3.2 | 3.4 | 3.3 | 2.8 | 3.0 | 3.5 | 3.0 | top |  |
| 20 | Carapace Spine Crossbow (18738) | 3.1 |  |  |  | 3.1 | 3.4 | 3.0 | 2.7 | 2.8 | 3.3 | 2.9 | top |  |
| 21 | Gorewood Bow (16996) | 2.9 |  |  |  | 2.9 | 3.4 | 2.9 | 2.7 | 2.7 | 3.1 | 2.8 | top, guide |  |
| 22 | Outrider's Bow (19558) | 2.9 |  |  |  | 2.9 | 3.3 | 2.9 | 2.6 | 2.6 | 3.1 | 2.8 | top |  |
| 23 | Ankle Slicers (284587) | 2.7 |  |  |  | 2.7 | 3.3 | 2.6 | 2.7 | 2.7 | 2.8 | 2.7 | top |  |
| 24 | Crystal Slugthrower (20722) | 2.7 |  |  |  | 2.7 | 3.2 | 2.8 | 2.8 | 2.8 | 2.8 | 2.7 | top |  |
| 25 | Blasthorn Bow of the Tiger (15288, suffix 681) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | 2.7 | 2.8 | 3.0 | 2.7 | top |  |
| 26 | Burnside Rifle of the Tiger (15324, suffix 681) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | 2.7 | 2.8 | 3.0 | 2.7 | top |  |
| 29 | Quillfire Bow of the Tiger (15295, suffix 681) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | 2.7 | 2.8 | 3.0 | 2.7 | top |  |

