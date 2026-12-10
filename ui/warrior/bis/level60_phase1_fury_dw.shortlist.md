# Shortlist: fury_dw

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6c4a4786e0ce7b593a81`, in 4m30s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.7% (above 8% hit).

Weights per point (the six largest):

- current: Expertise 14.0268, Crit 11.7329, Hit 7.4967, Strength 0.7068, Agility 0.6315, AttackPower 0.3155
- below 8% hit: Hit 15.4228, Expertise 14.7003, Crit 9.1264, Strength 0.6787, Agility 0.5023, AttackPower 0.3030
- above 8% hit: Expertise 15.0337, Crit 11.9226, Hit 6.7663, Strength 0.7106, Agility 0.5988, AttackPower 0.3172

## head (42 of 2021 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 51.2 |  |  |  | 51.2 | 61.3 | 50.2 | top, current | yes |
| 2 | Stalwart Helm (250599) | 25.6 |  |  |  | 25.6 | 41.0 | 24.2 | top, guide |  |
| 3 | Mask of the Unforgiven (13404) | 26.7 |  |  |  | 26.7 | 40.0 | 25.5 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 28.2 |  |  |  | 28.2 | 39.4 | 27.2 | top |  |
| 5 | Helm of Glory (280904) | 32.2 |  |  | 4.7 | 36.9 | 33.5 | 37.2 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Greathelm of the Colossus (278258) | 30.1 |  |  |  | 30.1 | 37.1 | 29.5 | top |  |
| 7 | Moon Guard Warhelm (278524) | 35.9 |  |  |  | 35.9 | 31.3 | 36.3 | top |  |
| 8 | Helm of the Unbreakable (278315) | 33.8 |  |  |  | 33.8 | 34.3 | 35.3 | top |  |
| 9 | Helm of the Executioner (22411) | 21.8 |  |  |  | 21.8 | 33.3 | 20.8 | top |  |
| 10 | Mask of Festering Madness (278237) | 26.0 |  |  |  | 26.0 | 32.1 | 24.3 | top |  |
| 11 | Eye of Rend (12587) | 31.9 |  |  |  | 31.9 | 31.6 | 31.9 | top, guide |  |
| 12 | Outlaw's Collar (279253) | 30.9 |  |  |  | 30.9 | 24.2 | 30.5 | top |  |
| 13 | Greathelm of Glory (280910) | 28.1 |  |  |  | 28.1 | 28.5 | 29.4 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Crown of Heroism (226860) | 25.2 |  |  | 3.8 | 29.0 | 25.8 | 29.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Roostkeeper's Visage (278273) | 27.5 |  |  |  | 27.5 | 27.5 | 28.5 | top |  |
| 16 | Ragefury Eyepatch (11735) | 27.7 |  |  |  | 27.7 | 22.3 | 28.1 | top, guide |  |
| 17 | Crown of the Blackmaw (278960) | 26.6 |  |  |  | 26.6 | 23.4 | 26.8 | top |  |
| 18 | Exalted Helmet of the Tiger (14979, suffix 723) | 25.4 |  |  |  | 25.4 | 22.4 | 24.9 | top |  |
| 19 | Supreme Crown of the Tiger (15439, suffix 723) | 25.4 |  |  |  | 25.4 | 22.4 | 24.9 | top |  |
| 20 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 25.4 |  |  |  | 25.4 | 22.4 | 24.9 | top |  |
| 21 | Black Dragonscale Helm (252605) | 25.0 |  |  |  | 25.0 | 19.7 | 24.5 | top |  |
| 22 | Crown of Tyranny (13359) | 24.4 |  |  |  | 24.4 | 21.2 | 24.6 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 23.5 |  |  |  | 23.5 | 23.8 | 24.6 | top, unvalued: set not in the sim |  |
| 35 | Grovekeeper Antlers (280992) | 23.7 |  |  |  | 23.7 | 21.3 | 23.3 | unvalued: set not in the sim |  |
| 60 | Helm of Valor (16731) | 16.3 |  |  | 3.9 | 20.2 | 18.6 | 19.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Shadowcraft Cap (16707) | 16.9 |  |  | 3.2 | 20.0 | 17.3 | 19.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Imperial Plate Helm (12427) | 12.7 |  |  | 5.3 | 18.1 | 17.5 | 18.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 82 | Faceguard of Heroism (226869) | 12.7 |  |  | 3.8 | 16.5 | 16.0 | 16.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 84 | Grovekeeper Cowl (280998) | 8.5 |  |  |  | 8.5 | 16.4 | 7.8 | unvalued: set not in the sim |  |
| 86 | Beaststalker's Cap (16677) | 12.6 |  |  | 3.2 | 15.8 | 13.2 | 15.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Blessed Plate Helm (250593) | 9.0 |  |  | 5.8 | 14.8 | 14.4 | 14.9 | set partner |  |
| 94 | Lightforge Helm (16727) | 14.3 |  |  | 0.4 | 14.7 | 13.4 | 14.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Savage Gladiator Helm (11729) | 13.2 |  |  |  | 13.2 | 11.5 | 12.9 | unvalued: set not in the sim |  |
| 99 | Grovekeeper Headdress (280986) | 12.7 |  |  |  | 12.7 | 12.2 | 12.8 | unvalued: set not in the sim |  |
| 103 | Helm of Wrath (16963) | 12.0 |  |  |  | 12.0 | 11.5 | 12.1 | unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 138 | Wildheart Cowl (16720) | 4.5 |  |  | 3.5 | 8.0 | 7.8 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Coif of Elements (16667) | 5.6 |  |  | 0.4 | 6.0 | 5.8 | 6.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Mask (16698) | 0.8 |  |  | 0.3 | 1.1 | 1.1 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Magister's Crown (16686) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Devout Crown (16693) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 220 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 528 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 23.7 |  |  |  | 23.7 | 28.1 | 22.9 | top |  |
| 2 | Gorget of Remorse (278475) | 22.1 |  |  |  | 22.1 | 25.9 | 22.3 | top |  |
| 3 | Great Bear's Mark (278323) | 22.5 |  |  |  | 22.5 | 22.8 | 23.6 | top |  |
| 4 | Seed of Unreason (278271) | 23.1 |  |  |  | 23.1 | 20.0 | 23.3 | top | yes |
| 5 | Beads of Ogre Might (22150) | 15.1 |  |  |  | 15.1 | 22.7 | 14.4 | top, guide |  |
| 6 | Skywarden Pendant (278298) | 15.7 |  |  |  | 15.7 | 22.0 | 14.6 | top |  |
| 7 | Riptide Pendant (278933) | 20.9 |  |  |  | 20.9 | 17.9 | 21.2 | top |  |
| 8 | Pendant of Celerity (22340) | 13.8 |  |  |  | 13.8 | 20.4 | 12.8 | top, guide |  |
| 9 | Sentimental Locket (276740) | 12.4 |  |  |  | 12.4 | 20.2 | 11.7 | top, guide |  |
| 10 | Mark of Fordring (15411) | 19.9 |  |  |  | 19.9 | 17.0 | 20.2 | top, current |  |
| 11 | Star of Mystaria (12103) | 9.7 |  |  |  | 9.7 | 20.0 | 8.8 | top |  |
| 12 | Horn of Ve'han (275736) | 9.7 |  |  |  | 9.7 | 20.0 | 8.8 | top, guide |  |
| 13 | Amulet of the Darkmoon (19491) | 19.1 |  |  |  | 19.1 | 16.3 | 18.5 | top, guide |  |
| 14 | Eskhandar's Collar (18205) | 11.7 |  |  | 4.0 | 15.7 | 13.1 | 15.9 | top |  |
| 15 | Nacreous Shell Necklace (22403) | 8.0 |  |  |  | 8.0 | 15.9 | 7.3 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 7.5 |  |  |  | 7.5 | 15.4 | 6.8 | top |  |
| 17 | Prismatic Pendant of the Tiger (12048, suffix 698) | 14.1 |  |  |  | 14.1 | 12.5 | 13.8 | top |  |
| 18 | Vermilion Necklace of the Tiger (12027, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 19 | Granite Necklace of the Tiger (12036, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 20 | Jungle Necklace of the Tiger (12046, suffix 695) | 12.8 |  |  |  | 12.8 | 11.3 | 12.5 | top |  |
| 21 | Whisperchain Amulet (278453) | 12.1 |  |  |  | 12.1 | 9.5 | 12.3 | top |  |
| 22 | Emberfury Talisman (12929) | 12.1 |  |  |  | 12.1 | 9.4 | 12.3 | top, guide |  |
| 23 | Shockseed Amulet (278546) | 12.0 |  |  |  | 12.0 | 9.4 | 12.2 | top |  |
| 26 | Marble Necklace of the Tiger (12034, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 27 | Obsidian Pendant of the Tiger (12035, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 29 | Tempest Talisman (18317) | 11.8 |  |  |  | 11.8 | 9.2 | 12.0 | top |  |
| 77 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Drakefire Amulet (16309) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (47 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 34.3 |  |  | 4.7 | 39.0 | 37.6 | 39.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Thundercrest Pauldrons (278297) | 30.8 |  |  |  | 30.8 | 36.7 | 29.8 | top |  |
| 3 | Shoulders of Glory (273946) | 31.6 |  |  |  | 31.6 | 30.3 | 32.2 | top |  |
| 4 | Truestrike Shoulders (12927) | 18.8 |  |  |  | 18.8 | 30.4 | 17.8 | top, guide |  |
| 5 | Darkspear Pauldrons (272105) | 28.8 |  |  |  | 28.8 | 22.7 | 28.1 | top |  |
| 6 | Darkspear Epaulets (272106) | 28.8 |  |  |  | 28.8 | 22.7 | 28.1 | top, current |  |
| 7 | Hermit's Pauldron (275737) | 17.9 |  |  |  | 17.9 | 27.9 | 17.0 | top, guide |  |
| 8 | Defiler's Plate Spaulders (20212) | 23.5 |  |  | 4.0 | 27.4 | 24.7 | 26.9 | top |  |
| 9 | Wyrmhide Spaulders (12082) | 15.0 |  |  |  | 15.0 | 26.8 | 14.0 | top, guide |  |
| 10 | Twin Fang Mantle (278660) | 23.9 |  |  |  | 23.9 | 25.6 | 23.1 | top |  |
| 11 | Pauldrons of Glory (280909) | 23.9 |  |  |  | 23.9 | 24.2 | 25.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 12 | Defiler's Leather Shoulders (20194) | 20.8 |  |  | 4.0 | 24.8 | 22.1 | 24.3 | top |  |
| 13 | Spaulders of Lost Paths (278421) | 18.9 |  |  |  | 18.9 | 24.5 | 17.5 | top |  |
| 14 | Pauldrons of the Hollow God (278431) | 11.9 |  |  |  | 11.9 | 23.8 | 10.8 | top |  |
| 15 | Defiler's Lamellar Spaulders (20184) | 23.5 |  |  |  | 23.5 | 20.8 | 23.0 | top |  |
| 16 | Lightforge Spaulders (16729) | 16.3 |  |  | 0.4 | 16.7 | 22.9 | 15.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Savage Gladiator Shoulders (277117) | 15.3 |  |  |  | 15.3 | 22.9 | 14.6 | top, guide: set not in the sim |  |
| 18 | Pauldrons of Glory (273950) | 21.8 |  |  |  | 21.8 | 22.1 | 22.8 | top |  |
| 19 | Spaulders of the King's Hunt (278410) | 16.3 |  |  |  | 16.3 | 22.5 | 15.1 | top |  |
| 20 | Black Dragonscale Shoulders (15051) | 12.6 |  |  | 9.6 | 22.2 | 21.7 | 22.3 | top |  |
| 21 | Drake Root Pauldrons (278394) | 22.2 |  |  |  | 22.2 | 19.8 | 21.8 | top |  |
| 22 | Spaulders of Containment (287022) | 21.1 |  |  |  | 21.1 | 21.5 | 22.1 | top |  |
| 23 | Death's Clutch (14503) | 17.9 |  |  |  | 17.9 | 21.1 | 17.2 | guide |  |
| 24 | Darkspear Spaulders (272108) | 20.2 |  |  |  | 20.2 | 17.3 | 20.5 | top |  |
| 25 | Spaulders of Heroism (226858) | 16.1 |  |  | 3.8 | 19.9 | 18.0 | 19.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 26 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 18.7 |  |  |  | 18.7 | 16.5 | 18.3 | top |  |
| 27 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 18.7 |  |  |  | 18.7 | 16.5 | 18.3 | top |  |
| 28 | Supreme Shoulders of the Tiger (15441, suffix 708) | 18.7 |  |  |  | 18.7 | 16.5 | 18.3 | top |  |
| 30 | Pauldrons of Heroism (226867) | 14.8 |  |  | 3.8 | 18.6 | 17.0 | 18.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 31 | Shadowcraft Spaulders (16708) | 15.4 |  |  | 3.2 | 18.5 | 17.3 | 17.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Dark Warder's Pauldrons (22241) | 18.5 |  |  |  | 18.5 | 16.0 | 18.0 | guide |  |
| 47 | Spaulders of Valor (16733) | 13.5 |  |  | 3.9 | 17.3 | 15.9 | 17.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Grovekeeper Mantle (280993) | 17.0 |  |  |  | 17.0 | 15.4 | 16.8 | unvalued: set not in the sim |  |
| 51 | Defiler's Chain Pauldrons (20158) | 12.6 |  |  | 4.0 | 16.6 | 14.0 | 15.9 | set partner |  |
| 61 | Grovekeeper Spaulders (280987) | 15.6 |  |  |  | 15.6 | 14.0 | 15.3 | unvalued: set not in the sim |  |
| 68 | Defias Enforcer's Shoulderpads (276741) | 14.7 |  |  |  | 14.7 | 13.0 | 14.8 | unvalued: set not in the sim |  |
| 82 | Imperial Plate Shoulders (12428) | 8.5 |  |  | 5.3 | 13.8 | 13.5 | 13.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 84 | Stormshroud Shoulders (15058) | 11.7 |  |  | 1.6 | 13.4 | 10.8 | 13.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 100 | Blessed Plate Pauldrons (250586) | 4.4 |  |  | 5.8 | 10.1 | 10.0 | 10.2 | set partner |  |
| 102 | Beaststalker's Mantle (16679) | 6.9 |  |  | 3.2 | 10.1 | 8.7 | 9.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Pauldrons of Elements (16669) | 3.7 |  |  | 0.4 | 4.1 | 4.0 | 4.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Wildheart Spaulders (16718) | 0.4 |  |  | 3.5 | 3.9 | 3.9 | 3.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Grovekeeper Shoulderpads (280999) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | unvalued: set not in the sim |  |
| 158 | Dreadmist Mantle (16701) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Magister's Mantle (16689) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Mantle (16695) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 22.5 |  |  |  | 22.5 | 29.1 | 21.6 | top | yes |
| 2 | Eskhandar's Pelt (18204) | 19.2 |  |  | 4.0 | 23.2 | 28.5 | 22.7 | top |  |
| 3 | Howler's Furs (272414) | 16.3 |  |  |  | 16.3 | 23.9 | 15.6 | top, current |  |
| 4 | Astral Veil (278539) | 9.2 |  |  |  | 9.2 | 17.9 | 8.4 | top |  |
| 5 | Phantom Commander Cloak (278259) | 17.0 |  |  |  | 17.0 | 14.1 | 16.3 | top |  |
| 6 | Omenfur Pelt (278962) | 15.1 |  |  |  | 15.1 | 16.8 | 14.2 | top |  |
| 7 | Drape of the Black Thorn (278215) | 16.2 |  |  |  | 16.2 | 13.4 | 16.4 | top |  |
| 8 | Arcanoweave Cloak (272411) | 8.4 |  |  |  | 8.4 | 16.3 | 7.7 | top |  |
| 9 | Decayer's Drape (278270) | 8.1 |  |  |  | 8.1 | 16.0 | 7.4 | top |  |
| 10 | Cape of the Black Baron (13340) | 15.8 |  |  |  | 15.8 | 13.6 | 15.3 | top, guide |  |
| 11 | Cloak of Flames (3475) | 7.5 |  |  |  | 7.5 | 15.4 | 6.8 | top |  |
| 12 | Stalwart Cloak (272415) | 7.5 |  |  |  | 7.5 | 15.4 | 6.8 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 14.7 |  |  |  | 14.7 | 13.0 | 14.4 | top |  |
| 14 | Deathguard's Cloak (20068) | 13.9 |  |  |  | 13.9 | 12.8 | 13.8 | top |  |
| 15 | Master's Cloak of the Tiger (10249, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 16 | Adventurer's Cape of the Tiger (10258, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 17 | Masterwork Cape of the Tiger (10267, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 18 | Supreme Cape of the Tiger (15437, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 19 | Blackveil Cape (11626) | 13.1 |  |  |  | 13.1 | 11.1 | 12.6 | top, guide |  |
| 20 | Windserpent Scaled Cloak (284866) | 10.1 |  |  |  | 10.1 | 12.7 | 9.4 | top |  |
| 21 | Shroud of Domination (22337) | 12.0 |  |  |  | 12.0 | 11.5 | 12.1 | top, guide |  |
| 22 | Councillor's Cloak of the Tiger (10098, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 28 | Elegant Cloak of the Tiger (10212, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 30 | Engraved Cape of the Tiger (10231, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 31 | Celestial Cape of the Tiger (14313, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 33 | Eternal Cloak of the Tiger (14331, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 34 | Grand Cloak of the Tiger (15190, suffix 693) | 12.0 |  |  |  | 12.0 | 10.6 | 11.8 | top |  |
| 39 | Heliotrope Cloak (18496) | 11.7 |  |  |  | 11.7 | 9.1 | 11.9 | top |  |
| 40 | Chromatic Cloak (18509) | 11.7 |  |  |  | 11.7 | 9.1 | 11.9 | top |  |
| 41 | Fel Cape (279269) | 11.7 |  |  |  | 11.7 | 9.1 | 11.9 | top, guide |  |
| 43 | Pale Moon Cloak (18734) | 8.6 |  |  |  | 8.6 | 10.7 | 8.4 | guide |  |
| 57 | Horseman's Unyielding Shroud (284100) | 8.5 |  |  |  | 8.5 | 8.2 | 8.6 | unvalued: set not in the sim |  |

## chest (44 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 49.3 |  |  | 4.7 | 54.0 | 68.0 | 54.4 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 36.4 |  |  |  | 36.4 | 47.9 | 33.8 | top |  |
| 3 | Timbermaw Tunic (252484) | 46.4 |  |  |  | 46.4 | 40.6 | 46.2 | top, current |  |
| 4 | Warplate of Burden (278452) | 45.6 |  |  |  | 45.6 | 39.5 | 45.2 | top |  |
| 5 | Dawn Armor (252483) | 42.6 |  |  |  | 42.6 | 43.1 | 40.8 | top, guide |  |
| 6 | Breastplate of Bloodthirst (12757) | 37.8 |  |  |  | 37.8 | 41.5 | 36.2 | top |  |
| 7 | Breastplate of Heroism (226862) | 30.5 |  |  | 3.8 | 34.4 | 40.0 | 33.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 39.4 |  |  |  | 39.4 | 33.8 | 39.0 | top |  |
| 9 | Savage Gladiator Chain (11726) | 37.7 |  |  |  | 37.7 | 31.6 | 37.6 | top, guide: set not in the sim |  |
| 10 | Dynastic Breastplate (279486) | 34.6 |  |  |  | 34.6 | 30.0 | 34.9 | top |  |
| 11 | Furbolg Rib Protector (280084) | 23.9 |  |  |  | 23.9 | 33.2 | 22.1 | top |  |
| 12 | Tombstone Breastplate (13944) | 31.9 |  |  |  | 31.9 | 26.4 | 32.4 | top, guide |  |
| 13 | Chain of the Dark Elder (278314) | 32.1 |  |  |  | 32.1 | 28.9 | 31.6 | top |  |
| 14 | Chestguard of Glory (280908) | 25.3 |  |  |  | 25.3 | 31.8 | 24.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 15 | Onyxia Scale Breastplate (15141) | 31.8 |  |  |  | 31.8 | 26.8 | 31.6 | top |  |
| 16 | Tunic of the Restless (278449) | 26.4 |  |  |  | 26.4 | 30.5 | 24.7 | top |  |
| 17 | Ogre Forged Hauberk (18530) | 30.0 |  |  |  | 30.0 | 24.6 | 29.6 | top |  |
| 18 | Robes of Dark Summons (280057) | 14.6 |  |  |  | 14.6 | 28.9 | 13.4 | top |  |
| 19 | Shadowcraft Tunic (16721) | 22.4 |  |  | 3.2 | 25.6 | 28.6 | 24.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cuirass of the Broken Oath (278275) | 28.2 |  |  |  | 28.2 | 22.2 | 27.5 | top |  |
| 21 | Wildfang Chainmail (278544) | 22.0 |  |  |  | 22.0 | 27.0 | 20.5 | top |  |
| 22 | Burnished Pridescales (280073) | 18.8 |  |  |  | 18.8 | 26.3 | 18.1 | top, guide |  |
| 23 | Grovekeeper Leathers (280994) | 26.1 |  |  |  | 26.1 | 22.9 | 25.5 | top, unvalued: set not in the sim |  |
| 24 | Convergence Plate (278500) | 26.0 |  |  |  | 26.0 | 23.7 | 25.7 | top |  |
| 25 | Stormshroud Armor (15056) | 23.5 |  |  | 1.6 | 25.1 | 19.9 | 25.5 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Black Dragonscale Breastplate (15050) | 15.8 |  |  | 9.6 | 25.4 | 24.8 | 25.5 | top |  |
| 30 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 25.4 |  |  |  | 25.4 | 22.4 | 24.9 | top |  |
| 37 | Chestguard of Heroism (226872) | 20.3 |  |  | 3.8 | 24.1 | 22.1 | 23.8 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 45 | Defias Enforcer's Chest (287020) | 23.8 |  |  |  | 23.8 | 20.6 | 23.1 | unvalued: set not in the sim |  |
| 58 | Beaststalker's Tunic (16674) | 18.9 |  |  | 3.2 | 22.1 | 19.1 | 21.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Breastplate of Valor (16730) | 16.9 |  |  | 3.9 | 20.8 | 19.1 | 20.5 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Blessed Plate Chest (250594) | 14.9 |  |  | 5.8 | 20.6 | 20.0 | 20.7 | set partner |  |
| 82 | Grovekeeper Vest (281000) | 10.0 |  |  |  | 10.0 | 19.4 | 9.1 | unvalued: set not in the sim |  |
| 85 | Grovekeeper Armor (280988) | 19.0 |  |  |  | 19.0 | 17.1 | 18.7 | unvalued: set not in the sim |  |
| 91 | Imperial Plate Chest (12422) | 12.7 |  |  | 5.3 | 18.1 | 17.5 | 18.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 102 | Lightforge Breastplate (16726) | 15.1 |  |  | 0.4 | 15.5 | 13.8 | 15.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Bloodmail Hauberk (14611) | 7.8 |  |  | 5.6 | 13.4 | 13.1 | 13.4 | set partner |  |
| 151 | Wildheart Vest (16706) | 0.2 |  |  | 3.5 | 3.7 | 3.7 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Vest of Elements (16666) | 1.4 |  |  | 0.4 | 1.9 | 1.8 | 1.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Robes (16688) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Robe (16690) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Dreadmist Robe (16700) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 260 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 290 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (40 of 1537 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 19.2 |  |  |  | 19.2 | 24.5 | 18.7 | top, current | yes |
| 2 | Bearclaw Bracers (278322) | 20.9 |  |  |  | 20.9 | 17.9 | 21.2 | top |  |
| 3 | Spike Crested Bracers (280061) | 13.1 |  |  |  | 13.1 | 19.9 | 12.4 | top, guide |  |
| 4 | Astral Bindings (278300) | 18.9 |  |  |  | 18.9 | 19.3 | 19.9 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 19.8 |  |  |  | 19.8 | 17.0 | 19.2 | top |  |
| 6 | Slashclaw Bracers (13211) | 11.9 |  |  |  | 11.9 | 18.9 | 11.0 | top |  |
| 7 | Blackmist Armguards (12966) | 11.0 |  |  |  | 11.0 | 18.8 | 10.3 | top, guide |  |
| 8 | Berserker Bracers (19578) | 18.5 |  |  |  | 18.5 | 16.9 | 18.3 | top, guide |  |
| 9 | Gargantuan Wristguards (280010) | 12.3 |  |  |  | 12.3 | 18.4 | 11.8 | top, guide |  |
| 10 | Black Court Bindings (279047) | 9.3 |  |  |  | 9.3 | 17.1 | 8.6 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 17.1 |  |  |  | 17.1 | 14.6 | 16.6 | top |  |
| 12 | Vambraces of the Sadist (13400) | 16.7 |  |  |  | 16.7 | 13.9 | 16.9 | top, guide |  |
| 13 | Berserker Bracers (19580) | 16.4 |  |  |  | 16.4 | 15.1 | 16.3 | top |  |
| 14 | Dreamsap Wristguards (278542) | 8.2 |  |  |  | 8.2 | 16.0 | 7.4 | top |  |
| 15 | Bracers of Natural Order (278458) | 15.7 |  |  |  | 15.7 | 14.2 | 15.5 | top |  |
| 16 | Bracers of Royal Authority (278549) | 15.5 |  |  |  | 15.5 | 14.9 | 15.6 | top |  |
| 17 | Time-Forgotten Bindings (287041) | 7.5 |  |  |  | 7.5 | 15.4 | 6.8 | top |  |
| 18 | Bands of the Abyss (278435) | 15.2 |  |  |  | 15.2 | 12.9 | 14.7 | top |  |
| 19 | Dream Prison Shackles (278507) | 7.8 |  |  |  | 7.8 | 14.9 | 7.2 | top |  |
| 20 | Bracers of Heroism (226863) | 10.9 |  |  | 3.8 | 14.8 | 13.8 | 14.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Bracers of the Eclipse (18375) | 13.9 |  |  |  | 13.9 | 12.3 | 13.6 | top, guide |  |
| 22 | Blessed Plate Bracers (250590) | 8.0 |  |  | 5.8 | 13.8 | 13.4 | 13.8 | top |  |
| 23 | Mighty Armsplints of the Tiger (10147, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 24 | Mercurial Bracers of the Tiger (10156, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 25 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 26 | Masterwork Bracers of the Tiger (10265, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 27 | Emberplate Armguards of the Tiger (11767, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 28 | Supreme Bracers of the Tiger (15436, suffix 696) | 13.4 |  |  |  | 13.4 | 11.8 | 13.1 | top |  |
| 36 | Beaststalker's Bindings (16681) | 9.5 |  |  | 3.2 | 12.6 | 10.7 | 12.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Bracers (16710) | 9.5 |  |  | 3.2 | 12.6 | 10.7 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Gordok Bracers of Power (18533) | 12.0 |  |  |  | 12.0 | 11.5 | 12.1 | guide |  |
| 56 | Imperial Plate Bracers (12425) | 6.4 |  |  | 5.3 | 11.7 | 11.4 | 11.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 60 | Wristguards of Heroism (226865) | 7.5 |  |  | 3.8 | 11.4 | 10.8 | 11.3 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 62 | Bracers of Valor (16735) | 6.8 |  |  | 3.9 | 10.7 | 10.1 | 10.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Lightforge Bracers (16722) | 8.8 |  |  | 0.4 | 9.2 | 8.4 | 9.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Wildheart Bracers (16714) | 3.7 |  |  | 3.5 | 7.2 | 7.0 | 7.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Bindings of Elements (16671) | 2.5 |  |  | 0.4 | 2.9 | 5.3 | 2.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Bracers (16703) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Bracers (16697) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Bindings (16683) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1904 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 36.4 |  |  | 4.7 | 41.0 | 39.7 | 41.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Grips of Fading Life (278239) | 36.0 |  |  |  | 36.0 | 31.3 | 36.4 | top |  |
| 3 | Gauntlets of Glory (273945) | 33.6 |  |  |  | 33.6 | 32.4 | 34.4 | top |  |
| 4 | Great-Horn Gauntlets (278537) | 22.3 |  |  |  | 22.3 | 29.7 | 21.7 | top |  |
| 5 | Longwatch Handguards (278205) | 28.8 |  |  |  | 28.8 | 22.7 | 28.1 | top |  |
| 6 | Gauntlets of Heroism (226861) | 24.5 |  |  | 3.8 | 28.3 | 25.2 | 28.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Devilsaur Gauntlets (15063) | 20.6 |  |  | 7.5 | 28.1 | 25.1 | 28.3 | top, guide |  |
| 8 | Starbreaker Gauntlets (278496) | 28.0 |  |  |  | 28.0 | 24.7 | 28.3 | top |  |
| 9 | Voone's Vice Grips (13963) | 16.9 |  |  |  | 16.9 | 27.7 | 15.5 | top, guide |  |
| 10 | Gloves of Bitter Service (278464) | 20.2 |  |  |  | 20.2 | 27.6 | 19.6 | top |  |
| 11 | Grovekeeper Gauntlets (280991) | 25.3 |  |  |  | 25.3 | 25.6 | 26.4 | top, unvalued: set not in the sim |  |
| 12 | Stormshroud Gloves (21278) | 19.2 |  |  | 1.6 | 20.9 | 26.2 | 20.3 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 13 | Raider Gauntlets (272095) | 26.0 |  |  |  | 26.0 | 23.8 | 25.8 | top, current |  |
| 14 | Bloodmail Gauntlets (14615) | 19.5 |  |  | 5.6 | 25.1 | 22.2 | 25.3 | top |  |
| 15 | Edgemaster's Handguards (14551) | 14.0 |  | 10.3 |  | 24.3 | 25.0 | 25.3 | top |  |
| 16 | Raider Gloves (272099) | 24.8 |  |  |  | 24.8 | 21.0 | 24.0 | top |  |
| 17 | Timbermaw Brawlers (19049) | 23.7 |  |  |  | 23.7 | 21.3 | 23.3 | top, guide |  |
| 18 | Storm Gauntlets (12632) | 8.5 | 6.7 |  |  | 15.2 | 23.1 | 14.5 | top |  |
| 19 | Gauntlets of Accuracy (18349) | 17.0 |  |  |  | 17.0 | 23.0 | 15.7 | top, guide |  |
| 20 | Death Grips (18722) | 19.3 |  |  |  | 19.3 | 22.6 | 19.0 | top, guide |  |
| 21 | Raider Gauntlets (272096) | 22.6 |  |  |  | 22.6 | 20.6 | 22.3 | top |  |
| 22 | Huntmaster's Gauntlets (278277) | 22.5 |  |  |  | 22.5 | 20.6 | 22.3 | top |  |
| 23 | Raider Gloves (272100) | 21.6 |  |  |  | 21.6 | 18.3 | 20.9 | top |  |
| 24 | Godhunter Grips (278390) | 20.9 |  |  |  | 20.9 | 18.6 | 20.5 | top |  |
| 26 | Reiver Claws (13162) | 19.5 |  |  |  | 19.5 | 16.6 | 19.7 | top |  |
| 30 | Shadowcraft Gloves (16712) | 15.2 |  |  | 3.2 | 18.4 | 16.3 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Gauntlets of Valor (16737) | 13.9 |  |  | 3.9 | 17.8 | 16.9 | 17.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Wraps (16705) | 7.5 |  |  | 0.3 | 7.8 | 15.8 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Handguards of Glory (280905) | 15.7 |  |  |  | 15.7 | 14.4 | 15.6 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 76 | Heavy Thorium Gauntlets (279264) | 14.8 |  |  |  | 14.8 | 14.3 | 14.9 | guide |  |
| 80 | Gauntlets of Elements (16672) | 7.1 |  |  | 0.4 | 7.5 | 14.6 | 6.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Gauntlets (250589) | 8.5 |  |  | 5.3 | 13.8 | 13.5 | 13.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 103 | Beaststalker's Gloves (16676) | 8.8 |  |  | 3.2 | 12.0 | 10.2 | 11.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Handguards of Heroism (226870) | 7.8 |  |  | 3.8 | 11.6 | 11.3 | 11.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 113 | Lightforge Gauntlets (16724) | 9.9 |  |  | 0.4 | 10.3 | 9.9 | 10.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Blessed Plate Gauntlet (250588) | 4.0 |  |  | 5.8 | 9.7 | 9.6 | 9.8 | set partner |  |
| 122 | Savage Gladiator Grips (11730) | 9.2 |  |  |  | 9.2 | 7.9 | 8.9 | unvalued: set not in the sim |  |
| 165 | Wildheart Gloves (16717) | 0.2 |  |  | 3.5 | 3.7 | 3.7 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Grovekeeper Grips (281003) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | unvalued: set not in the sim |  |
| 185 | Magister's Gloves (16684) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Devout Gloves (16692) | 0.3 |  |  | 0.3 | 0.6 | 0.6 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 1776 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 30.7 |  |  |  | 30.7 | 29.3 | 31.3 | top | yes |
| 2 | Defiler's Plate Girdle (20204) | 23.7 |  |  | 4.0 | 27.7 | 24.6 | 28.0 | top |  |
| 3 | Shattering Star Girdle (278303) | 26.8 |  |  |  | 26.8 | 27.7 | 26.7 | top |  |
| 4 | Moonsplitter Cord (278308) | 27.4 |  |  |  | 27.4 | 21.7 | 26.8 | top |  |
| 5 | Girdle of the Drowned (278424) | 19.6 |  |  |  | 19.6 | 27.0 | 18.9 | top |  |
| 6 | Defiler's Chain Girdle (20150) | 22.5 |  |  | 4.0 | 26.4 | 23.4 | 26.7 | top |  |
| 7 | Defiler's Leather Girdle (20190) | 22.5 |  |  | 4.0 | 26.4 | 23.4 | 26.7 | top |  |
| 8 | Warbelt of the Wildlord (279497) | 26.5 |  |  |  | 26.5 | 24.1 | 26.2 | top |  |
| 9 | Marksman's Girdle (22232) | 20.8 |  |  |  | 20.8 | 26.0 | 19.3 | top |  |
| 10 | Valiant's Waistguard (272403) | 25.1 |  |  |  | 25.1 | 21.6 | 24.3 | top, current |  |
| 11 | Brigam Girdle (13142) | 17.4 |  |  |  | 17.4 | 24.9 | 16.7 | top, guide |  |
| 12 | Might of the Timbermaw (19044) | 23.7 |  |  |  | 23.7 | 21.3 | 23.3 | top, guide |  |
| 13 | Wildkeeper's Cord (278204) | 11.2 |  |  |  | 11.2 | 23.1 | 10.1 | top |  |
| 14 | Defiler's Lamellar Girdle (20177) | 22.3 |  |  |  | 22.3 | 19.3 | 22.6 | top |  |
| 15 | Omokk's Girth Restrainer (13959) | 21.6 |  |  |  | 21.6 | 18.6 | 21.9 | top, guide |  |
| 16 | Belt of Faded Steps (278416) | 21.6 |  |  |  | 21.6 | 18.6 | 21.9 | top |  |
| 17 | Bloodmail Belt (14614) | 16.1 |  |  | 5.6 | 21.7 | 19.8 | 21.3 | top |  |
| 18 | Belt of Heroism (226864) | 16.9 |  |  | 3.8 | 20.7 | 19.0 | 20.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Warpwood Binding (18393) | 19.9 |  |  |  | 19.9 | 15.7 | 19.7 | top |  |
| 20 | Defiler's Lamellar Girdle (20179) | 19.5 |  |  |  | 19.5 | 16.6 | 19.7 | top |  |
| 21 | Defiler's Plate Girdle (20205) | 18.8 |  |  |  | 18.8 | 15.9 | 19.0 | top |  |
| 22 | Shadowcraft Belt (16713) | 15.2 |  |  | 3.2 | 18.4 | 16.3 | 17.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Defiler's Chain Girdle (20151) | 18.0 |  |  |  | 18.0 | 15.2 | 18.3 | top |  |
| 25 | Belt of Valor (16736) | 14.3 |  |  | 3.9 | 18.2 | 16.9 | 18.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Cliff Walker's Cinch (260184) | 17.1 |  |  |  | 17.1 | 15.6 | 16.9 | guide |  |
| 43 | Blessed Plate Belt (250592) | 11.1 |  |  | 5.8 | 16.9 | 16.4 | 16.9 | set partner |  |
| 48 | Waistguard of Heroism (226866) | 12.3 |  |  | 3.8 | 16.2 | 15.2 | 16.1 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 71 | Lightforge Belt (16723) | 11.2 |  |  | 0.4 | 11.6 | 15.3 | 11.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Beaststalker's Belt (16680) | 12.0 |  |  | 3.2 | 15.1 | 13.6 | 14.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Imperial Plate Belt (12424) | 8.5 |  |  | 5.3 | 13.8 | 13.5 | 13.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 133 | Cord of Elements (16673) | 6.5 |  |  | 0.4 | 7.0 | 6.7 | 7.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Belt (16716) | 0.2 |  |  | 3.5 | 3.7 | 3.7 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Belt (16702) | 0.6 |  |  | 0.3 | 0.9 | 0.9 | 0.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Belt (16685) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Belt (16696) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2132 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 47.9 |  |  |  | 47.9 | 60.3 | 46.8 | top, current | yes |
| 2 | Legplates of Glory (280901) | 34.6 |  |  | 4.7 | 39.2 | 44.4 | 38.1 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Outrider's Plate Legguards (22651) | 39.0 |  |  |  | 39.0 | 43.6 | 38.6 | top, guide |  |
| 4 | Outrider's Chain Leggings (22673) | 41.3 |  |  |  | 41.3 | 42.1 | 39.6 | top |  |
| 5 | Cloudkeeper Legplates (14554) | 26.8 | 11.3 |  |  | 38.0 | 34.9 | 37.5 | top |  |
| 6 | Undertow Legplates (278932) | 36.7 |  |  |  | 36.7 | 32.0 | 37.1 | top |  |
| 7 | Greatbear Legguards (278958) | 36.3 |  |  |  | 36.3 | 34.6 | 36.9 | top |  |
| 8 | Legplates of Glory (273944) | 31.8 |  |  |  | 31.8 | 36.3 | 30.7 | top |  |
| 9 | Devilsaur Leggings (15062) | 26.2 |  |  | 7.5 | 33.7 | 30.6 | 34.0 | top, guide |  |
| 10 | Handcrafted Mastersmith Leggings (13498) | 31.7 |  |  |  | 31.7 | 31.7 | 32.8 | top, guide |  |
| 11 | Blademaster Leggings (12963) | 26.8 |  |  |  | 26.8 | 31.8 | 26.3 | top, guide |  |
| 12 | Leggings of Borrowed Flesh (278436) | 31.3 |  |  |  | 31.3 | 24.7 | 30.5 | top |  |
| 13 | Warbear Woolies (15065) | 31.2 |  |  |  | 31.2 | 28.0 | 30.7 | top |  |
| 14 | Plaguehound Leggings (18736) | 26.4 |  |  |  | 26.4 | 30.5 | 24.7 | top, guide |  |
| 15 | Legplates of Heroism (226859) | 26.7 |  |  | 3.8 | 30.5 | 28.2 | 30.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Legguards of Bitter Cold (278611) | 30.1 |  |  |  | 30.1 | 26.8 | 30.4 | top |  |
| 17 | Outrider's Leather Pants (22740) | 29.4 |  |  |  | 29.4 | 23.2 | 28.7 | top |  |
| 18 | Azerothium Legplates (279265) | 28.3 |  |  |  | 28.3 | 25.3 | 27.8 | top |  |
| 19 | Dusksong Dungarees (278294) | 28.2 |  |  |  | 28.2 | 22.2 | 27.5 | top |  |
| 20 | Leggings of the White Summit (278319) | 27.3 |  |  |  | 27.3 | 24.1 | 27.6 | top |  |
| 21 | Legplates of Valor (16732) | 23.2 |  |  | 3.9 | 27.1 | 25.0 | 26.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Pristine Scorpid Leggings (252606) | 26.5 |  |  |  | 26.5 | 23.3 | 26.8 | top |  |
| 23 | Black Dragonscale Leggings (15052) | 17.0 |  |  | 9.6 | 26.7 | 26.0 | 26.8 | top |  |
| 25 | Stormshroud Pants (15057) | 23.5 |  |  | 1.6 | 25.1 | 19.9 | 25.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Defias Enforcer's Legguards (276746) | 20.1 |  |  |  | 20.1 | 25.5 | 18.7 | top, unvalued: set not in the sim |  |
| 35 | Grovekeeper Leggings (280989) | 24.2 |  |  |  | 24.2 | 21.6 | 23.8 | unvalued: set not in the sim |  |
| 44 | Beaststalker's Pants (16678) | 20.7 |  |  | 3.2 | 23.8 | 20.3 | 23.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Bloodmail Legguards (14612) | 18.2 |  |  | 5.6 | 23.8 | 21.8 | 23.4 | set partner |  |
| 46 | Grovekeeper Kilt (280995) | 23.6 |  |  |  | 23.6 | 21.1 | 23.2 | unvalued: set not in the sim |  |
| 65 | Lightforge Legplates (16728) | 19.8 |  |  | 0.4 | 20.2 | 18.5 | 20.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Savage Gladiator Leggings (11728) | 19.8 |  |  |  | 19.8 | 17.2 | 19.3 | unvalued: set not in the sim |  |
| 81 | Shadowcraft Pants (16709) | 15.8 |  |  | 3.2 | 18.9 | 15.7 | 18.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Leggings (12429) | 12.7 |  |  | 5.3 | 18.1 | 17.5 | 18.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 100 | Legguards of Heroism (226868) | 11.3 |  |  | 3.8 | 15.1 | 14.7 | 15.2 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 102 | Magister's Leggings (16687) | 7.1 |  |  | 0.3 | 7.5 | 14.6 | 6.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Legguards of Glory (280907) | 14.1 |  |  |  | 14.1 | 13.6 | 14.2 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 118 | Wildheart Kilt (16719) | 8.9 |  |  | 3.5 | 12.4 | 12.0 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Blessed Plate Leggings (250591) | 5.7 |  |  | 5.8 | 11.4 | 11.2 | 11.5 | set partner |  |
| 158 | Krol'dok Warplate Legplates (287013) | 5.7 |  |  |  | 5.7 | 5.4 | 5.7 | unvalued: set not in the sim |  |
| 170 | Kilt of Elements (16668) | 0.9 |  |  | 0.4 | 1.4 | 1.3 | 1.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Grovekeeper Trousers (281001) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | unvalued: set not in the sim |  |
| 187 | Dreadmist Leggings (16699) | 0.7 |  |  | 0.3 | 1.0 | 1.0 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Skirt (16694) | 0.4 |  |  | 0.3 | 0.8 | 0.7 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (45 of 1780 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greaves of Glory (280900) | 28.0 |  |  | 4.7 | 32.6 | 29.4 | 32.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Battleboots of Heroism (226857) | 21.6 |  |  | 3.8 | 25.5 | 32.8 | 24.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Bloodmail Boots (14616) | 18.9 |  |  | 5.6 | 24.5 | 31.2 | 23.6 | top |  |
| 4 | Earthshaker Sabatons (278961) | 26.7 |  |  |  | 26.7 | 26.9 | 27.8 | top |  |
| 5 | Furbolg Berserker's Boots (287033) | 26.7 |  |  |  | 26.7 | 26.9 | 27.8 | top, current |  |
| 6 | Summitrider Footpads (278274) | 13.5 |  |  |  | 13.5 | 27.8 | 12.2 | top |  |
| 7 | Pulsewalker Boots (278919) | 26.9 |  |  |  | 26.9 | 21.2 | 26.3 | top |  |
| 8 | Stillwater Striders (278930) | 26.9 |  |  |  | 26.9 | 21.2 | 26.3 | top |  |
| 9 | Greaves of Glory (273947) | 26.6 |  |  |  | 26.6 | 23.4 | 26.8 | top |  |
| 10 | Boots of Emerald Lightning (278444) | 20.8 |  |  |  | 20.8 | 26.0 | 19.3 | top |  |
| 11 | Windreaver Greaves (13967) | 20.1 |  |  |  | 20.1 | 25.5 | 18.7 | top, guide |  |
| 12 | Grovewalker Treads (278211) | 23.2 |  |  |  | 23.2 | 20.2 | 22.6 | top |  |
| 13 | Grovekeeper Treads (280990) | 17.3 |  |  |  | 17.3 | 23.2 | 16.8 | top, unvalued: set not in the sim |  |
| 14 | Foreststalker Treads (278480) | 23.1 |  |  |  | 23.1 | 18.2 | 22.7 | top |  |
| 15 | Sabatons of Heroism (226871) | 13.7 |  |  | 3.8 | 17.5 | 22.8 | 17.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Sabatons of Glory (280906) | 21.1 |  |  |  | 21.1 | 21.3 | 22.0 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 17 | Defiler's Plate Greaves (20208) | 17.5 |  |  | 4.0 | 21.4 | 19.5 | 21.1 | top |  |
| 18 | Grovekeeper Sandals (280996) | 21.1 |  |  |  | 21.1 | 18.2 | 20.5 | top, unvalued: set not in the sim |  |
| 19 | Rootbreaker Boots (278214) | 20.9 |  |  |  | 20.9 | 18.7 | 20.6 | top |  |
| 20 | Drudge Boots (21532) | 19.9 |  |  |  | 19.9 | 17.4 | 19.4 | top |  |
| 21 | Sabatons of Glory (273951) | 19.0 |  |  |  | 19.0 | 19.1 | 19.8 | top |  |
| 22 | Masterwork Boots of the Tiger (10270, suffix 708) | 18.7 |  |  |  | 18.7 | 16.5 | 18.3 | top |  |
| 23 | Supreme Shoes of the Tiger (15435, suffix 708) | 18.7 |  |  |  | 18.7 | 16.5 | 18.3 | top |  |
| 25 | Apprentice's Protective Treads (280078) | 18.7 |  |  |  | 18.7 | 14.7 | 18.5 | top |  |
| 26 | Shadowcraft Boots (16711) | 15.5 |  |  | 3.2 | 18.7 | 18.3 | 17.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shriekstep Slippers (278463) | 9.0 |  |  |  | 9.0 | 18.5 | 8.1 | top |  |
| 30 | Battlechaser's Greaves (12555) | 18.1 |  |  |  | 18.1 | 16.0 | 17.7 | guide |  |
| 46 | Defiler's Leather Boots (20186) | 12.6 |  |  | 4.0 | 16.6 | 14.8 | 16.2 | set partner |  |
| 47 | Beaststalker's Boots (16675) | 13.3 |  |  | 3.2 | 16.4 | 13.7 | 15.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Grovekeeper Stompers (281002) | 8.3 |  |  |  | 8.3 | 16.2 | 7.5 | unvalued: set not in the sim |  |
| 56 | Greaves of Withering Despair (22240) | 8.1 |  |  |  | 8.1 | 16.0 | 7.4 | guide |  |
| 57 | Lavawalker Greaves (13527) | 12.2 |  |  |  | 12.2 | 15.9 | 11.9 | guide |  |
| 58 | Savage Gladiator Greaves (11731) | 15.8 |  |  |  | 15.8 | 13.6 | 15.4 | unvalued: set not in the sim |  |
| 63 | Blessed Plate Boots (250587) | 9.5 |  |  | 5.8 | 15.3 | 14.9 | 15.3 | set partner |  |
| 74 | Imperial Plate Boots (12426) | 9.2 |  |  | 5.3 | 14.5 | 14.2 | 14.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Defiler's Chain Greaves (20154) | 9.5 |  |  | 4.0 | 13.4 | 11.5 | 12.9 | set partner |  |
| 85 | Boots of Valor (16734) | 9.5 |  |  | 3.9 | 13.4 | 12.5 | 13.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Defias Enforcer's Prowlers (287021) | 8.8 |  |  |  | 8.8 | 8.5 | 8.9 | unvalued: set not in the sim |  |
| 127 | Lightforge Boots (16725) | 7.8 |  |  | 0.4 | 8.2 | 7.9 | 8.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Boots of Elements (16670) | 6.5 |  |  | 0.4 | 6.9 | 5.7 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Wildheart Boots (16715) | 0.2 |  |  | 3.5 | 3.7 | 3.7 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Boots (16682) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Dreadmist Sandals (16704) | 0.5 |  |  | 0.3 | 0.8 | 0.8 | 0.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Sandals (16691) | 0.2 |  |  | 0.3 | 0.5 | 0.5 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Stormcloth Boots (10039) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: set not in the sim |  |

## finger (30 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 29.6 |  |  |  | 29.6 | 29.9 | 30.8 | top, unvalued: set not in the sim |  |
| 2 | Gloomrunner's Ring (278426) | 19.5 |  |  |  | 19.5 | 29.7 | 17.9 | top |  |
| 3 | Don Julio's Band (19325) | 23.6 |  |  |  | 23.6 | 28.8 | 23.1 | top, current | yes |
| 4 | Ring of Violet Diamonds (278921) | 26.4 |  |  |  | 26.4 | 26.5 | 27.5 | top |  |
| 5 | Warden's Signet of Ferocity (275981) | 18.2 |  |  |  | 18.2 | 25.7 | 17.6 | top, guide |  |
| 6 | Watcher's Signet of Ferocity (275976) | 17.0 |  |  |  | 17.0 | 24.5 | 16.3 | top |  |
| 7 | Loop of Lingering Echoes (278433) | 23.1 |  |  |  | 23.1 | 20.0 | 23.3 | top | yes |
| 8 | Tracker's Signet of Ferocity (275972) | 15.1 |  |  |  | 15.1 | 22.7 | 14.4 | top |  |
| 9 | Ring of Last Light (278311) | 22.3 |  |  |  | 22.3 | 19.3 | 22.6 | top |  |
| 10 | Cutthroat's Signet (272408) | 16.3 |  |  |  | 16.3 | 22.5 | 15.1 | top, guide |  |
| 11 | Blackstone Ring (17713) | 13.8 |  |  |  | 13.8 | 21.5 | 13.1 | top, guide |  |
| 12 | Initiate's Signet of Ferocity (275968) | 13.8 |  |  |  | 13.8 | 21.5 | 13.1 | top |  |
| 13 | Tarnished Elven Ring (18500) | 13.8 |  |  |  | 13.8 | 20.4 | 12.8 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 9.8 |  |  |  | 9.8 | 19.2 | 8.9 | top |  |
| 15 | Signet of the Soulless Rider (284102) | 13.6 |  |  |  | 13.6 | 17.2 | 13.3 | top, unvalued: set not in the sim |  |
| 16 | Venomvessel Ring (280015) | 8.2 |  |  |  | 8.2 | 17.0 | 7.4 | top, guide |  |
| 17 | Rune Band of Wizardry (22339) | 8.2 |  |  |  | 8.2 | 16.1 | 7.5 | top, guide |  |
| 18 | Engraved Band (260219) | 15.8 |  |  |  | 15.8 | 14.1 | 15.9 | top, guide |  |
| 19 | Channeler's Ring (272406) | 8.0 |  |  |  | 8.0 | 15.9 | 7.3 | top |  |
| 20 | Painweaver Band (13098) | 15.5 |  |  |  | 15.5 | 12.8 | 15.7 | top, current |  |
| 21 | Legionnaire's Band (19510) | 15.4 |  |  |  | 15.4 | 13.7 | 15.1 | top |  |
| 22 | Ring of Demonic Guile (18314) | 7.5 |  |  |  | 7.5 | 15.4 | 6.8 | top, guide |  |
| 23 | Initiate's Signet of Vigilance (275971) | 14.0 |  |  |  | 14.0 | 14.7 | 15.0 | top |  |
| 24 | Tracker's Signet of Vigilance (275975) | 14.0 |  |  |  | 14.0 | 14.7 | 15.0 | top |  |
| 25 | Watcher's Signet of Vigilance (275980) | 14.0 |  |  |  | 14.0 | 14.7 | 15.0 | top |  |
| 26 | Warden's Signet of Vigilance (275984) | 14.0 |  |  |  | 14.0 | 14.7 | 15.0 | top |  |
| 27 | Opal Ring of the Tiger (11980, suffix 699) | 14.7 |  |  |  | 14.7 | 13.0 | 14.4 | top |  |
| 28 | Prismatic Band of the Tiger (12017, suffix 698) | 14.1 |  |  |  | 14.1 | 12.5 | 13.8 | top |  |
| 65 | Band of the Ogre King (18522) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | guide |  |
| 132 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 11.7 | 12.4 |  |  | 24.1 | 21.5 | 24.3 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 22.3 |  |  | 22.3 | 22.3 | 22.3 | top, current | yes |
| 3 | Hand of Justice (11815) | 3.8 | 17.5 |  |  | 21.3 | 21.1 | 21.3 | top, guide |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 20.1 |  |  | 20.1 | 20.1 | 20.1 | top |  |
| 5 | Prism of Duality (278304) | 9.0 |  |  |  | 9.0 | 18.5 | 8.1 | top |  |
| 6 | Adaptive Combat Assistant (272437) | 15.4 | 0.5 |  |  | 15.9 | 16.7 | 17.0 | top, guide |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 8 | Smolderweb's Eye (13213) | 7.5 |  |  |  | 7.5 | 15.4 | 6.8 | top, guide |  |
| 9 | Rune of the Guard Captain (19120) | 9.7 |  |  |  | 9.7 | 15.0 | 9.2 | top, guide |  |
| 10 | Behemoth Bones (280065) | 10.7 |  |  |  | 10.7 | 10.3 | 10.8 | top |  |
| 11 | Barov Peasant Caller (14022) | 0.0 | 10.3 |  |  | 10.3 | 10.3 | 10.3 | top |  |
| 12 | Counterattack Lodestone (18537) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, guide |  |
| 13 | The Hanging Thread (278939) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top |  |
| 14 | Lucky Shovelnose Tuft (280060) | 7.8 |  |  |  | 7.8 | 7.5 | 7.8 | top, guide |  |
| 15 | Cannonball Runner (13382) | 3.7 |  |  |  | 3.7 | 7.7 | 3.4 | top, guide: unmodelled use |  |
| 16 | Flamebreak Talisman (280071) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 17 | Vigilance Charm (18370) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | top, guide |  |
| 18 | Jewel of the Guard Captain (270225) | 6.3 |  |  |  | 6.3 | 5.0 | 6.4 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 20 | Thaelemaches' Talisman (276337) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top, guide |  |
| 21 | Scalding Flamehoof (280074) | 5.4 |  |  |  | 5.4 | 4.7 | 5.2 | top, guide |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 34 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 49 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 751 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Teebu's Blazing Longsword (1728) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | top, current | yes |
| 2 | Deathbringer (17068) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 3 | Dal'Rend's Sacred Charge (12940) | 14.6 |  | -27.1 | 7.9 | -4.6 | -7.3 | -4.4 | top, guide |  |
| 4 | Sword of Zeal (6622) | 0.0 | 21.1 | -25.6 |  | -4.4 | -4.4 | -4.4 | top, guide |  |
| 5 | Ironfoe (11684) | 0.0 | 49.3 | -54.2 |  | -4.9 | -4.9 | -4.9 | top, guide |  |
| 6 | Dreadmire Hatchet (278227) | 7.8 |  | -13.4 |  | -5.7 | -6.0 | -5.6 | top |  |
| 7 | Vis'kag the Bloodletter (17075) | 0.0 | 11.3 | -18.9 |  | -7.6 | -7.6 | -7.6 | top |  |
| 8 | Krol Blade (2244) | 16.7 |  | -29.0 |  | -12.4 | -15.2 | -12.1 | top |  |
| 9 | Deepscar Knucklebreaker (278555) | 11.5 |  | -24.1 |  | -12.6 | -14.1 | -12.5 | top |  |
| 10 | Ironwood Blade (279259) | 13.2 |  | -33.7 |  | -20.5 | -12.8 | -21.2 | top, guide |  |
| 11 | Thrash Blade (17705) | 0.0 | 38.7 | -52.1 |  | -13.4 | -13.4 | -13.4 | top |  |
| 12 | Yjn'raathma, Sword of the Still Wind (278224) | 6.3 |  | -20.3 |  | -14.0 | -15.3 | -14.3 | top |  |
| 13 | Frostbite (19103) | 10.6 |  | -28.5 |  | -17.9 | -18.3 | -17.9 | top |  |
| 14 | Axe of the Deep Woods (811) | 0.0 | 13.6 | -32.0 |  | -18.5 | -18.5 | -18.5 | top |  |
| 15 | Rumination (278218) | 6.3 |  | -27.5 |  | -21.2 | -21.5 | -21.2 | top |  |
| 16 | Legionnaire's Sword (19550) | 9.2 |  | -31.9 |  | -22.7 | -23.1 | -22.6 | top |  |
| 17 | Blade of Senseless Slaughter (284101) | 10.3 |  | -34.5 |  | -24.2 | -25.0 | -24.3 | top, unvalued: set not in the sim |  |
| 18 | Frostguard (12797) | 0.0 |  | -25.6 |  | -25.6 | -25.6 | -25.6 | top |  |
| 19 | Rivenspike (13286) | 0.0 | 1.2 | -30.1 |  | -28.9 | -28.9 | -28.9 | top |  |
| 20 | Mass of McGowan (13006) | 7.1 |  | -36.7 |  | -29.7 | -29.9 | -29.6 | top |  |
| 21 | Greenhammer (279261) | 12.5 |  | -50.0 |  | -37.4 | -30.5 | -38.4 | guide |  |
| 25 | Demonfork (12621) | 0.0 |  | -33.7 |  | -33.7 | -33.7 | -33.7 | unvalued: unmodelled chance on hit |  |
| 40 | Skullforge Reaver (13361) | 0.0 | 2.0 | -45.2 |  | -43.3 | -43.3 | -43.3 | guide |  |
| 63 | Quel'Serrar (18348) | 0.0 |  | -56.9 |  | -56.9 | -56.9 | -56.9 | guide |  |
| 74 | Felstriker (12590) | 0.0 | 30.0 | -93.1 |  | -63.1 | -63.1 | -63.1 | guide |  |
| 80 | Serenity (12781) | 0.0 |  | -66.7 |  | -66.7 | -66.7 | -66.7 | unvalued: unmodelled chance on hit |  |
| 81 | Eskhandar's Right Claw (18203) | 0.0 | 33.4 | -104.6 | 4.0 | -67.1 | -67.1 | -67.1 | set partner |  |
| 104 | Mirah's Song (15806) | 12.0 |  | -89.5 |  | -77.4 | -78.8 | -77.7 | guide |  |
| 135 | Flurry Axe (871) | 0.0 | 41.9 | -135.1 |  | -93.3 | -93.3 | -93.3 | current |  |
| 149 | Hurd Smasher (13198) | 0.0 |  | -101.4 |  | -101.4 | -101.4 | -101.4 | unvalued: unmodelled chance on hit |  |
| 151 | Silent Fang (13953) | 0.0 |  | -101.7 |  | -101.7 | -101.7 | -101.7 | unvalued: unmodelled chance on hit |  |
| 153 | Jang'thraze the Protector (9380) | 0.0 |  | -102.1 |  | -102.1 | -102.1 | -102.1 | unvalued: unmodelled use, chance on hit |  |
| 154 | Jang'thraze the Protector (11086) | 0.0 |  | -102.1 |  | -102.1 | -102.1 | -102.1 | unvalued: unmodelled use, chance on hit |  |
| 164 | Fist of the Damned (10804) | 0.0 |  | -107.2 |  | -107.2 | -107.2 | -107.2 | unvalued: unmodelled chance on hit |  |
| 182 | Fist of Stone (17733) | 0.0 |  | -112.7 |  | -112.7 | -112.7 | -112.7 | unvalued: unmodelled chance on hit |  |
| 183 | Fist of Stone (17943) | 0.0 |  | -112.7 |  | -112.7 | -112.7 | -112.7 | unvalued: unmodelled chance on hit |  |
| 208 | Enchanted Azsharite Felbane Dagger (10697) | 5.7 |  | -131.9 |  | -126.3 | -126.5 | -126.2 | unvalued: unmodelled use |  |
| 220 | Julie's Dagger (6660) | 0.0 |  | -140.6 |  | -140.6 | -140.6 | -140.6 | unvalued: unmodelled chance on hit |  |

## offhand (31 of 601 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironwood Blade (279259) | 13.2 |  | 22.5 |  | 35.7 | 43.4 | 35.0 | top, guide |  |
| 2 | Greenhammer (279261) | 12.5 |  | 15.0 |  | 27.6 | 34.5 | 26.6 | top, guide |  |
| 3 | Dreadmire Hatchet (278227) | 7.8 |  | 25.5 |  | 33.3 | 33.0 | 33.3 | top |  |
| 4 | Flurry Axe (871) | 0.0 | 32.2 |  |  | 32.2 | 32.2 | 32.2 | top, current | yes |
| 5 | Deepscar Knucklebreaker (278555) | 11.5 |  | 20.0 |  | 31.5 | 30.0 | 31.6 | top |  |
| 6 | Yjn'raathma, Sword of the Still Wind (278224) | 6.3 |  | 23.4 |  | 29.7 | 28.4 | 29.4 | top |  |
| 7 | Frostbite (19103) | 10.6 |  | 18.9 |  | 29.5 | 29.1 | 29.6 | top |  |
| 8 | Rumination (278218) | 6.3 |  | 22.3 |  | 28.7 | 28.4 | 28.7 | top |  |
| 9 | Deathbringer (17068) | 0.0 | 3.1 | 25.1 |  | 28.2 | 28.2 | 28.2 | top |  |
| 10 | Thrash Blade (17705) | 0.0 | 18.9 | 9.1 |  | 28.0 | 28.0 | 28.0 | top |  |
| 11 | Vis'kag the Bloodletter (17075) | 0.0 | 3.7 | 23.8 |  | 27.5 | 27.5 | 27.5 | top |  |
| 12 | Legionnaire's Sword (19550) | 9.2 |  | 17.6 |  | 26.8 | 26.4 | 26.8 | top |  |
| 13 | Dragon's Call (10847) | 0.0 | 11.1 | 14.8 |  | 26.0 | 26.0 | 26.0 | top |  |
| 14 | Eskhandar's Left Claw (18202) | 10.0 | 4.4 | 6.9 | 4.0 | 25.3 | 24.1 | 25.1 | top |  |
| 15 | Stormwraith's Talon (278220) | 9.7 |  | 15.6 |  | 25.3 | 23.2 | 25.2 | top |  |
| 16 | Assassination Blade (13036) | 13.9 |  | 11.0 |  | 24.8 | 22.1 | 25.0 | top |  |
| 17 | Felstriker (12590) | 0.0 | 17.3 | 7.4 |  | 24.7 | 24.7 | 24.7 | top, guide |  |
| 18 | Cinderedge Crescent (280029) | 10.3 |  | 14.3 |  | 24.6 | 23.1 | 24.7 | top |  |
| 19 | Argent Avenger (13246) | 4.4 | 6.2 | 13.7 |  | 24.4 | 24.2 | 24.4 | top |  |
| 20 | Secare'alas, Edge of Shattering Skies (278461) | 7.5 |  | 8.6 |  | 16.1 | 24.0 | 15.4 | top |  |
| 21 | Crystal-Infused Cleaver (279908) | 10.1 |  | 13.6 |  | 23.7 | 22.3 | 23.9 | top |  |
| 22 | Talon of Tor'Rel (280012) | 5.0 |  | 17.6 |  | 22.6 | 22.4 | 22.6 | top |  |
| 24 | Mirah's Song (15806) | 12.0 |  | 9.0 |  | 21.0 | 19.6 | 20.8 | guide |  |
| 27 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  | 12.8 | 7.9 | 20.7 | 20.7 | 20.7 | guide |  |
| 48 | Skullforge Reaver (13361) | 0.0 | 1.5 | 14.8 |  | 16.3 | 16.3 | 16.3 | guide |  |
| 100 | Serenity (12781) | 0.0 |  | 5.6 |  | 5.6 | 5.6 | 5.6 | unvalued: unmodelled chance on hit |  |
| 103 | Hurd Smasher (13198) | 0.0 |  | 4.9 |  | 4.9 | 4.9 | 4.9 | unvalued: unmodelled chance on hit |  |
| 111 | Jang'thraze the Protector (9380) | 0.0 |  | 3.6 |  | 3.6 | 3.6 | 3.6 | unvalued: unmodelled use, chance on hit |  |
| 119 | Fist of the Damned (10804) | 0.0 |  | 1.3 |  | 1.3 | 1.3 | 1.3 | unvalued: unmodelled chance on hit |  |
| 131 | Enchanted Azsharite Felbane Dagger (10697) | 5.7 |  | -7.3 |  | -1.6 | -1.8 | -1.5 | unvalued: unmodelled use |  |
| 137 | Julie's Dagger (6660) | 0.0 |  | -4.0 |  | -4.0 | -4.0 | -4.0 | unvalued: unmodelled chance on hit |  |

## ranged (22 of 329 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 11.9 |  |  |  | 11.9 | 19.7 | 11.2 | top |  |
| 2 | Satyr's Bow (18323) | 8.8 |  |  |  | 8.8 | 16.6 | 8.0 | top, current |  |
| 3 | Blackcrow (12651) | 8.6 |  |  |  | 8.6 | 15.4 | 7.9 | top, guide |  |
| 4 | Deep Jungle Rifle (280020) | 8.2 |  |  |  | 8.2 | 12.0 | 7.8 | top, guide |  |
| 5 | Precisely Calibrated Boomstick (2100) | 10.3 |  |  |  | 10.3 | 8.1 | 10.2 | top |  |
| 6 | Bloodseeker (19107) | 10.1 |  |  |  | 10.1 | 8.9 | 9.9 | top, guide | yes |
| 7 | Truesight Rifle (280083) | 8.4 |  |  |  | 8.4 | 7.0 | 8.5 | top |  |
| 8 | Archstrike Bow of the Tiger (15289, suffix 684) | 8.0 |  |  |  | 8.0 | 7.1 | 7.9 | top |  |
| 9 | Hawkeye Bow of the Tiger (15296, suffix 683) | 7.4 |  |  |  | 7.4 | 6.6 | 7.3 | top |  |
| 10 | Guttbuster (13139) | 7.2 |  |  |  | 7.2 | 6.1 | 6.9 | top |  |
| 11 | Riphook (12653) | 6.9 |  |  |  | 6.9 | 6.7 | 7.0 | top |  |
| 12 | Ancient Bone Bow (18680) | 6.9 |  |  |  | 6.9 | 5.5 | 6.6 | top |  |
| 13 | Assassin's Throwing Axe (21135) | 6.9 |  |  |  | 6.9 | 5.5 | 6.6 | top |  |
| 14 | Escape Plan (287026) | 6.9 |  |  |  | 6.9 | 5.5 | 6.6 | top |  |
| 15 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.7 |  |  |  | 6.7 | 5.9 | 6.5 | top |  |
| 16 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.7 |  |  |  | 6.7 | 5.9 | 6.5 | top |  |
| 17 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.7 |  |  |  | 6.7 | 5.9 | 6.5 | top |  |
| 18 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.7 |  |  |  | 6.7 | 5.9 | 6.5 | top |  |
| 19 | Vicious Throwing Stars (270106) | 6.7 |  |  |  | 6.7 | 5.9 | 6.5 | top |  |
| 20 | Flightblade Throwing Axe (13173) | 6.4 |  |  |  | 6.4 | 6.1 | 6.4 | top |  |
| 21 | Crystal Slugthrower (20722) | 6.3 |  |  |  | 6.3 | 6.1 | 6.3 | top |  |
| 26 | Houndmaster's Bow (11628) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |

