# Shortlist: druid_bear_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d72f145851c958256033`, in 4m35s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 3.7% (below 8% hit), Defense 414.0 (below 440 Defense).

Final set: hit 6.8% (below 8% hit), Defense 414.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 11.0885, Expertise 5.5326, Dodge 4.2990, MeleeHaste 3.1856, Crit 2.0852, Defense 1.0937
- below 8% hit: Hit 13.4324, Expertise 10.9606, Dodge 7.3989, Crit 4.8790, MeleeHaste 2.2082, Defense 1.3510
- above 8% hit: Dodge 5.6626, Expertise -5.2388, MeleeHaste 1.8165, Defense 1.4294, Hit 1.0364, Crit -0.9717
- below 440 Defense: Hit 11.5015, Expertise 3.5359, Dodge 2.4245, Crit 2.3043, MeleeHaste 2.2056, Defense 0.9454
- above 440 Defense: Hit 14.4937, Dodge 7.1196, Expertise 6.4215, Crit 4.1116, MeleeHaste 3.9009, Defense 1.3935

## head (40 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 81.9 |  |  | 16.0 | 98.0 | 103.0 | 98.8 | 92.7 | 103.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Hood of Fractured Halls (278972) | 80.3 |  |  |  | 80.3 | 90.5 | 55.6 | 76.9 | 95.6 | top |  |
| 3 | Roostkeeper's Visage (278273) | 89.2 |  |  |  | 89.2 | 95.1 | 78.1 | 84.5 | 93.2 | top |  |
| 4 | Mask of the Dreadmother (278936) | 77.9 |  |  |  | 77.9 | 83.8 | 74.2 | 73.6 | 88.6 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 71.7 |  |  |  | 71.7 | 87.5 | 48.1 | 65.6 | 84.8 | top |  |
| 6 | Mask of Festering Madness (278237) | 70.0 |  |  |  | 70.0 | 81.9 | 49.4 | 65.3 | 87.1 | top |  |
| 7 | Feralheart Faceguard (226801) | 72.0 |  |  | 0.8 | 72.9 | 76.0 | 67.5 | 70.2 | 80.6 | top, guide |  |
| 8 | Outlaw's Collar (279253) | 65.3 |  |  |  | 65.3 | 75.2 | 53.6 | 62.1 | 79.4 | top, guide |  |
| 9 | Mask of the Unforgiven (13404) | 68.9 |  |  |  | 68.9 | 78.2 | 46.1 | 68.2 | 77.9 | top, guide |  |
| 10 | Starsong Circlet (278457) | 72.2 |  |  |  | 72.2 | 77.0 | 52.0 | 72.1 | 77.2 | top |  |
| 11 | Warbear Helm (252485) | 67.7 |  |  |  | 67.7 | 70.5 | 60.4 | 65.2 | 76.3 | top, guide |  |
| 12 | Grovekeeper Cowl (280998) | 68.6 |  |  | 4.1 | 72.6 | 74.5 | 60.1 | 71.9 | 74.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Antlers (280992) | 65.4 |  |  | 1.2 | 66.6 | 70.5 | 59.6 | 62.9 | 73.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Tattered Leather Hood (18698) | 60.4 |  |  |  | 60.4 | 65.1 | 45.9 | 58.9 | 69.0 | top, guide |  |
| 15 | Feralheart Cap (226792) | 55.9 |  |  | 0.8 | 56.8 | 64.4 | 47.5 | 53.9 | 66.6 | top |  |
| 16 | Bone Ring Helm (14539) | 61.5 |  |  |  | 61.5 | 63.0 | 58.7 | 60.0 | 66.0 | top, guide |  |
| 17 | Shadowcraft Cap (16707) | 51.1 |  |  | 2.2 | 53.3 | 59.3 | 46.7 | 49.6 | 63.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Eye of Rend (12587) | 57.8 |  |  |  | 57.8 | 62.9 | 45.1 | 57.5 | 61.9 | top |  |
| 19 | Ghostshroud (11925) | 50.4 |  |  |  | 50.4 | 56.6 | 43.6 | 46.8 | 60.0 | top |  |
| 20 | Stormrage Cover (16900) | 57.4 |  |  |  | 57.4 | 59.3 | 55.0 | 57.0 | 56.0 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Scarlet Executioner's Guise (284086) | 54.4 |  |  |  | 54.4 | 58.8 | 36.6 | 53.5 | 57.0 | top |  |
| 22 | Cowl of Winter's Grace (278313) | 55.7 |  |  |  | 55.7 | 58.5 | 50.5 | 55.6 | 56.8 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 52.9 |  |  |  | 52.9 | 57.6 | 39.0 | 50.4 | 53.9 | guide: set not in the sim |  |
| 24 | Horns of Varrox (280076) | 55.9 |  |  |  | 55.9 | 56.9 | 51.4 | 55.0 | 56.1 | top |  |
| 26 | Supreme Crown of the Champion (15439, suffix 990575) | 54.5 |  |  |  | 54.5 | 55.5 | 53.5 | 53.0 | 56.1 | top |  |
| 27 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 54.1 |  |  |  | 54.1 | 55.1 | 53.1 | 52.6 | 55.7 | top |  |
| 28 | Mighty Helmet of the Champion (10150, suffix 990575) | 53.9 |  |  |  | 53.9 | 54.9 | 52.9 | 52.4 | 55.5 | top |  |
| 29 | Grand Crown of the Champion (15193, suffix 990575) | 53.9 |  |  |  | 53.9 | 54.9 | 52.9 | 52.4 | 55.5 | top |  |
| 32 | Nightshade Helmet of the Champion (10226, suffix 990575) | 53.5 |  |  |  | 53.5 | 54.4 | 52.5 | 52.0 | 55.2 | top |  |
| 33 | Grovekeeper Cover (280977) | 55.0 |  |  |  | 55.0 | 54.8 | 52.6 | 53.7 | 52.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Peerless Headband of the Champion (15430, suffix 990543) | 52.2 |  |  |  | 52.2 | 53.2 | 51.4 | 50.8 | 53.9 | top |  |
| 36 | Feralheart Headdress (226786) | 46.4 |  |  | 0.8 | 47.2 | 50.4 | 42.5 | 46.9 | 47.7 | set partner |  |
| 39 | Feralheart Cowl (226773) | 45.5 |  |  | 0.8 | 46.4 | 49.7 | 41.7 | 46.0 | 46.7 | set partner |  |
| 57 | Wildheart Cowl (16720) | 39.6 |  |  | 2.2 | 41.8 | 42.5 | 40.1 | 41.1 | 40.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mask (16698) | 27.1 |  |  | 0.8 | 28.0 | 27.7 | 27.0 | 28.4 | 28.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Crown (16693) | 25.5 |  |  | 0.8 | 26.3 | 26.2 | 25.5 | 26.6 | 26.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Band (13390) | 22.8 |  |  | 1.6 | 24.4 | 24.5 | 23.7 | 24.6 | 24.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 110 | Magister's Crown (16686) | 23.0 |  |  | 0.8 | 23.8 | 24.0 | 23.3 | 24.1 | 23.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 13.0 |  |  |  | 13.0 | 13.6 | 12.6 | 12.3 | 11.4 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (37 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 28.8 |  |  |  | 28.8 | 35.4 | 9.7 | 28.1 | 42.0 | top | yes |
| 2 | Horn of Ve'han (275736) | 28.2 |  |  |  | 28.2 | 31.8 | 16.2 | 28.4 | 35.5 | top, guide |  |
| 3 | Gorget of Remorse (278475) | 29.5 |  |  |  | 29.5 | 35.1 | 10.5 | 28.0 | 34.9 | top |  |
| 4 | Oath of Elune (278538) | 27.7 |  |  |  | 27.7 | 30.4 | 29.0 | 25.8 | 34.8 | top |  |
| 5 | Great Bear's Mark (278323) | 28.7 |  |  |  | 28.7 | 33.9 | 17.7 | 26.6 | 33.8 | top |  |
| 6 | Skywarden Pendant (278298) | 19.2 |  |  |  | 19.2 | 26.5 | 4.7 | 18.0 | 31.2 | top |  |
| 7 | Onyxia Tooth Pendant (18404) | 20.9 |  |  |  | 20.9 | 28.4 | 5.8 | 20.4 | 30.8 | top |  |
| 8 | Locket of Forbidden Love (279498) | 18.6 |  |  |  | 18.6 | 30.5 | 0.6 | 15.8 | 29.1 | top |  |
| 9 | Everstaring Abomination Eye (284097) | 21.9 |  |  |  | 21.9 | 23.2 | 11.1 | 22.9 | 27.0 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 15.0 |  |  |  | 15.0 | 19.8 | 9.8 | 12.5 | 26.8 | top, current |  |
| 11 | Beads of Ogre Might (22150) | 21.0 |  |  |  | 21.0 | 22.5 | 9.6 | 21.7 | 25.8 | top, guide |  |
| 12 | Star of Mystaria (12103) | 20.2 |  |  |  | 20.2 | 22.8 | 6.9 | 21.2 | 25.7 | top |  |
| 13 | Artifact Seeker's Pendant (277202) | 16.2 |  |  |  | 16.2 | 17.4 | 13.1 | 15.6 | 22.7 | top |  |
| 14 | Nacreous Shell Necklace (22403) | 16.9 |  |  |  | 16.9 | 18.8 | 6.6 | 17.8 | 21.4 | top |  |
| 15 | Pendant of Celerity (22340) | 12.7 |  |  |  | 12.7 | 18.1 | 0.6 | 11.5 | 21.3 | top |  |
| 16 | Talisman of Evasion (13177) | 12.1 |  |  |  | 12.1 | 19.3 | 13.9 | 8.1 | 20.9 | top, guide |  |
| 17 | Eskhandar's Collar (18205) | 15.8 |  |  | 0.9 | 16.7 | 18.3 | 12.1 | 17.4 | 20.8 | top |  |
| 18 | Riptide Pendant (278933) | 16.6 |  |  |  | 16.6 | 18.2 | 11.6 | 17.2 | 20.8 | top |  |
| 19 | Medallion of Grand Marshal Morris (13091) | 16.8 |  |  |  | 16.8 | 18.8 | 19.7 | 15.6 | 20.7 | top, guide |  |
| 20 | Verek's Collar (11755) | 15.6 |  |  |  | 15.6 | 18.8 | 17.1 | 13.6 | 20.5 | top |  |
| 21 | Mark of Captivity (287024) | 17.2 |  |  |  | 17.2 | 17.4 | 17.6 | 16.9 | 20.5 | top |  |
| 22 | Sentimental Locket (276740) | 16.4 |  |  |  | 16.4 | 19.7 | 5.3 | 16.7 | 20.4 | top |  |
| 23 | Whisperchain Amulet (278453) | 16.0 |  |  |  | 16.0 | 19.0 | 11.5 | 16.7 | 20.0 | top |  |
| 24 | Evil Eye Pendant (18381) | 10.0 |  |  |  | 10.0 | 16.5 | 9.4 | 6.7 | 20.0 | guide |  |
| 26 | Prismatic Pendant of the Champion (12048, suffix 990417) | 15.8 |  |  |  | 15.8 | 15.5 | 15.6 | 15.9 | 18.7 | top |  |
| 27 | Abyssal War Beads (20695) | 15.9 |  |  |  | 15.9 | 14.5 | 14.2 | 16.5 | 18.3 | top |  |
| 30 | Frostwolf Legionnaire's Pendant (19095) | 15.5 |  |  |  | 15.5 | 14.1 | 14.0 | 16.2 | 17.9 | top |  |
| 31 | Vermilion Necklace of the Champion (12027, suffix 990421) | 14.6 |  |  |  | 14.6 | 14.4 | 14.5 | 14.6 | 17.3 | top |  |
| 32 | Granite Necklace of the Champion (12036, suffix 990421) | 14.6 |  |  |  | 14.6 | 14.4 | 14.5 | 14.6 | 17.3 | top |  |
| 33 | Jungle Necklace of the Champion (12046, suffix 990421) | 14.6 |  |  |  | 14.6 | 14.4 | 14.5 | 14.6 | 17.3 | top |  |
| 35 | Quicksilver Pendant of the Champion (12026, suffix 990240) | 13.8 |  |  |  | 13.8 | 13.6 | 13.7 | 13.8 | 16.3 | top |  |
| 36 | Obsidian Pendant of the Champion (12035, suffix 990240) | 13.8 |  |  |  | 13.8 | 13.6 | 13.7 | 13.8 | 16.3 | top |  |
| 37 | Swamp Pendant of the Champion (12045, suffix 990240) | 13.8 |  |  |  | 13.8 | 13.6 | 13.7 | 13.8 | 16.3 | top |  |
| 42 | Fire Opal Necklace of the Champion (11946, suffix 990241) | 12.6 |  |  |  | 12.6 | 12.5 | 12.7 | 12.5 | 14.9 | top |  |
| 45 | Marble Necklace of the Champion (12034, suffix 990241) | 12.6 |  |  |  | 12.6 | 12.5 | 12.7 | 12.5 | 14.9 | top |  |
| 46 | Arctic Pendant of the Champion (12044, suffix 990241) | 12.6 |  |  |  | 12.6 | 12.5 | 12.7 | 12.5 | 14.9 | top |  |
| 73 | Lei of Lilies (1315) | 8.3 |  |  |  | 8.3 | 7.5 | 7.7 | 8.8 | 9.6 | unvalued: unmodelled use |  |

