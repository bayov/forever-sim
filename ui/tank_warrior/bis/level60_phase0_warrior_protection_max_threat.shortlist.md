# Shortlist: warrior_protection_max_threat

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2c085445551e405be576`, in 5m9s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 312.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 37.3965, Crit 15.1968, Parry 4.8301, Dodge 2.7410, Hit 1.4258, Strength 1.3383
- below 8% hit: Expertise 33.5109, Hit 29.8206, Crit 15.1852, Parry 3.9827, Dodge 2.2870, Strength 1.2739
- above 8% hit: Expertise 37.4775, Crit 15.2029, Parry 4.8128, Dodge 2.7495, Hit 1.7138, Strength 1.3385
- below 440 Defense: Expertise 34.3659, Crit 15.2371, Dodge -1.5945, Hit 1.5177, Strength 1.3316, BlockValue 1.0719
- above 440 Defense: Expertise 34.7349, Crit 15.3377, Parry 4.1174, Dodge 2.1204, Block 1.3932, Strength 1.3370

## head (39 of 1994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 78.2 |  |  |  | 78.2 | 133.6 | 78.8 | 75.7 | 73.3 | top, current |  |
| 2 | Helm of the Executioner (22411) | 59.3 |  |  |  | 59.3 | 99.7 | 59.8 | 56.0 | 52.8 | top, guide |  |
| 3 | Stalwart Helm (250599) | 44.0 |  |  |  | 44.0 | 99.5 | 44.6 | 41.5 | 38.9 | top |  |
| 4 | Crown of Heroism (226860) | 83.8 |  |  | 6.6 | 90.5 | 87.5 | 90.5 | 86.7 | 83.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Mask of the Unforgiven (13404) | 34.6 |  |  |  | 34.6 | 90.3 | 35.2 | 31.1 | 32.0 | top, guide |  |
| 6 | Scarlet Executioner's Guise (284086) | 39.5 |  |  |  | 39.5 | 80.5 | 39.9 | 38.8 | 38.0 | top |  |
| 7 | Faceguard of Heroism (226869) | 72.3 |  |  | 6.6 | 78.9 | 75.4 | 79.0 | 71.0 | 71.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Helm of Valor (16731) | 69.0 |  |  | 7.4 | 76.5 | 73.2 | 76.6 | 71.0 | 70.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Defias Enforcer's Mask (287019) | 74.2 |  |  |  | 74.2 | 68.5 | 74.3 | 69.8 | 69.0 | top, guide: set not in the sim |  |
| 10 | Eye of Rend (12587) | 61.7 |  |  |  | 61.7 | 74.0 | 61.9 | 60.5 | 59.4 | top |  |
| 11 | Outlaw's Collar (279253) | 73.5 |  |  |  | 73.5 | 70.2 | 73.8 | 67.2 | 70.8 | top, guide |  |
| 12 | Warbear Helm (252485) | 68.9 |  |  |  | 68.9 | 65.0 | 69.2 | 63.9 | 65.6 | top |  |
| 13 | Crown of Tyranny (13359) | 68.0 |  |  |  | 68.0 | 65.7 | 68.1 | 65.8 | 63.7 | top |  |
| 14 | Helm of Narv (2245) | 66.5 |  |  |  | 66.5 | 62.8 | 66.8 | 60.0 | 62.0 | top |  |
| 15 | Exalted Helmet of the Tiger (14979, suffix 723) | 62.9 |  |  |  | 62.9 | 60.0 | 63.1 | 56.4 | 59.3 | top |  |
| 16 | Dinofrill Casque (280019) | 61.8 |  |  |  | 61.8 | 59.1 | 62.0 | 55.9 | 58.1 | top |  |
| 17 | Ancient Giant's Gaze (284270) | 61.8 |  |  |  | 61.8 | 59.5 | 61.8 | 58.4 | 55.5 | top |  |
| 18 | Lightforge Helm (16727) | 60.4 |  |  | 1.3 | 61.7 | 59.0 | 61.8 | 57.0 | 55.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Tattered Leather Hood (18698) | 35.3 |  |  |  | 35.3 | 61.6 | 35.8 | 31.8 | 32.5 | top |  |
| 20 | Imperial Plate Helm (12427) | 53.8 |  |  | 7.5 | 61.2 | 59.1 | 61.3 | 58.4 | 56.0 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 21 | Hyperion Helm of the Tiger (10388, suffix 720) | 60.3 |  |  |  | 60.3 | 57.5 | 60.5 | 54.0 | 56.8 | top |  |
| 22 | Commander's Helm of the Tiger (10379, suffix 720) | 59.8 |  |  |  | 59.8 | 57.0 | 60.0 | 53.6 | 56.4 | top |  |
| 23 | Golem Skull Helm (11746) | 57.8 |  |  |  | 57.8 | 55.0 | 57.8 | 51.2 | 51.9 | top |  |
| 24 | Heroic Skullcap of the Tiger (14935, suffix 717) | 57.1 |  |  |  | 57.1 | 54.5 | 57.4 | 51.2 | 53.7 | top |  |
| 25 | The Black Helm (276071) | 57.2 |  |  |  | 57.2 | 54.5 | 57.3 | 50.4 | 50.7 | top |  |
| 26 | Enchanted Thorium Helm (12620) | 57.1 |  |  |  | 57.1 | 54.4 | 57.2 | 49.7 | 50.3 | guide |  |
| 27 | Glorious Headdress of the Tiger (14969, suffix 717) | 56.9 |  |  |  | 56.9 | 54.2 | 57.1 | 51.0 | 53.5 | top |  |
| 28 | Emerald Helm of the Tiger (10279, suffix 717) | 56.5 |  |  |  | 56.5 | 53.9 | 56.8 | 50.8 | 53.3 | top |  |
| 30 | Shadowcraft Cap (16707) | 48.7 |  |  | 6.3 | 55.0 | 52.0 | 55.4 | 49.4 | 53.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Beaststalker's Cap (16677) | 46.5 |  |  | 6.3 | 52.8 | 50.0 | 53.0 | 46.4 | 49.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Savage Gladiator Helm (11729) | 52.8 |  |  |  | 52.8 | 49.9 | 53.0 | 47.9 | 48.9 | unvalued: set not in the sim |  |
| 54 | Blessed Plate Helm (250593) | 39.6 |  |  | 8.8 | 48.4 | 47.0 | 48.5 | 46.0 | 44.0 | set partner |  |
| 101 | Coif of Elements (16667) | 31.5 |  |  | 1.3 | 32.8 | 31.6 | 32.8 | 30.9 | 29.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Cowl (16720) | 21.4 |  |  | 7.0 | 28.4 | 27.4 | 28.4 | 27.3 | 26.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Dreadmist Mask (16698) | 15.6 |  |  | 1.3 | 16.8 | 16.0 | 16.9 | 16.0 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Devout Crown (16693) | 13.2 |  |  | 1.3 | 14.6 | 13.8 | 14.6 | 13.8 | 12.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Magister's Crown (16686) | 11.4 |  |  | 1.3 | 12.7 | 12.2 | 12.8 | 12.1 | 11.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Twilight Cultist Cowl (20408) | 2.3 |  |  |  | 2.3 | 2.3 | 2.3 | 2.0 | 1.8 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Beads of Ogre Might (22150) | 20.4 |  |  |  | 20.4 | 47.9 | 20.7 | 20.2 | 19.8 | top, current |  |
| 2 | Horn of Ve'han (275736) | 10.9 |  |  |  | 10.9 | 47.0 | 11.3 | 8.5 | 9.8 | top, guide |  |
| 3 | Star of Mystaria (12103) | 7.2 |  |  |  | 7.2 | 43.8 | 7.5 | 7.0 | 6.5 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 40.2 |  |  |  | 40.2 | 37.6 | 40.5 | 35.8 | 40.2 | top, guide |  |
| 5 | Pendant of Celerity (22340) | 11.6 |  |  |  | 11.6 | 39.1 | 12.0 | 9.6 | 11.8 | top, guide |  |
| 6 | Everstaring Abomination Eye (284097) | 11.2 |  |  |  | 11.2 | 39.0 | 11.6 | 10.9 | 10.2 | top |  |
| 7 | Sentimental Locket (276740) | 10.8 |  |  |  | 10.8 | 38.8 | 11.1 | 10.8 | 10.7 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 7.8 |  |  |  | 7.8 | 35.8 | 8.1 | 7.6 | 7.0 | top |  |
| 9 | Artifact Seeker's Pendant (277202) | 30.8 |  |  |  | 30.8 | 28.9 | 30.9 | 28.5 | 30.0 | top |  |
| 10 | Mark of Fordring (15411) | 30.1 |  |  |  | 30.1 | 29.3 | 30.1 | 30.1 | 30.1 | top, guide |  |
| 11 | Conqueror's Medallion (12059) | 26.8 |  |  |  | 26.8 | 25.2 | 26.9 | 25.2 | 26.1 | top |  |
| 12 | Prismatic Pendant of the Tiger (12048, suffix 698) | 24.9 |  |  |  | 24.9 | 23.4 | 25.1 | 22.6 | 25.2 | top |  |
| 13 | Woven Ivy Necklace (19159) | 24.8 |  |  |  | 24.8 | 23.1 | 24.9 | 22.4 | 24.3 | top |  |
| 14 | Will of the Martyr (17044) | 24.7 |  |  |  | 24.7 | 23.4 | 24.7 | 24.3 | 23.9 | top, guide |  |
| 15 | Imperial Jewel (11933) | 24.3 |  |  |  | 24.3 | 23.1 | 24.4 | 24.0 | 23.7 | top |  |
| 16 | Vermilion Necklace of the Tiger (12027, suffix 696) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.4 | 23.9 | top |  |
| 17 | Granite Necklace of the Tiger (12036, suffix 696) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.4 | 23.9 | top |  |
| 18 | Emberfury Talisman (12929) | 23.2 |  |  |  | 23.2 | 22.4 | 23.4 | 22.4 | 22.2 | top |  |
| 19 | Scout's Medallion (19534) | 22.8 |  |  |  | 22.8 | 21.1 | 23.1 | 19.2 | 22.6 | top |  |
| 20 | Jungle Necklace of the Tiger (12046, suffix 695) | 22.6 |  |  |  | 22.6 | 21.1 | 22.6 | 20.6 | 22.9 | top |  |
| 21 | Abyssal War Beads (20695) | 22.8 |  |  |  | 22.8 | 21.5 | 22.8 | 22.2 | 21.6 | top |  |
| 22 | Frostwolf Legionnaire's Pendant (19095) | 21.6 |  |  |  | 21.6 | 20.4 | 21.6 | 21.1 | 20.5 | top |  |
| 23 | Selenium Chain of the Tiger (12025, suffix 693) | 21.2 |  |  |  | 21.2 | 19.9 | 21.3 | 19.2 | 21.5 | top |  |
| 24 | Quicksilver Pendant of Strength (12026, suffix 307) | 20.1 |  |  |  | 20.1 | 19.1 | 20.1 | 19.9 | 20.1 | top |  |
| 24 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 21.2 |  |  |  | 21.2 | 19.9 | 21.3 | 19.2 | 21.5 | top |  |
| 25 | Marble Necklace of the Tiger (12034, suffix 693) | 21.2 |  |  |  | 21.2 | 19.9 | 21.3 | 19.2 | 21.5 | top |  |
| 26 | Obsidian Pendant of the Tiger (12035, suffix 693) | 21.2 |  |  |  | 21.2 | 19.9 | 21.3 | 19.2 | 21.5 | top |  |
| 27 | Swamp Pendant of the Tiger (12045, suffix 693) | 21.2 |  |  |  | 21.2 | 19.9 | 21.3 | 19.2 | 21.5 | top |  |
| 56 | Medallion of Grand Marshal Morris (13091) | 8.3 |  |  |  | 8.3 | 7.3 | 8.4 | 3.6 | 7.3 | guide |  |
| 61 | Lei of Lilies (1315) | 7.5 |  |  |  | 7.5 | 7.1 | 7.6 | 7.2 | 6.8 | unvalued: unmodelled use |  |

## shoulder (42 of 1751 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Spaulders (20212) | 76.9 |  |  | 6.0 | 82.9 | 79.2 | 83.2 | 75.8 | 77.2 | top |  |
| 2 | Defiler's Lamellar Spaulders (20184) | 73.2 |  |  |  | 73.2 | 69.7 | 73.4 | 66.2 | 67.8 | top |  |
| 3 | Darkspear Spaulders (272108) | 72.1 |  |  |  | 72.1 | 69.8 | 72.2 | 68.5 | 65.5 | top |  |
| 4 | Lightforge Spaulders (16729) | 47.1 |  |  | 1.3 | 48.4 | 72.0 | 48.8 | 44.6 | 43.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Spaulders of Containment (287022) | 70.7 |  |  |  | 70.7 | 65.4 | 70.8 | 66.0 | 65.0 | top, current | yes |
| 6 | Truestrike Shoulders (12927) | 28.1 |  |  |  | 28.1 | 69.6 | 28.6 | 27.3 | 26.1 | top, guide |  |
| 7 | Spaulders of Heroism (226858) | 61.4 |  |  | 6.6 | 68.0 | 65.1 | 68.2 | 62.2 | 62.6 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Pauldrons of Heroism (226867) | 60.1 |  |  | 6.6 | 66.7 | 63.7 | 66.8 | 59.2 | 61.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Savage Gladiator Shoulders (277117) | 37.6 |  |  |  | 37.6 | 64.5 | 38.0 | 35.9 | 34.1 | top, guide: set not in the sim |  |
| 10 | Defiler's Leather Shoulders (20194) | 57.8 |  |  | 6.0 | 63.8 | 60.6 | 64.1 | 58.1 | 61.0 | top |  |
| 11 | Darkspear Epaulets (272106) | 63.2 |  |  |  | 63.2 | 60.3 | 63.6 | 55.6 | 60.8 | top |  |
| 12 | Spaulders of Valor (16733) | 55.3 |  |  | 7.4 | 62.7 | 60.0 | 62.9 | 56.1 | 57.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Hermit's Pauldron (275737) | 26.6 |  |  |  | 26.6 | 62.8 | 27.1 | 25.5 | 24.1 | top |  |
| 14 | Slamshot Shoulders (13166) | 45.4 |  |  |  | 45.4 | 57.9 | 45.5 | 42.5 | 39.6 | top |  |
| 15 | Darkspear Pauldrons (272105) | 57.2 |  |  |  | 57.2 | 54.4 | 57.6 | 50.4 | 56.1 | top |  |
| 16 | Defiler's Mail Pauldrons (20203) | 50.0 |  |  | 6.0 | 56.0 | 53.5 | 56.2 | 51.7 | 52.4 | top |  |
| 17 | Wyrmhide Spaulders (12082) | 13.2 |  |  |  | 13.2 | 55.4 | 13.6 | 12.8 | 11.9 | top |  |
| 18 | Darkspear Mantle (272107) | 55.1 |  |  |  | 55.1 | 53.6 | 55.1 | 51.8 | 48.7 | top |  |
| 19 | Defiler's Lizardhide Shoulders (20175) | 51.7 |  |  | 1.9 | 53.5 | 50.9 | 53.8 | 49.1 | 50.5 | top |  |
| 20 | Ebonsteel Spaulders (12557) | 52.4 |  |  |  | 52.4 | 50.1 | 52.5 | 47.2 | 46.8 | top, guide |  |
| 21 | Death's Clutch (14503) | 36.8 |  |  |  | 36.8 | 51.9 | 37.1 | 33.7 | 35.2 | top |  |
| 22 | Defiler's Chain Pauldrons (20158) | 45.5 |  |  | 6.0 | 51.5 | 48.9 | 51.8 | 45.1 | 48.1 | top |  |
| 23 | Bile-etched Spaulders (18384) | 50.4 |  |  |  | 50.4 | 48.1 | 50.4 | 44.5 | 45.1 | top |  |
| 24 | Black Dragonscale Shoulders (15051) | 40.5 |  |  | 9.7 | 50.2 | 48.3 | 50.3 | 48.1 | 46.8 | top |  |
| 25 | Bulky Iron Spaulders (18493) | 48.6 |  |  |  | 48.6 | 46.5 | 48.6 | 42.8 | 43.4 | top |  |
| 26 | Hyperion Pauldrons of the Tiger (10390, suffix 707) | 48.5 |  |  |  | 48.5 | 46.4 | 48.6 | 43.5 | 45.1 | top |  |
| 27 | Golden Mantle of the Dawn (19058) | 48.5 |  |  |  | 48.5 | 45.8 | 48.6 | 44.7 | 46.2 | top |  |
| 28 | Exalted Epaulets of the Tiger (14981, suffix 707) | 48.2 |  |  |  | 48.2 | 46.1 | 48.4 | 43.3 | 44.9 | top |  |
| 29 | Wyrmslayer Spaulders (13066) | 48.1 |  |  |  | 48.1 | 46.0 | 48.2 | 44.0 | 44.0 | top |  |
| 35 | Imperial Plate Shoulders (12428) | 38.4 |  |  | 7.5 | 45.9 | 44.5 | 45.9 | 43.6 | 41.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 36 | Shadowcraft Spaulders (16708) | 34.1 |  |  | 6.3 | 40.5 | 43.9 | 40.9 | 34.9 | 39.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Beaststalker's Mantle (16679) | 33.9 |  |  | 6.3 | 40.2 | 38.4 | 40.4 | 36.0 | 37.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defias Enforcer's Shoulderpads (276741) | 37.6 |  |  |  | 37.6 | 36.2 | 37.7 | 36.6 | 35.8 | unvalued: set not in the sim |  |
| 63 | Sentinel's Pauldrons (250577) | 37.5 |  |  |  | 37.5 | 35.5 | 37.5 | 30.8 | 32.8 | guide |  |
| 70 | Blessed Plate Pauldrons (250586) | 27.4 |  |  | 8.8 | 36.2 | 35.2 | 36.2 | 34.2 | 32.5 | set partner |  |
| 78 | Stormshroud Shoulders (15058) | 31.6 |  |  | 2.8 | 34.4 | 33.4 | 34.5 | 29.1 | 31.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Pauldrons of Elements (16669) | 28.0 |  |  | 1.3 | 29.2 | 27.9 | 29.4 | 27.2 | 25.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Wildheart Spaulders (16718) | 12.3 |  |  | 7.0 | 19.2 | 18.8 | 19.3 | 18.4 | 17.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Mantle (16701) | 14.2 |  |  | 1.3 | 15.4 | 14.7 | 15.5 | 14.7 | 13.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Magister's Mantle (16689) | 7.8 |  |  | 1.3 | 9.1 | 8.7 | 9.1 | 8.6 | 8.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Mantle (16695) | 5.8 |  |  | 1.3 | 7.1 | 6.9 | 7.2 | 6.7 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Twilight Cultist Mantle (20406) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | 1.9 | 1.6 | unvalued: set not in the sim |  |

## back (30 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 25.1 |  |  |  | 25.1 | 52.4 | 25.4 | 24.7 | 24.0 | top, current |  |
| 2 | Stalwart Cloak (272415) | 16.6 |  |  |  | 16.6 | 44.4 | 17.0 | 15.7 | 14.4 | top, guide |  |
| 3 | Deathguard's Cloak (20068) | 34.6 |  |  |  | 34.6 | 32.8 | 34.8 | 32.9 | 33.5 | top |  |
| 4 | Arcanoweave Cloak (272411) | 4.9 |  |  |  | 4.9 | 33.2 | 5.2 | 4.8 | 4.4 | top |  |
| 5 | Cloak of Flames (3475) | 4.5 |  |  |  | 4.5 | 32.5 | 5.0 | 3.9 | 3.5 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 31.6 |  |  |  | 31.6 | 29.8 | 31.7 | 28.9 | 30.0 | top, guide |  |
| 7 | Pale Moon Cloak (18734) | 23.1 |  |  |  | 23.1 | 30.6 | 23.3 | 22.5 | 21.9 | top |  |
| 8 | Shroud of Domination (22337) | 30.4 |  |  |  | 30.4 | 28.9 | 30.5 | 29.9 | 29.4 | top |  |
| 9 | Fel Cape (279269) | 29.1 |  |  |  | 29.1 | 28.4 | 29.2 | 28.4 | 27.6 | top, guide |  |
| 10 | Phantasmal Cloak (18689) | 28.6 |  |  |  | 28.6 | 27.2 | 28.6 | 27.6 | 26.8 | top |  |
| 11 | Cape of the Black Baron (13340) | 28.4 |  |  |  | 28.4 | 26.6 | 28.6 | 24.9 | 28.4 | top |  |
| 12 | Shifting Cloak (18511) | 27.9 |  |  |  | 27.9 | 25.6 | 28.1 | 19.4 | 26.9 | top, guide |  |
| 13 | Predator's Shroud (287044) | 27.6 |  |  |  | 27.6 | 25.9 | 27.8 | 24.9 | 26.5 | top |  |
| 14 | Cloak of the Tidemistress (276737) | 14.2 |  |  |  | 14.2 | 27.6 | 14.3 | 13.2 | 12.2 | top, guide |  |
| 15 | Chromatic Cloak (18509) | 26.8 |  |  |  | 26.8 | 25.6 | 26.9 | 25.3 | 24.8 | top |  |
| 16 | Horseman's Unyielding Shroud (284100) | 26.9 |  |  |  | 26.9 | 25.5 | 26.9 | 26.1 | 25.5 | top, unvalued: set not in the sim |  |
| 17 | Windserpent Scaled Cloak (284866) | 12.1 |  |  |  | 12.1 | 25.4 | 12.4 | 9.8 | 12.1 | top |  |
| 18 | Master's Cloak of the Tiger (10249, suffix 696) | 25.0 |  |  |  | 25.0 | 23.5 | 25.1 | 22.6 | 25.0 | top |  |
| 19 | Adventurer's Cape of the Tiger (10258, suffix 696) | 25.0 |  |  |  | 25.0 | 23.5 | 25.1 | 22.6 | 25.0 | top |  |
| 20 | Masterwork Cape of the Tiger (10267, suffix 696) | 25.0 |  |  |  | 25.0 | 23.5 | 25.1 | 22.6 | 25.0 | top |  |
| 21 | Supreme Cape of the Tiger (15437, suffix 696) | 25.0 |  |  |  | 25.0 | 23.5 | 25.1 | 22.6 | 25.0 | top |  |
| 22 | Shadewood Cloak (18328) | 25.0 |  |  |  | 25.0 | 23.8 | 25.0 | 24.4 | 24.1 | top |  |
| 23 | Shadow Prowler's Cloak (22269) | 24.8 |  |  |  | 24.8 | 23.0 | 24.9 | 20.8 | 24.2 | top, guide |  |
| 24 | Blackveil Cape (11626) | 23.6 |  |  |  | 23.6 | 22.1 | 23.9 | 20.4 | 23.9 | top |  |
| 25 | Tattered Hakkari Cape (20219) | 23.9 |  |  |  | 23.9 | 22.6 | 23.9 | 23.2 | 22.7 | top |  |
| 26 | Frostwolf Legionnaire's Cloak (19083) | 23.6 |  |  |  | 23.6 | 22.4 | 23.6 | 23.0 | 22.4 | top |  |
| 28 | Mighty Cloak of the Bear (10148, suffix 1205) | 21.6 |  |  |  | 21.6 | 20.5 | 21.6 | 21.1 | 20.6 | top |  |
| 30 | Eternal Cloak of the Tiger (14331, suffix 693) | 22.6 |  |  |  | 22.6 | 21.2 | 22.7 | 20.4 | 22.6 | top |  |
| 44 | Armswake Cloak (13203) | 22.1 |  |  |  | 22.1 | 20.9 | 22.1 | 21.3 | 20.6 | top |  |
| 68 | Redoubt Cloak (18495) | 15.2 |  |  |  | 15.2 | 13.9 | 15.2 | 11.3 | 13.3 | guide |  |

## chest (43 of 2444 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 87.7 |  |  | 6.6 | 94.2 | 118.8 | 94.8 | 87.3 | 86.7 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Chestguard of Heroism (226872) | 86.2 |  |  | 6.6 | 92.8 | 88.5 | 93.0 | 81.9 | 84.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Breastplate of the Chromatic Flight (12895) | 92.2 |  |  |  | 92.2 | 87.2 | 92.5 | 81.2 | 83.5 | top, guide |  |
| 4 | Dawn Armor (252483) | 61.1 |  |  |  | 61.1 | 86.4 | 62.0 | 52.5 | 60.9 | top, guide |  |
| 5 | Furbolg Rib Protector (280084) | 46.3 |  |  |  | 46.3 | 86.4 | 47.0 | 40.0 | 42.8 | top |  |
| 6 | Savage Gladiator Chain (11726) | 85.7 |  |  |  | 85.7 | 82.5 | 85.9 | 80.2 | 81.8 | top, guide: set not in the sim |  |
| 7 | Timbermaw Tunic (252484) | 84.5 |  |  |  | 84.5 | 80.9 | 84.8 | 79.7 | 83.7 | top |  |
| 8 | Burnished Pridescales (280073) | 58.5 |  |  |  | 58.5 | 84.8 | 58.8 | 54.9 | 51.6 | top, guide |  |
| 9 | Onyxia Scale Breastplate (15141) | 83.8 |  |  |  | 83.8 | 80.1 | 84.1 | 76.7 | 77.9 | top |  |
| 10 | Breastplate of Valor (16730) | 72.7 |  |  | 7.4 | 80.0 | 76.8 | 80.2 | 73.8 | 72.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cutthroat Chestguard (276739) | 46.7 |  |  |  | 46.7 | 73.2 | 47.0 | 44.5 | 42.3 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 72.7 |  |  |  | 72.7 | 70.3 | 72.8 | 66.8 | 69.2 | top |  |
| 13 | Shadowcraft Tunic (16721) | 43.9 |  |  | 6.3 | 50.2 | 70.2 | 50.9 | 43.5 | 48.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Ogre Forged Hauberk (18530) | 69.5 |  |  |  | 69.5 | 66.6 | 69.8 | 63.1 | 66.3 | top |  |
| 15 | Silithid Queen's Husk (286590) | 69.8 |  |  |  | 69.8 | 67.8 | 69.8 | 66.0 | 62.8 | top |  |
| 16 | Robes of Dark Summons (280057) | 18.6 |  |  |  | 18.6 | 68.8 | 19.1 | 17.9 | 16.6 | top |  |
| 17 | Hyperion Armor of the Tiger (10384, suffix 723) | 67.5 |  |  |  | 67.5 | 64.4 | 67.7 | 60.4 | 62.8 | top |  |
| 18 | Exalted Harness of the Tiger (14975, suffix 723) | 67.5 |  |  |  | 67.5 | 64.4 | 67.7 | 60.4 | 62.8 | top |  |
| 19 | Lightforge Breastplate (16726) | 65.1 |  |  | 1.3 | 66.4 | 64.3 | 66.5 | 62.5 | 59.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Skul's Cold Embrace (13394) | 65.5 |  |  |  | 65.5 | 62.7 | 65.5 | 59.1 | 58.4 | top |  |
| 21 | Imperial Plate Chest (12422) | 58.0 |  |  | 7.5 | 65.5 | 63.2 | 65.5 | 62.1 | 59.2 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 22 | Kromcrush's Chestplate (18503) | 65.2 |  |  |  | 65.2 | 62.5 | 65.3 | 56.5 | 56.9 | top |  |
| 23 | Commander's Armor of the Tiger (10378, suffix 720) | 64.5 |  |  |  | 64.5 | 61.5 | 64.7 | 57.6 | 59.9 | top |  |
| 24 | Beaststalker's Tunic (16674) | 57.8 |  |  | 6.3 | 64.2 | 61.0 | 64.5 | 57.3 | 60.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Blessed Plate Chest (250594) | 55.6 |  |  | 8.8 | 64.4 | 62.4 | 64.4 | 61.3 | 58.8 | top |  |
| 26 | Heroic Armor of the Tiger (14931, suffix 720) | 64.1 |  |  |  | 64.1 | 61.2 | 64.3 | 57.4 | 59.6 | top |  |
| 27 | Carapace of Anub'shiah (11678) | 63.9 |  |  |  | 63.9 | 61.0 | 64.0 | 58.0 | 57.6 | top |  |
| 28 | Glorious Breastplate of the Tiger (14966, suffix 720) | 63.8 |  |  |  | 63.8 | 60.9 | 64.0 | 57.1 | 59.4 | top |  |
| 30 | Scales of the Devourer (282027) | 63.2 |  |  |  | 63.2 | 60.0 | 63.4 | 57.8 | 59.2 | top |  |
| 31 | Enchanted Thorium Breastplate (12618) | 62.7 |  |  |  | 62.7 | 59.9 | 62.8 | 54.6 | 54.7 | guide |  |
| 32 | Tombstone Breastplate (13944) | 62.0 |  |  |  | 62.0 | 60.5 | 62.0 | 60.7 | 59.9 | top |  |
| 33 | Ornate Adamantium Breastplate (15413) | 61.5 |  |  |  | 61.5 | 59.0 | 61.5 | 52.5 | 52.5 | guide |  |
| 36 | Black Dragonscale Breastplate (15050) | 49.5 |  |  | 9.7 | 59.1 | 56.6 | 59.4 | 56.3 | 54.6 | set partner |  |
| 46 | Defias Enforcer's Chest (287020) | 55.2 |  |  |  | 55.2 | 51.9 | 55.5 | 49.2 | 53.8 | unvalued: set not in the sim |  |
| 73 | Bloodmail Hauberk (14611) | 42.1 |  |  | 8.5 | 50.6 | 48.6 | 50.6 | 44.0 | 45.8 | set partner |  |
| 106 | Stormshroud Armor (15056) | 39.1 |  |  | 2.8 | 41.9 | 41.4 | 41.9 | 36.9 | 40.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 139 | Vest of Elements (16666) | 26.9 |  |  | 1.3 | 28.2 | 27.0 | 28.4 | 25.8 | 23.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Wildheart Vest (16706) | 16.8 |  |  | 7.0 | 23.8 | 23.1 | 23.8 | 22.5 | 21.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Dragonscale Breastplate (8367) | 21.2 |  |  |  | 21.2 | 19.9 | 21.4 | 18.5 | 16.9 | unvalued: unmodelled use |  |
| 183 | Dreadmist Robe (16700) | 19.8 |  |  | 1.3 | 21.1 | 19.6 | 21.1 | 19.4 | 18.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Robe (16690) | 13.9 |  |  | 1.3 | 15.2 | 14.5 | 15.2 | 14.3 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Magister's Robes (16688) | 11.4 |  |  | 1.3 | 12.7 | 12.2 | 12.8 | 12.0 | 11.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 263 | Twilight Cultist Robe (20407) | 2.9 |  |  |  | 2.9 | 2.8 | 2.9 | 2.5 | 2.2 | unvalued: set not in the sim |  |

## wrist (33 of 1519 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleborn Armbraces (12936) | 27.2 |  |  |  | 27.2 | 55.5 | 27.5 | 26.0 | 24.8 | top, guide |  |
| 2 | Spike Crested Bracers (280061) | 30.4 |  |  |  | 30.4 | 54.8 | 30.6 | 28.8 | 27.1 | top, guide |  |
| 3 | Berserker Bracers (19578) | 53.8 |  |  |  | 53.8 | 51.3 | 54.0 | 50.0 | 50.5 | top, current |  |
| 4 | Gargantuan Wristguards (280010) | 31.4 |  |  |  | 31.4 | 53.0 | 31.7 | 29.8 | 28.1 | top, guide |  |
| 5 | Blackmist Armguards (12966) | 20.8 |  |  |  | 20.8 | 48.2 | 21.1 | 20.1 | 19.0 | top |  |
| 6 | Bracers of Heroism (226863) | 41.3 |  |  | 6.6 | 47.9 | 46.0 | 48.0 | 44.9 | 44.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Slashclaw Bracers (13211) | 19.6 |  |  |  | 19.6 | 47.0 | 19.9 | 17.2 | 17.8 | top, guide |  |
| 8 | Berserker Bracers (19580) | 46.9 |  |  |  | 46.9 | 44.6 | 47.0 | 43.6 | 44.0 | top |  |
| 9 | Time-Forgotten Bindings (287041) | 17.0 |  |  |  | 17.0 | 44.7 | 17.3 | 15.9 | 14.6 | top |  |
| 10 | Wristguards of Heroism (226865) | 37.7 |  |  | 6.6 | 44.3 | 42.5 | 44.4 | 40.3 | 40.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 11 | Forest Stalker's Bracers (19587) | 43.2 |  |  |  | 43.2 | 40.6 | 43.5 | 38.5 | 42.6 | top |  |
| 12 | Vambraces of the Sadist (13400) | 40.8 |  |  |  | 40.8 | 39.8 | 40.8 | 39.1 | 37.9 | top, guide |  |
| 13 | Bracers of Valor (16735) | 33.2 |  |  | 7.4 | 40.6 | 39.0 | 40.7 | 37.4 | 37.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Gordok Bracers of Power (18533) | 38.6 |  |  |  | 38.6 | 37.1 | 38.6 | 37.0 | 35.6 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 30.9 |  |  |  | 30.9 | 37.9 | 31.1 | 27.4 | 27.4 | top |  |
| 16 | Black Steel Bindings (22205) | 37.7 |  |  |  | 37.7 | 35.9 | 37.8 | 34.5 | 35.0 | top, guide |  |
| 17 | Forest Stalker's Bracers (19589) | 37.4 |  |  |  | 37.4 | 35.0 | 37.6 | 33.1 | 36.8 | top |  |
| 18 | Blessed Plate Bracers (250590) | 28.4 |  |  | 8.8 | 37.2 | 36.1 | 37.2 | 35.8 | 34.7 | top |  |
| 19 | Fel Hardened Bracers (18754) | 36.5 |  |  |  | 36.5 | 34.9 | 36.5 | 33.4 | 33.0 | top |  |
| 20 | Officer's Wristguards (250581) | 35.4 |  |  |  | 35.4 | 33.8 | 35.5 | 32.7 | 33.0 | top |  |
| 21 | Emberplate Armguards of the Tiger (11767, suffix 696) | 35.0 |  |  |  | 35.0 | 32.9 | 35.3 | 30.9 | 32.4 | top |  |
| 22 | Windtalker's Wristguards (19582) | 34.5 |  |  |  | 34.5 | 33.0 | 34.5 | 33.3 | 32.3 | top |  |
| 23 | Lightforge Bracers (16722) | 33.0 |  |  | 1.3 | 34.3 | 32.8 | 34.4 | 31.6 | 31.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Imperial Plate Bracers (12425) | 26.4 |  |  | 7.5 | 33.9 | 32.9 | 33.9 | 32.5 | 31.4 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 25 | Bracers of the Eclipse (18375) | 33.5 |  |  |  | 33.5 | 31.6 | 33.6 | 30.6 | 32.5 | top |  |
| 26 | Beaststalker's Bindings (16681) | 26.8 |  |  | 6.3 | 33.1 | 31.4 | 33.3 | 28.9 | 31.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Wristguards of Renown (22204) | 32.5 |  |  |  | 32.5 | 30.6 | 32.6 | 29.6 | 31.4 | top |  |
| 37 | Shadowcraft Bracers (16710) | 23.1 |  |  | 6.3 | 29.5 | 27.9 | 29.7 | 25.7 | 28.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Bindings of Elements (16671) | 11.8 |  |  | 1.3 | 13.1 | 21.1 | 13.2 | 12.2 | 11.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Wildheart Bracers (16714) | 9.7 |  |  | 7.0 | 16.6 | 16.2 | 16.6 | 16.3 | 16.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Dreadmist Bracers (16703) | 9.4 |  |  | 1.3 | 10.7 | 10.2 | 10.7 | 10.2 | 9.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Bracers (16697) | 7.0 |  |  | 1.3 | 8.3 | 8.0 | 8.3 | 7.9 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Magister's Bindings (16683) | 6.7 |  |  | 1.3 | 8.0 | 7.4 | 8.1 | 7.3 | 7.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gauntlets (272095) | 75.7 |  |  |  | 75.7 | 72.2 | 75.8 | 70.5 | 71.0 | top, current | yes |
| 2 | Voone's Vice Grips (13963) | 30.8 |  |  |  | 30.8 | 71.8 | 31.4 | 27.4 | 27.9 | top, guide |  |
| 3 | Gauntlets of Heroism (226861) | 64.4 |  |  | 6.6 | 71.0 | 69.0 | 71.0 | 68.5 | 66.7 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Raider Gauntlets (272096) | 64.5 |  |  |  | 64.5 | 61.5 | 64.7 | 60.0 | 60.6 | top |  |
| 5 | Heavy Thorium Gauntlets (279264) | 59.4 |  |  |  | 59.4 | 56.4 | 59.4 | 51.2 | 53.8 | top, guide |  |
| 6 | Raider Gloves (272099) | 58.0 |  |  |  | 58.0 | 54.4 | 58.5 | 51.1 | 56.9 | top |  |
| 7 | Death Grips (18722) | 45.0 |  |  |  | 45.0 | 57.7 | 45.2 | 43.1 | 41.5 | top |  |
| 8 | Storm Gauntlets (12632) | 16.8 | 11.9 |  |  | 28.8 | 56.6 | 29.1 | 27.6 | 26.2 | top |  |
| 9 | Gauntlets of Valor (16737) | 48.9 |  |  | 7.4 | 56.2 | 54.0 | 56.3 | 51.5 | 52.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Reiver Claws (13162) | 56.0 |  |  |  | 56.0 | 54.4 | 56.0 | 53.5 | 51.5 | top, guide |  |
| 11 | Handguards of Heroism (226870) | 48.6 |  |  | 6.6 | 55.2 | 52.6 | 55.2 | 46.0 | 49.5 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 12 | Bloodmail Gauntlets (14615) | 45.8 |  |  | 8.5 | 54.3 | 53.0 | 54.3 | 52.9 | 51.8 | top |  |
| 13 | Timbermaw Brawlers (19049) | 53.1 |  |  |  | 53.1 | 50.1 | 53.3 | 49.1 | 52.0 | top |  |
| 14 | Officer's Gloves (250551) | 52.2 |  |  |  | 52.2 | 49.8 | 52.4 | 48.1 | 48.6 | top |  |
| 15 | Edgemaster's Handguards (14551) | 44.8 |  | 7.3 |  | 52.2 | 48.2 | 52.2 | 48.2 | 47.8 | top, guide |  |
| 16 | Gauntlets of Accuracy (18349) | 25.0 |  |  |  | 25.0 | 52.0 | 25.5 | 20.8 | 23.4 | top |  |
| 17 | Stormshroud Gloves (21278) | 20.6 |  |  | 2.8 | 23.4 | 51.8 | 23.7 | 23.0 | 22.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 18 | Clutchmother's Guards (286618) | 23.6 |  |  |  | 23.6 | 51.2 | 23.9 | 21.6 | 19.6 | top |  |
| 19 | Octofinger Gauntlets (280086) | 29.8 |  |  |  | 29.8 | 51.1 | 30.0 | 23.2 | 24.6 | top, guide |  |
| 20 | Gordok's Handguards (18366) | 50.6 |  |  |  | 50.6 | 49.4 | 50.6 | 48.4 | 46.6 | top |  |
| 21 | Raider Gloves (272100) | 49.9 |  |  |  | 49.9 | 46.7 | 50.1 | 43.9 | 48.8 | top |  |
| 22 | Stronghold Gauntlets (12639) | 49.9 |  |  |  | 49.9 | 48.0 | 50.0 | 43.2 | 44.2 | top, guide |  |
| 23 | Boneclenched Gauntlets (14525) | 49.8 |  |  |  | 49.8 | 47.5 | 49.9 | 44.2 | 44.9 | top |  |
| 24 | Gloves of the Dawn (19057) | 49.6 |  |  |  | 49.6 | 47.6 | 49.6 | 47.3 | 45.5 | top |  |
| 25 | Fists of Phalanx (11745) | 49.4 |  |  |  | 49.4 | 47.5 | 49.4 | 47.2 | 45.5 | top |  |
| 26 | Vice Grips of the Tiger (9640, suffix 701) | 47.4 |  |  |  | 47.4 | 45.2 | 47.5 | 43.4 | 45.0 | top |  |
| 28 | Hyperion Gauntlets of the Tiger (10386, suffix 707) | 45.5 |  |  |  | 45.5 | 43.4 | 45.7 | 41.0 | 42.8 | top |  |
| 30 | Imperial Plate Gauntlets (250589) | 37.6 |  |  | 7.5 | 45.1 | 43.6 | 45.1 | 43.0 | 41.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 33 | Shadowcraft Gloves (16712) | 37.7 |  |  | 6.3 | 44.0 | 41.8 | 44.2 | 40.1 | 42.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Dreadmist Wraps (16705) | 13.2 |  |  | 1.3 | 14.4 | 42.2 | 14.8 | 13.8 | 12.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Lightforge Gauntlets (16724) | 39.8 |  |  | 1.3 | 41.1 | 39.6 | 41.1 | 38.9 | 37.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Gauntlets of Elements (16672) | 13.0 |  |  | 1.3 | 14.3 | 39.5 | 14.6 | 13.2 | 12.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Blessed Plate Gauntlet (250588) | 29.3 |  |  | 8.8 | 38.0 | 37.0 | 38.1 | 36.0 | 34.3 | set partner |  |
| 75 | Beaststalker's Gloves (16676) | 29.9 |  |  | 6.3 | 36.1 | 34.5 | 36.4 | 31.8 | 34.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Savage Gladiator Grips (11730) | 34.2 |  |  |  | 34.2 | 32.4 | 34.4 | 30.8 | 31.7 | unvalued: set not in the sim |  |
| 135 | Gloves of Holy Might (867) | 24.1 |  |  |  | 24.1 | 23.8 | 24.1 | 23.7 | 23.5 | guide |  |
| 178 | Wildheart Gloves (16717) | 4.3 |  |  | 7.0 | 11.3 | 11.2 | 11.3 | 10.8 | 10.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Gloves (16684) | 8.8 |  |  | 1.3 | 10.1 | 9.6 | 10.1 | 9.6 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Gloves (16692) | 8.6 |  |  | 1.3 | 9.8 | 9.4 | 9.8 | 9.3 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 1758 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Brigam Girdle (13142) | 47.4 |  |  |  | 47.4 | 73.9 | 47.7 | 45.0 | 42.7 | top, guide |  |
| 2 | Valiant's Waistguard (272403) | 65.7 |  |  |  | 65.7 | 62.1 | 66.0 | 58.2 | 62.4 | top, current |  |
| 3 | Defiler's Plate Girdle (20204) | 59.1 |  |  | 6.0 | 65.2 | 63.4 | 65.2 | 63.0 | 61.4 | top |  |
| 4 | Belt of Heroism (226864) | 54.9 |  |  | 6.6 | 61.5 | 58.9 | 61.6 | 57.0 | 57.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Waistguard of Heroism (226866) | 52.2 |  |  | 6.6 | 58.9 | 56.1 | 59.0 | 52.2 | 54.1 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Belt of Valor (16736) | 49.4 |  |  | 7.4 | 56.8 | 54.1 | 56.9 | 50.5 | 52.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Marksman's Girdle (22232) | 30.2 |  |  |  | 30.2 | 56.8 | 30.8 | 24.9 | 29.1 | top |  |
| 8 | Defiler's Chain Girdle (20150) | 49.9 |  |  | 6.0 | 55.9 | 54.4 | 55.9 | 54.5 | 53.5 | top |  |
| 9 | Omokk's Girth Restrainer (13959) | 53.8 |  |  |  | 53.8 | 52.3 | 53.8 | 51.8 | 50.2 | top, guide |  |
| 10 | Defiler's Lamellar Girdle (20177) | 53.5 |  |  |  | 53.5 | 52.0 | 53.5 | 51.5 | 50.0 | top |  |
| 11 | Might of the Timbermaw (19044) | 52.6 |  |  |  | 52.6 | 49.6 | 52.8 | 48.7 | 51.6 | top |  |
| 12 | Bloodmail Belt (14614) | 44.0 |  |  | 8.5 | 52.5 | 50.2 | 52.8 | 48.5 | 50.4 | top |  |
| 13 | Defiler's Leather Girdle (20190) | 45.8 |  |  | 6.0 | 51.8 | 50.5 | 51.8 | 50.8 | 50.0 | top |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 51.6 |  |  |  | 51.6 | 49.4 | 51.8 | 46.6 | 46.8 | top, guide |  |
| 15 | Officer's Waistguard (250571) | 50.7 |  |  |  | 50.7 | 48.2 | 50.9 | 46.5 | 47.3 | top, guide |  |
| 16 | Frostwolf Plate Belt (19087) | 50.3 |  |  |  | 50.3 | 48.0 | 50.4 | 46.8 | 46.9 | top |  |
| 17 | Cliff Walker's Cinch (260184) | 49.6 |  |  |  | 49.6 | 47.4 | 49.8 | 46.0 | 46.5 | top |  |
| 18 | Lightforge Belt (16723) | 34.2 |  |  | 1.3 | 35.5 | 48.5 | 35.7 | 33.6 | 31.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Girdle of the Dawn (19051) | 47.5 |  |  |  | 47.5 | 45.6 | 47.5 | 45.5 | 43.9 | top |  |
| 20 | Defiler's Plate Girdle (20205) | 46.2 |  |  |  | 46.2 | 45.0 | 46.2 | 44.4 | 43.0 | top |  |
| 21 | Blessed Plate Belt (250592) | 36.5 |  |  | 8.8 | 45.2 | 43.9 | 45.2 | 43.5 | 42.1 | top |  |
| 22 | Defiler's Lamellar Girdle (20179) | 44.5 |  |  |  | 44.5 | 43.5 | 44.5 | 42.9 | 41.6 | top |  |
| 25 | Shadowcraft Belt (16713) | 37.3 |  |  | 6.3 | 43.6 | 41.4 | 43.8 | 39.8 | 42.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Sentinel's Waistguard (250572) | 43.0 |  |  |  | 43.0 | 40.7 | 43.0 | 36.5 | 38.7 | guide |  |
| 32 | Imperial Plate Belt (12424) | 34.9 |  |  | 7.5 | 42.4 | 41.0 | 42.4 | 40.5 | 39.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Beaststalker's Belt (16680) | 32.5 |  |  | 6.3 | 38.9 | 37.1 | 39.0 | 35.5 | 37.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Girdle of Extracted Answers (276742) | 39.0 |  |  |  | 39.0 | 37.4 | 39.0 | 36.9 | 35.1 | guide |  |
| 64 | Defiler's Mail Girdle (20195) | 30.4 |  |  | 6.0 | 36.5 | 35.9 | 36.5 | 35.1 | 34.0 | set partner |  |
| 102 | Defiler's Lizardhide Girdle (20171) | 26.4 |  |  | 1.9 | 28.2 | 27.9 | 28.2 | 27.3 | 26.5 | set partner |  |
| 114 | Cord of Elements (16673) | 24.6 |  |  | 1.3 | 25.9 | 24.6 | 25.9 | 24.4 | 23.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Wildheart Belt (16716) | 10.7 |  |  | 7.0 | 17.7 | 17.2 | 17.7 | 16.9 | 16.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Dreadmist Belt (16702) | 10.7 |  |  | 1.3 | 12.0 | 11.3 | 12.1 | 11.3 | 10.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Belt (16685) | 7.5 |  |  | 1.3 | 8.8 | 8.2 | 8.8 | 8.2 | 7.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Belt (16696) | 5.2 |  |  | 1.3 | 6.5 | 6.2 | 6.5 | 6.1 | 5.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 2102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 80.2 |  |  |  | 80.2 | 134.9 | 80.8 | 77.5 | 74.9 | top, current |  |
| 2 | Outrider's Plate Legguards (22651) | 98.3 |  |  |  | 98.3 | 123.4 | 98.7 | 94.3 | 90.8 | top |  |
| 3 | Outrider's Chain Leggings (22673) | 77.0 |  |  |  | 77.0 | 101.7 | 77.8 | 67.4 | 74.0 | top |  |
| 4 | Handcrafted Mastersmith Leggings (13498) | 100.2 |  |  |  | 100.2 | 93.9 | 100.2 | 94.0 | 91.8 | top, guide |  |
| 5 | Legplates of Valor (16732) | 92.2 |  |  | 7.4 | 99.6 | 95.7 | 99.8 | 93.8 | 93.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 94.7 |  |  |  | 94.7 | 90.2 | 95.0 | 86.7 | 87.8 | top, guide |  |
| 7 | Legguards of Heroism (226868) | 86.5 |  |  | 6.6 | 93.2 | 89.6 | 93.2 | 86.2 | 85.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Legplates of Heroism (226859) | 81.8 |  |  | 6.6 | 88.5 | 84.8 | 88.7 | 82.3 | 82.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 9 | Cloudkeeper Legplates (14554) | 85.0 |  |  |  | 85.0 | 80.9 | 85.3 | 77.0 | 78.9 | top |  |
| 10 | Legplates of Reinforced Crystal (280024) | 77.2 |  |  |  | 77.2 | 74.7 | 77.2 | 73.6 | 70.7 | top, guide |  |
| 11 | Outrider's Leather Pants (22740) | 72.7 |  |  |  | 72.7 | 69.0 | 73.2 | 64.7 | 69.8 | top |  |
| 12 | Eldritch Reinforced Legplates (18380) | 71.3 |  |  |  | 71.3 | 69.2 | 71.3 | 67.9 | 65.0 | top |  |
| 13 | Warbear Woolies (15065) | 70.1 |  |  |  | 70.1 | 66.2 | 70.3 | 65.0 | 68.6 | top |  |
| 14 | Legplates of Vigilance (22328) | 43.9 |  |  |  | 43.9 | 70.0 | 44.2 | 33.9 | 36.5 | top, guide |  |
| 15 | Plaguehound Leggings (18736) | 44.4 |  |  |  | 44.4 | 69.8 | 45.0 | 37.0 | 43.3 | top |  |
| 16 | Legguards of the Chromatic Defier (12903) | 68.8 |  |  |  | 68.8 | 64.5 | 69.2 | 59.5 | 65.3 | top |  |
| 17 | Direwing Legguards (13075) | 68.7 |  |  |  | 68.7 | 65.5 | 68.9 | 62.1 | 63.0 | top |  |
| 18 | Lightforge Legplates (16728) | 67.0 |  |  | 1.3 | 68.3 | 65.5 | 68.5 | 63.2 | 62.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blademaster Leggings (12963) | 41.5 |  |  |  | 41.5 | 68.2 | 41.8 | 32.2 | 38.9 | top, guide |  |
| 20 | Outrider's Lizardhide Pants (22741) | 67.2 |  |  |  | 67.2 | 63.8 | 67.3 | 62.9 | 63.6 | top |  |
| 21 | Enchanted Thorium Leggings (12619) | 66.3 |  |  |  | 66.3 | 63.3 | 66.3 | 59.2 | 59.4 | top |  |
| 22 | Lavacrest Leggings (11802) | 64.8 |  |  |  | 64.8 | 62.3 | 64.8 | 61.8 | 59.3 | top |  |
| 23 | Bloodmail Legguards (14612) | 56.0 |  |  | 8.5 | 64.5 | 61.7 | 64.7 | 59.8 | 61.0 | top |  |
| 24 | Hyperion Legplates of the Tiger (10389, suffix 723) | 64.3 |  |  |  | 64.3 | 61.3 | 64.5 | 57.6 | 60.4 | top |  |
| 26 | Outrider's Mail Leggings (22676) | 64.0 |  |  |  | 64.0 | 61.9 | 64.0 | 61.5 | 59.4 | top |  |
| 27 | Imperial Plate Leggings (12429) | 56.4 |  |  | 7.5 | 63.9 | 61.7 | 63.9 | 60.8 | 58.1 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 31 | Black Dragonscale Leggings (15052) | 51.0 |  |  | 9.7 | 60.8 | 58.0 | 61.0 | 57.9 | 56.4 | set partner |  |
| 32 | Savage Gladiator Leggings (11728) | 59.6 |  |  |  | 59.6 | 56.4 | 60.0 | 53.6 | 56.3 | unvalued: set not in the sim |  |
| 38 | Beaststalker's Pants (16678) | 50.6 |  |  | 6.3 | 57.0 | 54.0 | 57.4 | 49.6 | 54.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defias Enforcer's Legguards (276746) | 29.8 |  |  |  | 29.8 | 55.6 | 30.6 | 23.8 | 27.9 | unvalued: set not in the sim |  |
| 52 | Blessed Plate Leggings (250591) | 44.0 |  |  | 8.8 | 52.8 | 51.1 | 52.9 | 49.8 | 47.1 | set partner |  |
| 67 | Shadowcraft Pants (16709) | 41.5 |  |  | 6.3 | 47.9 | 45.1 | 48.2 | 41.3 | 46.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormshroud Pants (15057) | 38.2 |  |  | 2.8 | 41.0 | 40.5 | 41.0 | 36.1 | 39.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Magister's Leggings (16687) | 13.9 |  |  | 1.3 | 15.2 | 40.1 | 15.5 | 14.6 | 13.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Wildheart Kilt (16719) | 33.1 |  |  | 7.0 | 40.1 | 38.5 | 40.1 | 38.8 | 37.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Kilt of Elements (16668) | 19.4 |  |  | 1.3 | 20.6 | 19.8 | 20.8 | 18.6 | 17.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Leggings (16699) | 15.5 |  |  | 1.3 | 16.8 | 15.9 | 16.8 | 15.9 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Skirt (16694) | 12.8 |  |  | 1.3 | 14.1 | 13.4 | 14.1 | 13.3 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 60.6 |  |  | 6.6 | 67.2 | 93.2 | 67.6 | 64.3 | 61.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Sabatons of Heroism (226871) | 55.0 |  |  | 6.6 | 61.6 | 79.1 | 61.9 | 57.1 | 55.4 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Furbolg Berserker's Boots (287033) | 76.8 |  |  |  | 76.8 | 71.7 | 77.0 | 71.8 | 70.6 | top, current |  |
| 4 | Bloodmail Boots (14616) | 38.3 |  |  | 8.5 | 46.8 | 73.4 | 47.2 | 43.6 | 44.0 | top |  |
| 5 | Defiler's Plate Greaves (20208) | 56.7 |  |  | 6.0 | 62.7 | 60.0 | 62.9 | 57.5 | 58.4 | top |  |
| 6 | Windreaver Greaves (13967) | 30.9 |  |  |  | 30.9 | 57.5 | 31.4 | 25.6 | 29.3 | top, guide |  |
| 7 | Boots of Valor (16734) | 48.5 |  |  | 7.4 | 55.9 | 53.6 | 56.0 | 51.2 | 50.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Drudge Boots (21532) | 55.5 |  |  |  | 55.5 | 52.4 | 55.9 | 50.4 | 53.4 | top |  |
| 9 | Depleted Thorium Sabatons (279263) | 55.7 |  |  |  | 55.7 | 53.5 | 55.8 | 52.5 | 49.8 | top |  |
| 10 | Ribsteel Footguards (13259) | 54.1 |  |  |  | 54.1 | 51.5 | 54.2 | 49.1 | 49.2 | top, guide |  |
| 11 | Sapphiron's Scale Boots (13070) | 53.9 |  |  |  | 53.9 | 51.4 | 54.0 | 49.4 | 49.5 | top, guide |  |
| 12 | Defiler's Lamellar Greaves (20181) | 53.6 |  |  |  | 53.6 | 51.2 | 53.9 | 48.6 | 49.6 | top |  |
| 13 | Battlechaser's Greaves (12555) | 52.6 |  |  |  | 52.6 | 50.1 | 52.9 | 47.6 | 49.1 | top |  |
| 14 | Grimy Metal Boots (18521) | 51.1 |  |  |  | 51.1 | 49.0 | 51.2 | 43.9 | 45.2 | top, guide |  |
| 15 | Officer's Sabatons (250561) | 49.5 |  |  |  | 49.5 | 47.2 | 49.6 | 45.3 | 45.7 | top |  |
| 16 | Lavawalker Greaves (13527) | 36.9 |  |  |  | 36.9 | 49.0 | 37.3 | 33.2 | 31.4 | top |  |
| 17 | Clutchlord's Stompers (275627) | 48.4 |  |  |  | 48.4 | 46.5 | 48.4 | 46.0 | 44.0 | top |  |
| 18 | Imperial Plate Boots (12426) | 40.7 |  |  | 7.5 | 48.2 | 46.6 | 48.2 | 45.9 | 44.0 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 19 | Exalted Sabatons of the Tiger (14978, suffix 707) | 47.1 |  |  |  | 47.1 | 45.0 | 47.2 | 42.3 | 44.0 | top |  |
| 20 | Hyperion Greaves of the Tiger (10385, suffix 707) | 46.9 |  |  |  | 46.9 | 44.8 | 47.0 | 42.1 | 43.9 | top |  |
| 21 | Defiler's Plate Greaves (20211) | 46.6 |  |  |  | 46.6 | 44.5 | 46.8 | 42.2 | 42.9 | top |  |
| 22 | Master Cannoneer Boots (13381) | 46.3 |  |  |  | 46.3 | 44.6 | 46.4 | 43.5 | 41.5 | top |  |
| 23 | Defiler's Leather Boots (20186) | 40.1 |  |  | 6.0 | 46.1 | 43.9 | 46.3 | 42.1 | 43.8 | top |  |
| 24 | Greaves of Withering Despair (22240) | 18.2 |  |  |  | 18.2 | 46.0 | 18.6 | 17.0 | 15.5 | top |  |
| 25 | Savage Gladiator Greaves (11731) | 45.8 |  |  |  | 45.8 | 43.2 | 46.0 | 40.9 | 43.3 | top, unvalued: set not in the sim |  |
| 26 | Shadowcraft Boots (16711) | 32.9 |  |  | 6.3 | 39.1 | 45.5 | 39.5 | 33.9 | 38.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Lightforge Boots (16725) | 44.0 |  |  | 1.3 | 45.2 | 43.5 | 45.3 | 42.6 | 40.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Blessed Plate Boots (250587) | 36.0 |  |  | 8.8 | 44.8 | 43.4 | 44.8 | 42.8 | 41.2 | top |  |
| 34 | Beaststalker's Boots (16675) | 37.0 |  |  | 6.3 | 43.4 | 41.1 | 43.6 | 37.4 | 41.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Chain Greaves (20154) | 36.8 |  |  | 6.0 | 42.8 | 40.7 | 43.0 | 37.8 | 39.9 | set partner |  |
| 37 | Defiler's Mail Greaves (20199) | 36.8 |  |  | 6.0 | 42.8 | 40.7 | 43.0 | 37.8 | 39.9 | set partner |  |
| 62 | Defiler's Lizardhide Boots (20167) | 36.0 |  |  | 1.9 | 37.9 | 36.0 | 38.0 | 34.8 | 35.5 | set partner |  |
| 96 | Defias Enforcer's Prowlers (287021) | 31.9 |  |  |  | 31.9 | 30.4 | 32.0 | 30.9 | 29.9 | unvalued: set not in the sim |  |
| 142 | Boots of Elements (16670) | 19.6 |  |  | 1.3 | 20.9 | 19.9 | 21.0 | 17.9 | 19.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Boots (16715) | 12.2 |  |  | 7.0 | 19.2 | 18.7 | 19.2 | 18.4 | 17.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Sandals (16704) | 16.0 |  |  | 1.3 | 17.3 | 16.4 | 17.4 | 16.4 | 15.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Sandals (16691) | 9.4 |  |  | 1.3 | 10.7 | 10.2 | 10.7 | 10.1 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Stormcloth Boots (10039) | 10.1 |  |  |  | 10.1 | 9.6 | 10.2 | 9.6 | 9.0 | unvalued: set not in the sim |  |
| 194 | Magister's Boots (16682) | 8.4 |  |  | 1.3 | 9.8 | 9.3 | 9.8 | 9.2 | 8.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (31 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 32.1 |  |  |  | 32.1 | 59.7 | 32.5 | 31.9 | 31.4 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 21.7 |  |  |  | 21.7 | 48.6 | 22.2 | 18.5 | 21.4 | top, guide |  |
| 3 | Blackstone Ring (17713) | 17.4 |  |  |  | 17.4 | 45.0 | 17.7 | 17.2 | 16.8 | top, guide |  |
| 4 | Venomvessel Ring (280015) | 9.9 |  |  |  | 9.9 | 40.6 | 10.2 | 9.6 | 8.9 | top, guide |  |
| 5 | Tarnished Elven Ring (18500) | 11.6 |  |  |  | 11.6 | 39.1 | 12.0 | 9.6 | 11.8 | top |  |
| 6 | Rune Band of Wizardry (22339) | 8.2 |  |  |  | 8.2 | 36.1 | 8.5 | 8.1 | 7.5 | top, guide |  |
| 7 | Myrmidon's Signet (2246) | 34.7 |  |  |  | 34.7 | 32.6 | 34.9 | 32.5 | 33.6 | top, current |  |
| 8 | Legionnaire's Band (19510) | 33.3 |  |  |  | 33.3 | 31.2 | 33.5 | 30.6 | 33.1 | top |  |
| 9 | Signet of the Soulless Rider (284102) | 19.4 |  |  |  | 19.4 | 32.8 | 19.6 | 19.4 | 19.4 | top, unvalued: set not in the sim |  |
| 10 | Channeler's Ring (272406) | 2.5 |  |  |  | 2.5 | 30.8 | 2.8 | 2.5 | 2.3 | top |  |
| 11 | Ring of Demonic Guile (18314) | 1.4 |  |  |  | 1.4 | 29.8 | 1.7 | 1.5 | 1.2 | top |  |
| 12 | Painweaver Band (13098) | 28.9 |  |  |  | 28.9 | 28.1 | 28.9 | 28.6 | 28.3 | top, guide |  |
| 13 | Band of the Ogre King (18522) | 28.6 |  |  |  | 28.6 | 27.1 | 28.6 | 28.0 | 27.6 | top, guide |  |
| 14 | Queen Guard's Royal Seal (284282) | 27.4 |  |  |  | 27.4 | 25.8 | 27.5 | 25.4 | 27.2 | top |  |
| 15 | Legionnaire's Band (19511) | 27.1 |  |  |  | 27.1 | 25.4 | 27.2 | 24.9 | 26.9 | top |  |
| 16 | Magma Forged Band (22255) | 26.9 |  |  |  | 26.9 | 25.1 | 27.1 | 24.0 | 26.8 | top |  |
| 17 | Engraved Band (260219) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | 26.2 | 26.4 | top |  |
| 18 | Opal Ring of the Tiger (11980, suffix 699) | 25.9 |  |  |  | 25.9 | 24.3 | 26.1 | 23.5 | 26.3 | top |  |
| 19 | Prismatic Band of the Tiger (12017, suffix 698) | 24.9 |  |  |  | 24.9 | 23.4 | 25.1 | 22.6 | 25.2 | top |  |
| 20 | Band of Flesh (13373) | 24.6 |  |  |  | 24.6 | 23.2 | 24.8 | 23.2 | 23.2 | top, guide |  |
| 21 | Don Mauricio's Band of Domination (22433) | 24.0 |  |  |  | 24.0 | 23.4 | 24.0 | 23.7 | 23.4 | top |  |
| 22 | Peridot Circle of the Tiger (11979, suffix 696) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.4 | 23.9 | top |  |
| 23 | Vermilion Band of the Tiger (11992, suffix 696) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.4 | 23.9 | top |  |
| 24 | Granite Ring of the Tiger (12005, suffix 696) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.4 | 23.9 | top |  |
| 25 | Jungle Ring of the Tiger (12016, suffix 696) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | 21.4 | 23.9 | top |  |
| 26 | Drakeclaw Band of the Tiger (10795, suffix 695) | 23.8 |  |  |  | 23.8 | 22.1 | 23.9 | 20.0 | 23.9 | top |  |
| 27 | Ezra's Seal of Authenticity (276396) | 23.4 |  |  |  | 23.4 | 21.9 | 23.4 | 19.4 | 22.1 | top, guide |  |
| 28 | Band of Vigor (18302) | 23.1 |  |  |  | 23.1 | 21.7 | 23.2 | 21.3 | 22.9 | top |  |
| 29 | Ouroboros Ring (260216) | 22.9 |  |  |  | 22.9 | 21.8 | 22.9 | 21.9 | 21.1 | top |  |
| 32 | Sawyer Family Seal (276333) | 21.9 |  |  |  | 21.9 | 21.0 | 21.9 | 21.5 | 20.9 | top |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 105.3 |  |  | 105.3 | 105.3 | 105.3 | 105.3 | 105.3 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 41.1 | 13.3 |  |  | 54.5 | 50.2 | 54.6 | 51.1 | 51.6 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 32.4 |  |  |  | 32.4 | 31.4 | 32.4 | 32.1 | 31.8 | top, guide |  |
| 4 | Smolderweb's Eye (13213) | 1.4 |  |  |  | 1.4 | 29.8 | 1.7 | 1.5 | 1.3 | top, guide |  |
| 5 | Rune of the Guard Captain (19120) | 9.0 |  |  |  | 9.0 | 28.5 | 9.2 | 9.1 | 8.9 | top, guide |  |
| 6 | Heart of Wyrmthalak (22321) | 2.4 | 21.1 |  |  | 23.6 | 22.9 | 23.8 | 22.6 | 22.6 | top, guide |  |
| 7 | Behemoth Bones (280065) | 19.4 |  |  |  | 19.4 | 18.5 | 19.4 | 19.4 | 19.4 | top, guide |  |
| 8 | Hand of Justice (11815) | 6.8 | 11.8 |  |  | 18.6 | 18.4 | 18.6 | 18.6 | 18.6 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 17.9 |  |  | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | top, guide |  |
| 10 | Counterattack Lodestone (18537) | 17.1 |  |  |  | 17.1 | 16.3 | 17.1 | 17.1 | 17.1 | top, guide |  |
| 11 | Blackhand's Breadth (13965) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | 15.2 | 15.3 | top, guide |  |
| 12 | Cannonball Runner (13382) | 0.7 |  |  |  | 0.7 | 14.9 | 0.8 | 0.8 | 0.7 | top, guide: unmodelled use |  |
| 13 | Lucky Shovelnose Tuft (280060) | 14.7 |  |  |  | 14.7 | 14.0 | 14.7 | 14.7 | 14.7 | top |  |
| 14 | Vigilance Charm (18370) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | 13.3 | 13.3 | top |  |
| 15 | Scalding Flamehoof (280074) | 12.4 |  |  |  | 12.4 | 11.7 | 12.5 | 11.4 | 12.3 | top, guide |  |
| 16 | Thaelemaches' Talisman (276337) | 11.4 |  |  |  | 11.4 | 10.6 | 11.4 | 10.9 | 10.9 | top |  |
| 17 | Winds of Tanaris (286556) | 9.2 |  |  |  | 9.2 | 8.7 | 9.2 | 9.1 | 9.2 | top |  |
| 18 | Darkmoon Card: Heroism (19287) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | top |  |
| 19 | Defiler's Talisman (20072) | 9.1 |  |  |  | 9.1 | 8.5 | 9.1 | 8.7 | 8.2 | top, unvalued: unmodelled use |  |
| 20 | Bolt's Charged Eyeball (280032) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | top |  |
| 21 | Jewel of the Guard Captain (270225) | 8.5 |  |  |  | 8.5 | 8.4 | 8.5 | 8.6 | 8.6 | top |  |
| 22 | Relentless Raider's Seal (272060) | 8.3 |  |  |  | 8.3 | 7.6 | 8.3 | 7.7 | 7.2 | top |  |
| 24 | Defiler's Talisman (21115) | 7.5 |  |  |  | 7.5 | 7.1 | 7.6 | 7.2 | 6.8 | unvalued: unmodelled use |  |
| 27 | Frostwolf Insignia Rank 6 (17909) | 5.5 |  |  |  | 5.5 | 4.5 | 5.5 | -3.2 | 4.2 | unvalued: unmodelled use |  |
| 28 | Defender's Grip Stabilizer (272440) | 4.0 |  |  |  | 4.0 | 3.1 | 4.0 | -1.8 | 3.4 | guide |  |
| 29 | Glimmering Mithril Insignia (10418) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | 3.2 | 2.9 | unvalued: unmodelled use |  |
| 30 | Hyper-Radiant Flame Reflector (18638) | 3.3 |  |  |  | 3.3 | 2.3 | 3.5 | 1.9 | 1.9 | unvalued: unmodelled use |  |
| 31 | Force of Will (11810) | 1.2 | 2.2 |  |  | 3.5 | 3.2 | 3.5 | 1.7 | 3.3 | guide |  |
| 35 | Smotts' Compass (4130) | 2.8 |  |  |  | 2.8 | 2.3 | 2.8 | -1.6 | 2.1 | guide |  |
| 36 | Mark of Tyranny (13966) | 2.8 |  |  |  | 2.8 | 2.3 | 2.8 | -1.6 | 2.1 | guide |  |
| 37 | Frostwolf Insignia Rank 3 (17906) | 2.8 |  |  |  | 2.8 | 2.3 | 2.8 | -1.6 | 2.1 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 4 (17907) | 2.8 |  |  |  | 2.8 | 2.3 | 2.8 | -1.6 | 2.1 | unvalued: unmodelled use |  |
| 39 | Frostwolf Insignia Rank 5 (17908) | 2.8 |  |  |  | 2.8 | 2.3 | 2.8 | -1.6 | 2.1 | unvalued: unmodelled use |  |
| 40 | Arena Grand Master (19024) | 2.8 |  |  |  | 2.8 | 2.3 | 2.8 | -1.6 | 2.1 | guide: unmodelled use |  |
| 41 | The Lion Horn of Stormwind (14557) | 2.5 |  |  |  | 2.5 | 1.9 | 2.5 | -1.1 | 2.0 | guide |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (43 of 736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 1.9 | 14.9 |  |  | 16.8 | 16.2 | 16.9 | 16.0 | 15.9 | top, current |  |
| 2 | Pip's Skinner (12709) | 11.4 |  | -12.8 |  | -1.4 | -1.9 | -1.4 | -1.4 | -1.4 | top |  |
| 3 | Bonescraper (13368) | 17.1 |  | -28.8 |  | -11.7 | -12.5 | -11.7 | -11.7 | -11.7 | top |  |
| 4 | Iceblade Hacker (13952) | 0.0 | 170.2 | -182.7 |  | -12.5 | -12.5 | -12.5 | -12.5 | -12.5 | top, guide |  |
| 5 | Dark Whisper Blade (20720) | 6.7 |  | -25.6 |  | -19.0 | -19.4 | -18.9 | -19.1 | -19.4 | top |  |
| 6 | Frightalon (14024) | 11.4 |  | -31.0 |  | -19.6 | -20.1 | -19.6 | -19.6 | -19.6 | top |  |
| 7 | Flurry Axe (871) | 0.0 | 59.0 | -78.8 |  | -19.7 | -19.7 | -19.7 | -19.7 | -19.7 | top |  |
| 8 | Felstriker (12590) | 0.0 | 30.4 | -56.8 |  | -26.4 | -26.4 | -26.4 | -26.4 | -26.4 | top, guide |  |
| 9 | Julie's Dagger (6660) | 0.0 |  | -26.9 |  | -26.9 | -26.9 | -26.9 | -26.9 | -26.9 | top, unvalued: unmodelled chance on hit |  |
| 10 | Blood Talon (12795) | 0.0 | 4.1 | -37.5 |  | -33.5 | -33.5 | -33.5 | -33.5 | -33.5 | top |  |
| 11 | Hookfang Shanker (11635) | 0.0 | 9.5 | -44.2 |  | -34.8 | -34.8 | -34.8 | -34.8 | -34.8 | top |  |
| 12 | King Mosh's Tooth (286613) | 18.6 |  | -58.5 |  | -39.9 | -41.1 | -39.8 | -42.3 | -39.5 | top |  |
| 13 | Scarlet Kris (5267) | 17.8 |  | -58.0 |  | -40.4 | -41.6 | -40.2 | -42.9 | -40.8 | top |  |
| 14 | Darrowspike (13984) | 0.0 | 13.1 | -60.3 |  | -47.2 | -47.2 | -47.2 | -47.2 | -47.2 | top |  |
| 15 | Tunnelweb Pincer (280085) | 19.7 |  | -69.0 |  | -49.2 | -50.2 | -49.1 | -51.0 | -49.5 | top |  |
| 16 | Vilerend Slicer (11603) | 0.0 | 18.2 | -67.3 |  | -49.1 | -49.1 | -49.1 | -49.1 | -49.1 | top |  |
| 17 | Shadowblade (2163) | 6.5 | 11.2 | -95.7 |  | -78.0 | -50.0 | -77.7 | -79.0 | -78.0 | top |  |
| 18 | Tooth of the Matriarch (280021) | 17.8 |  | -68.9 |  | -51.1 | -52.0 | -51.0 | -53.3 | -50.7 | top |  |
| 19 | Scout's Blade (19542) | 17.0 |  | -69.0 |  | -52.0 | -53.4 | -51.9 | -55.0 | -52.0 | top |  |
| 20 | Dire Nail of the Tiger (10828, suffix 689) | 17.9 |  | -71.7 |  | -53.8 | -54.9 | -53.7 | -55.4 | -53.5 | top |  |
| 21 | Lefty's Brass Knuckle (22317) | 22.9 |  | -77.3 |  | -54.4 | -55.9 | -54.2 | -57.0 | -54.0 | top |  |
| 23 | Darkspear Insurgent's Spellblade (272083) | 14.1 |  | -70.1 |  | -56.0 | -56.9 | -56.0 | -56.1 | -56.5 | top |  |
| 30 | Silent Fang (13953) | 0.0 |  | -60.6 |  | -60.6 | -60.6 | -60.6 | -60.6 | -60.6 | unvalued: unmodelled chance on hit |  |
| 33 | Enchanted Azsharite Felbane Dagger (10697) | 10.2 |  | -77.8 |  | -67.5 | -68.0 | -67.5 | -67.5 | -67.5 | unvalued: unmodelled use |  |
| 34 | Talon of Tor'Rel (280012) | 12.9 |  | -80.5 |  | -67.6 | -68.2 | -67.5 | -67.8 | -68.0 | guide |  |
| 38 | Mirah's Song (15806) | 21.2 |  | -90.8 |  | -69.5 | -70.9 | -69.5 | -71.5 | -69.2 | guide |  |
| 51 | Ironwood Blade (279259) | 21.2 |  | -127.0 |  | -105.8 | -78.5 | -105.5 | -106.2 | -106.8 | guide |  |
| 54 | Ironfoe (11684) | 0.0 | 71.6 | -150.5 |  | -79.0 | -79.0 | -79.0 | -79.0 | -79.0 | guide |  |
| 57 | Greenhammer (279261) | 18.6 |  | -126.2 |  | -107.5 | -80.4 | -107.2 | -109.6 | -108.3 | guide |  |
| 80 | Scaleguard Scimitar (280022) | 27.0 |  | -131.3 |  | -104.3 | -105.5 | -104.3 | -104.8 | -105.2 | guide |  |
| 84 | Hurd Smasher (13198) | 0.0 |  | -108.3 |  | -108.3 | -108.3 | -108.3 | -108.3 | -108.3 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17733) | 8.3 |  | -121.7 |  | -113.4 | -113.9 | -113.3 | -113.8 | -114.2 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of Stone (17943) | 1.5 |  | -121.3 |  | -119.8 | -119.8 | -119.8 | -120.0 | -120.2 | unvalued: unmodelled chance on hit |  |
| 104 | Jang'thraze the Protector (9380) | 0.0 |  | -123.0 |  | -123.0 | -123.0 | -123.0 | -123.0 | -123.0 | unvalued: unmodelled use, chance on hit |  |
| 105 | Jang'thraze the Protector (11086) | 0.0 |  | -123.0 |  | -123.0 | -123.0 | -123.0 | -123.0 | -123.0 | unvalued: unmodelled use, chance on hit |  |
| 107 | Cinderedge Crescent (280029) | 23.1 |  | -146.8 |  | -123.6 | -124.5 | -123.6 | -124.0 | -124.3 | guide |  |
| 108 | Thrash Blade (17705) | 0.0 | 60.9 | -185.1 |  | -124.2 | -124.2 | -124.2 | -124.2 | -124.2 | guide |  |
| 116 | Fist of the Damned (10804) | 0.6 |  | -128.1 |  | -127.5 | -127.6 | -127.5 | -128.3 | -127.5 | unvalued: unmodelled chance on hit |  |
| 138 | Krol Blade (2244) | 28.4 |  | -168.4 |  | -140.1 | -140.8 | -140.1 | -140.3 | -140.3 | guide |  |
| 144 | Blade of Senseless Slaughter (284101) | 22.6 |  | -165.6 |  | -143.0 | -144.2 | -142.9 | -144.1 | -143.2 | unvalued: set not in the sim |  |
| 149 | Dal'Rend's Sacred Charge (12940) | 20.6 |  | -166.4 |  | -145.9 | -146.2 | -145.9 | -145.9 | -145.8 | guide |  |
| 194 | Demonfork (12621) | 0.0 |  | -175.8 |  | -175.8 | -175.8 | -175.8 | -175.8 | -175.8 | unvalued: unmodelled chance on hit |  |
| 198 | Serenity (12781) | 0.0 |  | -182.3 |  | -182.3 | -182.3 | -182.3 | -182.3 | -182.3 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 1093 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 166.8 |  |  |  | 166.8 | 163.5 | 166.8 | 154.4 | 143.6 | top, guide |  |
| 2 | The Immovable Object (19321) | 166.3 |  |  |  | 166.3 | 162.6 | 166.3 | 154.7 | 144.3 | top, guide |  |
| 3 | Intricately Runed Shield (18696) | 151.9 |  |  |  | 151.9 | 148.6 | 151.9 | 141.3 | 131.8 | top, guide |  |
| 4 | Observer's Shield (18485) | 124.8 |  |  |  | 124.8 | 150.8 | 125.1 | 114.7 | 105.4 | top, guide |  |
| 5 | Dreadguard's Protector (18756) | 148.2 |  |  |  | 148.2 | 144.7 | 148.2 | 137.8 | 128.8 | top, guide |  |
| 6 | Barrier Shield (18499) | 146.9 |  |  |  | 146.9 | 144.3 | 146.8 | 136.8 | 128.4 | top, guide |  |
| 7 | Petrified Bark Shield (18352) | 144.0 |  |  |  | 144.0 | 141.1 | 143.9 | 133.8 | 124.8 | top |  |
| 8 | Blackskull Shield (1169) | 143.5 |  |  |  | 143.5 | 137.6 | 143.6 | 131.2 | 123.5 | top, current | yes |
| 9 | Bloodfur Bulwark (280063) | 142.3 |  |  |  | 142.3 | 139.7 | 142.4 | 132.2 | 124.0 | top, guide |  |
| 10 | Fatebound Buckler (279831) | 142.3 |  |  |  | 142.3 | 138.7 | 142.3 | 131.7 | 124.5 | top |  |
| 11 | Avalanchion's Stony Hide (18673) | 141.9 |  |  |  | 141.9 | 138.8 | 141.9 | 131.4 | 122.0 | top, guide |  |
| 12 | Raptorscale Bulwark (280014) | 141.6 |  |  |  | 141.6 | 138.1 | 141.6 | 128.8 | 121.8 | top |  |
| 13 | Triumphant Shield of the Tiger (15687, suffix 699) | 139.8 |  |  |  | 139.8 | 136.2 | 139.9 | 127.9 | 122.4 | top |  |
| 14 | Masterwork Shield of the Tiger (10271, suffix 698) | 138.8 |  |  |  | 138.8 | 135.2 | 138.9 | 127.1 | 121.3 | top |  |
| 15 | Hyperion Shield of the Tiger (10367, suffix 698) | 138.8 |  |  |  | 138.8 | 135.2 | 138.9 | 127.1 | 121.3 | top |  |
| 16 | Exalted Shield of the Tiger (14982, suffix 698) | 138.8 |  |  |  | 138.8 | 135.2 | 138.9 | 127.1 | 121.3 | top |  |
| 17 | Mercurial Guard of the Tiger (10158, suffix 698) | 136.7 |  |  |  | 136.7 | 133.1 | 136.8 | 125.1 | 119.5 | top |  |
| 18 | Crest of Retribution (13375) | 136.7 |  |  |  | 136.7 | 133.9 | 136.7 | 126.8 | 118.8 | top |  |
| 19 | Wall of the Dead (1979) | 134.2 |  |  |  | 134.2 | 130.9 | 134.2 | 124.3 | 115.8 | top |  |
| 20 | Demon Guard of the Tiger (10366, suffix 696) | 133.2 |  |  |  | 133.2 | 129.8 | 133.3 | 121.8 | 116.3 | top |  |
| 21 | Draconian Deflector (12602) | 132.4 |  |  |  | 132.4 | 128.8 | 132.6 | 116.8 | 111.5 | top, guide |  |
| 23 | Heroic Guard of the Tiger (15887, suffix 696) | 132.2 |  |  |  | 132.2 | 128.8 | 132.2 | 120.9 | 115.5 | top |  |
| 25 | Sacred Protector (16998) | 131.7 |  |  |  | 131.7 | 128.8 | 131.7 | 121.0 | 111.5 | top |  |

## ranged (31 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 3.7 |  |  |  | 3.7 | 32.0 | 4.0 | 3.8 | 3.5 | top, guide |  |
| 2 | Blackcrow (12651) | 4.3 |  |  |  | 4.3 | 29.6 | 4.7 | 3.8 | 4.3 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 12.5 |  |  |  | 12.5 | 26.1 | 12.7 | 12.3 | 12.1 | top, guide |  |
| 4 | Bloodseeker (19107) | 17.9 |  |  |  | 17.9 | 16.8 | 17.9 | 16.2 | 18.1 | top, current |  |
| 5 | Truesight Rifle (280083) | 15.2 |  |  |  | 15.2 | 14.8 | 15.2 | 15.1 | 14.9 | top, guide |  |
| 6 | Precisely Calibrated Boomstick (2100) | 14.7 |  |  |  | 14.7 | 14.2 | 14.8 | 13.2 | 15.1 | top, guide |  |
| 7 | Crystal Slugthrower (20722) | 14.4 |  |  |  | 14.4 | 13.7 | 14.4 | 14.3 | 14.2 | top |  |
| 8 | Archstrike Bow of the Tiger (15289, suffix 684) | 14.2 |  |  |  | 14.2 | 13.2 | 14.2 | 12.8 | 14.3 | top |  |
| 9 | Ankle Slicers (284587) | 13.7 |  |  |  | 13.7 | 12.9 | 13.7 | 13.3 | 13.0 | top |  |
| 10 | Hawkeye Bow of the Bear (15296, suffix 1194) | 12.6 |  |  |  | 12.6 | 11.9 | 12.6 | 12.3 | 12.1 | top |  |
| 10 | Hawkeye Bow of the Beast (15296, suffix 990031) | 13.4 |  |  |  | 13.4 | 12.5 | 13.4 | 12.2 | 13.0 | top |  |
| 10 | Hawkeye Bow of the Tiger (15296, suffix 683) | 13.1 |  |  |  | 13.1 | 12.3 | 13.2 | 12.0 | 13.3 | top |  |
| 11 | Eaglehorn Long Bow (13023) | 13.2 |  |  |  | 13.2 | 12.2 | 13.3 | 10.9 | 13.2 | top |  |
| 12 | Gorewood Bow (16996) | 12.6 |  |  |  | 12.6 | 11.8 | 12.6 | 11.6 | 11.9 | top, guide |  |
| 13 | Riphook (12653) | 12.6 |  |  |  | 12.6 | 11.9 | 12.6 | 12.6 | 12.6 | top |  |
| 14 | Willey's Portable Howitzer (13380) | 12.5 |  |  |  | 12.5 | 11.8 | 12.6 | 12.2 | 11.8 | top |  |
| 15 | Guttbuster (13139) | 12.2 |  |  |  | 12.2 | 11.3 | 12.2 | 10.4 | 12.4 | top |  |
| 16 | Heartseeking Crossbow (13040) | 12.2 |  |  |  | 12.2 | 11.2 | 12.3 | 10.1 | 12.2 | top |  |
| 17 | Flightblade Throwing Axe (13173) | 12.1 |  |  |  | 12.1 | 11.4 | 12.1 | 12.0 | 12.1 | top |  |
| 18 | Carapace Spine Crossbow (18738) | 11.9 |  |  |  | 11.9 | 11.1 | 12.0 | 10.5 | 11.4 | top |  |
| 19 | Blasthorn Bow of the Beast (15288, suffix 990159) | 11.6 |  |  |  | 11.6 | 10.9 | 11.7 | 10.8 | 11.2 | top |  |
| 19 | Blasthorn Bow of the Tiger (15288, suffix 681) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 10.7 | 11.9 | top |  |
| 20 | Quillfire Bow of the Tiger (15295, suffix 681) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 10.7 | 11.9 | top |  |
| 21 | Burnside Rifle of the Beast (15324, suffix 990159) | 11.6 |  |  |  | 11.6 | 10.9 | 11.7 | 10.8 | 11.2 | top |  |
| 21 | Burnside Rifle of the Tiger (15324, suffix 681) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 10.7 | 11.9 | top |  |
| 22 | Sharpshooter Harquebus of the Beast (15325, suffix 990159) | 11.6 |  |  |  | 11.6 | 10.9 | 11.7 | 10.8 | 11.2 | top |  |
| 22 | Sharpshooter Harquebus of the Tiger (15325, suffix 681) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 10.7 | 11.9 | top |  |
| 23 | Vicious Throwing Stars (270106) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 10.7 | 11.9 | top |  |
| 24 | Burstshot Harquebus (13248) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 11.4 | 11.2 | top |  |
| 30 | Abigail's Hope (276332) | 11.2 |  |  |  | 11.2 | 10.6 | 11.2 | 11.0 | 10.8 | top |  |
| 34 | Houndmaster's Bow (11628) | 10.8 |  |  |  | 10.8 | 10.3 | 10.8 | 10.8 | 10.8 | top |  |

