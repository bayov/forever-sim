# Shortlist: rogue_assassination

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a5646d83fedcf62a4197`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 11.3% (above 8% hit).

Final set: hit 13.7% (above 8% hit).

Weights per point (the six largest):

- current: Crit 6.8287, Expertise 6.1624, Hit 5.4584, Agility 0.5378, Strength 0.3270, AttackPower 0.2919
- below 8% hit: Hit 6.9335, Crit 6.6578, Expertise 5.2579, Agility 0.5253, Strength 0.3137, AttackPower 0.2802
- above 8% hit: Crit 6.7863, Expertise 6.4420, Hit 5.8919, Agility 0.5416, Strength 0.3225, AttackPower 0.2881

## head (28 of 919 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Mask (280877) | 25.9 |  |  | 6.1 | 31.9 | 33.8 | 32.6 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Bloodfang Hood (16908) | 28.5 |  |  |  | 28.5 | 27.7 | 28.5 | top, unvalued: Bloodfang Armor: 5 piece bonus not modelled |  |
| 3 | Mask of Festering Madness (278237) | 21.9 |  |  |  | 21.9 | 23.3 | 22.5 | top |  |
| 4 | Outlaw's Collar (279253) | 22.7 |  |  |  | 22.7 | 22.1 | 22.7 | top, current |  |
| 5 | Mask of the Unforgiven (13404) | 18.2 |  |  |  | 18.2 | 21.0 | 19.1 | top, guide |  |
| 6 | Shadowcraft Cap (16707) | 13.5 |  |  | 6.5 | 20.0 | 19.6 | 20.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Eye of Rend (12587) | 18.5 |  |  |  | 18.5 | 18.8 | 18.6 | top, guide |  |
| 8 | Scarlet Executioner's Guise (284086) | 16.0 |  |  |  | 16.0 | 17.9 | 16.6 | top |  |
| 9 | Supreme Crown of the Tiger (15439, suffix 723) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top |  |
| 10 | Adventurer's Bandana of Power (10261, suffix 1574) | 16.3 |  |  |  | 16.3 | 15.7 | 16.1 | top |  |
| 11 | Ragefury Eyepatch (11735) | 16.0 |  |  |  | 16.0 | 15.6 | 15.9 | top |  |
| 12 | Defias Enforcer's Mask (287019) | 15.7 |  |  |  | 15.7 | 14.4 | 15.8 | top, unvalued: set not in the sim |  |
| 13 | Mighty Helmet of Power (10150, suffix 1573) | 15.8 |  |  |  | 15.8 | 15.1 | 15.6 | top |  |
| 14 | Nightshade Helmet of Power (10226, suffix 1573) | 15.8 |  |  |  | 15.8 | 15.1 | 15.6 | top |  |
| 15 | Grand Crown of Power (15193, suffix 1573) | 15.8 |  |  |  | 15.8 | 15.1 | 15.6 | top |  |
| 16 | Deathmaw's Guise (282049) | 15.7 |  |  |  | 15.7 | 15.3 | 15.7 | top |  |
| 17 | Helm of Fire (8348) | 9.5 | 5.9 |  |  | 15.5 | 15.2 | 15.5 | top |  |
| 18 | Peerless Headband of Power (15430, suffix 1572) | 15.2 |  |  |  | 15.2 | 14.6 | 15.0 | top |  |
| 19 | Grovekeeper Antlers (280992) | 15.2 |  |  |  | 15.2 | 14.7 | 15.1 | top, unvalued: set not in the sim |  |
| 20 | Mask of the Dreadmother (278936) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 38 | Wildheart Cowl (16720) | 2.6 |  |  | 7.8 | 10.5 | 10.4 | 10.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Grovekeeper Cowl (280998) | 7.4 |  |  |  | 7.4 | 8.7 | 7.8 | unvalued: set not in the sim |  |
| 67 | Grovekeeper Headdress (280986) | 6.8 |  |  |  | 6.8 | 6.5 | 6.7 | unvalued: set not in the sim |  |
| 75 | Dreadmist Mask (16698) | 1.4 |  |  | 0.4 | 1.8 | 1.7 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Crown (16686) | 1.0 |  |  | 0.4 | 1.4 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Crown (16693) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 125 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (27 of 527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 16.4 |  |  |  | 16.4 | 17.6 | 16.8 | top |  |
| 2 | Seed of Unreason (278271) | 17.3 |  |  |  | 17.3 | 16.7 | 17.2 | top | yes |
| 3 | Mark of Fordring (15411) | 14.4 |  |  |  | 14.4 | 13.9 | 14.3 | top, current |  |
| 4 | Skywarden Pendant (278298) | 12.8 |  |  |  | 12.8 | 14.1 | 13.3 | top |  |
| 5 | Beads of Ogre Might (22150) | 12.7 |  |  |  | 12.7 | 13.9 | 13.1 | top, guide |  |
| 6 | Amulet of the Darkmoon (19491) | 13.9 |  |  |  | 13.9 | 13.5 | 13.9 | top |  |
| 7 | Pendant of Celerity (22340) | 10.8 |  |  |  | 10.8 | 12.2 | 11.3 | top, guide |  |
| 8 | Gorget of Remorse (278475) | 11.5 |  |  |  | 11.5 | 11.6 | 11.8 | top |  |
| 9 | Riptide Pendant (278933) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top |  |
| 10 | Great Bear's Mark (278323) | 10.7 |  |  |  | 10.7 | 9.6 | 10.9 | top |  |
| 11 | Imperial Jewel (11933) | 9.6 |  |  |  | 9.6 | 9.3 | 9.5 | top, guide |  |
| 12 | Horn of Ve'han (275736) | 7.5 |  |  |  | 7.5 | 9.4 | 8.0 | top, guide |  |
| 13 | Prismatic Pendant of Power (12048, suffix 1562) | 9.3 |  |  |  | 9.3 | 9.0 | 9.2 | top |  |
| 14 | Star of Mystaria (12103) | 7.4 |  |  |  | 7.4 | 9.3 | 7.9 | top |  |
| 15 | Will of the Martyr (17044) | 9.1 |  |  |  | 9.1 | 8.8 | 9.0 | top |  |
| 16 | Sentimental Locket (276740) | 7.7 |  |  |  | 7.7 | 9.1 | 8.1 | top, guide |  |
| 17 | Vermilion Necklace of Power (12027, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 18 | Granite Necklace of Power (12036, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 19 | Jungle Necklace of Power (12046, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 20 | Scout's Medallion (19534) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top |  |
| 21 | Quicksilver Pendant of Power (12026, suffix 1560) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | top |  |
| 22 | Obsidian Pendant of Power (12035, suffix 1560) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | top |  |
| 23 | Swamp Pendant of Power (12045, suffix 1560) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | top |  |
| 25 | Evil Eye Pendant (18381) | 8.1 |  |  |  | 8.1 | 7.9 | 8.1 | top |  |
| 80 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 81 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 89 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (28 of 813 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 20.4 |  |  | 6.1 | 26.5 | 25.9 | 26.5 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Shoulders (15058) | 7.3 |  |  | 15.6 | 22.9 | 22.7 | 22.8 | top, guide |  |
| 3 | Darkmantle Spaulders (226826) | 16.0 |  |  | 6.2 | 22.3 | 22.8 | 22.6 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Darkspear Pauldrons (272105) | 21.8 |  |  |  | 21.8 | 21.3 | 21.9 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 19.1 |  |  | 1.9 | 21.0 | 20.3 | 20.9 | top |  |
| 6 | Shadowcraft Spaulders (16708) | 13.3 |  |  | 6.5 | 19.8 | 19.8 | 19.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Grimstitch Spaulders (273930) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 8 | Truestrike Shoulders (12927) | 15.6 |  |  |  | 15.6 | 17.5 | 16.1 | top, guide |  |
| 9 | Spaulders of Lost Paths (278421) | 15.8 |  |  |  | 15.8 | 17.0 | 16.2 | top |  |
| 10 | Twin Fang Mantle (278660) | 16.2 |  |  |  | 16.2 | 16.5 | 16.4 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 15.9 |  |  | 0.4 | 16.3 | 15.7 | 16.2 | top |  |
| 12 | Wyrmhide Spaulders (12082) | 11.7 |  |  |  | 11.7 | 13.8 | 12.3 | top, guide |  |
| 13 | Dark Warder's Pauldrons (22241) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 14 | Death's Clutch (14503) | 12.3 |  |  |  | 12.3 | 12.9 | 12.6 | top, guide |  |
| 15 | Wyrmtongue Shoulders (13358) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top |  |
| 16 | Adventurer's Shoulders of Power (10263, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 17 | Supreme Shoulders of Power (15441, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 18 | Spaulders of the Unseen (13116) | 12.1 |  |  |  | 12.1 | 11.8 | 12.2 | top |  |
| 19 | Defias Enforcer's Shoulderpads (276741) | 12.1 |  |  |  | 12.1 | 11.6 | 11.9 | top, unvalued: set not in the sim |  |
| 20 | Mighty Spaulders of Power (10153, suffix 1566) | 11.7 |  |  |  | 11.7 | 11.2 | 11.5 | top |  |
| 25 | Grovekeeper Mantle (280993) | 10.8 |  |  |  | 10.8 | 10.5 | 10.8 | unvalued: set not in the sim |  |
| 30 | Grovekeeper Spaulders (280987) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | unvalued: set not in the sim |  |
| 39 | Wildheart Spaulders (16718) | 0.8 |  |  | 7.8 | 8.6 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Grovekeeper Shoulderpads (280999) | 2.8 |  |  |  | 2.8 | 2.5 | 2.7 | unvalued: set not in the sim |  |
| 76 | Dreadmist Mantle (16701) | 1.2 |  |  | 0.4 | 1.6 | 1.5 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Magister's Mantle (16689) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Mantle (16695) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (23 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 14.6 |  |  |  | 14.6 | 15.7 | 15.0 | top | yes |
| 2 | Howler's Furs (272414) | 13.9 |  |  |  | 13.9 | 15.1 | 14.3 | top, current |  |
| 3 | Phantom Commander Cloak (278259) | 14.8 |  |  |  | 14.8 | 14.4 | 14.8 | top |  |
| 4 | Eskhandar's Pelt (18204) | 12.9 |  |  |  | 12.9 | 14.1 | 13.2 | top |  |
| 5 | Cape of the Black Baron (13340) | 13.9 |  |  |  | 13.9 | 13.5 | 13.9 | top, guide |  |
| 6 | Omenfur Pelt (278962) | 13.0 |  |  |  | 13.0 | 13.5 | 13.3 | top |  |
| 7 | Deathguard's Cloak (20068) | 13.0 |  |  |  | 13.0 | 12.5 | 12.9 | top |  |
| 8 | Drape of the Black Thorn (278215) | 11.6 |  |  |  | 11.6 | 11.2 | 11.5 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 10.0 |  |  |  | 10.0 | 9.7 | 10.0 | top |  |
| 10 | Blackveil Cape (11626) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, guide |  |
| 11 | Shifting Cloak (18511) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, guide |  |
| 12 | Shadow Prowler's Cloak (22269) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top, guide |  |
| 13 | Astral Veil (278539) | 7.5 |  |  |  | 7.5 | 9.0 | 7.9 | top |  |
| 14 | Decayer's Drape (278270) | 7.6 |  |  |  | 7.6 | 8.9 | 8.0 | top |  |
| 15 | Master's Cloak of Power (10249, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 16 | Adventurer's Cape of Power (10258, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 17 | Masterwork Cape of Power (10267, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 18 | Supreme Cape of Power (15437, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 19 | Windserpent Scaled Cloak (284866) | 8.1 |  |  |  | 8.1 | 8.7 | 8.4 | top |  |
| 20 | Predator's Shroud (287044) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 21 | Horseman's Unyielding Shroud (284100) | 8.4 |  |  |  | 8.4 | 8.0 | 8.3 | top, unvalued: set not in the sim |  |
| 22 | Blisterbane Wrap (12552) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 26 | Elegant Cloak of Power (10212, suffix 1560) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | top |  |

## chest (27 of 1206 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Chestpiece (280879) | 30.3 |  |  | 6.1 | 36.4 | 38.0 | 37.1 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Dawn Armor (252483) | 32.2 |  |  |  | 32.2 | 33.0 | 32.7 | top, current |  |
| 3 | Scarletfang Vest (278935) | 30.3 |  |  |  | 30.3 | 32.6 | 31.2 | top |  |
| 4 | Stormshroud Armor (15056) | 13.7 |  |  | 15.6 | 29.3 | 28.9 | 29.2 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 27.4 |  |  |  | 27.4 | 28.2 | 27.8 | top |  |
| 6 | Timbermaw Tunic (252484) | 27.3 |  |  |  | 27.3 | 26.5 | 27.2 | top, guide |  |
| 7 | Shadowcraft Tunic (16721) | 18.9 |  |  | 6.5 | 25.4 | 26.2 | 25.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 24.9 |  |  |  | 24.9 | 24.1 | 24.8 | top |  |
| 9 | Tunic of the Restless (278449) | 22.4 |  |  |  | 22.4 | 23.5 | 23.0 | top |  |
| 10 | Cadaverous Armor (14637) | 17.9 |  |  | 2.2 | 20.1 | 19.4 | 19.9 | top |  |
| 11 | Nightbrace Tunic (12603) | 18.2 |  |  |  | 18.2 | 17.5 | 18.0 | top |  |
| 12 | Tombstone Breastplate (13944) | 18.0 |  |  |  | 18.0 | 17.5 | 17.9 | top, guide |  |
| 13 | Grovekeeper Leathers (280994) | 17.8 |  |  |  | 17.8 | 17.2 | 17.7 | top, unvalued: set not in the sim |  |
| 14 | Mighty Tunic of Power (10151, suffix 1575) | 16.9 |  |  |  | 16.9 | 16.3 | 16.7 | top |  |
| 15 | Adventurer's Tunic of Power (10264, suffix 1575) | 16.9 |  |  |  | 16.9 | 16.3 | 16.7 | top |  |
| 16 | Supreme Breastplate of Power (15442, suffix 1575) | 16.9 |  |  |  | 16.9 | 16.3 | 16.7 | top |  |
| 17 | Defias Enforcer's Chest (287020) | 16.8 |  |  |  | 16.8 | 16.3 | 16.8 | top, unvalued: set not in the sim |  |
| 18 | Nightshade Tunic of the Tiger (10220, suffix 723) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top |  |
| 19 | Grand Breastplate of Power (15195, suffix 1574) | 16.3 |  |  |  | 16.3 | 15.7 | 16.1 | top |  |
| 20 | Peerless Armor of Power (15433, suffix 1574) | 16.3 |  |  |  | 16.3 | 15.7 | 16.1 | top |  |
| 38 | Grovekeeper Armor (280988) | 12.5 |  |  |  | 12.5 | 12.1 | 12.5 | unvalued: set not in the sim |  |
| 44 | Grovekeeper Vest (281000) | 8.4 |  |  |  | 8.4 | 10.0 | 8.9 | unvalued: set not in the sim |  |
| 48 | Wildheart Vest (16706) | 0.7 |  |  | 7.8 | 8.6 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Robe (16700) | 1.6 |  |  | 0.4 | 1.9 | 1.8 | 1.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Robes (16688) | 1.1 |  |  | 0.4 | 1.4 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Robe (16690) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (24 of 673 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowcraft Bracers (16710) | 8.3 |  |  | 6.5 | 14.8 | 14.6 | 14.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 2 | Darkmantle Bracers (226830) | 8.5 |  |  | 6.2 | 14.7 | 14.5 | 14.7 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Forest Stalker's Bracers (19587) | 14.1 |  |  |  | 14.1 | 13.7 | 14.1 | top | yes |
| 4 | Bands of the Abyss (278435) | 13.8 |  |  |  | 13.8 | 13.4 | 13.8 | top |  |
| 5 | Bracers of the Eclipse (18375) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top, guide |  |
| 6 | Forest Stalker's Bracers (19589) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | top |  |
| 7 | Astral Bindings (278300) | 12.1 |  |  |  | 12.1 | 11.0 | 12.2 | top |  |
| 8 | Wildheart Bracers (16714) | 1.8 |  |  | 7.8 | 9.7 | 9.6 | 9.6 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Deepfury Bracers (13120) | 9.5 |  |  |  | 9.5 | 9.3 | 9.6 | top, guide |  |
| 10 | Black Court Bindings (279047) | 7.8 |  |  |  | 7.8 | 9.1 | 8.2 | top |  |
| 11 | Blackmist Armguards (12966) | 7.6 |  |  |  | 7.6 | 9.0 | 8.0 | top, guide |  |
| 12 | Mighty Armsplints of Power (10147, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 13 | Nightshade Armguards of Power (10223, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 14 | Adventurer's Bracers of Power (10256, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 15 | Darkwater Bracers of Power (10800, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 16 | Cinderhide Armsplints of Power (11764, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 17 | Supreme Bracers of Power (15436, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 18 | Wristguards of Renown (22204) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top, guide |  |
| 19 | Warpwood Bracers (270124) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top |  |
| 20 | Grand Armguards of Power (15188, suffix 1560) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | top |  |
| 21 | Peerless Bracers of Power (15425, suffix 1560) | 8.2 |  |  |  | 8.2 | 7.8 | 8.1 | top |  |
| 48 | Magister's Bindings (16683) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.4 | 1.0 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Devout Bracers (16697) | 0.5 |  |  | 0.4 | 0.9 | 0.8 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (26 of 902 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 12.3 |  |  | 15.6 | 27.9 | 29.2 | 28.3 | top, guide |  |
| 2 | Grimstitch Gloves (280875) | 19.6 |  |  | 6.1 | 25.7 | 25.2 | 25.7 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 3 | Darkmantle Grips (226828) | 15.1 |  |  | 6.2 | 21.3 | 20.9 | 21.4 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Devilsaur Gauntlets (15063) | 15.3 |  |  | 5.5 | 20.8 | 20.3 | 20.6 | top, guide |  |
| 5 | Raider Gloves (272099) | 18.7 |  |  |  | 18.7 | 18.2 | 18.7 | top |  |
| 6 | Grimstitch Gloves (273929) | 17.7 |  |  |  | 17.7 | 17.2 | 17.6 | top |  |
| 7 | Shadowcraft Gloves (16712) | 10.9 |  |  | 6.5 | 17.4 | 17.0 | 17.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Raider Gloves (272100) | 16.1 |  |  |  | 16.1 | 15.6 | 16.1 | top |  |
| 9 | Cadaverous Gloves (14640) | 13.2 |  |  | 2.2 | 15.4 | 14.9 | 15.2 | top |  |
| 10 | Timbermaw Brawlers (19049) | 14.7 |  |  |  | 14.7 | 14.3 | 14.7 | top, guide |  |
| 11 | Godhunter Grips (278390) | 13.8 |  |  |  | 13.8 | 13.3 | 13.7 | top |  |
| 12 | Gloves of Bitter Service (278464) | 11.9 |  |  |  | 11.9 | 13.1 | 12.2 | top |  |
| 13 | Skul's Fingerbone Claws (13395) | 12.6 |  |  |  | 12.6 | 12.1 | 12.5 | top |  |
| 14 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 12.6 |  |  |  | 12.6 | 12.3 | 12.6 | top |  |
| 15 | Studded Timbermaw Brawlers (227809) | 12.5 |  |  |  | 12.5 | 12.0 | 12.4 | top |  |
| 16 | Grovekeeper Gauntlets (280991) | 12.2 |  |  |  | 12.2 | 11.0 | 12.4 | top, unvalued: set not in the sim |  |
| 17 | Adventurer's Gloves of Power (10260, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 18 | Supreme Gloves of Power (15438, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 19 | Gordok's Gloves (18368) | 12.1 |  |  |  | 12.1 | 11.7 | 12.0 | top |  |
| 20 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 21 | Panic Hands (260211) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top |  |
| 41 | Wildheart Gloves (16717) | 0.2 |  |  | 7.8 | 8.1 | 8.1 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Dreadmist Wraps (16705) | 6.0 |  |  | 0.4 | 6.3 | 7.8 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Grovekeeper Grips (281003) | 1.9 |  |  |  | 1.9 | 1.8 | 1.9 | unvalued: set not in the sim |  |
| 84 | Magister's Gloves (16684) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Gloves (16692) | 0.6 |  |  | 0.4 | 1.0 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (26 of 753 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 22.6 |  |  |  | 22.6 | 25.3 | 23.6 | top, current | yes |
| 2 | Moonsplitter Cord (278308) | 21.3 |  |  |  | 21.3 | 20.7 | 21.3 | top |  |
| 3 | Darkmantle Belt (226832) | 12.9 |  |  | 6.2 | 19.1 | 18.8 | 19.1 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Defiler's Leather Girdle (20190) | 17.0 |  |  | 1.9 | 18.9 | 18.3 | 18.7 | top |  |
| 5 | Ferocity of the Timbermaw (227805) | 18.0 |  |  |  | 18.0 | 17.4 | 17.9 | top |  |
| 6 | Winterhide Cinch (278616) | 17.7 |  |  |  | 17.7 | 16.5 | 17.9 | top |  |
| 7 | Shadowcraft Belt (16713) | 10.9 |  |  | 6.5 | 17.4 | 17.0 | 17.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Might of the Timbermaw (19044) | 14.7 |  |  |  | 14.7 | 14.3 | 14.7 | top, guide |  |
| 9 | Cadaverous Belt (14636) | 12.1 |  |  | 2.2 | 14.3 | 13.8 | 14.2 | top |  |
| 10 | Defiler's Leather Girdle (20193) | 12.9 |  |  |  | 12.9 | 12.5 | 12.8 | top |  |
| 11 | Belt of the Trickster (22325) | 12.2 |  |  |  | 12.2 | 11.9 | 12.3 | top, guide |  |
| 12 | Skulker's Leather Waistguard (252474) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | top, guide |  |
| 13 | Adventurer's Belt of the Tiger (10259, suffix 706) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 14 | Cloudrunner Girdle (13252) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top, guide |  |
| 15 | Supreme Sash of the Tiger (15434, suffix 706) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 16 | Girdle of Beastial Fury (11686) | 11.8 |  |  |  | 11.8 | 11.3 | 11.6 | top |  |
| 17 | Belt of Shadows (260196) | 11.5 |  |  |  | 11.5 | 11.1 | 11.5 | top |  |
| 18 | Prowler's Leather Waistguard (252473) | 11.4 |  |  |  | 11.4 | 11.1 | 11.4 | top |  |
| 19 | Cord of Ancient Burden (278497) | 11.4 |  |  |  | 11.4 | 11.0 | 11.4 | top |  |
| 20 | Mighty Girdle of the Tiger (10145, suffix 705) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 23 | Wildkeeper's Cord (278204) | 8.9 |  |  |  | 8.9 | 11.0 | 9.5 | top |  |
| 33 | Wildheart Belt (16716) | 0.6 |  |  | 7.8 | 8.4 | 8.4 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defiler's Lizardhide Girdle (20171) | 7.1 |  |  | 0.4 | 7.5 | 7.3 | 7.5 | set partner |  |
| 71 | Dreadmist Belt (16702) | 1.2 |  |  | 0.4 | 1.6 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Belt (16685) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Belt (16696) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (26 of 993 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 25.9 |  |  | 6.1 | 31.9 | 33.8 | 32.6 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Pants (15057) | 13.7 |  |  | 15.6 | 29.3 | 28.9 | 29.2 | top |  |
| 3 | Devilsaur Leggings (15062) | 20.7 |  |  | 5.5 | 26.2 | 25.4 | 25.9 | top, guide |  |
| 4 | Grimstitch Pants (273928) | 24.4 |  |  |  | 24.4 | 26.1 | 25.0 | top |  |
| 5 | Darkmantle Pants (226827) | 17.3 |  |  | 6.2 | 23.5 | 23.8 | 23.8 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Plaguehound Leggings (18736) | 21.9 |  |  |  | 21.9 | 23.0 | 22.5 | top, guide |  |
| 7 | Outrider's Leather Pants (22740) | 22.9 |  |  |  | 22.9 | 22.3 | 23.0 | top, current |  |
| 8 | Dusksong Dungarees (278294) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 9 | Greatbear Legguards (278958) | 20.9 |  |  |  | 20.9 | 19.5 | 21.2 | top |  |
| 10 | Shadowcraft Pants (16709) | 14.0 |  |  | 6.5 | 20.5 | 20.1 | 20.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Blademaster Leggings (12963) | 19.3 |  |  |  | 19.3 | 20.3 | 19.6 | top, guide |  |
| 12 | Warbear Woolies (15065) | 19.3 |  |  |  | 19.3 | 18.7 | 19.2 | top |  |
| 13 | Cadaverous Leggings (14638) | 15.9 |  |  | 2.2 | 18.1 | 17.4 | 17.9 | top |  |
| 14 | Defias Enforcer's Legguards (276746) | 16.2 |  |  |  | 16.2 | 17.4 | 16.7 | top, guide: set not in the sim |  |
| 15 | Adventurer's Legguards of Power (10262, suffix 1575) | 16.9 |  |  |  | 16.9 | 16.3 | 16.7 | top |  |
| 16 | Mighty Leggings of the Tiger (10152, suffix 723) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top |  |
| 17 | Supreme Leggings of the Tiger (15440, suffix 723) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top |  |
| 18 | Nightshade Leggings of Power (10227, suffix 1574) | 16.3 |  |  |  | 16.3 | 15.7 | 16.1 | top |  |
| 19 | Grand Legguards of Power (15194, suffix 1574) | 16.3 |  |  |  | 16.3 | 15.7 | 16.1 | top |  |
| 20 | Grovekeeper Leggings (280989) | 16.1 |  |  |  | 16.1 | 15.5 | 16.0 | top, unvalued: set not in the sim |  |
| 21 | Grovekeeper Kilt (280995) | 15.5 |  |  |  | 15.5 | 14.9 | 15.4 | unvalued: set not in the sim |  |
| 39 | Wildheart Kilt (16719) | 4.9 |  |  | 7.8 | 12.8 | 12.5 | 12.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Leggings (16687) | 5.8 |  |  | 0.4 | 6.2 | 7.4 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Grovekeeper Trousers (281001) | 2.1 |  |  |  | 2.1 | 2.0 | 2.1 | unvalued: set not in the sim |  |
| 91 | Dreadmist Leggings (16699) | 1.3 |  |  | 0.4 | 1.7 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Skirt (16694) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (31 of 821 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 19.5 |  |  | 6.1 | 25.6 | 27.1 | 26.2 | top, guide: Grimstitch Armor: 3 piece bonus not modelled |  |
| 2 | Darkmantle Footpads (226831) | 17.3 |  |  | 6.2 | 23.5 | 24.2 | 23.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Stillwater Striders (278930) | 20.4 |  |  |  | 20.4 | 19.8 | 20.4 | top | yes |
| 4 | Shadowcraft Boots (16711) | 13.3 |  |  | 6.5 | 19.8 | 19.9 | 20.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Grimstitch Boots (273931) | 17.8 |  |  |  | 17.8 | 19.2 | 18.4 | top |  |
| 6 | Foreststalker Treads (278480) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 7 | Grovewalker Treads (278211) | 15.7 |  |  |  | 15.7 | 15.2 | 15.7 | top |  |
| 8 | Grovekeeper Sandals (280996) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top, unvalued: set not in the sim |  |
| 9 | Drudge Boots (21532) | 14.2 |  |  |  | 14.2 | 13.7 | 14.2 | top |  |
| 10 | Defiler's Leather Boots (20186) | 11.7 |  |  | 1.9 | 13.6 | 13.2 | 13.6 | top |  |
| 11 | Dunestalker's Boots (20715) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 12 | Swiftwalker Boots (12553) | 13.2 |  |  |  | 13.2 | 12.9 | 13.3 | top, guide |  |
| 13 | Summitrider Footpads (278274) | 10.7 |  |  |  | 10.7 | 13.3 | 11.4 | top |  |
| 14 | Apprentice's Protective Treads (280078) | 13.2 |  |  |  | 13.2 | 12.9 | 13.2 | top |  |
| 15 | Mongoose Boots (18506) | 12.7 |  |  |  | 12.7 | 12.4 | 12.8 | top, guide |  |
| 16 | Mighty Boots of Power (10146, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 17 | Adventurer's Boots of Power (10257, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 18 | Supreme Shoes of Power (15435, suffix 1567) | 12.3 |  |  |  | 12.3 | 11.8 | 12.1 | top |  |
| 19 | Pads of the Dread Wolf (13210) | 12.2 |  |  |  | 12.2 | 11.7 | 12.0 | top, guide |  |
| 20 | Boots of Hidden Tracks (278503) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 22 | Grand Boots of Power (15189, suffix 1566) | 11.7 |  |  |  | 11.7 | 11.2 | 11.5 | top |  |
| 24 | Grovekeeper Treads (280990) | 10.4 |  |  |  | 10.4 | 11.3 | 10.6 | unvalued: set not in the sim |  |
| 32 | Defiler's Lizardhide Boots (20167) | 9.6 |  |  | 0.4 | 10.0 | 9.7 | 10.0 | set partner |  |
| 33 | Cadaverous Walkers (14641) | 7.8 |  |  | 2.2 | 10.0 | 9.6 | 9.9 | set partner |  |
| 45 | Defias Enforcer's Prowlers (287021) | 8.8 |  |  |  | 8.8 | 8.4 | 8.7 | unvalued: set not in the sim |  |
| 46 | Wildheart Boots (16715) | 0.6 |  |  | 7.8 | 8.5 | 8.4 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Grovekeeper Stompers (281002) | 6.9 |  |  |  | 6.9 | 8.3 | 7.3 | unvalued: set not in the sim |  |
| 89 | Dreadmist Sandals (16704) | 1.2 |  |  | 0.4 | 1.6 | 1.5 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Boots (16682) | 0.8 |  |  | 0.4 | 1.2 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Sandals (16691) | 0.6 |  |  | 0.4 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## finger (27 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 16.8 |  |  |  | 16.8 | 17.9 | 17.1 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 15.7 |  |  |  | 15.7 | 17.7 | 16.4 | top |  |
| 3 | Loop of Lingering Echoes (278433) | 17.3 |  |  |  | 17.3 | 16.7 | 17.2 | top | yes |
| 4 | Warden's Signet of Ferocity (275981) | 15.9 |  |  |  | 15.9 | 17.0 | 16.2 | top, guide |  |
| 5 | Watcher's Signet of Ferocity (275976) | 14.7 |  |  |  | 14.7 | 15.8 | 15.0 | top |  |
| 6 | Cutthroat's Signet (272408) | 13.3 |  |  |  | 13.3 | 14.6 | 13.8 | top, current |  |
| 7 | Tracker's Signet of Ferocity (275972) | 12.9 |  |  |  | 12.9 | 14.1 | 13.2 | top |  |
| 8 | Band of the Better Half (284716) | 13.7 |  |  |  | 13.7 | 12.3 | 13.9 | top, unvalued: set not in the sim |  |
| 9 | Initiate's Signet of Ferocity (275968) | 11.7 |  |  |  | 11.7 | 12.9 | 12.0 | top |  |
| 10 | Blackstone Ring (17713) | 11.5 |  |  |  | 11.5 | 12.8 | 11.9 | top, guide |  |
| 11 | Ring of Violet Diamonds (278921) | 12.5 |  |  |  | 12.5 | 11.3 | 12.7 | top |  |
| 12 | Tarnished Elven Ring (18500) | 10.8 |  |  |  | 10.8 | 12.2 | 11.3 | top, guide |  |
| 13 | Ring of Last Light (278311) | 12.1 |  |  |  | 12.1 | 11.7 | 12.0 | top |  |
| 14 | Painweaver Band (13098) | 10.7 |  |  |  | 10.7 | 10.3 | 10.6 | top, guide |  |
| 15 | Legionnaire's Band (19510) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top |  |
| 16 | Band of the Bound Wyrm (278395) | 8.0 |  |  |  | 8.0 | 9.6 | 8.4 | top |  |
| 17 | Opal Ring of the Tiger (11980, suffix 699) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 18 | Prismatic Band of Power (12017, suffix 1562) | 9.3 |  |  |  | 9.3 | 9.0 | 9.2 | top |  |
| 19 | Nighthunt Signet (278547) | 9.1 |  |  |  | 9.1 | 8.7 | 9.0 | top |  |
| 20 | Magma Forged Band (22255) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 23 | Granite Ring of Power (12005, suffix 1561) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 36 | Venomvessel Ring (280015) | 6.4 |  |  |  | 6.4 | 8.0 | 6.9 | guide |  |
| 40 | Rune Band of Wizardry (22339) | 6.5 |  |  |  | 6.5 | 7.9 | 6.9 | guide |  |
| 41 | Don Mauricio's Band of Domination (22433) | 7.9 |  |  |  | 7.9 | 7.6 | 7.8 | guide |  |
| 42 | Signet of the Soulless Rider (284102) | 7.3 |  |  |  | 7.3 | 7.9 | 7.5 | unvalued: set not in the sim |  |
| 62 | Ring of Demonic Guile (18314) | 5.5 |  |  |  | 5.5 | 6.9 | 5.9 | guide |  |
| 152 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 6.8 | 9.4 |  |  | 16.2 | 16.0 | 16.1 | top, guide | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, current |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.4 |  |  | 15.4 | 15.4 | 15.4 | top |  |
| 5 | Hand of Justice (11815) | 3.5 | 6.6 |  |  | 10.1 | 10.0 | 10.1 | top, guide |  |
| 6 | Behemoth Bones (280065) | 9.9 |  |  |  | 9.9 | 9.5 | 9.8 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 7.9 |  |  |  | 7.9 | 8.8 | 8.2 | top |  |
| 8 | Counterattack Lodestone (18537) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top, guide |  |
| 9 | The Hanging Thread (278939) | 8.8 |  |  |  | 8.8 | 8.4 | 8.6 | top |  |
| 10 | Prism of Duality (278304) | 6.6 |  |  |  | 6.6 | 8.3 | 7.1 | top |  |
| 11 | Barov Peasant Caller (14022) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 12 | Adaptive Combat Assistant (272437) | 6.8 | 0.6 |  |  | 7.3 | 6.3 | 7.6 | top, guide |  |
| 13 | Smolderweb's Eye (13213) | 5.5 |  |  |  | 5.5 | 6.9 | 5.9 | top, guide |  |
| 14 | Royal Seal of Eldre'Thalas (18465) | 5.5 |  |  |  | 5.5 | 6.9 | 5.9 | top |  |
| 15 | Flamebreak Talisman (280071) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 18 | Thaelemaches' Talisman (276337) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top, guide |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 20 | Winds of Tanaris (286556) | 4.7 |  |  |  | 4.7 | 4.5 | 4.6 | top |  |
| 25 | Cannonball Runner (13382) | 2.7 |  |  |  | 2.7 | 3.5 | 2.9 | guide: unmodelled use |  |
| 32 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 33 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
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

## mainhand (24 of 168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 16.4 |  |  | 16.4 | 16.4 | 16.4 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 5.8 |  | -0.1 |  | 5.6 | 7.1 | 6.1 | top |  |
| 3 | Heartseeker (12783) | 9.0 |  | -2.4 |  | 6.6 | 6.4 | 6.6 | top, guide |  |
| 4 | Glacial Blade (19099) | 5.4 | 2.2 | -3.3 |  | 4.3 | 4.1 | 4.3 | top |  |
| 5 | Shadowblade (2163) | 8.1 | 4.8 | -11.0 |  | 2.0 | 3.4 | 2.4 | top |  |
| 6 | The Lobotomizer (19324) | 0.0 | 4.9 | -1.6 |  | 3.3 | 3.3 | 3.3 | top, guide |  |
| 7 | Specter's Blade (18758) | 7.0 |  | -7.4 |  | -0.4 | -0.7 | -0.5 | top |  |
| 8 | Tooth of the Matriarch (280021) | 8.8 |  | -9.4 |  | -0.6 | -0.8 | -0.6 | top, guide |  |
| 9 | Scout's Blade (19542) | 7.2 |  | -9.5 |  | -2.4 | -2.5 | -2.3 | top |  |
| 10 | King Mosh's Tooth (286613) | 9.7 |  | -14.4 |  | -4.7 | -5.0 | -4.7 | top, guide |  |
| 11 | Barman Shanker (12791) | 0.0 | 4.4 | -10.7 |  | -6.3 | -6.3 | -6.3 | top |  |
| 12 | Alcor's Sunrazor (14555) | 0.0 | 6.7 | -13.0 |  | -6.3 | -6.3 | -6.3 | top, guide |  |
| 13 | Keris of Zul'Serak (12582) | 0.0 | 1.8 | -10.5 |  | -8.7 | -8.7 | -8.7 | top |  |
| 14 | Demon Blade of Power (15246, suffix 1558) | 7.0 |  | -15.9 |  | -8.9 | -9.2 | -9.0 | top |  |
| 15 | Darrowspike (13984) | 0.0 | 6.0 | -14.9 |  | -8.9 | -8.9 | -8.9 | top |  |
| 16 | Scarlet Kris (5267) | 5.8 |  | -14.9 |  | -9.1 | -9.3 | -9.1 | top, guide |  |
| 17 | The Shadowfoot Stabber (24222) | 5.6 |  | -15.1 |  | -9.5 | -9.7 | -9.6 | top |  |
| 18 | Bloodstrike Dagger of Power (15247, suffix 1558) | 7.0 |  | -16.9 |  | -9.9 | -10.1 | -10.0 | top |  |
| 19 | Bonescraper (13368) | 8.8 |  | -19.7 |  | -11.0 | -11.3 | -11.1 | top, guide |  |
| 20 | Tunnelweb Pincer (280085) | 7.0 |  | -20.6 |  | -13.6 | -13.8 | -13.6 | top |  |
| 23 | Frightalon (14024) | 5.8 |  | -21.2 |  | -15.3 | -15.5 | -15.4 | guide |  |
| 24 | Pip's Skinner (12709) | 5.8 |  | -21.7 |  | -15.8 | -16.1 | -15.9 | guide |  |
| 36 | Enchanted Azsharite Felbane Dagger (10697) | 5.3 |  | -27.1 |  | -21.8 | -22.0 | -21.9 | unvalued: unmodelled use |  |
| 46 | Julie's Dagger (6660) | 0.0 |  | -30.8 |  | -30.8 | -30.8 | -30.8 | unvalued: unmodelled chance on hit |  |

## offhand (20 of 133 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 4.7 |  |  |  | 4.7 | 4.2 | 4.8 | top, current | yes |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 5.3 | -1.2 |  | 4.1 | 4.1 | 4.1 | top, guide |  |
| 3 | Felstriker (12590) | 0.0 | 29.4 | -27.8 |  | 1.6 | 1.6 | 1.6 | top, current |  |
| 4 | Bonescraper (13368) | 8.8 |  | -8.9 |  | -0.1 | -0.5 | -0.2 | top, guide |  |
| 5 | Secare'alas, Edge of Shattering Skies (278461) | 5.8 |  | -9.1 |  | -3.3 | -1.9 | -2.9 | top |  |
| 6 | Frightalon (14024) | 5.8 |  | -9.5 |  | -3.6 | -3.9 | -3.7 | top, guide |  |
| 7 | Shadowblade (2163) | 8.1 | 4.0 | -18.6 |  | -6.5 | -5.1 | -6.0 | top |  |
| 8 | Scarlet Kris (5267) | 5.8 |  | -10.9 |  | -5.2 | -5.3 | -5.1 | top, guide |  |
| 9 | King Mosh's Tooth (286613) | 9.7 |  | -14.9 |  | -5.2 | -5.5 | -5.2 | top, guide |  |
| 10 | Darrowspike (13984) | 0.0 | 5.0 | -10.9 |  | -5.9 | -5.9 | -5.9 | top |  |
| 11 | Tooth of the Matriarch (280021) | 8.8 |  | -14.7 |  | -5.9 | -6.1 | -5.9 | top, guide |  |
| 12 | Hookfang Shanker (11635) | 0.0 | 5.5 | -13.3 |  | -7.7 | -7.7 | -7.7 | top |  |
| 13 | Scout's Blade (19542) | 7.2 |  | -15.2 |  | -8.1 | -8.2 | -8.0 | top |  |
| 14 | Glacial Blade (19099) | 5.4 | 1.7 | -15.4 |  | -8.3 | -8.4 | -8.3 | top |  |
| 15 | Heartseeker (12783) | 9.0 |  | -17.8 |  | -8.9 | -9.1 | -8.9 | top, guide |  |
| 16 | Julie's Dagger (6660) | 0.0 |  | -9.0 |  | -9.0 | -9.0 | -9.0 | top, unvalued: unmodelled chance on hit |  |
| 17 | Specter's Blade (18758) | 7.0 |  | -17.1 |  | -10.1 | -10.3 | -10.2 | top |  |
| 18 | The Lobotomizer (19324) | 0.0 | 3.9 | -14.4 |  | -10.5 | -10.5 | -10.5 | top, guide |  |
| 19 | Tunnelweb Pincer (280085) | 7.0 |  | -18.0 |  | -11.0 | -11.2 | -11.0 | top |  |
| 20 | Enchanted Azsharite Felbane Dagger (10697) | 5.3 |  | -16.3 |  | -11.0 | -11.2 | -11.1 | top, unvalued: unmodelled use |  |

## ranged (20 of 330 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 9.8 |  |  |  | 9.8 | 11.1 | 10.2 | top | yes |
| 2 | Satyr's Bow (18323) | 6.6 |  |  |  | 6.6 | 8.1 | 7.0 | top, current |  |
| 3 | Blackcrow (12651) | 6.5 |  |  |  | 6.5 | 7.8 | 6.9 | top, guide |  |
| 4 | Deep Jungle Rifle (280020) | 7.0 |  |  |  | 7.0 | 7.6 | 7.2 | top, guide |  |
| 5 | Precisely Calibrated Boomstick (2100) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top, guide |  |
| 6 | Riphook (12653) | 6.4 |  |  |  | 6.4 | 6.2 | 6.3 | top |  |
| 7 | Bloodseeker (19107) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top, guide |  |
| 8 | Crystal Slugthrower (20722) | 6.0 |  |  |  | 6.0 | 5.7 | 5.9 | top |  |
| 9 | Ancient Bone Bow (18680) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | top |  |
| 10 | Assassin's Throwing Axe (21135) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | top |  |
| 11 | Escape Plan (287026) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | top |  |
| 12 | Truesight Rifle (280083) | 5.9 |  |  |  | 5.9 | 5.7 | 5.8 | top |  |
| 13 | Eaglehorn Long Bow (13023) | 5.5 |  |  |  | 5.5 | 5.4 | 5.6 | top |  |
| 14 | Guttbuster (13139) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | top |  |
| 15 | Archstrike Bow of Power (15289, suffix 1555) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top |  |
| 16 | Hawkeye Bow of Power (15296, suffix 1555) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | top |  |
| 17 | Houndmaster's Rifle (11629) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top |  |
| 18 | Heartseeking Crossbow (13040) | 5.0 |  |  |  | 5.0 | 4.9 | 5.0 | top |  |
| 19 | Blasthorn Bow of Power (15288, suffix 1554) | 4.7 |  |  |  | 4.7 | 4.5 | 4.6 | top |  |
| 20 | Burnside Rifle of Power (15324, suffix 1554) | 4.7 |  |  |  | 4.7 | 4.5 | 4.6 | top |  |

