# Shortlist: rogue_subtlety

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `484dcafa46582524ff5a`, in 2m27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 11.2% (above 8% hit).

Final set: hit 7.8% (below 8% hit).

Weights per point (the six largest):

- current: Crit 7.4776, Expertise 6.1910, Hit 5.8564, Agility 0.6430, Strength 0.3942, AttackPower 0.3517
- below 8% hit: Hit 7.4110, Crit 7.3934, Expertise 6.8418, Agility 0.6271, Strength 0.3815, AttackPower 0.3404
- above 8% hit: Crit 7.5038, Expertise 6.7065, Hit 6.0828, Agility 0.6387, Strength 0.3903, AttackPower 0.3481

## head (26 of 905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outlaw's Collar (279253) | 26.1 |  |  |  | 26.1 | 25.6 | 26.1 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 19.8 |  |  |  | 19.8 | 22.8 | 20.3 | top, guide |  |
| 3 | Shadowcraft Cap (16707) | 16.1 |  |  | 6.1 | 22.2 | 21.8 | 22.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Eye of Rend (12587) | 20.8 |  |  |  | 20.8 | 21.2 | 20.9 | top, guide |  |
| 5 | Scarlet Executioner's Guise (284086) | 18.2 |  |  |  | 18.2 | 20.3 | 18.5 | top |  |
| 6 | Supreme Crown of the Tiger (15439, suffix 723) | 19.7 |  |  |  | 19.7 | 19.2 | 19.6 | top |  |
| 7 | Adventurer's Bandana of Power (10261, suffix 1574) | 19.7 |  |  |  | 19.7 | 19.1 | 19.5 | top |  |
| 8 | Mighty Helmet of Power (10150, suffix 1573) | 19.0 |  |  |  | 19.0 | 18.4 | 18.8 | top |  |
| 9 | Nightshade Helmet of Power (10226, suffix 1573) | 19.0 |  |  |  | 19.0 | 18.4 | 18.8 | top |  |
| 10 | Grand Crown of Power (15193, suffix 1573) | 19.0 |  |  |  | 19.0 | 18.4 | 18.8 | top |  |
| 11 | Peerless Headband of Power (15430, suffix 1572) | 18.3 |  |  |  | 18.3 | 17.7 | 18.1 | top |  |
| 12 | Defias Enforcer's Mask (287019) | 17.7 |  |  |  | 17.7 | 17.9 | 18.0 | top, unvalued: set not in the sim |  |
| 13 | Deathmaw's Guise (282049) | 18.0 |  |  |  | 18.0 | 17.7 | 18.0 | top |  |
| 14 | Ragefury Eyepatch (11735) | 17.8 |  |  |  | 17.8 | 17.5 | 17.8 | top |  |
| 15 | Horns of Varrox (280076) | 17.7 |  |  |  | 17.7 | 17.1 | 17.5 | top |  |
| 16 | Warbear Helm (252485) | 17.6 |  |  |  | 17.6 | 17.1 | 17.4 | top |  |
| 17 | Wanderer's Hat of Power (10111, suffix 1571) | 17.6 |  |  |  | 17.6 | 17.0 | 17.4 | top |  |
| 18 | Praetorian Coif of Power (15185, suffix 1571) | 17.6 |  |  |  | 17.6 | 17.0 | 17.4 | top |  |
| 19 | Blue Suede Hat (252482) | 17.3 |  |  |  | 17.3 | 16.8 | 17.2 | top |  |
| 20 | Helm of Fire (8348) | 11.4 | 5.7 |  |  | 17.1 | 16.8 | 17.0 | top |  |
| 40 | Wildheart Cowl (16720) | 3.1 |  |  | 7.5 | 10.7 | 10.5 | 10.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Mask (16698) | 1.5 |  |  | 0.4 | 1.9 | 1.7 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Magister's Crown (16686) | 1.1 |  |  | 0.4 | 1.5 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Devout Crown (16693) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (25 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mark of Fordring (15411) | 16.6 |  |  |  | 16.6 | 16.2 | 16.6 | top, guide |  |
| 2 | Amulet of the Darkmoon (19491) | 16.6 |  |  |  | 16.6 | 16.2 | 16.5 | top, current | yes |
| 3 | Beads of Ogre Might (22150) | 14.6 |  |  |  | 14.6 | 15.9 | 14.8 | top, guide |  |
| 4 | Pendant of Celerity (22340) | 12.3 |  |  |  | 12.3 | 13.7 | 12.5 | top, guide |  |
| 5 | Imperial Jewel (11933) | 11.6 |  |  |  | 11.6 | 11.2 | 11.5 | top, guide |  |
| 6 | Prismatic Pendant of Power (12048, suffix 1562) | 11.3 |  |  |  | 11.3 | 10.9 | 11.1 | top |  |
| 7 | Will of the Martyr (17044) | 11.0 |  |  |  | 11.0 | 10.6 | 10.9 | top |  |
| 8 | Vermilion Necklace of Power (12027, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 9 | Granite Necklace of Power (12036, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 10 | Jungle Necklace of Power (12046, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 11 | Scout's Medallion (19534) | 10.1 |  |  |  | 10.1 | 9.8 | 10.0 | top |  |
| 12 | Sentimental Locket (276740) | 8.6 |  |  |  | 8.6 | 10.1 | 8.8 | top, guide |  |
| 13 | Horn of Ve'han (275736) | 8.1 |  |  |  | 8.1 | 10.1 | 8.4 | top, guide |  |
| 14 | Star of Mystaria (12103) | 7.9 |  |  |  | 7.9 | 9.9 | 8.2 | top |  |
| 15 | Quicksilver Pendant of Power (12026, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 16 | Obsidian Pendant of Power (12035, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 17 | Swamp Pendant of Power (12045, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 18 | Evil Eye Pendant (18381) | 9.6 |  |  |  | 9.6 | 9.4 | 9.6 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 9.3 |  |  |  | 9.3 | 9.1 | 9.2 | top |  |
| 20 | Selenium Chain of the Tiger (12025, suffix 693) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 21 | Marble Necklace of the Tiger (12034, suffix 693) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 22 | Fire Opal Necklace of the Tiger (11946, suffix 691) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | top |  |
| 69 | Lei of Lilies (1315) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 70 | Drakefire Amulet (16309) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | guide |  |
| 77 | Lady Alizabeth's Pendant (13002) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | guide |  |

## shoulder (25 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 25.4 |  |  |  | 25.4 | 24.8 | 25.3 | top, current |  |
| 2 | Defiler's Leather Shoulders (20194) | 22.9 |  |  | 2.4 | 25.3 | 24.6 | 25.1 | top |  |
| 3 | Darkmantle Spaulders (226826) | 18.8 |  |  | 5.7 | 24.4 | 25.0 | 24.5 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Shadowcraft Spaulders (16708) | 15.7 |  |  | 6.1 | 21.8 | 21.7 | 21.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Stormshroud Shoulders (15058) | 8.0 |  |  | 13.3 | 21.4 | 21.2 | 21.4 | top, guide |  |
| 6 | Truestrike Shoulders (12927) | 17.7 |  |  |  | 17.7 | 19.7 | 17.9 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 19.0 |  |  | 0.3 | 19.3 | 18.7 | 19.1 | top |  |
| 8 | Dark Warder's Pauldrons (22241) | 15.6 |  |  |  | 15.6 | 15.2 | 15.5 | top |  |
| 9 | Wyrmtongue Shoulders (13358) | 15.3 |  |  |  | 15.3 | 14.9 | 15.1 | top |  |
| 10 | Wyrmhide Spaulders (12082) | 13.0 |  |  |  | 13.0 | 15.2 | 13.3 | top, guide |  |
| 11 | Death's Clutch (14503) | 14.3 |  |  |  | 14.3 | 15.0 | 14.4 | top, guide |  |
| 12 | Adventurer's Shoulders of Power (10263, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 13 | Supreme Shoulders of Power (15441, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 14 | Spaulders of the Unseen (13116) | 14.5 |  |  |  | 14.5 | 14.1 | 14.4 | top |  |
| 15 | Defias Enforcer's Shoulderpads (276741) | 14.2 |  |  |  | 14.2 | 13.8 | 14.1 | top, unvalued: set not in the sim |  |
| 16 | Mighty Spaulders of Power (10153, suffix 1566) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | top |  |
| 17 | Nightshade Spaulders of Power (10228, suffix 1566) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | top |  |
| 18 | Peerless Shoulders of the Tiger (15432, suffix 705) | 13.5 |  |  |  | 13.5 | 13.1 | 13.4 | top |  |
| 19 | Grand Shoulders of the Tiger (15693, suffix 705) | 13.5 |  |  |  | 13.5 | 13.1 | 13.4 | top |  |
| 20 | Golden Mantle of the Dawn (19058) | 13.1 |  |  |  | 13.1 | 12.7 | 13.0 | top |  |
| 39 | Wildheart Spaulders (16718) | 0.8 |  |  | 7.5 | 8.4 | 8.3 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Mantle (16701) | 1.3 |  |  | 0.4 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Mantle (16689) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 16.1 |  |  |  | 16.1 | 17.3 | 16.2 | top, guide |  |
| 2 | Cape of the Black Baron (13340) | 16.7 |  |  |  | 16.7 | 16.2 | 16.5 | top, current | yes |
| 3 | Deathguard's Cloak (20068) | 15.7 |  |  |  | 15.7 | 15.2 | 15.5 | top |  |
| 4 | Blackveil Cape (11626) | 11.4 |  |  |  | 11.4 | 11.1 | 11.3 | top, guide |  |
| 5 | Shifting Cloak (18511) | 11.3 |  |  |  | 11.3 | 11.0 | 11.2 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 10.7 |  |  |  | 10.7 | 10.4 | 10.6 | top, guide |  |
| 7 | Master's Cloak of Power (10249, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 8 | Adventurer's Cape of Power (10258, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 9 | Masterwork Cape of Power (10267, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 10 | Supreme Cape of Power (15437, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 11 | Predator's Shroud (287044) | 10.3 |  |  |  | 10.3 | 10.0 | 10.2 | top |  |
| 12 | Horseman's Unyielding Shroud (284100) | 10.1 |  |  |  | 10.1 | 9.7 | 10.0 | top, unvalued: set not in the sim |  |
| 13 | Windserpent Scaled Cloak (284866) | 9.4 |  |  |  | 9.4 | 10.0 | 9.4 | top |  |
| 14 | High Councillor's Cloak of Power (10138, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 15 | Mighty Cloak of Power (10148, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 16 | Mercurial Cloak of Power (10159, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 17 | Elegant Cloak of Power (10212, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 18 | Nightshade Cloak of Power (10224, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 19 | Eternal Cloak of Power (14331, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 20 | Magnificent Cloak of Power (15671, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 21 | Triumphant Cloak of Power (15681, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 22 | Blisterbane Wrap (12552) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |

## chest (25 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 37.1 |  |  |  | 37.1 | 38.0 | 37.2 | top, current | yes |
| 2 | Timbermaw Tunic (252484) | 32.1 |  |  |  | 32.1 | 31.3 | 31.9 | top, guide |  |
| 3 | Shadowcraft Tunic (16721) | 22.0 |  |  | 6.1 | 28.1 | 28.9 | 28.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Stormshroud Armor (15056) | 15.0 |  |  | 13.3 | 28.3 | 28.1 | 28.3 | top |  |
| 5 | Cadaverous Armor (14637) | 21.6 |  |  | 2.6 | 24.2 | 23.5 | 24.0 | top |  |
| 6 | Nightbrace Tunic (12603) | 21.9 |  |  |  | 21.9 | 21.2 | 21.7 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 21.0 |  |  |  | 21.0 | 20.6 | 21.0 | top |  |
| 8 | Mighty Tunic of Power (10151, suffix 1575) | 20.4 |  |  |  | 20.4 | 19.7 | 20.2 | top |  |
| 9 | Adventurer's Tunic of Power (10264, suffix 1575) | 20.4 |  |  |  | 20.4 | 19.7 | 20.2 | top |  |
| 10 | Supreme Breastplate of Power (15442, suffix 1575) | 20.4 |  |  |  | 20.4 | 19.7 | 20.2 | top |  |
| 11 | Tombstone Breastplate (13944) | 20.2 |  |  |  | 20.2 | 19.9 | 20.2 | top, guide |  |
| 12 | Defias Enforcer's Chest (287020) | 20.2 |  |  |  | 20.2 | 19.6 | 20.0 | top, unvalued: set not in the sim |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 19.7 |  |  |  | 19.7 | 19.2 | 19.6 | top |  |
| 14 | Grand Breastplate of Power (15195, suffix 1574) | 19.7 |  |  |  | 19.7 | 19.1 | 19.5 | top |  |
| 15 | Peerless Armor of Power (15433, suffix 1574) | 19.7 |  |  |  | 19.7 | 19.1 | 19.5 | top |  |
| 16 | Wanderer's Armor of Power (10105, suffix 1572) | 18.3 |  |  |  | 18.3 | 17.7 | 18.1 | top |  |
| 17 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 18.3 |  |  |  | 18.3 | 17.7 | 18.1 | top |  |
| 18 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 17.6 |  |  |  | 17.6 | 17.1 | 17.5 | top |  |
| 19 | Righteous Armor of Power (10070, suffix 1571) | 17.6 |  |  |  | 17.6 | 17.0 | 17.4 | top |  |
| 20 | Jadefire Chestguard of Power (15390, suffix 1571) | 17.6 |  |  |  | 17.6 | 17.0 | 17.4 | top |  |
| 41 | Wildheart Vest (16706) | 0.8 |  |  | 7.5 | 8.4 | 8.3 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Robe (16700) | 1.4 |  |  | 0.4 | 1.8 | 1.7 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Magister's Robes (16688) | 1.1 |  |  | 0.4 | 1.5 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Devout Robe (16690) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (24 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 16.9 |  |  |  | 16.9 | 16.5 | 16.8 | top, current |  |
| 2 | Shadowcraft Bracers (16710) | 10.0 |  |  | 6.1 | 16.1 | 15.8 | 16.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Darkmantle Bracers (226830) | 10.1 |  |  | 5.7 | 15.8 | 15.5 | 15.7 | top, guide: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Bracers of the Eclipse (18375) | 15.3 |  |  |  | 15.3 | 14.8 | 15.1 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 14.8 |  |  |  | 14.8 | 14.4 | 14.7 | top |  |
| 6 | Deepfury Bracers (13120) | 11.4 |  |  |  | 11.4 | 11.1 | 11.3 | top, guide |  |
| 7 | Mighty Armsplints of Power (10147, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 8 | Nightshade Armguards of Power (10223, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 9 | Adventurer's Bracers of Power (10256, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 10 | Darkwater Bracers of Power (10800, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 11 | Cinderhide Armsplints of Power (11764, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 12 | Supreme Bracers of Power (15436, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 13 | Wristguards of Renown (22204) | 10.4 |  |  |  | 10.4 | 10.1 | 10.3 | top, guide |  |
| 14 | Warpwood Bracers (270124) | 10.4 |  |  |  | 10.4 | 10.1 | 10.3 | top |  |
| 15 | Blackmist Armguards (12966) | 8.4 |  |  |  | 8.4 | 9.9 | 8.6 | top, guide |  |
| 16 | Grand Armguards of Power (15188, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 17 | Peerless Bracers of Power (15425, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 18 | Wildheart Bracers (16714) | 2.1 |  |  | 7.5 | 9.7 | 9.6 | 9.7 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 20 | Swashbuckler's Bracers of Power (10184, suffix 1559) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top |  |
| 21 | Skulker's Leather Bracers (252540) | 8.8 |  |  |  | 8.8 | 8.6 | 8.7 | top |  |
| 44 | Dreadmist Bracers (16703) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Magister's Bindings (16683) | 0.6 |  |  | 0.4 | 1.0 | 0.9 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Bracers (16697) | 0.6 |  |  | 0.4 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (24 of 889 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 13.3 |  |  | 13.3 | 26.7 | 28.1 | 26.9 | top, guide |  |
| 2 | Devilsaur Gauntlets (15063) | 17.7 |  |  | 6.2 | 24.0 | 23.6 | 23.9 | top, current |  |
| 3 | Darkmantle Grips (226828) | 18.1 |  |  | 5.7 | 23.8 | 23.3 | 23.6 | top, guide: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Raider Gloves (272099) | 22.4 |  |  |  | 22.4 | 21.8 | 22.2 | top |  |
| 5 | Raider Gloves (272100) | 19.3 |  |  |  | 19.3 | 18.8 | 19.1 | top |  |
| 6 | Shadowcraft Gloves (16712) | 13.0 |  |  | 6.1 | 19.1 | 18.7 | 19.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Cadaverous Gloves (14640) | 15.9 |  |  | 2.6 | 18.5 | 18.0 | 18.3 | top |  |
| 8 | Timbermaw Brawlers (19049) | 17.7 |  |  |  | 17.7 | 17.2 | 17.5 | top, guide |  |
| 9 | Skul's Fingerbone Claws (13395) | 15.2 |  |  |  | 15.2 | 14.7 | 15.1 | top |  |
| 10 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 15.2 |  |  |  | 15.2 | 14.7 | 15.0 | top |  |
| 11 | Studded Timbermaw Brawlers (227809) | 15.0 |  |  |  | 15.0 | 14.5 | 14.8 | top |  |
| 12 | Adventurer's Gloves of Power (10260, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 13 | Supreme Gloves of Power (15438, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 14 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 14.1 |  |  |  | 14.1 | 13.7 | 14.0 | top |  |
| 15 | Panic Hands (260211) | 14.1 |  |  |  | 14.1 | 13.7 | 14.0 | top |  |
| 16 | Grand Gauntlets of Power (15192, suffix 1566) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | top |  |
| 17 | Gordok's Gloves (18368) | 13.7 |  |  |  | 13.7 | 13.5 | 13.7 | top |  |
| 18 | Nightshade Gloves of the Tiger (10225, suffix 705) | 13.5 |  |  |  | 13.5 | 13.1 | 13.4 | top |  |
| 19 | Peerless Gloves of the Tiger (15429, suffix 705) | 13.5 |  |  |  | 13.5 | 13.1 | 13.4 | top |  |
| 20 | Skulker's Leather Gauntlets (252548) | 13.0 |  |  |  | 13.0 | 12.6 | 12.9 | top |  |
| 48 | Dreadmist Wraps (16705) | 6.5 |  |  | 0.4 | 6.8 | 8.3 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Wildheart Gloves (16717) | 0.2 |  |  | 7.5 | 7.8 | 7.7 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Gloves (16684) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Gloves (16692) | 0.7 |  |  | 0.4 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (25 of 743 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 25.7 |  |  |  | 25.7 | 28.5 | 26.1 | top, current |  |
| 2 | Defiler's Leather Girdle (20190) | 19.8 |  |  | 2.4 | 22.2 | 21.7 | 22.1 | top |  |
| 3 | Ferocity of the Timbermaw (227805) | 21.6 |  |  |  | 21.6 | 21.0 | 21.4 | top |  |
| 4 | Darkmantle Belt (226832) | 15.5 |  |  | 5.7 | 21.1 | 20.7 | 21.0 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 5 | Shadowcraft Belt (16713) | 13.0 |  |  | 6.1 | 19.1 | 18.7 | 19.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Might of the Timbermaw (19044) | 17.7 |  |  |  | 17.7 | 17.2 | 17.5 | top, guide |  |
| 7 | Cadaverous Belt (14636) | 14.6 |  |  | 2.6 | 17.2 | 16.8 | 17.1 | top |  |
| 8 | Defiler's Leather Girdle (20193) | 14.8 |  |  |  | 14.8 | 14.5 | 14.7 | top |  |
| 9 | Mugger's Belt (18505) | 8.2 |  | 6.5 |  | 14.7 | 14.6 | 14.7 | top |  |
| 10 | Belt of the Trickster (22325) | 14.6 |  |  |  | 14.6 | 14.2 | 14.5 | top, guide |  |
| 11 | Skulker's Leather Waistguard (252474) | 14.2 |  |  |  | 14.2 | 13.8 | 14.1 | top, guide |  |
| 12 | Girdle of Beastial Fury (11686) | 14.2 |  |  |  | 14.2 | 13.7 | 14.0 | top |  |
| 13 | Adventurer's Belt of the Tiger (10259, suffix 706) | 14.1 |  |  |  | 14.1 | 13.7 | 14.0 | top |  |
| 14 | Cloudrunner Girdle (13252) | 14.1 |  |  |  | 14.1 | 13.7 | 14.0 | top, guide |  |
| 15 | Supreme Sash of the Tiger (15434, suffix 706) | 14.1 |  |  |  | 14.1 | 13.7 | 14.0 | top |  |
| 16 | Belt of Shadows (260196) | 13.7 |  |  |  | 13.7 | 13.4 | 13.6 | top |  |
| 17 | Prowler's Leather Waistguard (252473) | 13.7 |  |  |  | 13.7 | 13.3 | 13.6 | top |  |
| 18 | Mighty Girdle of the Tiger (10145, suffix 705) | 13.5 |  |  |  | 13.5 | 13.1 | 13.4 | top |  |
| 19 | Nightshade Girdle of the Tiger (10221, suffix 705) | 13.5 |  |  |  | 13.5 | 13.1 | 13.4 | top |  |
| 20 | Serpentine Sash (13118) | 13.2 |  |  |  | 13.2 | 12.8 | 13.1 | top |  |
| 46 | Wildheart Belt (16716) | 0.6 |  |  | 7.5 | 8.2 | 8.1 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Defiler's Lizardhide Girdle (20171) | 7.8 |  |  | 0.3 | 8.1 | 8.0 | 8.1 | set partner |  |
| 69 | Dreadmist Belt (16702) | 1.2 |  |  | 0.4 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Magister's Belt (16685) | 0.9 |  |  | 0.4 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Belt (16696) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (24 of 975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Leggings (15062) | 24.2 |  |  | 6.2 | 30.4 | 29.8 | 30.3 | top, current |  |
| 2 | Stormshroud Pants (15057) | 15.0 |  |  | 13.3 | 28.3 | 28.1 | 28.3 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 26.7 |  |  |  | 26.7 | 26.1 | 26.6 | top |  |
| 4 | Plaguehound Leggings (18736) | 25.6 |  |  |  | 25.6 | 26.6 | 25.6 | top, guide |  |
| 5 | Darkmantle Pants (226827) | 20.3 |  |  | 5.7 | 26.0 | 26.3 | 25.9 | top, guide: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 6 | Warbear Woolies (15065) | 23.2 |  |  |  | 23.2 | 22.5 | 23.0 | top |  |
| 7 | Blademaster Leggings (12963) | 21.8 |  |  |  | 21.8 | 23.0 | 21.9 | top, guide |  |
| 8 | Shadowcraft Pants (16709) | 16.7 |  |  | 6.1 | 22.8 | 22.4 | 22.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Cadaverous Leggings (14638) | 19.1 |  |  | 2.6 | 21.7 | 21.1 | 21.5 | top |  |
| 10 | Adventurer's Legguards of Power (10262, suffix 1575) | 20.4 |  |  |  | 20.4 | 19.7 | 20.2 | top |  |
| 11 | Defias Enforcer's Legguards (276746) | 18.7 |  |  |  | 18.7 | 20.0 | 18.9 | top, guide: set not in the sim |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 19.7 |  |  |  | 19.7 | 19.2 | 19.6 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 19.7 |  |  |  | 19.7 | 19.2 | 19.6 | top |  |
| 14 | Nightshade Leggings of Power (10227, suffix 1574) | 19.7 |  |  |  | 19.7 | 19.1 | 19.5 | top |  |
| 15 | Grand Legguards of Power (15194, suffix 1574) | 19.7 |  |  |  | 19.7 | 19.1 | 19.5 | top |  |
| 16 | Wanderer's Leggings of Power (10112, suffix 1572) | 18.3 |  |  |  | 18.3 | 17.7 | 18.1 | top |  |
| 17 | Peerless Leggings of Power (15431, suffix 1572) | 18.3 |  |  |  | 18.3 | 17.7 | 18.1 | top |  |
| 18 | Traveler's Leggings (8300) | 17.6 |  |  |  | 17.6 | 17.1 | 17.5 | top |  |
| 19 | Swashbuckler's Leggings of Power (10188, suffix 1571) | 17.6 |  |  |  | 17.6 | 17.0 | 17.4 | top |  |
| 20 | Praetorian Leggings of Power (15186, suffix 1571) | 17.6 |  |  |  | 17.6 | 17.0 | 17.4 | top |  |
| 34 | Wildheart Kilt (16719) | 5.8 |  |  | 7.5 | 13.4 | 13.1 | 13.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Magister's Leggings (16687) | 6.2 |  |  | 0.4 | 6.6 | 7.9 | 6.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Leggings (16699) | 1.4 |  |  | 0.4 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Skirt (16694) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (28 of 805 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 20.2 |  |  | 5.7 | 25.9 | 26.6 | 25.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 2 | Shadowcraft Boots (16711) | 15.7 |  |  | 6.1 | 21.8 | 21.9 | 21.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Drudge Boots (21532) | 17.0 |  |  |  | 17.0 | 16.5 | 16.8 | top |  |
| 4 | Defiler's Leather Boots (20186) | 14.1 |  |  | 2.4 | 16.5 | 16.1 | 16.4 | top |  |
| 5 | Dunestalker's Boots (20715) | 16.2 |  |  |  | 16.2 | 15.8 | 16.1 | top |  |
| 6 | Swiftwalker Boots (12553) | 15.8 |  |  |  | 15.8 | 15.4 | 15.7 | top, guide |  |
| 7 | Mongoose Boots (18506) | 15.2 |  |  |  | 15.2 | 14.8 | 15.1 | top, guide |  |
| 8 | Apprentice's Protective Treads (280078) | 15.1 |  |  |  | 15.1 | 14.8 | 15.1 | top |  |
| 9 | Mighty Boots of Power (10146, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 10 | Adventurer's Boots of Power (10257, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 11 | Supreme Shoes of Power (15435, suffix 1567) | 14.8 |  |  |  | 14.8 | 14.3 | 14.6 | top |  |
| 12 | Pads of the Dread Wolf (13210) | 14.7 |  |  |  | 14.7 | 14.2 | 14.6 | top, guide |  |
| 13 | Nightshade Boots of Power (10222, suffix 1566) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | top |  |
| 14 | Grand Boots of Power (15189, suffix 1566) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | top |  |
| 15 | Peerless Boots of Power (15426, suffix 1566) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | top |  |
| 16 | Dawn Treaders (19052) | 13.4 |  |  |  | 13.4 | 13.0 | 13.3 | top |  |
| 17 | Skulker's Leather Boots (252469) | 13.1 |  |  |  | 13.1 | 12.7 | 13.0 | top |  |
| 18 | Albino Crocscale Boots (17728) | 13.1 |  |  |  | 13.1 | 12.8 | 13.0 | top |  |
| 19 | Hivethrasher's Boots (275615) | 12.7 |  |  |  | 12.7 | 12.3 | 12.6 | top |  |
| 21 | Praetorian Boots of Power (15181, suffix 1564) | 12.7 |  |  |  | 12.7 | 12.3 | 12.5 | top |  |
| 23 | Cadaverous Walkers (14641) | 9.4 |  |  | 2.6 | 12.0 | 11.7 | 11.9 | set partner |  |
| 27 | Defiler's Lizardhide Boots (20167) | 11.5 |  |  | 0.3 | 11.8 | 11.4 | 11.7 | set partner |  |
| 35 | Defias Enforcer's Prowlers (287021) | 10.6 |  |  |  | 10.6 | 10.2 | 10.5 | unvalued: set not in the sim |  |
| 49 | Wildheart Boots (16715) | 0.7 |  |  | 7.5 | 8.2 | 8.2 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Sandals (16704) | 1.3 |  |  | 0.4 | 1.7 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Boots (16682) | 0.9 |  |  | 0.4 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Sandals (16691) | 0.6 |  |  | 0.4 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | unvalued: set not in the sim |  |

## finger (26 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 18.7 |  |  |  | 18.7 | 20.0 | 18.9 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 15.2 |  |  |  | 15.2 | 16.5 | 15.4 | top, guide | yes |
| 3 | Blackstone Ring (17713) | 13.2 |  |  |  | 13.2 | 14.5 | 13.3 | top, guide |  |
| 4 | Tarnished Elven Ring (18500) | 12.3 |  |  |  | 12.3 | 13.7 | 12.5 | top, guide |  |
| 5 | Legionnaire's Band (19510) | 12.2 |  |  |  | 12.2 | 11.8 | 12.1 | top |  |
| 6 | Painweaver Band (13098) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 7 | Opal Ring of the Tiger (11980, suffix 699) | 11.4 |  |  |  | 11.4 | 11.1 | 11.3 | top |  |
| 8 | Prismatic Band of Power (12017, suffix 1562) | 11.3 |  |  |  | 11.3 | 10.9 | 11.1 | top |  |
| 9 | Magma Forged Band (22255) | 10.8 |  |  |  | 10.8 | 10.5 | 10.7 | top |  |
| 10 | Peridot Circle of Power (11979, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 11 | Vermilion Band of Power (11992, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 12 | Granite Ring of Power (12005, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 13 | Jungle Ring of Power (12016, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top |  |
| 14 | Innervating Band (18701) | 10.1 |  |  |  | 10.1 | 9.8 | 10.0 | top |  |
| 15 | Legionnaire's Band (19511) | 10.0 |  |  |  | 10.0 | 9.7 | 9.9 | top |  |
| 16 | Drakeclaw Band of the Tiger (10795, suffix 694) | 10.0 |  |  |  | 10.0 | 9.7 | 9.9 | top |  |
| 17 | Jasper Link of Power (11978, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 18 | Quicksilver Ring of Power (11991, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 19 | Obsidian Band of Power (12004, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 20 | Swamp Ring of Power (12015, suffix 1560) | 9.8 |  |  |  | 9.8 | 9.5 | 9.7 | top |  |
| 29 | Signet of the Soulless Rider (284102) | 8.4 |  |  |  | 8.4 | 9.0 | 8.5 | unvalued: set not in the sim |  |
| 32 | Venomvessel Ring (280015) | 6.9 |  |  |  | 6.9 | 8.6 | 7.2 | guide |  |
| 34 | Don Mauricio's Band of Domination (22433) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | guide |  |
| 39 | Rune Band of Wizardry (22339) | 6.9 |  |  |  | 6.9 | 8.4 | 7.1 | guide |  |
| 47 | Ring of Demonic Guile (18314) | 5.9 |  |  |  | 5.9 | 7.4 | 6.1 | guide |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 16.9 |  |  | 16.9 | 16.9 | 16.9 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 7.5 | 7.7 |  |  | 15.2 | 15.1 | 15.2 | top, guide |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.1 |  |  | 15.1 | 15.1 | 15.1 | top |  |
| 5 | Behemoth Bones (280065) | 12.0 |  |  |  | 12.0 | 11.6 | 11.8 | top, guide |  |
| 6 | Hand of Justice (11815) | 4.2 | 6.9 |  |  | 11.1 | 11.0 | 11.1 | top, guide |  |
| 7 | Counterattack Lodestone (18537) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 9.0 |  |  |  | 9.0 | 10.0 | 9.1 | top |  |
| 9 | Barov Peasant Caller (14022) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 10 | Flamebreak Talisman (280071) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 6.8 | 0.6 |  |  | 7.4 | 8.1 | 7.9 | top, guide |  |
| 12 | Smolderweb's Eye (13213) | 5.9 |  |  |  | 5.9 | 7.4 | 6.1 | top, guide |  |
| 13 | Royal Seal of Eldre'Thalas (18465) | 5.9 |  |  |  | 5.9 | 7.4 | 6.1 | top |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 15 | Thaelemaches' Talisman (276337) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | top, guide |  |
| 16 | Winds of Tanaris (286556) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 17 | Everlook Pathcarver (274759) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 19 | Lucky Shovelnose Tuft (280060) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top |  |
| 20 | Scalding Flamehoof (280074) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top |  |
| 23 | Cannonball Runner (13382) | 2.9 |  |  |  | 2.9 | 3.7 | 3.0 | guide: unmodelled use |  |
| 30 | Defiler's Talisman (20072) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 31 | Defiler's Talisman (21115) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 39 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (23 of 165 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 18.8 |  |  | 18.8 | 18.8 | 18.8 | top, current | yes |
| 2 | Heartseeker (12783) | 10.0 |  | -10.6 |  | -0.6 | -0.7 | -0.6 | top, guide |  |
| 3 | Tooth of the Matriarch (280021) | 10.2 |  | -12.6 |  | -2.4 | -2.6 | -2.4 | top, guide |  |
| 4 | Glacial Blade (19099) | 6.4 | 2.4 | -12.7 |  | -3.9 | -4.0 | -3.9 | top |  |
| 5 | Scout's Blade (19542) | 8.6 |  | -12.9 |  | -4.3 | -4.6 | -4.4 | top |  |
| 6 | The Lobotomizer (19324) | 0.0 | 5.4 | -10.2 |  | -4.8 | -4.8 | -4.8 | top, guide |  |
| 7 | Shadowblade (2163) | 9.1 | 5.4 | -24.4 |  | -9.9 | -8.4 | -9.7 | top |  |
| 8 | Specter's Blade (18758) | 8.4 |  | -18.3 |  | -9.9 | -10.2 | -10.0 | top |  |
| 9 | King Mosh's Tooth (286613) | 11.6 |  | -25.7 |  | -14.0 | -14.4 | -14.1 | top |  |
| 10 | Bloodstrike Dagger of Power (15247, suffix 1558) | 8.4 |  | -23.0 |  | -14.6 | -14.8 | -14.6 | top |  |
| 11 | Barman Shanker (12791) | 0.0 | 4.6 | -21.5 |  | -17.0 | -17.0 | -17.0 | top |  |
| 12 | Alcor's Sunrazor (14555) | 0.0 | 7.1 | -25.5 |  | -18.4 | -18.4 | -18.4 | top, guide |  |
| 13 | Scarlet Kris (5267) | 6.9 |  | -27.3 |  | -20.4 | -20.6 | -20.4 | top |  |
| 14 | Darrowspike (13984) | 0.0 | 6.6 | -27.3 |  | -20.7 | -20.7 | -20.7 | top |  |
| 15 | Keris of Zul'Serak (12582) | 0.0 | 1.8 | -22.7 |  | -20.9 | -20.9 | -20.9 | top |  |
| 16 | Bonescraper (13368) | 10.6 |  | -32.0 |  | -21.4 | -21.8 | -21.5 | top, guide |  |
| 17 | Demon Blade of Power (15246, suffix 1558) | 8.4 |  | -30.7 |  | -22.3 | -22.6 | -22.4 | top |  |
| 18 | The Shadowfoot Stabber (24222) | 6.7 |  | -29.1 |  | -22.4 | -22.6 | -22.5 | top |  |
| 19 | Dustwallow Dirk (279474) | 4.3 |  | -28.3 |  | -23.9 | -24.1 | -24.0 | top |  |
| 20 | Kanai's Knife (274383) | 9.3 |  | -34.0 |  | -24.7 | -25.0 | -24.8 | top |  |
| 28 | Pip's Skinner (12709) | 7.0 |  | -37.2 |  | -30.2 | -30.4 | -30.3 | guide |  |
| 34 | Enchanted Azsharite Felbane Dagger (10697) | 6.3 |  | -44.2 |  | -37.9 | -38.1 | -37.9 | unvalued: unmodelled use |  |
| 42 | Julie's Dagger (6660) | 0.0 |  | -49.8 |  | -49.8 | -49.8 | -49.8 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 590 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 5.0 |  |  |  | 5.0 | 5.3 | 5.3 | top, current | yes |
| 2 | Felstriker (12590) | 0.0 | 29.6 | -28.2 |  | 1.5 | 1.5 | 1.5 | top, current |  |
| 3 | Alcor's Sunrazor (14555) | 0.0 | 4.4 | -3.5 |  | 0.9 | 0.9 | 0.9 | top, guide |  |
| 4 | Bonescraper (13368) | 10.6 |  | -10.2 |  | 0.3 | -0.0 | 0.2 | top, guide |  |
| 5 | Tooth of the Matriarch (280021) | 10.2 |  | -11.6 |  | -1.5 | -1.7 | -1.5 | top, guide |  |
| 6 | Bone Slicing Hatchet (18737) | 8.6 |  | -10.1 |  | -1.5 | -1.7 | -1.6 | top |  |
| 7 | Flurry Axe (871) | 0.0 | 12.6 | -14.4 |  | -1.8 | -1.8 | -1.8 | top, guide |  |
| 8 | King Mosh's Tooth (286613) | 11.6 |  | -14.2 |  | -2.6 | -2.9 | -2.6 | top |  |
| 9 | Scout's Blade (19542) | 8.6 |  | -11.7 |  | -3.2 | -3.4 | -3.2 | top |  |
| 10 | Frightalon (14024) | 7.0 |  | -10.7 |  | -3.6 | -3.9 | -3.7 | top |  |
| 11 | Lefty's Brass Knuckle (22317) | 10.9 |  | -15.0 |  | -4.1 | -4.4 | -4.2 | top |  |
| 12 | Talon of Tor'Rel (280012) | 5.9 |  | -10.0 |  | -4.1 | -4.3 | -4.2 | top, guide |  |
| 13 | Bloodstrike Dagger of Power (15247, suffix 1558) | 8.4 |  | -13.9 |  | -5.4 | -5.7 | -5.5 | top |  |
| 14 | Scarlet Kris (5267) | 6.9 |  | -12.6 |  | -5.7 | -5.9 | -5.8 | top |  |
| 15 | Shadowblade (2163) | 9.1 | 3.1 | -19.4 |  | -7.3 | -5.8 | -7.1 | top |  |
| 16 | Ironwood Blade (279259) | 9.6 |  | -17.0 |  | -7.4 | -6.0 | -7.3 | top, guide |  |
| 17 | The Jaw Breaker (22322) | 9.6 |  | -15.7 |  | -6.1 | -6.2 | -6.1 | top |  |
| 18 | Mirah's Song (15806) | 9.3 |  | -16.0 |  | -6.7 | -6.9 | -6.8 | top, guide |  |
| 19 | Kanai's Knife (274383) | 9.3 |  | -16.1 |  | -6.8 | -7.1 | -6.9 | top |  |
| 20 | Dimensional Blade of Power (15219, suffix 1557) | 7.7 |  | -15.7 |  | -8.0 | -8.2 | -8.1 | top |  |
| 21 | Greenhammer (279261) | 11.6 |  | -21.0 |  | -9.4 | -8.0 | -9.2 | top, guide |  |
| 24 | Heartseeker (12783) | 10.0 |  | -18.8 |  | -8.7 | -8.9 | -8.7 | guide |  |
| 29 | Julie's Dagger (6660) | 0.0 |  | -9.3 |  | -9.3 | -9.3 | -9.3 | unvalued: unmodelled chance on hit |  |
| 33 | Enchanted Azsharite Felbane Dagger (10697) | 6.3 |  | -16.5 |  | -10.2 | -10.4 | -10.3 | unvalued: unmodelled use |  |
| 50 | The Lobotomizer (19324) | 0.0 | 2.9 | -16.0 |  | -13.1 | -13.1 | -13.1 | guide |  |
| 61 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -15.1 |  | -15.1 | -15.1 | -15.1 | guide |  |
| 85 | Hurd Smasher (13198) | 0.0 |  | -19.5 |  | -19.5 | -19.5 | -19.5 | unvalued: unmodelled chance on hit |  |
| 102 | Jang'thraze the Protector (9380) | 0.0 |  | -21.7 |  | -21.7 | -21.7 | -21.7 | unvalued: unmodelled use, chance on hit |  |
| 110 | Fist of the Damned (10804) | 0.0 |  | -22.9 |  | -22.9 | -22.9 | -22.9 | unvalued: unmodelled chance on hit |  |
| 127 | Serenity (12781) | 0.0 |  | -28.7 |  | -28.7 | -28.7 | -28.7 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.3 |  |  |  | 7.3 | 8.8 | 7.5 | top, guide |  |
| 2 | Deep Jungle Rifle (280020) | 8.1 |  |  |  | 8.1 | 8.7 | 8.1 | top, current |  |
| 3 | Blackcrow (12651) | 7.2 |  |  |  | 7.2 | 8.6 | 7.4 | top, guide |  |
| 4 | Precisely Calibrated Boomstick (2100) | 8.2 |  |  |  | 8.2 | 8.1 | 8.2 | top, guide | yes |
| 5 | Riphook (12653) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | top |  |
| 6 | Bloodseeker (19107) | 7.7 |  |  |  | 7.7 | 7.4 | 7.6 | top, guide |  |
| 7 | Crystal Slugthrower (20722) | 7.2 |  |  |  | 7.2 | 7.0 | 7.1 | top |  |
| 8 | Ancient Bone Bow (18680) | 7.1 |  |  |  | 7.1 | 6.9 | 7.0 | top |  |
| 9 | Assassin's Throwing Axe (21135) | 7.1 |  |  |  | 7.1 | 6.9 | 7.0 | top |  |
| 10 | Escape Plan (287026) | 7.1 |  |  |  | 7.1 | 6.9 | 7.0 | top |  |
| 11 | Truesight Rifle (280083) | 6.7 |  |  |  | 6.7 | 6.6 | 6.7 | top |  |
| 12 | Eaglehorn Long Bow (13023) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | top |  |
| 13 | Archstrike Bow of Power (15289, suffix 1555) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | top |  |
| 14 | Hawkeye Bow of Power (15296, suffix 1555) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | top |  |
| 15 | Guttbuster (13139) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | top |  |
| 16 | Houndmaster's Rifle (11629) | 6.1 |  |  |  | 6.1 | 6.0 | 6.1 | top |  |
| 17 | Heartseeking Crossbow (13040) | 6.0 |  |  |  | 6.0 | 5.8 | 5.9 | top |  |
| 18 | Blasthorn Bow of Power (15288, suffix 1554) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 19 | Burnside Rifle of Power (15324, suffix 1554) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 20 | Sharpshooter Harquebus of Power (15325, suffix 1554) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |

