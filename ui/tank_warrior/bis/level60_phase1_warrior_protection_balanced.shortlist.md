# Shortlist: warrior_protection_balanced

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `77bab3564034db208832`, in 7m37s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 359.0 (below 440 Defense), miss+dodge+parry+block 59.0% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 350.0 (below 440 Defense), miss+dodge+parry+block 58.4% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 10.0087, Crit 4.9875, Parry 3.9543, Dodge 3.2905, MeleeHaste 3.2286, Hit 1.0236
- below 8% hit: Hit 13.1252, Expertise 7.1304, Crit 7.0029, MeleeHaste 4.1035, Dodge 3.7471, Parry 3.1125
- above 8% hit: Expertise 8.7117, Crit 5.7098, Parry 3.8402, Dodge 3.3007, MeleeHaste 3.1058, BlockValue 0.6039
- below 440 Defense: Expertise 8.5593, Crit 5.3030, Parry 2.8229, MeleeHaste 2.8102, Dodge 2.6845, Hit 0.9495
- above 440 Defense: Expertise 10.1448, Crit 6.4261, MeleeHaste 3.3857, Parry 2.6987, Dodge 2.4506, Hit 0.6586
- below uncrushable: Expertise 9.0811, Crit 4.7514, MeleeHaste 4.5656, Parry 4.1882, Dodge 3.4850, Hit 1.1007
- above uncrushable: Expertise 7.8958, Crit 4.1318, Parry 3.9857, Dodge 3.5701, MeleeHaste 3.1896, Hit 1.2791

## head (43 of 2023 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 31.7 |  |  |  | 31.7 | 62.5 | 31.6 | 32.4 | 33.9 | 33.1 | 30.5 | top, guide |  |
| 2 | Hood of Fractured Halls (278972) | 28.5 |  |  |  | 28.5 | 55.1 | 27.0 | 28.1 | 30.2 | 32.2 | 31.6 | top |  |
| 3 | Greathelm of Glory (280910) | 46.3 |  |  | 3.7 | 50.0 | 52.4 | 47.6 | 49.2 | 51.8 | 54.9 | 49.7 | top, current: Battleplate of Glory: 3 piece bonus not modelled | yes |
| 4 | Thaloruun, Crown of the Wild King (278488) | 46.7 |  |  |  | 46.7 | 52.9 | 46.1 | 45.1 | 50.9 | 48.7 | 45.7 | top |  |
| 5 | Helm of Glory (280904) | 39.8 |  |  | 4.6 | 44.3 | 52.8 | 44.5 | 46.0 | 48.4 | 50.0 | 45.8 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Crown of the Crescent Hunt (278302) | 28.2 |  |  |  | 28.2 | 51.8 | 26.6 | 27.7 | 30.9 | 33.1 | 31.8 | top |  |
| 7 | Greathelm of the Colossus (278258) | 33.1 |  |  |  | 33.1 | 51.1 | 32.0 | 35.0 | 35.5 | 38.3 | 36.3 | top |  |
| 8 | Helm of the Unbreakable (278315) | 45.7 |  |  |  | 45.7 | 47.4 | 43.2 | 45.0 | 48.0 | 50.3 | 45.2 | top |  |
| 9 | Mask of Festering Madness (278237) | 25.7 |  |  |  | 25.7 | 47.1 | 24.4 | 25.0 | 28.1 | 29.8 | 28.8 | top |  |
| 10 | Helm of the Executioner (22411) | 23.7 |  |  |  | 23.7 | 46.7 | 22.2 | 25.8 | 26.0 | 28.6 | 26.9 | top, guide |  |
| 11 | Stalwart Helm (250599) | 19.0 |  |  |  | 19.0 | 45.6 | 17.5 | 19.2 | 18.5 | 20.9 | 19.5 | top |  |
| 12 | Helm of Wrath (16963) | 35.9 |  |  |  | 35.9 | 44.1 | 35.2 | 38.0 | 39.2 | 44.3 | 39.8 | top, unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 13 | Mask of the Unforgiven (13404) | 15.4 |  |  |  | 15.4 | 43.5 | 14.5 | 15.8 | 16.5 | 17.5 | 16.0 | top, guide |  |
| 14 | Helm of the Empty Vessel (278432) | 38.1 |  |  |  | 38.1 | 39.9 | 36.1 | 38.4 | 41.0 | 41.9 | 38.3 | top |  |
| 15 | Crown of Heroism (226860) | 30.7 |  |  | 3.2 | 33.9 | 41.8 | 34.1 | 37.0 | 39.1 | 39.5 | 36.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Faceguard of Heroism (226869) | 30.6 |  |  | 3.2 | 33.8 | 39.9 | 33.1 | 35.3 | 36.0 | 40.0 | 36.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Roostkeeper's Visage (278273) | 34.8 |  |  |  | 34.8 | 36.9 | 33.1 | 34.0 | 36.3 | 38.7 | 35.4 | top |  |
| 18 | Crown of the Blackmaw (278960) | 31.1 |  |  |  | 31.1 | 38.5 | 31.4 | 33.6 | 35.5 | 35.9 | 33.2 | top |  |
| 19 | Outlaw's Collar (279253) | 27.3 |  |  |  | 27.3 | 37.2 | 27.7 | 29.0 | 33.7 | 32.3 | 30.4 | top, guide |  |
| 20 | Helm of Valor (16731) | 27.3 |  |  | 3.1 | 30.3 | 36.9 | 29.8 | 32.2 | 33.9 | 35.9 | 33.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mask of the Dreadmother (278936) | 29.6 |  |  |  | 29.6 | 35.9 | 29.1 | 29.1 | 31.1 | 34.5 | 32.3 | top |  |
| 24 | Exalted Helmet of the Tiger (14979, suffix 723) | 28.2 |  |  |  | 28.2 | 33.2 | 27.8 | 26.8 | 28.5 | 30.3 | 28.6 | top |  |
| 25 | Helm of Narv (2245) | 25.6 |  |  |  | 25.6 | 33.1 | 25.0 | 27.1 | 30.0 | 31.5 | 30.1 | top |  |
| 27 | Dinofrill Casque (280019) | 24.3 |  |  |  | 24.3 | 32.4 | 24.5 | 25.7 | 29.1 | 28.8 | 26.9 | top |  |
| 28 | Hyperion Helm of the Tiger (10388, suffix 720) | 27.1 |  |  |  | 27.1 | 31.9 | 26.7 | 25.8 | 27.4 | 29.1 | 27.4 | top |  |
| 29 | Commander's Helm of the Tiger (10379, suffix 720) | 26.8 |  |  |  | 26.8 | 31.5 | 26.4 | 25.5 | 27.1 | 28.8 | 27.2 | top |  |
| 30 | Warbear Helm (252485) | 24.6 |  |  |  | 24.6 | 31.4 | 24.1 | 26.2 | 28.7 | 30.1 | 29.1 | top |  |
| 33 | Lightforge Helm (16727) | 24.5 |  |  | 0.9 | 25.3 | 30.8 | 24.8 | 26.7 | 28.0 | 29.9 | 28.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Enchanted Thorium Helm (12620) | 25.7 |  |  |  | 25.7 | 30.7 | 25.2 | 26.6 | 27.1 | 30.8 | 27.8 | top, guide |  |
| 46 | Savage Gladiator Helm (11729) | 20.3 |  |  | 2.8 | 23.0 | 28.8 | 22.5 | 24.5 | 26.5 | 27.8 | 26.6 | set partner |  |
| 49 | Beaststalker's Cap (16677) | 20.0 |  |  | 2.5 | 22.5 | 28.5 | 21.9 | 23.0 | 25.4 | 26.7 | 25.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Helm (12427) | 20.7 |  |  | 3.0 | 23.8 | 27.9 | 23.4 | 25.3 | 25.9 | 27.5 | 25.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 55 | Shadowcraft Cap (16707) | 19.5 |  |  | 2.5 | 21.9 | 27.6 | 21.5 | 22.2 | 24.7 | 25.8 | 24.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Defias Enforcer's Mask (287019) | 22.0 |  |  |  | 22.0 | 22.2 | 20.5 | 22.1 | 24.6 | 24.2 | 22.4 | guide: set not in the sim |  |
| 92 | Blessed Plate Helm (250593) | 15.8 |  |  | 3.6 | 19.4 | 22.1 | 19.1 | 20.2 | 20.3 | 21.7 | 20.2 | set partner |  |
| 131 | Coif of Elements (16667) | 11.7 |  |  | 0.9 | 12.6 | 15.3 | 12.4 | 13.9 | 14.3 | 15.3 | 14.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Cowl (16720) | 7.5 |  |  | 2.5 | 10.0 | 11.8 | 9.8 | 10.9 | 11.2 | 11.8 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Dreadmist Mask (16698) | 4.3 |  |  | 0.9 | 5.2 | 7.1 | 5.0 | 6.6 | 7.1 | 7.5 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Devout Crown (16693) | 4.0 |  |  | 0.9 | 4.8 | 6.5 | 4.7 | 6.0 | 6.5 | 6.8 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Magister's Crown (16686) | 3.4 |  |  | 0.9 | 4.2 | 5.6 | 4.1 | 5.2 | 5.5 | 5.8 | 5.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | The Postmaster's Band (13390) | 3.4 |  |  | 0.3 | 3.7 | 5.1 | 3.6 | 4.6 | 5.0 | 5.3 | 5.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 223 | Twilight Cultist Cowl (20408) | 1.3 |  |  |  | 1.3 | 1.5 | 1.3 | 1.4 | 1.3 | 1.5 | 1.3 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (37 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 9.8 |  |  |  | 9.8 | 32.0 | 8.5 | 9.7 | 10.7 | 11.8 | 11.9 | top |  |
| 2 | Locket of Forbidden Love (279498) | 24.4 |  |  |  | 24.4 | 27.1 | 24.0 | 23.6 | 28.1 | 24.9 | 22.5 | top, current | yes |
| 3 | Onyxia Tooth Pendant (18404) | 11.0 |  |  |  | 11.0 | 27.2 | 10.9 | 11.5 | 13.4 | 12.3 | 11.5 | top |  |
| 4 | Gorget of Remorse (278475) | 21.8 |  |  |  | 21.8 | 26.9 | 20.0 | 21.1 | 23.3 | 22.8 | 21.4 | top |  |
| 5 | Skywarden Pendant (278298) | 11.2 |  |  |  | 11.2 | 26.8 | 10.7 | 10.8 | 12.5 | 12.4 | 12.1 | top |  |
| 6 | Horn of Ve'han (275736) | 5.9 |  |  |  | 5.9 | 22.7 | 4.9 | 5.8 | 5.6 | 7.4 | 6.9 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 21.1 |  |  |  | 21.1 | 20.4 | 19.6 | 20.0 | 22.0 | 22.4 | 20.4 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 16.0 |  |  |  | 16.0 | 20.1 | 15.7 | 15.2 | 17.4 | 18.0 | 17.7 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 6.8 |  |  |  | 6.8 | 20.0 | 6.1 | 7.1 | 7.3 | 7.9 | 7.9 | top, guide |  |
| 10 | Pendant of Celerity (22340) | 6.0 |  |  |  | 6.0 | 19.5 | 5.3 | 5.2 | 5.9 | 6.4 | 6.5 | top, guide |  |
| 11 | Star of Mystaria (12103) | 2.7 |  |  |  | 2.7 | 19.2 | 1.7 | 3.2 | 3.1 | 3.7 | 3.9 | top |  |
| 12 | Riptide Pendant (278933) | 14.5 |  |  |  | 14.5 | 18.3 | 15.2 | 15.4 | 17.0 | 15.7 | 15.0 | top |  |
| 13 | Sentimental Locket (276740) | 4.6 |  |  |  | 4.6 | 17.7 | 4.0 | 4.6 | 4.6 | 5.4 | 5.1 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 3.5 |  |  |  | 3.5 | 17.1 | 2.7 | 4.6 | 4.8 | 5.4 | 5.4 | top |  |
| 15 | Eskhandar's Collar (18205) | 11.4 |  |  | 1.4 | 12.8 | 16.5 | 13.5 | 14.0 | 15.7 | 14.2 | 13.5 | top |  |
| 16 | Oath of Elune (278538) | 13.0 |  |  |  | 13.0 | 15.7 | 12.8 | 12.9 | 13.2 | 15.7 | 14.9 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 2.4 |  |  |  | 2.4 | 15.3 | 1.6 | 2.9 | 2.9 | 3.4 | 3.5 | top |  |
| 18 | King's Covenant (278495) | 1.1 |  |  |  | 1.1 | 14.4 | 0.4 | 1.0 | 0.7 | 1.2 | 1.4 | top |  |
| 19 | Seed of Unreason (278271) | 11.7 |  |  |  | 11.7 | 14.2 | 12.4 | 11.6 | 13.1 | 11.4 | 10.8 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 10.8 |  |  |  | 10.8 | 13.7 | 10.5 | 11.2 | 12.5 | 13.0 | 12.7 | top |  |
| 21 | Evil Eye Pendant (18381) | 11.2 |  |  |  | 11.2 | 13.3 | 11.0 | 8.9 | 10.0 | 11.7 | 10.7 | top |  |
| 22 | Scout's Medallion (19534) | 9.5 |  |  |  | 9.5 | 12.7 | 9.2 | 9.2 | 10.9 | 11.3 | 11.1 | top |  |
| 23 | Whisperchain Amulet (278453) | 8.0 |  |  |  | 8.0 | 12.2 | 8.6 | 9.6 | 11.5 | 10.3 | 9.0 | top |  |
| 24 | Mark of Fordring (15411) | 9.8 |  |  |  | 9.8 | 12.2 | 10.6 | 9.9 | 11.2 | 9.6 | 8.9 | top, guide |  |
| 25 | Talisman of Evasion (13177) | 10.5 |  |  |  | 10.5 | 12.0 | 10.3 | 8.2 | 8.5 | 10.9 | 10.2 | top |  |
| 26 | Shockseed Amulet (278546) | 8.1 |  |  |  | 8.1 | 11.9 | 8.7 | 9.4 | 10.8 | 9.4 | 8.6 | top |  |
| 27 | Prismatic Pendant of the Tiger (12048, suffix 698) | 10.0 |  |  |  | 10.0 | 11.7 | 9.9 | 9.0 | 10.0 | 10.3 | 10.2 | top |  |
| 27 | Prismatic Pendant of the Tiger (12048, suffix 697) | 10.0 |  |  |  | 10.0 | 11.9 | 9.9 | 9.0 | 10.1 | 10.4 | 10.3 | top |  |
| 28 | Woven Ivy Necklace (19159) | 9.1 |  |  |  | 9.1 | 11.7 | 9.0 | 9.2 | 10.4 | 10.8 | 10.6 | top |  |
| 29 | Conqueror's Medallion (12059) | 9.1 |  |  |  | 9.1 | 11.4 | 9.0 | 9.5 | 10.4 | 10.8 | 10.6 | top |  |
| 30 | Vermilion Necklace of the Tiger (12027, suffix 696) | 9.5 |  |  |  | 9.5 | 11.2 | 9.4 | 8.6 | 9.6 | 9.9 | 9.7 | top |  |
| 31 | Granite Necklace of the Tiger (12036, suffix 696) | 9.5 |  |  |  | 9.5 | 11.2 | 9.4 | 8.6 | 9.6 | 9.9 | 9.7 | top |  |
| 32 | Jungle Necklace of the Tiger (12046, suffix 694) | 9.1 |  |  |  | 9.1 | 10.8 | 9.0 | 8.1 | 9.1 | 9.4 | 9.3 | top |  |
| 33 | Verek's Collar (11755) | 8.9 |  |  |  | 8.9 | 10.3 | 8.8 | 8.3 | 8.2 | 10.1 | 9.7 | top |  |
| 44 | Will of the Martyr (17044) | 7.5 |  |  |  | 7.5 | 9.0 | 7.4 | 8.1 | 8.7 | 8.9 | 8.7 | guide |  |
| 51 | Medallion of Grand Marshal Morris (13091) | 6.6 |  |  |  | 6.6 | 7.3 | 6.4 | 5.5 | 5.4 | 7.6 | 6.3 | guide |  |
| 72 | Lei of Lilies (1315) | 1.9 |  |  |  | 1.9 | 3.0 | 1.8 | 2.8 | 3.1 | 3.3 | 3.2 | unvalued: unmodelled use |  |

## shoulder (43 of 1782 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 47.4 |  |  |  | 47.4 | 50.6 | 45.4 | 45.2 | 48.2 | 51.0 | 46.5 | top |  |
| 2 | Pauldrons of Shattered Summits (278915) | 31.5 |  |  |  | 31.5 | 50.7 | 31.6 | 32.0 | 33.3 | 33.1 | 30.4 | top |  |
| 3 | Shoulders of Glory (280903) | 41.3 |  |  | 4.6 | 45.9 | 49.5 | 44.0 | 45.2 | 48.5 | 49.6 | 46.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 4 | Pit Lord Pauldrons (278613) | 45.7 |  |  |  | 45.7 | 45.7 | 43.2 | 43.6 | 46.3 | 48.3 | 43.3 | top |  |
| 5 | Pauldrons of Glory (280909) | 40.1 |  |  | 3.7 | 43.9 | 45.5 | 41.7 | 43.0 | 45.3 | 47.7 | 43.2 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 6 | Shoulders of Glory (273946) | 36.3 |  |  | 4.6 | 40.9 | 43.9 | 39.2 | 40.3 | 43.2 | 44.1 | 41.2 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Defiler's Plate Spaulders (20212) | 31.8 |  |  | 2.0 | 33.8 | 41.0 | 33.2 | 34.4 | 36.6 | 38.8 | 36.7 | top |  |
| 8 | Pauldrons of Glory (273950) | 33.4 |  |  | 3.7 | 37.1 | 38.9 | 35.4 | 36.6 | 38.4 | 40.6 | 36.8 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 9 | Spaulders of the King's Hunt (278410) | 20.4 |  |  |  | 20.4 | 39.2 | 19.2 | 20.5 | 22.4 | 24.2 | 23.0 | top |  |
| 10 | Drake Root Pauldrons (278394) | 32.2 |  |  |  | 32.2 | 38.9 | 31.6 | 32.6 | 34.5 | 36.7 | 34.5 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 30.9 |  |  |  | 30.9 | 37.4 | 30.3 | 31.1 | 33.1 | 35.2 | 33.1 | top |  |
| 12 | Lightforge Spaulders (16729) | 20.0 |  |  | 0.9 | 20.9 | 36.1 | 19.9 | 22.0 | 22.6 | 24.6 | 23.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Pauldrons of Heroism (226867) | 26.9 |  |  | 3.2 | 30.1 | 35.6 | 29.5 | 30.3 | 31.6 | 34.5 | 31.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Darkspear Epaulets (272106) | 27.3 |  |  |  | 27.3 | 35.4 | 27.4 | 26.9 | 30.8 | 30.5 | 28.5 | top |  |
| 15 | Doomwarden Spaulders (278987) | 32.3 |  |  |  | 32.3 | 32.6 | 30.4 | 30.9 | 33.4 | 35.0 | 31.7 | top |  |
| 16 | Pauldrons of Zin-Azshari (278526) | 32.0 |  |  |  | 32.0 | 33.2 | 30.4 | 31.9 | 33.8 | 34.6 | 31.5 | top |  |
| 17 | Spaulders of Heroism (226858) | 25.5 |  |  | 3.2 | 28.7 | 34.6 | 28.1 | 29.7 | 31.3 | 33.2 | 31.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Darkspear Spaulders (272108) | 26.9 |  |  |  | 26.9 | 34.3 | 27.2 | 29.9 | 31.8 | 32.1 | 29.5 | top |  |
| 19 | Spaulders of Lost Paths (278421) | 16.6 |  |  |  | 16.6 | 33.3 | 15.4 | 16.6 | 18.4 | 19.6 | 19.1 | top |  |
| 20 | Twin Fang Mantle (278660) | 22.3 |  |  |  | 22.3 | 33.3 | 21.6 | 22.4 | 24.2 | 25.5 | 24.8 | top |  |
| 21 | Spaulders of Valor (16733) | 24.5 |  |  | 3.1 | 27.6 | 32.7 | 27.1 | 27.9 | 29.1 | 31.6 | 29.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Mantle of Desire (278968) | 28.5 |  |  |  | 28.5 | 32.4 | 28.1 | 28.0 | 28.6 | 31.6 | 28.4 | top |  |
| 23 | Savage Gladiator Shoulders (277117) | 14.3 |  |  | 2.8 | 17.0 | 32.2 | 16.1 | 18.4 | 18.6 | 20.1 | 19.3 | guide |  |
| 25 | Darkspear Pauldrons (272105) | 23.9 |  |  |  | 23.9 | 31.5 | 24.1 | 23.4 | 27.3 | 26.6 | 25.2 | top |  |
| 27 | Defiler's Leather Shoulders (20194) | 23.2 |  |  | 2.0 | 25.2 | 30.9 | 24.7 | 25.2 | 27.7 | 28.9 | 27.7 | top |  |
| 28 | Truestrike Shoulders (12927) | 10.6 |  |  |  | 10.6 | 30.6 | 9.4 | 11.2 | 11.3 | 12.4 | 12.2 | guide |  |
| 30 | Mantle of the Greatstag (278212) | 23.9 |  |  |  | 23.9 | 28.9 | 23.4 | 23.2 | 24.7 | 28.1 | 25.8 | top |  |
| 34 | Ebonsteel Spaulders (12557) | 22.5 |  |  |  | 22.5 | 27.8 | 22.0 | 23.6 | 24.9 | 26.7 | 24.7 | guide |  |
| 35 | Darkspear Mantle (272107) | 21.0 |  |  |  | 21.0 | 27.6 | 21.2 | 23.9 | 25.6 | 25.7 | 23.1 | top |  |
| 46 | Shadowcraft Spaulders (16708) | 15.6 |  |  | 2.5 | 18.1 | 25.0 | 17.5 | 17.3 | 19.5 | 20.4 | 19.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Spaulders of Containment (287022) | 22.2 |  |  |  | 22.2 | 22.1 | 20.6 | 22.0 | 24.1 | 24.0 | 21.9 | guide |  |
| 66 | Sentinel's Pauldrons (250577) | 19.0 |  |  |  | 19.0 | 22.0 | 18.7 | 18.7 | 18.7 | 22.0 | 19.4 | guide |  |
| 70 | Imperial Plate Shoulders (12428) | 15.3 |  |  | 3.0 | 18.4 | 21.3 | 18.1 | 19.4 | 19.7 | 21.0 | 19.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 72 | Beaststalker's Mantle (16679) | 14.3 |  |  | 2.5 | 16.7 | 21.1 | 16.3 | 17.6 | 19.1 | 20.2 | 19.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Stormshroud Shoulders (15058) | 13.2 |  |  | 0.5 | 13.6 | 17.9 | 14.2 | 14.5 | 15.8 | 15.6 | 14.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 109 | Blessed Plate Pauldrons (250586) | 11.3 |  |  | 3.6 | 14.8 | 17.1 | 14.6 | 15.7 | 15.8 | 16.9 | 15.7 | set partner |  |
| 117 | Defias Enforcer's Shoulderpads (276741) | 12.6 |  |  |  | 12.6 | 15.8 | 12.8 | 13.7 | 14.9 | 14.6 | 13.7 | unvalued: set not in the sim |  |
| 130 | Pauldrons of Elements (16669) | 10.8 |  |  | 0.9 | 11.7 | 14.5 | 11.4 | 12.9 | 13.3 | 14.3 | 13.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Spaulders (16718) | 4.3 |  |  | 2.5 | 6.8 | 8.2 | 6.7 | 7.7 | 8.0 | 8.4 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Dreadmist Mantle (16701) | 4.0 |  |  | 0.9 | 4.9 | 6.7 | 4.7 | 6.1 | 6.6 | 7.0 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Mantle (16689) | 2.5 |  |  | 0.9 | 3.3 | 4.2 | 3.2 | 3.9 | 4.1 | 4.4 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Devout Mantle (16695) | 2.1 |  |  | 0.9 | 2.9 | 3.6 | 2.9 | 3.4 | 3.5 | 3.7 | 3.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 1.2 |  |  |  | 1.2 | 1.4 | 1.2 | 1.2 | 1.2 | 1.4 | 1.2 | unvalued: set not in the sim |  |

## back (34 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 13.3 |  |  |  | 13.3 | 32.8 | 12.1 | 12.8 | 14.4 | 15.5 | 15.3 | top, current | yes |
| 2 | Cloak of the Unerring (278412) | 15.1 |  |  |  | 15.1 | 30.3 | 14.3 | 15.3 | 16.2 | 17.3 | 17.1 | top |  |
| 3 | Eskhandar's Pelt (18204) | 11.9 |  |  | 1.4 | 13.4 | 29.0 | 13.3 | 14.4 | 15.7 | 14.7 | 14.0 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 27.2 |  |  |  | 27.2 | 24.2 | 25.0 | 24.4 | 27.1 | 27.3 | 24.2 | top |  |
| 5 | Regent's Veil (278550) | 11.4 |  |  |  | 11.4 | 26.2 | 10.5 | 12.4 | 12.7 | 14.5 | 13.8 | top |  |
| 6 | Howler's Furs (272414) | 8.7 |  |  |  | 8.7 | 22.2 | 8.0 | 9.1 | 9.3 | 10.0 | 9.9 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 6.3 |  |  |  | 6.3 | 20.4 | 5.4 | 7.6 | 7.7 | 8.7 | 8.3 | top, guide |  |
| 8 | Astral Veil (278539) | 4.1 |  |  |  | 4.1 | 18.7 | 3.3 | 5.0 | 5.0 | 5.7 | 5.7 | top |  |
| 9 | Decayer's Drape (278270) | 4.6 |  |  |  | 4.6 | 18.3 | 3.8 | 5.0 | 4.8 | 5.6 | 5.3 | top |  |
| 10 | Shifting Cloak (18511) | 14.4 |  |  |  | 14.4 | 18.2 | 14.1 | 13.2 | 14.8 | 16.3 | 16.0 | top, guide |  |
| 11 | Drape of the Black Thorn (278215) | 13.9 |  |  |  | 13.9 | 18.0 | 14.5 | 15.2 | 17.0 | 15.7 | 14.8 | top |  |
| 12 | Phantom Commander Cloak (278259) | 14.5 |  |  |  | 14.5 | 18.0 | 14.2 | 12.7 | 14.9 | 15.4 | 15.0 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 13.8 |  |  |  | 13.8 | 17.2 | 13.6 | 13.8 | 15.3 | 16.0 | 15.6 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 11.8 |  |  |  | 11.8 | 15.0 | 11.5 | 12.3 | 13.6 | 14.3 | 13.7 | top, guide |  |
| 15 | Cape of the Black Baron (13340) | 12.2 |  |  |  | 12.2 | 14.7 | 12.0 | 10.9 | 12.4 | 12.8 | 12.5 | top |  |
| 16 | Deathguard's Cloak (20068) | 12.0 |  |  |  | 12.0 | 14.5 | 11.8 | 12.3 | 13.4 | 13.8 | 13.4 | top |  |
| 17 | Cloak of Flames (3475) | 2.0 |  |  |  | 2.0 | 14.4 | 1.3 | 2.1 | 1.8 | 2.3 | 2.2 | top |  |
| 18 | Pale Moon Cloak (18734) | 8.1 |  |  |  | 8.1 | 14.3 | 7.8 | 9.1 | 9.8 | 10.7 | 9.9 | top |  |
| 19 | Drape of the Black March (278917) | 10.1 |  |  |  | 10.1 | 14.3 | 11.1 | 11.4 | 13.3 | 11.1 | 9.9 | top |  |
| 20 | Arcanoweave Cloak (272411) | 2.0 |  |  |  | 2.0 | 14.2 | 1.3 | 1.9 | 1.6 | 2.2 | 2.2 | top |  |
| 21 | Shadow Prowler's Cloak (22269) | 10.7 |  |  |  | 10.7 | 14.1 | 10.4 | 10.3 | 12.1 | 12.6 | 12.2 | top, guide |  |
| 23 | Predator's Shroud (287044) | 10.1 |  |  |  | 10.1 | 13.2 | 9.9 | 10.6 | 12.0 | 12.5 | 12.1 | top |  |
| 24 | Fel Cape (279269) | 9.1 |  |  |  | 9.1 | 13.1 | 9.6 | 10.8 | 12.5 | 11.2 | 10.3 | top, guide |  |
| 25 | Chromatic Cloak (18509) | 8.5 |  |  |  | 8.5 | 12.9 | 9.1 | 10.0 | 11.9 | 10.7 | 9.0 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 5.0 |  |  |  | 5.0 | 12.8 | 4.5 | 6.2 | 6.5 | 7.1 | 6.8 | guide |  |
| 27 | Blackveil Cape (11626) | 10.5 |  |  |  | 10.5 | 12.8 | 10.3 | 9.4 | 10.7 | 11.1 | 10.8 | top |  |
| 29 | Master's Cloak of the Tiger (10249, suffix 696) | 10.3 |  |  |  | 10.3 | 12.2 | 10.2 | 9.4 | 10.4 | 10.8 | 10.5 | top |  |
| 30 | Adventurer's Cape of the Tiger (10258, suffix 696) | 10.3 |  |  |  | 10.3 | 12.2 | 10.2 | 9.4 | 10.4 | 10.8 | 10.5 | top |  |
| 31 | Masterwork Cape of the Tiger (10267, suffix 696) | 10.3 |  |  |  | 10.3 | 12.2 | 10.2 | 9.4 | 10.4 | 10.8 | 10.5 | top |  |
| 32 | Supreme Cape of the Tiger (15437, suffix 696) | 10.3 |  |  |  | 10.3 | 12.2 | 10.2 | 9.4 | 10.4 | 10.8 | 10.5 | top |  |
| 33 | Phantasmal Cloak (18689) | 9.8 |  |  |  | 9.8 | 11.9 | 9.7 | 10.7 | 11.1 | 11.7 | 11.2 | top |  |
| 34 | Shroud of Domination (22337) | 10.1 |  |  |  | 10.1 | 11.7 | 10.0 | 10.5 | 10.9 | 11.4 | 11.1 | top |  |
| 53 | Horseman's Unyielding Shroud (284100) | 8.4 |  |  | 0.4 | 8.8 | 10.8 | 8.7 | 9.7 | 10.4 | 10.8 | 10.4 | top |  |
| 64 | Redoubt Cloak (18495) | 7.5 |  |  |  | 7.5 | 9.3 | 7.3 | 7.7 | 7.9 | 9.7 | 8.5 | guide |  |

## chest (46 of 2475 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 50.5 |  |  | 4.6 | 55.0 | 79.1 | 50.9 | 54.6 | 57.4 | 59.0 | 54.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Chestguard of Glory (280908) | 42.0 |  |  | 3.7 | 45.8 | 66.8 | 44.1 | 46.4 | 47.2 | 52.6 | 48.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Scarletfang Vest (278935) | 36.3 |  |  |  | 36.3 | 63.4 | 33.0 | 31.9 | 36.5 | 37.3 | 35.4 | top |  |
| 4 | Dynastic Breastplate (279486) | 38.8 |  |  |  | 38.8 | 63.3 | 38.5 | 41.2 | 43.1 | 43.7 | 40.4 | top |  |
| 5 | Warden's Resolve (278979) | 54.5 |  |  |  | 54.5 | 62.7 | 53.9 | 55.6 | 56.1 | 62.4 | 57.4 | top |  |
| 6 | Warplate of Burden (278452) | 50.3 |  |  |  | 50.3 | 59.5 | 50.4 | 48.9 | 52.0 | 53.2 | 49.8 | top |  |
| 7 | Breastplate of Heroism (226862) | 36.0 |  |  | 3.2 | 39.2 | 59.1 | 37.9 | 40.6 | 42.4 | 45.4 | 43.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 34.8 |  |  |  | 34.8 | 55.6 | 34.8 | 34.9 | 38.6 | 37.8 | 36.1 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 31.0 |  |  |  | 31.0 | 50.6 | 29.7 | 30.3 | 33.4 | 35.3 | 34.4 | top |  |
| 10 | Convergence Plate (278500) | 45.5 |  |  |  | 45.5 | 48.4 | 43.4 | 46.0 | 48.6 | 50.1 | 45.8 | top |  |
| 11 | Chestguard of Heroism (226872) | 38.5 |  |  | 3.2 | 41.6 | 49.5 | 40.9 | 42.0 | 43.7 | 48.1 | 44.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Tunic of the Restless (278449) | 25.6 |  |  |  | 25.6 | 49.3 | 24.1 | 25.2 | 28.6 | 30.8 | 29.4 | top |  |
| 13 | Dawn Armor (252483) | 28.4 |  |  |  | 28.4 | 48.3 | 28.0 | 26.1 | 30.2 | 30.0 | 28.7 | top, guide |  |
| 14 | Breastplate of the Chromatic Flight (12895) | 39.3 |  |  |  | 39.3 | 47.7 | 38.6 | 39.9 | 41.9 | 45.7 | 42.2 | top, guide |  |
| 15 | Furbolg Rib Protector (280084) | 21.4 |  |  |  | 21.4 | 45.2 | 19.9 | 21.4 | 23.2 | 25.2 | 24.1 | top |  |
| 16 | Cuirass of the Broken Oath (278275) | 34.2 |  |  |  | 34.2 | 44.9 | 34.6 | 34.9 | 39.7 | 39.0 | 36.2 | top |  |
| 17 | Savage Gladiator Chain (11726) | 32.7 |  |  | 2.8 | 35.5 | 44.3 | 36.1 | 36.5 | 40.1 | 39.2 | 36.8 | top, guide |  |
| 18 | Wildfang Chainmail (278544) | 24.6 |  |  |  | 24.6 | 43.1 | 23.3 | 24.6 | 26.8 | 28.9 | 27.3 | top |  |
| 19 | Dreambound Husk (278429) | 36.1 |  |  |  | 36.1 | 42.1 | 35.6 | 34.5 | 36.1 | 40.2 | 37.6 | top |  |
| 20 | Onyxia Scale Breastplate (15141) | 33.4 |  |  |  | 33.4 | 41.7 | 33.6 | 34.2 | 37.1 | 37.4 | 34.6 | top |  |
| 21 | Burnished Pridescales (280073) | 24.4 |  |  |  | 24.4 | 41.0 | 23.3 | 26.0 | 26.1 | 28.6 | 26.6 | guide |  |
| 23 | Ironoak Breastplate (278207) | 32.5 |  |  |  | 32.5 | 39.5 | 31.8 | 34.4 | 35.1 | 39.9 | 35.8 | top |  |
| 24 | Breastplate of Valor (16730) | 29.9 |  |  | 3.1 | 33.0 | 39.8 | 32.3 | 34.6 | 36.2 | 38.6 | 36.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Timbermaw Tunic (252484) | 32.7 |  |  |  | 32.7 | 39.0 | 33.2 | 31.2 | 34.1 | 33.7 | 32.2 | top |  |
| 26 | Shadowcraft Tunic (16721) | 20.0 |  |  | 2.5 | 22.5 | 37.8 | 21.4 | 21.7 | 24.3 | 25.7 | 24.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Kromcrush's Chestplate (18503) | 31.5 |  |  |  | 31.5 | 36.5 | 30.9 | 31.6 | 31.6 | 36.1 | 32.2 | top |  |
| 28 | Ogre Forged Hauberk (18530) | 28.6 |  |  |  | 28.6 | 36.4 | 28.8 | 28.7 | 32.1 | 31.9 | 29.8 | top |  |
| 29 | Chain of the Dark Elder (278314) | 31.0 |  |  |  | 31.0 | 36.1 | 30.7 | 29.5 | 31.2 | 33.0 | 31.4 | top |  |
| 34 | Ornate Adamantium Breastplate (15413) | 30.1 |  |  |  | 30.1 | 35.6 | 29.4 | 30.9 | 31.1 | 35.6 | 31.6 | top, guide |  |
| 37 | Enchanted Thorium Breastplate (12618) | 28.6 |  |  |  | 28.6 | 34.2 | 28.0 | 29.7 | 30.1 | 34.2 | 30.7 | guide |  |
| 41 | Beaststalker's Tunic (16674) | 24.8 |  |  | 2.5 | 27.3 | 33.5 | 26.7 | 27.3 | 29.7 | 31.3 | 29.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Lightforge Breastplate (16726) | 25.9 |  |  | 0.9 | 26.7 | 32.8 | 26.6 | 29.1 | 30.2 | 31.5 | 28.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Imperial Plate Chest (12422) | 23.1 |  |  | 3.0 | 26.1 | 30.6 | 25.7 | 27.8 | 28.3 | 30.2 | 28.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 61 | Blessed Plate Chest (250594) | 22.4 |  |  | 3.6 | 26.0 | 29.6 | 25.7 | 26.8 | 27.0 | 28.9 | 26.9 | set partner |  |
| 73 | Defias Enforcer's Chest (287020) | 22.7 |  |  |  | 22.7 | 28.0 | 22.2 | 21.8 | 24.3 | 25.4 | 24.6 | unvalued: set not in the sim |  |
| 85 | Bloodmail Hauberk (14611) | 18.5 |  |  | 3.5 | 22.0 | 25.8 | 21.8 | 22.9 | 23.1 | 25.4 | 24.2 | set partner |  |
| 123 | Stormshroud Armor (15056) | 16.6 |  |  | 0.5 | 17.1 | 22.1 | 18.5 | 17.3 | 19.2 | 17.3 | 15.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 124 | Cadaverous Armor (14637) | 18.3 |  |  | 1.1 | 19.4 | 22.1 | 19.2 | 19.5 | 20.2 | 21.3 | 20.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 169 | Vest of Elements (16666) | 10.5 |  |  | 0.9 | 11.4 | 14.3 | 11.1 | 12.7 | 13.0 | 14.1 | 12.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Dragonscale Breastplate (8367) | 9.4 |  |  |  | 9.4 | 12.9 | 9.1 | 10.9 | 11.5 | 12.1 | 10.3 | unvalued: unmodelled use |  |
| 192 | Wildheart Vest (16706) | 6.1 |  |  | 2.5 | 8.6 | 10.6 | 8.4 | 9.9 | 10.3 | 10.9 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Dreadmist Robe (16700) | 6.3 |  |  | 0.9 | 7.1 | 10.0 | 6.9 | 8.8 | 9.4 | 9.9 | 9.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 246 | Devout Robe (16690) | 4.3 |  |  | 0.9 | 5.2 | 7.0 | 5.0 | 6.4 | 6.8 | 7.3 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 248 | The Postmaster's Tunic (13388) | 4.3 |  |  | 0.3 | 4.6 | 6.4 | 4.5 | 5.8 | 6.3 | 6.7 | 6.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 253 | Magister's Robes (16688) | 3.6 |  |  | 0.9 | 4.4 | 5.7 | 4.3 | 5.3 | 5.6 | 5.9 | 5.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 286 | Twilight Cultist Robe (20407) | 1.6 |  |  |  | 1.6 | 1.8 | 1.5 | 1.7 | 1.6 | 1.8 | 1.6 | unvalued: set not in the sim |  |

## wrist (39 of 1551 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 19.6 |  |  |  | 19.6 | 37.4 | 18.5 | 19.1 | 20.8 | 23.4 | 21.5 | top |  |
| 2 | Nightwarden Bindings (278977) | 14.9 |  |  |  | 14.9 | 37.2 | 13.6 | 14.3 | 16.0 | 17.3 | 17.0 | top |  |
| 3 | Kindred Bands (278499) | 17.1 |  |  |  | 17.1 | 33.9 | 16.0 | 16.9 | 18.7 | 20.1 | 19.3 | top |  |
| 4 | Armplates of Dominion (278685) | 30.9 |  |  |  | 30.9 | 30.9 | 29.2 | 30.0 | 32.1 | 32.4 | 29.8 | top, current | yes |
| 5 | Bracers of Royal Authority (278549) | 19.7 |  |  |  | 19.7 | 28.8 | 19.2 | 20.4 | 20.6 | 22.2 | 21.1 | top |  |
| 6 | Dream Prison Shackles (278507) | 14.4 |  |  |  | 14.4 | 28.5 | 13.4 | 15.3 | 15.3 | 18.0 | 16.2 | top |  |
| 7 | Stillwind's Bindings (278502) | 12.7 |  |  |  | 12.7 | 28.4 | 11.7 | 12.5 | 14.0 | 15.0 | 14.7 | top |  |
| 8 | Battleborn Armbraces (12936) | 11.9 |  |  |  | 11.9 | 27.0 | 11.8 | 12.4 | 13.1 | 12.6 | 11.3 | top, guide |  |
| 9 | Bearclaw Bracers (278322) | 21.1 |  |  |  | 21.1 | 26.4 | 21.5 | 22.7 | 24.4 | 23.9 | 22.1 | top |  |
| 10 | Bracers of Borrowed Power (280211) | 21.3 |  |  |  | 21.3 | 25.7 | 21.0 | 21.7 | 22.9 | 24.4 | 23.0 | top |  |
| 11 | Spike Crested Bracers (280061) | 12.2 |  |  |  | 12.2 | 25.4 | 11.4 | 13.0 | 13.2 | 14.4 | 13.6 | top, guide |  |
| 12 | Berserker Bracers (19578) | 21.3 |  |  |  | 21.3 | 25.4 | 21.0 | 21.6 | 22.7 | 24.1 | 22.9 | top |  |
| 13 | Gargantuan Wristguards (280010) | 12.6 |  |  |  | 12.6 | 24.7 | 11.8 | 13.5 | 13.7 | 15.0 | 14.1 | top, guide |  |
| 14 | Vambraces of Bound Spirit (278445) | 20.1 |  |  |  | 20.1 | 23.0 | 19.6 | 20.3 | 20.6 | 23.9 | 22.0 | top |  |
| 15 | Astral Bindings (278300) | 21.9 |  |  |  | 21.9 | 21.9 | 20.5 | 21.0 | 22.9 | 23.8 | 21.5 | top |  |
| 16 | Slashclaw Bracers (13211) | 9.1 |  |  |  | 9.1 | 23.5 | 8.2 | 9.2 | 9.8 | 10.8 | 10.4 | top, guide |  |
| 17 | Bracers of Heroism (226863) | 16.2 |  |  | 3.2 | 19.4 | 23.1 | 19.1 | 20.3 | 21.2 | 22.4 | 21.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Wristguards of Heroism (226865) | 15.8 |  |  | 3.2 | 19.0 | 22.5 | 18.7 | 19.8 | 20.5 | 22.2 | 20.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Blackmist Armguards (12966) | 7.7 |  |  |  | 7.7 | 22.2 | 6.9 | 8.8 | 9.2 | 10.4 | 9.8 | top |  |
| 20 | Berserker Bracers (19580) | 18.5 |  |  |  | 18.5 | 22.0 | 18.3 | 18.7 | 19.7 | 20.8 | 19.8 | top |  |
| 21 | Forest Stalker's Bracers (19587) | 17.8 |  |  |  | 17.8 | 22.0 | 17.5 | 16.9 | 19.0 | 19.8 | 19.2 | top |  |
| 24 | Bracers of Valor (16735) | 13.8 |  |  | 3.1 | 16.8 | 20.0 | 16.5 | 17.6 | 18.2 | 19.7 | 18.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Vambraces of the Sadist (13400) | 15.3 |  |  |  | 15.3 | 19.4 | 15.8 | 16.4 | 17.8 | 17.0 | 15.4 | top, guide |  |
| 26 | Forest Stalker's Bracers (19589) | 15.5 |  |  |  | 15.5 | 19.2 | 15.2 | 14.7 | 16.5 | 17.2 | 16.7 | top |  |
| 27 | Bands of the Abyss (278435) | 14.9 |  |  |  | 14.9 | 18.7 | 14.6 | 14.2 | 16.2 | 16.8 | 16.3 | top |  |
| 28 | Black Steel Bindings (22205) | 15.3 |  |  |  | 15.3 | 18.6 | 15.0 | 15.7 | 16.6 | 17.7 | 16.7 | top, guide |  |
| 29 | Beaststalker's Bindings (16681) | 12.1 |  |  | 2.5 | 14.6 | 18.1 | 14.3 | 14.3 | 15.9 | 16.6 | 15.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Fel Hardened Bracers (18754) | 15.1 |  |  |  | 15.1 | 17.8 | 14.8 | 15.7 | 15.9 | 17.6 | 16.2 | top |  |
| 31 | Emberplate Armguards of the Tiger (11767, suffix 696) | 14.9 |  |  |  | 14.9 | 17.6 | 14.6 | 14.2 | 15.2 | 16.0 | 14.9 | top |  |
| 35 | Lightforge Bracers (16722) | 13.4 |  |  | 0.9 | 14.3 | 17.2 | 14.0 | 14.8 | 15.6 | 16.6 | 15.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Gordok Bracers of Power (18533) | 14.9 |  |  |  | 14.9 | 17.2 | 14.7 | 15.4 | 15.7 | 16.7 | 15.7 | top |  |
| 43 | Blessed Plate Bracers (250590) | 11.0 |  |  | 3.6 | 14.5 | 16.4 | 14.4 | 15.1 | 15.3 | 16.1 | 15.3 | top |  |
| 48 | Shadowcraft Bracers (16710) | 10.3 |  |  | 2.5 | 12.8 | 15.9 | 12.5 | 12.3 | 14.0 | 14.5 | 14.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Imperial Plate Bracers (12425) | 10.2 |  |  | 3.0 | 13.2 | 15.2 | 13.1 | 14.0 | 14.2 | 15.0 | 14.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 113 | Bindings of Elements (16671) | 4.7 |  |  | 0.9 | 5.6 | 10.5 | 5.2 | 6.3 | 6.4 | 7.0 | 6.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Wildheart Bracers (16714) | 3.7 |  |  | 2.5 | 6.2 | 6.6 | 6.1 | 6.1 | 6.1 | 6.4 | 6.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Dreadmist Bracers (16703) | 2.6 |  |  | 0.9 | 3.5 | 4.7 | 3.4 | 4.4 | 4.8 | 5.0 | 4.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Bindings (16683) | 2.3 |  |  | 0.9 | 3.1 | 4.2 | 3.1 | 3.6 | 3.7 | 3.9 | 3.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Bracers (16697) | 2.1 |  |  | 0.9 | 2.9 | 3.8 | 2.9 | 3.6 | 3.8 | 4.0 | 3.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 1917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 29.0 |  |  |  | 29.0 | 48.5 | 28.7 | 30.6 | 31.9 | 32.5 | 30.3 | top |  |
| 2 | Gauntlets of Glory (280899) | 40.3 |  |  | 4.6 | 44.9 | 47.3 | 42.7 | 43.5 | 47.1 | 47.7 | 44.5 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 42.9 |  |  |  | 42.9 | 41.0 | 39.9 | 38.8 | 43.2 | 43.5 | 39.5 | top |  |
| 4 | Gauntlets of Glory (273945) | 35.6 |  |  | 4.6 | 40.1 | 42.1 | 38.2 | 38.9 | 42.1 | 42.5 | 39.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Gloves of Bitter Service (278464) | 28.6 |  |  |  | 28.6 | 42.3 | 26.5 | 26.7 | 27.9 | 30.4 | 27.8 | top |  |
| 6 | Handguards of Glory (280905) | 30.9 |  |  | 3.7 | 34.7 | 40.3 | 34.0 | 34.5 | 35.5 | 39.4 | 36.3 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 7 | Huntmaster's Gauntlets (278277) | 34.6 |  |  |  | 34.6 | 35.7 | 32.8 | 34.4 | 36.7 | 37.3 | 34.3 | top |  |
| 8 | Songwood Grasps (278941) | 10.2 |  |  |  | 10.2 | 35.8 | 8.6 | 10.8 | 11.2 | 13.7 | 12.1 | top |  |
| 9 | Raider Gauntlets (272095) | 30.0 |  |  |  | 30.0 | 35.7 | 29.6 | 30.4 | 31.9 | 33.9 | 32.1 | top |  |
| 10 | Voone's Vice Grips (13963) | 13.5 |  |  |  | 13.5 | 35.3 | 12.1 | 14.2 | 15.0 | 16.6 | 16.0 | top, guide |  |
| 11 | Godhunter Grips (278390) | 23.7 |  |  |  | 23.7 | 35.1 | 23.0 | 23.3 | 25.5 | 26.9 | 26.2 | top |  |
| 12 | Handguards of Glory (273949) | 26.5 |  |  | 3.7 | 30.2 | 35.0 | 29.6 | 30.2 | 31.0 | 34.3 | 31.7 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Legionmaster's Handgrips (278988) | 15.2 |  |  |  | 15.2 | 34.5 | 14.9 | 16.5 | 17.4 | 17.3 | 15.7 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 26.9 |  |  |  | 26.9 | 34.3 | 27.2 | 26.5 | 30.1 | 29.5 | 28.1 | top |  |
| 15 | Mooncrusher Handguards (278924) | 31.1 |  |  |  | 31.1 | 31.6 | 29.3 | 29.9 | 32.2 | 33.7 | 30.5 | top |  |
| 16 | Gauntlets of Heroism (226861) | 23.8 |  |  | 3.2 | 27.0 | 32.6 | 27.5 | 28.6 | 30.2 | 29.9 | 27.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Heavy Thorium Gauntlets (279264) | 27.9 |  |  |  | 27.9 | 31.7 | 27.5 | 27.1 | 27.1 | 31.3 | 28.2 | top, guide |  |
| 18 | Chillhowl's Dominion (279493) | 27.1 |  |  |  | 27.1 | 31.1 | 26.7 | 27.2 | 27.3 | 30.4 | 27.8 | top |  |
| 19 | Suffocating Gauntlets (278418) | 24.9 |  |  |  | 24.9 | 29.8 | 24.7 | 24.6 | 27.4 | 30.6 | 27.8 | top |  |
| 20 | Raider Gauntlets (272096) | 25.7 |  |  |  | 25.7 | 30.6 | 25.4 | 25.9 | 27.3 | 28.9 | 27.5 | top |  |
| 21 | Longwatch Handguards (278205) | 23.9 |  |  |  | 23.9 | 30.6 | 24.2 | 22.4 | 25.9 | 25.3 | 23.6 | top |  |
| 22 | Handguards of Heroism (226870) | 22.8 |  |  | 3.2 | 26.0 | 30.4 | 25.6 | 26.4 | 26.6 | 30.1 | 28.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Raider Gloves (272099) | 23.9 |  |  |  | 23.9 | 30.1 | 23.4 | 23.1 | 26.1 | 27.2 | 26.4 | top |  |
| 25 | Starbreaker Gauntlets (278496) | 23.4 |  |  |  | 23.4 | 28.3 | 23.9 | 24.4 | 25.9 | 25.4 | 23.8 | top |  |
| 27 | Octofinger Gauntlets (280086) | 14.8 |  |  |  | 14.8 | 28.1 | 14.0 | 15.9 | 15.9 | 18.4 | 17.3 | guide |  |
| 28 | Grips of Fading Life (278239) | 24.8 |  |  |  | 24.8 | 28.1 | 25.9 | 23.5 | 24.4 | 23.1 | 20.9 | top |  |
| 29 | Gauntlets of Valor (16737) | 21.1 |  |  | 3.1 | 24.2 | 27.6 | 23.9 | 24.2 | 24.6 | 26.9 | 25.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Reiver Claws (13162) | 21.0 |  |  |  | 21.0 | 26.4 | 21.4 | 22.8 | 24.3 | 24.0 | 22.0 | guide |  |
| 33 | Stronghold Gauntlets (12639) | 21.5 |  |  |  | 21.5 | 26.2 | 21.7 | 22.6 | 24.1 | 25.3 | 22.9 | guide |  |
| 43 | Bloodmail Gauntlets (14615) | 16.5 |  |  | 3.5 | 20.0 | 24.3 | 20.6 | 21.2 | 22.7 | 21.8 | 20.4 | set partner |  |
| 50 | Stormshroud Gloves (21278) | 8.3 |  |  | 0.5 | 8.7 | 23.2 | 8.7 | 9.1 | 9.8 | 8.9 | 8.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 65 | Shadowcraft Gloves (16712) | 15.2 |  |  | 2.5 | 17.6 | 21.3 | 17.3 | 17.4 | 19.0 | 19.8 | 19.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Imperial Plate Gauntlets (250589) | 14.7 |  |  | 3.0 | 17.7 | 20.6 | 17.5 | 18.8 | 19.2 | 20.4 | 19.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Savage Gladiator Grips (11730) | 13.8 |  |  | 2.8 | 16.6 | 20.3 | 16.2 | 17.2 | 18.5 | 19.4 | 18.5 | set partner |  |
| 83 | Beaststalker's Gloves (16676) | 13.4 |  |  | 2.5 | 15.9 | 19.7 | 15.5 | 15.9 | 17.5 | 18.4 | 17.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Lightforge Gauntlets (16724) | 15.9 |  |  | 0.9 | 16.8 | 19.6 | 16.6 | 17.7 | 17.9 | 19.2 | 17.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Wraps (16705) | 4.6 |  |  | 0.9 | 5.5 | 19.2 | 4.6 | 6.6 | 6.7 | 7.5 | 7.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Gauntlets of Elements (16672) | 6.2 |  |  | 0.9 | 7.0 | 19.1 | 6.3 | 7.5 | 7.3 | 8.3 | 7.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Blessed Plate Gauntlet (250588) | 11.4 |  |  | 3.6 | 14.9 | 17.7 | 14.7 | 16.3 | 16.6 | 17.7 | 16.6 | set partner |  |
| 131 | Cadaverous Gloves (14640) | 12.7 |  |  | 1.1 | 13.8 | 15.9 | 13.7 | 14.3 | 14.9 | 15.5 | 14.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 176 | Gloves of Holy Might (867) | 8.6 |  |  |  | 8.6 | 11.1 | 9.3 | 8.9 | 10.1 | 8.6 | 7.7 | guide |  |
| 216 | Wildheart Gloves (16717) | 2.2 |  |  | 2.5 | 4.6 | 5.0 | 4.6 | 4.7 | 4.7 | 4.9 | 4.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Magister's Gloves (16684) | 2.6 |  |  | 0.9 | 3.5 | 4.5 | 3.4 | 4.2 | 4.5 | 4.7 | 4.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Devout Gloves (16692) | 2.6 |  |  | 0.9 | 3.5 | 4.5 | 3.4 | 4.2 | 4.5 | 4.7 | 4.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Edgemaster's Handguards (14551) | 14.1 |  | -9.8 |  | 4.3 | 2.1 | 2.9 | 3.0 | 4.5 | 4.0 | 2.2 | guide |  |

## waist (43 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 22.7 |  |  |  | 22.7 | 42.7 | 21.4 | 22.3 | 24.5 | 26.0 | 25.5 | top |  |
| 2 | Shattering Star Girdle (278303) | 25.8 |  |  |  | 25.8 | 38.6 | 25.8 | 28.3 | 30.0 | 30.2 | 28.1 | top |  |
| 3 | Moonsplitter Cord (278308) | 20.3 |  |  |  | 20.3 | 38.2 | 20.1 | 18.9 | 21.9 | 21.3 | 20.3 | top |  |
| 4 | Fallen World Girdle (278926) | 32.1 |  |  |  | 32.1 | 37.3 | 31.7 | 32.9 | 33.1 | 37.7 | 34.2 | top, current | yes |
| 5 | Girdle of the Drowned (278424) | 19.4 |  |  |  | 19.4 | 35.1 | 18.5 | 20.6 | 20.8 | 22.7 | 21.4 | top |  |
| 6 | Warbelt of the Wildlord (279497) | 21.5 |  |  |  | 21.5 | 35.0 | 20.7 | 22.7 | 23.2 | 24.9 | 23.9 | top |  |
| 7 | Valiant's Waistguard (272403) | 28.4 |  |  |  | 28.4 | 34.7 | 27.8 | 27.6 | 30.1 | 31.8 | 30.3 | top, guide |  |
| 8 | Brigam Girdle (13142) | 18.4 |  |  |  | 18.4 | 34.2 | 17.4 | 19.9 | 20.2 | 22.0 | 20.9 | top, guide |  |
| 9 | Cord of Ancient Burden (278497) | 28.0 |  |  |  | 28.0 | 33.9 | 27.3 | 25.3 | 27.8 | 31.3 | 29.0 | top |  |
| 10 | Rootbound Girdle (278240) | 16.7 |  |  |  | 16.7 | 32.6 | 15.6 | 17.9 | 17.9 | 21.0 | 18.9 | top |  |
| 11 | Frost Giant Belt (279517) | 26.4 |  |  |  | 26.4 | 31.9 | 26.9 | 27.6 | 29.1 | 29.0 | 26.9 | top |  |
| 12 | Darklash Girdle (278951) | 24.2 |  |  |  | 24.2 | 31.9 | 24.4 | 24.4 | 28.0 | 27.5 | 25.8 | top |  |
| 13 | Marksman's Girdle (22232) | 15.7 |  |  |  | 15.7 | 31.4 | 14.7 | 14.3 | 15.8 | 17.1 | 16.4 | top |  |
| 14 | Waistguard of Heroism (226866) | 23.3 |  |  | 3.2 | 26.5 | 30.9 | 26.0 | 26.6 | 27.4 | 30.3 | 28.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Belt of Fallen Kingdoms (278513) | 26.5 |  |  |  | 26.5 | 29.9 | 25.9 | 26.1 | 26.4 | 30.9 | 28.3 | top |  |
| 16 | Belt of Heroism (226864) | 22.3 |  |  | 3.2 | 25.4 | 30.2 | 25.0 | 26.0 | 27.3 | 28.9 | 27.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Worldbreaker Belt (278989) | 25.6 |  |  |  | 25.6 | 30.0 | 25.7 | 26.3 | 27.2 | 28.0 | 26.1 | top |  |
| 18 | Belt of Valor (16736) | 22.3 |  |  | 3.1 | 25.4 | 29.3 | 25.0 | 24.9 | 25.7 | 28.3 | 26.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Defiler's Plate Girdle (20204) | 22.1 |  |  | 2.0 | 24.1 | 29.1 | 24.6 | 25.3 | 26.8 | 26.4 | 24.5 | top |  |
| 20 | Winterhide Cinch (278616) | 24.8 |  |  |  | 24.8 | 26.6 | 24.2 | 24.9 | 28.0 | 26.0 | 23.8 | top |  |
| 21 | Handcrafted Mastersmith Girdle (13502) | 22.5 |  |  |  | 22.5 | 27.2 | 22.1 | 22.9 | 24.1 | 25.8 | 24.0 | top, guide |  |
| 22 | Waistguard of Hidden Splendor (278916) | 20.5 |  |  |  | 20.5 | 26.8 | 21.6 | 22.1 | 24.4 | 22.3 | 19.6 | top |  |
| 24 | Belt of Endless Marches (278256) | 20.1 |  |  |  | 20.1 | 25.6 | 19.6 | 19.0 | 21.7 | 22.8 | 21.7 | top |  |
| 25 | Belt of Faded Steps (278416) | 20.6 |  |  |  | 20.6 | 25.6 | 21.1 | 22.0 | 23.6 | 23.0 | 21.5 | top |  |
| 26 | Waistguard of the Inexorable (278944) | 21.2 |  |  |  | 21.2 | 25.3 | 20.9 | 22.7 | 23.3 | 25.0 | 23.3 | top |  |
| 27 | Bloodmail Belt (14614) | 17.7 |  |  | 3.5 | 21.2 | 25.2 | 20.9 | 21.2 | 22.7 | 23.7 | 22.9 | top |  |
| 28 | Omokk's Girth Restrainer (13959) | 20.3 |  |  |  | 20.3 | 25.0 | 20.8 | 21.4 | 22.8 | 22.3 | 20.5 | top, guide |  |
| 29 | Defiler's Lamellar Girdle (20177) | 20.5 |  |  |  | 20.5 | 24.9 | 21.0 | 21.3 | 22.6 | 22.2 | 20.3 | top |  |
| 30 | Officer's Waistguard (250571) | 20.5 |  |  |  | 20.5 | 24.9 | 20.1 | 20.9 | 22.2 | 23.6 | 22.3 | top, guide |  |
| 36 | Sentinel's Waistguard (250572) | 20.4 |  |  |  | 20.4 | 23.5 | 20.1 | 20.0 | 20.1 | 23.4 | 21.0 | top, guide |  |
| 37 | Lightforge Belt (16723) | 13.7 |  |  | 0.9 | 14.6 | 23.2 | 14.0 | 15.5 | 15.6 | 16.9 | 15.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defiler's Leather Girdle (20190) | 15.9 |  |  | 2.0 | 17.9 | 21.7 | 18.5 | 18.7 | 20.2 | 19.1 | 17.9 | set partner |  |
| 49 | Shadowcraft Belt (16713) | 14.9 |  |  | 2.5 | 17.4 | 21.1 | 17.1 | 17.1 | 18.8 | 19.5 | 19.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Blessed Plate Belt (250592) | 14.2 |  |  | 3.6 | 17.7 | 19.9 | 17.6 | 18.2 | 18.3 | 19.4 | 18.4 | set partner |  |
| 70 | Beaststalker's Belt (16680) | 13.7 |  |  | 2.5 | 16.2 | 19.2 | 15.9 | 16.0 | 17.1 | 17.9 | 17.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Imperial Plate Belt (12424) | 13.4 |  |  | 3.0 | 16.4 | 19.0 | 16.2 | 17.4 | 17.7 | 18.8 | 17.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 88 | Girdle of Extracted Answers (276742) | 14.7 |  |  |  | 14.7 | 17.9 | 14.4 | 16.1 | 16.6 | 17.7 | 16.6 | guide |  |
| 101 | Cadaverous Belt (14636) | 13.4 |  |  | 1.1 | 14.5 | 16.9 | 14.3 | 14.9 | 15.5 | 16.5 | 16.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 145 | Cord of Elements (16673) | 9.6 |  |  | 0.9 | 10.4 | 12.3 | 10.3 | 10.8 | 11.0 | 11.7 | 11.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Wildheart Belt (16716) | 3.6 |  |  | 2.5 | 6.1 | 7.4 | 6.0 | 7.0 | 7.3 | 7.6 | 7.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Dreadmist Belt (16702) | 3.1 |  |  | 0.9 | 3.9 | 5.3 | 3.8 | 4.8 | 5.1 | 5.4 | 5.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Magister's Belt (16685) | 2.3 |  |  | 0.9 | 3.2 | 4.1 | 3.1 | 3.7 | 3.8 | 4.1 | 3.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Belt (16696) | 1.7 |  |  | 0.9 | 2.6 | 3.2 | 2.5 | 3.0 | 3.1 | 3.3 | 3.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Glory (280901) | 41.6 |  |  | 4.6 | 46.2 | 68.0 | 44.7 | 47.2 | 49.3 | 52.5 | 50.0 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Titanic Leggings (22385) | 32.8 |  |  |  | 32.8 | 62.1 | 32.0 | 32.9 | 33.4 | 34.6 | 32.4 | top, guide |  |
| 3 | Mortal King Legguards (278486) | 56.0 |  |  |  | 56.0 | 62.0 | 54.4 | 55.0 | 60.3 | 59.9 | 55.1 | top |  |
| 4 | Legplates of Glory (273944) | 35.5 |  |  | 4.6 | 40.0 | 58.2 | 38.8 | 40.8 | 42.7 | 45.3 | 43.3 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Talusguard Legplates (278920) | 51.0 |  |  |  | 51.0 | 57.8 | 50.8 | 50.6 | 52.0 | 57.7 | 53.3 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 37.1 |  |  |  | 37.1 | 57.4 | 36.6 | 39.7 | 41.4 | 42.6 | 39.8 | top |  |
| 7 | Outrider's Chain Leggings (22673) | 33.9 |  |  |  | 33.9 | 55.9 | 33.3 | 33.2 | 37.6 | 38.1 | 36.0 | top |  |
| 8 | Legplates of Predatory Instinct (278411) | 30.8 |  |  |  | 30.8 | 54.6 | 29.3 | 32.8 | 33.0 | 36.0 | 33.9 | top |  |
| 9 | Legplates of Valor (16732) | 40.3 |  |  | 3.1 | 43.4 | 50.2 | 43.0 | 43.9 | 45.4 | 48.4 | 45.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Legguards of Heroism (226868) | 40.4 |  |  | 3.2 | 43.6 | 49.9 | 43.1 | 44.7 | 45.1 | 49.7 | 46.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Legguards of Glory (280907) | 40.6 |  |  | 3.7 | 44.3 | 49.1 | 43.5 | 43.2 | 43.4 | 49.8 | 45.6 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 12 | Leggings of the White Summit (278319) | 25.3 |  |  |  | 25.3 | 47.5 | 24.8 | 27.6 | 29.5 | 29.6 | 28.3 | top |  |
| 13 | Azerothium Legplates (279265) | 38.3 |  |  |  | 38.3 | 46.9 | 37.6 | 39.4 | 41.9 | 44.6 | 42.1 | top, guide |  |
| 14 | Cloudkeeper Legplates (14554) | 35.5 | 2.8 |  |  | 38.3 | 46.2 | 37.7 | 38.8 | 41.2 | 43.6 | 41.3 | top |  |
| 15 | Prestor's Stride (278553) | 25.7 |  |  |  | 25.7 | 45.1 | 24.4 | 25.9 | 28.6 | 30.5 | 28.9 | top |  |
| 16 | Dusksong Dungarees (278294) | 38.2 |  |  |  | 38.2 | 44.9 | 36.9 | 37.1 | 43.5 | 42.3 | 38.6 | top |  |
| 17 | Nightsaber Leggings (279488) | 24.4 |  |  |  | 24.4 | 44.3 | 23.1 | 24.9 | 28.2 | 30.0 | 29.0 | top |  |
| 18 | Greatbear Legguards (278958) | 39.6 |  |  |  | 39.6 | 42.9 | 37.7 | 37.5 | 41.1 | 43.4 | 40.0 | top |  |
| 19 | Legplates of Heroism (226859) | 33.4 |  |  | 3.2 | 36.6 | 42.9 | 36.1 | 37.0 | 38.6 | 40.9 | 38.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 20 | Legguards of Glory (273948) | 34.3 |  |  | 3.7 | 38.0 | 41.9 | 37.3 | 37.0 | 37.1 | 42.6 | 39.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 21 | Legplates of Vigilance (22328) | 24.9 |  |  |  | 24.9 | 41.4 | 23.6 | 24.8 | 24.5 | 29.8 | 26.1 | guide |  |
| 22 | Undertow Legplates (278932) | 33.9 |  |  |  | 33.9 | 40.2 | 34.7 | 34.5 | 36.1 | 35.6 | 32.6 | top |  |
| 23 | Outrider's Leather Pants (22740) | 29.0 |  |  |  | 29.0 | 38.7 | 29.1 | 29.8 | 34.4 | 34.1 | 32.2 | top |  |
| 25 | Legguards of the Chromatic Defier (12903) | 30.1 |  |  |  | 30.1 | 38.1 | 29.4 | 29.4 | 32.8 | 34.4 | 32.6 | top |  |
| 26 | Handcrafted Mastersmith Leggings (13498) | 34.8 |  |  |  | 34.8 | 36.0 | 33.2 | 34.4 | 36.4 | 37.2 | 34.2 | top, guide |  |
| 29 | Legplates of Reinforced Crystal (280024) | 29.1 |  |  |  | 29.1 | 36.2 | 29.4 | 31.5 | 33.3 | 33.7 | 31.0 | top, guide |  |
| 30 | Blademaster Leggings (12963) | 20.2 |  |  |  | 20.2 | 36.1 | 20.2 | 19.2 | 19.7 | 20.9 | 20.1 | guide |  |
| 32 | Leggings of Forgotten Duty (278248) | 31.3 |  |  |  | 31.3 | 33.9 | 30.3 | 30.0 | 31.2 | 34.8 | 31.6 | top |  |
| 36 | Lightforge Legplates (16728) | 27.6 |  |  | 0.9 | 28.5 | 33.9 | 28.0 | 29.2 | 30.4 | 32.4 | 30.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Savage Gladiator Leggings (11728) | 24.2 |  |  | 2.8 | 26.9 | 33.0 | 26.4 | 27.3 | 29.6 | 31.0 | 29.7 | set partner |  |
| 47 | Beaststalker's Pants (16678) | 23.4 |  |  | 2.5 | 25.8 | 31.4 | 25.3 | 24.6 | 27.1 | 28.4 | 27.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Bloodmail Legguards (14612) | 22.3 |  |  | 3.5 | 25.8 | 30.9 | 25.4 | 26.3 | 28.0 | 29.4 | 28.1 | set partner |  |
| 55 | Defias Enforcer's Legguards (276746) | 13.9 |  |  |  | 13.9 | 29.4 | 12.9 | 12.6 | 14.1 | 15.1 | 14.3 | unvalued: set not in the sim |  |
| 57 | Imperial Plate Leggings (12429) | 22.0 |  |  | 3.0 | 25.0 | 29.4 | 24.6 | 26.7 | 27.2 | 29.0 | 27.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Shadowcraft Pants (16709) | 18.3 |  |  | 2.5 | 20.8 | 26.3 | 20.3 | 20.3 | 23.0 | 24.0 | 23.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Blessed Plate Leggings (250591) | 17.1 |  |  | 3.6 | 20.6 | 24.8 | 20.2 | 22.7 | 23.3 | 24.9 | 23.1 | set partner |  |
| 95 | Krol'dok Warplate Legplates (287013) | 20.3 |  |  |  | 20.3 | 24.1 | 19.8 | 20.8 | 21.1 | 24.2 | 21.6 | unvalued: set not in the sim |  |
| 105 | Cadaverous Leggings (14638) | 17.9 |  |  | 1.1 | 19.0 | 22.4 | 18.7 | 19.8 | 20.7 | 22.0 | 21.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 109 | Stormshroud Pants (15057) | 16.1 |  |  | 0.5 | 16.6 | 21.5 | 18.0 | 16.7 | 18.7 | 16.7 | 15.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 149 | Magister's Leggings (16687) | 4.8 |  |  | 0.9 | 5.7 | 18.2 | 4.9 | 6.7 | 6.8 | 7.6 | 7.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Wildheart Kilt (16719) | 11.2 |  |  | 2.5 | 13.6 | 16.1 | 13.5 | 14.7 | 15.3 | 16.0 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Kilt of Elements (16668) | 8.2 |  |  | 0.9 | 9.1 | 11.2 | 8.9 | 9.9 | 9.9 | 10.8 | 9.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Dreadmist Leggings (16699) | 4.4 |  |  | 0.9 | 5.3 | 7.2 | 5.1 | 6.7 | 7.2 | 7.6 | 7.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Skirt (16694) | 3.9 |  |  | 0.9 | 4.7 | 6.3 | 4.6 | 5.8 | 6.2 | 6.6 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | The Postmaster's Trousers (13389) | 3.9 |  |  | 0.3 | 4.2 | 5.8 | 4.1 | 5.3 | 5.7 | 6.1 | 5.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (45 of 1791 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Monolith Sabatons (278439) | 28.2 |  |  |  | 28.2 | 45.1 | 27.1 | 28.1 | 28.1 | 32.8 | 29.3 | top |  |
| 2 | Sabatons of Glory (280906) | 36.0 |  |  | 3.7 | 39.7 | 42.2 | 38.1 | 39.0 | 40.5 | 43.6 | 39.5 | top, guide: Battleplate of Glory: 3 piece bonus not modelled |  |
| 3 | Battleboots of Heroism (226857) | 23.5 |  |  | 3.2 | 26.7 | 43.3 | 25.7 | 28.4 | 28.8 | 31.0 | 29.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Greaves of Glory (280900) | 30.6 |  |  | 4.6 | 35.2 | 41.6 | 35.5 | 36.9 | 38.5 | 38.7 | 36.2 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 5 | Boots of Emerald Lightning (278444) | 20.9 |  |  |  | 20.9 | 40.8 | 19.5 | 20.4 | 22.3 | 24.1 | 23.0 | top |  |
| 6 | Ashleaf Treads (278409) | 20.6 |  |  |  | 20.6 | 39.0 | 19.4 | 21.2 | 21.6 | 24.7 | 23.2 | top |  |
| 7 | Sabatons of Heroism (226871) | 22.3 |  |  | 3.2 | 25.5 | 38.9 | 24.6 | 27.4 | 27.9 | 30.6 | 28.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Earthshaker Sabatons (278961) | 35.6 |  |  |  | 35.6 | 36.2 | 33.5 | 35.4 | 38.0 | 38.3 | 35.0 | top |  |
| 9 | Sabatons of Glory (273951) | 30.9 |  |  | 3.7 | 34.6 | 36.7 | 33.2 | 34.1 | 35.5 | 38.0 | 34.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 10 | Greaves of Glory (273947) | 26.9 |  |  | 4.6 | 31.5 | 37.1 | 31.9 | 32.9 | 34.4 | 34.3 | 32.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 11 | Bloodmail Boots (14616) | 16.1 |  |  | 3.5 | 19.6 | 35.1 | 18.7 | 19.9 | 20.6 | 22.1 | 21.3 | top |  |
| 12 | Rootbreaker Boots (278214) | 28.7 |  |  |  | 28.7 | 34.4 | 28.1 | 28.9 | 30.5 | 32.4 | 30.5 | top |  |
| 13 | Grovewalker Treads (278211) | 18.4 |  |  |  | 18.4 | 34.0 | 17.4 | 16.7 | 18.3 | 19.5 | 19.1 | top |  |
| 14 | Summitrider Footpads (278274) | 8.4 |  |  |  | 8.4 | 33.9 | 6.9 | 9.9 | 10.0 | 11.4 | 11.1 | top |  |
| 15 | Pulsewalker Boots (278919) | 25.2 |  |  |  | 25.2 | 32.9 | 25.4 | 25.0 | 28.7 | 28.3 | 26.4 | top |  |
| 16 | Direclaw Greaves (278459) | 27.4 |  |  |  | 27.4 | 32.1 | 27.9 | 27.7 | 28.8 | 28.8 | 26.5 | top |  |
| 17 | Stillwater Striders (278930) | 24.0 |  |  |  | 24.0 | 31.9 | 24.2 | 23.9 | 27.9 | 27.2 | 25.8 | top |  |
| 18 | Windreaver Greaves (13967) | 16.1 |  |  |  | 16.1 | 31.9 | 15.1 | 14.8 | 16.2 | 17.6 | 16.8 | top, guide |  |
| 19 | Defiler's Plate Greaves (20208) | 23.9 |  |  | 2.0 | 25.9 | 31.0 | 25.5 | 26.2 | 27.6 | 29.3 | 27.7 | top |  |
| 20 | Foreststalker Treads (278480) | 22.1 |  |  |  | 22.1 | 29.6 | 22.3 | 22.6 | 26.3 | 25.6 | 24.1 | top |  |
| 21 | Boots of Valor (16734) | 20.2 |  |  | 3.1 | 23.2 | 27.9 | 22.8 | 24.5 | 25.5 | 27.4 | 25.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Defiler's Lamellar Greaves (20181) | 23.1 |  |  |  | 23.1 | 27.7 | 22.7 | 23.1 | 24.4 | 26.0 | 24.4 | top |  |
| 23 | Drudge Boots (21532) | 22.4 |  |  |  | 22.4 | 27.6 | 21.8 | 22.5 | 24.7 | 25.6 | 24.8 | top |  |
| 24 | Ribsteel Footguards (13259) | 22.2 |  |  |  | 22.2 | 27.5 | 21.7 | 23.3 | 24.8 | 26.4 | 24.8 | top, guide |  |
| 25 | Grimy Metal Boots (18521) | 23.6 |  |  |  | 23.6 | 27.3 | 23.3 | 23.8 | 23.7 | 26.4 | 24.7 | top, guide |  |
| 26 | Battlechaser's Greaves (12555) | 22.5 |  |  |  | 22.5 | 27.1 | 22.1 | 22.3 | 23.7 | 25.2 | 23.8 | top |  |
| 27 | Furbolg Berserker's Boots (287033) | 26.7 |  |  |  | 26.7 | 25.8 | 25.2 | 25.3 | 26.8 | 27.0 | 24.5 | top, guide |  |
| 28 | Sapphiron's Scale Boots (13070) | 22.1 |  |  |  | 22.1 | 26.8 | 21.7 | 22.7 | 24.0 | 25.6 | 24.0 | top, guide |  |
| 30 | Savage Gladiator Greaves (11731) | 18.9 |  |  | 2.8 | 21.6 | 26.3 | 21.2 | 21.7 | 23.5 | 24.6 | 23.6 | set partner |  |
| 31 | Shadowcraft Boots (16711) | 14.9 |  |  | 2.5 | 17.4 | 25.4 | 16.8 | 16.7 | 18.8 | 19.7 | 19.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Depleted Thorium Sabatons (279263) | 20.7 |  |  |  | 20.7 | 25.3 | 20.3 | 22.8 | 23.4 | 25.2 | 23.4 | top |  |
| 36 | Beaststalker's Boots (16675) | 17.2 |  |  | 2.5 | 19.7 | 24.4 | 19.2 | 19.1 | 21.3 | 22.3 | 21.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Imperial Plate Boots (12426) | 16.1 |  |  | 3.0 | 19.1 | 22.2 | 18.8 | 20.3 | 20.6 | 21.9 | 20.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Defiler's Leather Boots (20186) | 15.8 |  |  | 2.0 | 17.8 | 22.1 | 17.4 | 18.3 | 20.0 | 20.9 | 20.1 | set partner |  |
| 55 | Lightforge Boots (16725) | 17.1 |  |  | 0.9 | 18.0 | 21.8 | 17.6 | 19.7 | 20.3 | 21.7 | 20.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Blessed Plate Boots (250587) | 14.2 |  |  | 3.6 | 17.8 | 20.2 | 17.6 | 18.5 | 18.7 | 19.8 | 18.6 | set partner |  |
| 125 | Cadaverous Walkers (14641) | 11.6 |  |  | 1.1 | 12.7 | 15.7 | 12.4 | 14.3 | 15.1 | 15.9 | 15.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 157 | Defias Enforcer's Prowlers (287021) | 10.4 |  |  |  | 10.4 | 13.0 | 10.3 | 11.6 | 12.4 | 12.9 | 12.4 | unvalued: set not in the sim |  |
| 160 | Boots of Elements (16670) | 9.4 |  |  | 0.9 | 10.3 | 12.4 | 10.1 | 9.9 | 10.6 | 11.3 | 10.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Wildheart Boots (16715) | 4.3 |  |  | 2.5 | 6.7 | 8.3 | 6.6 | 7.7 | 8.0 | 8.5 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dreadmist Sandals (16704) | 4.5 |  |  | 0.9 | 5.3 | 7.4 | 5.1 | 6.9 | 7.4 | 7.8 | 7.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | The Postmaster's Treads (13391) | 3.9 |  |  | 0.3 | 4.3 | 6.0 | 4.1 | 5.5 | 6.0 | 6.4 | 6.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 224 | Devout Sandals (16691) | 2.9 |  |  | 0.9 | 3.8 | 5.0 | 3.7 | 4.6 | 4.9 | 5.2 | 4.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Magister's Boots (16682) | 2.5 |  |  | 0.9 | 3.4 | 4.4 | 3.3 | 4.1 | 4.3 | 4.5 | 4.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 231 | Stormcloth Boots (10039) | 2.8 |  |  |  | 2.8 | 4.1 | 2.7 | 3.8 | 4.1 | 4.4 | 4.1 | unvalued: set not in the sim |  |

## finger (40 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 15.9 |  |  |  | 15.9 | 37.7 | 14.7 | 14.4 | 15.3 | 16.5 | 16.6 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 10.6 |  |  |  | 10.6 | 32.0 | 9.3 | 10.6 | 11.8 | 12.9 | 12.9 | top |  |
| 3 | Basaltus' Seal (278269) | 23.8 |  |  |  | 23.8 | 26.9 | 23.8 | 23.9 | 24.3 | 27.1 | 25.5 | top, current | yes |
| 4 | Ring of Last Light (278311) | 13.1 |  |  |  | 13.1 | 26.3 | 13.2 | 14.0 | 15.3 | 14.4 | 13.8 | top |  |
| 5 | Don Julio's Band (19325) | 10.5 |  |  |  | 10.5 | 26.0 | 10.5 | 11.5 | 12.8 | 11.8 | 11.2 | top, guide |  |
| 6 | Warden's Signet of Ferocity (275981) | 10.4 |  |  |  | 10.4 | 24.7 | 9.6 | 11.3 | 11.8 | 12.6 | 12.5 | top |  |
| 7 | Cutthroat's Signet (272408) | 9.6 |  |  |  | 9.6 | 24.5 | 8.7 | 9.2 | 10.4 | 11.2 | 11.2 | top, guide |  |
| 8 | The Uncertain Circle (278945) | 21.4 |  |  |  | 21.4 | 22.9 | 19.8 | 19.6 | 23.3 | 22.8 | 21.4 | top |  |
| 9 | Band of the Better Half (284716) | 22.0 |  |  |  | 22.0 | 20.3 | 20.4 | 20.8 | 23.2 | 22.3 | 20.8 | top |  |
| 10 | Watcher's Signet of Ferocity (275976) | 9.1 |  |  |  | 9.1 | 23.0 | 8.3 | 9.9 | 10.3 | 11.0 | 11.0 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 7.6 |  |  |  | 7.6 | 21.2 | 6.8 | 8.2 | 8.5 | 9.2 | 9.2 | top |  |
| 12 | Ring of Root and Star (278506) | 19.1 |  |  |  | 19.1 | 17.9 | 17.5 | 18.0 | 20.2 | 20.2 | 18.2 | top |  |
| 13 | Initiate's Signet of Ferocity (275968) | 6.7 |  |  |  | 6.7 | 20.1 | 5.9 | 7.3 | 7.5 | 8.1 | 8.2 | top |  |
| 14 | Tarnished Elven Ring (18500) | 6.0 |  |  |  | 6.0 | 19.8 | 5.2 | 5.3 | 5.9 | 6.2 | 6.4 | top |  |
| 15 | Warden's Signet of Vigilance (275984) | 17.9 |  |  |  | 17.9 | 17.1 | 16.3 | 16.7 | 18.7 | 19.6 | 17.2 | top, guide |  |
| 16 | Band of the Bound Wyrm (278395) | 2.9 |  |  |  | 2.9 | 19.5 | 1.9 | 3.5 | 3.4 | 4.1 | 4.2 | top |  |
| 17 | Signet of Darkhallow (278981) | 3.5 |  |  |  | 3.5 | 19.4 | 2.7 | 4.1 | 3.9 | 4.7 | 4.7 | top |  |
| 18 | Blackstone Ring (17713) | 5.9 |  |  |  | 5.9 | 18.9 | 5.2 | 6.1 | 6.2 | 6.8 | 6.9 | top, guide |  |
| 19 | Watcher's Signet of Vigilance (275980) | 17.3 |  |  |  | 17.3 | 16.2 | 15.8 | 15.9 | 17.7 | 18.6 | 16.2 | top |  |
| 20 | Venomvessel Ring (280015) | 3.2 |  |  |  | 3.2 | 17.8 | 2.4 | 4.1 | 4.2 | 4.8 | 4.9 | top, guide |  |
| 21 | Tracker's Signet of Vigilance (275975) | 16.4 |  |  |  | 16.4 | 15.0 | 14.9 | 15.0 | 16.8 | 17.4 | 15.2 | top |  |
| 22 | Nordrassil's Ward (279518) | 12.9 |  |  |  | 12.9 | 15.4 | 12.6 | 13.0 | 13.4 | 15.7 | 14.2 | top |  |
| 23 | Initiate's Signet of Vigilance (275971) | 15.1 |  |  |  | 15.1 | 13.3 | 13.6 | 13.5 | 15.2 | 15.6 | 13.5 | top |  |
| 24 | Rune Band of Wizardry (22339) | 2.3 |  |  |  | 2.3 | 15.5 | 1.6 | 2.9 | 2.9 | 3.2 | 3.4 | guide |  |
| 25 | Legionnaire's Band (19510) | 12.5 |  |  |  | 12.5 | 15.3 | 12.3 | 12.1 | 13.5 | 13.9 | 13.7 | top |  |
| 26 | Myrmidon's Signet (2246) | 11.7 |  |  |  | 11.7 | 15.0 | 11.5 | 12.5 | 13.8 | 14.3 | 14.1 | top, guide |  |
| 27 | Ring of Violet Diamonds (278921) | 15.0 |  |  |  | 15.0 | 12.4 | 13.7 | 13.3 | 15.0 | 14.0 | 12.8 | top |  |
| 28 | Loop of Lingering Echoes (278433) | 12.1 |  |  |  | 12.1 | 14.6 | 12.8 | 12.0 | 13.4 | 11.8 | 11.1 | top |  |
| 29 | Signet of the Soulless Rider (284102) | 6.8 |  |  | 0.4 | 7.2 | 13.7 | 6.9 | 6.9 | 6.9 | 7.3 | 7.4 | set partner |  |
| 30 | Magma Forged Band (22255) | 10.5 |  |  |  | 10.5 | 13.2 | 10.3 | 10.1 | 11.5 | 11.9 | 11.7 | top |  |
| 31 | Nighthunt Signet (278547) | 10.5 |  |  |  | 10.5 | 13.2 | 10.3 | 10.5 | 11.8 | 12.2 | 12.0 | top |  |
| 34 | Drakeclaw Band of the Tiger (10795, suffix 694) | 11.2 |  |  |  | 11.2 | 12.8 | 11.0 | 9.6 | 10.4 | 11.5 | 10.9 | top |  |
| 36 | Opal Ring of the Tiger (11980, suffix 699) | 10.5 |  |  |  | 10.5 | 12.4 | 10.4 | 9.4 | 10.5 | 10.8 | 10.7 | top |  |
| 39 | Painweaver Band (13098) | 9.0 |  |  |  | 9.0 | 12.1 | 9.6 | 9.9 | 11.5 | 10.0 | 9.2 | guide |  |
| 40 | Sawyer Family Seal (276333) | 10.1 |  |  |  | 10.1 | 11.8 | 10.1 | 10.8 | 11.2 | 12.0 | 11.5 | top |  |
| 43 | Ezra's Seal of Authenticity (276396) | 9.6 |  |  |  | 9.6 | 11.4 | 9.5 | 9.6 | 9.9 | 11.4 | 10.9 | guide |  |
| 50 | Band of the Ogre King (18522) | 8.8 |  |  |  | 8.8 | 10.7 | 8.7 | 9.6 | 10.2 | 10.6 | 10.5 | guide |  |
| 51 | Band of Flesh (13373) | 8.1 |  |  |  | 8.1 | 10.6 | 7.9 | 9.2 | 10.1 | 10.5 | 10.2 | guide |  |
| 135 | The Postmaster's Seal (13392) | 1.2 |  |  | 0.3 | 1.5 | 2.2 | 1.4 | 2.0 | 2.2 | 2.3 | 2.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Royal Seal of Eldre'Thalas (18466) | 18.6 |  |  |  | 18.6 | 19.8 | 18.7 | 18.4 | 18.3 | 19.7 | 18.9 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | top |  |
| 3 | Prism of Duality (278304) | 1.2 | 0.6 |  |  | 1.9 | 16.4 | 1.1 | 1.8 | 1.4 | 2.0 | 2.2 | top |  |
| 4 | Cannonball Runner (13382) | 0.5 | 9.7 |  |  | 10.2 | 16.3 | 9.9 | 10.2 | 10.0 | 10.2 | 10.3 | top, guide |  |
| 5 | Vigilance Charm (18370) | 4.5 | 10.2 |  |  | 14.7 | 15.0 | 14.7 | 14.5 | 14.6 | 14.7 | 14.7 | top |  |
| 6 | Left Tusk of Umbrinoth (278990) | 1.1 |  |  |  | 1.1 | 14.4 | 0.4 | 1.0 | 0.7 | 1.2 | 1.4 | top |  |
| 7 | Blackhand's Breadth (13965) | 5.0 | 6.5 |  |  | 11.5 | 13.5 | 12.2 | 11.8 | 12.9 | 11.2 | 10.6 | top, current | yes |
| 8 | Smolderweb's Eye (13213) | 1.3 |  |  |  | 1.3 | 13.3 | 0.6 | 1.1 | 0.8 | 1.2 | 1.4 | top, guide |  |
| 9 | Rune of the Guard Captain (19120) | 3.3 |  |  |  | 3.3 | 12.0 | 2.9 | 3.1 | 3.0 | 3.4 | 3.5 | top, guide |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 11.3 |  |  | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | top, guide |  |
| 11 | Right Tusk of Umbrinoth (280573) | 11.0 |  |  |  | 11.0 | 7.8 | 9.6 | 9.4 | 11.2 | 10.0 | 8.7 | top |  |
| 12 | The Hanging Thread (278939) | 8.3 |  |  |  | 8.3 | 10.9 | 8.2 | 9.1 | 10.1 | 10.8 | 9.8 | top |  |
| 13 | Arena Grand Master (19024) | 3.3 | 7.2 |  |  | 10.5 | 10.9 | 10.5 | 9.9 | 9.6 | 10.7 | 10.8 | top, guide |  |
| 14 | Behemoth Bones (280065) | 6.3 | 3.5 |  |  | 9.8 | 10.3 | 9.8 | 9.5 | 9.8 | 9.8 | 9.8 | top, guide |  |
| 15 | Defiler's Talisman (20072) | 2.3 | 5.6 |  |  | 7.9 | 9.3 | 7.8 | 9.0 | 9.4 | 9.6 | 9.5 | top |  |
| 16 | The Lion Horn of Stormwind (14557) | 4.2 | 4.9 |  |  | 9.1 | 9.1 | 9.1 | 7.8 | 7.5 | 9.2 | 8.2 | top, guide |  |
| 17 | Seed of Eternity (278208) | 7.2 | 0.2 |  |  | 7.3 | 8.4 | 7.1 | 6.5 | 6.5 | 8.8 | 7.4 | top |  |
| 18 | Heart of Wyrmthalak (22321) | -0.0 | 8.5 |  |  | 8.4 | 8.6 | 8.4 | 8.5 | 8.6 | 8.5 | 8.2 | top, guide |  |
| 19 | Onyxia Blood Talisman (18406) | 8.1 |  |  |  | 8.1 | 7.5 | 7.9 | 5.8 | 5.6 | 8.5 | 6.8 | top |  |
| 20 | Darkmoon Card: Heroism (19287) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | top |  |
| 21 | Adaptive Combat Assistant (272437) | 11.0 | -3.1 |  |  | 7.9 | 4.8 | 6.5 | 6.4 | 8.1 | 6.9 | 5.6 | top, guide |  |
| 22 | Defiler's Talisman (21115) | 1.9 | 4.7 |  |  | 6.6 | 7.8 | 6.6 | 7.5 | 7.9 | 8.0 | 7.9 | top |  |
| 23 | Frostwolf Insignia Rank 6 (17909) | 6.6 |  |  |  | 6.6 | 7.5 | 6.6 | 5.4 | 4.9 | 7.0 | 7.1 | top, unvalued: unmodelled use |  |
| 24 | Lucky Shovelnose Tuft (280060) | 4.9 | 2.0 |  |  | 7.0 | 7.3 | 7.0 | 6.7 | 6.8 | 7.0 | 7.0 | top |  |
| 26 | Defender's Grip Stabilizer (272440) | 6.8 | -0.3 |  |  | 6.5 | 6.5 | 6.4 | 4.3 | 3.9 | 6.6 | 4.9 | guide |  |
| 27 | Bolt's Charged Eyeball (280032) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top |  |
| 28 | Hand of Justice (11815) | 2.2 | 3.6 |  |  | 5.9 | 6.0 | 5.9 | 5.7 | 5.8 | 5.8 | 5.8 | guide |  |
| 29 | Counterattack Lodestone (18537) | 5.6 |  |  |  | 5.6 | 6.0 | 5.6 | 5.3 | 5.5 | 5.6 | 5.5 | guide |  |
| 30 | Ankh of Life (1713) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | top |  |
| 31 | Scalding Flamehoof (280074) | 4.6 |  |  |  | 4.6 | 5.7 | 4.5 | 4.5 | 5.1 | 5.3 | 5.2 | guide |  |
| 37 | Mark of Tyranny (13966) | 3.3 | 0.8 |  |  | 4.0 | 4.5 | 4.1 | 3.4 | 3.2 | 4.2 | 4.3 | guide |  |
| 43 | Smotts' Compass (4130) | 3.3 |  |  |  | 3.3 | 3.7 | 3.3 | 2.7 | 2.5 | 3.5 | 3.6 | guide |  |
| 44 | Frostwolf Insignia Rank 3 (17906) | 3.3 |  |  |  | 3.3 | 3.7 | 3.3 | 2.7 | 2.5 | 3.5 | 3.6 | unvalued: unmodelled use |  |
| 45 | Frostwolf Insignia Rank 4 (17907) | 3.3 |  |  |  | 3.3 | 3.7 | 3.3 | 2.7 | 2.5 | 3.5 | 3.6 | unvalued: unmodelled use |  |
| 46 | Frostwolf Insignia Rank 5 (17908) | 3.3 |  |  |  | 3.3 | 3.7 | 3.3 | 2.7 | 2.5 | 3.5 | 3.6 | unvalued: unmodelled use |  |
| 56 | Force of Will (11810) | 2.1 | 0.5 |  |  | 2.6 | 2.6 | 2.5 | 1.9 | 1.7 | 2.6 | 2.1 | guide |  |
| 57 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 2.6 | 1.1 | 1.3 | 1.9 | 2.6 | 1.5 | unvalued: unmodelled use |  |
| 73 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.3 | 0.5 | 0.4 | 0.4 | 0.2 | 0.3 | unvalued: unmodelled use |  |
| 78 | Hyper-Radiant Flame Reflector (18638) | -0.0 |  |  |  | -0.0 | 0.2 | -0.0 | 0.1 | 0.2 | 0.0 | -0.3 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (41 of 763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amalgamation Splitter (280207) | 8.8 | 18.7 |  |  | 27.5 | 30.4 | 27.2 | 27.2 | 28.8 | 29.2 | 29.0 | top, current | yes |
| 2 | Yjn'raathma, Sword of the Still Wind (278224) | 5.8 | 9.8 | -0.5 |  | 15.1 | 30.0 | 14.2 | 15.0 | 15.5 | 16.2 | 16.3 | top |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 2.9 | 4.6 | 5.3 |  | 12.8 | 29.4 | 11.8 | 13.4 | 13.3 | 14.0 | 14.1 | top |  |
| 4 | Ironfoe (11684) | 0.0 | 45.6 | -20.6 |  | 25.0 | 25.0 | 25.0 | 25.0 | 25.0 | 25.0 | 25.0 | top, guide |  |
| 5 | Stormwraith's Talon (278220) | 18.6 |  | -1.0 |  | 17.6 | 17.5 | 16.4 | 16.7 | 19.9 | 18.2 | 16.4 | top |  |
| 6 | Greenhammer (279261) | 7.3 |  | -7.6 |  | -0.2 | 14.3 | -1.1 | 0.1 | 1.0 | 1.7 | 1.7 | top, guide |  |
| 7 | Quel'Serrar (18348) | 2.5 | 10.7 | -1.5 |  | 11.7 | 13.1 | 11.6 | 12.8 | 13.3 | 13.5 | 13.3 | top, guide |  |
| 8 | Deathbringer (17068) | 0.0 | 12.6 | 0.3 |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | top |  |
| 9 | Eskhandar's Right Claw (18203) | 0.0 | 8.9 | 2.3 | 1.4 | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | top |  |
| 10 | Edge of Obsession (278670) | 8.2 |  | 1.4 |  | 9.5 | 12.1 | 9.3 | 9.0 | 10.5 | 10.8 | 10.6 | top |  |
| 11 | Deceit (228162) | 5.0 |  | 4.5 |  | 9.6 | 11.0 | 9.5 | 9.7 | 9.8 | 11.0 | 11.0 | top |  |
| 12 | Ironwood Blade (279259) | 6.9 |  | -9.9 |  | -3.0 | 10.7 | -3.8 | -2.2 | -2.0 | -1.2 | -1.2 | top, guide |  |
| 13 | Iceblade Hacker (13952) | 0.0 | 72.7 | -62.3 |  | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | top, guide |  |
| 14 | Sacred Glade Talwar (278447) | 10.0 |  | -1.8 |  | 8.2 | 10.3 | 8.0 | 7.7 | 8.8 | 9.2 | 9.0 | top |  |
| 15 | Deepscar Knucklebreaker (278555) | 6.8 |  | 0.9 |  | 7.8 | 9.6 | 8.1 | 8.2 | 9.1 | 8.3 | 7.9 | top |  |
| 16 | Teebu's Blazing Longsword (1728) | 0.0 | 14.9 | -7.7 |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | top |  |
| 17 | Dreadmire Hatchet (278227) | 6.7 |  | -1.2 |  | 5.6 | 6.8 | 5.5 | 5.9 | 6.3 | 6.6 | 6.5 | top |  |
| 18 | Beastbreaker (278222) | 4.7 |  | 0.2 |  | 4.9 | 5.9 | 4.8 | 5.3 | 5.7 | 5.8 | 5.7 | top |  |
| 19 | Vis'kag the Bloodletter (17075) | 0.0 | 3.3 | 2.4 |  | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | top |  |
| 20 | Felstriker (12590) | 0.0 | 12.2 | -7.4 |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top, guide |  |
| 21 | Alcor's Sunrazor (14555) | -0.0 | 4.4 | -0.9 |  | 3.5 | 3.6 | 3.5 | 3.6 | 3.6 | 3.5 | 3.4 | top |  |
| 22 | Riftbite (278665) | 0.0 |  | 2.9 |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top |  |
| 27 | Thrash Blade (17705) | 0.0 | 31.4 | -33.0 |  | -1.6 | -1.6 | -1.6 | -1.6 | -1.6 | -1.6 | -1.6 | guide |  |
| 40 | Scaleguard Scimitar (280022) | 11.3 |  | -19.8 |  | -8.5 | -6.8 | -8.5 | -8.0 | -7.6 | -6.8 | -7.3 | guide |  |
| 42 | Talon of Tor'Rel (280012) | 3.9 |  | -11.9 |  | -8.0 | -7.2 | -8.0 | -7.7 | -7.4 | -7.3 | -7.4 | guide |  |
| 49 | Mirah's Song (15806) | 8.6 |  | -19.3 |  | -10.7 | -9.2 | -10.8 | -11.6 | -10.7 | -10.4 | -10.5 | guide |  |
| 59 | Cinderedge Crescent (280029) | 7.0 |  | -20.8 |  | -13.7 | -11.4 | -13.5 | -12.9 | -11.8 | -12.5 | -12.9 | guide |  |
| 63 | Krol Blade (2244) | 9.1 |  | -24.0 |  | -14.9 | -12.0 | -14.2 | -14.3 | -12.9 | -14.4 | -15.1 | guide |  |
| 66 | Blade of Senseless Slaughter (284101) | 7.9 |  | -22.5 | 0.4 | -14.1 | -12.6 | -14.2 | -14.2 | -13.6 | -13.3 | -13.4 | set partner |  |
| 80 | Dal'Rend's Sacred Charge (12940) | 6.8 |  | -23.8 |  | -17.0 | -14.8 | -16.3 | -16.7 | -15.6 | -17.2 | -17.8 | guide |  |
| 84 | Silent Fang (13953) | 0.0 |  | -15.3 |  | -15.3 | -15.3 | -15.3 | -15.3 | -15.3 | -15.3 | -15.3 | unvalued: unmodelled chance on hit |  |
| 95 | Julie's Dagger (6660) | 0.0 |  | -16.5 |  | -16.5 | -16.5 | -16.5 | -16.5 | -16.5 | -16.5 | -16.5 | unvalued: unmodelled chance on hit |  |
| 116 | Hurd Smasher (13198) | 0.0 |  | -19.2 |  | -19.2 | -19.2 | -19.2 | -19.2 | -19.2 | -19.2 | -19.2 | unvalued: unmodelled chance on hit |  |
| 132 | Fist of Stone (17733) | 2.1 |  | -25.3 |  | -23.2 | -22.0 | -23.3 | -22.2 | -21.8 | -21.7 | -21.8 | unvalued: unmodelled chance on hit |  |
| 142 | Enchanted Azsharite Felbane Dagger (10697) | 3.4 |  | -26.3 |  | -23.0 | -22.7 | -23.0 | -23.1 | -23.0 | -23.0 | -23.0 | unvalued: unmodelled use |  |
| 163 | Fist of Stone (17943) | 0.8 |  | -27.2 |  | -26.4 | -26.2 | -26.4 | -26.3 | -26.3 | -26.2 | -26.4 | unvalued: unmodelled chance on hit |  |
| 172 | Serenity (12781) | 0.0 |  | -27.1 |  | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | -27.1 | unvalued: unmodelled chance on hit |  |
| 180 | Demonfork (12621) | 0.0 |  | -28.6 |  | -28.6 | -28.6 | -28.6 | -28.6 | -28.6 | -28.6 | -28.6 | unvalued: unmodelled chance on hit |  |
| 199 | Fist of the Damned (10804) | 1.1 |  | -33.2 |  | -32.1 | -32.1 | -32.1 | -32.4 | -32.5 | -32.1 | -32.4 | unvalued: unmodelled chance on hit |  |
| 211 | Jang'thraze the Protector (9380) | 0.0 |  | -35.7 |  | -35.7 | -35.7 | -35.7 | -35.7 | -35.7 | -35.7 | -35.7 | unvalued: unmodelled use, chance on hit |  |
| 212 | Jang'thraze the Protector (11086) | 0.0 |  | -35.7 |  | -35.7 | -35.7 | -35.7 | -35.7 | -35.7 | -35.7 | -35.7 | unvalued: unmodelled use, chance on hit |  |

## offhand (26 of 1097 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 86.2 |  |  |  | 86.2 | 111.0 | 84.4 | 89.5 | 88.4 | 98.0 | 88.4 | top, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 89.7 |  |  |  | 89.7 | 102.7 | 88.5 | 91.9 | 90.9 | 101.8 | 91.0 | top |  |
| 3 | The Immovable Object (19321) | 89.2 |  |  |  | 89.2 | 102.0 | 88.4 | 92.5 | 91.9 | 101.2 | 92.0 | top, guide |  |
| 4 | Evergreen Shield (279262) | 85.1 |  |  |  | 85.1 | 99.6 | 84.7 | 89.0 | 89.6 | 96.5 | 86.8 | top, guide |  |
| 5 | Barrow Bastion (278992) | 86.8 |  |  |  | 86.8 | 99.4 | 85.6 | 88.6 | 87.6 | 98.3 | 88.6 | top |  |
| 6 | Intricately Runed Shield (18696) | 82.2 |  |  |  | 82.2 | 93.5 | 81.5 | 84.8 | 84.1 | 92.6 | 84.1 | top, guide |  |
| 7 | Barrier Shield (18499) | 80.6 |  |  |  | 80.6 | 91.2 | 80.2 | 81.2 | 82.4 | 90.9 | 82.3 | top, guide |  |
| 8 | Petrified Bark Shield (18352) | 80.4 |  |  |  | 80.4 | 90.6 | 79.8 | 82.2 | 81.2 | 89.4 | 81.2 | top |  |
| 9 | Observer's Shield (18485) | 68.0 |  |  |  | 68.0 | 90.0 | 66.5 | 70.4 | 69.5 | 77.1 | 69.6 | top, guide |  |
| 10 | Bloodfur Bulwark (280063) | 75.8 |  |  |  | 75.8 | 86.8 | 75.4 | 77.2 | 78.9 | 86.9 | 78.6 | top, guide |  |
| 11 | Avalanchion's Stony Hide (18673) | 75.2 |  |  |  | 75.2 | 86.6 | 74.4 | 78.5 | 78.1 | 86.0 | 78.0 | top, guide |  |
| 12 | Dreadguard's Protector (18756) | 75.9 |  |  |  | 75.9 | 86.4 | 75.1 | 77.9 | 77.3 | 84.9 | 77.1 | top, guide |  |
| 13 | Raptorscale Bulwark (280014) | 76.4 |  |  |  | 76.4 | 85.5 | 75.5 | 77.3 | 76.3 | 84.6 | 76.7 | top |  |
| 14 | Fatebound Buckler (279831) | 74.3 |  |  |  | 74.3 | 85.2 | 73.6 | 76.3 | 76.3 | 83.6 | 76.2 | top |  |
| 15 | Draconian Deflector (12602) | 74.7 |  |  |  | 74.7 | 85.0 | 73.8 | 75.7 | 74.6 | 84.1 | 74.8 | top, guide |  |
| 16 | Triumphant Shield of the Tiger (15687, suffix 699) | 73.7 |  |  |  | 73.7 | 84.4 | 72.9 | 74.5 | 74.7 | 81.8 | 74.5 | top |  |
| 17 | Masterwork Shield of the Tiger (10271, suffix 698) | 73.2 |  |  |  | 73.2 | 83.7 | 72.4 | 74.1 | 74.2 | 81.3 | 74.0 | top |  |
| 17 | Masterwork Shield of the Tiger (10271, suffix 697) | 73.3 |  |  |  | 73.3 | 83.9 | 72.5 | 74.1 | 74.3 | 81.4 | 74.1 | top |  |
| 18 | Hyperion Shield of the Tiger (10367, suffix 697) | 73.3 |  |  |  | 73.3 | 83.9 | 72.5 | 74.1 | 74.3 | 81.4 | 74.1 | top |  |
| 18 | Hyperion Shield of the Tiger (10367, suffix 698) | 73.2 |  |  |  | 73.2 | 83.7 | 72.4 | 74.1 | 74.2 | 81.3 | 74.0 | top |  |
| 19 | Exalted Shield of the Tiger (14982, suffix 698) | 73.2 |  |  |  | 73.2 | 83.7 | 72.4 | 74.1 | 74.2 | 81.3 | 74.0 | top |  |
| 19 | Exalted Shield of the Tiger (14982, suffix 697) | 73.3 |  |  |  | 73.3 | 83.9 | 72.5 | 74.1 | 74.3 | 81.4 | 74.1 | top |  |
| 20 | Darrowshire Strongguard (14002) | 72.8 |  |  |  | 72.8 | 82.9 | 71.8 | 74.5 | 73.6 | 82.0 | 73.5 | top |  |
| 21 | Mercurial Guard of the Tiger (10158, suffix 697) | 72.1 |  |  |  | 72.1 | 82.6 | 71.3 | 72.9 | 73.1 | 80.1 | 72.8 | top |  |
| 24 | Sacred Protector (16998) | 69.8 |  |  |  | 69.8 | 80.7 | 68.8 | 73.0 | 72.6 | 80.0 | 72.2 | top |  |
| 47 | Blackskull Shield (1169) | 67.8 |  |  |  | 67.8 | 73.6 | 65.8 | 68.6 | 69.5 | 74.7 | 66.7 | guide |  |

## ranged (30 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 4.9 |  |  |  | 4.9 | 19.0 | 4.1 | 5.2 | 5.2 | 5.8 | 5.9 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 4.3 |  |  |  | 4.3 | 18.6 | 3.5 | 4.8 | 4.8 | 5.4 | 5.5 | top |  |
| 3 | Satyr's Bow (18323) | 1.8 |  |  |  | 1.8 | 13.9 | 1.1 | 1.7 | 1.4 | 1.8 | 2.0 | top, guide |  |
| 4 | Blackcrow (12651) | 2.4 |  |  |  | 2.4 | 13.7 | 1.8 | 2.1 | 2.2 | 2.6 | 2.7 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 4.1 |  |  |  | 4.1 | 10.9 | 3.7 | 4.3 | 4.5 | 4.8 | 4.8 | top, guide |  |
| 6 | Bloodseeker (19107) | 7.1 |  |  |  | 7.1 | 8.4 | 7.0 | 6.4 | 7.1 | 7.4 | 7.3 | top, guide |  |
| 7 | Precisely Calibrated Boomstick (2100) | 6.0 |  |  |  | 6.0 | 8.0 | 6.3 | 5.6 | 6.8 | 6.1 | 5.7 | top, guide |  |
| 8 | Eaglehorn Long Bow (13023) | 5.8 |  |  |  | 5.8 | 7.6 | 5.6 | 5.4 | 6.5 | 6.7 | 6.5 | top |  |
| 9 | Dragonslayer's Javelin (228165) | 5.5 |  |  |  | 5.5 | 7.1 | 5.8 | 5.9 | 6.7 | 5.9 | 5.6 | top |  |
| 10 | Ancient Bone Bow (18680) | 5.5 |  |  |  | 5.5 | 7.1 | 5.4 | 4.7 | 5.7 | 5.9 | 5.8 | top |  |
| 11 | Assassin's Throwing Axe (21135) | 5.5 |  |  |  | 5.5 | 7.1 | 5.4 | 4.7 | 5.7 | 5.9 | 5.8 | top |  |
| 12 | Escape Plan (287026) | 5.5 |  |  |  | 5.5 | 7.1 | 5.4 | 4.7 | 5.7 | 5.9 | 5.8 | top |  |
| 13 | Heartseeking Crossbow (13040) | 5.3 |  |  |  | 5.3 | 7.0 | 5.1 | 5.0 | 5.9 | 6.1 | 6.0 | top |  |
| 14 | Starlight Throwing Knives (278540) | 6.6 |  |  |  | 6.6 | 6.9 | 6.6 | 5.7 | 5.6 | 6.6 | 6.1 | top |  |
| 15 | Archstrike Bow of the Tiger (15289, suffix 684) | 5.7 |  |  |  | 5.7 | 6.7 | 5.7 | 5.1 | 5.7 | 5.9 | 5.8 | top |  |
| 16 | Guttbuster (13139) | 5.4 |  |  |  | 5.4 | 6.6 | 5.3 | 4.7 | 5.5 | 5.6 | 5.5 | top |  |
| 17 | Gryphonwing Long Bow (13022) | 4.8 |  |  |  | 4.8 | 6.3 | 4.7 | 4.5 | 5.4 | 5.6 | 5.5 | top |  |
| 18 | Truesight Rifle (280083) | 4.8 |  |  |  | 4.8 | 6.3 | 5.1 | 5.2 | 5.9 | 5.2 | 4.8 | top, guide |  |
| 19 | Hawkeye Bow of the Beast (15296, suffix 990031) | 4.7 |  |  |  | 4.7 | 6.1 | 4.6 | 4.9 | 5.6 | 5.8 | 5.7 | top |  |
| 19 | Hawkeye Bow of the Tiger (15296, suffix 682) | 5.3 |  |  |  | 5.3 | 6.3 | 5.2 | 4.7 | 5.3 | 5.5 | 5.4 | top |  |
| 20 | Carapace Spine Crossbow (18738) | 4.2 |  |  |  | 4.2 | 5.9 | 4.1 | 4.6 | 5.4 | 5.6 | 5.5 | top |  |
| 21 | Gorewood Bow (16996) | 4.1 |  |  |  | 4.1 | 5.6 | 4.0 | 4.6 | 5.3 | 5.5 | 5.4 | top, guide |  |
| 22 | Blasthorn Bow of the Tiger (15288, suffix 681) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.3 | 4.8 | 4.9 | 4.9 | top |  |
| 23 | Quillfire Bow of the Tiger (15295, suffix 681) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.3 | 4.8 | 4.9 | 4.9 | top |  |
| 24 | Burnside Rifle of the Tiger (15324, suffix 681) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.3 | 4.8 | 4.9 | 4.9 | top |  |
| 25 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.3 | 4.8 | 4.9 | 4.9 | top |  |
| 26 | Vicious Throwing Stars (270106) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.3 | 4.8 | 4.9 | 4.9 | top |  |
| 27 | Outrider's Bow (19558) | 3.9 |  |  |  | 3.9 | 5.6 | 3.8 | 4.5 | 5.2 | 5.4 | 5.3 | top |  |
| 30 | Ankle Slicers (284587) | 4.0 |  |  |  | 4.0 | 5.1 | 3.9 | 4.6 | 5.0 | 5.2 | 5.1 | top |  |
| 31 | Crystal Slugthrower (20722) | 4.5 |  |  |  | 4.5 | 5.2 | 4.5 | 4.6 | 4.9 | 5.0 | 5.0 | top |  |

