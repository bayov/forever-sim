# Shortlist: enh

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `609c90ea8874cc34470b`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 9.9181, Crit 8.8303, SpellPenetration 0.9014, Intellect 0.4604, Strength 0.4273, SpellPower 0.3905
- below 8% hit: Hit 15.1125, Expertise 8.4043, Crit 8.1722, SpellPenetration 0.8675, Intellect 0.4322, Strength 0.4077
- above 8% hit: Expertise 9.9181, Crit 8.8303, SpellPenetration 0.9014, Intellect 0.4604, Strength 0.4273, SpellPower 0.3905

## head (33 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 8.8 |  |  |  | 8.8 | 38.4 | 8.8 | top, guide |  |
| 2 | Coif of The Five Thunders (227002) | 31.2 |  |  | 2.6 | 33.9 | 32.1 | 33.9 | top, guide |  |
| 3 | Black Dragonscale Helm (252605) | 32.7 |  |  |  | 32.7 | 30.7 | 32.7 | top, current | yes |
| 4 | Scarlet Executioner's Guise (284086) | 10.4 |  |  |  | 10.4 | 32.6 | 10.4 | top, guide |  |
| 5 | Blue Dragonscale Helm (252604) | 18.0 |  |  |  | 18.0 | 32.3 | 18.0 | top, guide |  |
| 6 | Face of The Five Thunders (227021) | 29.0 |  |  | 2.6 | 31.6 | 30.0 | 31.6 | top, guide |  |
| 7 | Spellweaver's Turban (22267) | 13.0 |  |  |  | 13.0 | 27.6 | 13.0 | top |  |
| 8 | Cap of the Scarlet Savant (12752) | 26.9 |  |  |  | 26.9 | 25.0 | 26.9 | top |  |
| 9 | Skyfury Helm (20134) | 26.5 |  |  |  | 26.5 | 24.9 | 26.5 | top, guide |  |
| 10 | Eye of Rend (12587) | 19.7 |  |  |  | 19.7 | 25.9 | 19.7 | top, guide |  |
| 11 | Chief Architect's Monocle (11839) | 11.1 |  |  |  | 11.1 | 25.5 | 11.1 | top |  |
| 12 | Braincage (12549) | 9.3 |  |  |  | 9.3 | 23.8 | 9.3 | top |  |
| 13 | Crown of The Five Thunders (227013) | 21.0 |  |  | 2.6 | 23.7 | 22.4 | 23.7 | top |  |
| 14 | Carrion Scorpid Helm (18479) | 7.0 |  |  |  | 7.0 | 21.9 | 7.0 | top |  |
| 15 | Helm of Latent Power (18807) | 20.8 |  |  |  | 20.8 | 19.6 | 20.8 | top |  |
| 16 | Coif of Elements (16667) | 18.3 |  |  | 2.3 | 20.7 | 19.7 | 20.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 17 | Magister's Crown (16686) | 18.1 |  |  | 2.3 | 20.5 | 19.4 | 20.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ragefury Eyepatch (11735) | 20.2 |  |  |  | 20.2 | 18.8 | 20.2 | top |  |
| 19 | Crown of the Ogre King (18526) | 19.9 |  |  |  | 19.9 | 18.6 | 19.9 | top |  |
| 20 | Outlaw's Collar (279253) | 19.6 |  |  |  | 19.6 | 18.4 | 19.6 | top |  |
| 21 | Backwood Helm (18421) | 19.3 |  |  |  | 19.3 | 18.1 | 19.3 | top |  |
| 22 | The Postmaster's Band (13390) | 17.4 |  |  | 1.8 | 19.2 | 18.4 | 19.2 | top |  |
| 23 | Insightful Hood (18490) | 18.9 |  |  |  | 18.9 | 17.7 | 18.9 | top |  |
| 24 | Dreadmist Mask (16698) | 16.1 |  |  | 2.3 | 18.5 | 17.6 | 18.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Wildheart Cowl (16720) | 13.8 |  |  | 4.3 | 18.2 | 17.5 | 18.2 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Living Crown (252561) | 18.1 |  |  |  | 18.1 | 17.3 | 18.1 | top |  |
| 35 | Devout Crown (16693) | 13.9 |  |  | 2.3 | 16.2 | 15.5 | 16.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defias Enforcer's Mask (287019) | 15.9 |  |  |  | 15.9 | 14.1 | 15.9 | unvalued: set not in the sim |  |
| 57 | Beaststalker's Cap (16677) | 12.1 |  |  | 2.0 | 14.1 | 13.5 | 14.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Shadowcraft Cap (16707) | 8.7 |  |  | 2.0 | 10.7 | 10.4 | 10.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Savage Gladiator Helm (11729) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | unvalued: set not in the sim |  |
| 157 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Star of Mystaria (12103) | 3.3 |  |  |  | 3.3 | 22.7 | 3.3 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 7.2 |  |  |  | 7.2 | 22.0 | 7.2 | top, current | yes |
| 3 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 19.6 | 0.0 | top, guide |  |
| 4 | Beads of Ogre Might (22150) | 4.7 |  |  |  | 4.7 | 19.6 | 4.7 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 3.0 |  |  |  | 3.0 | 18.0 | 3.0 | top, guide |  |
| 6 | Sentimental Locket (276740) | 3.0 |  |  |  | 3.0 | 18.0 | 3.0 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 0.0 |  |  |  | 0.0 | 15.2 | 0.0 | top |  |
| 8 | Mark of Fordring (15411) | 14.0 |  |  |  | 14.0 | 13.1 | 14.0 | top, guide |  |
| 9 | Lady Maye's Pendant (14558) | 13.0 |  |  |  | 13.0 | 12.3 | 13.0 | top, guide |  |
| 10 | Tempest Talisman (18317) | 12.4 |  |  |  | 12.4 | 11.6 | 12.4 | top |  |
| 11 | Emberfury Talisman (12929) | 11.2 |  |  |  | 11.2 | 10.4 | 11.2 | top |  |
| 12 | Jeweled Amulet of Cainwyn (1443) | 10.7 |  |  |  | 10.7 | 10.1 | 10.7 | top |  |
| 13 | Beads of Ogre Mojo (22149) | 10.6 |  |  |  | 10.6 | 10.1 | 10.6 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | top |  |
| 15 | Amulet of the Darkmoon (19491) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | top, guide |  |
| 16 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 17 | Archlight Talisman (15856) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 18 | Museum Keeper's Chain (281636) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 19 | Vermilion Necklace of the Gorilla (12027, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 20 | Granite Necklace of the Gorilla (12036, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 21 | Jungle Necklace of the Gorilla (12046, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 22 | Orb of the Darkmoon (19426) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 23 | Conqueror's Pendant (270126) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 24 | Selenium Chain of the Gorilla (12025, suffix 948) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 25 | Quicksilver Pendant of the Gorilla (12026, suffix 948) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 26 | Obsidian Pendant of the Gorilla (12035, suffix 948) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 27 | Swamp Pendant of the Gorilla (12045, suffix 948) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 80 | Lei of Lilies (1315) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |

## shoulder (38 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of The Five Thunders (227003) | 12.9 |  |  | 2.6 | 15.6 | 30.1 | 15.6 | top, guide |  |
| 2 | Truestrike Shoulders (12927) | 4.7 |  |  |  | 4.7 | 27.2 | 4.7 | top, guide |  |
| 3 | Spaulders of The Five Thunders (227019) | 22.4 |  |  | 2.6 | 25.0 | 22.9 | 25.0 | top, current | yes |
| 4 | Wyrmhide Spaulders (12082) | 2.4 |  |  |  | 2.4 | 24.9 | 2.4 | top, guide |  |
| 5 | Hermit's Pauldron (275737) | 5.2 |  |  |  | 5.2 | 24.7 | 5.2 | top, guide |  |
| 6 | Soulstealer Mantle (13374) | 10.1 |  |  |  | 10.1 | 24.6 | 10.1 | top |  |
| 7 | Mantle of the Timbermaw (19050) | 21.5 |  |  |  | 21.5 | 20.2 | 21.5 | top, guide |  |
| 8 | Death's Clutch (14503) | 11.9 |  |  |  | 11.9 | 20.4 | 11.9 | top, guide |  |
| 9 | Savage Gladiator Shoulders (277117) | 4.7 |  |  |  | 4.7 | 19.6 | 4.7 | top, guide: set not in the sim |  |
| 10 | Ironfeather Shoulders (15067) | 15.1 |  |  | 3.9 | 19.0 | 18.3 | 19.0 | top |  |
| 11 | Shroud of the Nathrezim (18720) | 19.0 |  |  |  | 19.0 | 17.8 | 19.0 | top |  |
| 12 | Darkspear Shoulderguards (272958) | 18.7 |  |  |  | 18.7 | 17.7 | 18.7 | top |  |
| 13 | Defiler's Mail Pauldrons (20203) | 15.6 |  |  | 1.8 | 17.4 | 16.7 | 17.4 | top, guide |  |
| 14 | Darkspear Shoulderpads (272103) | 17.1 |  |  |  | 17.1 | 16.2 | 17.1 | top |  |
| 15 | Darkspear Shoulders (272104) | 17.1 |  |  |  | 17.1 | 16.2 | 17.1 | top |  |
| 16 | Darkspear Pauldrons (272105) | 17.0 |  |  |  | 17.0 | 16.0 | 17.0 | top |  |
| 17 | Darkspear Epaulets (272106) | 17.0 |  |  |  | 17.0 | 16.0 | 17.0 | top, guide |  |
| 18 | Defiler's Lizardhide Shoulders (20175) | 15.1 |  |  | 1.0 | 16.1 | 15.4 | 16.1 | top |  |
| 19 | Defiler's Chain Pauldrons (20158) | 13.9 |  |  | 1.8 | 15.7 | 15.0 | 15.7 | top |  |
| 20 | Blue Dragonscale Shoulders (15049) | 12.0 |  |  | 3.6 | 15.7 | 15.0 | 15.7 | top |  |
| 21 | Magister's Mantle (16689) | 13.3 |  |  | 2.3 | 15.6 | 14.9 | 15.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Wildheart Spaulders (16718) | 11.1 |  |  | 4.3 | 15.4 | 14.8 | 15.4 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Burial Shawl (18681) | 15.2 |  |  |  | 15.2 | 14.4 | 15.2 | top |  |
| 24 | Halycon's Muzzle (13961) | 14.6 |  |  |  | 14.6 | 13.9 | 14.6 | top |  |
| 25 | Spaulders of Containment (287022) | 14.2 |  |  |  | 14.2 | 12.5 | 14.2 | top |  |
| 26 | Thuzadin Mantle (22412) | 14.1 |  |  |  | 14.1 | 13.4 | 14.1 | top |  |
| 28 | Devout Mantle (16695) | 11.3 |  |  | 2.3 | 13.6 | 13.0 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Defiler's Epaulets (20176) | 12.6 |  |  | 1.0 | 13.6 | 13.0 | 13.6 | set partner |  |
| 30 | Dreadmist Mantle (16701) | 11.2 |  |  | 2.3 | 13.5 | 13.0 | 13.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Pauldrons of Elements (16669) | 10.9 |  |  | 2.3 | 13.2 | 12.6 | 13.2 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 34 | Defiler's Leather Shoulders (20194) | 11.4 |  |  | 1.8 | 13.2 | 12.7 | 13.2 | set partner |  |
| 55 | Mantle of The Five Thunders (227011) | 8.8 |  |  | 2.6 | 11.4 | 11.0 | 11.4 | set partner |  |
| 56 | Shadowcraft Spaulders (16708) | 6.7 |  |  | 2.0 | 8.7 | 11.4 | 8.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Necropile Mantle (14633) | 8.6 |  |  | 2.4 | 11.1 | 10.7 | 11.1 | set partner |  |
| 70 | Defias Enforcer's Shoulderpads (276741) | 10.0 |  |  |  | 10.0 | 9.4 | 10.0 | unvalued: set not in the sim |  |
| 84 | Stormshroud Shoulders (15058) | 8.8 |  |  | 0.8 | 9.6 | 9.0 | 9.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Beaststalker's Mantle (16679) | 6.6 |  |  | 2.0 | 8.6 | 8.3 | 8.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 9.9 |  |  |  | 9.9 | 24.6 | 9.9 | top, current | yes |
| 2 | Howler's Furs (272414) | 5.5 |  |  |  | 5.5 | 20.4 | 5.5 | top, guide |  |
| 3 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 15.1 | 0.0 | top |  |
| 4 | Stalwart Cloak (272415) | 0.0 |  |  |  | 0.0 | 15.1 | 0.0 | top |  |
| 5 | Heliotrope Cloak (18496) | 13.4 |  |  |  | 13.4 | 12.5 | 13.4 | top, guide |  |
| 6 | Windserpent Scaled Cloak (284866) | 3.0 |  |  |  | 3.0 | 10.5 | 3.0 | top |  |
| 7 | Hide of the Wild (18510) | 10.1 |  |  |  | 10.1 | 9.6 | 10.1 | top |  |
| 8 | Fel Cape (279269) | 9.4 |  |  |  | 9.4 | 8.7 | 9.4 | top |  |
| 9 | Shroud of the Exile (15421) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top |  |
| 10 | Royal Tribunal Cloak (13376) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 11 | Cloak of the Cosmos (18389) | 9.2 |  |  |  | 9.2 | 8.7 | 9.2 | top |  |
| 12 | Master's Cloak of the Gorilla (10249, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 13 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 14 | Masterwork Cape of the Gorilla (10267, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 15 | Supreme Cape of the Gorilla (15437, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 16 | Chromatic Cloak (18509) | 8.8 |  |  |  | 8.8 | 8.2 | 8.8 | top |  |
| 17 | Deep Woodlands Cloak (19121) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top |  |
| 18 | Cape of the Black Baron (13340) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | top, guide |  |
| 19 | Spritecaster Cape (11623) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | top |  |
| 20 | Regal Direhorn Drape (280045) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | top |  |
| 21 | Deathguard's Cloak (20068) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | top |  |
| 22 | Shroud of Arcane Mastery (22330) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | top |  |
| 23 | Pale Moon Cloak (18734) | 3.8 |  |  |  | 3.8 | 8.2 | 3.8 | top, guide |  |
| 24 | Summit Drape (275668) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 34 | Celestial Cape of the Gorilla (14313, suffix 948) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 44 | Shroud of Domination (22337) | 7.3 |  |  |  | 7.3 | 6.9 | 7.3 | guide |  |
| 46 | Cloak of the Fleshborer (280062) | 7.2 |  |  |  | 7.2 | 6.8 | 7.2 | guide |  |
| 67 | Horseman's Unyielding Shroud (284100) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | unvalued: set not in the sim |  |

## chest (35 of 2501 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robes of Dark Summons (280057) | 8.2 |  |  |  | 8.2 | 35.1 | 8.2 | top |  |
| 2 | Dawn Armor (252483) | 20.1 |  |  |  | 20.1 | 34.1 | 20.1 | top, guide |  |
| 3 | Chain of The Five Thunders (227024) | 30.5 |  |  | 2.6 | 33.2 | 31.4 | 33.2 | top, current | yes |
| 4 | Furbolg Rib Protector (280084) | 6.1 |  |  |  | 6.1 | 28.5 | 6.1 | top |  |
| 5 | Timbermaw Tunic (252484) | 28.4 |  |  |  | 28.4 | 26.9 | 28.4 | top, guide |  |
| 6 | Onyxia Scale Breastplate (15141) | 26.3 |  |  |  | 26.3 | 24.8 | 26.3 | top, guide |  |
| 7 | Vest of The Five Thunders (227004) | 22.3 |  |  | 2.6 | 25.0 | 23.9 | 25.0 | top, guide |  |
| 8 | Savage Gladiator Chain (11726) | 24.3 |  |  |  | 24.3 | 22.9 | 24.3 | top, guide: set not in the sim |  |
| 9 | Tunic of The Five Thunders (227016) | 21.0 |  |  | 2.6 | 23.6 | 22.4 | 23.6 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 23.2 |  |  |  | 23.2 | 21.6 | 23.2 | top |  |
| 11 | Tombstone Breastplate (13944) | 22.8 |  |  |  | 22.8 | 21.2 | 22.8 | top, guide |  |
| 12 | Alanna's Embrace (13314) | 22.7 |  |  |  | 22.7 | 21.6 | 22.7 | top |  |
| 13 | Vest of Elements (16666) | 20.0 |  |  | 2.3 | 22.3 | 21.4 | 22.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 14 | Ogre Forged Hauberk (18530) | 22.0 |  |  |  | 22.0 | 20.7 | 22.0 | top, guide |  |
| 15 | Shadowcraft Tunic (16721) | 8.0 |  |  | 2.0 | 9.9 | 21.7 | 9.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Cutthroat Chestguard (276739) | 6.3 |  |  |  | 6.3 | 21.2 | 6.3 | top, guide |  |
| 17 | Tunic of the Crescent Moon (22409) | 20.3 |  |  |  | 20.3 | 19.1 | 20.3 | top |  |
| 18 | Magister's Robes (16688) | 17.6 |  |  | 2.3 | 20.0 | 19.0 | 20.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blue Dragonscale Breastplate (15048) | 16.0 |  |  | 3.6 | 19.7 | 18.8 | 19.7 | top |  |
| 20 | Wildthorn Mail (12624) | 4.3 |  |  |  | 4.3 | 19.2 | 4.3 | top |  |
| 21 | Stormshroud Armor (15056) | 17.7 |  |  | 0.8 | 18.5 | 17.1 | 18.5 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Chestplate of Tranquility (18373) | 18.2 |  |  |  | 18.2 | 17.3 | 18.2 | top |  |
| 23 | Spitfire Breastplate (20479) | 18.2 |  |  |  | 18.2 | 17.3 | 18.2 | top |  |
| 24 | The Postmaster's Tunic (13388) | 16.3 |  |  | 1.8 | 18.1 | 17.3 | 18.1 | top |  |
| 26 | Bonebrace Hauberk (14536) | 18.0 |  |  |  | 18.0 | 17.1 | 18.0 | top |  |
| 27 | Beaststalker's Tunic (16674) | 15.8 |  |  | 2.0 | 17.8 | 17.0 | 17.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Ironfeather Breastplate (15066) | 13.9 |  |  | 3.9 | 17.8 | 17.2 | 17.8 | set partner |  |
| 41 | Devout Robe (16690) | 13.9 |  |  | 2.3 | 16.2 | 15.5 | 16.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Bloodmail Hauberk (14611) | 11.7 |  |  | 4.0 | 15.7 | 15.1 | 15.7 | set partner |  |
| 49 | Wildheart Vest (16706) | 10.9 |  |  | 4.3 | 15.2 | 14.6 | 15.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Robe (16700) | 12.4 |  |  | 2.3 | 14.8 | 14.1 | 14.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Necropile Robe (14626) | 11.5 |  |  | 2.4 | 13.9 | 13.4 | 13.9 | set partner |  |
| 95 | Defias Enforcer's Chest (287020) | 12.7 |  |  |  | 12.7 | 12.1 | 12.7 | unvalued: set not in the sim |  |
| 205 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 214 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 1481 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 2.2 |  |  |  | 2.2 | 17.2 | 2.2 | top, guide |  |
| 2 | Blackmist Armguards (12966) | 2.1 |  |  |  | 2.1 | 17.2 | 2.1 | top, guide |  |
| 3 | Time-Forgotten Bindings (287041) | 0.0 |  |  |  | 0.0 | 15.2 | 0.0 | top |  |
| 4 | Wildheart Bracers (16714) | 10.2 |  |  | 4.3 | 14.5 | 14.0 | 14.5 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Bands of The Five Thunders (227017) | 11.5 |  |  | 2.6 | 14.1 | 13.6 | 14.1 | top, current | yes |
| 6 | Bindings of The Five Thunders (227001) | 10.9 |  |  | 2.6 | 13.5 | 13.0 | 13.5 | top |  |
| 7 | Dryad's Wrist Bindings (19595) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | top |  |
| 8 | Bindings of Elements (16671) | 5.7 |  |  | 2.3 | 8.0 | 12.3 | 8.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 9 | Windtalker's Wristguards (19582) | 11.2 |  |  |  | 11.2 | 10.7 | 11.2 | top, guide |  |
| 10 | Dryad's Wrist Bindings (19596) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | top |  |
| 11 | Forest Stalker's Bracers (19587) | 10.5 |  |  |  | 10.5 | 10.0 | 10.5 | top, guide |  |
| 12 | Magister's Bindings (16683) | 7.8 |  |  | 2.3 | 10.2 | 9.7 | 10.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Spitfire Bracers (20481) | 10.1 |  |  |  | 10.1 | 9.6 | 10.1 | top |  |
| 14 | Necropile Cuffs (14629) | 7.4 |  |  | 2.4 | 9.9 | 9.5 | 9.9 | top |  |
| 15 | Manacle Cuffs (11962) | 9.6 |  |  |  | 9.6 | 9.1 | 9.6 | top |  |
| 16 | Windtalker's Wristguards (19583) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top |  |
| 17 | Dreadmist Bracers (16703) | 7.0 |  |  | 2.3 | 9.4 | 9.0 | 9.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Sublime Wristguards (18497) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top |  |
| 19 | Modest Armguards (18458) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 20 | Skirmisher's Mail Bracers (252572) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 21 | Bracers of The Five Thunders (227009) | 6.6 |  |  | 2.6 | 9.2 | 8.9 | 9.2 | top |  |
| 22 | Forest Stalker's Bracers (19589) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top |  |
| 23 | Runecloth Cuffs (254123) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 26 | Adventurer's Bracers of the Gorilla (10256, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 51 | Devout Bracers (16697) | 5.3 |  |  | 2.3 | 7.6 | 7.4 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Beaststalker's Bindings (16681) | 4.6 |  |  | 2.0 | 6.5 | 6.4 | 6.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Shadowcraft Bracers (16710) | 4.6 |  |  | 2.0 | 6.5 | 6.4 | 6.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (36 of 1747 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skyfury Gauntlets (20133) | 14.3 |  |  |  | 14.3 | 28.5 | 14.3 | top, guide |  |
| 2 | Gauntlets of The Five Thunders (227006) | 11.2 |  |  | 2.6 | 13.8 | 28.4 | 13.8 | top, current | yes |
| 3 | Voone's Vice Grips (13963) | 2.7 |  |  |  | 2.7 | 25.3 | 2.7 | top, guide |  |
| 4 | Storm Gauntlets (12632) | 7.0 | 2.2 |  |  | 9.3 | 24.1 | 9.3 | top |  |
| 5 | Stormshroud Gloves (21278) | 8.8 |  |  | 0.8 | 9.6 | 24.1 | 9.6 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 6 | Fists of The Five Thunders (227022) | 20.8 |  |  | 2.6 | 23.4 | 22.2 | 23.4 | top, guide |  |
| 7 | Gauntlets of Elements (16672) | 7.0 |  |  | 2.3 | 9.4 | 22.7 | 9.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 8 | Bloodmail Gauntlets (14615) | 18.1 |  |  | 4.0 | 22.2 | 21.0 | 22.2 | top, guide |  |
| 9 | Dreadmist Wraps (16705) | 4.2 |  |  | 2.3 | 6.6 | 21.5 | 6.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Gauntlets of Accuracy (18349) | 4.6 |  |  |  | 4.6 | 19.6 | 4.6 | top |  |
| 11 | Compound Gloves (287018) | 4.3 |  |  |  | 4.3 | 19.2 | 4.3 | top |  |
| 12 | Gordok's Gauntlets (18367) | 17.7 |  |  |  | 17.7 | 16.6 | 17.7 | top |  |
| 13 | Brightspark Gloves (18387) | 16.2 |  |  |  | 16.2 | 15.1 | 16.2 | top |  |
| 14 | Gordok's Gloves (18368) | 16.2 |  |  |  | 16.2 | 15.1 | 16.2 | top, guide |  |
| 15 | Raider Handguards (272101) | 15.9 |  |  |  | 15.9 | 15.1 | 15.9 | top |  |
| 16 | Raider Handwraps (272097) | 15.6 |  |  |  | 15.6 | 14.7 | 15.6 | top |  |
| 17 | Stonerender Gauntlets (17007) | 15.3 |  |  |  | 15.3 | 14.6 | 15.3 | top |  |
| 18 | Grimm's Packing Gloves (276395) | 0.0 |  |  |  | 0.0 | 15.1 | 0.0 | top |  |
| 19 | Devilsaur Gauntlets (15063) | 14.4 |  |  |  | 14.4 | 13.5 | 14.4 | top, guide |  |
| 20 | Darkspinner Claws (13532) | 0.0 |  |  |  | 0.0 | 13.6 | 0.0 | top |  |
| 21 | Spitfire Gauntlets (20480) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | top |  |
| 22 | Raider Handwraps (272098) | 13.3 |  |  |  | 13.3 | 12.6 | 13.3 | top |  |
| 23 | Timbermaw Brawlers (19049) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | top, guide |  |
| 24 | Hands of Power (13253) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | top |  |
| 25 | Gargoyle Slashers (13957) | 13.1 |  |  |  | 13.1 | 12.2 | 13.1 | top |  |
| 26 | Skirmisher's Mail Gauntlets (252586) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 27 | Raider Gloves (272099) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 28 | Raider Handguards (272102) | 12.9 |  |  |  | 12.9 | 12.2 | 12.9 | top |  |
| 29 | Slaghide Gauntlets of the Gorilla (13258, suffix 964) | 12.9 |  |  |  | 12.9 | 12.2 | 12.9 | top |  |
| 44 | Magister's Gloves (16684) | 9.3 |  |  | 2.3 | 11.6 | 11.1 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grasp of The Five Thunders (227014) | 8.3 |  |  | 2.6 | 10.9 | 10.5 | 10.9 | set partner |  |
| 57 | Beaststalker's Gloves (16676) | 8.9 |  |  | 2.0 | 10.9 | 10.5 | 10.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Savage Gladiator Grips (11730) | 10.4 |  |  |  | 10.4 | 9.8 | 10.4 | unvalued: set not in the sim |  |
| 76 | Wildheart Gloves (16717) | 5.8 |  |  | 4.3 | 10.1 | 9.9 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Shadowcraft Gloves (16712) | 8.2 |  |  | 2.0 | 10.1 | 9.8 | 10.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Gloves (16692) | 6.7 |  |  | 2.3 | 9.0 | 8.7 | 9.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 1603 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 12.5 |  |  | 2.6 | 15.1 | 29.6 | 15.1 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 24.0 |  |  |  | 24.0 | 22.6 | 24.0 | top, guide |  |
| 3 | Ban'thok Sash (11662) | 9.3 |  |  |  | 9.3 | 23.9 | 9.3 | top |  |
| 4 | Clutch of Andros (13956) | 8.7 |  |  |  | 8.7 | 23.3 | 8.7 | top, guide |  |
| 5 | Cord of The Five Thunders (227008) | 19.6 |  |  | 2.6 | 22.2 | 21.0 | 22.2 | top |  |
| 6 | Marksman's Girdle (22232) | 6.4 |  |  |  | 6.4 | 21.3 | 6.4 | top, guide |  |
| 7 | Defiler's Mail Girdle (20195) | 16.7 |  |  | 1.8 | 18.5 | 17.3 | 18.5 | top |  |
| 8 | Defiler's Cloth Girdle (20163) | 17.1 |  |  | 1.0 | 18.1 | 17.0 | 18.1 | top |  |
| 9 | Defiler's Lizardhide Girdle (20171) | 16.7 |  |  | 1.0 | 17.7 | 16.5 | 17.7 | top |  |
| 10 | Defiler's Chain Girdle (20150) | 15.6 |  |  | 1.8 | 17.4 | 16.4 | 17.4 | top |  |
| 11 | Defiler's Leather Girdle (20190) | 15.6 |  |  | 1.8 | 17.4 | 16.4 | 17.4 | top |  |
| 12 | Stormseeker's Girdle (272399) | 17.3 |  |  |  | 17.3 | 16.4 | 17.3 | top |  |
| 13 | Bloodmail Belt (14614) | 12.9 |  |  | 4.0 | 16.9 | 16.3 | 16.9 | top |  |
| 14 | Windseeker's Belt (272410) | 16.5 |  |  |  | 16.5 | 15.8 | 16.5 | top, guide |  |
| 15 | Girdle of Insight (18504) | 16.4 |  |  |  | 16.4 | 15.6 | 16.4 | top, guide |  |
| 16 | Ferocity of the Timbermaw (227805) | 16.3 |  |  |  | 16.3 | 15.6 | 16.3 | top |  |
| 17 | Cord of Elements (16673) | 13.5 |  |  | 2.3 | 15.9 | 15.2 | 15.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 18 | Magister's Belt (16685) | 13.3 |  |  | 2.3 | 15.6 | 14.9 | 15.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Warpwood Binding (18393) | 15.5 |  |  |  | 15.5 | 14.6 | 15.5 | top, guide |  |
| 20 | Sash of The Five Thunders (227010) | 12.8 |  |  | 2.6 | 15.5 | 14.7 | 15.5 | top |  |
| 21 | Defiler's Cloth Girdle (20165) | 14.6 |  |  |  | 14.6 | 13.7 | 14.6 | top |  |
| 22 | Deeproar Cord (280011) | 14.4 |  |  |  | 14.4 | 13.5 | 14.4 | top |  |
| 23 | Dustfeather Sash (12589) | 14.0 |  |  |  | 14.0 | 13.3 | 14.0 | top |  |
| 26 | Wildheart Belt (16716) | 9.4 |  |  | 4.3 | 13.8 | 13.3 | 13.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Verek's Leash (22242) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | guide |  |
| 30 | Dreadmist Belt (16702) | 10.9 |  |  | 2.3 | 13.3 | 12.7 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Might of the Timbermaw (19044) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | guide |  |
| 32 | Devout Belt (16696) | 10.8 |  |  | 2.3 | 13.2 | 12.6 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Beaststalker's Belt (16680) | 10.7 |  |  | 2.0 | 12.6 | 12.1 | 12.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Shadowcraft Belt (16713) | 8.2 |  |  | 2.0 | 10.1 | 9.8 | 10.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (35 of 1977 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 19.5 |  |  |  | 19.5 | 33.5 | 19.5 | top |  |
| 2 | Ironfeather Leggings (252486) | 32.0 |  |  |  | 32.0 | 30.2 | 32.0 | top, current | yes |
| 3 | Kilt of The Five Thunders (227005) | 14.9 |  |  | 2.6 | 17.5 | 31.9 | 17.5 | top |  |
| 4 | Pristine Scorpid Leggings (252606) | 31.4 |  |  |  | 31.4 | 29.8 | 31.4 | top, guide |  |
| 5 | Blademaster Leggings (12963) | 13.6 |  |  |  | 13.6 | 27.8 | 13.6 | top, guide |  |
| 6 | Outrider's Lizardhide Pants (22741) | 26.9 |  |  |  | 26.9 | 25.6 | 26.9 | top |  |
| 7 | Magister's Leggings (16687) | 9.8 |  |  | 2.3 | 12.1 | 25.2 | 12.1 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Outrider's Mail Leggings (22676) | 25.0 |  |  |  | 25.0 | 23.5 | 25.0 | top |  |
| 9 | Plaguehound Leggings (18736) | 9.1 |  |  |  | 9.1 | 23.9 | 9.1 | top |  |
| 10 | Legplates of The Five Thunders (227020) | 20.3 |  |  | 2.6 | 22.9 | 21.9 | 22.9 | top, guide |  |
| 11 | Red Dragonscale Leggings (252603) | 22.5 |  |  |  | 22.5 | 21.3 | 22.5 | top |  |
| 12 | Bloodmail Legguards (14612) | 17.0 |  |  | 4.0 | 21.0 | 20.1 | 21.0 | top, guide |  |
| 13 | Defias Enforcer's Legguards (276746) | 6.1 |  |  |  | 6.1 | 20.9 | 6.1 | top, unvalued: set not in the sim |  |
| 14 | Blue Dragonscale Leggings (20295) | 16.6 |  |  | 3.6 | 20.3 | 19.4 | 20.3 | top |  |
| 15 | Outrider's Silk Leggings (22747) | 19.7 |  |  |  | 19.7 | 18.8 | 19.7 | top |  |
| 16 | Wildheart Kilt (16719) | 14.8 |  |  | 4.3 | 19.1 | 18.4 | 19.1 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Leggings of Destruction (18524) | 19.1 |  |  |  | 19.1 | 17.9 | 19.1 | top |  |
| 18 | Stormshroud Pants (15057) | 17.7 |  |  | 0.8 | 18.5 | 17.1 | 18.5 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 19 | Windscale Sarong (10842) | 3.2 |  |  |  | 3.2 | 18.3 | 3.2 | top |  |
| 20 | Silvermoon Leggings (18378) | 18.1 |  |  |  | 18.1 | 17.2 | 18.1 | top |  |
| 21 | Dire Warbear Woolies (227804) | 3.0 |  |  |  | 3.0 | 18.0 | 3.0 | top |  |
| 22 | Devilsaur Leggings (15062) | 17.9 |  |  |  | 17.9 | 16.9 | 17.9 | top, guide |  |
| 23 | Luminary Kilt (11823) | 17.8 |  |  |  | 17.8 | 17.0 | 17.8 | top |  |
| 24 | Warbear Woolies (15065) | 17.4 |  |  |  | 17.4 | 16.7 | 17.4 | top, guide |  |
| 25 | Outrider's Leather Pants (22740) | 17.3 |  |  |  | 17.3 | 16.3 | 17.3 | top |  |
| 26 | Skyshroud Leggings (13170) | 17.2 |  |  |  | 17.2 | 16.5 | 17.2 | top |  |
| 27 | Beaststalker's Pants (16678) | 15.1 |  |  | 2.0 | 17.1 | 16.4 | 17.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Kilt of Elements (16668) | 14.3 |  |  | 2.3 | 16.6 | 16.0 | 16.6 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 33 | The Postmaster's Trousers (13389) | 14.4 |  |  | 1.8 | 16.2 | 15.5 | 16.2 | set partner |  |
| 57 | Leggings of The Five Thunders (227012) | 11.4 |  |  | 2.6 | 14.0 | 13.5 | 14.0 | set partner |  |
| 60 | Necropile Leggings (14632) | 11.5 |  |  | 2.4 | 13.9 | 13.3 | 13.9 | set partner |  |
| 67 | Dreadmist Leggings (16699) | 11.3 |  |  | 2.3 | 13.6 | 13.1 | 13.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Skirt (16694) | 10.2 |  |  | 2.3 | 12.5 | 12.0 | 12.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Savage Gladiator Leggings (11728) | 10.6 |  |  |  | 10.6 | 10.1 | 10.6 | unvalued: set not in the sim |  |
| 111 | Shadowcraft Pants (16709) | 7.7 |  |  | 2.0 | 9.7 | 9.4 | 9.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1657 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 10.9 |  |  | 4.0 | 14.9 | 29.5 | 14.9 | top, guide |  |
| 2 | Kayser's Boots of Precision (22231) | 9.8 |  |  |  | 9.8 | 24.4 | 9.8 | top, guide |  |
| 3 | Greaves of Withering Despair (22240) | 8.9 |  |  |  | 8.9 | 23.6 | 8.9 | top, guide |  |
| 4 | Windreaver Greaves (13967) | 7.9 |  |  |  | 7.9 | 22.7 | 7.9 | top, guide |  |
| 5 | Treads of The Five Thunders (227023) | 15.8 |  |  | 2.6 | 18.4 | 17.7 | 18.4 | top, guide |  |
| 6 | Slippers of The Five Thunders (227007) | 15.6 |  |  | 2.6 | 18.3 | 17.5 | 18.3 | top, current | yes |
| 7 | Dragonrider Boots (18102) | 14.4 |  |  |  | 14.4 | 13.7 | 14.4 | top |  |
| 8 | Omnicast Boots (11822) | 13.3 |  |  |  | 13.3 | 12.7 | 13.3 | top |  |
| 9 | Shadowcraft Boots (16711) | 6.4 |  |  | 2.0 | 8.4 | 12.6 | 8.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Masterwork Boots of the Gorilla (10270, suffix 963) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top |  |
| 11 | Triumphant Sabatons of the Gorilla (15678, suffix 963) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top |  |
| 12 | Magister's Boots (16682) | 10.0 |  |  | 2.3 | 12.4 | 11.9 | 12.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Waterspout Boots (18322) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | top |  |
| 14 | The Postmaster's Treads (13391) | 10.5 |  |  | 1.8 | 12.3 | 11.7 | 12.3 | top |  |
| 15 | Necropile Boots (14631) | 9.7 |  |  | 2.4 | 12.2 | 11.7 | 12.2 | top |  |
| 16 | Apprentice's Protective Treads (280078) | 12.2 |  |  |  | 12.2 | 11.4 | 12.2 | top |  |
| 17 | Mighty Boots of the Gorilla (10146, suffix 961) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 18 | Adventurer's Boots of the Gorilla (10257, suffix 961) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 19 | Supreme Shoes of the Gorilla (15435, suffix 961) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 20 | Mercurial Greaves of the Gorilla (10155, suffix 960) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | top |  |
| 22 | Engraved Boots of the Gorilla (10234, suffix 960) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | top |  |
| 23 | Grand Boots of the Gorilla (15189, suffix 960) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | top |  |
| 25 | Impenetrable Sabatons of the Gorilla (15658, suffix 960) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | top |  |
| 26 | Magnificent Greaves of the Gorilla (15674, suffix 960) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | top |  |
| 27 | Greaves of The Five Thunders (227015) | 8.9 |  |  | 2.6 | 11.5 | 11.1 | 11.5 | top |  |
| 38 | Boots of Elements (16670) | 8.3 |  |  | 2.3 | 10.6 | 10.4 | 10.6 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 43 | Defiler's Lizardhide Boots (20167) | 9.3 |  |  | 1.0 | 10.3 | 9.8 | 10.3 | set partner |  |
| 47 | Wildheart Boots (16715) | 5.8 |  |  | 4.3 | 10.1 | 9.9 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Defiler's Chain Greaves (20154) | 8.2 |  |  | 1.8 | 10.0 | 9.6 | 10.0 | set partner |  |
| 50 | Defiler's Mail Greaves (20199) | 8.2 |  |  | 1.8 | 10.0 | 9.6 | 10.0 | set partner |  |
| 51 | Scalegut Treaders (275618) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | guide |  |
| 63 | Beaststalker's Boots (16675) | 7.8 |  |  | 2.0 | 9.7 | 9.4 | 9.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Defiler's Cloth Boots (20159) | 8.4 |  |  | 1.0 | 9.4 | 9.0 | 9.4 | set partner |  |
| 73 | Dreadmist Sandals (16704) | 6.8 |  |  | 2.3 | 9.1 | 8.8 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Defiler's Leather Boots (20186) | 6.8 |  |  | 1.8 | 8.6 | 8.3 | 8.6 | set partner |  |
| 87 | Devout Sandals (16691) | 6.3 |  |  | 2.3 | 8.6 | 8.3 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Savage Gladiator Greaves (11731) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | unvalued: set not in the sim |  |
| 117 | Stormcloth Boots (10039) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | unvalued: set not in the sim |  |
| 129 | Defias Enforcer's Prowlers (287021) | 5.5 |  |  |  | 5.5 | 5.3 | 5.5 | unvalued: set not in the sim |  |

## finger (30 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 11.6 |  |  |  | 11.6 | 25.9 | 11.6 | top, current | yes |
| 2 | Channeler's Ring (272406) | 10.0 |  |  |  | 10.0 | 24.5 | 10.0 | top, current | yes |
| 3 | Rune Band of Wizardry (22339) | 5.1 |  |  |  | 5.1 | 20.0 | 5.1 | top, guide |  |
| 4 | Ring of Demonic Guile (18314) | 4.7 |  |  |  | 4.7 | 19.5 | 4.7 | top, guide |  |
| 5 | Cutthroat's Signet (272408) | 4.3 |  |  |  | 4.3 | 19.2 | 4.3 | top, guide |  |
| 6 | Blackstone Ring (17713) | 4.0 |  |  |  | 4.0 | 18.9 | 4.0 | top, guide |  |
| 7 | Tarnished Elven Ring (18500) | 3.0 |  |  |  | 3.0 | 18.0 | 3.0 | top |  |
| 8 | Venomvessel Ring (280015) | 0.1 |  |  |  | 0.1 | 16.7 | 0.1 | top, guide |  |
| 9 | Signet of the Soulless Rider (284102) | 6.0 |  |  |  | 6.0 | 13.3 | 6.0 | top, unvalued: set not in the sim |  |
| 10 | Don Rodrigo's Band (21563) | 13.3 |  |  |  | 13.3 | 12.5 | 13.3 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 13.1 |  |  |  | 13.1 | 12.3 | 13.1 | top |  |
| 12 | Magus Ring (13283) | 5.6 |  |  |  | 5.6 | 12.8 | 5.6 | top |  |
| 13 | Eye of Orgrimmar (12545) | 12.1 |  |  |  | 12.1 | 11.5 | 12.1 | top |  |
| 14 | Amalgam's Band (22326) | 11.6 |  |  |  | 11.6 | 10.8 | 11.6 | top, guide |  |
| 15 | Painweaver Band (13098) | 11.2 |  |  |  | 11.2 | 10.4 | 11.2 | top, guide |  |
| 16 | Jereman's Bauble (275738) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | top |  |
| 17 | Band of the Damned (276073) | 11.0 |  |  |  | 11.0 | 10.4 | 11.0 | top |  |
| 18 | Seal of Rivendare (13345) | 11.0 |  |  |  | 11.0 | 10.4 | 11.0 | top |  |
| 19 | Engraved Band (260219) | 10.5 |  |  |  | 10.5 | 9.9 | 10.5 | top, guide |  |
| 20 | Maiden's Circle (13001) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | top |  |
| 21 | Opal Ring of the Gorilla (11980, suffix 954) | 9.8 |  |  |  | 9.8 | 9.2 | 9.8 | top |  |
| 22 | Prismatic Band of the Gorilla (12017, suffix 952) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 23 | Blood of the Martyr (17045) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 24 | Deep Rooted Ring (19109) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top |  |
| 25 | Runed Ring of Intellect (862, suffix 214) | 9.2 |  |  |  | 9.2 | 8.7 | 9.2 | top |  |
| 26 | Band of Rumination (18103) | 8.9 |  |  |  | 8.9 | 8.3 | 8.9 | top |  |
| 29 | Granite Ring of the Gorilla (12005, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 30 | Jungle Ring of the Gorilla (12016, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 36 | The Postmaster's Seal (13392) | 6.5 |  |  | 1.8 | 8.4 | 8.1 | 8.4 | set partner |  |
| 112 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (61 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.8 | 13.4 |  |  | 22.2 | 21.5 | 22.2 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | top, guide |  |
| 3 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 15.1 | 0.0 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 14.8 |  |  | 14.8 | 14.8 | 14.8 | top, current | yes |
| 5 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.2 |  |  | 14.2 | 14.2 | 14.2 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 2.8 |  |  |  | 2.8 | 13.2 | 2.8 | top, guide |  |
| 7 | Adaptive Combat Assistant (272437) | 10.9 | 1.7 |  |  | 12.6 | 10.9 | 12.6 | top, guide |  |
| 8 | Hand of Justice (11815) | 2.4 | 7.7 |  |  | 10.1 | 10.0 | 10.1 | top, guide |  |
| 9 | Eye of the Beast (13968) | 8.8 |  |  |  | 8.8 | 8.2 | 8.8 | top |  |
| 10 | Weakness Analyzer (272438) | 7.0 | 1.0 |  |  | 8.0 | 7.7 | 8.0 | top, guide |  |
| 11 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 7.6 | 0.0 | top, guide: unmodelled use |  |
| 12 | Jewel of the Guard Captain (270225) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | top, guide |  |
| 13 | Royal Seal of Eldre'Thalas (18471) | 7.0 |  |  |  | 7.0 | 6.8 | 7.0 | top |  |
| 14 | Behemoth Bones (280065) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | top, guide |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | top |  |
| 16 | Counterattack Lodestone (18537) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top, guide |  |
| 17 | Briarwood Reed (12930) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top |  |
| 18 | Barov Peasant Caller (14022) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 19 | Scalding Flamehoof (280074) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top, guide |  |
| 20 | Lucky Shovelnose Tuft (280060) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top, guide |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 22 | Zarla's Snack Pouch (276744) | 4.3 |  |  |  | 4.3 | 4.1 | 4.3 | top |  |
| 23 | Vigilance Charm (18370) | 4.3 |  |  |  | 4.3 | 4.1 | 4.3 | top, guide |  |
| 28 | Flamebreak Talisman (280071) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | guide |  |
| 30 | Smokey's Lighter (13171) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | guide |  |
| 35 | Burst of Knowledge (11832) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | guide |  |
| 37 | Mindtap Talisman (18371) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | guide |  |
| 42 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 53 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (50 of 1287 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Flameslash Crescent (280056) | 20.6 |  | -14.8 |  | 5.8 | 27.2 | 5.8 | top, top two-hand, guide |  |
| 2 | The Unstoppable Force (19323) | 25.4 |  | 1.6 |  | 26.9 | 25.2 | 26.9 | top, top two-hand, guide: unmodelled chance on hit |  |
| 3 | Brain Hacker (1263) | 8.8 | 15.0 |  |  | 23.8 | 23.2 | 23.8 | top, top two-hand, current | yes |
| 4 | The Blackrock Slicer (13285) | 0.0 | 25.2 | -6.7 |  | 18.4 | 18.4 | 18.4 | top, top two-hand, guide |  |
| 5 | Treant's Bane (18538) | 21.9 | 8.1 | -11.6 |  | 18.4 | 16.9 | 18.4 | top, top two-hand, guide |  |
| 6 | Ironbark Staff (20220) | 58.9 |  | -42.7 |  | 16.3 | 13.2 | 16.3 | top, top two-hand |  |
| 7 | Stormcarver (250617) | 18.9 |  | -5.3 |  | 13.6 | 12.8 | 13.6 | top, top two-hand, guide |  |
| 8 | Taran Icebreaker (2915) | 0.0 | 20.5 | -8.0 |  | 12.5 | 12.5 | 12.5 | top, top two-hand |  |
| 9 | Seeping Willow (12969) | 0.0 | 17.4 | -5.0 |  | 12.5 | 12.5 | 12.5 | top, top two-hand, guide |  |
| 10 | Brutehammer of Magic (15267, suffix 990707) | 34.8 |  | -22.3 |  | 12.4 | 10.8 | 12.4 | top, top two-hand |  |
| 11 | Pylon Poker (287046) | 10.8 |  | -13.0 |  | -2.3 | 12.4 | -2.3 | top, top two-hand |  |
| 12 | Arcanite Reaper (12784) | 12.3 |  | -1.4 |  | 10.8 | 10.3 | 10.8 | top, top two-hand, guide |  |
| 13 | Shimmering Platinum Warhammer (15418) | 0.0 | 26.8 | -16.5 |  | 10.4 | 10.4 | 10.4 | top |  |
| 14 | Slavedriver's Cane (13372) | 12.4 |  | -4.6 |  | 7.8 | 7.2 | 7.8 | top |  |
| 15 | Enchanted Battlehammer (12776) | 0.0 |  | -23.0 |  | -23.0 | 7.2 | -23.0 | top |  |
| 16 | Hammer of Thundering Hooves (280018) | 19.1 |  | -13.4 |  | 5.7 | 4.6 | 5.7 | top, guide |  |
| 17 | Hammer of the Titans (12796) | 6.4 |  | -1.5 |  | 4.9 | 4.6 | 4.9 | top, unvalued: unmodelled chance on hit |  |
| 18 | Dreadforge Retaliator (11931) | 17.1 |  | -12.8 |  | 4.4 | 3.3 | 4.4 | top |  |
| 19 | Fierce Mauler of Magic (15266, suffix 990701) | 33.5 |  | -31.5 |  | 2.0 | 0.5 | 2.0 | top |  |
| 20 | Staff of Sorrow (280082) | 32.8 |  | -53.7 |  | -20.9 | 0.5 | -20.9 | top |  |
| 21 | Bonecrusher (18420) | 19.9 |  | -19.8 |  | 0.2 | -1.0 | 0.2 | top, guide |  |
| 22 | Colossal Great Axe of Magic (15271, suffix 990691) | 29.8 |  | -29.6 |  | 0.1 | -1.2 | 0.1 | top |  |
| 23 | Lavastone Hammer (22208) | 18.9 |  | -19.7 |  | -0.8 | -1.6 | -0.8 | top |  |
| 34 | Malown's Slam (13393) | 0.0 |  | -6.1 |  | -6.1 | -6.1 | -6.1 | unvalued: unmodelled chance on hit |  |
| 59 | Dark Iron Pulverizer (11608) | 0.0 |  | -20.4 |  | -20.4 | -20.4 | -20.4 | unvalued: unmodelled chance on hit |  |
| 66 | Spire of the Stoneshaper (12532) | 32.8 |  | -57.5 |  | -24.7 | -26.1 | -24.7 | unvalued: unmodelled use |  |
| 74 | Princess Theradras' Scepter (17766) | 0.0 |  | -28.3 |  | -28.3 | -28.3 | -28.3 | unvalued: unmodelled chance on hit |  |
| 78 | The Judge's Gavel (12528) | 0.0 |  | -32.3 |  | -32.3 | -32.3 | -32.3 | unvalued: unmodelled chance on hit |  |
| 79 | Ironfoe (11684) | 0.0 | 40.8 | -73.9 |  | -33.1 | -33.1 | -33.1 | top one-hand |  |
| 80 | Enchanted Azsharite Felbane Staff (10698) | 7.9 |  | -42.7 |  | -34.8 | -35.2 | -34.8 | unvalued: unmodelled use |  |
| 91 | Bleakwood Hew (12769) | 4.7 |  | -44.9 |  | -40.2 | -40.4 | -40.2 | unvalued: unmodelled chance on hit |  |
| 95 | Dark Iron Sunderer (11607) | 0.0 |  | -42.1 |  | -42.1 | -42.1 | -42.1 | unvalued: unmodelled chance on hit |  |
| 100 | Greenhammer (279261) | 2.4 |  | -64.9 |  | -62.4 | -47.4 | -62.4 | top one-hand |  |
| 109 | Axe of the Deep Woods (811) | 0.0 | 11.9 | -67.8 |  | -55.9 | -55.9 | -55.9 | top one-hand |  |
| 112 | Frostbite (19103) | 6.4 |  | -65.6 |  | -59.2 | -59.4 | -59.2 | top one-hand |  |
| 113 | Demon's Claw of Magic (15240, suffix 990634) | 27.8 |  | -87.5 |  | -59.7 | -60.9 | -59.7 | top one-hand |  |
| 114 | Iceblade Hacker (13952) | 0.0 | 75.7 | -137.5 |  | -61.8 | -61.8 | -61.8 | top one-hand |  |
| 115 | Mass of McGowan (13006) | 4.3 |  | -67.7 |  | -63.4 | -63.6 | -63.4 | top one-hand |  |
| 117 | Darkspear Skirmisher's Bludgeon (272091) | 2.2 |  | -66.2 |  | -64.1 | -64.2 | -64.1 | top one-hand |  |
| 119 | Bagh Nakh (250618) | 3.9 |  | -68.9 |  | -64.9 | -65.1 | -64.9 | top one-hand |  |
| 120 | Bloody Claws of Attack (280068) | 6.0 |  | -71.0 |  | -65.0 | -65.4 | -65.0 | top one-hand |  |
| 121 | Lightcrest Hammer (276419) | 0.0 | 19.0 | -84.2 |  | -65.2 | -65.2 | -65.2 | top one-hand |  |
| 128 | Demonfork (12621) | 0.0 |  | -72.5 |  | -72.5 | -72.5 | -72.5 | unvalued: unmodelled chance on hit |  |
| 159 | Serenity (12781) | 0.0 |  | -87.3 |  | -87.3 | -87.3 | -87.3 | unvalued: unmodelled chance on hit |  |
| 207 | Hurd Smasher (13198) | 0.0 |  | -110.5 |  | -110.5 | -110.5 | -110.5 | unvalued: unmodelled chance on hit |  |
| 222 | Fist of the Damned (10804) | 0.0 |  | -117.3 |  | -117.3 | -117.3 | -117.3 | unvalued: unmodelled chance on hit |  |
| 228 | Fist of Stone (17733) | 0.0 |  | -120.0 |  | -119.9 | -119.9 | -119.9 | unvalued: unmodelled chance on hit |  |
| 229 | Fist of Stone (17943) | 0.0 |  | -119.9 |  | -119.9 | -119.9 | -119.9 | unvalued: unmodelled chance on hit |  |
| 255 | Enchanted Azsharite Felbane Dagger (10697) | 3.6 |  | -135.7 |  | -132.1 | -132.3 | -132.1 | unvalued: unmodelled use |  |
| 260 | Julie's Dagger (6660) | 0.0 |  | -135.7 |  | -135.7 | -135.7 | -135.7 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.4 |  |  |  | 6.4 | 21.2 | 6.4 | top, top shield |  |
| 2 | Scepter of Interminable Focus (22329) | 12.6 |  |  |  | 12.6 | 19.3 | 12.6 | top, top held |  |
| 3 | Cloud Stone (17737) | 3.7 |  |  |  | 3.7 | 15.5 | 3.7 | top, top held |  |
| 4 | Skull of Burning Shadows (13524) | 0.0 |  |  |  | 0.0 | 15.1 | 0.0 | top, top held |  |
| 5 | Obsidian Bauble (18316) | 14.4 |  |  |  | 14.4 | 13.6 | 14.4 | top, top held |  |
| 6 | Evergreen Shield (279262) | 12.0 |  |  |  | 12.0 | 11.2 | 12.0 | top, top shield |  |
| 7 | Therazane's Touch (19315) | 11.3 |  |  |  | 11.3 | 10.9 | 11.3 | top, top held |  |
| 8 | Rhombeard Protector (13205) | 11.2 |  |  |  | 11.2 | 10.6 | 11.2 | top, top shield |  |
| 9 | Vial of Vile Liquid (284228) | 10.4 |  |  |  | 10.4 | 9.7 | 10.4 | top, top held |  |
| 10 | Tome of the Lost (22253) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | top, top held |  |
| 11 | Triumphant Shield of the Gorilla (15687, suffix 954) | 9.8 |  |  |  | 9.8 | 9.2 | 9.8 | top, top shield |  |
| 12 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 9.8 |  |  |  | 9.8 | 9.2 | 9.8 | top, top held |  |
| 13 | Master's Rod of the Gorilla (15942, suffix 954) | 9.8 |  |  |  | 9.8 | 9.2 | 9.8 | top, top held |  |
| 14 | Eternal Rod of the Gorilla (15989, suffix 954) | 9.8 |  |  |  | 9.8 | 9.2 | 9.8 | top, top held |  |
| 15 | Tome of Knowledge (13385) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, top held |  |
| 16 | Mercurial Guard of the Gorilla (10158, suffix 952) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top, top shield |  |
| 17 | Masterwork Shield of the Gorilla (10271, suffix 952) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top, top shield |  |
| 18 | Hyperion Shield of the Gorilla (10367, suffix 952) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top, top shield |  |
| 19 | Exalted Shield of the Gorilla (14982, suffix 952) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top, top shield |  |
| 20 | Glowing Black Orb (20694) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top, top held |  |
| 21 | Spellbound Tome (18695) | 9.2 |  |  |  | 9.2 | 8.7 | 9.2 | top |  |
| 22 | Demon Guard of the Gorilla (10366, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top shield |  |
| 23 | Impenetrable Wall of the Gorilla (15667, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top shield |  |
| 25 | Heroic Guard of the Gorilla (15887, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top shield |  |
| 27 | Bonecaster's Star of the Gorilla (15986, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 28 | Astral Orb of the Gorilla (15987, suffix 951) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 52 | Book of the Dead (13353) | 7.6 |  |  |  | 7.6 | 7.2 | 7.6 | unvalued: unmodelled use |  |
| 142 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Lapidis Tankard of Tidesippe (4696) | -2.2 |  |  |  | -2.2 | -2.1 | -2.2 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of the Maelstrom (272432) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top, current | yes |
| 2 | Totem of Rage (22395) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | top, guide |  |
| 4 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |

