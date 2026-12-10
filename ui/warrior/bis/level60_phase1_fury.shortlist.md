# Shortlist: fury

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `59f131978a69e9ba606b`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.0% (at 8% hit).

Weights per point (the six largest):

- current: Expertise 17.2741, Crit 10.5820, Strength 0.6626, Agility 0.6118, AttackPower 0.3067, Hit 0.2280
- below 8% hit: Hit 14.8086, Expertise 14.3763, Crit 9.0963, Strength 0.6366, Agility 0.4759, AttackPower 0.2947
- above 8% hit: Expertise 17.2719, Crit 10.5890, Strength 0.6626, Agility 0.6121, AttackPower 0.3067, Hit 0.2340

## head (44 of 2021 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 33.5 |  |  |  | 33.5 | 59.3 | 33.6 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 11.0 |  |  |  | 11.0 | 38.7 | 11.1 | top, guide |  |
| 3 | Stalwart Helm (250599) | 9.9 |  |  |  | 9.9 | 38.6 | 9.9 | top, guide |  |
| 4 | Helm of the Unbreakable (278315) | 37.8 |  |  |  | 37.8 | 33.0 | 37.8 | top |  |
| 5 | Scarlet Executioner's Guise (284086) | 16.2 |  |  |  | 16.2 | 37.5 | 16.3 | top |  |
| 6 | Greathelm of the Colossus (278258) | 21.4 |  |  |  | 21.4 | 35.2 | 21.4 | top |  |
| 7 | Helm of Glory (280904) | 29.8 |  |  | 4.1 | 33.9 | 31.7 | 33.9 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Moon Guard Warhelm (278524) | 33.7 |  |  |  | 33.7 | 30.7 | 33.7 | top |  |
| 9 | Helm of the Executioner (22411) | 10.3 |  |  |  | 10.3 | 31.8 | 10.3 | top |  |
| 10 | Greathelm of Glory (280910) | 31.3 |  |  |  | 31.3 | 27.4 | 31.3 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 11 | Mask of Festering Madness (278237) | 16.8 |  |  |  | 16.8 | 30.6 | 16.8 | top |  |
| 12 | Eye of Rend (12587) | 25.9 |  |  |  | 25.9 | 30.6 | 25.9 | top, guide |  |
| 13 | Roostkeeper's Visage (278273) | 29.5 |  |  |  | 29.5 | 26.3 | 29.5 | top |  |
| 14 | Outlaw's Collar (279253) | 28.7 |  |  |  | 28.7 | 23.6 | 28.7 | top |  |
| 15 | Crown of Heroism (226860) | 23.2 |  |  | 3.3 | 26.5 | 24.5 | 26.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Defias Enforcer's Mask (287019) | 26.5 |  |  |  | 26.5 | 23.2 | 26.5 | top, unvalued: set not in the sim |  |
| 17 | Ragefury Eyepatch (11735) | 25.1 |  |  |  | 25.1 | 22.0 | 25.2 | top, guide |  |
| 18 | Crown of the Blackmaw (278960) | 24.5 |  |  |  | 24.5 | 22.5 | 24.5 | top |  |
| 19 | Exalted Helmet of the Tiger (14979, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 20 | Supreme Crown of the Tiger (15439, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 21 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 22 | Black Dragonscale Helm (252605) | 23.4 |  |  |  | 23.4 | 19.1 | 23.4 | top |  |
| 26 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 22.9 |  |  |  | 22.9 | 20.0 | 22.9 | top |  |
| 28 | Commander's Helm of the Tiger (10379, suffix 720) | 22.9 |  |  |  | 22.9 | 20.0 | 22.9 | top |  |
| 29 | Hyperion Helm of the Tiger (10388, suffix 720) | 22.9 |  |  |  | 22.9 | 20.0 | 22.9 | top |  |
| 30 | Grand Crown of the Tiger (15193, suffix 720) | 22.9 |  |  |  | 22.9 | 20.0 | 22.9 | top |  |
| 33 | Grovekeeper Antlers (280992) | 22.5 |  |  |  | 22.5 | 20.0 | 22.5 | unvalued: set not in the sim |  |
| 60 | Shadowcraft Cap (16707) | 16.2 |  |  | 3.1 | 19.3 | 16.4 | 19.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Helm of Valor (16731) | 15.4 |  |  | 3.3 | 18.7 | 17.1 | 18.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Imperial Plate Helm (12427) | 11.9 |  |  | 4.1 | 16.1 | 15.6 | 16.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Grovekeeper Cowl (280998) | 0.9 |  |  |  | 0.9 | 15.5 | 0.9 | unvalued: set not in the sim |  |
| 84 | Beaststalker's Cap (16677) | 12.2 |  |  | 3.1 | 15.3 | 12.6 | 15.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Faceguard of Heroism (226869) | 11.9 |  |  | 3.3 | 15.2 | 14.8 | 15.2 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 92 | Lightforge Helm (16727) | 13.6 |  |  | 0.2 | 13.8 | 12.5 | 13.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Savage Gladiator Helm (11729) | 12.6 |  |  |  | 12.6 | 10.8 | 12.6 | unvalued: set not in the sim |  |
| 98 | Grovekeeper Headdress (280986) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | unvalued: set not in the sim |  |
| 101 | Helm of Wrath (16963) | 11.3 |  |  |  | 11.3 | 10.8 | 11.3 | unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 138 | Wildheart Cowl (16720) | 4.2 |  |  | 3.3 | 7.5 | 7.3 | 7.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Coif of Elements (16667) | 5.1 |  |  | 0.2 | 5.3 | 5.1 | 5.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Mask (16698) | 0.5 |  |  | 0.2 | 0.8 | 0.7 | 0.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Magister's Crown (16686) | 0.4 |  |  | 0.2 | 0.7 | 0.6 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Devout Crown (16693) | 0.3 |  |  | 0.2 | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 220 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (31 of 528 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 15.1 |  |  |  | 15.1 | 27.2 | 15.1 | top | yes |
| 2 | Great Bear's Mark (278323) | 25.2 |  |  |  | 25.2 | 22.0 | 25.2 | top |  |
| 3 | Gorget of Remorse (278475) | 19.4 |  |  |  | 19.4 | 24.8 | 19.4 | top |  |
| 4 | Beads of Ogre Might (22150) | 7.6 |  |  |  | 7.6 | 21.9 | 7.6 | top, current |  |
| 5 | Seed of Unreason (278271) | 21.6 |  |  |  | 21.6 | 19.7 | 21.6 | top |  |
| 6 | Skywarden Pendant (278298) | 8.2 |  |  |  | 8.2 | 21.0 | 8.2 | top |  |
| 7 | Pendant of Celerity (22340) | 6.3 |  |  |  | 6.3 | 19.6 | 6.4 | top, guide |  |
| 8 | Sentimental Locket (276740) | 4.9 |  |  |  | 4.9 | 19.3 | 4.9 | top, guide |  |
| 9 | Star of Mystaria (12103) | 0.3 |  |  |  | 0.3 | 19.3 | 0.3 | top |  |
| 10 | Horn of Ve'han (275736) | 0.3 |  |  |  | 0.3 | 19.3 | 0.3 | top, guide |  |
| 11 | Riptide Pendant (278933) | 19.2 |  |  |  | 19.2 | 17.4 | 19.2 | top |  |
| 12 | Mark of Fordring (15411) | 18.6 |  |  |  | 18.6 | 16.8 | 18.6 | top, guide |  |
| 13 | Amulet of the Darkmoon (19491) | 18.2 |  |  |  | 18.2 | 15.4 | 18.3 | top, guide |  |
| 14 | Nacreous Shell Necklace (22403) | 0.6 |  |  |  | 0.6 | 15.1 | 0.6 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top |  |
| 16 | Eskhandar's Collar (18205) | 10.6 |  |  | 3.7 | 14.3 | 12.8 | 14.3 | top |  |
| 17 | Prismatic Pendant of the Tiger (12048, suffix 698) | 13.4 |  |  |  | 13.4 | 11.8 | 13.4 | top |  |
| 18 | Vermilion Necklace of the Tiger (12027, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 19 | Granite Necklace of the Tiger (12036, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 20 | Jungle Necklace of the Tiger (12046, suffix 695) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 21 | Selenium Chain of the Tiger (12025, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 22 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 23 | Marble Necklace of the Tiger (12034, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 24 | Obsidian Pendant of the Tiger (12035, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 25 | Swamp Pendant of the Tiger (12045, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 26 | Whisperchain Amulet (278453) | 10.9 |  |  |  | 10.9 | 9.4 | 10.9 | top |  |
| 27 | Fire Opal Necklace of the Tiger (11946, suffix 692) | 10.9 |  |  |  | 10.9 | 9.5 | 10.9 | top |  |
| 28 | Artifact Seeker's Pendant (277202) | 10.9 |  |  |  | 10.9 | 9.5 | 10.9 | top |  |
| 29 | Emberfury Talisman (12929) | 10.8 |  |  |  | 10.8 | 9.3 | 10.8 | guide |  |
| 77 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Drakefire Amulet (16309) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (47 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shoulders of Glory (280903) | 36.5 |  |  | 4.1 | 40.7 | 35.7 | 40.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Thundercrest Pauldrons (278297) | 22.2 |  |  |  | 22.2 | 34.8 | 22.3 | top |  |
| 3 | Shoulders of Glory (273946) | 33.5 |  |  |  | 33.5 | 29.0 | 33.5 | top |  |
| 4 | Truestrike Shoulders (12927) | 7.7 |  |  |  | 7.7 | 29.3 | 7.7 | top, guide |  |
| 5 | Darkspear Pauldrons (272105) | 27.1 |  |  |  | 27.1 | 21.9 | 27.1 | top |  |
| 6 | Darkspear Epaulets (272106) | 27.1 |  |  |  | 27.1 | 21.9 | 27.1 | top, current |  |
| 7 | Hermit's Pauldron (275737) | 8.3 |  |  |  | 8.3 | 26.9 | 8.3 | top, guide |  |
| 8 | Pauldrons of Glory (280909) | 26.6 |  |  |  | 26.6 | 23.3 | 26.5 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 9 | Defiler's Plate Spaulders (20212) | 22.3 |  |  | 3.6 | 26.0 | 23.2 | 26.0 | top |  |
| 10 | Wyrmhide Spaulders (12082) | 4.0 |  |  |  | 4.0 | 25.7 | 4.0 | top, guide |  |
| 11 | Twin Fang Mantle (278660) | 19.3 |  |  |  | 19.3 | 24.3 | 19.3 | top |  |
| 12 | Pauldrons of Glory (273950) | 24.2 |  |  |  | 24.2 | 21.2 | 24.2 | top |  |
| 13 | Spaulders of Containment (287022) | 23.9 |  |  |  | 23.9 | 20.7 | 23.9 | top |  |
| 14 | Defiler's Leather Shoulders (20194) | 20.2 |  |  | 3.6 | 23.9 | 21.1 | 23.9 | top |  |
| 15 | Spaulders of Lost Paths (278421) | 11.2 |  |  |  | 11.2 | 23.4 | 11.3 | top |  |
| 16 | Pauldrons of the Hollow God (278431) | 0.8 |  |  |  | 0.8 | 22.7 | 0.8 | top |  |
| 17 | Defiler's Lamellar Spaulders (20184) | 22.3 |  |  |  | 22.3 | 19.5 | 22.3 | top |  |
| 18 | Savage Gladiator Shoulders (277117) | 7.5 |  |  |  | 7.5 | 21.8 | 7.5 | top, guide: set not in the sim |  |
| 19 | Lightforge Spaulders (16729) | 9.2 |  |  | 0.2 | 9.5 | 21.7 | 9.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Spaulders of the King's Hunt (278410) | 8.8 |  |  |  | 8.8 | 21.5 | 8.8 | top |  |
| 21 | Drake Root Pauldrons (278394) | 21.1 |  |  |  | 21.1 | 18.6 | 21.1 | top |  |
| 22 | Death's Clutch (14503) | 12.9 |  |  |  | 12.9 | 20.0 | 12.9 | top, guide |  |
| 23 | Black Dragonscale Shoulders (15051) | 12.3 |  |  | 7.0 | 19.3 | 18.8 | 19.3 | top |  |
| 24 | Spaulders of Heroism (226858) | 15.3 |  |  | 3.3 | 18.6 | 16.7 | 18.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Darkspear Spaulders (272108) | 18.5 |  |  |  | 18.5 | 16.7 | 18.5 | top |  |
| 26 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 27 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 28 | Supreme Shoulders of the Tiger (15441, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 29 | Triumphant Shoulder Pads of the Tiger (15686, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 30 | Dark Warder's Pauldrons (22241) | 17.7 |  |  |  | 17.7 | 15.1 | 17.7 | guide |  |
| 31 | Pauldrons of Heroism (226867) | 14.1 |  |  | 3.3 | 17.4 | 15.7 | 17.4 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 37 | Shadowcraft Spaulders (16708) | 13.5 |  |  | 3.1 | 16.6 | 16.5 | 16.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Grovekeeper Mantle (280993) | 16.1 |  |  |  | 16.1 | 14.5 | 16.1 | unvalued: set not in the sim |  |
| 49 | Spaulders of Valor (16733) | 12.8 |  |  | 3.3 | 16.1 | 14.6 | 16.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Defiler's Chain Pauldrons (20158) | 12.2 |  |  | 3.6 | 15.9 | 13.2 | 15.9 | set partner |  |
| 61 | Grovekeeper Spaulders (280987) | 14.8 |  |  |  | 14.8 | 13.2 | 14.8 | unvalued: set not in the sim |  |
| 77 | Defias Enforcer's Shoulderpads (276741) | 13.9 |  |  |  | 13.9 | 12.8 | 13.9 | unvalued: set not in the sim |  |
| 85 | Imperial Plate Shoulders (12428) | 8.0 |  |  | 4.1 | 12.1 | 11.8 | 12.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 86 | Stormshroud Shoulders (15058) | 10.6 |  |  | 1.4 | 12.0 | 10.5 | 12.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Beaststalker's Mantle (16679) | 6.7 |  |  | 3.1 | 9.8 | 8.3 | 9.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Pauldrons of Elements (16669) | 3.4 |  |  | 0.2 | 3.7 | 3.5 | 3.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Wildheart Spaulders (16718) | 0.3 |  |  | 3.3 | 3.6 | 3.6 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Grovekeeper Shoulderpads (280999) | 0.9 |  |  |  | 0.9 | 0.8 | 0.9 | unvalued: set not in the sim |  |
| 158 | Dreadmist Mantle (16701) | 0.4 |  |  | 0.2 | 0.7 | 0.6 | 0.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Magister's Mantle (16689) | 0.3 |  |  | 0.2 | 0.5 | 0.5 | 0.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Devout Mantle (16695) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Unerring (278412) | 14.4 |  |  |  | 14.4 | 27.7 | 14.5 | top | yes |
| 2 | Eskhandar's Pelt (18204) | 10.8 |  |  | 3.7 | 14.5 | 27.6 | 14.5 | top |  |
| 3 | Howler's Furs (272414) | 8.8 |  |  |  | 8.8 | 23.1 | 8.8 | top, current |  |
| 4 | Astral Veil (278539) | 1.0 |  |  |  | 1.0 | 16.9 | 1.0 | top |  |
| 5 | Phantom Commander Cloak (278259) | 16.5 |  |  |  | 16.5 | 13.4 | 16.5 | top |  |
| 6 | Omenfur Pelt (278962) | 11.1 |  |  |  | 11.1 | 16.0 | 11.1 | top |  |
| 7 | Arcanoweave Cloak (272411) | 0.9 |  |  |  | 0.9 | 15.4 | 0.9 | top |  |
| 8 | Cape of the Black Baron (13340) | 15.3 |  |  |  | 15.3 | 13.0 | 15.3 | top, guide |  |
| 9 | Decayer's Drape (278270) | 0.7 |  |  |  | 0.7 | 15.2 | 0.7 | top |  |
| 10 | Drape of the Black Thorn (278215) | 14.9 |  |  |  | 14.9 | 13.2 | 14.9 | top |  |
| 11 | Cloak of Flames (3475) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top |  |
| 12 | Stalwart Cloak (272415) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 14.0 |  |  |  | 14.0 | 12.2 | 14.0 | top |  |
| 14 | Deathguard's Cloak (20068) | 13.5 |  |  |  | 13.5 | 12.4 | 13.5 | top |  |
| 15 | Master's Cloak of the Tiger (10249, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 16 | Adventurer's Cape of the Tiger (10258, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 17 | Masterwork Cape of the Tiger (10267, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 18 | Supreme Cape of the Tiger (15437, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 19 | Blackveil Cape (11626) | 12.5 |  |  |  | 12.5 | 10.5 | 12.5 | top, guide |  |
| 20 | Windserpent Scaled Cloak (284866) | 6.2 |  |  |  | 6.2 | 12.2 | 6.2 | top |  |
| 21 | Councillor's Cloak of the Tiger (10098, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 24 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 27 | Elegant Cloak of the Tiger (10212, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 29 | Engraved Cape of the Tiger (10231, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 30 | Celestial Cape of the Tiger (14313, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 32 | Eternal Cloak of the Tiger (14331, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 33 | Grand Cloak of the Tiger (15190, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 35 | Impenetrable Cloak of the Tiger (15661, suffix 693) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top |  |
| 38 | Shroud of Domination (22337) | 11.3 |  |  |  | 11.3 | 10.8 | 11.3 | top, guide |  |
| 41 | Fel Cape (279269) | 10.6 |  |  |  | 10.6 | 9.1 | 10.6 | guide |  |
| 50 | Pale Moon Cloak (18734) | 6.0 |  |  |  | 6.0 | 10.2 | 6.0 | guide |  |
| 57 | Horseman's Unyielding Shroud (284100) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | unvalued: set not in the sim |  |

## chest (46 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Glory (280902) | 41.3 |  |  | 4.1 | 45.4 | 65.0 | 45.4 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 2 | Scarletfang Vest (278935) | 21.0 |  |  |  | 21.0 | 45.7 | 21.0 | top |  |
| 3 | Timbermaw Tunic (252484) | 43.5 |  |  |  | 43.5 | 38.7 | 43.5 | top, current | yes |
| 4 | Warplate of Burden (278452) | 42.7 |  |  |  | 42.7 | 37.7 | 42.7 | top |  |
| 5 | Dawn Armor (252483) | 33.4 |  |  |  | 33.4 | 41.5 | 33.5 | top, guide |  |
| 6 | Breastplate of Bloodthirst (12757) | 29.2 |  |  |  | 29.2 | 39.4 | 29.2 | top |  |
| 7 | Breastplate of Heroism (226862) | 22.1 |  |  | 3.3 | 25.4 | 37.7 | 25.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 36.8 |  |  |  | 36.8 | 32.3 | 36.8 | top |  |
| 9 | Savage Gladiator Chain (11726) | 35.0 |  |  |  | 35.0 | 30.5 | 35.1 | top, guide: set not in the sim |  |
| 10 | Dynastic Breastplate (279486) | 31.8 |  |  |  | 31.8 | 28.9 | 31.8 | top |  |
| 11 | Furbolg Rib Protector (280084) | 12.6 |  |  |  | 12.6 | 31.7 | 12.6 | top |  |
| 12 | Chain of the Dark Elder (278314) | 30.3 |  |  |  | 30.3 | 26.9 | 30.3 | top |  |
| 13 | Chestguard of Glory (280908) | 17.1 |  |  |  | 17.1 | 30.2 | 17.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Onyxia Scale Breastplate (15141) | 29.7 |  |  |  | 29.7 | 25.8 | 29.7 | top |  |
| 15 | Tombstone Breastplate (13944) | 29.1 |  |  |  | 29.1 | 25.8 | 29.1 | top, guide |  |
| 16 | Tunic of the Restless (278449) | 18.6 |  |  |  | 18.6 | 29.1 | 18.6 | top |  |
| 17 | Ogre Forged Hauberk (18530) | 28.1 |  |  |  | 28.1 | 23.7 | 28.1 | top |  |
| 18 | Robes of Dark Summons (280057) | 1.2 |  |  |  | 1.2 | 27.4 | 1.3 | top |  |
| 19 | Shadowcraft Tunic (16721) | 16.1 |  |  | 3.1 | 19.2 | 27.3 | 19.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cuirass of the Broken Oath (278275) | 26.5 |  |  |  | 26.5 | 21.5 | 26.5 | top |  |
| 21 | Wildfang Chainmail (278544) | 14.3 |  |  |  | 14.3 | 25.8 | 14.3 | top |  |
| 22 | Burnished Pridescales (280073) | 10.8 |  |  |  | 10.8 | 25.0 | 10.8 | top, guide |  |
| 23 | Grovekeeper Leathers (280994) | 24.8 |  |  |  | 24.8 | 21.6 | 24.8 | top, unvalued: set not in the sim |  |
| 24 | Convergence Plate (278500) | 24.6 |  |  |  | 24.6 | 22.3 | 24.6 | top |  |
| 29 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 30 | Masterwork Breastplate of the Tiger (10266, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 31 | Hyperion Armor of the Tiger (10384, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 32 | Exalted Harness of the Tiger (14975, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 42 | Defias Enforcer's Chest (287020) | 22.7 |  |  |  | 22.7 | 19.4 | 22.7 | unvalued: set not in the sim |  |
| 44 | Stormshroud Armor (15056) | 21.2 |  |  | 1.4 | 22.6 | 19.6 | 22.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 45 | Chestguard of Heroism (226872) | 19.3 |  |  | 3.3 | 22.6 | 20.5 | 22.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 47 | Black Dragonscale Breastplate (15050) | 15.3 |  |  | 7.0 | 22.3 | 21.7 | 22.3 | set partner |  |
| 56 | Beaststalker's Tunic (16674) | 18.1 |  |  | 3.1 | 21.2 | 18.2 | 21.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Breastplate of Valor (16730) | 16.1 |  |  | 3.3 | 19.3 | 17.6 | 19.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Grovekeeper Vest (281000) | 1.0 |  |  |  | 1.0 | 18.4 | 1.0 | unvalued: set not in the sim |  |
| 83 | Grovekeeper Armor (280988) | 18.0 |  |  |  | 18.0 | 16.1 | 18.0 | unvalued: set not in the sim |  |
| 94 | Imperial Plate Chest (12422) | 11.9 |  |  | 4.1 | 16.1 | 15.6 | 16.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 105 | Lightforge Breastplate (16726) | 13.9 |  |  | 0.2 | 14.1 | 13.1 | 14.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Bloodmail Hauberk (14611) | 7.3 |  |  | 5.5 | 12.8 | 12.5 | 12.8 | set partner |  |
| 151 | Wildheart Vest (16706) | 0.2 |  |  | 3.3 | 3.5 | 3.4 | 3.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Vest of Elements (16666) | 1.0 |  |  | 0.2 | 1.3 | 1.2 | 1.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Robes (16688) | 0.5 |  |  | 0.2 | 0.7 | 0.7 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Devout Robe (16690) | 0.3 |  |  | 0.2 | 0.5 | 0.5 | 0.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Dreadmist Robe (16700) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 260 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 290 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (41 of 1537 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 10.8 |  |  |  | 10.8 | 23.9 | 10.8 | top, guide |  |
| 2 | Astral Bindings (278300) | 21.7 |  |  |  | 21.7 | 18.8 | 21.7 | top |  |
| 3 | Spike Crested Bracers (280061) | 6.3 |  |  |  | 6.3 | 19.2 | 6.3 | top, guide |  |
| 4 | Bearclaw Bracers (278322) | 19.2 |  |  |  | 19.2 | 17.4 | 19.2 | top | yes |
| 5 | Forest Stalker's Bracers (19587) | 18.9 |  |  |  | 18.9 | 16.0 | 18.9 | top |  |
| 6 | Slashclaw Bracers (13211) | 4.5 |  |  |  | 4.5 | 18.1 | 4.5 | top |  |
| 7 | Blackmist Armguards (12966) | 3.5 |  |  |  | 3.5 | 18.0 | 3.5 | top, guide |  |
| 8 | Gargantuan Wristguards (280010) | 6.3 |  |  |  | 6.3 | 17.7 | 6.3 | top, guide |  |
| 9 | Berserker Bracers (19578) | 17.5 |  |  |  | 17.5 | 15.9 | 17.5 | top, current |  |
| 10 | Forest Stalker's Bracers (19589) | 16.4 |  |  |  | 16.4 | 13.8 | 16.4 | top |  |
| 11 | Black Court Bindings (279047) | 1.5 |  |  |  | 1.5 | 16.0 | 1.5 | top |  |
| 12 | Berserker Bracers (19580) | 15.5 |  |  |  | 15.5 | 14.2 | 15.5 | top |  |
| 13 | Dreamsap Wristguards (278542) | 0.7 |  |  |  | 0.7 | 15.2 | 0.7 | top |  |
| 14 | Vambraces of the Sadist (13400) | 15.2 |  |  |  | 15.2 | 13.6 | 15.2 | top, guide |  |
| 15 | Bracers of Natural Order (278458) | 14.8 |  |  |  | 14.8 | 13.4 | 14.8 | top |  |
| 16 | Time-Forgotten Bindings (287041) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top |  |
| 17 | Bands of the Abyss (278435) | 14.7 |  |  |  | 14.7 | 12.3 | 14.7 | top |  |
| 18 | Bracers of Royal Authority (278549) | 14.6 |  |  |  | 14.6 | 14.0 | 14.6 | top |  |
| 19 | Dream Prison Shackles (278507) | 1.0 |  |  |  | 1.0 | 14.1 | 1.0 | top |  |
| 20 | Bracers of Heroism (226863) | 10.3 |  |  | 3.3 | 13.7 | 12.7 | 13.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Bracers of the Eclipse (18375) | 13.5 |  |  |  | 13.5 | 11.8 | 13.5 | top, guide |  |
| 22 | Mighty Armsplints of the Tiger (10147, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 23 | Mercurial Bracers of the Tiger (10156, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 24 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 25 | Masterwork Bracers of the Tiger (10265, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 26 | Emberplate Armguards of the Tiger (11767, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 27 | Supreme Bracers of the Tiger (15436, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 28 | Triumphant Bracers of the Tiger (15679, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 29 | Warpwood Bracers (270124) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 30 | Beaststalker's Bindings (16681) | 9.2 |  |  | 3.1 | 12.2 | 10.2 | 12.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Shadowcraft Bracers (16710) | 9.2 |  |  | 3.1 | 12.2 | 10.2 | 12.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Gordok Bracers of Power (18533) | 11.3 |  |  |  | 11.3 | 10.8 | 11.3 | guide |  |
| 59 | Wristguards of Heroism (226865) | 7.1 |  |  | 3.3 | 10.5 | 9.8 | 10.5 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 69 | Imperial Plate Bracers (12425) | 6.0 |  |  | 4.1 | 10.1 | 9.9 | 10.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Bracers of Valor (16735) | 6.5 |  |  | 3.3 | 9.7 | 9.2 | 9.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Lightforge Bracers (16722) | 8.4 |  |  | 0.2 | 8.6 | 7.7 | 8.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Wildheart Bracers (16714) | 3.4 |  |  | 3.3 | 6.7 | 6.6 | 6.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bindings of Elements (16671) | 0.3 |  |  | 0.2 | 0.5 | 4.9 | 0.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Bracers (16703) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Bracers (16697) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Bindings (16683) | 0.1 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 1904 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gauntlets of Glory (280899) | 39.3 |  |  | 4.1 | 43.4 | 37.8 | 43.4 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 2 | Gauntlets of Glory (273945) | 36.3 |  |  |  | 36.3 | 31.1 | 36.3 | top |  |
| 3 | Grips of Fading Life (278239) | 33.1 |  |  |  | 33.1 | 30.2 | 33.1 | top |  |
| 4 | Great-Horn Gauntlets (278537) | 14.1 |  |  |  | 14.1 | 28.2 | 14.1 | top |  |
| 5 | Grovekeeper Gauntlets (280991) | 27.9 |  |  |  | 27.9 | 24.6 | 27.9 | top, unvalued: set not in the sim |  |
| 6 | Longwatch Handguards (278205) | 27.1 |  |  |  | 27.1 | 21.9 | 27.1 | top |  |
| 7 | Voone's Vice Grips (13963) | 5.8 |  |  |  | 5.8 | 26.5 | 5.9 | top, guide |  |
| 8 | Gloves of Bitter Service (278464) | 12.2 |  |  |  | 12.2 | 26.3 | 12.2 | top |  |
| 9 | Gauntlets of Heroism (226861) | 22.5 |  |  | 3.3 | 25.8 | 23.9 | 25.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Starbreaker Gauntlets (278496) | 25.8 |  |  |  | 25.8 | 23.7 | 25.8 | top |  |
| 11 | Stormshroud Gloves (21278) | 10.8 |  |  | 1.4 | 12.2 | 25.3 | 12.3 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 12 | Raider Gauntlets (272095) | 24.6 |  |  |  | 24.6 | 22.4 | 24.6 | top, current |  |
| 13 | Raider Gloves (272099) | 23.8 |  |  |  | 23.8 | 19.9 | 23.8 | top |  |
| 14 | Bloodmail Gauntlets (14615) | 17.9 |  |  | 5.5 | 23.4 | 21.6 | 23.4 | top |  |
| 15 | Timbermaw Brawlers (19049) | 22.5 |  |  |  | 22.5 | 20.0 | 22.5 | top, guide |  |
| 16 | Gauntlets of Accuracy (18349) | 9.4 |  |  |  | 9.4 | 21.9 | 9.4 | top, guide |  |
| 17 | Death Grips (18722) | 14.7 |  |  |  | 14.7 | 21.4 | 14.7 | top, guide |  |
| 18 | Raider Gauntlets (272096) | 21.4 |  |  |  | 21.4 | 19.4 | 21.4 | top |  |
| 19 | Huntmaster's Gauntlets (278277) | 21.2 |  |  |  | 21.2 | 19.2 | 21.2 | top |  |
| 20 | Raider Gloves (272100) | 20.7 |  |  |  | 20.7 | 17.3 | 20.7 | top |  |
| 21 | Godhunter Grips (278390) | 19.8 |  |  |  | 19.8 | 17.5 | 19.8 | top |  |
| 22 | Edgemaster's Handguards (14551) | 17.3 |  | 2.3 |  | 19.6 | 16.7 | 19.6 | top |  |
| 23 | Devilsaur Gauntlets (15063) | 19.2 |  |  | 0.2 | 19.4 | 17.6 | 19.4 | top, guide |  |
| 24 | Storm Gauntlets (12632) | 0.9 | 3.8 |  |  | 4.8 | 19.3 | 4.8 | top |  |
| 25 | Vice Grips of the Tiger (9640, suffix 701) | 19.0 |  |  |  | 19.0 | 17.0 | 19.0 | top |  |
| 26 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 18.5 |  |  |  | 18.5 | 16.2 | 18.5 | top |  |
| 27 | Reiver Claws (13162) | 17.9 |  |  |  | 17.9 | 16.1 | 17.9 | top |  |
| 28 | Shadowcraft Gloves (16712) | 14.5 |  |  | 3.1 | 17.6 | 15.5 | 17.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Gauntlets of Valor (16737) | 13.1 |  |  | 3.3 | 16.4 | 15.5 | 16.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Wraps (16705) | 0.2 |  |  | 0.2 | 0.5 | 15.0 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Handguards of Glory (280905) | 14.9 |  |  |  | 14.9 | 13.5 | 14.9 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 76 | Heavy Thorium Gauntlets (279264) | 13.9 |  |  |  | 13.9 | 13.4 | 13.9 | guide |  |
| 77 | Gauntlets of Elements (16672) | 0.4 |  |  | 0.2 | 0.7 | 13.8 | 0.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Imperial Plate Gauntlets (250589) | 8.0 |  |  | 4.1 | 12.1 | 11.8 | 12.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Beaststalker's Gloves (16676) | 8.6 |  |  | 3.1 | 11.6 | 9.7 | 11.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Handguards of Heroism (226870) | 7.3 |  |  | 3.3 | 10.6 | 10.3 | 10.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 115 | Lightforge Gauntlets (16724) | 9.3 |  |  | 0.2 | 9.5 | 9.1 | 9.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Savage Gladiator Grips (11730) | 8.8 |  |  |  | 8.8 | 7.5 | 8.8 | unvalued: set not in the sim |  |
| 163 | Wildheart Gloves (16717) | 0.2 |  |  | 3.3 | 3.5 | 3.4 | 3.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Grovekeeper Grips (281003) | 0.9 |  |  |  | 0.9 | 0.8 | 0.9 | unvalued: set not in the sim |  |
| 185 | Magister's Gloves (16684) | 0.3 |  |  | 0.2 | 0.5 | 0.5 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Devout Gloves (16692) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (36 of 1776 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 32.8 |  |  |  | 32.8 | 28.0 | 32.8 | top | yes |
| 2 | Shattering Star Girdle (278303) | 21.3 |  |  |  | 21.3 | 26.7 | 21.3 | top |  |
| 3 | Moonsplitter Cord (278308) | 25.6 |  |  |  | 25.6 | 20.9 | 25.7 | top |  |
| 4 | Girdle of the Drowned (278424) | 11.4 |  |  |  | 11.4 | 25.5 | 11.4 | top |  |
| 5 | Defiler's Plate Girdle (20204) | 21.8 |  |  | 3.6 | 25.5 | 23.6 | 25.5 | top |  |
| 6 | Warbelt of the Wildlord (279497) | 24.9 |  |  |  | 24.9 | 22.6 | 24.9 | top |  |
| 7 | Marksman's Girdle (22232) | 13.1 |  |  |  | 13.1 | 24.8 | 13.1 | top |  |
| 8 | Defiler's Chain Girdle (20150) | 21.0 |  |  | 3.6 | 24.7 | 22.8 | 24.7 | top |  |
| 9 | Defiler's Leather Girdle (20190) | 21.0 |  |  | 3.6 | 24.7 | 22.8 | 24.7 | top |  |
| 10 | Valiant's Waistguard (272403) | 24.0 |  |  |  | 24.0 | 20.3 | 24.0 | top, current |  |
| 11 | Brigam Girdle (13142) | 9.5 |  |  |  | 9.5 | 23.7 | 9.5 | top, guide |  |
| 12 | Might of the Timbermaw (19044) | 22.5 |  |  |  | 22.5 | 20.0 | 22.5 | top, guide |  |
| 13 | Wildkeeper's Cord (278204) | 0.3 |  |  |  | 0.3 | 22.2 | 0.4 | top |  |
| 14 | Bloodmail Belt (14614) | 15.3 |  |  | 5.5 | 20.8 | 18.8 | 20.8 | top |  |
| 15 | Defiler's Lamellar Girdle (20177) | 20.5 |  |  |  | 20.5 | 18.6 | 20.5 | top |  |
| 16 | Omokk's Girth Restrainer (13959) | 19.9 |  |  |  | 19.9 | 18.0 | 19.9 | top, guide |  |
| 17 | Belt of Faded Steps (278416) | 19.9 |  |  |  | 19.9 | 18.0 | 19.9 | top |  |
| 18 | Belt of Heroism (226864) | 16.1 |  |  | 3.3 | 19.4 | 17.6 | 19.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 19 | Warpwood Binding (18393) | 18.5 |  |  |  | 18.5 | 15.3 | 18.5 | top |  |
| 20 | Defiler's Lamellar Girdle (20179) | 17.9 |  |  |  | 17.9 | 16.1 | 17.9 | top |  |
| 21 | Shadowcraft Belt (16713) | 14.5 |  |  | 3.1 | 17.6 | 15.5 | 17.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Adventurer's Belt of the Tiger (10259, suffix 707) | 17.2 |  |  |  | 17.2 | 15.1 | 17.2 | top |  |
| 25 | Hyperion Girdle of the Tiger (10387, suffix 707) | 17.2 |  |  |  | 17.2 | 15.1 | 17.2 | top |  |
| 26 | Foresight Girdle of the Tiger (13387, suffix 707) | 17.2 |  |  |  | 17.2 | 15.1 | 17.2 | top |  |
| 30 | Belt of Valor (16736) | 13.6 |  |  | 3.3 | 16.8 | 15.5 | 16.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Cliff Walker's Cinch (260184) | 16.2 |  |  |  | 16.2 | 14.6 | 16.2 | guide |  |
| 44 | Rootbound Girdle (278240) | 1.1 |  |  |  | 1.1 | 15.6 | 1.1 | top |  |
| 57 | Waistguard of Heroism (226866) | 11.7 |  |  | 3.3 | 15.0 | 14.0 | 15.0 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 71 | Beaststalker's Belt (16680) | 11.4 |  |  | 3.1 | 14.5 | 12.9 | 14.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Lightforge Belt (16723) | 7.0 |  |  | 0.2 | 7.2 | 14.3 | 7.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Imperial Plate Belt (12424) | 8.0 |  |  | 4.1 | 12.1 | 11.8 | 12.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 136 | Cord of Elements (16673) | 6.1 |  |  | 0.2 | 6.3 | 6.1 | 6.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Belt (16716) | 0.2 |  |  | 3.3 | 3.5 | 3.4 | 3.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Belt (16702) | 0.4 |  |  | 0.2 | 0.7 | 0.6 | 0.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Belt (16685) | 0.3 |  |  | 0.2 | 0.6 | 0.6 | 0.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Belt (16696) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2132 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 30.9 |  |  |  | 30.9 | 57.8 | 30.9 | top, current | yes |
| 2 | Legplates of Glory (280901) | 25.9 |  |  | 4.1 | 30.1 | 41.8 | 30.1 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Outrider's Plate Legguards (22651) | 29.4 |  |  |  | 29.4 | 41.7 | 29.4 | top, guide |  |
| 4 | Outrider's Chain Leggings (22673) | 32.2 |  |  |  | 32.2 | 40.6 | 32.2 | top |  |
| 5 | Greatbear Legguards (278958) | 38.4 |  |  |  | 38.4 | 33.1 | 38.4 | top |  |
| 6 | Legplates of Glory (273944) | 24.0 |  |  |  | 24.0 | 34.5 | 24.0 | top |  |
| 7 | Handcrafted Mastersmith Leggings (13498) | 33.8 |  |  |  | 33.8 | 30.3 | 33.8 | top, guide |  |
| 8 | Undertow Legplates (278932) | 33.8 |  |  |  | 33.8 | 30.8 | 33.8 | top |  |
| 9 | Cloudkeeper Legplates (14554) | 25.5 | 6.5 |  |  | 32.0 | 28.8 | 32.0 | top |  |
| 10 | Blademaster Leggings (12963) | 18.2 |  |  |  | 18.2 | 31.0 | 18.2 | top, guide |  |
| 11 | Warbear Woolies (15065) | 29.6 |  |  |  | 29.6 | 26.4 | 29.6 | top |  |
| 12 | Leggings of Borrowed Flesh (278436) | 29.5 |  |  |  | 29.5 | 23.8 | 29.6 | top |  |
| 13 | Plaguehound Leggings (18736) | 18.6 |  |  |  | 18.6 | 29.1 | 18.6 | top, guide |  |
| 14 | Legplates of Heroism (226859) | 25.2 |  |  | 3.3 | 28.5 | 26.2 | 28.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Legguards of Bitter Cold (278611) | 27.8 |  |  |  | 27.8 | 25.6 | 27.8 | top |  |
| 16 | Outrider's Leather Pants (22740) | 27.7 |  |  |  | 27.7 | 22.4 | 27.7 | top |  |
| 17 | Azerothium Legplates (279265) | 26.9 |  |  |  | 26.9 | 23.8 | 26.9 | top |  |
| 18 | Dusksong Dungarees (278294) | 26.5 |  |  |  | 26.5 | 21.5 | 26.5 | top |  |
| 19 | Legplates of Valor (16732) | 22.0 |  |  | 3.3 | 25.2 | 23.1 | 25.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Leggings of the White Summit (278319) | 25.2 |  |  |  | 25.2 | 23.1 | 25.2 | top |  |
| 21 | Legguards of the Chromatic Defier (12903) | 24.9 |  |  |  | 24.9 | 20.5 | 24.9 | top |  |
| 22 | Devilsaur Leggings (15062) | 24.7 |  |  | 0.2 | 24.9 | 22.9 | 24.9 | top, guide |  |
| 23 | Defias Enforcer's Legguards (276746) | 12.5 |  |  |  | 12.5 | 24.3 | 12.5 | top, unvalued: set not in the sim |  |
| 26 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 24.2 |  |  |  | 24.2 | 21.1 | 24.2 | top |  |
| 32 | Black Dragonscale Leggings (15052) | 16.6 |  |  | 7.0 | 23.6 | 22.9 | 23.6 | top |  |
| 33 | Grovekeeper Leggings (280989) | 23.0 |  |  |  | 23.0 | 20.3 | 23.0 | unvalued: set not in the sim |  |
| 34 | Beaststalker's Pants (16678) | 19.9 |  |  | 3.1 | 22.9 | 19.3 | 23.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Bloodmail Legguards (14612) | 17.3 |  |  | 5.5 | 22.8 | 20.8 | 22.8 | set partner |  |
| 42 | Stormshroud Pants (15057) | 21.2 |  |  | 1.4 | 22.6 | 19.6 | 22.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 45 | Grovekeeper Kilt (280995) | 22.4 |  |  |  | 22.4 | 19.9 | 22.4 | unvalued: set not in the sim |  |
| 75 | Lightforge Legplates (16728) | 18.8 |  |  | 0.2 | 19.0 | 17.2 | 19.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Savage Gladiator Leggings (11728) | 19.0 |  |  |  | 19.0 | 16.2 | 19.0 | unvalued: set not in the sim |  |
| 78 | Shadowcraft Pants (16709) | 15.3 |  |  | 3.1 | 18.4 | 15.0 | 18.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Imperial Plate Leggings (12429) | 11.9 |  |  | 4.1 | 16.1 | 15.6 | 16.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 101 | Legguards of Heroism (226868) | 10.6 |  |  | 3.3 | 13.9 | 13.5 | 13.9 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 102 | Magister's Leggings (16687) | 0.5 |  |  | 0.2 | 0.7 | 13.8 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Legguards of Glory (280907) | 13.3 |  |  |  | 13.3 | 12.7 | 13.3 | unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 119 | Wildheart Kilt (16719) | 8.3 |  |  | 3.3 | 11.6 | 11.2 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Krol'dok Warplate Legplates (287013) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | unvalued: set not in the sim |  |
| 170 | Kilt of Elements (16668) | 0.7 |  |  | 0.2 | 0.9 | 0.9 | 0.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Grovekeeper Trousers (281001) | 0.9 |  |  |  | 0.9 | 0.8 | 0.9 | unvalued: set not in the sim |  |
| 187 | Dreadmist Leggings (16699) | 0.5 |  |  | 0.2 | 0.7 | 0.7 | 0.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Skirt (16694) | 0.3 |  |  | 0.2 | 0.5 | 0.5 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1780 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 13.5 |  |  | 3.3 | 16.8 | 30.9 | 16.8 | top, current: Battlegear of Heroism: 3 piece bonus not modelled | yes |
| 2 | Greaves of Glory (280900) | 25.8 |  |  | 4.1 | 30.0 | 27.9 | 30.0 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Bloodmail Boots (14616) | 11.1 |  |  | 5.5 | 16.6 | 29.8 | 16.6 | top |  |
| 4 | Earthshaker Sabatons (278961) | 29.2 |  |  |  | 29.2 | 25.8 | 29.2 | top |  |
| 5 | Furbolg Berserker's Boots (287033) | 29.2 |  |  |  | 29.2 | 25.8 | 29.2 | top, guide |  |
| 6 | Summitrider Footpads (278274) | 0.4 |  |  |  | 0.4 | 26.7 | 0.4 | top |  |
| 7 | Pulsewalker Boots (278919) | 25.3 |  |  |  | 25.3 | 20.5 | 25.3 | top |  |
| 8 | Stillwater Striders (278930) | 25.3 |  |  |  | 25.3 | 20.5 | 25.3 | top |  |
| 9 | Boots of Emerald Lightning (278444) | 13.1 |  |  |  | 13.1 | 24.8 | 13.1 | top |  |
| 10 | Greaves of Glory (273947) | 24.5 |  |  |  | 24.5 | 22.5 | 24.5 | top |  |
| 11 | Windreaver Greaves (13967) | 12.5 |  |  |  | 12.5 | 24.3 | 12.5 | top, guide |  |
| 12 | Sabatons of Glory (280906) | 23.1 |  |  |  | 23.1 | 20.4 | 23.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled, 4 piece bonus not modelled |  |
| 13 | Grovewalker Treads (278211) | 22.2 |  |  |  | 22.2 | 19.1 | 22.2 | top |  |
| 14 | Grovekeeper Treads (280990) | 10.8 |  |  |  | 10.8 | 22.0 | 10.8 | top, unvalued: set not in the sim |  |
| 15 | Foreststalker Treads (278480) | 21.6 |  |  |  | 21.6 | 17.7 | 21.6 | top |  |
| 16 | Sabatons of Heroism (226871) | 8.1 |  |  | 3.3 | 11.4 | 21.3 | 11.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 17 | Sabatons of Glory (273951) | 20.7 |  |  |  | 20.7 | 18.3 | 20.7 | top |  |
| 18 | Defiler's Plate Greaves (20208) | 16.6 |  |  | 3.6 | 20.3 | 18.3 | 20.3 | top |  |
| 19 | Grovekeeper Sandals (280996) | 20.2 |  |  |  | 20.2 | 17.2 | 20.2 | top, unvalued: set not in the sim |  |
| 20 | Rootbreaker Boots (278214) | 19.9 |  |  |  | 19.9 | 17.6 | 19.9 | top |  |
| 21 | Drudge Boots (21532) | 19.0 |  |  |  | 19.0 | 16.4 | 19.0 | top |  |
| 22 | Masterwork Boots of the Tiger (10270, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 23 | Supreme Shoes of the Tiger (15435, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 24 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 17.8 |  |  |  | 17.8 | 15.6 | 17.8 | top |  |
| 25 | Shriekstep Slippers (278463) | 0.3 |  |  |  | 0.3 | 17.8 | 0.3 | top |  |
| 26 | Dunestalker's Boots (20715) | 17.6 |  |  |  | 17.6 | 14.8 | 17.6 | top |  |
| 27 | Shadowcraft Boots (16711) | 12.9 |  |  | 3.1 | 16.0 | 17.5 | 16.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Apprentice's Protective Treads (280078) | 17.3 |  |  |  | 17.3 | 14.3 | 17.3 | top |  |
| 30 | Battlechaser's Greaves (12555) | 17.2 |  |  |  | 17.2 | 15.1 | 17.2 | top, guide |  |
| 46 | Beaststalker's Boots (16675) | 12.8 |  |  | 3.1 | 15.9 | 13.1 | 15.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Defiler's Leather Boots (20186) | 12.2 |  |  | 3.6 | 15.9 | 14.1 | 15.9 | set partner |  |
| 48 | Grovekeeper Stompers (281002) | 0.8 |  |  |  | 0.8 | 15.3 | 0.8 | unvalued: set not in the sim |  |
| 55 | Greaves of Withering Despair (22240) | 0.7 |  |  |  | 0.7 | 15.2 | 0.7 | guide |  |
| 56 | Savage Gladiator Greaves (11731) | 15.1 |  |  |  | 15.1 | 12.9 | 15.1 | unvalued: set not in the sim |  |
| 57 | Lavawalker Greaves (13527) | 8.1 |  |  |  | 8.1 | 15.0 | 8.1 | guide |  |
| 81 | Defiler's Chain Greaves (20154) | 9.2 |  |  | 3.6 | 12.8 | 10.8 | 12.8 | set partner |  |
| 83 | Imperial Plate Boots (12426) | 8.6 |  |  | 4.1 | 12.8 | 12.4 | 12.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 86 | Boots of Valor (16734) | 9.0 |  |  | 3.3 | 12.3 | 11.4 | 12.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Prowlers (287021) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | unvalued: set not in the sim |  |
| 132 | Lightforge Boots (16725) | 7.3 |  |  | 0.2 | 7.5 | 7.2 | 7.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Boots of Elements (16670) | 6.1 |  |  | 0.2 | 6.3 | 5.0 | 6.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Wildheart Boots (16715) | 0.2 |  |  | 3.3 | 3.5 | 3.4 | 3.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Boots (16682) | 0.4 |  |  | 0.2 | 0.6 | 0.6 | 0.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Dreadmist Sandals (16704) | 0.4 |  |  | 0.2 | 0.6 | 0.6 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Devout Sandals (16691) | 0.2 |  |  | 0.2 | 0.4 | 0.4 | 0.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Stormcloth Boots (10039) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: set not in the sim |  |

## finger (36 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 32.7 |  |  |  | 32.7 | 28.7 | 32.7 | top, unvalued: set not in the sim | yes |
| 2 | Ring of Violet Diamonds (278921) | 28.6 |  |  |  | 28.6 | 25.3 | 28.6 | top |  |
| 3 | Gloomrunner's Ring (278426) | 8.3 |  |  |  | 8.3 | 28.4 | 8.3 | top |  |
| 4 | Don Julio's Band (19325) | 15.1 |  |  |  | 15.1 | 28.0 | 15.1 | top, current | yes |
| 5 | Warden's Signet of Ferocity (275981) | 10.7 |  |  |  | 10.7 | 24.8 | 10.7 | top, guide |  |
| 6 | Watcher's Signet of Ferocity (275976) | 9.4 |  |  |  | 9.4 | 23.7 | 9.4 | top |  |
| 7 | Tracker's Signet of Ferocity (275972) | 7.6 |  |  |  | 7.6 | 21.9 | 7.6 | top |  |
| 8 | Loop of Lingering Echoes (278433) | 21.6 |  |  |  | 21.6 | 19.7 | 21.6 | top |  |
| 9 | Cutthroat's Signet (272408) | 8.8 |  |  |  | 8.8 | 21.5 | 8.8 | top, guide |  |
| 10 | Blackstone Ring (17713) | 6.4 |  |  |  | 6.4 | 20.7 | 6.4 | top, guide |  |
| 11 | Initiate's Signet of Ferocity (275968) | 6.4 |  |  |  | 6.4 | 20.7 | 6.4 | top |  |
| 12 | Ring of Last Light (278311) | 20.5 |  |  |  | 20.5 | 18.6 | 20.5 | top |  |
| 13 | Tarnished Elven Ring (18500) | 6.3 |  |  |  | 6.3 | 19.6 | 6.4 | top |  |
| 14 | Band of the Bound Wyrm (278395) | 0.8 |  |  |  | 0.8 | 18.3 | 0.8 | top |  |
| 15 | Initiate's Signet of Vigilance (275971) | 17.3 |  |  |  | 17.3 | 14.4 | 17.3 | top |  |
| 16 | Tracker's Signet of Vigilance (275975) | 17.3 |  |  |  | 17.3 | 14.4 | 17.3 | top |  |
| 17 | Watcher's Signet of Vigilance (275980) | 17.3 |  |  |  | 17.3 | 14.4 | 17.3 | top |  |
| 18 | Warden's Signet of Vigilance (275984) | 17.3 |  |  |  | 17.3 | 14.4 | 17.3 | top |  |
| 19 | Signet of the Soulless Rider (284102) | 9.4 |  |  |  | 9.4 | 16.3 | 9.4 | top, unvalued: set not in the sim |  |
| 20 | Venomvessel Ring (280015) | 0.3 |  |  |  | 0.3 | 16.3 | 0.3 | top, guide |  |
| 21 | Rune Band of Wizardry (22339) | 0.7 |  |  |  | 0.7 | 15.3 | 0.7 | top, guide |  |
| 22 | Channeler's Ring (272406) | 0.6 |  |  |  | 0.6 | 15.1 | 0.6 | top |  |
| 23 | Ring of Demonic Guile (18314) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top, guide |  |
| 24 | Legionnaire's Band (19510) | 14.7 |  |  |  | 14.7 | 12.9 | 14.7 | top |  |
| 25 | Engraved Band (260219) | 14.6 |  |  |  | 14.6 | 13.5 | 14.6 | top, current |  |
| 26 | Painweaver Band (13098) | 14.3 |  |  |  | 14.3 | 12.6 | 14.3 | top, guide |  |
| 27 | Opal Ring of the Tiger (11980, suffix 699) | 14.0 |  |  |  | 14.0 | 12.2 | 14.0 | top |  |
| 28 | Prismatic Band of the Tiger (12017, suffix 698) | 13.4 |  |  |  | 13.4 | 11.8 | 13.4 | top |  |
| 29 | Peridot Circle of the Tiger (11979, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 30 | Vermilion Band of the Tiger (11992, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 31 | Granite Ring of the Tiger (12005, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 32 | Jungle Ring of the Tiger (12016, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top |  |
| 33 | Queen Guard's Royal Seal (284282) | 12.2 |  |  |  | 12.2 | 10.8 | 12.2 | top |  |
| 34 | Drakeclaw Band of the Tiger (10795, suffix 695) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 64 | Band of the Ogre King (18522) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | guide |  |
| 132 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 10.6 | 13.2 |  |  | 23.8 | 22.3 | 23.8 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 19.0 | 2.5 |  |  | 21.5 | 18.3 | 21.5 | top, guide |  |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 4 | Hand of Justice (11815) | 3.7 | 15.1 |  |  | 18.7 | 18.6 | 18.7 | top, guide |  |
| 5 | Prism of Duality (278304) | 0.3 |  |  |  | 0.3 | 17.8 | 0.3 | top |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 17.2 |  |  | 17.2 | 17.2 | 17.2 | top |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 8 | Smolderweb's Eye (13213) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top, guide |  |
| 9 | Rune of the Guard Captain (19120) | 4.5 |  |  |  | 4.5 | 14.5 | 4.5 | top, guide |  |
| 10 | Barov Peasant Caller (14022) | 0.0 | 11.5 |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 11 | Behemoth Bones (280065) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 12 | Counterattack Lodestone (18537) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top, guide |  |
| 13 | The Hanging Thread (278939) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top |  |
| 14 | Cannonball Runner (13382) | 0.1 |  |  |  | 0.1 | 7.4 | 0.1 | top, guide: unmodelled use |  |
| 15 | Lucky Shovelnose Tuft (280060) | 7.3 |  |  |  | 7.3 | 7.0 | 7.3 | top, guide |  |
| 16 | Flamebreak Talisman (280071) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 17 | Vigilance Charm (18370) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | top, guide |  |
| 18 | Jewel of the Guard Captain (270225) | 5.6 |  |  |  | 5.6 | 4.8 | 5.6 | top |  |
| 19 | Thaelemaches' Talisman (276337) | 5.5 |  |  |  | 5.5 | 5.3 | 5.5 | top, guide |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 21 | Scalding Flamehoof (280074) | 5.1 |  |  |  | 5.1 | 4.4 | 5.1 | top, guide |  |
| 22 | Winds of Tanaris (286556) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (66 of 1647 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destiny (647) | 6.6 | 74.4 |  |  | 81.0 | 80.7 | 81.0 | top, top two-hand, current | yes |
| 2 | Strataspike (278614) | 25.3 |  | 28.2 |  | 53.5 | 48.7 | 53.5 | top, top two-hand |  |
| 3 | Arcanite Champion (12790) | 0.0 | 64.5 | -11.8 |  | 52.7 | 52.7 | 52.7 | top, top two-hand |  |
| 4 | Blackblade of Shahram (12592) | 0.0 | 28.6 | 16.2 |  | 44.7 | 44.7 | 44.7 | top, top two-hand, guide |  |
| 5 | The Blackrock Slicer (13285) | 0.0 | 32.0 | 9.0 |  | 41.0 | 41.0 | 41.0 | top, top two-hand |  |
| 6 | Abysswalker Greathammer (280206) | 17.2 |  | 21.0 |  | 38.2 | 37.5 | 38.2 | top, top two-hand |  |
| 7 | Blackmaw Chopper (278669) | 19.3 |  | 0.5 |  | 19.8 | 36.0 | 19.8 | top, top two-hand |  |
| 8 | Wyr'raendor, the Rotcleaver (278217) | 17.9 |  | 17.1 |  | 35.0 | 34.3 | 35.0 | top, top two-hand |  |
| 9 | Brain Hacker (1263) | 10.6 | 21.0 | 2.8 |  | 34.3 | 32.8 | 34.3 | top, top two-hand |  |
| 10 | The Unstoppable Force (19323) | 33.1 |  | 0.0 |  | 33.1 | 29.7 | 33.1 | top, top two-hand, guide: unmodelled chance on hit |  |
| 11 | Blackhand Doomsaw (12583) | 0.0 | 35.9 | -4.8 |  | 31.1 | 31.1 | 31.1 | top, top two-hand |  |
| 12 | Arcanite Reaper (12784) | 19.0 |  | 10.7 |  | 29.7 | 28.9 | 29.7 | top |  |
| 13 | Flameslash Crescent (280056) | 23.5 |  | -13.8 |  | 9.7 | 29.6 | 9.7 | top |  |
| 14 | Demonshear (13348) | 0.0 | 18.2 | 10.5 |  | 28.7 | 28.7 | 28.7 | top |  |
| 15 | Warblade of Caer Darrow (13982) | 0.0 | 46.6 | -20.4 |  | 26.2 | 26.2 | 26.2 | top |  |
| 16 | Tuskblade Halberd (280059) | 43.1 |  | -17.3 |  | 25.8 | 18.1 | 25.8 | top |  |
| 17 | Runeblade of Baron Rivendare (13505) | 0.0 |  | 21.6 |  | 21.6 | 21.6 | 21.6 | top, guide |  |
| 18 | Hexcalibur (278661) | 17.9 |  | 3.3 |  | 21.2 | 20.5 | 21.2 | top |  |
| 19 | Forest Defender's Axe (279260) | 13.0 |  | 7.5 |  | 20.5 | 19.9 | 20.5 | top, guide |  |
| 20 | Ice Barbed Spear (19106) | 21.5 |  | -2.0 |  | 19.4 | 16.2 | 19.4 | top |  |
| 21 | Slavedriver's Cane (13372) | 19.2 |  | -1.3 |  | 18.0 | 17.2 | 18.0 | top |  |
| 24 | Hammer of the Titans (12796) | 9.9 |  | 2.0 |  | 12.0 | 11.6 | 12.0 | unvalued: unmodelled chance on hit |  |
| 37 | Barbarous Blade (18520) | 25.9 |  | -25.7 |  | 0.2 | -1.8 | 0.3 | guide |  |
| 42 | Malown's Slam (13393) | 0.0 |  | -4.7 |  | -4.7 | -4.7 | -4.7 | unvalued: unmodelled chance on hit |  |
| 65 | Dark Iron Pulverizer (11608) | 0.0 |  | -26.7 |  | -26.7 | -26.7 | -26.7 | unvalued: unmodelled chance on hit |  |
| 70 | Stoneslayer (9418) | 0.0 |  | -28.2 |  | -28.2 | -28.2 | -28.2 | unvalued: unmodelled chance on hit |  |
| 76 | Darkspear (12802) | 0.0 |  | -33.8 |  | -33.8 | -33.8 | -33.8 | unvalued: unmodelled chance on hit |  |
| 77 | Blight (7959) | 0.0 |  | -34.2 |  | -34.2 | -34.2 | -34.2 | unvalued: unmodelled chance on hit |  |
| 99 | Truesilver Champion (7960) | 0.0 |  | -45.4 |  | -45.4 | -45.4 | -45.4 | unvalued: unmodelled chance on hit |  |
| 105 | Princess Theradras' Scepter (17766) | 0.0 |  | -48.8 |  | -48.8 | -48.8 | -48.8 | unvalued: unmodelled chance on hit |  |
| 113 | The Judge's Gavel (12528) | 0.0 |  | -54.4 |  | -54.4 | -54.4 | -54.4 | unvalued: unmodelled chance on hit |  |
| 125 | Smoldering Claw (12243) | 0.0 |  | -68.7 |  | -68.7 | -68.7 | -68.7 | unvalued: unmodelled chance on hit |  |
| 128 | Enchanted Azsharite Felbane Staff (10698) | 12.3 |  | -84.7 |  | -72.4 | -72.9 | -72.4 | unvalued: unmodelled use |  |
| 129 | Bleakwood Hew (12769) | 7.3 |  | -80.6 |  | -73.3 | -73.6 | -73.3 | unvalued: unmodelled chance on hit |  |
| 135 | Dark Iron Sunderer (11607) | 0.0 |  | -78.1 |  | -78.1 | -78.1 | -78.1 | unvalued: unmodelled chance on hit |  |
| 140 | Sprinter's Sword (18410) | 0.0 |  | -82.3 |  | -82.3 | -82.3 | -82.3 | unvalued: unmodelled chance on hit |  |
| 141 | Spire of the Stoneshaper (12532) | 2.5 |  | -89.7 |  | -87.1 | -87.3 | -87.1 | unvalued: unmodelled use |  |
| 177 | Ironfoe (11684) | 0.0 | 61.2 | -221.8 |  | -160.5 | -160.5 | -160.5 | top one-hand |  |
| 178 | Teebu's Blazing Longsword (1728) | 0.0 | 8.7 | -169.8 |  | -161.1 | -161.1 | -161.1 | top one-hand, guide |  |
| 179 | Deathbringer (17068) | 0.0 | 7.7 | -169.8 |  | -162.1 | -162.1 | -162.1 | top one-hand |  |
| 180 | Thrash Blade (17705) | 0.0 | 48.0 | -218.5 |  | -170.6 | -170.6 | -170.6 | top one-hand |  |
| 181 | Dreadmire Hatchet (278227) | 7.3 |  | -180.9 |  | -173.7 | -173.9 | -173.7 | top one-hand |  |
| 182 | Dal'Rend's Sacred Charge (12940) | 13.2 |  | -198.4 | 7.7 | -177.5 | -179.1 | -177.5 | top one-hand |  |
| 183 | Vis'kag the Bloodletter (17075) | 0.0 | 9.7 | -189.1 |  | -179.4 | -179.4 | -179.4 | top one-hand |  |
| 184 | Ironwood Blade (279259) | 5.5 |  | -201.4 |  | -195.9 | -181.5 | -195.9 | top one-hand, guide |  |
| 185 | Sword of Zeal (6622) | 0.0 | 12.0 | -193.8 |  | -181.8 | -181.8 | -181.8 | top one-hand |  |
| 186 | Deepscar Knucklebreaker (278555) | 10.8 |  | -193.1 |  | -182.3 | -183.2 | -182.3 | top one-hand |  |
| 188 | Axe of the Deep Woods (811) | 0.0 | 14.0 | -198.3 |  | -184.2 | -184.2 | -184.2 | top one-hand |  |
| 194 | Blade of Senseless Slaughter (284101) | 9.7 |  | -203.0 |  | -193.3 | -194.1 | -193.3 | unvalued: set not in the sim |  |
| 202 | Greenhammer (279261) | 5.1 |  | -220.5 |  | -215.4 | -201.9 | -215.4 | guide |  |
| 203 | Demonfork (12621) | 0.0 |  | -202.0 |  | -202.0 | -202.0 | -202.0 | unvalued: unmodelled chance on hit |  |
| 233 | Quel'Serrar (18348) | 0.0 |  | -222.2 |  | -222.2 | -222.2 | -222.2 | guide |  |
| 255 | Serenity (12781) | 0.0 |  | -235.3 |  | -235.3 | -235.3 | -235.3 | unvalued: unmodelled chance on hit |  |
| 257 | Eskhandar's Right Claw (18203) | 0.0 | 26.2 | -266.5 | 3.7 | -236.6 | -236.6 | -236.6 | set partner |  |
| 263 | Felstriker (12590) | 0.0 | 19.4 | -259.9 |  | -240.6 | -240.6 | -240.6 | guide |  |
| 285 | Flurry Axe (871) | 0.0 | 36.6 | -283.1 |  | -246.4 | -246.4 | -246.4 | guide |  |
| 286 | Mirah's Song (15806) | 11.5 |  | -258.1 |  | -246.7 | -248.1 | -246.7 | guide |  |
| 318 | Silent Fang (13953) | 0.0 |  | -262.9 |  | -262.9 | -262.9 | -262.9 | unvalued: unmodelled chance on hit |  |
| 326 | Jang'thraze the Protector (9380) | 0.0 |  | -267.7 |  | -267.7 | -267.7 | -267.7 | unvalued: unmodelled use, chance on hit |  |
| 327 | Jang'thraze the Protector (11086) | 0.0 |  | -267.7 |  | -267.7 | -267.7 | -267.7 | unvalued: unmodelled use, chance on hit |  |
| 328 | Hurd Smasher (13198) | 0.0 |  | -268.2 |  | -268.2 | -268.2 | -268.2 | unvalued: unmodelled chance on hit |  |
| 341 | Fist of the Damned (10804) | 0.0 |  | -273.0 |  | -273.0 | -273.0 | -273.0 | unvalued: unmodelled chance on hit |  |
| 358 | Fist of Stone (17733) | 0.0 |  | -279.7 |  | -279.7 | -279.7 | -279.7 | unvalued: unmodelled chance on hit |  |
| 359 | Fist of Stone (17943) | 0.0 |  | -279.7 |  | -279.7 | -279.7 | -279.7 | unvalued: unmodelled chance on hit |  |
| 382 | Enchanted Azsharite Felbane Dagger (10697) | 5.5 |  | -296.8 |  | -291.3 | -291.5 | -291.3 | unvalued: unmodelled use |  |
| 397 | Julie's Dagger (6660) | 0.0 |  | -304.5 |  | -304.5 | -304.5 | -304.5 | unvalued: unmodelled chance on hit |  |

## offhand (39 of 1698 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironwood Blade (279259) | 5.5 |  |  |  | 5.5 | 19.9 | 5.5 | top, top one-hand, guide |  |
| 2 | Greenhammer (279261) | 5.1 |  |  |  | 5.1 | 18.6 | 5.1 | top, top one-hand, guide |  |
| 3 | Blackskull Shield (1169) | 17.3 |  |  |  | 17.3 | 14.4 | 17.3 | top, top shield |  |
| 4 | Shadowblade (2163) | 3.3 |  |  |  | 3.3 | 17.2 | 3.3 | top, top one-hand |  |
| 5 | Observer's Shield (18485) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top, top shield |  |
| 6 | Secare'alas, Edge of Shattering Skies (278461) | 0.2 |  |  |  | 0.2 | 14.8 | 0.2 | top, top one-hand |  |
| 7 | Triumphant Shield of the Tiger (15687, suffix 699) | 14.0 |  |  |  | 14.0 | 12.2 | 14.0 | top, top shield |  |
| 8 | Mercurial Guard of the Tiger (10158, suffix 698) | 13.4 |  |  |  | 13.4 | 11.8 | 13.4 | top, top shield |  |
| 9 | Masterwork Shield of the Tiger (10271, suffix 698) | 13.4 |  |  |  | 13.4 | 11.8 | 13.4 | top, top shield |  |
| 10 | Hyperion Shield of the Tiger (10367, suffix 698) | 13.4 |  |  |  | 13.4 | 11.8 | 13.4 | top, top shield |  |
| 11 | Exalted Shield of the Tiger (14982, suffix 698) | 13.4 |  |  |  | 13.4 | 11.8 | 13.4 | top, top shield |  |
| 12 | Grove Subjugator's Blade (287034) | 13.2 |  |  |  | 13.2 | 11.6 | 13.3 | top, top one-hand |  |
| 13 | Eskhandar's Left Claw (18202) | 9.5 |  |  | 3.7 | 13.2 | 12.0 | 13.2 | top, top one-hand |  |
| 14 | Heartseeker (12783) | 13.0 |  |  |  | 13.0 | 11.0 | 13.0 | top, top one-hand |  |
| 15 | Demon Guard of the Tiger (10366, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top, top shield |  |
| 16 | Impenetrable Wall of the Tiger (15667, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top, top shield |  |
| 17 | Magnificent Guard of the Tiger (15675, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top, top shield |  |
| 18 | Heroic Guard of the Tiger (15887, suffix 696) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | top, top shield |  |
| 19 | Lefty's Brass Knuckle (22317) | 12.6 |  |  |  | 12.6 | 10.8 | 12.6 | top, top one-hand |  |
| 20 | Assassination Blade (13036) | 12.6 |  |  |  | 12.6 | 11.0 | 12.6 | top, top one-hand |  |
| 21 | The Jaw Breaker (22322) | 12.4 |  |  |  | 12.4 | 10.9 | 12.4 | top, top one-hand |  |
| 22 | Ornate Shield of the Tiger (10362, suffix 695) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 23 | Engraved Wall of the Tiger (10363, suffix 695) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 25 | Emerald Shield of the Tiger (10365, suffix 695) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 26 | Glorious Shield of the Tiger (14973, suffix 695) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 27 | Dreadguard's Protector (18756) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top, top shield |  |
| 34 | Mirah's Song (15806) | 11.5 |  |  |  | 11.5 | 10.0 | 11.5 | top one-hand, guide |  |
| 35 | Tooth of the Matriarch (280021) | 11.4 |  |  |  | 11.4 | 9.3 | 11.4 | top one-hand |  |
| 36 | Doomforged Straightedge (12535) | 10.9 |  |  |  | 10.9 | 10.5 | 10.9 | top one-hand |  |
| 42 | Deepscar Knucklebreaker (278555) | 10.8 |  |  |  | 10.8 | 9.9 | 10.8 | top one-hand |  |
| 83 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 7.7 | 7.7 | 7.7 | 7.7 | guide |  |
| 109 | Enchanted Azsharite Felbane Dagger (10697) | 5.5 |  |  |  | 5.5 | 5.3 | 5.5 | unvalued: unmodelled use |  |
| 171 | Flurry Axe (871) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 173 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 180 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 186 | Felstriker (12590) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 189 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 194 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (25 of 329 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 4.5 |  |  |  | 4.5 | 18.9 | 4.5 | top |  |
| 2 | Satyr's Bow (18323) | 1.5 |  |  |  | 1.5 | 16.0 | 1.5 | top, guide |  |
| 3 | Blackcrow (12651) | 2.0 |  |  |  | 2.0 | 14.8 | 2.0 | top, guide |  |
| 4 | Deep Jungle Rifle (280020) | 4.4 |  |  |  | 4.4 | 11.5 | 4.4 | top, guide |  |
| 5 | Bloodseeker (19107) | 9.6 |  |  |  | 9.6 | 8.4 | 9.6 | top, current | yes |
| 6 | Precisely Calibrated Boomstick (2100) | 9.6 |  |  |  | 9.6 | 7.9 | 9.6 | top |  |
| 7 | Truesight Rifle (280083) | 7.7 |  |  |  | 7.7 | 6.9 | 7.7 | top |  |
| 8 | Archstrike Bow of the Tiger (15289, suffix 684) | 7.6 |  |  |  | 7.6 | 6.7 | 7.6 | top |  |
| 9 | Hawkeye Bow of the Tiger (15296, suffix 683) | 7.0 |  |  |  | 7.0 | 6.2 | 7.0 | top |  |
| 10 | Guttbuster (13139) | 6.9 |  |  |  | 6.9 | 5.7 | 6.9 | top |  |
| 11 | Riphook (12653) | 6.7 |  |  |  | 6.7 | 6.5 | 6.7 | top |  |
| 12 | Ancient Bone Bow (18680) | 6.7 |  |  |  | 6.7 | 5.2 | 6.7 | top |  |
| 13 | Assassin's Throwing Axe (21135) | 6.7 |  |  |  | 6.7 | 5.2 | 6.7 | top |  |
| 14 | Escape Plan (287026) | 6.7 |  |  |  | 6.7 | 5.2 | 6.7 | top |  |
| 15 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.4 |  |  |  | 6.4 | 5.6 | 6.4 | top |  |
| 16 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.4 |  |  |  | 6.4 | 5.6 | 6.4 | top |  |
| 17 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.4 |  |  |  | 6.4 | 5.6 | 6.4 | top |  |
| 18 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.4 |  |  |  | 6.4 | 5.6 | 6.4 | top |  |
| 19 | Vicious Throwing Stars (270106) | 6.4 |  |  |  | 6.4 | 5.6 | 6.4 | top |  |
| 20 | Crystal Slugthrower (20722) | 6.1 |  |  |  | 6.1 | 5.9 | 6.1 | top |  |
| 21 | Eaglehorn Long Bow (13023) | 6.1 |  |  |  | 6.1 | 4.8 | 6.1 | top |  |
| 22 | Flightblade Throwing Axe (13173) | 6.0 |  |  |  | 6.0 | 5.7 | 6.0 | top |  |
| 23 | Harpy Needler of the Tiger (15291, suffix 680) | 5.8 |  |  |  | 5.8 | 5.1 | 5.8 | top |  |
| 25 | Percussion Shotgun of the Tiger (15323, suffix 680) | 5.8 |  |  |  | 5.8 | 5.1 | 5.8 | top |  |
| 26 | Houndmaster's Bow (11628) | 5.7 |  |  |  | 5.7 | 5.4 | 5.7 | top |  |

