# Shortlist: enh

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `034860c0aef9adaa4828`, in 33s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 9.3598, Crit 8.1812, SpellPenetration 0.8917, Intellect 0.4440, Strength 0.4240, SpellPower 0.3894
- below 8% hit: Hit 15.3494, Expertise 8.7089, Crit 8.3738, SpellPenetration 0.8609, Intellect 0.4402, Strength 0.4040
- above 8% hit: Expertise 9.3598, Crit 8.1812, SpellPenetration 0.8917, Intellect 0.4440, Strength 0.4240, SpellPower 0.3894

## head (33 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 8.2 |  |  |  | 8.2 | 39.1 | 8.2 | top, guide |  |
| 2 | Scarlet Executioner's Guise (284086) | 10.3 |  |  |  | 10.3 | 33.0 | 10.3 | top, guide |  |
| 3 | Coif of The Five Thunders (227002) | 30.1 |  |  | 2.7 | 32.8 | 32.5 | 32.8 | top, guide |  |
| 4 | Blue Dragonscale Helm (252604) | 17.7 |  |  |  | 17.7 | 32.6 | 17.7 | top, guide |  |
| 5 | Black Dragonscale Helm (252605) | 31.0 |  |  |  | 31.0 | 31.7 | 31.0 | top, guide |  |
| 6 | Face of The Five Thunders (227021) | 28.0 |  |  | 2.7 | 30.7 | 30.4 | 30.7 | top, current | yes |
| 7 | Spellweaver's Turban (22267) | 12.9 |  |  |  | 12.9 | 27.9 | 12.9 | top |  |
| 8 | Eye of Rend (12587) | 18.6 |  |  |  | 18.6 | 26.3 | 18.6 | top, guide |  |
| 9 | Chief Architect's Monocle (11839) | 10.7 |  |  |  | 10.7 | 26.0 | 10.7 | top |  |
| 10 | Cap of the Scarlet Savant (12752) | 25.2 |  |  |  | 25.2 | 25.6 | 25.2 | top |  |
| 11 | Skyfury Helm (20134) | 25.3 |  |  |  | 25.3 | 25.3 | 25.3 | top, guide |  |
| 12 | Braincage (12549) | 8.9 |  |  |  | 8.9 | 24.3 | 8.9 | top |  |
| 13 | Crown of The Five Thunders (227013) | 20.1 |  |  | 2.7 | 22.8 | 23.0 | 22.8 | top |  |
| 14 | Carrion Scorpid Helm (18479) | 7.0 |  |  |  | 7.0 | 22.1 | 7.0 | top |  |
| 15 | Coif of Elements (16667) | 17.9 |  |  | 2.3 | 20.3 | 20.0 | 20.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 16 | Helm of Latent Power (18807) | 19.9 |  |  |  | 19.9 | 20.0 | 19.9 | top |  |
| 17 | Magister's Crown (16686) | 17.6 |  |  | 2.3 | 19.9 | 19.7 | 19.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ragefury Eyepatch (11735) | 18.9 |  |  |  | 18.9 | 19.2 | 18.9 | top |  |
| 19 | Outlaw's Collar (279253) | 18.2 |  |  |  | 18.2 | 19.1 | 18.2 | top |  |
| 20 | Crown of the Ogre King (18526) | 18.9 |  |  |  | 18.9 | 19.1 | 18.9 | top |  |
| 21 | Backwood Helm (18421) | 18.1 |  |  |  | 18.1 | 18.9 | 18.1 | top |  |
| 22 | The Postmaster's Band (13390) | 17.0 |  |  | 1.8 | 18.8 | 18.6 | 18.8 | top |  |
| 24 | Insightful Hood (18490) | 18.0 |  |  |  | 18.0 | 18.1 | 18.0 | top |  |
| 25 | Dreadmist Mask (16698) | 15.7 |  |  | 2.3 | 18.1 | 17.9 | 18.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Living Crown (252561) | 17.8 |  |  |  | 17.8 | 17.5 | 17.8 | top |  |
| 27 | Wildheart Cowl (16720) | 13.5 |  |  | 4.3 | 17.8 | 17.7 | 17.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Crown (16693) | 13.5 |  |  | 2.3 | 15.8 | 15.8 | 15.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Defias Enforcer's Mask (287019) | 15.2 |  |  |  | 15.2 | 14.3 | 15.2 | unvalued: set not in the sim |  |
| 53 | Beaststalker's Cap (16677) | 11.5 |  |  | 2.0 | 13.4 | 14.0 | 13.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Shadowcraft Cap (16707) | 8.3 |  |  | 2.0 | 10.2 | 10.9 | 10.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Savage Gladiator Helm (11729) | 6.8 |  |  |  | 6.8 | 7.0 | 6.8 | unvalued: set not in the sim |  |
| 157 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Star of Mystaria (12103) | 3.1 |  |  |  | 3.1 | 23.2 | 3.1 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 7.1 |  |  |  | 7.1 | 22.2 | 7.1 | top, current | yes |
| 3 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 20.0 | 0.0 | top, guide |  |
| 4 | Beads of Ogre Might (22150) | 4.7 |  |  |  | 4.7 | 19.8 | 4.7 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 2.8 |  |  |  | 2.8 | 18.5 | 2.8 | top, guide |  |
| 6 | Sentimental Locket (276740) | 3.0 |  |  |  | 3.0 | 18.2 | 3.0 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 0.0 |  |  |  | 0.0 | 15.5 | 0.0 | top |  |
| 8 | Mark of Fordring (15411) | 13.3 |  |  |  | 13.3 | 13.2 | 13.3 | top, guide |  |
| 9 | Lady Maye's Pendant (14558) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | top, guide |  |
| 10 | Tempest Talisman (18317) | 11.7 |  |  |  | 11.7 | 11.9 | 11.7 | top |  |
| 11 | Emberfury Talisman (12929) | 10.5 |  |  |  | 10.5 | 10.6 | 10.5 | top |  |
| 12 | Beads of Ogre Mojo (22149) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 13 | Jeweled Amulet of Cainwyn (1443) | 10.4 |  |  |  | 10.4 | 10.3 | 10.4 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top |  |
| 15 | Amulet of the Darkmoon (19491) | 9.6 |  |  |  | 9.6 | 10.0 | 9.6 | top, guide |  |
| 16 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 17 | Archlight Talisman (15856) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 18 | Museum Keeper's Chain (281636) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 19 | Vermilion Necklace of the Gorilla (12027, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 20 | Granite Necklace of the Gorilla (12036, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 21 | Jungle Necklace of the Gorilla (12046, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 22 | Orb of the Darkmoon (19426) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top |  |
| 23 | Conqueror's Pendant (270126) | 8.2 |  |  |  | 8.2 | 8.0 | 8.2 | top |  |
| 24 | Selenium Chain of the Gorilla (12025, suffix 948) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 25 | Quicksilver Pendant of the Gorilla (12026, suffix 948) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 26 | Obsidian Pendant of the Gorilla (12035, suffix 948) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 27 | Swamp Pendant of the Gorilla (12045, suffix 948) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 80 | Lei of Lilies (1315) | 0.1 |  |  |  | 0.1 | 0.3 | 0.1 | unvalued: unmodelled use |  |

