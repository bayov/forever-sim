# Shortlist: warrior_protection_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `24253de8d91cbc2e2fb2`, in 5m4s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 48.0209, Crit 14.7327, Parry 7.9131, Dodge 7.5428, Hit 2.8798, Block 2.2393
- below 8% hit: Expertise 39.4083, Hit 25.5647, Crit 13.2248, Parry 4.5597, Dodge 4.5083, Block 2.5309
- above 8% hit: Expertise 48.1771, Crit 14.8397, Parry 7.6478, Dodge 7.4643, Hit 3.0830, Block 2.6402
- below 440 Defense: Expertise 47.2236, Crit 14.5787, Parry 6.9248, Dodge 5.9277, Hit 3.6820, BlockValue 1.3397
- above 440 Defense: Expertise 52.5115, Crit 16.3494, Parry 8.6084, Dodge 8.1256, Block 4.2180, Hit 2.7367

## head (37 of 1994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 89.0 |  |  |  | 89.0 | 129.8 | 89.9 | 86.5 | 87.7 | top, current |  |
| 2 | Helm of the Executioner (22411) | 77.0 |  |  |  | 77.0 | 110.0 | 77.7 | 76.8 | 73.9 | top, guide |  |
| 3 | Crown of Heroism (226860) | 100.7 |  |  | 6.3 | 107.0 | 104.4 | 107.5 | 106.0 | 106.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Faceguard of Heroism (226869) | 94.8 |  |  | 6.3 | 101.1 | 98.4 | 101.3 | 99.7 | 100.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Stalwart Helm (250599) | 56.5 |  |  |  | 56.5 | 100.5 | 57.2 | 54.4 | 52.0 | top |  |
| 6 | Outlaw's Collar (279253) | 92.7 |  |  |  | 92.7 | 84.1 | 92.2 | 87.0 | 98.0 | top, guide |  |
| 7 | Defias Enforcer's Mask (287019) | 91.3 |  |  |  | 91.3 | 82.2 | 91.7 | 91.6 | 95.8 | top, guide: set not in the sim |  |
| 8 | Helm of Valor (16731) | 88.7 |  |  | 6.5 | 95.2 | 91.3 | 95.2 | 91.0 | 93.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Mask of the Unforgiven (13404) | 46.4 |  |  |  | 46.4 | 89.2 | 46.9 | 47.6 | 49.0 | top, guide |  |
| 10 | Helm of Narv (2245) | 87.3 |  |  |  | 87.3 | 81.2 | 86.8 | 82.0 | 88.7 | top |  |
| 11 | Warbear Helm (252485) | 83.5 |  |  |  | 83.5 | 78.5 | 83.2 | 80.8 | 85.8 | top |  |
| 12 | Dinofrill Casque (280019) | 80.8 |  |  |  | 80.8 | 73.9 | 80.4 | 74.9 | 83.3 | top |  |
| 13 | Crown of Tyranny (13359) | 78.7 |  |  |  | 78.7 | 76.2 | 79.0 | 78.8 | 79.2 | top |  |
| 14 | Lightforge Helm (16727) | 77.5 |  |  | 1.3 | 78.8 | 75.6 | 78.8 | 74.7 | 76.7 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Enchanted Thorium Helm (12620) | 77.7 |  |  |  | 77.7 | 75.2 | 77.8 | 75.7 | 77.2 | top, guide |  |
| 16 | The Black Helm (276071) | 76.6 |  |  |  | 76.6 | 74.2 | 76.8 | 74.8 | 76.2 | top |  |
| 17 | Exalted Helmet of the Beast (14979, suffix 990574) | 75.2 |  |  |  | 75.2 | 71.0 | 75.0 | 69.9 | 73.8 | top |  |
| 17 | Exalted Helmet of the Tiger (14979, suffix 723) | 76.6 |  |  |  | 76.6 | 69.1 | 76.0 | 66.7 | 75.2 | top |  |
| 18 | Ancient Giant's Gaze (284270) | 75.2 |  |  |  | 75.2 | 73.8 | 75.6 | 72.8 | 71.7 | top |  |
| 19 | Eye of Rend (12587) | 67.1 |  |  |  | 67.1 | 75.5 | 67.5 | 68.0 | 69.3 | top |  |
| 20 | Hyperion Helm of the Beast (10388, suffix 990574) | 74.8 |  |  |  | 74.8 | 70.6 | 74.6 | 69.5 | 73.4 | top |  |
| 21 | Imperial Plate Helm (12427) | 65.3 |  |  | 8.8 | 74.0 | 72.8 | 74.3 | 72.5 | 71.5 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 22 | Backwood Helm (18421) | 71.9 |  |  |  | 71.9 | 64.2 | 71.5 | 64.3 | 74.2 | top |  |
| 23 | Commander's Helm of the Beast (10379, suffix 990574) | 74.0 |  |  |  | 74.0 | 69.8 | 73.8 | 68.8 | 72.7 | top |  |
| 24 | Golem Skull Helm (11746) | 73.7 |  |  |  | 73.7 | 71.0 | 73.8 | 71.4 | 73.0 | top |  |
| 25 | Scarlet Executioner's Guise (284086) | 40.3 |  |  |  | 40.3 | 73.0 | 40.6 | 40.5 | 39.0 | top |  |
| 26 | Beaststalker's Cap (16677) | 65.7 |  |  | 5.7 | 71.4 | 65.0 | 70.8 | 64.3 | 72.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shadowcraft Cap (16707) | 63.5 |  |  | 5.7 | 69.2 | 62.8 | 68.5 | 63.2 | 71.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Savage Gladiator Helm (11729) | 69.0 |  |  |  | 69.0 | 64.9 | 68.8 | 65.5 | 69.7 | unvalued: set not in the sim |  |
| 60 | Blessed Plate Helm (250593) | 49.5 |  |  | 7.8 | 57.4 | 56.2 | 57.6 | 54.9 | 54.2 | set partner |  |
| 104 | Coif of Elements (16667) | 40.4 |  |  | 1.3 | 41.6 | 41.1 | 41.9 | 40.9 | 40.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Wildheart Cowl (16720) | 26.2 |  |  | 6.3 | 32.5 | 32.2 | 32.6 | 32.5 | 32.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Mask (16698) | 21.4 |  |  | 1.3 | 22.7 | 22.8 | 22.8 | 23.6 | 22.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Crown (16693) | 18.6 |  |  | 1.3 | 19.9 | 19.9 | 19.9 | 20.6 | 20.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Crown (16686) | 15.8 |  |  | 1.3 | 17.1 | 17.1 | 17.2 | 17.6 | 17.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Twilight Cultist Cowl (20408) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | 3.2 | 3.2 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 517 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 48.0 |  |  |  | 48.0 | 41.6 | 47.2 | 42.4 | 50.9 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 18.1 |  |  |  | 18.1 | 46.8 | 18.2 | 19.6 | 19.6 | top, current |  |
| 3 | Beads of Ogre Might (22150) | 22.3 |  |  |  | 22.3 | 44.5 | 22.6 | 23.8 | 22.4 | top, guide |  |
| 4 | Star of Mystaria (12103) | 11.1 |  |  |  | 11.1 | 40.7 | 11.4 | 12.8 | 11.3 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 16.6 |  |  |  | 16.6 | 39.5 | 16.8 | 18.6 | 17.1 | top |  |
| 6 | Artifact Seeker's Pendant (277202) | 36.0 |  |  |  | 36.0 | 33.2 | 35.8 | 34.6 | 37.8 | top |  |
| 7 | Pendant of Celerity (22340) | 16.6 |  |  |  | 16.6 | 36.0 | 16.3 | 13.8 | 17.6 | top, guide |  |
| 8 | Nacreous Shell Necklace (22403) | 11.2 |  |  |  | 11.2 | 33.9 | 11.4 | 12.7 | 11.4 | top |  |
| 9 | Scout's Medallion (19534) | 31.0 |  |  |  | 31.0 | 26.4 | 30.4 | 26.7 | 33.3 | top |  |
| 10 | Sentimental Locket (276740) | 10.9 |  |  |  | 10.9 | 33.3 | 11.2 | 11.8 | 10.8 | top |  |
| 11 | Woven Ivy Necklace (19159) | 29.8 |  |  |  | 29.8 | 26.8 | 29.4 | 27.6 | 31.4 | top |  |
| 12 | Conqueror's Medallion (12059) | 29.9 |  |  |  | 29.9 | 28.0 | 29.8 | 29.2 | 31.1 | top |  |
| 13 | Prismatic Pendant of the Beast (12048, suffix 990309) | 27.9 |  |  |  | 27.9 | 25.6 | 27.7 | 26.6 | 29.4 | top |  |
| 14 | Evil Eye Pendant (18381) | 25.8 |  |  |  | 25.8 | 19.8 | 25.0 | 19.9 | 29.4 | top |  |
| 15 | Mark of Fordring (15411) | 27.8 |  |  |  | 27.8 | 25.6 | 27.9 | 27.6 | 29.4 | top, guide |  |
| 16 | Emberfury Talisman (12929) | 26.1 |  |  |  | 26.1 | 25.4 | 26.4 | 26.6 | 28.1 | top |  |
| 17 | Abyssal War Beads (20695) | 25.8 |  |  |  | 25.8 | 25.6 | 25.9 | 27.2 | 26.6 | top |  |
| 18 | Vermilion Necklace of the Beast (12027, suffix 990420) | 25.6 |  |  |  | 25.6 | 23.6 | 25.4 | 24.5 | 26.9 | top |  |
| 19 | Granite Necklace of the Beast (12036, suffix 990420) | 25.6 |  |  |  | 25.6 | 23.6 | 25.4 | 24.5 | 26.9 | top |  |
| 20 | Jungle Necklace of the Beast (12046, suffix 990420) | 25.6 |  |  |  | 25.6 | 23.6 | 25.4 | 24.5 | 26.9 | top |  |
| 21 | Scout's Medallion (19535) | 24.8 |  |  |  | 24.8 | 21.1 | 24.4 | 21.4 | 26.6 | top |  |
| 22 | Will of the Martyr (17044) | 25.6 |  |  |  | 25.6 | 24.9 | 25.6 | 26.5 | 26.1 | top, guide |  |
| 23 | Frostwolf Legionnaire's Pendant (19095) | 24.8 |  |  |  | 24.8 | 24.6 | 24.9 | 26.2 | 25.6 | top |  |
| 24 | Talisman of Evasion (13177) | 23.0 |  |  |  | 23.0 | 16.3 | 22.4 | 18.1 | 26.1 | top |  |
| 25 | Verek's Collar (11755) | 24.1 |  |  |  | 24.1 | 20.3 | 24.0 | 22.9 | 25.9 | top |  |
| 26 | Sunprism Pendant (20649) | 23.8 |  |  |  | 23.8 | 20.1 | 23.3 | 20.2 | 25.6 | top |  |
| 27 | Imperial Jewel (11933) | 24.4 |  |  |  | 24.4 | 23.8 | 24.5 | 25.2 | 24.9 | top |  |
| 28 | Mark of Captivity (287024) | 22.9 |  |  |  | 22.9 | 21.8 | 22.8 | 23.4 | 24.7 | top |  |
| 30 | Obsidian Pendant of the Beast (12035, suffix 990088) | 23.3 |  |  |  | 23.3 | 21.4 | 23.1 | 22.2 | 24.6 | top |  |
| 34 | Strength of Mugamba (19574) | 21.6 |  |  |  | 21.6 | 20.6 | 21.6 | 22.2 | 23.2 | top |  |
| 40 | Medallion of Grand Marshal Morris (13091) | 14.9 |  |  |  | 14.9 | 13.2 | 14.7 | 14.7 | 17.9 | guide |  |
| 60 | Lei of Lilies (1315) | 10.5 |  |  |  | 10.5 | 10.7 | 10.6 | 11.4 | 11.1 | unvalued: unmodelled use |  |

