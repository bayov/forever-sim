# Shortlist: fury

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d9d3a100f8c3c6395e3e`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.1% (above 8% hit).

Weights per point (the six largest):

- current: Crit 9.9943, MeleeHaste 6.7187, Strength 0.7083, Agility 0.5469, AttackPower 0.3279, Hit 0.2967
- below 8% hit: Hit 15.9878, Crit 10.4340, MeleeHaste 5.9583, Strength 0.6801, Agility 0.5936, AttackPower 0.3148
- above 8% hit: Crit 10.0645, MeleeHaste 6.7958, Strength 0.7082, Agility 0.5472, Hit 0.3724, AttackPower 0.3279

## head (44 of 2021 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 33.3 |  |  |  | 33.3 | 65.1 | 33.6 | top, current | yes |
| 2 | Thaloruun, Crown of the Wild King (278488) | 46.6 |  |  |  | 46.6 | 47.5 | 46.7 | top |  |
| 3 | Helm of Glory (280904) | 40.2 |  |  | 3.7 | 43.9 | 43.1 | 44.1 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 4 | Mask of the Unforgiven (13404) | 11.3 |  |  |  | 11.3 | 43.3 | 11.5 | top, guide |  |
| 5 | Mask of Festering Madness (278237) | 23.3 |  |  |  | 23.3 | 43.2 | 23.4 | top |  |
| 6 | Stalwart Helm (250599) | 10.7 |  |  |  | 10.7 | 41.6 | 10.8 | top, guide |  |
| 7 | Crown of the Crescent Hunt (278302) | 19.0 |  |  |  | 19.0 | 41.1 | 19.1 | top |  |
| 8 | Scarlet Executioner's Guise (284086) | 17.4 |  |  |  | 17.4 | 40.3 | 17.6 | top |  |
| 9 | Greathelm of the Colossus (278258) | 24.9 |  |  |  | 24.9 | 39.9 | 25.0 | top |  |
| 10 | Helm of the Executioner (22411) | 12.3 |  |  |  | 12.3 | 35.7 | 12.4 | top |  |
| 11 | Eye of Rend (12587) | 26.7 |  |  |  | 26.7 | 35.0 | 26.8 | top, guide |  |
| 12 | Starsong Circlet (278457) | 3.2 |  |  |  | 3.2 | 31.6 | 3.3 | top |  |
| 13 | Outlaw's Collar (279253) | 28.1 |  |  |  | 28.1 | 30.1 | 28.3 | top |  |
| 14 | Crown of Heroism (226860) | 25.1 |  |  | 3.1 | 28.2 | 28.4 | 28.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Crown of the Blackmaw (278960) | 26.1 |  |  |  | 26.1 | 26.2 | 26.2 | top |  |
| 16 | Ragefury Eyepatch (11735) | 24.8 |  |  |  | 24.8 | 25.6 | 24.9 | top, guide |  |
| 17 | Moon Guard Warhelm (278524) | 25.1 |  |  |  | 25.1 | 24.8 | 25.1 | top |  |
| 18 | Crown of Tyranny (13359) | 24.5 |  |  |  | 24.5 | 24.7 | 24.5 | top |  |
| 19 | Exalted Helmet of the Tiger (14979, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 20 | Supreme Crown of the Tiger (15439, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 21 | Triumphant Skullcap of the Tiger (15684, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 23 | Mask of the Dreadmother (278936) | 22.6 |  |  |  | 22.6 | 23.1 | 22.6 | top |  |
| 27 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 22.6 |  |  |  | 22.6 | 22.9 | 22.6 | top |  |
| 29 | Commander's Helm of the Tiger (10379, suffix 720) | 22.6 |  |  |  | 22.6 | 22.9 | 22.6 | top |  |
| 30 | Hyperion Helm of the Tiger (10388, suffix 720) | 22.6 |  |  |  | 22.6 | 22.9 | 22.6 | top |  |
| 31 | Grand Crown of the Tiger (15193, suffix 720) | 22.6 |  |  |  | 22.6 | 22.9 | 22.6 | top |  |
| 47 | Helm of Valor (16731) | 17.0 |  |  | 3.5 | 20.5 | 20.8 | 20.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Shadowcraft Cap (16707) | 16.3 |  |  | 3.3 | 19.5 | 20.5 | 19.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Savage Gladiator Helm (11729) | 13.6 |  |  | 5.9 | 19.6 | 20.2 | 19.6 | set partner |  |
| 76 | Imperial Plate Helm (12427) | 13.7 |  |  | 4.1 | 17.8 | 17.5 | 17.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Faceguard of Heroism (226869) | 14.5 |  |  | 3.1 | 17.6 | 17.5 | 17.7 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 87 | Beaststalker's Cap (16677) | 12.0 |  |  | 3.3 | 15.3 | 16.5 | 15.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Lightforge Helm (16727) | 14.8 |  |  | 0.3 | 15.1 | 15.2 | 15.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Helm of Wrath (16963) | 14.2 |  |  |  | 14.2 | 14.2 | 14.2 | unvalued: Battlegear of Wrath: 3 piece bonus not modelled |  |
| 95 | Blessed Plate Helm (250593) | 9.1 |  |  | 4.8 | 13.9 | 13.6 | 13.9 | set partner |  |
| 96 | Greathelm of Glory (280910) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 117 | Defias Enforcer's Mask (287019) | 10.9 |  |  |  | 10.9 | 10.7 | 10.9 | unvalued: set not in the sim |  |
| 138 | Wildheart Cowl (16720) | 5.0 |  |  | 3.5 | 8.5 | 8.5 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Coif of Elements (16667) | 6.2 |  |  | 0.3 | 6.4 | 6.3 | 6.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Dreadmist Mask (16698) | 1.4 |  |  | 0.2 | 1.6 | 1.8 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Devout Crown (16693) | 1.0 |  |  | 0.2 | 1.2 | 1.4 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Magister's Crown (16686) | 1.0 |  |  | 0.2 | 1.2 | 1.3 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 226 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 7.6 |  |  |  | 7.6 | 33.4 | 7.8 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 14.6 |  |  |  | 14.6 | 31.1 | 14.7 | top, current |  |
| 3 | Skywarden Pendant (278298) | 12.7 |  |  |  | 12.7 | 29.3 | 12.8 | top |  |
| 4 | Beads of Ogre Might (22150) | 8.5 |  |  |  | 8.5 | 24.0 | 8.6 | top, guide |  |
| 5 | Riptide Pendant (278933) | 22.6 |  |  |  | 22.6 | 22.6 | 22.6 | top |  |
| 6 | Locket of Forbidden Love (279498) | 21.0 |  |  |  | 21.0 | 22.2 | 21.1 | top | yes |
| 7 | Pendant of Celerity (22340) | 5.8 |  |  |  | 5.8 | 21.9 | 5.8 | top, guide |  |
| 8 | Seed of Unreason (278271) | 21.8 |  |  |  | 21.8 | 21.8 | 21.9 | top |  |
| 9 | Eskhandar's Collar (18205) | 17.9 |  |  | 3.4 | 21.2 | 21.5 | 21.3 | top |  |
| 10 | Horn of Ve'han (275736) | 0.9 |  |  |  | 0.9 | 21.4 | 1.0 | top, guide |  |
| 11 | Star of Mystaria (12103) | 0.8 |  |  |  | 0.8 | 21.2 | 0.9 | top |  |
| 12 | Sentimental Locket (276740) | 5.3 |  |  |  | 5.3 | 20.7 | 5.3 | top, guide |  |
| 13 | Gorget of Remorse (278475) | 12.9 |  |  |  | 12.9 | 20.5 | 13.0 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 18.0 |  |  |  | 18.0 | 18.7 | 18.0 | top, guide |  |
| 15 | King's Covenant (278495) | 1.4 |  |  |  | 1.4 | 18.6 | 1.5 | top |  |
| 16 | Mark of Fordring (15411) | 18.5 |  |  |  | 18.5 | 18.6 | 18.6 | top, guide |  |
| 17 | Everstaring Abomination Eye (284097) | 1.0 |  |  |  | 1.0 | 16.8 | 1.1 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 1.0 |  |  |  | 1.0 | 16.8 | 1.1 | top |  |
| 19 | Prismatic Pendant of the Tiger (12048, suffix 698) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | top |  |
| 20 | Vermilion Necklace of the Tiger (12027, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 21 | Granite Necklace of the Tiger (12036, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 22 | Jungle Necklace of the Tiger (12046, suffix 695) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top |  |
| 23 | Shockseed Amulet (278546) | 11.5 |  |  |  | 11.5 | 12.0 | 11.6 | top |  |
| 24 | Artifact Seeker's Pendant (277202) | 11.5 |  |  |  | 11.5 | 11.8 | 11.5 | top |  |
| 26 | Selenium Chain of the Tiger (12025, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 27 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 28 | Marble Necklace of the Tiger (12034, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 29 | Obsidian Pendant of the Tiger (12035, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 30 | Swamp Pendant of the Tiger (12045, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 31 | Emberfury Talisman (12929) | 10.7 |  |  |  | 10.7 | 11.2 | 10.8 | guide |  |
| 78 | Lei of Lilies (1315) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | unvalued: unmodelled use |  |
| 79 | Drakefire Amulet (16309) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | guide |  |

## shoulder (49 of 1776 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 12.1 |  |  |  | 12.1 | 36.1 | 12.3 | top |  |
| 2 | Auroral Epaulets (278607) | 1.7 |  |  |  | 1.7 | 34.6 | 1.9 | top |  |
| 3 | Truestrike Shoulders (12927) | 8.9 |  |  |  | 8.9 | 32.2 | 9.0 | top, guide |  |
| 4 | Savage Gladiator Shoulders (277117) | 9.0 |  |  | 5.9 | 14.9 | 30.4 | 15.0 | top, guide |  |
| 5 | Twin Fang Mantle (278660) | 22.1 |  |  |  | 22.1 | 30.3 | 22.2 | top |  |
| 6 | Spaulders of the King's Hunt (278410) | 11.5 |  |  |  | 11.5 | 29.8 | 11.6 | top |  |
| 7 | Hermit's Pauldron (275737) | 8.9 |  |  |  | 8.9 | 29.0 | 9.0 | top, guide |  |
| 8 | Mantle of Desire (278968) | 27.9 |  |  |  | 27.9 | 26.3 | 28.0 | top |  |
| 9 | Wyrmhide Spaulders (12082) | 4.4 |  |  |  | 4.4 | 27.8 | 4.5 | top, guide |  |
| 10 | Spaulders of Lost Paths (278421) | 11.0 |  |  |  | 11.0 | 27.7 | 11.1 | top |  |
| 11 | Darkspear Pauldrons (272105) | 25.4 |  |  |  | 25.4 | 27.2 | 25.5 | top |  |
| 12 | Darkspear Epaulets (272106) | 25.4 |  |  |  | 25.4 | 27.2 | 25.5 | top |  |
| 13 | Defiler's Plate Spaulders (20212) | 23.1 |  |  | 3.3 | 26.4 | 26.9 | 26.4 | top |  |
| 14 | Shoulders of Glory (280903) | 21.6 |  |  | 3.7 | 25.3 | 25.6 | 25.4 | top, current: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 15 | Pauldrons of the Hollow God (278431) | 1.7 |  |  |  | 1.7 | 25.3 | 1.9 | top |  |
| 16 | Lightforge Spaulders (16729) | 10.2 |  |  | 0.3 | 10.4 | 24.7 | 10.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Thundercrest Pauldrons (278297) | 24.6 |  |  |  | 24.6 | 24.6 | 24.7 | top |  |
| 18 | Defiler's Leather Shoulders (20194) | 20.6 |  |  | 3.3 | 23.9 | 24.5 | 23.9 | top |  |
| 19 | Dreamless Sky Epaulets (278441) | 1.9 |  |  |  | 1.9 | 23.9 | 2.0 | top |  |
| 20 | Drake Root Pauldrons (278394) | 23.1 |  |  |  | 23.1 | 23.5 | 23.1 | top |  |
| 21 | Defiler's Lamellar Spaulders (20184) | 22.9 |  |  |  | 22.9 | 23.3 | 22.9 | top |  |
| 22 | Death's Clutch (14503) | 13.3 |  |  |  | 13.3 | 23.0 | 13.3 | guide |  |
| 23 | Shoulders of Glory (273946) | 19.0 |  |  | 3.7 | 22.7 | 22.9 | 22.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 24 | Darkspear Spaulders (272108) | 19.9 |  |  |  | 19.9 | 20.4 | 20.0 | top |  |
| 25 | Shadowcraft Spaulders (16708) | 12.6 |  |  | 3.3 | 15.9 | 20.1 | 15.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Black Dragonscale Shoulders (15051) | 13.6 |  |  | 6.5 | 20.1 | 19.6 | 20.1 | top |  |
| 27 | Spaulders of Heroism (226858) | 16.1 |  |  | 3.1 | 19.2 | 19.6 | 19.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 28 | Pauldrons of Heroism (226867) | 14.9 |  |  | 3.1 | 18.0 | 18.4 | 18.1 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 29 | Dark Warder's Pauldrons (22241) | 17.5 |  |  |  | 17.5 | 18.0 | 17.5 | guide |  |
| 30 | Defiler's Mail Pauldrons (20203) | 14.2 |  |  | 3.3 | 17.5 | 17.9 | 17.5 | top |  |
| 31 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 32 | Masterwork Pauldrons of the Tiger (10274, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 33 | Supreme Shoulders of the Tiger (15441, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 34 | Triumphant Shoulder Pads of the Tiger (15686, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 36 | Spaulders of Valor (16733) | 13.6 |  |  | 3.5 | 17.1 | 17.4 | 17.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defiler's Chain Pauldrons (20158) | 11.9 |  |  | 3.3 | 15.2 | 16.3 | 15.2 | set partner |  |
| 64 | Defias Enforcer's Shoulderpads (276741) | 14.9 |  |  |  | 14.9 | 14.9 | 14.9 | unvalued: set not in the sim |  |
| 85 | Imperial Plate Shoulders (12428) | 9.1 |  |  | 4.1 | 13.2 | 13.0 | 13.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 86 | Stormshroud Shoulders (15058) | 10.6 |  |  | 1.5 | 12.1 | 12.7 | 12.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 91 | Pauldrons of Glory (280909) | 11.9 |  |  |  | 11.9 | 11.8 | 11.9 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 99 | Beaststalker's Mantle (16679) | 6.9 |  |  | 3.3 | 10.2 | 10.9 | 10.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Pauldrons of Glory (273950) | 10.3 |  |  |  | 10.3 | 10.2 | 10.4 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 110 | Blessed Plate Pauldrons (250586) | 4.5 |  |  | 4.8 | 9.3 | 9.2 | 9.4 | set partner |  |
| 149 | Pauldrons of Elements (16669) | 4.4 |  |  | 0.3 | 4.7 | 4.7 | 4.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Wildheart Spaulders (16718) | 0.8 |  |  | 3.5 | 4.3 | 4.4 | 4.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Dreadmist Mantle (16701) | 1.2 |  |  | 0.2 | 1.5 | 1.6 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Mantle (16689) | 0.7 |  |  | 0.2 | 0.9 | 0.9 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Devout Mantle (16695) | 0.4 |  |  | 0.2 | 0.6 | 0.7 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 16.1 |  |  | 3.4 | 19.4 | 35.5 | 19.6 | top |  |
| 2 | Omenfur Pelt (278962) | 10.8 |  |  |  | 10.8 | 32.1 | 10.9 | top |  |
| 3 | Cloak of the Unerring (278412) | 16.1 |  |  |  | 16.1 | 31.8 | 16.2 | top, current | yes |
| 4 | Howler's Furs (272414) | 9.9 |  |  |  | 9.9 | 25.3 | 10.0 | top, guide |  |
| 5 | Regent's Veil (278550) | 6.4 |  |  |  | 6.4 | 22.1 | 6.5 | top |  |
| 6 | Drape of the Black Thorn (278215) | 19.9 |  |  |  | 19.9 | 20.2 | 20.0 | top |  |
| 7 | Astral Veil (278539) | 1.6 |  |  |  | 1.6 | 19.0 | 1.7 | top |  |
| 8 | Decayer's Drape (278270) | 1.7 |  |  |  | 1.7 | 17.4 | 1.8 | top |  |
| 9 | Stalwart Cloak (272415) | 1.1 |  |  |  | 1.1 | 16.9 | 1.1 | top |  |
| 10 | Phantom Commander Cloak (278259) | 15.9 |  |  |  | 15.9 | 16.8 | 15.9 | top |  |
| 11 | Arcanoweave Cloak (272411) | 1.0 |  |  |  | 1.0 | 16.6 | 1.0 | top |  |
| 12 | Cloak of Flames (3475) | 0.3 |  |  |  | 0.3 | 16.0 | 0.4 | top |  |
| 13 | Cape of the Black Baron (13340) | 14.8 |  |  |  | 14.8 | 15.2 | 14.8 | top, guide |  |
| 14 | Shroud of Bygone Thrones (278514) | 14.5 |  |  |  | 14.5 | 14.8 | 14.5 | top |  |
| 15 | Deathguard's Cloak (20068) | 14.5 |  |  |  | 14.5 | 14.4 | 14.5 | top |  |
| 16 | Windserpent Scaled Cloak (284866) | 5.6 |  |  |  | 5.6 | 13.9 | 5.7 | top |  |
| 17 | Master's Cloak of the Tiger (10249, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 18 | Adventurer's Cape of the Tiger (10258, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 19 | Masterwork Cape of the Tiger (10267, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 20 | Supreme Cape of the Tiger (15437, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 21 | Shroud of Domination (22337) | 12.5 |  |  |  | 12.5 | 12.1 | 12.5 | top, guide |  |
| 22 | Blackveil Cape (11626) | 11.9 |  |  |  | 11.9 | 12.4 | 11.9 | top, guide |  |
| 23 | Pale Moon Cloak (18734) | 7.1 |  |  |  | 7.1 | 11.7 | 7.1 | guide |  |
| 24 | Fel Cape (279269) | 10.9 |  |  |  | 10.9 | 11.5 | 10.9 | guide |  |
| 25 | Councillor's Cloak of the Tiger (10098, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 28 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 31 | Elegant Cloak of the Tiger (10212, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 33 | Engraved Cape of the Tiger (10231, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 34 | Celestial Cape of the Tiger (14313, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 36 | Eternal Cloak of the Tiger (14331, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 37 | Grand Cloak of the Tiger (15190, suffix 693) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 44 | Horseman's Unyielding Shroud (284100) | 9.6 |  |  | 1.0 | 10.5 | 10.3 | 10.5 | set partner |  |

## chest (46 of 2470 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vest of the Lightless Sky (278509) | 42.2 |  |  |  | 42.2 | 58.9 | 42.4 | top |  |
| 2 | Scarletfang Vest (278935) | 21.4 |  |  |  | 21.4 | 54.5 | 21.5 | top |  |
| 3 | Dynastic Breastplate (279486) | 33.5 |  |  |  | 33.5 | 54.1 | 33.7 | top |  |
| 4 | Breastplate of Glory (280902) | 17.4 |  |  | 3.7 | 21.1 | 50.6 | 21.3 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 5 | Warplate of Burden (278452) | 49.6 |  |  |  | 49.6 | 50.0 | 49.7 | top | yes |
| 6 | Dawn Armor (252483) | 30.5 |  |  |  | 30.5 | 48.4 | 30.7 | top, guide |  |
| 7 | Breastplate of Bloodthirst (12757) | 29.3 |  |  |  | 29.3 | 46.1 | 29.4 | top |  |
| 8 | Timbermaw Tunic (252484) | 43.2 |  |  |  | 43.2 | 43.6 | 43.3 | top, current |  |
| 9 | Breastplate of Heroism (226862) | 23.7 |  |  | 3.1 | 26.8 | 42.8 | 26.9 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Savage Gladiator Chain (11726) | 35.0 |  |  | 5.9 | 40.9 | 42.0 | 41.0 | top, guide |  |
| 11 | Tunic of the Restless (278449) | 18.4 |  |  |  | 18.4 | 40.5 | 18.5 | top |  |
| 12 | Chestguard of Glory (280908) | 20.0 |  |  |  | 20.0 | 37.4 | 20.1 | top, unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 13 | Furbolg Rib Protector (280084) | 12.2 |  |  |  | 12.2 | 36.8 | 12.3 | top |  |
| 14 | Robe of Withered Boughs (278236) | 2.4 |  |  |  | 2.4 | 33.9 | 2.6 | top |  |
| 15 | Cuirass of the Broken Oath (278275) | 30.9 |  |  |  | 30.9 | 33.0 | 31.0 | top |  |
| 16 | Ritualforged Breastplate (280210) | 17.2 |  |  |  | 17.2 | 32.5 | 17.3 | top |  |
| 17 | Shadowcraft Tunic (16721) | 15.2 |  |  | 3.3 | 18.4 | 32.3 | 18.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Dreambound Husk (278429) | 31.6 |  |  |  | 31.6 | 31.5 | 31.6 | top |  |
| 19 | Chain of the Dark Elder (278314) | 31.0 |  |  |  | 31.0 | 31.1 | 31.0 | top |  |
| 20 | Wildfang Chainmail (278544) | 13.7 |  |  |  | 13.7 | 30.7 | 13.8 | top |  |
| 21 | Onyxia Scale Breastplate (15141) | 29.6 |  |  |  | 29.6 | 30.5 | 29.7 | top |  |
| 23 | Tombstone Breastplate (13944) | 29.1 |  |  |  | 29.1 | 29.8 | 29.3 | top, guide |  |
| 24 | Ogre Forged Hauberk (18530) | 27.3 |  |  |  | 27.3 | 28.6 | 27.4 | top |  |
| 25 | Burnished Pridescales (280073) | 12.5 |  |  |  | 12.5 | 27.9 | 12.6 | guide |  |
| 28 | Chestguard of Heroism (226872) | 20.9 |  |  | 3.1 | 24.0 | 24.4 | 24.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 29 | Atal'ai Breastplate of Power (10784, suffix 1572) | 24.3 |  |  |  | 24.3 | 23.3 | 24.3 | top |  |
| 34 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 35 | Masterwork Breastplate of the Tiger (10266, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 36 | Hyperion Armor of the Tiger (10384, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 37 | Exalted Harness of the Tiger (14975, suffix 723) | 23.8 |  |  |  | 23.8 | 24.2 | 23.9 | top |  |
| 40 | Defias Enforcer's Chest (287020) | 22.5 |  |  |  | 22.5 | 23.3 | 22.6 | unvalued: set not in the sim |  |
| 41 | Black Dragonscale Breastplate (15050) | 16.8 |  |  | 6.5 | 23.3 | 22.7 | 23.3 | set partner |  |
| 49 | Stormshroud Armor (15056) | 20.0 |  |  | 1.5 | 21.4 | 22.3 | 21.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Beaststalker's Tunic (16674) | 18.0 |  |  | 3.3 | 21.3 | 22.2 | 21.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Breastplate of Valor (16730) | 17.4 |  |  | 3.5 | 20.9 | 21.2 | 20.9 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Blessed Plate Chest (250594) | 15.1 |  |  | 4.8 | 19.9 | 19.4 | 20.0 | set partner |  |
| 92 | Imperial Plate Chest (12422) | 13.7 |  |  | 4.1 | 17.8 | 17.5 | 17.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 103 | Lightforge Breastplate (16726) | 15.3 |  |  | 0.3 | 15.6 | 15.7 | 15.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Bloodmail Hauberk (14611) | 8.6 |  |  | 4.7 | 13.3 | 13.2 | 13.3 | set partner |  |
| 151 | Wildheart Vest (16706) | 0.9 |  |  | 3.5 | 4.4 | 4.5 | 4.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Vest of Elements (16666) | 1.8 |  |  | 0.3 | 2.0 | 2.1 | 2.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Dreadmist Robe (16700) | 1.3 |  |  | 0.2 | 1.5 | 1.7 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Robe (16690) | 1.0 |  |  | 0.2 | 1.2 | 1.4 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Magister's Robes (16688) | 1.0 |  |  | 0.2 | 1.2 | 1.3 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 258 | Dragonscale Breastplate (8367) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | unvalued: unmodelled use |  |
| 293 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 1544 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 11.4 |  |  |  | 11.4 | 35.9 | 11.5 | top |  |
| 2 | Kindred Bands (278499) | 11.3 |  |  |  | 11.3 | 28.0 | 11.4 | top |  |
| 3 | Battleborn Armbraces (12936) | 10.3 |  |  |  | 10.3 | 26.4 | 10.4 | top, guide |  |
| 4 | Stillwind's Bindings (278502) | 9.1 |  |  |  | 9.1 | 25.6 | 9.2 | top |  |
| 5 | Bracers of Royal Authority (278549) | 17.0 |  |  |  | 17.0 | 24.3 | 17.0 | top | yes |
| 6 | Spike Crested Bracers (280061) | 7.4 |  |  |  | 7.4 | 21.3 | 7.4 | top, guide |  |
| 7 | Bearclaw Bracers (278322) | 20.7 |  |  |  | 20.7 | 20.9 | 20.8 | top, current |  |
| 8 | Slashclaw Bracers (13211) | 4.5 |  |  |  | 4.5 | 20.6 | 4.6 | top |  |
| 9 | Blackmist Armguards (12966) | 4.5 |  |  |  | 4.5 | 20.2 | 4.6 | top, guide |  |
| 10 | Gargantuan Wristguards (280010) | 7.4 |  |  |  | 7.4 | 19.8 | 7.5 | top, guide |  |
| 11 | Forest Stalker's Bracers (19587) | 18.6 |  |  |  | 18.6 | 19.3 | 18.6 | top |  |
| 12 | Berserker Bracers (19578) | 18.4 |  |  |  | 18.4 | 18.4 | 18.4 | top, guide |  |
| 13 | Black Court Bindings (279047) | 2.2 |  |  |  | 2.2 | 17.9 | 2.3 | top |  |
| 14 | Moonwake Bands (278210) | 1.5 |  |  |  | 1.5 | 17.2 | 1.5 | top |  |
| 15 | Bracers of Borrowed Power (280211) | 16.9 |  |  |  | 16.9 | 17.0 | 16.9 | top |  |
| 16 | Dreamsap Wristguards (278542) | 1.2 |  |  |  | 1.2 | 16.9 | 1.3 | top |  |
| 17 | Time-Forgotten Bindings (287041) | 1.0 |  |  |  | 1.0 | 16.8 | 1.1 | top |  |
| 18 | Forest Stalker's Bracers (19589) | 16.0 |  |  |  | 16.0 | 16.7 | 16.1 | top |  |
| 19 | Berserker Bracers (19580) | 16.4 |  |  |  | 16.4 | 16.3 | 16.4 | top |  |
| 20 | Dream Prison Shackles (278507) | 2.0 |  |  |  | 2.0 | 16.3 | 2.1 | top |  |
| 21 | Vambraces of the Sadist (13400) | 15.4 |  |  |  | 15.4 | 15.7 | 15.5 | top, guide |  |
| 22 | Bands of the Abyss (278435) | 15.0 |  |  |  | 15.0 | 15.6 | 15.0 | top |  |
| 23 | Bracers of Heroism (226863) | 11.3 |  |  | 3.1 | 14.4 | 14.5 | 14.4 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Bracers of the Eclipse (18375) | 13.8 |  |  |  | 13.8 | 14.1 | 13.8 | top, guide |  |
| 25 | Blessed Plate Bracers (250590) | 8.3 |  |  | 4.8 | 13.1 | 12.8 | 13.1 | top |  |
| 26 | Windtalker's Wristguards (19582) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top |  |
| 27 | Mighty Armsplints of the Tiger (10147, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 28 | Mercurial Bracers of the Tiger (10156, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 29 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 30 | Masterwork Bracers of the Tiger (10265, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 31 | Emberplate Armguards of the Tiger (11767, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 32 | Supreme Bracers of the Tiger (15436, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 33 | Triumphant Bracers of the Tiger (15679, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 36 | Beaststalker's Bindings (16681) | 8.6 |  |  | 3.3 | 11.9 | 12.7 | 11.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Bracers (16710) | 8.6 |  |  | 3.3 | 11.9 | 12.6 | 11.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Gordok Bracers of Power (18533) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | guide |  |
| 61 | Wristguards of Heroism (226865) | 8.2 |  |  | 3.1 | 11.3 | 11.4 | 11.3 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 62 | Bracers of Valor (16735) | 7.4 |  |  | 3.5 | 10.9 | 11.0 | 10.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Imperial Plate Bracers (12425) | 6.8 |  |  | 4.1 | 10.9 | 10.8 | 10.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 87 | Lightforge Bracers (16722) | 8.9 |  |  | 0.3 | 9.2 | 9.3 | 9.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Wildheart Bracers (16714) | 3.7 |  |  | 3.5 | 7.2 | 7.0 | 7.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Bindings of Elements (16671) | 0.7 |  |  | 0.3 | 0.9 | 5.7 | 1.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.2 | 1.0 | 1.1 | 1.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Devout Bracers (16697) | 0.5 |  |  | 0.2 | 0.8 | 0.9 | 0.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Magister's Bindings (16683) | 0.5 |  |  | 0.2 | 0.7 | 0.8 | 0.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1909 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great-Horn Gauntlets (278537) | 26.7 |  |  |  | 26.7 | 44.0 | 26.9 | top |  |
| 2 | Songwood Grasps (278941) | 8.8 |  |  |  | 8.8 | 38.0 | 9.1 | top |  |
| 3 | Gloves of Stolen Divinity (280209) | 31.9 |  |  |  | 31.9 | 33.1 | 32.0 | top |  |
| 4 | Godhunter Grips (278390) | 24.1 |  |  |  | 24.1 | 32.5 | 24.1 | top |  |
| 5 | Grips of Fading Life (278239) | 32.3 |  |  |  | 32.3 | 32.0 | 32.4 | top | yes |
| 6 | Legionmaster's Handgrips (278988) | 12.2 |  |  |  | 12.2 | 31.5 | 12.4 | top |  |
| 7 | Gloves of Bitter Service (278464) | 14.6 |  |  |  | 14.6 | 31.5 | 14.7 | top |  |
| 8 | Voone's Vice Grips (13963) | 6.2 |  |  |  | 6.2 | 30.3 | 6.3 | top, guide |  |
| 9 | Stormshroud Gloves (21278) | 10.3 |  |  | 1.5 | 11.7 | 27.9 | 11.9 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 10 | Starbreaker Gauntlets (278496) | 26.8 |  |  |  | 26.8 | 26.7 | 26.9 | top |  |
| 11 | Gauntlets of Heroism (226861) | 23.5 |  |  | 3.1 | 26.6 | 26.7 | 26.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Longwatch Handguards (278205) | 24.8 |  |  |  | 24.8 | 26.5 | 24.8 | top |  |
| 13 | Raider Gauntlets (272095) | 25.9 |  |  |  | 25.9 | 25.9 | 26.0 | top, guide |  |
| 14 | Gemcutter's Grips (278918) | 25.5 |  |  |  | 25.5 | 25.5 | 25.6 | top |  |
| 15 | Gauntlets of Accuracy (18349) | 8.5 |  |  |  | 8.5 | 24.9 | 8.6 | top, guide |  |
| 16 | Gauntlets of Glory (280899) | 20.6 |  |  | 3.7 | 24.3 | 24.7 | 24.3 | top, current: Battlegear of Glory: 3 piece bonus not modelled |  |
| 17 | Raider Gloves (272099) | 23.4 |  |  |  | 23.4 | 24.5 | 23.4 | top |  |
| 18 | Thunderwake Handguards (278510) | 2.2 |  |  |  | 2.2 | 24.3 | 2.3 | top |  |
| 19 | Bloodmail Gauntlets (14615) | 18.3 |  |  | 4.7 | 23.0 | 23.3 | 23.1 | top |  |
| 20 | Timbermaw Brawlers (19049) | 23.0 |  |  |  | 23.0 | 23.2 | 23.0 | top, guide |  |
| 21 | Death Grips (18722) | 15.7 |  |  |  | 15.7 | 23.0 | 15.8 | guide |  |
| 22 | Raider Gauntlets (272096) | 22.4 |  |  |  | 22.4 | 22.4 | 22.4 | top |  |
| 23 | Gauntlets of Glory (273945) | 17.9 |  |  | 3.7 | 21.7 | 22.0 | 21.7 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 25 | Raider Gloves (272100) | 20.3 |  |  |  | 20.3 | 21.2 | 20.3 | top |  |
| 26 | Talons of the Iron Raven (279503) | 20.3 |  |  |  | 20.3 | 20.3 | 20.3 | top |  |
| 27 | Devilsaur Gauntlets (15063) | 19.7 |  |  | 0.3 | 20.0 | 20.1 | 20.0 | top, guide |  |
| 29 | Vice Grips of the Tiger (9640, suffix 701) | 19.1 |  |  |  | 19.1 | 19.1 | 19.1 | top |  |
| 30 | Reiver Claws (13162) | 18.6 |  |  |  | 18.6 | 18.9 | 18.7 | top |  |
| 32 | Shadowcraft Gloves (16712) | 14.6 |  |  | 3.3 | 17.8 | 18.4 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Gauntlets of Valor (16737) | 14.2 |  |  | 3.5 | 17.7 | 17.5 | 17.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Dreadmist Wraps (16705) | 1.0 |  |  | 0.2 | 1.2 | 17.1 | 1.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Handguards of Glory (280905) | 16.4 |  |  |  | 16.4 | 16.5 | 16.4 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 65 | Heavy Thorium Gauntlets (279264) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | guide |  |
| 66 | Savage Gladiator Grips (11730) | 9.2 |  |  | 5.9 | 15.2 | 15.6 | 15.2 | set partner |  |
| 75 | Gauntlets of Elements (16672) | 0.7 |  |  | 0.3 | 1.0 | 15.1 | 1.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Handguards of Glory (273949) | 14.3 |  |  |  | 14.3 | 14.4 | 14.3 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 100 | Imperial Plate Gauntlets (250589) | 9.1 |  |  | 4.1 | 13.3 | 13.1 | 13.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 108 | Beaststalker's Gloves (16676) | 8.2 |  |  | 3.3 | 11.5 | 12.2 | 11.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Handguards of Heroism (226870) | 8.9 |  |  | 3.1 | 12.0 | 11.9 | 12.0 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 119 | Lightforge Gauntlets (16724) | 10.4 |  |  | 0.3 | 10.7 | 10.4 | 10.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Blessed Plate Gauntlet (250588) | 4.6 |  |  | 4.8 | 9.4 | 9.4 | 9.4 | set partner |  |
| 170 | Wildheart Gloves (16717) | 0.2 |  |  | 3.5 | 3.7 | 3.7 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Gloves (16684) | 0.7 |  |  | 0.2 | 1.0 | 1.0 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Devout Gloves (16692) | 0.6 |  |  | 0.2 | 0.9 | 1.0 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1780 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 21.2 |  |  |  | 21.2 | 40.9 | 21.3 | top |  |
| 2 | Moonsplitter Cord (278308) | 23.4 |  |  |  | 23.4 | 40.7 | 23.6 | top | yes |
| 3 | Warbelt of the Wildlord (279497) | 20.0 |  |  |  | 20.0 | 32.0 | 20.1 | top |  |
| 4 | Shattering Star Girdle (278303) | 22.8 |  |  |  | 22.8 | 30.9 | 22.9 | top |  |
| 5 | Marksman's Girdle (22232) | 11.8 |  |  |  | 11.8 | 28.5 | 11.9 | top |  |
| 6 | Girdle of the Drowned (278424) | 13.0 |  |  |  | 13.0 | 28.3 | 13.0 | top |  |
| 7 | Frost Giant Belt (279517) | 27.6 |  |  |  | 27.6 | 27.5 | 27.7 | top |  |
| 8 | Brigam Girdle (13142) | 11.2 |  |  |  | 11.2 | 26.7 | 11.3 | top, guide |  |
| 9 | Defiler's Plate Girdle (20204) | 22.6 |  |  | 3.3 | 25.8 | 25.9 | 25.9 | top |  |
| 10 | Wildkeeper's Cord (278204) | 1.8 |  |  |  | 1.8 | 25.4 | 1.9 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 21.7 |  |  | 3.3 | 25.0 | 25.1 | 25.0 | top |  |
| 12 | Defiler's Leather Girdle (20190) | 21.5 |  |  | 3.3 | 24.8 | 24.9 | 24.9 | top |  |
| 13 | Valiant's Waistguard (272403) | 23.6 |  |  |  | 23.6 | 24.5 | 23.6 | top, guide |  |
| 14 | Belt of Faded Steps (278416) | 23.5 |  |  |  | 23.5 | 23.6 | 23.6 | top |  |
| 15 | Might of the Timbermaw (19044) | 23.0 |  |  |  | 23.0 | 23.2 | 23.0 | top, guide |  |
| 16 | Waistguard of Hidden Splendor (278916) | 20.8 |  |  |  | 20.8 | 21.7 | 20.9 | top |  |
| 17 | Cord of Ancient Burden (278497) | 20.0 |  |  |  | 20.0 | 21.2 | 20.0 | top |  |
| 18 | Defiler's Lamellar Girdle (20177) | 20.9 |  |  |  | 20.9 | 21.0 | 21.0 | top |  |
| 19 | Bloodmail Belt (14614) | 15.7 |  |  | 4.7 | 20.4 | 20.7 | 20.4 | top |  |
| 20 | Omokk's Girth Restrainer (13959) | 20.4 |  |  |  | 20.4 | 20.5 | 20.5 | top, guide |  |
| 21 | Winterhide Cinch (278616) | 20.0 |  |  |  | 20.0 | 20.2 | 20.0 | top, current |  |
| 22 | Belt of Heroism (226864) | 16.8 |  |  | 3.1 | 20.0 | 20.2 | 20.0 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 24 | Shadowcraft Belt (16713) | 14.6 |  |  | 3.3 | 17.8 | 18.4 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Defiler's Lamellar Girdle (20179) | 18.0 |  |  |  | 18.0 | 18.2 | 18.1 | top |  |
| 28 | Belt of Valor (16736) | 14.4 |  |  | 3.5 | 17.9 | 18.0 | 17.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Cliff Walker's Cinch (260184) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | guide |  |
| 52 | Waistguard of Heroism (226866) | 12.9 |  |  | 3.1 | 16.0 | 16.1 | 16.0 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 53 | Blessed Plate Belt (250592) | 11.3 |  |  | 4.8 | 16.1 | 15.7 | 16.1 | set partner |  |
| 55 | Lightforge Belt (16723) | 8.0 |  |  | 0.3 | 8.3 | 15.9 | 8.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Beaststalker's Belt (16680) | 11.5 |  |  | 3.3 | 14.7 | 15.0 | 14.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Defiler's Mail Girdle (20195) | 10.5 |  |  | 3.3 | 13.8 | 14.4 | 13.9 | set partner |  |
| 92 | Imperial Plate Belt (12424) | 9.1 |  |  | 4.1 | 13.2 | 13.0 | 13.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 139 | Cord of Elements (16673) | 6.8 |  |  | 0.3 | 7.1 | 6.9 | 7.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Wildheart Belt (16716) | 0.6 |  |  | 3.5 | 4.2 | 4.3 | 4.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dreadmist Belt (16702) | 1.0 |  |  | 0.2 | 1.2 | 1.3 | 1.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Belt (16685) | 0.7 |  |  | 0.2 | 0.9 | 1.0 | 0.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Belt (16696) | 0.4 |  |  | 0.2 | 0.6 | 0.7 | 0.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2135 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 31.8 |  |  |  | 31.8 | 62.8 | 32.1 | top, current | yes |
| 2 | Legplates of Glory (280901) | 29.5 |  |  | 3.7 | 33.2 | 50.9 | 33.3 | top, guide: Battlegear of Glory: 3 piece bonus not modelled |  |
| 3 | Outrider's Chain Leggings (22673) | 30.2 |  |  |  | 30.2 | 48.2 | 30.4 | top |  |
| 4 | Leggings of the White Summit (278319) | 27.5 |  |  |  | 27.5 | 48.0 | 27.7 | top |  |
| 5 | Outrider's Plate Legguards (22651) | 31.6 |  |  |  | 31.6 | 47.2 | 31.7 | top, guide |  |
| 6 | Legplates of Glory (273944) | 25.3 |  |  | 3.7 | 29.0 | 43.5 | 29.1 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 7 | Legplates of Predatory Instinct (278411) | 19.2 |  |  |  | 19.2 | 42.2 | 19.3 | top |  |
| 8 | Mortal King Legguards (278486) | 38.2 |  |  |  | 38.2 | 38.9 | 38.3 | top |  |
| 9 | Dreadspun Legwraps (278934) | 12.4 |  |  |  | 12.4 | 36.5 | 12.6 | top |  |
| 10 | Undertow Legplates (278932) | 34.8 |  |  |  | 34.8 | 34.7 | 34.9 | top |  |
| 11 | Cloudkeeper Legplates (14554) | 26.2 | 7.8 |  |  | 34.0 | 34.6 | 34.0 | top |  |
| 12 | Nightsaber Leggings (279488) | 17.2 |  |  |  | 17.2 | 34.5 | 17.3 | top |  |
| 13 | Plaguehound Leggings (18736) | 17.2 |  |  |  | 17.2 | 34.4 | 17.3 | top, guide |  |
| 14 | Blademaster Leggings (12963) | 18.2 |  |  |  | 18.2 | 34.0 | 18.3 | top, guide |  |
| 15 | Prestor's Stride (278553) | 15.6 |  |  |  | 15.6 | 32.7 | 15.7 | top |  |
| 16 | Warbear Woolies (15065) | 30.3 |  |  |  | 30.3 | 30.5 | 30.3 | top |  |
| 17 | Legplates of Heroism (226859) | 26.5 |  |  | 3.1 | 29.6 | 29.6 | 29.6 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 18 | Legguards of Bitter Cold (278611) | 29.4 |  |  |  | 29.4 | 29.3 | 29.5 | top |  |
| 19 | Leggings of Borrowed Flesh (278436) | 27.5 |  |  |  | 27.5 | 29.4 | 27.6 | top |  |
| 20 | Outrider's Leather Pants (22740) | 26.8 |  |  |  | 26.8 | 28.8 | 26.9 | top |  |
| 21 | Azerothium Legplates (279265) | 28.3 |  |  |  | 28.3 | 28.8 | 28.3 | top |  |
| 23 | Defias Enforcer's Legguards (276746) | 11.2 |  |  |  | 11.2 | 27.9 | 11.3 | unvalued: set not in the sim |  |
| 24 | Dusksong Dungarees (278294) | 25.9 |  |  |  | 25.9 | 27.8 | 26.0 | top |  |
| 25 | Legplates of Valor (16732) | 23.1 |  |  | 3.5 | 26.6 | 26.6 | 26.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Devilsaur Leggings (15062) | 25.7 |  |  | 0.3 | 26.0 | 26.0 | 26.1 | top, guide |  |
| 27 | Savage Gladiator Leggings (11728) | 19.4 |  |  | 5.9 | 25.3 | 26.0 | 25.3 | top |  |
| 29 | Black Dragonscale Leggings (15052) | 18.1 |  |  | 6.5 | 24.6 | 24.0 | 24.6 | top |  |
| 39 | Beaststalker's Pants (16678) | 18.8 |  |  | 3.3 | 22.1 | 23.2 | 22.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Bloodmail Legguards (14612) | 18.0 |  |  | 4.7 | 22.8 | 23.1 | 22.8 | set partner |  |
| 50 | Stormshroud Pants (15057) | 20.0 |  |  | 1.5 | 21.4 | 22.3 | 21.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 71 | Lightforge Legplates (16728) | 19.8 |  |  | 0.3 | 20.1 | 20.1 | 20.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Shadowcraft Pants (16709) | 14.4 |  |  | 3.3 | 17.7 | 19.0 | 17.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Handcrafted Mastersmith Leggings (13498) | 18.4 |  |  |  | 18.4 | 17.8 | 18.4 | guide |  |
| 92 | Imperial Plate Leggings (12429) | 13.7 |  |  | 4.1 | 17.8 | 17.5 | 17.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 99 | Legguards of Glory (280907) | 17.6 |  |  |  | 17.6 | 17.2 | 17.6 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 105 | Legguards of Heroism (226868) | 12.6 |  |  | 3.1 | 15.7 | 15.6 | 15.7 | unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 106 | Magister's Leggings (16687) | 1.2 |  |  | 0.2 | 1.4 | 15.7 | 1.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Legguards of Glory (273948) | 14.5 |  |  |  | 14.5 | 14.2 | 14.5 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 118 | Wildheart Kilt (16719) | 9.6 |  |  | 3.5 | 13.1 | 12.9 | 13.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Blessed Plate Leggings (250591) | 6.6 |  |  | 4.8 | 11.4 | 11.4 | 11.4 | set partner |  |
| 164 | Krol'dok Warplate Legplates (287013) | 6.7 |  |  |  | 6.7 | 6.7 | 6.7 | unvalued: set not in the sim |  |
| 181 | Dreadmist Leggings (16699) | 1.3 |  |  | 0.2 | 1.5 | 1.7 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Kilt of Elements (16668) | 1.1 |  |  | 0.3 | 1.3 | 1.4 | 1.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Skirt (16694) | 1.0 |  |  | 0.2 | 1.2 | 1.3 | 1.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (49 of 1785 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovewalker Treads (278211) | 18.3 |  |  |  | 18.3 | 34.7 | 18.4 | top |  |
| 2 | Battleboots of Heroism (226857) | 15.5 |  |  | 3.1 | 18.6 | 34.0 | 18.7 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Boots of Emerald Lightning (278444) | 13.0 |  |  |  | 13.0 | 33.0 | 13.1 | top |  |
| 4 | Bloodmail Boots (14616) | 11.6 |  |  | 4.7 | 16.3 | 32.2 | 16.4 | top |  |
| 5 | Summitrider Footpads (278274) | 2.1 |  |  |  | 2.1 | 32.1 | 2.3 | top |  |
| 6 | Ashleaf Treads (278409) | 13.1 |  |  |  | 13.1 | 31.8 | 13.2 | top |  |
| 7 | Greaves of Glory (280900) | 27.9 |  |  | 3.7 | 31.7 | 31.6 | 31.7 | top, guide: Battlegear of Glory: 3 piece bonus not modelled | yes |
| 8 | Greaves of Glory (273947) | 25.6 |  |  | 3.7 | 29.3 | 29.3 | 29.4 | top, unvalued: Battlegear of Glory: 3 piece bonus not modelled |  |
| 9 | Monolith Sabatons (278439) | 13.1 |  |  |  | 13.1 | 28.5 | 13.2 | top |  |
| 10 | Windreaver Greaves (13967) | 11.2 |  |  |  | 11.2 | 27.9 | 11.3 | top, guide |  |
| 11 | Direclaw Greaves (278459) | 27.7 |  |  |  | 27.7 | 27.4 | 27.8 | top |  |
| 12 | Stillwater Striders (278930) | 25.1 |  |  |  | 25.1 | 26.9 | 25.2 | top |  |
| 13 | Pulsewalker Boots (278919) | 23.8 |  |  |  | 23.8 | 25.5 | 23.9 | top |  |
| 14 | Sabatons of Heroism (226871) | 10.1 |  |  | 3.1 | 13.2 | 24.2 | 13.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 15 | Foreststalker Treads (278480) | 22.5 |  |  |  | 22.5 | 24.1 | 22.6 | top |  |
| 16 | Savage Gladiator Greaves (11731) | 15.3 |  |  | 5.9 | 21.2 | 21.8 | 21.2 | top |  |
| 17 | Rootbreaker Boots (278214) | 21.2 |  |  |  | 21.2 | 21.5 | 21.2 | top |  |
| 18 | Shadowcraft Boots (16711) | 12.1 |  |  | 3.3 | 15.3 | 21.1 | 15.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Shriekstep Slippers (278463) | 0.4 |  |  |  | 0.4 | 20.8 | 0.5 | top |  |
| 20 | Defiler's Plate Greaves (20208) | 17.1 |  |  | 3.3 | 20.4 | 20.7 | 20.4 | top |  |
| 21 | Drudge Boots (21532) | 19.6 |  |  |  | 19.6 | 20.2 | 19.6 | top |  |
| 22 | Boots of Hidden Tracks (278503) | 17.1 |  |  |  | 17.1 | 18.6 | 17.1 | top |  |
| 23 | Dunestalker's Boots (20715) | 17.3 |  |  |  | 17.3 | 18.1 | 17.3 | top |  |
| 24 | Masterwork Boots of the Tiger (10270, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 25 | Supreme Shoes of the Tiger (15435, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 26 | Triumphant Sabatons of the Tiger (15678, suffix 708) | 17.6 |  |  |  | 17.6 | 17.8 | 17.6 | top |  |
| 27 | Battlechaser's Greaves (12555) | 17.5 |  |  |  | 17.5 | 17.8 | 17.5 | top, guide |  |
| 29 | Hyperion Greaves of the Tiger (10385, suffix 707) | 17.0 |  |  |  | 17.0 | 17.2 | 17.0 | top |  |
| 30 | Exalted Sabatons of the Tiger (14978, suffix 707) | 17.0 |  |  |  | 17.0 | 17.2 | 17.0 | top |  |
| 32 | Greaves of Withering Despair (22240) | 1.3 |  |  |  | 1.3 | 17.1 | 1.4 | guide |  |
| 47 | Defiler's Leather Boots (20186) | 12.7 |  |  | 3.3 | 15.9 | 16.5 | 16.0 | set partner |  |
| 50 | Beaststalker's Boots (16675) | 12.0 |  |  | 3.3 | 15.2 | 16.3 | 15.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Lavawalker Greaves (13527) | 8.6 |  |  |  | 8.6 | 16.2 | 8.7 | guide |  |
| 63 | Blessed Plate Boots (250587) | 9.8 |  |  | 4.8 | 14.6 | 14.3 | 14.6 | set partner |  |
| 77 | Imperial Plate Boots (12426) | 9.9 |  |  | 4.1 | 14.0 | 13.8 | 14.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Boots of Valor (16734) | 10.2 |  |  | 3.5 | 13.7 | 13.9 | 13.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Defiler's Chain Greaves (20154) | 9.1 |  |  | 3.3 | 12.3 | 13.2 | 12.4 | set partner |  |
| 86 | Defiler's Mail Greaves (20199) | 9.1 |  |  | 3.3 | 12.3 | 13.2 | 12.4 | set partner |  |
| 89 | Furbolg Berserker's Boots (287033) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | guide |  |
| 96 | Sabatons of Glory (280906) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 109 | Sabatons of Glory (273951) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | unvalued: Battleplate of Glory: 3 piece bonus not modelled |  |
| 111 | Defias Enforcer's Prowlers (287021) | 10.0 |  |  |  | 10.0 | 9.9 | 10.1 | unvalued: set not in the sim |  |
| 122 | Lightforge Boots (16725) | 8.8 |  |  | 0.3 | 9.0 | 8.9 | 9.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Boots of Elements (16670) | 5.5 |  |  | 0.3 | 5.7 | 6.1 | 5.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Wildheart Boots (16715) | 0.7 |  |  | 3.5 | 4.2 | 4.3 | 4.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Dreadmist Sandals (16704) | 1.3 |  |  | 0.2 | 1.5 | 1.7 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Magister's Boots (16682) | 0.7 |  |  | 0.2 | 1.0 | 1.1 | 1.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Sandals (16691) | 0.6 |  |  | 0.2 | 0.9 | 1.0 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 1.0 | 0.9 | unvalued: set not in the sim |  |

## finger (36 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 19.5 |  |  |  | 19.5 | 44.8 | 19.6 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 8.3 |  |  |  | 8.3 | 32.5 | 8.4 | top |  |
| 3 | Ring of Last Light (278311) | 19.3 |  |  |  | 19.3 | 32.0 | 19.4 | top |  |
| 4 | Don Julio's Band (19325) | 15.4 |  |  |  | 15.4 | 31.5 | 15.6 | top, current |  |
| 5 | Warden's Signet of Ferocity (275981) | 12.2 |  |  |  | 12.2 | 27.6 | 12.3 | top, guide |  |
| 6 | Watcher's Signet of Ferocity (275976) | 10.8 |  |  |  | 10.8 | 26.3 | 10.9 | top |  |
| 7 | Cutthroat's Signet (272408) | 8.4 |  |  |  | 8.4 | 24.8 | 8.5 | top, guide |  |
| 8 | Tracker's Signet of Ferocity (275972) | 8.8 |  |  |  | 8.8 | 24.3 | 8.8 | top |  |
| 9 | Initiate's Signet of Ferocity (275968) | 7.4 |  |  |  | 7.4 | 22.9 | 7.5 | top |  |
| 10 | Blackstone Ring (17713) | 7.2 |  |  |  | 7.2 | 22.7 | 7.3 | top, guide |  |
| 11 | Loop of Lingering Echoes (278433) | 22.5 |  |  |  | 22.5 | 22.4 | 22.5 | top |  |
| 12 | Tarnished Elven Ring (18500) | 5.8 |  |  |  | 5.8 | 21.9 | 5.8 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 1.4 |  |  |  | 1.4 | 21.9 | 1.5 | top |  |
| 14 | Signet of Darkhallow (278981) | 1.7 |  |  |  | 1.7 | 20.6 | 1.8 | top |  |
| 15 | Signet of the Soulless Rider (284102) | 10.1 |  |  | 1.0 | 11.0 | 18.5 | 11.1 | top |  |
| 16 | Venomvessel Ring (280015) | 0.9 |  |  |  | 0.9 | 18.3 | 1.0 | top, guide |  |
| 17 | Rune Band of Wizardry (22339) | 1.2 |  |  |  | 1.2 | 16.9 | 1.3 | top, guide |  |
| 18 | Channeler's Ring (272406) | 0.7 |  |  |  | 0.7 | 16.3 | 0.7 | top |  |
| 19 | Ring of Demonic Guile (18314) | 0.3 |  |  |  | 0.3 | 16.0 | 0.4 | top, guide |  |
| 20 | Legionnaire's Band (19510) | 14.9 |  |  |  | 14.9 | 15.2 | 15.0 | top |  |
| 21 | Engraved Band (260219) | 14.9 |  |  |  | 14.9 | 14.7 | 14.9 | top, guide |  |
| 22 | Painweaver Band (13098) | 14.4 |  |  |  | 14.4 | 14.8 | 14.5 | top, guide |  |
| 23 | Opal Ring of the Tiger (11980, suffix 699) | 13.8 |  |  |  | 13.8 | 14.0 | 13.8 | top |  |
| 24 | Prismatic Band of the Tiger (12017, suffix 698) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | top |  |
| 25 | Band of the Better Half (284716) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | top, current | yes |
| 26 | Myrmidon's Signet (2246) | 12.5 |  |  |  | 12.5 | 12.7 | 12.5 | top |  |
| 27 | Peridot Circle of the Tiger (11979, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 28 | Vermilion Band of the Tiger (11992, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 29 | Granite Ring of the Tiger (12005, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 30 | Jungle Ring of the Tiger (12016, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top |  |
| 31 | Nighthunt Signet (278547) | 12.4 |  |  |  | 12.4 | 12.7 | 12.4 | top |  |
| 33 | Queen Guard's Royal Seal (284282) | 12.5 |  |  |  | 12.5 | 12.6 | 12.5 | top |  |
| 34 | Legionnaire's Band (19511) | 12.3 |  |  |  | 12.3 | 12.5 | 12.3 | top |  |
| 36 | Drakeclaw Band of the Tiger (10795, suffix 695) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top |  |
| 54 | Band of the Ogre King (18522) | 10.6 |  |  |  | 10.6 | 10.4 | 10.6 | guide |  |
| 158 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 10.0 | 12.1 |  |  | 22.1 | 22.5 | 22.2 | top, current | yes |
| 2 | Heart of Wyrmthalak (22321) | 0.0 | 20.4 |  |  | 20.4 | 20.4 | 20.4 | top, current | yes |
| 3 | Hand of Justice (11815) | 3.9 | 16.4 |  |  | 20.3 | 20.1 | 20.3 | top, guide |  |
| 4 | Prism of Duality (278304) | 0.4 |  |  |  | 0.4 | 19.2 | 0.4 | top |  |
| 5 | Darkmoon Card: Maelstrom (19289) | 0.0 | 18.8 |  |  | 18.8 | 18.8 | 18.8 | top |  |
| 6 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 16.0 | 0.4 | top, guide |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top |  |
| 8 | Rune of the Guard Captain (19120) | 4.8 |  |  |  | 4.8 | 15.6 | 4.9 | top, guide |  |
| 9 | Behemoth Bones (280065) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 10 | The Hanging Thread (278939) | 10.4 |  |  |  | 10.4 | 10.1 | 10.4 | top |  |
| 11 | Inverted Stopwatch (278975) | 10.2 |  |  |  | 10.2 | 9.1 | 10.3 | top |  |
| 12 | Counterattack Lodestone (18537) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top, guide |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 14 | Cannonball Runner (13382) | 0.1 |  |  |  | 0.1 | 8.0 | 0.2 | top, guide: unmodelled use |  |
| 15 | Lucky Shovelnose Tuft (280060) | 7.8 |  |  |  | 7.8 | 7.5 | 7.8 | top, guide |  |
| 16 | Flamebreak Talisman (280071) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 17 | Vigilance Charm (18370) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | top, guide |  |
| 18 | Infernal Lasso (219345) | 0.3 | 6.3 |  |  | 6.6 | 6.6 | 6.6 | top |  |
| 19 | Thaelemaches' Talisman (276337) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top, guide |  |
| 20 | Jewel of the Guard Captain (270225) | 5.3 |  |  |  | 5.3 | 5.5 | 5.4 | top |  |
| 21 | Everlook Delivery Bot (274760) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 22 | Scalding Flamehoof (280074) | 5.2 |  |  |  | 5.2 | 5.4 | 5.2 | top, guide |  |
| 23 | Winds of Tanaris (286556) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | top |  |
| 30 | Defiler's Talisman (20072) | 0.6 |  |  |  | 0.6 | 0.8 | 0.7 | unvalued: unmodelled use |  |
| 31 | Defiler's Talisman (21115) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | unvalued: unmodelled use |  |
| 42 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 56 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 116 | Adaptive Combat Assistant (272437) | 0.0 | -0.3 |  |  | -0.3 | -0.3 | -0.3 | guide |  |

## mainhand (66 of 1659 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drazhuul, Harvester of Empires (278678) | 19.0 |  | 70.5 |  | 89.5 | 114.1 | 89.7 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 21.8 | 27.5 | 62.5 |  | 111.8 | 111.3 | 111.8 | top, top two-hand | yes |
| 3 | Abysswalker Greathammer (280206) | 20.5 | 30.3 | 46.2 |  | 97.0 | 96.6 | 97.0 | top, top two-hand |  |
| 4 | Destiny (647) | 7.1 | 82.5 |  |  | 89.6 | 89.3 | 89.6 | top, top two-hand, current |  |
| 5 | Strataspike (278614) | 24.4 |  | 54.5 |  | 79.0 | 80.7 | 79.1 | top, top two-hand |  |
| 6 | Temerabor, Greatsword of Reckoning (278478) | 28.0 |  | 46.8 |  | 74.8 | 74.6 | 74.8 | top, top two-hand |  |
| 7 | Blackmaw Chopper (278669) | 19.2 |  | 29.3 |  | 48.5 | 73.7 | 48.6 | top, top two-hand |  |
| 8 | Worldspine Maul (278427) | 28.1 |  | 35.9 |  | 64.0 | 64.1 | 64.1 | top, top two-hand |  |
| 9 | Hexcalibur (278661) | 20.9 |  | 40.1 |  | 61.0 | 60.5 | 61.1 | top, top two-hand |  |
| 10 | Arcanite Champion (12790) | 0.0 | 70.8 | -14.1 |  | 56.7 | 56.7 | 56.7 | top, top two-hand |  |
| 11 | Blackblade of Shahram (12592) | 0.0 | 33.5 | 15.6 |  | 49.1 | 49.1 | 49.1 | top, top two-hand, guide |  |
| 12 | The Blackrock Slicer (13285) | 0.0 | 35.9 | 8.5 |  | 44.4 | 44.4 | 44.4 | top |  |
| 13 | Dreampiercer (278202) | 16.6 |  | 24.0 |  | 40.6 | 40.2 | 40.6 | top |  |
| 14 | Brain Hacker (1263) | 10.9 | 22.6 | 2.6 |  | 36.1 | 36.7 | 36.2 | top |  |
| 15 | The Unstoppable Force (19323) | 33.7 |  | 0.6 |  | 34.3 | 34.8 | 34.4 | top, guide: unmodelled chance on hit |  |
| 16 | Arcanite Reaper (12784) | 21.0 |  | 13.7 |  | 34.7 | 34.0 | 34.7 | top |  |
| 17 | Demonshear (13348) | 0.0 | 19.5 | 14.5 |  | 33.9 | 33.9 | 33.9 | top |  |
| 18 | Blackhand Doomsaw (12583) | 0.0 | 39.7 | -6.7 |  | 33.0 | 33.0 | 33.0 | top |  |
| 19 | Flameslash Crescent (280056) | 23.9 |  | -14.4 |  | 9.5 | 32.9 | 9.7 | top |  |
| 20 | Warblade of Caer Darrow (13982) | 0.0 | 50.6 | -18.9 |  | 31.7 | 31.7 | 31.7 | top |  |
| 21 | Forest Defender's Axe (279260) | 15.4 |  | 9.9 |  | 25.3 | 25.0 | 25.3 | top, guide |  |
| 23 | Runeblade of Baron Rivendare (13505) | 0.0 |  | 23.0 |  | 23.0 | 23.0 | 23.0 | guide |  |
| 29 | Hammer of the Titans (12796) | 10.6 |  | 5.4 |  | 16.0 | 15.6 | 16.0 | unvalued: unmodelled chance on hit |  |
| 44 | Barbarous Blade (18520) | 26.4 |  | -28.9 |  | -2.6 | -2.8 | -2.5 | guide |  |
| 71 | Stoneslayer (9418) | 0.0 |  | -29.2 |  | -29.2 | -29.2 | -29.2 | unvalued: unmodelled chance on hit |  |
| 73 | Dark Iron Pulverizer (11608) | 0.0 |  | -29.6 |  | -29.6 | -29.6 | -29.6 | unvalued: unmodelled chance on hit |  |
| 86 | Darkspear (12802) | 0.0 |  | -37.5 |  | -37.5 | -37.5 | -37.5 | unvalued: unmodelled chance on hit |  |
| 87 | Blight (7959) | 0.0 |  | -37.6 |  | -37.6 | -37.6 | -37.6 | unvalued: unmodelled chance on hit |  |
| 105 | Truesilver Champion (7960) | 0.0 |  | -49.9 |  | -49.9 | -49.9 | -49.9 | unvalued: unmodelled chance on hit |  |
| 114 | Princess Theradras' Scepter (17766) | 0.0 |  | -53.5 |  | -53.5 | -53.5 | -53.5 | unvalued: unmodelled chance on hit |  |
| 122 | The Judge's Gavel (12528) | 0.0 |  | -59.5 |  | -59.5 | -59.5 | -59.5 | unvalued: unmodelled chance on hit |  |
| 130 | Smoldering Claw (12243) | 0.0 |  | -72.0 |  | -72.0 | -72.0 | -72.0 | unvalued: unmodelled chance on hit |  |
| 133 | Enchanted Azsharite Felbane Staff (10698) | 13.1 |  | -90.5 |  | -77.4 | -78.0 | -77.4 | unvalued: unmodelled use |  |
| 135 | Bleakwood Hew (12769) | 8.1 |  | -86.1 |  | -78.0 | -78.3 | -78.0 | unvalued: unmodelled chance on hit |  |
| 142 | Dark Iron Sunderer (11607) | 0.0 |  | -87.7 |  | -87.7 | -87.7 | -87.7 | unvalued: unmodelled chance on hit |  |
| 143 | Sprinter's Sword (18410) | 0.0 |  | -88.0 |  | -88.0 | -88.0 | -88.0 | unvalued: unmodelled chance on hit |  |
| 148 | Spire of the Stoneshaper (12532) | 3.7 |  | -96.9 |  | -93.2 | -93.1 | -93.2 | unvalued: unmodelled use |  |
| 177 | Deathbringer (17068) | 0.0 | 9.1 | -163.0 |  | -153.9 | -153.9 | -153.9 | top one-hand |  |
| 183 | Yjn'raathma, Sword of the Still Wind (278224) | 4.5 |  | -188.0 |  | -183.5 | -165.8 | -183.4 | top one-hand |  |
| 184 | Dreadmire Hatchet (278227) | 8.9 |  | -177.6 |  | -168.7 | -168.9 | -168.7 | top one-hand |  |
| 185 | Ironfoe (11684) | 0.0 | 67.3 | -236.3 |  | -169.0 | -169.0 | -169.0 | top one-hand |  |
| 186 | Teebu's Blazing Longsword (1728) | 0.0 | 9.3 | -178.3 |  | -169.0 | -169.0 | -169.0 | top one-hand, guide |  |
| 187 | Vis'kag the Bloodletter (17075) | 0.0 | 10.2 | -187.8 |  | -177.5 | -177.5 | -177.5 | top one-hand |  |
| 188 | Deepscar Knucklebreaker (278555) | 11.2 |  | -189.9 |  | -178.7 | -178.7 | -178.7 | top one-hand |  |
| 189 | Thrash Blade (17705) | 0.0 | 54.1 | -233.5 |  | -179.4 | -179.4 | -179.4 | top one-hand |  |
| 190 | Rumination (278218) | 7.9 |  | -195.2 |  | -187.3 | -187.6 | -187.3 | top one-hand |  |
| 191 | Dal'Rend's Sacred Charge (12940) | 12.8 |  | -209.5 | 8.2 | -188.5 | -188.2 | -188.5 | top one-hand |  |
| 192 | Ironwood Blade (279259) | 6.6 |  | -214.2 |  | -207.6 | -192.0 | -207.5 | guide |  |
| 200 | Blade of Senseless Slaughter (284101) | 10.2 |  | -215.6 | 1.0 | -204.4 | -204.5 | -204.4 | set partner |  |
| 206 | Greenhammer (279261) | 5.3 |  | -234.8 |  | -229.5 | -213.3 | -229.4 | guide |  |
| 209 | Demonfork (12621) | 0.0 |  | -215.3 |  | -215.3 | -215.3 | -215.3 | unvalued: unmodelled chance on hit |  |
| 245 | Quel'Serrar (18348) | 0.6 |  | -240.2 |  | -239.6 | -239.5 | -239.6 | guide |  |
| 268 | Serenity (12781) | 0.0 |  | -251.0 |  | -251.0 | -251.0 | -251.0 | unvalued: unmodelled chance on hit |  |
| 277 | Felstriker (12590) | 0.0 | 21.3 | -278.9 |  | -257.5 | -257.5 | -257.5 | guide |  |
| 287 | Eskhandar's Right Claw (18203) | 0.0 | 11.5 | -275.6 | 3.4 | -260.7 | -260.7 | -260.7 | set partner |  |
| 297 | Mirah's Song (15806) | 11.3 |  | -276.3 |  | -265.0 | -264.8 | -265.0 | guide |  |
| 300 | Flurry Axe (871) | 0.0 | 39.5 | -306.2 |  | -266.6 | -266.6 | -266.6 | guide |  |
| 331 | Silent Fang (13953) | 0.0 |  | -283.8 |  | -283.8 | -283.8 | -283.8 | unvalued: unmodelled chance on hit |  |
| 335 | Jang'thraze the Protector (9380) | 0.0 |  | -287.3 |  | -287.3 | -287.3 | -287.3 | unvalued: unmodelled use, chance on hit |  |
| 336 | Jang'thraze the Protector (11086) | 0.0 |  | -287.3 |  | -287.3 | -287.3 | -287.3 | unvalued: unmodelled use, chance on hit |  |
| 339 | Hurd Smasher (13198) | 0.0 |  | -289.1 |  | -289.1 | -289.1 | -289.1 | unvalued: unmodelled chance on hit |  |
| 351 | Fist of the Damned (10804) | 0.0 |  | -292.8 |  | -292.8 | -292.8 | -292.8 | unvalued: unmodelled chance on hit |  |
| 371 | Fist of Stone (17943) | 0.0 |  | -301.5 |  | -301.5 | -301.5 | -301.5 | unvalued: unmodelled chance on hit |  |
| 372 | Fist of Stone (17733) | 0.6 |  | -302.5 |  | -301.9 | -301.8 | -301.9 | unvalued: unmodelled chance on hit |  |
| 395 | Enchanted Azsharite Felbane Dagger (10697) | 5.9 |  | -320.7 |  | -314.8 | -315.0 | -314.8 | unvalued: unmodelled use |  |
| 409 | Julie's Dagger (6660) | 0.0 |  | -328.4 |  | -328.4 | -328.4 | -328.4 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 1703 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironwood Blade (279259) | 6.6 |  |  |  | 6.6 | 22.2 | 6.7 | top, top one-hand, guide |  |
| 2 | Yjn'raathma, Sword of the Still Wind (278224) | 4.5 |  |  |  | 4.5 | 22.1 | 4.6 | top, top one-hand |  |
| 3 | Bandalar's Grasp (278209) | 4.7 |  |  |  | 4.7 | 21.8 | 4.8 | top, top one-hand |  |
| 4 | Greenhammer (279261) | 5.3 |  |  |  | 5.3 | 21.5 | 5.4 | top, top one-hand, guide |  |
| 5 | Secare'alas, Edge of Shattering Skies (278461) | 0.8 |  |  |  | 0.8 | 21.3 | 0.9 | top, top one-hand |  |
| 6 | Shadowblade (2163) | 3.0 |  |  |  | 3.0 | 19.0 | 3.1 | top, top one-hand |  |
| 7 | Crystalline Rampart (278658) | 1.7 |  |  |  | 1.7 | 17.4 | 1.8 | top, top shield |  |
| 8 | Observer's Shield (18485) | 0.7 |  |  |  | 0.7 | 16.4 | 0.8 | top, top shield |  |
| 9 | Triumphant Shield of the Tiger (15687, suffix 699) | 13.8 |  |  |  | 13.8 | 14.0 | 13.8 | top, top shield |  |
| 10 | Eskhandar's Left Claw (18202) | 9.9 |  |  | 3.4 | 13.2 | 13.5 | 13.2 | top, top one-hand |  |
| 11 | Grove Subjugator's Blade (287034) | 13.1 |  |  |  | 13.1 | 13.5 | 13.2 | top, top one-hand |  |
| 12 | Mercurial Guard of the Tiger (10158, suffix 698) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | top, top shield |  |
| 13 | Masterwork Shield of the Tiger (10271, suffix 698) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | top, top shield |  |
| 14 | Hyperion Shield of the Tiger (10367, suffix 698) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | top, top shield |  |
| 15 | Exalted Shield of the Tiger (14982, suffix 698) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | top, top shield |  |
| 16 | Dreadguard's Protector (18756) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top, top shield |  |
| 17 | Heartseeker (12783) | 12.2 |  |  |  | 12.2 | 12.8 | 12.3 | top, top one-hand |  |
| 18 | Demon Guard of the Tiger (10366, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top, top shield |  |
| 19 | Impenetrable Wall of the Tiger (15667, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top, top shield |  |
| 20 | Magnificent Guard of the Tiger (15675, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top, top shield |  |
| 21 | Heroic Guard of the Tiger (15887, suffix 696) | 12.6 |  |  |  | 12.6 | 12.7 | 12.6 | top, top shield |  |
| 22 | Lefty's Brass Knuckle (22317) | 12.2 |  |  |  | 12.2 | 12.6 | 12.2 | top, top one-hand |  |
| 23 | Assassination Blade (13036) | 12.1 |  |  |  | 12.1 | 12.5 | 12.2 | top, top one-hand |  |
| 24 | Sacred Glade Talwar (278447) | 12.3 |  |  |  | 12.3 | 12.5 | 12.3 | top, top one-hand |  |
| 25 | The Jaw Breaker (22322) | 12.0 |  |  |  | 12.0 | 12.3 | 12.0 | top one-hand, top |  |
| 26 | Ornate Shield of the Tiger (10362, suffix 695) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top |  |
| 27 | Engraved Wall of the Tiger (10363, suffix 695) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top |  |
| 29 | Emerald Shield of the Tiger (10365, suffix 695) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top |  |
| 30 | Glorious Shield of the Tiger (14973, suffix 695) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top |  |
| 32 | Doomforged Straightedge (12535) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | top one-hand |  |
| 40 | Mirah's Song (15806) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top one-hand, guide |  |
| 41 | Deepscar Knucklebreaker (278555) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top one-hand |  |
| 83 | Dal'Rend's Tribal Guardian (12939) | 0.0 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | guide |  |
| 115 | Enchanted Azsharite Felbane Dagger (10697) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | unvalued: unmodelled use |  |
| 197 | Flurry Axe (871) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 199 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 202 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 204 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | Felstriker (12590) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 211 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## ranged (25 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalstring Hornbow (278666) | 5.2 |  |  |  | 5.2 | 22.4 | 5.3 | top |  |
| 2 | Wraithfang Knives (278260) | 4.0 |  |  |  | 4.0 | 21.2 | 4.1 | top |  |
| 3 | Satyr's Bow (18323) | 1.6 |  |  |  | 1.6 | 17.2 | 1.7 | top, guide |  |
| 4 | Blackcrow (12651) | 1.9 |  |  |  | 1.9 | 16.2 | 2.0 | top, guide |  |
| 5 | Deep Jungle Rifle (280020) | 5.0 |  |  |  | 5.0 | 12.7 | 5.0 | top, guide |  |
| 6 | Bloodseeker (19107) | 9.5 |  |  |  | 9.5 | 9.6 | 9.5 | top, current | yes |
| 7 | Precisely Calibrated Boomstick (2100) | 8.8 |  |  |  | 8.8 | 9.4 | 8.9 | top |  |
| 8 | Truesight Rifle (280083) | 7.8 |  |  |  | 7.8 | 8.0 | 7.9 | top |  |
| 9 | Archstrike Bow of the Tiger (15289, suffix 684) | 7.5 |  |  |  | 7.5 | 7.6 | 7.5 | top |  |
| 10 | Riphook (12653) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top |  |
| 11 | Starlight Throwing Knives (278540) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | top |  |
| 12 | Hawkeye Bow of the Tiger (15296, suffix 683) | 7.0 |  |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 13 | Guttbuster (13139) | 6.5 |  |  |  | 6.5 | 6.8 | 6.5 | top |  |
| 14 | Crystal Slugthrower (20722) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | top |  |
| 15 | Ancient Bone Bow (18680) | 6.0 |  |  |  | 6.0 | 6.5 | 6.0 | top |  |
| 16 | Assassin's Throwing Axe (21135) | 6.0 |  |  |  | 6.0 | 6.5 | 6.0 | top |  |
| 17 | Escape Plan (287026) | 6.0 |  |  |  | 6.0 | 6.5 | 6.0 | top |  |
| 18 | Flightblade Throwing Axe (13173) | 6.4 |  |  |  | 6.4 | 6.1 | 6.4 | top |  |
| 19 | Blasthorn Bow of the Tiger (15288, suffix 681) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | top |  |
| 20 | Quillfire Bow of the Tiger (15295, suffix 681) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | top |  |
| 21 | Burnside Rifle of the Tiger (15324, suffix 681) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | top |  |
| 22 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | top |  |
| 23 | Vicious Throwing Stars (270106) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | top |  |
| 25 | Houndmaster's Bow (11628) | 6.1 |  |  |  | 6.1 | 5.8 | 6.1 | top |  |
| 26 | Harpy Needler of the Tiger (15291, suffix 680) | 5.7 |  |  |  | 5.7 | 5.8 | 5.7 | top |  |

