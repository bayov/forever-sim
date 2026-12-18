# Shortlist: rogue_subtlety

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `22d7534c5e8f2f2bfe4e`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 12.7% (above 8% hit).

Final set: hit 14.8% (above 8% hit).

Weights per point (the six largest):

- current: Expertise 7.8272, Crit 7.5905, Hit 5.4160, MeleeHaste 3.8479, Agility 0.6804, Strength 0.3923
- below 8% hit: Crit 7.6455, Hit 7.2288, Expertise 6.4954, MeleeHaste 3.8172, Agility 0.6720, Strength 0.3800
- above 8% hit: Crit 7.6537, Expertise 7.0620, Hit 4.9880, MeleeHaste 3.6187, Agility 0.6769, Strength 0.3872

## head (29 of 919 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 44.4 |  |  |  | 44.4 | 42.6 | 43.5 | top | yes |
| 2 | Grimstitch Mask (280877) | 31.4 |  |  | 4.7 | 36.2 | 38.8 | 35.2 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Mask of Festering Madness (278237) | 33.5 |  |  |  | 33.5 | 35.2 | 32.8 | top |  |
| 4 | Bloodfang Hood (16908) | 34.4 |  |  |  | 34.4 | 33.9 | 34.2 | top, current: Bloodfang Armor: 5 piece bonus not modelled |  |
| 5 | Outlaw's Collar (279253) | 26.9 |  |  |  | 26.9 | 26.7 | 26.9 | top, guide |  |
| 6 | Shadowcraft Cap (16707) | 16.7 |  |  | 7.3 | 24.1 | 23.8 | 23.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Mask of the Unforgiven (13404) | 18.9 |  |  |  | 18.9 | 22.6 | 18.1 | top, guide |  |
| 8 | Eye of Rend (12587) | 20.6 |  |  |  | 20.6 | 21.4 | 20.4 | top, guide |  |
| 9 | Supreme Crown of the Tiger (15439, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.2 | top |  |
| 10 | Adventurer's Bandana of Power (10261, suffix 1574) | 20.3 |  |  |  | 20.3 | 19.7 | 20.1 | top |  |
| 11 | Scarlet Executioner's Guise (284086) | 17.5 |  |  |  | 17.5 | 20.0 | 16.8 | top |  |
| 12 | Mighty Helmet of Power (10150, suffix 1573) | 19.6 |  |  |  | 19.6 | 19.0 | 19.3 | top |  |
| 13 | Nightshade Helmet of Power (10226, suffix 1573) | 19.6 |  |  |  | 19.6 | 19.0 | 19.3 | top |  |
| 14 | Grand Crown of Power (15193, suffix 1573) | 19.6 |  |  |  | 19.6 | 19.0 | 19.3 | top |  |
| 15 | Defias Enforcer's Mask (287019) | 19.5 |  |  |  | 19.5 | 17.8 | 18.6 | top, unvalued: set not in the sim |  |
| 16 | Peerless Headband of Power (15430, suffix 1572) | 18.9 |  |  |  | 18.9 | 18.3 | 18.6 | top |  |
| 17 | Deathmaw's Guise (282049) | 18.7 |  |  |  | 18.7 | 18.6 | 18.7 | top |  |
| 18 | Wanderer's Hat of Power (10111, suffix 1571) | 18.1 |  |  |  | 18.1 | 17.6 | 17.9 | top |  |
| 19 | Praetorian Coif of Power (15185, suffix 1571) | 18.1 |  |  |  | 18.1 | 17.6 | 17.9 | top |  |
| 20 | Horns of Varrox (280076) | 18.1 |  |  |  | 18.1 | 17.5 | 17.9 | top |  |
| 21 | Mask of the Dreadmother (278936) | 18.1 |  |  |  | 18.1 | 17.6 | 17.9 | top |  |
| 22 | Ragefury Eyepatch (11735) | 17.9 |  |  |  | 17.9 | 17.9 | 18.0 | top |  |
| 23 | Helm of Fire (8348) | 12.0 | 6.0 |  |  | 18.0 | 17.8 | 17.9 | top |  |
| 45 | Wildheart Cowl (16720) | 3.1 |  |  | 9.1 | 12.2 | 12.0 | 12.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Mask (16698) | 1.4 |  |  | 0.4 | 1.8 | 1.7 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Crown (16686) | 1.1 |  |  | 0.4 | 1.4 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Devout Crown (16693) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 125 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (25 of 531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 26.4 |  |  |  | 26.4 | 25.0 | 25.7 | top | yes |
| 2 | Seed of Unreason (278271) | 20.7 |  |  |  | 20.7 | 20.3 | 20.6 | top, current |  |
| 3 | Hunter's Trophy (278980) | 17.3 |  |  |  | 17.3 | 20.0 | 16.5 | top |  |
| 4 | Skywarden Pendant (278298) | 18.3 |  |  |  | 18.3 | 20.0 | 17.8 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 18.1 |  |  |  | 18.1 | 19.9 | 17.7 | top |  |
| 6 | Eskhandar's Collar (18205) | 16.0 |  |  | 2.6 | 18.6 | 18.4 | 18.5 | top |  |
| 7 | Gorget of Remorse (278475) | 18.5 |  |  |  | 18.5 | 17.7 | 17.4 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 17.2 |  |  |  | 17.2 | 16.9 | 17.1 | top |  |
| 9 | Mark of Fordring (15411) | 17.0 |  |  |  | 17.0 | 16.8 | 17.0 | top, guide |  |
| 10 | Beads of Ogre Might (22150) | 14.4 |  |  |  | 14.4 | 15.9 | 13.8 | top, guide |  |
| 11 | Riptide Pendant (278933) | 14.7 |  |  |  | 14.7 | 14.5 | 14.6 | top |  |
| 12 | Pendant of Celerity (22340) | 12.2 |  |  |  | 12.2 | 13.9 | 11.8 | top, guide |  |
| 13 | Great Bear's Mark (278323) | 13.2 |  |  |  | 13.2 | 11.6 | 12.3 | top |  |
| 14 | Imperial Jewel (11933) | 11.9 |  |  |  | 11.9 | 11.5 | 11.8 | top, guide |  |
| 15 | Prismatic Pendant of Power (12048, suffix 1562) | 11.6 |  |  |  | 11.6 | 11.3 | 11.5 | top |  |
| 16 | Will of the Martyr (17044) | 11.3 |  |  |  | 11.3 | 10.9 | 11.1 | top |  |
| 17 | Vermilion Necklace of Power (12027, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 18 | Granite Necklace of Power (12036, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 19 | Jungle Necklace of Power (12046, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 20 | Scout's Medallion (19534) | 10.6 |  |  |  | 10.6 | 10.4 | 10.5 | top |  |
| 25 | Sentimental Locket (276740) | 8.2 |  |  |  | 8.2 | 9.9 | 7.7 | guide |  |
| 26 | Horn of Ve'han (275736) | 7.4 |  |  |  | 7.4 | 9.8 | 6.9 | guide |  |
| 84 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 85 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 93 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (28 of 812 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 26.3 |  |  | 4.7 | 31.1 | 30.7 | 31.0 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Spaulders (273930) | 22.6 |  |  | 4.7 | 27.4 | 27.1 | 27.3 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Darkmantle Spaulders (226826) | 19.3 |  |  | 6.9 | 26.2 | 27.0 | 25.8 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Darkspear Pauldrons (272105) | 26.4 |  |  |  | 26.4 | 26.2 | 26.4 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 23.8 |  |  | 2.4 | 26.2 | 25.7 | 26.0 | top |  |
| 6 | Stormshroud Shoulders (15058) | 8.1 |  |  | 16.0 | 24.0 | 24.1 | 24.1 | top, guide |  |
| 7 | Shadowcraft Spaulders (16708) | 16.4 |  |  | 7.3 | 23.7 | 23.9 | 23.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Twin Fang Mantle (278660) | 20.3 |  |  |  | 20.3 | 20.8 | 19.9 | top |  |
| 9 | Deepburn Mantle (278946) | 17.7 |  |  |  | 17.7 | 20.3 | 17.1 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 19.7 |  |  | 0.3 | 20.0 | 19.5 | 19.8 | top |  |
| 11 | Spaulders of Lost Paths (278421) | 18.3 |  |  |  | 18.3 | 19.9 | 17.8 | top |  |
| 12 | Truestrike Shoulders (12927) | 17.2 |  |  |  | 17.2 | 19.6 | 16.5 | top, guide |  |
| 13 | Auroral Epaulets (278607) | 13.0 |  |  |  | 13.0 | 16.6 | 12.0 | top |  |
| 14 | Dark Warder's Pauldrons (22241) | 16.2 |  |  |  | 16.2 | 15.9 | 16.0 | top |  |
| 15 | Wyrmtongue Shoulders (13358) | 16.0 |  |  |  | 16.0 | 15.8 | 15.9 | top |  |
| 16 | Adventurer's Shoulders of Power (10263, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 17 | Supreme Shoulders of Power (15441, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 18 | Spaulders of the Unseen (13116) | 15.2 |  |  |  | 15.2 | 15.0 | 15.2 | top |  |
| 19 | Death's Clutch (14503) | 14.4 |  |  |  | 14.4 | 15.2 | 14.0 | top, guide |  |
| 20 | Wyrmhide Spaulders (12082) | 12.5 |  |  |  | 12.5 | 15.1 | 11.8 | top, guide |  |
| 21 | Mighty Spaulders of Power (10153, suffix 1566) | 14.5 |  |  |  | 14.5 | 14.1 | 14.3 | top |  |
| 22 | Nightshade Spaulders of Power (10228, suffix 1566) | 14.5 |  |  |  | 14.5 | 14.1 | 14.3 | top |  |
| 23 | Defias Enforcer's Shoulderpads (276741) | 14.5 |  |  |  | 14.5 | 14.1 | 14.3 | top, unvalued: set not in the sim |  |
| 42 | Wildheart Spaulders (16718) | 0.8 |  |  | 9.1 | 9.9 | 9.8 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Mantle (16701) | 1.2 |  |  | 0.4 | 1.6 | 1.5 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Mantle (16689) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Mantle (16695) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 19.2 |  |  | 2.6 | 21.8 | 23.4 | 21.3 | top | yes |
| 2 | Omenfur Pelt (278962) | 19.7 |  |  |  | 19.7 | 21.8 | 19.0 | top |  |
| 3 | Phantom Commander Cloak (278259) | 19.3 |  |  |  | 19.3 | 19.0 | 19.2 | top, current |  |
| 4 | Cloak of the Unerring (278412) | 16.9 |  |  |  | 16.9 | 18.4 | 16.4 | top |  |
| 5 | Drape of the Black Thorn (278215) | 18.3 |  |  |  | 18.3 | 18.0 | 18.2 | top |  |
| 6 | Cape of the Black Baron (13340) | 17.5 |  |  |  | 17.5 | 17.1 | 17.3 | top, guide |  |
| 7 | Howler's Furs (272414) | 15.9 |  |  |  | 15.9 | 17.4 | 15.3 | top, guide |  |
| 8 | Cloak of the Verdant Conclave (278446) | 16.8 |  |  |  | 16.8 | 14.5 | 15.5 | top |  |
| 9 | Deathguard's Cloak (20068) | 16.2 |  |  |  | 16.2 | 15.7 | 16.0 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 12.3 |  |  |  | 12.3 | 12.0 | 12.2 | top |  |
| 11 | Shifting Cloak (18511) | 11.9 |  |  |  | 11.9 | 11.7 | 11.8 | top, guide |  |
| 12 | Blackveil Cape (11626) | 11.9 |  |  |  | 11.9 | 11.7 | 11.8 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 11.2 |  |  |  | 11.2 | 11.1 | 11.2 | top, guide |  |
| 14 | Master's Cloak of Power (10249, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 15 | Adventurer's Cape of Power (10258, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 16 | Masterwork Cape of Power (10267, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 17 | Supreme Cape of Power (15437, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 18 | Predator's Shroud (287044) | 10.7 |  |  |  | 10.7 | 10.4 | 10.6 | top |  |
| 19 | Regent's Veil (278550) | 9.0 |  |  |  | 9.0 | 10.6 | 8.5 | top |  |
| 20 | Windserpent Scaled Cloak (284866) | 9.5 |  |  |  | 9.5 | 10.3 | 9.3 | top |  |
| 21 | Blisterbane Wrap (12552) | 10.3 |  |  |  | 10.3 | 10.2 | 10.3 | top |  |
| 22 | Horseman's Unyielding Shroud (284100) | 10.3 |  |  |  | 10.3 | 10.0 | 10.2 | top |  |

## chest (25 of 1204 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 45.3 |  |  |  | 45.3 | 47.1 | 43.5 | top |  |
| 2 | Grimstitch Chestpiece (280879) | 36.8 |  |  | 4.7 | 41.6 | 44.2 | 40.8 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 3 | Vest of the Lightless Sky (278509) | 38.7 |  |  |  | 38.7 | 40.1 | 38.1 | top |  |
| 4 | Dawn Armor (252483) | 38.2 |  |  |  | 38.2 | 39.7 | 37.7 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 32.6 |  |  |  | 32.6 | 33.9 | 32.0 | top |  |
| 6 | Timbermaw Tunic (252484) | 32.8 |  |  |  | 32.8 | 32.3 | 32.6 | top, guide |  |
| 7 | Stormshroud Armor (15056) | 15.2 |  |  | 16.0 | 31.2 | 31.3 | 31.3 | top |  |
| 8 | Shadowcraft Tunic (16721) | 22.5 |  |  | 7.3 | 29.9 | 31.0 | 29.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Tunic of the Restless (278449) | 28.9 |  |  |  | 28.9 | 30.9 | 28.2 | top |  |
| 10 | Cadaverous Armor (14637) | 22.2 |  |  | 2.4 | 24.6 | 23.9 | 24.3 | top |  |
| 11 | Nightbrace Tunic (12603) | 22.6 |  |  |  | 22.6 | 22.0 | 22.4 | top |  |
| 12 | Dreambound Husk (278429) | 22.6 |  |  |  | 22.6 | 22.0 | 22.4 | top |  |
| 13 | Mighty Tunic of Power (10151, suffix 1575) | 21.1 |  |  |  | 21.1 | 20.4 | 20.8 | top |  |
| 14 | Adventurer's Tunic of Power (10264, suffix 1575) | 21.1 |  |  |  | 21.1 | 20.4 | 20.8 | top |  |
| 15 | Supreme Breastplate of Power (15442, suffix 1575) | 21.1 |  |  |  | 21.1 | 20.4 | 20.8 | top |  |
| 16 | Defias Enforcer's Chest (287020) | 20.9 |  |  |  | 20.9 | 20.5 | 20.7 | top, unvalued: set not in the sim |  |
| 17 | Tombstone Breastplate (13944) | 20.4 |  |  |  | 20.4 | 20.3 | 20.4 | top, guide |  |
| 18 | Nightshade Tunic of the Tiger (10220, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.2 | top |  |
| 19 | Grand Breastplate of Power (15195, suffix 1574) | 20.3 |  |  |  | 20.3 | 19.7 | 20.1 | top |  |
| 20 | Peerless Armor of Power (15433, suffix 1574) | 20.3 |  |  |  | 20.3 | 19.7 | 20.1 | top |  |
| 47 | Wildheart Vest (16706) | 0.8 |  |  | 9.1 | 9.9 | 9.8 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Robe (16700) | 1.3 |  |  | 0.4 | 1.7 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Robes (16688) | 1.1 |  |  | 0.4 | 1.5 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Robe (16690) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (24 of 677 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 21.4 |  |  |  | 21.4 | 24.0 | 20.7 | top | yes |
| 2 | Shadowcraft Bracers (16710) | 10.5 |  |  | 7.3 | 17.8 | 17.7 | 17.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Stillwind's Bindings (278502) | 16.1 |  |  |  | 16.1 | 17.7 | 15.6 | top |  |
| 4 | Bands of the Abyss (278435) | 17.7 |  |  |  | 17.7 | 17.3 | 17.5 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 17.6 |  |  |  | 17.6 | 17.2 | 17.4 | top, current |  |
| 6 | Darkmantle Bracers (226830) | 10.6 |  |  | 6.9 | 17.5 | 17.3 | 17.4 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 7 | Bracers of the Eclipse (18375) | 15.9 |  |  |  | 15.9 | 15.5 | 15.7 | top, guide |  |
| 8 | Forest Stalker's Bracers (19589) | 15.4 |  |  |  | 15.4 | 15.1 | 15.3 | top |  |
| 9 | Deepfury Bracers (13120) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top, guide |  |
| 10 | Astral Bindings (278300) | 11.7 |  |  |  | 11.7 | 10.3 | 10.9 | top |  |
| 11 | Wildheart Bracers (16714) | 2.1 |  |  | 9.1 | 11.3 | 11.2 | 11.2 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Mighty Armsplints of Power (10147, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 13 | Nightshade Armguards of Power (10223, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 14 | Adventurer's Bracers of Power (10256, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 15 | Darkwater Bracers of Power (10800, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 16 | Cinderhide Armsplints of Power (11764, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 17 | Supreme Bracers of Power (15436, suffix 1561) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top |  |
| 18 | Warpwood Bracers (270124) | 10.7 |  |  |  | 10.7 | 10.5 | 10.6 | top |  |
| 19 | Wristguards of Renown (22204) | 10.7 |  |  |  | 10.7 | 10.5 | 10.6 | top, guide |  |
| 20 | Grand Armguards of Power (15188, suffix 1560) | 10.2 |  |  |  | 10.2 | 9.8 | 10.0 | top |  |
| 23 | Blackmist Armguards (12966) | 7.9 |  |  |  | 7.9 | 9.6 | 7.4 | guide |  |
| 52 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Magister's Bindings (16683) | 0.6 |  |  | 0.4 | 0.9 | 0.9 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Devout Bracers (16697) | 0.5 |  |  | 0.4 | 0.9 | 0.8 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (25 of 905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 13.0 |  |  | 16.0 | 29.0 | 30.9 | 28.6 | top, guide |  |
| 2 | Talons of the Iron Raven (279503) | 30.8 |  |  |  | 30.8 | 27.7 | 29.1 | top |  |
| 3 | Grimstitch Gloves (280875) | 24.6 |  |  | 4.7 | 29.4 | 29.1 | 29.3 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 4 | Gloves of Stolen Divinity (280209) | 28.1 |  |  |  | 28.1 | 27.8 | 28.0 | top |  |
| 5 | Darkmantle Grips (226828) | 18.9 |  |  | 6.9 | 25.7 | 25.4 | 25.6 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Grimstitch Gloves (273929) | 20.9 |  |  | 4.7 | 25.7 | 25.4 | 25.6 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 7 | Godhunter Grips (278390) | 23.3 |  |  |  | 23.3 | 23.8 | 22.9 | top |  |
| 8 | Devilsaur Gauntlets (15063) | 18.1 |  |  | 5.4 | 23.5 | 23.2 | 23.4 | top, guide |  |
| 9 | Raider Gloves (272099) | 23.3 |  |  |  | 23.3 | 22.9 | 23.1 | top |  |
| 10 | Gloves of Bitter Service (278464) | 20.3 |  |  |  | 20.3 | 20.9 | 19.1 | top |  |
| 11 | Shadowcraft Gloves (16712) | 13.4 |  |  | 7.3 | 20.8 | 20.5 | 20.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Raider Gloves (272100) | 20.0 |  |  |  | 20.0 | 19.7 | 19.9 | top |  |
| 13 | Songwood Grasps (278941) | 15.8 |  |  |  | 15.8 | 19.0 | 14.7 | top |  |
| 14 | Cadaverous Gloves (14640) | 16.3 |  |  | 2.4 | 18.8 | 18.2 | 18.5 | top |  |
| 15 | Timbermaw Brawlers (19049) | 18.1 |  |  |  | 18.1 | 17.7 | 17.9 | top, guide |  |
| 16 | Vaelorian's Clutches (278264) | 15.9 |  |  |  | 15.9 | 15.6 | 15.8 | top |  |
| 17 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 15.7 |  |  |  | 15.7 | 15.4 | 15.6 | top |  |
| 18 | Skul's Fingerbone Claws (13395) | 15.6 |  |  |  | 15.6 | 15.1 | 15.4 | top |  |
| 19 | Adventurer's Gloves of Power (10260, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 20 | Supreme Gloves of Power (15438, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 21 | Studded Timbermaw Brawlers (227809) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 50 | Wildheart Gloves (16717) | 0.2 |  |  | 9.1 | 9.4 | 9.3 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Wraps (16705) | 5.9 |  |  | 0.4 | 6.3 | 8.1 | 5.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Magister's Gloves (16684) | 0.7 |  |  | 0.4 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Gloves (16692) | 0.6 |  |  | 0.4 | 1.0 | 0.9 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (25 of 754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 29.3 |  |  |  | 29.3 | 31.0 | 28.9 | top | yes |
| 2 | Assassin's Waistguard (272395) | 25.6 |  |  |  | 25.6 | 29.0 | 24.6 | top, current |  |
| 3 | Lover's Guile (278965) | 26.1 |  |  |  | 26.1 | 27.9 | 25.4 | top |  |
| 4 | Darkmantle Belt (226832) | 16.0 |  |  | 6.9 | 22.9 | 22.6 | 22.8 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Defiler's Leather Girdle (20190) | 20.2 |  |  | 2.4 | 22.6 | 22.3 | 22.5 | top |  |
| 6 | Ferocity of the Timbermaw (227805) | 22.1 |  |  |  | 22.1 | 21.6 | 21.9 | top |  |
| 7 | Cord of Ancient Burden (278497) | 21.0 |  |  |  | 21.0 | 20.7 | 20.9 | top |  |
| 8 | Shadowcraft Belt (16713) | 13.4 |  |  | 7.3 | 20.8 | 20.5 | 20.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Winterhide Cinch (278616) | 20.3 |  |  |  | 20.3 | 18.9 | 19.6 | top |  |
| 10 | Might of the Timbermaw (19044) | 18.1 |  |  |  | 18.1 | 17.7 | 17.9 | top, guide |  |
| 11 | Cadaverous Belt (14636) | 15.0 |  |  | 2.4 | 17.4 | 16.9 | 17.2 | top |  |
| 12 | Belt of the Trickster (22325) | 15.3 |  |  |  | 15.3 | 15.1 | 15.2 | top, guide |  |
| 13 | Defiler's Leather Girdle (20193) | 15.1 |  |  |  | 15.1 | 14.9 | 15.0 | top |  |
| 14 | Adventurer's Belt of the Tiger (10259, suffix 706) | 14.6 |  |  |  | 14.6 | 14.3 | 14.5 | top |  |
| 15 | Cloudrunner Girdle (13252) | 14.6 |  |  |  | 14.6 | 14.3 | 14.5 | top, guide |  |
| 16 | Supreme Sash of the Tiger (15434, suffix 706) | 14.6 |  |  |  | 14.6 | 14.3 | 14.5 | top |  |
| 17 | Skulker's Leather Waistguard (252474) | 14.6 |  |  |  | 14.6 | 14.3 | 14.5 | top, guide |  |
| 18 | Mugger's Belt (18505) | 8.2 |  | 6.2 |  | 14.4 | 14.4 | 14.4 | top |  |
| 19 | Girdle of Beastial Fury (11686) | 14.4 |  |  |  | 14.4 | 13.9 | 14.2 | top |  |
| 20 | Belt of Shadows (260196) | 14.2 |  |  |  | 14.2 | 14.0 | 14.1 | top |  |
| 38 | Wildheart Belt (16716) | 0.6 |  |  | 9.1 | 9.7 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defiler's Lizardhide Girdle (20171) | 7.9 |  |  | 0.3 | 8.1 | 8.2 | 8.2 | set partner |  |
| 76 | Dreadmist Belt (16702) | 1.1 |  |  | 0.4 | 1.5 | 1.4 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Belt (16685) | 0.8 |  |  | 0.4 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Belt (16696) | 0.4 |  |  | 0.4 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (26 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 32.5 |  |  | 4.7 | 37.3 | 39.8 | 36.3 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Dusksong Dungarees (278294) | 35.4 |  |  |  | 35.4 | 33.7 | 34.5 | top |  |
| 3 | Grimstitch Pants (273928) | 28.1 |  |  | 4.7 | 32.8 | 35.1 | 32.0 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 4 | Stormshroud Pants (15057) | 15.2 |  |  | 16.0 | 31.2 | 31.3 | 31.3 | top, guide |  |
| 5 | Devilsaur Leggings (15062) | 24.8 |  |  | 5.4 | 30.2 | 29.7 | 30.0 | top, guide |  |
| 6 | Darkmantle Pants (226827) | 20.9 |  |  | 6.9 | 27.8 | 28.5 | 27.5 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 7 | Plaguehound Leggings (18736) | 26.2 |  |  |  | 26.2 | 27.7 | 25.6 | top, guide |  |
| 8 | Outrider's Leather Pants (22740) | 27.7 |  |  |  | 27.7 | 27.4 | 27.6 | top |  |
| 9 | Nightsaber Leggings (279488) | 25.6 |  |  |  | 25.6 | 27.1 | 25.0 | top |  |
| 10 | Leggings of the White Summit (278319) | 24.4 |  |  |  | 24.4 | 26.4 | 23.7 | top |  |
| 11 | Greatbear Legguards (278958) | 25.9 |  |  |  | 25.9 | 24.1 | 24.9 | top |  |
| 12 | Shadowcraft Pants (16709) | 17.6 |  |  | 7.3 | 24.9 | 24.6 | 24.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Warbear Woolies (15065) | 23.7 |  |  |  | 23.7 | 23.2 | 23.5 | top |  |
| 14 | Blademaster Leggings (12963) | 21.7 |  |  |  | 21.7 | 23.3 | 21.2 | top, guide |  |
| 15 | Cadaverous Leggings (14638) | 19.6 |  |  | 2.4 | 22.0 | 21.4 | 21.7 | top |  |
| 16 | Adventurer's Legguards of Power (10262, suffix 1575) | 21.1 |  |  |  | 21.1 | 20.4 | 20.8 | top |  |
| 17 | Defias Enforcer's Legguards (276746) | 19.0 |  |  |  | 19.0 | 20.7 | 18.5 | top, guide: set not in the sim |  |
| 18 | Mighty Leggings of the Tiger (10152, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.2 | top |  |
| 19 | Supreme Leggings of the Tiger (15440, suffix 723) | 20.4 |  |  |  | 20.4 | 20.0 | 20.2 | top |  |
| 20 | Dreadspun Legwraps (278934) | 17.8 |  |  |  | 17.8 | 20.4 | 17.1 | top |  |
| 21 | Nightshade Leggings of Power (10227, suffix 1574) | 20.3 |  |  |  | 20.3 | 19.7 | 20.1 | top |  |
| 22 | Grand Legguards of Power (15194, suffix 1574) | 20.3 |  |  |  | 20.3 | 19.7 | 20.1 | top |  |
| 40 | Wildheart Kilt (16719) | 5.7 |  |  | 9.1 | 14.9 | 14.6 | 14.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Leggings (16687) | 5.8 |  |  | 0.4 | 6.1 | 7.7 | 5.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Leggings (16699) | 1.3 |  |  | 0.4 | 1.7 | 1.6 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Skirt (16694) | 1.0 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (30 of 824 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 24.0 |  |  | 4.7 | 28.7 | 30.8 | 28.1 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkmantle Footpads (226831) | 20.7 |  |  | 6.9 | 27.6 | 28.6 | 27.2 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Grimstitch Boots (273931) | 20.8 |  |  | 4.7 | 25.5 | 27.3 | 25.0 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 25.9 |  |  |  | 25.9 | 25.7 | 25.9 | top |  |
| 5 | Grovewalker Treads (278211) | 22.9 |  |  |  | 22.9 | 24.5 | 22.4 | top |  |
| 6 | Shadowcraft Boots (16711) | 16.3 |  |  | 7.3 | 23.6 | 23.9 | 23.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Foreststalker Treads (278480) | 22.6 |  |  |  | 22.6 | 22.4 | 22.6 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 20.9 |  |  |  | 20.9 | 20.6 | 20.8 | top |  |
| 9 | Drudge Boots (21532) | 17.4 |  |  |  | 17.4 | 17.1 | 17.3 | top |  |
| 10 | Defiler's Leather Boots (20186) | 14.6 |  |  | 2.4 | 17.0 | 16.7 | 16.9 | top |  |
| 11 | Dunestalker's Boots (20715) | 16.8 |  |  |  | 16.8 | 16.5 | 16.7 | top |  |
| 12 | Swiftwalker Boots (12553) | 16.6 |  |  |  | 16.6 | 16.3 | 16.5 | top, guide |  |
| 13 | Mongoose Boots (18506) | 16.0 |  |  |  | 16.0 | 15.8 | 15.9 | top, guide |  |
| 14 | Ashleaf Treads (278409) | 13.8 |  |  |  | 13.8 | 15.7 | 13.2 | top |  |
| 15 | Apprentice's Protective Treads (280078) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 16 | Mighty Boots of Power (10146, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 17 | Adventurer's Boots of Power (10257, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 18 | Supreme Shoes of Power (15435, suffix 1567) | 15.2 |  |  |  | 15.2 | 14.8 | 15.0 | top |  |
| 19 | Summitrider Footpads (278274) | 11.9 |  |  |  | 11.9 | 15.1 | 11.0 | top |  |
| 20 | Pads of the Dread Wolf (13210) | 15.1 |  |  |  | 15.1 | 14.6 | 14.9 | top, guide |  |
| 21 | Nightshade Boots of Power (10222, suffix 1566) | 14.5 |  |  |  | 14.5 | 14.1 | 14.3 | top |  |
| 22 | Grand Boots of Power (15189, suffix 1566) | 14.5 |  |  |  | 14.5 | 14.1 | 14.3 | top |  |
| 34 | Defiler's Lizardhide Boots (20167) | 11.9 |  |  | 0.3 | 12.2 | 11.8 | 12.0 | set partner |  |
| 35 | Cadaverous Walkers (14641) | 9.5 |  |  | 2.4 | 11.9 | 11.6 | 11.8 | set partner |  |
| 44 | Defias Enforcer's Prowlers (287021) | 10.8 |  |  |  | 10.8 | 10.4 | 10.6 | unvalued: set not in the sim |  |
| 47 | Wildheart Boots (16715) | 0.6 |  |  | 9.1 | 9.8 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Sandals (16704) | 1.2 |  |  | 0.4 | 1.6 | 1.5 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Boots (16682) | 0.8 |  |  | 0.4 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Sandals (16691) | 0.6 |  |  | 0.4 | 1.0 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## finger (26 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 24.5 |  |  |  | 24.5 | 27.1 | 23.7 | top | yes |
| 2 | Loop of Lingering Echoes (278433) | 21.4 |  |  |  | 21.4 | 21.0 | 21.3 | top, current | yes |
| 3 | The Uncertain Circle (278945) | 21.1 |  |  |  | 21.1 | 19.7 | 20.3 | top |  |
| 4 | Don Julio's Band (19325) | 18.5 |  |  |  | 18.5 | 20.2 | 18.0 | top, current |  |
| 5 | Gloomrunner's Ring (278426) | 17.5 |  |  |  | 17.5 | 20.0 | 16.8 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 18.3 |  |  |  | 18.3 | 19.7 | 17.7 | top, guide |  |
| 7 | Ring of Last Light (278311) | 17.0 |  |  |  | 17.0 | 18.3 | 16.7 | top |  |
| 8 | Watcher's Signet of Ferocity (275976) | 16.8 |  |  |  | 16.8 | 18.2 | 16.2 | top |  |
| 9 | Cutthroat's Signet (272408) | 15.3 |  |  |  | 15.3 | 16.9 | 14.8 | top, guide |  |
| 10 | Band of the Better Half (284716) | 16.8 |  |  |  | 16.8 | 15.0 | 15.8 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 14.6 |  |  |  | 14.6 | 16.1 | 14.0 | top |  |
| 12 | Initiate's Signet of Ferocity (275968) | 13.1 |  |  |  | 13.1 | 14.6 | 12.5 | top |  |
| 13 | Blackstone Ring (17713) | 12.9 |  |  |  | 12.9 | 14.5 | 12.4 | top, guide |  |
| 14 | Tarnished Elven Ring (18500) | 12.2 |  |  |  | 12.2 | 13.9 | 11.8 | top, guide |  |
| 15 | Ring of Violet Diamonds (278921) | 13.3 |  |  |  | 13.3 | 11.7 | 12.4 | top |  |
| 16 | Legionnaire's Band (19510) | 12.5 |  |  |  | 12.5 | 12.2 | 12.4 | top |  |
| 17 | Painweaver Band (13098) | 12.3 |  |  |  | 12.3 | 12.2 | 12.3 | top, guide |  |
| 18 | Ring of Root and Star (278506) | 11.9 |  |  |  | 11.9 | 10.3 | 11.0 | top |  |
| 19 | Opal Ring of the Tiger (11980, suffix 699) | 11.8 |  |  |  | 11.8 | 11.6 | 11.7 | top |  |
| 20 | Prismatic Band of Power (12017, suffix 1562) | 11.6 |  |  |  | 11.6 | 11.3 | 11.5 | top |  |
| 21 | Magma Forged Band (22255) | 11.2 |  |  |  | 11.2 | 11.0 | 11.1 | top |  |
| 54 | Don Mauricio's Band of Domination (22433) | 8.7 |  |  |  | 8.7 | 8.6 | 8.7 | guide |  |
| 61 | Venomvessel Ring (280015) | 6.4 |  |  |  | 6.4 | 8.3 | 5.9 | guide |  |
| 63 | Rune Band of Wizardry (22339) | 6.5 |  |  |  | 6.5 | 8.2 | 6.0 | guide |  |
| 71 | Ring of Demonic Guile (18314) | 5.4 |  |  |  | 5.4 | 7.2 | 5.0 | guide |  |
| 159 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 17.9 |  |  | 17.9 | 17.9 | 17.9 | top, current | yes |
| 2 | Darkmoon Card: Maelstrom (19289) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | top |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, current |  |
| 4 | Blackhand's Breadth (13965) | 7.6 | 7.8 |  |  | 15.4 | 15.5 | 15.5 | top, guide | yes |
| 5 | Hand of Justice (11815) | 4.4 | 8.4 |  |  | 12.7 | 12.6 | 12.7 | top, guide |  |
| 6 | Behemoth Bones (280065) | 12.3 |  |  |  | 12.3 | 12.0 | 12.2 | top, guide |  |
| 7 | The Hanging Thread (278939) | 11.3 |  |  |  | 11.3 | 10.9 | 11.1 | top |  |
| 8 | Counterattack Lodestone (18537) | 10.9 |  |  |  | 10.9 | 10.5 | 10.7 | top, guide |  |
| 9 | Rune of the Guard Captain (19120) | 8.9 |  |  |  | 8.9 | 10.0 | 8.5 | top |  |
| 10 | Adaptive Combat Assistant (272437) | 8.6 | 0.4 |  |  | 9.0 | 7.5 | 8.2 | top, guide |  |
| 11 | Flamebreak Talisman (280071) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | top |  |
| 12 | Prism of Duality (278304) | 6.5 |  |  |  | 6.5 | 8.7 | 6.0 | top |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top |  |
| 14 | Smolderweb's Eye (13213) | 5.4 |  |  |  | 5.4 | 7.2 | 5.0 | top, guide |  |
| 15 | Royal Seal of Eldre'Thalas (18465) | 5.4 |  |  |  | 5.4 | 7.2 | 5.0 | top |  |
| 16 | Infernal Lasso (219345) | 0.5 | 6.4 |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 18 | Thaelemaches' Talisman (276337) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top, guide |  |
| 19 | Winds of Tanaris (286556) | 5.8 |  |  |  | 5.8 | 5.6 | 5.7 | top |  |
| 20 | Inverted Stopwatch (278975) | 5.8 |  |  |  | 5.8 | 5.7 | 5.4 | top |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 27 | Cannonball Runner (13382) | 2.7 |  |  |  | 2.7 | 3.6 | 2.5 | guide: unmodelled use |  |
| 34 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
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
| 1 | Edge of Obsession (278670) | 9.8 |  | 22.5 |  | 32.3 | 32.1 | 32.2 | top | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 7.4 | 2.6 | 10.8 |  | 20.7 | 23.0 | 20.1 | top |  |
| 3 | Felstriker (12590) | 0.0 | 21.9 |  |  | 21.9 | 21.9 | 21.9 | top, current |  |
| 4 | Heartseeker (12783) | 10.3 |  | -3.8 |  | 6.5 | 6.5 | 6.5 | top, guide |  |
| 5 | Glacial Blade (19099) | 6.8 | 2.6 | -8.2 |  | 1.2 | 1.1 | 1.2 | top |  |
| 6 | The Lobotomizer (19324) | 0.0 | 5.9 | -5.3 |  | 0.6 | 0.6 | 0.6 | top, guide |  |
| 7 | Tooth of the Matriarch (280021) | 10.6 |  | -13.3 |  | -2.7 | -2.7 | -2.7 | top, guide |  |
| 8 | Shadowblade (2163) | 8.8 | 6.0 | -19.7 |  | -4.9 | -3.1 | -5.3 | top |  |
| 9 | Scout's Blade (19542) | 9.0 |  | -13.0 |  | -3.9 | -4.1 | -4.0 | top |  |
| 10 | Specter's Blade (18758) | 8.7 |  | -13.7 |  | -5.0 | -5.3 | -5.1 | top |  |
| 11 | King Mosh's Tooth (286613) | 12.2 |  | -23.0 |  | -10.8 | -11.0 | -10.9 | top |  |
| 12 | Alcor's Sunrazor (14555) | 0.0 | 7.9 | -20.5 |  | -12.6 | -12.6 | -12.6 | top, guide |  |
| 13 | Barman Shanker (12791) | 0.0 | 2.1 | -16.3 |  | -14.2 | -14.2 | -14.2 | top |  |
| 14 | Bloodstrike Dagger of Power (15247, suffix 1558) | 8.7 |  | -24.0 |  | -15.2 | -15.5 | -15.4 | top |  |
| 15 | Keris of Zul'Serak (12582) | 0.0 | 2.2 | -18.3 |  | -16.0 | -16.0 | -16.0 | top |  |
| 16 | Darrowspike (13984) | 0.0 | 7.1 | -24.1 |  | -17.1 | -17.1 | -17.1 | top |  |
| 17 | Scarlet Kris (5267) | 7.2 |  | -24.4 |  | -17.2 | -17.3 | -17.2 | top |  |
| 18 | The Shadowfoot Stabber (24222) | 6.8 |  | -24.8 |  | -18.0 | -18.2 | -18.1 | top |  |
| 19 | Demon Blade of Power (15246, suffix 1558) | 8.7 |  | -26.8 |  | -18.1 | -18.4 | -18.2 | top |  |
| 20 | Bonescraper (13368) | 10.9 |  | -29.9 |  | -19.0 | -19.3 | -19.1 | top, guide |  |
| 26 | Pip's Skinner (12709) | 7.3 |  | -32.7 |  | -25.4 | -25.6 | -25.5 | guide |  |
| 38 | Enchanted Azsharite Felbane Dagger (10697) | 6.5 |  | -41.6 |  | -35.0 | -35.2 | -35.1 | unvalued: unmodelled use |  |
| 48 | Julie's Dagger (6660) | 0.0 |  | -45.7 |  | -45.7 | -45.7 | -45.7 | unvalued: unmodelled chance on hit |  |

## offhand (33 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Left Claw (18202) | 8.9 | 2.0 | -2.6 | 2.6 | 10.9 | 10.7 | 10.8 | top | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 7.4 | 1.5 | -2.8 |  | 6.0 | 8.4 | 5.5 | top |  |
| 3 | Distracting Dagger (18392) | 6.0 |  |  |  | 6.0 | 5.3 | 5.6 | top, current |  |
| 4 | Felstriker (12590) | 0.0 | 35.0 | -29.1 |  | 5.9 | 5.9 | 5.9 | top, current |  |
| 5 | Stormwraith's Talon (278220) | 16.9 |  | -12.0 |  | 5.0 | 3.4 | 4.1 | top |  |
| 6 | Flurry Axe (871) | 0.0 | 13.5 | -9.7 |  | 3.7 | 3.7 | 3.7 | top, guide |  |
| 7 | Bonescraper (13368) | 10.9 |  | -7.3 |  | 3.6 | 3.3 | 3.5 | top, guide |  |
| 8 | Edge of Obsession (278670) | 9.8 |  | -6.5 |  | 3.3 | 3.2 | 3.2 | top |  |
| 9 | Alcor's Sunrazor (14555) | 0.0 | 4.9 | -1.9 |  | 3.0 | 3.0 | 3.0 | top, guide |  |
| 10 | Amalgamation Splitter (280207) | 9.9 |  | -7.6 |  | 2.2 | 2.1 | 2.2 | top |  |
| 11 | King Mosh's Tooth (286613) | 12.2 |  | -10.5 |  | 1.7 | 1.5 | 1.6 | top |  |
| 12 | Lefty's Brass Knuckle (22317) | 11.3 |  | -10.3 |  | 1.0 | 0.8 | 0.9 | top |  |
| 13 | Talon of Tor'Rel (280012) | 6.0 |  | -5.4 |  | 0.6 | 0.4 | 0.5 | top, guide |  |
| 14 | Tooth of the Matriarch (280021) | 10.6 |  | -10.2 |  | 0.4 | 0.3 | 0.4 | top, guide |  |
| 15 | Sacred Glade Talwar (278447) | 10.2 |  | -9.9 |  | 0.3 | 0.1 | 0.2 | top |  |
| 16 | Bone Slicing Hatchet (18737) | 9.0 |  | -8.8 |  | 0.3 | 0.1 | 0.2 | top |  |
| 17 | Frightalon (14024) | 7.3 |  | -7.7 |  | -0.4 | -0.7 | -0.5 | top |  |
| 18 | Beastbreaker (278222) | 6.8 |  | -7.4 |  | -0.6 | -0.8 | -0.7 | top |  |
| 19 | Scarlet Kris (5267) | 7.2 |  | -8.1 |  | -0.9 | -1.1 | -1.0 | top |  |
| 20 | Shadowblade (2163) | 8.8 | 3.4 | -15.4 |  | -3.2 | -1.4 | -3.6 | top |  |
| 21 | Scout's Blade (19542) | 9.0 |  | -10.6 |  | -1.5 | -1.6 | -1.6 | top |  |
| 24 | Mirah's Song (15806) | 9.7 |  | -11.7 |  | -2.0 | -2.2 | -2.1 | guide |  |
| 25 | Heartseeker (12783) | 10.3 |  | -14.1 |  | -3.7 | -3.7 | -3.7 | guide |  |
| 27 | Greenhammer (279261) | 11.3 |  | -16.9 |  | -5.6 | -3.9 | -6.0 | guide |  |
| 28 | Ironwood Blade (279259) | 9.0 |  | -14.6 |  | -5.6 | -3.9 | -6.1 | guide |  |
| 39 | Enchanted Azsharite Felbane Dagger (10697) | 6.5 |  | -11.9 |  | -5.3 | -5.5 | -5.4 | unvalued: unmodelled use |  |
| 46 | Julie's Dagger (6660) | 0.0 |  | -7.8 |  | -7.8 | -7.8 | -7.8 | unvalued: unmodelled chance on hit |  |
| 54 | The Lobotomizer (19324) | 0.0 | 3.0 | -11.8 |  | -8.8 | -8.8 | -8.8 | guide |  |
| 69 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -10.8 |  | -10.8 | -10.8 | -10.8 | guide |  |
| 98 | Hurd Smasher (13198) | 0.0 |  | -15.2 |  | -15.2 | -15.2 | -15.2 | unvalued: unmodelled chance on hit |  |
| 112 | Jang'thraze the Protector (9380) | 0.0 |  | -16.9 |  | -16.9 | -16.9 | -16.9 | unvalued: unmodelled use, chance on hit |  |
| 122 | Fist of the Damned (10804) | 0.0 |  | -18.2 |  | -18.2 | -18.2 | -18.2 | unvalued: unmodelled chance on hit |  |
| 144 | Serenity (12781) | 0.0 |  | -25.7 |  | -25.7 | -25.7 | -25.7 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 11.3 |  |  |  | 11.3 | 13.1 | 10.7 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 9.9 |  |  |  | 9.9 | 11.7 | 9.3 | top |  |
| 3 | Deep Jungle Rifle (280020) | 8.0 |  |  |  | 8.0 | 8.7 | 7.7 | top, guide |  |
| 4 | Satyr's Bow (18323) | 6.9 |  |  |  | 6.9 | 8.6 | 6.4 | top, guide |  |
| 5 | Precisely Calibrated Boomstick (2100) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top, guide |  |
| 6 | Blackcrow (12651) | 6.9 |  |  |  | 6.9 | 8.5 | 6.5 | top, guide |  |
| 7 | Riphook (12653) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 8 | Bloodseeker (19107) | 7.9 |  |  |  | 7.9 | 7.7 | 7.8 | top, guide |  |
| 9 | Ancient Bone Bow (18680) | 7.5 |  |  |  | 7.5 | 7.4 | 7.4 | top |  |
| 10 | Assassin's Throwing Axe (21135) | 7.5 |  |  |  | 7.5 | 7.4 | 7.4 | top |  |
| 11 | Escape Plan (287026) | 7.5 |  |  |  | 7.5 | 7.4 | 7.4 | top |  |
| 12 | Crystal Slugthrower (20722) | 7.4 |  |  |  | 7.4 | 7.2 | 7.3 | top |  |
| 13 | Eaglehorn Long Bow (13023) | 7.0 |  |  |  | 7.0 | 6.9 | 6.9 | top |  |
| 14 | Truesight Rifle (280083) | 6.9 |  |  |  | 6.9 | 6.8 | 6.8 | top |  |
| 15 | Guttbuster (13139) | 6.6 |  |  |  | 6.6 | 6.5 | 6.6 | top |  |
| 16 | Archstrike Bow of Power (15289, suffix 1555) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top |  |
| 17 | Hawkeye Bow of Power (15296, suffix 1555) | 6.5 |  |  |  | 6.5 | 6.3 | 6.4 | top |  |
| 18 | Houndmaster's Rifle (11629) | 6.4 |  |  |  | 6.4 | 6.2 | 6.3 | top |  |
| 19 | Heartseeking Crossbow (13040) | 6.3 |  |  |  | 6.3 | 6.2 | 6.2 | top |  |
| 20 | Blasthorn Bow of Power (15288, suffix 1554) | 5.8 |  |  |  | 5.8 | 5.6 | 5.7 | top |  |

