# Shortlist: hunter_bm

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `f4589e2636c0bc97a340`, in 16m0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit).

Final set: hit 7.6% (below 8% hit).

Weights per point (the six largest):

- current: Crit 9.4833, Hit 5.0769, Expertise 2.9918, Agility 0.7246, Intellect 0.3277, RangedAttackPower 0.2270
- below 8% hit: Crit 9.4987, Hit 9.3494, Expertise 3.5093, Agility 0.7088, Intellect 0.3287, RangedAttackPower 0.2229
- above 8% hit: Crit 9.5302, Expertise 2.9137, Hit 0.8553, Agility 0.7262, Intellect 0.3273, RangedAttackPower 0.2292

## head (32 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Dragonscale Helm (252605) | 37.2 |  |  |  | 37.2 | 36.9 | 37.2 | top, current | yes |
| 2 | Beastmaster's Cap (226887) | 26.3 |  |  | 2.0 | 28.3 | 32.2 | 24.1 | top, guide |  |
| 3 | Outlaw's Collar (279253) | 29.4 |  |  |  | 29.4 | 29.1 | 29.5 | top |  |
| 4 | Mask of the Unforgiven (13404) | 19.6 |  |  |  | 19.6 | 28.2 | 11.2 | top, guide |  |
| 5 | Backwood Helm (18421) | 26.8 |  |  |  | 26.8 | 26.5 | 26.8 | top, guide |  |
| 6 | Dinofrill Casque (280019) | 21.8 |  |  |  | 21.8 | 21.5 | 21.9 | top, guide |  |
| 7 | Beaststalker's Cap (16677) | 18.9 |  |  | 2.6 | 21.5 | 21.2 | 21.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Deathmaw's Guise (282049) | 21.1 |  |  |  | 21.1 | 20.8 | 21.1 | top |  |
| 9 | Adventurer's Bandana of Agility (10261, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 10 | Masterwork Circlet of Agility (10272, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 11 | Supreme Crown of Agility (15439, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top, guide |  |
| 12 | Triumphant Skullcap of Agility (15684, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top, guide |  |
| 13 | Crown of Tyranny (13359) | 19.8 |  |  |  | 19.8 | 19.6 | 20.0 | top |  |
| 14 | Mighty Helmet of Agility (10150, suffix 369) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top |  |
| 15 | Mercurial Circlet of Agility (10160, suffix 369) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top |  |
| 16 | Nightshade Helmet of Agility (10226, suffix 369) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top |  |
| 17 | Grand Crown of Agility (15193, suffix 369) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top |  |
| 18 | Magnificent Helmet of Agility (15670, suffix 369) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top |  |
| 19 | Eye of Rend (12587) | 17.4 |  |  |  | 17.4 | 19.5 | 15.3 | top |  |
| 20 | Ragefury Eyepatch (11735) | 19.2 |  |  |  | 19.2 | 19.2 | 19.3 | top |  |
| 21 | Helm of Narv (2245) | 18.8 |  |  |  | 18.8 | 18.4 | 18.9 | top |  |
| 22 | Engraved Helm of Agility (10235, suffix 368) | 18.8 |  |  |  | 18.8 | 18.4 | 18.9 | top |  |
| 28 | Shadowcraft Cap (16707) | 15.0 |  |  | 2.6 | 17.7 | 17.4 | 17.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Defias Enforcer's Mask (287019) | 10.9 |  |  |  | 10.9 | 11.3 | 10.9 | unvalued: set not in the sim |  |
| 77 | Wildheart Cowl (16720) | 7.3 |  |  | 2.6 | 9.9 | 10.0 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Crown (16686) | 9.8 |  |  | 0.1 | 9.9 | 9.9 | 9.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Savage Gladiator Helm (11729) | 9.0 |  |  |  | 9.0 | 8.8 | 9.0 | unvalued: set not in the sim |  |
| 91 | Devout Crown (16693) | 8.2 |  |  | 0.1 | 8.3 | 8.4 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Coif of Elements (16667) | 8.1 |  |  | 0.1 | 8.2 | 8.2 | 8.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Mask (16698) | 7.8 |  |  | 0.1 | 7.9 | 8.0 | 7.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 152 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 518 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mark of Fordring (15411) | 16.3 |  |  |  | 16.3 | 16.2 | 16.4 | top, guide |  |
| 2 | Pendant of Celerity (22340) | 12.3 |  |  |  | 12.3 | 16.4 | 8.1 | top, current | yes |
| 3 | Beads of Ogre Might (22150) | 11.4 |  |  |  | 11.4 | 15.6 | 7.2 | top, guide |  |
| 4 | Star of Mystaria (12103) | 9.1 |  |  |  | 9.1 | 14.6 | 3.6 | top, guide |  |
| 5 | Amulet of the Darkmoon (19491) | 14.2 |  |  |  | 14.2 | 13.9 | 14.2 | top, guide |  |
| 6 | Horn of Ve'han (275736) | 6.6 |  |  |  | 6.6 | 12.2 | 1.1 | top |  |
| 7 | Nacreous Shell Necklace (22403) | 7.7 |  |  |  | 7.7 | 12.0 | 3.5 | top |  |
| 8 | Tempest Talisman (18317) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 9 | Prismatic Pendant of Agility (12048, suffix 358) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | top, guide |  |
| 10 | Vermilion Necklace of Agility (12027, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 11 | Granite Necklace of Agility (12036, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 12 | Jungle Necklace of Agility (12046, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 13 | Evil Eye Pendant (18381) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 14 | Scout's Medallion (19534) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 15 | Maelstrom's Tendril (19619) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | top |  |
| 16 | Quicksilver Pendant of Agility (12026, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 17 | Obsidian Pendant of Agility (12035, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 18 | Swamp Pendant of Agility (12045, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 19 | Sentimental Locket (276740) | 5.4 |  |  |  | 5.4 | 9.6 | 1.1 | top |  |
| 20 | Emberfury Talisman (12929) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | top |  |
| 21 | Everstaring Abomination Eye (284097) | 5.2 |  |  |  | 5.2 | 9.5 | 1.0 | top |  |
| 22 | Selenium Chain of the Falcon (12025, suffix 440) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top |  |
| 23 | Marble Necklace of the Falcon (12034, suffix 440) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top |  |
| 24 | Fire Opal Necklace of Agility (11946, suffix 211) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 26 | Arctic Pendant of Agility (12044, suffix 173) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 27 | Scout's Medallion (19535) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 28 | Maelstrom's Tendril (19618) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 30 | Imperial Jewel (11933) | 8.4 |  |  |  | 8.4 | 8.3 | 8.5 | guide |  |
| 70 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.3 | unvalued: unmodelled use |  |

## shoulder (36 of 1254 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 29.0 |  |  |  | 29.0 | 28.6 | 29.1 | top |  |
| 2 | Darkspear Epaulets (272106) | 29.0 |  |  |  | 29.0 | 28.6 | 29.1 | top, current | yes |
| 3 | Defiler's Leather Shoulders (20194) | 20.9 |  |  | 3.1 | 24.1 | 23.6 | 24.2 | top |  |
| 4 | Defiler's Chain Pauldrons (20158) | 20.1 |  |  | 3.1 | 23.2 | 22.9 | 23.2 | top |  |
| 5 | Defiler's Lizardhide Shoulders (20175) | 20.5 |  |  | 0.0 | 20.5 | 20.2 | 20.6 | top |  |
| 6 | Truestrike Shoulders (12927) | 13.9 |  |  |  | 13.9 | 20.2 | 7.7 | top, guide |  |
| 7 | Shadowcraft Spaulders (16708) | 17.0 |  |  | 2.6 | 19.6 | 20.1 | 18.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Black Dragonscale Shoulders (15051) | 10.5 |  |  | 9.4 | 19.9 | 19.7 | 20.0 | top, guide |  |
| 9 | Hermit's Pauldron (275737) | 13.8 |  |  |  | 13.8 | 19.2 | 8.3 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top, guide |  |
| 11 | Bone Golem Shoulders (18686) | 17.7 |  |  |  | 17.7 | 17.4 | 17.7 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 17.3 |  |  |  | 17.3 | 16.9 | 17.3 | top, guide |  |
| 13 | Wyrmhide Spaulders (12082) | 10.8 |  |  |  | 10.8 | 17.1 | 4.5 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 16.7 |  |  |  | 16.7 | 16.3 | 16.7 | top, guide |  |
| 15 | Defiler's Mail Pauldrons (20203) | 13.5 |  |  | 3.1 | 16.6 | 16.5 | 16.6 | top |  |
| 16 | Soulstealer Mantle (13374) | 12.3 |  |  |  | 12.3 | 16.6 | 8.1 | top |  |
| 17 | Death's Clutch (14503) | 14.0 |  |  |  | 14.0 | 16.4 | 11.4 | top |  |
| 18 | Beastmaster's Mantle (226884) | 13.4 |  |  | 2.0 | 15.3 | 15.1 | 15.3 | top, guide |  |
| 19 | Mighty Spaulders of Agility (10153, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 20 | Mercurial Pauldrons of Agility (10163, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 21 | Adventurer's Shoulders of Agility (10263, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 22 | Masterwork Pauldrons of Agility (10274, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 23 | Supreme Shoulders of Agility (15441, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 24 | Magnificent Shoulders of Agility (15677, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 25 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 26 | Shroud of the Nathrezim (18720) | 14.9 |  |  |  | 14.9 | 15.0 | 14.9 | top |  |
| 38 | Beaststalker's Mantle (16679) | 10.4 |  |  | 2.6 | 13.1 | 12.9 | 13.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Defias Enforcer's Shoulderpads (276741) | 12.1 |  |  |  | 12.1 | 12.0 | 12.2 | unvalued: set not in the sim |  |
| 54 | Stormshroud Shoulders (15058) | 9.5 |  |  | 1.0 | 10.5 | 10.5 | 10.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 59 | Savage Gladiator Shoulders (277117) | 5.5 |  |  |  | 5.5 | 9.8 | 1.3 | unvalued: set not in the sim |  |
| 71 | Wildheart Spaulders (16718) | 6.1 |  |  | 2.6 | 8.7 | 8.8 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Mantle (16689) | 7.2 |  |  | 0.1 | 7.3 | 7.3 | 7.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Mantle (16695) | 7.1 |  |  | 0.1 | 7.2 | 7.2 | 7.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Pauldrons of Elements (16669) | 5.5 |  |  | 0.1 | 5.6 | 5.6 | 5.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mantle (16701) | 4.9 |  |  | 0.1 | 5.0 | 5.0 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (24 of 1101 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 12.5 |  |  |  | 12.5 | 16.6 | 8.3 | top, guide |  |
| 2 | Cape of the Black Baron (13340) | 16.1 |  |  |  | 16.1 | 15.8 | 16.2 | top, current | yes |
| 3 | Heliotrope Cloak (18496) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 4 | Deathguard's Cloak (20068) | 12.6 |  |  |  | 12.6 | 12.3 | 12.7 | top |  |
| 5 | Shifting Cloak (18511) | 12.3 |  |  |  | 12.3 | 12.0 | 12.3 | top, guide |  |
| 6 | Arcanoweave Cloak (272411) | 7.7 |  |  |  | 7.7 | 12.0 | 3.5 | top |  |
| 7 | Windserpent Scaled Cloak (284866) | 9.8 |  |  |  | 9.8 | 11.8 | 7.7 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | top, guide |  |
| 9 | Dark Phantom Cape (13122) | 11.0 |  |  |  | 11.0 | 10.8 | 11.0 | top, guide |  |
| 10 | Mighty Cloak of Agility (10148, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 11 | Mercurial Cloak of Agility (10159, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 12 | Master's Cloak of Agility (10249, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 13 | Adventurer's Cape of Agility (10258, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 14 | Masterwork Cape of Agility (10267, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 15 | Blisterbane Wrap (12552) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top, guide |  |
| 16 | Supreme Cape of Agility (15437, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top, guide |  |
| 17 | Triumphant Cloak of Agility (15681, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 18 | Blackveil Cape (11626) | 10.5 |  |  |  | 10.5 | 10.3 | 10.5 | top |  |
| 19 | High Councillor's Cloak of Agility (10138, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 20 | Elegant Cloak of Agility (10212, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 22 | Engraved Cape of Agility (10231, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 23 | Eternal Cloak of Agility (14331, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 24 | Grand Cloak of Agility (15190, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 48 | Horseman's Unyielding Shroud (284100) | 7.1 |  |  |  | 7.1 | 7.0 | 7.2 | unvalued: set not in the sim |  |

## chest (31 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 41.4 |  |  |  | 41.4 | 45.1 | 37.3 | top, current | yes |
| 2 | Beastmaster's Tunic (226886) | 31.9 |  |  | 2.0 | 33.8 | 33.5 | 33.9 | top, guide |  |
| 3 | Shadowcraft Tunic (16721) | 23.2 |  |  | 2.6 | 25.8 | 28.9 | 22.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Furbolg Rib Protector (280084) | 22.1 |  |  |  | 22.1 | 28.2 | 15.8 | top, guide |  |
| 5 | Ogre Forged Hauberk (18530) | 26.9 |  |  |  | 26.9 | 26.6 | 27.0 | top, guide |  |
| 6 | Onyxia Scale Breastplate (15141) | 25.9 |  |  |  | 25.9 | 25.7 | 25.9 | top |  |
| 7 | Savage Gladiator Chain (11726) | 25.0 |  |  |  | 25.0 | 24.8 | 25.1 | top, guide: set not in the sim |  |
| 8 | Atal'ai Breastplate of Agility (10784, suffix 368) | 24.6 |  |  |  | 24.6 | 24.1 | 24.7 | top, guide |  |
| 9 | Timbermaw Tunic (252484) | 23.8 |  |  |  | 23.8 | 23.5 | 23.9 | top |  |
| 10 | Black Dragonscale Breastplate (15050) | 13.2 |  |  | 9.4 | 22.6 | 22.3 | 22.7 | top, guide |  |
| 11 | Beaststalker's Tunic (16674) | 19.9 |  |  | 2.6 | 22.6 | 22.3 | 22.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Mighty Tunic of Agility (10151, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 13 | Mercurial Breastplate of Agility (10157, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 14 | Adventurer's Tunic of Agility (10264, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 15 | Masterwork Breastplate of Agility (10266, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 16 | Supreme Breastplate of Agility (15442, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 17 | Triumphant Chestpiece of Agility (15680, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 18 | Nightshade Tunic of Agility (10220, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 19 | Grand Breastplate of Agility (15195, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 21 | Impenetrable Breastplate of Agility (15660, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 22 | Magnificent Breastplate of Agility (15669, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 23 | Stormshroud Armor (15056) | 19.0 |  |  | 1.0 | 19.9 | 20.0 | 20.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Defias Enforcer's Chest (287020) | 16.5 |  |  |  | 16.5 | 16.1 | 16.5 | unvalued: set not in the sim |  |
| 70 | Wildheart Vest (16706) | 7.0 |  |  | 2.6 | 9.7 | 9.7 | 9.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Magister's Robes (16688) | 9.4 |  |  | 0.1 | 9.5 | 9.5 | 9.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Bloodmail Hauberk (14611) | 5.6 |  |  | 3.5 | 9.1 | 9.1 | 9.0 | set partner |  |
| 77 | Devout Robe (16690) | 8.2 |  |  | 0.1 | 8.3 | 8.4 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Robe (16700) | 7.5 |  |  | 0.1 | 7.6 | 7.6 | 7.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Vest of Elements (16666) | 6.8 |  |  | 0.1 | 6.9 | 6.9 | 6.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 211 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (26 of 1095 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beastmaster's Bindings (226885) | 14.0 |  |  | 2.0 | 16.0 | 15.7 | 16.0 | top, current | yes |
| 2 | Slashclaw Bracers (13211) | 10.4 |  |  |  | 10.4 | 14.5 | 6.1 | top, guide |  |
| 3 | Forest Stalker's Bracers (19587) | 14.2 |  |  |  | 14.2 | 13.9 | 14.2 | top |  |
| 4 | Bracers of the Eclipse (18375) | 13.6 |  |  |  | 13.6 | 13.3 | 13.6 | top, guide |  |
| 5 | Beaststalker's Bindings (16681) | 10.9 |  |  | 2.6 | 13.5 | 13.3 | 13.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Shadowcraft Bracers (16710) | 10.9 |  |  | 2.6 | 13.5 | 13.3 | 13.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Marksman Bands (18296) | 8.7 | 4.5 |  |  | 13.2 | 13.0 | 13.3 | top, guide |  |
| 8 | Satyrhide Armbands (270125) | 13.1 |  |  |  | 13.1 | 12.9 | 13.1 | top, guide |  |
| 9 | Windtalker's Wristguards (19582) | 12.8 |  |  |  | 12.8 | 12.6 | 12.9 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 11 | Windtalker's Wristguards (19583) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 12 | Deepfury Bracers (13120) | 11.0 |  |  |  | 11.0 | 10.8 | 11.1 | top |  |
| 13 | Mighty Armsplints of Agility (10147, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 14 | Mercurial Bracers of Agility (10156, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 15 | Nightshade Armguards of Agility (10223, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 16 | Adventurer's Bracers of Agility (10256, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 17 | Masterwork Bracers of Agility (10265, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 19 | Cinderhide Armsplints of Agility (11764, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 20 | Pyremail Wristguards of Agility (11765, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 22 | Magnificent Bracers of Agility (15668, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 49 | Wildheart Bracers (16714) | 5.1 |  |  | 2.6 | 7.7 | 7.8 | 7.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Bindings of Elements (16671) | 4.4 |  |  | 0.1 | 4.5 | 5.8 | 3.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Bindings (16683) | 4.7 |  |  | 0.1 | 4.8 | 4.8 | 4.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Bracers (16703) | 3.7 |  |  | 0.1 | 3.8 | 3.8 | 3.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Bracers (16697) | 2.9 |  |  | 0.1 | 3.0 | 3.0 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (31 of 1377 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Gauntlets (15063) | 16.9 |  |  | 5.1 | 21.9 | 21.8 | 22.1 | top, guide |  |
| 2 | Voone's Vice Grips (13963) | 14.1 |  |  |  | 14.1 | 20.4 | 7.8 | top, guide |  |
| 3 | Gauntlets of Accuracy (18349) | 16.3 |  |  |  | 16.3 | 20.3 | 12.0 | top, current |  |
| 4 | Raider Gloves (272099) | 20.0 |  |  |  | 20.0 | 19.6 | 20.0 | top, guide |  |
| 5 | Mourning Handguards (279257) | 19.8 |  |  |  | 19.8 | 19.5 | 19.8 | top | yes |
| 6 | Stormshroud Gloves (21278) | 14.6 |  |  | 1.0 | 15.5 | 19.8 | 11.4 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 7 | Gordok's Gloves (18368) | 19.3 |  |  |  | 19.3 | 19.2 | 19.3 | top |  |
| 8 | Raider Gloves (272100) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 9 | Bloodmail Gauntlets (14615) | 13.2 |  |  | 3.5 | 16.7 | 16.7 | 16.7 | top |  |
| 10 | Gauntlets of Deftness (22410) | 16.5 |  |  |  | 16.5 | 16.1 | 16.5 | top |  |
| 11 | Beaststalker's Gloves (16676) | 13.7 |  |  | 2.6 | 16.3 | 16.1 | 16.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Slaghide Gauntlets of the Falcon (13258, suffix 456) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | top |  |
| 13 | Beastmaster's Gauntlets (226883) | 13.4 |  |  | 2.0 | 15.4 | 15.2 | 15.4 | top, guide |  |
| 14 | Adventurer's Gloves of Agility (10260, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 15 | Masterwork Gauntlets of Agility (10268, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 16 | Supreme Gloves of Agility (15438, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 17 | Triumphant Gauntlets of Agility (15682, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 18 | Desertstalkers's Gauntlets (20713) | 14.9 |  |  |  | 14.9 | 14.6 | 14.9 | top |  |
| 19 | Brightspark Gloves (18387) | 14.7 |  |  |  | 14.7 | 14.8 | 14.8 | top |  |
| 20 | Mighty Gauntlets of Agility (10149, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 21 | Mercurial Gauntlets of Agility (10161, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 22 | Grand Gauntlets of Agility (15192, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 23 | Magnificent Gauntlets of Agility (15672, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 26 | Eternal Gloves of the Falcon (14333, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | top |  |
| 36 | Shadowcraft Gloves (16712) | 10.8 |  |  | 2.6 | 13.4 | 13.2 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Dreadmist Wraps (16705) | 8.4 |  |  | 0.1 | 8.4 | 12.8 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Gauntlets of Elements (16672) | 8.2 |  |  | 0.1 | 8.3 | 12.2 | 4.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Savage Gladiator Grips (11730) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | unvalued: set not in the sim |  |
| 91 | Wildheart Gloves (16717) | 3.5 |  |  | 2.6 | 6.1 | 6.1 | 6.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Gloves (16684) | 4.9 |  |  | 0.1 | 5.0 | 5.1 | 5.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 3.7 |  |  | 0.1 | 3.8 | 3.8 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 1267 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Marksman's Girdle (22232) | 20.4 |  |  |  | 20.4 | 24.4 | 16.2 | top, guide |  |
| 2 | Ranger's Belt (272397) | 22.0 |  |  |  | 22.0 | 21.6 | 22.0 | top, current | yes |
| 3 | Defiler's Chain Girdle (20150) | 18.4 |  |  | 3.1 | 21.6 | 21.4 | 21.7 | top, guide |  |
| 4 | Defiler's Leather Girdle (20190) | 18.4 |  |  | 3.1 | 21.6 | 21.4 | 21.7 | top |  |
| 5 | Warpwood Binding (18393) | 20.9 |  |  |  | 20.9 | 20.7 | 20.9 | top, guide |  |
| 6 | Defiler's Mail Girdle (20195) | 15.1 |  |  | 3.1 | 18.2 | 18.2 | 18.2 | top |  |
| 7 | Sash of the Grand Hunt (22207) | 12.8 | 4.7 |  |  | 17.5 | 17.3 | 17.5 | top |  |
| 8 | Beastmaster's Belt (226888) | 14.9 |  |  | 2.0 | 16.8 | 16.6 | 16.9 | top, guide |  |
| 9 | Belt of the Trickster (22325) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | top, guide |  |
| 10 | Bloodmail Belt (14614) | 12.1 |  |  | 3.5 | 15.6 | 15.4 | 15.6 | top |  |
| 11 | Clutch of Andros (13956) | 11.3 |  |  |  | 11.3 | 15.6 | 7.1 | top |  |
| 12 | Defiler's Lizardhide Girdle (20171) | 15.1 |  |  | 0.0 | 15.1 | 15.1 | 15.1 | top |  |
| 13 | Defiler's Chain Girdle (20151) | 14.8 |  |  |  | 14.8 | 14.7 | 14.9 | top |  |
| 14 | Defiler's Leather Girdle (20193) | 14.8 |  |  |  | 14.8 | 14.7 | 14.9 | top |  |
| 15 | Belt of the Archmage (18405) | 14.7 |  |  |  | 14.7 | 14.8 | 14.8 | top |  |
| 16 | Mercurial Girdle of Agility (10154, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 16 | Mercurial Girdle of the Falcon (10154, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | top |  |
| 17 | Adventurer's Belt of Agility (10259, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 17 | Adventurer's Belt of the Falcon (10259, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | top |  |
| 18 | Masterwork Girdle of Agility (10269, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 18 | Masterwork Girdle of the Falcon (10269, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | top |  |
| 19 | Foresight Girdle of Agility (13387, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 19 | Foresight Girdle of the Falcon (13387, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | top |  |
| 20 | Supreme Sash of Agility (15434, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 20 | Supreme Sash of the Falcon (15434, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | top |  |
| 21 | Triumphant Girdle of Agility (15683, suffix 362) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 27 | Beaststalker's Belt (16680) | 10.8 |  |  | 2.6 | 13.4 | 13.3 | 13.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Shadowcraft Belt (16713) | 10.8 |  |  | 2.6 | 13.4 | 13.2 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Wildheart Belt (16716) | 5.8 |  |  | 2.6 | 8.4 | 8.5 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Belt (16685) | 7.0 |  |  | 0.1 | 7.1 | 7.1 | 7.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Belt (16696) | 6.8 |  |  | 0.1 | 6.9 | 6.9 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Cord of Elements (16673) | 6.4 |  |  | 0.1 | 6.4 | 6.5 | 6.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Belt (16702) | 4.9 |  |  | 0.1 | 5.0 | 5.1 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (29 of 1545 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 39.9 |  |  |  | 39.9 | 43.7 | 35.8 | top, current | yes |
| 2 | Plaguehound Leggings (18736) | 26.8 |  |  |  | 26.8 | 30.6 | 22.6 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 29.8 |  |  |  | 29.8 | 29.3 | 29.9 | top |  |
| 4 | Devilsaur Leggings (15062) | 21.6 |  |  | 5.1 | 26.7 | 26.5 | 26.8 | top, guide |  |
| 5 | Beastmaster's Pants (226882) | 23.9 |  |  | 2.0 | 25.9 | 25.4 | 25.9 | top, guide |  |
| 6 | Beaststalker's Pants (16678) | 22.6 |  |  | 2.6 | 25.3 | 24.9 | 25.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Legguards of the Chromatic Defier (12903) | 25.1 |  |  |  | 25.1 | 24.6 | 25.2 | top, guide |  |
| 8 | Blademaster Leggings (12963) | 20.9 |  |  |  | 20.9 | 25.1 | 16.8 | top, guide |  |
| 9 | Leggings of Destruction (18524) | 23.9 |  |  |  | 23.9 | 23.7 | 24.0 | top |  |
| 10 | Black Dragonscale Leggings (15052) | 14.2 |  |  | 9.4 | 23.6 | 23.3 | 23.8 | top, guide |  |
| 11 | Defias Enforcer's Legguards (276746) | 19.6 |  |  |  | 19.6 | 23.5 | 15.4 | top, guide: set not in the sim |  |
| 12 | Shadowcraft Pants (16709) | 18.5 |  |  | 2.6 | 21.1 | 20.7 | 21.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Adventurer's Legguards of Agility (10262, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 14 | Masterwork Legplates of Agility (10273, suffix 371) | 21.0 |  |  |  | 21.0 | 20.6 | 21.1 | top |  |
| 15 | Mighty Leggings of Agility (10152, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 16 | Mercurial Legguards of Agility (10162, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 17 | Nightshade Leggings of Agility (10227, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 18 | Grand Legguards of Agility (15194, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 19 | Supreme Leggings of Agility (15440, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 20 | Magnificent Leggings of Agility (15676, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 21 | Triumphant Legplates of Agility (15685, suffix 370) | 20.3 |  |  |  | 20.3 | 19.8 | 20.3 | top |  |
| 22 | Stormshroud Pants (15057) | 19.0 |  |  | 1.0 | 19.9 | 20.0 | 20.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Bloodmail Legguards (14612) | 14.2 |  |  | 3.5 | 17.7 | 17.5 | 17.7 | set partner |  |
| 70 | Magister's Leggings (16687) | 10.0 |  |  | 0.1 | 10.1 | 14.0 | 6.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Savage Gladiator Leggings (11728) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | unvalued: set not in the sim |  |
| 93 | Wildheart Kilt (16719) | 5.4 |  |  | 2.6 | 8.0 | 8.1 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Kilt of Elements (16668) | 5.7 |  |  | 0.1 | 5.7 | 5.8 | 5.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Skirt (16694) | 5.5 |  |  | 0.1 | 5.6 | 5.6 | 5.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Dreadmist Leggings (16699) | 5.1 |  |  | 0.1 | 5.2 | 5.2 | 5.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (31 of 1287 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Windreaver Greaves (13967) | 20.9 |  |  |  | 20.9 | 24.8 | 16.7 | top, current | yes |
| 2 | Bloodmail Boots (14616) | 14.5 |  |  | 3.5 | 18.0 | 22.1 | 13.8 | top |  |
| 3 | Beastmaster's Treads (226881) | 19.7 |  |  | 2.0 | 21.7 | 21.3 | 21.7 | top, guide |  |
| 4 | Shadowcraft Boots (16711) | 16.7 |  |  | 2.6 | 19.4 | 20.3 | 18.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Beaststalker's Boots (16675) | 16.2 |  |  | 2.6 | 18.8 | 18.5 | 18.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Apprentice's Protective Treads (280078) | 17.5 |  |  |  | 17.5 | 17.3 | 17.5 | top, guide |  |
| 7 | Mongoose Boots (18506) | 16.7 |  |  |  | 16.7 | 16.3 | 16.7 | top, guide |  |
| 8 | Defiler's Chain Greaves (20154) | 13.5 |  |  | 3.1 | 16.6 | 16.4 | 16.6 | top |  |
| 9 | Defiler's Mail Greaves (20199) | 13.5 |  |  | 3.1 | 16.6 | 16.4 | 16.6 | top |  |
| 10 | Timmy's Galoshes (13402) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | top, guide |  |
| 11 | Defiler's Leather Boots (20186) | 12.9 |  |  | 3.1 | 16.0 | 15.8 | 16.1 | top |  |
| 12 | Scalegut Treaders (275618) | 15.8 |  |  |  | 15.8 | 15.5 | 15.9 | top |  |
| 13 | Fleetfoot Greaves (11627) | 15.7 |  |  |  | 15.7 | 15.4 | 15.8 | top |  |
| 14 | Swiftdart Battleboots (13284) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 15 | Swiftwalker Boots (12553) | 15.4 |  |  |  | 15.4 | 15.1 | 15.4 | top |  |
| 16 | Kayser's Boots of Precision (22231) | 11.0 |  |  |  | 11.0 | 15.3 | 6.7 | top |  |
| 17 | Mighty Boots of Agility (10146, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 18 | Mercurial Greaves of Agility (10155, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 19 | Adventurer's Boots of Agility (10257, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 20 | Masterwork Boots of Agility (10270, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 21 | Supreme Shoes of Agility (15435, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 22 | Triumphant Sabatons of Agility (15678, suffix 363) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 45 | Defiler's Lizardhide Boots (20167) | 12.6 |  |  | 0.0 | 12.7 | 12.5 | 12.7 | set partner |  |
| 66 | Savage Gladiator Greaves (11731) | 11.2 |  |  |  | 11.2 | 11.0 | 11.3 | unvalued: set not in the sim |  |
| 85 | Defias Enforcer's Prowlers (287021) | 7.4 |  |  |  | 7.4 | 7.2 | 7.5 | unvalued: set not in the sim |  |
| 87 | Boots of Elements (16670) | 6.9 |  |  | 0.1 | 7.0 | 6.9 | 7.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Wildheart Boots (16715) | 3.4 |  |  | 2.6 | 6.0 | 6.0 | 6.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Boots (16682) | 4.9 |  |  | 0.1 | 5.0 | 5.1 | 5.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 3.7 |  |  | 0.1 | 3.8 | 3.8 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Dreadmist Sandals (16704) | 2.5 |  |  | 0.1 | 2.6 | 2.6 | 2.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (28 of 798 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 18.2 |  |  |  | 18.2 | 22.5 | 14.1 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 15.2 |  |  |  | 15.2 | 19.3 | 11.0 | top, current | yes |
| 3 | Tarnished Elven Ring (18500) | 12.3 |  |  |  | 12.3 | 16.4 | 8.1 | top, guide |  |
| 4 | Blackstone Ring (17713) | 10.3 |  |  |  | 10.3 | 14.5 | 6.2 | top, guide |  |
| 5 | Channeler's Ring (272406) | 9.7 |  |  |  | 9.7 | 14.0 | 5.4 | top, guide |  |
| 6 | Eagle's Head Signet (260217) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top, guide |  |
| 7 | Ring of Demonic Guile (18314) | 8.6 |  |  |  | 8.6 | 12.9 | 4.3 | top, guide |  |
| 8 | Painweaver Band (13098) | 12.6 |  |  |  | 12.6 | 12.6 | 12.7 | top, guide |  |
| 9 | Amalgam's Band (22326) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 10 | Opal Ring of Agility (11980, suffix 358) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | top, guide |  |
| 10 | Opal Ring of the Falcon (11980, suffix 446) | 11.6 |  |  |  | 11.6 | 11.4 | 11.6 | top |  |
| 11 | Prismatic Band of Agility (12017, suffix 358) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | top, guide |  |
| 12 | Drakeclaw Band of Agility (10795, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 13 | Peridot Circle of Agility (11979, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 14 | Vermilion Band of Agility (11992, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 15 | Granite Ring of Agility (12005, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 16 | Jungle Ring of Agility (12016, suffix 267) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 17 | Innervating Band (18701) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 18 | Venomvessel Ring (280015) | 5.8 |  |  |  | 5.8 | 10.5 | 1.1 | top, guide |  |
| 19 | Highfeather Bangle (275831) | 10.3 |  |  |  | 10.3 | 10.1 | 10.4 | top |  |
| 20 | Don Rodrigo's Band (21563) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | top |  |
| 21 | Jasper Link of Agility (11978, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 22 | Quicksilver Ring of Agility (11991, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 23 | Obsidian Band of Agility (12004, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 24 | Swamp Ring of Agility (12015, suffix 212) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 25 | Band of Rumination (18103) | 9.8 |  |  |  | 9.8 | 9.9 | 9.8 | top |  |
| 49 | Signet of the Soulless Rider (284102) | 3.3 |  |  |  | 3.3 | 5.4 | 1.2 | unvalued: set not in the sim |  |
| 110 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.5 | 8.5 |  |  | 18.0 | 18.0 | 18.1 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | top, current | yes |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 14.8 |  |  | 14.8 | 14.8 | 14.8 | top, guide |  |
| 4 | Rune of the Guard Captain (19120) | 7.2 |  |  |  | 7.2 | 10.2 | 4.3 | top |  |
| 5 | Smolderweb's Eye (13213) | 5.1 |  |  |  | 5.1 | 9.3 | 0.9 | top, guide |  |
| 6 | Behemoth Bones (280065) | 9.0 |  |  |  | 9.0 | 8.8 | 9.0 | top, guide |  |
| 7 | Flamebreak Talisman (280071) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top, guide |  |
| 8 | Counterattack Lodestone (18537) | 7.9 |  |  |  | 7.9 | 7.8 | 8.0 | top, guide |  |
| 9 | Royal Seal of Eldre'Thalas (18473) | 7.2 |  |  |  | 7.2 | 7.1 | 7.3 | top, guide |  |
| 10 | Barov Peasant Caller (14022) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 12 | Thaelemaches' Talisman (276337) | 4.7 |  |  |  | 4.7 | 4.7 | 4.8 | top |  |
| 13 | Jewel of the Guard Captain (270225) | 4.7 |  |  |  | 4.7 | 4.7 | 4.8 | top |  |
| 14 | Everlook Pathcarver (274759) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | top |  |
| 15 | Cannonball Runner (13382) | 2.5 |  |  |  | 2.5 | 4.7 | 0.4 | top, unvalued: unmodelled use |  |
| 16 | Scalding Flamehoof (280074) | 4.5 |  |  |  | 4.5 | 4.4 | 4.5 | top |  |
| 17 | Adaptive Combat Assistant (272437) | 3.3 | 0.5 |  |  | 3.8 | 4.4 | 3.7 | top |  |
| 18 | Winds of Tanaris (286556) | 4.2 |  |  |  | 4.2 | 4.1 | 4.3 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 20 | Hand of Justice (11815) | 3.2 | 0.8 |  |  | 4.0 | 3.9 | 4.0 | top |  |
| 21 | Bolt's Charged Eyeball (280032) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top |  |
| 22 | Golden Banana (270226) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 32 | Ankh of Life (1713) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Infernal Lasso (219345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (56 of 1268 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beastslayer's Trident (279910) | 27.0 |  | -1.2 |  | 25.8 | 32.2 | 19.0 | top, top two-hand, guide | yes |
| 2 | Flameslash Crescent (280056) | 20.5 |  | -1.9 |  | 18.5 | 25.0 | 12.3 | top, top two-hand |  |
| 3 | Barbarous Blade (18520) | 22.7 |  | -1.2 |  | 21.4 | 21.2 | 21.6 | top, top two-hand, guide |  |
| 4 | Treant's Bane (18538) | 19.4 | 1.7 |  |  | 21.0 | 21.1 | 21.1 | top, top two-hand, current |  |
| 5 | Peacemaker (18725) | 24.2 |  | -3.3 |  | 20.9 | 20.6 | 21.1 | top, top two-hand, guide |  |
| 6 | Bear Poking Stick (274419) | 24.5 |  | -5.2 |  | 19.3 | 18.8 | 19.4 | top, top two-hand, guide |  |
| 7 | Huntsman's Harpoon (22314) | 21.7 |  | -2.4 |  | 19.3 | 18.9 | 19.4 | top, top two-hand, guide |  |
| 8 | Dreadforge Retaliator (11931) | 20.5 |  | -2.3 |  | 18.2 | 18.0 | 18.4 | top, top two-hand |  |
| 9 | Arcanite Reaper (12784) | 16.3 |  | 1.6 |  | 17.9 | 17.6 | 18.1 | top, top two-hand, guide |  |
| 10 | Warmonger (13052) | 15.3 |  | -12.5 |  | 2.9 | 15.7 | -9.8 | top, top two-hand |  |
| 11 | Ice Barbed Spear (19106) | 15.7 |  | -1.0 |  | 14.8 | 14.4 | 14.8 | top, top two-hand |  |
| 12 | Tuskblade Halberd (280059) | 16.1 |  | -2.8 |  | 13.3 | 14.1 | 13.2 | top |  |
| 13 | Thorium Poleaxe (250615) | 18.6 |  | -4.9 |  | 13.8 | 13.3 | 13.8 | top, top two-hand |  |
| 14 | Brain Hacker (1263) | 9.5 | 2.5 | 1.6 |  | 13.6 | 13.6 | 13.7 | top |  |
| 15 | Pylon Poker (287046) | 6.4 |  | 2.8 |  | 9.2 | 13.5 | 5.0 | top |  |
| 16 | Divine Warblade of Agility (15258, suffix 371) | 21.0 |  | -7.9 |  | 13.1 | 12.7 | 13.2 | top |  |
| 17 | Death Striker of Agility (15273, suffix 370) | 20.3 |  | -7.2 |  | 13.1 | 12.7 | 13.2 | top |  |
| 18 | Ironbark Staff (20220) | 23.9 |  | -11.1 |  | 12.8 | 12.8 | 12.9 | top |  |
| 19 | Massacre Sword of Agility (15256, suffix 368) | 18.8 |  | -6.1 |  | 12.8 | 12.4 | 12.8 | top |  |
| 20 | Frenzied Striker (13056) | 10.2 |  | -6.8 |  | 3.4 | 11.9 | -5.1 | top |  |
| 21 | Ta'Kierthan Songblade (16039) | 14.2 |  | -4.1 |  | 10.1 | 9.8 | 10.1 | top |  |
| 22 | Colossal Great Axe of Agility (15271, suffix 367) | 18.1 |  | -8.2 |  | 9.9 | 9.5 | 9.9 | top |  |
| 23 | Magus Long Staff of Agility (15276, suffix 367) | 18.1 |  | -8.7 |  | 9.4 | 9.0 | 9.4 | top |  |
| 48 | Dal'Rend's Sacred Charge (12940) | 9.6 |  | -13.6 | 6.6 | 2.6 | 2.6 | 2.6 | top one-hand |  |
| 54 | Enchanted Azsharite Felbane Staff (10698) | 10.5 |  | -8.9 |  | 1.6 | 1.4 | 1.7 | unvalued: unmodelled use |  |
| 70 | Darkspear (12802) | 0.0 |  | -3.4 |  | -3.4 | -3.4 | -3.4 | unvalued: unmodelled chance on hit |  |
| 74 | Krol Blade (2244) | 9.8 |  | -14.1 |  | -4.3 | -4.3 | -4.3 | top one-hand |  |
| 77 | Ironwood Blade (279259) | 5.4 |  | -14.9 |  | -9.5 | -5.2 | -13.7 | top one-hand |  |
| 85 | Teebu's Blazing Longsword (1728) | 0.0 | 1.3 | -8.0 |  | -6.6 | -6.6 | -6.6 | top one-hand |  |
| 87 | Bagh Nakh (250618) | 9.4 |  | -16.3 |  | -6.9 | -7.1 | -6.9 | top one-hand, guide |  |
| 91 | Stoneslayer (9418) | 0.0 |  | -7.1 |  | -7.1 | -7.1 | -7.1 | unvalued: unmodelled chance on hit |  |
| 94 | Truesilver Champion (7960) | 0.0 |  | -8.4 |  | -8.4 | -8.4 | -8.4 | unvalued: unmodelled chance on hit |  |
| 95 | Smoldering Claw (12243) | 0.0 |  | -8.6 |  | -8.6 | -8.6 | -8.6 | unvalued: unmodelled chance on hit |  |
| 96 | Blight (7959) | 0.0 |  | -8.7 |  | -8.7 | -8.7 | -8.7 | unvalued: unmodelled chance on hit |  |
| 103 | Assassination Blade (13036) | 9.6 |  | -19.7 |  | -10.1 | -10.1 | -10.1 | top one-hand |  |
| 105 | Sprinter's Sword (18410) | 0.0 |  | -10.9 |  | -10.9 | -10.9 | -10.9 | unvalued: unmodelled chance on hit |  |
| 106 | Bleakwood Hew (12769) | 0.4 |  | -11.6 |  | -11.1 | -11.1 | -11.1 | unvalued: unmodelled chance on hit |  |
| 107 | Ribsplitter of Agility (12527, suffix 172) | 10.6 |  | -21.8 |  | -11.2 | -11.4 | -11.2 | top one-hand, guide |  |
| 108 | Spire of the Stoneshaper (12532) | 5.6 |  | -17.0 |  | -11.5 | -11.5 | -11.5 | unvalued: unmodelled use |  |
| 111 | Sword of Zeal (6622) | 0.0 | 1.5 | -13.5 |  | -12.0 | -12.0 | -12.0 | top one-hand |  |
| 112 | Dark Iron Sunderer (11607) | 0.0 |  | -12.2 |  | -12.2 | -12.2 | -12.2 | unvalued: unmodelled chance on hit |  |
| 113 | Bloody Claws of Attack (280068) | 6.8 |  | -19.1 |  | -12.3 | -12.3 | -12.2 | top one-hand |  |
| 115 | Dragon's Call (10847) | 0.0 | 8.8 | -21.3 |  | -12.4 | -12.4 | -12.4 | top one-hand |  |
| 117 | Bloodrazor (809) | 5.3 | 1.6 | -20.1 |  | -13.2 | -13.3 | -13.2 | top one-hand |  |
| 120 | Blade of Senseless Slaughter (284101) | 3.3 |  | -17.0 |  | -13.6 | -13.7 | -13.6 | unvalued: set not in the sim |  |
| 131 | Demonfork (12621) | 0.0 |  | -15.8 |  | -15.8 | -15.8 | -15.8 | unvalued: unmodelled chance on hit |  |
| 165 | Shadowblade (2163) | 8.7 | 0.8 | -37.7 |  | -28.2 | -24.0 | -32.4 | guide |  |
| 171 | Heartseeker (12783) | 12.4 |  | -37.4 |  | -25.0 | -25.1 | -25.0 | guide |  |
| 194 | Tooth of the Matriarch (280021) | 12.0 |  | -42.5 |  | -30.5 | -30.6 | -30.4 | guide |  |
| 208 | King Mosh's Tooth (286613) | 11.4 |  | -45.7 |  | -34.3 | -34.5 | -34.2 | guide |  |
| 234 | Hurd Smasher (13198) | 0.0 |  | -40.8 |  | -40.8 | -40.8 | -40.8 | unvalued: unmodelled chance on hit |  |
| 245 | Jang'thraze the Protector (9380) | 0.0 |  | -42.7 |  | -42.7 | -42.7 | -42.7 | unvalued: unmodelled use, chance on hit |  |
| 246 | Jang'thraze the Protector (11086) | 0.0 |  | -42.7 |  | -42.7 | -42.7 | -42.7 | unvalued: unmodelled use, chance on hit |  |
| 256 | Silent Fang (13953) | 0.0 |  | -45.1 |  | -45.1 | -45.1 | -45.1 | unvalued: unmodelled chance on hit |  |
| 266 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  | -51.4 |  | -46.6 | -46.7 | -46.6 | unvalued: unmodelled use |  |
| 285 | Julie's Dagger (6660) | 0.0 |  | -55.5 |  | -55.5 | -55.5 | -55.5 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowblade (2163) | 8.7 |  |  |  | 8.7 | 12.9 | 4.5 | top, guide |  |
| 2 | Heartseeker (12783) | 12.4 |  |  |  | 12.4 | 12.3 | 12.4 | top, guide |  |
| 3 | Tooth of the Matriarch (280021) | 12.0 |  |  |  | 12.0 | 11.8 | 12.0 | top, guide |  |
| 4 | King Mosh's Tooth (286613) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top, guide |  |
| 5 | Ironwood Blade (279259) | 5.4 |  |  |  | 5.4 | 9.7 | 1.2 | top |  |
| 6 | Assassination Blade (13036) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 7 | Dawn's Edge (12774) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | top |  |
| 8 | Bone Slicing Hatchet (18737) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 9 | Scout's Blade (19542) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 10 | Bagh Nakh (250618) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top, guide |  |
| 11 | Grove Subjugator's Blade (287034) | 9.2 |  |  |  | 9.2 | 9.2 | 9.3 | top |  |
| 12 | Kanai's Knife (274383) | 9.2 |  |  |  | 9.2 | 9.0 | 9.2 | top |  |
| 13 | Tunnelweb Pincer (280085) | 9.1 |  |  |  | 9.1 | 9.0 | 9.2 | top |  |
| 14 | Lefty's Brass Knuckle (22317) | 9.0 |  |  |  | 9.0 | 8.8 | 9.0 | top |  |
| 15 | Holy War Sword of Agility (15221, suffix 173) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 16 | Felstone Reaver of Agility (15239, suffix 173) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 17 | Demon's Claw of Agility (15240, suffix 173) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 18 | Demon Blade of Agility (15246, suffix 173) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 19 | Bloodstrike Dagger of Agility (15247, suffix 173) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 20 | Bold Dirk (250616) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top |  |
| 21 | Cinderedge Crescent (280029) | 8.4 |  |  |  | 8.4 | 8.4 | 8.5 | top |  |
| 22 | Fiendish Machete (18310) | 8.4 |  |  |  | 8.4 | 8.2 | 8.4 | top |  |
| 36 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | set partner |  |
| 50 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  |  |  | 4.7 | 4.7 | 4.8 | unvalued: unmodelled use |  |
| 86 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 89 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 99 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (22 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodseeker (19107) | 5.4 |  |  |  | 5.4 | 5.3 | 5.4 | top, current | yes |
| 2 | Carapace Spine Crossbow (18738) | 3.6 |  | -1.9 |  | 1.7 | 1.6 | 1.7 | top |  |
| 3 | Blackcrow (12651) | 6.7 |  | -13.1 |  | -6.4 | -2.6 | -10.1 | top |  |
| 4 | Deep Jungle Rifle (280020) | 6.2 |  | -13.4 |  | -7.2 | -5.1 | -9.3 | top, guide |  |
| 5 | Heartseeking Crossbow (13040) | 6.5 | 4.2 | -21.9 |  | -11.2 | -11.3 | -11.2 | top |  |
| 6 | Dwarven Hand Cannon (2099) | 0.0 | 9.9 | -23.2 |  | -13.3 | -13.3 | -13.3 | top, guide |  |
| 7 | Hyper Deluxe Sniper Rifle Mk XVII (279273) | 4.9 |  | -20.5 |  | -15.6 | -15.7 | -15.6 | top |  |
| 8 | Crystal Slugthrower (20722) | 5.3 |  | -23.5 |  | -18.2 | -18.3 | -18.1 | top |  |
| 9 | Flawless Arcanite Rifle (16007) | 2.3 |  | -21.0 |  | -18.8 | -18.8 | -18.7 | top |  |
| 10 | Ancient Bone Bow (18680) | 8.0 |  | -27.2 |  | -19.3 | -19.4 | -19.3 | top, guide |  |
| 11 | Eaglehorn Long Bow (13023) | 7.2 |  | -27.6 |  | -20.4 | -20.6 | -20.4 | top, guide |  |
| 12 | Satyr's Bow (18323) | 6.1 |  | -31.0 |  | -24.8 | -20.6 | -29.0 | top, guide |  |
| 13 | Stoneshatter (18388) | 0.0 | 4.3 | -25.0 |  | -20.7 | -20.7 | -20.7 | top, guide |  |
| 14 | Xorothian Firestick (18755) | 2.9 | 2.2 | -26.5 |  | -21.4 | -21.5 | -21.4 | top |  |
| 15 | Willey's Portable Howitzer (13380) | 2.6 |  | -26.0 |  | -23.4 | -23.4 | -23.3 | top |  |
| 16 | Hawkeye Bow of Agility (15296, suffix 168) | 6.5 |  | -30.3 |  | -23.8 | -23.9 | -23.7 | top, guide |  |
| 17 | Truesight Rifle (280083) | 6.8 |  | -30.8 |  | -23.9 | -24.0 | -23.9 | top |  |
| 18 | Precisely Calibrated Boomstick (2100) | 9.8 |  | -35.0 |  | -25.2 | -25.3 | -25.2 | top |  |
| 19 | Escape Plan (287026) | 8.0 |  | -33.3 |  | -25.3 | -25.5 | -25.3 | top |  |
| 20 | Hurricane (2824) | 0.0 | 4.3 | -30.2 |  | -25.9 | -25.9 | -25.9 | top |  |
| 21 | Deadwood Boomstick (275296) | 2.1 |  | -28.7 |  | -26.6 | -26.7 | -26.6 | top |  |
| 28 | Riphook (12653) | 5.8 |  | -34.5 |  | -28.7 | -28.8 | -28.6 | guide |  |

