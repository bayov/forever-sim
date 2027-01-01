# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e9af9142670403bebd52`, in 2m59s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 411.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 7.9700, Hit 5.5151, MeleeHaste 2.2805, Defense 2.1615, Crit 2.0289, Expertise 1.2959
- below 8% hit: Dodge 7.5650, Hit 6.6581, Crit 3.4698, Expertise 2.5696, Defense 1.9563, Agility 0.8257
- above 8% hit: Dodge 5.6425, Crit 2.8730, Expertise -2.2361, Defense 1.7846, Agility 0.6949, Stamina 0.6184
- below 440 Defense: Crit 3.6448, Hit 2.4997, Dodge 2.4547, MeleeHaste 1.9882, Defense 1.4661, Expertise 1.1719
- above 440 Defense: Dodge 11.8177, Hit 4.7460, MeleeHaste 3.8054, Expertise 3.6767, Crit 2.1867, Defense 1.6135

## head (35 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 93.9 |  |  | 7.5 | 101.4 | 97.0 | 91.9 | 83.9 | 94.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mask of the Dreadmother (278936) | 95.5 |  |  |  | 95.5 | 91.1 | 85.9 | 79.0 | 85.7 | top |  |
| 3 | Roostkeeper's Visage (278273) | 92.2 |  |  |  | 92.2 | 89.0 | 81.2 | 80.1 | 83.1 | top |  |
| 4 | Hood of Fractured Halls (278972) | 82.8 |  |  |  | 82.8 | 83.1 | 68.1 | 66.2 | 77.0 | top |  |
| 5 | Feralheart Faceguard (226801) | 81.0 |  |  | 1.7 | 82.7 | 79.5 | 75.9 | 71.4 | 76.3 | top, guide |  |
| 6 | Mask of Festering Madness (278237) | 81.9 |  |  |  | 81.9 | 80.8 | 67.8 | 63.7 | 76.4 | top |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 78.7 |  |  |  | 78.7 | 80.8 | 71.0 | 69.6 | 76.5 | top |  |
| 8 | Outlaw's Collar (279253) | 79.8 |  |  |  | 79.8 | 78.1 | 73.8 | 69.7 | 76.0 | top, guide |  |
| 9 | Warbear Helm (252485) | 74.0 |  |  |  | 74.0 | 71.3 | 67.6 | 64.5 | 70.3 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 72.3 |  |  | 1.6 | 73.9 | 71.9 | 68.7 | 64.1 | 69.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Grovekeeper Cowl (280998) | 62.4 |  |  | 5.4 | 67.8 | 66.4 | 59.8 | 60.7 | 61.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Shapeshifter's Helm (270117) | 67.7 |  |  |  | 67.7 | 64.1 | 60.5 | 53.1 | 60.6 | top |  |
| 13 | Bone Ring Helm (14539) | 67.6 |  |  |  | 67.6 | 64.2 | 61.8 | 59.2 | 61.7 | top, guide |  |
| 14 | Feralheart Cap (226792) | 65.4 |  |  | 1.7 | 67.1 | 66.9 | 63.1 | 59.2 | 63.4 | top |  |
| 15 | Shadowcraft Cap (16707) | 64.8 |  |  | 2.1 | 66.9 | 64.2 | 61.0 | 55.7 | 63.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mask of the Unforgiven (13404) | 65.0 |  |  |  | 65.0 | 66.1 | 51.4 | 53.7 | 56.1 | top, guide |  |
| 17 | Starsong Circlet (278457) | 65.0 |  |  |  | 65.0 | 64.8 | 52.4 | 54.3 | 57.4 | top |  |
| 18 | Ghostshroud (11925) | 62.7 |  |  |  | 62.7 | 60.6 | 56.4 | 51.8 | 58.9 | top |  |
| 19 | Felhide Cap (18325) | 61.6 |  |  |  | 61.6 | 58.2 | 54.5 | 49.4 | 57.5 | top |  |
| 20 | Tattered Leather Hood (18698) | 61.5 |  |  |  | 61.5 | 59.9 | 51.6 | 51.2 | 57.3 | top, guide |  |
| 21 | Supreme Crown of the Champion (15439, suffix 990575) | 59.3 |  |  |  | 59.3 | 56.7 | 54.7 | 52.1 | 52.1 | top |  |
| 21 | Supreme Crown of the Monkey (15439, suffix 638) | 59.9 |  |  |  | 59.9 | 57.2 | 54.4 | 49.3 | 56.6 | top |  |
| 25 | Stormrage Cover (16900) | 58.3 |  |  |  | 58.3 | 56.5 | 54.5 | 53.6 | 51.6 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cowl of Winter's Grace (278313) | 56.1 |  |  |  | 56.1 | 55.3 | 54.4 | 54.0 | 51.2 | top |  |
| 30 | Grovekeeper Cover (280977) | 54.6 |  |  |  | 54.6 | 52.3 | 52.4 | 50.8 | 49.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Feralheart Headdress (226786) | 47.1 |  |  | 1.7 | 48.8 | 48.7 | 47.9 | 47.3 | 44.4 | set partner |  |
| 42 | Feralheart Cowl (226773) | 46.4 |  |  | 1.7 | 48.1 | 48.0 | 47.3 | 46.7 | 43.6 | set partner |  |
| 47 | Defias Enforcer's Mask (287019) | 46.4 |  |  |  | 46.4 | 46.5 | 40.6 | 43.5 | 45.3 | guide: set not in the sim |  |
| 54 | Wildheart Cowl (16720) | 39.9 |  |  | 2.1 | 42.0 | 41.2 | 40.9 | 39.4 | 37.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mask (16698) | 26.8 |  |  | 1.7 | 28.5 | 27.2 | 26.8 | 26.6 | 26.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Crown (16693) | 25.3 |  |  | 1.7 | 27.0 | 25.9 | 25.6 | 25.3 | 25.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | The Postmaster's Band (13390) | 22.9 |  |  | 2.2 | 25.1 | 24.2 | 24.0 | 23.5 | 23.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 23.1 |  |  | 1.7 | 24.8 | 24.0 | 23.7 | 23.3 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Cowl (20408) | 14.0 |  |  |  | 14.0 | 13.8 | 14.1 | 13.1 | 11.9 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 33.6 |  |  |  | 33.6 | 31.3 | 27.3 | 23.8 | 35.3 | top |  |
| 2 | Talisman of Evasion (13177) | 27.9 |  |  |  | 27.9 | 25.9 | 21.9 | 15.0 | 28.8 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 28.3 |  |  |  | 28.3 | 26.1 | 22.9 | 17.4 | 24.9 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 27.4 |  |  |  | 27.4 | 27.8 | 15.4 | 17.2 | 26.8 | top, current |  |
| 5 | Amulet of the Darkmoon (19491) | 26.0 |  |  |  | 26.0 | 24.8 | 21.4 | 17.9 | 27.0 | top, guide |  |
| 6 | Medallion of Grand Marshal Morris (13091) | 26.7 |  |  |  | 26.7 | 24.2 | 22.2 | 19.4 | 21.4 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 26.3 |  |  |  | 26.3 | 26.0 | 19.0 | 22.0 | 26.5 | top |  |
| 8 | Horn of Ve'han (275736) | 25.3 |  |  |  | 25.3 | 25.0 | 15.3 | 17.4 | 21.8 | top, guide |  |
| 9 | Locket of Forbidden Love (279498) | 20.4 |  |  |  | 20.4 | 22.6 | 15.2 | 18.2 | 23.6 | top |  |
| 10 | Verek's Collar (11755) | 20.8 |  |  |  | 20.8 | 19.6 | 16.5 | 12.9 | 23.3 | top |  |
| 11 | Skywarden Pendant (278298) | 22.3 |  |  |  | 22.3 | 23.1 | 14.3 | 14.6 | 22.2 | top |  |
| 12 | Sentinel's Medallion (19538) | 20.4 |  |  |  | 20.4 | 19.0 | 16.6 | 13.9 | 21.2 | top |  |
| 13 | Gorget of Remorse (278475) | 17.9 |  |  |  | 17.9 | 19.7 | 9.7 | 15.7 | 20.7 | top |  |
| 14 | Onyxia Tooth Pendant (18404) | 19.6 |  |  |  | 19.6 | 20.7 | 12.9 | 14.9 | 19.4 | top |  |
| 15 | Mark of Captivity (287024) | 20.3 |  |  |  | 20.3 | 18.8 | 17.1 | 16.3 | 17.9 | top |  |
| 16 | Prismatic Pendant of Eluding (12048, suffix 1773) | 15.8 |  |  |  | 15.8 | 15.0 | 11.9 | 6.7 | 20.0 | top |  |
| 16 | Prismatic Pendant of the Champion (12048, suffix 990417) | 16.7 |  |  |  | 16.7 | 15.6 | 14.2 | 14.1 | 15.5 | top |  |
| 16 | Prismatic Pendant of the Defender (12048, suffix 990423) | 17.4 |  |  |  | 17.4 | 15.7 | 14.6 | 14.1 | 15.5 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 19.1 |  |  |  | 19.1 | 18.1 | 16.0 | 15.2 | 19.8 | top |  |
| 18 | Jungle Necklace of Eluding (12046, suffix 1769) | 15.0 |  |  |  | 15.0 | 14.2 | 11.2 | 6.2 | 19.1 | top |  |
| 18 | Jungle Necklace of the Defender (12046, suffix 990424) | 16.7 |  |  |  | 16.7 | 15.1 | 13.9 | 13.4 | 14.8 | top |  |
| 19 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 14.1 |  |  |  | 14.1 | 13.3 | 10.5 | 5.8 | 18.2 | top |  |
| 20 | Swamp Pendant of Eluding (12045, suffix 1766) | 14.1 |  |  |  | 14.1 | 13.3 | 10.5 | 5.8 | 18.2 | top |  |
| 22 | Sentinel's Medallion (19539) | 16.4 |  |  |  | 16.4 | 15.2 | 13.3 | 11.1 | 17.0 | top |  |
| 23 | Vermilion Necklace of the Defender (12027, suffix 990424) | 16.7 |  |  |  | 16.7 | 15.1 | 13.9 | 13.4 | 14.8 | top |  |
| 24 | Granite Necklace of the Defender (12036, suffix 990424) | 16.7 |  |  |  | 16.7 | 15.1 | 13.9 | 13.4 | 14.8 | top |  |
| 25 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 16.0 |  |  |  | 16.0 | 14.4 | 13.3 | 12.7 | 14.0 | top |  |
| 26 | Obsidian Pendant of the Defender (12035, suffix 990244) | 16.0 |  |  |  | 16.0 | 14.4 | 13.3 | 12.7 | 14.0 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 15.0 |  |  |  | 15.0 | 15.2 | 8.2 | 11.4 | 14.6 | top |  |
| 32 | Whisperchain Amulet (278453) | 14.5 |  |  |  | 14.5 | 15.2 | 12.2 | 14.6 | 13.8 | top |  |
| 34 | Riptide Pendant (278933) | 12.8 |  |  |  | 12.8 | 14.4 | 12.4 | 14.1 | 13.5 | top |  |
| 35 | Beads of Ogre Might (22150) | 12.9 |  |  |  | 12.9 | 14.1 | 6.7 | 9.6 | 12.5 | guide |  |
| 36 | Eskhandar's Collar (18205) | 12.9 |  |  |  | 12.9 | 14.0 | 12.3 | 14.0 | 13.5 | top |  |
| 67 | Lei of Lilies (1315) | 7.3 |  |  |  | 7.3 | 6.6 | 6.2 | 6.8 | 7.6 | unvalued: unmodelled use |  |

