# Shortlist: rogue_subtlety

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a3e6ecf13978a4ec197f`, in 2m28s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.3% (above 8% hit).

Final set: hit 11.2% (above 8% hit).

Weights per point (the six largest):

- current: Crit 7.8897, Expertise 6.2388, Hit 6.2297, Agility 0.6903, Strength 0.3877, AttackPower 0.3587
- below 8% hit: Hit 8.1876, Crit 7.9239, Expertise 7.1610, Agility 0.6809, Strength 0.3765, AttackPower 0.3483
- above 8% hit: Crit 7.9079, Expertise 6.7576, Hit 6.5360, Agility 0.6836, Strength 0.3853, AttackPower 0.3564

## head (30 of 903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outlaw's Collar (279253) | 27.8 |  |  |  | 27.8 | 27.5 | 27.7 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 21.0 |  |  |  | 21.0 | 24.9 | 21.6 | top, guide |  |
| 3 | Shadowcraft Cap (16707) | 17.1 |  |  | 6.6 | 23.7 | 23.3 | 23.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Eye of Rend (12587) | 21.6 |  |  |  | 21.6 | 22.4 | 21.7 | top, guide |  |
| 5 | Scarlet Executioner's Guise (284086) | 18.6 |  |  |  | 18.6 | 21.3 | 19.1 | top |  |
| 6 | Supreme Crown of the Tiger (15439, suffix 723) | 20.5 |  |  |  | 20.5 | 20.1 | 20.3 | top |  |
| 7 | Adventurer's Bandana of Power (10261, suffix 1574) | 20.1 |  |  |  | 20.1 | 19.5 | 20.0 | top |  |
| 8 | Mighty Helmet of Power (10150, suffix 1573) | 19.4 |  |  |  | 19.4 | 18.8 | 19.2 | top |  |
| 8 | Mighty Helmet of the Tiger (10150, suffix 720) | 19.4 |  |  |  | 19.4 | 19.0 | 19.2 | top |  |
| 9 | Nightshade Helmet of Power (10226, suffix 1573) | 19.4 |  |  |  | 19.4 | 18.8 | 19.2 | top |  |
| 9 | Nightshade Helmet of the Tiger (10226, suffix 720) | 19.4 |  |  |  | 19.4 | 19.0 | 19.2 | top |  |
| 10 | Grand Crown of Power (15193, suffix 1573) | 19.4 |  |  |  | 19.4 | 18.8 | 19.2 | top |  |
| 10 | Grand Crown of the Tiger (15193, suffix 720) | 19.4 |  |  |  | 19.4 | 19.0 | 19.2 | top |  |
| 11 | Deathmaw's Guise (282049) | 19.2 |  |  |  | 19.2 | 19.1 | 19.1 | top |  |
| 12 | Peerless Headband of Power (15430, suffix 1572) | 18.7 |  |  |  | 18.7 | 18.1 | 18.5 | top |  |
| 13 | Ragefury Eyepatch (11735) | 18.6 |  |  |  | 18.6 | 18.5 | 18.6 | top |  |
| 14 | Defias Enforcer's Mask (287019) | 17.9 |  |  |  | 17.9 | 18.5 | 18.4 | top, unvalued: set not in the sim |  |
| 15 | Warbear Helm (252485) | 18.2 |  |  |  | 18.2 | 17.8 | 18.0 | top |  |
| 16 | Horns of Varrox (280076) | 18.1 |  |  |  | 18.1 | 17.5 | 17.9 | top |  |
| 17 | Helm of Fire (8348) | 12.2 | 5.8 |  |  | 18.0 | 17.8 | 17.9 | top |  |
| 18 | Blue Suede Hat (252482) | 18.0 |  |  |  | 18.0 | 17.6 | 17.8 | top |  |
| 19 | Wanderer's Hat of Power (10111, suffix 1571) | 17.9 |  |  |  | 17.9 | 17.4 | 17.8 | top |  |
| 20 | Praetorian Coif of Power (15185, suffix 1571) | 17.9 |  |  |  | 17.9 | 17.4 | 17.8 | top |  |
| 21 | Ghostshroud (11925) | 17.8 |  |  |  | 17.8 | 17.5 | 17.7 | top |  |
| 44 | Wildheart Cowl (16720) | 3.1 |  |  | 7.9 | 11.0 | 10.8 | 10.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Mask (16698) | 1.5 |  |  | 0.3 | 1.9 | 1.7 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Magister's Crown (16686) | 1.1 |  |  | 0.3 | 1.4 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Devout Crown (16693) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 17.5 |  |  |  | 17.5 | 17.1 | 17.3 | top | yes |
| 2 | Mark of Fordring (15411) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top, current |  |
| 3 | Beads of Ogre Might (22150) | 15.2 |  |  |  | 15.2 | 16.9 | 15.4 | top, guide |  |
| 4 | Pendant of Celerity (22340) | 13.1 |  |  |  | 13.1 | 15.0 | 13.4 | top, guide |  |
| 5 | Imperial Jewel (11933) | 11.9 |  |  |  | 11.9 | 11.5 | 11.8 | top, guide |  |
| 6 | Prismatic Pendant of Power (12048, suffix 1562) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top |  |
| 6 | Prismatic Pendant of the Tiger (12048, suffix 697) | 11.5 |  |  |  | 11.5 | 11.3 | 11.4 | top |  |
| 7 | Will of the Martyr (17044) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 8 | Horn of Ve'han (275736) | 8.6 |  |  |  | 8.6 | 11.1 | 9.0 | top, guide |  |
| 9 | Star of Mystaria (12103) | 8.4 |  |  |  | 8.4 | 11.0 | 8.8 | top |  |
| 10 | Scout's Medallion (19534) | 10.8 |  |  |  | 10.8 | 10.7 | 10.7 | top |  |
| 11 | Sentimental Locket (276740) | 8.9 |  |  |  | 8.9 | 10.8 | 9.2 | top, guide |  |
| 12 | Vermilion Necklace of Power (12027, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 12 | Vermilion Necklace of the Tiger (12027, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 13 | Granite Necklace of Power (12036, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 13 | Granite Necklace of the Tiger (12036, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 14 | Jungle Necklace of Power (12046, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 15 | Evil Eye Pendant (18381) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 16 | Quicksilver Pendant of Power (12026, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 17 | Obsidian Pendant of Power (12035, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 18 | Swamp Pendant of Power (12045, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 19 | Selenium Chain of the Tiger (12025, suffix 693) | 9.7 |  |  |  | 9.7 | 9.5 | 9.6 | top |  |
| 20 | Marble Necklace of the Tiger (12034, suffix 693) | 9.7 |  |  |  | 9.7 | 9.5 | 9.6 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 9.7 |  |  |  | 9.7 | 9.5 | 9.6 | top |  |
| 22 | Fire Opal Necklace of the Tiger (11946, suffix 691) | 9.3 |  |  |  | 9.3 | 9.1 | 9.2 | top |  |
| 23 | Woven Ivy Necklace (19159) | 9.0 |  |  |  | 9.0 | 8.8 | 8.9 | top |  |
| 68 | Lei of Lilies (1315) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 69 | Drakefire Amulet (16309) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | guide |  |
| 77 | Lady Alizabeth's Pendant (13002) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |

## shoulder (27 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 27.1 |  |  |  | 27.1 | 26.8 | 26.9 | top | yes |
| 2 | Darkmantle Spaulders (226826) | 20.1 |  |  | 5.9 | 26.0 | 26.9 | 26.0 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Defiler's Leather Shoulders (20194) | 24.0 |  |  | 2.5 | 26.5 | 26.0 | 26.3 | top |  |
| 4 | Shadowcraft Spaulders (16708) | 16.9 |  |  | 6.6 | 23.4 | 23.6 | 23.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Stormshroud Shoulders (15058) | 8.5 |  |  | 13.7 | 22.1 | 22.1 | 22.1 | top, guide |  |
| 6 | Truestrike Shoulders (12927) | 18.4 |  |  |  | 18.4 | 21.1 | 18.8 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 19.8 |  |  | 0.3 | 20.1 | 19.7 | 20.0 | top |  |
| 8 | Wyrmhide Spaulders (12082) | 13.6 |  |  |  | 13.6 | 16.5 | 14.1 | top, guide |  |
| 9 | Wyrmtongue Shoulders (13358) | 16.3 |  |  |  | 16.3 | 16.1 | 16.2 | top |  |
| 10 | Dark Warder's Pauldrons (22241) | 16.3 |  |  |  | 16.3 | 16.0 | 16.2 | top |  |
| 11 | Death's Clutch (14503) | 15.0 |  |  |  | 15.0 | 15.9 | 15.1 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 15.5 |  |  |  | 15.5 | 15.3 | 15.4 | top |  |
| 13 | Adventurer's Shoulders of Power (10263, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 13 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 15.1 |  |  |  | 15.1 | 14.8 | 15.0 | top |  |
| 14 | Supreme Shoulders of Power (15441, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 14 | Supreme Shoulders of the Tiger (15441, suffix 708) | 15.1 |  |  |  | 15.1 | 14.8 | 15.0 | top |  |
| 15 | Defias Enforcer's Shoulderpads (276741) | 14.6 |  |  |  | 14.6 | 14.3 | 14.5 | top, unvalued: set not in the sim |  |
| 16 | Mighty Spaulders of Agility (10153, suffix 363) | 14.5 |  |  |  | 14.5 | 14.3 | 14.4 | top |  |
| 17 | Nightshade Spaulders of Power (10228, suffix 1566) | 14.3 |  |  |  | 14.3 | 13.9 | 14.3 | top |  |
| 18 | Peerless Shoulders of the Tiger (15432, suffix 705) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 19 | Grand Shoulders of the Tiger (15693, suffix 705) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 20 | Atal'ai Spaulders of Agility (10783, suffix 362) | 13.8 |  |  |  | 13.8 | 13.6 | 13.7 | top |  |
| 41 | Wildheart Spaulders (16718) | 0.8 |  |  | 7.9 | 8.7 | 8.6 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Mantle (16701) | 1.3 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (25 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 16.7 |  |  |  | 16.7 | 18.3 | 16.9 | top, current |  |
| 2 | Cape of the Black Baron (13340) | 17.5 |  |  |  | 17.5 | 17.2 | 17.4 | top, guide | yes |
| 3 | Deathguard's Cloak (20068) | 16.2 |  |  |  | 16.2 | 15.7 | 16.0 | top |  |
| 4 | Shifting Cloak (18511) | 12.1 |  |  |  | 12.1 | 11.9 | 12.0 | top, guide |  |
| 5 | Blackveil Cape (11626) | 12.0 |  |  |  | 12.0 | 11.8 | 11.9 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 11.5 |  |  |  | 11.5 | 11.3 | 11.4 | top, guide |  |
| 7 | Windserpent Scaled Cloak (284866) | 10.0 |  |  |  | 10.0 | 10.9 | 10.1 | top |  |
| 8 | Predator's Shroud (287044) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 9 | Master's Cloak of Power (10249, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 9 | Master's Cloak of the Tiger (10249, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 10 | Adventurer's Cape of Power (10258, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 10 | Adventurer's Cape of the Tiger (10258, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 11 | Masterwork Cape of Power (10267, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 11 | Masterwork Cape of the Tiger (10267, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 12 | Supreme Cape of Power (15437, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 12 | Supreme Cape of the Tiger (15437, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 13 | Blisterbane Wrap (12552) | 10.5 |  |  |  | 10.5 | 10.3 | 10.4 | top |  |
| 14 | Mighty Cloak of Agility (10148, suffix 267) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 15 | Mercurial Cloak of Agility (10159, suffix 267) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 16 | Dark Phantom Cape (13122) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 17 | Triumphant Cloak of Agility (15681, suffix 267) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 18 | Horseman's Unyielding Shroud (284100) | 10.3 |  |  |  | 10.3 | 10.0 | 10.2 | top, unvalued: set not in the sim |  |
| 19 | High Councillor's Cloak of Power (10138, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 20 | Elegant Cloak of Power (10212, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 22 | Eternal Cloak of Power (14331, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |

## chest (26 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 39.7 |  |  |  | 39.7 | 41.3 | 39.7 | top, current | yes |
| 2 | Timbermaw Tunic (252484) | 33.1 |  |  |  | 33.1 | 32.6 | 32.9 | top, guide |  |
| 3 | Shadowcraft Tunic (16721) | 23.5 |  |  | 6.6 | 30.1 | 31.4 | 30.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Stormshroud Armor (15056) | 15.8 |  |  | 13.7 | 29.4 | 29.5 | 29.5 | top |  |
| 5 | Cadaverous Armor (14637) | 22.0 |  |  | 2.8 | 24.7 | 24.1 | 24.6 | top |  |
| 6 | Nightbrace Tunic (12603) | 22.5 |  |  |  | 22.5 | 21.9 | 22.4 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 21.8 |  |  |  | 21.8 | 21.6 | 21.8 | top |  |
| 8 | Defias Enforcer's Chest (287020) | 21.1 |  |  |  | 21.1 | 20.7 | 20.9 | top, unvalued: set not in the sim |  |
| 9 | Tombstone Breastplate (13944) | 21.0 |  |  |  | 21.0 | 20.9 | 21.0 | top, guide |  |
| 10 | Mighty Tunic of Power (10151, suffix 1575) | 20.8 |  |  |  | 20.8 | 20.2 | 20.7 | top |  |
| 11 | Adventurer's Tunic of Power (10264, suffix 1575) | 20.8 |  |  |  | 20.8 | 20.2 | 20.7 | top |  |
| 12 | Supreme Breastplate of Power (15442, suffix 1575) | 20.8 |  |  |  | 20.8 | 20.2 | 20.7 | top |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 20.5 |  |  |  | 20.5 | 20.1 | 20.3 | top |  |
| 14 | Grand Breastplate of Power (15195, suffix 1574) | 20.1 |  |  |  | 20.1 | 19.5 | 20.0 | top |  |
| 15 | Peerless Armor of Power (15433, suffix 1574) | 20.1 |  |  |  | 20.1 | 19.5 | 20.0 | top |  |
| 16 | Wanderer's Armor of Power (10105, suffix 1572) | 18.7 |  |  |  | 18.7 | 18.1 | 18.5 | top |  |
| 17 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 18.7 |  |  |  | 18.7 | 18.1 | 18.5 | top |  |
| 18 | Ghansurok Hide Tunic (275708) | 18.5 |  |  |  | 18.5 | 18.2 | 18.3 | top |  |
| 19 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 18.3 |  |  |  | 18.3 | 18.0 | 18.2 | top |  |
| 21 | Jadefire Chestguard of Power (15390, suffix 1571) | 17.9 |  |  |  | 17.9 | 17.4 | 17.8 | top |  |
| 22 | Fungus Shroud Armor (17742) | 17.7 |  |  |  | 17.7 | 17.5 | 17.6 | top |  |
| 43 | Wildheart Vest (16706) | 0.8 |  |  | 7.9 | 8.7 | 8.7 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Robe (16700) | 1.4 |  |  | 0.3 | 1.8 | 1.7 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Robes (16688) | 1.1 |  |  | 0.3 | 1.5 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Robe (16690) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 17.8 |  |  |  | 17.8 | 17.4 | 17.6 | top | yes |
| 2 | Shadowcraft Bracers (16710) | 10.7 |  |  | 6.6 | 17.3 | 17.1 | 17.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Darkmantle Bracers (226830) | 10.8 |  |  | 5.9 | 16.7 | 16.5 | 16.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Bracers of the Eclipse (18375) | 15.9 |  |  |  | 15.9 | 15.6 | 15.8 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 15.6 |  |  |  | 15.6 | 15.3 | 15.4 | top |  |
| 6 | Deepfury Bracers (13120) | 12.1 |  |  |  | 12.1 | 11.9 | 12.0 | top, guide |  |
| 7 | Wristguards of Renown (22204) | 10.9 |  |  |  | 10.9 | 10.6 | 10.8 | top, guide |  |
| 8 | Mighty Armsplints of Power (10147, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 8 | Mighty Armsplints of the Tiger (10147, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 9 | Adventurer's Bracers of Power (10256, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 9 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 10 | Supreme Bracers of Power (15436, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 10 | Supreme Bracers of the Tiger (15436, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 11 | Warpwood Bracers (270124) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 12 | Nightshade Armguards of Power (10223, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 13 | Darkwater Bracers of Power (10800, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 14 | Cinderhide Armsplints of Power (11764, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 15 | Blackmist Armguards (12966) | 8.8 |  |  |  | 8.8 | 10.6 | 9.1 | top, guide |  |
| 16 | Grand Armguards of Power (15188, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 17 | Peerless Bracers of Power (15425, suffix 1560) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 18 | Wildheart Bracers (16714) | 2.1 |  |  | 7.9 | 10.0 | 9.9 | 10.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 9.7 |  |  |  | 9.7 | 9.5 | 9.6 | top |  |
| 20 | Swashbuckler's Bracers of Power (10184, suffix 1559) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 21 | Skulker's Leather Bracers (252540) | 9.2 |  |  |  | 9.2 | 9.0 | 9.1 | top |  |
| 44 | Dreadmist Bracers (16703) | 0.8 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Magister's Bindings (16683) | 0.6 |  |  | 0.3 | 1.0 | 0.9 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Bracers (16697) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (24 of 888 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 14.1 |  |  | 13.7 | 27.8 | 29.8 | 28.1 | top, guide |  |
| 2 | Darkmantle Grips (226828) | 19.1 |  |  | 5.9 | 25.0 | 24.6 | 24.8 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Devilsaur Gauntlets (15063) | 18.4 |  |  | 6.5 | 24.8 | 24.5 | 24.8 | top, current | yes |
| 4 | Raider Gloves (272099) | 23.6 |  |  |  | 23.6 | 23.2 | 23.4 | top |  |
| 5 | Raider Gloves (272100) | 20.3 |  |  |  | 20.3 | 20.0 | 20.1 | top |  |
| 6 | Shadowcraft Gloves (16712) | 13.6 |  |  | 6.6 | 20.2 | 19.9 | 20.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Cadaverous Gloves (14640) | 16.2 |  |  | 2.8 | 19.0 | 18.5 | 18.9 | top |  |
| 8 | Timbermaw Brawlers (19049) | 18.2 |  |  |  | 18.2 | 17.8 | 18.1 | top, guide |  |
| 9 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 15.8 |  |  |  | 15.8 | 15.5 | 15.6 | top |  |
| 10 | Skul's Fingerbone Claws (13395) | 15.5 |  |  |  | 15.5 | 15.1 | 15.4 | top |  |
| 11 | Studded Timbermaw Brawlers (227809) | 15.3 |  |  |  | 15.3 | 15.0 | 15.2 | top |  |
| 12 | Adventurer's Gloves of Power (10260, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 13 | Supreme Gloves of Power (15438, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 14 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 14.7 |  |  |  | 14.7 | 14.4 | 14.6 | top |  |
| 15 | Panic Hands (260211) | 14.6 |  |  |  | 14.6 | 14.3 | 14.5 | top |  |
| 16 | Gordok's Gloves (18368) | 14.6 |  |  |  | 14.6 | 14.5 | 14.5 | top |  |
| 17 | Grand Gauntlets of Power (15192, suffix 1566) | 14.3 |  |  |  | 14.3 | 13.9 | 14.3 | top |  |
| 18 | Nightshade Gloves of the Tiger (10225, suffix 705) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 19 | Peerless Gloves of the Tiger (15429, suffix 705) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 20 | Skulker's Leather Gauntlets (252548) | 13.6 |  |  |  | 13.6 | 13.3 | 13.5 | top |  |
| 45 | Dreadmist Wraps (16705) | 6.8 |  |  | 0.3 | 7.2 | 9.1 | 7.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Wildheart Gloves (16717) | 0.2 |  |  | 7.9 | 8.1 | 8.1 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Gloves (16684) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Devout Gloves (16692) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (26 of 743 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 27.5 |  |  |  | 27.5 | 31.2 | 27.9 | top, guide | yes |
| 2 | Defiler's Leather Girdle (20190) | 20.4 |  |  | 2.5 | 22.9 | 22.6 | 22.9 | top |  |
| 3 | Ferocity of the Timbermaw (227805) | 22.2 |  |  |  | 22.2 | 21.8 | 22.1 | top |  |
| 4 | Darkmantle Belt (226832) | 16.2 |  |  | 5.9 | 22.1 | 21.8 | 21.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Shadowcraft Belt (16713) | 13.6 |  |  | 6.6 | 20.2 | 19.9 | 20.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Might of the Timbermaw (19044) | 18.2 |  |  |  | 18.2 | 17.8 | 18.1 | top, guide |  |
| 7 | Cadaverous Belt (14636) | 14.9 |  |  | 2.8 | 17.7 | 17.2 | 17.6 | top |  |
| 8 | Belt of the Trickster (22325) | 15.6 |  |  |  | 15.6 | 15.4 | 15.5 | top, guide |  |
| 9 | Defiler's Leather Girdle (20193) | 15.3 |  |  |  | 15.3 | 15.2 | 15.3 | top |  |
| 10 | Skulker's Leather Waistguard (252474) | 14.8 |  |  |  | 14.8 | 14.5 | 14.7 | top, guide |  |
| 11 | Adventurer's Belt of the Tiger (10259, suffix 706) | 14.7 |  |  |  | 14.7 | 14.4 | 14.6 | top |  |
| 12 | Cloudrunner Girdle (13252) | 14.7 |  |  |  | 14.7 | 14.4 | 14.6 | top, guide |  |
| 13 | Supreme Sash of the Tiger (15434, suffix 706) | 14.7 |  |  |  | 14.7 | 14.4 | 14.6 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 14.3 |  |  |  | 14.3 | 13.9 | 14.2 | top |  |
| 15 | Belt of Shadows (260196) | 14.3 |  |  |  | 14.3 | 14.1 | 14.2 | top |  |
| 16 | Prowler's Leather Waistguard (252473) | 14.2 |  |  |  | 14.2 | 13.9 | 14.1 | top |  |
| 17 | Mighty Girdle of the Tiger (10145, suffix 705) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 18 | Nightshade Girdle of the Tiger (10221, suffix 705) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 19 | Serpentine Sash (13118) | 13.8 |  |  |  | 13.8 | 13.5 | 13.7 | top |  |
| 20 | Grand Belt of Power (15191, suffix 1564) | 12.9 |  |  |  | 12.9 | 12.5 | 12.8 | top |  |
| 20 | Grand Belt of the Tiger (15191, suffix 702) | 12.9 |  |  |  | 12.9 | 12.7 | 12.8 | top |  |
| 45 | Wildheart Belt (16716) | 0.7 |  |  | 7.9 | 8.5 | 8.5 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defiler's Lizardhide Girdle (20171) | 8.2 |  |  | 0.3 | 8.5 | 8.5 | 8.5 | set partner |  |
| 67 | Dreadmist Belt (16702) | 1.2 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Magister's Belt (16685) | 0.8 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (25 of 975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Leggings (15062) | 25.0 |  |  | 6.5 | 31.4 | 31.0 | 31.3 | top, current | yes |
| 2 | Stormshroud Pants (15057) | 15.8 |  |  | 13.7 | 29.4 | 29.5 | 29.5 | top, guide |  |
| 3 | Plaguehound Leggings (18736) | 27.4 |  |  |  | 27.4 | 29.0 | 27.5 | top, guide |  |
| 4 | Outrider's Leather Pants (22740) | 28.5 |  |  |  | 28.5 | 28.2 | 28.3 | top |  |
| 5 | Darkmantle Pants (226827) | 21.7 |  |  | 5.9 | 27.6 | 28.3 | 27.6 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Shadowcraft Pants (16709) | 17.9 |  |  | 6.6 | 24.5 | 24.2 | 24.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Blademaster Leggings (12963) | 22.7 |  |  |  | 22.7 | 24.5 | 23.0 | top, guide |  |
| 8 | Warbear Woolies (15065) | 23.8 |  |  |  | 23.8 | 23.3 | 23.7 | top |  |
| 9 | Cadaverous Leggings (14638) | 19.5 |  |  | 2.8 | 22.3 | 21.7 | 22.1 | top |  |
| 10 | Defias Enforcer's Legguards (276746) | 20.0 |  |  |  | 20.0 | 21.8 | 20.2 | top, guide: set not in the sim |  |
| 11 | Adventurer's Legguards of Power (10262, suffix 1575) | 20.8 |  |  |  | 20.8 | 20.2 | 20.7 | top |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 20.5 |  |  |  | 20.5 | 20.1 | 20.3 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 20.5 |  |  |  | 20.5 | 20.1 | 20.3 | top |  |
| 14 | Nightshade Leggings of Power (10227, suffix 1574) | 20.1 |  |  |  | 20.1 | 19.5 | 20.0 | top |  |
| 15 | Grand Legguards of Power (15194, suffix 1574) | 20.1 |  |  |  | 20.1 | 19.5 | 20.0 | top |  |
| 16 | Wanderer's Leggings of Power (10112, suffix 1572) | 18.7 |  |  |  | 18.7 | 18.1 | 18.5 | top |  |
| 17 | Peerless Leggings of Power (15431, suffix 1572) | 18.7 |  |  |  | 18.7 | 18.1 | 18.5 | top |  |
| 18 | Traveler's Leggings (8300) | 18.3 |  |  |  | 18.3 | 18.0 | 18.2 | top |  |
| 19 | Swashbuckler's Leggings of Power (10188, suffix 1571) | 17.9 |  |  |  | 17.9 | 17.4 | 17.8 | top |  |
| 20 | Praetorian Leggings of Power (15186, suffix 1571) | 17.9 |  |  |  | 17.9 | 17.4 | 17.8 | top |  |
| 21 | Blademaster Hakama (276340) | 17.9 |  |  |  | 17.9 | 17.6 | 17.7 | top |  |
| 35 | Wildheart Kilt (16719) | 5.8 |  |  | 7.9 | 13.7 | 13.4 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Magister's Leggings (16687) | 6.6 |  |  | 0.3 | 6.9 | 8.6 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Leggings (16699) | 1.4 |  |  | 0.3 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Skirt (16694) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (29 of 804 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 21.6 |  |  | 5.9 | 27.5 | 28.6 | 27.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 2 | Shadowcraft Boots (16711) | 16.8 |  |  | 6.6 | 23.4 | 23.7 | 23.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Drudge Boots (21532) | 17.7 |  |  |  | 17.7 | 17.4 | 17.6 | top |  |
| 4 | Defiler's Leather Boots (20186) | 14.8 |  |  | 2.5 | 17.3 | 17.0 | 17.2 | top |  |
| 5 | Dunestalker's Boots (20715) | 17.1 |  |  |  | 17.1 | 16.8 | 16.9 | top |  |
| 6 | Swiftwalker Boots (12553) | 16.8 |  |  |  | 16.8 | 16.5 | 16.7 | top, guide |  |
| 7 | Mongoose Boots (18506) | 16.3 |  |  |  | 16.3 | 16.1 | 16.1 | top, guide |  |
| 8 | Apprentice's Protective Treads (280078) | 16.1 |  |  |  | 16.1 | 15.9 | 16.0 | top |  |
| 9 | Supreme Shoes of Power (15435, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 9 | Supreme Shoes of the Tiger (15435, suffix 708) | 15.1 |  |  |  | 15.1 | 14.8 | 15.0 | top |  |
| 10 | Mighty Boots of Power (10146, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 11 | Adventurer's Boots of Power (10257, suffix 1567) | 15.1 |  |  |  | 15.1 | 14.6 | 15.0 | top |  |
| 12 | Pads of the Dread Wolf (13210) | 15.0 |  |  |  | 15.0 | 14.5 | 14.9 | top, guide |  |
| 13 | Nightshade Boots of Power (10222, suffix 1566) | 14.3 |  |  |  | 14.3 | 13.9 | 14.3 | top |  |
| 14 | Grand Boots of Power (15189, suffix 1566) | 14.3 |  |  |  | 14.3 | 13.9 | 14.3 | top |  |
| 15 | Peerless Boots of Power (15426, suffix 1566) | 14.3 |  |  |  | 14.3 | 13.9 | 14.3 | top |  |
| 16 | Albino Crocscale Boots (17728) | 14.0 |  |  |  | 14.0 | 13.8 | 13.9 | top |  |
| 17 | Dawn Treaders (19052) | 14.0 |  |  |  | 14.0 | 13.7 | 13.9 | top |  |
| 18 | Skulker's Leather Boots (252469) | 13.7 |  |  |  | 13.7 | 13.4 | 13.5 | top |  |
| 19 | Hivethrasher's Boots (275615) | 13.6 |  |  |  | 13.6 | 13.4 | 13.5 | top |  |
| 20 | Prowler's Leather Boots (252468) | 13.1 |  |  |  | 13.1 | 12.8 | 12.9 | top |  |
| 24 | Cadaverous Walkers (14641) | 9.6 |  |  | 2.8 | 12.3 | 12.0 | 12.2 | set partner |  |
| 25 | Defiler's Lizardhide Boots (20167) | 12.0 |  |  | 0.3 | 12.3 | 12.0 | 12.2 | set partner |  |
| 36 | Defias Enforcer's Prowlers (287021) | 10.8 |  |  |  | 10.8 | 10.5 | 10.7 | unvalued: set not in the sim |  |
| 50 | Wildheart Boots (16715) | 0.7 |  |  | 7.9 | 8.6 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Sandals (16704) | 1.3 |  |  | 0.3 | 1.7 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Sandals (16691) | 0.7 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | unvalued: set not in the sim |  |

## finger (32 of 812 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 19.6 |  |  |  | 19.6 | 21.4 | 19.9 | top, guide | yes |
| 2 | Warden's Signet of Ferocity (275981) | 19.1 |  |  |  | 19.1 | 20.6 | 19.3 | top, guide | yes |
| 3 | Watcher's Signet of Ferocity (275976) | 17.6 |  |  |  | 17.6 | 19.2 | 17.8 | top, current |  |
| 4 | Cutthroat's Signet (272408) | 16.3 |  |  |  | 16.3 | 18.1 | 16.5 | top, current |  |
| 5 | Tracker's Signet of Ferocity (275972) | 15.4 |  |  |  | 15.4 | 17.0 | 15.6 | top |  |
| 6 | Initiate's Signet of Ferocity (275968) | 13.9 |  |  |  | 13.9 | 15.6 | 14.1 | top |  |
| 7 | Blackstone Ring (17713) | 13.7 |  |  |  | 13.7 | 15.4 | 13.9 | top, guide |  |
| 8 | Tarnished Elven Ring (18500) | 13.1 |  |  |  | 13.1 | 15.0 | 13.4 | top, guide |  |
| 9 | Legionnaire's Band (19510) | 12.6 |  |  |  | 12.6 | 12.4 | 12.5 | top |  |
| 10 | Painweaver Band (13098) | 12.6 |  |  |  | 12.6 | 12.5 | 12.6 | top, guide |  |
| 11 | Opal Ring of the Tiger (11980, suffix 699) | 11.9 |  |  |  | 11.9 | 11.6 | 11.8 | top |  |
| 12 | Prismatic Band of Power (12017, suffix 1562) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top |  |
| 12 | Prismatic Band of the Tiger (12017, suffix 697) | 11.5 |  |  |  | 11.5 | 11.3 | 11.4 | top |  |
| 13 | Magma Forged Band (22255) | 11.3 |  |  |  | 11.3 | 11.1 | 11.2 | top |  |
| 14 | Innervating Band (18701) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 15 | Peridot Circle of Power (11979, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 15 | Peridot Circle of the Tiger (11979, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 16 | Vermilion Band of Power (11992, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 16 | Vermilion Band of the Tiger (11992, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 17 | Granite Ring of Power (12005, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 17 | Granite Ring of the Tiger (12005, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 18 | Jungle Ring of Power (12016, suffix 1561) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top |  |
| 18 | Jungle Ring of the Tiger (12016, suffix 696) | 10.8 |  |  |  | 10.8 | 10.6 | 10.7 | top |  |
| 19 | Drakeclaw Band of Agility (10795, suffix 267) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 19 | Drakeclaw Band of the Tiger (10795, suffix 694) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 20 | Legionnaire's Band (19511) | 10.4 |  |  |  | 10.4 | 10.2 | 10.3 | top |  |
| 31 | Venomvessel Ring (280015) | 7.4 |  |  |  | 7.4 | 9.5 | 7.7 | guide |  |
| 34 | Signet of the Soulless Rider (284102) | 8.5 |  |  |  | 8.5 | 9.4 | 8.7 | unvalued: set not in the sim |  |
| 39 | Rune Band of Wizardry (22339) | 7.3 |  |  |  | 7.3 | 9.2 | 7.6 | guide |  |
| 41 | Don Mauricio's Band of Domination (22433) | 9.0 |  |  |  | 9.0 | 8.9 | 9.0 | guide |  |
| 51 | Ring of Demonic Guile (18314) | 6.2 |  |  |  | 6.2 | 8.2 | 6.5 | guide |  |
| 136 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 7.9 | 8.6 |  |  | 16.5 | 16.6 | 16.5 | top, current |  |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 16.5 |  |  | 16.5 | 16.5 | 16.5 | top, guide | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top | yes |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.1 |  |  | 15.1 | 15.1 | 15.1 | top, current |  |
| 5 | Behemoth Bones (280065) | 12.2 |  |  |  | 12.2 | 11.8 | 12.1 | top, guide |  |
| 6 | Hand of Justice (11815) | 4.3 | 6.6 |  |  | 10.9 | 10.8 | 10.9 | top, guide |  |
| 7 | Counterattack Lodestone (18537) | 10.8 |  |  |  | 10.8 | 10.4 | 10.7 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 9.4 |  |  |  | 9.4 | 10.6 | 9.6 | top |  |
| 9 | Adaptive Combat Assistant (272437) | 6.9 | 0.6 |  |  | 7.4 | 8.5 | 8.0 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 6.2 |  |  |  | 6.2 | 8.2 | 6.5 | top, guide |  |
| 11 | Royal Seal of Eldre'Thalas (18465) | 6.2 |  |  |  | 6.2 | 8.2 | 6.5 | top |  |
| 12 | Flamebreak Talisman (280071) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 14 | Thaelemaches' Talisman (276337) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top, guide |  |
| 15 | Barov Peasant Caller (14022) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 17 | Winds of Tanaris (286556) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 19 | Scalding Flamehoof (280074) | 4.5 |  |  |  | 4.5 | 4.4 | 4.5 | top |  |
| 20 | Jewel of the Guard Captain (270225) | 4.4 |  |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 22 | Cannonball Runner (13382) | 3.1 |  |  |  | 3.1 | 4.1 | 3.3 | guide: unmodelled use |  |
| 30 | Defiler's Talisman (20072) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: unmodelled use |  |
| 31 | Defiler's Talisman (21115) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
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

## mainhand (24 of 165 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 20.2 | 5.5 |  | 25.8 | 25.8 | 25.8 | top, guide | yes |
| 2 | Heartseeker (12783) | 10.7 |  | 0.2 |  | 10.8 | 10.8 | 10.8 | top, guide |  |
| 3 | Glacial Blade (19099) | 6.9 | 2.0 |  |  | 8.9 | 8.8 | 8.9 | top |  |
| 4 | The Lobotomizer (19324) | 0.0 | 5.3 | 2.9 |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 5 | Shadowblade (2163) | 9.7 | 5.2 | -11.1 |  | 3.7 | 5.7 | 4.0 | top |  |
| 6 | Specter's Blade (18758) | 8.6 |  | -5.1 |  | 3.5 | 3.2 | 3.4 | top |  |
| 7 | Tooth of the Matriarch (280021) | 10.8 |  | -7.5 |  | 3.4 | 3.3 | 3.3 | top, guide |  |
| 8 | Scout's Blade (19542) | 9.2 |  | -7.1 |  | 2.1 | 2.0 | 2.0 | top |  |
| 9 | King Mosh's Tooth (286613) | 12.3 |  | -15.0 |  | -2.8 | -3.0 | -2.9 | top |  |
| 10 | Barman Shanker (12791) | 0.0 | 4.1 | -11.6 |  | -7.6 | -7.6 | -7.6 | top |  |
| 11 | Keris of Zul'Serak (12582) | 0.0 | 1.8 | -9.6 |  | -7.8 | -7.8 | -7.8 | top |  |
| 12 | Alcor's Sunrazor (14555) | 0.0 | 7.0 | -15.7 |  | -8.6 | -8.6 | -8.6 | top, guide |  |
| 13 | The Shadowfoot Stabber (24222) | 6.8 |  | -15.8 |  | -9.0 | -9.2 | -9.0 | top |  |
| 14 | Bloodstrike Dagger of Power (15247, suffix 1558) | 8.6 |  | -17.8 |  | -9.2 | -9.4 | -9.2 | top |  |
| 14 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 8.6 |  | -17.8 |  | -9.1 | -9.3 | -9.2 | top |  |
| 15 | Demon Blade of Power (15246, suffix 1558) | 8.6 |  | -18.0 |  | -9.4 | -9.6 | -9.4 | top |  |
| 16 | Scarlet Kris (5267) | 7.4 |  | -19.2 |  | -11.9 | -12.0 | -11.9 | top |  |
| 17 | Darrowspike (13984) | 0.0 | 6.4 | -18.9 |  | -12.5 | -12.5 | -12.5 | top |  |
| 18 | Bonescraper (13368) | 10.8 |  | -26.3 |  | -15.5 | -15.8 | -15.6 | top, guide |  |
| 19 | Tunnelweb Pincer (280085) | 8.6 |  | -24.2 |  | -15.6 | -15.7 | -15.7 | top |  |
| 20 | Fang of the Crystal Spider (13218) | 0.0 | -0.0 | -15.7 |  | -15.7 | -15.7 | -15.7 | top |  |
| 26 | Pip's Skinner (12709) | 7.2 |  | -27.2 |  | -20.1 | -20.3 | -20.1 | guide |  |
| 35 | Enchanted Azsharite Felbane Dagger (10697) | 6.5 |  | -35.5 |  | -29.0 | -29.2 | -29.1 | unvalued: unmodelled use |  |
| 42 | Julie's Dagger (6660) | 0.0 |  | -40.0 |  | -40.0 | -40.0 | -40.0 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 589 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 5.2 |  |  |  | 5.2 | 5.6 | 5.4 | top, current | yes |
| 2 | Bonescraper (13368) | 10.8 |  | -8.5 |  | 2.2 | 1.9 | 2.2 | top, guide |  |
| 3 | Felstriker (12590) | 0.0 | 12.2 | -11.0 |  | 1.2 | 1.2 | 1.2 | top, guide |  |
| 4 | Alcor's Sunrazor (14555) | 0.0 | 4.2 | -3.9 |  | 0.3 | 0.3 | 0.3 | top, guide |  |
| 5 | Lefty's Brass Knuckle (22317) | 11.4 |  | -12.1 |  | -0.7 | -0.9 | -0.8 | top |  |
| 6 | King Mosh's Tooth (286613) | 12.3 |  | -13.8 |  | -1.6 | -1.8 | -1.7 | top |  |
| 7 | Frightalon (14024) | 7.2 |  | -8.9 |  | -1.8 | -2.0 | -1.8 | top |  |
| 8 | Talon of Tor'Rel (280012) | 6.0 |  | -7.9 |  | -1.9 | -2.1 | -2.0 | top, guide |  |
| 9 | Shadowblade (2163) | 9.7 | 2.8 | -17.0 |  | -4.5 | -2.5 | -4.2 | top |  |
| 10 | Scarlet Kris (5267) | 7.4 |  | -10.0 |  | -2.6 | -2.7 | -2.7 | top |  |
| 11 | Tooth of the Matriarch (280021) | 10.8 |  | -13.9 |  | -3.0 | -3.1 | -3.1 | top, guide |  |
| 12 | Bone Slicing Hatchet (18737) | 9.2 |  | -12.5 |  | -3.3 | -3.4 | -3.4 | top |  |
| 13 | Mirah's Song (15806) | 9.7 |  | -13.8 |  | -4.1 | -4.3 | -4.2 | top, guide |  |
| 14 | The Jaw Breaker (22322) | 10.0 |  | -14.8 |  | -4.7 | -4.8 | -4.7 | top |  |
| 15 | Scout's Blade (19542) | 9.2 |  | -14.1 |  | -4.9 | -5.0 | -5.0 | top |  |
| 16 | Darrowspike (13984) | 0.0 | 3.5 | -9.6 |  | -6.2 | -6.2 | -6.2 | top |  |
| 17 | Glacial Blade (19099) | 6.9 | 1.2 | -14.6 |  | -6.5 | -6.6 | -6.6 | top |  |
| 18 | Tunnelweb Pincer (280085) | 8.6 |  | -15.5 |  | -6.9 | -6.9 | -6.9 | top |  |
| 19 | Enchanted Azsharite Felbane Dagger (10697) | 6.5 |  | -13.4 |  | -6.9 | -7.1 | -6.9 | top, unvalued: unmodelled use |  |
| 20 | Specter's Blade (18758) | 8.6 |  | -15.5 |  | -6.9 | -7.2 | -7.0 | top |  |
| 21 | Ironwood Blade (279259) | 9.9 |  | -18.8 |  | -8.9 | -7.1 | -8.6 | top, guide |  |
| 25 | Greenhammer (279261) | 12.3 |  | -21.7 |  | -9.4 | -7.6 | -9.2 | guide |  |
| 26 | Heartseeker (12783) | 10.7 |  | -18.4 |  | -7.7 | -7.7 | -7.7 | guide |  |
| 31 | Julie's Dagger (6660) | 0.0 |  | -9.5 |  | -9.5 | -9.5 | -9.5 | unvalued: unmodelled chance on hit |  |
| 40 | The Lobotomizer (19324) | 0.0 | 2.9 | -13.8 |  | -10.9 | -10.9 | -10.9 | guide |  |
| 51 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -12.9 |  | -12.9 | -12.9 | -12.9 | guide |  |
| 76 | Hurd Smasher (13198) | 0.0 |  | -17.0 |  | -17.0 | -17.0 | -17.0 | unvalued: unmodelled chance on hit |  |
| 88 | Jang'thraze the Protector (9380) | 0.0 |  | -20.8 |  | -20.8 | -20.8 | -20.8 | unvalued: unmodelled use, chance on hit |  |
| 96 | Fist of the Damned (10804) | 0.0 |  | -22.1 |  | -22.1 | -22.1 | -22.1 | unvalued: unmodelled chance on hit |  |
| 126 | Serenity (12781) | 0.0 |  | -30.1 |  | -30.1 | -30.1 | -30.1 | unvalued: unmodelled chance on hit |  |

## ranged (21 of 327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.7 |  |  |  | 7.7 | 9.6 | 8.0 | top, guide |  |
| 2 | Blackcrow (12651) | 7.7 |  |  |  | 7.7 | 9.4 | 7.9 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 8.4 |  |  |  | 8.4 | 9.2 | 8.5 | top, guide | yes |
| 4 | Bloodseeker (19107) | 7.9 |  |  |  | 7.9 | 7.8 | 7.9 | top, guide |  |
| 5 | Riphook (12653) | 7.9 |  |  |  | 7.9 | 7.7 | 7.8 | top |  |
| 6 | Ancient Bone Bow (18680) | 7.6 |  |  |  | 7.6 | 7.5 | 7.5 | top, current |  |
| 7 | Assassin's Throwing Axe (21135) | 7.6 |  |  |  | 7.6 | 7.5 | 7.5 | top |  |
| 8 | Escape Plan (287026) | 7.6 |  |  |  | 7.6 | 7.5 | 7.5 | top |  |
| 9 | Crystal Slugthrower (20722) | 7.4 |  |  |  | 7.4 | 7.1 | 7.3 | top |  |
| 10 | Eaglehorn Long Bow (13023) | 7.1 |  |  |  | 7.1 | 7.0 | 7.0 | top |  |
| 11 | Truesight Rifle (280083) | 7.0 |  |  |  | 7.0 | 6.9 | 7.0 | top |  |
| 12 | Guttbuster (13139) | 6.7 |  |  |  | 6.7 | 6.6 | 6.6 | top |  |
| 13 | Archstrike Bow of Power (15289, suffix 1555) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top |  |
| 13 | Archstrike Bow of the Tiger (15289, suffix 684) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top |  |
| 14 | Hawkeye Bow of Power (15296, suffix 1555) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top |  |
| 15 | Heartseeking Crossbow (13040) | 6.4 |  |  |  | 6.4 | 6.3 | 6.3 | top |  |
| 16 | Houndmaster's Rifle (11629) | 6.4 |  |  |  | 6.4 | 6.2 | 6.3 | top |  |
| 17 | Blasthorn Bow of Power (15288, suffix 1554) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |
| 18 | Burnside Rifle of Power (15324, suffix 1554) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |
| 19 | Sharpshooter Harquebus of Power (15325, suffix 1554) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |
| 20 | Gryphonwing Long Bow (13022) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |

