# Shortlist: druid_bear_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `56acad96c5d249c18878`, in 3m40s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 3.7% (below 8% hit), Defense 424.0 (below 440 Defense).

Final set: hit 3.7% (below 8% hit), Defense 424.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 22.4976, Expertise 16.6236, Dodge 8.1739, MeleeHaste 6.1190, Crit 5.9833, Defense 1.8930
- below 8% hit: Hit 19.2577, Expertise 13.4430, Dodge 7.8870, Crit 6.4610, MeleeHaste 4.1384, Defense 1.3693
- above 8% hit: Dodge 7.4523, Expertise 4.4510, Hit 3.0747, Crit 2.4162, Defense 1.6993, MeleeHaste 1.6239
- below 440 Defense: Hit 23.5737, Expertise 20.2280, Dodge 9.7735, MeleeHaste 5.7949, Crit 5.1176, Defense 1.8948
- above 440 Defense: Hit 17.9279, Expertise 11.6903, Dodge 7.6044, MeleeHaste 5.4861, Crit 4.2440, Defense 1.4139

## head (35 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hood of Fractured Halls (278972) | 114.6 |  |  |  | 114.6 | 103.4 | 69.1 | 123.5 | 104.6 | top |  |
| 2 | Roostkeeper's Visage (278273) | 108.1 |  |  |  | 108.1 | 99.6 | 93.6 | 120.3 | 96.6 | top |  |
| 3 | Grovekeeper Headdress (280986) | 94.4 |  |  | 13.5 | 107.9 | 102.5 | 104.1 | 117.4 | 100.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Mask of Festering Madness (278237) | 102.2 |  |  |  | 102.2 | 91.1 | 64.8 | 111.8 | 95.2 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 103.2 |  |  |  | 103.2 | 95.6 | 73.3 | 111.7 | 94.2 | top |  |
| 6 | Starsong Circlet (278457) | 95.6 |  |  |  | 95.6 | 90.7 | 58.6 | 105.4 | 82.4 | top |  |
| 7 | Mask of the Unforgiven (13404) | 99.0 |  |  |  | 99.0 | 90.9 | 56.2 | 104.8 | 84.1 | top, guide |  |
| 8 | Mask of the Dreadmother (278936) | 96.2 |  |  |  | 96.2 | 86.8 | 85.7 | 104.6 | 89.2 | top |  |
| 9 | Grovekeeper Cowl (280998) | 79.1 |  |  | 11.4 | 90.5 | 87.2 | 70.8 | 100.2 | 82.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Feralheart Faceguard (226801) | 83.1 |  |  | 3.9 | 87.0 | 81.9 | 79.7 | 96.0 | 82.7 | top, guide |  |
| 11 | Helm of Fire (8348) | 47.7 | 42.0 |  |  | 89.6 | 84.4 | 80.2 | 95.0 | 87.2 | top |  |
| 12 | Outlaw's Collar (279253) | 84.7 |  |  |  | 84.7 | 79.3 | 69.3 | 93.5 | 79.2 | top, guide |  |
| 13 | Warbear Helm (252485) | 78.3 |  |  |  | 78.3 | 73.7 | 69.6 | 87.5 | 75.9 | top, guide |  |
| 14 | Grovekeeper Antlers (280992) | 76.9 |  |  | 1.5 | 78.4 | 73.6 | 68.0 | 86.8 | 75.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Tattered Leather Hood (18698) | 77.8 |  |  |  | 77.8 | 71.8 | 53.9 | 86.5 | 71.1 | top, guide |  |
| 16 | Feralheart Cap (226792) | 72.1 |  |  | 3.9 | 76.0 | 71.5 | 62.1 | 81.7 | 71.8 | top |  |
| 17 | Bone Ring Helm (14539) | 68.4 |  |  |  | 68.4 | 64.4 | 64.5 | 76.7 | 63.8 | top, guide |  |
| 18 | Shadowcraft Cap (16707) | 64.3 |  |  | 4.8 | 69.1 | 63.5 | 58.9 | 76.4 | 67.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Scarlet Executioner's Guise (284086) | 71.8 |  |  |  | 71.8 | 68.3 | 40.9 | 74.7 | 65.0 | top |  |
| 20 | Eye of Rend (12587) | 69.5 |  |  |  | 69.5 | 69.1 | 53.4 | 73.7 | 63.4 | top |  |
| 21 | Defias Enforcer's Mask (287019) | 64.4 |  |  |  | 64.4 | 61.4 | 51.1 | 73.2 | 58.1 | guide: set not in the sim |  |
| 26 | Stormrage Cover (16900) | 58.9 |  |  |  | 58.9 | 58.2 | 57.5 | 67.9 | 55.8 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Supreme Crown of the Champion (15439, suffix 990575) | 59.3 |  |  |  | 59.3 | 56.5 | 57.5 | 64.8 | 55.0 | top |  |
| 31 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 58.9 |  |  |  | 58.9 | 56.1 | 57.1 | 64.4 | 54.6 | top |  |
| 33 | Grand Crown of the Champion (15193, suffix 990575) | 58.7 |  |  |  | 58.7 | 55.8 | 56.9 | 64.2 | 54.4 | top |  |
| 36 | Grovekeeper Cover (280977) | 53.7 |  |  |  | 53.7 | 54.0 | 53.8 | 61.7 | 51.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 37 | Feralheart Headdress (226786) | 50.0 |  |  | 3.9 | 53.8 | 54.4 | 49.9 | 58.7 | 49.6 | set partner |  |
| 40 | Feralheart Cowl (226773) | 49.2 |  |  | 3.9 | 53.0 | 53.6 | 49.0 | 57.8 | 48.8 | set partner |  |
| 56 | Wildheart Cowl (16720) | 40.0 |  |  | 4.8 | 44.7 | 44.7 | 43.5 | 49.1 | 42.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Mask (16698) | 28.5 |  |  | 3.9 | 32.3 | 31.0 | 30.9 | 36.9 | 29.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Crown (16693) | 26.8 |  |  | 3.9 | 30.6 | 29.4 | 29.2 | 34.8 | 28.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Crown (16686) | 24.6 |  |  | 3.9 | 28.5 | 27.2 | 26.6 | 32.2 | 25.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | The Postmaster's Band (13390) | 24.0 |  |  | 4.5 | 28.6 | 27.5 | 27.1 | 32.1 | 26.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 132 | Twilight Cultist Cowl (20408) | 12.0 |  |  |  | 12.0 | 12.9 | 12.5 | 13.0 | 11.9 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 55.9 |  |  |  | 55.9 | 46.4 | 18.5 | 60.7 | 47.6 | top |  |
| 2 | Gorget of Remorse (278475) | 49.8 |  |  |  | 49.8 | 43.4 | 24.4 | 56.4 | 41.4 | top |  |
| 3 | Great Bear's Mark (278323) | 45.8 |  |  |  | 45.8 | 38.6 | 30.9 | 52.1 | 37.6 | top |  |
| 4 | Horn of Ve'han (275736) | 47.5 |  |  |  | 47.5 | 40.0 | 21.1 | 50.9 | 38.5 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 45.2 |  |  |  | 45.2 | 37.5 | 15.4 | 48.1 | 36.0 | top |  |
| 6 | Locket of Forbidden Love (279498) | 42.9 |  |  |  | 42.9 | 36.8 | 20.1 | 47.9 | 34.5 | top |  |
| 7 | Skywarden Pendant (278298) | 41.8 |  |  |  | 41.8 | 34.5 | 13.9 | 44.6 | 35.7 | top |  |
| 8 | Oath of Elune (278538) | 37.2 |  |  |  | 37.2 | 32.9 | 34.2 | 42.0 | 33.2 | top |  |
| 9 | Star of Mystaria (12103) | 35.9 |  |  |  | 35.9 | 30.8 | 10.0 | 38.8 | 29.1 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 33.9 |  |  |  | 33.9 | 29.8 | 14.3 | 37.5 | 28.5 | top |  |
| 11 | Beads of Ogre Might (22150) | 33.9 |  |  |  | 33.9 | 29.9 | 12.9 | 35.8 | 29.0 | top, guide |  |
| 12 | Pendant of Celerity (22340) | 31.0 |  |  |  | 31.0 | 24.7 | 6.5 | 32.8 | 26.2 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 29.6 |  |  |  | 29.6 | 23.0 | 18.5 | 32.7 | 28.7 | top, current |  |
| 14 | Nacreous Shell Necklace (22403) | 29.3 |  |  |  | 29.3 | 25.1 | 9.1 | 31.9 | 23.7 | top |  |
| 15 | Sentimental Locket (276740) | 29.4 |  |  |  | 29.4 | 25.9 | 9.0 | 31.7 | 25.5 | top |  |
| 16 | Talisman of Evasion (13177) | 26.3 |  |  |  | 26.3 | 20.5 | 20.4 | 28.6 | 22.7 | top, guide |  |
| 17 | Evil Eye Pendant (18381) | 26.0 |  |  |  | 26.0 | 17.8 | 17.0 | 27.2 | 22.3 | top, guide |  |
| 18 | King's Covenant (278495) | 25.2 |  |  |  | 25.2 | 21.3 | 3.4 | 26.5 | 19.8 | top |  |
| 19 | Medallion of Grand Marshal Morris (13091) | 25.1 |  |  |  | 25.1 | 19.4 | 23.0 | 26.5 | 19.9 | top, guide |  |
| 20 | Artifact Seeker's Pendant (277202) | 23.3 |  |  |  | 23.3 | 19.8 | 17.9 | 26.3 | 22.4 | top |  |
| 21 | Eskhandar's Collar (18205) | 21.3 |  |  | 3.5 | 24.8 | 24.3 | 19.7 | 25.8 | 22.4 | top |  |
| 22 | Verek's Collar (11755) | 22.8 |  |  |  | 22.8 | 20.3 | 20.7 | 25.6 | 20.4 | top |  |
| 23 | Whisperchain Amulet (278453) | 21.5 |  |  |  | 21.5 | 21.0 | 17.5 | 24.8 | 19.6 | top |  |
| 25 | Mark of Captivity (287024) | 22.4 |  |  |  | 22.4 | 18.9 | 20.4 | 24.3 | 19.4 | top |  |
| 26 | Riptide Pendant (278933) | 22.7 |  |  |  | 22.7 | 22.1 | 16.9 | 23.2 | 20.6 | top |  |
| 28 | Prismatic Pendant of the Champion (12048, suffix 990417) | 19.5 |  |  |  | 19.5 | 17.0 | 17.9 | 21.6 | 17.4 | top |  |
| 31 | Vermilion Necklace of the Champion (12027, suffix 990421) | 18.2 |  |  |  | 18.2 | 15.7 | 16.7 | 20.1 | 16.1 | top |  |
| 32 | Granite Necklace of the Champion (12036, suffix 990421) | 18.2 |  |  |  | 18.2 | 15.7 | 16.7 | 20.1 | 16.1 | top |  |
| 33 | Jungle Necklace of the Champion (12046, suffix 990421) | 18.2 |  |  |  | 18.2 | 15.7 | 16.7 | 20.1 | 16.1 | top |  |
| 75 | Lei of Lilies (1315) | 8.8 |  |  |  | 8.8 | 8.1 | 8.6 | 10.7 | 8.2 | unvalued: unmodelled use |  |

## shoulder (38 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Doomwarden Spaulders (278987) | 96.8 |  |  |  | 96.8 | 88.6 | 79.2 | 107.6 | 84.9 | top |  |
| 2 | Grovekeeper Spaulders (280987) | 84.5 |  |  | 13.5 | 98.0 | 91.0 | 90.1 | 106.3 | 92.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Grovekeeper Spaulders (273898) | 72.7 |  |  | 13.5 | 86.2 | 80.6 | 80.2 | 93.4 | 81.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 84.7 |  |  |  | 84.7 | 75.9 | 76.3 | 92.1 | 77.5 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 81.1 |  |  |  | 81.1 | 73.8 | 53.7 | 89.7 | 75.0 | top |  |
| 6 | Twin Fang Mantle (278660) | 76.3 |  |  |  | 76.3 | 70.5 | 57.3 | 82.9 | 71.9 | top |  |
| 7 | Auroral Epaulets (278607) | 76.2 |  |  |  | 76.2 | 71.0 | 35.9 | 81.0 | 65.6 | top |  |
| 8 | Defiler's Leather Shoulders (20194) | 69.4 |  |  | 4.0 | 73.5 | 69.5 | 64.4 | 80.9 | 71.6 | top, guide |  |
| 9 | Truestrike Shoulders (12927) | 72.4 |  |  |  | 72.4 | 68.5 | 42.7 | 77.4 | 64.8 | top, guide |  |
| 10 | Grovekeeper Mantle (280993) | 66.9 |  |  | 1.5 | 68.4 | 65.4 | 61.5 | 76.1 | 66.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Feralheart Pauldrons (226798) | 65.7 |  |  | 3.9 | 69.5 | 65.3 | 64.2 | 75.8 | 65.6 | top, guide |  |
| 12 | Defiler's Lizardhide Shoulders (20175) | 65.2 |  |  | 2.0 | 67.2 | 64.4 | 60.3 | 74.5 | 64.6 | top |  |
| 13 | Darkspear Pauldrons (272105) | 67.7 |  |  |  | 67.7 | 61.4 | 51.4 | 73.6 | 64.3 | top, guide |  |
| 14 | Deepburn Mantle (278946) | 65.3 |  |  |  | 65.3 | 61.4 | 33.0 | 69.4 | 55.8 | top |  |
| 15 | Feralheart Spaulders (226778) | 59.0 |  |  | 3.9 | 62.9 | 60.2 | 43.5 | 68.5 | 56.5 | top |  |
| 16 | Grovekeeper Shoulderpads (280999) | 49.4 |  |  | 11.4 | 60.8 | 61.8 | 58.7 | 68.3 | 56.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Death's Clutch (14503) | 61.2 |  |  |  | 61.2 | 56.7 | 43.4 | 66.4 | 56.8 | top |  |
| 18 | Grovekeeper Mantle (273890) | 57.7 |  |  | 1.5 | 59.3 | 56.8 | 53.6 | 65.9 | 57.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 19 | Shadowcraft Spaulders (16708) | 55.4 |  |  | 4.8 | 60.1 | 54.1 | 45.9 | 65.7 | 57.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Golden Mantle of the Dawn (19058) | 57.6 |  |  |  | 57.6 | 54.5 | 51.1 | 63.9 | 56.0 | top |  |
| 21 | Dreamless Sky Epaulets (278441) | 58.5 |  |  |  | 58.5 | 53.3 | 30.3 | 63.8 | 49.9 | top |  |
| 22 | Grovekeeper Shoulderpads (273886) | 43.8 |  |  | 11.4 | 55.1 | 56.1 | 53.0 | 61.8 | 50.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 23 | Wyrmhide Spaulders (12082) | 57.9 |  |  |  | 57.9 | 54.5 | 29.0 | 61.0 | 50.9 | top |  |
| 24 | Feralheart Epaulets (226790) | 52.6 |  |  | 3.9 | 56.5 | 54.1 | 48.5 | 60.9 | 53.8 | top |  |
| 29 | Stormshroud Shoulders (15058) | 48.8 |  |  |  | 48.8 | 50.0 | 45.3 | 53.8 | 45.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 30 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 47.3 |  |  |  | 47.3 | 44.7 | 42.0 | 53.3 | 45.7 | guide |  |
| 33 | Grovekeeper Pauldrons (280976) | 46.1 |  |  |  | 46.1 | 46.7 | 46.3 | 52.6 | 44.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 34 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 47.9 |  |  |  | 47.9 | 46.3 | 46.7 | 52.3 | 44.9 | top |  |
| 35 | Supreme Shoulders of the Champion (15441, suffix 990458) | 47.9 |  |  |  | 47.9 | 46.3 | 46.7 | 52.3 | 44.9 | top |  |
| 37 | Mighty Spaulders of the Champion (10153, suffix 990374) | 47.2 |  |  |  | 47.2 | 45.7 | 46.2 | 51.7 | 44.2 | top |  |
| 46 | Grovekeeper Pauldrons (273894) | 40.4 |  |  |  | 40.4 | 40.9 | 40.7 | 46.2 | 38.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Feralheart Mantle (226785) | 37.5 |  |  | 3.9 | 41.4 | 41.7 | 41.3 | 46.1 | 39.4 | set partner |  |
| 49 | Defias Enforcer's Shoulderpads (276741) | 42.5 |  |  |  | 42.5 | 43.2 | 39.8 | 45.8 | 40.7 | unvalued: set not in the sim |  |
| 58 | Wildheart Spaulders (16718) | 33.5 |  |  | 4.8 | 38.3 | 38.5 | 37.8 | 42.4 | 36.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Mantle (16701) | 25.7 |  |  | 3.9 | 29.5 | 28.7 | 28.7 | 33.6 | 27.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Mantle (16689) | 19.1 |  |  | 3.9 | 23.0 | 22.3 | 21.8 | 25.7 | 21.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Mantle (16695) | 17.3 |  |  | 3.9 | 21.2 | 20.6 | 20.1 | 23.4 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Mantle (20406) | 11.1 |  |  |  | 11.1 | 11.9 | 11.5 | 12.0 | 10.9 | unvalued: set not in the sim |  |

## back (28 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 63.6 |  |  |  | 63.6 | 54.7 | 41.8 | 71.8 | 51.8 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 62.9 |  |  |  | 62.9 | 53.3 | 28.7 | 68.4 | 55.8 | top, guide |  |
| 3 | Regent's Veil (278550) | 61.7 |  |  |  | 61.7 | 55.6 | 40.7 | 67.5 | 53.9 | top |  |
| 4 | Cloak of the Unerring (278412) | 56.7 |  |  |  | 56.7 | 51.0 | 32.1 | 61.0 | 51.4 | top |  |
| 5 | Eskhandar's Pelt (18204) | 50.3 |  |  | 3.5 | 53.8 | 50.9 | 30.1 | 56.4 | 46.8 | top |  |
| 6 | Stalwart Cloak (272415) | 46.8 |  |  |  | 46.8 | 43.9 | 28.2 | 52.1 | 41.1 | top, guide |  |
| 7 | Astral Veil (278539) | 44.2 |  |  |  | 44.2 | 40.2 | 22.4 | 48.4 | 37.8 | top |  |
| 8 | Howler's Furs (272414) | 44.4 |  |  |  | 44.4 | 41.0 | 23.6 | 47.2 | 39.4 | top, guide |  |
| 9 | Decayer's Drape (278270) | 42.1 |  |  |  | 42.1 | 39.7 | 20.9 | 46.3 | 34.5 | top |  |
| 10 | Shifting Cloak (18511) | 38.8 |  |  |  | 38.8 | 33.6 | 29.7 | 44.0 | 37.2 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 35.4 |  |  |  | 35.4 | 31.1 | 27.8 | 39.2 | 33.7 | top |  |
| 12 | Redoubt Cloak (18495) | 35.1 |  |  |  | 35.1 | 31.1 | 33.8 | 38.7 | 30.6 | top, guide |  |
| 13 | Pale Moon Cloak (18734) | 34.0 |  |  |  | 34.0 | 32.5 | 27.0 | 38.6 | 32.5 | top |  |
| 14 | Chromatic Cloak (18509) | 33.4 |  |  |  | 33.4 | 31.0 | 26.0 | 37.8 | 28.9 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 32.8 |  |  |  | 32.8 | 30.3 | 28.4 | 37.0 | 31.6 | top, guide |  |
| 16 | Cloak of Flames (3475) | 34.7 |  |  |  | 34.7 | 30.5 | 13.5 | 36.9 | 28.4 | top |  |
| 17 | Cloak of the Tidemistress (276737) | 32.2 |  |  |  | 32.2 | 30.7 | 23.0 | 36.4 | 28.8 | top |  |
| 18 | Drape of the Black Thorn (278215) | 33.9 |  |  |  | 33.9 | 33.9 | 28.9 | 36.0 | 31.4 | top |  |
| 19 | Predator's Shroud (287044) | 30.6 |  |  |  | 30.6 | 27.5 | 25.4 | 34.4 | 29.4 | top |  |
| 20 | Phantom Commander Cloak (278259) | 31.6 |  |  |  | 31.6 | 25.3 | 19.7 | 34.0 | 31.0 | top |  |
| 21 | Arcanoweave Cloak (272411) | 31.9 |  |  |  | 31.9 | 28.8 | 12.2 | 33.8 | 26.7 | top |  |
| 22 | Shadow Prowler's Cloak (22269) | 30.1 |  |  |  | 30.1 | 25.4 | 22.1 | 33.8 | 29.1 | top |  |
| 23 | The Emperor's New Cape (11930) | 29.1 |  |  |  | 29.1 | 26.3 | 25.1 | 33.5 | 27.8 | top |  |
| 24 | Deathguard's Cloak (20068) | 30.8 |  |  |  | 30.8 | 29.0 | 26.6 | 33.5 | 30.1 | top |  |
| 25 | Bloodmoon Cloak (12967) | 29.4 |  |  |  | 29.4 | 27.4 | 29.0 | 33.4 | 27.4 | top |  |
| 26 | Fel Cape (279269) | 29.6 |  |  |  | 29.6 | 29.8 | 26.2 | 32.6 | 26.8 | top |  |
| 28 | Phantasmal Cloak (18689) | 26.5 |  |  |  | 26.5 | 26.6 | 25.8 | 29.5 | 25.7 | top |  |
| 41 | Cloak of Warding (18413) | 24.7 |  |  |  | 24.7 | 23.9 | 25.5 | 27.0 | 21.8 | top, guide |  |

