# Shortlist: hunter_sv

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `585bdef3c2ea433b2e0e`, in 3m59s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.9% (below 8% hit).

Final set: hit 8.9% (above 8% hit).

Weights per point (the six largest):

- current: Crit 9.2362, Expertise 8.8404, Hit 5.6816, Agility 0.5732, Intellect 0.2977, Strength 0.2613
- below 8% hit: Hit 11.9470, Expertise 9.9567, Crit 9.0965, Agility 0.5545, Intellect 0.2889, Strength 0.2512
- above 8% hit: Expertise 10.0934, Crit 9.1702, Hit 5.7313, Agility 0.5713, Intellect 0.3000, Strength 0.2634

## head (34 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 20.6 |  |  |  | 20.6 | 33.0 | 20.6 | top, guide |  |
| 2 | Black Dragonscale Helm (252605) | 32.6 |  |  |  | 32.6 | 31.7 | 32.6 | top, guide | yes |
| 3 | Beastmaster's Cap (226887) | 23.0 |  |  | 1.8 | 24.8 | 30.5 | 24.8 | top, guide |  |
| 4 | Outlaw's Collar (279253) | 25.9 |  |  |  | 25.9 | 25.3 | 25.8 | top, current |  |
| 5 | Scarlet Executioner's Guise (284086) | 14.8 |  |  |  | 14.8 | 23.9 | 14.9 | top |  |
| 6 | Eye of Rend (12587) | 20.6 |  |  |  | 20.6 | 23.4 | 20.6 | top, guide |  |
| 7 | Backwood Helm (18421) | 23.1 |  |  |  | 23.1 | 22.5 | 23.0 | top, guide |  |
| 8 | Ragefury Eyepatch (11735) | 20.0 |  |  |  | 20.0 | 19.7 | 19.9 | top |  |
| 9 | Crown of Tyranny (13359) | 19.8 |  |  |  | 19.8 | 19.3 | 19.8 | top, guide |  |
| 10 | Dinofrill Casque (280019) | 19.0 |  |  |  | 19.0 | 18.5 | 18.9 | top, guide |  |
| 11 | Chief Architect's Monocle (11839) | 12.8 |  |  |  | 12.8 | 18.9 | 12.9 | top |  |
| 12 | Blue Dragonscale Helm (252604) | 12.5 |  |  |  | 12.5 | 18.6 | 12.6 | top |  |
| 13 | Deathmaw's Guise (282049) | 18.4 |  |  |  | 18.4 | 18.0 | 18.3 | top |  |
| 14 | Defias Enforcer's Mask (287019) | 16.8 |  |  |  | 16.8 | 17.6 | 18.1 | top, unvalued: set not in the sim |  |
| 15 | Beaststalker's Cap (16677) | 15.3 |  |  | 2.6 | 18.0 | 17.5 | 18.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Braincage (12549) | 11.6 |  |  |  | 11.6 | 17.7 | 11.7 | top |  |
| 17 | Tattered Leather Hood (18698) | 11.4 |  |  |  | 11.4 | 17.5 | 11.4 | top |  |
| 18 | Adventurer's Bandana of the Falcon (10261, suffix 470) | 16.5 |  |  |  | 16.5 | 16.0 | 16.6 | top, guide |  |
| 19 | Supreme Crown of the Falcon (15439, suffix 470) | 16.5 |  |  |  | 16.5 | 16.0 | 16.6 | top, guide |  |
| 20 | Triumphant Skullcap of the Falcon (15684, suffix 470) | 16.5 |  |  |  | 16.5 | 16.0 | 16.6 | top |  |
| 21 | Helm of Narv (2245) | 16.1 |  |  |  | 16.1 | 15.6 | 16.1 | top, guide |  |
| 22 | Masterwork Circlet of Agility (10272, suffix 370) | 16.0 |  |  |  | 16.0 | 15.5 | 16.0 | top |  |
| 23 | Helm of Fire (8348) | 9.7 | 6.2 |  |  | 16.0 | 15.7 | 16.0 | top |  |
| 27 | Grand Crown of the Falcon (15193, suffix 467) | 15.7 |  |  |  | 15.7 | 15.2 | 15.7 | top |  |
| 28 | Magnificent Helmet of the Falcon (15670, suffix 467) | 15.7 |  |  |  | 15.7 | 15.2 | 15.7 | top |  |
| 29 | Shadowcraft Cap (16707) | 13.0 |  |  | 2.6 | 15.7 | 15.2 | 15.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Wildheart Cowl (16720) | 7.8 |  |  | 3.0 | 10.8 | 10.6 | 10.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Magister's Crown (16686) | 9.6 |  |  | 0.4 | 9.9 | 9.6 | 10.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Coif of Elements (16667) | 9.4 |  |  | 0.4 | 9.8 | 9.5 | 9.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Savage Gladiator Helm (11729) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | unvalued: set not in the sim |  |
| 87 | Dreadmist Mask (16698) | 7.7 |  |  | 0.4 | 8.0 | 7.8 | 8.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Devout Crown (16693) | 7.6 |  |  | 0.4 | 7.9 | 7.7 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 152 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (24 of 518 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 12.0 |  |  |  | 12.0 | 18.0 | 12.1 | top, guide |  |
| 2 | Star of Mystaria (12103) | 9.5 |  |  |  | 9.5 | 17.6 | 9.6 | top, guide |  |
| 3 | Pendant of Celerity (22340) | 11.4 |  |  |  | 11.4 | 17.5 | 11.4 | top, guide |  |
| 4 | Mark of Fordring (15411) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top, current |  |
| 5 | Horn of Ve'han (275736) | 7.4 |  |  |  | 7.4 | 15.5 | 7.5 | top |  |
| 6 | Nacreous Shell Necklace (22403) | 8.6 |  |  |  | 8.6 | 14.8 | 8.7 | top, guide |  |
| 7 | Sentimental Locket (276740) | 7.5 |  |  |  | 7.5 | 13.7 | 7.6 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top, guide |  |
| 9 | Everstaring Abomination Eye (284097) | 5.7 |  |  |  | 5.7 | 11.9 | 5.7 | top |  |
| 10 | Tempest Talisman (18317) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 11 | Emberfury Talisman (12929) | 9.6 |  |  |  | 9.6 | 9.4 | 9.5 | top |  |
| 12 | Prismatic Pendant of the Falcon (12048, suffix 444) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top, guide |  |
| 13 | Vermilion Necklace of the Falcon (12027, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 14 | Granite Necklace of the Falcon (12036, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 15 | Maelstrom's Tendril (19619) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 16 | Jungle Necklace of Agility (12046, suffix 267) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top, guide |  |
| 17 | Evil Eye Pendant (18381) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top, guide |  |
| 18 | Scout's Medallion (19534) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top, guide |  |
| 19 | Imperial Jewel (11933) | 8.4 |  |  |  | 8.4 | 8.1 | 8.5 | top, guide |  |
| 20 | Quicksilver Pendant of Agility (12026, suffix 212) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | top |  |
| 21 | Obsidian Pendant of Agility (12035, suffix 212) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | top |  |
| 22 | Swamp Pendant of Agility (12045, suffix 212) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | top |  |
| 23 | Will of the Martyr (17044) | 7.9 |  |  |  | 7.9 | 7.6 | 8.0 | top |  |
| 79 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## shoulder (32 of 1254 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 24.7 |  |  |  | 24.7 | 24.1 | 24.6 | top |  |
| 2 | Darkspear Epaulets (272106) | 24.7 |  |  |  | 24.7 | 24.1 | 24.6 | top, current |  |
| 3 | Truestrike Shoulders (12927) | 14.9 |  |  |  | 14.9 | 24.0 | 15.0 | top, guide |  |
| 4 | Hermit's Pauldron (275737) | 14.2 |  |  |  | 14.2 | 22.1 | 14.4 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 18.2 |  |  | 2.8 | 21.1 | 20.4 | 21.1 | top |  |
| 6 | Wyrmhide Spaulders (12082) | 11.7 |  |  |  | 11.7 | 21.0 | 11.8 | top |  |
| 7 | Defiler's Chain Pauldrons (20158) | 16.5 |  |  | 2.8 | 19.4 | 18.8 | 19.4 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 18.4 |  |  | 0.2 | 18.6 | 18.0 | 18.7 | top |  |
| 9 | Soulstealer Mantle (13374) | 12.2 |  |  |  | 12.2 | 18.3 | 12.3 | top |  |
| 10 | Death's Clutch (14503) | 14.7 |  |  |  | 14.7 | 18.1 | 14.8 | top, guide |  |
| 11 | Black Dragonscale Shoulders (15051) | 10.5 |  |  | 7.3 | 17.8 | 17.4 | 17.9 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 13.7 |  |  | 2.6 | 16.4 | 17.2 | 16.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Defiler's Mail Pauldrons (20203) | 13.7 |  |  | 2.8 | 16.5 | 16.1 | 16.6 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 8.6 |  |  |  | 8.6 | 14.7 | 8.6 | top, unvalued: set not in the sim |  |
| 15 | Bone Golem Shoulders (18686) | 14.5 |  |  |  | 14.5 | 14.0 | 14.5 | top, guide |  |
| 16 | Shroud of the Nathrezim (18720) | 14.4 |  |  |  | 14.4 | 14.1 | 14.4 | top |  |
| 17 | Stratholme Militia Shoulderguard (18742) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 18 | Mantle of the Timbermaw (19050) | 14.1 |  |  |  | 14.1 | 13.8 | 14.1 | top |  |
| 19 | Spaulders of the Unseen (13116) | 13.8 |  |  |  | 13.8 | 13.4 | 13.8 | top, guide |  |
| 20 | Wyrmtongue Shoulders (13358) | 13.2 |  |  |  | 13.2 | 12.8 | 13.1 | top, guide |  |
| 21 | Beastmaster's Mantle (226884) | 11.0 |  |  | 1.8 | 12.8 | 12.4 | 12.8 | top, guide |  |
| 22 | Spaulders of Containment (287022) | 11.5 |  |  |  | 11.5 | 12.5 | 12.7 | top |  |
| 23 | Dark Warder's Pauldrons (22241) | 12.6 |  |  |  | 12.6 | 12.2 | 12.6 | top |  |
| 31 | Defias Enforcer's Shoulderpads (276741) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | unvalued: set not in the sim |  |
| 38 | Beaststalker's Mantle (16679) | 8.4 |  |  | 2.6 | 11.0 | 10.8 | 11.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Stormshroud Shoulders (15058) | 9.2 |  |  | 1.5 | 10.7 | 10.6 | 10.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 63 | Wildheart Spaulders (16718) | 5.8 |  |  | 3.0 | 8.8 | 8.6 | 8.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Mantle (16689) | 7.0 |  |  | 0.4 | 7.4 | 7.2 | 7.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Mantle (16695) | 6.5 |  |  | 0.4 | 6.8 | 6.6 | 6.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Pauldrons of Elements (16669) | 6.1 |  |  | 0.4 | 6.5 | 6.3 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Mantle (16701) | 5.1 |  |  | 0.4 | 5.5 | 5.3 | 5.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (23 of 1101 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 13.1 |  |  |  | 13.1 | 19.1 | 13.2 | top, guide |  |
| 2 | Arcanoweave Cloak (272411) | 9.0 |  |  |  | 9.0 | 15.2 | 9.1 | top |  |
| 3 | Cape of the Black Baron (13340) | 13.9 |  |  |  | 13.9 | 13.4 | 13.9 | top, current |  |
| 4 | Heliotrope Cloak (18496) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top, guide |  |
| 5 | Cloak of Flames (3475) | 5.7 |  |  |  | 5.7 | 11.9 | 5.7 | top |  |
| 6 | Stalwart Cloak (272415) | 5.7 |  |  |  | 5.7 | 11.9 | 5.7 | top |  |
| 7 | Deathguard's Cloak (20068) | 11.8 |  |  |  | 11.8 | 11.4 | 11.9 | top, guide |  |
| 8 | Windserpent Scaled Cloak (284866) | 8.6 |  |  |  | 8.6 | 11.5 | 8.6 | top |  |
| 9 | Shifting Cloak (18511) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | top, guide |  |
| 10 | Blackveil Cape (11626) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top, guide |  |
| 11 | Chromatic Cloak (18509) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 12 | Fel Cape (279269) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 13 | Shadow Prowler's Cloak (22269) | 9.2 |  |  |  | 9.2 | 8.9 | 9.1 | top, guide |  |
| 14 | Master's Cloak of the Falcon (10249, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 15 | Adventurer's Cape of the Falcon (10258, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 16 | Masterwork Cape of the Falcon (10267, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 17 | Supreme Cape of the Falcon (15437, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top, guide |  |
| 18 | Mighty Cloak of Agility (10148, suffix 267) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 19 | Mercurial Cloak of Agility (10159, suffix 267) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 20 | Blisterbane Wrap (12552) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top, guide |  |
| 21 | Dark Phantom Cape (13122) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 22 | Triumphant Cloak of Agility (15681, suffix 267) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 39 | Horseman's Unyielding Shroud (284100) | 7.1 |  |  |  | 7.1 | 6.9 | 7.2 | unvalued: set not in the sim |  |

## chest (31 of 1789 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 36.1 |  |  |  | 36.1 | 41.6 | 36.0 | top, current |  |
| 2 | Beastmaster's Tunic (226886) | 27.4 |  |  | 1.8 | 29.2 | 28.5 | 29.1 | top, guide |  |
| 3 | Furbolg Rib Protector (280084) | 20.0 |  |  |  | 20.0 | 29.0 | 20.0 | top, guide |  |
| 4 | Timbermaw Tunic (252484) | 28.2 |  |  |  | 28.2 | 27.4 | 28.1 | top, guide |  |
| 5 | Shadowcraft Tunic (16721) | 19.4 |  |  | 2.6 | 22.1 | 26.6 | 22.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Savage Gladiator Chain (11726) | 26.1 |  |  |  | 26.1 | 25.4 | 26.0 | top, guide: set not in the sim |  |
| 7 | Onyxia Scale Breastplate (15141) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 8 | Ogre Forged Hauberk (18530) | 25.2 |  |  |  | 25.2 | 24.5 | 25.1 | top, guide |  |
| 9 | Robes of Dark Summons (280057) | 11.5 |  |  |  | 11.5 | 22.7 | 11.6 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 21.9 |  |  |  | 21.9 | 21.5 | 21.8 | top |  |
| 11 | Tombstone Breastplate (13944) | 21.6 |  |  |  | 21.6 | 21.2 | 21.5 | top |  |
| 12 | Atal'ai Breastplate of Agility (10784, suffix 368) | 20.7 |  |  |  | 20.7 | 20.0 | 20.7 | top |  |
| 13 | Beaststalker's Tunic (16674) | 18.0 |  |  | 2.6 | 20.6 | 20.0 | 20.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Black Dragonscale Breastplate (15050) | 13.2 |  |  | 7.3 | 20.5 | 20.0 | 20.6 | top |  |
| 15 | Cutthroat Chestguard (276739) | 14.1 |  |  |  | 14.1 | 20.1 | 14.2 | top, guide |  |
| 16 | Stormshroud Armor (15056) | 18.5 |  |  | 1.5 | 20.0 | 19.7 | 19.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 17 | Bonebrace Hauberk (14536) | 19.2 |  |  |  | 19.2 | 18.6 | 19.4 | top |  |
| 18 | Cadaverous Armor (14637) | 15.8 |  |  | 2.5 | 18.3 | 17.7 | 18.4 | top, guide |  |
| 19 | Nightbrace Tunic (12603) | 16.6 |  |  |  | 16.6 | 16.0 | 16.7 | top |  |
| 21 | Mercurial Breastplate of Agility (10157, suffix 371) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | top |  |
| 22 | Adventurer's Tunic of Agility (10264, suffix 371) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | top |  |
| 23 | Masterwork Breastplate of Agility (10266, suffix 371) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 16.3 |  |  |  | 16.3 | 15.7 | 16.3 | unvalued: set not in the sim |  |
| 65 | Bloodmail Hauberk (14611) | 7.3 |  |  | 4.5 | 11.9 | 11.6 | 11.9 | set partner |  |
| 72 | Magister's Robes (16688) | 9.1 |  |  | 0.4 | 9.4 | 9.1 | 9.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Wildheart Vest (16706) | 6.2 |  |  | 3.0 | 9.2 | 9.0 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Vest of Elements (16666) | 7.6 |  |  | 0.4 | 8.1 | 7.8 | 8.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Robe (16690) | 7.6 |  |  | 0.4 | 7.9 | 7.7 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Robe (16700) | 6.7 |  |  | 0.4 | 7.1 | 6.9 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 211 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (26 of 1095 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 9.7 |  |  |  | 9.7 | 15.8 | 9.7 | top, guide |  |
| 2 | Forest Stalker's Bracers (19587) | 13.8 |  |  |  | 13.8 | 13.3 | 13.8 | top, current |  |
| 3 | Blackmist Armguards (12966) | 7.0 |  |  |  | 7.0 | 13.2 | 7.0 | top, guide |  |
| 4 | Beastmaster's Bindings (226885) | 11.3 |  |  | 1.8 | 13.0 | 12.7 | 13.0 | top, guide |  |
| 5 | Windtalker's Wristguards (19582) | 12.4 |  |  |  | 12.4 | 12.0 | 12.5 | top |  |
| 6 | Forest Stalker's Bracers (19589) | 12.1 |  |  |  | 12.1 | 11.7 | 12.1 | top |  |
| 7 | Bracers of the Eclipse (18375) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | top, guide |  |
| 8 | Time-Forgotten Bindings (287041) | 5.7 |  |  |  | 5.7 | 11.9 | 5.7 | top |  |
| 9 | Beaststalker's Bindings (16681) | 8.6 |  |  | 2.6 | 11.2 | 11.0 | 11.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Shadowcraft Bracers (16710) | 8.6 |  |  | 2.6 | 11.2 | 11.0 | 11.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Windtalker's Wristguards (19583) | 10.8 |  |  |  | 10.8 | 10.4 | 10.8 | top |  |
| 12 | Satyrhide Armbands (270125) | 10.7 |  |  |  | 10.7 | 10.4 | 10.7 | top, guide |  |
| 13 | Deepfury Bracers (13120) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top, guide |  |
| 14 | Arena Wristguards (18709) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 15 | Wildheart Bracers (16714) | 6.0 |  |  | 3.0 | 8.9 | 8.8 | 9.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of the Stone Princess (17714) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 17 | Mighty Armsplints of the Falcon (10147, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 18 | Adventurer's Bracers of the Falcon (10256, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 19 | Masterwork Bracers of the Falcon (10265, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top, guide |  |
| 20 | Pyremail Wristguards of the Falcon (11765, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 21 | Supreme Bracers of the Falcon (15436, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top, guide |  |
| 22 | Triumphant Bracers of the Falcon (15679, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top, guide |  |
| 51 | Bindings of Elements (16671) | 4.4 |  |  | 0.4 | 4.8 | 6.6 | 4.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Bindings (16683) | 4.2 |  |  | 0.4 | 4.5 | 4.4 | 4.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Dreadmist Bracers (16703) | 3.6 |  |  | 0.4 | 3.9 | 3.8 | 4.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Bracers (16697) | 2.6 |  |  | 0.4 | 3.0 | 2.9 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (27 of 1377 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Voone's Vice Grips (13963) | 13.7 |  |  |  | 13.7 | 22.9 | 13.7 | top, guide |  |
| 2 | Stormshroud Gloves (21278) | 14.9 |  |  | 1.5 | 16.4 | 22.5 | 16.4 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 3 | Devilsaur Gauntlets (15063) | 16.6 |  |  | 5.7 | 22.3 | 21.9 | 22.3 | top, guide |  |
| 4 | Edgemaster's Handguards (14551) | 8.8 |  | 10.9 |  | 19.7 | 20.8 | 20.9 | top, guide |  |
| 5 | Storm Gauntlets (12632) | 6.8 | 7.5 |  |  | 14.3 | 20.5 | 14.4 | top, guide |  |
| 6 | Gauntlets of Accuracy (18349) | 14.3 |  |  |  | 14.3 | 20.3 | 14.3 | top, guide |  |
| 7 | Bloodmail Gauntlets (14615) | 15.1 |  |  | 4.5 | 19.6 | 19.3 | 19.6 | top |  |
| 8 | Raider Gloves (272099) | 18.3 |  |  |  | 18.3 | 17.7 | 18.3 | top, current |  |
| 9 | Gordok's Gloves (18368) | 17.4 |  |  |  | 17.4 | 17.0 | 17.3 | top, guide |  |
| 10 | Mourning Handguards (279257) | 16.2 |  |  |  | 16.2 | 15.7 | 16.2 | top |  |
| 11 | Raider Gloves (272100) | 15.8 |  |  |  | 15.8 | 15.3 | 15.8 | top, guide |  |
| 12 | Dreadmist Wraps (16705) | 8.4 |  |  | 0.4 | 8.7 | 14.9 | 8.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Gauntlets of Elements (16672) | 8.4 |  |  | 0.4 | 8.9 | 14.4 | 9.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Cadaverous Gloves (14640) | 11.6 |  |  | 2.5 | 14.1 | 13.7 | 14.2 | top |  |
| 15 | Brightspark Gloves (18387) | 14.0 |  |  |  | 14.0 | 13.7 | 14.0 | top |  |
| 16 | Beaststalker's Gloves (16676) | 11.0 |  |  | 2.6 | 13.6 | 13.3 | 13.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Timbermaw Brawlers (19049) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 18 | Gauntlets of Deftness (22410) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top, guide |  |
| 19 | Shadowcraft Gloves (16712) | 10.4 |  |  | 2.6 | 13.0 | 12.7 | 13.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Gordok's Gauntlets (18367) | 12.9 |  |  |  | 12.9 | 12.6 | 12.8 | top |  |
| 21 | Slaghide Gauntlets of the Falcon (13258, suffix 456) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top, guide |  |
| 22 | Beastmaster's Gauntlets (226883) | 11.0 |  |  | 1.8 | 12.8 | 12.4 | 12.8 | top, guide |  |
| 69 | Savage Gladiator Grips (11730) | 10.0 |  |  |  | 10.0 | 9.7 | 10.1 | unvalued: set not in the sim |  |
| 94 | Wildheart Gloves (16717) | 2.9 |  |  | 3.0 | 5.9 | 5.8 | 5.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Gloves (16684) | 4.6 |  |  | 0.4 | 4.9 | 4.8 | 5.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Devout Gloves (16692) | 3.3 |  |  | 0.4 | 3.6 | 3.5 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Trueaim Gauntlets (13255) | 0.0 |  | 2.3 |  | 2.3 | 2.3 | 2.3 | guide |  |

## waist (28 of 1267 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Marksman's Girdle (22232) | 17.7 |  |  |  | 17.7 | 23.6 | 17.7 | top, guide |  |
| 2 | Defiler's Chain Girdle (20150) | 18.2 |  |  | 2.8 | 21.0 | 20.6 | 21.0 | top, guide |  |
| 3 | Defiler's Leather Girdle (20190) | 18.2 |  |  | 2.8 | 21.0 | 20.6 | 21.0 | top |  |
| 4 | Warpwood Binding (18393) | 18.5 |  |  |  | 18.5 | 18.0 | 18.4 | top, current |  |
| 5 | Ranger's Belt (272397) | 17.9 |  |  |  | 17.9 | 17.4 | 17.9 | top, guide |  |
| 6 | Clutch of Andros (13956) | 11.3 |  |  |  | 11.3 | 17.4 | 11.4 | top |  |
| 7 | Bloodmail Belt (14614) | 12.7 |  |  | 4.5 | 17.2 | 16.8 | 17.2 | top |  |
| 8 | Defiler's Mail Girdle (20195) | 14.3 |  |  | 2.8 | 17.1 | 16.8 | 17.1 | top |  |
| 9 | Ban'thok Sash (11662) | 9.4 |  |  |  | 9.4 | 15.5 | 9.5 | top |  |
| 10 | Belt of the Archmage (18405) | 15.2 |  |  |  | 15.2 | 14.8 | 15.2 | top |  |
| 11 | Defiler's Lizardhide Girdle (20171) | 14.3 |  |  | 0.2 | 14.5 | 14.2 | 14.5 | top |  |
| 12 | Defiler's Chain Girdle (20151) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 13 | Defiler's Leather Girdle (20193) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | top |  |
| 14 | Beastmaster's Belt (226888) | 12.1 |  |  | 1.8 | 13.9 | 13.5 | 13.9 | top, guide |  |
| 15 | Might of the Timbermaw (19044) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 16 | Beaststalker's Belt (16680) | 10.5 |  |  | 2.6 | 13.1 | 12.8 | 13.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Cadaverous Belt (14636) | 10.5 |  |  | 2.5 | 13.0 | 12.6 | 13.1 | top |  |
| 18 | Shadowcraft Belt (16713) | 10.4 |  |  | 2.6 | 13.0 | 12.7 | 13.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mugger's Belt (18505) | 9.2 |  | 3.6 |  | 12.9 | 12.7 | 12.8 | top |  |
| 20 | Deeproar Cord (280011) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top |  |
| 21 | Belt of the Trickster (22325) | 12.6 |  |  |  | 12.6 | 12.2 | 12.6 | top, guide |  |
| 22 | Defiler's Lizardhide Girdle (20174) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top |  |
| 46 | Sash of the Grand Hunt (22207) | 10.4 |  |  |  | 10.4 | 10.1 | 10.4 | guide |  |
| 63 | Wildheart Belt (16716) | 5.3 |  |  | 3.0 | 8.3 | 8.1 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Cord of Elements (16673) | 7.7 |  |  | 0.4 | 8.2 | 7.9 | 8.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Belt (16685) | 6.8 |  |  | 0.4 | 7.2 | 7.0 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Belt (16696) | 6.2 |  |  | 0.4 | 6.5 | 6.4 | 6.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Belt (16702) | 4.9 |  |  | 0.4 | 5.2 | 5.1 | 5.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (29 of 1545 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 35.0 |  |  |  | 35.0 | 40.5 | 34.9 | top | yes |
| 2 | Plaguehound Leggings (18736) | 22.9 |  |  |  | 22.9 | 28.6 | 22.9 | top, guide |  |
| 3 | Blademaster Leggings (12963) | 21.2 |  |  |  | 21.2 | 27.1 | 21.3 | top, guide |  |
| 4 | Devilsaur Leggings (15062) | 21.4 |  |  | 5.7 | 27.0 | 26.5 | 27.1 | top, guide |  |
| 5 | Outrider's Leather Pants (22740) | 25.3 |  |  |  | 25.3 | 24.6 | 25.2 | top, current |  |
| 6 | Defias Enforcer's Legguards (276746) | 17.1 |  |  |  | 17.1 | 23.0 | 17.2 | top, guide: set not in the sim |  |
| 7 | Legguards of the Chromatic Defier (12903) | 22.2 |  |  |  | 22.2 | 21.5 | 22.2 | top, guide |  |
| 8 | Beaststalker's Pants (16678) | 19.4 |  |  | 2.6 | 22.1 | 21.4 | 22.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Black Dragonscale Leggings (15052) | 14.2 |  |  | 7.3 | 21.5 | 21.0 | 21.6 | top |  |
| 10 | Leggings of Destruction (18524) | 21.1 |  |  |  | 21.1 | 20.6 | 21.1 | top, guide |  |
| 11 | Beastmaster's Pants (226882) | 19.3 |  |  | 1.8 | 21.1 | 20.5 | 21.1 | top, guide |  |
| 12 | Stormshroud Pants (15057) | 18.5 |  |  | 1.5 | 20.0 | 19.7 | 19.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 13 | Bloodmail Legguards (14612) | 15.3 |  |  | 4.5 | 19.8 | 19.3 | 19.8 | top |  |
| 14 | Outrider's Mail Leggings (22676) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 15 | Outrider's Lizardhide Pants (22741) | 18.7 |  |  |  | 18.7 | 18.0 | 18.8 | top |  |
| 16 | Warbear Woolies (15065) | 17.6 |  |  |  | 17.6 | 17.0 | 17.7 | top |  |
| 17 | Shadowcraft Pants (16709) | 14.3 |  |  | 2.6 | 17.0 | 16.5 | 16.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ironfeather Leggings (252486) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top |  |
| 19 | Adventurer's Legguards of Agility (10262, suffix 371) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | top |  |
| 20 | Masterwork Legplates of Agility (10273, suffix 371) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | top |  |
| 22 | Cadaverous Leggings (14638) | 13.7 |  |  | 2.5 | 16.2 | 15.7 | 16.3 | set partner |  |
| 31 | Magister's Leggings (16687) | 10.0 |  |  | 0.4 | 10.4 | 15.8 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Windrunner Legguards (13130) | 15.5 |  |  |  | 15.5 | 15.0 | 15.4 | guide |  |
| 51 | Infernal Trickster Leggings (17754) | 13.8 |  | 0.2 |  | 14.1 | 13.6 | 14.1 | guide |  |
| 57 | Savage Gladiator Leggings (11728) | 13.5 |  |  |  | 13.5 | 13.0 | 13.4 | unvalued: set not in the sim |  |
| 79 | Wildheart Kilt (16719) | 7.8 |  |  | 3.0 | 10.8 | 10.5 | 10.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Kilt of Elements (16668) | 5.6 |  |  | 0.4 | 6.1 | 5.9 | 6.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Skirt (16694) | 4.9 |  |  | 0.4 | 5.3 | 5.1 | 5.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Dreadmist Leggings (16699) | 4.9 |  |  | 0.4 | 5.2 | 5.1 | 5.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1287 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 15.6 |  |  | 4.5 | 20.1 | 26.1 | 20.2 | top, guide |  |
| 2 | Windreaver Greaves (13967) | 18.3 |  |  |  | 18.3 | 24.2 | 18.4 | top, current |  |
| 3 | Shadowcraft Boots (16711) | 13.7 |  |  | 2.6 | 16.4 | 17.9 | 16.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Beastmaster's Treads (226881) | 15.8 |  |  | 1.8 | 17.6 | 17.1 | 17.6 | top, guide |  |
| 5 | Kayser's Boots of Precision (22231) | 11.3 |  |  |  | 11.3 | 17.4 | 11.4 | top |  |
| 6 | Beaststalker's Boots (16675) | 12.9 |  |  | 2.6 | 15.6 | 15.1 | 15.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Apprentice's Protective Treads (280078) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | top, guide |  |
| 8 | Greaves of Withering Despair (22240) | 9.3 |  |  |  | 9.3 | 15.5 | 9.4 | top |  |
| 9 | Scalegut Treaders (275618) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top, guide |  |
| 10 | Defiler's Leather Boots (20186) | 11.1 |  |  | 2.8 | 13.9 | 13.6 | 13.9 | top |  |
| 11 | Defiler's Chain Greaves (20154) | 11.0 |  |  | 2.8 | 13.8 | 13.5 | 13.8 | top |  |
| 12 | Defiler's Mail Greaves (20199) | 11.0 |  |  | 2.8 | 13.8 | 13.5 | 13.8 | top |  |
| 13 | Swiftwalker Boots (12553) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | top |  |
| 14 | Timmy's Galoshes (13402) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | top |  |
| 15 | Dunestalker's Boots (20715) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top |  |
| 16 | Mongoose Boots (18506) | 13.2 |  |  |  | 13.2 | 12.8 | 13.1 | top, guide |  |
| 17 | Drudge Boots (21532) | 13.1 |  |  |  | 13.1 | 12.7 | 13.1 | top |  |
| 18 | Swiftdart Battleboots (13284) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 19 | Fleetfoot Greaves (11627) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 21 | Mercurial Greaves of Agility (10155, suffix 363) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 22 | Adventurer's Boots of Agility (10257, suffix 363) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 23 | Masterwork Boots of Agility (10270, suffix 363) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 37 | Defiler's Lizardhide Boots (20167) | 11.2 |  |  | 0.2 | 11.4 | 11.1 | 11.5 | set partner |  |
| 41 | Savage Gladiator Greaves (11731) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | unvalued: set not in the sim |  |
| 73 | Cadaverous Walkers (14641) | 6.3 |  |  | 2.5 | 8.8 | 8.6 | 8.9 | set partner |  |
| 84 | Defias Enforcer's Prowlers (287021) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | unvalued: set not in the sim |  |
| 87 | Boots of Elements (16670) | 6.0 |  |  | 0.4 | 6.4 | 6.2 | 6.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Boots (16715) | 2.9 |  |  | 3.0 | 5.9 | 5.8 | 5.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Boots (16682) | 4.7 |  |  | 0.4 | 5.1 | 4.9 | 5.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Sandals (16691) | 3.2 |  |  | 0.4 | 3.6 | 3.5 | 3.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Dreadmist Sandals (16704) | 2.6 |  |  | 0.4 | 3.0 | 2.9 | 3.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Stormcloth Boots (10039) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: set not in the sim |  |

## finger (27 of 798 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 18.6 |  |  |  | 18.6 | 24.6 | 18.6 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 13.7 |  |  |  | 13.7 | 19.7 | 13.7 | top, current |  |
| 3 | Tarnished Elven Ring (18500) | 11.4 |  |  |  | 11.4 | 17.5 | 11.4 | top, guide |  |
| 4 | Blackstone Ring (17713) | 11.0 |  |  |  | 11.0 | 17.0 | 11.0 | top, guide |  |
| 5 | Channeler's Ring (272406) | 10.4 |  |  |  | 10.4 | 16.5 | 10.5 | top, guide |  |
| 6 | Ring of Demonic Guile (18314) | 8.7 |  |  |  | 8.7 | 14.9 | 8.7 | top, guide |  |
| 7 | Venomvessel Ring (280015) | 6.2 |  |  |  | 6.2 | 13.1 | 6.3 | top, guide |  |
| 8 | Rune Band of Wizardry (22339) | 6.5 |  |  |  | 6.5 | 12.7 | 6.5 | top |  |
| 9 | Painweaver Band (13098) | 12.4 |  |  |  | 12.4 | 12.1 | 12.4 | top, guide |  |
| 10 | Amalgam's Band (22326) | 11.0 |  |  |  | 11.0 | 10.8 | 11.0 | top, guide |  |
| 11 | Eagle's Head Signet (260217) | 10.4 |  |  |  | 10.4 | 10.1 | 10.4 | top, guide |  |
| 12 | Don Rodrigo's Band (21563) | 10.0 |  |  |  | 10.0 | 9.9 | 10.0 | top |  |
| 13 | Don Mauricio's Band of Domination (22433) | 9.9 |  |  |  | 9.9 | 9.7 | 9.8 | top |  |
| 14 | Opal Ring of the Falcon (11980, suffix 446) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top, guide |  |
| 15 | Signet of the Soulless Rider (284102) | 6.5 |  |  |  | 6.5 | 9.5 | 6.6 | top, unvalued: set not in the sim |  |
| 16 | Legionnaire's Band (19510) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 17 | Magus Ring (13283) | 6.4 |  |  |  | 6.4 | 9.4 | 6.5 | top |  |
| 18 | Prismatic Band of the Falcon (12017, suffix 444) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top, guide |  |
| 19 | Band of the Penitent (13217) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 20 | Band of Rumination (18103) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 21 | Peridot Circle of the Falcon (11979, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 22 | Vermilion Band of the Falcon (11992, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 23 | Granite Ring of the Falcon (12005, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 24 | Jungle Ring of the Falcon (12016, suffix 443) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 25 | Magma Forged Band (22255) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 27 | Innervating Band (18701) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | guide |  |
| 112 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 22.8 |  |  | 22.8 | 22.8 | 22.8 | top, current |  |
| 2 | Darkmoon Card: Maelstrom (19289) | 0.0 | 20.5 |  |  | 20.5 | 20.5 | 20.5 | top, current |  |
| 3 | Blackhand's Breadth (13965) | 9.2 | 10.6 |  |  | 19.8 | 19.7 | 19.8 | top, guide |  |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | top |  |
| 5 | Hand of Justice (11815) | 3.2 | 8.8 |  |  | 12.0 | 11.9 | 12.0 | top, guide |  |
| 6 | Smolderweb's Eye (13213) | 5.7 |  |  |  | 5.7 | 11.9 | 5.7 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 7.7 |  |  |  | 7.7 | 11.9 | 7.7 | top, guide |  |
| 8 | Adaptive Combat Assistant (272437) | 9.7 | 0.4 |  |  | 10.1 | 11.4 | 11.5 | top, guide |  |
| 9 | Behemoth Bones (280065) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 7.9 |  |  |  | 7.9 | 7.6 | 8.0 | top, guide |  |
| 11 | Bolt's Charged Eyeball (280032) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 12 | Flamebreak Talisman (280071) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | top, guide |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | top |  |
| 14 | Cannonball Runner (13382) | 2.8 |  |  |  | 2.8 | 6.0 | 2.9 | top, unvalued: unmodelled use |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 16 | Royal Seal of Eldre'Thalas (18473) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top, guide |  |
| 17 | Everlook Pathcarver (274759) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 18 | Jewel of the Guard Captain (270225) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | top |  |
| 19 | Thaelemaches' Talisman (276337) | 4.7 |  |  |  | 4.7 | 4.6 | 4.8 | top |  |
| 20 | Scalding Flamehoof (280074) | 4.5 |  |  |  | 4.5 | 4.4 | 4.5 | top |  |
| 21 | Smokey's Lighter (13171) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 30 | Infernal Lasso (219345) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 39 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (58 of 1268 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Teebu's Blazing Longsword (1728) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | top, top one-hand, current |  |
| 2 | Sword of Zeal (6622) | 0.0 | 16.9 | -20.3 |  | -3.4 | -3.4 | -3.4 | top, top one-hand, guide |  |
| 3 | Dal'Rend's Sacred Charge (12940) | 10.3 |  | -20.6 | 6.6 | -3.7 | -3.9 | -3.7 | top, top one-hand, guide |  |
| 4 | Axe of the Deep Woods (811) | 0.0 | 14.3 | -22.1 |  | -7.8 | -7.8 | -7.8 | top, top one-hand, guide |  |
| 5 | Krol Blade (2244) | 11.1 |  | -22.1 |  | -11.0 | -11.2 | -11.0 | top, top one-hand, guide |  |
| 6 | Ironwood Blade (279259) | 7.8 |  | -26.2 |  | -18.5 | -12.3 | -18.4 | top, top one-hand |  |
| 7 | Thrash Blade (17705) | 0.0 | 24.7 | -38.7 |  | -14.0 | -14.0 | -14.0 | top, top one-hand |  |
| 8 | Frostbite (19103) | 3.9 |  | -19.2 |  | -15.3 | -15.5 | -15.3 | top, top one-hand, guide |  |
| 9 | Iceblade Hacker (13952) | 0.0 | 87.4 | -104.0 |  | -16.6 | -16.6 | -16.6 | top, top one-hand |  |
| 10 | Legionnaire's Sword (19550) | 3.4 |  | -22.1 |  | -18.7 | -18.9 | -18.7 | top, top one-hand |  |
| 11 | Blade of Senseless Slaughter (284101) | 5.2 |  | -24.2 |  | -19.0 | -19.2 | -19.0 | top, unvalued: set not in the sim |  |
| 12 | Frostguard (12797) | 0.0 | -0.0 | -20.3 |  | -20.3 | -20.3 | -20.3 | top |  |
| 13 | Bagh Nakh (250618) | 7.5 |  | -30.0 |  | -22.5 | -22.7 | -22.5 | top, guide |  |
| 14 | Ebon Hilt of Marduk (14576) | 0.0 | 6.3 | -28.9 |  | -22.7 | -22.7 | -22.7 | top |  |
| 15 | Assassination Blade (13036) | 10.0 |  | -32.8 |  | -22.8 | -23.0 | -22.8 | top |  |
| 16 | Rivenspike (13286) | 0.0 | 0.2 | -24.9 |  | -24.7 | -24.7 | -24.7 | top |  |
| 17 | Bloodrazor (809) | 5.3 | 3.7 | -33.8 |  | -24.8 | -25.0 | -24.8 | top |  |
| 18 | Dragon's Call (10847) | 0.0 | 12.3 | -37.3 |  | -25.0 | -25.0 | -25.0 | top, guide |  |
| 19 | Demonfork (12621) | 0.0 |  | -27.0 |  | -27.0 | -27.0 | -27.0 | top, unvalued: unmodelled chance on hit |  |
| 20 | Ribsplitter of Agility (12527, suffix 172) | 8.9 |  | -38.9 |  | -30.0 | -30.3 | -30.0 | top |  |
| 57 | Talon of Tor'Rel (280012) | 4.2 |  | -58.0 |  | -53.8 | -53.9 | -53.7 | guide |  |
| 59 | Felstriker (12590) | 0.0 | 23.4 | -77.6 |  | -54.2 | -54.2 | -54.2 | guide |  |
| 66 | Warblade of Caer Darrow (13982) | 0.0 | 96.8 | -154.1 |  | -57.3 | -57.3 | -57.3 | top two-hand |  |
| 91 | Silent Fang (13953) | 0.0 |  | -72.9 |  | -72.9 | -72.9 | -72.9 | unvalued: unmodelled chance on hit |  |
| 95 | Hurd Smasher (13198) | 0.0 |  | -76.8 |  | -76.8 | -76.8 | -76.8 | unvalued: unmodelled chance on hit |  |
| 96 | Jang'thraze the Protector (9380) | 0.0 |  | -76.9 |  | -76.9 | -76.9 | -76.9 | unvalued: unmodelled use, chance on hit |  |
| 97 | Jang'thraze the Protector (11086) | 0.0 |  | -76.9 |  | -76.9 | -76.9 | -76.9 | unvalued: unmodelled use, chance on hit |  |
| 110 | The Blackrock Slicer (13285) | 0.0 | 58.2 | -142.6 |  | -84.4 | -84.4 | -84.4 | top two-hand, guide |  |
| 113 | Alcor's Sunrazor (14555) | 0.0 | 8.4 | -94.1 |  | -85.8 | -85.8 | -85.8 | guide |  |
| 114 | King Mosh's Tooth (286613) | 9.7 |  | -96.4 |  | -86.6 | -87.0 | -86.6 | guide |  |
| 122 | Bonescraper (13368) | 7.9 |  | -98.6 |  | -90.7 | -90.9 | -90.6 | guide |  |
| 129 | Frightalon (14024) | 5.3 |  | -99.8 |  | -94.5 | -94.7 | -94.5 | guide |  |
| 145 | Brain Hacker (1263) | 9.2 | 32.2 | -144.0 |  | -102.6 | -102.7 | -102.7 | top two-hand, guide |  |
| 146 | Blackhand Doomsaw (12583) | 0.0 | 46.7 | -149.4 |  | -102.6 | -102.6 | -102.6 | top two-hand |  |
| 147 | Blackblade of Shahram (12592) | 0.0 | 31.0 | -133.9 |  | -103.0 | -103.0 | -103.0 | top two-hand |  |
| 149 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  | -108.5 |  | -103.8 | -103.9 | -103.7 | unvalued: unmodelled use |  |
| 156 | Julie's Dagger (6660) | 0.0 |  | -111.7 |  | -111.7 | -111.7 | -111.7 | unvalued: unmodelled chance on hit |  |
| 161 | Treant's Bane (18538) | 21.1 | 11.7 | -150.4 |  | -117.6 | -118.0 | -117.7 | top two-hand, guide |  |
| 162 | Tuskblade Halberd (280059) | 25.7 |  | -146.7 |  | -121.0 | -119.0 | -118.5 | top two-hand |  |
| 164 | Demonshear (13348) | 0.0 | 19.6 | -138.7 |  | -119.1 | -119.1 | -119.1 | top two-hand, guide |  |
| 165 | Destiny (647) | 2.6 | 23.2 | -145.4 |  | -119.6 | -119.7 | -119.6 | top two-hand |  |
| 167 | Thunderstrike (17223) | 0.0 | 21.1 | -143.7 |  | -122.6 | -122.6 | -122.6 | top two-hand |  |
| 171 | Arcanite Reaper (12784) | 16.3 |  | -141.5 |  | -125.2 | -125.8 | -125.1 | guide |  |
| 177 | Blade of Hanna (2801) | 0.0 | 15.9 | -142.9 |  | -127.0 | -127.0 | -127.0 | guide |  |
| 181 | Ice Barbed Spear (19106) | 15.4 |  | -147.7 |  | -132.3 | -132.8 | -132.3 | guide |  |
| 182 | Beastslayer's Trident (279910) | 24.0 |  | -166.0 |  | -142.1 | -132.5 | -142.0 | guide |  |
| 184 | Dreadforge Retaliator (11931) | 20.3 |  | -155.4 |  | -135.1 | -135.7 | -135.1 | guide |  |
| 186 | Huntsman's Harpoon (22314) | 17.2 |  | -153.2 |  | -136.0 | -136.5 | -136.0 | guide |  |
| 229 | Darkspear (12802) | 0.0 |  | -166.0 |  | -166.0 | -166.0 | -166.0 | unvalued: unmodelled chance on hit |  |
| 230 | Stoneslayer (9418) | 0.0 |  | -168.3 |  | -168.3 | -168.3 | -168.3 | unvalued: unmodelled chance on hit |  |
| 241 | Blight (7959) | 0.0 |  | -172.5 |  | -172.5 | -172.5 | -172.5 | unvalued: unmodelled chance on hit |  |
| 242 | Dark Iron Sunderer (11607) | 0.0 |  | -174.1 |  | -174.1 | -174.1 | -174.1 | unvalued: unmodelled chance on hit |  |
| 250 | Truesilver Champion (7960) | 0.0 |  | -175.9 |  | -175.9 | -175.9 | -175.9 | unvalued: unmodelled chance on hit |  |
| 251 | Enchanted Azsharite Felbane Staff (10698) | 10.5 |  | -187.2 |  | -176.7 | -177.1 | -176.6 | unvalued: unmodelled use |  |
| 258 | Smoldering Claw (12243) | 0.0 |  | -177.9 |  | -177.9 | -177.9 | -177.9 | unvalued: unmodelled chance on hit |  |
| 259 | Bleakwood Hew (12769) | 2.9 |  | -180.9 |  | -178.0 | -178.1 | -178.0 | unvalued: unmodelled chance on hit |  |
| 264 | Sprinter's Sword (18410) | 0.0 |  | -183.9 |  | -183.9 | -183.9 | -183.9 | unvalued: unmodelled chance on hit |  |
| 275 | Spire of the Stoneshaper (12532) | 8.9 |  | -200.8 |  | -191.9 | -192.2 | -191.8 | unvalued: unmodelled use |  |

## offhand (27 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 6.1 |  |  |  | 6.1 | 6.6 | 6.8 | top, current |  |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 4.7 | -0.5 |  | 4.2 | 4.2 | 4.2 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 16.5 | -15.5 |  | 1.0 | 1.0 | 1.0 | top |  |
| 4 | Bonescraper (13368) | 7.9 |  | -8.1 |  | -0.2 | -0.5 | -0.1 | top, guide |  |
| 5 | Felstriker (12590) | 0.0 | 11.7 | -12.8 |  | -1.1 | -1.1 | -1.1 | top, guide |  |
| 6 | Frightalon (14024) | 5.3 |  | -8.6 |  | -3.3 | -3.5 | -3.3 | top, guide |  |
| 7 | Shadowblade (2163) | 8.5 | 2.6 | -21.1 |  | -10.0 | -3.8 | -9.9 | top |  |
| 8 | King Mosh's Tooth (286613) | 9.7 |  | -13.9 |  | -4.2 | -4.5 | -4.2 | top, guide |  |
| 9 | Scarlet Kris (5267) | 5.7 |  | -10.7 |  | -5.0 | -5.2 | -5.0 | top |  |
| 10 | Tooth of the Matriarch (280021) | 10.3 |  | -16.2 |  | -5.8 | -6.1 | -5.9 | top |  |
| 11 | Darrowspike (13984) | 0.0 | 3.6 | -10.6 |  | -7.0 | -7.0 | -7.0 | top |  |
| 12 | Hookfang Shanker (11635) | 0.0 | 4.9 | -12.0 |  | -7.1 | -7.1 | -7.1 | top |  |
| 13 | Lefty's Brass Knuckle (22317) | 9.0 |  | -16.6 |  | -7.6 | -7.9 | -7.6 | top |  |
| 14 | Julie's Dagger (6660) | 0.0 |  | -7.7 |  | -7.7 | -7.7 | -7.7 | top, unvalued: unmodelled chance on hit |  |
| 15 | Tunnelweb Pincer (280085) | 8.0 |  | -16.3 |  | -8.4 | -8.6 | -8.4 | top |  |
| 16 | Scout's Blade (19542) | 7.5 |  | -16.0 |  | -8.6 | -8.8 | -8.6 | top |  |
| 17 | Bone Slicing Hatchet (18737) | 7.5 |  | -16.7 |  | -9.3 | -9.5 | -9.3 | top |  |
| 18 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  | -15.3 |  | -10.6 | -10.7 | -10.5 | top, unvalued: unmodelled use |  |
| 19 | Heartseeker (12783) | 11.5 |  | -22.5 |  | -10.9 | -11.2 | -11.0 | top |  |
| 20 | Bloodstrike Dagger of the Falcon (15247, suffix 437) | 7.0 |  | -18.9 |  | -11.9 | -12.2 | -11.9 | top |  |
| 25 | Talon of Tor'Rel (280012) | 4.2 |  | -17.0 |  | -12.8 | -12.9 | -12.7 | guide |  |
| 27 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | -20.3 | 6.6 | -13.8 | -13.8 | -13.8 | guide |  |
| 64 | Hurd Smasher (13198) | 0.0 |  | -25.4 |  | -25.4 | -25.4 | -25.4 | unvalued: unmodelled chance on hit |  |
| 71 | Jang'thraze the Protector (9380) | 0.0 |  | -28.2 |  | -28.2 | -28.2 | -28.2 | unvalued: unmodelled use, chance on hit |  |
| 74 | Dragon's Call (10847) | 0.0 | 8.9 | -38.2 |  | -29.3 | -29.3 | -29.3 | guide |  |
| 97 | Bagh Nakh (250618) | 7.5 |  | -44.5 |  | -37.1 | -37.3 | -37.1 | guide |  |
| 98 | Frostbite (19103) | 3.9 |  | -41.3 |  | -37.4 | -37.5 | -37.3 | guide |  |

## ranged (22 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 6.7 |  | 0.8 |  | 7.6 | 13.8 | 7.6 | top, guide |  |
| 2 | Blackcrow (12651) | 6.8 |  |  |  | 6.8 | 12.4 | 6.9 | top, current |  |
| 3 | Deep Jungle Rifle (280020) | 6.5 |  | -2.9 |  | 3.7 | 6.7 | 3.7 | top, guide |  |
| 4 | Precisely Calibrated Boomstick (2100) | 8.6 |  | -5.1 |  | 3.5 | 3.3 | 3.4 | top |  |
| 5 | Truesight Rifle (280083) | 6.7 |  | -5.1 |  | 1.6 | 1.5 | 1.6 | top, guide |  |
| 6 | Ancient Bone Bow (18680) | 6.3 |  | -5.1 |  | 1.2 | 1.0 | 1.2 | top, guide |  |
| 7 | Escape Plan (287026) | 6.3 |  | -5.1 |  | 1.2 | 1.0 | 1.2 | top, guide |  |
| 8 | Bloodseeker (19107) | 6.1 |  | -5.2 |  | 0.9 | 0.6 | 0.9 | top, guide |  |
| 9 | Eaglehorn Long Bow (13023) | 5.7 |  | -5.0 |  | 0.8 | 0.6 | 0.7 | top, guide |  |
| 10 | Riphook (12653) | 5.8 |  | -5.1 |  | 0.7 | 0.5 | 0.8 | top, guide |  |
| 11 | Archstrike Bow of the Falcon (15289, suffix 251) | 5.2 |  | -4.8 |  | 0.4 | 0.2 | 0.4 | top |  |
| 12 | Heartseeking Crossbow (13040) | 5.2 |  | -4.8 |  | 0.3 | 0.1 | 0.3 | top, guide |  |
| 13 | Crystal Slugthrower (20722) | 5.3 |  | -5.1 |  | 0.2 | -0.0 | 0.2 | top |  |
| 14 | Guttbuster (13139) | 5.4 |  | -5.2 |  | 0.1 | -0.0 | 0.1 | top |  |
| 15 | Hawkeye Bow of Agility (15296, suffix 168) | 5.2 |  | -5.2 |  | -0.0 | -0.2 | -0.0 | top |  |
| 16 | Houndmaster's Rifle (11629) | 4.9 |  | -5.0 |  | -0.1 | -0.3 | -0.1 | top |  |
| 17 | Burnside Rifle of Agility (15324, suffix 167) | 4.6 |  | -5.1 |  | -0.5 | -0.6 | -0.5 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 4.6 |  | -5.2 |  | -0.6 | -0.7 | -0.6 | top |  |
| 19 | Blasthorn Bow of Agility (15288, suffix 167) | 4.6 |  | -5.2 |  | -0.6 | -0.7 | -0.6 | top |  |
| 20 | Quillfire Bow of Agility (15295, suffix 167) | 4.6 |  | -5.2 |  | -0.6 | -0.7 | -0.6 | top |  |
| 28 | Carapace Spine Crossbow (18738) | 2.9 |  | -4.8 |  | -1.9 | -2.0 | -1.9 | guide |  |
| 45 | Dwarven Hand Cannon (2099) | 0.0 |  | -5.0 |  | -5.0 | -5.0 | -5.0 | guide |  |

