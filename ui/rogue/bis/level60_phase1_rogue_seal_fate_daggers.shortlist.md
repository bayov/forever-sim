# Shortlist: rogue_seal_fate_daggers

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `f5ceb0580a7b18ff0654`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.3% (above 8% hit).

Final set: hit 12.3% (above 8% hit).

Weights per point (the six largest):

- current: Crit 8.6450, Expertise 7.4534, Hit 5.5810, Agility 0.6323, Strength 0.3515, AttackPower 0.3138
- below 8% hit: Hit 8.5923, Expertise 7.6736, Crit 7.4183, Agility 0.6298, Strength 0.3373, AttackPower 0.3011
- above 8% hit: Crit 8.4168, Expertise 6.9562, Hit 5.7712, Agility 0.6506, Strength 0.3485, AttackPower 0.3111

## head (30 of 919 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Mask (280877) | 28.3 |  |  | 7.3 | 35.6 | 40.1 | 36.2 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 2 | Bloodfang Hood (16908) | 33.3 |  |  |  | 33.3 | 31.7 | 33.5 | top, unvalued: Bloodfang Armor: 5 piece bonus not modelled | yes |
| 3 | Mask of Festering Madness (278237) | 24.6 |  |  |  | 24.6 | 28.1 | 25.3 | top |  |
| 4 | Outlaw's Collar (279253) | 27.4 |  |  |  | 27.4 | 25.5 | 27.4 | top, current |  |
| 5 | Mask of the Unforgiven (13404) | 20.3 |  |  |  | 20.3 | 25.1 | 20.4 | top, guide |  |
| 6 | Shadowcraft Cap (16707) | 15.5 |  |  | 6.3 | 21.8 | 21.6 | 22.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Eye of Rend (12587) | 21.7 |  |  |  | 21.7 | 21.1 | 21.4 | top, guide |  |
| 8 | Scarlet Executioner's Guise (284086) | 16.8 |  |  |  | 16.8 | 21.0 | 17.0 | top |  |
| 9 | Ragefury Eyepatch (11735) | 19.8 |  |  |  | 19.8 | 17.2 | 19.3 | top |  |
| 10 | Deathmaw's Guise (282049) | 19.0 |  |  |  | 19.0 | 17.7 | 19.0 | top |  |
| 11 | Supreme Crown of the Tiger (15439, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 12 | Adventurer's Bandana of Agility (10261, suffix 370) | 17.7 |  |  |  | 17.7 | 17.6 | 18.2 | top |  |
| 12 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 13 | Mighty Helmet of the Tiger (10150, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 14 | Nightshade Helmet of the Tiger (10226, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 15 | Grand Crown of the Tiger (15193, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 16 | Defias Enforcer's Mask (287019) | 17.6 |  |  |  | 17.6 | 17.4 | 17.0 | top, unvalued: set not in the sim |  |
| 17 | Hood of Twisted Renewal (278247) | 17.3 |  |  |  | 17.3 | 14.8 | 16.8 | top |  |
| 18 | Grovekeeper Antlers (280992) | 17.0 |  |  |  | 17.0 | 16.6 | 17.2 | top, unvalued: set not in the sim |  |
| 19 | Helm of Fire (8348) | 11.1 | 5.6 |  |  | 16.7 | 16.7 | 17.0 | top |  |
| 20 | Peerless Headband of the Tiger (15430, suffix 717) | 16.7 |  |  |  | 16.7 | 16.4 | 17.0 | top |  |
| 21 | Mask of the Dreadmother (278936) | 16.5 |  |  |  | 16.5 | 16.2 | 16.7 | top |  |
| 48 | Wildheart Cowl (16720) | 2.8 |  |  | 8.0 | 10.7 | 10.6 | 10.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Grovekeeper Cowl (280998) | 7.5 |  |  |  | 7.5 | 10.4 | 7.6 | unvalued: set not in the sim |  |
| 67 | Grovekeeper Headdress (280986) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | unvalued: set not in the sim |  |
| 75 | Dreadmist Mask (16698) | 1.4 |  |  | 0.3 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Crown (16686) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Crown (16693) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 125 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (27 of 527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 19.0 |  |  |  | 19.0 | 20.7 | 19.0 | top |  |
| 2 | Seed of Unreason (278271) | 19.9 |  |  |  | 19.9 | 18.3 | 19.6 | top | yes |
| 3 | Skywarden Pendant (278298) | 14.2 |  |  |  | 14.2 | 17.1 | 14.6 | top |  |
| 4 | Mark of Fordring (15411) | 16.8 |  |  |  | 16.8 | 15.2 | 16.5 | top, current |  |
| 5 | Amulet of the Darkmoon (19491) | 15.9 |  |  |  | 15.9 | 15.7 | 16.2 | top |  |
| 6 | Beads of Ogre Might (22150) | 13.4 |  |  |  | 13.4 | 16.1 | 13.5 | top, guide |  |
| 7 | Pendant of Celerity (22340) | 11.9 |  |  |  | 11.9 | 14.9 | 12.3 | top, guide |  |
| 8 | Gorget of Remorse (278475) | 12.6 |  |  |  | 12.6 | 14.0 | 12.4 | top |  |
| 9 | Riptide Pendant (278933) | 13.6 |  |  |  | 13.6 | 12.2 | 13.3 | top |  |
| 10 | Great Bear's Mark (278323) | 12.2 |  |  |  | 12.2 | 12.3 | 11.7 | top |  |
| 11 | Eskhandar's Collar (18205) | 9.2 |  |  | 2.7 | 11.9 | 10.6 | 11.6 | top |  |
| 12 | Horn of Ve'han (275736) | 7.6 |  |  |  | 7.6 | 11.5 | 7.9 | top, guide |  |
| 13 | Star of Mystaria (12103) | 7.5 |  |  |  | 7.5 | 11.4 | 7.8 | top |  |
| 14 | Sentimental Locket (276740) | 8.0 |  |  |  | 8.0 | 11.0 | 8.2 | top, guide |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 697) | 10.5 |  |  |  | 10.5 | 10.3 | 10.6 | top |  |
| 16 | Imperial Jewel (11933) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | top, guide |  |
| 17 | Scout's Medallion (19534) | 9.9 |  |  |  | 9.9 | 9.8 | 10.1 | top |  |
| 18 | Vermilion Necklace of the Tiger (12027, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 19 | Granite Necklace of the Tiger (12036, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 20 | Shockseed Amulet (278546) | 9.8 |  |  |  | 9.8 | 8.5 | 9.6 | top |  |
| 21 | Will of the Martyr (17044) | 9.8 |  |  |  | 9.8 | 9.4 | 9.7 | top |  |
| 22 | Jungle Necklace of Agility (12046, suffix 267) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 22 | Jungle Necklace of the Tiger (12046, suffix 694) | 9.5 |  |  |  | 9.5 | 9.3 | 9.6 | top |  |
| 23 | Evil Eye Pendant (18381) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 80 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 81 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 89 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (30 of 813 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 24.2 |  |  | 7.3 | 31.5 | 30.0 | 31.5 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkspear Pauldrons (272105) | 26.2 |  |  |  | 26.2 | 24.8 | 26.4 | top |  |
| 3 | Darkmantle Spaulders (226826) | 18.3 |  |  | 6.1 | 24.4 | 26.1 | 24.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Defiler's Leather Shoulders (20194) | 21.4 |  |  | 2.5 | 23.9 | 23.4 | 24.1 | top |  |
| 5 | Stormshroud Shoulders (15058) | 9.1 |  |  | 14.2 | 23.3 | 22.0 | 23.0 | top, guide |  |
| 6 | Grimstitch Spaulders (273930) | 22.5 |  |  |  | 22.5 | 21.1 | 22.6 | top |  |
| 7 | Shadowcraft Spaulders (16708) | 15.4 |  |  | 6.3 | 21.7 | 22.2 | 22.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Spaulders of Lost Paths (278421) | 17.6 |  |  |  | 17.6 | 20.5 | 18.1 | top |  |
| 9 | Truestrike Shoulders (12927) | 16.3 |  |  |  | 16.3 | 20.5 | 16.5 | top, guide |  |
| 10 | Twin Fang Mantle (278660) | 17.9 |  |  |  | 17.9 | 19.1 | 18.2 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 17.6 |  |  | 0.4 | 18.0 | 17.6 | 18.1 | top |  |
| 12 | Wyrmhide Spaulders (12082) | 12.1 |  |  |  | 12.1 | 16.5 | 12.4 | top, guide |  |
| 13 | Wyrmtongue Shoulders (13358) | 14.9 |  |  |  | 14.9 | 14.8 | 15.3 | top |  |
| 14 | Death's Clutch (14503) | 13.6 |  |  |  | 13.6 | 15.2 | 13.8 | top, guide |  |
| 15 | Dark Warder's Pauldrons (22241) | 14.9 |  |  |  | 14.9 | 14.7 | 15.2 | top |  |
| 16 | Spaulders of the Unseen (13116) | 14.2 |  |  |  | 14.2 | 14.1 | 14.6 | top |  |
| 17 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 18 | Supreme Shoulders of the Tiger (15441, suffix 708) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 19 | Mighty Spaulders of Agility (10153, suffix 363) | 13.3 |  |  |  | 13.3 | 13.2 | 13.7 | top |  |
| 20 | Defias Enforcer's Shoulderpads (276741) | 13.6 |  |  |  | 13.6 | 12.6 | 13.4 | top, unvalued: set not in the sim |  |
| 22 | Atal'ai Spaulders of Agility (10783, suffix 362) | 12.6 |  |  |  | 12.6 | 12.6 | 13.0 | top |  |
| 24 | Grand Shoulders of the Tiger (15693, suffix 705) | 12.8 |  |  |  | 12.8 | 12.6 | 13.0 | top |  |
| 26 | Grovekeeper Mantle (280993) | 12.1 |  |  |  | 12.1 | 11.8 | 12.2 | unvalued: set not in the sim |  |
| 32 | Grovekeeper Spaulders (280987) | 11.5 |  |  |  | 11.5 | 11.2 | 11.6 | unvalued: set not in the sim |  |
| 50 | Wildheart Spaulders (16718) | 0.7 |  |  | 8.0 | 8.7 | 8.7 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Grovekeeper Shoulderpads (280999) | 2.5 |  |  |  | 2.5 | 2.3 | 2.5 | unvalued: set not in the sim |  |
| 77 | Dreadmist Mantle (16701) | 1.2 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (24 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 14.8 |  |  | 2.7 | 17.5 | 19.2 | 17.4 | top |  |
| 2 | Cloak of the Unerring (278412) | 15.7 |  |  |  | 15.7 | 18.5 | 16.0 | top |  |
| 3 | Phantom Commander Cloak (278259) | 17.0 |  |  |  | 17.0 | 16.9 | 17.4 | top | yes |
| 4 | Howler's Furs (272414) | 14.7 |  |  |  | 14.7 | 17.3 | 14.8 | top, current |  |
| 5 | Omenfur Pelt (278962) | 14.8 |  |  |  | 14.8 | 16.2 | 15.2 | top |  |
| 6 | Cape of the Black Baron (13340) | 15.8 |  |  |  | 15.8 | 15.5 | 16.0 | top, guide |  |
| 7 | Deathguard's Cloak (20068) | 14.2 |  |  |  | 14.2 | 13.8 | 14.2 | top |  |
| 8 | Drape of the Black Thorn (278215) | 13.7 |  |  |  | 13.7 | 12.3 | 13.4 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 11.3 |  |  |  | 11.3 | 11.1 | 11.4 | top |  |
| 10 | Shifting Cloak (18511) | 11.1 |  |  |  | 11.1 | 11.0 | 11.4 | top, guide |  |
| 11 | Blackveil Cape (11626) | 11.0 |  |  |  | 11.0 | 10.8 | 11.2 | top, guide |  |
| 12 | Astral Veil (278539) | 7.5 |  |  |  | 7.5 | 10.8 | 7.7 | top |  |
| 13 | Shadow Prowler's Cloak (22269) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top, guide |  |
| 14 | Windserpent Scaled Cloak (284866) | 9.1 |  |  |  | 9.1 | 10.6 | 9.4 | top |  |
| 15 | Decayer's Drape (278270) | 7.5 |  |  |  | 7.5 | 10.3 | 7.6 | top |  |
| 16 | Master's Cloak of the Tiger (10249, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 17 | Adventurer's Cape of the Tiger (10258, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 18 | Masterwork Cape of the Tiger (10267, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 19 | Supreme Cape of the Tiger (15437, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 20 | Blisterbane Wrap (12552) | 9.6 |  |  |  | 9.6 | 9.6 | 9.9 | top |  |
| 21 | Predator's Shroud (287044) | 9.7 |  |  |  | 9.7 | 9.5 | 9.8 | top |  |
| 23 | Mercurial Cloak of Agility (10159, suffix 267) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 24 | Dark Phantom Cape (13122) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 44 | Horseman's Unyielding Shroud (284100) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | unvalued: set not in the sim |  |

## chest (29 of 1206 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Chestpiece (280879) | 34.8 |  |  | 7.3 | 42.1 | 45.3 | 42.7 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Dawn Armor (252483) | 37.6 |  |  |  | 37.6 | 39.3 | 38.3 | top, current |  |
| 3 | Scarletfang Vest (278935) | 33.4 |  |  |  | 33.4 | 39.2 | 34.3 | top |  |
| 4 | Breastplate of Bloodthirst (12757) | 30.6 |  |  |  | 30.6 | 33.3 | 31.3 | top |  |
| 5 | Timbermaw Tunic (252484) | 31.6 |  |  |  | 31.6 | 29.9 | 31.6 | top, guide |  |
| 6 | Stormshroud Armor (15056) | 17.3 |  |  | 14.2 | 31.5 | 29.0 | 31.0 | top, guide |  |
| 7 | Shadowcraft Tunic (16721) | 21.4 |  |  | 6.3 | 27.7 | 30.0 | 28.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 29.0 |  |  |  | 29.0 | 27.3 | 29.0 | top |  |
| 9 | Tunic of the Restless (278449) | 25.4 |  |  |  | 25.4 | 28.3 | 26.1 | top |  |
| 10 | Tombstone Breastplate (13944) | 22.0 |  |  |  | 22.0 | 19.3 | 21.5 | top, guide |  |
| 11 | Cadaverous Armor (14637) | 19.2 |  |  | 2.3 | 21.5 | 20.8 | 21.4 | top |  |
| 12 | Grovekeeper Leathers (280994) | 20.1 |  |  |  | 20.1 | 19.7 | 20.4 | top, unvalued: set not in the sim |  |
| 13 | Nightbrace Tunic (12603) | 19.9 |  |  |  | 19.9 | 19.2 | 19.8 | top |  |
| 14 | Defias Enforcer's Chest (287020) | 19.2 |  |  |  | 19.2 | 19.0 | 19.6 | top, unvalued: set not in the sim |  |
| 15 | Mighty Tunic of the Tiger (10151, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 16 | Nightshade Tunic of the Tiger (10220, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 17 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 18 | Supreme Breastplate of the Tiger (15442, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 19 | Grand Breastplate of Agility (15195, suffix 370) | 17.7 |  |  |  | 17.7 | 17.6 | 18.2 | top |  |
| 19 | Grand Breastplate of the Tiger (15195, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 20 | Peerless Armor of Agility (15433, suffix 370) | 17.7 |  |  |  | 17.7 | 17.6 | 18.2 | top |  |
| 20 | Peerless Armor of the Tiger (15433, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 38 | Grovekeeper Armor (280988) | 13.9 |  |  |  | 13.9 | 13.6 | 14.1 | unvalued: set not in the sim |  |
| 43 | Grovekeeper Vest (281000) | 8.5 |  |  |  | 8.5 | 12.0 | 8.7 | unvalued: set not in the sim |  |
| 51 | Wildheart Vest (16706) | 0.7 |  |  | 8.0 | 8.7 | 8.6 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Robe (16700) | 1.4 |  |  | 0.3 | 1.8 | 1.7 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Robes (16688) | 1.0 |  |  | 0.3 | 1.4 | 1.3 | 1.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Robe (16690) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (28 of 673 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 16.2 |  |  |  | 16.2 | 16.0 | 16.5 | top | yes |
| 2 | Shadowcraft Bracers (16710) | 9.7 |  |  | 6.3 | 16.0 | 16.0 | 16.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Darkmantle Bracers (226830) | 9.9 |  |  | 6.1 | 16.0 | 15.9 | 16.2 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Bands of the Abyss (278435) | 15.6 |  |  |  | 15.6 | 15.4 | 15.9 | top |  |
| 5 | Forest Stalker's Bracers (19589) | 14.2 |  |  |  | 14.2 | 14.0 | 14.5 | top |  |
| 6 | Bracers of the Eclipse (18375) | 14.2 |  |  |  | 14.2 | 13.8 | 14.3 | top, guide |  |
| 7 | Astral Bindings (278300) | 13.7 |  |  |  | 13.7 | 13.6 | 13.2 | top |  |
| 8 | Deepfury Bracers (13120) | 11.0 |  |  |  | 11.0 | 10.9 | 11.3 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 7.8 |  |  |  | 7.8 | 10.7 | 8.0 | top, guide |  |
| 10 | Black Court Bindings (279047) | 7.8 |  |  |  | 7.8 | 10.7 | 8.0 | top |  |
| 11 | Wristguards of Renown (22204) | 9.9 |  |  |  | 9.9 | 9.7 | 10.0 | top, guide |  |
| 12 | Mighty Armsplints of the Tiger (10147, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 13 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 14 | Supreme Bracers of the Tiger (15436, suffix 696) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 15 | Warpwood Bracers (270124) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 16 | Wildheart Bracers (16714) | 1.9 |  |  | 8.0 | 9.9 | 9.8 | 9.9 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Nightshade Armguards of Agility (10223, suffix 267) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 19 | Cinderhide Armsplints of Agility (11764, suffix 267) | 9.5 |  |  |  | 9.5 | 9.4 | 9.8 | top |  |
| 20 | Dreamsap Wristguards (278542) | 6.5 |  |  |  | 6.5 | 9.5 | 6.7 | top |  |
| 21 | Grand Armguards of Agility (15188, suffix 212) | 8.9 |  |  |  | 8.9 | 8.8 | 9.1 | top |  |
| 21 | Grand Armguards of the Tiger (15188, suffix 693) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top |  |
| 22 | Peerless Bracers of Agility (15425, suffix 212) | 8.9 |  |  |  | 8.9 | 8.8 | 9.1 | top |  |
| 22 | Peerless Bracers of the Tiger (15425, suffix 693) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top |  |
| 23 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top |  |
| 48 | Magister's Bindings (16683) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Devout Bracers (16697) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (28 of 902 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Gloves (280875) | 23.2 |  |  | 7.3 | 30.5 | 29.0 | 30.5 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Gloves (21278) | 14.2 |  |  | 14.2 | 28.4 | 30.2 | 28.4 | top, guide |  |
| 3 | Darkmantle Grips (226828) | 17.4 |  |  | 6.1 | 23.5 | 23.3 | 23.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Devilsaur Gauntlets (15063) | 17.8 |  |  | 5.6 | 23.4 | 21.7 | 23.0 | top, guide |  |
| 5 | Raider Gloves (272099) | 21.5 |  |  |  | 21.5 | 21.2 | 22.0 | top |  |
| 6 | Grimstitch Gloves (273929) | 20.9 |  |  |  | 20.9 | 19.5 | 20.9 | top |  |
| 7 | Shadowcraft Gloves (16712) | 12.4 |  |  | 6.3 | 18.7 | 18.5 | 18.9 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Raider Gloves (272100) | 18.5 |  |  |  | 18.5 | 18.3 | 18.9 | top |  |
| 9 | Timbermaw Brawlers (19049) | 16.6 |  |  |  | 16.6 | 16.2 | 16.8 | top, guide |  |
| 10 | Cadaverous Gloves (14640) | 14.1 |  |  | 2.3 | 16.5 | 15.9 | 16.4 | top |  |
| 11 | Godhunter Grips (278390) | 15.5 |  |  |  | 15.5 | 15.2 | 15.7 | top |  |
| 12 | Gloves of Bitter Service (278464) | 12.4 |  |  |  | 12.4 | 15.2 | 12.6 | top |  |
| 13 | Gordok's Gloves (18368) | 14.7 |  |  |  | 14.7 | 13.4 | 14.6 | top |  |
| 14 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 14.4 |  |  |  | 14.4 | 14.2 | 14.6 | top |  |
| 15 | Studded Timbermaw Brawlers (227809) | 13.9 |  |  |  | 13.9 | 13.5 | 14.0 | top |  |
| 16 | Grovekeeper Gauntlets (280991) | 13.8 |  |  |  | 13.8 | 13.8 | 13.3 | top, unvalued: set not in the sim |  |
| 17 | Adventurer's Gloves of Agility (10260, suffix 363) | 13.3 |  |  |  | 13.3 | 13.2 | 13.7 | top |  |
| 17 | Adventurer's Gloves of the Tiger (10260, suffix 706) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top |  |
| 18 | Supreme Gloves of Agility (15438, suffix 363) | 13.3 |  |  |  | 13.3 | 13.2 | 13.7 | top |  |
| 18 | Supreme Gloves of the Tiger (15438, suffix 706) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top |  |
| 19 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top |  |
| 20 | Skul's Fingerbone Claws (13395) | 13.6 |  |  |  | 13.6 | 13.0 | 13.4 | top |  |
| 21 | Panic Hands (260211) | 13.3 |  |  |  | 13.3 | 13.0 | 13.5 | top |  |
| 47 | Dreadmist Wraps (16705) | 6.1 |  |  | 0.3 | 6.4 | 9.4 | 6.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Wildheart Gloves (16717) | 0.2 |  |  | 8.0 | 8.2 | 8.2 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Grovekeeper Grips (281003) | 1.9 |  |  |  | 1.9 | 1.7 | 1.8 | unvalued: set not in the sim |  |
| 84 | Magister's Gloves (16684) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Gloves (16692) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (26 of 753 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 24.9 |  |  |  | 24.9 | 30.8 | 25.6 | top, current | yes |
| 2 | Moonsplitter Cord (278308) | 25.2 |  |  |  | 25.2 | 23.8 | 25.4 | top |  |
| 3 | Defiler's Leather Girdle (20190) | 19.6 |  |  | 2.5 | 22.0 | 20.4 | 21.7 | top |  |
| 4 | Darkmantle Belt (226832) | 14.8 |  |  | 6.1 | 20.9 | 20.6 | 21.1 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 5 | Ferocity of the Timbermaw (227805) | 20.2 |  |  |  | 20.2 | 19.8 | 20.5 | top |  |
| 6 | Winterhide Cinch (278616) | 20.4 |  |  |  | 20.4 | 20.3 | 20.1 | top |  |
| 7 | Shadowcraft Belt (16713) | 12.4 |  |  | 6.3 | 18.7 | 18.5 | 18.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Might of the Timbermaw (19044) | 16.6 |  |  |  | 16.6 | 16.2 | 16.8 | top, guide |  |
| 9 | Cadaverous Belt (14636) | 13.0 |  |  | 2.3 | 15.3 | 14.8 | 15.2 | top |  |
| 10 | Defiler's Leather Girdle (20193) | 15.1 |  |  |  | 15.1 | 13.7 | 14.9 | top |  |
| 11 | Belt of the Trickster (22325) | 14.2 |  |  |  | 14.2 | 14.2 | 14.6 | top, guide |  |
| 12 | Skulker's Leather Waistguard (252474) | 13.4 |  |  |  | 13.4 | 13.2 | 13.7 | top, guide |  |
| 13 | Adventurer's Belt of the Tiger (10259, suffix 706) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top |  |
| 14 | Cloudrunner Girdle (13252) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top, guide |  |
| 15 | Supreme Sash of the Tiger (15434, suffix 706) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top |  |
| 16 | Mugger's Belt (18505) | 9.2 |  | 4.4 |  | 13.6 | 12.3 | 13.4 | top |  |
| 17 | Wildkeeper's Cord (278204) | 9.0 |  |  |  | 9.0 | 13.5 | 9.3 | top |  |
| 18 | Belt of Shadows (260196) | 13.1 |  |  |  | 13.1 | 12.9 | 13.3 | top |  |
| 19 | Cord of Ancient Burden (278497) | 12.9 |  |  |  | 12.9 | 12.7 | 13.2 | top |  |
| 20 | Prowler's Leather Waistguard (252473) | 12.9 |  |  |  | 12.9 | 12.6 | 13.1 | top |  |
| 21 | Mighty Girdle of the Tiger (10145, suffix 705) | 12.8 |  |  |  | 12.8 | 12.6 | 13.0 | top |  |
| 42 | Defiler's Lizardhide Girdle (20171) | 8.9 |  |  | 0.4 | 9.3 | 8.0 | 9.0 | set partner |  |
| 50 | Wildheart Belt (16716) | 0.6 |  |  | 8.0 | 8.5 | 8.5 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Belt (16702) | 1.1 |  |  | 0.3 | 1.5 | 1.4 | 1.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Belt (16685) | 0.9 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (28 of 993 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 28.3 |  |  | 7.3 | 35.6 | 40.1 | 36.2 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Pants (15057) | 17.3 |  |  | 14.2 | 31.5 | 29.0 | 31.0 | top |  |
| 3 | Grimstitch Pants (273928) | 26.7 |  |  |  | 26.7 | 30.9 | 27.3 | top |  |
| 4 | Devilsaur Leggings (15062) | 23.5 |  |  | 5.6 | 29.1 | 27.3 | 28.8 | top, guide |  |
| 5 | Plaguehound Leggings (18736) | 24.9 |  |  |  | 24.9 | 27.8 | 25.6 | top, guide |  |
| 6 | Outrider's Leather Pants (22740) | 27.4 |  |  |  | 27.4 | 26.0 | 27.6 | top, current |  |
| 7 | Darkmantle Pants (226827) | 19.8 |  |  | 6.1 | 25.9 | 27.3 | 26.4 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 8 | Dusksong Dungarees (278294) | 25.8 |  |  |  | 25.8 | 24.5 | 26.1 | top |  |
| 9 | Greatbear Legguards (278958) | 24.0 |  |  |  | 24.0 | 23.9 | 23.7 | top |  |
| 10 | Blademaster Leggings (12963) | 21.8 |  |  |  | 21.8 | 23.2 | 21.7 | top, guide |  |
| 11 | Shadowcraft Pants (16709) | 16.3 |  |  | 6.3 | 22.6 | 22.5 | 23.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Warbear Woolies (15065) | 21.7 |  |  |  | 21.7 | 21.2 | 21.9 | top |  |
| 13 | Defias Enforcer's Legguards (276746) | 18.2 |  |  |  | 18.2 | 21.2 | 18.8 | top, guide: set not in the sim |  |
| 14 | Cadaverous Leggings (14638) | 17.0 |  |  | 2.3 | 19.3 | 18.6 | 19.2 | top |  |
| 15 | Mighty Leggings of the Tiger (10152, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 16 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 17 | Supreme Leggings of the Tiger (15440, suffix 723) | 18.7 |  |  |  | 18.7 | 18.4 | 19.0 | top |  |
| 18 | Grovekeeper Leggings (280989) | 18.0 |  |  |  | 18.0 | 17.7 | 18.3 | top, unvalued: set not in the sim |  |
| 19 | Nightshade Leggings of Agility (10227, suffix 370) | 17.7 |  |  |  | 17.7 | 17.6 | 18.2 | top |  |
| 19 | Nightshade Leggings of the Tiger (10227, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 20 | Grand Legguards of Agility (15194, suffix 370) | 17.7 |  |  |  | 17.7 | 17.6 | 18.2 | top |  |
| 20 | Grand Legguards of the Tiger (15194, suffix 720) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 21 | Grovekeeper Kilt (280995) | 17.3 |  |  |  | 17.3 | 17.0 | 17.5 | unvalued: set not in the sim |  |
| 40 | Wildheart Kilt (16719) | 5.2 |  |  | 8.0 | 13.2 | 12.9 | 13.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Magister's Leggings (16687) | 5.9 |  |  | 0.3 | 6.2 | 8.9 | 6.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Grovekeeper Trousers (281001) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | unvalued: set not in the sim |  |
| 91 | Dreadmist Leggings (16699) | 1.2 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Skirt (16694) | 0.9 |  |  | 0.3 | 1.3 | 1.2 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 821 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 21.8 |  |  | 7.3 | 29.1 | 32.6 | 29.8 | top, guide: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Darkmantle Footpads (226831) | 19.6 |  |  | 6.1 | 25.7 | 27.8 | 26.3 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 3 | Stillwater Striders (278930) | 24.4 |  |  |  | 24.4 | 23.1 | 24.6 | top |  |
| 4 | Grimstitch Boots (273931) | 19.9 |  |  |  | 19.9 | 23.2 | 20.5 | top |  |
| 5 | Shadowcraft Boots (16711) | 15.3 |  |  | 6.3 | 21.6 | 22.4 | 22.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Foreststalker Treads (278480) | 20.8 |  |  |  | 20.8 | 19.5 | 20.9 | top |  |
| 7 | Grovewalker Treads (278211) | 17.9 |  |  |  | 17.9 | 17.7 | 18.2 | top |  |
| 8 | Grovekeeper Sandals (280996) | 17.5 |  |  |  | 17.5 | 17.2 | 17.8 | top, unvalued: set not in the sim |  |
| 9 | Drudge Boots (21532) | 16.1 |  |  |  | 16.1 | 15.8 | 16.3 | top |  |
| 10 | Summitrider Footpads (278274) | 10.9 |  |  |  | 10.9 | 16.2 | 11.2 | top |  |
| 11 | Apprentice's Protective Treads (280078) | 16.1 |  |  |  | 16.1 | 14.8 | 16.0 | top |  |
| 12 | Dunestalker's Boots (20715) | 15.6 |  |  |  | 15.6 | 15.4 | 15.9 | top |  |
| 13 | Defiler's Leather Boots (20186) | 13.2 |  |  | 2.5 | 15.7 | 15.4 | 15.8 | top |  |
| 14 | Swiftwalker Boots (12553) | 15.3 |  |  |  | 15.3 | 15.2 | 15.7 | top, guide |  |
| 15 | Mongoose Boots (18506) | 14.9 |  |  |  | 14.9 | 14.8 | 15.3 | top, guide |  |
| 16 | Supreme Shoes of the Tiger (15435, suffix 708) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 17 | Boots of Hidden Tracks (278503) | 13.6 |  |  |  | 13.6 | 13.5 | 14.0 | top |  |
| 18 | Mighty Boots of Agility (10146, suffix 363) | 13.3 |  |  |  | 13.3 | 13.2 | 13.7 | top |  |
| 19 | Adventurer's Boots of Agility (10257, suffix 363) | 13.3 |  |  |  | 13.3 | 13.2 | 13.7 | top |  |
| 20 | Albino Crocscale Boots (17728) | 12.8 |  |  |  | 12.8 | 12.8 | 13.2 | top |  |
| 21 | Pads of the Dread Wolf (13210) | 13.1 |  |  |  | 13.1 | 12.5 | 13.0 | top, guide |  |
| 23 | Grand Boots of Agility (15189, suffix 362) | 12.6 |  |  |  | 12.6 | 12.6 | 13.0 | top |  |
| 25 | Grovekeeper Treads (280990) | 10.8 |  |  |  | 10.8 | 13.0 | 10.9 | top, unvalued: set not in the sim |  |
| 33 | Defiler's Lizardhide Boots (20167) | 10.7 |  |  | 0.4 | 11.1 | 10.8 | 11.1 | set partner |  |
| 43 | Cadaverous Walkers (14641) | 8.3 |  |  | 2.3 | 10.6 | 10.3 | 10.5 | set partner |  |
| 46 | Grovekeeper Stompers (281002) | 7.0 |  |  |  | 7.0 | 9.9 | 7.1 | unvalued: set not in the sim |  |
| 49 | Defias Enforcer's Prowlers (287021) | 9.4 |  |  |  | 9.4 | 9.0 | 9.3 | unvalued: set not in the sim |  |
| 58 | Wildheart Boots (16715) | 0.6 |  |  | 8.0 | 8.6 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Sandals (16704) | 1.2 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Sandals (16691) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Stormcloth Boots (10039) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## finger (28 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 17.1 |  |  |  | 17.1 | 21.5 | 17.6 | top |  |
| 2 | Don Julio's Band (19325) | 19.0 |  |  |  | 19.0 | 20.6 | 18.9 | top, current | yes |
| 3 | Loop of Lingering Echoes (278433) | 19.9 |  |  |  | 19.9 | 18.3 | 19.6 | top | yes |
| 4 | Warden's Signet of Ferocity (275981) | 16.8 |  |  |  | 16.8 | 19.3 | 16.9 | top, guide |  |
| 5 | Watcher's Signet of Ferocity (275976) | 15.5 |  |  |  | 15.5 | 18.1 | 15.6 | top |  |
| 6 | Cutthroat's Signet (272408) | 14.7 |  |  |  | 14.7 | 17.7 | 15.2 | top, current |  |
| 7 | Tracker's Signet of Ferocity (275972) | 13.5 |  |  |  | 13.5 | 16.2 | 13.6 | top |  |
| 8 | Band of the Better Half (284716) | 15.6 |  |  |  | 15.6 | 15.6 | 15.0 | top, unvalued: set not in the sim |  |
| 9 | Initiate's Signet of Ferocity (275968) | 12.2 |  |  |  | 12.2 | 15.0 | 12.4 | top |  |
| 10 | Tarnished Elven Ring (18500) | 11.9 |  |  |  | 11.9 | 14.9 | 12.3 | top, guide |  |
| 11 | Blackstone Ring (17713) | 12.1 |  |  |  | 12.1 | 14.8 | 12.2 | top, guide |  |
| 12 | Ring of Last Light (278311) | 14.3 |  |  |  | 14.3 | 12.8 | 14.0 | top |  |
| 13 | Ring of Violet Diamonds (278921) | 14.2 |  |  |  | 14.2 | 14.1 | 13.6 | top |  |
| 14 | Painweaver Band (13098) | 12.7 |  |  |  | 12.7 | 11.4 | 12.5 | top, guide |  |
| 15 | Legionnaire's Band (19510) | 11.5 |  |  |  | 11.5 | 11.3 | 11.6 | top |  |
| 16 | Band of the Bound Wyrm (278395) | 8.1 |  |  |  | 8.1 | 11.6 | 8.3 | top |  |
| 17 | Opal Ring of the Tiger (11980, suffix 699) | 10.8 |  |  |  | 10.8 | 10.6 | 11.0 | top |  |
| 18 | Prismatic Band of the Tiger (12017, suffix 697) | 10.5 |  |  |  | 10.5 | 10.3 | 10.6 | top |  |
| 19 | Magma Forged Band (22255) | 10.3 |  |  |  | 10.3 | 10.2 | 10.5 | top |  |
| 20 | Nighthunt Signet (278547) | 10.0 |  |  |  | 10.0 | 9.8 | 10.1 | top |  |
| 21 | Innervating Band (18701) | 9.8 |  |  |  | 9.8 | 9.8 | 10.1 | top |  |
| 22 | Warden's Signet of Brilliance (275982) | 10.1 |  |  |  | 10.1 | 8.7 | 9.8 | top |  |
| 29 | Venomvessel Ring (280015) | 6.6 |  |  |  | 6.6 | 9.8 | 6.8 | top, guide |  |
| 31 | Don Mauricio's Band of Domination (22433) | 9.6 |  |  |  | 9.6 | 8.4 | 9.4 | guide |  |
| 33 | Rune Band of Wizardry (22339) | 6.6 |  |  |  | 6.6 | 9.5 | 6.8 | guide |  |
| 46 | Signet of the Soulless Rider (284102) | 7.7 |  |  |  | 7.7 | 9.0 | 7.8 | unvalued: set not in the sim |  |
| 57 | Ring of Demonic Guile (18314) | 5.6 |  |  |  | 5.6 | 8.6 | 5.8 | guide |  |
| 152 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.6 | 12.1 |  |  | 20.7 | 19.5 | 20.5 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | top |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.2 |  |  | 14.2 | 14.2 | 14.2 | top |  |
| 5 | Hand of Justice (11815) | 3.8 | 7.9 |  |  | 11.7 | 11.6 | 11.7 | top, guide |  |
| 6 | Behemoth Bones (280065) | 10.7 |  |  |  | 10.7 | 10.2 | 10.6 | top, guide |  |
| 7 | Prism of Duality (278304) | 6.7 |  |  |  | 6.7 | 10.3 | 6.9 | top |  |
| 8 | Rune of the Guard Captain (19120) | 8.3 |  |  |  | 8.3 | 10.2 | 8.4 | top |  |
| 9 | Counterattack Lodestone (18537) | 9.4 |  |  |  | 9.4 | 9.0 | 9.3 | top, guide |  |
| 10 | The Hanging Thread (278939) | 9.4 |  |  |  | 9.4 | 9.0 | 9.3 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 8.2 | 0.7 |  |  | 8.9 | 9.1 | 8.3 | top, guide |  |
| 12 | Smolderweb's Eye (13213) | 5.6 |  |  |  | 5.6 | 8.6 | 5.8 | top, guide |  |
| 13 | Royal Seal of Eldre'Thalas (18465) | 5.6 |  |  |  | 5.6 | 8.6 | 5.8 | top |  |
| 14 | Flamebreak Talisman (280071) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top, guide |  |
| 18 | Barov Peasant Caller (14022) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 20 | Winds of Tanaris (286556) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 22 | Cannonball Runner (13382) | 2.8 |  |  |  | 2.8 | 4.3 | 2.9 | guide: unmodelled use |  |
| 32 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 34 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 42 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (23 of 168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 5.9 |  | 1.2 |  | 7.1 | 10.1 | 7.3 | top |  |
| 3 | Alcor's Sunrazor (14555) | 0.0 | 6.8 | -1.7 |  | 5.1 | 5.1 | 5.1 | top, guide |  |
| 4 | Heartseeker (12783) | 11.2 |  | -8.5 |  | 2.6 | 1.4 | 2.5 | top, guide |  |
| 5 | Shadowblade (2163) | 8.7 | 4.9 | -15.4 |  | -1.8 | 1.2 | -1.5 | top |  |
| 6 | Tooth of the Matriarch (280021) | 10.6 |  | -9.7 |  | 0.9 | 0.3 | 1.0 | top, guide |  |
| 7 | Glacial Blade (19099) | 6.3 | 1.9 | -7.6 |  | 0.7 | 0.7 | 0.9 | top |  |
| 8 | Scout's Blade (19542) | 8.4 |  | -9.0 |  | -0.6 | -0.6 | -0.3 | top |  |
| 9 | The Lobotomizer (19324) | 0.0 | 4.8 | -5.4 |  | -0.7 | -0.7 | -0.7 | top, guide |  |
| 10 | King Mosh's Tooth (286613) | 11.0 |  | -13.7 |  | -2.7 | -2.9 | -2.5 | top, guide |  |
| 11 | Bonescraper (13368) | 9.4 |  | -13.1 |  | -3.6 | -4.0 | -3.7 | top, guide |  |
| 12 | Specter's Blade (18758) | 7.5 |  | -11.4 |  | -3.8 | -4.2 | -3.9 | top |  |
| 13 | Pip's Skinner (12709) | 6.3 |  | -10.5 |  | -4.3 | -4.5 | -4.3 | top, guide |  |
| 14 | Scarlet Kris (5267) | 6.7 |  | -12.0 |  | -5.3 | -5.3 | -5.1 | top, guide |  |
| 15 | Darrowspike (13984) | 0.0 | 6.2 | -11.5 |  | -5.3 | -5.3 | -5.3 | top |  |
| 16 | Frightalon (14024) | 6.3 |  | -14.5 |  | -8.2 | -8.5 | -8.3 | top, guide |  |
| 17 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 7.9 |  | -16.9 |  | -9.0 | -9.1 | -8.9 | top |  |
| 18 | Dark Whisper Blade (20720) | 1.3 |  | -10.5 |  | -9.2 | -9.3 | -9.3 | top |  |
| 19 | Tunnelweb Pincer (280085) | 8.4 |  | -20.3 |  | -11.8 | -12.4 | -11.8 | top |  |
| 20 | Demon Blade of Agility (15246, suffix 173) | 7.6 |  | -20.5 |  | -12.9 | -12.9 | -12.7 | top |  |
| 21 | Keris of Zul'Serak (12582) | 0.0 | 1.6 | -14.5 |  | -12.9 | -12.9 | -12.9 | top |  |
| 31 | Enchanted Azsharite Felbane Dagger (10697) | 5.6 |  | -23.8 |  | -18.2 | -18.4 | -18.2 | unvalued: unmodelled use |  |
| 34 | Julie's Dagger (6660) | 0.0 |  | -19.8 |  | -19.8 | -19.8 | -19.8 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 601 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Left Claw (18202) | 7.5 | 1.8 | -3.9 | 2.7 | 8.1 | 8.0 | 8.2 | top | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 5.9 |  | -2.5 |  | 3.3 | 6.3 | 3.5 | top |  |
| 3 | Distracting Dagger (18392) | 5.6 |  |  |  | 5.6 | 5.7 | 5.4 | top, current |  |
| 4 | Ironwood Blade (279259) | 8.8 |  | -6.1 |  | 2.8 | 5.7 | 3.0 | top, guide |  |
| 5 | Felstriker (12590) | 0.0 | 29.0 | -23.6 |  | 5.4 | 5.4 | 5.4 | top, current |  |
| 6 | Greenhammer (279261) | 11.1 |  | -9.8 |  | 1.3 | 4.3 | 1.6 | top, guide |  |
| 7 | Alcor's Sunrazor (14555) | 0.0 | 4.5 | -2.1 |  | 2.4 | 2.4 | 2.4 | top, guide |  |
| 8 | Talon of Tor'Rel (280012) | 5.2 |  | -3.4 |  | 1.8 | 1.6 | 1.8 | top |  |
| 9 | Flurry Axe (871) | 0.0 | 12.9 | -11.4 |  | 1.5 | 1.5 | 1.5 | top |  |
| 10 | Bone Slicing Hatchet (18737) | 8.4 |  | -8.3 |  | 0.1 | 0.1 | 0.4 | top |  |
| 11 | Shadowblade (2163) | 8.7 | 3.1 | -14.5 |  | -2.6 | 0.4 | -2.4 | top |  |
| 12 | Bonescraper (13368) | 9.4 |  | -9.3 |  | 0.2 | -0.2 | 0.1 | top, guide |  |
| 13 | Stormwraith's Talon (278220) | 8.7 |  | -9.1 |  | -0.4 | -1.1 | -0.4 | top |  |
| 14 | Tooth of the Matriarch (280021) | 10.6 |  | -11.4 |  | -0.7 | -1.4 | -0.7 | top, guide |  |
| 15 | Beastbreaker (278222) | 5.9 |  | -6.7 |  | -0.8 | -1.0 | -0.8 | top |  |
| 16 | King Mosh's Tooth (286613) | 11.0 |  | -12.1 |  | -1.1 | -1.3 | -0.9 | top, guide |  |
| 17 | Scarlet Kris (5267) | 6.7 |  | -8.1 |  | -1.4 | -1.5 | -1.3 | top, guide |  |
| 18 | Lefty's Brass Knuckle (22317) | 10.4 |  | -12.3 |  | -1.9 | -2.1 | -1.7 | top |  |
| 19 | Mirah's Song (15806) | 8.9 |  | -10.9 |  | -2.0 | -2.2 | -1.9 | top |  |
| 20 | Scout's Blade (19542) | 8.4 |  | -11.2 |  | -2.7 | -2.8 | -2.5 | top |  |
| 21 | Heartseeker (12783) | 11.2 |  | -13.8 |  | -2.6 | -3.8 | -2.8 | top, guide |  |
| 24 | Frightalon (14024) | 6.3 |  | -10.0 |  | -3.8 | -4.0 | -3.8 | guide |  |
| 39 | The Lobotomizer (19324) | 0.0 | 3.1 | -10.7 |  | -7.5 | -7.5 | -7.5 | guide |  |
| 48 | Enchanted Azsharite Felbane Dagger (10697) | 5.6 |  | -15.0 |  | -9.3 | -9.6 | -9.4 | unvalued: unmodelled use |  |
| 67 | Julie's Dagger (6660) | 0.0 |  | -12.5 |  | -12.5 | -12.5 | -12.5 | unvalued: unmodelled chance on hit |  |
| 97 | Hurd Smasher (13198) | 0.0 |  | -16.8 |  | -16.8 | -16.8 | -16.8 | unvalued: unmodelled chance on hit |  |
| 106 | Jang'thraze the Protector (9380) | 0.0 |  | -18.1 |  | -18.1 | -18.1 | -18.1 | unvalued: unmodelled use, chance on hit |  |
| 125 | Fist of the Damned (10804) | 0.0 |  | -20.3 |  | -20.3 | -20.3 | -20.3 | unvalued: unmodelled chance on hit |  |
| 135 | Serenity (12781) | 0.0 |  | -24.9 |  | -24.9 | -24.9 | -24.9 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 330 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 10.2 |  |  |  | 10.2 | 13.0 | 10.3 | top | yes |
| 2 | Satyr's Bow (18323) | 6.8 |  |  |  | 6.8 | 9.8 | 7.0 | top, guide |  |
| 3 | Blackcrow (12651) | 6.9 |  |  |  | 6.9 | 9.6 | 7.1 | top, guide |  |
| 4 | Precisely Calibrated Boomstick (2100) | 8.7 |  |  |  | 8.7 | 8.1 | 8.8 | top, current |  |
| 5 | Deep Jungle Rifle (280020) | 7.4 |  |  |  | 7.4 | 8.7 | 7.4 | top, guide |  |
| 6 | Bloodseeker (19107) | 7.2 |  |  |  | 7.2 | 7.1 | 7.3 | top, guide |  |
| 7 | Ancient Bone Bow (18680) | 7.0 |  |  |  | 7.0 | 6.9 | 7.2 | top |  |
| 8 | Assassin's Throwing Axe (21135) | 7.0 |  |  |  | 7.0 | 6.9 | 7.2 | top |  |
| 9 | Escape Plan (287026) | 7.0 |  |  |  | 7.0 | 6.9 | 7.2 | top |  |
| 10 | Truesight Rifle (280083) | 7.0 |  |  |  | 7.0 | 6.3 | 6.8 | top |  |
| 11 | Riphook (12653) | 6.9 |  |  |  | 6.9 | 6.6 | 6.8 | top |  |
| 12 | Eaglehorn Long Bow (13023) | 6.5 |  |  |  | 6.5 | 6.4 | 6.7 | top |  |
| 13 | Crystal Slugthrower (20722) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 14 | Guttbuster (13139) | 6.1 |  |  |  | 6.1 | 6.1 | 6.3 | top |  |
| 15 | Heartseeking Crossbow (13040) | 5.8 |  |  |  | 5.8 | 5.8 | 6.0 | top |  |
| 16 | Archstrike Bow of the Tiger (15289, suffix 684) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | top |  |
| 17 | Hawkeye Bow of Agility (15296, suffix 168) | 5.7 |  |  |  | 5.7 | 5.7 | 5.9 | top |  |
| 18 | Houndmaster's Rifle (11629) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top |  |
| 19 | Gryphonwing Long Bow (13022) | 5.2 |  |  |  | 5.2 | 5.2 | 5.4 | top |  |
| 20 | Noggle's Razorblade (287076) | 5.1 |  |  |  | 5.1 | 5.1 | 5.3 | top |  |

