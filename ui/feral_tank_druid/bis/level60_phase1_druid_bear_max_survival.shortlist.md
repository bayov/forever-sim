# Shortlist: druid_bear_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5df8feabc795d49f405a`, in 4m8s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 3.7% (below 8% hit), Defense 435.0 (below 440 Defense).

Final set: hit 3.7% (below 8% hit), Defense 435.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 5.6123, Crit 4.2584, Dodge 4.1909, Expertise 1.9101, MeleeHaste -1.1964, Stamina 0.8441
- below 8% hit: Expertise 15.6272, Dodge 14.0900, Hit 13.7702, Crit 9.9905, MeleeHaste 6.5636, Defense 1.4904
- above 8% hit: Dodge 7.1196, Expertise 4.8688, Crit 1.6139, Hit 1.2414, Defense 1.1880, Stamina 0.8192
- below 440 Defense: Hit 11.2888, Expertise 10.4919, Dodge 5.4582, MeleeHaste 4.1446, Crit 2.2884, Defense 1.5508
- above 440 Defense: Hit 13.5947, Expertise 9.9321, Dodge 6.3795, Crit 5.2433, MeleeHaste 4.5470, Defense 0.9481

## head (35 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 76.7 |  |  | 17.9 | 94.6 | 116.5 | 100.6 | 110.0 | 99.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Thaloruun, Crown of the Wild King (278488) | 72.4 |  |  |  | 72.4 | 111.6 | 75.1 | 85.1 | 93.6 | top |  |
| 3 | Roostkeeper's Visage (278273) | 80.9 |  |  |  | 80.9 | 104.7 | 86.1 | 103.6 | 91.1 | top |  |
| 4 | Hood of Fractured Halls (278972) | 72.3 |  |  |  | 72.3 | 102.7 | 68.3 | 88.0 | 98.2 | top |  |
| 5 | Mask of Festering Madness (278237) | 65.4 |  |  |  | 65.4 | 96.6 | 66.2 | 82.0 | 90.8 | top |  |
| 6 | Outlaw's Collar (279253) | 69.9 |  |  |  | 69.9 | 95.4 | 70.5 | 78.0 | 84.2 | top, guide |  |
| 7 | Mask of the Dreadmother (278936) | 75.3 |  |  |  | 75.3 | 95.3 | 81.6 | 91.4 | 85.9 | top |  |
| 8 | Helm of Fire (8348) | 35.8 | 41.1 |  |  | 76.9 | 91.2 | 81.6 | 83.3 | 87.7 | top |  |
| 9 | Feralheart Faceguard (226801) | 70.9 |  |  | 1.6 | 72.5 | 86.1 | 76.0 | 83.5 | 80.6 | top, guide |  |
| 10 | Mask of the Unforgiven (13404) | 57.4 |  |  |  | 57.4 | 85.7 | 47.8 | 75.3 | 75.7 | top, guide |  |
| 11 | Starsong Circlet (278457) | 61.4 |  |  |  | 61.4 | 83.2 | 53.7 | 75.6 | 77.5 | top |  |
| 12 | Warbear Helm (252485) | 68.5 |  |  |  | 68.5 | 81.1 | 70.5 | 77.3 | 77.5 | top, guide |  |
| 13 | Feralheart Cap (226792) | 59.1 |  |  | 1.6 | 60.8 | 79.8 | 60.5 | 63.6 | 72.1 | top |  |
| 14 | Grovekeeper Antlers (280992) | 65.6 |  |  |  | 65.6 | 78.7 | 67.1 | 70.3 | 75.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Eye of Rend (12587) | 57.6 |  |  |  | 57.6 | 72.9 | 50.1 | 61.2 | 63.6 | top |  |
| 16 | Tattered Leather Hood (18698) | 55.2 |  |  |  | 55.2 | 72.4 | 52.6 | 68.5 | 69.7 | top, guide |  |
| 17 | Grovekeeper Cowl (280998) | 61.7 |  |  | 0.2 | 61.8 | 72.4 | 55.4 | 70.9 | 71.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Cap (16707) | 52.4 |  |  | 2.9 | 55.2 | 71.1 | 59.7 | 63.8 | 67.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Bone Ring Helm (14539) | 60.1 |  |  |  | 60.1 | 69.0 | 61.5 | 69.6 | 65.0 | top, guide |  |
| 20 | Ghostshroud (11925) | 51.8 |  |  |  | 51.8 | 67.5 | 55.7 | 59.8 | 63.1 | top |  |
| 22 | Cowl of Winter's Grace (278313) | 57.3 |  |  |  | 57.3 | 65.4 | 52.6 | 58.1 | 60.1 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 48.7 |  |  |  | 48.7 | 64.8 | 50.3 | 61.3 | 57.5 | top, guide: set not in the sim |  |
| 25 | Supreme Crown of the Champion (15439, suffix 990575) | 51.9 |  |  |  | 51.9 | 58.7 | 53.1 | 60.8 | 53.6 | top |  |
| 26 | Stormrage Cover (16900) | 57.0 |  |  |  | 57.0 | 60.5 | 54.1 | 58.6 | 59.5 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Horns of Varrox (280076) | 55.6 |  |  |  | 55.6 | 59.8 | 53.4 | 59.6 | 56.5 | top |  |
| 35 | Feralheart Headdress (226786) | 47.9 |  |  | 1.6 | 49.5 | 57.2 | 45.2 | 49.6 | 51.8 | set partner |  |
| 36 | Grovekeeper Cover (280977) | 53.5 |  |  |  | 53.5 | 55.7 | 51.5 | 56.8 | 55.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 37 | Feralheart Cowl (226773) | 47.0 |  |  | 1.6 | 48.6 | 56.3 | 44.3 | 48.5 | 51.0 | set partner |  |
| 59 | Wildheart Cowl (16720) | 39.0 |  |  | 2.9 | 41.9 | 43.7 | 40.1 | 42.1 | 43.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Mask (16698) | 27.1 |  |  | 1.6 | 28.7 | 29.6 | 27.1 | 28.7 | 30.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Crown (16693) | 25.4 |  |  | 1.6 | 27.0 | 27.9 | 25.4 | 26.6 | 28.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Crown (16686) | 23.0 |  |  | 1.6 | 24.6 | 25.3 | 22.8 | 22.8 | 26.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Band (13390) | 22.7 |  |  | 0.1 | 22.8 | 23.5 | 21.2 | 21.7 | 24.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 128 | Twilight Cultist Cowl (20408) | 12.6 |  |  |  | 12.6 | 13.3 | 12.4 | 13.4 | 12.4 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 19.3 |  |  |  | 19.3 | 48.6 | 20.9 | 28.5 | 34.9 | top |  |
| 2 | Gorget of Remorse (278475) | 23.1 |  |  |  | 23.1 | 43.1 | 23.2 | 36.5 | 36.5 | top |  |
| 3 | Hunter's Trophy (278980) | 21.4 |  |  |  | 21.4 | 42.8 | 17.5 | 34.5 | 41.4 | top |  |
| 4 | Great Bear's Mark (278323) | 23.7 |  |  |  | 23.7 | 41.8 | 28.0 | 38.0 | 33.4 | top |  |
| 5 | Oath of Elune (278538) | 26.2 |  |  |  | 26.2 | 40.4 | 30.5 | 33.7 | 30.1 | top |  |
| 6 | Onyxia Tooth Pendant (18404) | 17.3 |  |  |  | 17.3 | 38.5 | 13.2 | 23.5 | 32.6 | top |  |
| 7 | Skywarden Pendant (278298) | 16.2 |  |  |  | 16.2 | 36.1 | 14.0 | 24.3 | 32.2 | top |  |
| 8 | Horn of Ve'han (275736) | 19.6 |  |  |  | 19.6 | 34.1 | 15.7 | 32.4 | 31.3 | top, guide |  |
| 9 | Talisman of Evasion (13177) | 10.9 |  |  |  | 10.9 | 30.5 | 18.6 | 18.4 | 18.7 | top, guide |  |
| 10 | Amulet of the Darkmoon (19491) | 17.1 |  |  |  | 17.1 | 30.4 | 21.8 | 21.8 | 28.3 | top, current |  |
| 11 | Verek's Collar (11755) | 14.6 |  |  |  | 14.6 | 27.1 | 18.5 | 19.0 | 17.7 | top |  |
| 12 | Whisperchain Amulet (278453) | 18.6 |  |  |  | 18.6 | 25.8 | 15.1 | 19.1 | 20.2 | top |  |
| 13 | Riptide Pendant (278933) | 19.0 |  |  |  | 19.0 | 25.5 | 15.6 | 17.6 | 20.5 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 16.6 |  |  |  | 16.6 | 25.1 | 11.9 | 24.3 | 25.1 | top |  |
| 15 | Eskhandar's Collar (18205) | 18.2 |  |  | 0.3 | 18.5 | 24.8 | 15.2 | 17.8 | 20.1 | top |  |
| 16 | Evil Eye Pendant (18381) | 9.2 |  |  |  | 9.2 | 24.4 | 16.4 | 17.7 | 19.0 | top, guide |  |
| 17 | Star of Mystaria (12103) | 13.3 |  |  |  | 13.3 | 24.0 | 7.1 | 20.7 | 24.4 | top |  |
| 18 | Beads of Ogre Might (22150) | 15.7 |  |  |  | 15.7 | 24.3 | 10.8 | 21.8 | 24.1 | top, guide |  |
| 19 | Shockseed Amulet (278546) | 14.8 |  |  |  | 14.8 | 23.7 | 12.9 | 15.0 | 16.6 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 17.2 |  |  |  | 17.2 | 23.3 | 18.8 | 20.4 | 22.4 | top |  |
| 21 | Pendant of Celerity (22340) | 8.2 |  |  |  | 8.2 | 23.1 | 6.6 | 15.8 | 21.8 | top |  |
| 22 | Sentinel's Medallion (19538) | 12.3 |  |  |  | 12.3 | 22.7 | 16.3 | 16.8 | 21.2 | top |  |
| 23 | Medallion of Grand Marshal Morris (13091) | 13.6 |  |  |  | 13.6 | 21.0 | 17.6 | 22.5 | 15.7 | top, guide |  |
| 24 | Prismatic Pendant of the Champion (12048, suffix 990417) | 15.0 |  |  |  | 15.0 | 17.7 | 15.8 | 18.8 | 16.1 | top |  |
| 26 | Mark of Captivity (287024) | 15.7 |  |  |  | 15.7 | 19.8 | 17.3 | 20.9 | 17.2 | top |  |
| 27 | Sentimental Locket (276740) | 11.2 |  |  |  | 11.2 | 20.6 | 6.2 | 16.9 | 19.3 | top |  |
| 30 | Nacreous Shell Necklace (22403) | 11.6 |  |  |  | 11.6 | 19.9 | 6.7 | 17.2 | 20.4 | top |  |
| 37 | Abyssal War Beads (20695) | 16.1 |  |  |  | 16.1 | 16.8 | 15.4 | 17.9 | 16.8 | top |  |
| 42 | Stormpike Soldier's Pendant (19097) | 15.8 |  |  |  | 15.8 | 16.4 | 15.1 | 17.6 | 16.5 | top |  |
| 66 | Lei of Lilies (1315) | 8.4 |  |  |  | 8.4 | 8.6 | 8.1 | 9.9 | 8.8 | unvalued: unmodelled use |  |

