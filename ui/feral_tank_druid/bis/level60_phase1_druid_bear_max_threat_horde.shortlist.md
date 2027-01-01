# Shortlist: druid_bear_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `77eca785befec0ed7c75`, in 3m2s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.4% (below 8% hit), Defense 419.0 (below 440 Defense).

Final set: hit 6.4% (below 8% hit), Defense 419.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 2.0625, Expertise 1.8520, Crit 1.1052, Dodge 0.6725, Defense 0.2514, MeleeHaste 0.2484
- below 8% hit: Hit 3.8475, Expertise 1.6339, Crit 0.7972, MeleeHaste 0.6214, Defense 0.2590, Stamina 0.1137
- above 8% hit: Expertise 1.7672, Crit 0.8415, Dodge 0.4898, MeleeHaste 0.4086, Defense 0.3074, Hit 0.1393
- below 440 Defense: Hit 2.2332, Expertise 1.7920, Dodge 1.0624, Crit 0.9967, MeleeHaste 0.4639, Defense 0.3045
- above 440 Defense: Hit 1.8918, Dodge 1.1248, Crit 0.7763, Stamina 0.1319, Agility 0.1024, Defense 0.0995

## head (37 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hood of Fractured Halls (278972) | 16.0 |  |  |  | 16.0 | 18.5 | 12.2 | 17.0 | 14.9 | top |  |
| 2 | Grovekeeper Headdress (280986) | 14.9 |  |  | 2.1 | 17.0 | 16.1 | 17.2 | 18.1 | 14.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Roostkeeper's Visage (278273) | 17.1 |  |  |  | 17.1 | 16.5 | 17.3 | 17.7 | 12.8 | top, current | yes |
| 4 | Thaloruun, Crown of the Wild King (278488) | 16.4 |  |  |  | 16.4 | 15.4 | 15.4 | 17.0 | 13.3 | top |  |
| 5 | Mask of the Dreadmother (278936) | 15.3 |  |  |  | 15.3 | 14.7 | 15.5 | 16.4 | 13.0 | top |  |
| 6 | Mask of the Unforgiven (13404) | 13.1 |  |  |  | 13.1 | 16.0 | 9.5 | 13.8 | 11.0 | top, guide |  |
| 7 | Mask of Festering Madness (278237) | 14.2 |  |  |  | 14.2 | 15.5 | 11.5 | 15.4 | 13.4 | top |  |
| 8 | Starsong Circlet (278457) | 12.5 |  |  |  | 12.5 | 15.0 | 9.4 | 13.0 | 11.5 | top |  |
| 9 | Feralheart Faceguard (226801) | 13.8 |  |  | 0.4 | 14.1 | 13.4 | 14.0 | 14.8 | 12.6 | top, guide |  |
| 10 | Grovekeeper Cowl (280998) | 11.5 |  |  | 1.9 | 13.4 | 14.5 | 11.6 | 13.7 | 12.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Outlaw's Collar (279253) | 13.5 |  |  |  | 13.5 | 11.9 | 13.0 | 14.1 | 12.4 | top, guide |  |
| 12 | Grovekeeper Antlers (280992) | 12.6 |  |  | 0.4 | 13.0 | 12.5 | 12.5 | 13.6 | 12.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Warbear Helm (252485) | 12.8 |  |  |  | 12.8 | 12.1 | 12.5 | 13.4 | 12.1 | top, guide |  |
| 14 | Scarlet Executioner's Guise (284086) | 10.3 |  |  |  | 10.3 | 13.2 | 7.1 | 10.7 | 9.3 | top |  |
| 15 | Feralheart Cap (226792) | 11.8 |  |  | 0.4 | 12.2 | 11.4 | 11.6 | 12.7 | 11.2 | top |  |
| 16 | Helm of Fire (8348) | 7.1 | 4.2 |  |  | 11.3 | 10.7 | 11.2 | 12.0 | 11.0 | top |  |
| 17 | Tattered Leather Hood (18698) | 11.0 |  |  |  | 11.0 | 11.9 | 9.1 | 11.6 | 10.3 | top, guide |  |
| 18 | Eye of Rend (12587) | 11.4 |  |  |  | 11.4 | 11.6 | 10.0 | 11.5 | 10.1 | top |  |
| 19 | Bone Ring Helm (14539) | 11.0 |  |  |  | 11.0 | 10.3 | 11.3 | 11.5 | 9.8 | top, guide |  |
| 20 | Shadowcraft Cap (16707) | 10.1 |  |  | 0.6 | 10.7 | 9.9 | 10.5 | 11.5 | 10.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Ghostshroud (11925) | 10.1 |  |  |  | 10.1 | 9.3 | 9.8 | 10.8 | 9.5 | top |  |
| 23 | Supreme Crown of the Champion (15439, suffix 990575) | 9.9 |  |  |  | 9.9 | 9.6 | 10.2 | 10.3 | 8.3 | top |  |
| 24 | Defias Enforcer's Mask (287019) | 10.2 |  |  |  | 10.2 | 9.7 | 10.0 | 10.3 | 7.8 | top, guide: set not in the sim |  |
| 25 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 9.8 |  |  |  | 9.8 | 9.5 | 10.1 | 10.2 | 8.3 | top |  |
| 26 | Mighty Helmet of the Champion (10150, suffix 990575) | 9.8 |  |  |  | 9.8 | 9.5 | 10.1 | 10.2 | 8.2 | top |  |
| 27 | Grand Crown of the Champion (15193, suffix 990575) | 9.8 |  |  |  | 9.8 | 9.5 | 10.1 | 10.2 | 8.2 | top |  |
| 32 | Stormrage Cover (16900) | 9.7 |  |  |  | 9.7 | 8.8 | 9.9 | 9.7 | 8.7 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grovekeeper Cover (280977) | 9.1 |  |  |  | 9.1 | 8.4 | 9.2 | 9.2 | 8.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Feralheart Headdress (226786) | 8.5 |  |  | 0.4 | 8.9 | 8.1 | 8.8 | 8.9 | 8.0 | set partner |  |
| 42 | Feralheart Cowl (226773) | 8.4 |  |  | 0.4 | 8.8 | 8.0 | 8.7 | 8.8 | 7.8 | set partner |  |
| 55 | Wildheart Cowl (16720) | 6.9 |  |  | 0.6 | 7.5 | 7.2 | 7.5 | 7.6 | 6.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Mask (16698) | 4.5 |  |  | 0.2 | 4.8 | 4.3 | 4.8 | 4.8 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | The Postmaster's Band (13390) | 3.8 |  |  | 0.8 | 4.6 | 4.3 | 4.6 | 4.7 | 4.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 98 | Devout Crown (16693) | 4.3 |  |  | 0.2 | 4.5 | 4.1 | 4.6 | 4.6 | 4.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Crown (16686) | 3.9 |  |  | 0.2 | 4.1 | 3.8 | 4.2 | 4.2 | 3.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 2.2 |  |  |  | 2.2 | 2.2 | 2.3 | 2.3 | 2.0 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 5.9 |  |  |  | 5.9 | 8.4 | 2.7 | 6.6 | 5.7 | top, current |  |
| 2 | Horn of Ve'han (275736) | 5.3 |  |  |  | 5.3 | 7.4 | 3.1 | 5.8 | 4.3 | top, guide |  |
| 3 | Gorget of Remorse (278475) | 6.5 |  |  |  | 6.5 | 7.2 | 5.2 | 6.6 | 4.3 | top |  |
| 4 | Great Bear's Mark (278323) | 6.4 |  |  |  | 6.4 | 6.1 | 6.4 | 6.6 | 3.7 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 4.9 |  |  |  | 4.9 | 6.2 | 2.6 | 5.2 | 4.5 | top |  |
| 6 | Skywarden Pendant (278298) | 4.7 |  |  |  | 4.7 | 6.0 | 2.4 | 5.2 | 4.4 | top |  |
| 7 | Locket of Forbidden Love (279498) | 5.8 |  |  |  | 5.8 | 4.8 | 5.2 | 5.9 | 3.6 | top |  |
| 8 | Beads of Ogre Might (22150) | 4.1 |  |  |  | 4.1 | 5.9 | 1.9 | 4.2 | 3.8 | top, guide |  |
| 9 | Star of Mystaria (12103) | 3.6 |  |  |  | 3.6 | 5.8 | 1.1 | 3.8 | 3.4 | top |  |
| 10 | Oath of Elune (278538) | 5.1 |  |  |  | 5.1 | 4.3 | 5.1 | 5.8 | 4.7 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 3.8 |  |  |  | 3.8 | 5.3 | 1.9 | 4.0 | 3.6 | top |  |
| 12 | Sentimental Locket (276740) | 3.2 |  |  |  | 3.2 | 4.9 | 1.2 | 3.3 | 2.8 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 4.1 |  |  |  | 4.1 | 3.8 | 3.7 | 4.7 | 4.1 | top, guide |  |
| 14 | Pendant of Celerity (22340) | 3.0 |  |  |  | 3.0 | 4.6 | 1.0 | 3.5 | 2.9 | top |  |
| 15 | Nacreous Shell Necklace (22403) | 3.0 |  |  |  | 3.0 | 4.6 | 1.1 | 3.2 | 2.8 | top |  |
| 16 | King's Covenant (278495) | 2.3 |  |  |  | 2.3 | 4.2 | 0.2 | 2.5 | 2.1 | top |  |
| 17 | Riptide Pendant (278933) | 4.0 |  |  |  | 4.0 | 3.8 | 3.5 | 3.9 | 3.6 | top |  |
| 18 | Evil Eye Pendant (18381) | 3.2 |  |  |  | 3.2 | 3.0 | 3.4 | 4.0 | 2.2 | top, guide |  |
| 19 | Medallion of Grand Marshal Morris (13091) | 3.4 |  |  |  | 3.4 | 3.4 | 4.0 | 4.0 | 1.9 | top, guide |  |
| 20 | Eskhandar's Collar (18205) | 3.7 |  |  | 0.3 | 4.0 | 3.6 | 3.6 | 3.9 | 3.6 | top |  |
| 21 | Talisman of Evasion (13177) | 3.0 |  |  |  | 3.0 | 2.3 | 3.0 | 3.9 | 2.5 | top, guide |  |
| 22 | Artifact Seeker's Pendant (277202) | 3.5 |  |  |  | 3.5 | 3.2 | 3.3 | 3.7 | 3.4 | top |  |
| 23 | Mark of Captivity (287024) | 3.4 |  |  |  | 3.4 | 3.3 | 3.6 | 3.7 | 2.6 | top |  |
| 24 | Verek's Collar (11755) | 2.9 |  |  |  | 2.9 | 2.4 | 2.8 | 3.5 | 2.9 | top |  |
| 25 | Whisperchain Amulet (278453) | 3.4 |  |  |  | 3.4 | 2.6 | 3.1 | 3.2 | 2.8 | top |  |
| 26 | Scout's Medallion (19534) | 2.8 |  |  |  | 2.8 | 2.3 | 2.6 | 3.2 | 2.9 | top |  |
| 27 | Prismatic Pendant of the Champion (12048, suffix 990417) | 3.0 |  |  |  | 3.0 | 2.9 | 3.1 | 3.2 | 2.5 | top |  |
| 28 | Conqueror's Medallion (12059) | 2.9 |  |  |  | 2.9 | 2.7 | 2.7 | 3.1 | 2.8 | top |  |
| 30 | Vermilion Necklace of the Champion (12027, suffix 990421) | 2.8 |  |  |  | 2.8 | 2.7 | 2.9 | 3.0 | 2.3 | top |  |
| 31 | Granite Necklace of the Champion (12036, suffix 990421) | 2.8 |  |  |  | 2.8 | 2.7 | 2.9 | 3.0 | 2.3 | top |  |
| 32 | Jungle Necklace of the Champion (12046, suffix 990421) | 2.8 |  |  |  | 2.8 | 2.7 | 2.9 | 3.0 | 2.3 | top |  |
| 33 | Abyssal War Beads (20695) | 2.9 |  |  |  | 2.9 | 2.7 | 2.7 | 2.9 | 2.8 | top |  |
| 75 | Lei of Lilies (1315) | 1.3 |  |  |  | 1.3 | 1.1 | 1.4 | 1.3 | 1.3 | unvalued: unmodelled use |  |

## shoulder (40 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 13.6 |  |  | 2.1 | 15.6 | 15.1 | 15.8 | 16.5 | 13.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Doomwarden Spaulders (278987) | 15.0 |  |  |  | 15.0 | 14.4 | 15.3 | 15.5 | 10.6 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 11.7 |  |  | 2.1 | 13.8 | 13.3 | 14.0 | 14.5 | 12.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 13.3 |  |  |  | 13.3 | 12.7 | 13.7 | 14.4 | 11.0 | top |  |
| 5 | Auroral Epaulets (278607) | 9.6 |  |  |  | 9.6 | 13.1 | 5.6 | 10.1 | 8.6 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 11.7 |  |  | 0.5 | 12.2 | 11.4 | 11.7 | 12.9 | 11.3 | top, guide |  |
| 7 | Truestrike Shoulders (12927) | 10.0 |  |  |  | 10.0 | 12.6 | 7.1 | 10.4 | 9.2 | top, guide |  |
| 8 | Twin Fang Mantle (278660) | 11.8 |  |  |  | 11.8 | 12.2 | 10.4 | 12.4 | 11.0 | top |  |
| 9 | Spaulders of Lost Paths (278421) | 11.3 |  |  |  | 11.3 | 12.3 | 9.3 | 12.2 | 10.6 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 11.1 |  |  | 0.4 | 11.5 | 10.8 | 11.1 | 12.0 | 10.5 | top |  |
| 11 | Grovekeeper Mantle (280993) | 11.1 |  |  | 0.4 | 11.5 | 11.0 | 11.2 | 12.0 | 10.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Pauldrons (226798) | 10.9 |  |  | 0.4 | 11.2 | 10.7 | 11.3 | 11.9 | 9.7 | top, guide |  |
| 13 | Darkspear Pauldrons (272105) | 10.5 |  |  |  | 10.5 | 9.4 | 10.0 | 11.4 | 9.8 | top, guide |  |
| 14 | Deepburn Mantle (278946) | 8.6 |  |  |  | 8.6 | 10.7 | 5.5 | 8.8 | 7.7 | top |  |
| 15 | Grovekeeper Mantle (273890) | 9.6 |  |  | 0.4 | 10.1 | 9.6 | 9.8 | 10.4 | 9.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Wyrmhide Spaulders (12082) | 7.6 |  |  |  | 7.6 | 10.3 | 4.7 | 8.0 | 6.9 | top |  |
| 17 | Feralheart Spaulders (226778) | 8.3 |  |  | 0.4 | 8.7 | 10.1 | 6.9 | 9.0 | 8.0 | top |  |
| 18 | Golden Mantle of the Dawn (19058) | 9.5 |  |  |  | 9.5 | 9.0 | 9.3 | 10.0 | 8.9 | top |  |
| 19 | Grovekeeper Shoulderpads (280999) | 7.8 |  |  | 1.9 | 9.7 | 9.1 | 9.9 | 9.9 | 9.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Death's Clutch (14503) | 9.1 |  |  |  | 9.1 | 9.8 | 7.8 | 9.6 | 8.4 | top |  |
| 21 | Shadowcraft Spaulders (16708) | 8.2 |  |  | 0.6 | 8.8 | 8.5 | 8.3 | 9.7 | 8.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Feralheart Epaulets (226790) | 8.7 |  |  | 0.4 | 9.1 | 8.6 | 8.8 | 9.5 | 8.4 | top |  |
| 23 | Dreamless Sky Epaulets (278441) | 7.3 |  |  |  | 7.3 | 9.5 | 4.7 | 7.6 | 6.7 | top |  |
| 24 | Wyrmtongue Shoulders (13358) | 8.2 |  |  |  | 8.2 | 7.5 | 8.0 | 9.0 | 7.8 | top |  |
| 25 | Grovekeeper Shoulderpads (273886) | 6.8 |  |  | 1.9 | 8.7 | 8.2 | 9.0 | 8.9 | 8.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Sunken Spaulders (278442) | 8.6 |  |  |  | 8.6 | 7.8 | 8.4 | 8.6 | 7.6 | top |  |
| 29 | Mantle of Malignant Ascension (279482) | 8.4 |  |  |  | 8.4 | 7.7 | 8.3 | 8.4 | 7.4 | top |  |
| 30 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 8.1 |  |  |  | 8.1 | 7.8 | 8.3 | 8.4 | 6.9 | top |  |
| 31 | Supreme Shoulders of the Champion (15441, suffix 990458) | 8.1 |  |  |  | 8.1 | 7.8 | 8.3 | 8.4 | 6.9 | top |  |
| 32 | Stormshroud Shoulders (15058) | 7.8 |  |  | 0.2 | 8.0 | 6.8 | 7.7 | 8.4 | 7.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 7.8 |  |  |  | 7.8 | 7.0 | 7.6 | 8.3 | 7.2 | guide |  |
| 37 | Grovekeeper Pauldrons (280976) | 7.9 |  |  |  | 7.9 | 7.3 | 8.0 | 8.0 | 7.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Defias Enforcer's Shoulderpads (276741) | 7.6 |  |  |  | 7.6 | 7.3 | 7.3 | 7.6 | 6.8 | unvalued: set not in the sim |  |
| 52 | Grovekeeper Pauldrons (273894) | 6.9 |  |  |  | 6.9 | 6.4 | 7.0 | 7.0 | 6.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 53 | Feralheart Mantle (226785) | 6.4 |  |  | 0.4 | 6.8 | 6.4 | 6.9 | 6.9 | 6.2 | set partner |  |
| 61 | Wildheart Spaulders (16718) | 5.7 |  |  | 0.6 | 6.3 | 6.0 | 6.4 | 6.4 | 5.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 4.1 |  |  | 0.2 | 4.4 | 4.0 | 4.5 | 4.4 | 4.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Mantle (16689) | 3.1 |  |  | 0.2 | 3.3 | 3.1 | 3.4 | 3.4 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Mantle (16695) | 2.8 |  |  | 0.2 | 3.0 | 2.9 | 3.1 | 3.1 | 2.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 2.0 |  |  |  | 2.0 | 2.0 | 2.1 | 2.1 | 1.8 | unvalued: set not in the sim |  |

## back (28 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 8.4 |  |  |  | 8.4 | 9.8 | 6.6 | 8.8 | 7.3 | top, current | yes |
| 2 | Cloak of the Unerring (278412) | 7.8 |  |  |  | 7.8 | 9.4 | 5.5 | 8.2 | 7.3 | top |  |
| 3 | Omenfur Pelt (278962) | 7.5 |  |  |  | 7.5 | 9.3 | 4.8 | 8.3 | 7.2 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 8.9 |  |  |  | 8.9 | 8.5 | 9.1 | 9.2 | 4.7 | top |  |
| 5 | Eskhandar's Pelt (18204) | 7.0 |  |  | 0.3 | 7.3 | 8.6 | 5.0 | 7.4 | 6.5 | top |  |
| 6 | Howler's Furs (272414) | 6.0 |  |  |  | 6.0 | 7.8 | 3.9 | 6.2 | 5.5 | top, guide |  |
| 7 | Stalwart Cloak (272415) | 6.4 |  |  |  | 6.4 | 7.7 | 4.4 | 6.6 | 5.7 | top, guide |  |
| 8 | Astral Veil (278539) | 5.4 |  |  |  | 5.4 | 7.1 | 3.4 | 5.7 | 5.0 | top |  |
| 9 | Decayer's Drape (278270) | 4.8 |  |  |  | 4.8 | 6.3 | 3.1 | 5.1 | 4.5 | top |  |
| 10 | Shifting Cloak (18511) | 5.1 |  |  |  | 5.1 | 4.0 | 4.7 | 6.0 | 5.4 | top |  |
| 11 | Drape of the Black Thorn (278215) | 6.0 |  |  |  | 6.0 | 5.5 | 5.5 | 5.9 | 5.3 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 5.5 |  |  |  | 5.5 | 5.2 | 5.2 | 5.9 | 5.2 | top |  |
| 13 | Redoubt Cloak (18495) | 5.4 |  |  |  | 5.4 | 5.1 | 5.8 | 5.8 | 4.1 | top, guide |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 5.4 |  |  |  | 5.4 | 4.9 | 5.1 | 5.6 | 5.0 | top, guide |  |
| 15 | Cloak of Flames (3475) | 3.8 |  |  |  | 3.8 | 5.6 | 1.9 | 4.0 | 3.5 | top |  |
| 16 | Arcanoweave Cloak (272411) | 3.7 |  |  |  | 3.7 | 5.4 | 1.8 | 3.9 | 3.3 | top |  |
| 17 | Deathguard's Cloak (20068) | 5.2 |  |  |  | 5.2 | 5.1 | 4.9 | 5.4 | 4.9 | top |  |
| 18 | Pale Moon Cloak (18734) | 5.2 |  |  |  | 5.2 | 5.3 | 4.5 | 5.1 | 4.7 | top |  |
| 19 | Phantom Commander Cloak (278259) | 4.5 |  |  |  | 4.5 | 4.1 | 4.1 | 5.2 | 4.4 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 4.7 |  |  |  | 4.7 | 5.2 | 3.7 | 4.8 | 4.2 | top |  |
| 21 | Predator's Shroud (287044) | 4.7 |  |  |  | 4.7 | 4.3 | 4.6 | 5.1 | 4.6 | top |  |
| 22 | Fel Cape (279269) | 5.0 |  |  |  | 5.0 | 4.3 | 4.8 | 5.0 | 4.5 | top |  |
| 23 | Phantasmal Cloak (18689) | 4.9 |  |  |  | 4.9 | 4.7 | 4.6 | 4.9 | 4.4 | top |  |
| 25 | Bloodmoon Cloak (12967) | 4.6 |  |  |  | 4.6 | 4.3 | 4.9 | 4.8 | 4.0 | top |  |
| 26 | Chromatic Cloak (18509) | 4.8 |  |  |  | 4.8 | 4.0 | 4.6 | 4.6 | 4.0 | top |  |
| 27 | Cloak of Warding (18413) | 4.5 |  |  |  | 4.5 | 4.2 | 4.6 | 4.8 | 3.1 | top, guide |  |
| 28 | The Emperor's New Cape (11930) | 4.4 |  |  |  | 4.4 | 3.9 | 4.4 | 4.7 | 4.3 | top |  |
| 30 | Horseman's Unyielding Shroud (284100) | 4.5 |  |  |  | 4.5 | 4.4 | 4.3 | 4.5 | 4.2 | top |  |

## chest (40 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 16.7 |  |  | 2.1 | 18.7 | 18.1 | 18.8 | 19.7 | 16.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 17.1 |  |  |  | 17.1 | 19.5 | 12.8 | 18.7 | 14.2 | top |  |
| 3 | Dreambound Husk (278429) | 17.8 |  |  |  | 17.8 | 17.5 | 17.9 | 19.0 | 14.9 | top |  |
| 4 | Tunic of the Restless (278449) | 16.3 |  |  |  | 16.3 | 17.3 | 13.6 | 17.5 | 15.2 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 16.6 |  |  |  | 16.6 | 17.5 | 13.8 | 17.3 | 15.0 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 15.8 |  |  |  | 15.8 | 16.8 | 13.4 | 17.1 | 14.9 | top |  |
| 7 | Grovekeeper Vest (281000) | 13.5 |  |  | 1.9 | 15.3 | 16.9 | 13.0 | 15.7 | 14.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Feralheart Armor (226804) | 15.7 |  |  | 0.4 | 16.1 | 15.2 | 16.0 | 16.9 | 14.1 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 14.9 |  |  | 0.4 | 15.3 | 14.6 | 14.8 | 16.2 | 14.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 13.3 |  |  |  | 13.3 | 14.0 | 10.8 | 14.7 | 12.3 | top |  |
| 11 | Shadowcraft Tunic (16721) | 12.1 |  |  | 0.6 | 12.7 | 13.2 | 11.0 | 13.8 | 12.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 12.9 |  |  | 0.4 | 13.2 | 12.4 | 12.7 | 13.8 | 12.1 | top |  |
| 13 | Songbird Blouse (13378) | 12.8 |  |  |  | 12.8 | 12.3 | 13.0 | 13.6 | 11.0 | top, guide |  |
| 14 | Timbermaw Tunic (252484) | 12.6 |  |  |  | 12.6 | 12.3 | 11.6 | 13.2 | 11.3 | top, guide |  |
| 15 | Robe of Withered Boughs (278236) | 9.1 |  |  |  | 9.1 | 12.4 | 5.4 | 9.6 | 8.4 | top |  |
| 16 | Demonhide Harness (278608) | 11.8 |  |  |  | 11.8 | 10.7 | 11.7 | 11.9 | 10.5 | top |  |
| 17 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 10.6 |  |  |  | 10.6 | 10.0 | 10.5 | 11.2 | 10.0 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 11.3 |  |  |  | 11.3 | 10.9 | 11.6 | 11.7 | 9.6 | top |  |
| 18 | Supreme Breastplate of the Beast (15442, suffix 990594) | 10.6 |  |  |  | 10.6 | 10.0 | 10.5 | 11.2 | 10.0 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 11.3 |  |  |  | 11.3 | 10.9 | 11.6 | 11.7 | 9.6 | top |  |
| 19 | Cadaverous Armor (14637) | 10.4 |  |  | 0.9 | 11.3 | 11.1 | 10.9 | 11.7 | 10.6 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 11.0 |  |  |  | 11.0 | 10.6 | 11.3 | 11.4 | 9.3 | top |  |
| 21 | Robes of Dark Summons (280057) | 8.5 |  |  |  | 8.5 | 11.4 | 5.2 | 8.9 | 7.9 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 10.4 |  |  |  | 10.4 | 9.7 | 10.7 | 11.4 | 8.8 | top |  |
| 23 | Nightshade Tunic of the Champion (10220, suffix 990575) | 10.9 |  |  |  | 10.9 | 10.5 | 11.2 | 11.3 | 9.2 | top |  |
| 25 | Grand Breastplate of the Champion (15195, suffix 990575) | 10.8 |  |  |  | 10.8 | 10.4 | 11.1 | 11.3 | 9.1 | top |  |
| 26 | Defias Enforcer's Chest (287020) | 10.4 |  |  |  | 10.4 | 9.9 | 10.0 | 11.2 | 9.8 | unvalued: set not in the sim |  |
| 27 | Peerless Armor of the Champion (15433, suffix 990575) | 10.7 |  |  |  | 10.7 | 10.4 | 11.0 | 11.2 | 9.1 | top |  |
| 28 | Mixologist's Tunic (12793) | 10.6 |  |  |  | 10.6 | 10.2 | 10.4 | 11.1 | 9.9 | top |  |
| 29 | Tombstone Breastplate (13944) | 11.1 |  |  |  | 11.1 | 10.2 | 10.5 | 11.0 | 9.6 | top |  |
| 30 | Grovekeeper Chestguard (280974) | 10.9 |  |  |  | 10.9 | 10.1 | 11.0 | 11.1 | 10.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 33 | Feralheart Embrace (226783) | 10.1 |  |  | 0.4 | 10.5 | 9.6 | 10.5 | 10.6 | 9.3 | set partner |  |
| 46 | Feralheart Vest (226776) | 8.7 |  |  | 0.4 | 9.1 | 8.5 | 9.5 | 9.4 | 8.3 | set partner |  |
| 51 | Stormshroud Armor (15056) | 8.6 |  |  | 0.2 | 8.8 | 7.5 | 8.2 | 9.1 | 8.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 54 | Wildheart Vest (16706) | 8.0 |  |  | 0.6 | 8.6 | 8.1 | 8.7 | 8.7 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Robe (16700) | 5.8 |  |  | 0.2 | 6.0 | 5.4 | 6.2 | 6.2 | 5.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | The Postmaster's Tunic (13388) | 4.8 |  |  | 0.8 | 5.6 | 5.2 | 5.7 | 5.7 | 5.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 4.9 |  |  | 0.2 | 5.1 | 4.7 | 5.2 | 5.2 | 4.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 4.4 |  |  | 0.2 | 4.6 | 4.3 | 4.7 | 4.7 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Robe (20407) | 2.7 |  |  |  | 2.7 | 2.6 | 2.8 | 2.8 | 2.4 | unvalued: set not in the sim |  |

## wrist (31 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 9.6 |  |  |  | 9.6 | 11.6 | 6.5 | 10.5 | 9.1 | top, current | yes |
| 2 | Destructive Bindings (278948) | 9.5 |  |  |  | 9.5 | 11.6 | 7.3 | 10.4 | 8.7 | top |  |
| 3 | Astral Bindings (278300) | 9.6 |  |  |  | 9.6 | 9.1 | 9.8 | 9.9 | 6.6 | top |  |
| 4 | Stillwind's Bindings (278502) | 8.4 |  |  |  | 8.4 | 9.6 | 6.4 | 9.1 | 7.9 | top |  |
| 5 | Blackmist Armguards (12966) | 7.4 |  |  |  | 7.4 | 8.7 | 5.4 | 7.5 | 6.7 | top, guide |  |
| 6 | Dreamsap Wristguards (278542) | 6.2 |  |  |  | 6.2 | 7.7 | 4.3 | 6.4 | 5.6 | top |  |
| 7 | Feralheart Wristguards (226796) | 6.9 |  |  | 0.4 | 7.3 | 7.0 | 7.3 | 7.7 | 6.5 | top, guide |  |
| 8 | Forest Stalker's Bracers (19587) | 7.0 |  |  |  | 7.0 | 6.6 | 6.6 | 7.6 | 6.6 | top |  |
| 9 | Bands of the Abyss (278435) | 6.6 |  |  |  | 6.6 | 6.2 | 6.3 | 7.2 | 6.3 | top |  |
| 10 | Magistrate's Cuffs (18726) | 6.3 |  |  |  | 6.3 | 6.0 | 6.8 | 6.8 | 5.0 | top |  |
| 11 | Black Court Bindings (279047) | 5.2 |  |  |  | 5.2 | 6.7 | 3.3 | 5.4 | 4.8 | top |  |
| 12 | Forest Stalker's Bracers (19589) | 6.1 |  |  |  | 6.1 | 5.7 | 5.7 | 6.7 | 5.8 | top |  |
| 13 | Moonwake Bands (278210) | 4.9 |  |  |  | 4.9 | 6.5 | 3.1 | 5.2 | 4.6 | top |  |
| 14 | Feralheart Bands (226788) | 5.7 |  |  | 0.4 | 6.1 | 5.8 | 5.9 | 6.4 | 5.7 | top |  |
| 15 | Yeti Hide Bracers (19113) | 6.0 |  |  |  | 6.0 | 5.6 | 5.9 | 6.3 | 5.7 | top |  |
| 16 | Bracers of the Eclipse (18375) | 5.9 |  |  |  | 5.9 | 5.7 | 5.6 | 6.3 | 5.6 | top |  |
| 17 | Wristguards of Renown (22204) | 5.8 |  |  |  | 5.8 | 5.5 | 5.5 | 6.1 | 5.4 | top |  |
| 18 | Malefic Bracers (18700) | 5.8 |  |  |  | 5.8 | 5.3 | 5.9 | 6.1 | 5.2 | top, guide |  |
| 19 | Shadowcraft Bracers (16710) | 4.9 |  |  | 0.6 | 5.5 | 5.0 | 5.4 | 6.0 | 5.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | War Painted Cuffs (277222) | 5.0 |  |  |  | 5.0 | 4.8 | 5.5 | 5.4 | 3.9 | top |  |
| 21 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 4.9 |  |  |  | 4.9 | 4.6 | 4.8 | 5.2 | 4.6 | top |  |
| 21 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 5.2 |  |  |  | 5.2 | 5.0 | 5.3 | 5.4 | 4.4 | top |  |
| 22 | Mighty Armsplints of the Champion (10147, suffix 990421) | 5.2 |  |  |  | 5.2 | 5.0 | 5.3 | 5.4 | 4.4 | top |  |
| 23 | Supreme Bracers of the Champion (15436, suffix 990421) | 5.2 |  |  |  | 5.2 | 5.0 | 5.3 | 5.4 | 4.4 | top |  |
| 27 | Tattered Explorer's Cuffs (287039) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | 5.2 | 4.7 | top |  |
| 45 | Feralheart Wraps (226775) | 3.9 |  |  | 0.4 | 4.2 | 4.0 | 4.3 | 4.3 | 3.9 | set partner |  |
| 46 | Feralheart Bindings (226782) | 3.9 |  |  | 0.4 | 4.2 | 4.0 | 4.3 | 4.3 | 3.9 | set partner |  |
| 57 | Wildheart Bracers (16714) | 3.0 |  |  | 0.6 | 3.6 | 3.6 | 3.6 | 3.7 | 3.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Bracers (16703) | 2.6 |  |  | 0.2 | 2.8 | 2.6 | 2.9 | 2.9 | 2.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Bracers (16697) | 2.2 |  |  | 0.2 | 2.4 | 2.2 | 2.5 | 2.4 | 2.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Bindings (16683) | 2.0 |  |  | 0.2 | 2.2 | 2.0 | 2.4 | 2.3 | 2.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 14.8 |  |  |  | 14.8 | 16.5 | 13.0 | 15.6 | 10.9 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 13.5 |  |  | 2.1 | 15.6 | 15.1 | 15.8 | 16.1 | 11.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 14.8 |  |  |  | 14.8 | 14.2 | 14.7 | 15.5 | 9.5 | top |  |
| 4 | Mooncrusher Handguards (278924) | 13.9 |  |  |  | 13.9 | 13.3 | 14.1 | 14.4 | 9.8 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 11.5 |  |  | 2.1 | 13.6 | 13.2 | 13.7 | 13.9 | 10.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Songwood Grasps (278941) | 10.4 |  |  |  | 10.4 | 13.8 | 7.0 | 11.1 | 9.3 | top |  |
| 7 | Godhunter Grips (278390) | 11.2 |  |  |  | 11.2 | 11.6 | 9.8 | 12.0 | 10.5 | top |  |
| 8 | Gloves of Stolen Divinity (280209) | 10.8 |  |  |  | 10.8 | 9.9 | 10.1 | 11.5 | 9.9 | top |  |
| 9 | Feralheart Grips (226802) | 10.0 |  |  | 0.4 | 10.3 | 9.5 | 10.4 | 11.4 | 9.2 | top, guide |  |
| 10 | Grovekeeper Mitts (280997) | 10.0 |  |  | 0.4 | 10.4 | 9.8 | 10.0 | 11.0 | 9.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Raider Gloves (272099) | 10.0 |  |  |  | 10.0 | 9.3 | 9.5 | 10.9 | 9.5 | top |  |
| 12 | Grovekeeper Mitts (273889) | 8.7 |  |  | 0.4 | 9.1 | 8.7 | 8.8 | 9.6 | 8.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Quickdraw Gloves (18377) | 8.7 |  |  |  | 8.7 | 8.1 | 8.9 | 9.6 | 7.4 | top |  |
| 14 | Raider Gloves (272100) | 8.6 |  |  |  | 8.6 | 8.0 | 8.2 | 9.4 | 8.2 | top, guide |  |
| 15 | Devilsaur Gauntlets (15063) | 7.2 |  |  | 2.1 | 9.2 | 8.8 | 8.8 | 9.2 | 8.4 | top |  |
| 16 | Vaelorian's Clutches (278264) | 8.6 |  |  |  | 8.6 | 8.1 | 8.3 | 9.2 | 8.1 | top |  |
| 17 | Grovekeeper Grips (281003) | 7.1 |  |  | 1.9 | 9.0 | 8.5 | 9.1 | 9.1 | 8.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Plaguebat Fur Gloves (18744) | 8.3 |  |  |  | 8.3 | 7.5 | 8.5 | 8.9 | 7.2 | top |  |
| 19 | Timbermaw Brawlers (19049) | 8.3 |  |  |  | 8.3 | 8.1 | 7.8 | 8.8 | 7.8 | top |  |
| 20 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 8.1 |  |  |  | 8.1 | 7.3 | 7.9 | 8.6 | 7.5 | top, guide |  |
| 21 | Stormshroud Gloves (21278) | 7.0 |  |  | 0.2 | 7.2 | 8.6 | 5.1 | 7.4 | 6.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Shadowcraft Gloves (16712) | 7.2 |  |  | 0.6 | 7.8 | 7.4 | 7.6 | 8.4 | 7.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Feralheart Fists (226793) | 7.4 |  |  | 0.4 | 7.8 | 7.5 | 7.5 | 8.3 | 7.3 | set partner |  |
| 24 | Cadaverous Gloves (14640) | 7.2 |  |  | 0.9 | 8.2 | 8.1 | 7.9 | 8.3 | 7.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 26 | Grovekeeper Grips (273885) | 6.2 |  |  | 1.9 | 8.1 | 7.7 | 8.2 | 8.2 | 7.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Grovekeeper Handguards (280965) | 8.2 |  |  |  | 8.2 | 7.4 | 8.0 | 8.2 | 7.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Mirewoven Mitts (278413) | 6.3 |  |  |  | 6.3 | 8.1 | 4.1 | 6.6 | 5.8 | top |  |
| 37 | Grovekeeper Handguards (273893) | 7.3 |  |  |  | 7.3 | 6.6 | 7.1 | 7.3 | 6.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Dreadmist Wraps (16705) | 5.6 |  |  | 0.2 | 5.9 | 7.3 | 4.0 | 6.1 | 5.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Feralheart Hands (226777) | 5.3 |  |  | 0.4 | 5.7 | 5.3 | 5.8 | 5.8 | 5.2 | set partner |  |
| 62 | Feralheart Gauntlets (226784) | 5.2 |  |  | 0.4 | 5.5 | 5.2 | 5.6 | 5.6 | 5.1 | set partner |  |
| 88 | Wildheart Gloves (16717) | 3.7 |  |  | 0.6 | 4.3 | 4.2 | 4.4 | 4.4 | 3.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Gloves (16684) | 2.9 |  |  | 0.2 | 3.1 | 2.9 | 3.2 | 3.2 | 2.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 2.9 |  |  | 0.2 | 3.1 | 2.9 | 3.2 | 3.2 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 12.6 |  |  |  | 12.6 | 11.9 | 12.9 | 14.2 | 10.4 | top, current | yes |
| 2 | Lover's Guile (278965) | 11.9 |  |  |  | 11.9 | 13.5 | 9.3 | 12.9 | 11.3 | top |  |
| 3 | Wildkeeper's Cord (278204) | 8.8 |  |  |  | 8.8 | 11.0 | 6.0 | 9.1 | 8.0 | top |  |
| 4 | Feralheart Waistguard (226797) | 9.7 |  |  | 0.4 | 10.0 | 9.7 | 10.2 | 10.8 | 8.5 | top, guide |  |
| 5 | Moonsplitter Cord (278308) | 9.4 |  |  |  | 9.4 | 10.4 | 7.0 | 10.3 | 8.6 | top |  |
| 6 | Winterhide Cinch (278616) | 9.8 |  |  |  | 9.8 | 9.1 | 9.3 | 9.7 | 7.3 | top |  |
| 7 | Feralheart Girdle (226789) | 8.4 |  |  | 0.4 | 8.8 | 9.7 | 7.2 | 9.3 | 8.2 | top, guide |  |
| 8 | Shifter's Belt (272396) | 8.8 |  |  |  | 8.8 | 8.3 | 8.3 | 9.6 | 8.4 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 8.2 |  |  |  | 8.2 | 7.7 | 8.7 | 9.0 | 6.5 | top |  |
| 10 | Nagmara's Whipping Belt (11866) | 8.0 |  |  |  | 8.0 | 7.9 | 8.5 | 8.6 | 6.2 | top |  |
| 11 | Girdle of Beastial Fury (11686) | 8.1 |  |  |  | 8.1 | 8.2 | 8.1 | 8.5 | 6.6 | top |  |
| 12 | Dinosaur Hide Belt (287040) | 8.0 |  |  |  | 8.0 | 7.1 | 7.8 | 8.4 | 7.3 | top, guide |  |
| 13 | Cadaverous Belt (14636) | 7.1 |  |  | 0.9 | 8.1 | 7.7 | 7.7 | 8.4 | 7.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 14 | Might of the Timbermaw (19044) | 7.8 |  |  |  | 7.8 | 7.6 | 7.3 | 8.3 | 7.3 | top |  |
| 15 | Defiler's Leather Girdle (20190) | 7.6 |  |  | 0.5 | 8.2 | 7.8 | 7.6 | 8.2 | 7.1 | top |  |
| 16 | Vosh'gajin's Strand (13962) | 7.4 |  |  |  | 7.4 | 6.4 | 7.4 | 8.1 | 6.3 | top |  |
| 17 | Shadowcraft Belt (16713) | 6.8 |  |  | 0.6 | 7.4 | 7.0 | 7.2 | 7.9 | 7.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Serpentine Sash (13118) | 7.3 |  |  |  | 7.3 | 6.9 | 7.1 | 7.8 | 6.9 | top |  |
| 19 | Frostwolf Leather Belt (19089) | 7.4 |  |  |  | 7.4 | 7.0 | 7.1 | 7.8 | 6.9 | top |  |
| 20 | Frostbite Girdle (14502) | 7.2 |  |  |  | 7.2 | 6.6 | 7.0 | 7.7 | 6.8 | top |  |
| 21 | Webwoven Sash (278659) | 6.3 |  |  |  | 6.3 | 7.7 | 4.4 | 6.5 | 5.9 | top |  |
| 22 | Cloudrunner Girdle (13252) | 7.1 |  |  |  | 7.1 | 6.8 | 6.6 | 7.6 | 6.4 | top, guide |  |
| 23 | Belt of the Trickster (22325) | 6.7 |  |  |  | 6.7 | 6.1 | 6.5 | 7.5 | 6.5 | top |  |
| 24 | Adventurer's Belt of the Champion (10259, suffix 990374) | 6.9 |  |  |  | 6.9 | 6.7 | 7.1 | 7.2 | 5.9 | top |  |
| 25 | Supreme Sash of the Champion (15434, suffix 990374) | 6.9 |  |  |  | 6.9 | 6.6 | 7.1 | 7.2 | 5.8 | top |  |
| 26 | Hivethrasher's Girdle (275614) | 6.9 |  |  |  | 6.9 | 6.2 | 6.9 | 7.1 | 6.5 | top, guide |  |
| 36 | Defiler's Lizardhide Girdle (20171) | 6.2 |  |  | 0.4 | 6.5 | 5.8 | 6.3 | 6.5 | 5.6 | set partner |  |
| 38 | Feralheart Sash (226772) | 6.1 |  |  | 0.4 | 6.4 | 5.8 | 6.3 | 6.4 | 5.7 | set partner |  |
| 51 | Feralheart Cord (226780) | 5.2 |  |  | 0.4 | 5.6 | 5.2 | 5.7 | 5.7 | 5.1 | set partner |  |
| 55 | Wildheart Belt (16716) | 4.5 |  |  | 0.6 | 5.1 | 4.8 | 5.2 | 5.2 | 4.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Belt (16702) | 2.9 |  |  | 0.2 | 3.2 | 2.9 | 3.3 | 3.3 | 3.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Belt (16685) | 2.4 |  |  | 0.2 | 2.7 | 2.5 | 2.7 | 2.7 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Belt (16696) | 2.2 |  |  | 0.2 | 2.4 | 2.2 | 2.4 | 2.5 | 2.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 16.2 |  |  | 2.1 | 18.2 | 17.6 | 18.2 | 19.4 | 16.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 17.2 |  |  |  | 17.2 | 16.4 | 17.4 | 18.3 | 13.1 | top, guide |  |
| 3 | Leggings of the White Summit (278319) | 15.9 |  |  |  | 15.9 | 17.5 | 13.0 | 16.2 | 14.4 | top |  |
| 4 | Leggings of Forgotten Duty (278248) | 16.0 |  |  |  | 16.0 | 15.7 | 16.5 | 16.9 | 12.1 | top |  |
| 5 | Grovekeeper Leggings (273896) | 13.9 |  |  | 2.1 | 15.9 | 15.4 | 15.9 | 16.9 | 14.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Dusksong Dungarees (278294) | 15.9 |  |  |  | 15.9 | 13.9 | 15.3 | 16.5 | 12.7 | top |  |
| 7 | Nightsaber Leggings (279488) | 15.1 |  |  |  | 15.1 | 15.7 | 13.0 | 16.3 | 14.4 | top |  |
| 8 | Feralheart Legguards (226799) | 14.4 |  |  | 0.4 | 14.8 | 14.2 | 15.1 | 15.7 | 12.7 | top, guide |  |
| 9 | Outrider's Leather Pants (22740) | 14.1 |  |  |  | 14.1 | 12.5 | 13.6 | 15.0 | 13.1 | top |  |
| 10 | Grovekeeper Kilt (280995) | 13.5 |  |  | 0.4 | 13.9 | 13.3 | 13.4 | 14.5 | 13.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Outrider's Lizardhide Pants (22741) | 13.0 |  |  |  | 13.0 | 12.4 | 12.5 | 13.5 | 11.9 | top, guide |  |
| 12 | Warstrife Leggings (11821) | 11.9 |  |  |  | 11.9 | 10.8 | 12.0 | 13.0 | 10.6 | top, guide |  |
| 13 | Grovekeeper Kilt (273888) | 11.8 |  |  | 0.4 | 12.2 | 11.7 | 11.8 | 12.8 | 11.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Plaguehound Leggings (18736) | 11.5 |  |  |  | 11.5 | 12.5 | 9.3 | 12.8 | 10.9 | top |  |
| 15 | Dreadspun Legwraps (278934) | 10.8 |  |  |  | 10.8 | 12.4 | 7.7 | 10.9 | 9.6 | top |  |
| 16 | Devilsaur Leggings (15062) | 10.0 |  |  | 2.1 | 12.0 | 11.7 | 11.5 | 12.0 | 10.9 | top |  |
| 17 | Blademaster Leggings (12963) | 11.0 |  |  |  | 11.0 | 11.4 | 8.4 | 12.0 | 10.7 | top |  |
| 18 | Grovekeeper Trousers (281001) | 10.0 |  |  | 1.9 | 11.8 | 11.1 | 12.0 | 12.0 | 11.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Leggings of Freedom and Sorrow (270115) | 10.8 |  |  |  | 10.8 | 10.1 | 11.2 | 11.9 | 9.1 | top |  |
| 20 | Warbear Woolies (15065) | 11.0 |  |  |  | 11.0 | 10.8 | 10.4 | 11.7 | 10.3 | top, guide |  |
| 21 | Cadaverous Leggings (14638) | 10.3 |  |  | 0.9 | 11.3 | 10.9 | 10.9 | 11.6 | 10.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Wildweave Pants (278389) | 9.2 |  |  |  | 9.2 | 11.6 | 6.2 | 9.6 | 8.5 | top |  |
| 23 | Unbridled Leggings (18298) | 10.7 |  |  |  | 10.7 | 10.4 | 11.1 | 11.3 | 8.6 | top |  |
| 24 | Feralheart Trousers (226791) | 10.4 |  |  | 0.4 | 10.8 | 10.3 | 10.5 | 11.2 | 10.0 | top |  |
| 25 | Shadowcraft Pants (16709) | 9.6 |  |  | 0.6 | 10.2 | 9.3 | 10.0 | 11.1 | 9.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 10.2 |  |  |  | 10.2 | 9.9 | 10.5 | 10.7 | 8.6 | top |  |
| 28 | Grovekeeper Trousers (273884) | 8.6 |  |  | 1.9 | 10.5 | 9.9 | 10.6 | 10.6 | 9.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Defias Enforcer's Legguards (276746) | 8.9 |  |  |  | 8.9 | 10.2 | 6.8 | 9.8 | 8.3 | unvalued: set not in the sim |  |
| 37 | Grovekeeper Legguards (280971) | 10.0 |  |  |  | 10.0 | 9.2 | 10.1 | 10.1 | 9.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Wildheart Kilt (16719) | 8.3 |  |  | 0.6 | 8.9 | 8.6 | 8.8 | 9.1 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Grovekeeper Legguards (273892) | 8.6 |  |  |  | 8.6 | 8.0 | 8.7 | 8.7 | 7.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 61 | Stormshroud Pants (15057) | 7.8 |  |  | 0.2 | 7.9 | 6.6 | 7.3 | 8.2 | 7.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 62 | Feralheart Pants (226787) | 7.7 |  |  | 0.4 | 8.0 | 7.5 | 8.2 | 8.2 | 7.4 | set partner |  |
| 66 | Feralheart Kilt (226779) | 7.4 |  |  | 0.4 | 7.8 | 7.3 | 7.9 | 7.9 | 7.1 | set partner |  |
| 70 | Magister's Leggings (16687) | 6.1 |  |  | 0.2 | 6.4 | 7.6 | 4.7 | 6.6 | 5.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | The Postmaster's Trousers (13389) | 4.3 |  |  | 0.8 | 5.1 | 4.7 | 5.1 | 5.1 | 4.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 117 | Dreadmist Leggings (16699) | 4.7 |  |  | 0.2 | 4.9 | 4.5 | 5.0 | 5.0 | 4.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 4.3 |  |  | 0.2 | 4.5 | 4.1 | 4.6 | 4.6 | 4.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 13.3 |  |  | 2.1 | 15.4 | 16.6 | 14.1 | 16.1 | 13.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 14.6 |  |  |  | 14.6 | 16.3 | 12.6 | 15.3 | 12.4 | top |  |
| 3 | Grovekeeper Treads (273899) | 11.7 |  |  | 2.1 | 13.8 | 14.8 | 12.6 | 14.3 | 11.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 11.4 |  |  |  | 11.4 | 14.3 | 7.9 | 11.9 | 10.5 | top |  |
| 5 | Grovekeeper Stompers (281002) | 9.5 |  |  | 1.9 | 11.4 | 12.6 | 9.5 | 11.6 | 10.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Drudge Boots (21532) | 11.5 |  |  |  | 11.5 | 10.9 | 11.1 | 12.1 | 10.7 | top |  |
| 7 | Grovekeeper Sandals (280996) | 10.7 |  |  | 0.4 | 11.1 | 10.5 | 10.6 | 11.8 | 10.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Stillwater Striders (278930) | 10.7 |  |  |  | 10.7 | 9.5 | 10.3 | 11.5 | 10.0 | top |  |
| 9 | Grovekeeper Stompers (273887) | 8.4 |  |  | 1.9 | 10.3 | 11.4 | 8.6 | 10.5 | 9.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Feralheart Treads (226803) | 10.5 |  |  | 0.4 | 10.9 | 10.3 | 10.9 | 11.4 | 9.8 | top, guide |  |
| 11 | Foreststalker Treads (278480) | 10.6 |  |  |  | 10.6 | 9.5 | 10.2 | 11.3 | 9.9 | top |  |
| 12 | Grovewalker Treads (278211) | 9.7 |  |  |  | 9.7 | 11.2 | 7.5 | 10.6 | 9.1 | top |  |
| 13 | Boots of Hidden Tracks (278503) | 9.9 |  |  |  | 9.9 | 9.0 | 9.6 | 11.0 | 9.5 | top |  |
| 14 | Grovekeeper Sandals (273891) | 9.3 |  |  | 0.4 | 9.7 | 9.2 | 9.3 | 10.4 | 9.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Boots of Ferocity (22472) | 9.4 |  |  |  | 9.4 | 9.1 | 9.5 | 10.1 | 8.0 | top, guide |  |
| 16 | Defiler's Leather Boots (20186) | 8.9 |  |  | 0.5 | 9.4 | 8.8 | 9.2 | 9.9 | 8.7 | top |  |
| 17 | Ash Covered Boots (18716) | 8.6 |  |  |  | 8.6 | 7.4 | 8.5 | 9.6 | 8.2 | top, guide |  |
| 18 | Cadaverous Walkers (14641) | 8.3 |  |  | 0.9 | 9.2 | 8.8 | 9.1 | 9.3 | 8.5 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Shadowcraft Boots (16711) | 7.9 |  |  | 0.6 | 8.5 | 8.4 | 7.8 | 9.3 | 8.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Feralheart Walkers (226794) | 8.4 |  |  | 0.4 | 8.8 | 8.4 | 8.5 | 9.2 | 8.2 | top |  |
| 21 | Defiler's Lizardhide Boots (20167) | 8.5 |  |  | 0.4 | 8.9 | 8.3 | 8.7 | 9.2 | 8.2 | top |  |
| 22 | Potent Treads (279906) | 8.7 |  |  |  | 8.7 | 8.5 | 9.1 | 9.2 | 7.1 | top |  |
| 23 | Dawn Treaders (19052) | 8.6 |  |  |  | 8.6 | 8.1 | 8.4 | 9.2 | 8.2 | top |  |
| 25 | Coal Miner Boots (18043) | 8.3 |  |  |  | 8.3 | 8.1 | 8.6 | 8.7 | 7.0 | top |  |
| 45 | Grovekeeper Boots (280967) | 7.4 |  |  |  | 7.4 | 6.9 | 7.5 | 7.5 | 6.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Defias Enforcer's Prowlers (287021) | 7.1 |  |  |  | 7.1 | 6.9 | 7.0 | 7.2 | 6.5 | unvalued: set not in the sim |  |
| 60 | Grovekeeper Boots (273895) | 6.5 |  |  |  | 6.5 | 6.1 | 6.6 | 6.6 | 6.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 64 | Feralheart Galoshes (226774) | 6.0 |  |  | 0.4 | 6.3 | 5.9 | 6.5 | 6.5 | 5.8 | set partner |  |
| 65 | Feralheart Sandals (226781) | 6.0 |  |  | 0.4 | 6.3 | 5.9 | 6.5 | 6.4 | 5.8 | set partner |  |
| 69 | Wildheart Boots (16715) | 5.4 |  |  | 0.6 | 6.0 | 5.6 | 6.1 | 6.1 | 5.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | The Postmaster's Treads (13391) | 4.0 |  |  | 0.8 | 4.8 | 4.4 | 4.8 | 4.8 | 4.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 92 | Dreadmist Sandals (16704) | 4.3 |  |  | 0.2 | 4.6 | 4.1 | 4.6 | 4.6 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Sandals (16691) | 3.3 |  |  | 0.2 | 3.5 | 3.2 | 3.6 | 3.5 | 3.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 3.0 |  |  | 0.2 | 3.2 | 3.0 | 3.3 | 3.3 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 2.9 |  |  |  | 2.9 | 2.7 | 3.0 | 3.0 | 2.7 | unvalued: set not in the sim |  |

## finger (39 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 6.2 |  |  |  | 6.2 | 9.1 | 2.6 | 6.9 | 5.8 | top |  |
| 2 | Gloomrunner's Ring (278426) | 6.1 |  |  |  | 6.1 | 8.3 | 3.0 | 6.7 | 5.9 | top, current |  |
| 3 | Warden's Signet of Ferocity (275981) | 5.6 |  |  |  | 5.6 | 7.4 | 3.4 | 5.8 | 5.3 | top |  |
| 4 | Watcher's Signet of Ferocity (275976) | 5.1 |  |  |  | 5.1 | 6.9 | 3.0 | 5.3 | 4.8 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 6.4 |  |  |  | 6.4 | 5.9 | 6.8 | 6.8 | 3.4 | top, guide |  |
| 6 | Don Julio's Band (19325) | 5.1 |  |  |  | 5.1 | 6.5 | 2.8 | 5.2 | 4.5 | top, guide |  |
| 7 | Watcher's Signet of Vigilance (275980) | 6.0 |  |  |  | 6.0 | 5.5 | 6.4 | 6.4 | 3.0 | top |  |
| 8 | Nordrassil's Ward (279518) | 6.0 |  |  |  | 6.0 | 5.7 | 6.2 | 6.4 | 4.4 | top, current |  |
| 9 | Ring of Last Light (278311) | 5.2 |  |  |  | 5.2 | 6.3 | 3.2 | 5.3 | 4.6 | top |  |
| 10 | Tracker's Signet of Ferocity (275972) | 4.6 |  |  |  | 4.6 | 6.3 | 2.5 | 4.8 | 4.3 | top |  |
| 11 | Initiate's Signet of Ferocity (275968) | 4.3 |  |  |  | 4.3 | 6.0 | 2.2 | 4.5 | 4.0 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 3.7 |  |  |  | 3.7 | 5.9 | 1.3 | 4.0 | 3.5 | top |  |
| 13 | Cutthroat's Signet (272408) | 4.5 |  |  |  | 4.5 | 5.9 | 2.4 | 5.1 | 4.4 | top, guide |  |
| 14 | Ring of Root and Star (278506) | 5.7 |  |  |  | 5.7 | 5.3 | 5.7 | 5.9 | 3.0 | top |  |
| 15 | Tracker's Signet of Vigilance (275975) | 5.5 |  |  |  | 5.5 | 5.0 | 5.8 | 5.8 | 2.6 | top |  |
| 16 | The Uncertain Circle (278945) | 5.2 |  |  |  | 5.2 | 4.4 | 4.9 | 5.8 | 3.7 | top |  |
| 17 | Blackstone Ring (17713) | 3.7 |  |  |  | 3.7 | 5.6 | 1.7 | 3.9 | 3.5 | top |  |
| 18 | Signet of Darkhallow (278981) | 3.6 |  |  |  | 3.6 | 5.6 | 1.4 | 3.9 | 3.4 | top |  |
| 19 | Venomvessel Ring (280015) | 3.7 |  |  |  | 3.7 | 5.5 | 1.6 | 3.9 | 3.5 | top |  |
| 20 | Band of the Better Half (284716) | 5.3 |  |  |  | 5.3 | 5.1 | 4.9 | 5.2 | 2.9 | top |  |
| 21 | Initiate's Signet of Vigilance (275971) | 4.7 |  |  |  | 4.7 | 4.3 | 5.0 | 5.0 | 2.0 | top |  |
| 22 | Ring of Awareness (272409) | 4.4 |  |  |  | 4.4 | 4.4 | 4.7 | 4.8 | 2.9 | top, guide |  |
| 23 | Tarnished Elven Ring (18500) | 3.1 |  |  |  | 3.1 | 4.7 | 1.0 | 3.6 | 3.0 | top |  |
| 24 | Basaltus' Seal (278269) | 4.4 |  |  |  | 4.4 | 4.3 | 4.6 | 4.7 | 3.3 | top |  |
| 26 | Band of the Steadfast Hero (22331) | 4.0 |  |  |  | 4.0 | 4.0 | 4.3 | 4.4 | 2.9 | top, guide |  |
| 27 | Myrmidon's Signet (2246) | 4.0 |  |  |  | 4.0 | 3.7 | 3.7 | 4.2 | 3.9 | top |  |
| 28 | Naglering (11669) | 3.2 | 0.5 |  |  | 3.6 | 3.4 | 3.9 | 3.9 | 2.7 | top, guide |  |
| 29 | Ezra's Seal of Authenticity (276396) | 3.5 |  |  |  | 3.5 | 3.2 | 3.5 | 3.9 | 3.2 | top |  |
| 32 | Drakeclaw Band of the Monkey (10795, suffix 610) | 3.2 |  |  |  | 3.2 | 2.9 | 3.3 | 3.7 | 2.6 | top |  |
| 33 | Ring of Binding (18813) | 3.5 |  |  |  | 3.5 | 3.2 | 3.6 | 3.6 | 1.4 | top |  |
| 34 | Purified Loop (278927) | 3.3 |  |  |  | 3.3 | 3.0 | 3.6 | 3.6 | 2.3 | top |  |
| 35 | Legionnaire's Band (19510) | 3.3 |  |  |  | 3.3 | 3.1 | 2.9 | 3.6 | 3.2 | top |  |
| 36 | Ring of Demonic Potency (18315) | 3.1 |  |  |  | 3.1 | 3.0 | 3.5 | 3.5 | 2.0 | top, guide |  |
| 37 | Band of Flesh (13373) | 3.4 |  |  |  | 3.4 | 3.1 | 3.2 | 3.5 | 3.2 | top, guide |  |
| 39 | Ouroboros Ring (260216) | 3.4 |  |  |  | 3.4 | 3.1 | 3.2 | 3.4 | 3.0 | guide |  |
| 46 | Thrall's Resolve (12544) | 3.0 |  |  |  | 3.0 | 2.7 | 2.7 | 3.0 | 2.5 | guide |  |
| 65 | Ring of Protection (15855) | 2.7 |  |  |  | 2.7 | 2.2 | 2.5 | 2.7 | 2.2 | guide |  |
| 104 | The Postmaster's Seal (13392) | 0.8 |  |  | 0.8 | 1.6 | 1.4 | 1.6 | 1.6 | 1.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Infernal Lasso (219345) | 0.0 | 9.5 |  |  | 9.5 | 9.5 | 9.5 | 9.5 | 9.5 | top, current |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | top, current |  |
| 3 | Cannonball Runner (13382) | 1.0 | 3.0 |  |  | 4.0 | 4.9 | 3.0 | 4.1 | 3.9 | top, guide |  |
| 4 | Prism of Duality (278304) | 2.5 |  |  |  | 2.5 | 4.6 | 0.2 | 2.7 | 2.3 | top |  |
| 5 | Seed of Eternity (278208) | 3.8 |  |  |  | 3.8 | 3.7 | 4.4 | 4.4 | 2.3 | top |  |
| 6 | The Lion Horn of Stormwind (14557) | 2.0 | 1.9 |  |  | 3.9 | 4.0 | 4.4 | 4.3 | 2.7 | top, guide |  |
| 7 | Left Tusk of Umbrinoth (278990) | 2.3 |  |  |  | 2.3 | 4.2 | 0.2 | 2.5 | 2.1 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 3.3 |  |  |  | 3.3 | 3.4 | 4.0 | 4.0 | 1.3 | top, guide |  |
| 9 | Smolderweb's Eye (13213) | 2.2 |  |  |  | 2.2 | 4.0 | 0.2 | 2.3 | 2.0 | top |  |
| 10 | The Hanging Thread (278939) | 3.5 |  |  |  | 3.5 | 3.2 | 3.2 | 3.3 | 3.0 | top |  |
| 11 | Rune of the Guard Captain (19120) | 2.1 |  |  |  | 2.1 | 3.4 | 0.6 | 2.2 | 1.9 | top |  |
| 12 | Adaptive Combat Assistant (272437) | 2.0 | 1.4 |  |  | 3.4 | 3.2 | 3.3 | 3.3 | 1.4 | top, guide |  |
| 13 | Darkmoon Card: Heroism (19287) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top, current |  |
| 14 | Onyxia Blood Talisman (18406) | 2.0 |  |  |  | 2.0 | 2.2 | 2.5 | 2.5 | 0.8 | top |  |
| 15 | Frostwolf Insignia Rank 6 (17909) | 1.3 |  |  |  | 1.3 | 0.2 | 1.0 | 2.1 | 2.2 | top, guide: unmodelled use |  |
| 16 | Right Tusk of Umbrinoth (280573) | 2.0 |  |  |  | 2.0 | 1.8 | 1.9 | 2.0 | 0.1 | top |  |
| 17 | Demon's Blood (10779) | 1.8 |  |  |  | 1.8 | 1.5 | 2.0 | 1.8 | 0.9 | top |  |
| 18 | Vigilance Charm (18370) | 0.9 | 0.9 |  |  | 1.8 | 2.0 | 1.6 | 1.8 | 1.7 | top, guide |  |
| 19 | Heart of Wyrmthalak (22321) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | top, guide |  |
| 20 | Darkmoon Card: Maelstrom (19289) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | top, guide |  |
| 21 | Fingerbreaker Stamp (276743) | 1.5 |  |  |  | 1.5 | 1.6 | 1.8 | 1.8 | 0.6 | top |  |
| 22 | Shen'dralar Relic (277559) | 1.8 |  |  |  | 1.8 | 1.5 | 1.7 | 1.7 | 1.6 | top |  |
| 23 | Behemoth Bones (280065) | 1.5 |  |  |  | 1.5 | 1.8 | 1.2 | 1.5 | 1.4 | top |  |
| 24 | Relentless Raider's Seal (272060) | 1.7 |  |  |  | 1.7 | 1.4 | 1.6 | 1.6 | 1.6 | top |  |
| 25 | Defiler's Talisman (20072) | 1.6 |  |  |  | 1.6 | 1.4 | 1.6 | 1.6 | 1.6 | top, guide: unmodelled use |  |
| 28 | Force of Will (11810) | 1.0 | 0.2 |  |  | 1.2 | 1.2 | 1.4 | 1.4 | 0.6 | top, guide |  |
| 29 | Defiler's Talisman (21115) | 1.3 |  |  |  | 1.3 | 1.1 | 1.4 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 36 | Mark of Tyranny (13966) | 0.7 |  |  |  | 0.7 | 0.1 | 0.5 | 1.1 | 1.1 | guide |  |
| 37 | Frostwolf Insignia Rank 3 (17906) | 0.7 |  |  |  | 0.7 | 0.1 | 0.5 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 4 (17907) | 0.7 |  |  |  | 0.7 | 0.1 | 0.5 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 39 | Frostwolf Insignia Rank 5 (17908) | 0.7 |  |  |  | 0.7 | 0.1 | 0.5 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 40 | Arena Grand Master (19024) | 0.7 |  |  |  | 0.7 | 0.1 | 0.5 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 41 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 0.7 | 1.1 | 0.8 | 0.7 | unvalued: unmodelled use |  |
| 45 | Hand of Justice (11815) | 0.5 | 0.4 |  |  | 1.0 | 1.1 | 0.9 | 1.0 | 0.9 | guide |  |
| 47 | Mark of the Chosen (17774) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | guide |  |
| 50 | Smoking Heart of the Mountain (11811) | 0.6 |  |  |  | 0.6 | 0.4 | 0.5 | 0.4 | 0.4 | guide |  |
| 52 | Bolt's Charged Eyeball (280032) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | 0.5 | 0.5 | guide |  |
| 61 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.3 | 0.2 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 63 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 75 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 76 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 108 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (66 of 922 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 2.0 | 23.8 |  |  | 25.8 | 26.0 | 25.5 | 26.0 | 25.7 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 10.2 |  |  |  | 10.2 | 9.5 | 10.4 | 10.9 | 8.1 | top, top two-hand, current | yes |
| 3 | Drazhuul, Harvester of Empires (278678) | 7.8 |  |  |  | 7.8 | 10.8 | 4.3 | 8.1 | 7.3 | top, top two-hand |  |
| 4 | Ancient Verdict (278991) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | 8.3 | 6.6 | top, top two-hand |  |
| 5 | Beastslayer's Trident (279910) | 5.8 |  |  |  | 5.8 | 8.2 | 2.4 | 6.9 | 5.7 | top, top two-hand |  |
| 6 | Legionite Glaive (250619) | 6.0 |  |  |  | 6.0 | 7.9 | 3.4 | 6.6 | 5.7 | top, top two-hand |  |
| 7 | Tuskblade Halberd (280059) | 7.5 |  |  |  | 7.5 | 6.4 | 7.1 | 7.8 | 3.9 | top, top two-hand, guide |  |
| 8 | Unyielding Maul (18531) | 7.2 |  |  |  | 7.2 | 6.5 | 7.5 | 7.7 | 4.7 | top, top two-hand, guide |  |
| 9 | Enchanted Battlehammer (12776) | 4.1 |  |  |  | 4.1 | 7.7 | 0.3 | 4.5 | 3.8 | top, top two-hand |  |
| 10 | Worldspine Maul (278427) | 7.5 |  |  |  | 7.5 | 6.9 | 6.9 | 7.4 | 6.9 | top, top two-hand |  |
| 11 | Sorlandris, Branch of a Thousand Shapes (278477) | 6.6 |  |  |  | 6.6 | 6.0 | 5.9 | 7.4 | 6.5 | top, top two-hand |  |
| 12 | Impervious Giant (11921) | 6.4 |  |  |  | 6.4 | 7.3 | 4.1 | 6.4 | 5.6 | top, top two-hand, guide |  |
| 13 | Secare'alas, Edge of Shattering Skies (278461) | 3.7 | 0.7 |  |  | 4.5 | 6.6 | 2.0 | 4.7 | 4.2 | top one-hand, top |  |
| 14 | Pylon Poker (287046) | 4.4 |  |  |  | 4.4 | 6.6 | 2.0 | 4.6 | 4.0 | top, top two-hand |  |
| 15 | Ice Barbed Spear (19106) | 5.9 |  |  |  | 5.9 | 5.4 | 5.4 | 6.6 | 5.9 | top, top two-hand |  |
| 16 | Lord Valthalak's Staff of Command (22335) | 4.9 |  |  |  | 4.9 | 6.2 | 3.0 | 5.1 | 4.7 | top |  |
| 17 | The Unstoppable Force (19323) | 6.2 |  |  |  | 6.2 | 5.5 | 5.4 | 6.0 | 5.3 | top, top two-hand, guide: unmodelled chance on hit |  |
| 18 | Strataspike (278614) | 5.4 |  |  |  | 5.4 | 4.4 | 4.8 | 6.1 | 5.2 | top |  |
| 19 | Abysswalker Greathammer (280206) | 5.9 | 0.1 |  |  | 6.0 | 6.0 | 5.6 | 6.0 | 5.7 | top, top two-hand |  |
| 20 | Soulrip Staff (278229) | 6.0 |  |  |  | 6.0 | 4.8 | 5.5 | 5.8 | 5.2 | top, top two-hand |  |
| 21 | Headspike (10799) | 5.6 |  |  |  | 5.6 | 5.5 | 5.7 | 6.0 | 4.4 | top, top two-hand |  |
| 22 | Greenhammer (279261) | 4.4 |  |  |  | 4.4 | 5.9 | 2.4 | 4.9 | 4.3 | top one-hand, top, guide |  |
| 23 | Ironbark Staff (20220) | 5.8 |  |  |  | 5.8 | 4.6 | 5.2 | 5.6 | 4.8 | top |  |
| 24 | Thorium Poleaxe (250615) | 5.0 |  |  |  | 5.0 | 4.6 | 4.4 | 5.8 | 5.0 | top |  |
| 25 | Staff of Sorrow (280082) | 3.1 |  |  |  | 3.1 | 5.7 | 0.2 | 3.4 | 2.8 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 5.6 |  |  |  | 5.6 | 5.4 | 5.0 | 5.5 | 5.1 | top |  |
| 27 | Nature's Cull (281588) | 5.6 |  |  |  | 5.6 | 5.1 | 5.4 | 5.6 | 5.2 | top |  |
| 28 | Fierce Mauler of the Champion (15266, suffix 990575) | 5.2 |  |  |  | 5.2 | 5.0 | 5.4 | 5.5 | 4.2 | top |  |
| 29 | Brutehammer of the Champion (15267, suffix 990575) | 5.2 |  |  |  | 5.2 | 5.0 | 5.4 | 5.5 | 4.2 | top |  |
| 30 | Bear Poking Stick (274419) | 4.7 |  |  |  | 4.7 | 4.3 | 4.2 | 5.4 | 4.7 | top |  |
| 31 | Dream's Divide (279513) | 3.5 |  |  |  | 3.5 | 5.1 | 1.6 | 3.7 | 3.3 | top one-hand |  |
| 32 | Mastersmith's Hammer (18048) | 3.4 |  |  |  | 3.4 | 5.0 | 1.5 | 3.6 | 3.2 | top one-hand |  |
| 33 | Bandalar's Grasp (278209) | 3.1 |  |  |  | 3.1 | 4.9 | 1.0 | 3.3 | 2.9 | top one-hand |  |
| 36 | Painbringer of the Champion (15265, suffix 990546) | 4.6 |  |  |  | 4.6 | 4.5 | 4.7 | 4.9 | 3.7 | top |  |
| 38 | Backbreaker of the Champion (15264, suffix 990516) | 4.5 |  |  |  | 4.5 | 4.3 | 4.6 | 4.7 | 3.6 | top |  |
| 39 | Stormwraith's Talon (278220) | 4.6 |  |  |  | 4.6 | 3.9 | 4.4 | 4.7 | 2.5 | top one-hand |  |
| 47 | Shadowblade (2163) | 2.5 | 0.0 |  |  | 2.5 | 4.3 | 0.6 | 2.9 | 2.4 | top one-hand |  |
| 60 | Flame Wrath (11809) | 3.2 | 0.5 |  |  | 3.8 | 3.6 | 3.6 | 3.8 | 3.6 | guide |  |
| 63 | Swiftstrike Cudgel (11964) | 2.1 |  |  |  | 2.1 | 3.5 | 0.5 | 2.4 | 2.0 | top one-hand |  |
| 66 | Might of Hakkar (10838) | 2.5 |  |  |  | 2.5 | 3.2 | 1.6 | 2.6 | 2.4 | top one-hand |  |
| 71 | Fist of Revelation (280077) | 2.0 |  |  |  | 2.0 | 3.0 | 0.9 | 2.1 | 1.9 | top one-hand |  |
| 79 | Spire of the Stoneshaper (12532) | 2.7 |  |  |  | 2.7 | 2.3 | 2.7 | 2.7 | 2.6 | unvalued: unmodelled use |  |
| 81 | Timeworn Mace (18376) | 2.6 |  |  |  | 2.6 | 2.4 | 2.5 | 2.6 | 2.4 | top one-hand |  |
| 82 | Scarlet Kris (5267) | 2.3 |  |  |  | 2.3 | 1.9 | 2.2 | 2.6 | 2.3 | top one-hand |  |
| 83 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 2.4 |  |  |  | 2.4 | 2.4 | 2.5 | 2.6 | 1.9 | top one-hand |  |
| 88 | Mindfang (20214) | 2.5 |  |  |  | 2.5 | 2.0 | 2.2 | 2.4 | 2.0 | top one-hand |  |
| 93 | Hammer of the Vesper (18683) | 2.4 |  |  |  | 2.4 | 2.3 | 2.2 | 2.4 | 2.3 | top one-hand |  |
| 97 | Willey's Back Scratcher (22404) | 2.3 |  |  |  | 2.3 | 2.2 | 2.2 | 2.3 | 2.2 | top one-hand |  |
| 99 | Mass of McGowan (13006) | 2.3 |  |  |  | 2.3 | 2.2 | 2.1 | 2.3 | 2.2 | top one-hand |  |
| 103 | Darkspear Skirmisher's Bludgeon (272091) | 2.2 |  |  |  | 2.2 | 2.0 | 2.2 | 2.2 | 2.2 | top one-hand |  |
| 110 | Enchanted Azsharite Felbane Staff (10698) | 1.8 |  |  |  | 1.8 | 2.1 | 1.4 | 1.8 | 1.6 | unvalued: unmodelled use |  |
| 134 | Hammer of the Titans (12796) | 1.4 |  |  |  | 1.4 | 1.7 | 1.1 | 1.4 | 1.3 | unvalued: unmodelled chance on hit |  |
| 147 | Fist of Stone (17733) | 1.5 |  |  |  | 1.5 | 1.2 | 1.5 | 1.5 | 1.4 | unvalued: unmodelled chance on hit |  |
| 180 | Enchanted Azsharite Felbane Dagger (10697) | 0.8 |  |  |  | 0.8 | 0.9 | 0.6 | 0.8 | 0.7 | unvalued: unmodelled use |  |
| 204 | Fist of the Damned (10804) | 0.5 |  |  |  | 0.5 | 0.5 | 0.6 | 0.6 | 0.2 | unvalued: unmodelled chance on hit |  |
| 214 | Eskhandar's Right Claw (18203) | 0.0 | 0.1 |  | 0.3 | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | set partner |  |
| 215 | Fist of Stone (17943) | 0.4 |  |  |  | 0.4 | 0.3 | 0.4 | 0.4 | 0.3 | unvalued: unmodelled chance on hit |  |
| 228 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 239 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 240 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 247 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 250 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (43 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 2.6 |  |  |  | 2.6 | 4.2 | 0.7 | 2.7 | 2.3 | top |  |
| 2 | Cloud Stone (17737) | 1.7 |  |  |  | 1.7 | 3.1 | 0.1 | 1.9 | 1.6 | top |  |
| 3 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 2.5 |  |  |  | 2.5 | 2.5 | 2.3 | 2.5 | 2.4 | top |  |
| 3 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 2.5 |  |  |  | 2.5 | 2.1 | 2.4 | 2.9 | 2.6 | top |  |
| 4 | Master's Rod of the Bear (15942, suffix 1209) | 2.5 |  |  |  | 2.5 | 2.5 | 2.3 | 2.5 | 2.4 | top |  |
| 4 | Master's Rod of the Monkey (15942, suffix 614) | 2.5 |  |  |  | 2.5 | 2.1 | 2.4 | 2.9 | 2.6 | top |  |
| 5 | Eternal Rod of the Bear (15989, suffix 1209) | 2.5 |  |  |  | 2.5 | 2.5 | 2.3 | 2.5 | 2.4 | top |  |
| 5 | Eternal Rod of the Monkey (15989, suffix 614) | 2.5 |  |  |  | 2.5 | 2.1 | 2.4 | 2.9 | 2.6 | top |  |
| 6 | Tome of Knowledge (13385) | 2.6 |  |  |  | 2.6 | 2.4 | 2.4 | 2.9 | 2.6 | top |  |
| 7 | Scepter of Interminable Focus (22329) | 2.1 |  |  |  | 2.1 | 2.7 | 0.9 | 2.1 | 1.7 | top |  |
| 8 | Elegant Scepter of the Bear (15940, suffix 1206) | 2.3 |  |  |  | 2.3 | 2.2 | 2.1 | 2.3 | 2.2 | top |  |
| 8 | Elegant Scepter of the Monkey (15940, suffix 611) | 2.3 |  |  |  | 2.3 | 1.9 | 2.2 | 2.6 | 2.3 | top |  |
| 9 | Bonecaster's Star of the Bear (15986, suffix 1206) | 2.3 |  |  |  | 2.3 | 2.2 | 2.1 | 2.3 | 2.2 | top |  |
| 9 | Bonecaster's Star of the Monkey (15986, suffix 611) | 2.3 |  |  |  | 2.3 | 1.9 | 2.2 | 2.6 | 2.3 | top |  |
| 10 | Astral Orb of the Bear (15987, suffix 1206) | 2.3 |  |  |  | 2.3 | 2.2 | 2.1 | 2.3 | 2.2 | top |  |
| 10 | Astral Orb of the Monkey (15987, suffix 611) | 2.3 |  |  |  | 2.3 | 1.9 | 2.2 | 2.6 | 2.3 | top |  |
| 11 | Resplendent Orb of the Bear (15988, suffix 1206) | 2.3 |  |  |  | 2.3 | 2.2 | 2.1 | 2.3 | 2.2 | top |  |
| 11 | Resplendent Orb of the Monkey (15988, suffix 611) | 2.3 |  |  |  | 2.3 | 1.9 | 2.2 | 2.6 | 2.3 | top |  |
| 12 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.1 | 2.0 | top |  |
| 12 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 2.4 | 2.1 | top |  |
| 13 | Duskwoven Branch of the Bear (15936, suffix 1203) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.1 | 2.0 | top |  |
| 13 | Duskwoven Branch of the Monkey (15936, suffix 608) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 2.4 | 2.1 | top |  |
| 14 | Mystical Orb of the Bear (15938, suffix 1203) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.1 | 2.0 | top |  |
| 14 | Mystical Orb of the Monkey (15938, suffix 608) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 2.4 | 2.1 | top |  |
| 15 | Councillor's Scepter of the Bear (15939, suffix 1203) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.1 | 2.0 | top |  |
| 15 | Councillor's Scepter of the Monkey (15939, suffix 608) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 2.4 | 2.1 | top |  |
| 16 | Opulent Scepter of the Bear (15984, suffix 1203) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.1 | 2.0 | top |  |
| 16 | Opulent Scepter of the Monkey (15984, suffix 608) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 2.4 | 2.1 | top |  |
| 17 | Arachnidian Branch of the Bear (15985, suffix 1203) | 2.1 |  |  |  | 2.1 | 2.0 | 1.9 | 2.1 | 2.0 | top |  |
| 17 | Arachnidian Branch of the Monkey (15985, suffix 608) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 2.4 | 2.1 | top |  |
| 18 | Tome of the Darkspear Prophecy (272087) | 2.3 |  |  |  | 2.3 | 1.9 | 2.3 | 2.3 | 2.2 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 1.8 |  |  |  | 1.8 | 1.5 | 1.7 | 2.1 | 1.9 | top |  |
| 20 | Bloodwoven Rod of the Bear (15982, suffix 1200) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.8 | 1.7 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 1.8 |  |  |  | 1.8 | 1.5 | 1.7 | 2.1 | 1.9 | top |  |
| 21 | Gaea's Scepter of the Bear (15983, suffix 1200) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.8 | 1.7 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 1.8 |  |  |  | 1.8 | 1.5 | 1.7 | 2.1 | 1.9 | top |  |
| 22 | Despair's End (278405) | 2.0 |  |  |  | 2.0 | 1.7 | 2.0 | 2.0 | 2.0 | top |  |
| 23 | Brightly Glowing Stone (18523) | 1.9 |  |  |  | 1.9 | 1.6 | 1.9 | 1.9 | 1.8 | top |  |
| 24 | Tome of the Darkspear Prophecy (272088) | 1.9 |  |  |  | 1.9 | 1.6 | 1.9 | 1.9 | 1.8 | top |  |
| 25 | Faintly Glowing Orb (279912) | 1.7 |  |  |  | 1.7 | 1.5 | 1.8 | 1.7 | 1.7 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 1.3 |  |  |  | 1.3 | 1.1 | 1.4 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -1.4 |  |  |  | -1.4 | -1.2 | -1.2 | -1.9 | -1.5 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | top, current |  |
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

