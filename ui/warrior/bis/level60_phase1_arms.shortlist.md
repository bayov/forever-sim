# Shortlist: arms

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `41eb8d81d18373d24ab1`, in 3m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.7% (below 8% hit).

Final set: hit 7.7% (below 8% hit).

Weights per point (the six largest):

- current: Crit 11.5125, Expertise 5.9894, MeleeHaste 4.4540, Hit 2.3060, Strength 0.6944, Agility 0.6130
- below 8% hit: Hit 16.2959, Crit 10.8980, MeleeHaste 4.4899, Expertise 4.4716, Strength 0.6701, Agility 0.5612
- above 8% hit: Crit 11.5372, Expertise 6.8072, MeleeHaste 5.1739, Strength 0.6970, Agility 0.6389, Hit 0.3917

## head (46 of 2022 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 40.1 |  |  |  | 40.1 | 66.4 | 36.4 | top, guide |  |
| 2 | Thaloruun, Crown of the Wild King (278488) | 55.0 |  |  |  | 55.0 | 50.8 | 56.4 | top, current | yes |
| 3 | Hood of Fractured Halls (278972) | 31.5 |  |  |  | 31.5 | 53.7 | 28.8 | top |  |
| 4 | Mask of the Unforgiven (13404) | 16.1 |  |  |  | 16.1 | 43.5 | 12.3 | top, guide |  |
| 5 | Helm of Glory (280904) | 37.5 |  |  | 3.9 | 41.4 | 39.9 | 42.3 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 6 | Mask of Festering Madness (278237) | 26.4 |  |  |  | 26.4 | 41.5 | 24.8 | top |  |
| 7 | Stalwart Helm (250599) | 12.9 |  |  |  | 12.9 | 40.6 | 9.1 | top, guide |  |
| 8 | Scarlet Executioner's Guise (284086) | 20.1 |  |  |  | 20.1 | 40.5 | 17.3 | top |  |
| 9 | Crown of the Crescent Hunt (278302) | 22.6 |  |  |  | 22.6 | 39.1 | 21.0 | top |  |
| 10 | Greathelm of the Colossus (278258) | 25.2 |  |  |  | 25.2 | 38.4 | 23.4 | top |  |
| 11 | Eye of Rend (12587) | 28.8 |  |  |  | 28.8 | 34.5 | 28.0 | top, guide |  |
| 12 | Helm of the Executioner (22411) | 13.9 |  |  |  | 13.9 | 34.5 | 11.0 | top |  |
| 13 | Outlaw's Collar (279253) | 30.1 |  |  |  | 30.1 | 28.1 | 30.7 | top |  |
| 14 | Starsong Circlet (278457) | 4.6 |  |  |  | 4.6 | 29.6 | 1.0 | top |  |
| 15 | Crown of Heroism (226860) | 24.7 |  |  | 3.1 | 27.8 | 26.7 | 27.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Ragefury Eyepatch (11735) | 27.2 |  |  |  | 27.2 | 25.8 | 27.3 | top |  |
| 17 | Crown of the Blackmaw (278960) | 26.1 |  |  |  | 26.1 | 25.0 | 26.2 | top |  |
| 18 | Exalted Helmet of the Tiger (14979, suffix 723) | 24.8 |  |  |  | 24.8 | 23.4 | 25.4 | top |  |
| 19 | Supreme Crown of the Tiger (15439, suffix 723) | 24.8 |  |  |  | 24.8 | 23.4 | 25.4 | top |  |
| 20 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 24.8 |  |  |  | 24.8 | 23.4 | 25.4 | top |  |
| 21 | Black Dragonscale Helm (252605) | 24.4 |  |  |  | 24.4 | 22.7 | 25.0 | top |  |
| 22 | Moon Guard Warhelm (278524) | 24.4 |  |  |  | 24.4 | 23.4 | 24.5 | top, conditional |  |
| 23 | Crown of Tyranny (13359) | 24.4 |  |  |  | 24.4 | 23.3 | 24.4 | top |  |
| 27 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 23.5 |  |  |  | 23.5 | 22.2 | 24.0 | top |  |
| 29 | Commander's Helm of the Tiger (10379, suffix 720) | 23.5 |  |  |  | 23.5 | 22.2 | 24.0 | top |  |
| 30 | Hyperion Helm of the Tiger (10388, suffix 720) | 23.5 |  |  |  | 23.5 | 22.2 | 24.0 | top |  |
| 31 | Grand Crown of the Tiger (15193, suffix 720) | 23.5 |  |  |  | 23.5 | 22.2 | 24.0 | top |  |
| 42 | Greathelm of Glory (280910) | 19.6 |  |  | 1.8 | 21.4 | 19.0 | 22.5 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 61 | Shadowcraft Cap (16707) | 16.4 |  |  | 3.3 | 19.7 | 18.5 | 20.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Helm of Valor (16731) | 15.9 |  |  | 3.5 | 19.4 | 18.6 | 19.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Savage Gladiator Helm (11729) | 12.9 |  |  | 6.4 | 19.3 | 18.5 | 19.6 | set partner |  |
| 79 | Imperial Plate Helm (12427) | 12.5 |  |  | 5.0 | 17.5 | 17.1 | 17.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 82 | Defias Enforcer's Mask (287019) | 15.6 |  |  |  | 15.6 | 13.8 | 16.5 | unvalued: set not in the sim |  |
| 90 | Beaststalker's Cap (16677) | 12.3 |  |  | 3.3 | 15.5 | 14.5 | 16.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Faceguard of Heroism (226869) | 12.5 |  |  | 3.1 | 15.6 | 15.1 | 15.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 95 | Lightforge Helm (16727) | 14.0 |  |  | 0.1 | 14.1 | 13.4 | 14.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Helm of Wrath (16963) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 110 | Phantomspeaker Mask (278450) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | conditional |  |
| 141 | Wildheart Cowl (16720) | 4.2 |  |  | 3.3 | 7.4 | 7.3 | 7.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Coif of Elements (16667) | 4.9 |  |  | 0.1 | 5.0 | 4.8 | 5.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | The Postmaster's Band (13390) | 0.0 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 158 | Magister's Crown (16686) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Crown (16693) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Dreadmist Mask (16698) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 203 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (36 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 11.0 |  |  |  | 11.0 | 32.8 | 8.3 | top, conditional |  |
| 2 | Onyxia Tooth Pendant (18404) | 18.1 |  |  |  | 18.1 | 31.2 | 16.4 | top |  |
| 3 | Locket of Forbidden Love (279498) | 29.4 |  |  |  | 29.4 | 26.4 | 30.5 | top, current | yes |
| 4 | Skywarden Pendant (278298) | 16.0 |  |  |  | 16.0 | 29.0 | 14.5 | top |  |
| 5 | Gorget of Remorse (278475) | 19.5 |  |  |  | 19.5 | 24.5 | 19.5 | top |  |
| 6 | Beads of Ogre Might (22150) | 10.0 |  |  |  | 10.0 | 23.7 | 8.1 | top, guide |  |
| 7 | Riptide Pendant (278933) | 23.3 |  |  |  | 23.3 | 22.3 | 23.4 | top |  |
| 8 | Seed of Unreason (278271) | 23.1 |  |  |  | 23.1 | 22.1 | 23.2 | top |  |
| 9 | Eskhandar's Collar (18205) | 18.6 |  |  | 3.9 | 22.5 | 21.6 | 22.5 | top |  |
| 10 | Pendant of Celerity (22340) | 8.4 |  |  |  | 8.4 | 21.9 | 6.8 | top, guide |  |
| 11 | Star of Mystaria (12103) | 3.0 |  |  |  | 3.0 | 21.2 | 0.5 | top |  |
| 12 | Horn of Ve'han (275736) | 3.0 |  |  |  | 3.0 | 21.2 | 0.5 | top, guide |  |
| 13 | Sentimental Locket (276740) | 7.2 |  |  |  | 7.2 | 21.0 | 5.3 | top, guide |  |
| 14 | Mark of Fordring (15411) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top, guide |  |
| 15 | Amulet of the Darkmoon (19491) | 18.6 |  |  |  | 18.6 | 17.4 | 19.1 | top, guide |  |
| 16 | King's Covenant (278495) | 2.5 |  |  |  | 2.5 | 17.9 | 0.4 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 18 | Everstaring Abomination Eye (284097) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 19 | Great Bear's Mark (278323) | 14.3 |  |  |  | 14.3 | 12.5 | 15.2 | top |  |
| 20 | Prismatic Pendant of the Tiger (12048, suffix 698) | 13.8 |  |  |  | 13.8 | 13.0 | 14.1 | top |  |
| 21 | Vermilion Necklace of the Tiger (12027, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 22 | Granite Necklace of the Tiger (12036, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 23 | Jungle Necklace of the Tiger (12046, suffix 695) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top |  |
| 24 | Selenium Chain of the Tiger (12025, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 25 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 26 | Marble Necklace of the Tiger (12034, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 27 | Obsidian Pendant of the Tiger (12035, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 28 | Swamp Pendant of the Tiger (12045, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 29 | Shockseed Amulet (278546) | 11.8 |  |  |  | 11.8 | 11.1 | 11.7 | top |  |
| 37 | Imperial Jewel (11933) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | guide |  |
| 40 | Will of the Martyr (17044) | 9.6 |  |  |  | 9.6 | 9.3 | 9.7 | guide |  |
| 59 | Drakefire Amulet (16309) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | guide |  |
| 62 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 102 | Courier's Clasp (279833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 108 | Demon Worshipper's Necklace (287035) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (46 of 1780 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of Shattered Summits (278915) | 35.8 |  |  |  | 35.8 | 49.7 | 33.8 | top, current | yes |
| 2 | Deepburn Mantle (278946) | 15.0 |  |  |  | 15.0 | 35.3 | 12.1 | top |  |
| 3 | Auroral Epaulets (278607) | 4.8 |  |  |  | 4.8 | 34.2 | 0.8 | top |  |
| 4 | Shoulders of Glory (280903) | 27.2 |  |  | 3.9 | 31.0 | 28.4 | 32.2 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Thundercrest Pauldrons (278297) | 30.7 |  |  |  | 30.7 | 27.8 | 31.9 | top |  |
| 6 | Truestrike Shoulders (12927) | 11.2 |  |  |  | 11.2 | 31.9 | 8.3 | top, guide |  |
| 7 | Savage Gladiator Shoulders (277117) | 9.9 |  |  | 6.4 | 16.3 | 30.0 | 14.4 | top, guide |  |
| 8 | Hermit's Pauldron (275737) | 11.4 |  |  |  | 11.4 | 29.3 | 8.9 | top, guide |  |
| 9 | Shoulders of Glory (273946) | 23.9 |  |  | 3.9 | 27.8 | 25.4 | 28.9 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 10 | Darkspear Pauldrons (272105) | 28.1 |  |  |  | 28.1 | 26.1 | 28.8 | top |  |
| 11 | Darkspear Epaulets (272106) | 28.1 |  |  |  | 28.1 | 26.1 | 28.8 | top |  |
| 12 | Twin Fang Mantle (278660) | 22.9 |  |  |  | 22.9 | 28.7 | 22.4 | top |  |
| 13 | Spaulders of the King's Hunt (278410) | 14.2 |  |  |  | 14.2 | 28.6 | 12.6 | top, conditional |  |
| 14 | Wyrmhide Spaulders (12082) | 7.3 |  |  |  | 7.3 | 28.2 | 4.5 | top, guide |  |
| 15 | Defiler's Plate Spaulders (20212) | 22.9 |  |  | 3.8 | 26.7 | 25.4 | 27.2 | top |  |
| 16 | Spaulders of Lost Paths (278421) | 13.3 |  |  |  | 13.3 | 26.4 | 11.9 | top |  |
| 17 | Pit Lord Pauldrons (278613) | 24.9 |  |  |  | 24.9 | 21.9 | 26.2 | top |  |
| 18 | Mantle of Desire (278968) | 24.5 |  |  |  | 24.5 | 23.7 | 25.4 | top |  |
| 19 | Defiler's Leather Shoulders (20194) | 20.7 |  |  | 3.8 | 24.4 | 23.2 | 24.9 | top |  |
| 20 | Pauldrons of the Hollow God (278431) | 3.5 |  |  |  | 3.5 | 24.4 | 0.6 | top |  |
| 21 | Lightforge Spaulders (16729) | 11.4 |  |  | 0.1 | 11.5 | 23.6 | 9.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Drake Root Pauldrons (278394) | 23.0 |  |  |  | 23.0 | 21.7 | 23.5 | top |  |
| 23 | Defiler's Lamellar Spaulders (20184) | 22.9 |  |  |  | 22.9 | 21.6 | 23.4 | top |  |
| 26 | Black Dragonscale Shoulders (15051) | 12.9 |  |  | 8.9 | 21.7 | 21.3 | 21.8 | top |  |
| 27 | Pauldrons of Glory (280909) | 17.6 |  |  | 1.8 | 19.4 | 17.2 | 20.4 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 28 | Doomwarden Spaulders (278987) | 19.0 |  |  |  | 19.0 | 16.8 | 20.0 | top |  |
| 29 | Darkspear Spaulders (272108) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 30 | Spaulders of Heroism (226858) | 15.7 |  |  | 3.1 | 18.8 | 17.9 | 19.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 31 | Shadowcraft Spaulders (16708) | 13.9 |  |  | 3.3 | 17.2 | 18.9 | 17.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 18.3 |  |  |  | 18.3 | 17.2 | 18.7 | top |  |
| 33 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 18.3 |  |  |  | 18.3 | 17.2 | 18.7 | top |  |
| 37 | Dark Warder's Pauldrons (22241) | 18.1 |  |  |  | 18.1 | 16.9 | 18.5 | guide |  |
| 41 | Pauldrons of Heroism (226867) | 14.5 |  |  | 3.1 | 17.5 | 16.7 | 17.8 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 54 | Pauldrons of Glory (273950) | 14.4 |  |  | 1.8 | 16.2 | 14.5 | 17.0 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 55 | Spaulders of Valor (16733) | 13.2 |  |  | 3.5 | 16.7 | 15.9 | 16.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Defiler's Chain Pauldrons (20158) | 12.3 |  |  | 3.8 | 16.0 | 15.0 | 16.5 | set partner |  |
| 71 | Defias Enforcer's Shoulderpads (276741) | 14.8 |  |  |  | 14.8 | 14.1 | 14.8 | unvalued: set not in the sim |  |
| 90 | Imperial Plate Shoulders (12428) | 8.3 |  |  | 5.0 | 13.3 | 13.0 | 13.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 92 | Stormshroud Shoulders (15058) | 11.5 |  |  | 1.4 | 13.0 | 12.3 | 13.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 107 | Beaststalker's Mantle (16679) | 6.7 |  |  | 3.3 | 10.0 | 9.5 | 10.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Pauldrons of Elements (16669) | 3.6 |  |  | 0.1 | 3.7 | 3.6 | 3.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Wildheart Spaulders (16718) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Magister's Mantle (16689) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Devout Mantle (16695) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Dreadmist Mantle (16701) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (33 of 1115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 19.0 |  |  | 3.9 | 22.8 | 36.0 | 21.0 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 14.0 |  |  |  | 14.0 | 31.3 | 12.0 | top |  |
| 3 | Cloak of the Unerring (278412) | 17.7 |  |  |  | 17.7 | 30.9 | 16.0 | top |  |
| 4 | Howler's Furs (272414) | 11.3 |  |  |  | 11.3 | 25.0 | 9.4 | top, guide |  |
| 5 | Regent's Veil (278550) | 7.2 |  |  |  | 7.2 | 21.0 | 5.3 | top |  |
| 6 | Drape of the Black Thorn (278215) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 7 | Astral Veil (278539) | 2.5 |  |  |  | 2.5 | 17.9 | 0.4 | top |  |
| 8 | Phantom Commander Cloak (278259) | 17.3 |  |  |  | 17.3 | 16.0 | 17.9 | top |  |
| 9 | Cloak of the Verdant Conclave (278446) | 16.5 |  |  |  | 16.5 | 13.9 | 17.9 | top |  |
| 10 | Drape of the Black March (278917) | 17.3 |  |  |  | 17.3 | 16.3 | 17.3 | top |  |
| 11 | Decayer's Drape (278270) | 2.7 |  |  |  | 2.7 | 16.6 | 0.7 | top |  |
| 12 | Cloak of Flames (3475) | 2.3 |  |  |  | 2.3 | 16.4 | 0.4 | top |  |
| 13 | Arcanoweave Cloak (272411) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 14 | Stalwart Cloak (272415) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 15 | Cape of the Black Baron (13340) | 15.6 |  |  |  | 15.6 | 14.6 | 16.0 | top, guide |  |
| 16 | Shroud of Bygone Thrones (278514) | 14.4 |  |  |  | 14.4 | 13.5 | 14.7 | top |  |
| 17 | Deathguard's Cloak (20068) | 14.0 |  |  |  | 14.0 | 13.4 | 14.2 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 7.3 |  |  |  | 7.3 | 13.8 | 6.6 | top |  |
| 19 | Master's Cloak of the Tiger (10249, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 20 | Adventurer's Cape of the Tiger (10258, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 21 | Masterwork Cape of the Tiger (10267, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 22 | Supreme Cape of the Tiger (15437, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 23 | Blackveil Cape (11626) | 12.7 |  |  |  | 12.7 | 11.9 | 13.1 | top |  |
| 24 | Councillor's Cloak of the Tiger (10098, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 30 | Elegant Cloak of the Tiger (10212, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 32 | Engraved Cape of the Tiger (10231, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 33 | Celestial Cape of the Tiger (14313, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 35 | Eternal Cloak of the Tiger (14331, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 36 | Grand Cloak of the Tiger (15190, suffix 693) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top |  |
| 41 | Shroud of Domination (22337) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top, guide |  |
| 44 | Fel Cape (279269) | 11.5 |  |  |  | 11.5 | 10.9 | 11.5 | guide |  |
| 45 | Pale Moon Cloak (18734) | 6.9 |  |  |  | 6.9 | 10.9 | 6.4 | guide |  |
| 56 | Horseman's Unyielding Shroud (284100) | 8.7 |  |  | 1.0 | 9.7 | 9.4 | 9.7 | set partner |  |

## chest (50 of 2473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 34.5 |  |  |  | 34.5 | 58.8 | 32.6 | top |  |
| 2 | Vest of the Lightless Sky (278509) | 46.6 |  |  |  | 46.6 | 58.2 | 45.2 | top |  |
| 3 | Breastplate of Glory (280902) | 29.8 |  |  | 3.9 | 33.7 | 57.2 | 31.5 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Dynastic Breastplate (279486) | 36.9 |  |  |  | 36.9 | 53.6 | 34.5 | top |  |
| 5 | Warplate of Burden (278452) | 52.1 |  |  |  | 52.1 | 49.4 | 52.8 | top, current | yes |
| 6 | Dawn Armor (252483) | 36.5 |  |  |  | 36.5 | 48.0 | 35.6 | top, guide |  |
| 7 | Timbermaw Tunic (252484) | 45.5 |  |  |  | 45.5 | 43.1 | 46.0 | top, guide |  |
| 8 | Breastplate of Bloodthirst (12757) | 31.9 |  |  |  | 31.9 | 44.0 | 30.8 | top |  |
| 9 | Savage Gladiator Chain (11726) | 37.0 |  |  | 6.4 | 43.3 | 41.3 | 43.8 | top, guide |  |
| 10 | Breastplate of Heroism (226862) | 24.9 |  |  | 3.1 | 27.9 | 40.7 | 26.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Tunic of the Restless (278449) | 22.0 |  |  |  | 22.0 | 38.6 | 20.3 | top, conditional |  |
| 12 | Chestguard of Glory (280908) | 20.7 |  |  | 1.8 | 22.5 | 37.1 | 20.6 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Furbolg Rib Protector (280084) | 15.7 |  |  |  | 15.7 | 35.7 | 13.4 | top |  |
| 14 | Cuirass of the Broken Oath (278275) | 33.8 |  |  |  | 33.8 | 31.5 | 34.6 | top |  |
| 15 | Robe of Withered Boughs (278236) | 4.6 |  |  |  | 4.6 | 32.6 | 0.8 | top |  |
| 16 | Chain of the Dark Elder (278314) | 31.1 |  |  |  | 31.1 | 29.4 | 31.7 | top |  |
| 17 | Onyxia Scale Breastplate (15141) | 31.1 |  |  |  | 31.1 | 29.4 | 31.6 | top |  |
| 18 | Tombstone Breastplate (13944) | 31.4 |  |  |  | 31.4 | 29.8 | 31.4 | top, guide |  |
| 19 | Dreambound Husk (278429) | 30.9 |  |  |  | 30.9 | 29.4 | 31.3 | top |  |
| 20 | Shadowcraft Tunic (16721) | 17.8 |  |  | 3.3 | 21.1 | 30.9 | 20.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Ritualforged Breastplate (280210) | 16.9 |  |  |  | 16.9 | 30.4 | 15.0 | top |  |
| 22 | Ogre Forged Hauberk (18530) | 29.3 |  |  |  | 29.3 | 27.5 | 29.9 | top |  |
| 24 | Wildfang Chainmail (278544) | 16.4 |  |  |  | 16.4 | 29.2 | 15.1 | conditional |  |
| 25 | Burnished Pridescales (280073) | 13.4 |  |  |  | 13.4 | 27.0 | 11.5 | guide |  |
| 26 | Convergence Plate (278500) | 25.2 |  |  |  | 25.2 | 22.8 | 26.3 | top |  |
| 28 | Blightbark Hauberk (278251) | 3.7 |  |  |  | 3.7 | 26.1 | 0.6 | conditional |  |
| 32 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 24.8 |  |  |  | 24.8 | 23.4 | 25.4 | top |  |
| 34 | Hyperion Armor of the Tiger (10384, suffix 723) | 24.8 |  |  |  | 24.8 | 23.4 | 25.4 | top |  |
| 35 | Exalted Harness of the Tiger (14975, suffix 723) | 24.8 |  |  |  | 24.8 | 23.4 | 25.4 | top |  |
| 38 | Black Dragonscale Breastplate (15050) | 16.1 |  |  | 8.9 | 25.0 | 24.5 | 25.0 | top |  |
| 39 | Stormshroud Armor (15056) | 23.0 |  |  | 1.4 | 24.5 | 23.2 | 24.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Defias Enforcer's Chest (287020) | 23.2 |  |  |  | 23.2 | 21.7 | 23.8 | unvalued: set not in the sim |  |
| 50 | Chestguard of Heroism (226872) | 19.9 |  |  | 3.1 | 22.9 | 21.9 | 23.3 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 60 | Beaststalker's Tunic (16674) | 18.4 |  |  | 3.3 | 21.7 | 20.4 | 22.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Cadaverous Armor (14637) | 19.3 |  |  | 1.6 | 20.9 | 20.2 | 21.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 70 | Breastplate of Valor (16730) | 16.5 |  |  | 3.5 | 20.0 | 19.2 | 20.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Silithid Queen's Husk (286590) | 19.2 |  |  |  | 19.2 | 18.3 | 19.3 | conditional |  |
| 91 | Warhide Vest (278973) | 17.8 |  |  |  | 17.8 | 16.3 | 18.5 | conditional |  |
| 93 | Imperial Plate Chest (12422) | 12.5 |  |  | 5.0 | 17.5 | 17.1 | 17.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 106 | Lightforge Breastplate (16726) | 14.8 |  |  | 0.1 | 14.9 | 14.3 | 14.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Bloodmail Hauberk (14611) | 7.6 |  |  | 4.8 | 12.4 | 12.2 | 12.4 | set partner |  |
| 157 | Wildheart Vest (16706) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | The Postmaster's Tunic (13388) | 0.0 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 172 | Vest of Unshackled Beasts (278541) | 0.4 |  |  |  | 0.4 | 0.3 | 0.3 | conditional |  |
| 173 | Dreadmist Robe (16700) | 0.2 |  |  | 0.1 | 0.3 | 0.3 | 0.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Vest of Elements (16666) | 0.2 |  |  | 0.1 | 0.3 | 0.2 | 0.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 217 | Magister's Robes (16688) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Devout Robe (16690) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 280 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 1546 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 22.4 |  |  |  | 22.4 | 36.8 | 21.5 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 15.1 |  |  |  | 15.1 | 35.1 | 12.7 | top |  |
| 3 | Battleborn Armbraces (12936) | 13.8 |  |  |  | 13.8 | 27.2 | 11.9 | top, guide |  |
| 4 | Kindred Bands (278499) | 14.0 |  |  |  | 14.0 | 27.0 | 12.5 | top |  |
| 5 | Stillwind's Bindings (278502) | 11.5 |  |  |  | 11.5 | 24.7 | 10.0 | top |  |
| 6 | Bracers of Royal Authority (278549) | 17.1 |  |  |  | 17.1 | 23.6 | 16.2 | top |  |
| 7 | Armplates of Dominion (278685) | 22.6 |  |  |  | 22.6 | 20.3 | 23.5 | top |  |
| 8 | Bearclaw Bracers (278322) | 21.2 |  |  |  | 21.2 | 20.3 | 21.3 | top |  |
| 9 | Spike Crested Bracers (280061) | 8.5 |  |  |  | 8.5 | 20.9 | 6.8 | top, guide |  |
| 10 | Slashclaw Bracers (13211) | 6.6 |  |  |  | 6.6 | 20.2 | 4.9 | top |  |
| 11 | Forest Stalker's Bracers (19587) | 19.3 |  |  |  | 19.3 | 18.0 | 19.8 | top |  |
| 12 | Blackmist Armguards (12966) | 5.8 |  |  |  | 5.8 | 19.6 | 3.9 | top, guide |  |
| 13 | Gargantuan Wristguards (280010) | 8.3 |  |  |  | 8.3 | 19.2 | 6.8 | top, guide |  |
| 14 | Berserker Bracers (19578) | 18.1 |  |  |  | 18.1 | 17.2 | 18.4 | top |  |
| 15 | Forest Stalker's Bracers (19589) | 16.7 |  |  |  | 16.7 | 15.6 | 17.1 | top |  |
| 16 | Bracers of Borrowed Power (280211) | 16.6 |  |  |  | 16.6 | 15.8 | 16.9 | top |  |
| 17 | Vambraces of the Sadist (13400) | 16.4 |  |  |  | 16.4 | 15.6 | 16.4 | top, guide |  |
| 18 | Berserker Bracers (19580) | 16.1 |  |  |  | 16.1 | 15.3 | 16.3 | top |  |
| 19 | Moonwake Bands (278210) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 20 | Dreamsap Wristguards (278542) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 21 | Black Court Bindings (279047) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 22 | Time-Forgotten Bindings (287041) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 23 | Bands of the Abyss (278435) | 15.6 |  |  |  | 15.6 | 14.5 | 16.0 | top, conditional |  |
| 25 | Bracers of the Eclipse (18375) | 13.8 |  |  |  | 13.8 | 13.1 | 14.1 | top |  |
| 26 | Bracers of Heroism (226863) | 10.7 |  |  | 3.1 | 13.8 | 13.3 | 13.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 27 | Emberplate Armguards of the Tiger (11767, suffix 696) | 13.1 |  |  |  | 13.1 | 12.4 | 13.4 | top |  |
| 28 | Mighty Armsplints of the Tiger (10147, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 29 | Mercurial Bracers of the Tiger (10156, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 30 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 31 | Masterwork Bracers of the Tiger (10265, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 32 | Supreme Bracers of the Tiger (15436, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 33 | Triumphant Bracers of the Tiger (15679, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 36 | Beaststalker's Bindings (16681) | 9.2 |  |  | 3.3 | 12.5 | 11.7 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Bracers (16710) | 9.2 |  |  | 3.3 | 12.5 | 11.7 | 12.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Gordok Bracers of Power (18533) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 63 | Imperial Plate Bracers (12425) | 6.2 |  |  | 5.0 | 11.3 | 11.0 | 11.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 75 | Wristguards of Heroism (226865) | 7.4 |  |  | 3.1 | 10.5 | 10.1 | 10.6 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 76 | Bracers of Valor (16735) | 6.7 |  |  | 3.5 | 10.2 | 9.9 | 10.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Sky-Shorn Bracers (278473) | 9.2 |  |  |  | 9.2 | 8.4 | 9.6 | conditional |  |
| 91 | Lightforge Bracers (16722) | 8.6 |  |  | 0.1 | 8.7 | 8.3 | 8.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Bracers (16714) | 3.5 |  |  | 3.3 | 6.8 | 6.6 | 6.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Bindings of Elements (16671) | 0.7 |  |  | 0.1 | 0.8 | 5.0 | 0.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Magister's Bindings (16683) | 0.2 |  |  | 0.1 | 0.3 | 0.2 | 0.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Devout Bracers (16697) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Dreadmist Bracers (16703) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1912 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 29.3 |  |  |  | 29.3 | 43.6 | 27.3 | top |  |
| 2 | Grips of Fading Life (278239) | 35.3 |  |  |  | 35.3 | 33.8 | 35.4 | top, current | yes |
| 3 | Songwood Grasps (278941) | 8.7 |  |  |  | 8.7 | 35.2 | 5.9 | top |  |
| 4 | Gloves of Stolen Divinity (280209) | 34.0 |  |  |  | 34.0 | 32.0 | 34.7 | top |  |
| 5 | Gloves of Bitter Service (278464) | 20.5 |  |  |  | 20.5 | 34.2 | 19.1 | top |  |
| 6 | Talons of the Iron Raven (279503) | 32.0 |  |  |  | 32.0 | 28.0 | 33.9 | top |  |
| 7 | Gauntlets of Glory (280899) | 27.6 |  |  | 3.9 | 31.4 | 28.5 | 32.8 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Godhunter Grips (278390) | 25.3 |  |  |  | 25.3 | 30.9 | 24.9 | top, conditional |  |
| 9 | Legionmaster's Handgrips (278988) | 14.6 |  |  |  | 14.6 | 30.7 | 12.3 | top |  |
| 10 | Voone's Vice Grips (13963) | 9.0 |  |  |  | 9.0 | 29.5 | 6.3 | top, guide |  |
| 11 | Gauntlets of Glory (273945) | 24.4 |  |  | 3.9 | 28.2 | 25.6 | 29.5 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 12 | Longwatch Handguards (278205) | 28.1 |  |  |  | 28.1 | 26.1 | 28.8 | top |  |
| 13 | Stormshroud Gloves (21278) | 13.8 |  |  | 1.4 | 15.3 | 28.6 | 13.4 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 14 | Starbreaker Gauntlets (278496) | 27.5 |  |  |  | 27.5 | 26.3 | 27.6 | top |  |
| 15 | Gauntlets of Heroism (226861) | 24.0 |  |  | 3.1 | 27.1 | 26.0 | 27.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Gemcutter's Grips (278918) | 26.1 |  |  |  | 26.1 | 25.0 | 26.2 | top, conditional |  |
| 17 | Raider Gauntlets (272095) | 25.5 |  |  |  | 25.5 | 24.3 | 25.8 | top |  |
| 18 | Raider Gloves (272099) | 24.2 |  |  |  | 24.2 | 22.5 | 24.9 | top |  |
| 19 | Gauntlets of Accuracy (18349) | 11.5 |  |  |  | 11.5 | 24.7 | 10.0 | top, guide |  |
| 20 | Bloodmail Gauntlets (14615) | 19.2 |  |  | 4.8 | 23.9 | 23.0 | 24.0 | top |  |
| 21 | Timbermaw Brawlers (19049) | 23.2 |  |  |  | 23.2 | 21.9 | 23.6 | top |  |
| 22 | Huntmaster's Gauntlets (278277) | 22.6 |  |  |  | 22.6 | 20.3 | 23.5 | top |  |
| 23 | Death Grips (18722) | 16.4 |  |  |  | 16.4 | 22.9 | 15.5 | top, guide |  |
| 24 | Devilsaur Gauntlets (15063) | 20.5 |  |  | 2.3 | 22.8 | 21.9 | 22.9 | top, guide |  |
| 26 | Raider Gauntlets (272096) | 22.1 |  |  |  | 22.1 | 21.0 | 22.4 | top |  |
| 27 | Raider Gloves (272100) | 21.0 |  |  |  | 21.0 | 19.6 | 21.7 | top |  |
| 29 | Vice Grips of the Tiger (9640, suffix 701) | 19.6 |  |  |  | 19.6 | 18.6 | 19.9 | top |  |
| 36 | Shadowcraft Gloves (16712) | 14.8 |  |  | 3.3 | 18.1 | 17.2 | 18.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Vaelorian's Clutches (278264) | 17.4 |  |  |  | 17.4 | 16.3 | 17.9 | conditional |  |
| 46 | Handguards of Glory (280905) | 15.4 |  |  | 1.8 | 17.2 | 16.5 | 17.4 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 58 | Gauntlets of Valor (16737) | 13.6 |  |  | 3.5 | 17.1 | 16.6 | 17.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Wraps (16705) | 2.3 |  |  | 0.1 | 2.4 | 16.4 | 0.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Cadaverous Gloves (14640) | 14.1 |  |  | 1.6 | 15.7 | 15.3 | 15.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 72 | Savage Gladiator Grips (11730) | 9.0 |  |  | 6.4 | 15.4 | 14.8 | 15.6 | set partner |  |
| 73 | Handguards of Glory (273949) | 13.4 |  |  | 1.8 | 15.2 | 14.5 | 15.4 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 84 | Gauntlets of Elements (16672) | 2.1 |  |  | 0.1 | 2.2 | 14.8 | 0.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Heavy Thorium Gauntlets (279264) | 14.6 |  |  |  | 14.6 | 14.1 | 14.6 | guide |  |
| 92 | Felclaw Gauntlets (278655) | 13.5 |  |  |  | 13.5 | 12.3 | 14.1 | conditional |  |
| 101 | Imperial Plate Gauntlets (250589) | 8.3 |  |  | 5.0 | 13.3 | 13.0 | 13.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 107 | Beaststalker's Gloves (16676) | 8.6 |  |  | 3.3 | 11.9 | 11.1 | 12.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Handguards of Heroism (226870) | 7.6 |  |  | 3.1 | 10.7 | 10.5 | 10.7 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 127 | Lightforge Gauntlets (16724) | 9.7 |  |  | 0.1 | 9.8 | 9.5 | 9.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Gauntlets of Undead Slaying (23078) | 9.6 |  |  |  | 9.6 | 9.3 | 9.7 | conditional |  |
| 173 | Wildheart Gloves (16717) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Magister's Gloves (16684) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Devout Gloves (16692) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1784 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 28.5 |  |  |  | 28.5 | 40.7 | 27.3 | top, current | yes |
| 2 | Lover's Guile (278965) | 24.0 |  |  |  | 24.0 | 39.4 | 22.3 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 19.9 |  |  |  | 19.9 | 30.5 | 18.4 | top |  |
| 4 | Shattering Star Girdle (278303) | 23.8 |  |  |  | 23.8 | 29.8 | 22.9 | top |  |
| 5 | Frost Giant Belt (279517) | 28.2 |  |  |  | 28.2 | 27.0 | 28.3 | top |  |
| 6 | Marksman's Girdle (22232) | 15.2 |  |  |  | 15.2 | 28.1 | 13.8 | top |  |
| 7 | Defiler's Plate Girdle (20204) | 23.3 |  |  | 3.8 | 27.1 | 26.1 | 27.1 | top |  |
| 8 | Girdle of the Drowned (278424) | 13.4 |  |  |  | 13.4 | 27.0 | 11.5 | top |  |
| 9 | Winterhide Cinch (278616) | 25.9 |  |  |  | 25.9 | 23.6 | 26.7 | top |  |
| 10 | Defiler's Chain Girdle (20150) | 22.4 |  |  | 3.8 | 26.2 | 25.2 | 26.3 | top |  |
| 11 | Defiler's Leather Girdle (20190) | 22.4 |  |  | 3.8 | 26.2 | 25.2 | 26.3 | top |  |
| 12 | Brigam Girdle (13142) | 12.0 |  |  |  | 12.0 | 25.7 | 10.1 | top, guide |  |
| 13 | Darklash Girdle (278951) | 25.0 |  |  |  | 25.0 | 23.2 | 25.6 | top |  |
| 14 | Valiant's Waistguard (272403) | 24.4 |  |  |  | 24.4 | 22.8 | 25.1 | top, guide |  |
| 15 | Worldbreaker Belt (278989) | 24.5 |  |  |  | 24.5 | 23.5 | 24.6 | top |  |
| 16 | Wildkeeper's Cord (278204) | 3.5 |  |  |  | 3.5 | 24.4 | 0.6 | top |  |
| 17 | Belt of Faded Steps (278416) | 24.0 |  |  |  | 24.0 | 23.0 | 24.1 | top |  |
| 18 | Might of the Timbermaw (19044) | 23.2 |  |  |  | 23.2 | 21.9 | 23.6 | top, guide |  |
| 19 | Waistguard of Hidden Splendor (278916) | 23.0 |  |  |  | 23.0 | 21.8 | 23.1 | top |  |
| 20 | Defiler's Lamellar Girdle (20177) | 21.9 |  |  |  | 21.9 | 20.9 | 22.0 | top |  |
| 21 | Cord of Ancient Burden (278497) | 20.8 |  |  |  | 20.8 | 19.3 | 21.5 | top |  |
| 22 | Omokk's Girth Restrainer (13959) | 21.2 |  |  |  | 21.2 | 20.3 | 21.3 | top, guide |  |
| 23 | Bloodmail Belt (14614) | 15.7 |  |  | 4.8 | 20.5 | 19.6 | 20.8 | top |  |
| 24 | Belt of Heroism (226864) | 16.5 |  |  | 3.1 | 19.6 | 18.7 | 19.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 25 | Warpwood Binding (18393) | 19.5 |  |  |  | 19.5 | 18.2 | 19.8 | top |  |
| 28 | Shadowcraft Belt (16713) | 14.8 |  |  | 3.3 | 18.1 | 17.2 | 18.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Belt of Valor (16736) | 14.0 |  |  | 3.5 | 17.5 | 16.8 | 17.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Cliff Walker's Cinch (260184) | 16.7 |  |  |  | 16.7 | 15.9 | 17.0 | guide |  |
| 53 | Webwoven Sash (278659) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | conditional |  |
| 72 | Waistguard of Heroism (226866) | 12.1 |  |  | 3.1 | 15.2 | 14.6 | 15.3 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 75 | Beaststalker's Belt (16680) | 11.7 |  |  | 3.3 | 15.0 | 14.3 | 15.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Lightforge Belt (16723) | 8.1 |  |  | 0.1 | 8.2 | 14.9 | 7.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Cadaverous Belt (14636) | 12.9 |  |  | 1.6 | 14.5 | 14.0 | 14.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 93 | Imperial Plate Belt (12424) | 8.3 |  |  | 5.0 | 13.3 | 13.0 | 13.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 141 | Cord of Elements (16673) | 6.4 |  |  | 0.1 | 6.5 | 6.2 | 6.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Wildheart Belt (16716) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Magister's Belt (16685) | 0.1 |  |  | 0.1 | 0.2 | 0.2 | 0.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Belt (16702) | 0.1 |  |  | 0.1 | 0.2 | 0.2 | 0.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Devout Belt (16696) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2135 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 37.0 |  |  |  | 37.0 | 63.6 | 33.2 | top, guide |  |
| 2 | Legplates of Glory (280901) | 31.0 |  |  | 3.9 | 34.9 | 48.7 | 33.3 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Mortal King Legguards (278486) | 47.2 |  |  |  | 47.2 | 43.1 | 48.7 | top, current | yes |
| 4 | Outrider's Chain Leggings (22673) | 35.3 |  |  |  | 35.3 | 46.8 | 34.3 | top |  |
| 5 | Leggings of the White Summit (278319) | 29.8 |  |  |  | 29.8 | 46.8 | 27.4 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 33.3 |  |  |  | 33.3 | 46.0 | 31.4 | top |  |
| 7 | Legplates of Glory (273944) | 26.5 |  |  | 3.9 | 30.4 | 41.7 | 29.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 8 | Legplates of Predatory Instinct (278411) | 20.1 |  |  |  | 20.1 | 40.5 | 17.3 | top |  |
| 9 | Undertow Legplates (278932) | 36.7 |  |  |  | 36.7 | 35.1 | 36.8 | top |  |
| 10 | Dusksong Dungarees (278294) | 34.7 |  |  |  | 34.7 | 31.0 | 36.3 | top |  |
| 11 | Dreadspun Legwraps (278934) | 15.0 |  |  |  | 15.0 | 35.3 | 12.1 | top |  |
| 12 | Blademaster Leggings (12963) | 21.5 |  |  |  | 21.5 | 34.6 | 19.7 | top, guide |  |
| 13 | Plaguehound Leggings (18736) | 20.7 |  |  |  | 20.7 | 33.1 | 19.6 | top, guide |  |
| 14 | Cloudkeeper Legplates (14554) | 26.1 | 6.1 |  |  | 32.3 | 30.7 | 32.8 | top |  |
| 15 | Nightsaber Leggings (279488) | 19.5 |  |  |  | 19.5 | 32.0 | 18.3 | top |  |
| 16 | Leggings of Borrowed Flesh (278436) | 31.1 |  |  |  | 31.1 | 28.9 | 32.0 | top |  |
| 17 | Warbear Woolies (15065) | 30.5 |  |  |  | 30.5 | 28.9 | 31.0 | top |  |
| 18 | Prestor's Stride (278553) | 18.3 |  |  |  | 18.3 | 31.0 | 17.0 | top, conditional |  |
| 19 | Legguards of Bitter Cold (278611) | 29.6 |  |  |  | 29.6 | 28.3 | 29.7 | top, conditional |  |
| 20 | Legplates of Heroism (226859) | 26.1 |  |  | 3.1 | 29.2 | 27.9 | 29.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 21 | Outrider's Leather Pants (22740) | 28.7 |  |  |  | 28.7 | 26.6 | 29.4 | top |  |
| 22 | Greatbear Legguards (278958) | 27.8 |  |  |  | 27.8 | 25.1 | 29.0 | top |  |
| 23 | Devilsaur Leggings (15062) | 26.3 |  |  | 2.3 | 28.6 | 27.5 | 28.7 | top, guide |  |
| 24 | Azerothium Legplates (279265) | 27.7 |  |  |  | 27.7 | 26.2 | 28.2 | top |  |
| 25 | Defias Enforcer's Legguards (276746) | 14.6 |  |  |  | 14.6 | 27.7 | 13.2 | unvalued: set not in the sim |  |
| 26 | Legplates of Valor (16732) | 22.7 |  |  | 3.5 | 26.2 | 25.1 | 26.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Black Dragonscale Leggings (15052) | 17.4 |  |  | 8.9 | 26.3 | 25.7 | 26.3 | top |  |
| 28 | Savage Gladiator Leggings (11728) | 19.4 |  |  | 6.4 | 25.7 | 24.5 | 26.2 | set partner |  |
| 38 | Stormshroud Pants (15057) | 23.0 |  |  | 1.4 | 24.5 | 23.2 | 24.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 41 | Legplates of Reinforced Crystal (280024) | 24.0 |  |  |  | 24.0 | 23.0 | 24.1 | guide |  |
| 42 | Beaststalker's Pants (16678) | 20.1 |  |  | 3.3 | 23.4 | 21.9 | 24.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Bloodmail Legguards (14612) | 17.8 |  |  | 4.8 | 22.6 | 21.6 | 22.9 | set partner |  |
| 60 | Kaldorei Resistance Leggings (278511) | 22.1 |  |  |  | 22.1 | 21.0 | 22.4 | conditional |  |
| 82 | Lightforge Legplates (16728) | 19.4 |  |  | 0.1 | 19.5 | 18.6 | 19.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Shadowcraft Pants (16709) | 15.3 |  |  | 3.3 | 18.6 | 17.3 | 19.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Cadaverous Leggings (14638) | 16.7 |  |  | 1.6 | 18.3 | 17.7 | 18.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 94 | Legguards of Glory (280907) | 16.0 |  |  | 1.8 | 17.8 | 17.2 | 17.8 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 95 | Imperial Plate Leggings (12429) | 12.5 |  |  | 5.0 | 17.5 | 17.1 | 17.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 108 | Legguards of Glory (273948) | 13.2 |  |  | 1.8 | 15.0 | 14.5 | 15.0 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 110 | Magister's Leggings (16687) | 2.1 |  |  | 0.1 | 2.2 | 14.8 | 0.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Legguards of Heroism (226868) | 11.1 |  |  | 3.1 | 14.2 | 13.8 | 14.2 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 127 | Wildheart Kilt (16719) | 8.3 |  |  | 3.3 | 11.6 | 11.3 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Krol'dok Warplate Legplates (287013) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | unvalued: set not in the sim |  |
| 171 | The Postmaster's Trousers (13389) | 0.0 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 174 | Kilt of Elements (16668) | 0.2 |  |  | 0.1 | 0.3 | 0.2 | 0.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Skirt (16694) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Leggings (16699) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (54 of 1786 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovewalker Treads (278211) | 21.5 |  |  |  | 21.5 | 34.2 | 20.1 | top |  |
| 2 | Battleboots of Heroism (226857) | 16.2 |  |  | 3.1 | 19.3 | 32.8 | 17.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Greaves of Glory (280900) | 28.2 |  |  | 3.9 | 32.0 | 30.8 | 32.1 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Boots of Emerald Lightning (278444) | 16.3 |  |  |  | 16.3 | 31.9 | 14.5 | top |  |
| 5 | Bloodmail Boots (14616) | 13.5 |  |  | 4.8 | 18.2 | 31.6 | 16.6 | top, guide |  |
| 6 | Summitrider Footpads (278274) | 4.4 |  |  |  | 4.4 | 31.0 | 0.7 | top |  |
| 7 | Ashleaf Treads (278409) | 13.9 |  |  |  | 13.9 | 30.3 | 11.6 | top |  |
| 8 | Greaves of Glory (273947) | 26.1 |  |  | 3.9 | 30.0 | 28.8 | 30.0 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Direclaw Greaves (278459) | 28.9 |  |  |  | 28.9 | 27.6 | 29.0 | top, current | yes |
| 10 | Stillwater Striders (278930) | 27.5 |  |  |  | 27.5 | 25.5 | 28.1 | top, conditional |  |
| 11 | Monolith Sabatons (278439) | 14.1 |  |  |  | 14.1 | 27.7 | 12.2 | top |  |
| 12 | Windreaver Greaves (13967) | 14.6 |  |  |  | 14.6 | 27.5 | 13.2 | top, guide |  |
| 13 | Pulsewalker Boots (278919) | 26.2 |  |  |  | 26.2 | 24.4 | 26.9 | top, conditional |  |
| 14 | Foreststalker Treads (278480) | 24.4 |  |  |  | 24.4 | 22.7 | 25.0 | top |  |
| 15 | Sabatons of Heroism (226871) | 9.9 |  |  | 3.1 | 13.0 | 22.5 | 11.7 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Greaves (11731) | 15.4 |  |  | 6.4 | 21.8 | 20.8 | 22.2 | top |  |
| 17 | Rootbreaker Boots (278214) | 21.1 |  |  |  | 21.1 | 19.9 | 21.5 | top |  |
| 18 | Earthshaker Sabatons (278961) | 20.3 |  |  |  | 20.3 | 17.9 | 21.4 | top |  |
| 19 | Defiler's Plate Greaves (20208) | 17.1 |  |  | 3.8 | 20.8 | 19.9 | 21.2 | top |  |
| 20 | Shriekstep Slippers (278463) | 3.0 |  |  |  | 3.0 | 21.2 | 0.5 | top |  |
| 21 | Shadowcraft Boots (16711) | 13.6 |  |  | 3.3 | 16.8 | 20.0 | 16.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Drudge Boots (21532) | 19.4 |  |  |  | 19.4 | 18.3 | 19.9 | top |  |
| 23 | Furbolg Berserker's Boots (287033) | 18.5 |  |  |  | 18.5 | 16.5 | 19.4 | top, guide |  |
| 24 | Boots of Hidden Tracks (278503) | 18.4 |  |  |  | 18.4 | 16.8 | 19.2 | top |  |
| 25 | Masterwork Boots of the Tiger (10270, suffix 708) | 18.3 |  |  |  | 18.3 | 17.2 | 18.7 | top |  |
| 26 | Supreme Shoes of the Tiger (15435, suffix 708) | 18.3 |  |  |  | 18.3 | 17.2 | 18.7 | top |  |
| 27 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 18.3 |  |  |  | 18.3 | 17.2 | 18.7 | top |  |
| 28 | Apprentice's Protective Treads (280078) | 18.3 |  |  |  | 18.3 | 17.1 | 18.6 | top |  |
| 29 | Dunestalker's Boots (20715) | 17.9 |  |  |  | 17.9 | 16.7 | 18.4 | top |  |
| 31 | Battlechaser's Greaves (12555) | 17.7 |  |  |  | 17.7 | 16.7 | 18.1 | top |  |
| 33 | Sabatons of Glory (280906) | 15.2 |  |  | 1.8 | 17.0 | 15.4 | 17.7 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 48 | Beaststalker's Boots (16675) | 12.9 |  |  | 3.3 | 16.2 | 15.1 | 16.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Defiler's Leather Boots (20186) | 12.5 |  |  | 3.8 | 16.3 | 15.5 | 16.6 | set partner |  |
| 50 | Lavawalker Greaves (13527) | 9.5 |  |  |  | 9.5 | 16.4 | 8.6 | guide |  |
| 52 | Greaves of Withering Despair (22240) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | guide |  |
| 53 | Legionstriders (278266) | 16.1 |  |  |  | 16.1 | 15.5 | 16.1 | conditional |  |
| 61 | Sabatons of Glory (273951) | 13.2 |  |  | 1.8 | 15.0 | 13.6 | 15.6 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 65 | Flickerstep Treads (278937) | 15.3 |  |  |  | 15.3 | 14.7 | 15.3 | conditional |  |
| 77 | Imperial Plate Boots (12426) | 9.0 |  |  | 5.0 | 14.0 | 13.7 | 14.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 85 | Defiler's Chain Greaves (20154) | 9.2 |  |  | 3.8 | 13.0 | 12.2 | 13.3 | set partner |  |
| 88 | Boots of Valor (16734) | 9.3 |  |  | 3.5 | 12.8 | 12.3 | 13.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Cadaverous Walkers (14641) | 7.7 |  |  | 1.6 | 9.3 | 9.0 | 9.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Defias Enforcer's Prowlers (287021) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | unvalued: set not in the sim |  |
| 131 | Lightforge Boots (16725) | 7.6 |  |  | 0.1 | 7.7 | 7.5 | 7.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Boots of Elements (16670) | 5.5 |  |  | 0.1 | 5.6 | 5.1 | 5.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Boots (16715) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | The Postmaster's Treads (13391) | 0.0 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 183 | Magister's Boots (16682) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Devout Sandals (16691) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Dreadmist Sandals (16704) | 0.0 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Stormcloth Boots (10039) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 238 | Footwraps of the Fallen Watch (278254) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 245 | Snowrunners (278656) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 247 | Footpads of Final Judgment (278976) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## finger (39 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 23.4 |  |  |  | 23.4 | 44.7 | 20.7 | top, current | yes |
| 2 | Ring of Last Light (278311) | 21.7 |  |  |  | 21.7 | 32.0 | 20.2 | top, current | yes |
| 3 | Gloomrunner's Ring (278426) | 11.4 |  |  |  | 11.4 | 31.7 | 8.9 | top |  |
| 4 | Don Julio's Band (19325) | 18.3 |  |  |  | 18.3 | 31.5 | 16.4 | top, guide |  |
| 5 | Warden's Signet of Ferocity (275981) | 13.6 |  |  |  | 13.6 | 27.2 | 11.7 | top, guide |  |
| 6 | Watcher's Signet of Ferocity (275976) | 11.9 |  |  |  | 11.9 | 25.6 | 10.1 | top |  |
| 7 | Cutthroat's Signet (272408) | 10.9 |  |  |  | 10.9 | 24.2 | 9.3 | top, guide |  |
| 8 | Loop of Lingering Echoes (278433) | 23.7 |  |  |  | 23.7 | 22.7 | 23.8 | top, conditional |  |
| 9 | Tracker's Signet of Ferocity (275972) | 10.0 |  |  |  | 10.0 | 23.7 | 8.1 | top |  |
| 10 | Blackstone Ring (17713) | 8.7 |  |  |  | 8.7 | 22.5 | 6.8 | top, guide |  |
| 11 | Initiate's Signet of Ferocity (275968) | 8.7 |  |  |  | 8.7 | 22.5 | 6.8 | top |  |
| 12 | Tarnished Elven Ring (18500) | 8.4 |  |  |  | 8.4 | 21.9 | 6.8 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 3.0 |  |  |  | 3.0 | 21.2 | 0.5 | top, conditional |  |
| 14 | Band of the Better Half (284716) | 19.7 |  |  |  | 19.7 | 17.4 | 20.7 | top |  |
| 15 | Signet of Darkhallow (278981) | 3.0 |  |  |  | 3.0 | 19.7 | 0.7 | top |  |
| 16 | The Uncertain Circle (278945) | 17.7 |  |  |  | 17.7 | 15.2 | 18.9 | top |  |
| 17 | Signet of the Soulless Rider (284102) | 10.9 |  |  | 1.0 | 11.9 | 18.5 | 11.0 | top |  |
| 18 | Venomvessel Ring (280015) | 2.5 |  |  |  | 2.5 | 17.9 | 0.4 | top, guide |  |
| 19 | Ring of Demonic Guile (18314) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top, guide |  |
| 20 | Rune Band of Wizardry (22339) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top, guide |  |
| 21 | Channeler's Ring (272406) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top |  |
| 22 | Engraved Band (260219) | 15.5 |  |  |  | 15.5 | 14.8 | 15.5 | top, guide |  |
| 23 | Painweaver Band (13098) | 15.4 |  |  |  | 15.4 | 14.6 | 15.4 | top, guide |  |
| 24 | Legionnaire's Band (19510) | 15.1 |  |  |  | 15.1 | 14.2 | 15.4 | top |  |
| 25 | Opal Ring of the Tiger (11980, suffix 699) | 14.4 |  |  |  | 14.4 | 13.5 | 14.7 | top |  |
| 26 | Ring of Violet Diamonds (278921) | 13.6 |  |  |  | 13.6 | 11.8 | 14.5 | top |  |
| 27 | Prismatic Band of the Tiger (12017, suffix 698) | 13.8 |  |  |  | 13.8 | 13.0 | 14.1 | top |  |
| 28 | Peridot Circle of the Tiger (11979, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 29 | Vermilion Band of the Tiger (11992, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 30 | Granite Ring of the Tiger (12005, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 31 | Jungle Ring of the Tiger (12016, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top |  |
| 32 | Queen Guard's Royal Seal (284282) | 12.5 |  |  |  | 12.5 | 11.9 | 12.8 | top |  |
| 33 | Drakeclaw Band of the Tiger (10795, suffix 695) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top |  |
| 34 | Legionnaire's Band (19511) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top |  |
| 35 | Magma Forged Band (22255) | 12.2 |  |  |  | 12.2 | 11.4 | 12.5 | top, guide |  |
| 37 | Myrmidon's Signet (2246) | 11.9 |  |  |  | 11.9 | 11.3 | 12.1 | guide |  |
| 63 | Band of the Ogre King (18522) | 9.7 |  |  |  | 9.7 | 9.4 | 9.8 | guide |  |
| 94 | The Postmaster's Seal (13392) | 0.0 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 114 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Justice (11815) | 3.9 | 18.6 |  |  | 22.4 | 22.3 | 22.5 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 20.8 |  |  | 20.9 | 20.9 | 20.9 | top, current | yes |
| 3 | Darkmoon Card: Maelstrom (19289) | 0.0 | 19.6 |  |  | 19.6 | 19.6 | 19.6 | top, guide |  |
| 4 | Prism of Duality (278304) | 2.8 |  |  |  | 2.8 | 19.6 | 0.5 | top, conditional |  |
| 5 | Blackhand's Breadth (13965) | 11.5 | 6.7 |  |  | 18.2 | 17.6 | 18.3 | top, guide |  |
| 6 | Left Tusk of Umbrinoth (278990) | 2.5 |  |  |  | 2.5 | 17.9 | 0.4 | top, conditional |  |
| 7 | Smolderweb's Eye (13213) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 6.1 |  |  |  | 6.1 | 15.8 | 4.8 | top, guide |  |
| 9 | Cannonball Runner (13382) | 1.2 | 4.4 |  |  | 5.6 | 12.6 | 4.6 | top, guide |  |
| 10 | Behemoth Bones (280065) | 10.9 |  |  |  | 10.9 | 10.5 | 11.0 | top |  |
| 11 | Counterattack Lodestone (18537) | 9.6 |  |  |  | 9.6 | 9.3 | 9.7 | top, guide |  |
| 12 | The Hanging Thread (278939) | 9.6 |  |  |  | 9.6 | 9.3 | 9.7 | top |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, conditional |  |
| 14 | Inverted Stopwatch (278975) | 6.5 |  |  |  | 6.5 | 6.4 | 7.8 | top |  |
| 15 | Adaptive Combat Assistant (272437) | 6.6 | 0.3 |  |  | 6.8 | 5.2 | 7.7 | top |  |
| 16 | Lucky Shovelnose Tuft (280060) | 7.6 |  |  |  | 7.6 | 7.4 | 7.7 | top, guide |  |
| 17 | Right Tusk of Umbrinoth (280573) | 6.6 |  |  |  | 6.6 | 4.9 | 7.5 | top, conditional |  |
| 18 | Vigilance Charm (18370) | 6.9 |  |  |  | 6.9 | 6.7 | 7.0 | top, guide |  |
| 19 | Thaelemaches' Talisman (276337) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | top, guide |  |
| 20 | Jewel of the Guard Captain (270225) | 5.8 |  |  |  | 5.8 | 5.4 | 5.8 | top, conditional |  |
| 21 | Barov Peasant Caller (14022) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 22 | Scalding Flamehoof (280074) | 5.2 |  |  |  | 5.2 | 4.9 | 5.3 | top, guide |  |
| 23 | Winds of Tanaris (286556) | 5.1 |  |  |  | 5.1 | 5.0 | 5.2 | top |  |
| 24 | Bolt's Charged Eyeball (280032) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | conditional |  |
| 26 | Smokey's Lighter (13171) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | conditional |  |
| 28 | Flamebreak Talisman (280071) | 0.0 | 2.9 |  |  | 2.9 | 3.0 | 2.9 | conditional |  |
| 30 | Golden Banana (270226) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | conditional |  |
| 34 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.2 | 0.0 | unvalued: unmodelled use |  |
| 35 | Draconic Infused Emblem (22268) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | conditional |  |
| 41 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Second Wind (11819) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 55 | Briarwood Reed (12930) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 56 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 58 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 114 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (79 of 1663 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drazhuul, Harvester of Empires (278678) | 21.0 |  | 56.8 |  | 77.8 | 99.6 | 74.8 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 20.1 | 18.7 | 51.0 |  | 89.8 | 89.1 | 89.9 | top, top two-hand, conditional | yes |
| 3 | Temerabor, Greatsword of Reckoning (278478) | 27.0 |  | 61.3 |  | 88.3 | 87.1 | 88.7 | top, top two-hand |  |
| 4 | Destiny (647) | 6.9 | 81.4 |  |  | 88.3 | 88.1 | 88.4 | top, top two-hand, current |  |
| 5 | Hexcalibur (278661) | 19.4 |  | 52.3 |  | 71.7 | 71.0 | 71.8 | top, top two-hand |  |
| 6 | Strataspike (278614) | 26.8 |  | 36.3 |  | 63.1 | 61.2 | 63.8 | top, top two-hand |  |
| 7 | Blackmaw Chopper (278669) | 23.1 |  | 12.3 |  | 35.4 | 54.7 | 33.3 | top, top two-hand |  |
| 8 | Blackblade of Shahram (12592) | 0.0 | 32.5 | 19.9 |  | 52.5 | 52.5 | 52.5 | top, top two-hand, guide |  |
| 9 | Arcanite Champion (12790) | 0.0 | 69.1 | -18.6 |  | 50.5 | 50.5 | 50.5 | top, top two-hand |  |
| 10 | Abysswalker Greathammer (280206) | 18.7 | 18.8 | 8.3 |  | 45.8 | 45.1 | 45.9 | top, top two-hand, conditional |  |
| 11 | Demonshear (13348) | 0.0 | 20.2 | 18.0 |  | 38.2 | 38.2 | 38.2 | top, top two-hand |  |
| 12 | Runeblade of Baron Rivendare (13505) | 0.0 |  | 30.5 |  | 30.5 | 30.5 | 30.5 | top, guide |  |
| 13 | Warblade of Caer Darrow (13982) | 0.0 | 51.2 | -22.9 |  | 28.3 | 28.3 | 28.3 | top |  |
| 14 | Worldspine Maul (278427) | 26.8 |  | -1.5 |  | 25.3 | 24.2 | 25.4 | top |  |
| 15 | Dreampiercer (278202) | 15.3 |  | 0.4 |  | 15.7 | 15.1 | 15.7 | top |  |
| 16 | The Blackrock Slicer (13285) | 0.0 | 32.7 | -21.4 |  | 11.2 | 11.2 | 11.2 | top |  |
| 17 | Brain Hacker (1263) | 11.5 | 21.7 | -29.8 |  | 3.4 | 2.8 | 3.5 | top, guide |  |
| 18 | Arcanite Reaper (12784) | 19.9 |  | -17.1 |  | 2.8 | 2.1 | 2.9 | top |  |
| 19 | Forest Defender's Axe (279260) | 12.5 |  | -15.9 |  | -3.4 | -3.8 | -3.4 | top, guide |  |
| 20 | Relentless Scythe (13163) | 25.4 |  | -30.1 |  | -4.7 | -7.2 | -3.6 | top, guide |  |
| 21 | Flameslash Crescent (280056) | 28.2 |  | -52.1 |  | -23.9 | -4.0 | -26.7 | top, guide |  |
| 25 | Barbarous Blade (18520) | 27.6 |  | -37.7 |  | -10.1 | -11.3 | -10.0 | guide |  |
| 26 | Ice Barbed Spear (19106) | 21.9 |  | -34.5 |  | -12.6 | -14.0 | -12.0 | guide |  |
| 27 | The Unstoppable Force (19323) | 35.5 |  | -47.7 |  | -12.1 | -13.8 | -12.0 | guide: unmodelled chance on hit |  |
| 35 | Hammer of the Titans (12796) | 10.4 |  | -42.2 |  | -31.8 | -32.2 | -31.8 | unvalued: unmodelled chance on hit |  |
| 38 | Treant's Bane (18538) | 30.0 | 22.8 | -86.9 |  | -34.1 | -35.6 | -34.0 | conditional |  |
| 45 | Stoneslayer (9418) | 0.0 |  | -43.6 |  | -43.6 | -43.6 | -43.6 | unvalued: unmodelled chance on hit |  |
| 68 | Truesilver Champion (7960) | 0.0 |  | -65.6 |  | -65.6 | -65.6 | -65.6 | unvalued: unmodelled chance on hit |  |
| 78 | Darkspear (12802) | 0.0 |  | -78.3 |  | -78.3 | -78.3 | -78.3 | unvalued: unmodelled chance on hit |  |
| 79 | Blight (7959) | 0.0 |  | -78.7 |  | -78.7 | -78.7 | -78.7 | unvalued: unmodelled chance on hit |  |
| 85 | Dark Iron Pulverizer (11608) | 0.0 |  | -81.0 |  | -81.0 | -81.0 | -81.0 | unvalued: unmodelled chance on hit |  |
| 88 | Bonecrusher (18420) | 29.6 |  | -112.2 |  | -82.6 | -83.8 | -82.5 | conditional |  |
| 91 | Cannibal's Cleaver (286641) | 5.5 |  | -89.1 |  | -83.7 | -83.8 | -83.6 | conditional |  |
| 107 | Soulrip Staff (278229) | 23.0 |  | -120.9 |  | -97.8 | -99.1 | -97.8 | conditional |  |
| 117 | Princess Theradras' Scepter (17766) | 0.0 |  | -111.7 |  | -111.7 | -111.7 | -111.7 | unvalued: unmodelled chance on hit |  |
| 120 | Angerforge's Battle Axe (11816) | 15.3 | 18.3 | -147.4 |  | -113.8 | -114.3 | -113.7 | conditional |  |
| 122 | The Judge's Gavel (12528) | 0.0 |  | -119.1 |  | -119.1 | -119.1 | -119.1 | unvalued: unmodelled chance on hit |  |
| 124 | Sprinter's Sword (18410) | 0.0 |  | -121.7 |  | -121.7 | -121.7 | -121.7 | unvalued: unmodelled chance on hit |  |
| 129 | Smoldering Claw (12243) | 0.0 |  | -124.7 |  | -124.7 | -124.6 | -124.7 | unvalued: unmodelled chance on hit |  |
| 133 | Bleakwood Hew (12769) | 7.6 |  | -143.2 |  | -135.6 | -135.8 | -135.5 | unvalued: unmodelled chance on hit |  |
| 137 | Dark Iron Sunderer (11607) | 0.0 |  | -142.7 |  | -142.7 | -142.7 | -142.7 | unvalued: unmodelled chance on hit |  |
| 140 | Enchanted Azsharite Felbane Staff (10698) | 12.9 |  | -158.2 |  | -145.3 | -145.8 | -145.3 | unvalued: unmodelled use |  |
| 154 | Spire of the Stoneshaper (12532) | 0.0 |  | -165.7 |  | -165.7 | -165.7 | -165.7 | unvalued: unmodelled use |  |
| 173 | Yjn'raathma, Sword of the Still Wind (278224) | 6.8 | 10.8 | -238.2 |  | -220.5 | -205.5 | -222.5 | top one-hand, conditional |  |
| 174 | Teebu's Blazing Longsword (1728) | 0.0 | 18.6 | -225.5 |  | -206.9 | -206.9 | -206.9 | top one-hand |  |
| 175 | Deathbringer (17068) | 0.0 | 17.8 | -229.5 |  | -211.7 | -211.7 | -211.7 | top one-hand |  |
| 179 | Vis'kag the Bloodletter (17075) | 0.0 | 13.0 | -238.5 |  | -225.4 | -225.4 | -225.4 | top one-hand |  |
| 181 | Quel'Shalla, the Perfect Darkness (276786) | 17.9 |  | -251.1 |  | -233.2 | -234.0 | -233.1 | top one-hand |  |
| 185 | Rumination (278218) | 7.7 |  | -247.6 |  | -239.9 | -240.2 | -239.9 | top one-hand |  |
| 188 | Thrash Blade (17705) | 0.0 | 56.5 | -298.2 |  | -241.7 | -241.7 | -241.7 | top one-hand |  |
| 190 | Dal'Rend's Sacred Charge (12940) | 14.3 |  | -265.8 | 8.0 | -243.5 | -244.2 | -243.5 | top one-hand |  |
| 191 | Dreadmire Hatchet (278227) | 8.3 |  | -252.3 |  | -244.0 | -244.3 | -244.0 | top one-hand, conditional |  |
| 192 | Sonya's Darkened Glaive (269027) | 0.0 |  | -245.9 |  | -245.9 | -245.9 | -245.9 | top one-hand |  |
| 199 | Deepscar Knucklebreaker (278555) | 11.5 |  | -275.1 |  | -263.5 | -264.0 | -263.5 | conditional |  |
| 200 | Blade of Senseless Slaughter (284101) | 10.1 |  | -275.8 | 1.0 | -264.7 | -265.1 | -264.5 | set partner |  |
| 216 | Demonfork (12621) | 0.0 |  | -294.6 |  | -294.6 | -294.6 | -294.6 | unvalued: unmodelled chance on hit |  |
| 222 | Fiendish Machete (18310) | 8.9 |  | -311.9 |  | -303.0 | -303.5 | -302.9 | conditional |  |
| 227 | Argent Avenger (13246) | 4.5 | 9.9 | -321.4 |  | -307.0 | -307.1 | -306.9 | conditional |  |
| 242 | Lightcrest Hammer (276419) | 0.0 | 21.7 | -344.9 |  | -323.2 | -323.2 | -323.2 | conditional |  |
| 262 | Beastbreaker (278222) | 5.8 |  | -339.9 |  | -334.1 | -334.4 | -334.1 | conditional |  |
| 268 | Eventide Blade (278221) | 11.5 |  | -349.3 |  | -337.8 | -338.4 | -337.8 | conditional |  |
| 272 | Wraith Scythe (11920) | 0.0 | 9.8 | -350.4 |  | -340.6 | -340.6 | -340.6 | conditional |  |
| 274 | Serenity (12781) | 0.0 |  | -343.7 |  | -343.7 | -343.7 | -343.7 | unvalued: unmodelled chance on hit |  |
| 279 | Bandalar's Grasp (278209) | 2.5 |  | -366.7 |  | -364.2 | -348.8 | -366.3 | conditional |  |
| 281 | Enchanted Azsharite Felbane Sword (10696) | 5.8 |  | -354.9 |  | -349.1 | -349.3 | -349.1 | conditional |  |
| 293 | Hedgecutter (18498) | 3.5 | 4.0 | -363.2 |  | -355.8 | -355.9 | -355.8 | conditional |  |
| 309 | Silent Fang (13953) | 0.0 |  | -369.9 |  | -369.9 | -369.9 | -369.9 | unvalued: unmodelled chance on hit |  |
| 310 | Eskhandar's Right Claw (18203) | 0.0 | 8.9 | -382.8 | 3.9 | -370.0 | -370.0 | -370.0 | set partner |  |
| 311 | Jang'thraze the Protector (9380) | 0.0 |  | -370.6 |  | -370.6 | -370.6 | -370.6 | unvalued: unmodelled use, chance on hit |  |
| 312 | Jang'thraze the Protector (11086) | 0.0 |  | -370.6 |  | -370.6 | -370.6 | -370.6 | unvalued: unmodelled use, chance on hit |  |
| 323 | The Tangleclaw (278668) | 0.2 |  | -381.0 |  | -380.7 | -380.8 | -380.8 | conditional |  |
| 339 | Secare'alas, Edge of Shattering Skies (278461) | 3.0 | 8.3 | -420.8 |  | -409.5 | -391.3 | -412.0 | conditional |  |
| 340 | Fist of the Damned (10804) | 0.0 |  | -392.9 |  | -392.9 | -392.9 | -392.9 | unvalued: unmodelled chance on hit |  |
| 349 | Fist of Stone (17733) | 0.0 |  | -402.2 |  | -402.2 | -402.2 | -402.2 | unvalued: unmodelled chance on hit |  |
| 350 | Fist of Stone (17943) | 0.0 |  | -402.2 |  | -402.2 | -402.2 | -402.2 | unvalued: unmodelled chance on hit |  |
| 352 | Hurd Smasher (13198) | 0.0 |  | -403.2 |  | -403.2 | -403.2 | -403.2 | unvalued: unmodelled chance on hit |  |
| 405 | Pip's Skinner (12709) | 6.4 |  | -476.1 |  | -469.7 | -469.9 | -469.7 | conditional |  |
| 406 | Enchanted Azsharite Felbane Dagger (10697) | 5.8 |  | -475.9 |  | -470.1 | -470.3 | -470.1 | unvalued: unmodelled use |  |
| 414 | Julie's Dagger (6660) | 0.0 |  | -486.8 |  | -486.8 | -486.8 | -486.8 | unvalued: unmodelled chance on hit |  |

## offhand (47 of 1704 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Yjn'raathma, Sword of the Still Wind (278224) | 6.8 |  |  |  | 6.8 | 21.9 | 4.9 | top, top one-hand, conditional |  |
| 2 | Ironwood Blade (279259) | 7.9 |  |  |  | 7.9 | 21.7 | 6.0 | top, top one-hand |  |
| 3 | Secare'alas, Edge of Shattering Skies (278461) | 3.0 |  |  |  | 3.0 | 21.2 | 0.5 | top, top one-hand, conditional |  |
| 4 | Greenhammer (279261) | 7.2 |  |  |  | 7.2 | 20.8 | 5.5 | top, top one-hand |  |
| 5 | Shadowblade (2163) | 5.4 |  |  |  | 5.4 | 19.1 | 3.6 | top, top one-hand |  |
| 6 | Quel'Shalla, the Perfect Darkness (276786) | 17.9 |  |  |  | 17.9 | 17.1 | 18.0 | top, top one-hand |  |
| 7 | Bandalar's Grasp (278209) | 2.5 |  |  |  | 2.5 | 17.9 | 0.4 | top, top one-hand, conditional |  |
| 8 | Stormwraith's Talon (278220) | 16.0 |  |  |  | 16.0 | 13.7 | 17.1 | top, top one-hand |  |
| 9 | Observer's Shield (18485) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top, top shield |  |
| 10 | Crystalline Rampart (278658) | 2.3 |  |  |  | 2.3 | 16.3 | 0.4 | top, top shield |  |
| 11 | Triumphant Shield of the Tiger (15687, suffix 699) | 14.4 |  |  |  | 14.4 | 13.5 | 14.7 | top, top shield |  |
| 12 | Eskhandar's Left Claw (18202) | 10.4 |  |  | 3.9 | 14.2 | 13.6 | 14.5 | top, top one-hand |  |
| 13 | Heartseeker (12783) | 14.0 |  |  |  | 14.0 | 13.1 | 14.1 | top, top one-hand |  |
| 14 | Mercurial Guard of the Tiger (10158, suffix 698) | 13.8 |  |  |  | 13.8 | 13.0 | 14.1 | top, top shield |  |
| 15 | Masterwork Shield of the Tiger (10271, suffix 698) | 13.8 |  |  |  | 13.8 | 13.0 | 14.1 | top, top shield |  |
| 16 | Hyperion Shield of the Tiger (10367, suffix 698) | 13.8 |  |  |  | 13.8 | 13.0 | 14.1 | top, top shield |  |
| 17 | Exalted Shield of the Tiger (14982, suffix 698) | 13.8 |  |  |  | 13.8 | 13.0 | 14.1 | top, top shield |  |
| 18 | Assassination Blade (13036) | 13.6 |  |  |  | 13.6 | 12.9 | 13.6 | top, top one-hand |  |
| 19 | The Jaw Breaker (22322) | 13.4 |  |  |  | 13.4 | 12.8 | 13.5 | top, top one-hand |  |
| 20 | Demon Guard of the Tiger (10366, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top, top shield |  |
| 21 | Impenetrable Wall of the Tiger (15667, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top, top shield |  |
| 22 | Magnificent Guard of the Tiger (15675, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top, top shield |  |
| 23 | Heroic Guard of the Tiger (15887, suffix 696) | 13.1 |  |  |  | 13.1 | 12.3 | 13.4 | top, top shield |  |
| 24 | Lefty's Brass Knuckle (22317) | 12.9 |  |  |  | 12.9 | 12.1 | 13.2 | top, top one-hand |  |
| 25 | Ornate Shield of the Tiger (10362, suffix 695) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top |  |
| 26 | Engraved Wall of the Tiger (10363, suffix 695) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top |  |
| 28 | Emerald Shield of the Tiger (10365, suffix 695) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top, top shield |  |
| 29 | Glorious Shield of the Tiger (14973, suffix 695) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top |  |
| 30 | Sacred Glade Talwar (278447) | 12.5 |  |  |  | 12.5 | 11.8 | 12.7 | top one-hand |  |
| 31 | Dreadguard's Protector (18756) | 12.5 |  |  |  | 12.5 | 12.1 | 12.5 | top, top shield |  |
| 32 | Tooth of the Matriarch (280021) | 11.9 |  |  |  | 11.9 | 11.1 | 12.2 | top one-hand |  |
| 39 | Mirah's Song (15806) | 11.8 |  |  |  | 11.8 | 11.1 | 12.0 | top one-hand |  |
| 40 | Deepscar Knucklebreaker (278555) | 11.5 |  |  |  | 11.5 | 11.0 | 11.6 | conditional |  |
| 71 | Fiendish Machete (18310) | 8.9 |  |  |  | 8.9 | 8.4 | 9.0 | conditional |  |
| 81 | Dreadmire Hatchet (278227) | 8.3 |  |  |  | 8.3 | 8.0 | 8.4 | conditional |  |
| 88 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 8.0 | 8.0 | 8.0 | 8.0 | set partner |  |
| 113 | Enchanted Azsharite Felbane Dagger (10697) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | unvalued: unmodelled use |  |
| 117 | Beastbreaker (278222) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | conditional |  |
| 135 | Argent Avenger (13246) | 4.5 |  |  |  | 4.5 | 4.3 | 4.5 | conditional |  |
| 148 | Hedgecutter (18498) | 3.5 |  |  |  | 3.5 | 3.4 | 3.5 | conditional |  |
| 166 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 173 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 181 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 186 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 222 | Draconian Aegis of the Legion (22336) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 229 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## ranged (26 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 7.0 |  |  |  | 7.0 | 22.3 | 4.9 | top, current | yes |
| 2 | Wraithfang Knives (278260) | 5.8 |  |  |  | 5.8 | 21.0 | 3.7 | top |  |
| 3 | Satyr's Bow (18323) | 3.6 |  |  |  | 3.6 | 17.5 | 1.7 | top, guide |  |
| 4 | Blackcrow (12651) | 3.9 |  |  |  | 3.9 | 16.3 | 2.3 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 5.7 |  |  |  | 5.7 | 12.5 | 4.7 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 10.0 |  |  |  | 10.0 | 9.4 | 10.2 | top, guide |  |
| 7 | Bloodseeker (19107) | 9.8 |  |  |  | 9.8 | 9.3 | 10.0 | top, guide |  |
| 8 | Dragonslayer's Javelin (228165) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 9 | Truesight Rifle (280083) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | top, guide |  |
| 10 | Archstrike Bow of the Tiger (15289, suffix 684) | 7.8 |  |  |  | 7.8 | 7.4 | 8.0 | top |  |
| 11 | Hawkeye Bow of the Tiger (15296, suffix 683) | 7.2 |  |  |  | 7.2 | 6.8 | 7.4 | top |  |
| 12 | Guttbuster (13139) | 7.0 |  |  |  | 7.0 | 6.5 | 7.2 | top |  |
| 13 | Riphook (12653) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | top |  |
| 14 | Ancient Bone Bow (18680) | 6.7 |  |  |  | 6.7 | 6.2 | 7.0 | top |  |
| 15 | Assassin's Throwing Axe (21135) | 6.7 |  |  |  | 6.7 | 6.2 | 7.0 | top |  |
| 16 | Escape Plan (287026) | 6.7 |  |  |  | 6.7 | 6.2 | 7.0 | top |  |
| 17 | Starlight Throwing Knives (278540) | 6.9 |  |  |  | 6.9 | 6.7 | 7.0 | top |  |
| 18 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.5 |  |  |  | 6.5 | 6.2 | 6.7 | top |  |
| 19 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.5 |  |  |  | 6.5 | 6.2 | 6.7 | top |  |
| 20 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.5 |  |  |  | 6.5 | 6.2 | 6.7 | top |  |
| 21 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.5 |  |  |  | 6.5 | 6.2 | 6.7 | top |  |
| 22 | Vicious Throwing Stars (270106) | 6.5 |  |  |  | 6.5 | 6.2 | 6.7 | top |  |
| 23 | Crystal Slugthrower (20722) | 6.4 |  |  |  | 6.4 | 6.2 | 6.5 | top |  |
| 24 | Eaglehorn Long Bow (13023) | 6.1 |  |  |  | 6.1 | 5.6 | 6.4 | top |  |
| 25 | Flightblade Throwing Axe (13173) | 6.2 |  |  |  | 6.2 | 6.0 | 6.3 | top |  |
| 41 | Gorewood Bow (16996) | 3.2 |  |  |  | 3.2 | 3.0 | 3.3 | guide |  |

