# Shortlist: rogue_assassination

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6d97f3867d2d4a96a636`, in 1m39s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.3% (above 8% hit).

Final set: hit 10.8% (above 8% hit).

Weights per point (the six largest):

- current: Crit 7.2221, Hit 6.4087, Expertise 6.0463, Agility 0.5786, Strength 0.3179, AttackPower 0.2943
- below 8% hit: Hit 7.5333, Crit 7.0169, Expertise 5.2659, Agility 0.5528, Strength 0.3085, AttackPower 0.2856
- above 8% hit: Crit 7.1876, Hit 6.3079, Expertise 6.0801, Agility 0.5719, Strength 0.3173, AttackPower 0.2938

## head (26 of 905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outlaw's Collar (279253) | 24.4 |  |  |  | 24.4 | 23.5 | 24.2 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 20.6 |  |  |  | 20.6 | 22.7 | 20.4 | top, guide |  |
| 3 | Shadowcraft Cap (16707) | 14.4 |  |  | 6.3 | 20.7 | 20.1 | 20.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Eye of Rend (12587) | 19.6 |  |  |  | 19.6 | 19.7 | 19.5 | top, guide |  |
| 5 | Scarlet Executioner's Guise (284086) | 17.2 |  |  |  | 17.2 | 18.7 | 17.1 | top |  |
| 6 | Supreme Crown of the Tiger (15439, suffix 723) | 17.0 |  |  |  | 17.0 | 16.4 | 16.9 | top |  |
| 7 | Ragefury Eyepatch (11735) | 16.8 |  |  |  | 16.8 | 16.3 | 16.7 | top |  |
| 8 | Deathmaw's Guise (282049) | 16.8 |  |  |  | 16.8 | 16.1 | 16.6 | top |  |
| 9 | Adventurer's Bandana of Power (10261, suffix 1574) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top |  |
| 10 | Mighty Helmet of the Tiger (10150, suffix 720) | 16.1 |  |  |  | 16.1 | 15.5 | 16.0 | top |  |
| 11 | Nightshade Helmet of the Tiger (10226, suffix 720) | 16.1 |  |  |  | 16.1 | 15.5 | 16.0 | top |  |
| 12 | Grand Crown of the Tiger (15193, suffix 720) | 16.1 |  |  |  | 16.1 | 15.5 | 16.0 | top |  |
| 13 | Helm of Fire (8348) | 10.3 | 5.6 |  |  | 16.0 | 15.5 | 15.8 | top |  |
| 14 | Defias Enforcer's Mask (287019) | 15.8 |  |  |  | 15.8 | 14.7 | 15.8 | top, unvalued: set not in the sim |  |
| 15 | Warbear Helm (252485) | 15.4 |  |  |  | 15.4 | 14.8 | 15.3 | top |  |
| 16 | Peerless Headband of Power (15430, suffix 1572) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top |  |
| 17 | Ghostshroud (11925) | 15.0 |  |  |  | 15.0 | 14.4 | 14.9 | top |  |
| 18 | Blue Suede Hat (252482) | 15.0 |  |  |  | 15.0 | 14.4 | 14.9 | top |  |
| 19 | Horns of Varrox (280076) | 15.0 |  |  |  | 15.0 | 14.5 | 14.9 | top |  |
| 21 | Praetorian Coif of Power (15185, suffix 1571) | 14.7 |  |  |  | 14.7 | 14.3 | 14.7 | top |  |
| 37 | Wildheart Cowl (16720) | 2.7 |  |  | 7.6 | 10.2 | 10.1 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Mask (16698) | 1.5 |  |  | 0.3 | 1.8 | 1.8 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Magister's Crown (16686) | 1.1 |  |  | 0.3 | 1.4 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Devout Crown (16693) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (25 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mark of Fordring (15411) | 14.9 |  |  |  | 14.9 | 14.4 | 14.8 | top, current | yes |
| 2 | Beads of Ogre Might (22150) | 13.8 |  |  |  | 13.8 | 14.7 | 13.7 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 14.6 |  |  |  | 14.6 | 14.0 | 14.5 | top |  |
| 4 | Pendant of Celerity (22340) | 12.2 |  |  |  | 12.2 | 13.1 | 12.0 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 8.8 |  |  |  | 8.8 | 10.2 | 8.7 | top, guide |  |
| 6 | Star of Mystaria (12103) | 8.7 |  |  |  | 8.7 | 10.1 | 8.5 | top |  |
| 7 | Imperial Jewel (11933) | 9.8 |  |  |  | 9.8 | 9.5 | 9.8 | top, guide |  |
| 8 | Sentimental Locket (276740) | 8.6 |  |  |  | 8.6 | 9.7 | 8.5 | top, guide |  |
| 9 | Prismatic Pendant of the Tiger (12048, suffix 697) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 10 | Will of the Martyr (17044) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top |  |
| 11 | Scout's Medallion (19534) | 9.1 |  |  |  | 9.1 | 8.7 | 9.0 | top |  |
| 12 | Vermilion Necklace of the Tiger (12027, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 13 | Granite Necklace of the Tiger (12036, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 14 | Jungle Necklace of Power (12046, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top |  |
| 15 | Evil Eye Pendant (18381) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 16 | Nacreous Shell Necklace (22403) | 7.2 |  |  |  | 7.2 | 8.3 | 7.1 | top |  |
| 17 | Quicksilver Pendant of Power (12026, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 18 | Obsidian Pendant of Power (12035, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 19 | Swamp Pendant of Power (12045, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | top |  |
| 21 | Everstaring Abomination Eye (284097) | 7.0 |  |  |  | 7.0 | 8.1 | 6.9 | top |  |
| 23 | Marble Necklace of the Tiger (12034, suffix 693) | 8.1 |  |  |  | 8.1 | 7.8 | 8.0 | top |  |
| 68 | Lei of Lilies (1315) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 69 | Drakefire Amulet (16309) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | guide |  |
| 77 | Lady Alizabeth's Pendant (13002) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |

## shoulder (25 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 23.4 |  |  |  | 23.4 | 22.5 | 23.2 | top |  |
| 2 | Darkmantle Spaulders (226826) | 17.6 |  |  | 5.6 | 23.2 | 23.2 | 23.0 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 3 | Stormshroud Shoulders (15058) | 7.8 |  |  | 15.2 | 23.0 | 22.7 | 22.9 | top, guide |  |
| 4 | Defiler's Leather Shoulders (20194) | 20.0 |  |  | 2.2 | 22.2 | 21.5 | 22.1 | top |  |
| 5 | Shadowcraft Spaulders (16708) | 14.4 |  |  | 6.3 | 20.7 | 20.3 | 20.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Truestrike Shoulders (12927) | 17.1 |  |  |  | 17.1 | 18.6 | 17.0 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 16.6 |  |  | 0.4 | 17.0 | 16.4 | 16.9 | top |  |
| 8 | Wyrmhide Spaulders (12082) | 13.1 |  |  |  | 13.1 | 14.7 | 13.0 | top, guide |  |
| 9 | Wyrmtongue Shoulders (13358) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 10 | Dark Warder's Pauldrons (22241) | 13.7 |  |  |  | 13.7 | 13.1 | 13.5 | top |  |
| 11 | Death's Clutch (14503) | 13.3 |  |  |  | 13.3 | 13.6 | 13.1 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 13.1 |  |  |  | 13.1 | 12.5 | 12.9 | top |  |
| 13 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 12.6 |  |  |  | 12.6 | 12.1 | 12.4 | top |  |
| 14 | Supreme Shoulders of the Tiger (15441, suffix 708) | 12.6 |  |  |  | 12.6 | 12.1 | 12.4 | top |  |
| 15 | Defias Enforcer's Shoulderpads (276741) | 12.5 |  |  |  | 12.5 | 12.1 | 12.4 | top, unvalued: set not in the sim |  |
| 16 | Mighty Spaulders of Agility (10153, suffix 363) | 12.2 |  |  |  | 12.2 | 11.6 | 12.0 | top |  |
| 17 | Nightshade Spaulders of Power (10228, suffix 1566) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 18 | Peerless Shoulders of the Tiger (15432, suffix 705) | 11.7 |  |  |  | 11.7 | 11.2 | 11.6 | top |  |
| 19 | Grand Shoulders of the Tiger (15693, suffix 705) | 11.7 |  |  |  | 11.7 | 11.2 | 11.6 | top |  |
| 20 | Atal'ai Spaulders of Agility (10783, suffix 362) | 11.6 |  |  |  | 11.6 | 11.1 | 11.4 | top |  |
| 34 | Wildheart Spaulders (16718) | 0.8 |  |  | 7.6 | 8.4 | 8.3 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Mantle (16701) | 1.3 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 15.0 |  |  |  | 15.0 | 15.9 | 14.9 | top, guide | yes |
| 2 | Cape of the Black Baron (13340) | 14.6 |  |  |  | 14.6 | 14.0 | 14.5 | top, current |  |
| 3 | Deathguard's Cloak (20068) | 13.4 |  |  |  | 13.4 | 13.0 | 13.4 | top |  |
| 4 | Shifting Cloak (18511) | 10.2 |  |  |  | 10.2 | 9.8 | 10.1 | top, guide |  |
| 5 | Blackveil Cape (11626) | 10.0 |  |  |  | 10.0 | 9.6 | 9.9 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 9.7 |  |  |  | 9.7 | 9.2 | 9.6 | top, guide |  |
| 7 | Windserpent Scaled Cloak (284866) | 9.0 |  |  |  | 9.0 | 9.3 | 8.9 | top |  |
| 8 | Predator's Shroud (287044) | 9.1 |  |  |  | 9.1 | 8.7 | 9.0 | top |  |
| 9 | Master's Cloak of the Tiger (10249, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 10 | Adventurer's Cape of the Tiger (10258, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 11 | Masterwork Cape of the Tiger (10267, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 12 | Supreme Cape of the Tiger (15437, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 13 | Blisterbane Wrap (12552) | 8.8 |  |  |  | 8.8 | 8.4 | 8.7 | top |  |
| 14 | Mighty Cloak of Agility (10148, suffix 267) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 15 | Mercurial Cloak of Agility (10159, suffix 267) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 16 | Dark Phantom Cape (13122) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 17 | Triumphant Cloak of Agility (15681, suffix 267) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 18 | Horseman's Unyielding Shroud (284100) | 8.6 |  |  |  | 8.6 | 8.3 | 8.5 | top, unvalued: set not in the sim |  |
| 19 | Arcanoweave Cloak (272411) | 7.3 |  |  |  | 7.3 | 8.4 | 7.2 | top |  |
| 21 | Elegant Cloak of Power (10212, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 23 | Eternal Cloak of Power (14331, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 25 | Stalwart Cloak (272415) | 7.1 |  |  |  | 7.1 | 8.2 | 7.0 | top |  |

## chest (26 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 35.0 |  |  |  | 35.0 | 35.0 | 34.7 | top, current | yes |
| 2 | Stormshroud Armor (15056) | 14.4 |  |  | 15.2 | 29.6 | 29.2 | 29.5 | top, guide |  |
| 3 | Timbermaw Tunic (252484) | 28.1 |  |  |  | 28.1 | 27.1 | 28.0 | top, guide |  |
| 4 | Shadowcraft Tunic (16721) | 20.8 |  |  | 6.3 | 27.0 | 27.2 | 26.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Cadaverous Armor (14637) | 18.1 |  |  | 2.6 | 20.7 | 20.1 | 20.6 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 19.5 |  |  |  | 19.5 | 18.9 | 19.4 | top |  |
| 7 | Tombstone Breastplate (13944) | 18.8 |  |  |  | 18.8 | 18.3 | 18.7 | top, guide |  |
| 8 | Nightbrace Tunic (12603) | 18.7 |  |  |  | 18.7 | 18.0 | 18.6 | top |  |
| 9 | Defias Enforcer's Chest (287020) | 17.7 |  |  |  | 17.7 | 17.0 | 17.5 | top, unvalued: set not in the sim |  |
| 10 | Mighty Tunic of Power (10151, suffix 1575) | 17.1 |  |  |  | 17.1 | 16.6 | 17.0 | top |  |
| 11 | Adventurer's Tunic of Power (10264, suffix 1575) | 17.1 |  |  |  | 17.1 | 16.6 | 17.0 | top |  |
| 12 | Supreme Breastplate of Power (15442, suffix 1575) | 17.1 |  |  |  | 17.1 | 16.6 | 17.0 | top |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 17.0 |  |  |  | 17.0 | 16.4 | 16.9 | top |  |
| 14 | Grand Breastplate of Power (15195, suffix 1574) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top |  |
| 15 | Peerless Armor of Power (15433, suffix 1574) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 15.6 |  |  |  | 15.6 | 14.9 | 15.4 | top |  |
| 17 | Wanderer's Armor of Power (10105, suffix 1572) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top |  |
| 18 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top |  |
| 19 | Robes of Dark Summons (280057) | 13.4 |  |  |  | 13.4 | 15.3 | 13.2 | top |  |
| 20 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 15.2 |  |  |  | 15.2 | 14.6 | 15.1 | top |  |
| 21 | Fungus Shroud Armor (17742) | 14.9 |  |  |  | 14.9 | 14.3 | 14.8 | top |  |
| 40 | Wildheart Vest (16706) | 0.8 |  |  | 7.6 | 8.4 | 8.4 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Dreadmist Robe (16700) | 1.7 |  |  | 0.3 | 2.0 | 1.9 | 2.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Robes (16688) | 1.1 |  |  | 0.3 | 1.4 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Devout Robe (16690) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (24 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowcraft Bracers (16710) | 9.0 |  |  | 6.3 | 15.3 | 14.9 | 15.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 2 | Forest Stalker's Bracers (19587) | 14.9 |  |  |  | 14.9 | 14.3 | 14.7 | top |  |
| 3 | Darkmantle Bracers (226830) | 9.1 |  |  | 5.6 | 14.7 | 14.3 | 14.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Bracers of the Eclipse (18375) | 13.3 |  |  |  | 13.3 | 12.8 | 13.2 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 13.0 |  |  |  | 13.0 | 12.5 | 12.9 | top |  |
| 6 | Deepfury Bracers (13120) | 10.1 |  |  |  | 10.1 | 9.7 | 10.0 | top, guide |  |
| 7 | Blackmist Armguards (12966) | 8.6 |  |  |  | 8.6 | 9.7 | 8.5 | top, guide |  |
| 8 | Wildheart Bracers (16714) | 1.8 |  |  | 7.6 | 9.3 | 9.3 | 9.3 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Wristguards of Renown (22204) | 9.1 |  |  |  | 9.1 | 8.7 | 9.0 | top, guide |  |
| 10 | Mighty Armsplints of the Tiger (10147, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 11 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 12 | Supreme Bracers of the Tiger (15436, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 13 | Warpwood Bracers (270124) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 14 | Nightshade Armguards of Power (10223, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top |  |
| 15 | Darkwater Bracers of Power (10800, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top |  |
| 16 | Cinderhide Armsplints of Power (11764, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top |  |
| 17 | Grand Armguards of Power (15188, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 18 | Peerless Bracers of Power (15425, suffix 1560) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 8.1 |  |  |  | 8.1 | 7.8 | 8.0 | top |  |
| 20 | Skulker's Leather Bracers (252540) | 7.7 |  |  |  | 7.7 | 7.4 | 7.6 | top |  |
| 21 | Swashbuckler's Bracers of Power (10184, suffix 1559) | 7.7 |  |  |  | 7.7 | 7.4 | 7.6 | top |  |
| 43 | Magister's Bindings (16683) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Dreadmist Bracers (16703) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Bracers (16697) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (24 of 888 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 13.6 |  |  | 15.2 | 28.8 | 29.7 | 28.7 | top, guide |  |
| 2 | Devilsaur Gauntlets (15063) | 15.9 |  |  | 6.2 | 22.1 | 21.6 | 22.0 | top, current |  |
| 3 | Darkmantle Grips (226828) | 16.0 |  |  | 5.6 | 21.6 | 20.9 | 21.4 | top, guide: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Raider Gloves (272099) | 19.8 |  |  |  | 19.8 | 19.0 | 19.6 | top |  |
| 5 | Shadowcraft Gloves (16712) | 11.4 |  |  | 6.3 | 17.7 | 17.2 | 17.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Raider Gloves (272100) | 17.0 |  |  |  | 17.0 | 16.3 | 16.9 | top |  |
| 7 | Cadaverous Gloves (14640) | 13.4 |  |  | 2.6 | 15.9 | 15.5 | 15.9 | top |  |
| 8 | Timbermaw Brawlers (19049) | 15.2 |  |  |  | 15.2 | 14.6 | 15.1 | top, guide |  |
| 9 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top |  |
| 10 | Gordok's Gloves (18368) | 12.9 |  |  |  | 12.9 | 12.4 | 12.8 | top |  |
| 11 | Skul's Fingerbone Claws (13395) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top |  |
| 12 | Studded Timbermaw Brawlers (227809) | 12.8 |  |  |  | 12.8 | 12.3 | 12.7 | top |  |
| 13 | Adventurer's Gloves of Power (10260, suffix 1567) | 12.4 |  |  |  | 12.4 | 12.0 | 12.3 | top |  |
| 14 | Supreme Gloves of Power (15438, suffix 1567) | 12.4 |  |  |  | 12.4 | 12.0 | 12.3 | top |  |
| 15 | Panic Hands (260211) | 12.3 |  |  |  | 12.3 | 11.8 | 12.2 | top |  |
| 16 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 12.2 |  |  |  | 12.2 | 11.7 | 12.1 | top |  |
| 17 | Grand Gauntlets of Power (15192, suffix 1566) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 18 | Nightshade Gloves of the Tiger (10225, suffix 705) | 11.7 |  |  |  | 11.7 | 11.2 | 11.6 | top |  |
| 19 | Peerless Gloves of the Tiger (15429, suffix 705) | 11.7 |  |  |  | 11.7 | 11.2 | 11.6 | top |  |
| 20 | Skulker's Leather Gauntlets (252548) | 11.4 |  |  |  | 11.4 | 10.9 | 11.3 | top |  |
| 39 | Dreadmist Wraps (16705) | 7.0 |  |  | 0.3 | 7.4 | 8.5 | 7.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Wildheart Gloves (16717) | 0.2 |  |  | 7.6 | 7.8 | 7.8 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Gloves (16684) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Devout Gloves (16692) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (25 of 743 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 25.5 |  |  |  | 25.5 | 27.2 | 25.1 | top, guide | yes |
| 2 | Defiler's Leather Girdle (20190) | 17.6 |  |  | 2.2 | 19.8 | 19.2 | 19.7 | top |  |
| 3 | Darkmantle Belt (226832) | 13.6 |  |  | 5.6 | 19.2 | 18.6 | 19.1 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Ferocity of the Timbermaw (227805) | 18.5 |  |  |  | 18.5 | 17.8 | 18.4 | top |  |
| 5 | Shadowcraft Belt (16713) | 11.4 |  |  | 6.3 | 17.7 | 17.2 | 17.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Might of the Timbermaw (19044) | 15.2 |  |  |  | 15.2 | 14.6 | 15.1 | top, guide |  |
| 7 | Cadaverous Belt (14636) | 12.3 |  |  | 2.6 | 14.9 | 14.5 | 14.9 | top |  |
| 8 | Defiler's Leather Girdle (20193) | 13.4 |  |  |  | 13.4 | 13.0 | 13.3 | top |  |
| 9 | Belt of the Trickster (22325) | 13.1 |  |  |  | 13.1 | 12.6 | 13.0 | top, guide |  |
| 10 | Skulker's Leather Waistguard (252474) | 12.4 |  |  |  | 12.4 | 11.9 | 12.3 | top, guide |  |
| 11 | Adventurer's Belt of the Tiger (10259, suffix 706) | 12.2 |  |  |  | 12.2 | 11.7 | 12.1 | top |  |
| 12 | Cloudrunner Girdle (13252) | 12.2 |  |  |  | 12.2 | 11.7 | 12.1 | top, guide |  |
| 13 | Supreme Sash of the Tiger (15434, suffix 706) | 12.2 |  |  |  | 12.2 | 11.7 | 12.1 | top |  |
| 14 | Belt of Shadows (260196) | 11.9 |  |  |  | 11.9 | 11.4 | 11.8 | top |  |
| 15 | Prowler's Leather Waistguard (252473) | 11.9 |  |  |  | 11.9 | 11.4 | 11.8 | top |  |
| 16 | Girdle of Beastial Fury (11686) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | top |  |
| 17 | Mighty Girdle of the Tiger (10145, suffix 705) | 11.7 |  |  |  | 11.7 | 11.2 | 11.6 | top |  |
| 18 | Nightshade Girdle of the Tiger (10221, suffix 705) | 11.7 |  |  |  | 11.7 | 11.2 | 11.6 | top |  |
| 19 | Serpentine Sash (13118) | 11.6 |  |  |  | 11.6 | 11.1 | 11.5 | top |  |
| 20 | Grand Belt of the Tiger (15191, suffix 702) | 10.8 |  |  |  | 10.8 | 10.3 | 10.7 | top |  |
| 35 | Wildheart Belt (16716) | 0.6 |  |  | 7.6 | 8.2 | 8.2 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Defiler's Lizardhide Girdle (20171) | 7.5 |  |  | 0.4 | 8.0 | 7.8 | 7.9 | set partner |  |
| 64 | Dreadmist Belt (16702) | 1.2 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Magister's Belt (16685) | 0.9 |  |  | 0.3 | 1.3 | 1.2 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (25 of 975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Pants (15057) | 14.4 |  |  | 15.2 | 29.6 | 29.2 | 29.5 | top |  |
| 2 | Devilsaur Leggings (15062) | 21.3 |  |  | 6.2 | 27.5 | 26.9 | 27.5 | top, current |  |
| 3 | Outrider's Leather Pants (22740) | 24.7 |  |  |  | 24.7 | 23.7 | 24.5 | top | yes |
| 4 | Plaguehound Leggings (18736) | 24.2 |  |  |  | 24.2 | 24.5 | 23.9 | top, guide |  |
| 5 | Darkmantle Pants (226827) | 18.9 |  |  | 5.6 | 24.5 | 24.3 | 24.2 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Blademaster Leggings (12963) | 20.7 |  |  |  | 20.7 | 21.4 | 20.5 | top, guide |  |
| 7 | Shadowcraft Pants (16709) | 15.1 |  |  | 6.3 | 21.4 | 20.7 | 21.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Warbear Woolies (15065) | 19.9 |  |  |  | 19.9 | 19.1 | 19.7 | top |  |
| 9 | Cadaverous Leggings (14638) | 16.1 |  |  | 2.6 | 18.7 | 18.2 | 18.7 | top |  |
| 10 | Defias Enforcer's Legguards (276746) | 18.0 |  |  |  | 18.0 | 18.6 | 17.7 | top, guide: set not in the sim |  |
| 11 | Adventurer's Legguards of Power (10262, suffix 1575) | 17.1 |  |  |  | 17.1 | 16.6 | 17.0 | top |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 17.0 |  |  |  | 17.0 | 16.4 | 16.9 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 17.0 |  |  |  | 17.0 | 16.4 | 16.9 | top |  |
| 14 | Nightshade Leggings of Power (10227, suffix 1574) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top |  |
| 15 | Grand Legguards of Power (15194, suffix 1574) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top |  |
| 16 | Wanderer's Leggings of Power (10112, suffix 1572) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top |  |
| 17 | Peerless Leggings of Power (15431, suffix 1572) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top |  |
| 18 | Traveler's Leggings (8300) | 15.2 |  |  |  | 15.2 | 14.6 | 15.1 | top |  |
| 19 | Blademaster Hakama (276340) | 15.0 |  |  |  | 15.0 | 14.3 | 14.8 | top |  |
| 21 | Praetorian Leggings of Power (15186, suffix 1571) | 14.7 |  |  |  | 14.7 | 14.3 | 14.7 | top |  |
| 22 | Dire Warbear Woolies (227804) | 13.7 |  |  |  | 13.7 | 14.5 | 13.6 | top |  |
| 32 | Wildheart Kilt (16719) | 4.9 |  |  | 7.6 | 12.5 | 12.3 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Magister's Leggings (16687) | 6.7 |  |  | 0.3 | 7.1 | 8.0 | 7.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Leggings (16699) | 1.4 |  |  | 0.3 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Devout Skirt (16694) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (28 of 805 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 19.1 |  |  | 5.6 | 24.6 | 24.8 | 24.4 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 2 | Shadowcraft Boots (16711) | 14.5 |  |  | 6.3 | 20.7 | 20.5 | 20.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Drudge Boots (21532) | 14.9 |  |  |  | 14.9 | 14.3 | 14.8 | top |  |
| 4 | Defiler's Leather Boots (20186) | 12.4 |  |  | 2.2 | 14.6 | 14.1 | 14.5 | top |  |
| 5 | Dunestalker's Boots (20715) | 14.3 |  |  |  | 14.3 | 13.7 | 14.2 | top |  |
| 6 | Apprentice's Protective Treads (280078) | 14.1 |  |  |  | 14.1 | 13.6 | 14.0 | top |  |
| 7 | Swiftwalker Boots (12553) | 14.1 |  |  |  | 14.1 | 13.5 | 14.0 | top, guide |  |
| 8 | Mongoose Boots (18506) | 13.7 |  |  |  | 13.7 | 13.1 | 13.6 | top, guide |  |
| 9 | Supreme Shoes of the Tiger (15435, suffix 708) | 12.6 |  |  |  | 12.6 | 12.1 | 12.4 | top |  |
| 10 | Pads of the Dread Wolf (13210) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | top, guide |  |
| 11 | Mighty Boots of Power (10146, suffix 1567) | 12.4 |  |  |  | 12.4 | 12.0 | 12.3 | top |  |
| 12 | Adventurer's Boots of Power (10257, suffix 1567) | 12.4 |  |  |  | 12.4 | 12.0 | 12.3 | top |  |
| 13 | Albino Crocscale Boots (17728) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 14 | Dawn Treaders (19052) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 15 | Nightshade Boots of Power (10222, suffix 1566) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 16 | Grand Boots of Power (15189, suffix 1566) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 17 | Peerless Boots of Power (15426, suffix 1566) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 18 | Hivethrasher's Boots (275615) | 11.5 |  |  |  | 11.5 | 10.9 | 11.3 | top |  |
| 19 | Skulker's Leather Boots (252469) | 11.4 |  |  |  | 11.4 | 11.0 | 11.3 | top |  |
| 20 | Prowler's Leather Boots (252468) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top |  |
| 23 | Cadaverous Walkers (14641) | 8.0 |  |  | 2.6 | 10.6 | 10.3 | 10.5 | set partner |  |
| 24 | Defiler's Lizardhide Boots (20167) | 10.1 |  |  | 0.4 | 10.5 | 10.1 | 10.4 | set partner |  |
| 36 | Defias Enforcer's Prowlers (287021) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | unvalued: set not in the sim |  |
| 39 | Wildheart Boots (16715) | 0.7 |  |  | 7.6 | 8.3 | 8.2 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Sandals (16704) | 1.3 |  |  | 0.3 | 1.6 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Sandals (16691) | 0.6 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | unvalued: set not in the sim |  |

## finger (26 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 18.2 |  |  |  | 18.2 | 19.0 | 18.1 | top, guide | yes |
| 2 | Cutthroat's Signet (272408) | 14.9 |  |  |  | 14.9 | 15.6 | 14.7 | top, current | yes |
| 3 | Blackstone Ring (17713) | 12.6 |  |  |  | 12.6 | 13.5 | 12.5 | top, guide |  |
| 4 | Tarnished Elven Ring (18500) | 12.2 |  |  |  | 12.2 | 13.1 | 12.0 | top, guide |  |
| 5 | Painweaver Band (13098) | 11.2 |  |  |  | 11.2 | 10.8 | 11.1 | top, guide |  |
| 6 | Legionnaire's Band (19510) | 10.6 |  |  |  | 10.6 | 10.1 | 10.5 | top |  |
| 7 | Opal Ring of the Tiger (11980, suffix 699) | 9.9 |  |  |  | 9.9 | 9.5 | 9.8 | top |  |
| 8 | Prismatic Band of the Tiger (12017, suffix 697) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 9 | Magma Forged Band (22255) | 9.5 |  |  |  | 9.5 | 9.1 | 9.4 | top |  |
| 10 | Innervating Band (18701) | 9.1 |  |  |  | 9.1 | 8.7 | 9.0 | top |  |
| 11 | Peridot Circle of the Tiger (11979, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 12 | Vermilion Band of the Tiger (11992, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 13 | Granite Ring of the Tiger (12005, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 14 | Jungle Ring of the Tiger (12016, suffix 696) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 15 | Don Rodrigo's Band (21563) | 8.8 |  |  |  | 8.8 | 8.5 | 8.7 | top |  |
| 16 | Venomvessel Ring (280015) | 7.6 |  |  |  | 7.6 | 8.8 | 7.4 | top, guide |  |
| 17 | Drakeclaw Band of Agility (10795, suffix 267) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 17 | Drakeclaw Band of the Tiger (10795, suffix 694) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 18 | Legionnaire's Band (19511) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 19 | Rune Band of Wizardry (22339) | 7.5 |  |  |  | 7.5 | 8.5 | 7.4 | top, guide |  |
| 20 | Queen Guard's Royal Seal (284282) | 8.4 |  |  |  | 8.4 | 8.1 | 8.3 | top |  |
| 21 | Myrmidon's Signet (2246) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 22 | Don Mauricio's Band of Domination (22433) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top, guide |  |
| 28 | Signet of the Soulless Rider (284102) | 7.7 |  |  |  | 7.7 | 8.1 | 7.6 | top, unvalued: set not in the sim |  |
| 37 | Ring of Demonic Guile (18314) | 6.4 |  |  |  | 6.4 | 7.5 | 6.3 | guide |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 7.2 | 9.4 |  |  | 16.6 | 16.4 | 16.6 | top, current |  |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 16.2 |  |  | 16.2 | 16.2 | 16.2 | top, guide | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top | yes |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.6 |  |  | 14.6 | 14.6 | 14.6 | top, current |  |
| 5 | Behemoth Bones (280065) | 10.0 |  |  |  | 10.0 | 9.7 | 10.0 | top, guide |  |
| 6 | Hand of Justice (11815) | 3.5 | 5.9 |  |  | 9.5 | 9.4 | 9.5 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 8.6 |  |  |  | 8.6 | 9.3 | 8.5 | top |  |
| 8 | Counterattack Lodestone (18537) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top, guide |  |
| 9 | Smolderweb's Eye (13213) | 6.4 |  |  |  | 6.4 | 7.5 | 6.3 | top, guide |  |
| 10 | Royal Seal of Eldre'Thalas (18465) | 6.4 |  |  |  | 6.4 | 7.5 | 6.3 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 6.7 | 0.8 |  |  | 7.4 | 6.6 | 7.5 | top, guide |  |
| 12 | Barov Peasant Caller (14022) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 14 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 15 | Flamebreak Talisman (280071) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 16 | Thaelemaches' Talisman (276337) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | top, guide |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 18 | Winds of Tanaris (286556) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |
| 19 | Jewel of the Guard Captain (270225) | 4.1 |  |  |  | 4.1 | 3.9 | 4.0 | top |  |
| 20 | Scalding Flamehoof (280074) | 3.8 |  |  |  | 3.8 | 3.6 | 3.7 | top |  |
| 21 | Cannonball Runner (13382) | 3.2 |  |  |  | 3.2 | 3.8 | 3.2 | top, guide: unmodelled use |  |
| 31 | Defiler's Talisman (20072) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: unmodelled use |  |
| 32 | Defiler's Talisman (21115) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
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
| 1 | Felstriker (12590) | 0.0 | 15.4 | 4.0 |  | 19.4 | 19.4 | 19.4 | top, guide | yes |
| 2 | Heartseeker (12783) | 9.5 |  | 0.8 |  | 10.3 | 10.0 | 10.2 | top, guide |  |
| 3 | Glacial Blade (19099) | 5.8 | 1.7 |  |  | 7.5 | 7.2 | 7.4 | top, current |  |
| 4 | Shadowblade (2163) | 9.3 | 4.7 | -8.1 |  | 5.9 | 6.9 | 5.7 | top |  |
| 5 | The Lobotomizer (19324) | 0.0 | 4.3 | 2.2 |  | 6.5 | 6.5 | 6.5 | top, guide |  |
| 6 | Tooth of the Matriarch (280021) | 9.4 |  | -4.8 |  | 4.6 | 4.2 | 4.5 | top, guide |  |
| 7 | Specter's Blade (18758) | 7.1 |  | -3.3 |  | 3.7 | 3.5 | 3.7 | top |  |
| 8 | Scout's Blade (19542) | 7.8 |  | -5.4 |  | 2.4 | 2.0 | 2.3 | top |  |
| 9 | King Mosh's Tooth (286613) | 10.2 |  | -8.6 |  | 1.6 | 1.2 | 1.5 | top, guide |  |
| 10 | Alcor's Sunrazor (14555) | 0.0 | 6.2 | -8.7 |  | -2.5 | -2.5 | -2.5 | top, guide |  |
| 11 | Barman Shanker (12791) | 0.0 | 3.1 | -6.9 |  | -3.8 | -3.8 | -3.8 | top |  |
| 12 | Scarlet Kris (5267) | 6.3 |  | -10.1 |  | -3.8 | -4.1 | -3.9 | top, guide |  |
| 13 | Darrowspike (13984) | 0.0 | 5.6 | -9.9 |  | -4.3 | -4.3 | -4.3 | top |  |
| 14 | Keris of Zul'Serak (12582) | 0.0 | 1.6 | -6.4 |  | -4.8 | -4.8 | -4.8 | top |  |
| 15 | The Shadowfoot Stabber (24222) | 5.7 |  | -10.7 |  | -5.0 | -5.2 | -5.0 | top |  |
| 16 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 7.2 |  | -12.2 |  | -5.1 | -5.3 | -5.1 | top |  |
| 17 | Demon Blade of Power (15246, suffix 1558) | 7.1 |  | -12.3 |  | -5.2 | -5.4 | -5.2 | top |  |
| 18 | Bonescraper (13368) | 8.8 |  | -14.8 |  | -6.0 | -6.3 | -6.0 | top, guide |  |
| 19 | Tunnelweb Pincer (280085) | 7.5 |  | -14.7 |  | -7.2 | -7.4 | -7.2 | top |  |
| 20 | Fang of the Crystal Spider (13218) | 0.0 |  | -9.0 |  | -9.0 | -9.0 | -9.0 | top |  |
| 21 | Frightalon (14024) | 5.9 |  | -16.2 |  | -10.3 | -10.5 | -10.3 | guide |  |
| 23 | Pip's Skinner (12709) | 5.9 |  | -16.9 |  | -11.0 | -11.2 | -11.1 | guide |  |
| 34 | Enchanted Azsharite Felbane Dagger (10697) | 5.3 |  | -21.5 |  | -16.2 | -16.4 | -16.2 | unvalued: unmodelled use |  |
| 43 | Julie's Dagger (6660) | 0.0 |  | -25.8 |  | -25.8 | -25.8 | -25.8 | unvalued: unmodelled chance on hit |  |

## offhand (20 of 132 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 4.8 |  |  |  | 4.8 | 4.3 | 4.8 | top, current | yes |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 5.5 | -1.4 |  | 4.1 | 4.1 | 4.1 | top, guide |  |
| 3 | Felstriker (12590) | 0.0 | 12.7 | -10.7 |  | 2.0 | 2.0 | 2.0 | top, guide |  |
| 4 | Bonescraper (13368) | 8.8 |  | -9.7 |  | -0.8 | -1.1 | -0.9 | top, guide |  |
| 5 | King Mosh's Tooth (286613) | 10.2 |  | -13.2 |  | -3.0 | -3.4 | -3.1 | top, guide |  |
| 6 | Frightalon (14024) | 5.9 |  | -10.3 |  | -4.4 | -4.6 | -4.4 | top, guide |  |
| 7 | Scarlet Kris (5267) | 6.3 |  | -10.7 |  | -4.4 | -4.7 | -4.5 | top, guide |  |
| 8 | Tooth of the Matriarch (280021) | 9.4 |  | -14.4 |  | -5.0 | -5.3 | -5.1 | top, guide |  |
| 9 | Shadowblade (2163) | 9.3 | 4.0 | -19.2 |  | -6.0 | -5.0 | -6.1 | top |  |
| 10 | Darrowspike (13984) | 0.0 | 4.6 | -10.7 |  | -6.1 | -6.1 | -6.1 | top |  |
| 11 | Scout's Blade (19542) | 7.8 |  | -14.9 |  | -7.1 | -7.5 | -7.2 | top |  |
| 12 | Glacial Blade (19099) | 5.8 | 3.4 | -16.3 |  | -7.2 | -7.4 | -7.2 | top, current |  |
| 13 | Heartseeker (12783) | 9.5 |  | -17.7 |  | -8.2 | -8.5 | -8.3 | top, guide |  |
| 14 | Hookfang Shanker (11635) | 0.0 | 5.7 | -14.0 |  | -8.3 | -8.3 | -8.3 | top |  |
| 15 | Tunnelweb Pincer (280085) | 7.5 |  | -16.2 |  | -8.7 | -8.9 | -8.7 | top |  |
| 16 | Specter's Blade (18758) | 7.1 |  | -16.1 |  | -9.1 | -9.3 | -9.1 | top |  |
| 17 | Julie's Dagger (6660) | 0.0 |  | -9.1 |  | -9.1 | -9.1 | -9.1 | top, unvalued: unmodelled chance on hit |  |
| 18 | The Lobotomizer (19324) | 0.0 | 3.9 | -13.5 |  | -9.6 | -9.6 | -9.6 | top, guide |  |
| 19 | Enchanted Azsharite Felbane Dagger (10697) | 5.3 |  | -16.0 |  | -10.7 | -10.8 | -10.7 | top, unvalued: unmodelled use |  |
| 20 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 7.2 |  | -18.1 |  | -10.9 | -11.2 | -11.0 | top |  |

## ranged (20 of 327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.6 |  |  |  | 7.6 | 8.7 | 7.5 | top, guide |  |
| 2 | Blackcrow (12651) | 7.5 |  |  |  | 7.5 | 8.4 | 7.4 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 7.6 |  |  |  | 7.6 | 8.0 | 7.5 | top, guide | yes |
| 4 | Bloodseeker (19107) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top, current |  |
| 5 | Riphook (12653) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | top |  |
| 6 | Ancient Bone Bow (18680) | 6.4 |  |  |  | 6.4 | 6.1 | 6.3 | top |  |
| 7 | Assassin's Throwing Axe (21135) | 6.4 |  |  |  | 6.4 | 6.1 | 6.3 | top |  |
| 8 | Escape Plan (287026) | 6.4 |  |  |  | 6.4 | 6.1 | 6.3 | top |  |
| 9 | Truesight Rifle (280083) | 6.2 |  |  |  | 6.2 | 6.0 | 6.1 | top |  |
| 10 | Crystal Slugthrower (20722) | 6.1 |  |  |  | 6.1 | 5.9 | 6.1 | top |  |
| 11 | Eaglehorn Long Bow (13023) | 6.0 |  |  |  | 6.0 | 5.7 | 5.9 | top |  |
| 12 | Guttbuster (13139) | 5.6 |  |  |  | 5.6 | 5.3 | 5.5 | top |  |
| 13 | Heartseeking Crossbow (13040) | 5.4 |  |  |  | 5.4 | 5.2 | 5.3 | top |  |
| 14 | Archstrike Bow of the Tiger (15289, suffix 684) | 5.4 |  |  |  | 5.4 | 5.2 | 5.3 | top |  |
| 15 | Hawkeye Bow of Power (15296, suffix 1555) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | top |  |
| 16 | Houndmaster's Rifle (11629) | 5.3 |  |  |  | 5.3 | 5.1 | 5.2 | top |  |
| 17 | Gryphonwing Long Bow (13022) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 18 | Blasthorn Bow of Power (15288, suffix 1554) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |
| 19 | Burnside Rifle of Power (15324, suffix 1554) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |
| 20 | Sharpshooter Harquebus of Power (15325, suffix 1554) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |

