# Shortlist: druid_bear_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e1ef15f1ba3dd18c3620`, in 4m2s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 434.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 434.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 2.5740, Crit 2.1018, Dodge 1.9516, Expertise 1.9348, Defense 0.5102, Stamina 0.3402
- below 8% hit: Hit 6.7811, Expertise 5.5634, Crit 2.8567, MeleeHaste 2.4415, Dodge 2.3144, Defense 0.4933
- above 8% hit: Dodge 3.0675, Crit 1.6284, Expertise 0.8294, Defense 0.6669, Stamina 0.3514, Agility 0.2254
- below 440 Defense: Hit 3.3082, Expertise 2.5905, Dodge 2.5312, Crit 2.2065, Defense 0.9332, MeleeHaste 0.5565
- above 440 Defense: Dodge 3.9580, Expertise 3.5451, Hit 3.4797, Crit 1.3193, MeleeHaste 0.6211, Defense 0.5819

## head (37 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 36.0 |  |  | 5.0 | 41.0 | 41.1 | 44.2 | 47.6 | 44.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Roostkeeper's Visage (278273) | 38.4 |  |  |  | 38.4 | 41.3 | 39.4 | 45.1 | 40.8 | top |  |
| 3 | Mask of the Dreadmother (278936) | 36.4 |  |  |  | 36.4 | 36.8 | 38.1 | 43.9 | 38.3 | top |  |
| 4 | Hood of Fractured Halls (278972) | 34.4 |  |  |  | 34.4 | 43.1 | 30.5 | 39.4 | 37.5 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 35.8 |  |  |  | 35.8 | 42.0 | 34.0 | 40.3 | 37.7 | top |  |
| 6 | Feralheart Faceguard (226801) | 33.3 |  |  | 1.0 | 34.3 | 34.5 | 35.1 | 38.9 | 35.6 | top, guide |  |
| 7 | Mask of Festering Madness (278237) | 31.8 |  |  |  | 31.8 | 38.1 | 29.3 | 37.5 | 35.1 | top |  |
| 8 | Outlaw's Collar (279253) | 33.4 |  |  |  | 33.4 | 35.0 | 33.4 | 37.8 | 34.2 | top, guide |  |
| 9 | Mask of the Unforgiven (13404) | 27.4 |  |  |  | 27.4 | 36.3 | 23.2 | 32.6 | 29.1 | top, guide |  |
| 10 | Starsong Circlet (278457) | 28.2 |  |  |  | 28.2 | 35.7 | 24.1 | 31.1 | 30.4 | top |  |
| 11 | Warbear Helm (252485) | 31.4 |  |  |  | 31.4 | 31.8 | 31.7 | 34.7 | 32.6 | top, guide |  |
| 12 | Grovekeeper Cowl (280998) | 27.7 |  |  | 2.4 | 30.1 | 34.4 | 28.3 | 32.2 | 31.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Antlers (280992) | 30.5 |  |  | 0.3 | 30.8 | 32.2 | 31.3 | 33.9 | 31.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Feralheart Cap (226792) | 28.1 |  |  | 1.0 | 29.2 | 31.3 | 28.9 | 32.4 | 29.7 | top |  |
| 15 | Bone Ring Helm (14539) | 27.7 |  |  |  | 27.7 | 27.6 | 28.6 | 31.5 | 28.7 | top, guide |  |
| 16 | Shadowcraft Cap (16707) | 25.4 |  |  | 1.4 | 26.8 | 27.6 | 27.2 | 30.5 | 28.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Tattered Leather Hood (18698) | 25.6 |  |  |  | 25.6 | 29.9 | 23.7 | 28.9 | 27.6 | top, guide |  |
| 18 | Shapeshifter's Helm (270117) | 23.5 |  |  |  | 23.5 | 24.5 | 25.0 | 29.7 | 25.5 | top |  |
| 19 | Eye of Rend (12587) | 26.2 |  |  |  | 26.2 | 29.5 | 24.2 | 27.8 | 25.6 | top |  |
| 20 | Ghostshroud (11925) | 24.7 |  |  |  | 24.7 | 25.4 | 24.9 | 28.4 | 26.2 | top |  |
| 21 | Scarlet Executioner's Guise (284086) | 21.0 |  |  |  | 21.0 | 28.0 | 16.9 | 22.7 | 22.3 | top |  |
| 22 | Helm of Fire (8348) | 18.3 | 6.6 |  |  | 24.9 | 25.6 | 25.2 | 27.9 | 26.3 | top |  |
| 23 | Supreme Crown of the Champion (15439, suffix 990575) | 24.2 |  |  |  | 24.2 | 24.0 | 25.1 | 27.8 | 24.8 | top |  |
| 24 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 24.0 |  |  |  | 24.0 | 23.8 | 24.9 | 27.6 | 24.6 | top |  |
| 27 | Cowl of Winter's Grace (278313) | 26.0 |  |  |  | 26.0 | 27.0 | 25.7 | 27.5 | 25.5 | top |  |
| 29 | Stormrage Cover (16900) | 25.3 |  |  |  | 25.3 | 25.7 | 25.3 | 27.1 | 25.6 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Defias Enforcer's Mask (287019) | 22.7 |  |  |  | 22.7 | 26.3 | 21.5 | 24.4 | 24.5 | guide: set not in the sim |  |
| 34 | Grovekeeper Cover (280977) | 24.0 |  |  |  | 24.0 | 24.2 | 24.6 | 25.4 | 24.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 37 | Feralheart Headdress (226786) | 21.9 |  |  | 1.0 | 23.0 | 24.0 | 22.7 | 24.3 | 22.5 | set partner |  |
| 40 | Feralheart Cowl (226773) | 21.6 |  |  | 1.0 | 22.6 | 23.8 | 22.3 | 23.9 | 22.1 | set partner |  |
| 58 | Wildheart Cowl (16720) | 17.8 |  |  | 1.4 | 19.2 | 19.9 | 19.2 | 20.2 | 19.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 11.9 |  |  | 1.0 | 12.9 | 13.3 | 13.1 | 13.7 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Crown (16693) | 11.2 |  |  | 1.0 | 12.3 | 12.7 | 12.4 | 13.0 | 12.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 10.2 |  |  | 1.0 | 11.2 | 12.0 | 11.4 | 11.9 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | The Postmaster's Band (13390) | 10.1 |  |  | 1.0 | 11.1 | 11.7 | 11.2 | 11.7 | 11.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 128 | Twilight Cultist Cowl (20408) | 6.1 |  |  |  | 6.1 | 6.1 | 6.0 | 6.4 | 6.1 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 10.4 |  |  |  | 10.4 | 17.4 | 6.9 | 13.3 | 12.7 | top, current |  |
| 2 | Gorget of Remorse (278475) | 10.7 |  |  |  | 10.7 | 16.8 | 8.2 | 12.0 | 12.8 | top |  |
| 3 | Locket of Forbidden Love (279498) | 10.6 |  |  |  | 10.6 | 15.6 | 9.0 | 12.9 | 11.8 | top |  |
| 4 | Great Bear's Mark (278323) | 11.7 |  |  |  | 11.7 | 15.1 | 11.4 | 14.8 | 13.6 | top |  |
| 5 | Oath of Elune (278538) | 11.8 |  |  |  | 11.8 | 11.8 | 13.8 | 14.9 | 14.2 | top |  |
| 6 | Horn of Ve'han (275736) | 9.3 |  |  |  | 9.3 | 14.4 | 7.1 | 12.6 | 10.9 | top, guide |  |
| 7 | Onyxia Tooth Pendant (18404) | 8.9 |  |  |  | 8.9 | 14.0 | 6.2 | 10.8 | 9.5 | top |  |
| 8 | Skywarden Pendant (278298) | 8.4 |  |  |  | 8.4 | 13.4 | 6.0 | 10.9 | 9.9 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 7.5 |  |  |  | 7.5 | 7.1 | 9.1 | 11.9 | 8.2 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 6.7 |  |  |  | 6.7 | 7.3 | 8.0 | 11.5 | 8.3 | top, guide |  |
| 11 | Amulet of the Darkmoon (19491) | 8.8 |  |  |  | 8.8 | 9.7 | 9.1 | 11.4 | 10.2 | top, guide |  |
| 12 | Star of Mystaria (12103) | 5.7 |  |  |  | 5.7 | 11.2 | 2.7 | 6.8 | 6.9 | top |  |
| 13 | Beads of Ogre Might (22150) | 6.6 |  |  |  | 6.6 | 10.9 | 4.1 | 7.4 | 7.4 | top, guide |  |
| 14 | Everstaring Abomination Eye (284097) | 7.0 |  |  |  | 7.0 | 10.9 | 4.8 | 8.0 | 8.0 | top |  |
| 15 | Talisman of Evasion (13177) | 6.7 |  |  |  | 6.7 | 7.3 | 8.9 | 10.8 | 9.7 | top, guide |  |
| 16 | Mark of Captivity (287024) | 7.3 |  |  |  | 7.3 | 7.1 | 8.1 | 9.7 | 7.7 | top |  |
| 17 | Pendant of Celerity (22340) | 4.7 |  |  |  | 4.7 | 9.4 | 2.4 | 6.6 | 6.3 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 5.0 |  |  |  | 5.0 | 9.2 | 2.7 | 5.9 | 5.9 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 7.8 |  |  |  | 7.8 | 8.0 | 7.9 | 9.0 | 8.3 | top |  |
| 20 | Verek's Collar (11755) | 6.8 |  |  |  | 6.8 | 7.0 | 8.3 | 8.7 | 9.0 | top |  |
| 21 | Riptide Pendant (278933) | 8.0 |  |  |  | 8.0 | 8.9 | 7.4 | 8.3 | 7.1 | top |  |
| 22 | Eskhandar's Collar (18205) | 7.7 |  |  | 0.3 | 8.0 | 8.7 | 7.5 | 8.4 | 7.2 | top |  |
| 23 | Sentinel's Medallion (19538) | 6.5 |  |  |  | 6.5 | 7.0 | 6.9 | 8.6 | 7.7 | top |  |
| 24 | Sentimental Locket (276740) | 4.4 |  |  |  | 4.4 | 8.6 | 1.7 | 5.5 | 5.2 | top |  |
| 25 | Whisperchain Amulet (278453) | 7.4 |  |  |  | 7.4 | 7.6 | 6.9 | 8.2 | 6.7 | top |  |
| 26 | Prismatic Pendant of the Champion (12048, suffix 990417) | 6.7 |  |  |  | 6.7 | 6.4 | 7.1 | 8.2 | 6.9 | top |  |
| 28 | Granite Necklace of the Champion (12036, suffix 990421) | 6.2 |  |  |  | 6.2 | 6.0 | 6.7 | 7.7 | 6.4 | top |  |
| 29 | Jungle Necklace of the Champion (12046, suffix 990421) | 6.2 |  |  |  | 6.2 | 6.0 | 6.7 | 7.7 | 6.4 | top |  |
| 30 | King's Covenant (278495) | 2.8 |  |  |  | 2.8 | 7.6 | 0.2 | 3.6 | 3.8 | top |  |
| 71 | Lei of Lilies (1315) | 3.4 |  |  |  | 3.4 | 3.1 | 3.5 | 3.6 | 3.4 | unvalued: unmodelled use |  |

