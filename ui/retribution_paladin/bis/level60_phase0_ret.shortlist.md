# Shortlist: ret

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7965ae136bb175f2f23c`, in 3m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 10.3460, Crit 7.4244, Hit 1.6864, Strength 0.4742, SpellPower 0.4122, SpellDamage 0.4122
- below 8% hit: Hit 14.2695, Expertise 10.7107, Crit 7.2595, Strength 0.4509, SpellPower 0.3948, SpellDamage 0.3948
- above 8% hit: Expertise 10.4082, Crit 7.4142, Hit 1.7939, Strength 0.4742, SpellPower 0.4137, SpellDamage 0.4137

## head (40 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 26.8 |  |  |  | 26.8 | 51.2 | 27.0 | top, current |  |
| 2 | Stalwart Helm (250599) | 24.7 |  |  |  | 24.7 | 49.0 | 25.0 | top, guide |  |
| 3 | Mask of the Unforgiven (13404) | 11.3 |  |  |  | 11.3 | 36.3 | 11.5 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 13.9 |  |  |  | 13.9 | 32.2 | 14.1 | top, guide |  |
| 5 | Blue Dragonscale Helm (252604) | 17.8 |  |  |  | 17.8 | 29.7 | 17.9 | top, guide |  |
| 6 | Soulforge Greathelm (226976) | 26.9 |  |  | 2.5 | 29.4 | 28.4 | 29.4 | top, guide |  |
| 7 | Helm of the Executioner (22411) | 10.5 |  |  |  | 10.5 | 29.0 | 10.7 | top, guide |  |
| 8 | Black Dragonscale Helm (252605) | 27.7 |  |  |  | 27.7 | 26.8 | 27.7 | top, guide |  |
| 9 | Spellweaver's Turban (22267) | 15.3 |  |  |  | 15.3 | 27.3 | 15.4 | top, guide |  |
| 10 | Eye of Rend (12587) | 19.8 |  |  |  | 19.8 | 25.4 | 19.8 | top, guide |  |
| 11 | Chief Architect's Monocle (11839) | 9.8 |  |  |  | 9.8 | 22.0 | 9.9 | top |  |
| 12 | Carrion Scorpid Helm (18479) | 9.7 |  |  |  | 9.7 | 21.9 | 9.8 | top |  |
| 13 | Braincage (12549) | 8.3 |  |  |  | 8.3 | 20.6 | 8.4 | top |  |
| 14 | Soulforge Crown (226981) | 18.1 |  |  | 2.5 | 20.5 | 19.9 | 20.6 | top |  |
| 15 | Outlaw's Collar (279253) | 20.4 |  |  |  | 20.4 | 19.9 | 20.4 | top, guide |  |
| 16 | Tattered Leather Hood (18698) | 6.5 |  |  |  | 6.5 | 18.9 | 6.6 | top |  |
| 17 | Coif of Elements (16667) | 16.2 |  |  | 2.6 | 18.8 | 18.0 | 18.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Blessed Plate Helm (250593) | 15.0 |  |  | 3.8 | 18.7 | 18.1 | 18.8 | top |  |
| 19 | Backwood Helm (18421) | 18.5 |  |  |  | 18.5 | 17.9 | 18.5 | top |  |
| 20 | Ragefury Eyepatch (11735) | 18.1 |  |  |  | 18.1 | 17.6 | 18.1 | top |  |
| 21 | Defias Enforcer's Mask (287019) | 17.1 |  |  |  | 17.1 | 17.1 | 17.1 | top, unvalued: set not in the sim |  |
| 22 | Magister's Crown (16686) | 14.6 |  |  | 2.5 | 17.1 | 16.4 | 17.1 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Foreman's Head Protector (22223) | 17.0 |  |  |  | 17.0 | 16.2 | 17.0 | top |  |
| 24 | Lightforge Helm (16727) | 14.3 |  |  | 2.5 | 16.8 | 16.1 | 16.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Exalted Helmet of the Tiger (14979, suffix 723) | 16.3 |  |  |  | 16.3 | 15.6 | 16.3 | top |  |
| 26 | Supreme Crown of the Tiger (15439, suffix 723) | 16.3 |  |  |  | 16.3 | 15.6 | 16.3 | top |  |
| 27 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 16.3 |  |  |  | 16.3 | 15.6 | 16.3 | top |  |
| 28 | Crown of Tyranny (13359) | 16.3 |  |  |  | 16.3 | 15.7 | 16.3 | top |  |
| 29 | Dreadmist Mask (16698) | 13.8 |  |  | 2.5 | 16.2 | 15.6 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Wildheart Cowl (16720) | 11.7 |  |  | 4.4 | 16.2 | 15.7 | 16.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Soulforge Faceguard (226989) | 12.4 |  |  | 2.5 | 14.9 | 14.4 | 15.0 | set partner |  |
| 48 | Beaststalker's Cap (16677) | 12.7 |  |  | 2.0 | 14.6 | 14.2 | 14.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Helm of Valor (16731) | 11.6 |  |  | 2.4 | 14.0 | 13.5 | 14.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Devout Crown (16693) | 11.1 |  |  | 2.5 | 13.6 | 13.1 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Shadowcraft Cap (16707) | 11.3 |  |  | 2.0 | 13.3 | 12.9 | 13.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Imperial Plate Helm (12427) | 9.2 |  |  | 3.1 | 12.3 | 11.9 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 126 | Savage Gladiator Helm (11729) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | unvalued: set not in the sim |  |
| 152 | Enchanted Thorium Helm (12620) | 6.7 |  |  |  | 6.7 | 6.3 | 6.7 | guide |  |
| 197 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 198 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Star of Mystaria (12103) | 4.7 |  |  |  | 4.7 | 21.0 | 4.9 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 8.2 |  |  |  | 8.2 | 20.5 | 8.4 | top, guide |  |
| 3 | Beads of Ogre Might (22150) | 6.7 |  |  |  | 6.7 | 19.0 | 6.8 | top, guide |  |
| 4 | Horn of Ve'han (275736) | 2.6 |  |  |  | 2.6 | 18.9 | 2.7 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 5.5 |  |  |  | 5.5 | 18.0 | 5.6 | top |  |
| 6 | Sentimental Locket (276740) | 5.0 |  |  |  | 5.0 | 17.4 | 5.1 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 2.2 |  |  |  | 2.2 | 14.8 | 2.3 | top |  |
| 8 | Mark of Fordring (15411) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | top, current |  |
| 9 | Amulet of the Darkmoon (19491) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | top, guide |  |
| 10 | Lady Maye's Pendant (14558) | 11.0 |  |  |  | 11.0 | 10.6 | 11.1 | top, guide |  |
| 11 | Emberfury Talisman (12929) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top, guide |  |
| 12 | Tempest Talisman (18317) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top, guide |  |
| 13 | Orb of the Darkmoon (19426) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top |  |
| 14 | Beads of Ogre Mojo (22149) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 698) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top |  |
| 16 | Demon Worshipper's Necklace (287035) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 17 | Vermilion Necklace of the Tiger (12027, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 18 | Granite Necklace of the Tiger (12036, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 19 | Archlight Talisman (15856) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | top |  |
| 20 | Jeweled Amulet of Cainwyn (1443) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | top |  |
| 21 | Jungle Necklace of the Tiger (12046, suffix 695) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | top |  |
| 22 | Museum Keeper's Chain (281636) | 8.1 |  |  |  | 8.1 | 7.8 | 8.2 | top |  |
| 23 | Conqueror's Pendant (270126) | 7.9 |  |  |  | 7.9 | 7.6 | 7.9 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 7.9 |  |  |  | 7.9 | 7.6 | 7.9 | top |  |
| 27 | Marble Necklace of the Tiger (12034, suffix 693) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 28 | Obsidian Pendant of the Tiger (12035, suffix 693) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 82 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 83 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 86 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (43 of 2171 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 7.7 |  |  |  | 7.7 | 26.3 | 7.8 | top, guide |  |
| 2 | Soulforge Spaulders (226969) | 22.4 |  |  | 2.5 | 24.8 | 24.7 | 24.9 | top, current |  |
| 3 | Lightforge Spaulders (16729) | 11.5 |  |  | 2.5 | 14.0 | 24.9 | 14.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Wyrmhide Spaulders (12082) | 4.9 |  |  |  | 4.9 | 23.7 | 5.1 | top, guide |  |
| 5 | Hermit's Pauldron (275737) | 7.3 |  |  |  | 7.3 | 23.4 | 7.5 | top, guide |  |
| 6 | Soulstealer Mantle (13374) | 8.8 |  |  |  | 8.8 | 21.0 | 8.9 | top, guide |  |
| 7 | Death's Clutch (14503) | 13.2 |  |  |  | 13.2 | 20.2 | 13.3 | top, guide |  |
| 8 | Savage Gladiator Shoulders (277117) | 7.5 |  |  |  | 7.5 | 19.8 | 7.6 | top, guide: set not in the sim |  |
| 9 | Defiler's Lamellar Spaulders (20184) | 18.9 |  |  |  | 18.9 | 18.1 | 18.9 | top, guide |  |
| 10 | Mantle of the Timbermaw (19050) | 18.6 |  |  |  | 18.6 | 18.0 | 18.6 | top, guide |  |
| 11 | Darkspear Pauldrons (272105) | 18.3 |  |  |  | 18.3 | 17.8 | 18.3 | top |  |
| 12 | Darkspear Epaulets (272106) | 18.3 |  |  |  | 18.3 | 17.8 | 18.3 | top |  |
| 13 | Defiler's Plate Spaulders (20212) | 15.9 |  |  | 2.3 | 18.2 | 17.5 | 18.2 | top |  |
| 14 | Defiler's Mail Pauldrons (20203) | 15.2 |  |  | 2.3 | 17.6 | 16.9 | 17.6 | top |  |
| 15 | Ironfeather Shoulders (15067) | 12.6 |  |  | 4.1 | 16.7 | 16.2 | 16.8 | top |  |
| 16 | Defiler's Chain Pauldrons (20158) | 13.9 |  |  | 2.3 | 16.2 | 15.7 | 16.2 | top |  |
| 17 | Defiler's Leather Shoulders (20194) | 13.5 |  |  | 2.3 | 15.9 | 15.3 | 15.9 | top |  |
| 18 | Darkspear Shoulderguards (272958) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top |  |
| 19 | Spaulders of Containment (287022) | 15.7 |  |  |  | 15.7 | 15.8 | 15.7 | top, guide |  |
| 20 | Shroud of the Nathrezim (18720) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 21 | Defiler's Lizardhide Shoulders (20175) | 15.1 |  |  | 0.3 | 15.4 | 14.7 | 15.4 | top |  |
| 22 | Darkspear Shoulderpads (272103) | 14.2 |  |  |  | 14.2 | 13.6 | 14.3 | top |  |
| 23 | Darkspear Shoulders (272104) | 14.2 |  |  |  | 14.2 | 13.6 | 14.3 | top |  |
| 24 | Darkspear Spaulders (272108) | 14.2 |  |  |  | 14.2 | 13.7 | 14.2 | top |  |
| 25 | Earthslag Shoulders (11632) | 13.6 |  |  |  | 13.6 | 13.0 | 13.6 | top |  |
| 26 | Burial Shawl (18681) | 13.5 |  |  |  | 13.5 | 13.0 | 13.6 | top |  |
| 27 | Wildheart Spaulders (16718) | 9.0 |  |  | 4.4 | 13.5 | 13.1 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Shadowcraft Spaulders (16708) | 9.2 |  |  | 2.0 | 11.1 | 13.4 | 11.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Magister's Mantle (16689) | 10.6 |  |  | 2.5 | 13.1 | 12.6 | 13.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Blessed Plate Pauldrons (250586) | 8.8 |  |  | 3.8 | 12.6 | 12.2 | 12.6 | set partner |  |
| 36 | Dreadmist Mantle (16701) | 9.9 |  |  | 2.5 | 12.4 | 12.0 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Spaulders of Valor (16733) | 9.3 |  |  | 2.4 | 11.7 | 11.3 | 11.7 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Defiler's Epaulets (20176) | 11.1 |  |  | 0.3 | 11.4 | 11.0 | 11.5 | set partner |  |
| 66 | Devout Mantle (16695) | 8.6 |  |  | 2.5 | 11.0 | 10.7 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Soulforge Pauldrons (226987) | 8.3 |  |  | 2.5 | 10.8 | 10.4 | 10.8 | set partner |  |
| 73 | Pauldrons of Elements (16669) | 8.0 |  |  | 2.6 | 10.6 | 10.2 | 10.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Necropile Mantle (14633) | 7.9 |  |  | 2.2 | 10.2 | 9.8 | 10.2 | set partner |  |
| 87 | Soulforge Epaulets (226979) | 7.5 |  |  | 2.5 | 10.0 | 9.7 | 10.0 | set partner |  |
| 95 | Defias Enforcer's Shoulderpads (276741) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | unvalued: set not in the sim |  |
| 110 | Imperial Plate Shoulders (12428) | 6.1 |  |  | 3.1 | 9.2 | 8.9 | 9.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 112 | Beaststalker's Mantle (16679) | 7.1 |  |  | 2.0 | 9.1 | 8.9 | 9.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Stormshroud Shoulders (15058) | 7.9 |  |  | 1.0 | 8.9 | 8.7 | 8.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 201 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 10.9 |  |  |  | 10.9 | 23.1 | 11.0 | top, current | yes |
| 2 | Howler's Furs (272414) | 7.5 |  |  |  | 7.5 | 19.8 | 7.6 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 2.2 |  |  |  | 2.2 | 14.8 | 2.3 | top, guide |  |
| 4 | Cloak of Flames (3475) | 1.7 |  |  |  | 1.7 | 14.3 | 1.8 | top |  |
| 5 | Windserpent Scaled Cloak (284866) | 4.7 |  |  |  | 4.7 | 10.9 | 4.7 | top, guide |  |
| 6 | Heliotrope Cloak (18496) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | top, guide |  |
| 7 | Cape of the Black Baron (13340) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | top, guide |  |
| 8 | Tattered Kirin Tor Cloak (286994) | 3.4 |  |  |  | 3.4 | 9.6 | 3.5 | top, guide |  |
| 9 | Hide of the Wild (18510) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | top |  |
| 10 | Deathguard's Cloak (20068) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top, guide |  |
| 11 | Regal Direhorn Drape (280045) | 8.9 |  |  |  | 8.9 | 8.5 | 9.0 | top, guide |  |
| 12 | Pale Moon Cloak (18734) | 5.2 |  |  |  | 5.2 | 8.8 | 5.3 | top, guide |  |
| 13 | Fel Cape (279269) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top, guide |  |
| 14 | Master's Cloak of the Tiger (10249, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 15 | Adventurer's Cape of the Tiger (10258, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 16 | Masterwork Cape of the Tiger (10267, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 17 | Supreme Cape of the Tiger (15437, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 18 | Shroud of the Exile (15421) | 8.4 |  |  |  | 8.4 | 8.1 | 8.5 | top |  |
| 19 | Shroud of Domination (22337) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | top, guide |  |
| 20 | Blackveil Cape (11626) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | top |  |
| 21 | Deep Woodlands Cloak (19121) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top |  |
| 22 | Spritecaster Cape (11623) | 7.9 |  |  |  | 7.9 | 7.6 | 7.9 | top |  |
| 23 | Chromatic Cloak (18509) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top, guide |  |
| 24 | Councillor's Cloak of the Tiger (10098, suffix 693) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 30 | Elegant Cloak of the Tiger (10212, suffix 693) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 33 | Celestial Cape of the Tiger (14313, suffix 693) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 54 | Shifting Cloak (18511) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | guide |  |
| 64 | Horseman's Unyielding Shroud (284100) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | unvalued: set not in the sim |  |
| 66 | Dark Phantom Cape (13122) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | guide |  |

## chest (41 of 3229 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 23.4 |  |  |  | 23.4 | 35.3 | 23.4 | top, guide |  |
| 2 | Robes of Dark Summons (280057) | 12.2 |  |  |  | 12.2 | 34.5 | 12.5 | top, guide |  |
| 3 | Soulforge Breastplate (226973) | 28.6 |  |  | 2.5 | 31.0 | 29.9 | 31.1 | top, guide |  |
| 4 | Timbermaw Tunic (252484) | 30.0 |  |  |  | 30.0 | 28.8 | 30.0 | top, current |  |
| 5 | Furbolg Rib Protector (280084) | 10.8 |  |  |  | 10.8 | 29.4 | 11.0 | top, guide |  |
| 6 | Soulforge Chestguards (226992) | 25.1 |  |  | 2.5 | 27.6 | 27.5 | 27.7 | top |  |
| 7 | Onyxia Scale Breastplate (15141) | 25.4 |  |  |  | 25.4 | 24.5 | 25.4 | top |  |
| 8 | Savage Gladiator Chain (11726) | 24.8 |  |  |  | 24.8 | 24.0 | 24.8 | top, guide: set not in the sim |  |
| 9 | Shadowcraft Tunic (16721) | 11.9 |  |  | 2.0 | 13.8 | 23.6 | 13.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Burnished Pridescales (280073) | 9.9 |  |  |  | 9.9 | 22.1 | 10.0 | top, guide |  |
| 11 | Ogre Forged Hauberk (18530) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | top, guide |  |
| 12 | Breastplate of Bloodthirst (12757) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 13 | Cutthroat Chestguard (276739) | 8.8 |  |  |  | 8.8 | 21.0 | 8.9 | top |  |
| 14 | Tombstone Breastplate (13944) | 21.0 |  |  |  | 21.0 | 20.4 | 21.0 | top, guide |  |
| 15 | Scales of the Devourer (282027) | 19.8 |  |  |  | 19.8 | 19.0 | 19.8 | top, guide |  |
| 16 | Vest of Elements (16666) | 16.7 |  |  | 2.6 | 19.3 | 18.6 | 19.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Blessed Plate Chest (250594) | 15.2 |  |  | 3.8 | 18.9 | 18.2 | 18.9 | top |  |
| 18 | Wildthorn Mail (12624) | 6.4 |  |  |  | 6.4 | 18.8 | 6.5 | top |  |
| 19 | Beaststalker's Tunic (16674) | 16.7 |  |  | 2.0 | 18.7 | 18.0 | 18.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Lightforge Breastplate (16726) | 15.8 |  |  | 2.5 | 18.3 | 17.7 | 18.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Plate of the Shaman King (13168) | 18.2 |  |  |  | 18.2 | 17.4 | 18.2 | top, guide |  |
| 22 | Tunic of the Crescent Moon (22409) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | top |  |
| 23 | Spitfire Breastplate (20479) | 17.5 |  |  |  | 17.5 | 16.8 | 17.5 | top |  |
| 24 | Alanna's Embrace (13314) | 17.4 |  |  |  | 17.4 | 16.7 | 17.5 | top |  |
| 25 | Breastplate of the Chosen (13090) | 17.1 |  |  |  | 17.1 | 16.4 | 17.1 | top |  |
| 26 | Energized Chestplate (18312) | 17.0 |  |  |  | 17.0 | 16.2 | 17.0 | top |  |
| 27 | Magister's Robes (16688) | 14.3 |  |  | 2.5 | 16.8 | 16.2 | 16.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ironfeather Breastplate (15066) | 12.5 |  |  | 4.1 | 16.6 | 16.1 | 16.7 | set partner |  |
| 45 | Stormshroud Armor (15056) | 14.8 |  |  | 1.0 | 15.9 | 15.5 | 15.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Defias Enforcer's Chest (287020) | 15.5 |  |  |  | 15.5 | 14.9 | 15.5 | unvalued: set not in the sim |  |
| 66 | Breastplate of Valor (16730) | 11.9 |  |  | 2.4 | 14.3 | 13.8 | 14.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Bloodmail Hauberk (14611) | 10.6 |  |  | 3.2 | 13.9 | 13.4 | 13.9 | set partner |  |
| 84 | Devout Robe (16690) | 11.1 |  |  | 2.5 | 13.6 | 13.1 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Soulforge Embrace (226984) | 11.0 |  |  | 2.5 | 13.5 | 13.0 | 13.5 | set partner |  |
| 93 | Necropile Robe (14626) | 10.9 |  |  | 2.2 | 13.2 | 12.7 | 13.2 | set partner |  |
| 96 | Wildheart Vest (16706) | 8.6 |  |  | 4.4 | 13.0 | 12.7 | 13.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Imperial Plate Chest (12422) | 9.2 |  |  | 3.1 | 12.3 | 11.9 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 148 | Dreadmist Robe (16700) | 8.0 |  |  | 2.5 | 10.4 | 10.1 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Enchanted Thorium Breastplate (12618) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | guide |  |
| 260 | Dragonscale Breastplate (8367) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 269 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (37 of 1940 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 9.1 |  |  |  | 9.1 | 21.5 | 9.2 | top, guide |  |
| 2 | Slashclaw Bracers (13211) | 4.7 |  |  |  | 4.7 | 17.1 | 4.8 | top, guide |  |
| 3 | Blackmist Armguards (12966) | 4.6 |  |  |  | 4.6 | 17.0 | 4.7 | top, guide |  |
| 4 | Spike Crested Bracers (280061) | 5.9 |  |  |  | 5.9 | 17.0 | 6.0 | top, guide |  |
| 5 | Gargantuan Wristguards (280010) | 5.7 |  |  |  | 5.7 | 15.6 | 5.8 | top, guide |  |
| 6 | Time-Forgotten Bindings (287041) | 2.2 |  |  |  | 2.2 | 14.8 | 2.3 | top |  |
| 7 | Soulforge Bracers (226970) | 11.3 |  |  | 2.5 | 13.7 | 13.2 | 13.8 | top, current |  |
| 8 | Wildheart Bracers (16714) | 8.4 |  |  | 4.4 | 12.9 | 12.5 | 12.9 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Forest Stalker's Bracers (19587) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top, guide |  |
| 10 | Berserker Bracers (19578) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | top, guide |  |
| 11 | Dryad's Wrist Bindings (19595) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 12 | Bindings of Elements (16671) | 5.4 |  |  | 2.6 | 8.0 | 11.6 | 8.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Berserker Bracers (19580) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top |  |
| 14 | Forest Stalker's Bracers (19589) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top |  |
| 15 | Vambraces of the Sadist (13400) | 11.1 |  |  |  | 11.1 | 10.7 | 11.0 | top, guide |  |
| 16 | Blessed Plate Bracers (250590) | 7.1 |  |  | 3.8 | 10.9 | 10.5 | 10.9 | top |  |
| 17 | Lightforge Bracers (16722) | 8.4 |  |  | 2.5 | 10.8 | 10.5 | 10.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Dryad's Wrist Bindings (19596) | 10.4 |  |  |  | 10.4 | 10.0 | 10.5 | top |  |
| 19 | Windtalker's Wristguards (19582) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | top |  |
| 20 | Spitfire Bracers (20481) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | top |  |
| 21 | Blackmaw Bindings (287030) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 22 | Bracers of the Eclipse (18375) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | top |  |
| 23 | Windtalker's Wristguards (19583) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 24 | Necropile Cuffs (14629) | 6.5 |  |  | 2.2 | 8.7 | 8.5 | 8.8 | top |  |
| 25 | Mardenholde Armbands (278570) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 28 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 36 | Dreadmist Bracers (16703) | 6.0 |  |  | 2.5 | 8.5 | 8.2 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Gordok Bracers of Power (18533) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | guide |  |
| 44 | Soulforge Bindings (226977) | 5.7 |  |  | 2.5 | 8.2 | 7.9 | 8.2 | set partner |  |
| 45 | Soulforge Wristguards (226985) | 5.7 |  |  | 2.5 | 8.2 | 7.9 | 8.2 | set partner |  |
| 47 | Beaststalker's Bindings (16681) | 6.1 |  |  | 2.0 | 8.1 | 7.9 | 8.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Shadowcraft Bracers (16710) | 6.0 |  |  | 2.0 | 8.0 | 7.8 | 8.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Black Steel Bindings (22205) | 7.8 |  |  |  | 7.8 | 7.5 | 7.8 | guide |  |
| 67 | Imperial Plate Bracers (12425) | 4.6 |  |  | 3.1 | 7.7 | 7.5 | 7.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Bracers of Valor (16735) | 5.0 |  |  | 2.4 | 7.4 | 7.2 | 7.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Magister's Bindings (16683) | 4.7 |  |  | 2.5 | 7.2 | 7.0 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Bracers (16697) | 4.5 |  |  | 2.5 | 7.0 | 6.8 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 2298 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 9.4 | 4.6 |  |  | 13.9 | 26.2 | 14.1 | top, guide |  |
| 2 | Voone's Vice Grips (13963) | 6.6 |  |  |  | 6.6 | 25.3 | 6.7 | top, guide |  |
| 3 | Stormshroud Gloves (21278) | 9.1 |  |  | 1.0 | 10.1 | 22.5 | 10.2 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 4 | Soulforge Gauntlets (226975) | 19.0 |  |  | 2.5 | 21.5 | 20.8 | 21.5 | top, current |  |
| 5 | Gauntlets of Elements (16672) | 7.4 |  |  | 2.6 | 9.9 | 21.0 | 10.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Dreadmist Wraps (16705) | 5.1 |  |  | 2.5 | 7.6 | 20.0 | 7.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Gauntlets of Accuracy (18349) | 7.5 |  |  |  | 7.5 | 19.9 | 7.6 | top |  |
| 8 | Bloodmail Gauntlets (14615) | 16.2 |  |  | 3.2 | 19.5 | 18.9 | 19.5 | top, guide |  |
| 9 | Compound Gloves (287018) | 6.8 |  |  |  | 6.8 | 19.2 | 6.9 | top |  |
| 10 | Heartflame Gauntlets (280028) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | top, guide |  |
| 11 | Raider Gauntlets (272095) | 17.6 |  |  |  | 17.6 | 16.8 | 17.6 | top |  |
| 12 | Death Grips (18722) | 11.3 |  |  |  | 11.3 | 17.1 | 11.3 | top, guide |  |
| 13 | Raider Gloves (272099) | 16.2 |  |  |  | 16.2 | 15.6 | 16.2 | top |  |
| 14 | Stonerender Gauntlets (17007) | 15.9 |  |  |  | 15.9 | 15.1 | 15.9 | top |  |
| 15 | Timbermaw Brawlers (19049) | 15.7 |  |  |  | 15.7 | 15.0 | 15.7 | top |  |
| 16 | Gordok's Gauntlets (18367) | 15.6 |  |  |  | 15.6 | 15.1 | 15.6 | top, guide |  |
| 17 | Raider Gauntlets (272096) | 15.2 |  |  |  | 15.2 | 14.5 | 15.2 | top |  |
| 18 | Grimm's Packing Gloves (276395) | 2.5 |  |  |  | 2.5 | 15.0 | 2.6 | top |  |
| 19 | Devilsaur Gauntlets (15063) | 13.3 |  |  | 1.7 | 15.0 | 14.5 | 15.0 | top, guide |  |
| 20 | Clutchmother's Guards (286618) | 2.2 |  |  |  | 2.2 | 14.8 | 2.3 | top |  |
| 21 | Gordok's Gloves (18368) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 22 | Raider Gloves (272100) | 14.1 |  |  |  | 14.1 | 13.5 | 14.1 | top |  |
| 23 | Raider Handguards (272101) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 24 | Mourning Handguards (279257) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | top |  |
| 25 | Reiver Claws (13162) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top |  |
| 27 | Sandworm Skin Gloves (20716) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | top |  |
| 28 | Spitfire Gauntlets (20480) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 29 | Brightspark Gloves (18387) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top |  |
| 30 | Vice Grips of the Tiger (9640, suffix 701) | 12.7 |  |  |  | 12.7 | 12.1 | 12.7 | top |  |
| 34 | Gordok's Handguards (18366) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | guide |  |
| 38 | Shadowcraft Gloves (16712) | 10.0 |  |  | 2.0 | 12.0 | 11.6 | 12.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Gauntlets of Valor (16737) | 9.6 |  |  | 2.4 | 12.0 | 11.5 | 12.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Soulforge Handguards (226990) | 9.1 |  |  | 2.5 | 11.6 | 11.2 | 11.6 | set partner |  |
| 52 | Officer's Gloves (250551) | 11.5 |  |  |  | 11.5 | 11.0 | 11.5 | guide |  |
| 61 | Lightforge Gauntlets (16724) | 8.6 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Beaststalker's Gloves (16676) | 9.0 |  |  | 2.0 | 11.0 | 10.6 | 11.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Heavy Thorium Gauntlets (279264) | 10.5 |  |  |  | 10.5 | 10.0 | 10.5 | guide |  |
| 75 | Gloves of the Dawn (19057) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | guide |  |
| 83 | Savage Gladiator Grips (11730) | 10.2 |  |  |  | 10.2 | 9.8 | 10.3 | unvalued: set not in the sim |  |
| 84 | Magister's Gloves (16684) | 7.7 |  |  | 2.5 | 10.2 | 9.8 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Blessed Plate Gauntlet (250588) | 6.2 |  |  | 3.8 | 9.9 | 9.7 | 10.0 | set partner |  |
| 100 | Soulforge Fists (226982) | 7.2 |  |  | 2.5 | 9.7 | 9.4 | 9.7 | set partner |  |
| 111 | Imperial Plate Gauntlets (250589) | 6.2 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 122 | Wildheart Gloves (16717) | 4.5 |  |  | 4.4 | 9.0 | 8.8 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Devout Gloves (16692) | 5.6 |  |  | 2.5 | 8.1 | 7.8 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 2137 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Belt (226971) | 13.7 |  |  | 2.5 | 16.2 | 28.2 | 16.3 | top, guide |  |
| 2 | Ban'thok Sash (11662) | 10.2 |  |  |  | 10.2 | 22.5 | 10.4 | top |  |
| 3 | Marksman's Girdle (22232) | 9.8 |  |  |  | 9.8 | 22.1 | 9.9 | top, guide |  |
| 4 | Lightforge Belt (16723) | 13.6 |  |  | 2.5 | 16.1 | 21.8 | 16.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Brigam Girdle (13142) | 9.0 |  |  |  | 9.0 | 21.3 | 9.1 | top, guide |  |
| 6 | Belt of the Archmage (18405) | 21.2 |  |  |  | 21.2 | 20.5 | 21.2 | top, current |  |
| 7 | Clutch of Andros (13956) | 8.2 |  |  |  | 8.2 | 20.5 | 8.3 | top |  |
| 8 | Vindicator's Belt (272404) | 18.4 |  |  |  | 18.4 | 17.5 | 18.4 | top, guide |  |
| 9 | Defiler's Plate Girdle (20204) | 15.9 |  |  | 2.3 | 18.2 | 17.6 | 18.2 | top |  |
| 10 | Defiler's Lamellar Girdle (20177) | 18.0 |  |  |  | 18.0 | 17.3 | 18.0 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 14.5 |  |  | 2.3 | 16.9 | 16.4 | 16.9 | top |  |
| 12 | Bloodmail Belt (14614) | 13.6 |  |  | 3.2 | 16.9 | 16.3 | 16.9 | top |  |
| 13 | Defiler's Leather Girdle (20190) | 14.4 |  |  | 2.3 | 16.8 | 16.2 | 16.7 | top |  |
| 14 | Defiler's Cloth Girdle (20163) | 15.4 |  |  | 0.3 | 15.7 | 15.2 | 15.7 | top |  |
| 15 | Might of the Timbermaw (19044) | 15.7 |  |  |  | 15.7 | 15.0 | 15.7 | top, guide |  |
| 16 | Defiler's Mail Girdle (20195) | 13.3 |  |  | 2.3 | 15.6 | 15.2 | 15.6 | top |  |
| 17 | Defiler's Lamellar Girdle (20179) | 15.4 |  |  |  | 15.4 | 14.8 | 15.4 | top |  |
| 18 | Blessed Plate Belt (250592) | 11.0 |  |  | 3.8 | 14.8 | 14.3 | 14.8 | top |  |
| 19 | Warpwood Binding (18393) | 14.7 |  |  |  | 14.7 | 14.3 | 14.7 | top, guide |  |
| 20 | Omokk's Girth Restrainer (13959) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 21 | Girdle of Insight (18504) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 22 | Verek's Leash (22242) | 13.9 |  |  |  | 13.9 | 13.3 | 13.9 | top |  |
| 23 | Defiler's Lizardhide Girdle (20171) | 13.2 |  |  | 0.3 | 13.5 | 13.1 | 13.5 | top |  |
| 24 | Den Champion's Binding (287032) | 13.4 |  |  |  | 13.4 | 12.7 | 13.4 | top, guide |  |
| 25 | Soulforge Cord (226978) | 10.8 |  |  | 2.5 | 13.3 | 12.9 | 13.3 | set partner |  |
| 29 | Cord of Elements (16673) | 10.3 |  |  | 2.6 | 12.8 | 12.4 | 12.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Beaststalker's Belt (16680) | 10.8 |  |  | 2.0 | 12.7 | 12.3 | 12.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Magister's Belt (16685) | 10.0 |  |  | 2.5 | 12.5 | 12.1 | 12.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Soulforge Waistguard (226986) | 9.8 |  |  | 2.5 | 12.3 | 11.9 | 12.3 | set partner |  |
| 36 | Belt of Valor (16736) | 9.8 |  |  | 2.4 | 12.2 | 11.7 | 12.2 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Belt (16713) | 10.0 |  |  | 2.0 | 12.0 | 11.6 | 12.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Wildheart Belt (16716) | 7.5 |  |  | 4.4 | 11.9 | 11.6 | 11.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Dreadmist Belt (16702) | 8.7 |  |  | 2.5 | 11.2 | 10.8 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Officer's Waistguard (250571) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | guide |  |
| 67 | Devout Belt (16696) | 8.2 |  |  | 2.5 | 10.7 | 10.4 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Girdle of the Dawn (19051) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | guide |  |
| 101 | Imperial Plate Belt (12424) | 6.1 |  |  | 3.1 | 9.2 | 8.9 | 9.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 119 | Elemental Plate Girdle of Arcane Resistance (18529, suffix 1316) | 8.5 |  |  |  | 8.5 | 8.0 | 8.5 | guide |  |

## legs (38 of 2598 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 25.0 |  |  |  | 25.0 | 49.3 | 25.2 | top, guide |  |
| 2 | Outrider's Plate Legguards (22651) | 23.4 |  |  |  | 23.4 | 35.2 | 23.6 | top, guide |  |
| 3 | Outrider's Chain Leggings (22673) | 23.2 |  |  |  | 23.2 | 35.1 | 23.3 | top |  |
| 4 | Pristine Scorpid Leggings (252606) | 31.6 |  |  |  | 31.6 | 30.4 | 31.7 | top, current |  |
| 5 | Ironfeather Leggings (252486) | 28.9 |  |  |  | 28.9 | 27.8 | 28.9 | top, guide |  |
| 6 | Outrider's Lizardhide Pants (22741) | 26.8 |  |  |  | 26.8 | 25.6 | 26.8 | top |  |
| 7 | Blademaster Leggings (12963) | 13.9 |  |  |  | 13.9 | 26.0 | 14.0 | top, guide |  |
| 8 | Plaguehound Leggings (18736) | 13.6 |  |  |  | 13.6 | 25.8 | 13.7 | top, guide |  |
| 9 | Cloudkeeper Legplates (14554) | 18.0 | 7.3 |  |  | 25.3 | 24.5 | 25.3 | top, guide |  |
| 10 | Magister's Leggings (16687) | 9.7 |  |  | 2.5 | 12.2 | 23.1 | 12.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Handcrafted Mastersmith Leggings (13498) | 22.7 |  |  |  | 22.7 | 22.4 | 22.7 | top, guide |  |
| 12 | Outrider's Mail Leggings (22676) | 22.0 |  |  |  | 22.0 | 21.2 | 22.0 | top |  |
| 13 | Soulforge Legplates (226972) | 19.4 |  |  | 2.5 | 21.9 | 21.0 | 21.9 | top |  |
| 14 | Defias Enforcer's Legguards (276746) | 9.4 |  |  |  | 9.4 | 21.7 | 9.5 | top, unvalued: set not in the sim |  |
| 15 | Warbear Woolies (15065) | 20.7 |  |  |  | 20.7 | 19.8 | 20.7 | top, guide |  |
| 16 | Bloodmail Legguards (14612) | 17.2 |  |  | 3.2 | 20.4 | 19.7 | 20.4 | top |  |
| 17 | Lightforge Legplates (16728) | 17.4 |  |  | 2.5 | 19.8 | 19.1 | 19.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Azerothium Legplates (279265) | 19.4 |  |  |  | 19.4 | 18.5 | 19.4 | top, guide |  |
| 19 | Outrider's Leather Pants (22740) | 19.3 |  |  |  | 19.3 | 18.7 | 19.3 | top |  |
| 20 | Legguards of the Chromatic Defier (12903) | 19.0 |  |  |  | 19.0 | 18.3 | 19.0 | top |  |
| 21 | Devilsaur Leggings (15062) | 17.0 |  |  | 1.7 | 18.7 | 18.0 | 18.7 | top, guide |  |
| 22 | Outrider's Silk Leggings (22747) | 18.6 |  |  |  | 18.6 | 17.8 | 18.6 | top |  |
| 23 | Red Dragonscale Leggings (252603) | 18.5 |  |  |  | 18.5 | 17.8 | 18.6 | top |  |
| 24 | Wildheart Kilt (16719) | 14.0 |  |  | 4.4 | 18.5 | 17.9 | 18.5 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Beaststalker's Pants (16678) | 16.3 |  |  | 2.0 | 18.3 | 17.7 | 18.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Legplates of Valor (16732) | 15.7 |  |  | 2.4 | 18.1 | 17.4 | 18.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Stormshroud Pants (15057) | 14.8 |  |  | 1.0 | 15.9 | 15.5 | 15.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Soulforge Legguards (226988) | 12.7 |  |  | 2.5 | 15.2 | 14.6 | 15.2 | set partner |  |
| 64 | Kilt of Elements (16668) | 11.2 |  |  | 2.6 | 13.7 | 13.3 | 13.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Savage Gladiator Leggings (11728) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | unvalued: set not in the sim |  |
| 78 | Blessed Plate Leggings (250591) | 9.5 |  |  | 3.8 | 13.2 | 12.8 | 13.3 | set partner |  |
| 93 | Dreadmist Leggings (16699) | 10.0 |  |  | 2.5 | 12.5 | 12.1 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Soulforge Leggings (226980) | 9.9 |  |  | 2.5 | 12.3 | 11.9 | 12.4 | set partner |  |
| 101 | Imperial Plate Leggings (12429) | 9.2 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 104 | Necropile Leggings (14632) | 9.9 |  |  | 2.2 | 12.2 | 11.7 | 12.2 | set partner |  |
| 105 | Shadowcraft Pants (16709) | 10.2 |  |  | 2.0 | 12.1 | 11.8 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Skirt (16694) | 8.6 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Krol'dok Warplate Legplates (287013) | 4.5 |  |  |  | 4.5 | 4.3 | 4.5 | unvalued: set not in the sim |  |

## feet (47 of 2169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 12.6 |  |  | 3.2 | 15.9 | 28.0 | 16.0 | top, guide |  |
| 2 | Windreaver Greaves (13967) | 10.7 |  |  |  | 10.7 | 22.9 | 10.8 | top, guide |  |
| 3 | Greaves of Withering Despair (22240) | 9.8 |  |  |  | 9.8 | 22.1 | 10.0 | top, guide |  |
| 4 | Kayser's Boots of Precision (22231) | 9.6 |  |  |  | 9.6 | 21.8 | 9.7 | top, guide |  |
| 5 | Furbolg Berserker's Boots (287033) | 18.9 |  |  |  | 18.9 | 18.8 | 18.9 | top, guide |  |
| 6 | Soulforge Warboots (226974) | 15.4 |  |  | 2.5 | 17.9 | 17.2 | 17.9 | top, current |  |
| 7 | Depleted Thorium Sabatons (279263) | 16.1 |  |  |  | 16.1 | 15.4 | 16.2 | top, guide |  |
| 8 | Shadowcraft Boots (16711) | 8.9 |  |  | 2.0 | 10.9 | 14.4 | 11.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Defiler's Lamellar Greaves (20181) | 14.1 |  |  |  | 14.1 | 13.5 | 14.2 | top |  |
| 10 | Defiler's Plate Greaves (20208) | 11.7 |  |  | 2.3 | 14.1 | 13.6 | 14.1 | top |  |
| 11 | Death Knight Sabatons (18692) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top, guide |  |
| 12 | Drudge Boots (21532) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | top |  |
| 13 | Dragonrider Boots (18102) | 12.8 |  |  |  | 12.8 | 12.2 | 12.8 | top |  |
| 14 | Blessed Plate Boots (250587) | 8.9 |  |  | 3.8 | 12.7 | 12.3 | 12.7 | top |  |
| 15 | Lavawalker Greaves (13527) | 6.5 |  |  |  | 6.5 | 12.5 | 6.6 | top |  |
| 16 | Omnicast Boots (11822) | 12.4 |  |  |  | 12.4 | 11.9 | 12.5 | top |  |
| 17 | Hippogryph Hide Boots (260185) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | top, guide |  |
| 18 | Apprentice's Protective Treads (280078) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 19 | Masterwork Boots of the Tiger (10270, suffix 708) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 20 | Supreme Shoes of the Tiger (15435, suffix 708) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 21 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 22 | Dunestalker's Boots (20715) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 23 | Battlechaser's Greaves (12555) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 24 | Boots of Elements (16670) | 9.2 |  |  | 2.6 | 11.8 | 11.5 | 11.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Entrenching Boots (22270) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | top |  |
| 29 | Necropile Boots (14631) | 9.2 |  |  | 2.2 | 11.4 | 11.0 | 11.4 | set partner |  |
| 30 | Beaststalker's Boots (16675) | 9.4 |  |  | 2.0 | 11.4 | 11.1 | 11.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Defiler's Chain Greaves (20154) | 9.0 |  |  | 2.3 | 11.3 | 11.0 | 11.3 | set partner |  |
| 32 | Defiler's Mail Greaves (20199) | 9.0 |  |  | 2.3 | 11.3 | 11.0 | 11.3 | set partner |  |
| 45 | Magister's Boots (16682) | 8.5 |  |  | 2.5 | 11.0 | 10.6 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defiler's Leather Boots (20186) | 8.4 |  |  | 2.3 | 10.7 | 10.4 | 10.7 | set partner |  |
| 50 | Soulforge Sabatons (226991) | 8.2 |  |  | 2.5 | 10.7 | 10.3 | 10.7 | set partner |  |
| 51 | Sapphiron's Scale Boots (13070) | 10.6 |  |  |  | 10.6 | 10.2 | 10.7 | guide |  |
| 54 | Savage Gladiator Greaves (11731) | 10.5 |  |  |  | 10.5 | 10.1 | 10.6 | unvalued: set not in the sim |  |
| 67 | Soulforge Treads (226983) | 7.5 |  |  | 2.5 | 10.0 | 9.7 | 10.0 | set partner |  |
| 72 | Imperial Plate Boots (12426) | 6.6 |  |  | 3.1 | 9.8 | 9.4 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Defiler's Lizardhide Boots (20167) | 9.4 |  |  | 0.3 | 9.7 | 9.4 | 9.8 | set partner |  |
| 89 | Clutchlord's Stompers (275627) | 9.4 |  |  |  | 9.4 | 8.9 | 9.4 | guide |  |
| 90 | Wildheart Boots (16715) | 4.9 |  |  | 4.4 | 9.4 | 9.2 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Boots of Valor (16734) | 7.0 |  |  | 2.4 | 9.3 | 9.0 | 9.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Sandals (16704) | 6.6 |  |  | 2.5 | 9.1 | 8.8 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defiler's Cloth Boots (20159) | 8.1 |  |  | 0.3 | 8.5 | 8.1 | 8.5 | set partner |  |
| 111 | Lightforge Boots (16725) | 5.9 |  |  | 2.5 | 8.4 | 8.1 | 8.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Goregasher Stompers (275624) | 7.8 |  |  |  | 7.8 | 7.4 | 7.8 | guide |  |
| 130 | Devout Sandals (16691) | 5.2 |  |  | 2.5 | 7.7 | 7.5 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Defias Enforcer's Prowlers (287021) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | unvalued: set not in the sim |  |
| 186 | Stormcloth Boots (10039) | 3.7 |  |  |  | 3.7 | 3.5 | 3.7 | unvalued: set not in the sim |  |

## finger (30 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 12.3 |  |  |  | 12.3 | 24.5 | 12.4 | top, current |  |
| 2 | Channeler's Ring (272406) | 9.9 |  |  |  | 9.9 | 22.1 | 10.0 | top, current |  |
| 3 | Cutthroat's Signet (272408) | 7.4 |  |  |  | 7.4 | 19.8 | 7.5 | top, guide |  |
| 4 | Rune Band of Wizardry (22339) | 7.3 |  |  |  | 7.3 | 19.7 | 7.4 | top, guide |  |
| 5 | Blackstone Ring (17713) | 5.9 |  |  |  | 5.9 | 18.3 | 6.0 | top, guide |  |
| 6 | Tarnished Elven Ring (18500) | 5.5 |  |  |  | 5.5 | 18.0 | 5.6 | top, guide |  |
| 7 | Ring of Demonic Guile (18314) | 4.9 |  |  |  | 4.9 | 17.3 | 5.0 | top, guide |  |
| 8 | Venomvessel Ring (280015) | 2.3 |  |  |  | 2.3 | 16.1 | 2.4 | top, guide |  |
| 9 | Signet of the Soulless Rider (284102) | 7.5 |  |  |  | 7.5 | 13.4 | 7.5 | top, unvalued: set not in the sim |  |
| 10 | Don Mauricio's Band of Domination (22433) | 12.3 |  |  |  | 12.3 | 12.0 | 12.4 | top, guide |  |
| 11 | Magus Ring (13283) | 5.0 |  |  |  | 5.0 | 11.1 | 5.1 | top |  |
| 12 | Engraved Band (260219) | 10.4 |  |  |  | 10.4 | 9.9 | 10.3 | top, guide |  |
| 13 | Legionnaire's Band (19510) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top |  |
| 14 | Painweaver Band (13098) | 10.1 |  |  |  | 10.1 | 9.9 | 10.1 | top, guide |  |
| 15 | Eye of Orgrimmar (12545) | 10.0 |  |  |  | 10.0 | 9.5 | 10.0 | top |  |
| 16 | Jereman's Bauble (275738) | 9.7 |  |  |  | 9.7 | 9.3 | 9.8 | top |  |
| 17 | Band of the Damned (276073) | 9.7 |  |  |  | 9.7 | 9.3 | 9.8 | top |  |
| 18 | Maiden's Circle (13001) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | top |  |
| 19 | Amalgam's Band (22326) | 9.6 |  |  |  | 9.6 | 9.3 | 9.5 | top |  |
| 20 | Opal Ring of the Tiger (11980, suffix 699) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 21 | Prismatic Band of the Tiger (12017, suffix 698) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top |  |
| 22 | Seal of Rivendare (13345) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top |  |
| 23 | Peridot Circle of the Tiger (11979, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 24 | Vermilion Band of the Tiger (11992, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 25 | Granite Ring of the Tiger (12005, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 26 | Jungle Ring of the Tiger (12016, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 27 | Blood of the Martyr (17045) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 28 | Deep Rooted Ring (19109) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 29 | Myrmidon's Signet (2246) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 124 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 7.4 | 7.9 |  |  | 15.3 | 15.2 | 15.3 | top, current | yes |
| 3 | Smolderweb's Eye (13213) | 1.7 |  |  |  | 1.7 | 14.3 | 1.8 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 13.7 |  |  | 13.7 | 13.7 | 13.7 | top, guide |  |
| 5 | Rune of the Guard Captain (19120) | 3.9 |  |  |  | 3.9 | 12.6 | 4.0 | top, guide |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 12.5 |  |  | 12.5 | 12.5 | 12.5 | top, guide |  |
| 7 | Hand of Justice (11815) | 2.4 | 10.1 |  |  | 12.5 | 12.3 | 12.5 | top, guide |  |
| 8 | Adaptive Combat Assistant (272437) | 11.4 | 0.5 |  |  | 11.9 | 12.3 | 12.0 | top, guide |  |
| 9 | Weakness Analyzer (272438) | 7.4 | 3.2 |  |  | 10.6 | 10.3 | 10.6 | top |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | top |  |
| 11 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 7.1 | 0.9 | top, guide: unmodelled use |  |
| 12 | Jewel of the Guard Captain (270225) | 7.0 |  |  |  | 7.0 | 6.8 | 7.0 | top, guide |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 14 | Behemoth Bones (280065) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 16 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 17 | Counterattack Lodestone (18537) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide |  |
| 18 | Lucky Shovelnose Tuft (280060) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | top, guide |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 20 | Bolt's Charged Eyeball (280032) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 21 | Scalding Flamehoof (280074) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 22 | Vigilance Charm (18370) | 4.7 |  |  |  | 4.7 | 4.5 | 4.7 | top, guide |  |
| 23 | Zarla's Snack Pouch (276744) | 4.5 |  |  |  | 4.5 | 4.3 | 4.6 | top |  |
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
| 95 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (60 of 1436 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destiny (647) | 4.7 | 46.1 |  |  | 50.8 | 50.6 | 50.8 | top, top two-hand, current | yes |
| 2 | Blackblade of Shahram (12592) | 0.0 | 22.9 | 13.6 |  | 36.4 | 36.4 | 36.4 | top, top two-hand, guide |  |
| 3 | The Blackrock Slicer (13285) | 0.0 | 30.4 | 5.7 |  | 36.1 | 36.1 | 36.1 | top, top two-hand, guide |  |
| 4 | Arcanite Champion (12790) | 0.0 | 43.0 | -7.5 |  | 35.5 | 35.5 | 35.5 | top, top two-hand, guide |  |
| 5 | Brain Hacker (1263) | 8.0 | 18.4 | 5.4 |  | 31.8 | 31.6 | 31.8 | top, top two-hand, guide |  |
| 6 | The Unstoppable Force (19323) | 24.0 |  | 6.5 |  | 30.5 | 29.7 | 30.5 | top, top two-hand, guide: unmodelled chance on hit |  |
| 7 | Flameslash Crescent (280056) | 21.5 |  | -9.8 |  | 11.8 | 29.9 | 11.9 | top, top two-hand, guide |  |
| 8 | Blackhand Doomsaw (12583) | 0.0 | 29.8 | -1.3 |  | 28.5 | 28.5 | 28.5 | top, top two-hand, guide |  |
| 9 | Demonshear (13348) | 0.0 | 16.5 | 6.5 |  | 22.9 | 22.9 | 22.9 | top, top two-hand, guide |  |
| 10 | Taran Icebreaker (2915) | 0.5 | 22.3 | -0.7 |  | 22.2 | 22.2 | 22.2 | top, top two-hand, guide |  |
| 11 | Stormcarver (250617) | 20.7 |  | 0.0 |  | 20.8 | 19.8 | 20.8 | top, top two-hand, guide |  |
| 12 | Arcanite Reaper (12784) | 12.8 |  | 6.7 |  | 19.5 | 18.9 | 19.5 | top, guide |  |
| 13 | Seeping Willow (12969) | 0.0 | 18.4 | -0.4 |  | 18.0 | 18.0 | 18.0 | top |  |
| 14 | Tuskblade Halberd (280059) | 26.8 |  | -9.8 |  | 17.0 | 17.5 | 17.1 | top |  |
| 15 | Beastslayer's Trident (279910) | 12.7 |  | -17.0 |  | -4.3 | 15.5 | -4.1 | top |  |
| 16 | Warblade of Caer Darrow (13982) | 0.0 | 29.0 | -13.8 |  | 15.1 | 15.1 | 15.1 | top |  |
| 17 | Runeblade of Baron Rivendare (13505) | 0.0 | -0.0 | 15.0 |  | 15.0 | 15.0 | 15.0 | top |  |
| 18 | Hammer of the Titans (12796) | 7.1 |  | 7.0 |  | 14.1 | 13.8 | 14.1 | top, guide: unmodelled chance on hit |  |
| 19 | Ice Barbed Spear (19106) | 15.0 |  | -1.0 |  | 14.1 | 13.5 | 14.1 | top |  |
| 20 | Enchanted Battlehammer (12776) | 3.4 |  | -16.8 |  | -13.4 | 11.8 | -13.2 | top |  |
| 21 | Legionite Glaive (250619) | 18.5 |  | -19.3 |  | -0.8 | 11.1 | -0.7 | guide |  |
| 22 | Brutehammer of Magic (15267, suffix 990707) | 32.1 |  | -21.7 |  | 10.4 | 9.1 | 10.5 | top |  |
| 23 | Flame Wrath (11809) | 5.4 | 33.8 | -28.9 |  | 10.4 | 10.1 | 10.4 | top |  |
| 26 | Treant's Bane (18538) | 19.9 | 9.5 | -21.4 |  | 8.1 | 7.5 | 8.1 | guide |  |
| 36 | Malown's Slam (13393) | 0.0 |  | 1.6 |  | 1.6 | 1.6 | 1.6 | guide: unmodelled chance on hit |  |
| 49 | Bonecrusher (18420) | 19.8 |  | -25.8 |  | -6.0 | -6.8 | -6.1 | guide |  |
| 62 | Dark Iron Pulverizer (11608) | 0.0 |  | -14.4 |  | -14.4 | -14.4 | -14.4 | unvalued: unmodelled chance on hit |  |
| 72 | Blade of Hanna (2801) | 0.0 | 19.3 | -39.7 |  | -20.4 | -20.4 | -20.4 | guide |  |
| 75 | Stoneslayer (9418) | 0.0 |  | -21.8 |  | -21.8 | -21.8 | -21.8 | guide: unmodelled chance on hit |  |
| 87 | Darkspear (12802) | 0.0 |  | -25.4 |  | -25.4 | -25.4 | -25.4 | unvalued: unmodelled chance on hit |  |
| 89 | Blight (7959) | 0.0 |  | -25.8 |  | -25.8 | -25.8 | -25.8 | unvalued: unmodelled chance on hit |  |
| 92 | Manual Crowd Pummeler (9449) | 9.5 | 72.7 | -109.0 |  | -26.7 | -27.2 | -26.7 | guide |  |
| 95 | Princess Theradras' Scepter (17766) | 0.0 |  | -27.4 |  | -27.4 | -27.4 | -27.4 | unvalued: unmodelled chance on hit |  |
| 100 | Truesilver Champion (7960) | 0.0 |  | -31.3 |  | -31.3 | -31.3 | -31.3 | unvalued: unmodelled chance on hit |  |
| 101 | The Judge's Gavel (12528) | 0.0 |  | -31.3 |  | -31.3 | -31.3 | -31.3 | unvalued: unmodelled chance on hit |  |
| 116 | Bleakwood Hew (12769) | 5.4 |  | -51.2 |  | -45.8 | -46.1 | -45.8 | unvalued: unmodelled chance on hit |  |
| 117 | Dark Iron Sunderer (11607) | 0.0 |  | -46.3 |  | -46.3 | -46.3 | -46.3 | unvalued: unmodelled chance on hit |  |
| 120 | Smoldering Claw (12243) | 0.0 |  | -47.5 |  | -47.5 | -47.5 | -47.5 | unvalued: unmodelled chance on hit |  |
| 121 | Sprinter's Sword (18410) | 0.0 |  | -53.1 |  | -53.1 | -53.1 | -53.1 | unvalued: unmodelled chance on hit |  |
| 127 | Ironfoe (11684) | 0.0 | 56.4 | -136.1 |  | -79.6 | -79.6 | -79.6 | top one-hand |  |
| 128 | Thrash Blade (17705) | 0.0 | 43.7 | -139.0 |  | -95.4 | -95.4 | -95.4 | top one-hand |  |
| 129 | Teebu's Blazing Longsword (1728) | 0.0 | 7.7 | -108.3 |  | -100.6 | -100.6 | -100.6 | top one-hand |  |
| 130 | Greenhammer (279261) | 5.2 |  | -126.5 |  | -121.3 | -108.8 | -121.2 | top one-hand |  |
| 131 | Ironwood Blade (279259) | 5.9 |  | -128.6 |  | -122.7 | -110.3 | -122.6 | top one-hand |  |
| 132 | Axe of the Deep Woods (811) | 0.0 | 12.9 | -124.7 |  | -111.8 | -111.8 | -111.8 | top one-hand |  |
| 133 | Krol Blade (2244) | 10.9 |  | -124.9 |  | -114.0 | -114.3 | -114.0 | top one-hand |  |
| 134 | Dal'Rend's Sacred Charge (12940) | 9.3 |  | -123.6 |  | -114.3 | -114.5 | -114.3 | top one-hand |  |
| 135 | Frostbite (19103) | 7.1 |  | -123.1 |  | -116.0 | -116.4 | -116.0 | top one-hand |  |
| 136 | Holy War Sword of Magic (15221, suffix 990634) | 27.4 |  | -144.6 |  | -117.3 | -118.4 | -117.2 | top one-hand |  |
| 137 | Iceblade Hacker (13952) | 0.0 | 66.8 | -184.4 |  | -117.5 | -117.5 | -117.5 | top one-hand |  |
| 138 | Sword of Zeal (6622) | 0.0 | 3.9 | -121.8 |  | -117.9 | -117.9 | -117.9 | top one-hand |  |
| 146 | Blade of Senseless Slaughter (284101) | 7.0 |  | -127.5 |  | -120.6 | -120.9 | -120.6 | unvalued: set not in the sim |  |
| 159 | Demonfork (12621) | 0.0 |  | -127.6 |  | -127.6 | -127.6 | -127.6 | unvalued: unmodelled chance on hit |  |
| 201 | Serenity (12781) | 0.0 |  | -139.7 |  | -139.7 | -139.7 | -139.7 | unvalued: unmodelled chance on hit |  |
| 239 | Silent Fang (13953) | 0.0 |  | -149.2 |  | -149.2 | -149.2 | -149.2 | unvalued: unmodelled chance on hit |  |
| 261 | Fist of the Damned (10804) | 0.0 |  | -157.7 |  | -157.7 | -157.7 | -157.7 | unvalued: unmodelled chance on hit |  |
| 265 | Fist of Stone (17733) | 0.4 |  | -161.0 |  | -160.5 | -160.6 | -160.5 | unvalued: unmodelled chance on hit |  |
| 266 | Fist of Stone (17943) | 0.0 |  | -161.0 |  | -161.0 | -161.0 | -161.0 | unvalued: unmodelled chance on hit |  |
| 268 | Jang'thraze the Protector (9380) | 0.0 |  | -162.3 |  | -162.3 | -162.3 | -162.3 | unvalued: unmodelled use, chance on hit |  |
| 269 | Jang'thraze the Protector (11086) | 0.0 |  | -162.3 |  | -162.3 | -162.3 | -162.3 | unvalued: unmodelled use, chance on hit |  |

## offhand (27 of 2044 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.5 |  |  |  | 6.5 | 18.8 | 6.6 | top, top shield |  |
| 2 | Scepter of Interminable Focus (22329) | 10.8 |  |  |  | 10.8 | 16.9 | 10.9 | top, top held |  |
| 3 | Skull of Burning Shadows (13524) | 1.7 |  |  |  | 1.7 | 14.3 | 1.8 | top, top held |  |
| 4 | Cloud Stone (17737) | 3.9 |  |  |  | 3.9 | 13.9 | 4.0 | top, top held |  |
| 5 | Obsidian Bauble (18316) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top, top held |  |
| 6 | Therazane's Touch (19315) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top, top held |  |
| 7 | Evergreen Shield (279262) | 11.3 |  |  |  | 11.3 | 11.0 | 11.4 | top, top shield |  |
| 8 | Blackskull Shield (1169) | 10.5 |  |  |  | 10.5 | 10.9 | 10.6 | top, top shield |  |
| 9 | Tome of the Lost (22253) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | top, top held |  |
| 10 | Tome of Knowledge (13385) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | top, top held |  |
| 11 | Rhombeard Protector (13205) | 9.5 |  |  |  | 9.5 | 9.0 | 9.5 | top, top shield |  |
| 12 | Triumphant Shield of the Tiger (15687, suffix 699) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top, top shield |  |
| 13 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top, top held |  |
| 14 | Master's Rod of the Tiger (15942, suffix 699) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top, top held |  |
| 15 | Eternal Rod of the Tiger (15989, suffix 699) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top, top held |  |
| 16 | Mercurial Guard of the Tiger (10158, suffix 698) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top, top shield |  |
| 17 | Masterwork Shield of the Tiger (10271, suffix 698) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top, top shield |  |
| 18 | Hyperion Shield of the Tiger (10367, suffix 698) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top, top shield |  |
| 19 | Exalted Shield of the Tiger (14982, suffix 698) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top, top shield |  |
| 20 | Dreadguard's Protector (18756) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top, top shield |  |
| 21 | Spirit of Aquementas (11904) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top, top held |  |
| 22 | Demon Guard of the Tiger (10366, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top shield |  |
| 27 | Bonecaster's Star of the Tiger (15986, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 28 | Astral Orb of the Tiger (15987, suffix 696) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top, top held |  |
| 74 | Book of the Dead (13353) | 5.8 |  |  |  | 5.8 | 5.5 | 5.8 | unvalued: unmodelled use |  |
| 132 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 152 | Lapidis Tankard of Tidesippe (4696) | -4.2 |  |  |  | -4.2 | -4.0 | -4.2 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 2 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, current |  |
| 8 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Steadfast Libram (279247) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |

