# Shortlist: hunter_bm

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `0f30a2636c30824455e9`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.2% (above 8% hit).

Final set: hit 7.2% (below 8% hit).

Weights per point (the six largest):

- current: Crit 9.4413, MeleeHaste 5.1874, Expertise 2.7899, Hit 0.9943, Agility 0.7391, Intellect 0.2955
- below 8% hit: Hit 9.5724, Crit 9.2794, MeleeHaste 5.2525, Expertise 3.2760, Agility 0.7126, Intellect 0.2876
- above 8% hit: Crit 9.4168, MeleeHaste 5.1742, Expertise 2.7701, Hit 1.0027, Agility 0.7373, Intellect 0.2951

## head (32 of 1479 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 29.1 |  |  |  | 29.1 | 39.3 | 29.0 | top |  |
| 2 | Wildstalker's Helm (280898) | 32.6 |  |  | 4.8 | 37.4 | 36.4 | 37.3 | top | yes |
| 3 | Mask of Festering Madness (278237) | 27.1 |  |  |  | 27.1 | 36.5 | 27.1 | top |  |
| 4 | Black Dragonscale Helm (252605) | 36.2 |  |  |  | 36.2 | 35.2 | 36.1 | top, current |  |
| 5 | Dragonstalker's Helm (16939) | 34.1 |  |  |  | 34.1 | 33.1 | 34.1 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 33.1 |  |  |  | 33.1 | 32.7 | 33.0 | top |  |
| 7 | Beastmaster's Cap (226887) | 22.1 |  |  | 1.8 | 23.9 | 31.8 | 23.9 | top, guide |  |
| 8 | Outlaw's Collar (279253) | 29.7 |  |  |  | 29.7 | 28.9 | 29.6 | top |  |
| 9 | Mask of the Unforgiven (13404) | 11.4 |  |  |  | 11.4 | 28.4 | 11.4 | top, guide |  |
| 10 | Backwood Helm (18421) | 26.5 |  |  |  | 26.5 | 25.7 | 26.4 | top, guide |  |
| 11 | Howling Peak Helm (279515) | 26.2 |  |  |  | 26.2 | 25.3 | 26.1 | top |  |
| 12 | Hood of Twisted Renewal (278247) | 25.4 |  |  |  | 25.4 | 24.9 | 25.3 | top |  |
| 13 | Tempestwing Circlet (278280) | 22.4 |  |  |  | 22.4 | 22.0 | 22.4 | top |  |
| 14 | Dinofrill Casque (280019) | 22.0 |  |  |  | 22.0 | 21.4 | 22.0 | top, guide |  |
| 15 | Starsong Circlet (278457) | 6.4 |  |  |  | 6.4 | 21.7 | 6.4 | top |  |
| 16 | Beaststalker's Cap (16677) | 18.6 |  |  | 2.7 | 21.3 | 20.7 | 21.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Deathmaw's Guise (282049) | 21.3 |  |  |  | 21.3 | 20.7 | 21.2 | top |  |
| 18 | Adventurer's Bandana of Agility (10261, suffix 370) | 20.7 |  |  |  | 20.7 | 20.0 | 20.6 | top |  |
| 19 | Masterwork Circlet of Agility (10272, suffix 370) | 20.7 |  |  |  | 20.7 | 20.0 | 20.6 | top |  |
| 20 | Supreme Crown of Agility (15439, suffix 370) | 20.7 |  |  |  | 20.7 | 20.0 | 20.6 | top, guide |  |
| 21 | Triumphant Skullcap of Agility (15684, suffix 370) | 20.7 |  |  |  | 20.7 | 20.0 | 20.6 | top, guide |  |
| 22 | Moon Guard Warhelm (278524) | 20.4 |  |  |  | 20.4 | 19.9 | 20.4 | top |  |
| 38 | Shadowcraft Cap (16707) | 15.1 |  |  | 2.7 | 17.8 | 17.3 | 17.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Savage Gladiator Helm (11729) | 9.2 |  |  | 3.3 | 12.6 | 12.2 | 12.6 | set partner |  |
| 88 | Defias Enforcer's Mask (287019) | 10.9 |  |  |  | 10.9 | 11.2 | 10.9 | unvalued: set not in the sim |  |
| 102 | Wildheart Cowl (16720) | 6.2 |  |  | 2.7 | 8.9 | 8.8 | 8.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 8.9 |  |  | 0.0 | 8.9 | 8.6 | 8.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Coif of Elements (16667) | 7.1 |  |  | 0.0 | 7.2 | 7.0 | 7.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Crown (16693) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Dreadmist Mask (16698) | 6.8 |  |  | 0.0 | 6.8 | 6.6 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 174 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 533 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 24.3 |  |  |  | 24.3 | 24.3 | 24.3 | top | yes |
| 2 | Hunter's Trophy (278980) | 10.5 |  |  |  | 10.5 | 23.9 | 10.5 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 15.6 |  |  |  | 15.6 | 23.8 | 15.6 | top, current |  |
| 4 | Skywarden Pendant (278298) | 15.3 |  |  |  | 15.3 | 23.5 | 15.3 | top |  |
| 5 | Seed of Unreason (278271) | 21.9 |  |  |  | 21.9 | 21.3 | 21.8 | top |  |
| 6 | Eskhandar's Collar (18205) | 15.4 |  |  | 3.1 | 18.5 | 18.2 | 18.5 | top |  |
| 7 | Pendant of Celerity (22340) | 8.4 |  |  |  | 8.4 | 16.7 | 8.4 | top, guide |  |
| 8 | Mark of Fordring (15411) | 16.5 |  |  |  | 16.5 | 16.1 | 16.5 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 7.5 |  |  |  | 7.5 | 15.9 | 7.5 | top, guide |  |
| 10 | Amulet of the Darkmoon (19491) | 14.5 |  |  |  | 14.5 | 14.0 | 14.5 | top, guide |  |
| 11 | Star of Mystaria (12103) | 3.4 |  |  |  | 3.4 | 14.5 | 3.4 | top, guide |  |
| 12 | Horn of Ve'han (275736) | 1.3 |  |  |  | 1.3 | 12.4 | 1.3 | top |  |
| 13 | King's Covenant (278495) | 2.9 |  |  |  | 2.9 | 12.3 | 2.9 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 3.4 |  |  |  | 3.4 | 11.9 | 3.4 | top |  |
| 15 | Prismatic Pendant of Agility (12048, suffix 358) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top, guide |  |
| 16 | Tempest Talisman (18317) | 11.2 |  |  |  | 11.2 | 11.0 | 11.2 | top |  |
| 17 | Vermilion Necklace of Agility (12027, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 18 | Granite Necklace of Agility (12036, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 19 | Jungle Necklace of Agility (12046, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 20 | Evil Eye Pendant (18381) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 21 | Scout's Medallion (19534) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 22 | Maelstrom's Tendril (19619) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | top |  |
| 23 | Quicksilver Pendant of Agility (12026, suffix 212) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 24 | Obsidian Pendant of Agility (12035, suffix 212) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 25 | Swamp Pendant of Agility (12045, suffix 212) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 26 | Riptide Pendant (278933) | 10.2 |  |  |  | 10.2 | 10.1 | 10.2 | top |  |
| 41 | Imperial Jewel (11933) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | guide |  |
| 86 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## shoulder (40 of 1273 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildstalker's Spaulders (280897) | 31.2 |  |  | 4.8 | 36.0 | 35.1 | 35.9 | top, guide | yes |
| 2 | Wildstalker's Spaulders (273902) | 27.5 |  |  | 4.8 | 32.3 | 31.5 | 32.2 | top |  |
| 3 | Darkspear Pauldrons (272105) | 29.4 |  |  |  | 29.4 | 28.5 | 29.3 | top |  |
| 4 | Darkspear Epaulets (272106) | 29.4 |  |  |  | 29.4 | 28.5 | 29.3 | top, current |  |
| 5 | Spaulders of the King's Hunt (278410) | 19.6 |  |  |  | 19.6 | 28.4 | 19.5 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 21.4 |  |  | 3.1 | 24.5 | 23.8 | 24.5 | top |  |
| 7 | Deepburn Mantle (278946) | 10.9 |  |  |  | 10.9 | 23.6 | 10.9 | top |  |
| 8 | Auroral Epaulets (278607) | 5.0 |  |  |  | 5.0 | 23.0 | 5.1 | top |  |
| 9 | Defiler's Chain Pauldrons (20158) | 19.8 |  |  | 3.1 | 22.9 | 22.2 | 22.9 | top |  |
| 10 | Spaulders of Lost Paths (278421) | 14.3 |  |  |  | 14.3 | 22.4 | 14.3 | top |  |
| 11 | Skullforged Pauldrons (278925) | 22.2 |  |  |  | 22.2 | 21.4 | 22.1 | top |  |
| 12 | Pauldrons of the Hollow God (278431) | 8.0 |  |  |  | 8.0 | 20.7 | 8.0 | top |  |
| 13 | Truestrike Shoulders (12927) | 8.0 |  |  |  | 8.0 | 20.7 | 8.0 | top, guide |  |
| 14 | Defiler's Lizardhide Shoulders (20175) | 20.5 |  |  | 0.0 | 20.6 | 19.9 | 20.5 | top |  |
| 15 | Shadowcraft Spaulders (16708) | 16.5 |  |  | 2.7 | 19.2 | 20.3 | 19.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Hermit's Pauldron (275737) | 8.4 |  |  |  | 8.4 | 19.3 | 8.4 | top |  |
| 17 | Dreamless Sky Epaulets (278441) | 7.0 |  |  |  | 7.0 | 18.9 | 7.0 | top |  |
| 18 | Twin Fang Mantle (278660) | 15.0 |  |  |  | 15.0 | 18.8 | 15.0 | top |  |
| 19 | Stratholme Militia Shoulderguard (18742) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | top, guide |  |
| 20 | Bone Golem Shoulders (18686) | 17.6 |  |  |  | 17.6 | 17.0 | 17.6 | top, guide |  |
| 21 | Wyrmhide Spaulders (12082) | 4.7 |  |  |  | 4.7 | 17.5 | 4.8 | top |  |
| 22 | Spaulders of the Unseen (13116) | 17.4 |  |  |  | 17.4 | 16.8 | 17.4 | top, guide |  |
| 23 | Black Dragonscale Shoulders (15051) | 10.8 |  |  | 6.6 | 17.4 | 17.1 | 17.4 | top, guide |  |
| 24 | Spritewing Mantle (278263) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 25 | Wyrmtongue Shoulders (13358) | 17.0 |  |  |  | 17.0 | 16.4 | 17.0 | top, guide |  |
| 27 | Defiler's Mail Pauldrons (20203) | 13.0 |  |  | 3.1 | 16.1 | 15.6 | 16.0 | top |  |
| 28 | Sunken Spaulders (278442) | 15.9 |  |  |  | 15.9 | 15.6 | 15.9 | top |  |
| 32 | Adventurer's Shoulders of Agility (10263, suffix 363) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 35 | Magnificent Shoulders of Agility (15677, suffix 363) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 37 | Beastmaster's Mantle (226884) | 13.2 |  |  | 1.8 | 15.0 | 14.5 | 14.9 | guide |  |
| 47 | Savage Gladiator Shoulders (277117) | 1.5 |  |  | 3.3 | 4.8 | 13.4 | 4.9 | set partner |  |
| 54 | Beaststalker's Mantle (16679) | 10.2 |  |  | 2.7 | 12.9 | 12.6 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Defias Enforcer's Shoulderpads (276741) | 12.3 |  |  |  | 12.3 | 12.0 | 12.3 | unvalued: set not in the sim |  |
| 69 | Stormshroud Shoulders (15058) | 9.4 |  |  | 1.0 | 10.4 | 10.3 | 10.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 90 | Wildheart Spaulders (16718) | 5.3 |  |  | 2.7 | 8.0 | 7.9 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Mantle (16689) | 6.5 |  |  | 0.0 | 6.5 | 6.3 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Mantle (16695) | 6.2 |  |  | 0.0 | 6.2 | 6.1 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Pauldrons of Elements (16669) | 5.0 |  |  | 0.0 | 5.0 | 4.8 | 5.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Mantle (16701) | 4.4 |  |  | 0.0 | 4.4 | 4.3 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (25 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 14.8 |  |  | 3.1 | 17.9 | 26.2 | 17.9 | top |  |
| 2 | Omenfur Pelt (278962) | 14.6 |  |  |  | 14.6 | 25.3 | 14.6 | top |  |
| 3 | Phantom Commander Cloak (278259) | 19.7 |  |  |  | 19.7 | 19.0 | 19.7 | top, current | yes |
| 4 | Drape of the Black Thorn (278215) | 17.0 |  |  |  | 17.0 | 16.7 | 17.0 | top |  |
| 5 | Howler's Furs (272414) | 8.6 |  |  |  | 8.6 | 16.9 | 8.6 | top, guide |  |
| 6 | Cape of the Black Baron (13340) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top, guide |  |
| 7 | Cloak of the Unerring (278412) | 6.9 |  |  |  | 6.9 | 15.3 | 6.9 | top |  |
| 8 | Astral Veil (278539) | 4.0 |  |  |  | 4.0 | 13.4 | 4.1 | top |  |
| 9 | Deathguard's Cloak (20068) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top |  |
| 10 | Shifting Cloak (18511) | 12.6 |  |  |  | 12.6 | 12.1 | 12.5 | top, guide |  |
| 11 | Heliotrope Cloak (18496) | 12.4 |  |  |  | 12.4 | 12.2 | 12.4 | top |  |
| 12 | Windserpent Scaled Cloak (284866) | 7.9 |  |  |  | 7.9 | 11.9 | 7.9 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 14 | Arcanoweave Cloak (272411) | 3.4 |  |  |  | 3.4 | 11.9 | 3.4 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top, guide |  |
| 16 | Dark Phantom Cape (13122) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top, guide |  |
| 17 | Mighty Cloak of Agility (10148, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 18 | Mercurial Cloak of Agility (10159, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 19 | Master's Cloak of Agility (10249, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 20 | Adventurer's Cape of Agility (10258, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 21 | Masterwork Cape of Agility (10267, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 22 | Blisterbane Wrap (12552) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top, guide |  |
| 23 | Supreme Cape of Agility (15437, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top, guide |  |
| 24 | Triumphant Cloak of Agility (15681, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 25 | Blackveil Cape (11626) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | top |  |

## chest (33 of 1810 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 33.1 |  |  |  | 33.1 | 49.8 | 33.1 | top |  |
| 2 | Dawn Armor (252483) | 37.8 |  |  |  | 37.8 | 45.2 | 37.7 | top, current |  |
| 3 | Wildstalker's Breastplate (280896) | 35.9 |  |  | 4.8 | 40.7 | 39.6 | 40.6 | top | yes |
| 4 | Cuirass of the Broken Oath (278275) | 39.4 |  |  |  | 39.4 | 38.3 | 39.3 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 29.5 |  |  |  | 29.5 | 37.4 | 29.5 | top |  |
| 6 | Tunic of the Restless (278449) | 24.2 |  |  |  | 24.2 | 34.5 | 24.2 | top |  |
| 7 | Beastmaster's Tunic (226886) | 31.8 |  |  | 1.8 | 33.6 | 32.7 | 33.5 | top, guide |  |
| 8 | Wildfang Chainmail (278544) | 24.5 |  |  |  | 24.5 | 32.3 | 24.5 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 23.2 |  |  |  | 23.2 | 31.0 | 23.2 | top |  |
| 10 | Shadowcraft Tunic (16721) | 20.0 |  |  | 2.7 | 22.7 | 28.9 | 22.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Furbolg Rib Protector (280084) | 16.3 |  |  |  | 16.3 | 28.6 | 16.3 | top, guide |  |
| 12 | Savage Gladiator Chain (11726) | 25.3 |  |  | 3.3 | 28.6 | 28.0 | 28.5 | top, guide |  |
| 13 | Ogre Forged Hauberk (18530) | 27.0 |  |  |  | 27.0 | 26.2 | 26.9 | top, guide |  |
| 14 | Onyxia Scale Breastplate (15141) | 25.4 |  |  |  | 25.4 | 24.7 | 25.3 | top |  |
| 15 | Atal'ai Breastplate of Agility (10784, suffix 368) | 25.2 |  |  |  | 25.2 | 24.3 | 25.1 | top, guide |  |
| 16 | Timbermaw Tunic (252484) | 24.3 |  |  |  | 24.3 | 23.6 | 24.3 | top |  |
| 17 | Robe of Withered Boughs (278236) | 5.5 |  |  |  | 5.5 | 22.6 | 5.5 | top |  |
| 18 | Beaststalker's Tunic (16674) | 19.8 |  |  | 2.7 | 22.5 | 21.8 | 22.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mighty Tunic of Agility (10151, suffix 371) | 21.4 |  |  |  | 21.4 | 20.7 | 21.4 | top |  |
| 20 | Mercurial Breastplate of Agility (10157, suffix 371) | 21.4 |  |  |  | 21.4 | 20.7 | 21.4 | top |  |
| 21 | Adventurer's Tunic of Agility (10264, suffix 371) | 21.4 |  |  |  | 21.4 | 20.7 | 21.4 | top |  |
| 22 | Masterwork Breastplate of Agility (10266, suffix 371) | 21.4 |  |  |  | 21.4 | 20.7 | 21.4 | top |  |
| 32 | Black Dragonscale Breastplate (15050) | 13.6 |  |  | 6.6 | 20.1 | 19.7 | 20.1 | guide |  |
| 33 | Stormshroud Armor (15056) | 18.9 |  |  | 1.0 | 19.9 | 19.5 | 19.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 60 | Defias Enforcer's Chest (287020) | 16.9 |  |  |  | 16.9 | 16.3 | 16.9 | unvalued: set not in the sim |  |
| 88 | Wildheart Vest (16706) | 5.9 |  |  | 2.7 | 8.7 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Bloodmail Hauberk (14611) | 5.0 |  |  | 3.4 | 8.4 | 8.3 | 8.4 | set partner |  |
| 90 | Magister's Robes (16688) | 8.3 |  |  | 0.0 | 8.3 | 8.1 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Robe (16690) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Dreadmist Robe (16700) | 6.7 |  |  | 0.0 | 6.7 | 6.5 | 6.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Vest of Elements (16666) | 6.2 |  |  | 0.0 | 6.2 | 6.0 | 6.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 233 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (28 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 15.5 |  |  |  | 15.5 | 27.9 | 15.5 | top |  |
| 2 | Kindred Bands (278499) | 18.3 |  |  |  | 18.3 | 26.3 | 18.3 | top, current | yes |
| 3 | Stillwind's Bindings (278502) | 12.1 |  |  |  | 12.1 | 20.3 | 12.1 | top |  |
| 4 | Bands of the Abyss (278435) | 16.9 |  |  |  | 16.9 | 16.3 | 16.9 | top |  |
| 5 | Beastmaster's Bindings (226885) | 13.9 |  |  | 1.8 | 15.7 | 15.2 | 15.7 | top, guide |  |
| 6 | Sky-Shorn Bracers (278473) | 14.9 |  |  |  | 14.9 | 14.4 | 14.9 | top |  |
| 7 | Slashclaw Bracers (13211) | 6.2 |  |  |  | 6.2 | 14.6 | 6.2 | top, guide |  |
| 8 | Forest Stalker's Bracers (19587) | 14.6 |  |  |  | 14.6 | 14.0 | 14.5 | top |  |
| 9 | Bracers of the Eclipse (18375) | 13.9 |  |  |  | 13.9 | 13.4 | 13.9 | top, guide |  |
| 10 | Beaststalker's Bindings (16681) | 11.1 |  |  | 2.7 | 13.8 | 13.4 | 13.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Shadowcraft Bracers (16710) | 11.1 |  |  | 2.7 | 13.8 | 13.4 | 13.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Satyrhide Armbands (270125) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top, guide |  |
| 13 | Forest Stalker's Bracers (19589) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 14 | Windtalker's Wristguards (19582) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 15 | Dreamsap Wristguards (278542) | 4.0 |  |  |  | 4.0 | 12.5 | 4.0 | top |  |
| 16 | Vambraces of Echoing Stone (279494) | 11.5 |  |  |  | 11.5 | 11.3 | 11.5 | top |  |
| 17 | Deepfury Bracers (13120) | 11.3 |  |  |  | 11.3 | 10.9 | 11.2 | top |  |
| 21 | Adventurer's Bracers of Agility (10256, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 22 | Masterwork Bracers of Agility (10265, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 23 | Darkwater Bracers of Agility (10800, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 24 | Cinderhide Armsplints of Agility (11764, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 27 | Magnificent Bracers of Agility (15668, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 54 | Marksman Bands (18296) | 8.9 |  |  |  | 8.9 | 8.6 | 8.8 | guide |  |
| 66 | Wildheart Bracers (16714) | 4.7 |  |  | 2.7 | 7.4 | 7.3 | 7.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Bindings of Elements (16671) | 2.7 |  |  | 0.0 | 2.7 | 5.2 | 2.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Bindings (16683) | 4.1 |  |  | 0.0 | 4.1 | 4.0 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Bracers (16703) | 3.3 |  |  | 0.0 | 3.3 | 3.2 | 3.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Bracers (16697) | 2.4 |  |  | 0.0 | 2.4 | 2.3 | 2.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1399 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 33.2 |  |  |  | 33.2 | 32.3 | 33.2 | top, current |  |
| 2 | Wildstalker's Gauntlets (280893) | 25.7 |  |  | 4.8 | 30.5 | 29.8 | 30.5 | top | yes |
| 3 | Wildstalker's Gauntlets (273901) | 22.6 |  |  | 4.8 | 27.4 | 26.8 | 27.4 | top |  |
| 4 | Songwood Grasps (278941) | 10.6 |  |  |  | 10.6 | 26.9 | 10.6 | top |  |
| 5 | Gloves of Stolen Divinity (280209) | 26.3 |  |  |  | 26.3 | 25.6 | 26.3 | top |  |
| 6 | Legionmaster's Handgrips (278988) | 11.2 |  |  |  | 11.2 | 21.3 | 11.2 | top |  |
| 7 | Voone's Vice Grips (13963) | 8.1 |  |  |  | 8.1 | 20.8 | 8.1 | top, guide |  |
| 8 | Raider Gloves (272099) | 20.5 |  |  |  | 20.5 | 19.7 | 20.4 | top, guide |  |
| 9 | Gauntlets of Accuracy (18349) | 12.1 |  |  |  | 12.1 | 20.3 | 12.1 | top, guide |  |
| 10 | Stormshroud Gloves (21278) | 10.4 |  |  | 1.0 | 11.4 | 19.8 | 11.4 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 11 | Mourning Handguards (279257) | 19.7 |  |  |  | 19.7 | 19.0 | 19.6 | top |  |
| 12 | Godhunter Grips (278390) | 15.4 |  |  |  | 15.4 | 19.1 | 15.4 | top |  |
| 13 | Gordok's Gloves (18368) | 19.0 |  |  |  | 19.0 | 18.6 | 19.0 | top |  |
| 14 | Gloves of Distant Self (278971) | 18.9 |  |  |  | 18.9 | 18.5 | 18.8 | top |  |
| 15 | Devilsaur Gauntlets (15063) | 17.0 |  |  | 1.0 | 18.0 | 17.6 | 18.0 | top, guide |  |
| 16 | Raider Gloves (272100) | 17.5 |  |  |  | 17.5 | 16.8 | 17.4 | top |  |
| 17 | Gauntlets of Deftness (22410) | 16.6 |  |  |  | 16.6 | 16.0 | 16.5 | top |  |
| 18 | Bloodmail Gauntlets (14615) | 12.9 |  |  | 3.4 | 16.3 | 16.1 | 16.3 | top |  |
| 19 | Thunderwake Handguards (278510) | 4.3 |  |  |  | 4.3 | 16.3 | 4.4 | top |  |
| 20 | Beaststalker's Gloves (16676) | 13.3 |  |  | 2.7 | 16.0 | 15.6 | 16.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Adventurer's Gloves of Agility (10260, suffix 363) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 22 | Masterwork Gauntlets of Agility (10268, suffix 363) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 23 | Supreme Gloves of Agility (15438, suffix 363) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 24 | Triumphant Gauntlets of Agility (15682, suffix 363) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 25 | Gloves of Unbound Thought (279485) | 15.4 |  |  |  | 15.4 | 15.0 | 15.3 | top |  |
| 26 | Slaghide Gauntlets of the Falcon (13258, suffix 456) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 27 | Beastmaster's Gauntlets (226883) | 13.3 |  |  | 1.8 | 15.1 | 14.7 | 15.1 | guide |  |
| 44 | Savage Gladiator Grips (11730) | 10.4 |  |  | 3.3 | 13.8 | 13.4 | 13.7 | set partner |  |
| 46 | Shadowcraft Gloves (16712) | 10.8 |  |  | 2.7 | 13.5 | 13.1 | 13.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Wraps (16705) | 3.7 |  |  | 0.0 | 3.7 | 12.2 | 3.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Gauntlets of Elements (16672) | 3.9 |  |  | 0.0 | 3.9 | 11.5 | 3.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Wildheart Gloves (16717) | 2.7 |  |  | 2.7 | 5.4 | 5.3 | 5.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Magister's Gloves (16684) | 4.2 |  |  | 0.0 | 4.2 | 4.0 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Devout Gloves (16692) | 3.0 |  |  | 0.0 | 3.0 | 2.9 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Trueaim Gauntlets (13255) | 0.0 |  | -0.2 |  | -0.2 | -0.2 | -0.2 | guide |  |

## waist (31 of 1285 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 32.0 |  |  |  | 32.0 | 39.7 | 32.0 | top, current | yes |
| 2 | Lover's Guile (278965) | 17.3 |  |  |  | 17.3 | 27.0 | 17.3 | top |  |
| 3 | Marksman's Girdle (22232) | 16.5 |  |  |  | 16.5 | 24.5 | 16.5 | top, guide |  |
| 4 | Belt of Endless Marches (278256) | 24.4 |  |  |  | 24.4 | 23.6 | 24.3 | top |  |
| 5 | Ranger's Belt (272397) | 21.9 |  |  |  | 21.9 | 21.1 | 21.8 | top, guide |  |
| 6 | Defiler's Chain Girdle (20150) | 18.7 |  |  | 3.1 | 21.8 | 21.3 | 21.7 | top, guide |  |
| 7 | Defiler's Leather Girdle (20190) | 18.7 |  |  | 3.1 | 21.8 | 21.3 | 21.7 | top |  |
| 8 | Warpwood Binding (18393) | 20.8 |  |  |  | 20.8 | 20.3 | 20.8 | top, guide |  |
| 9 | Cord of Ancient Burden (278497) | 19.5 |  |  |  | 19.5 | 18.8 | 19.5 | top |  |
| 10 | Defiler's Mail Girdle (20195) | 14.5 |  |  | 3.1 | 17.6 | 17.3 | 17.5 | top |  |
| 11 | Wildkeeper's Cord (278204) | 4.8 |  |  |  | 4.8 | 17.5 | 4.8 | top |  |
| 12 | Beastmaster's Belt (226888) | 14.8 |  |  | 1.8 | 16.6 | 16.1 | 16.6 | top, guide |  |
| 13 | Winterhide Cinch (278616) | 16.4 |  |  |  | 16.4 | 16.6 | 16.4 | top |  |
| 14 | Belt of the Trickster (22325) | 16.3 |  |  |  | 16.3 | 15.7 | 16.2 | top, guide |  |
| 15 | Girdle of Soothing Winds (278295) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 16 | Bloodmail Belt (14614) | 12.1 |  |  | 3.4 | 15.5 | 15.1 | 15.5 | top |  |
| 17 | Grovemender's Cinch (278392) | 15.1 |  |  |  | 15.1 | 14.7 | 15.0 | top |  |
| 18 | Clutch of Andros (13956) | 6.6 |  |  |  | 6.6 | 15.0 | 6.6 | top |  |
| 19 | Defiler's Chain Girdle (20151) | 14.9 |  |  |  | 14.9 | 14.5 | 14.8 | top |  |
| 20 | Defiler's Leather Girdle (20193) | 14.9 |  |  |  | 14.9 | 14.5 | 14.8 | top |  |
| 22 | Adventurer's Belt of Agility (10259, suffix 362) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 24 | Foresight Girdle of Agility (13387, suffix 362) | 14.8 |  |  |  | 14.8 | 14.3 | 14.7 | top |  |
| 28 | Defiler's Lizardhide Girdle (20171) | 14.5 |  |  | 0.0 | 14.5 | 14.2 | 14.5 | set partner |  |
| 36 | Shadowcraft Belt (16713) | 10.8 |  |  | 2.7 | 13.5 | 13.1 | 13.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Beaststalker's Belt (16680) | 10.4 |  |  | 2.7 | 13.2 | 12.8 | 13.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Sash of the Grand Hunt (22207) | 12.9 |  |  |  | 12.9 | 12.4 | 12.8 | guide |  |
| 91 | Wildheart Belt (16716) | 5.0 |  |  | 2.7 | 7.7 | 7.6 | 7.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 6.3 |  |  | 0.0 | 6.4 | 6.2 | 6.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Belt (16696) | 5.9 |  |  | 0.0 | 5.9 | 5.8 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Cord of Elements (16673) | 5.7 |  |  | 0.0 | 5.8 | 5.6 | 5.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Belt (16702) | 4.3 |  |  | 0.0 | 4.3 | 4.2 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (34 of 1570 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Borrowed Flesh (278436) | 44.8 |  |  |  | 44.8 | 43.5 | 44.7 | top | yes |
| 2 | Outrider's Chain Leggings (22673) | 36.3 |  |  |  | 36.3 | 43.8 | 36.2 | top, current |  |
| 3 | Wildstalker's Legguards (280895) | 32.9 |  |  | 4.8 | 37.8 | 36.8 | 37.7 | top |  |
| 4 | Wildstalker's Legguards (273900) | 29.5 |  |  | 4.8 | 34.4 | 33.5 | 34.3 | top, guide |  |
| 5 | Dusksong Dungarees (278294) | 32.5 |  |  |  | 32.5 | 32.1 | 32.4 | top |  |
| 6 | Prestor's Stride (278553) | 24.6 |  |  |  | 24.6 | 32.4 | 24.6 | top |  |
| 7 | Plaguehound Leggings (18736) | 23.2 |  |  |  | 23.2 | 31.0 | 23.1 | top, guide |  |
| 8 | Outrider's Leather Pants (22740) | 30.1 |  |  |  | 30.1 | 29.2 | 30.1 | top |  |
| 9 | Nightsaber Leggings (279488) | 21.7 |  |  |  | 21.7 | 29.5 | 21.6 | top |  |
| 10 | Dreadspun Legwraps (278934) | 13.9 |  |  |  | 13.9 | 26.5 | 13.9 | top |  |
| 11 | Beastmaster's Pants (226882) | 23.9 |  |  | 1.8 | 25.8 | 24.9 | 25.7 | top, guide |  |
| 12 | Legguards of the Chromatic Defier (12903) | 25.4 |  |  |  | 25.4 | 24.5 | 25.3 | top, guide |  |
| 13 | Beaststalker's Pants (16678) | 22.5 |  |  | 2.7 | 25.2 | 24.4 | 25.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Blademaster Leggings (12963) | 16.9 |  |  |  | 16.9 | 25.2 | 16.9 | top, guide |  |
| 15 | Defias Enforcer's Legguards (276746) | 15.8 |  |  |  | 15.8 | 23.8 | 15.7 | top, guide: set not in the sim |  |
| 16 | Leggings of Destruction (18524) | 23.6 |  |  |  | 23.6 | 23.0 | 23.6 | top |  |
| 17 | Devilsaur Leggings (15062) | 21.9 |  |  | 1.0 | 22.9 | 22.4 | 22.9 | top, guide |  |
| 18 | Leggings of the White Summit (278319) | 11.8 |  |  |  | 11.8 | 22.7 | 11.8 | top |  |
| 19 | Miststalker Leggings (278414) | 22.4 |  |  |  | 22.4 | 22.0 | 22.4 | top |  |
| 20 | Adventurer's Legguards of Agility (10262, suffix 371) | 21.4 |  |  |  | 21.4 | 20.7 | 21.4 | top |  |
| 21 | Masterwork Legplates of Agility (10273, suffix 371) | 21.4 |  |  |  | 21.4 | 20.7 | 21.4 | top |  |
| 22 | Wildweave Pants (278389) | 7.8 |  |  |  | 7.8 | 21.4 | 7.8 | top |  |
| 23 | Shadowcraft Pants (16709) | 18.5 |  |  | 2.7 | 21.2 | 20.5 | 21.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Black Dragonscale Leggings (15052) | 14.6 |  |  | 6.6 | 21.2 | 20.8 | 21.2 | top, guide |  |
| 28 | Grand Legguards of Agility (15194, suffix 370) | 20.7 |  |  |  | 20.7 | 20.0 | 20.6 | top |  |
| 33 | Stormshroud Pants (15057) | 18.9 |  |  | 1.0 | 19.9 | 19.5 | 19.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Bloodmail Legguards (14612) | 14.0 |  |  | 3.4 | 17.4 | 17.0 | 17.4 | set partner |  |
| 55 | Savage Gladiator Leggings (11728) | 13.9 |  |  | 3.3 | 17.2 | 16.7 | 17.2 | set partner |  |
| 67 | Infernal Trickster Leggings (17754) | 17.2 |  | -0.7 |  | 16.5 | 15.9 | 16.5 | guide |  |
| 96 | Magister's Leggings (16687) | 5.4 |  |  | 0.0 | 5.4 | 13.0 | 5.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Wildheart Kilt (16719) | 4.7 |  |  | 2.7 | 7.4 | 7.3 | 7.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Kilt of Elements (16668) | 4.7 |  |  | 0.0 | 4.8 | 4.6 | 4.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Skirt (16694) | 4.5 |  |  | 0.0 | 4.5 | 4.3 | 4.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Dreadmist Leggings (16699) | 4.2 |  |  | 0.0 | 4.2 | 4.1 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1314 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildstalker's Greaves (280894) | 26.6 |  |  | 4.8 | 31.5 | 40.2 | 31.4 | top | yes |
| 2 | Boots of Emerald Lightning (278444) | 23.1 |  |  |  | 23.1 | 32.6 | 23.0 | top, current |  |
| 3 | Stillwater Striders (278930) | 28.7 |  |  |  | 28.7 | 27.8 | 28.6 | top |  |
| 4 | Pulsewalker Boots (278919) | 27.2 |  |  |  | 27.2 | 26.4 | 27.1 | top |  |
| 5 | Wildstalker's Greaves (273903) | 15.0 |  |  | 4.8 | 19.8 | 27.0 | 19.7 | top |  |
| 6 | Windreaver Greaves (13967) | 17.0 |  |  |  | 17.0 | 25.0 | 16.9 | top, guide |  |
| 7 | Foreststalker Treads (278480) | 25.0 |  |  |  | 25.0 | 24.2 | 24.9 | top |  |
| 8 | Grovewalker Treads (278211) | 16.2 |  |  |  | 16.2 | 24.3 | 16.2 | top |  |
| 9 | Summitrider Footpads (278274) | 6.3 |  |  |  | 6.3 | 22.5 | 6.3 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 22.2 |  |  |  | 22.2 | 21.4 | 22.1 | top |  |
| 11 | Bloodmail Boots (14616) | 10.3 |  |  | 3.4 | 13.7 | 22.0 | 13.7 | top |  |
| 12 | Beastmaster's Treads (226881) | 19.8 |  |  | 1.8 | 21.6 | 20.9 | 21.6 | top, guide |  |
| 13 | Shadowcraft Boots (16711) | 15.8 |  |  | 2.7 | 18.5 | 20.5 | 18.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Beaststalker's Boots (16675) | 16.4 |  |  | 2.7 | 19.1 | 18.5 | 19.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Shriekstep Slippers (278463) | 6.9 |  |  |  | 6.9 | 17.9 | 6.9 | top |  |
| 16 | Apprentice's Protective Treads (280078) | 17.6 |  |  |  | 17.6 | 17.1 | 17.5 | top, guide |  |
| 17 | Legionstriders (278266) | 17.1 |  |  |  | 17.1 | 16.6 | 17.1 | top |  |
| 18 | Mongoose Boots (18506) | 17.0 |  |  |  | 17.0 | 16.4 | 17.0 | top, guide |  |
| 19 | Defiler's Chain Greaves (20154) | 13.5 |  |  | 3.1 | 16.6 | 16.1 | 16.5 | top |  |
| 20 | Defiler's Mail Greaves (20199) | 13.5 |  |  | 3.1 | 16.6 | 16.1 | 16.5 | top |  |
| 21 | Defiler's Leather Boots (20186) | 13.2 |  |  | 3.1 | 16.3 | 15.9 | 16.3 | top |  |
| 22 | Timmy's Galoshes (13402) | 16.3 |  |  |  | 16.3 | 15.7 | 16.2 | top, guide |  |
| 23 | Scalegut Treaders (275618) | 16.2 |  |  |  | 16.2 | 15.7 | 16.2 | top |  |
| 33 | Savage Gladiator Greaves (11731) | 11.5 |  |  | 3.3 | 14.8 | 14.4 | 14.8 | set partner |  |
| 58 | Defiler's Lizardhide Boots (20167) | 12.6 |  |  | 0.0 | 12.6 | 12.2 | 12.6 | set partner |  |
| 99 | Defias Enforcer's Prowlers (287021) | 7.6 |  |  |  | 7.6 | 7.4 | 7.6 | unvalued: set not in the sim |  |
| 104 | Boots of Elements (16670) | 6.7 |  |  | 0.0 | 6.7 | 6.4 | 6.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Wildheart Boots (16715) | 2.7 |  |  | 2.7 | 5.4 | 5.3 | 5.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 4.2 |  |  | 0.0 | 4.2 | 4.0 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Devout Sandals (16691) | 3.0 |  |  | 0.0 | 3.0 | 2.9 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Dreadmist Sandals (16704) | 2.1 |  |  | 0.0 | 2.1 | 2.0 | 2.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (33 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 12.7 |  |  |  | 12.7 | 26.0 | 12.7 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 11.1 |  |  |  | 11.1 | 23.6 | 11.1 | top, current |  |
| 3 | Don Julio's Band (19325) | 14.2 |  |  |  | 14.2 | 22.5 | 14.2 | top, current | yes |
| 4 | Loop of Lingering Echoes (278433) | 22.4 |  |  |  | 22.4 | 21.9 | 22.4 | top |  |
| 5 | Cutthroat's Signet (272408) | 11.3 |  |  |  | 11.3 | 19.5 | 11.3 | top, guide |  |
| 6 | Warden's Signet of Ferocity (275981) | 10.2 |  |  |  | 10.2 | 18.5 | 10.2 | top |  |
| 7 | Ring of Last Light (278311) | 10.8 |  |  |  | 10.8 | 17.5 | 10.8 | top |  |
| 8 | Watcher's Signet of Ferocity (275976) | 9.1 |  |  |  | 9.1 | 17.5 | 9.1 | top |  |
| 9 | The Uncertain Circle (278945) | 17.3 |  |  |  | 17.3 | 17.2 | 17.2 | top |  |
| 10 | Tarnished Elven Ring (18500) | 8.4 |  |  |  | 8.4 | 16.7 | 8.4 | top, guide |  |
| 11 | Tracker's Signet of Ferocity (275972) | 7.5 |  |  |  | 7.5 | 15.9 | 7.5 | top |  |
| 12 | Blackstone Ring (17713) | 6.4 |  |  |  | 6.4 | 14.8 | 6.4 | top, guide |  |
| 13 | Initiate's Signet of Ferocity (275968) | 6.4 |  |  |  | 6.4 | 14.8 | 6.4 | top, guide |  |
| 14 | Signet of Darkhallow (278981) | 4.3 |  |  |  | 4.3 | 14.5 | 4.3 | top |  |
| 15 | Channeler's Ring (272406) | 5.1 |  |  |  | 5.1 | 13.6 | 5.1 | top, guide |  |
| 16 | Eagle's Head Signet (260217) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top, guide |  |
| 17 | Painweaver Band (13098) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top, guide |  |
| 18 | Dragonslayer's Signet (18403) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 19 | Ring of Demonic Guile (18314) | 4.0 |  |  |  | 4.0 | 12.5 | 4.0 | top, guide |  |
| 20 | Band of the Bound Wyrm (278395) | 1.3 |  |  |  | 1.3 | 12.4 | 1.3 | top |  |
| 21 | Opal Ring of Agility (11980, suffix 358) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top, guide |  |
| 22 | Prismatic Band of Agility (12017, suffix 358) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top, guide |  |
| 23 | Amalgam's Band (22326) | 11.2 |  |  |  | 11.2 | 11.0 | 11.2 | top |  |
| 24 | Drakeclaw Band of Agility (10795, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 25 | Peridot Circle of Agility (11979, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 26 | Vermilion Band of Agility (11992, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 27 | Granite Ring of Agility (12005, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 28 | Jungle Ring of Agility (12016, suffix 267) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 29 | Innervating Band (18701) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 30 | Venomvessel Ring (280015) | 1.1 |  |  |  | 1.1 | 10.5 | 1.1 | guide |  |
| 31 | Jasper Link of Agility (11978, suffix 212) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 35 | Highfeather Bangle (275831) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 146 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.4 | 8.7 |  |  | 18.2 | 18.0 | 18.2 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | top, current | yes |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | top, guide |  |
| 4 | Prism of Duality (278304) | 1.2 |  |  |  | 1.2 | 11.5 | 1.2 | top |  |
| 5 | Rune of the Guard Captain (19120) | 4.5 |  |  |  | 4.5 | 10.4 | 4.5 | top, guide |  |
| 6 | Smolderweb's Eye (13213) | 1.0 |  |  |  | 1.0 | 9.6 | 1.0 | top, guide |  |
| 7 | Behemoth Bones (280065) | 9.2 |  |  |  | 9.2 | 9.0 | 9.2 | top, guide |  |
| 8 | Flamebreak Talisman (280071) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | top, guide |  |
| 9 | Counterattack Lodestone (18537) | 8.1 |  |  |  | 8.1 | 7.9 | 8.1 | top, guide |  |
| 10 | The Hanging Thread (278939) | 8.1 |  |  |  | 8.1 | 7.9 | 8.1 | top |  |
| 11 | Inverted Stopwatch (278975) | 7.8 |  |  |  | 7.8 | 7.9 | 7.8 | top |  |
| 12 | Royal Seal of Eldre'Thalas (18473) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top, guide |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 14 | Infernal Lasso (219345) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 16 | Thaelemaches' Talisman (276337) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 17 | Everlook Pathcarver (274759) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 18 | Cannonball Runner (13382) | 0.5 |  |  |  | 0.5 | 4.8 | 0.5 | top, unvalued: unmodelled use |  |
| 19 | Jewel of the Guard Captain (270225) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |
| 20 | Winds of Tanaris (286556) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top |  |
| 21 | Scalding Flamehoof (280074) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top |  |
| 22 | Smokey's Lighter (13171) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 24 | Hand of Justice (11815) | 3.3 | 0.5 |  |  | 3.8 | 3.7 | 3.8 | top |  |
| 36 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (56 of 1301 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 29.6 |  |  |  | 29.6 | 41.5 | 29.5 | top, top two-hand, current | yes |
| 2 | Strataspike (278614) | 35.0 |  | -0.5 |  | 34.5 | 33.5 | 34.5 | top, top two-hand |  |
| 3 | Sorlandris, Branch of a Thousand Shapes (278477) | 24.0 |  | -4.4 |  | 19.6 | 18.8 | 19.5 | top, top two-hand |  |
| 4 | Beastslayer's Trident (279910) | 20.8 |  | -14.8 |  | 6.0 | 19.0 | 5.9 | top, top two-hand, guide |  |
| 5 | Drazhuul, Harvester of Empires (278678) | 2.8 |  | 2.1 |  | 4.9 | 18.5 | 4.9 | top, top two-hand |  |
| 6 | Treant's Bane (18538) | 19.4 | 4.6 | -12.4 |  | 11.6 | 11.2 | 11.5 | top, top two-hand |  |
| 7 | Flameslash Crescent (280056) | 14.2 |  | -16.7 |  | -2.5 | 10.1 | -2.6 | top, top two-hand |  |
| 8 | Barbarous Blade (18520) | 23.0 |  | -13.2 |  | 9.8 | 9.2 | 9.7 | top, top two-hand, guide |  |
| 9 | Peacemaker (18725) | 24.6 |  | -15.3 |  | 9.3 | 8.7 | 9.2 | top, top two-hand, guide |  |
| 10 | Temerabor, Greatsword of Reckoning (278478) | 8.1 |  | 0.4 |  | 8.5 | 8.2 | 8.5 | top, top two-hand |  |
| 11 | Hexcalibur (278661) | 6.1 |  | 1.8 |  | 7.9 | 7.7 | 7.9 | top, top two-hand |  |
| 12 | Warmonger (13052) | 3.1 |  | -21.0 |  | -17.8 | 7.9 | -17.8 | top |  |
| 13 | Bear Poking Stick (274419) | 25.1 |  | -17.6 |  | 7.4 | 6.6 | 7.4 | top, top two-hand, guide |  |
| 14 | Huntsman's Harpoon (22314) | 22.2 |  | -15.0 |  | 7.2 | 6.4 | 7.1 | top, top two-hand, guide |  |
| 15 | Arcanite Reaper (12784) | 16.8 |  | -11.0 |  | 5.8 | 5.3 | 5.8 | top, guide |  |
| 16 | Gallowsbough (278664) | 23.6 |  | -17.9 |  | 5.7 | 5.2 | 5.7 | top |  |
| 17 | Wyr'raendor, the Rotcleaver (278217) | 1.4 | 3.7 | 0.6 |  | 5.6 | 5.6 | 5.6 | top |  |
| 18 | Dreadforge Retaliator (11931) | 20.8 |  | -15.4 |  | 5.4 | 5.0 | 5.4 | top |  |
| 19 | Soulrip Staff (278229) | 24.5 |  | -19.1 |  | 5.4 | 4.9 | 5.3 | top |  |
| 20 | Ice Barbed Spear (19106) | 16.1 |  | -13.5 |  | 2.6 | 2.0 | 2.6 | top |  |
| 21 | Thorium Poleaxe (250615) | 19.1 |  | -16.9 |  | 2.2 | 1.5 | 2.1 | top |  |
| 22 | Death Striker of Agility (15273, suffix 370) | 20.7 |  | -19.1 |  | 1.5 | 0.8 | 1.5 | top |  |
| 47 | Yjn'raathma, Sword of the Still Wind (278224) | 6.3 |  | -23.1 |  | -16.8 | -7.6 | -16.8 | top one-hand |  |
| 60 | Dal'Rend's Sacred Charge (12940) | 9.6 |  | -26.3 | 6.8 | -9.9 | -10.0 | -9.9 | top one-hand |  |
| 64 | Enchanted Azsharite Felbane Staff (10698) | 10.8 |  | -21.1 |  | -10.3 | -10.6 | -10.3 | unvalued: unmodelled use |  |
| 81 | Deathbringer (17068) | 0.0 | 1.6 | -17.1 |  | -15.5 | -15.5 | -15.5 | top one-hand |  |
| 85 | Darkspear (12802) | 0.0 |  | -16.1 |  | -16.1 | -16.1 | -16.1 | unvalued: unmodelled chance on hit |  |
| 87 | Krol Blade (2244) | 9.8 |  | -26.8 |  | -17.0 | -17.2 | -17.1 | top one-hand |  |
| 92 | Dreadmire Hatchet (278227) | 0.6 |  | -19.4 |  | -18.9 | -18.9 | -18.9 | top one-hand |  |
| 93 | Rumination (278218) | 6.5 |  | -25.6 |  | -19.1 | -19.2 | -19.1 | top one-hand |  |
| 98 | Bagh Nakh (250618) | 9.6 |  | -29.1 |  | -19.5 | -19.9 | -19.6 | top one-hand, guide |  |
| 100 | Teebu's Blazing Longsword (1728) | 0.0 | 1.5 | -21.3 |  | -19.9 | -19.9 | -19.9 | top one-hand |  |
| 105 | Stoneslayer (9418) | 0.0 |  | -20.8 |  | -20.8 | -20.8 | -20.8 | unvalued: unmodelled chance on hit |  |
| 107 | Truesilver Champion (7960) | 0.0 |  | -21.0 |  | -21.0 | -21.0 | -21.0 | unvalued: unmodelled chance on hit |  |
| 111 | Vis'kag the Bloodletter (17075) | 0.0 | 0.5 | -22.4 |  | -21.9 | -21.9 | -21.9 | top one-hand |  |
| 112 | Smoldering Claw (12243) | 0.0 |  | -22.0 |  | -22.0 | -22.0 | -22.0 | unvalued: unmodelled chance on hit |  |
| 114 | Blight (7959) | 0.0 |  | -22.4 |  | -22.4 | -22.4 | -22.4 | unvalued: unmodelled chance on hit |  |
| 115 | Ironwood Blade (279259) | 1.4 |  | -32.5 |  | -31.1 | -22.6 | -31.1 | top one-hand |  |
| 118 | Sprinter's Sword (18410) | 0.0 |  | -23.3 |  | -23.3 | -23.3 | -23.3 | unvalued: unmodelled chance on hit |  |
| 119 | Assassination Blade (13036) | 9.6 |  | -32.9 |  | -23.3 | -23.5 | -23.3 | top one-hand |  |
| 121 | Bleakwood Hew (12769) | 0.5 |  | -24.2 |  | -23.7 | -23.7 | -23.7 | unvalued: unmodelled chance on hit |  |
| 124 | Ribsplitter of Agility (12527, suffix 172) | 10.8 |  | -35.1 |  | -24.2 | -24.6 | -24.3 | guide |  |
| 126 | Dark Iron Sunderer (11607) | 0.0 |  | -24.9 |  | -24.9 | -24.9 | -24.9 | unvalued: unmodelled chance on hit |  |
| 128 | Spire of the Stoneshaper (12532) | 5.0 |  | -30.1 |  | -25.1 | -25.2 | -25.1 | unvalued: unmodelled use |  |
| 147 | Demonfork (12621) | 0.0 |  | -28.5 |  | -28.5 | -28.5 | -28.5 | unvalued: unmodelled chance on hit |  |
| 199 | Heartseeker (12783) | 12.4 |  | -52.8 |  | -40.4 | -40.6 | -40.4 | guide |  |
| 212 | Shadowblade (2163) | 4.7 | 0.9 | -57.4 |  | -51.8 | -43.3 | -51.8 | guide |  |
| 222 | Tooth of the Matriarch (280021) | 12.1 |  | -58.0 |  | -45.9 | -46.3 | -45.9 | guide |  |
| 240 | King Mosh's Tooth (286613) | 11.7 |  | -61.8 |  | -50.1 | -50.5 | -50.2 | guide |  |
| 246 | Eskhandar's Right Claw (18203) | 0.0 | 0.7 | -56.1 | 3.1 | -52.3 | -52.3 | -52.3 | set partner |  |
| 263 | Hurd Smasher (13198) | 0.0 |  | -56.3 |  | -56.3 | -56.3 | -56.3 | unvalued: unmodelled chance on hit |  |
| 272 | Jang'thraze the Protector (9380) | 0.0 |  | -58.2 |  | -58.2 | -58.2 | -58.2 | unvalued: unmodelled use, chance on hit |  |
| 273 | Jang'thraze the Protector (11086) | 0.0 |  | -58.2 |  | -58.2 | -58.2 | -58.2 | unvalued: unmodelled use, chance on hit |  |
| 286 | Silent Fang (13953) | 0.0 |  | -61.1 |  | -61.1 | -61.1 | -61.1 | unvalued: unmodelled chance on hit |  |
| 294 | Enchanted Azsharite Felbane Dagger (10697) | 4.9 |  | -67.9 |  | -63.0 | -63.1 | -63.0 | unvalued: unmodelled use |  |
| 317 | Julie's Dagger (6660) | 0.0 |  | -72.4 |  | -72.4 | -72.4 | -72.4 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Yjn'raathma, Sword of the Still Wind (278224) | 6.3 |  |  |  | 6.3 | 15.5 | 6.3 | top |  |
| 2 | Shadowblade (2163) | 4.7 |  |  |  | 4.7 | 13.1 | 4.7 | top, guide |  |
| 3 | Stormwraith's Talon (278220) | 12.2 |  |  |  | 12.2 | 12.5 | 12.2 | top |  |
| 4 | Secare'alas, Edge of Shattering Skies (278461) | 1.3 |  |  |  | 1.3 | 12.4 | 1.3 | top |  |
| 5 | Heartseeker (12783) | 12.4 |  |  |  | 12.4 | 12.1 | 12.4 | top, guide |  |
| 6 | Tooth of the Matriarch (280021) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top, guide |  |
| 7 | King Mosh's Tooth (286613) | 11.7 |  |  |  | 11.7 | 11.3 | 11.6 | top, guide |  |
| 8 | Bandalar's Grasp (278209) | 1.1 |  |  |  | 1.1 | 10.5 | 1.1 | top |  |
| 9 | Edge of Obsession (278670) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 10 | Amalgamation Splitter (280207) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 11 | Eskhandar's Left Claw (18202) | 7.0 |  |  | 3.1 | 10.1 | 9.9 | 10.1 | top |  |
| 12 | Ironwood Blade (279259) | 1.4 |  |  |  | 1.4 | 9.9 | 1.4 | top |  |
| 13 | Bone Slicing Hatchet (18737) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top |  |
| 14 | Scout's Blade (19542) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top |  |
| 15 | Bagh Nakh (250618) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top, guide |  |
| 16 | Assassination Blade (13036) | 9.6 |  |  |  | 9.6 | 9.4 | 9.6 | top |  |
| 17 | Dawn's Edge (12774) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | top |  |
| 18 | Grove Subjugator's Blade (287034) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | top |  |
| 19 | Kanai's Knife (274383) | 9.4 |  |  |  | 9.4 | 9.0 | 9.3 | top |  |
| 20 | Lefty's Brass Knuckle (22317) | 9.2 |  |  |  | 9.2 | 8.9 | 9.2 | top |  |
| 21 | Tunnelweb Pincer (280085) | 9.2 |  |  |  | 9.2 | 9.0 | 9.2 | top |  |
| 23 | Felstone Reaver of Agility (15239, suffix 173) | 8.9 |  |  |  | 8.9 | 8.6 | 8.8 | top |  |
| 24 | Demon's Claw of Agility (15240, suffix 173) | 8.9 |  |  |  | 8.9 | 8.6 | 8.8 | top |  |
| 25 | Demon Blade of Agility (15246, suffix 173) | 8.9 |  |  |  | 8.9 | 8.6 | 8.8 | top |  |
| 26 | Bloodstrike Dagger of Agility (15247, suffix 173) | 8.9 |  |  |  | 8.9 | 8.6 | 8.8 | top |  |
| 44 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | set partner |  |
| 59 | Enchanted Azsharite Felbane Dagger (10697) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | unvalued: unmodelled use |  |
| 96 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 99 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 109 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (24 of 336 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Buriza-Do Kyanon (278957) | 5.9 |  | 6.0 |  | 11.9 | 11.7 | 11.9 | top | yes |
| 2 | Crystalstring Hornbow (278666) | 4.9 |  | -7.8 |  | -2.9 | 6.4 | -2.9 | top, guide |  |
| 3 | Bloodseeker (19107) | 5.6 |  |  |  | 5.6 | 5.4 | 5.5 | top, current |  |
| 4 | Carapace Spine Crossbow (18738) | 3.7 |  | -1.9 |  | 1.8 | 1.6 | 1.8 | top |  |
| 5 | Deep Jungle Rifle (280020) | 4.3 |  | -9.1 |  | -4.8 | -0.6 | -4.8 | top, guide |  |
| 6 | Blackcrow (12651) | 3.1 |  | -11.4 |  | -8.3 | -0.7 | -8.3 | top |  |
| 7 | Featherstorm Longbow (278219) | 0.0 |  | -1.3 |  | -1.3 | -1.3 | -1.3 | top, guide |  |
| 8 | Dwarven Hand Cannon (2099) | 0.0 | 10.8 | -14.9 |  | -4.1 | -4.1 | -4.1 | top, guide |  |
| 9 | Heartseeking Crossbow (13040) | 6.7 | 2.5 | -15.5 |  | -6.3 | -6.6 | -6.4 | top |  |
| 10 | Crystal Slugthrower (20722) | 5.4 |  | -16.2 |  | -10.8 | -11.0 | -10.8 | top |  |
| 11 | Ancient Bone Bow (18680) | 8.1 |  | -20.1 |  | -12.0 | -12.3 | -12.0 | top, guide |  |
| 12 | Flawless Arcanite Rifle (16007) | 2.3 |  | -14.5 |  | -12.2 | -12.2 | -12.2 | top |  |
| 13 | Willey's Portable Howitzer (13380) | 2.7 |  | -17.9 |  | -15.2 | -15.2 | -15.2 | top |  |
| 14 | Truesight Rifle (280083) | 6.9 |  | -23.6 |  | -16.8 | -16.9 | -16.8 | top |  |
| 15 | Hyper Deluxe Sniper Rifle Mk XVII (279273) | 4.8 |  | -21.7 |  | -16.9 | -17.0 | -16.9 | top |  |
| 16 | Stoneshatter (18388) | 0.0 |  | -16.9 |  | -16.9 | -16.9 | -16.9 | top, guide |  |
| 17 | Escape Plan (287026) | 8.1 |  | -26.4 |  | -18.3 | -18.6 | -18.3 | top |  |
| 18 | Deadwood Boomstick (275296) | 2.2 |  | -22.6 |  | -20.4 | -20.5 | -20.4 | top |  |
| 19 | Precisely Calibrated Boomstick (2100) | 9.9 |  | -30.5 |  | -20.6 | -20.8 | -20.6 | top |  |
| 20 | Hurricane (2824) | 0.0 | 4.4 | -25.7 |  | -21.3 | -21.3 | -21.3 | top |  |
| 30 | Satyr's Bow (18323) | 2.1 |  | -40.0 |  | -37.9 | -29.4 | -37.9 | guide |  |
| 35 | Eaglehorn Long Bow (13023) | 7.4 |  | -38.7 |  | -31.3 | -31.5 | -31.3 | guide |  |
| 37 | Riphook (12653) | 6.0 |  | -38.0 |  | -32.0 | -32.2 | -32.0 | guide |  |
| 42 | Hawkeye Bow of Agility (15296, suffix 168) | 6.7 |  | -40.9 |  | -34.3 | -34.5 | -34.3 | guide |  |