## shoulder (39 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 71.0 |  |  | 16.0 | 87.0 | 91.4 | 83.6 | 82.9 | 94.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Doomwarden Spaulders (278987) | 75.9 |  |  |  | 75.9 | 84.1 | 62.1 | 71.4 | 79.6 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 62.0 |  |  | 16.0 | 78.1 | 81.4 | 75.4 | 74.7 | 83.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 68.3 |  |  |  | 68.3 | 73.9 | 66.5 | 64.4 | 77.3 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 59.6 |  |  |  | 59.6 | 67.4 | 43.8 | 55.7 | 70.0 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 58.0 |  |  | 2.7 | 60.7 | 66.1 | 53.6 | 56.9 | 68.9 | top, guide |  |
| 7 | Twin Fang Mantle (278660) | 59.8 |  |  |  | 59.8 | 65.2 | 48.7 | 57.0 | 68.1 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 57.0 |  |  | 2.7 | 59.8 | 63.4 | 54.0 | 57.1 | 65.0 | top |  |
| 9 | Grovekeeper Mantle (280993) | 59.4 |  |  | 1.2 | 60.6 | 63.0 | 55.1 | 57.9 | 64.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Pauldrons (226798) | 56.6 |  |  | 0.8 | 57.5 | 60.9 | 54.4 | 54.7 | 62.5 | top, guide |  |
| 11 | Darkspear Pauldrons (272105) | 46.9 |  |  |  | 46.9 | 58.6 | 36.8 | 41.9 | 60.9 | top, guide |  |
| 12 | Auroral Epaulets (278607) | 53.8 |  |  |  | 53.8 | 60.3 | 31.9 | 53.3 | 57.3 | top |  |
| 13 | Truestrike Shoulders (12927) | 55.7 |  |  |  | 55.7 | 59.4 | 38.2 | 55.3 | 59.3 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 51.8 |  |  | 1.2 | 53.0 | 54.8 | 48.2 | 50.7 | 56.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 49.8 |  |  |  | 49.8 | 52.6 | 44.5 | 47.5 | 55.5 | top |  |
| 16 | Death's Clutch (14503) | 47.3 |  |  |  | 47.3 | 52.1 | 37.2 | 45.2 | 53.1 | top |  |
| 17 | Feralheart Spaulders (226778) | 48.3 |  |  | 0.8 | 49.2 | 52.1 | 37.7 | 48.8 | 50.7 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 39.4 |  |  | 2.2 | 41.7 | 49.5 | 33.8 | 37.4 | 51.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Grovekeeper Shoulderpads (280999) | 47.0 |  |  | 4.1 | 51.0 | 51.5 | 49.2 | 49.5 | 48.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Deepburn Mantle (278946) | 45.0 |  |  |  | 45.0 | 51.3 | 25.6 | 45.4 | 51.5 | top |  |
| 21 | Sunken Spaulders (278442) | 46.4 |  |  |  | 46.4 | 49.7 | 41.7 | 46.0 | 46.7 | top |  |
| 22 | Wyrmtongue Shoulders (13358) | 39.2 |  |  |  | 39.2 | 46.9 | 33.2 | 34.7 | 49.2 | top |  |
| 23 | Feralheart Epaulets (226790) | 43.5 |  |  | 0.8 | 44.4 | 49.2 | 38.7 | 42.1 | 49.2 | set partner |  |
| 25 | Stormshroud Shoulders (15058) | 42.4 |  |  |  | 42.4 | 48.6 | 39.1 | 39.9 | 45.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Grovekeeper Pauldrons (280976) | 47.5 |  |  |  | 47.5 | 47.6 | 45.5 | 46.2 | 44.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 44.9 |  |  |  | 44.9 | 45.8 | 43.8 | 43.7 | 45.5 | top |  |
| 31 | Supreme Shoulders of the Champion (15441, suffix 990458) | 44.9 |  |  |  | 44.9 | 45.8 | 43.8 | 43.7 | 45.5 | top |  |
| 32 | Grovekeeper Shoulderpads (273886) | 41.2 |  |  | 4.1 | 45.2 | 45.7 | 43.6 | 43.9 | 43.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 33 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 43.9 |  |  |  | 43.9 | 43.4 | 41.5 | 43.4 | 43.4 | guide |  |
| 34 | Mighty Spaulders of the Champion (10153, suffix 990374) | 44.4 |  |  |  | 44.4 | 45.2 | 43.4 | 43.1 | 44.9 | top |  |
| 37 | Nightshade Spaulders of the Champion (10228, suffix 990374) | 43.5 |  |  |  | 43.5 | 44.3 | 42.6 | 42.3 | 44.2 | top |  |
| 42 | Grovekeeper Pauldrons (273894) | 41.7 |  |  |  | 41.7 | 41.8 | 39.9 | 40.5 | 39.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Defias Enforcer's Shoulderpads (276741) | 40.4 |  |  |  | 40.4 | 41.6 | 36.2 | 39.8 | 40.8 | unvalued: set not in the sim |  |
| 50 | Feralheart Mantle (226785) | 38.1 |  |  | 0.8 | 38.9 | 39.4 | 37.5 | 38.2 | 37.1 | set partner |  |
| 58 | Wildheart Spaulders (16718) | 33.7 |  |  | 2.2 | 35.9 | 36.6 | 34.8 | 35.3 | 34.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Mantle (16701) | 24.9 |  |  | 0.8 | 25.7 | 25.4 | 24.7 | 26.0 | 26.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Mantle (16689) | 18.2 |  |  | 0.8 | 19.1 | 19.4 | 18.6 | 19.1 | 18.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Mantle (16695) | 16.5 |  |  | 0.8 | 17.4 | 17.9 | 17.1 | 17.3 | 16.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 12.0 |  |  |  | 12.0 | 12.6 | 11.6 | 11.3 | 10.5 | unvalued: set not in the sim |  |

## back (31 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 46.3 |  |  |  | 46.3 | 48.3 | 35.4 | 46.4 | 52.6 | top |  |
| 2 | Omenfur Pelt (278962) | 35.9 |  |  |  | 35.9 | 44.3 | 18.3 | 33.6 | 49.8 | top, guide |  |
| 3 | Cloak of the Verdant Conclave (278446) | 39.6 |  |  |  | 39.6 | 49.6 | 23.0 | 35.2 | 43.6 | top, current | yes |
| 4 | Cloak of the Unerring (278412) | 39.2 |  |  |  | 39.2 | 42.9 | 25.4 | 38.4 | 47.2 | top |  |
| 5 | Eskhandar's Pelt (18204) | 34.5 |  |  | 0.9 | 35.4 | 40.1 | 20.8 | 36.0 | 41.3 | top |  |
| 6 | Stalwart Cloak (272415) | 36.1 |  |  |  | 36.1 | 37.8 | 24.6 | 36.6 | 39.9 | top, guide |  |
| 7 | Howler's Furs (272414) | 32.0 |  |  |  | 32.0 | 33.8 | 20.1 | 32.2 | 35.9 | top, guide |  |
| 8 | Shifting Cloak (18511) | 23.6 |  |  |  | 23.6 | 31.8 | 20.7 | 18.9 | 35.1 | top |  |
| 9 | Astral Veil (278539) | 31.3 |  |  |  | 31.3 | 33.7 | 19.4 | 31.8 | 35.1 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 26.1 |  |  |  | 26.1 | 28.9 | 22.2 | 24.5 | 32.8 | top |  |
| 11 | Redoubt Cloak (18495) | 29.5 |  |  |  | 29.5 | 30.5 | 30.6 | 28.6 | 32.4 | top, guide |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 27.0 |  |  |  | 27.0 | 28.6 | 23.5 | 25.8 | 32.1 | top, guide |  |
| 13 | Drape of the Black Thorn (278215) | 28.8 |  |  |  | 28.8 | 30.7 | 23.6 | 29.1 | 32.0 | top |  |
| 14 | Decayer's Drape (278270) | 27.5 |  |  |  | 27.5 | 30.1 | 16.8 | 27.5 | 31.0 | top |  |
| 15 | Pale Moon Cloak (18734) | 28.7 |  |  |  | 28.7 | 30.0 | 23.4 | 28.8 | 31.0 | top |  |
| 16 | Deathguard's Cloak (20068) | 26.0 |  |  |  | 26.0 | 26.8 | 22.8 | 25.2 | 29.6 | top |  |
| 17 | Predator's Shroud (287044) | 23.8 |  |  |  | 23.8 | 25.8 | 20.5 | 22.6 | 29.5 | top |  |
| 18 | Cloak of the Tidemistress (276737) | 26.9 |  |  |  | 26.9 | 27.4 | 20.6 | 27.2 | 29.2 | top |  |
| 19 | Bloodmoon Cloak (12967) | 26.7 |  |  |  | 26.7 | 26.7 | 26.4 | 26.5 | 29.1 | top |  |
| 20 | Chromatic Cloak (18509) | 23.9 |  |  |  | 23.9 | 29.0 | 19.1 | 23.5 | 26.1 | top |  |
| 21 | The Emperor's New Cape (11930) | 23.5 |  |  |  | 23.5 | 25.1 | 20.6 | 22.5 | 28.7 | top |  |
| 22 | Fel Cape (279269) | 25.8 |  |  |  | 25.8 | 27.8 | 21.4 | 26.1 | 28.6 | top |  |
| 25 | Phantasmal Cloak (18689) | 26.0 |  |  |  | 26.0 | 25.3 | 23.8 | 25.9 | 26.7 | top |  |
| 26 | Horseman's Unyielding Shroud (284100) | 24.5 |  |  |  | 24.5 | 23.6 | 22.4 | 24.5 | 25.7 | top |  |
| 27 | Armswake Cloak (13203) | 24.1 |  |  |  | 24.1 | 23.1 | 22.3 | 24.3 | 25.3 | top |  |
| 31 | Cloak of Warding (18413) | 22.8 |  |  |  | 22.8 | 24.5 | 23.5 | 21.4 | 22.6 | top, guide |  |
| 32 | Cloak of Earth and Sky (279270) | 23.6 |  |  |  | 23.6 | 22.9 | 22.3 | 23.8 | 24.4 | top |  |
| 33 | Master's Cloak of the Champion (10249, suffix 990421) | 22.7 |  |  |  | 22.7 | 22.8 | 22.3 | 22.3 | 24.3 | top |  |
| 34 | Adventurer's Cape of the Champion (10258, suffix 990421) | 22.7 |  |  |  | 22.7 | 22.8 | 22.3 | 22.3 | 24.3 | top |  |
| 35 | Masterwork Cape of the Champion (10267, suffix 990421) | 22.7 |  |  |  | 22.7 | 22.8 | 22.3 | 22.3 | 24.3 | top |  |
| 36 | Supreme Cape of the Champion (15437, suffix 990421) | 22.7 |  |  |  | 22.7 | 22.8 | 22.3 | 22.3 | 24.3 | top |  |

## chest (35 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 88.1 |  |  | 16.0 | 104.2 | 109.3 | 99.4 | 99.1 | 111.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 76.6 |  |  |  | 76.6 | 101.1 | 35.7 | 67.2 | 99.1 | top |  |
| 3 | Tunic of the Restless (278449) | 82.4 |  |  |  | 82.4 | 96.9 | 60.0 | 76.7 | 100.7 | top |  |
| 4 | Dreambound Husk (278429) | 89.1 |  |  |  | 89.1 | 95.9 | 85.3 | 83.8 | 98.4 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 77.8 |  |  |  | 77.8 | 89.0 | 58.1 | 72.5 | 95.0 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 78.6 |  |  |  | 78.6 | 91.0 | 56.4 | 75.0 | 92.5 | top |  |
| 7 | Feralheart Armor (226804) | 82.1 |  |  | 0.8 | 82.9 | 87.1 | 77.3 | 79.4 | 90.3 | top, guide |  |
| 8 | Grovekeeper Leathers (280994) | 76.5 |  |  | 1.2 | 77.7 | 84.1 | 69.0 | 72.5 | 87.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Vest (281000) | 79.3 |  |  | 4.1 | 83.4 | 86.6 | 67.6 | 82.2 | 84.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 57.7 |  |  |  | 57.7 | 76.2 | 35.9 | 50.6 | 77.7 | top |  |
| 11 | Shadowcraft Tunic (16721) | 60.2 |  |  | 2.2 | 62.4 | 73.1 | 47.2 | 57.4 | 75.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 66.7 |  |  |  | 66.7 | 71.2 | 63.6 | 63.3 | 73.4 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 62.6 |  |  | 0.8 | 63.5 | 71.2 | 54.1 | 60.3 | 71.8 | top |  |
| 14 | Demonhide Harness (278608) | 65.6 |  |  |  | 65.6 | 68.9 | 59.9 | 64.8 | 65.3 | top |  |
| 15 | Grovekeeper Chestguard (280974) | 65.7 |  |  |  | 65.7 | 65.8 | 63.0 | 64.1 | 62.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 16 | Timbermaw Tunic (252484) | 55.5 |  |  |  | 55.5 | 65.0 | 45.2 | 50.9 | 63.8 | top, guide |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 62.5 |  |  |  | 62.5 | 63.8 | 61.2 | 60.7 | 63.4 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 62.5 |  |  |  | 62.5 | 63.8 | 61.2 | 60.7 | 63.4 | top |  |
| 19 | Cadaverous Armor (14637) | 56.1 |  |  | 4.9 | 61.1 | 62.9 | 57.9 | 58.6 | 60.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 60.9 |  |  |  | 60.9 | 62.2 | 59.7 | 59.1 | 61.7 | top |  |
| 21 | Nightshade Tunic of the Champion (10220, suffix 990575) | 60.3 |  |  |  | 60.3 | 61.6 | 59.1 | 58.5 | 61.1 | top |  |
| 22 | Ghansurok Hide Tunic (275708) | 52.1 |  |  |  | 52.1 | 60.4 | 44.7 | 45.6 | 61.3 | top |  |
| 23 | Grand Breastplate of the Champion (15195, suffix 990575) | 59.9 |  |  |  | 59.9 | 61.1 | 58.7 | 58.1 | 60.8 | top |  |
| 24 | Peerless Armor of the Champion (15433, suffix 990575) | 59.4 |  |  |  | 59.4 | 60.7 | 58.3 | 57.7 | 60.4 | top |  |
| 29 | Feralheart Embrace (226783) | 58.3 |  |  | 0.8 | 59.1 | 59.9 | 56.6 | 58.0 | 56.2 | top |  |
| 30 | Defias Enforcer's Chest (287020) | 50.0 |  |  |  | 50.0 | 57.2 | 42.8 | 45.3 | 59.6 | unvalued: set not in the sim |  |
| 31 | Wanderer's Armor of the Champion (10105, suffix 990543) | 58.2 |  |  |  | 58.2 | 59.5 | 57.2 | 56.4 | 59.1 | top |  |
| 40 | Feralheart Vest (226776) | 51.7 |  |  | 0.8 | 52.6 | 53.7 | 50.7 | 51.4 | 50.7 | set partner |  |
| 45 | Stormshroud Armor (15056) | 42.1 |  |  |  | 42.1 | 52.5 | 36.3 | 38.9 | 44.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Wildheart Vest (16706) | 47.1 |  |  | 2.2 | 49.4 | 50.3 | 47.7 | 48.5 | 46.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Robe (16700) | 34.7 |  |  | 0.8 | 35.5 | 35.3 | 34.1 | 35.8 | 36.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Tunic (13388) | 28.8 |  |  | 1.6 | 30.4 | 30.4 | 29.4 | 30.4 | 30.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Devout Robe (16690) | 29.2 |  |  | 0.8 | 30.0 | 30.1 | 29.1 | 30.1 | 29.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Magister's Robes (16688) | 25.9 |  |  | 0.8 | 26.7 | 27.1 | 26.0 | 26.7 | 25.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 15.9 |  |  |  | 15.9 | 16.7 | 15.4 | 15.1 | 13.9 | unvalued: set not in the sim |  |

## wrist (36 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 47.4 |  |  |  | 47.4 | 57.0 | 27.3 | 44.5 | 61.4 | top, current | yes |
| 2 | Destructive Bindings (278948) | 50.4 |  |  |  | 50.4 | 55.1 | 33.4 | 47.5 | 60.3 | top |  |
| 3 | Astral Bindings (278300) | 47.9 |  |  |  | 47.9 | 53.6 | 37.8 | 45.1 | 51.2 | top |  |
| 4 | Stillwind's Bindings (278502) | 42.7 |  |  |  | 42.7 | 49.8 | 28.3 | 40.2 | 52.9 | top |  |
| 5 | Blackmist Armguards (12966) | 41.8 |  |  |  | 41.8 | 44.7 | 29.6 | 41.9 | 45.4 | top, guide |  |
| 6 | Feralheart Wristguards (226796) | 36.6 |  |  | 0.8 | 37.5 | 39.1 | 35.4 | 36.1 | 41.5 | top, guide |  |
| 7 | Forest Stalker's Bracers (19587) | 31.4 |  |  |  | 31.4 | 37.3 | 25.8 | 27.9 | 40.8 | top |  |
| 8 | Bands of the Abyss (278435) | 30.7 |  |  |  | 30.7 | 36.0 | 25.6 | 27.4 | 38.7 | top |  |
| 9 | Dreamsap Wristguards (278542) | 35.5 |  |  |  | 35.5 | 38.3 | 24.6 | 35.5 | 37.6 | top |  |
| 10 | Magistrate's Cuffs (18726) | 35.2 |  |  |  | 35.2 | 36.6 | 36.2 | 34.1 | 37.4 | top |  |
| 11 | Yeti Hide Bracers (19113) | 31.4 |  |  |  | 31.4 | 33.4 | 27.9 | 29.9 | 35.8 | top |  |
| 12 | Forest Stalker's Bracers (19589) | 27.3 |  |  |  | 27.3 | 32.6 | 22.3 | 24.1 | 35.6 | top |  |
| 13 | Malefic Bracers (18700) | 31.3 |  |  |  | 31.3 | 33.2 | 29.3 | 30.0 | 35.4 | top, guide |  |
| 14 | Bracers of the Eclipse (18375) | 28.8 |  |  |  | 28.8 | 31.7 | 24.9 | 26.8 | 33.9 | top |  |
| 15 | Wristguards of Renown (22204) | 28.5 |  |  |  | 28.5 | 31.3 | 24.7 | 26.5 | 33.6 | top |  |
| 16 | Feralheart Bands (226788) | 28.7 |  |  | 0.8 | 29.6 | 32.0 | 26.3 | 28.0 | 33.5 | top |  |
| 17 | Black Court Bindings (279047) | 29.8 |  |  |  | 29.8 | 31.8 | 18.7 | 30.1 | 33.2 | top |  |
| 18 | Shadowcraft Bracers (16710) | 22.9 |  |  | 2.2 | 25.1 | 29.9 | 21.2 | 22.3 | 32.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Moonwake Bands (278210) | 28.5 |  |  |  | 28.5 | 30.5 | 17.5 | 28.9 | 32.0 | top |  |
| 20 | Darkwater Bracers of Stamina (10800, suffix 287) | 28.3 |  |  |  | 28.3 | 28.7 | 26.5 | 28.2 | 28.8 | top |  |
| 20 | Darkwater Bracers of the Monkey (10800, suffix 610) | 25.5 |  |  |  | 25.5 | 29.1 | 22.3 | 23.8 | 30.1 | top |  |
| 21 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 28.7 |  |  |  | 28.7 | 29.1 | 28.1 | 28.0 | 29.6 | top |  |
| 22 | Mighty Armsplints of the Champion (10147, suffix 990421) | 28.5 |  |  |  | 28.5 | 28.9 | 27.9 | 27.8 | 29.4 | top |  |
| 23 | Supreme Bracers of the Champion (15436, suffix 990421) | 28.5 |  |  |  | 28.5 | 28.9 | 27.9 | 27.8 | 29.4 | top |  |
| 24 | Tattered Explorer's Cuffs (287039) | 29.0 |  |  |  | 29.0 | 28.6 | 27.1 | 28.8 | 29.2 | top |  |
| 26 | War Painted Cuffs (277222) | 27.7 |  |  |  | 27.7 | 29.2 | 28.7 | 26.5 | 29.0 | top |  |
| 28 | Sporebloom Bracers (278250) | 28.3 |  |  |  | 28.3 | 28.0 | 27.0 | 27.2 | 26.5 | top |  |
| 29 | Nightshade Armguards of the Champion (10223, suffix 990240) | 27.4 |  |  |  | 27.4 | 27.9 | 26.9 | 26.7 | 28.2 | top |  |
| 31 | Grand Armguards of the Champion (15188, suffix 990240) | 27.2 |  |  |  | 27.2 | 27.7 | 26.7 | 26.5 | 28.1 | top |  |
| 32 | Chillhide Bracers (13537) | 25.5 |  |  |  | 25.5 | 26.7 | 25.9 | 24.4 | 25.7 | top |  |
| 45 | Feralheart Wraps (226775) | 23.0 |  |  | 0.8 | 23.8 | 24.1 | 23.0 | 23.5 | 22.9 | set partner |  |
| 46 | Feralheart Bindings (226782) | 23.0 |  |  | 0.8 | 23.8 | 24.1 | 22.9 | 23.5 | 22.9 | set partner |  |
| 64 | Wildheart Bracers (16714) | 16.5 |  |  | 2.2 | 18.7 | 19.4 | 18.1 | 18.2 | 17.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 15.6 |  |  | 0.8 | 16.4 | 16.0 | 15.7 | 16.7 | 16.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Devout Bracers (16697) | 13.0 |  |  | 0.8 | 13.9 | 13.8 | 13.4 | 14.0 | 14.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Bindings (16683) | 12.0 |  |  | 0.8 | 12.8 | 13.0 | 12.5 | 12.9 | 13.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (37 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 68.4 |  |  | 16.0 | 84.5 | 91.7 | 72.0 | 79.8 | 87.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 74.6 |  |  |  | 74.6 | 83.8 | 55.1 | 71.2 | 81.6 | top |  |
| 3 | Talons of the Iron Raven (279503) | 66.3 |  |  |  | 66.3 | 82.0 | 41.9 | 58.7 | 74.4 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 58.4 |  |  | 16.0 | 74.4 | 80.2 | 63.9 | 70.5 | 76.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Mooncrusher Handguards (278924) | 69.9 |  |  |  | 69.9 | 77.2 | 57.0 | 65.9 | 73.4 | top |  |
| 6 | Songwood Grasps (278941) | 61.3 |  |  |  | 61.3 | 65.2 | 39.4 | 60.5 | 66.9 | top |  |
| 7 | Godhunter Grips (278390) | 54.6 |  |  |  | 54.6 | 61.4 | 42.7 | 51.1 | 65.8 | top |  |
| 8 | Feralheart Grips (226802) | 51.9 |  |  | 0.8 | 52.7 | 59.4 | 52.5 | 48.2 | 61.1 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 48.0 |  |  |  | 48.0 | 57.7 | 37.9 | 43.8 | 60.3 | top |  |
| 10 | Raider Gloves (272099) | 46.2 |  |  |  | 46.2 | 54.3 | 38.2 | 41.3 | 59.7 | top |  |
| 11 | Grovekeeper Mitts (280997) | 50.6 |  |  | 1.2 | 51.8 | 56.2 | 45.7 | 48.3 | 59.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Grovekeeper Mitts (273889) | 44.4 |  |  | 1.2 | 45.6 | 49.4 | 40.2 | 42.5 | 52.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Quickdraw Gloves (18377) | 44.5 |  |  |  | 44.5 | 50.5 | 44.2 | 40.7 | 51.1 | top |  |
| 14 | Raider Gloves (272100) | 39.6 |  |  |  | 39.6 | 46.6 | 32.8 | 35.4 | 50.9 | top, guide |  |
| 15 | Plaguebat Fur Gloves (18744) | 42.4 |  |  |  | 42.4 | 48.7 | 39.1 | 39.3 | 50.0 | top |  |
| 16 | Devilsaur Gauntlets (15063) | 35.6 |  |  | 11.1 | 46.7 | 49.5 | 41.4 | 46.1 | 47.9 | top |  |
| 17 | Vaelorian's Clutches (278264) | 41.9 |  |  |  | 41.9 | 48.2 | 36.0 | 37.9 | 49.2 | top |  |
| 18 | Slaghide Gauntlets of the Bear (13258, suffix 1219) | 44.5 |  |  |  | 44.5 | 44.1 | 41.4 | 43.9 | 44.1 | top, guide |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 41.7 |  |  |  | 41.7 | 45.9 | 36.8 | 38.9 | 47.9 | top |  |
| 19 | Grovekeeper Handguards (280965) | 45.0 |  |  |  | 45.0 | 47.6 | 40.1 | 44.3 | 45.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Grovekeeper Grips (281003) | 43.0 |  |  | 4.1 | 47.0 | 46.8 | 45.2 | 46.1 | 45.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Rothide Handguards (278430) | 45.3 |  |  |  | 45.3 | 46.5 | 43.0 | 45.0 | 45.0 | top |  |
| 22 | Timbermaw Brawlers (19049) | 39.4 |  |  |  | 39.4 | 43.7 | 33.8 | 36.5 | 46.3 | top |  |
| 24 | Shadowcraft Gloves (16712) | 35.5 |  |  | 2.2 | 37.7 | 42.1 | 32.9 | 34.8 | 44.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cadaverous Gloves (14640) | 38.5 |  |  | 4.9 | 43.4 | 43.3 | 40.5 | 42.6 | 42.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Feralheart Fists (226793) | 36.9 |  |  | 0.8 | 37.7 | 41.6 | 33.3 | 35.3 | 43.3 | set partner |  |
| 29 | Grovekeeper Handguards (273893) | 39.9 |  |  |  | 39.9 | 42.4 | 35.2 | 39.2 | 40.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Stormshroud Gloves (21278) | 35.7 |  |  |  | 35.7 | 41.9 | 21.8 | 35.1 | 38.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 31 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 40.8 |  |  |  | 40.8 | 41.4 | 39.9 | 39.7 | 41.9 | top |  |
| 32 | Supreme Gloves of the Champion (15438, suffix 990458) | 40.8 |  |  |  | 40.8 | 41.4 | 39.9 | 39.7 | 41.9 | top |  |
| 33 | Grovekeeper Grips (273885) | 37.8 |  |  | 4.1 | 41.8 | 41.6 | 40.2 | 41.0 | 40.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 46 | Dreadmist Wraps (16705) | 32.6 |  |  | 0.8 | 33.5 | 35.4 | 22.4 | 34.1 | 37.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Feralheart Hands (226777) | 31.4 |  |  | 0.8 | 32.3 | 32.6 | 31.1 | 31.9 | 31.1 | set partner |  |
| 62 | Feralheart Gauntlets (226784) | 30.6 |  |  | 0.8 | 31.4 | 31.9 | 30.3 | 31.0 | 30.1 | set partner |  |
| 90 | Wildheart Gloves (16717) | 21.6 |  |  | 2.2 | 23.8 | 25.0 | 23.3 | 22.9 | 21.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Gloves (16684) | 17.4 |  |  | 0.8 | 18.2 | 18.2 | 17.6 | 18.3 | 18.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Gloves (16692) | 17.4 |  |  | 0.8 | 18.2 | 18.2 | 17.6 | 18.2 | 18.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 58.1 |  |  |  | 58.1 | 69.2 | 54.7 | 51.6 | 74.5 | top, current | yes |
| 2 | Lover's Guile (278965) | 58.7 |  |  |  | 58.7 | 67.7 | 39.8 | 55.3 | 73.5 | top |  |
| 3 | Feralheart Waistguard (226797) | 49.1 |  |  | 0.8 | 50.0 | 53.9 | 47.9 | 47.2 | 57.1 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 39.9 |  |  |  | 39.9 | 53.7 | 21.5 | 35.9 | 55.2 | top |  |
| 5 | Wildkeeper's Cord (278204) | 50.4 |  |  |  | 50.4 | 54.1 | 33.9 | 50.6 | 54.4 | top |  |
| 6 | Winterhide Cinch (278616) | 46.4 |  |  |  | 46.4 | 53.9 | 31.3 | 44.4 | 49.0 | top |  |
| 7 | Shifter's Belt (272396) | 39.5 |  |  |  | 39.5 | 46.8 | 32.3 | 35.2 | 51.6 | top, guide |  |
| 8 | Feralheart Girdle (226789) | 43.2 |  |  | 0.8 | 44.1 | 48.8 | 33.1 | 42.4 | 51.2 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 42.0 |  |  |  | 42.0 | 46.7 | 41.9 | 38.9 | 48.1 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 41.8 |  |  |  | 41.8 | 45.1 | 37.2 | 39.6 | 47.6 | top, guide |  |
| 11 | Vosh'gajin's Strand (13962) | 37.6 |  |  |  | 37.6 | 45.5 | 36.9 | 34.3 | 42.6 | top |  |
| 12 | Nagmara's Whipping Belt (11866) | 42.8 |  |  |  | 42.8 | 44.7 | 43.7 | 41.1 | 45.5 | top |  |
| 13 | Cadaverous Belt (14636) | 38.9 |  |  | 4.9 | 43.9 | 45.0 | 41.7 | 42.4 | 45.3 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 14 | Might of the Timbermaw (19044) | 36.5 |  |  |  | 36.5 | 40.6 | 31.0 | 33.7 | 43.7 | top |  |
| 15 | Frostbite Girdle (14502) | 36.2 |  |  |  | 36.2 | 40.6 | 31.4 | 33.5 | 43.7 | top |  |
| 16 | Serpentine Sash (13118) | 36.2 |  |  |  | 36.2 | 40.1 | 31.2 | 33.6 | 43.4 | top |  |
| 17 | Girdle of Beastial Fury (11686) | 41.2 |  |  |  | 41.2 | 42.4 | 40.4 | 39.8 | 43.1 | top |  |
| 18 | Frostwolf Leather Belt (19089) | 37.7 |  |  |  | 37.7 | 40.3 | 33.3 | 35.8 | 43.0 | top |  |
| 19 | Defiler's Leather Girdle (20190) | 37.0 |  |  | 2.7 | 39.7 | 42.6 | 34.1 | 39.1 | 40.7 | top |  |
| 20 | Hivethrasher's Girdle (275614) | 38.7 |  |  |  | 38.7 | 40.0 | 35.3 | 37.2 | 42.4 | top, guide |  |
| 21 | Shadowcraft Belt (16713) | 33.0 |  |  | 2.2 | 35.2 | 39.5 | 30.5 | 32.5 | 41.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Webwoven Sash (278659) | 36.6 |  |  |  | 36.6 | 38.4 | 25.4 | 37.4 | 40.8 | top |  |
| 24 | Elderwild Waistcord (279252) | 40.4 |  |  |  | 40.4 | 39.9 | 38.3 | 40.1 | 40.3 | top |  |
| 25 | Adventurer's Belt of the Champion (10259, suffix 990374) | 38.2 |  |  |  | 38.2 | 38.7 | 37.4 | 37.2 | 39.5 | top |  |
| 26 | Supreme Sash of the Champion (15434, suffix 990374) | 38.0 |  |  |  | 38.0 | 38.5 | 37.2 | 37.0 | 39.3 | top |  |
| 27 | Flamescarred Girdle (13526) | 35.6 |  |  |  | 35.6 | 38.6 | 35.6 | 33.6 | 35.7 | top |  |
| 28 | Mighty Girdle of the Champion (10145, suffix 990438) | 36.7 |  |  |  | 36.7 | 37.3 | 36.0 | 35.8 | 37.9 | top |  |
| 30 | Nightshade Girdle of the Champion (10221, suffix 990438) | 36.3 |  |  |  | 36.3 | 36.9 | 35.6 | 35.4 | 37.6 | top |  |
| 31 | Cloudrunner Girdle (13252) | 32.4 |  |  |  | 32.4 | 37.4 | 27.5 | 29.0 | 37.5 | guide |  |
| 32 | Defiler's Lizardhide Girdle (20171) | 31.3 |  |  | 2.7 | 34.0 | 37.4 | 29.9 | 33.7 | 34.4 | set partner |  |
| 33 | Bramblewood Belt (22761) | 37.3 |  |  |  | 37.3 | 36.6 | 35.3 | 35.6 | 34.9 | top |  |
| 34 | Springtide Sash (279514) | 36.2 |  |  |  | 36.2 | 36.3 | 34.9 | 36.2 | 35.8 | top |  |
| 35 | Grand Belt of the Champion (15191, suffix 990439) | 34.9 |  |  |  | 34.9 | 35.6 | 34.3 | 33.9 | 36.0 | top |  |
| 37 | Peerless Belt of the Champion (15428, suffix 990439) | 34.7 |  |  |  | 34.7 | 35.3 | 34.1 | 33.8 | 35.8 | top |  |
| 39 | Feralheart Sash (226772) | 31.5 |  |  | 0.8 | 32.3 | 35.5 | 28.2 | 32.2 | 33.2 | set partner |  |
| 50 | Feralheart Cord (226780) | 31.0 |  |  | 0.8 | 31.9 | 32.1 | 30.7 | 31.6 | 31.0 | set partner |  |
| 58 | Wildheart Belt (16716) | 26.7 |  |  | 2.2 | 28.9 | 29.3 | 28.0 | 28.6 | 27.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Belt (16702) | 17.7 |  |  | 0.8 | 18.6 | 18.4 | 17.9 | 18.7 | 18.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Belt (16685) | 14.4 |  |  | 0.8 | 15.2 | 15.5 | 14.9 | 15.4 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Belt (16696) | 12.8 |  |  | 0.8 | 13.7 | 14.0 | 13.5 | 13.8 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 82.3 |  |  | 16.0 | 98.3 | 104.9 | 92.7 | 92.6 | 108.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Grovekeeper Leggings (273896) | 70.7 |  |  | 16.0 | 86.7 | 92.3 | 82.0 | 81.9 | 95.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Greatbear Legguards (278958) | 83.8 |  |  |  | 83.8 | 95.3 | 69.3 | 77.4 | 95.1 | top, guide |  |
| 4 | Nightsaber Leggings (279488) | 77.7 |  |  |  | 77.7 | 88.3 | 59.0 | 73.1 | 94.9 | top |  |
| 5 | Dusksong Dungarees (278294) | 72.5 |  |  |  | 72.5 | 91.8 | 48.9 | 65.2 | 88.2 | top |  |
| 6 | Leggings of the White Summit (278319) | 84.8 |  |  |  | 84.8 | 89.7 | 64.1 | 84.8 | 91.4 | top |  |
| 7 | Leggings of Forgotten Duty (278248) | 82.5 |  |  |  | 82.5 | 88.1 | 77.4 | 78.6 | 87.1 | top |  |
| 8 | Feralheart Legguards (226799) | 76.0 |  |  | 0.8 | 76.8 | 80.7 | 73.8 | 73.7 | 85.0 | top, guide |  |
| 9 | Outrider's Leather Pants (22740) | 67.7 |  |  |  | 67.7 | 78.7 | 55.9 | 62.8 | 83.3 | top |  |
| 10 | Grovekeeper Kilt (280995) | 70.3 |  |  | 1.2 | 71.6 | 75.8 | 64.2 | 67.6 | 78.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Outrider's Lizardhide Pants (22741) | 68.0 |  |  |  | 68.0 | 70.7 | 61.8 | 65.8 | 72.7 | top, guide |  |
| 12 | Warstrife Leggings (11821) | 64.0 |  |  |  | 64.0 | 70.6 | 63.4 | 59.4 | 72.2 | top, guide |  |
| 13 | Plaguehound Leggings (18736) | 54.7 |  |  |  | 54.7 | 67.2 | 37.1 | 49.3 | 71.2 | top |  |
| 14 | Blademaster Leggings (12963) | 57.6 |  |  |  | 57.6 | 70.2 | 45.4 | 52.8 | 65.3 | top |  |
| 15 | Grovekeeper Kilt (273888) | 61.9 |  |  | 1.2 | 63.1 | 66.7 | 56.6 | 59.6 | 69.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Dreadspun Legwraps (278934) | 58.0 |  |  |  | 58.0 | 65.3 | 37.6 | 58.9 | 66.0 | top |  |
| 17 | Leggings of Freedom and Sorrow (270115) | 54.8 |  |  |  | 54.8 | 61.8 | 52.2 | 50.4 | 64.4 | top |  |
| 18 | Devilsaur Leggings (15062) | 50.4 |  |  | 11.1 | 61.5 | 64.3 | 55.1 | 60.6 | 62.3 | top |  |
| 19 | Grovekeeper Trousers (281001) | 60.2 |  |  | 4.1 | 64.2 | 64.0 | 61.7 | 62.9 | 61.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Cadaverous Leggings (14638) | 56.9 |  |  | 4.9 | 61.9 | 62.9 | 58.6 | 60.0 | 63.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 21 | Crypt Stalker Leggings (13531) | 58.6 |  |  |  | 58.6 | 62.2 | 57.4 | 55.3 | 57.3 | top |  |
| 22 | Warbear Woolies (15065) | 52.3 |  |  |  | 52.3 | 57.8 | 45.0 | 48.5 | 61.1 | guide |  |
| 23 | Grovekeeper Legguards (280971) | 60.1 |  |  |  | 60.1 | 60.0 | 57.6 | 58.8 | 57.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 24 | Cabochon-Stitched Leggings (278663) | 57.0 |  |  |  | 57.0 | 59.9 | 51.5 | 56.5 | 58.5 | top |  |
| 25 | Shadowcraft Pants (16709) | 46.6 |  |  | 2.2 | 48.8 | 57.0 | 41.9 | 44.0 | 59.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Unbridled Leggings (18298) | 57.8 |  |  |  | 57.8 | 59.8 | 57.9 | 55.7 | 59.8 | top |  |
| 27 | Feralheart Trousers (226791) | 54.6 |  |  | 0.8 | 55.4 | 58.5 | 50.3 | 53.1 | 59.7 | set partner |  |
| 29 | Elderwild Pants (279254) | 58.2 |  |  |  | 58.2 | 57.8 | 55.3 | 57.5 | 57.2 | top |  |
| 31 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 56.6 |  |  |  | 56.6 | 57.7 | 55.5 | 55.0 | 57.9 | top |  |
| 32 | Mighty Leggings of the Champion (10152, suffix 990575) | 56.1 |  |  |  | 56.1 | 57.2 | 55.1 | 54.6 | 57.5 | top |  |
| 36 | Grovekeeper Trousers (273884) | 52.1 |  |  | 4.1 | 56.1 | 56.0 | 53.9 | 55.0 | 53.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Defias Enforcer's Legguards (276746) | 42.6 |  |  |  | 42.6 | 53.9 | 27.5 | 37.9 | 52.6 | unvalued: set not in the sim |  |
| 41 | Grovekeeper Legguards (273892) | 52.1 |  |  |  | 52.1 | 51.9 | 49.9 | 50.9 | 49.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Wildheart Kilt (16719) | 47.0 |  |  | 2.2 | 49.2 | 49.4 | 46.7 | 48.4 | 47.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Stormshroud Pants (15057) | 37.0 |  |  |  | 37.0 | 47.0 | 31.3 | 34.0 | 40.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Feralheart Pants (226787) | 45.5 |  |  | 0.8 | 46.4 | 46.9 | 44.6 | 45.6 | 44.4 | set partner |  |
| 60 | Feralheart Kilt (226779) | 43.9 |  |  | 0.8 | 44.7 | 45.4 | 43.1 | 43.9 | 42.5 | set partner |  |
| 88 | Magister's Leggings (16687) | 35.6 |  |  | 0.8 | 36.5 | 38.6 | 26.5 | 36.9 | 39.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Leggings (16699) | 28.2 |  |  | 0.8 | 29.0 | 28.7 | 27.8 | 29.2 | 29.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | The Postmaster's Trousers (13389) | 25.7 |  |  | 1.6 | 27.3 | 27.3 | 26.4 | 27.4 | 27.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 124 | Devout Skirt (16694) | 25.6 |  |  | 0.8 | 26.5 | 26.5 | 25.5 | 26.5 | 26.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 72.8 |  |  | 16.0 | 88.8 | 91.8 | 79.7 | 86.7 | 93.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 79.3 |  |  |  | 79.3 | 83.2 | 66.1 | 78.1 | 86.3 | top, current | yes |
| 3 | Grovekeeper Treads (273899) | 63.6 |  |  | 16.0 | 79.7 | 82.3 | 71.7 | 77.8 | 83.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 65.8 |  |  |  | 65.8 | 70.4 | 44.9 | 66.1 | 71.1 | top |  |
| 5 | Drudge Boots (21532) | 60.7 |  |  |  | 60.7 | 64.8 | 53.6 | 55.7 | 66.9 | top |  |
| 6 | Grovekeeper Sandals (280996) | 52.9 |  |  | 1.2 | 54.1 | 60.2 | 46.9 | 49.5 | 63.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Feralheart Treads (226803) | 56.7 |  |  | 0.8 | 57.5 | 59.4 | 53.7 | 55.7 | 62.8 | top, guide |  |
| 8 | Stillwater Striders (278930) | 48.7 |  |  |  | 48.7 | 59.7 | 38.5 | 44.1 | 62.8 | top |  |
| 9 | Foreststalker Treads (278480) | 50.4 |  |  |  | 50.4 | 59.6 | 41.0 | 46.7 | 62.3 | top |  |
| 10 | Grovekeeper Stompers (281002) | 55.9 |  |  | 4.1 | 59.9 | 62.3 | 48.0 | 59.2 | 61.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Boots of Hidden Tracks (278503) | 46.4 |  |  |  | 46.4 | 56.3 | 38.6 | 40.6 | 59.7 | top |  |
| 12 | Grovewalker Treads (278211) | 46.0 |  |  |  | 46.0 | 55.7 | 30.3 | 41.8 | 56.9 | top |  |
| 13 | Grovekeeper Stompers (273887) | 49.4 |  |  | 4.1 | 53.4 | 55.5 | 42.7 | 52.8 | 54.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Grovekeeper Sandals (273891) | 46.3 |  |  | 1.2 | 47.5 | 52.7 | 41.3 | 43.5 | 55.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Ash Covered Boots (18716) | 44.8 |  |  |  | 44.8 | 52.9 | 43.0 | 39.8 | 54.1 | top, guide |  |
| 16 | Defiler's Leather Boots (20186) | 45.8 |  |  | 2.7 | 48.6 | 52.1 | 43.6 | 46.0 | 54.0 | top |  |
| 17 | Boots of Ferocity (22472) | 47.6 |  |  |  | 47.6 | 51.8 | 45.3 | 44.5 | 53.3 | top, guide |  |
| 18 | Cadaverous Walkers (14641) | 47.0 |  |  | 4.9 | 52.0 | 51.3 | 48.9 | 51.5 | 52.0 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Defiler's Lizardhide Boots (20167) | 45.2 |  |  | 2.7 | 47.9 | 50.2 | 43.9 | 46.2 | 51.4 | top |  |
| 20 | Dawn Treaders (19052) | 44.0 |  |  |  | 44.0 | 47.9 | 38.7 | 41.4 | 51.3 | top |  |
| 21 | Shadowcraft Boots (16711) | 37.9 |  |  | 2.2 | 40.1 | 47.8 | 31.6 | 36.2 | 50.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Potent Treads (279906) | 47.4 |  |  |  | 47.4 | 49.1 | 47.6 | 45.8 | 48.8 | top |  |
| 23 | Feralheart Walkers (226794) | 43.1 |  |  | 0.8 | 44.0 | 47.5 | 39.5 | 41.7 | 48.9 | set partner |  |
| 25 | Coal Miner Boots (18043) | 46.0 |  |  |  | 46.0 | 47.4 | 45.1 | 44.5 | 47.2 | top |  |
| 26 | Rootbinder's Boots (278456) | 47.2 |  |  |  | 47.2 | 47.1 | 45.2 | 46.8 | 46.5 | top |  |
| 30 | Grovekeeper Boots (280967) | 44.8 |  |  |  | 44.8 | 44.8 | 43.1 | 43.8 | 42.8 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 33 | Supreme Shoes of the Champion (15435, suffix 990458) | 42.9 |  |  |  | 42.9 | 43.6 | 41.9 | 41.7 | 43.7 | top |  |
| 40 | Slitherscale Boots (10801) | 40.9 |  |  |  | 40.9 | 42.7 | 41.5 | 39.3 | 42.2 | top |  |
| 49 | Defias Enforcer's Prowlers (287021) | 39.8 |  |  |  | 39.8 | 39.2 | 37.1 | 39.3 | 39.8 | unvalued: set not in the sim |  |
| 50 | Grovekeeper Boots (273895) | 39.4 |  |  |  | 39.4 | 39.5 | 37.9 | 38.5 | 37.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 59 | Feralheart Galoshes (226774) | 35.4 |  |  | 0.8 | 36.2 | 36.8 | 35.0 | 35.7 | 34.6 | set partner |  |
| 60 | Feralheart Sandals (226781) | 35.3 |  |  | 0.8 | 36.2 | 36.7 | 34.9 | 35.6 | 34.5 | set partner |  |
| 68 | Wildheart Boots (16715) | 32.0 |  |  | 2.2 | 34.3 | 34.7 | 33.0 | 33.7 | 32.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Sandals (16704) | 26.1 |  |  | 0.8 | 27.0 | 26.3 | 25.7 | 27.2 | 27.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | The Postmaster's Treads (13391) | 24.1 |  |  | 1.6 | 25.7 | 25.3 | 24.7 | 25.9 | 26.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 120 | Devout Sandals (16691) | 19.4 |  |  | 0.8 | 20.3 | 20.3 | 19.5 | 20.3 | 20.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 17.8 |  |  | 0.8 | 18.6 | 18.8 | 18.1 | 18.6 | 18.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 17.6 |  |  |  | 17.6 | 17.3 | 16.7 | 17.6 | 17.8 | unvalued: set not in the sim |  |

## finger (39 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 29.5 |  |  |  | 29.5 | 36.0 | 11.1 | 28.7 | 43.2 | top | yes |
| 2 | Band of Fallen Ambition (280212) | 25.8 |  |  |  | 25.8 | 33.5 | 5.7 | 24.2 | 39.3 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 30.1 |  |  |  | 30.1 | 36.1 | 20.9 | 27.8 | 35.9 | top, guide |  |
| 4 | Warden's Signet of Ferocity (275981) | 29.5 |  |  |  | 29.5 | 30.3 | 17.3 | 30.5 | 35.7 | top |  |
| 5 | Nordrassil's Ward (279518) | 30.5 |  |  |  | 30.5 | 31.0 | 31.2 | 30.0 | 35.4 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 27.6 |  |  |  | 27.6 | 33.8 | 18.5 | 25.1 | 33.0 | top |  |
| 7 | Watcher's Signet of Ferocity (275976) | 27.0 |  |  |  | 27.0 | 28.0 | 15.1 | 27.9 | 32.8 | top |  |
| 8 | Cutthroat's Signet (272408) | 20.0 |  |  |  | 20.0 | 26.0 | 6.6 | 18.6 | 31.8 | top, current | yes |
| 9 | Ring of Root and Star (278506) | 25.5 |  |  |  | 25.5 | 31.2 | 13.5 | 23.3 | 30.0 | top |  |
| 10 | The Uncertain Circle (278945) | 18.2 |  |  |  | 18.2 | 28.3 | 3.7 | 13.8 | 31.0 | top |  |
| 11 | Tracker's Signet of Vigilance (275975) | 24.9 |  |  |  | 24.9 | 31.0 | 15.6 | 22.4 | 29.7 | top |  |
| 12 | Don Julio's Band (19325) | 23.9 |  |  |  | 23.9 | 28.1 | 9.6 | 24.9 | 30.9 | top, guide |  |
| 13 | Ring of Last Light (278311) | 23.6 |  |  |  | 23.6 | 27.2 | 11.0 | 24.6 | 30.3 | top |  |
| 14 | Tracker's Signet of Ferocity (275972) | 24.3 |  |  |  | 24.3 | 25.5 | 12.7 | 25.2 | 29.7 | top |  |
| 15 | Initiate's Signet of Ferocity (275968) | 22.8 |  |  |  | 22.8 | 24.1 | 11.4 | 23.6 | 28.0 | top |  |
| 16 | Band of the Better Half (284716) | 21.5 |  |  |  | 21.5 | 26.8 | 6.6 | 19.5 | 24.8 | top |  |
| 17 | Initiate's Signet of Vigilance (275971) | 20.4 |  |  |  | 20.4 | 26.6 | 11.1 | 18.0 | 24.4 | top |  |
| 18 | Band of the Bound Wyrm (278395) | 21.1 |  |  |  | 21.1 | 23.5 | 7.5 | 22.0 | 26.6 | top |  |
| 19 | Basaltus' Seal (278269) | 22.3 |  |  |  | 22.3 | 22.5 | 22.7 | 22.1 | 26.6 | top |  |
| 20 | Venomvessel Ring (280015) | 21.3 |  |  |  | 21.3 | 23.1 | 9.6 | 22.3 | 26.5 | top |  |
| 21 | Signet of Darkhallow (278981) | 20.5 |  |  |  | 20.5 | 22.9 | 8.1 | 21.4 | 26.1 | top |  |
| 22 | Myrmidon's Signet (2246) | 19.3 |  |  |  | 19.3 | 19.8 | 16.0 | 18.9 | 25.7 | top, current |  |
| 23 | Ring of Awareness (272409) | 21.1 |  |  |  | 21.1 | 22.4 | 22.9 | 20.2 | 25.5 | top, guide |  |
| 24 | Band of the Steadfast Hero (22331) | 20.2 |  |  |  | 20.2 | 20.9 | 21.3 | 19.7 | 24.2 | top, guide |  |
| 25 | Blackstone Ring (17713) | 19.5 |  |  |  | 19.5 | 21.1 | 8.3 | 20.1 | 24.1 | top |  |
| 26 | Ezra's Seal of Authenticity (276396) | 18.7 |  |  |  | 18.7 | 19.9 | 19.0 | 17.8 | 23.0 | top |  |
| 28 | Band of Flesh (13373) | 17.9 |  |  |  | 17.9 | 17.4 | 15.7 | 18.1 | 21.8 | top, guide |  |
| 30 | Drakeclaw Band of Stamina (10795, suffix 287) | 16.9 |  |  |  | 16.9 | 16.7 | 17.3 | 16.9 | 20.1 | top |  |
| 32 | Purified Loop (278927) | 17.4 |  |  |  | 17.4 | 18.0 | 18.7 | 17.2 | 21.0 | top |  |
| 34 | Ouroboros Ring (260216) | 18.2 |  |  |  | 18.2 | 17.0 | 16.5 | 18.7 | 20.0 | top, guide |  |
| 36 | Ring of Demonic Potency (18315) | 16.0 |  |  |  | 16.0 | 17.0 | 17.7 | 15.4 | 19.4 | top, guide |  |
| 38 | Insurgent's Band (272064) | 16.2 |  |  |  | 16.2 | 14.7 | 14.6 | 16.9 | 18.7 | top |  |
| 39 | Opal Ring of the Champion (11980, suffix 990417) | 15.8 |  |  |  | 15.8 | 15.5 | 15.6 | 15.9 | 18.7 | top |  |
| 40 | Prismatic Band of the Champion (12017, suffix 990417) | 15.8 |  |  |  | 15.8 | 15.5 | 15.6 | 15.9 | 18.7 | top |  |
| 43 | Naglering (11669) | 16.7 | -1.6 |  |  | 15.1 | 15.6 | 15.9 | 14.7 | 17.7 | top, guide |  |
| 58 | Thrall's Resolve (12544) | 15.3 |  |  |  | 15.3 | 14.6 | 13.8 | 15.4 | 16.0 | guide |  |
| 60 | Ring of Protection (15855) | 14.8 |  |  |  | 14.8 | 14.1 | 13.6 | 15.0 | 15.5 | guide |  |
| 131 | The Postmaster's Seal (13392) | 5.0 |  |  | 1.6 | 6.6 | 6.2 | 6.3 | 6.9 | 7.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 162 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 82.2 |  |  | 82.2 | 82.2 | 82.2 | 82.2 | 82.2 | top, guide |  |
| 2 | Cannonball Runner (13382) | 5.5 | 63.3 |  |  | 68.8 | 70.0 | 63.8 | 69.0 | 70.5 | top, guide |  |
| 3 | Everlook Pathcarver (274759) | 4.4 | 58.5 |  |  | 62.9 | 62.0 | 62.4 | 61.3 | 60.9 | top |  |
| 4 | Infernal Lasso (219345) | 0.0 | 55.7 |  |  | 55.7 | 55.7 | 55.7 | 55.7 | 55.7 | top, current | yes |
| 5 | Smokey's Lighter (13171) | 0.0 | 43.8 |  |  | 43.8 | 43.8 | 43.8 | 43.8 | 43.8 | top |  |
| 6 | Everlook Delivery Bot (274760) | 0.0 | 40.3 |  |  | 40.3 | 40.3 | 40.3 | 40.3 | 40.3 | top |  |
| 7 | Arena Grand Master (19024) | 4.3 | 30.4 |  |  | 34.7 | 37.8 | 36.1 | 32.9 | 37.6 | top, current | yes |
| 8 | Vigilance Charm (18370) | 3.6 | 25.6 |  |  | 29.3 | 29.0 | 28.5 | 29.2 | 29.7 | top, guide |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 28.7 |  |  | 28.7 | 28.7 | 28.7 | 28.7 | 28.7 | top |  |
| 10 | Blackhand's Breadth (13965) | 2.1 | 22.8 |  |  | 24.9 | 27.7 | 21.8 | 25.1 | 26.9 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 6.1 | 14.1 |  |  | 20.2 | 26.1 | 8.3 | 18.0 | 21.2 | top, guide |  |
| 12 | Seed of Eternity (278208) | 19.3 |  |  |  | 19.3 | 21.1 | 22.0 | 18.2 | 23.6 | top |  |
| 13 | The Hanging Thread (278939) | 18.0 |  |  |  | 18.0 | 18.8 | 15.5 | 18.3 | 20.4 | top |  |
| 14 | Eye of the Beast (13968) | 2.1 | 14.7 |  |  | 16.7 | 19.5 | 13.7 | 17.0 | 18.8 | top |  |
| 15 | The Lion Horn of Stormwind (14557) | 8.7 | 8.0 |  |  | 16.8 | 18.8 | 19.5 | 15.6 | 19.2 | top, guide |  |
| 16 | Behemoth Bones (280065) | 5.7 | 12.1 |  |  | 17.8 | 17.5 | 16.6 | 17.8 | 18.6 | top |  |
| 17 | Defender's Grip Stabilizer (272440) | 14.2 |  |  |  | 14.2 | 17.6 | 18.6 | 12.3 | 18.1 | top, guide |  |
| 18 | Defiler's Talisman (20072) | 10.0 | 6.6 |  |  | 16.6 | 15.6 | 15.8 | 17.1 | 18.2 | top, guide |  |
| 19 | Darkmoon Card: Maelstrom (19289) | 0.0 | 17.8 |  |  | 17.8 | 17.8 | 17.8 | 17.8 | 17.8 | top, guide |  |
| 20 | Prism of Duality (278304) | 13.3 |  |  |  | 13.3 | 16.1 | 1.2 | 13.8 | 17.4 | top |  |
| 21 | Ankh of Life (1713) | -0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | top |  |
| 22 | Lifestone (833) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | top |  |
| 23 | Major Recombobulator (18637) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | top |  |
| 25 | Linken's Boomerang (11905) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | top |  |
| 29 | Frostwolf Insignia Rank 6 (17909) | 8.6 |  |  |  | 8.6 | 14.8 | 11.3 | 4.8 | 14.2 | guide: unmodelled use |  |
| 30 | Heart of the Scale (13164) | 0.0 | 14.0 |  |  | 14.0 | 14.0 | 14.0 | 14.0 | 14.0 | guide |  |
| 32 | Mark of Tyranny (13966) | 4.3 | 6.3 |  |  | 10.6 | 13.7 | 12.0 | 8.8 | 13.5 | guide |  |
| 41 | Smoking Heart of the Mountain (11811) | 3.6 | 5.5 |  |  | 9.1 | 10.3 | 8.5 | 8.3 | 8.5 | guide |  |
| 44 | Heart of Wyrmthalak (22321) | -0.1 | 8.5 |  |  | 8.4 | 9.5 | 8.3 | 7.9 | 8.1 | guide |  |
| 45 | Ultra-Flash Shadow Reflector (18639) | 6.1 |  |  |  | 6.1 | 8.7 | 5.0 | 6.0 | 6.7 | unvalued: unmodelled use |  |
| 54 | Frostwolf Insignia Rank 3 (17906) | 4.3 |  |  |  | 4.3 | 7.4 | 5.7 | 2.4 | 7.1 | unvalued: unmodelled use |  |
| 55 | Frostwolf Insignia Rank 4 (17907) | 4.3 |  |  |  | 4.3 | 7.4 | 5.7 | 2.4 | 7.1 | unvalued: unmodelled use |  |
| 56 | Frostwolf Insignia Rank 5 (17908) | 4.3 |  |  |  | 4.3 | 7.4 | 5.7 | 2.4 | 7.1 | unvalued: unmodelled use |  |
| 57 | Bolt's Charged Eyeball (280032) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | guide |  |
| 59 | Force of Will (11810) | 4.4 | 0.5 |  |  | 4.8 | 5.9 | 6.2 | 4.2 | 6.0 | guide |  |
| 60 | Hand of Justice (11815) | 2.0 | 3.9 |  |  | 5.9 | 5.8 | 5.5 | 5.9 | 6.2 | guide |  |
| 71 | Mark of the Chosen (17774) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | guide |  |
| 75 | Heart of Noxxion (17744) | 2.6 |  |  |  | 2.6 | 2.1 | 2.4 | 1.7 | 1.5 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | -0.1 |  |  |  | -0.1 | 1.4 | -0.4 | -0.8 | -0.6 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 90 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (70 of 922 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 6.6 | 119.0 |  |  | 125.6 | 126.8 | 123.4 | 124.8 | 129.0 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 49.6 |  |  |  | 49.6 | 54.4 | 47.4 | 47.6 | 63.5 | top, top two-hand, current | yes |
| 3 | Drazhuul, Harvester of Empires (278678) | 40.2 |  |  |  | 40.2 | 42.1 | 21.2 | 41.4 | 48.9 | top, top two-hand |  |
| 4 | Ancient Verdict (278991) | 43.2 |  |  |  | 43.2 | 41.5 | 41.9 | 42.3 | 48.8 | top, top two-hand |  |
| 5 | Worldspine Maul (278427) | 36.7 |  |  |  | 36.7 | 36.5 | 30.1 | 38.3 | 44.1 | top, top two-hand |  |
| 6 | Sorlandris, Branch of a Thousand Shapes (278477) | 26.0 |  |  |  | 26.0 | 31.9 | 18.8 | 23.2 | 42.6 | top, top two-hand |  |
| 7 | Tuskblade Halberd (280059) | 28.3 |  |  |  | 28.3 | 42.1 | 2.8 | 22.9 | 39.8 | top, top two-hand, guide |  |
| 8 | Beastslayer's Trident (279910) | 21.9 |  |  |  | 21.9 | 33.7 | 0.6 | 18.5 | 40.9 | top, top two-hand |  |
| 9 | Unyielding Maul (18531) | 36.2 |  |  |  | 36.2 | 37.8 | 37.9 | 34.9 | 40.7 | top, top two-hand, guide |  |
| 10 | Impervious Giant (11921) | 30.7 |  |  |  | 30.7 | 35.8 | 14.8 | 32.2 | 39.4 | top, top two-hand, guide |  |
| 11 | Ice Barbed Spear (19106) | 24.7 |  |  |  | 24.7 | 29.3 | 18.3 | 22.3 | 39.0 | top |  |
| 12 | Abysswalker Greathammer (280206) | 30.6 | 1.0 |  |  | 31.6 | 29.0 | 28.0 | 32.6 | 36.2 | top, top two-hand |  |
| 13 | Legionite Glaive (250619) | 22.8 |  |  |  | 22.8 | 29.4 | 7.6 | 20.6 | 35.7 | top |  |
| 14 | Soulrip Staff (278229) | 27.5 |  |  |  | 27.5 | 31.0 | 20.0 | 29.5 | 35.5 | top |  |
| 15 | Lord Valthalak's Staff of Command (22335) | 28.6 |  |  |  | 28.6 | 29.4 | 17.6 | 30.3 | 35.0 | top, top two-hand |  |
| 16 | Strataspike (278614) | 17.7 |  |  |  | 17.7 | 27.3 | 9.2 | 15.2 | 35.0 | top |  |
| 17 | Nature's Cull (281588) | 31.1 |  |  |  | 31.1 | 28.8 | 28.2 | 32.1 | 34.7 | top, top two-hand |  |
| 18 | Parallax (278671) | 28.9 |  |  |  | 28.9 | 25.0 | 24.9 | 28.6 | 34.1 | top, top two-hand |  |
| 19 | Headspike (10799) | 28.1 |  |  |  | 28.1 | 28.1 | 28.2 | 27.8 | 33.3 | top, top two-hand |  |
| 20 | Fierce Mauler of the Champion (15266, suffix 990575) | 27.2 |  |  |  | 27.2 | 26.9 | 27.2 | 27.2 | 32.2 | top, top two-hand |  |
| 21 | Brutehammer of the Champion (15267, suffix 990575) | 27.2 |  |  |  | 27.2 | 26.9 | 27.2 | 27.2 | 32.2 | top, top two-hand |  |
| 23 | The Unstoppable Force (19323) | 24.9 |  |  |  | 24.9 | 28.7 | 16.4 | 26.0 | 32.1 | top, guide: unmodelled chance on hit |  |
| 24 | Greenhammer (279261) | 22.4 |  |  |  | 22.4 | 26.2 | 10.0 | 22.1 | 31.5 | top one-hand, guide |  |
| 25 | Ironbark Staff (20220) | 25.0 |  |  |  | 25.0 | 29.3 | 17.5 | 26.4 | 31.2 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 25.0 |  |  |  | 25.0 | 25.9 | 19.1 | 25.9 | 30.4 | top |  |
| 28 | Gallowsbough (278664) | 23.1 |  |  |  | 23.1 | 25.6 | 17.6 | 25.1 | 29.7 | top |  |
| 30 | Headmaster's Charge (13937) | 25.0 | 0.4 |  |  | 25.4 | 23.0 | 23.5 | 26.7 | 29.3 | top |  |
| 33 | Painbringer of the Champion (15265, suffix 990546) | 24.1 |  |  |  | 24.1 | 23.7 | 23.9 | 24.1 | 28.5 | top |  |
| 34 | Magus Long Staff of Stamina (15276, suffix 343) | 21.7 |  |  |  | 21.7 | 19.6 | 20.1 | 22.8 | 25.1 | top |  |
| 35 | Backbreaker of the Champion (15264, suffix 990516) | 23.3 |  |  |  | 23.3 | 23.0 | 23.1 | 23.2 | 27.5 | top |  |
| 36 | Dreampiercer (278202) | 23.8 |  |  |  | 23.8 | 21.8 | 21.0 | 24.6 | 27.3 | top |  |
| 37 | Secare'alas, Edge of Shattering Skies (278461) | 21.1 | 0.4 |  |  | 21.4 | 23.9 | 7.9 | 22.3 | 26.9 | top one-hand |  |
| 38 | Monstrous Glaive (18502) | 23.2 |  |  |  | 23.2 | 21.1 | 20.9 | 24.2 | 26.8 | top |  |
| 39 | Scarlet Bonebreaker (276403) | 22.9 |  |  |  | 22.9 | 20.8 | 20.7 | 23.9 | 26.3 | top |  |
| 40 | Twig of the World Tree (13047) | 22.6 |  |  |  | 22.6 | 20.6 | 20.2 | 23.5 | 26.0 | top |  |
| 41 | Stormwraith's Talon (278220) | 17.3 |  |  |  | 17.3 | 25.6 | 2.0 | 14.7 | 23.8 | top one-hand |  |
| 46 | Dream's Divide (279513) | 20.3 |  |  |  | 20.3 | 21.8 | 9.6 | 21.3 | 25.2 | top one-hand |  |
| 51 | Mastersmith's Hammer (18048) | 19.4 |  |  |  | 19.4 | 21.0 | 8.7 | 20.3 | 24.2 | top one-hand |  |
| 55 | Flame Wrath (11809) | 17.8 | 2.9 |  |  | 20.7 | 19.1 | 18.9 | 21.4 | 23.4 | guide |  |
| 56 | Shadowblade (2163) | 11.9 | 5.0 |  |  | 16.9 | 20.8 | 5.9 | 16.5 | 22.9 | top one-hand |  |
| 59 | Bandalar's Grasp (278209) | 17.2 |  |  |  | 17.2 | 19.3 | 5.8 | 17.9 | 21.7 | top one-hand |  |
| 68 | Spire of the Stoneshaper (12532) | 16.7 |  |  |  | 16.7 | 15.2 | 15.7 | 17.9 | 19.5 | unvalued: unmodelled use |  |
| 75 | Might of Hakkar (10838) | 14.7 |  |  |  | 14.7 | 15.0 | 9.0 | 15.4 | 17.9 | top one-hand |  |
| 79 | Scarlet Kris (5267) | 9.9 |  |  |  | 9.9 | 12.2 | 7.3 | 8.8 | 16.5 | top one-hand |  |
| 80 | Deceit (228162) | 11.8 |  |  |  | 11.8 | 14.2 | 12.6 | 10.3 | 15.8 | top one-hand |  |
| 81 | Timeworn Mace (18376) | 14.1 |  |  |  | 14.1 | 13.1 | 12.7 | 14.5 | 15.8 | top one-hand |  |
| 87 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 12.6 |  |  |  | 12.6 | 12.5 | 12.7 | 12.5 | 14.9 | top one-hand |  |
| 88 | Hammer of the Vesper (18683) | 12.9 |  |  |  | 12.9 | 11.8 | 11.6 | 13.4 | 14.9 | top one-hand |  |
| 91 | Darkspear Skirmisher's Bludgeon (272091) | 12.7 |  |  |  | 12.7 | 11.5 | 11.5 | 13.2 | 14.7 | top one-hand |  |
| 92 | Willey's Back Scratcher (22404) | 12.7 |  |  |  | 12.7 | 11.6 | 11.4 | 13.2 | 14.6 | top one-hand |  |
| 94 | Blade of the New Moon (18372) | 12.5 |  |  |  | 12.5 | 11.3 | 11.6 | 13.2 | 14.5 | top one-hand |  |
| 97 | Dire Nail of Stamina (10828, suffix 188) | 11.5 |  |  |  | 11.5 | 11.2 | 10.5 | 12.0 | 13.3 | top one-hand |  |
| 100 | Mass of McGowan (13006) | 12.0 |  |  |  | 12.0 | 10.9 | 10.6 | 12.4 | 13.8 | top one-hand |  |
| 105 | Fang of the Forlorn (278223) | 11.6 |  |  |  | 11.6 | 10.6 | 10.8 | 12.3 | 13.4 | top one-hand |  |
| 126 | Fist of Stone (17733) | 9.2 |  |  |  | 9.2 | 8.3 | 8.5 | 9.6 | 10.6 | unvalued: unmodelled chance on hit |  |
| 152 | Enchanted Azsharite Felbane Staff (10698) | 6.8 |  |  |  | 6.8 | 6.3 | 5.3 | 6.7 | 7.6 | unvalued: unmodelled use |  |
| 164 | Hammer of the Titans (12796) | 5.4 |  |  |  | 5.4 | 5.1 | 4.3 | 5.4 | 6.2 | unvalued: unmodelled chance on hit |  |
| 196 | Eskhandar's Right Claw (18203) | 0.0 | 3.2 |  | 0.9 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | set partner |  |
| 204 | Enchanted Azsharite Felbane Dagger (10697) | 3.0 |  |  |  | 3.0 | 2.8 | 2.4 | 3.0 | 3.4 | unvalued: unmodelled use |  |
| 211 | Fist of the Damned (10804) | 2.2 |  |  |  | 2.2 | 2.7 | 2.9 | 1.9 | 2.8 | unvalued: unmodelled chance on hit |  |
| 216 | Fist of Stone (17943) | 1.9 |  |  |  | 1.9 | 1.9 | 1.8 | 1.9 | 1.8 | unvalued: unmodelled chance on hit |  |
| 224 | Smoldering Claw (12243) | -0.1 |  |  |  | -0.1 | 0.8 | -0.2 | -0.4 | -0.3 | unvalued: unmodelled chance on hit |  |
| 238 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 239 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 241 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 250 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 14.1 |  |  |  | 14.1 | 18.6 | 3.3 | 14.1 | 17.5 | top |  |
| 2 | High Councillor's Scepter of Stamina (15941, suffix 333) | 13.3 |  |  |  | 13.3 | 12.1 | 12.3 | 14.0 | 15.5 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 10.9 |  |  |  | 10.9 | 13.5 | 8.0 | 9.7 | 18.1 | top |  |
| 3 | Master's Rod of Stamina (15942, suffix 333) | 13.3 |  |  |  | 13.3 | 12.1 | 12.3 | 14.0 | 15.5 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 10.9 |  |  |  | 10.9 | 13.5 | 8.0 | 9.7 | 18.1 | top |  |
| 4 | Eternal Rod of Stamina (15989, suffix 333) | 13.3 |  |  |  | 13.3 | 12.1 | 12.3 | 14.0 | 15.5 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 10.9 |  |  |  | 10.9 | 13.5 | 8.0 | 9.7 | 18.1 | top |  |
| 5 | Tome of Knowledge (13385) | 10.8 |  |  |  | 10.8 | 12.6 | 8.3 | 10.1 | 16.6 | top |  |
| 6 | Tome of the Darkspear Prophecy (272087) | 14.2 |  |  |  | 14.2 | 12.9 | 13.2 | 15.0 | 16.5 | top |  |
| 7 | Elegant Scepter of Stamina (15940, suffix 287) | 12.5 |  |  |  | 12.5 | 11.3 | 11.6 | 13.2 | 14.5 | top |  |
| 7 | Elegant Scepter of the Monkey (15940, suffix 611) | 9.9 |  |  |  | 9.9 | 12.2 | 7.3 | 8.8 | 16.5 | top |  |
| 8 | Bonecaster's Star of Stamina (15986, suffix 287) | 12.5 |  |  |  | 12.5 | 11.3 | 11.6 | 13.2 | 14.5 | top |  |
| 8 | Bonecaster's Star of the Monkey (15986, suffix 611) | 9.9 |  |  |  | 9.9 | 12.2 | 7.3 | 8.8 | 16.5 | top |  |
| 9 | Astral Orb of Stamina (15987, suffix 287) | 12.5 |  |  |  | 12.5 | 11.3 | 11.6 | 13.2 | 14.5 | top |  |
| 9 | Astral Orb of the Monkey (15987, suffix 611) | 9.9 |  |  |  | 9.9 | 12.2 | 7.3 | 8.8 | 16.5 | top |  |
| 10 | Resplendent Orb of Stamina (15988, suffix 287) | 12.5 |  |  |  | 12.5 | 11.3 | 11.6 | 13.2 | 14.5 | top |  |
| 10 | Resplendent Orb of the Monkey (15988, suffix 611) | 9.9 |  |  |  | 9.9 | 12.2 | 7.3 | 8.8 | 16.5 | top |  |
| 11 | Abjurer's Crystal of Stamina (9944, suffix 217) | 10.8 |  |  |  | 10.8 | 9.8 | 10.0 | 11.4 | 12.6 | top |  |
| 11 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 8.9 |  |  |  | 8.9 | 11.0 | 6.6 | 7.9 | 14.8 | top |  |
| 12 | Duskwoven Branch of Stamina (15936, suffix 217) | 10.8 |  |  |  | 10.8 | 9.8 | 10.0 | 11.4 | 12.6 | top |  |
| 12 | Duskwoven Branch of the Monkey (15936, suffix 608) | 8.9 |  |  |  | 8.9 | 11.0 | 6.6 | 7.9 | 14.8 | top |  |
| 13 | Mystical Orb of Stamina (15938, suffix 218) | 11.7 |  |  |  | 11.7 | 10.6 | 10.8 | 12.3 | 13.5 | top |  |
| 13 | Mystical Orb of the Monkey (15938, suffix 608) | 8.9 |  |  |  | 8.9 | 11.0 | 6.6 | 7.9 | 14.8 | top |  |
| 14 | Councillor's Scepter of Stamina (15939, suffix 218) | 11.7 |  |  |  | 11.7 | 10.6 | 10.8 | 12.3 | 13.5 | top |  |
| 14 | Councillor's Scepter of the Monkey (15939, suffix 608) | 8.9 |  |  |  | 8.9 | 11.0 | 6.6 | 7.9 | 14.8 | top |  |
| 15 | Opulent Scepter of Stamina (15984, suffix 218) | 11.7 |  |  |  | 11.7 | 10.6 | 10.8 | 12.3 | 13.5 | top |  |
| 15 | Opulent Scepter of the Monkey (15984, suffix 608) | 8.9 |  |  |  | 8.9 | 11.0 | 6.6 | 7.9 | 14.8 | top |  |
| 16 | Arachnidian Branch of Stamina (15985, suffix 218) | 11.7 |  |  |  | 11.7 | 10.6 | 10.8 | 12.3 | 13.5 | top |  |
| 16 | Arachnidian Branch of the Monkey (15985, suffix 608) | 8.9 |  |  |  | 8.9 | 11.0 | 6.6 | 7.9 | 14.8 | top |  |
| 17 | Despair's End (278405) | 12.5 |  |  |  | 12.5 | 11.4 | 11.8 | 13.4 | 14.7 | top |  |
| 18 | Tome of the Darkspear Prophecy (272088) | 11.7 |  |  |  | 11.7 | 10.6 | 10.9 | 12.4 | 13.6 | top |  |
| 19 | Brightly Glowing Stone (18523) | 11.7 |  |  |  | 11.7 | 10.6 | 10.8 | 12.3 | 13.5 | top |  |
| 21 | Bloodwoven Rod of Stamina (15982, suffix 188) | 10.0 |  |  |  | 10.0 | 9.0 | 9.3 | 10.5 | 11.6 | top |  |
| 21 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 7.9 |  |  |  | 7.9 | 9.8 | 5.8 | 7.1 | 13.2 | top |  |
| 22 | Gaea's Scepter of Stamina (15983, suffix 188) | 10.0 |  |  |  | 10.0 | 9.0 | 9.3 | 10.5 | 11.6 | top |  |
| 23 | Faintly Glowing Orb (279912) | 10.8 |  |  |  | 10.8 | 9.8 | 10.0 | 11.4 | 12.5 | top |  |
| 24 | Cloud Stone (17737) | 8.9 |  |  |  | 8.9 | 10.9 | 1.0 | 9.2 | 12.4 | top |  |
| 25 | Scepter of Interminable Focus (22329) | 7.6 |  |  |  | 7.6 | 11.7 | -0.3 | 8.2 | 11.4 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 8.3 |  |  |  | 8.3 | 7.5 | 7.7 | 8.8 | 9.7 | unvalued: unmodelled use |  |
| 53 | Lapidis Tankard of Tidesippe (4696) | -2.4 |  |  |  | -2.4 | -7.0 | 0.7 | 0.0 | -10.3 | unvalued: unmodelled use |  |
| 61 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | 0.0 | -0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | top, guide |  |
| 2 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of the Ursine Twins (279251) | 0.0 | -0.8 |  |  | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | top, guide |  |

