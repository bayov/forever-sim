# Shortlist: hunter_lw

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3bdfc8c16e546f3598df`, in 1m50s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 7.0% (below 8% hit).

Weights per point (the six largest):

- current: Crit 9.7815, Agility 0.8466, SpellPenetration 0.3749, Intellect 0.3484, RangedAttackPower 0.2836, MP5 0.0919
- below 8% hit: Crit 9.4488, Hit 9.0121, Agility 0.8182, Intellect 0.3703, SpellPenetration 0.3640, RangedAttackPower 0.2757
- above 8% hit: Crit 9.7815, Agility 0.8466, SpellPenetration 0.3749, Intellect 0.3484, RangedAttackPower 0.2836, MP5 0.0919

## head (31 of 1457 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Dragonscale Helm (252605) | 40.8 |  |  |  | 40.8 | 40.7 | 40.8 | top, guide | yes |
| 2 | Beastmaster's Cap (226887) | 24.3 |  |  | 2.2 | 26.6 | 35.2 | 26.6 | top, current |  |
| 3 | Outlaw's Collar (279253) | 32.5 |  |  |  | 32.5 | 31.4 | 32.5 | top |  |
| 4 | Backwood Helm (18421) | 29.4 |  |  |  | 29.4 | 28.7 | 29.4 | top |  |
| 5 | Mask of the Unforgiven (13404) | 9.8 |  |  |  | 9.8 | 27.5 | 9.8 | top, guide |  |
| 6 | Beaststalker's Cap (16677) | 21.5 |  |  | 2.8 | 24.3 | 24.0 | 24.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Dinofrill Casque (280019) | 24.2 |  |  |  | 24.2 | 23.4 | 24.2 | top, guide |  |
| 8 | Adventurer's Bandana of Agility (10261, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 9 | Masterwork Circlet of Agility (10272, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 10 | Supreme Crown of Agility (15439, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 11 | Triumphant Skullcap of Agility (15684, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 12 | Deathmaw's Guise (282049) | 23.3 |  |  |  | 23.3 | 22.5 | 23.3 | top |  |
| 13 | Mighty Helmet of Agility (10150, suffix 369) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 14 | Mercurial Circlet of Agility (10160, suffix 369) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 15 | Nightshade Helmet of Agility (10226, suffix 369) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 16 | Grand Crown of Agility (15193, suffix 369) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 17 | Magnificent Helmet of Agility (15670, suffix 369) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 18 | Engraved Helm of Agility (10235, suffix 368) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | top |  |
| 19 | Peerless Headband of Agility (15430, suffix 368) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | top |  |
| 20 | Impenetrable Helmet of Agility (15664, suffix 368) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | top |  |
| 21 | Helm of Narv (2245) | 21.5 |  |  |  | 21.5 | 20.8 | 21.5 | top |  |
| 31 | Shadowcraft Cap (16707) | 17.0 |  |  | 2.8 | 19.8 | 19.3 | 19.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Crown (16686) | 10.5 |  |  | 0.1 | 10.6 | 11.3 | 10.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Wildheart Cowl (16720) | 7.0 |  |  | 2.8 | 9.9 | 10.3 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Savage Gladiator Helm (11729) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | unvalued: set not in the sim |  |
| 90 | Devout Crown (16693) | 8.4 |  |  | 0.1 | 8.6 | 9.1 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Coif of Elements (16667) | 8.1 |  |  | 0.1 | 8.2 | 8.7 | 8.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mask (16698) | 8.1 |  |  | 0.1 | 8.2 | 8.7 | 8.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Defias Enforcer's Mask (287019) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | unvalued: set not in the sim |  |
| 146 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 514 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pendant of Celerity (22340) | 8.5 |  |  |  | 8.5 | 17.2 | 8.5 | top, current |  |
| 2 | Mark of Fordring (15411) | 17.2 |  |  |  | 17.2 | 16.6 | 17.2 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 16.1 |  |  |  | 16.1 | 15.5 | 16.1 | top |  |
| 4 | Beads of Ogre Might (22150) | 6.8 |  |  |  | 6.8 | 15.6 | 6.8 | top, guide |  |
| 5 | Star of Mystaria (12103) | 2.5 |  |  |  | 2.5 | 14.3 | 2.5 | top |  |
| 6 | Prismatic Pendant of Agility (12048, suffix 358) | 13.5 |  |  |  | 13.5 | 13.1 | 13.5 | top |  |
| 7 | Vermilion Necklace of Agility (12027, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 8 | Granite Necklace of Agility (12036, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 9 | Jungle Necklace of Agility (12046, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 10 | Evil Eye Pendant (18381) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 11 | Sentinel's Medallion (19538) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 12 | Maelstrom's Tendril (19619) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top |  |
| 13 | Nacreous Shell Necklace (22403) | 2.8 |  |  |  | 2.8 | 12.0 | 2.8 | top |  |
| 14 | Tempest Talisman (18317) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top |  |
| 15 | Quicksilver Pendant of Agility (12026, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 16 | Obsidian Pendant of Agility (12035, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 17 | Swamp Pendant of Agility (12045, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 18 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 11.7 | 0.0 | top |  |
| 19 | Fire Opal Necklace of Agility (11946, suffix 211) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 20 | Selenium Chain of Agility (12025, suffix 211) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 20 | Selenium Chain of the Falcon (12025, suffix 440) | 10.8 |  |  |  | 10.8 | 10.7 | 10.8 | top |  |
| 21 | Marble Necklace of Agility (12034, suffix 211) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 21 | Marble Necklace of the Falcon (12034, suffix 440) | 10.8 |  |  |  | 10.8 | 10.7 | 10.8 | top |  |
| 23 | Arctic Pendant of Agility (12044, suffix 173) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 24 | Sentinel's Medallion (19539) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 25 | Maelstrom's Tendril (19618) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 26 | Sunprism Pendant (20649) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 68 | Lei of Lilies (1315) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |

## shoulder (34 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Pauldrons (271955) | 32.6 |  |  |  | 32.6 | 31.5 | 32.6 | top |  |
| 2 | Theramore Epaulets (271956) | 32.6 |  |  |  | 32.6 | 31.5 | 32.6 | top, current |  |
| 3 | Highlander's Leather Shoulders (20059) | 23.7 |  |  | 3.3 | 27.0 | 26.3 | 27.0 | top |  |
| 4 | Highlander's Chain Pauldrons (20055) | 22.9 |  |  | 3.3 | 26.1 | 25.9 | 26.1 | top |  |
| 5 | Highlander's Lizardhide Shoulders (20060) | 22.8 |  |  | 0.0 | 22.9 | 22.6 | 22.9 | top |  |
| 6 | Shadowcraft Spaulders (16708) | 18.6 |  |  | 2.8 | 21.5 | 22.6 | 21.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Stratholme Militia Shoulderguard (18742) | 20.7 |  |  |  | 20.7 | 20.2 | 20.7 | top, guide |  |
| 8 | Bone Golem Shoulders (18686) | 20.3 |  |  |  | 20.3 | 20.0 | 20.3 | top, guide |  |
| 9 | Truestrike Shoulders (12927) | 6.8 |  |  |  | 6.8 | 20.1 | 6.8 | top, guide |  |
| 10 | Spaulders of the Unseen (13116) | 20.0 |  |  |  | 20.0 | 19.5 | 20.0 | top, guide |  |
| 11 | Wyrmtongue Shoulders (13358) | 19.5 |  |  |  | 19.5 | 18.8 | 19.5 | top |  |
| 12 | Hermit's Pauldron (275737) | 7.4 |  |  |  | 7.4 | 18.9 | 7.4 | top |  |
| 13 | Black Dragonscale Shoulders (15051) | 11.3 |  |  | 6.5 | 17.8 | 17.5 | 17.8 | top |  |
| 14 | Mighty Spaulders of Agility (10153, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 15 | Mercurial Pauldrons of Agility (10163, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 16 | Adventurer's Shoulders of Agility (10263, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 17 | Masterwork Pauldrons of Agility (10274, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 18 | Supreme Shoulders of Agility (15441, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 19 | Magnificent Shoulders of Agility (15677, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 20 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 21 | Beastmaster's Mantle (226884) | 15.2 |  |  | 2.2 | 17.4 | 17.3 | 17.4 | top, guide |  |
| 22 | Death's Clutch (14503) | 11.9 |  |  |  | 11.9 | 17.3 | 11.9 | top |  |
| 26 | Atal'ai Spaulders of Agility (10783, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 36 | Highlander's Mail Pauldrons (20056) | 14.8 |  |  | 0.0 | 14.8 | 15.1 | 14.8 | set partner |  |
| 37 | Beaststalker's Mantle (16679) | 11.8 |  |  | 2.8 | 14.6 | 14.5 | 14.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Defias Enforcer's Shoulderpads (276741) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | unvalued: set not in the sim |  |
| 60 | Stormshroud Shoulders (15058) | 9.8 |  |  | 1.0 | 10.8 | 10.4 | 10.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 70 | Wildheart Spaulders (16718) | 6.3 |  |  | 2.8 | 9.1 | 9.5 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Savage Gladiator Shoulders (277117) | 0.0 |  |  |  | 0.0 | 9.0 | 0.0 | unvalued: set not in the sim |  |
| 80 | Magister's Mantle (16689) | 7.7 |  |  | 0.1 | 7.8 | 8.3 | 7.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Devout Mantle (16695) | 7.4 |  |  | 0.1 | 7.5 | 8.0 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Pauldrons of Elements (16669) | 6.0 |  |  | 0.1 | 6.1 | 6.4 | 6.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Mantle (16701) | 5.2 |  |  | 0.1 | 5.4 | 5.7 | 5.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (24 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cape of the Black Baron (13340) | 18.4 |  |  |  | 18.4 | 17.8 | 18.4 | top, current |  |
| 2 | Howler's Furs (272414) | 7.9 |  |  |  | 7.9 | 16.7 | 7.9 | top, guide |  |
| 3 | Shifting Cloak (18511) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 4 | Cloak of the Honor Guard (20073) | 13.9 |  |  |  | 13.9 | 13.5 | 13.9 | top |  |
| 5 | Shadow Prowler's Cloak (22269) | 13.5 |  |  |  | 13.5 | 13.1 | 13.5 | top |  |
| 6 | Heliotrope Cloak (18496) | 13.3 |  |  |  | 13.3 | 13.2 | 13.3 | top |  |
| 7 | Dark Phantom Cape (13122) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 8 | Mighty Cloak of Agility (10148, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 9 | Mercurial Cloak of Agility (10159, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 10 | Master's Cloak of Agility (10249, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 11 | Adventurer's Cape of Agility (10258, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 12 | Masterwork Cape of Agility (10267, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 13 | Blisterbane Wrap (12552) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 14 | Supreme Cape of Agility (15437, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 15 | Triumphant Cloak of Agility (15681, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 16 | Windserpent Scaled Cloak (284866) | 8.5 |  |  |  | 8.5 | 12.7 | 8.5 | top |  |
| 17 | Arcanoweave Cloak (272411) | 2.8 |  |  |  | 2.8 | 12.0 | 2.8 | top |  |
| 18 | Blackveil Cape (11626) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 19 | High Councillor's Cloak of Agility (10138, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 20 | Elegant Cloak of Agility (10212, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 22 | Engraved Cape of Agility (10231, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 23 | Eternal Cloak of Agility (14331, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 24 | Grand Cloak of Agility (15190, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 47 | Horseman's Unyielding Shroud (284100) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | unvalued: set not in the sim |  |

## chest (32 of 1787 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 41.1 |  |  |  | 41.1 | 48.7 | 41.1 | top, current |  |
| 2 | Beastmaster's Tunic (226886) | 35.5 |  |  | 2.2 | 37.7 | 36.9 | 37.7 | top, guide |  |
| 3 | Shadowcraft Tunic (16721) | 22.1 |  |  | 2.8 | 24.9 | 31.4 | 24.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Furbolg Rib Protector (280084) | 16.9 |  |  |  | 16.9 | 29.9 | 16.9 | top, guide |  |
| 5 | Ogre Forged Hauberk (18530) | 29.5 |  |  |  | 29.5 | 28.8 | 29.5 | top, guide |  |
| 6 | Atal'ai Breastplate of Agility (10784, suffix 368) | 28.2 |  |  |  | 28.2 | 27.3 | 28.2 | top |  |
| 7 | Onyxia Scale Breastplate (15141) | 27.4 |  |  |  | 27.4 | 27.0 | 27.4 | top |  |
| 8 | Savage Gladiator Chain (11726) | 26.5 |  |  |  | 26.5 | 25.6 | 26.5 | top, unvalued: set not in the sim |  |
| 9 | Beaststalker's Tunic (16674) | 22.3 |  |  | 2.8 | 25.2 | 24.9 | 25.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Timbermaw Tunic (252484) | 25.0 |  |  |  | 25.0 | 24.2 | 25.0 | top |  |
| 11 | Mighty Tunic of Agility (10151, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 12 | Mercurial Breastplate of Agility (10157, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 13 | Adventurer's Tunic of Agility (10264, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 14 | Masterwork Breastplate of Agility (10266, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 15 | Supreme Breastplate of Agility (15442, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 16 | Triumphant Chestpiece of Agility (15680, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 17 | Nightshade Tunic of Agility (10220, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 18 | Grand Breastplate of Agility (15195, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 19 | Peerless Armor of Agility (15433, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 20 | Impenetrable Breastplate of Agility (15660, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 21 | Magnificent Breastplate of Agility (15669, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 36 | Black Dragonscale Breastplate (15050) | 14.2 |  |  | 6.5 | 20.7 | 20.3 | 20.7 | set partner |  |
| 37 | Stormshroud Armor (15056) | 19.6 |  |  | 1.0 | 20.6 | 19.9 | 20.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Defias Enforcer's Chest (287020) | 18.6 |  |  |  | 18.6 | 18.0 | 18.6 | unvalued: set not in the sim |  |
| 70 | Magister's Robes (16688) | 9.8 |  |  | 0.1 | 9.9 | 10.5 | 9.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Wildheart Vest (16706) | 7.0 |  |  | 2.8 | 9.9 | 10.3 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Bloodmail Hauberk (14611) | 5.6 |  |  | 3.5 | 9.1 | 9.7 | 9.1 | set partner |  |
| 77 | Devout Robe (16690) | 8.4 |  |  | 0.1 | 8.6 | 9.1 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Robe (16700) | 8.5 |  |  | 0.1 | 8.6 | 9.0 | 8.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Vest of Elements (16666) | 7.7 |  |  | 0.1 | 7.8 | 8.3 | 7.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 208 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (26 of 1094 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beastmaster's Bindings (226885) | 16.0 |  |  | 2.2 | 18.2 | 17.9 | 18.2 | top, guide |  |
| 2 | Forest Stalker's Bracers (19587) | 16.1 |  |  |  | 16.1 | 15.5 | 16.1 | top, current |  |
| 3 | Beaststalker's Bindings (16681) | 12.7 |  |  | 2.8 | 15.5 | 15.1 | 15.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Shadowcraft Bracers (16710) | 12.7 |  |  | 2.8 | 15.5 | 15.1 | 15.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Bracers of the Eclipse (18375) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top, guide |  |
| 6 | Satyrhide Armbands (270125) | 15.0 |  |  |  | 15.0 | 14.8 | 15.0 | top |  |
| 7 | Slashclaw Bracers (13211) | 6.0 |  |  |  | 6.0 | 14.8 | 6.0 | top, guide |  |
| 8 | Forest Stalker's Bracers (19589) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 9 | Windtalker's Wristguards (19582) | 13.6 |  |  |  | 13.6 | 13.5 | 13.6 | top |  |
| 10 | Mighty Armsplints of Agility (10147, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 11 | Mercurial Bracers of Agility (10156, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 12 | Nightshade Armguards of Agility (10223, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 13 | Adventurer's Bracers of Agility (10256, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 14 | Masterwork Bracers of Agility (10265, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 15 | Darkwater Bracers of Agility (10800, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 16 | Cinderhide Armsplints of Agility (11764, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 17 | Pyremail Wristguards of Agility (11765, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 18 | Deepfury Bracers (13120) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 19 | Supreme Bracers of Agility (15436, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 20 | Magnificent Bracers of Agility (15668, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 21 | Triumphant Bracers of Agility (15679, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 54 | Wildheart Bracers (16714) | 5.2 |  |  | 2.8 | 8.1 | 8.4 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Bindings of Elements (16671) | 2.8 |  |  | 0.1 | 3.0 | 5.8 | 3.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Magister's Bindings (16683) | 5.3 |  |  | 0.1 | 5.5 | 5.7 | 5.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Bracers (16703) | 3.9 |  |  | 0.1 | 4.0 | 4.2 | 4.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Bracers (16697) | 2.8 |  |  | 0.1 | 3.0 | 3.1 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (30 of 1375 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Gloves (271948) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top, current |  |
| 2 | Mourning Handguards (279257) | 22.7 |  |  |  | 22.7 | 22.4 | 22.7 | top |  |
| 3 | Gauntlets of Accuracy (18349) | 12.8 |  |  |  | 12.8 | 21.3 | 12.8 | top |  |
| 4 | Gordok's Gloves (18368) | 20.9 |  |  |  | 20.9 | 20.5 | 20.9 | top |  |
| 5 | Voone's Vice Grips (13963) | 7.6 |  |  |  | 7.6 | 20.9 | 7.6 | top, guide |  |
| 6 | Theramore Gloves (271949) | 19.5 |  |  |  | 19.5 | 18.8 | 19.5 | top |  |
| 7 | Stormshroud Gloves (21278) | 9.8 |  |  | 1.0 | 10.8 | 19.5 | 10.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 8 | Gauntlets of Deftness (22410) | 19.0 |  |  |  | 19.0 | 18.6 | 19.0 | top |  |
| 9 | Beaststalker's Gloves (16676) | 15.4 |  |  | 2.8 | 18.2 | 18.0 | 18.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Adventurer's Gloves of Agility (10260, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 11 | Masterwork Gauntlets of Agility (10268, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 12 | Supreme Gloves of Agility (15438, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 13 | Triumphant Gauntlets of Agility (15682, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 14 | Devilsaur Gauntlets (15063) | 17.7 |  |  |  | 17.7 | 17.2 | 17.7 | top, guide |  |
| 15 | Slaghide Gauntlets of the Falcon (13258, suffix 456) | 17.6 |  |  |  | 17.6 | 17.5 | 17.6 | top |  |
| 16 | Beastmaster's Gauntlets (226883) | 15.3 |  |  | 2.2 | 17.6 | 17.4 | 17.6 | top, guide |  |
| 17 | Desertstalkers's Gauntlets (20713) | 17.0 |  |  |  | 17.0 | 16.8 | 17.0 | top |  |
| 18 | Mighty Gauntlets of Agility (10149, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 19 | Mercurial Gauntlets of Agility (10161, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 20 | Grand Gauntlets of Agility (15192, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 21 | Magnificent Gauntlets of Agility (15672, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 22 | Bloodmail Gauntlets (14615) | 13.3 |  |  | 3.5 | 16.8 | 16.7 | 16.8 | top |  |
| 25 | Eternal Gloves of the Falcon (14333, suffix 453) | 16.4 |  |  |  | 16.4 | 16.3 | 16.4 | top |  |
| 38 | Shadowcraft Gloves (16712) | 11.9 |  |  | 2.8 | 14.7 | 14.3 | 14.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Wraps (16705) | 3.2 |  |  | 0.1 | 3.3 | 12.5 | 3.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Gauntlets of Elements (16672) | 3.5 |  |  | 0.1 | 3.7 | 12.0 | 3.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Savage Gladiator Grips (11730) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | unvalued: set not in the sim |  |
| 92 | Wildheart Gloves (16717) | 3.2 |  |  | 2.8 | 6.1 | 6.3 | 6.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Gloves (16684) | 4.9 |  |  | 0.1 | 5.1 | 5.4 | 5.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Gloves (16692) | 3.6 |  |  | 0.1 | 3.7 | 3.9 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (29 of 1264 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Marksman's Girdle (22232) | 18.0 |  |  |  | 18.0 | 26.5 | 18.0 | top, current |  |
| 2 | Ranger's Belt (272397) | 25.2 |  |  |  | 25.2 | 24.8 | 25.2 | top, guide |  |
| 3 | Sash of the Grand Hunt (22207) | 14.8 | 9.6 |  |  | 24.4 | 24.1 | 24.4 | top |  |
| 4 | Warpwood Binding (18393) | 22.9 |  |  |  | 22.9 | 22.3 | 22.9 | top, guide |  |
| 5 | Highlander's Chain Girdle (20043) | 19.4 |  |  | 3.3 | 22.7 | 22.1 | 22.7 | top |  |
| 6 | Highlander's Leather Girdle (20045) | 19.4 |  |  | 3.3 | 22.7 | 22.1 | 22.7 | top |  |
| 7 | Beastmaster's Belt (226888) | 17.0 |  |  | 2.2 | 19.3 | 19.0 | 19.3 | top, guide |  |
| 8 | Belt of the Trickster (22325) | 18.6 |  |  |  | 18.6 | 18.0 | 18.6 | top |  |
| 9 | Mercurial Girdle of Agility (10154, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 10 | Adventurer's Belt of Agility (10259, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 11 | Masterwork Girdle of Agility (10269, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 12 | Foresight Girdle of Agility (13387, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 13 | Supreme Sash of Agility (15434, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 14 | Triumphant Girdle of Agility (15683, suffix 362) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 15 | Bloodmail Belt (14614) | 13.3 |  |  | 3.5 | 16.8 | 16.7 | 16.8 | top |  |
| 16 | Substandard Belt Chain (274757) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top |  |
| 17 | Mighty Girdle of Agility (10145, suffix 361) | 16.1 |  |  |  | 16.1 | 15.5 | 16.1 | top |  |
| 18 | Nightshade Girdle of Agility (10221, suffix 361) | 16.1 |  |  |  | 16.1 | 15.5 | 16.1 | top |  |
| 19 | Magnificent Belt of Agility (15673, suffix 361) | 16.1 |  |  |  | 16.1 | 15.5 | 16.1 | top |  |
| 20 | Clutch of Andros (13956) | 6.6 |  |  |  | 6.6 | 16.0 | 6.6 | top |  |
| 21 | Highlander's Mail Girdle (20044) | 15.7 |  |  | 0.0 | 15.7 | 15.8 | 15.7 | top |  |
| 22 | Highlander's Lizardhide Girdle (20046) | 15.7 |  |  | 0.0 | 15.7 | 15.8 | 15.7 | top |  |
| 31 | Shadowcraft Belt (16713) | 11.9 |  |  | 2.8 | 14.7 | 14.3 | 14.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Beaststalker's Belt (16680) | 11.6 |  |  | 2.8 | 14.5 | 14.4 | 14.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Wildheart Belt (16716) | 6.0 |  |  | 2.8 | 8.8 | 9.2 | 8.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Belt (16685) | 7.7 |  |  | 0.1 | 7.8 | 8.3 | 7.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Belt (16696) | 7.0 |  |  | 0.1 | 7.1 | 7.6 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Cord of Elements (16673) | 6.7 |  |  | 0.1 | 6.8 | 7.2 | 6.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Belt (16702) | 5.3 |  |  | 0.1 | 5.4 | 5.7 | 5.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (31 of 1545 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 39.4 |  |  |  | 39.4 | 47.1 | 39.4 | top, current | yes |
| 2 | Plaguehound Leggings (18736) | 25.4 |  |  |  | 25.4 | 33.6 | 25.4 | top, guide |  |
| 3 | Sentinel's Leather Pants (22749) | 33.5 |  |  |  | 33.5 | 32.4 | 33.5 | top |  |
| 4 | Beastmaster's Pants (226882) | 27.5 |  |  | 2.2 | 29.8 | 29.2 | 29.8 | top, guide |  |
| 5 | Legguards of the Chromatic Defier (12903) | 28.7 |  |  |  | 28.7 | 28.0 | 28.7 | top |  |
| 6 | Beaststalker's Pants (16678) | 25.5 |  |  | 2.8 | 28.4 | 27.9 | 28.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Leggings of Destruction (18524) | 26.2 |  |  |  | 26.2 | 25.7 | 26.2 | top |  |
| 8 | Defias Enforcer's Legguards (276746) | 16.9 |  |  |  | 16.9 | 25.4 | 16.9 | top, unvalued: set not in the sim |  |
| 9 | Blademaster Leggings (12963) | 16.6 |  |  |  | 16.6 | 25.1 | 16.6 | top |  |
| 10 | Adventurer's Legguards of Agility (10262, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 11 | Masterwork Legplates of Agility (10273, suffix 371) | 24.6 |  |  |  | 24.6 | 23.7 | 24.6 | top |  |
| 12 | Shadowcraft Pants (16709) | 21.2 |  |  | 2.8 | 24.1 | 23.3 | 24.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Mighty Leggings of Agility (10152, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 14 | Mercurial Legguards of Agility (10162, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 15 | Nightshade Leggings of Agility (10227, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 16 | Grand Legguards of Agility (15194, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 17 | Supreme Leggings of Agility (15440, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 18 | Magnificent Leggings of Agility (15676, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 19 | Triumphant Legplates of Agility (15685, suffix 370) | 23.7 |  |  |  | 23.7 | 22.9 | 23.7 | top |  |
| 20 | Windrunner Legguards (13130) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 21 | Devilsaur Leggings (15062) | 22.8 |  |  |  | 22.8 | 22.1 | 22.8 | top, guide |  |
| 22 | Master's Leggings of the Falcon (10252, suffix 470) | 22.7 |  |  |  | 22.7 | 22.6 | 22.7 | top |  |
| 27 | Black Dragonscale Leggings (15052) | 15.3 |  |  | 6.5 | 21.8 | 21.4 | 21.8 | set partner |  |
| 37 | Stormshroud Pants (15057) | 19.6 |  |  | 1.0 | 20.6 | 19.9 | 20.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Bloodmail Legguards (14612) | 15.4 |  |  | 3.5 | 18.9 | 18.9 | 18.9 | set partner |  |
| 72 | Savage Gladiator Leggings (11728) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | unvalued: set not in the sim |  |
| 77 | Magister's Leggings (16687) | 5.3 |  |  | 0.1 | 5.5 | 13.9 | 5.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Wildheart Kilt (16719) | 4.9 |  |  | 2.8 | 7.8 | 8.1 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Kilt of Elements (16668) | 6.1 |  |  | 0.1 | 6.2 | 6.5 | 6.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Skirt (16694) | 5.3 |  |  | 0.1 | 5.5 | 5.8 | 5.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dreadmist Leggings (16699) | 5.0 |  |  | 0.1 | 5.1 | 5.4 | 5.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (31 of 1283 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Windreaver Greaves (13967) | 18.3 |  |  |  | 18.3 | 26.9 | 18.3 | top, current |  |
| 2 | Beastmaster's Treads (226881) | 22.8 |  |  | 2.2 | 25.0 | 24.5 | 25.0 | top, guide |  |
| 3 | Bloodmail Boots (14616) | 10.3 |  |  | 3.5 | 13.8 | 22.8 | 13.8 | top |  |
| 4 | Shadowcraft Boots (16711) | 17.8 |  |  | 2.8 | 20.6 | 22.7 | 20.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Beaststalker's Boots (16675) | 18.8 |  |  | 2.8 | 21.7 | 21.1 | 21.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Mongoose Boots (18506) | 19.5 |  |  |  | 19.5 | 18.8 | 19.5 | top |  |
| 7 | Apprentice's Protective Treads (280078) | 19.1 |  |  |  | 19.1 | 18.4 | 19.1 | top |  |
| 8 | Highlander's Chain Greaves (20050) | 15.5 |  |  | 3.3 | 18.8 | 18.5 | 18.8 | top |  |
| 9 | Timmy's Galoshes (13402) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 10 | Fleetfoot Greaves (11627) | 18.2 |  |  |  | 18.2 | 17.8 | 18.2 | top |  |
| 11 | Highlander's Leather Boots (20052) | 14.7 |  |  | 3.3 | 18.0 | 17.5 | 18.0 | top |  |
| 12 | Swiftdart Battleboots (13284) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top |  |
| 13 | Mighty Boots of Agility (10146, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 14 | Mercurial Greaves of Agility (10155, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 15 | Adventurer's Boots of Agility (10257, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 16 | Masterwork Boots of Agility (10270, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 17 | Swiftwalker Boots (12553) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 18 | Supreme Shoes of Agility (15435, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 19 | Triumphant Sabatons of Agility (15678, suffix 363) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 20 | Scalegut Treaders (275618) | 17.5 |  |  |  | 17.5 | 17.0 | 17.5 | top |  |
| 27 | Albino Crocscale Boots (17728) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 38 | Highlander's Mail Greaves (20051) | 15.5 |  |  | 0.0 | 15.5 | 15.3 | 15.5 | set partner |  |
| 53 | Highlander's Lizardhide Boots (20053) | 14.1 |  |  | 0.0 | 14.1 | 13.9 | 14.1 | set partner |  |
| 65 | Savage Gladiator Greaves (11731) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | unvalued: set not in the sim |  |
| 84 | Defias Enforcer's Prowlers (287021) | 7.9 |  |  |  | 7.9 | 7.7 | 7.9 | unvalued: set not in the sim |  |
| 85 | Boots of Elements (16670) | 7.7 |  |  | 0.1 | 7.8 | 7.6 | 7.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Wildheart Boots (16715) | 3.2 |  |  | 2.8 | 6.0 | 6.2 | 6.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Boots (16682) | 4.9 |  |  | 0.1 | 5.1 | 5.4 | 5.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 3.6 |  |  | 0.1 | 3.7 | 3.9 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Dreadmist Sandals (16704) | 2.5 |  |  | 0.1 | 2.6 | 2.8 | 2.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (27 of 796 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 13.8 |  |  |  | 13.8 | 22.3 | 13.8 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 11.9 |  |  |  | 11.9 | 20.5 | 11.9 | top, current |  |
| 3 | Tarnished Elven Ring (18500) | 8.5 |  |  |  | 8.5 | 17.2 | 8.5 | top, guide |  |
| 4 | Eagle's Head Signet (260217) | 14.7 |  |  |  | 14.7 | 14.4 | 14.7 | top |  |
| 5 | Blackstone Ring (17713) | 5.7 |  |  |  | 5.7 | 14.5 | 5.7 | top, guide |  |
| 6 | Channeler's Ring (272406) | 4.9 |  |  |  | 4.9 | 14.2 | 4.9 | top |  |
| 7 | Opal Ring of Agility (11980, suffix 358) | 13.5 |  |  |  | 13.5 | 13.1 | 13.5 | top |  |
| 8 | Prismatic Band of Agility (12017, suffix 358) | 13.5 |  |  |  | 13.5 | 13.1 | 13.5 | top |  |
| 9 | Ring of Demonic Guile (18314) | 3.9 |  |  |  | 3.9 | 13.3 | 3.9 | top, guide |  |
| 10 | Painweaver Band (13098) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top, guide |  |
| 11 | Drakeclaw Band of Agility (10795, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 12 | Peridot Circle of Agility (11979, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 13 | Vermilion Band of Agility (11992, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 14 | Granite Ring of Agility (12005, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 15 | Jungle Ring of Agility (12016, suffix 267) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 16 | Innervating Band (18701) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 17 | Amalgam's Band (22326) | 12.1 |  |  |  | 12.1 | 12.1 | 12.1 | top |  |
| 18 | Highfeather Bangle (275831) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top |  |
| 19 | Jasper Link of Agility (11978, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 20 | Quicksilver Ring of Agility (11991, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 21 | Obsidian Band of Agility (12004, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 22 | Swamp Ring of Agility (12015, suffix 212) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 23 | Don Rodrigo's Band (21563) | 11.7 |  |  |  | 11.7 | 11.3 | 11.7 | top |  |
| 28 | Arctic Ring of Agility (12014, suffix 211) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 35 | Venomvessel Ring (280015) | 0.0 |  |  |  | 0.0 | 9.9 | 0.0 | guide |  |
| 53 | Signet of the Soulless Rider (284102) | 0.0 |  |  |  | 0.0 | 4.5 | 0.0 | unvalued: set not in the sim |  |
| 102 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.8 | 9.3 |  |  | 19.0 | 18.7 | 19.0 | top, current |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.9 |  |  | 16.9 | 16.9 | 16.9 | top, current |  |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 13.5 |  |  | 13.5 | 13.5 | 13.5 | top |  |
| 4 | Cleansed Vilebranch Medallion (270275) | 4.0 |  |  |  | 4.0 | 10.2 | 4.0 | top |  |
| 5 | Behemoth Bones (280065) | 9.6 |  |  |  | 9.6 | 9.4 | 9.6 | top, guide |  |
| 6 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 9.0 | 0.0 | top, guide |  |
| 7 | Counterattack Lodestone (18537) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | top, guide |  |
| 8 | Royal Seal of Eldre'Thalas (18473) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top |  |
| 9 | Barov Peasant Caller (14023) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | top |  |
| 10 | Flamebreak Talisman (280071) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top, guide |  |
| 11 | Thaelemaches' Talisman (276337) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | top |  |
| 12 | Bolt's Charged Eyeball (280032) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 13 | Cleansed Vilebranch Icon (270276) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 14 | Scalding Flamehoof (280074) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | top |  |
| 15 | Winds of Tanaris (286556) | 4.5 |  |  |  | 4.5 | 4.4 | 4.5 | top |  |
| 16 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 4.5 | 0.0 | top, unvalued: unmodelled use |  |
| 17 | Hand of Justice (11815) | 3.4 |  |  |  | 3.4 | 3.3 | 3.4 | top |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 20 | Burst of Knowledge (11832) | 0.7 |  |  |  | 0.7 | 1.2 | 0.7 | top |  |
| 21 | Golden Banana (270226) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | top |  |
| 25 | Smokey's Lighter (13171) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | top |  |
| 27 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 29 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 31 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 33 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 34 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Infernal Lasso (219345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 108 | Weakness Analyzer (272438) | 0.0 | -1.9 |  |  | -1.9 | -1.9 | -1.9 | guide |  |

## mainhand (52 of 1259 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beastslayer's Trident (279910) | 22.0 |  | -0.2 |  | 21.8 | 35.5 | 21.8 | top, top two-hand, guide |  |
| 2 | Warmonger (13052) | 0.0 |  | 1.2 |  | 1.2 | 28.2 | 1.2 | top, top two-hand |  |
| 3 | Bear Poking Stick (274419) | 28.0 |  |  |  | 28.0 | 27.1 | 28.0 | top, top two-hand, current |  |
| 4 | Flameslash Crescent (280056) | 12.6 |  | 1.0 |  | 13.6 | 27.0 | 13.6 | top, top two-hand |  |
| 5 | Peacemaker (18725) | 25.7 |  | 0.8 |  | 26.5 | 25.7 | 26.5 | top, top two-hand |  |
| 6 | Huntsman's Harpoon (22314) | 25.4 |  | 0.2 |  | 25.6 | 24.8 | 25.6 | top, top two-hand |  |
| 7 | Ironbark Staff (20069) | 24.8 |  | 0.8 |  | 25.6 | 25.2 | 25.6 | top, top two-hand |  |
| 8 | Divine Warblade of Agility (15258, suffix 371) | 24.6 |  | 0.4 |  | 24.9 | 24.1 | 24.9 | top, top two-hand |  |
| 9 | Barbarous Blade (18520) | 24.0 |  | 0.8 |  | 24.8 | 24.1 | 24.8 | top, top two-hand, guide |  |
| 10 | Death Striker of Agility (15273, suffix 370) | 23.7 |  | 0.4 |  | 24.1 | 23.3 | 24.1 | top, top two-hand |  |
| 11 | Shin Blade of Agility (15257, suffix 370) | 23.7 |  | -0.3 |  | 23.4 | 22.6 | 23.4 | top, top two-hand |  |
| 12 | Dreadforge Retaliator (11931) | 21.7 |  | 0.8 |  | 22.5 | 21.8 | 22.5 | top, top two-hand |  |
| 13 | Razor Axe of Agility (15272, suffix 368) | 22.0 |  | -0.1 |  | 21.9 | 21.1 | 21.9 | top, top two-hand |  |
| 14 | Massacre Sword of Agility (15256, suffix 368) | 22.0 |  | -0.2 |  | 21.8 | 21.1 | 21.8 | top |  |
| 15 | Solstice Staff of Agility (15278, suffix 368) | 22.0 |  | -0.2 |  | 21.8 | 21.1 | 21.8 | top |  |
| 16 | Copper Plated Pipe (275701) | 21.1 |  | 0.6 |  | 21.7 | 21.4 | 21.7 | top |  |
| 17 | Gallant Flamberge of Agility (15255, suffix 367) | 21.2 |  | -0.0 |  | 21.2 | 20.5 | 21.2 | top |  |
| 18 | Colossal Great Axe of Agility (15271, suffix 367) | 21.2 |  | -0.0 |  | 21.2 | 20.5 | 21.2 | top |  |
| 19 | Magus Long Staff of Agility (15276, suffix 367) | 21.2 |  | -0.1 |  | 21.0 | 20.3 | 21.0 | top |  |
| 20 | Thorium Poleaxe (250615) | 21.2 |  | -0.1 |  | 21.0 | 20.3 | 21.0 | top |  |
| 21 | Staff of Sorrow (280082) | 5.3 |  | 1.2 |  | 6.6 | 20.4 | 6.6 | top |  |
| 22 | Treant's Bane (18538) | 19.6 |  | 0.6 |  | 20.1 | 19.5 | 20.1 | top |  |
| 23 | Beheading Blade of Agility (15253, suffix 365) | 19.5 |  | 0.1 |  | 19.6 | 18.9 | 19.6 | top |  |
| 33 | Dal'Rend's Sacred Charge (12940) | 9.8 |  | 0.8 | 7.1 | 17.6 | 17.3 | 17.6 | top one-hand |  |
| 39 | Tooth of the Matriarch (280021) | 13.4 |  | 0.6 |  | 13.9 | 13.5 | 13.9 | top one-hand, guide |  |
| 40 | Shadowblade (2163) | 4.2 |  | 0.6 |  | 4.9 | 13.7 | 4.9 | top one-hand |  |
| 41 | King Mosh's Tooth (286613) | 13.0 |  | 0.7 |  | 13.7 | 13.3 | 13.7 | top one-hand |  |
| 43 | Heartseeker (12783) | 13.2 |  | 0.4 |  | 13.6 | 13.1 | 13.6 | top one-hand, guide |  |
| 44 | Ribsplitter of Agility (12527, suffix 172) | 12.1 |  | 0.7 |  | 12.9 | 12.5 | 12.9 | top one-hand |  |
| 45 | Enchanted Azsharite Felbane Staff (10698) | 11.3 |  | 1.1 |  | 12.5 | 12.1 | 12.5 | unvalued: unmodelled use |  |
| 50 | Bone Slicing Hatchet (18737) | 11.0 |  | 0.5 |  | 11.5 | 11.1 | 11.5 | top one-hand |  |
| 51 | Sentinel's Blade (19546) | 11.0 |  | 0.5 |  | 11.5 | 11.1 | 11.5 | top one-hand |  |
| 52 | Bagh Nakh (250618) | 11.0 |  | 0.5 |  | 11.5 | 11.1 | 11.5 | top one-hand |  |
| 53 | Kanai's Knife (274383) | 10.5 |  | 0.9 |  | 11.4 | 11.1 | 11.4 | top one-hand |  |
| 57 | Demon Blade of Agility (15246, suffix 173) | 10.2 |  | 0.7 |  | 10.9 | 10.6 | 10.9 | top one-hand |  |
| 113 | Spire of the Stoneshaper (12532) | 5.9 |  | 1.5 |  | 7.5 | 7.8 | 7.5 | unvalued: unmodelled use |  |
| 128 | Enchanted Azsharite Felbane Dagger (10697) | 5.1 |  | 1.1 |  | 6.3 | 6.1 | 6.3 | unvalued: unmodelled use |  |
| 162 | Blade of Senseless Slaughter (284101) | 3.4 |  | 0.7 |  | 4.1 | 4.0 | 4.1 | unvalued: set not in the sim |  |
| 184 | Julie's Dagger (6660) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 185 | Blight (7959) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 186 | Truesilver Champion (7960) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 190 | Jang'thraze the Protector (9380) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled use, chance on hit |  |
| 191 | Stoneslayer (9418) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 200 | Jang'thraze the Protector (11086) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled use, chance on hit |  |
| 202 | Dark Iron Sunderer (11607) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 214 | Smoldering Claw (12243) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 221 | Demonfork (12621) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 223 | Bleakwood Hew (12769) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 230 | Darkspear (12802) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 236 | Hurd Smasher (13198) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 246 | Silent Fang (13953) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |
| 263 | Sprinter's Sword (18410) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 511 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tooth of the Matriarch (280021) | 13.4 |  |  |  | 13.4 | 12.9 | 13.4 | top, guide |  |
| 2 | Heartseeker (12783) | 13.2 |  |  |  | 13.2 | 12.7 | 13.2 | top, guide |  |
| 3 | Shadowblade (2163) | 4.2 |  |  |  | 4.2 | 13.1 | 4.2 | top |  |
| 4 | King Mosh's Tooth (286613) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 5 | Bone Slicing Hatchet (18737) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 6 | Sentinel's Blade (19546) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 7 | Bagh Nakh (250618) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top |  |
| 8 | Kanai's Knife (274383) | 10.5 |  |  |  | 10.5 | 10.1 | 10.5 | top |  |
| 9 | Holy War Sword of Agility (15221, suffix 173) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 10 | Felstone Reaver of Agility (15239, suffix 173) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 11 | Demon's Claw of Agility (15240, suffix 173) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 12 | Demon Blade of Agility (15246, suffix 173) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 13 | Bloodstrike Dagger of Agility (15247, suffix 173) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 14 | Lefty's Brass Knuckle (22317) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 15 | Tunnelweb Pincer (280085) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top |  |
| 16 | Dawn's Edge (12774) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top |  |
| 17 | Assassination Blade (13036) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top |  |
| 18 | Grove Subjugator's Blade (287034) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | top |  |
| 19 | Bold Dirk (250616) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top |  |
| 20 | Fiendish Machete (18310) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 21 | Dimensional Blade of Agility (15219, suffix 172) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top |  |
| 40 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 7.1 | 7.1 | 7.1 | 7.1 | set partner |  |
| 48 | Enchanted Azsharite Felbane Dagger (10697) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | unvalued: unmodelled use |  |
| 74 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 77 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 91 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (24 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eaglehorn Long Bow (13023) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | top, current |  |
| 2 | Hawkeye Bow of Agility (15296, suffix 168) | 7.6 |  | -3.3 |  | 4.3 | 4.1 | 4.3 | top |  |
| 3 | Voone's Twitchbow (13175) | 0.0 |  | -5.5 |  | -5.5 | -5.5 | -5.5 | top |  |
| 4 | Hyper Deluxe Sniper Rifle Mk XVII (279273) | 6.0 |  | -13.8 |  | -7.9 | -8.0 | -7.9 | top |  |
| 5 | Houndmaster's Bow (11628) | 3.4 |  | -12.2 |  | -8.8 | -8.9 | -8.8 | top |  |
| 6 | Riphook (12653) | 6.2 |  | -21.0 |  | -14.7 | -14.9 | -14.7 | top |  |
| 7 | Shell Launcher Shotgun (13146) | 0.0 | 9.5 | -24.7 |  | -15.3 | -15.3 | -15.3 | top |  |
| 8 | Archstrike Bow of Agility (15289, suffix 168) | 7.6 |  | -23.9 |  | -16.3 | -16.6 | -16.3 | top |  |
| 9 | Sharpshooter Harquebus of Agility (15325, suffix 167) | 6.8 |  | -26.8 |  | -20.0 | -20.3 | -20.0 | top |  |
| 10 | Satyr's Bow (18323) | 1.1 |  | -30.3 |  | -29.2 | -20.2 | -29.2 | top |  |
| 11 | Outrunner's Bow (19562) | 3.4 |  | -23.6 |  | -20.2 | -20.4 | -20.2 | top |  |
| 12 | Ogre Toothpick Shooter (18482) | 5.1 |  | -26.6 |  | -21.6 | -21.7 | -21.6 | top |  |
| 13 | Farmer Dalson's Shotgun (13474) | 0.0 |  | -21.6 |  | -21.6 | -21.6 | -21.6 | top |  |
| 14 | Screeching Bow (18729) | 0.0 |  | -22.6 |  | -22.6 | -22.6 | -22.6 | top |  |
| 15 | Gorewood Bow (16996) | 2.5 |  | -27.0 |  | -24.5 | -24.5 | -24.5 | top |  |
| 16 | Xorothian Firestick (18755) | 3.4 | 2.5 | -30.6 |  | -24.7 | -24.8 | -24.7 | top |  |
| 17 | Dwarven Hand Cannon (2099) | 0.0 | 14.0 | -38.9 |  | -24.8 | -24.8 | -24.8 | top, guide |  |
| 18 | Houndmaster's Rifle (11629) | 5.9 |  | -31.2 |  | -25.3 | -25.5 | -25.3 | top |  |
| 19 | Crystal Slugthrower (20722) | 5.7 |  | -32.2 |  | -26.5 | -26.7 | -26.5 | top |  |
| 20 | Quillfire Bow of Agility (15295, suffix 167) | 6.8 |  | -35.4 |  | -28.6 | -28.8 | -28.6 | top |  |
| 21 | Ancient Bone Bow (18680) | 9.3 |  | -38.4 |  | -29.1 | -29.4 | -29.1 | top, guide |  |
| 32 | Deep Jungle Rifle (280020) | 4.0 |  | -45.1 |  | -41.2 | -36.8 | -41.2 | guide |  |
| 38 | Stoneshatter (18388) | 0.0 |  | -41.6 |  | -41.6 | -41.6 | -41.6 | guide |  |
| 44 | Bloodseeker (19107) | 5.9 |  | -49.6 |  | -43.7 | -43.9 | -43.7 | guide |  |