## shoulder (39 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 68.1 |  |  | 17.9 | 86.0 | 102.2 | 90.8 | 99.8 | 94.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Doomwarden Spaulders (278987) | 67.9 |  |  |  | 67.9 | 93.9 | 73.5 | 90.1 | 79.9 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 59.4 |  |  | 17.9 | 77.2 | 90.3 | 81.0 | 89.0 | 83.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 65.1 |  |  |  | 65.1 | 83.3 | 71.4 | 81.0 | 74.1 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 54.5 |  |  |  | 54.5 | 76.9 | 54.2 | 68.4 | 72.9 | top |  |
| 6 | Theramore Pauldrons (271955) | 50.9 |  |  |  | 50.9 | 76.9 | 55.0 | 58.1 | 67.3 | top |  |
| 7 | Highlander's Leather Shoulders (20059) | 58.5 |  |  | 2.2 | 60.8 | 75.7 | 65.3 | 68.3 | 71.7 | top |  |
| 8 | Twin Fang Mantle (278660) | 57.8 |  |  |  | 57.8 | 74.0 | 57.6 | 65.3 | 70.8 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 57.1 |  |  | 2.2 | 59.4 | 70.1 | 61.7 | 64.0 | 67.6 | top |  |
| 10 | Grovekeeper Mantle (280993) | 59.3 |  |  |  | 59.3 | 68.8 | 59.9 | 63.9 | 66.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Feralheart Pauldrons (226798) | 54.9 |  |  | 1.6 | 56.5 | 68.0 | 59.9 | 66.0 | 62.5 | top, guide |  |
| 12 | Stormshroud Shoulders (15058) | 43.7 |  |  |  | 43.7 | 61.2 | 43.3 | 46.6 | 47.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 13 | Truestrike Shoulders (12927) | 46.8 |  |  |  | 46.8 | 61.1 | 39.1 | 57.9 | 59.0 | top, guide |  |
| 14 | Shadowcraft Spaulders (16708) | 39.7 |  |  | 2.9 | 42.6 | 60.8 | 47.2 | 51.2 | 56.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Auroral Epaulets (278607) | 41.4 |  |  |  | 41.4 | 60.2 | 31.3 | 53.9 | 58.5 | top |  |
| 16 | Golden Mantle of the Dawn (19058) | 50.3 |  |  |  | 50.3 | 60.2 | 52.0 | 56.5 | 57.1 | top |  |
| 17 | Grovekeeper Mantle (273890) | 51.5 |  |  |  | 51.5 | 59.3 | 51.9 | 55.4 | 57.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 18 | Feralheart Epaulets (226790) | 45.0 |  |  | 1.6 | 46.6 | 58.3 | 46.5 | 49.0 | 53.6 | top |  |
| 19 | Wyrmtongue Shoulders (13358) | 40.7 |  |  |  | 40.7 | 58.0 | 46.5 | 48.6 | 53.9 | top |  |
| 20 | Death's Clutch (14503) | 44.4 |  |  |  | 44.4 | 58.0 | 43.1 | 51.1 | 55.6 | top |  |
| 22 | Sunken Spaulders (278442) | 47.9 |  |  |  | 47.9 | 55.6 | 43.4 | 47.2 | 50.5 | top |  |
| 23 | Mantle of Malignant Ascension (279482) | 46.7 |  |  |  | 46.7 | 54.5 | 42.5 | 46.5 | 48.8 | top |  |
| 25 | Feralheart Spaulders (226778) | 42.2 |  |  | 1.6 | 43.8 | 53.7 | 38.2 | 51.3 | 52.6 | top |  |
| 26 | Flamescarred Shoulders (18374) | 40.6 |  |  |  | 40.6 | 53.3 | 44.1 | 45.6 | 49.7 | top |  |
| 27 | Grovekeeper Shoulderpads (280999) | 45.6 |  |  | 0.2 | 45.7 | 52.3 | 45.8 | 48.3 | 47.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 42.9 |  |  |  | 42.9 | 45.0 | 42.7 | 47.6 | 43.7 | guide |  |
| 29 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 40.4 |  |  |  | 40.4 | 51.0 | 43.9 | 46.6 | 48.2 | top |  |
| 30 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 43.0 |  |  |  | 43.0 | 48.0 | 43.6 | 49.6 | 44.1 | top |  |
| 31 | Supreme Shoulders of the Champion (15441, suffix 990458) | 43.0 |  |  |  | 43.0 | 48.0 | 43.6 | 49.6 | 44.1 | top |  |
| 34 | Grovekeeper Pauldrons (280976) | 46.1 |  |  |  | 46.1 | 48.2 | 44.6 | 49.0 | 47.2 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Grovekeeper Shoulderpads (273886) | 39.9 |  |  | 0.2 | 40.1 | 46.4 | 40.4 | 42.3 | 41.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 43 | Defias Enforcer's Shoulderpads (276741) | 40.9 |  |  |  | 40.9 | 45.8 | 38.4 | 42.7 | 41.8 | unvalued: set not in the sim |  |
| 48 | Grovekeeper Pauldrons (273894) | 40.5 |  |  |  | 40.5 | 42.3 | 39.1 | 43.0 | 41.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Feralheart Mantle (226785) | 37.4 |  |  | 1.6 | 39.0 | 40.8 | 37.7 | 40.8 | 40.0 | set partner |  |
| 61 | Wildheart Spaulders (16718) | 33.1 |  |  | 2.9 | 36.0 | 37.5 | 34.6 | 36.6 | 37.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mantle (16701) | 24.8 |  |  | 1.6 | 26.4 | 27.3 | 25.2 | 27.3 | 27.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Mantle (16689) | 18.1 |  |  | 1.6 | 19.7 | 20.4 | 18.4 | 18.4 | 21.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Mantle (16695) | 16.4 |  |  | 1.6 | 18.0 | 18.6 | 16.8 | 16.5 | 19.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 11.6 |  |  |  | 11.6 | 12.3 | 11.4 | 12.4 | 11.4 | unvalued: set not in the sim |  |

## back (27 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 31.3 |  |  |  | 31.3 | 59.6 | 38.3 | 52.3 | 45.8 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 30.4 |  |  |  | 30.4 | 53.9 | 29.3 | 43.5 | 51.2 | top, guide |  |
| 3 | Regent's Veil (278550) | 39.4 |  |  |  | 39.4 | 51.8 | 35.8 | 51.7 | 48.9 | top |  |
| 4 | Cloak of the Unerring (278412) | 34.3 |  |  |  | 34.3 | 48.6 | 30.9 | 43.0 | 46.7 | top |  |
| 5 | Shifting Cloak (18511) | 24.9 |  |  |  | 24.9 | 47.0 | 32.2 | 31.4 | 36.9 | top |  |
| 6 | Eskhandar's Pelt (18204) | 31.1 |  |  | 0.3 | 31.3 | 46.3 | 23.6 | 36.8 | 40.7 | top |  |
| 7 | Stalwart Cloak (272415) | 30.1 |  |  |  | 30.1 | 39.4 | 25.9 | 38.7 | 38.8 | top, guide |  |
| 8 | Drape of the Black Thorn (278215) | 30.9 |  |  |  | 30.9 | 38.0 | 27.3 | 31.0 | 32.5 | top |  |
| 9 | Chromatic Cloak (18509) | 24.9 |  |  |  | 24.9 | 35.8 | 22.7 | 25.6 | 28.9 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 27.2 |  |  |  | 27.2 | 35.7 | 29.0 | 29.7 | 34.5 | top |  |
| 11 | Howler's Furs (272414) | 26.4 |  |  |  | 26.4 | 35.7 | 21.2 | 33.2 | 34.7 | top, guide |  |
| 12 | Redoubt Cloak (18495) | 27.0 |  |  |  | 27.0 | 33.0 | 29.4 | 35.4 | 28.8 | top, guide |  |
| 13 | Decayer's Drape (278270) | 21.7 |  |  |  | 21.7 | 35.2 | 18.7 | 29.5 | 30.3 | top |  |
| 14 | Astral Veil (278539) | 25.1 |  |  |  | 25.1 | 34.9 | 19.5 | 32.2 | 34.8 | top |  |
| 15 | Fel Cape (279269) | 27.7 |  |  |  | 27.7 | 34.5 | 24.5 | 28.9 | 29.3 | top |  |
| 16 | Phantom Commander Cloak (278259) | 18.0 |  |  |  | 18.0 | 34.2 | 24.2 | 23.0 | 31.0 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 27.4 |  |  |  | 27.4 | 34.0 | 29.4 | 31.4 | 32.6 | top, guide |  |
| 18 | Drape of the Black March (278917) | 24.2 |  |  |  | 24.2 | 33.6 | 19.6 | 22.4 | 26.2 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 20.7 |  |  |  | 20.7 | 32.2 | 24.8 | 25.8 | 30.0 | top |  |
| 20 | Pale Moon Cloak (18734) | 27.3 |  |  |  | 27.3 | 32.0 | 24.8 | 31.4 | 30.3 | top |  |
| 21 | Predator's Shroud (287044) | 24.6 |  |  |  | 24.6 | 31.7 | 26.5 | 28.8 | 30.3 | top |  |
| 22 | Bloodmoon Cloak (12967) | 25.5 |  |  |  | 25.5 | 28.8 | 26.7 | 31.5 | 27.2 | top |  |
| 23 | Cloak of the Honor Guard (20073) | 26.4 |  |  |  | 26.4 | 31.1 | 26.9 | 28.9 | 29.8 | top |  |
| 24 | The Emperor's New Cape (11930) | 24.1 |  |  |  | 24.1 | 30.5 | 25.8 | 28.8 | 29.3 | top |  |
| 25 | Cloak of the Tidemistress (276737) | 23.8 |  |  |  | 23.8 | 28.8 | 21.6 | 29.2 | 28.4 | top |  |
| 28 | Phantasmal Cloak (18689) | 25.6 |  |  |  | 25.6 | 26.9 | 25.3 | 27.3 | 26.2 | top |  |
| 43 | Cloak of Warding (18413) | 20.1 |  |  |  | 20.1 | 24.5 | 23.3 | 24.8 | 21.3 | guide |  |

## chest (37 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 64.0 |  |  |  | 64.0 | 123.4 | 68.5 | 95.0 | 109.9 | top |  |
| 2 | Grovekeeper Armor (280988) | 85.0 |  |  | 17.9 | 102.9 | 121.2 | 107.9 | 118.4 | 112.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Tunic of the Restless (278449) | 77.4 |  |  |  | 77.4 | 113.1 | 78.8 | 97.3 | 105.8 | top |  |
| 4 | Vest of the Lightless Sky (278509) | 77.1 |  |  |  | 77.1 | 109.4 | 72.1 | 87.1 | 97.1 | top |  |
| 5 | Dreambound Husk (278429) | 85.4 |  |  |  | 85.4 | 107.0 | 91.8 | 101.6 | 95.5 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 74.2 |  |  |  | 74.2 | 105.2 | 76.3 | 90.2 | 99.1 | top |  |
| 7 | Dawn Armor (252483) | 56.7 |  |  |  | 56.7 | 97.7 | 59.5 | 70.2 | 86.2 | top |  |
| 8 | Feralheart Armor (226804) | 80.3 |  |  | 1.6 | 81.9 | 97.3 | 86.3 | 94.2 | 90.7 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 77.1 |  |  |  | 77.1 | 95.4 | 80.7 | 84.9 | 90.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Shadowcraft Tunic (16721) | 57.2 |  |  | 2.9 | 60.1 | 86.6 | 63.0 | 74.1 | 81.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 65.4 |  |  | 1.6 | 67.0 | 85.8 | 66.5 | 70.5 | 77.6 | top |  |
| 12 | Grovekeeper Vest (281000) | 70.4 |  |  | 0.2 | 70.6 | 84.0 | 62.8 | 81.9 | 82.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Timbermaw Tunic (252484) | 58.5 |  |  |  | 58.5 | 79.5 | 59.2 | 60.6 | 69.3 | top, guide |  |
| 14 | Songbird Blouse (13378) | 64.6 |  |  |  | 64.6 | 79.4 | 68.8 | 76.9 | 72.2 | top, guide |  |
| 15 | Demonhide Harness (278608) | 66.7 |  |  |  | 66.7 | 75.4 | 62.1 | 69.3 | 68.9 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 52.5 |  |  |  | 52.5 | 72.3 | 58.9 | 62.1 | 67.2 | top |  |
| 17 | Tombstone Breastplate (13944) | 57.8 |  |  |  | 57.8 | 72.0 | 51.3 | 57.4 | 60.0 | top |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 59.7 |  |  |  | 59.7 | 66.9 | 60.8 | 69.2 | 61.4 | top |  |
| 18 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 53.9 |  |  |  | 53.9 | 69.1 | 58.2 | 62.8 | 65.1 | top |  |
| 19 | Supreme Breastplate of the Champion (15442, suffix 990595) | 59.7 |  |  |  | 59.7 | 66.9 | 60.8 | 69.2 | 61.4 | top |  |
| 19 | Supreme Breastplate of the Monkey (15442, suffix 638) | 53.9 |  |  |  | 53.9 | 69.1 | 58.2 | 62.8 | 65.1 | top |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 58.1 |  |  |  | 58.1 | 65.2 | 59.2 | 67.5 | 59.7 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 53.5 |  |  |  | 53.5 | 68.7 | 57.8 | 62.3 | 64.7 | top |  |
| 21 | Defias Enforcer's Chest (287020) | 51.3 |  |  |  | 51.3 | 68.6 | 56.2 | 58.6 | 63.9 | unvalued: set not in the sim |  |
| 22 | Stormshroud Armor (15056) | 45.2 |  |  |  | 45.2 | 68.5 | 42.3 | 44.8 | 49.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 24 | Grovekeeper Chestguard (280974) | 64.0 |  |  |  | 64.0 | 66.8 | 61.7 | 67.6 | 65.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 25 | Nightshade Tunic of the Champion (10220, suffix 990575) | 57.5 |  |  |  | 57.5 | 64.6 | 58.6 | 66.8 | 59.1 | top |  |
| 26 | Grand Breastplate of the Champion (15195, suffix 990575) | 57.1 |  |  |  | 57.1 | 64.2 | 58.2 | 66.4 | 58.7 | top |  |
| 27 | Cadaverous Armor (14637) | 55.3 |  |  | 2.8 | 58.1 | 66.1 | 57.8 | 61.0 | 59.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 36 | Feralheart Embrace (226783) | 56.7 |  |  | 1.6 | 58.3 | 61.0 | 57.7 | 61.2 | 59.9 | top |  |
| 38 | Feralheart Vest (226776) | 50.7 |  |  | 1.6 | 52.3 | 60.2 | 52.6 | 55.2 | 54.2 | set partner |  |
| 58 | Wildheart Vest (16706) | 46.3 |  |  | 2.9 | 49.2 | 51.3 | 47.3 | 50.7 | 50.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Robe (16700) | 34.5 |  |  | 1.6 | 36.1 | 40.2 | 35.4 | 37.5 | 38.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Robe (16690) | 29.0 |  |  | 1.6 | 30.6 | 31.7 | 28.9 | 30.4 | 32.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | The Postmaster's Tunic (13388) | 28.6 |  |  | 0.1 | 28.6 | 29.7 | 27.1 | 29.0 | 30.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 137 | Magister's Robes (16688) | 25.7 |  |  | 1.6 | 27.3 | 28.2 | 25.6 | 25.9 | 29.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 15.4 |  |  |  | 15.4 | 16.3 | 15.1 | 16.4 | 15.2 | unvalued: set not in the sim |  |

## wrist (32 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 40.5 |  |  |  | 40.5 | 66.9 | 38.7 | 55.6 | 63.5 | top, current | yes |
| 2 | Destructive Bindings (278948) | 40.2 |  |  |  | 40.2 | 66.9 | 39.2 | 56.7 | 61.8 | top |  |
| 3 | Astral Bindings (278300) | 42.4 |  |  |  | 42.4 | 60.9 | 46.5 | 58.2 | 51.3 | top |  |
| 4 | Stillwind's Bindings (278502) | 38.1 |  |  |  | 38.1 | 57.8 | 37.4 | 49.7 | 54.8 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 32.9 |  |  |  | 32.9 | 47.2 | 37.4 | 38.4 | 43.8 | top |  |
| 6 | Blackmist Armguards (12966) | 36.1 |  |  |  | 36.1 | 46.5 | 30.7 | 44.9 | 44.6 | top, guide |  |
| 7 | Bands of the Abyss (278435) | 31.9 |  |  |  | 31.9 | 44.8 | 35.9 | 37.2 | 41.7 | top |  |
| 8 | Feralheart Wristguards (226796) | 35.8 |  |  | 1.6 | 37.4 | 44.6 | 39.2 | 43.8 | 41.3 | top, guide |  |
| 9 | Magistrate's Cuffs (18726) | 32.6 |  |  |  | 32.6 | 38.9 | 34.9 | 41.4 | 34.3 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 28.6 |  |  |  | 28.6 | 41.4 | 32.6 | 33.5 | 38.4 | top |  |
| 11 | Dreamsap Wristguards (278542) | 29.6 |  |  |  | 29.6 | 38.8 | 24.3 | 36.1 | 38.2 | top |  |
| 12 | Yeti Hide Bracers (19113) | 31.8 |  |  |  | 31.8 | 38.7 | 33.3 | 36.2 | 36.8 | top |  |
| 13 | Shadowcraft Bracers (16710) | 23.9 |  |  | 2.9 | 26.8 | 37.9 | 30.6 | 31.8 | 35.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Malefic Bracers (18700) | 30.9 |  |  |  | 30.9 | 37.7 | 32.8 | 37.1 | 35.2 | top, guide |  |
| 15 | Bracers of the Eclipse (18375) | 29.5 |  |  |  | 29.5 | 37.7 | 31.4 | 33.2 | 35.5 | top |  |
| 16 | Feralheart Bands (226788) | 29.2 |  |  | 1.6 | 30.9 | 37.6 | 31.9 | 33.0 | 36.2 | top |  |
| 17 | Wristguards of Renown (22204) | 29.1 |  |  |  | 29.1 | 37.3 | 31.1 | 33.1 | 35.1 | top |  |
| 18 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 24.1 |  |  |  | 24.1 | 34.3 | 27.5 | 28.4 | 32.0 | top |  |
| 19 | Darkwater Bracers of Stamina (10800, suffix 287) | 28.2 |  |  |  | 28.2 | 30.2 | 27.3 | 31.7 | 28.8 | top |  |
| 19 | Darkwater Bracers of the Monkey (10800, suffix 609) | 25.7 |  |  |  | 25.7 | 34.2 | 27.7 | 30.2 | 31.7 | top |  |
| 19 | Darkwater Bracers of the Monkey (10800, suffix 610) | 26.3 |  |  |  | 26.3 | 34.2 | 28.0 | 30.8 | 31.7 | top |  |
| 20 | Deepfury Bracers (13120) | 22.5 |  |  |  | 22.5 | 33.6 | 26.2 | 26.8 | 31.0 | top |  |
| 21 | Black Court Bindings (279047) | 24.0 |  |  |  | 24.0 | 33.1 | 19.2 | 31.9 | 32.3 | top |  |
| 22 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 27.4 |  |  |  | 27.4 | 30.8 | 27.9 | 32.0 | 28.3 | top |  |
| 23 | Mighty Armsplints of the Champion (10147, suffix 990421) | 27.2 |  |  |  | 27.2 | 30.6 | 27.8 | 31.8 | 28.1 | top |  |
| 27 | Tattered Explorer's Cuffs (287039) | 28.7 |  |  |  | 28.7 | 30.2 | 27.9 | 31.3 | 29.1 | top |  |
| 48 | Feralheart Wraps (226775) | 22.6 |  |  | 1.6 | 24.2 | 25.2 | 23.3 | 25.0 | 25.0 | set partner |  |
| 49 | Feralheart Bindings (226782) | 22.6 |  |  | 1.6 | 24.2 | 25.2 | 23.3 | 25.2 | 24.9 | set partner |  |
| 65 | Wildheart Bracers (16714) | 16.2 |  |  | 2.9 | 19.1 | 19.9 | 18.0 | 17.6 | 19.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Dreadmist Bracers (16703) | 15.5 |  |  | 1.6 | 17.2 | 17.7 | 16.3 | 17.6 | 18.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 11.9 |  |  | 1.6 | 13.5 | 15.8 | 13.4 | 13.2 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Devout Bracers (16697) | 13.0 |  |  | 1.6 | 14.6 | 15.1 | 13.9 | 15.0 | 15.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (37 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 60.4 |  |  | 17.9 | 78.2 | 102.4 | 83.7 | 99.0 | 89.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Talons of the Iron Raven (279503) | 57.0 |  |  |  | 57.0 | 98.9 | 67.3 | 84.2 | 80.3 | top |  |
| 3 | Gloves of Bitter Service (278464) | 61.8 |  |  |  | 61.8 | 91.6 | 62.2 | 85.8 | 79.3 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 51.8 |  |  | 17.9 | 69.7 | 89.4 | 74.0 | 86.6 | 78.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Mooncrusher Handguards (278924) | 62.5 |  |  |  | 62.5 | 86.2 | 68.0 | 82.5 | 73.6 | top |  |
| 6 | Gloves of Stolen Divinity (280209) | 51.6 |  |  |  | 51.6 | 74.5 | 54.0 | 56.9 | 65.3 | top |  |
| 7 | Feralheart Grips (226802) | 49.6 |  |  | 1.6 | 51.3 | 73.0 | 58.0 | 62.5 | 59.1 | top, guide |  |
| 8 | Godhunter Grips (278390) | 53.2 |  |  |  | 53.2 | 72.5 | 54.9 | 62.8 | 68.3 | top |  |
| 9 | Songwood Grasps (278941) | 45.9 |  |  |  | 45.9 | 70.9 | 37.9 | 63.9 | 67.7 | top |  |
| 10 | Theramore Gloves (271948) | 48.2 |  |  |  | 48.2 | 68.6 | 54.7 | 56.9 | 63.9 | top |  |
| 11 | Grovekeeper Mitts (280997) | 51.2 |  |  |  | 51.2 | 64.1 | 53.8 | 56.3 | 61.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Quickdraw Gloves (18377) | 42.4 |  |  |  | 42.4 | 59.5 | 47.9 | 51.5 | 50.1 | top |  |
| 13 | Theramore Gloves (271949) | 41.3 |  |  |  | 41.3 | 58.7 | 46.8 | 48.6 | 54.6 | top |  |
| 14 | Vaelorian's Clutches (278264) | 41.8 |  |  |  | 41.8 | 57.7 | 46.7 | 47.9 | 53.7 | top |  |
| 15 | Plaguebat Fur Gloves (18744) | 42.1 |  |  |  | 42.1 | 56.5 | 46.3 | 51.8 | 50.7 | top |  |
| 16 | Grovekeeper Mitts (273889) | 44.8 |  |  |  | 44.8 | 56.2 | 47.1 | 49.4 | 53.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Grovekeeper Handguards (280965) | 46.1 |  |  |  | 46.1 | 53.6 | 41.9 | 46.5 | 48.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 18 | Slaghide Gauntlets of the Bear (13258, suffix 1219) | 43.6 |  |  |  | 43.6 | 45.9 | 43.2 | 46.7 | 44.3 | top, guide |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 42.0 |  |  |  | 42.0 | 53.3 | 46.0 | 48.6 | 50.6 | top |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 41.4 |  |  |  | 41.4 | 53.3 | 45.7 | 48.1 | 50.5 | top |  |
| 19 | Timbermaw Brawlers (19049) | 40.4 |  |  |  | 40.4 | 51.9 | 43.0 | 44.7 | 48.5 | top |  |
| 20 | Devilsaur Gauntlets (15063) | 37.3 |  |  | 5.6 | 42.9 | 50.4 | 39.2 | 42.9 | 44.1 | top |  |
| 21 | Shadowcraft Gloves (16712) | 36.3 |  |  | 2.9 | 39.2 | 50.4 | 42.2 | 44.4 | 47.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Feralheart Fists (226793) | 37.6 |  |  | 1.6 | 39.2 | 49.1 | 41.2 | 42.5 | 46.9 | set partner |  |
| 25 | Grovekeeper Handguards (273893) | 41.0 |  |  |  | 41.0 | 48.3 | 37.1 | 41.3 | 43.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 26 | Rothide Handguards (278430) | 45.1 |  |  |  | 45.1 | 48.1 | 43.1 | 48.2 | 46.6 | top |  |
| 29 | Stormshroud Gloves (21278) | 31.6 |  |  |  | 31.6 | 46.8 | 24.2 | 36.8 | 40.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 30 | Hivethrasher's Claws (275613) | 40.3 |  |  |  | 40.3 | 46.7 | 41.4 | 46.3 | 44.8 | top |  |
| 36 | Grovekeeper Grips (281003) | 41.9 |  |  | 0.2 | 42.0 | 43.8 | 40.5 | 44.4 | 43.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 40 | Cadaverous Gloves (14640) | 37.9 |  |  | 2.8 | 40.7 | 42.8 | 39.7 | 42.4 | 41.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 51 | Grovekeeper Grips (273885) | 36.8 |  |  | 0.2 | 37.0 | 38.5 | 35.6 | 39.1 | 38.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 55 | Dreadmist Wraps (16705) | 27.0 |  |  | 1.6 | 28.6 | 37.6 | 23.4 | 35.7 | 37.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Hands (226777) | 31.0 |  |  | 1.6 | 32.6 | 34.0 | 31.4 | 33.9 | 33.6 | set partner |  |
| 70 | Feralheart Gauntlets (226784) | 30.1 |  |  | 1.6 | 31.7 | 33.1 | 30.6 | 33.1 | 32.5 | set partner |  |
| 97 | Wildheart Gloves (16717) | 21.0 |  |  | 2.9 | 23.9 | 25.0 | 23.1 | 24.0 | 24.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Gloves (16684) | 17.3 |  |  | 1.6 | 18.9 | 19.5 | 17.9 | 18.8 | 19.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Gloves (16692) | 17.2 |  |  | 1.6 | 18.8 | 19.5 | 18.0 | 19.3 | 19.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 56.1 |  |  |  | 56.1 | 84.4 | 67.4 | 74.2 | 73.4 | top, current | yes |
| 2 | Lover's Guile (278965) | 53.7 |  |  |  | 53.7 | 79.8 | 53.1 | 68.0 | 75.6 | top |  |
| 3 | Moonsplitter Cord (278308) | 38.4 |  |  |  | 38.4 | 69.6 | 37.2 | 46.4 | 61.4 | top |  |
| 4 | Winterhide Cinch (278616) | 44.9 |  |  |  | 44.9 | 64.9 | 43.3 | 51.8 | 54.3 | top |  |
| 5 | Feralheart Waistguard (226797) | 47.3 |  |  | 1.6 | 48.9 | 62.1 | 53.3 | 59.7 | 55.9 | top, guide |  |
| 6 | Shifter's Belt (272396) | 41.4 |  |  |  | 41.4 | 59.5 | 47.1 | 48.4 | 55.3 | top, guide |  |
| 7 | Vosh'gajin's Strand (13962) | 37.1 |  |  |  | 37.1 | 58.3 | 39.4 | 43.3 | 41.4 | top |  |
| 8 | Feralheart Girdle (226789) | 40.0 |  |  | 1.6 | 41.6 | 55.7 | 39.9 | 48.5 | 53.8 | top, guide |  |
| 9 | Wildkeeper's Cord (278204) | 41.6 |  |  |  | 41.6 | 55.4 | 33.9 | 52.1 | 54.6 | top |  |
| 10 | Veilpiercer Girdle (280070) | 39.3 |  |  |  | 39.3 | 52.7 | 44.6 | 51.2 | 45.8 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 42.0 |  |  |  | 42.0 | 51.9 | 45.4 | 48.6 | 49.6 | top, guide |  |
| 12 | Nagmara's Whipping Belt (11866) | 39.4 |  |  |  | 39.4 | 47.6 | 42.3 | 49.4 | 41.5 | top |  |
| 13 | Frostbite Girdle (14502) | 37.2 |  |  |  | 37.2 | 49.0 | 40.6 | 43.6 | 46.1 | top |  |
| 14 | Might of the Timbermaw (19044) | 37.6 |  |  |  | 37.6 | 48.9 | 40.3 | 41.7 | 45.7 | top |  |
| 15 | Belt of the Trickster (22325) | 32.6 |  |  |  | 32.6 | 48.8 | 38.2 | 39.6 | 45.2 | top |  |
| 16 | Serpentine Sash (13118) | 37.1 |  |  |  | 37.1 | 48.3 | 40.1 | 42.8 | 45.5 | top |  |
| 17 | Highlander's Leather Girdle (20045) | 38.4 |  |  | 2.2 | 40.7 | 48.3 | 37.4 | 40.3 | 42.0 | top |  |
| 18 | Cadaverous Belt (14636) | 38.5 |  |  | 2.8 | 41.4 | 48.3 | 41.6 | 44.1 | 42.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Shadowcraft Belt (16713) | 33.9 |  |  | 2.9 | 36.8 | 47.8 | 39.8 | 41.8 | 45.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Stormpike Leather Girdle (19093) | 38.3 |  |  |  | 38.3 | 46.9 | 40.0 | 43.2 | 44.4 | top |  |
| 21 | Girdle of Beastial Fury (11686) | 39.0 |  |  |  | 39.0 | 45.2 | 40.2 | 45.2 | 40.4 | top |  |
| 22 | Hivethrasher's Girdle (275614) | 38.7 |  |  |  | 38.7 | 45.1 | 39.8 | 44.7 | 43.3 | top, guide |  |
| 23 | Elderwild Waistcord (279252) | 39.8 |  |  |  | 39.8 | 41.7 | 38.9 | 44.6 | 40.5 | top |  |
| 24 | Cloudrunner Girdle (13252) | 32.6 |  |  |  | 32.6 | 43.8 | 36.8 | 36.1 | 40.7 | guide |  |
| 25 | Adventurer's Belt of the Champion (10259, suffix 990374) | 36.5 |  |  |  | 36.5 | 41.1 | 37.2 | 42.7 | 37.7 | top |  |
| 28 | Highlander's Lizardhide Girdle (20046) | 32.8 |  |  | 2.2 | 35.0 | 42.0 | 31.6 | 33.1 | 37.2 | set partner |  |
| 29 | Feralheart Sash (226772) | 33.2 |  |  | 1.6 | 34.8 | 41.9 | 31.0 | 33.8 | 36.8 | set partner |  |
| 52 | Feralheart Cord (226780) | 30.6 |  |  | 1.6 | 32.2 | 33.5 | 31.0 | 33.6 | 33.3 | set partner |  |
| 63 | Wildheart Belt (16716) | 26.3 |  |  | 2.9 | 29.2 | 30.3 | 27.9 | 29.4 | 30.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Belt (16702) | 17.6 |  |  | 1.6 | 19.2 | 20.8 | 18.6 | 19.5 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 14.4 |  |  | 1.6 | 16.0 | 17.3 | 15.1 | 14.6 | 17.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 12.8 |  |  | 1.6 | 14.4 | 14.8 | 13.3 | 12.8 | 15.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (40 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 79.9 |  |  | 17.9 | 97.7 | 119.2 | 104.2 | 113.1 | 110.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dusksong Dungarees (278294) | 72.7 |  |  |  | 72.7 | 116.2 | 79.1 | 91.9 | 98.5 | top |  |
| 3 | Greatbear Legguards (278958) | 77.5 |  |  |  | 77.5 | 111.3 | 86.8 | 102.1 | 96.1 | top, guide |  |
| 4 | Grovekeeper Leggings (273896) | 68.5 |  |  | 17.9 | 86.4 | 104.6 | 91.8 | 99.6 | 96.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Nightsaber Leggings (279488) | 74.0 |  |  |  | 74.0 | 104.0 | 76.2 | 92.2 | 98.7 | top |  |
| 6 | Leggings of the White Summit (278319) | 79.1 |  |  |  | 79.1 | 99.0 | 68.7 | 90.0 | 91.3 | top |  |
| 7 | Sentinel's Leather Pants (22749) | 71.4 |  |  |  | 71.4 | 98.9 | 75.8 | 81.5 | 89.2 | top |  |
| 8 | Leggings of Forgotten Duty (278248) | 75.4 |  |  |  | 75.4 | 95.8 | 80.8 | 95.3 | 82.7 | top |  |
| 9 | Feralheart Legguards (226799) | 73.2 |  |  | 1.6 | 74.8 | 90.7 | 79.3 | 89.7 | 82.6 | top, guide |  |
| 10 | Blademaster Leggings (12963) | 53.1 |  |  |  | 53.1 | 88.9 | 51.1 | 60.8 | 66.2 | top |  |
| 11 | Grovekeeper Kilt (280995) | 70.5 |  |  |  | 70.5 | 84.5 | 72.4 | 76.3 | 81.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Warstrife Leggings (11821) | 61.6 |  |  |  | 61.6 | 83.9 | 68.2 | 74.6 | 69.7 | top, guide |  |
| 13 | Plaguehound Leggings (18736) | 51.3 |  |  |  | 51.3 | 81.7 | 54.6 | 66.3 | 76.3 | top |  |
| 14 | Sentinel's Lizardhide Pants (22750) | 68.0 |  |  |  | 68.0 | 77.9 | 68.7 | 71.4 | 75.8 | top |  |
| 15 | Grovekeeper Kilt (273888) | 62.0 |  |  |  | 62.0 | 74.2 | 63.6 | 67.2 | 71.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Dreadspun Legwraps (278934) | 52.0 |  |  |  | 52.0 | 72.9 | 41.1 | 62.0 | 66.4 | top |  |
| 17 | Leggings of Freedom and Sorrow (270115) | 53.0 |  |  |  | 53.0 | 71.7 | 59.9 | 67.0 | 64.0 | top |  |
| 18 | Shadowcraft Pants (16709) | 48.1 |  |  | 2.9 | 51.0 | 70.0 | 57.2 | 60.1 | 65.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Warbear Woolies (15065) | 53.5 |  |  |  | 53.5 | 68.4 | 56.9 | 59.2 | 64.0 | top, guide |  |
| 20 | Cadaverous Leggings (14638) | 56.2 |  |  | 2.8 | 59.1 | 66.9 | 58.8 | 63.1 | 60.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 21 | Cabochon-Stitched Leggings (278663) | 58.0 |  |  |  | 58.0 | 66.6 | 54.7 | 61.0 | 61.6 | top |  |
| 22 | Feralheart Trousers (226791) | 54.9 |  |  | 1.6 | 56.5 | 65.9 | 57.3 | 60.6 | 63.3 | top |  |
| 23 | Devilsaur Leggings (15062) | 51.9 |  |  | 5.6 | 57.5 | 65.9 | 53.3 | 58.2 | 58.9 | top |  |
| 24 | Crypt Stalker Leggings (13531) | 55.0 |  |  |  | 55.0 | 63.5 | 55.8 | 65.3 | 56.4 | top |  |
| 25 | Unbridled Leggings (18298) | 54.1 |  |  |  | 54.1 | 63.1 | 56.6 | 65.2 | 56.2 | top |  |
| 27 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 53.9 |  |  |  | 53.9 | 60.8 | 55.1 | 63.0 | 55.6 | top |  |
| 28 | Elderwild Pants (279254) | 57.2 |  |  |  | 57.2 | 60.0 | 55.9 | 63.7 | 58.0 | top |  |
| 29 | Defias Enforcer's Legguards (276746) | 36.5 |  |  |  | 36.5 | 63.6 | 39.1 | 47.8 | 58.8 | unvalued: set not in the sim |  |
| 30 | Stormshroud Pants (15057) | 40.2 |  |  |  | 40.2 | 63.2 | 37.4 | 39.4 | 44.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 34 | Grovekeeper Trousers (281001) | 58.6 |  |  | 0.2 | 58.8 | 61.3 | 56.6 | 62.1 | 60.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Grovekeeper Legguards (280971) | 58.6 |  |  |  | 58.6 | 61.1 | 56.4 | 61.9 | 60.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Grovekeeper Trousers (273884) | 50.7 |  |  | 0.2 | 50.9 | 53.1 | 49.0 | 53.7 | 52.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Grovekeeper Legguards (273892) | 50.7 |  |  |  | 50.7 | 52.9 | 48.8 | 53.6 | 52.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Wildheart Kilt (16719) | 46.3 |  |  | 2.9 | 49.2 | 51.5 | 47.3 | 50.7 | 50.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Feralheart Pants (226787) | 44.7 |  |  | 1.6 | 46.3 | 48.4 | 44.7 | 48.5 | 47.6 | set partner |  |
| 74 | Feralheart Kilt (226779) | 43.1 |  |  | 1.6 | 44.7 | 46.7 | 43.1 | 46.6 | 45.8 | set partner |  |
| 95 | Magister's Leggings (16687) | 30.5 |  |  | 1.6 | 32.1 | 40.4 | 26.9 | 37.9 | 40.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Dreadmist Leggings (16699) | 27.9 |  |  | 1.6 | 29.5 | 30.6 | 28.3 | 30.9 | 30.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Skirt (16694) | 25.4 |  |  | 1.6 | 27.0 | 28.0 | 25.8 | 27.8 | 28.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Trousers (13389) | 25.5 |  |  | 0.1 | 25.6 | 26.5 | 24.1 | 25.6 | 27.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 64.6 |  |  | 17.9 | 82.4 | 97.5 | 80.7 | 97.7 | 90.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 69.5 |  |  |  | 69.5 | 88.0 | 66.0 | 87.6 | 81.4 | top, current |  |
| 3 | Grovekeeper Treads (273899) | 56.4 |  |  | 17.9 | 74.3 | 87.5 | 72.8 | 87.6 | 81.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 52.6 |  |  |  | 52.6 | 77.9 | 56.4 | 60.1 | 68.7 | top |  |
| 5 | Foreststalker Treads (278480) | 53.8 |  |  |  | 53.8 | 75.9 | 56.1 | 60.8 | 67.2 | top |  |
| 6 | Drudge Boots (21532) | 60.2 |  |  |  | 60.2 | 74.3 | 63.5 | 68.6 | 70.2 | top |  |
| 7 | Summitrider Footpads (278274) | 54.7 |  |  |  | 54.7 | 72.2 | 44.8 | 68.1 | 71.2 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 48.4 |  |  |  | 48.4 | 70.7 | 56.0 | 58.2 | 65.5 | top |  |
| 9 | Grovekeeper Sandals (280996) | 53.8 |  |  |  | 53.8 | 70.3 | 58.0 | 60.7 | 66.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Ash Covered Boots (18716) | 44.4 |  |  |  | 44.4 | 66.9 | 51.5 | 54.1 | 54.7 | top, guide |  |
| 11 | Feralheart Treads (226803) | 55.8 |  |  | 1.6 | 57.4 | 66.9 | 59.2 | 66.2 | 62.8 | top, guide |  |
| 12 | Grovewalker Treads (278211) | 41.6 |  |  |  | 41.6 | 65.1 | 42.1 | 52.5 | 60.6 | top |  |
| 13 | Grovekeeper Sandals (273891) | 47.0 |  |  |  | 47.0 | 61.2 | 50.6 | 53.0 | 57.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Grovekeeper Stompers (281002) | 49.2 |  |  | 0.2 | 49.3 | 59.4 | 43.4 | 57.7 | 58.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Shadowcraft Boots (16711) | 37.6 |  |  | 2.9 | 40.5 | 58.7 | 44.5 | 49.3 | 54.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Highlander's Leather Boots (20052) | 46.1 |  |  | 2.2 | 48.4 | 58.6 | 51.1 | 54.5 | 55.8 | top |  |
| 17 | Boots of Ferocity (22472) | 45.9 |  |  |  | 45.9 | 58.4 | 49.8 | 55.3 | 52.4 | top, guide |  |
| 18 | Dawn Treaders (19052) | 44.9 |  |  |  | 44.9 | 56.4 | 47.7 | 51.4 | 53.4 | top |  |
| 19 | Dunestalker's Boots (20715) | 40.8 |  |  |  | 40.8 | 55.6 | 45.2 | 47.2 | 51.8 | top |  |
| 20 | Highlander's Lizardhide Boots (20053) | 45.2 |  |  | 2.2 | 47.4 | 54.9 | 48.7 | 51.6 | 53.1 | top |  |
| 21 | Feralheart Walkers (226794) | 43.7 |  |  | 1.6 | 45.3 | 54.8 | 46.8 | 48.8 | 52.6 | top |  |
| 24 | Cadaverous Walkers (14641) | 46.3 |  |  | 2.8 | 49.2 | 51.5 | 48.2 | 53.3 | 50.0 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 26 | Grovekeeper Stompers (273887) | 43.4 |  |  | 0.2 | 43.5 | 52.5 | 38.3 | 51.0 | 51.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Ravasaur Hide Footpads (279905) | 44.6 |  |  |  | 44.6 | 51.6 | 46.0 | 51.8 | 46.9 | top |  |
| 31 | Rootbinder's Boots (278456) | 46.6 |  |  |  | 46.6 | 48.8 | 45.1 | 50.2 | 47.8 | top |  |
| 43 | Grovekeeper Boots (280967) | 43.7 |  |  |  | 43.7 | 45.5 | 41.8 | 45.0 | 45.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 39.3 |  |  |  | 39.3 | 41.3 | 38.1 | 42.5 | 39.9 | unvalued: set not in the sim |  |
| 60 | Grovekeeper Boots (273895) | 38.4 |  |  |  | 38.4 | 40.0 | 36.8 | 39.6 | 39.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 66 | Feralheart Galoshes (226774) | 34.8 |  |  | 1.6 | 36.4 | 38.0 | 35.0 | 37.5 | 37.5 | set partner |  |
| 67 | Feralheart Sandals (226781) | 34.7 |  |  | 1.6 | 36.3 | 37.9 | 35.0 | 37.9 | 37.3 | set partner |  |
| 74 | Wildheart Boots (16715) | 31.5 |  |  | 2.9 | 34.3 | 35.8 | 33.3 | 36.1 | 35.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Sandals (16704) | 26.0 |  |  | 1.6 | 27.6 | 28.6 | 26.7 | 30.0 | 28.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Treads (13391) | 24.0 |  |  | 0.1 | 24.0 | 24.9 | 22.8 | 24.9 | 25.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 117 | Devout Sandals (16691) | 19.2 |  |  | 1.6 | 20.9 | 21.6 | 20.0 | 21.6 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 17.6 |  |  | 1.6 | 19.2 | 19.9 | 18.2 | 19.1 | 20.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Stormcloth Boots (10039) | 17.4 |  |  |  | 17.4 | 18.2 | 17.0 | 19.6 | 17.7 | unvalued: set not in the sim |  |

## finger (35 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 24.1 |  |  |  | 24.1 | 44.1 | 29.9 | 41.9 | 34.4 | top, guide |  |
| 2 | Gloomrunner's Ring (278426) | 22.7 |  |  |  | 22.7 | 44.1 | 19.5 | 35.8 | 42.6 | top |  |
| 3 | The Uncertain Circle (278945) | 17.0 |  |  |  | 17.0 | 43.1 | 25.0 | 30.5 | 36.1 | top |  |
| 4 | Watcher's Signet of Vigilance (275980) | 21.5 |  |  |  | 21.5 | 41.5 | 27.5 | 38.9 | 31.7 | top |  |
| 5 | Band of Fallen Ambition (280212) | 18.5 |  |  |  | 18.5 | 41.5 | 14.9 | 29.4 | 39.3 | top |  |
| 6 | Ring of Root and Star (278506) | 20.4 |  |  |  | 20.4 | 39.0 | 24.8 | 34.9 | 30.6 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 19.1 |  |  |  | 19.1 | 38.3 | 24.7 | 35.3 | 29.0 | top |  |
| 8 | Nordrassil's Ward (279518) | 27.8 |  |  |  | 27.8 | 34.5 | 31.1 | 36.5 | 30.2 | top, current |  |
| 9 | Don Julio's Band (19325) | 20.7 |  |  |  | 20.7 | 35.1 | 13.3 | 25.6 | 30.2 | top, guide |  |
| 10 | Band of the Better Half (284716) | 17.4 |  |  |  | 17.4 | 34.7 | 20.1 | 28.2 | 27.5 | top |  |
| 11 | Ring of Last Light (278311) | 21.6 |  |  |  | 21.6 | 34.5 | 14.9 | 25.1 | 29.5 | top |  |
| 12 | Cutthroat's Signet (272408) | 16.0 |  |  |  | 16.0 | 33.8 | 15.3 | 25.6 | 32.2 | top, current |  |
| 13 | Warden's Signet of Ferocity (275981) | 24.3 |  |  |  | 24.3 | 33.3 | 19.0 | 31.4 | 33.1 | top |  |
| 14 | Initiate's Signet of Vigilance (275971) | 14.9 |  |  |  | 14.9 | 33.3 | 20.2 | 29.8 | 24.5 | top |  |
| 15 | Watcher's Signet of Ferocity (275976) | 21.8 |  |  |  | 21.8 | 30.7 | 16.6 | 28.7 | 30.4 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 19.1 |  |  |  | 19.1 | 27.8 | 14.0 | 25.8 | 27.6 | top |  |
| 17 | Drakeclaw Band of Eluding (10795, suffix 1769) | 9.3 |  |  |  | 9.3 | 27.5 | 16.2 | 15.3 | 16.8 | top |  |
| 17 | Drakeclaw Band of the Monkey (10795, suffix 610) | 13.8 |  |  |  | 13.8 | 23.1 | 17.8 | 20.3 | 20.1 | top |  |
| 18 | Basaltus' Seal (278269) | 20.6 |  |  |  | 20.6 | 25.6 | 22.5 | 27.1 | 22.4 | top |  |
| 19 | Signet of Darkhallow (278981) | 14.0 |  |  |  | 14.0 | 26.7 | 9.3 | 21.1 | 24.8 | top |  |
| 20 | Ring of Awareness (272409) | 18.3 |  |  |  | 18.3 | 25.3 | 21.6 | 26.5 | 20.4 | top, guide |  |
| 21 | Initiate's Signet of Ferocity (275968) | 17.5 |  |  |  | 17.5 | 26.2 | 12.6 | 24.2 | 26.0 | top |  |
| 22 | Myrmidon's Signet (2246) | 20.2 |  |  |  | 20.2 | 25.7 | 21.4 | 23.6 | 25.0 | top |  |
| 23 | Ezra's Seal of Authenticity (276396) | 17.9 |  |  |  | 17.9 | 25.6 | 20.0 | 22.2 | 20.1 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 18.1 |  |  |  | 18.1 | 23.7 | 20.5 | 25.0 | 19.9 | top, guide |  |
| 25 | Band of the Bound Wyrm (278395) | 14.0 |  |  |  | 14.0 | 24.9 | 8.2 | 22.7 | 24.8 | top |  |
| 26 | Venomvessel Ring (280015) | 15.4 |  |  |  | 15.4 | 24.7 | 10.3 | 23.4 | 24.7 | top |  |
| 29 | Naglering (11669) | 14.9 | 2.3 |  |  | 17.2 | 21.2 | 19.6 | 22.8 | 18.7 | top, guide |  |
| 36 | Purified Loop (278927) | 15.7 |  |  |  | 15.7 | 20.3 | 17.5 | 21.3 | 17.8 | top |  |
| 37 | Band of Flesh (13373) | 18.3 |  |  |  | 18.3 | 21.0 | 18.8 | 21.0 | 20.8 | top, guide |  |
| 38 | Ring of Demonic Potency (18315) | 13.8 |  |  |  | 13.8 | 19.2 | 16.5 | 20.8 | 15.5 | guide |  |
| 50 | Ouroboros Ring (260216) | 18.0 |  |  |  | 18.0 | 18.7 | 18.2 | 19.7 | 18.8 | top, guide |  |
| 79 | Ring of Protection (15855) | 14.2 |  |  |  | 14.2 | 14.7 | 15.1 | 15.7 | 14.9 | guide |  |
| 141 | The Postmaster's Seal (13392) | 5.1 |  |  | 0.1 | 5.1 | 5.2 | 4.8 | 5.6 | 5.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 59.1 |  |  | 59.1 | 59.1 | 59.1 | 59.1 | 59.1 | top, current |  |
| 2 | Cannonball Runner (13382) | 2.8 | 47.4 |  |  | 50.2 | 54.2 | 48.0 | 53.0 | 54.2 | top, guide |  |
| 3 | Everlook Pathcarver (274759) | 3.0 | 39.3 |  |  | 42.3 | 42.2 | 42.2 | 42.9 | 42.1 | top |  |
| 4 | Infernal Lasso (219345) | 0.0 | 36.9 |  |  | 36.9 | 36.9 | 36.9 | 36.9 | 36.9 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 2.1 | 17.2 |  |  | 19.3 | 34.4 | 22.5 | 28.7 | 28.1 | top, guide |  |
| 6 | Darkmoon Card: Heroism (19287) | 0.0 | 32.0 |  |  | 32.0 | 32.0 | 32.0 | 32.0 | 32.0 | top, current |  |
| 7 | Everlook Delivery Bot (274760) | 0.0 | 30.9 |  |  | 30.9 | 30.9 | 30.9 | 30.9 | 30.9 | top |  |
| 8 | Smokey's Lighter (13171) | 0.0 | 28.2 |  |  | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | top |  |
| 9 | Stormpike Insignia Rank 6 (17904) | 8.4 |  |  |  | 8.4 | 28.2 | 14.2 | 10.9 | 12.8 | top, unvalued: unmodelled use |  |
| 10 | Vigilance Charm (18370) | 3.7 | 23.3 |  |  | 27.0 | 27.3 | 26.7 | 26.5 | 27.1 | top, guide |  |
| 11 | Seed of Eternity (278208) | 16.1 |  |  |  | 16.1 | 23.6 | 20.1 | 25.5 | 18.3 | top |  |
| 12 | Blackhand's Breadth (13965) | 4.3 | 13.6 |  |  | 17.9 | 23.6 | 15.3 | 15.9 | 18.9 | top |  |
| 13 | The Hanging Thread (278939) | 18.6 |  |  |  | 18.6 | 21.0 | 17.2 | 20.1 | 19.4 | top |  |
| 14 | Defender's Grip Stabilizer (272440) | 10.0 |  |  |  | 10.0 | 19.4 | 15.4 | 20.2 | 12.3 | top, current |  |
| 15 | The Lion Horn of Stormwind (14557) | 6.1 | 5.4 |  |  | 11.6 | 17.4 | 14.9 | 17.8 | 13.0 | top, guide |  |
| 16 | Eye of the Beast (13968) | 4.3 | 7.5 |  |  | 11.8 | 17.5 | 9.1 | 9.8 | 12.7 | top |  |
| 17 | Right Tusk of Umbrinoth (280573) | 2.1 |  |  |  | 2.1 | 17.2 | 5.4 | 11.5 | 10.9 | top |  |
| 18 | Prism of Duality (278304) | 6.7 |  |  |  | 6.7 | 16.5 | 1.5 | 13.5 | 16.3 | top |  |
| 19 | Linken's Boomerang (11905) | 0.0 | 15.4 |  |  | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | top |  |
| 20 | Left Tusk of Umbrinoth (278990) | 6.2 |  |  |  | 6.2 | 15.1 | 1.4 | 12.4 | 15.0 | top |  |
| 21 | Onyxia Blood Talisman (18406) | 3.3 |  |  |  | 3.3 | 15.1 | 9.5 | 9.3 | 9.9 | top |  |
| 22 | Smolderweb's Eye (13213) | 6.4 |  |  |  | 6.4 | 14.5 | 2.0 | 12.2 | 14.3 | top |  |
| 24 | Mark of Tyranny (13966) | 4.2 |  |  |  | 4.2 | 14.1 | 7.1 | 5.5 | 6.4 | guide |  |
| 25 | Stormpike Insignia Rank 3 (17901) | 4.2 |  |  |  | 4.2 | 14.1 | 7.1 | 5.5 | 6.4 | unvalued: unmodelled use |  |
| 26 | Stormpike Insignia Rank 4 (17902) | 4.2 |  |  |  | 4.2 | 14.1 | 7.1 | 5.5 | 6.4 | unvalued: unmodelled use |  |
| 27 | Stormpike Insignia Rank 5 (17903) | 4.2 |  |  |  | 4.2 | 14.1 | 7.1 | 5.5 | 6.4 | unvalued: unmodelled use |  |
| 28 | Arena Grand Master (19024) | 4.2 |  |  |  | 4.2 | 14.1 | 7.1 | 5.5 | 6.4 | unvalued: unmodelled use |  |
| 30 | Cleansed Vilebranch Medallion (270275) | 6.4 |  |  |  | 6.4 | 12.2 | 3.1 | 10.0 | 12.0 | guide |  |
| 31 | Talisman of Arathor (20071) | 10.1 |  |  |  | 10.1 | 10.5 | 9.8 | 12.0 | 10.6 | top, unvalued: unmodelled use |  |
| 32 | Volunteer's Lucky Seal (271906) | 9.8 |  |  |  | 9.8 | 11.6 | 10.2 | 11.9 | 11.5 | top |  |
| 33 | Second Wind (11819) | 0.0 | 11.8 |  |  | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | top |  |
| 34 | Talisman of Arathor (21117) | 8.4 |  |  |  | 8.4 | 8.7 | 8.2 | 10.0 | 8.9 | unvalued: unmodelled use |  |
| 39 | Hand of Justice (11815) | 2.1 | 6.7 |  |  | 8.8 | 9.0 | 8.6 | 8.5 | 8.9 | top, guide |  |
| 40 | Ultra-Flash Shadow Reflector (18639) | 6.6 |  |  |  | 6.6 | 9.0 | 5.8 | 7.6 | 6.9 | unvalued: unmodelled use |  |
| 44 | Mark of the Chosen (17774) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | guide |  |
| 48 | Force of Will (11810) | 3.1 | 0.1 |  |  | 3.1 | 6.0 | 4.8 | 6.3 | 3.9 | guide |  |
| 49 | Heart of Wyrmthalak (22321) | -1.4 | 4.5 |  |  | 3.0 | 6.1 | 4.5 | 2.9 | 5.7 | guide |  |
| 50 | Darkmoon Card: Maelstrom (19289) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | guide |  |
| 53 | Bolt's Charged Eyeball (280032) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | guide |  |
| 54 | Smoking Heart of the Mountain (11811) | 2.6 |  |  |  | 2.6 | 5.0 | 3.0 | 3.0 | 4.1 | guide |  |
| 69 | Hyper-Radiant Flame Reflector (18638) | -2.0 |  |  |  | -2.0 | 2.3 | 0.0 | -2.2 | 1.7 | unvalued: unmodelled use |  |
| 70 | Heart of Noxxion (17744) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.1 | 1.7 | unvalued: unmodelled use |  |
| 74 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 82 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 116 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 117 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.1 | -0.1 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (67 of 915 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 7.2 | 136.3 |  |  | 143.5 | 147.4 | 144.4 | 143.6 | 146.4 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 47.8 |  |  |  | 47.8 | 65.4 | 53.4 | 62.8 | 57.0 | top, top two-hand, current | yes |
| 3 | Tuskblade Halberd (280059) | 22.6 |  |  |  | 22.6 | 60.0 | 32.0 | 45.3 | 47.4 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 40.3 |  |  |  | 40.3 | 46.7 | 41.9 | 49.8 | 42.8 | top, top two-hand |  |
| 5 | Worldspine Maul (278427) | 39.4 |  |  |  | 39.4 | 46.7 | 35.3 | 41.1 | 41.9 | top, top two-hand |  |
| 6 | Sorlandris, Branch of a Thousand Shapes (278477) | 29.0 |  |  |  | 29.0 | 46.6 | 34.3 | 33.6 | 45.0 | top, top two-hand |  |
| 7 | Beastslayer's Trident (279910) | 15.7 |  |  |  | 15.7 | 46.2 | 16.0 | 29.9 | 43.2 | top, top two-hand |  |
| 8 | Drazhuul, Harvester of Empires (278678) | 31.8 |  |  |  | 31.8 | 46.0 | 23.6 | 41.9 | 45.3 | top, top two-hand |  |
| 9 | Impervious Giant (11921) | 28.5 |  |  |  | 28.5 | 45.8 | 20.0 | 34.0 | 38.8 | top, top two-hand, guide |  |
| 10 | Strataspike (278614) | 22.8 |  |  |  | 22.8 | 45.5 | 25.8 | 24.5 | 39.9 | top, top two-hand |  |
| 11 | Soulrip Staff (278229) | 32.4 |  |  |  | 32.4 | 44.4 | 25.6 | 30.1 | 36.7 | top, top two-hand |  |
| 12 | Unyielding Maul (18531) | 31.6 |  |  |  | 31.6 | 40.4 | 37.7 | 42.8 | 34.8 | top, top two-hand, guide |  |
| 13 | Ice Barbed Spear (19106) | 27.1 |  |  |  | 27.1 | 42.2 | 32.1 | 33.6 | 39.9 | top, top two-hand |  |
| 14 | The Unstoppable Force (19323) | 29.6 |  |  |  | 29.6 | 42.0 | 23.3 | 27.2 | 32.3 | top, top two-hand, guide: unmodelled chance on hit |  |
| 15 | Ironbark Staff (20069) | 29.2 |  |  |  | 29.2 | 41.2 | 23.7 | 26.0 | 33.1 | top, top two-hand |  |
| 16 | Legionite Glaive (250619) | 19.1 |  |  |  | 19.1 | 38.7 | 18.4 | 26.5 | 36.3 | top |  |
| 17 | Stormwraith's Talon (278220) | 15.1 |  |  |  | 15.1 | 37.4 | 18.4 | 26.4 | 28.2 | top one-hand, top |  |
| 18 | Thorium Poleaxe (250615) | 19.7 |  |  |  | 19.7 | 37.2 | 26.1 | 25.4 | 34.3 | top |  |
| 19 | Parallax (278671) | 20.7 |  |  |  | 20.7 | 36.6 | 22.1 | 32.0 | 34.8 | top |  |
| 20 | Gallowsbough (278664) | 27.1 |  |  |  | 27.1 | 35.9 | 21.1 | 23.3 | 31.4 | top |  |
| 21 | Bear Poking Stick (274419) | 18.5 |  |  |  | 18.5 | 35.2 | 24.5 | 23.9 | 32.5 | top |  |
| 22 | Hammer of Thundering Hooves (280018) | 27.5 |  |  |  | 27.5 | 34.4 | 23.7 | 26.8 | 29.3 | top |  |
| 23 | Lord Valthalak's Staff of Command (22335) | 23.6 |  |  |  | 23.6 | 32.1 | 17.8 | 29.5 | 33.7 | top |  |
| 24 | Headspike (10799) | 26.1 |  |  |  | 26.1 | 32.1 | 28.2 | 33.5 | 28.2 | top, top two-hand |  |
| 26 | Fierce Mauler of the Champion (15266, suffix 990575) | 25.6 |  |  |  | 25.6 | 30.8 | 27.2 | 32.7 | 27.6 | top |  |
| 27 | Brutehammer of the Champion (15267, suffix 990575) | 25.6 |  |  |  | 25.6 | 30.8 | 27.2 | 32.7 | 27.6 | top, top two-hand |  |
| 29 | Greenhammer (279261) | 17.8 |  |  |  | 17.8 | 31.7 | 15.4 | 26.9 | 30.8 | top one-hand, guide |  |
| 30 | Painbringer of the Champion (15265, suffix 990546) | 22.7 |  |  |  | 22.7 | 27.2 | 24.1 | 28.9 | 24.5 | top |  |
| 32 | Solstice Staff of the Beast (15278, suffix 990542) | 21.8 |  |  |  | 21.8 | 30.0 | 24.2 | 26.5 | 28.9 | top |  |
| 33 | Abysswalker Greathammer (280206) | 31.1 | -2.9 |  |  | 28.2 | 29.7 | 26.7 | 30.5 | 29.4 | top |  |
| 36 | Headmaster's Charge (13937) | 25.3 | -0.6 |  |  | 24.7 | 25.5 | 23.9 | 29.3 | 26.0 | top |  |
| 39 | Secare'alas, Edge of Shattering Skies (278461) | 14.0 | 3.3 |  |  | 17.3 | 28.2 | 11.5 | 26.0 | 28.1 | top one-hand |  |
| 47 | Dreampiercer (278202) | 24.2 |  |  |  | 24.2 | 25.3 | 23.0 | 25.8 | 25.1 | top |  |
| 51 | Dream's Divide (279513) | 15.0 |  |  |  | 15.0 | 23.4 | 10.0 | 21.4 | 23.8 | top one-hand |  |
| 53 | Mastersmith's Hammer (18048) | 14.1 |  |  |  | 14.1 | 22.5 | 9.4 | 21.3 | 22.5 | top one-hand |  |
| 57 | Deceit (228162) | 11.8 |  |  |  | 11.8 | 21.9 | 14.5 | 14.4 | 14.4 | top one-hand |  |
| 58 | Flame Wrath (11809) | 18.1 | 1.8 |  |  | 19.9 | 20.6 | 19.1 | 21.9 | 20.6 | guide |  |
| 61 | Shadowblade (2163) | 6.9 | 2.7 |  |  | 9.6 | 21.1 | 6.6 | 16.2 | 20.4 | top one-hand |  |
| 65 | Bandalar's Grasp (278209) | 11.2 |  |  |  | 11.2 | 20.4 | 6.3 | 18.4 | 20.3 | top one-hand |  |
| 70 | Spire of the Stoneshaper (12532) | 17.1 |  |  |  | 17.1 | 17.4 | 15.9 | 17.8 | 18.9 | unvalued: unmodelled use |  |
| 74 | Sageclaw (20070) | 12.3 |  |  |  | 12.3 | 18.3 | 9.7 | 11.6 | 13.7 | top one-hand |  |
| 75 | Edge of Obsession (278670) | 8.7 |  |  |  | 8.7 | 18.3 | 12.5 | 12.4 | 16.8 | top one-hand |  |
| 77 | Scarlet Kris (5267) | 11.0 |  |  |  | 11.0 | 18.0 | 13.6 | 14.5 | 17.1 | top one-hand |  |
| 82 | Might of Hakkar (10838) | 12.1 |  |  |  | 12.1 | 16.5 | 9.6 | 16.6 | 16.5 | top one-hand |  |
| 89 | Timeworn Mace (18376) | 14.1 |  |  |  | 14.1 | 14.7 | 14.0 | 15.4 | 14.7 | top one-hand |  |
| 94 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 11.8 |  |  |  | 11.8 | 14.3 | 12.6 | 15.2 | 12.7 | top one-hand |  |
| 95 | Hurley's Tankard (18044) | 11.4 |  |  |  | 11.4 | 15.1 | 12.5 | 14.2 | 14.8 | top one-hand |  |
| 97 | Blade of the New Moon (18372) | 12.7 |  |  |  | 12.7 | 13.1 | 12.3 | 15.0 | 13.3 | top one-hand |  |
| 99 | Hammer of the Vesper (18683) | 13.1 |  |  |  | 13.1 | 13.7 | 12.5 | 14.5 | 13.6 | top one-hand |  |
| 100 | Guerrilla's Jagged Mace (271936) | 12.7 |  |  |  | 12.7 | 13.2 | 12.2 | 14.5 | 13.3 | top one-hand |  |
| 102 | Willey's Back Scratcher (22404) | 12.9 |  |  |  | 12.9 | 13.4 | 12.4 | 14.3 | 13.5 | top one-hand |  |
| 129 | Fist of Stone (17733) | 9.3 |  |  |  | 9.3 | 9.6 | 9.0 | 11.0 | 9.7 | unvalued: unmodelled chance on hit |  |
| 157 | Enchanted Azsharite Felbane Staff (10698) | 6.9 |  |  |  | 6.9 | 7.4 | 6.3 | 5.9 | 7.1 | unvalued: unmodelled use |  |
| 162 | Hammer of the Titans (12796) | 5.6 |  |  |  | 5.6 | 6.0 | 5.1 | 4.7 | 5.6 | unvalued: unmodelled chance on hit |  |
| 178 | Eskhandar's Right Claw (18203) | 0.0 | 4.1 |  | 0.3 | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | set partner |  |
| 188 | Enchanted Azsharite Felbane Dagger (10697) | 3.1 |  |  |  | 3.1 | 3.3 | 2.8 | 2.6 | 3.2 | unvalued: unmodelled use |  |
| 193 | Fist of the Damned (10804) | 1.5 |  |  |  | 1.5 | 3.0 | 2.4 | 3.1 | 1.9 | unvalued: unmodelled chance on hit |  |
| 199 | Fist of Stone (17943) | 1.8 |  |  |  | 1.8 | 1.8 | 2.1 | 1.8 | 1.8 | unvalued: unmodelled chance on hit |  |
| 210 | Smoldering Claw (12243) | -1.1 |  |  |  | -1.1 | 1.3 | 0.0 | -1.2 | 0.9 | unvalued: unmodelled chance on hit |  |
| 227 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 228 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 230 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 234 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 235 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 238 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of Stamina (15941, suffix 333) | 13.5 |  |  |  | 13.5 | 14.0 | 13.1 | 16.0 | 14.2 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 12.1 |  |  |  | 12.1 | 19.8 | 14.9 | 16.0 | 18.8 | top |  |
| 2 | Master's Rod of Stamina (15942, suffix 333) | 13.5 |  |  |  | 13.5 | 14.0 | 13.1 | 16.0 | 14.2 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 12.1 |  |  |  | 12.1 | 19.8 | 14.9 | 16.0 | 18.8 | top |  |
| 3 | Eternal Rod of Stamina (15989, suffix 333) | 13.5 |  |  |  | 13.5 | 14.0 | 13.1 | 16.0 | 14.2 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 12.1 |  |  |  | 12.1 | 19.8 | 14.9 | 16.0 | 18.8 | top |  |
| 4 | Skull of Burning Shadows (13524) | 7.8 |  |  |  | 7.8 | 19.5 | 4.1 | 13.8 | 18.0 | top |  |
| 5 | Elegant Scepter of Stamina (15940, suffix 287) | 12.7 |  |  |  | 12.7 | 13.1 | 12.3 | 15.0 | 13.3 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 11.0 |  |  |  | 11.0 | 18.0 | 13.6 | 14.5 | 17.1 | top |  |
| 6 | Bonecaster's Star of Stamina (15986, suffix 287) | 12.7 |  |  |  | 12.7 | 13.1 | 12.3 | 15.0 | 13.3 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 11.0 |  |  |  | 11.0 | 18.0 | 13.6 | 14.5 | 17.1 | top |  |
| 7 | Astral Orb of Stamina (15987, suffix 287) | 12.7 |  |  |  | 12.7 | 13.1 | 12.3 | 15.0 | 13.3 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 11.0 |  |  |  | 11.0 | 18.0 | 13.6 | 14.5 | 17.1 | top |  |
| 8 | Resplendent Orb of Stamina (15988, suffix 287) | 12.7 |  |  |  | 12.7 | 13.1 | 12.3 | 15.0 | 13.3 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 11.0 |  |  |  | 11.0 | 18.0 | 13.6 | 14.5 | 17.1 | top |  |
| 9 | Tome of Knowledge (13385) | 11.9 |  |  |  | 11.9 | 17.6 | 13.3 | 13.1 | 17.3 | top |  |
| 10 | Scepter of Interminable Focus (22329) | 7.1 |  |  |  | 7.1 | 16.8 | 2.0 | 6.9 | 12.6 | top |  |
| 11 | Abjurer's Crystal of Stamina (9944, suffix 217) | 11.0 |  |  |  | 11.0 | 11.3 | 10.7 | 13.0 | 11.5 | top |  |
| 11 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 9.9 |  |  |  | 9.9 | 16.2 | 12.2 | 13.1 | 15.4 | top |  |
| 12 | Duskwoven Branch of Stamina (15936, suffix 217) | 11.0 |  |  |  | 11.0 | 11.3 | 10.7 | 13.0 | 11.5 | top |  |
| 12 | Duskwoven Branch of the Monkey (15936, suffix 608) | 9.9 |  |  |  | 9.9 | 16.2 | 12.2 | 13.1 | 15.4 | top |  |
| 13 | Mystical Orb of Stamina (15938, suffix 218) | 11.8 |  |  |  | 11.8 | 12.2 | 11.5 | 14.0 | 12.4 | top |  |
| 13 | Mystical Orb of the Monkey (15938, suffix 608) | 9.9 |  |  |  | 9.9 | 16.2 | 12.2 | 13.1 | 15.4 | top |  |
| 14 | Councillor's Scepter of Stamina (15939, suffix 218) | 11.8 |  |  |  | 11.8 | 12.2 | 11.5 | 14.0 | 12.4 | top |  |
| 14 | Councillor's Scepter of the Monkey (15939, suffix 608) | 9.9 |  |  |  | 9.9 | 16.2 | 12.2 | 13.1 | 15.4 | top |  |
| 15 | Opulent Scepter of Stamina (15984, suffix 218) | 11.8 |  |  |  | 11.8 | 12.2 | 11.5 | 14.0 | 12.4 | top |  |
| 15 | Opulent Scepter of the Monkey (15984, suffix 608) | 9.9 |  |  |  | 9.9 | 16.2 | 12.2 | 13.1 | 15.4 | top |  |
| 16 | Arachnidian Branch of Stamina (15985, suffix 218) | 11.8 |  |  |  | 11.8 | 12.2 | 11.5 | 14.0 | 12.4 | top |  |
| 16 | Arachnidian Branch of the Monkey (15985, suffix 608) | 9.9 |  |  |  | 9.9 | 16.2 | 12.2 | 13.1 | 15.4 | top |  |
| 17 | Insurgent's Manifesto (271932) | 14.4 |  |  |  | 14.4 | 14.8 | 13.7 | 16.1 | 15.6 | top |  |
| 18 | Gossamer Rod of the Monkey (7557, suffix 605) | 8.8 |  |  |  | 8.8 | 14.4 | 10.9 | 11.6 | 13.7 | top |  |
| 19 | Bloodwoven Rod of Stamina (15982, suffix 188) | 10.1 |  |  |  | 10.1 | 10.5 | 9.8 | 12.0 | 10.6 | top |  |
| 19 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 8.8 |  |  |  | 8.8 | 14.4 | 10.9 | 11.6 | 13.7 | top |  |
| 20 | Gaea's Scepter of the Monkey (15983, suffix 605) | 8.8 |  |  |  | 8.8 | 14.4 | 10.9 | 11.6 | 13.7 | top |  |
| 21 | Despair's End (278405) | 12.8 |  |  |  | 12.8 | 13.1 | 11.9 | 13.3 | 14.2 | top |  |
| 22 | Brightly Glowing Stone (18523) | 11.8 |  |  |  | 11.8 | 12.2 | 11.5 | 14.0 | 12.4 | top |  |
| 23 | Insurgent's Manifesto (271933) | 11.9 |  |  |  | 11.9 | 12.2 | 11.3 | 13.2 | 12.8 | top |  |
| 24 | Faintly Glowing Orb (279912) | 11.0 |  |  |  | 11.0 | 11.3 | 10.6 | 13.0 | 11.5 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 8.4 |  |  |  | 8.4 | 8.7 | 8.2 | 10.0 | 8.9 | unvalued: unmodelled use |  |
| 65 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -3.8 |  |  |  | -3.8 | -14.0 | -8.3 | -7.5 | -12.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 13.5 |  |  | 13.5 | 13.5 | 13.5 | 13.5 | 13.5 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | top, guide |  |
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