## shoulder (36 of 1751 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Spaulders (20212) | 97.3 |  |  | 6.3 | 103.7 | 97.1 | 103.3 | 95.9 | 102.6 | top, current | yes |
| 2 | Spaulders of Containment (287022) | 89.0 |  |  |  | 89.0 | 79.8 | 89.3 | 88.0 | 92.5 | top, guide |  |
| 3 | Defiler's Lamellar Spaulders (20184) | 92.0 |  |  |  | 92.0 | 85.4 | 91.7 | 83.8 | 90.7 | top |  |
| 4 | Darkspear Spaulders (272108) | 89.2 |  |  |  | 89.2 | 87.0 | 89.8 | 88.0 | 88.0 | top |  |
| 5 | Pauldrons of Heroism (226867) | 79.8 |  |  | 6.3 | 86.2 | 81.2 | 86.0 | 80.5 | 85.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Spaulders of Heroism (226858) | 79.8 |  |  | 6.3 | 86.2 | 81.5 | 86.0 | 80.3 | 84.8 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 7 | Darkspear Epaulets (272106) | 82.4 |  |  |  | 82.4 | 72.2 | 81.6 | 71.8 | 85.5 | top |  |
| 8 | Lightforge Spaulders (16729) | 63.0 |  |  | 1.3 | 64.3 | 82.5 | 64.6 | 61.5 | 62.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Defiler's Leather Shoulders (20194) | 72.5 |  |  | 6.3 | 79.0 | 72.5 | 78.4 | 72.5 | 80.0 | top |  |
| 10 | Spaulders of Valor (16733) | 73.3 |  |  | 6.5 | 79.8 | 75.3 | 79.6 | 74.7 | 79.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Darkspear Pauldrons (272105) | 72.8 |  |  |  | 72.8 | 62.9 | 72.0 | 63.4 | 77.2 | top |  |
| 12 | Darkspear Mantle (272107) | 73.5 |  |  |  | 73.5 | 71.7 | 74.0 | 71.9 | 72.1 | top |  |
| 13 | Defiler's Chain Pauldrons (20158) | 64.5 |  |  | 6.3 | 70.8 | 64.5 | 70.2 | 63.4 | 71.8 | top |  |
| 14 | Slamshot Shoulders (13166) | 61.0 |  |  |  | 61.0 | 71.7 | 61.4 | 60.1 | 58.4 | top |  |
| 15 | Ebonsteel Spaulders (12557) | 70.7 |  |  |  | 70.7 | 67.0 | 70.6 | 65.2 | 68.3 | top, guide |  |
| 16 | Defiler's Mail Pauldrons (20203) | 63.5 |  |  | 6.3 | 69.9 | 66.1 | 69.7 | 66.0 | 69.7 | top |  |
| 17 | Savage Gladiator Shoulders (277117) | 47.2 |  |  |  | 47.2 | 69.3 | 47.6 | 47.9 | 46.0 | top, guide: set not in the sim |  |
| 18 | Truestrike Shoulders (12927) | 34.4 |  |  |  | 34.4 | 67.8 | 34.8 | 35.6 | 33.7 | top, guide |  |
| 19 | Defiler's Lizardhide Shoulders (20175) | 64.3 |  |  | 2.9 | 67.2 | 62.6 | 67.0 | 62.9 | 67.5 | top |  |
| 20 | Bile-etched Spaulders (18384) | 63.8 |  |  |  | 63.8 | 61.2 | 63.9 | 60.8 | 62.4 | top |  |
| 21 | Bulky Iron Spaulders (18493) | 62.7 |  |  |  | 62.7 | 60.2 | 62.8 | 60.0 | 61.5 | top |  |
| 22 | Hyperion Pauldrons of the Beast (10390, suffix 990353) | 62.3 |  |  |  | 62.3 | 58.9 | 62.2 | 57.5 | 60.8 | top |  |
| 23 | Bleak Eye Shoulderplates (280075) | 62.1 |  |  |  | 62.1 | 57.4 | 61.9 | 55.3 | 60.8 | top |  |
| 35 | Imperial Plate Shoulders (12428) | 47.6 |  |  | 8.8 | 56.4 | 55.5 | 56.5 | 54.8 | 54.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 38 | Shadowcraft Spaulders (16708) | 47.5 |  |  | 5.7 | 53.2 | 50.8 | 52.5 | 45.6 | 55.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Beaststalker's Mantle (16679) | 48.4 |  |  | 5.7 | 54.1 | 50.6 | 53.9 | 50.1 | 54.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Sentinel's Pauldrons (250577) | 52.4 |  |  |  | 52.4 | 49.9 | 52.4 | 50.1 | 52.8 | guide |  |
| 66 | Stormshroud Shoulders (15058) | 42.2 |  |  | 2.9 | 45.1 | 40.6 | 45.2 | 43.6 | 47.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 72 | Blessed Plate Pauldrons (250586) | 36.5 |  |  | 7.8 | 44.4 | 43.7 | 44.5 | 42.5 | 41.9 | set partner |  |
| 82 | Defias Enforcer's Shoulderpads (276741) | 41.8 |  |  |  | 41.8 | 40.4 | 42.0 | 42.1 | 42.4 | unvalued: set not in the sim |  |
| 95 | Pauldrons of Elements (16669) | 37.0 |  |  | 1.3 | 38.4 | 37.6 | 38.5 | 37.5 | 36.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Wildheart Spaulders (16718) | 17.6 |  |  | 6.3 | 23.9 | 23.9 | 24.1 | 23.9 | 23.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Mantle (16701) | 19.6 |  |  | 1.3 | 20.9 | 21.0 | 21.1 | 21.9 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Magister's Mantle (16689) | 10.8 |  |  | 1.3 | 12.2 | 12.2 | 12.2 | 12.3 | 12.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Devout Mantle (16695) | 8.3 |  |  | 1.3 | 9.7 | 9.7 | 9.8 | 9.7 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Twilight Cultist Mantle (20406) | 3.4 |  |  |  | 3.4 | 3.3 | 3.4 | 3.0 | 3.0 | unvalued: set not in the sim |  |

## back (27 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 28.1 |  |  |  | 28.1 | 50.1 | 28.3 | 29.2 | 27.9 | top, current |  |
| 2 | Stalwart Cloak (272415) | 24.9 |  |  |  | 24.9 | 47.7 | 25.3 | 26.2 | 24.6 | top, guide |  |
| 3 | Shifting Cloak (18511) | 42.0 |  |  |  | 42.0 | 33.6 | 41.2 | 34.9 | 44.6 | top, guide |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 39.2 |  |  |  | 39.2 | 36.5 | 39.0 | 37.1 | 40.2 | top, guide |  |
| 5 | Deathguard's Cloak (20068) | 38.4 |  |  |  | 38.4 | 36.0 | 38.2 | 37.3 | 39.1 | top |  |
| 6 | Fel Cape (279269) | 34.5 |  |  |  | 34.5 | 33.1 | 34.7 | 35.5 | 36.5 | top, guide |  |
| 7 | Predator's Shroud (287044) | 35.0 |  |  |  | 35.0 | 32.1 | 34.8 | 32.9 | 36.5 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 34.0 |  |  |  | 34.0 | 28.9 | 33.4 | 28.9 | 36.0 | top, guide |  |
| 9 | Cape of the Black Baron (13340) | 33.1 |  |  |  | 33.1 | 27.9 | 32.5 | 27.6 | 34.6 | top |  |
| 10 | Chromatic Cloak (18509) | 32.1 |  |  |  | 32.1 | 31.9 | 32.6 | 32.3 | 33.8 | top |  |
| 11 | Pale Moon Cloak (18734) | 26.4 |  |  |  | 26.4 | 33.0 | 26.6 | 27.6 | 26.7 | top |  |
| 12 | Phantasmal Cloak (18689) | 32.1 |  |  |  | 32.1 | 31.5 | 32.2 | 32.4 | 31.8 | top |  |
| 13 | Cloak of the Tidemistress (276737) | 20.8 |  |  |  | 20.8 | 32.2 | 21.0 | 21.8 | 20.6 | top, guide |  |
| 14 | The Emperor's New Cape (11930) | 30.2 |  |  |  | 30.2 | 27.9 | 30.0 | 28.7 | 31.7 | top |  |
| 15 | Cloak of Flames (3475) | 8.2 |  |  |  | 8.2 | 31.5 | 8.6 | 8.4 | 7.6 | top |  |
| 16 | Shroud of Domination (22337) | 30.7 |  |  |  | 30.7 | 29.9 | 30.8 | 31.1 | 30.8 | top |  |
| 17 | Horseman's Unyielding Shroud (284100) | 29.8 |  |  |  | 29.8 | 29.2 | 29.9 | 30.7 | 30.1 | top, unvalued: set not in the sim |  |
| 18 | Arcanoweave Cloak (272411) | 7.2 |  |  |  | 7.2 | 29.8 | 7.5 | 7.8 | 6.8 | top |  |
| 19 | Blackveil Cape (11626) | 28.2 |  |  |  | 28.2 | 23.5 | 27.7 | 23.1 | 29.7 | top |  |
| 20 | Master's Cloak of the Beast (10249, suffix 990420) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.5 | 28.8 | top |  |
| 21 | Adventurer's Cape of the Beast (10258, suffix 990420) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.5 | 28.8 | top |  |
| 22 | Masterwork Cape of the Beast (10267, suffix 990420) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.5 | 28.8 | top |  |
| 23 | Supreme Cape of the Beast (15437, suffix 990420) | 27.8 |  |  |  | 27.8 | 25.8 | 27.6 | 26.5 | 28.8 | top |  |
| 24 | Blisterbane Wrap (12552) | 25.9 |  |  |  | 25.9 | 21.2 | 25.3 | 20.7 | 27.6 | top |  |
| 25 | Armswake Cloak (13203) | 26.3 |  |  |  | 26.3 | 26.1 | 26.4 | 27.4 | 26.8 | top |  |
| 26 | Frostwolf Legionnaire's Cloak (19083) | 26.1 |  |  |  | 26.1 | 25.6 | 26.2 | 26.9 | 26.3 | top |  |
| 37 | Redoubt Cloak (18495) | 23.7 |  |  |  | 23.7 | 22.6 | 23.6 | 24.2 | 25.9 | guide |  |

