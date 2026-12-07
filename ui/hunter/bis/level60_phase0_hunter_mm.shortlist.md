# Shortlist: hunter_mm

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `bcc5182bd99706d26546`, in 3m49s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Crit 9.6335, Hit 3.8642, Agility 0.7529, SpellPenetration 0.3082, Intellect 0.2943, Expertise 0.2745
- below 8% hit: Crit 9.4801, Hit 9.0798, Expertise 1.5409, Agility 0.7456, SpellPenetration 0.3011, Intellect 0.2887
- above 8% hit: Crit 9.7478, Expertise 1.7992, Agility 0.7618, SpellPenetration 0.3086, Intellect 0.2937, RangedAttackPower 0.2599

## head (31 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Dragonscale Helm (252605) | 36.6 |  |  |  | 36.6 | 36.1 | 36.9 | top, guide |  |
| 2 | Beastmaster's Cap (226887) | 25.3 |  |  | 1.8 | 27.1 | 32.0 | 23.4 | top, current | yes |
| 3 | Outlaw's Collar (279253) | 30.3 |  |  |  | 30.3 | 29.9 | 30.6 | top |  |
| 4 | Mask of the Unforgiven (13404) | 17.4 |  |  |  | 17.4 | 27.6 | 9.7 | top, guide |  |
| 5 | Backwood Helm (18421) | 26.9 |  |  |  | 26.9 | 26.5 | 27.2 | top, guide |  |
| 6 | Dinofrill Casque (280019) | 22.4 |  |  |  | 22.4 | 22.2 | 22.7 | top, guide |  |
| 7 | Deathmaw's Guise (282049) | 21.7 |  |  |  | 21.7 | 21.4 | 21.9 | top |  |
| 8 | Beaststalker's Cap (16677) | 18.9 |  |  | 2.6 | 21.5 | 21.2 | 21.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Adventurer's Bandana of Agility (10261, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 10 | Masterwork Circlet of Agility (10272, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 11 | Supreme Crown of Agility (15439, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top, guide |  |
| 12 | Triumphant Skullcap of Agility (15684, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top, guide |  |
| 13 | Mighty Helmet of Agility (10150, suffix 369) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top |  |
| 14 | Mercurial Circlet of Agility (10160, suffix 369) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top |  |
| 15 | Nightshade Helmet of Agility (10226, suffix 369) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top |  |
| 16 | Grand Crown of Agility (15193, suffix 369) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top |  |
| 17 | Magnificent Helmet of Agility (15670, suffix 369) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top |  |
| 18 | Crown of Tyranny (13359) | 20.0 |  |  |  | 20.0 | 19.6 | 20.1 | top |  |
| 19 | Engraved Helm of Agility (10235, suffix 368) | 19.6 |  |  |  | 19.6 | 19.4 | 19.8 | top |  |
| 20 | Peerless Headband of Agility (15430, suffix 368) | 19.6 |  |  |  | 19.6 | 19.4 | 19.8 | top |  |
| 21 | Impenetrable Helmet of Agility (15664, suffix 368) | 19.6 |  |  |  | 19.6 | 19.4 | 19.8 | top |  |
| 33 | Shadowcraft Cap (16707) | 15.1 |  |  | 2.6 | 17.6 | 17.5 | 17.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Defias Enforcer's Mask (287019) | 8.0 |  |  |  | 8.0 | 9.1 | 9.6 | unvalued: set not in the sim |  |
| 82 | Savage Gladiator Helm (11729) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | unvalued: set not in the sim |  |
| 85 | Magister's Crown (16686) | 8.8 |  |  | 0.0 | 8.8 | 8.7 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Wildheart Cowl (16720) | 5.9 |  |  | 2.6 | 8.5 | 8.3 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Coif of Elements (16667) | 6.8 |  |  | 0.0 | 6.8 | 6.7 | 6.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Dreadmist Mask (16698) | 6.8 |  |  | 0.0 | 6.8 | 6.7 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 142 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 518 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pendant of Celerity (22340) | 11.4 |  |  |  | 11.4 | 16.5 | 7.6 | top, current | yes |
| 2 | Mark of Fordring (15411) | 16.3 |  |  |  | 16.3 | 16.1 | 16.5 | top, guide |  |
| 3 | Beads of Ogre Might (22150) | 10.1 |  |  |  | 10.1 | 15.2 | 6.2 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 14.3 |  |  |  | 14.3 | 14.2 | 14.5 | top, guide |  |
| 5 | Star of Mystaria (12103) | 7.1 |  |  |  | 7.1 | 13.8 | 2.1 | top, guide |  |
| 6 | Prismatic Pendant of Agility (12048, suffix 358) | 12.0 |  |  |  | 12.0 | 11.9 | 12.2 | top, guide |  |
| 7 | Horn of Ve'han (275736) | 5.0 |  |  |  | 5.0 | 11.8 | 0.0 | top |  |
| 8 | Tempest Talisman (18317) | 11.4 |  |  |  | 11.4 | 11.2 | 11.5 | top |  |
| 9 | Vermilion Necklace of Agility (12027, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 10 | Granite Necklace of Agility (12036, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 11 | Jungle Necklace of Agility (12046, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 12 | Evil Eye Pendant (18381) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 13 | Scout's Medallion (19534) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 6.2 |  |  |  | 6.2 | 11.4 | 2.3 | top |  |
| 15 | Maelstrom's Tendril (19619) | 10.8 |  |  |  | 10.8 | 10.7 | 10.9 | top |  |
| 16 | Quicksilver Pendant of Agility (12026, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 17 | Obsidian Pendant of Agility (12035, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 18 | Swamp Pendant of Agility (12045, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 19 | Fire Opal Necklace of Agility (11946, suffix 211) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 20 | Selenium Chain of Agility (12025, suffix 211) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 21 | Marble Necklace of Agility (12034, suffix 211) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 22 | Emberfury Talisman (12929) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | top |  |
| 24 | Arctic Pendant of Agility (12044, suffix 173) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 25 | Scout's Medallion (19535) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 26 | Maelstrom's Tendril (19618) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 92 | Lei of Lilies (1315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## shoulder (35 of 1254 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 30.0 |  |  |  | 30.0 | 29.6 | 30.3 | top |  |
| 2 | Darkspear Epaulets (272106) | 30.0 |  |  |  | 30.0 | 29.6 | 30.3 | top, current | yes |
| 3 | Defiler's Leather Shoulders (20194) | 21.3 |  |  | 3.1 | 24.4 | 24.2 | 24.7 | top |  |
| 4 | Defiler's Chain Pauldrons (20158) | 20.1 |  |  | 3.1 | 23.2 | 23.0 | 23.4 | top |  |
| 5 | Shadowcraft Spaulders (16708) | 17.3 |  |  | 2.6 | 19.9 | 20.8 | 19.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Defiler's Lizardhide Shoulders (20175) | 20.3 |  |  | 0.0 | 20.3 | 20.0 | 20.5 | top |  |
| 7 | Truestrike Shoulders (12927) | 12.0 |  |  |  | 12.0 | 19.7 | 6.2 | top, guide |  |
| 8 | Black Dragonscale Shoulders (15051) | 10.3 |  |  | 9.0 | 19.3 | 19.1 | 19.4 | top |  |
| 9 | Stratholme Militia Shoulderguard (18742) | 18.3 |  |  |  | 18.3 | 18.1 | 18.5 | top, guide |  |
| 10 | Hermit's Pauldron (275737) | 11.7 |  |  |  | 11.7 | 18.4 | 6.8 | top |  |
| 11 | Bone Golem Shoulders (18686) | 17.8 |  |  |  | 17.8 | 17.6 | 18.0 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 17.7 |  |  |  | 17.7 | 17.6 | 17.9 | top, guide |  |
| 13 | Wyrmtongue Shoulders (13358) | 17.3 |  |  |  | 17.3 | 17.1 | 17.5 | top, guide |  |
| 14 | Wyrmhide Spaulders (12082) | 8.9 |  |  |  | 8.9 | 16.7 | 3.1 | top |  |
| 15 | Mighty Spaulders of Agility (10153, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 16 | Mercurial Pauldrons of Agility (10163, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 17 | Adventurer's Shoulders of Agility (10263, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 18 | Masterwork Pauldrons of Agility (10274, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 19 | Supreme Shoulders of Agility (15441, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 20 | Magnificent Shoulders of Agility (15677, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 21 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 22 | Death's Clutch (14503) | 12.8 |  |  |  | 12.8 | 15.8 | 10.6 | top |  |
| 23 | Defiler's Mail Pauldrons (20203) | 12.6 |  |  | 3.1 | 15.7 | 15.5 | 15.8 | top |  |
| 27 | Atal'ai Spaulders of Agility (10783, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 31 | Beastmaster's Mantle (226884) | 13.3 |  |  | 1.8 | 15.1 | 14.9 | 15.2 | top, guide |  |
| 38 | Beaststalker's Mantle (16679) | 10.3 |  |  | 2.6 | 12.9 | 12.8 | 13.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Defias Enforcer's Shoulderpads (276741) | 12.0 |  |  |  | 12.0 | 11.8 | 12.2 | unvalued: set not in the sim |  |
| 58 | Stormshroud Shoulders (15058) | 9.6 |  |  | 0.9 | 10.5 | 10.4 | 10.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 67 | Savage Gladiator Shoulders (277117) | 3.9 |  |  |  | 3.9 | 9.1 | 0.0 | unvalued: set not in the sim |  |
| 78 | Wildheart Spaulders (16718) | 5.3 |  |  | 2.6 | 7.9 | 7.8 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Mantle (16689) | 6.5 |  |  | 0.0 | 6.5 | 6.4 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Mantle (16695) | 6.2 |  |  | 0.0 | 6.2 | 6.1 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Pauldrons of Elements (16669) | 5.0 |  |  | 0.0 | 5.0 | 4.9 | 5.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Mantle (16701) | 4.4 |  |  | 0.0 | 4.4 | 4.3 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (24 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cape of the Black Baron (13340) | 16.5 |  |  |  | 16.5 | 16.2 | 16.6 | top, current | yes |
| 2 | Howler's Furs (272414) | 11.1 |  |  |  | 11.1 | 16.2 | 7.3 | top, guide |  |
| 3 | Shifting Cloak (18511) | 12.8 |  |  |  | 12.8 | 12.7 | 13.0 | top, guide |  |
| 4 | Heliotrope Cloak (18496) | 12.6 |  |  |  | 12.6 | 12.4 | 12.7 | top, guide |  |
| 5 | Deathguard's Cloak (20068) | 12.5 |  |  |  | 12.5 | 12.3 | 12.6 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 12.0 |  |  |  | 12.0 | 11.9 | 12.2 | top, guide |  |
| 7 | Windserpent Scaled Cloak (284866) | 9.5 |  |  |  | 9.5 | 12.0 | 7.6 | top |  |
| 8 | Mighty Cloak of Agility (10148, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 9 | Mercurial Cloak of Agility (10159, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 10 | Master's Cloak of Agility (10249, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 11 | Adventurer's Cape of Agility (10258, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 12 | Masterwork Cape of Agility (10267, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 13 | Blisterbane Wrap (12552) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 14 | Supreme Cape of Agility (15437, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top, guide |  |
| 15 | Triumphant Cloak of Agility (15681, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 16 | Dark Phantom Cape (13122) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top, guide |  |
| 17 | Arcanoweave Cloak (272411) | 6.2 |  |  |  | 6.2 | 11.4 | 2.3 | top |  |
| 18 | High Councillor's Cloak of Agility (10138, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 19 | Elegant Cloak of Agility (10212, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 21 | Engraved Cape of Agility (10231, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 22 | Eternal Cloak of Agility (14331, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 23 | Grand Cloak of Agility (15190, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 24 | Magnificent Cloak of Agility (15671, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 47 | Horseman's Unyielding Shroud (284100) | 7.0 |  |  |  | 7.0 | 6.8 | 7.0 | unvalued: set not in the sim |  |

## chest (31 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 41.4 |  |  |  | 41.4 | 46.1 | 37.9 | top, current | yes |
| 2 | Beastmaster's Tunic (226886) | 32.3 |  |  | 1.8 | 34.0 | 33.6 | 34.4 | top, guide |  |
| 3 | Shadowcraft Tunic (16721) | 22.7 |  |  | 2.6 | 25.2 | 29.2 | 22.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Furbolg Rib Protector (280084) | 20.9 |  |  |  | 20.9 | 28.5 | 15.2 | top, guide |  |
| 5 | Ogre Forged Hauberk (18530) | 27.0 |  |  |  | 27.0 | 26.7 | 27.3 | top, guide |  |
| 6 | Atal'ai Breastplate of Agility (10784, suffix 368) | 25.2 |  |  |  | 25.2 | 25.0 | 25.5 | top, guide |  |
| 7 | Savage Gladiator Chain (11726) | 25.0 |  |  |  | 25.0 | 24.7 | 25.3 | top, guide: set not in the sim |  |
| 8 | Onyxia Scale Breastplate (15141) | 25.0 |  |  |  | 25.0 | 24.7 | 25.3 | top |  |
| 9 | Timbermaw Tunic (252484) | 23.2 |  |  |  | 23.2 | 22.9 | 23.5 | top |  |
| 10 | Beaststalker's Tunic (16674) | 19.6 |  |  | 2.6 | 22.2 | 22.0 | 22.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Mighty Tunic of Agility (10151, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 12 | Mercurial Breastplate of Agility (10157, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 13 | Adventurer's Tunic of Agility (10264, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 14 | Masterwork Breastplate of Agility (10266, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 15 | Supreme Breastplate of Agility (15442, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 16 | Triumphant Chestpiece of Agility (15680, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 17 | Black Dragonscale Breastplate (15050) | 12.9 |  |  | 9.0 | 21.9 | 21.6 | 22.0 | top |  |
| 18 | Nightshade Tunic of Agility (10220, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 19 | Grand Breastplate of Agility (15195, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 21 | Impenetrable Breastplate of Agility (15660, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 22 | Magnificent Breastplate of Agility (15669, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 23 | Stormshroud Armor (15056) | 19.3 |  |  | 0.9 | 20.2 | 19.9 | 20.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Chest (287020) | 16.6 |  |  |  | 16.6 | 16.4 | 16.8 | unvalued: set not in the sim |  |
| 73 | Wildheart Vest (16706) | 5.9 |  |  | 2.6 | 8.5 | 8.3 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Robes (16688) | 8.2 |  |  | 0.0 | 8.3 | 8.1 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Bloodmail Hauberk (14611) | 4.5 |  |  | 3.4 | 7.9 | 7.8 | 7.8 | set partner |  |
| 81 | Dreadmist Robe (16700) | 7.1 |  |  | 0.0 | 7.1 | 7.0 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Devout Robe (16690) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Vest of Elements (16666) | 6.5 |  |  | 0.0 | 6.5 | 6.4 | 6.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 191 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 1095 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beastmaster's Bindings (226885) | 14.1 |  |  | 1.8 | 15.9 | 15.7 | 16.0 | top, current | yes |
| 2 | Marksman Bands (18296) | 9.0 | 6.4 |  |  | 15.4 | 15.3 | 15.5 | top |  |
| 3 | Forest Stalker's Bracers (19587) | 14.3 |  |  |  | 14.3 | 14.2 | 14.5 | top |  |
| 4 | Slashclaw Bracers (13211) | 9.1 |  |  |  | 9.1 | 14.3 | 5.3 | top, guide |  |
| 5 | Beaststalker's Bindings (16681) | 11.3 |  |  | 2.6 | 13.9 | 13.8 | 14.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Shadowcraft Bracers (16710) | 11.3 |  |  | 2.6 | 13.9 | 13.8 | 14.0 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Bracers of the Eclipse (18375) | 13.7 |  |  |  | 13.7 | 13.5 | 13.9 | top, guide |  |
| 8 | Satyrhide Armbands (270125) | 13.2 |  |  |  | 13.2 | 13.0 | 13.3 | top, guide |  |
| 9 | Forest Stalker's Bracers (19589) | 12.8 |  |  |  | 12.8 | 12.7 | 13.0 | top |  |
| 10 | Windtalker's Wristguards (19582) | 12.2 |  |  |  | 12.2 | 11.9 | 12.2 | top |  |
| 11 | Mighty Armsplints of Agility (10147, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 12 | Mercurial Bracers of Agility (10156, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 13 | Nightshade Armguards of Agility (10223, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 14 | Adventurer's Bracers of Agility (10256, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 15 | Masterwork Bracers of Agility (10265, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 16 | Darkwater Bracers of Agility (10800, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 17 | Cinderhide Armsplints of Agility (11764, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 18 | Pyremail Wristguards of Agility (11765, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 19 | Deepfury Bracers (13120) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 20 | Supreme Bracers of Agility (15436, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 21 | Magnificent Bracers of Agility (15668, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 22 | Triumphant Bracers of Agility (15679, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | guide |  |
| 55 | Wildheart Bracers (16714) | 4.4 |  |  | 2.6 | 7.0 | 6.9 | 7.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Bindings of Elements (16671) | 3.5 |  |  | 0.0 | 3.5 | 5.0 | 2.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Bindings (16683) | 4.4 |  |  | 0.0 | 4.5 | 4.4 | 4.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Bracers (16703) | 3.2 |  |  | 0.0 | 3.2 | 3.2 | 3.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Bracers (16697) | 2.4 |  |  | 0.0 | 2.4 | 2.3 | 2.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (30 of 1377 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Devilsaur Gauntlets (15063) | 16.9 |  |  | 3.9 | 20.7 | 20.4 | 20.9 | top, guide |  |
| 2 | Raider Gloves (272099) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top, guide |  |
| 3 | Voone's Vice Grips (13963) | 12.6 |  |  |  | 12.6 | 20.3 | 6.9 | top, guide |  |
| 4 | Gauntlets of Accuracy (18349) | 15.2 |  |  |  | 15.2 | 20.3 | 11.4 | top, guide |  |
| 5 | Mourning Handguards (279257) | 19.9 |  |  |  | 19.9 | 19.7 | 20.1 | top, current | yes |
| 6 | Gordok's Gloves (18368) | 19.4 |  |  |  | 19.4 | 19.1 | 19.5 | top, guide |  |
| 7 | Stormshroud Gloves (21278) | 13.5 |  |  | 0.9 | 14.4 | 19.5 | 10.7 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 8 | Raider Gloves (272100) | 17.3 |  |  |  | 17.3 | 17.1 | 17.5 | top, guide |  |
| 9 | Gauntlets of Deftness (22410) | 16.8 |  |  |  | 16.8 | 16.6 | 17.0 | top |  |
| 10 | Beaststalker's Gloves (16676) | 13.5 |  |  | 2.6 | 16.1 | 15.9 | 16.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Bloodmail Gauntlets (14615) | 12.6 |  |  | 3.4 | 16.0 | 15.8 | 16.1 | top |  |
| 12 | Adventurer's Gloves of Agility (10260, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 13 | Masterwork Gauntlets of Agility (10268, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 14 | Supreme Gloves of Agility (15438, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 15 | Triumphant Gauntlets of Agility (15682, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 16 | Slaghide Gauntlets of the Falcon (13258, suffix 456) | 15.4 |  |  |  | 15.4 | 15.2 | 15.5 | top |  |
| 17 | Beastmaster's Gauntlets (226883) | 13.5 |  |  | 1.8 | 15.2 | 15.1 | 15.4 | top, guide |  |
| 18 | Mighty Gauntlets of Agility (10149, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 19 | Mercurial Gauntlets of Agility (10161, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 20 | Grand Gauntlets of Agility (15192, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 21 | Magnificent Gauntlets of Agility (15672, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 22 | Desertstalkers's Gauntlets (20713) | 15.0 |  |  |  | 15.0 | 14.8 | 15.1 | top |  |
| 25 | Eternal Gloves of the Falcon (14333, suffix 453) | 14.4 |  |  |  | 14.4 | 14.2 | 14.5 | top |  |
| 39 | Shadowcraft Gloves (16712) | 10.5 |  |  | 2.6 | 13.1 | 13.0 | 13.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Wraps (16705) | 6.5 |  |  | 0.0 | 6.5 | 11.7 | 2.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Gauntlets of Elements (16672) | 6.4 |  |  | 0.0 | 6.4 | 11.1 | 2.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Savage Gladiator Grips (11730) | 10.3 |  |  |  | 10.3 | 10.2 | 10.4 | unvalued: set not in the sim |  |
| 94 | Wildheart Gloves (16717) | 2.6 |  |  | 2.6 | 5.2 | 5.2 | 5.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Gloves (16684) | 4.1 |  |  | 0.0 | 4.1 | 4.1 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Gloves (16692) | 2.9 |  |  | 0.0 | 3.0 | 2.9 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (28 of 1267 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Marksman's Girdle (22232) | 19.7 |  |  |  | 19.7 | 24.7 | 16.0 | top, guide | yes |
| 2 | Ranger's Belt (272397) | 22.2 |  |  |  | 22.2 | 21.9 | 22.4 | top, current |  |
| 3 | Defiler's Chain Girdle (20150) | 18.4 |  |  | 3.1 | 21.5 | 21.2 | 21.7 | top, guide |  |
| 4 | Defiler's Leather Girdle (20190) | 18.4 |  |  | 3.1 | 21.5 | 21.2 | 21.7 | top |  |
| 5 | Warpwood Binding (18393) | 21.2 |  |  |  | 21.2 | 20.9 | 21.4 | top, guide |  |
| 6 | Sash of the Grand Hunt (22207) | 13.1 | 6.4 |  |  | 19.5 | 19.3 | 19.6 | top |  |
| 7 | Defiler's Mail Girdle (20195) | 14.6 |  |  | 3.1 | 17.8 | 17.5 | 17.9 | top |  |
| 8 | Beastmaster's Belt (226888) | 15.0 |  |  | 1.8 | 16.7 | 16.6 | 16.9 | top, guide |  |
| 9 | Belt of the Trickster (22325) | 16.6 |  |  |  | 16.6 | 16.4 | 16.8 | top, guide |  |
| 10 | Mercurial Girdle of Agility (10154, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 11 | Adventurer's Belt of Agility (10259, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 12 | Masterwork Girdle of Agility (10269, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 13 | Foresight Girdle of Agility (13387, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 14 | Supreme Sash of Agility (15434, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 15 | Triumphant Girdle of Agility (15683, suffix 362) | 15.1 |  |  |  | 15.1 | 14.9 | 15.2 | top |  |
| 16 | Bloodmail Belt (14614) | 11.7 |  |  | 3.4 | 15.1 | 15.0 | 15.2 | top |  |
| 17 | Defiler's Chain Girdle (20151) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 18 | Defiler's Leather Girdle (20193) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 19 | Substandard Belt Chain (274757) | 14.6 |  |  |  | 14.6 | 14.5 | 14.8 | top |  |
| 20 | Defiler's Lizardhide Girdle (20171) | 14.6 |  |  | 0.0 | 14.7 | 14.4 | 14.8 | top |  |
| 21 | Clutch of Andros (13956) | 9.5 |  |  |  | 9.5 | 14.6 | 5.6 | top |  |
| 32 | Shadowcraft Belt (16713) | 10.5 |  |  | 2.6 | 13.1 | 13.0 | 13.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Beaststalker's Belt (16680) | 10.2 |  |  | 2.6 | 12.8 | 12.6 | 12.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Wildheart Belt (16716) | 5.0 |  |  | 2.6 | 7.6 | 7.5 | 7.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Belt (16685) | 6.5 |  |  | 0.0 | 6.5 | 6.4 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Belt (16696) | 5.9 |  |  | 0.0 | 5.9 | 5.8 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Cord of Elements (16673) | 5.6 |  |  | 0.0 | 5.6 | 5.5 | 5.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Belt (16702) | 4.4 |  |  | 0.0 | 4.4 | 4.4 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (30 of 1545 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 39.8 |  |  |  | 39.8 | 44.7 | 36.4 | top |  |
| 2 | Plaguehound Leggings (18736) | 26.5 |  |  |  | 26.5 | 31.4 | 22.9 | top, current | yes |
| 3 | Outrider's Leather Pants (22740) | 30.7 |  |  |  | 30.7 | 30.4 | 31.1 | top |  |
| 4 | Beastmaster's Pants (226882) | 24.3 |  |  | 1.8 | 26.1 | 25.8 | 26.3 | top, guide |  |
| 5 | Legguards of the Chromatic Defier (12903) | 25.4 |  |  |  | 25.4 | 25.1 | 25.7 | top, guide |  |
| 6 | Devilsaur Leggings (15062) | 21.5 |  |  | 3.9 | 25.4 | 25.0 | 25.6 | top, guide |  |
| 7 | Beaststalker's Pants (16678) | 22.5 |  |  | 2.6 | 25.1 | 24.8 | 25.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Blademaster Leggings (12963) | 19.7 |  |  |  | 19.7 | 24.6 | 16.0 | top |  |
| 9 | Leggings of Destruction (18524) | 24.0 |  |  |  | 24.0 | 23.7 | 24.2 | top, guide |  |
| 10 | Defias Enforcer's Legguards (276746) | 18.9 |  |  |  | 18.9 | 24.0 | 15.2 | top, unvalued: set not in the sim |  |
| 11 | Black Dragonscale Leggings (15052) | 13.9 |  |  | 9.0 | 22.9 | 22.6 | 23.0 | top |  |
| 12 | Adventurer's Legguards of Agility (10262, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 13 | Masterwork Legplates of Agility (10273, suffix 371) | 21.8 |  |  |  | 21.8 | 21.6 | 22.1 | top |  |
| 14 | Shadowcraft Pants (16709) | 18.8 |  |  | 2.6 | 21.4 | 21.2 | 21.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mighty Leggings of Agility (10152, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 16 | Mercurial Legguards of Agility (10162, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 17 | Nightshade Leggings of Agility (10227, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 18 | Grand Legguards of Agility (15194, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 19 | Supreme Leggings of Agility (15440, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 20 | Magnificent Leggings of Agility (15676, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 21 | Triumphant Legplates of Agility (15685, suffix 370) | 21.1 |  |  |  | 21.1 | 20.9 | 21.3 | top |  |
| 22 | Windrunner Legguards (13130) | 20.3 |  |  |  | 20.3 | 20.1 | 20.6 | top |  |
| 23 | Stormshroud Pants (15057) | 19.3 |  |  | 0.9 | 20.2 | 19.9 | 20.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Bloodmail Legguards (14612) | 13.4 |  |  | 3.4 | 16.9 | 16.7 | 17.0 | set partner |  |
| 72 | Savage Gladiator Leggings (11728) | 13.6 |  |  |  | 13.6 | 13.4 | 13.7 | unvalued: set not in the sim |  |
| 77 | Magister's Leggings (16687) | 7.9 |  |  | 0.0 | 7.9 | 12.5 | 4.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Kilt (16719) | 4.1 |  |  | 2.6 | 6.7 | 6.6 | 6.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Kilt of Elements (16668) | 5.0 |  |  | 0.0 | 5.0 | 4.9 | 5.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Skirt (16694) | 4.4 |  |  | 0.0 | 4.4 | 4.3 | 4.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dreadmist Leggings (16699) | 4.1 |  |  | 0.0 | 4.1 | 4.1 | 4.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (30 of 1287 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Windreaver Greaves (13967) | 20.1 |  |  |  | 20.1 | 25.1 | 16.4 | top, current | yes |
| 2 | Beastmaster's Treads (226881) | 20.1 |  |  | 1.8 | 21.9 | 21.7 | 22.1 | top, guide |  |
| 3 | Bloodmail Boots (14616) | 12.8 |  |  | 3.4 | 16.2 | 21.3 | 12.4 | top, guide |  |
| 4 | Shadowcraft Boots (16711) | 17.0 |  |  | 2.6 | 19.5 | 21.0 | 18.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Beaststalker's Boots (16675) | 16.7 |  |  | 2.6 | 19.3 | 19.1 | 19.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Apprentice's Protective Treads (280078) | 17.9 |  |  |  | 17.9 | 17.7 | 18.1 | top |  |
| 7 | Mongoose Boots (18506) | 17.3 |  |  |  | 17.3 | 17.1 | 17.5 | top |  |
| 8 | Defiler's Chain Greaves (20154) | 13.6 |  |  | 3.1 | 16.8 | 16.6 | 16.9 | top |  |
| 9 | Defiler's Mail Greaves (20199) | 13.6 |  |  | 3.1 | 16.8 | 16.6 | 16.9 | top |  |
| 10 | Timmy's Galoshes (13402) | 16.5 |  |  |  | 16.5 | 16.3 | 16.6 | top, guide |  |
| 11 | Defiler's Leather Boots (20186) | 13.2 |  |  | 3.1 | 16.3 | 16.1 | 16.4 | top |  |
| 12 | Fleetfoot Greaves (11627) | 16.1 |  |  |  | 16.1 | 15.9 | 16.2 | top, guide |  |
| 13 | Mighty Boots of Agility (10146, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 14 | Mercurial Greaves of Agility (10155, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 15 | Adventurer's Boots of Agility (10257, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 16 | Masterwork Boots of Agility (10270, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 17 | Swiftwalker Boots (12553) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 18 | Supreme Shoes of Agility (15435, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 19 | Triumphant Sabatons of Agility (15678, suffix 363) | 15.8 |  |  |  | 15.8 | 15.7 | 16.0 | top |  |
| 20 | Scalegut Treaders (275618) | 15.8 |  |  |  | 15.8 | 15.6 | 16.0 | top |  |
| 21 | Swiftdart Battleboots (13284) | 15.7 |  |  |  | 15.7 | 15.6 | 15.9 | top |  |
| 53 | Defiler's Lizardhide Boots (20167) | 12.5 |  |  | 0.0 | 12.5 | 12.3 | 12.6 | set partner |  |
| 63 | Savage Gladiator Greaves (11731) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | unvalued: set not in the sim |  |
| 86 | Defias Enforcer's Prowlers (287021) | 7.2 |  |  |  | 7.2 | 7.1 | 7.3 | unvalued: set not in the sim |  |
| 87 | Boots of Elements (16670) | 6.8 |  |  | 0.0 | 6.8 | 6.7 | 6.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Wildheart Boots (16715) | 2.6 |  |  | 2.6 | 5.2 | 5.2 | 5.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Boots (16682) | 4.1 |  |  | 0.0 | 4.1 | 4.1 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Sandals (16691) | 2.9 |  |  | 0.0 | 3.0 | 2.9 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Dreadmist Sandals (16704) | 2.1 |  |  | 0.0 | 2.1 | 2.0 | 2.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (27 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 17.1 |  |  |  | 17.1 | 22.1 | 13.4 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 14.4 |  |  |  | 14.4 | 19.5 | 10.7 | top, current | yes |
| 3 | Tarnished Elven Ring (18500) | 11.4 |  |  |  | 11.4 | 16.5 | 7.6 | top, guide |  |
| 4 | Blackstone Ring (17713) | 9.0 |  |  |  | 9.0 | 14.1 | 5.2 | top, guide |  |
| 5 | Channeler's Ring (272406) | 8.0 |  |  |  | 8.0 | 13.1 | 4.1 | top, guide |  |
| 6 | Eagle's Head Signet (260217) | 12.9 |  |  |  | 12.9 | 12.7 | 13.0 | top, guide |  |
| 7 | Painweaver Band (13098) | 12.7 |  |  |  | 12.7 | 12.5 | 12.9 | top, guide |  |
| 8 | Opal Ring of Agility (11980, suffix 358) | 12.0 |  |  |  | 12.0 | 11.9 | 12.2 | top, guide |  |
| 9 | Prismatic Band of Agility (12017, suffix 358) | 12.0 |  |  |  | 12.0 | 11.9 | 12.2 | top, guide |  |
| 10 | Ring of Demonic Guile (18314) | 6.8 |  |  |  | 6.8 | 12.0 | 2.9 | top, guide |  |
| 11 | Amalgam's Band (22326) | 11.4 |  |  |  | 11.4 | 11.2 | 11.5 | top |  |
| 12 | Drakeclaw Band of Agility (10795, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 13 | Peridot Circle of Agility (11979, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 14 | Vermilion Band of Agility (11992, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 15 | Granite Ring of Agility (12005, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 16 | Jungle Ring of Agility (12016, suffix 267) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 17 | Innervating Band (18701) | 11.3 |  |  |  | 11.3 | 11.2 | 11.4 | top |  |
| 18 | Don Rodrigo's Band (21563) | 11.2 |  |  |  | 11.2 | 11.0 | 11.3 | top |  |
| 19 | Jasper Link of Agility (11978, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 20 | Quicksilver Ring of Agility (11991, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 21 | Obsidian Band of Agility (12004, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 22 | Swamp Ring of Agility (12015, suffix 212) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 23 | Highfeather Bangle (275831) | 10.5 |  |  |  | 10.5 | 10.4 | 10.6 | top |  |
| 24 | Venomvessel Ring (280015) | 4.2 |  |  |  | 4.2 | 10.0 | -0.0 | guide |  |
| 29 | Arctic Ring of Agility (12014, suffix 211) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 49 | Signet of the Soulless Rider (284102) | 1.9 |  |  |  | 1.9 | 4.5 | -0.0 | unvalued: set not in the sim |  |
| 91 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.6 | 10.9 |  |  | 20.5 | 20.3 | 20.6 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | top, current | yes |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 11.6 |  |  | 11.6 | 11.6 | 11.6 | top, guide |  |
| 4 | Rune of the Guard Captain (19120) | 6.3 |  |  |  | 6.3 | 9.9 | 3.6 | top |  |
| 5 | Flamebreak Talisman (280071) | 0.0 | 9.5 |  |  | 9.5 | 9.5 | 9.5 | top, guide |  |
| 6 | Smolderweb's Eye (13213) | 3.9 |  |  |  | 3.9 | 9.1 | 0.0 | top, guide |  |
| 7 | Behemoth Bones (280065) | 8.8 |  |  |  | 8.8 | 8.6 | 8.8 | top, guide |  |
| 8 | Counterattack Lodestone (18537) | 7.7 |  |  |  | 7.7 | 7.6 | 7.8 | top, guide |  |
| 9 | Royal Seal of Eldre'Thalas (18473) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | top, guide |  |
| 10 | Barov Peasant Caller (14022) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 12 | Everlook Pathcarver (274759) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 13 | Jewel of the Guard Captain (270225) | 4.8 |  |  |  | 4.8 | 4.7 | 4.9 | top |  |
| 14 | Thaelemaches' Talisman (276337) | 4.6 |  |  |  | 4.6 | 4.6 | 4.7 | top |  |
| 15 | Cannonball Runner (13382) | 1.9 |  |  |  | 1.9 | 4.5 | 0.0 | top, unvalued: unmodelled use |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | top |  |
| 18 | Scalding Flamehoof (280074) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | top |  |
| 19 | Winds of Tanaris (286556) | 4.1 |  |  |  | 4.1 | 4.0 | 4.2 | top |  |
| 20 | Golden Banana (270226) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top |  |
| 21 | Hand of Justice (11815) | 3.1 |  |  |  | 3.1 | 3.0 | 3.1 | top |  |
| 22 | Adaptive Combat Assistant (272437) | 0.3 | 0.5 |  |  | 0.8 | 2.2 | 2.5 | top |  |
| 23 | Weakness Analyzer (272438) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | guide |  |
| 29 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 31 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 32 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 34 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (56 of 1267 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beastslayer's Trident (279910) | 25.8 |  | 1.8 |  | 27.6 | 35.7 | 21.6 | top, top two-hand, guide |  |
| 2 | Flameslash Crescent (280056) | 17.8 |  | 1.9 |  | 19.7 | 27.3 | 14.0 | top, top two-hand |  |
| 3 | Bear Poking Stick (274419) | 25.0 |  | 0.1 |  | 25.1 | 24.8 | 25.4 | top, top two-hand |  |
| 4 | Peacemaker (18725) | 24.1 |  | 0.0 |  | 24.1 | 23.7 | 24.3 | top, top two-hand, guide |  |
| 5 | Ironbark Staff (20220) | 23.7 |  | -0.0 |  | 23.6 | 23.3 | 23.9 | top, top two-hand |  |
| 6 | Warmonger (13052) | 11.6 |  | -3.6 |  | 8.0 | 23.6 | -3.6 | top, top two-hand |  |
| 7 | Huntsman's Harpoon (22314) | 22.6 |  | 0.5 |  | 23.0 | 22.8 | 23.3 | top, top two-hand, guide |  |
| 8 | Barbarous Blade (18520) | 22.5 |  | 0.0 |  | 22.5 | 22.1 | 22.7 | top, top two-hand, guide |  |
| 9 | Divine Warblade of Agility (15258, suffix 371) | 21.8 |  | 0.6 |  | 22.4 | 22.2 | 22.6 | top, top two-hand |  |
| 10 | Death Striker of Agility (15273, suffix 370) | 21.1 |  | 0.6 |  | 21.6 | 21.4 | 21.9 | top, top two-hand |  |
| 11 | Shin Blade of Agility (15257, suffix 370) | 21.1 |  | 0.6 |  | 21.6 | 21.4 | 21.9 | top, top two-hand |  |
| 12 | Dreadforge Retaliator (11931) | 20.5 |  | -0.0 |  | 20.5 | 20.1 | 20.7 | top, top two-hand |  |
| 13 | Staff of Sorrow (280082) | 10.2 |  | 2.2 |  | 12.4 | 20.1 | 6.6 | top |  |
| 14 | Razor Axe of Agility (15272, suffix 368) | 19.6 |  | 0.0 |  | 19.6 | 19.4 | 19.8 | top |  |
| 15 | Massacre Sword of Agility (15256, suffix 368) | 19.6 |  | -0.1 |  | 19.5 | 19.3 | 19.8 | top |  |
| 16 | Solstice Staff of Agility (15278, suffix 368) | 19.6 |  | -0.1 |  | 19.5 | 19.3 | 19.8 | top |  |
| 17 | Treant's Bane (18538) | 19.3 |  | -0.2 |  | 19.1 | 18.8 | 19.3 | top |  |
| 18 | Gallant Flamberge of Agility (15255, suffix 367) | 18.8 |  | 0.1 |  | 18.9 | 18.7 | 19.1 | top |  |
| 19 | Colossal Great Axe of Agility (15271, suffix 367) | 18.8 |  | 0.1 |  | 18.9 | 18.7 | 19.1 | top |  |
| 20 | Magus Long Staff of Agility (15276, suffix 367) | 18.8 |  | 0.0 |  | 18.9 | 18.7 | 19.1 | top |  |
| 21 | Thorium Poleaxe (250615) | 18.8 |  | 0.0 |  | 18.9 | 18.7 | 19.1 | top |  |
| 22 | Lord Valthalak's Staff of Command (22335) | 10.0 |  | 3.9 |  | 14.0 | 19.1 | 10.1 | top |  |
| 23 | Copper Plated Pipe (275701) | 18.6 |  | 0.2 |  | 18.8 | 18.5 | 18.9 | top |  |
| 25 | Beheading Blade of Agility (15253, suffix 365) | 17.3 |  | 0.2 |  | 17.5 | 17.3 | 17.7 | top |  |
| 30 | Shadowblade (2163) | 7.6 |  | 3.7 |  | 11.4 | 16.6 | 7.6 | top one-hand, guide |  |
| 32 | Dal'Rend's Sacred Charge (12940) | 9.6 |  |  | 6.4 | 16.1 | 15.9 | 16.2 | top one-hand |  |
| 40 | Tooth of Eranikus (10837) | 3.9 |  | 4.1 |  | 8.0 | 13.2 | 4.1 | top one-hand |  |
| 41 | Ironwood Blade (279259) | 3.9 |  | 4.1 |  | 8.0 | 13.2 | 4.1 | top one-hand |  |
| 43 | Tooth of the Matriarch (280021) | 12.3 |  | 0.3 |  | 12.7 | 12.5 | 12.8 | top one-hand, guide |  |
| 44 | Heartseeker (12783) | 12.6 |  | -0.2 |  | 12.4 | 12.3 | 12.6 | top one-hand, guide |  |
| 45 | King Mosh's Tooth (286613) | 11.6 |  | -0.1 |  | 11.6 | 11.4 | 11.7 | top one-hand, guide |  |
| 47 | Ribsplitter of Agility (12527, suffix 172) | 10.9 |  | -0.1 |  | 10.8 | 10.7 | 10.9 | top one-hand, guide |  |
| 48 | Arbiter's Blade (11784) | 4.2 |  | 2.9 |  | 7.1 | 10.7 | 4.4 | top one-hand |  |
| 49 | Enchanted Azsharite Felbane Staff (10698) | 10.3 |  | -0.1 |  | 10.2 | 10.1 | 10.3 | unvalued: unmodelled use |  |
| 51 | Tunnelweb Pincer (280085) | 9.4 |  | 0.4 |  | 9.8 | 9.7 | 9.9 | top one-hand |  |
| 54 | Grove Subjugator's Blade (287034) | 9.6 |  | 0.0 |  | 9.6 | 9.5 | 9.8 | top one-hand |  |
| 55 | Bone Slicing Hatchet (18737) | 9.8 |  | -0.1 |  | 9.6 | 9.5 | 9.8 | top one-hand |  |
| 56 | Scout's Blade (19542) | 9.8 |  | -0.1 |  | 9.6 | 9.5 | 9.8 | top one-hand |  |
| 57 | Bagh Nakh (250618) | 9.8 |  | -0.1 |  | 9.6 | 9.5 | 9.8 | top one-hand |  |
| 58 | Brain Hacker (1263) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | current | yes |
| 126 | Spire of the Stoneshaper (12532) | 5.0 |  | -0.0 |  | 5.0 | 4.9 | 5.0 | unvalued: unmodelled use |  |
| 128 | Enchanted Azsharite Felbane Dagger (10697) | 4.6 |  | -0.0 |  | 4.6 | 4.5 | 4.7 | unvalued: unmodelled use |  |
| 164 | Blade of Senseless Slaughter (284101) | 3.0 |  | -0.3 |  | 2.7 | 2.7 | 2.8 | unvalued: set not in the sim |  |
| 188 | Julie's Dagger (6660) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 189 | Blight (7959) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 190 | Truesilver Champion (7960) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 194 | Jang'thraze the Protector (9380) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 204 | Jang'thraze the Protector (11086) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 206 | Dark Iron Sunderer (11607) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Smoldering Claw (12243) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 224 | Demonfork (12621) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 226 | Bleakwood Hew (12769) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Darkspear (12802) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 239 | Hurd Smasher (13198) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 249 | Silent Fang (13953) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 267 | Sprinter's Sword (18410) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowblade (2163) | 7.6 |  |  |  | 7.6 | 12.8 | 3.8 | top, guide |  |
| 2 | Heartseeker (12783) | 12.6 |  |  |  | 12.6 | 12.5 | 12.8 | top, guide |  |
| 3 | Tooth of the Matriarch (280021) | 12.3 |  |  |  | 12.3 | 12.2 | 12.5 | top, guide |  |
| 4 | King Mosh's Tooth (286613) | 11.6 |  |  |  | 11.6 | 11.5 | 11.8 | top, guide |  |
| 5 | Bone Slicing Hatchet (18737) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 6 | Scout's Blade (19542) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 7 | Bagh Nakh (250618) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | top |  |
| 8 | Grove Subjugator's Blade (287034) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | top |  |
| 9 | Dawn's Edge (12774) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | top |  |
| 10 | Assassination Blade (13036) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | top |  |
| 11 | Tunnelweb Pincer (280085) | 9.4 |  |  |  | 9.4 | 9.3 | 9.5 | top |  |
| 12 | Kanai's Knife (274383) | 9.4 |  |  |  | 9.4 | 9.2 | 9.5 | top |  |
| 13 | Holy War Sword of Agility (15221, suffix 173) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 14 | Felstone Reaver of Agility (15239, suffix 173) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 15 | Demon's Claw of Agility (15240, suffix 173) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 16 | Demon Blade of Agility (15246, suffix 173) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 17 | Bloodstrike Dagger of Agility (15247, suffix 173) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 18 | Lefty's Brass Knuckle (22317) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 19 | Ironwood Blade (279259) | 3.9 |  |  |  | 3.9 | 9.1 | 0.0 | top |  |
| 20 | Bold Dirk (250616) | 8.6 |  |  |  | 8.6 | 8.5 | 8.7 | top |  |
| 21 | Cinderedge Crescent (280029) | 8.4 |  |  |  | 8.4 | 8.3 | 8.5 | top |  |
| 22 | Fiendish Machete (18310) | 8.4 |  |  |  | 8.4 | 8.3 | 8.5 | top |  |
| 40 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 6.4 | 6.4 | 6.4 | 6.4 | set partner |  |
| 50 | Enchanted Azsharite Felbane Dagger (10697) | 4.6 |  |  |  | 4.6 | 4.6 | 4.7 | unvalued: unmodelled use |  |
| 74 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 77 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 90 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (22 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eaglehorn Long Bow (13023) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | top, current | yes |
| 2 | Hyper Deluxe Sniper Rifle Mk XVII (279273) | 5.4 |  | -1.3 |  | 4.1 | 4.0 | 4.1 | top |  |
| 3 | Hawkeye Bow of Agility (15296, suffix 168) | 6.8 |  | -4.3 |  | 2.5 | 2.4 | 2.5 | top, guide |  |
| 4 | Satyr's Bow (18323) | 4.9 |  | -8.3 |  | -3.4 | 1.8 | -7.3 | top |  |
| 5 | Riphook (12653) | 5.7 |  | -8.8 |  | -3.1 | -3.2 | -3.1 | top |  |
| 6 | Shell Launcher Shotgun (13146) | 0.0 | 8.0 | -11.9 |  | -3.9 | -3.9 | -3.9 | top |  |
| 7 | Archstrike Bow of Agility (15289, suffix 168) | 6.8 |  | -10.9 |  | -4.1 | -4.2 | -4.1 | top |  |
| 8 | Dwarven Hand Cannon (2099) | 0.0 | 13.3 | -18.4 |  | -5.2 | -5.2 | -5.2 | top, guide |  |
| 9 | Outrider's Bow (19558) | 3.0 |  | -9.1 |  | -6.1 | -6.1 | -6.1 | top |  |
| 10 | Sharpshooter Harquebus of Agility (15325, suffix 167) | 6.0 |  | -13.7 |  | -7.6 | -7.7 | -7.6 | top |  |
| 11 | Voone's Twitchbow (13175) | 0.0 |  | -7.7 |  | -7.7 | -7.7 | -7.7 | top |  |
| 12 | Houndmaster's Bow (11628) | 3.1 |  | -11.0 |  | -7.9 | -8.0 | -7.9 | top |  |
| 13 | Crystal Slugthrower (20722) | 5.2 |  | -13.8 |  | -8.6 | -8.7 | -8.6 | top |  |
| 14 | Ogre Toothpick Shooter (18482) | 4.5 |  | -14.2 |  | -9.7 | -9.8 | -9.7 | top |  |
| 15 | Xorothian Firestick (18755) | 3.0 | 1.9 | -14.9 |  | -9.9 | -9.9 | -9.9 | top |  |
| 16 | Screeching Bow (18729) | 0.0 |  | -10.0 |  | -10.0 | -10.0 | -10.0 | top |  |
| 17 | Gorewood Bow (16996) | 2.3 |  | -12.7 |  | -10.4 | -10.5 | -10.4 | top |  |
| 18 | Ancient Bone Bow (18680) | 8.3 |  | -18.8 |  | -10.6 | -10.6 | -10.5 | top, guide |  |
| 19 | Deep Jungle Rifle (280020) | 5.5 |  | -18.8 |  | -13.3 | -10.7 | -15.2 | top, guide |  |
| 20 | Houndmaster's Rifle (11629) | 5.4 |  | -17.4 |  | -12.1 | -12.2 | -12.0 | top |  |
| 21 | Stoneshatter (18388) | 0.0 | 8.7 | -20.8 |  | -12.2 | -12.2 | -12.2 | top, guide |  |
| 37 | Bloodseeker (19107) | 5.3 |  | -25.0 |  | -19.7 | -19.8 | -19.6 | guide |  |