## shoulder (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 84.2 |  |  | 7.5 | 91.8 | 87.8 | 83.9 | 78.1 | 82.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 86.2 |  |  |  | 86.2 | 81.7 | 77.3 | 70.7 | 76.2 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 72.5 |  |  | 7.5 | 80.0 | 76.6 | 73.4 | 68.7 | 72.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 78.0 |  |  |  | 78.0 | 76.2 | 67.5 | 68.0 | 71.2 | top |  |
| 5 | Highlander's Leather Shoulders (20059) | 69.8 |  |  | 2.0 | 71.7 | 69.7 | 66.7 | 60.9 | 67.2 | top |  |
| 6 | Feralheart Pauldrons (226798) | 66.4 |  |  | 1.7 | 68.1 | 65.4 | 62.8 | 58.2 | 61.2 | top, guide |  |
| 7 | Theramore Pauldrons (271955) | 67.4 |  |  |  | 67.4 | 66.2 | 62.1 | 55.3 | 63.7 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 66.9 |  |  |  | 66.9 | 65.3 | 56.6 | 53.4 | 61.7 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 64.5 |  |  | 2.0 | 66.5 | 64.8 | 62.6 | 58.0 | 61.8 | top |  |
| 10 | Grovekeeper Mantle (280993) | 63.6 |  |  | 1.6 | 65.1 | 63.2 | 60.9 | 57.6 | 60.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Twin Fang Mantle (278660) | 64.9 |  |  |  | 64.9 | 64.1 | 57.9 | 54.7 | 60.5 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 55.2 |  |  | 2.1 | 57.3 | 55.4 | 51.3 | 45.5 | 53.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Wyrmtongue Shoulders (13358) | 56.9 |  |  |  | 56.9 | 54.5 | 51.6 | 45.1 | 53.4 | top |  |
| 14 | Grovekeeper Mantle (273890) | 54.8 |  |  | 1.6 | 56.4 | 54.8 | 52.9 | 50.1 | 52.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 55.7 |  |  |  | 55.7 | 53.9 | 51.4 | 48.3 | 52.3 | top |  |
| 16 | Grovekeeper Shoulderpads (280999) | 49.2 |  |  | 5.4 | 54.6 | 52.6 | 52.3 | 49.7 | 48.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Spaulders of the Unseen (13116) | 53.1 |  |  |  | 53.1 | 51.1 | 48.4 | 41.9 | 49.6 | top |  |
| 18 | Feralheart Epaulets (226790) | 50.2 |  |  | 1.7 | 51.9 | 51.4 | 49.2 | 46.1 | 48.1 | top |  |
| 19 | Death's Clutch (14503) | 50.6 |  |  |  | 50.6 | 50.2 | 44.5 | 42.3 | 46.5 | top |  |
| 20 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 50.2 |  |  |  | 50.2 | 48.2 | 46.6 | 42.2 | 46.6 | top, guide |  |
| 21 | Dark Warder's Pauldrons (22241) | 49.4 |  |  |  | 49.4 | 48.2 | 45.6 | 40.4 | 46.1 | top |  |
| 23 | Grovekeeper Shoulderpads (273886) | 43.4 |  |  | 5.4 | 48.8 | 47.1 | 46.7 | 44.3 | 43.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Truestrike Shoulders (12927) | 46.6 |  |  |  | 46.6 | 47.7 | 37.4 | 39.7 | 41.5 | guide |  |
| 28 | Grovekeeper Pauldrons (280976) | 47.6 |  |  |  | 47.6 | 45.8 | 45.9 | 44.2 | 42.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Sunken Spaulders (278442) | 47.3 |  |  |  | 47.3 | 47.2 | 46.5 | 45.8 | 42.7 | top |  |
| 31 | Stormshroud Shoulders (15058) | 46.9 |  |  | 0.1 | 46.9 | 46.6 | 44.1 | 40.5 | 46.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Mantle of Malignant Ascension (279482) | 46.7 |  |  |  | 46.7 | 46.7 | 46.2 | 45.2 | 41.8 | top |  |
| 38 | Feralheart Spaulders (226778) | 43.9 |  |  | 1.7 | 45.6 | 45.5 | 39.0 | 39.9 | 40.5 | set partner |  |
| 45 | Grovekeeper Pauldrons (273894) | 41.8 |  |  |  | 41.8 | 40.2 | 40.3 | 38.8 | 37.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Feralheart Mantle (226785) | 39.1 |  |  | 1.7 | 40.8 | 39.5 | 39.5 | 38.1 | 36.5 | set partner |  |
| 54 | Defias Enforcer's Shoulderpads (276741) | 38.8 |  |  |  | 38.8 | 38.9 | 37.7 | 37.3 | 35.5 | unvalued: set not in the sim |  |
| 58 | Wildheart Spaulders (16718) | 34.9 |  |  | 2.1 | 37.0 | 35.9 | 36.0 | 34.6 | 33.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 24.5 |  |  | 1.7 | 26.2 | 25.0 | 24.6 | 24.5 | 24.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Mantle (16689) | 18.7 |  |  | 1.7 | 20.4 | 19.8 | 19.7 | 19.1 | 18.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 17.2 |  |  | 1.7 | 18.9 | 18.4 | 18.5 | 17.7 | 16.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | 12.0 | 10.9 | unvalued: set not in the sim |  |

## back (26 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 42.6 |  |  |  | 42.6 | 41.5 | 33.3 | 35.0 | 38.5 | top, current |  |
| 2 | Shifting Cloak (18511) | 39.4 |  |  |  | 39.4 | 37.4 | 33.1 | 25.9 | 42.4 | top |  |
| 3 | Omenfur Pelt (278962) | 41.4 |  |  |  | 41.4 | 41.1 | 30.1 | 28.9 | 39.5 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 38.6 |  |  |  | 38.6 | 38.8 | 29.1 | 32.3 | 37.1 | top |  |
| 5 | Cloak of the Unerring (278412) | 35.8 |  |  |  | 35.8 | 36.3 | 27.7 | 28.6 | 33.9 | top |  |
| 6 | Redoubt Cloak (18495) | 36.1 |  |  |  | 36.1 | 33.5 | 31.8 | 29.8 | 31.2 | top, guide |  |
| 7 | Phantom Commander Cloak (278259) | 32.7 |  |  |  | 32.7 | 31.6 | 28.5 | 22.6 | 31.7 | top |  |
| 8 | Shroud of Bygone Thrones (278514) | 31.8 |  |  |  | 31.8 | 30.8 | 28.4 | 26.1 | 31.0 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 31.1 |  |  |  | 31.1 | 29.9 | 28.1 | 26.3 | 30.0 | top, guide |  |
| 10 | Shadow Prowler's Cloak (22269) | 30.6 |  |  |  | 30.6 | 29.0 | 26.7 | 23.0 | 29.8 | top |  |
| 11 | Stalwart Cloak (272415) | 30.2 |  |  |  | 30.2 | 30.1 | 23.4 | 25.4 | 27.7 | top, guide |  |
| 12 | Eskhandar's Pelt (18204) | 27.5 |  |  |  | 27.5 | 29.6 | 21.9 | 24.9 | 25.6 | top |  |
| 13 | Cloak of Warding (18413) | 29.5 |  |  |  | 29.5 | 28.2 | 28.0 | 24.4 | 24.1 | top, guide |  |
| 14 | Bloodmoon Cloak (12967) | 29.1 |  |  |  | 29.1 | 26.9 | 26.1 | 25.5 | 26.8 | top |  |
| 15 | Predator's Shroud (287044) | 28.8 |  |  |  | 28.8 | 27.4 | 25.5 | 23.8 | 28.0 | top |  |
| 16 | The Emperor's New Cape (11930) | 28.3 |  |  |  | 28.3 | 26.6 | 25.0 | 23.6 | 27.5 | top |  |
| 17 | Drape of the Black Thorn (278215) | 26.1 |  |  |  | 26.1 | 27.0 | 25.3 | 26.3 | 25.1 | top |  |
| 18 | Cloak of the Honor Guard (20073) | 26.8 |  |  |  | 26.8 | 26.4 | 24.6 | 23.6 | 25.7 | top |  |
| 19 | Blisterbane Wrap (12552) | 25.8 |  |  |  | 25.8 | 24.8 | 21.7 | 18.5 | 24.3 | top |  |
| 21 | Adventurer's Cape of the Defender (10258, suffix 990424) | 25.4 |  |  |  | 25.4 | 23.6 | 22.6 | 21.5 | 22.2 | top |  |
| 24 | Astral Veil (278539) | 25.0 |  |  |  | 25.0 | 25.4 | 18.0 | 20.4 | 22.7 | top |  |
| 25 | Howler's Furs (272414) | 24.3 |  |  |  | 24.3 | 25.4 | 18.0 | 20.2 | 22.3 | top, guide |  |
| 26 | Cape of the Black Baron (13340) | 25.1 |  |  |  | 25.1 | 24.6 | 22.3 | 18.4 | 24.1 | top |  |
| 28 | Fel Cape (279269) | 24.9 |  |  |  | 24.9 | 25.0 | 23.9 | 24.9 | 23.8 | top |  |
| 39 | Phantasmal Cloak (18689) | 24.0 |  |  |  | 24.0 | 23.6 | 22.8 | 22.5 | 22.5 | top |  |
| 40 | Chromatic Cloak (18509) | 23.7 |  |  |  | 23.7 | 23.7 | 21.3 | 23.0 | 21.0 | top |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 102.7 |  |  | 7.5 | 110.2 | 105.8 | 101.6 | 94.6 | 99.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 107.4 |  |  |  | 107.4 | 103.6 | 98.0 | 89.6 | 94.8 | top |  |
| 3 | Tunic of the Restless (278449) | 98.7 |  |  |  | 98.7 | 96.6 | 82.2 | 77.2 | 90.9 | top |  |
| 4 | Feralheart Armor (226804) | 93.7 |  |  | 1.7 | 95.4 | 91.9 | 88.3 | 82.3 | 87.0 | top, guide |  |
| 5 | Scarletfang Vest (278935) | 91.4 |  |  |  | 91.4 | 92.5 | 70.0 | 66.8 | 86.7 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 91.4 |  |  |  | 91.4 | 89.8 | 78.5 | 72.8 | 85.8 | top |  |
| 7 | Grovekeeper Leathers (280994) | 89.3 |  |  | 1.6 | 90.8 | 88.1 | 84.2 | 77.5 | 84.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 83.9 |  |  |  | 83.9 | 85.7 | 74.8 | 72.4 | 77.9 | top |  |
| 9 | Dawn Armor (252483) | 81.6 |  |  |  | 81.6 | 81.7 | 70.5 | 62.4 | 75.8 | top |  |
| 10 | Songbird Blouse (13378) | 79.6 |  |  |  | 79.6 | 76.2 | 72.7 | 67.2 | 71.2 | top, guide |  |
| 11 | Shadowcraft Tunic (16721) | 75.9 |  |  | 2.1 | 78.0 | 76.1 | 67.6 | 61.7 | 72.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Grovekeeper Vest (281000) | 72.3 |  |  | 5.4 | 77.7 | 76.7 | 68.4 | 69.2 | 69.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Feralheart Tunic (226795) | 72.1 |  |  | 1.7 | 73.8 | 73.4 | 70.0 | 65.8 | 68.8 | top |  |
| 14 | Hyena Hide Jerkin (18478) | 72.1 |  |  |  | 72.1 | 68.4 | 65.3 | 58.2 | 63.8 | top |  |
| 15 | Ghansurok Hide Tunic (275708) | 70.9 |  |  |  | 70.9 | 67.9 | 65.1 | 57.0 | 65.5 | top |  |
| 16 | Timbermaw Tunic (252484) | 66.2 |  |  |  | 66.2 | 67.7 | 63.7 | 57.9 | 61.0 | top, guide |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 67.6 |  |  |  | 67.6 | 64.9 | 62.9 | 59.9 | 59.3 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 67.3 |  |  |  | 67.3 | 64.4 | 61.8 | 56.2 | 62.8 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 67.6 |  |  |  | 67.6 | 64.9 | 62.9 | 59.9 | 59.3 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 67.3 |  |  |  | 67.3 | 64.4 | 61.8 | 56.2 | 62.8 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 66.2 |  |  |  | 66.2 | 63.5 | 61.6 | 58.6 | 58.0 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 66.9 |  |  |  | 66.9 | 64.0 | 61.3 | 55.7 | 62.4 | top |  |
| 20 | Demonhide Harness (278608) | 66.7 |  |  |  | 66.7 | 65.8 | 65.1 | 63.9 | 60.2 | top |  |
| 21 | Grovekeeper Chestguard (280974) | 65.9 |  |  |  | 65.9 | 63.3 | 63.4 | 61.3 | 58.8 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Nightshade Tunic of the Champion (10220, suffix 990575) | 65.5 |  |  |  | 65.5 | 62.8 | 61.0 | 57.9 | 57.4 | top |  |
| 24 | Defias Enforcer's Chest (287020) | 64.9 |  |  |  | 64.9 | 63.2 | 59.7 | 53.2 | 60.8 | top, unvalued: set not in the sim |  |
| 28 | Feralheart Embrace (226783) | 60.2 |  |  | 1.7 | 61.9 | 60.1 | 60.5 | 57.5 | 55.2 | set partner |  |
| 38 | Cadaverous Armor (14637) | 55.3 |  |  | 2.6 | 57.9 | 57.8 | 55.5 | 52.2 | 54.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Feralheart Vest (226776) | 55.6 |  |  | 1.7 | 57.3 | 55.3 | 54.7 | 51.7 | 50.3 | set partner |  |
| 52 | Wildheart Vest (16706) | 48.7 |  |  | 2.1 | 50.8 | 49.3 | 49.4 | 47.4 | 45.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Stormshroud Armor (15056) | 48.4 |  |  | 0.1 | 48.4 | 50.3 | 47.8 | 43.6 | 47.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 94 | Dreadmist Robe (16700) | 35.4 |  |  | 1.7 | 37.1 | 35.3 | 34.5 | 33.8 | 34.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | The Postmaster's Tunic (13388) | 28.9 |  |  | 2.2 | 31.0 | 29.9 | 29.6 | 29.1 | 28.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Robe (16690) | 29.3 |  |  | 1.7 | 31.0 | 29.8 | 29.6 | 29.0 | 28.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 26.4 |  |  | 1.7 | 28.1 | 27.2 | 27.1 | 26.3 | 25.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 17.2 |  |  |  | 17.2 | 16.9 | 17.2 | 16.0 | 14.5 | unvalued: set not in the sim |  |