## shoulder (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 32.6 |  |  | 5.0 | 37.6 | 37.8 | 39.3 | 43.6 | 39.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 31.9 |  |  |  | 31.9 | 32.1 | 33.9 | 39.3 | 33.7 | top |  |
| 3 | Doomwarden Spaulders (278987) | 33.1 |  |  |  | 33.1 | 37.2 | 33.1 | 39.0 | 35.8 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 28.3 |  |  | 5.0 | 33.2 | 33.3 | 34.7 | 38.4 | 34.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Highlander's Leather Shoulders (20059) | 28.5 |  |  | 0.8 | 29.4 | 30.1 | 29.5 | 32.8 | 30.8 | top |  |
| 6 | Feralheart Pauldrons (226798) | 26.4 |  |  | 1.0 | 27.4 | 27.6 | 28.3 | 31.7 | 28.5 | top, guide |  |
| 7 | Spaulders of Lost Paths (278421) | 26.4 |  |  |  | 26.4 | 31.2 | 24.7 | 30.5 | 28.8 | top |  |
| 8 | Highlander's Lizardhide Shoulders (20060) | 27.3 |  |  | 0.8 | 28.1 | 28.9 | 28.1 | 30.8 | 29.1 | top |  |
| 9 | Theramore Pauldrons (271955) | 26.0 |  |  |  | 26.0 | 28.0 | 26.1 | 30.6 | 27.5 | top |  |
| 10 | Twin Fang Mantle (278660) | 27.3 |  |  |  | 27.3 | 30.6 | 26.1 | 30.5 | 28.8 | top |  |
| 11 | Grovekeeper Mantle (280993) | 27.2 |  |  | 0.3 | 27.6 | 28.4 | 28.0 | 30.0 | 28.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Auroral Epaulets (278607) | 19.6 |  |  |  | 19.6 | 29.0 | 14.6 | 22.0 | 21.7 | top |  |
| 13 | Truestrike Shoulders (12927) | 21.3 |  |  |  | 21.3 | 27.8 | 17.6 | 23.3 | 22.8 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 23.6 |  |  | 0.3 | 23.9 | 24.7 | 24.3 | 26.0 | 24.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 23.4 |  |  |  | 23.4 | 23.9 | 23.6 | 25.9 | 24.4 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 20.3 |  |  | 1.4 | 21.7 | 23.6 | 21.7 | 25.6 | 23.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Feralheart Spaulders (226778) | 19.4 |  |  | 1.0 | 20.4 | 24.9 | 18.1 | 22.1 | 21.6 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 20.9 |  |  |  | 20.9 | 21.9 | 21.3 | 24.7 | 22.8 | top |  |
| 19 | Feralheart Epaulets (226790) | 21.4 |  |  | 1.0 | 22.4 | 23.8 | 22.3 | 24.7 | 22.9 | top |  |
| 20 | Grovekeeper Shoulderpads (280999) | 20.9 |  |  | 2.4 | 23.4 | 23.4 | 23.8 | 24.6 | 23.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Deepburn Mantle (278946) | 17.7 |  |  |  | 17.7 | 24.6 | 13.7 | 19.6 | 18.4 | top |  |
| 22 | Death's Clutch (14503) | 21.1 |  |  |  | 21.1 | 24.6 | 19.8 | 23.7 | 22.5 | top |  |
| 23 | Sunken Spaulders (278442) | 22.0 |  |  |  | 22.0 | 23.2 | 21.7 | 23.3 | 21.5 | top |  |
| 25 | Mantle of Malignant Ascension (279482) | 21.6 |  |  |  | 21.6 | 22.8 | 21.3 | 22.9 | 21.2 | top |  |
| 28 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 19.9 |  |  |  | 19.9 | 20.3 | 20.2 | 22.6 | 21.1 | guide |  |
| 33 | Grovekeeper Pauldrons (280976) | 20.9 |  |  |  | 20.9 | 21.1 | 21.4 | 22.1 | 21.1 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Stormshroud Shoulders (15058) | 20.2 |  |  | 0.1 | 20.3 | 21.3 | 21.0 | 22.0 | 21.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Shoulderpads (273886) | 18.4 |  |  | 2.4 | 20.8 | 20.8 | 21.2 | 21.9 | 21.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Grovekeeper Pauldrons (273894) | 18.4 |  |  |  | 18.4 | 18.5 | 18.7 | 19.4 | 18.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 49 | Defias Enforcer's Shoulderpads (276741) | 18.4 |  |  |  | 18.4 | 18.9 | 18.1 | 19.4 | 18.2 | unvalued: set not in the sim |  |
| 50 | Feralheart Mantle (226785) | 17.1 |  |  | 1.0 | 18.2 | 18.4 | 18.3 | 19.2 | 18.4 | set partner |  |
| 56 | Wildheart Spaulders (16718) | 15.3 |  |  | 1.4 | 16.6 | 17.1 | 16.7 | 17.5 | 16.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 10.9 |  |  | 1.0 | 11.9 | 12.1 | 12.1 | 12.6 | 12.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Mantle (16689) | 8.2 |  |  | 1.0 | 9.2 | 9.8 | 9.3 | 9.7 | 9.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Mantle (16695) | 7.5 |  |  | 1.0 | 8.5 | 9.1 | 8.6 | 9.0 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 5.6 |  |  |  | 5.6 | 5.7 | 5.5 | 5.9 | 5.7 | unvalued: set not in the sim |  |

## back (27 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 16.7 |  |  |  | 16.7 | 22.5 | 16.0 | 21.2 | 19.8 | top |  |
| 2 | Regent's Veil (278550) | 17.8 |  |  |  | 17.8 | 21.6 | 16.1 | 21.0 | 19.1 | top, current |  |
| 3 | Omenfur Pelt (278962) | 15.3 |  |  |  | 15.3 | 21.5 | 12.6 | 19.0 | 17.9 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 15.7 |  |  |  | 15.7 | 20.3 | 13.3 | 17.8 | 17.1 | top |  |
| 5 | Eskhandar's Pelt (18204) | 14.0 |  |  | 0.3 | 14.3 | 19.2 | 11.4 | 15.6 | 14.5 | top |  |
| 6 | Stalwart Cloak (272415) | 13.7 |  |  |  | 13.7 | 17.5 | 11.4 | 15.1 | 14.7 | top, guide |  |
| 7 | Redoubt Cloak (18495) | 13.0 |  |  |  | 13.0 | 12.6 | 14.2 | 16.6 | 13.6 | top, guide |  |
| 8 | Shifting Cloak (18511) | 12.8 |  |  |  | 12.8 | 13.9 | 14.3 | 16.0 | 16.2 | top |  |
| 9 | Howler's Furs (272414) | 11.6 |  |  |  | 11.6 | 16.0 | 9.1 | 12.7 | 12.5 | top, guide |  |
| 10 | Astral Veil (278539) | 11.2 |  |  |  | 11.2 | 16.0 | 8.7 | 12.6 | 12.4 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 12.8 |  |  |  | 12.8 | 13.7 | 13.0 | 14.7 | 13.6 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 12.9 |  |  |  | 12.9 | 13.1 | 13.0 | 14.5 | 13.5 | top, guide |  |
| 13 | Drape of the Black Thorn (278215) | 13.6 |  |  |  | 13.6 | 14.3 | 13.0 | 14.2 | 12.8 | top |  |
| 14 | Decayer's Drape (278270) | 10.1 |  |  |  | 10.1 | 14.0 | 7.8 | 11.4 | 11.4 | top |  |
| 15 | Bloodmoon Cloak (12967) | 11.7 |  |  |  | 11.7 | 11.3 | 12.3 | 13.6 | 12.1 | top |  |
| 16 | Phantom Commander Cloak (278259) | 10.5 |  |  |  | 10.5 | 11.8 | 10.8 | 13.6 | 12.2 | top |  |
| 17 | Cloak of Warding (18413) | 10.9 |  |  |  | 10.9 | 10.6 | 11.6 | 13.4 | 11.3 | top, guide |  |
| 18 | Predator's Shroud (287044) | 11.5 |  |  |  | 11.5 | 11.8 | 11.7 | 13.2 | 12.3 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 10.7 |  |  |  | 10.7 | 11.3 | 11.1 | 13.2 | 12.0 | top |  |
| 20 | Fel Cape (279269) | 12.3 |  |  |  | 12.3 | 12.8 | 12.0 | 13.1 | 11.7 | top |  |
| 21 | Cloak of the Honor Guard (20073) | 11.9 |  |  |  | 11.9 | 12.3 | 11.9 | 13.0 | 12.3 | top |  |
| 22 | The Emperor's New Cape (11930) | 11.2 |  |  |  | 11.2 | 11.3 | 11.5 | 12.9 | 12.0 | top |  |
| 23 | Cloak of the Tidemistress (276737) | 10.7 |  |  |  | 10.7 | 12.4 | 9.6 | 11.7 | 11.3 | top |  |
| 24 | Pale Moon Cloak (18734) | 11.3 |  |  |  | 11.3 | 12.3 | 10.3 | 12.4 | 11.6 | top |  |
| 25 | Drape of the Black March (278917) | 11.2 |  |  |  | 11.2 | 12.3 | 10.5 | 11.8 | 10.1 | top |  |
| 26 | Chromatic Cloak (18509) | 11.3 |  |  |  | 11.3 | 11.5 | 10.6 | 12.2 | 10.4 | top |  |
| 27 | Phantasmal Cloak (18689) | 11.5 |  |  |  | 11.5 | 11.4 | 11.3 | 12.0 | 11.4 | top |  |

## chest (34 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 40.5 |  |  | 5.0 | 45.5 | 45.8 | 47.3 | 52.2 | 47.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 41.5 |  |  |  | 41.5 | 42.4 | 43.2 | 49.7 | 43.4 | top |  |
| 3 | Scarletfang Vest (278935) | 34.9 |  |  |  | 34.9 | 49.4 | 29.5 | 43.0 | 41.5 | top |  |
| 4 | Feralheart Armor (226804) | 38.3 |  |  | 1.0 | 39.3 | 39.5 | 40.2 | 44.6 | 40.7 | top, guide |  |
| 5 | Tunic of the Restless (278449) | 37.7 |  |  |  | 37.7 | 44.2 | 35.0 | 44.5 | 41.4 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 36.9 |  |  |  | 36.9 | 43.5 | 33.8 | 41.4 | 38.1 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 36.2 |  |  |  | 36.2 | 41.9 | 34.2 | 42.0 | 39.4 | top |  |
| 8 | Grovekeeper Leathers (280994) | 36.5 |  |  | 0.3 | 36.8 | 38.4 | 37.5 | 41.1 | 38.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Vest (281000) | 32.0 |  |  | 2.4 | 34.4 | 40.1 | 31.9 | 36.9 | 35.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 30.3 |  |  |  | 30.3 | 37.4 | 28.0 | 36.9 | 33.4 | top |  |
| 11 | Songbird Blouse (13378) | 31.1 |  |  |  | 31.1 | 31.4 | 32.3 | 36.6 | 32.5 | top, guide |  |
| 12 | Feralheart Tunic (226795) | 31.1 |  |  | 1.0 | 32.2 | 34.2 | 31.8 | 35.5 | 32.6 | top |  |
| 13 | Shadowcraft Tunic (16721) | 28.8 |  |  | 1.4 | 30.2 | 34.7 | 28.8 | 35.3 | 33.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Demonhide Harness (278608) | 30.6 |  |  |  | 30.6 | 31.4 | 30.3 | 32.4 | 30.2 | top |  |
| 15 | Timbermaw Tunic (252484) | 28.7 |  |  |  | 28.7 | 31.3 | 27.9 | 31.9 | 29.1 | top, guide |  |
| 16 | Hyena Hide Jerkin (18478) | 25.9 |  |  |  | 25.9 | 26.4 | 27.3 | 31.9 | 27.8 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 27.8 |  |  |  | 27.8 | 27.7 | 28.7 | 31.7 | 28.5 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 27.8 |  |  |  | 27.8 | 27.7 | 28.7 | 31.7 | 28.5 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 27.2 |  |  |  | 27.2 | 27.0 | 28.1 | 31.0 | 27.8 | top |  |
| 20 | Ghansurok Hide Tunic (275708) | 26.4 |  |  |  | 26.4 | 27.5 | 27.5 | 30.7 | 28.4 | top |  |
| 21 | Nightshade Tunic of the Champion (10220, suffix 990575) | 26.9 |  |  |  | 26.9 | 26.7 | 27.8 | 30.7 | 27.5 | top |  |
| 22 | Grovekeeper Chestguard (280974) | 29.0 |  |  |  | 29.0 | 29.2 | 29.6 | 30.6 | 29.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 26 | Defias Enforcer's Chest (287020) | 25.4 |  |  |  | 25.4 | 26.7 | 25.6 | 29.2 | 27.1 | unvalued: set not in the sim |  |
| 27 | Feralheart Embrace (226783) | 26.6 |  |  | 1.0 | 27.7 | 27.7 | 27.7 | 29.2 | 27.9 | top |  |
| 29 | Tombstone Breastplate (13944) | 26.8 |  |  |  | 26.8 | 28.5 | 25.7 | 28.2 | 25.4 | top |  |
| 35 | Cadaverous Armor (14637) | 25.0 |  |  | 1.2 | 26.2 | 27.0 | 26.4 | 27.6 | 27.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 43 | Feralheart Vest (226776) | 23.6 |  |  | 1.0 | 24.6 | 24.7 | 24.8 | 26.2 | 25.2 | set partner |  |
| 52 | Stormshroud Armor (15056) | 21.8 |  |  | 0.1 | 21.9 | 24.0 | 22.0 | 23.6 | 22.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Wildheart Vest (16706) | 21.3 |  |  | 1.4 | 22.7 | 23.2 | 22.8 | 24.0 | 23.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Robe (16700) | 15.4 |  |  | 1.0 | 16.4 | 16.5 | 16.6 | 17.4 | 16.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Robe (16690) | 13.0 |  |  | 1.0 | 14.0 | 14.5 | 14.2 | 14.8 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Tunic (13388) | 12.8 |  |  | 1.0 | 13.7 | 14.1 | 13.9 | 14.5 | 13.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 135 | Magister's Robes (16688) | 11.6 |  |  | 1.0 | 12.6 | 13.4 | 12.8 | 13.3 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 7.4 |  |  |  | 7.4 | 7.5 | 7.4 | 7.8 | 7.5 | unvalued: set not in the sim |  |

## wrist (31 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 20.0 |  |  |  | 20.0 | 27.6 | 17.0 | 23.2 | 22.2 | top |  |
| 2 | Nightwarden Bindings (278977) | 20.2 |  |  |  | 20.2 | 27.4 | 17.1 | 24.5 | 23.2 | top, current |  |
| 3 | Astral Bindings (278300) | 20.7 |  |  |  | 20.7 | 23.7 | 20.6 | 24.6 | 22.7 | top |  |
| 4 | Stillwind's Bindings (278502) | 18.8 |  |  |  | 18.8 | 23.5 | 16.7 | 22.2 | 20.9 | top |  |
| 5 | Feralheart Wristguards (226796) | 16.8 |  |  | 1.0 | 17.8 | 17.9 | 18.4 | 20.5 | 18.5 | top, guide |  |
| 6 | Blackmist Armguards (12966) | 15.8 |  |  |  | 15.8 | 19.7 | 13.3 | 17.5 | 16.8 | top, guide |  |
| 7 | Forest Stalker's Bracers (19587) | 16.6 |  |  |  | 16.6 | 17.6 | 16.8 | 19.6 | 18.0 | top |  |
| 8 | Magistrate's Cuffs (18726) | 15.7 |  |  |  | 15.7 | 15.3 | 16.9 | 19.4 | 16.4 | top |  |
| 9 | Bands of the Abyss (278435) | 16.0 |  |  |  | 16.0 | 16.9 | 16.2 | 18.8 | 17.3 | top |  |
| 10 | Dreamsap Wristguards (278542) | 13.6 |  |  |  | 13.6 | 18.1 | 11.3 | 15.0 | 14.7 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 14.5 |  |  |  | 14.5 | 15.4 | 14.7 | 17.1 | 15.7 | top |  |
| 12 | Malefic Bracers (18700) | 14.6 |  |  |  | 14.6 | 14.6 | 15.2 | 17.0 | 15.4 | top, guide |  |
| 13 | Yeti Hide Bracers (19113) | 14.9 |  |  |  | 14.9 | 15.1 | 15.0 | 16.6 | 15.6 | top |  |
| 14 | Feralheart Bands (226788) | 13.8 |  |  | 1.0 | 14.8 | 15.6 | 14.9 | 16.4 | 15.5 | top |  |
| 15 | Shadowcraft Bracers (16710) | 12.3 |  |  | 1.4 | 13.7 | 14.4 | 14.0 | 16.1 | 14.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of the Eclipse (18375) | 14.1 |  |  |  | 14.1 | 14.7 | 14.1 | 15.9 | 14.9 | top |  |
| 17 | Wristguards of Renown (22204) | 13.9 |  |  |  | 13.9 | 14.5 | 14.0 | 15.8 | 14.7 | top |  |
| 18 | Black Court Bindings (279047) | 10.8 |  |  |  | 10.8 | 14.8 | 8.5 | 12.0 | 11.8 | top |  |
| 19 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 12.7 |  |  |  | 12.7 | 12.6 | 13.2 | 14.6 | 13.0 | top |  |
| 20 | Mighty Armsplints of the Champion (10147, suffix 990421) | 12.6 |  |  |  | 12.6 | 12.5 | 13.1 | 14.5 | 12.9 | top |  |
| 21 | Supreme Bracers of the Champion (15436, suffix 990421) | 12.6 |  |  |  | 12.6 | 12.5 | 13.1 | 14.5 | 12.9 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 610) | 12.3 |  |  |  | 12.3 | 12.4 | 12.3 | 14.2 | 13.0 | top |  |
| 23 | Moonwake Bands (278210) | 10.2 |  |  |  | 10.2 | 14.2 | 7.9 | 11.4 | 11.2 | top |  |
| 24 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 12.4 |  |  |  | 12.4 | 12.6 | 12.6 | 14.2 | 13.1 | top |  |
| 30 | Tattered Explorer's Cuffs (287039) | 12.7 |  |  |  | 12.7 | 12.7 | 12.7 | 13.4 | 12.8 | top |  |
| 42 | Feralheart Wraps (226775) | 10.3 |  |  | 1.0 | 11.3 | 11.6 | 11.4 | 11.9 | 11.5 | set partner |  |
| 43 | Feralheart Bindings (226782) | 10.3 |  |  | 1.0 | 11.3 | 11.5 | 11.4 | 11.9 | 11.5 | set partner |  |
| 56 | Wildheart Bracers (16714) | 7.6 |  |  | 1.4 | 8.9 | 9.6 | 8.9 | 9.3 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Bracers (16703) | 6.8 |  |  | 1.0 | 7.8 | 7.9 | 7.9 | 8.2 | 7.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Bracers (16697) | 5.7 |  |  | 1.0 | 6.8 | 6.9 | 6.8 | 7.1 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 5.4 |  |  | 1.0 | 6.4 | 6.6 | 6.5 | 6.8 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 29.4 |  |  | 5.0 | 34.4 | 38.1 | 34.8 | 39.9 | 36.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Talons of the Iron Raven (279503) | 29.9 |  |  |  | 29.9 | 37.9 | 28.7 | 36.4 | 34.4 | top |  |
| 3 | Gloves of Bitter Service (278464) | 30.3 |  |  |  | 30.3 | 37.8 | 28.1 | 36.8 | 33.3 | top |  |
| 4 | Mooncrusher Handguards (278924) | 30.6 |  |  |  | 30.6 | 34.3 | 30.5 | 35.9 | 33.0 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 25.1 |  |  | 5.0 | 30.1 | 33.1 | 30.3 | 34.5 | 32.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Songwood Grasps (278941) | 21.8 |  |  |  | 21.8 | 32.2 | 17.0 | 24.5 | 24.1 | top |  |
| 7 | Feralheart Grips (226802) | 24.1 |  |  | 1.0 | 25.1 | 25.7 | 27.4 | 30.4 | 28.2 | top, guide |  |
| 8 | Gloves of Stolen Divinity (280209) | 25.6 |  |  |  | 25.6 | 27.5 | 25.3 | 29.4 | 26.5 | top |  |
| 9 | Godhunter Grips (278390) | 25.6 |  |  |  | 25.6 | 28.8 | 24.6 | 29.3 | 27.5 | top |  |
| 10 | Theramore Gloves (271948) | 24.2 |  |  |  | 24.2 | 25.5 | 24.6 | 28.5 | 26.3 | top |  |
| 11 | Grovekeeper Mitts (280997) | 24.2 |  |  | 0.3 | 24.5 | 25.6 | 25.0 | 27.5 | 25.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Quickdraw Gloves (18377) | 21.1 |  |  |  | 21.1 | 21.9 | 22.9 | 26.2 | 23.3 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 20.3 |  |  |  | 20.3 | 20.4 | 21.0 | 24.9 | 21.7 | top |  |
| 14 | Theramore Gloves (271949) | 20.7 |  |  |  | 20.7 | 21.9 | 21.0 | 24.4 | 22.5 | top |  |
| 15 | Grovekeeper Mitts (273889) | 21.2 |  |  | 0.3 | 21.5 | 22.5 | 22.0 | 24.1 | 22.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Vaelorian's Clutches (278264) | 21.1 |  |  |  | 21.1 | 22.0 | 21.3 | 24.1 | 22.4 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 20.7 |  |  |  | 20.7 | 21.0 | 21.0 | 23.5 | 21.9 | top, guide |  |
| 18 | Grovekeeper Grips (281003) | 18.8 |  |  | 2.4 | 21.2 | 21.3 | 21.6 | 22.2 | 21.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Grovekeeper Handguards (280965) | 20.9 |  |  |  | 20.9 | 21.8 | 20.9 | 22.0 | 20.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Timbermaw Brawlers (19049) | 19.4 |  |  |  | 19.4 | 20.4 | 19.3 | 21.8 | 20.4 | top |  |
| 21 | Shadowcraft Gloves (16712) | 17.7 |  |  | 1.4 | 19.1 | 19.9 | 19.3 | 21.6 | 20.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Feralheart Fists (226793) | 18.0 |  |  | 1.0 | 19.1 | 20.1 | 19.2 | 21.3 | 20.0 | set partner |  |
| 23 | Rothide Handguards (278430) | 19.7 |  |  |  | 19.7 | 19.5 | 19.6 | 21.2 | 19.9 | top |  |
| 27 | Devilsaur Gauntlets (15063) | 17.0 |  |  | 2.6 | 19.6 | 20.5 | 18.9 | 20.4 | 18.8 | top |  |
| 29 | Stormshroud Gloves (21278) | 15.1 |  |  | 0.1 | 15.2 | 20.3 | 12.3 | 16.7 | 15.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 32 | Grovekeeper Grips (273885) | 16.5 |  |  | 2.4 | 18.9 | 19.0 | 19.3 | 19.8 | 19.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 33 | Grovekeeper Handguards (273893) | 18.6 |  |  |  | 18.6 | 19.4 | 18.5 | 19.6 | 18.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Cadaverous Gloves (14640) | 17.1 |  |  | 1.2 | 18.3 | 18.6 | 18.0 | 19.0 | 18.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 50 | Dreadmist Wraps (16705) | 12.0 |  |  | 1.0 | 13.0 | 17.2 | 10.8 | 14.3 | 14.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Feralheart Hands (226777) | 14.1 |  |  | 1.0 | 15.1 | 15.4 | 15.2 | 16.0 | 15.3 | set partner |  |
| 61 | Feralheart Gauntlets (226784) | 13.8 |  |  | 1.0 | 14.8 | 15.0 | 14.9 | 15.6 | 15.0 | set partner |  |
| 85 | Wildheart Gloves (16717) | 10.1 |  |  | 1.4 | 11.4 | 11.9 | 11.4 | 12.0 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Gloves (16684) | 7.7 |  |  | 1.0 | 8.7 | 9.0 | 8.8 | 9.2 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Gloves (16692) | 7.7 |  |  | 1.0 | 8.7 | 8.9 | 8.8 | 9.2 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 29.7 |  |  |  | 29.7 | 30.7 | 32.0 | 39.0 | 32.6 | top, current |  |
| 2 | Lover's Guile (278965) | 26.0 |  |  |  | 26.0 | 32.1 | 23.5 | 30.5 | 28.7 | top |  |
| 3 | Feralheart Waistguard (226797) | 23.0 |  |  | 1.0 | 24.0 | 24.3 | 25.2 | 29.0 | 25.3 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 20.3 |  |  |  | 20.3 | 27.0 | 17.9 | 24.8 | 22.3 | top |  |
| 5 | Winterhide Cinch (278616) | 21.2 |  |  |  | 21.2 | 25.7 | 19.7 | 22.8 | 22.0 | top |  |
| 6 | Veilpiercer Girdle (280070) | 20.0 |  |  |  | 20.0 | 20.0 | 21.6 | 25.6 | 21.4 | top |  |
| 7 | Wildkeeper's Cord (278204) | 18.9 |  |  |  | 18.9 | 25.4 | 15.5 | 21.0 | 20.5 | top |  |
| 8 | Shifter's Belt (272396) | 20.8 |  |  |  | 20.8 | 22.1 | 21.1 | 24.6 | 22.6 | top, guide |  |
| 9 | Feralheart Girdle (226789) | 18.9 |  |  | 1.0 | 19.9 | 23.8 | 18.4 | 22.5 | 21.4 | top, guide |  |
| 10 | Nagmara's Whipping Belt (11866) | 19.1 |  |  |  | 19.1 | 18.9 | 20.5 | 23.7 | 19.9 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 20.4 |  |  |  | 20.4 | 20.5 | 20.7 | 22.9 | 21.4 | top, guide |  |
| 12 | Vosh'gajin's Strand (13962) | 18.3 |  |  |  | 18.3 | 19.3 | 19.9 | 22.2 | 20.1 | top |  |
| 13 | Girdle of Beastial Fury (11686) | 18.3 |  |  |  | 18.3 | 18.5 | 18.9 | 21.4 | 18.7 | top |  |
| 14 | Frostbite Girdle (14502) | 18.1 |  |  |  | 18.1 | 18.6 | 18.4 | 20.8 | 19.4 | top |  |
| 15 | Belt of the Trickster (22325) | 17.0 |  |  |  | 17.0 | 17.9 | 17.4 | 20.5 | 18.7 | top |  |
| 16 | Shadowcraft Belt (16713) | 16.6 |  |  | 1.4 | 17.9 | 18.7 | 18.1 | 20.4 | 19.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Serpentine Sash (13118) | 17.8 |  |  |  | 17.8 | 18.5 | 18.1 | 20.4 | 19.0 | top |  |
| 18 | Might of the Timbermaw (19044) | 18.0 |  |  |  | 18.0 | 19.1 | 18.0 | 20.4 | 19.0 | top |  |
| 19 | Stormpike Leather Girdle (19093) | 17.9 |  |  |  | 17.9 | 18.4 | 18.1 | 20.0 | 18.8 | top |  |
| 20 | Highlander's Leather Girdle (20045) | 17.8 |  |  | 0.8 | 18.7 | 19.6 | 17.9 | 19.4 | 17.9 | top |  |
| 21 | Hivethrasher's Girdle (275614) | 17.7 |  |  |  | 17.7 | 17.6 | 18.2 | 19.6 | 18.4 | top, guide |  |
| 23 | Cadaverous Belt (14636) | 17.1 |  |  | 1.2 | 18.3 | 18.8 | 18.7 | 19.3 | 19.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 25 | Cloudrunner Girdle (13252) | 16.9 |  |  |  | 16.9 | 17.8 | 16.8 | 19.2 | 17.9 | guide |  |
| 27 | Elderwild Waistcord (279252) | 17.8 |  |  |  | 17.8 | 17.4 | 18.0 | 18.9 | 18.1 | top |  |
| 34 | Highlander's Lizardhide Girdle (20046) | 15.5 |  |  | 0.8 | 16.3 | 17.4 | 15.8 | 17.1 | 15.7 | set partner |  |
| 35 | Feralheart Sash (226772) | 15.3 |  |  | 1.0 | 16.3 | 17.4 | 16.0 | 17.2 | 15.7 | set partner |  |
| 47 | Feralheart Cord (226780) | 13.9 |  |  | 1.0 | 14.9 | 15.1 | 15.0 | 15.7 | 15.1 | set partner |  |
| 54 | Wildheart Belt (16716) | 12.0 |  |  | 1.4 | 13.4 | 13.8 | 13.5 | 14.1 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Belt (16702) | 7.8 |  |  | 1.0 | 8.8 | 9.0 | 9.0 | 9.4 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Belt (16685) | 6.5 |  |  | 1.0 | 7.5 | 8.0 | 7.6 | 7.9 | 7.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 5.8 |  |  | 1.0 | 6.8 | 7.4 | 6.9 | 7.1 | 6.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 38.5 |  |  | 5.0 | 43.5 | 44.2 | 45.3 | 50.6 | 45.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 38.6 |  |  |  | 38.6 | 42.7 | 39.2 | 46.7 | 42.1 | top, guide |  |
| 3 | Leggings of Forgotten Duty (278248) | 36.5 |  |  |  | 36.5 | 38.2 | 37.9 | 44.1 | 38.4 | top |  |
| 4 | Grovekeeper Leggings (273896) | 33.0 |  |  | 5.0 | 38.0 | 38.6 | 39.6 | 44.1 | 39.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Dusksong Dungarees (278294) | 36.0 |  |  |  | 36.0 | 41.5 | 34.6 | 42.3 | 39.3 | top |  |
| 6 | Feralheart Legguards (226799) | 34.8 |  |  | 1.0 | 35.8 | 35.8 | 37.4 | 42.2 | 37.3 | top, guide |  |
| 7 | Nightsaber Leggings (279488) | 35.9 |  |  |  | 35.9 | 41.0 | 34.3 | 41.9 | 39.3 | top, current |  |
| 8 | Leggings of the White Summit (278319) | 35.4 |  |  |  | 35.4 | 41.7 | 31.7 | 38.0 | 36.0 | top |  |
| 9 | Sentinel's Leather Pants (22749) | 35.2 |  |  |  | 35.2 | 36.8 | 35.4 | 40.5 | 36.8 | top |  |
| 10 | Grovekeeper Kilt (280995) | 32.8 |  |  | 0.3 | 33.2 | 34.5 | 33.7 | 36.5 | 34.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Warstrife Leggings (11821) | 29.5 |  |  |  | 29.5 | 29.9 | 31.9 | 35.2 | 32.7 | top, guide |  |
| 12 | Sentinel's Lizardhide Pants (22750) | 31.6 |  |  |  | 31.6 | 32.8 | 31.6 | 34.3 | 32.5 | top |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 26.8 |  |  |  | 26.8 | 27.2 | 28.5 | 33.4 | 28.8 | top |  |
| 14 | Plaguehound Leggings (18736) | 26.5 |  |  |  | 26.5 | 32.1 | 24.6 | 32.0 | 29.8 | top |  |
| 15 | Grovekeeper Kilt (273888) | 28.8 |  |  | 0.3 | 29.1 | 30.2 | 29.6 | 32.1 | 30.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Blademaster Leggings (12963) | 25.0 |  |  |  | 25.0 | 31.2 | 24.1 | 27.8 | 29.3 | top |  |
| 17 | Cured Staghide Leggings (276339) | 24.3 |  |  |  | 24.3 | 24.7 | 26.1 | 30.9 | 26.2 | top |  |
| 18 | Unbridled Leggings (18298) | 25.8 |  |  |  | 25.8 | 25.6 | 27.2 | 30.7 | 26.6 | top |  |
| 19 | Grovekeeper Trousers (281001) | 26.4 |  |  | 2.4 | 28.8 | 29.0 | 29.4 | 30.3 | 29.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Shadowcraft Pants (16709) | 24.4 |  |  | 1.4 | 25.7 | 26.8 | 26.3 | 30.0 | 27.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreadspun Legwraps (278934) | 22.7 |  |  |  | 22.7 | 29.4 | 18.6 | 25.3 | 23.5 | top |  |
| 22 | Feralheart Trousers (226791) | 25.6 |  |  | 1.0 | 26.6 | 27.6 | 26.7 | 29.1 | 27.5 | top |  |
| 25 | Warbear Woolies (15065) | 25.6 |  |  |  | 25.6 | 27.0 | 25.6 | 28.8 | 26.9 | guide |  |
| 29 | Cabochon-Stitched Leggings (278663) | 26.7 |  |  |  | 26.7 | 27.6 | 26.4 | 28.3 | 26.3 | top |  |
| 31 | Grovekeeper Legguards (280971) | 26.4 |  |  |  | 26.4 | 26.6 | 27.0 | 27.8 | 26.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 32 | Cadaverous Leggings (14638) | 25.1 |  |  | 1.2 | 26.3 | 26.8 | 26.6 | 27.7 | 27.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 35 | Devilsaur Leggings (15062) | 23.6 |  |  | 2.6 | 26.1 | 27.3 | 25.4 | 27.2 | 25.4 | top |  |
| 37 | Grovekeeper Trousers (273884) | 22.8 |  |  | 2.4 | 25.2 | 25.4 | 25.8 | 26.5 | 25.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Defias Enforcer's Legguards (276746) | 20.1 |  |  |  | 20.1 | 25.4 | 17.9 | 24.0 | 22.5 | unvalued: set not in the sim |  |
| 45 | Grovekeeper Legguards (273892) | 22.8 |  |  |  | 22.8 | 23.0 | 23.3 | 24.1 | 23.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Wildheart Kilt (16719) | 20.9 |  |  | 1.4 | 22.3 | 22.9 | 22.3 | 23.4 | 22.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Pants (226787) | 20.5 |  |  | 1.0 | 21.5 | 21.8 | 21.6 | 22.7 | 21.8 | set partner |  |
| 61 | Feralheart Kilt (226779) | 19.8 |  |  | 1.0 | 20.8 | 21.2 | 20.9 | 22.0 | 21.1 | set partner |  |
| 66 | Stormshroud Pants (15057) | 19.4 |  |  | 0.1 | 19.5 | 21.6 | 19.6 | 21.0 | 20.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 87 | Magister's Leggings (16687) | 13.7 |  |  | 1.0 | 14.7 | 18.8 | 12.7 | 16.1 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 12.4 |  |  | 1.0 | 13.4 | 13.6 | 13.6 | 14.2 | 13.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 11.4 |  |  | 1.0 | 12.4 | 12.6 | 12.5 | 13.1 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | The Postmaster's Trousers (13389) | 11.4 |  |  | 1.0 | 12.3 | 12.7 | 12.5 | 13.0 | 12.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (35 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 30.0 |  |  | 5.0 | 35.0 | 38.2 | 34.6 | 40.1 | 36.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 32.2 |  |  |  | 32.2 | 37.0 | 30.6 | 37.8 | 34.1 | top |  |
| 3 | Grovekeeper Treads (273899) | 26.3 |  |  | 5.0 | 31.3 | 34.1 | 30.9 | 35.7 | 32.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 24.8 |  |  |  | 24.8 | 33.0 | 20.5 | 27.5 | 26.9 | top |  |
| 5 | Drudge Boots (21532) | 28.3 |  |  |  | 28.3 | 28.8 | 29.2 | 31.4 | 29.5 | top |  |
| 6 | Stillwater Striders (278930) | 26.5 |  |  |  | 26.5 | 28.3 | 26.6 | 31.0 | 27.9 | top |  |
| 7 | Foreststalker Treads (278480) | 26.5 |  |  |  | 26.5 | 28.0 | 26.5 | 30.4 | 27.5 | top |  |
| 8 | Feralheart Treads (226803) | 25.8 |  |  | 1.0 | 26.8 | 26.9 | 27.5 | 30.2 | 27.7 | top, guide |  |
| 9 | Grovekeeper Sandals (280996) | 26.0 |  |  | 0.3 | 26.3 | 27.5 | 26.9 | 30.0 | 27.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Boots of Hidden Tracks (278503) | 25.0 |  |  |  | 25.0 | 26.4 | 25.6 | 29.9 | 27.5 | top |  |
| 11 | Grovekeeper Stompers (281002) | 22.2 |  |  | 2.4 | 24.7 | 29.0 | 22.7 | 26.5 | 25.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Boots of Ferocity (22472) | 22.5 |  |  |  | 22.5 | 22.9 | 23.5 | 27.0 | 23.7 | top, guide |  |
| 13 | Grovewalker Treads (278211) | 21.3 |  |  |  | 21.3 | 26.9 | 19.0 | 25.2 | 23.7 | top |  |
| 14 | Ash Covered Boots (18716) | 21.9 |  |  |  | 21.9 | 22.7 | 23.8 | 26.4 | 25.3 | top, guide |  |
| 15 | Grovekeeper Sandals (273891) | 22.7 |  |  | 0.3 | 23.0 | 24.1 | 23.5 | 26.2 | 24.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Grovekeeper Stompers (273887) | 19.6 |  |  | 2.4 | 22.0 | 25.9 | 20.3 | 23.7 | 23.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Highlander's Leather Boots (20052) | 22.1 |  |  | 0.8 | 23.0 | 23.4 | 23.1 | 25.5 | 24.0 | top |  |
| 18 | Ravasaur Hide Footpads (279905) | 21.2 |  |  |  | 21.2 | 21.4 | 22.3 | 25.1 | 21.8 | top |  |
| 19 | Shadowcraft Boots (16711) | 19.2 |  |  | 1.4 | 20.6 | 22.8 | 20.3 | 24.3 | 22.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Highlander's Lizardhide Boots (20053) | 21.3 |  |  | 0.8 | 22.1 | 22.6 | 22.2 | 24.2 | 22.9 | top |  |
| 21 | Dawn Treaders (19052) | 21.3 |  |  |  | 21.3 | 21.9 | 21.6 | 24.1 | 22.5 | top |  |
| 22 | Feralheart Walkers (226794) | 20.7 |  |  | 1.0 | 21.7 | 22.7 | 21.8 | 24.0 | 22.6 | top |  |
| 24 | Coal Miner Boots (18043) | 20.5 |  |  |  | 20.5 | 20.3 | 21.2 | 23.5 | 20.9 | top |  |
| 26 | Cadaverous Walkers (14641) | 20.8 |  |  | 1.2 | 22.0 | 21.8 | 21.9 | 23.1 | 22.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Grovekeeper Boots (280967) | 19.7 |  |  |  | 19.7 | 20.1 | 20.1 | 20.8 | 19.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Defias Enforcer's Prowlers (287021) | 17.5 |  |  |  | 17.5 | 17.5 | 17.4 | 18.3 | 17.6 | unvalued: set not in the sim |  |
| 58 | Grovekeeper Boots (273895) | 17.3 |  |  |  | 17.3 | 17.7 | 17.7 | 18.3 | 17.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 59 | Feralheart Galoshes (226774) | 15.9 |  |  | 1.0 | 17.0 | 17.3 | 17.1 | 17.9 | 17.2 | set partner |  |
| 60 | Feralheart Sandals (226781) | 15.9 |  |  | 1.0 | 16.9 | 17.2 | 17.1 | 17.9 | 17.2 | set partner |  |
| 65 | Wildheart Boots (16715) | 14.4 |  |  | 1.4 | 15.8 | 16.0 | 15.9 | 16.7 | 16.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Sandals (16704) | 11.3 |  |  | 1.0 | 12.4 | 12.2 | 12.6 | 13.1 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | The Postmaster's Treads (13391) | 10.5 |  |  | 1.0 | 11.5 | 11.7 | 11.7 | 12.1 | 11.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 8.6 |  |  | 1.0 | 9.6 | 9.8 | 9.8 | 10.2 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Magister's Boots (16682) | 7.9 |  |  | 1.0 | 9.0 | 9.3 | 9.1 | 9.4 | 9.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Stormcloth Boots (10039) | 7.7 |  |  |  | 7.7 | 7.5 | 7.8 | 8.2 | 7.8 | unvalued: set not in the sim |  |

## finger (34 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 11.0 |  |  |  | 11.0 | 17.6 | 7.8 | 14.0 | 13.4 | top |  |
| 2 | Nordrassil's Ward (279518) | 13.4 |  |  |  | 13.4 | 12.8 | 14.6 | 17.2 | 13.9 | top, current |  |
| 3 | Band of Fallen Ambition (280212) | 9.4 |  |  |  | 9.4 | 17.2 | 5.6 | 12.3 | 11.7 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 12.5 |  |  |  | 12.5 | 15.5 | 12.8 | 17.0 | 14.8 | top, guide |  |
| 5 | Watcher's Signet of Vigilance (275980) | 11.5 |  |  |  | 11.5 | 14.5 | 11.8 | 15.9 | 13.7 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 10.1 |  |  |  | 10.1 | 14.3 | 7.6 | 11.1 | 10.9 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 10.3 |  |  |  | 10.3 | 13.4 | 10.4 | 14.2 | 12.5 | top |  |
| 8 | Ring of Root and Star (278506) | 10.3 |  |  |  | 10.3 | 14.0 | 9.8 | 13.0 | 12.4 | top |  |
| 9 | The Uncertain Circle (278945) | 10.0 |  |  |  | 10.0 | 13.9 | 9.5 | 13.4 | 12.9 | top |  |
| 10 | Don Julio's Band (19325) | 9.0 |  |  |  | 9.0 | 13.9 | 6.2 | 10.1 | 9.2 | top, guide |  |
| 11 | Ring of Last Light (278311) | 9.3 |  |  |  | 9.3 | 13.5 | 6.9 | 10.2 | 9.2 | top |  |
| 12 | Watcher's Signet of Ferocity (275976) | 9.1 |  |  |  | 9.1 | 13.2 | 6.6 | 10.0 | 9.9 | top |  |
| 13 | Ring of Awareness (272409) | 9.2 |  |  |  | 9.2 | 8.9 | 10.6 | 13.2 | 9.8 | top, guide |  |
| 14 | Cutthroat's Signet (272408) | 8.2 |  |  |  | 8.2 | 12.9 | 6.2 | 10.9 | 10.2 | top, current |  |
| 15 | Band of the Better Half (284716) | 8.4 |  |  |  | 8.4 | 12.9 | 6.9 | 9.3 | 10.2 | top |  |
| 16 | Basaltus' Seal (278269) | 9.5 |  |  |  | 9.5 | 9.2 | 10.5 | 12.3 | 9.9 | top |  |
| 17 | Tracker's Signet of Ferocity (275972) | 8.0 |  |  |  | 8.0 | 12.1 | 5.5 | 8.9 | 8.8 | top |  |
| 18 | Band of the Steadfast Hero (22331) | 8.7 |  |  |  | 8.7 | 8.4 | 9.8 | 11.9 | 9.2 | top, guide |  |
| 19 | Initiate's Signet of Vigilance (275971) | 8.4 |  |  |  | 8.4 | 11.7 | 8.3 | 11.8 | 10.5 | top |  |
| 20 | Initiate's Signet of Ferocity (275968) | 7.4 |  |  |  | 7.4 | 11.5 | 4.9 | 8.3 | 8.2 | top |  |
| 21 | Band of the Bound Wyrm (278395) | 6.1 |  |  |  | 6.1 | 11.3 | 3.1 | 7.2 | 7.3 | top |  |
| 22 | Signet of Darkhallow (278981) | 6.2 |  |  |  | 6.2 | 11.1 | 3.4 | 7.3 | 7.4 | top |  |
| 23 | Venomvessel Ring (280015) | 6.6 |  |  |  | 6.6 | 10.9 | 4.1 | 7.6 | 7.6 | top |  |
| 24 | Drakeclaw Band of the Monkey (10795, suffix 610) | 7.3 |  |  |  | 7.3 | 7.4 | 8.2 | 10.4 | 8.3 | top |  |
| 25 | Purified Loop (278927) | 7.5 |  |  |  | 7.5 | 7.3 | 8.6 | 10.3 | 8.0 | top |  |
| 27 | Ring of Demonic Potency (18315) | 7.0 |  |  |  | 7.0 | 6.6 | 8.2 | 10.2 | 7.5 | top, guide |  |
| 28 | Myrmidon's Signet (2246) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | 10.1 | 9.4 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 7.9 |  |  |  | 7.9 | 7.9 | 8.9 | 9.7 | 9.1 | top |  |
| 33 | Naglering (11669) | 7.4 | -0.8 |  |  | 6.6 | 6.1 | 7.4 | 9.0 | 7.0 | top, guide |  |
| 34 | Band of Flesh (13373) | 7.9 |  |  |  | 7.9 | 7.7 | 8.0 | 8.7 | 8.2 | top, guide |  |
| 37 | Ouroboros Ring (260216) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | 8.3 | 7.9 | top, guide |  |
| 55 | Ring of Protection (15855) | 6.7 |  |  |  | 6.7 | 6.2 | 6.7 | 7.1 | 6.7 | guide |  |
| 125 | The Postmaster's Seal (13392) | 2.0 |  |  | 1.0 | 3.0 | 2.9 | 3.1 | 3.1 | 3.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 8.5 |  |  |  | 8.5 | 8.1 | 10.2 | 13.0 | 9.3 | top, current | yes |
| 2 | Cannonball Runner (13382) | 1.3 | 9.0 |  |  | 10.3 | 12.4 | 9.1 | 10.7 | 10.8 | top, current |  |
| 3 | Defender's Grip Stabilizer (272440) | 6.6 |  |  |  | 6.6 | 6.4 | 8.7 | 12.1 | 7.6 | top, current | yes |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 11.8 |  |  | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | top, guide |  |
| 5 | The Lion Horn of Stormwind (14557) | 4.1 | 4.2 |  |  | 8.2 | 8.1 | 9.5 | 11.6 | 8.8 | top, guide |  |
| 6 | Arena Grand Master (19024) | 2.0 | 7.0 |  |  | 8.9 | 9.3 | 10.1 | 9.5 | 11.0 | top |  |
| 7 | Adaptive Combat Assistant (272437) | 2.1 | 3.5 |  |  | 5.6 | 9.6 | 4.4 | 6.3 | 7.4 | top, guide |  |
| 8 | Blackhand's Breadth (13965) | 2.1 | 5.5 |  |  | 7.6 | 8.3 | 7.1 | 7.7 | 6.8 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 10 | Prism of Duality (278304) | 3.1 |  |  |  | 3.1 | 8.1 | 0.2 | 4.0 | 4.2 | top |  |
| 11 | Stormpike Insignia Rank 6 (17904) | 3.9 |  |  |  | 3.9 | 4.6 | 6.1 | 5.1 | 7.9 | top, unvalued: unmodelled use |  |
| 12 | The Hanging Thread (278939) | 6.8 |  |  |  | 6.8 | 6.5 | 6.4 | 7.5 | 6.7 | top |  |
| 13 | Onyxia Blood Talisman (18406) | 4.3 |  |  |  | 4.3 | 4.0 | 5.4 | 7.5 | 4.5 | top |  |
| 14 | Left Tusk of Umbrinoth (278990) | 2.8 |  |  |  | 2.8 | 7.5 | 0.2 | 3.6 | 3.8 | top |  |
| 15 | Talisman of Arathor (20071) | 4.1 | 3.1 |  |  | 7.2 | 6.9 | 7.3 | 7.5 | 7.2 | top |  |
| 16 | Vigilance Charm (18370) | 1.5 | 5.6 |  |  | 7.1 | 7.3 | 6.9 | 7.0 | 7.0 | top, guide |  |
| 17 | Smolderweb's Eye (13213) | 2.8 |  |  |  | 2.8 | 7.0 | 0.6 | 3.5 | 3.7 | top |  |
| 18 | Talisman of Arathor (21117) | 3.4 | 3.3 |  |  | 6.7 | 6.4 | 6.8 | 6.9 | 6.8 | top |  |
| 19 | Thunderbrew's Boot Flask (744) | -0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | top |  |
| 20 | Right Tusk of Umbrinoth (280573) | 2.1 |  |  |  | 2.1 | 6.1 | 0.9 | 2.8 | 3.9 | top |  |
| 21 | Cleansed Vilebranch Medallion (270275) | 2.8 |  |  |  | 2.8 | 5.9 | 1.0 | 3.2 | 3.3 | top, guide |  |
| 22 | Behemoth Bones (280065) | 2.3 | 3.0 |  |  | 5.4 | 5.7 | 5.1 | 5.3 | 5.2 | top |  |
| 23 | Demon's Blood (10779) | 3.4 |  |  |  | 3.4 | 3.0 | 3.7 | 5.6 | 3.6 | top |  |
| 24 | Fingerbreaker Stamp (276743) | 3.1 |  |  |  | 3.1 | 3.0 | 4.0 | 5.6 | 3.5 | top |  |
| 25 | Mark of Tyranny (13966) | 2.0 | 1.4 |  |  | 3.3 | 3.7 | 4.5 | 3.9 | 5.3 | top, guide |  |
| 26 | Eye of the Beast (13968) | 2.1 | 2.3 |  |  | 4.4 | 5.2 | 4.0 | 4.5 | 3.7 | top |  |
| 27 | Smokey's Lighter (13171) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | 5.1 | 5.1 | top |  |
| 28 | Major Recombobulator (18637) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 29 | Ankh of Life (1713) | -0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 30 | Force of Will (11810) | 2.0 | 1.0 |  |  | 3.1 | 3.0 | 3.7 | 4.8 | 3.4 | guide |  |
| 31 | Lifestone (833) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top |  |
| 34 | Heart of Wyrmthalak (22321) | 0.1 | 3.9 |  |  | 4.0 | 3.9 | 3.9 | 3.9 | 3.8 | guide |  |
| 36 | Stormpike Insignia Rank 3 (17901) | 2.0 |  |  |  | 2.0 | 2.3 | 3.1 | 2.5 | 4.0 | unvalued: unmodelled use |  |
| 37 | Stormpike Insignia Rank 4 (17902) | 2.0 |  |  |  | 2.0 | 2.3 | 3.1 | 2.5 | 4.0 | unvalued: unmodelled use |  |
| 38 | Stormpike Insignia Rank 5 (17903) | 2.0 |  |  |  | 2.0 | 2.3 | 3.1 | 2.5 | 4.0 | unvalued: unmodelled use |  |
| 39 | Hand of Justice (11815) | 0.8 | 2.9 |  |  | 3.7 | 3.9 | 3.6 | 3.7 | 3.7 | guide |  |
| 43 | Smoking Heart of the Mountain (11811) | 1.1 | 2.3 |  |  | 3.4 | 3.1 | 3.4 | 3.5 | 3.2 | guide |  |
| 46 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | guide |  |
| 50 | Ultra-Flash Shadow Reflector (18639) | 1.8 |  |  |  | 1.8 | 1.3 | 1.3 | 2.5 | 1.7 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | guide |  |
| 75 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.5 | 1.0 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 79 | Mark of the Chosen (17774) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | guide |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.2 |  |  |  | 0.2 | 0.0 | 0.0 | 0.0 | -0.1 | unvalued: unmodelled use |  |
| 83 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 89 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 122 | Bolt's Charged Eyeball (280032) | 0.0 | -0.1 |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | guide |  |

## mainhand (66 of 915 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 3.4 | 40.3 |  |  | 43.7 | 44.3 | 43.5 | 44.3 | 43.9 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 22.0 |  |  |  | 22.0 | 21.5 | 23.6 | 29.0 | 23.4 | top, top two-hand, current |  |
| 3 | Unyielding Maul (18531) | 16.6 |  |  |  | 16.6 | 15.6 | 18.3 | 21.8 | 17.4 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 17.5 |  |  |  | 17.5 | 16.9 | 19.1 | 20.9 | 17.8 | top, top two-hand |  |
| 5 | Tuskblade Halberd (280059) | 12.9 |  |  |  | 12.9 | 20.4 | 11.1 | 16.4 | 17.2 | top, top two-hand, guide |  |
| 6 | Drazhuul, Harvester of Empires (278678) | 13.3 |  |  |  | 13.3 | 20.1 | 9.2 | 14.7 | 14.6 | top, top two-hand |  |
| 7 | Sorlandris, Branch of a Thousand Shapes (278477) | 14.2 |  |  |  | 14.2 | 15.8 | 14.6 | 17.7 | 15.9 | top, top two-hand |  |
| 8 | Beastslayer's Trident (279910) | 9.5 |  |  |  | 9.5 | 17.5 | 6.2 | 14.0 | 12.9 | top, top two-hand |  |
| 9 | Impervious Giant (11921) | 12.6 |  |  |  | 12.6 | 17.4 | 9.7 | 13.9 | 12.4 | top, top two-hand, guide |  |
| 10 | Worldspine Maul (278427) | 16.3 |  |  |  | 16.3 | 16.6 | 15.8 | 17.0 | 15.4 | top, top two-hand |  |
| 11 | Ice Barbed Spear (19106) | 13.1 |  |  |  | 13.1 | 13.9 | 13.5 | 16.1 | 14.6 | top, top two-hand |  |
| 12 | Strataspike (278614) | 12.1 |  |  |  | 12.1 | 14.4 | 12.2 | 15.6 | 13.2 | top, top two-hand |  |
| 13 | Headspike (10799) | 11.9 |  |  |  | 11.9 | 11.7 | 13.0 | 15.2 | 12.4 | top, top two-hand |  |
| 14 | Legionite Glaive (250619) | 9.6 |  |  |  | 9.6 | 15.2 | 7.1 | 12.2 | 11.4 | top |  |
| 15 | Soulrip Staff (278229) | 13.7 |  |  |  | 13.7 | 15.1 | 13.1 | 14.6 | 12.3 | top, top two-hand |  |
| 16 | Ironbark Staff (20069) | 13.3 |  |  |  | 13.3 | 14.5 | 12.5 | 14.0 | 11.8 | top, top two-hand |  |
| 17 | Fierce Mauler of the Champion (15266, suffix 990575) | 11.5 |  |  |  | 11.5 | 11.1 | 12.5 | 14.4 | 11.9 | top |  |
| 18 | Brutehammer of the Champion (15267, suffix 990575) | 11.5 |  |  |  | 11.5 | 11.1 | 12.5 | 14.4 | 11.9 | top, top two-hand |  |
| 19 | Parallax (278671) | 9.7 |  |  |  | 9.7 | 14.1 | 9.3 | 10.9 | 10.6 | top |  |
| 20 | The Unstoppable Force (19323) | 12.7 |  |  |  | 12.7 | 14.1 | 11.6 | 13.2 | 11.0 | top, guide: unmodelled chance on hit |  |
| 21 | Lord Valthalak's Staff of Command (22335) | 9.7 |  |  |  | 9.7 | 14.0 | 7.6 | 10.9 | 10.7 | top |  |
| 22 | Thorium Poleaxe (250615) | 10.5 |  |  |  | 10.5 | 11.8 | 10.9 | 13.8 | 12.3 | top |  |
| 23 | Enchanted Battlehammer (12776) | 5.2 |  |  |  | 5.2 | 13.7 | 0.4 | 6.7 | 7.0 | top |  |
| 24 | Bear Poking Stick (274419) | 9.9 |  |  |  | 9.9 | 11.1 | 10.2 | 13.1 | 11.6 | top |  |
| 25 | Gallowsbough (278664) | 11.3 |  |  |  | 11.3 | 12.8 | 11.0 | 12.0 | 10.3 | top |  |
| 26 | Painbringer of the Champion (15265, suffix 990546) | 10.2 |  |  |  | 10.2 | 9.8 | 11.0 | 12.6 | 10.5 | top |  |
| 27 | Greenhammer (279261) | 8.3 |  |  |  | 8.3 | 12.6 | 6.2 | 10.3 | 9.9 | top one-hand, guide |  |
| 28 | Abysswalker Greathammer (280206) | 12.5 | -0.4 |  |  | 12.1 | 12.1 | 12.0 | 12.6 | 12.0 | top |  |
| 29 | Stormwraith's Talon (278220) | 8.2 |  |  |  | 8.2 | 12.5 | 6.9 | 10.0 | 10.0 | top one-hand |  |
| 30 | Hammer of Thundering Hooves (280018) | 11.4 |  |  |  | 11.4 | 12.3 | 10.8 | 11.8 | 10.5 | top |  |
| 32 | Secare'alas, Edge of Shattering Skies (278461) | 6.1 | 0.8 |  |  | 6.8 | 12.1 | 3.8 | 8.0 | 8.1 | top one-hand |  |
| 36 | Headmaster's Charge (13937) | 10.2 | 0.4 |  |  | 10.6 | 9.8 | 11.0 | 11.3 | 10.8 | top |  |
| 43 | Dream's Divide (279513) | 6.3 |  |  |  | 6.3 | 10.4 | 4.1 | 7.3 | 7.3 | top one-hand |  |
| 49 | Mastersmith's Hammer (18048) | 6.0 |  |  |  | 6.0 | 9.9 | 3.7 | 6.9 | 6.9 | top one-hand |  |
| 53 | Bandalar's Grasp (278209) | 4.9 |  |  |  | 4.9 | 9.3 | 2.3 | 5.8 | 5.9 | top one-hand |  |
| 58 | Shadowblade (2163) | 3.6 | 0.4 |  |  | 4.1 | 8.5 | 1.8 | 5.4 | 5.3 | top one-hand |  |
| 60 | Flame Wrath (11809) | 7.3 | 0.4 |  |  | 7.7 | 7.4 | 7.7 | 8.0 | 7.7 | guide |  |
| 69 | Spire of the Stoneshaper (12532) | 6.8 |  |  |  | 6.8 | 6.8 | 7.1 | 7.3 | 6.9 | unvalued: unmodelled use |  |
| 70 | Deceit (228162) | 5.0 |  |  |  | 5.0 | 5.1 | 6.2 | 5.8 | 7.1 | top one-hand |  |
| 71 | Scarlet Kris (5267) | 5.5 |  |  |  | 5.5 | 5.7 | 5.8 | 7.0 | 6.3 | top one-hand |  |
| 74 | Edge of Obsession (278670) | 5.0 |  |  |  | 5.0 | 5.5 | 5.3 | 6.9 | 6.0 | top one-hand |  |
| 75 | Might of Hakkar (10838) | 5.0 |  |  |  | 5.0 | 6.8 | 4.0 | 5.7 | 5.5 | top one-hand |  |
| 76 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 5.3 |  |  |  | 5.3 | 5.2 | 5.8 | 6.8 | 5.5 | top one-hand |  |
| 78 | Swiftstrike Cudgel (11964) | 3.1 |  |  |  | 3.1 | 6.7 | 1.3 | 4.3 | 4.2 | top one-hand |  |
| 83 | Timeworn Mace (18376) | 6.0 |  |  |  | 6.0 | 5.8 | 6.0 | 6.3 | 6.0 | top one-hand |  |
| 84 | Tunnelweb Pincer (280085) | 5.1 |  |  |  | 5.1 | 5.5 | 5.1 | 6.2 | 5.3 | top one-hand |  |
| 88 | Sageclaw (20070) | 5.6 |  |  |  | 5.6 | 6.1 | 5.1 | 5.9 | 4.8 | top one-hand |  |
| 89 | Hurley's Tankard (18044) | 5.1 |  |  |  | 5.1 | 5.1 | 5.3 | 6.0 | 5.5 | top one-hand |  |
| 97 | Hammer of the Vesper (18683) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | 5.5 | 5.3 | top one-hand |  |
| 100 | Blade of the New Moon (18372) | 5.1 |  |  |  | 5.1 | 4.7 | 5.3 | 5.5 | 5.2 | top one-hand |  |
| 127 | Fist of Stone (17733) | 3.7 |  |  |  | 3.7 | 3.5 | 3.9 | 4.0 | 3.8 | unvalued: unmodelled chance on hit |  |
| 147 | Enchanted Azsharite Felbane Staff (10698) | 2.8 |  |  |  | 2.8 | 3.2 | 2.4 | 2.7 | 2.6 | unvalued: unmodelled use |  |
| 160 | Hammer of the Titans (12796) | 2.2 |  |  |  | 2.2 | 2.5 | 2.0 | 2.1 | 2.1 | unvalued: unmodelled chance on hit |  |
| 174 | Fist of the Damned (10804) | 1.0 |  |  |  | 1.0 | 1.0 | 1.3 | 1.9 | 1.2 | unvalued: unmodelled chance on hit |  |
| 191 | Enchanted Azsharite Felbane Dagger (10697) | 1.2 |  |  |  | 1.2 | 1.4 | 1.1 | 1.2 | 1.2 | unvalued: unmodelled use |  |
| 192 | Eskhandar's Right Claw (18203) | 0.0 | 1.1 |  | 0.3 | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | set partner |  |
| 199 | Fist of Stone (17943) | 1.0 |  |  |  | 1.0 | 0.9 | 0.9 | 1.0 | 1.0 | unvalued: unmodelled chance on hit |  |
| 220 | Smoldering Claw (12243) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.0 | -0.0 | unvalued: unmodelled chance on hit |  |
| 224 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 225 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 227 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 229 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 230 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 235 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | 7.7 | 6.9 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | 7.7 | 6.9 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | 7.7 | 6.9 | top |  |
| 4 | Skull of Burning Shadows (13524) | 3.6 |  |  |  | 3.6 | 7.5 | 0.9 | 4.6 | 4.3 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.5 |  |  |  | 5.5 | 5.7 | 5.8 | 7.0 | 6.3 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.5 |  |  |  | 5.5 | 5.7 | 5.8 | 7.0 | 6.3 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 5.5 |  |  |  | 5.5 | 5.7 | 5.8 | 7.0 | 6.3 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 5.5 |  |  |  | 5.5 | 5.7 | 5.8 | 7.0 | 6.3 | top |  |
| 9 | Tome of Knowledge (13385) | 5.6 |  |  |  | 5.6 | 6.2 | 5.7 | 6.7 | 6.1 | top |  |
| 10 | Scepter of Interminable Focus (22329) | 3.4 |  |  |  | 3.4 | 6.5 | 1.7 | 3.9 | 3.1 | top |  |
| 11 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 4.9 |  |  |  | 4.9 | 5.1 | 5.2 | 6.3 | 5.6 | top |  |
| 12 | Duskwoven Branch of the Monkey (15936, suffix 608) | 4.9 |  |  |  | 4.9 | 5.1 | 5.2 | 6.3 | 5.6 | top |  |
| 13 | Mystical Orb of the Monkey (15938, suffix 608) | 4.9 |  |  |  | 4.9 | 5.1 | 5.2 | 6.3 | 5.6 | top |  |
| 14 | Councillor's Scepter of the Monkey (15939, suffix 608) | 4.9 |  |  |  | 4.9 | 5.1 | 5.2 | 6.3 | 5.6 | top |  |
| 15 | Opulent Scepter of the Monkey (15984, suffix 608) | 4.9 |  |  |  | 4.9 | 5.1 | 5.2 | 6.3 | 5.6 | top |  |
| 16 | Arachnidian Branch of the Monkey (15985, suffix 608) | 4.9 |  |  |  | 4.9 | 5.1 | 5.2 | 6.3 | 5.6 | top |  |
| 17 | Insurgent's Manifesto (271932) | 5.8 |  |  |  | 5.8 | 5.6 | 6.0 | 6.2 | 5.9 | top |  |
| 18 | Cloud Stone (17737) | 2.2 |  |  |  | 2.2 | 5.9 | 0.2 | 2.8 | 2.9 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 4.4 |  |  |  | 4.4 | 4.6 | 4.6 | 5.6 | 5.0 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 4.4 |  |  |  | 4.4 | 4.6 | 4.6 | 5.6 | 5.0 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 4.4 |  |  |  | 4.4 | 4.6 | 4.6 | 5.6 | 5.0 | top |  |
| 22 | Despair's End (278405) | 5.1 |  |  |  | 5.1 | 5.1 | 5.3 | 5.5 | 5.2 | top |  |
| 23 | Brightly Glowing Stone (18523) | 4.8 |  |  |  | 4.8 | 4.4 | 4.9 | 5.1 | 4.8 | top |  |
| 24 | Insurgent's Manifesto (271933) | 4.8 |  |  |  | 4.8 | 4.6 | 4.9 | 5.1 | 4.8 | top |  |
| 25 | Faintly Glowing Orb (279912) | 4.4 |  |  |  | 4.4 | 4.1 | 4.6 | 4.7 | 4.5 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 3.4 |  |  |  | 3.4 | 3.1 | 3.5 | 3.6 | 3.5 | unvalued: unmodelled use |  |
| 65 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -3.1 |  |  |  | -3.1 | -3.7 | -3.4 | -5.0 | -4.2 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | top, guide |  |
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

