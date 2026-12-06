# Shortlist: enh

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e0d958e6bed637bd41af`, in 34s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 10.1182, Crit 8.5024, SpellPenetration 0.8830, Intellect 0.4450, Strength 0.4193, SpellPower 0.3930
- below 8% hit: Hit 14.4324, Expertise 8.8510, Crit 8.1280, SpellPenetration 0.8475, Intellect 0.4532, Strength 0.4012
- above 8% hit: Expertise 10.1182, Crit 8.5024, SpellPenetration 0.8830, Intellect 0.4450, Strength 0.4193, SpellPower 0.3930

## head (33 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 8.5 |  |  |  | 8.5 | 37.0 | 8.5 | top, guide |  |
| 2 | Coif of The Five Thunders (227002) | 30.5 |  |  | 2.8 | 33.3 | 32.7 | 33.3 | top, guide |  |
| 3 | Black Dragonscale Helm (252605) | 32.1 |  |  |  | 32.1 | 31.7 | 32.1 | top, guide |  |
| 4 | Blue Dragonscale Helm (252604) | 17.8 |  |  |  | 17.8 | 32.0 | 17.8 | top, guide |  |
| 5 | Scarlet Executioner's Guise (284086) | 10.2 |  |  |  | 10.2 | 31.7 | 10.2 | top, guide |  |
| 6 | Face of The Five Thunders (227021) | 28.3 |  |  | 2.8 | 31.1 | 30.4 | 31.1 | top, current | yes |
| 7 | Spellweaver's Turban (22267) | 13.1 |  |  |  | 13.1 | 27.2 | 13.1 | top |  |
| 8 | Cap of the Scarlet Savant (12752) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 9 | Skyfury Helm (20134) | 25.8 |  |  |  | 25.8 | 25.1 | 25.8 | top, guide |  |
| 10 | Eye of Rend (12587) | 19.0 |  |  |  | 19.0 | 25.4 | 19.0 | top, guide |  |
| 11 | Chief Architect's Monocle (11839) | 10.7 |  |  |  | 10.7 | 25.4 | 10.7 | top |  |
| 12 | Braincage (12549) | 9.0 |  |  |  | 9.0 | 23.7 | 9.0 | top |  |
| 13 | Crown of The Five Thunders (227013) | 20.6 |  |  | 2.8 | 23.3 | 23.1 | 23.3 | top |  |
| 14 | Carrion Scorpid Helm (18479) | 7.1 |  |  |  | 7.1 | 21.2 | 7.1 | top |  |
| 15 | Coif of Elements (16667) | 18.0 |  |  | 2.4 | 20.4 | 20.4 | 20.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 16 | Helm of Latent Power (18807) | 20.4 |  |  |  | 20.4 | 20.0 | 20.4 | top |  |
| 17 | Magister's Crown (16686) | 17.7 |  |  | 2.4 | 20.0 | 20.1 | 20.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ragefury Eyepatch (11735) | 19.5 |  |  |  | 19.5 | 18.7 | 19.5 | top |  |
| 19 | Outlaw's Collar (279253) | 19.4 |  |  |  | 19.4 | 18.6 | 19.4 | top |  |
| 20 | Crown of the Ogre King (18526) | 19.3 |  |  |  | 19.3 | 19.0 | 19.3 | top |  |
| 21 | The Postmaster's Band (13390) | 17.1 |  |  | 1.9 | 19.0 | 19.1 | 19.0 | top |  |
| 22 | Backwood Helm (18421) | 19.1 |  |  |  | 19.1 | 18.7 | 19.1 | top |  |
| 23 | Insightful Hood (18490) | 18.4 |  |  |  | 18.4 | 18.2 | 18.4 | top |  |
| 24 | Dreadmist Mask (16698) | 15.9 |  |  | 2.4 | 18.2 | 18.3 | 18.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Wildheart Cowl (16720) | 13.6 |  |  | 4.3 | 17.9 | 18.1 | 17.9 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Living Crown (252561) | 18.0 |  |  |  | 18.0 | 17.9 | 18.0 | top |  |
| 34 | Devout Crown (16693) | 13.6 |  |  | 2.4 | 15.9 | 16.2 | 15.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defias Enforcer's Mask (287019) | 15.9 |  |  |  | 15.9 | 14.4 | 15.9 | unvalued: set not in the sim |  |
| 53 | Beaststalker's Cap (16677) | 12.2 |  |  | 1.9 | 14.1 | 14.1 | 14.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Shadowcraft Cap (16707) | 9.0 |  |  | 1.9 | 10.9 | 10.7 | 10.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Savage Gladiator Helm (11729) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | unvalued: set not in the sim |  |
| 157 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Star of Mystaria (12103) | 3.2 |  |  |  | 3.2 | 22.1 | 3.2 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 7.1 |  |  |  | 7.1 | 21.5 | 7.1 | top, current | yes |
| 3 | Beads of Ogre Might (22150) | 4.7 |  |  |  | 4.7 | 18.9 | 4.7 | top, guide |  |
| 4 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 18.8 | 0.0 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 3.2 |  |  |  | 3.2 | 17.5 | 3.2 | top, guide |  |
| 6 | Sentimental Locket (276740) | 2.9 |  |  |  | 2.9 | 17.2 | 2.9 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 0.1 |  |  |  | 0.1 | 14.6 | 0.1 | top |  |
| 8 | Mark of Fordring (15411) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top, guide |  |
| 9 | Lady Maye's Pendant (14558) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top, guide |  |
| 10 | Tempest Talisman (18317) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 11 | Emberfury Talisman (12929) | 10.9 |  |  |  | 10.9 | 10.4 | 10.9 | top |  |
| 12 | Jeweled Amulet of Cainwyn (1443) | 10.5 |  |  |  | 10.5 | 10.7 | 10.5 | top |  |
| 13 | Beads of Ogre Mojo (22149) | 10.4 |  |  |  | 10.4 | 10.3 | 10.4 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top, guide |  |
| 15 | Demon Worshipper's Necklace (287035) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | top |  |
| 16 | Archlight Talisman (15856) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 17 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top |  |
| 18 | Museum Keeper's Chain (281636) | 8.8 |  |  |  | 8.8 | 8.7 | 8.8 | top |  |
| 19 | Orb of the Darkmoon (19426) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 20 | Vermilion Necklace of the Gorilla (12027, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 21 | Granite Necklace of the Gorilla (12036, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 22 | Jungle Necklace of the Gorilla (12046, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 23 | Conqueror's Pendant (270126) | 8.3 |  |  |  | 8.3 | 8.2 | 8.3 | top |  |
| 24 | Selenium Chain of the Gorilla (12025, suffix 948) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 25 | Quicksilver Pendant of the Gorilla (12026, suffix 948) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 26 | Obsidian Pendant of the Gorilla (12035, suffix 948) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 27 | Swamp Pendant of the Gorilla (12045, suffix 948) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 80 | Lei of Lilies (1315) | 0.2 |  |  |  | 0.2 | 0.3 | 0.2 | unvalued: unmodelled use |  |

## shoulder (38 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of The Five Thunders (227003) | 12.8 |  |  | 2.8 | 15.6 | 29.8 | 15.6 | top, current | yes |
| 2 | Truestrike Shoulders (12927) | 4.7 |  |  |  | 4.7 | 26.1 | 4.7 | top, guide |  |
| 3 | Spaulders of The Five Thunders (227019) | 22.3 |  |  | 2.8 | 25.1 | 23.6 | 25.1 | top, guide |  |
| 4 | Soulstealer Mantle (13374) | 9.8 |  |  |  | 9.8 | 24.4 | 9.8 | top |  |
| 5 | Hermit's Pauldron (275737) | 5.2 |  |  |  | 5.2 | 23.9 | 5.2 | top, guide |  |
| 6 | Wyrmhide Spaulders (12082) | 2.3 |  |  |  | 2.3 | 23.9 | 2.3 | top, guide |  |
| 7 | Mantle of the Timbermaw (19050) | 21.0 |  |  |  | 21.0 | 20.4 | 21.0 | top, guide |  |
| 8 | Death's Clutch (14503) | 11.8 |  |  |  | 11.8 | 20.2 | 11.8 | top, guide |  |
| 9 | Savage Gladiator Shoulders (277117) | 4.6 |  |  |  | 4.6 | 18.8 | 4.6 | top, guide: set not in the sim |  |
| 10 | Ironfeather Shoulders (15067) | 14.9 |  |  | 3.9 | 18.8 | 18.8 | 18.8 | top |  |
| 11 | Shroud of the Nathrezim (18720) | 18.5 |  |  |  | 18.5 | 18.2 | 18.5 | top |  |
| 12 | Darkspear Shoulderguards (272958) | 18.3 |  |  |  | 18.3 | 18.3 | 18.3 | top |  |
| 13 | Defiler's Mail Pauldrons (20203) | 15.4 |  |  | 1.7 | 17.1 | 17.1 | 17.1 | top, guide |  |
| 14 | Darkspear Pauldrons (272105) | 17.1 |  |  |  | 17.1 | 16.3 | 17.1 | top |  |
| 15 | Darkspear Epaulets (272106) | 17.1 |  |  |  | 17.1 | 16.3 | 17.1 | top, guide |  |
| 16 | Darkspear Shoulderpads (272103) | 16.7 |  |  |  | 16.7 | 16.8 | 16.7 | top |  |
| 17 | Darkspear Shoulders (272104) | 16.7 |  |  |  | 16.7 | 16.8 | 16.7 | top |  |
| 18 | Defiler's Lizardhide Shoulders (20175) | 15.0 |  |  | 0.9 | 15.9 | 15.6 | 15.9 | top |  |
| 19 | Defiler's Chain Pauldrons (20158) | 13.9 |  |  | 1.7 | 15.6 | 15.5 | 15.6 | top |  |
| 20 | Blue Dragonscale Shoulders (15049) | 11.7 |  |  | 3.7 | 15.4 | 15.5 | 15.4 | top |  |
| 21 | Magister's Mantle (16689) | 12.9 |  |  | 2.4 | 15.3 | 15.4 | 15.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Wildheart Spaulders (16718) | 10.8 |  |  | 4.3 | 15.1 | 15.3 | 15.1 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Burial Shawl (18681) | 15.0 |  |  |  | 15.0 | 14.8 | 15.0 | top |  |
| 24 | Halycon's Muzzle (13961) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 25 | Spaulders of Containment (287022) | 14.3 |  |  |  | 14.3 | 12.9 | 14.3 | top |  |
| 26 | Thuzadin Mantle (22412) | 13.9 |  |  |  | 13.9 | 13.8 | 13.9 | top |  |
| 27 | Devout Mantle (16695) | 11.0 |  |  | 2.4 | 13.4 | 13.6 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Defiler's Epaulets (20176) | 12.3 |  |  | 0.9 | 13.3 | 13.4 | 13.3 | set partner |  |
| 30 | Dreadmist Mantle (16701) | 11.0 |  |  | 2.4 | 13.4 | 13.3 | 13.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Defiler's Leather Shoulders (20194) | 11.5 |  |  | 1.7 | 13.3 | 12.8 | 13.3 | set partner |  |
| 34 | Pauldrons of Elements (16669) | 10.6 |  |  | 2.4 | 13.0 | 13.0 | 13.0 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 43 | Mantle of The Five Thunders (227011) | 8.7 |  |  | 2.8 | 11.4 | 11.6 | 11.4 | set partner |  |
| 44 | Shadowcraft Spaulders (16708) | 7.0 |  |  | 1.9 | 8.9 | 11.5 | 8.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Necropile Mantle (14633) | 8.5 |  |  | 2.4 | 10.9 | 11.0 | 10.9 | set partner |  |
| 72 | Defias Enforcer's Shoulderpads (276741) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | unvalued: set not in the sim |  |
| 85 | Stormshroud Shoulders (15058) | 8.5 |  |  | 0.9 | 9.4 | 9.1 | 9.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Beaststalker's Mantle (16679) | 6.7 |  |  | 1.9 | 8.6 | 8.6 | 8.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 9.8 |  |  |  | 9.8 | 24.1 | 9.8 | top, current | yes |
| 2 | Howler's Furs (272414) | 5.4 |  |  |  | 5.4 | 19.6 | 5.4 | top, guide |  |
| 3 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 14.4 | 0.0 | top |  |
| 4 | Stalwart Cloak (272415) | 0.0 |  |  |  | 0.0 | 14.4 | 0.0 | top |  |
| 5 | Heliotrope Cloak (18496) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 6 | Windserpent Scaled Cloak (284866) | 3.2 |  |  |  | 3.2 | 10.3 | 3.2 | top |  |
| 7 | Hide of the Wild (18510) | 10.0 |  |  |  | 10.0 | 9.8 | 10.0 | top |  |
| 8 | Shroud of the Exile (15421) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 9 | Royal Tribunal Cloak (13376) | 9.1 |  |  |  | 9.1 | 9.1 | 9.1 | top |  |
| 10 | Fel Cape (279269) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top |  |
| 11 | Cloak of the Cosmos (18389) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 12 | Deep Woodlands Cloak (19121) | 8.7 |  |  |  | 8.7 | 8.6 | 8.7 | top |  |
| 13 | Cape of the Black Baron (13340) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top, guide |  |
| 14 | Master's Cloak of the Gorilla (10249, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 15 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 16 | Masterwork Cape of the Gorilla (10267, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 17 | Supreme Cape of the Gorilla (15437, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 18 | Chromatic Cloak (18509) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | top |  |
| 19 | Spritecaster Cape (11623) | 8.2 |  |  |  | 8.2 | 8.1 | 8.2 | top |  |
| 20 | Regal Direhorn Drape (280045) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | top |  |
| 21 | Deathguard's Cloak (20068) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | top |  |
| 22 | Shroud of Arcane Mastery (22330) | 8.0 |  |  |  | 8.0 | 7.9 | 8.0 | top |  |
| 23 | Pale Moon Cloak (18734) | 3.8 |  |  |  | 3.8 | 7.9 | 3.8 | top, guide |  |
| 24 | Summit Drape (275668) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 34 | Celestial Cape of the Gorilla (14313, suffix 948) | 7.8 |  |  |  | 7.8 | 7.7 | 7.8 | top |  |
| 44 | Cloak of the Fleshborer (280062) | 7.2 |  |  |  | 7.2 | 7.1 | 7.2 | guide |  |
| 45 | Shroud of Domination (22337) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | guide |  |
| 68 | Horseman's Unyielding Shroud (284100) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | unvalued: set not in the sim |  |

## chest (34 of 2501 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robes of Dark Summons (280057) | 8.3 |  |  |  | 8.3 | 33.9 | 8.3 | top |  |
| 2 | Dawn Armor (252483) | 20.2 |  |  |  | 20.2 | 33.8 | 20.2 | top, guide |  |
| 3 | Chain of The Five Thunders (227024) | 29.8 |  |  | 2.8 | 32.6 | 31.8 | 32.6 | top, current | yes |
| 4 | Timbermaw Tunic (252484) | 28.1 |  |  |  | 28.1 | 26.8 | 28.1 | top, guide |  |
| 5 | Furbolg Rib Protector (280084) | 6.3 |  |  |  | 6.3 | 27.7 | 6.3 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 25.9 |  |  |  | 25.9 | 25.4 | 25.9 | top, guide |  |
| 7 | Vest of The Five Thunders (227004) | 21.9 |  |  | 2.8 | 24.7 | 24.6 | 24.7 | top, guide |  |
| 8 | Savage Gladiator Chain (11726) | 23.9 |  |  |  | 23.9 | 22.9 | 23.9 | top, guide: set not in the sim |  |
| 9 | Tunic of The Five Thunders (227016) | 20.5 |  |  | 2.8 | 23.3 | 23.0 | 23.3 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 22.5 |  |  |  | 22.5 | 21.5 | 22.5 | top |  |
| 11 | Alanna's Embrace (13314) | 22.4 |  |  |  | 22.4 | 22.0 | 22.4 | top |  |
| 12 | Vest of Elements (16666) | 19.7 |  |  | 2.4 | 22.1 | 21.8 | 22.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 13 | Tombstone Breastplate (13944) | 22.0 |  |  |  | 22.0 | 21.1 | 22.0 | top, guide |  |
| 14 | Ogre Forged Hauberk (18530) | 21.8 |  |  |  | 21.8 | 21.0 | 21.8 | top, guide |  |
| 15 | Shadowcraft Tunic (16721) | 8.4 |  |  | 1.9 | 10.3 | 21.7 | 10.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Cutthroat Chestguard (276739) | 6.2 |  |  |  | 6.2 | 20.4 | 6.2 | top, guide |  |
| 17 | Tunic of the Crescent Moon (22409) | 19.9 |  |  |  | 19.9 | 19.5 | 19.9 | top |  |
| 18 | Magister's Robes (16688) | 17.3 |  |  | 2.4 | 19.6 | 19.8 | 19.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blue Dragonscale Breastplate (15048) | 15.6 |  |  | 3.7 | 19.3 | 19.4 | 19.3 | top |  |
| 20 | Wildthorn Mail (12624) | 4.3 |  |  |  | 4.3 | 18.6 | 4.3 | top |  |
| 21 | Spitfire Breastplate (20479) | 18.2 |  |  |  | 18.2 | 18.1 | 18.2 | top |  |
| 22 | Chestplate of Tranquility (18373) | 18.0 |  |  |  | 18.0 | 17.9 | 18.0 | top |  |
| 23 | The Postmaster's Tunic (13388) | 16.1 |  |  | 1.9 | 18.0 | 18.0 | 18.0 | top |  |
| 24 | Ironfeather Breastplate (15066) | 13.9 |  |  | 3.9 | 17.8 | 17.9 | 17.8 | top |  |
| 25 | Stormshroud Armor (15056) | 17.0 |  |  | 0.9 | 17.9 | 17.2 | 17.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Beaststalker's Tunic (16674) | 15.9 |  |  | 1.9 | 17.8 | 17.6 | 17.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Devout Robe (16690) | 13.6 |  |  | 2.4 | 15.9 | 16.2 | 15.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Wildheart Vest (16706) | 10.7 |  |  | 4.3 | 15.0 | 15.3 | 15.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Bloodmail Hauberk (14611) | 11.4 |  |  | 3.8 | 15.1 | 15.2 | 15.1 | set partner |  |
| 58 | Dreadmist Robe (16700) | 12.1 |  |  | 2.4 | 14.5 | 14.6 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Necropile Robe (14626) | 11.4 |  |  | 2.4 | 13.8 | 13.8 | 13.8 | set partner |  |
| 90 | Defias Enforcer's Chest (287020) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | unvalued: set not in the sim |  |
| 205 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 214 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 1481 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 2.3 |  |  |  | 2.3 | 16.8 | 2.3 | top, guide |  |
| 2 | Blackmist Armguards (12966) | 2.1 |  |  |  | 2.1 | 16.4 | 2.1 | top, guide |  |
| 3 | Time-Forgotten Bindings (287041) | 0.1 |  |  |  | 0.1 | 14.5 | 0.1 | top |  |
| 4 | Wildheart Bracers (16714) | 10.0 |  |  | 4.3 | 14.2 | 14.2 | 14.2 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Bands of The Five Thunders (227017) | 11.3 |  |  | 2.8 | 14.1 | 13.9 | 14.1 | top, current | yes |
| 6 | Bindings of The Five Thunders (227001) | 10.7 |  |  | 2.8 | 13.5 | 13.3 | 13.5 | top |  |
| 7 | Bindings of Elements (16671) | 5.6 |  |  | 2.4 | 8.0 | 12.4 | 8.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 8 | Dryad's Wrist Bindings (19595) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | top |  |
| 9 | Windtalker's Wristguards (19582) | 11.0 |  |  |  | 11.0 | 10.8 | 11.0 | top, guide |  |
| 10 | Forest Stalker's Bracers (19587) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | top, guide |  |
| 11 | Dryad's Wrist Bindings (19596) | 10.6 |  |  |  | 10.6 | 10.4 | 10.6 | top |  |
| 12 | Spitfire Bracers (20481) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | top |  |
| 13 | Magister's Bindings (16683) | 7.6 |  |  | 2.4 | 10.0 | 10.1 | 10.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Necropile Cuffs (14629) | 7.3 |  |  | 2.4 | 9.7 | 9.7 | 9.7 | top |  |
| 15 | Manacle Cuffs (11962) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 16 | Bracers of The Five Thunders (227009) | 6.5 |  |  | 2.8 | 9.2 | 9.4 | 9.2 | top |  |
| 17 | Dreadmist Bracers (16703) | 6.9 |  |  | 2.4 | 9.3 | 9.3 | 9.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Windtalker's Wristguards (19583) | 9.3 |  |  |  | 9.3 | 9.2 | 9.3 | top |  |
| 19 | Sublime Wristguards (18497) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 20 | Forest Stalker's Bracers (19589) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top |  |
| 21 | Modest Armguards (18458) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 22 | Skirmisher's Mail Bracers (252572) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 23 | Runecloth Cuffs (254123) | 8.8 |  |  |  | 8.8 | 8.7 | 8.8 | top |  |
| 26 | Adventurer's Bracers of the Gorilla (10256, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 49 | Devout Bracers (16697) | 5.2 |  |  | 2.4 | 7.6 | 7.7 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Beaststalker's Bindings (16681) | 4.8 |  |  | 1.9 | 6.7 | 6.5 | 6.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Shadowcraft Bracers (16710) | 4.8 |  |  | 1.9 | 6.7 | 6.5 | 6.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1747 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of The Five Thunders (227006) | 11.0 |  |  | 2.8 | 13.8 | 28.3 | 13.8 | top |  |
| 2 | Skyfury Gauntlets (20133) | 14.0 |  |  |  | 14.0 | 27.8 | 14.0 | top, guide |  |
| 3 | Devilsaur Gauntlets (15063) | 13.9 |  |  | 12.6 | 26.6 | 26.0 | 26.6 | top, current | yes |
| 4 | Voone's Vice Grips (13963) | 2.9 |  |  |  | 2.9 | 24.4 | 2.9 | top, guide |  |
| 5 | Storm Gauntlets (12632) | 7.1 | 2.6 |  |  | 9.7 | 23.8 | 9.7 | top |  |
| 6 | Stormshroud Gloves (21278) | 8.5 |  |  | 0.9 | 9.4 | 23.5 | 9.4 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 7 | Fists of The Five Thunders (227022) | 20.3 |  |  | 2.8 | 23.0 | 22.4 | 23.0 | top, guide |  |
| 8 | Gauntlets of Elements (16672) | 7.0 |  |  | 2.4 | 9.3 | 22.5 | 9.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 9 | Bloodmail Gauntlets (14615) | 17.6 |  |  | 3.8 | 21.3 | 20.9 | 21.3 | top, guide |  |
| 10 | Dreadmist Wraps (16705) | 4.1 |  |  | 2.4 | 6.5 | 21.2 | 6.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Gauntlets of Accuracy (18349) | 4.9 |  |  |  | 4.9 | 19.3 | 4.9 | top |  |
| 12 | Compound Gloves (287018) | 4.3 |  |  |  | 4.3 | 18.6 | 4.3 | top |  |
| 13 | Gordok's Gauntlets (18367) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 14 | Gordok's Gloves (18368) | 15.8 |  |  |  | 15.8 | 15.4 | 15.8 | top, guide |  |
| 15 | Raider Handguards (272101) | 15.6 |  |  |  | 15.6 | 15.6 | 15.6 | top |  |
| 16 | Brightspark Gloves (18387) | 15.6 |  |  |  | 15.6 | 15.4 | 15.6 | top |  |
| 17 | Raider Handwraps (272097) | 15.2 |  |  |  | 15.2 | 15.3 | 15.2 | top |  |
| 18 | Stonerender Gauntlets (17007) | 15.0 |  |  |  | 15.0 | 14.6 | 15.0 | top |  |
| 19 | Grimm's Packing Gloves (276395) | 0.0 |  |  |  | 0.0 | 14.4 | 0.0 | top |  |
| 20 | Spitfire Gauntlets (20480) | 13.6 |  |  |  | 13.6 | 13.5 | 13.6 | top |  |
| 21 | Timbermaw Brawlers (19049) | 13.2 |  |  |  | 13.2 | 12.7 | 13.2 | top, guide |  |
| 22 | Raider Gloves (272099) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | top |  |
| 23 | Hands of Power (13253) | 13.1 |  |  |  | 13.1 | 12.9 | 13.1 | top |  |
| 24 | Raider Handwraps (272098) | 13.0 |  |  |  | 13.0 | 13.1 | 13.0 | top |  |
| 26 | Mourning Handguards (279257) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top |  |
| 27 | Skirmisher's Mail Gauntlets (252586) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top |  |
| 28 | Sandworm Skin Gloves (20716) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 29 | Gargoyle Slashers (13957) | 12.7 |  |  |  | 12.7 | 12.1 | 12.7 | top |  |
| 40 | Magister's Gloves (16684) | 9.1 |  |  | 2.4 | 11.5 | 11.7 | 11.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Grasp of The Five Thunders (227014) | 8.2 |  |  | 2.8 | 11.0 | 11.2 | 11.0 | set partner |  |
| 56 | Beaststalker's Gloves (16676) | 9.0 |  |  | 1.9 | 10.9 | 11.0 | 10.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Wildheart Gloves (16717) | 5.8 |  |  | 4.3 | 10.1 | 10.4 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Savage Gladiator Grips (11730) | 10.3 |  |  |  | 10.3 | 10.2 | 10.3 | unvalued: set not in the sim |  |
| 71 | Shadowcraft Gloves (16712) | 8.3 |  |  | 1.9 | 10.3 | 10.1 | 10.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Gloves (16692) | 6.6 |  |  | 2.4 | 8.9 | 9.2 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 1603 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 12.2 |  |  | 2.8 | 15.0 | 29.2 | 15.0 | top, current | yes |
| 2 | Ban'thok Sash (11662) | 9.2 |  |  |  | 9.2 | 23.5 | 9.2 | top |  |
| 3 | Belt of the Archmage (18405) | 23.5 |  |  |  | 23.5 | 22.9 | 23.5 | top, guide |  |
| 4 | Clutch of Andros (13956) | 8.5 |  |  |  | 8.5 | 23.0 | 8.5 | top, guide |  |
| 5 | Cord of The Five Thunders (227008) | 19.1 |  |  | 2.8 | 21.8 | 21.4 | 21.8 | top |  |
| 6 | Marksman's Girdle (22232) | 6.7 |  |  |  | 6.7 | 20.9 | 6.7 | top, guide |  |
| 7 | Defiler's Mail Girdle (20195) | 16.1 |  |  | 1.7 | 17.8 | 17.6 | 17.8 | top |  |
| 8 | Defiler's Cloth Girdle (20163) | 16.7 |  |  | 0.9 | 17.6 | 17.1 | 17.6 | top |  |
| 9 | Defiler's Lizardhide Girdle (20171) | 16.1 |  |  | 0.9 | 17.0 | 16.8 | 17.0 | top |  |
| 10 | Stormseeker's Girdle (272399) | 17.0 |  |  |  | 17.0 | 16.9 | 17.0 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 15.1 |  |  | 1.7 | 16.8 | 16.2 | 16.8 | top |  |
| 12 | Defiler's Leather Girdle (20190) | 15.1 |  |  | 1.7 | 16.8 | 16.2 | 16.8 | top |  |
| 13 | Bloodmail Belt (14614) | 12.8 |  |  | 3.8 | 16.6 | 16.3 | 16.6 | top |  |
| 14 | Windseeker's Belt (272410) | 16.3 |  |  |  | 16.3 | 15.7 | 16.3 | top, guide |  |
| 15 | Ferocity of the Timbermaw (227805) | 16.3 |  |  |  | 16.3 | 15.6 | 16.3 | top |  |
| 16 | Girdle of Insight (18504) | 16.1 |  |  |  | 16.1 | 16.1 | 16.1 | top, guide |  |
| 17 | Cord of Elements (16673) | 13.2 |  |  | 2.4 | 15.5 | 15.5 | 15.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 18 | Magister's Belt (16685) | 13.0 |  |  | 2.4 | 15.3 | 15.4 | 15.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Warpwood Binding (18393) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top, guide |  |
| 20 | Sash of The Five Thunders (227010) | 12.5 |  |  | 2.8 | 15.3 | 15.3 | 15.3 | top |  |
| 21 | Defiler's Cloth Girdle (20165) | 14.3 |  |  |  | 14.3 | 13.8 | 14.3 | top |  |
| 22 | Deeproar Cord (280011) | 14.0 |  |  |  | 14.0 | 13.9 | 14.0 | top |  |
| 23 | Dustfeather Sash (12589) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | top |  |
| 24 | Wildheart Belt (16716) | 9.2 |  |  | 4.3 | 13.5 | 13.7 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Verek's Leash (22242) | 13.5 |  |  |  | 13.5 | 13.1 | 13.5 | guide |  |
| 28 | Might of the Timbermaw (19044) | 13.2 |  |  |  | 13.2 | 12.7 | 13.2 | guide |  |
| 29 | Dreadmist Belt (16702) | 10.7 |  |  | 2.4 | 13.1 | 13.2 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Devout Belt (16696) | 10.6 |  |  | 2.4 | 12.9 | 13.1 | 12.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Beaststalker's Belt (16680) | 10.6 |  |  | 1.9 | 12.6 | 12.5 | 12.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Shadowcraft Belt (16713) | 8.3 |  |  | 1.9 | 10.3 | 10.1 | 10.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 1977 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 19.6 |  |  |  | 19.6 | 33.2 | 19.6 | top |  |
| 2 | Kilt of The Five Thunders (227005) | 14.7 |  |  | 2.8 | 17.5 | 31.9 | 17.5 | top |  |
| 3 | Ironfeather Leggings (252486) | 31.4 |  |  |  | 31.4 | 30.6 | 31.4 | top, guide |  |
| 4 | Pristine Scorpid Leggings (252606) | 31.0 |  |  |  | 31.0 | 29.7 | 31.0 | top, guide |  |
| 5 | Devilsaur Leggings (15062) | 17.4 |  |  | 12.6 | 30.1 | 29.3 | 30.1 | top, current | yes |
| 6 | Blademaster Leggings (12963) | 13.2 |  |  |  | 13.2 | 27.0 | 13.2 | top, guide |  |
| 7 | Outrider's Lizardhide Pants (22741) | 26.6 |  |  |  | 26.6 | 26.2 | 26.6 | top |  |
| 8 | Magister's Leggings (16687) | 9.6 |  |  | 2.4 | 12.0 | 25.3 | 12.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Outrider's Mail Leggings (22676) | 24.3 |  |  |  | 24.3 | 24.1 | 24.3 | top |  |
| 10 | Plaguehound Leggings (18736) | 9.5 |  |  |  | 9.5 | 23.6 | 9.5 | top |  |
| 11 | Legplates of The Five Thunders (227020) | 19.9 |  |  | 2.8 | 22.7 | 22.4 | 22.7 | top, guide |  |
| 12 | Red Dragonscale Leggings (252603) | 22.1 |  |  |  | 22.1 | 22.1 | 22.1 | top |  |
| 13 | Bloodmail Legguards (14612) | 16.8 |  |  | 3.8 | 20.6 | 20.2 | 20.6 | top, guide |  |
| 14 | Defias Enforcer's Legguards (276746) | 6.3 |  |  |  | 6.3 | 20.5 | 6.3 | top, unvalued: set not in the sim |  |
| 15 | Blue Dragonscale Leggings (20295) | 16.4 |  |  | 3.7 | 20.0 | 19.9 | 20.0 | top |  |
| 16 | Outrider's Silk Leggings (22747) | 19.6 |  |  |  | 19.6 | 19.4 | 19.6 | top |  |
| 17 | Wildheart Kilt (16719) | 14.5 |  |  | 4.3 | 18.8 | 18.8 | 18.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Leggings of Destruction (18524) | 18.7 |  |  |  | 18.7 | 18.3 | 18.7 | top |  |
| 19 | Silvermoon Leggings (18378) | 18.0 |  |  |  | 18.0 | 17.8 | 18.0 | top |  |
| 20 | Stormshroud Pants (15057) | 17.0 |  |  | 0.9 | 17.9 | 17.2 | 17.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 21 | Windscale Sarong (10842) | 3.3 |  |  |  | 3.3 | 17.9 | 3.3 | top |  |
| 22 | Luminary Kilt (11823) | 17.6 |  |  |  | 17.6 | 17.6 | 17.6 | top |  |
| 24 | Warbear Woolies (15065) | 17.5 |  |  |  | 17.5 | 16.7 | 17.5 | top, guide |  |
| 25 | Outrider's Leather Pants (22740) | 17.4 |  |  |  | 17.4 | 16.6 | 17.4 | top |  |
| 26 | Beaststalker's Pants (16678) | 15.3 |  |  | 1.9 | 17.3 | 17.1 | 17.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Kilt of Elements (16668) | 14.1 |  |  | 2.4 | 16.5 | 16.6 | 16.5 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 33 | The Postmaster's Trousers (13389) | 14.2 |  |  | 1.9 | 16.1 | 16.2 | 16.1 | set partner |  |
| 50 | Leggings of The Five Thunders (227012) | 11.2 |  |  | 2.8 | 14.0 | 14.2 | 14.0 | set partner |  |
| 55 | Necropile Leggings (14632) | 11.3 |  |  | 2.4 | 13.7 | 13.9 | 13.7 | set partner |  |
| 66 | Dreadmist Leggings (16699) | 11.2 |  |  | 2.4 | 13.5 | 13.7 | 13.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Skirt (16694) | 10.1 |  |  | 2.4 | 12.4 | 12.7 | 12.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Savage Gladiator Leggings (11728) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | unvalued: set not in the sim |  |
| 106 | Shadowcraft Pants (16709) | 8.1 |  |  | 1.9 | 10.0 | 9.9 | 10.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1657 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 10.8 |  |  | 3.8 | 14.5 | 28.8 | 14.5 | top, guide |  |
| 2 | Kayser's Boots of Precision (22231) | 9.6 |  |  |  | 9.6 | 24.1 | 9.6 | top, guide |  |
| 3 | Greaves of Withering Despair (22240) | 8.8 |  |  |  | 8.8 | 23.1 | 8.8 | top, guide |  |
| 4 | Windreaver Greaves (13967) | 8.1 |  |  |  | 8.1 | 22.3 | 8.1 | top, guide |  |
| 5 | Treads of The Five Thunders (227023) | 15.5 |  |  | 2.8 | 18.3 | 18.2 | 18.3 | top, current | yes |
| 6 | Slippers of The Five Thunders (227007) | 15.5 |  |  | 2.8 | 18.3 | 18.2 | 18.3 | top |  |
| 7 | Dragonrider Boots (18102) | 14.2 |  |  |  | 14.2 | 14.1 | 14.2 | top |  |
| 8 | Omnicast Boots (11822) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 9 | Shadowcraft Boots (16711) | 6.7 |  |  | 1.9 | 8.6 | 12.7 | 8.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Magister's Boots (16682) | 9.9 |  |  | 2.4 | 12.3 | 12.4 | 12.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Waterspout Boots (18322) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | top |  |
| 12 | The Postmaster's Treads (13391) | 10.3 |  |  | 1.9 | 12.2 | 12.2 | 12.2 | top |  |
| 13 | Masterwork Boots of the Gorilla (10270, suffix 963) | 12.1 |  |  |  | 12.1 | 12.0 | 12.1 | top |  |
| 14 | Triumphant Sabatons of the Gorilla (15678, suffix 963) | 12.1 |  |  |  | 12.1 | 12.0 | 12.1 | top |  |
| 15 | Necropile Boots (14631) | 9.7 |  |  | 2.4 | 12.1 | 12.1 | 12.1 | top |  |
| 16 | Apprentice's Protective Treads (280078) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 17 | Greaves of The Five Thunders (227015) | 8.8 |  |  | 2.8 | 11.5 | 11.9 | 11.5 | top |  |
| 18 | Mighty Boots of the Gorilla (10146, suffix 961) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 19 | Adventurer's Boots of the Gorilla (10257, suffix 961) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 20 | Supreme Shoes of the Gorilla (15435, suffix 961) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 23 | Engraved Boots of the Gorilla (10234, suffix 960) | 11.2 |  |  |  | 11.2 | 11.1 | 11.2 | top |  |
| 24 | Grand Boots of the Gorilla (15189, suffix 960) | 11.2 |  |  |  | 11.2 | 11.1 | 11.2 | top |  |
| 26 | Impenetrable Sabatons of the Gorilla (15658, suffix 960) | 11.2 |  |  |  | 11.2 | 11.1 | 11.2 | top |  |
| 27 | Magnificent Greaves of the Gorilla (15674, suffix 960) | 11.2 |  |  |  | 11.2 | 11.1 | 11.2 | top |  |
| 30 | Boots of Elements (16670) | 8.5 |  |  | 2.4 | 10.9 | 10.8 | 10.9 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 43 | Wildheart Boots (16715) | 5.8 |  |  | 4.3 | 10.1 | 10.3 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defiler's Lizardhide Boots (20167) | 9.2 |  |  | 0.9 | 10.1 | 10.0 | 10.1 | set partner |  |
| 47 | Defiler's Chain Greaves (20154) | 8.3 |  |  | 1.7 | 10.0 | 9.9 | 10.0 | set partner |  |
| 48 | Defiler's Mail Greaves (20199) | 8.3 |  |  | 1.7 | 10.0 | 9.9 | 10.0 | set partner |  |
| 52 | Beaststalker's Boots (16675) | 8.0 |  |  | 1.9 | 9.9 | 9.7 | 9.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Scalegut Treaders (275618) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | guide |  |
| 68 | Defiler's Cloth Boots (20159) | 8.3 |  |  | 0.9 | 9.2 | 9.1 | 9.2 | set partner |  |
| 69 | Dreadmist Sandals (16704) | 6.8 |  |  | 2.4 | 9.1 | 9.2 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Sandals (16691) | 6.2 |  |  | 2.4 | 8.6 | 8.8 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Defiler's Leather Boots (20186) | 6.9 |  |  | 1.7 | 8.6 | 8.3 | 8.6 | set partner |  |
| 90 | Savage Gladiator Greaves (11731) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | unvalued: set not in the sim |  |
| 114 | Stormcloth Boots (10039) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | unvalued: set not in the sim |  |
| 134 | Defias Enforcer's Prowlers (287021) | 5.4 |  |  |  | 5.4 | 5.2 | 5.4 | unvalued: set not in the sim |  |

## finger (30 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 11.2 |  |  |  | 11.2 | 25.2 | 11.2 | top, guide |  |
| 2 | Channeler's Ring (272406) | 9.8 |  |  |  | 9.8 | 24.2 | 9.8 | top, guide |  |
| 3 | Rune Band of Wizardry (22339) | 5.1 |  |  |  | 5.1 | 19.3 | 5.1 | top, guide |  |
| 4 | Ring of Demonic Guile (18314) | 4.5 |  |  |  | 4.5 | 19.2 | 4.5 | top, guide |  |
| 5 | Cutthroat's Signet (272408) | 4.4 |  |  |  | 4.4 | 18.7 | 4.4 | top, guide |  |
| 6 | Blackstone Ring (17713) | 3.9 |  |  |  | 3.9 | 18.1 | 3.9 | top, guide |  |
| 7 | Tarnished Elven Ring (18500) | 3.2 |  |  |  | 3.2 | 17.5 | 3.2 | top |  |
| 8 | Venomvessel Ring (280015) | 0.1 |  |  |  | 0.1 | 16.1 | 0.1 | top, guide |  |
| 9 | Signet of the Soulless Rider (284102) | 6.0 |  |  |  | 6.0 | 13.0 | 6.0 | top, unvalued: set not in the sim |  |
| 10 | Don Rodrigo's Band (21563) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 12 | Magus Ring (13283) | 5.4 |  |  |  | 5.4 | 12.8 | 5.4 | top |  |
| 13 | Eye of Orgrimmar (12545) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 14 | Amalgam's Band (22326) | 11.2 |  |  |  | 11.2 | 11.0 | 11.2 | top, current | yes |
| 15 | Jereman's Bauble (275738) | 10.9 |  |  |  | 10.9 | 10.8 | 10.9 | top, current | yes |
| 16 | Band of the Damned (276073) | 10.9 |  |  |  | 10.9 | 10.8 | 10.9 | top |  |
| 17 | Painweaver Band (13098) | 10.8 |  |  |  | 10.8 | 10.4 | 10.8 | top, guide |  |
| 18 | Seal of Rivendare (13345) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 19 | Maiden's Circle (13001) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | top |  |
| 20 | Engraved Band (260219) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top, guide |  |
| 21 | Opal Ring of the Gorilla (11980, suffix 954) | 9.5 |  |  |  | 9.5 | 9.4 | 9.5 | top |  |
| 22 | Blood of the Martyr (17045) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 23 | Deep Rooted Ring (19109) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 24 | Prismatic Band of the Gorilla (12017, suffix 952) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top |  |
| 25 | Runed Ring of Intellect (862, suffix 214) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 26 | Peridot Circle of the Gorilla (11979, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 28 | Granite Ring of the Gorilla (12005, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 29 | Jungle Ring of the Gorilla (12016, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 33 | The Postmaster's Seal (13392) | 6.6 |  |  | 1.9 | 8.5 | 8.4 | 8.5 | set partner |  |
| 112 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (61 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.5 | 11.7 |  |  | 20.2 | 19.9 | 20.2 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, guide |  |
| 3 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 14.4 | 0.0 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 14.3 |  |  | 14.3 | 14.3 | 14.3 | top, current | yes |
| 5 | Rune of the Guard Captain (19120) | 2.7 |  |  |  | 2.7 | 12.7 | 2.7 | top, guide |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 12.6 |  |  | 12.6 | 12.6 | 12.6 | top, guide |  |
| 7 | Adaptive Combat Assistant (272437) | 11.1 | 0.8 |  |  | 11.9 | 10.5 | 11.9 | top, guide |  |
| 8 | Hand of Justice (11815) | 2.3 | 7.2 |  |  | 9.5 | 9.4 | 9.5 | top, guide |  |
| 9 | Eye of the Beast (13968) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | top |  |
| 10 | Barov Peasant Caller (14022) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top |  |
| 11 | Weakness Analyzer (272438) | 7.1 | 0.8 |  |  | 7.8 | 7.6 | 7.8 | top, guide |  |
| 12 | Jewel of the Guard Captain (270225) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top, guide |  |
| 13 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 7.2 | 0.0 | top, guide: unmodelled use |  |
| 14 | Royal Seal of Eldre'Thalas (18471) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | top |  |
| 15 | Behemoth Bones (280065) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top, guide |  |
| 16 | Everlook Delivery Bot (274760) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | top |  |
| 17 | Briarwood Reed (12930) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 18 | Counterattack Lodestone (18537) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | top, guide |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 20 | Scalding Flamehoof (280074) | 4.8 |  |  |  | 4.8 | 4.7 | 4.8 | top, guide |  |
| 21 | Lucky Shovelnose Tuft (280060) | 4.7 |  |  |  | 4.7 | 4.7 | 4.7 | top, guide |  |
| 22 | Zarla's Snack Pouch (276744) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top |  |
| 23 | Smokey's Lighter (13171) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | top, guide |  |
| 25 | Vigilance Charm (18370) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | guide |  |
| 27 | Flamebreak Talisman (280071) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | guide |  |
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

## mainhand (48 of 1288 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Blackrock Slicer (13285) | 0.0 | 40.1 | -7.7 |  | 32.5 | 32.5 | 32.5 | top, top two-hand, guide |  |
| 2 | Brain Hacker (1263) | 8.5 | 19.4 |  |  | 27.9 | 27.5 | 27.9 | top, top two-hand, current | yes |
| 3 | Flameslash Crescent (280056) | 20.0 |  | -14.9 |  | 5.1 | 26.1 | 5.1 | top, top two-hand, guide |  |
| 4 | The Unstoppable Force (19323) | 24.6 |  | 1.5 |  | 26.0 | 25.0 | 26.0 | top, top two-hand, guide: unmodelled chance on hit |  |
| 5 | Crystal Spiked Maul (20696) | 23.7 |  | 1.9 |  | 25.6 | 24.6 | 25.6 | top, top two-hand |  |
| 6 | Treant's Bane (18538) | 21.2 | 8.5 | -11.1 |  | 18.6 | 17.7 | 18.6 | top, top two-hand, guide |  |
| 7 | Ironbark Staff (20220) | 58.3 |  | -42.1 |  | 16.1 | 14.2 | 16.1 | top, top two-hand |  |
| 8 | Taran Icebreaker (2915) | 0.0 | 21.1 | -8.6 |  | 12.5 | 12.5 | 12.5 | top, top two-hand |  |
| 9 | Stormcarver (250617) | 18.9 |  | -6.8 |  | 12.0 | 11.3 | 12.0 | top, top two-hand, guide |  |
| 10 | Shimmering Platinum Warhammer (15418) | 0.0 | 27.6 | -16.3 |  | 11.4 | 11.4 | 11.4 | top, top two-hand |  |
| 11 | Seeping Willow (12969) | 0.0 | 17.6 | -6.3 |  | 11.2 | 11.2 | 11.2 | top, top two-hand, guide |  |
| 12 | Brutehammer of Magic (15267, suffix 990707) | 34.5 |  | -23.3 |  | 11.2 | 10.6 | 11.2 | top |  |
| 13 | Pylon Poker (287046) | 10.6 |  | -13.9 |  | -3.3 | 10.9 | -3.3 | top |  |
| 14 | Arcanite Reaper (12784) | 12.0 |  | -1.8 |  | 10.2 | 9.7 | 10.2 | top, guide |  |
| 15 | Slavedriver's Cane (13372) | 12.2 |  | -4.8 |  | 7.4 | 6.9 | 7.4 | top |  |
| 16 | Hammer of Thundering Hooves (280018) | 18.6 |  | -12.3 |  | 6.3 | 5.5 | 6.3 | top, guide |  |
| 17 | Enchanted Battlehammer (12776) | 0.0 |  | -22.8 |  | -22.8 | 6.1 | -22.8 | top |  |
| 18 | Hammer of the Titans (12796) | 6.3 |  | -1.9 |  | 4.4 | 4.1 | 4.4 | top, unvalued: unmodelled chance on hit |  |
| 19 | Dreadforge Retaliator (11931) | 16.7 |  | -13.2 |  | 3.4 | 2.7 | 3.4 | top |  |
| 20 | Fierce Mauler of Magic (15266, suffix 990701) | 33.2 |  | -30.9 |  | 2.4 | 1.8 | 2.4 | top |  |
| 22 | Bonecrusher (18420) | 19.4 |  | -19.1 |  | 0.3 | -0.5 | 0.3 | top, guide |  |
| 23 | Colossal Great Axe of Magic (15271, suffix 990691) | 29.5 |  | -30.1 |  | -0.6 | -1.1 | -0.6 | top |  |
| 36 | Malown's Slam (13393) | 0.0 |  | -6.4 |  | -6.4 | -6.4 | -6.4 | unvalued: unmodelled chance on hit |  |
| 62 | Dark Iron Pulverizer (11608) | 0.0 |  | -20.9 |  | -20.9 | -20.9 | -20.9 | unvalued: unmodelled chance on hit |  |
| 68 | Spire of the Stoneshaper (12532) | 32.7 |  | -57.1 |  | -24.4 | -25.3 | -24.4 | unvalued: unmodelled use |  |
| 75 | Princess Theradras' Scepter (17766) | 0.0 |  | -29.0 |  | -29.0 | -29.0 | -29.0 | unvalued: unmodelled chance on hit |  |
| 78 | Ironfoe (11684) | 0.0 | 40.1 | -71.9 |  | -31.7 | -31.7 | -31.7 | top one-hand |  |
| 80 | The Judge's Gavel (12528) | 0.0 |  | -32.9 |  | -32.9 | -32.9 | -32.9 | unvalued: unmodelled chance on hit |  |
| 81 | Enchanted Azsharite Felbane Staff (10698) | 7.8 |  | -42.7 |  | -35.0 | -35.3 | -35.0 | unvalued: unmodelled use |  |
| 93 | Dark Iron Sunderer (11607) | 0.0 |  | -40.1 |  | -40.1 | -40.1 | -40.1 | unvalued: unmodelled chance on hit |  |
| 96 | Bleakwood Hew (12769) | 4.6 |  | -45.3 |  | -40.7 | -40.9 | -40.7 | unvalued: unmodelled chance on hit |  |
| 102 | Greenhammer (279261) | 2.5 |  | -64.2 |  | -61.6 | -47.3 | -61.6 | top one-hand |  |
| 112 | Axe of the Deep Woods (811) | 0.0 | 12.3 | -68.0 |  | -55.7 | -55.7 | -55.7 | top one-hand |  |
| 113 | Demon's Claw of Magic (15240, suffix 990634) | 27.7 |  | -86.7 |  | -59.0 | -59.7 | -59.0 | top one-hand |  |
| 114 | Iceblade Hacker (13952) | 0.0 | 75.5 | -134.7 |  | -59.2 | -59.2 | -59.2 | top one-hand |  |
| 115 | Frostbite (19103) | 6.3 |  | -65.8 |  | -59.5 | -59.8 | -59.5 | top one-hand |  |
| 117 | Bloody Claws of Attack (280068) | 5.8 |  | -68.9 |  | -63.1 | -63.3 | -63.1 | top one-hand |  |
| 118 | Mass of McGowan (13006) | 4.2 |  | -67.5 |  | -63.3 | -63.4 | -63.3 | top one-hand |  |
| 119 | Bagh Nakh (250618) | 4.1 |  | -67.8 |  | -63.7 | -63.9 | -63.7 | top one-hand |  |
| 120 | Lightcrest Hammer (276419) | 0.0 | 18.1 | -82.0 |  | -63.9 | -63.9 | -63.9 | top one-hand |  |
| 136 | Demonfork (12621) | 0.0 |  | -72.2 |  | -72.2 | -72.2 | -72.2 | unvalued: unmodelled chance on hit |  |
| 159 | Serenity (12781) | 0.0 |  | -85.0 |  | -85.0 | -85.0 | -85.0 | unvalued: unmodelled chance on hit |  |
| 208 | Hurd Smasher (13198) | 0.0 |  | -106.7 |  | -106.7 | -106.7 | -106.7 | unvalued: unmodelled chance on hit |  |
| 223 | Fist of the Damned (10804) | 0.0 |  | -113.7 |  | -113.7 | -113.7 | -113.7 | unvalued: unmodelled chance on hit |  |
| 230 | Fist of Stone (17733) | 0.1 |  | -116.1 |  | -116.1 | -116.0 | -116.1 | unvalued: unmodelled chance on hit |  |
| 231 | Fist of Stone (17943) | 0.0 |  | -116.1 |  | -116.1 | -116.1 | -116.1 | unvalued: unmodelled chance on hit |  |
| 257 | Enchanted Azsharite Felbane Dagger (10697) | 3.5 |  | -132.3 |  | -128.8 | -128.9 | -128.8 | unvalued: unmodelled use |  |
| 263 | Julie's Dagger (6660) | 0.0 |  | -132.9 |  | -132.9 | -132.9 | -132.9 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.2 |  |  |  | 6.2 | 20.8 | 6.2 | top, top shield |  |
| 2 | Scepter of Interminable Focus (22329) | 12.1 |  |  |  | 12.1 | 19.2 | 12.1 | top, top held |  |
| 3 | Cloud Stone (17737) | 3.6 |  |  |  | 3.6 | 15.2 | 3.6 | top, top held |  |
| 4 | Skull of Burning Shadows (13524) | 0.0 |  |  |  | 0.0 | 14.4 | 0.0 | top, top held |  |
| 5 | Obsidian Bauble (18316) | 14.2 |  |  |  | 14.2 | 13.8 | 14.2 | top, top held |  |
| 6 | Evergreen Shield (279262) | 11.6 |  |  |  | 11.6 | 11.1 | 11.6 | top, top shield |  |
| 7 | Therazane's Touch (19315) | 11.4 |  |  |  | 11.4 | 11.0 | 11.4 | top, top held |  |
| 8 | Rhombeard Protector (13205) | 11.0 |  |  |  | 11.0 | 11.0 | 11.0 | top, top shield |  |
| 9 | Tome of the Lost (22253) | 10.2 |  |  |  | 10.2 | 10.0 | 10.2 | top, top held |  |
| 10 | Vial of Vile Liquid (284228) | 10.0 |  |  |  | 10.0 | 10.0 | 10.0 | top, top held |  |
| 11 | Triumphant Shield of the Gorilla (15687, suffix 954) | 9.5 |  |  |  | 9.5 | 9.4 | 9.5 | top, top shield |  |
| 12 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 9.5 |  |  |  | 9.5 | 9.4 | 9.5 | top, top held |  |
| 13 | Master's Rod of the Gorilla (15942, suffix 954) | 9.5 |  |  |  | 9.5 | 9.4 | 9.5 | top, top held |  |
| 14 | Eternal Rod of the Gorilla (15989, suffix 954) | 9.5 |  |  |  | 9.5 | 9.4 | 9.5 | top, top held |  |
| 15 | Tome of Knowledge (13385) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, top held |  |
| 16 | Glowing Black Orb (20694) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top, top held |  |
| 17 | Mercurial Guard of the Gorilla (10158, suffix 952) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top, top shield |  |
| 18 | Masterwork Shield of the Gorilla (10271, suffix 952) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top, top shield |  |
| 19 | Hyperion Shield of the Gorilla (10367, suffix 952) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top, top shield |  |
| 20 | Exalted Shield of the Gorilla (14982, suffix 952) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top, top shield |  |
| 21 | Spellbound Tome (18695) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | top |  |
| 22 | Demon Guard of the Gorilla (10366, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top shield |  |
| 23 | Impenetrable Wall of the Gorilla (15667, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top shield |  |
| 25 | Heroic Guard of the Gorilla (15887, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top shield |  |
| 27 | Bonecaster's Star of the Gorilla (15986, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 28 | Astral Orb of the Gorilla (15987, suffix 951) | 8.6 |  |  |  | 8.6 | 8.5 | 8.6 | top |  |
| 50 | Book of the Dead (13353) | 7.4 |  |  |  | 7.4 | 7.6 | 7.4 | unvalued: unmodelled use |  |
| 142 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Lapidis Tankard of Tidesippe (4696) | -2.4 |  |  |  | -2.4 | -1.9 | -2.4 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of the Maelstrom (272432) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top, current | yes |
| 2 | Totem of Rage (22395) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | top, guide |  |
| 4 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |

