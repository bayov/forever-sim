# Shortlist: hunter_bm

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `0cd6e0bda4c7d51d4e5f`, in 8m1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.2% (above 8% hit).

Final set: hit 7.2% (below 8% hit).

Weights per point (the six largest):

- current: Crit 9.7174, MeleeHaste 6.8260, Expertise 3.8203, Agility 0.7410, Intellect 0.2963, Hit 0.2211
- below 8% hit: Crit 9.4247, Hit 9.1038, MeleeHaste 5.6570, Expertise 3.4250, Agility 0.7283, Intellect 0.2888
- above 8% hit: Crit 9.7418, MeleeHaste 7.0176, Expertise 4.0529, Agility 0.7409, Hit 0.5014, Intellect 0.2962

## head (36 of 1480 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 28.1 |  |  |  | 28.1 | 39.2 | 28.5 | top |  |
| 2 | Wildstalker's Helm (280898) | 32.6 |  |  | 4.8 | 37.4 | 36.7 | 37.5 | top, current |  |
| 3 | Black Dragonscale Helm (252605) | 36.5 |  |  |  | 36.5 | 35.7 | 36.6 | top, guide |  |
| 4 | Mask of Festering Madness (278237) | 26.1 |  |  |  | 26.1 | 36.2 | 26.4 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 34.5 |  |  |  | 34.5 | 33.4 | 34.8 | top |  |
| 6 | Dragonstalker's Helm (16939) | 34.5 |  |  |  | 34.5 | 33.7 | 34.5 | top |  |
| 7 | Hood of Fractured Halls (278972) | 19.5 |  |  |  | 19.5 | 34.2 | 19.9 | top |  |
| 8 | Beastmaster's Cap (226887) | 21.4 |  |  | 1.8 | 23.2 | 31.7 | 23.4 | top, guide |  |
| 9 | Outlaw's Collar (279253) | 30.1 |  |  |  | 30.1 | 29.4 | 30.2 | top |  |
| 10 | Mask of the Unforgiven (13404) | 10.2 |  |  |  | 10.2 | 27.6 | 10.7 | top, guide |  |
| 11 | Backwood Helm (18421) | 26.8 |  |  |  | 26.8 | 26.1 | 26.8 | top, guide |  |
| 12 | Howling Peak Helm (279515) | 26.2 |  |  |  | 26.2 | 25.7 | 26.2 | top |  |
| 13 | Hood of Twisted Renewal (278247) | 26.0 |  |  |  | 26.0 | 25.2 | 26.0 | top |  |
| 14 | Tempestwing Circlet (278280) | 22.9 |  |  |  | 22.9 | 22.2 | 22.9 | top |  |
| 15 | Dinofrill Casque (280019) | 22.3 |  |  |  | 22.3 | 21.8 | 22.3 | top, guide |  |
| 16 | Deathmaw's Guise (282049) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 17 | Beaststalker's Cap (16677) | 18.7 |  |  | 2.6 | 21.3 | 20.9 | 21.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Starsong Circlet (278457) | 5.0 |  |  |  | 5.0 | 20.9 | 5.5 | top |  |
| 19 | Adventurer's Bandana of Agility (10261, suffix 370) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top |  |
| 20 | Masterwork Circlet of Agility (10272, suffix 370) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top |  |
| 21 | Supreme Crown of Agility (15439, suffix 370) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top, guide |  |
| 22 | Triumphant Skullcap of Agility (15684, suffix 370) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top, guide |  |
| 23 | Crown of Tyranny (13359) | 20.2 |  |  |  | 20.2 | 19.7 | 20.2 | top |  |
| 24 | Moon Guard Warhelm (278524) | 20.1 |  |  |  | 20.1 | 19.6 | 20.1 | conditional |  |
| 43 | Shadowcraft Cap (16707) | 15.1 |  |  | 2.6 | 17.7 | 17.5 | 17.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Phantomspeaker Mask (278450) | 16.8 |  |  |  | 16.8 | 16.4 | 16.9 | conditional |  |
| 75 | Savage Gladiator Helm (11729) | 9.3 |  |  | 3.7 | 13.0 | 12.8 | 13.0 | set partner |  |
| 81 | Defias Enforcer's Mask (287019) | 11.7 |  |  |  | 11.7 | 11.1 | 11.9 | unvalued: set not in the sim |  |
| 103 | Magister's Crown (16686) | 8.9 |  |  | 0.0 | 8.9 | 8.7 | 8.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Wildheart Cowl (16720) | 6.2 |  |  | 2.6 | 8.8 | 8.7 | 8.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 7.4 |  |  | 0.0 | 7.4 | 7.2 | 7.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 112 | Coif of Elements (16667) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Crown (16693) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Mask (16698) | 6.8 |  |  | 0.0 | 6.8 | 6.6 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 175 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 533 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 25.8 |  |  |  | 25.8 | 24.8 | 26.1 | top, current |  |
| 2 | Onyxia Tooth Pendant (18404) | 15.1 |  |  |  | 15.1 | 23.6 | 15.4 | top |  |
| 3 | Hunter's Trophy (278980) | 9.2 |  |  |  | 9.2 | 23.3 | 9.7 | top, conditional |  |
| 4 | Skywarden Pendant (278298) | 14.7 |  |  |  | 14.7 | 23.3 | 15.0 | top |  |
| 5 | Seed of Unreason (278271) | 21.8 |  |  |  | 21.8 | 21.2 | 21.9 | top |  |
| 6 | Eskhandar's Collar (18205) | 15.5 |  |  | 3.2 | 18.7 | 18.3 | 18.7 | top |  |
| 7 | Mark of Fordring (15411) | 16.5 |  |  |  | 16.5 | 16.1 | 16.6 | top, guide |  |
| 8 | Pendant of Celerity (22340) | 7.6 |  |  |  | 7.6 | 16.4 | 7.9 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 6.5 |  |  |  | 6.5 | 15.3 | 6.8 | top, guide |  |
| 10 | Amulet of the Darkmoon (19491) | 14.5 |  |  |  | 14.5 | 14.3 | 14.5 | top, guide |  |
| 11 | Star of Mystaria (12103) | 2.4 |  |  |  | 2.4 | 13.9 | 2.7 | top, guide |  |
| 12 | Prismatic Pendant of Agility (12048, suffix 358) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top, guide |  |
| 13 | Horn of Ve'han (275736) | 0.3 |  |  |  | 0.3 | 11.8 | 0.7 | top |  |
| 14 | King's Covenant (278495) | 2.0 |  |  |  | 2.0 | 11.7 | 2.3 | top |  |
| 15 | Tempest Talisman (18317) | 11.5 |  |  |  | 11.5 | 11.2 | 11.5 | top |  |
| 16 | Nacreous Shell Necklace (22403) | 2.6 |  |  |  | 2.6 | 11.4 | 2.9 | top |  |
| 17 | Vermilion Necklace of Agility (12027, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 18 | Granite Necklace of Agility (12036, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 19 | Jungle Necklace of Agility (12046, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 20 | Evil Eye Pendant (18381) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 21 | Scout's Medallion (19534) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 22 | Maelstrom's Tendril (19619) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | top |  |
| 23 | Riptide Pendant (278933) | 10.5 |  |  |  | 10.5 | 10.2 | 10.5 | top |  |
| 24 | Quicksilver Pendant of Agility (12026, suffix 212) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 25 | Obsidian Pendant of Agility (12035, suffix 212) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 26 | Swamp Pendant of Agility (12045, suffix 212) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 27 | Shockseed Amulet (278546) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top |  |
| 41 | Imperial Jewel (11933) | 8.4 |  |  |  | 8.4 | 8.2 | 8.4 | guide |  |
| 57 | Demon Worshipper's Necklace (287035) | 3.9 |  |  |  | 3.9 | 3.8 | 3.9 | conditional |  |
| 66 | Courier's Clasp (279833) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | conditional |  |
| 86 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (39 of 1275 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildstalker's Spaulders (280897) | 31.5 |  |  | 4.8 | 36.3 | 35.6 | 36.3 | top, current |  |
| 2 | Wildstalker's Spaulders (273902) | 27.8 |  |  | 4.8 | 32.6 | 32.0 | 32.6 | top |  |
| 3 | Darkspear Pauldrons (272105) | 29.7 |  |  |  | 29.7 | 29.1 | 29.7 | top |  |
| 4 | Darkspear Epaulets (272106) | 29.7 |  |  |  | 29.7 | 29.1 | 29.7 | top, guide |  |
| 5 | Spaulders of the King's Hunt (278410) | 18.8 |  |  |  | 18.8 | 28.2 | 19.1 | top, conditional |  |
| 6 | Defiler's Leather Shoulders (20194) | 21.2 |  |  | 3.2 | 24.4 | 24.0 | 24.4 | top |  |
| 7 | Deepburn Mantle (278946) | 10.0 |  |  |  | 10.0 | 23.1 | 10.5 | top |  |
| 8 | Defiler's Chain Pauldrons (20158) | 19.9 |  |  | 3.2 | 23.0 | 22.7 | 23.0 | top |  |
| 9 | Skullforged Pauldrons (278925) | 22.2 |  |  |  | 22.2 | 21.8 | 22.2 | top |  |
| 10 | Spaulders of Lost Paths (278421) | 13.6 |  |  |  | 13.6 | 22.2 | 13.8 | top |  |
| 11 | Auroral Epaulets (278607) | 3.4 |  |  |  | 3.4 | 22.0 | 4.0 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 16.3 |  |  | 2.6 | 19.0 | 20.5 | 19.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Defiler's Lizardhide Shoulders (20175) | 20.3 |  |  | 0.0 | 20.4 | 19.9 | 20.4 | top |  |
| 14 | Pauldrons of the Hollow God (278431) | 6.9 |  |  |  | 6.9 | 20.0 | 7.3 | top |  |
| 15 | Truestrike Shoulders (12927) | 6.6 |  |  |  | 6.6 | 19.8 | 7.1 | top, guide |  |
| 16 | Twin Fang Mantle (278660) | 14.6 |  |  |  | 14.6 | 18.8 | 14.7 | top |  |
| 17 | Hermit's Pauldron (275737) | 7.1 |  |  |  | 7.1 | 18.5 | 7.5 | top |  |
| 18 | Dreamless Sky Epaulets (278441) | 5.9 |  |  |  | 5.9 | 18.2 | 6.3 | top |  |
| 19 | Stratholme Militia Shoulderguard (18742) | 18.1 |  |  |  | 18.1 | 17.8 | 18.1 | top, guide |  |
| 20 | Bone Golem Shoulders (18686) | 17.6 |  |  |  | 17.6 | 17.3 | 17.6 | top, guide |  |
| 21 | Spaulders of the Unseen (13116) | 17.5 |  |  |  | 17.5 | 17.2 | 17.5 | top, guide |  |
| 22 | Spritewing Mantle (278263) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | top |  |
| 23 | Wyrmtongue Shoulders (13358) | 17.0 |  |  |  | 17.0 | 16.8 | 17.0 | top, guide |  |
| 24 | Black Dragonscale Shoulders (15051) | 10.5 |  |  | 6.4 | 16.9 | 16.7 | 16.9 | top, guide |  |
| 26 | Sunken Spaulders (278442) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 27 | Defiler's Mail Pauldrons (20203) | 13.0 |  |  | 3.2 | 16.1 | 15.9 | 16.1 | top |  |
| 31 | Adventurer's Shoulders of Agility (10263, suffix 363) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 34 | Magnificent Shoulders of Agility (15677, suffix 363) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 37 | Beastmaster's Mantle (226884) | 13.2 |  |  | 1.8 | 14.9 | 14.7 | 14.9 | guide |  |
| 51 | Savage Gladiator Shoulders (277117) | 0.7 |  |  | 3.7 | 4.5 | 13.3 | 4.7 | set partner |  |
| 54 | Beaststalker's Mantle (16679) | 10.2 |  |  | 2.6 | 12.9 | 12.7 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Defias Enforcer's Shoulderpads (276741) | 12.2 |  |  |  | 12.2 | 11.9 | 12.2 | unvalued: set not in the sim |  |
| 69 | Stormshroud Shoulders (15058) | 9.7 |  |  | 1.0 | 10.7 | 10.4 | 10.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 93 | Wildheart Spaulders (16718) | 5.3 |  |  | 2.6 | 8.0 | 7.8 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Mantle (16689) | 6.5 |  |  | 0.0 | 6.5 | 6.4 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Mantle (16695) | 6.2 |  |  | 0.0 | 6.2 | 6.1 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Pauldrons of Elements (16669) | 5.0 |  |  | 0.0 | 5.0 | 4.9 | 5.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Dreadmist Mantle (16701) | 4.4 |  |  | 0.0 | 4.4 | 4.3 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (25 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 14.1 |  |  | 3.2 | 17.4 | 25.8 | 17.7 | top, current |  |
| 2 | Omenfur Pelt (278962) | 13.6 |  |  |  | 13.6 | 24.9 | 14.0 | top |  |
| 3 | Phantom Commander Cloak (278259) | 19.7 |  |  |  | 19.7 | 19.3 | 19.7 | top |  |
| 4 | Drape of the Black Thorn (278215) | 17.1 |  |  |  | 17.1 | 16.6 | 17.1 | top |  |
| 5 | Drape of the Black March (278917) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top |  |
| 6 | Cape of the Black Baron (13340) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top, guide |  |
| 7 | Howler's Furs (272414) | 7.6 |  |  |  | 7.6 | 16.3 | 7.9 | top, guide |  |
| 8 | Cloak of the Unerring (278412) | 6.1 |  |  |  | 6.1 | 14.9 | 6.4 | top |  |
| 9 | Astral Veil (278539) | 3.2 |  |  |  | 3.2 | 12.9 | 3.5 | top |  |
| 10 | Heliotrope Cloak (18496) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 11 | Deathguard's Cloak (20068) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 12 | Shifting Cloak (18511) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top, guide |  |
| 13 | Shroud of Bygone Thrones (278514) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top, guide |  |
| 15 | Windserpent Scaled Cloak (284866) | 7.5 |  |  |  | 7.5 | 11.8 | 7.7 | top |  |
| 16 | Arcanoweave Cloak (272411) | 2.6 |  |  |  | 2.6 | 11.4 | 2.9 | top |  |
| 17 | Dark Phantom Cape (13122) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top, guide |  |
| 18 | Mighty Cloak of Agility (10148, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 19 | Mercurial Cloak of Agility (10159, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 20 | Master's Cloak of Agility (10249, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 21 | Adventurer's Cape of Agility (10258, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 22 | Masterwork Cape of Agility (10267, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 23 | Blisterbane Wrap (12552) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top, guide |  |
| 24 | Supreme Cape of Agility (15437, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top, guide |  |
| 25 | Triumphant Cloak of Agility (15681, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |

## chest (37 of 1812 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 32.8 |  |  |  | 32.8 | 49.7 | 33.6 | top |  |
| 2 | Dawn Armor (252483) | 37.4 |  |  |  | 37.4 | 45.5 | 37.7 | top, guide |  |
| 3 | Wildstalker's Breastplate (280896) | 36.2 |  |  | 4.8 | 41.0 | 40.3 | 41.1 | top, current |  |
| 4 | Cuirass of the Broken Oath (278275) | 39.9 |  |  |  | 39.9 | 39.0 | 39.9 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 29.2 |  |  |  | 29.2 | 37.4 | 29.5 | top |  |
| 6 | Tunic of the Restless (278449) | 23.3 |  |  |  | 23.3 | 34.4 | 23.6 | top, conditional |  |
| 7 | Beastmaster's Tunic (226886) | 32.1 |  |  | 1.8 | 33.9 | 33.1 | 33.9 | top, guide |  |
| 8 | Wildfang Chainmail (278544) | 23.8 |  |  |  | 23.8 | 32.2 | 24.1 | top, conditional |  |
| 9 | Breastplate of Bloodthirst (12757) | 22.5 |  |  |  | 22.5 | 31.0 | 22.8 | top |  |
| 10 | Savage Gladiator Chain (11726) | 25.7 |  |  | 3.7 | 29.4 | 28.8 | 29.4 | top, guide |  |
| 11 | Shadowcraft Tunic (16721) | 19.4 |  |  | 2.6 | 22.1 | 28.8 | 22.3 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Furbolg Rib Protector (280084) | 15.2 |  |  |  | 15.2 | 28.2 | 15.6 | top, guide |  |
| 13 | Warhide Vest (278973) | 28.0 |  |  |  | 28.0 | 27.5 | 28.0 | top, conditional |  |
| 14 | Ogre Forged Hauberk (18530) | 27.3 |  |  |  | 27.3 | 26.7 | 27.3 | top, guide |  |
| 15 | Onyxia Scale Breastplate (15141) | 25.7 |  |  |  | 25.7 | 25.1 | 25.7 | top |  |
| 16 | Atal'ai Breastplate of Agility (10784, suffix 368) | 25.0 |  |  |  | 25.0 | 24.6 | 25.0 | top, guide |  |
| 17 | Timbermaw Tunic (252484) | 24.6 |  |  |  | 24.6 | 24.0 | 24.6 | top |  |
| 18 | Beaststalker's Tunic (16674) | 19.8 |  |  | 2.6 | 22.4 | 22.0 | 22.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Robe of Withered Boughs (278236) | 4.0 |  |  |  | 4.0 | 21.7 | 4.6 | top |  |
| 21 | Mercurial Breastplate of Agility (10157, suffix 371) | 21.5 |  |  |  | 21.5 | 21.1 | 21.5 | top |  |
| 22 | Adventurer's Tunic of Agility (10264, suffix 371) | 21.5 |  |  |  | 21.5 | 21.1 | 21.5 | top |  |
| 23 | Masterwork Breastplate of Agility (10266, suffix 371) | 21.5 |  |  |  | 21.5 | 21.1 | 21.5 | top |  |
| 32 | Stormshroud Armor (15056) | 19.4 |  |  | 1.0 | 20.4 | 19.9 | 20.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Black Dragonscale Breastplate (15050) | 13.1 |  |  | 6.4 | 19.6 | 19.2 | 19.6 | guide |  |
| 42 | Blightbark Hauberk (278251) | 4.5 |  |  |  | 4.5 | 18.6 | 5.0 | conditional |  |
| 59 | Defias Enforcer's Chest (287020) | 16.9 |  |  |  | 16.9 | 16.6 | 16.9 | unvalued: set not in the sim |  |
| 60 | Cadaverous Armor (14637) | 15.8 |  |  | 0.9 | 16.6 | 16.2 | 16.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 90 | Bloodmail Hauberk (14611) | 5.0 |  |  | 3.6 | 8.6 | 8.5 | 8.6 | set partner |  |
| 91 | Wildheart Vest (16706) | 5.9 |  |  | 2.6 | 8.6 | 8.4 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Magister's Robes (16688) | 8.3 |  |  | 0.0 | 8.3 | 8.1 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Vest of Unshackled Beasts (278541) | 7.6 |  |  |  | 7.6 | 7.4 | 7.6 | conditional |  |
| 99 | Devout Robe (16690) | 7.1 |  |  | 0.0 | 7.1 | 6.9 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Robe (16700) | 6.7 |  |  | 0.0 | 6.7 | 6.5 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Vest of Elements (16666) | 6.2 |  |  | 0.0 | 6.2 | 6.1 | 6.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | The Postmaster's Tunic (13388) | 5.9 |  |  | 0.0 | 5.9 | 5.8 | 5.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 220 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 234 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 1119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 14.4 |  |  |  | 14.4 | 27.5 | 14.8 | top |  |
| 2 | Kindred Bands (278499) | 17.6 |  |  |  | 17.6 | 26.1 | 17.8 | top, current |  |
| 3 | Destructive Bindings (278948) | 16.5 |  |  |  | 16.5 | 24.8 | 17.0 | top |  |
| 4 | Stillwind's Bindings (278502) | 11.3 |  |  |  | 11.3 | 20.0 | 11.6 | top |  |
| 5 | Bands of the Abyss (278435) | 16.8 |  |  |  | 16.8 | 16.5 | 16.8 | top, conditional |  |
| 6 | Beastmaster's Bindings (226885) | 13.9 |  |  | 1.8 | 15.7 | 15.4 | 15.7 | top, guide |  |
| 7 | Marksman Bands (18296) | 8.9 | 6.4 |  |  | 15.3 | 15.2 | 15.3 | top, guide |  |
| 8 | Sky-Shorn Bracers (278473) | 15.0 |  |  |  | 15.0 | 14.7 | 15.0 | top, conditional |  |
| 9 | Forest Stalker's Bracers (19587) | 14.6 |  |  |  | 14.6 | 14.3 | 14.6 | top |  |
| 10 | Slashclaw Bracers (13211) | 5.4 |  |  |  | 5.4 | 14.2 | 5.7 | top, guide |  |
| 11 | Beaststalker's Bindings (16681) | 11.1 |  |  | 2.6 | 13.7 | 13.6 | 13.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Shadowcraft Bracers (16710) | 11.1 |  |  | 2.6 | 13.7 | 13.6 | 13.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Bracers of the Eclipse (18375) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top, guide |  |
| 14 | Satyrhide Armbands (270125) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top, guide |  |
| 15 | Forest Stalker's Bracers (19589) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 16 | Windtalker's Wristguards (19582) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | top |  |
| 17 | Bracers of Unending Watch (278978) | 11.9 |  |  |  | 11.9 | 10.3 | 12.1 | top |  |
| 18 | Dreamsap Wristguards (278542) | 3.2 |  |  |  | 3.2 | 12.0 | 3.5 | top |  |
| 19 | Vambraces of Echoing Stone (279494) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 20 | Deepfury Bracers (13120) | 11.3 |  |  |  | 11.3 | 11.1 | 11.3 | top |  |
| 24 | Adventurer's Bracers of Agility (10256, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 27 | Cinderhide Armsplints of Agility (11764, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 67 | Wildheart Bracers (16714) | 4.7 |  |  | 2.6 | 7.3 | 7.2 | 7.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Bindings of Elements (16671) | 2.4 |  |  | 0.0 | 2.4 | 5.0 | 2.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Bindings (16683) | 4.2 |  |  | 0.0 | 4.2 | 4.1 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Bracers (16703) | 3.3 |  |  | 0.0 | 3.3 | 3.2 | 3.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Bracers (16697) | 2.4 |  |  | 0.0 | 2.4 | 2.3 | 2.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (38 of 1402 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 33.6 |  |  |  | 33.6 | 32.8 | 33.6 | top |  |
| 2 | Wildstalker's Gauntlets (280893) | 26.0 |  |  | 4.8 | 30.8 | 30.2 | 30.8 | top, current | yes |
| 3 | Wildstalker's Gauntlets (273901) | 22.9 |  |  | 4.8 | 27.7 | 27.2 | 27.7 | top |  |
| 4 | Gloves of Stolen Divinity (280209) | 26.6 |  |  |  | 26.6 | 26.0 | 26.6 | top |  |
| 5 | Songwood Grasps (278941) | 10.9 |  |  |  | 10.9 | 26.5 | 11.5 | top |  |
| 6 | Grips of Tortured Worlds (278923) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 7 | Legionmaster's Handgrips (278988) | 10.6 |  |  |  | 10.6 | 20.9 | 11.0 | top |  |
| 8 | Raider Gloves (272099) | 20.5 |  |  |  | 20.5 | 20.2 | 20.5 | top, guide |  |
| 9 | Felclaw Gauntlets (278655) | 20.5 |  |  |  | 20.5 | 20.1 | 20.4 | top, conditional |  |
| 10 | Voone's Vice Grips (13963) | 7.0 |  |  |  | 7.0 | 20.2 | 7.4 | top, guide |  |
| 11 | Gauntlets of Accuracy (18349) | 11.3 |  |  |  | 11.3 | 20.0 | 11.6 | top, guide |  |
| 12 | Mourning Handguards (279257) | 19.7 |  |  |  | 19.7 | 19.3 | 19.7 | top |  |
| 13 | Stormshroud Gloves (21278) | 9.9 |  |  | 1.0 | 10.9 | 19.5 | 11.2 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 14 | Gordok's Gloves (18368) | 19.3 |  |  |  | 19.3 | 18.9 | 19.4 | top |  |
| 15 | Gloves of Distant Self (278971) | 19.3 |  |  |  | 19.3 | 18.8 | 19.4 | top |  |
| 16 | Godhunter Grips (278390) | 15.0 |  |  |  | 15.0 | 19.2 | 15.1 | top, conditional |  |
| 17 | Raider Gloves (272100) | 17.5 |  |  |  | 17.5 | 17.2 | 17.5 | top |  |
| 18 | Devilsaur Gauntlets (15063) | 17.1 |  |  | 0.2 | 17.3 | 16.8 | 17.3 | top, guide |  |
| 19 | Bloodmail Gauntlets (14615) | 13.2 |  |  | 3.6 | 16.8 | 16.4 | 16.9 | top |  |
| 20 | Gauntlets of Deftness (22410) | 16.6 |  |  |  | 16.6 | 16.3 | 16.6 | top |  |
| 21 | Talons of the Iron Raven (279503) | 16.0 |  |  |  | 16.0 | 15.0 | 16.4 | top |  |
| 22 | Beaststalker's Gloves (16676) | 13.3 |  |  | 2.6 | 16.0 | 15.7 | 16.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Gloves of Unbound Thought (279485) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 25 | Adventurer's Gloves of Agility (10260, suffix 363) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 26 | Masterwork Gauntlets of Agility (10268, suffix 363) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 27 | Supreme Gloves of Agility (15438, suffix 363) | 15.6 |  |  |  | 15.6 | 15.3 | 15.6 | top |  |
| 31 | Beastmaster's Gauntlets (226883) | 13.3 |  |  | 1.8 | 15.1 | 14.8 | 15.1 | guide |  |
| 42 | Savage Gladiator Grips (11730) | 10.5 |  |  | 3.7 | 14.2 | 14.0 | 14.2 | set partner |  |
| 53 | Shadowcraft Gloves (16712) | 10.8 |  |  | 2.6 | 13.4 | 13.2 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Vaelorian's Clutches (278264) | 13.1 |  |  |  | 13.1 | 12.8 | 13.0 | conditional |  |
| 70 | Cadaverous Gloves (14640) | 11.6 |  |  | 0.9 | 12.4 | 12.1 | 12.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 78 | Dreadmist Wraps (16705) | 2.9 |  |  | 0.0 | 2.9 | 11.7 | 3.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Gauntlets of Elements (16672) | 3.2 |  |  | 0.0 | 3.2 | 11.1 | 3.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Gemcutter's Grips (278918) | 10.7 |  |  |  | 10.7 | 10.4 | 10.7 | conditional |  |
| 113 | Wildheart Gloves (16717) | 2.7 |  |  | 2.6 | 5.3 | 5.2 | 5.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Gloves (16684) | 4.2 |  |  | 0.0 | 4.2 | 4.0 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Devout Gloves (16692) | 3.0 |  |  | 0.0 | 3.0 | 2.9 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Trueaim Gauntlets (13255) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## waist (32 of 1287 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 31.6 |  |  |  | 31.6 | 39.8 | 31.9 | top, current | yes |
| 2 | Darklash Girdle (278951) | 30.5 |  |  |  | 30.5 | 29.8 | 30.5 | top |  |
| 3 | Lover's Guile (278965) | 16.4 |  |  |  | 16.4 | 26.7 | 16.7 | top |  |
| 4 | Belt of Endless Marches (278256) | 24.5 |  |  |  | 24.5 | 24.0 | 24.5 | top |  |
| 5 | Marksman's Girdle (22232) | 15.8 |  |  |  | 15.8 | 24.4 | 16.1 | top, guide |  |
| 6 | Ranger's Belt (272397) | 21.9 |  |  |  | 21.9 | 21.5 | 21.9 | top, guide |  |
| 7 | Defiler's Chain Girdle (20150) | 18.6 |  |  | 3.2 | 21.8 | 21.3 | 21.9 | top, guide |  |
| 8 | Defiler's Leather Girdle (20190) | 18.6 |  |  | 3.2 | 21.8 | 21.3 | 21.9 | top |  |
| 9 | Warpwood Binding (18393) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top, guide |  |
| 10 | Cord of Ancient Burden (278497) | 19.6 |  |  |  | 19.6 | 19.2 | 19.6 | top |  |
| 11 | Sash of the Grand Hunt (22207) | 12.9 | 6.2 |  |  | 19.1 | 18.9 | 19.1 | top, guide |  |
| 12 | Defiler's Mail Girdle (20195) | 14.8 |  |  | 3.2 | 17.9 | 17.5 | 18.0 | top |  |
| 13 | Winterhide Cinch (278616) | 17.6 |  |  |  | 17.6 | 16.8 | 17.8 | top |  |
| 14 | Wildkeeper's Cord (278204) | 3.6 |  |  |  | 3.6 | 16.8 | 4.0 | top |  |
| 15 | Beastmaster's Belt (226888) | 14.8 |  |  | 1.8 | 16.6 | 16.3 | 16.6 | top, guide |  |
| 16 | Belt of the Trickster (22325) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | top, guide |  |
| 17 | Girdle of Soothing Winds (278295) | 15.9 |  |  |  | 15.9 | 15.5 | 16.0 | top |  |
| 18 | Bloodmail Belt (14614) | 12.1 |  |  | 3.6 | 15.8 | 15.5 | 15.8 | top |  |
| 19 | Grovemender's Cinch (278392) | 15.3 |  |  |  | 15.3 | 14.9 | 15.4 | top |  |
| 20 | Defiler's Chain Girdle (20151) | 15.0 |  |  |  | 15.0 | 14.5 | 15.0 | top |  |
| 21 | Defiler's Leather Girdle (20193) | 15.0 |  |  |  | 15.0 | 14.5 | 15.0 | top |  |
| 28 | Defiler's Lizardhide Girdle (20171) | 14.8 |  |  | 0.0 | 14.8 | 14.4 | 14.8 | set partner |  |
| 30 | Clutch of Andros (13956) | 5.9 |  |  |  | 5.9 | 14.6 | 6.1 | top |  |
| 36 | Webwoven Sash (278659) | 5.0 |  |  |  | 5.0 | 13.7 | 5.2 | conditional |  |
| 37 | Shadowcraft Belt (16713) | 10.8 |  |  | 2.6 | 13.4 | 13.2 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Beaststalker's Belt (16680) | 10.4 |  |  | 2.6 | 13.1 | 12.9 | 13.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Cadaverous Belt (14636) | 10.5 |  |  | 0.9 | 11.4 | 11.1 | 11.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 92 | Wildheart Belt (16716) | 5.0 |  |  | 2.6 | 7.7 | 7.5 | 7.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Belt (16685) | 6.4 |  |  | 0.0 | 6.4 | 6.2 | 6.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Belt (16696) | 5.9 |  |  | 0.0 | 5.9 | 5.8 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Cord of Elements (16673) | 5.8 |  |  | 0.0 | 5.8 | 5.6 | 5.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Dreadmist Belt (16702) | 4.3 |  |  | 0.0 | 4.3 | 4.2 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1570 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Borrowed Flesh (278436) | 44.9 |  |  |  | 44.9 | 44.0 | 45.0 | top, current | yes |
| 2 | Outrider's Chain Leggings (22673) | 35.9 |  |  |  | 35.9 | 44.0 | 36.2 | top |  |
| 3 | Wildstalker's Legguards (280895) | 33.3 |  |  | 4.8 | 38.1 | 37.3 | 38.1 | top |  |
| 4 | Wildstalker's Legguards (273900) | 29.9 |  |  | 4.8 | 34.7 | 34.0 | 34.7 | top, guide |  |
| 5 | Dusksong Dungarees (278294) | 33.9 |  |  |  | 33.9 | 32.9 | 34.2 | top |  |
| 6 | Prestor's Stride (278553) | 23.9 |  |  |  | 23.9 | 32.4 | 24.2 | top, conditional |  |
| 7 | Plaguehound Leggings (18736) | 22.5 |  |  |  | 22.5 | 31.0 | 22.7 | top, guide |  |
| 8 | Outrider's Leather Pants (22740) | 30.5 |  |  |  | 30.5 | 29.8 | 30.5 | top |  |
| 9 | Nightsaber Leggings (279488) | 21.0 |  |  |  | 21.0 | 29.5 | 21.2 | top |  |
| 10 | Dreadspun Legwraps (278934) | 13.0 |  |  |  | 13.0 | 26.0 | 13.5 | top |  |
| 11 | Beastmaster's Pants (226882) | 24.0 |  |  | 1.8 | 25.8 | 25.3 | 25.8 | top, guide |  |
| 12 | Legguards of the Chromatic Defier (12903) | 25.5 |  |  |  | 25.5 | 25.0 | 25.5 | top, guide |  |
| 13 | Beaststalker's Pants (16678) | 22.5 |  |  | 2.6 | 25.1 | 24.7 | 25.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Blademaster Leggings (12963) | 16.2 |  |  |  | 16.2 | 24.7 | 16.5 | top, guide |  |
| 15 | Leggings of Destruction (18524) | 23.9 |  |  |  | 23.9 | 23.4 | 24.0 | top |  |
| 16 | Defias Enforcer's Legguards (276746) | 15.0 |  |  |  | 15.0 | 23.7 | 15.3 | top, guide: set not in the sim |  |
| 17 | Miststalker Leggings (278414) | 23.0 |  |  |  | 23.0 | 22.3 | 23.0 | top |  |
| 18 | Leggings of the White Summit (278319) | 11.0 |  |  |  | 11.0 | 22.2 | 11.4 | top |  |
| 19 | Devilsaur Leggings (15062) | 21.8 |  |  | 0.2 | 22.0 | 21.4 | 22.0 | top, guide |  |
| 20 | Adventurer's Legguards of Agility (10262, suffix 371) | 21.5 |  |  |  | 21.5 | 21.1 | 21.5 | top |  |
| 21 | Masterwork Legplates of Agility (10273, suffix 371) | 21.5 |  |  |  | 21.5 | 21.1 | 21.5 | top |  |
| 22 | Shadowcraft Pants (16709) | 18.5 |  |  | 2.6 | 21.2 | 20.8 | 21.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Grand Legguards of Agility (15194, suffix 370) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top |  |
| 28 | Magnificent Leggings of Agility (15676, suffix 370) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top |  |
| 31 | Black Dragonscale Leggings (15052) | 14.2 |  |  | 6.4 | 20.6 | 20.3 | 20.6 | guide |  |
| 32 | Stormshroud Pants (15057) | 19.4 |  |  | 1.0 | 20.4 | 19.9 | 20.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Bloodmail Legguards (14612) | 14.0 |  |  | 3.6 | 17.7 | 17.4 | 17.7 | set partner |  |
| 55 | Savage Gladiator Leggings (11728) | 13.9 |  |  | 3.7 | 17.6 | 17.4 | 17.6 | set partner |  |
| 62 | Infernal Trickster Leggings (17754) | 17.2 | -0.2 |  |  | 17.0 | 16.7 | 17.0 | guide |  |
| 73 | Legguards of Bitter Cold (278611) | 15.9 |  |  |  | 15.9 | 15.5 | 16.0 | conditional |  |
| 85 | Cadaverous Leggings (14638) | 13.7 |  |  | 0.9 | 14.5 | 14.2 | 14.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 95 | Kaldorei Resistance Leggings (278511) | 13.2 |  |  |  | 13.2 | 12.9 | 13.2 | conditional |  |
| 97 | Magister's Leggings (16687) | 4.7 |  |  | 0.0 | 4.7 | 12.5 | 4.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Wildheart Kilt (16719) | 4.7 |  |  | 2.6 | 7.3 | 7.2 | 7.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | The Postmaster's Trousers (13389) | 5.9 |  |  | 0.0 | 5.9 | 5.8 | 5.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 135 | Kilt of Elements (16668) | 4.8 |  |  | 0.0 | 4.8 | 4.6 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Skirt (16694) | 4.5 |  |  | 0.0 | 4.5 | 4.3 | 4.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Dreadmist Leggings (16699) | 4.2 |  |  | 0.0 | 4.2 | 4.0 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1314 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildstalker's Greaves (280894) | 26.1 |  |  | 4.8 | 30.9 | 40.1 | 31.2 | top, current | yes |
| 2 | Boots of Emerald Lightning (278444) | 22.2 |  |  |  | 22.2 | 32.4 | 22.5 | top |  |
| 3 | Stillwater Striders (278930) | 29.0 |  |  |  | 29.0 | 28.4 | 29.0 | top, conditional |  |
| 4 | Pulsewalker Boots (278919) | 27.5 |  |  |  | 27.5 | 26.9 | 27.5 | top, conditional |  |
| 5 | Wildstalker's Greaves (273903) | 14.3 |  |  | 4.8 | 19.1 | 26.8 | 19.3 | top |  |
| 6 | Foreststalker Treads (278480) | 25.3 |  |  |  | 25.3 | 24.7 | 25.3 | top |  |
| 7 | Windreaver Greaves (13967) | 16.2 |  |  |  | 16.2 | 24.8 | 16.5 | top, guide |  |
| 8 | Grovewalker Treads (278211) | 15.5 |  |  |  | 15.5 | 24.1 | 15.8 | top |  |
| 9 | Boots of Hidden Tracks (278503) | 22.2 |  |  |  | 22.2 | 21.9 | 22.2 | top |  |
| 10 | Bloodmail Boots (14616) | 9.5 |  |  | 3.6 | 13.2 | 21.9 | 13.4 | top |  |
| 11 | Summitrider Footpads (278274) | 4.9 |  |  |  | 4.9 | 21.6 | 5.4 | top |  |
| 12 | Beastmaster's Treads (226881) | 19.9 |  |  | 1.8 | 21.6 | 21.3 | 21.6 | top, guide |  |
| 13 | Shadowcraft Boots (16711) | 15.6 |  |  | 2.6 | 18.3 | 20.7 | 18.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Beaststalker's Boots (16675) | 16.5 |  |  | 2.6 | 19.1 | 18.8 | 19.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Apprentice's Protective Treads (280078) | 17.9 |  |  |  | 17.9 | 17.4 | 17.9 | top, guide |  |
| 16 | Shriekstep Slippers (278463) | 5.9 |  |  |  | 5.9 | 17.3 | 6.3 | top |  |
| 17 | Mongoose Boots (18506) | 17.0 |  |  |  | 17.0 | 16.8 | 17.0 | top, guide |  |
| 18 | Legionstriders (278266) | 16.7 |  |  |  | 16.7 | 16.3 | 16.7 | top, conditional |  |
| 19 | Defiler's Chain Greaves (20154) | 13.5 |  |  | 3.2 | 16.7 | 16.4 | 16.7 | top |  |
| 20 | Defiler's Mail Greaves (20199) | 13.5 |  |  | 3.2 | 16.7 | 16.4 | 16.7 | top |  |
| 21 | Timmy's Galoshes (13402) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | top, guide |  |
| 22 | Defiler's Leather Boots (20186) | 13.1 |  |  | 3.2 | 16.3 | 16.0 | 16.3 | top |  |
| 23 | Scalegut Treaders (275618) | 15.9 |  |  |  | 15.9 | 15.6 | 15.9 | top |  |
| 24 | Fleetfoot Greaves (11627) | 15.9 |  |  |  | 15.9 | 15.6 | 15.9 | top |  |
| 33 | Savage Gladiator Greaves (11731) | 11.5 |  |  | 3.7 | 15.3 | 15.1 | 15.3 | set partner |  |
| 66 | Defiler's Lizardhide Boots (20167) | 12.5 |  |  | 0.0 | 12.5 | 12.3 | 12.5 | set partner |  |
| 100 | Defias Enforcer's Prowlers (287021) | 7.4 |  |  |  | 7.4 | 7.2 | 7.4 | unvalued: set not in the sim |  |
| 102 | Cadaverous Walkers (14641) | 6.3 |  |  | 0.9 | 7.2 | 7.0 | 7.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 103 | Boots of Elements (16670) | 6.7 |  |  | 0.0 | 6.7 | 6.6 | 6.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Flickerstep Treads (278937) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | conditional |  |
| 108 | Footpads of Final Judgment (278976) | 5.6 |  |  |  | 5.6 | 5.5 | 5.6 | conditional |  |
| 111 | Wildheart Boots (16715) | 2.7 |  |  | 2.6 | 5.3 | 5.2 | 5.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | The Postmaster's Treads (13391) | 4.4 |  |  | 0.0 | 4.5 | 4.3 | 4.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 120 | Magister's Boots (16682) | 4.2 |  |  | 0.0 | 4.2 | 4.0 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Footwraps of the Fallen Watch (278254) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | conditional |  |
| 128 | Snowrunners (278656) | 3.9 |  |  |  | 3.9 | 3.8 | 3.9 | conditional |  |
| 142 | Devout Sandals (16691) | 3.0 |  |  | 0.0 | 3.0 | 2.9 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Dreadmist Sandals (16704) | 2.1 |  |  | 0.0 | 2.1 | 2.0 | 2.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 11.5 |  |  |  | 11.5 | 25.5 | 11.9 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 10.0 |  |  |  | 10.0 | 23.1 | 10.4 | top |  |
| 3 | Loop of Lingering Echoes (278433) | 22.4 |  |  |  | 22.4 | 21.8 | 22.4 | top, conditional | yes |
| 4 | Don Julio's Band (19325) | 13.6 |  |  |  | 13.6 | 22.1 | 13.9 | top, current |  |
| 5 | Cutthroat's Signet (272408) | 10.6 |  |  |  | 10.6 | 19.3 | 10.9 | top, guide |  |
| 6 | The Uncertain Circle (278945) | 18.3 |  |  |  | 18.3 | 17.6 | 18.5 | top |  |
| 7 | Warden's Signet of Ferocity (275981) | 9.4 |  |  |  | 9.4 | 18.1 | 9.7 | top |  |
| 8 | Ring of Last Light (278311) | 10.4 |  |  |  | 10.4 | 17.2 | 10.7 | top |  |
| 9 | Watcher's Signet of Ferocity (275976) | 8.1 |  |  |  | 8.1 | 16.8 | 8.4 | top |  |
| 10 | Tarnished Elven Ring (18500) | 7.6 |  |  |  | 7.6 | 16.4 | 7.9 | top, guide |  |
| 11 | Tracker's Signet of Ferocity (275972) | 6.5 |  |  |  | 6.5 | 15.3 | 6.8 | top |  |
| 12 | Blackstone Ring (17713) | 5.5 |  |  |  | 5.5 | 14.2 | 5.8 | top, guide |  |
| 13 | Initiate's Signet of Ferocity (275968) | 5.5 |  |  |  | 5.5 | 14.2 | 5.8 | top, guide |  |
| 14 | Signet of Darkhallow (278981) | 3.4 |  |  |  | 3.4 | 14.0 | 3.7 | top |  |
| 15 | Channeler's Ring (272406) | 4.4 |  |  |  | 4.4 | 13.1 | 4.6 | top, guide |  |
| 16 | Dragonslayer's Signet (18403) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 17 | Painweaver Band (13098) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top, guide |  |
| 18 | Eagle's Head Signet (260217) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | top, guide |  |
| 19 | Ring of Demonic Guile (18314) | 3.2 |  |  |  | 3.2 | 12.0 | 3.5 | top, guide |  |
| 20 | Opal Ring of Agility (11980, suffix 358) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top, guide |  |
| 21 | Prismatic Band of Agility (12017, suffix 358) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top, guide |  |
| 22 | Band of the Bound Wyrm (278395) | 0.3 |  |  |  | 0.3 | 11.8 | 0.7 | top, conditional |  |
| 23 | Amalgam's Band (22326) | 11.5 |  |  |  | 11.5 | 11.2 | 11.5 | top |  |
| 24 | Drakeclaw Band of Agility (10795, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 25 | Peridot Circle of Agility (11979, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 26 | Vermilion Band of Agility (11992, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 27 | Granite Ring of Agility (12005, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 28 | Jungle Ring of Agility (12016, suffix 267) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 29 | Innervating Band (18701) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 30 | Don Rodrigo's Band (21563) | 10.5 |  |  |  | 10.5 | 10.2 | 10.5 | top |  |
| 31 | Jasper Link of Agility (11978, suffix 212) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 36 | Venomvessel Ring (280015) | 0.2 |  |  |  | 0.2 | 10.0 | 0.6 | guide |  |
| 108 | The Postmaster's Seal (13392) | 0.9 |  |  | 0.0 | 0.9 | 0.9 | 0.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 146 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 14.7 |  |  | 14.7 | 14.7 | 14.7 | top, current |  |
| 2 | Blackhand's Breadth (13965) | 9.7 | 4.6 |  |  | 14.4 | 14.1 | 14.4 | top, current |  |
| 3 | Prism of Duality (278304) | 0.3 |  |  |  | 0.3 | 10.9 | 0.6 | top, conditional |  |
| 4 | Inverted Stopwatch (278975) | 10.3 |  |  |  | 10.3 | 8.6 | 10.6 | top |  |
| 5 | Left Tusk of Umbrinoth (278990) | 0.2 |  |  |  | 0.2 | 10.0 | 0.6 | top, conditional |  |
| 6 | Rune of the Guard Captain (19120) | 3.8 |  |  |  | 3.8 | 10.0 | 4.0 | top, guide |  |
| 7 | Smolderweb's Eye (13213) | 0.2 |  |  |  | 0.2 | 9.1 | 0.5 | top, guide |  |
| 8 | Cannonball Runner (13382) | 0.1 | 4.4 |  |  | 4.5 | 9.0 | 4.7 | top, conditional |  |
| 9 | Behemoth Bones (280065) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | top, guide |  |
| 10 | Chained Essence of Eranikus (10455) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top, conditional |  |
| 11 | Counterattack Lodestone (18537) | 7.9 |  |  |  | 7.9 | 7.7 | 7.9 | top, guide |  |
| 12 | The Hanging Thread (278939) | 7.9 |  |  |  | 7.9 | 7.7 | 7.9 | top |  |
| 13 | Royal Seal of Eldre'Thalas (18473) | 7.4 |  |  |  | 7.4 | 7.3 | 7.4 | top, guide |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 15 | Jewel of the Guard Captain (270225) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top, conditional |  |
| 16 | Adaptive Combat Assistant (272437) | 4.2 | 0.4 |  |  | 4.6 | 4.1 | 4.8 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | top, conditional |  |
| 19 | Hand of Justice (11815) | 3.2 | 1.4 |  |  | 4.6 | 4.5 | 4.6 | top, conditional |  |
| 20 | Flamebreak Talisman (280071) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | top, guide |  |
| 21 | Right Tusk of Umbrinoth (280573) | 4.2 |  |  |  | 4.2 | 3.8 | 4.5 | top, conditional |  |
| 22 | Scalding Flamehoof (280074) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top |  |
| 23 | Winds of Tanaris (286556) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | top |  |
| 25 | Smokey's Lighter (13171) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | conditional |  |
| 29 | Golden Banana (270226) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | conditional |  |
| 36 | Second Wind (11819) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 41 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Briarwood Reed (12930) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 55 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 57 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Draconic Infused Emblem (22268) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 114 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (70 of 1305 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 28.5 |  |  |  | 28.5 | 41.3 | 28.9 | top, top two-hand, current |  |
| 2 | Strataspike (278614) | 35.4 |  | -8.3 |  | 27.1 | 26.3 | 27.1 | top, top two-hand |  |
| 3 | Drazhuul, Harvester of Empires (278678) | 1.5 |  | 9.5 |  | 11.0 | 25.2 | 11.4 | top, top two-hand |  |
| 4 | Beastslayer's Trident (279910) | 19.6 |  | -11.5 |  | 8.2 | 22.0 | 8.6 | top, top two-hand, guide |  |
| 5 | Flameslash Crescent (280056) | 13.3 |  | -9.5 |  | 3.8 | 16.8 | 4.3 | top, top two-hand |  |
| 6 | Warmonger (13052) | 0.8 |  | -18.7 |  | -17.9 | 8.7 | -17.1 | top, top two-hand |  |
| 7 | Sorlandris, Branch of a Thousand Shapes (278477) | 24.0 |  | -21.5 |  | 2.5 | 2.1 | 2.5 | top, top two-hand |  |
| 8 | Arcanite Reaper (12784) | 16.3 |  | -14.1 |  | 2.2 | 1.8 | 2.2 | top, top two-hand, guide |  |
| 9 | Huntsman's Harpoon (22314) | 22.2 |  | -20.7 |  | 1.5 | 1.1 | 1.5 | top, top two-hand, guide |  |
| 10 | Dreadforge Retaliator (11931) | 20.8 |  | -19.6 |  | 1.2 | 0.6 | 1.2 | top, top two-hand |  |
| 11 | Soulrip Staff (278229) | 25.1 |  | -25.0 |  | 0.0 | -0.7 | 0.1 | top, top two-hand, conditional |  |
| 12 | Barbarous Blade (18520) | 22.9 |  | -22.9 |  | -0.0 | -0.6 | -0.0 | top, guide |  |
| 13 | Massacre Sword of Agility (15256, suffix 368) | 19.3 |  | -21.0 |  | -1.7 | -2.0 | -1.7 | top |  |
| 14 | Peacemaker (18725) | 24.4 |  | -26.3 |  | -1.9 | -2.5 | -1.9 | top, guide |  |
| 15 | Bear Poking Stick (274419) | 24.9 |  | -27.0 |  | -2.2 | -2.6 | -2.2 | top, guide |  |
| 16 | Wyr'raendor, the Rotcleaver (278217) | 1.3 | 1.8 | -5.5 |  | -2.4 | -2.4 | -2.4 | top, conditional |  |
| 17 | Gallowsbough (278664) | 24.1 |  | -26.8 |  | -2.7 | -3.4 | -2.7 | top |  |
| 18 | Temerabor, Greatsword of Reckoning (278478) | 8.1 |  | -11.1 |  | -3.0 | -3.2 | -3.0 | top |  |
| 19 | Ice Barbed Spear (19106) | 16.2 |  | -19.3 |  | -3.1 | -3.4 | -3.1 | top |  |
| 20 | Staff of Sorrow (280082) | 4.8 |  | -21.2 |  | -16.4 | -3.2 | -16.0 | top |  |
| 21 | Frenzied Striker (13056) | 0.4 |  | -21.5 |  | -21.0 | -3.2 | -20.4 | top |  |
| 22 | Tuskblade Halberd (280059) | 18.0 |  | -22.1 |  | -4.1 | -5.0 | -3.6 | top |  |
| 24 | Colossal Great Axe of Agility (15271, suffix 367) | 18.5 |  | -22.8 |  | -4.3 | -4.6 | -4.3 | top |  |
| 26 | Treant's Bane (18538) | 19.9 | 3.2 | -27.7 |  | -4.6 | -5.2 | -4.6 | conditional |  |
| 34 | Yjn'raathma, Sword of the Still Wind (278224) | 5.4 | 1.3 | -26.9 |  | -20.1 | -10.5 | -19.8 | top one-hand, conditional |  |
| 71 | Stoneslayer (9418) | 0.0 |  | -21.1 |  | -21.1 | -21.1 | -21.1 | unvalued: unmodelled chance on hit |  |
| 76 | Dal'Rend's Sacred Charge (12940) | 9.9 |  | -39.0 | 6.6 | -22.5 | -22.8 | -22.5 | top one-hand |  |
| 77 | Cannibal's Cleaver (286641) | 4.5 |  | -27.2 |  | -22.8 | -22.9 | -22.8 | conditional |  |
| 80 | Deathbringer (17068) | 0.0 | 3.1 | -26.9 |  | -23.8 | -23.8 | -23.8 | top one-hand |  |
| 82 | Enchanted Azsharite Felbane Staff (10698) | 10.5 |  | -34.5 |  | -24.0 | -24.2 | -24.0 | unvalued: unmodelled use |  |
| 85 | Darkspear (12802) | 0.0 |  | -24.7 |  | -24.7 | -24.7 | -24.7 | unvalued: unmodelled chance on hit |  |
| 86 | Blight (7959) | 0.0 |  | -24.9 |  | -24.9 | -24.9 | -24.9 | unvalued: unmodelled chance on hit |  |
| 88 | Quel'Shalla, the Perfect Darkness (276786) | 15.0 |  | -40.2 |  | -25.2 | -25.6 | -25.2 | top one-hand |  |
| 97 | Teebu's Blazing Longsword (1728) | 0.0 | 2.7 | -30.6 |  | -27.9 | -27.9 | -27.9 | top one-hand |  |
| 98 | Ironwood Blade (279259) | 0.6 |  | -37.4 |  | -36.8 | -27.9 | -36.5 | top one-hand |  |
| 110 | Krol Blade (2244) | 10.0 |  | -39.4 |  | -29.4 | -29.7 | -29.4 | top one-hand |  |
| 116 | Bandalar's Grasp (278209) | 0.2 |  | -40.5 |  | -40.3 | -30.5 | -40.0 | top one-hand, conditional |  |
| 117 | Truesilver Champion (7960) | 0.0 |  | -30.6 |  | -30.6 | -30.6 | -30.6 | unvalued: unmodelled chance on hit |  |
| 118 | Smoldering Claw (12243) | 0.0 |  | -31.2 |  | -31.2 | -31.2 | -31.2 | unvalued: unmodelled chance on hit |  |
| 124 | Bagh Nakh (250618) | 9.6 |  | -42.1 |  | -32.4 | -32.6 | -32.4 | top one-hand, guide |  |
| 125 | Dreadmire Hatchet (278227) | 0.5 |  | -33.4 |  | -32.9 | -32.9 | -32.9 | top one-hand, conditional |  |
| 126 | Rumination (278218) | 6.3 |  | -39.8 |  | -33.5 | -33.6 | -33.5 | top one-hand |  |
| 127 | Spire of the Stoneshaper (12532) | 5.0 |  | -38.6 |  | -33.6 | -33.7 | -33.6 | unvalued: unmodelled use |  |
| 128 | Vis'kag the Bloodletter (17075) | 0.0 | 1.7 | -36.6 |  | -34.9 | -34.9 | -34.9 | top one-hand |  |
| 132 | Sprinter's Sword (18410) | 0.0 |  | -36.1 |  | -36.1 | -36.1 | -36.1 | unvalued: unmodelled chance on hit |  |
| 133 | Ribsplitter of Agility (12527, suffix 172) | 10.8 |  | -47.0 |  | -36.2 | -36.4 | -36.2 | guide |  |
| 135 | Angerforge's Battle Axe (11816) | 1.0 | 1.9 | -39.4 |  | -36.6 | -36.6 | -36.6 | conditional |  |
| 138 | Bleakwood Hew (12769) | 0.5 |  | -37.4 |  | -36.9 | -36.9 | -36.9 | unvalued: unmodelled chance on hit |  |
| 144 | Dark Iron Sunderer (11607) | 0.0 |  | -38.7 |  | -38.7 | -38.7 | -38.7 | unvalued: unmodelled chance on hit |  |
| 156 | Demonfork (12621) | 0.0 |  | -40.5 |  | -40.5 | -40.5 | -40.5 | unvalued: unmodelled chance on hit |  |
| 168 | Fiendish Machete (18310) | 8.4 |  | -52.5 |  | -44.0 | -44.2 | -44.0 | conditional |  |
| 176 | Secare'alas, Edge of Shattering Skies (278461) | 0.3 | 1.2 | -57.8 |  | -56.3 | -44.8 | -56.0 | conditional |  |
| 184 | Shadowblade (2163) | 3.9 | 0.4 | -61.3 |  | -57.0 | -48.2 | -56.7 | guide |  |
| 202 | Argent Avenger (13246) | 3.7 | 1.4 | -57.2 |  | -52.1 | -52.2 | -52.1 | conditional |  |
| 204 | Eventide Blade (278221) | 9.7 |  | -62.0 |  | -52.3 | -52.6 | -52.3 | conditional |  |
| 209 | The Tangleclaw (278668) | 2.8 |  | -56.2 |  | -53.4 | -53.4 | -53.4 | conditional |  |
| 212 | Heartseeker (12783) | 12.7 |  | -66.4 |  | -53.7 | -54.1 | -53.7 | guide |  |
| 226 | Wraith Scythe (11920) | 0.0 | 1.3 | -59.5 |  | -58.2 | -58.2 | -58.2 | conditional |  |
| 230 | Tooth of the Matriarch (280021) | 12.3 |  | -72.0 |  | -59.7 | -60.0 | -59.7 | guide |  |
| 236 | Enchanted Azsharite Felbane Sword (10696) | 4.7 |  | -66.4 |  | -61.7 | -61.8 | -61.7 | conditional |  |
| 247 | King Mosh's Tooth (286613) | 11.6 |  | -75.8 |  | -64.2 | -64.4 | -64.2 | guide |  |
| 253 | Hedgecutter (18498) | 0.2 | 0.9 | -66.7 |  | -65.6 | -65.6 | -65.6 | conditional |  |
| 261 | Eskhandar's Right Claw (18203) | 0.0 | 1.2 | -71.3 | 3.2 | -67.0 | -67.0 | -67.0 | set partner |  |
| 269 | Hurd Smasher (13198) | 0.0 |  | -69.3 |  | -69.3 | -69.3 | -69.3 | unvalued: unmodelled chance on hit |  |
| 278 | Jang'thraze the Protector (9380) | 0.0 |  | -70.5 |  | -70.5 | -70.5 | -70.5 | unvalued: unmodelled use, chance on hit |  |
| 279 | Jang'thraze the Protector (11086) | 0.0 |  | -70.5 |  | -70.5 | -70.5 | -70.5 | unvalued: unmodelled use, chance on hit |  |
| 292 | Silent Fang (13953) | 0.0 |  | -74.7 |  | -74.7 | -74.7 | -74.7 | unvalued: unmodelled chance on hit |  |
| 299 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  | -80.8 |  | -76.0 | -76.2 | -76.0 | unvalued: unmodelled use |  |
| 306 | Pip's Skinner (12709) | 5.3 |  | -83.7 |  | -78.5 | -78.6 | -78.5 | conditional |  |
| 326 | Julie's Dagger (6660) | 0.0 |  | -85.6 |  | -85.6 | -85.6 | -85.6 | unvalued: unmodelled chance on hit |  |

## offhand (34 of 531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Yjn'raathma, Sword of the Still Wind (278224) | 5.4 |  |  |  | 5.4 | 15.1 | 5.7 | top, conditional |  |
| 2 | Quel'Shalla, the Perfect Darkness (276786) | 15.0 |  |  |  | 15.0 | 14.5 | 15.0 | top |  |
| 3 | Stormwraith's Talon (278220) | 13.5 |  |  |  | 13.5 | 12.8 | 13.8 | top |  |
| 4 | Shadowblade (2163) | 3.9 |  |  |  | 3.9 | 12.7 | 4.2 | top, guide |  |
| 5 | Heartseeker (12783) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top, guide |  |
| 6 | Tooth of the Matriarch (280021) | 12.3 |  |  |  | 12.3 | 12.0 | 12.3 | top, guide |  |
| 7 | Secare'alas, Edge of Shattering Skies (278461) | 0.3 |  |  |  | 0.3 | 11.8 | 0.7 | top, conditional |  |
| 8 | King Mosh's Tooth (286613) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | top, guide |  |
| 9 | Edge of Obsession (278670) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 10 | Amalgamation Splitter (280207) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 11 | Eskhandar's Left Claw (18202) | 7.0 |  |  | 3.2 | 10.2 | 10.1 | 10.2 | top |  |
| 12 | Bandalar's Grasp (278209) | 0.2 |  |  |  | 0.2 | 10.0 | 0.6 | top, conditional |  |
| 13 | Assassination Blade (13036) | 9.9 |  |  |  | 9.9 | 9.6 | 9.9 | top |  |
| 14 | Dawn's Edge (12774) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | top |  |
| 15 | Grove Subjugator's Blade (287034) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | top |  |
| 16 | Bone Slicing Hatchet (18737) | 9.6 |  |  |  | 9.6 | 9.5 | 9.6 | top |  |
| 17 | Scout's Blade (19542) | 9.6 |  |  |  | 9.6 | 9.5 | 9.6 | top |  |
| 18 | Bagh Nakh (250618) | 9.6 |  |  |  | 9.6 | 9.5 | 9.6 | top, guide |  |
| 19 | Ironwood Blade (279259) | 0.6 |  |  |  | 0.6 | 9.5 | 0.9 | top |  |
| 20 | Tunnelweb Pincer (280085) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 21 | Kanai's Knife (274383) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 22 | Lefty's Brass Knuckle (22317) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 25 | Demon's Claw of Agility (15240, suffix 173) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | top |  |
| 26 | Demon Blade of Agility (15246, suffix 173) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | top |  |
| 27 | Bloodstrike Dagger of Agility (15247, suffix 173) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | top |  |
| 30 | Fiendish Machete (18310) | 8.4 |  |  |  | 8.4 | 8.3 | 8.4 | conditional |  |
| 49 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | set partner |  |
| 60 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | unvalued: unmodelled use |  |
| 76 | Argent Avenger (13246) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | conditional |  |
| 85 | Dreadmire Hatchet (278227) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | conditional |  |
| 93 | Hedgecutter (18498) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 97 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 100 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 110 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (24 of 336 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Buriza-Do Kyanon (278957) | 5.9 | 5.6 |  |  | 11.6 | 11.5 | 11.6 | top, current | yes |
| 2 | Featherstorm Longbow (278219) | 0.0 | 9.7 | -7.2 |  | 2.5 | 2.5 | 2.5 | top, guide |  |
| 3 | Bloodseeker (19107) | 5.6 |  | -6.1 |  | -0.6 | -0.7 | -0.6 | top, guide |  |
| 4 | Crystalstring Hornbow (278666) | 3.9 |  | -14.6 |  | -10.7 | -1.0 | -10.4 | top, guide |  |
| 5 | Carapace Spine Crossbow (18738) | 3.7 |  | -8.2 |  | -4.5 | -4.6 | -4.5 | top |  |
| 6 | Blackcrow (12651) | 2.4 |  | -16.8 |  | -14.3 | -6.4 | -14.1 | top |  |
| 7 | Deep Jungle Rifle (280020) | 3.8 |  | -16.2 |  | -12.4 | -8.0 | -12.2 | top, guide |  |
| 8 | Dwarven Hand Cannon (2099) | 0.0 | 11.9 | -22.0 |  | -10.1 | -10.1 | -10.1 | top, guide |  |
| 9 | Heartseeking Crossbow (13040) | 6.7 | 2.3 | -23.2 |  | -14.2 | -14.3 | -14.2 | top |  |
| 10 | Crystal Slugthrower (20722) | 5.3 |  | -23.0 |  | -17.8 | -17.9 | -17.8 | top |  |
| 11 | Ancient Bone Bow (18680) | 8.2 |  | -27.0 |  | -18.9 | -19.0 | -18.9 | top, guide |  |
| 12 | Flawless Arcanite Rifle (16007) | 2.2 |  | -22.5 |  | -20.3 | -20.3 | -20.3 | top |  |
| 13 | Willey's Portable Howitzer (13380) | 2.6 |  | -25.2 |  | -22.5 | -22.6 | -22.5 | top |  |
| 14 | Stoneshatter (18388) | 0.0 |  | -24.1 |  | -24.1 | -24.1 | -24.1 | top, guide |  |
| 15 | Truesight Rifle (280083) | 7.0 |  | -31.6 |  | -24.7 | -24.9 | -24.7 | top |  |
| 16 | Escape Plan (287026) | 8.2 |  | -33.8 |  | -25.6 | -25.8 | -25.6 | top |  |
| 17 | Hyper Deluxe Sniper Rifle Mk XVII (279273) | 4.6 |  | -33.4 |  | -28.7 | -28.8 | -28.7 | top |  |
| 18 | Precisely Calibrated Boomstick (2100) | 10.0 |  | -38.8 |  | -28.8 | -29.0 | -28.8 | top |  |
| 19 | Deadwood Boomstick (275296) | 2.1 |  | -31.4 |  | -29.3 | -29.3 | -29.3 | top |  |
| 20 | Hurricane (2824) | 0.0 | 4.4 | -33.7 |  | -29.3 | -29.3 | -29.3 | top |  |
| 30 | Satyr's Bow (18323) | 1.3 |  | -49.3 |  | -48.1 | -39.2 | -47.8 | guide |  |
| 40 | Riphook (12653) | 5.8 |  | -50.7 |  | -44.9 | -45.1 | -45.0 | guide |  |
| 46 | Eaglehorn Long Bow (13023) | 7.4 |  | -57.6 |  | -50.2 | -50.3 | -50.2 | guide |  |
| 51 | Hawkeye Bow of Agility (15296, suffix 168) | 6.7 |  | -60.0 |  | -53.3 | -53.4 | -53.3 | guide |  |