## chest (37 of 2444 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Breastplate of Heroism (226862) | 112.2 |  |  | 6.3 | 118.5 | 135.7 | 118.6 | 112.6 | 116.1 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Breastplate of the Chromatic Flight (12895) | 121.2 |  |  |  | 121.2 | 114.9 | 121.0 | 112.9 | 120.5 | top, guide |  |
| 3 | Chestguard of Heroism (226872) | 114.4 |  |  | 6.3 | 120.8 | 114.0 | 120.5 | 113.8 | 120.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Onyxia Scale Breastplate (15141) | 103.4 |  |  |  | 103.4 | 96.9 | 103.4 | 95.5 | 103.3 | top |  |
| 5 | Savage Gladiator Chain (11726) | 100.2 |  |  |  | 100.2 | 92.5 | 100.0 | 94.2 | 102.5 | top, guide: set not in the sim |  |
| 6 | Breastplate of Valor (16730) | 94.6 |  |  | 6.5 | 101.0 | 96.7 | 101.0 | 95.3 | 98.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Burnished Pridescales (280073) | 75.4 |  |  |  | 75.4 | 96.8 | 76.0 | 73.4 | 71.2 | top, guide |  |
| 8 | Furbolg Rib Protector (280084) | 67.1 |  |  |  | 67.1 | 94.7 | 66.8 | 60.5 | 67.5 | top |  |
| 9 | Timbermaw Tunic (252484) | 88.3 |  |  |  | 88.3 | 79.3 | 87.8 | 80.7 | 90.8 | top |  |
| 10 | Silithid Queen's Husk (286590) | 88.2 |  |  |  | 88.2 | 85.7 | 88.7 | 85.8 | 86.0 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 88.2 |  |  |  | 88.2 | 85.3 | 88.5 | 83.9 | 85.8 | top, guide |  |
| 12 | Kromcrush's Chestplate (18503) | 88.2 |  |  |  | 88.2 | 85.0 | 88.5 | 83.5 | 85.7 | top |  |
| 13 | Dawn Armor (252483) | 79.0 |  |  |  | 79.0 | 88.3 | 77.9 | 65.5 | 83.5 | top, guide |  |
| 14 | Ogre Forged Hauberk (18530) | 86.2 |  |  |  | 86.2 | 77.8 | 85.8 | 77.8 | 88.2 | top |  |
| 15 | Breastplate of Bloodthirst (12757) | 84.2 |  |  |  | 84.2 | 77.5 | 84.5 | 82.8 | 87.6 | top |  |
| 16 | Enchanted Thorium Breastplate (12618) | 86.3 |  |  |  | 86.3 | 83.8 | 86.6 | 83.5 | 85.0 | top, guide |  |
| 17 | Hyperion Armor of the Beast (10384, suffix 990594) | 84.8 |  |  |  | 84.8 | 80.2 | 84.7 | 78.4 | 82.6 | top |  |
| 18 | Exalted Harness of the Beast (14975, suffix 990594) | 84.8 |  |  |  | 84.8 | 80.2 | 84.7 | 78.4 | 82.6 | top |  |
| 19 | Lightforge Breastplate (16726) | 82.8 |  |  | 1.3 | 84.2 | 82.3 | 84.6 | 81.6 | 81.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Carapace of Anub'shiah (11678) | 84.5 |  |  |  | 84.5 | 80.2 | 84.5 | 78.9 | 82.6 | top |  |
| 21 | Skul's Cold Embrace (13394) | 84.2 |  |  |  | 84.2 | 81.7 | 84.3 | 81.2 | 82.0 | top |  |
| 22 | Hydralick Armor (13067) | 83.5 |  |  |  | 83.5 | 81.0 | 83.7 | 78.5 | 81.0 | top |  |
| 23 | Beaststalker's Tunic (16674) | 76.3 |  |  | 5.7 | 82.0 | 74.8 | 81.5 | 73.8 | 82.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Imperial Plate Chest (12422) | 72.0 |  |  | 8.8 | 80.7 | 79.4 | 81.0 | 78.5 | 77.2 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 27 | Cutthroat Chestguard (276739) | 58.8 |  |  |  | 58.8 | 80.6 | 59.2 | 59.2 | 57.1 | top |  |
| 32 | Shadowcraft Tunic (16721) | 61.8 |  |  | 5.7 | 67.5 | 77.4 | 66.7 | 59.0 | 69.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Blessed Plate Chest (250594) | 66.7 |  |  | 7.8 | 74.5 | 73.0 | 74.8 | 71.4 | 70.6 | set partner |  |
| 49 | Defias Enforcer's Chest (287020) | 66.9 |  |  |  | 66.9 | 59.2 | 66.1 | 59.2 | 69.0 | unvalued: set not in the sim |  |
| 65 | Bloodmail Hauberk (14611) | 57.0 |  |  | 7.9 | 65.0 | 61.2 | 65.1 | 62.4 | 63.6 | set partner |  |
| 108 | Stormshroud Armor (15056) | 46.5 |  |  | 2.9 | 49.4 | 43.1 | 49.6 | 46.4 | 52.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 140 | Vest of Elements (16666) | 38.6 |  |  | 1.3 | 40.0 | 39.3 | 40.2 | 38.4 | 37.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Dragonscale Breastplate (8367) | 32.9 |  |  |  | 32.9 | 34.2 | 33.3 | 31.4 | 30.9 | unvalued: unmodelled use |  |
| 182 | Wildheart Vest (16706) | 24.4 |  |  | 6.3 | 30.7 | 30.7 | 30.9 | 30.8 | 30.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Dreadmist Robe (16700) | 27.8 |  |  | 1.3 | 29.1 | 28.7 | 29.1 | 29.8 | 29.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Robe (16690) | 19.6 |  |  | 1.3 | 20.9 | 20.9 | 21.0 | 21.6 | 20.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Magister's Robes (16688) | 15.9 |  |  | 1.3 | 17.2 | 17.2 | 17.3 | 17.5 | 17.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 263 | Twilight Cultist Robe (20407) | 4.5 |  |  |  | 4.5 | 4.4 | 4.5 | 4.0 | 3.9 | unvalued: set not in the sim |  |

