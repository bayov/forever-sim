# Shortlist: ret

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ce45a7c15ec70815a2bf`, in 3m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.0% (above 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 10.3295, Crit 7.0863, Hit 1.7957, Strength 0.4787, SpellPower 0.4162, SpellDamage 0.4162
- below 8% hit: Hit 14.0387, Expertise 10.4958, Crit 7.0675, Strength 0.4552, SpellPower 0.3972, SpellDamage 0.3972
- above 8% hit: Expertise 10.3295, Crit 7.0863, Hit 1.7957, Strength 0.4787, SpellPower 0.4162, SpellDamage 0.4162

## head (38 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 26.4 |  |  |  | 26.4 | 50.4 | 26.4 | top, current | yes |
| 2 | Stalwart Helm (250599) | 25.1 |  |  |  | 25.1 | 48.6 | 25.1 | top, guide |  |
| 3 | Mask of the Unforgiven (13404) | 11.2 |  |  |  | 11.2 | 35.6 | 11.2 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 14.2 |  |  |  | 14.2 | 32.0 | 14.2 | top, guide |  |
| 5 | Blue Dragonscale Helm (252604) | 18.0 |  |  |  | 18.0 | 29.5 | 18.0 | top, guide |  |
| 6 | Soulforge Greathelm (226976) | 26.8 |  |  | 2.5 | 29.3 | 28.3 | 29.3 | top, guide |  |
| 7 | Helm of the Executioner (22411) | 10.8 |  |  |  | 10.8 | 28.7 | 10.8 | top, guide |  |
| 8 | Spellweaver's Turban (22267) | 15.5 |  |  |  | 15.5 | 27.1 | 15.5 | top, guide |  |
| 9 | Black Dragonscale Helm (252605) | 26.8 |  |  |  | 26.8 | 26.1 | 26.8 | top, guide |  |
| 10 | Eye of Rend (12587) | 19.4 |  |  |  | 19.4 | 25.1 | 19.4 | top, guide |  |
| 11 | Chief Architect's Monocle (11839) | 10.0 |  |  |  | 10.0 | 21.8 | 10.0 | top |  |
| 12 | Carrion Scorpid Helm (18479) | 9.8 |  |  |  | 9.8 | 21.7 | 9.8 | top |  |
| 13 | Braincage (12549) | 8.5 |  |  |  | 8.5 | 20.4 | 8.5 | top |  |
| 14 | Soulforge Crown (226981) | 17.8 |  |  | 2.5 | 20.3 | 19.8 | 20.3 | top |  |
| 15 | Outlaw's Collar (279253) | 19.2 |  |  |  | 19.2 | 19.0 | 19.2 | top, guide |  |
| 16 | Blessed Plate Helm (250593) | 15.1 |  |  | 3.8 | 19.0 | 18.2 | 19.0 | top |  |
| 17 | Coif of Elements (16667) | 16.3 |  |  | 2.6 | 18.9 | 18.2 | 18.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Tattered Leather Hood (18698) | 6.3 |  |  |  | 6.3 | 18.4 | 6.3 | top |  |
| 19 | Backwood Helm (18421) | 17.5 |  |  |  | 17.5 | 17.2 | 17.5 | top |  |
| 20 | Ragefury Eyepatch (11735) | 17.4 |  |  |  | 17.4 | 17.2 | 17.4 | top |  |
| 21 | Magister's Crown (16686) | 14.7 |  |  | 2.5 | 17.2 | 16.5 | 17.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Foreman's Head Protector (22223) | 17.1 |  |  |  | 17.1 | 16.3 | 17.1 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 17.1 |  |  |  | 17.1 | 16.9 | 17.1 | top, unvalued: set not in the sim |  |
| 24 | Lightforge Helm (16727) | 14.2 |  |  | 2.5 | 16.7 | 16.1 | 16.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Dreadmist Mask (16698) | 13.9 |  |  | 2.5 | 16.4 | 15.7 | 16.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | The Postmaster's Band (13390) | 14.7 |  |  | 1.6 | 16.4 | 15.7 | 16.4 | top |  |
| 27 | Wildheart Cowl (16720) | 11.8 |  |  | 4.5 | 16.3 | 15.8 | 16.3 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Living Crown (252561) | 16.2 |  |  |  | 16.2 | 15.5 | 16.2 | top |  |
| 38 | Soulforge Faceguard (226989) | 12.5 |  |  | 2.5 | 15.1 | 14.5 | 15.1 | set partner |  |
| 58 | Beaststalker's Cap (16677) | 12.0 |  |  | 2.0 | 14.0 | 13.7 | 14.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Helm of Valor (16731) | 11.4 |  |  | 2.4 | 13.8 | 13.3 | 13.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Devout Crown (16693) | 11.2 |  |  | 2.5 | 13.7 | 13.2 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Shadowcraft Cap (16707) | 10.7 |  |  | 2.0 | 12.7 | 12.4 | 12.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Imperial Plate Helm (12427) | 9.3 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 128 | Savage Gladiator Helm (11729) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | unvalued: set not in the sim |  |
| 149 | Enchanted Thorium Helm (12620) | 6.7 |  |  |  | 6.7 | 6.4 | 6.7 | guide |  |
| 197 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 198 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Star of Mystaria (12103) | 4.9 |  |  |  | 4.9 | 20.7 | 4.9 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 8.4 |  |  |  | 8.4 | 20.4 | 8.4 | top, guide |  |
| 3 | Beads of Ogre Might (22150) | 6.9 |  |  |  | 6.9 | 18.9 | 6.9 | top, guide |  |
| 4 | Horn of Ve'han (275736) | 2.7 |  |  |  | 2.7 | 18.6 | 2.7 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 5.3 |  |  |  | 5.3 | 17.5 | 5.3 | top |  |
| 6 | Sentimental Locket (276740) | 5.1 |  |  |  | 5.1 | 17.2 | 5.1 | top, guide |  |
| 7 | Everstaring Abomination Eye (284097) | 2.3 |  |  |  | 2.3 | 14.5 | 2.3 | top |  |
| 8 | Mark of Fordring (15411) | 12.3 |  |  |  | 12.3 | 12.0 | 12.3 | top, current |  |
| 9 | Amulet of the Darkmoon (19491) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top, guide |  |
| 10 | Lady Maye's Pendant (14558) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top, guide |  |
| 11 | Emberfury Talisman (12929) | 9.9 |  |  |  | 9.9 | 9.7 | 9.9 | top, guide |  |
| 12 | Tempest Talisman (18317) | 9.9 |  |  |  | 9.9 | 9.7 | 9.9 | top, guide |  |
| 13 | Orb of the Darkmoon (19426) | 9.6 |  |  |  | 9.6 | 9.1 | 9.6 | top |  |
| 14 | Beads of Ogre Mojo (22149) | 9.6 |  |  |  | 9.6 | 9.1 | 9.6 | top |  |
| 15 | Demon Worshipper's Necklace (287035) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top |  |
| 16 | Prismatic Pendant of the Tiger (12048, suffix 698) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top |  |
| 17 | Archlight Talisman (15856) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 18 | Jeweled Amulet of Cainwyn (1443) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 19 | Vermilion Necklace of the Tiger (12027, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 20 | Granite Necklace of the Tiger (12036, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 21 | Museum Keeper's Chain (281636) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | top |  |
| 22 | Jungle Necklace of the Gorilla (12046, suffix 951) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 23 | Conqueror's Pendant (270126) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 27 | Marble Necklace of the Tiger (12034, suffix 693) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 28 | Obsidian Pendant of the Tiger (12035, suffix 693) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 82 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 83 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 86 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (44 of 2170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Truestrike Shoulders (12927) | 7.9 |  |  |  | 7.9 | 26.0 | 7.9 | top, guide |  |
| 2 | Soulforge Spaulders (226969) | 22.4 |  |  | 2.5 | 25.0 | 24.5 | 25.0 | top, current |  |
| 3 | Lightforge Spaulders (16729) | 11.5 |  |  | 2.5 | 14.0 | 24.6 | 14.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Wyrmhide Spaulders (12082) | 5.1 |  |  |  | 5.1 | 23.3 | 5.1 | top, guide |  |
| 5 | Hermit's Pauldron (275737) | 7.5 |  |  |  | 7.5 | 23.2 | 7.5 | top, guide |  |
| 6 | Soulstealer Mantle (13374) | 8.9 |  |  |  | 8.9 | 20.9 | 8.9 | top, guide |  |
| 7 | Death's Clutch (14503) | 13.0 |  |  |  | 13.0 | 19.9 | 13.0 | top, guide |  |
| 8 | Savage Gladiator Shoulders (277117) | 7.7 |  |  |  | 7.7 | 19.6 | 7.7 | top, guide: set not in the sim |  |
| 9 | Defiler's Lamellar Spaulders (20184) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top, guide |  |
| 10 | Mantle of the Timbermaw (19050) | 18.4 |  |  |  | 18.4 | 17.8 | 18.4 | top, guide |  |
| 11 | Defiler's Plate Spaulders (20212) | 15.4 |  |  | 2.2 | 17.6 | 17.1 | 17.6 | top |  |
| 12 | Defiler's Mail Pauldrons (20203) | 15.0 |  |  | 2.2 | 17.2 | 16.6 | 17.2 | top |  |
| 13 | Darkspear Pauldrons (272105) | 17.0 |  |  |  | 17.0 | 16.9 | 17.0 | top |  |
| 14 | Darkspear Epaulets (272106) | 17.0 |  |  |  | 17.0 | 16.9 | 17.0 | top |  |
| 15 | Ironfeather Shoulders (15067) | 12.7 |  |  | 4.2 | 16.9 | 16.3 | 16.9 | top |  |
| 16 | Darkspear Shoulderguards (272958) | 15.9 |  |  |  | 15.9 | 15.2 | 15.9 | top |  |
| 17 | Spaulders of Containment (287022) | 15.7 |  |  |  | 15.7 | 15.6 | 15.7 | top, guide |  |
| 18 | Defiler's Chain Pauldrons (20158) | 13.2 |  |  | 2.2 | 15.5 | 15.1 | 15.5 | top |  |
| 19 | Defiler's Leather Shoulders (20194) | 13.0 |  |  | 2.2 | 15.2 | 14.8 | 15.2 | top |  |
| 20 | Shroud of the Nathrezim (18720) | 15.2 |  |  |  | 15.2 | 14.8 | 15.2 | top |  |
| 21 | Defiler's Lizardhide Shoulders (20175) | 14.8 |  |  | 0.3 | 15.1 | 14.5 | 15.1 | top |  |
| 22 | Darkspear Shoulderpads (272103) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 23 | Darkspear Shoulders (272104) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 24 | Darkspear Spaulders (272108) | 13.9 |  |  |  | 13.9 | 13.5 | 13.9 | top |  |
| 25 | Earthslag Shoulders (11632) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 26 | Burial Shawl (18681) | 13.7 |  |  |  | 13.7 | 13.0 | 13.7 | top |  |
| 27 | Wildheart Spaulders (16718) | 9.1 |  |  | 4.5 | 13.6 | 13.2 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Magister's Mantle (16689) | 10.7 |  |  | 2.5 | 13.2 | 12.7 | 13.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Blue Dragonscale Shoulders (15049) | 9.3 |  |  | 3.9 | 13.2 | 12.8 | 13.2 | set partner |  |
| 31 | Shadowcraft Spaulders (16708) | 8.4 |  |  | 2.0 | 10.4 | 12.8 | 10.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Blessed Plate Pauldrons (250586) | 8.9 |  |  | 3.8 | 12.7 | 12.3 | 12.7 | set partner |  |
| 36 | Dreadmist Mantle (16701) | 10.0 |  |  | 2.5 | 12.5 | 12.0 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defiler's Epaulets (20176) | 11.2 |  |  | 0.3 | 11.5 | 11.0 | 11.5 | set partner |  |
| 47 | Spaulders of Valor (16733) | 9.1 |  |  | 2.4 | 11.5 | 11.2 | 11.5 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Devout Mantle (16695) | 8.6 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Soulforge Pauldrons (226987) | 8.3 |  |  | 2.5 | 10.9 | 10.5 | 10.9 | set partner |  |
| 71 | Pauldrons of Elements (16669) | 8.1 |  |  | 2.6 | 10.7 | 10.3 | 10.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Necropile Mantle (14633) | 8.0 |  |  | 2.3 | 10.3 | 9.9 | 10.3 | set partner |  |
| 78 | Soulforge Epaulets (226979) | 7.6 |  |  | 2.5 | 10.1 | 9.8 | 10.1 | set partner |  |
| 90 | Defias Enforcer's Shoulderpads (276741) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | unvalued: set not in the sim |  |
| 101 | Imperial Plate Shoulders (12428) | 6.2 |  |  | 3.1 | 9.2 | 8.9 | 9.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 113 | Beaststalker's Mantle (16679) | 6.8 |  |  | 2.0 | 8.8 | 8.6 | 8.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Stormshroud Shoulders (15058) | 7.6 |  |  | 1.0 | 8.6 | 8.5 | 8.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 200 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 11.0 |  |  |  | 11.0 | 22.9 | 11.0 | top, current |  |
| 2 | Howler's Furs (272414) | 7.7 |  |  |  | 7.7 | 19.6 | 7.7 | top, guide |  |
| 3 | Stalwart Cloak (272415) | 2.3 |  |  |  | 2.3 | 14.6 | 2.3 | top, guide |  |
| 4 | Cloak of Flames (3475) | 1.8 |  |  |  | 1.8 | 14.0 | 1.8 | top |  |
| 5 | Windserpent Scaled Cloak (284866) | 4.4 |  |  |  | 4.4 | 10.5 | 4.4 | top, guide |  |
| 6 | Heliotrope Cloak (18496) | 10.3 |  |  |  | 10.3 | 10.2 | 10.3 | top, guide |  |
| 7 | Hide of the Wild (18510) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 8 | Cape of the Black Baron (13340) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top, guide |  |
| 9 | Regal Direhorn Drape (280045) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 10 | Deathguard's Cloak (20068) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 11 | Pale Moon Cloak (18734) | 5.3 |  |  |  | 5.3 | 8.8 | 5.3 | top, guide |  |
| 12 | Shroud of the Exile (15421) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | top |  |
| 13 | Shroud of Domination (22337) | 8.5 |  |  |  | 8.5 | 8.0 | 8.5 | top, guide |  |
| 14 | Fel Cape (279269) | 8.3 |  |  |  | 8.3 | 8.2 | 8.3 | top, guide |  |
| 15 | Master's Cloak of the Tiger (10249, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 16 | Adventurer's Cape of the Tiger (10258, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 17 | Masterwork Cape of the Tiger (10267, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 18 | Supreme Cape of the Tiger (15437, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 19 | Deep Woodlands Cloak (19121) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | top |  |
| 20 | Spritecaster Cape (11623) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top |  |
| 21 | Blackveil Cape (11626) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 22 | Cloak of the Cosmos (18389) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 24 | Chromatic Cloak (18509) | 7.5 |  |  |  | 7.5 | 7.4 | 7.5 | top, guide |  |
| 34 | Celestial Cape of the Tiger (14313, suffix 693) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 56 | Shifting Cloak (18511) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | guide |  |
| 62 | Horseman's Unyielding Shroud (284100) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | unvalued: set not in the sim |  |
| 69 | Dark Phantom Cape (13122) | 5.3 |  |  |  | 5.3 | 5.2 | 5.3 | guide |  |

## chest (42 of 3229 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robes of Dark Summons (280057) | 12.5 |  |  |  | 12.5 | 34.1 | 12.5 | top, guide |  |
| 2 | Dawn Armor (252483) | 21.9 |  |  |  | 21.9 | 33.9 | 21.9 | top, current |  |
| 3 | Soulforge Breastplate (226973) | 28.4 |  |  | 2.5 | 30.9 | 29.9 | 30.9 | top, guide |  |
| 4 | Timbermaw Tunic (252484) | 29.2 |  |  |  | 29.2 | 28.3 | 29.2 | top, guide | yes |
| 5 | Furbolg Rib Protector (280084) | 10.3 |  |  |  | 10.3 | 28.5 | 10.3 | top, guide |  |
| 6 | Soulforge Chestguards (226992) | 25.2 |  |  | 2.5 | 27.7 | 27.3 | 27.7 | top |  |
| 7 | Onyxia Scale Breastplate (15141) | 24.7 |  |  |  | 24.7 | 24.0 | 24.7 | top |  |
| 8 | Savage Gladiator Chain (11726) | 23.9 |  |  |  | 23.9 | 23.4 | 23.9 | top, guide: set not in the sim |  |
| 9 | Shadowcraft Tunic (16721) | 11.1 |  |  | 2.0 | 13.1 | 22.7 | 13.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Burnished Pridescales (280073) | 10.1 |  |  |  | 10.1 | 21.9 | 10.1 | top, guide |  |
| 11 | Breastplate of Bloodthirst (12757) | 21.2 |  |  |  | 21.2 | 20.8 | 21.2 | top |  |
| 12 | Ogre Forged Hauberk (18530) | 21.0 |  |  |  | 21.0 | 20.6 | 21.0 | top, guide |  |
| 13 | Cutthroat Chestguard (276739) | 9.0 |  |  |  | 9.0 | 20.9 | 9.0 | top |  |
| 14 | Tombstone Breastplate (13944) | 20.4 |  |  |  | 20.4 | 20.0 | 20.4 | top, guide |  |
| 15 | Scales of the Devourer (282027) | 19.5 |  |  |  | 19.5 | 18.7 | 19.5 | top, guide |  |
| 16 | Vest of Elements (16666) | 16.9 |  |  | 2.6 | 19.5 | 18.7 | 19.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Blessed Plate Chest (250594) | 15.3 |  |  | 3.8 | 19.1 | 18.4 | 19.1 | top |  |
| 18 | Wildthorn Mail (12624) | 6.6 |  |  |  | 6.6 | 18.6 | 6.6 | top |  |
| 19 | Plate of the Shaman King (13168) | 18.4 |  |  |  | 18.4 | 17.5 | 18.4 | top, guide |  |
| 20 | Lightforge Breastplate (16726) | 15.8 |  |  | 2.5 | 18.3 | 17.7 | 18.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Beaststalker's Tunic (16674) | 16.1 |  |  | 2.0 | 18.0 | 17.5 | 18.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Tunic of the Crescent Moon (22409) | 17.8 |  |  |  | 17.8 | 17.3 | 17.8 | top |  |
| 23 | Alanna's Embrace (13314) | 17.6 |  |  |  | 17.6 | 16.8 | 17.6 | top |  |
| 24 | Energized Chestplate (18312) | 17.1 |  |  |  | 17.1 | 16.3 | 17.1 | top |  |
| 25 | Spitfire Breastplate (20479) | 17.0 |  |  |  | 17.0 | 16.5 | 17.0 | top |  |
| 26 | Magister's Robes (16688) | 14.4 |  |  | 2.5 | 16.9 | 16.3 | 16.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Ironfeather Breastplate (15066) | 12.6 |  |  | 4.2 | 16.8 | 16.2 | 16.8 | set partner |  |
| 31 | Blue Dragonscale Breastplate (15048) | 12.4 |  |  | 3.9 | 16.3 | 15.7 | 16.3 | set partner |  |
| 32 | The Postmaster's Tunic (13388) | 14.5 |  |  | 1.6 | 16.1 | 15.5 | 16.1 | set partner |  |
| 47 | Stormshroud Armor (15056) | 14.2 |  |  | 1.0 | 15.2 | 15.1 | 15.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Defias Enforcer's Chest (287020) | 14.9 |  |  |  | 14.9 | 14.4 | 14.9 | unvalued: set not in the sim |  |
| 71 | Breastplate of Valor (16730) | 11.6 |  |  | 2.4 | 14.0 | 13.6 | 14.0 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Bloodmail Hauberk (14611) | 10.7 |  |  | 3.2 | 13.9 | 13.4 | 13.9 | set partner |  |
| 77 | Devout Robe (16690) | 11.2 |  |  | 2.5 | 13.7 | 13.2 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Soulforge Embrace (226984) | 11.1 |  |  | 2.5 | 13.6 | 13.1 | 13.6 | set partner |  |
| 92 | Necropile Robe (14626) | 11.0 |  |  | 2.3 | 13.3 | 12.8 | 13.3 | set partner |  |
| 93 | Wildheart Vest (16706) | 8.7 |  |  | 4.5 | 13.2 | 12.8 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Imperial Plate Chest (12422) | 9.3 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 147 | Dreadmist Robe (16700) | 8.0 |  |  | 2.5 | 10.5 | 10.2 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Enchanted Thorium Breastplate (12618) | 6.8 |  |  |  | 6.8 | 6.4 | 6.8 | guide |  |
| 260 | Dragonscale Breastplate (8367) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 269 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (36 of 1940 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 8.9 |  |  |  | 8.9 | 21.1 | 8.9 | top, guide |  |
| 2 | Spike Crested Bracers (280061) | 6.0 |  |  |  | 6.0 | 16.8 | 6.0 | top, guide |  |
| 3 | Blackmist Armguards (12966) | 4.7 |  |  |  | 4.7 | 16.8 | 4.7 | top, guide |  |
| 4 | Slashclaw Bracers (13211) | 4.5 |  |  |  | 4.5 | 16.7 | 4.5 | top, guide |  |
| 5 | Gargantuan Wristguards (280010) | 5.9 |  |  |  | 5.9 | 15.4 | 5.9 | top, guide |  |
| 6 | Time-Forgotten Bindings (287041) | 2.3 |  |  |  | 2.3 | 14.5 | 2.3 | top |  |
| 7 | Soulforge Bracers (226970) | 11.4 |  |  | 2.5 | 13.9 | 13.3 | 13.9 | top, current |  |
| 8 | Wildheart Bracers (16714) | 8.5 |  |  | 4.5 | 13.0 | 12.6 | 13.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Berserker Bracers (19578) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | top, guide |  |
| 10 | Forest Stalker's Bracers (19587) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | top, guide |  |
| 11 | Dryad's Wrist Bindings (19595) | 12.1 |  |  |  | 12.1 | 11.5 | 12.1 | top |  |
| 12 | Bindings of Elements (16671) | 5.5 |  |  | 2.6 | 8.1 | 11.5 | 8.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Blessed Plate Bracers (250590) | 7.2 |  |  | 3.8 | 11.0 | 10.7 | 11.0 | top |  |
| 14 | Berserker Bracers (19580) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | top |  |
| 15 | Vambraces of the Sadist (13400) | 10.8 |  |  |  | 10.8 | 10.6 | 10.8 | top, guide |  |
| 16 | Lightforge Bracers (16722) | 8.2 |  |  | 2.5 | 10.7 | 10.4 | 10.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Forest Stalker's Bracers (19589) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | top |  |
| 18 | Dryad's Wrist Bindings (19596) | 10.5 |  |  |  | 10.5 | 10.1 | 10.5 | top |  |
| 19 | Windtalker's Wristguards (19582) | 10.5 |  |  |  | 10.5 | 10.0 | 10.5 | top |  |
| 20 | Spitfire Bracers (20481) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 21 | Blackmaw Bindings (287030) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top |  |
| 22 | Windtalker's Wristguards (19583) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top |  |
| 23 | Necropile Cuffs (14629) | 6.5 |  |  | 2.3 | 8.8 | 8.5 | 8.8 | top |  |
| 24 | Mardenholde Armbands (278570) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 25 | Bracers of the Eclipse (18375) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | top |  |
| 26 | Dreadmist Bracers (16703) | 6.0 |  |  | 2.5 | 8.5 | 8.3 | 8.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Gordok Bracers of Power (18533) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | guide |  |
| 39 | Soulforge Bindings (226977) | 5.7 |  |  | 2.5 | 8.2 | 8.0 | 8.2 | set partner |  |
| 40 | Soulforge Wristguards (226985) | 5.7 |  |  | 2.5 | 8.2 | 8.0 | 8.2 | set partner |  |
| 49 | Imperial Plate Bracers (12425) | 4.6 |  |  | 3.1 | 7.7 | 7.5 | 7.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Black Steel Bindings (22205) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | guide |  |
| 52 | Beaststalker's Bindings (16681) | 5.6 |  |  | 2.0 | 7.6 | 7.5 | 7.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Shadowcraft Bracers (16710) | 5.5 |  |  | 2.0 | 7.5 | 7.4 | 7.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Bracers of Valor (16735) | 5.0 |  |  | 2.4 | 7.3 | 7.1 | 7.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Magister's Bindings (16683) | 4.7 |  |  | 2.5 | 7.2 | 7.0 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Bracers (16697) | 4.5 |  |  | 2.5 | 7.0 | 6.8 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 2298 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 9.6 | 4.4 |  |  | 14.0 | 25.9 | 14.0 | top, guide |  |
| 2 | Voone's Vice Grips (13963) | 6.4 |  |  |  | 6.4 | 24.7 | 6.4 | top, guide |  |
| 3 | Stormshroud Gloves (21278) | 8.9 |  |  | 1.0 | 9.9 | 22.1 | 9.9 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 4 | Soulforge Gauntlets (226975) | 18.8 |  |  | 2.5 | 21.3 | 20.7 | 21.3 | top, current |  |
| 5 | Gauntlets of Elements (16672) | 7.5 |  |  | 2.6 | 10.1 | 20.9 | 10.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Dreadmist Wraps (16705) | 5.2 |  |  | 2.5 | 7.7 | 19.8 | 7.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Gauntlets of Accuracy (18349) | 7.1 |  |  |  | 7.1 | 19.2 | 7.1 | top |  |
| 8 | Bloodmail Gauntlets (14615) | 16.0 |  |  | 3.2 | 19.1 | 18.7 | 19.1 | top, guide |  |
| 9 | Compound Gloves (287018) | 7.0 |  |  |  | 7.0 | 19.0 | 7.0 | top |  |
| 10 | Heartflame Gauntlets (280028) | 17.7 |  |  |  | 17.7 | 17.3 | 17.7 | top, guide |  |
| 11 | Raider Gauntlets (272095) | 17.4 |  |  |  | 17.4 | 16.7 | 17.4 | top |  |
| 12 | Death Grips (18722) | 11.4 |  |  |  | 11.4 | 17.0 | 11.4 | top, guide |  |
| 13 | Stonerender Gauntlets (17007) | 16.0 |  |  |  | 16.0 | 15.3 | 16.0 | top |  |
| 14 | Raider Gloves (272099) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top |  |
| 15 | Timbermaw Brawlers (19049) | 15.3 |  |  |  | 15.3 | 14.7 | 15.3 | top |  |
| 16 | Gordok's Gauntlets (18367) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | top, guide |  |
| 17 | Raider Gauntlets (272096) | 15.0 |  |  |  | 15.0 | 14.4 | 15.0 | top |  |
| 18 | Devilsaur Gauntlets (15063) | 13.0 |  |  | 1.8 | 14.8 | 14.5 | 14.8 | top, guide |  |
| 19 | Grimm's Packing Gloves (276395) | 2.6 |  |  |  | 2.6 | 14.8 | 2.6 | top |  |
| 20 | Clutchmother's Guards (286618) | 2.3 |  |  |  | 2.3 | 14.5 | 2.3 | top |  |
| 21 | Raider Handguards (272101) | 14.1 |  |  |  | 14.1 | 13.4 | 14.1 | top |  |
| 22 | Gordok's Gloves (18368) | 13.9 |  |  |  | 13.9 | 13.7 | 13.9 | top |  |
| 23 | Raider Gloves (272100) | 13.3 |  |  |  | 13.3 | 13.0 | 13.3 | top |  |
| 24 | Sandworm Skin Gloves (20716) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | top |  |
| 26 | Reiver Claws (13162) | 12.9 |  |  |  | 12.9 | 12.6 | 12.9 | top |  |
| 27 | Spitfire Gauntlets (20480) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | top |  |
| 28 | Raider Handwraps (272097) | 12.7 |  |  |  | 12.7 | 12.1 | 12.7 | top |  |
| 29 | Justicar's Gloves (250555) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | top |  |
| 30 | Brightspark Gloves (18387) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 35 | Gordok's Handguards (18366) | 12.3 |  |  |  | 12.3 | 12.0 | 12.3 | guide |  |
| 37 | Gauntlets of Valor (16737) | 9.6 |  |  | 2.4 | 12.0 | 11.5 | 12.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Soulforge Handguards (226990) | 9.2 |  |  | 2.5 | 11.7 | 11.2 | 11.7 | set partner |  |
| 42 | Shadowcraft Gloves (16712) | 9.6 |  |  | 2.0 | 11.6 | 11.3 | 11.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Officer's Gloves (250551) | 11.3 |  |  |  | 11.3 | 10.8 | 11.3 | guide |  |
| 54 | Lightforge Gauntlets (16724) | 8.7 |  |  | 2.5 | 11.2 | 10.8 | 11.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Heavy Thorium Gauntlets (279264) | 10.6 |  |  |  | 10.6 | 10.1 | 10.6 | guide |  |
| 69 | Beaststalker's Gloves (16676) | 8.6 |  |  | 2.0 | 10.5 | 10.3 | 10.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Gloves of the Dawn (19057) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | guide |  |
| 77 | Magister's Gloves (16684) | 7.8 |  |  | 2.5 | 10.3 | 9.9 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Blessed Plate Gauntlet (250588) | 6.2 |  |  | 3.8 | 10.1 | 9.8 | 10.1 | set partner |  |
| 81 | Savage Gladiator Grips (11730) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | unvalued: set not in the sim |  |
| 88 | Soulforge Fists (226982) | 7.3 |  |  | 2.5 | 9.8 | 9.5 | 9.8 | set partner |  |
| 108 | Imperial Plate Gauntlets (250589) | 6.2 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 115 | Wildheart Gloves (16717) | 4.6 |  |  | 4.5 | 9.1 | 8.9 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Devout Gloves (16692) | 5.6 |  |  | 2.5 | 8.1 | 7.9 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 2137 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Belt (226971) | 13.9 |  |  | 2.5 | 16.4 | 28.1 | 16.4 | top, guide |  |
| 2 | Ban'thok Sash (11662) | 10.4 |  |  |  | 10.4 | 22.3 | 10.4 | top |  |
| 3 | Lightforge Belt (16723) | 13.8 |  |  | 2.5 | 16.3 | 21.8 | 16.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Marksman's Girdle (22232) | 9.2 |  |  |  | 9.2 | 21.3 | 9.2 | top, guide |  |
| 5 | Brigam Girdle (13142) | 9.2 |  |  |  | 9.2 | 21.1 | 9.2 | top, guide |  |
| 6 | Belt of the Archmage (18405) | 21.0 |  |  |  | 21.0 | 20.3 | 21.0 | top, current |  |
| 7 | Clutch of Andros (13956) | 8.4 |  |  |  | 8.4 | 20.3 | 8.4 | top |  |
| 8 | Vindicator's Belt (272404) | 18.6 |  |  |  | 18.6 | 17.7 | 18.6 | top, guide |  |
| 9 | Defiler's Plate Girdle (20204) | 15.6 |  |  | 2.2 | 17.8 | 17.4 | 17.8 | top |  |
| 10 | Defiler's Lamellar Girdle (20177) | 17.7 |  |  |  | 17.7 | 17.2 | 17.7 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 14.3 |  |  | 2.2 | 16.5 | 16.1 | 16.5 | top |  |
| 12 | Bloodmail Belt (14614) | 13.3 |  |  | 3.2 | 16.5 | 16.0 | 16.5 | top |  |
| 13 | Defiler's Leather Girdle (20190) | 14.1 |  |  | 2.2 | 16.4 | 16.0 | 16.4 | top |  |
| 14 | Defiler's Cloth Girdle (20163) | 15.1 |  |  | 0.3 | 15.4 | 15.1 | 15.4 | top |  |
| 15 | Might of the Timbermaw (19044) | 15.3 |  |  |  | 15.3 | 14.7 | 15.3 | top, guide |  |
| 16 | Defiler's Mail Girdle (20195) | 13.0 |  |  | 2.2 | 15.2 | 14.9 | 15.2 | top |  |
| 17 | Defiler's Lamellar Girdle (20179) | 15.1 |  |  |  | 15.1 | 14.7 | 15.1 | top |  |
| 18 | Blessed Plate Belt (250592) | 11.1 |  |  | 3.8 | 15.0 | 14.4 | 15.0 | top |  |
| 19 | Omokk's Girth Restrainer (13959) | 14.1 |  |  |  | 14.1 | 13.8 | 14.1 | top, guide |  |
| 20 | Girdle of Insight (18504) | 14.1 |  |  |  | 14.1 | 13.4 | 14.1 | top |  |
| 21 | Warpwood Binding (18393) | 14.0 |  |  |  | 14.0 | 13.8 | 14.0 | top, guide |  |
| 22 | Verek's Leash (22242) | 13.8 |  |  |  | 13.8 | 13.2 | 13.8 | top |  |
| 23 | Den Champion's Binding (287032) | 13.5 |  |  |  | 13.5 | 12.8 | 13.5 | top, guide |  |
| 24 | Soulforge Cord (226978) | 10.7 |  |  | 2.5 | 13.2 | 12.9 | 13.2 | top |  |
| 25 | Defiler's Lizardhide Girdle (20171) | 12.9 |  |  | 0.3 | 13.2 | 12.9 | 13.2 | set partner |  |
| 27 | Cord of Elements (16673) | 10.3 |  |  | 2.6 | 12.9 | 12.5 | 12.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Magister's Belt (16685) | 10.1 |  |  | 2.5 | 12.6 | 12.1 | 12.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Beaststalker's Belt (16680) | 10.5 |  |  | 2.0 | 12.5 | 12.1 | 12.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Soulforge Waistguard (226986) | 9.9 |  |  | 2.5 | 12.4 | 12.0 | 12.4 | set partner |  |
| 36 | Belt of Valor (16736) | 9.6 |  |  | 2.4 | 12.0 | 11.6 | 12.0 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Wildheart Belt (16716) | 7.5 |  |  | 4.5 | 12.0 | 11.7 | 12.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Shadowcraft Belt (16713) | 9.6 |  |  | 2.0 | 11.6 | 11.3 | 11.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Dreadmist Belt (16702) | 8.8 |  |  | 2.5 | 11.3 | 10.9 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Devout Belt (16696) | 8.3 |  |  | 2.5 | 10.8 | 10.4 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Officer's Waistguard (250571) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | guide |  |
| 68 | Girdle of the Dawn (19051) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | guide |  |
| 100 | Imperial Plate Belt (12424) | 6.2 |  |  | 3.1 | 9.2 | 8.9 | 9.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 118 | Elemental Plate Girdle of Arcane Resistance (18529, suffix 1316) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | guide |  |

## legs (38 of 2597 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 25.0 |  |  |  | 25.0 | 48.8 | 25.0 | top, guide |  |
| 2 | Outrider's Plate Legguards (22651) | 23.3 |  |  |  | 23.3 | 34.9 | 23.3 | top, guide |  |
| 3 | Outrider's Chain Leggings (22673) | 21.8 |  |  |  | 21.8 | 33.8 | 21.8 | top |  |
| 4 | Pristine Scorpid Leggings (252606) | 31.5 |  |  |  | 31.5 | 30.4 | 31.5 | top, current |  |
| 5 | Ironfeather Leggings (252486) | 28.7 |  |  |  | 28.7 | 27.7 | 28.7 | top, guide |  |
| 6 | Outrider's Lizardhide Pants (22741) | 26.6 |  |  |  | 26.6 | 25.5 | 26.6 | top |  |
| 7 | Blademaster Leggings (12963) | 13.7 |  |  |  | 13.7 | 25.7 | 13.7 | top, guide |  |
| 8 | Cloudkeeper Legplates (14554) | 17.4 | 7.7 |  |  | 25.1 | 24.5 | 25.1 | top, guide |  |
| 9 | Plaguehound Leggings (18736) | 12.7 |  |  |  | 12.7 | 24.8 | 12.7 | top, guide |  |
| 10 | Magister's Leggings (16687) | 9.9 |  |  | 2.5 | 12.4 | 23.0 | 12.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Handcrafted Mastersmith Leggings (13498) | 22.8 |  |  |  | 22.8 | 22.3 | 22.8 | top, guide |  |
| 12 | Soulforge Legplates (226972) | 19.5 |  |  | 2.5 | 22.1 | 21.1 | 22.1 | top |  |
| 13 | Outrider's Mail Leggings (22676) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 14 | Defias Enforcer's Legguards (276746) | 8.8 |  |  |  | 8.8 | 21.0 | 8.8 | top, unvalued: set not in the sim |  |
| 15 | Warbear Woolies (15065) | 20.2 |  |  |  | 20.2 | 19.4 | 20.2 | top, guide |  |
| 16 | Bloodmail Legguards (14612) | 16.9 |  |  | 3.2 | 20.0 | 19.4 | 20.0 | top |  |
| 17 | Lightforge Legplates (16728) | 17.2 |  |  | 2.5 | 19.7 | 19.0 | 19.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Azerothium Legplates (279265) | 18.9 |  |  |  | 18.9 | 18.2 | 18.9 | top, guide |  |
| 19 | Outrider's Silk Leggings (22747) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | top |  |
| 20 | Red Dragonscale Leggings (252603) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | top |  |
| 21 | Wildheart Kilt (16719) | 14.2 |  |  | 4.5 | 18.7 | 18.0 | 18.7 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Devilsaur Leggings (15062) | 16.7 |  |  | 1.8 | 18.5 | 18.0 | 18.5 | top, guide |  |
| 23 | Blue Dragonscale Leggings (20295) | 14.4 |  |  | 3.9 | 18.3 | 17.6 | 18.3 | top |  |
| 24 | Legguards of the Chromatic Defier (12903) | 18.1 |  |  |  | 18.1 | 17.6 | 18.1 | top |  |
| 27 | Legplates of Valor (16732) | 15.5 |  |  | 2.4 | 17.9 | 17.2 | 17.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Beaststalker's Pants (16678) | 15.5 |  |  | 2.0 | 17.5 | 17.0 | 17.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Soulforge Legguards (226988) | 12.8 |  |  | 2.5 | 15.3 | 14.7 | 15.3 | set partner |  |
| 45 | Stormshroud Pants (15057) | 14.2 |  |  | 1.0 | 15.2 | 15.1 | 15.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 62 | The Postmaster's Trousers (13389) | 12.4 |  |  | 1.6 | 14.0 | 13.4 | 14.0 | set partner |  |
| 64 | Kilt of Elements (16668) | 11.3 |  |  | 2.6 | 13.9 | 13.3 | 13.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Blessed Plate Leggings (250591) | 9.5 |  |  | 3.8 | 13.4 | 12.9 | 13.4 | set partner |  |
| 81 | Savage Gladiator Leggings (11728) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | unvalued: set not in the sim |  |
| 83 | Dreadmist Leggings (16699) | 10.1 |  |  | 2.5 | 12.6 | 12.2 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Soulforge Leggings (226980) | 9.9 |  |  | 2.5 | 12.4 | 12.0 | 12.4 | set partner |  |
| 99 | Imperial Plate Leggings (12429) | 9.3 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 101 | Necropile Leggings (14632) | 10.0 |  |  | 2.3 | 12.3 | 11.8 | 12.3 | set partner |  |
| 122 | Shadowcraft Pants (16709) | 9.3 |  |  | 2.0 | 11.3 | 11.2 | 11.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 8.7 |  |  | 2.5 | 11.2 | 10.8 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 2169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 12.6 |  |  | 3.2 | 15.7 | 27.5 | 15.7 | top, guide |  |
| 2 | Windreaver Greaves (13967) | 10.1 |  |  |  | 10.1 | 22.2 | 10.1 | top, guide |  |
| 3 | Greaves of Withering Despair (22240) | 10.0 |  |  |  | 10.0 | 21.9 | 10.0 | top, guide |  |
| 4 | Kayser's Boots of Precision (22231) | 9.7 |  |  |  | 9.7 | 21.6 | 9.7 | top, guide |  |
| 5 | Furbolg Berserker's Boots (287033) | 18.9 |  |  |  | 18.9 | 18.7 | 18.9 | top, guide |  |
| 6 | Soulforge Warboots (226974) | 15.6 |  |  | 2.5 | 18.1 | 17.3 | 18.1 | top, current |  |
| 7 | Depleted Thorium Sabatons (279263) | 16.3 |  |  |  | 16.3 | 15.5 | 16.3 | top, guide |  |
| 8 | Death Knight Sabatons (18692) | 13.8 |  |  |  | 13.8 | 13.2 | 13.8 | top, guide |  |
| 9 | Defiler's Lamellar Greaves (20181) | 13.8 |  |  |  | 13.8 | 13.3 | 13.8 | top |  |
| 10 | Shadowcraft Boots (16711) | 8.3 |  |  | 2.0 | 10.3 | 13.8 | 10.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Defiler's Plate Greaves (20208) | 11.4 |  |  | 2.2 | 13.6 | 13.2 | 13.6 | top |  |
| 12 | Drudge Boots (21532) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 13 | Dragonrider Boots (18102) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 14 | Blessed Plate Boots (250587) | 9.0 |  |  | 3.8 | 12.8 | 12.4 | 12.8 | top |  |
| 15 | Omnicast Boots (11822) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | top |  |
| 16 | Lavawalker Greaves (13527) | 6.6 |  |  |  | 6.6 | 12.5 | 6.6 | top |  |
| 17 | Hippogryph Hide Boots (260185) | 12.2 |  |  |  | 12.2 | 11.6 | 12.2 | top, guide |  |
| 18 | Entrenching Boots (22270) | 11.8 |  |  |  | 11.8 | 11.3 | 11.8 | top |  |
| 19 | Waterspout Boots (18322) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | top |  |
| 20 | Masterwork Boots of the Tiger (10270, suffix 708) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | top |  |
| 21 | Supreme Shoes of the Tiger (15435, suffix 708) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | top |  |
| 22 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | top |  |
| 23 | Boots of Elements (16670) | 9.0 |  |  | 2.6 | 11.6 | 11.3 | 11.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Battlechaser's Greaves (12555) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | top |  |
| 25 | Necropile Boots (14631) | 9.2 |  |  | 2.3 | 11.5 | 11.1 | 11.5 | top |  |
| 26 | Apprentice's Protective Treads (280078) | 11.4 |  |  |  | 11.4 | 11.3 | 11.4 | top |  |
| 30 | Magister's Boots (16682) | 8.6 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | The Postmaster's Treads (13391) | 9.2 |  |  | 1.6 | 10.8 | 10.4 | 10.8 | set partner |  |
| 45 | Soulforge Sabatons (226991) | 8.2 |  |  | 2.5 | 10.8 | 10.4 | 10.8 | set partner |  |
| 46 | Defiler's Chain Greaves (20154) | 8.5 |  |  | 2.2 | 10.7 | 10.5 | 10.7 | set partner |  |
| 47 | Defiler's Mail Greaves (20199) | 8.5 |  |  | 2.2 | 10.7 | 10.5 | 10.7 | set partner |  |
| 48 | Beaststalker's Boots (16675) | 8.7 |  |  | 2.0 | 10.7 | 10.5 | 10.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Sapphiron's Scale Boots (13070) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | guide |  |
| 52 | Defiler's Leather Boots (20186) | 8.0 |  |  | 2.2 | 10.3 | 10.0 | 10.3 | set partner |  |
| 54 | Savage Gladiator Greaves (11731) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | unvalued: set not in the sim |  |
| 56 | Soulforge Treads (226983) | 7.6 |  |  | 2.5 | 10.1 | 9.7 | 10.1 | set partner |  |
| 68 | Imperial Plate Boots (12426) | 6.7 |  |  | 3.1 | 9.8 | 9.4 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 75 | Defiler's Lizardhide Boots (20167) | 9.2 |  |  | 0.3 | 9.5 | 9.2 | 9.5 | set partner |  |
| 76 | Clutchlord's Stompers (275627) | 9.5 |  |  |  | 9.5 | 9.0 | 9.5 | guide |  |
| 77 | Wildheart Boots (16715) | 5.0 |  |  | 4.5 | 9.5 | 9.2 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Boots of Valor (16734) | 6.9 |  |  | 2.4 | 9.2 | 9.0 | 9.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Sandals (16704) | 6.7 |  |  | 2.5 | 9.2 | 8.9 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defiler's Cloth Boots (20159) | 8.2 |  |  | 0.3 | 8.5 | 8.1 | 8.5 | set partner |  |
| 110 | Lightforge Boots (16725) | 6.0 |  |  | 2.5 | 8.5 | 8.2 | 8.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Goregasher Stompers (275624) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | guide |  |
| 128 | Devout Sandals (16691) | 5.3 |  |  | 2.5 | 7.8 | 7.5 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Defias Enforcer's Prowlers (287021) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | unvalued: set not in the sim |  |
| 186 | Stormcloth Boots (10039) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | unvalued: set not in the sim |  |

## finger (30 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 12.1 |  |  |  | 12.1 | 24.1 | 12.1 | top, current |  |
| 2 | Channeler's Ring (272406) | 10.1 |  |  |  | 10.1 | 21.9 | 10.1 | top, current |  |
| 3 | Rune Band of Wizardry (22339) | 7.5 |  |  |  | 7.5 | 19.5 | 7.5 | top, guide |  |
| 4 | Cutthroat's Signet (272408) | 7.0 |  |  |  | 7.0 | 19.2 | 7.0 | top, guide |  |
| 5 | Blackstone Ring (17713) | 6.0 |  |  |  | 6.0 | 18.1 | 6.0 | top, guide |  |
| 6 | Tarnished Elven Ring (18500) | 5.3 |  |  |  | 5.3 | 17.5 | 5.3 | top, guide |  |
| 7 | Ring of Demonic Guile (18314) | 5.0 |  |  |  | 5.0 | 17.1 | 5.0 | top, guide |  |
| 8 | Venomvessel Ring (280015) | 2.4 |  |  |  | 2.4 | 15.9 | 2.4 | top, guide |  |
| 9 | Signet of the Soulless Rider (284102) | 7.6 |  |  |  | 7.6 | 13.4 | 7.6 | top, unvalued: set not in the sim |  |
| 10 | Don Mauricio's Band of Domination (22433) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top, guide |  |
| 11 | Magus Ring (13283) | 5.1 |  |  |  | 5.1 | 11.0 | 5.1 | top |  |
| 12 | Engraved Band (260219) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top, guide |  |
| 13 | Eye of Orgrimmar (12545) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | top |  |
| 14 | Legionnaire's Band (19510) | 9.9 |  |  |  | 9.9 | 9.6 | 9.9 | top |  |
| 15 | Painweaver Band (13098) | 9.8 |  |  |  | 9.8 | 9.7 | 9.8 | top, guide |  |
| 16 | Jereman's Bauble (275738) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top |  |
| 17 | Band of the Damned (276073) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top |  |
| 18 | Maiden's Circle (13001) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | top |  |
| 19 | Amalgam's Band (22326) | 9.2 |  |  |  | 9.2 | 9.1 | 9.2 | top |  |
| 20 | Opal Ring of the Tiger (11980, suffix 699) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top |  |
| 21 | Seal of Rivendare (13345) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top |  |
| 22 | Prismatic Band of the Tiger (12017, suffix 698) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top |  |
| 23 | Blood of the Martyr (17045) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 24 | Deep Rooted Ring (19109) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | top |  |
| 25 | Myrmidon's Signet (2246) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 26 | Queen Guard's Royal Seal (284282) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 29 | Granite Ring of the Tiger (12005, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 30 | Jungle Ring of the Tiger (12016, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 32 | The Postmaster's Seal (13392) | 6.6 |  |  | 1.6 | 8.2 | 7.9 | 8.2 | set partner |  |
| 124 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | top, current |  |
| 2 | Blackhand's Breadth (13965) | 7.1 | 7.3 |  |  | 14.4 | 14.4 | 14.4 | top, current |  |
| 3 | Smolderweb's Eye (13213) | 1.8 |  |  |  | 1.8 | 14.0 | 1.8 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | top, guide |  |
| 5 | Darkmoon Card: Maelstrom (19289) | 0.0 | 12.6 |  |  | 12.6 | 12.6 | 12.6 | top, guide |  |
| 6 | Hand of Justice (11815) | 2.4 | 10.1 |  |  | 12.5 | 12.4 | 12.5 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 4.0 |  |  |  | 4.0 | 12.5 | 4.0 | top, guide |  |
| 8 | Adaptive Combat Assistant (272437) | 11.4 | 0.5 |  |  | 11.9 | 12.1 | 11.9 | top, guide |  |
| 9 | Weakness Analyzer (272438) | 7.5 | 2.8 |  |  | 10.3 | 9.9 | 10.3 | top |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | top |  |
| 11 | Cannonball Runner (13382) | 0.9 |  |  |  | 0.9 | 7.0 | 0.9 | top, guide: unmodelled use |  |
| 12 | Jewel of the Guard Captain (270225) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | top, guide |  |
| 13 | Behemoth Bones (280065) | 6.8 |  |  |  | 6.8 | 6.4 | 6.8 | top |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 16 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 6.0 | 6.2 | top |  |
| 17 | Counterattack Lodestone (18537) | 6.0 |  |  |  | 6.0 | 5.7 | 6.0 | top, guide |  |
| 18 | Lucky Shovelnose Tuft (280060) | 5.3 |  |  |  | 5.3 | 5.0 | 5.3 | top, guide |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 21 | Vigilance Charm (18370) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top, guide |  |
| 22 | Scalding Flamehoof (280074) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 23 | Zarla's Snack Pouch (276744) | 4.6 |  |  |  | 4.6 | 4.4 | 4.6 | top |  |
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
| 1 | Destiny (647) | 4.8 | 46.5 |  |  | 51.3 | 51.1 | 51.3 | top, top two-hand, current |  |
| 2 | Blackblade of Shahram (12592) | 0.0 | 22.8 | 14.2 |  | 36.9 | 36.9 | 36.9 | top, top two-hand, guide |  |
| 3 | Arcanite Champion (12790) | 0.0 | 43.1 | -6.9 |  | 36.2 | 36.2 | 36.2 | top, top two-hand, guide |  |
| 4 | The Blackrock Slicer (13285) | 0.0 | 30.7 | 5.3 |  | 35.9 | 35.9 | 35.9 | top, top two-hand, guide |  |
| 5 | Brain Hacker (1263) | 7.7 | 18.4 | 5.9 |  | 32.0 | 32.0 | 32.0 | top, top two-hand, guide |  |
| 6 | The Unstoppable Force (19323) | 23.5 |  | 6.5 |  | 30.0 | 29.5 | 30.0 | top, top two-hand, guide: unmodelled chance on hit |  |
| 7 | Flameslash Crescent (280056) | 21.5 |  | -9.9 |  | 11.5 | 29.3 | 11.5 | top, top two-hand, guide |  |
| 8 | Blackhand Doomsaw (12583) | 0.0 | 30.0 | -0.8 |  | 29.2 | 29.2 | 29.2 | top, top two-hand, guide |  |
| 9 | Demonshear (13348) | 0.0 | 16.5 | 6.7 |  | 23.2 | 23.2 | 23.2 | top, top two-hand, guide |  |
| 10 | Taran Icebreaker (2915) | 0.6 | 22.4 | -0.7 |  | 22.2 | 22.2 | 22.2 | top, top two-hand, guide |  |
| 11 | Stormcarver (250617) | 20.9 |  | 0.0 |  | 21.0 | 20.0 | 21.0 | top, top two-hand, guide |  |
| 12 | Arcanite Reaper (12784) | 12.9 |  | 7.0 |  | 19.9 | 19.2 | 19.9 | top, guide |  |
| 13 | Seeping Willow (12969) | 0.0 | 18.6 | 0.0 |  | 18.6 | 18.6 | 18.6 | top |  |
| 14 | Tuskblade Halberd (280059) | 26.3 |  | -9.5 |  | 16.8 | 17.0 | 16.8 | top |  |
| 15 | Warblade of Caer Darrow (13982) | 0.0 | 29.1 | -13.1 |  | 16.0 | 16.0 | 16.0 | top |  |
| 16 | Runeblade of Baron Rivendare (13505) | 0.0 | -0.0 | 15.5 |  | 15.5 | 15.5 | 15.5 | top |  |
| 17 | Beastslayer's Trident (279910) | 12.0 |  | -16.1 |  | -4.1 | 15.4 | -4.1 | top |  |
| 18 | Hammer of the Titans (12796) | 7.2 |  | 6.9 |  | 14.1 | 13.7 | 14.1 | top, guide: unmodelled chance on hit |  |
| 19 | Ice Barbed Spear (19106) | 14.4 |  | -0.5 |  | 13.8 | 13.4 | 13.8 | top |  |
| 20 | Legionite Glaive (250619) | 18.2 |  | -18.2 |  | -0.0 | 11.6 | -0.0 | top, guide |  |
| 21 | Brutehammer of Magic (15267, suffix 990707) | 32.4 |  | -20.8 |  | 11.6 | 10.1 | 11.6 | top |  |
| 23 | Thunderstrike (17223) | 0.0 | 17.3 | -6.4 |  | 10.9 | 10.9 | 10.9 | top |  |
| 26 | Treant's Bane (18538) | 19.3 | 9.4 | -19.6 |  | 9.2 | 8.9 | 9.2 | guide |  |
| 36 | Malown's Slam (13393) | 0.0 |  | 1.8 |  | 1.8 | 1.8 | 1.8 | guide: unmodelled chance on hit |  |
| 50 | Bonecrusher (18420) | 19.5 |  | -25.2 |  | -5.7 | -6.3 | -5.7 | guide |  |
| 63 | Dark Iron Pulverizer (11608) | 0.0 |  | -14.6 |  | -14.6 | -14.6 | -14.6 | unvalued: unmodelled chance on hit |  |
| 69 | Blade of Hanna (2801) | 0.0 | 19.1 | -37.0 |  | -18.0 | -18.0 | -18.0 | guide |  |
| 85 | Darkspear (12802) | 0.0 |  | -24.6 |  | -24.6 | -24.6 | -24.6 | unvalued: unmodelled chance on hit |  |
| 90 | Manual Crowd Pummeler (9449) | 9.4 | 71.6 | -106.7 |  | -25.7 | -26.1 | -25.7 | guide |  |
| 91 | Blight (7959) | 0.0 |  | -26.1 |  | -26.1 | -26.1 | -26.1 | unvalued: unmodelled chance on hit |  |
| 92 | Princess Theradras' Scepter (17766) | 0.0 |  | -27.0 |  | -27.0 | -27.0 | -27.0 | unvalued: unmodelled chance on hit |  |
| 99 | Truesilver Champion (7960) | 0.0 |  | -31.0 |  | -31.0 | -31.0 | -31.0 | unvalued: unmodelled chance on hit |  |
| 100 | The Judge's Gavel (12528) | 0.0 |  | -31.0 |  | -31.0 | -31.0 | -31.0 | unvalued: unmodelled chance on hit |  |
| 116 | Dark Iron Sunderer (11607) | 0.0 |  | -44.6 |  | -44.6 | -44.6 | -44.6 | unvalued: unmodelled chance on hit |  |
| 117 | Bleakwood Hew (12769) | 5.5 |  | -50.1 |  | -44.7 | -44.9 | -44.7 | unvalued: unmodelled chance on hit |  |
| 119 | Smoldering Claw (12243) | 0.0 |  | -46.3 |  | -46.3 | -46.3 | -46.3 | unvalued: unmodelled chance on hit |  |
| 120 | Sprinter's Sword (18410) | 0.0 |  | -52.1 |  | -52.1 | -52.1 | -52.1 | unvalued: unmodelled chance on hit |  |
| 126 | Ironfoe (11684) | 0.0 | 55.8 | -133.8 |  | -78.0 | -78.0 | -78.0 | top one-hand |  |
| 127 | Thrash Blade (17705) | 0.0 | 42.9 | -137.2 |  | -94.3 | -94.3 | -94.3 | top one-hand |  |
| 128 | Teebu's Blazing Longsword (1728) | 0.0 | 7.7 | -106.4 |  | -98.7 | -98.7 | -98.7 | top one-hand |  |
| 129 | Greenhammer (279261) | 5.1 |  | -123.9 |  | -118.8 | -106.7 | -118.8 | top one-hand |  |
| 130 | Ironwood Blade (279259) | 6.1 |  | -126.7 |  | -120.6 | -108.6 | -120.6 | top one-hand |  |
| 131 | Axe of the Deep Woods (811) | 0.0 | 12.8 | -122.7 |  | -109.9 | -109.9 | -109.9 | top one-hand |  |
| 132 | Krol Blade (2244) | 10.6 |  | -123.6 |  | -112.9 | -113.1 | -112.9 | top one-hand |  |
| 133 | Dal'Rend's Sacred Charge (12940) | 9.0 |  | -122.2 |  | -113.2 | -113.4 | -113.2 | top one-hand |  |
| 134 | Frostbite (19103) | 7.2 |  | -121.5 |  | -114.3 | -114.6 | -114.3 | top one-hand |  |
| 135 | Holy War Sword of Magic (15221, suffix 990634) | 27.6 |  | -141.9 |  | -114.3 | -115.6 | -114.3 | top one-hand |  |
| 136 | Iceblade Hacker (13952) | 0.0 | 67.5 | -181.9 |  | -114.4 | -114.4 | -114.4 | top one-hand |  |
| 137 | Elemental Attuned Blade (20698) | 15.3 |  | -130.7 |  | -115.4 | -116.1 | -115.4 | top one-hand |  |
| 145 | Blade of Senseless Slaughter (284101) | 6.9 |  | -125.8 |  | -118.9 | -119.2 | -118.9 | unvalued: set not in the sim |  |
| 160 | Demonfork (12621) | 0.0 |  | -126.0 |  | -126.0 | -126.0 | -126.0 | unvalued: unmodelled chance on hit |  |
| 202 | Serenity (12781) | 0.0 |  | -137.6 |  | -137.6 | -137.6 | -137.6 | unvalued: unmodelled chance on hit |  |
| 234 | Silent Fang (13953) | 0.0 |  | -145.4 |  | -145.4 | -145.4 | -145.4 | unvalued: unmodelled chance on hit |  |
| 260 | Fist of the Damned (10804) | 0.0 |  | -154.6 |  | -154.6 | -154.6 | -154.6 | unvalued: unmodelled chance on hit |  |
| 264 | Fist of Stone (17733) | 0.4 |  | -158.0 |  | -157.5 | -157.6 | -157.5 | unvalued: unmodelled chance on hit |  |
| 265 | Fist of Stone (17943) | 0.0 |  | -158.1 |  | -158.1 | -158.1 | -158.1 | unvalued: unmodelled chance on hit |  |
| 266 | Jang'thraze the Protector (9380) | 0.0 |  | -159.3 |  | -159.3 | -159.3 | -159.3 | unvalued: unmodelled use, chance on hit |  |
| 267 | Jang'thraze the Protector (11086) | 0.0 |  | -159.3 |  | -159.3 | -159.3 | -159.3 | unvalued: unmodelled use, chance on hit |  |

## offhand (27 of 2044 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.6 |  |  |  | 6.6 | 18.6 | 6.6 | top, top shield |  |
| 2 | Scepter of Interminable Focus (22329) | 10.6 |  |  |  | 10.6 | 16.6 | 10.6 | top, top held |  |
| 3 | Skull of Burning Shadows (13524) | 1.8 |  |  |  | 1.8 | 14.0 | 1.8 | top, top held |  |
| 4 | Cloud Stone (17737) | 4.0 |  |  |  | 4.0 | 13.7 | 4.0 | top, top held |  |
| 5 | Obsidian Bauble (18316) | 12.7 |  |  |  | 12.7 | 12.3 | 12.7 | top, top held |  |
| 6 | Therazane's Touch (19315) | 12.1 |  |  |  | 12.1 | 11.5 | 12.1 | top, top held |  |
| 7 | Evergreen Shield (279262) | 11.0 |  |  |  | 11.0 | 10.8 | 11.0 | top, top shield |  |
| 8 | Blackskull Shield (1169) | 10.5 |  |  |  | 10.5 | 10.7 | 10.5 | top, top shield |  |
| 9 | Tome of the Lost (22253) | 10.1 |  |  |  | 10.1 | 9.6 | 10.1 | top, top held |  |
| 10 | Tome of Knowledge (13385) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, top held |  |
| 11 | Rhombeard Protector (13205) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, top shield |  |
| 12 | Triumphant Shield of the Tiger (15687, suffix 699) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top, top shield |  |
| 13 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top, top held |  |
| 14 | Master's Rod of the Tiger (15942, suffix 699) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top, top held |  |
| 15 | Eternal Rod of the Tiger (15989, suffix 699) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | top, top held |  |
| 16 | Dreadguard's Protector (18756) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top, top shield |  |
| 17 | Mercurial Guard of the Tiger (10158, suffix 698) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top, top shield |  |
| 18 | Masterwork Shield of the Tiger (10271, suffix 698) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top, top shield |  |
| 19 | Hyperion Shield of the Tiger (10367, suffix 698) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top, top shield |  |
| 20 | Exalted Shield of the Tiger (14982, suffix 698) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top, top shield |  |
| 21 | Spirit of Aquementas (11904) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top, top held |  |
| 22 | Demon Guard of the Tiger (10366, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top shield |  |
| 27 | Bonecaster's Star of the Tiger (15986, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 28 | Astral Orb of the Tiger (15987, suffix 696) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top, top held |  |
| 74 | Book of the Dead (13353) | 5.8 |  |  |  | 5.8 | 5.5 | 5.8 | unvalued: unmodelled use |  |
| 132 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 152 | Lapidis Tankard of Tidesippe (4696) | -3.6 |  |  |  | -3.6 | -3.6 | -3.6 | unvalued: unmodelled use |  |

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

