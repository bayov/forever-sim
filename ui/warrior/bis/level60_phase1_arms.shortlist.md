# Shortlist: arms

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `777dd4b4412d0d17dd84`, in 3m53s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.7% (below 8% hit).

Final set: hit 7.7% (below 8% hit).

Weights per point (the six largest):

- current: Crit 11.2146, Expertise 5.7481, MeleeHaste 4.5065, Hit 2.9754, Strength 0.6736, Agility 0.6018
- below 8% hit: Hit 15.6746, Crit 10.3543, MeleeHaste 4.0140, Expertise 3.2374, Strength 0.6507, Agility 0.5689
- above 8% hit: Crit 11.3486, Expertise 4.9088, MeleeHaste 2.9008, Strength 0.6762, Agility 0.6201, Hit 0.5655

## head (46 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 40.5 |  |  |  | 40.5 | 63.8 | 36.0 | top, guide |  |
| 2 | Thaloruun, Crown of the Wild King (278488) | 53.5 |  |  |  | 53.5 | 48.4 | 53.3 | top, current |  |
| 3 | Hood of Fractured Halls (278972) | 31.9 |  |  |  | 31.9 | 52.3 | 28.2 | top |  |
| 4 | Mask of the Unforgiven (13404) | 17.2 |  |  |  | 17.2 | 41.7 | 12.5 | top, guide |  |
| 5 | Mask of Festering Madness (278237) | 26.7 |  |  |  | 26.7 | 40.8 | 24.3 | top |  |
| 6 | Helm of Glory (280904) | 36.7 |  |  | 3.9 | 40.6 | 38.4 | 39.2 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Stalwart Helm (250599) | 14.0 |  |  |  | 14.0 | 39.2 | 9.2 | top, guide |  |
| 8 | Scarlet Executioner's Guise (284086) | 20.6 |  |  |  | 20.6 | 39.1 | 17.1 | top |  |
| 9 | Crown of the Crescent Hunt (278302) | 23.1 |  |  |  | 23.1 | 38.6 | 20.6 | top |  |
| 10 | Greathelm of the Colossus (278258) | 25.2 |  |  |  | 25.2 | 37.1 | 22.9 | top |  |
| 11 | Helm of the Executioner (22411) | 14.6 |  |  |  | 14.6 | 33.3 | 11.0 | top |  |
| 12 | Eye of Rend (12587) | 28.4 |  |  |  | 28.4 | 33.1 | 27.4 | top, guide |  |
| 13 | Outlaw's Collar (279253) | 29.5 |  |  |  | 29.5 | 27.5 | 30.0 | top |  |
| 14 | Starsong Circlet (278457) | 5.9 |  |  |  | 5.9 | 28.6 | 1.6 | top |  |
| 15 | Crown of Heroism (226860) | 24.0 |  |  | 2.9 | 26.9 | 25.6 | 27.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Ragefury Eyepatch (11735) | 26.5 |  |  |  | 26.5 | 24.6 | 26.8 | top |  |
| 17 | Crown of the Blackmaw (278960) | 25.4 |  |  |  | 25.4 | 24.0 | 25.5 | top |  |
| 18 | Exalted Helmet of the Tiger (14979, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 19 | Supreme Crown of the Tiger (15439, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 20 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 21 | Black Dragonscale Helm (252605) | 23.9 |  |  |  | 23.9 | 22.3 | 24.4 | top |  |
| 22 | Crown of Tyranny (13359) | 23.7 |  |  |  | 23.7 | 22.4 | 23.9 | top |  |
| 23 | Moon Guard Warhelm (278524) | 23.7 |  |  |  | 23.7 | 22.6 | 23.8 | top, conditional |  |
| 27 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 23.0 |  |  |  | 23.0 | 22.0 | 23.3 | top |  |
| 29 | Commander's Helm of the Tiger (10379, suffix 720) | 23.0 |  |  |  | 23.0 | 22.0 | 23.3 | top |  |
| 30 | Hyperion Helm of the Tiger (10388, suffix 720) | 23.0 |  |  |  | 23.0 | 22.0 | 23.3 | top |  |
| 31 | Grand Crown of the Tiger (15193, suffix 720) | 23.0 |  |  |  | 23.0 | 22.0 | 23.3 | top |  |
| 58 | Greathelm of Glory (280910) | 18.9 |  |  | 1.6 | 20.5 | 16.9 | 19.5 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 61 | Shadowcraft Cap (16707) | 16.1 |  |  | 3.1 | 19.2 | 18.4 | 19.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Helm of Valor (16731) | 15.5 |  |  | 3.3 | 18.8 | 18.2 | 19.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Savage Gladiator Helm (11729) | 12.6 |  |  | 5.7 | 18.3 | 17.7 | 18.5 | set partner |  |
| 79 | Imperial Plate Helm (12427) | 12.1 |  |  | 5.0 | 17.1 | 16.7 | 17.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 89 | Beaststalker's Cap (16677) | 12.0 |  |  | 3.1 | 15.1 | 14.5 | 15.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Defias Enforcer's Mask (287019) | 15.1 |  |  |  | 15.1 | 12.3 | 14.3 | unvalued: set not in the sim |  |
| 91 | Faceguard of Heroism (226869) | 12.1 |  |  | 2.9 | 15.0 | 14.6 | 15.0 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 95 | Lightforge Helm (16727) | 13.6 |  |  |  | 13.6 | 13.1 | 13.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Helm of Wrath (16963) | 11.5 |  |  |  | 11.5 | 11.1 | 11.5 | unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 109 | Phantomspeaker Mask (278450) | 11.2 |  |  |  | 11.2 | 10.4 | 11.3 | conditional |  |
| 142 | Wildheart Cowl (16720) | 4.0 |  |  | 3.1 | 7.1 | 7.0 | 7.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Coif of Elements (16667) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | The Postmaster's Band (13390) | 0.0 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 165 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 186 | Magister's Crown (16686) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Crown (16693) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Mask (16698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (36 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 12.0 |  |  |  | 12.0 | 31.9 | 8.3 | top, conditional |  |
| 2 | Onyxia Tooth Pendant (18404) | 18.4 |  |  |  | 18.4 | 30.0 | 16.2 | top |  |
| 3 | Locket of Forbidden Love (279498) | 28.6 |  |  |  | 28.6 | 24.5 | 28.1 | top, current |  |
| 4 | Skywarden Pendant (278298) | 16.4 |  |  |  | 16.4 | 28.2 | 14.3 | top |  |
| 5 | Beads of Ogre Might (22150) | 10.5 |  |  |  | 10.5 | 22.9 | 8.1 | top, guide |  |
| 6 | Riptide Pendant (278933) | 22.7 |  |  |  | 22.7 | 21.4 | 22.8 | top |  |
| 7 | Seed of Unreason (278271) | 22.4 |  |  |  | 22.4 | 21.2 | 22.6 | top |  |
| 8 | Gorget of Remorse (278475) | 19.3 |  |  |  | 19.3 | 22.5 | 17.2 | top |  |
| 9 | Eskhandar's Collar (18205) | 18.1 |  |  | 3.6 | 21.7 | 20.6 | 21.9 | top |  |
| 10 | Pendant of Celerity (22340) | 9.0 |  |  |  | 9.0 | 21.4 | 6.8 | top, guide |  |
| 11 | Star of Mystaria (12103) | 3.9 |  |  |  | 3.9 | 20.4 | 0.7 | top |  |
| 12 | Horn of Ve'han (275736) | 3.9 |  |  |  | 3.9 | 20.4 | 0.7 | top, guide |  |
| 13 | Sentimental Locket (276740) | 7.7 |  |  |  | 7.7 | 20.2 | 5.3 | top, guide |  |
| 14 | Mark of Fordring (15411) | 19.3 |  |  |  | 19.3 | 18.2 | 19.5 | top, guide |  |
| 15 | Amulet of the Darkmoon (19491) | 18.2 |  |  |  | 18.2 | 17.3 | 18.5 | top, guide |  |
| 16 | King's Covenant (278495) | 3.3 |  |  |  | 3.3 | 17.2 | 0.6 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 18 | Everstaring Abomination Eye (284097) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 19 | Great Bear's Mark (278323) | 13.8 |  |  |  | 13.8 | 11.0 | 13.0 | top |  |
| 20 | Prismatic Pendant of the Tiger (12048, suffix 698) | 13.4 |  |  |  | 13.4 | 12.8 | 13.6 | top |  |
| 21 | Vermilion Necklace of the Tiger (12027, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 22 | Granite Necklace of the Tiger (12036, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 23 | Jungle Necklace of the Tiger (12046, suffix 695) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top |  |
| 24 | Shockseed Amulet (278546) | 11.5 |  |  |  | 11.5 | 10.6 | 11.7 | top |  |
| 25 | Selenium Chain of the Tiger (12025, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 26 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 27 | Marble Necklace of the Tiger (12034, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 28 | Obsidian Pendant of the Tiger (12035, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 29 | Swamp Pendant of the Tiger (12045, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 37 | Imperial Jewel (11933) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | guide |  |
| 40 | Will of the Martyr (17044) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | guide |  |
| 59 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 99 | Courier's Clasp (279833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 105 | Demon Worshipper's Necklace (287035) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 108 | Drakefire Amulet (16309) | -0.1 |  |  |  | -0.1 | -0.0 | -0.1 | guide |  |

## shoulder (48 of 1780 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of Shattered Summits (278915) | 35.6 |  |  |  | 35.6 | 47.7 | 33.2 | top, current |  |
| 2 | Deepburn Mantle (278946) | 15.7 |  |  |  | 15.7 | 33.9 | 12.2 | top |  |
| 3 | Auroral Epaulets (278607) | 6.2 |  |  |  | 6.2 | 32.9 | 1.2 | top |  |
| 4 | Truestrike Shoulders (12927) | 11.9 |  |  |  | 11.9 | 30.7 | 8.4 | top, guide |  |
| 5 | Shoulders of Glory (280903) | 26.4 |  |  | 3.9 | 30.3 | 26.9 | 29.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Thundercrest Pauldrons (278297) | 29.8 |  |  |  | 29.8 | 26.1 | 29.1 | top |  |
| 7 | Savage Gladiator Shoulders (277117) | 10.4 |  |  | 5.7 | 16.1 | 28.5 | 13.7 | top, guide |  |
| 8 | Hermit's Pauldron (275737) | 12.0 |  |  |  | 12.0 | 28.2 | 8.9 | top, guide |  |
| 9 | Twin Fang Mantle (278660) | 22.7 |  |  |  | 22.7 | 28.2 | 21.8 | top |  |
| 10 | Darkspear Pauldrons (272105) | 27.5 |  |  |  | 27.5 | 25.7 | 28.1 | top |  |
| 11 | Darkspear Epaulets (272106) | 27.5 |  |  |  | 27.5 | 25.7 | 28.1 | top |  |
| 12 | Spaulders of the King's Hunt (278410) | 14.7 |  |  |  | 14.7 | 28.1 | 12.4 | top, conditional |  |
| 13 | Shoulders of Glory (273946) | 23.2 |  |  | 3.9 | 27.1 | 24.1 | 26.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 14 | Wyrmhide Spaulders (12082) | 8.2 |  |  |  | 8.2 | 27.1 | 4.6 | top, guide |  |
| 15 | Defiler's Plate Spaulders (20212) | 22.4 |  |  | 3.5 | 25.8 | 24.9 | 26.2 | top |  |
| 16 | Spaulders of Lost Paths (278421) | 13.8 |  |  |  | 13.8 | 25.9 | 11.7 | top |  |
| 17 | Defiler's Leather Shoulders (20194) | 20.2 |  |  | 3.5 | 23.7 | 22.8 | 24.0 | top |  |
| 18 | Pit Lord Pauldrons (278613) | 24.0 |  |  |  | 24.0 | 19.5 | 22.7 | top |  |
| 19 | Mantle of Desire (278968) | 24.0 |  |  |  | 24.0 | 22.7 | 22.5 | top |  |
| 20 | Pauldrons of the Hollow God (278431) | 4.5 |  |  |  | 4.5 | 23.5 | 0.8 | top |  |
| 21 | Lightforge Spaulders (16729) | 11.7 |  |  |  | 11.7 | 22.8 | 9.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Drake Root Pauldrons (278394) | 22.4 |  |  |  | 22.4 | 21.5 | 22.8 | top |  |
| 23 | Defiler's Lamellar Spaulders (20184) | 22.4 |  |  |  | 22.4 | 21.4 | 22.7 | top |  |
| 26 | Black Dragonscale Shoulders (15051) | 12.4 |  |  | 9.0 | 21.4 | 21.0 | 21.5 | top |  |
| 27 | Darkspear Spaulders (272108) | 19.3 |  |  |  | 19.3 | 18.2 | 19.5 | top |  |
| 28 | Shadowcraft Spaulders (16708) | 13.8 |  |  | 3.1 | 16.9 | 18.7 | 16.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Pauldrons of Glory (280909) | 17.0 |  |  | 1.6 | 18.6 | 15.2 | 17.6 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 30 | Spaulders of Heroism (226858) | 15.3 |  |  | 2.9 | 18.2 | 17.5 | 18.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 31 | Doomwarden Spaulders (278987) | 18.3 |  |  |  | 18.3 | 14.9 | 17.4 | top |  |
| 32 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 33 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 34 | Supreme Shoulders of the Tiger (15441, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 35 | Triumphant Shoulder Pads of the Tiger (15686, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 36 | Dark Warder's Pauldrons (22241) | 17.6 |  |  |  | 17.6 | 16.8 | 18.0 | guide |  |
| 41 | Pauldrons of Heroism (226867) | 14.1 |  |  | 2.9 | 17.0 | 16.4 | 17.2 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 54 | Spaulders of Valor (16733) | 12.8 |  |  | 3.3 | 16.1 | 15.6 | 16.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Defiler's Chain Pauldrons (20158) | 12.0 |  |  | 3.5 | 15.5 | 14.9 | 15.9 | set partner |  |
| 65 | Pauldrons of Glory (273950) | 13.9 |  |  | 1.6 | 15.5 | 13.0 | 14.8 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 71 | Defias Enforcer's Shoulderpads (276741) | 14.3 |  |  |  | 14.3 | 13.6 | 14.4 | unvalued: set not in the sim |  |
| 88 | Imperial Plate Shoulders (12428) | 8.1 |  |  | 5.0 | 13.1 | 12.8 | 13.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 90 | Stormshroud Shoulders (15058) | 11.2 |  |  | 1.4 | 12.6 | 11.7 | 12.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 108 | Beaststalker's Mantle (16679) | 6.6 |  |  | 3.1 | 9.7 | 9.3 | 9.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Pauldrons of Elements (16669) | 3.6 |  |  |  | 3.6 | 3.4 | 3.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Spaulders (16718) | 0.0 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Mantle (16689) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Mantle (16695) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Dreadmist Mantle (16701) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 19.2 |  |  | 3.6 | 22.8 | 34.5 | 20.6 | top, current |  |
| 2 | Omenfur Pelt (278962) | 14.7 |  |  |  | 14.7 | 30.6 | 11.9 | top |  |
| 3 | Cloak of the Unerring (278412) | 18.0 |  |  |  | 18.0 | 30.1 | 15.7 | top |  |
| 4 | Howler's Furs (272414) | 11.7 |  |  |  | 11.7 | 24.1 | 9.3 | top, guide |  |
| 5 | Regent's Veil (278550) | 7.7 |  |  |  | 7.7 | 20.2 | 5.3 | top |  |
| 6 | Drape of the Black Thorn (278215) | 19.9 |  |  |  | 19.9 | 18.8 | 20.1 | top |  |
| 7 | Phantom Commander Cloak (278259) | 17.0 |  |  |  | 17.0 | 16.1 | 17.4 | top |  |
| 8 | Astral Veil (278539) | 3.3 |  |  |  | 3.3 | 17.2 | 0.6 | top |  |
| 9 | Drape of the Black March (278917) | 16.8 |  |  |  | 16.8 | 15.5 | 17.0 | top |  |
| 10 | Decayer's Drape (278270) | 3.5 |  |  |  | 3.5 | 16.0 | 1.1 | top |  |
| 11 | Cloak of the Verdant Conclave (278446) | 15.9 |  |  |  | 15.9 | 11.7 | 14.6 | top |  |
| 12 | Arcanoweave Cloak (272411) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 13 | Stalwart Cloak (272415) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 14 | Cloak of Flames (3475) | 2.9 |  |  |  | 2.9 | 15.7 | 0.5 | top |  |
| 15 | Cape of the Black Baron (13340) | 15.3 |  |  |  | 15.3 | 14.6 | 15.6 | top, guide |  |
| 16 | Shroud of Bygone Thrones (278514) | 14.0 |  |  |  | 14.0 | 13.4 | 14.3 | top |  |
| 17 | Deathguard's Cloak (20068) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 7.5 |  |  |  | 7.5 | 13.5 | 6.5 | top |  |
| 19 | Master's Cloak of the Tiger (10249, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 20 | Adventurer's Cape of the Tiger (10258, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 21 | Masterwork Cape of the Tiger (10267, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 22 | Supreme Cape of the Tiger (15437, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 23 | Blackveil Cape (11626) | 12.5 |  |  |  | 12.5 | 11.9 | 12.7 | top |  |
| 24 | Councillor's Cloak of the Tiger (10098, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 30 | Elegant Cloak of the Tiger (10212, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 32 | Engraved Cape of the Tiger (10231, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 33 | Celestial Cape of the Tiger (14313, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 35 | Eternal Cloak of the Tiger (14331, suffix 693) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top |  |
| 41 | Shroud of Domination (22337) | 11.5 |  |  |  | 11.5 | 11.1 | 11.5 | guide |  |
| 43 | Fel Cape (279269) | 11.2 |  |  |  | 11.2 | 10.4 | 11.3 | guide |  |
| 45 | Pale Moon Cloak (18734) | 7.0 |  |  |  | 7.0 | 10.6 | 6.3 | guide |  |
| 56 | Horseman's Unyielding Shroud (284100) | 8.4 |  |  | 1.0 | 9.4 | 9.1 | 9.4 | set partner |  |

## chest (51 of 2473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 35.1 |  |  |  | 35.1 | 56.5 | 30.1 | top |  |
| 2 | Vest of the Lightless Sky (278509) | 46.1 |  |  |  | 46.1 | 56.4 | 44.3 | top |  |
| 3 | Breastplate of Glory (280902) | 30.2 |  |  | 3.9 | 34.1 | 53.5 | 28.2 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Dynastic Breastplate (279486) | 36.9 |  |  |  | 36.9 | 51.5 | 34.0 | top |  |
| 5 | Warplate of Burden (278452) | 50.7 |  |  |  | 50.7 | 48.2 | 51.4 | top, current |  |
| 6 | Dawn Armor (252483) | 36.5 |  |  |  | 36.5 | 47.1 | 34.9 | top, guide |  |
| 7 | Timbermaw Tunic (252484) | 44.3 |  |  |  | 44.3 | 42.1 | 44.8 | top, guide |  |
| 8 | Breastplate of Bloodthirst (12757) | 31.9 |  |  |  | 31.9 | 43.2 | 30.0 | top |  |
| 9 | Savage Gladiator Chain (11726) | 36.0 |  |  | 5.7 | 41.7 | 39.6 | 42.2 | top, guide |  |
| 10 | Breastplate of Heroism (226862) | 24.9 |  |  | 2.9 | 27.8 | 39.6 | 25.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Tunic of the Restless (278449) | 22.5 |  |  |  | 22.5 | 38.0 | 20.0 | top, conditional |  |
| 12 | Chestguard of Glory (280908) | 21.0 |  |  | 1.6 | 22.5 | 35.8 | 20.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Furbolg Rib Protector (280084) | 16.5 |  |  |  | 16.5 | 34.9 | 13.3 | top |  |
| 14 | Cuirass of the Broken Oath (278275) | 33.1 |  |  |  | 33.1 | 30.9 | 33.8 | top |  |
| 15 | Robe of Withered Boughs (278236) | 6.0 |  |  |  | 6.0 | 31.3 | 1.1 | top |  |
| 16 | Tombstone Breastplate (13944) | 30.5 |  |  |  | 30.5 | 28.5 | 30.8 | top, guide |  |
| 17 | Onyxia Scale Breastplate (15141) | 30.3 |  |  |  | 30.3 | 28.6 | 30.7 | top |  |
| 18 | Chain of the Dark Elder (278314) | 30.3 |  |  |  | 30.3 | 29.0 | 30.7 | top |  |
| 19 | Shadowcraft Tunic (16721) | 18.0 |  |  | 3.1 | 21.1 | 30.4 | 19.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Dreambound Husk (278429) | 30.1 |  |  |  | 30.1 | 28.9 | 30.4 | top |  |
| 21 | Ritualforged Breastplate (280210) | 17.1 |  |  |  | 17.1 | 29.3 | 14.8 | top |  |
| 22 | Ogre Forged Hauberk (18530) | 28.6 |  |  |  | 28.6 | 26.9 | 29.2 | top |  |
| 23 | Wildfang Chainmail (278544) | 16.8 |  |  |  | 16.8 | 28.8 | 14.8 | top, conditional |  |
| 25 | Burnished Pridescales (280073) | 13.8 |  |  |  | 13.8 | 26.1 | 11.4 | guide |  |
| 27 | Blightbark Hauberk (278251) | 4.8 |  |  |  | 4.8 | 25.1 | 0.9 | conditional |  |
| 31 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 32 | Masterwork Breastplate of the Tiger (10266, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 33 | Hyperion Armor of the Tiger (10384, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 34 | Exalted Harness of the Tiger (14975, suffix 723) | 24.2 |  |  |  | 24.2 | 23.2 | 24.6 | top |  |
| 37 | Black Dragonscale Breastplate (15050) | 15.5 |  |  | 9.0 | 24.5 | 24.0 | 24.5 | top |  |
| 38 | Convergence Plate (278500) | 24.4 |  |  |  | 24.4 | 20.8 | 23.5 | top |  |
| 39 | Stormshroud Armor (15056) | 22.4 |  |  | 1.4 | 23.8 | 22.1 | 24.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Defias Enforcer's Chest (287020) | 22.7 |  |  |  | 22.7 | 21.6 | 23.1 | unvalued: set not in the sim |  |
| 50 | Chestguard of Heroism (226872) | 19.3 |  |  | 2.9 | 22.2 | 21.4 | 22.5 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 60 | Beaststalker's Tunic (16674) | 18.0 |  |  | 3.1 | 21.1 | 20.2 | 21.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Cadaverous Armor (14637) | 18.7 |  |  | 1.8 | 20.5 | 19.9 | 20.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 70 | Breastplate of Valor (16730) | 16.1 |  |  | 3.3 | 19.4 | 18.7 | 19.6 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Silithid Queen's Husk (286590) | 18.7 |  |  |  | 18.7 | 17.6 | 18.9 | conditional |  |
| 91 | Warhide Vest (278973) | 17.5 |  |  |  | 17.5 | 16.5 | 18.0 | conditional |  |
| 93 | Imperial Plate Chest (12422) | 12.1 |  |  | 5.0 | 17.1 | 16.7 | 17.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 106 | Lightforge Breastplate (16726) | 14.4 |  |  |  | 14.4 | 13.6 | 14.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Bloodmail Hauberk (14611) | 7.4 |  |  | 4.3 | 11.7 | 11.4 | 11.7 | set partner |  |
| 158 | Wildheart Vest (16706) | 0.0 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | The Postmaster's Tunic (13388) | 0.0 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 171 | Vest of Unshackled Beasts (278541) | 0.5 |  |  |  | 0.5 | 0.4 | 0.6 | conditional |  |
| 174 | Dreadmist Robe (16700) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Vest of Elements (16666) | 0.2 |  |  |  | 0.2 | 0.1 | 0.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 258 | Magister's Robes (16688) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 259 | Devout Robe (16690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 268 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 292 | Dragonscale Breastplate (8367) | -0.1 |  |  |  | -0.1 | -0.0 | -0.1 | unvalued: unmodelled use |  |

## wrist (45 of 1546 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 22.9 |  |  |  | 22.9 | 35.6 | 18.7 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 15.9 |  |  |  | 15.9 | 34.3 | 12.6 | top |  |
| 3 | Kindred Bands (278499) | 14.4 |  |  |  | 14.4 | 26.5 | 12.3 | top |  |
| 4 | Battleborn Armbraces (12936) | 14.2 |  |  |  | 14.2 | 26.0 | 11.9 | top, guide |  |
| 5 | Stillwind's Bindings (278502) | 12.0 |  |  |  | 12.0 | 24.2 | 9.9 | top |  |
| 6 | Bracers of Royal Authority (278549) | 17.0 |  |  |  | 17.0 | 22.8 | 15.8 | top |  |
| 7 | Armplates of Dominion (278685) | 21.8 |  |  |  | 21.8 | 18.5 | 21.0 | top |  |
| 8 | Bearclaw Bracers (278322) | 20.6 |  |  |  | 20.6 | 19.5 | 20.8 | top |  |
| 9 | Spike Crested Bracers (280061) | 8.9 |  |  |  | 8.9 | 20.1 | 6.8 | top, guide |  |
| 10 | Slashclaw Bracers (13211) | 7.2 |  |  |  | 7.2 | 19.7 | 4.9 | top |  |
| 11 | Forest Stalker's Bracers (19587) | 18.8 |  |  |  | 18.8 | 18.0 | 19.2 | top |  |
| 12 | Blackmist Armguards (12966) | 6.3 |  |  |  | 6.3 | 18.9 | 3.9 | top, guide |  |
| 13 | Gargantuan Wristguards (280010) | 8.6 |  |  |  | 8.6 | 18.6 | 6.7 | top, guide |  |
| 14 | Berserker Bracers (19578) | 17.6 |  |  |  | 17.6 | 16.9 | 17.8 | top |  |
| 15 | Forest Stalker's Bracers (19589) | 16.3 |  |  |  | 16.3 | 15.5 | 16.6 | top |  |
| 16 | Bracers of Borrowed Power (280211) | 16.2 |  |  |  | 16.2 | 15.5 | 16.4 | top |  |
| 17 | Vambraces of the Sadist (13400) | 15.9 |  |  |  | 15.9 | 14.9 | 16.1 | top, guide |  |
| 18 | Berserker Bracers (19580) | 15.7 |  |  |  | 15.7 | 15.0 | 15.8 | top |  |
| 19 | Moonwake Bands (278210) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 20 | Dreamsap Wristguards (278542) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 21 | Black Court Bindings (279047) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 22 | Time-Forgotten Bindings (287041) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 23 | Bands of the Abyss (278435) | 15.2 |  |  |  | 15.2 | 14.5 | 15.6 | top, conditional |  |
| 25 | Bracers of the Eclipse (18375) | 13.5 |  |  |  | 13.5 | 12.9 | 13.7 | top |  |
| 26 | Bracers of Heroism (226863) | 10.4 |  |  | 2.9 | 13.3 | 12.9 | 13.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 27 | Mighty Armsplints of the Tiger (10147, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 28 | Mercurial Bracers of the Tiger (10156, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 29 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 30 | Masterwork Bracers of the Tiger (10265, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 31 | Supreme Bracers of the Tiger (15436, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 32 | Triumphant Bracers of the Tiger (15679, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 33 | Warpwood Bracers (270124) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 35 | Beaststalker's Bindings (16681) | 9.0 |  |  | 3.1 | 12.1 | 11.6 | 12.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Shadowcraft Bracers (16710) | 9.0 |  |  | 3.1 | 12.1 | 11.6 | 12.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Gordok Bracers of Power (18533) | 11.5 |  |  |  | 11.5 | 11.1 | 11.5 | guide |  |
| 62 | Imperial Plate Bracers (12425) | 6.1 |  |  | 5.0 | 11.1 | 10.9 | 11.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 75 | Wristguards of Heroism (226865) | 7.2 |  |  | 2.9 | 10.1 | 9.8 | 10.1 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 77 | Bracers of Valor (16735) | 6.5 |  |  | 3.3 | 9.8 | 9.6 | 9.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Sky-Shorn Bracers (278473) | 9.0 |  |  |  | 9.0 | 8.5 | 9.3 | conditional |  |
| 92 | Lightforge Bracers (16722) | 8.4 |  |  |  | 8.4 | 8.0 | 8.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Bracers (16714) | 3.4 |  |  | 3.1 | 6.5 | 6.3 | 6.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Bindings of Elements (16671) | 0.9 |  |  |  | 0.9 | 4.7 | 0.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Magister's Bindings (16683) | 0.2 |  |  |  | 0.2 | 0.1 | 0.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Devout Bracers (16697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dreadmist Bracers (16703) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1912 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 29.3 |  |  |  | 29.3 | 41.9 | 26.8 | top |  |
| 2 | Grips of Fading Life (278239) | 34.3 |  |  |  | 34.3 | 32.4 | 34.6 | top, current |  |
| 3 | Gloves of Stolen Divinity (280209) | 33.2 |  |  |  | 33.2 | 31.3 | 33.8 | top |  |
| 4 | Songwood Grasps (278941) | 10.1 |  |  |  | 10.1 | 33.7 | 3.9 | top |  |
| 5 | Gloves of Bitter Service (278464) | 20.7 |  |  |  | 20.7 | 32.2 | 17.4 | top |  |
| 6 | Talons of the Iron Raven (279503) | 31.0 |  |  |  | 31.0 | 25.2 | 29.5 | top |  |
| 7 | Gauntlets of Glory (280899) | 26.8 |  |  | 3.9 | 30.7 | 26.8 | 30.0 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Godhunter Grips (278390) | 25.0 |  |  |  | 25.0 | 30.4 | 24.2 | top, conditional |  |
| 9 | Legionmaster's Handgrips (278988) | 15.2 |  |  |  | 15.2 | 29.5 | 12.5 | top |  |
| 10 | Voone's Vice Grips (13963) | 9.9 |  |  |  | 9.9 | 28.6 | 6.4 | top, guide |  |
| 11 | Longwatch Handguards (278205) | 27.5 |  |  |  | 27.5 | 25.7 | 28.1 | top |  |
| 12 | Gauntlets of Glory (273945) | 23.6 |  |  | 3.9 | 27.5 | 24.0 | 26.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 13 | Stormshroud Gloves (21278) | 14.2 |  |  | 1.4 | 15.6 | 27.4 | 13.3 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 14 | Starbreaker Gauntlets (278496) | 26.7 |  |  |  | 26.7 | 25.3 | 26.9 | top |  |
| 15 | Gauntlets of Heroism (226861) | 23.3 |  |  | 2.9 | 26.2 | 24.9 | 26.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Gemcutter's Grips (278918) | 25.4 |  |  |  | 25.4 | 24.0 | 25.5 | top, conditional |  |
| 17 | Raider Gauntlets (272095) | 24.8 |  |  |  | 24.8 | 23.8 | 25.1 | top |  |
| 18 | Gauntlets of Accuracy (18349) | 12.0 |  |  |  | 12.0 | 24.2 | 9.9 | top, guide |  |
| 19 | Raider Gloves (272099) | 23.7 |  |  |  | 23.7 | 22.5 | 24.2 | top |  |
| 20 | Devilsaur Gauntlets (15063) | 19.9 |  |  | 3.0 | 22.9 | 21.8 | 23.1 | top, guide |  |
| 21 | Bloodmail Gauntlets (14615) | 18.6 |  |  | 4.3 | 22.9 | 21.8 | 23.1 | top |  |
| 22 | Timbermaw Brawlers (19049) | 22.6 |  |  |  | 22.6 | 21.6 | 22.9 | top |  |
| 23 | Death Grips (18722) | 16.3 |  |  |  | 16.3 | 22.2 | 15.2 | top, guide |  |
| 25 | Huntmaster's Gauntlets (278277) | 21.8 |  |  |  | 21.8 | 18.5 | 21.0 | top |  |
| 26 | Raider Gauntlets (272096) | 21.5 |  |  |  | 21.5 | 20.7 | 21.8 | top |  |
| 27 | Raider Gloves (272100) | 20.6 |  |  |  | 20.6 | 19.6 | 21.0 | top |  |
| 29 | Vice Grips of the Tiger (9640, suffix 701) | 19.1 |  |  |  | 19.1 | 18.3 | 19.3 | top |  |
| 35 | Shadowcraft Gloves (16712) | 14.5 |  |  | 3.1 | 17.6 | 16.9 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Vaelorian's Clutches (278264) | 16.9 |  |  |  | 16.9 | 16.2 | 17.2 | conditional |  |
| 57 | Handguards of Glory (280905) | 15.0 |  |  | 1.6 | 16.6 | 16.0 | 16.7 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 58 | Gauntlets of Valor (16737) | 13.3 |  |  | 3.3 | 16.6 | 16.1 | 16.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Wraps (16705) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Cadaverous Gloves (14640) | 13.7 |  |  | 1.8 | 15.5 | 15.1 | 15.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 82 | Handguards of Glory (273949) | 13.0 |  |  | 1.6 | 14.6 | 14.1 | 14.8 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 83 | Savage Gladiator Grips (11730) | 8.8 |  |  | 5.7 | 14.5 | 14.1 | 14.6 | set partner |  |
| 87 | Heavy Thorium Gauntlets (279264) | 14.1 |  |  |  | 14.1 | 13.7 | 14.2 | guide |  |
| 89 | Gauntlets of Elements (16672) | 2.7 |  |  |  | 2.7 | 14.1 | 0.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Felclaw Gauntlets (278655) | 13.2 |  |  |  | 13.2 | 12.5 | 13.6 | conditional |  |
| 100 | Imperial Plate Gauntlets (250589) | 8.1 |  |  | 5.0 | 13.1 | 12.8 | 13.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 107 | Beaststalker's Gloves (16676) | 8.4 |  |  | 3.1 | 11.5 | 11.1 | 11.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Handguards of Heroism (226870) | 7.4 |  |  | 2.9 | 10.3 | 10.0 | 10.3 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 127 | Lightforge Gauntlets (16724) | 9.4 |  |  |  | 9.4 | 9.1 | 9.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Gauntlets of Undead Slaying (23078) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | conditional |  |
| 173 | Wildheart Gloves (16717) | 0.0 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Magister's Gloves (16684) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Devout Gloves (16692) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1784 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 28.6 |  |  |  | 28.6 | 39.7 | 26.8 | top, current |  |
| 2 | Lover's Guile (278965) | 24.3 |  |  |  | 24.3 | 38.6 | 21.8 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 19.9 |  |  |  | 19.9 | 29.5 | 18.0 | top |  |
| 4 | Shattering Star Girdle (278303) | 23.5 |  |  |  | 23.5 | 28.6 | 22.5 | top |  |
| 5 | Marksman's Girdle (22232) | 15.6 |  |  |  | 15.6 | 27.6 | 13.6 | top |  |
| 6 | Frost Giant Belt (279517) | 27.4 |  |  |  | 27.4 | 26.0 | 27.6 | top |  |
| 7 | Defiler's Plate Girdle (20204) | 22.7 |  |  | 3.5 | 26.1 | 24.9 | 26.3 | top |  |
| 8 | Girdle of the Drowned (278424) | 13.8 |  |  |  | 13.8 | 26.1 | 11.4 | top |  |
| 9 | Defiler's Chain Girdle (20150) | 21.8 |  |  | 3.5 | 25.3 | 24.1 | 25.5 | top |  |
| 10 | Defiler's Leather Girdle (20190) | 21.8 |  |  | 3.5 | 25.3 | 24.1 | 25.5 | top |  |
| 11 | Winterhide Cinch (278616) | 25.1 |  |  |  | 25.1 | 21.7 | 24.6 | top |  |
| 12 | Darklash Girdle (278951) | 24.5 |  |  |  | 24.5 | 22.9 | 25.0 | top |  |
| 13 | Brigam Girdle (13142) | 12.4 |  |  |  | 12.4 | 24.8 | 10.0 | top, guide |  |
| 14 | Valiant's Waistguard (272403) | 23.9 |  |  |  | 23.9 | 22.8 | 24.4 | top, guide |  |
| 15 | Worldbreaker Belt (278989) | 23.8 |  |  |  | 23.8 | 22.7 | 23.9 | top |  |
| 16 | Belt of Faded Steps (278416) | 23.3 |  |  |  | 23.3 | 22.1 | 23.5 | top |  |
| 17 | Wildkeeper's Cord (278204) | 4.5 |  |  |  | 4.5 | 23.5 | 0.8 | top |  |
| 18 | Might of the Timbermaw (19044) | 22.6 |  |  |  | 22.6 | 21.6 | 22.9 | top, guide |  |
| 19 | Waistguard of Hidden Splendor (278916) | 22.4 |  |  |  | 22.4 | 20.7 | 22.7 | top |  |
| 20 | Defiler's Lamellar Girdle (20177) | 21.3 |  |  |  | 21.3 | 20.1 | 21.5 | top |  |
| 21 | Cord of Ancient Burden (278497) | 20.4 |  |  |  | 20.4 | 19.3 | 20.9 | top |  |
| 22 | Omokk's Girth Restrainer (13959) | 20.6 |  |  |  | 20.6 | 19.5 | 20.8 | top, guide |  |
| 23 | Bloodmail Belt (14614) | 15.3 |  |  | 4.3 | 19.6 | 18.9 | 19.8 | top |  |
| 24 | Warpwood Binding (18393) | 19.0 |  |  |  | 19.0 | 17.8 | 19.4 | top |  |
| 25 | Belt of Heroism (226864) | 16.1 |  |  | 2.9 | 19.0 | 18.3 | 19.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 28 | Shadowcraft Belt (16713) | 14.5 |  |  | 3.1 | 17.6 | 16.9 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Belt of Valor (16736) | 13.6 |  |  | 3.3 | 16.9 | 16.4 | 17.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Cliff Walker's Cinch (260184) | 16.3 |  |  |  | 16.3 | 15.6 | 16.5 | guide |  |
| 53 | Webwoven Sash (278659) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | conditional |  |
| 75 | Waistguard of Heroism (226866) | 11.8 |  |  | 2.9 | 14.6 | 14.2 | 14.8 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 77 | Beaststalker's Belt (16680) | 11.4 |  |  | 3.1 | 14.5 | 14.0 | 14.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Lightforge Belt (16723) | 8.2 |  |  |  | 8.2 | 14.3 | 7.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Cadaverous Belt (14636) | 12.5 |  |  | 1.8 | 14.3 | 13.9 | 14.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 93 | Imperial Plate Belt (12424) | 8.1 |  |  | 5.0 | 13.1 | 12.8 | 13.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 141 | Cord of Elements (16673) | 6.3 |  |  |  | 6.3 | 6.0 | 6.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Belt (16716) | 0.0 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Magister's Belt (16685) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Belt (16702) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Belt (16696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2135 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 37.4 |  |  |  | 37.4 | 61.2 | 32.8 | top, guide |  |
| 2 | Legplates of Glory (280901) | 31.0 |  |  | 3.9 | 34.9 | 47.7 | 32.6 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Outrider's Chain Leggings (22673) | 35.3 |  |  |  | 35.3 | 45.9 | 33.6 | top |  |
| 4 | Mortal King Legguards (278486) | 45.8 |  |  |  | 45.8 | 40.6 | 45.2 | top, current |  |
| 5 | Leggings of the White Summit (278319) | 29.9 |  |  |  | 29.9 | 45.0 | 27.0 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 33.1 |  |  |  | 33.1 | 44.2 | 30.8 | top |  |
| 7 | Legplates of Glory (273944) | 26.5 |  |  | 3.9 | 30.4 | 40.9 | 28.6 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Legplates of Predatory Instinct (278411) | 20.6 |  |  |  | 20.6 | 39.1 | 17.1 | top |  |
| 9 | Undertow Legplates (278932) | 35.7 |  |  |  | 35.7 | 33.7 | 36.0 | top |  |
| 10 | Dreadspun Legwraps (278934) | 15.7 |  |  |  | 15.7 | 33.9 | 12.2 | top |  |
| 11 | Dusksong Dungarees (278294) | 33.8 |  |  |  | 33.8 | 29.3 | 33.5 | top |  |
| 12 | Blademaster Leggings (12963) | 21.7 |  |  |  | 21.7 | 33.3 | 19.4 | top, guide |  |
| 13 | Plaguehound Leggings (18736) | 21.0 |  |  |  | 21.0 | 32.7 | 19.2 | top, guide |  |
| 14 | Cloudkeeper Legplates (14554) | 25.5 | 6.0 |  |  | 31.6 | 30.4 | 32.0 | top |  |
| 15 | Nightsaber Leggings (279488) | 19.8 |  |  |  | 19.8 | 31.6 | 17.9 | top |  |
| 16 | Leggings of Borrowed Flesh (278436) | 30.5 |  |  |  | 30.5 | 28.6 | 31.2 | top |  |
| 17 | Prestor's Stride (278553) | 18.6 |  |  |  | 18.6 | 30.4 | 16.6 | top, conditional |  |
| 18 | Warbear Woolies (15065) | 29.7 |  |  |  | 29.7 | 28.5 | 30.1 | top |  |
| 19 | Legguards of Bitter Cold (278611) | 28.7 |  |  |  | 28.7 | 27.3 | 28.9 | top, conditional |  |
| 20 | Devilsaur Leggings (15062) | 25.6 |  |  | 3.0 | 28.5 | 27.2 | 28.7 | top, guide |  |
| 21 | Outrider's Leather Pants (22740) | 28.1 |  |  |  | 28.1 | 26.3 | 28.7 | top |  |
| 22 | Legplates of Heroism (226859) | 25.4 |  |  | 2.9 | 28.3 | 27.3 | 28.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 23 | Azerothium Legplates (279265) | 27.0 |  |  |  | 27.0 | 25.9 | 27.4 | top |  |
| 24 | Defias Enforcer's Legguards (276746) | 14.9 |  |  |  | 14.9 | 27.0 | 12.8 | unvalued: set not in the sim |  |
| 25 | Greatbear Legguards (278958) | 27.0 |  |  |  | 27.0 | 23.6 | 26.4 | top |  |
| 26 | Black Dragonscale Leggings (15052) | 16.8 |  |  | 9.0 | 25.8 | 25.2 | 25.8 | top |  |
| 27 | Legplates of Valor (16732) | 22.1 |  |  | 3.3 | 25.4 | 24.5 | 25.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Savage Gladiator Leggings (11728) | 18.9 |  |  | 5.7 | 24.6 | 23.7 | 25.0 | set partner |  |
| 38 | Stormshroud Pants (15057) | 22.4 |  |  | 1.4 | 23.8 | 22.1 | 24.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Legplates of Reinforced Crystal (280024) | 23.3 |  |  |  | 23.3 | 22.1 | 23.5 | guide |  |
| 47 | Beaststalker's Pants (16678) | 19.7 |  |  | 3.1 | 22.8 | 21.8 | 23.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Bloodmail Legguards (14612) | 17.3 |  |  | 4.3 | 21.6 | 20.9 | 21.9 | set partner |  |
| 60 | Kaldorei Resistance Leggings (278511) | 21.5 |  |  |  | 21.5 | 20.7 | 21.8 | conditional |  |
| 81 | Lightforge Legplates (16728) | 18.9 |  |  |  | 18.9 | 18.1 | 19.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Shadowcraft Pants (16709) | 15.0 |  |  | 3.1 | 18.1 | 17.3 | 18.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Cadaverous Leggings (14638) | 16.2 |  |  | 1.8 | 18.0 | 17.5 | 18.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 94 | Imperial Plate Leggings (12429) | 12.1 |  |  | 5.0 | 17.1 | 16.7 | 17.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 95 | Legguards of Glory (280907) | 15.5 |  |  | 1.6 | 17.1 | 16.5 | 17.1 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 108 | Legguards of Glory (273948) | 12.8 |  |  | 1.6 | 14.4 | 13.9 | 14.4 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 110 | Magister's Leggings (16687) | 2.7 |  |  |  | 2.7 | 14.1 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Legguards of Heroism (226868) | 10.8 |  |  | 2.9 | 13.6 | 13.3 | 13.7 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 133 | Wildheart Kilt (16719) | 8.1 |  |  | 3.1 | 11.2 | 10.9 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Krol'dok Warplate Legplates (287013) | 5.4 |  |  |  | 5.4 | 5.2 | 5.4 | unvalued: set not in the sim |  |
| 171 | The Postmaster's Trousers (13389) | 0.0 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 174 | Kilt of Elements (16668) | 0.2 |  |  |  | 0.2 | 0.1 | 0.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Skirt (16694) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Dreadmist Leggings (16699) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (55 of 1786 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovewalker Treads (278211) | 21.7 |  |  |  | 21.7 | 33.6 | 19.7 | top |  |
| 2 | Battleboots of Heroism (226857) | 16.4 |  |  | 2.9 | 19.3 | 31.6 | 17.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Greaves of Glory (280900) | 27.4 |  |  | 3.9 | 31.3 | 29.9 | 31.5 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Boots of Emerald Lightning (278444) | 16.8 |  |  |  | 16.8 | 31.3 | 14.3 | top |  |
| 5 | Bloodmail Boots (14616) | 13.9 |  |  | 4.3 | 18.1 | 30.4 | 15.9 | top, guide |  |
| 6 | Summitrider Footpads (278274) | 5.7 |  |  |  | 5.7 | 29.8 | 1.1 | top |  |
| 7 | Greaves of Glory (273947) | 25.4 |  |  | 3.9 | 29.3 | 27.9 | 29.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Ashleaf Treads (278409) | 14.3 |  |  |  | 14.3 | 29.2 | 11.5 | top |  |
| 9 | Direclaw Greaves (278459) | 28.1 |  |  |  | 28.1 | 26.6 | 28.3 | top, current |  |
| 10 | Stillwater Striders (278930) | 26.9 |  |  |  | 26.9 | 25.1 | 27.5 | top, conditional |  |
| 11 | Windreaver Greaves (13967) | 15.0 |  |  |  | 15.0 | 27.1 | 13.0 | top, guide |  |
| 12 | Monolith Sabatons (278439) | 14.4 |  |  |  | 14.4 | 26.7 | 12.1 | top |  |
| 13 | Pulsewalker Boots (278919) | 25.7 |  |  |  | 25.7 | 24.0 | 26.2 | top, conditional |  |
| 14 | Foreststalker Treads (278480) | 23.9 |  |  |  | 23.9 | 22.3 | 24.4 | top |  |
| 15 | Sabatons of Heroism (226871) | 10.2 |  |  | 2.9 | 13.0 | 21.6 | 11.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Greaves (11731) | 15.1 |  |  | 5.7 | 20.8 | 20.1 | 21.1 | top |  |
| 17 | Rootbreaker Boots (278214) | 20.6 |  |  |  | 20.6 | 19.7 | 20.9 | top |  |
| 18 | Defiler's Plate Greaves (20208) | 16.7 |  |  | 3.5 | 20.1 | 19.4 | 20.4 | top |  |
| 19 | Shriekstep Slippers (278463) | 3.9 |  |  |  | 3.9 | 20.4 | 0.7 | top |  |
| 20 | Shadowcraft Boots (16711) | 13.5 |  |  | 3.1 | 16.6 | 19.7 | 16.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Earthshaker Sabatons (278961) | 19.6 |  |  |  | 19.6 | 15.9 | 18.6 | top |  |
| 22 | Drudge Boots (21532) | 19.0 |  |  |  | 19.0 | 18.1 | 19.3 | top |  |
| 23 | Boots of Hidden Tracks (278503) | 18.1 |  |  |  | 18.1 | 17.1 | 18.6 | top |  |
| 24 | Apprentice's Protective Treads (280078) | 17.8 |  |  |  | 17.8 | 16.6 | 18.2 | top |  |
| 25 | Masterwork Boots of the Tiger (10270, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 26 | Supreme Shoes of the Tiger (15435, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 27 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 17.9 |  |  |  | 17.9 | 17.1 | 18.1 | top |  |
| 28 | Furbolg Berserker's Boots (287033) | 17.9 |  |  |  | 17.9 | 14.9 | 17.1 | top, guide |  |
| 29 | Dunestalker's Boots (20715) | 17.5 |  |  |  | 17.5 | 16.7 | 17.9 | top |  |
| 31 | Battlechaser's Greaves (12555) | 17.3 |  |  |  | 17.3 | 16.5 | 17.5 | top |  |
| 32 | Exalted Sabatons of the Tiger (14978, suffix 707) | 17.3 |  |  |  | 17.3 | 16.5 | 17.5 | top |  |
| 47 | Sabatons of Glory (280906) | 14.7 |  |  | 1.6 | 16.3 | 13.9 | 15.7 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 48 | Beaststalker's Boots (16675) | 12.6 |  |  | 3.1 | 15.7 | 15.0 | 16.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Defiler's Leather Boots (20186) | 12.2 |  |  | 3.5 | 15.7 | 15.1 | 15.9 | set partner |  |
| 52 | Greaves of Withering Despair (22240) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | guide |  |
| 53 | Legionstriders (278266) | 15.6 |  |  |  | 15.6 | 15.1 | 15.7 | conditional |  |
| 54 | Lavawalker Greaves (13527) | 9.5 |  |  |  | 9.5 | 15.6 | 8.2 | guide |  |
| 64 | Flickerstep Treads (278937) | 14.8 |  |  |  | 14.8 | 14.3 | 14.9 | conditional |  |
| 66 | Sabatons of Glory (273951) | 12.8 |  |  | 1.6 | 14.4 | 12.3 | 13.8 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 76 | Imperial Plate Boots (12426) | 8.8 |  |  | 5.0 | 13.8 | 13.5 | 13.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 86 | Defiler's Chain Greaves (20154) | 9.0 |  |  | 3.5 | 12.5 | 12.0 | 12.8 | set partner |  |
| 89 | Boots of Valor (16734) | 9.1 |  |  | 3.3 | 12.4 | 12.0 | 12.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Cadaverous Walkers (14641) | 7.5 |  |  | 1.8 | 9.3 | 9.1 | 9.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Defias Enforcer's Prowlers (287021) | 8.7 |  |  |  | 8.7 | 8.4 | 8.8 | unvalued: set not in the sim |  |
| 138 | Lightforge Boots (16725) | 7.4 |  |  |  | 7.4 | 7.2 | 7.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Boots of Elements (16670) | 5.4 |  |  |  | 5.4 | 5.1 | 5.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Boots (16715) | 0.0 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | The Postmaster's Treads (13391) | 0.0 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 183 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 201 | Magister's Boots (16682) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Sandals (16691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Dreadmist Sandals (16704) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 232 | Footwraps of the Fallen Watch (278254) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 239 | Snowrunners (278656) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 241 | Footpads of Final Judgment (278976) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## finger (39 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 24.0 |  |  |  | 24.0 | 43.5 | 20.4 | top, current |  |
| 2 | Gloomrunner's Ring (278426) | 12.3 |  |  |  | 12.3 | 30.9 | 8.9 | top |  |
| 3 | Ring of Last Light (278311) | 21.7 |  |  |  | 21.7 | 30.7 | 19.9 | top, current |  |
| 4 | Don Julio's Band (19325) | 18.6 |  |  |  | 18.6 | 30.2 | 16.3 | top, guide |  |
| 5 | Warden's Signet of Ferocity (275981) | 13.9 |  |  |  | 13.9 | 26.2 | 11.5 | top, guide |  |
| 6 | Watcher's Signet of Ferocity (275976) | 12.3 |  |  |  | 12.3 | 24.7 | 10.0 | top |  |
| 7 | Cutthroat's Signet (272408) | 11.4 |  |  |  | 11.4 | 23.6 | 9.2 | top, guide |  |
| 8 | Loop of Lingering Echoes (278433) | 23.1 |  |  |  | 23.1 | 21.8 | 23.2 | top, conditional |  |
| 9 | Tracker's Signet of Ferocity (275972) | 10.5 |  |  |  | 10.5 | 22.9 | 8.1 | top |  |
| 10 | Blackstone Ring (17713) | 9.2 |  |  |  | 9.2 | 21.7 | 6.8 | top, guide |  |
| 11 | Initiate's Signet of Ferocity (275968) | 9.2 |  |  |  | 9.2 | 21.7 | 6.8 | top |  |
| 12 | Tarnished Elven Ring (18500) | 9.0 |  |  |  | 9.0 | 21.4 | 6.8 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 3.9 |  |  |  | 3.9 | 20.4 | 0.7 | top, conditional |  |
| 14 | Signet of Darkhallow (278981) | 3.9 |  |  |  | 3.9 | 19.0 | 1.0 | top |  |
| 15 | Band of the Better Half (284716) | 19.0 |  |  |  | 19.0 | 15.6 | 18.1 | top |  |
| 16 | Signet of the Soulless Rider (284102) | 10.9 |  |  | 1.0 | 11.9 | 17.9 | 10.7 | top |  |
| 17 | Venomvessel Ring (280015) | 3.3 |  |  |  | 3.3 | 17.2 | 0.6 | top, guide |  |
| 18 | The Uncertain Circle (278945) | 17.2 |  |  |  | 17.2 | 14.3 | 16.8 | top |  |
| 19 | Ring of Demonic Guile (18314) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top, guide |  |
| 20 | Rune Band of Wizardry (22339) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top, guide |  |
| 21 | Channeler's Ring (272406) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top |  |
| 22 | Engraved Band (260219) | 15.0 |  |  |  | 15.0 | 14.3 | 15.1 | top, guide |  |
| 23 | Painweaver Band (13098) | 15.0 |  |  |  | 15.0 | 14.0 | 15.1 | top, guide |  |
| 24 | Legionnaire's Band (19510) | 14.7 |  |  |  | 14.7 | 14.1 | 14.9 | top |  |
| 25 | Opal Ring of the Tiger (11980, suffix 699) | 14.0 |  |  |  | 14.0 | 13.4 | 14.3 | top |  |
| 26 | Prismatic Band of the Tiger (12017, suffix 698) | 13.4 |  |  |  | 13.4 | 12.8 | 13.6 | top |  |
| 27 | Ring of Violet Diamonds (278921) | 13.2 |  |  |  | 13.2 | 10.4 | 12.3 | top |  |
| 28 | Peridot Circle of the Tiger (11979, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 29 | Vermilion Band of the Tiger (11992, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 30 | Granite Ring of the Tiger (12005, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 31 | Jungle Ring of the Tiger (12016, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 32 | Queen Guard's Royal Seal (284282) | 12.2 |  |  |  | 12.2 | 11.7 | 12.4 | top |  |
| 33 | Drakeclaw Band of the Tiger (10795, suffix 695) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top |  |
| 34 | Legionnaire's Band (19511) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top |  |
| 35 | Magma Forged Band (22255) | 11.9 |  |  |  | 11.9 | 11.4 | 12.2 | top, guide |  |
| 37 | Myrmidon's Signet (2246) | 11.6 |  |  |  | 11.6 | 11.1 | 11.8 | guide |  |
| 63 | Band of the Ogre King (18522) | 9.4 |  |  |  | 9.4 | 9.1 | 9.5 | guide |  |
| 94 | The Postmaster's Seal (13392) | 0.0 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 111 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Justice (11815) | 3.7 | 16.8 |  |  | 20.5 | 20.4 | 20.6 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | -0.1 | 20.0 |  |  | 19.9 | 20.0 | 19.9 | top, current | yes |
| 3 | Darkmoon Card: Maelstrom (19289) | 0.0 | 18.9 |  |  | 18.9 | 18.9 | 18.9 | top, guide |  |
| 4 | Prism of Duality (278304) | 3.6 |  |  |  | 3.6 | 18.8 | 0.7 | top, conditional |  |
| 5 | Left Tusk of Umbrinoth (278990) | 3.3 |  |  |  | 3.3 | 17.2 | 0.6 | top, conditional |  |
| 6 | Blackhand's Breadth (13965) | 11.2 | 5.7 |  |  | 16.9 | 16.1 | 17.1 | top, guide |  |
| 7 | Smolderweb's Eye (13213) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 6.4 |  |  |  | 6.4 | 15.2 | 4.8 | top, guide |  |
| 9 | Cannonball Runner (13382) | 1.5 | 4.4 |  |  | 5.9 | 12.2 | 4.7 | top, guide |  |
| 10 | Behemoth Bones (280065) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | top |  |
| 11 | Counterattack Lodestone (18537) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top, guide |  |
| 12 | The Hanging Thread (278939) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, conditional |  |
| 14 | Lucky Shovelnose Tuft (280060) | 7.4 |  |  |  | 7.4 | 7.2 | 7.4 | top, guide |  |
| 15 | Vigilance Charm (18370) | 6.7 |  |  |  | 6.7 | 6.5 | 6.8 | top, guide |  |
| 16 | Inverted Stopwatch (278975) | 6.7 |  |  |  | 6.7 | 5.8 | 4.3 | top |  |
| 17 | Adaptive Combat Assistant (272437) | 6.3 | 0.3 |  |  | 6.6 | 3.8 | 5.7 | top |  |
| 18 | Right Tusk of Umbrinoth (280573) | 6.3 |  |  |  | 6.3 | 3.6 | 5.4 | top, conditional |  |
| 19 | Jewel of the Guard Captain (270225) | 5.6 |  |  |  | 5.6 | 5.2 | 5.7 | top, conditional |  |
| 20 | Thaelemaches' Talisman (276337) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top, guide |  |
| 21 | Scalding Flamehoof (280074) | 5.1 |  |  |  | 5.1 | 4.9 | 5.2 | top, guide |  |
| 22 | Winds of Tanaris (286556) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 23 | Bolt's Charged Eyeball (280032) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top, conditional |  |
| 24 | Flamebreak Talisman (280071) | -0.1 | 3.5 |  |  | 3.4 | 3.5 | 3.4 | conditional |  |
| 25 | Smokey's Lighter (13171) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | conditional |  |
| 30 | Golden Banana (270226) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | conditional |  |
| 36 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Second Wind (11819) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 47 | Briarwood Reed (12930) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 49 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 106 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 108 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Draconic Infused Emblem (22268) | -0.1 |  |  |  | -0.1 | -0.0 | -0.1 | conditional |  |
| 118 | Hyper-Radiant Flame Reflector (18638) | -0.1 |  |  |  | -0.1 | -0.0 | -0.2 | unvalued: unmodelled use |  |

## mainhand (81 of 1663 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drazhuul, Harvester of Empires (278678) | 21.6 |  | 4.7 |  | 26.3 | 46.0 | 22.5 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 19.5 | 18.7 |  |  | 38.2 | 37.6 | 38.3 | top, top two-hand, current |  |
| 3 | Temerabor, Greatsword of Reckoning (278478) | 26.3 |  | 10.5 |  | 36.8 | 35.8 | 37.0 | top, top two-hand |  |
| 4 | Destiny (647) | 6.7 | 81.4 | -51.4 |  | 36.8 | 36.5 | 36.8 | top, top two-hand, guide |  |
| 5 | Hexcalibur (278661) | 18.9 |  | 1.3 |  | 20.2 | 19.5 | 20.2 | top, top two-hand |  |
| 6 | Strataspike (278614) | 26.3 |  | -14.7 |  | 11.5 | 9.9 | 12.1 | top, top two-hand |  |
| 7 | Blackmaw Chopper (278669) | 23.7 |  | -39.9 |  | -16.2 | 1.8 | -19.2 | top, top two-hand |  |
| 8 | Blackblade of Shahram (12592) | 0.0 | 32.5 | -31.6 |  | 0.9 | 0.9 | 0.9 | top, top two-hand, guide |  |
| 9 | Arcanite Champion (12790) | 0.0 | 69.1 | -70.1 |  | -1.0 | -1.0 | -1.0 | top, top two-hand |  |
| 10 | Abysswalker Greathammer (280206) | 18.2 | 18.8 | -42.7 |  | -5.8 | -6.4 | -5.7 | top, top two-hand, conditional |  |
| 11 | Demonshear (13348) | 0.0 | 20.2 | -33.6 |  | -13.4 | -13.4 | -13.4 | top, top two-hand |  |
| 12 | Runeblade of Baron Rivendare (13505) | 0.0 |  | -21.1 |  | -21.1 | -21.1 | -21.1 | top, guide |  |
| 13 | Warblade of Caer Darrow (13982) | 0.0 | 51.2 | -74.4 |  | -23.3 | -23.3 | -23.3 | top |  |
| 14 | Worldspine Maul (278427) | 26.0 |  | -52.3 |  | -26.3 | -27.6 | -26.1 | top |  |
| 15 | Dreampiercer (278202) | 14.8 |  | -50.7 |  | -35.9 | -36.4 | -35.8 | top |  |
| 16 | The Blackrock Slicer (13285) | 0.0 | 32.7 | -73.0 |  | -40.3 | -40.3 | -40.3 | top |  |
| 17 | Brain Hacker (1263) | 11.2 | 21.7 | -81.1 |  | -48.1 | -49.0 | -48.0 | top, guide |  |
| 18 | Arcanite Reaper (12784) | 19.3 |  | -68.1 |  | -48.8 | -49.4 | -48.7 | top |  |
| 19 | Forest Defender's Axe (279260) | 12.1 |  | -67.1 |  | -55.0 | -55.4 | -54.9 | top, guide |  |
| 20 | Relentless Scythe (13163) | 24.6 |  | -80.9 |  | -56.3 | -59.6 | -56.9 | top, guide |  |
| 21 | Dragonblood Greatsword (282085) | 9.4 |  | -66.3 |  | -56.8 | -57.2 | -56.8 | top |  |
| 22 | Blackhand Doomsaw (12583) | 0.0 | 35.5 | -92.5 |  | -57.0 | -57.0 | -57.0 | top |  |
| 23 | Flameslash Crescent (280056) | 28.5 |  | -104.0 |  | -75.5 | -57.8 | -79.0 | guide |  |
| 25 | Barbarous Blade (18520) | 26.8 |  | -88.5 |  | -61.7 | -63.1 | -61.5 | guide |  |
| 26 | The Unstoppable Force (19323) | 34.6 |  | -98.3 |  | -63.7 | -65.8 | -63.4 | guide: unmodelled chance on hit |  |
| 27 | Ice Barbed Spear (19106) | 21.4 |  | -85.6 |  | -64.2 | -65.2 | -63.8 | guide |  |
| 35 | Hammer of the Titans (12796) | 10.1 |  | -93.5 |  | -83.4 | -83.7 | -83.3 | unvalued: unmodelled chance on hit |  |
| 37 | Treant's Bane (18538) | 29.2 | 22.8 | -137.7 |  | -85.7 | -87.6 | -85.4 | conditional |  |
| 45 | Stoneslayer (9418) | 0.0 |  | -95.2 |  | -95.2 | -95.2 | -95.2 | unvalued: unmodelled chance on hit |  |
| 67 | Truesilver Champion (7960) | 0.0 |  | -117.2 |  | -117.2 | -117.2 | -117.2 | unvalued: unmodelled chance on hit |  |
| 78 | Darkspear (12802) | 0.0 |  | -129.9 |  | -129.9 | -129.9 | -129.9 | unvalued: unmodelled chance on hit |  |
| 79 | Blight (7959) | 0.0 |  | -130.2 |  | -130.2 | -130.2 | -130.2 | unvalued: unmodelled chance on hit |  |
| 85 | Dark Iron Pulverizer (11608) | 0.0 |  | -132.6 |  | -132.6 | -132.6 | -132.6 | unvalued: unmodelled chance on hit |  |
| 87 | Bonecrusher (18420) | 28.7 |  | -162.9 |  | -134.2 | -135.6 | -134.0 | conditional |  |
| 91 | Cannibal's Cleaver (286641) | 5.3 |  | -140.5 |  | -135.2 | -135.4 | -135.2 | conditional |  |
| 107 | Soulrip Staff (278229) | 22.4 |  | -171.8 |  | -149.4 | -151.1 | -149.2 | conditional |  |
| 117 | Princess Theradras' Scepter (17766) | 0.0 |  | -163.3 |  | -163.3 | -163.3 | -163.3 | unvalued: unmodelled chance on hit |  |
| 120 | Angerforge's Battle Axe (11816) | 14.8 | 18.3 | -198.5 |  | -165.4 | -165.9 | -165.3 | conditional |  |
| 122 | The Judge's Gavel (12528) | 0.0 |  | -170.7 |  | -170.7 | -170.7 | -170.7 | unvalued: unmodelled chance on hit |  |
| 124 | Sprinter's Sword (18410) | 0.0 |  | -173.3 |  | -173.3 | -173.3 | -173.3 | unvalued: unmodelled chance on hit |  |
| 128 | Smoldering Claw (12243) | -0.1 |  | -176.2 |  | -176.2 | -176.2 | -176.3 | unvalued: unmodelled chance on hit |  |
| 133 | Bleakwood Hew (12769) | 7.4 |  | -194.6 |  | -187.1 | -187.4 | -187.1 | unvalued: unmodelled chance on hit |  |
| 137 | Dark Iron Sunderer (11607) | 0.0 |  | -194.3 |  | -194.3 | -194.3 | -194.3 | unvalued: unmodelled chance on hit |  |
| 140 | Enchanted Azsharite Felbane Staff (10698) | 12.5 |  | -209.4 |  | -196.9 | -197.3 | -196.9 | unvalued: unmodelled use |  |
| 154 | Spire of the Stoneshaper (12532) | 0.0 |  | -217.3 |  | -217.3 | -217.3 | -217.3 | unvalued: unmodelled use |  |
| 173 | Yjn'raathma, Sword of the Still Wind (278224) | 7.5 | 10.8 | -290.4 |  | -272.1 | -258.4 | -274.6 | top one-hand, conditional |  |
| 174 | Teebu's Blazing Longsword (1728) | 0.0 | 18.6 | -277.0 |  | -258.5 | -258.5 | -258.5 | top one-hand |  |
| 175 | Deathbringer (17068) | 0.0 | 17.8 | -281.1 |  | -263.3 | -263.3 | -263.3 | top one-hand |  |
| 179 | Vis'kag the Bloodletter (17075) | 0.0 | 13.0 | -290.1 |  | -277.0 | -277.0 | -277.0 | top one-hand |  |
| 181 | Quel'Shalla, the Perfect Darkness (276786) | 17.5 |  | -302.2 |  | -284.8 | -285.8 | -284.6 | top one-hand |  |
| 185 | Rumination (278218) | 7.5 |  | -299.0 |  | -291.5 | -291.7 | -291.4 | top one-hand |  |
| 188 | Thrash Blade (17705) | 0.0 | 56.5 | -349.8 |  | -293.3 | -293.3 | -293.3 | top one-hand |  |
| 190 | Dal'Rend's Sacred Charge (12940) | 13.9 |  | -317.0 | 7.8 | -295.3 | -296.3 | -295.2 | top one-hand |  |
| 191 | Dreadmire Hatchet (278227) | 8.1 |  | -303.6 |  | -295.6 | -295.8 | -295.5 | top one-hand, conditional |  |
| 192 | Sonya's Darkened Glaive (269027) | 0.0 |  | -297.5 |  | -297.5 | -297.5 | -297.5 | top one-hand |  |
| 199 | Deepscar Knucklebreaker (278555) | 11.2 |  | -326.3 |  | -315.1 | -315.7 | -315.0 | conditional |  |
| 200 | Blade of Senseless Slaughter (284101) | 9.8 |  | -327.1 | 1.0 | -316.3 | -316.7 | -316.2 | set partner |  |
| 216 | Demonfork (12621) | 0.0 |  | -346.2 |  | -346.2 | -346.2 | -346.2 | unvalued: unmodelled chance on hit |  |
| 221 | Fiendish Machete (18310) | 8.6 |  | -363.2 |  | -354.6 | -355.0 | -354.5 | conditional |  |
| 227 | Argent Avenger (13246) | 4.4 | 9.9 | -372.8 |  | -358.5 | -358.7 | -358.5 | conditional |  |
| 242 | Lightcrest Hammer (276419) | 0.0 | 21.7 | -396.5 |  | -374.8 | -374.8 | -374.8 | conditional |  |
| 262 | Beastbreaker (278222) | 5.6 |  | -391.3 |  | -385.7 | -385.9 | -385.7 | conditional |  |
| 268 | Eventide Blade (278221) | 11.2 |  | -400.6 |  | -389.4 | -390.2 | -389.2 | conditional |  |
| 272 | Wraith Scythe (11920) | 0.0 | 9.8 | -402.0 |  | -392.2 | -392.2 | -392.2 | conditional |  |
| 274 | Serenity (12781) | 0.0 |  | -395.3 |  | -395.3 | -395.3 | -395.3 | unvalued: unmodelled chance on hit |  |
| 279 | Enchanted Azsharite Felbane Sword (10696) | 5.6 |  | -406.3 |  | -400.7 | -400.9 | -400.7 | conditional |  |
| 282 | Bandalar's Grasp (278209) | 3.3 |  | -419.0 |  | -415.8 | -401.8 | -418.4 | conditional |  |
| 293 | Hedgecutter (18498) | 3.4 | 4.0 | -414.7 |  | -407.3 | -407.5 | -407.3 | conditional |  |
| 309 | Silent Fang (13953) | 0.0 |  | -421.5 |  | -421.5 | -421.5 | -421.5 | unvalued: unmodelled chance on hit |  |
| 310 | Eskhandar's Right Claw (18203) | 0.0 | 8.9 | -434.4 | 3.6 | -421.8 | -421.8 | -421.8 | set partner |  |
| 311 | Jang'thraze the Protector (9380) | 0.0 |  | -422.2 |  | -422.2 | -422.2 | -422.2 | unvalued: unmodelled use, chance on hit |  |
| 312 | Jang'thraze the Protector (11086) | 0.0 |  | -422.2 |  | -422.2 | -422.2 | -422.2 | unvalued: unmodelled use, chance on hit |  |
| 323 | The Tangleclaw (278668) | 0.3 |  | -432.6 |  | -432.3 | -432.4 | -432.3 | conditional |  |
| 339 | Fist of the Damned (10804) | 0.0 |  | -444.5 |  | -444.5 | -444.5 | -444.5 | unvalued: unmodelled chance on hit |  |
| 340 | Secare'alas, Edge of Shattering Skies (278461) | 3.9 | 8.3 | -473.2 |  | -461.0 | -444.5 | -464.2 | conditional |  |
| 349 | Fist of Stone (17733) | 0.0 |  | -453.8 |  | -453.8 | -453.8 | -453.8 | unvalued: unmodelled chance on hit |  |
| 350 | Fist of Stone (17943) | 0.0 |  | -453.8 |  | -453.8 | -453.8 | -453.8 | unvalued: unmodelled chance on hit |  |
| 352 | Hurd Smasher (13198) | 0.0 |  | -454.8 |  | -454.8 | -454.8 | -454.8 | unvalued: unmodelled chance on hit |  |
| 405 | Pip's Skinner (12709) | 6.2 |  | -527.5 |  | -521.3 | -521.5 | -521.3 | conditional |  |
| 406 | Enchanted Azsharite Felbane Dagger (10697) | 5.6 |  | -527.3 |  | -521.7 | -521.9 | -521.6 | unvalued: unmodelled use |  |
| 414 | Julie's Dagger (6660) | 0.0 |  | -538.4 |  | -538.4 | -538.4 | -538.4 | unvalued: unmodelled chance on hit |  |

## offhand (46 of 1704 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Yjn'raathma, Sword of the Still Wind (278224) | 7.5 |  |  |  | 7.5 | 21.2 | 5.0 | top, top one-hand, conditional |  |
| 2 | Ironwood Blade (279259) | 8.4 |  |  |  | 8.4 | 20.9 | 6.0 | top, top one-hand |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 3.9 |  |  |  | 3.9 | 20.4 | 0.7 | top, top one-hand, conditional |  |
| 4 | Greenhammer (279261) | 7.8 |  |  |  | 7.8 | 20.2 | 5.5 | top, top one-hand |  |
| 5 | Shadowblade (2163) | 6.0 |  |  |  | 6.0 | 18.5 | 3.7 | top, top one-hand |  |
| 6 | Quel'Shalla, the Perfect Darkness (276786) | 17.5 |  |  |  | 17.5 | 16.4 | 17.6 | top, top one-hand |  |
| 7 | Bandalar's Grasp (278209) | 3.3 |  |  |  | 3.3 | 17.2 | 0.6 | top, top one-hand, conditional |  |
| 8 | Observer's Shield (18485) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top, top shield |  |
| 9 | Crystalline Rampart (278658) | 3.0 |  |  |  | 3.0 | 15.7 | 0.6 | top, top shield |  |
| 10 | Stormwraith's Talon (278220) | 15.5 |  |  |  | 15.5 | 12.2 | 14.8 | top, top one-hand |  |
| 11 | Triumphant Shield of the Tiger (15687, suffix 699) | 14.0 |  |  |  | 14.0 | 13.4 | 14.3 | top, top shield |  |
| 12 | Eskhandar's Left Claw (18202) | 10.1 |  |  | 3.6 | 13.8 | 13.3 | 13.9 | top, top one-hand |  |
| 13 | Heartseeker (12783) | 13.6 |  |  |  | 13.6 | 12.6 | 13.8 | top, top one-hand |  |
| 14 | Mercurial Guard of the Tiger (10158, suffix 698) | 13.4 |  |  |  | 13.4 | 12.8 | 13.6 | top, top shield |  |
| 15 | Masterwork Shield of the Tiger (10271, suffix 698) | 13.4 |  |  |  | 13.4 | 12.8 | 13.6 | top, top shield |  |
| 16 | Hyperion Shield of the Tiger (10367, suffix 698) | 13.4 |  |  |  | 13.4 | 12.8 | 13.6 | top, top shield |  |
| 17 | Exalted Shield of the Tiger (14982, suffix 698) | 13.4 |  |  |  | 13.4 | 12.8 | 13.6 | top, top shield |  |
| 18 | Assassination Blade (13036) | 13.2 |  |  |  | 13.2 | 12.3 | 13.4 | top, top one-hand |  |
| 19 | The Jaw Breaker (22322) | 13.1 |  |  |  | 13.1 | 12.2 | 13.2 | top, top one-hand |  |
| 20 | Demon Guard of the Tiger (10366, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top, top shield |  |
| 21 | Impenetrable Wall of the Tiger (15667, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top, top shield |  |
| 22 | Magnificent Guard of the Tiger (15675, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top, top shield |  |
| 23 | Heroic Guard of the Tiger (15887, suffix 696) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top, top shield |  |
| 24 | Lefty's Brass Knuckle (22317) | 12.6 |  |  |  | 12.6 | 12.0 | 12.9 | top, top one-hand |  |
| 25 | Ornate Shield of the Tiger (10362, suffix 695) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top |  |
| 26 | Engraved Wall of the Tiger (10363, suffix 695) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top |  |
| 28 | Emerald Shield of the Tiger (10365, suffix 695) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top, top shield |  |
| 29 | Glorious Shield of the Tiger (14973, suffix 695) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top |  |
| 30 | Sacred Glade Talwar (278447) | 12.2 |  |  |  | 12.2 | 11.6 | 12.3 | top one-hand |  |
| 32 | Tooth of the Matriarch (280021) | 11.6 |  |  |  | 11.6 | 10.9 | 11.9 | top one-hand |  |
| 39 | Mirah's Song (15806) | 11.5 |  |  |  | 11.5 | 11.0 | 11.7 | top one-hand |  |
| 43 | Deepscar Knucklebreaker (278555) | 11.2 |  |  |  | 11.2 | 10.6 | 11.3 | conditional |  |
| 71 | Fiendish Machete (18310) | 8.6 |  |  |  | 8.6 | 8.3 | 8.7 | conditional |  |
| 82 | Dreadmire Hatchet (278227) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | conditional |  |
| 88 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | set partner |  |
| 113 | Enchanted Azsharite Felbane Dagger (10697) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | unvalued: unmodelled use |  |
| 117 | Beastbreaker (278222) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | conditional |  |
| 135 | Argent Avenger (13246) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | conditional |  |
| 148 | Hedgecutter (18498) | 3.4 |  |  |  | 3.4 | 3.3 | 3.4 | conditional |  |
| 163 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 167 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 170 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 178 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 183 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Draconian Aegis of the Legion (22336) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 226 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## ranged (26 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 7.6 |  |  |  | 7.6 | 21.5 | 5.0 | top, current |  |
| 2 | Wraithfang Knives (278260) | 6.4 |  |  |  | 6.4 | 20.3 | 3.8 | top |  |
| 3 | Satyr's Bow (18323) | 4.2 |  |  |  | 4.2 | 16.9 | 1.8 | top, guide |  |
| 4 | Blackcrow (12651) | 4.5 |  |  |  | 4.5 | 15.8 | 2.4 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 5.9 |  |  |  | 5.9 | 12.1 | 4.7 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 9.8 |  |  |  | 9.8 | 9.2 | 10.0 | top, guide |  |
| 7 | Bloodseeker (19107) | 9.6 |  |  |  | 9.6 | 9.2 | 9.8 | top, guide |  |
| 8 | Dragonslayer's Javelin (228165) | 9.3 |  |  |  | 9.3 | 8.8 | 9.4 | top |  |
| 9 | Truesight Rifle (280083) | 8.1 |  |  |  | 8.1 | 7.6 | 8.2 | top, guide |  |
| 10 | Archstrike Bow of the Tiger (15289, suffix 684) | 7.7 |  |  |  | 7.7 | 7.3 | 7.8 | top |  |
| 11 | Hawkeye Bow of the Tiger (15296, suffix 683) | 7.1 |  |  |  | 7.1 | 6.7 | 7.2 | top |  |
| 12 | Guttbuster (13139) | 6.8 |  |  |  | 6.8 | 6.5 | 7.0 | top |  |
| 13 | Riphook (12653) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | top |  |
| 14 | Ancient Bone Bow (18680) | 6.6 |  |  |  | 6.6 | 6.3 | 6.8 | top |  |
| 15 | Assassin's Throwing Axe (21135) | 6.6 |  |  |  | 6.6 | 6.3 | 6.8 | top |  |
| 16 | Escape Plan (287026) | 6.6 |  |  |  | 6.6 | 6.3 | 6.8 | top |  |
| 17 | Starlight Throwing Knives (278540) | 6.7 |  |  |  | 6.7 | 6.5 | 6.8 | top |  |
| 18 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.4 |  |  |  | 6.4 | 6.1 | 6.5 | top |  |
| 19 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.4 |  |  |  | 6.4 | 6.1 | 6.5 | top |  |
| 20 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.4 |  |  |  | 6.4 | 6.1 | 6.5 | top |  |
| 21 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.4 |  |  |  | 6.4 | 6.1 | 6.5 | top |  |
| 22 | Vicious Throwing Stars (270106) | 6.4 |  |  |  | 6.4 | 6.1 | 6.5 | top |  |
| 23 | Crystal Slugthrower (20722) | 6.2 |  |  |  | 6.2 | 6.0 | 6.3 | top |  |
| 24 | Eaglehorn Long Bow (13023) | 6.0 |  |  |  | 6.0 | 5.7 | 6.2 | top |  |
| 25 | Flightblade Throwing Axe (13173) | 6.1 |  |  |  | 6.1 | 5.9 | 6.1 | top |  |
| 41 | Gorewood Bow (16996) | 3.2 |  |  |  | 3.2 | 3.0 | 3.2 | guide |  |

