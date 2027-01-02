# Shortlist: warrior_protection_max_dps

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7e185bd5405a802d2f1d`, in 7m48s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 318.0 (below 440 Defense), miss+dodge+parry+block 48.8% (below uncrushable).

Final set: hit 8.1% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 49.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 18.7409, Crit 9.9752, MeleeHaste 5.1374, Parry 2.9844, Hit 1.2840, BlockValue 0.9770
- below 8% hit: Hit 26.3389, Expertise 23.5823, Crit 9.3798, MeleeHaste 6.9956, Dodge 2.1834, Parry 2.1805
- above 8% hit: Expertise 18.9772, Crit 10.7410, MeleeHaste 5.8446, Parry 3.5838, Hit 1.6170, BlockValue 0.9820
- below 440 Defense: Expertise 20.7794, Crit 10.6156, MeleeHaste 10.1674, Parry 3.9713, Dodge 3.3856, Block 1.2766
- above 440 Defense: Expertise 21.9926, Crit 10.8789, MeleeHaste 8.4183, Parry 3.6902, Dodge 3.3756, Hit 1.4956
- below uncrushable: Expertise 17.7901, Crit 10.9087, MeleeHaste 5.0116, Parry 3.4178, Dodge 2.7149, Hit 1.9846
- above uncrushable: Expertise 17.8926, Crit 10.3828, MeleeHaste 5.5593, Parry 3.1516, Dodge 1.8668, Hit 1.0506

## head (44 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 50.8 |  |  |  | 50.8 | 102.1 | 53.2 | 48.6 | 52.8 | 52.2 | 49.3 | top, current | yes |
| 2 | Hood of Fractured Halls (278972) | 44.6 |  |  |  | 44.6 | 90.3 | 48.7 | 46.0 | 45.7 | 45.7 | 42.3 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 80.3 |  |  |  | 80.3 | 87.7 | 85.3 | 85.6 | 86.0 | 80.7 | 78.3 | top |  |
| 4 | Greathelm of Glory (280910) | 70.1 |  |  | 6.4 | 76.6 | 83.5 | 78.3 | 76.6 | 81.6 | 73.1 | 70.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Greathelm of the Colossus (278258) | 54.4 |  |  |  | 54.4 | 81.2 | 55.2 | 50.2 | 53.6 | 50.6 | 49.1 | top |  |
| 6 | Helm of the Unbreakable (278315) | 72.1 |  |  |  | 72.1 | 80.3 | 73.6 | 72.4 | 77.3 | 68.0 | 66.1 | top |  |
| 7 | Stalwart Helm (250599) | 25.8 |  |  |  | 25.8 | 78.1 | 26.7 | 22.2 | 25.8 | 25.6 | 23.6 | top |  |
| 8 | Helm of Glory (280904) | 66.4 |  |  | 7.0 | 73.4 | 76.2 | 75.3 | 74.9 | 76.6 | 70.0 | 69.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Helm of the Executioner (22411) | 37.8 |  |  |  | 37.8 | 76.2 | 38.7 | 33.5 | 36.6 | 35.1 | 32.9 | top |  |
| 10 | Crown of the Crescent Hunt (278302) | 38.1 |  |  |  | 38.1 | 74.9 | 44.0 | 39.9 | 38.4 | 40.2 | 35.8 | top |  |
| 11 | Mask of the Unforgiven (13404) | 22.2 |  |  |  | 22.2 | 71.4 | 24.3 | 22.2 | 24.2 | 24.5 | 20.8 | top |  |
| 12 | Helm of the Empty Vessel (278432) | 64.3 |  |  |  | 64.3 | 71.4 | 64.9 | 62.5 | 66.7 | 59.0 | 58.4 | top |  |
| 13 | Mask of Festering Madness (278237) | 37.5 |  |  |  | 37.5 | 71.3 | 42.6 | 40.4 | 38.7 | 39.2 | 35.6 | top |  |
| 14 | Scarlet Executioner's Guise (284086) | 25.2 |  |  |  | 25.2 | 64.2 | 25.9 | 24.7 | 26.3 | 25.4 | 24.3 | top |  |
| 15 | Starsong Circlet (278457) | 16.7 |  |  |  | 16.7 | 62.2 | 17.5 | 15.9 | 16.4 | 15.9 | 14.0 | top |  |
| 16 | Roostkeeper's Visage (278273) | 55.8 |  |  |  | 55.8 | 59.5 | 57.3 | 57.9 | 60.4 | 53.7 | 51.3 | top |  |
| 17 | Crown of Heroism (226860) | 53.1 |  |  | 4.1 | 57.2 | 57.2 | 58.3 | 53.6 | 56.3 | 53.5 | 52.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Crown of the Blackmaw (278960) | 52.4 |  |  |  | 52.4 | 53.0 | 53.6 | 49.0 | 51.9 | 49.2 | 47.9 | top |  |
| 19 | Helm of Wrath (16963) | 51.2 |  |  |  | 51.2 | 51.9 | 52.7 | 48.7 | 52.1 | 47.5 | 45.0 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 20 | Eye of Rend (12587) | 39.5 |  |  |  | 39.5 | 51.1 | 41.0 | 39.0 | 40.4 | 39.0 | 37.3 | top |  |
| 21 | Outlaw's Collar (279253) | 45.9 |  |  |  | 45.9 | 46.5 | 50.7 | 47.7 | 46.4 | 46.5 | 43.1 | top |  |
| 23 | Faceguard of Heroism (226869) | 44.3 |  |  | 4.1 | 48.5 | 48.9 | 49.7 | 46.2 | 48.9 | 45.8 | 43.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Helm of Valor (16731) | 43.0 |  |  | 4.4 | 47.4 | 49.1 | 49.2 | 44.8 | 46.1 | 44.3 | 42.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Defias Enforcer's Mask (287019) | 41.5 |  |  |  | 41.5 | 46.0 | 42.0 | 42.3 | 44.1 | 38.1 | 37.5 | top, unvalued: set not in the sim |  |
| 27 | Mask of the Dreadmother (278936) | 42.1 |  |  |  | 42.1 | 43.7 | 45.7 | 44.9 | 44.5 | 42.8 | 39.7 | top |  |
| 28 | Warbear Helm (252485) | 42.5 |  |  |  | 42.5 | 43.6 | 45.2 | 42.7 | 41.9 | 40.3 | 38.4 | top |  |
| 29 | Helm of Narv (2245) | 40.7 |  |  |  | 40.7 | 42.6 | 44.0 | 40.6 | 39.8 | 39.0 | 36.5 | top |  |
| 30 | Crown of Tyranny (13359) | 42.8 |  |  |  | 42.8 | 42.2 | 43.8 | 41.0 | 42.6 | 40.2 | 38.8 | top |  |
| 31 | Exalted Helmet of the Tiger (14979, suffix 723) | 38.6 |  |  |  | 38.6 | 43.6 | 42.1 | 39.5 | 39.7 | 39.4 | 38.0 | top |  |
| 32 | Moon Guard Warhelm (278524) | 42.5 |  |  |  | 42.5 | 43.0 | 43.3 | 40.7 | 42.4 | 39.8 | 38.7 | top |  |
| 37 | Savage Gladiator Helm (11729) | 32.6 |  |  | 5.3 | 37.9 | 39.1 | 40.1 | 37.1 | 37.0 | 36.0 | 34.3 | set partner |  |
| 38 | Lightforge Helm (16727) | 37.6 |  |  | 0.3 | 38.0 | 39.8 | 39.4 | 35.4 | 37.0 | 35.3 | 34.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Imperial Plate Helm (12427) | 33.8 |  |  | 4.6 | 38.3 | 39.3 | 38.6 | 35.3 | 37.4 | 35.2 | 34.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 52 | Shadowcraft Cap (16707) | 29.7 |  |  | 3.7 | 33.3 | 35.6 | 36.8 | 34.9 | 33.3 | 33.4 | 31.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Beaststalker's Cap (16677) | 28.3 |  |  | 3.7 | 32.0 | 34.5 | 35.5 | 32.5 | 31.4 | 31.8 | 29.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Blessed Plate Helm (250593) | 23.3 |  |  | 5.7 | 29.0 | 30.4 | 29.2 | 26.3 | 28.3 | 27.0 | 26.7 | set partner |  |
| 136 | Coif of Elements (16667) | 19.0 |  |  | 0.3 | 19.3 | 19.7 | 19.5 | 17.1 | 18.4 | 17.2 | 16.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Wildheart Cowl (16720) | 13.0 |  |  | 3.7 | 16.7 | 16.7 | 16.8 | 15.5 | 16.2 | 15.3 | 15.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Mask (16698) | 8.8 |  |  | 0.3 | 9.1 | 8.4 | 9.2 | 7.9 | 8.2 | 7.5 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Crown (16693) | 7.8 |  |  | 0.3 | 8.2 | 7.6 | 8.2 | 7.0 | 7.3 | 6.7 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Crown (16686) | 6.4 |  |  | 0.3 | 6.7 | 6.3 | 6.8 | 5.8 | 6.1 | 5.6 | 5.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | The Postmaster's Band (13390) | 6.4 |  |  | 0.1 | 6.5 | 6.1 | 6.6 | 5.6 | 5.8 | 5.4 | 5.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 220 | Twilight Cultist Cowl (20408) | 1.5 |  |  |  | 1.5 | 1.7 | 1.5 | 1.1 | 1.4 | 1.3 | 1.3 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gorget of Remorse (278475) | 42.1 |  |  |  | 42.1 | 59.7 | 42.7 | 43.9 | 45.7 | 39.6 | 39.1 | top, current | yes |
| 2 | Hunter's Trophy (278980) | 14.4 |  |  |  | 14.4 | 55.5 | 17.0 | 15.2 | 14.8 | 15.9 | 13.2 | top |  |
| 3 | Locket of Forbidden Love (279498) | 44.4 |  |  |  | 44.4 | 49.1 | 47.5 | 48.5 | 49.0 | 45.1 | 43.4 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 18.5 |  |  |  | 18.5 | 43.1 | 20.9 | 20.3 | 19.9 | 20.3 | 18.4 | top |  |
| 5 | Skywarden Pendant (278298) | 16.8 |  |  |  | 16.8 | 43.1 | 19.7 | 18.6 | 17.9 | 19.0 | 16.7 | top |  |
| 6 | Great Bear's Mark (278323) | 36.7 |  |  |  | 36.7 | 41.1 | 37.6 | 39.4 | 40.9 | 35.2 | 34.3 | top |  |
| 7 | Horn of Ve'han (275736) | 6.8 |  |  |  | 6.8 | 38.8 | 7.7 | 7.0 | 7.8 | 8.0 | 5.8 | top |  |
| 8 | Beads of Ogre Might (22150) | 12.9 |  |  |  | 12.9 | 38.0 | 13.4 | 12.6 | 13.2 | 12.8 | 11.6 | top |  |
| 9 | Star of Mystaria (12103) | 5.0 |  |  |  | 5.0 | 37.1 | 5.5 | 4.2 | 4.9 | 5.2 | 3.8 | top |  |
| 10 | Pendant of Celerity (22340) | 7.2 |  |  |  | 7.2 | 33.7 | 9.2 | 8.5 | 8.0 | 9.2 | 7.5 | top |  |
| 11 | Sentimental Locket (276740) | 8.0 |  |  |  | 8.0 | 33.6 | 8.4 | 8.4 | 9.0 | 8.1 | 7.5 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 7.4 |  |  |  | 7.4 | 31.7 | 7.8 | 6.4 | 6.9 | 6.9 | 5.6 | top |  |
| 13 | Riptide Pendant (278933) | 28.9 |  |  |  | 28.9 | 28.3 | 29.8 | 29.5 | 29.9 | 28.5 | 27.9 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 4.6 |  |  |  | 4.6 | 29.2 | 5.0 | 3.9 | 4.4 | 4.6 | 3.5 | top |  |
| 15 | King's Covenant (278495) | 1.4 |  |  |  | 1.4 | 29.0 | 1.8 | 1.0 | 1.6 | 2.2 | 1.2 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 24.4 |  |  |  | 24.4 | 26.8 | 27.6 | 27.3 | 25.2 | 25.5 | 23.9 | top |  |
| 17 | Eskhandar's Collar (18205) | 23.3 |  |  | 2.7 | 26.1 | 25.1 | 26.9 | 26.4 | 26.7 | 25.7 | 24.7 | top |  |
| 18 | Seed of Unreason (278271) | 22.5 |  |  |  | 22.5 | 22.5 | 23.4 | 23.7 | 24.1 | 23.1 | 22.6 | top |  |
| 19 | Mark of Fordring (15411) | 19.0 |  |  |  | 19.0 | 18.9 | 19.9 | 20.1 | 20.4 | 19.7 | 19.2 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 18.9 |  |  |  | 18.9 | 19.5 | 20.3 | 19.7 | 18.9 | 18.3 | 17.4 | top |  |
| 21 | Oath of Elune (278538) | 16.3 |  |  |  | 16.3 | 17.0 | 17.1 | 19.4 | 19.6 | 17.6 | 15.6 | top |  |
| 22 | Whisperchain Amulet (278453) | 17.1 |  |  |  | 17.1 | 16.0 | 17.9 | 17.6 | 17.9 | 16.3 | 15.6 | top |  |
| 23 | Shockseed Amulet (278546) | 16.4 |  |  |  | 16.4 | 15.7 | 17.3 | 17.5 | 17.0 | 16.3 | 15.7 | top |  |
| 24 | Conqueror's Medallion (12059) | 16.5 |  |  |  | 16.5 | 16.9 | 17.5 | 17.1 | 16.6 | 15.9 | 15.3 | top |  |
| 25 | Prismatic Pendant of the Tiger (12048, suffix 698) | 15.1 |  |  |  | 15.1 | 17.0 | 16.9 | 17.1 | 16.1 | 16.1 | 15.5 | top |  |
| 26 | Woven Ivy Necklace (19159) | 15.1 |  |  |  | 15.1 | 16.0 | 16.7 | 16.2 | 15.3 | 15.1 | 14.2 | top |  |
| 27 | Vermilion Necklace of the Tiger (12027, suffix 696) | 14.3 |  |  |  | 14.3 | 16.1 | 16.0 | 16.2 | 15.2 | 15.3 | 14.7 | top |  |
| 28 | Granite Necklace of the Tiger (12036, suffix 696) | 14.3 |  |  |  | 14.3 | 16.1 | 16.0 | 16.2 | 15.2 | 15.3 | 14.7 | top |  |
| 29 | Scout's Medallion (19534) | 13.6 |  |  |  | 13.6 | 15.2 | 16.2 | 15.6 | 13.9 | 14.5 | 13.1 | top |  |
| 30 | Jungle Necklace of the Tiger (12046, suffix 695) | 13.7 |  |  |  | 13.7 | 15.4 | 15.3 | 15.5 | 14.6 | 14.6 | 14.0 | top |  |
| 31 | Will of the Martyr (17044) | 15.2 |  |  |  | 15.2 | 15.0 | 15.3 | 15.1 | 15.2 | 14.0 | 13.6 | top |  |
| 32 | Imperial Jewel (11933) | 14.9 |  |  |  | 14.9 | 15.0 | 15.0 | 15.0 | 15.1 | 13.9 | 13.6 | top |  |
| 71 | Lei of Lilies (1315) | 4.7 |  |  |  | 4.7 | 4.1 | 4.8 | 4.2 | 4.2 | 3.8 | 3.5 | unvalued: unmodelled use |  |

## shoulder (43 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 65.7 |  |  | 7.0 | 72.6 | 80.5 | 75.4 | 72.7 | 75.3 | 69.6 | 67.9 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Pit Lord Pauldrons (278613) | 70.8 |  |  |  | 70.8 | 80.4 | 72.3 | 72.2 | 77.2 | 67.8 | 66.3 | top |  |
| 3 | Thundercrest Pauldrons (278297) | 70.6 |  |  |  | 70.6 | 79.3 | 73.8 | 72.9 | 76.0 | 69.2 | 67.0 | top |  |
| 4 | Pauldrons of Shattered Summits (278915) | 49.8 |  |  |  | 49.8 | 79.2 | 51.6 | 47.6 | 51.4 | 50.0 | 48.2 | top |  |
| 5 | Pauldrons of Glory (280909) | 61.3 |  |  | 6.4 | 67.8 | 74.5 | 69.1 | 67.6 | 72.1 | 64.6 | 62.6 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Shoulders of Glory (273946) | 58.0 |  |  | 7.0 | 65.0 | 71.9 | 67.3 | 65.1 | 67.4 | 62.3 | 60.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Pauldrons of Glory (273950) | 50.5 |  |  | 6.4 | 57.0 | 62.1 | 58.1 | 56.6 | 60.3 | 54.3 | 52.6 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 8 | Auroral Epaulets (278607) | 6.2 |  |  |  | 6.2 | 59.2 | 6.9 | 4.6 | 6.4 | 7.3 | 5.2 | top |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 52.6 |  |  |  | 52.6 | 59.1 | 53.2 | 51.1 | 54.9 | 48.6 | 48.3 | top |  |
| 10 | Doomwarden Spaulders (278987) | 52.5 |  |  |  | 52.5 | 58.1 | 53.9 | 55.4 | 57.9 | 50.5 | 48.8 | top |  |
| 11 | Spaulders of the King's Hunt (278410) | 27.6 |  |  |  | 27.6 | 58.0 | 31.3 | 27.7 | 27.5 | 28.5 | 25.4 | top |  |
| 12 | Truestrike Shoulders (12927) | 18.0 |  |  |  | 18.0 | 55.8 | 18.7 | 16.6 | 18.0 | 17.6 | 15.8 | top |  |
| 13 | Deepburn Mantle (278946) | 19.1 |  |  |  | 19.1 | 55.6 | 20.4 | 18.1 | 19.5 | 19.8 | 17.5 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 24.0 |  |  | 5.3 | 29.3 | 54.6 | 29.9 | 27.0 | 28.7 | 27.6 | 26.2 | top |  |
| 15 | Defiler's Plate Spaulders (20212) | 47.5 |  |  | 3.2 | 50.7 | 54.3 | 53.9 | 49.8 | 50.4 | 49.2 | 47.2 | top |  |
| 16 | Lightforge Spaulders (16729) | 29.7 |  |  | 0.3 | 30.1 | 54.2 | 31.4 | 27.3 | 29.3 | 28.5 | 26.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Pauldrons of the Hollow God (278431) | 14.3 |  |  |  | 14.3 | 52.2 | 14.9 | 11.4 | 13.5 | 13.6 | 11.7 | top |  |
| 18 | Drake Root Pauldrons (278394) | 47.2 |  |  |  | 47.2 | 51.1 | 50.2 | 46.0 | 47.0 | 45.7 | 44.0 | top |  |
| 19 | Hermit's Pauldron (275737) | 17.0 |  |  |  | 17.0 | 50.8 | 17.6 | 15.4 | 17.4 | 17.1 | 15.7 | top |  |
| 20 | Twin Fang Mantle (278660) | 36.0 |  |  |  | 36.0 | 50.7 | 38.7 | 37.0 | 36.5 | 35.7 | 33.9 | top |  |
| 22 | Defiler's Lamellar Spaulders (20184) | 45.2 |  |  |  | 45.2 | 49.0 | 48.3 | 44.5 | 45.1 | 44.1 | 42.3 | top |  |
| 23 | Mantle of Desire (278968) | 43.2 |  |  |  | 43.2 | 48.0 | 44.3 | 45.7 | 46.8 | 41.0 | 41.7 | top |  |
| 25 | Darkspear Spaulders (272108) | 45.7 |  |  |  | 45.7 | 45.6 | 46.8 | 42.1 | 44.7 | 42.5 | 41.0 | top |  |
| 26 | Spaulders of Heroism (226858) | 38.0 |  |  | 4.1 | 42.1 | 44.7 | 44.4 | 40.5 | 41.4 | 40.3 | 38.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 27 | Spaulders of Containment (287022) | 39.6 |  |  |  | 39.6 | 44.7 | 40.1 | 39.8 | 42.1 | 36.5 | 36.1 | top |  |
| 28 | Darkspear Epaulets (272106) | 39.0 |  |  |  | 39.0 | 42.4 | 44.4 | 41.7 | 40.2 | 41.4 | 38.3 | top |  |
| 30 | Pauldrons of Heroism (226867) | 36.7 |  |  | 4.1 | 40.9 | 43.2 | 43.3 | 40.2 | 41.4 | 40.1 | 38.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 31 | Defiler's Leather Shoulders (20194) | 35.2 |  |  | 3.2 | 38.4 | 41.2 | 41.6 | 39.5 | 38.6 | 38.1 | 36.1 | top |  |
| 33 | Darkspear Pauldrons (272105) | 35.2 |  |  |  | 35.2 | 38.1 | 40.5 | 38.8 | 36.6 | 37.9 | 34.9 | top |  |
| 34 | Spaulders of Valor (16733) | 33.9 |  |  | 4.4 | 38.3 | 40.4 | 40.4 | 37.4 | 38.6 | 37.4 | 35.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defiler's Chain Pauldrons (20158) | 27.7 |  |  | 3.2 | 30.9 | 33.6 | 34.4 | 31.4 | 30.5 | 30.9 | 28.7 | set partner |  |
| 49 | Shadowcraft Spaulders (16708) | 20.6 |  |  | 3.7 | 24.2 | 32.2 | 28.0 | 26.6 | 24.7 | 25.9 | 23.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Imperial Plate Shoulders (12428) | 24.1 |  |  | 4.6 | 28.7 | 29.6 | 28.9 | 26.2 | 27.9 | 26.4 | 26.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Beaststalker's Mantle (16679) | 20.8 |  |  | 3.7 | 24.5 | 25.8 | 26.4 | 23.8 | 23.7 | 23.6 | 22.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Defias Enforcer's Shoulderpads (276741) | 23.6 |  |  |  | 23.6 | 23.3 | 24.1 | 23.0 | 23.6 | 22.3 | 21.5 | unvalued: set not in the sim |  |
| 102 | Stormshroud Shoulders (15058) | 19.4 |  |  | 0.9 | 20.3 | 20.7 | 21.3 | 22.2 | 22.9 | 21.7 | 19.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 103 | Blessed Plate Pauldrons (250586) | 16.2 |  |  | 5.7 | 21.9 | 22.8 | 22.0 | 19.5 | 21.1 | 20.2 | 19.9 | set partner |  |
| 127 | Pauldrons of Elements (16669) | 17.2 |  |  | 0.3 | 17.5 | 18.1 | 17.7 | 16.2 | 16.8 | 15.6 | 15.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Wildheart Spaulders (16718) | 7.2 |  |  | 3.7 | 10.9 | 10.7 | 11.0 | 9.7 | 10.2 | 9.7 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Dreadmist Mantle (16701) | 8.1 |  |  | 0.3 | 8.5 | 7.8 | 8.5 | 7.3 | 7.6 | 7.0 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Magister's Mantle (16689) | 4.3 |  |  | 0.3 | 4.7 | 4.5 | 4.7 | 4.0 | 4.2 | 4.0 | 3.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Mantle (16695) | 3.4 |  |  | 0.3 | 3.7 | 3.7 | 3.8 | 3.1 | 3.4 | 3.2 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 1.4 |  |  |  | 1.4 | 1.5 | 1.4 | 1.0 | 1.3 | 1.2 | 1.2 | unvalued: set not in the sim |  |

## back (33 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 18.3 |  |  |  | 18.3 | 52.9 | 21.8 | 20.0 | 18.9 | 20.3 | 17.4 | top |  |
| 2 | Cloak of the Verdant Conclave (278446) | 44.9 |  |  |  | 44.9 | 52.6 | 46.0 | 49.2 | 51.7 | 43.8 | 42.8 | top | yes |
| 3 | Cloak of the Unerring (278412) | 25.7 |  |  |  | 25.7 | 51.8 | 27.4 | 26.1 | 26.2 | 25.7 | 24.0 | top, current |  |
| 4 | Eskhandar's Pelt (18204) | 22.7 |  |  | 2.7 | 25.5 | 49.7 | 26.7 | 25.2 | 26.3 | 25.9 | 24.1 | top |  |
| 5 | Regent's Veil (278550) | 18.6 |  |  |  | 18.6 | 42.8 | 19.5 | 18.0 | 18.9 | 18.0 | 15.9 | top |  |
| 6 | Howler's Furs (272414) | 15.9 |  |  |  | 15.9 | 41.0 | 16.3 | 15.3 | 16.1 | 15.5 | 14.3 | top |  |
| 7 | Stalwart Cloak (272415) | 10.9 |  |  |  | 10.9 | 35.4 | 11.3 | 9.0 | 10.1 | 9.9 | 8.5 | top |  |
| 8 | Astral Veil (278539) | 7.4 |  |  |  | 7.4 | 34.5 | 7.8 | 6.2 | 7.0 | 7.1 | 5.7 | top |  |
| 9 | Decayer's Drape (278270) | 6.7 |  |  |  | 6.7 | 32.5 | 7.1 | 7.5 | 7.1 | 6.9 | 6.2 | top |  |
| 10 | Drape of the Black Thorn (278215) | 27.5 |  |  |  | 27.5 | 26.7 | 28.4 | 27.6 | 28.1 | 26.7 | 25.7 | top |  |
| 11 | Arcanoweave Cloak (272411) | 2.4 |  |  |  | 2.4 | 27.6 | 2.7 | 1.8 | 2.5 | 3.0 | 2.0 | top |  |
| 12 | Cloak of Flames (3475) | 1.9 |  |  |  | 1.9 | 26.9 | 2.4 | 1.8 | 2.4 | 2.6 | 1.9 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 22.6 |  |  |  | 22.6 | 24.0 | 24.5 | 23.8 | 22.9 | 22.4 | 21.3 | top |  |
| 14 | Pale Moon Cloak (18734) | 15.6 |  |  |  | 15.6 | 23.1 | 15.8 | 15.4 | 15.8 | 13.8 | 13.5 | top |  |
| 15 | Phantom Commander Cloak (278259) | 18.3 |  |  |  | 18.3 | 21.9 | 22.2 | 22.0 | 19.7 | 21.0 | 19.2 | top |  |
| 16 | Deathguard's Cloak (20068) | 21.2 |  |  |  | 21.2 | 21.9 | 22.2 | 21.7 | 21.4 | 20.3 | 19.6 | top |  |
| 17 | Windserpent Scaled Cloak (284866) | 7.3 |  |  |  | 7.3 | 21.4 | 9.2 | 8.6 | 7.9 | 8.9 | 7.6 | top |  |
| 18 | Drape of the Black March (278917) | 20.0 |  |  |  | 20.0 | 18.8 | 21.2 | 20.3 | 20.9 | 20.5 | 19.5 | top |  |
| 19 | Cloak of the Tidemistress (276737) | 9.1 |  |  |  | 9.1 | 21.1 | 9.3 | 7.6 | 8.3 | 7.9 | 7.0 | top |  |
| 20 | Stoneskin Gargoyle Cape (13397) | 19.4 |  |  |  | 19.4 | 20.2 | 20.9 | 19.7 | 19.2 | 18.7 | 17.7 | top |  |
| 21 | Shifting Cloak (18511) | 15.8 |  |  |  | 15.8 | 19.3 | 18.8 | 20.5 | 18.8 | 18.9 | 16.6 | top |  |
| 22 | Fel Cape (279269) | 18.7 |  |  |  | 18.7 | 17.3 | 19.6 | 18.2 | 18.7 | 18.0 | 16.9 | top |  |
| 23 | Cape of the Black Baron (13340) | 16.9 |  |  |  | 16.9 | 19.5 | 19.5 | 19.5 | 18.0 | 18.5 | 17.3 | top |  |
| 24 | Shroud of Domination (22337) | 19.0 |  |  |  | 19.0 | 19.3 | 19.2 | 18.9 | 19.2 | 17.8 | 17.7 | top |  |
| 25 | Predator's Shroud (287044) | 16.8 |  |  |  | 16.8 | 17.5 | 18.4 | 17.5 | 16.6 | 16.4 | 15.2 | top |  |
| 26 | Phantasmal Cloak (18689) | 17.9 |  |  |  | 17.9 | 18.0 | 18.0 | 17.0 | 17.6 | 16.3 | 16.0 | top |  |
| 27 | Horseman's Unyielding Shroud (284100) | 16.6 |  |  | 0.9 | 17.5 | 17.3 | 17.7 | 17.0 | 17.2 | 15.9 | 15.5 | top |  |
| 28 | Chromatic Cloak (18509) | 16.1 |  |  |  | 16.1 | 15.0 | 17.1 | 17.6 | 17.6 | 15.5 | 15.4 | top |  |
| 29 | Shadow Prowler's Cloak (22269) | 14.8 |  |  |  | 14.8 | 16.7 | 17.5 | 16.7 | 15.1 | 15.8 | 14.3 | top |  |
| 30 | Master's Cloak of the Tiger (10249, suffix 696) | 15.2 |  |  |  | 15.2 | 17.1 | 16.9 | 16.9 | 16.1 | 16.1 | 15.5 | top |  |
| 31 | Adventurer's Cape of the Tiger (10258, suffix 696) | 15.2 |  |  |  | 15.2 | 17.1 | 16.9 | 16.9 | 16.1 | 16.1 | 15.5 | top |  |
| 32 | Masterwork Cape of the Tiger (10267, suffix 696) | 15.2 |  |  |  | 15.2 | 17.1 | 16.9 | 16.9 | 16.1 | 16.1 | 15.5 | top |  |
| 35 | Shadewood Cloak (18328) | 16.1 |  |  |  | 16.1 | 16.1 | 16.2 | 15.6 | 16.0 | 14.9 | 14.7 | top |  |

## chest (46 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 83.2 |  |  | 7.0 | 90.1 | 147.7 | 91.6 | 87.4 | 94.3 | 85.2 | 82.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 50.5 |  |  |  | 50.5 | 112.0 | 57.9 | 57.2 | 56.3 | 55.1 | 50.4 | top |  |
| 3 | Dynastic Breastplate (279486) | 63.9 |  |  |  | 63.9 | 97.4 | 65.9 | 59.7 | 64.1 | 61.8 | 59.1 | top |  |
| 4 | Chestguard of Glory (280908) | 57.3 |  |  | 6.4 | 63.7 | 93.6 | 66.7 | 60.8 | 64.8 | 62.5 | 58.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Breastplate of Heroism (226862) | 54.9 |  |  | 4.1 | 59.0 | 87.2 | 61.9 | 56.1 | 58.2 | 56.7 | 53.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Vest of the Lightless Sky (278509) | 57.8 |  |  |  | 57.8 | 85.1 | 62.6 | 60.2 | 60.2 | 59.7 | 56.4 | top |  |
| 7 | Convergence Plate (278500) | 74.9 |  |  |  | 74.9 | 82.8 | 75.6 | 72.0 | 77.2 | 68.9 | 68.2 | top |  |
| 8 | Warden's Resolve (278979) | 79.5 |  |  |  | 79.5 | 81.8 | 81.1 | 75.0 | 79.7 | 77.8 | 74.9 | top |  |
| 9 | Warplate of Burden (278452) | 74.6 |  |  |  | 74.6 | 81.1 | 79.5 | 75.4 | 77.0 | 75.4 | 73.4 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 46.6 |  |  |  | 46.6 | 75.8 | 52.0 | 49.4 | 47.7 | 48.1 | 44.5 | top |  |
| 11 | Tunic of the Restless (278449) | 35.4 |  |  |  | 35.4 | 72.1 | 41.2 | 38.4 | 36.5 | 37.2 | 33.3 | top |  |
| 12 | Furbolg Rib Protector (280084) | 28.8 |  |  |  | 28.8 | 69.3 | 32.8 | 28.9 | 28.8 | 30.1 | 26.6 | top |  |
| 13 | Dawn Armor (252483) | 37.6 |  |  |  | 37.6 | 67.9 | 44.9 | 43.0 | 40.4 | 43.3 | 39.1 | top |  |
| 14 | Ritualforged Breastplate (280210) | 39.5 |  |  |  | 39.5 | 65.4 | 40.1 | 36.0 | 38.6 | 36.6 | 35.0 | top |  |
| 15 | Burnished Pridescales (280073) | 37.1 |  |  |  | 37.1 | 63.7 | 37.8 | 32.7 | 36.1 | 34.4 | 32.8 | top |  |
| 16 | Savage Gladiator Chain (11726) | 53.8 |  |  | 5.3 | 59.1 | 60.8 | 62.9 | 59.8 | 60.3 | 59.3 | 56.9 | top |  |
| 17 | Wildfang Chainmail (278544) | 32.7 |  |  |  | 32.7 | 61.3 | 37.0 | 32.8 | 32.5 | 33.6 | 30.3 | top |  |
| 18 | Chestguard of Heroism (226872) | 52.6 |  |  | 4.1 | 56.7 | 59.5 | 60.0 | 55.8 | 57.8 | 55.6 | 52.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Robe of Withered Boughs (278236) | 10.1 |  |  |  | 10.1 | 59.9 | 10.9 | 8.3 | 9.8 | 10.2 | 8.0 | top |  |
| 20 | Blightbark Hauberk (278251) | 19.4 |  |  |  | 19.4 | 59.7 | 20.1 | 15.6 | 18.2 | 18.0 | 15.8 | top |  |
| 21 | Breastplate of the Chromatic Flight (12895) | 54.6 |  |  |  | 54.6 | 57.8 | 58.3 | 54.4 | 55.6 | 53.3 | 50.8 | top |  |
| 22 | Cuirass of the Broken Oath (278275) | 51.4 |  |  |  | 51.4 | 54.4 | 57.2 | 53.1 | 52.3 | 53.0 | 49.4 | top |  |
| 23 | Timbermaw Tunic (252484) | 52.6 |  |  |  | 52.6 | 56.4 | 56.6 | 56.1 | 55.5 | 54.5 | 53.0 | top |  |
| 25 | Dreambound Husk (278429) | 51.1 |  |  |  | 51.1 | 53.8 | 54.8 | 54.8 | 54.9 | 52.4 | 49.5 | top |  |
| 27 | Onyxia Scale Breastplate (15141) | 50.7 |  |  |  | 50.7 | 53.2 | 54.4 | 51.0 | 51.7 | 50.5 | 48.6 | top |  |
| 28 | Shadowcraft Tunic (16721) | 26.7 |  |  | 3.7 | 30.4 | 53.9 | 35.1 | 32.7 | 31.0 | 32.5 | 29.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Breastplate of Valor (16730) | 45.2 |  |  | 4.4 | 49.6 | 52.1 | 51.6 | 46.6 | 48.4 | 46.6 | 45.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Chain of the Dark Elder (278314) | 44.8 |  |  |  | 44.8 | 49.9 | 48.2 | 46.3 | 46.3 | 45.4 | 44.2 | top |  |
| 31 | Ogre Forged Hauberk (18530) | 43.2 |  |  |  | 43.2 | 46.1 | 47.5 | 44.6 | 44.2 | 44.3 | 41.8 | top |  |
| 35 | Silithid Queen's Husk (286590) | 44.1 |  |  |  | 44.1 | 44.4 | 45.2 | 40.2 | 43.2 | 41.1 | 39.5 | top |  |
| 39 | Beaststalker's Tunic (16674) | 35.4 |  |  | 3.7 | 39.0 | 42.5 | 42.8 | 39.8 | 39.0 | 39.0 | 36.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Lightforge Breastplate (16726) | 41.2 |  |  | 0.3 | 41.5 | 42.4 | 42.2 | 37.3 | 40.3 | 38.1 | 37.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Chest (12422) | 36.4 |  |  | 4.6 | 41.0 | 42.3 | 41.3 | 37.3 | 39.8 | 37.6 | 37.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Blessed Plate Chest (250594) | 34.0 |  |  | 5.7 | 39.7 | 41.7 | 40.0 | 36.5 | 39.2 | 37.1 | 36.8 | set partner |  |
| 65 | Defias Enforcer's Chest (287020) | 33.6 |  |  |  | 33.6 | 37.1 | 37.5 | 36.2 | 34.5 | 34.6 | 32.7 | unvalued: set not in the sim |  |
| 97 | Cadaverous Armor (14637) | 30.0 |  |  | 1.2 | 31.2 | 32.8 | 31.6 | 32.0 | 32.8 | 30.3 | 29.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 106 | Bloodmail Hauberk (14611) | 25.5 |  |  | 4.0 | 29.5 | 31.5 | 29.9 | 29.6 | 31.2 | 28.9 | 27.6 | set partner |  |
| 119 | Stormshroud Armor (15056) | 24.5 |  |  | 0.9 | 25.4 | 26.1 | 27.1 | 28.4 | 29.6 | 28.9 | 26.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 172 | Vest of Elements (16666) | 15.0 |  |  | 0.3 | 15.3 | 16.1 | 15.5 | 13.3 | 14.3 | 13.4 | 13.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Wildheart Vest (16706) | 10.3 |  |  | 3.7 | 13.9 | 13.7 | 14.0 | 12.2 | 12.9 | 12.3 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Dragonscale Breastplate (8367) | 13.3 |  |  |  | 13.3 | 13.1 | 13.6 | 12.1 | 13.5 | 10.6 | 10.8 | unvalued: unmodelled use |  |
| 215 | Dreadmist Robe (16700) | 11.8 |  |  | 0.3 | 12.2 | 11.9 | 12.3 | 11.7 | 11.3 | 10.3 | 9.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 243 | Devout Robe (16690) | 8.2 |  |  | 0.3 | 8.6 | 8.0 | 8.7 | 7.4 | 7.7 | 7.1 | 6.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 244 | The Postmaster's Tunic (13388) | 8.2 |  |  | 0.1 | 8.3 | 7.8 | 8.4 | 7.1 | 7.5 | 6.9 | 6.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 256 | Magister's Robes (16688) | 6.4 |  |  | 0.3 | 6.7 | 6.4 | 6.7 | 5.7 | 6.0 | 5.6 | 5.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 284 | Twilight Cultist Robe (20407) | 1.8 |  |  |  | 1.8 | 2.0 | 1.8 | 1.4 | 1.7 | 1.6 | 1.6 | unvalued: set not in the sim |  |

## wrist (43 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 31.0 |  |  |  | 31.0 | 62.3 | 34.1 | 37.2 | 35.2 | 31.5 | 30.0 | top |  |
| 2 | Nightwarden Bindings (278977) | 20.1 |  |  |  | 20.1 | 60.1 | 23.9 | 21.7 | 20.8 | 22.4 | 19.2 | top |  |
| 3 | Armplates of Dominion (278685) | 53.2 |  |  |  | 53.2 | 59.9 | 53.7 | 53.5 | 56.6 | 49.8 | 49.7 | top, current | yes |
| 4 | Kindred Bands (278499) | 23.1 |  |  |  | 23.1 | 50.8 | 26.7 | 24.1 | 23.3 | 24.5 | 21.7 | top |  |
| 5 | Bracers of Royal Authority (278549) | 32.5 |  |  |  | 32.5 | 46.3 | 32.9 | 30.5 | 32.4 | 30.5 | 29.9 | top |  |
| 6 | Stillwind's Bindings (278502) | 17.7 |  |  |  | 17.7 | 44.5 | 20.6 | 18.7 | 17.9 | 18.9 | 16.5 | top |  |
| 7 | Battleborn Armbraces (12936) | 18.0 |  |  |  | 18.0 | 43.3 | 19.1 | 16.6 | 18.6 | 18.9 | 17.3 | top |  |
| 8 | Spike Crested Bracers (280061) | 19.3 |  |  |  | 19.3 | 42.4 | 19.7 | 17.1 | 18.8 | 18.1 | 16.8 | top |  |
| 9 | Dream Prison Shackles (278507) | 18.2 |  |  |  | 18.2 | 40.9 | 19.2 | 16.1 | 18.2 | 17.6 | 15.4 | top |  |
| 10 | Gargantuan Wristguards (280010) | 19.9 |  |  |  | 19.9 | 40.5 | 20.4 | 17.7 | 19.4 | 18.6 | 17.3 | top |  |
| 11 | Astral Bindings (278300) | 36.2 |  |  |  | 36.2 | 40.2 | 37.1 | 38.3 | 40.0 | 34.7 | 33.5 | top |  |
| 12 | Blackmist Armguards (12966) | 14.1 |  |  |  | 14.1 | 39.0 | 14.5 | 13.2 | 14.1 | 12.9 | 11.8 | top |  |
| 13 | Slashclaw Bracers (13211) | 12.4 |  |  |  | 12.4 | 38.5 | 14.0 | 11.9 | 12.3 | 12.9 | 11.2 | top |  |
| 14 | Bearclaw Bracers (278322) | 36.7 |  |  |  | 36.7 | 36.7 | 37.7 | 35.0 | 36.8 | 35.0 | 34.0 | top |  |
| 15 | Time-Forgotten Bindings (287041) | 11.1 |  |  |  | 11.1 | 35.8 | 11.5 | 9.1 | 10.3 | 10.2 | 8.7 | top |  |
| 16 | Berserker Bracers (19578) | 33.4 |  |  |  | 33.4 | 35.5 | 35.0 | 32.8 | 33.5 | 32.1 | 31.2 | top |  |
| 17 | Bracers of Borrowed Power (280211) | 32.7 |  |  |  | 32.7 | 34.9 | 34.5 | 32.0 | 32.6 | 31.4 | 30.4 | top |  |
| 18 | Black Court Bindings (279047) | 7.2 |  |  |  | 7.2 | 31.8 | 7.6 | 6.0 | 6.8 | 6.8 | 5.5 | top |  |
| 19 | Moonwake Bands (278210) | 7.1 |  |  |  | 7.1 | 31.6 | 7.4 | 5.9 | 6.6 | 6.7 | 5.4 | top |  |
| 20 | Dreamsap Wristguards (278542) | 6.7 |  |  |  | 6.7 | 31.6 | 7.1 | 5.5 | 6.4 | 6.5 | 5.3 | top |  |
| 21 | Bracers of Heroism (226863) | 25.7 |  |  | 4.1 | 29.8 | 31.0 | 30.9 | 28.5 | 29.3 | 28.2 | 27.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Berserker Bracers (19580) | 29.0 |  |  |  | 29.0 | 31.0 | 30.4 | 28.6 | 29.2 | 28.0 | 27.3 | top |  |
| 23 | Forest Stalker's Bracers (19587) | 26.3 |  |  |  | 26.3 | 29.1 | 29.6 | 28.8 | 27.1 | 27.4 | 25.8 | top |  |
| 24 | Vambraces of Bound Spirit (278445) | 27.3 |  |  |  | 27.3 | 26.9 | 28.4 | 26.3 | 27.7 | 25.8 | 24.4 | top |  |
| 25 | Wristguards of Heroism (226865) | 23.2 |  |  | 4.1 | 27.3 | 28.0 | 28.3 | 26.2 | 27.2 | 26.0 | 24.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 27 | Vambraces of the Sadist (13400) | 26.0 |  |  |  | 26.0 | 26.0 | 26.9 | 24.9 | 26.3 | 25.4 | 24.5 | top |  |
| 28 | Bracers of Valor (16735) | 20.5 |  |  | 4.4 | 24.9 | 25.6 | 25.8 | 23.8 | 24.7 | 23.7 | 22.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Forest Stalker's Bracers (19589) | 22.7 |  |  |  | 22.7 | 25.2 | 25.6 | 25.0 | 23.4 | 23.7 | 22.3 | top |  |
| 30 | Gordok Bracers of Power (18533) | 24.2 |  |  |  | 24.2 | 25.3 | 24.4 | 22.7 | 24.1 | 22.5 | 22.3 | top |  |
| 31 | Black Steel Bindings (22205) | 23.3 |  |  |  | 23.3 | 24.9 | 24.7 | 22.8 | 23.2 | 22.4 | 21.6 | top |  |
| 32 | Tranquil Wristguards (279256) | 24.2 |  |  |  | 24.2 | 24.5 | 24.5 | 22.9 | 23.8 | 22.1 | 21.8 | top |  |
| 33 | Bands of the Abyss (278435) | 21.5 |  |  |  | 21.5 | 24.0 | 24.5 | 23.7 | 22.2 | 22.5 | 21.0 | top |  |
| 34 | Bracers of Natural Order (278458) | 23.6 |  |  |  | 23.6 | 24.1 | 23.8 | 22.3 | 23.3 | 21.6 | 21.3 | top |  |
| 35 | Blessed Plate Bracers (250590) | 17.6 |  |  | 5.7 | 23.2 | 24.0 | 23.4 | 21.9 | 23.0 | 21.8 | 21.7 | top |  |
| 38 | Beaststalker's Bindings (16681) | 16.2 |  |  | 3.7 | 19.8 | 21.9 | 22.4 | 21.0 | 19.9 | 20.5 | 19.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Lightforge Bracers (16722) | 20.5 |  |  | 0.3 | 20.8 | 22.0 | 21.8 | 19.8 | 20.4 | 19.7 | 19.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Imperial Plate Bracers (12425) | 16.6 |  |  | 4.6 | 21.1 | 21.7 | 21.3 | 19.7 | 20.7 | 19.6 | 19.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 55 | Shadowcraft Bracers (16710) | 13.9 |  |  | 3.7 | 17.5 | 19.4 | 20.1 | 19.2 | 17.8 | 18.5 | 17.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Bindings of Elements (16671) | 7.2 |  |  | 0.3 | 7.5 | 15.0 | 7.7 | 6.2 | 6.9 | 6.7 | 6.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Wildheart Bracers (16714) | 5.8 |  |  | 3.7 | 9.5 | 9.9 | 9.5 | 9.2 | 9.6 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Bracers (16703) | 5.6 |  |  | 0.3 | 5.9 | 5.4 | 5.9 | 5.2 | 5.3 | 4.9 | 4.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Devout Bracers (16697) | 4.1 |  |  | 0.3 | 4.5 | 4.1 | 4.5 | 3.9 | 4.0 | 3.7 | 3.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Magister's Bindings (16683) | 3.8 |  |  | 0.3 | 4.2 | 4.4 | 4.2 | 4.4 | 4.1 | 3.7 | 3.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 69.6 |  |  |  | 69.6 | 81.2 | 72.6 | 76.1 | 78.4 | 68.7 | 67.0 | top |  |
| 2 | Gauntlets of Glory (280899) | 64.6 |  |  | 7.0 | 71.5 | 80.4 | 74.5 | 72.9 | 75.2 | 69.1 | 67.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Great-Horn Gauntlets (278537) | 48.4 |  |  |  | 48.4 | 76.8 | 49.9 | 45.7 | 48.8 | 47.0 | 45.0 | top |  |
| 4 | Gloves of Bitter Service (278464) | 43.2 |  |  |  | 43.2 | 75.0 | 45.0 | 45.9 | 48.5 | 43.6 | 41.0 | top |  |
| 5 | Gauntlets of Glory (273945) | 57.3 |  |  | 7.0 | 64.2 | 72.1 | 66.7 | 65.5 | 67.6 | 62.0 | 60.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Huntmaster's Gauntlets (278277) | 59.0 |  |  |  | 59.0 | 65.7 | 59.6 | 58.2 | 61.8 | 54.7 | 54.3 | top |  |
| 7 | Songwood Grasps (278941) | 16.3 |  |  |  | 16.3 | 65.4 | 17.8 | 19.3 | 19.1 | 16.1 | 14.4 | top |  |
| 8 | Voone's Vice Grips (13963) | 19.6 |  |  |  | 19.6 | 58.1 | 21.7 | 18.4 | 19.2 | 19.7 | 17.1 | top |  |
| 9 | Mooncrusher Handguards (278924) | 50.4 |  |  |  | 50.4 | 55.7 | 51.6 | 52.7 | 55.2 | 48.3 | 46.8 | top |  |
| 10 | Legionmaster's Handgrips (278988) | 24.2 |  |  |  | 24.2 | 54.7 | 25.6 | 23.7 | 24.9 | 24.5 | 22.7 | top |  |
| 11 | Godhunter Grips (278390) | 37.1 |  |  |  | 37.1 | 52.5 | 40.7 | 39.1 | 37.9 | 37.6 | 35.5 | top |  |
| 12 | Thunderwake Handguards (278510) | 16.4 |  |  |  | 16.4 | 51.2 | 17.0 | 13.5 | 15.3 | 15.0 | 13.0 | top |  |
| 13 | Handguards of Glory (280905) | 41.2 |  |  | 6.4 | 47.6 | 49.3 | 50.1 | 47.3 | 49.2 | 47.3 | 44.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 14 | Raider Gauntlets (272095) | 47.0 |  |  |  | 47.0 | 50.0 | 49.1 | 46.1 | 47.1 | 45.1 | 44.0 | top |  |
| 15 | Gloves of Stolen Divinity (280209) | 42.7 |  |  |  | 42.7 | 45.4 | 47.3 | 46.0 | 44.4 | 44.6 | 42.2 | top |  |
| 16 | Gauntlets of Heroism (226861) | 40.8 |  |  | 4.1 | 45.0 | 45.4 | 46.0 | 43.1 | 45.2 | 43.2 | 42.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Handguards of Glory (273949) | 35.7 |  |  | 6.4 | 42.1 | 43.6 | 44.2 | 41.7 | 43.3 | 41.6 | 39.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 18 | Storm Gauntlets (12632) | 9.7 | 8.9 |  |  | 18.6 | 43.9 | 19.0 | 16.6 | 18.1 | 18.1 | 16.9 | top |  |
| 19 | Gauntlets of Accuracy (18349) | 15.5 |  |  |  | 15.5 | 43.3 | 18.3 | 16.3 | 16.1 | 17.5 | 15.3 | top |  |
| 20 | Death Grips (18722) | 28.5 |  |  |  | 28.5 | 43.1 | 28.9 | 26.6 | 28.8 | 27.3 | 26.9 | top |  |
| 21 | Raider Gauntlets (272096) | 40.0 |  |  |  | 40.0 | 42.8 | 42.0 | 39.4 | 40.2 | 38.6 | 37.6 | top |  |
| 22 | Starbreaker Gauntlets (278496) | 40.9 |  |  |  | 40.9 | 41.5 | 41.9 | 40.0 | 41.7 | 39.6 | 38.9 | top |  |
| 23 | Grips of Fading Life (278239) | 38.0 |  |  |  | 38.0 | 40.7 | 39.3 | 38.1 | 40.8 | 39.6 | 39.5 | top |  |
| 24 | Gemcutter's Grips (278918) | 39.6 |  |  |  | 39.6 | 39.7 | 40.6 | 38.5 | 40.2 | 37.8 | 37.2 | top |  |
| 26 | Chillhowl's Dominion (279493) | 38.5 |  |  |  | 38.5 | 40.4 | 39.4 | 37.0 | 39.6 | 37.1 | 35.9 | top |  |
| 27 | Raider Gloves (272099) | 35.2 |  |  |  | 35.2 | 38.9 | 39.9 | 38.5 | 36.1 | 36.5 | 34.2 | top |  |
| 29 | Stormshroud Gloves (21278) | 13.8 |  |  | 0.9 | 14.7 | 39.5 | 15.8 | 14.4 | 15.7 | 16.1 | 14.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 30 | Heavy Thorium Gauntlets (279264) | 35.8 |  |  |  | 35.8 | 37.4 | 37.3 | 35.9 | 38.4 | 35.9 | 33.9 | top |  |
| 32 | Suffocating Gauntlets (278418) | 35.2 |  |  |  | 35.2 | 32.7 | 36.6 | 36.8 | 37.7 | 37.2 | 33.3 | top |  |
| 33 | Longwatch Handguards (278205) | 32.1 |  |  |  | 32.1 | 36.1 | 37.4 | 35.7 | 34.0 | 35.7 | 33.1 | top |  |
| 34 | Reiver Claws (13162) | 35.6 |  |  |  | 35.6 | 35.7 | 36.6 | 33.4 | 35.5 | 33.9 | 32.8 | top |  |
| 35 | Gauntlets of Valor (16737) | 30.0 |  |  | 4.4 | 34.4 | 36.1 | 35.6 | 33.6 | 35.2 | 33.5 | 32.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Handguards of Heroism (226870) | 29.0 |  |  | 4.1 | 33.1 | 35.0 | 34.0 | 33.9 | 35.8 | 33.2 | 31.0 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 42 | Bloodmail Gauntlets (14615) | 29.2 |  |  | 4.0 | 33.2 | 33.1 | 34.1 | 32.3 | 33.6 | 32.4 | 31.6 | set partner |  |
| 44 | Dreadmist Wraps (16705) | 8.7 |  |  | 0.3 | 9.0 | 33.4 | 9.4 | 7.7 | 8.4 | 8.3 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Gauntlets of Elements (16672) | 8.2 |  |  | 0.3 | 8.5 | 31.5 | 8.9 | 6.7 | 8.1 | 8.2 | 7.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Shadowcraft Gloves (16712) | 23.0 |  |  | 3.7 | 26.7 | 28.7 | 29.1 | 28.1 | 27.1 | 27.0 | 25.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Imperial Plate Gauntlets (250589) | 23.6 |  |  | 4.6 | 28.2 | 28.9 | 28.4 | 25.9 | 27.5 | 25.9 | 25.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 68 | Savage Gladiator Grips (11730) | 21.1 |  |  | 5.3 | 26.4 | 27.7 | 28.1 | 26.1 | 26.0 | 25.6 | 24.4 | set partner |  |
| 82 | Lightforge Gauntlets (16724) | 25.0 |  |  | 0.3 | 25.3 | 26.5 | 25.5 | 23.0 | 24.8 | 23.2 | 22.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Cadaverous Gloves (14640) | 22.8 |  |  | 1.2 | 24.0 | 24.6 | 24.2 | 23.4 | 24.1 | 22.4 | 22.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 106 | Beaststalker's Gloves (16676) | 18.2 |  |  | 3.7 | 21.8 | 23.8 | 24.2 | 22.3 | 21.7 | 22.0 | 20.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Blessed Plate Gauntlet (250588) | 17.9 |  |  | 5.7 | 23.5 | 23.9 | 23.7 | 21.1 | 22.5 | 21.4 | 20.9 | set partner |  |
| 214 | Wildheart Gloves (16717) | 2.5 |  |  | 3.7 | 6.1 | 6.4 | 6.1 | 5.5 | 5.9 | 5.9 | 5.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Magister's Gloves (16684) | 5.0 |  |  | 0.3 | 5.3 | 5.0 | 5.4 | 4.6 | 4.8 | 4.5 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Devout Gloves (16692) | 5.0 |  |  | 0.3 | 5.3 | 5.0 | 5.4 | 4.6 | 4.8 | 4.5 | 4.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (42 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 34.4 |  |  |  | 34.4 | 67.2 | 38.4 | 36.3 | 35.2 | 35.7 | 32.6 | top |  |
| 2 | Warbelt of the Wildlord (279497) | 37.5 |  |  |  | 37.5 | 58.3 | 38.1 | 35.5 | 37.3 | 35.1 | 34.0 | top |  |
| 3 | Shattering Star Girdle (278303) | 45.1 |  |  |  | 45.1 | 57.4 | 46.3 | 42.3 | 44.7 | 42.7 | 40.9 | top, current | yes |
| 4 | Girdle of the Drowned (278424) | 31.0 |  |  |  | 31.0 | 57.0 | 31.6 | 28.0 | 30.4 | 29.0 | 27.6 | top |  |
| 5 | Moonsplitter Cord (278308) | 28.1 |  |  |  | 28.1 | 56.3 | 33.2 | 31.7 | 30.3 | 32.4 | 29.1 | top |  |
| 6 | Brigam Girdle (13142) | 30.1 |  |  |  | 30.1 | 55.7 | 30.7 | 27.1 | 29.3 | 27.9 | 26.4 | top |  |
| 7 | Winterhide Cinch (278616) | 46.9 |  |  |  | 46.9 | 50.7 | 48.1 | 48.4 | 50.3 | 45.1 | 44.3 | top |  |
| 8 | Wildkeeper's Cord (278204) | 10.7 |  |  |  | 10.7 | 47.8 | 11.3 | 8.8 | 10.1 | 10.2 | 8.4 | top |  |
| 9 | Marksman's Girdle (22232) | 18.5 |  |  |  | 18.5 | 47.1 | 22.4 | 20.5 | 19.5 | 21.3 | 18.7 | top |  |
| 10 | Rootbound Girdle (278240) | 21.4 |  |  |  | 21.4 | 46.5 | 22.5 | 18.9 | 21.4 | 20.6 | 18.0 | top |  |
| 11 | Frost Giant Belt (279517) | 44.9 |  |  |  | 44.9 | 45.8 | 46.0 | 43.3 | 45.5 | 43.3 | 42.5 | top |  |
| 12 | Fallen World Girdle (278926) | 44.3 |  |  |  | 44.3 | 45.0 | 45.5 | 41.6 | 44.4 | 44.0 | 41.6 | top |  |
| 13 | Valiant's Waistguard (272403) | 40.1 |  |  |  | 40.1 | 44.6 | 44.4 | 41.7 | 40.8 | 40.8 | 38.7 | top |  |
| 14 | Worldbreaker Belt (278989) | 42.0 |  |  |  | 42.0 | 43.7 | 42.7 | 40.1 | 42.4 | 40.0 | 39.6 | top |  |
| 15 | Defiler's Plate Girdle (20204) | 37.5 |  |  | 3.2 | 40.7 | 41.3 | 41.7 | 39.2 | 41.2 | 39.4 | 38.6 | top |  |
| 16 | Darklash Girdle (278951) | 36.2 |  |  |  | 36.2 | 38.6 | 40.8 | 38.2 | 37.0 | 37.8 | 35.0 | top |  |
| 17 | Waistband of Ala'ro (278320) | 16.0 |  |  |  | 16.0 | 40.6 | 16.5 | 13.2 | 14.8 | 14.3 | 12.6 | top |  |
| 18 | Belt of Heroism (226864) | 34.0 |  |  | 4.1 | 38.1 | 40.4 | 40.0 | 37.3 | 37.9 | 36.7 | 35.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Belt of Faded Steps (278416) | 37.1 |  |  |  | 37.1 | 37.0 | 38.1 | 36.2 | 37.6 | 35.7 | 34.9 | top |  |
| 20 | Cord of Ancient Burden (278497) | 32.2 |  |  |  | 32.2 | 35.8 | 37.8 | 38.0 | 36.0 | 36.5 | 32.5 | top |  |
| 21 | Waistguard of Heroism (226866) | 31.8 |  |  | 4.1 | 35.9 | 37.2 | 37.6 | 35.6 | 37.0 | 35.3 | 33.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Belt of Fallen Kingdoms (278513) | 34.9 |  |  |  | 34.9 | 34.6 | 36.4 | 34.4 | 36.2 | 33.7 | 31.8 | top |  |
| 23 | Belt of Valor (16736) | 30.0 |  |  | 4.4 | 34.4 | 36.3 | 36.3 | 34.7 | 35.7 | 34.4 | 32.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Waistguard of the Inexorable (278944) | 34.6 |  |  |  | 34.6 | 35.7 | 34.9 | 31.6 | 33.7 | 31.5 | 30.9 | top |  |
| 25 | Defiler's Chain Girdle (20150) | 31.4 |  |  | 3.2 | 34.6 | 34.6 | 35.6 | 34.0 | 35.3 | 33.8 | 32.8 | top |  |
| 26 | Waistguard of Hidden Splendor (278916) | 33.7 |  |  |  | 33.7 | 33.4 | 35.4 | 32.0 | 34.4 | 33.8 | 32.3 | top |  |
| 27 | Omokk's Girth Restrainer (13959) | 34.2 |  |  |  | 34.2 | 34.6 | 35.2 | 32.7 | 34.6 | 33.1 | 32.3 | top |  |
| 28 | Lightforge Belt (16723) | 21.2 |  |  | 0.3 | 21.6 | 35.0 | 21.9 | 19.2 | 21.0 | 20.0 | 19.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Defiler's Lamellar Girdle (20177) | 34.0 |  |  |  | 34.0 | 34.7 | 34.9 | 32.6 | 34.6 | 33.1 | 32.4 | top |  |
| 30 | Might of the Timbermaw (19044) | 32.3 |  |  |  | 32.3 | 34.8 | 34.8 | 34.2 | 33.2 | 32.4 | 31.3 | top |  |
| 35 | Bloodmail Belt (14614) | 27.1 |  |  | 4.0 | 31.1 | 33.2 | 33.3 | 31.7 | 31.3 | 30.8 | 29.6 | set partner |  |
| 37 | Defiler's Leather Girdle (20190) | 28.8 |  |  | 3.2 | 32.0 | 32.0 | 33.0 | 31.9 | 32.9 | 31.6 | 30.8 | set partner |  |
| 48 | Blessed Plate Belt (250592) | 22.3 |  |  | 5.7 | 27.9 | 29.2 | 28.1 | 26.3 | 27.8 | 26.3 | 26.2 | set partner |  |
| 49 | Shadowcraft Belt (16713) | 22.7 |  |  | 3.7 | 26.4 | 28.4 | 28.9 | 27.9 | 26.8 | 26.7 | 25.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Imperial Plate Belt (12424) | 21.9 |  |  | 4.6 | 26.5 | 27.1 | 26.6 | 24.6 | 25.9 | 24.4 | 24.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Beaststalker's Belt (16680) | 20.0 |  |  | 3.7 | 23.6 | 25.6 | 25.4 | 24.1 | 23.8 | 23.6 | 22.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Cadaverous Belt (14636) | 22.2 |  |  | 1.2 | 23.5 | 24.4 | 23.7 | 24.2 | 24.7 | 22.7 | 21.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 143 | Cord of Elements (16673) | 15.0 |  |  | 0.3 | 15.4 | 16.4 | 15.5 | 15.0 | 15.4 | 14.3 | 14.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Wildheart Belt (16716) | 6.4 |  |  | 3.7 | 10.1 | 9.8 | 10.2 | 9.1 | 9.4 | 9.0 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Dreadmist Belt (16702) | 5.9 |  |  | 0.3 | 6.2 | 6.0 | 6.3 | 5.8 | 5.8 | 5.3 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Magister's Belt (16685) | 4.0 |  |  | 0.3 | 4.3 | 4.3 | 4.4 | 4.1 | 4.1 | 3.7 | 3.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Belt (16696) | 3.0 |  |  | 0.3 | 3.3 | 3.2 | 3.3 | 2.8 | 3.0 | 2.8 | 2.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 51.6 |  |  |  | 51.6 | 104.1 | 53.3 | 49.0 | 53.2 | 51.8 | 49.5 | top |  |
| 2 | Legplates of Glory (280901) | 63.2 |  |  | 7.0 | 70.2 | 101.5 | 73.8 | 67.5 | 69.7 | 68.2 | 64.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Mortal King Legguards (278486) | 91.2 |  |  |  | 91.2 | 101.2 | 95.4 | 92.8 | 96.1 | 88.7 | 86.6 | top |  |
| 4 | Outrider's Plate Legguards (22651) | 62.5 |  |  |  | 62.5 | 88.4 | 64.1 | 58.5 | 62.3 | 59.4 | 57.1 | top |  |
| 5 | Legplates of Predatory Instinct (278411) | 48.6 |  |  |  | 48.6 | 87.8 | 49.5 | 43.6 | 47.6 | 45.3 | 43.2 | top |  |
| 6 | Legplates of Glory (273944) | 53.8 |  |  | 7.0 | 60.8 | 86.5 | 63.9 | 58.7 | 60.4 | 59.1 | 56.3 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Leggings of the White Summit (278319) | 47.5 |  |  |  | 47.5 | 79.1 | 49.0 | 45.8 | 47.7 | 45.7 | 43.3 | top |  |
| 8 | Outrider's Chain Leggings (22673) | 47.7 |  |  |  | 47.7 | 77.3 | 54.8 | 50.9 | 49.2 | 51.3 | 46.6 | top |  |
| 9 | Talusguard Legplates (278920) | 75.0 |  |  |  | 75.0 | 76.0 | 76.7 | 73.5 | 76.9 | 76.2 | 72.8 | top |  |
| 10 | Dusksong Dungarees (278294) | 62.3 |  |  |  | 62.3 | 70.6 | 68.0 | 68.4 | 67.6 | 62.3 | 59.6 | top |  |
| 11 | Legplates of Valor (16732) | 62.5 |  |  | 4.4 | 66.9 | 70.5 | 69.1 | 64.7 | 66.5 | 65.5 | 63.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Greatbear Legguards (278958) | 60.5 |  |  |  | 60.5 | 67.1 | 64.3 | 65.3 | 66.2 | 60.3 | 57.4 | top |  |
| 13 | Legguards of Heroism (226868) | 59.8 |  |  | 4.1 | 64.0 | 65.5 | 65.1 | 60.5 | 63.9 | 62.3 | 60.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Handcrafted Mastersmith Leggings (13498) | 58.1 |  |  |  | 58.1 | 64.8 | 58.7 | 57.1 | 60.8 | 54.1 | 53.9 | top |  |
| 15 | Nightsaber Leggings (279488) | 36.0 |  |  |  | 36.0 | 63.7 | 41.1 | 37.6 | 35.8 | 36.9 | 32.9 | top |  |
| 16 | Cloudkeeper Legplates (14554) | 52.5 | 6.2 |  |  | 58.7 | 62.9 | 62.4 | 57.9 | 58.4 | 57.3 | 55.1 | top |  |
| 17 | Prestor's Stride (278553) | 34.4 |  |  |  | 34.4 | 62.7 | 39.4 | 35.8 | 34.7 | 35.5 | 32.2 | top |  |
| 18 | Azerothium Legplates (279265) | 58.6 |  |  |  | 58.6 | 62.4 | 62.1 | 57.1 | 58.0 | 56.1 | 54.0 | top |  |
| 19 | Dreadspun Legwraps (278934) | 24.7 |  |  |  | 24.7 | 61.0 | 26.1 | 23.9 | 25.3 | 23.9 | 21.6 | top |  |
| 20 | Legguards of Glory (280907) | 51.9 |  |  | 6.4 | 58.3 | 59.0 | 60.5 | 57.2 | 60.7 | 57.3 | 54.4 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 21 | Legplates of Heroism (226859) | 50.8 |  |  | 4.1 | 55.0 | 58.6 | 57.3 | 53.5 | 54.9 | 52.9 | 51.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 22 | Undertow Legplates (278932) | 54.1 |  |  |  | 54.1 | 56.3 | 55.6 | 52.0 | 55.5 | 53.2 | 52.5 | top |  |
| 25 | Legguards of Glory (273948) | 43.6 |  |  | 6.4 | 50.0 | 50.5 | 51.9 | 49.1 | 52.0 | 49.2 | 46.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 28 | Leggings of Forgotten Duty (278248) | 45.9 |  |  |  | 45.9 | 48.4 | 47.6 | 48.6 | 50.6 | 45.6 | 43.3 | top |  |
| 29 | Outrider's Leather Pants (22740) | 44.8 |  |  |  | 44.8 | 47.3 | 50.5 | 47.3 | 45.4 | 46.1 | 42.5 | top |  |
| 30 | Legplates of Reinforced Crystal (280024) | 48.9 |  |  |  | 48.9 | 49.4 | 50.0 | 45.5 | 48.4 | 45.9 | 44.6 | top |  |
| 31 | Legguards of Bitter Cold (278611) | 48.7 |  |  |  | 48.7 | 49.1 | 49.8 | 47.1 | 49.1 | 46.5 | 45.5 | top |  |
| 38 | Savage Gladiator Leggings (11728) | 36.6 |  |  | 5.3 | 42.0 | 44.7 | 45.2 | 42.6 | 41.9 | 41.4 | 39.4 | set partner |  |
| 39 | Lightforge Legplates (16728) | 41.7 |  |  | 0.3 | 42.0 | 44.9 | 43.9 | 40.2 | 41.7 | 40.0 | 38.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defias Enforcer's Legguards (276746) | 15.2 |  |  |  | 15.2 | 43.0 | 19.1 | 18.6 | 17.0 | 18.2 | 16.3 | unvalued: set not in the sim |  |
| 50 | Imperial Plate Leggings (12429) | 35.4 |  |  | 4.6 | 40.0 | 41.1 | 40.3 | 36.6 | 38.9 | 36.6 | 36.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Bloodmail Legguards (14612) | 34.6 |  |  | 4.0 | 38.6 | 40.9 | 40.9 | 38.4 | 38.5 | 37.5 | 36.1 | set partner |  |
| 57 | Beaststalker's Pants (16678) | 30.7 |  |  | 3.7 | 34.3 | 38.8 | 38.8 | 36.7 | 35.1 | 36.0 | 33.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Blessed Plate Leggings (250591) | 26.8 |  |  | 5.7 | 32.5 | 33.0 | 32.7 | 28.8 | 30.9 | 29.2 | 28.4 | set partner |  |
| 89 | Shadowcraft Pants (16709) | 25.0 |  |  | 3.7 | 28.6 | 31.8 | 32.9 | 31.2 | 29.0 | 30.0 | 27.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Cadaverous Leggings (14638) | 30.5 |  |  | 1.2 | 31.7 | 32.6 | 32.1 | 32.0 | 32.8 | 30.2 | 29.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 98 | Magister's Leggings (16687) | 8.6 |  |  | 0.3 | 9.0 | 31.0 | 9.3 | 7.6 | 8.4 | 8.3 | 7.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Pants (15057) | 23.9 |  |  | 0.9 | 24.8 | 25.5 | 26.5 | 27.9 | 29.0 | 28.3 | 26.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Krol'dok Warplate Legplates (287013) | 26.3 |  |  |  | 26.3 | 26.9 | 27.3 | 24.9 | 27.0 | 25.3 | 23.5 | unvalued: set not in the sim |  |
| 138 | Wildheart Kilt (16719) | 20.2 |  |  | 3.7 | 23.8 | 23.9 | 24.0 | 22.6 | 23.3 | 21.8 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Kilt of Elements (16668) | 10.9 |  |  | 0.3 | 11.2 | 12.2 | 11.3 | 9.8 | 10.6 | 9.9 | 9.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Dreadmist Leggings (16699) | 8.9 |  |  | 0.3 | 9.2 | 8.5 | 9.3 | 8.0 | 8.3 | 7.6 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Devout Skirt (16694) | 7.5 |  |  | 0.3 | 7.8 | 7.3 | 7.9 | 6.7 | 7.0 | 6.5 | 6.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | The Postmaster's Trousers (13389) | 7.5 |  |  | 0.1 | 7.6 | 7.1 | 7.7 | 6.5 | 6.8 | 6.3 | 5.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (46 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 38.5 |  |  | 4.1 | 42.6 | 68.6 | 43.2 | 39.1 | 41.7 | 39.8 | 38.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Earthshaker Sabatons (278961) | 60.8 |  |  |  | 60.8 | 68.0 | 61.4 | 59.8 | 63.9 | 56.2 | 55.5 | top |  |
| 3 | Monolith Sabatons (278439) | 36.7 |  |  |  | 36.7 | 63.5 | 38.3 | 35.9 | 39.2 | 36.3 | 33.8 | top |  |
| 4 | Sabatons of Glory (280906) | 52.3 |  |  | 6.4 | 58.8 | 63.5 | 60.2 | 58.6 | 62.5 | 56.7 | 54.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 5 | Summitrider Footpads (278274) | 14.3 |  |  |  | 14.3 | 61.3 | 15.1 | 11.9 | 13.5 | 13.6 | 11.2 | top |  |
| 6 | Ashleaf Treads (278409) | 31.2 |  |  |  | 31.2 | 60.8 | 32.6 | 30.9 | 32.5 | 30.8 | 27.9 | top |  |
| 7 | Boots of Emerald Lightning (278444) | 27.2 |  |  |  | 27.2 | 60.6 | 31.4 | 28.0 | 27.5 | 28.9 | 25.7 | top |  |
| 8 | Greaves of Glory (280900) | 51.2 |  |  | 7.0 | 58.2 | 59.0 | 59.3 | 55.3 | 58.2 | 55.7 | 54.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 9 | Sabatons of Heroism (226871) | 34.5 |  |  | 4.1 | 38.6 | 56.4 | 39.4 | 35.3 | 37.8 | 35.9 | 34.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Sabatons of Glory (273951) | 45.4 |  |  | 6.4 | 51.9 | 56.0 | 53.1 | 51.6 | 54.9 | 49.9 | 48.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 11 | Bloodmail Boots (14616) | 24.1 |  |  | 4.0 | 28.1 | 54.8 | 29.9 | 27.4 | 28.2 | 28.0 | 26.2 | top |  |
| 12 | Grovewalker Treads (278211) | 24.7 |  |  |  | 24.7 | 53.4 | 28.5 | 27.2 | 26.2 | 27.3 | 24.9 | top |  |
| 13 | Greaves of Glory (273947) | 45.0 |  |  | 7.0 | 52.0 | 52.7 | 53.1 | 49.7 | 52.3 | 50.1 | 49.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 14 | Furbolg Berserker's Boots (287033) | 43.5 |  |  |  | 43.5 | 50.3 | 44.0 | 43.7 | 46.8 | 41.1 | 41.3 | top |  |
| 15 | Windreaver Greaves (13967) | 18.9 |  |  |  | 18.9 | 47.6 | 22.7 | 20.5 | 19.8 | 21.5 | 19.0 | top |  |
| 16 | Direclaw Greaves (278459) | 43.6 |  |  |  | 43.6 | 45.6 | 44.6 | 41.8 | 44.6 | 42.6 | 42.2 | top |  |
| 17 | Rootbreaker Boots (278214) | 42.4 |  |  |  | 42.4 | 45.6 | 45.0 | 41.3 | 42.2 | 41.2 | 39.5 | top |  |
| 18 | Stillwater Striders (278930) | 36.3 |  |  |  | 36.3 | 38.8 | 41.5 | 39.6 | 37.5 | 38.6 | 35.5 | top |  |
| 19 | Pulsewalker Boots (278919) | 36.6 |  |  |  | 36.6 | 39.5 | 41.5 | 38.9 | 37.7 | 38.7 | 35.8 | top |  |
| 20 | Defiler's Plate Greaves (20208) | 35.1 |  |  | 3.2 | 38.3 | 41.1 | 40.5 | 37.4 | 38.1 | 37.2 | 35.9 | top |  |
| 21 | Foreststalker Treads (278480) | 34.7 |  |  |  | 34.7 | 36.4 | 39.1 | 37.0 | 35.5 | 36.1 | 33.4 | top |  |
| 22 | Drudge Boots (21532) | 35.2 |  |  |  | 35.2 | 37.0 | 38.2 | 35.8 | 35.2 | 34.8 | 32.5 | top |  |
| 23 | Defiler's Lamellar Greaves (20181) | 33.2 |  |  |  | 33.2 | 36.3 | 35.4 | 32.5 | 33.2 | 32.5 | 31.3 | top |  |
| 26 | Savage Gladiator Greaves (11731) | 28.0 |  |  | 5.3 | 33.4 | 35.7 | 36.0 | 34.1 | 33.4 | 33.2 | 31.7 | top |  |
| 27 | Boots of Valor (16734) | 30.0 |  |  | 4.4 | 34.4 | 35.6 | 35.7 | 32.5 | 33.8 | 32.4 | 31.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Sapphiron's Scale Boots (13070) | 33.4 |  |  |  | 33.4 | 35.6 | 35.2 | 32.2 | 33.0 | 31.9 | 30.7 | top |  |
| 29 | Battlechaser's Greaves (12555) | 32.5 |  |  |  | 32.5 | 35.6 | 34.9 | 32.3 | 32.7 | 32.0 | 30.8 | top |  |
| 30 | Ribsteel Footguards (13259) | 33.5 |  |  |  | 33.5 | 35.5 | 35.5 | 31.9 | 32.7 | 31.7 | 30.2 | top |  |
| 31 | Grimy Metal Boots (18521) | 31.2 |  |  |  | 31.2 | 34.5 | 31.6 | 30.7 | 33.2 | 30.7 | 29.6 | top |  |
| 32 | Depleted Thorium Sabatons (279263) | 33.5 |  |  |  | 33.5 | 34.3 | 33.8 | 29.9 | 32.1 | 29.9 | 29.2 | top |  |
| 33 | Shadowcraft Boots (16711) | 19.8 |  |  | 3.7 | 23.5 | 33.7 | 27.1 | 25.7 | 24.0 | 25.1 | 23.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Imperial Plate Boots (12426) | 25.6 |  |  | 4.6 | 30.1 | 31.1 | 30.3 | 27.6 | 29.4 | 27.7 | 27.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Defiler's Leather Boots (20186) | 24.5 |  |  | 3.2 | 27.7 | 29.2 | 29.9 | 28.0 | 27.5 | 27.1 | 25.6 | set partner |  |
| 50 | Beaststalker's Boots (16675) | 22.3 |  |  | 3.7 | 26.0 | 29.2 | 29.6 | 27.6 | 26.2 | 27.2 | 25.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Blessed Plate Boots (250587) | 22.2 |  |  | 5.7 | 27.8 | 28.9 | 28.0 | 25.9 | 27.4 | 26.0 | 25.8 | set partner |  |
| 59 | Lightforge Boots (16725) | 27.6 |  |  | 0.3 | 28.0 | 28.6 | 28.2 | 24.9 | 26.7 | 25.0 | 24.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Defiler's Chain Greaves (20154) | 22.5 |  |  | 3.2 | 25.7 | 27.6 | 28.3 | 25.8 | 25.2 | 25.4 | 23.6 | set partner |  |
| 100 | Cadaverous Walkers (14641) | 21.5 |  |  | 1.2 | 22.7 | 22.4 | 22.9 | 21.1 | 21.8 | 20.2 | 19.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Defias Enforcer's Prowlers (287021) | 19.8 |  |  |  | 19.8 | 19.6 | 20.0 | 18.8 | 19.2 | 17.8 | 17.2 | unvalued: set not in the sim |  |
| 168 | Boots of Elements (16670) | 11.0 |  |  | 0.3 | 11.3 | 13.3 | 12.9 | 11.4 | 11.4 | 11.8 | 11.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Wildheart Boots (16715) | 7.4 |  |  | 3.7 | 11.1 | 10.8 | 11.2 | 9.9 | 10.3 | 9.9 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Sandals (16704) | 9.4 |  |  | 0.3 | 9.8 | 8.9 | 9.8 | 8.5 | 8.7 | 8.0 | 7.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | The Postmaster's Treads (13391) | 8.0 |  |  | 0.1 | 8.2 | 7.5 | 8.2 | 7.1 | 7.3 | 6.7 | 6.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 227 | Devout Sandals (16691) | 5.6 |  |  | 0.3 | 6.0 | 5.6 | 6.0 | 5.1 | 5.4 | 5.0 | 4.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Stormcloth Boots (10039) | 5.8 |  |  |  | 5.8 | 5.3 | 5.8 | 5.0 | 5.2 | 4.7 | 4.4 | unvalued: set not in the sim |  |
| 234 | Magister's Boots (16682) | 4.7 |  |  | 0.3 | 5.0 | 4.8 | 5.1 | 4.3 | 4.5 | 4.2 | 4.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (36 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 23.7 |  |  |  | 23.7 | 66.4 | 26.7 | 26.0 | 25.5 | 26.2 | 23.9 | top |  |
| 2 | Gloomrunner's Ring (278426) | 15.8 |  |  |  | 15.8 | 54.4 | 18.5 | 16.8 | 16.1 | 17.2 | 14.4 | top |  |
| 3 | Band of the Better Half (284716) | 42.2 |  |  |  | 42.2 | 48.1 | 42.7 | 44.7 | 46.3 | 39.7 | 39.8 | top, current | yes |
| 4 | Warden's Signet of Ferocity (275981) | 20.6 |  |  |  | 20.6 | 45.3 | 21.1 | 20.0 | 20.6 | 19.5 | 18.1 | top |  |
| 5 | Ring of Last Light (278311) | 25.8 |  |  |  | 25.8 | 45.0 | 26.9 | 25.9 | 26.8 | 26.0 | 24.6 | top |  |
| 6 | Don Julio's Band (19325) | 20.9 |  |  |  | 20.9 | 44.9 | 22.1 | 20.9 | 21.7 | 21.4 | 19.6 | top |  |
| 7 | Watcher's Signet of Ferocity (275976) | 17.9 |  |  |  | 17.9 | 42.6 | 18.4 | 17.3 | 17.9 | 17.1 | 15.7 | top |  |
| 8 | The Uncertain Circle (278945) | 34.4 |  |  |  | 34.4 | 40.9 | 38.0 | 38.9 | 37.8 | 34.9 | 33.1 | top |  |
| 9 | Cutthroat's Signet (272408) | 13.4 |  |  |  | 13.4 | 39.9 | 16.1 | 14.9 | 13.9 | 15.0 | 12.8 | top |  |
| 10 | Tracker's Signet of Ferocity (275972) | 14.8 |  |  |  | 14.8 | 39.6 | 15.3 | 14.3 | 14.9 | 14.3 | 13.0 | top |  |
| 11 | Ring of Root and Star (278506) | 33.9 |  |  |  | 33.9 | 38.6 | 34.6 | 36.5 | 38.0 | 32.2 | 31.4 | top |  |
| 12 | Basaltus' Seal (278269) | 37.5 |  |  |  | 37.5 | 37.6 | 38.3 | 37.5 | 38.4 | 38.1 | 36.6 | top, current | yes |
| 13 | Initiate's Signet of Ferocity (275968) | 13.0 |  |  |  | 13.0 | 37.7 | 13.4 | 12.4 | 13.0 | 12.5 | 11.3 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 5.5 |  |  |  | 5.5 | 37.5 | 5.9 | 4.6 | 5.3 | 5.6 | 4.1 | top |  |
| 15 | Signet of Darkhallow (278981) | 6.1 |  |  |  | 6.1 | 36.3 | 6.5 | 6.3 | 6.3 | 6.3 | 5.2 | top |  |
| 16 | Blackstone Ring (17713) | 11.1 |  |  |  | 11.1 | 36.1 | 11.5 | 10.7 | 11.3 | 11.0 | 9.9 | top |  |
| 17 | Tarnished Elven Ring (18500) | 7.5 |  |  |  | 7.5 | 33.8 | 9.5 | 8.6 | 8.2 | 9.0 | 7.5 | top |  |
| 18 | Venomvessel Ring (280015) | 6.6 |  |  |  | 6.6 | 33.5 | 7.0 | 5.7 | 6.2 | 6.3 | 5.0 | top |  |
| 19 | Ring of Violet Diamonds (278921) | 27.9 |  |  |  | 27.9 | 33.2 | 28.2 | 30.3 | 31.6 | 26.7 | 27.0 | top |  |
| 20 | Warden's Signet of Vigilance (275984) | 28.3 |  |  |  | 28.3 | 32.1 | 29.4 | 31.3 | 32.7 | 27.6 | 26.0 | top |  |
| 21 | Watcher's Signet of Vigilance (275980) | 26.9 |  |  |  | 26.9 | 30.9 | 28.0 | 30.0 | 31.4 | 26.4 | 25.0 | top |  |
| 22 | Tracker's Signet of Vigilance (275975) | 25.9 |  |  |  | 25.9 | 30.0 | 26.9 | 28.8 | 30.2 | 25.4 | 24.1 | top |  |
| 24 | Initiate's Signet of Vigilance (275971) | 23.9 |  |  |  | 23.9 | 28.2 | 24.8 | 26.8 | 28.2 | 23.5 | 22.5 | top |  |
| 25 | Signet of the Soulless Rider (284102) | 12.3 |  |  | 0.9 | 13.3 | 26.3 | 13.5 | 13.5 | 13.9 | 13.3 | 13.0 | set partner |  |
| 28 | Loop of Lingering Echoes (278433) | 23.2 |  |  |  | 23.2 | 23.2 | 24.1 | 24.4 | 24.8 | 23.8 | 23.3 | top |  |
| 29 | Myrmidon's Signet (2246) | 21.4 |  |  |  | 21.4 | 21.8 | 22.7 | 22.0 | 21.3 | 20.4 | 19.5 | top |  |
| 30 | Legionnaire's Band (19510) | 20.3 |  |  |  | 20.3 | 21.9 | 22.3 | 22.1 | 21.0 | 20.6 | 19.7 | top |  |
| 31 | Painweaver Band (13098) | 18.4 |  |  |  | 18.4 | 17.5 | 19.3 | 18.8 | 19.0 | 18.4 | 17.6 | top |  |
| 32 | Nighthunt Signet (278547) | 17.6 |  |  |  | 17.6 | 18.6 | 19.2 | 18.8 | 17.9 | 17.5 | 16.7 | top |  |
| 33 | Nordrassil's Ward (279518) | 17.7 |  |  |  | 17.7 | 17.2 | 18.6 | 18.4 | 19.0 | 17.6 | 16.0 | top |  |
| 35 | Queen Guard's Royal Seal (284282) | 16.8 |  |  |  | 16.8 | 18.0 | 18.2 | 18.1 | 17.3 | 16.9 | 16.3 | top |  |
| 37 | Sawyer Family Seal (276333) | 17.9 |  |  |  | 17.9 | 17.7 | 18.1 | 16.9 | 17.3 | 17.5 | 17.0 | top |  |
| 38 | Band of the Ogre King (18522) | 17.8 |  |  |  | 17.8 | 17.6 | 18.0 | 17.6 | 17.7 | 16.3 | 16.0 | top |  |
| 40 | Engraved Band (260219) | 16.7 |  |  |  | 16.7 | 16.9 | 17.1 | 17.4 | 17.7 | 16.8 | 16.7 | top |  |
| 138 | The Postmaster's Seal (13392) | 2.8 |  |  | 0.1 | 3.0 | 2.6 | 3.0 | 2.6 | 2.6 | 2.4 | 2.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (50 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 1.5 | 1.0 |  |  | 2.5 | 32.6 | 2.9 | 2.1 | 2.8 | 3.3 | 2.2 | top |  |
| 2 | Cannonball Runner (13382) | 0.6 | 18.4 |  |  | 19.0 | 31.6 | 19.2 | 18.9 | 19.2 | 19.4 | 18.9 | top |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 30.1 |  |  |  | 30.1 | 30.6 | 30.3 | 28.5 | 29.7 | 31.2 | 30.3 | top, current | yes |
| 4 | Left Tusk of Umbrinoth (278990) | 1.4 |  |  |  | 1.4 | 29.0 | 1.8 | 1.0 | 1.6 | 2.2 | 1.2 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 20.6 | 1.8 |  |  | 22.4 | 27.7 | 22.6 | 24.6 | 25.9 | 21.3 | 21.4 | top | yes |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 27.0 |  |  | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | top |  |
| 7 | Smolderweb's Eye (13213) | 1.6 |  |  |  | 1.6 | 26.5 | 1.9 | 1.1 | 1.7 | 2.3 | 1.2 | top |  |
| 8 | Blackhand's Breadth (13965) | 10.0 | 15.1 |  |  | 25.1 | 24.5 | 25.8 | 25.7 | 26.0 | 26.0 | 25.5 | top, current |  |
| 9 | Right Tusk of Umbrinoth (280573) | 20.6 |  |  |  | 20.6 | 25.9 | 20.9 | 22.9 | 24.2 | 19.6 | 19.7 | top |  |
| 10 | Rune of the Guard Captain (19120) | 5.8 |  |  |  | 5.8 | 23.5 | 6.0 | 5.8 | 6.2 | 6.1 | 5.5 | top |  |
| 11 | Darkmoon Card: Maelstrom (19289) | 0.0 | 20.5 |  |  | 20.5 | 20.5 | 20.5 | 20.5 | 20.5 | 20.5 | 20.5 | top |  |
| 12 | The Hanging Thread (278939) | 16.6 |  |  |  | 16.6 | 16.9 | 16.7 | 17.4 | 17.5 | 14.6 | 14.7 | top |  |
| 13 | Heart of Wyrmthalak (22321) | -0.9 | 17.1 |  |  | 16.1 | 15.7 | 16.3 | 17.1 | 16.7 | 16.3 | 16.7 | top |  |
| 14 | Hand of Justice (11815) | 4.2 | 11.3 |  |  | 15.5 | 15.7 | 15.5 | 15.7 | 15.7 | 15.4 | 15.4 | top |  |
| 15 | Inverted Stopwatch (278975) | 7.7 |  |  |  | 7.7 | 10.5 | 8.8 | 15.3 | 12.6 | 7.5 | 8.3 | top |  |
| 16 | Behemoth Bones (280065) | 11.8 | 2.7 |  |  | 14.5 | 15.1 | 14.6 | 15.1 | 15.2 | 14.3 | 14.3 | top |  |
| 17 | Vigilance Charm (18370) | 8.3 | 4.2 |  |  | 12.6 | 13.0 | 12.6 | 12.9 | 13.0 | 12.3 | 12.5 | top |  |
| 18 | Counterattack Lodestone (18537) | 10.4 |  |  |  | 10.4 | 10.9 | 10.5 | 10.9 | 11.0 | 10.2 | 10.2 | top |  |
| 19 | Defiler's Talisman (20072) | 5.7 | 4.3 |  |  | 10.0 | 9.2 | 10.0 | 9.3 | 9.3 | 8.8 | 8.4 | top |  |
| 20 | Darkmoon Card: Heroism (19287) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | top |  |
| 21 | Lucky Shovelnose Tuft (280060) | 9.2 | -0.5 |  |  | 8.7 | 9.1 | 8.8 | 9.0 | 9.1 | 8.4 | 8.6 | top |  |
| 22 | Infernal Lasso (219345) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | top |  |
| 23 | Scalding Flamehoof (280074) | 7.6 |  |  |  | 7.6 | 8.1 | 8.3 | 8.2 | 7.8 | 7.6 | 7.3 | top |  |
| 24 | Defiler's Talisman (21115) | 4.7 | 3.3 |  |  | 8.0 | 7.4 | 8.1 | 7.5 | 7.5 | 7.1 | 6.8 | top |  |
| 25 | Arena Grand Master (19024) | 0.8 | 4.5 |  |  | 5.2 | 6.6 | 5.4 | 7.9 | 7.8 | 7.2 | 6.3 | top |  |
| 26 | Everlook Delivery Bot (274760) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top |  |
| 31 | Frostwolf Insignia Rank 6 (17909) | 1.5 |  |  |  | 1.5 | 4.4 | 1.8 | 6.8 | 6.8 | 5.4 | 3.7 | unvalued: unmodelled use |  |
| 53 | Frostwolf Insignia Rank 3 (17906) | 0.8 |  |  |  | 0.8 | 2.2 | 0.9 | 3.4 | 3.4 | 2.7 | 1.9 | unvalued: unmodelled use |  |
| 54 | Frostwolf Insignia Rank 4 (17907) | 0.8 |  |  |  | 0.8 | 2.2 | 0.9 | 3.4 | 3.4 | 2.7 | 1.9 | unvalued: unmodelled use |  |
| 55 | Frostwolf Insignia Rank 5 (17908) | 0.8 |  |  |  | 0.8 | 2.2 | 0.9 | 3.4 | 3.4 | 2.7 | 1.9 | unvalued: unmodelled use |  |
| 56 | Ultra-Flash Shadow Reflector (18639) | 1.9 |  |  |  | 1.9 | 2.5 | 1.9 | 3.1 | 3.1 | 0.9 | 1.4 | unvalued: unmodelled use |  |
| 74 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.5 | 0.7 | 0.3 | 0.6 | 0.7 | 0.5 | unvalued: unmodelled use |  |
| 77 | Hyper-Radiant Flame Reflector (18638) | -1.3 |  |  |  | -1.3 | -1.9 | -1.1 | 0.1 | -0.5 | -1.1 | -0.5 | unvalued: unmodelled use |  |
| 80 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Yjn'raathma, Sword of the Still Wind (278224) | 8.4 | 15.4 | 40.5 |  | 64.4 | 92.6 | 65.9 | 64.8 | 64.7 | 65.4 | 63.7 | top |  |
| 2 | Ironfoe (11684) | 0.0 | 90.7 |  |  | 90.7 | 90.7 | 90.7 | 90.7 | 90.7 | 90.7 | 90.7 | top, current | yes |
| 3 | Deathbringer (17068) | 0.0 | 26.2 | 45.9 |  | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | top |  |
| 4 | Secare'alas, Edge of Shattering Skies (278461) | 5.5 | 13.9 | 17.7 |  | 37.1 | 69.1 | 37.5 | 36.2 | 36.9 | 37.2 | 35.7 | top |  |
| 5 | Amalgamation Splitter (280207) | 12.6 | 26.5 | 27.4 |  | 66.5 | 67.9 | 68.9 | 68.3 | 66.7 | 67.4 | 66.0 | top |  |
| 6 | Stormwraith's Talon (278220) | 34.4 |  | 26.7 |  | 61.1 | 66.3 | 62.8 | 64.1 | 64.8 | 60.2 | 59.3 | top |  |
| 7 | Dreadmire Hatchet (278227) | 13.3 |  | 46.1 |  | 59.5 | 59.5 | 59.6 | 59.5 | 59.6 | 58.5 | 58.5 | top |  |
| 8 | Deepscar Knucklebreaker (278555) | 13.6 |  | 45.2 |  | 58.8 | 58.5 | 59.3 | 59.1 | 59.3 | 58.6 | 58.2 | top |  |
| 9 | Greenhammer (279261) | 11.7 |  | 22.1 |  | 33.8 | 59.3 | 35.5 | 34.2 | 33.8 | 34.4 | 32.4 | top |  |
| 10 | Thrash Blade (17705) | 0.0 | 64.9 | -8.1 |  | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | top |  |
| 11 | Teebu's Blazing Longsword (1728) | 0.0 | 25.3 | 31.5 |  | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | top |  |
| 12 | Vis'kag the Bloodletter (17075) | 0.0 | 20.3 | 35.2 |  | 55.4 | 55.4 | 55.4 | 55.4 | 55.4 | 55.4 | 55.4 | top |  |
| 13 | Ironwood Blade (279259) | 13.6 |  | 14.2 |  | 27.9 | 52.5 | 28.3 | 27.1 | 27.7 | 27.2 | 26.0 | top |  |
| 14 | Quel'Shalla, the Perfect Darkness (276786) | 11.7 |  | 34.9 |  | 46.6 | 47.0 | 47.3 | 48.1 | 48.5 | 48.4 | 48.2 | top |  |
| 15 | Iceblade Hacker (13952) | 0.0 | 124.9 | -77.7 |  | 47.2 | 47.2 | 47.2 | 47.2 | 47.2 | 47.2 | 47.2 | top |  |
| 16 | Sacred Glade Talwar (278447) | 16.1 |  | 24.8 |  | 40.9 | 42.2 | 42.5 | 42.4 | 41.5 | 41.3 | 40.6 | top |  |
| 17 | Rumination (278218) | 8.3 |  | 32.9 |  | 41.2 | 41.6 | 41.3 | 41.6 | 41.7 | 41.0 | 41.0 | top |  |
| 18 | Edge of Obsession (278670) | 11.2 |  | 24.0 |  | 35.2 | 36.8 | 37.6 | 37.2 | 35.6 | 36.3 | 35.1 | top |  |
| 19 | Quel'Serrar (18348) | 6.2 | 5.6 | 25.7 |  | 37.5 | 36.7 | 37.5 | 36.8 | 36.7 | 36.2 | 35.8 | top |  |
| 20 | Eskhandar's Right Claw (18203) | 0.0 | 18.2 | 13.6 | 2.7 | 34.6 | 34.6 | 34.6 | 34.6 | 34.6 | 34.6 | 34.6 | top |  |
| 21 | Axe of the Deep Woods (811) | 0.0 | 21.7 | 12.8 |  | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | top |  |
| 27 | Blade of Senseless Slaughter (284101) | 13.9 |  | 11.5 | 0.9 | 26.4 | 27.1 | 27.2 | 27.1 | 26.8 | 26.2 | 25.9 | set partner |  |
| 79 | Demonfork (12621) | 0.0 |  | 0.8 |  | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | unvalued: unmodelled chance on hit |  |
| 132 | Serenity (12781) | 0.0 |  | -13.4 |  | -13.4 | -13.4 | -13.4 | -13.4 | -13.4 | -13.4 | -13.4 | unvalued: unmodelled chance on hit |  |
| 140 | Silent Fang (13953) | 0.0 |  | -15.5 |  | -15.5 | -15.5 | -15.5 | -15.5 | -15.5 | -15.5 | -15.5 | unvalued: unmodelled chance on hit |  |
| 162 | Hurd Smasher (13198) | 0.0 |  | -20.5 |  | -20.5 | -20.5 | -20.5 | -20.5 | -20.5 | -20.5 | -20.5 | unvalued: unmodelled chance on hit |  |
| 175 | Fist of the Damned (10804) | 0.1 |  | -23.8 |  | -23.6 | -23.6 | -23.4 | -23.2 | -23.1 | -23.1 | -23.4 | unvalued: unmodelled chance on hit |  |
| 185 | Julie's Dagger (6660) | 0.0 |  | -27.1 |  | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | unvalued: unmodelled chance on hit |  |
| 187 | Fist of Stone (17733) | 5.2 |  | -32.6 |  | -27.3 | -28.0 | -27.3 | -27.9 | -28.0 | -28.4 | -28.8 | unvalued: unmodelled chance on hit |  |
| 197 | Enchanted Azsharite Felbane Dagger (10697) | 6.3 |  | -36.9 |  | -30.6 | -30.3 | -30.6 | -30.3 | -30.3 | -30.8 | -30.8 | unvalued: unmodelled use |  |
| 202 | Fist of Stone (17943) | 0.9 |  | -34.4 |  | -33.4 | -33.3 | -33.4 | -33.7 | -33.5 | -33.5 | -33.6 | unvalued: unmodelled chance on hit |  |
| 207 | Jang'thraze the Protector (9380) | 0.0 |  | -35.1 |  | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | unvalued: unmodelled use, chance on hit |  |
| 208 | Jang'thraze the Protector (11086) | 0.0 |  | -35.1 |  | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | -35.1 | unvalued: unmodelled use, chance on hit |  |

## offhand (23 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 115.3 |  |  |  | 115.3 | 148.8 | 116.6 | 97.0 | 110.0 | 110.1 | 106.7 | top | yes |
| 2 | The Immovable Object (19321) | 124.8 |  |  |  | 124.8 | 132.3 | 125.7 | 108.0 | 119.4 | 120.0 | 117.3 | top, current |  |
| 3 | Evergreen Shield (279262) | 118.3 |  |  |  | 118.3 | 125.2 | 120.0 | 101.9 | 113.8 | 113.2 | 110.2 | top |  |
| 4 | Bulwark of Lost Seasons (278216) | 115.6 |  |  |  | 115.6 | 124.0 | 117.2 | 99.4 | 112.1 | 111.4 | 107.9 | top |  |
| 5 | Observer's Shield (18485) | 90.6 |  |  |  | 90.6 | 122.4 | 91.7 | 76.2 | 86.6 | 86.8 | 84.0 | top |  |
| 6 | Intricately Runed Shield (18696) | 114.0 |  |  |  | 114.0 | 121.4 | 114.9 | 98.7 | 109.4 | 110.1 | 107.8 | top |  |
| 7 | Barrow Bastion (278992) | 109.6 |  |  |  | 109.6 | 118.5 | 111.2 | 96.4 | 108.4 | 107.1 | 102.9 | top |  |
| 8 | Petrified Bark Shield (18352) | 110.0 |  |  |  | 110.0 | 117.6 | 110.8 | 95.0 | 105.8 | 107.0 | 104.8 | top |  |
| 9 | Barrier Shield (18499) | 109.4 |  |  |  | 109.4 | 114.1 | 110.7 | 97.9 | 107.3 | 110.2 | 106.1 | top |  |
| 10 | Dreadguard's Protector (18756) | 105.1 |  |  |  | 105.1 | 112.8 | 106.0 | 91.5 | 101.7 | 100.4 | 98.8 | top |  |
| 11 | Avalanchion's Stony Hide (18673) | 104.6 |  |  |  | 104.6 | 111.0 | 105.4 | 89.7 | 99.7 | 99.7 | 97.4 | top |  |
| 12 | Fatebound Buckler (279831) | 103.3 |  |  |  | 103.3 | 110.5 | 104.9 | 90.9 | 99.7 | 99.7 | 97.5 | top |  |
| 13 | Raptorscale Bulwark (280014) | 101.8 |  |  |  | 101.8 | 109.1 | 103.0 | 88.4 | 98.7 | 97.9 | 96.0 | top |  |
| 14 | Triumphant Shield of the Tiger (15687, suffix 699) | 99.1 |  |  |  | 99.1 | 107.9 | 101.6 | 88.2 | 96.5 | 96.6 | 94.4 | top |  |
| 15 | Bloodfur Bulwark (280063) | 103.8 |  |  |  | 103.8 | 107.5 | 105.1 | 92.5 | 101.4 | 103.6 | 99.3 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 698) | 98.5 |  |  |  | 98.5 | 107.2 | 100.9 | 87.4 | 95.8 | 95.9 | 93.7 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 698) | 98.5 |  |  |  | 98.5 | 107.2 | 100.9 | 87.4 | 95.8 | 95.9 | 93.7 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 698) | 98.5 |  |  |  | 98.5 | 107.2 | 100.9 | 87.4 | 95.8 | 95.9 | 93.7 | top |  |
| 19 | Blackskull Shield (1169) | 94.8 |  |  |  | 94.8 | 105.7 | 95.6 | 84.3 | 94.3 | 89.7 | 88.3 | top |  |
| 20 | Mercurial Guard of the Tiger (10158, suffix 698) | 96.8 |  |  |  | 96.8 | 105.4 | 99.2 | 86.0 | 94.2 | 94.3 | 92.1 | top |  |
| 21 | Demon Guard of the Tiger (10366, suffix 696) | 94.3 |  |  |  | 94.3 | 102.8 | 96.7 | 83.7 | 91.8 | 91.9 | 89.7 | top |  |
| 22 | Crest of Retribution (13375) | 96.5 |  |  |  | 96.5 | 102.2 | 97.5 | 85.4 | 94.5 | 94.8 | 92.1 | top |  |
| 25 | Sacred Protector (16998) | 94.9 |  |  |  | 94.9 | 101.2 | 95.6 | 80.1 | 90.1 | 89.5 | 87.4 | top |  |

## ranged (32 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 9.1 |  |  |  | 9.1 | 36.5 | 9.6 | 8.6 | 9.3 | 9.2 | 8.0 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 8.2 |  |  |  | 8.2 | 35.5 | 8.6 | 7.6 | 8.2 | 8.2 | 7.0 | top |  |
| 3 | Satyr's Bow (18323) | 2.7 |  |  |  | 2.7 | 27.8 | 3.0 | 2.4 | 3.0 | 3.3 | 2.4 | top |  |
| 4 | Blackcrow (12651) | 2.9 |  |  |  | 2.9 | 25.9 | 3.7 | 3.1 | 3.3 | 3.9 | 2.9 | top |  |
| 5 | Deep Jungle Rifle (280020) | 7.9 |  |  |  | 7.9 | 20.3 | 8.1 | 7.7 | 8.0 | 7.6 | 7.0 | top |  |
| 6 | Bloodseeker (19107) | 10.8 |  |  |  | 10.8 | 12.1 | 12.0 | 12.2 | 11.5 | 11.5 | 11.1 | top |  |
| 7 | Dragonslayer's Javelin (228165) | 11.1 |  |  |  | 11.1 | 10.7 | 11.5 | 11.4 | 11.5 | 11.0 | 10.6 | top |  |
| 8 | Precisely Calibrated Boomstick (2100) | 9.1 |  |  |  | 9.1 | 9.8 | 10.7 | 10.6 | 10.0 | 10.5 | 9.7 | top |  |
| 9 | Starlight Throwing Knives (278540) | 8.6 |  |  |  | 8.6 | 9.1 | 9.1 | 9.9 | 10.1 | 9.4 | 9.0 | top |  |
| 10 | Truesight Rifle (280083) | 9.7 |  |  |  | 9.7 | 9.3 | 10.1 | 9.9 | 10.0 | 9.7 | 9.3 | top |  |
| 11 | Archstrike Bow of the Tiger (15289, suffix 684) | 8.6 |  |  |  | 8.6 | 9.7 | 9.6 | 9.7 | 9.1 | 9.2 | 8.8 | top |  |
| 12 | Eaglehorn Long Bow (13023) | 7.8 |  |  |  | 7.8 | 9.0 | 9.5 | 9.3 | 8.1 | 8.7 | 7.8 | top |  |
| 13 | Crystal Slugthrower (20722) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | 9.0 | 9.0 | 8.3 | 8.2 | top |  |
| 14 | Hawkeye Bow of the Beast (15296, suffix 990031) | 8.2 |  |  |  | 8.2 | 8.4 | 8.9 | 8.6 | 8.1 | 7.9 | 7.5 | top |  |
| 14 | Hawkeye Bow of the Tiger (15296, suffix 683) | 8.0 |  |  |  | 8.0 | 8.9 | 8.8 | 9.0 | 8.5 | 8.5 | 8.2 | top |  |
| 15 | Heartseeking Crossbow (13040) | 7.2 |  |  |  | 7.2 | 8.3 | 8.8 | 8.5 | 7.5 | 8.0 | 7.2 | top |  |
| 16 | Guttbuster (13139) | 7.2 |  |  |  | 7.2 | 8.5 | 8.6 | 8.7 | 7.8 | 8.2 | 7.6 | top |  |
| 17 | Ankle Slicers (284587) | 8.4 |  |  |  | 8.4 | 8.1 | 8.5 | 8.1 | 8.2 | 7.5 | 7.2 | top |  |
| 18 | Ancient Bone Bow (18680) | 6.5 |  |  |  | 6.5 | 8.1 | 8.4 | 8.4 | 7.1 | 7.9 | 7.1 | top |  |
| 19 | Assassin's Throwing Axe (21135) | 6.5 |  |  |  | 6.5 | 8.1 | 8.4 | 8.4 | 7.1 | 7.9 | 7.1 | top |  |
| 20 | Escape Plan (287026) | 6.5 |  |  |  | 6.5 | 8.1 | 8.4 | 8.4 | 7.1 | 7.9 | 7.1 | top |  |
| 21 | Gorewood Bow (16996) | 7.7 |  |  |  | 7.7 | 7.7 | 8.3 | 7.8 | 7.5 | 7.2 | 6.7 | top |  |
| 22 | Blasthorn Bow of the Tiger (15288, suffix 681) | 7.1 |  |  |  | 7.1 | 8.0 | 8.0 | 8.1 | 7.6 | 7.6 | 7.3 | top |  |
| 23 | Quillfire Bow of the Tiger (15295, suffix 681) | 7.1 |  |  |  | 7.1 | 8.0 | 8.0 | 8.1 | 7.6 | 7.6 | 7.3 | top |  |
| 24 | Burnside Rifle of the Tiger (15324, suffix 681) | 7.1 |  |  |  | 7.1 | 8.0 | 8.0 | 8.1 | 7.6 | 7.6 | 7.3 | top |  |
| 25 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 7.1 |  |  |  | 7.1 | 8.0 | 8.0 | 8.1 | 7.6 | 7.6 | 7.3 | top |  |
| 26 | Vicious Throwing Stars (270106) | 7.1 |  |  |  | 7.1 | 8.0 | 8.0 | 8.1 | 7.6 | 7.6 | 7.3 | top |  |
| 27 | Carapace Spine Crossbow (18738) | 7.2 |  |  |  | 7.2 | 7.4 | 8.1 | 7.6 | 7.0 | 7.0 | 6.3 | top |  |
| 28 | Riphook (12653) | 7.6 |  |  |  | 7.6 | 8.0 | 7.7 | 8.0 | 8.1 | 7.5 | 7.5 | top |  |
| 30 | Flightblade Throwing Axe (13173) | 7.5 |  |  |  | 7.5 | 7.9 | 7.6 | 7.8 | 7.9 | 7.3 | 7.4 | top |  |
| 32 | Willey's Portable Howitzer (13380) | 7.7 |  |  |  | 7.7 | 7.3 | 7.8 | 7.4 | 7.4 | 6.8 | 6.5 | top |  |
| 36 | Burstshot Harquebus (13248) | 7.3 |  |  |  | 7.3 | 6.9 | 7.3 | 7.0 | 7.0 | 6.4 | 6.2 | top |  |

