# Shortlist: druid_bear_balanced

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d587829e7b4d3295f6dc`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 11.1393, Expertise 9.9831, MeleeHaste 7.1371, Crit 4.9096, Hit 4.3188, Defense 2.1976
- below 8% hit: Dodge 11.5551, Expertise 6.3952, Hit 4.7855, Crit 4.3310, MeleeHaste 3.3693, Defense 2.3071
- above 8% hit: Expertise 12.3084, Dodge 7.6918, MeleeHaste 6.6839, Crit 3.6424, Defense 2.1510, Hit 1.5012
- below 440 Defense: Expertise 9.9880, Dodge 5.5678, MeleeHaste 5.0698, Hit 4.7797, Crit 3.8125, Stamina 0.9066
- above 440 Defense: Expertise 11.8053, Hit 7.7581, Dodge 7.2719, MeleeHaste 4.7898, Crit 4.6059, Defense 1.3352

## head (34 of 1250 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 120.5 |  |  | 12.9 | 133.4 | 139.3 | 129.2 | 92.4 | 100.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Roostkeeper's Visage (278273) | 126.6 |  |  |  | 126.6 | 129.2 | 128.2 | 89.4 | 97.9 | top |  |
| 3 | Mask of the Dreadmother (278936) | 121.4 |  |  |  | 121.4 | 125.0 | 119.0 | 81.7 | 89.4 | top |  |
| 4 | Feralheart Faceguard (226801) | 108.1 |  |  | 1.1 | 109.1 | 112.8 | 107.7 | 77.5 | 81.8 | top, guide |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 112.5 |  |  |  | 112.5 | 109.5 | 109.7 | 84.9 | 91.8 | top |  |
| 6 | Outlaw's Collar (279253) | 110.6 |  |  |  | 110.6 | 111.3 | 106.6 | 79.2 | 84.4 | top, guide |  |
| 7 | Warbear Helm (252485) | 101.1 |  |  |  | 101.1 | 103.7 | 99.2 | 73.9 | 77.3 | top, guide |  |
| 8 | Mask of Festering Madness (278237) | 100.6 |  |  |  | 100.6 | 102.9 | 93.8 | 73.9 | 83.4 | top |  |
| 9 | Grovekeeper Antlers (280992) | 94.5 |  |  | 1.9 | 96.4 | 98.8 | 94.2 | 71.0 | 75.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Bone Ring Helm (14539) | 91.5 |  |  |  | 91.5 | 94.9 | 91.0 | 64.5 | 68.3 | top, guide |  |
| 11 | Grovekeeper Cowl (280998) | 82.8 |  |  | 4.5 | 87.3 | 91.8 | 85.1 | 67.4 | 72.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Feralheart Cap (226792) | 87.5 |  |  | 1.1 | 88.6 | 89.4 | 85.0 | 64.7 | 69.0 | top |  |
| 13 | Shadowcraft Cap (16707) | 84.9 |  |  | 1.5 | 86.3 | 87.3 | 84.0 | 61.8 | 65.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Starsong Circlet (278457) | 81.3 |  |  |  | 81.3 | 86.1 | 76.1 | 61.6 | 68.6 | top |  |
| 15 | Shapeshifter's Helm (270117) | 82.9 |  |  |  | 82.9 | 84.0 | 80.6 | 53.7 | 60.0 | top |  |
| 16 | Stormrage Cover (16900) | 78.2 |  |  |  | 78.2 | 84.0 | 78.7 | 59.3 | 63.7 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Tattered Leather Hood (18698) | 81.1 |  |  |  | 81.1 | 83.6 | 77.6 | 60.3 | 65.6 | top, guide |  |
| 18 | Ghostshroud (11925) | 81.0 |  |  |  | 81.0 | 83.3 | 78.6 | 58.6 | 63.5 | top |  |
| 19 | Cowl of Winter's Grace (278313) | 80.2 |  |  |  | 80.2 | 83.0 | 79.4 | 59.6 | 61.8 | top |  |
| 20 | Mask of the Unforgiven (13404) | 79.7 |  |  |  | 79.7 | 83.0 | 73.0 | 58.1 | 68.1 | top, current |  |
| 21 | Supreme Crown of the Champion (15439, suffix 990575) | 77.4 |  |  |  | 77.4 | 81.0 | 77.3 | 53.7 | 57.3 | top |  |
| 21 | Supreme Crown of the Monkey (15439, suffix 638) | 78.7 |  |  |  | 78.7 | 79.5 | 76.7 | 55.6 | 58.9 | top |  |
| 22 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 76.9 |  |  |  | 76.9 | 80.4 | 76.7 | 53.3 | 56.9 | top |  |
| 25 | Felhide Cap (18325) | 77.7 |  |  |  | 77.7 | 80.0 | 75.1 | 56.0 | 62.2 | top |  |
| 27 | Grovekeeper Cover (280977) | 74.7 |  |  | 0.0 | 74.7 | 78.4 | 75.4 | 55.4 | 57.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 31 | Defias Enforcer's Mask (287019) | 72.7 |  |  |  | 72.7 | 72.0 | 75.1 | 57.3 | 60.2 | top, guide: set not in the sim |  |
| 36 | Feralheart Headdress (226786) | 66.8 |  |  | 1.1 | 67.8 | 70.1 | 67.0 | 50.7 | 52.6 | set partner |  |
| 37 | Feralheart Cowl (226773) | 65.7 |  |  | 1.1 | 66.8 | 69.2 | 65.9 | 49.9 | 51.8 | set partner |  |
| 56 | Wildheart Cowl (16720) | 53.4 |  |  | 1.5 | 54.9 | 57.2 | 55.0 | 41.4 | 42.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mask (16698) | 38.6 |  |  | 0.4 | 39.0 | 40.8 | 39.1 | 28.9 | 30.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Crown (16693) | 36.0 |  |  | 0.4 | 36.4 | 38.0 | 36.6 | 27.0 | 28.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Crown (16686) | 32.4 |  |  | 0.4 | 32.8 | 34.3 | 32.9 | 24.3 | 25.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Cowl (20408) | 17.7 |  |  |  | 17.7 | 18.4 | 17.8 | 13.2 | 13.2 | unvalued: set not in the sim |  |
| 132 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 46.2 |  |  |  | 46.2 | 48.4 | 42.4 | 28.2 | 32.9 | top |  |
| 2 | Great Bear's Mark (278323) | 43.6 |  |  |  | 43.6 | 41.7 | 45.3 | 31.8 | 36.6 | top |  |
| 3 | Locket of Forbidden Love (279498) | 39.3 |  |  |  | 39.3 | 34.4 | 38.5 | 30.5 | 35.1 | top |  |
| 4 | Gorget of Remorse (278475) | 34.5 |  |  |  | 34.5 | 31.9 | 35.1 | 30.1 | 34.3 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 33.1 |  |  |  | 33.1 | 32.0 | 30.3 | 22.2 | 25.3 | top, current |  |
| 6 | Talisman of Evasion (13177) | 32.1 |  |  |  | 32.1 | 32.3 | 27.3 | 15.5 | 20.9 | top, guide |  |
| 7 | Hunter's Trophy (278980) | 32.0 |  |  |  | 32.0 | 32.2 | 26.0 | 24.4 | 31.2 | top | yes |
| 8 | Medallion of Grand Marshal Morris (13091) | 30.6 |  |  |  | 30.6 | 32.1 | 30.2 | 15.3 | 19.9 | top, guide |  |
| 9 | Horn of Ve'han (275736) | 28.9 |  |  |  | 28.9 | 30.6 | 25.1 | 19.7 | 26.1 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 29.9 |  |  |  | 29.9 | 29.2 | 27.5 | 14.8 | 19.9 | top, guide |  |
| 11 | Verek's Collar (11755) | 27.8 |  |  |  | 27.8 | 29.1 | 24.0 | 16.0 | 19.4 | top |  |
| 12 | Mark of Captivity (287024) | 26.2 |  |  |  | 26.2 | 27.5 | 25.8 | 16.1 | 18.8 | top |  |
| 13 | Artifact Seeker's Pendant (277202) | 27.1 |  |  |  | 27.1 | 27.3 | 25.8 | 19.4 | 21.1 | top |  |
| 14 | Sentinel's Medallion (19538) | 26.8 |  |  |  | 26.8 | 25.9 | 24.9 | 17.6 | 19.9 | top |  |
| 15 | Skywarden Pendant (278298) | 26.7 |  |  |  | 26.7 | 26.0 | 21.6 | 19.5 | 24.8 | top |  |
| 16 | Whisperchain Amulet (278453) | 23.2 |  |  |  | 23.2 | 26.1 | 22.0 | 18.6 | 22.8 | top |  |
| 17 | Onyxia Tooth Pendant (18404) | 25.9 |  |  |  | 25.9 | 25.5 | 20.9 | 19.8 | 24.8 | top |  |
| 18 | Prismatic Pendant of the Beast (12048, suffix 990309) | 22.7 |  |  |  | 22.7 | 22.8 | 21.7 | 16.0 | 17.5 | top |  |
| 18 | Prismatic Pendant of the Defender (12048, suffix 990423) | 23.6 |  |  |  | 23.6 | 24.8 | 23.5 | 14.5 | 16.7 | top |  |
| 19 | Eskhandar's Collar (18205) | 22.1 |  |  | 1.9 | 24.0 | 24.4 | 22.5 | 19.0 | 20.4 | top |  |
| 20 | Vermilion Necklace of the Defender (12027, suffix 990424) | 22.4 |  |  |  | 22.4 | 23.6 | 22.3 | 13.6 | 15.7 | top |  |
| 21 | Granite Necklace of the Defender (12036, suffix 990424) | 22.4 |  |  |  | 22.4 | 23.6 | 22.3 | 13.6 | 15.7 | top |  |
| 22 | Jungle Necklace of the Defender (12046, suffix 990424) | 22.4 |  |  |  | 22.4 | 23.6 | 22.3 | 13.6 | 15.7 | top |  |
| 26 | Abyssal War Beads (20695) | 20.7 |  |  |  | 20.7 | 21.7 | 20.5 | 15.8 | 16.5 | top |  |
| 27 | Riptide Pendant (278933) | 21.4 |  |  |  | 21.4 | 21.7 | 19.5 | 16.9 | 18.3 | top |  |
| 28 | Everstaring Abomination Eye (284097) | 20.3 |  |  |  | 20.3 | 21.5 | 17.6 | 16.6 | 20.0 | top |  |
| 29 | Stormpike Soldier's Pendant (19097) | 20.5 |  |  |  | 20.5 | 21.5 | 20.3 | 15.6 | 16.2 | top |  |
| 42 | Beads of Ogre Might (22150) | 15.6 |  |  |  | 15.6 | 16.7 | 12.5 | 13.8 | 17.2 | guide |  |
| 65 | Lei of Lilies (1315) | 12.3 |  |  |  | 12.3 | 12.9 | 12.4 | 9.0 | 9.4 | unvalued: unmodelled use |  |

## shoulder (34 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 107.2 |  |  | 12.9 | 120.2 | 123.8 | 118.5 | 85.8 | 92.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 108.5 |  |  |  | 108.5 | 111.9 | 106.7 | 71.4 | 78.8 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 92.5 |  |  | 12.9 | 105.5 | 108.9 | 104.3 | 76.0 | 81.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Highlander's Leather Shoulders (20059) | 91.6 |  |  | 3.8 | 95.4 | 97.3 | 93.4 | 69.7 | 72.5 | top, current |  |
| 5 | Highlander's Lizardhide Shoulders (20060) | 85.8 |  |  | 3.3 | 89.1 | 91.7 | 87.9 | 65.8 | 68.0 | top |  |
| 6 | Feralheart Pauldrons (226798) | 85.7 |  |  | 1.1 | 86.8 | 89.7 | 85.7 | 60.4 | 64.3 | top, guide |  |
| 7 | Grovekeeper Mantle (280993) | 84.3 |  |  | 1.9 | 86.2 | 88.8 | 84.9 | 63.9 | 67.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Theramore Pauldrons (271955) | 87.2 |  |  |  | 87.2 | 86.4 | 82.9 | 61.0 | 66.0 | top |  |
| 9 | Spaulders of Lost Paths (278421) | 83.5 |  |  |  | 83.5 | 85.1 | 78.9 | 60.9 | 67.4 | top |  |
| 10 | Twin Fang Mantle (278660) | 83.2 |  |  |  | 83.2 | 85.1 | 79.7 | 61.5 | 66.2 | top |  |
| 11 | Grovekeeper Mantle (273890) | 72.8 |  |  | 1.9 | 74.7 | 77.1 | 73.6 | 55.6 | 58.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Golden Mantle of the Dawn (19058) | 74.5 |  |  |  | 74.5 | 76.4 | 73.1 | 54.4 | 56.9 | top |  |
| 13 | Grovekeeper Shoulderpads (280999) | 63.9 |  |  | 4.5 | 68.4 | 72.0 | 68.4 | 50.5 | 52.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Wyrmtongue Shoulders (13358) | 71.5 |  |  |  | 71.5 | 71.4 | 68.9 | 49.7 | 53.3 | top |  |
| 15 | Shadowcraft Spaulders (16708) | 68.8 |  |  | 1.5 | 70.2 | 70.2 | 67.1 | 49.6 | 53.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Sunken Spaulders (278442) | 66.7 |  |  |  | 66.7 | 68.8 | 65.8 | 49.6 | 51.5 | top |  |
| 17 | Stormshroud Shoulders (15058) | 66.1 |  |  | 0.4 | 66.5 | 68.5 | 62.2 | 47.0 | 50.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 18 | Feralheart Epaulets (226790) | 66.3 |  |  | 1.1 | 67.3 | 68.4 | 65.4 | 49.4 | 52.1 | top |  |
| 19 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 66.3 |  |  |  | 66.3 | 67.7 | 65.3 | 47.2 | 49.0 | top, guide |  |
| 20 | Grovekeeper Pauldrons (280976) | 64.4 |  |  | 0.0 | 64.5 | 67.7 | 65.0 | 47.8 | 49.2 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 21 | Mantle of Malignant Ascension (279482) | 65.2 |  |  |  | 65.2 | 67.6 | 64.2 | 48.4 | 50.2 | top |  |
| 22 | Spaulders of the Unseen (13116) | 66.1 |  |  |  | 66.1 | 65.8 | 63.5 | 45.8 | 49.2 | top |  |
| 26 | Death's Clutch (14503) | 63.8 |  |  |  | 63.8 | 65.3 | 60.7 | 47.4 | 51.3 | top |  |
| 29 | Grovekeeper Shoulderpads (273886) | 56.0 |  |  | 4.5 | 60.5 | 63.7 | 60.4 | 44.6 | 46.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Truestrike Shoulders (12927) | 57.6 |  |  |  | 57.6 | 60.6 | 53.5 | 45.8 | 51.0 | top, guide |  |
| 37 | Feralheart Spaulders (226778) | 56.2 |  |  | 1.1 | 57.3 | 60.3 | 54.8 | 44.3 | 48.1 | set partner |  |
| 39 | Grovekeeper Pauldrons (273894) | 56.5 |  |  | 0.0 | 56.6 | 59.4 | 57.1 | 42.0 | 43.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Feralheart Mantle (226785) | 53.0 |  |  | 1.1 | 54.0 | 56.4 | 54.4 | 40.3 | 41.2 | set partner |  |
| 46 | Defias Enforcer's Shoulderpads (276741) | 53.8 |  |  |  | 53.8 | 55.9 | 53.2 | 40.8 | 42.0 | unvalued: set not in the sim |  |
| 56 | Wildheart Spaulders (16718) | 46.8 |  |  | 1.5 | 48.3 | 50.3 | 48.6 | 36.2 | 37.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 35.3 |  |  | 0.4 | 35.7 | 37.4 | 35.9 | 26.5 | 27.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Mantle (16689) | 25.5 |  |  | 0.4 | 25.9 | 27.0 | 26.0 | 19.2 | 20.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Mantle (16695) | 23.0 |  |  | 0.4 | 23.4 | 24.3 | 23.5 | 17.4 | 18.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 16.3 |  |  |  | 16.3 | 16.9 | 16.4 | 12.1 | 12.2 | unvalued: set not in the sim |  |

## back (24 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 61.2 |  |  |  | 61.2 | 57.7 | 64.5 | 44.9 | 51.5 | top |  |
| 2 | Regent's Veil (278550) | 55.2 |  |  |  | 55.2 | 58.1 | 52.3 | 39.9 | 45.5 | top | yes |
| 3 | Shifting Cloak (18511) | 50.9 |  |  |  | 50.9 | 50.6 | 45.3 | 32.5 | 36.8 | top |  |
| 4 | Omenfur Pelt (278962) | 49.3 |  |  |  | 49.3 | 49.3 | 43.5 | 36.0 | 42.6 | top, guide |  |
| 5 | Redoubt Cloak (18495) | 46.4 |  |  |  | 46.4 | 48.6 | 46.4 | 29.3 | 32.9 | top, guide |  |
| 6 | Cloak of the Unerring (278412) | 44.9 |  |  |  | 44.9 | 46.3 | 40.8 | 34.7 | 39.4 | top |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 42.8 |  |  |  | 42.8 | 43.8 | 41.9 | 30.8 | 32.3 | top, guide |  |
| 8 | Stalwart Cloak (272415) | 40.5 |  |  |  | 40.5 | 42.9 | 38.3 | 31.5 | 34.5 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 42.1 |  |  |  | 42.1 | 42.5 | 40.4 | 30.2 | 32.5 | top |  |
| 10 | Bloodmoon Cloak (12967) | 40.4 |  |  |  | 40.4 | 42.1 | 40.5 | 27.9 | 30.0 | top |  |
| 11 | Eskhandar's Pelt (18204) | 37.3 |  |  | 1.9 | 39.2 | 40.4 | 35.1 | 31.8 | 36.1 | top |  |
| 12 | Drape of the Black Thorn (278215) | 39.3 |  |  |  | 39.3 | 40.4 | 37.8 | 30.0 | 31.6 | top |  |
| 13 | The Emperor's New Cape (11930) | 39.4 |  |  |  | 39.4 | 40.1 | 38.6 | 28.0 | 29.7 | top |  |
| 14 | Predator's Shroud (287044) | 39.2 |  |  |  | 39.2 | 39.7 | 38.1 | 28.0 | 29.8 | top |  |
| 15 | Fel Cape (279269) | 38.6 |  |  |  | 38.6 | 39.5 | 37.6 | 28.8 | 30.1 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 39.1 |  |  |  | 39.1 | 38.6 | 37.2 | 26.7 | 29.2 | top |  |
| 17 | Cloak of Warding (18413) | 36.3 |  |  |  | 36.3 | 38.6 | 36.8 | 22.9 | 24.3 | top, guide |  |
| 18 | Phantom Commander Cloak (278259) | 38.0 |  |  |  | 38.0 | 36.4 | 34.8 | 25.0 | 28.3 | top |  |
| 19 | Cloak of the Honor Guard (20073) | 36.2 |  |  |  | 36.2 | 37.3 | 35.2 | 27.0 | 28.4 | top |  |
| 20 | Chromatic Cloak (18509) | 33.4 |  |  |  | 33.4 | 37.0 | 32.2 | 26.5 | 31.1 | top |  |
| 21 | Pale Moon Cloak (18734) | 32.8 |  |  |  | 32.8 | 36.9 | 31.8 | 26.7 | 31.0 | top |  |
| 22 | Cloak of Wild Majesty (280205) | 36.2 |  |  |  | 36.2 | 33.9 | 35.9 | 26.6 | 27.0 | top |  |
| 31 | Astral Veil (278539) | 31.9 |  |  |  | 31.9 | 33.9 | 28.9 | 25.2 | 29.2 | top |  |
| 42 | Howler's Furs (272414) | 30.2 |  |  |  | 30.2 | 31.9 | 27.1 | 24.7 | 28.2 | current |  |

## chest (35 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 131.2 |  |  | 12.9 | 144.2 | 148.7 | 142.3 | 103.6 | 110.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Dreambound Husk (278429) | 133.1 |  |  |  | 133.1 | 137.5 | 130.3 | 89.9 | 98.4 | top |  |
| 3 | Feralheart Armor (226804) | 123.6 |  |  | 1.1 | 124.7 | 129.1 | 123.4 | 88.1 | 92.7 | top, guide |  |
| 4 | Tunic of the Restless (278449) | 121.2 |  |  |  | 121.2 | 125.0 | 114.1 | 88.9 | 100.7 | top |  |
| 5 | Grovekeeper Leathers (280994) | 115.5 |  |  | 1.9 | 117.4 | 119.8 | 114.6 | 85.5 | 90.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Breastplate of Bloodthirst (12757) | 114.4 |  |  |  | 114.4 | 115.7 | 107.7 | 83.1 | 91.2 | top |  |
| 7 | Scarletfang Vest (278935) | 113.9 |  |  |  | 113.9 | 109.5 | 106.2 | 85.0 | 98.3 | top |  |
| 8 | Vest of the Lightless Sky (278509) | 108.4 |  |  |  | 108.4 | 109.8 | 101.0 | 80.9 | 88.7 | top |  |
| 9 | Spiderchitin Wrap (280016) | 83.2 |  | 18.7 |  | 101.9 | 105.7 | 102.0 | 81.5 | 82.8 | top |  |
| 10 | Songbird Blouse (13378) | 101.7 |  |  |  | 101.7 | 105.0 | 100.2 | 69.7 | 75.3 | top, guide |  |
| 11 | Grovekeeper Vest (281000) | 94.0 |  |  | 4.5 | 98.5 | 103.5 | 95.5 | 76.2 | 81.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 96.1 |  |  | 1.1 | 97.2 | 98.5 | 93.9 | 71.2 | 75.3 | top |  |
| 13 | Dawn Armor (252483) | 97.5 |  |  |  | 97.5 | 95.8 | 88.9 | 68.7 | 77.7 | top, current |  |
| 14 | Shadowcraft Tunic (16721) | 93.9 |  |  | 1.5 | 95.3 | 96.0 | 90.2 | 68.6 | 75.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Grovekeeper Chestguard (280974) | 89.5 |  |  | 0.0 | 89.5 | 93.9 | 90.3 | 66.4 | 68.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 16 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 88.2 |  |  |  | 88.2 | 92.2 | 88.1 | 61.7 | 65.4 | top |  |
| 16 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 87.9 |  |  |  | 87.9 | 89.1 | 86.0 | 62.5 | 65.9 | top |  |
| 17 | Supreme Breastplate of the Champion (15442, suffix 990595) | 88.2 |  |  |  | 88.2 | 92.2 | 88.1 | 61.7 | 65.4 | top |  |
| 17 | Supreme Breastplate of the Monkey (15442, suffix 638) | 87.9 |  |  |  | 87.9 | 89.1 | 86.0 | 62.5 | 65.9 | top |  |
| 18 | Hyena Hide Jerkin (18478) | 89.0 |  |  |  | 89.0 | 90.8 | 87.2 | 58.7 | 64.4 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 86.1 |  |  |  | 86.1 | 90.1 | 86.1 | 60.1 | 63.8 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 87.4 |  |  |  | 87.4 | 88.5 | 85.5 | 62.1 | 65.4 | top |  |
| 20 | Nightshade Tunic of the Champion (10220, suffix 990575) | 85.3 |  |  |  | 85.3 | 89.2 | 85.2 | 59.5 | 63.2 | top |  |
| 21 | Ghansurok Hide Tunic (275708) | 88.0 |  |  |  | 88.0 | 88.7 | 85.3 | 61.6 | 66.3 | top |  |
| 24 | Feralheart Embrace (226783) | 82.4 |  |  | 1.1 | 83.4 | 87.7 | 84.5 | 61.9 | 62.2 | top |  |
| 27 | Timbermaw Tunic (252484) | 82.9 |  |  |  | 82.9 | 83.3 | 78.4 | 60.9 | 65.0 | top, guide |  |
| 29 | Defias Enforcer's Chest (287020) | 82.0 |  |  |  | 82.0 | 82.5 | 79.0 | 58.4 | 62.1 | unvalued: set not in the sim |  |
| 34 | Cadaverous Armor (14637) | 72.9 |  |  | 3.8 | 76.7 | 80.0 | 74.5 | 58.2 | 60.0 | set partner |  |
| 40 | Feralheart Vest (226776) | 72.4 |  |  | 1.1 | 73.4 | 77.3 | 73.2 | 52.9 | 54.7 | set partner |  |
| 51 | Wildheart Vest (16706) | 65.4 |  |  | 1.5 | 66.9 | 69.7 | 67.4 | 50.0 | 51.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Stormshroud Armor (15056) | 66.7 |  |  | 0.4 | 67.0 | 68.2 | 61.5 | 47.6 | 51.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 104 | Dreadmist Robe (16700) | 49.2 |  |  | 0.4 | 49.6 | 51.9 | 49.6 | 36.0 | 37.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 41.1 |  |  | 0.4 | 41.5 | 43.3 | 41.7 | 30.8 | 31.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 36.2 |  |  | 0.4 | 36.6 | 38.3 | 36.8 | 27.2 | 28.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 21.6 |  |  |  | 21.6 | 22.5 | 21.8 | 16.1 | 16.2 | unvalued: set not in the sim |  |

## wrist (30 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 70.8 |  |  |  | 70.8 | 70.5 | 72.7 | 51.0 | 56.1 | top |  |
| 2 | Nightwarden Bindings (278977) | 63.5 |  |  |  | 63.5 | 64.0 | 57.0 | 46.7 | 54.1 | top | yes |
| 3 | Stillwind's Bindings (278502) | 59.5 |  |  |  | 59.5 | 60.3 | 55.1 | 43.5 | 49.0 | top |  |
| 4 | Feralheart Wristguards (226796) | 55.2 |  |  | 1.1 | 56.2 | 58.1 | 55.5 | 39.5 | 42.2 | top, guide |  |
| 5 | Magistrate's Cuffs (18726) | 54.2 |  |  |  | 54.2 | 56.7 | 54.3 | 35.1 | 38.8 | top |  |
| 6 | Forest Stalker's Bracers (19587) | 55.0 |  |  |  | 55.0 | 54.8 | 52.3 | 38.6 | 41.7 | top |  |
| 7 | Bands of the Abyss (278435) | 53.3 |  |  |  | 53.3 | 53.3 | 51.1 | 37.5 | 40.3 | top |  |
| 8 | Malefic Bracers (18700) | 50.0 |  |  |  | 50.0 | 51.4 | 49.5 | 34.7 | 37.0 | top, guide |  |
| 9 | Yeti Hide Bracers (19113) | 48.2 |  |  |  | 48.2 | 49.3 | 47.2 | 35.0 | 36.7 | top |  |
| 10 | Blackmist Armguards (12966) | 44.6 |  |  |  | 44.6 | 48.7 | 41.9 | 36.0 | 41.5 | top, current |  |
| 11 | Forest Stalker's Bracers (19589) | 48.3 |  |  |  | 48.3 | 48.0 | 45.9 | 33.8 | 36.6 | top |  |
| 12 | Wristguards of Renown (22204) | 44.9 |  |  |  | 44.9 | 45.5 | 43.5 | 32.3 | 34.3 | top |  |
| 13 | Bracers of the Eclipse (18375) | 44.8 |  |  |  | 44.8 | 45.4 | 43.3 | 32.4 | 34.3 | top |  |
| 14 | Feralheart Bands (226788) | 43.4 |  |  | 1.1 | 44.5 | 45.3 | 43.3 | 32.6 | 34.5 | top |  |
| 15 | Shadowcraft Bracers (16710) | 43.0 |  |  | 1.5 | 44.5 | 44.2 | 42.7 | 31.2 | 33.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Darkwater Bracers of the Monkey (10800, suffix 610) | 41.0 |  |  |  | 41.0 | 43.3 | 40.1 | 30.1 | 33.7 | top |  |
| 17 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 40.6 |  |  |  | 40.6 | 42.5 | 40.6 | 28.3 | 30.1 | top |  |
| 17 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 41.0 |  |  |  | 41.0 | 41.4 | 39.9 | 29.0 | 30.7 | top |  |
| 18 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 42.0 |  |  |  | 42.0 | 42.3 | 40.8 | 29.6 | 31.3 | top |  |
| 19 | Mighty Armsplints of the Champion (10147, suffix 990421) | 40.3 |  |  |  | 40.3 | 42.2 | 40.3 | 28.1 | 29.9 | top |  |
| 20 | Supreme Bracers of the Champion (15436, suffix 990421) | 40.3 |  |  |  | 40.3 | 42.2 | 40.3 | 28.1 | 29.9 | top |  |
| 21 | Arena Bracers (18710) | 40.9 |  |  |  | 40.9 | 41.9 | 40.4 | 29.5 | 30.8 | top |  |
| 23 | Tattered Explorer's Cuffs (287039) | 38.7 |  |  |  | 38.7 | 40.6 | 38.7 | 29.2 | 29.8 | top |  |
| 24 | Dreamsap Wristguards (278542) | 38.3 |  |  |  | 38.3 | 40.4 | 35.7 | 29.9 | 33.5 | top |  |
| 40 | Feralheart Wraps (226775) | 32.1 |  |  | 1.1 | 33.1 | 34.6 | 33.4 | 24.8 | 25.4 | set partner |  |
| 42 | Feralheart Bindings (226782) | 32.1 |  |  | 1.1 | 33.1 | 34.6 | 33.3 | 24.8 | 25.4 | set partner |  |
| 73 | Wildheart Bracers (16714) | 21.2 |  |  | 1.5 | 22.7 | 23.6 | 22.6 | 17.5 | 18.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Bracers (16703) | 22.2 |  |  | 0.4 | 22.6 | 23.6 | 22.7 | 16.8 | 17.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Bracers (16697) | 18.5 |  |  | 0.4 | 18.9 | 19.7 | 19.0 | 14.1 | 14.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Bindings (16683) | 17.0 |  |  | 0.4 | 17.4 | 18.2 | 17.3 | 12.4 | 13.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 98.1 |  |  | 12.9 | 111.0 | 111.4 | 113.1 | 82.9 | 90.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Talons of the Iron Raven (279503) | 103.6 |  |  |  | 103.6 | 98.9 | 106.3 | 76.6 | 85.5 | top |  |
| 3 | Grovekeeper Gauntlets (273897) | 82.9 |  |  | 12.9 | 95.9 | 96.3 | 97.6 | 72.5 | 78.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Gloves of Bitter Service (278464) | 95.4 |  |  |  | 95.4 | 96.9 | 93.4 | 68.3 | 78.4 | top |  |
| 5 | Feralheart Grips (226802) | 84.7 |  |  | 1.1 | 85.7 | 88.6 | 81.0 | 55.6 | 62.2 | top, guide |  |
| 6 | Theramore Gloves (271948) | 81.7 |  |  |  | 81.7 | 81.6 | 78.1 | 57.3 | 61.7 | top, current |  |
| 7 | Gloves of Stolen Divinity (280209) | 81.7 |  |  |  | 81.7 | 81.4 | 77.4 | 58.3 | 62.8 | top |  |
| 8 | Godhunter Grips (278390) | 80.1 |  |  |  | 80.1 | 81.2 | 75.9 | 58.4 | 63.4 | top |  |
| 9 | Grovekeeper Mitts (280997) | 77.2 |  |  | 1.9 | 79.1 | 80.5 | 76.9 | 57.6 | 61.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Quickdraw Gloves (18377) | 73.3 |  |  |  | 73.3 | 75.4 | 70.2 | 47.1 | 52.9 | top |  |
| 11 | Plaguebat Fur Gloves (18744) | 69.6 |  |  |  | 69.6 | 73.4 | 68.1 | 48.2 | 55.2 | top |  |
| 12 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 69.6 |  |  |  | 69.6 | 71.0 | 68.5 | 49.4 | 51.3 | top, guide |  |
| 13 | Grovekeeper Mitts (273889) | 67.7 |  |  | 1.9 | 69.6 | 70.9 | 67.8 | 50.7 | 54.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Theramore Gloves (271949) | 69.7 |  |  |  | 69.7 | 69.6 | 66.6 | 48.9 | 52.7 | top |  |
| 15 | Vaelorian's Clutches (278264) | 68.4 |  |  |  | 68.4 | 68.9 | 66.1 | 48.7 | 51.7 | top |  |
| 16 | Songwood Grasps (278941) | 67.1 |  |  |  | 67.1 | 66.7 | 61.6 | 52.5 | 58.7 | top |  |
| 17 | Rothide Handguards (278430) | 61.6 |  |  |  | 61.6 | 67.0 | 62.0 | 47.0 | 51.0 | top |  |
| 18 | Grovekeeper Grips (281003) | 58.5 |  |  | 4.5 | 63.1 | 66.2 | 63.5 | 47.8 | 49.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Grovekeeper Handguards (280965) | 63.3 |  |  | 0.0 | 63.3 | 65.6 | 62.5 | 47.1 | 49.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Hivethrasher's Claws (275613) | 60.7 |  |  |  | 60.7 | 62.7 | 60.4 | 44.1 | 46.1 | top |  |
| 22 | Timbermaw Brawlers (19049) | 59.8 |  |  |  | 59.8 | 60.5 | 57.4 | 43.4 | 46.1 | top |  |
| 25 | Shadowcraft Gloves (16712) | 57.5 |  |  | 1.5 | 58.9 | 59.5 | 57.1 | 42.5 | 45.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Feralheart Fists (226793) | 57.1 |  |  | 1.1 | 58.2 | 59.0 | 56.5 | 42.3 | 44.8 | set partner |  |
| 28 | Grovekeeper Grips (273885) | 51.5 |  |  | 4.5 | 56.0 | 58.8 | 56.4 | 42.6 | 43.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 30 | Grovekeeper Handguards (273893) | 56.2 |  |  | 0.0 | 56.2 | 58.2 | 55.4 | 41.9 | 43.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 38 | Cadaverous Gloves (14640) | 48.3 |  |  | 3.8 | 52.1 | 54.5 | 51.9 | 40.8 | 41.4 | set partner |  |
| 54 | Feralheart Hands (226777) | 44.0 |  |  | 1.1 | 45.1 | 47.3 | 45.3 | 33.6 | 34.5 | set partner |  |
| 56 | Feralheart Gauntlets (226784) | 42.7 |  |  | 1.1 | 43.7 | 45.7 | 44.0 | 32.7 | 33.4 | set partner |  |
| 68 | Stormshroud Gloves (21278) | 39.8 |  |  | 0.4 | 40.2 | 41.3 | 36.4 | 31.7 | 35.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Dreadmist Wraps (16705) | 34.9 |  |  | 0.4 | 35.3 | 37.1 | 32.7 | 27.8 | 31.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Wildheart Gloves (16717) | 29.5 |  |  | 1.5 | 31.0 | 32.3 | 31.2 | 23.4 | 23.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Gloves (16684) | 24.5 |  |  | 0.4 | 24.9 | 26.1 | 25.0 | 18.5 | 19.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 24.5 |  |  | 0.4 | 24.9 | 26.0 | 25.0 | 18.5 | 19.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 106.7 |  |  |  | 106.7 | 107.9 | 102.8 | 66.9 | 76.4 | top | yes |
| 2 | Lover's Guile (278965) | 81.2 |  |  |  | 81.2 | 82.2 | 75.0 | 59.7 | 67.0 | top |  |
| 3 | Feralheart Waistguard (226797) | 77.5 |  |  | 1.1 | 78.5 | 80.9 | 77.0 | 52.7 | 57.9 | top, guide |  |
| 4 | Veilpiercer Girdle (280070) | 70.7 |  |  |  | 70.7 | 72.7 | 69.6 | 44.6 | 50.2 | top |  |
| 5 | Dinosaur Hide Belt (287040) | 68.5 |  |  |  | 68.5 | 70.2 | 67.7 | 48.9 | 50.6 | top, guide |  |
| 6 | Shifter's Belt (272396) | 69.3 |  |  |  | 69.3 | 69.1 | 65.9 | 48.7 | 52.6 | top, current |  |
| 7 | Nagmara's Whipping Belt (11866) | 63.9 |  |  |  | 63.9 | 66.9 | 63.5 | 41.2 | 45.9 | top |  |
| 8 | Winterhide Cinch (278616) | 65.4 |  |  |  | 65.4 | 63.9 | 66.2 | 51.8 | 55.3 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 63.2 |  |  |  | 63.2 | 65.2 | 58.6 | 40.0 | 45.5 | top |  |
| 10 | Mugger's Belt (18505) | 50.8 |  | 12.8 |  | 63.5 | 65.0 | 62.7 | 50.6 | 52.0 | top |  |
| 11 | Moonsplitter Cord (278308) | 63.6 |  |  |  | 63.6 | 62.4 | 56.5 | 45.4 | 52.8 | top |  |
| 12 | Frostbite Girdle (14502) | 61.1 |  |  |  | 61.1 | 61.7 | 59.4 | 43.3 | 46.0 | top |  |
| 13 | Hivethrasher's Girdle (275614) | 58.9 |  |  |  | 58.9 | 60.7 | 58.5 | 42.7 | 44.6 | top, guide |  |
| 14 | Elderwild Waistcord (279252) | 57.0 |  |  |  | 57.0 | 59.7 | 57.5 | 42.2 | 43.1 | top |  |
| 15 | Feralheart Girdle (226789) | 57.3 |  |  | 1.1 | 58.3 | 59.7 | 55.0 | 43.7 | 48.0 | top, guide |  |
| 16 | Belt of the Trickster (22325) | 59.5 |  |  |  | 59.5 | 59.0 | 56.9 | 40.9 | 44.3 | top |  |
| 17 | Serpentine Sash (13118) | 58.7 |  |  |  | 58.7 | 59.4 | 56.9 | 42.0 | 44.6 | top |  |
| 18 | Stormpike Leather Girdle (19093) | 57.4 |  |  |  | 57.4 | 58.6 | 56.1 | 41.7 | 43.9 | top |  |
| 19 | Girdle of Beastial Fury (11686) | 55.8 |  |  |  | 55.8 | 58.5 | 55.0 | 38.2 | 41.7 | top |  |
| 20 | Cadaverous Belt (14636) | 52.0 |  |  | 3.8 | 55.8 | 58.2 | 53.8 | 42.1 | 43.8 | top |  |
| 21 | Wildkeeper's Cord (278204) | 53.8 |  |  |  | 53.8 | 56.8 | 49.8 | 42.2 | 47.5 | top |  |
| 22 | Adventurer's Belt of the Champion (10259, suffix 990374) | 54.1 |  |  |  | 54.1 | 56.6 | 54.0 | 37.7 | 40.1 | top |  |
| 23 | Might of the Timbermaw (19044) | 55.8 |  |  |  | 55.8 | 56.4 | 53.5 | 40.5 | 43.2 | top |  |
| 25 | Shadowcraft Belt (16713) | 54.1 |  |  | 1.5 | 55.5 | 56.0 | 53.7 | 40.0 | 42.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Highlander's Leather Girdle (20045) | 49.7 |  |  | 3.8 | 53.5 | 55.2 | 52.2 | 41.7 | 42.7 | top |  |
| 31 | Cloudrunner Girdle (13252) | 52.5 |  |  |  | 52.5 | 53.3 | 50.8 | 37.4 | 39.0 | guide |  |
| 37 | Highlander's Lizardhide Girdle (20046) | 45.9 |  |  | 3.3 | 49.2 | 50.5 | 48.4 | 37.4 | 38.6 | set partner |  |
| 46 | Feralheart Sash (226772) | 46.0 |  |  | 1.1 | 47.0 | 48.3 | 46.0 | 35.3 | 36.8 | set partner |  |
| 47 | Feralheart Cord (226780) | 43.4 |  |  | 1.1 | 44.5 | 46.5 | 44.8 | 33.2 | 34.0 | set partner |  |
| 60 | Wildheart Belt (16716) | 37.2 |  |  | 1.5 | 38.7 | 40.3 | 39.0 | 29.1 | 29.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Belt (16702) | 25.2 |  |  | 0.4 | 25.6 | 26.9 | 25.6 | 18.7 | 19.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 20.3 |  |  | 0.4 | 20.7 | 21.7 | 20.6 | 15.1 | 15.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Belt (16696) | 17.9 |  |  | 0.4 | 18.3 | 19.1 | 18.4 | 13.6 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (36 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 125.8 |  |  | 12.9 | 138.7 | 142.3 | 136.0 | 99.0 | 106.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 131.8 |  |  |  | 131.8 | 131.9 | 131.8 | 92.0 | 101.5 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 107.7 |  |  | 12.9 | 120.6 | 123.8 | 118.3 | 86.6 | 93.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Leggings of Forgotten Duty (278248) | 119.6 |  |  |  | 119.6 | 123.2 | 119.9 | 81.1 | 89.6 | top |  |
| 5 | Dusksong Dungarees (278294) | 122.7 |  |  |  | 122.7 | 122.8 | 121.0 | 92.2 | 103.8 | top |  |
| 6 | Feralheart Legguards (226799) | 115.3 |  |  | 1.1 | 116.4 | 120.4 | 114.9 | 79.5 | 86.2 | top, guide |  |
| 7 | Nightsaber Leggings (279488) | 118.6 |  |  |  | 118.6 | 120.1 | 112.8 | 85.4 | 93.3 | top | yes |
| 8 | Sentinel's Leather Pants (22749) | 118.2 |  |  |  | 118.2 | 118.9 | 114.1 | 83.6 | 88.9 | top, current |  |
| 9 | Grovekeeper Kilt (280995) | 102.4 |  |  | 1.9 | 104.3 | 107.0 | 102.1 | 76.7 | 81.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Warstrife Leggings (11821) | 102.6 |  |  |  | 102.6 | 106.2 | 98.2 | 67.7 | 74.5 | top, guide |  |
| 11 | Leggings of the White Summit (278319) | 100.5 |  |  |  | 100.5 | 104.6 | 95.5 | 78.0 | 84.2 | top |  |
| 12 | Sentinel's Lizardhide Pants (22750) | 97.7 |  |  |  | 97.7 | 101.1 | 96.3 | 71.9 | 74.6 | top |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 93.8 |  |  |  | 93.8 | 95.8 | 91.9 | 61.4 | 67.8 | top |  |
| 14 | Grovekeeper Kilt (273888) | 90.0 |  |  | 1.9 | 91.9 | 94.3 | 90.0 | 67.6 | 71.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Grovekeeper Trousers (281001) | 82.1 |  |  | 4.5 | 86.6 | 90.8 | 87.2 | 65.3 | 67.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Unbridled Leggings (18298) | 83.8 |  |  |  | 83.8 | 87.7 | 83.5 | 56.2 | 61.1 | top |  |
| 17 | Cured Staghide Leggings (276339) | 85.4 |  |  |  | 85.4 | 87.3 | 83.6 | 54.7 | 61.2 | top |  |
| 18 | Plaguehound Leggings (18736) | 87.0 |  |  |  | 87.0 | 86.8 | 80.6 | 61.8 | 69.2 | top |  |
| 19 | Crypt Stalker Leggings (13531) | 77.8 |  |  |  | 77.8 | 86.4 | 78.2 | 55.9 | 65.1 | top |  |
| 20 | Grovekeeper Legguards (280971) | 81.9 |  |  | 0.0 | 82.0 | 86.0 | 82.7 | 60.8 | 62.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 21 | Elderwild Pants (279254) | 81.8 |  |  |  | 81.8 | 85.6 | 82.5 | 60.6 | 61.7 | top |  |
| 22 | Cabochon-Stitched Leggings (278663) | 82.7 |  |  |  | 82.7 | 85.6 | 81.8 | 61.7 | 64.1 | top |  |
| 23 | Shadowcraft Pants (16709) | 83.4 |  |  | 1.5 | 84.9 | 85.0 | 82.0 | 59.7 | 63.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cadaverous Leggings (14638) | 75.6 |  |  | 3.8 | 79.4 | 82.9 | 77.4 | 60.0 | 62.0 | top |  |
| 29 | Feralheart Trousers (226791) | 79.4 |  |  | 1.1 | 80.4 | 82.5 | 79.0 | 59.4 | 62.0 | set partner |  |
| 33 | Warbear Woolies (15065) | 78.8 |  |  |  | 78.8 | 79.9 | 75.8 | 57.4 | 60.9 | guide |  |
| 34 | Grovekeeper Trousers (273884) | 71.0 |  |  | 4.5 | 75.5 | 79.2 | 76.0 | 57.1 | 58.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Legguards (273892) | 70.9 |  |  | 0.0 | 70.9 | 74.4 | 71.5 | 52.6 | 54.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Feralheart Pants (226787) | 63.4 |  |  | 1.1 | 64.5 | 67.3 | 65.0 | 48.1 | 49.1 | set partner |  |
| 49 | Wildheart Kilt (16719) | 62.3 |  |  | 1.5 | 63.8 | 66.7 | 63.8 | 48.4 | 49.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Kilt (226779) | 61.2 |  |  | 1.1 | 62.2 | 65.2 | 62.6 | 46.3 | 47.4 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 62.5 |  |  |  | 62.5 | 62.4 | 57.2 | 45.0 | 50.8 | unvalued: set not in the sim |  |
| 64 | Stormshroud Pants (15057) | 59.6 |  |  | 0.4 | 60.0 | 60.9 | 54.4 | 42.4 | 45.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 116 | Magister's Leggings (16687) | 40.0 |  |  | 0.4 | 40.4 | 42.5 | 38.1 | 31.4 | 34.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dreadmist Leggings (16699) | 39.9 |  |  | 0.4 | 40.3 | 42.2 | 40.5 | 29.9 | 30.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Skirt (16694) | 36.2 |  |  | 0.4 | 36.6 | 38.2 | 36.8 | 27.1 | 28.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 92.0 |  |  | 12.9 | 104.9 | 109.7 | 102.3 | 77.5 | 84.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 99.0 |  |  |  | 99.0 | 103.9 | 95.3 | 70.3 | 78.7 | top |  |
| 3 | Grovekeeper Treads (273899) | 80.3 |  |  | 12.9 | 93.3 | 97.4 | 91.0 | 69.4 | 75.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Drudge Boots (21532) | 89.5 |  |  |  | 89.5 | 91.8 | 87.5 | 64.7 | 68.9 | top, current |  |
| 5 | Stillwater Striders (278930) | 89.2 |  |  |  | 89.2 | 88.7 | 85.0 | 62.6 | 67.5 | top |  |
| 6 | Foreststalker Treads (278480) | 88.1 |  |  |  | 88.1 | 88.2 | 84.5 | 62.4 | 66.8 | top |  |
| 7 | Feralheart Treads (226803) | 83.8 |  |  | 1.1 | 84.9 | 87.7 | 83.9 | 60.7 | 64.1 | top, guide |  |
| 8 | Grovekeeper Sandals (280996) | 84.2 |  |  | 1.9 | 86.1 | 87.1 | 83.3 | 62.0 | 66.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Boots of Hidden Tracks (278503) | 86.6 |  |  |  | 86.6 | 86.2 | 83.1 | 59.9 | 64.5 | top |  |
| 10 | Ash Covered Boots (18716) | 79.3 |  |  |  | 79.3 | 80.9 | 74.5 | 52.1 | 57.4 | top, guide |  |
| 11 | Highlander's Leather Boots (20052) | 71.6 |  |  | 3.8 | 75.3 | 77.1 | 74.2 | 55.4 | 57.5 | top |  |
| 12 | Grovekeeper Sandals (273891) | 73.5 |  |  | 1.9 | 75.4 | 76.3 | 73.1 | 54.4 | 58.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Boots of Ferocity (22472) | 73.9 |  |  |  | 73.9 | 76.0 | 72.4 | 49.8 | 54.4 | top, guide |  |
| 14 | Summitrider Footpads (278274) | 70.9 |  |  |  | 70.9 | 74.7 | 66.0 | 55.5 | 62.3 | top |  |
| 15 | Grovekeeper Stompers (281002) | 65.2 |  |  | 4.5 | 69.7 | 73.3 | 67.4 | 54.4 | 58.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Highlander's Lizardhide Boots (20053) | 67.7 |  |  | 3.3 | 71.0 | 73.1 | 70.4 | 52.7 | 54.4 | top |  |
| 17 | Ravasaur Hide Footpads (279905) | 68.5 |  |  |  | 68.5 | 71.6 | 68.2 | 46.1 | 50.2 | top |  |
| 18 | Dawn Treaders (19052) | 69.8 |  |  |  | 69.8 | 71.0 | 68.1 | 50.2 | 53.0 | top |  |
| 19 | Cadaverous Walkers (14641) | 63.4 |  |  | 3.8 | 67.2 | 70.2 | 67.5 | 51.4 | 52.1 | top, guide |  |
| 20 | Rootbinder's Boots (278456) | 66.3 |  |  |  | 66.3 | 69.3 | 66.8 | 49.1 | 50.2 | top |  |
| 22 | Feralheart Walkers (226794) | 65.2 |  |  | 1.1 | 66.2 | 67.6 | 64.7 | 48.5 | 51.0 | set partner |  |
| 24 | Mongoose Boots (18506) | 66.9 |  |  |  | 66.9 | 66.6 | 64.2 | 46.3 | 49.8 | top |  |
| 25 | Shadowcraft Boots (16711) | 64.9 |  |  | 1.5 | 66.3 | 66.3 | 63.1 | 47.0 | 51.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Grovekeeper Stompers (273887) | 57.4 |  |  | 4.5 | 61.9 | 65.1 | 59.8 | 48.5 | 52.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Grovewalker Treads (278211) | 64.3 |  |  |  | 64.3 | 64.5 | 58.7 | 46.9 | 52.9 | top |  |
| 29 | Grovekeeper Boots (280967) | 60.8 |  |  | 0.0 | 60.9 | 63.9 | 61.4 | 45.1 | 46.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 51 | Grovekeeper Boots (273895) | 53.5 |  |  | 0.0 | 53.5 | 56.2 | 54.0 | 39.7 | 41.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 52.3 |  |  |  | 52.3 | 54.7 | 52.2 | 39.5 | 40.4 | unvalued: set not in the sim |  |
| 60 | Feralheart Galoshes (226774) | 49.4 |  |  | 1.1 | 50.5 | 52.9 | 50.7 | 37.6 | 38.5 | set partner |  |
| 61 | Feralheart Sandals (226781) | 49.2 |  |  | 1.1 | 50.3 | 52.5 | 50.6 | 37.5 | 38.3 | set partner |  |
| 71 | Wildheart Boots (16715) | 44.6 |  |  | 1.5 | 46.1 | 48.0 | 46.4 | 34.6 | 35.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 37.2 |  |  | 0.4 | 37.6 | 39.5 | 37.9 | 27.9 | 28.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Sandals (16691) | 27.4 |  |  | 0.4 | 27.8 | 29.0 | 28.0 | 20.7 | 21.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Magister's Boots (16682) | 25.0 |  |  | 0.4 | 25.4 | 26.6 | 25.5 | 18.9 | 19.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 25.0 |  |  |  | 25.0 | 26.2 | 25.2 | 18.5 | 18.9 | unvalued: set not in the sim |  |

## finger (29 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 49.6 |  |  |  | 49.6 | 48.0 | 51.8 | 33.5 | 39.4 | top, guide |  |
| 2 | Nordrassil's Ward (279518) | 47.7 |  |  |  | 47.7 | 50.4 | 47.5 | 29.7 | 33.6 | top | yes |
| 3 | Watcher's Signet of Vigilance (275980) | 47.2 |  |  |  | 47.2 | 45.4 | 49.3 | 31.6 | 37.5 | top |  |
| 4 | Tracker's Signet of Vigilance (275975) | 42.5 |  |  |  | 42.5 | 40.6 | 44.7 | 28.9 | 34.3 | top |  |
| 5 | The Uncertain Circle (278945) | 43.1 |  |  |  | 43.1 | 38.6 | 42.6 | 31.2 | 36.0 | top |  |
| 6 | Ring of Root and Star (278506) | 39.9 |  |  |  | 39.9 | 37.4 | 42.2 | 29.8 | 34.2 | top |  |
| 7 | Initiate's Signet of Vigilance (275971) | 35.4 |  |  |  | 35.4 | 33.1 | 37.6 | 24.4 | 29.2 | top |  |
| 8 | Ring of Awareness (272409) | 34.0 |  |  |  | 34.0 | 35.7 | 33.4 | 19.0 | 23.4 | top, guide |  |
| 9 | Basaltus' Seal (278269) | 33.8 |  |  |  | 33.8 | 35.5 | 33.3 | 21.1 | 24.4 | top |  |
| 10 | Gloomrunner's Ring (278426) | 35.0 |  |  |  | 35.0 | 35.2 | 29.2 | 26.3 | 33.0 | top |  |
| 11 | Band of the Steadfast Hero (22331) | 31.8 |  |  |  | 31.8 | 33.4 | 31.4 | 18.8 | 22.4 | top, guide |  |
| 12 | Band of the Better Half (284716) | 28.7 |  |  |  | 28.7 | 25.3 | 30.9 | 25.3 | 28.1 | top |  |
| 13 | Myrmidon's Signet (2246) | 30.3 |  |  |  | 30.3 | 30.9 | 29.1 | 22.0 | 23.7 | top |  |
| 14 | Purified Loop (278927) | 29.2 |  |  |  | 29.2 | 30.6 | 29.0 | 17.1 | 20.4 | top |  |
| 15 | Ezra's Seal of Authenticity (276396) | 29.1 |  |  |  | 29.1 | 30.5 | 27.0 | 18.5 | 21.2 | top |  |
| 16 | Drakeclaw Band of the Monkey (10795, suffix 610) | 29.8 |  |  |  | 29.8 | 29.9 | 28.5 | 17.8 | 21.1 | top |  |
| 17 | Ring of Demonic Potency (18315) | 27.6 |  |  |  | 27.6 | 29.0 | 27.4 | 15.3 | 18.7 | top, guide |  |
| 18 | Band of Flesh (13373) | 27.1 |  |  |  | 27.1 | 28.1 | 26.7 | 19.8 | 20.6 | top, guide |  |
| 19 | Cutthroat's Signet (272408) | 27.7 |  |  |  | 27.7 | 27.2 | 23.1 | 20.0 | 25.1 | top, current | yes |
| 20 | Warden's Signet of Ferocity (275981) | 25.4 |  |  |  | 25.4 | 27.0 | 22.1 | 21.2 | 24.9 | top |  |
| 21 | Ouroboros Ring (260216) | 25.3 |  |  |  | 25.3 | 26.9 | 25.5 | 18.9 | 18.9 | top, guide |  |
| 22 | Band of Fallen Ambition (280212) | 24.4 |  |  |  | 24.4 | 24.1 | 17.4 | 19.4 | 26.3 | top |  |
| 23 | Innervating Band (18701) | 25.6 |  |  |  | 25.6 | 24.6 | 23.6 | 16.7 | 19.0 | top |  |
| 24 | Watcher's Signet of Ferocity (275976) | 23.7 |  |  |  | 23.7 | 25.2 | 20.5 | 19.9 | 23.5 | top |  |
| 27 | Ring of Last Light (278311) | 23.6 |  |  |  | 23.6 | 24.2 | 19.7 | 19.5 | 23.3 | top |  |
| 28 | Ring of Protection (15855) | 22.5 |  |  |  | 22.5 | 24.1 | 23.2 | 16.4 | 15.8 | guide |  |
| 29 | Don Julio's Band (19325) | 23.1 |  |  |  | 23.1 | 23.7 | 18.9 | 19.2 | 23.4 | top, current |  |
| 36 | Naglering (11669) | 27.8 | -6.1 |  |  | 21.7 | 23.3 | 21.8 | 10.7 | 12.9 | guide |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 34.2 |  |  |  | 34.2 | 35.9 | 33.9 | 18.0 | 22.7 | top |  |
| 2 | Darkmoon Card: Heroism (19287) | 0.0 | 33.6 |  |  | 33.6 | 33.6 | 33.6 | 33.6 | 33.6 | top | yes |
| 3 | Defender's Grip Stabilizer (272440) | 28.6 |  |  |  | 28.6 | 30.0 | 28.0 | 11.6 | 17.4 | top, guide |  |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 28.4 |  |  | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | top, current | yes |
| 5 | The Hanging Thread (278939) | 19.0 |  |  |  | 19.0 | 23.8 | 18.5 | 16.9 | 21.8 | top |  |
| 6 | Stormpike Insignia Rank 6 (17904) | 22.3 |  |  |  | 22.3 | 23.1 | 15.4 | 11.1 | 14.5 | top, unvalued: unmodelled use |  |
| 7 | Infernal Lasso (219345) | 0.1 | 21.9 |  |  | 22.0 | 22.1 | 21.9 | 21.9 | 21.9 | top |  |
| 8 | The Lion Horn of Stormwind (14557) | 17.6 |  |  |  | 17.6 | 18.5 | 17.2 | 7.1 | 10.7 | top, guide |  |
| 9 | Onyxia Blood Talisman (18406) | 17.9 |  |  |  | 17.9 | 18.5 | 17.2 | 7.1 | 10.7 | top |  |
| 10 | Demon's Blood (10779) | 12.1 |  |  |  | 12.1 | 16.5 | 11.9 | 8.1 | 14.2 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 11.0 | 2.2 |  |  | 13.2 | 9.3 | 15.8 | 13.2 | 15.2 | top, current |  |
| 12 | Talisman of Arathor (20071) | 14.7 |  |  |  | 14.7 | 15.4 | 14.9 | 10.9 | 11.3 | top, unvalued: unmodelled use |  |
| 13 | Volunteer's Lucky Seal (271906) | 13.8 |  |  |  | 13.8 | 15.4 | 13.8 | 10.8 | 12.6 | top |  |
| 14 | Everlook Pathcarver (274759) | 1.6 | 12.6 |  |  | 14.2 | 14.9 | 14.4 | 13.8 | 14.7 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 14.9 |  |  | 14.9 | 14.9 | 14.9 | 14.9 | 14.9 | top |  |
| 16 | Fingerbreaker Stamp (276743) | 13.2 |  |  |  | 13.2 | 13.8 | 12.9 | 5.4 | 8.0 | top |  |
| 17 | Talisman of Arathor (21117) | 12.3 |  |  |  | 12.3 | 12.9 | 12.4 | 9.1 | 9.4 | top, unvalued: unmodelled use |  |
| 18 | Enriched Seal (271903) | 12.3 |  |  |  | 12.3 | 12.9 | 12.4 | 9.1 | 9.4 | top |  |
| 19 | Ultra-Flash Shadow Reflector (18639) | 4.4 |  |  |  | 4.4 | 9.7 | 4.3 | 6.1 | 11.8 | top, unvalued: unmodelled use |  |
| 20 | Parachute-Priest Pager (274761) | 4.4 |  |  |  | 4.4 | 9.7 | 4.3 | 6.1 | 11.8 | top |  |
| 21 | Sayaad Charm (284231) | 4.4 |  |  |  | 4.4 | 9.7 | 4.3 | 6.1 | 11.8 | top |  |
| 22 | Guardian Talisman (1490) | 11.0 |  |  |  | 11.0 | 11.6 | 11.1 | 8.2 | 8.4 | top |  |
| 23 | Darkmoon Card: Maelstrom (19289) | 0.0 | 11.6 |  |  | 11.6 | 11.6 | 11.6 | 11.6 | 11.6 | top, guide |  |
| 25 | Mark of Tyranny (13966) | 11.1 |  |  |  | 11.1 | 11.6 | 7.7 | 5.6 | 7.3 | guide |  |
| 26 | Stormpike Insignia Rank 3 (17901) | 11.1 |  |  |  | 11.1 | 11.6 | 7.7 | 5.6 | 7.3 | unvalued: unmodelled use |  |
| 27 | Stormpike Insignia Rank 4 (17902) | 11.1 |  |  |  | 11.1 | 11.6 | 7.7 | 5.6 | 7.3 | unvalued: unmodelled use |  |
| 28 | Stormpike Insignia Rank 5 (17903) | 11.1 |  |  |  | 11.1 | 11.6 | 7.7 | 5.6 | 7.3 | unvalued: unmodelled use |  |
| 29 | Arena Grand Master (19024) | 11.1 |  |  |  | 11.1 | 11.6 | 7.7 | 5.6 | 7.3 | top, unvalued: unmodelled use |  |
| 30 | Inverted Stopwatch (278975) | 10.7 |  |  |  | 10.7 | 5.1 | 10.0 | 7.6 | 7.2 | top |  |
| 31 | Smokey's Lighter (13171) | 0.0 | 10.4 |  |  | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | top |  |
| 32 | Force of Will (11810) | 8.8 | 0.6 |  |  | 9.4 | 9.8 | 9.2 | 4.2 | 5.9 | guide |  |
| 35 | Heart of Wyrmthalak (22321) | 0.1 | 8.9 |  |  | 9.1 | 8.9 | 8.9 | 8.9 | 8.9 | top, guide |  |
| 39 | Cleansed Vilebranch Medallion (270275) | 4.6 |  |  |  | 4.6 | 5.1 | 2.4 | 4.9 | 7.1 | guide |  |
| 43 | Bolt's Charged Eyeball (280032) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | guide |  |
| 45 | Smoking Heart of the Mountain (11811) | 2.2 |  |  |  | 2.2 | 4.2 | 2.1 | 2.5 | 4.8 | guide |  |
| 48 | Hand of Justice (11815) | 1.4 | 2.7 |  |  | 4.0 | 4.1 | 3.8 | 4.0 | 4.1 | guide |  |
| 49 | Cannonball Runner (13382) | 2.2 |  |  |  | 2.2 | 2.4 | 0.8 | 2.4 | 3.9 | guide: unmodelled use |  |
| 51 | Mark of the Chosen (17774) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | guide |  |
| 57 | Vigilance Charm (18370) | 2.5 |  |  |  | 2.5 | 2.6 | 2.1 | 2.4 | 2.5 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 1.4 | 1.1 | 0.7 | 1.2 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.2 |  |  |  | 0.2 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 88 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 114 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 115 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (60 of 887 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Unyielding Maul (18531) | 60.9 |  |  |  | 60.9 | 64.7 | 61.4 | 36.5 | 40.6 | top, top two-hand, guide |  |
| 2 | Manual Crowd Pummeler (9449) | 8.8 | 54.0 |  |  | 62.8 | 62.6 | 61.5 | 60.6 | 61.6 | top, top two-hand, guide |  |
| 3 | Ancient Verdict (278991) | 58.3 |  |  |  | 58.3 | 61.8 | 57.7 | 39.1 | 44.2 | top, top two-hand |  |
| 4 | Worldspine Maul (278427) | 49.8 |  |  |  | 49.8 | 51.9 | 47.9 | 38.1 | 40.4 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 51.7 |  |  |  | 51.7 | 50.7 | 47.8 | 35.5 | 40.1 | top, top two-hand | yes |
| 6 | Parallax (278671) | 48.7 |  |  |  | 48.7 | 44.5 | 47.3 | 34.9 | 36.2 | top, top two-hand |  |
| 7 | Soulrip Staff (278229) | 45.4 |  |  |  | 45.4 | 47.7 | 42.5 | 33.3 | 36.7 | top, top two-hand |  |
| 8 | Ironbark Staff (20069) | 42.2 |  |  |  | 42.2 | 44.5 | 39.7 | 30.8 | 33.0 | top, top two-hand |  |
| 9 | Fierce Mauler of the Champion (15266, suffix 990575) | 40.4 |  |  |  | 40.4 | 42.5 | 39.9 | 26.1 | 29.6 | top, top two-hand |  |
| 9 | Fierce Mauler of the Monkey (15266, suffix 635) | 39.5 |  |  |  | 39.5 | 38.8 | 37.3 | 26.6 | 29.6 | top |  |
| 10 | Brutehammer of the Champion (15267, suffix 990575) | 40.4 |  |  |  | 40.4 | 42.5 | 39.9 | 26.1 | 29.6 | top, top two-hand |  |
| 10 | Brutehammer of the Monkey (15267, suffix 635) | 39.5 |  |  |  | 39.5 | 38.8 | 37.3 | 26.6 | 29.6 | top |  |
| 11 | Headmaster's Charge (13937) | 37.9 | 0.4 |  |  | 38.2 | 41.7 | 38.0 | 27.8 | 29.2 | top |  |
| 12 | Abysswalker Greathammer (280206) | 37.3 | 2.4 |  |  | 39.7 | 41.7 | 38.9 | 31.4 | 32.7 | top, top two-hand |  |
| 13 | Gallowsbough (278664) | 37.7 |  |  |  | 37.7 | 39.2 | 35.5 | 27.7 | 30.6 | top |  |
| 14 | Painbringer of the Champion (15265, suffix 990546) | 35.5 |  |  |  | 35.5 | 37.3 | 35.1 | 23.2 | 26.1 | top |  |
| 14 | Painbringer of the Monkey (15265, suffix 632) | 37.3 |  |  |  | 37.3 | 36.6 | 35.2 | 25.1 | 27.9 | top |  |
| 15 | Magus Long Staff of the Monkey (15276, suffix 632) | 37.3 |  |  |  | 37.3 | 36.6 | 35.2 | 25.1 | 27.9 | top |  |
| 16 | Solstice Staff of the Beast (15278, suffix 990542) | 35.9 |  |  |  | 35.9 | 36.1 | 34.3 | 25.4 | 27.6 | top |  |
| 16 | Solstice Staff of the Monkey (15278, suffix 632) | 37.3 |  |  |  | 37.3 | 36.6 | 35.2 | 25.1 | 27.9 | top |  |
| 17 | Impervious Giant (11921) | 36.1 |  |  |  | 36.1 | 36.9 | 31.6 | 28.5 | 33.0 | top, top two-hand, guide |  |
| 18 | Backbreaker of the Champion (15264, suffix 990516) | 34.3 |  |  |  | 34.3 | 36.0 | 33.9 | 22.2 | 25.2 | top |  |
| 18 | Backbreaker of the Monkey (15264, suffix 629) | 35.1 |  |  |  | 35.1 | 34.5 | 33.1 | 23.6 | 26.3 | top |  |
| 19 | The Unstoppable Force (19323) | 35.1 |  |  |  | 35.1 | 35.3 | 32.0 | 27.3 | 29.8 | top, current: unmodelled chance on hit |  |
| 20 | Hand of the Zealous (276397) | 32.8 |  |  |  | 32.8 | 34.7 | 31.2 | 24.0 | 26.1 | top |  |
| 22 | Lord Valthalak's Staff of Command (22335) | 31.0 |  |  |  | 31.0 | 34.0 | 27.9 | 24.0 | 28.5 | top |  |
| 23 | Stormwraith's Talon (278220) | 32.7 |  |  |  | 32.7 | 28.6 | 34.0 | 26.3 | 29.8 | top one-hand, top |  |
| 24 | Diviner Long Staff of the Monkey (15274, suffix 626) | 32.9 |  |  |  | 32.9 | 32.3 | 31.0 | 22.1 | 24.6 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 31.7 |  |  |  | 31.7 | 32.6 | 29.6 | 24.9 | 26.7 | top |  |
| 33 | Spire of the Stoneshaper (12532) | 25.4 |  |  |  | 25.4 | 27.7 | 25.1 | 18.3 | 19.6 | unvalued: unmodelled use |  |
| 34 | Greenhammer (279261) | 26.8 |  |  |  | 26.8 | 27.2 | 23.0 | 20.2 | 24.7 | top one-hand, guide |  |
| 48 | Scarlet Kris (5267) | 21.9 |  |  |  | 21.9 | 21.6 | 20.7 | 14.8 | 16.4 | top one-hand |  |
| 50 | Dream's Divide (279513) | 18.9 |  |  |  | 18.9 | 21.7 | 15.6 | 15.0 | 18.9 | top one-hand |  |
| 53 | Edge of Obsession (278670) | 20.9 |  |  |  | 20.9 | 19.9 | 19.1 | 13.4 | 15.5 | top one-hand |  |
| 55 | Timeworn Mace (18376) | 19.0 |  |  |  | 19.0 | 20.2 | 19.1 | 14.4 | 14.6 | top one-hand |  |
| 56 | Fang of the Forlorn (278223) | 17.9 |  |  |  | 17.9 | 19.9 | 17.7 | 12.9 | 13.6 | top one-hand |  |
| 57 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 18.9 |  |  |  | 18.9 | 19.8 | 18.6 | 12.0 | 13.7 | top one-hand |  |
| 58 | Sageclaw (20070) | 18.1 |  |  |  | 18.1 | 19.8 | 16.4 | 13.0 | 14.3 | top one-hand |  |
| 59 | Hurley's Tankard (18044) | 19.6 |  |  |  | 19.6 | 19.8 | 19.0 | 13.7 | 14.8 | top one-hand |  |
| 60 | Mastersmith's Hammer (18048) | 17.4 |  |  |  | 17.4 | 19.7 | 14.3 | 14.1 | 17.7 | top one-hand |  |
| 62 | Blade of the New Moon (18372) | 18.4 |  |  |  | 18.4 | 19.3 | 18.6 | 13.6 | 14.1 | top one-hand |  |
| 64 | Dire Nail of the Monkey (10828, suffix 604) | 17.7 |  |  |  | 17.7 | 18.8 | 16.8 | 12.7 | 15.4 | top one-hand |  |
| 66 | Sentinel's Blade (19546) | 18.7 |  |  |  | 18.7 | 17.7 | 17.0 | 11.9 | 13.8 | top one-hand |  |
| 67 | Bagh Nakh (250618) | 18.7 |  |  |  | 18.7 | 17.7 | 17.0 | 11.9 | 13.8 | top one-hand |  |
| 72 | Ironfoe (11684) | 0.0 | 17.7 |  |  | 17.7 | 17.7 | 17.7 | 17.7 | 17.7 | top one-hand |  |
| 77 | Shadowblade (2163) | 9.2 | 5.5 |  |  | 14.7 | 14.6 | 11.2 | 13.1 | 16.8 | top one-hand |  |
| 89 | Secare'alas, Edge of Shattering Skies (278461) | 15.4 | -2.3 |  |  | 13.1 | 14.2 | 9.5 | 11.1 | 15.3 | top one-hand |  |
| 98 | Fist of Stone (17733) | 13.5 |  |  |  | 13.5 | 14.1 | 13.6 | 10.0 | 10.3 | unvalued: unmodelled chance on hit |  |
| 153 | Enchanted Azsharite Felbane Staff (10698) | 4.6 |  |  |  | 4.6 | 4.9 | 3.9 | 4.4 | 4.7 | unvalued: unmodelled use |  |
| 155 | Fist of the Damned (10804) | 4.4 |  |  |  | 4.4 | 4.6 | 4.3 | 1.8 | 2.7 | unvalued: unmodelled chance on hit |  |
| 156 | Hammer of the Titans (12796) | 3.7 |  |  |  | 3.7 | 4.0 | 3.1 | 3.6 | 3.8 | unvalued: unmodelled chance on hit |  |
| 164 | Fist of Stone (17943) | 3.1 |  |  |  | 3.1 | 3.3 | 3.2 | 2.2 | 2.0 | unvalued: unmodelled chance on hit |  |
| 177 | Enchanted Azsharite Felbane Dagger (10697) | 2.1 |  |  |  | 2.1 | 2.2 | 1.7 | 2.0 | 2.1 | unvalued: unmodelled use |  |
| 202 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 204 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 205 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 206 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 207 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 210 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Eskhandar's Right Claw (18203) | 0.0 | -3.0 |  | 1.9 | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | set partner |  |

## offhand (28 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 24.1 |  |  |  | 24.1 | 23.7 | 22.8 | 16.2 | 18.1 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 24.1 |  |  |  | 24.1 | 23.7 | 22.8 | 16.2 | 18.1 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 24.1 |  |  |  | 24.1 | 23.7 | 22.8 | 16.2 | 18.1 | top |  |
| 4 | Insurgent's Manifesto (271932) | 21.0 |  |  |  | 21.0 | 22.1 | 21.1 | 15.4 | 16.2 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 21.9 |  |  |  | 21.9 | 21.6 | 20.7 | 14.8 | 16.4 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 21.9 |  |  |  | 21.9 | 21.6 | 20.7 | 14.8 | 16.4 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 21.9 |  |  |  | 21.9 | 21.6 | 20.7 | 14.8 | 16.4 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 21.9 |  |  |  | 21.9 | 21.6 | 20.7 | 14.8 | 16.4 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 19.7 |  |  |  | 19.7 | 19.4 | 18.6 | 13.3 | 14.8 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 19.7 |  |  |  | 19.7 | 19.4 | 18.6 | 13.3 | 14.8 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 19.7 |  |  |  | 19.7 | 19.4 | 18.6 | 13.3 | 14.8 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 19.7 |  |  |  | 19.7 | 19.4 | 18.6 | 13.3 | 14.8 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 19.7 |  |  |  | 19.7 | 19.4 | 18.6 | 13.3 | 14.8 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 19.7 |  |  |  | 19.7 | 19.4 | 18.6 | 13.3 | 14.8 | top |  |
| 15 | Despair's End (278405) | 18.6 |  |  |  | 18.6 | 19.6 | 18.6 | 13.6 | 14.4 | top |  |
| 16 | Tome of Knowledge (13385) | 19.6 |  |  |  | 19.6 | 19.4 | 18.2 | 13.7 | 15.3 | top |  |
| 17 | Brightly Glowing Stone (18523) | 17.3 |  |  |  | 17.3 | 18.3 | 17.4 | 12.7 | 13.2 | top |  |
| 18 | Insurgent's Manifesto (271933) | 17.3 |  |  |  | 17.3 | 18.2 | 17.4 | 12.7 | 13.3 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 17.6 |  |  |  | 17.6 | 17.2 | 16.6 | 11.8 | 13.1 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 17.6 |  |  |  | 17.6 | 17.2 | 16.6 | 11.8 | 13.1 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 17.6 |  |  |  | 17.6 | 17.2 | 16.6 | 11.8 | 13.1 | top |  |
| 22 | Faintly Glowing Orb (279912) | 16.1 |  |  |  | 16.1 | 17.1 | 16.1 | 11.8 | 12.3 | top |  |
| 25 | Skull of Burning Shadows (13524) | 6.6 |  |  |  | 6.6 | 9.6 | 3.7 | 7.8 | 13.7 | top |  |
| 28 | Furbolg Medicine Pouch (16768) | 12.3 |  |  |  | 12.3 | 12.9 | 12.4 | 9.1 | 9.4 | unvalued: unmodelled use |  |
| 30 | Ancient Cornerstone Grimoire (17067) | 10.1 |  |  |  | 10.1 | 10.9 | 10.0 | 7.3 | 8.0 | unvalued: unmodelled use |  |
| 34 | Book of the Dead (13353) | 9.9 |  |  |  | 9.9 | 10.3 | 9.9 | 7.2 | 7.8 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | 0.1 |  |  |  | 0.1 | 0.2 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -14.5 |  |  |  | -14.5 | -13.0 | -12.5 | -8.6 | -10.5 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | 8.4 | 8.4 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | top, current | yes |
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

