# Shortlist: rogue_subtlety

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5e681216afc77613ca80`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.3% (above 8% hit).

Final set: hit 8.3% (above 8% hit).

Weights per point (the six largest):

- current: Crit 7.9578, Expertise 7.2694, Hit 5.5189, Agility 0.7324, Strength 0.4303, AttackPower 0.3983
- below 8% hit: Hit 9.4162, Expertise 8.5572, Crit 7.2248, Agility 0.7240, Strength 0.4222, AttackPower 0.3906
- above 8% hit: Crit 7.9893, Expertise 6.4610, Hit 5.4951, Agility 0.7380, Strength 0.4316, AttackPower 0.3993

## head (28 of 903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 19.5 |  |  |  | 19.5 | 26.5 | 19.5 | top, guide |  |
| 2 | Shadowcraft Cap (16707) | 18.0 |  |  | 7.4 | 25.4 | 25.2 | 25.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Scarlet Executioner's Guise (284086) | 18.6 |  |  |  | 18.6 | 24.3 | 18.6 | top |  |
| 4 | Eye of Rend (12587) | 21.8 |  |  |  | 21.8 | 22.5 | 21.8 | top, current |  |
| 5 | Adventurer's Bandana of Power (10261, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 6 | Supreme Crown of Power (15439, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 7 | Mighty Helmet of Power (10150, suffix 1573) | 21.5 |  |  |  | 21.5 | 21.1 | 21.6 | top |  |
| 8 | Nightshade Helmet of Power (10226, suffix 1573) | 21.5 |  |  |  | 21.5 | 21.1 | 21.6 | top |  |
| 9 | Grand Crown of Power (15193, suffix 1573) | 21.5 |  |  |  | 21.5 | 21.1 | 21.6 | top |  |
| 10 | Defias Enforcer's Mask (287019) | 20.0 |  |  |  | 20.0 | 21.0 | 19.2 | top, unvalued: set not in the sim |  |
| 11 | Peerless Headband of Power (15430, suffix 1572) | 20.7 |  |  |  | 20.7 | 20.3 | 20.8 | top |  |
| 12 | Deathmaw's Guise (282049) | 19.9 |  |  |  | 19.9 | 19.0 | 20.0 | top |  |
| 13 | Wanderer's Hat of Power (10111, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 14 | Praetorian Coif of Power (15185, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 15 | Horns of Varrox (280076) | 19.8 |  |  |  | 19.8 | 19.4 | 19.8 | top |  |
| 16 | Blue Suede Hat (252482) | 19.3 |  |  |  | 19.3 | 19.0 | 19.4 | top |  |
| 17 | Warbear Helm (252485) | 19.2 |  |  |  | 19.2 | 18.9 | 19.3 | top |  |
| 18 | Swashbuckler's Eyepatch of Power (10187, suffix 1570) | 19.1 |  |  |  | 19.1 | 18.7 | 19.2 | top |  |
| 19 | Jadefire Cap of Power (15391, suffix 1570) | 19.1 |  |  |  | 19.1 | 18.7 | 19.2 | top |  |
| 20 | Ghostshroud (11925) | 18.9 |  |  |  | 18.9 | 18.6 | 19.0 | top |  |
| 21 | Ragefury Eyepatch (11735) | 18.9 |  |  |  | 18.9 | 17.3 | 18.9 | top |  |
| 39 | Wildheart Cowl (16720) | 3.0 |  |  | 8.9 | 11.8 | 11.7 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | The Postmaster's Band (13390) | 0.4 |  |  | 1.1 | 1.5 | 1.5 | 1.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 70 | Dreadmist Mask (16698) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Crown (16693) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Crown (16686) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 15.3 |  |  |  | 15.3 | 19.0 | 15.3 | top, guide |  |
| 2 | Amulet of the Darkmoon (19491) | 18.6 |  |  |  | 18.6 | 18.3 | 18.7 | top, current |  |
| 3 | Mark of Fordring (15411) | 18.3 |  |  |  | 18.3 | 17.4 | 18.4 | top, guide |  |
| 4 | Pendant of Celerity (22340) | 12.8 |  |  |  | 12.8 | 16.7 | 12.9 | top, guide |  |
| 5 | Imperial Jewel (11933) | 13.0 |  |  |  | 13.0 | 12.8 | 13.1 | top, guide |  |
| 6 | Prismatic Pendant of Power (12048, suffix 1562) | 12.7 |  |  |  | 12.7 | 12.5 | 12.8 | top |  |
| 7 | Horn of Ve'han (275736) | 7.5 |  |  |  | 7.5 | 12.6 | 7.5 | top, guide |  |
| 8 | Star of Mystaria (12103) | 7.4 |  |  |  | 7.4 | 12.5 | 7.4 | top |  |
| 9 | Sentimental Locket (276740) | 8.5 |  |  |  | 8.5 | 12.4 | 8.5 | top, guide |  |
| 10 | Will of the Martyr (17044) | 12.3 |  |  |  | 12.3 | 12.1 | 12.4 | top |  |
| 11 | Vermilion Necklace of Power (12027, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 12 | Granite Necklace of Power (12036, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 13 | Jungle Necklace of Power (12046, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 14 | Scout's Medallion (19534) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 15 | Quicksilver Pendant of Power (12026, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 16 | Obsidian Pendant of Power (12035, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 17 | Swamp Pendant of Power (12045, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 18 | Evil Eye Pendant (18381) | 11.0 |  |  |  | 11.0 | 10.9 | 11.1 | top |  |
| 19 | Selenium Chain of the Tiger (12025, suffix 693) | 10.5 |  |  |  | 10.5 | 10.3 | 10.5 | top |  |
| 20 | Marble Necklace of the Tiger (12034, suffix 693) | 10.5 |  |  |  | 10.5 | 10.3 | 10.5 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | top |  |
| 22 | Fire Opal Necklace of the Tiger (11946, suffix 691) | 10.0 |  |  |  | 10.0 | 9.9 | 10.1 | top |  |
| 25 | Woven Ivy Necklace (19159) | 9.5 |  |  |  | 9.5 | 9.4 | 9.6 | top |  |
| 27 | Arctic Pendant of Power (12044, suffix 1558) | 9.6 |  |  |  | 9.6 | 9.4 | 9.6 | top |  |
| 53 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 56 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 65 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 88 | Courier's Clasp (279833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 92 | Demon Worshipper's Necklace (287035) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (28 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Spaulders (226826) | 20.5 |  |  | 7.1 | 27.6 | 29.7 | 27.7 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 2 | Defiler's Leather Shoulders (20194) | 25.8 |  |  | 2.5 | 28.3 | 27.9 | 28.4 | top |  |
| 3 | Darkspear Pauldrons (272105) | 28.2 |  |  |  | 28.2 | 27.2 | 28.4 | top |  |
| 4 | Shadowcraft Spaulders (16708) | 17.5 |  |  | 7.4 | 25.0 | 25.6 | 25.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Stormshroud Shoulders (15058) | 8.4 |  |  | 16.5 | 24.9 | 24.2 | 25.0 | top, guide |  |
| 6 | Truestrike Shoulders (12927) | 18.2 |  |  |  | 18.2 | 23.9 | 18.2 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 21.4 |  |  | 0.3 | 21.6 | 21.3 | 21.7 | top |  |
| 8 | Wyrmhide Spaulders (12082) | 13.1 |  |  |  | 13.1 | 18.8 | 13.0 | top, guide |  |
| 9 | Dark Warder's Pauldrons (22241) | 17.4 |  |  |  | 17.4 | 17.2 | 17.6 | top |  |
| 10 | Death's Clutch (14503) | 15.3 |  |  |  | 15.3 | 17.5 | 15.4 | top, guide |  |
| 11 | Wyrmtongue Shoulders (13358) | 17.2 |  |  |  | 17.2 | 17.0 | 17.3 | top |  |
| 12 | Adventurer's Shoulders of Power (10263, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 13 | Supreme Shoulders of Power (15441, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 14 | Spaulders of the Unseen (13116) | 16.4 |  |  |  | 16.4 | 16.2 | 16.5 | top |  |
| 15 | Mighty Spaulders of Power (10153, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 16 | Nightshade Spaulders of Power (10228, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 17 | Defias Enforcer's Shoulderpads (276741) | 15.6 |  |  |  | 15.6 | 15.0 | 15.7 | top, unvalued: set not in the sim |  |
| 18 | Peerless Shoulders of Power (15432, suffix 1565) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top |  |
| 18 | Peerless Shoulders of the Tiger (15432, suffix 705) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 19 | Grand Shoulders of Power (15693, suffix 1565) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top |  |
| 19 | Grand Shoulders of the Tiger (15693, suffix 705) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 20 | Atal'ai Spaulders of Agility (10783, suffix 362) | 14.6 |  |  |  | 14.6 | 14.5 | 14.8 | top |  |
| 21 | Golden Mantle of the Dawn (19058) | 14.4 |  |  |  | 14.4 | 14.2 | 14.5 | top |  |
| 41 | Wildheart Spaulders (16718) | 0.3 |  |  | 8.9 | 9.2 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Mantle (16701) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Mantle (16689) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Mantle (16695) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 17.0 |  |  |  | 17.0 | 20.6 | 17.0 | top, guide |  |
| 2 | Cape of the Black Baron (13340) | 19.0 |  |  |  | 19.0 | 18.7 | 19.1 | top, current |  |
| 3 | Deathguard's Cloak (20068) | 17.6 |  |  |  | 17.6 | 17.3 | 17.7 | top |  |
| 4 | Blackveil Cape (11626) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top, guide |  |
| 5 | Shifting Cloak (18511) | 12.7 |  |  |  | 12.7 | 12.6 | 12.8 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 7 | Master's Cloak of Power (10249, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 8 | Adventurer's Cape of Power (10258, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 9 | Masterwork Cape of Power (10267, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 10 | Supreme Cape of Power (15437, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 11 | Windserpent Scaled Cloak (284866) | 10.1 |  |  |  | 10.1 | 11.9 | 10.1 | top |  |
| 12 | Predator's Shroud (287044) | 11.5 |  |  |  | 11.5 | 11.3 | 11.6 | top |  |
| 13 | Horseman's Unyielding Shroud (284100) | 11.2 |  |  |  | 11.2 | 11.0 | 11.3 | top |  |
| 14 | Blisterbane Wrap (12552) | 11.1 |  |  |  | 11.1 | 11.0 | 11.2 | top |  |
| 15 | High Councillor's Cloak of Power (10138, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 16 | Mighty Cloak of Power (10148, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 17 | Mercurial Cloak of Power (10159, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 18 | Elegant Cloak of Power (10212, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 19 | Nightshade Cloak of Power (10224, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 20 | Eternal Cloak of Power (14331, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 21 | Magnificent Cloak of Power (15671, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 22 | Triumphant Cloak of Power (15681, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |

## chest (26 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 40.6 |  |  |  | 40.6 | 43.4 | 40.8 | top, current |  |
| 2 | Breastplate of Bloodthirst (12757) | 34.8 |  |  |  | 34.8 | 38.3 | 35.0 | top |  |
| 3 | Timbermaw Tunic (252484) | 35.3 |  |  |  | 35.3 | 34.2 | 35.5 | top, guide |  |
| 4 | Shadowcraft Tunic (16721) | 23.9 |  |  | 7.4 | 31.4 | 34.3 | 31.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Stormshroud Armor (15056) | 15.9 |  |  | 16.5 | 32.5 | 31.0 | 32.5 | top |  |
| 6 | Cadaverous Armor (14637) | 24.3 |  |  | 3.0 | 27.3 | 26.8 | 27.3 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 7 | Nightbrace Tunic (12603) | 24.7 |  |  |  | 24.7 | 24.2 | 24.8 | top |  |
| 8 | Mighty Tunic of Power (10151, suffix 1575) | 23.1 |  |  |  | 23.1 | 22.7 | 23.2 | top |  |
| 9 | Adventurer's Tunic of Power (10264, suffix 1575) | 23.1 |  |  |  | 23.1 | 22.7 | 23.2 | top |  |
| 10 | Supreme Breastplate of Power (15442, suffix 1575) | 23.1 |  |  |  | 23.1 | 22.7 | 23.2 | top |  |
| 11 | Defias Enforcer's Chest (287020) | 22.5 |  |  |  | 22.5 | 22.2 | 22.7 | top, unvalued: set not in the sim |  |
| 12 | Nightshade Tunic of Power (10220, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 13 | Grand Breastplate of Power (15195, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 14 | Peerless Armor of Power (15433, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 15 | Tombstone Breastplate (13944) | 21.5 |  |  |  | 21.5 | 19.9 | 21.6 | top, guide |  |
| 16 | Wanderer's Armor of Power (10105, suffix 1572) | 20.7 |  |  |  | 20.7 | 20.3 | 20.8 | top |  |
| 17 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 20.7 |  |  |  | 20.7 | 20.3 | 20.8 | top |  |
| 18 | Righteous Armor of Power (10070, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 19 | Praetorian Padded Armor of Power (15179, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 20 | Jadefire Chestguard of Power (15390, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 41 | Wildheart Vest (16706) | 0.5 |  |  | 8.9 | 9.3 | 9.3 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | The Postmaster's Tunic (13388) | 0.5 |  |  | 1.1 | 1.6 | 1.6 | 1.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 56 | Dreadmist Robe (16700) | 1.3 |  |  |  | 1.3 | 1.2 | 1.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Robe (16690) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Robes (16688) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (24 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 18.9 |  |  |  | 18.9 | 18.7 | 19.1 | top |  |
| 2 | Shadowcraft Bracers (16710) | 11.2 |  |  | 7.4 | 18.7 | 18.5 | 18.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Darkmantle Bracers (226830) | 11.4 |  |  | 7.1 | 18.4 | 18.3 | 18.5 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Bracers of the Eclipse (18375) | 17.2 |  |  |  | 17.2 | 16.9 | 17.3 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 16.6 |  |  |  | 16.6 | 16.4 | 16.7 | top |  |
| 6 | Deepfury Bracers (13120) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top, guide |  |
| 7 | Blackmist Armguards (12966) | 8.2 |  |  |  | 8.2 | 12.0 | 8.1 | top, guide |  |
| 8 | Mighty Armsplints of Power (10147, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 9 | Nightshade Armguards of Power (10223, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 10 | Adventurer's Bracers of Power (10256, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 11 | Darkwater Bracers of Power (10800, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 12 | Cinderhide Armsplints of Power (11764, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 13 | Supreme Bracers of Power (15436, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 14 | Warpwood Bracers (270124) | 11.6 |  |  |  | 11.6 | 11.5 | 11.7 | top |  |
| 15 | Wristguards of Renown (22204) | 11.6 |  |  |  | 11.6 | 11.4 | 11.6 | top, guide |  |
| 16 | Grand Armguards of Power (15188, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 17 | Peerless Bracers of Power (15425, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 18 | Wildheart Bracers (16714) | 2.2 |  |  | 8.9 | 11.0 | 11.0 | 11.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 10.5 |  |  |  | 10.5 | 10.3 | 10.5 | top |  |
| 20 | Swashbuckler's Bracers of Power (10184, suffix 1559) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 21 | Skulker's Leather Bracers (252540) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 41 | Magister's Bindings (16683) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Bracers (16703) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Devout Bracers (16697) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (28 of 889 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 13.5 |  |  | 16.5 | 30.0 | 33.2 | 30.0 | top, guide |  |
| 2 | Darkmantle Grips (226828) | 20.3 |  |  | 7.1 | 27.4 | 27.1 | 27.5 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Raider Gloves (272099) | 25.1 |  |  |  | 25.1 | 24.7 | 25.2 | top |  |
| 4 | Devilsaur Gauntlets (15063) | 19.4 |  |  | 5.5 | 25.0 | 24.0 | 25.0 | top, guide |  |
| 5 | Shadowcraft Gloves (16712) | 14.5 |  |  | 7.4 | 21.9 | 21.7 | 22.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Raider Gloves (272100) | 21.6 |  |  |  | 21.6 | 21.3 | 21.7 | top |  |
| 7 | Cadaverous Gloves (14640) | 17.9 |  |  | 3.0 | 20.9 | 20.5 | 20.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 8 | Timbermaw Brawlers (19049) | 19.6 |  |  |  | 19.6 | 19.3 | 19.7 | top, guide |  |
| 9 | Skul's Fingerbone Claws (13395) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 10 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 17.0 |  |  |  | 17.0 | 16.8 | 17.1 | top |  |
| 11 | Adventurer's Gloves of Power (10260, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 12 | Supreme Gloves of Power (15438, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 13 | Studded Timbermaw Brawlers (227809) | 16.4 |  |  |  | 16.4 | 16.2 | 16.5 | top |  |
| 14 | Mighty Gauntlets of Power (10149, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 14 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 15.8 |  |  |  | 15.8 | 15.6 | 15.9 | top |  |
| 15 | Grand Gauntlets of Power (15192, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 16 | Panic Hands (260211) | 15.6 |  |  |  | 15.6 | 15.4 | 15.7 | top |  |
| 17 | Nightshade Gloves of Power (10225, suffix 1565) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top |  |
| 17 | Nightshade Gloves of the Tiger (10225, suffix 705) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 18 | Peerless Gloves of Power (15429, suffix 1565) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top |  |
| 18 | Peerless Gloves of the Tiger (15429, suffix 705) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 19 | Gordok's Gloves (18368) | 14.9 |  |  |  | 14.9 | 14.1 | 15.0 | top |  |
| 20 | Skulker's Leather Gauntlets (252548) | 14.5 |  |  |  | 14.5 | 14.3 | 14.6 | top |  |
| 21 | Gloves of the Pathfinder (21319) | 14.4 |  |  |  | 14.4 | 14.2 | 14.5 | top |  |
| 47 | Dreadmist Wraps (16705) | 6.0 |  |  |  | 6.0 | 9.9 | 6.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Wildheart Gloves (16717) | 0.0 |  |  | 8.9 | 8.9 | 8.9 | 8.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Gloves (16684) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Gloves (16692) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (29 of 741 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 26.8 |  |  |  | 26.8 | 34.4 | 26.9 | top, guide |  |
| 2 | Darkmantle Belt (226832) | 17.2 |  |  | 7.1 | 24.3 | 24.1 | 24.4 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Defiler's Leather Girdle (20190) | 21.8 |  |  | 2.5 | 24.3 | 23.3 | 24.4 | top |  |
| 4 | Ferocity of the Timbermaw (227805) | 24.0 |  |  |  | 24.0 | 23.6 | 24.1 | top |  |
| 5 | Shadowcraft Belt (16713) | 14.5 |  |  | 7.4 | 21.9 | 21.7 | 22.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Might of the Timbermaw (19044) | 19.6 |  |  |  | 19.6 | 19.3 | 19.7 | top, guide |  |
| 7 | Cadaverous Belt (14636) | 16.4 |  |  | 3.0 | 19.4 | 19.1 | 19.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 8 | Belt of the Trickster (22325) | 16.4 |  |  |  | 16.4 | 16.2 | 16.6 | top, guide |  |
| 9 | Defiler's Leather Girdle (20193) | 16.1 |  |  |  | 16.1 | 15.3 | 16.2 | top |  |
| 10 | Adventurer's Belt of Power (10259, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 10 | Adventurer's Belt of the Tiger (10259, suffix 706) | 15.8 |  |  |  | 15.8 | 15.6 | 15.9 | top |  |
| 11 | Supreme Sash of Power (15434, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 11 | Supreme Sash of the Tiger (15434, suffix 706) | 15.8 |  |  |  | 15.8 | 15.6 | 15.9 | top |  |
| 12 | Cloudrunner Girdle (13252) | 15.8 |  |  |  | 15.8 | 15.6 | 15.9 | top, guide |  |
| 13 | Skulker's Leather Waistguard (252474) | 15.8 |  |  |  | 15.8 | 15.6 | 15.9 | top, guide |  |
| 14 | Girdle of Beastial Fury (11686) | 15.8 |  |  |  | 15.8 | 15.5 | 15.8 | top |  |
| 15 | Belt of Shadows (260196) | 15.4 |  |  |  | 15.4 | 15.2 | 15.5 | top |  |
| 16 | Prowler's Leather Waistguard (252473) | 15.2 |  |  |  | 15.2 | 15.0 | 15.3 | top |  |
| 17 | Mighty Girdle of Power (10145, suffix 1565) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top |  |
| 17 | Mighty Girdle of the Tiger (10145, suffix 705) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 18 | Nightshade Girdle of Power (10221, suffix 1565) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top |  |
| 18 | Nightshade Girdle of the Tiger (10221, suffix 705) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 19 | Serpentine Sash (13118) | 14.6 |  |  |  | 14.6 | 14.4 | 14.7 | top |  |
| 20 | Grand Belt of Power (15191, suffix 1564) | 14.3 |  |  |  | 14.3 | 14.1 | 14.4 | top |  |
| 43 | Wildheart Belt (16716) | 0.3 |  |  | 8.9 | 9.2 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defiler's Lizardhide Girdle (20171) | 8.2 |  |  | 0.3 | 8.5 | 7.7 | 8.5 | set partner |  |
| 68 | Dreadmist Belt (16702) | 0.5 |  |  |  | 0.5 | 0.5 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Magister's Belt (16685) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Belt (16696) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (25 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Pants (15057) | 15.9 |  |  | 16.5 | 32.5 | 31.0 | 32.5 | top, guide |  |
| 2 | Devilsaur Leggings (15062) | 26.7 |  |  | 5.5 | 32.2 | 31.1 | 32.3 | top, guide |  |
| 3 | Plaguehound Leggings (18736) | 27.8 |  |  |  | 27.8 | 31.5 | 28.0 | top, guide |  |
| 4 | Darkmantle Pants (226827) | 22.3 |  |  | 7.1 | 29.4 | 31.1 | 29.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Outrider's Leather Pants (22740) | 29.5 |  |  |  | 29.5 | 28.5 | 29.7 | top |  |
| 6 | Shadowcraft Pants (16709) | 18.8 |  |  | 7.4 | 26.3 | 26.0 | 26.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Blademaster Leggings (12963) | 23.0 |  |  |  | 23.0 | 26.0 | 23.1 | top, guide |  |
| 8 | Warbear Woolies (15065) | 25.7 |  |  |  | 25.7 | 25.3 | 25.8 | top |  |
| 9 | Cadaverous Leggings (14638) | 21.4 |  |  | 3.0 | 24.4 | 24.0 | 24.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 10 | Defias Enforcer's Legguards (276746) | 20.2 |  |  |  | 20.2 | 23.9 | 20.3 | top, guide: set not in the sim |  |
| 11 | Adventurer's Legguards of Power (10262, suffix 1575) | 23.1 |  |  |  | 23.1 | 22.7 | 23.2 | top |  |
| 12 | Mighty Leggings of Power (10152, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 13 | Nightshade Leggings of Power (10227, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 14 | Grand Legguards of Power (15194, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 15 | Supreme Leggings of Power (15440, suffix 1574) | 22.3 |  |  |  | 22.3 | 21.9 | 22.4 | top |  |
| 16 | Wanderer's Leggings of Power (10112, suffix 1572) | 20.7 |  |  |  | 20.7 | 20.3 | 20.8 | top |  |
| 17 | Peerless Leggings of Power (15431, suffix 1572) | 20.7 |  |  |  | 20.7 | 20.3 | 20.8 | top |  |
| 18 | Swashbuckler's Leggings of Power (10188, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 19 | Praetorian Leggings of Power (15186, suffix 1571) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 20 | Traveler's Leggings (8300) | 19.8 |  |  |  | 19.8 | 19.5 | 19.9 | top |  |
| 35 | Wildheart Kilt (16719) | 5.7 |  |  | 8.9 | 14.5 | 14.4 | 14.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Magister's Leggings (16687) | 5.4 |  |  |  | 5.4 | 8.9 | 5.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | The Postmaster's Trousers (13389) | 0.4 |  |  | 1.1 | 1.6 | 1.6 | 1.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 79 | Dreadmist Leggings (16699) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Skirt (16694) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (30 of 805 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 22.0 |  |  | 7.1 | 29.1 | 31.6 | 29.2 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 2 | Shadowcraft Boots (16711) | 17.4 |  |  | 7.4 | 24.8 | 25.8 | 24.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Drudge Boots (21532) | 18.8 |  |  |  | 18.8 | 18.5 | 18.9 | top |  |
| 4 | Defiler's Leather Boots (20186) | 15.8 |  |  | 2.5 | 18.3 | 18.0 | 18.4 | top |  |
| 5 | Dunestalker's Boots (20715) | 18.2 |  |  |  | 18.2 | 17.9 | 18.3 | top |  |
| 6 | Swiftwalker Boots (12553) | 17.8 |  |  |  | 17.8 | 17.6 | 18.0 | top, guide |  |
| 7 | Mongoose Boots (18506) | 17.2 |  |  |  | 17.2 | 17.0 | 17.3 | top, guide |  |
| 8 | Mighty Boots of Power (10146, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 9 | Adventurer's Boots of Power (10257, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 10 | Supreme Shoes of Power (15435, suffix 1567) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 11 | Apprentice's Protective Treads (280078) | 16.5 |  |  |  | 16.5 | 15.6 | 16.6 | top |  |
| 12 | Pads of the Dread Wolf (13210) | 16.4 |  |  |  | 16.4 | 16.1 | 16.5 | top, guide |  |
| 13 | Nightshade Boots of Power (10222, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 14 | Grand Boots of Power (15189, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 15 | Peerless Boots of Power (15426, suffix 1566) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top |  |
| 16 | Albino Crocscale Boots (17728) | 14.8 |  |  |  | 14.8 | 14.7 | 14.9 | top |  |
| 17 | Dawn Treaders (19052) | 14.8 |  |  |  | 14.8 | 14.6 | 14.9 | top |  |
| 18 | Skulker's Leather Boots (252469) | 14.6 |  |  |  | 14.6 | 14.4 | 14.7 | top |  |
| 19 | Hivethrasher's Boots (275615) | 14.3 |  |  |  | 14.3 | 14.1 | 14.4 | top |  |
| 20 | Wanderer's Boots of Power (10106, suffix 1564) | 14.3 |  |  |  | 14.3 | 14.1 | 14.4 | top |  |
| 21 | Praetorian Boots of Power (15181, suffix 1564) | 14.3 |  |  |  | 14.3 | 14.1 | 14.4 | top |  |
| 26 | Cadaverous Walkers (14641) | 10.3 |  |  | 3.0 | 13.3 | 13.1 | 13.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Defiler's Lizardhide Boots (20167) | 12.8 |  |  | 0.3 | 13.1 | 12.9 | 13.2 | set partner |  |
| 36 | Defias Enforcer's Prowlers (287021) | 11.7 |  |  |  | 11.7 | 11.5 | 11.8 | unvalued: set not in the sim |  |
| 50 | Wildheart Boots (16715) | 0.4 |  |  | 8.9 | 9.2 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | The Postmaster's Treads (13391) | 0.5 |  |  | 1.1 | 1.7 | 1.6 | 1.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 79 | Dreadmist Sandals (16704) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormcloth Boots (10039) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: set not in the sim |  |
| 93 | Devout Sandals (16691) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Boots (16682) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (26 of 798 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 19.4 |  |  |  | 19.4 | 22.5 | 19.4 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 16.1 |  |  |  | 16.1 | 19.8 | 16.1 | top, current |  |
| 3 | Blackstone Ring (17713) | 13.7 |  |  |  | 13.7 | 17.4 | 13.7 | top, guide |  |
| 4 | Tarnished Elven Ring (18500) | 12.8 |  |  |  | 12.8 | 16.7 | 12.9 | top, guide |  |
| 5 | Legionnaire's Band (19510) | 13.5 |  |  |  | 13.5 | 13.3 | 13.6 | top |  |
| 6 | Painweaver Band (13098) | 13.1 |  |  |  | 13.1 | 12.2 | 13.1 | top, guide |  |
| 7 | Opal Ring of the Tiger (11980, suffix 699) | 12.8 |  |  |  | 12.8 | 12.6 | 12.9 | top |  |
| 8 | Prismatic Band of Power (12017, suffix 1562) | 12.7 |  |  |  | 12.7 | 12.5 | 12.8 | top |  |
| 9 | Magma Forged Band (22255) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top |  |
| 10 | Peridot Circle of Power (11979, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 11 | Vermilion Band of Power (11992, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 12 | Granite Ring of Power (12005, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 13 | Jungle Ring of Power (12016, suffix 1561) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top |  |
| 14 | Innervating Band (18701) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 15 | Drakeclaw Band of the Tiger (10795, suffix 694) | 11.2 |  |  |  | 11.2 | 11.0 | 11.3 | top |  |
| 16 | Legionnaire's Band (19511) | 11.1 |  |  |  | 11.1 | 11.0 | 11.2 | top |  |
| 17 | Jasper Link of Power (11978, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 18 | Quicksilver Ring of Power (11991, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 19 | Obsidian Band of Power (12004, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 20 | Swamp Ring of Power (12015, suffix 1560) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 22 | Venomvessel Ring (280015) | 6.5 |  |  |  | 6.5 | 10.8 | 6.5 | guide |  |
| 33 | Rune Band of Wizardry (22339) | 5.8 |  |  |  | 5.8 | 9.7 | 5.8 | guide |  |
| 38 | Ring of Demonic Guile (18314) | 5.5 |  |  |  | 5.5 | 9.4 | 5.5 | guide |  |
| 44 | Don Mauricio's Band of Domination (22433) | 8.3 |  |  |  | 8.3 | 7.6 | 8.4 | guide |  |
| 66 | The Postmaster's Seal (13392) | 0.2 |  |  | 1.1 | 1.4 | 1.4 | 1.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 116 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 108 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, current |  |
| 2 | Blackhand's Breadth (13965) | 8.0 | 7.8 |  |  | 15.7 | 15.0 | 15.7 | top, guide |  |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 15.3 |  |  | 15.3 | 15.3 | 15.3 | top, current |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.9 |  |  | 14.9 | 14.9 | 14.9 | top |  |
| 5 | Behemoth Bones (280065) | 13.5 |  |  |  | 13.5 | 13.3 | 13.6 | top, guide |  |
| 6 | Cannonball Runner (13382) | 2.8 | 7.8 |  |  | 10.5 | 12.5 | 10.5 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 9.4 |  |  |  | 9.4 | 12.1 | 9.4 | top, conditional |  |
| 8 | Counterattack Lodestone (18537) | 11.9 |  |  |  | 11.9 | 11.7 | 12.0 | top, guide |  |
| 9 | Hand of Justice (11815) | 4.8 | 6.2 |  |  | 10.9 | 10.8 | 10.9 | top, guide |  |
| 10 | Adaptive Combat Assistant (272437) | 8.0 | 0.5 |  |  | 8.5 | 9.9 | 7.6 | top, guide |  |
| 11 | Smolderweb's Eye (13213) | 5.5 |  |  |  | 5.5 | 9.4 | 5.5 | top, guide |  |
| 12 | Royal Seal of Eldre'Thalas (18465) | 5.5 |  |  |  | 5.5 | 9.4 | 5.5 | top |  |
| 13 | Flamebreak Talisman (280071) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, conditional |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 15 | Thaelemaches' Talisman (276337) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top, guide |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top, conditional |  |
| 17 | Winds of Tanaris (286556) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 18 | Infernal Lasso (219345) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 24 | Jewel of the Guard Captain (270225) | 4.0 |  |  |  | 4.0 | 3.6 | 4.0 | conditional |  |
| 25 | Golden Banana (270226) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | conditional |  |
| 26 | Smokey's Lighter (13171) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | conditional |  |
| 28 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 29 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 37 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Briarwood Reed (12930) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 51 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 53 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Draconic Infused Emblem (22268) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 108 | Second Wind (11819) | 0.0 | -0.0 |  |  | -0.0 | -0.0 | -0.0 | conditional |  |

## mainhand (23 of 165 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 22.0 |  |  | 22.0 | 22.0 | 22.0 | top, current | yes |
| 2 | Heartseeker (12783) | 10.9 |  | 1.4 |  | 12.3 | 11.5 | 12.3 | top, guide |  |
| 3 | Glacial Blade (19099) | 7.3 | 2.1 | -4.7 |  | 4.7 | 4.6 | 4.7 | top |  |
| 4 | The Lobotomizer (19324) | 0.0 | 5.5 | -1.7 |  | 3.8 | 3.8 | 3.8 | top, guide |  |
| 5 | Shadowblade (2163) | 9.2 | 5.2 | -15.7 |  | -1.3 | 2.5 | -1.3 | top |  |
| 6 | Specter's Blade (18758) | 9.6 |  | -10.3 |  | -0.8 | -0.9 | -0.7 | top |  |
| 7 | Tooth of the Matriarch (280021) | 11.3 |  | -13.6 |  | -2.2 | -2.7 | -2.2 | top, guide |  |
| 8 | Scout's Blade (19542) | 9.7 |  | -13.9 |  | -4.2 | -4.4 | -4.2 | top |  |
| 9 | Barman Shanker (12791) | 0.0 | 5.3 | -12.9 |  | -7.6 | -7.6 | -7.6 | top |  |
| 10 | King Mosh's Tooth (286613) | 13.2 |  | -22.0 |  | -8.8 | -9.0 | -8.7 | top |  |
| 11 | Keris of Zul'Serak (12582) | 0.0 | 2.1 | -14.9 |  | -12.8 | -12.8 | -12.8 | top |  |
| 12 | The Shadowfoot Stabber (24222) | 7.5 |  | -21.6 |  | -14.2 | -14.3 | -14.1 | top |  |
| 13 | Demon Blade of Power (15246, suffix 1558) | 9.6 |  | -23.8 |  | -14.3 | -14.5 | -14.3 | top |  |
| 14 | Bloodstrike Dagger of Power (15247, suffix 1558) | 9.6 |  | -24.6 |  | -15.0 | -15.2 | -15.0 | top |  |
| 15 | Alcor's Sunrazor (14555) | 0.0 | 6.9 | -23.4 |  | -16.5 | -16.5 | -16.5 | top, guide |  |
| 16 | Scarlet Kris (5267) | 7.7 |  | -24.4 |  | -16.7 | -16.8 | -16.7 | top |  |
| 17 | Darrowspike (13984) | 0.0 | 6.3 | -24.2 |  | -17.9 | -17.9 | -17.9 | top |  |
| 18 | Bonescraper (13368) | 11.9 |  | -33.5 |  | -21.5 | -21.8 | -21.5 | top, guide |  |
| 19 | Fang of the Crystal Spider (13218) | 0.0 | 0.0 | -22.6 |  | -22.6 | -22.6 | -22.6 | top |  |
| 20 | Tunnelweb Pincer (280085) | 8.8 |  | -31.6 |  | -22.8 | -23.1 | -22.7 | top |  |
| 29 | Pip's Skinner (12709) | 8.0 |  | -35.9 |  | -27.9 | -28.1 | -27.9 | guide |  |
| 34 | Enchanted Azsharite Felbane Dagger (10697) | 7.2 |  | -42.0 |  | -34.8 | -34.9 | -34.8 | unvalued: unmodelled use |  |
| 43 | Julie's Dagger (6660) | 0.0 |  | -49.2 |  | -49.2 | -49.2 | -49.2 | unvalued: unmodelled chance on hit |  |

## offhand (33 of 588 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 5.8 |  |  |  | 5.8 | 6.5 | 5.4 | top, current | yes |
| 2 | Bonescraper (13368) | 11.9 |  | -8.3 |  | 3.7 | 3.5 | 3.7 | top, guide |  |
| 3 | Felstriker (12590) | 0.0 | 32.9 | -30.3 |  | 2.6 | 2.6 | 2.6 | top, current |  |
| 4 | Alcor's Sunrazor (14555) | 0.0 | 4.4 | -2.9 |  | 1.6 | 1.6 | 1.6 | top, guide |  |
| 5 | Lefty's Brass Knuckle (22317) | 12.2 |  | -11.3 |  | 0.9 | 0.8 | 1.0 | top |  |
| 6 | King Mosh's Tooth (286613) | 13.2 |  | -13.0 |  | 0.2 | 0.0 | 0.3 | top |  |
| 7 | Shadowblade (2163) | 9.2 | 2.9 | -16.4 |  | -4.3 | -0.4 | -4.3 | top |  |
| 8 | Frightalon (14024) | 8.0 |  | -8.7 |  | -0.8 | -0.9 | -0.7 | top |  |
| 9 | Flurry Axe (871) | 0.0 | 13.2 | -14.1 |  | -0.9 | -0.9 | -0.9 | top, guide |  |
| 10 | Talon of Tor'Rel (280012) | 6.6 |  | -7.9 |  | -1.4 | -1.5 | -1.3 | top, guide |  |
| 11 | Tooth of the Matriarch (280021) | 11.3 |  | -12.8 |  | -1.5 | -2.0 | -1.5 | top, guide |  |
| 12 | Scarlet Kris (5267) | 7.7 |  | -9.8 |  | -2.1 | -2.2 | -2.1 | top |  |
| 13 | The Jaw Breaker (22322) | 10.3 |  | -12.9 |  | -2.6 | -3.4 | -2.6 | top |  |
| 14 | Scout's Blade (19542) | 9.7 |  | -13.1 |  | -3.4 | -3.5 | -3.3 | top |  |
| 15 | Bone Slicing Hatchet (18737) | 9.7 |  | -13.8 |  | -4.1 | -4.2 | -4.0 | top |  |
| 16 | Glacial Blade (19099) | 7.3 | 1.2 | -12.8 |  | -4.3 | -4.3 | -4.2 | top |  |
| 17 | Heartseeker (12783) | 10.9 |  | -15.2 |  | -4.3 | -5.1 | -4.3 | top, guide |  |
| 18 | Specter's Blade (18758) | 9.6 |  | -14.0 |  | -4.4 | -4.6 | -4.4 | top |  |
| 19 | Mirah's Song (15806) | 10.5 |  | -14.9 |  | -4.5 | -4.6 | -4.4 | top, guide |  |
| 20 | Bloodstrike Dagger of Power (15247, suffix 1558) | 9.6 |  | -15.5 |  | -5.9 | -6.1 | -5.9 | top |  |
| 21 | Darrowspike (13984) | 0.0 | 3.7 | -9.6 |  | -5.9 | -5.9 | -5.9 | top |  |
| 23 | Argent Avenger (13246) | 5.6 | 7.7 | -19.8 |  | -6.5 | -6.6 | -6.5 | conditional |  |
| 24 | Enchanted Azsharite Felbane Dagger (10697) | 7.2 |  | -13.9 |  | -6.7 | -6.9 | -6.7 | unvalued: unmodelled use |  |
| 35 | The Lobotomizer (19324) | 0.0 | 2.9 | -12.0 |  | -9.1 | -9.1 | -9.1 | guide |  |
| 37 | Julie's Dagger (6660) | 0.0 |  | -9.4 |  | -9.4 | -9.4 | -9.4 | unvalued: unmodelled chance on hit |  |
| 46 | Hedgecutter (18498) | 2.6 | 1.7 | -16.3 |  | -12.1 | -12.1 | -12.1 | conditional |  |
| 57 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -13.4 |  | -13.4 | -13.4 | -13.4 | guide |  |
| 61 | Fiendish Machete (18310) | 10.8 |  | -24.8 |  | -14.0 | -14.2 | -14.0 | conditional |  |
| 66 | Hurd Smasher (13198) | 0.0 |  | -14.9 |  | -14.9 | -14.9 | -14.9 | unvalued: unmodelled chance on hit |  |
| 71 | Lightcrest Hammer (276419) | 0.0 | 8.6 | -23.7 |  | -15.1 | -15.1 | -15.1 | conditional |  |
| 95 | Fist of the Damned (10804) | 0.0 |  | -18.9 |  | -18.9 | -18.9 | -18.9 | unvalued: unmodelled chance on hit |  |
| 108 | Jang'thraze the Protector (9380) | 0.0 |  | -20.7 |  | -20.7 | -20.7 | -20.7 | unvalued: unmodelled use, chance on hit |  |
| 124 | Serenity (12781) | 0.0 |  | -25.1 |  | -25.1 | -25.1 | -25.1 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.1 |  |  |  | 7.1 | 11.0 | 7.1 | top, guide |  |
| 2 | Blackcrow (12651) | 7.2 |  |  |  | 7.2 | 10.6 | 7.2 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 8.5 |  |  |  | 8.5 | 10.4 | 8.5 | top, guide |  |
| 4 | Precisely Calibrated Boomstick (2100) | 9.1 |  |  |  | 9.1 | 8.7 | 9.2 | top, current |  |
| 5 | Riphook (12653) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top |  |
| 6 | Bloodseeker (19107) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top, guide |  |
| 7 | Crystal Slugthrower (20722) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top |  |
| 8 | Ancient Bone Bow (18680) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top |  |
| 9 | Assassin's Throwing Axe (21135) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top |  |
| 10 | Escape Plan (287026) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top |  |
| 11 | Eaglehorn Long Bow (13023) | 7.5 |  |  |  | 7.5 | 7.4 | 7.5 | top |  |
| 12 | Truesight Rifle (280083) | 7.3 |  |  |  | 7.3 | 6.9 | 7.3 | top |  |
| 13 | Guttbuster (13139) | 7.2 |  |  |  | 7.2 | 7.1 | 7.2 | top |  |
| 14 | Archstrike Bow of Power (15289, suffix 1555) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top |  |
| 15 | Hawkeye Bow of Power (15296, suffix 1555) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top |  |
| 16 | Houndmaster's Rifle (11629) | 7.0 |  |  |  | 7.0 | 6.9 | 7.0 | top |  |
| 17 | Heartseeking Crossbow (13040) | 6.7 |  |  |  | 6.7 | 6.7 | 6.8 | top |  |
| 18 | Blasthorn Bow of Power (15288, suffix 1554) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 19 | Burnside Rifle of Power (15324, suffix 1554) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 20 | Sharpshooter Harquebus of Power (15325, suffix 1554) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |

