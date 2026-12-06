# Shortlist: ret

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `9626a18ab64660c72561`, in 1m24s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 10.1873, Crit 7.3608, Hit 1.7132, Strength 0.4744, SpellPower 0.4116, SpellDamage 0.4116
- below 8% hit: Hit 14.0848, Expertise 10.4893, Crit 7.1702, Strength 0.4510, SpellPower 0.3943, SpellDamage 0.3943
- above 8% hit: Expertise 10.2233, Crit 7.3567, Hit 1.7978, Strength 0.4744, SpellPower 0.4131, SpellDamage 0.4131

## head (38 of 2492 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 26.7 |  |  |  | 26.7 | 50.6 | 26.8 | top, current | yes |
| 2 | Stalwart Helm (250599) | 24.8 |  |  |  | 24.8 | 48.6 | 25.0 | top, guide |  |
| 3 | Mask of the Unforgiven (13404) | 11.3 |  |  |  | 11.3 | 35.8 | 11.4 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 14.0 |  |  |  | 14.0 | 32.0 | 14.1 | top, guide |  |
| 5 | Blue Dragonscale Helm (252604) | 17.6 |  |  |  | 17.6 | 29.3 | 17.8 | top, guide |  |
| 6 | Helm of the Executioner (22411) | 10.6 |  |  |  | 10.6 | 28.7 | 10.7 | top, guide |  |
| 7 | Spellweaver's Turban (22267) | 15.3 |  |  |  | 15.3 | 27.1 | 15.4 | top, guide |  |
| 8 | Black Dragonscale Helm (252605) | 27.0 |  |  |  | 27.0 | 26.0 | 27.0 | top, guide |  |
| 9 | Eye of Rend (12587) | 19.7 |  |  |  | 19.7 | 25.2 | 19.7 | top, guide |  |
| 10 | Carrion Scorpid Helm (18479) | 9.7 |  |  |  | 9.7 | 21.7 | 9.8 | top |  |
| 11 | Chief Architect's Monocle (11839) | 9.6 |  |  |  | 9.6 | 21.6 | 9.7 | top |  |
| 12 | Braincage (12549) | 8.2 |  |  |  | 8.2 | 20.2 | 8.3 | top |  |
| 13 | Outlaw's Collar (279253) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top, guide |  |
| 14 | Blessed Plate Helm (250593) | 15.0 |  |  | 3.8 | 18.7 | 18.1 | 18.8 | top |  |
| 15 | Coif of Elements (16667) | 15.9 |  |  | 2.6 | 18.5 | 17.8 | 18.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Tattered Leather Hood (18698) | 6.3 |  |  |  | 6.3 | 18.5 | 6.4 | top |  |
| 17 | Backwood Helm (18421) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | top |  |
| 18 | Ragefury Eyepatch (11735) | 17.9 |  |  |  | 17.9 | 17.4 | 17.9 | top |  |
| 19 | Defias Enforcer's Mask (287019) | 16.9 |  |  |  | 16.9 | 16.8 | 16.9 | top, unvalued: set not in the sim |  |
| 20 | Foreman's Head Protector (22223) | 16.8 |  |  |  | 16.8 | 16.1 | 16.9 | top |  |
| 21 | Magister's Crown (16686) | 14.3 |  |  | 2.5 | 16.8 | 16.1 | 16.8 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Lightforge Helm (16727) | 14.0 |  |  | 2.5 | 16.5 | 15.9 | 16.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 23 | Crown of Tyranny (13359) | 16.2 |  |  |  | 16.2 | 15.6 | 16.2 | top |  |
| 24 | Dreadmist Mask (16698) | 13.5 |  |  | 2.5 | 16.0 | 15.4 | 16.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | The Postmaster's Band (13390) | 14.4 |  |  | 1.6 | 16.0 | 15.4 | 16.0 | top |  |
| 26 | Wildheart Cowl (16720) | 11.5 |  |  | 4.4 | 16.0 | 15.5 | 16.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Exalted Helmet of the Tiger (14979, suffix 723) | 16.0 |  |  |  | 16.0 | 15.3 | 16.0 | top |  |
| 28 | Supreme Crown of the Tiger (15439, suffix 723) | 16.0 |  |  |  | 16.0 | 15.3 | 16.0 | top |  |
| 29 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 16.0 |  |  |  | 16.0 | 15.3 | 16.0 | top |  |
| 55 | Beaststalker's Cap (16677) | 12.2 |  |  | 2.0 | 14.1 | 13.7 | 14.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Helm of Valor (16731) | 11.4 |  |  | 2.4 | 13.8 | 13.3 | 13.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Devout Crown (16693) | 10.9 |  |  | 2.5 | 13.3 | 12.9 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Shadowcraft Cap (16707) | 11.0 |  |  | 2.0 | 12.9 | 12.5 | 12.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Imperial Plate Helm (12427) | 9.2 |  |  | 3.1 | 12.3 | 11.9 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 122 | Savage Gladiator Helm (11729) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | unvalued: set not in the sim |  |
| 145 | Enchanted Thorium Helm (12620) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | guide |  |
| 189 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 190 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Star of Mystaria (12103) | 4.7 |  |  |  | 4.7 | 20.7 | 4.8 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 8.2 |  |  |  | 8.2 | 20.3 | 8.3 | top, guide |  |
| 3 | Beads of Ogre Might (22150) | 6.7 |  |  |  | 6.7 | 18.8 | 6.8 | top, guide |  |
| 4 | Horn of Ve'han (275736) | 2.6 |  |  |  | 2.6 | 18.7 | 2.7 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 5.4 |  |  |  | 5.4 | 17.6 | 5.5 | top |  |
| 6 | Sentimental Locket (276740) | 5.0 |  |  |  | 5.0 | 17.2 | 5.1 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 2.2 |  |  |  | 2.2 | 14.6 | 2.3 | top |  |
| 8 | Mark of Fordring (15411) | 12.5 |  |  |  | 12.5 | 12.1 | 12.5 | top, current | yes |
| 9 | Amulet of the Darkmoon (19491) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | top, guide |  |
| 10 | Lady Maye's Pendant (14558) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top, guide |  |
| 11 | Emberfury Talisman (12929) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top, guide |  |
| 12 | Tempest Talisman (18317) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top, guide |  |
| 13 | Orb of the Darkmoon (19426) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top |  |
| 14 | Beads of Ogre Mojo (22149) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 698) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 16 | Demon Worshipper's Necklace (287035) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 17 | Vermilion Necklace of the Tiger (12027, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 18 | Granite Necklace of the Tiger (12036, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 19 | Archlight Talisman (15856) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | top |  |
| 20 | Jeweled Amulet of Cainwyn (1443) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top |  |
| 21 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 7.7 | 8.1 | top |  |
| 22 | Jungle Necklace of the Tiger (12046, suffix 695) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top |  |
| 23 | Conqueror's Pendant (270126) | 7.8 |  |  |  | 7.8 | 7.5 | 7.8 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 27 | Marble Necklace of the Tiger (12034, suffix 693) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top |  |
| 28 | Obsidian Pendant of the Tiger (12035, suffix 693) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top |  |
| 82 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 83 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 86 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (43 of 2169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 7.7 |  |  |  | 7.7 | 26.0 | 7.8 | top, guide |  |
| 2 | Soulforge Spaulders (226969) | 22.1 |  |  | 2.5 | 24.6 | 24.3 | 24.6 | top, current | yes |
| 3 | Lightforge Spaulders (16729) | 11.3 |  |  | 2.5 | 13.8 | 24.5 | 13.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 4 | Wyrmhide Spaulders (12082) | 4.9 |  |  |  | 4.9 | 23.4 | 5.1 | top, guide |  |
| 5 | Hermit's Pauldron (275737) | 7.4 |  |  |  | 7.4 | 23.2 | 7.5 | top, guide |  |
| 6 | Soulstealer Mantle (13374) | 8.6 |  |  |  | 8.6 | 20.7 | 8.7 | top, guide |  |
| 7 | Death's Clutch (14503) | 13.0 |  |  |  | 13.0 | 19.9 | 13.0 | top, guide |  |
| 8 | Savage Gladiator Shoulders (277117) | 7.5 |  |  |  | 7.5 | 19.6 | 7.6 | top, guide: set not in the sim |  |
| 9 | Defiler's Lamellar Spaulders (20184) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top, guide |  |
| 10 | Mantle of the Timbermaw (19050) | 18.4 |  |  |  | 18.4 | 17.8 | 18.5 | top, guide |  |
| 11 | Defiler's Plate Spaulders (20212) | 15.5 |  |  | 2.3 | 17.9 | 17.2 | 17.9 | top |  |
| 12 | Darkspear Pauldrons (272105) | 17.7 |  |  |  | 17.7 | 17.2 | 17.7 | top |  |
| 13 | Darkspear Epaulets (272106) | 17.7 |  |  |  | 17.7 | 17.2 | 17.7 | top |  |
| 14 | Defiler's Mail Pauldrons (20203) | 14.9 |  |  | 2.3 | 17.2 | 16.6 | 17.2 | top |  |
| 15 | Ironfeather Shoulders (15067) | 12.4 |  |  | 4.1 | 16.5 | 16.0 | 16.6 | top |  |
| 16 | Defiler's Chain Pauldrons (20158) | 13.3 |  |  | 2.3 | 15.7 | 15.2 | 15.7 | top |  |
| 17 | Spaulders of Containment (287022) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top, guide |  |
| 18 | Darkspear Shoulderguards (272958) | 15.5 |  |  |  | 15.5 | 14.8 | 15.5 | top |  |
| 19 | Defiler's Leather Shoulders (20194) | 13.2 |  |  | 2.3 | 15.5 | 15.0 | 15.5 | top |  |
| 20 | Shroud of the Nathrezim (18720) | 15.2 |  |  |  | 15.2 | 14.7 | 15.3 | top |  |
| 21 | Defiler's Lizardhide Shoulders (20175) | 14.7 |  |  | 0.3 | 15.0 | 14.4 | 15.1 | top |  |
| 22 | Darkspear Spaulders (272108) | 14.1 |  |  |  | 14.1 | 13.6 | 14.1 | top |  |
| 23 | Darkspear Shoulderpads (272103) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 24 | Darkspear Shoulders (272104) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 25 | Earthslag Shoulders (11632) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | top |  |
| 26 | Burial Shawl (18681) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | top |  |
| 27 | Wildheart Spaulders (16718) | 8.9 |  |  | 4.4 | 13.3 | 12.9 | 13.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Shadowcraft Spaulders (16708) | 8.8 |  |  | 2.0 | 10.7 | 12.9 | 10.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Magister's Mantle (16689) | 10.4 |  |  | 2.5 | 12.9 | 12.4 | 12.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Blessed Plate Pauldrons (250586) | 8.8 |  |  | 3.8 | 12.6 | 12.2 | 12.6 | set partner |  |
| 36 | Dreadmist Mantle (16701) | 9.7 |  |  | 2.5 | 12.2 | 11.8 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Spaulders of Valor (16733) | 9.2 |  |  | 2.4 | 11.5 | 11.1 | 11.5 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Defiler's Epaulets (20176) | 10.9 |  |  | 0.3 | 11.2 | 10.8 | 11.3 | set partner |  |
| 66 | Devout Mantle (16695) | 8.4 |  |  | 2.5 | 10.8 | 10.5 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Soulforge Pauldrons (226987) | 8.1 |  |  | 2.5 | 10.6 | 10.3 | 10.6 | set partner |  |
| 72 | Pauldrons of Elements (16669) | 7.9 |  |  | 2.6 | 10.5 | 10.1 | 10.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Necropile Mantle (14633) | 7.8 |  |  | 2.2 | 10.0 | 9.7 | 10.1 | set partner |  |
| 87 | Soulforge Epaulets (226979) | 7.4 |  |  | 2.5 | 9.9 | 9.6 | 9.9 | set partner |  |
| 91 | Defias Enforcer's Shoulderpads (276741) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | unvalued: set not in the sim |  |
| 108 | Imperial Plate Shoulders (12428) | 6.1 |  |  | 3.1 | 9.2 | 8.9 | 9.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 114 | Beaststalker's Mantle (16679) | 6.9 |  |  | 2.0 | 8.9 | 8.6 | 8.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Stormshroud Shoulders (15058) | 7.8 |  |  | 1.0 | 8.8 | 8.6 | 8.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 199 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 10.8 |  |  |  | 10.8 | 22.8 | 10.9 | top, current | yes |
| 2 | Howler's Furs (272414) | 7.5 |  |  |  | 7.5 | 19.6 | 7.6 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 2.2 |  |  |  | 2.2 | 14.6 | 2.3 | top, guide |  |
| 4 | Cloak of Flames (3475) | 1.7 |  |  |  | 1.7 | 14.1 | 1.8 | top |  |
| 5 | Windserpent Scaled Cloak (284866) | 4.5 |  |  |  | 4.5 | 10.6 | 4.6 | top, guide |  |
| 6 | Heliotrope Cloak (18496) | 10.5 |  |  |  | 10.5 | 10.2 | 10.5 | top, guide |  |
| 7 | Cape of the Black Baron (13340) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, guide |  |
| 8 | Hide of the Wild (18510) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top |  |
| 9 | Deathguard's Cloak (20068) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 10 | Regal Direhorn Drape (280045) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, guide |  |
| 11 | Pale Moon Cloak (18734) | 5.2 |  |  |  | 5.2 | 8.7 | 5.3 | top, guide |  |
| 12 | Fel Cape (279269) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top, guide |  |
| 13 | Master's Cloak of the Tiger (10249, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 14 | Adventurer's Cape of the Tiger (10258, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 15 | Masterwork Cape of the Tiger (10267, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 16 | Supreme Cape of the Tiger (15437, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 17 | Shroud of Domination (22337) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | top, guide |  |
| 18 | Shroud of the Exile (15421) | 8.3 |  |  |  | 8.3 | 8.0 | 8.4 | top |  |
| 19 | Deep Woodlands Cloak (19121) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 20 | Blackveil Cape (11626) | 8.0 |  |  |  | 8.0 | 7.7 | 8.0 | top |  |
| 21 | Spritecaster Cape (11623) | 7.8 |  |  |  | 7.8 | 7.5 | 7.9 | top |  |
| 22 | Chromatic Cloak (18509) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | top, guide |  |
| 23 | Councillor's Cloak of the Tiger (10098, suffix 693) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top |  |
| 29 | Elegant Cloak of the Tiger (10212, suffix 693) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top |  |
| 32 | Celestial Cape of the Tiger (14313, suffix 693) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top |  |
| 54 | Shifting Cloak (18511) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | guide |  |
| 62 | Horseman's Unyielding Shroud (284100) | 5.8 |  |  |  | 5.8 | 5.5 | 5.8 | unvalued: set not in the sim |  |
| 67 | Dark Phantom Cape (13122) | 5.5 |  |  |  | 5.5 | 5.3 | 5.5 | guide |  |

## chest (40 of 3226 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 22.7 |  |  |  | 22.7 | 34.4 | 22.7 | top, current | yes |
| 2 | Robes of Dark Summons (280057) | 12.3 |  |  |  | 12.3 | 34.1 | 12.4 | top, guide |  |
| 3 | Timbermaw Tunic (252484) | 29.6 |  |  |  | 29.6 | 28.5 | 29.6 | top, guide |  |
| 4 | Furbolg Rib Protector (280084) | 10.5 |  |  |  | 10.5 | 28.8 | 10.6 | top, guide |  |
| 5 | Onyxia Scale Breastplate (15141) | 24.9 |  |  |  | 24.9 | 24.0 | 24.9 | top |  |
| 6 | Savage Gladiator Chain (11726) | 24.5 |  |  |  | 24.5 | 23.6 | 24.5 | top, guide: set not in the sim |  |
| 7 | Shadowcraft Tunic (16721) | 11.4 |  |  | 2.0 | 13.4 | 23.0 | 13.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Burnished Pridescales (280073) | 9.9 |  |  |  | 9.9 | 21.9 | 10.0 | top, guide |  |
| 9 | Breastplate of Bloodthirst (12757) | 21.6 |  |  |  | 21.6 | 20.9 | 21.6 | top |  |
| 10 | Ogre Forged Hauberk (18530) | 21.5 |  |  |  | 21.5 | 20.8 | 21.5 | top, guide |  |
| 11 | Tombstone Breastplate (13944) | 20.9 |  |  |  | 20.9 | 20.2 | 20.9 | top, guide |  |
| 12 | Cutthroat Chestguard (276739) | 8.8 |  |  |  | 8.8 | 20.8 | 8.9 | top |  |
| 13 | Scales of the Devourer (282027) | 19.5 |  |  |  | 19.5 | 18.7 | 19.6 | top, guide |  |
| 14 | Vest of Elements (16666) | 16.5 |  |  | 2.6 | 19.1 | 18.4 | 19.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Blessed Plate Chest (250594) | 15.1 |  |  | 3.8 | 18.9 | 18.2 | 18.9 | top |  |
| 16 | Wildthorn Mail (12624) | 6.4 |  |  |  | 6.4 | 18.6 | 6.5 | top |  |
| 17 | Beaststalker's Tunic (16674) | 16.2 |  |  | 2.0 | 18.2 | 17.5 | 18.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Lightforge Breastplate (16726) | 15.6 |  |  | 2.5 | 18.1 | 17.5 | 18.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 19 | Plate of the Shaman King (13168) | 18.0 |  |  |  | 18.0 | 17.2 | 18.1 | top, guide |  |
| 20 | Tunic of the Crescent Moon (22409) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 21 | Alanna's Embrace (13314) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | top |  |
| 22 | Spitfire Breastplate (20479) | 17.1 |  |  |  | 17.1 | 16.4 | 17.1 | top |  |
| 23 | Energized Chestplate (18312) | 16.8 |  |  |  | 16.8 | 16.1 | 16.9 | top |  |
| 24 | Breastplate of the Chosen (13090) | 16.7 |  |  |  | 16.7 | 16.0 | 16.7 | top |  |
| 25 | Spiderfang Carapace (11633) | 16.6 |  |  |  | 16.6 | 15.8 | 16.6 | top |  |
| 26 | Ironfeather Breastplate (15066) | 12.4 |  |  | 4.1 | 16.5 | 16.0 | 16.6 | top |  |
| 27 | Magister's Robes (16688) | 14.0 |  |  | 2.5 | 16.5 | 15.9 | 16.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | The Postmaster's Tunic (13388) | 14.2 |  |  | 1.6 | 15.8 | 15.2 | 15.8 | set partner |  |
| 43 | Stormshroud Armor (15056) | 14.7 |  |  | 1.0 | 15.7 | 15.4 | 15.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 54 | Defias Enforcer's Chest (287020) | 15.1 |  |  |  | 15.1 | 14.5 | 15.1 | unvalued: set not in the sim |  |
| 65 | Breastplate of Valor (16730) | 11.7 |  |  | 2.4 | 14.1 | 13.6 | 14.1 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Bloodmail Hauberk (14611) | 10.5 |  |  | 3.2 | 13.7 | 13.2 | 13.7 | set partner |  |
| 83 | Devout Robe (16690) | 10.9 |  |  | 2.5 | 13.3 | 12.9 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Necropile Robe (14626) | 10.8 |  |  | 2.2 | 13.0 | 12.5 | 13.0 | set partner |  |
| 94 | Wildheart Vest (16706) | 8.4 |  |  | 4.4 | 12.8 | 12.5 | 12.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Imperial Plate Chest (12422) | 9.2 |  |  | 3.1 | 12.3 | 11.9 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 146 | Dreadmist Robe (16700) | 7.8 |  |  | 2.5 | 10.2 | 9.9 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Enchanted Thorium Breastplate (12618) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | guide |  |
| 256 | Dragonscale Breastplate (8367) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 265 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (37 of 1940 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 9.1 |  |  |  | 9.1 | 21.3 | 9.2 | top, guide |  |
| 2 | Slashclaw Bracers (13211) | 4.6 |  |  |  | 4.6 | 16.8 | 4.6 | top, guide |  |
| 3 | Blackmist Armguards (12966) | 4.6 |  |  |  | 4.6 | 16.8 | 4.7 | top, guide |  |
| 4 | Spike Crested Bracers (280061) | 5.9 |  |  |  | 5.9 | 16.8 | 6.0 | top, guide |  |
| 5 | Gargantuan Wristguards (280010) | 5.7 |  |  |  | 5.7 | 15.4 | 5.8 | top, guide |  |
| 6 | Time-Forgotten Bindings (287041) | 2.2 |  |  |  | 2.2 | 14.6 | 2.3 | top |  |
| 7 | Soulforge Bracers (226970) | 11.2 |  |  | 2.5 | 13.6 | 13.1 | 13.7 | top, current | yes |
| 8 | Wildheart Bracers (16714) | 8.3 |  |  | 4.4 | 12.7 | 12.4 | 12.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Forest Stalker's Bracers (19587) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | top, guide |  |
| 10 | Berserker Bracers (19578) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top, guide |  |
| 11 | Dryad's Wrist Bindings (19595) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 12 | Bindings of Elements (16671) | 5.3 |  |  | 2.6 | 7.9 | 11.4 | 8.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Vambraces of the Sadist (13400) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | top, guide |  |
| 14 | Berserker Bracers (19580) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | top |  |
| 15 | Blessed Plate Bracers (250590) | 7.1 |  |  | 3.8 | 10.9 | 10.5 | 10.9 | top |  |
| 16 | Forest Stalker's Bracers (19589) | 10.8 |  |  |  | 10.8 | 10.4 | 10.8 | top |  |
| 17 | Lightforge Bracers (16722) | 8.2 |  |  | 2.5 | 10.7 | 10.3 | 10.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 18 | Dryad's Wrist Bindings (19596) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | top |  |
| 19 | Windtalker's Wristguards (19582) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | top |  |
| 20 | Spitfire Bracers (20481) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 21 | Blackmaw Bindings (287030) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top |  |
| 22 | Windtalker's Wristguards (19583) | 8.9 |  |  |  | 8.9 | 8.4 | 8.9 | top |  |
| 23 | Bracers of the Eclipse (18375) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top |  |
| 24 | Necropile Cuffs (14629) | 6.4 |  |  | 2.2 | 8.6 | 8.3 | 8.6 | top |  |
| 25 | Mardenholde Armbands (278570) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 28 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 35 | Dreadmist Bracers (16703) | 5.9 |  |  | 2.5 | 8.3 | 8.1 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Gordok Bracers of Power (18533) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | guide |  |
| 41 | Soulforge Bindings (226977) | 5.6 |  |  | 2.5 | 8.1 | 7.8 | 8.1 | set partner |  |
| 42 | Soulforge Wristguards (226985) | 5.6 |  |  | 2.5 | 8.1 | 7.8 | 8.1 | set partner |  |
| 47 | Beaststalker's Bindings (16681) | 5.8 |  |  | 2.0 | 7.8 | 7.6 | 7.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Shadowcraft Bracers (16710) | 5.8 |  |  | 2.0 | 7.8 | 7.6 | 7.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Bracers (12425) | 4.6 |  |  | 3.1 | 7.7 | 7.5 | 7.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Black Steel Bindings (22205) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | guide |  |
| 74 | Bracers of Valor (16735) | 5.0 |  |  | 2.4 | 7.3 | 7.1 | 7.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Magister's Bindings (16683) | 4.6 |  |  | 2.5 | 7.1 | 6.8 | 7.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Bracers (16697) | 4.4 |  |  | 2.5 | 6.9 | 6.7 | 6.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 2296 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 9.4 | 4.4 |  |  | 13.8 | 25.9 | 13.9 | top, guide |  |
| 2 | Voone's Vice Grips (13963) | 6.4 |  |  |  | 6.4 | 24.9 | 6.6 | top, guide |  |
| 3 | Stormshroud Gloves (21278) | 9.1 |  |  | 1.0 | 10.1 | 22.3 | 10.2 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 4 | Soulforge Gauntlets (226975) | 18.8 |  |  | 2.5 | 21.3 | 20.6 | 21.3 | top, current | yes |
| 5 | Gauntlets of Elements (16672) | 7.3 |  |  | 2.6 | 9.9 | 20.7 | 10.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Dreadmist Wraps (16705) | 5.0 |  |  | 2.5 | 7.5 | 19.7 | 7.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Gauntlets of Accuracy (18349) | 7.2 |  |  |  | 7.2 | 19.4 | 7.3 | top |  |
| 8 | Bloodmail Gauntlets (14615) | 16.1 |  |  | 3.2 | 19.3 | 18.7 | 19.3 | top, guide |  |
| 9 | Compound Gloves (287018) | 6.8 |  |  |  | 6.8 | 19.0 | 6.9 | top |  |
| 10 | Heartflame Gauntlets (280028) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top, guide |  |
| 11 | Raider Gauntlets (272095) | 17.4 |  |  |  | 17.4 | 16.6 | 17.4 | top |  |
| 12 | Death Grips (18722) | 11.3 |  |  |  | 11.3 | 17.0 | 11.3 | top, guide |  |
| 13 | Stonerender Gauntlets (17007) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top |  |
| 14 | Raider Gloves (272099) | 15.7 |  |  |  | 15.7 | 15.1 | 15.7 | top |  |
| 15 | Timbermaw Brawlers (19049) | 15.4 |  |  |  | 15.4 | 14.8 | 15.4 | top |  |
| 16 | Gordok's Gauntlets (18367) | 15.4 |  |  |  | 15.4 | 14.9 | 15.4 | top, guide |  |
| 17 | Raider Gauntlets (272096) | 15.0 |  |  |  | 15.0 | 14.4 | 15.0 | top |  |
| 18 | Devilsaur Gauntlets (15063) | 13.2 |  |  | 1.7 | 14.9 | 14.5 | 14.9 | top, guide |  |
| 19 | Grimm's Packing Gloves (276395) | 2.5 |  |  |  | 2.5 | 14.8 | 2.6 | top |  |
| 20 | Clutchmother's Guards (286618) | 2.2 |  |  |  | 2.2 | 14.6 | 2.3 | top |  |
| 21 | Gordok's Gloves (18368) | 14.2 |  |  |  | 14.2 | 13.7 | 14.2 | top |  |
| 22 | Raider Handguards (272101) | 13.7 |  |  |  | 13.7 | 13.1 | 13.8 | top |  |
| 23 | Raider Gloves (272100) | 13.7 |  |  |  | 13.7 | 13.1 | 13.6 | top |  |
| 24 | Reiver Claws (13162) | 13.1 |  |  |  | 13.1 | 12.7 | 13.1 | top |  |
| 26 | Sandworm Skin Gloves (20716) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 27 | Mourning Handguards (279257) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 28 | Brightspark Gloves (18387) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top |  |
| 29 | Spitfire Gauntlets (20480) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | top |  |
| 30 | Gargoyle Slashers (13957) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | top |  |
| 33 | Gordok's Handguards (18366) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | guide |  |
| 38 | Gauntlets of Valor (16737) | 9.5 |  |  | 2.4 | 11.9 | 11.5 | 11.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Shadowcraft Gloves (16712) | 9.8 |  |  | 2.0 | 11.8 | 11.4 | 11.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Soulforge Handguards (226990) | 8.9 |  |  | 2.5 | 11.4 | 11.0 | 11.5 | set partner |  |
| 52 | Officer's Gloves (250551) | 11.3 |  |  |  | 11.3 | 10.8 | 11.3 | guide |  |
| 54 | Lightforge Gauntlets (16724) | 8.5 |  |  | 2.5 | 11.0 | 10.6 | 11.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 64 | Beaststalker's Gloves (16676) | 8.7 |  |  | 2.0 | 10.6 | 10.3 | 10.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Heavy Thorium Gauntlets (279264) | 10.5 |  |  |  | 10.5 | 10.0 | 10.5 | guide |  |
| 75 | Gloves of the Dawn (19057) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | guide |  |
| 83 | Magister's Gloves (16684) | 7.6 |  |  | 2.5 | 10.0 | 9.7 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Savage Gladiator Grips (11730) | 10.0 |  |  |  | 10.0 | 9.5 | 10.0 | unvalued: set not in the sim |  |
| 85 | Blessed Plate Gauntlet (250588) | 6.2 |  |  | 3.8 | 9.9 | 9.7 | 10.0 | set partner |  |
| 99 | Soulforge Fists (226982) | 7.1 |  |  | 2.5 | 9.6 | 9.3 | 9.6 | set partner |  |
| 107 | Imperial Plate Gauntlets (250589) | 6.1 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 114 | Wildheart Gloves (16717) | 4.5 |  |  | 4.4 | 8.9 | 8.7 | 8.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Devout Gloves (16692) | 5.5 |  |  | 2.5 | 8.0 | 7.7 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 2136 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Belt (226971) | 13.6 |  |  | 2.5 | 16.1 | 27.9 | 16.2 | top, guide |  |
| 2 | Ban'thok Sash (11662) | 10.2 |  |  |  | 10.2 | 22.2 | 10.3 | top |  |
| 3 | Lightforge Belt (16723) | 13.5 |  |  | 2.5 | 16.0 | 21.6 | 16.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 4 | Marksman's Girdle (22232) | 9.4 |  |  |  | 9.4 | 21.6 | 9.5 | top, guide |  |
| 5 | Brigam Girdle (13142) | 9.0 |  |  |  | 9.0 | 21.0 | 9.1 | top, guide |  |
| 6 | Belt of the Archmage (18405) | 21.0 |  |  |  | 21.0 | 20.2 | 21.0 | top, guide | yes |
| 7 | Clutch of Andros (13956) | 8.0 |  |  |  | 8.0 | 20.1 | 8.1 | top |  |
| 8 | Vindicator's Belt (272404) | 18.4 |  |  |  | 18.4 | 17.5 | 18.4 | top, current |  |
| 9 | Defiler's Plate Girdle (20204) | 15.8 |  |  | 2.3 | 18.1 | 17.5 | 18.1 | top |  |
| 10 | Defiler's Lamellar Girdle (20177) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 14.5 |  |  | 2.3 | 16.8 | 16.2 | 16.8 | top |  |
| 12 | Defiler's Leather Girdle (20190) | 14.3 |  |  | 2.3 | 16.7 | 16.1 | 16.7 | top |  |
| 13 | Bloodmail Belt (14614) | 13.3 |  |  | 3.2 | 16.6 | 16.0 | 16.6 | top |  |
| 14 | Defiler's Cloth Girdle (20163) | 15.3 |  |  | 0.3 | 15.6 | 15.0 | 15.6 | top |  |
| 15 | Might of the Timbermaw (19044) | 15.4 |  |  |  | 15.4 | 14.8 | 15.4 | top, guide |  |
| 16 | Defiler's Mail Girdle (20195) | 13.1 |  |  | 2.3 | 15.4 | 14.9 | 15.4 | top |  |
| 17 | Defiler's Lamellar Girdle (20179) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 18 | Blessed Plate Belt (250592) | 11.0 |  |  | 3.8 | 14.8 | 14.3 | 14.8 | top |  |
| 19 | Warpwood Binding (18393) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 20 | Omokk's Girth Restrainer (13959) | 14.3 |  |  |  | 14.3 | 13.8 | 14.3 | top, guide |  |
| 21 | Girdle of Insight (18504) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 22 | Verek's Leash (22242) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 23 | Den Champion's Binding (287032) | 13.4 |  |  |  | 13.4 | 12.7 | 13.4 | top, guide |  |
| 24 | Defiler's Lizardhide Girdle (20171) | 12.9 |  |  | 0.3 | 13.3 | 12.8 | 13.3 | top |  |
| 25 | Soulforge Cord (226978) | 10.7 |  |  | 2.5 | 13.1 | 12.7 | 13.2 | set partner |  |
| 29 | Cord of Elements (16673) | 10.1 |  |  | 2.6 | 12.7 | 12.2 | 12.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Beaststalker's Belt (16680) | 10.5 |  |  | 2.0 | 12.5 | 12.0 | 12.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Magister's Belt (16685) | 9.8 |  |  | 2.5 | 12.3 | 11.9 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Soulforge Waistguard (226986) | 9.7 |  |  | 2.5 | 12.2 | 11.7 | 12.2 | set partner |  |
| 36 | Belt of Valor (16736) | 9.7 |  |  | 2.4 | 12.0 | 11.6 | 12.0 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Wildheart Belt (16716) | 7.3 |  |  | 4.4 | 11.7 | 11.4 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Shadowcraft Belt (16713) | 9.8 |  |  | 2.0 | 11.8 | 11.4 | 11.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Dreadmist Belt (16702) | 8.6 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Officer's Waistguard (250571) | 10.8 |  |  |  | 10.8 | 10.3 | 10.8 | guide |  |
| 67 | Devout Belt (16696) | 8.1 |  |  | 2.5 | 10.5 | 10.2 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Girdle of the Dawn (19051) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | guide |  |
| 98 | Imperial Plate Belt (12424) | 6.1 |  |  | 3.1 | 9.2 | 8.9 | 9.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |

## legs (38 of 2597 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 25.0 |  |  |  | 25.0 | 48.9 | 25.2 | top, guide |  |
| 2 | Outrider's Plate Legguards (22651) | 23.4 |  |  |  | 23.4 | 34.9 | 23.5 | top, guide |  |
| 3 | Outrider's Chain Leggings (22673) | 22.5 |  |  |  | 22.5 | 34.2 | 22.6 | top |  |
| 4 | Pristine Scorpid Leggings (252606) | 31.5 |  |  |  | 31.5 | 30.3 | 31.6 | top, guide | yes |
| 5 | Ironfeather Leggings (252486) | 28.6 |  |  |  | 28.6 | 27.5 | 28.7 | top, current |  |
| 6 | Outrider's Lizardhide Pants (22741) | 26.4 |  |  |  | 26.4 | 25.2 | 26.4 | top |  |
| 7 | Blademaster Leggings (12963) | 13.8 |  |  |  | 13.8 | 25.8 | 13.9 | top, guide |  |
| 8 | Plaguehound Leggings (18736) | 13.1 |  |  |  | 13.1 | 25.1 | 13.2 | top, guide |  |
| 9 | Cloudkeeper Legplates (14554) | 17.6 | 7.5 |  |  | 25.1 | 24.3 | 25.1 | top, guide |  |
| 10 | Magister's Leggings (16687) | 9.6 |  |  | 2.5 | 12.0 | 22.8 | 12.1 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Handcrafted Mastersmith Leggings (13498) | 22.5 |  |  |  | 22.5 | 22.2 | 22.5 | top, guide |  |
| 12 | Outrider's Mail Leggings (22676) | 21.7 |  |  |  | 21.7 | 20.9 | 21.7 | top |  |
| 13 | Soulforge Legplates (226972) | 19.2 |  |  | 2.5 | 21.7 | 20.8 | 21.7 | top |  |
| 14 | Defias Enforcer's Legguards (276746) | 9.1 |  |  |  | 9.1 | 21.2 | 9.1 | top, unvalued: set not in the sim |  |
| 15 | Warbear Woolies (15065) | 20.4 |  |  |  | 20.4 | 19.5 | 20.4 | top, guide |  |
| 16 | Bloodmail Legguards (14612) | 16.8 |  |  | 3.2 | 20.1 | 19.3 | 20.1 | top |  |
| 17 | Lightforge Legplates (16728) | 17.1 |  |  | 2.5 | 19.5 | 18.8 | 19.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 18 | Azerothium Legplates (279265) | 19.0 |  |  |  | 19.0 | 18.2 | 19.0 | top, guide |  |
| 19 | Outrider's Leather Pants (22740) | 18.7 |  |  |  | 18.7 | 18.1 | 18.7 | top |  |
| 20 | Devilsaur Leggings (15062) | 16.9 |  |  | 1.7 | 18.6 | 18.0 | 18.6 | top, guide |  |
| 21 | Legguards of the Chromatic Defier (12903) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 22 | Outrider's Silk Leggings (22747) | 18.3 |  |  |  | 18.3 | 17.5 | 18.4 | top |  |
| 23 | Wildheart Kilt (16719) | 13.9 |  |  | 4.4 | 18.3 | 17.7 | 18.4 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Red Dragonscale Leggings (252603) | 18.2 |  |  |  | 18.2 | 17.5 | 18.3 | top |  |
| 27 | Legplates of Valor (16732) | 15.5 |  |  | 2.4 | 17.9 | 17.2 | 17.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Beaststalker's Pants (16678) | 15.8 |  |  | 2.0 | 17.7 | 17.1 | 17.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Stormshroud Pants (15057) | 14.7 |  |  | 1.0 | 15.7 | 15.4 | 15.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Soulforge Legguards (226988) | 12.5 |  |  | 2.5 | 15.0 | 14.4 | 15.0 | set partner |  |
| 62 | The Postmaster's Trousers (13389) | 12.1 |  |  | 1.6 | 13.7 | 13.1 | 13.7 | set partner |  |
| 67 | Kilt of Elements (16668) | 11.0 |  |  | 2.6 | 13.6 | 13.1 | 13.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Blessed Plate Leggings (250591) | 9.4 |  |  | 3.8 | 13.2 | 12.8 | 13.2 | set partner |  |
| 79 | Savage Gladiator Leggings (11728) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | unvalued: set not in the sim |  |
| 94 | Dreadmist Leggings (16699) | 9.9 |  |  | 2.5 | 12.4 | 11.9 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Imperial Plate Leggings (12429) | 9.2 |  |  | 3.1 | 12.3 | 11.9 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 101 | Soulforge Leggings (226980) | 9.7 |  |  | 2.5 | 12.2 | 11.7 | 12.2 | set partner |  |
| 104 | Necropile Leggings (14632) | 9.7 |  |  | 2.2 | 12.0 | 11.5 | 12.0 | set partner |  |
| 116 | Shadowcraft Pants (16709) | 9.7 |  |  | 2.0 | 11.7 | 11.4 | 11.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Skirt (16694) | 8.4 |  |  | 2.5 | 10.9 | 10.5 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 12.4 |  |  | 3.2 | 15.7 | 27.6 | 15.8 | top, guide |  |
| 2 | Windreaver Greaves (13967) | 10.3 |  |  |  | 10.3 | 22.4 | 10.4 | top, guide |  |
| 3 | Greaves of Withering Despair (22240) | 9.7 |  |  |  | 9.7 | 21.8 | 9.9 | top, guide |  |
| 4 | Kayser's Boots of Precision (22231) | 9.4 |  |  |  | 9.4 | 21.4 | 9.5 | top, guide |  |
| 5 | Furbolg Berserker's Boots (287033) | 18.7 |  |  |  | 18.7 | 18.6 | 18.8 | top, guide |  |
| 6 | Soulforge Warboots (226974) | 15.3 |  |  | 2.5 | 17.8 | 17.1 | 17.8 | top, current | yes |
| 7 | Depleted Thorium Sabatons (279263) | 16.1 |  |  |  | 16.1 | 15.4 | 16.1 | top, guide |  |
| 8 | Shadowcraft Boots (16711) | 8.6 |  |  | 2.0 | 10.5 | 14.0 | 10.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Defiler's Lamellar Greaves (20181) | 13.9 |  |  |  | 13.9 | 13.3 | 13.9 | top |  |
| 10 | Defiler's Plate Greaves (20208) | 11.5 |  |  | 2.3 | 13.8 | 13.3 | 13.8 | top |  |
| 11 | Death Knight Sabatons (18692) | 13.6 |  |  |  | 13.6 | 13.0 | 13.6 | top, guide |  |
| 12 | Drudge Boots (21532) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | top |  |
| 13 | Blessed Plate Boots (250587) | 8.9 |  |  | 3.8 | 12.7 | 12.3 | 12.7 | top |  |
| 14 | Dragonrider Boots (18102) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | top |  |
| 15 | Lavawalker Greaves (13527) | 6.5 |  |  |  | 6.5 | 12.5 | 6.6 | top |  |
| 16 | Omnicast Boots (11822) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | top |  |
| 17 | Hippogryph Hide Boots (260185) | 12.1 |  |  |  | 12.1 | 11.5 | 12.1 | top, guide |  |
| 18 | Apprentice's Protective Treads (280078) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 19 | Masterwork Boots of the Tiger (10270, suffix 708) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top |  |
| 20 | Supreme Shoes of the Tiger (15435, suffix 708) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top |  |
| 21 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top |  |
| 22 | Battlechaser's Greaves (12555) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | top |  |
| 23 | Boots of Elements (16670) | 9.1 |  |  | 2.6 | 11.6 | 11.3 | 11.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Dunestalker's Boots (20715) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | top |  |
| 25 | Entrenching Boots (22270) | 11.6 |  |  |  | 11.6 | 11.1 | 11.6 | top |  |
| 29 | Necropile Boots (14631) | 9.0 |  |  | 2.2 | 11.3 | 10.9 | 11.3 | set partner |  |
| 31 | Beaststalker's Boots (16675) | 9.0 |  |  | 2.0 | 11.0 | 10.7 | 11.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Defiler's Chain Greaves (20154) | 8.6 |  |  | 2.3 | 10.9 | 10.6 | 10.9 | set partner |  |
| 44 | Defiler's Mail Greaves (20199) | 8.6 |  |  | 2.3 | 10.9 | 10.6 | 10.9 | set partner |  |
| 46 | Magister's Boots (16682) | 8.3 |  |  | 2.5 | 10.8 | 10.5 | 10.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | The Postmaster's Treads (13391) | 8.9 |  |  | 1.6 | 10.5 | 10.1 | 10.6 | set partner |  |
| 48 | Soulforge Sabatons (226991) | 8.0 |  |  | 2.5 | 10.5 | 10.2 | 10.5 | set partner |  |
| 49 | Defiler's Leather Boots (20186) | 8.2 |  |  | 2.3 | 10.5 | 10.2 | 10.5 | set partner |  |
| 50 | Sapphiron's Scale Boots (13070) | 10.5 |  |  |  | 10.5 | 10.0 | 10.5 | guide |  |
| 54 | Savage Gladiator Greaves (11731) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | unvalued: set not in the sim |  |
| 67 | Soulforge Treads (226983) | 7.4 |  |  | 2.5 | 9.8 | 9.5 | 9.9 | set partner |  |
| 70 | Imperial Plate Boots (12426) | 6.6 |  |  | 3.1 | 9.7 | 9.4 | 9.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Defiler's Lizardhide Boots (20167) | 9.2 |  |  | 0.3 | 9.5 | 9.1 | 9.5 | set partner |  |
| 77 | Clutchlord's Stompers (275627) | 9.4 |  |  |  | 9.4 | 8.9 | 9.4 | guide |  |
| 78 | Wildheart Boots (16715) | 4.8 |  |  | 4.4 | 9.3 | 9.1 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Boots of Valor (16734) | 6.9 |  |  | 2.4 | 9.2 | 8.9 | 9.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Sandals (16704) | 6.5 |  |  | 2.5 | 9.0 | 8.7 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Defiler's Cloth Boots (20159) | 8.0 |  |  | 0.3 | 8.4 | 8.0 | 8.4 | set partner |  |
| 111 | Lightforge Boots (16725) | 5.9 |  |  | 2.5 | 8.4 | 8.1 | 8.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 124 | Goregasher Stompers (275624) | 7.8 |  |  |  | 7.8 | 7.4 | 7.8 | guide |  |
| 128 | Devout Sandals (16691) | 5.1 |  |  | 2.5 | 7.6 | 7.4 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Defias Enforcer's Prowlers (287021) | 6.1 |  |  |  | 6.1 | 5.8 | 6.1 | unvalued: set not in the sim |  |
| 186 | Stormcloth Boots (10039) | 3.7 |  |  |  | 3.7 | 3.5 | 3.7 | unvalued: set not in the sim |  |

## finger (33 of 976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 12.2 |  |  |  | 12.2 | 24.2 | 12.3 | top, guide | yes |
| 2 | Channeler's Ring (272406) | 9.8 |  |  |  | 9.8 | 21.8 | 9.9 | top, current |  |
| 3 | Warden's Signet of Ferocity (275981) | 9.0 |  |  |  | 9.0 | 21.0 | 9.1 | top, guide |  |
| 4 | Watcher's Signet of Ferocity (275976) | 8.1 |  |  |  | 8.1 | 20.2 | 8.2 | top |  |
| 5 | Rune Band of Wizardry (22339) | 7.3 |  |  |  | 7.3 | 19.5 | 7.4 | top, guide |  |
| 6 | Cutthroat's Signet (272408) | 7.2 |  |  |  | 7.2 | 19.4 | 7.2 | top, guide |  |
| 7 | Tracker's Signet of Ferocity (275972) | 6.9 |  |  |  | 6.9 | 19.0 | 7.0 | top |  |
| 8 | Initiate's Signet of Ferocity (275968) | 6.0 |  |  |  | 6.0 | 18.2 | 6.1 | top |  |
| 9 | Blackstone Ring (17713) | 5.9 |  |  |  | 5.9 | 18.1 | 6.0 | top, guide |  |
| 10 | Tarnished Elven Ring (18500) | 5.4 |  |  |  | 5.4 | 17.6 | 5.5 | top, guide |  |
| 11 | Ring of Demonic Guile (18314) | 4.8 |  |  |  | 4.8 | 17.1 | 4.9 | top, guide |  |
| 12 | Venomvessel Ring (280015) | 2.3 |  |  |  | 2.3 | 15.9 | 2.4 | top, guide |  |
| 13 | Warden's Signet of Brilliance (275982) | 14.8 |  |  |  | 14.8 | 14.3 | 14.8 | top | yes |
| 14 | Watcher's Signet of Brilliance (275977) | 13.9 |  |  |  | 13.9 | 13.4 | 13.9 | top, current |  |
| 15 | Signet of the Soulless Rider (284102) | 7.5 |  |  |  | 7.5 | 13.4 | 7.5 | top, unvalued: set not in the sim |  |
| 16 | Don Mauricio's Band of Domination (22433) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | top, guide |  |
| 17 | Tracker's Signet of Brilliance (275973) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 18 | Warden's Signet of Vigilance (275984) | 10.9 |  |  |  | 10.9 | 11.1 | 10.9 | top |  |
| 19 | Watcher's Signet of Vigilance (275980) | 10.8 |  |  |  | 10.8 | 11.1 | 10.8 | top |  |
| 20 | Tracker's Signet of Vigilance (275975) | 10.7 |  |  |  | 10.7 | 11.0 | 10.8 | top |  |
| 22 | Initiate's Signet of Brilliance (275969) | 10.9 |  |  |  | 10.9 | 10.5 | 10.9 | top |  |
| 23 | Initiate's Signet of Vigilance (275971) | 10.6 |  |  |  | 10.6 | 10.9 | 10.6 | top |  |
| 24 | Engraved Band (260219) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | top, guide |  |
| 25 | Painweaver Band (13098) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top, guide |  |
| 26 | Legionnaire's Band (19510) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | top |  |
| 27 | Eye of Orgrimmar (12545) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 28 | Jereman's Bauble (275738) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 29 | Band of the Damned (276073) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 30 | Maiden's Circle (13001) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 31 | Amalgam's Band (22326) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 32 | Opal Ring of the Tiger (11980, suffix 699) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top |  |
| 45 | The Postmaster's Seal (13392) | 6.5 |  |  | 1.6 | 8.1 | 7.8 | 8.1 | set partner |  |
| 138 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 7.4 | 7.7 |  |  | 15.1 | 14.9 | 15.1 | top, current | yes |
| 3 | Smolderweb's Eye (13213) | 1.7 |  |  |  | 1.7 | 14.1 | 1.8 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 13.6 |  |  | 13.6 | 13.6 | 13.6 | top, guide |  |
| 5 | Rune of the Guard Captain (19120) | 4.0 |  |  |  | 4.0 | 12.5 | 4.0 | top, guide |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 12.4 |  |  | 12.4 | 12.4 | 12.4 | top, guide |  |
| 7 | Hand of Justice (11815) | 2.4 | 9.9 |  |  | 12.3 | 12.2 | 12.3 | top, guide |  |
| 8 | Adaptive Combat Assistant (272437) | 11.2 | 0.5 |  |  | 11.7 | 12.1 | 11.8 | top, guide |  |
| 9 | Weakness Analyzer (272438) | 7.4 | 3.1 |  |  | 10.5 | 10.2 | 10.5 | top |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 11 | Cannonball Runner (13382) | 0.9 |  |  |  | 0.9 | 7.0 | 0.9 | top, guide: unmodelled use |  |
| 12 | Jewel of the Guard Captain (270225) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 13 | Behemoth Bones (280065) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | top |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 16 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 17 | Counterattack Lodestone (18537) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide |  |
| 18 | Lucky Shovelnose Tuft (280060) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | top, guide |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 20 | Bolt's Charged Eyeball (280032) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 21 | Scalding Flamehoof (280074) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 22 | Vigilance Charm (18370) | 4.7 |  |  |  | 4.7 | 4.5 | 4.7 | top, guide |  |
| 23 | Zarla's Snack Pouch (276744) | 4.5 |  |  |  | 4.5 | 4.3 | 4.5 | top |  |
| 32 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 33 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Glimmering Mithril Insignia (10418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (58 of 1435 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destiny (647) | 4.7 | 46.1 |  |  | 50.9 | 50.6 | 50.9 | top, top two-hand, current | yes |
| 2 | Blackblade of Shahram (12592) | 0.0 | 22.6 | 14.1 |  | 36.7 | 36.7 | 36.7 | top, top two-hand, guide |  |
| 3 | Arcanite Champion (12790) | 0.0 | 42.7 | -6.8 |  | 36.0 | 36.0 | 36.0 | top, top two-hand, guide |  |
| 4 | The Blackrock Slicer (13285) | 0.0 | 30.3 | 5.4 |  | 35.7 | 35.7 | 35.7 | top, top two-hand, guide |  |
| 5 | Brain Hacker (1263) | 8.0 | 18.4 | 5.9 |  | 32.2 | 32.0 | 32.2 | top, top two-hand, guide |  |
| 6 | Crystal Spiked Maul (20696) | 22.3 |  | 9.7 |  | 32.0 | 31.2 | 32.0 | top, top two-hand |  |
| 7 | The Unstoppable Force (19323) | 23.9 |  | 6.9 |  | 30.8 | 29.9 | 30.8 | top, top two-hand, guide: unmodelled chance on hit |  |
| 8 | Flameslash Crescent (280056) | 21.4 |  | -9.5 |  | 11.9 | 29.7 | 12.0 | top, top two-hand, guide |  |
| 9 | Blackhand Doomsaw (12583) | 0.0 | 29.8 | -0.8 |  | 29.0 | 29.0 | 29.0 | top, top two-hand, guide |  |
| 10 | Demonshear (13348) | 0.0 | 16.4 | 6.6 |  | 23.0 | 23.0 | 23.0 | top, top two-hand, guide |  |
| 11 | Taran Icebreaker (2915) | 0.5 | 22.2 | -0.8 |  | 22.0 | 21.9 | 22.0 | top, top two-hand, guide |  |
| 12 | Stormcarver (250617) | 20.7 |  | 0.0 |  | 20.7 | 19.8 | 20.8 | top, guide |  |
| 13 | Arcanite Reaper (12784) | 12.7 |  | 6.8 |  | 19.6 | 18.9 | 19.6 | top, guide |  |
| 14 | Seeping Willow (12969) | 0.0 | 18.4 | 0.0 |  | 18.4 | 18.4 | 18.4 | top |  |
| 15 | Tuskblade Halberd (280059) | 26.2 |  | -9.3 |  | 16.9 | 17.3 | 17.0 | top |  |
| 16 | Warblade of Caer Darrow (13982) | 0.0 | 29.0 | -12.9 |  | 16.1 | 16.1 | 16.1 | top |  |
| 17 | Beastslayer's Trident (279910) | 12.3 |  | -15.8 |  | -3.5 | 16.0 | -3.4 | top |  |
| 18 | Runeblade of Baron Rivendare (13505) | 0.0 | -0.0 | 15.4 |  | 15.4 | 15.4 | 15.4 | top |  |
| 19 | Ice Barbed Spear (19106) | 14.6 |  | -0.6 |  | 14.0 | 13.4 | 14.0 | top |  |
| 20 | Hammer of the Titans (12796) | 7.1 |  | 6.7 |  | 13.8 | 13.5 | 13.8 | top, guide: unmodelled chance on hit |  |
| 21 | Legionite Glaive (250619) | 18.3 |  | -17.9 |  | 0.4 | 12.0 | 0.4 | guide |  |
| 23 | Brutehammer of Magic (15267, suffix 990707) | 31.8 |  | -20.6 |  | 11.2 | 9.8 | 11.3 | top |  |
| 27 | Treant's Bane (18538) | 19.8 | 9.5 | -19.5 |  | 9.7 | 9.1 | 9.7 | guide |  |
| 39 | Malown's Slam (13393) | 0.0 |  | 1.7 |  | 1.7 | 1.7 | 1.7 | guide: unmodelled chance on hit |  |
| 49 | Bonecrusher (18420) | 19.7 |  | -24.5 |  | -4.8 | -5.6 | -4.8 | guide |  |
| 63 | Dark Iron Pulverizer (11608) | 0.0 |  | -14.2 |  | -14.2 | -14.2 | -14.2 | unvalued: unmodelled chance on hit |  |
| 70 | Blade of Hanna (2801) | 0.0 | 19.1 | -36.1 |  | -16.9 | -16.9 | -16.9 | guide |  |
| 87 | Darkspear (12802) | 0.0 |  | -24.4 |  | -24.4 | -24.4 | -24.4 | unvalued: unmodelled chance on hit |  |
| 91 | Manual Crowd Pummeler (9449) | 9.4 | 71.4 | -105.7 |  | -24.8 | -25.3 | -24.8 | guide |  |
| 92 | Blight (7959) | 0.0 |  | -25.6 |  | -25.6 | -25.6 | -25.6 | unvalued: unmodelled chance on hit |  |
| 94 | Princess Theradras' Scepter (17766) | 0.0 |  | -26.6 |  | -26.6 | -26.6 | -26.6 | unvalued: unmodelled chance on hit |  |
| 100 | Truesilver Champion (7960) | 0.0 |  | -30.6 |  | -30.6 | -30.6 | -30.6 | unvalued: unmodelled chance on hit |  |
| 101 | The Judge's Gavel (12528) | 0.0 |  | -30.6 |  | -30.6 | -30.6 | -30.6 | unvalued: unmodelled chance on hit |  |
| 117 | Dark Iron Sunderer (11607) | 0.0 |  | -44.0 |  | -44.0 | -44.0 | -44.0 | unvalued: unmodelled chance on hit |  |
| 118 | Bleakwood Hew (12769) | 5.4 |  | -49.4 |  | -44.0 | -44.3 | -44.0 | unvalued: unmodelled chance on hit |  |
| 120 | Smoldering Claw (12243) | 0.0 |  | -45.7 |  | -45.7 | -45.7 | -45.7 | unvalued: unmodelled chance on hit |  |
| 121 | Sprinter's Sword (18410) | 0.0 |  | -51.2 |  | -51.2 | -51.2 | -51.2 | unvalued: unmodelled chance on hit |  |
| 127 | Ironfoe (11684) | 0.0 | 55.4 | -132.5 |  | -77.1 | -77.1 | -77.1 | top one-hand |  |
| 128 | Thrash Blade (17705) | 0.0 | 42.7 | -136.0 |  | -93.3 | -93.3 | -93.3 | top one-hand |  |
| 129 | Teebu's Blazing Longsword (1728) | 0.0 | 7.7 | -105.6 |  | -98.0 | -98.0 | -98.0 | top one-hand |  |
| 130 | Greenhammer (279261) | 5.1 |  | -122.8 |  | -117.7 | -105.4 | -117.6 | top one-hand |  |
| 131 | Ironwood Blade (279259) | 6.0 |  | -125.4 |  | -119.5 | -107.3 | -119.4 | top one-hand |  |
| 132 | Axe of the Deep Woods (811) | 0.0 | 12.9 | -121.7 |  | -108.8 | -108.8 | -108.8 | top one-hand |  |
| 133 | Dal'Rend's Sacred Charge (12940) | 9.3 |  | -120.7 |  | -111.5 | -111.8 | -111.5 | top one-hand |  |
| 134 | Krol Blade (2244) | 10.9 |  | -122.4 |  | -111.6 | -111.9 | -111.6 | top one-hand |  |
| 135 | Holy War Sword of Magic (15221, suffix 990634) | 27.2 |  | -140.4 |  | -113.2 | -114.4 | -113.1 | top one-hand |  |
| 136 | Iceblade Hacker (13952) | 0.0 | 66.9 | -180.0 |  | -113.2 | -113.2 | -113.2 | top one-hand |  |
| 137 | Frostbite (19103) | 7.1 |  | -120.4 |  | -113.3 | -113.7 | -113.3 | top one-hand |  |
| 138 | Elemental Attuned Blade (20698) | 15.0 |  | -129.5 |  | -114.4 | -115.1 | -114.4 | top one-hand |  |
| 145 | Blade of Senseless Slaughter (284101) | 6.9 |  | -124.7 |  | -117.8 | -118.2 | -117.8 | unvalued: set not in the sim |  |
| 159 | Demonfork (12621) | 0.0 |  | -124.8 |  | -124.8 | -124.8 | -124.8 | unvalued: unmodelled chance on hit |  |
| 203 | Serenity (12781) | 0.0 |  | -136.3 |  | -136.3 | -136.3 | -136.3 | unvalued: unmodelled chance on hit |  |
| 233 | Silent Fang (13953) | 0.0 |  | -143.6 |  | -143.6 | -143.6 | -143.6 | unvalued: unmodelled chance on hit |  |
| 260 | Fist of the Damned (10804) | 0.0 |  | -153.1 |  | -153.1 | -153.1 | -153.1 | unvalued: unmodelled chance on hit |  |
| 263 | Fist of Stone (17733) | 0.4 |  | -156.2 |  | -155.8 | -155.8 | -155.7 | unvalued: unmodelled chance on hit |  |
| 265 | Fist of Stone (17943) | 0.0 |  | -156.2 |  | -156.2 | -156.2 | -156.2 | unvalued: unmodelled chance on hit |  |
| 266 | Jang'thraze the Protector (9380) | 0.0 |  | -157.8 |  | -157.8 | -157.8 | -157.8 | unvalued: unmodelled use, chance on hit |  |
| 267 | Jang'thraze the Protector (11086) | 0.0 |  | -157.8 |  | -157.8 | -157.8 | -157.8 | unvalued: unmodelled use, chance on hit |  |

## offhand (27 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.4 |  |  |  | 6.4 | 18.5 | 6.5 | top, top shield |  |
| 2 | Scepter of Interminable Focus (22329) | 10.7 |  |  |  | 10.7 | 16.6 | 10.8 | top, top held |  |
| 3 | Skull of Burning Shadows (13524) | 1.7 |  |  |  | 1.7 | 14.1 | 1.8 | top, top held |  |
| 4 | Cloud Stone (17737) | 3.9 |  |  |  | 3.9 | 13.7 | 3.9 | top, top held |  |
| 5 | Obsidian Bauble (18316) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | top, top held |  |
| 6 | Therazane's Touch (19315) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | top, top held |  |
| 7 | Evergreen Shield (279262) | 11.3 |  |  |  | 11.3 | 10.9 | 11.3 | top, top shield |  |
| 8 | Tome of the Lost (22253) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top, top held |  |
| 9 | Tome of Knowledge (13385) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, top held |  |
| 10 | Rhombeard Protector (13205) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, top shield |  |
| 11 | Triumphant Shield of the Tiger (15687, suffix 699) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, top shield |  |
| 12 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, top held |  |
| 13 | Master's Rod of the Tiger (15942, suffix 699) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, top held |  |
| 14 | Eternal Rod of the Tiger (15989, suffix 699) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top, top held |  |
| 15 | Mercurial Guard of the Tiger (10158, suffix 698) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, top shield |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 698) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, top shield |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 698) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, top shield |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 698) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, top shield |  |
| 19 | Dreadguard's Protector (18756) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top, top shield |  |
| 20 | Spirit of Aquementas (11904) | 8.6 |  |  |  | 8.6 | 8.3 | 8.7 | top, top held |  |
| 21 | Demon Guard of the Tiger (10366, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top, top shield |  |
| 24 | Heroic Guard of the Tiger (15887, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top shield |  |
| 26 | Bonecaster's Star of the Tiger (15986, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 27 | Astral Orb of the Tiger (15987, suffix 696) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top, top held |  |
| 75 | Book of the Dead (13353) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | unvalued: unmodelled use |  |
| 131 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 151 | Lapidis Tankard of Tidesippe (4696) | -4.0 |  |  |  | -4.0 | -3.8 | -3.9 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 2 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, current | yes |
| 8 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Steadfast Libram (279247) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |

