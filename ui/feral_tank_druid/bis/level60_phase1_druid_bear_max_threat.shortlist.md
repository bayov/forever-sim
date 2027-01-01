# Shortlist: druid_bear_max_threat

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `078e92ae4e073feac336`, in 3m8s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 408.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 419.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 1.0135, Expertise 0.6960, Dodge 0.6511, Crit 0.5589, MeleeHaste 0.4863, Defense 0.2873
- below 8% hit: Hit 2.2102, Crit 0.8859, MeleeHaste 0.6933, Expertise 0.4610, Defense 0.2382, Dodge 0.2373
- above 8% hit: Crit 0.5625, Dodge 0.4041, Defense 0.2961, MeleeHaste 0.2620, Expertise 0.2530, Stamina 0.1240
- below 440 Defense: Dodge 1.4219, Hit 1.0837, Crit 0.7266, Expertise 0.6963, MeleeHaste 0.6652, Defense 0.2627
- above 440 Defense: Dodge 1.6841, Hit 0.8908, MeleeHaste 0.4405, Crit 0.3712, Defense 0.2868, Expertise 0.2275

## head (40 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 15.2 |  |  | 1.3 | 16.4 | 15.3 | 15.8 | 17.8 | 15.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mask of the Dreadmother (278936) | 14.9 |  |  |  | 14.9 | 14.2 | 14.7 | 16.9 | 14.6 | top |  |
| 3 | Roostkeeper's Visage (278273) | 16.1 |  |  |  | 16.1 | 15.2 | 15.3 | 16.9 | 13.8 | top, current |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 13.2 |  |  |  | 13.2 | 13.4 | 12.4 | 15.8 | 13.2 | top |  |
| 5 | Hood of Fractured Halls (278972) | 13.2 |  |  |  | 13.2 | 15.0 | 11.2 | 15.7 | 13.5 | top |  |
| 6 | Feralheart Faceguard (226801) | 13.2 |  |  | 0.3 | 13.6 | 13.2 | 13.2 | 15.6 | 12.8 | top, guide |  |
| 7 | Outlaw's Collar (279253) | 12.2 |  |  |  | 12.2 | 12.1 | 12.0 | 15.4 | 12.2 | top, guide |  |
| 8 | Mask of Festering Madness (278237) | 11.9 |  |  |  | 11.9 | 12.9 | 10.6 | 15.2 | 13.2 | top |  |
| 9 | Warbear Helm (252485) | 12.0 |  |  |  | 12.0 | 11.8 | 11.7 | 14.4 | 11.6 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 11.7 |  |  | 0.2 | 11.9 | 11.8 | 11.6 | 14.0 | 11.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Mask of the Unforgiven (13404) | 11.2 |  |  |  | 11.2 | 13.3 | 9.1 | 11.8 | 9.6 | top, guide |  |
| 12 | Feralheart Cap (226792) | 10.5 |  |  | 0.3 | 10.8 | 10.9 | 10.6 | 13.1 | 10.9 | top |  |
| 13 | Grovekeeper Cowl (280998) | 11.0 |  |  | 1.1 | 12.1 | 12.8 | 10.8 | 12.8 | 10.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Starsong Circlet (278457) | 11.3 |  |  |  | 11.3 | 12.8 | 9.3 | 12.1 | 9.8 | top |  |
| 15 | Shadowcraft Cap (16707) | 9.4 |  |  | 0.5 | 10.0 | 9.6 | 9.8 | 12.6 | 10.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bone Ring Helm (14539) | 11.2 |  |  |  | 11.2 | 10.6 | 10.9 | 12.5 | 9.9 | top, guide |  |
| 17 | Ghostshroud (11925) | 9.3 |  |  |  | 9.3 | 9.0 | 9.2 | 11.8 | 10.1 | top |  |
| 18 | Tattered Leather Hood (18698) | 9.8 |  |  |  | 9.8 | 10.6 | 8.7 | 11.7 | 9.2 | top, guide |  |
| 19 | Shapeshifter's Helm (270117) | 9.4 |  |  |  | 9.4 | 8.7 | 9.4 | 11.3 | 10.2 | top |  |
| 20 | Felhide Cap (18325) | 8.7 |  |  |  | 8.7 | 8.2 | 8.5 | 11.3 | 9.7 | top |  |
| 21 | Stormrage Cover (16900) | 10.3 |  |  |  | 10.3 | 9.8 | 10.1 | 11.1 | 8.6 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Supreme Crown of the Champion (15439, suffix 990575) | 10.2 |  |  |  | 10.2 | 9.7 | 9.9 | 10.7 | 8.8 | top |  |
| 22 | Supreme Crown of the Monkey (15439, suffix 638) | 8.6 |  |  |  | 8.6 | 8.2 | 8.5 | 11.1 | 9.2 | top |  |
| 23 | Eye of Rend (12587) | 10.1 |  |  |  | 10.1 | 11.1 | 9.2 | 10.9 | 8.3 | top |  |
| 24 | Cowl of Winter's Grace (278313) | 10.1 |  |  |  | 10.1 | 9.9 | 9.8 | 11.0 | 8.2 | top |  |
| 25 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 10.1 |  |  |  | 10.1 | 9.6 | 9.8 | 10.6 | 8.7 | top |  |
| 26 | Mighty Helmet of the Champion (10150, suffix 990575) | 10.1 |  |  |  | 10.1 | 9.6 | 9.8 | 10.6 | 8.7 | top |  |
| 27 | Grand Crown of the Champion (15193, suffix 990575) | 10.1 |  |  |  | 10.1 | 9.6 | 9.8 | 10.6 | 8.7 | top |  |
| 30 | Scarlet Executioner's Guise (284086) | 8.6 |  |  |  | 8.6 | 10.4 | 6.8 | 8.6 | 7.5 | top |  |
| 31 | Grovekeeper Cover (280977) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | 10.2 | 8.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Defias Enforcer's Mask (287019) | 9.0 |  |  |  | 9.0 | 8.6 | 8.2 | 9.7 | 7.2 | guide: set not in the sim |  |
| 38 | Feralheart Headdress (226786) | 8.6 |  |  | 0.3 | 8.9 | 8.8 | 8.7 | 9.6 | 7.2 | set partner |  |
| 42 | Feralheart Cowl (226773) | 8.4 |  |  | 0.3 | 8.8 | 8.7 | 8.6 | 9.4 | 7.2 | set partner |  |
| 56 | Wildheart Cowl (16720) | 7.2 |  |  | 0.5 | 7.8 | 7.5 | 7.5 | 8.1 | 6.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mask (16698) | 4.7 |  |  | 0.3 | 5.0 | 4.8 | 5.0 | 5.5 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 4.5 |  |  | 0.3 | 4.8 | 4.6 | 4.7 | 5.2 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | The Postmaster's Band (13390) | 4.0 |  |  | 0.4 | 4.5 | 4.2 | 4.3 | 4.8 | 3.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 106 | Magister's Crown (16686) | 4.1 |  |  | 0.3 | 4.5 | 4.2 | 4.3 | 4.8 | 3.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 2.5 |  |  |  | 2.5 | 2.4 | 2.5 | 2.5 | 2.1 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 4.8 |  |  |  | 4.8 | 4.2 | 4.5 | 6.1 | 5.3 | top |  |
| 2 | Hunter's Trophy (278980) | 3.6 |  |  |  | 3.6 | 5.4 | 2.0 | 5.2 | 4.4 | top, current |  |
| 3 | Horn of Ve'han (275736) | 4.0 |  |  |  | 4.0 | 5.3 | 2.8 | 4.3 | 3.5 | top, guide |  |
| 4 | Great Bear's Mark (278323) | 4.9 |  |  |  | 4.9 | 4.5 | 4.3 | 5.3 | 4.0 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 2.8 |  |  |  | 2.8 | 2.9 | 2.8 | 5.0 | 4.6 | top, guide |  |
| 6 | Locket of Forbidden Love (279498) | 3.3 |  |  |  | 3.3 | 3.5 | 2.9 | 4.8 | 3.4 | top |  |
| 7 | Talisman of Evasion (13177) | 2.8 |  |  |  | 2.8 | 2.0 | 2.6 | 4.2 | 4.7 | top, guide |  |
| 8 | Gorget of Remorse (278475) | 4.1 |  |  |  | 4.1 | 4.6 | 2.9 | 4.5 | 3.1 | top |  |
| 9 | Evil Eye Pendant (18381) | 2.8 |  |  |  | 2.8 | 2.4 | 2.9 | 4.0 | 4.4 | top, guide |  |
| 10 | Onyxia Tooth Pendant (18404) | 3.0 |  |  |  | 3.0 | 4.4 | 1.9 | 4.1 | 3.1 | top |  |
| 11 | Skywarden Pendant (278298) | 2.7 |  |  |  | 2.7 | 4.0 | 1.8 | 4.3 | 3.8 | top |  |
| 12 | Artifact Seeker's Pendant (277202) | 2.7 |  |  |  | 2.7 | 2.8 | 2.6 | 4.0 | 3.2 | top |  |
| 13 | Beads of Ogre Might (22150) | 2.5 |  |  |  | 2.5 | 3.9 | 1.5 | 2.9 | 2.2 | top, guide |  |
| 14 | Medallion of Grand Marshal Morris (13091) | 3.8 |  |  |  | 3.8 | 3.2 | 3.9 | 3.8 | 3.5 | top, guide |  |
| 15 | Everstaring Abomination Eye (284097) | 2.6 |  |  |  | 2.6 | 3.8 | 1.6 | 3.1 | 2.1 | top |  |
| 16 | Sentinel's Medallion (19538) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | 3.8 | 3.4 | top |  |
| 17 | Star of Mystaria (12103) | 2.2 |  |  |  | 2.2 | 3.8 | 0.9 | 2.5 | 1.9 | top |  |
| 18 | Verek's Collar (11755) | 2.8 |  |  |  | 2.8 | 2.2 | 2.5 | 3.7 | 3.6 | top |  |
| 19 | Mark of Captivity (287024) | 3.2 |  |  |  | 3.2 | 3.0 | 3.2 | 3.5 | 3.0 | top |  |
| 20 | Whisperchain Amulet (278453) | 2.8 |  |  |  | 2.8 | 3.0 | 2.6 | 3.5 | 2.1 | top |  |
| 21 | Riptide Pendant (278933) | 2.9 |  |  |  | 2.9 | 3.4 | 2.7 | 3.3 | 2.4 | top |  |
| 22 | Eskhandar's Collar (18205) | 2.7 |  |  | 0.1 | 2.8 | 3.2 | 2.7 | 3.4 | 2.2 | top |  |
| 23 | Prismatic Pendant of Eluding (12048, suffix 1773) | 1.1 |  |  |  | 1.1 | 0.7 | 0.9 | 2.8 | 3.1 | top |  |
| 23 | Prismatic Pendant of the Beast (12048, suffix 990309) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | 3.2 | 2.6 | top |  |
| 23 | Prismatic Pendant of the Champion (12048, suffix 990417) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | 3.1 | 2.5 | top |  |
| 24 | Sentimental Locket (276740) | 1.9 |  |  |  | 1.9 | 3.1 | 0.8 | 2.1 | 1.8 | top |  |
| 25 | Nacreous Shell Necklace (22403) | 1.9 |  |  |  | 1.9 | 3.0 | 0.9 | 2.2 | 1.6 | top |  |
| 26 | Vermilion Necklace of the Champion (12027, suffix 990421) | 2.6 |  |  |  | 2.6 | 2.5 | 2.5 | 2.9 | 2.3 | top |  |
| 27 | Granite Necklace of the Champion (12036, suffix 990421) | 2.6 |  |  |  | 2.6 | 2.5 | 2.5 | 2.9 | 2.3 | top |  |
| 29 | Jungle Necklace of Eluding (12046, suffix 1769) | 1.1 |  |  |  | 1.1 | 0.6 | 0.8 | 2.6 | 3.0 | top |  |
| 29 | Jungle Necklace of the Champion (12046, suffix 990421) | 2.6 |  |  |  | 2.6 | 2.5 | 2.5 | 2.9 | 2.3 | top |  |
| 34 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 1.0 |  |  |  | 1.0 | 0.6 | 0.8 | 2.5 | 2.8 | top |  |
| 35 | Swamp Pendant of Eluding (12045, suffix 1766) | 1.0 |  |  |  | 1.0 | 0.6 | 0.8 | 2.5 | 2.8 | top |  |
| 39 | Obsidian Pendant of the Champion (12035, suffix 990240) | 2.5 |  |  |  | 2.5 | 2.4 | 2.5 | 2.8 | 2.2 | top |  |
| 71 | Lei of Lilies (1315) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.6 | 0.9 | unvalued: unmodelled use |  |

## shoulder (40 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 13.3 |  |  | 1.3 | 14.6 | 13.9 | 14.3 | 16.2 | 14.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 13.3 |  |  |  | 13.3 | 12.4 | 13.1 | 14.8 | 12.8 | top |  |
| 3 | Doomwarden Spaulders (278987) | 13.9 |  |  |  | 13.9 | 13.0 | 13.1 | 14.4 | 11.6 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 11.6 |  |  | 1.3 | 12.9 | 12.3 | 12.7 | 14.2 | 12.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Highlander's Leather Shoulders (20059) | 10.8 |  |  | 0.2 | 11.1 | 10.8 | 10.8 | 13.4 | 11.3 | top |  |
| 6 | Highlander's Lizardhide Shoulders (20060) | 10.5 |  |  | 0.2 | 10.7 | 10.4 | 10.4 | 12.6 | 10.3 | top |  |
| 7 | Theramore Pauldrons (271955) | 9.3 |  |  |  | 9.3 | 9.1 | 9.2 | 12.4 | 10.8 | top |  |
| 8 | Grovekeeper Mantle (280993) | 10.6 |  |  | 0.2 | 10.8 | 10.6 | 10.4 | 12.4 | 10.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Feralheart Pauldrons (226798) | 10.7 |  |  | 0.3 | 11.1 | 10.6 | 10.8 | 12.3 | 10.4 | top, guide |  |
| 10 | Twin Fang Mantle (278660) | 10.5 |  |  |  | 10.5 | 10.9 | 9.7 | 12.3 | 10.5 | top |  |
| 11 | Spaulders of Lost Paths (278421) | 9.9 |  |  |  | 9.9 | 10.7 | 8.8 | 12.2 | 10.4 | top |  |
| 12 | Grovekeeper Mantle (273890) | 9.2 |  |  | 0.2 | 9.4 | 9.2 | 9.1 | 10.8 | 8.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Golden Mantle of the Dawn (19058) | 9.0 |  |  |  | 9.0 | 8.8 | 8.8 | 10.7 | 8.8 | top |  |
| 14 | Shadowcraft Spaulders (16708) | 7.5 |  |  | 0.5 | 8.0 | 7.8 | 7.8 | 10.4 | 9.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Truestrike Shoulders (12927) | 8.6 |  |  |  | 8.6 | 10.2 | 6.8 | 9.0 | 7.3 | top, guide |  |
| 16 | Auroral Epaulets (278607) | 8.0 |  |  |  | 8.0 | 10.2 | 5.8 | 8.2 | 6.8 | top |  |
| 17 | Wyrmtongue Shoulders (13358) | 7.7 |  |  |  | 7.7 | 7.2 | 7.6 | 10.2 | 9.1 | top |  |
| 18 | Grovekeeper Shoulderpads (280999) | 8.4 |  |  | 1.1 | 9.4 | 8.9 | 9.2 | 9.9 | 8.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Feralheart Epaulets (226790) | 8.2 |  |  | 0.3 | 8.5 | 8.4 | 8.3 | 9.9 | 8.3 | top |  |
| 20 | Death's Clutch (14503) | 8.2 |  |  |  | 8.2 | 8.7 | 7.4 | 9.4 | 8.1 | top |  |
| 21 | Spaulders of the Unseen (13116) | 7.1 |  |  |  | 7.1 | 6.7 | 7.0 | 9.4 | 8.5 | top |  |
| 22 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 7.8 |  |  |  | 7.8 | 7.5 | 7.6 | 8.6 | 6.2 | guide |  |
| 22 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | 9.3 | 7.7 | top |  |
| 23 | Sunken Spaulders (278442) | 8.6 |  |  |  | 8.6 | 8.5 | 8.3 | 9.2 | 7.0 | top |  |
| 24 | Stormshroud Shoulders (15058) | 7.8 |  |  | 0.1 | 7.9 | 7.5 | 7.5 | 9.2 | 7.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Dark Warder's Pauldrons (22241) | 7.2 |  |  |  | 7.2 | 7.0 | 7.1 | 9.1 | 8.1 | top |  |
| 27 | Mantle of Malignant Ascension (279482) | 8.5 |  |  |  | 8.5 | 8.4 | 8.2 | 9.0 | 6.9 | top |  |
| 28 | Feralheart Spaulders (226778) | 7.8 |  |  | 0.3 | 8.2 | 9.0 | 7.0 | 8.6 | 6.8 | top |  |
| 29 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 8.3 |  |  |  | 8.3 | 8.0 | 8.2 | 8.8 | 7.2 | top |  |
| 31 | Grovekeeper Pauldrons (280976) | 8.4 |  |  |  | 8.4 | 8.0 | 8.2 | 8.8 | 7.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 32 | Grovekeeper Shoulderpads (273886) | 7.4 |  |  | 1.1 | 8.4 | 7.9 | 8.2 | 8.8 | 7.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Deepburn Mantle (278946) | 6.8 |  |  |  | 6.8 | 8.7 | 5.2 | 7.4 | 5.5 | top |  |
| 45 | Grovekeeper Pauldrons (273894) | 7.3 |  |  |  | 7.3 | 7.0 | 7.2 | 7.8 | 6.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Defias Enforcer's Shoulderpads (276741) | 7.3 |  |  |  | 7.3 | 7.3 | 7.0 | 7.8 | 6.1 | unvalued: set not in the sim |  |
| 49 | Feralheart Mantle (226785) | 6.9 |  |  | 0.3 | 7.2 | 6.9 | 7.1 | 7.7 | 6.0 | set partner |  |
| 57 | Wildheart Spaulders (16718) | 6.2 |  |  | 0.5 | 6.7 | 6.4 | 6.5 | 7.0 | 5.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Mantle (16701) | 4.3 |  |  | 0.3 | 4.7 | 4.5 | 4.5 | 5.2 | 3.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 3.3 |  |  | 0.3 | 3.6 | 3.5 | 3.5 | 3.9 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 3.0 |  |  | 0.3 | 3.4 | 3.2 | 3.3 | 3.5 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 2.3 |  |  |  | 2.3 | 2.2 | 2.2 | 2.3 | 1.9 | unvalued: set not in the sim |  |

## back (28 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 7.3 |  |  |  | 7.3 | 8.2 | 6.2 | 8.0 | 6.2 | top, current |  |
| 2 | Omenfur Pelt (278962) | 5.5 |  |  |  | 5.5 | 6.8 | 4.2 | 7.6 | 6.7 | top, guide |  |
| 3 | Cloak of the Verdant Conclave (278446) | 7.2 |  |  |  | 7.2 | 6.4 | 6.3 | 7.3 | 5.8 | top |  |
| 4 | Cloak of the Unerring (278412) | 6.0 |  |  |  | 6.0 | 7.2 | 4.8 | 7.1 | 6.0 | top |  |
| 5 | Shifting Cloak (18511) | 4.4 |  |  |  | 4.4 | 3.8 | 4.2 | 7.0 | 6.8 | top |  |
| 6 | Eskhandar's Pelt (18204) | 5.3 |  |  | 0.1 | 5.4 | 6.8 | 4.2 | 6.0 | 4.5 | top |  |
| 7 | Stalwart Cloak (272415) | 5.4 |  |  |  | 5.4 | 6.4 | 4.3 | 6.0 | 4.3 | top, guide |  |
| 8 | Shroud of Bygone Thrones (278514) | 4.7 |  |  |  | 4.7 | 4.7 | 4.6 | 6.2 | 5.2 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 4.8 |  |  |  | 4.8 | 4.8 | 4.7 | 6.1 | 4.8 | top, guide |  |
| 10 | Redoubt Cloak (18495) | 5.7 |  |  |  | 5.7 | 5.2 | 5.7 | 6.0 | 5.0 | top, guide |  |
| 11 | Howler's Furs (272414) | 4.7 |  |  |  | 4.7 | 5.9 | 3.5 | 5.0 | 4.0 | top, guide |  |
| 12 | Drape of the Black Thorn (278215) | 5.1 |  |  |  | 5.1 | 5.5 | 4.9 | 5.7 | 4.2 | top |  |
| 13 | Phantom Commander Cloak (278259) | 3.5 |  |  |  | 3.5 | 3.4 | 3.5 | 5.7 | 5.7 | top |  |
| 14 | Astral Veil (278539) | 4.5 |  |  |  | 4.5 | 5.6 | 3.3 | 4.8 | 3.7 | top |  |
| 15 | Predator's Shroud (287044) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | 5.5 | 4.5 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 3.7 |  |  |  | 3.7 | 3.5 | 3.8 | 5.5 | 4.9 | top |  |
| 17 | The Emperor's New Cape (11930) | 4.2 |  |  |  | 4.2 | 4.0 | 4.1 | 5.5 | 4.2 | top |  |
| 18 | Cloak of the Honor Guard (20073) | 4.6 |  |  |  | 4.6 | 4.7 | 4.4 | 5.4 | 4.5 | top |  |
| 19 | Bloodmoon Cloak (12967) | 4.8 |  |  |  | 4.8 | 4.5 | 4.8 | 5.3 | 4.0 | top |  |
| 20 | Fel Cape (279269) | 4.6 |  |  |  | 4.6 | 4.7 | 4.5 | 5.2 | 3.6 | top |  |
| 21 | Pale Moon Cloak (18734) | 4.7 |  |  |  | 4.7 | 5.0 | 4.2 | 5.2 | 4.0 | top |  |
| 22 | Chromatic Cloak (18509) | 4.4 |  |  |  | 4.4 | 4.5 | 4.2 | 5.0 | 3.6 | top |  |
| 23 | Phantasmal Cloak (18689) | 4.5 |  |  |  | 4.5 | 4.5 | 4.3 | 5.0 | 3.8 | top |  |
| 24 | Cloak of Warding (18413) | 4.8 |  |  |  | 4.8 | 4.5 | 4.8 | 5.0 | 4.0 | top, guide |  |
| 25 | Decayer's Drape (278270) | 4.0 |  |  |  | 4.0 | 5.0 | 3.0 | 4.3 | 3.8 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 4.2 |  |  |  | 4.2 | 4.7 | 3.6 | 4.8 | 3.4 | top |  |
| 27 | Blisterbane Wrap (12552) | 3.0 |  |  |  | 3.0 | 2.8 | 3.0 | 4.6 | 4.3 | top |  |
| 36 | Cape of the Black Baron (13340) | 3.1 |  |  |  | 3.1 | 3.0 | 3.0 | 4.5 | 4.5 | top |  |

## chest (39 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 16.4 |  |  | 1.3 | 17.7 | 17.0 | 17.4 | 19.6 | 17.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 17.2 |  |  |  | 17.2 | 16.6 | 16.9 | 18.9 | 16.8 | top |  |
| 3 | Tunic of the Restless (278449) | 14.2 |  |  |  | 14.2 | 15.1 | 12.8 | 18.1 | 15.6 | top |  |
| 4 | Feralheart Armor (226804) | 15.3 |  |  | 0.3 | 15.7 | 15.1 | 15.3 | 17.8 | 14.6 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 13.6 |  |  |  | 13.6 | 14.4 | 12.3 | 17.0 | 14.8 | top |  |
| 6 | Grovekeeper Leathers (280994) | 13.9 |  |  | 0.2 | 14.2 | 13.8 | 13.8 | 16.9 | 14.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Scarletfang Vest (278935) | 12.8 |  |  |  | 12.8 | 14.3 | 10.3 | 16.6 | 14.9 | top |  |
| 8 | Vest of the Lightless Sky (278509) | 13.8 |  |  |  | 13.8 | 15.3 | 12.5 | 16.4 | 13.8 | top |  |
| 9 | Grovekeeper Vest (281000) | 12.8 |  |  | 1.1 | 13.8 | 14.8 | 12.2 | 14.6 | 11.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 10.8 |  |  |  | 10.8 | 11.8 | 9.8 | 14.6 | 13.4 | top |  |
| 11 | Feralheart Tunic (226795) | 11.8 |  |  | 0.3 | 12.1 | 12.2 | 11.8 | 14.2 | 11.9 | top |  |
| 12 | Shadowcraft Tunic (16721) | 10.7 |  |  | 0.5 | 11.2 | 11.7 | 10.4 | 14.2 | 12.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Songbird Blouse (13378) | 12.7 |  |  |  | 12.7 | 12.1 | 12.4 | 14.2 | 12.1 | top, guide |  |
| 14 | Demonhide Harness (278608) | 12.0 |  |  |  | 12.0 | 11.8 | 11.7 | 12.9 | 9.8 | top |  |
| 15 | Timbermaw Tunic (252484) | 10.8 |  |  |  | 10.8 | 11.2 | 10.5 | 12.7 | 11.5 | top, guide |  |
| 16 | Ghansurok Hide Tunic (275708) | 9.8 |  |  |  | 9.8 | 9.2 | 9.7 | 12.6 | 11.2 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 11.7 |  |  |  | 11.7 | 11.1 | 11.4 | 12.2 | 10.0 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 9.9 |  |  |  | 9.9 | 9.3 | 9.8 | 12.3 | 10.3 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 11.7 |  |  |  | 11.7 | 11.1 | 11.4 | 12.2 | 10.0 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 9.9 |  |  |  | 9.9 | 9.3 | 9.8 | 12.3 | 10.3 | top |  |
| 19 | Grovekeeper Chestguard (280974) | 11.6 |  |  |  | 11.6 | 11.1 | 11.3 | 12.3 | 9.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 11.4 |  |  |  | 11.4 | 10.8 | 11.1 | 11.9 | 9.8 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 9.8 |  |  |  | 9.8 | 9.3 | 9.7 | 12.2 | 10.3 | top |  |
| 21 | Hyena Hide Jerkin (18478) | 10.5 |  |  |  | 10.5 | 9.7 | 10.4 | 12.2 | 10.8 | top |  |
| 22 | Defias Enforcer's Chest (287020) | 9.5 |  |  |  | 9.5 | 9.2 | 9.3 | 11.9 | 10.6 | top, unvalued: set not in the sim |  |
| 23 | Nightshade Tunic of the Champion (10220, suffix 990575) | 11.3 |  |  |  | 11.3 | 10.7 | 11.0 | 11.8 | 9.7 | top |  |
| 24 | Feralheart Embrace (226783) | 10.7 |  |  | 0.3 | 11.1 | 10.6 | 10.8 | 11.8 | 9.0 | top |  |
| 25 | Grand Breastplate of the Champion (15195, suffix 990575) | 11.2 |  |  |  | 11.2 | 10.7 | 10.9 | 11.7 | 9.6 | top |  |
| 26 | Peerless Armor of the Champion (15433, suffix 990575) | 11.1 |  |  |  | 11.1 | 10.6 | 10.8 | 11.6 | 9.6 | top |  |
| 28 | Wanderer's Armor of the Champion (10105, suffix 990543) | 10.9 |  |  |  | 10.9 | 10.4 | 10.7 | 11.3 | 9.3 | top |  |
| 29 | Cadaverous Armor (14637) | 10.1 |  |  | 0.6 | 10.7 | 10.5 | 10.2 | 11.3 | 9.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Feralheart Vest (226776) | 9.5 |  |  | 0.3 | 9.8 | 9.2 | 9.7 | 10.4 | 8.7 | set partner |  |
| 50 | Wildheart Vest (16706) | 8.6 |  |  | 0.5 | 9.2 | 8.7 | 8.9 | 9.6 | 7.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Stormshroud Armor (15056) | 8.2 |  |  | 0.1 | 8.4 | 8.2 | 8.0 | 9.4 | 8.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 98 | Dreadmist Robe (16700) | 6.0 |  |  | 0.3 | 6.4 | 6.0 | 6.3 | 7.0 | 5.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Robe (16690) | 5.2 |  |  | 0.3 | 5.5 | 5.3 | 5.4 | 6.0 | 4.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | The Postmaster's Tunic (13388) | 5.1 |  |  | 0.4 | 5.5 | 5.2 | 5.4 | 5.9 | 4.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 137 | Magister's Robes (16688) | 4.7 |  |  | 0.3 | 5.0 | 4.8 | 4.9 | 5.3 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 3.0 | 2.5 | unvalued: set not in the sim |  |

## wrist (34 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 7.5 |  |  |  | 7.5 | 8.9 | 6.0 | 9.7 | 8.4 | top, current |  |
| 2 | Destructive Bindings (278948) | 8.1 |  |  |  | 8.1 | 9.5 | 6.5 | 9.7 | 8.2 | top |  |
| 3 | Astral Bindings (278300) | 8.7 |  |  |  | 8.7 | 8.1 | 8.1 | 9.1 | 7.2 | top |  |
| 4 | Stillwind's Bindings (278502) | 7.0 |  |  |  | 7.0 | 7.8 | 6.0 | 8.8 | 7.6 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 6.0 |  |  |  | 6.0 | 5.9 | 5.9 | 8.1 | 7.3 | top |  |
| 6 | Feralheart Wristguards (226796) | 6.8 |  |  | 0.3 | 7.1 | 6.8 | 7.0 | 8.0 | 6.7 | top, guide |  |
| 7 | Bands of the Abyss (278435) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 7.8 | 7.0 | top |  |
| 8 | Blackmist Armguards (12966) | 6.4 |  |  |  | 6.4 | 7.4 | 5.2 | 7.0 | 5.4 | top, guide |  |
| 9 | Magistrate's Cuffs (18726) | 6.8 |  |  |  | 6.8 | 6.2 | 6.8 | 7.2 | 5.9 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | 7.1 | 6.5 | top |  |
| 11 | Yeti Hide Bracers (19113) | 5.7 |  |  |  | 5.7 | 5.5 | 5.5 | 6.8 | 5.6 | top |  |
| 12 | Malefic Bracers (18700) | 5.8 |  |  |  | 5.8 | 5.4 | 5.7 | 6.8 | 5.5 | top, guide |  |
| 13 | Feralheart Bands (226788) | 5.2 |  |  | 0.3 | 5.6 | 5.5 | 5.5 | 6.7 | 5.8 | top |  |
| 14 | Shadowcraft Bracers (16710) | 4.5 |  |  | 0.5 | 5.0 | 4.7 | 5.0 | 6.7 | 6.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Bracers of the Eclipse (18375) | 5.3 |  |  |  | 5.3 | 5.2 | 5.2 | 6.5 | 5.7 | top |  |
| 16 | Wristguards of Renown (22204) | 5.2 |  |  |  | 5.2 | 5.2 | 5.1 | 6.5 | 5.6 | top |  |
| 17 | Dreamsap Wristguards (278542) | 5.5 |  |  |  | 5.5 | 6.5 | 4.3 | 5.8 | 4.5 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 4.7 |  |  |  | 4.7 | 4.3 | 4.5 | 6.0 | 5.0 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 610) | 4.7 |  |  |  | 4.7 | 4.5 | 4.6 | 6.0 | 5.0 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 4.6 |  |  |  | 4.6 | 4.3 | 4.5 | 5.8 | 5.0 | top |  |
| 20 | Deepfury Bracers (13120) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | 5.8 | 5.3 | top |  |
| 21 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | 5.6 | 4.5 | top |  |
| 21 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 4.5 |  |  |  | 4.5 | 4.2 | 4.4 | 5.8 | 4.8 | top |  |
| 23 | Mighty Armsplints of the Champion (10147, suffix 990421) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | 5.5 | 4.5 | top |  |
| 24 | Supreme Bracers of the Champion (15436, suffix 990421) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | 5.5 | 4.5 | top |  |
| 25 | Nightshade Armguards of the Champion (10223, suffix 990240) | 5.1 |  |  |  | 5.1 | 4.8 | 5.0 | 5.3 | 4.4 | top |  |
| 28 | Black Court Bindings (279047) | 4.2 |  |  |  | 4.2 | 5.3 | 3.2 | 4.7 | 3.5 | top |  |
| 34 | Moonwake Bands (278210) | 4.0 |  |  |  | 4.0 | 5.1 | 3.0 | 4.4 | 3.3 | top |  |
| 44 | Feralheart Wraps (226775) | 4.2 |  |  | 0.3 | 4.5 | 4.3 | 4.4 | 4.8 | 3.8 | set partner |  |
| 45 | Feralheart Bindings (226782) | 4.2 |  |  | 0.3 | 4.5 | 4.3 | 4.4 | 4.8 | 3.8 | set partner |  |
| 63 | Wildheart Bracers (16714) | 3.1 |  |  | 0.5 | 3.6 | 3.5 | 3.5 | 3.6 | 3.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Bracers (16703) | 2.6 |  |  | 0.3 | 3.0 | 2.9 | 3.0 | 3.4 | 2.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Bracers (16697) | 2.2 |  |  | 0.3 | 2.6 | 2.5 | 2.5 | 2.9 | 2.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 2.1 |  |  | 0.3 | 2.5 | 2.4 | 2.5 | 2.7 | 2.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (36 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 12.4 |  |  | 1.3 | 13.7 | 12.9 | 12.9 | 14.1 | 11.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Gloves of Bitter Service (278464) | 12.9 |  |  |  | 12.9 | 13.5 | 11.2 | 13.2 | 11.1 | top |  |
| 3 | Mooncrusher Handguards (278924) | 12.8 |  |  |  | 12.8 | 12.0 | 12.0 | 13.3 | 10.6 | top |  |
| 4 | Talons of the Iron Raven (279503) | 12.2 |  |  |  | 12.2 | 11.2 | 11.0 | 13.3 | 11.1 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 10.5 |  |  | 1.3 | 11.8 | 11.2 | 11.2 | 12.2 | 10.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Feralheart Grips (226802) | 9.8 |  |  | 0.3 | 10.2 | 9.3 | 9.8 | 11.9 | 10.9 | top, guide |  |
| 7 | Godhunter Grips (278390) | 9.7 |  |  |  | 9.7 | 10.1 | 8.9 | 11.9 | 10.4 | top |  |
| 8 | Gloves of Stolen Divinity (280209) | 9.2 |  |  |  | 9.2 | 9.3 | 9.1 | 11.9 | 10.3 | top |  |
| 9 | Theramore Gloves (271948) | 8.8 |  |  |  | 8.8 | 8.5 | 8.7 | 11.8 | 10.5 | top |  |
| 10 | Grovekeeper Mitts (280997) | 9.1 |  |  | 0.2 | 9.3 | 9.2 | 9.1 | 11.4 | 9.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Songwood Grasps (278941) | 9.2 |  |  |  | 9.2 | 11.3 | 6.8 | 9.8 | 7.7 | top |  |
| 12 | Theramore Gloves (271949) | 7.5 |  |  |  | 7.5 | 7.3 | 7.5 | 10.1 | 9.1 | top |  |
| 13 | Grovekeeper Mitts (273889) | 8.0 |  |  | 0.2 | 8.2 | 8.1 | 8.1 | 10.1 | 8.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Quickdraw Gloves (18377) | 8.8 |  |  |  | 8.8 | 8.0 | 8.6 | 10.1 | 9.2 | top |  |
| 15 | Plaguebat Fur Gloves (18744) | 8.2 |  |  |  | 8.2 | 7.6 | 8.1 | 9.9 | 8.6 | top |  |
| 16 | Vaelorian's Clutches (278264) | 8.0 |  |  |  | 8.0 | 7.7 | 7.8 | 9.9 | 8.7 | top |  |
| 17 | Slaghide Gauntlets of the Bear (13258, suffix 1219) | 8.0 |  |  |  | 8.0 | 7.8 | 7.7 | 8.6 | 6.5 | top, guide |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 7.8 |  |  |  | 7.8 | 7.4 | 7.7 | 9.8 | 8.0 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 7.7 |  |  |  | 7.7 | 7.3 | 7.6 | 9.8 | 8.0 | top |  |
| 18 | Grovekeeper Grips (281003) | 7.5 |  |  | 1.1 | 8.6 | 8.2 | 8.3 | 9.1 | 7.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Timbermaw Brawlers (19049) | 7.3 |  |  |  | 7.3 | 7.3 | 7.1 | 8.9 | 8.0 | top |  |
| 20 | Shadowcraft Gloves (16712) | 6.7 |  |  | 0.5 | 7.2 | 7.0 | 7.0 | 8.8 | 7.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Rothide Handguards (278430) | 8.1 |  |  |  | 8.1 | 7.6 | 7.8 | 8.8 | 6.7 | top |  |
| 22 | Grovekeeper Handguards (280965) | 8.1 |  |  |  | 8.1 | 8.0 | 7.8 | 8.8 | 6.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 24 | Feralheart Fists (226793) | 6.8 |  |  | 0.3 | 7.2 | 7.1 | 7.0 | 8.7 | 7.5 | top |  |
| 28 | Grovekeeper Grips (273885) | 6.6 |  |  | 1.1 | 7.6 | 7.3 | 7.4 | 8.1 | 6.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Devilsaur Gauntlets (15063) | 6.6 |  |  | 1.0 | 7.6 | 7.8 | 7.3 | 8.0 | 6.5 | top |  |
| 33 | Cadaverous Gloves (14640) | 6.9 |  |  | 0.6 | 7.5 | 7.5 | 7.2 | 7.8 | 6.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 34 | Grovekeeper Handguards (273893) | 7.2 |  |  |  | 7.2 | 7.2 | 7.0 | 7.8 | 5.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Stormshroud Gloves (21278) | 5.9 |  |  | 0.1 | 6.0 | 7.3 | 5.0 | 6.2 | 5.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 57 | Feralheart Hands (226777) | 5.7 |  |  | 0.3 | 6.0 | 5.8 | 5.9 | 6.3 | 5.0 | set partner |  |
| 61 | Feralheart Gauntlets (226784) | 5.5 |  |  | 0.3 | 5.9 | 5.6 | 5.8 | 6.2 | 4.9 | set partner |  |
| 64 | Dreadmist Wraps (16705) | 4.7 |  |  | 0.3 | 5.0 | 6.1 | 4.0 | 5.5 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Wildheart Gloves (16717) | 4.2 |  |  | 0.5 | 4.7 | 4.5 | 4.6 | 4.7 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Gloves (16684) | 3.0 |  |  | 0.3 | 3.4 | 3.2 | 3.4 | 3.6 | 2.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Gloves (16692) | 3.0 |  |  | 0.3 | 3.4 | 3.2 | 3.4 | 3.6 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (36 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 12.0 |  |  |  | 12.0 | 11.1 | 12.1 | 14.7 | 13.7 | top, current |  |
| 2 | Lover's Guile (278965) | 9.7 |  |  |  | 9.7 | 10.9 | 8.3 | 12.3 | 10.7 | top |  |
| 3 | Feralheart Waistguard (226797) | 9.4 |  |  | 0.3 | 9.8 | 9.3 | 9.7 | 11.1 | 9.6 | top, guide |  |
| 4 | Shifter's Belt (272396) | 7.5 |  |  |  | 7.5 | 7.4 | 7.4 | 10.2 | 9.2 | top, guide |  |
| 5 | Moonsplitter Cord (278308) | 7.2 |  |  |  | 7.2 | 8.3 | 6.2 | 9.7 | 8.8 | top |  |
| 6 | Dinosaur Hide Belt (287040) | 7.7 |  |  |  | 7.7 | 7.3 | 7.5 | 9.6 | 7.5 | top, guide |  |
| 7 | Veilpiercer Girdle (280070) | 8.5 |  |  |  | 8.5 | 7.8 | 8.4 | 9.4 | 8.3 | top |  |
| 8 | Wildkeeper's Cord (278204) | 7.5 |  |  |  | 7.5 | 9.1 | 6.0 | 8.1 | 6.3 | top |  |
| 9 | Feralheart Girdle (226789) | 7.2 |  |  | 0.3 | 7.6 | 8.3 | 6.8 | 8.9 | 7.7 | top, guide |  |
| 10 | Winterhide Cinch (278616) | 8.2 |  |  |  | 8.2 | 8.2 | 7.5 | 8.8 | 6.5 | top |  |
| 11 | Frostbite Girdle (14502) | 6.7 |  |  |  | 6.7 | 6.4 | 6.6 | 8.7 | 7.3 | top |  |
| 12 | Nagmara's Whipping Belt (11866) | 8.4 |  |  |  | 8.4 | 7.8 | 8.2 | 8.6 | 7.4 | top |  |
| 13 | Belt of the Trickster (22325) | 6.1 |  |  |  | 6.1 | 5.8 | 6.0 | 8.5 | 7.6 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 7.5 |  |  |  | 7.5 | 6.8 | 7.2 | 8.4 | 7.5 | top |  |
| 15 | Serpentine Sash (13118) | 6.7 |  |  |  | 6.7 | 6.5 | 6.5 | 8.4 | 7.2 | top |  |
| 16 | Might of the Timbermaw (19044) | 6.8 |  |  |  | 6.8 | 6.8 | 6.5 | 8.4 | 7.5 | top |  |
| 17 | Shadowcraft Belt (16713) | 6.2 |  |  | 0.5 | 6.7 | 6.5 | 6.6 | 8.3 | 7.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Stormpike Leather Girdle (19093) | 6.8 |  |  |  | 6.8 | 6.7 | 6.7 | 8.2 | 6.9 | top |  |
| 19 | Cadaverous Belt (14636) | 6.8 |  |  | 0.6 | 7.4 | 7.2 | 7.0 | 8.2 | 7.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Hivethrasher's Girdle (275614) | 6.8 |  |  |  | 6.8 | 6.5 | 6.7 | 8.1 | 6.3 | top, guide |  |
| 21 | Girdle of Beastial Fury (11686) | 7.8 |  |  |  | 7.8 | 7.7 | 7.6 | 8.0 | 7.0 | top |  |
| 22 | Cloudrunner Girdle (13252) | 6.4 |  |  |  | 6.4 | 6.3 | 6.2 | 7.9 | 7.0 | top, guide |  |
| 23 | Elderwild Waistcord (279252) | 7.0 |  |  |  | 7.0 | 6.8 | 6.9 | 7.8 | 5.7 | top |  |
| 24 | Adventurer's Belt of the Champion (10259, suffix 990374) | 7.0 |  |  |  | 7.0 | 6.8 | 6.9 | 7.5 | 6.0 | top |  |
| 24 | Adventurer's Belt of the Monkey (10259, suffix 621) | 5.9 |  |  |  | 5.9 | 5.5 | 5.8 | 7.7 | 6.5 | top |  |
| 25 | Supreme Sash of the Champion (15434, suffix 990374) | 7.0 |  |  |  | 7.0 | 6.7 | 6.8 | 7.4 | 6.0 | top |  |
| 26 | Highlander's Leather Girdle (20045) | 6.9 |  |  | 0.2 | 7.2 | 7.5 | 6.8 | 7.6 | 6.0 | top |  |
| 28 | Mighty Girdle of the Champion (10145, suffix 990438) | 6.8 |  |  |  | 6.8 | 6.5 | 6.7 | 7.2 | 5.8 | top |  |
| 30 | Flamescarred Girdle (13526) | 6.9 |  |  |  | 6.9 | 6.3 | 6.8 | 7.1 | 5.9 | top |  |
| 37 | Feralheart Sash (226772) | 5.9 |  |  | 0.3 | 6.2 | 6.3 | 6.1 | 6.7 | 5.1 | set partner |  |
| 39 | Highlander's Lizardhide Girdle (20046) | 6.0 |  |  | 0.2 | 6.2 | 6.2 | 6.0 | 6.6 | 5.0 | set partner |  |
| 48 | Feralheart Cord (226780) | 5.5 |  |  | 0.3 | 5.9 | 5.7 | 5.8 | 6.3 | 4.9 | set partner |  |
| 57 | Wildheart Belt (16716) | 4.8 |  |  | 0.5 | 5.3 | 5.1 | 5.2 | 5.7 | 4.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Belt (16702) | 3.1 |  |  | 0.3 | 3.5 | 3.2 | 3.4 | 3.8 | 2.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 2.6 |  |  | 0.3 | 3.0 | 2.8 | 2.9 | 3.1 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 2.3 |  |  | 0.3 | 2.6 | 2.5 | 2.6 | 2.8 | 2.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 15.4 |  |  | 1.3 | 16.8 | 16.1 | 16.4 | 19.1 | 16.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 15.7 |  |  |  | 15.7 | 14.7 | 15.0 | 17.6 | 14.8 | top, guide |  |
| 3 | Nightsaber Leggings (279488) | 13.4 |  |  |  | 13.4 | 13.9 | 12.2 | 17.1 | 14.3 | top |  |
| 4 | Dusksong Dungarees (278294) | 13.4 |  |  |  | 13.4 | 12.8 | 12.8 | 17.1 | 13.9 | top |  |
| 5 | Sentinel's Leather Pants (22749) | 12.8 |  |  |  | 12.8 | 12.5 | 12.7 | 16.6 | 13.6 | top |  |
| 6 | Grovekeeper Leggings (273896) | 13.2 |  |  | 1.3 | 14.6 | 14.1 | 14.3 | 16.5 | 14.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Feralheart Legguards (226799) | 14.3 |  |  | 0.3 | 14.7 | 13.9 | 14.3 | 16.2 | 13.7 | top, guide |  |
| 8 | Leggings of Forgotten Duty (278248) | 15.8 |  |  |  | 15.8 | 14.8 | 15.2 | 16.1 | 13.7 | top |  |
| 9 | Leggings of the White Summit (278319) | 13.8 |  |  |  | 13.8 | 15.6 | 12.2 | 15.0 | 11.6 | top |  |
| 10 | Grovekeeper Kilt (280995) | 12.6 |  |  | 0.2 | 12.8 | 12.6 | 12.4 | 15.1 | 12.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Sentinel's Lizardhide Pants (22750) | 12.3 |  |  |  | 12.3 | 12.2 | 11.9 | 14.1 | 11.4 | top |  |
| 12 | Warstrife Leggings (11821) | 12.0 |  |  |  | 12.0 | 10.9 | 11.6 | 13.9 | 12.2 | top, guide |  |
| 13 | Grovekeeper Kilt (273888) | 11.1 |  |  | 0.2 | 11.3 | 11.1 | 10.9 | 13.2 | 11.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Plaguehound Leggings (18736) | 9.7 |  |  |  | 9.7 | 10.3 | 8.7 | 12.9 | 11.6 | top |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 10.8 |  |  |  | 10.8 | 10.0 | 10.8 | 12.8 | 11.2 | top |  |
| 16 | Shadowcraft Pants (16709) | 8.9 |  |  | 0.5 | 9.4 | 9.0 | 9.4 | 12.3 | 10.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Grovekeeper Trousers (281001) | 10.6 |  |  | 1.1 | 11.6 | 11.1 | 11.3 | 12.3 | 9.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Warbear Woolies (15065) | 9.7 |  |  |  | 9.7 | 9.8 | 9.4 | 11.8 | 10.4 | top, guide |  |
| 19 | Feralheart Trousers (226791) | 9.9 |  |  | 0.3 | 10.3 | 10.1 | 10.0 | 11.8 | 9.9 | top |  |
| 20 | Cured Staghide Leggings (276339) | 10.1 |  |  |  | 10.1 | 9.2 | 10.1 | 11.6 | 10.3 | top |  |
| 21 | Cadaverous Leggings (14638) | 10.0 |  |  | 0.6 | 10.6 | 10.4 | 10.1 | 11.6 | 9.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Unbridled Leggings (18298) | 11.1 |  |  |  | 11.1 | 10.4 | 10.9 | 11.4 | 9.7 | top |  |
| 23 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 10.6 |  |  |  | 10.6 | 10.1 | 10.3 | 11.1 | 9.1 | top |  |
| 24 | Cabochon-Stitched Leggings (278663) | 10.4 |  |  |  | 10.4 | 10.3 | 10.1 | 11.4 | 8.4 | top |  |
| 25 | Blademaster Leggings (12963) | 9.7 |  |  |  | 9.7 | 10.2 | 8.0 | 11.4 | 10.4 | top |  |
| 26 | Grovekeeper Legguards (280971) | 10.6 |  |  |  | 10.6 | 10.1 | 10.2 | 11.2 | 8.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 27 | Crypt Stalker Leggings (13531) | 10.7 |  |  |  | 10.7 | 9.9 | 10.4 | 11.2 | 9.4 | top |  |
| 29 | Mighty Leggings of the Champion (10152, suffix 990575) | 10.5 |  |  |  | 10.5 | 9.9 | 10.2 | 10.9 | 9.0 | top |  |
| 33 | Devilsaur Leggings (15062) | 9.2 |  |  | 1.0 | 10.2 | 10.6 | 9.9 | 10.8 | 8.8 | top |  |
| 34 | Grovekeeper Trousers (273884) | 9.1 |  |  | 1.1 | 10.2 | 9.7 | 9.9 | 10.8 | 8.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Dreadspun Legwraps (278934) | 8.9 |  |  |  | 8.9 | 10.7 | 7.2 | 10.0 | 7.3 | top |  |
| 41 | Grovekeeper Legguards (273892) | 9.1 |  |  |  | 9.1 | 8.7 | 8.8 | 9.8 | 7.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Defias Enforcer's Legguards (276746) | 7.5 |  |  |  | 7.5 | 8.3 | 6.5 | 9.4 | 8.7 | unvalued: set not in the sim |  |
| 46 | Wildheart Kilt (16719) | 8.4 |  |  | 0.5 | 8.9 | 8.8 | 8.7 | 9.4 | 7.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Feralheart Pants (226787) | 8.2 |  |  | 0.3 | 8.6 | 8.2 | 8.4 | 9.1 | 7.1 | set partner |  |
| 61 | Feralheart Kilt (226779) | 8.0 |  |  | 0.3 | 8.3 | 8.0 | 8.2 | 8.8 | 7.0 | set partner |  |
| 68 | Stormshroud Pants (15057) | 7.2 |  |  | 0.1 | 7.4 | 7.3 | 7.0 | 8.4 | 7.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 102 | Magister's Leggings (16687) | 5.5 |  |  | 0.3 | 5.8 | 6.7 | 4.8 | 6.2 | 4.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 4.9 |  |  | 0.3 | 5.2 | 5.0 | 5.2 | 5.8 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | The Postmaster's Trousers (13389) | 4.5 |  |  | 0.4 | 5.0 | 4.8 | 4.8 | 5.3 | 4.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Skirt (16694) | 4.5 |  |  | 0.3 | 4.8 | 4.7 | 4.8 | 5.2 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 12.7 |  |  | 1.3 | 13.9 | 14.4 | 12.8 | 14.4 | 12.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 13.5 |  |  |  | 13.5 | 14.3 | 12.0 | 14.2 | 11.7 | top |  |
| 3 | Drudge Boots (21532) | 10.7 |  |  |  | 10.7 | 10.4 | 10.4 | 12.9 | 11.1 | top |  |
| 4 | Grovekeeper Treads (273899) | 11.1 |  |  | 1.3 | 12.4 | 12.8 | 11.4 | 12.8 | 11.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Stillwater Striders (278930) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | 12.7 | 10.8 | top |  |
| 6 | Grovekeeper Sandals (280996) | 9.7 |  |  | 0.2 | 9.9 | 9.7 | 9.7 | 12.4 | 10.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Foreststalker Treads (278480) | 9.6 |  |  |  | 9.6 | 9.4 | 9.5 | 12.4 | 10.2 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 9.1 |  |  |  | 9.1 | 8.6 | 9.1 | 12.3 | 11.1 | top |  |
| 9 | Feralheart Treads (226803) | 10.3 |  |  | 0.3 | 10.7 | 10.2 | 10.3 | 12.1 | 9.8 | top, guide |  |
| 10 | Summitrider Footpads (278274) | 9.9 |  |  |  | 9.9 | 11.8 | 7.8 | 10.7 | 8.2 | top |  |
| 11 | Grovekeeper Sandals (273891) | 8.5 |  |  | 0.2 | 8.8 | 8.5 | 8.6 | 10.9 | 9.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Ash Covered Boots (18716) | 8.5 |  |  |  | 8.5 | 7.5 | 8.2 | 10.8 | 9.8 | top, guide |  |
| 13 | Grovekeeper Stompers (281002) | 8.9 |  |  | 1.1 | 9.9 | 10.8 | 8.7 | 10.5 | 8.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Highlander's Leather Boots (20052) | 8.4 |  |  | 0.2 | 8.7 | 8.4 | 8.5 | 10.4 | 8.6 | top |  |
| 15 | Boots of Ferocity (22472) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | 10.3 | 9.1 | top, guide |  |
| 16 | Dawn Treaders (19052) | 8.1 |  |  |  | 8.1 | 7.8 | 7.8 | 9.9 | 8.3 | top |  |
| 17 | Grovewalker Treads (278211) | 8.0 |  |  |  | 8.0 | 9.0 | 6.9 | 9.9 | 9.2 | top |  |
| 18 | Shadowcraft Boots (16711) | 7.0 |  |  | 0.5 | 7.5 | 7.5 | 7.2 | 9.9 | 8.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Highlander's Lizardhide Boots (20053) | 8.2 |  |  | 0.2 | 8.4 | 8.2 | 8.2 | 9.8 | 7.9 | top |  |
| 20 | Feralheart Walkers (226794) | 8.0 |  |  | 0.3 | 8.3 | 8.1 | 8.1 | 9.8 | 8.3 | top |  |
| 21 | Dunestalker's Boots (20715) | 7.5 |  |  |  | 7.5 | 7.3 | 7.4 | 9.7 | 8.6 | top |  |
| 22 | Grovekeeper Stompers (273887) | 7.8 |  |  | 1.1 | 8.8 | 9.6 | 7.8 | 9.3 | 7.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 23 | Cadaverous Walkers (14641) | 8.3 |  |  | 0.6 | 8.8 | 8.7 | 8.6 | 9.6 | 7.4 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 24 | Mongoose Boots (18506) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | 9.6 | 8.6 | top |  |
| 25 | Ravasaur Hide Footpads (279905) | 9.1 |  |  |  | 9.1 | 8.6 | 8.9 | 9.3 | 7.9 | top |  |
| 27 | Rootbinder's Boots (278456) | 8.4 |  |  |  | 8.4 | 8.0 | 8.2 | 9.1 | 6.8 | top |  |
| 29 | Coal Miner Boots (18043) | 8.6 |  |  |  | 8.6 | 8.2 | 8.4 | 9.0 | 7.4 | top |  |
| 36 | Grovekeeper Boots (280967) | 7.9 |  |  |  | 7.9 | 7.5 | 7.7 | 8.4 | 6.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 7.0 |  |  |  | 7.0 | 6.9 | 6.7 | 7.5 | 5.8 | unvalued: set not in the sim |  |
| 56 | Grovekeeper Boots (273895) | 7.0 |  |  |  | 7.0 | 6.6 | 6.8 | 7.3 | 5.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 59 | Feralheart Galoshes (226774) | 6.5 |  |  | 0.3 | 6.8 | 6.5 | 6.6 | 7.1 | 5.7 | set partner |  |
| 60 | Feralheart Sandals (226781) | 6.4 |  |  | 0.3 | 6.8 | 6.5 | 6.6 | 7.1 | 5.6 | set partner |  |
| 68 | Wildheart Boots (16715) | 5.8 |  |  | 0.5 | 6.3 | 6.0 | 6.2 | 6.7 | 5.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Sandals (16704) | 4.5 |  |  | 0.3 | 4.8 | 4.6 | 4.7 | 5.3 | 3.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | The Postmaster's Treads (13391) | 4.2 |  |  | 0.4 | 4.5 | 4.3 | 4.5 | 5.0 | 3.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 3.5 |  |  | 0.3 | 3.8 | 3.6 | 3.7 | 4.0 | 3.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 3.2 |  |  | 0.3 | 3.5 | 3.4 | 3.5 | 3.8 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Stormcloth Boots (10039) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 3.4 | 2.5 | unvalued: set not in the sim |  |

## finger (42 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 5.8 |  |  |  | 5.8 | 5.5 | 5.8 | 6.3 | 5.1 | top, current |  |
| 2 | Warden's Signet of Vigilance (275984) | 5.4 |  |  |  | 5.4 | 4.7 | 5.0 | 5.8 | 4.3 | top, guide |  |
| 3 | Gloomrunner's Ring (278426) | 3.8 |  |  |  | 3.8 | 5.5 | 2.4 | 5.6 | 4.7 | top, current |  |
| 4 | The Uncertain Circle (278945) | 3.1 |  |  |  | 3.1 | 2.8 | 2.8 | 5.5 | 4.5 | top |  |
| 5 | Band of Fallen Ambition (280212) | 3.2 |  |  |  | 3.2 | 5.4 | 1.6 | 4.7 | 4.7 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 5.0 |  |  |  | 5.0 | 4.3 | 4.6 | 5.3 | 4.1 | top |  |
| 7 | Warden's Signet of Ferocity (275981) | 3.9 |  |  |  | 3.9 | 5.3 | 2.8 | 4.5 | 3.4 | top |  |
| 8 | Watcher's Signet of Ferocity (275976) | 3.5 |  |  |  | 3.5 | 4.8 | 2.4 | 4.0 | 3.0 | top |  |
| 9 | Don Julio's Band (19325) | 3.2 |  |  |  | 3.2 | 4.8 | 2.1 | 3.8 | 2.6 | top, guide |  |
| 10 | Ring of Last Light (278311) | 3.4 |  |  |  | 3.4 | 4.8 | 2.5 | 3.9 | 2.8 | top |  |
| 11 | Tracker's Signet of Vigilance (275975) | 4.5 |  |  |  | 4.5 | 3.9 | 4.0 | 4.8 | 3.6 | top |  |
| 12 | Ring of Root and Star (278506) | 4.2 |  |  |  | 4.2 | 3.9 | 3.7 | 4.7 | 3.3 | top |  |
| 13 | Basaltus' Seal (278269) | 4.2 |  |  |  | 4.2 | 4.0 | 4.1 | 4.5 | 3.8 | top |  |
| 14 | Ring of Awareness (272409) | 4.3 |  |  |  | 4.3 | 4.0 | 4.3 | 4.5 | 4.0 | top, guide |  |
| 15 | Cutthroat's Signet (272408) | 2.7 |  |  |  | 2.7 | 3.8 | 1.8 | 4.4 | 3.9 | top, guide |  |
| 16 | Tracker's Signet of Ferocity (275972) | 3.1 |  |  |  | 3.1 | 4.4 | 1.9 | 3.5 | 2.6 | top |  |
| 17 | Myrmidon's Signet (2246) | 3.1 |  |  |  | 3.1 | 3.2 | 3.0 | 4.4 | 3.5 | top |  |
| 18 | Band of the Steadfast Hero (22331) | 4.0 |  |  |  | 4.0 | 3.6 | 3.9 | 4.2 | 3.6 | top, guide |  |
| 19 | Initiate's Signet of Ferocity (275968) | 2.9 |  |  |  | 2.9 | 4.2 | 1.8 | 3.2 | 2.5 | top |  |
| 20 | Drakeclaw Band of Eluding (10795, suffix 1769) | 2.2 |  |  |  | 2.2 | 1.6 | 2.0 | 3.6 | 4.1 | top |  |
| 20 | Drakeclaw Band of Stamina (10795, suffix 287) | 3.0 |  |  |  | 3.0 | 2.8 | 3.0 | 3.5 | 2.6 | top |  |
| 20 | Drakeclaw Band of the Monkey (10795, suffix 610) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 4.0 | 3.5 | top |  |
| 21 | Ezra's Seal of Authenticity (276396) | 3.2 |  |  |  | 3.2 | 3.0 | 3.0 | 4.0 | 3.4 | top |  |
| 22 | Initiate's Signet of Vigilance (275971) | 3.7 |  |  |  | 3.7 | 3.1 | 3.2 | 3.9 | 2.9 | top |  |
| 23 | Band of the Bound Wyrm (278395) | 2.4 |  |  |  | 2.4 | 3.9 | 1.1 | 2.7 | 1.9 | top |  |
| 24 | Band of Flesh (13373) | 3.0 |  |  |  | 3.0 | 2.9 | 2.9 | 3.8 | 2.6 | top, guide |  |
| 25 | Venomvessel Ring (280015) | 2.5 |  |  |  | 2.5 | 3.8 | 1.4 | 3.0 | 2.0 | top |  |
| 26 | Signet of Darkhallow (278981) | 2.4 |  |  |  | 2.4 | 3.6 | 1.1 | 2.8 | 2.2 | top |  |
| 27 | Purified Loop (278927) | 3.4 |  |  |  | 3.4 | 3.0 | 3.4 | 3.6 | 3.0 | top |  |
| 29 | Naglering (11669) | 3.3 | 0.1 |  |  | 3.4 | 3.0 | 3.4 | 3.6 | 2.9 | top, guide |  |
| 30 | Innervating Band (18701) | 1.9 |  |  |  | 1.9 | 1.8 | 1.9 | 3.6 | 3.2 | top |  |
| 31 | Ouroboros Ring (260216) | 3.0 |  |  |  | 3.0 | 3.0 | 2.9 | 3.6 | 2.4 | top, guide |  |
| 32 | Protector's Band (19514) | 2.2 |  |  |  | 2.2 | 2.4 | 2.2 | 3.6 | 3.2 | top |  |
| 33 | Band of the Better Half (284716) | 3.2 |  |  |  | 3.2 | 3.1 | 2.5 | 3.5 | 2.4 | top |  |
| 34 | Ring of Demonic Potency (18315) | 3.3 |  |  |  | 3.3 | 2.9 | 3.3 | 3.5 | 3.0 | top, guide |  |
| 36 | Opal Ring of the Champion (11980, suffix 990417) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | 3.1 | 2.5 | top |  |
| 37 | Magma Forged Band (22255) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 3.2 | 3.0 | top |  |
| 38 | Prismatic Band of Eluding (12017, suffix 1772) | 1.1 |  |  |  | 1.1 | 0.7 | 0.9 | 2.8 | 3.1 | top |  |
| 40 | Ring of Binding (18813) | 3.0 |  |  |  | 3.0 | 2.6 | 2.8 | 3.1 | 2.8 | top |  |
| 41 | Ring of Protection (15855) | 2.6 |  |  |  | 2.6 | 2.5 | 2.5 | 3.1 | 1.9 | guide |  |
| 125 | The Postmaster's Seal (13392) | 0.8 |  |  | 0.4 | 1.1 | 1.1 | 1.1 | 1.4 | 1.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 154 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | top, guide |  |
| 2 | Cannonball Runner (13382) | 0.5 | 7.2 |  |  | 7.7 | 8.3 | 7.2 | 7.8 | 7.7 | top, current |  |
| 3 | Infernal Lasso (219345) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.3 | 4.7 |  |  | 5.0 | 5.0 | 5.0 | 5.0 | 5.2 | top |  |
| 5 | Blackhand's Breadth (13965) | 0.6 | 4.2 |  |  | 4.8 | 5.0 | 4.8 | 4.9 | 4.5 | top |  |
| 6 | Everlook Delivery Bot (274760) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top |  |
| 7 | Seed of Eternity (278208) | 4.2 |  |  |  | 4.2 | 3.6 | 4.2 | 4.2 | 3.9 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 3.8 |  |  |  | 3.8 | 3.1 | 3.9 | 3.4 | 3.8 | top, guide |  |
| 9 | The Hanging Thread (278939) | 2.9 |  |  |  | 2.9 | 3.0 | 2.7 | 3.4 | 2.6 | top |  |
| 10 | Stormpike Insignia Rank 6 (17904) | 1.3 |  |  |  | 1.3 | 0.5 | 0.8 | 2.9 | 3.4 | top, unvalued: unmodelled use |  |
| 11 | Adaptive Combat Assistant (272437) | 0.8 | 2.5 |  |  | 3.2 | 3.0 | 2.8 | 3.2 | 2.8 | top, guide |  |
| 12 | Smokey's Lighter (13171) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top |  |
| 13 | Prism of Duality (278304) | 1.2 |  |  |  | 1.2 | 2.6 | 0.1 | 1.3 | 1.1 | top |  |
| 14 | Eye of the Beast (13968) | 0.6 | 1.6 |  |  | 2.2 | 2.5 | 2.2 | 2.4 | 2.0 | top |  |
| 15 | Left Tusk of Umbrinoth (278990) | 1.1 |  |  |  | 1.1 | 2.5 | 0.1 | 1.2 | 1.0 | top |  |
| 16 | Onyxia Blood Talisman (18406) | 2.4 |  |  |  | 2.4 | 1.9 | 2.4 | 2.1 | 2.4 | top |  |
| 17 | The Lion Horn of Stormwind (14557) | 2.3 |  |  |  | 2.3 | 1.9 | 2.4 | 2.1 | 2.3 | top, guide |  |
| 18 | Darkmoon Card: Heroism (19287) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | top, current |  |
| 19 | Smolderweb's Eye (13213) | 1.1 |  |  |  | 1.1 | 2.3 | 0.1 | 1.1 | 1.0 | top |  |
| 20 | Heart of Wyrmthalak (22321) | 0.1 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | top, guide |  |
| 21 | Demon's Blood (10779) | 1.9 |  |  |  | 1.9 | 1.6 | 1.9 | 2.0 | 1.9 | top |  |
| 22 | Cleansed Vilebranch Medallion (270275) | 1.1 |  |  |  | 1.1 | 2.0 | 0.3 | 1.1 | 1.0 | top, guide |  |
| 23 | Volunteer's Lucky Seal (271906) | 1.6 |  |  |  | 1.6 | 1.6 | 1.5 | 2.0 | 1.3 | top |  |
| 24 | Talisman of Arathor (20071) | 1.6 |  |  |  | 1.6 | 1.4 | 1.5 | 1.9 | 1.1 | top, unvalued: unmodelled use |  |
| 25 | Golden Banana (270226) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | top |  |
| 26 | Hand of Justice (11815) | 0.3 | 1.4 |  |  | 1.7 | 1.8 | 1.6 | 1.7 | 1.7 | top, guide |  |
| 27 | Fingerbreaker Stamp (276743) | 1.7 |  |  |  | 1.7 | 1.4 | 1.8 | 1.6 | 1.7 | top |  |
| 29 | Mark of Tyranny (13966) | 0.7 |  |  |  | 0.7 | 0.2 | 0.4 | 1.4 | 1.7 | guide |  |
| 30 | Stormpike Insignia Rank 3 (17901) | 0.7 |  |  |  | 0.7 | 0.2 | 0.4 | 1.4 | 1.7 | unvalued: unmodelled use |  |
| 31 | Stormpike Insignia Rank 4 (17902) | 0.7 |  |  |  | 0.7 | 0.2 | 0.4 | 1.4 | 1.7 | unvalued: unmodelled use |  |
| 32 | Stormpike Insignia Rank 5 (17903) | 0.7 |  |  |  | 0.7 | 0.2 | 0.4 | 1.4 | 1.7 | unvalued: unmodelled use |  |
| 33 | Arena Grand Master (19024) | 0.7 |  |  |  | 0.7 | 0.2 | 0.4 | 1.4 | 1.7 | unvalued: unmodelled use |  |
| 34 | Darkmoon Card: Maelstrom (19289) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | guide |  |
| 35 | Talisman of Arathor (21117) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.6 | 0.9 | unvalued: unmodelled use |  |
| 39 | Force of Will (11810) | 1.1 | 0.1 |  |  | 1.3 | 1.1 | 1.4 | 1.2 | 1.3 | guide |  |
| 40 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 0.9 | 0.9 | 1.4 | 1.1 | unvalued: unmodelled use |  |
| 43 | Mark of the Chosen (17774) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | guide |  |
| 55 | Vigilance Charm (18370) | 0.6 |  |  |  | 0.6 | 0.8 | 0.5 | 0.6 | 0.6 | guide |  |
| 57 | Smoking Heart of the Mountain (11811) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | 0.6 | 0.6 | guide |  |
| 67 | Bolt's Charged Eyeball (280032) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | guide |  |
| 69 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.2 | 0.1 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 83 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 84 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 111 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 118 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 119 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (75 of 913 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 1.2 | 15.8 |  |  | 17.1 | 17.2 | 16.9 | 17.5 | 17.6 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 9.3 |  |  |  | 9.3 | 8.8 | 9.2 | 11.2 | 9.5 | top, top two-hand, guide | yes |
| 3 | Ancient Verdict (278991) | 7.3 |  |  |  | 7.3 | 7.1 | 7.0 | 8.1 | 6.5 | top, top two-hand |  |
| 4 | Unyielding Maul (18531) | 7.3 |  |  |  | 7.3 | 6.7 | 7.3 | 8.0 | 6.2 | top, top two-hand, guide |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 4.7 |  |  |  | 4.7 | 4.8 | 4.6 | 7.7 | 6.8 | top, top two-hand |  |
| 6 | Drazhuul, Harvester of Empires (278678) | 5.2 |  |  |  | 5.2 | 7.4 | 3.3 | 5.8 | 4.5 | top, top two-hand |  |
| 7 | Worldspine Maul (278427) | 6.0 |  |  |  | 6.0 | 6.5 | 5.7 | 7.2 | 4.8 | top, top two-hand, current |  |
| 8 | Ice Barbed Spear (19106) | 4.3 |  |  |  | 4.3 | 4.3 | 4.3 | 7.0 | 6.1 | top, top two-hand |  |
| 9 | Strataspike (278614) | 3.5 |  |  |  | 3.5 | 3.7 | 3.6 | 6.6 | 5.7 | top, top two-hand |  |
| 10 | Tuskblade Halberd (280059) | 4.3 |  |  |  | 4.3 | 3.8 | 3.5 | 6.3 | 4.5 | top, top two-hand, guide |  |
| 11 | Impervious Giant (11921) | 4.5 |  |  |  | 4.5 | 6.0 | 3.4 | 5.4 | 3.4 | top, top two-hand, guide |  |
| 12 | Thorium Poleaxe (250615) | 3.3 |  |  |  | 3.3 | 3.4 | 3.3 | 6.0 | 5.8 | top, top two-hand |  |
| 13 | Soulrip Staff (278229) | 4.7 |  |  |  | 4.7 | 5.2 | 4.6 | 6.0 | 3.5 | top, top two-hand |  |
| 14 | Abysswalker Greathammer (280206) | 4.8 | 0.1 |  |  | 5.0 | 5.2 | 4.7 | 5.7 | 4.2 | top, top two-hand |  |
| 15 | Ironbark Staff (20069) | 4.5 |  |  |  | 4.5 | 5.1 | 4.5 | 5.7 | 3.3 | top |  |
| 16 | Bear Poking Stick (274419) | 3.0 |  |  |  | 3.0 | 3.1 | 3.1 | 5.7 | 5.5 | top, top two-hand |  |
| 17 | Parallax (278671) | 4.4 |  |  |  | 4.4 | 4.7 | 3.9 | 5.7 | 3.5 | top |  |
| 18 | Headspike (10799) | 5.2 |  |  |  | 5.2 | 5.0 | 5.1 | 5.6 | 4.7 | top, top two-hand |  |
| 19 | Beastslayer's Trident (279910) | 2.9 |  |  |  | 2.9 | 4.7 | 1.4 | 5.5 | 5.5 | top, top two-hand |  |
| 20 | Fierce Mauler of the Champion (15266, suffix 990575) | 5.0 |  |  |  | 5.0 | 4.7 | 4.8 | 5.5 | 4.3 | top, top two-hand |  |
| 20 | Fierce Mauler of the Monkey (15266, suffix 635) | 3.2 |  |  |  | 3.2 | 3.0 | 3.2 | 5.5 | 4.6 | top |  |
| 21 | Brutehammer of the Champion (15267, suffix 990575) | 5.0 |  |  |  | 5.0 | 4.7 | 4.8 | 5.5 | 4.3 | top, top two-hand |  |
| 21 | Brutehammer of the Monkey (15267, suffix 635) | 3.2 |  |  |  | 3.2 | 3.0 | 3.2 | 5.5 | 4.6 | top |  |
| 22 | The Unstoppable Force (19323) | 4.3 |  |  |  | 4.3 | 5.2 | 4.2 | 5.2 | 3.5 | top, top two-hand, guide: unmodelled chance on hit |  |
| 23 | Painbringer of the Champion (15265, suffix 990546) | 4.3 |  |  |  | 4.3 | 4.2 | 4.2 | 4.8 | 3.8 | top |  |
| 23 | Painbringer of the Monkey (15265, suffix 632) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 5.2 | 4.3 | top |  |
| 24 | Magus Long Staff of the Monkey (15276, suffix 632) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 5.2 | 4.3 | top |  |
| 27 | Headmaster's Charge (13937) | 3.8 | 0.2 |  |  | 4.0 | 3.9 | 3.9 | 5.0 | 3.1 | top |  |
| 28 | Legionite Glaive (250619) | 3.3 |  |  |  | 3.3 | 4.8 | 2.2 | 4.9 | 5.0 | top |  |
| 29 | Gallowsbough (278664) | 3.9 |  |  |  | 3.9 | 4.2 | 3.8 | 5.0 | 2.9 | top |  |
| 30 | Backbreaker of the Champion (15264, suffix 990516) | 4.2 |  |  |  | 4.2 | 4.0 | 4.1 | 4.6 | 3.7 | top |  |
| 31 | Hammer of Thundering Hooves (280018) | 4.2 |  |  |  | 4.2 | 4.8 | 3.9 | 4.8 | 3.5 | top |  |
| 32 | Huntsman's Harpoon (22314) | 1.4 |  |  |  | 1.4 | 1.4 | 1.6 | 4.3 | 4.8 | top |  |
| 33 | Lord Valthalak's Staff of Command (22335) | 3.7 |  |  |  | 3.7 | 4.8 | 2.6 | 4.5 | 3.0 | top |  |
| 43 | Greenhammer (279261) | 3.0 |  |  |  | 3.0 | 4.0 | 1.9 | 4.2 | 3.4 | top one-hand, guide |  |
| 45 | Secare'alas, Edge of Shattering Skies (278461) | 2.4 | 0.2 |  |  | 2.6 | 4.1 | 1.3 | 3.0 | 2.2 | top one-hand |  |
| 49 | Flame Wrath (11809) | 2.8 | 0.6 |  |  | 3.3 | 3.4 | 3.1 | 3.9 | 2.8 | guide |  |
| 50 | Stormwraith's Talon (278220) | 2.8 |  |  |  | 2.8 | 2.5 | 2.2 | 3.8 | 2.5 | top one-hand |  |
| 54 | Dream's Divide (279513) | 2.4 |  |  |  | 2.4 | 3.5 | 1.4 | 2.9 | 1.9 | top one-hand |  |
| 55 | Mastersmith's Hammer (18048) | 2.3 |  |  |  | 2.3 | 3.5 | 1.2 | 2.7 | 1.9 | top one-hand |  |
| 62 | Bloodfist (11744) | 1.1 | 2.0 |  |  | 3.1 | 3.1 | 3.0 | 3.3 | 3.0 | top one-hand |  |
| 63 | Spire of the Stoneshaper (12532) | 2.5 |  |  |  | 2.5 | 2.5 | 2.5 | 3.2 | 1.9 | unvalued: unmodelled use |  |
| 65 | Bandalar's Grasp (278209) | 1.9 |  |  |  | 1.9 | 3.1 | 0.8 | 2.1 | 1.6 | top one-hand |  |
| 67 | Scarlet Kris (5267) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 3.0 | 2.5 | top one-hand |  |
| 70 | Edge of Obsession (278670) | 1.4 |  |  |  | 1.4 | 1.4 | 1.5 | 3.0 | 2.8 | top one-hand |  |
| 76 | Timeworn Mace (18376) | 2.3 |  |  |  | 2.3 | 2.4 | 2.2 | 2.7 | 1.9 | top one-hand |  |
| 77 | Sentinel's Blade (19546) | 1.2 |  |  |  | 1.2 | 1.2 | 1.4 | 2.7 | 2.5 | top one-hand |  |
| 78 | Bagh Nakh (250618) | 1.2 |  |  |  | 1.2 | 1.2 | 1.4 | 2.7 | 2.5 | top one-hand |  |
| 80 | Dire Nail of the Monkey (10828, suffix 603) | 1.6 |  |  |  | 1.6 | 1.4 | 1.6 | 2.6 | 2.2 | top one-hand |  |
| 83 | Shadowblade (2163) | 1.2 | 0.1 |  |  | 1.4 | 2.5 | 0.5 | 1.9 | 1.8 | top one-hand |  |
| 87 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 2.3 |  |  |  | 2.3 | 2.2 | 2.2 | 2.5 | 2.0 | top one-hand |  |
| 90 | Might of Hakkar (10838) | 1.9 |  |  |  | 1.9 | 2.5 | 1.4 | 2.3 | 1.5 | top one-hand |  |
| 91 | Blade of the New Moon (18372) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.4 | top one-hand |  |
| 92 | Sentinel's Blade (19547) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | 2.4 | 2.2 | top one-hand |  |
| 93 | Lefty's Brass Knuckle (22317) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | 2.2 | 2.4 | top one-hand |  |
| 94 | Hammer of the Vesper (18683) | 2.0 |  |  |  | 2.0 | 2.1 | 1.9 | 2.4 | 1.6 | top one-hand |  |
| 96 | Willey's Back Scratcher (22404) | 1.9 |  |  |  | 1.9 | 2.0 | 1.9 | 2.4 | 1.6 | top one-hand |  |
| 97 | Guerrilla's Jagged Mace (271936) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.6 | top one-hand |  |
| 117 | Vilerend Slicer (11603) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | top one-hand |  |
| 126 | Fist of Stone (17733) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 1.8 | 1.1 | unvalued: unmodelled chance on hit |  |
| 150 | Enchanted Azsharite Felbane Staff (10698) | 1.1 |  |  |  | 1.1 | 1.4 | 0.9 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 160 | Hammer of the Titans (12796) | 0.9 |  |  |  | 0.9 | 1.1 | 0.8 | 0.8 | 0.9 | unvalued: unmodelled chance on hit |  |
| 182 | Eskhandar's Right Claw (18203) | 0.0 | 0.8 |  | 0.1 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | set partner |  |
| 200 | Enchanted Azsharite Felbane Dagger (10697) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 202 | Fist of the Damned (10804) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | 0.6 | 0.6 | unvalued: unmodelled chance on hit |  |
| 212 | Fist of Stone (17943) | 0.4 |  |  |  | 0.4 | 0.4 | 0.3 | 0.5 | 0.2 | unvalued: unmodelled chance on hit |  |
| 223 | Smoldering Claw (12243) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 224 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 225 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 227 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 229 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 230 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 235 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (56 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of Stamina (15941, suffix 333) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | 2.5 | 1.6 | top |  |
| 1 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 2.0 |  |  |  | 2.0 | 2.2 | 1.9 | 2.4 | 1.8 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 3.4 | 2.8 | top |  |
| 2 | Master's Rod of Stamina (15942, suffix 333) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | 2.5 | 1.6 | top |  |
| 2 | Master's Rod of the Bear (15942, suffix 1209) | 2.0 |  |  |  | 2.0 | 2.2 | 1.9 | 2.4 | 1.8 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 3.4 | 2.8 | top |  |
| 3 | Eternal Rod of Stamina (15989, suffix 333) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | 2.5 | 1.6 | top |  |
| 3 | Eternal Rod of the Bear (15989, suffix 1209) | 2.0 |  |  |  | 2.0 | 2.2 | 1.9 | 2.4 | 1.8 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 3.4 | 2.8 | top |  |
| 4 | Elegant Scepter of Stamina (15940, suffix 287) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.4 | top |  |
| 4 | Elegant Scepter of the Bear (15940, suffix 1206) | 1.9 |  |  |  | 1.9 | 2.0 | 1.8 | 2.2 | 1.6 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 3.0 | 2.5 | top |  |
| 5 | Bonecaster's Star of Stamina (15986, suffix 287) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.4 | top |  |
| 5 | Bonecaster's Star of the Bear (15986, suffix 1206) | 1.9 |  |  |  | 1.9 | 2.0 | 1.8 | 2.2 | 1.6 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 3.0 | 2.5 | top |  |
| 6 | Astral Orb of Stamina (15987, suffix 287) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.4 | top |  |
| 6 | Astral Orb of the Bear (15987, suffix 1206) | 1.9 |  |  |  | 1.9 | 2.0 | 1.8 | 2.2 | 1.6 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 3.0 | 2.5 | top |  |
| 7 | Resplendent Orb of Stamina (15988, suffix 287) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.4 | top |  |
| 7 | Resplendent Orb of the Bear (15988, suffix 1206) | 1.9 |  |  |  | 1.9 | 2.0 | 1.8 | 2.2 | 1.6 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 3.0 | 2.5 | top |  |
| 8 | Tome of Knowledge (13385) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.9 | 2.5 | top |  |
| 9 | Abjurer's Crystal of Stamina (9944, suffix 217) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | 2.1 | 1.2 | top |  |
| 9 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 1.7 |  |  |  | 1.7 | 1.8 | 1.6 | 1.9 | 1.4 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 2.8 | 2.3 | top |  |
| 10 | Duskwoven Branch of Stamina (15936, suffix 217) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | 2.1 | 1.2 | top |  |
| 10 | Duskwoven Branch of the Bear (15936, suffix 1203) | 1.7 |  |  |  | 1.7 | 1.8 | 1.6 | 1.9 | 1.4 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 2.8 | 2.3 | top |  |
| 11 | Mystical Orb of Stamina (15938, suffix 218) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.2 | 1.4 | top |  |
| 11 | Mystical Orb of the Bear (15938, suffix 1203) | 1.7 |  |  |  | 1.7 | 1.8 | 1.6 | 1.9 | 1.4 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 2.8 | 2.3 | top |  |
| 12 | Councillor's Scepter of Stamina (15939, suffix 218) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.2 | 1.4 | top |  |
| 12 | Councillor's Scepter of the Bear (15939, suffix 1203) | 1.7 |  |  |  | 1.7 | 1.8 | 1.6 | 1.9 | 1.4 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 2.8 | 2.3 | top |  |
| 13 | Opulent Scepter of Stamina (15984, suffix 218) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.2 | 1.4 | top |  |
| 13 | Opulent Scepter of the Bear (15984, suffix 1203) | 1.7 |  |  |  | 1.7 | 1.8 | 1.6 | 1.9 | 1.4 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 2.8 | 2.3 | top |  |
| 14 | Arachnidian Branch of Stamina (15985, suffix 218) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.2 | 1.4 | top |  |
| 14 | Arachnidian Branch of the Bear (15985, suffix 1203) | 1.7 |  |  |  | 1.7 | 1.8 | 1.6 | 1.9 | 1.4 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 2.8 | 2.3 | top |  |
| 15 | Insurgent's Manifesto (271932) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | 2.8 | 1.6 | top |  |
| 16 | Skull of Burning Shadows (13524) | 1.6 |  |  |  | 1.6 | 2.6 | 0.5 | 1.8 | 1.4 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 2.5 | 2.0 | top |  |
| 18 | Bloodwoven Rod of Stamina (15982, suffix 188) | 1.6 |  |  |  | 1.6 | 1.4 | 1.5 | 1.9 | 1.1 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 2.5 | 2.0 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 2.5 | 2.0 | top |  |
| 20 | Despair's End (278405) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 2.4 | 1.4 | top |  |
| 21 | Brightly Glowing Stone (18523) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.2 | 1.4 | top |  |
| 22 | Insurgent's Manifesto (271933) | 1.8 |  |  |  | 1.8 | 1.7 | 1.8 | 2.2 | 1.4 | top |  |
| 23 | Faintly Glowing Orb (279912) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | 2.0 | 1.2 | top |  |
| 24 | Scepter of Interminable Focus (22329) | 1.1 |  |  |  | 1.1 | 2.0 | 0.6 | 1.2 | 0.8 | top |  |
| 25 | Cloud Stone (17737) | 0.8 |  |  |  | 0.8 | 1.9 | 0.0 | 1.0 | 0.8 | top |  |
| 28 | Drakestone of the Falcon (10796, suffix 441) | 0.5 |  |  |  | 0.5 | 0.5 | 0.6 | 1.4 | 1.6 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.6 | 0.9 | unvalued: unmodelled use |  |
| 63 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 72 | Lapidis Tankard of Tidesippe (4696) | -0.8 |  |  |  | -0.8 | -0.7 | -0.8 | -2.2 | -2.4 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | top, current |  |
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