## wrist (34 of 1519 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Berserker Bracers (19578) | 63.3 |  |  |  | 63.3 | 59.6 | 63.1 | 59.4 | 62.4 | top, current |  |
| 2 | Spike Crested Bracers (280061) | 39.1 |  |  |  | 39.1 | 58.9 | 39.5 | 38.9 | 37.4 | top, guide |  |
| 3 | Gargantuan Wristguards (280010) | 40.6 |  |  |  | 40.6 | 58.1 | 41.0 | 40.4 | 38.9 | top, guide |  |
| 4 | Bracers of Heroism (226863) | 51.5 |  |  | 6.3 | 57.9 | 55.6 | 57.9 | 55.5 | 57.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Wristguards of Heroism (226865) | 49.7 |  |  | 6.3 | 56.0 | 54.0 | 56.0 | 54.2 | 55.8 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 6 | Battleborn Armbraces (12936) | 34.4 |  |  |  | 34.4 | 55.2 | 34.8 | 33.0 | 33.6 | top, guide |  |
| 7 | Berserker Bracers (19580) | 54.7 |  |  |  | 54.7 | 51.5 | 54.6 | 51.3 | 54.0 | top |  |
| 8 | Forest Stalker's Bracers (19587) | 52.1 |  |  |  | 52.1 | 45.5 | 51.4 | 45.6 | 54.1 | top |  |
| 9 | Bracers of Valor (16735) | 43.6 |  |  | 6.5 | 50.1 | 48.4 | 50.1 | 48.4 | 49.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Blackmist Armguards (12966) | 26.8 |  |  |  | 26.8 | 49.4 | 27.1 | 28.4 | 26.8 | top |  |
| 11 | Vigorsteel Vambraces (13951) | 44.8 |  |  |  | 44.8 | 49.4 | 44.8 | 42.3 | 44.3 | top |  |
| 12 | Slashclaw Bracers (13211) | 28.9 |  |  |  | 28.9 | 49.2 | 28.9 | 26.8 | 28.7 | top, guide |  |
| 13 | Time-Forgotten Bindings (287041) | 25.6 |  |  |  | 25.6 | 48.3 | 25.9 | 26.6 | 24.9 | top |  |
| 14 | Vambraces of the Sadist (13400) | 47.2 |  |  |  | 47.2 | 45.2 | 47.5 | 46.0 | 47.1 | top, guide |  |
| 15 | Forest Stalker's Bracers (19589) | 45.4 |  |  |  | 45.4 | 39.5 | 44.7 | 39.5 | 47.2 | top |  |
| 16 | Black Steel Bindings (22205) | 46.9 |  |  |  | 46.9 | 44.0 | 46.8 | 43.6 | 46.2 | top, guide |  |
| 17 | Fel Hardened Bracers (18754) | 45.3 |  |  |  | 45.3 | 44.0 | 45.4 | 44.2 | 44.5 | top |  |
| 18 | Beaststalker's Bindings (16681) | 37.5 |  |  | 5.7 | 43.2 | 38.5 | 42.8 | 37.8 | 44.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Gordok Bracers of Power (18533) | 43.8 |  |  |  | 43.8 | 42.7 | 44.0 | 42.5 | 42.0 | top |  |
| 20 | Emberplate Armguards of the Bear (11767, suffix 1206) | 40.8 |  |  |  | 40.8 | 41.0 | 41.1 | 39.6 | 39.1 | top |  |
| 20 | Emberplate Armguards of the Tiger (11767, suffix 696) | 43.9 |  |  |  | 43.9 | 40.9 | 43.8 | 38.4 | 43.0 | top |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 43.6 |  |  |  | 43.6 | 40.0 | 43.4 | 38.9 | 43.3 | top |  |
| 22 | Lightforge Bracers (16722) | 41.8 |  |  | 1.3 | 43.1 | 41.0 | 43.1 | 40.6 | 42.3 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Officer's Wristguards (250581) | 42.8 |  |  |  | 42.8 | 40.2 | 42.7 | 39.9 | 42.2 | top |  |
| 24 | Blessed Plate Bracers (250590) | 33.3 |  |  | 7.8 | 41.1 | 40.4 | 41.3 | 40.1 | 39.6 | top |  |
| 25 | Imperial Plate Bracers (12425) | 31.9 |  |  | 8.8 | 40.7 | 40.1 | 40.8 | 39.9 | 39.4 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 26 | Bracers of the Eclipse (18375) | 39.6 |  |  |  | 39.6 | 35.9 | 39.2 | 36.4 | 40.6 | top |  |
| 27 | Wristguards of Renown (22204) | 38.9 |  |  |  | 38.9 | 35.4 | 38.5 | 35.9 | 40.0 | top |  |
| 30 | Shadowcraft Bracers (16710) | 32.0 |  |  | 5.7 | 37.7 | 33.0 | 37.1 | 32.6 | 39.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Bindings of Elements (16671) | 17.4 |  |  | 1.3 | 18.7 | 25.4 | 18.9 | 18.6 | 17.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Wildheart Bracers (16714) | 10.2 |  |  | 6.3 | 16.6 | 16.2 | 16.6 | 16.1 | 16.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Bracers (16703) | 13.1 |  |  | 1.3 | 14.4 | 14.5 | 14.4 | 15.2 | 14.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Devout Bracers (16697) | 9.8 |  |  | 1.3 | 11.2 | 11.2 | 11.2 | 11.6 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Magister's Bindings (16683) | 9.3 |  |  | 1.3 | 10.7 | 10.3 | 10.7 | 10.6 | 10.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 1883 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gauntlets (272095) | 88.9 |  |  |  | 88.9 | 83.8 | 88.8 | 83.4 | 87.5 | top, current | yes |
| 2 | Gauntlets of Heroism (226861) | 73.2 |  |  | 6.3 | 79.5 | 76.9 | 79.9 | 78.1 | 78.9 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 3 | Voone's Vice Grips (13963) | 45.3 |  |  |  | 45.3 | 76.5 | 45.4 | 43.2 | 45.2 | top, guide |  |
| 4 | Raider Gauntlets (272096) | 75.8 |  |  |  | 75.8 | 71.2 | 75.6 | 70.8 | 74.7 | top |  |
| 5 | Raider Gloves (272099) | 72.5 |  |  |  | 72.5 | 63.5 | 71.5 | 63.7 | 75.7 | top |  |
| 6 | Heavy Thorium Gauntlets (279264) | 75.0 |  |  |  | 75.0 | 71.3 | 75.0 | 72.1 | 75.3 | top, guide |  |
| 7 | Handguards of Heroism (226870) | 68.0 |  |  | 6.3 | 74.3 | 69.7 | 74.5 | 71.5 | 74.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 8 | Edgemaster's Handguards (14551) | 59.8 |  | 9.7 |  | 69.4 | 60.5 | 69.7 | 67.2 | 72.3 | top, guide |  |
| 9 | Stronghold Gauntlets (12639) | 67.3 |  |  |  | 67.3 | 62.2 | 67.5 | 64.9 | 67.2 | top, guide |  |
| 10 | Reiver Claws (13162) | 66.5 |  |  |  | 66.5 | 64.2 | 66.8 | 65.0 | 65.8 | top, guide |  |
| 11 | Gauntlets of Valor (16737) | 59.8 |  |  | 6.5 | 66.2 | 63.4 | 66.2 | 63.1 | 65.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Raider Gloves (272100) | 61.9 |  |  |  | 61.9 | 54.1 | 61.0 | 54.2 | 64.5 | top |  |
| 13 | Mourning Handguards (279257) | 62.8 |  |  |  | 62.8 | 56.1 | 62.1 | 55.4 | 64.2 | top |  |
| 14 | Officer's Gloves (250551) | 63.4 |  |  |  | 63.4 | 59.5 | 63.2 | 58.9 | 62.4 | top |  |
| 15 | Octofinger Gauntlets (280086) | 48.5 |  |  |  | 48.5 | 63.4 | 48.8 | 46.5 | 46.9 | top, guide |  |
| 16 | Boneclenched Gauntlets (14525) | 63.1 |  |  |  | 63.1 | 60.8 | 63.2 | 61.2 | 62.6 | top |  |
| 17 | Timbermaw Brawlers (19049) | 59.1 |  |  |  | 59.1 | 53.6 | 58.6 | 54.4 | 60.5 | top |  |
| 18 | Death Grips (18722) | 50.5 |  |  |  | 50.5 | 60.2 | 50.8 | 48.1 | 47.4 | top |  |
| 19 | Gordok's Handguards (18366) | 59.7 |  |  |  | 59.7 | 57.4 | 60.0 | 57.9 | 58.9 | top |  |
| 20 | Bloodmail Gauntlets (14615) | 51.1 |  |  | 7.9 | 59.0 | 56.9 | 59.2 | 58.3 | 59.5 | top |  |
| 21 | Clutchmother's Guards (286618) | 36.0 |  |  |  | 36.0 | 58.5 | 36.5 | 35.8 | 34.0 | top |  |
| 22 | Storm Gauntlets (12632) | 24.9 | 10.4 |  |  | 35.2 | 57.7 | 35.6 | 35.2 | 33.8 | top |  |
| 23 | Sentinel's Gloves (250552) | 56.6 |  |  |  | 56.6 | 54.0 | 56.6 | 54.7 | 57.5 | top |  |
| 24 | Gloves of the Dawn (19057) | 57.0 |  |  |  | 57.0 | 55.6 | 57.2 | 55.1 | 54.5 | top |  |
| 25 | Fists of Phalanx (11745) | 56.0 |  |  |  | 56.0 | 54.6 | 56.2 | 54.4 | 53.7 | top |  |
| 26 | Stonegrip Gauntlets (13072) | 55.5 |  |  |  | 55.5 | 53.0 | 55.6 | 53.4 | 55.9 | top |  |
| 28 | Gauntlets of Deftness (22410) | 54.8 |  |  |  | 54.8 | 48.4 | 54.1 | 46.8 | 55.5 | top |  |
| 31 | Imperial Plate Gauntlets (250589) | 46.3 |  |  | 8.8 | 55.0 | 54.2 | 55.2 | 53.9 | 53.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Shadowcraft Gloves (16712) | 46.1 |  |  | 5.7 | 51.9 | 47.0 | 51.4 | 47.2 | 53.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Lightforge Gauntlets (16724) | 48.2 |  |  | 1.3 | 49.5 | 48.5 | 49.7 | 47.8 | 47.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Beaststalker's Gloves (16676) | 42.4 |  |  | 5.7 | 48.0 | 43.5 | 47.6 | 42.6 | 48.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Stormshroud Gloves (21278) | 24.0 |  |  | 2.9 | 26.9 | 47.9 | 27.2 | 26.8 | 27.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 67 | Blessed Plate Gauntlet (250588) | 39.1 |  |  | 7.8 | 47.0 | 46.5 | 47.1 | 46.0 | 45.1 | set partner |  |
| 78 | Savage Gladiator Grips (11730) | 45.1 |  |  |  | 45.1 | 42.0 | 44.9 | 41.9 | 45.3 | unvalued: set not in the sim |  |
| 85 | Dreadmist Wraps (16705) | 19.6 |  |  | 1.3 | 20.9 | 43.8 | 21.2 | 22.6 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Gauntlets of Elements (16672) | 20.1 |  |  | 1.3 | 21.4 | 41.6 | 21.8 | 21.1 | 19.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Gloves of Holy Might (867) | 24.8 |  |  |  | 24.8 | 22.9 | 24.9 | 24.0 | 25.7 | guide |  |
| 185 | Magister's Gloves (16684) | 12.2 |  |  | 1.3 | 13.5 | 13.5 | 13.6 | 13.9 | 13.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Devout Gloves (16692) | 11.9 |  |  | 1.3 | 13.3 | 13.3 | 13.3 | 13.7 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Wildheart Gloves (16717) | 6.5 |  |  | 6.3 | 12.9 | 12.8 | 12.9 | 12.2 | 12.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1758 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Valiant's Waistguard (272403) | 83.0 |  |  |  | 83.0 | 74.5 | 82.2 | 73.0 | 83.5 | top, guide |  |
| 2 | Brigam Girdle (13142) | 59.5 |  |  |  | 59.5 | 81.3 | 60.0 | 59.5 | 57.5 | top, current |  |
| 3 | Waistguard of Heroism (226866) | 68.2 |  |  | 6.3 | 74.6 | 70.9 | 74.5 | 71.3 | 75.0 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Belt of Heroism (226864) | 67.9 |  |  | 6.3 | 74.2 | 70.1 | 74.0 | 69.5 | 73.3 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Girdle (20204) | 66.5 |  |  | 6.3 | 72.8 | 70.2 | 73.2 | 71.1 | 72.2 | top |  |
| 6 | Belt of Valor (16736) | 62.8 |  |  | 6.5 | 69.2 | 65.0 | 69.0 | 65.0 | 69.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Handcrafted Mastersmith Girdle (13502) | 67.2 |  |  |  | 67.2 | 63.0 | 67.0 | 61.1 | 65.0 | top, guide |  |
| 8 | Officer's Waistguard (250571) | 62.4 |  |  |  | 62.4 | 58.4 | 62.2 | 58.0 | 61.9 | top, guide |  |
| 9 | Bloodmail Belt (14614) | 53.6 |  |  | 7.9 | 61.5 | 57.0 | 61.1 | 57.0 | 62.0 | top |  |
| 10 | Defiler's Chain Girdle (20150) | 54.5 |  |  | 6.3 | 60.9 | 58.4 | 61.1 | 60.1 | 61.3 | top |  |
| 11 | Omokk's Girth Restrainer (13959) | 61.0 |  |  |  | 61.0 | 58.5 | 61.3 | 59.3 | 60.4 | top, guide |  |
| 12 | Defiler's Lamellar Girdle (20177) | 59.9 |  |  |  | 59.9 | 57.4 | 60.2 | 57.9 | 59.0 | top |  |
| 13 | Might of the Timbermaw (19044) | 58.2 |  |  |  | 58.2 | 52.8 | 57.8 | 53.6 | 59.8 | top |  |
| 14 | Frostwolf Plate Belt (19087) | 59.4 |  |  |  | 59.4 | 56.0 | 59.3 | 55.3 | 58.0 | top |  |
| 15 | Marksman's Girdle (22232) | 43.4 |  |  |  | 43.4 | 59.2 | 42.8 | 35.4 | 44.2 | top |  |
| 16 | Cliff Walker's Cinch (260184) | 59.0 |  |  |  | 59.0 | 55.4 | 58.8 | 54.8 | 58.0 | top |  |
| 17 | Sentinel's Waistguard (250572) | 56.2 |  |  |  | 56.2 | 53.5 | 56.2 | 54.5 | 57.1 | top, guide |  |
| 18 | Blackmaw Chain Belt (280067) | 55.1 |  |  |  | 55.1 | 46.7 | 54.5 | 47.4 | 56.9 | top |  |
| 19 | Warpwood Binding (18393) | 53.8 |  |  |  | 53.8 | 48.0 | 53.5 | 48.5 | 55.9 | top |  |
| 20 | Defiler's Leather Girdle (20190) | 48.5 |  |  | 6.3 | 54.8 | 52.4 | 55.0 | 54.2 | 55.5 | top |  |
| 21 | Lightforge Belt (16723) | 43.1 |  |  | 1.3 | 44.4 | 55.0 | 44.7 | 43.4 | 42.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Goregasher Support (275623) | 54.0 |  |  |  | 54.0 | 53.2 | 54.2 | 53.3 | 52.2 | top |  |
| 23 | Rainbow Girdle (13384) | 54.1 |  |  |  | 54.1 | 50.8 | 54.0 | 50.0 | 53.0 | top |  |
| 24 | Girdle of the Dawn (19051) | 53.6 |  |  |  | 53.6 | 52.4 | 53.9 | 52.2 | 51.5 | top |  |
| 25 | Defiler's Plate Girdle (20205) | 53.0 |  |  |  | 53.0 | 50.8 | 53.2 | 51.5 | 52.6 | top |  |
| 28 | Shadowcraft Belt (16713) | 45.5 |  |  | 5.7 | 51.1 | 46.4 | 50.7 | 46.6 | 52.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Imperial Plate Belt (12424) | 42.0 |  |  | 8.8 | 50.8 | 50.0 | 51.0 | 50.0 | 49.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Blessed Plate Belt (250592) | 41.9 |  |  | 7.8 | 49.8 | 48.7 | 50.0 | 48.1 | 47.7 | set partner |  |
| 40 | Girdle of Extracted Answers (276742) | 47.9 |  |  |  | 47.9 | 47.2 | 48.1 | 47.2 | 46.3 | guide |  |
| 52 | Beaststalker's Belt (16680) | 40.5 |  |  | 5.7 | 46.2 | 42.5 | 45.9 | 42.0 | 46.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Defiler's Mail Girdle (20195) | 37.4 |  |  | 6.3 | 43.8 | 42.2 | 44.0 | 43.1 | 44.3 | set partner |  |
| 111 | Defiler's Lizardhide Girdle (20171) | 31.4 |  |  | 2.9 | 34.2 | 32.6 | 34.5 | 33.6 | 35.0 | set partner |  |
| 130 | Cord of Elements (16673) | 29.0 |  |  | 1.3 | 30.3 | 29.4 | 30.4 | 29.2 | 29.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Belt (16716) | 15.3 |  |  | 6.3 | 21.6 | 21.6 | 21.8 | 21.9 | 21.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Dreadmist Belt (16702) | 14.7 |  |  | 1.3 | 15.9 | 15.8 | 16.0 | 16.4 | 16.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Belt (16685) | 10.2 |  |  | 1.3 | 11.6 | 11.3 | 11.6 | 11.6 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Belt (16696) | 7.3 |  |  | 1.3 | 8.7 | 8.6 | 8.7 | 8.7 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 2102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Plate Legguards (22651) | 116.1 |  |  |  | 116.1 | 135.5 | 116.8 | 115.0 | 114.0 | top, current |  |
| 2 | Titanic Leggings (22385) | 90.1 |  |  |  | 90.1 | 131.8 | 90.8 | 87.5 | 86.9 | top, guide |  |
| 3 | Handcrafted Mastersmith Leggings (13498) | 121.5 |  |  |  | 121.5 | 111.2 | 122.0 | 118.2 | 122.5 | top, guide |  |
| 4 | Legguards of Heroism (226868) | 113.1 |  |  | 6.3 | 119.5 | 115.8 | 119.8 | 116.2 | 118.2 | top, guide: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 5 | Legplates of Valor (16732) | 113.3 |  |  | 6.5 | 119.8 | 113.8 | 119.8 | 112.9 | 118.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Azerothium Legplates (279265) | 118.4 |  |  |  | 118.4 | 111.2 | 118.1 | 110.3 | 117.1 | top, guide |  |
| 7 | Outrider's Chain Leggings (22673) | 102.4 |  |  |  | 102.4 | 112.3 | 101.5 | 89.8 | 106.1 | top |  |
| 8 | Cloudkeeper Legplates (14554) | 107.5 |  |  |  | 107.5 | 99.8 | 107.0 | 98.2 | 106.2 | top |  |
| 9 | Legplates of Heroism (226859) | 98.5 |  |  | 6.3 | 104.8 | 99.2 | 104.7 | 98.0 | 102.5 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 10 | Outrider's Leather Pants (22740) | 95.0 |  |  |  | 95.0 | 84.8 | 94.1 | 86.0 | 99.5 | top |  |
| 11 | Legplates of Reinforced Crystal (280024) | 92.2 |  |  |  | 92.2 | 89.5 | 92.7 | 90.3 | 90.6 | top, guide |  |
| 12 | Legguards of the Chromatic Defier (12903) | 90.6 |  |  |  | 90.6 | 80.8 | 89.6 | 78.7 | 92.4 | top |  |
| 13 | Legplates of Vigilance (22328) | 71.0 |  |  |  | 71.0 | 90.5 | 71.2 | 68.5 | 71.3 | top, guide |  |
| 14 | Direwing Legguards (13075) | 88.2 |  |  |  | 88.2 | 82.3 | 87.9 | 80.6 | 86.5 | top |  |
| 15 | Eldritch Reinforced Legplates (18380) | 86.2 |  |  |  | 86.2 | 83.5 | 86.6 | 84.0 | 84.5 | top |  |
| 16 | Enchanted Thorium Leggings (12619) | 84.8 |  |  |  | 84.8 | 82.0 | 85.0 | 82.2 | 83.6 | top |  |
| 17 | Lightforge Legplates (16728) | 82.7 |  |  | 1.3 | 84.0 | 79.7 | 83.9 | 78.4 | 81.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Warmaster Legguards (12935) | 83.7 |  |  |  | 83.7 | 75.2 | 83.8 | 77.7 | 81.5 | top |  |
| 19 | Reinforced Muck Protectors (279902) | 83.0 |  |  |  | 83.0 | 80.3 | 83.2 | 80.5 | 82.0 | top |  |
| 20 | Warbear Woolies (15065) | 77.8 |  |  |  | 77.8 | 70.8 | 77.2 | 71.8 | 79.7 | top |  |
| 21 | Outrider's Lizardhide Pants (22741) | 78.7 |  |  |  | 78.7 | 74.4 | 78.5 | 75.5 | 79.1 | top |  |
| 22 | Hyperion Legplates of the Tiger (10389, suffix 723) | 78.8 |  |  |  | 78.8 | 71.3 | 78.3 | 68.6 | 77.1 | top |  |
| 23 | Imperial Plate Leggings (12429) | 69.3 |  |  | 8.8 | 78.0 | 76.8 | 78.3 | 76.3 | 75.2 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 25 | Bloodmail Legguards (14612) | 69.0 |  |  | 7.9 | 76.8 | 72.2 | 76.5 | 72.0 | 76.8 | set partner |  |
| 27 | Savage Gladiator Leggings (11728) | 75.7 |  |  |  | 75.7 | 69.3 | 75.2 | 69.2 | 76.6 | unvalued: set not in the sim |  |
| 31 | Plaguehound Leggings (18736) | 62.1 |  |  |  | 62.1 | 75.3 | 61.2 | 52.3 | 65.0 | top |  |
| 34 | Beaststalker's Pants (16678) | 67.1 |  |  | 5.7 | 72.8 | 64.1 | 72.0 | 62.2 | 73.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Blademaster Leggings (12963) | 53.8 |  |  |  | 53.8 | 68.0 | 54.0 | 50.0 | 55.1 | guide |  |
| 45 | Blessed Plate Leggings (250591) | 59.1 |  |  | 7.8 | 67.0 | 66.3 | 67.3 | 65.6 | 64.3 | set partner |  |
| 49 | Shadowcraft Pants (16709) | 57.6 |  |  | 5.7 | 63.3 | 55.5 | 62.4 | 54.9 | 65.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Defias Enforcer's Legguards (276746) | 43.8 |  |  |  | 43.8 | 61.5 | 43.5 | 36.1 | 44.8 | unvalued: set not in the sim |  |
| 94 | Stormshroud Pants (15057) | 45.0 |  |  | 2.9 | 48.0 | 41.8 | 48.1 | 45.0 | 50.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 121 | Wildheart Kilt (16719) | 38.2 |  |  | 6.3 | 44.5 | 43.9 | 44.6 | 44.9 | 44.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Leggings (16687) | 20.4 |  |  | 1.3 | 21.7 | 42.1 | 22.0 | 23.1 | 21.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Kilt of Elements (16668) | 28.2 |  |  | 1.3 | 29.6 | 28.9 | 29.6 | 27.6 | 27.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Dreadmist Leggings (16699) | 21.4 |  |  | 1.3 | 22.8 | 22.9 | 22.9 | 23.7 | 23.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Devout Skirt (16694) | 17.9 |  |  | 1.3 | 19.2 | 19.2 | 19.3 | 19.9 | 19.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 1754 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Battleboots of Heroism (226857) | 74.5 |  |  | 6.3 | 80.8 | 102.2 | 81.3 | 80.3 | 78.2 | top, unvalued: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 2 | Furbolg Berserker's Boots (287033) | 93.2 |  |  |  | 93.2 | 83.2 | 93.5 | 89.5 | 94.5 | top, guide |  |
| 3 | Sabatons of Heroism (226871) | 73.0 |  |  | 6.3 | 79.2 | 93.8 | 79.7 | 78.8 | 77.7 | top, current: Battlegear of Heroism: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Greaves (20208) | 71.5 |  |  | 6.3 | 78.0 | 73.1 | 77.7 | 71.8 | 76.5 | top |  |
| 5 | Bloodmail Boots (14616) | 49.1 |  |  | 7.9 | 57.0 | 76.7 | 57.1 | 54.4 | 56.5 | top |  |
| 6 | Boots of Valor (16734) | 64.5 |  |  | 6.5 | 71.0 | 68.3 | 71.0 | 68.0 | 69.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Ribsteel Footguards (13259) | 70.8 |  |  |  | 70.8 | 66.9 | 70.7 | 66.1 | 69.6 | top, guide |  |
| 8 | Depleted Thorium Sabatons (279263) | 70.0 |  |  |  | 70.0 | 69.0 | 70.4 | 68.7 | 67.3 | top |  |
| 9 | Drudge Boots (21532) | 68.3 |  |  |  | 68.3 | 62.9 | 67.8 | 63.3 | 70.3 | top |  |
| 10 | Sapphiron's Scale Boots (13070) | 67.5 |  |  |  | 67.5 | 63.8 | 67.4 | 62.9 | 66.2 | top, guide |  |
| 11 | Defiler's Lamellar Greaves (20181) | 67.3 |  |  |  | 67.3 | 62.5 | 67.1 | 60.9 | 65.8 | top |  |
| 12 | Grimy Metal Boots (18521) | 66.8 |  |  |  | 66.8 | 62.4 | 67.0 | 62.1 | 63.5 | top, guide |  |
| 13 | Battlechaser's Greaves (12555) | 65.5 |  |  |  | 65.5 | 60.4 | 65.2 | 59.0 | 64.5 | top |  |
| 14 | Master Cannoneer Boots (13381) | 61.5 |  |  |  | 61.5 | 61.0 | 62.1 | 59.4 | 61.1 | top |  |
| 15 | Officer's Sabatons (250561) | 61.9 |  |  |  | 61.9 | 58.1 | 61.8 | 57.4 | 60.8 | top |  |
| 16 | Windreaver Greaves (13967) | 44.6 |  |  |  | 44.6 | 60.7 | 44.1 | 36.7 | 45.0 | top, guide |  |
| 17 | Lavawalker Greaves (13527) | 48.1 |  |  |  | 48.1 | 60.4 | 48.9 | 45.0 | 44.5 | top |  |
| 18 | Exalted Sabatons of the Beast (14978, suffix 990353) | 60.1 |  |  |  | 60.1 | 56.6 | 60.0 | 55.6 | 58.8 | top |  |
| 19 | Defiler's Plate Greaves (20211) | 59.2 |  |  |  | 59.2 | 55.2 | 59.0 | 54.1 | 58.0 | top |  |
| 20 | Defiler's Chain Greaves (20154) | 52.2 |  |  | 6.3 | 58.5 | 53.8 | 58.1 | 53.1 | 59.2 | top |  |
| 21 | Defiler's Mail Greaves (20199) | 52.2 |  |  | 6.3 | 58.5 | 53.8 | 58.1 | 53.1 | 59.2 | top |  |
| 22 | Imperial Plate Boots (12426) | 50.2 |  |  | 8.8 | 58.9 | 58.0 | 59.1 | 57.5 | 56.6 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 23 | Defiler's Leather Boots (20186) | 51.8 |  |  | 6.3 | 58.1 | 54.0 | 57.9 | 54.2 | 59.0 | top |  |
| 24 | Beaststalker's Boots (16675) | 52.1 |  |  | 5.7 | 57.9 | 51.1 | 57.1 | 49.8 | 59.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Savage Gladiator Greaves (11731) | 58.1 |  |  |  | 58.1 | 52.9 | 57.7 | 52.5 | 58.9 | top, unvalued: set not in the sim |  |
| 26 | Lightforge Boots (16725) | 56.4 |  |  | 1.3 | 57.7 | 57.0 | 58.0 | 56.5 | 55.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Clutchlord's Stompers (275627) | 56.8 |  |  |  | 56.8 | 55.6 | 57.0 | 55.0 | 54.2 | top |  |
| 37 | Shadowcraft Boots (16711) | 45.7 |  |  | 5.7 | 51.4 | 51.6 | 50.7 | 44.4 | 53.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Blessed Plate Boots (250587) | 43.0 |  |  | 7.8 | 50.9 | 49.9 | 51.0 | 49.2 | 48.6 | set partner |  |
| 54 | Defiler's Lizardhide Boots (20167) | 46.4 |  |  | 2.9 | 49.2 | 46.3 | 49.0 | 46.7 | 49.6 | set partner |  |
| 117 | Defias Enforcer's Prowlers (287021) | 37.0 |  |  |  | 37.0 | 36.5 | 37.1 | 37.8 | 37.0 | unvalued: set not in the sim |  |
| 142 | Boots of Elements (16670) | 27.8 |  |  | 1.3 | 29.1 | 25.9 | 28.8 | 24.3 | 28.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Dreadmist Sandals (16704) | 22.2 |  |  | 1.3 | 23.5 | 23.6 | 23.6 | 24.8 | 23.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Boots (16715) | 17.6 |  |  | 6.3 | 24.0 | 24.0 | 24.1 | 24.1 | 23.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Sandals (16691) | 13.2 |  |  | 1.3 | 14.6 | 14.7 | 14.7 | 15.1 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Stormcloth Boots (10039) | 13.9 |  |  |  | 13.9 | 14.1 | 14.1 | 14.7 | 14.2 | unvalued: set not in the sim |  |
| 196 | Magister's Boots (16682) | 11.7 |  |  | 1.3 | 13.0 | 13.0 | 13.1 | 13.3 | 12.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (29 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 35.1 |  |  |  | 35.1 | 56.1 | 35.5 | 36.8 | 37.1 | top, guide |  |
| 2 | Cutthroat's Signet (272408) | 30.4 |  |  |  | 30.4 | 48.8 | 30.1 | 27.1 | 32.4 | top, guide |  |
| 3 | Myrmidon's Signet (2246) | 40.1 |  |  |  | 40.1 | 37.6 | 40.0 | 39.4 | 41.9 | top, current |  |
| 4 | Blackstone Ring (17713) | 19.2 |  |  |  | 19.2 | 41.5 | 19.4 | 20.6 | 19.4 | top, guide |  |
| 5 | Venomvessel Ring (280015) | 14.8 |  |  |  | 14.8 | 39.9 | 15.0 | 16.6 | 15.2 | top, guide |  |
| 6 | Legionnaire's Band (19510) | 37.3 |  |  |  | 37.3 | 33.4 | 36.9 | 34.2 | 39.1 | top, current |  |
| 7 | Tarnished Elven Ring (18500) | 16.6 |  |  |  | 16.6 | 36.0 | 16.3 | 13.8 | 17.6 | top |  |
| 8 | Rune Band of Wizardry (22339) | 11.6 |  |  |  | 11.6 | 34.3 | 11.8 | 13.1 | 11.8 | top, guide |  |
| 9 | Magma Forged Band (22255) | 31.9 |  |  |  | 31.9 | 27.8 | 31.4 | 28.3 | 33.6 | top |  |
| 10 | Painweaver Band (13098) | 30.2 |  |  |  | 30.2 | 28.6 | 30.4 | 30.9 | 32.3 | top, guide |  |
| 11 | Innervating Band (18701) | 29.9 |  |  |  | 29.9 | 25.4 | 29.4 | 25.6 | 32.2 | top |  |
| 12 | Legionnaire's Band (19511) | 30.1 |  |  |  | 30.1 | 26.9 | 29.8 | 27.6 | 31.6 | top |  |
| 13 | Queen Guard's Royal Seal (284282) | 29.9 |  |  |  | 29.9 | 26.9 | 29.6 | 27.8 | 31.2 | top |  |
| 14 | Band of the Ogre King (18522) | 29.9 |  |  |  | 29.9 | 29.4 | 29.9 | 31.1 | 30.6 | top, guide |  |
| 15 | Band of Flesh (13373) | 30.2 |  |  |  | 30.2 | 29.1 | 30.1 | 30.4 | 31.1 | top, guide |  |
| 16 | Ezra's Seal of Authenticity (276396) | 29.1 |  |  |  | 29.1 | 26.7 | 29.0 | 29.1 | 30.8 | top, guide |  |
| 17 | Naglering (11669) | 17.8 | 10.8 |  |  | 28.5 | 27.6 | 28.5 | 28.6 | 29.9 | top |  |
| 18 | Sawyer Family Seal (276333) | 28.8 |  |  |  | 28.8 | 28.1 | 28.9 | 29.1 | 29.5 | top |  |
| 19 | Ring of Awareness (272409) | 26.6 |  |  |  | 26.6 | 24.6 | 26.4 | 26.7 | 29.4 | top |  |
| 20 | Opal Ring of the Beast (11980, suffix 990309) | 27.9 |  |  |  | 27.9 | 25.6 | 27.7 | 26.6 | 29.4 | top |  |
| 21 | Prismatic Band of the Beast (12017, suffix 990309) | 27.9 |  |  |  | 27.9 | 25.6 | 27.7 | 26.6 | 29.4 | top |  |
| 22 | Drakeclaw Band of the Tiger (10795, suffix 694) | 27.1 |  |  |  | 27.1 | 22.7 | 26.6 | 23.2 | 29.4 | top |  |
| 23 | Don Mauricio's Band of Domination (22433) | 26.4 |  |  |  | 26.4 | 24.9 | 26.6 | 27.2 | 28.6 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 26.0 |  |  |  | 26.0 | 24.5 | 25.9 | 26.5 | 28.4 | top |  |
| 25 | Signet of the Soulless Rider (284102) | 17.6 |  |  |  | 17.6 | 28.2 | 17.8 | 18.1 | 17.6 | top, unvalued: set not in the sim |  |
| 26 | Ouroboros Ring (260216) | 27.6 |  |  |  | 27.6 | 27.3 | 27.7 | 28.1 | 27.5 | top |  |
| 28 | Insurgent's Band (272064) | 25.4 |  |  |  | 25.4 | 25.1 | 25.4 | 26.9 | 26.1 | top |  |
| 33 | Channeler's Ring (272406) | 3.8 |  |  |  | 3.8 | 26.4 | 4.0 | 4.7 | 3.7 | top |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 108.7 |  |  | 108.7 | 108.7 | 108.7 | 108.7 | 108.7 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 52.8 | 19.9 |  |  | 72.7 | 63.2 | 72.8 | 71.8 | 77.6 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18466) | 41.5 |  |  |  | 41.5 | 40.0 | 41.6 | 40.2 | 41.9 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 4.5 | 21.2 |  |  | 25.8 | 27.0 | 26.0 | 25.4 | 25.6 | top, guide |  |
| 5 | Smolderweb's Eye (13213) | 2.9 |  |  |  | 2.9 | 25.6 | 3.1 | 3.7 | 2.8 | top, guide |  |
| 6 | Rune of the Guard Captain (19120) | 9.1 |  |  |  | 9.1 | 24.6 | 9.2 | 9.6 | 8.9 | top, guide |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 20.3 |  |  | 20.3 | 20.3 | 20.3 | 20.3 | 20.3 | top |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 18.9 |  |  | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | top, guide |  |
| 9 | Behemoth Bones (280065) | 17.1 |  |  |  | 17.1 | 16.2 | 17.1 | 17.0 | 17.0 | top, guide |  |
| 10 | Hand of Justice (11815) | 6.0 | 10.8 |  |  | 16.8 | 16.5 | 16.8 | 16.8 | 16.8 | top, guide |  |
| 11 | Blackhand's Breadth (13965) | 14.8 |  |  |  | 14.8 | 13.2 | 14.8 | 14.6 | 16.4 | top, guide |  |
| 12 | Frostwolf Insignia Rank 6 (17909) | 15.1 |  |  |  | 15.1 | 9.0 | 14.9 | 11.8 | 16.2 | top, unvalued: unmodelled use |  |
| 13 | Counterattack Lodestone (18537) | 15.1 |  |  |  | 15.1 | 14.3 | 15.1 | 15.0 | 15.0 | top, guide |  |
| 14 | Scalding Flamehoof (280074) | 14.3 |  |  |  | 14.3 | 12.9 | 14.2 | 13.3 | 15.0 | top, guide |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | top |  |
| 16 | Defiler's Talisman (20072) | 12.6 |  |  |  | 12.6 | 12.8 | 12.7 | 13.8 | 13.2 | top, unvalued: unmodelled use |  |
| 17 | Defender's Grip Stabilizer (272440) | 9.8 |  |  |  | 9.8 | 7.4 | 9.6 | 8.7 | 13.2 | top, guide |  |
| 18 | Shen'dralar Relic (277559) | 11.8 |  |  |  | 11.8 | 12.8 | 12.1 | 12.6 | 12.2 | top |  |
| 19 | Cannonball Runner (13382) | 1.4 |  |  |  | 1.4 | 12.8 | 1.6 | 1.9 | 1.4 | top, guide: unmodelled use |  |
| 20 | Lucky Shovelnose Tuft (280060) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | 12.8 | 12.8 | top |  |
| 21 | Relentless Raider's Seal (272060) | 11.9 |  |  |  | 11.9 | 12.5 | 12.0 | 12.8 | 12.3 | top |  |
| 22 | Vigilance Charm (18370) | 11.6 |  |  |  | 11.6 | 11.1 | 11.6 | 11.6 | 11.6 | top |  |
| 23 | Defiler's Talisman (21115) | 10.5 |  |  |  | 10.5 | 10.7 | 10.6 | 11.4 | 11.1 | top, unvalued: unmodelled use |  |
| 24 | Darkspear Voodoo Seal (272061) | 10.5 |  |  |  | 10.5 | 10.7 | 10.6 | 11.4 | 11.1 | top |  |
| 25 | Thaelemaches' Talisman (276337) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | 10.9 | 11.0 | top |  |
| 28 | Force of Will (11810) | 3.0 | 4.8 |  |  | 7.8 | 7.1 | 7.8 | 7.5 | 8.8 | guide |  |
| 29 | Smotts' Compass (4130) | 7.5 |  |  |  | 7.5 | 4.5 | 7.5 | 6.0 | 8.2 | guide |  |
| 30 | Mark of Tyranny (13966) | 7.5 |  |  |  | 7.5 | 4.5 | 7.5 | 6.0 | 8.2 | guide |  |
| 31 | Frostwolf Insignia Rank 3 (17906) | 7.5 |  |  |  | 7.5 | 4.5 | 7.5 | 6.0 | 8.2 | unvalued: unmodelled use |  |
| 32 | Frostwolf Insignia Rank 4 (17907) | 7.5 |  |  |  | 7.5 | 4.5 | 7.5 | 6.0 | 8.2 | unvalued: unmodelled use |  |
| 33 | Frostwolf Insignia Rank 5 (17908) | 7.5 |  |  |  | 7.5 | 4.5 | 7.5 | 6.0 | 8.2 | unvalued: unmodelled use |  |
| 34 | Arena Grand Master (19024) | 7.5 |  |  |  | 7.5 | 4.5 | 7.5 | 6.0 | 8.2 | guide: unmodelled use |  |
| 35 | The Lion Horn of Stormwind (14557) | 6.0 |  |  |  | 6.0 | 4.5 | 5.8 | 5.3 | 8.1 | guide |  |
| 37 | Hyper-Radiant Flame Reflector (18638) | 6.2 |  |  |  | 6.2 | 8.0 | 6.5 | 5.7 | 6.0 | unvalued: unmodelled use |  |
| 42 | Glimmering Mithril Insignia (10418) | 5.8 |  |  |  | 5.8 | 5.8 | 5.9 | 5.2 | 5.0 | unvalued: unmodelled use |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.2 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (44 of 736 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alcor's Sunrazor (14555) | 3.5 | 10.5 |  |  | 13.9 | 14.9 | 14.1 | 13.7 | 13.8 | top, current |  |
| 2 | Pip's Skinner (12709) | 10.1 |  | -11.4 |  | -1.4 | -1.9 | -1.4 | -1.4 | -1.4 | top |  |
| 3 | Scarlet Kris (5267) | 24.1 |  | -32.5 |  | -8.4 | -11.4 | -8.8 | -10.9 | -6.7 | top |  |
| 4 | Iceblade Hacker (13952) | 0.0 | 146.6 | -153.8 |  | -7.2 | -7.2 | -7.2 | -7.2 | -7.2 | top, guide |  |
| 5 | Flurry Axe (871) | 0.0 | 41.0 | -49.3 |  | -8.2 | -8.2 | -8.2 | -8.2 | -8.2 | top |  |
| 6 | Bonescraper (13368) | 15.1 |  | -23.9 |  | -8.8 | -9.6 | -8.8 | -8.8 | -8.8 | top |  |
| 7 | Dark Whisper Blade (20720) | 8.3 |  | -20.5 |  | -12.2 | -12.2 | -12.2 | -11.6 | -11.8 | top |  |
| 8 | Frightalon (14024) | 10.1 |  | -25.8 |  | -15.8 | -16.2 | -15.8 | -15.8 | -15.8 | top |  |
| 9 | King Mosh's Tooth (286613) | 21.6 |  | -45.6 |  | -24.1 | -27.9 | -24.6 | -27.9 | -22.8 | top |  |
| 10 | Julie's Dagger (6660) | 0.0 |  | -23.6 |  | -23.6 | -23.6 | -23.6 | -23.6 | -23.6 | top, unvalued: unmodelled chance on hit |  |
| 11 | Darrowspike (13984) | 0.0 | 7.7 | -33.2 |  | -25.6 | -25.6 | -25.6 | -25.6 | -25.6 | top |  |
| 12 | Lefty's Brass Knuckle (22317) | 25.6 |  | -52.8 |  | -27.2 | -31.4 | -27.7 | -31.4 | -25.7 | top |  |
| 13 | Dire Nail of the Bear (10828, suffix 1199) | 16.6 |  | -46.2 |  | -29.6 | -29.9 | -29.6 | -28.9 | -29.2 | top |  |
| 13 | Dire Nail of the Tiger (10828, suffix 688) | 19.0 |  | -46.2 |  | -27.1 | -30.1 | -27.5 | -29.9 | -26.2 | top |  |
| 14 | Tunnelweb Pincer (280085) | 24.3 |  | -55.0 |  | -30.8 | -33.5 | -30.9 | -32.5 | -28.8 | top |  |
| 15 | Felstriker (12590) | 0.0 | 21.7 | -51.0 |  | -29.2 | -29.2 | -29.2 | -29.2 | -29.2 | top, guide |  |
| 16 | Blood Talon (12795) | 0.0 | 1.1 | -32.8 |  | -31.8 | -31.8 | -31.8 | -31.8 | -31.8 | top |  |
| 17 | Hookfang Shanker (11635) | 0.0 | 4.1 | -37.2 |  | -33.1 | -33.1 | -33.1 | -33.1 | -33.1 | top |  |
| 18 | Scout's Blade (19542) | 23.0 |  | -60.7 |  | -37.7 | -41.7 | -38.2 | -41.8 | -35.9 | top |  |
| 19 | Tooth of the Matriarch (280021) | 21.0 |  | -59.1 |  | -38.1 | -41.9 | -38.5 | -41.7 | -36.1 | top |  |
| 20 | Bone Slicing Hatchet (18737) | 23.0 |  | -63.1 |  | -40.1 | -44.1 | -40.6 | -44.1 | -38.2 | top |  |
| 21 | Shadowblade (2163) | 9.7 | 9.7 | -78.8 |  | -59.5 | -38.3 | -59.5 | -60.4 | -59.0 | top |  |
| 22 | Enchanted Azsharite Felbane Dagger (10697) | 9.1 |  | -48.3 |  | -39.3 | -39.8 | -39.3 | -39.3 | -39.3 | top, unvalued: unmodelled use |  |
| 24 | Hanzo Sword (8190) | 0.0 | 5.9 | -46.6 |  | -40.7 | -40.7 | -40.7 | -40.7 | -40.7 | top |  |
| 31 | Silent Fang (13953) | 0.0 |  | -46.5 |  | -46.5 | -46.5 | -46.5 | -46.5 | -46.5 | unvalued: unmodelled chance on hit |  |
| 37 | Talon of Tor'Rel (280012) | 13.3 |  | -64.1 |  | -50.9 | -51.1 | -50.8 | -50.4 | -50.6 | guide |  |
| 40 | Mirah's Song (15806) | 22.7 |  | -76.0 |  | -53.3 | -56.6 | -53.7 | -56.5 | -52.2 | guide |  |
| 46 | Greenhammer (279261) | 26.4 |  | -102.4 |  | -76.0 | -55.6 | -76.0 | -76.8 | -74.5 | guide |  |
| 47 | Ironwood Blade (279259) | 24.8 |  | -103.0 |  | -78.3 | -55.9 | -78.0 | -76.3 | -77.8 | guide |  |
| 61 | Scaleguard Scimitar (280022) | 32.0 |  | -99.5 |  | -67.5 | -68.3 | -67.3 | -67.2 | -66.8 | guide |  |
| 63 | Ironfoe (11684) | 0.0 | 57.4 | -125.2 |  | -67.8 | -67.8 | -67.8 | -67.8 | -67.8 | guide |  |
| 85 | Fist of Stone (17733) | 11.6 |  | -98.5 |  | -86.9 | -86.7 | -86.8 | -85.8 | -86.3 | unvalued: unmodelled chance on hit |  |
| 91 | Hurd Smasher (13198) | 0.0 |  | -88.0 |  | -88.0 | -88.0 | -88.0 | -88.0 | -88.0 | unvalued: unmodelled chance on hit |  |
| 99 | Cinderedge Crescent (280029) | 24.9 |  | -121.1 |  | -96.2 | -97.2 | -96.1 | -95.3 | -94.9 | guide |  |
| 100 | Fist of Stone (17943) | 2.4 |  | -99.4 |  | -97.1 | -97.1 | -97.0 | -97.3 | -97.4 | unvalued: unmodelled chance on hit |  |
| 122 | Thrash Blade (17705) | 0.0 | 42.4 | -150.7 |  | -108.3 | -108.3 | -108.3 | -108.3 | -108.3 | guide |  |
| 128 | Krol Blade (2244) | 28.1 |  | -140.2 |  | -112.2 | -113.9 | -112.0 | -111.8 | -110.2 | guide |  |
| 131 | Jang'thraze the Protector (9380) | 0.0 |  | -111.3 |  | -111.3 | -111.3 | -111.3 | -111.3 | -111.3 | unvalued: unmodelled use, chance on hit |  |
| 132 | Jang'thraze the Protector (11086) | 0.0 |  | -111.3 |  | -111.3 | -111.3 | -111.3 | -111.3 | -111.3 | unvalued: unmodelled use, chance on hit |  |
| 136 | Blade of Senseless Slaughter (284101) | 23.4 |  | -136.8 |  | -113.3 | -115.1 | -113.5 | -114.2 | -112.5 | unvalued: set not in the sim |  |
| 140 | Fist of the Damned (10804) | 1.5 |  | -115.1 |  | -113.6 | -114.0 | -113.7 | -113.8 | -113.0 | unvalued: unmodelled chance on hit |  |
| 155 | Dal'Rend's Sacred Charge (12940) | 19.4 |  | -139.9 |  | -120.5 | -122.3 | -120.5 | -120.7 | -119.0 | guide |  |
| 195 | Serenity (12781) | 0.0 |  | -146.2 |  | -146.2 | -146.2 | -146.2 | -146.2 | -146.2 | unvalued: unmodelled chance on hit |  |
| 197 | Demonfork (12621) | 0.0 |  | -146.3 |  | -146.3 | -146.3 | -146.3 | -146.3 | -146.3 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 1093 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Immovable Object (19321) | 239.7 |  |  |  | 239.7 | 233.6 | 241.1 | 222.6 | 223.8 | top, current | yes |
| 2 | Evergreen Shield (279262) | 237.2 |  |  |  | 237.2 | 230.8 | 238.8 | 219.9 | 221.3 | top, guide |  |
| 3 | Intricately Runed Shield (18696) | 218.5 |  |  |  | 218.5 | 212.8 | 219.8 | 202.2 | 203.6 | top, guide |  |
| 4 | Barrier Shield (18499) | 213.9 |  |  |  | 213.9 | 208.7 | 216.1 | 194.6 | 202.5 | top, guide |  |
| 5 | Bloodfur Bulwark (280063) | 208.3 |  |  |  | 208.3 | 203.8 | 210.3 | 190.7 | 197.8 | top, guide |  |
| 6 | Petrified Bark Shield (18352) | 207.6 |  |  |  | 207.6 | 202.0 | 208.9 | 190.8 | 192.4 | top |  |
| 7 | Avalanchion's Stony Hide (18673) | 206.0 |  |  |  | 206.0 | 201.2 | 207.2 | 191.4 | 191.8 | top, guide |  |
| 8 | Blackskull Shield (1169) | 205.3 |  |  |  | 205.3 | 193.1 | 206.6 | 190.8 | 195.9 | top, guide |  |
| 9 | Dreadguard's Protector (18756) | 203.8 |  |  |  | 203.8 | 198.4 | 204.9 | 188.2 | 188.3 | top, guide |  |
| 10 | Observer's Shield (18485) | 184.7 |  |  |  | 184.7 | 203.1 | 186.1 | 170.3 | 169.4 | top, guide |  |
| 11 | Fatebound Buckler (279831) | 199.9 |  |  |  | 199.9 | 193.3 | 200.8 | 184.2 | 187.1 | top |  |
| 12 | Raptorscale Bulwark (280014) | 199.6 |  |  |  | 199.6 | 192.5 | 200.6 | 182.6 | 184.1 | top |  |
| 13 | Draconian Deflector (12602) | 198.7 |  |  |  | 198.7 | 193.0 | 199.8 | 181.8 | 185.5 | top, guide |  |
| 14 | Skullflame Shield (1168) | 190.4 | 4.5 |  |  | 194.9 | 191.1 | 196.3 | 177.5 | 178.0 | top |  |
| 15 | Triumphant Shield of the Bear (15687, suffix 1209) | 192.1 |  |  |  | 192.1 | 187.3 | 193.2 | 178.1 | 178.1 | top |  |
| 15 | Triumphant Shield of the Tiger (15687, suffix 699) | 195.6 |  |  |  | 195.6 | 187.2 | 196.2 | 176.6 | 182.2 | top |  |
| 16 | Masterwork Shield of Blocking (10271, suffix 1678) | 190.7 |  |  |  | 190.7 | 186.8 | 193.3 | 171.0 | 183.9 | top |  |
| 16 | Masterwork Shield of the Bear (10271, suffix 1208) | 191.1 |  |  |  | 191.1 | 186.3 | 192.2 | 176.9 | 176.9 | top |  |
| 16 | Masterwork Shield of the Tiger (10271, suffix 697) | 194.4 |  |  |  | 194.4 | 186.1 | 195.0 | 175.4 | 181.1 | top |  |
| 17 | Hyperion Shield of Blocking (10367, suffix 1677) | 190.7 |  |  |  | 190.7 | 186.8 | 193.3 | 171.0 | 183.9 | top |  |
| 17 | Hyperion Shield of the Bear (10367, suffix 1208) | 191.1 |  |  |  | 191.1 | 186.3 | 192.2 | 176.9 | 176.9 | top |  |
| 17 | Hyperion Shield of the Tiger (10367, suffix 697) | 194.4 |  |  |  | 194.4 | 186.1 | 195.0 | 175.4 | 181.1 | top |  |
| 18 | Exalted Shield of Blocking (14982, suffix 1677) | 190.7 |  |  |  | 190.7 | 186.8 | 193.3 | 171.0 | 183.9 | top |  |
| 18 | Exalted Shield of the Bear (14982, suffix 1208) | 191.1 |  |  |  | 191.1 | 186.3 | 192.2 | 176.9 | 176.9 | top |  |
| 18 | Exalted Shield of the Tiger (14982, suffix 697) | 194.4 |  |  |  | 194.4 | 186.1 | 195.0 | 175.4 | 181.1 | top |  |
| 19 | Sacred Protector (16998) | 193.5 |  |  |  | 193.5 | 189.2 | 194.7 | 178.8 | 178.5 | top |  |
| 20 | Darrowshire Strongguard (14002) | 193.2 |  |  |  | 193.2 | 187.9 | 194.2 | 177.1 | 178.8 | top |  |
| 21 | Crest of Retribution (13375) | 191.4 |  |  |  | 191.4 | 186.7 | 193.1 | 174.4 | 178.6 | top |  |
| 22 | Mercurial Guard of Blocking (10158, suffix 1678) | 187.6 |  |  |  | 187.6 | 183.8 | 190.2 | 168.2 | 181.1 | top |  |
| 25 | Wall of the Dead (1979) | 188.6 |  |  |  | 188.6 | 184.2 | 189.7 | 175.3 | 174.9 | top |  |

## ranged (26 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 4.9 |  |  |  | 4.9 | 27.4 | 5.1 | 5.7 | 4.8 | top, guide |  |
| 2 | Blackcrow (12651) | 6.7 |  |  |  | 6.7 | 26.1 | 6.8 | 6.3 | 6.9 | top, guide |  |
| 3 | Deep Jungle Rifle (280020) | 13.7 |  |  |  | 13.7 | 24.8 | 13.8 | 14.6 | 13.9 | top, guide |  |
| 4 | Bloodseeker (19107) | 18.8 |  |  |  | 18.8 | 16.2 | 18.5 | 16.4 | 19.6 | top, guide |  |
| 5 | Eaglehorn Long Bow (13023) | 17.9 |  |  |  | 17.9 | 14.8 | 17.4 | 14.8 | 19.2 | top |  |
| 6 | Precisely Calibrated Boomstick (2100) | 16.9 |  |  |  | 16.9 | 13.9 | 16.7 | 14.4 | 18.6 | top, guide |  |
| 7 | Heartseeking Crossbow (13040) | 16.5 |  |  |  | 16.5 | 13.7 | 16.1 | 13.8 | 17.8 | top |  |
| 8 | Carapace Spine Crossbow (18738) | 16.3 |  |  |  | 16.3 | 14.8 | 16.1 | 15.4 | 17.4 | top, current |  |
| 9 | Archstrike Bow of the Beast (15289, suffix 990031) | 16.3 |  |  |  | 16.3 | 15.0 | 16.1 | 15.6 | 17.1 | top |  |
| 10 | Hawkeye Bow of the Beast (15296, suffix 990031) | 16.3 |  |  |  | 16.3 | 15.0 | 16.1 | 15.6 | 17.1 | top |  |
| 11 | Outrider's Bow (19558) | 15.9 |  |  |  | 15.9 | 14.8 | 15.8 | 15.6 | 17.0 | top |  |
| 12 | Gorewood Bow (16996) | 15.8 |  |  |  | 15.8 | 14.9 | 15.8 | 15.7 | 16.7 | top, guide |  |
| 13 | Truesight Rifle (280083) | 15.6 |  |  |  | 15.6 | 14.7 | 15.7 | 15.9 | 16.6 | top, guide |  |
| 14 | Ancient Bone Bow (18680) | 15.0 |  |  |  | 15.0 | 11.6 | 14.6 | 11.2 | 16.4 | top |  |
| 15 | Assassin's Throwing Axe (21135) | 15.0 |  |  |  | 15.0 | 11.6 | 14.6 | 11.2 | 16.4 | top |  |
| 16 | Escape Plan (287026) | 15.0 |  |  |  | 15.0 | 11.6 | 14.6 | 11.2 | 16.4 | top |  |
| 17 | Ankle Slicers (284587) | 15.5 |  |  |  | 15.5 | 15.3 | 15.6 | 16.4 | 15.9 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 15.1 |  |  |  | 15.1 | 12.7 | 14.8 | 12.7 | 16.3 | top |  |
| 19 | Guttbuster (13139) | 14.4 |  |  |  | 14.4 | 11.7 | 14.1 | 11.6 | 15.3 | top |  |
| 20 | Willey's Portable Howitzer (13380) | 14.5 |  |  |  | 14.5 | 14.3 | 14.6 | 15.3 | 14.9 | top |  |
| 21 | Crystal Slugthrower (20722) | 14.2 |  |  |  | 14.2 | 13.8 | 14.2 | 14.6 | 14.4 | top |  |
| 22 | Blasthorn Bow of the Bandit (15288, suffix 990192) | 13.9 |  |  |  | 13.9 | 12.9 | 13.8 | 13.4 | 14.6 | top |  |
| 23 | Burnside Rifle of the Bandit (15324, suffix 990192) | 13.9 |  |  |  | 13.9 | 12.9 | 13.8 | 13.4 | 14.6 | top |  |
| 24 | Sharpshooter Harquebus of the Bandit (15325, suffix 990192) | 13.9 |  |  |  | 13.9 | 12.9 | 13.8 | 13.4 | 14.6 | top |  |
| 26 | Burstshot Harquebus (13248) | 13.4 |  |  |  | 13.4 | 13.3 | 13.4 | 14.2 | 13.8 | top |  |
| 31 | Abigail's Hope (276332) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | 12.7 | 12.4 | top |  |

