# Shortlist: rogue_seal_fate_daggers

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d9736d95297f6bf7d055`, in 2m27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.8% (above 8% hit).

Final set: hit 10.8% (above 8% hit).

Weights per point (the six largest):

- current: Crit 7.4882, Expertise 6.8622, Hit 5.8617, Agility 0.6183, Strength 0.3549, AttackPower 0.3286
- below 8% hit: Hit 9.0006, Expertise 8.4957, Crit 5.4984, Agility 0.5427, Strength 0.3404, AttackPower 0.3152
- above 8% hit: Crit 7.9799, Expertise 6.7491, Hit 6.2530, Agility 0.6226, Strength 0.3509, AttackPower 0.3249

## head (31 of 903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 19.7 |  |  |  | 19.7 | 24.0 | 21.0 | top, guide |  |
| 2 | Shadowcraft Cap (16707) | 15.3 |  |  | 6.6 | 21.9 | 20.3 | 22.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Scarlet Executioner's Guise (284086) | 17.3 |  |  |  | 17.3 | 21.7 | 17.8 | top |  |
| 4 | Eye of Rend (12587) | 20.1 |  |  |  | 20.1 | 18.5 | 21.0 | top, current |  |
| 5 | Defias Enforcer's Mask (287019) | 17.5 |  |  |  | 17.5 | 18.7 | 17.2 | top, unvalued: set not in the sim |  |
| 6 | Supreme Crown of Power (15439, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 6 | Supreme Crown of the Tiger (15439, suffix 723) | 18.5 |  |  |  | 18.5 | 16.8 | 18.5 | top |  |
| 7 | Ragefury Eyepatch (11735) | 17.5 |  |  |  | 17.5 | 13.4 | 18.4 | top |  |
| 8 | Adventurer's Bandana of Power (10261, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 9 | Deathmaw's Guise (282049) | 17.6 |  |  |  | 17.6 | 14.4 | 18.2 | top |  |
| 10 | Mighty Helmet of Power (10150, suffix 1573) | 17.7 |  |  |  | 17.7 | 17.0 | 17.5 | top |  |
| 11 | Nightshade Helmet of Power (10226, suffix 1573) | 17.7 |  |  |  | 17.7 | 17.0 | 17.5 | top |  |
| 12 | Grand Crown of Power (15193, suffix 1573) | 17.7 |  |  |  | 17.7 | 17.0 | 17.5 | top |  |
| 13 | Peerless Headband of Power (15430, suffix 1572) | 17.1 |  |  |  | 17.1 | 16.4 | 16.9 | top |  |
| 14 | Helm of Fire (8348) | 10.9 | 5.8 |  |  | 16.7 | 15.4 | 16.8 | top |  |
| 15 | Horns of Varrox (280076) | 16.5 |  |  |  | 16.5 | 15.8 | 16.3 | top |  |
| 16 | Wanderer's Hat of Power (10111, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 17 | Praetorian Coif of Power (15185, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 18 | Warbear Helm (252485) | 16.3 |  |  |  | 16.3 | 14.9 | 16.3 | top |  |
| 19 | Blue Suede Hat (252482) | 16.2 |  |  |  | 16.2 | 14.7 | 16.2 | top |  |
| 20 | Ghostshroud (11925) | 16.0 |  |  |  | 16.0 | 14.4 | 16.0 | top |  |
| 21 | Swashbuckler's Eyepatch of Power (10187, suffix 1570) | 15.8 |  |  |  | 15.8 | 15.1 | 15.6 | top |  |
| 22 | Jadefire Cap of Power (15391, suffix 1570) | 15.8 |  |  |  | 15.8 | 15.1 | 15.6 | top |  |
| 23 | Tattered Leather Hood (18698) | 13.0 |  |  |  | 13.0 | 15.3 | 13.4 | top |  |
| 39 | Wildheart Cowl (16720) | 2.5 |  |  | 7.8 | 10.3 | 10.2 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | The Postmaster's Band (13390) | 0.4 |  |  | 1.2 | 1.6 | 1.5 | 1.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 70 | Dreadmist Mask (16698) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Crown (16693) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Crown (16686) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 14.0 |  |  |  | 14.0 | 16.8 | 14.3 | top, guide |  |
| 2 | Mark of Fordring (15411) | 16.0 |  |  |  | 16.0 | 13.7 | 16.4 | top, current |  |
| 3 | Amulet of the Darkmoon (19491) | 15.7 |  |  |  | 15.7 | 14.1 | 15.7 | top |  |
| 4 | Pendant of Celerity (22340) | 12.0 |  |  |  | 12.0 | 14.4 | 12.5 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 8.0 |  |  |  | 8.0 | 12.1 | 8.5 | top, guide |  |
| 6 | Star of Mystaria (12103) | 7.9 |  |  |  | 7.9 | 11.9 | 8.4 | top |  |
| 7 | Sentimental Locket (276740) | 8.3 |  |  |  | 8.3 | 11.4 | 8.7 | top, guide |  |
| 8 | Imperial Jewel (11933) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top, guide |  |
| 9 | Prismatic Pendant of Power (12048, suffix 1562) | 10.5 |  |  |  | 10.5 | 10.1 | 10.4 | top |  |
| 10 | Will of the Martyr (17044) | 10.2 |  |  |  | 10.2 | 9.8 | 10.1 | top |  |
| 11 | Vermilion Necklace of Power (12027, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 12 | Granite Necklace of Power (12036, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 13 | Jungle Necklace of Power (12046, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 14 | Scout's Medallion (19534) | 9.7 |  |  |  | 9.7 | 8.5 | 9.7 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 6.4 |  |  |  | 6.4 | 9.5 | 6.7 | top |  |
| 16 | Evil Eye Pendant (18381) | 9.3 |  |  |  | 9.3 | 8.1 | 9.3 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 6.1 |  |  |  | 6.1 | 9.2 | 6.5 | top |  |
| 18 | Quicksilver Pendant of Power (12026, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 19 | Obsidian Pendant of Power (12035, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 20 | Swamp Pendant of Power (12045, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 21 | Selenium Chain of the Tiger (12025, suffix 693) | 8.8 |  |  |  | 8.8 | 7.9 | 8.8 | top |  |
| 22 | Marble Necklace of Power (12034, suffix 1559) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | top |  |
| 22 | Marble Necklace of the Tiger (12034, suffix 693) | 8.8 |  |  |  | 8.8 | 7.9 | 8.8 | top |  |
| 23 | Artifact Seeker's Pendant (277202) | 8.7 |  |  |  | 8.7 | 7.9 | 8.7 | top |  |
| 24 | Fire Opal Necklace of the Tiger (11946, suffix 691) | 8.4 |  |  |  | 8.4 | 7.6 | 8.4 | top |  |
| 53 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 56 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 65 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 88 | Courier's Clasp (279833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 92 | Demon Worshipper's Necklace (287035) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (29 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 24.6 |  |  |  | 24.6 | 20.6 | 25.2 | top |  |
| 2 | Darkmantle Spaulders (226826) | 18.1 |  |  | 6.4 | 24.5 | 24.7 | 24.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Defiler's Leather Shoulders (20194) | 21.6 |  |  | 2.2 | 23.8 | 22.0 | 23.7 | top |  |
| 4 | Stormshroud Shoulders (15058) | 7.9 |  |  | 14.9 | 22.8 | 20.8 | 23.3 | top, guide |  |
| 5 | Shadowcraft Spaulders (16708) | 15.1 |  |  | 6.6 | 21.8 | 20.7 | 21.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Truestrike Shoulders (12927) | 17.1 |  |  |  | 17.1 | 21.4 | 17.5 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 17.9 |  |  | 0.4 | 18.3 | 17.0 | 18.2 | top |  |
| 8 | Wyrmhide Spaulders (12082) | 12.7 |  |  |  | 12.7 | 17.3 | 13.3 | top, guide |  |
| 9 | Dark Warder's Pauldrons (22241) | 14.7 |  |  |  | 14.7 | 13.2 | 14.7 | top |  |
| 10 | Wyrmtongue Shoulders (13358) | 14.6 |  |  |  | 14.6 | 12.8 | 14.7 | top |  |
| 11 | Death's Clutch (14503) | 13.6 |  |  |  | 13.6 | 14.6 | 13.9 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 13.9 |  |  |  | 13.9 | 12.2 | 14.0 | top |  |
| 13 | Adventurer's Shoulders of Power (10263, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 14 | Supreme Shoulders of Power (15441, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 15 | Defias Enforcer's Shoulderpads (276741) | 13.4 |  |  |  | 13.4 | 12.0 | 13.6 | top, unvalued: set not in the sim |  |
| 16 | Mighty Spaulders of Agility (10153, suffix 363) | 13.0 |  |  |  | 13.0 | 11.4 | 13.1 | top |  |
| 16 | Mighty Spaulders of Power (10153, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 17 | Nightshade Spaulders of Power (10228, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 18 | Peerless Shoulders of Power (15432, suffix 1565) | 12.5 |  |  |  | 12.5 | 12.0 | 12.3 | top |  |
| 18 | Peerless Shoulders of the Tiger (15432, suffix 705) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | top |  |
| 19 | Grand Shoulders of Power (15693, suffix 1565) | 12.5 |  |  |  | 12.5 | 12.0 | 12.3 | top |  |
| 19 | Grand Shoulders of the Tiger (15693, suffix 705) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | top |  |
| 20 | Atal'ai Spaulders of Agility (10783, suffix 362) | 12.4 |  |  |  | 12.4 | 10.9 | 12.5 | top |  |
| 23 | Swashbuckler's Shoulderpads of Power (10189, suffix 1564) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 39 | Wildheart Spaulders (16718) | 0.3 |  |  | 7.8 | 8.1 | 8.1 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Mantle (16701) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Mantle (16689) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Mantle (16695) | 0.2 |  |  |  | 0.2 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (25 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 15.4 |  |  |  | 15.4 | 18.1 | 15.6 | top, current |  |
| 2 | Cape of the Black Baron (13340) | 15.8 |  |  |  | 15.8 | 14.4 | 15.8 | top, guide |  |
| 3 | Deathguard's Cloak (20068) | 14.7 |  |  |  | 14.7 | 13.8 | 14.6 | top |  |
| 4 | Shifting Cloak (18511) | 10.8 |  |  |  | 10.8 | 9.5 | 10.9 | top, guide |  |
| 5 | Blackveil Cape (11626) | 10.8 |  |  |  | 10.8 | 9.6 | 10.8 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 10.2 |  |  |  | 10.2 | 9.0 | 10.3 | top, guide |  |
| 7 | Windserpent Scaled Cloak (284866) | 9.1 |  |  |  | 9.1 | 9.9 | 9.4 | top |  |
| 8 | Master's Cloak of Power (10249, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 9 | Adventurer's Cape of Power (10258, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 10 | Masterwork Cape of Power (10267, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 11 | Supreme Cape of Power (15437, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 12 | Predator's Shroud (287044) | 9.7 |  |  |  | 9.7 | 8.8 | 9.7 | top |  |
| 13 | Stalwart Cloak (272415) | 6.4 |  |  |  | 6.4 | 9.5 | 6.8 | top |  |
| 14 | Blisterbane Wrap (12552) | 9.4 |  |  |  | 9.4 | 8.2 | 9.4 | top |  |
| 15 | Horseman's Unyielding Shroud (284100) | 9.4 |  |  |  | 9.4 | 9.0 | 9.3 | top |  |
| 16 | Mighty Cloak of Agility (10148, suffix 267) | 9.3 |  |  |  | 9.3 | 8.1 | 9.3 | top |  |
| 17 | Mercurial Cloak of Agility (10159, suffix 267) | 9.3 |  |  |  | 9.3 | 8.1 | 9.3 | top |  |
| 18 | Dark Phantom Cape (13122) | 9.3 |  |  |  | 9.3 | 8.1 | 9.3 | top |  |
| 19 | Triumphant Cloak of Agility (15681, suffix 267) | 9.3 |  |  |  | 9.3 | 8.1 | 9.3 | top |  |
| 20 | High Councillor's Cloak of Power (10138, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 21 | Elegant Cloak of Power (10212, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 23 | Eternal Cloak of Power (14331, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 24 | Magnificent Cloak of Power (15671, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 25 | Cloak of Flames (3475) | 5.9 |  |  |  | 5.9 | 9.0 | 6.3 | top |  |
| 26 | Arcanoweave Cloak (272411) | 5.9 |  |  |  | 5.9 | 9.0 | 6.3 | top |  |

## chest (30 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 36.2 |  |  |  | 36.2 | 34.6 | 37.3 | top, current |  |
| 2 | Breastplate of Bloodthirst (12757) | 30.6 |  |  |  | 30.6 | 31.2 | 31.0 | top |  |
| 3 | Stormshroud Armor (15056) | 15.0 |  |  | 14.9 | 29.9 | 25.9 | 30.8 | top, guide |  |
| 4 | Timbermaw Tunic (252484) | 30.3 |  |  |  | 30.3 | 26.5 | 30.8 | top, guide |  |
| 5 | Shadowcraft Tunic (16721) | 21.3 |  |  | 6.6 | 27.9 | 28.4 | 28.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Cadaverous Armor (14637) | 20.1 |  |  | 3.0 | 23.1 | 22.3 | 22.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 7 | Tombstone Breastplate (13944) | 19.7 |  |  |  | 19.7 | 15.5 | 20.6 | top, guide |  |
| 8 | Nightbrace Tunic (12603) | 20.5 |  |  |  | 20.5 | 19.4 | 20.4 | top |  |
| 9 | Mighty Tunic of Power (10151, suffix 1575) | 19.1 |  |  |  | 19.1 | 18.3 | 18.8 | top |  |
| 10 | Adventurer's Tunic of Power (10264, suffix 1575) | 19.1 |  |  |  | 19.1 | 18.3 | 18.8 | top |  |
| 11 | Supreme Breastplate of Power (15442, suffix 1575) | 19.1 |  |  |  | 19.1 | 18.3 | 18.8 | top |  |
| 12 | Defias Enforcer's Chest (287020) | 19.0 |  |  |  | 19.0 | 17.1 | 19.0 | top, unvalued: set not in the sim |  |
| 13 | Nightshade Tunic of Power (10220, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 18.5 |  |  |  | 18.5 | 16.8 | 18.5 | top |  |
| 14 | Grand Breastplate of Power (15195, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 15 | Peerless Armor of Power (15433, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 16 | Wanderer's Armor of Power (10105, suffix 1572) | 17.1 |  |  |  | 17.1 | 16.4 | 16.9 | top |  |
| 17 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 17.1 |  |  |  | 17.1 | 16.4 | 16.9 | top |  |
| 18 | Robes of Dark Summons (280057) | 11.1 |  |  |  | 11.1 | 16.7 | 11.8 | top |  |
| 19 | Ghansurok Hide Tunic (275708) | 16.5 |  |  |  | 16.5 | 14.5 | 16.6 | top |  |
| 20 | Praetorian Padded Armor of Power (15179, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 20 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 16.5 |  |  |  | 16.5 | 15.0 | 16.5 | top |  |
| 21 | Righteous Armor of Power (10070, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 22 | Jadefire Chestguard of Power (15390, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 42 | Wildheart Vest (16706) | 0.5 |  |  | 7.8 | 8.3 | 8.2 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | The Postmaster's Tunic (13388) | 0.5 |  |  | 1.2 | 1.7 | 1.7 | 1.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 56 | Dreadmist Robe (16700) | 1.6 |  |  |  | 1.6 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Robe (16690) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Robes (16688) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (25 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowcraft Bracers (16710) | 9.5 |  |  | 6.6 | 16.2 | 15.0 | 16.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 2 | Darkmantle Bracers (226830) | 9.7 |  |  | 6.4 | 16.1 | 14.9 | 16.1 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Forest Stalker's Bracers (19587) | 16.0 |  |  |  | 16.0 | 14.3 | 16.0 | top |  |
| 4 | Bracers of the Eclipse (18375) | 14.4 |  |  |  | 14.4 | 13.3 | 14.4 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 14.0 |  |  |  | 14.0 | 12.5 | 14.0 | top |  |
| 6 | Blackmist Armguards (12966) | 8.1 |  |  |  | 8.1 | 11.2 | 8.5 | top, guide |  |
| 7 | Deepfury Bracers (13120) | 10.8 |  |  |  | 10.8 | 9.6 | 10.9 | top, guide |  |
| 8 | Mighty Armsplints of Power (10147, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 9 | Nightshade Armguards of Power (10223, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 10 | Adventurer's Bracers of Power (10256, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 11 | Darkwater Bracers of Power (10800, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 12 | Cinderhide Armsplints of Power (11764, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 13 | Supreme Bracers of Power (15436, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 14 | Wristguards of Renown (22204) | 9.8 |  |  |  | 9.8 | 8.8 | 9.8 | top, guide |  |
| 15 | Warpwood Bracers (270124) | 9.7 |  |  |  | 9.7 | 8.8 | 9.7 | top |  |
| 16 | Wildheart Bracers (16714) | 1.8 |  |  | 7.8 | 9.6 | 9.5 | 9.5 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Grand Armguards of Power (15188, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 18 | Peerless Bracers of Power (15425, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 19 | Wanderer's Bracers of Power (10107, suffix 1559) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | top |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 8.8 |  |  |  | 8.8 | 7.9 | 8.8 | top |  |
| 20 | Swashbuckler's Bracers of Power (10184, suffix 1559) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | top |  |
| 21 | Skulker's Leather Bracers (252540) | 8.3 |  |  |  | 8.3 | 7.5 | 8.3 | top |  |
| 41 | Magister's Bindings (16683) | 0.8 |  |  |  | 0.8 | 0.7 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Bracers (16703) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Devout Bracers (16697) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (28 of 889 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 13.3 |  |  | 14.9 | 28.2 | 29.4 | 29.1 | top, guide |  |
| 2 | Darkmantle Grips (226828) | 17.1 |  |  | 6.4 | 23.6 | 21.7 | 23.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Devilsaur Gauntlets (15063) | 17.0 |  |  | 5.9 | 22.9 | 20.5 | 23.3 | top, guide |  |
| 4 | Raider Gloves (272099) | 21.2 |  |  |  | 21.2 | 18.9 | 21.2 | top |  |
| 5 | Shadowcraft Gloves (16712) | 12.2 |  |  | 6.6 | 18.9 | 17.7 | 18.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Raider Gloves (272100) | 18.2 |  |  |  | 18.2 | 16.3 | 18.3 | top |  |
| 7 | Cadaverous Gloves (14640) | 14.8 |  |  | 3.0 | 17.8 | 17.2 | 17.6 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 8 | Timbermaw Brawlers (19049) | 16.4 |  |  |  | 16.4 | 15.1 | 16.4 | top, guide |  |
| 9 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 14.2 |  |  |  | 14.2 | 12.9 | 14.3 | top |  |
| 10 | Skul's Fingerbone Claws (13395) | 14.2 |  |  |  | 14.2 | 13.6 | 14.0 | top |  |
| 11 | Gordok's Gloves (18368) | 13.4 |  |  |  | 13.4 | 10.7 | 14.0 | top |  |
| 12 | Studded Timbermaw Brawlers (227809) | 13.8 |  |  |  | 13.8 | 12.7 | 13.8 | top |  |
| 13 | Adventurer's Gloves of Power (10260, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 14 | Supreme Gloves of Power (15438, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 15 | Mighty Gauntlets of Power (10149, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 15 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 13.3 |  |  |  | 13.3 | 12.0 | 13.3 | top |  |
| 16 | Panic Hands (260211) | 13.1 |  |  |  | 13.1 | 11.9 | 13.1 | top |  |
| 17 | Grand Gauntlets of Power (15192, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 18 | Nightshade Gloves of Power (10225, suffix 1565) | 12.5 |  |  |  | 12.5 | 12.0 | 12.3 | top |  |
| 18 | Nightshade Gloves of the Tiger (10225, suffix 705) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | top |  |
| 19 | Peerless Gloves of Power (15429, suffix 1565) | 12.5 |  |  |  | 12.5 | 12.0 | 12.3 | top |  |
| 19 | Peerless Gloves of the Tiger (15429, suffix 705) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | top |  |
| 20 | Skulker's Leather Gauntlets (252548) | 12.2 |  |  |  | 12.2 | 11.0 | 12.2 | top |  |
| 23 | Wanderer's Gloves of Power (10110, suffix 1564) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 36 | Dreadmist Wraps (16705) | 6.4 |  |  |  | 6.4 | 9.5 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Wildheart Gloves (16717) | 0.0 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Gloves (16684) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Gloves (16692) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 741 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 25.1 |  |  |  | 25.1 | 29.8 | 26.0 | top, current |  |
| 2 | Defiler's Leather Girdle (20190) | 18.9 |  |  | 2.2 | 21.1 | 18.6 | 21.4 | top |  |
| 3 | Darkmantle Belt (226832) | 14.6 |  |  | 6.4 | 21.0 | 19.5 | 21.0 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Ferocity of the Timbermaw (227805) | 20.1 |  |  |  | 20.1 | 18.4 | 20.0 | top |  |
| 5 | Shadowcraft Belt (16713) | 12.2 |  |  | 6.6 | 18.9 | 17.7 | 18.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Cadaverous Belt (14636) | 13.6 |  |  | 3.0 | 16.6 | 16.0 | 16.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 7 | Might of the Timbermaw (19044) | 16.4 |  |  |  | 16.4 | 15.1 | 16.4 | top, guide |  |
| 8 | Defiler's Leather Girdle (20193) | 14.3 |  |  |  | 14.3 | 12.0 | 14.7 | top |  |
| 9 | Mugger's Belt (18505) | 8.1 |  | 5.6 |  | 13.6 | 11.6 | 14.1 | top |  |
| 10 | Belt of the Trickster (22325) | 13.9 |  |  |  | 13.9 | 12.3 | 14.0 | top, guide |  |
| 11 | Skulker's Leather Waistguard (252474) | 13.3 |  |  |  | 13.3 | 12.0 | 13.3 | top, guide |  |
| 12 | Adventurer's Belt of Power (10259, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 12 | Adventurer's Belt of the Tiger (10259, suffix 706) | 13.3 |  |  |  | 13.3 | 12.0 | 13.3 | top |  |
| 13 | Cloudrunner Girdle (13252) | 13.3 |  |  |  | 13.3 | 12.0 | 13.3 | top, guide |  |
| 14 | Supreme Sash of Power (15434, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 14 | Supreme Sash of the Tiger (15434, suffix 706) | 13.3 |  |  |  | 13.3 | 12.0 | 13.3 | top |  |
| 15 | Girdle of Beastial Fury (11686) | 13.1 |  |  |  | 13.1 | 12.5 | 12.9 | top |  |
| 16 | Belt of Shadows (260196) | 12.9 |  |  |  | 12.9 | 11.7 | 12.9 | top |  |
| 17 | Prowler's Leather Waistguard (252473) | 12.8 |  |  |  | 12.8 | 11.6 | 12.8 | top |  |
| 18 | Mighty Girdle of Power (10145, suffix 1565) | 12.5 |  |  |  | 12.5 | 12.0 | 12.3 | top |  |
| 18 | Mighty Girdle of the Tiger (10145, suffix 705) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | top |  |
| 19 | Nightshade Girdle of Power (10221, suffix 1565) | 12.5 |  |  |  | 12.5 | 12.0 | 12.3 | top |  |
| 19 | Nightshade Girdle of the Tiger (10221, suffix 705) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | top |  |
| 20 | Serpentine Sash (13118) | 12.4 |  |  |  | 12.4 | 11.2 | 12.4 | top |  |
| 21 | Grand Belt of Power (15191, suffix 1564) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 36 | Defiler's Lizardhide Girdle (20171) | 7.8 |  |  | 0.4 | 8.1 | 6.1 | 8.6 | set partner |  |
| 45 | Wildheart Belt (16716) | 0.3 |  |  | 7.8 | 8.1 | 8.1 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Belt (16702) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Belt (16685) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Belt (16696) | 0.2 |  |  |  | 0.2 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (28 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Pants (15057) | 15.0 |  |  | 14.9 | 29.9 | 25.9 | 30.8 | top |  |
| 2 | Devilsaur Leggings (15062) | 23.1 |  |  | 5.9 | 28.9 | 26.3 | 29.2 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 25.8 |  |  |  | 25.8 | 21.6 | 26.4 | top, current |  |
| 4 | Darkmantle Pants (226827) | 19.5 |  |  | 6.4 | 26.0 | 25.5 | 26.3 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Plaguehound Leggings (18736) | 24.8 |  |  |  | 24.8 | 25.6 | 25.3 | top, guide |  |
| 6 | Shadowcraft Pants (16709) | 16.0 |  |  | 6.6 | 22.6 | 20.7 | 22.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Blademaster Leggings (12963) | 21.2 |  |  |  | 21.2 | 22.1 | 22.0 | top, guide |  |
| 8 | Warbear Woolies (15065) | 21.5 |  |  |  | 21.5 | 19.7 | 21.5 | top |  |
| 9 | Cadaverous Leggings (14638) | 17.8 |  |  | 3.0 | 20.8 | 20.0 | 20.6 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 10 | Defias Enforcer's Legguards (276746) | 18.2 |  |  |  | 18.2 | 19.9 | 18.7 | top, guide: set not in the sim |  |
| 11 | Adventurer's Legguards of Power (10262, suffix 1575) | 19.1 |  |  |  | 19.1 | 18.3 | 18.8 | top |  |
| 12 | Mighty Leggings of Power (10152, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 18.5 |  |  |  | 18.5 | 16.8 | 18.5 | top |  |
| 13 | Supreme Leggings of Power (15440, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 18.5 |  |  |  | 18.5 | 16.8 | 18.5 | top |  |
| 14 | Nightshade Leggings of Power (10227, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 15 | Grand Legguards of Power (15194, suffix 1574) | 18.4 |  |  |  | 18.4 | 17.7 | 18.2 | top |  |
| 16 | Wanderer's Leggings of Power (10112, suffix 1572) | 17.1 |  |  |  | 17.1 | 16.4 | 16.9 | top |  |
| 17 | Peerless Leggings of Power (15431, suffix 1572) | 17.1 |  |  |  | 17.1 | 16.4 | 16.9 | top |  |
| 18 | Traveler's Leggings (8300) | 16.5 |  |  |  | 16.5 | 15.0 | 16.5 | top |  |
| 19 | Swashbuckler's Leggings of Power (10188, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 20 | Praetorian Leggings of Power (15186, suffix 1571) | 16.4 |  |  |  | 16.4 | 15.8 | 16.2 | top |  |
| 22 | Dire Warbear Woolies (227804) | 13.3 |  |  |  | 13.3 | 15.6 | 13.7 | top |  |
| 34 | Wildheart Kilt (16719) | 4.8 |  |  | 7.8 | 12.6 | 12.4 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Magister's Leggings (16687) | 5.7 |  |  |  | 5.7 | 8.5 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | The Postmaster's Trousers (13389) | 0.5 |  |  | 1.2 | 1.6 | 1.6 | 1.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 79 | Dreadmist Leggings (16699) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Skirt (16694) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (31 of 805 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 19.5 |  |  | 6.4 | 25.9 | 26.3 | 26.3 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 2 | Shadowcraft Boots (16711) | 15.1 |  |  | 6.6 | 21.7 | 21.1 | 21.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Drudge Boots (21532) | 15.9 |  |  |  | 15.9 | 14.4 | 15.9 | top |  |
| 4 | Defiler's Leather Boots (20186) | 13.3 |  |  | 2.2 | 15.4 | 14.3 | 15.4 | top |  |
| 5 | Dunestalker's Boots (20715) | 15.3 |  |  |  | 15.3 | 13.7 | 15.4 | top |  |
| 6 | Apprentice's Protective Treads (280078) | 14.7 |  |  |  | 14.7 | 11.9 | 15.3 | top |  |
| 7 | Swiftwalker Boots (12553) | 15.1 |  |  |  | 15.1 | 13.4 | 15.1 | top, guide |  |
| 8 | Mongoose Boots (18506) | 14.6 |  |  |  | 14.6 | 12.8 | 14.7 | top, guide |  |
| 9 | Mighty Boots of Power (10146, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 10 | Adventurer's Boots of Power (10257, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 11 | Supreme Shoes of Power (15435, suffix 1567) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 12 | Pads of the Dread Wolf (13210) | 13.7 |  |  |  | 13.7 | 13.1 | 13.5 | top, guide |  |
| 13 | Nightshade Boots of Power (10222, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 14 | Grand Boots of Power (15189, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 15 | Peerless Boots of Power (15426, suffix 1566) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 16 | Albino Crocscale Boots (17728) | 12.6 |  |  |  | 12.6 | 11.0 | 12.6 | top |  |
| 17 | Dawn Treaders (19052) | 12.5 |  |  |  | 12.5 | 11.3 | 12.5 | top |  |
| 18 | Skulker's Leather Boots (252469) | 12.3 |  |  |  | 12.3 | 11.1 | 12.3 | top |  |
| 19 | Hivethrasher's Boots (275615) | 12.1 |  |  |  | 12.1 | 10.7 | 12.2 | top |  |
| 20 | Wanderer's Boots of Power (10106, suffix 1564) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 21 | Praetorian Boots of Power (15181, suffix 1564) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 22 | Prowler's Leather Boots (252468) | 11.8 |  |  |  | 11.8 | 10.7 | 11.7 | top |  |
| 23 | Cadaverous Walkers (14641) | 8.6 |  |  | 3.0 | 11.6 | 11.3 | 11.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 25 | Defiler's Lizardhide Boots (20167) | 10.8 |  |  | 0.4 | 11.2 | 10.3 | 11.2 | set partner |  |
| 36 | Defias Enforcer's Prowlers (287021) | 9.8 |  |  |  | 9.8 | 9.4 | 9.7 | unvalued: set not in the sim |  |
| 46 | Wildheart Boots (16715) | 0.4 |  |  | 7.8 | 8.2 | 8.1 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | The Postmaster's Treads (13391) | 0.5 |  |  | 1.2 | 1.7 | 1.7 | 1.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 80 | Dreadmist Sandals (16704) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormcloth Boots (10039) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: set not in the sim |  |
| 93 | Devout Sandals (16691) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Boots (16682) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (30 of 798 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 18.3 |  |  |  | 18.3 | 19.3 | 19.2 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 14.8 |  |  |  | 14.8 | 16.9 | 15.3 | top, current |  |
| 3 | Blackstone Ring (17713) | 12.7 |  |  |  | 12.7 | 15.5 | 13.0 | top, guide |  |
| 4 | Tarnished Elven Ring (18500) | 12.0 |  |  |  | 12.0 | 14.4 | 12.5 | top, guide |  |
| 5 | Painweaver Band (13098) | 11.8 |  |  |  | 11.8 | 9.6 | 12.2 | top, guide |  |
| 6 | Legionnaire's Band (19510) | 11.4 |  |  |  | 11.4 | 10.3 | 11.4 | top |  |
| 7 | Opal Ring of Power (11980, suffix 1562) | 10.5 |  |  |  | 10.5 | 10.1 | 10.4 | top |  |
| 7 | Opal Ring of the Tiger (11980, suffix 699) | 10.7 |  |  |  | 10.7 | 9.7 | 10.7 | top |  |
| 8 | Prismatic Band of Power (12017, suffix 1562) | 10.5 |  |  |  | 10.5 | 10.1 | 10.4 | top |  |
| 9 | Venomvessel Ring (280015) | 6.9 |  |  |  | 6.9 | 10.3 | 7.3 | top, guide |  |
| 10 | Magma Forged Band (22255) | 10.2 |  |  |  | 10.2 | 9.1 | 10.2 | top |  |
| 11 | Peridot Circle of Power (11979, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 12 | Vermilion Band of Power (11992, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 13 | Granite Ring of Power (12005, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 14 | Jungle Ring of Power (12016, suffix 1561) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top |  |
| 15 | Innervating Band (18701) | 9.6 |  |  |  | 9.6 | 8.5 | 9.7 | top |  |
| 16 | Don Rodrigo's Band (21563) | 9.0 |  |  |  | 9.0 | 6.9 | 9.5 | top |  |
| 17 | Drakeclaw Band of the Tiger (10795, suffix 694) | 9.4 |  |  |  | 9.4 | 8.5 | 9.4 | top |  |
| 18 | Legionnaire's Band (19511) | 9.3 |  |  |  | 9.3 | 8.5 | 9.3 | top |  |
| 19 | Signet of the Soulless Rider (284102) | 7.9 |  |  |  | 7.9 | 9.3 | 8.0 | top |  |
| 20 | Rune Band of Wizardry (22339) | 6.1 |  |  |  | 6.1 | 9.2 | 6.5 | top, guide |  |
| 21 | Jasper Link of Power (11978, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 22 | Quicksilver Ring of Power (11991, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 23 | Obsidian Band of Power (12004, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 24 | Swamp Ring of Power (12015, suffix 1560) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 26 | Ring of Demonic Guile (18314) | 5.9 |  |  |  | 5.9 | 9.0 | 6.3 | top, guide |  |
| 27 | Channeler's Ring (272406) | 5.9 |  |  |  | 5.9 | 9.0 | 6.3 | top |  |
| 37 | Don Mauricio's Band of Domination (22433) | 7.9 |  |  |  | 7.9 | 5.9 | 8.4 | guide |  |
| 66 | The Postmaster's Seal (13392) | 0.2 |  |  | 1.2 | 1.4 | 1.4 | 1.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 116 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 7.5 | 11.6 |  |  | 19.1 | 17.1 | 19.6 | top, current |  |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | top, current |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, conditional |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.9 |  |  | 14.9 | 14.9 | 14.9 | top |  |
| 5 | Cannonball Runner (13382) | 2.9 | 8.3 |  |  | 11.2 | 12.8 | 11.4 | top, guide |  |
| 6 | Hand of Justice (11815) | 3.9 | 7.9 |  |  | 11.8 | 11.7 | 11.8 | top, guide |  |
| 7 | Behemoth Bones (280065) | 11.2 |  |  |  | 11.2 | 10.7 | 11.0 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 8.7 |  |  |  | 8.7 | 10.7 | 8.9 | top, conditional |  |
| 9 | Adaptive Combat Assistant (272437) | 7.5 | 0.5 |  |  | 8.1 | 9.9 | 8.0 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 9.9 |  |  |  | 9.9 | 9.5 | 9.7 | top, guide |  |
| 11 | Smolderweb's Eye (13213) | 5.9 |  |  |  | 5.9 | 9.0 | 6.3 | top, guide |  |
| 12 | Royal Seal of Eldre'Thalas (18465) | 5.9 |  |  |  | 5.9 | 9.0 | 6.3 | top |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | top |  |
| 14 | Flamebreak Talisman (280071) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | top, conditional |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top, conditional |  |
| 16 | Infernal Lasso (219345) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 5.9 |  |  |  | 5.9 | 5.7 | 5.8 | top, guide |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 20 | Winds of Tanaris (286556) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top |  |
| 22 | Jewel of the Guard Captain (270225) | 3.7 |  |  |  | 3.7 | 2.7 | 4.0 | conditional |  |
| 25 | Smokey's Lighter (13171) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | conditional |  |
| 26 | Golden Banana (270226) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | conditional |  |
| 28 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 29 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Briarwood Reed (12930) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Draconic Infused Emblem (22268) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 92 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 107 | Second Wind (11819) | 0.0 | -0.0 |  |  | -0.0 | -0.0 | -0.0 | conditional |  |

## mainhand (22 of 165 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | top, current | yes |
| 2 | Heartseeker (12783) | 10.0 |  | -5.2 |  | 4.8 | 2.5 | 5.3 | top, guide |  |
| 3 | Alcor's Sunrazor (14555) | 0.0 | 7.1 | -3.2 |  | 3.9 | 3.9 | 3.9 | top, guide |  |
| 4 | Glacial Blade (19099) | 6.2 | 2.2 | -6.2 |  | 2.2 | 1.4 | 2.2 | top |  |
| 5 | Shadowblade (2163) | 9.0 | 5.1 | -15.1 |  | -1.0 | 1.7 | -0.6 | top |  |
| 6 | The Lobotomizer (19324) | 0.0 | 5.3 | -4.6 |  | 0.7 | 0.7 | 0.7 | top, guide |  |
| 7 | Tooth of the Matriarch (280021) | 9.9 |  | -10.0 |  | -0.1 | -1.8 | 0.2 | top, guide |  |
| 8 | King Mosh's Tooth (286613) | 11.1 |  | -12.3 |  | -1.2 | -2.2 | -1.2 | top, guide |  |
| 9 | Scout's Blade (19542) | 8.2 |  | -10.0 |  | -1.8 | -2.8 | -1.8 | top |  |
| 10 | Specter's Blade (18758) | 7.9 |  | -10.8 |  | -2.9 | -3.2 | -3.0 | top |  |
| 11 | Bonescraper (13368) | 9.9 |  | -13.7 |  | -3.8 | -4.2 | -3.9 | top, guide |  |
| 12 | Scarlet Kris (5267) | 6.6 |  | -11.5 |  | -5.0 | -5.8 | -4.9 | top, guide |  |
| 13 | Darrowspike (13984) | 0.0 | 6.3 | -11.3 |  | -5.0 | -5.0 | -5.0 | top |  |
| 14 | Pip's Skinner (12709) | 6.6 |  | -12.5 |  | -5.9 | -6.1 | -6.0 | top, guide |  |
| 15 | Frightalon (14024) | 6.6 |  | -15.2 |  | -8.6 | -8.9 | -8.7 | top, guide |  |
| 16 | Bloodstrike Dagger of Power (15247, suffix 1558) | 7.9 |  | -17.7 |  | -9.8 | -10.1 | -9.9 | top |  |
| 17 | Dark Whisper Blade (20720) | 0.2 |  | -11.1 |  | -10.9 | -10.9 | -10.9 | top |  |
| 18 | Tunnelweb Pincer (280085) | 7.8 |  | -19.0 |  | -11.1 | -12.5 | -10.9 | top |  |
| 19 | Demon Blade of Power (15246, suffix 1558) | 7.9 |  | -20.0 |  | -12.1 | -12.5 | -12.2 | top |  |
| 20 | Keris of Zul'Serak (12582) | 0.0 | 1.6 | -14.1 |  | -12.5 | -12.5 | -12.5 | top |  |
| 31 | Enchanted Azsharite Felbane Dagger (10697) | 5.9 |  | -24.2 |  | -18.3 | -18.6 | -18.4 | unvalued: unmodelled use |  |
| 35 | Julie's Dagger (6660) | 0.0 |  | -22.2 |  | -22.2 | -22.2 | -22.2 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 588 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 27.0 | -17.7 |  | 9.3 | 9.3 | 9.3 | top, current |  |
| 2 | Distracting Dagger (18392) | 5.3 |  |  |  | 5.3 | 5.9 | 5.2 | top, current | yes |
| 3 | Shadowblade (2163) | 9.0 | 3.3 | -9.7 |  | 2.6 | 5.3 | 3.0 | top |  |
| 4 | Alcor's Sunrazor (14555) | 0.0 | 4.7 | -0.3 |  | 4.4 | 4.4 | 4.4 | top, guide |  |
| 5 | Tooth of the Matriarch (280021) | 9.9 |  | -5.9 |  | 4.0 | 2.2 | 4.3 | top, guide |  |
| 6 | Talon of Tor'Rel (280012) | 5.4 |  | -1.8 |  | 3.7 | 3.4 | 3.6 | top |  |
| 7 | King Mosh's Tooth (286613) | 11.1 |  | -7.7 |  | 3.4 | 2.4 | 3.4 | top, guide |  |
| 8 | Lefty's Brass Knuckle (22317) | 10.3 |  | -8.0 |  | 2.3 | 1.2 | 2.3 | top |  |
| 9 | The Jaw Breaker (22322) | 9.5 |  | -7.8 |  | 1.6 | -0.4 | 2.1 | top |  |
| 10 | Scout's Blade (19542) | 8.2 |  | -6.3 |  | 1.9 | 1.0 | 2.0 | top |  |
| 11 | Heartseeker (12783) | 10.0 |  | -8.9 |  | 1.1 | -1.2 | 1.6 | top, guide |  |
| 12 | Glacial Blade (19099) | 6.2 | 1.4 | -6.1 |  | 1.5 | 0.7 | 1.5 | top |  |
| 13 | Bonescraper (13368) | 9.9 |  | -8.6 |  | 1.3 | 0.9 | 1.2 | top, guide |  |
| 14 | Bone Slicing Hatchet (18737) | 8.2 |  | -7.4 |  | 0.8 | -0.2 | 0.9 | top |  |
| 15 | Scarlet Kris (5267) | 6.6 |  | -6.0 |  | 0.6 | -0.2 | 0.6 | top, guide |  |
| 16 | Flurry Axe (871) | 0.0 | 13.2 | -13.3 |  | -0.1 | -0.1 | -0.1 | top |  |
| 17 | Dragon's Call (10847) | 0.0 | 7.9 | -8.5 |  | -0.5 | -0.5 | -0.5 | top |  |
| 18 | Argent Avenger (13246) | 4.6 | 6.4 | -11.6 |  | -0.6 | -0.8 | -0.6 | top, conditional |  |
| 19 | Mirah's Song (15806) | 8.8 |  | -9.5 |  | -0.7 | -1.5 | -0.7 | top |  |
| 20 | Specter's Blade (18758) | 7.9 |  | -8.6 |  | -0.7 | -1.1 | -0.8 | top |  |
| 21 | Cinderedge Crescent (280029) | 8.7 |  | -9.7 |  | -1.0 | -2.2 | -0.8 | top |  |
| 23 | The Lobotomizer (19324) | 0.0 | 3.2 | -5.4 |  | -2.1 | -2.1 | -2.1 | guide |  |
| 26 | Frightalon (14024) | 6.6 |  | -9.4 |  | -2.8 | -3.1 | -2.9 | guide |  |
| 27 | Lightcrest Hammer (276419) | 0.0 | 9.3 | -12.4 |  | -3.1 | -3.1 | -3.1 | conditional |  |
| 32 | Fiendish Machete (18310) | 9.0 |  | -13.7 |  | -4.7 | -5.3 | -4.8 | conditional |  |
| 47 | Enchanted Azsharite Felbane Dagger (10697) | 5.9 |  | -13.0 |  | -7.1 | -7.3 | -7.1 | unvalued: unmodelled use |  |
| 48 | Hedgecutter (18498) | 2.2 | 2.1 | -11.3 |  | -7.1 | -7.2 | -7.1 | conditional |  |
| 71 | Hurd Smasher (13198) | 0.0 |  | -10.3 |  | -10.3 | -10.3 | -10.3 | unvalued: unmodelled chance on hit |  |
| 77 | Julie's Dagger (6660) | 0.0 |  | -11.2 |  | -11.2 | -11.2 | -11.2 | unvalued: unmodelled chance on hit |  |
| 94 | Serenity (12781) | 0.0 |  | -13.4 |  | -13.4 | -13.4 | -13.4 | unvalued: unmodelled chance on hit |  |
| 112 | Fist of the Damned (10804) | 0.0 |  | -15.8 |  | -15.8 | -15.8 | -15.8 | unvalued: unmodelled chance on hit |  |
| 125 | Jang'thraze the Protector (9380) | 0.0 |  | -18.9 |  | -18.9 | -18.9 | -18.9 | unvalued: unmodelled use, chance on hit |  |

## ranged (20 of 327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.2 |  |  |  | 7.2 | 10.3 | 7.6 | top, guide |  |
| 2 | Blackcrow (12651) | 7.1 |  |  |  | 7.1 | 9.7 | 7.5 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 7.7 |  |  |  | 7.7 | 9.1 | 7.9 | top, guide |  |
| 4 | Precisely Calibrated Boomstick (2100) | 8.1 |  |  |  | 8.1 | 6.5 | 8.3 | top, current |  |
| 5 | Riphook (12653) | 7.2 |  |  |  | 7.2 | 6.9 | 7.1 | top |  |
| 6 | Bloodseeker (19107) | 7.2 |  |  |  | 7.2 | 6.5 | 7.2 | top, guide |  |
| 7 | Ancient Bone Bow (18680) | 6.8 |  |  |  | 6.8 | 6.0 | 6.8 | top |  |
| 8 | Assassin's Throwing Axe (21135) | 6.8 |  |  |  | 6.8 | 6.0 | 6.8 | top |  |
| 9 | Escape Plan (287026) | 6.8 |  |  |  | 6.8 | 6.0 | 6.8 | top |  |
| 10 | Truesight Rifle (280083) | 6.5 |  |  |  | 6.5 | 5.4 | 6.7 | top |  |
| 11 | Crystal Slugthrower (20722) | 6.7 |  |  |  | 6.7 | 6.4 | 6.6 | top |  |
| 12 | Eaglehorn Long Bow (13023) | 6.3 |  |  |  | 6.3 | 5.6 | 6.4 | top |  |
| 13 | Guttbuster (13139) | 6.0 |  |  |  | 6.0 | 5.4 | 6.0 | top |  |
| 14 | Archstrike Bow of Power (15289, suffix 1555) | 5.9 |  |  |  | 5.9 | 5.7 | 5.8 | top |  |
| 15 | Hawkeye Bow of Power (15296, suffix 1555) | 5.9 |  |  |  | 5.9 | 5.7 | 5.8 | top |  |
| 16 | Houndmaster's Rifle (11629) | 5.8 |  |  |  | 5.8 | 5.4 | 5.8 | top |  |
| 17 | Heartseeking Crossbow (13040) | 5.7 |  |  |  | 5.7 | 5.0 | 5.8 | top |  |
| 18 | Blasthorn Bow of Power (15288, suffix 1554) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top |  |
| 19 | Burnside Rifle of Power (15324, suffix 1554) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top |  |
| 20 | Sharpshooter Harquebus of Power (15325, suffix 1554) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top |  |

