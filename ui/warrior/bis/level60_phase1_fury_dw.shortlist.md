# Shortlist: fury_dw

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c25bdcf7892054be2a05`, in 4m10s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.7% (above 8% hit).

Final set: hit 8.7% (above 8% hit).

Weights per point (the six largest):

- current: Crit 11.4394, Hit 6.4072, Strength 0.7027, Agility 0.5712, AttackPower 0.3253, SpellPenetration 0.0905
- below 8% hit: Hit 14.4048, Crit 10.4504, Strength 0.6732, Agility 0.6190, AttackPower 0.3116, SpellPenetration 0.0854
- above 8% hit: Crit 11.4602, Hit 7.5689, Strength 0.7037, Agility 0.5979, AttackPower 0.3258, SpellPenetration 0.0909

## head (39 of 2019 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 48.3 |  |  |  | 48.3 | 61.8 | 50.7 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 24.3 |  |  |  | 24.3 | 39.3 | 26.6 | top, guide |  |
| 3 | Stalwart Helm (250599) | 23.4 |  |  |  | 23.4 | 38.9 | 25.7 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 26.5 |  |  |  | 26.5 | 37.8 | 28.2 | top |  |
| 5 | Helm of Glory (280904) | 31.8 |  |  | 4.8 | 36.6 | 34.8 | 36.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Moon Guard Warhelm (278524) | 36.0 |  |  |  | 36.0 | 33.8 | 36.1 | top |  |
| 7 | Greathelm of the Colossus (278258) | 28.9 |  |  |  | 28.9 | 35.9 | 30.1 | top |  |
| 8 | Mask of Festering Madness (278237) | 23.1 |  |  |  | 23.1 | 34.0 | 25.2 | top |  |
| 9 | Eye of Rend (12587) | 30.9 |  |  |  | 30.9 | 33.0 | 31.5 | top, guide |  |
| 10 | Helm of the Executioner (22411) | 20.2 |  |  |  | 20.2 | 31.7 | 21.9 | top |  |
| 11 | Outlaw's Collar (279253) | 29.2 |  |  |  | 29.2 | 28.7 | 29.7 | top |  |
| 12 | Crown of Heroism (226860) | 24.8 |  |  | 3.9 | 28.7 | 27.1 | 28.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 13 | Ragefury Eyepatch (11735) | 27.1 |  |  |  | 27.1 | 24.9 | 27.1 | top, guide |  |
| 14 | Crown of the Blackmaw (278960) | 26.2 |  |  |  | 26.2 | 24.6 | 26.2 | top |  |
| 15 | Exalted Helmet of the Tiger (14979, suffix 723) | 24.2 |  |  |  | 24.2 | 24.6 | 24.7 | top |  |
| 16 | Supreme Crown of the Tiger (15439, suffix 723) | 24.2 |  |  |  | 24.2 | 24.6 | 24.7 | top |  |
| 17 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 24.2 |  |  |  | 24.2 | 24.6 | 24.7 | top |  |
| 18 | Crown of Tyranny (13359) | 24.5 |  |  |  | 24.5 | 22.9 | 24.5 | top |  |
| 19 | Black Dragonscale Helm (252605) | 23.4 |  |  |  | 23.4 | 23.4 | 24.0 | top |  |
| 23 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 22.9 |  |  |  | 22.9 | 23.3 | 23.4 | top |  |
| 25 | Commander's Helm of the Tiger (10379, suffix 720) | 22.9 |  |  |  | 22.9 | 23.3 | 23.4 | top |  |
| 55 | Shadowcraft Cap (16707) | 15.6 |  |  | 3.3 | 18.9 | 19.7 | 19.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Helm of Valor (16731) | 15.7 |  |  | 3.5 | 19.2 | 19.1 | 19.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Imperial Plate Helm (12427) | 12.6 |  |  | 5.3 | 18.0 | 17.5 | 18.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Faceguard of Heroism (226869) | 12.6 |  |  | 3.9 | 16.5 | 16.0 | 16.5 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 79 | Beaststalker's Cap (16677) | 11.4 |  |  | 3.3 | 14.7 | 15.6 | 15.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Lightforge Helm (16727) | 13.8 |  |  | 0.4 | 14.3 | 14.2 | 14.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Blessed Plate Helm (250593) | 9.0 |  |  | 5.4 | 14.5 | 14.1 | 14.5 | set partner |  |
| 91 | Savage Gladiator Helm (11729) | 12.5 |  |  |  | 12.5 | 12.8 | 12.8 | unvalued: set not in the sim |  |
| 96 | Helm of Wrath (16963) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 107 | Greathelm of Glory (280910) | 11.2 |  |  |  | 11.2 | 10.8 | 11.3 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 124 | Defias Enforcer's Mask (287019) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | unvalued: set not in the sim |  |
| 133 | Wildheart Cowl (16720) | 4.5 |  |  | 3.6 | 8.1 | 7.9 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Coif of Elements (16667) | 5.6 |  |  | 0.4 | 6.0 | 5.8 | 6.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Dreadmist Mask (16698) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Crown (16686) | 0.6 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Devout Crown (16693) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 218 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (27 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 21.8 |  |  |  | 21.8 | 29.2 | 23.2 | top |  |
| 2 | Seed of Unreason (278271) | 23.2 |  |  |  | 23.2 | 21.7 | 23.2 | top, current | yes |
| 3 | Skywarden Pendant (278298) | 13.8 |  |  |  | 13.8 | 22.5 | 15.3 | top |  |
| 4 | Beads of Ogre Might (22150) | 14.2 |  |  |  | 14.2 | 21.9 | 15.4 | top, guide |  |
| 5 | Riptide Pendant (278933) | 20.6 |  |  |  | 20.6 | 19.2 | 20.6 | top |  |
| 6 | Pendant of Celerity (22340) | 12.1 |  |  |  | 12.1 | 20.6 | 13.5 | top, guide |  |
| 7 | Mark of Fordring (15411) | 19.9 |  |  |  | 19.9 | 18.6 | 19.9 | top, guide |  |
| 8 | Sentimental Locket (276740) | 11.3 |  |  |  | 11.3 | 19.1 | 12.5 | top, guide |  |
| 9 | Star of Mystaria (12103) | 8.3 |  |  |  | 8.3 | 18.7 | 9.8 | top |  |
| 10 | Horn of Ve'han (275736) | 8.3 |  |  |  | 8.3 | 18.7 | 9.8 | top, guide |  |
| 11 | Amulet of the Darkmoon (19491) | 17.9 |  |  |  | 17.9 | 18.5 | 18.4 | top, guide |  |
| 12 | Gorget of Remorse (278475) | 14.4 |  |  |  | 14.4 | 18.0 | 15.0 | top |  |
| 13 | Eskhandar's Collar (18205) | 11.4 |  |  | 3.7 | 15.1 | 14.1 | 15.1 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 6.9 |  |  |  | 6.9 | 14.9 | 8.1 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 6.4 |  |  |  | 6.4 | 14.4 | 7.6 | top |  |
| 16 | Prismatic Pendant of the Tiger (12048, suffix 698) | 13.4 |  |  |  | 13.4 | 13.6 | 13.7 | top |  |
| 17 | Vermilion Necklace of the Tiger (12027, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 18 | Granite Necklace of the Tiger (12036, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 19 | Jungle Necklace of the Tiger (12046, suffix 695) | 12.2 |  |  |  | 12.2 | 12.3 | 12.4 | top |  |
| 20 | Whisperchain Amulet (278453) | 11.8 |  |  |  | 11.8 | 10.8 | 11.9 | top |  |
| 21 | Emberfury Talisman (12929) | 11.8 |  |  |  | 11.8 | 10.8 | 11.8 | top, guide |  |
| 22 | Shockseed Amulet (278546) | 11.7 |  |  |  | 11.7 | 10.7 | 11.7 | top |  |
| 25 | Marble Necklace of the Tiger (12034, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 26 | Obsidian Pendant of the Tiger (12035, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 28 | Tempest Talisman (18317) | 11.6 |  |  |  | 11.6 | 10.6 | 11.6 | top |  |
| 78 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Drakefire Amulet (16309) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (43 of 1772 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 29.0 |  |  |  | 29.0 | 36.8 | 30.4 | top |  |
| 2 | Truestrike Shoulders (12927) | 17.4 |  |  |  | 17.4 | 29.1 | 19.2 | top, guide |  |
| 3 | Darkspear Pauldrons (272105) | 26.9 |  |  |  | 26.9 | 27.2 | 27.6 | top |  |
| 4 | Darkspear Epaulets (272106) | 26.9 |  |  |  | 26.9 | 27.2 | 27.6 | top |  |
| 5 | Hermit's Pauldron (275737) | 16.8 |  |  |  | 16.8 | 26.8 | 18.3 | top, guide |  |
| 6 | Twin Fang Mantle (278660) | 22.4 |  |  |  | 22.4 | 26.6 | 23.4 | top |  |
| 7 | Defiler's Plate Spaulders (20212) | 22.4 |  |  | 3.6 | 26.0 | 26.2 | 26.4 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 16.7 |  |  |  | 16.7 | 25.5 | 18.3 | top |  |
| 9 | Wyrmhide Spaulders (12082) | 13.5 |  |  |  | 13.5 | 25.3 | 15.3 | top, guide |  |
| 10 | Shoulders of Glory (280903) | 19.5 |  |  | 4.8 | 24.3 | 24.3 | 24.6 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 11 | Defiler's Leather Shoulders (20194) | 20.0 |  |  | 3.6 | 23.6 | 24.1 | 24.1 | top |  |
| 12 | Spaulders of the King's Hunt (278410) | 14.4 |  |  |  | 14.4 | 23.1 | 15.9 | top |  |
| 13 | Defiler's Lamellar Spaulders (20184) | 22.4 |  |  |  | 22.4 | 22.6 | 22.8 | top |  |
| 14 | Black Dragonscale Shoulders (15051) | 13.0 |  |  | 9.6 | 22.6 | 22.0 | 22.6 | top |  |
| 15 | Lightforge Spaulders (16729) | 14.9 |  |  | 0.4 | 15.4 | 22.6 | 16.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Pauldrons of the Hollow God (278431) | 10.3 |  |  |  | 10.3 | 22.2 | 12.0 | top |  |
| 17 | Savage Gladiator Shoulders (277117) | 14.1 |  |  |  | 14.1 | 21.8 | 15.3 | top, guide: set not in the sim |  |
| 18 | Drake Root Pauldrons (278394) | 21.2 |  |  |  | 21.2 | 21.4 | 21.6 | top |  |
| 19 | Death's Clutch (14503) | 16.6 |  |  |  | 16.6 | 21.6 | 17.6 | top, guide |  |
| 20 | Darkspear Spaulders (272108) | 19.9 |  |  |  | 19.9 | 18.5 | 19.9 | top |  |
| 21 | Shadowcraft Spaulders (16708) | 13.8 |  |  | 3.3 | 17.1 | 19.8 | 17.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Spaulders of Heroism (226858) | 15.3 |  |  | 3.9 | 19.2 | 19.4 | 19.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Shoulders of Glory (273946) | 18.2 |  |  |  | 18.2 | 18.3 | 18.5 | top |  |
| 24 | Pauldrons of Heroism (226867) | 14.1 |  |  | 3.9 | 18.0 | 18.1 | 18.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 26 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 27 | Supreme Shoulders of the Tiger (15441, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 28 | Triumphant Shoulder Pads of the Tiger (15686, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 29 | Dark Warder's Pauldrons (22241) | 17.4 |  |  |  | 17.4 | 17.9 | 17.9 | top, guide |  |
| 45 | Spaulders of Valor (16733) | 12.9 |  |  | 3.5 | 16.3 | 16.4 | 16.6 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defiler's Chain Pauldrons (20158) | 11.4 |  |  | 3.6 | 15.0 | 16.0 | 15.6 | set partner |  |
| 61 | Defias Enforcer's Shoulderpads (276741) | 14.8 |  |  |  | 14.8 | 14.0 | 14.9 | unvalued: set not in the sim |  |
| 73 | Imperial Plate Shoulders (12428) | 8.4 |  |  | 5.3 | 13.8 | 13.4 | 13.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 80 | Stormshroud Shoulders (15058) | 11.4 |  |  | 1.7 | 13.1 | 12.1 | 13.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 94 | Beaststalker's Mantle (16679) | 6.3 |  |  | 3.3 | 9.5 | 10.1 | 9.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Pauldrons of Glory (280909) | 9.8 |  |  |  | 9.8 | 9.4 | 9.9 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 99 | Blessed Plate Pauldrons (250586) | 4.4 |  |  | 5.4 | 9.8 | 9.6 | 9.8 | set partner |  |
| 144 | Pauldrons of Elements (16669) | 3.7 |  |  | 0.4 | 4.1 | 4.0 | 4.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Spaulders (16718) | 0.4 |  |  | 3.6 | 4.0 | 4.0 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Dreadmist Mantle (16701) | 0.6 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Mantle (16689) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Devout Mantle (16695) | 0.2 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 1113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 20.9 |  |  |  | 20.9 | 28.8 | 22.3 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 17.8 |  |  | 3.7 | 21.5 | 28.5 | 22.7 | top |  |
| 3 | Howler's Furs (272414) | 15.5 |  |  |  | 15.5 | 23.1 | 16.7 | top, guide |  |
| 4 | Omenfur Pelt (278962) | 13.5 |  |  |  | 13.5 | 18.3 | 14.5 | top |  |
| 5 | Astral Veil (278539) | 8.1 |  |  |  | 8.1 | 16.8 | 9.4 | top |  |
| 6 | Phantom Commander Cloak (278259) | 15.8 |  |  |  | 15.8 | 16.7 | 16.4 | top |  |
| 7 | Drape of the Black Thorn (278215) | 16.0 |  |  |  | 16.0 | 14.8 | 16.0 | top |  |
| 8 | Cape of the Black Baron (13340) | 15.1 |  |  |  | 15.1 | 15.5 | 15.5 | top, guide |  |
| 9 | Arcanoweave Cloak (272411) | 7.3 |  |  |  | 7.3 | 15.3 | 8.5 | top |  |
| 10 | Decayer's Drape (278270) | 7.0 |  |  |  | 7.0 | 15.0 | 8.2 | top |  |
| 11 | Cloak of Flames (3475) | 6.4 |  |  |  | 6.4 | 14.4 | 7.6 | top |  |
| 12 | Stalwart Cloak (272415) | 6.4 |  |  |  | 6.4 | 14.4 | 7.6 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 14.0 |  |  |  | 14.0 | 14.2 | 14.3 | top |  |
| 14 | Deathguard's Cloak (20068) | 13.9 |  |  |  | 13.9 | 13.7 | 14.1 | top |  |
| 15 | Windserpent Scaled Cloak (284866) | 8.9 |  |  |  | 8.9 | 13.4 | 9.8 | top |  |
| 16 | Master's Cloak of the Tiger (10249, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 17 | Adventurer's Cape of the Tiger (10258, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 18 | Masterwork Cape of the Tiger (10267, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 19 | Supreme Cape of the Tiger (15437, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 20 | Blackveil Cape (11626) | 12.2 |  |  |  | 12.2 | 12.7 | 12.6 | top, guide |  |
| 21 | Shroud of Domination (22337) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | top, guide |  |
| 22 | Councillor's Cloak of the Tiger (10098, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 28 | Elegant Cloak of the Tiger (10212, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 30 | Engraved Cape of the Tiger (10231, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 31 | Celestial Cape of the Tiger (14313, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 33 | Eternal Cloak of the Tiger (14331, suffix 693) | 11.5 |  |  |  | 11.5 | 11.6 | 11.7 | top |  |
| 41 | Fel Cape (279269) | 11.4 |  |  |  | 11.4 | 10.5 | 11.5 | guide |  |
| 50 | Pale Moon Cloak (18734) | 8.2 |  |  |  | 8.2 | 10.4 | 8.6 | guide |  |
| 57 | Horseman's Unyielding Shroud (284100) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | unvalued: set not in the sim |  |

## chest (42 of 2468 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 32.2 |  |  |  | 32.2 | 49.7 | 35.4 | top |  |
| 2 | Dawn Armor (252483) | 39.0 |  |  |  | 39.0 | 47.8 | 41.2 | top, guide |  |
| 3 | Timbermaw Tunic (252484) | 44.9 |  |  |  | 44.9 | 43.8 | 45.4 | top, guide |  |
| 4 | Warplate of Burden (278452) | 43.9 |  |  |  | 43.9 | 43.0 | 44.5 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 34.9 |  |  |  | 34.9 | 43.8 | 36.9 | top |  |
| 6 | Breastplate of Glory (280902) | 24.9 |  |  | 4.8 | 29.7 | 42.8 | 31.7 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 7 | Breastplate of Heroism (226862) | 28.6 |  |  | 3.9 | 32.5 | 40.5 | 34.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 37.9 |  |  |  | 37.9 | 37.1 | 38.4 | top |  |
| 9 | Savage Gladiator Chain (11726) | 36.4 |  |  |  | 36.4 | 35.1 | 36.8 | top, guide: set not in the sim |  |
| 10 | Dynastic Breastplate (279486) | 34.0 |  |  |  | 34.0 | 31.8 | 34.1 | top |  |
| 11 | Furbolg Rib Protector (280084) | 21.0 |  |  |  | 21.0 | 34.0 | 23.3 | top |  |
| 12 | Tunic of the Restless (278449) | 23.5 |  |  |  | 23.5 | 33.0 | 25.5 | top |  |
| 13 | Chestguard of Glory (280908) | 23.8 |  |  |  | 23.8 | 31.5 | 25.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Chain of the Dark Elder (278314) | 30.9 |  |  |  | 30.9 | 30.9 | 31.4 | top |  |
| 15 | Tombstone Breastplate (13944) | 31.3 |  |  |  | 31.3 | 29.0 | 31.4 | top, guide |  |
| 16 | Onyxia Scale Breastplate (15141) | 30.5 |  |  |  | 30.5 | 29.8 | 31.0 | top |  |
| 17 | Shadowcraft Tunic (16721) | 20.0 |  |  | 3.3 | 23.2 | 30.9 | 24.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ogre Forged Hauberk (18530) | 28.5 |  |  |  | 28.5 | 28.2 | 29.0 | top |  |
| 19 | Wildfang Chainmail (278544) | 19.5 |  |  |  | 19.5 | 28.6 | 21.3 | top |  |
| 20 | Robes of Dark Summons (280057) | 12.7 |  |  |  | 12.7 | 27.0 | 14.8 | top |  |
| 21 | Cuirass of the Broken Oath (278275) | 26.3 |  |  |  | 26.3 | 26.5 | 27.0 | top |  |
| 22 | Ritualforged Breastplate (280210) | 26.2 |  |  |  | 26.2 | 26.4 | 26.7 | top |  |
| 23 | Black Dragonscale Breastplate (15050) | 16.3 |  |  | 9.6 | 25.8 | 25.1 | 25.8 | top |  |
| 24 | Convergence Plate (278500) | 25.1 |  |  |  | 25.1 | 24.9 | 25.5 | top |  |
| 25 | Burnished Pridescales (280073) | 17.7 |  |  |  | 17.7 | 25.2 | 18.8 | guide |  |
| 29 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 24.2 |  |  |  | 24.2 | 24.6 | 24.7 | top |  |
| 35 | Stormshroud Armor (15056) | 22.9 |  |  | 1.7 | 24.6 | 22.6 | 24.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Chestguard of Heroism (226872) | 19.5 |  |  | 3.9 | 23.4 | 23.4 | 23.7 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 47 | Defias Enforcer's Chest (287020) | 22.4 |  |  |  | 22.4 | 23.0 | 23.0 | unvalued: set not in the sim |  |
| 59 | Beaststalker's Tunic (16674) | 17.6 |  |  | 3.3 | 20.9 | 21.6 | 21.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Blessed Plate Chest (250594) | 14.8 |  |  | 5.4 | 20.2 | 19.6 | 20.2 | set partner |  |
| 69 | Breastplate of Valor (16730) | 16.3 |  |  | 3.5 | 19.7 | 19.8 | 20.0 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Imperial Plate Chest (12422) | 12.6 |  |  | 5.3 | 18.0 | 17.5 | 18.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 99 | Lightforge Breastplate (16726) | 14.9 |  |  | 0.4 | 15.3 | 14.4 | 15.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Bloodmail Hauberk (14611) | 7.7 |  |  | 5.0 | 12.7 | 12.4 | 12.7 | set partner |  |
| 146 | Wildheart Vest (16706) | 0.2 |  |  | 3.6 | 3.8 | 3.8 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Vest of Elements (16666) | 1.5 |  |  | 0.4 | 1.9 | 1.8 | 1.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Magister's Robes (16688) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Devout Robe (16690) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Dreadmist Robe (16700) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 257 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 287 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (40 of 1538 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 17.8 |  |  |  | 17.8 | 24.9 | 19.0 | top, current | yes |
| 2 | Bearclaw Bracers (278322) | 20.6 |  |  |  | 20.6 | 19.2 | 20.6 | top |  |
| 3 | Spike Crested Bracers (280061) | 12.3 |  |  |  | 12.3 | 19.2 | 13.3 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 18.6 |  |  |  | 18.6 | 19.2 | 19.1 | top |  |
| 5 | Slashclaw Bracers (13211) | 10.4 |  |  |  | 10.4 | 18.7 | 11.8 | top |  |
| 6 | Berserker Bracers (19578) | 17.9 |  |  |  | 17.9 | 17.7 | 18.2 | top, guide |  |
| 7 | Blackmist Armguards (12966) | 9.9 |  |  |  | 9.9 | 17.8 | 11.1 | top, guide |  |
| 8 | Gargantuan Wristguards (280010) | 11.6 |  |  |  | 11.6 | 17.8 | 12.6 | top, guide |  |
| 9 | Forest Stalker's Bracers (19589) | 16.0 |  |  |  | 16.0 | 16.6 | 16.5 | top |  |
| 10 | Vambraces of the Sadist (13400) | 16.4 |  |  |  | 16.4 | 15.2 | 16.4 | top, guide |  |
| 11 | Black Court Bindings (279047) | 8.3 |  |  |  | 8.3 | 16.2 | 9.5 | top |  |
| 12 | Berserker Bracers (19580) | 15.9 |  |  |  | 15.9 | 15.8 | 16.1 | top |  |
| 13 | Bracers of Royal Authority (278549) | 15.5 |  |  |  | 15.5 | 14.8 | 15.5 | top |  |
| 14 | Bracers of Natural Order (278458) | 15.1 |  |  |  | 15.1 | 15.0 | 15.3 | top |  |
| 15 | Dreamsap Wristguards (278542) | 7.1 |  |  |  | 7.1 | 15.0 | 8.3 | top |  |
| 16 | Bands of the Abyss (278435) | 14.3 |  |  |  | 14.3 | 14.9 | 14.8 | top |  |
| 17 | Bracers of Heroism (226863) | 10.6 |  |  | 3.9 | 14.5 | 14.4 | 14.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Time-Forgotten Bindings (287041) | 6.4 |  |  |  | 6.4 | 14.4 | 7.6 | top |  |
| 19 | Dream Prison Shackles (278507) | 6.9 |  |  |  | 6.9 | 14.0 | 8.0 | top |  |
| 20 | Bracers of the Eclipse (18375) | 13.5 |  |  |  | 13.5 | 13.7 | 13.8 | top, guide |  |
| 21 | Blessed Plate Bracers (250590) | 8.0 |  |  | 5.4 | 13.4 | 13.0 | 13.4 | top |  |
| 22 | Mighty Armsplints of the Tiger (10147, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 23 | Mercurial Bracers of the Tiger (10156, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 24 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 25 | Masterwork Bracers of the Tiger (10265, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 26 | Emberplate Armguards of the Tiger (11767, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 27 | Supreme Bracers of the Tiger (15436, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 28 | Triumphant Bracers of the Tiger (15679, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 30 | Beaststalker's Bindings (16681) | 8.6 |  |  | 3.3 | 11.8 | 12.5 | 12.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Shadowcraft Bracers (16710) | 8.6 |  |  | 3.3 | 11.8 | 12.5 | 12.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Gordok Bracers of Power (18533) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | guide |  |
| 54 | Imperial Plate Bracers (12425) | 6.3 |  |  | 5.3 | 11.7 | 11.4 | 11.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Wristguards of Heroism (226865) | 7.3 |  |  | 3.9 | 11.2 | 11.1 | 11.3 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 70 | Bracers of Valor (16735) | 6.6 |  |  | 3.5 | 10.1 | 10.0 | 10.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Lightforge Bracers (16722) | 8.5 |  |  | 0.4 | 8.9 | 8.9 | 9.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Bracers (16714) | 3.7 |  |  | 3.6 | 7.3 | 7.1 | 7.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Bindings of Elements (16671) | 2.2 |  |  | 0.4 | 2.6 | 5.0 | 3.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Dreadmist Bracers (16703) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Devout Bracers (16697) | 0.2 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Magister's Bindings (16683) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 1905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grips of Fading Life (278239) | 35.4 |  |  |  | 35.4 | 33.2 | 35.5 | top |  |
| 2 | Gloves of Stolen Divinity (280209) | 31.2 |  |  |  | 31.2 | 30.9 | 31.8 | top |  |
| 3 | Great-Horn Gauntlets (278537) | 21.2 |  |  |  | 21.2 | 28.5 | 22.3 | top |  |
| 4 | Gauntlets of Heroism (226861) | 24.1 |  |  | 3.9 | 28.0 | 26.4 | 28.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Starbreaker Gauntlets (278496) | 27.6 |  |  |  | 27.6 | 25.9 | 27.6 | top |  |
| 6 | Longwatch Handguards (278205) | 26.9 |  |  |  | 26.9 | 27.2 | 27.6 | top |  |
| 7 | Voone's Vice Grips (13963) | 14.8 |  |  |  | 14.8 | 27.2 | 16.7 | top, guide |  |
| 8 | Devilsaur Gauntlets (15063) | 20.5 |  |  | 6.4 | 27.0 | 25.6 | 27.0 | top, guide |  |
| 9 | Stormshroud Gloves (21278) | 17.8 |  |  | 1.7 | 19.5 | 26.5 | 20.7 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 10 | Gloves of Bitter Service (278464) | 19.1 |  |  |  | 19.1 | 26.5 | 20.2 | top |  |
| 11 | Gemcutter's Grips (278918) | 26.2 |  |  |  | 26.2 | 24.6 | 26.2 | top |  |
| 12 | Raider Gauntlets (272095) | 25.3 |  |  |  | 25.3 | 25.0 | 25.6 | top, guide |  |
| 13 | Bloodmail Gauntlets (14615) | 19.2 |  |  | 5.0 | 24.2 | 22.9 | 24.2 | top |  |
| 14 | Raider Gloves (272099) | 23.2 |  |  |  | 23.2 | 24.1 | 23.9 | top |  |
| 15 | Gauntlets of Glory (280899) | 18.7 |  |  | 4.8 | 23.5 | 23.6 | 23.8 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 16 | Gauntlets of Accuracy (18349) | 15.0 |  |  |  | 15.0 | 23.7 | 16.5 | top, guide |  |
| 17 | Timbermaw Brawlers (19049) | 22.8 |  |  |  | 22.8 | 22.8 | 23.1 | top, guide |  |
| 18 | Storm Gauntlets (12632) | 7.4 | 7.0 |  |  | 14.4 | 22.3 | 15.6 | top |  |
| 19 | Raider Gauntlets (272096) | 21.9 |  |  |  | 21.9 | 21.7 | 22.2 | top |  |
| 20 | Huntmaster's Gauntlets (278277) | 21.9 |  |  |  | 21.9 | 21.6 | 22.1 | top |  |
| 21 | Death Grips (18722) | 18.7 |  |  |  | 18.7 | 22.0 | 19.3 | top, guide |  |
| 22 | Raider Gloves (272100) | 20.2 |  |  |  | 20.2 | 21.0 | 20.8 | top |  |
| 23 | Godhunter Grips (278390) | 19.9 |  |  |  | 19.9 | 20.1 | 20.3 | top |  |
| 24 | Vice Grips of the Tiger (9640, suffix 701) | 19.3 |  |  |  | 19.3 | 19.2 | 19.6 | top |  |
| 25 | Reiver Claws (13162) | 19.2 |  |  |  | 19.2 | 17.9 | 19.2 | top |  |
| 29 | Shadowcraft Gloves (16712) | 14.3 |  |  | 3.3 | 17.6 | 18.0 | 18.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Gauntlets of Valor (16737) | 13.7 |  |  | 3.5 | 17.1 | 16.8 | 17.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Handguards of Glory (280905) | 15.2 |  |  |  | 15.2 | 15.1 | 15.4 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 72 | Heavy Thorium Gauntlets (279264) | 14.8 |  |  |  | 14.8 | 14.1 | 14.8 | guide |  |
| 73 | Dreadmist Wraps (16705) | 6.4 |  |  | 0.3 | 6.7 | 14.7 | 7.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Imperial Plate Gauntlets (250589) | 8.4 |  |  | 5.3 | 13.8 | 13.4 | 13.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 82 | Gauntlets of Elements (16672) | 6.1 |  |  | 0.4 | 6.5 | 13.7 | 7.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Beaststalker's Gloves (16676) | 8.0 |  |  | 3.3 | 11.3 | 11.9 | 11.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Handguards of Heroism (226870) | 7.7 |  |  | 3.9 | 11.6 | 11.3 | 11.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 113 | Lightforge Gauntlets (16724) | 9.8 |  |  | 0.4 | 10.3 | 9.9 | 10.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Blessed Plate Gauntlet (250588) | 4.0 |  |  | 5.4 | 9.4 | 9.2 | 9.4 | set partner |  |
| 124 | Savage Gladiator Grips (11730) | 8.7 |  |  |  | 8.7 | 8.9 | 8.9 | unvalued: set not in the sim |  |
| 164 | Wildheart Gloves (16717) | 0.2 |  |  | 3.6 | 3.8 | 3.8 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Gloves (16684) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Devout Gloves (16692) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (36 of 1777 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shattering Star Girdle (278303) | 25.9 |  |  |  | 25.9 | 28.4 | 26.5 | top |  |
| 2 | Marksman's Girdle (22232) | 18.4 |  |  |  | 18.4 | 27.4 | 20.1 | top |  |
| 3 | Defiler's Plate Girdle (20204) | 23.4 |  |  | 3.6 | 27.0 | 25.5 | 27.0 | top |  |
| 4 | Moonsplitter Cord (278308) | 25.7 |  |  |  | 25.7 | 25.8 | 26.4 | top |  |
| 5 | Defiler's Chain Girdle (20150) | 22.5 |  |  | 3.6 | 26.1 | 24.6 | 26.1 | top |  |
| 6 | Defiler's Leather Girdle (20190) | 22.5 |  |  | 3.6 | 26.1 | 24.6 | 26.1 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 25.6 |  |  |  | 25.6 | 25.4 | 26.0 | top |  |
| 8 | Girdle of the Drowned (278424) | 18.4 |  |  |  | 18.4 | 25.9 | 19.6 | top |  |
| 9 | Valiant's Waistguard (272403) | 23.5 |  |  |  | 23.5 | 24.3 | 24.2 | top, guide |  |
| 10 | Brigam Girdle (13142) | 16.2 |  |  |  | 16.2 | 23.8 | 17.4 | top, guide |  |
| 11 | Might of the Timbermaw (19044) | 22.8 |  |  |  | 22.8 | 22.8 | 23.1 | top, guide |  |
| 12 | Defiler's Lamellar Girdle (20177) | 22.0 |  |  |  | 22.0 | 20.5 | 22.0 | top |  |
| 13 | Wildkeeper's Cord (278204) | 9.6 |  |  |  | 9.6 | 21.6 | 11.4 | top |  |
| 14 | Omokk's Girth Restrainer (13959) | 21.3 |  |  |  | 21.3 | 19.9 | 21.3 | top, guide |  |
| 15 | Belt of Faded Steps (278416) | 21.3 |  |  |  | 21.3 | 19.9 | 21.3 | top |  |
| 16 | Bloodmail Belt (14614) | 15.3 |  |  | 5.0 | 20.3 | 20.5 | 20.6 | top |  |
| 17 | Belt of Heroism (226864) | 16.3 |  |  | 3.9 | 20.1 | 20.2 | 20.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Warpwood Binding (18393) | 18.9 |  |  |  | 18.9 | 18.5 | 19.2 | top |  |
| 19 | Defiler's Lamellar Girdle (20179) | 19.2 |  |  |  | 19.2 | 17.9 | 19.2 | top |  |
| 20 | Defiler's Plate Girdle (20205) | 18.5 |  |  |  | 18.5 | 17.2 | 18.5 | top |  |
| 21 | Shadowcraft Belt (16713) | 14.3 |  |  | 3.3 | 17.6 | 18.0 | 18.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Defiler's Chain Girdle (20151) | 17.9 |  |  |  | 17.9 | 16.7 | 18.0 | top |  |
| 23 | Defiler's Leather Girdle (20193) | 17.9 |  |  |  | 17.9 | 16.7 | 18.0 | top |  |
| 30 | Winterhide Cinch (278616) | 17.3 |  |  |  | 17.3 | 17.5 | 17.6 | current | yes |
| 32 | Belt of Valor (16736) | 13.8 |  |  | 3.5 | 17.3 | 17.2 | 17.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Cliff Walker's Cinch (260184) | 16.5 |  |  |  | 16.5 | 16.4 | 16.7 | guide |  |
| 43 | Blessed Plate Belt (250592) | 11.1 |  |  | 5.4 | 16.5 | 16.0 | 16.5 | set partner |  |
| 46 | Waistguard of Heroism (226866) | 12.0 |  |  | 3.9 | 15.9 | 15.7 | 16.0 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 71 | Beaststalker's Belt (16680) | 11.3 |  |  | 3.3 | 14.6 | 14.8 | 14.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Lightforge Belt (16723) | 10.6 |  |  | 0.4 | 11.1 | 14.8 | 11.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Imperial Plate Belt (12424) | 8.4 |  |  | 5.3 | 13.8 | 13.4 | 13.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 132 | Cord of Elements (16673) | 6.5 |  |  | 0.4 | 6.9 | 6.7 | 7.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Wildheart Belt (16716) | 0.2 |  |  | 3.6 | 3.8 | 3.8 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Dreadmist Belt (16702) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Magister's Belt (16685) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Belt (16696) | 0.2 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2132 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 45.3 |  |  |  | 45.3 | 59.5 | 47.7 | top, current | yes |
| 2 | Outrider's Chain Leggings (22673) | 37.8 |  |  |  | 37.8 | 46.5 | 40.0 | top |  |
| 3 | Legplates of Glory (280901) | 32.4 |  |  | 4.8 | 37.2 | 45.3 | 38.8 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Outrider's Plate Legguards (22651) | 37.5 |  |  |  | 37.5 | 43.7 | 38.7 | top, guide |  |
| 5 | Cloudkeeper Legplates (14554) | 25.5 | 11.6 |  |  | 37.1 | 37.5 | 37.7 | top |  |
| 6 | Mortal King Legguards (278486) | 37.0 |  |  |  | 37.0 | 35.9 | 37.4 | top |  |
| 7 | Legplates of Glory (273944) | 29.8 |  |  |  | 29.8 | 37.1 | 31.3 | top |  |
| 8 | Undertow Legplates (278932) | 36.1 |  |  |  | 36.1 | 33.9 | 36.2 | top |  |
| 9 | Plaguehound Leggings (18736) | 23.5 |  |  |  | 23.5 | 33.0 | 25.5 | top, guide |  |
| 10 | Devilsaur Leggings (15062) | 26.4 |  |  | 6.4 | 32.8 | 31.2 | 32.9 | top, guide |  |
| 11 | Blademaster Leggings (12963) | 25.7 |  |  |  | 25.7 | 32.3 | 26.8 | top, guide |  |
| 12 | Nightsaber Leggings (279488) | 21.8 |  |  |  | 21.8 | 31.1 | 23.7 | top |  |
| 13 | Warbear Woolies (15065) | 30.0 |  |  |  | 30.0 | 30.0 | 30.5 | top |  |
| 14 | Legplates of Heroism (226859) | 25.8 |  |  | 3.9 | 29.7 | 29.5 | 30.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Leggings of Borrowed Flesh (278436) | 29.1 |  |  |  | 29.1 | 29.6 | 30.0 | top |  |
| 16 | Legguards of Bitter Cold (278611) | 29.7 |  |  |  | 29.7 | 28.0 | 29.8 | top |  |
| 17 | Outrider's Leather Pants (22740) | 27.4 |  |  |  | 27.4 | 27.8 | 28.2 | top |  |
| 18 | Azerothium Legplates (279265) | 27.1 |  |  |  | 27.1 | 27.3 | 27.7 | top |  |
| 19 | Black Dragonscale Leggings (15052) | 17.6 |  |  | 9.6 | 27.1 | 26.4 | 27.1 | top |  |
| 20 | Dusksong Dungarees (278294) | 26.3 |  |  |  | 26.3 | 26.5 | 27.0 | top |  |
| 21 | Leggings of the White Summit (278319) | 26.9 |  |  |  | 26.9 | 25.3 | 26.9 | top |  |
| 22 | Defias Enforcer's Legguards (276746) | 17.8 |  |  |  | 17.8 | 26.8 | 19.5 | top, unvalued: set not in the sim |  |
| 23 | Pristine Scorpid Leggings (252606) | 26.2 |  |  |  | 26.2 | 24.6 | 26.3 | top |  |
| 24 | Legplates of Valor (16732) | 22.4 |  |  | 3.5 | 25.9 | 25.8 | 26.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Stormshroud Pants (15057) | 22.9 |  |  | 1.7 | 24.6 | 22.6 | 24.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Beaststalker's Pants (16678) | 19.1 |  |  | 3.3 | 22.3 | 23.4 | 23.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Bloodmail Legguards (14612) | 17.4 |  |  | 5.0 | 22.4 | 22.5 | 22.7 | set partner |  |
| 64 | Lightforge Legplates (16728) | 19.2 |  |  | 0.4 | 19.6 | 19.5 | 19.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Savage Gladiator Leggings (11728) | 18.7 |  |  |  | 18.7 | 19.2 | 19.2 | unvalued: set not in the sim |  |
| 78 | Shadowcraft Pants (16709) | 14.3 |  |  | 3.3 | 17.5 | 18.7 | 18.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Leggings (12429) | 12.6 |  |  | 5.3 | 18.0 | 17.5 | 18.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 89 | Handcrafted Mastersmith Leggings (13498) | 17.6 |  |  |  | 17.6 | 16.8 | 17.6 | guide |  |
| 99 | Legguards of Heroism (226868) | 11.2 |  |  | 3.9 | 15.1 | 14.6 | 15.1 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 106 | Legguards of Glory (280907) | 14.1 |  |  |  | 14.1 | 13.5 | 14.1 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 107 | Magister's Leggings (16687) | 6.2 |  |  | 0.3 | 6.5 | 13.7 | 7.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Wildheart Kilt (16719) | 8.9 |  |  | 3.6 | 12.5 | 12.1 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Blessed Plate Leggings (250591) | 5.7 |  |  | 5.4 | 11.1 | 10.8 | 11.1 | set partner |  |
| 158 | Krol'dok Warplate Legplates (287013) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | unvalued: set not in the sim |  |
| 170 | Kilt of Elements (16668) | 1.0 |  |  | 0.4 | 1.4 | 1.4 | 1.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Dreadmist Leggings (16699) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Skirt (16694) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (43 of 1780 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greaves of Glory (280900) | 27.6 |  |  | 4.8 | 32.4 | 30.7 | 32.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Battleboots of Heroism (226857) | 20.5 |  |  | 3.9 | 24.3 | 31.7 | 25.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Bloodmail Boots (14616) | 17.3 |  |  | 5.0 | 22.3 | 30.4 | 23.7 | top |  |
| 4 | Boots of Emerald Lightning (278444) | 18.4 |  |  |  | 18.4 | 27.4 | 20.1 | top |  |
| 5 | Windreaver Greaves (13967) | 17.8 |  |  |  | 17.8 | 26.8 | 19.5 | top, guide |  |
| 6 | Greaves of Glory (273947) | 26.2 |  |  |  | 26.2 | 24.6 | 26.2 | top |  |
| 7 | Ashleaf Treads (278409) | 17.6 |  |  |  | 17.6 | 25.9 | 18.9 | top |  |
| 8 | Summitrider Footpads (278274) | 11.5 |  |  |  | 11.5 | 25.9 | 13.6 | top |  |
| 9 | Pulsewalker Boots (278919) | 25.1 |  |  |  | 25.1 | 25.3 | 25.8 | top |  |
| 10 | Stillwater Striders (278930) | 25.1 |  |  |  | 25.1 | 25.3 | 25.8 | top |  |
| 11 | Grovewalker Treads (278211) | 22.0 |  |  |  | 22.0 | 22.5 | 22.5 | top |  |
| 12 | Foreststalker Treads (278480) | 21.7 |  |  |  | 21.7 | 21.6 | 22.2 | top |  |
| 13 | Sabatons of Heroism (226871) | 12.9 |  |  | 3.9 | 16.8 | 22.0 | 17.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 14 | Defiler's Plate Greaves (20208) | 16.7 |  |  | 3.6 | 20.3 | 20.5 | 20.6 | top |  |
| 15 | Shadowcraft Boots (16711) | 13.9 |  |  | 3.3 | 17.2 | 20.6 | 18.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Rootbreaker Boots (278214) | 20.1 |  |  |  | 20.1 | 20.2 | 20.4 | top |  |
| 17 | Drudge Boots (21532) | 18.8 |  |  |  | 18.8 | 19.3 | 19.3 | top |  |
| 18 | Masterwork Boots of the Tiger (10270, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 19 | Supreme Shoes of the Tiger (15435, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 20 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 21 | Apprentice's Protective Treads (280078) | 17.7 |  |  |  | 17.7 | 17.3 | 18.0 | top |  |
| 22 | Dunestalker's Boots (20715) | 17.2 |  |  |  | 17.2 | 17.8 | 17.7 | top |  |
| 24 | Battlechaser's Greaves (12555) | 17.3 |  |  |  | 17.3 | 17.5 | 17.6 | top, guide |  |
| 25 | Exalted Sabatons of the Tiger (14978, suffix 707) | 17.3 |  |  |  | 17.3 | 17.5 | 17.6 | top |  |
| 41 | Beaststalker's Boots (16675) | 12.0 |  |  | 3.3 | 15.2 | 16.3 | 15.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defiler's Leather Boots (20186) | 12.1 |  |  | 3.6 | 15.7 | 16.0 | 16.0 | set partner |  |
| 50 | Savage Gladiator Greaves (11731) | 14.9 |  |  |  | 14.9 | 15.3 | 15.3 | unvalued: set not in the sim |  |
| 51 | Lavawalker Greaves (13527) | 11.6 |  |  |  | 11.6 | 15.3 | 12.2 | guide |  |
| 55 | Greaves of Withering Despair (22240) | 7.0 |  |  |  | 7.0 | 15.0 | 8.2 | guide |  |
| 56 | Blessed Plate Boots (250587) | 9.5 |  |  | 5.4 | 14.9 | 14.5 | 14.9 | set partner |  |
| 60 | Imperial Plate Boots (12426) | 9.1 |  |  | 5.3 | 14.5 | 14.1 | 14.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Defiler's Chain Greaves (20154) | 8.6 |  |  | 3.6 | 12.2 | 12.9 | 12.6 | set partner |  |
| 81 | Boots of Valor (16734) | 9.2 |  |  | 3.5 | 12.7 | 12.6 | 12.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Furbolg Berserker's Boots (287033) | 12.6 |  |  |  | 12.6 | 12.1 | 12.7 | guide |  |
| 108 | Sabatons of Glory (280906) | 9.8 |  |  |  | 9.8 | 9.4 | 9.9 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 114 | Defias Enforcer's Prowlers (287021) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | unvalued: set not in the sim |  |
| 125 | Lightforge Boots (16725) | 7.7 |  |  | 0.4 | 8.2 | 7.8 | 8.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Boots of Elements (16670) | 5.9 |  |  | 0.4 | 6.4 | 6.8 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Boots (16715) | 0.2 |  |  | 3.6 | 3.8 | 3.8 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Boots (16682) | 0.5 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Dreadmist Sandals (16704) | 0.5 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Devout Sandals (16691) | 0.2 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Stormcloth Boots (10039) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: set not in the sim |  |

## finger (29 of 831 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 17.0 |  |  |  | 17.0 | 29.7 | 19.1 | top |  |
| 2 | Don Julio's Band (19325) | 22.4 |  |  |  | 22.4 | 29.2 | 23.6 | top, current | yes |
| 3 | Warden's Signet of Ferocity (275981) | 17.5 |  |  |  | 17.5 | 25.0 | 18.6 | top, guide |  |
| 4 | Watcher's Signet of Ferocity (275976) | 16.2 |  |  |  | 16.2 | 23.8 | 17.3 | top |  |
| 5 | Loop of Lingering Echoes (278433) | 23.2 |  |  |  | 23.2 | 21.7 | 23.2 | top, current | yes |
| 6 | Cutthroat's Signet (272408) | 14.4 |  |  |  | 14.4 | 23.1 | 15.9 | top, guide |  |
| 7 | Ring of Last Light (278311) | 22.0 |  |  |  | 22.0 | 20.5 | 22.0 | top |  |
| 8 | Tracker's Signet of Ferocity (275972) | 14.2 |  |  |  | 14.2 | 21.9 | 15.4 | top |  |
| 9 | Blackstone Ring (17713) | 12.9 |  |  |  | 12.9 | 20.6 | 14.1 | top, guide |  |
| 10 | Initiate's Signet of Ferocity (275968) | 12.9 |  |  |  | 12.9 | 20.6 | 14.1 | top |  |
| 11 | Tarnished Elven Ring (18500) | 12.1 |  |  |  | 12.1 | 20.6 | 13.5 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 8.5 |  |  |  | 8.5 | 18.0 | 9.9 | top |  |
| 13 | Signet of the Soulless Rider (284102) | 13.0 |  |  |  | 13.0 | 16.6 | 13.6 | top, unvalued: set not in the sim |  |
| 14 | Venomvessel Ring (280015) | 7.0 |  |  |  | 7.0 | 15.8 | 8.3 | top, guide |  |
| 15 | Engraved Band (260219) | 15.6 |  |  |  | 15.6 | 14.7 | 15.6 | top, guide |  |
| 16 | Painweaver Band (13098) | 15.3 |  |  |  | 15.3 | 14.2 | 15.4 | top, guide |  |
| 17 | Rune Band of Wizardry (22339) | 7.1 |  |  |  | 7.1 | 15.1 | 8.3 | top, guide |  |
| 18 | Legionnaire's Band (19510) | 14.7 |  |  |  | 14.7 | 14.9 | 15.0 | top |  |
| 19 | Channeler's Ring (272406) | 6.9 |  |  |  | 6.9 | 14.9 | 8.1 | top |  |
| 20 | Ring of Demonic Guile (18314) | 6.4 |  |  |  | 6.4 | 14.4 | 7.6 | top, guide |  |
| 21 | Opal Ring of the Tiger (11980, suffix 699) | 14.0 |  |  |  | 14.0 | 14.2 | 14.3 | top |  |
| 22 | Prismatic Band of the Tiger (12017, suffix 698) | 13.4 |  |  |  | 13.4 | 13.6 | 13.7 | top |  |
| 23 | Peridot Circle of the Tiger (11979, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 24 | Vermilion Band of the Tiger (11992, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 25 | Granite Ring of the Tiger (12005, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 26 | Jungle Ring of the Tiger (12016, suffix 696) | 12.7 |  |  |  | 12.7 | 12.9 | 13.0 | top |  |
| 27 | Band of the Better Half (284716) | 12.6 |  |  |  | 12.6 | 12.1 | 12.7 | unvalued: set not in the sim |  |
| 60 | Band of the Ogre King (18522) | 9.8 |  |  |  | 9.8 | 9.4 | 9.9 | guide |  |
| 130 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Heart of Wyrmthalak (22321) | 0.0 | 23.6 |  |  | 23.6 | 23.6 | 23.6 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 11.4 | 11.3 |  |  | 22.7 | 21.7 | 22.7 | top, current | yes |
| 3 | Darkmoon Card: Maelstrom (19289) | 0.0 | 21.5 |  |  | 21.5 | 21.5 | 21.5 | top |  |
| 4 | Hand of Justice (11815) | 3.9 | 16.2 |  |  | 20.1 | 19.9 | 20.1 | top, guide |  |
| 5 | Prism of Duality (278304) | 7.7 |  |  |  | 7.7 | 17.3 | 9.1 | top |  |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 7 | Rune of the Guard Captain (19120) | 9.0 |  |  |  | 9.0 | 14.4 | 9.9 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 6.4 |  |  |  | 6.4 | 14.4 | 7.6 | top, guide |  |
| 9 | Behemoth Bones (280065) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top |  |
| 10 | Counterattack Lodestone (18537) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | top, guide |  |
| 11 | The Hanging Thread (278939) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | top |  |
| 12 | Barov Peasant Caller (14022) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top |  |
| 13 | Lucky Shovelnose Tuft (280060) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top, guide |  |
| 14 | Cannonball Runner (13382) | 3.2 |  |  |  | 3.2 | 7.2 | 3.8 | top, guide: unmodelled use |  |
| 15 | Vigilance Charm (18370) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 16 | Jewel of the Guard Captain (270225) | 6.2 |  |  |  | 6.2 | 5.7 | 6.2 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide |  |
| 18 | Flamebreak Talisman (280071) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 21 | Winds of Tanaris (286556) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | top |  |
| 22 | Scalding Flamehoof (280074) | 5.1 |  |  |  | 5.1 | 5.2 | 5.2 | guide |  |
| 30 | Adaptive Combat Assistant (272437) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | guide |  |
| 31 | Infernal Lasso (219345) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Teebu's Blazing Longsword (1728) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, current | yes |
| 2 | Deathbringer (17068) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 3 | Ironfoe (11684) | 0.0 | 54.3 | -58.5 |  | -4.2 | -4.2 | -4.2 | top, guide |  |
| 4 | Dal'Rend's Sacred Charge (12940) | 14.3 |  | -27.8 | 8.1 | -5.4 | -6.5 | -5.4 | top, guide |  |
| 5 | Sword of Zeal (6622) | 0.0 | 22.2 | -28.5 |  | -6.3 | -6.3 | -6.3 | top, guide |  |
| 6 | Dreadmire Hatchet (278227) | 7.7 |  | -14.8 |  | -7.1 | -7.4 | -7.1 | top |  |
| 7 | Thrash Blade (17705) | 0.0 | 44.5 | -54.1 |  | -9.6 | -9.6 | -9.6 | top |  |
| 8 | Vis'kag the Bloodletter (17075) | 0.0 | 13.0 | -23.8 |  | -10.8 | -10.8 | -10.8 | top |  |
| 9 | Deepscar Knucklebreaker (278555) | 11.6 |  | -24.2 |  | -12.6 | -13.4 | -12.6 | top |  |
| 10 | Krol Blade (2244) | 16.4 |  | -29.8 |  | -13.4 | -14.6 | -13.4 | top |  |
| 11 | Yjn'raathma, Sword of the Still Wind (278224) | 5.7 |  | -22.6 |  | -16.9 | -16.4 | -16.6 | top |  |
| 12 | Ironwood Blade (279259) | 12.0 |  | -36.6 |  | -24.6 | -16.8 | -23.4 | top, guide |  |
| 13 | Axe of the Deep Woods (811) | 0.0 | 14.2 | -33.5 |  | -19.4 | -19.4 | -19.4 | top |  |
| 14 | Frostbite (19103) | 10.5 |  | -30.2 |  | -19.6 | -20.1 | -19.6 | top |  |
| 15 | Rumination (278218) | 6.5 |  | -28.5 |  | -22.0 | -22.3 | -22.0 | top |  |
| 16 | Legionnaire's Sword (19550) | 9.1 |  | -33.7 |  | -24.5 | -24.9 | -24.5 | top |  |
| 17 | Blade of Senseless Slaughter (284101) | 10.0 |  | -36.3 |  | -26.3 | -26.4 | -26.1 | top, unvalued: set not in the sim |  |
| 18 | Frostguard (12797) | 0.0 |  | -28.5 |  | -28.5 | -28.5 | -28.5 | top |  |
| 19 | Rivenspike (13286) | 0.0 | -1.2 | -30.9 |  | -32.1 | -32.1 | -32.1 | top |  |
| 20 | Greenhammer (279261) | 11.0 |  | -51.6 |  | -40.6 | -32.2 | -39.2 | top, guide |  |
| 21 | Mass of McGowan (13006) | 7.0 |  | -39.7 |  | -32.6 | -32.9 | -32.6 | top |  |
| 27 | Demonfork (12621) | 0.0 |  | -36.8 |  | -36.8 | -36.8 | -36.8 | unvalued: unmodelled chance on hit |  |
| 38 | Skullforge Reaver (13361) | 0.0 | 2.2 | -46.7 |  | -44.6 | -44.6 | -44.6 | guide |  |
| 66 | Quel'Serrar (18348) | 0.0 |  | -61.4 |  | -61.4 | -61.4 | -61.4 | guide |  |
| 76 | Felstriker (12590) | 0.0 | 34.7 | -102.9 |  | -68.2 | -68.2 | -68.2 | guide |  |
| 77 | Serenity (12781) | 0.0 |  | -68.9 |  | -68.9 | -68.9 | -68.9 | unvalued: unmodelled chance on hit |  |
| 84 | Eskhandar's Right Claw (18203) | 0.0 | 38.4 | -115.9 | 3.7 | -73.9 | -73.9 | -73.9 | set partner |  |
| 111 | Mirah's Song (15806) | 11.5 |  | -99.0 |  | -87.6 | -87.4 | -87.3 | guide |  |
| 142 | Flurry Axe (871) | 0.0 | 46.8 | -149.2 |  | -102.3 | -102.3 | -102.3 | current |  |
| 150 | Jang'thraze the Protector (9380) | 0.0 |  | -109.2 |  | -109.2 | -109.2 | -109.2 | unvalued: unmodelled use, chance on hit |  |
| 151 | Jang'thraze the Protector (11086) | 0.0 |  | -109.2 |  | -109.2 | -109.2 | -109.2 | unvalued: unmodelled use, chance on hit |  |
| 155 | Silent Fang (13953) | 0.0 |  | -111.9 |  | -111.9 | -111.9 | -111.9 | unvalued: unmodelled chance on hit |  |
| 158 | Hurd Smasher (13198) | 0.0 |  | -112.8 |  | -112.8 | -112.8 | -112.8 | unvalued: unmodelled chance on hit |  |
| 164 | Fist of the Damned (10804) | 0.0 |  | -114.4 |  | -114.4 | -114.4 | -114.4 | unvalued: unmodelled chance on hit |  |
| 186 | Fist of Stone (17733) | 0.0 |  | -124.4 |  | -124.4 | -124.4 | -124.4 | unvalued: unmodelled chance on hit |  |
| 187 | Fist of Stone (17943) | 0.0 |  | -124.4 |  | -124.4 | -124.4 | -124.4 | unvalued: unmodelled chance on hit |  |
| 212 | Enchanted Azsharite Felbane Dagger (10697) | 5.9 |  | -144.4 |  | -138.5 | -138.8 | -138.5 | unvalued: unmodelled use |  |
| 223 | Julie's Dagger (6660) | 0.0 |  | -152.9 |  | -152.9 | -152.9 | -152.9 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 602 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironwood Blade (279259) | 12.0 |  | 23.9 |  | 35.9 | 43.7 | 37.1 | top, guide |  |
| 2 | Greenhammer (279261) | 11.0 |  | 19.9 |  | 30.9 | 39.3 | 32.3 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 38.6 |  |  | 38.6 | 38.6 | 38.6 | top, current | yes |
| 4 | Sacred Glade Talwar (278447) | 10.8 |  | 26.4 |  | 37.2 | 37.4 | 37.4 | top |  |
| 5 | Dreadmire Hatchet (278227) | 7.7 |  | 26.8 |  | 34.5 | 34.2 | 34.5 | top |  |
| 6 | Yjn'raathma, Sword of the Still Wind (278224) | 5.7 |  | 26.7 |  | 32.4 | 32.8 | 32.6 | top |  |
| 7 | Deepscar Knucklebreaker (278555) | 11.6 |  | 21.1 |  | 32.7 | 31.9 | 32.7 | top |  |
| 8 | Rumination (278218) | 6.5 |  | 25.5 |  | 32.0 | 31.7 | 32.0 | top |  |
| 9 | Thrash Blade (17705) | 0.0 | 21.1 | 10.6 |  | 31.7 | 31.7 | 31.7 | top |  |
| 10 | Frostbite (19103) | 10.5 |  | 20.2 |  | 30.8 | 30.3 | 30.8 | top |  |
| 11 | Deathbringer (17068) | 0.0 | 3.3 | 26.7 |  | 30.1 | 30.1 | 30.1 | top |  |
| 12 | Vis'kag the Bloodletter (17075) | 0.0 | 4.6 | 25.0 |  | 29.6 | 29.6 | 29.6 | top |  |
| 13 | Argent Avenger (13246) | 4.6 | 6.7 | 16.8 |  | 28.1 | 27.9 | 28.1 | top |  |
| 14 | Legionnaire's Sword (19550) | 9.1 |  | 18.9 |  | 28.0 | 27.6 | 28.0 | top |  |
| 15 | Dragon's Call (10847) | 0.0 | 10.0 | 17.9 |  | 28.0 | 28.0 | 28.0 | top |  |
| 16 | Cinderedge Crescent (280029) | 10.3 |  | 17.1 |  | 27.3 | 26.7 | 27.4 | top |  |
| 17 | Eskhandar's Left Claw (18202) | 9.5 | 3.6 | 9.7 | 3.7 | 26.5 | 26.7 | 26.7 | top |  |
| 18 | Felstriker (12590) | 0.0 | 18.0 | 8.1 |  | 26.0 | 26.0 | 26.0 | top, guide |  |
| 19 | Crystal-Infused Cleaver (279908) | 9.9 |  | 15.7 |  | 25.7 | 25.0 | 25.7 | top |  |
| 20 | Stormwraith's Talon (278220) | 9.1 |  | 16.3 |  | 25.5 | 25.3 | 25.6 | top |  |
| 21 | Holy War Sword of the Tiger (15221, suffix 690) | 10.2 |  | 15.1 |  | 25.3 | 25.4 | 25.5 | top |  |
| 24 | Mirah's Song (15806) | 11.5 |  | 11.9 |  | 23.4 | 23.5 | 23.6 | guide |  |
| 31 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | 14.0 | 8.1 | 22.1 | 22.1 | 22.1 | guide |  |
| 38 | Skullforge Reaver (13361) | 0.0 | 1.5 | 17.9 |  | 19.5 | 19.5 | 19.5 | guide |  |
| 90 | Serenity (12781) | 0.0 |  | 8.6 |  | 8.6 | 8.6 | 8.6 | unvalued: unmodelled chance on hit |  |
| 105 | Hurd Smasher (13198) | 0.0 |  | 6.0 |  | 6.0 | 6.0 | 6.0 | unvalued: unmodelled chance on hit |  |
| 116 | Jang'thraze the Protector (9380) | 0.0 |  | 3.7 |  | 3.7 | 3.7 | 3.7 | unvalued: unmodelled use, chance on hit |  |
| 123 | Fist of the Damned (10804) | 0.0 |  | 1.4 |  | 1.4 | 1.4 | 1.4 | unvalued: unmodelled chance on hit |  |
| 136 | Enchanted Azsharite Felbane Dagger (10697) | 5.9 |  | -7.7 |  | -1.9 | -2.1 | -1.9 | unvalued: unmodelled use |  |
| 142 | Julie's Dagger (6660) | 0.0 |  | -3.9 |  | -3.9 | -3.9 | -3.9 | unvalued: unmodelled chance on hit |  |

## ranged (23 of 331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 11.0 |  |  |  | 11.0 | 18.8 | 12.1 | top |  |
| 2 | Wraithfang Knives (278260) | 9.7 |  |  |  | 9.7 | 17.5 | 10.8 | top |  |
| 3 | Satyr's Bow (18323) | 7.7 |  |  |  | 7.7 | 15.7 | 8.9 | top, guide |  |
| 4 | Blackcrow (12651) | 7.5 |  |  |  | 7.5 | 14.8 | 8.6 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 7.8 |  |  |  | 7.8 | 11.6 | 8.3 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 9.7 |  |  |  | 9.7 | 9.6 | 9.9 | top |  |
| 7 | Bloodseeker (19107) | 9.6 |  |  |  | 9.6 | 9.7 | 9.8 | top, current | yes |
| 8 | Truesight Rifle (280083) | 8.3 |  |  |  | 8.3 | 7.7 | 8.3 | top |  |
| 9 | Archstrike Bow of the Tiger (15289, suffix 684) | 7.6 |  |  |  | 7.6 | 7.8 | 7.8 | top |  |
| 10 | Hawkeye Bow of the Tiger (15296, suffix 683) | 7.1 |  |  |  | 7.1 | 7.1 | 7.2 | top |  |
| 11 | Riphook (12653) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top |  |
| 12 | Guttbuster (13139) | 6.7 |  |  |  | 6.7 | 7.0 | 6.9 | top |  |
| 13 | Ancient Bone Bow (18680) | 6.3 |  |  |  | 6.3 | 6.8 | 6.6 | top |  |
| 14 | Assassin's Throwing Axe (21135) | 6.3 |  |  |  | 6.3 | 6.8 | 6.6 | top |  |
| 15 | Escape Plan (287026) | 6.3 |  |  |  | 6.3 | 6.8 | 6.6 | top |  |
| 16 | Crystal Slugthrower (20722) | 6.5 |  |  |  | 6.5 | 6.2 | 6.5 | top |  |
| 17 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 18 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 19 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 20 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 21 | Vicious Throwing Stars (270106) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 22 | Flightblade Throwing Axe (13173) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | top |  |
| 23 | Starlight Throwing Knives (278540) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | top |  |

