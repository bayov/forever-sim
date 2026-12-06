# Shortlist: rogue_assassination

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1065ccf4579066415ec7`, in 1m32s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.8% (above 8% hit).

Final set: hit 11.3% (above 8% hit).

Weights per point (the six largest):

- current: Crit 6.8546, Hit 5.9868, Expertise 5.3423, Agility 0.5575, Strength 0.3078, AttackPower 0.2850
- below 8% hit: Hit 7.1248, Crit 6.8330, Expertise 5.3854, Agility 0.5295, Strength 0.2960, AttackPower 0.2741
- above 8% hit: Crit 7.1165, Expertise 6.5910, Hit 5.9208, Agility 0.5481, Strength 0.3045, AttackPower 0.2820

## head (26 of 905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outlaw's Collar (279253) | 23.4 |  |  |  | 23.4 | 22.7 | 23.6 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 19.4 |  |  |  | 19.4 | 21.6 | 19.5 | top, guide |  |
| 3 | Shadowcraft Cap (16707) | 13.9 |  |  | 6.3 | 20.2 | 19.5 | 20.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Eye of Rend (12587) | 18.7 |  |  |  | 18.7 | 19.0 | 19.0 | top, guide |  |
| 5 | Scarlet Executioner's Guise (284086) | 16.4 |  |  |  | 16.4 | 17.8 | 16.2 | top |  |
| 6 | Ragefury Eyepatch (11735) | 16.0 |  |  |  | 16.0 | 15.9 | 16.5 | top |  |
| 7 | Supreme Crown of the Tiger (15439, suffix 723) | 16.4 |  |  |  | 16.4 | 15.7 | 16.2 | top |  |
| 8 | Deathmaw's Guise (282049) | 16.1 |  |  |  | 16.1 | 15.6 | 16.2 | top |  |
| 9 | Helm of Fire (8348) | 9.9 | 6.1 |  |  | 16.0 | 15.5 | 15.8 | top |  |
| 10 | Adventurer's Bandana of Power (10261, suffix 1574) | 16.0 |  |  |  | 16.0 | 15.4 | 15.8 | top |  |
| 11 | Defias Enforcer's Mask (287019) | 14.8 |  |  |  | 14.8 | 14.5 | 16.0 | top, unvalued: set not in the sim |  |
| 12 | Mighty Helmet of the Tiger (10150, suffix 720) | 15.6 |  |  |  | 15.6 | 14.9 | 15.3 | top |  |
| 13 | Nightshade Helmet of the Tiger (10226, suffix 720) | 15.6 |  |  |  | 15.6 | 14.9 | 15.3 | top |  |
| 14 | Grand Crown of the Tiger (15193, suffix 720) | 15.6 |  |  |  | 15.6 | 14.9 | 15.3 | top |  |
| 15 | Warbear Helm (252485) | 14.9 |  |  |  | 14.9 | 14.2 | 14.6 | top |  |
| 16 | Peerless Headband of Power (15430, suffix 1572) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 17 | Horns of Varrox (280076) | 14.5 |  |  |  | 14.5 | 13.9 | 14.3 | top |  |
| 18 | Ghostshroud (11925) | 14.5 |  |  |  | 14.5 | 13.8 | 14.3 | top |  |
| 19 | Blue Suede Hat (252482) | 14.5 |  |  |  | 14.5 | 13.8 | 14.3 | top |  |
| 21 | Praetorian Coif of Power (15185, suffix 1571) | 14.2 |  |  |  | 14.2 | 13.7 | 14.1 | top |  |
| 32 | Wildheart Cowl (16720) | 2.6 |  |  | 7.7 | 10.3 | 10.2 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Mask (16698) | 1.5 |  |  | 0.4 | 1.9 | 1.8 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Magister's Crown (16686) | 1.1 |  |  | 0.4 | 1.5 | 1.4 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Devout Crown (16693) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mark of Fordring (15411) | 14.3 |  |  |  | 14.3 | 14.0 | 14.4 | top, current | yes |
| 2 | Amulet of the Darkmoon (19491) | 14.1 |  |  |  | 14.1 | 13.4 | 13.9 | top |  |
| 3 | Beads of Ogre Might (22150) | 13.1 |  |  |  | 13.1 | 14.0 | 13.0 | top, guide |  |
| 4 | Pendant of Celerity (22340) | 11.6 |  |  |  | 11.6 | 12.4 | 11.4 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 8.2 |  |  |  | 8.2 | 9.7 | 8.1 | top, guide |  |
| 6 | Star of Mystaria (12103) | 8.1 |  |  |  | 8.1 | 9.6 | 8.0 | top |  |
| 7 | Imperial Jewel (11933) | 9.5 |  |  |  | 9.5 | 9.1 | 9.4 | top, guide |  |
| 8 | Prismatic Pendant of the Tiger (12048, suffix 697) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 9 | Sentimental Locket (276740) | 8.1 |  |  |  | 8.1 | 9.2 | 8.1 | top, guide |  |
| 10 | Will of the Martyr (17044) | 9.0 |  |  |  | 9.0 | 8.7 | 8.9 | top |  |
| 11 | Scout's Medallion (19534) | 8.8 |  |  |  | 8.8 | 8.4 | 8.7 | top |  |
| 12 | Vermilion Necklace of the Tiger (12027, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 13 | Granite Necklace of the Tiger (12036, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 14 | Jungle Necklace of Power (12046, suffix 1561) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top |  |
| 15 | Evil Eye Pendant (18381) | 8.4 |  |  |  | 8.4 | 7.9 | 8.2 | top |  |
| 16 | Quicksilver Pendant of Power (12026, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 17 | Obsidian Pendant of Power (12035, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 18 | Swamp Pendant of Power (12045, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 19 | Nacreous Shell Necklace (22403) | 6.8 |  |  |  | 6.8 | 7.9 | 6.8 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 7.9 |  |  |  | 7.9 | 7.5 | 7.8 | top |  |
| 21 | Emberfury Talisman (12929) | 7.6 |  |  |  | 7.6 | 7.5 | 7.8 | top |  |
| 23 | Marble Necklace of the Tiger (12034, suffix 693) | 7.8 |  |  |  | 7.8 | 7.4 | 7.7 | top |  |
| 24 | Everstaring Abomination Eye (284097) | 6.6 |  |  |  | 6.6 | 7.7 | 6.5 | top |  |
| 69 | Lei of Lilies (1315) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 70 | Drakefire Amulet (16309) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | guide |  |
| 77 | Lady Alizabeth's Pendant (13002) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | guide |  |

## shoulder (25 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Shoulders (15058) | 7.4 |  |  | 15.2 | 22.6 | 22.5 | 22.8 | top, guide |  |
| 2 | Darkmantle Spaulders (226826) | 16.9 |  |  | 5.9 | 22.8 | 22.8 | 22.5 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 3 | Darkspear Pauldrons (272105) | 22.5 |  |  |  | 22.5 | 21.6 | 22.5 | top |  |
| 4 | Defiler's Leather Shoulders (20194) | 19.4 |  |  | 2.1 | 21.5 | 20.6 | 21.2 | top |  |
| 5 | Shadowcraft Spaulders (16708) | 13.9 |  |  | 6.3 | 20.2 | 19.8 | 20.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Truestrike Shoulders (12927) | 16.3 |  |  |  | 16.3 | 17.7 | 16.1 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 16.0 |  |  | 0.4 | 16.4 | 15.7 | 16.2 | top |  |
| 8 | Wyrmhide Spaulders (12082) | 12.4 |  |  |  | 12.4 | 14.0 | 12.3 | top, guide |  |
| 9 | Wyrmtongue Shoulders (13358) | 13.3 |  |  |  | 13.3 | 12.6 | 13.1 | top |  |
| 10 | Dark Warder's Pauldrons (22241) | 13.2 |  |  |  | 13.2 | 12.6 | 13.0 | top |  |
| 11 | Death's Clutch (14503) | 12.7 |  |  |  | 12.7 | 13.0 | 12.5 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 12.6 |  |  |  | 12.6 | 11.9 | 12.4 | top |  |
| 13 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 12.1 |  |  |  | 12.1 | 11.6 | 11.9 | top |  |
| 14 | Supreme Shoulders of the Tiger (15441, suffix 708) | 12.1 |  |  |  | 12.1 | 11.6 | 11.9 | top |  |
| 15 | Defias Enforcer's Shoulderpads (276741) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top, unvalued: set not in the sim |  |
| 16 | Mighty Spaulders of Agility (10153, suffix 363) | 11.7 |  |  |  | 11.7 | 11.1 | 11.5 | top |  |
| 17 | Nightshade Spaulders of Power (10228, suffix 1566) | 11.4 |  |  |  | 11.4 | 11.0 | 11.3 | top |  |
| 18 | Peerless Shoulders of the Tiger (15432, suffix 705) | 11.2 |  |  |  | 11.2 | 10.7 | 11.1 | top |  |
| 19 | Grand Shoulders of the Tiger (15693, suffix 705) | 11.2 |  |  |  | 11.2 | 10.7 | 11.1 | top |  |
| 20 | Atal'ai Spaulders of Agility (10783, suffix 362) | 11.1 |  |  |  | 11.1 | 10.6 | 11.0 | top |  |
| 34 | Wildheart Spaulders (16718) | 0.8 |  |  | 7.7 | 8.5 | 8.5 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Mantle (16701) | 1.3 |  |  | 0.4 | 1.7 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Mantle (16689) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 14.3 |  |  |  | 14.3 | 15.1 | 14.2 | top, current | yes |
| 2 | Cape of the Black Baron (13340) | 14.1 |  |  |  | 14.1 | 13.4 | 13.9 | top, guide |  |
| 3 | Deathguard's Cloak (20068) | 13.0 |  |  |  | 13.0 | 12.4 | 12.8 | top |  |
| 4 | Shifting Cloak (18511) | 9.8 |  |  |  | 9.8 | 9.3 | 9.7 | top, guide |  |
| 5 | Blackveil Cape (11626) | 9.7 |  |  |  | 9.7 | 9.2 | 9.5 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 9.3 |  |  |  | 9.3 | 8.9 | 9.2 | top, guide |  |
| 7 | Windserpent Scaled Cloak (284866) | 8.6 |  |  |  | 8.6 | 8.9 | 8.4 | top |  |
| 8 | Predator's Shroud (287044) | 8.8 |  |  |  | 8.8 | 8.4 | 8.7 | top |  |
| 9 | Master's Cloak of the Tiger (10249, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 10 | Adventurer's Cape of the Tiger (10258, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 11 | Masterwork Cape of the Tiger (10267, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 12 | Supreme Cape of the Tiger (15437, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 13 | Blisterbane Wrap (12552) | 8.5 |  |  |  | 8.5 | 8.1 | 8.4 | top |  |
| 14 | Mighty Cloak of Agility (10148, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.2 | top |  |
| 15 | Mercurial Cloak of Agility (10159, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.2 | top |  |
| 16 | Dark Phantom Cape (13122) | 8.4 |  |  |  | 8.4 | 7.9 | 8.2 | top |  |
| 17 | Triumphant Cloak of Agility (15681, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.2 | top |  |
| 18 | Horseman's Unyielding Shroud (284100) | 8.3 |  |  |  | 8.3 | 8.0 | 8.2 | top, unvalued: set not in the sim |  |
| 19 | Arcanoweave Cloak (272411) | 6.9 |  |  |  | 6.9 | 8.0 | 6.8 | top |  |
| 21 | Elegant Cloak of Power (10212, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 23 | Eternal Cloak of Power (14331, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 35 | Stalwart Cloak (272415) | 6.6 |  |  |  | 6.6 | 7.7 | 6.6 | top |  |

## chest (26 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 33.5 |  |  |  | 33.5 | 33.5 | 33.3 | top, current | yes |
| 2 | Stormshroud Armor (15056) | 13.7 |  |  | 15.2 | 28.9 | 28.8 | 29.4 | top, guide |  |
| 3 | Timbermaw Tunic (252484) | 27.0 |  |  |  | 27.0 | 26.1 | 27.0 | top, guide |  |
| 4 | Shadowcraft Tunic (16721) | 19.9 |  |  | 6.3 | 26.2 | 26.3 | 25.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Cadaverous Armor (14637) | 17.6 |  |  | 2.4 | 20.0 | 19.3 | 19.8 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 18.6 |  |  |  | 18.6 | 18.4 | 19.1 | top |  |
| 7 | Tombstone Breastplate (13944) | 18.0 |  |  |  | 18.0 | 17.7 | 18.4 | top, guide |  |
| 8 | Nightbrace Tunic (12603) | 18.1 |  |  |  | 18.1 | 17.3 | 17.8 | top |  |
| 9 | Defias Enforcer's Chest (287020) | 17.1 |  |  |  | 17.1 | 16.3 | 16.8 | top, unvalued: set not in the sim |  |
| 10 | Mighty Tunic of Power (10151, suffix 1575) | 16.5 |  |  |  | 16.5 | 15.9 | 16.4 | top |  |
| 11 | Adventurer's Tunic of Power (10264, suffix 1575) | 16.5 |  |  |  | 16.5 | 15.9 | 16.4 | top |  |
| 12 | Supreme Breastplate of Power (15442, suffix 1575) | 16.5 |  |  |  | 16.5 | 15.9 | 16.4 | top |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 16.4 |  |  |  | 16.4 | 15.7 | 16.2 | top |  |
| 14 | Grand Breastplate of Power (15195, suffix 1574) | 16.0 |  |  |  | 16.0 | 15.4 | 15.8 | top |  |
| 15 | Peerless Armor of Power (15433, suffix 1574) | 16.0 |  |  |  | 16.0 | 15.4 | 15.8 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 15.0 |  |  |  | 15.0 | 14.2 | 14.7 | top |  |
| 17 | Wanderer's Armor of Power (10105, suffix 1572) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 18 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 19 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 14.7 |  |  |  | 14.7 | 14.0 | 14.5 | top |  |
| 20 | Robes of Dark Summons (280057) | 12.7 |  |  |  | 12.7 | 14.6 | 12.5 | top |  |
| 21 | Fungus Shroud Armor (17742) | 14.4 |  |  |  | 14.4 | 13.7 | 14.2 | top |  |
| 40 | Wildheart Vest (16706) | 0.8 |  |  | 7.7 | 8.5 | 8.5 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Dreadmist Robe (16700) | 1.7 |  |  | 0.4 | 2.1 | 1.9 | 2.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Robes (16688) | 1.1 |  |  | 0.4 | 1.5 | 1.4 | 1.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Robe (16690) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (24 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowcraft Bracers (16710) | 8.7 |  |  | 6.3 | 15.0 | 14.5 | 14.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 2 | Darkmantle Bracers (226830) | 8.8 |  |  | 5.9 | 14.8 | 14.3 | 14.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 3 | Forest Stalker's Bracers (19587) | 14.3 |  |  |  | 14.3 | 13.7 | 14.1 | top |  |
| 4 | Bracers of the Eclipse (18375) | 12.8 |  |  |  | 12.8 | 12.3 | 12.7 | top, guide |  |
| 5 | Forest Stalker's Bracers (19589) | 12.6 |  |  |  | 12.6 | 12.0 | 12.4 | top |  |
| 6 | Deepfury Bracers (13120) | 9.8 |  |  |  | 9.8 | 9.3 | 9.6 | top, guide |  |
| 7 | Wildheart Bracers (16714) | 1.7 |  |  | 7.7 | 9.4 | 9.3 | 9.4 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Blackmist Armguards (12966) | 8.1 |  |  |  | 8.1 | 9.2 | 8.0 | top, guide |  |
| 9 | Wristguards of Renown (22204) | 8.8 |  |  |  | 8.8 | 8.4 | 8.7 | top, guide |  |
| 10 | Mighty Armsplints of the Tiger (10147, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 11 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 12 | Supreme Bracers of the Tiger (15436, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 13 | Warpwood Bracers (270124) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 14 | Nightshade Armguards of Power (10223, suffix 1561) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top |  |
| 15 | Darkwater Bracers of Power (10800, suffix 1561) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top |  |
| 16 | Cinderhide Armsplints of Power (11764, suffix 1561) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top |  |
| 17 | Grand Armguards of Power (15188, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 18 | Peerless Bracers of Power (15425, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 7.8 |  |  |  | 7.8 | 7.4 | 7.7 | top |  |
| 20 | Skulker's Leather Bracers (252540) | 7.4 |  |  |  | 7.4 | 7.1 | 7.3 | top |  |
| 21 | Swashbuckler's Bracers of Power (10184, suffix 1559) | 7.4 |  |  |  | 7.4 | 7.1 | 7.3 | top |  |
| 43 | Magister's Bindings (16683) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Dreadmist Bracers (16703) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Bracers (16697) | 0.6 |  |  | 0.4 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (24 of 889 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 12.8 |  |  | 15.2 | 28.0 | 29.1 | 28.2 | top, guide |  |
| 2 | Devilsaur Gauntlets (15063) | 15.2 |  |  | 6.0 | 21.2 | 20.9 | 21.4 | top, guide |  |
| 3 | Darkmantle Grips (226828) | 15.4 |  |  | 5.9 | 21.4 | 20.6 | 21.1 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Raider Gloves (272099) | 19.1 |  |  |  | 19.1 | 18.2 | 18.8 | top |  |
| 5 | Shadowcraft Gloves (16712) | 11.0 |  |  | 6.3 | 17.3 | 16.8 | 17.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Raider Gloves (272100) | 16.5 |  |  |  | 16.5 | 15.7 | 16.2 | top |  |
| 7 | Cadaverous Gloves (14640) | 13.0 |  |  | 2.4 | 15.3 | 14.8 | 15.2 | top |  |
| 8 | Timbermaw Brawlers (19049) | 14.7 |  |  |  | 14.7 | 14.0 | 14.5 | top, guide |  |
| 9 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 12.7 |  |  |  | 12.7 | 12.1 | 12.5 | top |  |
| 10 | Gordok's Gloves (18368) | 12.3 |  |  |  | 12.3 | 12.0 | 12.5 | top |  |
| 11 | Skul's Fingerbone Claws (13395) | 12.4 |  |  |  | 12.4 | 11.9 | 12.3 | top |  |
| 12 | Studded Timbermaw Brawlers (227809) | 12.4 |  |  |  | 12.4 | 11.8 | 12.2 | top |  |
| 13 | Adventurer's Gloves of Power (10260, suffix 1567) | 12.0 |  |  |  | 12.0 | 11.5 | 11.8 | top |  |
| 14 | Supreme Gloves of Power (15438, suffix 1567) | 12.0 |  |  |  | 12.0 | 11.5 | 11.8 | top |  |
| 15 | Panic Hands (260211) | 11.8 |  |  |  | 11.8 | 11.3 | 11.7 | top |  |
| 16 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 11.8 |  |  |  | 11.8 | 11.3 | 11.6 | top |  |
| 17 | Grand Gauntlets of Power (15192, suffix 1566) | 11.4 |  |  |  | 11.4 | 11.0 | 11.3 | top |  |
| 18 | Nightshade Gloves of the Tiger (10225, suffix 705) | 11.2 |  |  |  | 11.2 | 10.7 | 11.1 | top |  |
| 19 | Peerless Gloves of the Tiger (15429, suffix 705) | 11.2 |  |  |  | 11.2 | 10.7 | 11.1 | top |  |
| 20 | Skulker's Leather Gauntlets (252548) | 11.0 |  |  |  | 11.0 | 10.5 | 10.8 | top |  |
| 40 | Dreadmist Wraps (16705) | 6.6 |  |  | 0.4 | 6.9 | 8.0 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Wildheart Gloves (16717) | 0.2 |  |  | 7.7 | 7.9 | 7.9 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Gloves (16684) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Gloves (16692) | 0.7 |  |  | 0.4 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (25 of 743 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 24.2 |  |  |  | 24.2 | 25.8 | 23.8 | top, current | yes |
| 2 | Defiler's Leather Girdle (20190) | 16.9 |  |  | 2.1 | 19.0 | 18.6 | 19.1 | top |  |
| 3 | Darkmantle Belt (226832) | 13.2 |  |  | 5.9 | 19.1 | 18.4 | 18.9 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Ferocity of the Timbermaw (227805) | 17.9 |  |  |  | 17.9 | 17.1 | 17.6 | top |  |
| 5 | Shadowcraft Belt (16713) | 11.0 |  |  | 6.3 | 17.3 | 16.8 | 17.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Might of the Timbermaw (19044) | 14.7 |  |  |  | 14.7 | 14.0 | 14.5 | top, guide |  |
| 7 | Cadaverous Belt (14636) | 12.0 |  |  | 2.4 | 14.3 | 13.9 | 14.2 | top |  |
| 8 | Mugger's Belt (18505) | 7.5 |  | 6.5 |  | 14.1 | 14.0 | 14.3 | top |  |
| 9 | Defiler's Leather Girdle (20193) | 12.8 |  |  |  | 12.8 | 12.6 | 13.0 | top |  |
| 10 | Belt of the Trickster (22325) | 12.7 |  |  |  | 12.7 | 12.0 | 12.5 | top, guide |  |
| 11 | Skulker's Leather Waistguard (252474) | 12.0 |  |  |  | 12.0 | 11.4 | 11.8 | top, guide |  |
| 12 | Adventurer's Belt of the Tiger (10259, suffix 706) | 11.8 |  |  |  | 11.8 | 11.3 | 11.6 | top |  |
| 13 | Cloudrunner Girdle (13252) | 11.8 |  |  |  | 11.8 | 11.3 | 11.6 | top, guide |  |
| 14 | Supreme Sash of the Tiger (15434, suffix 706) | 11.8 |  |  |  | 11.8 | 11.3 | 11.6 | top |  |
| 15 | Belt of Shadows (260196) | 11.5 |  |  |  | 11.5 | 11.0 | 11.3 | top |  |
| 16 | Girdle of Beastial Fury (11686) | 11.5 |  |  |  | 11.5 | 11.0 | 11.3 | top |  |
| 17 | Prowler's Leather Waistguard (252473) | 11.5 |  |  |  | 11.5 | 10.9 | 11.3 | top |  |
| 18 | Mighty Girdle of the Tiger (10145, suffix 705) | 11.2 |  |  |  | 11.2 | 10.7 | 11.1 | top |  |
| 19 | Nightshade Girdle of the Tiger (10221, suffix 705) | 11.2 |  |  |  | 11.2 | 10.7 | 11.1 | top |  |
| 20 | Serpentine Sash (13118) | 11.2 |  |  |  | 11.2 | 10.7 | 11.0 | top |  |
| 34 | Wildheart Belt (16716) | 0.7 |  |  | 7.7 | 8.3 | 8.3 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Defiler's Lizardhide Girdle (20171) | 7.2 |  |  | 0.4 | 7.6 | 7.5 | 7.8 | set partner |  |
| 66 | Dreadmist Belt (16702) | 1.3 |  |  | 0.4 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Magister's Belt (16685) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Belt (16696) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (25 of 975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Pants (15057) | 13.7 |  |  | 15.2 | 28.9 | 28.8 | 29.4 | top |  |
| 2 | Devilsaur Leggings (15062) | 20.5 |  |  | 6.0 | 26.5 | 25.9 | 26.6 | top, guide |  |
| 3 | Darkmantle Pants (226827) | 18.1 |  |  | 5.9 | 24.1 | 23.9 | 23.8 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Outrider's Leather Pants (22740) | 23.7 |  |  |  | 23.7 | 22.8 | 23.7 | top, current | yes |
| 5 | Plaguehound Leggings (18736) | 23.1 |  |  |  | 23.1 | 23.4 | 22.8 | top, guide |  |
| 6 | Shadowcraft Pants (16709) | 14.6 |  |  | 6.3 | 20.9 | 20.1 | 20.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Blademaster Leggings (12963) | 19.7 |  |  |  | 19.7 | 20.5 | 19.8 | top, guide |  |
| 8 | Warbear Woolies (15065) | 19.2 |  |  |  | 19.2 | 18.3 | 18.9 | top |  |
| 9 | Cadaverous Leggings (14638) | 15.7 |  |  | 2.4 | 18.0 | 17.4 | 17.9 | top |  |
| 10 | Defias Enforcer's Legguards (276746) | 17.1 |  |  |  | 17.1 | 17.7 | 16.9 | top, guide: set not in the sim |  |
| 11 | Adventurer's Legguards of Power (10262, suffix 1575) | 16.5 |  |  |  | 16.5 | 15.9 | 16.4 | top |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 16.4 |  |  |  | 16.4 | 15.7 | 16.2 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 16.4 |  |  |  | 16.4 | 15.7 | 16.2 | top |  |
| 14 | Nightshade Leggings of Power (10227, suffix 1574) | 16.0 |  |  |  | 16.0 | 15.4 | 15.8 | top |  |
| 15 | Grand Legguards of Power (15194, suffix 1574) | 16.0 |  |  |  | 16.0 | 15.4 | 15.8 | top |  |
| 16 | Wanderer's Leggings of Power (10112, suffix 1572) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 17 | Peerless Leggings of Power (15431, suffix 1572) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 18 | Traveler's Leggings (8300) | 14.7 |  |  |  | 14.7 | 14.0 | 14.5 | top |  |
| 19 | Blademaster Hakama (276340) | 14.4 |  |  |  | 14.4 | 13.7 | 14.2 | top |  |
| 21 | Praetorian Leggings of Power (15186, suffix 1571) | 14.2 |  |  |  | 14.2 | 13.7 | 14.1 | top |  |
| 24 | Dire Warbear Woolies (227804) | 13.1 |  |  |  | 13.1 | 13.8 | 12.9 | top |  |
| 32 | Wildheart Kilt (16719) | 4.8 |  |  | 7.7 | 12.5 | 12.3 | 12.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Magister's Leggings (16687) | 6.4 |  |  | 0.4 | 6.7 | 7.7 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Leggings (16699) | 1.4 |  |  | 0.4 | 1.8 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Skirt (16694) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (28 of 805 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 18.3 |  |  | 5.9 | 24.2 | 24.3 | 23.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 2 | Shadowcraft Boots (16711) | 13.9 |  |  | 6.3 | 20.2 | 19.9 | 20.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Drudge Boots (21532) | 14.4 |  |  |  | 14.4 | 13.7 | 14.2 | top |  |
| 4 | Defiler's Leather Boots (20186) | 12.0 |  |  | 2.1 | 14.1 | 13.5 | 13.9 | top |  |
| 5 | Dunestalker's Boots (20715) | 13.8 |  |  |  | 13.8 | 13.2 | 13.6 | top |  |
| 6 | Apprentice's Protective Treads (280078) | 13.5 |  |  |  | 13.5 | 13.2 | 13.7 | top |  |
| 7 | Swiftwalker Boots (12553) | 13.6 |  |  |  | 13.6 | 12.9 | 13.4 | top, guide |  |
| 8 | Mongoose Boots (18506) | 13.2 |  |  |  | 13.2 | 12.6 | 13.0 | top, guide |  |
| 9 | Supreme Shoes of the Tiger (15435, suffix 708) | 12.1 |  |  |  | 12.1 | 11.6 | 11.9 | top |  |
| 10 | Pads of the Dread Wolf (13210) | 12.0 |  |  |  | 12.0 | 11.6 | 11.9 | top, guide |  |
| 11 | Mighty Boots of Power (10146, suffix 1567) | 12.0 |  |  |  | 12.0 | 11.5 | 11.8 | top |  |
| 12 | Adventurer's Boots of Power (10257, suffix 1567) | 12.0 |  |  |  | 12.0 | 11.5 | 11.8 | top |  |
| 13 | Dawn Treaders (19052) | 11.4 |  |  |  | 11.4 | 10.8 | 11.2 | top |  |
| 14 | Nightshade Boots of Power (10222, suffix 1566) | 11.4 |  |  |  | 11.4 | 11.0 | 11.3 | top |  |
| 15 | Grand Boots of Power (15189, suffix 1566) | 11.4 |  |  |  | 11.4 | 11.0 | 11.3 | top |  |
| 16 | Peerless Boots of Power (15426, suffix 1566) | 11.4 |  |  |  | 11.4 | 11.0 | 11.3 | top |  |
| 17 | Albino Crocscale Boots (17728) | 11.4 |  |  |  | 11.4 | 10.8 | 11.2 | top |  |
| 18 | Hivethrasher's Boots (275615) | 11.1 |  |  |  | 11.1 | 10.5 | 10.9 | top |  |
| 19 | Skulker's Leather Boots (252469) | 11.0 |  |  |  | 11.0 | 10.5 | 10.9 | top |  |
| 20 | Prowler's Leather Boots (252468) | 10.5 |  |  |  | 10.5 | 10.1 | 10.4 | top |  |
| 23 | Defiler's Lizardhide Boots (20167) | 9.8 |  |  | 0.4 | 10.2 | 9.7 | 10.0 | set partner |  |
| 24 | Cadaverous Walkers (14641) | 7.8 |  |  | 2.4 | 10.2 | 9.8 | 10.1 | set partner |  |
| 36 | Defias Enforcer's Prowlers (287021) | 8.7 |  |  |  | 8.7 | 8.4 | 8.6 | unvalued: set not in the sim |  |
| 38 | Wildheart Boots (16715) | 0.7 |  |  | 7.7 | 8.4 | 8.3 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Sandals (16704) | 1.3 |  |  | 0.4 | 1.7 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Boots (16682) | 0.9 |  |  | 0.4 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Sandals (16691) | 0.7 |  |  | 0.4 | 1.0 | 1.0 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | unvalued: set not in the sim |  |

## finger (27 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 17.3 |  |  |  | 17.3 | 18.2 | 17.4 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 14.2 |  |  |  | 14.2 | 14.9 | 14.0 | top, current | yes |
| 3 | Blackstone Ring (17713) | 12.0 |  |  |  | 12.0 | 12.9 | 11.8 | top, guide |  |
| 4 | Tarnished Elven Ring (18500) | 11.6 |  |  |  | 11.6 | 12.4 | 11.4 | top, guide |  |
| 5 | Painweaver Band (13098) | 10.7 |  |  |  | 10.7 | 10.5 | 10.9 | top, guide |  |
| 6 | Legionnaire's Band (19510) | 10.2 |  |  |  | 10.2 | 9.7 | 10.0 | top |  |
| 7 | Opal Ring of the Tiger (11980, suffix 699) | 9.5 |  |  |  | 9.5 | 9.1 | 9.4 | top |  |
| 8 | Prismatic Band of the Tiger (12017, suffix 697) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 9 | Magma Forged Band (22255) | 9.2 |  |  |  | 9.2 | 8.7 | 9.0 | top |  |
| 10 | Innervating Band (18701) | 8.8 |  |  |  | 8.8 | 8.3 | 8.6 | top |  |
| 11 | Peridot Circle of the Tiger (11979, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 12 | Vermilion Band of the Tiger (11992, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 13 | Granite Ring of the Tiger (12005, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 14 | Jungle Ring of the Tiger (12016, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | top |  |
| 15 | Don Rodrigo's Band (21563) | 8.4 |  |  |  | 8.4 | 8.3 | 8.6 | top |  |
| 16 | Legionnaire's Band (19511) | 8.4 |  |  |  | 8.4 | 8.0 | 8.2 | top |  |
| 17 | Drakeclaw Band of Agility (10795, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.2 | top |  |
| 17 | Drakeclaw Band of the Tiger (10795, suffix 694) | 8.3 |  |  |  | 8.3 | 8.0 | 8.2 | top |  |
| 18 | Venomvessel Ring (280015) | 7.1 |  |  |  | 7.1 | 8.3 | 7.0 | top, guide |  |
| 19 | Don Mauricio's Band of Domination (22433) | 8.0 |  |  |  | 8.0 | 7.9 | 8.2 | top, guide |  |
| 20 | Rune Band of Wizardry (22339) | 7.1 |  |  |  | 7.1 | 8.1 | 7.0 | top, guide |  |
| 21 | Queen Guard's Royal Seal (284282) | 8.1 |  |  |  | 8.1 | 7.7 | 8.0 | top |  |
| 22 | Myrmidon's Signet (2246) | 8.1 |  |  |  | 8.1 | 7.7 | 8.0 | top |  |
| 23 | Jasper Link of Power (11978, suffix 1560) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 33 | Signet of the Soulless Rider (284102) | 7.3 |  |  |  | 7.3 | 7.7 | 7.2 | unvalued: set not in the sim |  |
| 38 | Ring of Demonic Guile (18314) | 6.0 |  |  |  | 6.0 | 7.1 | 5.9 | guide |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 6.9 | 9.4 |  |  | 16.2 | 16.2 | 16.5 | top, guide |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | top, current | yes |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.9 |  |  | 14.9 | 14.9 | 14.9 | top |  |
| 5 | Behemoth Bones (280065) | 9.7 |  |  |  | 9.7 | 9.3 | 9.6 | top, guide |  |
| 6 | Hand of Justice (11815) | 3.4 | 6.1 |  |  | 9.5 | 9.4 | 9.5 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 8.2 |  |  |  | 8.2 | 8.8 | 8.1 | top |  |
| 8 | Counterattack Lodestone (18537) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top, guide |  |
| 9 | Adaptive Combat Assistant (272437) | 5.9 | 0.4 |  |  | 6.3 | 6.4 | 7.7 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 6.0 |  |  |  | 6.0 | 7.1 | 5.9 | top, guide |  |
| 11 | Royal Seal of Eldre'Thalas (18465) | 6.0 |  |  |  | 6.0 | 7.1 | 5.9 | top |  |
| 12 | Barov Peasant Caller (14022) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 13 | Flamebreak Talisman (280071) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 16 | Thaelemaches' Talisman (276337) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top, guide |  |
| 17 | Everlook Pathcarver (274759) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 18 | Winds of Tanaris (286556) | 4.6 |  |  |  | 4.6 | 4.4 | 4.5 | top |  |
| 19 | Jewel of the Guard Captain (270225) | 3.9 |  |  |  | 3.9 | 3.8 | 4.0 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | top |  |
| 22 | Cannonball Runner (13382) | 3.0 |  |  |  | 3.0 | 3.6 | 3.0 | guide: unmodelled use |  |
| 30 | Defiler's Talisman (20072) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | unvalued: unmodelled use |  |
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
| 1 | Felstriker (12590) | 0.0 | 14.0 |  |  | 14.0 | 14.0 | 14.0 | top, current | yes |
| 2 | Heartseeker (12783) | 9.1 |  | -3.8 |  | 5.3 | 5.1 | 5.5 | top, guide |  |
| 3 | Glacial Blade (19099) | 5.6 | 2.2 | -4.1 |  | 3.7 | 3.4 | 3.6 | top |  |
| 4 | The Lobotomizer (19324) | 0.0 | 4.8 | -2.1 |  | 2.7 | 2.7 | 2.7 | top, guide |  |
| 5 | Shadowblade (2163) | 8.8 | 4.5 | -11.7 |  | 1.6 | 2.6 | 1.4 | top |  |
| 6 | Tooth of the Matriarch (280021) | 9.0 |  | -9.2 |  | -0.2 | -0.5 | -0.2 | top, guide |  |
| 7 | Specter's Blade (18758) | 6.8 |  | -7.7 |  | -0.9 | -1.2 | -1.0 | top |  |
| 8 | Scout's Blade (19542) | 7.5 |  | -9.6 |  | -2.1 | -2.5 | -2.2 | top |  |
| 9 | King Mosh's Tooth (286613) | 9.8 |  | -14.0 |  | -4.1 | -4.6 | -4.3 | top, guide |  |
| 10 | Alcor's Sunrazor (14555) | 0.0 | 6.3 | -12.8 |  | -6.4 | -6.4 | -6.4 | top, guide |  |
| 11 | Barman Shanker (12791) | 0.0 | 3.6 | -12.3 |  | -8.7 | -8.7 | -8.7 | top |  |
| 12 | Keris of Zul'Serak (12582) | 0.0 | 1.8 | -10.7 |  | -8.9 | -8.9 | -8.9 | top |  |
| 13 | Scarlet Kris (5267) | 6.0 |  | -15.1 |  | -9.1 | -9.4 | -9.2 | top, guide |  |
| 14 | Darrowspike (13984) | 0.0 | 5.8 | -15.0 |  | -9.2 | -9.2 | -9.2 | top |  |
| 15 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 6.9 |  | -16.4 |  | -9.5 | -9.8 | -9.6 | top |  |
| 16 | The Shadowfoot Stabber (24222) | 5.5 |  | -15.1 |  | -9.6 | -9.8 | -9.6 | top |  |
| 17 | Demon Blade of Power (15246, suffix 1558) | 6.8 |  | -16.4 |  | -9.6 | -9.9 | -9.7 | top |  |
| 18 | Bonescraper (13368) | 8.5 |  | -19.0 |  | -10.5 | -10.8 | -10.6 | top, guide |  |
| 19 | Tunnelweb Pincer (280085) | 7.2 |  | -20.4 |  | -13.2 | -13.4 | -13.1 | top |  |
| 20 | Fang of the Crystal Spider (13218) | 0.0 |  | -14.4 |  | -14.4 | -14.4 | -14.4 | top |  |
| 21 | Frightalon (14024) | 5.7 |  | -20.4 |  | -14.7 | -14.9 | -14.7 | guide |  |
| 24 | Pip's Skinner (12709) | 5.7 |  | -21.1 |  | -15.4 | -15.6 | -15.5 | guide |  |
| 34 | Enchanted Azsharite Felbane Dagger (10697) | 5.1 |  | -26.7 |  | -21.6 | -21.8 | -21.6 | unvalued: unmodelled use |  |
| 43 | Julie's Dagger (6660) | 0.0 |  | -29.9 |  | -29.9 | -29.9 | -29.9 | unvalued: unmodelled chance on hit |  |

## offhand (20 of 132 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 4.3 |  |  |  | 4.3 | 4.3 | 4.9 | top, current | yes |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 5.2 | -2.0 |  | 3.3 | 3.3 | 3.3 | top, guide |  |
| 3 | Felstriker (12590) | 0.0 | 26.6 | -26.2 |  | 0.4 | 0.4 | 0.4 | top, current |  |
| 4 | Bonescraper (13368) | 8.5 |  | -11.1 |  | -2.5 | -2.8 | -2.6 | top, guide |  |
| 5 | Shadowblade (2163) | 8.8 | 3.9 | -19.0 |  | -6.3 | -5.3 | -6.4 | top |  |
| 6 | King Mosh's Tooth (286613) | 9.8 |  | -15.8 |  | -5.9 | -6.4 | -6.1 | top, guide |  |
| 7 | Frightalon (14024) | 5.7 |  | -11.7 |  | -6.0 | -6.2 | -6.0 | top, guide |  |
| 8 | Scarlet Kris (5267) | 6.0 |  | -12.3 |  | -6.2 | -6.6 | -6.3 | top, guide |  |
| 9 | Tooth of the Matriarch (280021) | 9.0 |  | -16.1 |  | -7.1 | -7.3 | -7.0 | top, guide |  |
| 10 | Darrowspike (13984) | 0.0 | 4.8 | -12.0 |  | -7.2 | -7.2 | -7.2 | top |  |
| 11 | Heartseeker (12783) | 9.1 |  | -18.1 |  | -9.0 | -9.1 | -8.8 | top, guide |  |
| 12 | Glacial Blade (19099) | 5.6 | 1.6 | -16.0 |  | -8.8 | -9.1 | -8.9 | top |  |
| 13 | Scout's Blade (19542) | 7.5 |  | -16.7 |  | -9.2 | -9.6 | -9.3 | top |  |
| 14 | Hookfang Shanker (11635) | 0.0 | 5.7 | -15.5 |  | -9.8 | -9.8 | -9.8 | top |  |
| 15 | Julie's Dagger (6660) | 0.0 |  | -9.8 |  | -9.8 | -9.8 | -9.8 | top, unvalued: unmodelled chance on hit |  |
| 16 | Specter's Blade (18758) | 6.8 |  | -17.8 |  | -10.9 | -11.2 | -11.0 | top |  |
| 17 | The Lobotomizer (19324) | 0.0 | 3.9 | -15.1 |  | -11.2 | -11.2 | -11.2 | top, guide |  |
| 18 | Tunnelweb Pincer (280085) | 7.2 |  | -18.6 |  | -11.4 | -11.6 | -11.3 | top |  |
| 19 | Enchanted Azsharite Felbane Dagger (10697) | 5.1 |  | -17.4 |  | -12.2 | -12.4 | -12.3 | top, unvalued: unmodelled use |  |
| 20 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 6.9 |  | -19.9 |  | -13.0 | -13.3 | -13.1 | top |  |

## ranged (20 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.1 |  |  |  | 7.1 | 8.2 | 7.0 | top, guide | yes |
| 2 | Blackcrow (12651) | 7.1 |  |  |  | 7.1 | 8.0 | 7.0 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 7.2 |  |  |  | 7.2 | 7.6 | 7.1 | top, current |  |
| 4 | Precisely Calibrated Boomstick (2100) | 7.3 |  |  |  | 7.3 | 7.1 | 7.4 | top, guide |  |
| 5 | Bloodseeker (19107) | 6.4 |  |  |  | 6.4 | 6.1 | 6.3 | top, guide |  |
| 6 | Riphook (12653) | 6.3 |  |  |  | 6.3 | 6.0 | 6.2 | top |  |
| 7 | Ancient Bone Bow (18680) | 6.1 |  |  |  | 6.1 | 5.8 | 6.0 | top |  |
| 8 | Assassin's Throwing Axe (21135) | 6.1 |  |  |  | 6.1 | 5.8 | 6.0 | top |  |
| 9 | Escape Plan (287026) | 6.1 |  |  |  | 6.1 | 5.8 | 6.0 | top |  |
| 10 | Truesight Rifle (280083) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | top |  |
| 11 | Crystal Slugthrower (20722) | 5.9 |  |  |  | 5.9 | 5.7 | 5.8 | top |  |
| 12 | Eaglehorn Long Bow (13023) | 5.8 |  |  |  | 5.8 | 5.5 | 5.7 | top |  |
| 13 | Guttbuster (13139) | 5.4 |  |  |  | 5.4 | 5.1 | 5.3 | top |  |
| 14 | Heartseeking Crossbow (13040) | 5.2 |  |  |  | 5.2 | 4.9 | 5.1 | top |  |
| 15 | Archstrike Bow of the Tiger (15289, suffix 684) | 5.2 |  |  |  | 5.2 | 5.0 | 5.1 | top |  |
| 16 | Hawkeye Bow of Power (15296, suffix 1555) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top |  |
| 17 | Houndmaster's Rifle (11629) | 5.1 |  |  |  | 5.1 | 4.9 | 5.0 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 4.6 |  |  |  | 4.6 | 4.4 | 4.6 | top |  |
| 19 | Blasthorn Bow of Power (15288, suffix 1554) | 4.6 |  |  |  | 4.6 | 4.4 | 4.5 | top |  |
| 20 | Burnside Rifle of Power (15324, suffix 1554) | 4.6 |  |  |  | 4.6 | 4.4 | 4.5 | top |  |

