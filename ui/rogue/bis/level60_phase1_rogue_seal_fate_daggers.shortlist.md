# Shortlist: rogue_seal_fate_daggers

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a59c268165649d61648d`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 12.3% (above 8% hit).

Final set: hit 12.3% (above 8% hit).

Weights per point (the six largest):

- current: Crit 8.7666, Expertise 7.3457, Hit 6.4819, Agility 0.6511, Strength 0.3418, AttackPower 0.3164
- below 8% hit: Hit 8.8204, Expertise 7.4504, Crit 5.5119, Agility 0.5058, Strength 0.3243, AttackPower 0.3003
- above 8% hit: Expertise 8.3030, Crit 7.6501, Hit 5.9380, Agility 0.5869, Strength 0.3350, AttackPower 0.3102

## head (37 of 917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Mask (280877) | 30.0 |  |  | 7.4 | 37.4 | 37.9 | 35.1 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 2 | Bloodfang Hood (16908) | 33.8 |  |  |  | 33.8 | 26.2 | 30.7 | top, current: Bloodfang Armor: 5 piece bonus not modelled | yes |
| 3 | Outlaw's Collar (279253) | 28.0 |  |  |  | 28.0 | 19.9 | 24.9 | top, guide |  |
| 4 | Mask of Festering Madness (278237) | 26.2 |  |  |  | 26.2 | 25.0 | 23.7 | top |  |
| 5 | Mask of the Unforgiven (13404) | 22.2 |  |  |  | 22.2 | 23.6 | 20.0 | top, guide |  |
| 6 | Shadowcraft Cap (16707) | 15.8 |  |  | 7.2 | 23.0 | 19.9 | 21.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Eye of Rend (12587) | 22.1 |  |  |  | 22.1 | 18.1 | 20.1 | top, guide |  |
| 8 | Scarlet Executioner's Guise (284086) | 17.9 |  |  |  | 17.9 | 21.0 | 16.9 | top |  |
| 9 | Ragefury Eyepatch (11735) | 20.0 |  |  |  | 20.0 | 13.3 | 17.7 | top |  |
| 10 | Deathmaw's Guise (282049) | 19.4 |  |  |  | 19.4 | 13.8 | 17.3 | top |  |
| 11 | Supreme Crown of Power (15439, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 11 | Supreme Crown of the Tiger (15439, suffix 723) | 18.9 |  |  |  | 18.9 | 15.8 | 17.5 | top |  |
| 12 | Defias Enforcer's Mask (287019) | 17.6 |  |  |  | 17.6 | 17.1 | 18.3 | top, unvalued: set not in the sim |  |
| 13 | Adventurer's Bandana of Agility (10261, suffix 370) | 18.2 |  |  |  | 18.2 | 14.2 | 16.4 | top |  |
| 13 | Adventurer's Bandana of Power (10261, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 14 | Mighty Helmet of Power (10150, suffix 1573) | 17.1 |  |  |  | 17.1 | 16.2 | 16.7 | top |  |
| 14 | Mighty Helmet of the Tiger (10150, suffix 720) | 17.9 |  |  |  | 17.9 | 14.9 | 16.6 | top |  |
| 15 | Nightshade Helmet of Power (10226, suffix 1573) | 17.1 |  |  |  | 17.1 | 16.2 | 16.7 | top |  |
| 15 | Nightshade Helmet of the Tiger (10226, suffix 720) | 17.9 |  |  |  | 17.9 | 14.9 | 16.6 | top |  |
| 16 | Grand Crown of Power (15193, suffix 1573) | 17.1 |  |  |  | 17.1 | 16.2 | 16.7 | top |  |
| 16 | Grand Crown of the Tiger (15193, suffix 720) | 17.9 |  |  |  | 17.9 | 14.9 | 16.6 | top |  |
| 17 | Helm of Fire (8348) | 11.4 | 6.3 |  |  | 17.7 | 15.2 | 16.6 | top |  |
| 18 | Hood of Twisted Renewal (278247) | 17.5 |  |  |  | 17.5 | 11.0 | 15.3 | top |  |
| 19 | Peerless Headband of Agility (15430, suffix 368) | 16.9 |  |  |  | 16.9 | 13.2 | 15.3 | top |  |
| 19 | Peerless Headband of Power (15430, suffix 1572) | 16.5 |  |  |  | 16.5 | 15.6 | 16.1 | top |  |
| 20 | Mask of the Dreadmother (278936) | 16.6 |  |  |  | 16.6 | 14.2 | 15.5 | top |  |
| 24 | Wanderer's Hat of Power (10111, suffix 1571) | 15.8 |  |  |  | 15.8 | 15.0 | 15.5 | top |  |
| 25 | Praetorian Coif of Power (15185, suffix 1571) | 15.8 |  |  |  | 15.8 | 15.0 | 15.5 | top |  |
| 28 | Horns of Varrox (280076) | 15.8 |  |  |  | 15.8 | 15.0 | 15.5 | top |  |
| 29 | Roostkeeper's Visage (278273) | 14.9 |  |  |  | 14.9 | 14.6 | 15.6 | top |  |
| 31 | Tattered Leather Hood (18698) | 13.9 |  |  |  | 13.9 | 14.7 | 12.7 | top |  |
| 44 | Wildheart Cowl (16720) | 2.7 |  |  | 8.5 | 11.2 | 11.1 | 11.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Mask (16698) | 1.4 |  |  | 0.3 | 1.7 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Crown (16686) | 1.0 |  |  | 0.3 | 1.3 | 1.2 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Crown (16693) | 0.9 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 123 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 528 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Unreason (278271) | 20.2 |  |  |  | 20.2 | 16.3 | 18.8 | top, current | yes |
| 2 | Onyxia Tooth Pendant (18404) | 20.1 |  |  |  | 20.1 | 18.1 | 18.0 | top |  |
| 3 | Mark of Fordring (15411) | 17.0 |  |  |  | 17.0 | 13.3 | 15.7 | top, guide |  |
| 4 | Beads of Ogre Might (22150) | 14.3 |  |  |  | 14.3 | 16.3 | 13.6 | top, guide |  |
| 5 | Amulet of the Darkmoon (19491) | 16.2 |  |  |  | 16.2 | 13.2 | 14.9 | top |  |
| 6 | Skywarden Pendant (278298) | 15.3 |  |  |  | 15.3 | 15.7 | 13.9 | top |  |
| 7 | Pendant of Celerity (22340) | 13.0 |  |  |  | 13.0 | 13.9 | 11.8 | top, guide |  |
| 8 | Gorget of Remorse (278475) | 12.9 |  |  |  | 12.9 | 13.8 | 12.9 | top |  |
| 9 | Riptide Pendant (278933) | 13.6 |  |  |  | 13.6 | 10.1 | 12.4 | top |  |
| 10 | Great Bear's Mark (278323) | 12.0 |  |  |  | 12.0 | 11.8 | 12.8 | top |  |
| 11 | Eskhandar's Collar (18205) | 9.3 |  |  | 3.0 | 12.3 | 9.0 | 11.2 | top |  |
| 12 | Horn of Ve'han (275736) | 8.8 |  |  |  | 8.8 | 11.8 | 8.1 | top, guide |  |
| 13 | Star of Mystaria (12103) | 8.7 |  |  |  | 8.7 | 11.7 | 8.0 | top |  |
| 14 | Sentimental Locket (276740) | 8.9 |  |  |  | 8.9 | 11.1 | 8.3 | top, guide |  |
| 15 | Prismatic Pendant of Power (12048, suffix 1562) | 10.1 |  |  |  | 10.1 | 9.6 | 9.9 | top |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 697) | 10.6 |  |  |  | 10.6 | 8.8 | 9.8 | top |  |
| 16 | Imperial Jewel (11933) | 10.4 |  |  |  | 10.4 | 9.9 | 10.2 | top, guide |  |
| 17 | Scout's Medallion (19534) | 10.1 |  |  |  | 10.1 | 7.9 | 9.2 | top |  |
| 18 | Shockseed Amulet (278546) | 10.0 |  |  |  | 10.0 | 6.6 | 8.8 | top |  |
| 19 | Vermilion Necklace of Power (12027, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 19 | Vermilion Necklace of the Tiger (12027, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 20 | Granite Necklace of Power (12036, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 20 | Granite Necklace of the Tiger (12036, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 21 | Will of the Martyr (17044) | 9.9 |  |  |  | 9.9 | 9.3 | 9.7 | top |  |
| 22 | Jungle Necklace of Agility (12046, suffix 267) | 9.8 |  |  |  | 9.8 | 7.6 | 8.8 | top |  |
| 22 | Jungle Necklace of Power (12046, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 23 | Evil Eye Pendant (18381) | 9.8 |  |  |  | 9.8 | 7.6 | 8.8 | top |  |
| 25 | Nacreous Shell Necklace (22403) | 7.3 |  |  |  | 7.3 | 9.5 | 6.7 | top |  |
| 27 | Everstaring Abomination Eye (284097) | 7.0 |  |  |  | 7.0 | 9.3 | 6.4 | top |  |
| 81 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 82 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | guide |  |
| 90 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (29 of 810 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 24.5 |  |  | 7.4 | 31.9 | 25.8 | 29.6 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkspear Pauldrons (272105) | 26.8 |  |  |  | 26.8 | 19.6 | 23.9 | top |  |
| 3 | Darkmantle Spaulders (226826) | 19.2 |  |  | 6.5 | 25.8 | 23.8 | 23.9 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Defiler's Leather Shoulders (20194) | 21.8 |  |  | 2.8 | 24.6 | 21.5 | 23.3 | top |  |
| 5 | Stormshroud Shoulders (15058) | 9.2 |  |  | 15.0 | 24.2 | 20.9 | 23.1 | top, guide |  |
| 6 | Shadowcraft Spaulders (16708) | 16.0 |  |  | 7.2 | 23.1 | 20.4 | 21.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Grimstitch Spaulders (273930) | 22.9 |  |  |  | 22.9 | 17.1 | 20.6 | top |  |
| 8 | Truestrike Shoulders (12927) | 17.7 |  |  |  | 17.7 | 20.8 | 16.7 | top, guide |  |
| 9 | Spaulders of Lost Paths (278421) | 18.8 |  |  |  | 18.8 | 18.5 | 17.1 | top |  |
| 10 | Twin Fang Mantle (278660) | 18.5 |  |  |  | 18.5 | 17.3 | 17.2 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 17.9 |  |  | 0.4 | 18.3 | 16.0 | 17.3 | top |  |
| 12 | Wyrmhide Spaulders (12082) | 13.5 |  |  |  | 13.5 | 16.8 | 12.6 | top, guide |  |
| 13 | Wyrmtongue Shoulders (13358) | 15.3 |  |  |  | 15.3 | 12.0 | 13.8 | top |  |
| 14 | Dark Warder's Pauldrons (22241) | 15.1 |  |  |  | 15.1 | 12.4 | 13.9 | top |  |
| 15 | Spaulders of the Unseen (13116) | 14.6 |  |  |  | 14.6 | 11.4 | 13.2 | top |  |
| 16 | Death's Clutch (14503) | 14.2 |  |  |  | 14.2 | 13.9 | 13.1 | top, guide |  |
| 17 | Adventurer's Shoulders of Power (10263, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 17 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 13.9 |  |  |  | 13.9 | 11.6 | 12.9 | top |  |
| 18 | Supreme Shoulders of Power (15441, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 18 | Supreme Shoulders of the Tiger (15441, suffix 708) | 13.9 |  |  |  | 13.9 | 11.6 | 12.9 | top |  |
| 19 | Defias Enforcer's Shoulderpads (276741) | 13.7 |  |  |  | 13.7 | 11.6 | 13.0 | top, unvalued: set not in the sim |  |
| 20 | Mighty Spaulders of Agility (10153, suffix 363) | 13.7 |  |  |  | 13.7 | 10.6 | 12.3 | top |  |
| 20 | Mighty Spaulders of Power (10153, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 21 | Nightshade Spaulders of Power (10228, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 43 | Wildheart Spaulders (16718) | 0.7 |  |  | 8.5 | 9.2 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Mantle (16701) | 1.1 |  |  | 0.3 | 1.5 | 1.4 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 15.8 |  |  | 3.0 | 18.8 | 17.9 | 17.2 | top |  |
| 2 | Cloak of the Unerring (278412) | 16.6 |  |  |  | 16.6 | 17.6 | 15.5 | top |  |
| 3 | Howler's Furs (272414) | 15.6 |  |  |  | 15.6 | 17.5 | 14.9 | top, guide |  |
| 4 | Phantom Commander Cloak (278259) | 17.5 |  |  |  | 17.5 | 14.1 | 16.0 | top, current | yes |
| 5 | Cape of the Black Baron (13340) | 16.1 |  |  |  | 16.1 | 13.6 | 15.0 | top, guide |  |
| 6 | Omenfur Pelt (278962) | 15.6 |  |  |  | 15.6 | 14.1 | 14.1 | top |  |
| 7 | Deathguard's Cloak (20068) | 14.4 |  |  |  | 14.4 | 13.1 | 13.9 | top |  |
| 8 | Drape of the Black Thorn (278215) | 13.9 |  |  |  | 13.9 | 10.3 | 12.6 | top |  |
| 9 | Cloak of the Verdant Conclave (278446) | 11.3 |  |  |  | 11.3 | 11.2 | 12.2 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 11.4 |  |  |  | 11.4 | 9.5 | 10.6 | top |  |
| 11 | Shifting Cloak (18511) | 11.4 |  |  |  | 11.4 | 8.9 | 10.3 | top, guide |  |
| 12 | Blackveil Cape (11626) | 11.2 |  |  |  | 11.2 | 9.0 | 10.2 | top, guide |  |
| 13 | Astral Veil (278539) | 8.5 |  |  |  | 8.5 | 11.0 | 7.9 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 10.7 |  |  |  | 10.7 | 8.4 | 9.7 | top, guide |  |
| 15 | Decayer's Drape (278270) | 8.4 |  |  |  | 8.4 | 10.6 | 7.8 | top |  |
| 16 | Master's Cloak of Power (10249, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 16 | Master's Cloak of the Tiger (10249, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 17 | Adventurer's Cape of Power (10258, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 17 | Adventurer's Cape of the Tiger (10258, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 18 | Masterwork Cape of Power (10267, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 18 | Masterwork Cape of the Tiger (10267, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 19 | Supreme Cape of Power (15437, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 19 | Supreme Cape of the Tiger (15437, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 20 | Blisterbane Wrap (12552) | 9.9 |  |  |  | 9.9 | 7.7 | 8.9 | top |  |
| 21 | Predator's Shroud (287044) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 24 | Dark Phantom Cape (13122) | 9.8 |  |  |  | 9.8 | 7.6 | 8.8 | top |  |
| 26 | Windserpent Scaled Cloak (284866) | 9.8 |  |  |  | 9.8 | 9.5 | 8.8 | top |  |
| 27 | Arcanoweave Cloak (272411) | 7.4 |  |  |  | 7.4 | 9.6 | 6.8 | top |  |
| 29 | Stalwart Cloak (272415) | 7.0 |  |  |  | 7.0 | 9.3 | 6.4 | top |  |
| 38 | Horseman's Unyielding Shroud (284100) | 9.0 |  |  |  | 9.0 | 8.5 | 8.8 | unvalued: set not in the sim |  |

## chest (33 of 1203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Chestpiece (280879) | 36.8 |  |  | 7.4 | 44.2 | 40.5 | 40.5 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Dawn Armor (252483) | 39.3 |  |  |  | 39.3 | 33.0 | 35.3 | top, guide |  |
| 3 | Scarletfang Vest (278935) | 35.9 |  |  |  | 35.9 | 35.6 | 32.6 | top |  |
| 4 | Stormshroud Armor (15056) | 17.5 |  |  | 15.0 | 32.5 | 26.0 | 30.3 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 31.9 |  |  |  | 31.9 | 29.7 | 29.4 | top |  |
| 6 | Timbermaw Tunic (252484) | 31.8 |  |  |  | 31.8 | 25.3 | 29.3 | top, guide |  |
| 7 | Shadowcraft Tunic (16721) | 22.6 |  |  | 7.2 | 29.8 | 27.8 | 27.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 29.2 |  |  |  | 29.2 | 22.9 | 26.7 | top |  |
| 9 | Tunic of the Restless (278449) | 26.8 |  |  |  | 26.8 | 24.7 | 24.3 | top |  |
| 10 | Tombstone Breastplate (13944) | 22.1 |  |  |  | 22.1 | 15.3 | 19.7 | top, guide |  |
| 11 | Cadaverous Armor (14637) | 19.4 |  |  | 2.7 | 22.0 | 21.0 | 21.6 | top |  |
| 12 | Nightbrace Tunic (12603) | 20.1 |  |  |  | 20.1 | 18.4 | 19.4 | top |  |
| 13 | Defias Enforcer's Chest (287020) | 19.5 |  |  |  | 19.5 | 16.0 | 18.0 | top, unvalued: set not in the sim |  |
| 14 | Mighty Tunic of Agility (10151, suffix 371) | 18.9 |  |  |  | 18.9 | 14.7 | 17.0 | top |  |
| 14 | Mighty Tunic of Power (10151, suffix 1575) | 18.3 |  |  |  | 18.3 | 17.4 | 18.0 | top |  |
| 15 | Adventurer's Tunic of Agility (10264, suffix 371) | 18.9 |  |  |  | 18.9 | 14.7 | 17.0 | top |  |
| 15 | Adventurer's Tunic of Power (10264, suffix 1575) | 18.3 |  |  |  | 18.3 | 17.4 | 18.0 | top |  |
| 16 | Supreme Breastplate of Agility (15442, suffix 371) | 18.9 |  |  |  | 18.9 | 14.7 | 17.0 | top |  |
| 16 | Supreme Breastplate of Power (15442, suffix 1575) | 18.3 |  |  |  | 18.3 | 17.4 | 18.0 | top |  |
| 17 | Nightshade Tunic of Power (10220, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 17 | Nightshade Tunic of the Tiger (10220, suffix 723) | 18.9 |  |  |  | 18.9 | 15.8 | 17.5 | top |  |
| 18 | Grand Breastplate of Agility (15195, suffix 370) | 18.2 |  |  |  | 18.2 | 14.2 | 16.4 | top |  |
| 18 | Grand Breastplate of Power (15195, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 19 | Peerless Armor of Agility (15433, suffix 370) | 18.2 |  |  |  | 18.2 | 14.2 | 16.4 | top |  |
| 19 | Peerless Armor of Power (15433, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 20 | Robes of Dark Summons (280057) | 13.4 |  |  |  | 13.4 | 17.4 | 12.3 | top |  |
| 21 | Ghansurok Hide Tunic (275708) | 17.3 |  |  |  | 17.3 | 13.5 | 15.6 | top |  |
| 23 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 16.5 |  |  |  | 16.5 | 15.6 | 16.1 | top |  |
| 47 | Wildheart Vest (16706) | 0.7 |  |  | 8.5 | 9.2 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Robe (16700) | 1.4 |  |  | 0.3 | 1.8 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Robes (16688) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Robe (16690) | 0.9 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (34 of 674 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowcraft Bracers (16710) | 10.0 |  |  | 7.2 | 17.2 | 15.0 | 16.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 2 | Darkmantle Bracers (226830) | 10.1 |  |  | 6.5 | 16.7 | 14.4 | 15.7 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Forest Stalker's Bracers (19587) | 16.4 |  |  |  | 16.4 | 13.4 | 15.1 | top, current | yes |
| 4 | Bands of the Abyss (278435) | 16.0 |  |  |  | 16.0 | 13.3 | 14.8 | top |  |
| 5 | Bracers of the Eclipse (18375) | 14.4 |  |  |  | 14.4 | 12.6 | 13.6 | top, guide |  |
| 6 | Forest Stalker's Bracers (19589) | 14.4 |  |  |  | 14.4 | 11.8 | 13.2 | top |  |
| 7 | Astral Bindings (278300) | 13.6 |  |  |  | 13.6 | 13.3 | 14.3 | top |  |
| 8 | Deepfury Bracers (13120) | 11.3 |  |  |  | 11.3 | 9.0 | 10.3 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 8.7 |  |  |  | 8.7 | 10.9 | 8.1 | top, guide |  |
| 10 | Black Court Bindings (279047) | 8.7 |  |  |  | 8.7 | 10.8 | 8.1 | top |  |
| 11 | Wildheart Bracers (16714) | 1.9 |  |  | 8.5 | 10.4 | 10.3 | 10.4 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Wristguards of Renown (22204) | 10.0 |  |  |  | 10.0 | 8.3 | 9.2 | top, guide |  |
| 13 | Mighty Armsplints of Power (10147, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 13 | Mighty Armsplints of the Tiger (10147, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 14 | Adventurer's Bracers of Power (10256, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 14 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 15 | Supreme Bracers of Power (15436, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 15 | Supreme Bracers of the Tiger (15436, suffix 696) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 16 | Warpwood Bracers (270124) | 9.9 |  |  |  | 9.9 | 8.3 | 9.2 | top |  |
| 17 | Nightshade Armguards of Agility (10223, suffix 267) | 9.8 |  |  |  | 9.8 | 7.6 | 8.8 | top |  |
| 17 | Nightshade Armguards of Power (10223, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 9.8 |  |  |  | 9.8 | 7.6 | 8.8 | top |  |
| 18 | Darkwater Bracers of Power (10800, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 19 | Cinderhide Armsplints of Agility (11764, suffix 267) | 9.8 |  |  |  | 9.8 | 7.6 | 8.8 | top |  |
| 19 | Cinderhide Armsplints of Power (11764, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 20 | Dreamsap Wristguards (278542) | 7.4 |  |  |  | 7.4 | 9.7 | 6.8 | top |  |
| 21 | Grand Armguards of Agility (15188, suffix 212) | 9.1 |  |  |  | 9.1 | 7.1 | 8.2 | top |  |
| 21 | Grand Armguards of Power (15188, suffix 1560) | 8.9 |  |  |  | 8.9 | 8.4 | 8.7 | top |  |
| 22 | Peerless Bracers of Agility (15425, suffix 212) | 9.1 |  |  |  | 9.1 | 7.1 | 8.2 | top |  |
| 22 | Peerless Bracers of Power (15425, suffix 1560) | 8.9 |  |  |  | 8.9 | 8.4 | 8.7 | top |  |
| 23 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 8.9 |  |  |  | 8.9 | 7.5 | 8.3 | top |  |
| 49 | Magister's Bindings (16683) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Devout Bracers (16697) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (29 of 902 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Gloves (280875) | 23.5 |  |  | 7.4 | 30.9 | 25.1 | 28.7 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Gloves (21278) | 15.2 |  |  | 15.0 | 30.2 | 29.3 | 28.6 | top, guide |  |
| 3 | Gloves of Stolen Divinity (280209) | 26.6 |  |  |  | 26.6 | 20.1 | 24.0 | top |  |
| 4 | Devilsaur Gauntlets (15063) | 18.0 |  |  | 6.5 | 24.4 | 20.7 | 23.1 | top, guide |  |
| 5 | Darkmantle Grips (226828) | 17.7 |  |  | 6.5 | 24.2 | 20.9 | 22.8 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Raider Gloves (272099) | 21.9 |  |  |  | 21.9 | 17.7 | 20.1 | top |  |
| 7 | Grimstitch Gloves (273929) | 21.2 |  |  |  | 21.2 | 15.8 | 19.2 | top |  |
| 8 | Shadowcraft Gloves (16712) | 12.6 |  |  | 7.2 | 19.7 | 17.5 | 18.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Raider Gloves (272100) | 18.8 |  |  |  | 18.8 | 15.3 | 17.3 | top |  |
| 10 | Cadaverous Gloves (14640) | 14.3 |  |  | 2.7 | 16.9 | 16.2 | 16.6 | top |  |
| 11 | Timbermaw Brawlers (19049) | 16.6 |  |  |  | 16.6 | 14.2 | 15.6 | top, guide |  |
| 12 | Godhunter Grips (278390) | 15.6 |  |  |  | 15.6 | 13.2 | 14.5 | top |  |
| 13 | Gloves of Bitter Service (278464) | 13.1 |  |  |  | 13.1 | 15.1 | 12.5 | top |  |
| 14 | Gordok's Gloves (18368) | 15.0 |  |  |  | 15.0 | 10.4 | 13.3 | top |  |
| 15 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 14.6 |  |  |  | 14.6 | 12.1 | 13.5 | top |  |
| 16 | Studded Timbermaw Brawlers (227809) | 13.9 |  |  |  | 13.9 | 12.0 | 13.1 | top |  |
| 17 | Adventurer's Gloves of Agility (10260, suffix 363) | 13.7 |  |  |  | 13.7 | 10.6 | 12.3 | top |  |
| 17 | Adventurer's Gloves of Power (10260, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 18 | Supreme Gloves of Agility (15438, suffix 363) | 13.7 |  |  |  | 13.7 | 10.6 | 12.3 | top |  |
| 18 | Supreme Gloves of Power (15438, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 19 | Skul's Fingerbone Claws (13395) | 13.7 |  |  |  | 13.7 | 13.0 | 13.4 | top |  |
| 20 | Mighty Gauntlets of Power (10149, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 20 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 13.6 |  |  |  | 13.6 | 11.3 | 12.6 | top |  |
| 21 | Panic Hands (260211) | 13.4 |  |  |  | 13.4 | 11.2 | 12.4 | top |  |
| 22 | Grand Gauntlets of Power (15192, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 42 | Dreadmist Wraps (16705) | 7.0 |  |  | 0.3 | 7.3 | 9.6 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Wildheart Gloves (16717) | 0.2 |  |  | 8.5 | 8.7 | 8.7 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Gloves (16684) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Gloves (16692) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 753 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 27.0 |  |  |  | 27.0 | 28.6 | 24.6 | top, current | yes |
| 2 | Moonsplitter Cord (278308) | 25.8 |  |  |  | 25.8 | 18.9 | 23.1 | top |  |
| 3 | Defiler's Leather Girdle (20190) | 19.8 |  |  | 2.8 | 22.6 | 18.8 | 21.2 | top |  |
| 4 | Darkmantle Belt (226832) | 15.0 |  |  | 6.5 | 21.5 | 18.8 | 20.3 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Winterhide Cinch (278616) | 20.4 |  |  |  | 20.4 | 18.3 | 20.3 | top |  |
| 6 | Ferocity of the Timbermaw (227805) | 20.3 |  |  |  | 20.3 | 17.3 | 19.0 | top |  |
| 7 | Shadowcraft Belt (16713) | 12.6 |  |  | 7.2 | 19.7 | 17.5 | 18.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Might of the Timbermaw (19044) | 16.6 |  |  |  | 16.6 | 14.2 | 15.6 | top, guide |  |
| 9 | Cadaverous Belt (14636) | 13.1 |  |  | 2.7 | 15.8 | 15.1 | 15.5 | top |  |
| 10 | Defiler's Leather Girdle (20193) | 15.3 |  |  |  | 15.3 | 11.7 | 14.1 | top |  |
| 11 | Belt of the Trickster (22325) | 14.7 |  |  |  | 14.7 | 11.4 | 13.2 | top, guide |  |
| 12 | Mugger's Belt (18505) | 9.3 |  | 5.2 |  | 14.5 | 11.2 | 13.4 | top |  |
| 13 | Wildkeeper's Cord (278204) | 10.4 |  |  |  | 10.4 | 13.8 | 9.5 | top |  |
| 14 | Skulker's Leather Waistguard (252474) | 13.6 |  |  |  | 13.6 | 11.3 | 12.6 | top, guide |  |
| 15 | Adventurer's Belt of Power (10259, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 15 | Adventurer's Belt of the Tiger (10259, suffix 706) | 13.6 |  |  |  | 13.6 | 11.3 | 12.6 | top |  |
| 16 | Cloudrunner Girdle (13252) | 13.6 |  |  |  | 13.6 | 11.3 | 12.6 | top, guide |  |
| 17 | Supreme Sash of Power (15434, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 17 | Supreme Sash of the Tiger (15434, suffix 706) | 13.6 |  |  |  | 13.6 | 11.3 | 12.6 | top |  |
| 18 | Belt of Shadows (260196) | 13.2 |  |  |  | 13.2 | 11.0 | 12.2 | top |  |
| 19 | Cord of Ancient Burden (278497) | 13.1 |  |  |  | 13.1 | 10.7 | 12.1 | top |  |
| 20 | Prowler's Leather Waistguard (252473) | 13.0 |  |  |  | 13.0 | 10.9 | 12.1 | top |  |
| 21 | Mighty Girdle of Power (10145, suffix 1565) | 12.0 |  |  |  | 12.0 | 11.4 | 11.8 | top |  |
| 21 | Mighty Girdle of the Tiger (10145, suffix 705) | 12.9 |  |  |  | 12.9 | 10.8 | 12.0 | top |  |
| 22 | Nightshade Girdle of Power (10221, suffix 1565) | 12.0 |  |  |  | 12.0 | 11.4 | 11.8 | top |  |
| 24 | Girdle of Beastial Fury (11686) | 12.6 |  |  |  | 12.6 | 11.9 | 12.3 | top |  |
| 42 | Defiler's Lizardhide Girdle (20171) | 9.0 |  |  | 0.4 | 9.4 | 6.1 | 8.3 | set partner |  |
| 44 | Wildheart Belt (16716) | 0.6 |  |  | 8.5 | 9.1 | 9.0 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Belt (16702) | 1.1 |  |  | 0.3 | 1.5 | 1.3 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Belt (16685) | 0.9 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (29 of 991 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 30.0 |  |  | 7.4 | 37.4 | 37.9 | 35.1 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Pants (15057) | 17.5 |  |  | 15.0 | 32.5 | 26.0 | 30.3 | top |  |
| 3 | Devilsaur Leggings (15062) | 23.8 |  |  | 6.5 | 30.2 | 26.2 | 28.8 | top, guide |  |
| 4 | Grimstitch Pants (273928) | 28.3 |  |  |  | 28.3 | 28.7 | 26.1 | top |  |
| 5 | Outrider's Leather Pants (22740) | 28.0 |  |  |  | 28.0 | 20.6 | 25.0 | top |  |
| 6 | Darkmantle Pants (226827) | 20.7 |  |  | 6.5 | 27.2 | 24.5 | 25.2 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 7 | Dusksong Dungarees (278294) | 26.4 |  |  |  | 26.4 | 19.3 | 23.6 | top |  |
| 8 | Plaguehound Leggings (18736) | 26.3 |  |  |  | 26.3 | 24.3 | 23.9 | top, guide |  |
| 9 | Nightsaber Leggings (279488) | 25.1 |  |  |  | 25.1 | 23.4 | 22.8 | top |  |
| 10 | Shadowcraft Pants (16709) | 16.8 |  |  | 7.2 | 24.0 | 20.3 | 22.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Greatbear Legguards (278958) | 24.0 |  |  |  | 24.0 | 21.6 | 23.8 | top |  |
| 12 | Blademaster Leggings (12963) | 22.8 |  |  |  | 22.8 | 21.5 | 21.0 | top, guide |  |
| 13 | Warbear Woolies (15065) | 21.7 |  |  |  | 21.7 | 18.6 | 20.4 | top |  |
| 14 | Cadaverous Leggings (14638) | 17.1 |  |  | 2.7 | 19.8 | 18.9 | 19.4 | top |  |
| 15 | Defias Enforcer's Legguards (276746) | 19.5 |  |  |  | 19.5 | 18.9 | 17.7 | top, guide: set not in the sim |  |
| 16 | Adventurer's Legguards of Agility (10262, suffix 371) | 18.9 |  |  |  | 18.9 | 14.7 | 17.0 | top |  |
| 16 | Adventurer's Legguards of Power (10262, suffix 1575) | 18.3 |  |  |  | 18.3 | 17.4 | 18.0 | top |  |
| 17 | Mighty Leggings of Power (10152, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 17 | Mighty Leggings of the Tiger (10152, suffix 723) | 18.9 |  |  |  | 18.9 | 15.8 | 17.5 | top |  |
| 18 | Supreme Leggings of Power (15440, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 18 | Supreme Leggings of the Tiger (15440, suffix 723) | 18.9 |  |  |  | 18.9 | 15.8 | 17.5 | top |  |
| 19 | Nightshade Leggings of Agility (10227, suffix 370) | 18.2 |  |  |  | 18.2 | 14.2 | 16.4 | top |  |
| 19 | Nightshade Leggings of Power (10227, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 20 | Grand Legguards of Agility (15194, suffix 370) | 18.2 |  |  |  | 18.2 | 14.2 | 16.4 | top |  |
| 20 | Grand Legguards of Power (15194, suffix 1574) | 17.7 |  |  |  | 17.7 | 16.8 | 17.4 | top |  |
| 38 | Wildheart Kilt (16719) | 5.1 |  |  | 8.5 | 13.6 | 13.3 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Magister's Leggings (16687) | 6.7 |  |  | 0.3 | 7.0 | 9.0 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Leggings (16699) | 1.2 |  |  | 0.3 | 1.6 | 1.5 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Skirt (16694) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 821 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 23.3 |  |  | 7.4 | 30.7 | 30.2 | 28.6 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkmantle Footpads (226831) | 20.7 |  |  | 6.5 | 27.2 | 25.3 | 25.3 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Stillwater Striders (278930) | 25.0 |  |  |  | 25.0 | 18.2 | 22.3 | top |  |
| 4 | Shadowcraft Boots (16711) | 16.0 |  |  | 7.2 | 23.1 | 20.8 | 21.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Grimstitch Boots (273931) | 21.3 |  |  |  | 21.3 | 20.8 | 19.3 | top |  |
| 6 | Foreststalker Treads (278480) | 21.2 |  |  |  | 21.2 | 15.3 | 18.9 | top |  |
| 7 | Grovewalker Treads (278211) | 18.1 |  |  |  | 18.1 | 15.0 | 16.8 | top |  |
| 8 | Summitrider Footpads (278274) | 12.5 |  |  |  | 12.5 | 16.6 | 11.5 | top |  |
| 9 | Apprentice's Protective Treads (280078) | 16.4 |  |  |  | 16.4 | 11.5 | 14.5 | top |  |
| 10 | Defiler's Leather Boots (20186) | 13.5 |  |  | 2.8 | 16.3 | 14.2 | 15.4 | top |  |
| 11 | Drudge Boots (21532) | 16.2 |  |  |  | 16.2 | 13.5 | 15.0 | top |  |
| 12 | Dunestalker's Boots (20715) | 15.8 |  |  |  | 15.8 | 12.9 | 14.5 | top |  |
| 13 | Swiftwalker Boots (12553) | 15.7 |  |  |  | 15.7 | 12.5 | 14.3 | top, guide |  |
| 14 | Ashleaf Treads (278409) | 13.2 |  |  |  | 13.2 | 15.4 | 12.4 | top |  |
| 15 | Mongoose Boots (18506) | 15.3 |  |  |  | 15.3 | 11.9 | 13.8 | top, guide |  |
| 16 | Boots of Hidden Tracks (278503) | 14.0 |  |  |  | 14.0 | 11.0 | 12.6 | top |  |
| 17 | Supreme Shoes of Power (15435, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 17 | Supreme Shoes of the Tiger (15435, suffix 708) | 13.9 |  |  |  | 13.9 | 11.6 | 12.9 | top |  |
| 18 | Mighty Boots of Agility (10146, suffix 363) | 13.7 |  |  |  | 13.7 | 10.6 | 12.3 | top |  |
| 18 | Mighty Boots of Power (10146, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 19 | Adventurer's Boots of Agility (10257, suffix 363) | 13.7 |  |  |  | 13.7 | 10.6 | 12.3 | top |  |
| 19 | Adventurer's Boots of Power (10257, suffix 1567) | 13.3 |  |  |  | 13.3 | 12.6 | 13.0 | top |  |
| 20 | Albino Crocscale Boots (17728) | 13.2 |  |  |  | 13.2 | 10.3 | 11.9 | top |  |
| 21 | Pads of the Dread Wolf (13210) | 13.2 |  |  |  | 13.2 | 12.5 | 12.9 | top, guide |  |
| 22 | Nightshade Boots of Power (10222, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 23 | Grand Boots of Power (15189, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 24 | Peerless Boots of Power (15426, suffix 1566) | 12.7 |  |  |  | 12.7 | 12.0 | 12.4 | top |  |
| 32 | Defiler's Lizardhide Boots (20167) | 10.9 |  |  | 0.4 | 11.2 | 9.8 | 10.6 | set partner |  |
| 38 | Cadaverous Walkers (14641) | 8.3 |  |  | 2.7 | 11.0 | 10.6 | 10.8 | set partner |  |
| 47 | Defias Enforcer's Prowlers (287021) | 9.4 |  |  |  | 9.4 | 8.9 | 9.2 | unvalued: set not in the sim |  |
| 54 | Wildheart Boots (16715) | 0.6 |  |  | 8.5 | 9.1 | 9.1 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Sandals (16704) | 1.1 |  |  | 0.3 | 1.5 | 1.4 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Sandals (16691) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormcloth Boots (10039) | 0.8 |  |  |  | 0.8 | 0.7 | 0.8 | unvalued: set not in the sim |  |

## finger (31 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 18.7 |  |  |  | 18.7 | 20.2 | 17.0 | top |  |
| 2 | Loop of Lingering Echoes (278433) | 20.2 |  |  |  | 20.2 | 16.3 | 18.8 | top, current | yes |
| 3 | Don Julio's Band (19325) | 20.0 |  |  |  | 20.0 | 18.9 | 18.3 | top, current | yes |
| 4 | Warden's Signet of Ferocity (275981) | 17.8 |  |  |  | 17.8 | 19.5 | 17.0 | top, guide |  |
| 5 | Watcher's Signet of Ferocity (275976) | 16.5 |  |  |  | 16.5 | 18.3 | 15.7 | top |  |
| 6 | Tracker's Signet of Ferocity (275972) | 14.5 |  |  |  | 14.5 | 16.4 | 13.8 | top |  |
| 7 | Band of the Better Half (284716) | 15.3 |  |  |  | 15.3 | 15.1 | 16.3 | top, unvalued: set not in the sim |  |
| 8 | Cutthroat's Signet (272408) | 15.9 |  |  |  | 15.9 | 16.2 | 14.4 | top, guide |  |
| 9 | Initiate's Signet of Ferocity (275968) | 13.2 |  |  |  | 13.2 | 15.2 | 12.5 | top |  |
| 10 | Blackstone Ring (17713) | 13.0 |  |  |  | 13.0 | 15.0 | 12.4 | top, guide |  |
| 11 | Ring of Violet Diamonds (278921) | 13.9 |  |  |  | 13.9 | 13.6 | 14.7 | top |  |
| 12 | Ring of Last Light (278311) | 14.3 |  |  |  | 14.3 | 10.7 | 13.0 | top |  |
| 13 | Tarnished Elven Ring (18500) | 13.0 |  |  |  | 13.0 | 13.9 | 11.8 | top, guide |  |
| 14 | Painweaver Band (13098) | 12.9 |  |  |  | 12.9 | 9.4 | 11.7 | top, guide |  |
| 15 | Band of the Bound Wyrm (278395) | 9.1 |  |  |  | 9.1 | 11.8 | 8.4 | top |  |
| 16 | Legionnaire's Band (19510) | 11.6 |  |  |  | 11.6 | 9.7 | 10.8 | top |  |
| 17 | Opal Ring of Power (11980, suffix 1562) | 10.1 |  |  |  | 10.1 | 9.6 | 9.9 | top |  |
| 17 | Opal Ring of the Tiger (11980, suffix 699) | 10.9 |  |  |  | 10.9 | 9.1 | 10.1 | top |  |
| 18 | Prismatic Band of Power (12017, suffix 1562) | 10.1 |  |  |  | 10.1 | 9.6 | 9.9 | top |  |
| 18 | Prismatic Band of the Tiger (12017, suffix 697) | 10.6 |  |  |  | 10.6 | 8.8 | 9.8 | top |  |
| 19 | Magma Forged Band (22255) | 10.5 |  |  |  | 10.5 | 8.6 | 9.6 | top |  |
| 20 | Warden's Signet of Brilliance (275982) | 10.2 |  |  |  | 10.2 | 6.8 | 9.0 | top |  |
| 21 | Don Rodrigo's Band (21563) | 10.2 |  |  |  | 10.2 | 6.8 | 9.0 | top |  |
| 22 | Nighthunt Signet (278547) | 10.1 |  |  |  | 10.1 | 8.5 | 9.4 | top |  |
| 24 | Venomvessel Ring (280015) | 7.5 |  |  |  | 7.5 | 10.1 | 6.9 | top, guide |  |
| 28 | Granite Ring of Power (12005, suffix 1561) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 31 | Don Mauricio's Band of Domination (22433) | 9.8 |  |  |  | 9.8 | 6.4 | 8.6 | guide |  |
| 32 | Rune Band of Wizardry (22339) | 7.5 |  |  |  | 7.5 | 9.7 | 6.9 | top, guide |  |
| 46 | Signet of the Soulless Rider (284102) | 8.0 |  |  |  | 8.0 | 9.0 | 7.7 | unvalued: set not in the sim |  |
| 55 | Ring of Demonic Guile (18314) | 6.5 |  |  |  | 6.5 | 8.8 | 5.9 | guide |  |
| 154 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.8 | 11.1 |  |  | 19.9 | 16.6 | 18.7 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.0 |  |  | 15.0 | 15.0 | 15.0 | top |  |
| 5 | Behemoth Bones (280065) | 10.8 |  |  |  | 10.8 | 10.2 | 10.5 | top, guide |  |
| 6 | Hand of Justice (11815) | 3.8 | 6.9 |  |  | 10.7 | 10.6 | 10.7 | top, guide |  |
| 7 | Prism of Duality (278304) | 7.8 |  |  |  | 7.8 | 10.6 | 7.1 | top |  |
| 8 | Rune of the Guard Captain (19120) | 9.0 |  |  |  | 9.0 | 10.4 | 8.5 | top |  |
| 9 | Adaptive Combat Assistant (272437) | 8.1 | 0.5 |  |  | 8.5 | 8.7 | 9.6 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top, guide |  |
| 11 | The Hanging Thread (278939) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | top |  |
| 12 | Smolderweb's Eye (13213) | 6.5 |  |  |  | 6.5 | 8.8 | 5.9 | top, guide |  |
| 13 | Royal Seal of Eldre'Thalas (18465) | 6.5 |  |  |  | 6.5 | 8.8 | 5.9 | top |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 15 | Flamebreak Talisman (280071) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 19 | Thaelemaches' Talisman (276337) | 5.7 |  |  |  | 5.7 | 5.4 | 5.6 | top, guide |  |
| 20 | Winds of Tanaris (286556) | 5.1 |  |  |  | 5.1 | 4.8 | 5.0 | top |  |
| 22 | Cannonball Runner (13382) | 3.2 |  |  |  | 3.2 | 4.4 | 3.0 | guide: unmodelled use |  |
| 32 | Infernal Lasso (219345) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 33 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 43 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (25 of 169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 17.8 |  |  | 17.8 | 17.8 | 17.8 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 6.8 |  | 2.6 |  | 9.4 | 11.7 | 8.8 | top |  |
| 3 | Alcor's Sunrazor (14555) | 0.0 | 7.1 | -0.0 |  | 7.1 | 7.1 | 7.1 | top, guide |  |
| 4 | Heartseeker (12783) | 11.4 |  | -8.4 |  | 3.0 | -0.8 | 1.6 | top, guide |  |
| 5 | Glacial Blade (19099) | 6.5 | 2.2 | -5.7 |  | 3.0 | 1.5 | 2.4 | top |  |
| 6 | Shadowblade (2163) | 9.7 | 5.1 | -14.5 |  | 0.3 | 1.9 | -0.5 | top |  |
| 7 | Tooth of the Matriarch (280021) | 10.9 |  | -9.2 |  | 1.7 | -1.3 | 0.5 | top, guide |  |
| 8 | The Lobotomizer (19324) | 0.0 | 5.2 | -3.6 |  | 1.7 | 1.7 | 1.7 | top, guide |  |
| 9 | Bonescraper (13368) | 9.5 |  | -10.5 |  | -1.0 | -1.5 | -1.2 | top, guide |  |
| 10 | Scout's Blade (19542) | 8.6 |  | -9.8 |  | -1.2 | -3.1 | -2.0 | top |  |
| 11 | King Mosh's Tooth (286613) | 11.3 |  | -12.5 |  | -1.2 | -3.0 | -2.0 | top, guide |  |
| 12 | Specter's Blade (18758) | 7.6 |  | -9.5 |  | -1.9 | -2.3 | -2.1 | top |  |
| 13 | Pip's Skinner (12709) | 6.3 |  | -8.8 |  | -2.5 | -2.8 | -2.6 | top, guide |  |
| 14 | Scarlet Kris (5267) | 6.9 |  | -10.6 |  | -3.7 | -5.2 | -4.4 | top, guide |  |
| 15 | Darrowspike (13984) | 0.0 | 6.4 | -10.7 |  | -4.3 | -4.3 | -4.3 | top |  |
| 16 | Frightalon (14024) | 6.3 |  | -11.9 |  | -5.6 | -5.9 | -5.7 | top, guide |  |
| 17 | Dark Whisper Blade (20720) | 1.3 |  | -8.0 |  | -6.7 | -6.8 | -6.7 | top |  |
| 18 | Bloodstrike Dagger of Power (15247, suffix 1558) | 7.6 |  | -17.2 |  | -9.6 | -10.0 | -9.7 | top |  |
| 18 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 7.9 |  | -17.2 |  | -9.2 | -10.5 | -9.8 | top |  |
| 19 | Tunnelweb Pincer (280085) | 8.6 |  | -19.3 |  | -10.7 | -13.1 | -11.6 | top |  |
| 20 | Demon Blade of Agility (15246, suffix 173) | 7.8 |  | -18.8 |  | -11.0 | -12.7 | -11.7 | top |  |
| 20 | Demon Blade of Power (15246, suffix 1558) | 7.6 |  | -18.8 |  | -11.2 | -11.6 | -11.3 | top |  |
| 21 | Keris of Zul'Serak (12582) | 0.0 | 1.5 | -12.6 |  | -11.2 | -11.2 | -11.2 | top |  |
| 32 | Enchanted Azsharite Felbane Dagger (10697) | 5.7 |  | -23.1 |  | -17.4 | -17.7 | -17.5 | unvalued: unmodelled use |  |
| 33 | Julie's Dagger (6660) | 0.0 |  | -18.1 |  | -18.1 | -18.1 | -18.1 | unvalued: unmodelled chance on hit |  |

## offhand (31 of 602 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Left Claw (18202) | 7.6 | 1.6 |  | 3.0 | 12.2 | 10.9 | 11.7 | top, current | yes |
| 2 | Ironwood Blade (279259) | 9.7 |  | -2.5 |  | 7.1 | 9.3 | 6.5 | top, guide |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 6.8 |  | -0.0 |  | 6.7 | 9.1 | 6.2 | top |  |
| 4 | Felstriker (12590) | 0.0 | 29.0 | -20.8 |  | 8.3 | 8.3 | 8.3 | top, current |  |
| 5 | Sacred Glade Talwar (278447) | 8.8 |  | -1.0 |  | 7.7 | 6.3 | 7.1 | top |  |
| 6 | Distracting Dagger (18392) | 5.6 |  | 1.6 |  | 7.3 | 6.9 | 7.5 | top, guide |  |
| 7 | Talon of Tor'Rel (280012) | 5.2 |  | 1.6 |  | 6.8 | 6.6 | 6.7 | top |  |
| 8 | Greenhammer (279261) | 12.1 |  | -7.1 |  | 5.0 | 6.2 | 4.0 | top, guide |  |
| 9 | Alcor's Sunrazor (14555) | 0.0 | 4.7 | 0.5 |  | 5.2 | 5.2 | 5.2 | top, guide |  |
| 10 | Bone Slicing Hatchet (18737) | 8.6 |  | -4.8 |  | 3.9 | 2.0 | 3.0 | top |  |
| 11 | Flurry Axe (871) | 0.0 | 11.4 | -7.7 |  | 3.7 | 3.7 | 3.7 | top |  |
| 12 | Stormwraith's Talon (278220) | 8.8 |  | -5.2 |  | 3.7 | 1.1 | 2.7 | top |  |
| 13 | Tooth of the Matriarch (280021) | 10.9 |  | -7.7 |  | 3.2 | 0.2 | 2.0 | top, guide |  |
| 14 | Shadowblade (2163) | 9.7 | 3.0 | -11.2 |  | 1.6 | 3.2 | 0.7 | top |  |
| 15 | Beastbreaker (278222) | 6.0 |  | -2.8 |  | 3.1 | 2.8 | 3.0 | top |  |
| 16 | Mirah's Song (15806) | 8.9 |  | -6.1 |  | 2.9 | 1.4 | 2.2 | top |  |
| 17 | King Mosh's Tooth (286613) | 11.3 |  | -8.6 |  | 2.7 | 0.9 | 1.9 | top, guide |  |
| 18 | Rumination (278218) | 6.3 |  | -3.7 |  | 2.6 | 2.3 | 2.5 | top |  |
| 19 | Bonescraper (13368) | 9.5 |  | -7.1 |  | 2.4 | 1.9 | 2.2 | top, guide |  |
| 20 | Scarlet Kris (5267) | 6.9 |  | -4.8 |  | 2.1 | 0.6 | 1.4 | top, guide |  |
| 21 | Lefty's Brass Knuckle (22317) | 10.5 |  | -8.6 |  | 1.9 | 0.0 | 1.1 | top |  |
| 22 | Heartseeker (12783) | 11.4 |  | -9.5 |  | 1.9 | -2.0 | 0.5 | guide |  |
| 23 | Argent Avenger (13246) | 4.4 | 6.1 | -9.2 |  | 1.3 | 1.1 | 1.2 | top |  |
| 33 | Frightalon (14024) | 6.3 |  | -7.9 |  | -1.6 | -1.9 | -1.7 | guide |  |
| 36 | The Lobotomizer (19324) | 0.0 | 3.1 | -6.1 |  | -3.0 | -3.0 | -3.0 | guide |  |
| 52 | Enchanted Azsharite Felbane Dagger (10697) | 5.7 |  | -11.5 |  | -5.8 | -6.1 | -5.9 | unvalued: unmodelled use |  |
| 81 | Julie's Dagger (6660) | 0.0 |  | -10.1 |  | -10.1 | -10.1 | -10.1 | unvalued: unmodelled chance on hit |  |
| 95 | Hurd Smasher (13198) | 0.0 |  | -12.1 |  | -12.1 | -12.1 | -12.1 | unvalued: unmodelled chance on hit |  |
| 114 | Jang'thraze the Protector (9380) | 0.0 |  | -14.4 |  | -14.4 | -14.4 | -14.4 | unvalued: unmodelled use, chance on hit |  |
| 126 | Fist of the Damned (10804) | 0.0 |  | -16.7 |  | -16.7 | -16.7 | -16.7 | unvalued: unmodelled chance on hit |  |
| 138 | Serenity (12781) | 0.0 |  | -19.9 |  | -19.9 | -19.9 | -19.9 | unvalued: unmodelled chance on hit |  |

## ranged (24 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 11.1 |  |  |  | 11.1 | 13.2 | 10.5 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 9.9 |  |  |  | 9.9 | 12.1 | 9.3 | top |  |
| 3 | Satyr's Bow (18323) | 7.7 |  |  |  | 7.7 | 10.0 | 7.2 | top, guide |  |
| 4 | Blackcrow (12651) | 7.8 |  |  |  | 7.8 | 9.5 | 7.1 | top, guide |  |
| 5 | Precisely Calibrated Boomstick (2100) | 8.9 |  |  |  | 8.9 | 6.3 | 7.9 | top, guide |  |
| 6 | Deep Jungle Rifle (280020) | 7.9 |  |  |  | 7.9 | 8.8 | 7.5 | top, guide |  |
| 7 | Bloodseeker (19107) | 7.3 |  |  |  | 7.3 | 6.1 | 6.8 | top, guide |  |
| 8 | Ancient Bone Bow (18680) | 7.2 |  |  |  | 7.2 | 5.6 | 6.5 | top |  |
| 9 | Assassin's Throwing Axe (21135) | 7.2 |  |  |  | 7.2 | 5.6 | 6.5 | top |  |
| 10 | Escape Plan (287026) | 7.2 |  |  |  | 7.2 | 5.6 | 6.5 | top |  |
| 11 | Truesight Rifle (280083) | 7.1 |  |  |  | 7.1 | 5.3 | 6.4 | top |  |
| 12 | Riphook (12653) | 7.0 |  |  |  | 7.0 | 6.6 | 6.8 | top |  |
| 13 | Eaglehorn Long Bow (13023) | 6.7 |  |  |  | 6.7 | 5.2 | 6.0 | top |  |
| 14 | Crystal Slugthrower (20722) | 6.5 |  |  |  | 6.5 | 6.1 | 6.3 | top |  |
| 15 | Guttbuster (13139) | 6.2 |  |  |  | 6.2 | 5.0 | 5.7 | top |  |
| 16 | Heartseeking Crossbow (13040) | 6.0 |  |  |  | 6.0 | 4.7 | 5.4 | top |  |
| 17 | Archstrike Bow of Power (15289, suffix 1555) | 5.7 |  |  |  | 5.7 | 5.4 | 5.6 | top |  |
| 17 | Archstrike Bow of the Tiger (15289, suffix 684) | 6.0 |  |  |  | 6.0 | 5.0 | 5.5 | top |  |
| 18 | Hawkeye Bow of Agility (15296, suffix 168) | 5.9 |  |  |  | 5.9 | 4.6 | 5.3 | top |  |
| 18 | Hawkeye Bow of Power (15296, suffix 1555) | 5.7 |  |  |  | 5.7 | 5.4 | 5.6 | top |  |
| 19 | Houndmaster's Rifle (11629) | 5.7 |  |  |  | 5.7 | 5.1 | 5.5 | top |  |
| 20 | Gryphonwing Long Bow (13022) | 5.4 |  |  |  | 5.4 | 4.2 | 4.8 | top |  |
| 22 | Blasthorn Bow of Power (15288, suffix 1554) | 5.1 |  |  |  | 5.1 | 4.8 | 5.0 | top |  |
| 24 | Burnside Rifle of Power (15324, suffix 1554) | 5.1 |  |  |  | 5.1 | 4.8 | 5.0 | top |  |