## shoulder (38 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of The Five Thunders (227003) | 12.7 |  |  | 2.7 | 15.4 | 30.5 | 15.4 | top, guide |  |
| 2 | Truestrike Shoulders (12927) | 4.7 |  |  |  | 4.7 | 27.5 | 4.7 | top, guide |  |
| 3 | Wyrmhide Spaulders (12082) | 2.4 |  |  |  | 2.4 | 25.3 | 2.4 | top, guide |  |
| 4 | Hermit's Pauldron (275737) | 5.2 |  |  |  | 5.2 | 25.0 | 5.2 | top, guide |  |
| 5 | Soulstealer Mantle (13374) | 9.8 |  |  |  | 9.8 | 25.0 | 9.8 | top |  |
| 6 | Spaulders of The Five Thunders (227019) | 21.6 |  |  | 2.7 | 24.3 | 23.3 | 24.3 | top, current | yes |
| 7 | Death's Clutch (14503) | 11.5 |  |  |  | 11.5 | 20.8 | 11.5 | top, guide |  |
| 8 | Mantle of the Timbermaw (19050) | 20.6 |  |  |  | 20.6 | 20.5 | 20.6 | top, guide |  |
| 9 | Savage Gladiator Shoulders (277117) | 4.7 |  |  |  | 4.7 | 19.8 | 4.7 | top, guide: set not in the sim |  |
| 10 | Ironfeather Shoulders (15067) | 14.8 |  |  | 3.9 | 18.7 | 18.5 | 18.7 | top |  |
| 11 | Darkspear Shoulderguards (272958) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 12 | Shroud of the Nathrezim (18720) | 18.1 |  |  |  | 18.1 | 18.2 | 18.1 | top |  |
| 13 | Defiler's Mail Pauldrons (20203) | 15.1 |  |  | 1.7 | 16.8 | 17.0 | 16.8 | top, guide |  |
| 14 | Darkspear Pauldrons (272105) | 15.8 |  |  |  | 15.8 | 16.8 | 15.8 | top |  |
| 15 | Darkspear Epaulets (272106) | 15.8 |  |  |  | 15.8 | 16.8 | 15.8 | top, guide |  |
| 16 | Darkspear Shoulderpads (272103) | 16.7 |  |  |  | 16.7 | 16.4 | 16.7 | top |  |
| 17 | Darkspear Shoulders (272104) | 16.7 |  |  |  | 16.7 | 16.4 | 16.7 | top |  |
| 18 | Defiler's Lizardhide Shoulders (20175) | 14.6 |  |  | 1.0 | 15.6 | 15.6 | 15.6 | top |  |
| 19 | Defiler's Chain Pauldrons (20158) | 13.2 |  |  | 1.7 | 14.9 | 15.4 | 14.9 | top |  |
| 20 | Blue Dragonscale Shoulders (15049) | 11.7 |  |  | 3.6 | 15.3 | 15.1 | 15.3 | top |  |
| 21 | Magister's Mantle (16689) | 12.9 |  |  | 2.3 | 15.2 | 15.0 | 15.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Wildheart Spaulders (16718) | 10.8 |  |  | 4.3 | 15.1 | 15.0 | 15.1 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Burial Shawl (18681) | 14.9 |  |  |  | 14.9 | 14.5 | 14.9 | top |  |
| 24 | Halycon's Muzzle (13961) | 14.3 |  |  |  | 14.3 | 14.0 | 14.3 | top |  |
| 25 | Thuzadin Mantle (22412) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 26 | Spaulders of Containment (287022) | 13.6 |  |  |  | 13.6 | 12.7 | 13.6 | top |  |
| 28 | Dreadmist Mantle (16701) | 10.9 |  |  | 2.3 | 13.3 | 13.1 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Devout Mantle (16695) | 10.9 |  |  | 2.3 | 13.3 | 13.2 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Defiler's Epaulets (20176) | 12.3 |  |  | 1.0 | 13.2 | 13.2 | 13.2 | set partner |  |
| 33 | Defiler's Leather Shoulders (20194) | 11.0 |  |  | 1.7 | 12.7 | 12.9 | 12.7 | set partner |  |
| 34 | Pauldrons of Elements (16669) | 10.6 |  |  | 2.3 | 12.9 | 12.8 | 12.9 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 42 | Shadowcraft Spaulders (16708) | 6.2 |  |  | 2.0 | 8.2 | 11.9 | 8.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Mantle of The Five Thunders (227011) | 8.6 |  |  | 2.7 | 11.3 | 11.3 | 11.3 | set partner |  |
| 59 | Necropile Mantle (14633) | 8.4 |  |  | 2.5 | 10.9 | 10.8 | 10.9 | set partner |  |
| 72 | Defias Enforcer's Shoulderpads (276741) | 9.6 |  |  |  | 9.6 | 9.4 | 9.6 | unvalued: set not in the sim |  |
| 85 | Stormshroud Shoulders (15058) | 8.2 |  |  | 0.6 | 8.8 | 9.0 | 8.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Beaststalker's Mantle (16679) | 6.3 |  |  | 2.0 | 8.2 | 8.6 | 8.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 9.8 |  |  |  | 9.8 | 24.9 | 9.8 | top, current | yes |
| 2 | Howler's Furs (272414) | 5.5 |  |  |  | 5.5 | 20.6 | 5.5 | top, guide |  |
| 3 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top |  |
| 4 | Stalwart Cloak (272415) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top |  |
| 5 | Heliotrope Cloak (18496) | 12.6 |  |  |  | 12.6 | 12.8 | 12.6 | top, guide |  |
| 6 | Windserpent Scaled Cloak (284866) | 2.8 |  |  |  | 2.8 | 10.8 | 2.8 | top |  |
| 7 | Hide of the Wild (18510) | 9.9 |  |  |  | 9.9 | 9.6 | 9.9 | top |  |
| 8 | Shroud of the Exile (15421) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top |  |
| 9 | Royal Tribunal Cloak (13376) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 10 | Cloak of the Cosmos (18389) | 8.9 |  |  |  | 8.9 | 8.8 | 8.9 | top |  |
| 11 | Fel Cape (279269) | 8.8 |  |  |  | 8.8 | 8.9 | 8.8 | top |  |
| 12 | Master's Cloak of the Gorilla (10249, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 13 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 14 | Masterwork Cape of the Gorilla (10267, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 15 | Supreme Cape of the Gorilla (15437, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 16 | Deep Woodlands Cloak (19121) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 17 | Cape of the Black Baron (13340) | 8.2 |  |  |  | 8.2 | 8.4 | 8.2 | top, guide |  |
| 18 | Chromatic Cloak (18509) | 8.2 |  |  |  | 8.2 | 8.4 | 8.2 | top |  |
| 19 | Pale Moon Cloak (18734) | 3.8 |  |  |  | 3.8 | 8.2 | 3.8 | top, guide |  |
| 20 | Regal Direhorn Drape (280045) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | top |  |
| 21 | Spritecaster Cape (11623) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top |  |
| 22 | Deathguard's Cloak (20068) | 8.1 |  |  |  | 8.1 | 7.9 | 8.1 | top |  |
| 23 | Shroud of Arcane Mastery (22330) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | top |  |
| 24 | Summit Drape (275668) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 34 | Celestial Cape of the Gorilla (14313, suffix 948) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 43 | Shroud of Domination (22337) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | guide |  |
| 46 | Cloak of the Fleshborer (280062) | 6.9 |  |  |  | 6.9 | 7.0 | 6.9 | guide |  |
| 68 | Horseman's Unyielding Shroud (284100) | 5.3 |  |  |  | 5.3 | 5.0 | 5.3 | unvalued: set not in the sim |  |

## chest (35 of 2501 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robes of Dark Summons (280057) | 8.2 |  |  |  | 8.2 | 35.5 | 8.2 | top |  |
| 2 | Dawn Armor (252483) | 18.7 |  |  |  | 18.7 | 35.3 | 18.7 | top, guide |  |
| 3 | Chain of The Five Thunders (227024) | 29.5 |  |  | 2.7 | 32.2 | 31.8 | 32.2 | top, current | yes |
| 4 | Furbolg Rib Protector (280084) | 5.7 |  |  |  | 5.7 | 29.3 | 5.7 | top |  |
| 5 | Timbermaw Tunic (252484) | 27.3 |  |  |  | 27.3 | 27.3 | 27.3 | top, guide |  |
| 6 | Onyxia Scale Breastplate (15141) | 25.1 |  |  |  | 25.1 | 25.5 | 25.1 | top, guide |  |
| 7 | Vest of The Five Thunders (227004) | 21.8 |  |  | 2.7 | 24.5 | 24.2 | 24.5 | top, guide |  |
| 8 | Savage Gladiator Chain (11726) | 23.0 |  |  |  | 23.0 | 23.4 | 23.0 | top, guide: set not in the sim |  |
| 9 | Tunic of The Five Thunders (227016) | 20.0 |  |  | 2.7 | 22.7 | 22.9 | 22.7 | top |  |
| 10 | Shadowcraft Tunic (16721) | 7.4 |  |  | 2.0 | 9.4 | 22.6 | 9.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Alanna's Embrace (13314) | 22.3 |  |  |  | 22.3 | 21.7 | 22.3 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 21.9 |  |  |  | 21.9 | 22.0 | 21.9 | top |  |
| 13 | Vest of Elements (16666) | 19.6 |  |  | 2.3 | 22.0 | 21.5 | 22.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 14 | Tombstone Breastplate (13944) | 21.5 |  |  |  | 21.5 | 21.6 | 21.5 | top, guide |  |
| 15 | Ogre Forged Hauberk (18530) | 20.8 |  |  |  | 20.8 | 21.4 | 20.8 | top, guide |  |
| 16 | Cutthroat Chestguard (276739) | 6.3 |  |  |  | 6.3 | 21.3 | 6.3 | top, guide |  |
| 17 | Magister's Robes (16688) | 17.1 |  |  | 2.3 | 19.5 | 19.3 | 19.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Wildthorn Mail (12624) | 4.3 |  |  |  | 4.3 | 19.5 | 4.3 | top |  |
| 19 | Tunic of the Crescent Moon (22409) | 19.4 |  |  |  | 19.4 | 19.5 | 19.4 | top |  |
| 20 | Blue Dragonscale Breastplate (15048) | 15.5 |  |  | 3.6 | 19.2 | 19.0 | 19.2 | top |  |
| 22 | Spitfire Breastplate (20479) | 17.6 |  |  |  | 17.6 | 17.9 | 17.6 | top |  |
| 23 | Chestplate of Tranquility (18373) | 17.9 |  |  |  | 17.9 | 17.5 | 17.9 | top |  |
| 24 | The Postmaster's Tunic (13388) | 15.9 |  |  | 1.8 | 17.8 | 17.5 | 17.8 | top |  |
| 25 | Bonebrace Hauberk (14536) | 17.7 |  |  |  | 17.7 | 17.1 | 17.7 | top |  |
| 26 | Beaststalker's Tunic (16674) | 15.2 |  |  | 2.0 | 17.1 | 17.6 | 17.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Ironfeather Breastplate (15066) | 13.7 |  |  | 3.9 | 17.5 | 17.5 | 17.5 | top |  |
| 28 | Stormshroud Armor (15056) | 16.4 |  |  | 0.6 | 17.0 | 17.4 | 17.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Devout Robe (16690) | 13.5 |  |  | 2.3 | 15.8 | 15.8 | 15.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Bloodmail Hauberk (14611) | 11.4 |  |  | 3.9 | 15.3 | 15.2 | 15.3 | set partner |  |
| 50 | Wildheart Vest (16706) | 10.5 |  |  | 4.3 | 14.8 | 14.9 | 14.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Robe (16700) | 12.1 |  |  | 2.3 | 14.4 | 14.3 | 14.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Necropile Robe (14626) | 11.2 |  |  | 2.5 | 13.7 | 13.6 | 13.7 | set partner |  |
| 89 | Defias Enforcer's Chest (287020) | 12.2 |  |  |  | 12.2 | 12.5 | 12.2 | unvalued: set not in the sim |  |
| 205 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 214 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (28 of 1481 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 2.0 |  |  |  | 2.0 | 17.7 | 2.0 | top, guide |  |
| 2 | Blackmist Armguards (12966) | 2.1 |  |  |  | 2.1 | 17.4 | 2.1 | top, guide |  |
| 3 | Time-Forgotten Bindings (287041) | 0.0 |  |  |  | 0.0 | 15.4 | 0.0 | top |  |
| 4 | Wildheart Bracers (16714) | 9.9 |  |  | 4.3 | 14.2 | 14.0 | 14.2 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Bands of The Five Thunders (227017) | 11.3 |  |  | 2.7 | 14.0 | 13.7 | 14.0 | top, current | yes |
| 6 | Bindings of The Five Thunders (227001) | 10.7 |  |  | 2.7 | 13.4 | 13.1 | 13.4 | top |  |
| 7 | Bindings of Elements (16671) | 5.6 |  |  | 2.3 | 7.9 | 12.5 | 7.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 8 | Dryad's Wrist Bindings (19595) | 12.2 |  |  |  | 12.2 | 11.9 | 12.2 | top |  |
| 9 | Windtalker's Wristguards (19582) | 11.0 |  |  |  | 11.0 | 10.7 | 11.0 | top, guide |  |
| 10 | Dryad's Wrist Bindings (19596) | 10.5 |  |  |  | 10.5 | 10.2 | 10.5 | top |  |
| 11 | Forest Stalker's Bracers (19587) | 10.1 |  |  |  | 10.1 | 10.4 | 10.1 | top, guide |  |
| 12 | Spitfire Bracers (20481) | 9.7 |  |  |  | 9.7 | 9.9 | 9.7 | top |  |
| 13 | Magister's Bindings (16683) | 7.6 |  |  | 2.3 | 9.9 | 9.9 | 9.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Necropile Cuffs (14629) | 7.2 |  |  | 2.5 | 9.7 | 9.6 | 9.7 | top |  |
| 15 | Manacle Cuffs (11962) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 16 | Windtalker's Wristguards (19583) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 17 | Dreadmist Bracers (16703) | 6.9 |  |  | 2.3 | 9.2 | 9.1 | 9.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Skirmisher's Mail Bracers (252572) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top |  |
| 19 | Sublime Wristguards (18497) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top |  |
| 20 | Modest Armguards (18458) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 21 | Bracers of The Five Thunders (227009) | 6.4 |  |  | 2.7 | 9.1 | 9.1 | 9.1 | top |  |
| 22 | Forest Stalker's Bracers (19589) | 8.6 |  |  |  | 8.6 | 9.0 | 8.6 | top |  |
| 23 | Runecloth Cuffs (254123) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 26 | Adventurer's Bracers of the Gorilla (10256, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 27 | Masterwork Bracers of the Gorilla (10265, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 51 | Devout Bracers (16697) | 5.2 |  |  | 2.3 | 7.5 | 7.5 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Beaststalker's Bindings (16681) | 4.3 |  |  | 2.0 | 6.2 | 6.7 | 6.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Shadowcraft Bracers (16710) | 4.3 |  |  | 2.0 | 6.2 | 6.7 | 6.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (36 of 1747 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skyfury Gauntlets (20133) | 13.6 |  |  |  | 13.6 | 29.0 | 13.6 | top, guide |  |
| 2 | Gauntlets of The Five Thunders (227006) | 10.9 |  |  | 2.7 | 13.6 | 28.9 | 13.6 | top, current | yes |
| 3 | Voone's Vice Grips (13963) | 2.6 |  |  |  | 2.6 | 25.8 | 2.6 | top, guide |  |
| 4 | Stormshroud Gloves (21278) | 8.2 |  |  | 0.6 | 8.8 | 24.4 | 8.8 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 5 | Storm Gauntlets (12632) | 7.0 | 2.1 |  |  | 9.1 | 24.2 | 9.1 | top |  |
| 6 | Gauntlets of Elements (16672) | 6.9 |  |  | 2.3 | 9.2 | 23.1 | 9.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 7 | Fists of The Five Thunders (227022) | 19.9 |  |  | 2.7 | 22.6 | 22.5 | 22.6 | top, guide |  |
| 8 | Dreadmist Wraps (16705) | 4.1 |  |  | 2.3 | 6.4 | 21.9 | 6.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bloodmail Gauntlets (14615) | 17.3 |  |  | 3.9 | 21.2 | 21.2 | 21.2 | top, guide |  |
| 10 | Gauntlets of Accuracy (18349) | 4.3 |  |  |  | 4.3 | 20.3 | 4.3 | top |  |
| 11 | Compound Gloves (287018) | 4.3 |  |  |  | 4.3 | 19.5 | 4.3 | top |  |
| 12 | Gordok's Gauntlets (18367) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 13 | Gordok's Gloves (18368) | 15.2 |  |  |  | 15.2 | 15.6 | 15.2 | top, guide |  |
| 14 | Raider Handguards (272101) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 15 | Brightspark Gloves (18387) | 15.3 |  |  |  | 15.3 | 15.4 | 15.3 | top |  |
| 16 | Grimm's Packing Gloves (276395) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top |  |
| 17 | Raider Handwraps (272097) | 15.1 |  |  |  | 15.1 | 14.9 | 15.1 | top |  |
| 18 | Stonerender Gauntlets (17007) | 15.1 |  |  |  | 15.1 | 14.5 | 15.1 | top |  |
| 19 | Darkspinner Claws (13532) | 0.0 |  |  |  | 0.0 | 13.8 | 0.0 | top |  |
| 20 | Devilsaur Gauntlets (15063) | 13.7 |  |  |  | 13.7 | 13.6 | 13.7 | top, guide |  |
| 21 | Spitfire Gauntlets (20480) | 13.1 |  |  |  | 13.1 | 13.4 | 13.1 | top |  |
| 22 | Hands of Power (13253) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top |  |
| 23 | Raider Handwraps (272098) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top |  |
| 25 | Skirmisher's Mail Gauntlets (252586) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 26 | Timbermaw Brawlers (19049) | 12.9 |  |  |  | 12.9 | 12.9 | 12.9 | top, guide |  |
| 28 | Sandworm Skin Gloves (20716) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 29 | Raider Handguards (272102) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 30 | Slaghide Gauntlets of the Gorilla (13258, suffix 964) | 12.6 |  |  |  | 12.6 | 12.3 | 12.6 | top |  |
| 31 | Gargoyle Slashers (13957) | 12.4 |  |  |  | 12.4 | 12.4 | 12.4 | top |  |
| 43 | Magister's Gloves (16684) | 9.0 |  |  | 2.3 | 11.4 | 11.4 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Beaststalker's Gloves (16676) | 8.5 |  |  | 2.0 | 10.4 | 10.9 | 10.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grasp of The Five Thunders (227014) | 8.1 |  |  | 2.7 | 10.8 | 10.9 | 10.8 | set partner |  |
| 69 | Shadowcraft Gloves (16712) | 7.8 |  |  | 2.0 | 9.8 | 10.2 | 9.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Wildheart Gloves (16717) | 5.7 |  |  | 4.3 | 10.0 | 10.1 | 10.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Savage Gladiator Grips (11730) | 10.0 |  |  |  | 10.0 | 10.1 | 10.0 | unvalued: set not in the sim |  |
| 100 | Devout Gloves (16692) | 6.5 |  |  | 2.3 | 8.8 | 8.9 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 1603 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 12.2 |  |  | 2.7 | 14.9 | 29.9 | 14.9 | top, current | yes |
| 2 | Ban'thok Sash (11662) | 9.1 |  |  |  | 9.1 | 24.2 | 9.1 | top |  |
| 3 | Clutch of Andros (13956) | 8.4 |  |  |  | 8.4 | 23.7 | 8.4 | top, guide |  |
| 4 | Belt of the Archmage (18405) | 23.1 |  |  |  | 23.1 | 22.9 | 23.1 | top, guide |  |
| 5 | Marksman's Girdle (22232) | 6.0 |  |  |  | 6.0 | 22.0 | 6.0 | top, guide |  |
| 6 | Cord of The Five Thunders (227008) | 18.7 |  |  | 2.7 | 21.4 | 21.4 | 21.4 | top |  |
| 7 | Defiler's Mail Girdle (20195) | 15.7 |  |  | 1.7 | 17.4 | 17.6 | 17.4 | top |  |
| 8 | Defiler's Cloth Girdle (20163) | 16.3 |  |  | 1.0 | 17.3 | 17.2 | 17.3 | top |  |
| 9 | Stormseeker's Girdle (272399) | 16.9 |  |  |  | 16.9 | 16.6 | 16.9 | top |  |
| 10 | Defiler's Lizardhide Girdle (20171) | 15.7 |  |  | 1.0 | 16.7 | 16.8 | 16.7 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 14.9 |  |  | 1.7 | 16.6 | 16.4 | 16.6 | top |  |
| 12 | Defiler's Leather Girdle (20190) | 14.9 |  |  | 1.7 | 16.6 | 16.4 | 16.6 | top |  |
| 13 | Bloodmail Belt (14614) | 12.5 |  |  | 3.9 | 16.4 | 16.5 | 16.4 | top |  |
| 14 | Windseeker's Belt (272410) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | top, guide |  |
| 15 | Girdle of Insight (18504) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top, guide |  |
| 16 | Ferocity of the Timbermaw (227805) | 15.8 |  |  |  | 15.8 | 15.8 | 15.8 | top |  |
| 17 | Cord of Elements (16673) | 13.2 |  |  | 2.3 | 15.5 | 15.3 | 15.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 18 | Magister's Belt (16685) | 12.9 |  |  | 2.3 | 15.3 | 15.1 | 15.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Warpwood Binding (18393) | 14.5 |  |  |  | 14.5 | 15.1 | 14.5 | top, guide |  |
| 20 | Sash of The Five Thunders (227010) | 12.3 |  |  | 2.7 | 15.0 | 15.1 | 15.0 | top |  |
| 21 | Defiler's Cloth Girdle (20165) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 22 | Deeproar Cord (280011) | 13.6 |  |  |  | 13.6 | 13.9 | 13.6 | top |  |
| 23 | Dustfeather Sash (12589) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 26 | Wildheart Belt (16716) | 9.2 |  |  | 4.3 | 13.5 | 13.5 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Verek's Leash (22242) | 13.2 |  |  |  | 13.2 | 13.1 | 13.2 | guide |  |
| 28 | Dreadmist Belt (16702) | 10.7 |  |  | 2.3 | 13.0 | 12.9 | 13.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Might of the Timbermaw (19044) | 12.9 |  |  |  | 12.9 | 12.9 | 12.9 | guide |  |
| 30 | Devout Belt (16696) | 10.5 |  |  | 2.3 | 12.8 | 12.8 | 12.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Beaststalker's Belt (16680) | 10.3 |  |  | 2.0 | 12.2 | 12.5 | 12.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Shadowcraft Belt (16713) | 7.8 |  |  | 2.0 | 9.8 | 10.2 | 9.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (35 of 1977 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 18.1 |  |  |  | 18.1 | 34.7 | 18.1 | top |  |
| 2 | Kilt of The Five Thunders (227005) | 14.6 |  |  | 2.7 | 17.3 | 32.4 | 17.3 | top |  |
| 3 | Ironfeather Leggings (252486) | 31.0 |  |  |  | 31.0 | 30.5 | 31.0 | top, current | yes |
| 4 | Pristine Scorpid Leggings (252606) | 30.6 |  |  |  | 30.6 | 29.9 | 30.6 | top, guide |  |
| 5 | Blademaster Leggings (12963) | 12.9 |  |  |  | 12.9 | 28.2 | 12.9 | top, guide |  |
| 6 | Outrider's Lizardhide Pants (22741) | 26.3 |  |  |  | 26.3 | 26.0 | 26.3 | top |  |
| 7 | Magister's Leggings (16687) | 9.5 |  |  | 2.3 | 11.8 | 25.7 | 11.8 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Plaguehound Leggings (18736) | 8.5 |  |  |  | 8.5 | 24.7 | 8.5 | top |  |
| 9 | Outrider's Mail Leggings (22676) | 24.0 |  |  |  | 24.0 | 24.1 | 24.0 | top |  |
| 10 | Legplates of The Five Thunders (227020) | 19.9 |  |  | 2.7 | 22.6 | 22.1 | 22.6 | top, guide |  |
| 11 | Red Dragonscale Leggings (252603) | 22.0 |  |  |  | 22.0 | 21.6 | 22.0 | top |  |
| 12 | Defias Enforcer's Legguards (276746) | 5.7 |  |  |  | 5.7 | 21.6 | 5.7 | top, unvalued: set not in the sim |  |
| 13 | Bloodmail Legguards (14612) | 16.4 |  |  | 3.9 | 20.4 | 20.4 | 20.4 | top, guide |  |
| 14 | Blue Dragonscale Leggings (20295) | 16.3 |  |  | 3.6 | 19.9 | 19.6 | 19.9 | top |  |
| 15 | Outrider's Silk Leggings (22747) | 19.4 |  |  |  | 19.4 | 19.0 | 19.4 | top |  |
| 16 | Wildheart Kilt (16719) | 14.5 |  |  | 4.3 | 18.8 | 18.5 | 18.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Windscale Sarong (10842) | 3.2 |  |  |  | 3.2 | 18.7 | 3.2 | top |  |
| 18 | Dire Warbear Woolies (227804) | 2.8 |  |  |  | 2.8 | 18.5 | 2.8 | top |  |
| 19 | Leggings of Destruction (18524) | 17.9 |  |  |  | 17.9 | 18.5 | 17.9 | top |  |
| 20 | Silvermoon Leggings (18378) | 17.7 |  |  |  | 17.7 | 17.6 | 17.7 | top |  |
| 21 | Luminary Kilt (11823) | 17.5 |  |  |  | 17.5 | 17.2 | 17.5 | top |  |
| 22 | Stormshroud Pants (15057) | 16.4 |  |  | 0.6 | 17.0 | 17.4 | 17.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 23 | Devilsaur Leggings (15062) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top, guide |  |
| 25 | Beaststalker's Pants (16678) | 14.4 |  |  | 2.0 | 16.4 | 17.1 | 16.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Skyshroud Leggings (13170) | 17.0 |  |  |  | 17.0 | 16.5 | 17.0 | top |  |
| 27 | Warbear Woolies (15065) | 17.0 |  |  |  | 17.0 | 16.9 | 17.0 | top, guide |  |
| 28 | Adventurer's Legguards of the Gorilla (10262, suffix 978) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top |  |
| 31 | Kilt of Elements (16668) | 14.0 |  |  | 2.3 | 16.3 | 16.3 | 16.3 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 33 | The Postmaster's Trousers (13389) | 14.0 |  |  | 1.8 | 15.8 | 15.8 | 15.8 | set partner |  |
| 57 | Leggings of The Five Thunders (227012) | 11.1 |  |  | 2.7 | 13.8 | 13.8 | 13.8 | set partner |  |
| 61 | Necropile Leggings (14632) | 11.2 |  |  | 2.5 | 13.6 | 13.6 | 13.6 | set partner |  |
| 68 | Dreadmist Leggings (16699) | 11.0 |  |  | 2.3 | 13.3 | 13.4 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Skirt (16694) | 9.9 |  |  | 2.3 | 12.2 | 12.3 | 12.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Savage Gladiator Leggings (11728) | 10.2 |  |  |  | 10.2 | 10.5 | 10.2 | unvalued: set not in the sim |  |
| 106 | Shadowcraft Pants (16709) | 7.2 |  |  | 2.0 | 9.1 | 10.0 | 9.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1657 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 10.5 |  |  | 3.9 | 14.5 | 29.8 | 14.5 | top, current | yes |
| 2 | Kayser's Boots of Precision (22231) | 9.6 |  |  |  | 9.6 | 24.8 | 9.6 | top, guide |  |
| 3 | Greaves of Withering Despair (22240) | 8.7 |  |  |  | 8.7 | 23.9 | 8.7 | top, guide |  |
| 4 | Windreaver Greaves (13967) | 7.5 |  |  |  | 7.5 | 23.4 | 7.5 | top, guide |  |
| 5 | Treads of The Five Thunders (227023) | 15.5 |  |  | 2.7 | 18.2 | 17.9 | 18.2 | top, guide |  |
| 6 | Slippers of The Five Thunders (227007) | 15.3 |  |  | 2.7 | 18.0 | 17.8 | 18.0 | top |  |
| 7 | Dragonrider Boots (18102) | 14.1 |  |  |  | 14.1 | 13.8 | 14.1 | top |  |
| 8 | Shadowcraft Boots (16711) | 6.0 |  |  | 2.0 | 7.9 | 13.1 | 7.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Omnicast Boots (11822) | 13.1 |  |  |  | 13.1 | 12.8 | 13.1 | top |  |
| 10 | Waterspout Boots (18322) | 12.2 |  |  |  | 12.2 | 11.9 | 12.2 | top |  |
| 11 | Masterwork Boots of the Gorilla (10270, suffix 963) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | top |  |
| 12 | Triumphant Sabatons of the Gorilla (15678, suffix 963) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | top |  |
| 13 | Magister's Boots (16682) | 9.8 |  |  | 2.3 | 12.1 | 12.1 | 12.1 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | The Postmaster's Treads (13391) | 10.2 |  |  | 1.8 | 12.0 | 11.9 | 12.0 | top |  |
| 15 | Necropile Boots (14631) | 9.5 |  |  | 2.5 | 12.0 | 11.9 | 12.0 | top |  |
| 16 | Apprentice's Protective Treads (280078) | 11.3 |  |  |  | 11.3 | 11.8 | 11.3 | top |  |
| 17 | Mighty Boots of the Gorilla (10146, suffix 961) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top |  |
| 18 | Adventurer's Boots of the Gorilla (10257, suffix 961) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top |  |
| 19 | Supreme Shoes of the Gorilla (15435, suffix 961) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top |  |
| 20 | Greaves of The Five Thunders (227015) | 8.6 |  |  | 2.7 | 11.3 | 11.5 | 11.3 | top |  |
| 23 | Engraved Boots of the Gorilla (10234, suffix 960) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 24 | Grand Boots of the Gorilla (15189, suffix 960) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 26 | Impenetrable Sabatons of the Gorilla (15658, suffix 960) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 27 | Magnificent Greaves of the Gorilla (15674, suffix 960) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 34 | Boots of Elements (16670) | 8.1 |  |  | 2.3 | 10.4 | 10.7 | 10.4 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 43 | Wildheart Boots (16715) | 5.6 |  |  | 4.3 | 9.9 | 10.1 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defiler's Lizardhide Boots (20167) | 9.0 |  |  | 1.0 | 9.9 | 10.0 | 9.9 | set partner |  |
| 49 | Defiler's Chain Greaves (20154) | 7.8 |  |  | 1.7 | 9.5 | 9.9 | 9.5 | set partner |  |
| 50 | Defiler's Mail Greaves (20199) | 7.8 |  |  | 1.7 | 9.5 | 9.9 | 9.5 | set partner |  |
| 51 | Beaststalker's Boots (16675) | 7.3 |  |  | 2.0 | 9.3 | 9.9 | 9.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Scalegut Treaders (275618) | 9.7 |  |  |  | 9.7 | 9.6 | 9.7 | guide |  |
| 68 | Defiler's Cloth Boots (20159) | 8.2 |  |  | 1.0 | 9.2 | 9.0 | 9.2 | set partner |  |
| 72 | Dreadmist Sandals (16704) | 6.7 |  |  | 2.3 | 9.0 | 9.0 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Devout Sandals (16691) | 6.1 |  |  | 2.3 | 8.4 | 8.5 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Defiler's Leather Boots (20186) | 6.5 |  |  | 1.7 | 8.2 | 8.4 | 8.2 | set partner |  |
| 93 | Savage Gladiator Greaves (11731) | 8.1 |  |  |  | 8.1 | 8.3 | 8.1 | unvalued: set not in the sim |  |
| 116 | Stormcloth Boots (10039) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | unvalued: set not in the sim |  |
| 130 | Defias Enforcer's Prowlers (287021) | 5.5 |  |  |  | 5.5 | 5.2 | 5.5 | unvalued: set not in the sim |  |

## finger (30 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 10.9 |  |  |  | 10.9 | 26.3 | 10.9 | top, guide | yes |
| 2 | Channeler's Ring (272406) | 9.7 |  |  |  | 9.7 | 24.9 | 9.7 | top, current |  |
| 3 | Rune Band of Wizardry (22339) | 5.1 |  |  |  | 5.1 | 20.2 | 5.1 | top, guide |  |
| 4 | Ring of Demonic Guile (18314) | 4.5 |  |  |  | 4.5 | 20.0 | 4.5 | top, guide |  |
| 5 | Cutthroat's Signet (272408) | 4.0 |  |  |  | 4.0 | 19.7 | 4.0 | top, guide |  |
| 6 | Blackstone Ring (17713) | 3.9 |  |  |  | 3.9 | 19.1 | 3.9 | top, guide |  |
| 7 | Tarnished Elven Ring (18500) | 2.8 |  |  |  | 2.8 | 18.5 | 2.8 | top |  |
| 8 | Venomvessel Ring (280015) | 0.0 |  |  |  | 0.0 | 17.0 | 0.0 | top, guide |  |
| 9 | Signet of the Soulless Rider (284102) | 6.0 |  |  |  | 6.0 | 13.5 | 6.0 | top, unvalued: set not in the sim |  |
| 10 | Magus Ring (13283) | 5.4 |  |  |  | 5.4 | 13.1 | 5.4 | top |  |
| 11 | Don Rodrigo's Band (21563) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top |  |
| 13 | Eye of Orgrimmar (12545) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 14 | Amalgam's Band (22326) | 10.9 |  |  |  | 10.9 | 11.2 | 10.9 | top, current | yes |
| 15 | Jereman's Bauble (275738) | 10.8 |  |  |  | 10.8 | 10.6 | 10.8 | top |  |
| 16 | Band of the Damned (276073) | 10.8 |  |  |  | 10.8 | 10.6 | 10.8 | top |  |
| 17 | Seal of Rivendare (13345) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | top |  |
| 18 | Painweaver Band (13098) | 10.5 |  |  |  | 10.5 | 10.6 | 10.5 | top, guide |  |
| 19 | Maiden's Circle (13001) | 10.1 |  |  |  | 10.1 | 9.9 | 10.1 | top |  |
| 20 | Engraved Band (260219) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | top, guide |  |
| 21 | Opal Ring of the Gorilla (11980, suffix 954) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top |  |
| 22 | Prismatic Band of the Gorilla (12017, suffix 952) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 23 | Blood of the Martyr (17045) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 24 | Deep Rooted Ring (19109) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 25 | Runed Ring of Intellect (862, suffix 214) | 8.9 |  |  |  | 8.9 | 8.8 | 8.9 | top |  |
| 26 | Peridot Circle of the Gorilla (11979, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 28 | Granite Ring of the Gorilla (12005, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 29 | Jungle Ring of the Gorilla (12016, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 34 | The Postmaster's Seal (13392) | 6.5 |  |  | 1.8 | 8.3 | 8.2 | 8.3 | set partner |  |
| 112 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (61 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.2 | 13.6 |  |  | 21.7 | 21.9 | 21.7 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | top, guide |  |
| 3 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 15.2 |  |  | 15.2 | 15.2 | 15.2 | top, current | yes |
| 5 | Darkmoon Card: Maelstrom (19289) | 0.0 | 13.4 |  |  | 13.4 | 13.4 | 13.4 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 2.7 |  |  |  | 2.7 | 13.4 | 2.7 | top, guide |  |
| 7 | Adaptive Combat Assistant (272437) | 10.3 | 2.0 |  |  | 12.3 | 11.6 | 12.3 | top, guide |  |
| 8 | Hand of Justice (11815) | 2.4 | 7.8 |  |  | 10.2 | 10.1 | 10.2 | top, guide |  |
| 9 | Eye of the Beast (13968) | 8.2 |  |  |  | 8.2 | 8.4 | 8.2 | top |  |
| 10 | Weakness Analyzer (272438) | 7.0 | 1.1 |  |  | 8.1 | 7.8 | 8.1 | top, guide |  |
| 11 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 7.7 | 0.0 | top, guide: unmodelled use |  |
| 12 | Jewel of the Guard Captain (270225) | 7.2 |  |  |  | 7.2 | 7.2 | 7.2 | top, guide |  |
| 13 | Royal Seal of Eldre'Thalas (18471) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top |  |
| 14 | Behemoth Bones (280065) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | top, guide |  |
| 15 | Barov Peasant Caller (14022) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 16 | Counterattack Lodestone (18537) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 18 | Briarwood Reed (12930) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | top |  |
| 19 | Lucky Shovelnose Tuft (280060) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top, guide |  |
| 20 | Scalding Flamehoof (280074) | 4.6 |  |  |  | 4.6 | 4.7 | 4.6 | top, guide |  |
| 21 | Zarla's Snack Pouch (276744) | 4.3 |  |  |  | 4.3 | 4.1 | 4.3 | top |  |
| 22 | Vigilance Charm (18370) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | top, guide |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 25 | Flamebreak Talisman (280071) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | guide |  |
| 29 | Smokey's Lighter (13171) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | guide |  |
| 35 | Burst of Knowledge (11832) | 0.1 |  |  |  | 0.1 | 0.5 | 0.1 | guide |  |
| 37 | Mindtap Talisman (18371) | 0.1 |  |  |  | 0.1 | 0.4 | 0.1 | guide |  |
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

## mainhand (49 of 1288 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Flameslash Crescent (280056) | 19.8 |  | -13.1 |  | 6.7 | 29.5 | 6.7 | top, top two-hand, guide |  |
| 2 | The Unstoppable Force (19323) | 24.0 |  | 3.2 |  | 27.2 | 27.3 | 27.2 | top, top two-hand, guide: unmodelled chance on hit |  |
| 3 | Crystal Spiked Maul (20696) | 23.1 |  | 3.6 |  | 26.7 | 26.8 | 26.7 | top, top two-hand | yes |
| 4 | Brain Hacker (1263) | 8.2 | 16.5 |  |  | 24.7 | 24.9 | 24.7 | top, top two-hand, current |  |
| 5 | The Blackrock Slicer (13285) | 0.0 | 25.7 | -6.9 |  | 18.8 | 18.8 | 18.8 | top, top two-hand, guide |  |
| 6 | Treant's Bane (18538) | 20.6 | 8.1 | -10.2 |  | 18.6 | 18.7 | 18.6 | top, top two-hand, guide |  |
| 7 | Ironbark Staff (20220) | 57.3 |  | -40.0 |  | 17.3 | 16.4 | 17.3 | top, top two-hand |  |
| 8 | Stormcarver (250617) | 18.8 |  | -4.7 |  | 14.1 | 13.3 | 14.1 | top, top two-hand, guide |  |
| 9 | Pylon Poker (287046) | 10.7 |  | -12.4 |  | -1.7 | 13.3 | -1.7 | top, top two-hand |  |
| 10 | Brutehammer of Magic (15267, suffix 990707) | 34.2 |  | -21.2 |  | 13.1 | 12.1 | 13.1 | top, top two-hand |  |
| 11 | Seeping Willow (12969) | 0.0 | 16.6 | -4.4 |  | 12.2 | 12.2 | 12.2 | top, top two-hand, guide |  |
| 12 | Taran Icebreaker (2915) | 0.0 | 19.8 | -7.9 |  | 11.9 | 11.9 | 11.9 | top, top two-hand |  |
| 13 | Arcanite Reaper (12784) | 12.2 |  | -0.9 |  | 11.2 | 10.7 | 11.2 | top, guide |  |
| 14 | Shimmering Platinum Warhammer (15418) | 0.0 | 25.8 | -15.8 |  | 10.0 | 10.0 | 10.0 | top |  |
| 15 | Enchanted Battlehammer (12776) | 0.0 |  | -22.1 |  | -22.1 | 8.6 | -22.1 | top |  |
| 16 | Slavedriver's Cane (13372) | 12.3 |  | -5.4 |  | 6.9 | 6.3 | 6.9 | top |  |
| 17 | Hammer of Thundering Hooves (280018) | 18.4 |  | -12.5 |  | 5.9 | 5.6 | 5.9 | top, guide |  |
| 18 | Hammer of the Titans (12796) | 6.4 |  | -1.0 |  | 5.4 | 5.1 | 5.4 | top, unvalued: unmodelled chance on hit |  |
| 19 | Dreadforge Retaliator (11931) | 16.4 |  | -11.8 |  | 4.7 | 4.5 | 4.7 | top |  |
| 20 | Fierce Mauler of Magic (15266, suffix 990701) | 33.0 |  | -29.8 |  | 3.2 | 2.4 | 3.2 | top |  |
| 21 | Staff of Sorrow (280082) | 32.5 |  | -52.1 |  | -19.7 | 2.6 | -19.7 | top |  |
| 22 | Bonecrusher (18420) | 19.2 |  | -18.2 |  | 1.1 | 0.7 | 1.1 | top, guide |  |
| 23 | Colossal Great Axe of Magic (15271, suffix 990691) | 29.3 |  | -29.8 |  | -0.5 | -1.3 | -0.5 | top |  |
| 35 | Malown's Slam (13393) | 0.0 |  | -5.5 |  | -5.5 | -5.5 | -5.5 | unvalued: unmodelled chance on hit |  |
| 61 | Dark Iron Pulverizer (11608) | 0.0 |  | -20.3 |  | -20.3 | -20.3 | -20.3 | unvalued: unmodelled chance on hit |  |
| 66 | Spire of the Stoneshaper (12532) | 32.5 |  | -56.5 |  | -24.0 | -25.0 | -24.0 | unvalued: unmodelled use |  |
| 75 | Princess Theradras' Scepter (17766) | 0.0 |  | -27.7 |  | -27.7 | -27.7 | -27.7 | unvalued: unmodelled chance on hit |  |
| 78 | The Judge's Gavel (12528) | 0.0 |  | -31.6 |  | -31.6 | -31.6 | -31.6 | unvalued: unmodelled chance on hit |  |
| 80 | Ironfoe (11684) | 0.0 | 40.0 | -72.7 |  | -32.6 | -32.6 | -32.6 | top one-hand |  |
| 81 | Enchanted Azsharite Felbane Staff (10698) | 7.9 |  | -42.5 |  | -34.6 | -35.0 | -34.6 | unvalued: unmodelled use |  |
| 94 | Bleakwood Hew (12769) | 4.7 |  | -44.8 |  | -40.1 | -40.3 | -40.1 | unvalued: unmodelled chance on hit |  |
| 97 | Dark Iron Sunderer (11607) | 0.0 |  | -41.4 |  | -41.4 | -41.4 | -41.4 | unvalued: unmodelled chance on hit |  |
| 101 | Greenhammer (279261) | 2.3 |  | -64.1 |  | -61.8 | -46.2 | -61.8 | top one-hand |  |
| 111 | Axe of the Deep Woods (811) | 0.0 | 11.9 | -67.5 |  | -55.6 | -55.6 | -55.6 | top one-hand |  |
| 113 | Frostbite (19103) | 6.4 |  | -65.3 |  | -58.9 | -59.2 | -58.9 | top one-hand |  |
| 114 | Demon's Claw of Magic (15240, suffix 990634) | 27.5 |  | -86.7 |  | -59.1 | -60.0 | -59.1 | top one-hand |  |
| 115 | Iceblade Hacker (13952) | 0.0 | 75.3 | -136.2 |  | -60.9 | -60.9 | -60.9 | top one-hand |  |
| 117 | Mass of McGowan (13006) | 4.2 |  | -67.2 |  | -63.0 | -63.2 | -63.0 | top one-hand |  |
| 118 | Bagh Nakh (250618) | 3.7 |  | -67.5 |  | -63.8 | -63.4 | -63.8 | top one-hand |  |
| 119 | Darkspear Skirmisher's Bludgeon (272091) | 2.2 |  | -65.8 |  | -63.6 | -63.7 | -63.6 | top one-hand |  |
| 120 | Bloody Claws of Attack (280068) | 5.7 |  | -69.6 |  | -63.9 | -63.9 | -63.9 | top one-hand |  |
| 130 | Demonfork (12621) | 0.0 |  | -72.0 |  | -72.0 | -72.0 | -72.0 | unvalued: unmodelled chance on hit |  |
| 161 | Serenity (12781) | 0.0 |  | -86.5 |  | -86.5 | -86.5 | -86.5 | unvalued: unmodelled chance on hit |  |
| 208 | Hurd Smasher (13198) | 0.0 |  | -109.4 |  | -109.4 | -109.4 | -109.4 | unvalued: unmodelled chance on hit |  |
| 223 | Fist of the Damned (10804) | 0.0 |  | -116.0 |  | -116.0 | -116.0 | -116.0 | unvalued: unmodelled chance on hit |  |
| 229 | Fist of Stone (17733) | 0.0 |  | -118.8 |  | -118.7 | -118.7 | -118.7 | unvalued: unmodelled chance on hit |  |
| 230 | Fist of Stone (17943) | 0.0 |  | -118.7 |  | -118.7 | -118.7 | -118.7 | unvalued: unmodelled chance on hit |  |
| 255 | Enchanted Azsharite Felbane Dagger (10697) | 3.5 |  | -134.2 |  | -130.7 | -130.8 | -130.7 | unvalued: unmodelled use |  |
| 263 | Julie's Dagger (6660) | 0.0 |  | -134.9 |  | -134.9 | -134.9 | -134.9 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.2 |  |  |  | 6.2 | 21.5 | 6.2 | top, top shield |  |
| 2 | Scepter of Interminable Focus (22329) | 11.8 |  |  |  | 11.8 | 19.7 | 11.8 | top, top held |  |
| 3 | Cloud Stone (17737) | 3.6 |  |  |  | 3.6 | 15.8 | 3.6 | top, top held |  |
| 4 | Skull of Burning Shadows (13524) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top, top held |  |
| 5 | Obsidian Bauble (18316) | 13.9 |  |  |  | 13.9 | 13.8 | 13.9 | top, top held |  |
| 6 | Evergreen Shield (279262) | 11.3 |  |  |  | 11.3 | 11.4 | 11.3 | top, top shield |  |
| 7 | Therazane's Touch (19315) | 11.3 |  |  |  | 11.3 | 10.9 | 11.3 | top, top held |  |
| 8 | Rhombeard Protector (13205) | 10.9 |  |  |  | 10.9 | 10.8 | 10.9 | top, top shield |  |
| 9 | Tome of the Lost (22253) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top, top held |  |
| 10 | Vial of Vile Liquid (284228) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top, top held |  |
| 11 | Triumphant Shield of the Gorilla (15687, suffix 954) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, top shield |  |
| 12 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, top held |  |
| 13 | Master's Rod of the Gorilla (15942, suffix 954) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, top held |  |
| 14 | Eternal Rod of the Gorilla (15989, suffix 954) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, top held |  |
| 15 | Tome of Knowledge (13385) | 9.2 |  |  |  | 9.2 | 9.3 | 9.2 | top, top held |  |
| 16 | Mercurial Guard of the Gorilla (10158, suffix 952) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top, top shield |  |
| 17 | Masterwork Shield of the Gorilla (10271, suffix 952) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top, top shield |  |
| 18 | Hyperion Shield of the Gorilla (10367, suffix 952) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top, top shield |  |
| 19 | Exalted Shield of the Gorilla (14982, suffix 952) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top, top shield |  |
| 20 | Glowing Black Orb (20694) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top, top held |  |
| 21 | Spellbound Tome (18695) | 8.9 |  |  |  | 8.9 | 8.8 | 8.9 | top |  |
| 22 | Demon Guard of the Gorilla (10366, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top shield |  |
| 23 | Impenetrable Wall of the Gorilla (15667, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top shield |  |
| 25 | Heroic Guard of the Gorilla (15887, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top shield |  |
| 27 | Bonecaster's Star of the Gorilla (15986, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 28 | Astral Orb of the Gorilla (15987, suffix 951) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 56 | Book of the Dead (13353) | 7.3 |  |  |  | 7.3 | 7.4 | 7.3 | unvalued: unmodelled use |  |
| 142 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Lapidis Tankard of Tidesippe (4696) | -2.0 |  |  |  | -2.0 | -2.2 | -2.0 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of the Maelstrom (272432) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | top, current | yes |
| 2 | Totem of Rage (22395) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | top, guide |  |
| 4 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |

