# Shortlist: hunter_sv

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3f7b08a482d50a8a48ea`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.9% (above 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 11.4979, Crit 9.1616, Hit 5.0910, Agility 0.5853, Intellect 0.3080, Strength 0.2733
- below 8% hit: Hit 12.7391, Expertise 11.6349, Crit 8.8372, Agility 0.5612, Intellect 0.2940, Strength 0.2612
- above 8% hit: Expertise 11.3519, Crit 9.1268, Hit 5.1148, Agility 0.5865, Intellect 0.3078, Strength 0.2736

## head (38 of 1479 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 19.3 |  |  |  | 19.3 | 34.3 | 19.4 | top, guide |  |
| 2 | Black Dragonscale Helm (252605) | 33.2 |  |  |  | 33.2 | 31.8 | 33.1 | top, current | yes |
| 3 | Wildstalker's Helm (280898) | 27.3 |  |  | 4.6 | 31.9 | 30.8 | 31.9 | top |  |
| 4 | Beastmaster's Cap (226887) | 22.9 |  |  | 1.8 | 24.7 | 31.6 | 24.7 | top, guide |  |
| 5 | Mask of Festering Madness (278237) | 21.9 |  |  |  | 21.9 | 30.4 | 22.0 | top |  |
| 6 | Dragonstalker's Helm (16939) | 29.9 |  |  |  | 29.9 | 28.7 | 29.9 | top |  |
| 7 | Moon Guard Warhelm (278524) | 29.6 |  |  |  | 29.6 | 28.4 | 29.5 | top |  |
| 8 | Outlaw's Collar (279253) | 26.0 |  |  |  | 26.0 | 25.0 | 26.0 | top |  |
| 9 | Scarlet Executioner's Guise (284086) | 14.2 |  |  |  | 14.2 | 25.4 | 14.2 | top |  |
| 10 | Hood of Twisted Renewal (278247) | 24.8 |  |  |  | 24.8 | 23.8 | 24.7 | top |  |
| 11 | Eye of Rend (12587) | 20.4 |  |  |  | 20.4 | 23.5 | 20.4 | top, guide |  |
| 12 | Backwood Helm (18421) | 23.4 |  |  |  | 23.4 | 22.4 | 23.3 | top, guide |  |
| 13 | Crown of the Crescent Hunt (278302) | 23.0 |  |  |  | 23.0 | 22.1 | 23.1 | top |  |
| 14 | Tempestwing Circlet (278280) | 22.6 |  |  |  | 22.6 | 21.7 | 22.6 | top |  |
| 15 | Howling Peak Helm (279515) | 22.3 |  |  |  | 22.3 | 21.3 | 22.3 | top |  |
| 16 | Crown of Tyranny (13359) | 20.1 |  |  |  | 20.1 | 19.3 | 20.0 | top, guide |  |
| 17 | Ragefury Eyepatch (11735) | 20.0 |  |  |  | 20.0 | 19.2 | 19.9 | top |  |
| 18 | Grovekeeper Antlers (280992) | 19.8 |  |  |  | 19.8 | 18.9 | 19.8 | top, unvalued: set not in the sim |  |
| 19 | Chief Architect's Monocle (11839) | 12.5 |  |  |  | 12.5 | 19.8 | 12.5 | top |  |
| 20 | Defias Enforcer's Mask (287019) | 19.7 |  |  |  | 19.7 | 19.5 | 19.5 | top, unvalued: set not in the sim |  |
| 21 | Grovekeeper Cowl (280998) | 12.4 |  |  |  | 12.4 | 19.6 | 12.4 | top, unvalued: set not in the sim |  |
| 22 | Blue Dragonscale Helm (252604) | 12.2 |  |  |  | 12.2 | 19.5 | 12.2 | top |  |
| 23 | Dinofrill Casque (280019) | 19.1 |  |  |  | 19.1 | 18.4 | 19.1 | top, guide |  |
| 26 | Deathmaw's Guise (282049) | 18.5 |  |  |  | 18.5 | 17.8 | 18.5 | top |  |
| 27 | Beaststalker's Cap (16677) | 15.7 |  |  | 2.7 | 18.4 | 17.8 | 18.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Adventurer's Bandana of the Falcon (10261, suffix 470) | 17.0 |  |  |  | 17.0 | 16.2 | 17.0 | guide |  |
| 30 | Supreme Crown of the Falcon (15439, suffix 470) | 17.0 |  |  |  | 17.0 | 16.2 | 17.0 | guide |  |
| 32 | Helm of Narv (2245) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | guide |  |
| 36 | Shadowcraft Cap (16707) | 13.3 |  |  | 2.7 | 16.1 | 15.5 | 16.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Cowl (16720) | 8.1 |  |  | 3.1 | 11.2 | 10.8 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Crown (16686) | 9.9 |  |  | 0.4 | 10.3 | 9.8 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Coif of Elements (16667) | 9.7 |  |  | 0.5 | 10.2 | 9.7 | 10.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Savage Gladiator Helm (11729) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | unvalued: set not in the sim |  |
| 103 | Dreadmist Mask (16698) | 7.9 |  |  | 0.4 | 8.3 | 7.9 | 8.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Crown (16693) | 7.8 |  |  | 0.4 | 8.2 | 7.8 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Grovekeeper Headdress (280986) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | unvalued: set not in the sim |  |
| 169 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 174 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 18.3 |  |  |  | 18.3 | 25.5 | 18.3 | top |  |
| 2 | Skywarden Pendant (278298) | 12.7 |  |  |  | 12.7 | 20.0 | 12.7 | top |  |
| 3 | Beads of Ogre Might (22150) | 11.6 |  |  |  | 11.6 | 19.0 | 11.7 | top, guide |  |
| 4 | Seed of Unreason (278271) | 19.0 |  |  |  | 19.0 | 18.2 | 19.0 | top | yes |
| 5 | Star of Mystaria (12103) | 8.8 |  |  |  | 8.8 | 18.6 | 8.8 | top, guide |  |
| 6 | Pendant of Celerity (22340) | 10.9 |  |  |  | 10.9 | 18.4 | 11.0 | top, guide |  |
| 7 | Horn of Ve'han (275736) | 6.6 |  |  |  | 6.6 | 16.6 | 6.6 | top |  |
| 8 | Gorget of Remorse (278475) | 12.7 |  |  |  | 12.7 | 16.4 | 12.6 | top |  |
| 9 | Mark of Fordring (15411) | 16.3 |  |  |  | 16.3 | 15.6 | 16.2 | top, current |  |
| 10 | Nacreous Shell Necklace (22403) | 8.1 |  |  |  | 8.1 | 15.6 | 8.1 | top, guide |  |
| 11 | Great Bear's Mark (278323) | 14.8 |  |  |  | 14.8 | 14.8 | 14.6 | top |  |
| 12 | Sentimental Locket (276740) | 7.0 |  |  |  | 7.0 | 14.6 | 7.0 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 13.9 |  |  |  | 13.9 | 13.3 | 13.9 | top, guide |  |
| 14 | Shockseed Amulet (278546) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 5.1 |  |  |  | 5.1 | 12.7 | 5.1 | top |  |
| 16 | Riptide Pendant (278933) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | top |  |
| 17 | Eskhandar's Collar (18205) | 9.2 |  |  | 3.1 | 12.2 | 11.9 | 12.2 | top |  |
| 18 | Tempest Talisman (18317) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 19 | Whisperchain Amulet (278453) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 20 | Emberfury Talisman (12929) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 21 | Prismatic Pendant of the Falcon (12048, suffix 444) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, guide |  |
| 22 | Vermilion Necklace of the Falcon (12027, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 23 | Granite Necklace of the Falcon (12036, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 24 | Maelstrom's Tendril (19619) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 25 | Jungle Necklace of Agility (12046, suffix 267) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | guide |  |
| 26 | Evil Eye Pendant (18381) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top, guide |  |
| 27 | Scout's Medallion (19534) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | guide |  |
| 28 | Imperial Jewel (11933) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | guide |  |
| 89 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## shoulder (42 of 1272 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildstalker's Spaulders (280897) | 25.7 |  |  | 4.6 | 30.3 | 29.3 | 30.3 | top | yes |
| 2 | Wildstalker's Spaulders (273902) | 23.9 |  |  | 4.6 | 28.5 | 27.6 | 28.5 | top |  |
| 3 | Pauldrons of the Hollow God (278431) | 14.8 |  |  |  | 14.8 | 26.0 | 14.9 | top |  |
| 4 | Truestrike Shoulders (12927) | 14.2 |  |  |  | 14.2 | 25.4 | 14.2 | top, guide |  |
| 5 | Darkspear Pauldrons (272105) | 25.0 |  |  |  | 25.0 | 24.0 | 25.0 | top |  |
| 6 | Darkspear Epaulets (272106) | 25.0 |  |  |  | 25.0 | 24.0 | 25.0 | top, current |  |
| 7 | Spaulders of the King's Hunt (278410) | 17.6 |  |  |  | 17.6 | 24.7 | 17.6 | top |  |
| 8 | Hermit's Pauldron (275737) | 13.7 |  |  |  | 13.7 | 23.3 | 13.7 | top |  |
| 9 | Spaulders of Lost Paths (278421) | 15.6 |  |  |  | 15.6 | 22.8 | 15.7 | top |  |
| 10 | Wyrmhide Spaulders (12082) | 10.9 |  |  |  | 10.9 | 22.2 | 10.9 | top |  |
| 11 | Twin Fang Mantle (278660) | 18.5 |  |  |  | 18.5 | 21.6 | 18.5 | top |  |
| 12 | Defiler's Leather Shoulders (20194) | 18.7 |  |  | 2.8 | 21.5 | 20.7 | 21.6 | top |  |
| 13 | Auroral Epaulets (278607) | 13.2 |  |  |  | 13.2 | 20.4 | 13.2 | top |  |
| 14 | Defiler's Chain Pauldrons (20158) | 16.9 |  |  | 2.8 | 19.8 | 19.0 | 19.8 | top |  |
| 15 | Soulstealer Mantle (13374) | 11.9 |  |  |  | 11.9 | 19.2 | 11.9 | top |  |
| 16 | Dreamless Sky Epaulets (278441) | 11.9 |  |  |  | 11.9 | 19.2 | 11.9 | top |  |
| 17 | Defiler's Lizardhide Shoulders (20175) | 18.9 |  |  | 0.2 | 19.1 | 18.3 | 19.2 | top |  |
| 18 | Death's Clutch (14503) | 14.7 |  |  |  | 14.7 | 18.8 | 14.7 | top, guide |  |
| 19 | Black Dragonscale Shoulders (15051) | 10.9 |  |  | 7.2 | 18.1 | 17.6 | 18.1 | top |  |
| 20 | Shadowcraft Spaulders (16708) | 13.9 |  |  | 2.7 | 16.6 | 17.6 | 16.7 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Defiler's Mail Pauldrons (20203) | 14.1 |  |  | 2.8 | 16.9 | 16.3 | 16.9 | top |  |
| 22 | Savage Gladiator Shoulders (277117) | 8.1 |  |  |  | 8.1 | 15.6 | 8.1 | unvalued: set not in the sim |  |
| 23 | Bone Golem Shoulders (18686) | 14.8 |  |  |  | 14.8 | 14.2 | 14.8 | top, guide |  |
| 24 | Stratholme Militia Shoulderguard (18742) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top, guide |  |
| 25 | Shroud of the Nathrezim (18720) | 14.5 |  |  |  | 14.5 | 13.9 | 14.5 | top |  |
| 26 | Spaulders of Containment (287022) | 14.2 |  |  |  | 14.2 | 14.2 | 14.1 | top |  |
| 27 | Mantle of the Timbermaw (19050) | 14.2 |  |  |  | 14.2 | 13.6 | 14.2 | top |  |
| 28 | Spaulders of the Unseen (13116) | 14.1 |  |  |  | 14.1 | 13.5 | 14.1 | guide |  |
| 30 | Grovekeeper Mantle (280993) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | unvalued: set not in the sim |  |
| 31 | Wyrmtongue Shoulders (13358) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | guide |  |
| 32 | Beastmaster's Mantle (226884) | 11.3 |  |  | 1.8 | 13.1 | 12.6 | 13.1 | guide |  |
| 41 | Defias Enforcer's Shoulderpads (276741) | 12.2 |  |  |  | 12.2 | 11.7 | 12.2 | unvalued: set not in the sim |  |
| 48 | Beaststalker's Mantle (16679) | 8.6 |  |  | 2.7 | 11.3 | 11.0 | 11.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Stormshroud Shoulders (15058) | 9.2 |  |  | 1.6 | 10.7 | 10.4 | 10.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 72 | Grovekeeper Spaulders (280987) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | unvalued: set not in the sim |  |
| 73 | Wildheart Spaulders (16718) | 6.0 |  |  | 3.1 | 9.1 | 8.8 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Mantle (16689) | 7.3 |  |  | 0.4 | 7.6 | 7.3 | 7.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Mantle (16695) | 6.7 |  |  | 0.4 | 7.1 | 6.8 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Grovekeeper Shoulderpads (280999) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | unvalued: set not in the sim |  |
| 99 | Pauldrons of Elements (16669) | 6.3 |  |  | 0.5 | 6.8 | 6.5 | 6.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Mantle (16701) | 5.3 |  |  | 0.4 | 5.7 | 5.4 | 5.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 14.3 |  |  | 3.1 | 17.3 | 24.6 | 17.3 | top |  |
| 2 | Cloak of the Unerring (278412) | 13.3 |  |  |  | 13.3 | 20.6 | 13.3 | top |  |
| 3 | Howler's Furs (272414) | 12.7 |  |  |  | 12.7 | 20.0 | 12.8 | top, guide |  |
| 4 | Astral Veil (278539) | 9.8 |  |  |  | 9.8 | 18.0 | 9.8 | top |  |
| 5 | Omenfur Pelt (278962) | 13.1 |  |  |  | 13.1 | 16.5 | 13.1 | top |  |
| 6 | Arcanoweave Cloak (272411) | 8.5 |  |  |  | 8.5 | 16.0 | 8.6 | top |  |
| 7 | Phantom Commander Cloak (278259) | 15.6 |  |  |  | 15.6 | 15.0 | 15.6 | top | yes |
| 8 | Cape of the Black Baron (13340) | 14.2 |  |  |  | 14.2 | 13.6 | 14.3 | top, current |  |
| 9 | Decayer's Drape (278270) | 6.3 |  |  |  | 6.3 | 13.8 | 6.3 | top |  |
| 10 | Drape of the Black Thorn (278215) | 13.0 |  |  |  | 13.0 | 12.5 | 12.9 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 12 | Cloak of Flames (3475) | 5.1 |  |  |  | 5.1 | 12.7 | 5.1 | top |  |
| 13 | Stalwart Cloak (272415) | 5.1 |  |  |  | 5.1 | 12.7 | 5.1 | top |  |
| 14 | Heliotrope Cloak (18496) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | top, guide |  |
| 15 | Deathguard's Cloak (20068) | 12.2 |  |  |  | 12.2 | 11.7 | 12.2 | top, guide |  |
| 16 | Windserpent Scaled Cloak (284866) | 8.4 |  |  |  | 8.4 | 12.0 | 8.4 | top |  |
| 17 | Shifting Cloak (18511) | 10.0 |  |  |  | 10.0 | 9.5 | 10.0 | top, guide |  |
| 18 | Blackveil Cape (11626) | 9.8 |  |  |  | 9.8 | 9.4 | 9.9 | top, guide |  |
| 19 | Shadow Prowler's Cloak (22269) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top, guide |  |
| 20 | Chromatic Cloak (18509) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 21 | Fel Cape (279269) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 22 | Sapphiron Drape (17078) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top |  |
| 23 | Master's Cloak of the Falcon (10249, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 24 | Adventurer's Cape of the Falcon (10258, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 25 | Masterwork Cape of the Falcon (10267, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 26 | Supreme Cape of the Falcon (15437, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top, guide |  |
| 29 | Blisterbane Wrap (12552) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | guide |  |
| 48 | Horseman's Unyielding Shroud (284100) | 7.4 |  |  |  | 7.4 | 7.0 | 7.4 | unvalued: set not in the sim |  |

## chest (36 of 1811 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 30.5 |  |  |  | 30.5 | 44.9 | 30.6 | top |  |
| 2 | Dawn Armor (252483) | 35.9 |  |  |  | 35.9 | 42.3 | 35.9 | top, current | yes |
| 3 | Wildstalker's Breastplate (280896) | 29.6 |  |  | 4.6 | 34.2 | 33.0 | 34.2 | top |  |
| 4 | Breastplate of Bloodthirst (12757) | 26.7 |  |  |  | 26.7 | 33.5 | 26.8 | top |  |
| 5 | Wildfang Chainmail (278544) | 25.3 |  |  |  | 25.3 | 32.1 | 25.4 | top |  |
| 6 | Furbolg Rib Protector (280084) | 19.3 |  |  |  | 19.3 | 30.3 | 19.4 | top, guide |  |
| 7 | Beastmaster's Tunic (226886) | 27.8 |  |  | 1.8 | 29.6 | 28.5 | 29.6 | top, guide |  |
| 8 | Tunic of the Restless (278449) | 22.7 |  |  |  | 22.7 | 29.6 | 22.7 | top |  |
| 9 | Cuirass of the Broken Oath (278275) | 29.3 |  |  |  | 29.3 | 28.1 | 29.3 | top |  |
| 10 | Timbermaw Tunic (252484) | 28.7 |  |  |  | 28.7 | 27.6 | 28.7 | top, guide |  |
| 11 | Shadowcraft Tunic (16721) | 19.3 |  |  | 2.7 | 22.0 | 27.5 | 22.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Onyxia Scale Breastplate (15141) | 26.4 |  |  |  | 26.4 | 25.3 | 26.3 | top |  |
| 13 | Savage Gladiator Chain (11726) | 26.3 |  |  |  | 26.3 | 25.3 | 26.3 | top, guide: set not in the sim |  |
| 14 | Vest of the Lightless Sky (278509) | 26.0 |  |  |  | 26.0 | 24.9 | 26.0 | top |  |
| 15 | Ogre Forged Hauberk (18530) | 25.5 |  |  |  | 25.5 | 24.5 | 25.5 | top, guide |  |
| 16 | Chain of the Dark Elder (278314) | 24.9 |  |  |  | 24.9 | 23.8 | 24.9 | top |  |
| 17 | Robes of Dark Summons (280057) | 10.5 |  |  |  | 10.5 | 24.1 | 10.5 | top |  |
| 18 | Tombstone Breastplate (13944) | 21.6 |  |  |  | 21.6 | 20.8 | 21.5 | top |  |
| 19 | Grovekeeper Vest (281000) | 12.5 |  |  |  | 12.5 | 21.3 | 12.5 | top, unvalued: set not in the sim |  |
| 20 | Atal'ai Breastplate of Agility (10784, suffix 368) | 21.2 |  |  |  | 21.2 | 20.3 | 21.3 | top |  |
| 21 | Grovekeeper Leathers (280994) | 21.2 |  |  |  | 21.2 | 20.3 | 21.2 | top, unvalued: set not in the sim |  |
| 22 | Beaststalker's Tunic (16674) | 18.5 |  |  | 2.7 | 21.2 | 20.4 | 21.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Cutthroat Chestguard (276739) | 13.8 |  |  |  | 13.8 | 21.1 | 13.8 | top, guide |  |
| 24 | Black Dragonscale Breastplate (15050) | 13.6 |  |  | 7.2 | 20.8 | 20.2 | 20.8 | top |  |
| 26 | Stormshroud Armor (15056) | 18.3 |  |  | 1.6 | 19.9 | 19.2 | 19.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 28 | Cadaverous Armor (14637) | 16.4 |  |  | 2.3 | 18.6 | 17.9 | 18.6 | guide |  |
| 37 | Defias Enforcer's Chest (287020) | 16.7 |  |  |  | 16.7 | 16.0 | 16.7 | unvalued: set not in the sim |  |
| 77 | Bloodmail Hauberk (14611) | 7.6 |  |  | 4.4 | 12.0 | 11.7 | 12.0 | set partner |  |
| 80 | Grovekeeper Armor (280988) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | unvalued: set not in the sim |  |
| 86 | Magister's Robes (16688) | 9.4 |  |  | 0.4 | 9.7 | 9.3 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Wildheart Vest (16706) | 6.4 |  |  | 3.1 | 9.5 | 9.2 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Vest of Elements (16666) | 7.9 |  |  | 0.5 | 8.4 | 8.0 | 8.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Robe (16690) | 7.8 |  |  | 0.4 | 8.2 | 7.8 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Dreadmist Robe (16700) | 7.0 |  |  | 0.4 | 7.3 | 7.0 | 7.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 234 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (31 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 9.2 |  |  |  | 9.2 | 16.7 | 9.2 | top, guide |  |
| 2 | Dreamsap Wristguards (278542) | 8.9 |  |  |  | 8.9 | 16.4 | 8.9 | top |  |
| 3 | Kindred Bands (278499) | 16.0 |  |  |  | 16.0 | 15.4 | 16.1 | top | yes |
| 4 | Astral Bindings (278300) | 15.8 |  |  |  | 15.8 | 15.7 | 15.7 | top |  |
| 5 | Black Court Bindings (279047) | 7.1 |  |  |  | 7.1 | 14.6 | 7.1 | top |  |
| 6 | Forest Stalker's Bracers (19587) | 14.1 |  |  |  | 14.1 | 13.5 | 14.2 | top, current |  |
| 7 | Blackmist Armguards (12966) | 6.5 |  |  |  | 6.5 | 14.0 | 6.5 | top, guide |  |
| 8 | Vambraces of Echoing Stone (279494) | 13.8 |  |  |  | 13.8 | 13.3 | 13.8 | top |  |
| 9 | Bands of the Abyss (278435) | 13.7 |  |  |  | 13.7 | 13.2 | 13.8 | top |  |
| 10 | Beastmaster's Bindings (226885) | 11.5 |  |  | 1.8 | 13.3 | 12.9 | 13.4 | top, guide |  |
| 11 | Windtalker's Wristguards (19582) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 12 | Time-Forgotten Bindings (287041) | 5.1 |  |  |  | 5.1 | 12.7 | 5.1 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 12.4 |  |  |  | 12.4 | 11.9 | 12.4 | top |  |
| 14 | Bracers of the Eclipse (18375) | 12.4 |  |  |  | 12.4 | 11.9 | 12.4 | top, guide |  |
| 15 | Bracers of Natural Order (278458) | 12.2 |  |  |  | 12.2 | 11.6 | 12.2 | top |  |
| 16 | Sky-Shorn Bracers (278473) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 17 | Beaststalker's Bindings (16681) | 8.8 |  |  | 2.7 | 11.5 | 11.1 | 11.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Shadowcraft Bracers (16710) | 8.8 |  |  | 2.7 | 11.5 | 11.1 | 11.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Windtalker's Wristguards (19583) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top |  |
| 20 | Satyrhide Armbands (270125) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | top, guide |  |
| 21 | Deepfury Bracers (13120) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top, guide |  |
| 22 | Wildheart Bracers (16714) | 6.2 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Bracers of the Stone Princess (17714) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top |  |
| 24 | Arena Wristguards (18709) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | top |  |
| 27 | Masterwork Bracers of the Falcon (10265, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | guide |  |
| 29 | Supreme Bracers of the Falcon (15436, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | guide |  |
| 30 | Triumphant Bracers of the Falcon (15679, suffix 443) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | guide |  |
| 61 | Bindings of Elements (16671) | 4.3 |  |  | 0.5 | 4.8 | 6.9 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Bindings (16683) | 4.3 |  |  | 0.4 | 4.7 | 4.5 | 4.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Bracers (16703) | 3.7 |  |  | 0.4 | 4.1 | 3.9 | 4.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Bracers (16697) | 2.7 |  |  | 0.4 | 3.1 | 2.9 | 3.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1394 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 29.0 |  |  |  | 29.0 | 27.8 | 29.0 | top | yes |
| 2 | Wildstalker's Gauntlets (280893) | 22.5 |  |  | 4.6 | 27.2 | 26.3 | 27.1 | top |  |
| 3 | Voone's Vice Grips (13963) | 12.9 |  |  |  | 12.9 | 24.2 | 13.0 | top, guide |  |
| 4 | Stormshroud Gloves (21278) | 14.3 |  |  | 1.6 | 15.8 | 23.1 | 15.8 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 5 | Devilsaur Gauntlets (15063) | 16.8 |  |  | 5.1 | 21.9 | 21.2 | 21.9 | top, guide |  |
| 6 | Storm Gauntlets (12632) | 6.2 | 7.7 |  |  | 13.9 | 21.4 | 13.9 | top, guide |  |
| 7 | Gauntlets of Accuracy (18349) | 13.9 |  |  |  | 13.9 | 21.2 | 13.9 | top, guide |  |
| 8 | Edgemaster's Handguards (14551) | 11.5 |  | 9.1 |  | 20.5 | 20.7 | 20.4 | top, guide |  |
| 9 | Wildstalker's Gauntlets (273901) | 20.5 |  |  |  | 20.5 | 19.7 | 20.4 | top |  |
| 10 | Bloodmail Gauntlets (14615) | 15.2 |  |  | 4.4 | 19.7 | 19.1 | 19.6 | top |  |
| 11 | Raider Gloves (272099) | 18.8 |  |  |  | 18.8 | 18.0 | 18.8 | top, current |  |
| 12 | Thunderwake Handguards (278510) | 10.6 |  |  |  | 10.6 | 18.0 | 10.7 | top |  |
| 13 | Gordok's Gloves (18368) | 17.5 |  |  |  | 17.5 | 16.8 | 17.5 | top, guide |  |
| 14 | Gloves of Bitter Service (278464) | 10.0 |  |  |  | 10.0 | 17.4 | 10.0 | top |  |
| 15 | Mourning Handguards (279257) | 16.6 |  |  |  | 16.6 | 15.9 | 16.6 | top |  |
| 16 | Raider Gloves (272100) | 16.2 |  |  |  | 16.2 | 15.5 | 16.2 | top, guide |  |
| 17 | Grovekeeper Gauntlets (280991) | 15.9 |  |  |  | 15.9 | 15.8 | 15.7 | top, unvalued: set not in the sim |  |
| 18 | Dreadmist Wraps (16705) | 7.9 |  |  | 0.4 | 8.2 | 15.8 | 8.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Starbreaker Gauntlets (278496) | 15.4 |  |  |  | 15.4 | 14.8 | 15.4 | top |  |
| 20 | Godhunter Grips (278390) | 15.3 |  |  |  | 15.3 | 14.6 | 15.3 | top |  |
| 21 | Gauntlets of Elements (16672) | 8.0 |  |  | 0.5 | 8.5 | 15.2 | 8.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Cadaverous Gloves (14640) | 12.0 |  |  | 2.3 | 14.3 | 13.7 | 14.3 | top |  |
| 23 | Brightspark Gloves (18387) | 14.1 |  |  |  | 14.1 | 13.5 | 14.1 | top |  |
| 24 | Beaststalker's Gloves (16676) | 11.3 |  |  | 2.7 | 14.0 | 13.5 | 14.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Timbermaw Brawlers (19049) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 26 | Gauntlets of Deftness (22410) | 13.6 |  |  |  | 13.6 | 13.0 | 13.6 | guide |  |
| 27 | Shadowcraft Gloves (16712) | 10.7 |  |  | 2.7 | 13.4 | 12.9 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Beastmaster's Gauntlets (226883) | 11.3 |  |  | 1.8 | 13.1 | 12.6 | 13.1 | guide |  |
| 31 | Slaghide Gauntlets of the Falcon (13258, suffix 456) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | guide |  |
| 78 | Savage Gladiator Grips (11730) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | unvalued: set not in the sim |  |
| 106 | Grovekeeper Grips (281003) | 6.3 |  |  |  | 6.3 | 6.0 | 6.3 | unvalued: set not in the sim |  |
| 107 | Wildheart Gloves (16717) | 3.0 |  |  | 3.1 | 6.1 | 6.0 | 6.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Gloves (16684) | 4.7 |  |  | 0.4 | 5.1 | 4.9 | 5.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Devout Gloves (16692) | 3.4 |  |  | 0.4 | 3.8 | 3.6 | 3.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Trueaim Gauntlets (13255) | 0.0 |  | 2.7 |  | 2.7 | 2.7 | 2.7 | guide |  |

## waist (34 of 1284 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 25.8 |  |  |  | 25.8 | 25.2 | 25.7 | top | yes |
| 2 | Marksman's Girdle (22232) | 17.4 |  |  |  | 17.4 | 24.5 | 17.4 | top, guide |  |
| 3 | Moonsplitter Cord (278308) | 24.2 |  |  |  | 24.2 | 23.3 | 24.2 | top |  |
| 4 | Wildkeeper's Cord (278204) | 11.9 |  |  |  | 11.9 | 23.2 | 12.0 | top |  |
| 5 | Defiler's Chain Girdle (20150) | 18.4 |  |  | 2.8 | 21.2 | 20.5 | 21.2 | top, guide |  |
| 6 | Defiler's Leather Girdle (20190) | 18.4 |  |  | 2.8 | 21.2 | 20.5 | 21.2 | top |  |
| 7 | Warpwood Binding (18393) | 18.6 |  |  |  | 18.6 | 17.9 | 18.6 | top, current |  |
| 8 | Ranger's Belt (272397) | 18.4 |  |  |  | 18.4 | 17.6 | 18.4 | top, guide |  |
| 9 | Clutch of Andros (13956) | 10.9 |  |  |  | 10.9 | 18.3 | 11.0 | top |  |
| 10 | Waistband of Ala'ro (278320) | 10.6 |  |  |  | 10.6 | 18.0 | 10.7 | top |  |
| 11 | Belt of Endless Marches (278256) | 17.7 |  |  |  | 17.7 | 16.9 | 17.7 | top |  |
| 12 | Bloodmail Belt (14614) | 13.1 |  |  | 4.4 | 17.5 | 16.9 | 17.5 | top |  |
| 13 | Belt of Faded Steps (278416) | 17.3 |  |  |  | 17.3 | 16.6 | 17.3 | top |  |
| 14 | Defiler's Mail Girdle (20195) | 14.4 |  |  | 2.8 | 17.2 | 16.7 | 17.2 | top |  |
| 15 | Warbelt of the Wildlord (279497) | 17.1 |  |  |  | 17.1 | 16.4 | 17.2 | top |  |
| 16 | Girdle of Soothing Winds (278295) | 16.9 |  |  |  | 16.9 | 16.2 | 16.8 | top |  |
| 17 | Ban'thok Sash (11662) | 8.9 |  |  |  | 8.9 | 16.4 | 8.9 | top |  |
| 18 | Grovemender's Cinch (278392) | 15.5 |  |  |  | 15.5 | 14.9 | 15.5 | top |  |
| 19 | Belt of the Archmage (18405) | 15.3 |  |  |  | 15.3 | 14.7 | 15.3 | top |  |
| 20 | Defiler's Lizardhide Girdle (20171) | 14.4 |  |  | 0.2 | 14.6 | 14.1 | 14.6 | top |  |
| 21 | Defiler's Chain Girdle (20151) | 14.6 |  |  |  | 14.6 | 14.1 | 14.6 | top |  |
| 22 | Defiler's Leather Girdle (20193) | 14.6 |  |  |  | 14.6 | 14.1 | 14.6 | top |  |
| 23 | Beastmaster's Belt (226888) | 12.4 |  |  | 1.8 | 14.3 | 13.7 | 14.3 | top, guide |  |
| 24 | Might of the Timbermaw (19044) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 25 | Beaststalker's Belt (16680) | 10.8 |  |  | 2.7 | 13.5 | 13.1 | 13.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shadowcraft Belt (16713) | 10.7 |  |  | 2.7 | 13.4 | 12.9 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cadaverous Belt (14636) | 10.9 |  |  | 2.3 | 13.2 | 12.7 | 13.2 | set partner |  |
| 29 | Belt of the Trickster (22325) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | guide |  |
| 58 | Sash of the Grand Hunt (22207) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | guide |  |
| 74 | Wildheart Belt (16716) | 5.5 |  |  | 3.1 | 8.6 | 8.3 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Cord of Elements (16673) | 8.0 |  |  | 0.5 | 8.5 | 8.1 | 8.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Belt (16685) | 7.1 |  |  | 0.4 | 7.4 | 7.1 | 7.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Belt (16696) | 6.4 |  |  | 0.4 | 6.8 | 6.5 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Belt (16702) | 5.0 |  |  | 0.4 | 5.4 | 5.2 | 5.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (35 of 1569 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 34.7 |  |  |  | 34.7 | 41.2 | 34.8 | top, current | yes |
| 2 | Leggings of Borrowed Flesh (278436) | 33.8 |  |  |  | 33.8 | 32.4 | 33.8 | top |  |
| 3 | Wildstalker's Legguards (280895) | 27.6 |  |  | 4.6 | 32.2 | 31.1 | 32.2 | top |  |
| 4 | Plaguehound Leggings (18736) | 22.7 |  |  |  | 22.7 | 29.6 | 22.7 | top, guide |  |
| 5 | Blademaster Leggings (12963) | 20.8 |  |  |  | 20.8 | 27.8 | 20.8 | top, guide |  |
| 6 | Devilsaur Leggings (15062) | 21.7 |  |  | 5.1 | 26.8 | 25.9 | 26.8 | top, guide |  |
| 7 | Wildstalker's Legguards (273900) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top, guide |  |
| 8 | Outrider's Leather Pants (22740) | 25.6 |  |  |  | 25.6 | 24.5 | 25.5 | top |  |
| 9 | Greatbear Legguards (278958) | 24.9 |  |  |  | 24.9 | 24.5 | 24.8 | top |  |
| 10 | Dusksong Dungarees (278294) | 24.4 |  |  |  | 24.4 | 23.4 | 24.4 | top |  |
| 11 | Defias Enforcer's Legguards (276746) | 16.8 |  |  |  | 16.8 | 24.0 | 16.8 | top, guide: set not in the sim |  |
| 12 | Legguards of the Chromatic Defier (12903) | 22.8 |  |  |  | 22.8 | 21.8 | 22.8 | top, guide |  |
| 13 | Beaststalker's Pants (16678) | 19.9 |  |  | 2.7 | 22.7 | 21.8 | 22.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Black Dragonscale Leggings (15052) | 14.7 |  |  | 7.2 | 21.9 | 21.3 | 21.9 | top |  |
| 15 | Beastmaster's Pants (226882) | 19.8 |  |  | 1.8 | 21.6 | 20.8 | 21.6 | top, guide |  |
| 16 | Legguards of Bitter Cold (278611) | 21.5 |  |  |  | 21.5 | 20.6 | 21.5 | top |  |
| 17 | Leggings of Destruction (18524) | 21.4 |  |  |  | 21.4 | 20.5 | 21.3 | top, guide |  |
| 18 | Wildweave Pants (278389) | 13.8 |  |  |  | 13.8 | 21.0 | 13.8 | top |  |
| 19 | Overgrowth Leggings (279516) | 13.2 |  |  |  | 13.2 | 20.5 | 13.2 | top |  |
| 20 | Bloodmail Legguards (14612) | 15.7 |  |  | 4.4 | 20.2 | 19.5 | 20.2 | top |  |
| 21 | Stormshroud Pants (15057) | 18.3 |  |  | 1.6 | 19.9 | 19.2 | 19.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Outrider's Mail Leggings (22676) | 19.8 |  |  |  | 19.8 | 19.0 | 19.7 | top |  |
| 23 | Grovekeeper Kilt (280995) | 19.5 |  |  |  | 19.5 | 18.6 | 19.5 | top, unvalued: set not in the sim |  |
| 30 | Shadowcraft Pants (16709) | 14.6 |  |  | 2.7 | 17.4 | 16.8 | 17.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Magister's Leggings (16687) | 9.6 |  |  | 0.4 | 10.0 | 16.6 | 10.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Cadaverous Leggings (14638) | 14.2 |  |  | 2.3 | 16.4 | 15.8 | 16.4 | set partner |  |
| 48 | Windrunner Legguards (13130) | 15.8 |  |  |  | 15.8 | 15.2 | 15.8 | guide |  |
| 58 | Grovekeeper Leggings (280989) | 14.8 |  |  |  | 14.8 | 14.2 | 14.9 | unvalued: set not in the sim |  |
| 70 | Infernal Trickster Leggings (17754) | 14.2 |  | -0.2 |  | 14.0 | 13.4 | 14.0 | guide |  |
| 71 | Savage Gladiator Leggings (11728) | 13.8 |  |  |  | 13.8 | 13.2 | 13.8 | unvalued: set not in the sim |  |
| 93 | Wildheart Kilt (16719) | 8.1 |  |  | 3.1 | 11.2 | 10.8 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Grovekeeper Trousers (281001) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | unvalued: set not in the sim |  |
| 129 | Kilt of Elements (16668) | 5.8 |  |  | 0.5 | 6.3 | 6.0 | 6.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Skirt (16694) | 5.1 |  |  | 0.4 | 5.5 | 5.2 | 5.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Dreadmist Leggings (16699) | 5.1 |  |  | 0.4 | 5.4 | 5.2 | 5.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 1310 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildstalker's Greaves (280894) | 17.8 |  |  | 4.6 | 22.5 | 29.6 | 22.5 | top | yes |
| 2 | Boots of Emerald Lightning (278444) | 22.0 |  |  |  | 22.0 | 28.9 | 22.0 | top |  |
| 3 | Summitrider Footpads (278274) | 13.5 |  |  |  | 13.5 | 27.0 | 13.5 | top |  |
| 4 | Bloodmail Boots (14616) | 15.3 |  |  | 4.4 | 19.7 | 26.9 | 19.8 | top, guide |  |
| 5 | Windreaver Greaves (13967) | 18.0 |  |  |  | 18.0 | 25.1 | 18.1 | top, current |  |
| 6 | Pulsewalker Boots (278919) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 7 | Stillwater Striders (278930) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 8 | Wildstalker's Greaves (273903) | 16.4 |  |  |  | 16.4 | 22.8 | 16.5 | top |  |
| 9 | Foreststalker Treads (278480) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 10 | Shadowcraft Boots (16711) | 13.8 |  |  | 2.7 | 16.5 | 18.3 | 16.6 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Kayser's Boots of Precision (22231) | 10.9 |  |  |  | 10.9 | 18.3 | 10.9 | top |  |
| 12 | Beastmaster's Treads (226881) | 16.2 |  |  | 1.8 | 18.0 | 17.3 | 18.0 | top, guide |  |
| 13 | Grovekeeper Sandals (280996) | 17.5 |  |  |  | 17.5 | 16.7 | 17.5 | top, unvalued: set not in the sim |  |
| 14 | Grovekeeper Stompers (281002) | 10.0 |  |  |  | 10.0 | 17.4 | 10.0 | top, unvalued: set not in the sim |  |
| 15 | Greaves of Withering Despair (22240) | 8.8 |  |  |  | 8.8 | 16.3 | 8.9 | top |  |
| 16 | Beaststalker's Boots (16675) | 13.2 |  |  | 2.7 | 15.9 | 15.4 | 16.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Grovewalker Treads (278211) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top |  |
| 18 | Apprentice's Protective Treads (280078) | 15.6 |  |  |  | 15.6 | 15.0 | 15.6 | top, guide |  |
| 19 | Shriekstep Slippers (278463) | 6.1 |  |  |  | 6.1 | 15.3 | 6.1 | top |  |
| 20 | Scalegut Treaders (275618) | 15.0 |  |  |  | 15.0 | 14.4 | 15.1 | top, guide |  |
| 21 | Grovekeeper Treads (280990) | 8.4 |  |  |  | 8.4 | 14.4 | 8.5 | unvalued: set not in the sim |  |
| 22 | Defiler's Leather Boots (20186) | 11.4 |  |  | 2.8 | 14.2 | 13.7 | 14.2 | top |  |
| 23 | Defiler's Chain Greaves (20154) | 11.2 |  |  | 2.8 | 14.1 | 13.6 | 14.1 | top |  |
| 24 | Defiler's Mail Greaves (20199) | 11.2 |  |  | 2.8 | 14.1 | 13.6 | 14.1 | top |  |
| 25 | Swiftwalker Boots (12553) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 26 | Timmy's Galoshes (13402) | 13.6 |  |  |  | 13.6 | 13.0 | 13.6 | top |  |
| 29 | Mongoose Boots (18506) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | guide |  |
| 43 | Defiler's Lizardhide Boots (20167) | 11.5 |  |  | 0.2 | 11.8 | 11.3 | 11.8 | set partner |  |
| 55 | Savage Gladiator Greaves (11731) | 11.2 |  |  |  | 11.2 | 10.8 | 11.3 | unvalued: set not in the sim |  |
| 91 | Cadaverous Walkers (14641) | 6.5 |  |  | 2.3 | 8.8 | 8.5 | 8.8 | set partner |  |
| 99 | Defias Enforcer's Prowlers (287021) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | unvalued: set not in the sim |  |
| 103 | Boots of Elements (16670) | 6.1 |  |  | 0.5 | 6.6 | 6.3 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Boots (16715) | 3.0 |  |  | 3.1 | 6.1 | 6.0 | 6.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Boots (16682) | 4.9 |  |  | 0.4 | 5.2 | 5.0 | 5.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Devout Sandals (16691) | 3.3 |  |  | 0.4 | 3.7 | 3.5 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Sandals (16704) | 2.7 |  |  | 0.4 | 3.1 | 2.9 | 3.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Stormcloth Boots (10039) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: set not in the sim |  |

## finger (32 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 15.2 |  |  |  | 15.2 | 26.4 | 15.3 | top |  |
| 2 | Don Julio's Band (19325) | 18.1 |  |  |  | 18.1 | 25.2 | 18.1 | top, current | yes |
| 3 | Warden's Signet of Ferocity (275981) | 14.4 |  |  |  | 14.4 | 21.6 | 14.4 | top, guide |  |
| 4 | Loop of Lingering Echoes (278433) | 21.4 |  |  |  | 21.4 | 20.6 | 21.4 | top | yes |
| 5 | Cutthroat's Signet (272408) | 13.3 |  |  |  | 13.3 | 20.6 | 13.3 | top, current |  |
| 6 | Watcher's Signet of Ferocity (275976) | 13.3 |  |  |  | 13.3 | 20.6 | 13.3 | top |  |
| 7 | Tracker's Signet of Ferocity (275972) | 11.6 |  |  |  | 11.6 | 19.0 | 11.7 | top |  |
| 8 | Band of the Better Half (284716) | 18.7 |  |  |  | 18.7 | 18.7 | 18.5 | top, unvalued: set not in the sim |  |
| 9 | Tarnished Elven Ring (18500) | 10.9 |  |  |  | 10.9 | 18.4 | 11.0 | top, guide |  |
| 10 | Blackstone Ring (17713) | 10.5 |  |  |  | 10.5 | 18.0 | 10.6 | top, guide |  |
| 11 | Initiate's Signet of Ferocity (275968) | 10.5 |  |  |  | 10.5 | 18.0 | 10.6 | top |  |
| 12 | Channeler's Ring (272406) | 10.0 |  |  |  | 10.0 | 17.4 | 10.0 | top, guide |  |
| 13 | Ring of Violet Diamonds (278921) | 17.0 |  |  |  | 17.0 | 16.9 | 16.9 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 7.0 |  |  |  | 7.0 | 16.1 | 7.0 | top |  |
| 15 | Ring of Demonic Guile (18314) | 8.2 |  |  |  | 8.2 | 15.7 | 8.2 | top, guide |  |
| 16 | Venomvessel Ring (280015) | 5.6 |  |  |  | 5.6 | 14.0 | 5.6 | top, guide |  |
| 17 | Rune Band of Wizardry (22339) | 5.9 |  |  |  | 5.9 | 13.5 | 5.9 | top |  |
| 18 | Ring of Last Light (278311) | 13.3 |  |  |  | 13.3 | 12.8 | 13.2 | top |  |
| 19 | Dragonslayer's Signet (18403) | 13.0 |  |  |  | 13.0 | 12.5 | 12.9 | top |  |
| 20 | Painweaver Band (13098) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | top, guide |  |
| 21 | Nighthunt Signet (278547) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | top |  |
| 22 | Initiate's Signet of Vigilance (275971) | 11.5 |  |  |  | 11.5 | 11.6 | 11.4 | top |  |
| 23 | Tracker's Signet of Vigilance (275975) | 11.5 |  |  |  | 11.5 | 11.6 | 11.4 | top |  |
| 24 | Watcher's Signet of Vigilance (275980) | 11.5 |  |  |  | 11.5 | 11.6 | 11.4 | top |  |
| 25 | Warden's Signet of Vigilance (275984) | 11.5 |  |  |  | 11.5 | 11.6 | 11.4 | top |  |
| 26 | Amalgam's Band (22326) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top, guide |  |
| 27 | Eagle's Head Signet (260217) | 10.7 |  |  |  | 10.7 | 10.2 | 10.7 | top, guide |  |
| 30 | Signet of the Soulless Rider (284102) | 6.4 |  |  |  | 6.4 | 10.0 | 6.4 | unvalued: set not in the sim |  |
| 34 | Opal Ring of the Falcon (11980, suffix 446) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | guide |  |
| 38 | Prismatic Band of the Falcon (12017, suffix 444) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | guide |  |
| 47 | Innervating Band (18701) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | guide |  |
| 139 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 23.6 |  |  | 23.6 | 23.6 | 23.6 | top, current | yes |
| 2 | Darkmoon Card: Maelstrom (19289) | 0.0 | 21.2 |  |  | 21.2 | 21.2 | 21.2 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 9.2 | 11.1 |  |  | 20.2 | 19.9 | 20.2 | top, guide |  |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | top |  |
| 5 | Prism of Duality (278304) | 6.1 |  |  |  | 6.1 | 15.3 | 6.1 | top |  |
| 6 | Adaptive Combat Assistant (272437) | 12.6 | 0.5 |  |  | 13.2 | 13.3 | 13.0 | top, guide |  |
| 7 | Hand of Justice (11815) | 3.3 | 10.0 |  |  | 13.3 | 13.1 | 13.3 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 5.1 |  |  |  | 5.1 | 12.7 | 5.1 | top, guide |  |
| 9 | Rune of the Guard Captain (19120) | 7.4 |  |  |  | 7.4 | 12.6 | 7.4 | top, guide |  |
| 10 | Behemoth Bones (280065) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, guide |  |
| 11 | Counterattack Lodestone (18537) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | top, guide |  |
| 12 | The Hanging Thread (278939) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | top |  |
| 13 | Flamebreak Talisman (280071) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top, guide |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 15 | Cannonball Runner (13382) | 2.5 |  |  |  | 2.5 | 6.4 | 2.6 | top, unvalued: unmodelled use |  |
| 16 | Barov Peasant Caller (14022) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 17 | Royal Seal of Eldre'Thalas (18473) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 20 | Jewel of the Guard Captain (270225) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top |  |
| 21 | Thaelemaches' Talisman (276337) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 32 | Infernal Lasso (219345) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (62 of 1290 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Teebu's Blazing Longsword (1728) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, top one-hand, current | yes |
| 2 | Deathbringer (17068) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top, top one-hand |  |
| 3 | Sword of Zeal (6622) | 0.0 | 17.7 | -20.9 |  | -3.3 | -3.3 | -3.3 | top, top one-hand, guide |  |
| 4 | Dreadmire Hatchet (278227) | 3.0 |  | -7.3 |  | -4.3 | -4.4 | -4.3 | top, top one-hand |  |
| 5 | Dal'Rend's Sacred Charge (12940) | 10.3 |  | -21.4 | 6.8 | -4.3 | -4.7 | -4.4 | top, top one-hand, guide |  |
| 6 | Axe of the Deep Woods (811) | 0.0 | 15.1 | -23.3 |  | -8.2 | -8.2 | -8.2 | top, top one-hand, guide |  |
| 7 | Krol Blade (2244) | 11.1 |  | -23.0 |  | -11.9 | -12.3 | -11.9 | top, top one-hand, guide |  |
| 8 | Vis'kag the Bloodletter (17075) | 0.0 | 9.3 | -21.8 |  | -12.5 | -12.5 | -12.5 | top, top one-hand |  |
| 9 | Thrash Blade (17705) | 0.0 | 27.8 | -40.8 |  | -13.0 | -13.0 | -13.0 | top, top one-hand |  |
| 10 | Ironwood Blade (279259) | 7.3 |  | -28.2 |  | -20.9 | -13.3 | -20.9 | top, top one-hand |  |
| 11 | Frostbite (19103) | 4.1 |  | -20.3 |  | -16.2 | -16.4 | -16.2 | top, top one-hand, guide |  |
| 12 | Yjn'raathma, Sword of the Still Wind (278224) | 5.9 |  | -22.1 |  | -16.3 | -16.5 | -16.3 | top |  |
| 13 | Legionnaire's Sword (19550) | 3.6 |  | -23.3 |  | -19.8 | -19.9 | -19.8 | top |  |
| 14 | Rumination (278218) | 5.5 |  | -25.3 |  | -19.8 | -20.0 | -19.8 | top |  |
| 15 | Blade of Senseless Slaughter (284101) | 5.3 |  | -25.5 |  | -20.1 | -20.3 | -20.1 | top, unvalued: set not in the sim |  |
| 16 | Frostguard (12797) | 0.0 | 0.0 | -20.9 |  | -20.9 | -20.9 | -20.9 | top |  |
| 17 | Ebon Hilt of Marduk (14576) | 0.0 | 6.1 | -30.5 |  | -24.4 | -24.4 | -24.4 | top |  |
| 18 | Bagh Nakh (250618) | 7.6 |  | -32.0 |  | -24.4 | -24.7 | -24.4 | top, guide |  |
| 19 | Assassination Blade (13036) | 10.0 |  | -34.7 |  | -24.7 | -25.0 | -24.7 | top |  |
| 20 | Bloodrazor (809) | 5.5 | 5.0 | -35.7 |  | -25.3 | -25.5 | -25.3 | top |  |
| 23 | Demonfork (12621) | 0.0 |  | -28.0 |  | -28.0 | -28.0 | -28.0 | unvalued: unmodelled chance on hit |  |
| 24 | Dragon's Call (10847) | 0.0 | 11.9 | -40.5 |  | -28.6 | -28.6 | -28.6 | guide |  |
| 44 | Eskhandar's Right Claw (18203) | 0.0 | 32.5 | -80.1 | 3.1 | -44.6 | -44.6 | -44.6 | set partner |  |
| 68 | Felstriker (12590) | 0.0 | 25.2 | -85.7 |  | -60.5 | -60.5 | -60.5 | guide |  |
| 70 | Talon of Tor'Rel (280012) | 4.4 |  | -65.0 |  | -60.7 | -60.9 | -60.7 | guide |  |
| 100 | Silent Fang (13953) | 0.0 |  | -79.7 |  | -79.7 | -79.7 | -79.7 | unvalued: unmodelled chance on hit |  |
| 106 | Strataspike (278614) | 30.3 |  | -114.8 |  | -84.5 | -85.7 | -84.5 | top two-hand |  |
| 107 | Jang'thraze the Protector (9380) | 0.0 |  | -84.7 |  | -84.7 | -84.7 | -84.7 | unvalued: unmodelled use, chance on hit |  |
| 108 | Jang'thraze the Protector (11086) | 0.0 |  | -84.7 |  | -84.7 | -84.7 | -84.7 | unvalued: unmodelled use, chance on hit |  |
| 109 | Hurd Smasher (13198) | 0.0 |  | -84.7 |  | -84.7 | -84.7 | -84.7 | unvalued: unmodelled chance on hit |  |
| 124 | King Mosh's Tooth (286613) | 10.0 |  | -106.1 |  | -96.1 | -96.5 | -96.1 | guide |  |
| 126 | Alcor's Sunrazor (14555) | 0.0 | 9.1 | -105.6 |  | -96.5 | -96.5 | -96.5 | guide |  |
| 132 | Blackblade of Shahram (12592) | 0.0 | 29.8 | -130.4 |  | -100.6 | -100.6 | -100.6 | top two-hand |  |
| 134 | Blackmaw Chopper (278669) | 29.6 |  | -140.0 |  | -110.5 | -100.7 | -110.4 | top two-hand |  |
| 136 | Bonescraper (13368) | 8.2 |  | -109.2 |  | -101.0 | -101.4 | -101.0 | guide |  |
| 138 | The Blackrock Slicer (13285) | 0.0 | 34.4 | -137.0 |  | -102.6 | -102.6 | -102.6 | top two-hand, guide |  |
| 148 | Frightalon (14024) | 5.5 |  | -110.5 |  | -105.0 | -105.2 | -105.0 | guide |  |
| 153 | Warblade of Caer Darrow (13982) | 0.0 | 43.6 | -151.7 |  | -108.1 | -108.1 | -108.1 | top two-hand |  |
| 157 | Brain Hacker (1263) | 9.2 | 21.4 | -140.5 |  | -109.9 | -110.3 | -110.0 | top two-hand, guide |  |
| 159 | Blackhand Doomsaw (12583) | 0.0 | 36.1 | -146.4 |  | -110.3 | -110.3 | -110.3 | top two-hand |  |
| 164 | Demonshear (13348) | 0.0 | 19.8 | -134.0 |  | -114.2 | -114.2 | -114.2 | top two-hand, guide |  |
| 165 | Enchanted Azsharite Felbane Dagger (10697) | 4.9 |  | -119.1 |  | -114.2 | -114.4 | -114.2 | unvalued: unmodelled use |  |
| 166 | Destiny (647) | 2.7 | 24.5 | -141.6 |  | -114.4 | -114.5 | -114.4 | top two-hand |  |
| 171 | Hexcalibur (278661) | 13.2 |  | -130.0 |  | -116.8 | -117.3 | -116.8 | top two-hand |  |
| 175 | Arcanite Reaper (12784) | 16.9 |  | -136.9 |  | -120.0 | -120.8 | -120.0 | guide |  |
| 177 | Treant's Bane (18538) | 21.1 | 11.5 | -154.3 |  | -121.8 | -122.5 | -121.8 | guide |  |
| 180 | Julie's Dagger (6660) | 0.0 |  | -124.1 |  | -124.1 | -124.1 | -124.1 | unvalued: unmodelled chance on hit |  |
| 186 | Ice Barbed Spear (19106) | 15.8 |  | -144.1 |  | -128.3 | -128.9 | -128.2 | guide |  |
| 189 | Beastslayer's Trident (279910) | 23.4 |  | -164.4 |  | -141.0 | -129.4 | -141.0 | guide |  |
| 191 | Dreadforge Retaliator (11931) | 20.6 |  | -151.1 |  | -130.5 | -131.3 | -130.5 | guide |  |
| 192 | Huntsman's Harpoon (22314) | 17.6 |  | -149.7 |  | -132.1 | -132.8 | -132.1 | guide |  |
| 208 | Blade of Hanna (2801) | 0.0 | 15.4 | -156.7 |  | -141.3 | -141.3 | -141.3 | guide |  |
| 245 | Darkspear (12802) | 0.0 |  | -164.6 |  | -164.6 | -164.6 | -164.6 | unvalued: unmodelled chance on hit |  |
| 246 | Stoneslayer (9418) | 0.0 |  | -164.7 |  | -164.7 | -164.7 | -164.7 | unvalued: unmodelled chance on hit |  |
| 253 | Blight (7959) | 0.0 |  | -169.1 |  | -169.1 | -169.1 | -169.1 | unvalued: unmodelled chance on hit |  |
| 263 | Truesilver Champion (7960) | 0.0 |  | -175.3 |  | -175.3 | -175.3 | -175.3 | unvalued: unmodelled chance on hit |  |
| 273 | Dark Iron Sunderer (11607) | 0.0 |  | -180.1 |  | -180.1 | -180.1 | -180.1 | unvalued: unmodelled chance on hit |  |
| 274 | Smoldering Claw (12243) | 0.0 |  | -181.1 |  | -181.1 | -181.1 | -181.1 | unvalued: unmodelled chance on hit |  |
| 276 | Enchanted Azsharite Felbane Staff (10698) | 10.9 |  | -192.6 |  | -181.7 | -182.2 | -181.7 | unvalued: unmodelled use |  |
| 280 | Bleakwood Hew (12769) | 3.0 |  | -185.8 |  | -182.8 | -182.9 | -182.8 | unvalued: unmodelled chance on hit |  |
| 288 | Sprinter's Sword (18410) | 0.0 |  | -189.1 |  | -189.1 | -189.1 | -189.1 | unvalued: unmodelled chance on hit |  |
| 294 | Spire of the Stoneshaper (12532) | 9.2 |  | -204.7 |  | -195.5 | -196.0 | -195.5 | unvalued: unmodelled use |  |

## offhand (28 of 525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 7.5 |  |  |  | 7.5 | 7.5 | 7.4 | top, current | yes |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 4.3 | 1.7 |  | 6.0 | 6.0 | 6.0 | top, guide |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 5.1 |  | -8.2 |  | -3.1 | 4.6 | -3.0 | top |  |
| 4 | Flurry Axe (871) | 0.0 | 18.9 | -15.1 |  | 3.8 | 3.8 | 3.8 | top |  |
| 5 | Eskhandar's Left Claw (18202) | 6.6 | 3.3 | -10.3 | 3.1 | 2.7 | 2.4 | 2.7 | top |  |
| 6 | Bonescraper (13368) | 8.2 |  | -5.6 |  | 2.6 | 2.2 | 2.6 | top, guide |  |
| 7 | Felstriker (12590) | 0.0 | 12.4 | -10.5 |  | 1.9 | 1.9 | 1.9 | top, guide |  |
| 8 | Shadowblade (2163) | 8.0 | 2.8 | -18.3 |  | -7.5 | 0.0 | -7.5 | top |  |
| 9 | Frightalon (14024) | 5.5 |  | -6.2 |  | -0.7 | -0.9 | -0.7 | top, guide |  |
| 10 | King Mosh's Tooth (286613) | 10.0 |  | -13.1 |  | -3.1 | -3.5 | -3.1 | top, guide |  |
| 11 | Tooth of the Matriarch (280021) | 10.4 |  | -14.1 |  | -3.6 | -4.0 | -3.6 | top |  |
| 12 | Scarlet Kris (5267) | 5.9 |  | -10.2 |  | -4.4 | -4.6 | -4.4 | top |  |
| 13 | Hookfang Shanker (11635) | 0.0 | 5.1 | -9.6 |  | -4.5 | -4.5 | -4.5 | top |  |
| 14 | Julie's Dagger (6660) | 0.0 |  | -5.5 |  | -5.5 | -5.5 | -5.5 | top, unvalued: unmodelled chance on hit |  |
| 15 | Scout's Blade (19542) | 7.6 |  | -14.0 |  | -6.4 | -6.7 | -6.3 | top |  |
| 16 | Darrowspike (13984) | 0.0 | 3.6 | -10.2 |  | -6.6 | -6.6 | -6.6 | top |  |
| 17 | Lefty's Brass Knuckle (22317) | 9.2 |  | -15.9 |  | -6.7 | -7.1 | -6.7 | top |  |
| 18 | Bone Slicing Hatchet (18737) | 7.6 |  | -14.7 |  | -7.1 | -7.4 | -7.1 | top |  |
| 19 | Tunnelweb Pincer (280085) | 8.0 |  | -15.6 |  | -7.6 | -7.9 | -7.6 | top |  |
| 20 | Heartseeker (12783) | 11.5 |  | -19.2 |  | -7.7 | -8.1 | -7.7 | top |  |
| 21 | Talon of Tor'Rel (280012) | 4.4 |  | -13.2 |  | -8.8 | -9.0 | -8.8 | guide |  |
| 24 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -16.7 | 6.8 | -9.8 | -9.8 | -9.8 | guide |  |
| 25 | Enchanted Azsharite Felbane Dagger (10697) | 4.9 |  | -14.9 |  | -10.0 | -10.2 | -10.0 | unvalued: unmodelled use |  |
| 68 | Hurd Smasher (13198) | 0.0 |  | -21.8 |  | -21.8 | -21.8 | -21.8 | unvalued: unmodelled chance on hit |  |
| 69 | Dragon's Call (10847) | 0.0 | 9.4 | -31.5 |  | -22.1 | -22.1 | -22.1 | guide |  |
| 80 | Jang'thraze the Protector (9380) | 0.0 |  | -25.1 |  | -25.1 | -25.1 | -25.1 | unvalued: unmodelled use, chance on hit |  |
| 93 | Bagh Nakh (250618) | 7.6 |  | -36.2 |  | -28.6 | -28.9 | -28.6 | guide |  |
| 97 | Frostbite (19103) | 4.1 |  | -33.0 |  | -28.9 | -29.0 | -28.9 | guide |  |

## ranged (22 of 335 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 8.9 |  | 0.1 |  | 9.0 | 16.5 | 9.1 | top | yes |
| 2 | Satyr's Bow (18323) | 6.2 |  | 0.1 |  | 6.3 | 13.9 | 6.3 | top, guide |  |
| 3 | Blackcrow (12651) | 6.3 |  |  |  | 6.3 | 13.1 | 6.4 | top, current |  |
| 4 | Deep Jungle Rifle (280020) | 6.4 |  | 0.4 |  | 6.8 | 10.4 | 6.8 | top, guide |  |
| 5 | Precisely Calibrated Boomstick (2100) | 8.7 |  | 0.3 |  | 9.0 | 8.6 | 8.9 | top |  |
| 6 | Truesight Rifle (280083) | 6.8 |  | 0.3 |  | 7.0 | 6.8 | 7.0 | top, guide |  |
| 7 | Ancient Bone Bow (18680) | 6.4 |  | 0.2 |  | 6.6 | 6.4 | 6.7 | top, guide |  |
| 8 | Escape Plan (287026) | 6.4 |  | 0.2 |  | 6.6 | 6.4 | 6.7 | top, guide |  |
| 9 | Bloodseeker (19107) | 6.3 |  | 0.3 |  | 6.6 | 6.4 | 6.6 | top, guide |  |
| 10 | Riphook (12653) | 6.0 |  | 0.3 |  | 6.3 | 6.0 | 6.3 | top, guide |  |
| 11 | Eaglehorn Long Bow (13023) | 5.9 |  | 0.3 |  | 6.2 | 5.9 | 6.2 | top, guide |  |
| 12 | Archstrike Bow of the Falcon (15289, suffix 251) | 5.4 |  | 0.4 |  | 5.8 | 5.6 | 5.8 | top |  |
| 13 | Crystal Slugthrower (20722) | 5.5 |  | 0.3 |  | 5.8 | 5.5 | 5.8 | top |  |
| 14 | Heartseeking Crossbow (13040) | 5.3 |  | 0.4 |  | 5.7 | 5.5 | 5.7 | top, guide |  |
| 15 | Hawkeye Bow of Agility (15296, suffix 168) | 5.3 |  | 0.4 |  | 5.7 | 5.5 | 5.7 | top |  |
| 16 | Guttbuster (13139) | 5.5 |  | 0.1 |  | 5.6 | 5.3 | 5.6 | top |  |
| 17 | Houndmaster's Rifle (11629) | 5.0 |  | 0.4 |  | 5.4 | 5.2 | 5.4 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 4.7 |  | 0.1 |  | 4.8 | 4.6 | 4.8 | top |  |
| 19 | Blasthorn Bow of Agility (15288, suffix 167) | 4.7 |  | 0.1 |  | 4.8 | 4.6 | 4.8 | top |  |
| 21 | Burnside Rifle of Agility (15324, suffix 167) | 4.7 |  | 0.1 |  | 4.8 | 4.6 | 4.8 | top |  |
| 31 | Carapace Spine Crossbow (18738) | 2.9 |  | 0.1 |  | 3.0 | 2.9 | 3.0 | guide |  |
| 46 | Dwarven Hand Cannon (2099) | 0.0 |  | 0.3 |  | 0.3 | 0.3 | 0.3 | guide |  |

