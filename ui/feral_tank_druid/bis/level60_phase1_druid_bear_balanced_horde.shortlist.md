# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `957c93cd8d627a2b4048`, in 3m1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 411.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 8.3062, Crit 2.2549, Hit 2.1030, MeleeHaste 2.0580, Defense 1.5640, Stamina 0.7592
- below 8% hit: Hit 7.6005, Dodge 5.0234, Crit 4.1163, Defense 1.5122, Stamina 0.7010, Expertise 0.6146
- above 8% hit: Dodge 9.1741, Crit 3.9176, MeleeHaste 2.2653, Defense 1.6037, Stamina 0.6826, Agility 0.5825
- below 440 Defense: Dodge 9.3764, Expertise 3.8912, Defense 1.9549, Hit 1.7612, Crit 1.6871, MeleeHaste 0.9320
- above 440 Defense: Crit 3.1576, Dodge 3.0312, Hit 1.5424, Expertise 1.0168, MeleeHaste 0.7971, Defense 0.7702

## head (38 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 86.1 |  |  | 10.3 | 96.4 | 90.2 | 95.6 | 99.0 | 74.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Roostkeeper's Visage (278273) | 82.8 |  |  |  | 82.8 | 80.8 | 80.4 | 87.7 | 67.0 | top |  |
| 3 | Mask of the Dreadmother (278936) | 79.7 |  |  |  | 79.7 | 79.1 | 82.0 | 85.9 | 64.4 | top |  |
| 4 | Feralheart Faceguard (226801) | 70.9 |  |  | 1.8 | 72.7 | 71.8 | 73.4 | 75.4 | 61.8 | top, guide |  |
| 5 | Hood of Fractured Halls (278972) | 63.2 |  |  |  | 63.2 | 74.1 | 65.3 | 67.9 | 56.0 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 63.7 |  |  |  | 63.7 | 69.4 | 70.8 | 72.4 | 60.2 | top |  |
| 7 | Outlaw's Collar (279253) | 65.4 |  |  |  | 65.4 | 68.0 | 72.1 | 69.2 | 59.3 | top, guide |  |
| 8 | Mask of Festering Madness (278237) | 59.9 |  |  |  | 59.9 | 68.1 | 65.0 | 67.1 | 52.9 | top |  |
| 9 | Warbear Helm (252485) | 64.5 |  |  |  | 64.5 | 64.2 | 66.0 | 66.7 | 57.1 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 61.6 |  |  | 0.6 | 62.2 | 62.7 | 65.0 | 65.3 | 55.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Mask of the Unforgiven (13404) | 52.8 |  |  |  | 52.8 | 63.5 | 50.7 | 52.0 | 42.6 | top, guide |  |
| 12 | Feralheart Cap (226792) | 54.5 |  |  | 1.8 | 56.3 | 59.0 | 61.4 | 59.6 | 51.5 | top |  |
| 13 | Bone Ring Helm (14539) | 60.8 |  |  |  | 60.8 | 58.7 | 60.2 | 61.3 | 50.6 | top, guide |  |
| 14 | Starsong Circlet (278457) | 54.5 |  |  |  | 54.5 | 61.2 | 50.4 | 51.0 | 45.8 | top |  |
| 15 | Grovekeeper Cowl (280998) | 56.5 |  |  | 1.2 | 57.6 | 60.1 | 54.4 | 54.3 | 49.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Cap (16707) | 50.9 |  |  | 2.3 | 53.2 | 54.1 | 57.9 | 58.5 | 47.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Shapeshifter's Helm (270117) | 50.7 |  |  |  | 50.7 | 51.2 | 55.8 | 58.4 | 40.6 | top |  |
| 18 | Stormrage Cover (16900) | 56.7 |  |  |  | 56.7 | 53.0 | 54.9 | 53.4 | 48.2 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Ghostshroud (11925) | 50.3 |  |  |  | 50.3 | 50.9 | 54.6 | 55.1 | 44.6 | top |  |
| 20 | Tattered Leather Hood (18698) | 50.4 |  |  |  | 50.4 | 54.8 | 50.2 | 51.3 | 43.7 | top, guide |  |
| 21 | Supreme Crown of the Champion (15439, suffix 990575) | 54.4 |  |  |  | 54.4 | 52.4 | 52.9 | 54.5 | 43.8 | top |  |
| 22 | Eye of Rend (12587) | 50.5 |  |  |  | 50.5 | 54.5 | 50.6 | 47.3 | 45.7 | top |  |
| 23 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 54.0 |  |  |  | 54.0 | 52.0 | 52.5 | 54.1 | 43.4 | top |  |
| 24 | Cowl of Winter's Grace (278313) | 54.0 |  |  |  | 54.0 | 53.1 | 54.0 | 50.6 | 47.6 | top |  |
| 25 | Mighty Helmet of the Champion (10150, suffix 990575) | 53.8 |  |  |  | 53.8 | 51.8 | 52.3 | 53.9 | 43.3 | top |  |
| 26 | Grand Crown of the Champion (15193, suffix 990575) | 53.8 |  |  |  | 53.8 | 51.8 | 52.3 | 53.9 | 43.3 | top |  |
| 29 | Horns of Varrox (280076) | 52.8 |  |  |  | 52.8 | 50.5 | 50.6 | 50.0 | 45.7 | top |  |
| 31 | Grovekeeper Cover (280977) | 52.0 |  |  |  | 52.0 | 49.2 | 50.6 | 49.3 | 44.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Feralheart Headdress (226786) | 45.2 |  |  | 1.8 | 47.0 | 46.6 | 47.5 | 44.2 | 41.8 | set partner |  |
| 37 | Feralheart Cowl (226773) | 44.4 |  |  | 1.8 | 46.2 | 45.9 | 46.8 | 43.5 | 41.1 | set partner |  |
| 39 | Defias Enforcer's Mask (287019) | 43.6 |  |  |  | 43.6 | 43.1 | 41.9 | 45.8 | 39.4 | guide: set not in the sim |  |
| 54 | Wildheart Cowl (16720) | 38.0 |  |  | 2.3 | 40.3 | 38.9 | 39.5 | 38.6 | 35.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mask (16698) | 26.0 |  |  | 1.8 | 27.8 | 26.3 | 26.7 | 26.3 | 24.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 24.4 |  |  | 1.8 | 26.2 | 24.9 | 25.3 | 24.9 | 22.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 22.2 |  |  | 1.8 | 24.0 | 22.8 | 23.3 | 22.8 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 22.0 |  |  | 0.5 | 22.4 | 21.2 | 21.7 | 21.2 | 19.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | 12.4 | 11.0 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 31.8 |  |  |  | 31.8 | 27.6 | 31.3 | 33.9 | 20.9 | top |  |
| 2 | Great Bear's Mark (278323) | 22.6 |  |  |  | 22.6 | 23.0 | 21.3 | 28.0 | 18.6 | top |  |
| 3 | Talisman of Evasion (13177) | 19.8 |  |  |  | 19.8 | 17.4 | 23.5 | 26.3 | 10.0 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 14.9 |  |  |  | 14.9 | 24.8 | 15.4 | 18.3 | 13.2 | top, current |  |
| 5 | Medallion of Grand Marshal Morris (13091) | 21.0 |  |  |  | 21.0 | 20.0 | 20.8 | 24.5 | 12.3 | top, guide |  |
| 6 | Horn of Ve'han (275736) | 18.1 |  |  |  | 18.1 | 24.5 | 15.6 | 19.1 | 12.5 | top, guide |  |
| 7 | Evil Eye Pendant (18381) | 14.9 |  |  |  | 14.9 | 16.8 | 20.0 | 23.3 | 9.7 | top, guide |  |
| 8 | Amulet of the Darkmoon (19491) | 15.1 |  |  |  | 15.1 | 17.9 | 20.2 | 21.9 | 14.7 | top, guide |  |
| 9 | Verek's Collar (11755) | 19.8 |  |  |  | 19.8 | 16.3 | 20.1 | 21.7 | 11.5 | top |  |
| 10 | Onyxia Tooth Pendant (18404) | 12.0 |  |  |  | 12.0 | 20.1 | 13.3 | 13.5 | 11.7 | top |  |
| 11 | Locket of Forbidden Love (279498) | 13.2 |  |  |  | 13.2 | 17.9 | 18.2 | 19.9 | 15.2 | top |  |
| 12 | Gorget of Remorse (278475) | 15.5 |  |  |  | 15.5 | 19.4 | 13.4 | 19.4 | 15.5 | top |  |
| 13 | Mark of Captivity (287024) | 17.8 |  |  |  | 17.8 | 17.3 | 17.1 | 19.2 | 12.9 | top |  |
| 14 | Skywarden Pendant (278298) | 11.2 |  |  |  | 11.2 | 19.2 | 14.2 | 15.2 | 10.8 | top |  |
| 15 | Artifact Seeker's Pendant (277202) | 15.0 |  |  |  | 15.0 | 15.8 | 16.3 | 17.3 | 13.9 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 12.0 |  |  |  | 12.0 | 16.7 | 9.4 | 10.9 | 10.1 | top |  |
| 17 | Scout's Medallion (19534) | 11.6 |  |  |  | 11.6 | 13.2 | 15.6 | 16.7 | 10.9 | top |  |
| 18 | Whisperchain Amulet (278453) | 16.1 |  |  |  | 16.1 | 16.3 | 16.4 | 14.2 | 14.7 | top |  |
| 19 | Prismatic Pendant of the Champion (12048, suffix 990417) | 15.5 |  |  |  | 15.5 | 15.1 | 14.6 | 16.1 | 12.1 | top |  |
| 19 | Prismatic Pendant of the Defender (12048, suffix 990423) | 15.4 |  |  |  | 15.4 | 14.5 | 14.6 | 16.3 | 11.0 | top |  |
| 20 | Riptide Pendant (278933) | 14.1 |  |  |  | 14.1 | 16.2 | 14.7 | 13.1 | 14.2 | top |  |
| 21 | Eskhandar's Collar (18205) | 13.8 |  |  | 0.5 | 14.3 | 16.0 | 14.9 | 13.1 | 14.1 | top |  |
| 22 | Beads of Ogre Might (22150) | 10.1 |  |  |  | 10.1 | 15.7 | 7.9 | 9.5 | 8.9 | top, guide |  |
| 23 | Vermilion Necklace of the Defender (12027, suffix 990424) | 14.6 |  |  |  | 14.6 | 13.8 | 13.9 | 15.5 | 10.4 | top |  |
| 24 | Granite Necklace of the Defender (12036, suffix 990424) | 14.6 |  |  |  | 14.6 | 13.8 | 13.9 | 15.5 | 10.4 | top |  |
| 25 | Jungle Necklace of the Defender (12046, suffix 990424) | 14.6 |  |  |  | 14.6 | 13.8 | 13.9 | 15.5 | 10.4 | top |  |
| 27 | Obsidian Pendant of the Defender (12035, suffix 990244) | 13.8 |  |  |  | 13.8 | 13.1 | 13.2 | 14.8 | 9.7 | top |  |
| 34 | Abyssal War Beads (20695) | 13.6 |  |  |  | 13.6 | 13.2 | 12.3 | 12.9 | 12.2 | top |  |
| 35 | Conqueror's Medallion (12059) | 12.2 |  |  |  | 12.2 | 12.8 | 12.7 | 13.5 | 11.3 | top |  |
| 38 | Frostwolf Legionnaire's Pendant (19095) | 13.4 |  |  |  | 13.4 | 12.9 | 12.1 | 12.6 | 12.0 | top |  |
| 40 | Shockseed Amulet (278546) | 11.9 |  |  |  | 11.9 | 12.8 | 12.7 | 10.6 | 11.3 | top |  |
| 71 | Lei of Lilies (1315) | 7.6 |  |  |  | 7.6 | 7.0 | 6.8 | 7.0 | 6.6 | unvalued: unmodelled use |  |

