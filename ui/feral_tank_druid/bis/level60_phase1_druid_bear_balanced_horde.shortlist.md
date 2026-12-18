# Shortlist: druid_bear_balanced

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ea560df385f988776adc`, in 37m21s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 7.3243, Hit 3.6910, Crit 3.5345, Expertise 2.9027, MeleeHaste 1.7504, Defense 1.1562
- below 8% hit: Hit 14.0385, Dodge 11.0968, Expertise 10.0887, Crit 5.3663, Defense 2.0051, MeleeHaste 1.6289
- above 8% hit: Dodge 9.0396, Crit 3.3092, MeleeHaste 2.3991, Hit 1.4435, Defense 1.4164, Agility 0.8502
- below 440 Defense: Dodge 8.1624, Hit 6.3653, Crit 5.4776, Expertise 4.5219, MeleeHaste 4.2898, Defense 1.4064
- above 440 Defense: Dodge 12.2419, Hit 6.1323, Expertise 5.8992, Crit 3.7984, MeleeHaste 2.4415, Defense 1.8917

## head (36 of 1252 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 71.1 |  |  | 9.6 | 80.7 | 102.1 | 83.3 | 87.7 | 105.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mask of the Dreadmother (278936) | 74.8 |  |  |  | 74.8 | 93.4 | 74.1 | 78.5 | 96.3 | top |  |
| 3 | Roostkeeper's Visage (278273) | 69.7 |  |  |  | 69.7 | 95.3 | 67.9 | 77.7 | 93.8 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 75.9 |  |  |  | 75.9 | 94.0 | 69.6 | 80.0 | 90.3 | top |  |
| 5 | Mask of Festering Madness (278237) | 71.4 |  |  |  | 71.4 | 93.1 | 65.6 | 73.3 | 87.4 | top |  |
| 6 | Outlaw's Collar (279253) | 69.5 |  |  |  | 69.5 | 83.4 | 66.2 | 72.6 | 86.2 | top, guide |  |
| 7 | Feralheart Faceguard (226801) | 65.3 |  |  | 1.2 | 66.5 | 80.5 | 64.4 | 69.6 | 84.1 | top, guide |  |
| 8 | Mask of the Unforgiven (13404) | 49.2 |  |  |  | 49.2 | 80.7 | 45.1 | 60.2 | 64.8 | top, guide |  |
| 9 | Warbear Helm (252485) | 62.4 |  |  |  | 62.4 | 73.6 | 58.9 | 63.7 | 78.0 | top, guide |  |
| 10 | Starsong Circlet (278457) | 50.6 |  |  |  | 50.6 | 78.0 | 45.2 | 56.7 | 63.5 | top |  |
| 11 | Grovekeeper Antlers (280992) | 63.0 |  |  | 0.6 | 63.5 | 73.3 | 60.5 | 64.2 | 75.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Cap (226792) | 59.6 |  |  | 1.2 | 60.9 | 70.9 | 57.8 | 62.8 | 71.7 | top |  |
| 13 | Shadowcraft Cap (16707) | 56.2 |  |  | 1.9 | 58.1 | 66.6 | 55.4 | 57.6 | 70.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grovekeeper Cowl (280998) | 48.5 |  |  | 2.8 | 51.3 | 69.9 | 47.8 | 57.2 | 64.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Shapeshifter's Helm (270117) | 54.2 |  |  |  | 54.2 | 66.6 | 54.1 | 55.2 | 68.2 | top |  |
| 16 | Tattered Leather Hood (18698) | 49.3 |  |  |  | 49.3 | 67.8 | 45.1 | 53.3 | 63.7 | top, guide |  |
| 17 | Bone Ring Helm (14539) | 51.8 |  |  |  | 51.8 | 64.4 | 50.7 | 55.3 | 67.7 | top, guide |  |
| 18 | Ghostshroud (11925) | 54.8 |  |  |  | 54.8 | 63.1 | 52.2 | 54.5 | 66.4 | top |  |
| 19 | Felhide Cap (18325) | 53.6 |  |  |  | 53.6 | 61.2 | 51.6 | 53.5 | 64.5 | top |  |
| 20 | Supreme Crown of the Monkey (15439, suffix 638) | 51.4 |  |  |  | 51.4 | 59.2 | 49.1 | 51.0 | 62.9 | top |  |
| 21 | Adventurer's Bandana of Agility (10261, suffix 370) | 50.4 |  |  |  | 50.4 | 54.8 | 48.3 | 47.4 | 57.1 | top |  |
| 22 | Mighty Helmet of Agility (10150, suffix 369) | 49.3 |  |  |  | 49.3 | 53.5 | 47.3 | 46.4 | 55.8 | top |  |
| 23 | Grand Crown of Agility (15193, suffix 369) | 49.3 |  |  |  | 49.3 | 53.5 | 47.3 | 46.4 | 55.8 | top |  |
| 23 | Grand Crown of the Monkey (15193, suffix 635) | 49.5 |  |  |  | 49.5 | 56.9 | 47.3 | 49.1 | 60.4 | top |  |
| 24 | Eye of Rend (12587) | 46.7 |  |  |  | 46.7 | 60.1 | 43.5 | 53.5 | 56.0 | top |  |
| 29 | Stormrage Cover (16900) | 46.3 |  |  |  | 46.3 | 54.2 | 45.2 | 49.9 | 56.1 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Defias Enforcer's Mask (287019) | 39.8 |  |  |  | 39.8 | 53.1 | 35.7 | 43.9 | 51.2 | guide: set not in the sim |  |
| 39 | Grovekeeper Cover (280977) | 43.2 |  |  | 0.1 | 43.2 | 50.5 | 42.1 | 46.3 | 52.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Feralheart Headdress (226786) | 39.9 |  |  | 1.2 | 41.1 | 48.6 | 39.9 | 45.6 | 48.6 | set partner |  |
| 45 | Feralheart Cowl (226773) | 39.8 |  |  | 1.2 | 41.0 | 48.5 | 39.8 | 45.3 | 48.0 | set partner |  |
| 57 | Wildheart Cowl (16720) | 33.4 |  |  | 2.0 | 35.4 | 39.8 | 34.4 | 37.5 | 40.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Mask (16698) | 20.8 |  |  | 0.9 | 21.7 | 26.9 | 20.9 | 23.3 | 27.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Crown (16693) | 19.8 |  |  | 0.9 | 20.6 | 25.3 | 19.9 | 22.1 | 25.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Crown (16686) | 18.5 |  |  | 0.9 | 19.3 | 23.6 | 18.8 | 20.6 | 23.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 12.1 |  |  |  | 12.1 | 12.4 | 11.9 | 12.7 | 12.9 | unvalued: set not in the sim |  |
| 134 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 22.0 |  |  |  | 22.0 | 42.7 | 17.2 | 25.0 | 31.7 | top, current |  |
| 2 | Oath of Elune (278538) | 23.8 |  |  |  | 23.8 | 36.4 | 25.7 | 26.9 | 38.5 | top |  |
| 3 | Locket of Forbidden Love (279498) | 22.0 |  |  |  | 22.0 | 35.6 | 18.2 | 25.5 | 30.5 | top |  |
| 4 | Horn of Ve'han (275736) | 15.2 |  |  |  | 15.2 | 35.3 | 13.2 | 20.6 | 25.5 | top, guide |  |
| 5 | Great Bear's Mark (278323) | 19.6 |  |  |  | 19.6 | 35.3 | 17.3 | 23.4 | 31.7 | top |  |
| 6 | Skywarden Pendant (278298) | 20.1 |  |  |  | 20.1 | 34.5 | 16.7 | 22.0 | 27.0 | top |  |
| 7 | Gorget of Remorse (278475) | 16.4 |  |  |  | 16.4 | 33.4 | 11.4 | 20.3 | 25.7 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 17.4 |  |  |  | 17.4 | 32.3 | 14.1 | 21.5 | 24.0 | top |  |
| 9 | Talisman of Evasion (13177) | 21.6 |  |  |  | 21.6 | 31.4 | 24.3 | 22.6 | 32.3 | top, guide |  |
| 10 | Amulet of the Darkmoon (19491) | 24.8 |  |  |  | 24.8 | 30.0 | 22.8 | 22.4 | 31.7 | top, guide |  |
| 11 | Evil Eye Pendant (18381) | 21.8 |  |  |  | 21.8 | 29.6 | 22.7 | 21.1 | 29.6 | top, guide |  |
| 12 | Verek's Collar (11755) | 15.8 |  |  |  | 15.8 | 24.0 | 17.7 | 17.8 | 25.3 | top |  |
| 13 | Medallion of Grand Marshal Morris (13091) | 14.8 |  |  |  | 14.8 | 25.0 | 17.1 | 17.7 | 24.5 | top, guide |  |
| 14 | Pendant of Celerity (22340) | 12.8 |  |  |  | 12.8 | 24.4 | 9.9 | 13.9 | 17.0 | top |  |
| 15 | Scout's Medallion (19534) | 18.3 |  |  |  | 18.3 | 22.6 | 17.0 | 16.5 | 24.4 | top |  |
| 16 | Star of Mystaria (12103) | 8.0 |  |  |  | 8.0 | 23.5 | 4.8 | 11.9 | 13.6 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 9.7 |  |  |  | 9.7 | 23.2 | 6.9 | 13.2 | 16.6 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 16.4 |  |  |  | 16.4 | 21.1 | 14.9 | 15.9 | 22.6 | top |  |
| 19 | Beads of Ogre Might (22150) | 10.0 |  |  |  | 10.0 | 22.5 | 7.0 | 13.1 | 14.9 | top, guide |  |
| 20 | Prismatic Pendant of Eluding (12048, suffix 1772) | 15.5 |  |  |  | 15.5 | 20.4 | 16.7 | 14.9 | 22.1 | top |  |
| 21 | Jungle Necklace of Eluding (12046, suffix 1769) | 14.6 |  |  |  | 14.6 | 19.4 | 15.8 | 14.2 | 21.0 | top |  |
| 22 | Mark of Captivity (287024) | 12.8 |  |  |  | 12.8 | 20.0 | 13.4 | 14.7 | 20.3 | top |  |
| 23 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 13.7 |  |  |  | 13.7 | 18.4 | 15.0 | 13.4 | 19.9 | top |  |
| 24 | Swamp Pendant of Eluding (12045, suffix 1768) | 13.7 |  |  |  | 13.7 | 18.4 | 15.0 | 13.4 | 19.9 | top |  |
| 26 | Woven Ivy Necklace (19159) | 14.6 |  |  |  | 14.6 | 18.3 | 13.3 | 13.7 | 19.6 | top |  |
| 27 | Scout's Medallion (19535) | 14.7 |  |  |  | 14.7 | 18.1 | 13.6 | 13.2 | 19.5 | top |  |
| 30 | Arctic Pendant of Eluding (12044, suffix 1764) | 12.8 |  |  |  | 12.8 | 17.3 | 14.1 | 12.7 | 18.8 | top |  |
| 31 | Eskhandar's Collar (18205) | 12.0 |  |  | 1.7 | 13.7 | 18.8 | 12.5 | 16.3 | 18.0 | top |  |
| 33 | Sunprism Pendant (20649) | 14.2 |  |  |  | 14.2 | 17.4 | 13.2 | 12.7 | 18.7 | top |  |
| 34 | Riptide Pendant (278933) | 13.1 |  |  |  | 13.1 | 17.9 | 11.7 | 15.5 | 16.8 | top |  |
| 37 | Whisperchain Amulet (278453) | 11.8 |  |  |  | 11.8 | 17.6 | 11.2 | 14.9 | 17.0 | top |  |
| 74 | Lei of Lilies (1315) | 4.6 |  |  |  | 4.6 | 7.0 | 4.2 | 5.2 | 8.0 | unvalued: unmodelled use |  |

## shoulder (39 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 65.7 |  |  | 9.6 | 75.2 | 91.1 | 74.7 | 78.7 | 93.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 65.4 |  |  |  | 65.4 | 83.2 | 65.7 | 69.4 | 85.5 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 56.1 |  |  | 9.6 | 65.7 | 79.4 | 65.3 | 69.0 | 81.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Defiler's Leather Shoulders (20194) | 61.0 |  |  | 2.0 | 63.0 | 71.3 | 60.1 | 63.4 | 74.7 | top, guide |  |
| 5 | Spaulders of Lost Paths (278421) | 56.3 |  |  |  | 56.3 | 73.8 | 52.0 | 58.7 | 69.4 | top |  |
| 6 | Darkspear Pauldrons (272105) | 62.1 |  |  |  | 62.1 | 71.1 | 59.3 | 62.0 | 73.1 | top, guide |  |
| 7 | Twin Fang Mantle (278660) | 57.0 |  |  |  | 57.0 | 69.8 | 53.1 | 58.6 | 68.1 | top |  |
| 8 | Feralheart Pauldrons (226798) | 52.9 |  |  | 1.2 | 54.2 | 65.3 | 53.3 | 57.0 | 67.5 | top, guide |  |
| 9 | Defiler's Lizardhide Shoulders (20175) | 55.5 |  |  | 0.5 | 56.0 | 64.0 | 53.4 | 57.4 | 66.6 | top |  |
| 10 | Grovekeeper Mantle (280993) | 54.2 |  |  | 0.6 | 54.8 | 63.3 | 52.2 | 56.1 | 65.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Spaulders (16708) | 49.3 |  |  | 1.9 | 51.2 | 59.0 | 48.7 | 50.1 | 60.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Auroral Epaulets (278607) | 36.7 |  |  |  | 36.7 | 60.1 | 31.6 | 43.7 | 43.3 | top |  |
| 13 | Wyrmtongue Shoulders (13358) | 50.9 |  |  |  | 50.9 | 57.0 | 48.7 | 49.3 | 60.1 | top |  |
| 14 | Golden Mantle of the Dawn (19058) | 47.7 |  |  |  | 47.7 | 55.2 | 45.3 | 48.5 | 58.2 | top |  |
| 15 | Truestrike Shoulders (12927) | 38.0 |  |  |  | 38.0 | 57.1 | 33.4 | 43.9 | 46.7 | top, guide |  |
| 16 | Grovekeeper Mantle (273890) | 46.7 |  |  | 0.6 | 47.3 | 54.6 | 45.1 | 48.6 | 56.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Spaulders of the Unseen (13116) | 48.0 |  |  |  | 48.0 | 53.4 | 46.0 | 46.3 | 56.0 | top |  |
| 18 | Death's Clutch (14503) | 43.9 |  |  |  | 43.9 | 55.4 | 40.8 | 45.9 | 52.3 | top |  |
| 19 | Feralheart Epaulets (226790) | 44.9 |  |  | 1.2 | 46.1 | 52.6 | 44.2 | 47.6 | 53.5 | top |  |
| 20 | Dark Warder's Pauldrons (22241) | 45.3 |  |  |  | 45.3 | 50.2 | 43.1 | 44.3 | 52.3 | top |  |
| 21 | Deepburn Mantle (278946) | 30.7 |  |  |  | 30.7 | 51.6 | 26.4 | 38.0 | 39.0 | top |  |
| 22 | Atal'ai Spaulders of Agility (10783, suffix 362) | 43.1 |  |  |  | 43.1 | 46.7 | 41.5 | 41.7 | 48.7 | top, guide |  |
| 22 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 42.8 |  |  |  | 42.8 | 48.7 | 41.1 | 43.2 | 51.5 | top |  |
| 23 | Stormshroud Shoulders (15058) | 40.5 |  |  |  | 40.5 | 49.8 | 41.2 | 45.4 | 51.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 24 | Feralheart Spaulders (226778) | 35.3 |  |  | 1.2 | 36.5 | 51.1 | 33.5 | 41.2 | 44.1 | set partner |  |
| 25 | Flamescarred Shoulders (18374) | 43.9 |  |  |  | 43.9 | 48.9 | 41.8 | 44.1 | 51.0 | top |  |
| 29 | Grovekeeper Shoulderpads (280999) | 39.1 |  |  | 2.8 | 41.9 | 49.5 | 40.9 | 42.8 | 48.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Sunken Spaulders (278442) | 40.2 |  |  |  | 40.2 | 47.6 | 38.9 | 44.6 | 47.4 | top |  |
| 35 | Mantle of Malignant Ascension (279482) | 40.5 |  |  |  | 40.5 | 47.3 | 39.4 | 44.7 | 46.6 | top |  |
| 39 | Grovekeeper Pauldrons (280976) | 38.1 |  |  | 0.1 | 38.1 | 43.9 | 37.2 | 40.8 | 45.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Grovekeeper Shoulderpads (273886) | 34.4 |  |  | 2.8 | 37.2 | 44.1 | 36.4 | 37.8 | 43.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 54 | Grovekeeper Pauldrons (273894) | 33.4 |  |  | 0.1 | 33.5 | 38.5 | 32.7 | 35.8 | 40.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Shoulderpads (276741) | 33.4 |  |  |  | 33.4 | 38.7 | 31.9 | 36.4 | 39.5 | unvalued: set not in the sim |  |
| 57 | Feralheart Mantle (226785) | 31.7 |  |  | 1.2 | 33.0 | 37.4 | 32.2 | 35.1 | 38.7 | set partner |  |
| 63 | Wildheart Spaulders (16718) | 28.6 |  |  | 2.0 | 30.6 | 34.4 | 30.0 | 32.5 | 35.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mantle (16701) | 19.0 |  |  | 0.9 | 19.9 | 24.4 | 19.1 | 21.3 | 25.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 15.2 |  |  | 0.9 | 16.1 | 18.9 | 15.7 | 17.1 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Mantle (16695) | 14.2 |  |  | 0.9 | 15.0 | 17.3 | 14.7 | 15.9 | 17.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 11.1 |  |  |  | 11.1 | 11.5 | 10.9 | 11.7 | 11.8 | unvalued: set not in the sim |  |

## back (27 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 35.4 |  |  |  | 35.4 | 53.9 | 30.9 | 37.2 | 45.9 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 30.6 |  |  |  | 30.6 | 51.1 | 27.6 | 36.1 | 44.6 | top |  |
| 3 | Regent's Veil (278550) | 30.0 |  |  |  | 30.0 | 49.4 | 27.5 | 35.5 | 43.2 | top, current |  |
| 4 | Shifting Cloak (18511) | 35.7 |  |  |  | 35.7 | 43.9 | 35.9 | 34.9 | 47.0 | top |  |
| 5 | Cloak of the Unerring (278412) | 30.6 |  |  |  | 30.6 | 45.6 | 26.5 | 33.4 | 39.1 | top |  |
| 6 | Eskhandar's Pelt (18204) | 23.5 |  |  | 1.7 | 25.2 | 40.4 | 21.9 | 31.0 | 32.0 | top |  |
| 7 | Phantom Commander Cloak (278259) | 32.2 |  |  |  | 32.2 | 35.6 | 30.5 | 29.1 | 37.0 | top |  |
| 8 | Stalwart Cloak (272415) | 22.2 |  |  |  | 22.2 | 36.7 | 19.2 | 26.8 | 30.6 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 28.3 |  |  |  | 28.3 | 33.7 | 26.5 | 27.8 | 35.0 | top |  |
| 10 | Redoubt Cloak (18495) | 23.7 |  |  |  | 23.7 | 33.5 | 24.8 | 26.8 | 34.5 | top, guide |  |
| 11 | Astral Veil (278539) | 19.1 |  |  |  | 19.1 | 33.9 | 16.1 | 23.0 | 25.6 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 27.4 |  |  |  | 27.4 | 31.9 | 25.9 | 25.9 | 33.9 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 26.3 |  |  |  | 26.3 | 31.4 | 24.7 | 26.6 | 33.4 | top, guide |  |
| 14 | Howler's Furs (272414) | 19.8 |  |  |  | 19.8 | 32.9 | 16.6 | 23.4 | 25.6 | top, guide |  |
| 15 | Decayer's Drape (278270) | 18.2 |  |  |  | 18.2 | 32.6 | 15.4 | 20.1 | 23.4 | top |  |
| 16 | Predator's Shroud (287044) | 24.4 |  |  |  | 24.4 | 29.3 | 22.9 | 24.2 | 31.3 | top |  |
| 17 | The Emperor's New Cape (11930) | 23.0 |  |  |  | 23.0 | 28.1 | 21.7 | 23.1 | 30.4 | top |  |
| 18 | Drape of the Black Thorn (278215) | 23.2 |  |  |  | 23.2 | 29.2 | 21.7 | 26.5 | 28.9 | top |  |
| 19 | Deathguard's Cloak (20068) | 23.6 |  |  |  | 23.6 | 27.8 | 22.1 | 24.0 | 28.9 | top |  |
| 20 | Bloodmoon Cloak (12967) | 20.3 |  |  |  | 20.3 | 27.2 | 20.3 | 22.7 | 28.8 | top |  |
| 21 | Blisterbane Wrap (12552) | 23.7 |  |  |  | 23.7 | 27.0 | 22.7 | 22.2 | 28.4 | top |  |
| 22 | Cape of the Black Baron (13340) | 24.9 |  |  |  | 24.9 | 27.4 | 23.4 | 22.9 | 28.1 | top |  |
| 24 | Master's Cloak of the Monkey (10249, suffix 611) | 21.2 |  |  |  | 21.2 | 25.2 | 20.1 | 20.7 | 26.9 | top |  |
| 27 | Fel Cape (279269) | 20.5 |  |  |  | 20.5 | 26.5 | 19.5 | 24.0 | 26.9 | top |  |
| 28 | Cloak of Warding (18413) | 21.1 |  |  |  | 21.1 | 26.5 | 22.1 | 24.0 | 26.6 | top, guide |  |
| 34 | Chromatic Cloak (18509) | 19.8 |  |  |  | 19.8 | 25.2 | 19.2 | 23.6 | 24.9 | top |  |
| 38 | Blackveil Cape (11626) | 21.8 |  |  |  | 21.8 | 24.0 | 20.5 | 19.9 | 24.8 | top |  |

## chest (33 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 84.5 |  |  |  | 84.5 | 119.1 | 74.5 | 87.8 | 102.0 | top |  |
| 2 | Grovekeeper Armor (280988) | 81.4 |  |  | 9.6 | 91.0 | 108.6 | 89.9 | 95.0 | 112.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Tunic of the Restless (278449) | 84.6 |  |  |  | 84.6 | 108.8 | 78.5 | 87.0 | 103.5 | top |  |
| 4 | Dreambound Husk (278429) | 86.1 |  |  |  | 86.1 | 105.4 | 85.5 | 90.5 | 107.2 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 80.7 |  |  |  | 80.7 | 101.3 | 74.6 | 81.9 | 97.5 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 76.7 |  |  |  | 76.7 | 97.7 | 70.8 | 82.4 | 90.4 | top |  |
| 7 | Feralheart Armor (226804) | 75.6 |  |  | 1.2 | 76.9 | 92.0 | 74.8 | 80.7 | 95.8 | top, guide |  |
| 8 | Dawn Armor (252483) | 76.8 |  |  |  | 76.8 | 94.8 | 71.5 | 77.5 | 88.5 | top |  |
| 9 | Grovekeeper Leathers (280994) | 78.1 |  |  | 0.6 | 78.7 | 89.8 | 75.1 | 78.9 | 93.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Shadowcraft Tunic (16721) | 66.4 |  |  | 1.9 | 68.3 | 84.1 | 63.9 | 69.0 | 81.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Grovekeeper Vest (281000) | 57.1 |  |  | 2.8 | 59.9 | 81.3 | 55.7 | 66.9 | 73.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 63.0 |  |  |  | 63.0 | 77.0 | 62.3 | 66.3 | 79.6 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 65.1 |  |  | 1.2 | 66.3 | 76.3 | 63.3 | 68.9 | 77.4 | top |  |
| 14 | Ghansurok Hide Tunic (275708) | 62.5 |  |  |  | 62.5 | 69.8 | 60.2 | 61.0 | 73.4 | top |  |
| 15 | Timbermaw Tunic (252484) | 65.2 |  |  |  | 65.2 | 71.6 | 61.9 | 66.2 | 71.1 | top, guide |  |
| 16 | Hyena Hide Jerkin (18478) | 57.3 |  |  |  | 57.3 | 69.2 | 57.2 | 59.1 | 71.5 | top |  |
| 17 | Adventurer's Tunic of Agility (10264, suffix 371) | 58.0 |  |  |  | 58.0 | 62.7 | 55.8 | 55.2 | 65.3 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 57.7 |  |  |  | 57.7 | 65.8 | 55.3 | 57.6 | 69.7 | top |  |
| 18 | Supreme Breastplate of Agility (15442, suffix 371) | 58.0 |  |  |  | 58.0 | 62.7 | 55.8 | 55.2 | 65.3 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 57.7 |  |  |  | 57.7 | 65.8 | 55.3 | 57.6 | 69.7 | top |  |
| 19 | Mighty Tunic of Agility (10151, suffix 371) | 57.6 |  |  |  | 57.6 | 62.3 | 55.4 | 54.8 | 64.9 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 57.3 |  |  |  | 57.3 | 65.4 | 55.0 | 57.2 | 69.3 | top |  |
| 20 | Defias Enforcer's Chest (287020) | 59.1 |  |  |  | 59.1 | 65.9 | 56.2 | 57.9 | 68.7 | top, unvalued: set not in the sim |  |
| 27 | Grovekeeper Chestguard (280974) | 52.6 |  |  | 0.1 | 52.6 | 60.8 | 51.3 | 56.3 | 63.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Cadaverous Armor (14637) | 49.0 |  |  | 1.9 | 50.9 | 57.3 | 49.7 | 53.7 | 59.0 | set partner |  |
| 38 | Feralheart Embrace (226783) | 48.8 |  |  | 1.2 | 50.0 | 56.6 | 48.8 | 53.8 | 58.7 | set partner |  |
| 45 | Feralheart Vest (226776) | 44.9 |  |  | 1.2 | 46.1 | 54.5 | 44.9 | 47.0 | 53.4 | set partner |  |
| 47 | Stormshroud Armor (15056) | 45.6 |  |  |  | 45.6 | 54.0 | 46.4 | 52.1 | 53.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Wildheart Vest (16706) | 39.8 |  |  | 2.0 | 41.8 | 46.9 | 40.8 | 44.4 | 48.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Robe (16700) | 26.8 |  |  | 0.9 | 27.6 | 34.9 | 26.6 | 28.8 | 35.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 23.2 |  |  | 0.9 | 24.1 | 28.8 | 23.3 | 25.8 | 29.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 21.5 |  |  | 0.9 | 22.3 | 26.4 | 21.8 | 23.7 | 26.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Twilight Cultist Robe (20407) | 14.7 |  |  |  | 14.7 | 15.2 | 14.5 | 15.6 | 15.7 | unvalued: set not in the sim |  |

## wrist (33 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 45.5 |  |  |  | 45.5 | 66.4 | 40.3 | 48.1 | 57.2 | top, current |  |
| 2 | Stillwind's Bindings (278502) | 41.0 |  |  |  | 41.0 | 56.6 | 37.2 | 43.0 | 51.1 | top |  |
| 3 | Astral Bindings (278300) | 37.2 |  |  |  | 37.2 | 54.0 | 35.3 | 42.2 | 51.6 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 40.7 |  |  |  | 40.7 | 45.9 | 38.4 | 39.0 | 47.9 | top |  |
| 5 | Bands of the Abyss (278435) | 38.5 |  |  |  | 38.5 | 43.4 | 36.6 | 37.2 | 45.4 | top |  |
| 6 | Feralheart Wristguards (226796) | 32.9 |  |  | 1.2 | 34.1 | 41.9 | 33.4 | 35.9 | 43.7 | top, guide |  |
| 7 | Forest Stalker's Bracers (19589) | 35.7 |  |  |  | 35.7 | 40.3 | 33.8 | 34.2 | 42.1 | top |  |
| 8 | Blackmist Armguards (12966) | 27.3 |  |  |  | 27.3 | 41.9 | 24.2 | 31.9 | 35.7 | top, guide |  |
| 9 | Magistrate's Cuffs (18726) | 29.0 |  |  |  | 29.0 | 39.1 | 30.0 | 32.5 | 40.2 | top |  |
| 10 | Shadowcraft Bracers (16710) | 30.5 |  |  | 1.9 | 32.4 | 36.4 | 31.0 | 31.2 | 38.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Malefic Bracers (18700) | 29.0 |  |  |  | 29.0 | 35.8 | 28.3 | 30.3 | 37.9 | top, guide |  |
| 12 | Yeti Hide Bracers (19113) | 30.5 |  |  |  | 30.5 | 35.6 | 29.0 | 30.9 | 37.7 | top |  |
| 13 | Dreamsap Wristguards (278542) | 24.4 |  |  |  | 24.4 | 37.6 | 21.7 | 28.4 | 30.2 | top |  |
| 14 | Bracers of the Eclipse (18375) | 31.0 |  |  |  | 31.0 | 35.3 | 29.3 | 30.7 | 36.8 | top |  |
| 15 | Wristguards of Renown (22204) | 30.5 |  |  |  | 30.5 | 34.9 | 28.9 | 30.3 | 36.7 | top |  |
| 16 | Feralheart Bands (226788) | 29.5 |  |  | 1.2 | 30.7 | 35.1 | 29.2 | 30.8 | 36.2 | top |  |
| 17 | Deepfury Bracers (13120) | 29.9 |  |  |  | 29.9 | 33.3 | 28.4 | 28.5 | 34.8 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 27.7 |  |  |  | 27.7 | 30.5 | 26.7 | 26.4 | 31.7 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 27.3 |  |  |  | 27.3 | 31.7 | 26.3 | 27.3 | 33.5 | top |  |
| 19 | Cinderhide Armsplints of Agility (11764, suffix 267) | 27.3 |  |  |  | 27.3 | 29.6 | 26.2 | 25.8 | 30.9 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 27.4 |  |  |  | 27.4 | 31.5 | 26.1 | 27.3 | 33.4 | top |  |
| 20 | Adventurer's Bracers of Agility (10256, suffix 267) | 26.7 |  |  |  | 26.7 | 29.0 | 25.6 | 25.0 | 30.2 | top |  |
| 20 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 26.8 |  |  |  | 26.8 | 30.9 | 25.6 | 26.5 | 32.8 | top |  |
| 21 | Black Court Bindings (279047) | 18.7 |  |  |  | 18.7 | 32.3 | 15.9 | 22.2 | 24.7 | top |  |
| 22 | War Painted Cuffs (277222) | 23.7 |  |  |  | 23.7 | 31.4 | 24.8 | 26.5 | 32.1 | top |  |
| 23 | Mighty Armsplints of Agility (10147, suffix 267) | 26.5 |  |  |  | 26.5 | 28.8 | 25.4 | 24.8 | 30.0 | top |  |
| 24 | Supreme Bracers of Agility (15436, suffix 267) | 26.5 |  |  |  | 26.5 | 28.8 | 25.4 | 24.8 | 30.0 | top |  |
| 47 | Feralheart Wraps (226775) | 19.0 |  |  | 1.2 | 20.2 | 23.2 | 19.7 | 21.5 | 23.9 | set partner |  |
| 48 | Feralheart Bindings (226782) | 18.9 |  |  | 1.2 | 20.2 | 23.1 | 19.7 | 21.5 | 23.8 | set partner |  |
| 62 | Wildheart Bracers (16714) | 15.1 |  |  | 2.0 | 17.1 | 18.4 | 16.7 | 17.8 | 18.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Bracers (16703) | 11.4 |  |  | 0.9 | 12.3 | 15.5 | 11.8 | 13.3 | 16.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Devout Bracers (16697) | 10.0 |  |  | 0.9 | 10.9 | 13.2 | 10.5 | 11.7 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Bindings (16683) | 9.8 |  |  | 0.9 | 10.7 | 13.5 | 10.3 | 10.8 | 13.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1173 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 61.0 |  |  |  | 61.0 | 86.9 | 55.6 | 66.5 | 79.7 | top |  |
| 2 | Gloves of Bitter Service (278464) | 56.0 |  |  |  | 56.0 | 86.7 | 52.4 | 65.0 | 75.3 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 53.7 |  |  | 9.6 | 63.3 | 85.4 | 61.2 | 70.0 | 82.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Grovekeeper Gauntlets (273897) | 45.7 |  |  | 9.6 | 55.3 | 73.4 | 53.4 | 60.9 | 70.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Feralheart Grips (226802) | 52.6 |  |  | 1.2 | 53.8 | 69.1 | 55.6 | 57.3 | 71.6 | top, guide |  |
| 6 | Raider Gloves (272099) | 58.3 |  |  |  | 58.3 | 66.5 | 55.2 | 56.2 | 69.8 | top |  |
| 7 | Godhunter Grips (278390) | 56.4 |  |  |  | 56.4 | 69.0 | 52.3 | 57.0 | 67.8 | top |  |
| 8 | Gloves of Stolen Divinity (280209) | 58.6 |  |  |  | 58.6 | 67.3 | 55.5 | 59.1 | 68.6 | top |  |
| 9 | Songwood Grasps (278941) | 39.8 |  |  |  | 39.8 | 63.9 | 35.4 | 49.4 | 50.7 | top |  |
| 10 | Grovekeeper Mitts (280997) | 52.0 |  |  | 0.6 | 52.5 | 60.6 | 50.0 | 52.4 | 63.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 46.6 |  |  |  | 46.6 | 59.1 | 47.7 | 49.2 | 60.4 | top |  |
| 12 | Raider Gloves (272100) | 50.1 |  |  |  | 50.1 | 56.9 | 47.4 | 48.3 | 59.7 | top, guide |  |
| 13 | Plaguebat Fur Gloves (18744) | 44.7 |  |  |  | 44.7 | 54.5 | 44.3 | 46.1 | 56.7 | top |  |
| 14 | Vaelorian's Clutches (278264) | 48.0 |  |  |  | 48.0 | 53.9 | 45.7 | 47.5 | 56.4 | top |  |
| 15 | Grovekeeper Mitts (273889) | 45.5 |  |  | 0.6 | 46.1 | 53.2 | 43.9 | 46.0 | 55.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 44.7 |  |  |  | 44.7 | 51.2 | 42.8 | 45.0 | 54.3 | top, guide |  |
| 17 | Timbermaw Brawlers (19049) | 43.5 |  |  |  | 43.5 | 48.8 | 41.0 | 42.9 | 50.4 | top |  |
| 18 | Shadowcraft Gloves (16712) | 40.1 |  |  | 1.9 | 42.0 | 47.1 | 40.0 | 41.5 | 49.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Panic Hands (260211) | 40.8 |  |  |  | 40.8 | 46.6 | 38.6 | 40.5 | 48.8 | top |  |
| 20 | Feralheart Fists (226793) | 39.7 |  |  | 1.2 | 40.9 | 46.3 | 39.0 | 40.8 | 47.9 | top |  |
| 23 | Stonebark Gauntlets (18344) | 38.3 |  |  |  | 38.3 | 43.4 | 36.9 | 37.9 | 45.8 | top |  |
| 26 | Grovekeeper Handguards (280965) | 37.0 |  |  | 0.1 | 37.1 | 44.8 | 36.0 | 41.5 | 44.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Grovekeeper Grips (281003) | 33.9 |  |  | 2.8 | 36.7 | 42.8 | 35.8 | 39.0 | 44.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Stormshroud Gloves (21278) | 28.1 |  |  |  | 28.1 | 40.9 | 25.3 | 33.9 | 32.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (273893) | 33.0 |  |  | 0.1 | 33.0 | 39.9 | 32.0 | 37.1 | 39.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Grovekeeper Grips (273885) | 29.8 |  |  | 2.8 | 32.6 | 38.0 | 31.8 | 34.6 | 39.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Cadaverous Gloves (14640) | 31.6 |  |  | 1.9 | 33.5 | 37.2 | 31.9 | 35.3 | 38.1 | set partner |  |
| 59 | Dreadmist Wraps (16705) | 19.6 |  |  | 0.9 | 20.5 | 34.7 | 17.6 | 24.5 | 28.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Feralheart Hands (226777) | 26.2 |  |  | 1.2 | 27.4 | 31.6 | 26.7 | 29.1 | 32.3 | set partner |  |
| 71 | Feralheart Gauntlets (226784) | 25.5 |  |  | 1.2 | 26.7 | 30.4 | 26.0 | 28.4 | 31.4 | set partner |  |
| 92 | Wildheart Gloves (16717) | 20.1 |  |  | 2.0 | 22.2 | 23.2 | 21.9 | 23.3 | 23.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Gloves (16684) | 13.8 |  |  | 0.9 | 14.7 | 17.6 | 14.2 | 15.7 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 13.7 |  |  | 0.9 | 14.6 | 17.4 | 14.2 | 15.6 | 18.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 70.5 |  |  |  | 70.5 | 88.6 | 70.7 | 71.6 | 90.7 | top, current |  |
| 2 | Lover's Guile (278965) | 57.0 |  |  |  | 57.0 | 77.1 | 51.5 | 59.1 | 70.7 | top |  |
| 3 | Moonsplitter Cord (278308) | 50.4 |  |  |  | 50.4 | 66.8 | 46.1 | 52.4 | 58.8 | top |  |
| 4 | Feralheart Waistguard (226797) | 47.3 |  |  | 1.2 | 48.6 | 61.0 | 48.3 | 51.0 | 62.8 | top, guide |  |
| 5 | Shifter's Belt (272396) | 50.9 |  |  |  | 50.9 | 57.7 | 48.1 | 48.8 | 60.3 | top, guide |  |
| 6 | Veilpiercer Girdle (280070) | 42.3 |  |  |  | 42.3 | 54.7 | 43.4 | 45.1 | 56.0 | top |  |
| 7 | Wildkeeper's Cord (278204) | 33.2 |  |  |  | 33.2 | 53.2 | 29.0 | 39.0 | 42.5 | top |  |
| 8 | Feralheart Girdle (226789) | 39.2 |  |  | 1.2 | 40.4 | 53.0 | 37.1 | 42.5 | 49.0 | top, guide |  |
| 9 | Dinosaur Hide Belt (287040) | 41.9 |  |  |  | 41.9 | 48.9 | 40.1 | 42.8 | 52.2 | top, guide |  |
| 10 | Vosh'gajin's Strand (13962) | 38.8 |  |  |  | 38.8 | 51.5 | 41.3 | 44.4 | 51.6 | top |  |
| 11 | Belt of the Trickster (22325) | 42.8 |  |  |  | 42.8 | 48.4 | 40.8 | 40.9 | 51.0 | top |  |
| 12 | Winterhide Cinch (278616) | 37.6 |  |  |  | 37.6 | 50.9 | 33.8 | 43.0 | 46.8 | top |  |
| 13 | Frostbite Girdle (14502) | 40.3 |  |  |  | 40.3 | 46.5 | 38.3 | 39.8 | 49.3 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 36.2 |  |  |  | 36.2 | 48.1 | 37.4 | 40.3 | 48.8 | top |  |
| 15 | Serpentine Sash (13118) | 39.5 |  |  |  | 39.5 | 45.5 | 37.4 | 39.0 | 47.9 | top |  |
| 16 | Might of the Timbermaw (19044) | 40.8 |  |  |  | 40.8 | 46.0 | 38.4 | 40.0 | 47.6 | top |  |
| 17 | Shadowcraft Belt (16713) | 37.8 |  |  | 1.9 | 39.7 | 44.7 | 37.8 | 39.0 | 46.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Frostwolf Leather Belt (19089) | 37.4 |  |  |  | 37.4 | 43.3 | 35.5 | 37.7 | 45.5 | top |  |
| 19 | Cloudrunner Girdle (13252) | 39.6 |  |  |  | 39.6 | 42.9 | 37.7 | 39.1 | 44.2 | top, guide |  |
| 20 | Adventurer's Belt of the Monkey (10259, suffix 621) | 35.8 |  |  |  | 35.8 | 41.3 | 34.2 | 35.4 | 43.9 | top |  |
| 21 | Hivethrasher's Girdle (275614) | 34.1 |  |  |  | 34.1 | 40.8 | 32.7 | 35.3 | 43.8 | top, guide |  |
| 22 | Girdle of Beastial Fury (11686) | 34.8 |  |  |  | 34.8 | 43.6 | 34.7 | 37.8 | 43.8 | top |  |
| 25 | Cadaverous Belt (14636) | 33.0 |  |  | 1.9 | 34.9 | 40.9 | 34.2 | 37.0 | 42.7 | set partner |  |
| 26 | Mugger's Belt (18505) | 29.3 |  | 6.5 |  | 35.8 | 41.9 | 34.7 | 39.7 | 42.4 | top |  |
| 31 | Defiler's Leather Girdle (20190) | 32.6 |  |  | 2.0 | 34.6 | 39.6 | 33.1 | 38.4 | 39.0 | top |  |
| 44 | Feralheart Sash (226772) | 28.0 |  |  | 1.2 | 29.2 | 34.8 | 28.3 | 32.7 | 34.0 | set partner |  |
| 48 | Defiler's Lizardhide Girdle (20171) | 28.2 |  |  | 0.5 | 28.6 | 33.7 | 27.8 | 32.5 | 33.0 | set partner |  |
| 56 | Feralheart Cord (226780) | 25.2 |  |  | 1.2 | 26.5 | 30.6 | 25.7 | 28.2 | 31.8 | set partner |  |
| 66 | Wildheart Belt (16716) | 22.0 |  |  | 2.0 | 24.1 | 27.6 | 23.5 | 25.6 | 28.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Belt (16702) | 13.8 |  |  | 0.9 | 14.7 | 18.4 | 14.1 | 15.4 | 18.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 11.9 |  |  | 0.9 | 12.8 | 15.8 | 12.4 | 13.3 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Belt (16696) | 10.7 |  |  | 0.9 | 11.6 | 13.7 | 11.3 | 12.3 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (36 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 80.5 |  |  | 9.6 | 90.1 | 107.6 | 88.7 | 92.9 | 110.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 78.3 |  |  |  | 78.3 | 104.0 | 75.3 | 83.7 | 102.6 | top, guide |  |
| 3 | Nightsaber Leggings (279488) | 77.9 |  |  |  | 77.9 | 100.0 | 72.3 | 79.9 | 97.6 | top, current |  |
| 4 | Dusksong Dungarees (278294) | 79.3 |  |  |  | 79.3 | 99.8 | 73.7 | 82.7 | 98.3 | top |  |
| 5 | Grovekeeper Leggings (273896) | 68.9 |  |  | 9.6 | 78.5 | 93.5 | 77.4 | 80.9 | 96.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Outrider's Leather Pants (22740) | 77.1 |  |  |  | 77.1 | 90.4 | 73.6 | 78.5 | 94.3 | top |  |
| 7 | Leggings of Forgotten Duty (278248) | 68.8 |  |  |  | 68.8 | 91.9 | 68.7 | 76.3 | 91.0 | top |  |
| 8 | Feralheart Legguards (226799) | 68.2 |  |  | 1.2 | 69.5 | 87.3 | 68.8 | 73.8 | 90.3 | top, guide |  |
| 9 | Leggings of the White Summit (278319) | 61.9 |  |  |  | 61.9 | 85.8 | 56.2 | 70.9 | 77.2 | top |  |
| 10 | Warstrife Leggings (11821) | 61.9 |  |  |  | 61.9 | 78.9 | 63.3 | 66.2 | 82.5 | top, guide |  |
| 11 | Grovekeeper Kilt (280995) | 67.8 |  |  | 0.6 | 68.3 | 78.7 | 65.1 | 69.2 | 81.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Plaguehound Leggings (18736) | 64.3 |  |  |  | 64.3 | 81.6 | 59.5 | 64.4 | 77.1 | top |  |
| 13 | Blademaster Leggings (12963) | 54.5 |  |  |  | 54.5 | 75.5 | 54.5 | 62.4 | 69.0 | top |  |
| 14 | Leggings of Freedom and Sorrow (270115) | 58.6 |  |  |  | 58.6 | 72.6 | 58.6 | 60.6 | 75.2 | top |  |
| 15 | Outrider's Lizardhide Pants (22741) | 62.7 |  |  |  | 62.7 | 72.5 | 59.6 | 64.7 | 74.7 | top, guide |  |
| 16 | Grovekeeper Kilt (273888) | 59.2 |  |  | 0.6 | 59.8 | 69.0 | 56.9 | 60.5 | 71.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Shadowcraft Pants (16709) | 58.0 |  |  | 1.9 | 59.9 | 67.4 | 57.4 | 58.4 | 71.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Cured Staghide Leggings (276339) | 53.9 |  |  |  | 53.9 | 67.3 | 54.5 | 56.1 | 69.1 | top |  |
| 19 | Warbear Woolies (15065) | 57.2 |  |  |  | 57.2 | 64.2 | 54.0 | 56.5 | 66.4 | top, guide |  |
| 20 | Adventurer's Legguards of Agility (10262, suffix 371) | 53.6 |  |  |  | 53.6 | 58.2 | 51.5 | 50.6 | 60.6 | top |  |
| 20 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 53.3 |  |  |  | 53.3 | 61.2 | 51.0 | 53.0 | 65.0 | top |  |
| 22 | Dreadspun Legwraps (278934) | 38.9 |  |  |  | 38.9 | 63.2 | 34.4 | 47.4 | 51.3 | top |  |
| 23 | Feralheart Trousers (226791) | 52.2 |  |  | 1.2 | 53.5 | 60.8 | 51.0 | 54.6 | 63.1 | top |  |
| 27 | Defias Enforcer's Legguards (276746) | 48.4 |  |  |  | 48.4 | 62.1 | 44.5 | 49.6 | 56.1 | unvalued: set not in the sim |  |
| 29 | Grovekeeper Trousers (281001) | 47.7 |  |  | 2.8 | 50.5 | 58.7 | 49.3 | 53.8 | 60.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 30 | Cadaverous Leggings (14638) | 47.5 |  |  | 1.9 | 49.4 | 57.4 | 48.0 | 52.4 | 59.9 | set partner |  |
| 36 | Grovekeeper Legguards (280971) | 47.4 |  |  | 0.1 | 47.5 | 55.5 | 46.3 | 50.9 | 57.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Grovekeeper Trousers (273884) | 41.2 |  |  | 2.8 | 44.0 | 51.1 | 43.0 | 46.9 | 52.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 56 | Grovekeeper Legguards (273892) | 41.0 |  |  | 0.1 | 41.0 | 48.0 | 40.0 | 44.0 | 50.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Stormshroud Pants (15057) | 40.8 |  |  |  | 40.8 | 49.1 | 41.7 | 47.0 | 48.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 63 | Wildheart Kilt (16719) | 38.8 |  |  | 2.0 | 40.8 | 46.2 | 39.4 | 43.2 | 47.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Feralheart Pants (226787) | 37.8 |  |  | 1.2 | 39.0 | 44.4 | 38.0 | 41.6 | 46.0 | set partner |  |
| 72 | Feralheart Kilt (226779) | 37.2 |  |  | 1.2 | 38.4 | 43.6 | 37.5 | 40.8 | 44.6 | set partner |  |
| 96 | Magister's Leggings (16687) | 23.6 |  |  | 0.9 | 24.4 | 37.8 | 21.8 | 28.3 | 31.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Leggings (16699) | 21.7 |  |  | 0.9 | 22.6 | 27.5 | 21.8 | 24.2 | 28.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Skirt (16694) | 20.3 |  |  | 0.9 | 21.1 | 25.2 | 20.5 | 22.6 | 26.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 54.8 |  |  | 9.6 | 64.4 | 86.1 | 62.8 | 71.3 | 81.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 57.9 |  |  |  | 57.9 | 84.8 | 55.1 | 66.2 | 77.4 | top |  |
| 3 | Grovekeeper Treads (273899) | 48.0 |  |  | 9.6 | 57.6 | 76.5 | 56.2 | 63.7 | 72.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 61.7 |  |  |  | 61.7 | 71.5 | 58.8 | 62.0 | 73.8 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 62.2 |  |  |  | 62.2 | 69.9 | 59.5 | 59.8 | 73.6 | top |  |
| 6 | Drudge Boots (21532) | 59.4 |  |  |  | 59.4 | 68.2 | 56.8 | 59.6 | 71.7 | top |  |
| 7 | Foreststalker Treads (278480) | 58.5 |  |  |  | 58.5 | 68.5 | 55.8 | 59.8 | 70.8 | top |  |
| 8 | Grovekeeper Sandals (280996) | 58.3 |  |  | 0.6 | 58.8 | 67.2 | 56.0 | 58.0 | 70.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Summitrider Footpads (278274) | 43.2 |  |  |  | 43.2 | 69.0 | 37.9 | 50.8 | 55.6 | top |  |
| 10 | Ash Covered Boots (18716) | 51.3 |  |  |  | 51.3 | 63.1 | 52.1 | 52.8 | 66.6 | top, guide |  |
| 11 | Grovewalker Treads (278211) | 50.8 |  |  |  | 50.8 | 64.9 | 46.5 | 51.8 | 58.6 | top |  |
| 12 | Feralheart Treads (226803) | 49.7 |  |  | 1.2 | 50.9 | 61.8 | 49.3 | 53.4 | 64.8 | top, guide |  |
| 13 | Grovekeeper Sandals (273891) | 50.7 |  |  | 0.6 | 51.3 | 58.5 | 48.9 | 50.6 | 61.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Boots of Ferocity (22472) | 47.2 |  |  |  | 47.2 | 57.7 | 46.8 | 49.3 | 59.2 | top, guide |  |
| 15 | Grovekeeper Stompers (281002) | 39.4 |  |  | 2.8 | 42.2 | 58.3 | 39.1 | 47.3 | 51.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Defiler's Leather Boots (20186) | 46.0 |  |  | 2.0 | 48.0 | 54.8 | 46.0 | 48.8 | 57.6 | top |  |
| 17 | Shadowcraft Boots (16711) | 46.4 |  |  | 1.9 | 48.3 | 57.0 | 45.7 | 47.6 | 57.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Mongoose Boots (18506) | 48.1 |  |  |  | 48.1 | 54.0 | 46.0 | 46.3 | 56.8 | top |  |
| 19 | Dunestalker's Boots (20715) | 47.7 |  |  |  | 47.7 | 53.6 | 45.4 | 46.6 | 56.1 | top |  |
| 20 | Dawn Treaders (19052) | 45.5 |  |  |  | 45.5 | 52.7 | 43.2 | 45.6 | 55.6 | top |  |
| 21 | Swiftwalker Boots (12553) | 46.3 |  |  |  | 46.3 | 51.8 | 44.2 | 44.7 | 54.3 | top |  |
| 22 | Feralheart Walkers (226794) | 43.8 |  |  | 1.2 | 45.0 | 51.2 | 43.0 | 45.4 | 53.1 | top |  |
| 24 | Grovekeeper Stompers (273887) | 34.8 |  |  | 2.8 | 37.6 | 51.9 | 34.8 | 42.1 | 46.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Defiler's Lizardhide Boots (20167) | 42.4 |  |  | 0.5 | 42.8 | 49.4 | 41.0 | 44.2 | 51.7 | set partner |  |
| 36 | Cadaverous Walkers (14641) | 36.6 |  |  | 1.9 | 38.5 | 44.7 | 36.9 | 41.2 | 47.1 | guide |  |
| 48 | Grovekeeper Boots (280967) | 35.6 |  |  | 0.1 | 35.7 | 41.7 | 34.8 | 38.2 | 43.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Defias Enforcer's Prowlers (287021) | 31.2 |  |  |  | 31.2 | 36.1 | 29.7 | 33.2 | 37.9 | unvalued: set not in the sim |  |
| 63 | Grovekeeper Boots (273895) | 31.3 |  |  | 0.1 | 31.4 | 36.7 | 30.6 | 33.6 | 37.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 66 | Feralheart Galoshes (226774) | 29.9 |  |  | 1.2 | 31.1 | 35.6 | 30.4 | 33.0 | 36.2 | set partner |  |
| 68 | Feralheart Sandals (226781) | 29.5 |  |  | 1.2 | 30.8 | 34.9 | 30.0 | 32.8 | 36.1 | set partner |  |
| 74 | Wildheart Boots (16715) | 26.7 |  |  | 2.0 | 28.7 | 32.3 | 28.1 | 30.5 | 33.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Sandals (16704) | 19.2 |  |  | 0.9 | 20.0 | 24.9 | 19.2 | 21.6 | 26.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Sandals (16691) | 15.3 |  |  | 0.9 | 16.2 | 19.2 | 15.7 | 17.3 | 20.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Magister's Boots (16682) | 14.5 |  |  | 0.9 | 15.4 | 18.2 | 15.0 | 16.4 | 18.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 13.4 |  |  |  | 13.4 | 16.3 | 12.9 | 14.5 | 17.3 | unvalued: set not in the sim |  |

## finger (38 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 23.4 |  |  |  | 23.4 | 43.7 | 18.7 | 26.2 | 33.8 | top |  |
| 2 | Band of Fallen Ambition (280212) | 23.3 |  |  |  | 23.3 | 42.1 | 18.1 | 25.3 | 29.7 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 20.5 |  |  |  | 20.5 | 38.8 | 19.5 | 25.2 | 35.5 | top, guide |  |
| 4 | The Uncertain Circle (278945) | 26.4 |  |  |  | 26.4 | 38.3 | 22.6 | 25.4 | 36.8 | top |  |
| 5 | Watcher's Signet of Vigilance (275980) | 19.6 |  |  |  | 19.6 | 37.4 | 18.6 | 24.2 | 33.9 | top |  |
| 6 | Nordrassil's Ward (279518) | 23.1 |  |  |  | 23.1 | 35.0 | 24.1 | 26.7 | 35.8 | top, current | yes |
| 7 | Cutthroat's Signet (272408) | 20.2 |  |  |  | 20.2 | 34.2 | 16.7 | 21.1 | 27.8 | top, current | yes |
| 8 | Tracker's Signet of Vigilance (275975) | 17.5 |  |  |  | 17.5 | 34.0 | 16.4 | 21.7 | 30.4 | top |  |
| 9 | Ring of Root and Star (278506) | 16.8 |  |  |  | 16.8 | 32.0 | 14.3 | 20.5 | 28.1 | top |  |
| 10 | Initiate's Signet of Vigilance (275971) | 14.5 |  |  |  | 14.5 | 29.2 | 13.3 | 18.2 | 25.3 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 14.6 |  |  |  | 14.6 | 28.9 | 11.1 | 18.0 | 21.8 | top |  |
| 12 | Drakeclaw Band of Eluding (10795, suffix 1769) | 19.2 |  |  |  | 19.2 | 27.4 | 21.5 | 19.8 | 28.5 | top |  |
| 13 | Don Julio's Band (19325) | 13.7 |  |  |  | 13.7 | 28.5 | 10.5 | 18.9 | 19.8 | top, guide |  |
| 14 | Ring of Awareness (272409) | 17.3 |  |  |  | 17.3 | 27.7 | 18.9 | 20.2 | 27.4 | top, guide |  |
| 15 | Watcher's Signet of Ferocity (275976) | 13.6 |  |  |  | 13.6 | 27.6 | 10.2 | 17.0 | 20.5 | top |  |
| 16 | Ring of Last Light (278311) | 14.6 |  |  |  | 14.6 | 27.5 | 11.6 | 19.2 | 20.2 | top |  |
| 17 | Basaltus' Seal (278269) | 16.5 |  |  |  | 16.5 | 25.5 | 17.0 | 18.9 | 26.0 | top |  |
| 18 | Signet of Darkhallow (278981) | 9.5 |  |  |  | 9.5 | 25.7 | 6.4 | 12.1 | 15.0 | top |  |
| 19 | Tracker's Signet of Ferocity (275972) | 11.9 |  |  |  | 11.9 | 25.3 | 8.7 | 15.2 | 18.1 | top |  |
| 20 | Tarnished Elven Ring (18500) | 13.4 |  |  |  | 13.4 | 25.1 | 10.7 | 14.9 | 17.7 | top |  |
| 22 | Band of the Steadfast Hero (22331) | 15.7 |  |  |  | 15.7 | 24.7 | 16.7 | 18.1 | 24.9 | top, guide |  |
| 23 | Myrmidon's Signet (2246) | 17.4 |  |  |  | 17.4 | 22.8 | 15.8 | 17.3 | 24.5 | top |  |
| 25 | Ezra's Seal of Authenticity (276396) | 15.3 |  |  |  | 15.3 | 22.9 | 16.0 | 17.1 | 24.0 | top |  |
| 27 | Innervating Band (18701) | 17.9 |  |  |  | 17.9 | 21.9 | 16.6 | 16.0 | 23.6 | top |  |
| 29 | Prismatic Band of Eluding (12017, suffix 1772) | 15.5 |  |  |  | 15.5 | 20.4 | 16.7 | 14.9 | 22.1 | top |  |
| 30 | Legionnaire's Band (19510) | 17.2 |  |  |  | 17.2 | 20.9 | 15.6 | 15.9 | 21.9 | top |  |
| 32 | Ring of Demonic Potency (18315) | 12.7 |  |  |  | 12.7 | 21.1 | 14.2 | 15.1 | 21.3 | guide |  |
| 34 | Jungle Ring of Eluding (12016, suffix 1771) | 14.6 |  |  |  | 14.6 | 19.4 | 15.8 | 14.2 | 21.0 | top |  |
| 36 | Magma Forged Band (22255) | 16.2 |  |  |  | 16.2 | 19.6 | 14.9 | 14.7 | 20.7 | top |  |
| 37 | Nighthunt Signet (278547) | 15.8 |  |  |  | 15.8 | 20.2 | 14.4 | 14.8 | 20.6 | top |  |
| 39 | Dark Iron Ring of Eluding (11945, suffix 1766) | 13.7 |  |  |  | 13.7 | 18.4 | 15.0 | 13.4 | 19.9 | top |  |
| 40 | Arctic Ring of Eluding (12014, suffix 1766) | 13.7 |  |  |  | 13.7 | 18.4 | 15.0 | 13.4 | 19.9 | top |  |
| 42 | Band of Flesh (13373) | 13.5 |  |  |  | 13.5 | 18.2 | 12.4 | 14.2 | 19.8 | guide |  |
| 48 | Naglering (11669) | 12.9 | -2.6 |  |  | 10.3 | 17.2 | 11.1 | 12.5 | 17.8 | guide |  |
| 53 | Ouroboros Ring (260216) | 12.1 |  |  |  | 12.1 | 16.0 | 11.2 | 13.5 | 17.3 | guide |  |
| 68 | Thrall's Resolve (12544) | 11.1 |  |  |  | 11.1 | 13.7 | 10.4 | 12.5 | 14.6 | guide |  |
| 71 | Ring of Protection (15855) | 10.3 |  |  |  | 10.3 | 13.2 | 9.7 | 11.8 | 14.5 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (67 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 39.6 |  |  | 39.6 | 39.6 | 39.6 | 39.6 | 39.6 | top, current | yes |
| 2 | Seed of Eternity (278208) | 16.2 |  |  |  | 16.2 | 27.1 | 18.4 | 19.3 | 27.0 | top |  |
| 3 | Defender's Grip Stabilizer (272440) | 15.0 |  |  |  | 15.0 | 26.1 | 18.4 | 18.3 | 24.6 | top, guide |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 14.6 |  |  |  | 14.6 | 22.2 | 18.1 | 16.3 | 24.5 | top, guide: unmodelled use |  |
| 5 | Darkmoon Card: Heroism (19287) | 0.0 | 23.5 |  |  | 23.5 | 23.5 | 23.5 | 23.5 | 23.5 | top, current | yes |
| 6 | Everlook Pathcarver (274759) | 1.0 | 20.5 |  |  | 21.5 | 21.9 | 21.9 | 21.7 | 22.0 | top |  |
| 7 | Infernal Lasso (219345) | 0.2 | 20.6 |  |  | 20.8 | 20.9 | 20.8 | 20.7 | 20.6 | top |  |
| 8 | Everlook Delivery Bot (274760) | 0.0 | 18.7 |  |  | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | top |  |
| 9 | Prism of Duality (278304) | 4.4 |  |  |  | 4.4 | 16.8 | 1.7 | 7.6 | 7.4 | top |  |
| 10 | Eye of the Beast (13968) | 3.5 | 11.0 |  |  | 14.5 | 16.4 | 14.3 | 16.5 | 14.8 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 3.2 | 5.1 |  |  | 8.3 | 16.2 | 5.7 | 10.1 | 11.6 | top, guide |  |
| 12 | The Lion Horn of Stormwind (14557) | 9.2 |  |  |  | 9.2 | 16.0 | 11.3 | 11.3 | 15.1 | top, guide |  |
| 13 | Onyxia Blood Talisman (18406) | 9.4 |  |  |  | 9.4 | 16.0 | 11.3 | 11.7 | 15.1 | top |  |
| 14 | The Hanging Thread (278939) | 11.6 |  |  |  | 11.6 | 15.5 | 10.8 | 12.8 | 16.0 | top |  |
| 15 | Smolderweb's Eye (13213) | 3.9 |  |  |  | 3.9 | 14.4 | 1.8 | 6.6 | 6.5 | top |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | top |  |
| 17 | Smotts' Compass (4130) | 7.3 |  |  |  | 7.3 | 11.1 | 9.0 | 8.2 | 12.2 | top |  |
| 18 | Mark of Tyranny (13966) | 7.3 |  |  |  | 7.3 | 11.1 | 9.0 | 8.2 | 12.2 | top, guide |  |
| 19 | Frostwolf Insignia Rank 3 (17906) | 7.3 |  |  |  | 7.3 | 11.1 | 9.0 | 8.2 | 12.2 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 4 (17907) | 7.3 |  |  |  | 7.3 | 11.1 | 9.0 | 8.2 | 12.2 | top, unvalued: unmodelled use |  |
| 21 | Frostwolf Insignia Rank 5 (17908) | 7.3 |  |  |  | 7.3 | 11.1 | 9.0 | 8.2 | 12.2 | top, unvalued: unmodelled use |  |
| 22 | Arena Grand Master (19024) | 7.3 |  |  |  | 7.3 | 11.1 | 9.0 | 8.2 | 12.2 | top, unvalued: unmodelled use |  |
| 23 | Demon's Blood (10779) | 7.7 |  |  |  | 7.7 | 12.1 | 8.9 | 9.3 | 11.6 | top |  |
| 24 | Fingerbreaker Stamp (276743) | 6.9 |  |  |  | 6.9 | 12.0 | 8.5 | 8.4 | 11.4 | top |  |
| 25 | Rune of the Guard Captain (19120) | 4.4 |  |  |  | 4.4 | 11.9 | 2.5 | 6.2 | 6.1 | top |  |
| 26 | Blackhand's Breadth (13965) | 3.5 | 6.4 |  |  | 9.9 | 11.7 | 9.7 | 11.8 | 10.2 | top |  |
| 27 | Golden Banana (270226) | 0.0 | 11.8 |  |  | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | top |  |
| 30 | Defiler's Talisman (20072) | 5.6 |  |  |  | 5.6 | 8.5 | 5.1 | 6.3 | 9.7 | guide: unmodelled use |  |
| 31 | Heart of Wyrmthalak (22321) | 0.1 | 9.3 |  |  | 9.3 | 9.3 | 9.3 | 9.5 | 9.3 | top, guide |  |
| 32 | Force of Will (11810) | 4.6 | 0.8 |  |  | 5.5 | 8.9 | 6.5 | 6.5 | 8.4 | guide |  |
| 34 | Hand of Justice (11815) | 1.6 | 6.9 |  |  | 8.5 | 8.7 | 8.2 | 8.5 | 8.5 | top, guide |  |
| 35 | Darkmoon Card: Maelstrom (19289) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | top, guide |  |
| 36 | Flamebreak Talisman (280071) | 0.1 | 8.3 |  |  | 8.4 | 8.3 | 8.3 | 8.6 | 8.3 | top |  |
| 39 | Defiler's Talisman (21115) | 4.6 |  |  |  | 4.6 | 7.1 | 4.2 | 5.2 | 8.0 | unvalued: unmodelled use |  |
| 42 | Cannonball Runner (13382) | 1.8 |  |  |  | 1.8 | 7.0 | 0.7 | 3.2 | 3.1 | guide: unmodelled use |  |
| 45 | Ultra-Flash Shadow Reflector (18639) | 4.0 |  |  |  | 4.0 | 5.5 | 4.3 | 4.9 | 5.4 | unvalued: unmodelled use |  |
| 53 | Vigilance Charm (18370) | 2.9 |  |  |  | 2.9 | 3.2 | 2.4 | 2.8 | 2.9 | guide |  |
| 55 | Mark of the Chosen (17774) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | guide |  |
| 57 | Smoking Heart of the Mountain (11811) | 1.8 |  |  |  | 1.8 | 2.4 | 2.0 | 2.2 | 2.4 | guide |  |
| 58 | Bolt's Charged Eyeball (280032) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.8 | 0.8 | 0.7 | 0.9 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.3 | 0.0 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 81 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 82 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 113 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (60 of 891 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 9.2 | 68.4 |  |  | 77.6 | 78.7 | 76.5 | 76.7 | 78.5 | top, top two-hand, guide |  |
| 2 | Sorlandris, Branch of a Thousand Shapes (278477) | 36.5 |  |  |  | 36.5 | 45.5 | 33.4 | 33.6 | 47.5 | top, top two-hand, current |  |
| 3 | Unyielding Maul (18531) | 29.4 |  |  |  | 29.4 | 43.6 | 31.4 | 34.7 | 44.4 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 28.5 |  |  |  | 28.5 | 42.7 | 28.4 | 32.1 | 44.2 | top, top two-hand |  |
| 5 | Impervious Giant (11921) | 18.6 |  |  |  | 18.6 | 36.2 | 15.2 | 25.4 | 27.8 | top, top two-hand, guide |  |
| 6 | Worldspine Maul (278427) | 25.2 |  |  |  | 25.2 | 35.8 | 22.7 | 28.8 | 36.1 | top, top two-hand |  |
| 7 | Soulrip Staff (278229) | 22.3 |  |  |  | 22.3 | 35.1 | 20.8 | 27.1 | 31.0 | top, top two-hand |  |
| 8 | Fierce Mauler of Agility (15266, suffix 369) | 24.6 |  |  |  | 24.6 | 28.0 | 23.0 | 20.3 | 29.5 | top, top two-hand |  |
| 8 | Fierce Mauler of the Monkey (15266, suffix 635) | 24.8 |  |  |  | 24.8 | 31.4 | 22.9 | 23.0 | 34.1 | top, top two-hand |  |
| 9 | Brutehammer of Agility (15267, suffix 370) | 25.5 |  |  |  | 25.5 | 29.1 | 23.8 | 21.1 | 30.5 | top, top two-hand |  |
| 9 | Brutehammer of the Monkey (15267, suffix 635) | 24.8 |  |  |  | 24.8 | 31.4 | 22.9 | 23.0 | 34.1 | top, top two-hand |  |
| 10 | Ironbark Staff (20220) | 22.3 |  |  |  | 22.3 | 32.9 | 21.1 | 27.4 | 28.7 | top, top two-hand |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 15.1 |  |  |  | 15.1 | 32.5 | 12.0 | 18.5 | 23.7 | top, top two-hand |  |
| 12 | Painbringer of the Monkey (15265, suffix 632) | 23.4 |  |  |  | 23.4 | 29.7 | 21.7 | 21.7 | 32.2 | top, top two-hand |  |
| 13 | Magus Long Staff of the Monkey (15276, suffix 632) | 23.4 |  |  |  | 23.4 | 29.7 | 21.7 | 21.7 | 32.2 | top, top two-hand |  |
| 14 | Solstice Staff of Agility (15278, suffix 368) | 23.7 |  |  |  | 23.7 | 27.0 | 22.1 | 19.6 | 28.4 | top, top two-hand |  |
| 14 | Solstice Staff of the Monkey (15278, suffix 632) | 23.4 |  |  |  | 23.4 | 29.7 | 21.7 | 21.7 | 32.2 | top, top two-hand |  |
| 15 | Abysswalker Greathammer (280206) | 19.4 | 3.8 |  |  | 23.2 | 30.1 | 21.0 | 24.6 | 31.8 | top, top two-hand |  |
| 16 | Greenhammer (279261) | 16.6 |  |  |  | 16.6 | 30.8 | 13.3 | 18.7 | 24.5 | top one-hand, top, guide |  |
| 17 | Backbreaker of Agility (15264, suffix 366) | 21.9 |  |  |  | 21.9 | 24.9 | 20.4 | 18.1 | 26.2 | top |  |
| 17 | Backbreaker of the Monkey (15264, suffix 629) | 22.0 |  |  |  | 22.0 | 27.9 | 20.4 | 20.4 | 30.3 | top |  |
| 18 | Gallowsbough (278664) | 17.8 |  |  |  | 17.8 | 28.7 | 16.6 | 21.7 | 25.6 | top |  |
| 19 | The Unstoppable Force (19323) | 20.1 |  |  |  | 20.1 | 28.5 | 18.2 | 25.0 | 26.5 | top, top two-hand, guide: unmodelled chance on hit |  |
| 20 | Diviner Long Staff of the Monkey (15274, suffix 626) | 20.6 |  |  |  | 20.6 | 26.2 | 19.1 | 19.2 | 28.4 | top |  |
| 21 | Thaumaturgist Staff of Agility (15275, suffix 365) | 21.0 |  |  |  | 21.0 | 23.9 | 19.6 | 17.3 | 25.1 | top |  |
| 21 | Thaumaturgist Staff of the Monkey (15275, suffix 626) | 20.6 |  |  |  | 20.6 | 26.2 | 19.1 | 19.2 | 28.4 | top |  |
| 22 | Enchanted Battlehammer (12776) | 7.6 |  |  |  | 7.6 | 28.3 | 3.2 | 13.1 | 12.5 | top |  |
| 23 | Stormwraith's Talon (278220) | 15.5 |  |  |  | 15.5 | 27.8 | 12.0 | 18.0 | 23.8 | top one-hand |  |
| 24 | Parallax (278671) | 18.3 |  |  |  | 18.3 | 27.1 | 18.5 | 24.2 | 27.5 | top |  |
| 25 | Royal Mallet of Agility (15263, suffix 363) | 19.2 |  |  |  | 19.2 | 21.8 | 17.9 | 15.8 | 22.9 | top |  |
| 25 | Royal Mallet of the Monkey (15263, suffix 623) | 19.3 |  |  |  | 19.3 | 24.4 | 17.8 | 17.9 | 26.5 | top |  |
| 26 | Secare'alas, Edge of Shattering Skies (278461) | 8.5 | 2.6 |  |  | 11.1 | 26.5 | 7.9 | 15.1 | 17.0 | top one-hand |  |
| 27 | Dream's Divide (279513) | 10.9 |  |  |  | 10.9 | 25.6 | 8.2 | 13.5 | 15.8 | top one-hand |  |
| 29 | Wild Malleus (260215) | 19.3 |  |  |  | 19.3 | 24.0 | 17.6 | 18.3 | 25.4 | top |  |
| 30 | Hammer of Thundering Hooves (280018) | 18.3 |  |  |  | 18.3 | 25.0 | 16.3 | 21.2 | 24.4 | top |  |
| 31 | Ironfoe (11684) | 0.0 | 24.9 |  |  | 24.9 | 24.9 | 24.9 | 24.9 | 24.9 | top, top one-hand |  |
| 34 | Shadowblade (2163) | 8.3 | 4.9 |  |  | 13.1 | 24.1 | 10.6 | 15.0 | 16.5 | top one-hand |  |
| 35 | Mastersmith's Hammer (18048) | 9.9 |  |  |  | 9.9 | 23.7 | 7.3 | 12.6 | 14.8 | top one-hand |  |
| 36 | Bandalar's Grasp (278209) | 9.1 |  |  |  | 9.1 | 23.5 | 6.4 | 11.6 | 12.5 | top one-hand |  |
| 43 | Edge of Obsession (278670) | 15.6 |  |  |  | 15.6 | 18.8 | 14.4 | 13.7 | 20.1 | top one-hand |  |
| 44 | Scarlet Kris (5267) | 13.8 |  |  |  | 13.8 | 17.5 | 12.7 | 12.8 | 19.0 | top one-hand |  |
| 46 | Scout's Blade (19542) | 14.2 |  |  |  | 14.2 | 17.0 | 13.2 | 12.4 | 18.2 | top one-hand |  |
| 47 | Bagh Nakh (250618) | 14.2 |  |  |  | 14.2 | 17.0 | 13.2 | 12.4 | 18.2 | top one-hand |  |
| 53 | Spire of the Stoneshaper (12532) | 10.8 |  |  |  | 10.8 | 17.3 | 10.0 | 11.4 | 16.7 | unvalued: unmodelled use |  |
| 60 | Scout's Blade (19543) | 12.4 |  |  |  | 12.4 | 15.0 | 11.5 | 10.9 | 16.0 | top one-hand |  |
| 62 | Dire Nail of Agility (10828, suffix 173) | 12.0 |  |  |  | 12.0 | 13.8 | 11.3 | 10.3 | 14.4 | top one-hand |  |
| 65 | Lefty's Brass Knuckle (22317) | 13.2 |  |  |  | 13.2 | 15.0 | 12.1 | 11.3 | 15.4 | top one-hand |  |
| 121 | Fist of Stone (17733) | 5.1 |  |  |  | 5.1 | 7.8 | 4.7 | 5.8 | 8.8 | unvalued: unmodelled chance on hit |  |
| 153 | Enchanted Azsharite Felbane Staff (10698) | 5.2 |  |  |  | 5.2 | 5.8 | 4.4 | 5.1 | 5.2 | unvalued: unmodelled use |  |
| 164 | Hammer of the Titans (12796) | 4.3 |  |  |  | 4.3 | 4.8 | 3.6 | 4.3 | 4.3 | unvalued: unmodelled chance on hit |  |
| 166 | Eskhandar's Right Claw (18203) | 0.0 | 2.9 |  | 1.7 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | set partner |  |
| 172 | Fist of the Damned (10804) | 2.3 |  |  |  | 2.3 | 4.0 | 2.8 | 2.8 | 3.8 | unvalued: unmodelled chance on hit |  |
| 191 | Enchanted Azsharite Felbane Dagger (10697) | 2.3 |  |  |  | 2.3 | 2.6 | 2.0 | 2.3 | 2.3 | unvalued: unmodelled use |  |
| 201 | Fist of Stone (17943) | 1.6 |  |  |  | 1.6 | 1.8 | 1.6 | 1.9 | 1.9 | unvalued: unmodelled chance on hit |  |
| 214 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 218 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 222 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (39 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 15.1 |  |  |  | 15.1 | 19.2 | 14.0 | 14.1 | 20.8 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 15.1 |  |  |  | 15.1 | 19.2 | 14.0 | 14.1 | 20.8 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 15.1 |  |  |  | 15.1 | 19.2 | 14.0 | 14.1 | 20.8 | top |  |
| 4 | Elegant Scepter of Agility (15940, suffix 267) | 13.7 |  |  |  | 13.7 | 15.6 | 12.8 | 11.3 | 16.4 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 13.8 |  |  |  | 13.8 | 17.5 | 12.7 | 12.8 | 19.0 | top |  |
| 5 | Bonecaster's Star of Agility (15986, suffix 267) | 13.7 |  |  |  | 13.7 | 15.6 | 12.8 | 11.3 | 16.4 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 13.8 |  |  |  | 13.8 | 17.5 | 12.7 | 12.8 | 19.0 | top |  |
| 6 | Astral Orb of Agility (15987, suffix 267) | 13.7 |  |  |  | 13.7 | 15.6 | 12.8 | 11.3 | 16.4 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 13.8 |  |  |  | 13.8 | 17.5 | 12.7 | 12.8 | 19.0 | top |  |
| 7 | Resplendent Orb of Agility (15988, suffix 267) | 13.7 |  |  |  | 13.7 | 15.6 | 12.8 | 11.3 | 16.4 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 13.8 |  |  |  | 13.8 | 17.5 | 12.7 | 12.8 | 19.0 | top |  |
| 8 | Tome of Knowledge (13385) | 13.3 |  |  |  | 13.3 | 16.8 | 12.1 | 12.5 | 17.5 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 12.4 |  |  |  | 12.4 | 15.7 | 11.5 | 11.5 | 17.1 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 12.4 |  |  |  | 12.4 | 15.7 | 11.5 | 11.5 | 17.1 | top |  |
| 11 | Mystical Orb of Agility (15938, suffix 212) | 12.8 |  |  |  | 12.8 | 14.5 | 11.9 | 10.5 | 15.3 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 12.4 |  |  |  | 12.4 | 15.7 | 11.5 | 11.5 | 17.1 | top |  |
| 12 | Councillor's Scepter of Agility (15939, suffix 212) | 12.8 |  |  |  | 12.8 | 14.5 | 11.9 | 10.5 | 15.3 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 12.4 |  |  |  | 12.4 | 15.7 | 11.5 | 11.5 | 17.1 | top |  |
| 13 | Opulent Scepter of Agility (15984, suffix 212) | 12.8 |  |  |  | 12.8 | 14.5 | 11.9 | 10.5 | 15.3 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 12.4 |  |  |  | 12.4 | 15.7 | 11.5 | 11.5 | 17.1 | top |  |
| 14 | Arachnidian Branch of Agility (15985, suffix 212) | 12.8 |  |  |  | 12.8 | 14.5 | 11.9 | 10.5 | 15.3 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 12.4 |  |  |  | 12.4 | 15.7 | 11.5 | 11.5 | 17.1 | top |  |
| 15 | Skull of Burning Shadows (13524) | 5.8 |  |  |  | 5.8 | 16.8 | 3.6 | 9.0 | 8.9 | top |  |
| 16 | Gossamer Rod of Agility (7557, suffix 173) | 10.9 |  |  |  | 10.9 | 12.5 | 10.2 | 9.0 | 13.1 | top |  |
| 16 | Gossamer Rod of the Monkey (7557, suffix 605) | 11.0 |  |  |  | 11.0 | 14.0 | 10.2 | 10.2 | 15.2 | top |  |
| 17 | Bloodwoven Rod of Agility (15982, suffix 173) | 10.9 |  |  |  | 10.9 | 12.5 | 10.2 | 9.0 | 13.1 | top |  |
| 17 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 11.0 |  |  |  | 11.0 | 14.0 | 10.2 | 10.2 | 15.2 | top |  |
| 18 | Gaea's Scepter of Agility (15983, suffix 173) | 10.9 |  |  |  | 10.9 | 12.5 | 10.2 | 9.0 | 13.1 | top |  |
| 18 | Gaea's Scepter of the Monkey (15983, suffix 605) | 11.0 |  |  |  | 11.0 | 14.0 | 10.2 | 10.2 | 15.2 | top |  |
| 19 | Tome of the Darkspear Prophecy (272087) | 8.1 |  |  |  | 8.1 | 12.6 | 7.4 | 9.0 | 13.7 | top |  |
| 20 | Scepter of Interminable Focus (22329) | 5.4 |  |  |  | 5.4 | 12.7 | 4.0 | 8.6 | 6.9 | top |  |
| 22 | Despair's End (278405) | 7.2 |  |  |  | 7.2 | 11.5 | 6.6 | 8.0 | 12.2 | top |  |
| 23 | Brightly Glowing Stone (18523) | 6.7 |  |  |  | 6.7 | 10.3 | 6.2 | 7.5 | 11.4 | top |  |
| 25 | Drakestone of the Falcon (10796, suffix 441) | 9.1 |  |  |  | 9.1 | 10.8 | 8.5 | 7.5 | 10.9 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 4.6 |  |  |  | 4.6 | 7.1 | 4.2 | 5.2 | 8.0 | unvalued: unmodelled use |  |
| 33 | Ancient Cornerstone Grimoire (17067) | 4.2 |  |  |  | 4.2 | 7.0 | 3.9 | 4.5 | 6.6 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 3.7 |  |  |  | 3.7 | 6.2 | 3.4 | 4.2 | 6.4 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -13.7 |  |  |  | -13.7 | -15.4 | -12.8 | -11.3 | -16.4 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

