# Shortlist: rogue_subtlety

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `54ef2008621d30af0253`, in 2m44s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 14.8% (above 8% hit).

Final set: hit 15.1% (above 8% hit).

Weights per point (the six largest):

- current: Crit 8.8875, Hit 5.9150, Expertise 5.1986, MeleeHaste 2.2408, Agility 0.7579, Strength 0.4473
- below 8% hit: Hit 13.5632, Expertise 7.1703, Crit 5.5609, MeleeHaste 2.7126, Agility 0.6182, Strength 0.4228
- above 8% hit: Crit 6.5944, Hit 5.8534, Expertise 3.8060, MeleeHaste 1.6383, Agility 0.7012, Strength 0.4373

## head (33 of 920 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Mask (280877) | 34.9 |  |  | 8.5 | 43.4 | 52.9 | 41.9 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 2 | Thaloruun, Crown of the Wild King (278488) | 46.8 |  |  |  | 46.8 | 40.2 | 40.5 | top, current | yes |
| 3 | Hood of Fractured Halls (278972) | 35.7 |  |  |  | 35.7 | 45.3 | 34.2 | top |  |
| 4 | Mask of Festering Madness (278237) | 37.3 |  |  |  | 37.3 | 42.2 | 35.5 | top |  |
| 5 | Bloodfang Hood (16908) | 38.8 |  |  |  | 38.8 | 31.1 | 34.7 | top, unvalued: Bloodfang Armor: 5 piece bonus not modelled |  |
| 6 | Mask of the Unforgiven (13404) | 21.2 |  |  |  | 21.2 | 33.1 | 18.8 | top, guide |  |
| 7 | Scarlet Executioner's Guise (284086) | 19.6 |  |  |  | 19.6 | 30.5 | 19.3 | top |  |
| 8 | Outlaw's Collar (279253) | 30.4 |  |  |  | 30.4 | 22.4 | 25.7 | top, guide |  |
| 9 | Shadowcraft Cap (16707) | 18.6 |  |  | 7.6 | 26.2 | 23.2 | 25.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Starsong Circlet (278457) | 12.4 |  |  |  | 12.4 | 26.0 | 12.2 | top |  |
| 11 | Eye of Rend (12587) | 23.6 |  |  |  | 23.6 | 22.0 | 20.0 | top, guide |  |
| 12 | Adventurer's Bandana of Power (10261, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 13 | Supreme Crown of Power (15439, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 14 | Mighty Helmet of Power (10150, suffix 1573) | 22.3 |  |  |  | 22.3 | 21.1 | 21.8 | top |  |
| 15 | Nightshade Helmet of Power (10226, suffix 1573) | 22.3 |  |  |  | 22.3 | 21.1 | 21.8 | top |  |
| 16 | Grand Crown of Power (15193, suffix 1573) | 22.3 |  |  |  | 22.3 | 21.1 | 21.8 | top |  |
| 17 | Peerless Headband of Power (15430, suffix 1572) | 21.5 |  |  |  | 21.5 | 20.3 | 21.0 | top |  |
| 18 | Deathmaw's Guise (282049) | 21.2 |  |  |  | 21.2 | 15.7 | 18.0 | top |  |
| 19 | Ragefury Eyepatch (11735) | 20.8 |  |  |  | 20.8 | 14.0 | 16.2 | top |  |
| 20 | Wanderer's Hat of Power (10111, suffix 1571) | 20.7 |  |  |  | 20.7 | 19.6 | 20.2 | top |  |
| 21 | Praetorian Coif of Power (15185, suffix 1571) | 20.7 |  |  |  | 20.7 | 19.6 | 20.2 | top |  |
| 22 | Tattered Leather Hood (18698) | 14.5 |  |  |  | 14.5 | 20.6 | 13.8 | top |  |
| 23 | Horns of Varrox (280076) | 20.6 |  |  |  | 20.6 | 19.4 | 20.1 | top |  |
| 27 | Swashbuckler's Eyepatch of Power (10187, suffix 1570) | 19.9 |  |  |  | 19.9 | 18.8 | 19.4 | top |  |
| 28 | Jadefire Cap of Power (15391, suffix 1570) | 19.9 |  |  |  | 19.9 | 18.8 | 19.4 | top |  |
| 29 | Defias Enforcer's Mask (287019) | 18.4 |  |  |  | 18.4 | 19.6 | 16.7 | top, unvalued: set not in the sim |  |
| 54 | Wildheart Cowl (16720) | 3.1 |  |  | 9.4 | 12.5 | 12.3 | 12.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | The Postmaster's Band (13390) | 0.4 |  |  | 1.3 | 1.7 | 1.6 | 1.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 84 | Dreadmist Mask (16698) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Crown (16693) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Crown (16686) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 120 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (34 of 531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 19.0 |  |  |  | 19.0 | 29.5 | 18.2 | top, conditional |  |
| 2 | Locket of Forbidden Love (279498) | 26.5 |  |  |  | 26.5 | 22.0 | 21.1 | top, current | yes |
| 3 | Skywarden Pendant (278298) | 20.4 |  |  |  | 20.4 | 24.6 | 18.5 | top |  |
| 4 | Seed of Unreason (278271) | 23.8 |  |  |  | 23.8 | 19.6 | 21.2 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 20.4 |  |  |  | 20.4 | 23.7 | 17.6 | top |  |
| 6 | Beads of Ogre Might (22150) | 16.1 |  |  |  | 16.1 | 23.2 | 15.8 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 16.8 |  |  |  | 16.8 | 22.3 | 15.0 | top |  |
| 8 | Eskhandar's Collar (18205) | 18.5 |  |  | 3.0 | 21.4 | 17.5 | 18.9 | top |  |
| 9 | Pendant of Celerity (22340) | 13.5 |  |  |  | 13.5 | 19.7 | 12.9 | top, guide |  |
| 10 | Mark of Fordring (15411) | 19.6 |  |  |  | 19.6 | 15.7 | 17.1 | top, guide |  |
| 11 | Amulet of the Darkmoon (19491) | 19.3 |  |  |  | 19.3 | 16.3 | 18.1 | top |  |
| 12 | Horn of Ve'han (275736) | 8.1 |  |  |  | 8.1 | 18.0 | 8.0 | top, guide |  |
| 13 | Star of Mystaria (12103) | 8.0 |  |  |  | 8.0 | 17.9 | 7.9 | top |  |
| 14 | Riptide Pendant (278933) | 16.9 |  |  |  | 16.9 | 13.1 | 14.4 | top |  |
| 15 | Sentimental Locket (276740) | 9.0 |  |  |  | 9.0 | 16.5 | 8.9 | top, guide |  |
| 16 | King's Covenant (278495) | 6.5 |  |  |  | 6.5 | 14.9 | 6.4 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 6.4 |  |  |  | 6.4 | 14.0 | 6.3 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 6.2 |  |  |  | 6.2 | 13.8 | 6.1 | top |  |
| 19 | Imperial Jewel (11933) | 13.5 |  |  |  | 13.5 | 12.8 | 13.2 | top, guide |  |
| 20 | Prismatic Pendant of Power (12048, suffix 1562) | 13.2 |  |  |  | 13.2 | 12.5 | 12.9 | top |  |
| 21 | Will of the Martyr (17044) | 12.8 |  |  |  | 12.8 | 12.1 | 12.5 | top |  |
| 22 | Great Bear's Mark (278323) | 11.2 |  |  |  | 11.2 | 12.8 | 9.6 | top |  |
| 23 | Vermilion Necklace of Power (12027, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 24 | Granite Necklace of Power (12036, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 25 | Jungle Necklace of Power (12046, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 26 | Scout's Medallion (19534) | 11.8 |  |  |  | 11.8 | 9.6 | 10.9 | top |  |
| 27 | Quicksilver Pendant of Power (12026, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |
| 28 | Obsidian Pendant of Power (12035, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |
| 67 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 70 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | guide |  |
| 79 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 103 | Courier's Clasp (279833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 107 | Demon Worshipper's Necklace (287035) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (31 of 814 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Spaulders (280876) | 29.8 |  |  | 8.5 | 38.3 | 31.9 | 34.8 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Spaulders (273930) | 25.7 |  |  | 8.5 | 34.2 | 28.3 | 30.8 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Truestrike Shoulders (12927) | 19.2 |  |  |  | 19.2 | 30.1 | 18.8 | top, guide |  |
| 4 | Darkspear Pauldrons (272105) | 29.8 |  |  |  | 29.8 | 22.7 | 26.0 | top |  |
| 5 | Darkmantle Spaulders (226826) | 21.4 |  |  | 7.1 | 28.4 | 29.7 | 27.0 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Defiler's Leather Shoulders (20194) | 26.7 |  |  | 2.8 | 29.5 | 26.3 | 28.2 | top |  |
| 7 | Auroral Epaulets (278607) | 12.4 |  |  |  | 12.4 | 28.5 | 12.3 | top |  |
| 8 | Deepburn Mantle (278946) | 18.2 |  |  |  | 18.2 | 26.3 | 15.8 | top |  |
| 9 | Shadowcraft Spaulders (16708) | 18.2 |  |  | 7.6 | 25.8 | 24.2 | 24.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Stormshroud Shoulders (15058) | 9.3 |  |  | 15.9 | 25.2 | 21.9 | 22.9 | top, guide |  |
| 11 | Spaulders of Lost Paths (278421) | 20.2 |  |  |  | 20.2 | 25.2 | 19.0 | top |  |
| 12 | Wyrmhide Spaulders (12082) | 13.8 |  |  |  | 13.8 | 25.0 | 13.6 | top, guide |  |
| 13 | Twin Fang Mantle (278660) | 22.7 |  |  |  | 22.7 | 24.0 | 21.6 | top |  |
| 14 | Defiler's Lizardhide Shoulders (20175) | 22.2 |  |  | 0.3 | 22.4 | 20.0 | 21.4 | top |  |
| 15 | Dreamless Sky Epaulets (278441) | 8.7 |  |  |  | 8.7 | 19.4 | 8.6 | top |  |
| 16 | Death's Clutch (14503) | 16.0 |  |  |  | 16.0 | 18.9 | 15.3 | top, guide |  |
| 17 | Dark Warder's Pauldrons (22241) | 18.1 |  |  |  | 18.1 | 15.4 | 17.0 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 17.8 |  |  |  | 17.8 | 14.6 | 16.5 | top |  |
| 19 | Adventurer's Shoulders of Power (10263, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 20 | Supreme Shoulders of Power (15441, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 21 | Spaulders of the Unseen (13116) | 16.9 |  |  |  | 16.9 | 13.8 | 15.7 | top |  |
| 22 | Doomwarden Spaulders (278987) | 14.8 |  |  |  | 14.8 | 16.6 | 12.9 | top |  |
| 23 | Mighty Spaulders of Power (10153, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 24 | Nightshade Spaulders of Power (10228, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 25 | Defias Enforcer's Shoulderpads (276741) | 16.5 |  |  |  | 16.5 | 14.2 | 15.1 | top, unvalued: set not in the sim |  |
| 27 | Grand Shoulders of Power (15693, suffix 1565) | 15.7 |  |  |  | 15.7 | 14.9 | 15.4 | top |  |
| 50 | Wildheart Spaulders (16718) | 0.3 |  |  | 9.4 | 9.7 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Mantle (16701) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Mantle (16689) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Mantle (16695) | 0.2 |  |  |  | 0.2 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 21.7 |  |  |  | 21.7 | 29.1 | 20.6 | top | yes |
| 2 | Eskhandar's Pelt (18204) | 21.8 |  |  | 3.0 | 24.8 | 28.7 | 22.3 | top, current |  |
| 3 | Cloak of the Unerring (278412) | 18.8 |  |  |  | 18.8 | 25.1 | 18.2 | top |  |
| 4 | Howler's Furs (272414) | 17.8 |  |  |  | 17.8 | 24.8 | 17.5 | top, guide |  |
| 5 | Phantom Commander Cloak (278259) | 21.6 |  |  |  | 21.6 | 18.1 | 20.2 | top |  |
| 6 | Drape of the Black Thorn (278215) | 21.0 |  |  |  | 21.0 | 17.0 | 18.4 | top |  |
| 7 | Cape of the Black Baron (13340) | 19.6 |  |  |  | 19.6 | 17.1 | 18.6 | top, guide |  |
| 8 | Deathguard's Cloak (20068) | 18.3 |  |  |  | 18.3 | 16.8 | 17.7 | top |  |
| 9 | Regent's Veil (278550) | 9.9 |  |  |  | 9.9 | 17.2 | 9.7 | top |  |
| 10 | Cloak of the Verdant Conclave (278446) | 13.2 |  |  |  | 13.2 | 16.0 | 10.8 | top |  |
| 11 | Astral Veil (278539) | 6.9 |  |  |  | 6.9 | 15.3 | 6.8 | top |  |
| 12 | Decayer's Drape (278270) | 7.2 |  |  |  | 7.2 | 14.7 | 7.1 | top |  |
| 13 | Stalwart Cloak (272415) | 6.5 |  |  |  | 6.5 | 14.0 | 6.4 | top |  |
| 14 | Shroud of Bygone Thrones (278514) | 13.7 |  |  |  | 13.7 | 11.9 | 13.0 | top |  |
| 15 | Drape of the Black March (278917) | 13.6 |  |  |  | 13.6 | 8.6 | 10.2 | top |  |
| 16 | Cloak of Flames (3475) | 5.9 |  |  |  | 5.9 | 13.6 | 5.9 | top |  |
| 17 | Arcanoweave Cloak (272411) | 5.9 |  |  |  | 5.9 | 13.6 | 5.9 | top |  |
| 18 | Blackveil Cape (11626) | 13.3 |  |  |  | 13.3 | 11.2 | 12.4 | top, guide |  |
| 19 | Shifting Cloak (18511) | 13.2 |  |  |  | 13.2 | 10.8 | 12.2 | top, guide |  |
| 20 | Windserpent Scaled Cloak (284866) | 10.5 |  |  |  | 10.5 | 13.0 | 9.9 | top |  |
| 21 | Shadow Prowler's Cloak (22269) | 12.5 |  |  |  | 12.5 | 10.2 | 11.5 | top, guide |  |
| 22 | Master's Cloak of Power (10249, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 23 | Adventurer's Cape of Power (10258, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 24 | Masterwork Cape of Power (10267, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 25 | Supreme Cape of Power (15437, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 26 | Predator's Shroud (287044) | 11.9 |  |  |  | 11.9 | 10.3 | 11.3 | top |  |
| 27 | Horseman's Unyielding Shroud (284100) | 11.7 |  |  |  | 11.7 | 11.0 | 11.4 | top |  |
| 28 | High Councillor's Cloak of Power (10138, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |
| 31 | Elegant Cloak of Power (10212, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |
| 33 | Eternal Cloak of Power (14331, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |

## chest (30 of 1205 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 46.3 |  |  |  | 46.3 | 58.5 | 42.5 | top |  |
| 2 | Grimstitch Chestpiece (280879) | 41.2 |  |  | 8.5 | 49.7 | 54.5 | 45.6 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 3 | Vest of the Lightless Sky (278509) | 43.8 |  |  |  | 43.8 | 43.3 | 39.0 | top |  |
| 4 | Dawn Armor (252483) | 42.8 |  |  |  | 42.8 | 42.0 | 38.4 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 36.3 |  |  |  | 36.3 | 39.4 | 34.3 | top |  |
| 6 | Tunic of the Restless (278449) | 32.0 |  |  |  | 32.0 | 37.5 | 30.1 | top, conditional |  |
| 7 | Timbermaw Tunic (252484) | 37.3 |  |  |  | 37.3 | 30.6 | 33.6 | top, guide |  |
| 8 | Shadowcraft Tunic (16721) | 24.9 |  |  | 7.6 | 32.5 | 35.0 | 31.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Stormshroud Armor (15056) | 17.8 |  |  | 15.9 | 33.7 | 27.0 | 29.1 | top |  |
| 10 | Cadaverous Armor (14637) | 25.2 |  |  | 3.2 | 28.4 | 27.0 | 27.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 11 | Robe of Withered Boughs (278236) | 12.3 |  |  |  | 12.3 | 27.5 | 12.1 | top |  |
| 12 | Nightbrace Tunic (12603) | 25.6 |  |  |  | 25.6 | 23.6 | 24.8 | top |  |
| 13 | Dreambound Husk (278429) | 25.4 |  |  |  | 25.4 | 22.7 | 24.3 | top |  |
| 14 | Robes of Dark Summons (280057) | 11.2 |  |  |  | 11.2 | 24.9 | 11.0 | top |  |
| 15 | Mighty Tunic of Power (10151, suffix 1575) | 24.0 |  |  |  | 24.0 | 22.7 | 23.5 | top |  |
| 16 | Adventurer's Tunic of Power (10264, suffix 1575) | 24.0 |  |  |  | 24.0 | 22.7 | 23.5 | top |  |
| 17 | Supreme Breastplate of Power (15442, suffix 1575) | 24.0 |  |  |  | 24.0 | 22.7 | 23.5 | top |  |
| 18 | Tombstone Breastplate (13944) | 23.6 |  |  |  | 23.6 | 16.6 | 18.9 | top, guide |  |
| 19 | Defias Enforcer's Chest (287020) | 23.4 |  |  |  | 23.4 | 19.9 | 21.9 | top, unvalued: set not in the sim |  |
| 20 | Nightshade Tunic of Power (10220, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 21 | Grand Breastplate of Power (15195, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 22 | Peerless Armor of Power (15433, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 24 | Swashbuckler's Breastplate of Power (10182, suffix 1572) | 21.5 |  |  |  | 21.5 | 20.3 | 21.0 | top |  |
| 47 | Wildheart Vest (16706) | 0.5 |  |  | 9.4 | 9.9 | 9.8 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | The Postmaster's Tunic (13388) | 0.5 |  |  | 1.3 | 1.8 | 1.7 | 1.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 65 | Vest of Unshackled Beasts (278541) | 1.5 |  |  |  | 1.5 | 1.3 | 1.4 | conditional |  |
| 66 | Dreadmist Robe (16700) | 1.3 |  |  |  | 1.3 | 1.2 | 1.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Robe (16690) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Magister's Robes (16688) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (28 of 678 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 23.7 |  |  |  | 23.7 | 32.4 | 22.5 | top, current | yes |
| 2 | Destructive Bindings (278948) | 23.1 |  |  |  | 23.1 | 30.2 | 21.6 | top |  |
| 3 | Stillwind's Bindings (278502) | 17.7 |  |  |  | 17.7 | 23.2 | 16.8 | top |  |
| 4 | Bands of the Abyss (278435) | 19.8 |  |  |  | 19.8 | 17.0 | 18.7 | top, conditional |  |
| 5 | Forest Stalker's Bracers (19587) | 19.6 |  |  |  | 19.6 | 16.7 | 18.4 | top |  |
| 6 | Shadowcraft Bracers (16710) | 11.6 |  |  | 7.6 | 19.2 | 17.1 | 18.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Darkmantle Bracers (226830) | 11.8 |  |  | 7.1 | 18.8 | 16.7 | 17.9 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 8 | Bracers of the Eclipse (18375) | 17.9 |  |  |  | 17.9 | 15.9 | 17.0 | top, guide |  |
| 9 | Forest Stalker's Bracers (19589) | 17.2 |  |  |  | 17.2 | 14.6 | 16.1 | top |  |
| 10 | Blackmist Armguards (12966) | 8.6 |  |  |  | 8.6 | 16.1 | 8.5 | top, guide |  |
| 11 | Moonwake Bands (278210) | 6.3 |  |  |  | 6.3 | 13.9 | 6.2 | top |  |
| 12 | Black Court Bindings (279047) | 6.3 |  |  |  | 6.3 | 13.9 | 6.2 | top |  |
| 13 | Dreamsap Wristguards (278542) | 6.2 |  |  |  | 6.2 | 13.8 | 6.1 | top |  |
| 14 | Deepfury Bracers (13120) | 13.3 |  |  |  | 13.3 | 11.1 | 12.4 | top, guide |  |
| 15 | Mighty Armsplints of Power (10147, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 16 | Nightshade Armguards of Power (10223, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 17 | Adventurer's Bracers of Power (10256, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 18 | Darkwater Bracers of Power (10800, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 19 | Cinderhide Armsplints of Power (11764, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 20 | Supreme Bracers of Power (15436, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 21 | Warpwood Bracers (270124) | 12.1 |  |  |  | 12.1 | 10.4 | 11.4 | top |  |
| 22 | Wristguards of Renown (22204) | 12.0 |  |  |  | 12.0 | 10.3 | 11.3 | top, guide |  |
| 23 | Wildheart Bracers (16714) | 2.2 |  |  | 9.4 | 11.6 | 11.5 | 11.6 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Grand Armguards of Power (15188, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |
| 25 | Peerless Bracers of Power (15425, suffix 1560) | 11.6 |  |  |  | 11.6 | 11.0 | 11.3 | top |  |
| 50 | Magister's Bindings (16683) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Bracers (16703) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Bracers (16697) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (27 of 907 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Gloves (280875) | 27.9 |  |  | 8.5 | 36.4 | 30.5 | 33.1 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Stormshroud Gloves (21278) | 14.8 |  |  | 15.9 | 30.7 | 35.0 | 28.3 | top, guide |  |
| 3 | Grimstitch Gloves (273929) | 23.8 |  |  | 8.5 | 32.3 | 26.9 | 29.1 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 4 | Gloves of Stolen Divinity (280209) | 31.8 |  |  |  | 31.8 | 25.1 | 28.1 | top |  |
| 5 | Talons of the Iron Raven (279503) | 27.4 |  |  |  | 27.4 | 29.4 | 23.8 | top |  |
| 6 | Gloves of Bitter Service (278464) | 19.7 |  |  |  | 19.7 | 29.2 | 18.3 | top |  |
| 7 | Songwood Grasps (278941) | 13.9 |  |  |  | 13.9 | 28.9 | 13.2 | top |  |
| 8 | Darkmantle Grips (226828) | 21.0 |  |  | 7.1 | 28.1 | 24.8 | 26.7 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 9 | Devilsaur Gauntlets (15063) | 20.8 |  |  | 5.9 | 26.7 | 22.7 | 24.2 | top, guide |  |
| 10 | Godhunter Grips (278390) | 26.0 |  |  |  | 26.0 | 26.6 | 24.7 | top, conditional |  |
| 11 | Raider Gloves (272099) | 26.0 |  |  |  | 26.0 | 21.9 | 24.3 | top |  |
| 12 | Shadowcraft Gloves (16712) | 15.0 |  |  | 7.6 | 22.6 | 20.4 | 21.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Raider Gloves (272100) | 22.4 |  |  |  | 22.4 | 18.9 | 20.9 | top |  |
| 14 | Cadaverous Gloves (14640) | 18.6 |  |  | 3.2 | 21.7 | 20.7 | 21.3 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 15 | Timbermaw Brawlers (19049) | 20.3 |  |  |  | 20.3 | 17.8 | 19.3 | top, guide |  |
| 16 | Vaelorian's Clutches (278264) | 17.8 |  |  |  | 17.8 | 15.1 | 16.7 | top, conditional |  |
| 17 | Skul's Fingerbone Claws (13395) | 17.8 |  |  |  | 17.8 | 16.8 | 17.3 | top |  |
| 18 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 17.6 |  |  |  | 17.6 | 15.2 | 16.6 | top |  |
| 19 | Adventurer's Gloves of Power (10260, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 20 | Supreme Gloves of Power (15438, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 21 | Studded Timbermaw Brawlers (227809) | 17.1 |  |  |  | 17.1 | 15.1 | 16.3 | top |  |
| 22 | Mirewoven Mitts (278413) | 7.6 |  |  |  | 7.6 | 16.7 | 7.5 | top |  |
| 27 | Mooncrusher Handguards (278924) | 14.2 |  |  |  | 14.2 | 15.8 | 12.4 | top |  |
| 38 | Dreadmist Wraps (16705) | 6.4 |  |  |  | 6.4 | 14.0 | 6.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Wildheart Gloves (16717) | 0.0 |  |  | 9.4 | 9.4 | 9.4 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Gloves (16684) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Gloves (16692) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 755 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 28.2 |  |  |  | 28.2 | 40.5 | 26.8 | top, guide |  |
| 2 | Lover's Guile (278965) | 29.0 |  |  |  | 29.0 | 34.9 | 27.6 | top |  |
| 3 | Moonsplitter Cord (278308) | 33.0 |  |  |  | 33.0 | 34.0 | 29.3 | top, current | yes |
| 4 | Defiler's Leather Girdle (20190) | 23.2 |  |  | 2.8 | 26.0 | 21.9 | 23.4 | top |  |
| 5 | Darkmantle Belt (226832) | 17.9 |  |  | 7.1 | 24.9 | 22.2 | 23.8 | top, unvalued: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Ferocity of the Timbermaw (227805) | 24.9 |  |  |  | 24.9 | 21.8 | 23.6 | top |  |
| 7 | Cord of Ancient Burden (278497) | 23.4 |  |  |  | 23.4 | 19.5 | 21.8 | top |  |
| 8 | Shadowcraft Belt (16713) | 15.0 |  |  | 7.6 | 22.6 | 20.4 | 21.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Wildkeeper's Cord (278204) | 9.4 |  |  |  | 9.4 | 20.8 | 9.2 | top |  |
| 10 | Might of the Timbermaw (19044) | 20.3 |  |  |  | 20.3 | 17.8 | 19.3 | top, guide |  |
| 11 | Cadaverous Belt (14636) | 17.0 |  |  | 3.2 | 20.2 | 19.3 | 19.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 12 | Winterhide Cinch (278616) | 19.9 |  |  |  | 19.9 | 18.0 | 16.2 | top |  |
| 13 | Defiler's Leather Girdle (20193) | 17.4 |  |  |  | 17.4 | 13.6 | 14.9 | top |  |
| 14 | Belt of the Trickster (22325) | 17.0 |  |  |  | 17.0 | 13.9 | 15.7 | top, guide |  |
| 15 | Adventurer's Belt of Power (10259, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 16 | Supreme Sash of Power (15434, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 17 | Cloudrunner Girdle (13252) | 16.4 |  |  |  | 16.4 | 14.2 | 15.5 | top, guide |  |
| 18 | Girdle of Beastial Fury (11686) | 16.4 |  |  |  | 16.4 | 15.5 | 16.0 | top |  |
| 19 | Skulker's Leather Waistguard (252474) | 16.4 |  |  |  | 16.4 | 14.1 | 15.4 | top, guide |  |
| 20 | Belt of Shadows (260196) | 16.0 |  |  |  | 16.0 | 13.7 | 15.1 | top |  |
| 21 | Prowler's Leather Waistguard (252473) | 15.7 |  |  |  | 15.7 | 13.7 | 14.9 | top |  |
| 22 | Mighty Girdle of Power (10145, suffix 1565) | 15.7 |  |  |  | 15.7 | 14.9 | 15.4 | top |  |
| 23 | Nightshade Girdle of Power (10221, suffix 1565) | 15.7 |  |  |  | 15.7 | 14.9 | 15.4 | top |  |
| 25 | Grand Belt of Power (15191, suffix 1564) | 14.9 |  |  |  | 14.9 | 14.1 | 14.6 | top |  |
| 27 | Webwoven Sash (278659) | 6.5 |  |  |  | 6.5 | 14.1 | 6.4 | top, conditional |  |
| 45 | Wildheart Belt (16716) | 0.3 |  |  | 9.4 | 9.7 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defiler's Lizardhide Girdle (20171) | 9.2 |  |  | 0.3 | 9.4 | 6.1 | 7.1 | set partner |  |
| 83 | Dreadmist Belt (16702) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Belt (16685) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Belt (16696) | 0.2 |  |  |  | 0.2 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (28 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Pants (280872) | 36.1 |  |  | 8.5 | 44.6 | 54.0 | 43.0 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Pants (273928) | 31.2 |  |  | 8.5 | 39.7 | 48.0 | 38.3 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Dusksong Dungarees (278294) | 35.9 |  |  |  | 35.9 | 30.9 | 30.5 | top |  |
| 4 | Devilsaur Leggings (15062) | 28.4 |  |  | 5.9 | 34.3 | 29.9 | 31.5 | top, guide |  |
| 5 | Stormshroud Pants (15057) | 17.8 |  |  | 15.9 | 33.7 | 27.0 | 29.1 | top, guide |  |
| 6 | Leggings of the White Summit (278319) | 27.5 |  |  |  | 27.5 | 33.4 | 24.8 | top |  |
| 7 | Plaguehound Leggings (18736) | 29.0 |  |  |  | 29.0 | 32.4 | 27.2 | top, guide |  |
| 8 | Nightsaber Leggings (279488) | 28.2 |  |  |  | 28.2 | 31.9 | 26.5 | top |  |
| 9 | Outrider's Leather Pants (22740) | 31.1 |  |  |  | 31.1 | 23.8 | 27.2 | top |  |
| 10 | Darkmantle Pants (226827) | 23.2 |  |  | 7.1 | 30.3 | 30.4 | 28.7 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 11 | Blademaster Leggings (12963) | 24.7 |  |  |  | 24.7 | 28.5 | 22.2 | top, guide |  |
| 12 | Shadowcraft Pants (16709) | 19.5 |  |  | 7.6 | 27.1 | 23.5 | 25.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Warbear Woolies (15065) | 26.6 |  |  |  | 26.6 | 23.4 | 25.3 | top |  |
| 14 | Dreadspun Legwraps (278934) | 18.5 |  |  |  | 18.5 | 26.6 | 16.1 | top |  |
| 15 | Defias Enforcer's Legguards (276746) | 21.1 |  |  |  | 21.1 | 25.9 | 19.9 | top, guide: set not in the sim |  |
| 16 | Cadaverous Leggings (14638) | 22.2 |  |  | 3.2 | 25.4 | 24.2 | 24.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 17 | Greatbear Legguards (278958) | 25.3 |  |  |  | 25.3 | 24.8 | 22.9 | top |  |
| 18 | Adventurer's Legguards of Power (10262, suffix 1575) | 24.0 |  |  |  | 24.0 | 22.7 | 23.5 | top |  |
| 19 | Mighty Leggings of Power (10152, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 20 | Nightshade Leggings of Power (10227, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 21 | Grand Legguards of Power (15194, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 22 | Supreme Leggings of Power (15440, suffix 1574) | 23.2 |  |  |  | 23.2 | 21.9 | 22.7 | top |  |
| 23 | Wildweave Pants (278389) | 10.2 |  |  |  | 10.2 | 22.3 | 10.0 | top |  |
| 43 | Wildheart Kilt (16719) | 5.9 |  |  | 9.4 | 15.3 | 14.9 | 15.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Magister's Leggings (16687) | 5.8 |  |  |  | 5.8 | 12.6 | 5.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | The Postmaster's Trousers (13389) | 0.5 |  |  | 1.3 | 1.7 | 1.7 | 1.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 96 | Dreadmist Leggings (16699) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Skirt (16694) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 824 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grimstitch Boots (280878) | 26.5 |  |  | 8.5 | 35.0 | 41.5 | 33.5 | top, current: Grimstitch Armor: 3 piece bonus not modelled | yes |
| 2 | Grimstitch Boots (273931) | 23.0 |  |  | 8.5 | 31.5 | 36.9 | 30.2 | top, unvalued: Grimstitch Armor: 3 piece bonus not modelled |  |
| 3 | Darkmantle Footpads (226831) | 22.9 |  |  | 7.1 | 30.0 | 31.9 | 28.5 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Grovewalker Treads (278211) | 25.5 |  |  |  | 25.5 | 30.2 | 24.2 | top |  |
| 5 | Stillwater Striders (278930) | 29.2 |  |  |  | 29.2 | 22.2 | 25.4 | top, conditional |  |
| 6 | Summitrider Footpads (278274) | 11.9 |  |  |  | 11.9 | 26.4 | 11.8 | top |  |
| 7 | Shadowcraft Boots (16711) | 18.0 |  |  | 7.6 | 25.6 | 25.0 | 24.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 25.5 |  |  |  | 25.5 | 19.2 | 22.0 | top |  |
| 9 | Ashleaf Treads (278409) | 15.3 |  |  |  | 15.3 | 23.9 | 15.0 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 23.2 |  |  |  | 23.2 | 19.0 | 21.5 | top |  |
| 11 | Drudge Boots (21532) | 19.5 |  |  |  | 19.5 | 16.7 | 18.3 | top |  |
| 12 | Defiler's Leather Boots (20186) | 16.3 |  |  | 2.8 | 19.1 | 17.0 | 18.3 | top |  |
| 13 | Dunestalker's Boots (20715) | 18.8 |  |  |  | 18.8 | 15.9 | 17.6 | top |  |
| 14 | Swiftwalker Boots (12553) | 18.5 |  |  |  | 18.5 | 15.4 | 17.2 | top, guide |  |
| 15 | Mongoose Boots (18506) | 17.8 |  |  |  | 17.8 | 14.5 | 16.4 | top, guide |  |
| 16 | Apprentice's Protective Treads (280078) | 17.7 |  |  |  | 17.7 | 12.8 | 14.7 | top |  |
| 17 | Shriekstep Slippers (278463) | 7.7 |  |  |  | 7.7 | 17.6 | 7.6 | top |  |
| 18 | Mighty Boots of Power (10146, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 19 | Adventurer's Boots of Power (10257, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 20 | Supreme Shoes of Power (15435, suffix 1567) | 17.4 |  |  |  | 17.4 | 16.4 | 17.0 | top |  |
| 21 | Pads of the Dread Wolf (13210) | 17.1 |  |  |  | 17.1 | 16.1 | 16.7 | top, guide |  |
| 22 | Nightshade Boots of Power (10222, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 23 | Grand Boots of Power (15189, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 24 | Peerless Boots of Power (15426, suffix 1566) | 16.6 |  |  |  | 16.6 | 15.6 | 16.2 | top |  |
| 35 | Cadaverous Walkers (14641) | 10.7 |  |  | 3.2 | 13.9 | 13.3 | 13.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 37 | Defiler's Lizardhide Boots (20167) | 13.3 |  |  | 0.3 | 13.6 | 12.0 | 12.9 | set partner |  |
| 46 | Defias Enforcer's Prowlers (287021) | 12.2 |  |  |  | 12.2 | 11.5 | 11.9 | unvalued: set not in the sim |  |
| 58 | Wildheart Boots (16715) | 0.4 |  |  | 9.4 | 9.8 | 9.7 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | The Postmaster's Treads (13391) | 0.5 |  |  | 1.3 | 1.8 | 1.8 | 1.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 92 | Dreadmist Sandals (16704) | 0.7 |  |  |  | 0.7 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Footwraps of the Fallen Watch (278254) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | conditional |  |
| 105 | Stormcloth Boots (10039) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: set not in the sim |  |
| 111 | Devout Sandals (16691) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Footpads of Final Judgment (278976) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | conditional |  |
| 119 | Magister's Boots (16682) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (32 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 27.2 |  |  |  | 27.2 | 37.1 | 26.2 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 19.2 |  |  |  | 19.2 | 28.8 | 18.4 | top |  |
| 3 | Warden's Signet of Ferocity (275981) | 21.0 |  |  |  | 21.0 | 27.8 | 20.5 | top, guide |  |
| 4 | Watcher's Signet of Ferocity (275976) | 18.8 |  |  |  | 18.8 | 25.7 | 18.5 | top |  |
| 5 | Don Julio's Band (19325) | 21.0 |  |  |  | 21.0 | 24.9 | 18.5 | top, guide |  |
| 6 | Loop of Lingering Echoes (278433) | 24.6 |  |  |  | 24.6 | 20.4 | 22.0 | top, current | yes |
| 7 | Tracker's Signet of Ferocity (275972) | 16.3 |  |  |  | 16.3 | 23.3 | 16.0 | top |  |
| 8 | Cutthroat's Signet (272408) | 16.8 |  |  |  | 16.8 | 22.5 | 16.0 | top, guide |  |
| 9 | Ring of Last Light (278311) | 19.4 |  |  |  | 19.4 | 21.8 | 16.9 | top |  |
| 10 | Initiate's Signet of Ferocity (275968) | 14.6 |  |  |  | 14.6 | 21.7 | 14.3 | top |  |
| 11 | Blackstone Ring (17713) | 14.4 |  |  |  | 14.4 | 21.6 | 14.2 | top, guide |  |
| 12 | The Uncertain Circle (278945) | 20.3 |  |  |  | 20.3 | 19.2 | 17.9 | top |  |
| 13 | Tarnished Elven Ring (18500) | 13.5 |  |  |  | 13.5 | 19.7 | 12.9 | top, guide |  |
| 14 | Band of the Bound Wyrm (278395) | 8.0 |  |  |  | 8.0 | 17.9 | 7.9 | top, conditional |  |
| 15 | Signet of Darkhallow (278981) | 8.0 |  |  |  | 8.0 | 17.1 | 7.9 | top |  |
| 16 | Band of the Better Half (284716) | 14.7 |  |  |  | 14.7 | 16.6 | 12.8 | top |  |
| 17 | Venomvessel Ring (280015) | 6.9 |  |  |  | 6.9 | 15.3 | 6.8 | top, guide |  |
| 18 | Painweaver Band (13098) | 14.2 |  |  |  | 14.2 | 10.6 | 11.8 | top, guide |  |
| 19 | Legionnaire's Band (19510) | 14.0 |  |  |  | 14.0 | 12.1 | 13.2 | top |  |
| 20 | Rune Band of Wizardry (22339) | 6.2 |  |  |  | 6.2 | 13.8 | 6.1 | top, guide |  |
| 21 | Ring of Demonic Guile (18314) | 5.9 |  |  |  | 5.9 | 13.6 | 5.9 | top, guide |  |
| 22 | Channeler's Ring (272406) | 5.9 |  |  |  | 5.9 | 13.6 | 5.9 | top |  |
| 23 | Opal Ring of Power (11980, suffix 1562) | 13.2 |  |  |  | 13.2 | 12.5 | 12.9 | top |  |
| 23 | Opal Ring of the Tiger (11980, suffix 699) | 13.3 |  |  |  | 13.3 | 11.5 | 12.5 | top |  |
| 24 | Prismatic Band of Power (12017, suffix 1562) | 13.2 |  |  |  | 13.2 | 12.5 | 12.9 | top |  |
| 26 | Magma Forged Band (22255) | 12.5 |  |  |  | 12.5 | 10.6 | 11.7 | top |  |
| 27 | Peridot Circle of Power (11979, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 29 | Granite Ring of Power (12005, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 30 | Jungle Ring of Power (12016, suffix 1561) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top |  |
| 58 | Don Mauricio's Band of Domination (22433) | 9.3 |  |  |  | 9.3 | 5.9 | 7.0 | guide |  |
| 94 | The Postmaster's Seal (13392) | 0.2 |  |  | 1.3 | 1.5 | 1.5 | 1.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 153 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (67 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.9 | 9.4 |  |  | 18.3 | 15.0 | 16.0 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 18.1 |  |  | 18.1 | 18.1 | 18.1 | top, current | yes |
| 3 | Darkmoon Card: Maelstrom (19289) | 0.0 | 17.6 |  |  | 17.6 | 17.6 | 17.6 | top |  |
| 4 | Prism of Duality (278304) | 7.1 |  |  |  | 7.1 | 16.3 | 7.0 | top, conditional |  |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, conditional |  |
| 6 | Cannonball Runner (13382) | 3.0 | 8.5 |  |  | 11.5 | 15.3 | 11.4 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 9.9 |  |  |  | 9.9 | 15.0 | 9.8 | top, conditional |  |
| 8 | Left Tusk of Umbrinoth (278990) | 6.5 |  |  |  | 6.5 | 14.9 | 6.4 | top, conditional |  |
| 9 | Hand of Justice (11815) | 5.0 | 9.5 |  |  | 14.5 | 14.2 | 14.3 | top, guide |  |
| 10 | Behemoth Bones (280065) | 14.1 |  |  |  | 14.1 | 13.3 | 13.8 | top, guide |  |
| 11 | Smolderweb's Eye (13213) | 5.9 |  |  |  | 5.9 | 13.6 | 5.9 | top, guide |  |
| 12 | Royal Seal of Eldre'Thalas (18465) | 5.9 |  |  |  | 5.9 | 13.6 | 5.9 | top |  |
| 13 | The Hanging Thread (278939) | 12.8 |  |  |  | 12.8 | 12.1 | 12.5 | top |  |
| 14 | Counterattack Lodestone (18537) | 12.4 |  |  |  | 12.4 | 11.7 | 12.1 | top, guide |  |
| 15 | Flamebreak Talisman (280071) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, conditional |  |
| 16 | Adaptive Combat Assistant (272437) | 5.7 | 0.4 |  |  | 6.1 | 8.3 | 4.6 | top, guide |  |
| 17 | Right Tusk of Umbrinoth (280573) | 5.7 |  |  |  | 5.7 | 7.9 | 4.2 | top, conditional |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top, conditional |  |
| 19 | Thaelemaches' Talisman (276337) | 7.4 |  |  |  | 7.4 | 7.0 | 7.3 | top, guide |  |
| 20 | Everlook Pathcarver (274759) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 21 | Barov Peasant Caller (14022) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 22 | Infernal Lasso (219345) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | top |  |
| 23 | Winds of Tanaris (286556) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top |  |
| 28 | Jewel of the Guard Captain (270225) | 4.4 |  |  |  | 4.4 | 2.8 | 3.3 | conditional |  |
| 30 | Golden Banana (270226) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | conditional |  |
| 31 | Smokey's Lighter (13171) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | conditional |  |
| 34 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 41 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Second Wind (11819) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 55 | Briarwood Reed (12930) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 56 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 89 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Draconic Infused Emblem (22268) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 114 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (23 of 170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Edge of Obsession (278670) | 10.8 |  |  |  | 10.8 | 8.9 | 10.0 | top, current | yes |
| 2 | Secare'alas, Edge of Shattering Skies (278461) | 8.0 | 7.5 | -15.7 |  | -0.2 | 9.7 | -0.3 | top, conditional |  |
| 3 | Felstriker (12590) | 0.0 | 19.6 | -32.4 |  | -12.8 | -12.8 | -12.8 | top, guide |  |
| 4 | Glacial Blade (19099) | 7.6 | 2.5 | -33.0 |  | -23.0 | -24.4 | -23.5 | top |  |
| 5 | Shadowblade (2163) | 9.7 | 5.9 | -45.5 |  | -29.9 | -23.0 | -30.3 | top |  |
| 6 | The Lobotomizer (19324) | 0.0 | 5.8 | -30.2 |  | -24.3 | -24.3 | -24.3 | top, guide |  |
| 7 | Heartseeker (12783) | 11.9 |  | -36.4 |  | -24.5 | -28.4 | -27.0 | top, guide |  |
| 8 | Specter's Blade (18758) | 9.9 |  | -39.0 |  | -29.1 | -29.6 | -29.3 | top |  |
| 9 | Tooth of the Matriarch (280021) | 12.0 |  | -46.8 |  | -34.7 | -37.8 | -36.5 | top, guide |  |
| 10 | Scout's Blade (19542) | 10.0 |  | -46.1 |  | -36.1 | -37.9 | -36.8 | top |  |
| 11 | King Mosh's Tooth (286613) | 13.7 |  | -51.4 |  | -37.7 | -39.5 | -38.4 | top |  |
| 12 | Barman Shanker (12791) | 0.0 | 3.8 | -44.6 |  | -40.8 | -40.8 | -40.8 | top |  |
| 13 | Keris of Zul'Serak (12582) | 0.0 | 2.7 | -44.1 |  | -41.4 | -41.4 | -41.4 | top |  |
| 14 | Demon Blade of Power (15246, suffix 1558) | 9.9 |  | -53.0 |  | -43.1 | -43.6 | -43.3 | top |  |
| 15 | The Shadowfoot Stabber (24222) | 7.8 |  | -51.0 |  | -43.2 | -43.6 | -43.4 | top |  |
| 16 | Alcor's Sunrazor (14555) | 0.0 | 7.9 | -51.4 |  | -43.5 | -43.5 | -43.5 | top, guide |  |
| 17 | Bloodstrike Dagger of Power (15247, suffix 1558) | 9.9 |  | -57.3 |  | -47.4 | -48.0 | -47.6 | top |  |
| 18 | Scarlet Kris (5267) | 8.0 |  | -56.4 |  | -48.4 | -49.9 | -49.0 | top |  |
| 19 | Darrowspike (13984) | 0.0 | 7.2 | -56.4 |  | -49.2 | -49.2 | -49.2 | top |  |
| 20 | Bonescraper (13368) | 12.4 |  | -62.3 |  | -49.9 | -50.6 | -50.2 | top, guide |  |
| 24 | Pip's Skinner (12709) | 8.3 |  | -64.4 |  | -56.2 | -56.6 | -56.4 | guide |  |
| 39 | Enchanted Azsharite Felbane Dagger (10697) | 7.4 |  | -75.1 |  | -67.6 | -68.0 | -67.8 | unvalued: unmodelled use |  |
| 45 | Julie's Dagger (6660) | 0.0 |  | -78.8 |  | -78.8 | -78.8 | -78.8 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Secare'alas, Edge of Shattering Skies (278461) | 8.0 | 4.7 | -2.7 |  | 10.0 | 19.9 | 9.9 | top, conditional |  |
| 2 | Eskhandar's Left Claw (18202) | 10.0 | 5.7 |  | 3.0 | 18.6 | 17.2 | 18.0 | top, current | yes |
| 3 | Yjn'raathma, Sword of the Still Wind (278224) | 12.0 | 4.7 | -12.5 |  | 4.2 | 11.6 | 3.7 | top, conditional |  |
| 4 | Distracting Dagger (18392) | 4.9 |  | 3.0 |  | 7.9 | 8.5 | 7.1 | top, guide |  |
| 5 | Amalgamation Splitter (280207) | 11.0 | 3.2 | -7.0 |  | 7.1 | 5.1 | 6.3 | top |  |
| 6 | Edge of Obsession (278670) | 10.8 |  | -4.6 |  | 6.2 | 4.2 | 5.4 | top, current |  |
| 7 | Felstriker (12590) | 0.0 | 12.3 | -6.5 |  | 5.8 | 5.8 | 5.8 | top, guide |  |
| 8 | Quel'Shalla, the Perfect Darkness (276786) | 16.7 |  | -11.6 |  | 5.2 | 1.5 | 2.7 | top |  |
| 9 | Bonescraper (13368) | 12.4 |  | -7.3 |  | 5.1 | 4.5 | 4.9 | top, guide |  |
| 10 | Greenhammer (279261) | 12.4 |  | -13.9 |  | -1.4 | 5.1 | -2.0 | top, guide |  |
| 11 | Stormwraith's Talon (278220) | 15.1 |  | -10.5 |  | 4.7 | 4.3 | 1.6 | top |  |
| 12 | Shadowblade (2163) | 9.7 | 3.4 | -15.5 |  | -2.4 | 4.6 | -2.7 | top |  |
| 13 | Beastbreaker (278222) | 7.7 |  | -3.3 |  | 4.4 | 4.0 | 4.2 | top, conditional |  |
| 14 | Sacred Glade Talwar (278447) | 11.5 |  | -7.1 |  | 4.3 | 2.8 | 3.7 | top |  |
| 15 | Alcor's Sunrazor (14555) | 0.0 | 5.2 | -1.3 |  | 3.9 | 3.9 | 3.9 | top, guide |  |
| 16 | Ironwood Blade (279259) | 10.0 |  | -13.9 |  | -3.9 | 3.5 | -4.1 | top, guide |  |
| 17 | Lefty's Brass Knuckle (22317) | 12.7 |  | -9.6 |  | 3.1 | 1.2 | 2.3 | top |  |
| 18 | King Mosh's Tooth (286613) | 13.7 |  | -11.0 |  | 2.7 | 0.9 | 2.0 | top |  |
| 19 | Flurry Axe (871) | 0.0 | 16.1 | -13.5 |  | 2.6 | 2.6 | 2.6 | top, guide |  |
| 20 | Tooth of the Matriarch (280021) | 12.0 |  | -9.7 |  | 2.3 | -0.7 | 0.6 | top, guide |  |
| 21 | Frightalon (14024) | 8.3 |  | -7.9 |  | 0.4 | -0.1 | 0.2 | top |  |
| 22 | Scout's Blade (19542) | 10.0 |  | -9.9 |  | 0.1 | -1.7 | -0.6 | top |  |
| 23 | The Jaw Breaker (22322) | 11.4 |  | -11.4 |  | 0.0 | -3.4 | -2.3 | top |  |
| 24 | Heartseeker (12783) | 11.9 |  | -12.1 |  | -0.2 | -4.1 | -2.7 | guide |  |
| 25 | Talon of Tor'Rel (280012) | 6.8 |  | -7.0 |  | -0.2 | -0.6 | -0.4 | top, guide |  |
| 29 | Argent Avenger (13246) | 5.8 | 8.7 | -16.3 |  | -1.8 | -2.2 | -2.0 | conditional |  |
| 31 | Deepscar Knucklebreaker (278555) | 12.1 |  | -14.7 |  | -2.7 | -4.7 | -4.0 | conditional |  |
| 33 | Mirah's Song (15806) | 10.8 |  | -13.7 |  | -2.9 | -4.4 | -3.5 | guide |  |
| 40 | Enchanted Azsharite Felbane Dagger (10697) | 7.4 |  | -13.2 |  | -5.8 | -6.2 | -5.9 | unvalued: unmodelled use |  |
| 52 | The Lobotomizer (19324) | 0.0 | 3.2 | -11.3 |  | -8.1 | -8.1 | -8.1 | guide |  |
| 56 | Hedgecutter (18498) | 2.7 | 2.0 | -13.0 |  | -8.3 | -8.5 | -8.4 | conditional |  |
| 57 | Julie's Dagger (6660) | 0.0 |  | -8.4 |  | -8.4 | -8.4 | -8.4 | unvalued: unmodelled chance on hit |  |
| 63 | Dreadmire Hatchet (278227) | 5.6 |  | -14.7 |  | -9.1 | -9.4 | -9.2 | conditional |  |
| 70 | Fiendish Machete (18310) | 11.2 |  | -21.6 |  | -10.3 | -11.4 | -10.8 | conditional |  |
| 71 | Lightcrest Hammer (276419) | 0.0 | 10.2 | -20.7 |  | -10.5 | -10.5 | -10.5 | conditional |  |
| 83 | Bandalar's Grasp (278209) | 6.7 |  | -27.5 |  | -20.8 | -12.4 | -20.8 | conditional |  |
| 86 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -12.9 |  | -12.9 | -12.9 | -12.9 | guide |  |
| 100 | Hurd Smasher (13198) | 0.0 |  | -14.4 |  | -14.4 | -14.4 | -14.4 | unvalued: unmodelled chance on hit |  |
| 111 | Fist of the Damned (10804) | 0.0 |  | -16.3 |  | -16.3 | -16.3 | -16.3 | unvalued: unmodelled chance on hit |  |
| 124 | Jang'thraze the Protector (9380) | 0.0 |  | -18.2 |  | -18.2 | -18.2 | -18.2 | unvalued: unmodelled use, chance on hit |  |
| 144 | Serenity (12781) | 0.0 |  | -23.3 |  | -23.3 | -23.3 | -23.3 | unvalued: unmodelled chance on hit |  |

## ranged (22 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 12.5 |  |  |  | 12.5 | 20.6 | 12.3 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 10.9 |  |  |  | 10.9 | 19.1 | 10.7 | top |  |
| 3 | Satyr's Bow (18323) | 7.6 |  |  |  | 7.6 | 15.1 | 7.5 | top, guide |  |
| 4 | Blackcrow (12651) | 7.6 |  |  |  | 7.6 | 14.1 | 7.4 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 8.9 |  |  |  | 8.9 | 12.4 | 8.8 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 9.7 |  |  |  | 9.7 | 7.1 | 8.2 | top, guide |  |
| 7 | Riphook (12653) | 9.1 |  |  |  | 9.1 | 8.6 | 8.9 | top |  |
| 8 | Bloodseeker (19107) | 8.9 |  |  |  | 8.9 | 7.7 | 8.4 | top, guide |  |
| 9 | Crystal Slugthrower (20722) | 8.4 |  |  |  | 8.4 | 8.0 | 8.2 | top |  |
| 10 | Ancient Bone Bow (18680) | 8.3 |  |  |  | 8.3 | 6.8 | 7.7 | top |  |
| 11 | Assassin's Throwing Axe (21135) | 8.3 |  |  |  | 8.3 | 6.8 | 7.7 | top |  |
| 12 | Escape Plan (287026) | 8.3 |  |  |  | 8.3 | 6.8 | 7.7 | top |  |
| 13 | Truesight Rifle (280083) | 7.9 |  |  |  | 7.9 | 6.0 | 6.7 | top |  |
| 14 | Eaglehorn Long Bow (13023) | 7.7 |  |  |  | 7.7 | 6.3 | 7.2 | top |  |
| 15 | Archstrike Bow of Power (15289, suffix 1555) | 7.4 |  |  |  | 7.4 | 7.0 | 7.3 | top |  |
| 16 | Hawkeye Bow of Power (15296, suffix 1555) | 7.4 |  |  |  | 7.4 | 7.0 | 7.3 | top |  |
| 17 | Guttbuster (13139) | 7.4 |  |  |  | 7.4 | 6.2 | 6.9 | top |  |
| 18 | Houndmaster's Rifle (11629) | 7.2 |  |  |  | 7.2 | 6.5 | 7.0 | top |  |
| 19 | Heartseeking Crossbow (13040) | 7.0 |  |  |  | 7.0 | 5.7 | 6.5 | top |  |
| 20 | Blasthorn Bow of Power (15288, suffix 1554) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top |  |
| 21 | Burnside Rifle of Power (15324, suffix 1554) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top |  |
| 22 | Sharpshooter Harquebus of Power (15325, suffix 1554) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top |  |