## shoulder (38 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 71.2 |  |  | 10.3 | 81.6 | 80.6 | 83.2 | 86.1 | 68.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 71.5 |  |  |  | 71.5 | 70.4 | 73.3 | 77.3 | 56.3 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 62.1 |  |  | 10.3 | 72.4 | 71.3 | 73.3 | 75.7 | 60.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 69.2 |  |  |  | 69.2 | 67.9 | 67.3 | 75.1 | 56.6 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 57.2 |  |  | 2.3 | 59.5 | 60.3 | 63.2 | 63.9 | 52.9 | top, guide |  |
| 6 | Feralheart Pauldrons (226798) | 57.2 |  |  | 1.8 | 59.0 | 58.1 | 59.8 | 61.7 | 48.9 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 55.6 |  |  | 2.3 | 57.9 | 57.8 | 59.8 | 60.0 | 51.1 | top |  |
| 8 | Darkspear Pauldrons (272105) | 48.9 |  |  |  | 48.9 | 52.8 | 58.2 | 56.6 | 44.8 | top, guide |  |
| 9 | Grovekeeper Mantle (280993) | 55.9 |  |  | 0.6 | 56.5 | 56.2 | 57.9 | 57.8 | 49.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Twin Fang Mantle (278660) | 53.3 |  |  |  | 53.3 | 56.8 | 55.4 | 56.3 | 47.3 | top |  |
| 11 | Spaulders of Lost Paths (278421) | 50.3 |  |  |  | 50.3 | 56.1 | 53.3 | 54.4 | 43.9 | top |  |
| 12 | Grovekeeper Mantle (273890) | 48.6 |  |  | 0.6 | 49.2 | 48.8 | 50.2 | 50.1 | 43.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Golden Mantle of the Dawn (19058) | 47.8 |  |  |  | 47.8 | 47.8 | 49.5 | 49.8 | 42.3 | top |  |
| 14 | Shadowcraft Spaulders (16708) | 39.2 |  |  | 2.3 | 41.5 | 44.2 | 47.5 | 48.1 | 37.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Wyrmtongue Shoulders (13358) | 40.8 |  |  |  | 40.8 | 42.4 | 47.3 | 47.7 | 36.3 | top |  |
| 16 | Feralheart Epaulets (226790) | 42.6 |  |  | 1.8 | 44.4 | 45.4 | 47.3 | 46.1 | 39.9 | top |  |
| 17 | Stormshroud Shoulders (15058) | 45.6 |  |  | 0.1 | 45.7 | 42.4 | 47.3 | 44.3 | 36.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 18 | Truestrike Shoulders (12927) | 39.9 |  |  |  | 39.9 | 47.0 | 36.7 | 37.8 | 34.3 | top, guide |  |
| 19 | Grovekeeper Shoulderpads (280999) | 44.9 |  |  | 1.2 | 46.0 | 43.2 | 45.1 | 43.5 | 39.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Sunken Spaulders (278442) | 45.3 |  |  |  | 45.3 | 44.9 | 45.8 | 42.5 | 40.0 | top |  |
| 21 | Mantle of Malignant Ascension (279482) | 44.5 |  |  |  | 44.5 | 44.2 | 45.2 | 41.7 | 39.3 | top |  |
| 22 | Grovekeeper Pauldrons (280976) | 45.2 |  |  |  | 45.2 | 42.8 | 44.1 | 42.8 | 38.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Auroral Epaulets (278607) | 34.8 |  |  |  | 34.8 | 45.1 | 31.6 | 32.7 | 29.1 | top |  |
| 24 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 44.5 |  |  |  | 44.5 | 42.9 | 43.4 | 44.2 | 36.3 | top |  |
| 25 | Supreme Shoulders of the Champion (15441, suffix 990458) | 44.5 |  |  |  | 44.5 | 42.9 | 43.4 | 44.2 | 36.3 | top |  |
| 26 | Death's Clutch (14503) | 40.9 |  |  |  | 40.9 | 44.5 | 42.2 | 42.8 | 35.9 | top |  |
| 27 | Spaulders of the Unseen (13116) | 37.7 |  |  |  | 37.7 | 39.3 | 44.1 | 44.4 | 33.6 | top |  |
| 29 | Feralheart Spaulders (226778) | 38.4 |  |  | 1.8 | 40.2 | 43.8 | 37.8 | 38.0 | 34.4 | set partner |  |
| 30 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 42.6 |  |  |  | 42.6 | 40.2 | 40.7 | 40.2 | 36.4 | top, guide |  |
| 39 | Grovekeeper Shoulderpads (273886) | 39.4 |  |  | 1.2 | 40.5 | 37.9 | 39.7 | 38.3 | 34.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Pauldrons (273894) | 39.7 |  |  |  | 39.7 | 37.6 | 38.7 | 37.6 | 34.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Feralheart Mantle (226785) | 37.0 |  |  | 1.8 | 38.8 | 36.9 | 37.9 | 36.9 | 33.5 | set partner |  |
| 49 | Defias Enforcer's Shoulderpads (276741) | 37.7 |  |  |  | 37.7 | 37.6 | 37.4 | 35.8 | 33.5 | unvalued: set not in the sim |  |
| 55 | Wildheart Spaulders (16718) | 32.9 |  |  | 2.3 | 35.2 | 33.6 | 34.6 | 33.6 | 30.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 23.8 |  |  | 1.8 | 25.6 | 24.2 | 24.5 | 24.2 | 22.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Mantle (16689) | 17.7 |  |  | 1.8 | 19.5 | 18.6 | 19.1 | 18.6 | 17.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Mantle (16695) | 16.2 |  |  | 1.8 | 18.0 | 17.2 | 17.7 | 17.2 | 15.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | 11.4 | 10.1 | unvalued: set not in the sim |  |

## back (27 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 36.7 |  |  |  | 36.7 | 40.7 | 33.6 | 36.4 | 29.4 | top, current |  |
| 2 | Cloak of the Verdant Conclave (278446) | 31.5 |  |  |  | 31.5 | 32.2 | 30.9 | 40.1 | 25.7 | top |  |
| 3 | Shifting Cloak (18511) | 28.7 |  |  |  | 28.7 | 27.1 | 34.4 | 35.4 | 21.6 | top |  |
| 4 | Cloak of the Unerring (278412) | 28.2 |  |  |  | 28.2 | 34.3 | 27.6 | 29.4 | 25.1 | top |  |
| 5 | Omenfur Pelt (278962) | 25.4 |  |  |  | 25.4 | 34.1 | 28.3 | 30.7 | 22.6 | top, guide |  |
| 6 | Redoubt Cloak (18495) | 31.6 |  |  |  | 31.6 | 29.9 | 30.7 | 33.1 | 23.2 | top, guide |  |
| 7 | Eskhandar's Pelt (18204) | 24.0 |  |  | 0.5 | 24.5 | 31.2 | 23.7 | 22.6 | 22.4 | top |  |
| 8 | Stalwart Cloak (272415) | 26.4 |  |  |  | 26.4 | 30.4 | 23.4 | 24.6 | 22.3 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 25.0 |  |  |  | 25.0 | 26.1 | 27.4 | 28.2 | 22.7 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 26.1 |  |  |  | 26.1 | 26.4 | 27.3 | 27.9 | 23.2 | top, guide |  |
| 11 | Drape of the Black Thorn (278215) | 26.3 |  |  |  | 26.3 | 27.5 | 26.7 | 24.6 | 24.4 | top |  |
| 12 | Bloodmoon Cloak (12967) | 27.1 |  |  |  | 27.1 | 25.3 | 25.8 | 26.8 | 21.6 | top |  |
| 13 | Cloak of Warding (18413) | 25.7 |  |  |  | 25.7 | 24.6 | 25.2 | 26.8 | 18.9 | top, guide |  |
| 14 | Phantom Commander Cloak (278259) | 17.9 |  |  |  | 17.9 | 21.1 | 25.1 | 26.2 | 16.9 | top |  |
| 15 | Howler's Furs (272414) | 20.7 |  |  |  | 20.7 | 26.0 | 18.4 | 19.7 | 18.1 | top, guide |  |
| 16 | Astral Veil (278539) | 20.6 |  |  |  | 20.6 | 25.6 | 18.2 | 19.2 | 17.4 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 20.3 |  |  |  | 20.3 | 21.8 | 24.7 | 25.5 | 18.4 | top |  |
| 18 | Predator's Shroud (287044) | 23.1 |  |  |  | 23.1 | 23.5 | 24.8 | 25.4 | 20.6 | top |  |
| 19 | Fel Cape (279269) | 24.7 |  |  |  | 24.7 | 25.2 | 25.1 | 22.7 | 22.5 | top |  |
| 20 | Pale Moon Cloak (18734) | 25.0 |  |  |  | 25.0 | 25.1 | 23.1 | 23.3 | 21.4 | top |  |
| 21 | The Emperor's New Cape (11930) | 23.1 |  |  |  | 23.1 | 23.0 | 24.4 | 24.8 | 20.4 | top |  |
| 22 | Deathguard's Cloak (20068) | 23.7 |  |  |  | 23.7 | 24.2 | 24.2 | 24.7 | 21.4 | top |  |
| 23 | Chromatic Cloak (18509) | 24.1 |  |  |  | 24.1 | 24.1 | 24.1 | 22.2 | 21.4 | top |  |
| 24 | Phantasmal Cloak (18689) | 24.0 |  |  |  | 24.0 | 23.4 | 22.7 | 22.9 | 21.1 | top |  |
| 25 | Master's Cloak of the Defender (10249, suffix 990424) | 22.6 |  |  |  | 22.6 | 21.4 | 21.9 | 23.2 | 17.2 | top |  |
| 26 | Adventurer's Cape of the Defender (10258, suffix 990424) | 22.6 |  |  |  | 22.6 | 21.4 | 21.9 | 23.2 | 17.2 | top |  |
| 30 | Drape of the Black March (278917) | 20.8 |  |  |  | 20.8 | 22.6 | 22.6 | 18.9 | 19.6 | top |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 87.7 |  |  | 10.3 | 98.0 | 96.7 | 99.9 | 102.5 | 82.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 90.6 |  |  |  | 90.6 | 90.4 | 92.9 | 97.3 | 73.0 | top |  |
| 3 | Feralheart Armor (226804) | 81.8 |  |  | 1.8 | 83.6 | 82.4 | 84.5 | 86.6 | 70.5 | top, guide |  |
| 4 | Tunic of the Restless (278449) | 73.3 |  |  |  | 73.3 | 81.0 | 79.2 | 80.9 | 63.9 | top |  |
| 5 | Grovekeeper Leathers (280994) | 73.5 |  |  | 0.6 | 74.1 | 75.0 | 79.0 | 79.3 | 65.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Vest of the Lightless Sky (278509) | 67.9 |  |  |  | 67.9 | 77.4 | 72.9 | 71.0 | 61.8 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 68.3 |  |  |  | 68.3 | 76.0 | 74.0 | 76.2 | 60.8 | top |  |
| 8 | Scarletfang Vest (278935) | 56.0 |  |  |  | 56.0 | 71.8 | 65.0 | 72.5 | 51.0 | top |  |
| 9 | Songbird Blouse (13378) | 67.7 |  |  |  | 67.7 | 66.8 | 69.2 | 71.6 | 55.3 | top, guide |  |
| 10 | Grovekeeper Vest (281000) | 64.6 |  |  | 1.2 | 65.8 | 69.6 | 62.2 | 62.1 | 56.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 61.1 |  |  | 1.8 | 62.9 | 65.2 | 67.7 | 65.5 | 57.0 | top |  |
| 12 | Dawn Armor (252483) | 52.6 |  |  |  | 52.6 | 63.7 | 64.4 | 64.0 | 48.1 | top |  |
| 13 | Shadowcraft Tunic (16721) | 54.6 |  |  | 2.3 | 56.9 | 62.8 | 62.9 | 64.2 | 50.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Demonhide Harness (278608) | 63.9 |  |  |  | 63.9 | 62.5 | 63.8 | 60.0 | 56.0 | top |  |
| 15 | Hyena Hide Jerkin (18478) | 56.4 |  |  |  | 56.4 | 56.2 | 60.5 | 62.7 | 45.3 | top |  |
| 16 | Grovekeeper Chestguard (280974) | 62.6 |  |  |  | 62.6 | 59.3 | 61.0 | 59.3 | 53.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 62.2 |  |  |  | 62.2 | 59.8 | 60.6 | 62.0 | 50.5 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 62.2 |  |  |  | 62.2 | 59.8 | 60.6 | 62.0 | 50.5 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 60.8 |  |  |  | 60.8 | 58.4 | 59.3 | 60.6 | 49.2 | top |  |
| 20 | Timbermaw Tunic (252484) | 53.7 |  |  |  | 53.7 | 58.2 | 60.4 | 58.5 | 49.6 | top, guide |  |
| 21 | Nightshade Tunic of the Champion (10220, suffix 990575) | 60.2 |  |  |  | 60.2 | 57.9 | 58.7 | 60.0 | 48.7 | top |  |
| 22 | Grand Breastplate of the Champion (15195, suffix 990575) | 59.8 |  |  |  | 59.8 | 57.5 | 58.2 | 59.6 | 48.3 | top |  |
| 23 | Ghansurok Hide Tunic (275708) | 52.1 |  |  |  | 52.1 | 53.6 | 59.6 | 59.7 | 46.1 | top |  |
| 24 | Peerless Armor of the Champion (15433, suffix 990575) | 59.4 |  |  |  | 59.4 | 57.1 | 57.8 | 59.2 | 48.0 | top |  |
| 25 | Feralheart Embrace (226783) | 57.4 |  |  | 1.8 | 59.2 | 56.3 | 57.4 | 56.3 | 50.8 | top |  |
| 26 | Wanderer's Armor of the Champion (10105, suffix 990543) | 58.2 |  |  |  | 58.2 | 56.0 | 56.7 | 58.2 | 47.0 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 49.7 |  |  |  | 49.7 | 51.7 | 55.6 | 56.1 | 44.5 | unvalued: set not in the sim |  |
| 29 | Cadaverous Armor (14637) | 53.8 |  |  | 1.7 | 55.5 | 53.1 | 54.7 | 54.2 | 46.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 39 | Feralheart Vest (226776) | 50.5 |  |  | 1.8 | 52.3 | 49.1 | 51.3 | 49.5 | 44.5 | set partner |  |
| 43 | Stormshroud Armor (15056) | 46.3 |  |  | 0.1 | 46.4 | 45.4 | 50.6 | 44.9 | 38.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Wildheart Vest (16706) | 46.0 |  |  | 2.3 | 48.3 | 46.0 | 47.4 | 46.0 | 41.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Robe (16700) | 33.2 |  |  | 1.8 | 35.0 | 32.8 | 33.7 | 33.1 | 30.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Robe (16690) | 28.1 |  |  | 1.8 | 29.9 | 28.4 | 29.0 | 28.4 | 26.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Tunic (13388) | 27.7 |  |  | 0.5 | 28.2 | 26.7 | 27.2 | 26.7 | 24.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 25.1 |  |  | 1.8 | 26.9 | 25.6 | 26.3 | 25.6 | 23.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | 15.1 | 13.5 | unvalued: set not in the sim |  |

## wrist (30 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 42.9 |  |  |  | 42.9 | 42.2 | 41.5 | 47.3 | 35.1 | top |  |
| 2 | Nightwarden Bindings (278977) | 35.1 |  |  |  | 35.1 | 44.7 | 38.1 | 40.4 | 30.9 | top, current |  |
| 3 | Destructive Bindings (278948) | 38.1 |  |  |  | 38.1 | 43.3 | 39.1 | 39.3 | 32.6 | top |  |
| 4 | Stillwind's Bindings (278502) | 34.4 |  |  |  | 34.4 | 40.6 | 36.7 | 38.2 | 30.1 | top |  |
| 5 | Feralheart Wristguards (226796) | 36.4 |  |  | 1.8 | 38.2 | 37.6 | 38.5 | 39.7 | 32.0 | top, guide |  |
| 6 | Magistrate's Cuffs (18726) | 37.3 |  |  |  | 37.3 | 35.5 | 36.5 | 38.6 | 28.1 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 31.5 |  |  |  | 31.5 | 33.7 | 36.7 | 37.6 | 28.7 | top |  |
| 8 | Bands of the Abyss (278435) | 30.8 |  |  |  | 30.8 | 32.5 | 35.5 | 36.1 | 27.8 | top |  |
| 9 | Blackmist Armguards (12966) | 31.8 |  |  |  | 31.8 | 35.5 | 28.9 | 29.7 | 27.0 | top, guide |  |
| 10 | Malefic Bracers (18700) | 31.7 |  |  |  | 31.7 | 30.9 | 32.4 | 33.1 | 26.4 | top, guide |  |
| 11 | Forest Stalker's Bracers (19589) | 27.5 |  |  |  | 27.5 | 29.4 | 32.2 | 32.9 | 25.0 | top |  |
| 12 | Yeti Hide Bracers (19113) | 30.3 |  |  |  | 30.3 | 30.4 | 31.6 | 31.9 | 26.8 | top |  |
| 13 | Feralheart Bands (226788) | 27.7 |  |  | 1.8 | 29.5 | 29.9 | 31.1 | 31.4 | 26.5 | top |  |
| 14 | War Painted Cuffs (277222) | 29.8 |  |  |  | 29.8 | 28.4 | 29.3 | 31.0 | 22.1 | top |  |
| 15 | Shadowcraft Bracers (16710) | 23.9 |  |  | 2.3 | 26.2 | 27.4 | 30.4 | 30.8 | 23.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of the Eclipse (18375) | 27.8 |  |  |  | 27.8 | 28.6 | 30.1 | 30.5 | 24.9 | top |  |
| 17 | Wristguards of Renown (22204) | 27.7 |  |  |  | 27.7 | 28.4 | 29.9 | 30.3 | 24.8 | top |  |
| 18 | Dreamsap Wristguards (278542) | 25.9 |  |  |  | 25.9 | 30.2 | 23.8 | 24.3 | 21.9 | top |  |
| 19 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 28.5 |  |  |  | 28.5 | 27.4 | 27.7 | 28.5 | 23.0 | top |  |
| 20 | Mighty Armsplints of the Champion (10147, suffix 990421) | 28.3 |  |  |  | 28.3 | 27.2 | 27.5 | 28.3 | 22.9 | top |  |
| 21 | Supreme Bracers of the Champion (15436, suffix 990421) | 28.3 |  |  |  | 28.3 | 27.2 | 27.5 | 28.3 | 22.9 | top |  |
| 22 | Darkwater Bracers of Stamina (10800, suffix 287) | 27.7 |  |  |  | 27.7 | 25.6 | 26.3 | 25.9 | 23.6 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 610) | 26.3 |  |  |  | 26.3 | 25.8 | 28.1 | 28.2 | 22.8 | top |  |
| 27 | Tattered Explorer's Cuffs (287039) | 27.1 |  |  |  | 27.1 | 26.1 | 25.9 | 25.7 | 23.6 | top |  |
| 39 | Feralheart Wraps (226775) | 22.3 |  |  | 1.8 | 24.1 | 22.9 | 23.5 | 22.9 | 20.9 | set partner |  |
| 40 | Feralheart Bindings (226782) | 22.3 |  |  | 1.8 | 24.1 | 22.9 | 23.5 | 22.9 | 20.9 | set partner |  |
| 64 | Wildheart Bracers (16714) | 15.8 |  |  | 2.3 | 18.2 | 17.8 | 18.1 | 17.6 | 16.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 14.8 |  |  | 1.8 | 16.6 | 15.7 | 15.8 | 15.7 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Bracers (16697) | 12.5 |  |  | 1.8 | 14.3 | 13.6 | 13.8 | 13.6 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Bindings (16683) | 11.6 |  |  | 1.8 | 13.4 | 12.6 | 13.0 | 12.7 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 61.6 |  |  | 10.3 | 71.9 | 70.9 | 70.4 | 77.8 | 60.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mooncrusher Handguards (278924) | 63.7 |  |  |  | 63.7 | 62.6 | 61.8 | 69.1 | 52.3 | top |  |
| 3 | Talons of the Iron Raven (279503) | 55.5 |  |  |  | 55.5 | 57.7 | 57.7 | 68.8 | 47.7 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 52.4 |  |  | 10.3 | 62.7 | 61.8 | 61.3 | 67.3 | 53.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Gloves of Bitter Service (278464) | 61.3 |  |  |  | 61.3 | 66.6 | 58.5 | 66.4 | 48.5 | top |  |
| 6 | Feralheart Grips (226802) | 57.4 |  |  | 1.8 | 59.2 | 55.4 | 61.2 | 64.0 | 43.9 | top, guide |  |
| 7 | Gloves of Stolen Divinity (280209) | 48.0 |  |  |  | 48.0 | 51.9 | 55.4 | 54.0 | 44.3 | top |  |
| 8 | Raider Gloves (272099) | 46.6 |  |  |  | 46.6 | 49.1 | 53.8 | 54.9 | 42.1 | top |  |
| 9 | Godhunter Grips (278390) | 48.9 |  |  |  | 48.9 | 53.3 | 52.6 | 54.0 | 43.8 | top |  |
| 10 | Quickdraw Gloves (18377) | 49.0 |  |  |  | 49.0 | 46.9 | 51.3 | 53.8 | 36.7 | top |  |
| 11 | Grovekeeper Mitts (280997) | 48.4 |  |  | 0.6 | 49.0 | 49.8 | 52.6 | 53.0 | 43.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Plaguebat Fur Gloves (18744) | 45.5 |  |  |  | 45.5 | 44.5 | 48.3 | 49.7 | 37.1 | top |  |
| 13 | Songwood Grasps (278941) | 42.1 |  |  |  | 42.1 | 49.1 | 38.5 | 38.4 | 34.6 | top |  |
| 14 | Raider Gloves (272100) | 39.9 |  |  |  | 39.9 | 42.1 | 46.1 | 47.0 | 36.1 | top, guide |  |
| 15 | Grovekeeper Mitts (273889) | 42.4 |  |  | 0.6 | 43.1 | 43.8 | 46.2 | 46.5 | 38.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Vaelorian's Clutches (278264) | 41.3 |  |  |  | 41.3 | 42.8 | 45.3 | 46.4 | 36.9 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 42.3 |  |  |  | 42.3 | 42.3 | 45.2 | 45.5 | 37.0 | top, guide |  |
| 18 | Rothide Handguards (278430) | 44.7 |  |  |  | 44.7 | 41.5 | 42.9 | 41.9 | 37.9 | top |  |
| 19 | Grovekeeper Handguards (280965) | 42.9 |  |  |  | 42.9 | 42.5 | 43.3 | 40.1 | 38.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Grovekeeper Grips (281003) | 40.7 |  |  | 1.2 | 41.8 | 39.5 | 40.6 | 39.6 | 36.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Timbermaw Brawlers (19049) | 37.8 |  |  |  | 37.8 | 39.4 | 41.1 | 41.8 | 34.2 | top |  |
| 22 | Shadowcraft Gloves (16712) | 35.1 |  |  | 2.3 | 37.4 | 38.5 | 40.9 | 41.3 | 33.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Feralheart Fists (226793) | 35.9 |  |  | 1.8 | 37.7 | 38.6 | 40.6 | 40.9 | 33.9 | top |  |
| 25 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 40.4 |  |  |  | 40.4 | 38.9 | 39.3 | 40.3 | 32.8 | top |  |
| 30 | Grovekeeper Handguards (273893) | 38.0 |  |  |  | 38.0 | 37.9 | 38.6 | 35.5 | 33.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 36 | Cadaverous Gloves (14640) | 35.3 |  |  | 1.7 | 37.0 | 36.5 | 35.9 | 35.6 | 32.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 37 | Grovekeeper Grips (273885) | 35.7 |  |  | 1.2 | 36.9 | 34.9 | 35.8 | 34.9 | 31.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 49 | Stormshroud Gloves (21278) | 26.8 |  |  | 0.1 | 26.9 | 33.3 | 27.0 | 25.0 | 23.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Feralheart Hands (226777) | 30.5 |  |  | 1.8 | 32.3 | 30.7 | 31.5 | 30.7 | 28.0 | set partner |  |
| 57 | Feralheart Gauntlets (226784) | 29.7 |  |  | 1.8 | 31.5 | 30.0 | 30.8 | 30.0 | 27.3 | set partner |  |
| 66 | Dreadmist Wraps (16705) | 22.6 |  |  | 1.8 | 24.4 | 28.7 | 21.9 | 22.9 | 21.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Gloves (16717) | 21.5 |  |  | 2.3 | 23.9 | 23.0 | 23.9 | 22.9 | 20.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Gloves (16684) | 16.7 |  |  | 1.8 | 18.5 | 17.6 | 18.0 | 17.6 | 16.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Gloves (16692) | 16.7 |  |  | 1.8 | 18.5 | 17.6 | 17.9 | 17.6 | 16.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 64.5 |  |  |  | 64.5 | 66.1 | 71.9 | 77.1 | 50.3 | top, current |  |
| 2 | Feralheart Waistguard (226797) | 50.7 |  |  | 1.8 | 52.5 | 52.1 | 54.0 | 56.8 | 42.4 | top, guide |  |
| 3 | Lover's Guile (278965) | 47.5 |  |  |  | 47.5 | 55.8 | 50.8 | 53.1 | 42.2 | top |  |
| 4 | Veilpiercer Girdle (280070) | 46.0 |  |  |  | 46.0 | 45.1 | 47.9 | 50.9 | 34.8 | top |  |
| 5 | Shifter's Belt (272396) | 39.6 |  |  |  | 39.6 | 42.3 | 46.1 | 47.2 | 36.0 | top, guide |  |
| 6 | Nagmara's Whipping Belt (11866) | 45.0 |  |  |  | 45.0 | 43.3 | 44.1 | 47.0 | 33.8 | top |  |
| 7 | Vosh'gajin's Strand (13962) | 44.0 |  |  |  | 44.0 | 41.1 | 46.3 | 45.7 | 31.4 | top |  |
| 8 | Dinosaur Hide Belt (287040) | 42.0 |  |  |  | 42.0 | 41.6 | 44.0 | 44.4 | 36.6 | top, guide |  |
| 9 | Moonsplitter Cord (278308) | 33.5 |  |  |  | 33.5 | 43.4 | 41.3 | 40.7 | 31.1 | top |  |
| 10 | Wildkeeper's Cord (278204) | 35.8 |  |  |  | 35.8 | 42.3 | 32.5 | 33.6 | 30.3 | top |  |
| 11 | Feralheart Girdle (226789) | 35.9 |  |  | 1.8 | 37.7 | 42.0 | 38.8 | 39.8 | 33.5 | top, guide |  |
| 12 | Girdle of Beastial Fury (11686) | 40.6 |  |  |  | 40.6 | 40.0 | 39.7 | 41.8 | 32.3 | top |  |
| 13 | Winterhide Cinch (278616) | 38.6 |  |  |  | 38.6 | 40.2 | 39.0 | 40.2 | 36.1 | top |  |
| 14 | Frostbite Girdle (14502) | 36.2 |  |  |  | 36.2 | 36.9 | 39.8 | 40.2 | 32.2 | top |  |
| 15 | Belt of the Trickster (22325) | 32.6 |  |  |  | 32.6 | 34.4 | 38.9 | 39.5 | 29.3 | top |  |
| 16 | Cadaverous Belt (14636) | 37.6 |  |  | 1.7 | 39.4 | 37.1 | 38.6 | 38.5 | 32.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 17 | Serpentine Sash (13118) | 35.5 |  |  |  | 35.5 | 36.4 | 38.7 | 39.2 | 31.7 | top |  |
| 18 | Might of the Timbermaw (19044) | 34.9 |  |  |  | 34.9 | 36.7 | 38.2 | 39.0 | 31.7 | top |  |
| 19 | Shadowcraft Belt (16713) | 32.6 |  |  | 2.3 | 35.0 | 36.1 | 38.5 | 39.0 | 31.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Elderwild Waistcord (279252) | 38.7 |  |  |  | 38.7 | 36.5 | 37.1 | 36.5 | 33.3 | top |  |
| 21 | Frostwolf Leather Belt (19089) | 36.3 |  |  |  | 36.3 | 36.6 | 38.1 | 38.5 | 32.3 | top |  |
| 22 | Defiler's Leather Girdle (20190) | 34.8 |  |  | 2.3 | 37.2 | 38.4 | 37.8 | 35.3 | 33.9 | top |  |
| 23 | Hivethrasher's Girdle (275614) | 37.3 |  |  |  | 37.3 | 36.2 | 38.0 | 37.9 | 32.5 | top, guide |  |
| 24 | Adventurer's Belt of the Champion (10259, suffix 990374) | 37.9 |  |  |  | 37.9 | 36.5 | 36.8 | 37.9 | 30.6 | top |  |
| 25 | Supreme Sash of the Champion (15434, suffix 990374) | 37.7 |  |  |  | 37.7 | 36.3 | 36.6 | 37.7 | 30.5 | top |  |
| 26 | Flamescarred Girdle (13526) | 36.5 |  |  |  | 36.5 | 35.0 | 34.9 | 37.4 | 28.4 | top |  |
| 27 | Cloudrunner Girdle (13252) | 32.7 |  |  |  | 32.7 | 34.3 | 36.4 | 37.0 | 29.2 | guide |  |
| 28 | Mighty Girdle of the Champion (10145, suffix 990438) | 36.6 |  |  |  | 36.6 | 35.2 | 35.5 | 36.6 | 29.5 | top |  |
| 35 | Defiler's Lizardhide Girdle (20171) | 31.1 |  |  | 2.3 | 33.4 | 33.8 | 34.3 | 31.3 | 30.0 | set partner |  |
| 38 | Feralheart Sash (226772) | 30.8 |  |  | 1.8 | 32.6 | 33.0 | 33.5 | 30.5 | 29.4 | set partner |  |
| 45 | Feralheart Cord (226780) | 30.0 |  |  | 1.8 | 31.8 | 30.3 | 31.0 | 30.2 | 27.6 | set partner |  |
| 51 | Wildheart Belt (16716) | 25.9 |  |  | 2.3 | 28.3 | 26.9 | 27.6 | 26.9 | 24.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Belt (16702) | 17.0 |  |  | 1.8 | 18.8 | 17.7 | 18.1 | 17.8 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Belt (16685) | 13.9 |  |  | 1.8 | 15.7 | 14.9 | 15.4 | 15.0 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 12.5 |  |  | 1.8 | 14.3 | 13.6 | 14.0 | 13.6 | 12.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 82.2 |  |  | 10.3 | 92.5 | 92.5 | 96.2 | 99.4 | 78.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 79.8 |  |  |  | 79.8 | 80.2 | 82.2 | 90.3 | 65.8 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 70.6 |  |  | 10.3 | 80.9 | 80.9 | 83.9 | 86.7 | 68.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Leggings of Forgotten Duty (278248) | 81.5 |  |  |  | 81.5 | 79.5 | 79.7 | 86.3 | 63.6 | top |  |
| 5 | Feralheart Legguards (226799) | 76.9 |  |  | 1.8 | 78.7 | 77.1 | 79.2 | 82.5 | 64.0 | top, guide |  |
| 6 | Dusksong Dungarees (278294) | 68.7 |  |  |  | 68.7 | 71.4 | 76.8 | 79.4 | 62.6 | top |  |
| 7 | Outrider's Leather Pants (22740) | 68.9 |  |  |  | 68.9 | 71.6 | 77.1 | 75.6 | 61.9 | top |  |
| 8 | Nightsaber Leggings (279488) | 69.3 |  |  |  | 69.3 | 75.6 | 74.5 | 76.3 | 61.0 | top, current |  |
| 9 | Leggings of the White Summit (278319) | 68.5 |  |  |  | 68.5 | 75.4 | 65.6 | 64.5 | 60.7 | top |  |
| 10 | Warstrife Leggings (11821) | 69.4 |  |  |  | 69.4 | 64.6 | 70.9 | 73.4 | 52.3 | top, guide |  |
| 11 | Grovekeeper Kilt (280995) | 66.6 |  |  | 0.6 | 67.2 | 67.5 | 70.2 | 70.4 | 59.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Outrider's Lizardhide Pants (22741) | 65.1 |  |  |  | 65.1 | 64.6 | 65.8 | 66.0 | 57.3 | top, guide |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 58.8 |  |  |  | 58.8 | 58.4 | 62.8 | 65.7 | 46.8 | top |  |
| 14 | Grovekeeper Kilt (273888) | 58.5 |  |  | 0.6 | 59.1 | 59.3 | 61.7 | 61.8 | 52.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Cured Staghide Leggings (276339) | 54.2 |  |  |  | 54.2 | 53.9 | 57.9 | 61.1 | 42.1 | top |  |
| 16 | Unbridled Leggings (18298) | 59.3 |  |  |  | 59.3 | 57.1 | 58.0 | 60.6 | 46.2 | top |  |
| 17 | Crypt Stalker Leggings (13531) | 59.9 |  |  |  | 59.9 | 55.5 | 58.5 | 58.9 | 47.0 | top |  |
| 18 | Grovekeeper Trousers (281001) | 57.1 |  |  | 1.2 | 58.2 | 55.1 | 56.6 | 55.2 | 50.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Shadowcraft Pants (16709) | 48.0 |  |  | 2.3 | 50.4 | 51.9 | 57.2 | 57.7 | 45.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Plaguehound Leggings (18736) | 48.1 |  |  |  | 48.1 | 56.2 | 55.4 | 57.2 | 42.7 | top |  |
| 21 | Grovekeeper Legguards (280971) | 57.1 |  |  |  | 57.1 | 54.0 | 55.4 | 54.0 | 48.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Blademaster Leggings (12963) | 55.3 |  |  |  | 55.3 | 55.3 | 57.0 | 55.2 | 40.5 | top |  |
| 23 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 56.5 |  |  |  | 56.5 | 54.3 | 55.0 | 56.5 | 45.5 | top |  |
| 24 | Cadaverous Leggings (14638) | 54.4 |  |  | 1.7 | 56.1 | 53.4 | 54.8 | 54.5 | 47.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Elderwild Pants (279254) | 56.0 |  |  |  | 56.0 | 52.9 | 53.9 | 52.9 | 48.1 | top |  |
| 28 | Feralheart Trousers (226791) | 52.4 |  |  | 1.8 | 54.2 | 54.1 | 55.8 | 55.7 | 48.1 | top |  |
| 29 | Cabochon-Stitched Leggings (278663) | 55.8 |  |  |  | 55.8 | 54.2 | 55.4 | 52.1 | 49.0 | top |  |
| 32 | Warbear Woolies (15065) | 50.0 |  |  |  | 50.0 | 52.2 | 54.3 | 55.1 | 45.2 | guide |  |
| 36 | Grovekeeper Trousers (273884) | 49.4 |  |  | 1.2 | 50.5 | 47.8 | 49.1 | 47.9 | 43.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Legguards (273892) | 49.4 |  |  |  | 49.4 | 46.7 | 47.9 | 46.7 | 42.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Wildheart Kilt (16719) | 44.4 |  |  | 2.3 | 46.7 | 45.2 | 45.5 | 44.7 | 40.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Feralheart Pants (226787) | 44.2 |  |  | 1.8 | 46.0 | 43.8 | 44.9 | 43.7 | 39.7 | set partner |  |
| 49 | Stormshroud Pants (15057) | 41.2 |  |  | 0.1 | 41.3 | 40.5 | 45.5 | 40.0 | 33.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Feralheart Kilt (226779) | 42.7 |  |  | 1.8 | 44.5 | 42.4 | 43.6 | 42.3 | 38.4 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 35.3 |  |  |  | 35.3 | 42.8 | 39.4 | 41.7 | 31.0 | unvalued: set not in the sim |  |
| 105 | Magister's Leggings (16687) | 26.6 |  |  | 1.8 | 28.4 | 32.0 | 26.1 | 26.7 | 24.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 27.0 |  |  | 1.8 | 28.8 | 27.3 | 27.7 | 27.2 | 25.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Devout Skirt (16694) | 24.7 |  |  | 1.8 | 26.5 | 25.2 | 25.6 | 25.1 | 23.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | The Postmaster's Trousers (13389) | 24.7 |  |  | 0.5 | 25.2 | 23.8 | 24.3 | 23.8 | 21.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (37 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 64.8 |  |  | 10.3 | 75.1 | 77.4 | 72.3 | 75.6 | 61.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 68.4 |  |  |  | 68.4 | 72.6 | 64.5 | 68.4 | 54.5 | top |  |
| 3 | Grovekeeper Treads (273899) | 56.6 |  |  | 10.3 | 67.0 | 69.0 | 64.5 | 67.4 | 55.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Drudge Boots (21532) | 57.0 |  |  |  | 57.0 | 57.4 | 60.8 | 60.9 | 50.4 | top |  |
| 5 | Stillwater Striders (278930) | 50.3 |  |  |  | 50.3 | 53.8 | 58.9 | 57.3 | 45.9 | top |  |
| 6 | Feralheart Treads (226803) | 55.4 |  |  | 1.8 | 57.2 | 56.0 | 57.3 | 58.5 | 48.6 | top, guide |  |
| 7 | Foreststalker Treads (278480) | 51.2 |  |  |  | 51.2 | 53.8 | 58.1 | 56.2 | 46.5 | top |  |
| 8 | Grovekeeper Sandals (280996) | 51.4 |  |  | 0.6 | 52.0 | 53.4 | 57.2 | 57.8 | 46.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Boots of Hidden Tracks (278503) | 48.5 |  |  |  | 48.5 | 50.9 | 57.1 | 57.8 | 43.4 | top |  |
| 10 | Ash Covered Boots (18716) | 50.6 |  |  |  | 50.6 | 47.2 | 54.7 | 55.9 | 38.3 | top, guide |  |
| 11 | Summitrider Footpads (278274) | 47.2 |  |  |  | 47.2 | 55.4 | 43.0 | 44.3 | 40.0 | top |  |
| 12 | Boots of Ferocity (22472) | 48.9 |  |  |  | 48.9 | 48.7 | 50.7 | 52.9 | 39.6 | top, guide |  |
| 13 | Grovekeeper Sandals (273891) | 45.0 |  |  | 0.6 | 45.6 | 46.8 | 50.1 | 50.5 | 40.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Defiler's Leather Boots (20186) | 45.1 |  |  | 2.3 | 47.4 | 47.4 | 49.6 | 49.9 | 42.0 | top |  |
| 15 | Potent Treads (279906) | 48.5 |  |  |  | 48.5 | 46.7 | 47.5 | 49.4 | 38.0 | top |  |
| 16 | Grovekeeper Stompers (281002) | 44.6 |  |  | 1.2 | 45.8 | 49.0 | 43.1 | 43.2 | 39.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Defiler's Lizardhide Boots (20167) | 44.0 |  |  | 2.3 | 46.4 | 45.8 | 47.3 | 47.3 | 40.8 | top |  |
| 18 | Dawn Treaders (19052) | 43.0 |  |  |  | 43.0 | 43.5 | 45.9 | 46.4 | 38.2 | top |  |
| 19 | Feralheart Walkers (226794) | 41.8 |  |  | 1.8 | 43.6 | 44.0 | 45.9 | 46.0 | 38.9 | top |  |
| 20 | Coal Miner Boots (18043) | 45.8 |  |  |  | 45.8 | 44.1 | 44.3 | 46.0 | 36.8 | top |  |
| 21 | Cadaverous Walkers (14641) | 44.2 |  |  | 1.7 | 45.9 | 44.2 | 44.0 | 43.7 | 40.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Grovewalker Treads (278211) | 37.8 |  |  |  | 37.8 | 45.6 | 42.4 | 43.9 | 33.7 | top |  |
| 23 | Rootbinder's Boots (278456) | 45.5 |  |  |  | 45.5 | 43.0 | 43.9 | 43.0 | 39.1 | top |  |
| 24 | Dunestalker's Boots (20715) | 39.7 |  |  |  | 39.7 | 41.3 | 44.8 | 45.3 | 35.6 | top |  |
| 25 | Shadowcraft Boots (16711) | 36.7 |  |  | 2.3 | 39.0 | 42.2 | 44.5 | 45.3 | 34.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Grovekeeper Stompers (273887) | 39.3 |  |  | 1.2 | 40.5 | 43.4 | 38.1 | 38.2 | 34.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 31 | Grovekeeper Boots (280967) | 42.6 |  |  |  | 42.6 | 40.2 | 41.4 | 40.3 | 36.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Grovekeeper Boots (273895) | 37.5 |  |  |  | 37.5 | 35.4 | 36.5 | 35.4 | 32.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 36.8 |  |  |  | 36.8 | 35.6 | 35.4 | 35.1 | 32.2 | unvalued: set not in the sim |  |
| 56 | Feralheart Galoshes (226774) | 34.4 |  |  | 1.8 | 36.2 | 34.5 | 35.4 | 34.5 | 31.3 | set partner |  |
| 57 | Feralheart Sandals (226781) | 34.4 |  |  | 1.8 | 36.2 | 34.5 | 35.4 | 34.4 | 31.3 | set partner |  |
| 65 | Wildheart Boots (16715) | 31.2 |  |  | 2.3 | 33.5 | 31.9 | 32.8 | 31.9 | 29.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Sandals (16704) | 24.8 |  |  | 1.8 | 26.6 | 25.1 | 25.3 | 25.1 | 23.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | The Postmaster's Treads (13391) | 22.9 |  |  | 0.5 | 23.4 | 22.1 | 22.4 | 22.1 | 20.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 18.7 |  |  | 1.8 | 20.5 | 19.5 | 19.9 | 19.5 | 17.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 17.2 |  |  | 1.8 | 19.0 | 18.1 | 18.5 | 18.1 | 16.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 16.8 |  |  |  | 16.8 | 15.9 | 16.1 | 15.9 | 14.5 | unvalued: set not in the sim |  |

## finger (34 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 32.3 |  |  |  | 32.3 | 31.1 | 30.8 | 34.3 | 23.6 | top, current |  |
| 2 | Warden's Signet of Vigilance (275984) | 26.6 |  |  |  | 26.6 | 26.0 | 25.4 | 32.9 | 19.7 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 24.3 |  |  |  | 24.3 | 23.9 | 23.4 | 30.8 | 17.8 | top |  |
| 4 | Tracker's Signet of Vigilance (275975) | 21.2 |  |  |  | 21.2 | 21.0 | 20.4 | 27.4 | 15.7 | top |  |
| 5 | Ring of Awareness (272409) | 23.7 |  |  |  | 23.7 | 23.0 | 23.1 | 26.7 | 15.6 | top, guide |  |
| 6 | Gloomrunner's Ring (278426) | 16.5 |  |  |  | 16.5 | 25.9 | 17.3 | 20.1 | 14.7 | top |  |
| 7 | The Uncertain Circle (278945) | 14.1 |  |  |  | 14.1 | 17.2 | 19.5 | 24.8 | 14.6 | top |  |
| 8 | Basaltus' Seal (278269) | 23.0 |  |  |  | 23.0 | 22.3 | 21.9 | 24.6 | 16.9 | top |  |
| 9 | Ring of Root and Star (278506) | 19.0 |  |  |  | 19.0 | 19.3 | 17.9 | 24.5 | 15.9 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 21.8 |  |  |  | 21.8 | 21.1 | 21.0 | 23.9 | 15.1 | top, guide |  |
| 11 | Warden's Signet of Ferocity (275981) | 17.4 |  |  |  | 17.4 | 22.8 | 14.5 | 16.4 | 15.5 | top |  |
| 12 | Band of Fallen Ambition (280212) | 11.1 |  |  |  | 11.1 | 22.8 | 12.8 | 16.0 | 10.7 | top |  |
| 13 | Initiate's Signet of Vigilance (275971) | 16.6 |  |  |  | 16.6 | 16.7 | 16.1 | 22.6 | 12.2 | top |  |
| 14 | Drakeclaw Band of Eluding (10795, suffix 1769) | 16.7 |  |  |  | 16.7 | 14.4 | 20.2 | 22.3 | 8.4 | top |  |
| 14 | Drakeclaw Band of Stamina (10795, suffix 287) | 17.6 |  |  |  | 17.6 | 16.6 | 16.7 | 18.4 | 13.0 | top |  |
| 15 | Ezra's Seal of Authenticity (276396) | 20.2 |  |  |  | 20.2 | 18.2 | 19.7 | 21.3 | 14.1 | top |  |
| 16 | Purified Loop (278927) | 19.3 |  |  |  | 19.3 | 18.2 | 18.5 | 20.9 | 13.2 | top |  |
| 17 | Ring of Last Light (278311) | 14.5 |  |  |  | 14.5 | 20.8 | 14.0 | 13.2 | 14.1 | top |  |
| 18 | Watcher's Signet of Ferocity (275976) | 15.3 |  |  |  | 15.3 | 20.8 | 12.6 | 14.4 | 13.6 | top |  |
| 19 | Ring of Demonic Potency (18315) | 18.5 |  |  |  | 18.5 | 17.6 | 18.1 | 20.7 | 12.0 | top, guide |  |
| 20 | Don Julio's Band (19325) | 13.5 |  |  |  | 13.5 | 20.6 | 12.8 | 12.1 | 12.9 | top, guide |  |
| 21 | Naglering (11669) | 18.5 | -0.0 |  |  | 18.5 | 17.5 | 17.7 | 19.7 | 13.0 | top, guide |  |
| 22 | Ring of Binding (18813) | 15.5 |  |  |  | 15.5 | 14.4 | 14.7 | 19.4 | 9.9 | top |  |
| 23 | Myrmidon's Signet (2246) | 17.5 |  |  |  | 17.5 | 18.1 | 18.2 | 19.3 | 16.1 | top |  |
| 24 | Cutthroat's Signet (272408) | 11.9 |  |  |  | 11.9 | 19.0 | 14.2 | 16.4 | 10.9 | top, current |  |
| 25 | Tracker's Signet of Ferocity (275972) | 13.1 |  |  |  | 13.1 | 18.6 | 10.6 | 12.3 | 11.6 | top |  |
| 27 | Ouroboros Ring (260216) | 16.8 |  |  |  | 16.8 | 16.2 | 15.3 | 15.9 | 14.7 | top, guide |  |
| 28 | Band of Flesh (13373) | 16.5 |  |  |  | 16.5 | 16.2 | 16.0 | 16.7 | 14.7 | top, guide |  |
| 30 | Opal Ring of the Champion (11980, suffix 990417) | 15.5 |  |  |  | 15.5 | 15.1 | 14.6 | 16.1 | 12.1 | top |  |
| 33 | Innervating Band (18701) | 10.8 |  |  |  | 10.8 | 12.5 | 14.9 | 16.0 | 10.3 | top |  |
| 47 | Ring of Protection (15855) | 14.7 |  |  |  | 14.7 | 13.8 | 13.3 | 13.8 | 12.4 | guide |  |
| 48 | Thrall's Resolve (12544) | 14.6 |  |  |  | 14.6 | 14.2 | 13.4 | 13.9 | 12.6 | guide |  |
| 136 | The Postmaster's Seal (13392) | 4.5 |  |  | 0.5 | 5.0 | 4.7 | 4.6 | 4.7 | 4.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 34.9 |  |  | 34.9 | 34.9 | 34.9 | 34.9 | 34.9 | top, current |  |
| 2 | Cannonball Runner (13382) | 1.1 | 23.2 |  |  | 24.3 | 27.0 | 23.5 | 24.1 | 24.0 | top, guide |  |
| 3 | Seed of Eternity (278208) | 23.2 |  |  |  | 23.2 | 22.1 | 22.9 | 26.6 | 14.3 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 20.3 |  |  |  | 20.3 | 19.7 | 20.8 | 25.4 | 10.0 | top, guide |  |
| 5 | Darkmoon Card: Heroism (19287) | 0.0 | 19.7 |  |  | 19.7 | 19.7 | 19.7 | 19.7 | 19.7 | top, current |  |
| 6 | Blackhand's Breadth (13965) | 2.3 | 14.7 |  |  | 16.9 | 18.8 | 18.6 | 16.4 | 17.8 | top |  |
| 7 | Frostwolf Insignia Rank 6 (17909) | 16.6 |  |  |  | 16.6 | 10.0 | 18.3 | 18.8 | 6.1 | top, guide: unmodelled use |  |
| 8 | Infernal Lasso (219345) | 0.0 | 17.9 |  |  | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | top |  |
| 9 | Everlook Pathcarver (274759) | 2.1 | 15.3 |  |  | 17.4 | 17.1 | 17.6 | 17.3 | 17.0 | top |  |
| 10 | The Hanging Thread (278939) | 16.9 |  |  |  | 16.9 | 15.6 | 15.4 | 15.6 | 14.5 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | top |  |
| 12 | The Lion Horn of Stormwind (14557) | 12.5 |  |  |  | 12.5 | 12.1 | 12.8 | 15.6 | 6.2 | top, guide |  |
| 13 | Onyxia Blood Talisman (18406) | 11.8 |  |  |  | 11.8 | 11.8 | 11.1 | 15.5 | 5.5 | top |  |
| 14 | Adaptive Combat Assistant (272437) | -0.4 | 8.9 |  |  | 8.5 | 9.5 | 8.5 | 13.1 | 10.0 | top, guide |  |
| 15 | Demon's Blood (10779) | 12.2 |  |  |  | 12.2 | 10.6 | 11.8 | 12.9 | 7.6 | top |  |
| 16 | Eye of the Beast (13968) | 2.3 | 8.2 |  |  | 10.4 | 12.3 | 12.1 | 9.9 | 11.3 | top |  |
| 17 | Fingerbreaker Stamp (276743) | 9.4 |  |  |  | 9.4 | 9.1 | 9.6 | 11.7 | 4.6 | top |  |
| 18 | Shen'dralar Relic (277559) | 10.5 |  |  |  | 10.5 | 9.0 | 9.1 | 9.6 | 8.6 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | 10.0 | 10.0 | top |  |
| 20 | Relentless Raider's Seal (272060) | 9.7 |  |  |  | 9.7 | 8.5 | 8.5 | 8.9 | 8.1 | top |  |
| 22 | Mark of Tyranny (13966) | 8.3 |  |  |  | 8.3 | 5.0 | 9.2 | 9.4 | 3.0 | guide |  |
| 23 | Frostwolf Insignia Rank 3 (17906) | 8.3 |  |  |  | 8.3 | 5.0 | 9.2 | 9.4 | 3.0 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 4 (17907) | 8.3 |  |  |  | 8.3 | 5.0 | 9.2 | 9.4 | 3.0 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 5 (17908) | 8.3 |  |  |  | 8.3 | 5.0 | 9.2 | 9.4 | 3.0 | unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 8.3 |  |  |  | 8.3 | 5.0 | 9.2 | 9.4 | 3.0 | top, unvalued: unmodelled use |  |
| 27 | Force of Will (11810) | 6.3 | 1.4 |  |  | 7.7 | 7.4 | 7.8 | 9.2 | 4.5 | guide |  |
| 28 | Prism of Duality (278304) | 2.5 |  |  |  | 2.5 | 9.1 | 0.7 | 2.1 | 1.9 | top |  |
| 29 | Defiler's Talisman (20072) | 9.1 |  |  |  | 9.1 | 8.4 | 8.2 | 8.4 | 7.9 | top, guide: unmodelled use |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 8.0 |  |  |  | 8.0 | 6.1 | 7.2 | 6.8 | 6.0 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 7.6 |  |  |  | 7.6 | 7.0 | 6.8 | 7.0 | 6.6 | top, unvalued: unmodelled use |  |
| 36 | Darkspear Voodoo Seal (272061) | 7.6 |  |  |  | 7.6 | 7.0 | 6.8 | 7.0 | 6.6 | top |  |
| 37 | Hand of Justice (11815) | 1.3 | 5.9 |  |  | 7.2 | 7.5 | 7.1 | 7.3 | 7.2 | top, guide |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | guide |  |
| 45 | Heart of Wyrmthalak (22321) | -0.4 | 4.4 |  |  | 4.1 | 4.3 | 3.5 | 4.4 | 4.1 | guide |  |
| 54 | Smoking Heart of the Mountain (11811) | 3.3 |  |  |  | 3.3 | 2.7 | 2.8 | 3.0 | 2.5 | guide |  |
| 56 | Vigilance Charm (18370) | 2.5 |  |  |  | 2.5 | 3.0 | 2.3 | 2.6 | 2.6 | guide |  |
| 57 | Mark of the Chosen (17774) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | guide |  |
| 67 | Heart of Noxxion (17744) | 1.2 |  |  |  | 1.2 | 1.1 | 1.3 | 1.2 | 1.0 | unvalued: unmodelled use |  |
| 70 | Bolt's Charged Eyeball (280032) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | guide |  |
| 71 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 82 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 119 | Hyper-Radiant Flame Reflector (18638) | -0.5 |  |  |  | -0.5 | -0.2 | -1.3 | -0.1 | -0.5 | unvalued: unmodelled use |  |

## mainhand (70 of 920 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 5.3 | 63.7 |  |  | 69.1 | 70.6 | 70.3 | 71.1 | 69.3 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 52.8 |  |  |  | 52.8 | 51.6 | 53.2 | 58.6 | 40.1 | top, top two-hand, guide | yes |
| 3 | Unyielding Maul (18531) | 41.1 |  |  |  | 41.1 | 39.1 | 39.4 | 43.9 | 28.7 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 40.3 |  |  |  | 40.3 | 39.0 | 38.0 | 41.4 | 31.6 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 25.3 |  |  |  | 25.3 | 28.7 | 31.5 | 33.9 | 24.2 | top, top two-hand, current |  |
| 6 | Worldspine Maul (278427) | 32.0 |  |  |  | 32.0 | 33.2 | 30.8 | 29.9 | 30.0 | top, top two-hand |  |
| 7 | Ice Barbed Spear (19106) | 24.0 |  |  |  | 24.0 | 26.6 | 28.9 | 30.9 | 22.6 | top, top two-hand |  |
| 8 | Drazhuul, Harvester of Empires (278678) | 21.7 |  |  |  | 21.7 | 30.9 | 17.6 | 20.5 | 19.5 | top, top two-hand |  |
| 9 | Headspike (10799) | 28.3 |  |  |  | 28.3 | 27.7 | 27.0 | 30.2 | 21.2 | top, top two-hand |  |
| 10 | Tuskblade Halberd (280059) | 16.6 |  |  |  | 16.6 | 19.6 | 19.7 | 29.4 | 18.0 | top, top two-hand, guide |  |
| 11 | Fierce Mauler of the Champion (15266, suffix 990575) | 27.3 |  |  |  | 27.3 | 26.4 | 25.8 | 28.6 | 20.7 | top, top two-hand |  |
| 12 | Brutehammer of the Champion (15267, suffix 990575) | 27.3 |  |  |  | 27.3 | 26.4 | 25.8 | 28.6 | 20.7 | top, top two-hand |  |
| 13 | Nature's Cull (281588) | 28.3 |  |  |  | 28.3 | 27.0 | 25.7 | 26.6 | 24.8 | top, top two-hand |  |
| 14 | Strataspike (278614) | 19.5 |  |  |  | 19.5 | 24.2 | 28.1 | 27.6 | 19.6 | top, top two-hand |  |
| 15 | Impervious Giant (11921) | 20.7 |  |  |  | 20.7 | 27.9 | 20.2 | 18.4 | 19.5 | top, top two-hand, guide |  |
| 16 | Soulrip Staff (278229) | 25.8 |  |  |  | 25.8 | 27.9 | 27.0 | 23.0 | 24.8 | top, top two-hand |  |
| 17 | Ironbark Staff (20220) | 24.4 |  |  |  | 24.4 | 26.8 | 25.9 | 22.0 | 23.4 | top, top two-hand |  |
| 18 | Thorium Poleaxe (250615) | 17.4 |  |  |  | 17.4 | 21.2 | 24.4 | 26.5 | 17.2 | top |  |
| 19 | The Unstoppable Force (19323) | 21.9 |  |  |  | 21.9 | 25.6 | 23.6 | 20.0 | 22.2 | top, guide: unmodelled chance on hit |  |
| 20 | Painbringer of the Champion (15265, suffix 990546) | 24.0 |  |  |  | 24.0 | 23.2 | 22.6 | 25.0 | 18.3 | top |  |
| 21 | Bear Poking Stick (274419) | 16.2 |  |  |  | 16.2 | 19.9 | 22.9 | 24.9 | 16.0 | top |  |
| 22 | Parallax (278671) | 24.6 |  |  |  | 24.6 | 20.0 | 23.0 | 20.8 | 19.4 | top |  |
| 23 | Backbreaker of the Champion (15264, suffix 990516) | 23.2 |  |  |  | 23.2 | 22.5 | 21.9 | 24.3 | 17.7 | top |  |
| 24 | Abysswalker Greathammer (280206) | 25.7 | -2.0 |  |  | 23.7 | 23.6 | 21.2 | 22.5 | 21.5 | top |  |
| 25 | Hammer of Thundering Hooves (280018) | 21.1 |  |  |  | 21.1 | 23.3 | 21.0 | 19.8 | 20.6 | top |  |
| 26 | Headmaster's Charge (13937) | 22.7 | 0.4 |  |  | 23.1 | 21.4 | 20.8 | 21.4 | 20.2 | top |  |
| 27 | Gallowsbough (278664) | 21.6 |  |  |  | 21.6 | 23.0 | 22.4 | 19.4 | 20.6 | top |  |
| 28 | Magus Long Staff of the Monkey (15276, suffix 632) | 17.4 |  |  |  | 17.4 | 18.9 | 21.5 | 22.9 | 16.1 | top |  |
| 29 | Solstice Staff of the Monkey (15278, suffix 632) | 17.4 |  |  |  | 17.4 | 18.9 | 21.5 | 22.9 | 16.1 | top |  |
| 44 | Greenhammer (279261) | 13.3 |  |  |  | 13.3 | 19.3 | 13.4 | 15.3 | 11.8 | top one-hand, guide |  |
| 50 | Secare'alas, Edge of Shattering Skies (278461) | 8.8 | 1.5 |  |  | 10.3 | 17.0 | 7.7 | 9.4 | 8.8 | top one-hand |  |
| 51 | Flame Wrath (11809) | 15.4 | 1.4 |  |  | 16.8 | 16.3 | 15.3 | 15.9 | 15.2 | guide |  |
| 52 | Stormwraith's Talon (278220) | 10.7 |  |  |  | 10.7 | 12.9 | 12.6 | 16.7 | 11.7 | top one-hand |  |
| 60 | Dream's Divide (279513) | 10.5 |  |  |  | 10.5 | 15.3 | 8.1 | 9.5 | 8.8 | top one-hand |  |
| 61 | Spire of the Stoneshaper (12532) | 15.2 |  |  |  | 15.2 | 14.0 | 13.7 | 14.1 | 13.2 | unvalued: unmodelled use |  |
| 65 | Mastersmith's Hammer (18048) | 9.7 |  |  |  | 9.7 | 14.6 | 7.4 | 8.8 | 8.2 | top one-hand |  |
| 71 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 12.8 |  |  |  | 12.8 | 12.4 | 12.1 | 13.5 | 9.6 | top one-hand |  |
| 72 | Scarlet Kris (5267) | 10.2 |  |  |  | 10.2 | 11.1 | 12.7 | 13.5 | 9.5 | top one-hand |  |
| 74 | Edge of Obsession (278670) | 8.3 |  |  |  | 8.3 | 10.0 | 12.3 | 13.2 | 8.0 | top one-hand |  |
| 77 | Timeworn Mace (18376) | 12.7 |  |  |  | 12.7 | 12.3 | 11.5 | 12.0 | 11.2 | top one-hand |  |
| 78 | Bandalar's Grasp (278209) | 6.9 |  |  |  | 6.9 | 12.6 | 4.7 | 6.2 | 5.7 | top one-hand |  |
| 82 | Scout's Blade (19542) | 7.2 |  |  |  | 7.2 | 8.9 | 11.0 | 11.9 | 7.1 | top one-hand |  |
| 83 | Bagh Nakh (250618) | 7.2 |  |  |  | 7.2 | 8.9 | 11.0 | 11.9 | 7.1 | top one-hand |  |
| 84 | Dire Nail of Stamina (10828, suffix 188) | 11.1 |  |  |  | 11.1 | 9.9 | 10.0 | 10.1 | 9.4 | top one-hand |  |
| 84 | Dire Nail of the Monkey (10828, suffix 604) | 9.9 |  |  |  | 9.9 | 10.0 | 11.3 | 11.8 | 8.8 | top one-hand |  |
| 86 | Hurley's Tankard (18044) | 10.4 |  |  |  | 10.4 | 10.5 | 11.1 | 11.7 | 9.4 | top one-hand |  |
| 87 | Might of Hakkar (10838) | 9.4 |  |  |  | 9.4 | 11.5 | 7.8 | 8.6 | 8.0 | top one-hand |  |
| 89 | Blade of the New Moon (18372) | 11.4 |  |  |  | 11.4 | 10.5 | 10.2 | 10.5 | 9.9 | top one-hand |  |
| 91 | Tunnelweb Pincer (280085) | 8.9 |  |  |  | 8.9 | 10.3 | 11.2 | 10.9 | 8.7 | top one-hand |  |
| 92 | Mindfang (20214) | 9.9 |  |  |  | 9.9 | 11.2 | 10.8 | 8.8 | 9.7 | top one-hand |  |
| 93 | Hammer of the Vesper (18683) | 11.1 |  |  |  | 11.1 | 10.8 | 10.0 | 10.5 | 10.0 | top one-hand |  |
| 94 | Darkspear Skirmisher's Bludgeon (272091) | 11.1 |  |  |  | 11.1 | 10.6 | 10.0 | 10.4 | 9.9 | top one-hand |  |
| 97 | Willey's Back Scratcher (22404) | 10.9 |  |  |  | 10.9 | 10.6 | 9.9 | 10.3 | 9.8 | top one-hand |  |
| 101 | Fang of the Forlorn (278223) | 10.6 |  |  |  | 10.6 | 9.8 | 9.5 | 9.8 | 9.3 | top one-hand |  |
| 123 | Fist of Stone (17733) | 8.3 |  |  |  | 8.3 | 7.7 | 7.5 | 7.7 | 7.3 | unvalued: unmodelled chance on hit |  |
| 153 | Enchanted Azsharite Felbane Staff (10698) | 4.4 |  |  |  | 4.4 | 5.4 | 4.2 | 4.7 | 4.6 | unvalued: unmodelled use |  |
| 166 | Hammer of the Titans (12796) | 3.7 |  |  |  | 3.7 | 4.5 | 3.5 | 3.9 | 3.9 | unvalued: unmodelled chance on hit |  |
| 175 | Fist of the Damned (10804) | 3.1 |  |  |  | 3.1 | 3.0 | 3.2 | 3.9 | 1.5 | unvalued: unmodelled chance on hit |  |
| 192 | Enchanted Azsharite Felbane Dagger (10697) | 2.0 |  |  |  | 2.0 | 2.4 | 1.9 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 197 | Fist of Stone (17943) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.0 | 1.7 | unvalued: unmodelled chance on hit |  |
| 214 | Eskhandar's Right Claw (18203) | 0.0 | -0.2 |  | 0.5 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | set partner |  |
| 226 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 227 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 229 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 234 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 238 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Smoldering Claw (12243) | -0.3 |  |  |  | -0.3 | -0.1 | -0.7 | -0.0 | -0.3 | unvalued: unmodelled chance on hit |  |

## offhand (48 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 12.7 |  |  |  | 12.7 | 11.0 | 11.5 | 11.5 | 10.5 | top |  |
| 1 | High Councillor's Scepter of Stamina (15941, suffix 333) | 12.1 |  |  |  | 12.1 | 11.2 | 10.9 | 11.2 | 10.6 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 11.3 |  |  |  | 11.3 | 12.2 | 13.9 | 14.8 | 10.4 | top |  |
| 2 | Master's Rod of Shadow Protection (15942, suffix 990319) | 12.7 |  |  |  | 12.7 | 11.0 | 11.5 | 11.5 | 10.5 | top |  |
| 2 | Master's Rod of Stamina (15942, suffix 333) | 12.1 |  |  |  | 12.1 | 11.2 | 10.9 | 11.2 | 10.6 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 11.3 |  |  |  | 11.3 | 12.2 | 13.9 | 14.8 | 10.4 | top |  |
| 3 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 12.7 |  |  |  | 12.7 | 11.0 | 11.5 | 11.5 | 10.5 | top |  |
| 3 | Eternal Rod of Stamina (15989, suffix 333) | 12.1 |  |  |  | 12.1 | 11.2 | 10.9 | 11.2 | 10.6 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 11.3 |  |  |  | 11.3 | 12.2 | 13.9 | 14.8 | 10.4 | top |  |
| 4 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.0 | 10.4 | 10.4 | 9.6 | top |  |
| 4 | Elegant Scepter of Stamina (15940, suffix 287) | 11.4 |  |  |  | 11.4 | 10.5 | 10.2 | 10.5 | 9.9 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 10.2 |  |  |  | 10.2 | 11.1 | 12.7 | 13.5 | 9.5 | top |  |
| 5 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.0 | 10.4 | 10.4 | 9.6 | top |  |
| 5 | Bonecaster's Star of Stamina (15986, suffix 287) | 11.4 |  |  |  | 11.4 | 10.5 | 10.2 | 10.5 | 9.9 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 10.2 |  |  |  | 10.2 | 11.1 | 12.7 | 13.5 | 9.5 | top |  |
| 6 | Astral Orb of Shadow Protection (15987, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.0 | 10.4 | 10.4 | 9.6 | top |  |
| 6 | Astral Orb of Stamina (15987, suffix 287) | 11.4 |  |  |  | 11.4 | 10.5 | 10.2 | 10.5 | 9.9 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 10.2 |  |  |  | 10.2 | 11.1 | 12.7 | 13.5 | 9.5 | top |  |
| 7 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.0 | 10.4 | 10.4 | 9.6 | top |  |
| 7 | Resplendent Orb of Stamina (15988, suffix 287) | 11.4 |  |  |  | 11.4 | 10.5 | 10.2 | 10.5 | 9.9 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 10.2 |  |  |  | 10.2 | 11.1 | 12.7 | 13.5 | 9.5 | top |  |
| 8 | Tome of the Darkspear Prophecy (272087) | 12.9 |  |  |  | 12.9 | 11.9 | 11.6 | 11.9 | 11.2 | top |  |
| 9 | Tome of Knowledge (13385) | 10.2 |  |  |  | 10.2 | 11.3 | 12.0 | 12.8 | 9.7 | top |  |
| 10 | Abjurer's Crystal of Shadow Protection (9944, suffix 990075) | 10.4 |  |  |  | 10.4 | 9.0 | 9.4 | 9.4 | 8.6 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 9.2 |  |  |  | 9.2 | 10.0 | 11.4 | 12.1 | 8.5 | top |  |
| 11 | Duskwoven Branch of Shadow Protection (15936, suffix 990075) | 10.4 |  |  |  | 10.4 | 9.0 | 9.4 | 9.4 | 8.6 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 9.2 |  |  |  | 9.2 | 10.0 | 11.4 | 12.1 | 8.5 | top |  |
| 12 | Mystical Orb of Stamina (15938, suffix 218) | 10.6 |  |  |  | 10.6 | 9.8 | 9.6 | 9.8 | 9.3 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 9.2 |  |  |  | 9.2 | 10.0 | 11.4 | 12.1 | 8.5 | top |  |
| 13 | Councillor's Scepter of Stamina (15939, suffix 218) | 10.6 |  |  |  | 10.6 | 9.8 | 9.6 | 9.8 | 9.3 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 9.2 |  |  |  | 9.2 | 10.0 | 11.4 | 12.1 | 8.5 | top |  |
| 14 | Opulent Scepter of Stamina (15984, suffix 218) | 10.6 |  |  |  | 10.6 | 9.8 | 9.6 | 9.8 | 9.3 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 9.2 |  |  |  | 9.2 | 10.0 | 11.4 | 12.1 | 8.5 | top |  |
| 15 | Arachnidian Branch of Stamina (15985, suffix 218) | 10.6 |  |  |  | 10.6 | 9.8 | 9.6 | 9.8 | 9.3 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 9.2 |  |  |  | 9.2 | 10.0 | 11.4 | 12.1 | 8.5 | top |  |
| 16 | Despair's End (278405) | 11.4 |  |  |  | 11.4 | 10.5 | 10.3 | 10.5 | 9.9 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 8.2 |  |  |  | 8.2 | 8.9 | 10.1 | 10.8 | 7.6 | top |  |
| 18 | Bloodwoven Rod of Shadow Protection (15982, suffix 990208) | 9.3 |  |  |  | 9.3 | 8.0 | 8.3 | 8.4 | 7.7 | top |  |
| 18 | Bloodwoven Rod of Stamina (15982, suffix 188) | 9.1 |  |  |  | 9.1 | 8.4 | 8.2 | 8.4 | 7.9 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 8.2 |  |  |  | 8.2 | 8.9 | 10.1 | 10.8 | 7.6 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 8.2 |  |  |  | 8.2 | 8.9 | 10.1 | 10.8 | 7.6 | top |  |
| 20 | Brightly Glowing Stone (18523) | 10.6 |  |  |  | 10.6 | 9.8 | 9.6 | 9.8 | 9.3 | top |  |
| 21 | Tome of the Darkspear Prophecy (272088) | 10.6 |  |  |  | 10.6 | 9.8 | 9.6 | 9.8 | 9.3 | top |  |
| 22 | Skull of Burning Shadows (13524) | 5.8 |  |  |  | 5.8 | 10.5 | 3.5 | 5.1 | 4.2 | top |  |
| 23 | Faintly Glowing Orb (279912) | 9.8 |  |  |  | 9.8 | 9.1 | 8.9 | 9.1 | 8.6 | top |  |
| 28 | Furbolg Medicine Pouch (16768) | 7.6 |  |  |  | 7.6 | 7.0 | 6.8 | 7.0 | 6.6 | unvalued: unmodelled use |  |
| 59 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 68 | Lapidis Tankard of Tidesippe (4696) | -4.0 |  |  |  | -4.0 | -6.2 | -8.7 | -9.7 | -4.3 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | top, guide |  |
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