## wrist (30 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 53.2 |  |  |  | 53.2 | 52.9 | 40.6 | 39.0 | 49.7 | top, current |  |
| 2 | Destructive Bindings (278948) | 49.7 |  |  |  | 49.7 | 47.4 | 37.5 | 39.7 | 48.1 | top |  |
| 3 | Astral Bindings (278300) | 48.5 |  |  |  | 48.5 | 47.3 | 41.0 | 42.1 | 45.0 | top |  |
| 4 | Stillwind's Bindings (278502) | 48.3 |  |  |  | 48.3 | 47.6 | 39.0 | 37.2 | 45.0 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 43.9 |  |  |  | 43.9 | 42.6 | 39.5 | 34.6 | 41.9 | top |  |
| 6 | Feralheart Wristguards (226796) | 41.8 |  |  | 1.7 | 43.5 | 41.6 | 39.6 | 37.5 | 39.9 | top, guide |  |
| 7 | Magistrate's Cuffs (18726) | 42.4 |  |  |  | 42.4 | 39.6 | 38.1 | 35.6 | 36.4 | top |  |
| 8 | Bands of the Abyss (278435) | 42.3 |  |  |  | 42.3 | 41.0 | 38.3 | 33.7 | 40.1 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 38.6 |  |  |  | 38.6 | 37.4 | 34.7 | 30.3 | 36.8 | top |  |
| 10 | Malefic Bracers (18700) | 37.3 |  |  |  | 37.3 | 35.2 | 33.7 | 31.6 | 34.4 | top, guide |  |
| 11 | Shadowcraft Bracers (16710) | 34.1 |  |  | 2.1 | 36.2 | 34.7 | 32.7 | 28.7 | 34.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Yeti Hide Bracers (19113) | 35.8 |  |  |  | 35.8 | 34.5 | 32.8 | 30.8 | 33.9 | top |  |
| 13 | Blackmist Armguards (12966) | 35.3 |  |  |  | 35.3 | 35.6 | 27.3 | 29.9 | 31.5 | top, guide |  |
| 14 | Feralheart Bands (226788) | 33.3 |  |  | 1.7 | 34.9 | 34.1 | 32.4 | 30.1 | 32.9 | top |  |
| 15 | Bracers of the Eclipse (18375) | 34.6 |  |  |  | 34.6 | 33.7 | 31.7 | 29.0 | 32.7 | top |  |
| 16 | Wristguards of Renown (22204) | 34.4 |  |  |  | 34.4 | 33.4 | 31.4 | 28.8 | 32.6 | top |  |
| 17 | Deepfury Bracers (13120) | 32.3 |  |  |  | 32.3 | 31.2 | 29.1 | 25.0 | 30.5 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 32.1 |  |  |  | 32.1 | 30.9 | 28.1 | 26.0 | 29.6 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 32.0 |  |  |  | 32.0 | 29.9 | 29.0 | 26.3 | 30.1 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 30.9 |  |  |  | 30.9 | 29.6 | 28.5 | 27.3 | 27.3 | top |  |
| 20 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 31.2 |  |  |  | 31.2 | 29.8 | 28.3 | 25.7 | 29.5 | top |  |
| 21 | Dreamsap Wristguards (278542) | 30.7 |  |  |  | 30.7 | 31.0 | 24.6 | 25.9 | 27.1 | top |  |
| 22 | Mighty Armsplints of the Champion (10147, suffix 990421) | 30.7 |  |  |  | 30.7 | 29.4 | 28.3 | 27.1 | 27.1 | top |  |
| 23 | Supreme Bracers of the Champion (15436, suffix 990421) | 30.7 |  |  |  | 30.7 | 29.4 | 28.3 | 27.1 | 27.1 | top |  |
| 40 | Feralheart Wraps (226775) | 23.4 |  |  | 1.7 | 25.1 | 24.3 | 24.3 | 23.5 | 22.7 | set partner |  |
| 41 | Feralheart Bindings (226782) | 23.4 |  |  | 1.7 | 25.1 | 24.3 | 24.3 | 23.5 | 22.7 | set partner |  |
| 57 | Wildheart Bracers (16714) | 16.9 |  |  | 2.1 | 18.9 | 19.0 | 18.9 | 17.9 | 16.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Bracers (16703) | 15.1 |  |  | 1.7 | 16.8 | 16.0 | 15.7 | 15.8 | 15.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Bracers (16697) | 12.9 |  |  | 1.7 | 14.6 | 14.0 | 13.8 | 13.7 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 12.8 |  |  | 1.7 | 14.5 | 13.9 | 13.6 | 13.0 | 13.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 69.9 |  |  | 7.5 | 77.4 | 75.7 | 67.7 | 67.9 | 71.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Gloves of Bitter Service (278464) | 73.5 |  |  |  | 73.5 | 73.1 | 59.2 | 60.4 | 65.1 | top |  |
| 3 | Mooncrusher Handguards (278924) | 71.3 |  |  |  | 71.3 | 69.8 | 62.0 | 62.2 | 65.4 | top |  |
| 4 | Talons of the Iron Raven (279503) | 70.3 |  |  |  | 70.3 | 70.6 | 57.4 | 58.6 | 67.4 | top |  |
| 5 | Feralheart Grips (226802) | 66.5 |  |  | 1.7 | 68.2 | 65.1 | 60.3 | 52.7 | 65.3 | top, guide |  |
| 6 | Grovekeeper Gauntlets (273897) | 59.0 |  |  | 7.5 | 66.5 | 65.1 | 58.6 | 58.9 | 61.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Theramore Gloves (271948) | 64.3 |  |  |  | 64.3 | 62.0 | 57.7 | 50.8 | 61.5 | top |  |
| 8 | Godhunter Grips (278390) | 63.3 |  |  |  | 63.3 | 62.2 | 55.4 | 51.4 | 59.6 | top |  |
| 9 | Gloves of Stolen Divinity (280209) | 62.6 |  |  |  | 62.6 | 62.3 | 58.1 | 52.8 | 59.4 | top |  |
| 10 | Grovekeeper Mitts (280997) | 59.5 |  |  | 1.6 | 61.0 | 59.1 | 56.2 | 51.7 | 57.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 59.2 |  |  |  | 59.2 | 56.4 | 52.8 | 46.2 | 54.2 | top |  |
| 12 | Plaguebat Fur Gloves (18744) | 56.2 |  |  |  | 56.2 | 53.5 | 49.1 | 45.0 | 50.1 | top |  |
| 13 | Theramore Gloves (271949) | 55.0 |  |  |  | 55.0 | 53.1 | 49.5 | 43.6 | 52.5 | top |  |
| 14 | Grovekeeper Mitts (273889) | 52.2 |  |  | 1.6 | 53.7 | 52.0 | 49.5 | 45.5 | 50.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Vaelorian's Clutches (278264) | 53.6 |  |  |  | 53.6 | 51.4 | 49.2 | 44.2 | 50.1 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 52.3 |  |  |  | 52.3 | 50.1 | 48.3 | 43.7 | 48.8 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 52.4 |  |  |  | 52.4 | 50.2 | 48.4 | 43.5 | 49.0 | top, guide |  |
| 17 | Songwood Grasps (278941) | 50.7 |  |  |  | 50.7 | 49.4 | 36.5 | 42.1 | 46.7 | top |  |
| 18 | Grovekeeper Grips (281003) | 42.6 |  |  | 5.4 | 48.0 | 46.2 | 46.1 | 45.0 | 43.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Timbermaw Brawlers (19049) | 47.0 |  |  |  | 47.0 | 46.3 | 43.4 | 39.4 | 44.3 | top |  |
| 20 | Shadowcraft Gloves (16712) | 44.8 |  |  | 2.1 | 46.9 | 45.6 | 43.2 | 39.2 | 44.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Feralheart Fists (226793) | 44.3 |  |  | 1.7 | 46.0 | 45.0 | 42.7 | 39.1 | 43.2 | set partner |  |
| 23 | Rothide Handguards (278430) | 45.4 |  |  |  | 45.4 | 43.8 | 41.6 | 41.6 | 40.4 | top |  |
| 25 | Grovekeeper Handguards (280965) | 44.6 |  |  |  | 44.6 | 44.2 | 43.6 | 43.2 | 40.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Grovekeeper Grips (273885) | 37.4 |  |  | 5.4 | 42.8 | 41.2 | 41.2 | 40.2 | 39.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (273893) | 39.5 |  |  |  | 39.5 | 39.3 | 38.7 | 38.4 | 35.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Cadaverous Gloves (14640) | 36.2 |  |  | 2.6 | 38.8 | 38.8 | 37.7 | 36.6 | 35.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 54 | Stormshroud Gloves (21278) | 31.8 |  |  | 0.1 | 31.9 | 34.1 | 27.4 | 28.8 | 27.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Feralheart Hands (226777) | 32.1 |  |  | 1.7 | 33.8 | 32.7 | 32.6 | 31.6 | 30.5 | set partner |  |
| 59 | Feralheart Gauntlets (226784) | 31.4 |  |  | 1.7 | 33.1 | 32.0 | 32.0 | 30.9 | 29.7 | set partner |  |
| 79 | Dreadmist Wraps (16705) | 26.6 |  |  | 1.7 | 28.3 | 28.4 | 21.5 | 23.8 | 26.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Gloves (16717) | 23.4 |  |  | 2.1 | 25.5 | 25.1 | 25.5 | 23.8 | 21.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Gloves (16684) | 17.4 |  |  | 1.7 | 19.1 | 18.4 | 18.2 | 17.9 | 17.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Gloves (16692) | 17.4 |  |  | 1.7 | 19.1 | 18.4 | 18.2 | 17.9 | 17.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 89.0 |  |  |  | 89.0 | 84.0 | 78.0 | 67.5 | 79.4 | top, current |  |
| 2 | Lover's Guile (278965) | 65.5 |  |  |  | 65.5 | 64.8 | 53.4 | 50.8 | 61.8 | top |  |
| 3 | Feralheart Waistguard (226797) | 61.2 |  |  | 1.7 | 62.9 | 59.9 | 56.5 | 52.0 | 56.4 | top, guide |  |
| 4 | Veilpiercer Girdle (280070) | 57.6 |  |  |  | 57.6 | 54.1 | 51.3 | 45.9 | 49.9 | top |  |
| 5 | Shifter's Belt (272396) | 55.1 |  |  |  | 55.1 | 53.5 | 49.5 | 43.4 | 52.8 | top, guide |  |
| 6 | Moonsplitter Cord (278308) | 53.3 |  |  |  | 53.3 | 54.3 | 44.5 | 40.5 | 49.7 | top |  |
| 7 | Nagmara's Whipping Belt (11866) | 51.2 |  |  |  | 51.2 | 48.4 | 46.2 | 42.9 | 43.7 | top |  |
| 8 | Dinosaur Hide Belt (287040) | 50.5 |  |  |  | 50.5 | 48.2 | 46.5 | 42.8 | 47.4 | top, guide |  |
| 9 | Vosh'gajin's Strand (13962) | 48.5 |  |  |  | 48.5 | 47.6 | 44.1 | 38.7 | 46.2 | top |  |
| 10 | Belt of the Trickster (22325) | 47.5 |  |  |  | 47.5 | 45.4 | 42.5 | 36.7 | 45.1 | top |  |
| 11 | Feralheart Girdle (226789) | 45.5 |  |  | 1.7 | 47.1 | 46.8 | 40.3 | 38.9 | 43.9 | top, guide |  |
| 12 | Frostbite Girdle (14502) | 46.6 |  |  |  | 46.6 | 44.5 | 42.2 | 38.3 | 44.1 | top |  |
| 13 | Serpentine Sash (13118) | 44.9 |  |  |  | 44.9 | 43.3 | 40.7 | 37.1 | 42.6 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 44.6 |  |  |  | 44.6 | 43.5 | 41.1 | 38.7 | 38.8 | top |  |
| 15 | Shadowcraft Belt (16713) | 42.1 |  |  | 2.1 | 44.2 | 42.9 | 40.5 | 36.7 | 41.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Might of the Timbermaw (19044) | 43.9 |  |  |  | 43.9 | 43.2 | 40.2 | 36.5 | 41.6 | top |  |
| 17 | Stormpike Leather Girdle (19093) | 43.2 |  |  |  | 43.2 | 41.8 | 39.6 | 37.0 | 40.8 | top |  |
| 18 | Wildkeeper's Cord (278204) | 42.5 |  |  |  | 42.5 | 42.9 | 33.0 | 35.6 | 38.0 | top |  |
| 19 | Winterhide Cinch (278616) | 40.9 |  |  |  | 40.9 | 42.7 | 36.9 | 40.0 | 40.0 | top |  |
| 20 | Hivethrasher's Girdle (275614) | 42.7 |  |  |  | 42.7 | 40.4 | 39.1 | 37.3 | 40.1 | top, guide |  |
| 21 | Cloudrunner Girdle (13252) | 42.3 |  |  |  | 42.3 | 41.9 | 40.0 | 34.7 | 38.9 | top, guide |  |
| 22 | Flamescarred Girdle (13526) | 41.7 |  |  |  | 41.7 | 38.1 | 38.2 | 35.9 | 35.7 | top |  |
| 23 | Adventurer's Belt of the Monkey (10259, suffix 621) | 41.6 |  |  |  | 41.6 | 39.7 | 37.6 | 33.9 | 39.4 | top |  |
| 26 | Cadaverous Belt (14636) | 38.2 |  |  | 2.6 | 40.8 | 40.3 | 38.2 | 36.0 | 40.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Elderwild Waistcord (279252) | 40.1 |  |  |  | 40.1 | 38.2 | 37.8 | 37.3 | 36.8 | top |  |
| 30 | Highlander's Leather Girdle (20045) | 35.6 |  |  | 2.0 | 37.5 | 38.9 | 37.7 | 37.1 | 34.3 | top |  |
| 40 | Highlander's Lizardhide Girdle (20046) | 32.3 |  |  | 2.0 | 34.3 | 34.9 | 34.5 | 33.7 | 31.0 | set partner |  |
| 43 | Feralheart Sash (226772) | 32.1 |  |  | 1.7 | 33.8 | 34.2 | 33.5 | 33.3 | 30.8 | set partner |  |
| 47 | Feralheart Cord (226780) | 31.5 |  |  | 1.7 | 33.2 | 32.0 | 31.9 | 31.0 | 30.1 | set partner |  |
| 57 | Wildheart Belt (16716) | 27.3 |  |  | 2.1 | 29.4 | 28.5 | 28.4 | 27.5 | 26.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Belt (16702) | 17.9 |  |  | 1.7 | 19.6 | 18.7 | 18.4 | 18.0 | 18.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Belt (16685) | 15.0 |  |  | 1.7 | 16.7 | 16.1 | 15.9 | 15.3 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 13.2 |  |  | 1.7 | 14.9 | 14.5 | 14.4 | 14.0 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 99.7 |  |  | 7.5 | 107.2 | 103.0 | 98.0 | 90.2 | 97.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 97.4 |  |  |  | 97.4 | 94.3 | 84.4 | 80.8 | 89.8 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 85.4 |  |  | 7.5 | 93.0 | 89.4 | 85.1 | 78.4 | 84.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Nightsaber Leggings (279488) | 92.2 |  |  |  | 92.2 | 89.3 | 78.6 | 73.7 | 86.9 | top, current |  |
| 5 | Leggings of Forgotten Duty (278248) | 92.0 |  |  |  | 92.0 | 88.6 | 82.1 | 78.4 | 80.5 | top |  |
| 6 | Feralheart Legguards (226799) | 89.0 |  |  | 1.7 | 90.7 | 86.4 | 82.1 | 76.9 | 81.6 | top, guide |  |
| 7 | Sentinel's Leather Pants (22749) | 88.0 |  |  |  | 88.0 | 85.4 | 80.9 | 74.0 | 83.5 | top |  |
| 8 | Dusksong Dungarees (278294) | 87.9 |  |  |  | 87.9 | 87.5 | 75.1 | 73.3 | 84.1 | top |  |
| 9 | Grovekeeper Kilt (280995) | 78.2 |  |  | 1.6 | 79.8 | 77.5 | 74.2 | 69.3 | 74.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Warstrife Leggings (11821) | 79.1 |  |  |  | 79.1 | 75.2 | 70.3 | 62.6 | 75.1 | top, guide |  |
| 11 | Leggings of the White Summit (278319) | 74.1 |  |  |  | 74.1 | 75.5 | 64.7 | 67.8 | 68.1 | top |  |
| 12 | Leggings of Freedom and Sorrow (270115) | 75.2 |  |  |  | 75.2 | 71.0 | 67.3 | 60.2 | 67.1 | top |  |
| 13 | Sentinel's Lizardhide Pants (22750) | 72.6 |  |  |  | 72.6 | 71.0 | 68.4 | 64.5 | 67.4 | top |  |
| 14 | Plaguehound Leggings (18736) | 72.2 |  |  |  | 72.2 | 70.7 | 60.5 | 54.3 | 67.5 | top |  |
| 15 | Grovekeeper Kilt (273888) | 68.6 |  |  | 1.6 | 70.2 | 68.1 | 65.2 | 60.9 | 65.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Cured Staghide Leggings (276339) | 70.0 |  |  |  | 70.0 | 66.0 | 62.6 | 55.4 | 61.4 | top |  |
| 17 | Shadowcraft Pants (16709) | 65.5 |  |  | 2.1 | 67.6 | 64.9 | 61.6 | 54.5 | 63.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Unbridled Leggings (18298) | 66.1 |  |  |  | 66.1 | 63.0 | 60.6 | 56.8 | 57.0 | top |  |
| 19 | Grovekeeper Trousers (281001) | 59.9 |  |  | 5.4 | 65.3 | 62.8 | 62.8 | 61.1 | 59.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Crypt Stalker Leggings (13531) | 64.1 |  |  |  | 64.1 | 61.2 | 57.3 | 55.1 | 53.2 | top |  |
| 21 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 62.2 |  |  |  | 62.2 | 59.4 | 56.6 | 51.4 | 58.4 | top |  |
| 22 | Blademaster Leggings (12963) | 60.1 |  |  |  | 60.1 | 61.9 | 50.9 | 45.3 | 62.1 | top |  |
| 23 | Warbear Woolies (15065) | 61.9 |  |  |  | 61.9 | 61.1 | 57.2 | 52.1 | 58.3 | guide |  |
| 24 | Feralheart Trousers (226791) | 60.1 |  |  | 1.7 | 61.8 | 60.4 | 58.0 | 54.6 | 57.4 | top |  |
| 29 | Grovekeeper Legguards (280971) | 59.9 |  |  |  | 59.9 | 57.4 | 57.4 | 55.7 | 53.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 32 | Cadaverous Leggings (14638) | 55.5 |  |  | 2.6 | 58.1 | 57.3 | 54.8 | 52.3 | 55.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Cabochon-Stitched Leggings (278663) | 57.8 |  |  |  | 57.8 | 56.6 | 56.0 | 55.5 | 53.5 | top |  |
| 34 | Grovekeeper Trousers (273884) | 51.8 |  |  | 5.4 | 57.2 | 55.0 | 55.0 | 53.5 | 51.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Defias Enforcer's Legguards (276746) | 54.0 |  |  |  | 54.0 | 52.6 | 44.9 | 40.6 | 49.0 | unvalued: set not in the sim |  |
| 44 | Grovekeeper Legguards (273892) | 51.8 |  |  |  | 51.8 | 49.6 | 49.6 | 48.1 | 46.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 56 | Feralheart Pants (226787) | 46.6 |  |  | 1.7 | 48.3 | 46.7 | 46.7 | 45.1 | 43.3 | set partner |  |
| 57 | Wildheart Kilt (16719) | 46.1 |  |  | 2.1 | 48.2 | 47.3 | 46.6 | 45.3 | 43.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Feralheart Kilt (226779) | 45.2 |  |  | 1.7 | 46.9 | 45.4 | 45.4 | 43.7 | 41.8 | set partner |  |
| 65 | Stormshroud Pants (15057) | 42.8 |  |  | 0.1 | 42.8 | 44.8 | 42.2 | 38.4 | 42.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 109 | Magister's Leggings (16687) | 30.7 |  |  | 1.7 | 32.4 | 32.3 | 26.2 | 27.9 | 29.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Leggings (16699) | 27.9 |  |  | 1.7 | 29.6 | 28.3 | 27.9 | 27.7 | 27.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | The Postmaster's Trousers (13389) | 25.7 |  |  | 2.2 | 27.9 | 26.8 | 26.5 | 26.1 | 25.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 125 | Devout Skirt (16694) | 25.7 |  |  | 1.7 | 27.4 | 26.3 | 26.1 | 25.6 | 25.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 73.6 |  |  | 7.5 | 81.1 | 79.0 | 71.4 | 69.9 | 71.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 78.3 |  |  |  | 78.3 | 76.5 | 65.9 | 65.7 | 69.0 | top |  |
| 3 | Grovekeeper Treads (273899) | 64.4 |  |  | 7.5 | 71.9 | 70.1 | 63.5 | 62.0 | 63.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Drudge Boots (21532) | 69.3 |  |  |  | 69.3 | 66.7 | 64.0 | 58.8 | 64.3 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 69.1 |  |  |  | 69.1 | 66.3 | 62.4 | 54.1 | 65.2 | top |  |
| 6 | Stillwater Striders (278930) | 67.9 |  |  |  | 67.9 | 66.4 | 62.3 | 56.1 | 64.5 | top |  |
| 7 | Grovekeeper Sandals (280996) | 65.8 |  |  | 1.6 | 67.4 | 65.1 | 61.7 | 55.8 | 63.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 65.7 |  |  |  | 65.7 | 64.3 | 60.7 | 55.8 | 62.3 | top |  |
| 9 | Feralheart Treads (226803) | 62.4 |  |  | 1.7 | 64.1 | 61.4 | 58.7 | 56.0 | 59.2 | top, guide |  |
| 10 | Ash Covered Boots (18716) | 61.6 |  |  |  | 61.6 | 58.6 | 54.4 | 46.3 | 60.6 | top, guide |  |
| 11 | Boots of Ferocity (22472) | 59.1 |  |  |  | 59.1 | 56.7 | 53.7 | 48.9 | 52.6 | top, guide |  |
| 12 | Grovekeeper Sandals (273891) | 57.4 |  |  | 1.6 | 58.9 | 57.0 | 54.1 | 49.0 | 55.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Summitrider Footpads (278274) | 55.7 |  |  |  | 55.7 | 56.1 | 43.6 | 46.9 | 49.9 | top |  |
| 14 | Highlander's Leather Boots (20052) | 53.8 |  |  | 2.0 | 55.8 | 54.0 | 51.9 | 48.0 | 52.2 | top |  |
| 15 | Grovekeeper Stompers (281002) | 50.2 |  |  | 5.4 | 55.6 | 55.0 | 48.6 | 49.5 | 50.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Grovewalker Treads (278211) | 55.4 |  |  |  | 55.4 | 55.5 | 46.4 | 42.3 | 50.7 | top |  |
| 17 | Shadowcraft Boots (16711) | 52.2 |  |  | 2.1 | 54.3 | 52.6 | 48.0 | 42.8 | 51.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ravasaur Hide Footpads (279905) | 54.0 |  |  |  | 54.0 | 51.6 | 49.7 | 46.6 | 46.6 | top |  |
| 19 | Mongoose Boots (18506) | 53.5 |  |  |  | 53.5 | 51.3 | 48.3 | 41.9 | 50.3 | top |  |
| 20 | Dunestalker's Boots (20715) | 52.8 |  |  |  | 52.8 | 51.1 | 48.2 | 42.8 | 49.6 | top |  |
| 21 | Dawn Treaders (19052) | 52.7 |  |  |  | 52.7 | 50.7 | 48.1 | 44.4 | 49.8 | top |  |
| 22 | Highlander's Lizardhide Boots (20053) | 50.3 |  |  | 2.0 | 52.3 | 50.7 | 49.1 | 46.1 | 48.6 | top |  |
| 23 | Feralheart Walkers (226794) | 49.9 |  |  | 1.7 | 51.6 | 50.3 | 48.1 | 44.6 | 48.2 | top |  |
| 27 | Grovekeeper Stompers (273887) | 44.3 |  |  | 5.4 | 49.7 | 49.2 | 43.4 | 44.2 | 44.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Cadaverous Walkers (14641) | 45.3 |  |  | 2.6 | 47.9 | 46.6 | 45.7 | 44.9 | 44.3 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Grovekeeper Boots (280967) | 44.7 |  |  |  | 44.7 | 43.0 | 43.0 | 41.6 | 40.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Grovekeeper Boots (273895) | 39.4 |  |  |  | 39.4 | 37.8 | 37.8 | 36.6 | 35.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Feralheart Galoshes (226774) | 36.3 |  |  | 1.7 | 38.0 | 36.8 | 36.8 | 35.5 | 34.1 | set partner |  |
| 59 | Feralheart Sandals (226781) | 36.3 |  |  | 1.7 | 38.0 | 36.8 | 36.8 | 35.5 | 34.0 | set partner |  |
| 60 | Defias Enforcer's Prowlers (287021) | 37.8 |  |  |  | 37.8 | 36.9 | 35.9 | 35.4 | 34.8 | unvalued: set not in the sim |  |
| 71 | Wildheart Boots (16715) | 32.9 |  |  | 2.1 | 35.0 | 33.9 | 33.9 | 32.7 | 31.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Sandals (16704) | 25.4 |  |  | 1.7 | 27.1 | 25.7 | 25.2 | 25.3 | 25.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | The Postmaster's Treads (13391) | 23.6 |  |  | 2.2 | 25.8 | 24.6 | 24.2 | 24.1 | 24.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 114 | Devout Sandals (16691) | 19.5 |  |  | 1.7 | 21.2 | 20.4 | 20.2 | 19.8 | 19.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 18.0 |  |  | 1.7 | 19.7 | 19.1 | 19.0 | 18.5 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 17.3 |  |  |  | 17.3 | 16.5 | 16.2 | 16.2 | 16.1 | unvalued: set not in the sim |  |

## finger (31 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 36.3 |  |  |  | 36.3 | 33.7 | 31.3 | 29.5 | 31.9 | top, current |  |
| 2 | Warden's Signet of Vigilance (275984) | 32.5 |  |  |  | 32.5 | 30.8 | 23.8 | 25.9 | 31.0 | top, guide |  |
| 3 | The Uncertain Circle (278945) | 27.4 |  |  |  | 27.4 | 26.8 | 19.3 | 18.7 | 30.6 | top |  |
| 4 | Watcher's Signet of Vigilance (275980) | 30.3 |  |  |  | 30.3 | 28.8 | 21.9 | 23.8 | 28.7 | top |  |
| 5 | Gloomrunner's Ring (278426) | 29.2 |  |  |  | 29.2 | 29.3 | 17.3 | 18.8 | 28.8 | top |  |
| 6 | Ring of Awareness (272409) | 28.4 |  |  |  | 28.4 | 26.2 | 23.8 | 21.7 | 23.8 | top, guide |  |
| 7 | Tracker's Signet of Vigilance (275975) | 26.7 |  |  |  | 26.7 | 25.5 | 18.9 | 21.0 | 25.6 | top |  |
| 8 | Band of Fallen Ambition (280212) | 24.4 |  |  |  | 24.4 | 26.3 | 13.2 | 14.0 | 23.8 | top |  |
| 9 | Basaltus' Seal (278269) | 25.8 |  |  |  | 25.8 | 23.9 | 21.8 | 20.9 | 23.0 | top |  |
| 10 | Drakeclaw Band of Eluding (10795, suffix 1769) | 23.6 |  |  |  | 23.6 | 22.0 | 18.3 | 12.1 | 25.5 | top |  |
| 10 | Drakeclaw Band of the Monkey (10795, suffix 610) | 23.8 |  |  |  | 23.8 | 21.9 | 19.6 | 16.9 | 22.2 | top |  |
| 10 | Drakeclaw Band of the Monkey (10795, suffix 609) | 24.0 |  |  |  | 24.0 | 22.0 | 19.7 | 16.7 | 22.4 | top |  |
| 11 | Band of the Steadfast Hero (22331) | 25.4 |  |  |  | 25.4 | 23.4 | 21.3 | 19.9 | 21.9 | top, guide |  |
| 12 | Cutthroat's Signet (272408) | 23.6 |  |  |  | 23.6 | 23.5 | 14.8 | 14.6 | 23.5 | top, current |  |
| 13 | Ring of Root and Star (278506) | 22.5 |  |  |  | 22.5 | 22.3 | 15.4 | 18.9 | 23.4 | top |  |
| 14 | Purified Loop (278927) | 22.5 |  |  |  | 22.5 | 20.3 | 18.7 | 17.7 | 19.6 | top |  |
| 15 | Ring of Demonic Potency (18315) | 22.5 |  |  |  | 22.5 | 20.3 | 18.7 | 17.1 | 18.9 | top, guide |  |
| 16 | Ezra's Seal of Authenticity (276396) | 21.1 |  |  |  | 21.1 | 19.9 | 17.4 | 15.7 | 21.8 | top |  |
| 17 | Myrmidon's Signet (2246) | 20.8 |  |  |  | 20.8 | 19.8 | 17.6 | 17.2 | 21.6 | top |  |
| 18 | Initiate's Signet of Vigilance (275971) | 21.6 |  |  |  | 21.6 | 20.9 | 14.7 | 16.8 | 20.9 | top |  |
| 19 | Naglering (11669) | 21.3 | 0.2 |  |  | 21.5 | 19.7 | 18.6 | 17.2 | 18.6 | top, guide |  |
| 20 | Warden's Signet of Ferocity (275981) | 19.8 |  |  |  | 19.8 | 20.7 | 12.7 | 16.2 | 19.6 | top |  |
| 21 | Innervating Band (18701) | 19.7 |  |  |  | 19.7 | 18.3 | 16.0 | 13.2 | 20.4 | top |  |
| 22 | Prismatic Band of Eluding (12017, suffix 1772) | 15.8 |  |  |  | 15.8 | 15.0 | 11.9 | 6.7 | 20.0 | top |  |
| 26 | Protector's Band (19514) | 17.9 |  |  |  | 17.9 | 17.4 | 15.0 | 13.2 | 18.7 | top |  |
| 28 | Don Julio's Band (19325) | 16.2 |  |  |  | 16.2 | 18.4 | 10.5 | 14.3 | 15.9 | guide |  |
| 33 | Band of Flesh (13373) | 17.7 |  |  |  | 17.7 | 16.6 | 15.3 | 15.5 | 18.0 | top, guide |  |
| 44 | Ouroboros Ring (260216) | 16.2 |  |  |  | 16.2 | 15.5 | 14.9 | 15.0 | 15.9 | top, guide |  |
| 59 | Ring of Protection (15855) | 14.4 |  |  |  | 14.4 | 13.6 | 13.7 | 13.2 | 13.7 | guide |  |
| 122 | The Postmaster's Seal (13392) | 4.4 |  |  | 2.2 | 6.5 | 6.1 | 5.9 | 6.2 | 6.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 28.9 |  |  |  | 28.9 | 26.2 | 24.0 | 21.5 | 23.7 | top |  |
| 2 | Defender's Grip Stabilizer (272440) | 28.1 |  |  |  | 28.1 | 25.4 | 23.2 | 19.1 | 21.0 | top, guide |  |
| 3 | Stormpike Insignia Rank 6 (17904) | 15.9 |  |  |  | 15.9 | 15.1 | 11.3 | 4.9 | 23.6 | top, unvalued: unmodelled use |  |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 23.1 |  |  | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | top, current |  |
| 5 | Cannonball Runner (13382) | 2.8 | 15.3 |  |  | 18.1 | 18.7 | 15.4 | 16.6 | 17.7 | top, guide |  |
| 6 | Onyxia Blood Talisman (18406) | 17.6 |  |  |  | 17.6 | 14.3 | 14.3 | 11.8 | 13.0 | top |  |
| 7 | The Lion Horn of Stormwind (14557) | 17.3 |  |  |  | 17.3 | 15.7 | 14.3 | 11.7 | 12.9 | top, guide |  |
| 8 | The Hanging Thread (278939) | 14.6 |  |  |  | 14.6 | 14.8 | 10.8 | 12.9 | 13.3 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 14.6 |  |  | 14.6 | 14.6 | 14.6 | 14.6 | 14.6 | top, current |  |
| 10 | Blackhand's Breadth (13965) | 2.0 | 10.9 |  |  | 12.9 | 14.3 | 13.7 | 14.5 | 13.0 | top |  |
| 11 | Demon's Blood (10779) | 13.1 |  |  |  | 13.1 | 12.5 | 9.0 | 9.0 | 9.1 | top |  |
| 12 | Fingerbreaker Stamp (276743) | 13.0 |  |  |  | 13.0 | 11.7 | 10.7 | 8.8 | 9.7 | top |  |
| 13 | Smotts' Compass (4130) | 8.0 |  |  |  | 8.0 | 7.6 | 5.6 | 2.5 | 11.8 | top |  |
| 14 | Mark of Tyranny (13966) | 8.0 |  |  |  | 8.0 | 7.6 | 5.6 | 2.5 | 11.8 | top, guide |  |
| 15 | Stormpike Insignia Rank 3 (17901) | 8.0 |  |  |  | 8.0 | 7.6 | 5.6 | 2.5 | 11.8 | top, unvalued: unmodelled use |  |
| 16 | Stormpike Insignia Rank 4 (17902) | 8.0 |  |  |  | 8.0 | 7.6 | 5.6 | 2.5 | 11.8 | top, unvalued: unmodelled use |  |
| 17 | Stormpike Insignia Rank 5 (17903) | 8.0 |  |  |  | 8.0 | 7.6 | 5.6 | 2.5 | 11.8 | top, unvalued: unmodelled use |  |
| 18 | Arena Grand Master (19024) | 8.0 |  |  |  | 8.0 | 7.6 | 5.6 | 2.5 | 11.8 | top, unvalued: unmodelled use |  |
| 19 | Adaptive Combat Assistant (272437) | 1.4 | 6.2 |  |  | 7.6 | 9.0 | 3.7 | 7.5 | 10.2 | top, guide |  |
| 20 | Everlook Pathcarver (274759) | 2.4 | 7.1 |  |  | 9.5 | 9.0 | 9.6 | 9.2 | 8.6 | top |  |
| 21 | Volunteer's Lucky Seal (271906) | 9.2 |  |  |  | 9.2 | 8.0 | 7.3 | 8.2 | 9.1 | top |  |
| 22 | Talisman of Arathor (20071) | 8.8 |  |  |  | 8.8 | 7.9 | 7.4 | 8.2 | 9.1 | top, unvalued: unmodelled use |  |
| 23 | Eye of the Beast (13968) | 2.0 | 5.3 |  |  | 7.3 | 8.8 | 8.2 | 8.9 | 7.5 | top |  |
| 24 | Force of Will (11810) | 8.6 | 0.1 |  |  | 8.7 | 7.9 | 7.2 | 6.0 | 6.6 | top, guide |  |
| 25 | Infernal Lasso (219345) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | top |  |
| 26 | Everlook Delivery Bot (274760) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | top |  |
| 27 | Smokey's Lighter (13171) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | top |  |
| 28 | Prism of Duality (278304) | 6.6 |  |  |  | 6.6 | 8.0 | 0.2 | 3.0 | 5.7 | top |  |
| 29 | Talisman of Arathor (21117) | 7.3 |  |  |  | 7.3 | 6.6 | 6.2 | 6.8 | 7.6 | unvalued: unmodelled use |  |
| 34 | Golden Banana (270226) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | top |  |
| 36 | Cleansed Vilebranch Medallion (270275) | 5.2 |  |  |  | 5.2 | 6.3 | 1.4 | 3.1 | 4.7 | guide |  |
| 37 | Ultra-Flash Shadow Reflector (18639) | 5.9 |  |  |  | 5.9 | 6.2 | 2.5 | 4.2 | 3.6 | unvalued: unmodelled use |  |
| 41 | Heart of Wyrmthalak (22321) | 0.2 | 5.4 |  |  | 5.6 | 4.8 | 5.5 | 5.5 | 5.5 | guide |  |
| 42 | Mark of the Chosen (17774) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | guide |  |
| 49 | Hand of Justice (11815) | 1.1 | 2.3 |  |  | 3.4 | 3.7 | 3.4 | 3.4 | 3.5 | guide |  |
| 51 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 3.0 |  |  |  | 3.0 | 2.5 | 1.7 | 2.2 | 1.8 | guide |  |
| 58 | Vigilance Charm (18370) | 2.1 |  |  |  | 2.1 | 2.5 | 2.0 | 2.1 | 2.2 | guide |  |
| 68 | Heart of Noxxion (17744) | 1.4 |  |  |  | 1.4 | 1.1 | 1.5 | 1.2 | 0.9 | unvalued: unmodelled use |  |
| 69 | Bolt's Charged Eyeball (280032) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | guide |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.2 |  |  |  | 0.2 | -1.0 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 74 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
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
| 95 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 117 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (68 of 913 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Halberd of Regret (278228) | 62.6 |  |  |  | 62.6 | 58.6 | 50.8 | 48.3 | 56.3 | top, top two-hand, guide | yes |
| 2 | Manual Crowd Pummeler (9449) | 7.7 | 53.2 |  |  | 60.9 | 61.4 | 59.9 | 59.0 | 61.2 | top, top two-hand, guide |  |
| 3 | Unyielding Maul (18531) | 47.3 |  |  |  | 47.3 | 43.8 | 41.9 | 37.6 | 40.1 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 43.0 |  |  |  | 43.0 | 40.0 | 36.9 | 36.5 | 39.5 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 39.3 |  |  |  | 39.3 | 37.6 | 32.5 | 28.4 | 40.9 | top, top two-hand, current |  |
| 6 | Ice Barbed Spear (19106) | 35.7 |  |  |  | 35.7 | 33.9 | 29.6 | 26.3 | 37.0 | top, top two-hand |  |
| 7 | Strataspike (278614) | 34.1 |  |  |  | 34.1 | 33.4 | 28.9 | 25.0 | 35.6 | top, top two-hand |  |
| 8 | Tuskblade Halberd (280059) | 28.0 |  |  |  | 28.0 | 28.6 | 16.4 | 21.2 | 33.7 | top, top two-hand, guide |  |
| 9 | Thorium Poleaxe (250615) | 31.9 |  |  |  | 31.9 | 30.6 | 26.1 | 21.4 | 33.1 | top, top two-hand |  |
| 10 | Beastslayer's Trident (279910) | 31.6 |  |  |  | 31.6 | 32.1 | 18.3 | 16.3 | 31.2 | top, top two-hand |  |
| 11 | Headspike (10799) | 31.4 |  |  |  | 31.4 | 29.4 | 26.6 | 25.7 | 28.2 | top, top two-hand |  |
| 12 | Bear Poking Stick (274419) | 30.2 |  |  |  | 30.2 | 29.0 | 24.7 | 20.1 | 31.3 | top, top two-hand |  |
| 13 | Worldspine Maul (278427) | 30.0 |  |  |  | 30.0 | 30.2 | 27.0 | 30.1 | 31.2 | top, top two-hand |  |
| 14 | Fierce Mauler of the Champion (15266, suffix 990575) | 29.9 |  |  |  | 29.9 | 27.7 | 25.3 | 24.8 | 27.2 | top |  |
| 14 | Fierce Mauler of the Monkey (15266, suffix 635) | 28.9 |  |  |  | 28.9 | 26.7 | 23.6 | 20.8 | 30.0 | top |  |
| 15 | Brutehammer of the Champion (15267, suffix 990575) | 29.9 |  |  |  | 29.9 | 27.7 | 25.3 | 24.8 | 27.2 | top |  |
| 15 | Brutehammer of the Monkey (15267, suffix 635) | 28.9 |  |  |  | 28.9 | 26.7 | 23.6 | 20.8 | 30.0 | top |  |
| 16 | Painbringer of the Champion (15265, suffix 990546) | 26.0 |  |  |  | 26.0 | 24.2 | 22.0 | 21.7 | 23.9 | top |  |
| 16 | Painbringer of the Monkey (15265, suffix 632) | 27.3 |  |  |  | 27.3 | 25.3 | 22.3 | 19.6 | 28.3 | top |  |
| 17 | Magus Long Staff of the Monkey (15276, suffix 632) | 27.3 |  |  |  | 27.3 | 25.3 | 22.3 | 19.6 | 28.3 | top |  |
| 18 | Solstice Staff of the Monkey (15278, suffix 632) | 27.3 |  |  |  | 27.3 | 25.3 | 22.3 | 19.6 | 28.3 | top |  |
| 19 | Parallax (278671) | 24.3 |  |  |  | 24.3 | 18.0 | 15.8 | 22.4 | 28.2 | top |  |
| 20 | Drazhuul, Harvester of Empires (278678) | 25.7 |  |  |  | 25.7 | 27.6 | 15.1 | 20.2 | 25.2 | top |  |
| 21 | Huntsman's Harpoon (22314) | 26.2 |  |  |  | 26.2 | 24.8 | 20.8 | 14.2 | 27.2 | top |  |
| 22 | Backbreaker of the Champion (15264, suffix 990516) | 25.3 |  |  |  | 25.3 | 23.6 | 21.4 | 21.0 | 23.1 | top |  |
| 22 | Backbreaker of the Monkey (15264, suffix 629) | 25.7 |  |  |  | 25.7 | 23.8 | 21.0 | 18.5 | 26.6 | top |  |
| 23 | Soulrip Staff (278229) | 24.6 |  |  |  | 24.6 | 25.5 | 23.1 | 26.4 | 25.7 | top, top two-hand |  |
| 24 | Legionite Glaive (250619) | 24.6 |  |  |  | 24.6 | 26.3 | 16.3 | 15.3 | 24.7 | top |  |
| 25 | Stoneraven (13059) | 25.0 |  |  |  | 25.0 | 23.9 | 20.9 | 19.1 | 26.0 | top |  |
| 26 | Impervious Giant (11921) | 23.3 |  |  |  | 23.3 | 25.3 | 17.2 | 21.7 | 23.0 | top, guide |  |
| 27 | Ironbark Staff (20069) | 23.5 |  |  |  | 23.5 | 25.0 | 23.4 | 25.2 | 23.6 | top, top two-hand |  |
| 30 | Abysswalker Greathammer (280206) | 23.9 | -0.5 |  |  | 23.3 | 22.9 | 20.3 | 22.3 | 24.3 | top |  |
| 33 | The Unstoppable Force (19323) | 20.2 |  |  |  | 20.2 | 22.7 | 19.8 | 22.7 | 21.2 | top, guide: unmodelled chance on hit |  |
| 35 | Gallowsbough (278664) | 20.6 |  |  |  | 20.6 | 21.1 | 19.2 | 21.8 | 21.6 | top |  |
| 36 | Greenhammer (279261) | 21.3 |  |  |  | 21.3 | 21.2 | 13.1 | 14.5 | 21.1 | top one-hand, guide |  |
| 45 | Stormwraith's Talon (278220) | 15.7 |  |  |  | 15.7 | 16.8 | 9.9 | 13.5 | 18.9 | top one-hand |  |
| 49 | Edge of Obsession (278670) | 16.6 |  |  |  | 16.6 | 15.5 | 13.4 | 10.7 | 17.3 | top one-hand |  |
| 50 | Scarlet Kris (5267) | 16.1 |  |  |  | 16.1 | 14.9 | 13.1 | 11.6 | 16.7 | top one-hand |  |
| 56 | Flame Wrath (11809) | 14.5 | 0.6 |  |  | 15.1 | 14.4 | 13.1 | 14.3 | 15.6 | guide |  |
| 57 | Sentinel's Blade (19546) | 15.0 |  |  |  | 15.0 | 14.0 | 12.1 | 9.6 | 15.6 | top one-hand |  |
| 58 | Bagh Nakh (250618) | 15.0 |  |  |  | 15.0 | 14.0 | 12.1 | 9.6 | 15.6 | top one-hand |  |
| 61 | Spire of the Stoneshaper (12532) | 14.6 |  |  |  | 14.6 | 13.2 | 12.4 | 13.7 | 15.2 | unvalued: unmodelled use |  |
| 62 | Secare'alas, Edge of Shattering Skies (278461) | 13.0 | 0.8 |  |  | 13.8 | 14.7 | 6.0 | 9.5 | 13.0 | top one-hand |  |
| 64 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 14.1 |  |  |  | 14.1 | 13.1 | 11.9 | 11.6 | 12.7 | top one-hand |  |
| 65 | Dream's Divide (279513) | 13.6 |  |  |  | 13.6 | 13.9 | 7.0 | 10.0 | 13.1 | top one-hand |  |
| 66 | Sentinel's Blade (19547) | 13.3 |  |  |  | 13.3 | 12.4 | 10.7 | 8.6 | 13.8 | top one-hand |  |
| 69 | Hurley's Tankard (18044) | 13.2 |  |  |  | 13.2 | 12.0 | 10.9 | 10.5 | 13.6 | top one-hand |  |
| 70 | Dire Nail of the Monkey (10828, suffix 603) | 13.6 |  |  |  | 13.6 | 12.8 | 10.5 | 9.6 | 13.5 | top one-hand |  |
| 72 | Tunnelweb Pincer (280085) | 12.8 |  |  |  | 12.8 | 12.5 | 11.0 | 10.3 | 13.4 | top one-hand |  |
| 74 | Mastersmith's Hammer (18048) | 12.8 |  |  |  | 12.8 | 13.3 | 6.3 | 9.3 | 12.3 | top one-hand |  |
| 85 | Timeworn Mace (18376) | 12.1 |  |  |  | 12.1 | 11.6 | 10.9 | 11.3 | 12.1 | top one-hand |  |
| 91 | Blade of the New Moon (18372) | 11.0 |  |  |  | 11.0 | 9.9 | 9.3 | 10.2 | 11.4 | top one-hand |  |
| 100 | Sageclaw (20070) | 9.4 |  |  |  | 9.4 | 10.3 | 9.4 | 10.5 | 9.6 | top one-hand |  |
| 124 | Fist of Stone (17733) | 8.0 |  |  |  | 8.0 | 7.3 | 6.8 | 7.5 | 8.3 | unvalued: unmodelled chance on hit |  |
| 154 | Enchanted Azsharite Felbane Staff (10698) | 3.8 |  |  |  | 3.8 | 4.7 | 3.7 | 3.9 | 4.0 | unvalued: unmodelled use |  |
| 160 | Fist of the Damned (10804) | 4.3 |  |  |  | 4.3 | 3.9 | 3.6 | 2.9 | 3.2 | unvalued: unmodelled chance on hit |  |
| 165 | Hammer of the Titans (12796) | 3.1 |  |  |  | 3.1 | 3.8 | 3.0 | 3.2 | 3.3 | unvalued: unmodelled chance on hit |  |
| 185 | Fist of Stone (17943) | 2.1 |  |  |  | 2.1 | 2.1 | 2.2 | 1.9 | 1.8 | unvalued: unmodelled chance on hit |  |
| 186 | Enchanted Azsharite Felbane Dagger (10697) | 1.7 |  |  |  | 1.7 | 2.1 | 1.7 | 1.8 | 1.8 | unvalued: unmodelled use |  |
| 214 | Smoldering Claw (12243) | 0.1 |  |  |  | 0.1 | -0.5 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 225 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 226 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 228 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 230 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 237 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 17.7 |  |  |  | 17.7 | 16.3 | 14.4 | 12.7 | 18.3 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 17.7 |  |  |  | 17.7 | 16.3 | 14.4 | 12.7 | 18.3 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 17.7 |  |  |  | 17.7 | 16.3 | 14.4 | 12.7 | 18.3 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 16.1 |  |  |  | 16.1 | 14.9 | 13.1 | 11.6 | 16.7 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 16.1 |  |  |  | 16.1 | 14.9 | 13.1 | 11.6 | 16.7 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 16.1 |  |  |  | 16.1 | 14.9 | 13.1 | 11.6 | 16.7 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 16.1 |  |  |  | 16.1 | 14.9 | 13.1 | 11.6 | 16.7 | top |  |
| 8 | Tome of Knowledge (13385) | 14.5 |  |  |  | 14.5 | 13.9 | 12.1 | 10.9 | 15.1 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 14.5 |  |  |  | 14.5 | 13.4 | 11.8 | 10.4 | 15.0 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 14.5 |  |  |  | 14.5 | 13.4 | 11.8 | 10.4 | 15.0 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 14.5 |  |  |  | 14.5 | 13.4 | 11.8 | 10.4 | 15.0 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 14.5 |  |  |  | 14.5 | 13.4 | 11.8 | 10.4 | 15.0 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 14.5 |  |  |  | 14.5 | 13.4 | 11.8 | 10.4 | 15.0 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 14.5 |  |  |  | 14.5 | 13.4 | 11.8 | 10.4 | 15.0 | top |  |
| 15 | Gossamer Rod of the Monkey (7557, suffix 605) | 12.9 |  |  |  | 12.9 | 11.9 | 10.5 | 9.2 | 13.3 | top |  |
| 16 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 12.9 |  |  |  | 12.9 | 11.9 | 10.5 | 9.2 | 13.3 | top |  |
| 17 | Gaea's Scepter of the Monkey (15983, suffix 605) | 12.9 |  |  |  | 12.9 | 11.9 | 10.5 | 9.2 | 13.3 | top |  |
| 18 | Insurgent's Manifesto (271932) | 12.4 |  |  |  | 12.4 | 11.2 | 10.5 | 11.6 | 12.9 | top |  |
| 19 | Despair's End (278405) | 11.0 |  |  |  | 11.0 | 9.9 | 9.3 | 10.2 | 11.4 | top |  |
| 20 | Insurgent's Manifesto (271933) | 10.2 |  |  |  | 10.2 | 9.3 | 8.7 | 9.6 | 10.6 | top |  |
| 21 | Brightly Glowing Stone (18523) | 10.2 |  |  |  | 10.2 | 9.2 | 8.7 | 9.6 | 10.6 | top |  |
| 27 | Furbolg Medicine Pouch (16768) | 7.3 |  |  |  | 7.3 | 6.6 | 6.2 | 6.8 | 7.6 | unvalued: unmodelled use |  |
| 61 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -13.1 |  |  |  | -13.1 | -12.4 | -10.4 | -7.1 | -13.6 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | top, current |  |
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