## chest (37 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 134.7 |  |  |  | 134.7 | 116.2 | 64.7 | 146.9 | 118.8 | top |  |
| 2 | Tunic of the Restless (278449) | 117.3 |  |  |  | 117.3 | 105.4 | 77.4 | 129.9 | 109.6 | top |  |
| 3 | Grovekeeper Armor (280988) | 102.4 |  |  | 13.5 | 115.9 | 108.9 | 107.2 | 126.1 | 110.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Breastplate of Bloodthirst (12757) | 108.9 |  |  |  | 108.9 | 98.0 | 73.8 | 118.4 | 102.2 | top |  |
| 5 | Dreambound Husk (278429) | 108.6 |  |  |  | 108.6 | 99.3 | 97.1 | 115.9 | 101.3 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 108.3 |  |  |  | 108.3 | 101.6 | 72.9 | 114.5 | 99.6 | top |  |
| 7 | Grovekeeper Vest (281000) | 92.3 |  |  | 11.4 | 103.7 | 100.3 | 78.8 | 114.0 | 94.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Feralheart Armor (226804) | 93.7 |  |  | 3.9 | 97.6 | 92.5 | 90.3 | 107.5 | 92.6 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 91.7 |  |  | 1.5 | 93.2 | 87.1 | 80.2 | 103.2 | 90.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 95.6 |  |  |  | 95.6 | 84.4 | 55.2 | 101.5 | 88.0 | top |  |
| 11 | Shadowcraft Tunic (16721) | 85.1 |  |  | 4.8 | 89.9 | 81.1 | 62.2 | 98.0 | 84.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 77.3 |  |  | 3.9 | 81.2 | 77.6 | 68.3 | 87.3 | 77.1 | top |  |
| 13 | Songbird Blouse (13378) | 79.1 |  |  |  | 79.1 | 73.0 | 71.9 | 86.2 | 74.0 | top, guide |  |
| 14 | Robe of Withered Boughs (278236) | 74.7 |  |  |  | 74.7 | 68.2 | 35.5 | 80.8 | 63.8 | top |  |
| 15 | Demonhide Harness (278608) | 68.2 |  |  |  | 68.2 | 69.5 | 65.0 | 75.4 | 63.7 | top |  |
| 16 | Robes of Dark Summons (280057) | 68.9 |  |  |  | 68.9 | 63.3 | 34.3 | 74.8 | 59.6 | top |  |
| 17 | Ghansurok Hide Tunic (275708) | 66.5 |  |  |  | 66.5 | 60.9 | 55.0 | 74.7 | 65.2 | top |  |
| 18 | Timbermaw Tunic (252484) | 72.3 |  |  |  | 72.3 | 69.2 | 57.1 | 74.5 | 70.2 | top, guide |  |
| 19 | Grovekeeper Chestguard (280974) | 64.2 |  |  |  | 64.2 | 64.8 | 64.3 | 73.4 | 61.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Cadaverous Armor (14637) | 58.7 |  |  | 10.2 | 68.9 | 70.0 | 66.3 | 73.1 | 68.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 21 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 66.9 |  |  |  | 66.9 | 64.5 | 65.3 | 73.1 | 62.5 | top |  |
| 22 | Supreme Breastplate of the Champion (15442, suffix 990595) | 66.9 |  |  |  | 66.9 | 64.5 | 65.3 | 73.1 | 62.5 | top |  |
| 24 | Mighty Tunic of the Champion (10151, suffix 990575) | 65.2 |  |  |  | 65.2 | 62.8 | 63.7 | 71.2 | 60.9 | top |  |
| 25 | Nightbrace Tunic (12603) | 65.4 |  |  |  | 65.4 | 62.5 | 57.4 | 71.6 | 63.0 | top |  |
| 26 | Nightshade Tunic of the Champion (10220, suffix 990575) | 64.6 |  |  |  | 64.6 | 62.2 | 63.1 | 70.6 | 60.3 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 64.6 |  |  |  | 64.6 | 59.2 | 52.8 | 70.4 | 63.3 | top, unvalued: set not in the sim |  |
| 28 | Grand Breastplate of the Champion (15195, suffix 990575) | 64.2 |  |  |  | 64.2 | 61.8 | 62.7 | 70.2 | 59.9 | top |  |
| 29 | Peerless Armor of the Champion (15433, suffix 990575) | 63.9 |  |  |  | 63.9 | 61.4 | 62.3 | 69.8 | 59.5 | top |  |
| 32 | Feralheart Embrace (226783) | 56.2 |  |  | 3.9 | 60.1 | 61.7 | 61.3 | 67.7 | 57.2 | set partner |  |
| 33 | Feralheart Vest (226776) | 55.3 |  |  | 3.9 | 59.1 | 60.4 | 56.5 | 66.7 | 53.5 | set partner |  |
| 55 | Wildheart Vest (16706) | 46.5 |  |  | 4.8 | 51.3 | 51.7 | 51.0 | 56.9 | 48.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Stormshroud Armor (15056) | 51.3 |  |  |  | 51.3 | 54.3 | 44.7 | 53.6 | 46.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 76 | Dreadmist Robe (16700) | 38.0 |  |  | 3.9 | 41.8 | 40.9 | 39.4 | 48.1 | 37.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Robe (16690) | 30.2 |  |  | 3.9 | 34.1 | 33.1 | 32.8 | 38.5 | 31.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | The Postmaster's Tunic (13388) | 29.5 |  |  | 4.5 | 34.1 | 33.3 | 33.1 | 38.4 | 31.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Magister's Robes (16688) | 27.0 |  |  | 3.9 | 30.9 | 29.9 | 29.3 | 34.6 | 28.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 14.7 |  |  |  | 14.7 | 15.8 | 15.3 | 15.9 | 14.5 | unvalued: set not in the sim |  |

## wrist (31 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 76.6 |  |  |  | 76.6 | 66.8 | 38.4 | 83.1 | 68.5 | top, current | yes |
| 2 | Destructive Bindings (278948) | 74.0 |  |  |  | 74.0 | 65.3 | 41.2 | 78.9 | 67.3 | top |  |
| 3 | Astral Bindings (278300) | 63.2 |  |  |  | 63.2 | 57.1 | 50.3 | 71.0 | 54.7 | top |  |
| 4 | Stillwind's Bindings (278502) | 63.4 |  |  |  | 63.4 | 56.4 | 36.9 | 69.3 | 57.6 | top |  |
| 5 | Blackmist Armguards (12966) | 53.8 |  |  |  | 53.8 | 50.6 | 34.1 | 59.5 | 48.8 | top, guide |  |
| 6 | Feralheart Wristguards (226796) | 42.8 |  |  | 3.9 | 46.7 | 43.5 | 42.9 | 51.1 | 44.1 | top, guide |  |
| 7 | Dreamsap Wristguards (278542) | 46.6 |  |  |  | 46.6 | 43.5 | 27.0 | 50.6 | 40.7 | top |  |
| 8 | Forest Stalker's Bracers (19587) | 44.7 |  |  |  | 44.7 | 39.4 | 34.2 | 48.7 | 43.7 | top |  |
| 9 | Bands of the Abyss (278435) | 42.1 |  |  |  | 42.1 | 37.6 | 33.1 | 46.1 | 41.1 | top |  |
| 10 | Black Court Bindings (279047) | 40.9 |  |  |  | 40.9 | 37.7 | 21.6 | 44.6 | 35.5 | top |  |
| 11 | Magistrate's Cuffs (18726) | 40.4 |  |  |  | 40.4 | 36.8 | 39.3 | 44.4 | 35.9 | top |  |
| 12 | Moonwake Bands (278210) | 39.7 |  |  |  | 39.7 | 36.4 | 20.4 | 43.4 | 34.4 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 39.1 |  |  |  | 39.1 | 34.4 | 29.8 | 42.6 | 38.2 | top |  |
| 14 | Feralheart Bands (226788) | 35.1 |  |  | 3.9 | 39.0 | 36.4 | 33.5 | 42.4 | 37.6 | top |  |
| 15 | Malefic Bracers (18700) | 36.7 |  |  |  | 36.7 | 33.9 | 33.5 | 41.4 | 34.4 | top, guide |  |
| 16 | Yeti Hide Bracers (19113) | 37.1 |  |  |  | 37.1 | 34.7 | 32.5 | 41.3 | 35.9 | top |  |
| 17 | Shadowcraft Bracers (16710) | 32.5 |  |  | 4.8 | 37.2 | 33.3 | 30.0 | 40.8 | 36.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Bracers of the Eclipse (18375) | 36.1 |  |  |  | 36.1 | 33.4 | 30.1 | 39.3 | 35.3 | top |  |
| 19 | Wristguards of Renown (22204) | 35.6 |  |  |  | 35.6 | 32.8 | 29.8 | 39.1 | 34.7 | top |  |
| 20 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 34.6 |  |  |  | 34.6 | 29.7 | 26.7 | 39.0 | 31.3 | top |  |
| 21 | Darkwater Bracers of the Monkey (10800, suffix 609) | 31.9 |  |  |  | 31.9 | 29.1 | 27.0 | 36.5 | 31.4 | top |  |
| 22 | War Painted Cuffs (277222) | 31.9 |  |  |  | 31.9 | 29.1 | 31.1 | 34.7 | 28.3 | top |  |
| 24 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 31.1 |  |  |  | 31.1 | 29.7 | 30.2 | 34.1 | 28.9 | top |  |
| 25 | Mighty Armsplints of the Champion (10147, suffix 990421) | 30.9 |  |  |  | 30.9 | 29.5 | 30.0 | 33.9 | 28.8 | top |  |
| 26 | Supreme Bracers of the Champion (15436, suffix 990421) | 30.9 |  |  |  | 30.9 | 29.5 | 30.0 | 33.9 | 28.8 | top |  |
| 39 | Feralheart Wraps (226775) | 22.9 |  |  | 3.9 | 26.8 | 26.7 | 26.5 | 29.8 | 25.4 | set partner |  |
| 42 | Feralheart Bindings (226782) | 22.8 |  |  | 3.9 | 26.6 | 26.7 | 26.5 | 29.6 | 25.4 | set partner |  |
| 63 | Wildheart Bracers (16714) | 17.0 |  |  | 4.8 | 21.8 | 21.8 | 20.6 | 23.0 | 20.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Bracers (16703) | 16.3 |  |  | 3.9 | 20.2 | 19.4 | 19.5 | 22.9 | 18.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Magister's Bindings (16683) | 14.1 |  |  | 3.9 | 18.0 | 17.6 | 16.4 | 20.3 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Devout Bracers (16697) | 13.4 |  |  | 3.9 | 17.3 | 16.8 | 16.9 | 19.4 | 16.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (36 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 101.4 |  |  |  | 101.4 | 89.1 | 69.1 | 113.1 | 87.2 | top |  |
| 2 | Gloves of Bitter Service (278464) | 104.6 |  |  |  | 104.6 | 93.7 | 70.1 | 113.0 | 89.9 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 87.7 |  |  | 13.5 | 101.2 | 93.4 | 85.1 | 111.4 | 90.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Mooncrusher Handguards (278924) | 88.7 |  |  |  | 88.7 | 81.5 | 72.9 | 99.0 | 77.9 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 73.9 |  |  | 13.5 | 87.4 | 81.2 | 74.2 | 96.0 | 78.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Songwood Grasps (278941) | 85.3 |  |  |  | 85.3 | 77.6 | 43.9 | 91.7 | 74.2 | top |  |
| 7 | Godhunter Grips (278390) | 74.0 |  |  |  | 74.0 | 67.1 | 53.2 | 80.3 | 70.3 | top |  |
| 8 | Feralheart Grips (226802) | 66.3 |  |  | 3.9 | 70.2 | 64.4 | 63.8 | 76.5 | 65.1 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 66.8 |  |  |  | 66.8 | 61.5 | 51.4 | 71.6 | 63.8 | top |  |
| 10 | Raider Gloves (272099) | 64.7 |  |  |  | 64.7 | 57.1 | 50.4 | 71.2 | 63.1 | top |  |
| 11 | Grovekeeper Mitts (280997) | 62.1 |  |  | 1.5 | 63.6 | 58.7 | 53.8 | 70.7 | 61.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Devilsaur Gauntlets (15063) | 39.6 |  |  | 22.5 | 62.1 | 63.2 | 57.6 | 64.0 | 59.8 | top |  |
| 13 | Quickdraw Gloves (18377) | 57.7 |  |  |  | 57.7 | 51.7 | 51.1 | 62.7 | 52.5 | top |  |
| 14 | Vaelorian's Clutches (278264) | 57.0 |  |  |  | 57.0 | 50.4 | 44.8 | 62.6 | 53.5 | top |  |
| 15 | Grovekeeper Mitts (273889) | 54.3 |  |  | 1.5 | 55.8 | 51.6 | 47.4 | 62.1 | 53.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Plaguebat Fur Gloves (18744) | 54.7 |  |  |  | 54.7 | 49.1 | 47.7 | 61.6 | 52.0 | top |  |
| 17 | Raider Gloves (272100) | 55.4 |  |  |  | 55.4 | 49.0 | 43.1 | 60.8 | 54.0 | top, guide |  |
| 18 | Grovekeeper Grips (281003) | 42.2 |  |  | 11.4 | 53.5 | 53.7 | 53.4 | 60.0 | 51.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 49.5 |  |  |  | 49.5 | 46.6 | 43.8 | 56.1 | 47.8 | top, guide |  |
| 20 | Grimm's Packing Gloves (276395) | 50.0 |  |  |  | 50.0 | 46.3 | 30.7 | 55.8 | 44.1 | top |  |
| 21 | Mirewoven Mitts (278413) | 50.5 |  |  |  | 50.5 | 46.0 | 26.6 | 55.3 | 43.3 | top |  |
| 22 | Feralheart Fists (226793) | 45.9 |  |  | 3.9 | 49.8 | 46.2 | 42.2 | 54.1 | 48.2 | set partner |  |
| 23 | Grovekeeper Grips (273885) | 37.1 |  |  | 11.4 | 48.5 | 48.6 | 48.3 | 54.1 | 46.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Shadowcraft Gloves (16712) | 44.9 |  |  | 4.8 | 49.7 | 46.0 | 42.1 | 54.0 | 48.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Rothide Handguards (278430) | 46.3 |  |  |  | 46.3 | 46.0 | 45.8 | 53.9 | 44.5 | top |  |
| 26 | Timbermaw Brawlers (19049) | 50.0 |  |  |  | 50.0 | 46.2 | 41.0 | 53.7 | 49.2 | top |  |
| 27 | Grovekeeper Handguards (280965) | 48.2 |  |  |  | 48.2 | 48.7 | 44.5 | 53.7 | 44.2 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Dreadmist Wraps (16705) | 44.5 |  |  | 3.9 | 48.4 | 44.5 | 28.5 | 53.0 | 42.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Cadaverous Gloves (14640) | 39.1 |  |  | 10.2 | 49.3 | 50.0 | 47.7 | 52.1 | 48.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 31 | Stormshroud Gloves (21278) | 49.3 |  |  |  | 49.3 | 48.1 | 27.2 | 51.2 | 42.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 37 | Grovekeeper Handguards (273893) | 43.0 |  |  |  | 43.0 | 43.6 | 39.4 | 47.7 | 39.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Feralheart Hands (226777) | 31.3 |  |  | 3.9 | 35.1 | 35.2 | 34.8 | 39.2 | 33.3 | set partner |  |
| 61 | Feralheart Gauntlets (226784) | 30.2 |  |  | 3.9 | 34.1 | 34.3 | 34.0 | 37.9 | 32.5 | set partner |  |
| 95 | Wildheart Gloves (16717) | 20.7 |  |  | 4.8 | 25.5 | 26.3 | 25.6 | 27.3 | 24.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Gloves (16684) | 18.0 |  |  | 3.9 | 21.9 | 21.2 | 21.1 | 24.5 | 20.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Gloves (16692) | 17.7 |  |  | 3.9 | 21.6 | 21.1 | 21.1 | 24.1 | 20.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 87.0 |  |  |  | 87.0 | 77.2 | 52.2 | 94.4 | 80.0 | top |  |
| 2 | Cord of Ancient Burden (278497) | 85.1 |  |  |  | 85.1 | 71.7 | 69.4 | 91.7 | 77.7 | top, current | yes |
| 3 | Moonsplitter Cord (278308) | 71.0 |  |  |  | 71.0 | 61.9 | 35.7 | 75.1 | 63.0 | top |  |
| 4 | Wildkeeper's Cord (278204) | 67.2 |  |  |  | 67.2 | 62.4 | 37.9 | 73.3 | 58.5 | top |  |
| 5 | Feralheart Waistguard (226797) | 61.3 |  |  | 3.9 | 65.2 | 58.8 | 58.4 | 70.6 | 60.4 | top, guide |  |
| 6 | Winterhide Cinch (278616) | 61.5 |  |  |  | 61.5 | 58.7 | 45.1 | 68.1 | 53.5 | top |  |
| 7 | Feralheart Girdle (226789) | 58.9 |  |  | 3.9 | 62.7 | 57.3 | 42.6 | 67.9 | 57.8 | top, guide |  |
| 8 | Shifter's Belt (272396) | 56.4 |  |  |  | 56.4 | 49.6 | 43.1 | 61.5 | 55.2 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 53.8 |  |  |  | 53.8 | 47.2 | 48.5 | 58.4 | 48.3 | top |  |
| 10 | Cadaverous Belt (14636) | 41.8 |  |  | 10.2 | 52.0 | 52.1 | 49.9 | 55.9 | 51.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 11 | Dinosaur Hide Belt (287040) | 48.6 |  |  |  | 48.6 | 45.9 | 43.7 | 55.5 | 46.7 | top, guide |  |
| 12 | Webwoven Sash (278659) | 49.1 |  |  |  | 49.1 | 44.7 | 28.6 | 54.5 | 42.2 | top |  |
| 13 | Nagmara's Whipping Belt (11866) | 50.1 |  |  |  | 50.1 | 45.5 | 47.8 | 53.9 | 44.8 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 48.9 |  |  |  | 48.9 | 47.0 | 44.1 | 52.3 | 43.2 | top |  |
| 15 | Frostbite Girdle (14502) | 46.1 |  |  |  | 46.1 | 41.9 | 38.5 | 51.5 | 44.6 | top |  |
| 16 | Shadowcraft Belt (16713) | 42.6 |  |  | 4.8 | 47.4 | 43.6 | 39.7 | 51.5 | 46.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Flamescarred Girdle (13526) | 46.3 |  |  |  | 46.3 | 39.7 | 39.6 | 51.2 | 38.4 | top |  |
| 18 | Serpentine Sash (13118) | 46.0 |  |  |  | 46.0 | 41.9 | 38.2 | 50.9 | 44.7 | top |  |
| 19 | Might of the Timbermaw (19044) | 47.3 |  |  |  | 47.3 | 43.3 | 38.3 | 50.8 | 46.6 | top |  |
| 20 | Belt of the Trickster (22325) | 45.1 |  |  |  | 45.1 | 39.3 | 34.5 | 50.1 | 43.8 | top |  |
| 21 | Girdle of Beastial Fury (11686) | 47.4 |  |  |  | 47.4 | 44.3 | 44.1 | 49.8 | 44.0 | top |  |
| 22 | Frostwolf Leather Belt (19089) | 44.9 |  |  |  | 44.9 | 42.1 | 39.0 | 49.7 | 43.7 | top |  |
| 23 | Hivethrasher's Girdle (275614) | 42.7 |  |  |  | 42.7 | 40.7 | 39.6 | 49.1 | 41.1 | top, guide |  |
| 24 | Defiler's Leather Girdle (20190) | 40.8 |  |  | 4.0 | 44.9 | 46.4 | 40.5 | 46.8 | 42.5 | top |  |
| 26 | Adventurer's Belt of the Champion (10259, suffix 990374) | 41.5 |  |  |  | 41.5 | 39.5 | 40.2 | 45.5 | 38.5 | top |  |
| 27 | Elderwild Waistcord (279252) | 39.7 |  |  |  | 39.7 | 39.8 | 40.2 | 45.4 | 38.1 | top |  |
| 28 | Supreme Sash of the Champion (15434, suffix 990374) | 41.3 |  |  |  | 41.3 | 39.3 | 40.0 | 45.3 | 38.4 | top |  |
| 31 | Cloudrunner Girdle (13252) | 40.9 |  |  |  | 40.9 | 38.5 | 34.0 | 44.1 | 40.3 | guide |  |
| 35 | Feralheart Sash (226772) | 35.3 |  |  | 3.9 | 39.2 | 39.7 | 35.2 | 42.1 | 35.6 | set partner |  |
| 43 | Defiler's Lizardhide Girdle (20171) | 34.7 |  |  | 2.0 | 36.7 | 37.6 | 33.1 | 39.7 | 33.0 | set partner |  |
| 47 | Feralheart Cord (226780) | 31.0 |  |  | 3.9 | 34.9 | 34.7 | 34.5 | 39.0 | 33.0 | set partner |  |
| 55 | Wildheart Belt (16716) | 26.9 |  |  | 4.8 | 31.7 | 31.4 | 31.0 | 35.3 | 29.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Dreadmist Belt (16702) | 19.2 |  |  | 3.9 | 23.1 | 22.4 | 21.8 | 26.2 | 20.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Magister's Belt (16685) | 16.2 |  |  | 3.9 | 20.1 | 19.3 | 18.4 | 22.6 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Belt (16696) | 13.8 |  |  | 3.9 | 17.7 | 16.9 | 16.5 | 19.6 | 15.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 113.1 |  |  |  | 113.1 | 100.7 | 90.4 | 125.0 | 101.2 | top, guide |  |
| 2 | Grovekeeper Leggings (280989) | 100.7 |  |  | 13.5 | 114.2 | 105.4 | 102.3 | 123.7 | 108.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Dusksong Dungarees (278294) | 106.9 |  |  |  | 106.9 | 96.9 | 77.0 | 121.4 | 98.4 | top |  |
| 4 | Nightsaber Leggings (279488) | 106.9 |  |  |  | 106.9 | 96.0 | 74.2 | 118.6 | 99.5 | top |  |
| 5 | Leggings of the White Summit (278319) | 104.3 |  |  |  | 104.3 | 100.8 | 73.8 | 112.2 | 94.8 | top |  |
| 6 | Leggings of Forgotten Duty (278248) | 100.1 |  |  |  | 100.1 | 91.5 | 89.4 | 108.4 | 89.4 | top |  |
| 7 | Grovekeeper Leggings (273896) | 86.3 |  |  | 13.5 | 99.8 | 92.3 | 89.7 | 107.9 | 94.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Feralheart Legguards (226799) | 90.0 |  |  | 3.9 | 93.8 | 86.3 | 86.3 | 102.4 | 87.2 | top, guide |  |
| 9 | Outrider's Leather Pants (22740) | 89.0 |  |  |  | 89.0 | 82.2 | 72.5 | 98.8 | 84.3 | top |  |
| 10 | Grovekeeper Kilt (280995) | 82.1 |  |  | 1.5 | 83.6 | 78.8 | 73.1 | 92.8 | 80.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Plaguehound Leggings (18736) | 84.9 |  |  |  | 84.9 | 74.2 | 51.2 | 92.4 | 78.8 | top |  |
| 12 | Dreadspun Legwraps (278934) | 80.5 |  |  |  | 80.5 | 75.5 | 47.3 | 88.7 | 70.6 | top |  |
| 13 | Warstrife Leggings (11821) | 78.0 |  |  |  | 78.0 | 72.3 | 72.1 | 86.3 | 72.3 | top, guide |  |
| 14 | Blademaster Leggings (12963) | 79.4 |  |  |  | 79.4 | 78.0 | 54.9 | 84.7 | 71.8 | top |  |
| 15 | Outrider's Lizardhide Pants (22741) | 76.4 |  |  |  | 76.4 | 73.2 | 68.8 | 84.6 | 73.0 | top, guide |  |
| 16 | Wildweave Pants (278389) | 76.0 |  |  |  | 76.0 | 67.5 | 40.6 | 83.9 | 63.6 | top |  |
| 17 | Grovekeeper Kilt (273888) | 72.1 |  |  | 1.5 | 73.6 | 69.4 | 64.5 | 81.9 | 71.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 18 | Devilsaur Leggings (15062) | 54.8 |  |  | 22.5 | 77.3 | 78.6 | 72.0 | 80.1 | 74.7 | top |  |
| 19 | Grovekeeper Trousers (281001) | 59.0 |  |  | 11.4 | 70.4 | 70.6 | 70.3 | 79.2 | 67.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Leggings of Freedom and Sorrow (270115) | 70.9 |  |  |  | 70.9 | 62.7 | 62.0 | 77.8 | 65.3 | top |  |
| 21 | Defias Enforcer's Legguards (276746) | 71.8 |  |  |  | 71.8 | 60.9 | 38.3 | 77.5 | 62.9 | top, unvalued: set not in the sim |  |
| 22 | Cadaverous Leggings (14638) | 59.8 |  |  | 10.2 | 70.0 | 70.3 | 67.6 | 75.6 | 68.6 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 23 | Shadowcraft Pants (16709) | 62.2 |  |  | 4.8 | 66.9 | 60.6 | 55.1 | 73.9 | 65.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Feralheart Trousers (226791) | 62.3 |  |  | 3.9 | 66.2 | 63.3 | 59.3 | 72.4 | 64.0 | set partner |  |
| 25 | Crypt Stalker Leggings (13531) | 61.9 |  |  |  | 61.9 | 60.4 | 62.2 | 71.5 | 59.4 | top |  |
| 26 | Warbear Woolies (15065) | 66.0 |  |  |  | 66.0 | 61.1 | 54.4 | 70.9 | 64.9 | guide |  |
| 28 | Grovekeeper Trousers (273884) | 51.1 |  |  | 11.4 | 62.4 | 62.6 | 62.3 | 70.1 | 59.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Unbridled Leggings (18298) | 64.7 |  |  |  | 64.7 | 60.6 | 62.5 | 70.0 | 59.1 | top |  |
| 30 | Grovekeeper Legguards (280971) | 59.0 |  |  |  | 59.0 | 59.2 | 58.9 | 67.8 | 55.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Grovekeeper Legguards (273892) | 51.1 |  |  |  | 51.1 | 51.2 | 51.0 | 58.7 | 48.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Wildheart Kilt (16719) | 47.6 |  |  | 4.8 | 52.3 | 52.4 | 50.8 | 57.2 | 50.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Magister's Leggings (16687) | 46.4 |  |  | 3.9 | 50.3 | 46.7 | 32.1 | 55.1 | 44.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Feralheart Pants (226787) | 44.9 |  |  | 3.9 | 48.8 | 49.1 | 48.6 | 54.5 | 46.4 | set partner |  |
| 62 | Feralheart Kilt (226779) | 43.2 |  |  | 3.9 | 47.0 | 47.5 | 46.9 | 52.4 | 44.8 | set partner |  |
| 76 | Stormshroud Pants (15057) | 46.5 |  |  |  | 46.5 | 49.1 | 39.7 | 48.4 | 42.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 108 | Dreadmist Leggings (16699) | 28.7 |  |  | 3.9 | 32.6 | 31.8 | 31.9 | 37.0 | 30.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | The Postmaster's Trousers (13389) | 26.5 |  |  | 4.5 | 31.1 | 30.2 | 30.0 | 35.0 | 28.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 119 | Devout Skirt (16694) | 26.2 |  |  | 3.9 | 30.0 | 29.4 | 29.3 | 33.9 | 28.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 88.0 |  |  | 13.5 | 101.5 | 95.3 | 83.5 | 108.8 | 92.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 100.0 |  |  |  | 100.0 | 91.9 | 73.9 | 108.0 | 88.9 | top, current |  |
| 3 | Grovekeeper Treads (273899) | 77.0 |  |  | 13.5 | 90.5 | 85.0 | 74.7 | 96.8 | 82.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 87.2 |  |  |  | 87.2 | 81.0 | 50.0 | 95.3 | 76.0 | top |  |
| 5 | Grovekeeper Stompers (281002) | 66.1 |  |  | 11.4 | 77.5 | 74.7 | 58.2 | 84.9 | 70.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Drudge Boots (21532) | 70.4 |  |  |  | 70.4 | 66.5 | 61.9 | 79.4 | 69.1 | top |  |
| 7 | Grovekeeper Stompers (273887) | 58.6 |  |  | 11.4 | 69.9 | 67.4 | 52.6 | 76.5 | 64.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Grovekeeper Sandals (280996) | 67.1 |  |  | 1.5 | 68.6 | 62.8 | 56.9 | 76.0 | 66.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Stillwater Striders (278930) | 69.1 |  |  |  | 69.1 | 62.7 | 53.1 | 75.5 | 65.4 | top |  |
| 10 | Feralheart Treads (226803) | 64.3 |  |  | 3.9 | 68.2 | 64.4 | 63.2 | 75.3 | 64.9 | top, guide |  |
| 11 | Grovewalker Treads (278211) | 70.1 |  |  |  | 70.1 | 62.5 | 40.4 | 74.4 | 64.9 | top |  |
| 12 | Foreststalker Treads (278480) | 67.5 |  |  |  | 67.5 | 62.4 | 54.0 | 74.1 | 63.7 | top |  |
| 13 | Boots of Hidden Tracks (278503) | 65.3 |  |  |  | 65.3 | 57.6 | 50.9 | 72.3 | 63.5 | top |  |
| 14 | Grovekeeper Sandals (273891) | 58.4 |  |  | 1.5 | 59.9 | 55.0 | 49.9 | 66.4 | 58.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Ash Covered Boots (18716) | 58.9 |  |  |  | 58.9 | 53.9 | 51.6 | 65.8 | 55.5 | top, guide |  |
| 16 | Shadowcraft Boots (16711) | 54.5 |  |  | 4.8 | 59.2 | 53.0 | 43.4 | 64.7 | 56.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Defiler's Leather Boots (20186) | 53.3 |  |  | 4.0 | 57.3 | 54.6 | 51.5 | 63.5 | 55.7 | top |  |
| 18 | Boots of Ferocity (22472) | 58.5 |  |  |  | 58.5 | 53.3 | 52.1 | 63.2 | 54.6 | top, guide |  |
| 19 | Cadaverous Walkers (14641) | 46.9 |  |  | 10.2 | 57.1 | 57.6 | 56.7 | 62.8 | 55.7 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Feralheart Walkers (226794) | 51.5 |  |  | 3.9 | 55.4 | 52.0 | 48.2 | 60.5 | 53.4 | top |  |
| 22 | Defiler's Lizardhide Boots (20167) | 50.5 |  |  | 2.0 | 52.5 | 50.6 | 48.1 | 58.5 | 50.4 | set partner |  |
| 23 | Potent Treads (279906) | 53.5 |  |  |  | 53.5 | 49.8 | 51.0 | 58.0 | 48.4 | top |  |
| 24 | Coal Miner Boots (18043) | 52.3 |  |  |  | 52.3 | 48.5 | 48.9 | 57.3 | 47.3 | top |  |
| 32 | Grovekeeper Boots (280967) | 44.4 |  |  |  | 44.4 | 44.3 | 43.8 | 51.0 | 41.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Grovekeeper Boots (273895) | 39.0 |  |  |  | 39.0 | 39.0 | 38.5 | 44.8 | 36.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Defias Enforcer's Prowlers (287021) | 40.2 |  |  |  | 40.2 | 40.4 | 39.1 | 44.4 | 39.1 | unvalued: set not in the sim |  |
| 61 | Feralheart Galoshes (226774) | 35.1 |  |  | 3.9 | 39.0 | 39.1 | 38.6 | 43.4 | 36.9 | set partner |  |
| 63 | Feralheart Sandals (226781) | 34.9 |  |  | 3.9 | 38.7 | 39.0 | 38.6 | 43.1 | 36.9 | set partner |  |
| 71 | Wildheart Boots (16715) | 31.4 |  |  | 4.8 | 36.2 | 36.6 | 36.2 | 40.1 | 34.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Sandals (16704) | 26.6 |  |  | 3.9 | 30.4 | 29.7 | 30.0 | 34.8 | 28.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | The Postmaster's Treads (13391) | 24.9 |  |  | 4.5 | 29.4 | 28.5 | 28.5 | 33.4 | 27.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 110 | Devout Sandals (16691) | 19.7 |  |  | 3.9 | 23.6 | 23.2 | 23.1 | 26.4 | 22.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Boots (16682) | 18.3 |  |  | 3.9 | 22.1 | 21.6 | 21.4 | 24.7 | 20.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Stormcloth Boots (10039) | 17.4 |  |  |  | 17.4 | 17.4 | 17.6 | 20.0 | 16.7 | unvalued: set not in the sim |  |

## finger (36 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 56.2 |  |  |  | 56.2 | 46.6 | 20.2 | 61.4 | 48.3 | top |  |
| 2 | Band of Fallen Ambition (280212) | 55.3 |  |  |  | 55.3 | 45.5 | 15.2 | 57.6 | 47.9 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 48.5 |  |  |  | 48.5 | 39.9 | 34.4 | 55.8 | 38.5 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 45.9 |  |  |  | 45.9 | 37.5 | 31.8 | 52.6 | 36.1 | top |  |
| 5 | The Uncertain Circle (278945) | 42.5 |  |  |  | 42.5 | 32.9 | 21.1 | 49.7 | 36.9 | top |  |
| 6 | Ring of Root and Star (278506) | 42.3 |  |  |  | 42.3 | 35.6 | 27.0 | 49.0 | 34.1 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 42.2 |  |  |  | 42.2 | 34.5 | 28.4 | 48.5 | 33.0 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 43.3 |  |  |  | 43.3 | 38.7 | 21.6 | 46.6 | 38.0 | top |  |
| 9 | Cutthroat's Signet (272408) | 41.4 |  |  |  | 41.4 | 33.5 | 14.7 | 45.2 | 36.0 | top, current |  |
| 10 | Watcher's Signet of Ferocity (275976) | 40.4 |  |  |  | 40.4 | 36.1 | 19.1 | 43.5 | 35.2 | top |  |
| 11 | Band of the Better Half (284716) | 37.1 |  |  |  | 37.1 | 32.2 | 20.2 | 42.8 | 30.8 | top |  |
| 12 | Initiate's Signet of Vigilance (275971) | 36.8 |  |  |  | 36.8 | 29.8 | 23.3 | 42.4 | 28.3 | top |  |
| 13 | Don Julio's Band (19325) | 40.3 |  |  |  | 40.3 | 36.8 | 16.3 | 42.2 | 33.5 | top, guide |  |
| 14 | Nordrassil's Ward (279518) | 37.9 |  |  |  | 37.9 | 32.9 | 35.8 | 41.9 | 32.9 | top |  |
| 15 | Signet of Darkhallow (278981) | 37.4 |  |  |  | 37.4 | 32.8 | 12.0 | 41.2 | 29.3 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 37.4 |  |  |  | 37.4 | 33.2 | 16.4 | 40.1 | 32.3 | top |  |
| 17 | Ring of Last Light (278311) | 38.4 |  |  |  | 38.4 | 35.3 | 17.6 | 39.9 | 32.5 | top |  |
| 18 | Band of the Bound Wyrm (278395) | 36.3 |  |  |  | 36.3 | 31.6 | 10.9 | 39.3 | 29.8 | top |  |
| 19 | Initiate's Signet of Ferocity (275968) | 35.6 |  |  |  | 35.6 | 31.5 | 14.9 | 38.3 | 30.6 | top |  |
| 20 | Venomvessel Ring (280015) | 34.4 |  |  |  | 34.4 | 30.1 | 12.8 | 37.7 | 28.7 | top |  |
| 22 | Ring of Binding (18813) | 28.8 |  |  |  | 28.8 | 22.7 | 19.9 | 33.5 | 23.3 | top |  |
| 24 | Basaltus' Seal (278269) | 28.8 |  |  |  | 28.8 | 24.4 | 26.2 | 31.4 | 25.1 | top |  |
| 26 | Ring of Awareness (272409) | 29.6 |  |  |  | 29.6 | 24.0 | 26.7 | 31.2 | 24.7 | top, guide |  |
| 27 | Myrmidon's Signet (2246) | 26.0 |  |  |  | 26.0 | 22.6 | 20.8 | 29.5 | 25.0 | top, current |  |
| 28 | Band of the Steadfast Hero (22331) | 27.1 |  |  |  | 27.1 | 22.5 | 24.7 | 29.2 | 23.1 | top, guide |  |
| 29 | Naglering (11669) | 20.7 | 4.9 |  |  | 25.6 | 22.8 | 25.0 | 28.2 | 22.4 | top, guide |  |
| 30 | Ezra's Seal of Authenticity (276396) | 24.5 |  |  |  | 24.5 | 21.8 | 22.3 | 27.3 | 22.2 | top |  |
| 31 | Drakeclaw Band of Stamina (10795, suffix 287) | 20.8 |  |  |  | 20.8 | 17.7 | 19.7 | 23.7 | 17.9 | top |  |
| 32 | Purified Loop (278927) | 23.4 |  |  |  | 23.4 | 19.0 | 21.4 | 26.1 | 19.2 | top |  |
| 35 | Band of Flesh (13373) | 21.0 |  |  |  | 21.0 | 19.2 | 18.8 | 24.6 | 19.9 | guide |  |
| 37 | Ring of Demonic Potency (18315) | 22.1 |  |  |  | 22.1 | 17.7 | 20.5 | 24.0 | 18.1 | top, guide |  |
| 42 | Ouroboros Ring (260216) | 18.7 |  |  |  | 18.7 | 18.4 | 18.5 | 22.0 | 17.7 | guide |  |
| 69 | Thrall's Resolve (12544) | 15.0 |  |  |  | 15.0 | 15.4 | 15.4 | 17.6 | 14.2 | guide |  |
| 78 | Ring of Protection (15855) | 14.0 |  |  |  | 14.0 | 14.4 | 15.1 | 17.2 | 13.0 | guide |  |
| 111 | The Postmaster's Seal (13392) | 5.5 |  |  | 4.5 | 10.0 | 9.4 | 9.7 | 11.3 | 9.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 81.1 |  |  | 81.1 | 81.1 | 81.1 | 81.1 | 81.1 | top, current |  |
| 2 | Cannonball Runner (13382) | 11.2 | 60.3 |  |  | 71.5 | 69.9 | 61.8 | 72.1 | 69.2 | top, guide |  |
| 3 | Everlook Pathcarver (274759) | 2.5 | 59.5 |  |  | 62.1 | 62.7 | 62.9 | 63.9 | 62.5 | top |  |
| 4 | Infernal Lasso (219345) | 0.0 | 56.1 |  |  | 56.1 | 56.1 | 56.1 | 56.1 | 56.1 | top |  |
| 5 | Everlook Delivery Bot (274760) | 0.0 | 47.2 |  |  | 47.2 | 47.2 | 47.2 | 47.2 | 47.2 | top |  |
| 6 | Smokey's Lighter (13171) | 0.0 | 45.1 |  |  | 45.1 | 45.1 | 45.1 | 45.1 | 45.1 | top |  |
| 7 | Vigilance Charm (18370) | 4.6 | 33.6 |  |  | 38.2 | 38.0 | 37.0 | 37.9 | 38.4 | top, guide |  |
| 8 | Blackhand's Breadth (13965) | 6.0 | 29.8 |  |  | 35.8 | 36.2 | 32.2 | 34.9 | 34.0 | top |  |
| 9 | Adaptive Combat Assistant (272437) | 18.3 | 11.9 |  |  | 30.2 | 26.7 | 16.8 | 34.2 | 24.8 | top, guide |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 32.3 |  |  | 32.3 | 32.3 | 32.3 | 32.3 | 32.3 | top, current |  |
| 11 | Seed of Eternity (278208) | 27.7 |  |  |  | 27.7 | 21.9 | 25.6 | 29.7 | 22.3 | top, current |  |
| 12 | Prism of Duality (278304) | 27.0 |  |  |  | 27.0 | 23.1 | 3.7 | 28.3 | 21.5 | top |  |
| 13 | Onyxia Blood Talisman (18406) | 24.6 |  |  |  | 24.6 | 14.6 | 15.1 | 25.9 | 15.0 | top |  |
| 14 | Left Tusk of Umbrinoth (278990) | 24.7 |  |  |  | 24.7 | 21.2 | 3.4 | 25.9 | 19.7 | top |  |
| 15 | The Hanging Thread (278939) | 21.4 |  |  |  | 21.4 | 20.3 | 19.3 | 25.2 | 21.9 | top |  |
| 16 | The Lion Horn of Stormwind (14557) | 15.1 | 9.7 |  |  | 24.8 | 20.6 | 23.3 | 24.8 | 21.0 | top, guide |  |
| 17 | Smolderweb's Eye (13213) | 23.1 |  |  |  | 23.1 | 20.1 | 3.9 | 24.7 | 18.7 | top |  |
| 18 | Defender's Grip Stabilizer (272440) | 24.6 |  |  |  | 24.6 | 17.8 | 22.1 | 24.6 | 18.4 | top, guide |  |
| 19 | Right Tusk of Umbrinoth (280573) | 18.3 |  |  |  | 18.3 | 14.8 | 4.9 | 22.3 | 12.9 | top |  |
| 20 | Eye of the Beast (13968) | 6.0 | 13.1 |  |  | 19.1 | 19.6 | 15.5 | 18.2 | 17.3 | top |  |
| 21 | Frostwolf Insignia Rank 6 (17909) | 16.3 |  |  |  | 16.3 | 15.8 | 14.9 | 19.5 | 15.2 | top, guide: unmodelled use |  |
| 22 | Rune of the Guard Captain (19120) | 18.8 |  |  |  | 18.8 | 16.4 | 4.4 | 19.3 | 15.7 | top |  |
| 25 | Darkmoon Card: Maelstrom (19289) | 0.0 | 18.4 |  |  | 18.4 | 18.4 | 18.4 | 18.4 | 18.4 | top, guide |  |
| 26 | Demon's Blood (10779) | 13.7 |  |  |  | 13.7 | 11.4 | 12.7 | 16.1 | 12.7 | top |  |
| 27 | Linken's Boomerang (11905) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | top |  |
| 29 | Heart of Wyrmthalak (22321) | 4.9 | 10.0 |  |  | 14.9 | 11.9 | 10.8 | 15.6 | 12.0 | guide |  |
| 30 | Defiler's Talisman (20072) | 10.6 |  |  |  | 10.6 | 9.8 | 10.3 | 12.9 | 9.8 | guide: unmodelled use |  |
| 34 | Ultra-Flash Shadow Reflector (18639) | 8.1 |  |  |  | 8.1 | 7.9 | 7.8 | 11.4 | 9.4 | unvalued: unmodelled use |  |
| 38 | Defiler's Talisman (21115) | 8.8 |  |  |  | 8.8 | 8.2 | 8.6 | 10.8 | 8.2 | unvalued: unmodelled use |  |
| 43 | Mark of Tyranny (13966) | 8.2 |  |  |  | 8.2 | 7.9 | 7.5 | 9.8 | 7.6 | guide |  |
| 44 | Frostwolf Insignia Rank 3 (17906) | 8.2 |  |  |  | 8.2 | 7.9 | 7.5 | 9.8 | 7.6 | unvalued: unmodelled use |  |
| 45 | Frostwolf Insignia Rank 4 (17907) | 8.2 |  |  |  | 8.2 | 7.9 | 7.5 | 9.8 | 7.6 | unvalued: unmodelled use |  |
| 46 | Frostwolf Insignia Rank 5 (17908) | 8.2 |  |  |  | 8.2 | 7.9 | 7.5 | 9.8 | 7.6 | unvalued: unmodelled use |  |
| 47 | Arena Grand Master (19024) | 8.2 |  |  |  | 8.2 | 7.9 | 7.5 | 9.8 | 7.6 | unvalued: unmodelled use |  |
| 50 | Bolt's Charged Eyeball (280032) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | guide |  |
| 52 | Force of Will (11810) | 7.6 | 1.4 |  |  | 9.0 | 6.9 | 8.2 | 9.0 | 7.1 | guide |  |
| 53 | Smoking Heart of the Mountain (11811) | 6.4 |  |  |  | 6.4 | 4.9 | 4.3 | 8.5 | 5.4 | guide |  |
| 55 | Hand of Justice (11815) | 2.6 | 5.8 |  |  | 8.4 | 8.3 | 7.7 | 8.1 | 8.5 | guide |  |
| 56 | Hyper-Radiant Flame Reflector (18638) | 6.8 |  |  |  | 6.8 | 2.6 | 1.1 | 7.8 | 2.7 | unvalued: unmodelled use |  |
| 66 | Mark of the Chosen (17774) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | guide |  |
| 73 | Heart of Noxxion (17744) | 1.5 |  |  |  | 1.5 | 1.9 | 2.0 | 2.6 | 1.8 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.1 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 86 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 87 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (66 of 922 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 11.7 | 164.1 |  |  | 175.8 | 173.9 | 171.4 | 175.7 | 176.0 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 69.8 |  |  |  | 69.8 | 58.5 | 59.8 | 78.1 | 63.4 | top, top two-hand, current | yes |
| 3 | Tuskblade Halberd (280059) | 61.0 |  |  |  | 61.0 | 49.3 | 29.2 | 72.8 | 49.7 | top, top two-hand, guide |  |
| 4 | Drazhuul, Harvester of Empires (278678) | 61.7 |  |  |  | 61.7 | 54.9 | 27.3 | 65.7 | 53.8 | top, top two-hand |  |
| 5 | Beastslayer's Trident (279910) | 58.1 |  |  |  | 58.1 | 45.1 | 13.7 | 61.8 | 50.2 | top, top two-hand |  |
| 6 | Ancient Verdict (278991) | 50.9 |  |  |  | 50.9 | 45.2 | 47.2 | 57.4 | 46.3 | top, top two-hand |  |
| 7 | Sorlandris, Branch of a Thousand Shapes (278477) | 47.1 |  |  |  | 47.1 | 37.0 | 30.7 | 52.5 | 44.4 | top, top two-hand |  |
| 8 | Impervious Giant (11921) | 48.5 |  |  |  | 48.5 | 45.1 | 23.7 | 52.1 | 40.1 | top, top two-hand, guide |  |
| 9 | Legionite Glaive (250619) | 47.8 |  |  |  | 47.8 | 39.2 | 17.1 | 49.1 | 43.2 | top, top two-hand |  |
| 10 | Worldspine Maul (278427) | 44.4 |  |  |  | 44.4 | 42.3 | 37.6 | 49.0 | 40.9 | top, top two-hand |  |
| 11 | Unyielding Maul (18531) | 43.7 |  |  |  | 43.7 | 38.6 | 43.3 | 48.9 | 36.8 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 42.6 |  |  |  | 42.6 | 36.8 | 21.2 | 48.2 | 35.2 | top |  |
| 13 | Enchanted Battlehammer (12776) | 45.1 |  |  |  | 45.1 | 38.7 | 6.4 | 47.3 | 36.5 | top, top two-hand |  |
| 14 | Ice Barbed Spear (19106) | 41.5 |  |  |  | 41.5 | 33.6 | 28.9 | 46.6 | 39.9 | top |  |
| 15 | Strataspike (278614) | 41.3 |  |  |  | 41.3 | 32.1 | 23.0 | 45.7 | 36.5 | top |  |
| 16 | Greenhammer (279261) | 39.9 |  |  |  | 39.9 | 33.4 | 16.1 | 43.9 | 34.3 | top, top one-hand, guide |  |
| 17 | Parallax (278671) | 37.9 |  |  |  | 37.9 | 30.7 | 26.5 | 43.1 | 33.2 | top |  |
| 18 | Abysswalker Greathammer (280206) | 34.6 | 3.8 |  |  | 38.4 | 36.1 | 34.7 | 42.3 | 37.2 | top, top two-hand |  |
| 19 | Soulrip Staff (278229) | 38.1 |  |  |  | 38.1 | 36.1 | 29.0 | 42.2 | 31.5 | top |  |
| 20 | Stormwraith's Talon (278220) | 36.1 |  |  |  | 36.1 | 30.3 | 17.6 | 42.2 | 28.9 | top one-hand, top |  |
| 21 | Thorium Poleaxe (250615) | 36.1 |  |  |  | 36.1 | 27.6 | 21.6 | 39.5 | 35.1 | top |  |
| 22 | Headspike (10799) | 36.1 |  |  |  | 36.1 | 30.9 | 32.6 | 39.1 | 31.8 | top, top two-hand |  |
| 23 | Secare'alas, Edge of Shattering Skies (278461) | 36.3 | -0.4 |  |  | 35.8 | 31.1 | 10.4 | 38.8 | 29.4 | top one-hand |  |
| 24 | Nature's Cull (281588) | 32.5 |  |  |  | 32.5 | 31.4 | 31.7 | 38.2 | 30.7 | top, top two-hand |  |
| 25 | Fierce Mauler of the Champion (15266, suffix 990575) | 34.1 |  |  |  | 34.1 | 29.4 | 31.2 | 37.6 | 30.1 | top, top two-hand |  |
| 26 | Brutehammer of the Champion (15267, suffix 990575) | 34.1 |  |  |  | 34.1 | 29.4 | 31.2 | 37.6 | 30.1 | top, top two-hand |  |
| 27 | Bear Poking Stick (274419) | 34.2 |  |  |  | 34.2 | 26.1 | 20.2 | 37.3 | 33.2 | top |  |
| 28 | Ironbark Staff (20220) | 33.8 |  |  |  | 33.8 | 33.6 | 26.2 | 37.0 | 27.8 | top |  |
| 31 | The Unstoppable Force (19323) | 35.3 |  |  |  | 35.3 | 34.7 | 25.7 | 36.2 | 31.0 | top, guide: unmodelled chance on hit |  |
| 32 | Headmaster's Charge (13937) | 26.4 | 3.9 |  |  | 30.3 | 28.3 | 29.8 | 36.2 | 28.4 | top |  |
| 33 | Dream's Divide (279513) | 32.7 |  |  |  | 32.7 | 28.4 | 12.6 | 36.1 | 27.0 | top one-hand |  |
| 35 | Mastersmith's Hammer (18048) | 31.3 |  |  |  | 31.3 | 27.4 | 11.7 | 34.3 | 26.1 | top one-hand |  |
| 38 | Painbringer of the Champion (15265, suffix 990546) | 30.0 |  |  |  | 30.0 | 25.9 | 27.5 | 33.1 | 26.6 | top |  |
| 42 | Bandalar's Grasp (278209) | 30.0 |  |  |  | 30.0 | 26.1 | 8.6 | 32.4 | 24.6 | top one-hand |  |
| 43 | Backbreaker of the Champion (15264, suffix 990516) | 29.1 |  |  |  | 29.1 | 25.1 | 26.6 | 32.1 | 25.8 | top |  |
| 44 | Shadowblade (2163) | 26.7 | 3.5 |  |  | 30.3 | 25.5 | 8.3 | 31.7 | 25.6 | top one-hand |  |
| 49 | Flame Wrath (11809) | 19.6 | 7.1 |  |  | 26.7 | 25.4 | 25.2 | 29.7 | 25.8 | guide |  |
| 64 | Might of Hakkar (10838) | 20.9 |  |  |  | 20.9 | 18.6 | 11.0 | 23.6 | 18.0 | top one-hand |  |
| 65 | Swiftstrike Cudgel (11964) | 22.2 |  |  |  | 22.2 | 18.1 | 4.2 | 23.5 | 18.5 | top one-hand |  |
| 67 | Spire of the Stoneshaper (12532) | 18.9 |  |  |  | 18.9 | 16.6 | 17.3 | 23.2 | 16.5 | unvalued: unmodelled use |  |
| 78 | Fist of Revelation (280077) | 18.8 |  |  |  | 18.8 | 16.4 | 7.0 | 20.6 | 15.7 | top one-hand |  |
| 83 | Deceit (228162) | 16.1 |  |  |  | 16.1 | 15.2 | 15.2 | 19.5 | 15.0 | top one-hand |  |
| 84 | Edge of Obsession (278670) | 17.2 |  |  |  | 17.2 | 12.6 | 9.9 | 19.4 | 16.5 | top one-hand |  |
| 91 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 15.9 |  |  |  | 15.9 | 13.7 | 14.6 | 17.5 | 14.0 | top one-hand |  |
| 94 | Timeworn Mace (18376) | 14.9 |  |  |  | 14.9 | 14.4 | 14.3 | 17.3 | 14.2 | top one-hand |  |
| 98 | Hammer of the Vesper (18683) | 14.3 |  |  |  | 14.3 | 13.3 | 13.1 | 16.3 | 13.6 | top one-hand |  |
| 100 | Darkspear Skirmisher's Bludgeon (272091) | 13.8 |  |  |  | 13.8 | 12.9 | 13.0 | 16.2 | 13.1 | top one-hand |  |
| 101 | Blade of the New Moon (18372) | 13.2 |  |  |  | 13.2 | 12.2 | 12.9 | 16.1 | 12.3 | top one-hand |  |
| 102 | Willey's Back Scratcher (22404) | 14.0 |  |  |  | 14.0 | 13.1 | 12.9 | 16.1 | 13.4 | top one-hand |  |
| 116 | Ironfoe (11684) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | 13.9 | 13.9 | top one-hand |  |
| 136 | Fist of Stone (17733) | 9.7 |  |  |  | 9.7 | 8.9 | 9.5 | 11.8 | 9.0 | unvalued: unmodelled chance on hit |  |
| 166 | Enchanted Azsharite Felbane Staff (10698) | 8.7 |  |  |  | 8.7 | 8.3 | 6.4 | 7.9 | 8.9 | unvalued: unmodelled use |  |
| 182 | Hammer of the Titans (12796) | 7.0 |  |  |  | 7.0 | 6.6 | 5.2 | 6.4 | 7.2 | unvalued: unmodelled chance on hit |  |
| 190 | Eskhandar's Right Claw (18203) | 0.0 | 3.0 |  | 3.5 | 6.4 | 6.4 | 6.4 | 6.4 | 6.4 | set partner |  |
| 213 | Smoldering Claw (12243) | 3.8 |  |  |  | 3.8 | 1.5 | 0.6 | 4.3 | 1.5 | unvalued: unmodelled chance on hit |  |
| 215 | Enchanted Azsharite Felbane Dagger (10697) | 3.9 |  |  |  | 3.9 | 3.7 | 2.9 | 3.6 | 4.0 | unvalued: unmodelled use |  |
| 221 | Fist of the Damned (10804) | 3.8 |  |  |  | 3.8 | 2.7 | 3.4 | 3.8 | 2.8 | unvalued: unmodelled chance on hit |  |
| 229 | Fist of Stone (17943) | 1.6 |  |  |  | 1.6 | 1.9 | 1.9 | 2.0 | 1.5 | unvalued: unmodelled chance on hit |  |
| 240 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 241 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 247 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 252 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 30.3 |  |  |  | 30.3 | 24.7 | 7.6 | 33.6 | 24.1 | top |  |
| 2 | High Councillor's Scepter of Stamina (15941, suffix 333) | 14.1 |  |  |  | 14.1 | 13.1 | 13.8 | 17.2 | 13.1 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 19.0 |  |  |  | 19.0 | 15.0 | 13.2 | 22.0 | 18.1 | top |  |
| 3 | Master's Rod of Stamina (15942, suffix 333) | 14.1 |  |  |  | 14.1 | 13.1 | 13.8 | 17.2 | 13.1 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 19.0 |  |  |  | 19.0 | 15.0 | 13.2 | 22.0 | 18.1 | top |  |
| 4 | Eternal Rod of Stamina (15989, suffix 333) | 14.1 |  |  |  | 14.1 | 13.1 | 13.8 | 17.2 | 13.1 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 19.0 |  |  |  | 19.0 | 15.0 | 13.2 | 22.0 | 18.1 | top |  |
| 5 | Tome of Knowledge (13385) | 18.2 |  |  |  | 18.2 | 14.6 | 12.4 | 20.2 | 17.0 | top |  |
| 6 | Elegant Scepter of Stamina (15940, suffix 287) | 13.2 |  |  |  | 13.2 | 12.2 | 12.9 | 16.1 | 12.3 | top |  |
| 6 | Elegant Scepter of the Monkey (15940, suffix 611) | 17.3 |  |  |  | 17.3 | 13.6 | 12.0 | 20.0 | 16.4 | top |  |
| 7 | Bonecaster's Star of Stamina (15986, suffix 287) | 13.2 |  |  |  | 13.2 | 12.2 | 12.9 | 16.1 | 12.3 | top |  |
| 7 | Bonecaster's Star of the Monkey (15986, suffix 611) | 17.3 |  |  |  | 17.3 | 13.6 | 12.0 | 20.0 | 16.4 | top |  |
| 8 | Astral Orb of Stamina (15987, suffix 287) | 13.2 |  |  |  | 13.2 | 12.2 | 12.9 | 16.1 | 12.3 | top |  |
| 8 | Astral Orb of the Monkey (15987, suffix 611) | 17.3 |  |  |  | 17.3 | 13.6 | 12.0 | 20.0 | 16.4 | top |  |
| 9 | Resplendent Orb of Stamina (15988, suffix 287) | 13.2 |  |  |  | 13.2 | 12.2 | 12.9 | 16.1 | 12.3 | top |  |
| 9 | Resplendent Orb of the Monkey (15988, suffix 611) | 17.3 |  |  |  | 17.3 | 13.6 | 12.0 | 20.0 | 16.4 | top |  |
| 10 | Cloud Stone (17737) | 18.9 |  |  |  | 18.9 | 15.9 | 3.2 | 20.0 | 16.0 | top |  |
| 11 | Tome of the Darkspear Prophecy (272087) | 15.5 |  |  |  | 15.5 | 14.0 | 14.7 | 19.0 | 13.9 | top |  |
| 12 | Abjurer's Crystal of Shadow Protection (9944, suffix 990075) | 11.6 |  |  |  | 11.6 | 10.9 | 11.3 | 14.8 | 11.6 | top |  |
| 12 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 15.6 |  |  |  | 15.6 | 12.3 | 10.8 | 18.0 | 14.8 | top |  |
| 13 | Duskwoven Branch of Shadow Protection (15936, suffix 990075) | 11.6 |  |  |  | 11.6 | 10.9 | 11.3 | 14.8 | 11.6 | top |  |
| 13 | Duskwoven Branch of the Monkey (15936, suffix 608) | 15.6 |  |  |  | 15.6 | 12.3 | 10.8 | 18.0 | 14.8 | top |  |
| 14 | Mystical Orb of Stamina (15938, suffix 218) | 12.3 |  |  |  | 12.3 | 11.4 | 12.1 | 15.1 | 11.4 | top |  |
| 14 | Mystical Orb of the Monkey (15938, suffix 608) | 15.6 |  |  |  | 15.6 | 12.3 | 10.8 | 18.0 | 14.8 | top |  |
| 15 | Councillor's Scepter of Stamina (15939, suffix 218) | 12.3 |  |  |  | 12.3 | 11.4 | 12.1 | 15.1 | 11.4 | top |  |
| 15 | Councillor's Scepter of the Monkey (15939, suffix 608) | 15.6 |  |  |  | 15.6 | 12.3 | 10.8 | 18.0 | 14.8 | top |  |
| 16 | Opulent Scepter of Stamina (15984, suffix 218) | 12.3 |  |  |  | 12.3 | 11.4 | 12.1 | 15.1 | 11.4 | top |  |
| 16 | Opulent Scepter of the Monkey (15984, suffix 608) | 15.6 |  |  |  | 15.6 | 12.3 | 10.8 | 18.0 | 14.8 | top |  |
| 17 | Arachnidian Branch of Stamina (15985, suffix 218) | 12.3 |  |  |  | 12.3 | 11.4 | 12.1 | 15.1 | 11.4 | top |  |
| 17 | Arachnidian Branch of the Monkey (15985, suffix 608) | 15.6 |  |  |  | 15.6 | 12.3 | 10.8 | 18.0 | 14.8 | top |  |
| 18 | Scepter of Interminable Focus (22329) | 17.8 |  |  |  | 17.8 | 16.2 | 3.9 | 17.7 | 13.3 | top |  |
| 19 | Despair's End (278405) | 14.2 |  |  |  | 14.2 | 12.5 | 12.9 | 17.4 | 12.3 | top |  |
| 21 | Bloodwoven Rod of Stamina (15982, suffix 188) | 10.6 |  |  |  | 10.6 | 9.8 | 10.3 | 12.9 | 9.8 | top |  |
| 21 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 13.8 |  |  |  | 13.8 | 10.9 | 9.6 | 16.0 | 13.1 | top |  |
| 22 | Gaea's Scepter of the Monkey (15983, suffix 605) | 13.8 |  |  |  | 13.8 | 10.9 | 9.6 | 16.0 | 13.1 | top |  |
| 23 | Tome of the Darkspear Prophecy (272088) | 12.8 |  |  |  | 12.8 | 11.5 | 12.1 | 15.6 | 11.5 | top |  |
| 24 | Brightly Glowing Stone (18523) | 12.3 |  |  |  | 12.3 | 11.4 | 12.1 | 15.1 | 11.4 | top |  |
| 26 | Faintly Glowing Orb (279912) | 11.4 |  |  |  | 11.4 | 10.6 | 11.2 | 14.0 | 10.6 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 8.8 |  |  |  | 8.8 | 8.2 | 8.6 | 10.8 | 8.2 | unvalued: unmodelled use |  |
| 60 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -12.4 |  |  |  | -12.4 | -8.2 | -5.1 | -13.4 | -12.4 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 14.6 |  |  | 14.6 | 14.6 | 14.6 | 14.6 | 14.6 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 11.5 |  |  | 11.5 | 11.5 | 11.5 | 11.5 | 11.5 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

