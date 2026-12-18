# Shortlist: rogue_seal_fate_daggers

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7832b3e9b5880b4e051c`, in 10m31s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 12.7% (above 8% hit).

Final set: hit 14.8% (above 8% hit).

Weights per point (the six largest):

- current: Crit 9.2635, Expertise 7.9216, Hit 6.5851, MeleeHaste 5.0065, Agility 0.6656, Strength 0.3616
- below 8% hit: Hit 7.7874, Crit 7.5996, Expertise 7.0826, MeleeHaste 3.5985, Agility 0.5772, Strength 0.3434
- above 8% hit: Crit 8.8258, Expertise 7.2174, Hit 6.8826, MeleeHaste 4.3730, Agility 0.6355, Strength 0.3538

## head (30 of 919 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 45.8 |  |  |  | 45.8 | 40.2 | 43.6 | top | yes |
| 2 | Grimstitch Mask (280877) | 32.5 |  |  | 7.6 | 40.2 | 40.0 | 39.9 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Bloodfang Hood (16908) | 35.1 |  |  |  | 35.1 | 30.6 | 33.6 | top, current: Bloodfang Armor: 5 piece bonus not modelled |  |
| 4 | Mask of Festering Madness (278237) | 33.6 |  |  |  | 33.6 | 32.3 | 33.0 | top |  |
| 5 | Outlaw's Collar (279253) | 29.1 |  |  |  | 29.1 | 24.6 | 27.7 | top, guide |  |
| 6 | Mask of the Unforgiven (13404) | 22.9 |  |  |  | 22.9 | 23.6 | 23.1 | top, guide |  |
| 7 | Shadowcraft Cap (16707) | 16.2 |  |  | 7.4 | 23.6 | 21.7 | 22.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Eye of Rend (12587) | 23.3 |  |  |  | 23.3 | 21.0 | 22.6 | top, guide |  |
| 9 | Ragefury Eyepatch (11735) | 21.1 |  |  |  | 21.1 | 17.6 | 20.1 | top |  |
| 10 | Deathmaw's Guise (282049) | 20.1 |  |  |  | 20.1 | 17.0 | 19.2 | top |  |
| 11 | Scarlet Executioner's Guise (284086) | 18.6 |  |  |  | 18.6 | 19.9 | 18.8 | top |  |
| 12 | Supreme Crown of the Tiger (15439, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 13 | Hood of Twisted Renewal (278247) | 19.1 |  |  |  | 19.1 | 15.7 | 18.2 | top |  |
| 14 | Adventurer's Bandana of Agility (10261, suffix 370) | 18.6 |  |  |  | 18.6 | 16.2 | 17.8 | top |  |
| 14 | Adventurer's Bandana of Power (10261, suffix 1574) | 18.1 |  |  |  | 18.1 | 17.2 | 17.7 | top |  |
| 14 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 18.5 |  |  |  | 18.5 | 16.6 | 17.8 | top |  |
| 15 | Mighty Helmet of the Tiger (10150, suffix 720) | 18.5 |  |  |  | 18.5 | 16.6 | 17.8 | top |  |
| 16 | Nightshade Helmet of the Tiger (10226, suffix 720) | 18.5 |  |  |  | 18.5 | 16.6 | 17.8 | top |  |
| 17 | Grand Crown of the Tiger (15193, suffix 720) | 18.5 |  |  |  | 18.5 | 16.6 | 17.8 | top |  |
| 18 | Defias Enforcer's Mask (287019) | 18.4 |  |  |  | 18.4 | 17.0 | 17.4 | top, unvalued: set not in the sim |  |
| 19 | Helm of Fire (8348) | 11.7 | 6.1 |  |  | 17.8 | 16.3 | 17.3 | top |  |
| 20 | Peerless Headband of Power (15430, suffix 1572) | 16.8 |  |  |  | 16.8 | 15.9 | 16.4 | top |  |
| 20 | Peerless Headband of the Tiger (15430, suffix 717) | 17.5 |  |  |  | 17.5 | 15.7 | 16.8 | top |  |
| 21 | Starsong Circlet (278457) | 15.5 |  |  |  | 15.5 | 17.3 | 15.9 | top |  |
| 45 | Wildheart Cowl (16720) | 2.8 |  |  | 9.0 | 11.9 | 11.7 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Mask (16698) | 1.4 |  |  | 0.3 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Crown (16686) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Devout Crown (16693) | 0.9 |  |  | 0.3 | 1.3 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 125 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 28.9 |  |  |  | 28.9 | 24.6 | 27.2 | top |  |
| 2 | Seed of Unreason (278271) | 20.9 |  |  |  | 20.9 | 18.6 | 20.2 | top, current |  |
| 3 | Onyxia Tooth Pendant (18404) | 20.8 |  |  |  | 20.8 | 19.7 | 20.5 | top |  |
| 4 | Skywarden Pendant (278298) | 20.1 |  |  |  | 20.1 | 19.3 | 19.8 | top |  |
| 5 | Eskhandar's Collar (18205) | 16.8 |  |  | 3.2 | 20.0 | 17.9 | 19.4 | top | yes |
| 6 | Hunter's Trophy (278980) | 18.9 |  |  |  | 18.9 | 19.8 | 19.0 | top |  |
| 7 | Gorget of Remorse (278475) | 18.7 |  |  |  | 18.7 | 18.0 | 17.9 | top |  |
| 8 | Mark of Fordring (15411) | 17.7 |  |  |  | 17.7 | 15.6 | 17.0 | top, guide |  |
| 9 | Amulet of the Darkmoon (19491) | 16.6 |  |  |  | 16.6 | 14.8 | 16.0 | top |  |
| 10 | Riptide Pendant (278933) | 15.8 |  |  |  | 15.8 | 13.8 | 15.2 | top |  |
| 11 | Beads of Ogre Might (22150) | 14.6 |  |  |  | 14.6 | 15.4 | 14.7 | top, guide |  |
| 12 | Pendant of Celerity (22340) | 13.2 |  |  |  | 13.2 | 13.6 | 13.2 | top, guide |  |
| 13 | Great Bear's Mark (278323) | 12.9 |  |  |  | 12.9 | 11.8 | 12.1 | top |  |
| 14 | Shockseed Amulet (278546) | 11.4 |  |  |  | 11.4 | 9.5 | 10.8 | top |  |
| 15 | Prismatic Pendant of Power (12048, suffix 1562) | 10.3 |  |  |  | 10.3 | 9.8 | 10.1 | top |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 697) | 10.9 |  |  |  | 10.9 | 9.8 | 10.5 | top |  |
| 16 | Imperial Jewel (11933) | 10.6 |  |  |  | 10.6 | 10.1 | 10.4 | top, guide |  |
| 17 | Horn of Ve'han (275736) | 8.9 |  |  |  | 8.9 | 10.5 | 9.3 | top, guide |  |
| 18 | Star of Mystaria (12103) | 8.8 |  |  |  | 8.8 | 10.4 | 9.2 | top |  |
| 19 | Scout's Medallion (19534) | 10.4 |  |  |  | 10.4 | 9.0 | 9.9 | top |  |
| 20 | Vermilion Necklace of the Tiger (12027, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 21 | Granite Necklace of the Tiger (12036, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 22 | Whisperchain Amulet (278453) | 10.2 |  |  |  | 10.2 | 8.5 | 9.7 | top |  |
| 23 | Sentimental Locket (276740) | 9.1 |  |  |  | 9.1 | 10.2 | 9.4 | top, guide |  |
| 24 | Will of the Martyr (17044) | 10.1 |  |  |  | 10.1 | 9.5 | 9.8 | top |  |
| 27 | King's Covenant (278495) | 8.8 |  |  |  | 8.8 | 10.0 | 9.1 | top |  |
| 84 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 85 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 93 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (26 of 812 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 27.3 |  |  | 7.6 | 34.9 | 31.3 | 33.8 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Spaulders (273930) | 23.8 |  |  | 7.6 | 31.4 | 28.1 | 30.4 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Darkspear Pauldrons (272105) | 27.7 |  |  |  | 27.7 | 23.6 | 26.4 | top |  |
| 4 | Darkmantle Spaulders (226826) | 19.6 |  |  | 6.9 | 26.6 | 25.2 | 26.1 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Stormshroud Shoulders (15058) | 9.7 |  |  | 15.8 | 25.5 | 23.8 | 25.1 | top, guide |  |
| 6 | Defiler's Leather Shoulders (20194) | 22.3 |  |  | 2.9 | 25.2 | 23.1 | 24.4 | top |  |
| 7 | Shadowcraft Spaulders (16708) | 16.3 |  |  | 7.4 | 23.7 | 21.9 | 23.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Deepburn Mantle (278946) | 21.1 |  |  |  | 21.1 | 21.0 | 21.0 | top |  |
| 9 | Twin Fang Mantle (278660) | 20.1 |  |  |  | 20.1 | 19.1 | 19.7 | top |  |
| 10 | Truestrike Shoulders (12927) | 18.0 |  |  |  | 18.0 | 19.4 | 18.3 | top, guide |  |
| 11 | Spaulders of Lost Paths (278421) | 19.2 |  |  |  | 19.2 | 18.7 | 18.9 | top |  |
| 12 | Defiler's Lizardhide Shoulders (20175) | 18.3 |  |  | 0.4 | 18.7 | 17.1 | 18.1 | top |  |
| 13 | Auroral Epaulets (278607) | 15.3 |  |  |  | 15.3 | 17.7 | 15.9 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 15.7 |  |  |  | 15.7 | 13.6 | 15.0 | top |  |
| 15 | Dark Warder's Pauldrons (22241) | 15.6 |  |  |  | 15.6 | 13.8 | 15.0 | top |  |
| 16 | Wyrmhide Spaulders (12082) | 13.8 |  |  |  | 13.8 | 15.4 | 14.1 | top, guide |  |
| 17 | Spaulders of the Unseen (13116) | 14.9 |  |  |  | 14.9 | 12.9 | 14.2 | top |  |
| 18 | Death's Clutch (14503) | 14.6 |  |  |  | 14.6 | 14.2 | 14.4 | top, guide |  |
| 19 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 14.4 |  |  |  | 14.4 | 12.9 | 13.9 | top |  |
| 20 | Supreme Shoulders of the Tiger (15441, suffix 708) | 14.4 |  |  |  | 14.4 | 12.9 | 13.9 | top |  |
| 21 | Defias Enforcer's Shoulderpads (276741) | 14.2 |  |  |  | 14.2 | 12.8 | 13.7 | top, unvalued: set not in the sim |  |
| 46 | Wildheart Spaulders (16718) | 0.8 |  |  | 9.0 | 9.8 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Mantle (16701) | 1.2 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (24 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 21.4 |  |  | 3.2 | 24.5 | 23.8 | 24.3 | top | yes |
| 2 | Omenfur Pelt (278962) | 20.9 |  |  |  | 20.9 | 20.9 | 20.8 | top |  |
| 3 | Drape of the Black Thorn (278215) | 18.8 |  |  |  | 18.8 | 16.7 | 18.2 | top |  |
| 4 | Phantom Commander Cloak (278259) | 18.5 |  |  |  | 18.5 | 16.3 | 17.8 | top, current |  |
| 5 | Cloak of the Unerring (278412) | 17.5 |  |  |  | 17.5 | 17.7 | 17.4 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 16.7 |  |  |  | 16.7 | 15.1 | 15.5 | top |  |
| 7 | Howler's Furs (272414) | 15.9 |  |  |  | 15.9 | 16.7 | 16.0 | top, guide |  |
| 8 | Cape of the Black Baron (13340) | 16.4 |  |  |  | 16.4 | 14.8 | 15.9 | top, guide |  |
| 9 | Deathguard's Cloak (20068) | 14.7 |  |  |  | 14.7 | 13.7 | 14.3 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 11.8 |  |  |  | 11.8 | 10.5 | 11.3 | top |  |
| 11 | Shifting Cloak (18511) | 11.6 |  |  |  | 11.6 | 10.1 | 11.1 | top, guide |  |
| 12 | Blackveil Cape (11626) | 11.5 |  |  |  | 11.5 | 10.1 | 11.0 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 11.0 |  |  |  | 11.0 | 9.6 | 10.5 | top, guide |  |
| 14 | Regent's Veil (278550) | 9.9 |  |  |  | 9.9 | 10.9 | 10.1 | top |  |
| 15 | Master's Cloak of the Tiger (10249, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 16 | Adventurer's Cape of the Tiger (10258, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 17 | Masterwork Cape of the Tiger (10267, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 18 | Supreme Cape of the Tiger (15437, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 19 | Blisterbane Wrap (12552) | 10.1 |  |  |  | 10.1 | 8.8 | 9.6 | top |  |
| 20 | Predator's Shroud (287044) | 10.1 |  |  |  | 10.1 | 9.1 | 9.7 | top |  |
| 23 | Dark Phantom Cape (13122) | 10.0 |  |  |  | 10.0 | 8.7 | 9.5 | top |  |
| 25 | Windserpent Scaled Cloak (284866) | 9.9 |  |  |  | 9.9 | 9.7 | 9.8 | top |  |
| 26 | Decayer's Drape (278270) | 9.0 |  |  |  | 9.0 | 9.9 | 9.2 | top |  |
| 27 | Astral Veil (278539) | 8.7 |  |  |  | 8.7 | 9.9 | 9.0 | top |  |

## chest (32 of 1204 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Chestpiece (280879) | 39.9 |  |  | 7.6 | 47.6 | 45.2 | 46.7 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 47.2 |  |  |  | 47.2 | 45.3 | 45.9 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 41.4 |  |  |  | 41.4 | 38.0 | 40.3 | top |  |
| 4 | Dawn Armor (252483) | 40.5 |  |  |  | 40.5 | 36.7 | 39.2 | top, guide |  |
| 5 | Stormshroud Armor (15056) | 18.5 |  |  | 15.8 | 34.3 | 31.0 | 33.4 | top, guide |  |
| 6 | Timbermaw Tunic (252484) | 33.2 |  |  |  | 33.2 | 29.3 | 31.9 | top, guide |  |
| 7 | Breastplate of Bloodthirst (12757) | 32.8 |  |  |  | 32.8 | 31.1 | 32.1 | top |  |
| 8 | Shadowcraft Tunic (16721) | 23.1 |  |  | 7.4 | 30.4 | 29.1 | 29.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Tunic of the Restless (278449) | 30.0 |  |  |  | 30.0 | 28.7 | 29.4 | top |  |
| 10 | Tombstone Breastplate (13944) | 23.3 |  |  |  | 23.3 | 19.7 | 22.3 | top, guide |  |
| 11 | Cadaverous Armor (14637) | 19.8 |  |  | 2.7 | 22.4 | 21.4 | 22.0 | top |  |
| 12 | Dreambound Husk (278429) | 21.4 |  |  |  | 21.4 | 19.6 | 20.7 | top |  |
| 13 | Nightbrace Tunic (12603) | 20.5 |  |  |  | 20.5 | 19.1 | 20.0 | top |  |
| 14 | Defias Enforcer's Chest (287020) | 20.1 |  |  |  | 20.1 | 17.9 | 19.3 | top, unvalued: set not in the sim |  |
| 15 | Mighty Tunic of Power (10151, suffix 1575) | 18.7 |  |  |  | 18.7 | 17.8 | 18.3 | top |  |
| 15 | Mighty Tunic of the Tiger (10151, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 16 | Nightshade Tunic of the Tiger (10220, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 17 | Adventurer's Tunic of Power (10264, suffix 1575) | 18.7 |  |  |  | 18.7 | 17.8 | 18.3 | top |  |
| 17 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 18 | Supreme Breastplate of Power (15442, suffix 1575) | 18.7 |  |  |  | 18.7 | 17.8 | 18.3 | top |  |
| 18 | Supreme Breastplate of the Tiger (15442, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 19 | Grand Breastplate of Agility (15195, suffix 370) | 18.6 |  |  |  | 18.6 | 16.2 | 17.8 | top |  |
| 19 | Grand Breastplate of Power (15195, suffix 1574) | 18.1 |  |  |  | 18.1 | 17.2 | 17.7 | top |  |
| 19 | Grand Breastplate of the Tiger (15195, suffix 720) | 18.5 |  |  |  | 18.5 | 16.6 | 17.8 | top |  |
| 20 | Peerless Armor of Agility (15433, suffix 370) | 18.6 |  |  |  | 18.6 | 16.2 | 17.8 | top |  |
| 20 | Peerless Armor of the Tiger (15433, suffix 720) | 18.5 |  |  |  | 18.5 | 16.6 | 17.8 | top |  |
| 22 | Robe of Withered Boughs (278236) | 15.3 |  |  |  | 15.3 | 17.5 | 15.8 | top |  |
| 48 | Wildheart Vest (16706) | 0.7 |  |  | 9.0 | 9.7 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Robe (16700) | 1.5 |  |  | 0.3 | 1.8 | 1.7 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Robes (16688) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Robe (16690) | 0.9 |  |  | 0.3 | 1.3 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 677 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 22.9 |  |  |  | 22.9 | 23.0 | 22.8 | top | yes |
| 2 | Shadowcraft Bracers (16710) | 10.3 |  |  | 7.4 | 17.6 | 16.3 | 17.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Darkmantle Bracers (226830) | 10.4 |  |  | 6.9 | 17.3 | 16.0 | 16.8 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Stillwind's Bindings (278502) | 17.0 |  |  |  | 17.0 | 16.8 | 16.8 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 16.9 |  |  |  | 16.9 | 15.0 | 16.3 | top, current |  |
| 6 | Bands of the Abyss (278435) | 16.8 |  |  |  | 16.8 | 15.0 | 16.2 | top |  |
| 7 | Forest Stalker's Bracers (19589) | 14.8 |  |  |  | 14.8 | 13.1 | 14.2 | top |  |
| 8 | Bracers of the Eclipse (18375) | 14.8 |  |  |  | 14.8 | 13.4 | 14.3 | top, guide |  |
| 9 | Deepfury Bracers (13120) | 11.6 |  |  |  | 11.6 | 10.2 | 11.1 | top, guide |  |
| 10 | Astral Bindings (278300) | 11.4 |  |  |  | 11.4 | 10.4 | 10.7 | top |  |
| 11 | Wildheart Bracers (16714) | 2.0 |  |  | 9.0 | 11.0 | 10.9 | 10.9 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Wristguards of Renown (22204) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top, guide |  |
| 13 | Mighty Armsplints of the Tiger (10147, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 14 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 15 | Supreme Bracers of the Tiger (15436, suffix 696) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 16 | Warpwood Bracers (270124) | 10.3 |  |  |  | 10.3 | 9.2 | 9.9 | top |  |
| 17 | Nightshade Armguards of Agility (10223, suffix 267) | 10.0 |  |  |  | 10.0 | 8.7 | 9.5 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 10.0 |  |  |  | 10.0 | 8.7 | 9.5 | top |  |
| 18 | Darkwater Bracers of Power (10800, suffix 1561) | 9.7 |  |  |  | 9.7 | 9.2 | 9.5 | top |  |
| 19 | Cinderhide Armsplints of Agility (11764, suffix 267) | 10.0 |  |  |  | 10.0 | 8.7 | 9.5 | top |  |
| 19 | Cinderhide Armsplints of Power (11764, suffix 1561) | 9.7 |  |  |  | 9.7 | 9.2 | 9.5 | top |  |
| 20 | Blackmist Armguards (12966) | 8.9 |  |  |  | 8.9 | 10.0 | 9.1 | top, guide |  |
| 21 | Black Court Bindings (279047) | 8.9 |  |  |  | 8.9 | 9.8 | 9.1 | top |  |
| 22 | Grand Armguards of Agility (15188, suffix 212) | 9.3 |  |  |  | 9.3 | 8.1 | 8.9 | top |  |
| 52 | Magister's Bindings (16683) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Devout Bracers (16697) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (25 of 905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Gloves (280875) | 25.6 |  |  | 7.6 | 33.3 | 29.9 | 32.2 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Gloves (21278) | 15.8 |  |  | 15.8 | 31.6 | 31.2 | 31.5 | top, guide |  |
| 3 | Talons of the Iron Raven (279503) | 30.2 |  |  |  | 30.2 | 27.2 | 28.3 | top |  |
| 4 | Grimstitch Gloves (273929) | 22.1 |  |  | 7.6 | 29.7 | 26.7 | 28.8 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 5 | Gloves of Stolen Divinity (280209) | 29.1 |  |  |  | 29.1 | 25.2 | 27.8 | top |  |
| 6 | Devilsaur Gauntlets (15063) | 18.6 |  |  | 6.6 | 25.2 | 23.1 | 24.6 | top, guide |  |
| 7 | Darkmantle Grips (226828) | 18.2 |  |  | 6.9 | 25.2 | 23.1 | 24.4 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 8 | Godhunter Grips (278390) | 23.0 |  |  |  | 23.0 | 21.6 | 22.4 | top |  |
| 9 | Raider Gloves (272099) | 22.5 |  |  |  | 22.5 | 19.9 | 21.6 | top |  |
| 10 | Gloves of Bitter Service (278464) | 21.0 |  |  |  | 21.0 | 21.3 | 20.6 | top |  |
| 11 | Shadowcraft Gloves (16712) | 13.0 |  |  | 7.4 | 20.3 | 18.9 | 19.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Songwood Grasps (278941) | 19.1 |  |  |  | 19.1 | 19.8 | 18.9 | top |  |
| 13 | Raider Gloves (272100) | 19.4 |  |  |  | 19.4 | 17.1 | 18.6 | top |  |
| 14 | Timbermaw Brawlers (19049) | 17.3 |  |  |  | 17.3 | 15.6 | 16.7 | top, guide |  |
| 15 | Cadaverous Gloves (14640) | 14.6 |  |  | 2.7 | 17.2 | 16.5 | 16.9 | top |  |
| 16 | Gordok's Gloves (18368) | 15.6 |  |  |  | 15.6 | 13.1 | 14.9 | top |  |
| 17 | Vaelorian's Clutches (278264) | 15.4 |  |  |  | 15.4 | 13.6 | 14.7 | top |  |
| 18 | Gloves of Distant Self (278971) | 15.3 |  |  |  | 15.3 | 12.7 | 14.6 | top |  |
| 19 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 15.0 |  |  |  | 15.0 | 13.5 | 14.5 | top |  |
| 20 | Studded Timbermaw Brawlers (227809) | 14.4 |  |  |  | 14.4 | 13.1 | 13.9 | top |  |
| 24 | Skul's Fingerbone Claws (13395) | 13.9 |  |  |  | 13.9 | 13.2 | 13.6 | top |  |
| 54 | Wildheart Gloves (16717) | 0.2 |  |  | 9.0 | 9.2 | 9.2 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Wraps (16705) | 7.1 |  |  | 0.3 | 7.4 | 8.6 | 7.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Magister's Gloves (16684) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Gloves (16692) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (27 of 754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 31.8 |  |  |  | 31.8 | 29.2 | 31.0 | top | yes |
| 2 | Assassin's Waistguard (272395) | 27.6 |  |  |  | 27.6 | 28.1 | 27.5 | top, current |  |
| 3 | Lover's Guile (278965) | 26.8 |  |  |  | 26.8 | 26.1 | 26.4 | top |  |
| 4 | Defiler's Leather Girdle (20190) | 20.5 |  |  | 2.9 | 23.4 | 21.2 | 22.7 | top |  |
| 5 | Darkmantle Belt (226832) | 15.4 |  |  | 6.9 | 22.4 | 20.7 | 21.8 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Winterhide Cinch (278616) | 21.6 |  |  |  | 21.6 | 18.9 | 20.4 | top |  |
| 7 | Ferocity of the Timbermaw (227805) | 21.1 |  |  |  | 21.1 | 19.1 | 20.3 | top |  |
| 8 | Cord of Ancient Burden (278497) | 20.4 |  |  |  | 20.4 | 17.9 | 19.6 | top |  |
| 9 | Shadowcraft Belt (16713) | 13.0 |  |  | 7.4 | 20.3 | 18.9 | 19.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Might of the Timbermaw (19044) | 17.3 |  |  |  | 17.3 | 15.6 | 16.7 | top, guide |  |
| 11 | Cadaverous Belt (14636) | 13.4 |  |  | 2.7 | 16.1 | 15.4 | 15.8 | top |  |
| 12 | Defiler's Leather Girdle (20193) | 16.0 |  |  |  | 16.0 | 13.9 | 15.4 | top |  |
| 13 | Belt of the Trickster (22325) | 15.0 |  |  |  | 15.0 | 13.0 | 14.3 | top, guide |  |
| 14 | Mugger's Belt (18505) | 9.8 |  | 4.7 |  | 14.6 | 12.9 | 14.1 | top |  |
| 15 | Skulker's Leather Waistguard (252474) | 14.0 |  |  |  | 14.0 | 12.6 | 13.5 | top, guide |  |
| 16 | Adventurer's Belt of the Tiger (10259, suffix 706) | 14.0 |  |  |  | 14.0 | 12.5 | 13.5 | top |  |
| 17 | Cloudrunner Girdle (13252) | 14.0 |  |  |  | 14.0 | 12.5 | 13.5 | top, guide |  |
| 18 | Supreme Sash of the Tiger (15434, suffix 706) | 14.0 |  |  |  | 14.0 | 12.5 | 13.5 | top |  |
| 19 | Belt of Shadows (260196) | 13.7 |  |  |  | 13.7 | 12.2 | 13.1 | top |  |
| 20 | Prowler's Leather Waistguard (252473) | 13.4 |  |  |  | 13.4 | 12.1 | 12.9 | top |  |
| 24 | Girdle of Beastial Fury (11686) | 13.0 |  |  |  | 13.0 | 12.3 | 12.7 | top |  |
| 25 | Wildkeeper's Cord (278204) | 11.3 |  |  |  | 11.3 | 13.0 | 11.7 | top |  |
| 37 | Defiler's Lizardhide Girdle (20171) | 9.5 |  |  | 0.4 | 9.9 | 8.2 | 9.5 | set partner |  |
| 42 | Wildheart Belt (16716) | 0.6 |  |  | 9.0 | 9.6 | 9.5 | 9.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Belt (16702) | 1.1 |  |  | 0.3 | 1.5 | 1.4 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Belt (16685) | 0.9 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (26 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 33.6 |  |  | 7.6 | 41.2 | 40.9 | 40.9 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Dusksong Dungarees (278294) | 36.8 |  |  |  | 36.8 | 31.7 | 34.7 | top |  |
| 3 | Grimstitch Pants (273928) | 29.0 |  |  | 7.6 | 36.7 | 36.4 | 36.4 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 4 | Stormshroud Pants (15057) | 18.5 |  |  | 15.8 | 34.3 | 31.0 | 33.4 | top |  |
| 5 | Devilsaur Leggings (15062) | 24.6 |  |  | 6.6 | 31.2 | 28.7 | 30.4 | top, guide |  |
| 6 | Outrider's Leather Pants (22740) | 28.9 |  |  |  | 28.9 | 24.7 | 27.6 | top |  |
| 7 | Darkmantle Pants (226827) | 21.1 |  |  | 6.9 | 28.1 | 26.3 | 27.4 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 8 | Plaguehound Leggings (18736) | 26.9 |  |  |  | 26.9 | 25.4 | 26.3 | top, guide |  |
| 9 | Leggings of the White Summit (278319) | 26.9 |  |  |  | 26.9 | 26.3 | 26.6 | top |  |
| 10 | Nightsaber Leggings (279488) | 26.3 |  |  |  | 26.3 | 25.0 | 25.7 | top |  |
| 11 | Greatbear Legguards (278958) | 25.1 |  |  |  | 25.1 | 22.6 | 23.8 | top |  |
| 12 | Shadowcraft Pants (16709) | 17.2 |  |  | 7.4 | 24.5 | 22.3 | 23.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Blademaster Leggings (12963) | 23.6 |  |  |  | 23.6 | 22.7 | 23.3 | top, guide |  |
| 14 | Warbear Woolies (15065) | 22.6 |  |  |  | 22.6 | 20.4 | 21.8 | top |  |
| 15 | Dreadspun Legwraps (278934) | 21.1 |  |  |  | 21.1 | 21.1 | 21.0 | top |  |
| 16 | Miststalker Leggings (278414) | 20.6 |  |  |  | 20.6 | 17.0 | 19.6 | top |  |
| 17 | Cadaverous Leggings (14638) | 17.5 |  |  | 2.7 | 20.2 | 19.2 | 19.8 | top |  |
| 18 | Defias Enforcer's Legguards (276746) | 19.9 |  |  |  | 19.9 | 19.3 | 19.6 | top, guide: set not in the sim |  |
| 19 | Mighty Leggings of the Tiger (10152, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 20 | Adventurer's Legguards of Power (10262, suffix 1575) | 18.7 |  |  |  | 18.7 | 17.8 | 18.3 | top |  |
| 20 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 21 | Supreme Leggings of the Tiger (15440, suffix 723) | 19.5 |  |  |  | 19.5 | 17.5 | 18.8 | top |  |
| 41 | Wildheart Kilt (16719) | 5.3 |  |  | 9.0 | 14.4 | 14.0 | 14.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Leggings (16687) | 6.8 |  |  | 0.3 | 7.1 | 8.1 | 7.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Leggings (16699) | 1.3 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Skirt (16694) | 0.9 |  |  | 0.3 | 1.3 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (31 of 824 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 25.1 |  |  | 7.6 | 32.8 | 32.2 | 32.4 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Boots (273931) | 21.8 |  |  | 7.6 | 29.4 | 28.8 | 29.1 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Darkmantle Footpads (226831) | 21.2 |  |  | 6.9 | 28.1 | 26.8 | 27.6 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 27.2 |  |  |  | 27.2 | 23.2 | 25.9 | top |  |
| 5 | Foreststalker Treads (278480) | 24.0 |  |  |  | 24.0 | 20.4 | 22.9 | top |  |
| 6 | Shadowcraft Boots (16711) | 16.3 |  |  | 7.4 | 23.7 | 22.1 | 23.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Grovewalker Treads (278211) | 23.5 |  |  |  | 23.5 | 22.8 | 23.1 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 20.4 |  |  |  | 20.4 | 17.7 | 19.5 | top |  |
| 9 | Apprentice's Protective Treads (280078) | 17.0 |  |  |  | 17.0 | 14.4 | 16.3 | top |  |
| 10 | Drudge Boots (21532) | 16.8 |  |  |  | 16.8 | 15.0 | 16.1 | top |  |
| 11 | Defiler's Leather Boots (20186) | 13.8 |  |  | 2.9 | 16.7 | 15.3 | 16.2 | top |  |
| 12 | Dunestalker's Boots (20715) | 16.3 |  |  |  | 16.3 | 14.4 | 15.6 | top |  |
| 13 | Summitrider Footpads (278274) | 14.0 |  |  |  | 14.0 | 16.1 | 14.5 | top |  |
| 14 | Swiftwalker Boots (12553) | 16.1 |  |  |  | 16.1 | 14.1 | 15.4 | top, guide |  |
| 15 | Ashleaf Treads (278409) | 14.7 |  |  |  | 14.7 | 15.8 | 14.9 | top |  |
| 16 | Mongoose Boots (18506) | 15.7 |  |  |  | 15.7 | 13.6 | 14.9 | top, guide |  |
| 17 | Supreme Shoes of the Tiger (15435, suffix 708) | 14.4 |  |  |  | 14.4 | 12.9 | 13.9 | top |  |
| 18 | Mighty Boots of Agility (10146, suffix 363) | 14.0 |  |  |  | 14.0 | 12.1 | 13.3 | top |  |
| 18 | Mighty Boots of Power (10146, suffix 1567) | 13.6 |  |  |  | 13.6 | 12.9 | 13.3 | top |  |
| 19 | Adventurer's Boots of Agility (10257, suffix 363) | 14.0 |  |  |  | 14.0 | 12.1 | 13.3 | top |  |
| 19 | Adventurer's Boots of Power (10257, suffix 1567) | 13.6 |  |  |  | 13.6 | 12.9 | 13.3 | top |  |
| 20 | Albino Crocscale Boots (17728) | 13.5 |  |  |  | 13.5 | 11.7 | 12.9 | top |  |
| 21 | Pads of the Dread Wolf (13210) | 13.5 |  |  |  | 13.5 | 12.8 | 13.2 | top, guide |  |
| 32 | Defiler's Lizardhide Boots (20167) | 11.1 |  |  | 0.4 | 11.5 | 10.5 | 11.1 | set partner |  |
| 41 | Cadaverous Walkers (14641) | 8.5 |  |  | 2.7 | 11.2 | 10.7 | 11.0 | set partner |  |
| 48 | Defias Enforcer's Prowlers (287021) | 9.7 |  |  |  | 9.7 | 9.1 | 9.4 | unvalued: set not in the sim |  |
| 49 | Wildheart Boots (16715) | 0.6 |  |  | 9.0 | 9.6 | 9.6 | 9.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Sandals (16704) | 1.2 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Sandals (16691) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Stormcloth Boots (10039) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## finger (27 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 25.6 |  |  |  | 25.6 | 26.0 | 25.6 | top | yes |
| 2 | Loop of Lingering Echoes (278433) | 21.5 |  |  |  | 21.5 | 19.3 | 20.8 | top, current | yes |
| 3 | The Uncertain Circle (278945) | 20.9 |  |  |  | 20.9 | 18.3 | 19.6 | top |  |
| 4 | Don Julio's Band (19325) | 20.8 |  |  |  | 20.8 | 20.0 | 20.5 | top, current |  |
| 5 | Gloomrunner's Ring (278426) | 19.0 |  |  |  | 19.0 | 19.6 | 19.1 | top |  |
| 6 | Ring of Last Light (278311) | 19.3 |  |  |  | 19.3 | 18.3 | 18.9 | top |  |
| 7 | Warden's Signet of Ferocity (275981) | 18.1 |  |  |  | 18.1 | 18.7 | 18.1 | top, guide |  |
| 8 | Watcher's Signet of Ferocity (275976) | 16.8 |  |  |  | 16.8 | 17.4 | 16.8 | top |  |
| 9 | Band of the Better Half (284716) | 16.4 |  |  |  | 16.4 | 15.0 | 15.4 | top |  |
| 10 | Cutthroat's Signet (272408) | 16.2 |  |  |  | 16.2 | 16.1 | 16.1 | top, guide |  |
| 11 | Tracker's Signet of Ferocity (275972) | 14.8 |  |  |  | 14.8 | 15.5 | 14.9 | top |  |
| 12 | Initiate's Signet of Ferocity (275968) | 13.4 |  |  |  | 13.4 | 14.3 | 13.6 | top |  |
| 13 | Blackstone Ring (17713) | 13.3 |  |  |  | 13.3 | 14.1 | 13.4 | top, guide |  |
| 14 | Tarnished Elven Ring (18500) | 13.2 |  |  |  | 13.2 | 13.6 | 13.2 | top, guide |  |
| 15 | Painweaver Band (13098) | 13.5 |  |  |  | 13.5 | 11.6 | 12.9 | top, guide |  |
| 16 | Ring of Violet Diamonds (278921) | 13.0 |  |  |  | 13.0 | 11.8 | 12.2 | top |  |
| 17 | Legionnaire's Band (19510) | 12.0 |  |  |  | 12.0 | 10.8 | 11.5 | top |  |
| 18 | Ring of Root and Star (278506) | 11.8 |  |  |  | 11.8 | 10.7 | 11.0 | top |  |
| 19 | Opal Ring of the Tiger (11980, suffix 699) | 11.3 |  |  |  | 11.3 | 10.1 | 10.9 | top |  |
| 20 | Band of the Bound Wyrm (278395) | 9.7 |  |  |  | 9.7 | 11.2 | 10.1 | top |  |
| 21 | Signet of Darkhallow (278981) | 9.9 |  |  |  | 9.9 | 11.1 | 10.1 | top |  |
| 22 | Prismatic Band of the Tiger (12017, suffix 697) | 10.9 |  |  |  | 10.9 | 9.8 | 10.5 | top |  |
| 29 | Don Mauricio's Band of Domination (22433) | 10.3 |  |  |  | 10.3 | 8.5 | 9.8 | guide |  |
| 54 | Venomvessel Ring (280015) | 7.7 |  |  |  | 7.7 | 9.0 | 8.0 | guide |  |
| 58 | Rune Band of Wizardry (22339) | 7.6 |  |  |  | 7.6 | 8.7 | 7.9 | guide |  |
| 69 | Ring of Demonic Guile (18314) | 6.6 |  |  |  | 6.6 | 7.8 | 6.9 | guide |  |
| 159 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.3 | 12.6 |  |  | 21.8 | 20.1 | 21.4 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 16.9 |  |  | 16.9 | 16.9 | 16.9 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.3 |  |  | 15.3 | 15.3 | 15.3 | top |  |
| 5 | Behemoth Bones (280065) | 11.0 |  |  |  | 11.0 | 10.4 | 10.7 | top, guide |  |
| 6 | Hand of Justice (11815) | 3.9 | 6.7 |  |  | 10.6 | 10.4 | 10.5 | top, guide |  |
| 7 | The Hanging Thread (278939) | 10.1 |  |  |  | 10.1 | 9.5 | 9.8 | top |  |
| 8 | Rune of the Guard Captain (19120) | 9.1 |  |  |  | 9.1 | 9.7 | 9.2 | top |  |
| 9 | Counterattack Lodestone (18537) | 9.7 |  |  |  | 9.7 | 9.2 | 9.5 | top, guide |  |
| 10 | Prism of Duality (278304) | 7.9 |  |  |  | 7.9 | 9.3 | 8.3 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 8.7 | 0.5 |  |  | 9.2 | 8.3 | 8.4 | top, guide |  |
| 12 | Barov Peasant Caller (14022) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | top |  |
| 13 | Smolderweb's Eye (13213) | 6.6 |  |  |  | 6.6 | 7.8 | 6.9 | top, guide |  |
| 14 | Royal Seal of Eldre'Thalas (18465) | 6.6 |  |  |  | 6.6 | 7.8 | 6.9 | top |  |
| 15 | Inverted Stopwatch (278975) | 7.5 |  |  |  | 7.5 | 5.4 | 6.6 | top |  |
| 16 | Flamebreak Talisman (280071) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top |  |
| 17 | Infernal Lasso (219345) | 0.5 | 6.8 |  |  | 7.3 | 7.2 | 7.2 | top |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 21 | Thaelemaches' Talisman (276337) | 5.8 |  |  |  | 5.8 | 5.5 | 5.7 | top, guide |  |
| 26 | Cannonball Runner (13382) | 3.3 |  |  |  | 3.3 | 3.9 | 3.4 | guide: unmodelled use |  |
| 34 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 36 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 44 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (23 of 170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Edge of Obsession (278670) | 9.5 |  | 16.6 |  | 26.1 | 24.9 | 25.7 | top | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 8.9 | 2.5 | 11.7 |  | 23.1 | 24.6 | 23.4 | top |  |
| 3 | Felstriker (12590) | 0.0 | 18.7 |  |  | 18.7 | 18.7 | 18.7 | top, current |  |
| 4 | Alcor's Sunrazor (14555) | 0.0 | 7.1 | -0.5 |  | 6.6 | 6.6 | 6.6 | top, guide |  |
| 5 | Heartseeker (12783) | 11.9 |  | -8.1 |  | 3.9 | 1.8 | 3.3 | top, guide |  |
| 6 | Glacial Blade (19099) | 6.7 | 2.2 | -5.0 |  | 3.8 | 2.9 | 3.5 | top |  |
| 7 | Tooth of the Matriarch (280021) | 11.3 |  | -8.9 |  | 2.4 | 0.6 | 1.8 | top, guide |  |
| 8 | The Lobotomizer (19324) | 0.0 | 5.3 | -3.3 |  | 2.0 | 2.0 | 2.0 | top, guide |  |
| 9 | Shadowblade (2163) | 9.9 | 5.5 | -14.4 |  | 1.0 | 1.7 | 1.1 | top |  |
| 10 | Scout's Blade (19542) | 8.8 |  | -9.4 |  | -0.6 | -1.7 | -1.0 | top |  |
| 11 | King Mosh's Tooth (286613) | 11.5 |  | -12.2 |  | -0.7 | -1.8 | -1.1 | top, guide |  |
| 12 | Bonescraper (13368) | 9.7 |  | -10.7 |  | -1.0 | -1.5 | -1.2 | top, guide |  |
| 13 | Specter's Blade (18758) | 7.7 |  | -9.4 |  | -1.6 | -2.0 | -1.8 | top |  |
| 14 | Pip's Skinner (12709) | 6.5 |  | -9.5 |  | -3.0 | -3.4 | -3.2 | top, guide |  |
| 15 | Darrowspike (13984) | 0.0 | 6.6 | -11.5 |  | -5.0 | -5.0 | -5.0 | top |  |
| 16 | Scarlet Kris (5267) | 7.0 |  | -12.2 |  | -5.1 | -6.1 | -5.4 | top, guide |  |
| 17 | Frightalon (14024) | 6.5 |  | -12.2 |  | -5.7 | -6.0 | -5.8 | top, guide |  |
| 18 | Dark Whisper Blade (20720) | 1.3 |  | -8.1 |  | -6.8 | -6.9 | -6.8 | top |  |
| 19 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 8.2 |  | -16.9 |  | -8.7 | -9.6 | -9.0 | top |  |
| 20 | Demon Blade of Agility (15246, suffix 173) | 8.0 |  | -18.3 |  | -10.3 | -11.4 | -10.7 | top |  |
| 22 | Keris of Zul'Serak (12582) | 0.0 | 1.8 | -12.5 |  | -10.7 | -10.7 | -10.7 | top |  |
| 33 | Enchanted Azsharite Felbane Dagger (10697) | 5.8 |  | -24.2 |  | -18.4 | -18.7 | -18.5 | unvalued: unmodelled use |  |
| 35 | Julie's Dagger (6660) | 0.0 |  | -19.0 |  | -19.0 | -19.0 | -19.0 | unvalued: unmodelled chance on hit |  |

## offhand (33 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Left Claw (18202) | 8.5 | 2.7 |  | 3.2 | 14.4 | 13.5 | 14.1 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 17.8 |  | -3.8 |  | 14.0 | 11.6 | 12.8 | top |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 8.9 | 1.5 | 1.9 |  | 12.3 | 13.8 | 12.7 | top |  |
| 4 | Amalgamation Splitter (280207) | 9.7 |  | 2.1 |  | 11.8 | 10.5 | 11.4 | top |  |
| 5 | Sacred Glade Talwar (278447) | 9.8 |  | 1.5 |  | 11.3 | 10.3 | 10.9 | top |  |
| 6 | Edge of Obsession (278670) | 9.5 |  | 0.4 |  | 9.9 | 8.7 | 9.5 | top |  |
| 7 | Yjn'raathma, Sword of the Still Wind (278224) | 12.1 |  | -4.8 |  | 7.3 | 8.0 | 7.4 | top |  |
| 8 | Rumination (278218) | 7.7 |  | -1.8 |  | 6.0 | 5.6 | 5.8 | top |  |
| 9 | Ironwood Blade (279259) | 9.9 |  | -5.3 |  | 4.7 | 5.7 | 4.9 | top, guide |  |
| 10 | Beastbreaker (278222) | 6.1 |  | -0.5 |  | 5.6 | 5.3 | 5.5 | top |  |
| 11 | Felstriker (12590) | 0.0 | 29.5 | -24.5 |  | 5.0 | 5.0 | 5.0 | top, current |  |
| 12 | Riftbite (278665) | 0.0 |  | 4.8 |  | 4.8 | 4.8 | 4.8 | top |  |
| 13 | Distracting Dagger (18392) | 6.0 |  | -2.1 |  | 3.9 | 3.2 | 3.5 | top, guide |  |
| 14 | Talon of Tor'Rel (280012) | 5.4 |  | -2.1 |  | 3.2 | 3.0 | 3.1 | top |  |
| 15 | Greenhammer (279261) | 12.4 |  | -9.9 |  | 2.4 | 2.9 | 2.5 | top, guide |  |
| 16 | Flurry Axe (871) | 0.0 | 15.1 | -13.5 |  | 1.6 | 1.6 | 1.6 | top |  |
| 17 | Deepscar Knucklebreaker (278555) | 10.6 |  | -9.3 |  | 1.4 | 0.2 | 1.0 | top |  |
| 18 | Alcor's Sunrazor (14555) | 0.0 | 4.9 | -3.8 |  | 1.1 | 1.1 | 1.1 | top, guide |  |
| 19 | Bone Slicing Hatchet (18737) | 8.8 |  | -9.0 |  | -0.2 | -1.3 | -0.6 | top |  |
| 20 | Bonescraper (13368) | 9.7 |  | -10.0 |  | -0.3 | -0.8 | -0.5 | top, guide |  |
| 22 | Dreadmire Hatchet (278227) | 4.6 |  | -5.4 |  | -0.8 | -1.1 | -0.9 | top |  |
| 23 | Tooth of the Matriarch (280021) | 11.3 |  | -12.5 |  | -1.2 | -2.9 | -1.7 | guide |  |
| 25 | King Mosh's Tooth (286613) | 11.5 |  | -12.8 |  | -1.3 | -2.5 | -1.7 | guide |  |
| 29 | Heartseeker (12783) | 11.9 |  | -13.9 |  | -2.0 | -4.0 | -2.5 | guide |  |
| 33 | Scarlet Kris (5267) | 7.0 |  | -10.3 |  | -3.3 | -4.2 | -3.6 | guide |  |
| 39 | Frightalon (14024) | 6.5 |  | -10.8 |  | -4.3 | -4.7 | -4.5 | guide |  |
| 44 | The Lobotomizer (19324) | 0.0 | 3.2 | -10.0 |  | -6.8 | -6.8 | -6.8 | guide |  |
| 67 | Enchanted Azsharite Felbane Dagger (10697) | 5.8 |  | -17.4 |  | -11.6 | -11.9 | -11.7 | unvalued: unmodelled use |  |
| 90 | Julie's Dagger (6660) | 0.0 |  | -14.6 |  | -14.6 | -14.6 | -14.6 | unvalued: unmodelled chance on hit |  |
| 104 | Hurd Smasher (13198) | 0.0 |  | -16.1 |  | -16.1 | -16.1 | -16.1 | unvalued: unmodelled chance on hit |  |
| 118 | Jang'thraze the Protector (9380) | 0.0 |  | -18.1 |  | -18.1 | -18.1 | -18.1 | unvalued: unmodelled use, chance on hit |  |
| 134 | Fist of the Damned (10804) | 0.0 |  | -20.4 |  | -20.4 | -20.4 | -20.4 | unvalued: unmodelled chance on hit |  |
| 142 | Serenity (12781) | 0.0 |  | -24.1 |  | -24.1 | -24.1 | -24.1 | unvalued: unmodelled chance on hit |  |

## ranged (22 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 12.0 |  |  |  | 12.0 | 13.1 | 12.2 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 10.7 |  |  |  | 10.7 | 11.9 | 11.0 | top |  |
| 3 | Precisely Calibrated Boomstick (2100) | 9.3 |  |  |  | 9.3 | 7.8 | 8.9 | top, guide |  |
| 4 | Satyr's Bow (18323) | 7.9 |  |  |  | 7.9 | 9.0 | 8.1 | top, guide |  |
| 5 | Blackcrow (12651) | 7.9 |  |  |  | 7.9 | 8.7 | 8.1 | top, guide |  |
| 6 | Deep Jungle Rifle (280020) | 8.0 |  |  |  | 8.0 | 8.4 | 8.0 | top, guide |  |
| 7 | Bloodseeker (19107) | 7.6 |  |  |  | 7.6 | 6.8 | 7.3 | top, guide |  |
| 8 | Truesight Rifle (280083) | 7.4 |  |  |  | 7.4 | 6.4 | 7.1 | top |  |
| 9 | Ancient Bone Bow (18680) | 7.3 |  |  |  | 7.3 | 6.3 | 7.0 | top |  |
| 10 | Assassin's Throwing Axe (21135) | 7.3 |  |  |  | 7.3 | 6.3 | 7.0 | top |  |
| 11 | Escape Plan (287026) | 7.3 |  |  |  | 7.3 | 6.3 | 7.0 | top |  |
| 12 | Riphook (12653) | 7.1 |  |  |  | 7.1 | 6.7 | 6.9 | top |  |
| 13 | Eaglehorn Long Bow (13023) | 6.8 |  |  |  | 6.8 | 5.9 | 6.5 | top |  |
| 14 | Crystal Slugthrower (20722) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top |  |
| 15 | Guttbuster (13139) | 6.4 |  |  |  | 6.4 | 5.6 | 6.1 | top |  |
| 16 | Archstrike Bow of the Tiger (15289, suffix 684) | 6.2 |  |  |  | 6.2 | 5.5 | 5.9 | top |  |
| 17 | Heartseeking Crossbow (13040) | 6.1 |  |  |  | 6.1 | 5.3 | 5.9 | top |  |
| 18 | Hawkeye Bow of Agility (15296, suffix 168) | 6.0 |  |  |  | 6.0 | 5.2 | 5.7 | top |  |
| 18 | Hawkeye Bow of Power (15296, suffix 1555) | 5.8 |  |  |  | 5.8 | 5.5 | 5.7 | top |  |
| 19 | Houndmaster's Rifle (11629) | 5.9 |  |  |  | 5.9 | 5.4 | 5.7 | top |  |
| 20 | Gryphonwing Long Bow (13022) | 5.5 |  |  |  | 5.5 | 4.8 | 5.2 | top |  |
| 22 | Blasthorn Bow of Power (15288, suffix 1554) | 5.2 |  |  |  | 5.2 | 4.9 | 5.1 | top |  |

