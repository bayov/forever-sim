# Shortlist: rogue_subtlety

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `80341e7e95fa679e3977`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.8% (below 8% hit).

Final set: hit 12.3% (above 8% hit).

Weights per point (the six largest):

- current: Crit 7.5623, Expertise 6.6666, Hit 5.6139, Agility 0.6737, Strength 0.3980, AttackPower 0.3550
- below 8% hit: Hit 7.6987, Crit 7.4635, Expertise 7.3930, Agility 0.6603, Strength 0.3916, AttackPower 0.3494
- above 8% hit: Crit 7.6178, Expertise 7.2948, Hit 5.6043, Agility 0.6766, Strength 0.3999, AttackPower 0.3567

## head (28 of 917 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Mask (280877) | 30.0 |  |  | 5.8 | 35.8 | 38.7 | 35.8 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 2 | Bloodfang Hood (16908) | 34.2 |  |  |  | 34.2 | 33.6 | 34.4 | top, unvalued: Bloodfang Armor: 5 piece bonus not modelled | yes |
| 3 | Mask of Festering Madness (278237) | 25.7 |  |  |  | 25.7 | 27.8 | 25.8 | top |  |
| 4 | Outlaw's Collar (279253) | 26.6 |  |  |  | 26.6 | 26.1 | 26.8 | top, current |  |
| 5 | Mask of the Unforgiven (13404) | 19.3 |  |  |  | 19.3 | 23.3 | 19.3 | top, guide |  |
| 6 | Shadowcraft Cap (16707) | 16.6 |  |  | 6.2 | 22.7 | 22.4 | 22.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Eye of Rend (12587) | 20.7 |  |  |  | 20.7 | 21.5 | 20.8 | top, guide |  |
| 8 | Scarlet Executioner's Guise (284086) | 18.0 |  |  |  | 18.0 | 20.9 | 18.0 | top |  |
| 9 | Supreme Crown of the Tiger (15439, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.5 | top |  |
| 10 | Adventurer's Bandana of Power (10261, suffix 1574) | 19.9 |  |  |  | 19.9 | 19.6 | 20.0 | top |  |
| 11 | Mighty Helmet of the Tiger (10150, suffix 720) | 19.3 |  |  |  | 19.3 | 18.9 | 19.4 | top |  |
| 12 | Nightshade Helmet of the Tiger (10226, suffix 720) | 19.3 |  |  |  | 19.3 | 18.9 | 19.4 | top |  |
| 13 | Grand Crown of the Tiger (15193, suffix 720) | 19.3 |  |  |  | 19.3 | 18.9 | 19.4 | top |  |
| 14 | Defias Enforcer's Mask (287019) | 18.0 |  |  |  | 18.0 | 18.6 | 18.7 | top, unvalued: set not in the sim |  |
| 15 | Deathmaw's Guise (282049) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 16 | Peerless Headband of Power (15430, suffix 1572) | 18.5 |  |  |  | 18.5 | 18.2 | 18.6 | top |  |
| 17 | Mask of the Dreadmother (278936) | 17.9 |  |  |  | 17.9 | 17.6 | 18.0 | top |  |
| 18 | Ragefury Eyepatch (11735) | 17.9 |  |  |  | 17.9 | 17.6 | 18.0 | top |  |
| 19 | Blue Suede Hat (252482) | 17.8 |  |  |  | 17.8 | 17.5 | 17.9 | top |  |
| 20 | Warbear Helm (252485) | 17.8 |  |  |  | 17.8 | 17.4 | 17.9 | top |  |
| 21 | Wanderer's Hat of Power (10111, suffix 1571) | 17.7 |  |  |  | 17.7 | 17.5 | 17.8 | top |  |
| 22 | Praetorian Coif of Power (15185, suffix 1571) | 17.7 |  |  |  | 17.7 | 17.5 | 17.8 | top |  |
| 47 | Wildheart Cowl (16720) | 3.0 |  |  | 8.0 | 11.0 | 10.9 | 11.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Mask (16698) | 1.3 |  |  | 0.3 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Crown (16686) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Crown (16693) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 123 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (27 of 528 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Unreason (278271) | 20.3 |  |  |  | 20.3 | 20.0 | 20.5 | top | yes |
| 2 | Onyxia Tooth Pendant (18404) | 18.2 |  |  |  | 18.2 | 20.1 | 18.2 | top |  |
| 3 | Amulet of the Darkmoon (19491) | 17.1 |  |  |  | 17.1 | 16.8 | 17.2 | top, current |  |
| 4 | Mark of Fordring (15411) | 16.8 |  |  |  | 16.8 | 16.5 | 16.9 | top, guide |  |
| 5 | Skywarden Pendant (278298) | 14.7 |  |  |  | 14.7 | 16.6 | 14.8 | top |  |
| 6 | Beads of Ogre Might (22150) | 14.4 |  |  |  | 14.4 | 16.3 | 14.4 | top, guide |  |
| 7 | Pendant of Celerity (22340) | 12.4 |  |  |  | 12.4 | 14.3 | 12.4 | top, guide |  |
| 8 | Gorget of Remorse (278475) | 13.0 |  |  |  | 13.0 | 14.3 | 13.3 | top |  |
| 9 | Riptide Pendant (278933) | 13.1 |  |  |  | 13.1 | 12.9 | 13.2 | top |  |
| 10 | Great Bear's Mark (278323) | 12.0 |  |  |  | 12.0 | 12.6 | 12.6 | top |  |
| 11 | Imperial Jewel (11933) | 11.6 |  |  |  | 11.6 | 11.5 | 11.7 | top, guide |  |
| 12 | Prismatic Pendant of Power (12048, suffix 1562) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 12 | Prismatic Pendant of the Tiger (12048, suffix 697) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 13 | Will of the Martyr (17044) | 11.0 |  |  |  | 11.0 | 10.8 | 11.1 | top |  |
| 14 | Vermilion Necklace of the Tiger (12027, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 15 | Granite Necklace of the Tiger (12036, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 16 | Jungle Necklace of Power (12046, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.5 | 10.7 | top |  |
| 17 | Eskhandar's Collar (18205) | 8.1 |  |  | 2.5 | 10.6 | 10.5 | 10.7 | top |  |
| 18 | Scout's Medallion (19534) | 10.5 |  |  |  | 10.5 | 10.2 | 10.5 | top |  |
| 19 | Sentimental Locket (276740) | 8.4 |  |  |  | 8.4 | 10.4 | 8.4 | top, guide |  |
| 20 | Horn of Ve'han (275736) | 7.7 |  |  |  | 7.7 | 10.4 | 7.6 | top, guide |  |
| 21 | Star of Mystaria (12103) | 7.5 |  |  |  | 7.5 | 10.2 | 7.5 | top |  |
| 22 | Evil Eye Pendant (18381) | 10.1 |  |  |  | 10.1 | 9.9 | 10.1 | top |  |
| 24 | Obsidian Pendant of Power (12035, suffix 1560) | 9.9 |  |  |  | 9.9 | 9.8 | 10.0 | top |  |
| 81 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 82 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | guide |  |
| 90 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (26 of 810 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 24.3 |  |  | 5.8 | 30.1 | 29.6 | 30.2 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkspear Pauldrons (272105) | 26.2 |  |  |  | 26.2 | 25.7 | 26.3 | top |  |
| 3 | Defiler's Leather Shoulders (20194) | 23.4 |  |  | 2.4 | 25.8 | 25.4 | 25.9 | top |  |
| 4 | Darkmantle Spaulders (226826) | 19.2 |  |  | 5.7 | 25.0 | 25.9 | 25.0 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Grimstitch Spaulders (273930) | 22.5 |  |  |  | 22.5 | 22.1 | 22.6 | top |  |
| 6 | Shadowcraft Spaulders (16708) | 16.3 |  |  | 6.2 | 22.4 | 22.5 | 22.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Stormshroud Shoulders (15058) | 8.0 |  |  | 14.4 | 22.4 | 22.3 | 22.5 | top, guide |  |
| 8 | Truestrike Shoulders (12927) | 17.3 |  |  |  | 17.3 | 20.3 | 17.3 | top, guide |  |
| 9 | Spaulders of Lost Paths (278421) | 18.3 |  |  |  | 18.3 | 20.1 | 18.4 | top |  |
| 10 | Twin Fang Mantle (278660) | 19.2 |  |  |  | 19.2 | 20.0 | 19.3 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 19.3 |  |  | 0.2 | 19.6 | 19.2 | 19.7 | top |  |
| 12 | Dark Warder's Pauldrons (22241) | 16.1 |  |  |  | 16.1 | 15.8 | 16.2 | top |  |
| 13 | Wyrmtongue Shoulders (13358) | 15.8 |  |  |  | 15.8 | 15.5 | 15.9 | top |  |
| 14 | Wyrmhide Spaulders (12082) | 12.7 |  |  |  | 12.7 | 15.7 | 12.7 | top, guide |  |
| 15 | Death's Clutch (14503) | 14.4 |  |  |  | 14.4 | 15.5 | 14.5 | top, guide |  |
| 16 | Spaulders of the Unseen (13116) | 15.1 |  |  |  | 15.1 | 14.8 | 15.1 | top |  |
| 17 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 15.0 |  |  |  | 15.0 | 14.7 | 15.1 | top |  |
| 18 | Supreme Shoulders of the Tiger (15441, suffix 708) | 15.0 |  |  |  | 15.0 | 14.7 | 15.1 | top |  |
| 19 | Mighty Spaulders of Power (10153, suffix 1566) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top |  |
| 20 | Nightshade Spaulders of Power (10228, suffix 1566) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top |  |
| 21 | Defias Enforcer's Shoulderpads (276741) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top, unvalued: set not in the sim |  |
| 47 | Wildheart Spaulders (16718) | 0.7 |  |  | 8.0 | 8.7 | 8.7 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Mantle (16701) | 1.1 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 16.7 |  |  |  | 16.7 | 18.6 | 16.8 | top |  |
| 2 | Phantom Commander Cloak (278259) | 18.4 |  |  |  | 18.4 | 18.0 | 18.5 | top | yes |
| 3 | Eskhandar's Pelt (18204) | 13.7 |  |  | 2.5 | 16.2 | 18.2 | 16.3 | top |  |
| 4 | Howler's Furs (272414) | 15.8 |  |  |  | 15.8 | 17.8 | 15.9 | top, guide |  |
| 5 | Cape of the Black Baron (13340) | 17.2 |  |  |  | 17.2 | 16.9 | 17.3 | top, current |  |
| 6 | Omenfur Pelt (278962) | 15.5 |  |  |  | 15.5 | 16.3 | 15.6 | top |  |
| 7 | Deathguard's Cloak (20068) | 15.8 |  |  |  | 15.8 | 15.6 | 15.9 | top |  |
| 8 | Drape of the Black Thorn (278215) | 13.2 |  |  |  | 13.2 | 13.0 | 13.3 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 12.2 |  |  |  | 12.2 | 12.0 | 12.3 | top |  |
| 10 | Blackveil Cape (11626) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top, guide |  |
| 11 | Cloak of the Verdant Conclave (278446) | 11.2 |  |  |  | 11.2 | 11.8 | 11.8 | top |  |
| 12 | Shifting Cloak (18511) | 11.7 |  |  |  | 11.7 | 11.5 | 11.8 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top, guide |  |
| 14 | Master's Cloak of the Tiger (10249, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 15 | Adventurer's Cape of the Tiger (10258, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 16 | Masterwork Cape of the Tiger (10267, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 17 | Supreme Cape of the Tiger (15437, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 18 | Predator's Shroud (287044) | 10.5 |  |  |  | 10.5 | 10.3 | 10.5 | top |  |
| 19 | Windserpent Scaled Cloak (284866) | 9.5 |  |  |  | 9.5 | 10.5 | 9.6 | top |  |
| 20 | Blisterbane Wrap (12552) | 10.2 |  |  |  | 10.2 | 10.0 | 10.3 | top |  |
| 23 | Dark Phantom Cape (13122) | 10.1 |  |  |  | 10.1 | 9.9 | 10.1 | top |  |
| 25 | Horseman's Unyielding Shroud (284100) | 10.0 |  |  |  | 10.0 | 9.9 | 10.1 | unvalued: set not in the sim |  |

## chest (25 of 1203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Chestpiece (280879) | 34.9 |  |  | 5.8 | 40.7 | 43.3 | 40.8 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Dawn Armor (252483) | 38.1 |  |  |  | 38.1 | 39.6 | 38.3 | top, current |  |
| 3 | Scarletfang Vest (278935) | 34.4 |  |  |  | 34.4 | 38.1 | 34.5 | top |  |
| 4 | Breastplate of Bloodthirst (12757) | 32.6 |  |  |  | 32.6 | 34.2 | 32.7 | top |  |
| 5 | Timbermaw Tunic (252484) | 32.8 |  |  |  | 32.8 | 32.3 | 33.0 | top, guide |  |
| 6 | Shadowcraft Tunic (16721) | 22.5 |  |  | 6.2 | 28.6 | 29.9 | 28.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Vest of the Lightless Sky (278509) | 29.7 |  |  |  | 29.7 | 29.1 | 29.8 | top |  |
| 8 | Stormshroud Armor (15056) | 15.1 |  |  | 14.4 | 29.5 | 29.3 | 29.6 | top |  |
| 9 | Tunic of the Restless (278449) | 26.6 |  |  |  | 26.6 | 28.3 | 26.7 | top |  |
| 10 | Cadaverous Armor (14637) | 21.7 |  |  | 2.5 | 24.2 | 23.8 | 24.3 | top |  |
| 11 | Nightbrace Tunic (12603) | 22.1 |  |  |  | 22.1 | 21.8 | 22.3 | top |  |
| 12 | Defias Enforcer's Chest (287020) | 20.8 |  |  |  | 20.8 | 20.4 | 20.9 | top, unvalued: set not in the sim |  |
| 13 | Mighty Tunic of Power (10151, suffix 1575) | 20.6 |  |  |  | 20.6 | 20.3 | 20.7 | top |  |
| 14 | Adventurer's Tunic of Power (10264, suffix 1575) | 20.6 |  |  |  | 20.6 | 20.3 | 20.7 | top |  |
| 15 | Supreme Breastplate of Power (15442, suffix 1575) | 20.6 |  |  |  | 20.6 | 20.3 | 20.7 | top |  |
| 16 | Tombstone Breastplate (13944) | 20.3 |  |  |  | 20.3 | 20.0 | 20.5 | top, guide |  |
| 17 | Nightshade Tunic of the Tiger (10220, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.5 | top |  |
| 18 | Grand Breastplate of Power (15195, suffix 1574) | 19.9 |  |  |  | 19.9 | 19.6 | 20.0 | top |  |
| 19 | Peerless Armor of Power (15433, suffix 1574) | 19.9 |  |  |  | 19.9 | 19.6 | 20.0 | top |  |
| 21 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 18.5 |  |  |  | 18.5 | 18.2 | 18.6 | top |  |
| 48 | Wildheart Vest (16706) | 0.7 |  |  | 8.0 | 8.7 | 8.6 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Robe (16700) | 1.2 |  |  | 0.3 | 1.5 | 1.5 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Robes (16688) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Robe (16690) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (25 of 674 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 17.5 |  |  |  | 17.5 | 17.1 | 17.5 | top | yes |
| 2 | Bands of the Abyss (278435) | 16.9 |  |  |  | 16.9 | 16.6 | 17.0 | top |  |
| 3 | Shadowcraft Bracers (16710) | 10.4 |  |  | 6.2 | 16.5 | 16.3 | 16.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Darkmantle Bracers (226830) | 10.5 |  |  | 5.7 | 16.2 | 16.0 | 16.2 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Bracers of the Eclipse (18375) | 15.6 |  |  |  | 15.6 | 15.3 | 15.7 | top, guide |  |
| 6 | Forest Stalker's Bracers (19589) | 15.3 |  |  |  | 15.3 | 15.0 | 15.4 | top |  |
| 7 | Astral Bindings (278300) | 13.7 |  |  |  | 13.7 | 14.3 | 14.3 | top |  |
| 8 | Deepfury Bracers (13120) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top, guide |  |
| 9 | Mighty Armsplints of the Tiger (10147, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 10 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 11 | Supreme Bracers of the Tiger (15436, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 12 | Warpwood Bracers (270124) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 13 | Wristguards of Renown (22204) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | top, guide |  |
| 14 | Nightshade Armguards of Power (10223, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.5 | 10.7 | top |  |
| 15 | Darkwater Bracers of Power (10800, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.5 | 10.7 | top |  |
| 16 | Cinderhide Armsplints of Power (11764, suffix 1561) | 10.6 |  |  |  | 10.6 | 10.5 | 10.7 | top |  |
| 17 | Wildheart Bracers (16714) | 2.2 |  |  | 8.0 | 10.1 | 10.1 | 10.2 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Blackmist Armguards (12966) | 8.1 |  |  |  | 8.1 | 10.1 | 8.1 | top, guide |  |
| 19 | Grand Armguards of Power (15188, suffix 1560) | 9.9 |  |  |  | 9.9 | 9.8 | 10.0 | top |  |
| 20 | Peerless Bracers of Power (15425, suffix 1560) | 9.9 |  |  |  | 9.9 | 9.8 | 10.0 | top |  |
| 21 | Black Court Bindings (279047) | 7.8 |  |  |  | 7.8 | 9.8 | 7.9 | top |  |
| 22 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | top |  |
| 51 | Dreadmist Bracers (16703) | 0.6 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Magister's Bindings (16683) | 0.5 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Devout Bracers (16697) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (25 of 902 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 13.2 |  |  | 14.4 | 27.6 | 29.6 | 27.6 | top, guide |  |
| 2 | Grimstitch Gloves (280875) | 23.3 |  |  | 5.8 | 29.1 | 28.7 | 29.2 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 3 | Gloves of Stolen Divinity (280209) | 26.5 |  |  |  | 26.5 | 26.0 | 26.6 | top |  |
| 4 | Darkmantle Grips (226828) | 18.7 |  |  | 5.7 | 24.5 | 24.1 | 24.5 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Devilsaur Gauntlets (15063) | 17.8 |  |  | 5.6 | 23.4 | 23.2 | 23.5 | top, guide |  |
| 6 | Raider Gloves (272099) | 23.1 |  |  |  | 23.1 | 22.6 | 23.2 | top |  |
| 7 | Grimstitch Gloves (273929) | 20.8 |  |  |  | 20.8 | 20.5 | 21.0 | top |  |
| 8 | Raider Gloves (272100) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 9 | Shadowcraft Gloves (16712) | 13.4 |  |  | 6.2 | 19.5 | 19.3 | 19.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Cadaverous Gloves (14640) | 15.9 |  |  | 2.5 | 18.5 | 18.2 | 18.5 | top |  |
| 11 | Timbermaw Brawlers (19049) | 18.1 |  |  |  | 18.1 | 17.8 | 18.2 | top, guide |  |
| 12 | Godhunter Grips (278390) | 16.8 |  |  |  | 16.8 | 16.5 | 16.9 | top |  |
| 13 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 15.7 |  |  |  | 15.7 | 15.4 | 15.7 | top |  |
| 14 | Skul's Fingerbone Claws (13395) | 15.3 |  |  |  | 15.3 | 15.0 | 15.3 | top |  |
| 15 | Studded Timbermaw Brawlers (227809) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 16 | Gloves of Bitter Service (278464) | 13.3 |  |  |  | 13.3 | 15.2 | 13.3 | top |  |
| 17 | Adventurer's Gloves of Power (10260, suffix 1567) | 14.9 |  |  |  | 14.9 | 14.7 | 15.0 | top |  |
| 18 | Supreme Gloves of Power (15438, suffix 1567) | 14.9 |  |  |  | 14.9 | 14.7 | 15.0 | top |  |
| 19 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 14.6 |  |  |  | 14.6 | 14.3 | 14.7 | top |  |
| 20 | Panic Hands (260211) | 14.4 |  |  |  | 14.4 | 14.1 | 14.5 | top |  |
| 21 | Grand Gauntlets of Power (15192, suffix 1566) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top |  |
| 58 | Dreadmist Wraps (16705) | 6.1 |  |  | 0.3 | 6.4 | 8.5 | 6.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Gloves (16717) | 0.2 |  |  | 8.0 | 8.2 | 8.2 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Gloves (16684) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Gloves (16692) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (25 of 753 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 25.8 |  |  |  | 25.8 | 29.6 | 25.8 | top, guide | yes |
| 2 | Moonsplitter Cord (278308) | 24.7 |  |  |  | 24.7 | 24.2 | 24.8 | top |  |
| 3 | Defiler's Leather Girdle (20190) | 19.9 |  |  | 2.4 | 22.3 | 22.0 | 22.4 | top |  |
| 4 | Ferocity of the Timbermaw (227805) | 22.1 |  |  |  | 22.1 | 21.7 | 22.2 | top |  |
| 5 | Darkmantle Belt (226832) | 15.9 |  |  | 5.7 | 21.6 | 21.3 | 21.7 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Winterhide Cinch (278616) | 20.8 |  |  |  | 20.8 | 21.2 | 21.5 | top |  |
| 7 | Shadowcraft Belt (16713) | 13.4 |  |  | 6.2 | 19.5 | 19.3 | 19.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Might of the Timbermaw (19044) | 18.1 |  |  |  | 18.1 | 17.8 | 18.2 | top, guide |  |
| 9 | Cadaverous Belt (14636) | 14.6 |  |  | 2.5 | 17.2 | 16.9 | 17.2 | top |  |
| 10 | Belt of the Trickster (22325) | 15.1 |  |  |  | 15.1 | 14.8 | 15.2 | top, guide |  |
| 11 | Defiler's Leather Girdle (20193) | 14.9 |  |  |  | 14.9 | 14.7 | 15.0 | top |  |
| 12 | Adventurer's Belt of the Tiger (10259, suffix 706) | 14.6 |  |  |  | 14.6 | 14.3 | 14.7 | top |  |
| 13 | Cloudrunner Girdle (13252) | 14.6 |  |  |  | 14.6 | 14.3 | 14.7 | top, guide |  |
| 14 | Supreme Sash of the Tiger (15434, suffix 706) | 14.6 |  |  |  | 14.6 | 14.3 | 14.7 | top |  |
| 15 | Skulker's Leather Waistguard (252474) | 14.6 |  |  |  | 14.6 | 14.3 | 14.6 | top, guide |  |
| 16 | Belt of Shadows (260196) | 14.2 |  |  |  | 14.2 | 13.9 | 14.3 | top |  |
| 17 | Girdle of Beastial Fury (11686) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top |  |
| 18 | Prowler's Leather Waistguard (252473) | 14.0 |  |  |  | 14.0 | 13.7 | 14.1 | top |  |
| 19 | Mighty Girdle of the Tiger (10145, suffix 705) | 13.9 |  |  |  | 13.9 | 13.7 | 14.0 | top |  |
| 20 | Nightshade Girdle of the Tiger (10221, suffix 705) | 13.9 |  |  |  | 13.9 | 13.7 | 14.0 | top |  |
| 46 | Wildheart Belt (16716) | 0.5 |  |  | 8.0 | 8.5 | 8.5 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Defiler's Lizardhide Girdle (20171) | 7.8 |  |  | 0.2 | 8.1 | 7.9 | 8.1 | set partner |  |
| 73 | Dreadmist Belt (16702) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Belt (16685) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (24 of 991 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 30.0 |  |  | 5.8 | 35.8 | 38.7 | 35.8 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Pants (273928) | 28.3 |  |  |  | 28.3 | 31.0 | 28.3 | top |  |
| 3 | Devilsaur Leggings (15062) | 24.3 |  |  | 5.6 | 29.9 | 29.6 | 30.1 | top, guide |  |
| 4 | Stormshroud Pants (15057) | 15.1 |  |  | 14.4 | 29.5 | 29.3 | 29.6 | top, guide |  |
| 5 | Plaguehound Leggings (18736) | 26.1 |  |  |  | 26.1 | 27.8 | 26.2 | top, guide |  |
| 6 | Outrider's Leather Pants (22740) | 27.4 |  |  |  | 27.4 | 26.9 | 27.5 | top |  |
| 7 | Darkmantle Pants (226827) | 20.8 |  |  | 5.7 | 26.6 | 27.2 | 26.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 8 | Nightsaber Leggings (279488) | 24.8 |  |  |  | 24.8 | 26.5 | 24.9 | top |  |
| 9 | Dusksong Dungarees (278294) | 25.8 |  |  |  | 25.8 | 25.3 | 25.9 | top |  |
| 10 | Greatbear Legguards (278958) | 24.6 |  |  |  | 24.6 | 25.0 | 25.3 | top |  |
| 11 | Warbear Woolies (15065) | 23.7 |  |  |  | 23.7 | 23.3 | 23.8 | top |  |
| 12 | Shadowcraft Pants (16709) | 17.3 |  |  | 6.2 | 23.5 | 23.1 | 23.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Blademaster Leggings (12963) | 21.7 |  |  |  | 21.7 | 23.5 | 21.8 | top, guide |  |
| 14 | Cadaverous Leggings (14638) | 19.1 |  |  | 2.5 | 21.6 | 21.3 | 21.7 | top |  |
| 15 | Defias Enforcer's Legguards (276746) | 19.1 |  |  |  | 19.1 | 20.9 | 19.1 | top, guide: set not in the sim |  |
| 16 | Adventurer's Legguards of Power (10262, suffix 1575) | 20.6 |  |  |  | 20.6 | 20.3 | 20.7 | top |  |
| 17 | Mighty Leggings of the Tiger (10152, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.5 | top |  |
| 18 | Supreme Leggings of the Tiger (15440, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.5 | top |  |
| 19 | Nightshade Leggings of Power (10227, suffix 1574) | 19.9 |  |  |  | 19.9 | 19.6 | 20.0 | top |  |
| 20 | Grand Legguards of Power (15194, suffix 1574) | 19.9 |  |  |  | 19.9 | 19.6 | 20.0 | top |  |
| 40 | Wildheart Kilt (16719) | 5.7 |  |  | 8.0 | 13.7 | 13.6 | 13.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Leggings (16687) | 5.9 |  |  | 0.3 | 6.2 | 8.1 | 6.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Leggings (16699) | 1.2 |  |  | 0.3 | 1.5 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Skirt (16694) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (30 of 821 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 22.8 |  |  | 5.8 | 28.6 | 30.8 | 28.7 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkmantle Footpads (226831) | 20.6 |  |  | 5.7 | 26.4 | 27.5 | 26.4 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Stillwater Striders (278930) | 24.3 |  |  |  | 24.3 | 23.9 | 24.4 | top |  |
| 4 | Grimstitch Boots (273931) | 20.8 |  |  |  | 20.8 | 22.8 | 20.9 | top |  |
| 5 | Shadowcraft Boots (16711) | 16.2 |  |  | 6.2 | 22.3 | 22.6 | 22.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Foreststalker Treads (278480) | 20.4 |  |  |  | 20.4 | 20.0 | 20.5 | top |  |
| 7 | Grovewalker Treads (278211) | 19.4 |  |  |  | 19.4 | 19.1 | 19.5 | top |  |
| 8 | Drudge Boots (21532) | 17.3 |  |  |  | 17.3 | 17.0 | 17.4 | top |  |
| 9 | Dunestalker's Boots (20715) | 16.7 |  |  |  | 16.7 | 16.4 | 16.8 | top |  |
| 10 | Defiler's Leather Boots (20186) | 14.3 |  |  | 2.4 | 16.7 | 16.5 | 16.8 | top |  |
| 11 | Swiftwalker Boots (12553) | 16.4 |  |  |  | 16.4 | 16.1 | 16.5 | top, guide |  |
| 12 | Mongoose Boots (18506) | 15.8 |  |  |  | 15.8 | 15.5 | 15.9 | top, guide |  |
| 13 | Apprentice's Protective Treads (280078) | 15.4 |  |  |  | 15.4 | 15.1 | 15.5 | top |  |
| 14 | Ashleaf Treads (278409) | 13.0 |  |  |  | 13.0 | 15.2 | 13.1 | top |  |
| 15 | Supreme Shoes of the Tiger (15435, suffix 708) | 15.0 |  |  |  | 15.0 | 14.7 | 15.1 | top |  |
| 16 | Mighty Boots of Power (10146, suffix 1567) | 14.9 |  |  |  | 14.9 | 14.7 | 15.0 | top |  |
| 17 | Adventurer's Boots of Power (10257, suffix 1567) | 14.9 |  |  |  | 14.9 | 14.7 | 15.0 | top |  |
| 18 | Pads of the Dread Wolf (13210) | 14.7 |  |  |  | 14.7 | 14.5 | 14.8 | top, guide |  |
| 19 | Summitrider Footpads (278274) | 10.9 |  |  |  | 10.9 | 14.6 | 10.9 | top |  |
| 20 | Boots of Hidden Tracks (278503) | 14.4 |  |  |  | 14.4 | 14.1 | 14.5 | top |  |
| 21 | Nightshade Boots of Power (10222, suffix 1566) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top |  |
| 22 | Grand Boots of Power (15189, suffix 1566) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | top |  |
| 34 | Defiler's Lizardhide Boots (20167) | 11.6 |  |  | 0.2 | 11.9 | 11.7 | 11.9 | set partner |  |
| 38 | Cadaverous Walkers (14641) | 9.2 |  |  | 2.5 | 11.8 | 11.6 | 11.8 | set partner |  |
| 44 | Defias Enforcer's Prowlers (287021) | 10.5 |  |  |  | 10.5 | 10.3 | 10.6 | unvalued: set not in the sim |  |
| 58 | Wildheart Boots (16715) | 0.6 |  |  | 8.0 | 8.6 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Sandals (16704) | 1.1 |  |  | 0.3 | 1.4 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Sandals (16691) | 0.5 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormcloth Boots (10039) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## finger (27 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 17.6 |  |  |  | 17.6 | 20.6 | 17.7 | top |  |
| 2 | Loop of Lingering Echoes (278433) | 20.3 |  |  |  | 20.3 | 20.0 | 20.5 | top | yes |
| 3 | Don Julio's Band (19325) | 18.5 |  |  |  | 18.5 | 20.4 | 18.6 | top, current | yes |
| 4 | Warden's Signet of Ferocity (275981) | 18.2 |  |  |  | 18.2 | 20.1 | 18.2 | top, guide |  |
| 5 | Watcher's Signet of Ferocity (275976) | 16.7 |  |  |  | 16.7 | 18.6 | 16.8 | top |  |
| 6 | Cutthroat's Signet (272408) | 15.3 |  |  |  | 15.3 | 17.2 | 15.4 | top, current |  |
| 7 | Tracker's Signet of Ferocity (275972) | 14.5 |  |  |  | 14.5 | 16.5 | 14.6 | top |  |
| 8 | Band of the Better Half (284716) | 15.5 |  |  |  | 15.5 | 16.3 | 16.3 | top, unvalued: set not in the sim |  |
| 9 | Initiate's Signet of Ferocity (275968) | 13.1 |  |  |  | 13.1 | 15.0 | 13.1 | top |  |
| 10 | Blackstone Ring (17713) | 12.9 |  |  |  | 12.9 | 14.9 | 13.0 | top, guide |  |
| 11 | Ring of Violet Diamonds (278921) | 14.1 |  |  |  | 14.1 | 14.7 | 14.8 | top |  |
| 12 | Tarnished Elven Ring (18500) | 12.4 |  |  |  | 12.4 | 14.3 | 12.4 | top, guide |  |
| 13 | Ring of Last Light (278311) | 13.9 |  |  |  | 13.9 | 13.7 | 14.0 | top |  |
| 14 | Legionnaire's Band (19510) | 12.5 |  |  |  | 12.5 | 12.2 | 12.5 | top |  |
| 15 | Painweaver Band (13098) | 12.1 |  |  |  | 12.1 | 12.0 | 12.2 | top, guide |  |
| 16 | Opal Ring of the Tiger (11980, suffix 699) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | top |  |
| 17 | Prismatic Band of Power (12017, suffix 1562) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 17 | Prismatic Band of the Tiger (12017, suffix 697) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 18 | Magma Forged Band (22255) | 11.1 |  |  |  | 11.1 | 10.9 | 11.2 | top |  |
| 21 | Granite Ring of the Tiger (12005, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 22 | Jungle Ring of the Tiger (12016, suffix 696) | 10.7 |  |  |  | 10.7 | 10.5 | 10.8 | top |  |
| 40 | Signet of the Soulless Rider (284102) | 8.4 |  |  |  | 8.4 | 9.3 | 8.4 | unvalued: set not in the sim |  |
| 45 | Venomvessel Ring (280015) | 6.6 |  |  |  | 6.6 | 8.8 | 6.6 | guide |  |
| 47 | Rune Band of Wizardry (22339) | 6.6 |  |  |  | 6.6 | 8.6 | 6.6 | guide |  |
| 52 | Don Mauricio's Band of Domination (22433) | 8.5 |  |  |  | 8.5 | 8.4 | 8.6 | guide |  |
| 66 | Ring of Demonic Guile (18314) | 5.6 |  |  |  | 5.6 | 7.7 | 5.6 | guide |  |
| 154 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | top, current | yes |
| 3 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.5 |  |  | 14.5 | 14.5 | 14.5 | top |  |
| 4 | Blackhand's Breadth (13965) | 7.6 | 6.7 |  |  | 14.2 | 14.1 | 14.3 | top, guide |  |
| 5 | Behemoth Bones (280065) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 6 | Hand of Justice (11815) | 4.3 | 7.8 |  |  | 12.1 | 12.0 | 12.1 | top, guide |  |
| 7 | Counterattack Lodestone (18537) | 10.6 |  |  |  | 10.6 | 10.5 | 10.7 | top, guide |  |
| 8 | The Hanging Thread (278939) | 10.6 |  |  |  | 10.6 | 10.5 | 10.7 | top |  |
| 9 | Rune of the Guard Captain (19120) | 8.9 |  |  |  | 8.9 | 10.3 | 8.9 | top |  |
| 10 | Prism of Duality (278304) | 6.7 |  |  |  | 6.7 | 9.2 | 6.7 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 7.3 | 0.4 |  |  | 7.8 | 8.6 | 8.4 | top, guide |  |
| 12 | Flamebreak Talisman (280071) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 14 | Smolderweb's Eye (13213) | 5.6 |  |  |  | 5.6 | 7.7 | 5.6 | top, guide |  |
| 15 | Royal Seal of Eldre'Thalas (18465) | 5.6 |  |  |  | 5.6 | 7.7 | 5.6 | top |  |
| 16 | Thaelemaches' Talisman (276337) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | top, guide |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 18 | Winds of Tanaris (286556) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 25 | Cannonball Runner (13382) | 2.8 |  |  |  | 2.8 | 3.8 | 2.8 | guide: unmodelled use |  |
| 32 | Infernal Lasso (219345) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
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

## mainhand (23 of 169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 20.7 |  |  | 20.7 | 20.7 | 20.7 | top, current | yes |
| 2 | Heartseeker (12783) | 10.3 |  | -6.2 |  | 4.0 | 3.9 | 4.1 | top, guide |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 5.9 |  | -5.4 |  | 0.5 | 2.5 | 0.4 | top |  |
| 4 | Glacial Blade (19099) | 6.7 | 2.3 | -10.5 |  | -1.5 | -1.6 | -1.4 | top |  |
| 5 | The Lobotomizer (19324) | 0.0 | 5.5 | -7.7 |  | -2.2 | -2.2 | -2.2 | top, guide |  |
| 6 | Tooth of the Matriarch (280021) | 10.5 |  | -13.2 |  | -2.7 | -2.8 | -2.6 | top, guide |  |
| 7 | Scout's Blade (19542) | 8.9 |  | -12.9 |  | -3.9 | -4.1 | -3.9 | top |  |
| 8 | Shadowblade (2163) | 9.0 | 5.4 | -21.3 |  | -6.9 | -4.9 | -6.9 | top |  |
| 9 | Specter's Blade (18758) | 8.5 |  | -16.0 |  | -7.5 | -7.6 | -7.4 | top |  |
| 10 | Barman Shanker (12791) | 0.0 | 3.9 | -17.1 |  | -13.2 | -13.2 | -13.2 | top |  |
| 11 | King Mosh's Tooth (286613) | 12.0 |  | -26.0 |  | -14.0 | -14.2 | -13.9 | top |  |
| 12 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 8.6 |  | -23.8 |  | -15.2 | -15.3 | -15.1 | top |  |
| 13 | Keris of Zul'Serak (12582) | 0.0 | 2.0 | -20.4 |  | -18.4 | -18.4 | -18.4 | top |  |
| 14 | Alcor's Sunrazor (14555) | 0.0 | 7.2 | -26.5 |  | -19.3 | -19.3 | -19.3 | top, guide |  |
| 15 | Scarlet Kris (5267) | 7.1 |  | -27.0 |  | -19.9 | -20.0 | -19.9 | top |  |
| 16 | The Shadowfoot Stabber (24222) | 6.7 |  | -27.0 |  | -20.3 | -20.4 | -20.3 | top |  |
| 17 | Demon Blade of Power (15246, suffix 1558) | 8.5 |  | -29.0 |  | -20.4 | -20.6 | -20.4 | top |  |
| 18 | Darrowspike (13984) | 0.0 | 6.4 | -26.8 |  | -20.4 | -20.4 | -20.4 | top |  |
| 19 | Bonescraper (13368) | 10.6 |  | -34.4 |  | -23.8 | -23.9 | -23.7 | top, guide |  |
| 20 | Dustwallow Dirk (279474) | 4.4 |  | -29.0 |  | -24.6 | -24.7 | -24.6 | top |  |
| 31 | Pip's Skinner (12709) | 7.1 |  | -38.5 |  | -31.4 | -31.5 | -31.3 | guide |  |
| 35 | Enchanted Azsharite Felbane Dagger (10697) | 6.4 |  | -44.0 |  | -37.6 | -37.7 | -37.6 | unvalued: unmodelled use |  |
| 47 | Julie's Dagger (6660) | 0.0 |  | -51.2 |  | -51.2 | -51.2 | -51.2 | unvalued: unmodelled chance on hit |  |

## offhand (31 of 602 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 5.4 |  |  |  | 5.4 | 5.7 | 5.7 | top, current | yes |
| 2 | Eskhandar's Left Claw (18202) | 8.2 | 2.4 | -7.9 | 2.5 | 5.2 | 5.0 | 5.2 | top |  |
| 3 | Felstriker (12590) | 0.0 | 33.9 | -31.3 |  | 2.6 | 2.6 | 2.6 | top, current |  |
| 4 | Bonescraper (13368) | 10.6 |  | -9.6 |  | 1.0 | 0.9 | 1.1 | top, guide |  |
| 5 | Alcor's Sunrazor (14555) | 0.0 | 4.1 | -3.9 |  | 0.3 | 0.3 | 0.3 | top, guide |  |
| 6 | Flurry Axe (871) | 0.0 | 11.6 | -12.0 |  | -0.4 | -0.4 | -0.4 | top, guide |  |
| 7 | Secare'alas, Edge of Shattering Skies (278461) | 5.9 |  | -9.0 |  | -3.1 | -1.0 | -3.1 | top |  |
| 8 | Lefty's Brass Knuckle (22317) | 11.3 |  | -12.8 |  | -1.5 | -1.7 | -1.5 | top |  |
| 9 | King Mosh's Tooth (286613) | 12.0 |  | -13.6 |  | -1.5 | -1.8 | -1.5 | top |  |
| 10 | Tooth of the Matriarch (280021) | 10.5 |  | -12.2 |  | -1.7 | -1.9 | -1.6 | top, guide |  |
| 11 | Bone Slicing Hatchet (18737) | 8.9 |  | -10.8 |  | -1.9 | -2.1 | -1.8 | top |  |
| 12 | Frightalon (14024) | 7.1 |  | -10.0 |  | -2.9 | -3.1 | -2.9 | top |  |
| 13 | Talon of Tor'Rel (280012) | 5.9 |  | -9.3 |  | -3.4 | -3.5 | -3.4 | top, guide |  |
| 14 | Scarlet Kris (5267) | 7.1 |  | -10.6 |  | -3.5 | -3.7 | -3.5 | top |  |
| 15 | Scout's Blade (19542) | 8.9 |  | -12.5 |  | -3.5 | -3.7 | -3.5 | top |  |
| 16 | Shadowblade (2163) | 9.0 | 2.8 | -18.2 |  | -6.5 | -4.4 | -6.5 | top |  |
| 17 | The Jaw Breaker (22322) | 9.7 |  | -14.5 |  | -4.9 | -5.0 | -4.8 | top |  |
| 18 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 8.6 |  | -14.5 |  | -5.9 | -6.1 | -5.9 | top |  |
| 19 | Mirah's Song (15806) | 9.6 |  | -15.6 |  | -6.0 | -6.1 | -5.9 | top, guide |  |
| 20 | Ironwood Blade (279259) | 9.2 |  | -17.5 |  | -8.3 | -6.3 | -8.3 | top, guide |  |
| 21 | Greenhammer (279261) | 11.4 |  | -19.8 |  | -8.4 | -6.4 | -8.4 | guide |  |
| 22 | Darrowspike (13984) | 0.0 | 3.5 | -10.4 |  | -6.9 | -6.9 | -6.9 | top |  |
| 26 | Heartseeker (12783) | 10.3 |  | -17.4 |  | -7.2 | -7.3 | -7.1 | guide |  |
| 29 | Enchanted Azsharite Felbane Dagger (10697) | 6.4 |  | -14.1 |  | -7.7 | -7.8 | -7.6 | unvalued: unmodelled use |  |
| 39 | Julie's Dagger (6660) | 0.0 |  | -9.5 |  | -9.5 | -9.5 | -9.5 | unvalued: unmodelled chance on hit |  |
| 60 | The Lobotomizer (19324) | 0.0 | 2.7 | -15.4 |  | -12.7 | -12.7 | -12.7 | guide |  |
| 69 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -14.5 |  | -14.5 | -14.5 | -14.5 | guide |  |
| 93 | Hurd Smasher (13198) | 0.0 |  | -18.6 |  | -18.6 | -18.6 | -18.6 | unvalued: unmodelled chance on hit |  |
| 106 | Jang'thraze the Protector (9380) | 0.0 |  | -20.0 |  | -20.0 | -20.0 | -20.0 | unvalued: unmodelled use, chance on hit |  |
| 115 | Fist of the Damned (10804) | 0.0 |  | -21.2 |  | -21.2 | -21.2 | -21.2 | unvalued: unmodelled chance on hit |  |
| 139 | Serenity (12781) | 0.0 |  | -28.0 |  | -28.0 | -28.0 | -28.0 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 10.8 |  |  |  | 10.8 | 12.8 | 10.8 | top | yes |
| 2 | Wraithfang Knives (278260) | 9.4 |  |  |  | 9.4 | 11.4 | 9.4 | top |  |
| 3 | Satyr's Bow (18323) | 7.0 |  |  |  | 7.0 | 9.1 | 7.0 | top, guide |  |
| 4 | Deep Jungle Rifle (280020) | 8.0 |  |  |  | 8.0 | 8.9 | 8.0 | top, guide |  |
| 5 | Blackcrow (12651) | 7.1 |  |  |  | 7.1 | 8.9 | 7.1 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 8.5 |  |  |  | 8.5 | 8.4 | 8.5 | top, current |  |
| 7 | Bloodseeker (19107) | 7.9 |  |  |  | 7.9 | 7.8 | 7.9 | top, guide |  |
| 8 | Riphook (12653) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 9 | Ancient Bone Bow (18680) | 7.4 |  |  |  | 7.4 | 7.3 | 7.4 | top |  |
| 10 | Assassin's Throwing Axe (21135) | 7.4 |  |  |  | 7.4 | 7.3 | 7.4 | top |  |
| 11 | Escape Plan (287026) | 7.4 |  |  |  | 7.4 | 7.3 | 7.4 | top |  |
| 12 | Crystal Slugthrower (20722) | 7.2 |  |  |  | 7.2 | 7.1 | 7.3 | top |  |
| 13 | Eaglehorn Long Bow (13023) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | top |  |
| 14 | Truesight Rifle (280083) | 6.8 |  |  |  | 6.8 | 6.7 | 6.8 | top |  |
| 15 | Guttbuster (13139) | 6.6 |  |  |  | 6.6 | 6.5 | 6.6 | top |  |
| 16 | Archstrike Bow of the Tiger (15289, suffix 684) | 6.4 |  |  |  | 6.4 | 6.3 | 6.5 | top |  |
| 17 | Hawkeye Bow of Power (15296, suffix 1555) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | top |  |
| 18 | Houndmaster's Rifle (11629) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | top |  |
| 19 | Heartseeking Crossbow (13040) | 6.2 |  |  |  | 6.2 | 6.1 | 6.2 | top |  |
| 20 | Blasthorn Bow of Power (15288, suffix 1554) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |

