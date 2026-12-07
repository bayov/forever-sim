# Shortlist: fury_dw

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a86d95d1b654fdc6973f`, in 7m44s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.0% (above 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 14.3117, Crit 9.6954, Hit 6.6071, Strength 0.6967, Agility 0.4938, AttackPower 0.3110
- below 8% hit: Hit 13.6601, Expertise 12.8349, Crit 8.6715, Strength 0.6669, Agility 0.4523, AttackPower 0.2977
- above 8% hit: Expertise 14.3117, Crit 9.6954, Hit 6.6071, Strength 0.6967, Agility 0.4938, AttackPower 0.3110

## head (36 of 1993 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 45.1 |  |  |  | 45.1 | 56.7 | 45.1 | top, current | yes |
| 2 | Stalwart Helm (250599) | 23.5 |  |  |  | 23.5 | 37.1 | 23.5 | top, guide |  |
| 3 | Scarlet Executioner's Guise (284086) | 26.6 |  |  |  | 26.6 | 36.5 | 26.6 | top |  |
| 4 | Mask of the Unforgiven (13404) | 22.9 |  |  |  | 22.9 | 36.0 | 22.9 | top, guide |  |
| 5 | Helm of the Executioner (22411) | 20.4 |  |  |  | 20.4 | 30.5 | 20.4 | top |  |
| 6 | Eye of Rend (12587) | 28.3 |  |  |  | 28.3 | 29.8 | 28.3 | top, guide |  |
| 7 | Crown of Heroism (226860) | 22.9 |  |  | 3.6 | 26.5 | 24.9 | 26.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Outlaw's Collar (279253) | 24.9 |  |  |  | 24.9 | 22.5 | 24.9 | top |  |
| 9 | Defias Enforcer's Mask (287019) | 23.6 |  |  |  | 23.6 | 21.8 | 23.6 | top, unvalued: set not in the sim |  |
| 10 | Ragefury Eyepatch (11735) | 23.6 |  |  |  | 23.6 | 21.3 | 23.6 | top, guide |  |
| 11 | Exalted Helmet of the Tiger (14979, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 12 | Supreme Crown of the Tiger (15439, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 13 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 14 | Crown of Tyranny (13359) | 22.1 |  |  |  | 22.1 | 20.6 | 22.1 | top |  |
| 16 | Mercurial Circlet of the Tiger (10160, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 18 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 19 | Masterwork Circlet of the Tiger (10272, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 20 | Commander's Helm of the Tiger (10379, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 21 | Hyperion Helm of the Tiger (10388, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 22 | Grand Crown of the Tiger (15193, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 23 | Magnificent Helmet of the Tiger (15670, suffix 720) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 44 | Helm of Valor (16731) | 14.9 |  |  | 3.7 | 18.6 | 17.7 | 18.6 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Imperial Plate Helm (12427) | 12.5 |  |  | 5.0 | 17.5 | 17.0 | 17.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 54 | Shadowcraft Cap (16707) | 14.1 |  |  | 3.1 | 17.2 | 16.2 | 17.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Faceguard of Heroism (226869) | 12.5 |  |  | 3.6 | 16.1 | 15.6 | 16.1 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 70 | Blessed Plate Helm (250593) | 8.9 |  |  | 5.4 | 14.2 | 13.8 | 14.2 | set partner |  |
| 75 | Lightforge Helm (16727) | 13.2 |  |  | 0.4 | 13.6 | 12.9 | 13.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Beaststalker's Cap (16677) | 9.9 |  |  | 3.1 | 13.0 | 12.2 | 13.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Savage Gladiator Helm (11729) | 11.5 |  |  |  | 11.5 | 10.8 | 11.5 | unvalued: set not in the sim |  |
| 110 | Wildheart Cowl (16720) | 4.4 |  |  | 3.4 | 7.9 | 7.7 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Coif of Elements (16667) | 5.5 |  |  | 0.4 | 5.9 | 5.6 | 5.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Dreadmist Mask (16698) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Magister's Crown (16686) | 0.6 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Crown (16693) | 0.4 |  |  | 0.3 | 0.7 | 0.6 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 191 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 14.1 |  |  |  | 14.1 | 20.8 | 14.1 | top, guide |  |
| 2 | Sentimental Locket (276740) | 11.5 |  |  |  | 11.5 | 18.3 | 11.5 | top, guide |  |
| 3 | Pendant of Celerity (22340) | 11.5 |  |  |  | 11.5 | 18.2 | 11.5 | top, guide |  |
| 4 | Mark of Fordring (15411) | 17.8 |  |  |  | 17.8 | 16.4 | 17.8 | top, current | yes |
| 5 | Star of Mystaria (12103) | 8.6 |  |  |  | 8.6 | 17.8 | 8.6 | top |  |
| 6 | Horn of Ve'han (275736) | 8.6 |  |  |  | 8.6 | 17.8 | 8.6 | top, guide |  |
| 7 | Amulet of the Darkmoon (19491) | 16.3 |  |  |  | 16.3 | 15.3 | 16.3 | top, guide |  |
| 8 | Nacreous Shell Necklace (22403) | 7.1 |  |  |  | 7.1 | 14.1 | 7.1 | top |  |
| 9 | Everstaring Abomination Eye (284097) | 6.6 |  |  |  | 6.6 | 13.7 | 6.6 | top |  |
| 10 | Prismatic Pendant of the Tiger (12048, suffix 698) | 12.6 |  |  |  | 12.6 | 11.9 | 12.6 | top |  |
| 11 | Vermilion Necklace of the Tiger (12027, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 12 | Granite Necklace of the Tiger (12036, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 13 | Jungle Necklace of the Tiger (12046, suffix 695) | 11.4 |  |  |  | 11.4 | 10.7 | 11.4 | top |  |
| 14 | Selenium Chain of the Tiger (12025, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 15 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 16 | Marble Necklace of the Tiger (12034, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 17 | Obsidian Pendant of the Tiger (12035, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 18 | Swamp Pendant of the Tiger (12045, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 19 | Fire Opal Necklace of the Tiger (11946, suffix 692) | 10.2 |  |  |  | 10.2 | 9.6 | 10.2 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 10.2 |  |  |  | 10.2 | 9.6 | 10.2 | top |  |
| 21 | Emberfury Talisman (12929) | 10.0 |  |  |  | 10.0 | 9.0 | 10.0 | top, guide |  |
| 22 | Imperial Jewel (11933) | 10.0 |  |  |  | 10.0 | 9.5 | 10.0 | top |  |
| 23 | Tempest Talisman (18317) | 9.8 |  |  |  | 9.8 | 8.8 | 9.8 | top |  |
| 25 | Arctic Pendant of the Tiger (12044, suffix 690) | 9.5 |  |  |  | 9.5 | 9.0 | 9.5 | top |  |
| 67 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Drakefire Amulet (16309) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (38 of 1750 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 17.4 |  |  |  | 17.4 | 27.6 | 17.4 | top, guide |  |
| 2 | Hermit's Pauldron (275737) | 16.7 |  |  |  | 16.7 | 25.5 | 16.7 | top, guide |  |
| 3 | Defiler's Plate Spaulders (20212) | 20.9 |  |  | 3.2 | 24.1 | 22.9 | 24.1 | top |  |
| 4 | Wyrmhide Spaulders (12082) | 13.6 |  |  |  | 13.6 | 24.1 | 13.6 | top, guide |  |
| 5 | Darkspear Pauldrons (272105) | 23.0 |  |  |  | 23.0 | 20.9 | 23.0 | top |  |
| 6 | Darkspear Epaulets (272106) | 23.0 |  |  |  | 23.0 | 20.9 | 23.0 | top, current |  |
| 7 | Defiler's Leather Shoulders (20194) | 18.2 |  |  | 3.2 | 21.4 | 20.3 | 21.4 | top |  |
| 8 | Spaulders of Containment (287022) | 21.3 |  |  |  | 21.3 | 19.5 | 21.3 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 14.3 |  |  |  | 14.3 | 21.0 | 14.3 | top, guide: set not in the sim |  |
| 10 | Lightforge Spaulders (16729) | 14.7 |  |  | 0.4 | 15.1 | 21.0 | 15.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 20.9 |  |  |  | 20.9 | 19.7 | 20.9 | top |  |
| 12 | Black Dragonscale Shoulders (15051) | 12.4 |  |  | 8.4 | 20.8 | 20.3 | 20.8 | top |  |
| 13 | Death's Clutch (14503) | 15.9 |  |  |  | 15.9 | 19.4 | 15.9 | top, guide |  |
| 14 | Darkspear Spaulders (272108) | 18.1 |  |  |  | 18.1 | 16.7 | 18.1 | top |  |
| 15 | Spaulders of Heroism (226858) | 14.3 |  |  | 3.6 | 17.9 | 17.0 | 17.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Pauldrons of Heroism (226867) | 13.3 |  |  | 3.6 | 16.9 | 16.1 | 16.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 18 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 19 | Supreme Shoulders of the Tiger (15441, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 20 | Triumphant Shoulder Pads of the Tiger (15686, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 21 | Commander's Pauldrons of the Tiger (10383, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 22 | Hyperion Pauldrons of the Tiger (10390, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 23 | Exalted Epaulets of the Tiger (14981, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 24 | Dark Warder's Pauldrons (22241) | 16.1 |  |  |  | 16.1 | 15.0 | 16.1 | top, guide |  |
| 25 | Shadowcraft Spaulders (16708) | 12.2 |  |  | 3.1 | 15.3 | 15.8 | 15.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Spaulders of Valor (16733) | 12.1 |  |  | 3.7 | 15.8 | 15.1 | 15.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Defias Enforcer's Shoulderpads (276741) | 13.6 |  |  |  | 13.6 | 12.7 | 13.6 | unvalued: set not in the sim |  |
| 52 | Imperial Plate Shoulders (12428) | 8.4 |  |  | 5.0 | 13.3 | 13.0 | 13.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 62 | Defiler's Chain Pauldrons (20158) | 9.9 |  |  | 3.2 | 13.1 | 12.2 | 13.1 | set partner |  |
| 69 | Stormshroud Shoulders (15058) | 9.7 |  |  | 1.6 | 11.3 | 10.2 | 11.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 80 | Blessed Plate Pauldrons (250586) | 4.3 |  |  | 5.4 | 9.6 | 9.4 | 9.6 | set partner |  |
| 88 | Beaststalker's Mantle (16679) | 5.4 |  |  | 3.1 | 8.5 | 8.1 | 8.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Pauldrons of Elements (16669) | 3.7 |  |  | 0.4 | 4.0 | 3.9 | 4.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Wildheart Spaulders (16718) | 0.4 |  |  | 3.4 | 3.8 | 3.8 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Dreadmist Mantle (16701) | 0.6 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Magister's Mantle (16689) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Devout Mantle (16695) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 1101 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 15.3 |  |  |  | 15.3 | 22.0 | 15.3 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 7.4 |  |  |  | 7.4 | 14.4 | 7.4 | top |  |
| 3 | Cloak of Flames (3475) | 6.6 |  |  |  | 6.6 | 13.7 | 6.6 | top |  |
| 4 | Stalwart Cloak (272415) | 6.6 |  |  |  | 6.6 | 13.7 | 6.6 | top |  |
| 5 | Cape of the Black Baron (13340) | 13.6 |  |  |  | 13.6 | 12.7 | 13.6 | top, guide |  |
| 6 | Deathguard's Cloak (20068) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 7 | Master's Cloak of the Tiger (10249, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 8 | Adventurer's Cape of the Tiger (10258, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 9 | Masterwork Cape of the Tiger (10267, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 10 | Supreme Cape of the Tiger (15437, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 11 | Shroud of Domination (22337) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top, guide |  |
| 12 | Windserpent Scaled Cloak (284866) | 8.2 |  |  |  | 8.2 | 11.4 | 8.2 | top |  |
| 13 | Blackveil Cape (11626) | 11.1 |  |  |  | 11.1 | 10.3 | 11.1 | top, guide |  |
| 14 | Councillor's Cloak of the Tiger (10098, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 17 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 18 | Mighty Cloak of the Tiger (10148, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 19 | Mercurial Cloak of the Tiger (10159, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 20 | Elegant Cloak of the Tiger (10212, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 22 | Engraved Cape of the Tiger (10231, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 23 | Celestial Cape of the Tiger (14313, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 25 | Eternal Cloak of the Tiger (14331, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 26 | Grand Cloak of the Tiger (15190, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 28 | Impenetrable Cloak of the Tiger (15661, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 29 | Magnificent Cloak of the Tiger (15671, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 31 | Pale Moon Cloak (18734) | 8.3 |  |  |  | 8.3 | 10.1 | 8.3 | top, guide |  |
| 34 | Fel Cape (279269) | 9.7 |  |  |  | 9.7 | 8.7 | 9.7 | guide |  |
| 44 | Horseman's Unyielding Shroud (284100) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | unvalued: set not in the sim |  |

## chest (41 of 2442 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Timbermaw Tunic (252484) | 41.6 |  |  |  | 41.6 | 38.8 | 41.6 | top, current | yes |
| 2 | Dawn Armor (252483) | 34.6 |  |  |  | 34.6 | 39.1 | 34.6 | top, guide |  |
| 3 | Breastplate of Heroism (226862) | 27.7 |  |  | 3.6 | 31.2 | 37.1 | 31.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Savage Gladiator Chain (11726) | 32.6 |  |  |  | 32.6 | 30.0 | 32.6 | top, guide: set not in the sim |  |
| 5 | Furbolg Rib Protector (280084) | 19.8 |  |  |  | 19.8 | 29.5 | 19.8 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 28.4 |  |  |  | 28.4 | 26.0 | 28.4 | top |  |
| 7 | Tombstone Breastplate (13944) | 27.8 |  |  |  | 27.8 | 25.3 | 27.8 | top, guide |  |
| 8 | Onyxia Scale Breastplate (15141) | 27.6 |  |  |  | 27.6 | 25.5 | 27.6 | top |  |
| 9 | Shadowcraft Tunic (16721) | 18.1 |  |  | 3.1 | 21.2 | 25.8 | 21.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Robes of Dark Summons (280057) | 13.0 |  |  |  | 13.0 | 25.6 | 13.0 | top |  |
| 11 | Ogre Forged Hauberk (18530) | 25.1 |  |  |  | 25.1 | 23.1 | 25.1 | top |  |
| 12 | Burnished Pridescales (280073) | 17.8 |  |  |  | 17.8 | 24.3 | 17.8 | top, guide |  |
| 13 | Black Dragonscale Breastplate (15050) | 15.6 |  |  | 8.4 | 23.9 | 23.3 | 23.9 | top |  |
| 14 | Cutthroat Chestguard (276739) | 16.6 |  |  |  | 16.6 | 23.2 | 16.6 | top |  |
| 15 | Atal'ai Breastplate of Power (10784, suffix 1572) | 23.0 |  |  |  | 23.0 | 22.0 | 23.0 | top |  |
| 16 | Mighty Tunic of the Tiger (10151, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 17 | Mercurial Breastplate of the Tiger (10157, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 18 | Nightshade Tunic of the Tiger (10220, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 19 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 20 | Masterwork Breastplate of the Tiger (10266, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 21 | Hyperion Armor of the Tiger (10384, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 22 | Exalted Harness of the Tiger (14975, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 23 | Supreme Breastplate of the Tiger (15442, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 24 | Triumphant Chestpiece of the Tiger (15680, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 25 | Chestguard of Heroism (226872) | 18.5 |  |  | 3.6 | 22.0 | 21.0 | 22.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 26 | Cadaverous Armor (14637) | 18.7 |  |  | 3.1 | 21.8 | 21.0 | 21.8 | set partner |  |
| 35 | Stormshroud Armor (15056) | 19.4 |  |  | 1.6 | 21.0 | 18.9 | 21.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Defias Enforcer's Chest (287020) | 20.6 |  |  |  | 20.6 | 19.3 | 20.6 | unvalued: set not in the sim |  |
| 46 | Blessed Plate Chest (250594) | 14.6 |  |  | 5.4 | 20.0 | 19.3 | 20.0 | set partner |  |
| 47 | Breastplate of Valor (16730) | 15.4 |  |  | 3.7 | 19.1 | 18.2 | 19.1 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Beaststalker's Tunic (16674) | 15.9 |  |  | 3.1 | 19.1 | 17.9 | 19.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Imperial Plate Chest (12422) | 12.5 |  |  | 5.0 | 17.5 | 17.0 | 17.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 82 | Lightforge Breastplate (16726) | 13.9 |  |  | 0.4 | 14.3 | 13.4 | 14.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Bloodmail Hauberk (14611) | 7.7 |  |  | 4.9 | 12.5 | 12.2 | 12.5 | set partner |  |
| 129 | Wildheart Vest (16706) | 0.2 |  |  | 3.4 | 3.6 | 3.6 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Vest of Elements (16666) | 1.4 |  |  | 0.4 | 1.8 | 1.7 | 1.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Magister's Robes (16688) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Devout Robe (16690) | 0.4 |  |  | 0.3 | 0.7 | 0.6 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Dreadmist Robe (16700) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 232 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 262 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 1514 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 16.3 |  |  |  | 16.3 | 22.3 | 16.3 | top, current | yes |
| 2 | Spike Crested Bracers (280061) | 12.2 |  |  |  | 12.2 | 18.2 | 12.2 | top, guide |  |
| 3 | Berserker Bracers (19578) | 17.2 |  |  |  | 17.2 | 16.3 | 17.2 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 17.0 |  |  |  | 17.0 | 15.9 | 17.0 | top |  |
| 5 | Blackmist Armguards (12966) | 10.1 |  |  |  | 10.1 | 17.0 | 10.1 | top, guide |  |
| 6 | Gargantuan Wristguards (280010) | 11.5 |  |  |  | 11.5 | 16.9 | 11.5 | top, guide |  |
| 7 | Slashclaw Bracers (13211) | 10.1 |  |  |  | 10.1 | 16.8 | 10.1 | top |  |
| 8 | Berserker Bracers (19580) | 15.3 |  |  |  | 15.3 | 14.5 | 15.3 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 14.7 |  |  |  | 14.7 | 13.7 | 14.7 | top |  |
| 10 | Vambraces of the Sadist (13400) | 14.6 |  |  |  | 14.6 | 13.3 | 14.6 | top, guide |  |
| 11 | Bracers of Heroism (226863) | 10.1 |  |  | 3.6 | 13.7 | 13.2 | 13.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Time-Forgotten Bindings (287041) | 6.6 |  |  |  | 6.6 | 13.7 | 6.6 | top |  |
| 13 | Blessed Plate Bracers (250590) | 7.9 |  |  | 5.4 | 13.2 | 12.9 | 13.2 | top |  |
| 14 | Bracers of the Eclipse (18375) | 12.4 |  |  |  | 12.4 | 11.7 | 12.4 | top, guide |  |
| 15 | Mighty Armsplints of the Tiger (10147, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 16 | Mercurial Bracers of the Tiger (10156, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 17 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 18 | Masterwork Bracers of the Tiger (10265, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 19 | Emberplate Armguards of the Tiger (11767, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 20 | Supreme Bracers of the Tiger (15436, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 21 | Triumphant Bracers of the Tiger (15679, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 22 | Warpwood Bracers (270124) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 23 | Gordok Bracers of Power (18533) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top, guide |  |
| 24 | Windtalker's Wristguards (19582) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top |  |
| 28 | Imperial Plate Bracers (12425) | 6.3 |  |  | 5.0 | 11.2 | 11.0 | 11.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 43 | Wristguards of Heroism (226865) | 7.1 |  |  | 3.6 | 10.6 | 10.3 | 10.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 45 | Beaststalker's Bindings (16681) | 7.4 |  |  | 3.1 | 10.5 | 9.9 | 10.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Shadowcraft Bracers (16710) | 7.4 |  |  | 3.1 | 10.5 | 9.9 | 10.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Bracers of Valor (16735) | 6.4 |  |  | 3.7 | 10.0 | 9.7 | 10.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Lightforge Bracers (16722) | 8.0 |  |  | 0.4 | 8.4 | 8.0 | 8.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Wildheart Bracers (16714) | 3.6 |  |  | 3.4 | 7.1 | 6.9 | 7.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Bindings of Elements (16671) | 2.2 |  |  | 0.4 | 2.6 | 4.7 | 2.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Bracers (16703) | 0.3 |  |  | 0.3 | 0.6 | 0.5 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Bracers (16697) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Bindings (16683) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1878 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Heroism (226861) | 22.2 |  |  | 3.6 | 25.8 | 24.2 | 25.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Devilsaur Gauntlets (15063) | 18.4 |  |  | 6.6 | 25.0 | 23.6 | 25.0 | top, guide |  |
| 3 | Voone's Vice Grips (13963) | 14.4 |  |  |  | 14.4 | 24.6 | 14.4 | top, guide |  |
| 4 | Raider Gauntlets (272095) | 24.2 |  |  |  | 24.2 | 23.0 | 24.2 | top, current |  |
| 5 | Stormshroud Gloves (21278) | 16.3 |  |  | 1.6 | 17.9 | 23.9 | 17.9 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 6 | Edgemaster's Handguards (14551) | 14.3 |  | 8.3 |  | 22.6 | 21.1 | 22.6 | top |  |
| 7 | Bloodmail Gauntlets (14615) | 17.4 |  |  | 4.9 | 22.2 | 20.9 | 22.2 | top |  |
| 8 | Timbermaw Brawlers (19049) | 21.5 |  |  |  | 21.5 | 20.3 | 21.5 | top, guide |  |
| 9 | Death Grips (18722) | 18.6 |  |  |  | 18.6 | 21.5 | 18.6 | top, guide |  |
| 10 | Raider Gloves (272099) | 21.0 |  |  |  | 21.0 | 19.5 | 21.0 | top |  |
| 11 | Raider Gauntlets (272096) | 21.0 |  |  |  | 21.0 | 19.9 | 21.0 | top |  |
| 12 | Storm Gauntlets (12632) | 7.5 | 6.0 |  |  | 13.5 | 20.5 | 13.5 | top |  |
| 13 | Gauntlets of Accuracy (18349) | 14.0 |  |  |  | 14.0 | 20.4 | 14.0 | top, guide |  |
| 14 | Raider Gloves (272100) | 18.3 |  |  |  | 18.3 | 17.1 | 18.3 | top |  |
| 15 | Vice Grips of the Tiger (9640, suffix 701) | 18.1 |  |  |  | 18.1 | 17.1 | 18.1 | top |  |
| 16 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 17.4 |  |  |  | 17.4 | 16.3 | 17.4 | top |  |
| 17 | Reiver Claws (13162) | 17.4 |  |  |  | 17.4 | 16.0 | 17.4 | top |  |
| 18 | Gauntlets of Valor (16737) | 13.3 |  |  | 3.7 | 17.0 | 16.4 | 17.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Cadaverous Gloves (14640) | 13.7 |  |  | 3.1 | 16.8 | 16.2 | 16.8 | top |  |
| 20 | Gargoyle Slashers (13957) | 16.7 |  |  |  | 16.7 | 15.3 | 16.7 | top |  |
| 21 | Gordok's Handguards (18366) | 16.7 |  |  |  | 16.7 | 15.3 | 16.7 | top |  |
| 22 | Shadowcraft Gloves (16712) | 13.2 |  |  | 3.1 | 16.3 | 15.4 | 16.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 42 | Heavy Thorium Gauntlets (279264) | 14.6 |  |  |  | 14.6 | 14.0 | 14.6 | guide |  |
| 53 | Dreadmist Wraps (16705) | 6.6 |  |  | 0.3 | 6.9 | 14.0 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Imperial Plate Gauntlets (250589) | 8.4 |  |  | 5.0 | 13.3 | 13.0 | 13.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Gauntlets of Elements (16672) | 6.3 |  |  | 0.4 | 6.6 | 13.0 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Handguards of Heroism (226870) | 7.7 |  |  | 3.6 | 11.2 | 10.9 | 11.2 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 88 | Lightforge Gauntlets (16724) | 9.8 |  |  | 0.4 | 10.2 | 9.7 | 10.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Beaststalker's Gloves (16676) | 6.9 |  |  | 3.1 | 10.0 | 9.4 | 10.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Blessed Plate Gauntlet (250588) | 3.9 |  |  | 5.4 | 9.3 | 9.1 | 9.3 | set partner |  |
| 107 | Savage Gladiator Grips (11730) | 7.9 |  |  |  | 7.9 | 7.4 | 7.9 | unvalued: set not in the sim |  |
| 144 | Wildheart Gloves (16717) | 0.2 |  |  | 3.4 | 3.6 | 3.6 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Gloves (16684) | 0.4 |  |  | 0.3 | 0.7 | 0.6 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Devout Gloves (16692) | 0.3 |  |  | 0.3 | 0.6 | 0.5 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 1753 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Girdle (20204) | 21.5 |  |  | 3.2 | 24.7 | 23.2 | 24.7 | top |  |
| 2 | Defiler's Chain Girdle (20150) | 20.3 |  |  | 3.2 | 23.5 | 22.0 | 23.5 | top |  |
| 3 | Defiler's Leather Girdle (20190) | 20.3 |  |  | 3.2 | 23.5 | 22.0 | 23.5 | top |  |
| 4 | Marksman's Girdle (22232) | 17.0 |  |  |  | 17.0 | 23.2 | 17.0 | top |  |
| 5 | Brigam Girdle (13142) | 16.4 |  |  |  | 16.4 | 23.0 | 16.4 | top, guide |  |
| 6 | Valiant's Waistguard (272403) | 21.6 |  |  |  | 21.6 | 20.2 | 21.6 | top, current |  |
| 7 | Might of the Timbermaw (19044) | 21.5 |  |  |  | 21.5 | 20.3 | 21.5 | top, guide |  |
| 8 | Defiler's Lamellar Girdle (20177) | 20.1 |  |  |  | 20.1 | 18.7 | 20.1 | top |  |
| 9 | Omokk's Girth Restrainer (13959) | 19.4 |  |  |  | 19.4 | 18.0 | 19.4 | top, guide |  |
| 10 | Bloodmail Belt (14614) | 14.3 |  |  | 4.9 | 19.2 | 18.3 | 19.2 | top |  |
| 11 | Belt of Heroism (226864) | 15.4 |  |  | 3.6 | 19.0 | 18.1 | 19.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Defiler's Lamellar Girdle (20179) | 17.4 |  |  |  | 17.4 | 16.0 | 17.4 | top |  |
| 13 | Belt of Valor (16736) | 13.2 |  |  | 3.7 | 16.9 | 16.2 | 16.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Defiler's Plate Girdle (20205) | 16.7 |  |  |  | 16.7 | 15.3 | 16.7 | top |  |
| 15 | Blessed Plate Belt (250592) | 10.9 |  |  | 5.4 | 16.3 | 15.8 | 16.3 | top |  |
| 16 | Shadowcraft Belt (16713) | 13.2 |  |  | 3.1 | 16.3 | 15.4 | 16.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Adventurer's Belt of the Tiger (10259, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 19 | Masterwork Girdle of the Tiger (10269, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 20 | Hyperion Girdle of the Tiger (10387, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 21 | Foresight Girdle of the Tiger (13387, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 28 | Cliff Walker's Cinch (260184) | 15.8 |  |  |  | 15.8 | 15.0 | 15.8 | guide |  |
| 29 | Cadaverous Belt (14636) | 12.4 |  |  | 3.1 | 15.5 | 15.0 | 15.5 | set partner |  |
| 37 | Waistguard of Heroism (226866) | 11.5 |  |  | 3.6 | 15.1 | 14.5 | 15.1 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 49 | Lightforge Belt (16723) | 10.6 |  |  | 0.4 | 11.0 | 14.2 | 11.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Beaststalker's Belt (16680) | 10.5 |  |  | 3.1 | 13.6 | 13.0 | 13.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Imperial Plate Belt (12424) | 8.4 |  |  | 5.0 | 13.3 | 13.0 | 13.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 107 | Cord of Elements (16673) | 6.4 |  |  | 0.4 | 6.8 | 6.6 | 6.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Wildheart Belt (16716) | 0.2 |  |  | 3.4 | 3.6 | 3.6 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Dreadmist Belt (16702) | 0.6 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Magister's Belt (16685) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Devout Belt (16696) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 2102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 43.8 |  |  |  | 43.8 | 56.0 | 43.8 | top, current | yes |
| 2 | Outrider's Plate Legguards (22651) | 35.8 |  |  |  | 35.8 | 41.0 | 35.8 | top, guide |  |
| 3 | Outrider's Chain Leggings (22673) | 33.6 |  |  |  | 33.6 | 38.2 | 33.6 | top |  |
| 4 | Cloudkeeper Legplates (14554) | 23.8 | 11.2 |  |  | 35.0 | 33.6 | 35.0 | top |  |
| 5 | Handcrafted Mastersmith Leggings (13498) | 31.7 |  |  |  | 31.7 | 29.5 | 31.7 | top, guide |  |
| 6 | Devilsaur Leggings (15062) | 24.0 |  |  | 6.6 | 30.6 | 29.0 | 30.6 | top, guide |  |
| 7 | Blademaster Leggings (12963) | 23.8 |  |  |  | 23.8 | 29.5 | 23.8 | top, guide |  |
| 8 | Warbear Woolies (15065) | 28.4 |  |  |  | 28.4 | 26.8 | 28.4 | top |  |
| 9 | Legplates of Heroism (226859) | 24.7 |  |  | 3.6 | 28.3 | 27.0 | 28.3 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Plaguehound Leggings (18736) | 21.4 |  |  |  | 21.4 | 27.2 | 21.4 | top, guide |  |
| 11 | Azerothium Legplates (279265) | 25.6 |  |  |  | 25.6 | 24.1 | 25.6 | top |  |
| 12 | Black Dragonscale Leggings (15052) | 16.8 |  |  | 8.4 | 25.2 | 24.5 | 25.2 | top |  |
| 13 | Legplates of Valor (16732) | 21.5 |  |  | 3.7 | 25.1 | 24.0 | 25.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Pristine Scorpid Leggings (252606) | 24.2 |  |  |  | 24.2 | 22.5 | 24.2 | top |  |
| 15 | Outrider's Leather Pants (22740) | 23.5 |  |  |  | 23.5 | 21.3 | 23.5 | top |  |
| 16 | Defias Enforcer's Legguards (276746) | 16.5 |  |  |  | 16.5 | 22.7 | 16.5 | top, unvalued: set not in the sim |  |
| 17 | Mighty Leggings of the Tiger (10152, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 18 | Mercurial Legguards of the Tiger (10162, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 19 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 20 | Masterwork Legplates of the Tiger (10273, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 21 | Hyperion Legplates of the Tiger (10389, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 22 | Supreme Leggings of the Tiger (15440, suffix 723) | 22.6 |  |  |  | 22.6 | 21.3 | 22.6 | top |  |
| 33 | Bloodmail Legguards (14612) | 16.4 |  |  | 4.9 | 21.3 | 20.3 | 21.3 | set partner |  |
| 34 | Stormshroud Pants (15057) | 19.4 |  |  | 1.6 | 21.0 | 18.9 | 21.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 45 | Beaststalker's Pants (16678) | 17.0 |  |  | 3.1 | 20.1 | 18.9 | 20.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Cadaverous Leggings (14638) | 16.2 |  |  | 3.1 | 19.3 | 18.6 | 19.3 | set partner |  |
| 55 | Lightforge Legplates (16728) | 18.4 |  |  | 0.4 | 18.8 | 17.8 | 18.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Imperial Plate Leggings (12429) | 12.5 |  |  | 5.0 | 17.5 | 17.0 | 17.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 68 | Savage Gladiator Leggings (11728) | 17.2 |  |  |  | 17.2 | 16.1 | 17.2 | unvalued: set not in the sim |  |
| 77 | Shadowcraft Pants (16709) | 12.3 |  |  | 3.1 | 15.5 | 14.4 | 15.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Legguards of Heroism (226868) | 11.1 |  |  | 3.6 | 14.7 | 14.2 | 14.7 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 90 | Magister's Leggings (16687) | 6.3 |  |  | 0.3 | 6.6 | 12.9 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Kilt (16719) | 8.8 |  |  | 3.4 | 12.2 | 11.8 | 12.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Blessed Plate Leggings (250591) | 5.5 |  |  | 5.4 | 10.9 | 10.7 | 10.9 | set partner |  |
| 137 | Krol'dok Warplate Legplates (287013) | 5.6 |  |  |  | 5.6 | 5.3 | 5.6 | unvalued: set not in the sim |  |
| 148 | Kilt of Elements (16668) | 0.9 |  |  | 0.4 | 1.3 | 1.2 | 1.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Dreadmist Leggings (16699) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Skirt (16694) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1749 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 20.5 |  |  | 3.6 | 24.1 | 30.6 | 24.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Bloodmail Boots (14616) | 16.8 |  |  | 4.9 | 21.7 | 28.2 | 21.7 | top |  |
| 3 | Furbolg Berserker's Boots (287033) | 26.9 |  |  |  | 26.9 | 24.8 | 26.9 | top, current | yes |
| 4 | Windreaver Greaves (13967) | 16.5 |  |  |  | 16.5 | 22.7 | 16.5 | top, guide |  |
| 5 | Sabatons of Heroism (226871) | 13.0 |  |  | 3.6 | 16.6 | 21.1 | 16.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Defiler's Plate Greaves (20208) | 15.7 |  |  | 3.2 | 18.9 | 17.9 | 18.9 | top |  |
| 7 | Drudge Boots (21532) | 17.5 |  |  |  | 17.5 | 16.4 | 17.5 | top |  |
| 8 | Shadowcraft Boots (16711) | 12.4 |  |  | 3.1 | 15.5 | 16.7 | 15.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Masterwork Boots of the Tiger (10270, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 10 | Supreme Shoes of the Tiger (15435, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 11 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 12 | Hyperion Greaves of the Tiger (10385, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 13 | Battlechaser's Greaves (12555) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top, guide |  |
| 14 | Exalted Sabatons of the Tiger (14978, suffix 707) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top |  |
| 15 | Scalegut Treaders (275618) | 15.8 |  |  |  | 15.8 | 14.9 | 15.8 | top |  |
| 16 | Defiler's Lamellar Greaves (20181) | 15.7 |  |  |  | 15.7 | 14.8 | 15.7 | top |  |
| 17 | Dunestalker's Boots (20715) | 15.7 |  |  |  | 15.7 | 14.6 | 15.7 | top |  |
| 21 | Engraved Boots of the Tiger (10234, suffix 705) | 15.5 |  |  |  | 15.5 | 14.5 | 15.5 | top |  |
| 22 | Adventurer's Boots of the Tiger (10257, suffix 705) | 15.5 |  |  |  | 15.5 | 14.5 | 15.5 | top |  |
| 23 | Commander's Boots of the Tiger (10376, suffix 705) | 15.5 |  |  |  | 15.5 | 14.5 | 15.5 | top |  |
| 25 | Grand Boots of the Tiger (15189, suffix 705) | 15.5 |  |  |  | 15.5 | 14.5 | 15.5 | top |  |
| 30 | Lavawalker Greaves (13527) | 11.7 |  |  |  | 11.7 | 14.8 | 11.7 | top, guide |  |
| 31 | Blessed Plate Boots (250587) | 9.4 |  |  | 5.4 | 14.7 | 14.3 | 14.7 | set partner |  |
| 39 | Greaves of Withering Despair (22240) | 7.2 |  |  |  | 7.2 | 14.2 | 7.2 | guide |  |
| 40 | Defiler's Leather Boots (20186) | 10.9 |  |  | 3.2 | 14.1 | 13.4 | 14.1 | set partner |  |
| 41 | Imperial Plate Boots (12426) | 9.1 |  |  | 5.0 | 14.0 | 13.6 | 14.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 46 | Savage Gladiator Greaves (11731) | 13.7 |  |  |  | 13.7 | 12.8 | 13.7 | unvalued: set not in the sim |  |
| 47 | Beaststalker's Boots (16675) | 10.4 |  |  | 3.1 | 13.5 | 12.6 | 13.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Boots of Valor (16734) | 8.7 |  |  | 3.7 | 12.4 | 11.9 | 12.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Defiler's Chain Greaves (20154) | 7.4 |  |  | 3.2 | 10.6 | 10.0 | 10.6 | set partner |  |
| 76 | Cadaverous Walkers (14641) | 7.5 |  |  | 3.1 | 10.6 | 10.2 | 10.6 | set partner |  |
| 92 | Defias Enforcer's Prowlers (287021) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | unvalued: set not in the sim |  |
| 99 | Lightforge Boots (16725) | 7.7 |  |  | 0.4 | 8.1 | 7.7 | 8.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Boots of Elements (16670) | 5.2 |  |  | 0.4 | 5.6 | 5.1 | 5.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Wildheart Boots (16715) | 0.2 |  |  | 3.4 | 3.6 | 3.6 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Magister's Boots (16682) | 0.5 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Dreadmist Sandals (16704) | 0.5 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Devout Sandals (16691) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Stormcloth Boots (10039) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: set not in the sim |  |

## finger (26 of 798 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 20.7 |  |  |  | 20.7 | 26.5 | 20.7 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 13.5 |  |  |  | 13.5 | 20.0 | 13.5 | top, guide |  |
| 3 | Blackstone Ring (17713) | 12.8 |  |  |  | 12.8 | 19.6 | 12.8 | top, guide |  |
| 4 | Tarnished Elven Ring (18500) | 11.5 |  |  |  | 11.5 | 18.2 | 11.5 | top |  |
| 5 | Signet of the Soulless Rider (284102) | 13.1 |  |  |  | 13.1 | 16.2 | 13.1 | top, unvalued: set not in the sim |  |
| 6 | Venomvessel Ring (280015) | 7.3 |  |  |  | 7.3 | 15.0 | 7.3 | top, guide |  |
| 7 | Engraved Band (260219) | 14.6 |  |  |  | 14.6 | 13.7 | 14.6 | top, guide |  |
| 8 | Rune Band of Wizardry (22339) | 7.3 |  |  |  | 7.3 | 14.3 | 7.3 | top, guide |  |
| 9 | Channeler's Ring (272406) | 7.1 |  |  |  | 7.1 | 14.1 | 7.1 | top |  |
| 10 | Legionnaire's Band (19510) | 13.8 |  |  |  | 13.8 | 13.0 | 13.8 | top |  |
| 11 | Ring of Demonic Guile (18314) | 6.6 |  |  |  | 6.6 | 13.7 | 6.6 | top, guide |  |
| 12 | Painweaver Band (13098) | 13.4 |  |  |  | 13.4 | 12.2 | 13.4 | top, current | yes |
| 13 | Opal Ring of the Tiger (11980, suffix 699) | 13.1 |  |  |  | 13.1 | 12.3 | 13.1 | top |  |
| 14 | Prismatic Band of the Tiger (12017, suffix 698) | 12.6 |  |  |  | 12.6 | 11.9 | 12.6 | top |  |
| 15 | Peridot Circle of the Tiger (11979, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 16 | Vermilion Band of the Tiger (11992, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 17 | Granite Ring of the Tiger (12005, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 18 | Jungle Ring of the Tiger (12016, suffix 696) | 11.9 |  |  |  | 11.9 | 11.2 | 11.9 | top |  |
| 19 | Queen Guard's Royal Seal (284282) | 11.6 |  |  |  | 11.6 | 11.0 | 11.6 | top |  |
| 20 | Drakeclaw Band of the Tiger (10795, suffix 695) | 11.4 |  |  |  | 11.4 | 10.7 | 11.4 | top |  |
| 21 | Legionnaire's Band (19511) | 11.4 |  |  |  | 11.4 | 10.7 | 11.4 | top |  |
| 22 | Myrmidon's Signet (2246) | 11.1 |  |  |  | 11.1 | 10.5 | 11.1 | top |  |
| 23 | Magma Forged Band (22255) | 10.8 |  |  |  | 10.8 | 10.1 | 10.8 | top |  |
| 25 | Jasper Link of the Tiger (11978, suffix 693) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 35 | Band of the Ogre King (18522) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | guide |  |
| 104 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 106 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 22.9 |  |  | 22.9 | 22.9 | 22.9 | top, current | yes |
| 2 | Darkmoon Card: Maelstrom (19289) | 0.0 | 20.7 |  |  | 20.7 | 20.7 | 20.7 | top |  |
| 3 | Blackhand's Breadth (13965) | 9.7 | 10.6 |  |  | 20.3 | 19.3 | 20.3 | top, current | yes |
| 4 | Adaptive Combat Assistant (272437) | 15.7 | 0.5 |  |  | 16.2 | 14.6 | 16.2 | top, guide |  |
| 5 | Hand of Justice (11815) | 3.7 | 12.3 |  |  | 16.0 | 15.9 | 16.0 | top, guide |  |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 7 | Rune of the Guard Captain (19120) | 9.0 |  |  |  | 9.0 | 13.7 | 9.0 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 6.6 |  |  |  | 6.6 | 13.7 | 6.6 | top, guide |  |
| 9 | Behemoth Bones (280065) | 10.6 |  |  |  | 10.6 | 10.1 | 10.6 | top |  |
| 10 | Counterattack Lodestone (18537) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, guide |  |
| 11 | Lucky Shovelnose Tuft (280060) | 7.7 |  |  |  | 7.7 | 7.3 | 7.7 | top, guide |  |
| 12 | Vigilance Charm (18370) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 13 | Cannonball Runner (13382) | 3.3 |  |  |  | 3.3 | 6.8 | 3.3 | top, guide: unmodelled use |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | top |  |
| 15 | Flamebreak Talisman (280071) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top, guide |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 19 | Jewel of the Guard Captain (270225) | 5.3 |  |  |  | 5.3 | 4.7 | 5.3 | top |  |
| 20 | Winds of Tanaris (286556) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 21 | Scalding Flamehoof (280074) | 4.8 |  |  |  | 4.8 | 4.5 | 4.8 | top, guide |  |
| 33 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 48 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (37 of 734 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Teebu's Blazing Longsword (1728) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | top, current | yes |
| 2 | Ironfoe (11684) | 0.0 | 47.4 | -46.3 |  | 1.1 | 1.1 | 1.1 | top, guide |  |
| 3 | Dal'Rend's Sacred Charge (12940) | 12.5 |  | -24.0 | 7.8 | -3.8 | -4.9 | -3.8 | top, guide |  |
| 4 | Sword of Zeal (6622) | 0.0 | 17.9 | -23.4 |  | -5.5 | -5.5 | -5.5 | top, guide |  |
| 5 | Ironwood Blade (279259) | 12.2 |  | -25.3 |  | -13.1 | -6.3 | -13.1 | top, current |  |
| 6 | Thrash Blade (17705) | 0.0 | 38.3 | -47.7 |  | -9.4 | -9.4 | -9.4 | top |  |
| 7 | Krol Blade (2244) | 14.6 |  | -26.0 |  | -11.4 | -12.6 | -11.4 | top |  |
| 8 | Frostbite (19103) | 10.5 |  | -24.6 |  | -14.2 | -14.6 | -14.2 | top |  |
| 9 | Axe of the Deep Woods (811) | 0.0 | 13.6 | -28.1 |  | -14.6 | -14.6 | -14.6 | top |  |
| 10 | Legionnaire's Sword (19550) | 9.1 |  | -27.9 |  | -18.9 | -19.3 | -18.9 | top |  |
| 11 | Blade of Senseless Slaughter (284101) | 9.6 |  | -30.3 |  | -20.7 | -21.2 | -20.7 | top, unvalued: set not in the sim |  |
| 12 | Frostguard (12797) | 0.0 |  | -23.4 |  | -23.4 | -23.4 | -23.4 | top |  |
| 13 | Greenhammer (279261) | 10.6 |  | -43.0 |  | -32.5 | -25.7 | -32.5 | top, guide |  |
| 14 | Dragon's Call (10847) | 0.0 | 13.2 | -40.5 |  | -27.3 | -27.3 | -27.3 | top |  |
| 15 | Mass of McGowan (13006) | 7.0 |  | -34.3 |  | -27.3 | -27.6 | -27.3 | top |  |
| 16 | Assassination Blade (13036) | 11.8 |  | -39.5 |  | -27.7 | -28.8 | -27.7 | top |  |
| 17 | Darkspear Skirmisher's Bludgeon (272091) | 3.4 |  | -32.5 |  | -29.0 | -29.2 | -29.0 | top |  |
| 18 | Rivenspike (13286) | 0.0 | -0.3 | -29.2 |  | -29.5 | -29.5 | -29.5 | top |  |
| 19 | Bloodrazor (809) | 6.2 | 5.2 | -42.0 |  | -30.6 | -30.8 | -30.6 | top |  |
| 20 | Ebon Hilt of Marduk (14576) | 0.0 | 5.6 | -36.2 |  | -30.6 | -30.6 | -30.6 | top |  |
| 21 | Bagh Nakh (250618) | 6.4 |  | -37.2 |  | -30.8 | -31.3 | -30.8 | top |  |
| 22 | Iceblade Hacker (13952) | 0.0 | 92.3 | -123.1 |  | -30.8 | -30.8 | -30.8 | top |  |
| 23 | Demonfork (12621) | 0.0 |  | -31.3 |  | -31.3 | -31.3 | -31.3 | unvalued: unmodelled chance on hit |  |
| 35 | Skullforge Reaver (13361) | 0.0 | 2.0 | -40.5 |  | -38.5 | -38.5 | -38.5 | guide |  |
| 60 | Felstriker (12590) | 0.0 | 27.7 | -80.6 |  | -52.9 | -52.9 | -52.9 | guide |  |
| 72 | Serenity (12781) | 0.0 |  | -61.4 |  | -61.4 | -61.4 | -61.4 | unvalued: unmodelled chance on hit |  |
| 90 | Mirah's Song (15806) | 10.7 |  | -78.6 |  | -67.8 | -68.5 | -67.8 | guide |  |
| 109 | Flurry Axe (871) | 0.0 | 27.3 | -105.1 |  | -77.8 | -77.8 | -77.8 | guide |  |
| 128 | Silent Fang (13953) | 0.0 |  | -87.2 |  | -87.2 | -87.2 | -87.2 | unvalued: unmodelled chance on hit |  |
| 138 | Jang'thraze the Protector (9380) | 0.0 |  | -92.2 |  | -92.2 | -92.2 | -92.2 | unvalued: unmodelled use, chance on hit |  |
| 139 | Jang'thraze the Protector (11086) | 0.0 |  | -92.2 |  | -92.2 | -92.2 | -92.2 | unvalued: unmodelled use, chance on hit |  |
| 141 | Hurd Smasher (13198) | 0.0 |  | -92.4 |  | -92.4 | -92.4 | -92.4 | unvalued: unmodelled chance on hit |  |
| 156 | Fist of the Damned (10804) | 0.0 |  | -97.2 |  | -97.2 | -97.2 | -97.2 | unvalued: unmodelled chance on hit |  |
| 173 | Fist of Stone (17733) | 0.0 |  | -103.4 |  | -103.4 | -103.4 | -103.4 | unvalued: unmodelled chance on hit |  |
| 174 | Fist of Stone (17943) | 0.0 |  | -103.4 |  | -103.4 | -103.4 | -103.4 | unvalued: unmodelled chance on hit |  |
| 189 | Enchanted Azsharite Felbane Dagger (10697) | 5.6 |  | -116.4 |  | -110.8 | -111.1 | -110.8 | unvalued: unmodelled use |  |
| 201 | Julie's Dagger (6660) | 0.0 |  | -123.4 |  | -123.4 | -123.4 | -123.4 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 590 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironwood Blade (279259) | 12.2 |  |  |  | 12.2 | 19.0 | 12.2 | top, current |  |
| 2 | Flurry Axe (871) | 0.0 | 31.3 | -16.6 |  | 14.7 | 14.7 | 14.7 | top, guide | yes |
| 3 | Greenhammer (279261) | 10.6 |  | -5.9 |  | 4.7 | 11.4 | 4.7 | top, guide |  |
| 4 | Frostbite (19103) | 10.5 |  | -4.1 |  | 6.4 | 5.9 | 6.4 | top |  |
| 5 | Thrash Blade (17705) | 0.0 | 19.0 | -14.2 |  | 4.7 | 4.7 | 4.7 | top |  |
| 6 | Felstriker (12590) | 0.0 | 15.2 | -10.6 |  | 4.7 | 4.7 | 4.7 | top, guide |  |
| 7 | Legionnaire's Sword (19550) | 9.1 |  | -5.5 |  | 3.6 | 3.2 | 3.6 | top |  |
| 8 | Assassination Blade (13036) | 11.8 |  | -9.5 |  | 2.3 | 1.2 | 2.3 | top |  |
| 9 | Dragon's Call (10847) | 0.0 | 10.5 | -8.4 |  | 2.2 | 2.2 | 2.2 | top |  |
| 10 | Cinderedge Crescent (280029) | 9.2 |  | -7.6 |  | 1.6 | 0.9 | 1.6 | top |  |
| 11 | Argent Avenger (13246) | 4.4 | 6.3 | -9.4 |  | 1.3 | 1.1 | 1.3 | top |  |
| 12 | Mirah's Song (15806) | 10.7 |  | -9.8 |  | 0.9 | 0.3 | 0.9 | top, guide |  |
| 13 | Talon of Tor'Rel (280012) | 5.0 |  | -4.2 |  | 0.8 | 0.5 | 0.8 | top |  |
| 14 | Crystal-Infused Cleaver (279908) | 9.0 |  | -8.4 |  | 0.7 | -0.0 | 0.7 | top |  |
| 15 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -9.2 | 7.8 | -1.4 | -1.4 | -1.4 | top, guide |  |
| 16 | Shadowblade (2163) | 9.1 | 3.1 | -20.4 |  | -8.2 | -1.4 | -8.2 | top |  |
| 17 | Holy War Sword of the Tiger (15221, suffix 690) | 9.5 |  | -11.2 |  | -1.7 | -2.2 | -1.7 | top |  |
| 18 | Bagh Nakh (250618) | 6.4 |  | -8.5 |  | -2.1 | -2.6 | -2.1 | top |  |
| 19 | Bone Slicing Hatchet (18737) | 6.4 |  | -8.8 |  | -2.3 | -2.9 | -2.3 | top |  |
| 20 | Demon's Claw of the Tiger (15240, suffix 690) | 9.5 |  | -12.1 |  | -2.6 | -3.2 | -2.6 | top |  |
| 21 | Bloody Claws of Attack (280068) | 7.3 |  | -10.1 |  | -2.8 | -3.4 | -2.8 | top |  |
| 42 | Skullforge Reaver (13361) | 0.0 | 1.5 | -8.4 |  | -6.9 | -6.9 | -6.9 | guide |  |
| 99 | Hurd Smasher (13198) | 0.0 |  | -17.1 |  | -17.1 | -17.1 | -17.1 | unvalued: unmodelled chance on hit |  |
| 103 | Serenity (12781) | 0.0 |  | -17.7 |  | -17.7 | -17.7 | -17.7 | unvalued: unmodelled chance on hit |  |
| 107 | Enchanted Azsharite Felbane Dagger (10697) | 5.6 |  | -23.7 |  | -18.1 | -18.3 | -18.1 | unvalued: unmodelled use |  |
| 108 | Jang'thraze the Protector (9380) | 0.0 |  | -18.2 |  | -18.2 | -18.2 | -18.2 | unvalued: unmodelled use, chance on hit |  |
| 118 | Fist of the Damned (10804) | 0.0 |  | -20.5 |  | -20.5 | -20.5 | -20.5 | unvalued: unmodelled chance on hit |  |
| 126 | Julie's Dagger (6660) | 0.0 |  | -22.4 |  | -22.4 | -22.4 | -22.4 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 7.9 |  |  |  | 7.9 | 14.9 | 7.9 | top, current | yes |
| 2 | Blackcrow (12651) | 7.4 |  |  |  | 7.4 | 13.7 | 7.4 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 7.7 |  |  |  | 7.7 | 11.0 | 7.7 | top, guide |  |
| 4 | Bloodseeker (19107) | 9.0 |  |  |  | 9.0 | 8.5 | 9.0 | top, guide |  |
| 5 | Precisely Calibrated Boomstick (2100) | 8.3 |  |  |  | 8.3 | 7.5 | 8.3 | top |  |
| 6 | Truesight Rifle (280083) | 7.3 |  |  |  | 7.3 | 6.7 | 7.3 | top |  |
| 7 | Archstrike Bow of the Tiger (15289, suffix 684) | 7.1 |  |  |  | 7.1 | 6.7 | 7.1 | top |  |
| 8 | Riphook (12653) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 9 | Hawkeye Bow of the Tiger (15296, suffix 683) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top |  |
| 10 | Flightblade Throwing Axe (13173) | 6.3 |  |  |  | 6.3 | 6.0 | 6.3 | top |  |
| 11 | Crystal Slugthrower (20722) | 6.2 |  |  |  | 6.2 | 6.0 | 6.2 | top |  |
| 12 | Guttbuster (13139) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | top |  |
| 13 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | top |  |
| 14 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | top |  |
| 15 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | top |  |
| 16 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | top |  |
| 17 | Vicious Throwing Stars (270106) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | top |  |
| 18 | Houndmaster's Bow (11628) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | top |  |
| 19 | Unsophisticated Hand Cannon (18460) | 5.6 |  |  |  | 5.6 | 5.3 | 5.6 | top |  |
| 20 | Harpy Needler of the Tiger (15291, suffix 680) | 5.5 |  |  |  | 5.5 | 5.1 | 5.5 | top |  |

