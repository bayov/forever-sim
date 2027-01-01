# Shortlist: druid_bear_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `cc2af7cfa92d9e76b35c`, in 3m33s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 411.0 (below 440 Defense).

Final set: hit 7.4% (below 8% hit), Defense 421.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 2.9464, Expertise 2.0627, Hit 1.7063, Crit 1.6992, MeleeHaste 0.8412, Defense 0.7230
- below 8% hit: Hit 6.8285, Expertise 4.6350, Dodge 3.6796, Crit 2.5632, MeleeHaste 1.8488, Defense 0.6857
- above 8% hit: Dodge 4.5664, Crit 2.0749, Expertise 1.3154, MeleeHaste 1.0928, Defense 0.8281, Agility 0.3313
- below 440 Defense: Expertise 3.2188, Hit 1.9602, Dodge 1.8036, Crit 1.2670, Defense 0.8179, Stamina 0.2913
- above 440 Defense: Hit 3.1679, Crit 1.9882, Dodge 1.5479, MeleeHaste 1.4784, Defense 0.4765, Stamina 0.3235

## head (38 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 39.5 |  |  | 5.5 | 45.0 | 49.1 | 47.5 | 43.0 | 39.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Roostkeeper's Visage (278273) | 40.9 |  |  |  | 40.9 | 47.3 | 40.9 | 41.1 | 35.0 | top |  |
| 3 | Hood of Fractured Halls (278972) | 32.8 |  |  |  | 32.8 | 46.9 | 33.2 | 32.5 | 36.1 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 35.2 |  |  |  | 35.2 | 44.5 | 37.7 | 35.0 | 34.5 | top |  |
| 5 | Mask of the Dreadmother (278936) | 38.1 |  |  |  | 38.1 | 43.2 | 41.0 | 37.9 | 36.1 | top |  |
| 6 | Mask of Festering Madness (278237) | 30.2 |  |  |  | 30.2 | 42.1 | 32.6 | 29.8 | 34.0 | top |  |
| 7 | Feralheart Faceguard (226801) | 33.6 |  |  | 0.7 | 34.3 | 39.6 | 36.1 | 33.5 | 33.5 | top, guide |  |
| 8 | Mask of the Unforgiven (13404) | 26.5 |  |  |  | 26.5 | 39.1 | 24.6 | 26.2 | 27.3 | top, guide |  |
| 9 | Outlaw's Collar (279253) | 31.8 |  |  |  | 31.8 | 39.0 | 35.6 | 30.3 | 33.7 | top, guide |  |
| 10 | Starsong Circlet (278457) | 26.5 |  |  |  | 26.5 | 38.6 | 24.2 | 25.1 | 27.3 | top |  |
| 11 | Warbear Helm (252485) | 30.8 |  |  |  | 30.8 | 36.7 | 32.6 | 29.7 | 31.4 | top, guide |  |
| 12 | Grovekeeper Cowl (280998) | 26.9 |  |  | 1.5 | 28.5 | 36.6 | 27.3 | 27.0 | 28.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Antlers (280992) | 30.6 |  |  | 0.4 | 31.0 | 36.2 | 33.1 | 29.7 | 31.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Feralheart Cap (226792) | 27.7 |  |  | 0.7 | 28.3 | 33.8 | 31.2 | 27.2 | 29.2 | top |  |
| 15 | Tattered Leather Hood (18698) | 24.1 |  |  |  | 24.1 | 33.3 | 24.2 | 23.5 | 26.0 | top, guide |  |
| 16 | Bone Ring Helm (14539) | 28.1 |  |  |  | 28.1 | 32.1 | 29.3 | 27.2 | 26.7 | top, guide |  |
| 17 | Eye of Rend (12587) | 25.3 |  |  |  | 25.3 | 31.8 | 24.9 | 23.6 | 25.3 | top |  |
| 18 | Shadowcraft Cap (16707) | 24.7 |  |  | 1.1 | 25.8 | 30.7 | 28.9 | 25.2 | 27.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Scarlet Executioner's Guise (284086) | 20.4 |  |  |  | 20.4 | 29.4 | 17.9 | 20.0 | 21.2 | top |  |
| 20 | Cowl of Winter's Grace (278313) | 25.7 |  |  |  | 25.7 | 29.3 | 26.5 | 23.7 | 24.5 | top |  |
| 21 | Ghostshroud (11925) | 24.2 |  |  |  | 24.2 | 29.1 | 27.2 | 23.4 | 25.6 | top |  |
| 22 | Stormrage Cover (16900) | 25.8 |  |  |  | 25.8 | 28.6 | 26.9 | 23.6 | 24.1 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Shapeshifter's Helm (270117) | 24.6 |  |  |  | 24.6 | 28.1 | 28.4 | 24.9 | 24.0 | top |  |
| 24 | Defias Enforcer's Mask (287019) | 22.8 |  |  |  | 22.8 | 28.1 | 21.8 | 22.8 | 19.8 | guide: set not in the sim |  |
| 25 | Supreme Crown of the Champion (15439, suffix 990575) | 25.4 |  |  |  | 25.4 | 27.9 | 25.9 | 24.8 | 22.9 | top |  |
| 26 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 25.2 |  |  |  | 25.2 | 27.7 | 25.7 | 24.6 | 22.8 | top |  |
| 28 | Grand Crown of the Champion (15193, suffix 990575) | 25.1 |  |  |  | 25.1 | 27.6 | 25.6 | 24.5 | 22.7 | top |  |
| 31 | Felhide Cap (18325) | 22.5 |  |  |  | 22.5 | 27.2 | 26.2 | 21.5 | 23.7 | top |  |
| 32 | Grovekeeper Cover (280977) | 24.3 |  |  |  | 24.3 | 27.0 | 24.6 | 22.5 | 22.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 36 | Feralheart Headdress (226786) | 21.7 |  |  | 0.7 | 22.4 | 25.3 | 23.2 | 20.7 | 21.3 | set partner |  |
| 39 | Feralheart Cowl (226773) | 21.4 |  |  | 0.7 | 22.1 | 25.0 | 22.9 | 20.5 | 21.0 | set partner |  |
| 58 | Wildheart Cowl (16720) | 18.3 |  |  | 1.1 | 19.4 | 21.0 | 19.8 | 18.3 | 17.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mask (16698) | 12.0 |  |  | 0.5 | 12.5 | 14.2 | 12.9 | 11.7 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Crown (16693) | 11.4 |  |  | 0.5 | 11.9 | 13.4 | 12.3 | 11.1 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 10.6 |  |  | 0.5 | 11.0 | 12.3 | 11.5 | 10.3 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Band (13390) | 10.4 |  |  | 0.6 | 11.0 | 12.2 | 11.4 | 10.3 | 10.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Twilight Cultist Cowl (20408) | 6.2 |  |  |  | 6.2 | 6.5 | 6.3 | 5.9 | 5.7 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 8.3 |  |  |  | 8.3 | 18.9 | 7.6 | 8.9 | 12.2 | top, current |  |
| 2 | Gorget of Remorse (278475) | 10.3 |  |  |  | 10.3 | 17.6 | 8.2 | 11.4 | 8.8 | top |  |
| 3 | Great Bear's Mark (278323) | 12.6 |  |  |  | 12.6 | 16.9 | 12.0 | 13.9 | 9.5 | top |  |
| 4 | Horn of Ve'han (275736) | 9.0 |  |  |  | 9.0 | 16.4 | 7.4 | 9.6 | 9.7 | top, guide |  |
| 5 | Oath of Elune (278538) | 13.5 |  |  |  | 13.5 | 16.0 | 15.3 | 12.4 | 11.0 | top |  |
| 6 | Locket of Forbidden Love (279498) | 9.5 |  |  |  | 9.5 | 15.5 | 10.8 | 10.1 | 9.3 | top |  |
| 7 | Onyxia Tooth Pendant (18404) | 7.2 |  |  |  | 7.2 | 14.8 | 6.9 | 7.0 | 9.9 | top |  |
| 8 | Skywarden Pendant (278298) | 6.8 |  |  |  | 6.8 | 14.4 | 7.3 | 7.1 | 10.0 | top |  |
| 9 | Talisman of Evasion (13177) | 8.7 |  |  |  | 8.7 | 10.2 | 12.2 | 8.4 | 6.8 | top, guide |  |
| 10 | Everstaring Abomination Eye (284097) | 5.8 |  |  |  | 5.8 | 12.1 | 4.1 | 5.7 | 7.4 | top |  |
| 11 | Star of Mystaria (12103) | 4.5 |  |  |  | 4.5 | 11.8 | 2.5 | 4.7 | 6.4 | top |  |
| 12 | Beads of Ogre Might (22150) | 5.7 |  |  |  | 5.7 | 11.8 | 3.8 | 5.8 | 7.2 | top, guide |  |
| 13 | Amulet of the Darkmoon (19491) | 8.2 |  |  |  | 8.2 | 11.6 | 10.8 | 8.5 | 10.5 | top, guide |  |
| 14 | Evil Eye Pendant (18381) | 7.8 |  |  |  | 7.8 | 9.2 | 10.8 | 8.9 | 7.9 | top, guide |  |
| 15 | Medallion of Grand Marshal Morris (13091) | 9.4 |  |  |  | 9.4 | 9.7 | 10.4 | 10.2 | 7.0 | top, guide |  |
| 16 | Verek's Collar (11755) | 8.3 |  |  |  | 8.3 | 9.8 | 10.0 | 7.3 | 6.2 | top |  |
| 17 | Riptide Pendant (278933) | 7.6 |  |  |  | 7.6 | 10.0 | 7.5 | 6.9 | 7.9 | top |  |
| 18 | Eskhandar's Collar (18205) | 7.1 |  |  | 0.6 | 7.7 | 10.0 | 7.7 | 7.0 | 8.0 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 7.3 |  |  |  | 7.3 | 9.8 | 8.2 | 7.2 | 8.4 | top |  |
| 20 | Nacreous Shell Necklace (22403) | 4.0 |  |  |  | 4.0 | 9.8 | 2.5 | 4.1 | 5.4 | top |  |
| 21 | Pendant of Celerity (22340) | 3.5 |  |  |  | 3.5 | 9.8 | 3.5 | 4.1 | 6.2 | top |  |
| 23 | Mark of Captivity (287024) | 8.2 |  |  |  | 8.2 | 9.2 | 8.5 | 8.4 | 7.0 | top |  |
| 24 | Whisperchain Amulet (278453) | 6.9 |  |  |  | 6.9 | 9.2 | 7.5 | 5.5 | 7.4 | top |  |
| 25 | Scout's Medallion (19534) | 5.8 |  |  |  | 5.8 | 8.5 | 8.0 | 6.1 | 7.8 | top |  |
| 26 | Prismatic Pendant of Eluding (12048, suffix 1772) | 4.6 |  |  |  | 4.6 | 6.3 | 7.5 | 3.7 | 4.3 | top |  |
| 26 | Prismatic Pendant of the Champion (12048, suffix 990417) | 7.1 |  |  |  | 7.1 | 8.3 | 7.1 | 7.1 | 6.4 | top |  |
| 27 | Woven Ivy Necklace (19159) | 5.7 |  |  |  | 5.7 | 7.9 | 6.9 | 5.8 | 6.9 | top |  |
| 32 | Granite Necklace of the Champion (12036, suffix 990421) | 6.6 |  |  |  | 6.6 | 7.7 | 6.7 | 6.6 | 5.9 | top |  |
| 33 | Jungle Necklace of Eluding (12046, suffix 1769) | 4.4 |  |  |  | 4.4 | 6.0 | 7.2 | 3.5 | 4.0 | top |  |
| 33 | Jungle Necklace of the Champion (12046, suffix 990421) | 6.6 |  |  |  | 6.6 | 7.7 | 6.7 | 6.6 | 5.9 | top |  |
| 75 | Lei of Lilies (1315) | 3.1 |  |  |  | 3.1 | 4.0 | 3.0 | 2.9 | 3.2 | unvalued: unmodelled use |  |

## shoulder (39 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 34.0 |  |  | 5.5 | 39.4 | 44.0 | 41.7 | 38.9 | 37.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Doomwarden Spaulders (278987) | 35.1 |  |  |  | 35.1 | 41.3 | 35.0 | 36.0 | 29.3 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 29.5 |  |  | 5.5 | 35.0 | 38.8 | 36.7 | 34.5 | 33.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 33.8 |  |  |  | 33.8 | 37.9 | 36.5 | 33.9 | 31.4 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 25.0 |  |  |  | 25.0 | 34.4 | 26.3 | 24.5 | 27.5 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 28.0 |  |  | 1.1 | 29.1 | 34.1 | 31.8 | 28.3 | 29.9 | top, guide |  |
| 7 | Twin Fang Mantle (278660) | 26.8 |  |  |  | 26.8 | 33.7 | 28.1 | 26.2 | 27.8 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 27.1 |  |  | 1.0 | 28.0 | 32.4 | 30.0 | 27.0 | 28.0 | top |  |
| 9 | Grovekeeper Mantle (280993) | 27.3 |  |  | 0.4 | 27.7 | 32.1 | 29.1 | 26.4 | 27.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Pauldrons (226798) | 27.2 |  |  | 0.7 | 27.9 | 31.4 | 29.6 | 27.4 | 26.5 | top, guide |  |
| 11 | Darkspear Pauldrons (272105) | 24.9 |  |  |  | 24.9 | 30.6 | 29.6 | 24.2 | 27.3 | top, guide |  |
| 12 | Auroral Epaulets (278607) | 18.3 |  |  |  | 18.3 | 29.7 | 15.5 | 18.0 | 20.0 | top |  |
| 13 | Truestrike Shoulders (12927) | 20.2 |  |  |  | 20.2 | 29.7 | 17.8 | 19.6 | 21.3 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 23.7 |  |  | 0.4 | 24.1 | 27.8 | 25.2 | 23.0 | 23.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 23.1 |  |  |  | 23.1 | 27.2 | 24.6 | 22.3 | 23.4 | top |  |
| 16 | Death's Clutch (14503) | 20.6 |  |  |  | 20.6 | 26.7 | 21.4 | 20.1 | 21.5 | top |  |
| 17 | Feralheart Spaulders (226778) | 18.7 |  |  | 0.7 | 19.4 | 26.1 | 18.2 | 18.6 | 19.6 | top |  |
| 18 | Deepburn Mantle (278946) | 15.9 |  |  |  | 15.9 | 25.8 | 14.0 | 15.1 | 17.8 | top |  |
| 19 | Shadowcraft Spaulders (16708) | 19.6 |  |  | 1.1 | 20.7 | 25.6 | 23.9 | 20.6 | 22.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Feralheart Epaulets (226790) | 21.3 |  |  | 0.7 | 22.0 | 25.5 | 23.8 | 21.0 | 22.1 | top |  |
| 21 | Grovekeeper Shoulderpads (280999) | 21.1 |  |  | 1.5 | 22.6 | 25.1 | 23.0 | 20.7 | 20.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Sunken Spaulders (278442) | 21.9 |  |  |  | 21.9 | 24.8 | 22.8 | 20.2 | 20.7 | top |  |
| 23 | Wyrmtongue Shoulders (13358) | 20.3 |  |  |  | 20.3 | 24.4 | 24.0 | 20.1 | 22.0 | top |  |
| 24 | Mantle of Malignant Ascension (279482) | 21.6 |  |  |  | 21.6 | 24.2 | 22.4 | 19.9 | 20.4 | top |  |
| 25 | Stormshroud Shoulders (15058) | 20.8 |  |  |  | 20.8 | 24.0 | 23.0 | 18.3 | 18.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Grovekeeper Pauldrons (280976) | 21.1 |  |  |  | 21.1 | 23.3 | 21.4 | 19.7 | 19.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 20.9 |  |  |  | 20.9 | 22.9 | 21.2 | 20.3 | 19.0 | top |  |
| 29 | Supreme Shoulders of the Champion (15441, suffix 990458) | 20.9 |  |  |  | 20.9 | 22.9 | 21.2 | 20.3 | 19.0 | top |  |
| 31 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 19.4 |  |  |  | 19.4 | 22.8 | 21.6 | 18.8 | 20.0 | guide |  |
| 33 | Spaulders of the Unseen (13116) | 18.9 |  |  |  | 18.9 | 22.6 | 22.5 | 18.7 | 20.5 | top |  |
| 37 | Grovekeeper Shoulderpads (273886) | 18.5 |  |  | 1.5 | 20.0 | 22.2 | 20.4 | 18.3 | 18.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 42 | Defias Enforcer's Shoulderpads (276741) | 18.3 |  |  |  | 18.3 | 20.8 | 18.4 | 17.2 | 17.6 | unvalued: set not in the sim |  |
| 45 | Grovekeeper Pauldrons (273894) | 18.6 |  |  |  | 18.6 | 20.5 | 18.8 | 17.3 | 17.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 51 | Feralheart Mantle (226785) | 17.3 |  |  | 0.7 | 18.0 | 19.7 | 18.4 | 17.0 | 16.8 | set partner |  |
| 58 | Wildheart Spaulders (16718) | 15.6 |  |  | 1.1 | 16.7 | 18.0 | 17.1 | 15.7 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 10.9 |  |  | 0.5 | 11.4 | 12.9 | 11.6 | 10.7 | 10.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 8.5 |  |  | 0.5 | 9.0 | 9.8 | 9.4 | 8.4 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Mantle (16695) | 7.9 |  |  | 0.5 | 8.3 | 9.0 | 8.7 | 7.8 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Mantle (20406) | 5.7 |  |  |  | 5.7 | 5.9 | 5.8 | 5.4 | 5.2 | unvalued: set not in the sim |  |

## back (27 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 17.4 |  |  |  | 17.4 | 24.8 | 16.1 | 17.3 | 17.7 | top, current | yes |
| 2 | Cloak of the Verdant Conclave (278446) | 18.5 |  |  |  | 18.5 | 23.8 | 17.8 | 20.4 | 13.1 | top |  |
| 3 | Omenfur Pelt (278962) | 13.5 |  |  |  | 13.5 | 23.4 | 14.3 | 13.9 | 17.3 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 14.7 |  |  |  | 14.7 | 22.5 | 13.9 | 14.6 | 16.5 | top |  |
| 5 | Eskhandar's Pelt (18204) | 12.6 |  |  | 0.6 | 13.2 | 20.6 | 11.9 | 12.6 | 14.6 | top |  |
| 6 | Stalwart Cloak (272415) | 12.5 |  |  |  | 12.5 | 19.4 | 11.0 | 12.1 | 13.6 | top, guide |  |
| 7 | Shifting Cloak (18511) | 13.2 |  |  |  | 13.2 | 16.9 | 17.5 | 12.2 | 13.6 | top |  |
| 8 | Howler's Furs (272414) | 10.8 |  |  |  | 10.8 | 17.3 | 9.0 | 10.6 | 11.9 | top, guide |  |
| 9 | Astral Veil (278539) | 10.3 |  |  |  | 10.3 | 17.0 | 8.7 | 10.0 | 11.4 | top |  |
| 10 | Drape of the Black Thorn (278215) | 13.1 |  |  |  | 13.1 | 15.8 | 13.2 | 12.1 | 13.1 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 12.6 |  |  |  | 12.6 | 15.6 | 14.2 | 12.4 | 13.4 | top |  |
| 12 | Redoubt Cloak (18495) | 14.2 |  |  |  | 14.2 | 15.5 | 14.9 | 14.3 | 12.2 | top, guide |  |
| 13 | Decayer's Drape (278270) | 9.0 |  |  |  | 9.0 | 15.3 | 7.5 | 8.4 | 9.7 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 12.5 |  |  |  | 12.5 | 15.3 | 13.6 | 12.1 | 13.1 | top, guide |  |
| 15 | Pale Moon Cloak (18734) | 11.2 |  |  |  | 11.2 | 14.5 | 10.9 | 10.1 | 11.4 | top |  |
| 16 | Fel Cape (279269) | 11.6 |  |  |  | 11.6 | 14.2 | 12.0 | 10.6 | 11.7 | top |  |
| 17 | Cloak of the Tidemistress (276737) | 10.0 |  |  |  | 10.0 | 14.1 | 9.2 | 9.5 | 10.4 | top |  |
| 18 | Deathguard's Cloak (20068) | 11.8 |  |  |  | 11.8 | 14.1 | 12.2 | 11.4 | 12.0 | top |  |
| 19 | Bloodmoon Cloak (12967) | 12.0 |  |  |  | 12.0 | 13.7 | 12.3 | 11.7 | 10.8 | top |  |
| 20 | Predator's Shroud (287044) | 11.0 |  |  |  | 11.0 | 13.7 | 12.3 | 10.8 | 11.9 | top |  |
| 21 | Phantom Commander Cloak (278259) | 10.0 |  |  |  | 10.0 | 13.0 | 13.5 | 10.4 | 12.3 | top |  |
| 22 | Chromatic Cloak (18509) | 11.0 |  |  |  | 11.0 | 13.3 | 11.6 | 9.2 | 10.9 | top |  |
| 23 | The Emperor's New Cape (11930) | 10.7 |  |  |  | 10.7 | 13.3 | 11.9 | 10.4 | 11.5 | top |  |
| 24 | Phantasmal Cloak (18689) | 11.4 |  |  |  | 11.4 | 13.2 | 11.2 | 10.8 | 10.9 | top |  |
| 25 | Shadow Prowler's Cloak (22269) | 10.1 |  |  |  | 10.1 | 13.0 | 12.6 | 10.2 | 11.8 | top |  |
| 26 | Drape of the Black March (278917) | 10.6 |  |  |  | 10.6 | 12.8 | 11.3 | 9.4 | 10.5 | top |  |
| 27 | Cloak of Warding (18413) | 12.0 |  |  |  | 12.0 | 12.5 | 12.7 | 11.9 | 10.1 | top, guide |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 41.9 |  |  | 5.5 | 47.4 | 52.9 | 49.9 | 46.5 | 45.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Scarletfang Vest (278935) | 32.7 |  |  |  | 32.7 | 51.0 | 35.0 | 34.6 | 36.3 | top |  |
| 3 | Dreambound Husk (278429) | 44.2 |  |  |  | 44.2 | 49.1 | 47.0 | 44.1 | 41.0 | top |  |
| 4 | Tunic of the Restless (278449) | 35.8 |  |  |  | 35.8 | 49.0 | 39.2 | 35.0 | 40.0 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 35.4 |  |  |  | 35.4 | 46.8 | 36.9 | 34.1 | 37.8 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 34.7 |  |  |  | 34.7 | 46.3 | 37.4 | 34.4 | 38.2 | top |  |
| 7 | Feralheart Armor (226804) | 38.9 |  |  | 0.7 | 39.6 | 45.2 | 41.7 | 38.6 | 38.2 | top, guide |  |
| 8 | Grovekeeper Leathers (280994) | 36.4 |  |  | 0.4 | 36.8 | 43.1 | 40.1 | 35.5 | 37.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Vest (281000) | 31.1 |  |  | 1.5 | 32.7 | 42.3 | 31.1 | 31.0 | 32.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 28.5 |  |  |  | 28.5 | 39.5 | 33.3 | 28.5 | 33.1 | top |  |
| 11 | Shadowcraft Tunic (16721) | 27.4 |  |  | 1.1 | 28.5 | 37.5 | 31.5 | 28.3 | 31.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 30.7 |  |  | 0.7 | 31.4 | 36.9 | 34.2 | 30.0 | 31.9 | top |  |
| 13 | Songbird Blouse (13378) | 32.3 |  |  |  | 32.3 | 36.4 | 34.4 | 31.9 | 30.5 | top, guide |  |
| 14 | Demonhide Harness (278608) | 30.3 |  |  |  | 30.3 | 34.1 | 31.1 | 28.1 | 28.8 | top |  |
| 15 | Timbermaw Tunic (252484) | 28.8 |  |  |  | 28.8 | 33.6 | 31.6 | 27.9 | 29.4 | top, guide |  |
| 16 | Grovekeeper Chestguard (280974) | 29.3 |  |  |  | 29.3 | 32.4 | 29.7 | 27.3 | 27.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 29.1 |  |  |  | 29.1 | 31.9 | 29.7 | 28.3 | 26.4 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 25.6 |  |  |  | 25.6 | 30.2 | 28.7 | 24.9 | 26.7 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 29.1 |  |  |  | 29.1 | 31.9 | 29.7 | 28.3 | 26.4 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 25.6 |  |  |  | 25.6 | 30.2 | 28.7 | 24.9 | 26.7 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 28.5 |  |  |  | 28.5 | 31.1 | 29.0 | 27.7 | 25.7 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 25.4 |  |  |  | 25.4 | 30.0 | 28.5 | 24.7 | 26.5 | top |  |
| 20 | Ghansurok Hide Tunic (275708) | 25.9 |  |  |  | 25.9 | 30.9 | 30.0 | 25.2 | 27.7 | top |  |
| 21 | Nightshade Tunic of the Champion (10220, suffix 990575) | 28.2 |  |  |  | 28.2 | 30.8 | 28.7 | 27.4 | 25.5 | top |  |
| 24 | Hyena Hide Jerkin (18478) | 27.0 |  |  |  | 27.0 | 30.3 | 30.2 | 27.0 | 25.9 | top |  |
| 26 | Feralheart Embrace (226783) | 26.8 |  |  | 0.7 | 27.5 | 30.1 | 28.0 | 25.8 | 25.6 | set partner |  |
| 28 | Cadaverous Armor (14637) | 26.0 |  |  | 1.0 | 27.0 | 29.8 | 27.5 | 25.2 | 24.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 30 | Defias Enforcer's Chest (287020) | 25.1 |  |  |  | 25.1 | 29.7 | 28.3 | 24.7 | 26.4 | unvalued: set not in the sim |  |
| 39 | Feralheart Vest (226776) | 23.6 |  |  | 0.7 | 24.3 | 26.9 | 24.9 | 22.4 | 22.2 | set partner |  |
| 49 | Stormshroud Armor (15056) | 22.4 |  |  |  | 22.4 | 25.5 | 25.1 | 19.5 | 20.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Wildheart Vest (16706) | 21.7 |  |  | 1.1 | 22.8 | 24.7 | 23.3 | 21.5 | 21.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Robe (16700) | 15.2 |  |  | 0.5 | 15.7 | 18.1 | 16.1 | 14.5 | 14.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Robe (16690) | 13.2 |  |  | 0.5 | 13.7 | 15.2 | 14.1 | 12.8 | 12.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Tunic (13388) | 12.9 |  |  | 0.6 | 13.5 | 15.1 | 13.9 | 12.7 | 12.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 137 | Magister's Robes (16688) | 12.0 |  |  | 0.5 | 12.5 | 13.7 | 13.0 | 11.7 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 7.6 |  |  |  | 7.6 | 7.9 | 7.8 | 7.2 | 6.9 | unvalued: set not in the sim |  |

## wrist (33 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 18.4 |  |  |  | 18.4 | 29.6 | 19.0 | 18.6 | 22.2 | top, current | yes |
| 2 | Destructive Bindings (278948) | 19.4 |  |  |  | 19.4 | 29.3 | 19.6 | 18.7 | 22.3 | top |  |
| 3 | Astral Bindings (278300) | 21.9 |  |  |  | 21.9 | 26.4 | 21.7 | 22.7 | 18.0 | top |  |
| 4 | Stillwind's Bindings (278502) | 17.4 |  |  |  | 17.4 | 25.7 | 18.2 | 17.4 | 20.0 | top |  |
| 5 | Blackmist Armguards (12966) | 14.9 |  |  |  | 14.9 | 21.9 | 13.6 | 14.1 | 15.9 | top, guide |  |
| 6 | Feralheart Wristguards (226796) | 17.2 |  |  | 0.7 | 17.9 | 20.4 | 18.8 | 17.5 | 17.2 | top, guide |  |
| 7 | Forest Stalker's Bracers (19587) | 16.2 |  |  |  | 16.2 | 19.8 | 19.0 | 16.1 | 17.8 | top |  |
| 8 | Dreamsap Wristguards (278542) | 12.9 |  |  |  | 12.9 | 19.0 | 11.6 | 12.5 | 13.5 | top |  |
| 9 | Bands of the Abyss (278435) | 15.6 |  |  |  | 15.6 | 18.9 | 18.2 | 15.5 | 17.0 | top |  |
| 10 | Magistrate's Cuffs (18726) | 17.0 |  |  |  | 17.0 | 18.4 | 17.7 | 16.9 | 14.8 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 14.1 |  |  |  | 14.1 | 17.3 | 16.6 | 14.1 | 15.6 | top |  |
| 12 | Yeti Hide Bracers (19113) | 14.6 |  |  |  | 14.6 | 17.3 | 15.7 | 14.1 | 15.0 | top |  |
| 13 | Malefic Bracers (18700) | 14.6 |  |  |  | 14.6 | 17.0 | 15.8 | 14.3 | 14.4 | top, guide |  |
| 14 | Feralheart Bands (226788) | 13.8 |  |  | 0.7 | 14.5 | 16.9 | 15.7 | 14.1 | 14.7 | top |  |
| 15 | Bracers of the Eclipse (18375) | 13.9 |  |  |  | 13.9 | 16.5 | 15.3 | 13.6 | 14.5 | top |  |
| 16 | Wristguards of Renown (22204) | 13.7 |  |  |  | 13.7 | 16.4 | 15.1 | 13.4 | 14.3 | top |  |
| 17 | Black Court Bindings (279047) | 9.8 |  |  |  | 9.8 | 16.0 | 8.2 | 9.5 | 10.9 | top |  |
| 18 | Shadowcraft Bracers (16710) | 11.9 |  |  | 1.1 | 13.0 | 15.6 | 15.3 | 12.9 | 14.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Moonwake Bands (278210) | 9.2 |  |  |  | 9.2 | 15.4 | 7.6 | 9.0 | 10.4 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 13.3 |  |  |  | 13.3 | 14.7 | 13.5 | 13.0 | 12.1 | top |  |
| 21 | Mighty Armsplints of the Champion (10147, suffix 990421) | 13.2 |  |  |  | 13.2 | 14.6 | 13.4 | 12.9 | 12.0 | top |  |
| 22 | Supreme Bracers of the Champion (15436, suffix 990421) | 13.2 |  |  |  | 13.2 | 14.6 | 13.4 | 12.9 | 12.0 | top |  |
| 23 | War Painted Cuffs (277222) | 13.7 |  |  |  | 13.7 | 14.5 | 14.4 | 13.7 | 11.7 | top |  |
| 25 | Darkwater Bracers of the Monkey (10800, suffix 609) | 11.9 |  |  |  | 11.9 | 14.3 | 13.7 | 11.2 | 12.7 | top |  |
| 25 | Darkwater Bracers of the Monkey (10800, suffix 610) | 12.0 |  |  |  | 12.0 | 14.4 | 13.7 | 11.3 | 12.7 | top |  |
| 26 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 12.0 |  |  |  | 12.0 | 14.4 | 13.4 | 11.6 | 12.6 | top |  |
| 30 | Deepfury Bracers (13120) | 11.4 |  |  |  | 11.4 | 13.9 | 13.7 | 11.4 | 12.7 | top |  |
| 44 | Feralheart Wraps (226775) | 10.4 |  |  | 0.7 | 11.1 | 12.2 | 11.4 | 10.5 | 10.4 | set partner |  |
| 45 | Feralheart Bindings (226782) | 10.4 |  |  | 0.7 | 11.1 | 12.1 | 11.3 | 10.5 | 10.4 | set partner |  |
| 61 | Wildheart Bracers (16714) | 8.0 |  |  | 1.1 | 9.1 | 9.6 | 9.4 | 8.7 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 6.7 |  |  | 0.5 | 7.2 | 8.3 | 7.4 | 6.8 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Devout Bracers (16697) | 5.7 |  |  | 0.5 | 6.2 | 7.0 | 6.4 | 5.9 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Magister's Bindings (16683) | 5.5 |  |  | 0.5 | 5.9 | 6.7 | 6.2 | 5.4 | 5.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 31.5 |  |  | 5.5 | 37.0 | 42.6 | 36.7 | 37.7 | 31.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 31.8 |  |  |  | 31.8 | 41.6 | 30.3 | 32.9 | 28.2 | top |  |
| 3 | Talons of the Iron Raven (279503) | 31.7 |  |  |  | 31.7 | 40.1 | 32.2 | 34.0 | 26.0 | top |  |
| 4 | Mooncrusher Handguards (278924) | 32.3 |  |  |  | 32.3 | 38.2 | 32.1 | 33.1 | 27.0 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 26.8 |  |  | 5.5 | 32.2 | 37.0 | 32.0 | 32.7 | 27.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Songwood Grasps (278941) | 20.9 |  |  |  | 20.9 | 33.3 | 18.6 | 19.8 | 23.2 | top |  |
| 7 | Godhunter Grips (278390) | 24.8 |  |  |  | 24.8 | 32.1 | 26.7 | 24.5 | 26.8 | top |  |
| 8 | Feralheart Grips (226802) | 26.4 |  |  | 0.7 | 27.1 | 30.6 | 30.4 | 25.9 | 24.0 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 24.7 |  |  |  | 24.7 | 30.2 | 28.4 | 24.0 | 26.6 | top |  |
| 10 | Grovekeeper Mitts (280997) | 24.1 |  |  | 0.4 | 24.4 | 29.0 | 26.8 | 23.6 | 25.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Raider Gloves (272099) | 23.5 |  |  |  | 23.5 | 28.8 | 27.5 | 23.3 | 25.8 | top |  |
| 12 | Quickdraw Gloves (18377) | 23.1 |  |  |  | 23.1 | 25.8 | 26.0 | 22.6 | 20.7 | top |  |
| 13 | Grovekeeper Mitts (273889) | 21.1 |  |  | 0.4 | 21.5 | 25.4 | 23.5 | 20.7 | 22.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Raider Gloves (272100) | 20.2 |  |  |  | 20.2 | 24.7 | 23.6 | 20.0 | 22.1 | top, guide |  |
| 15 | Vaelorian's Clutches (278264) | 20.8 |  |  |  | 20.8 | 24.7 | 23.2 | 20.3 | 21.8 | top |  |
| 16 | Plaguebat Fur Gloves (18744) | 20.8 |  |  |  | 20.8 | 24.2 | 23.7 | 20.2 | 20.8 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 20.0 |  |  |  | 20.0 | 23.8 | 22.4 | 19.4 | 20.9 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 20.1 |  |  |  | 20.1 | 23.9 | 22.4 | 19.5 | 20.9 | top, guide |  |
| 18 | Grovekeeper Handguards (280965) | 20.6 |  |  |  | 20.6 | 23.7 | 21.3 | 18.9 | 19.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 19 | Timbermaw Brawlers (19049) | 19.3 |  |  |  | 19.3 | 22.9 | 21.2 | 19.0 | 20.1 | top |  |
| 20 | Grovekeeper Grips (281003) | 18.9 |  |  | 1.5 | 20.5 | 22.7 | 20.7 | 19.1 | 19.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Rothide Handguards (278430) | 19.8 |  |  |  | 19.8 | 22.4 | 20.6 | 18.1 | 18.8 | top |  |
| 23 | Feralheart Fists (226793) | 18.0 |  |  | 0.7 | 18.7 | 21.9 | 20.6 | 18.2 | 19.1 | set partner |  |
| 24 | Shadowcraft Gloves (16712) | 17.5 |  |  | 1.1 | 18.5 | 21.8 | 20.6 | 18.2 | 19.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Grovekeeper Handguards (273893) | 18.3 |  |  |  | 18.3 | 21.1 | 18.9 | 16.7 | 17.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 31 | Stormshroud Gloves (21278) | 14.2 |  |  |  | 14.2 | 20.6 | 13.2 | 13.4 | 15.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Cadaverous Gloves (14640) | 17.3 |  |  | 1.0 | 18.3 | 20.3 | 18.0 | 17.5 | 17.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 38 | Grovekeeper Grips (273885) | 16.6 |  |  | 1.5 | 18.2 | 20.1 | 18.4 | 17.0 | 17.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Dreadmist Wraps (16705) | 11.0 |  |  | 0.5 | 11.5 | 18.0 | 10.1 | 11.1 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Feralheart Hands (226777) | 14.3 |  |  | 0.7 | 15.0 | 16.4 | 15.3 | 14.1 | 14.0 | set partner |  |
| 62 | Feralheart Gauntlets (226784) | 13.9 |  |  | 0.7 | 14.6 | 15.9 | 14.9 | 13.8 | 13.6 | set partner |  |
| 92 | Wildheart Gloves (16717) | 10.5 |  |  | 1.1 | 11.5 | 11.9 | 11.9 | 10.9 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Gloves (16684) | 7.8 |  |  | 0.5 | 8.3 | 9.2 | 8.6 | 7.8 | 7.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 7.8 |  |  | 0.5 | 8.2 | 9.2 | 8.4 | 7.7 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 31.5 |  |  |  | 31.5 | 36.2 | 36.7 | 32.5 | 30.8 | top, current | yes |
| 2 | Lover's Guile (278965) | 24.4 |  |  |  | 24.4 | 35.4 | 25.6 | 24.4 | 27.8 | top |  |
| 3 | Feralheart Waistguard (226797) | 24.2 |  |  | 0.7 | 24.8 | 28.1 | 26.8 | 24.8 | 23.5 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 18.8 |  |  |  | 18.8 | 28.1 | 21.7 | 18.8 | 22.4 | top |  |
| 5 | Wildkeeper's Cord (278204) | 17.7 |  |  |  | 17.7 | 27.0 | 15.7 | 17.2 | 18.9 | top |  |
| 6 | Winterhide Cinch (278616) | 21.2 |  |  |  | 21.2 | 26.6 | 20.9 | 20.8 | 18.6 | top |  |
| 7 | Feralheart Girdle (226789) | 18.3 |  |  | 0.7 | 19.0 | 25.5 | 19.5 | 18.6 | 20.2 | top, guide |  |
| 8 | Shifter's Belt (272396) | 20.3 |  |  |  | 20.3 | 25.0 | 23.8 | 20.2 | 22.4 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 21.6 |  |  |  | 21.6 | 23.7 | 23.8 | 21.9 | 19.6 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 19.7 |  |  |  | 19.7 | 23.5 | 21.6 | 19.0 | 20.4 | top, guide |  |
| 11 | Vosh'gajin's Strand (13962) | 20.2 |  |  |  | 20.2 | 22.5 | 23.0 | 18.6 | 16.9 | top |  |
| 12 | Nagmara's Whipping Belt (11866) | 21.0 |  |  |  | 21.0 | 22.6 | 21.8 | 21.0 | 18.1 | top |  |
| 13 | Girdle of Beastial Fury (11686) | 19.8 |  |  |  | 19.8 | 21.5 | 20.1 | 19.6 | 17.5 | top |  |
| 14 | Might of the Timbermaw (19044) | 17.9 |  |  |  | 17.9 | 21.5 | 19.7 | 17.7 | 18.8 | top |  |
| 15 | Defiler's Leather Girdle (20190) | 17.6 |  |  | 1.1 | 18.7 | 21.3 | 18.9 | 17.5 | 18.1 | top |  |
| 16 | Frostbite Girdle (14502) | 17.5 |  |  |  | 17.5 | 21.2 | 19.8 | 17.2 | 18.7 | top |  |
| 17 | Cadaverous Belt (14636) | 17.7 |  |  | 1.0 | 18.7 | 21.2 | 19.2 | 17.3 | 17.2 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 18 | Serpentine Sash (13118) | 17.4 |  |  |  | 17.4 | 21.0 | 19.4 | 17.1 | 18.4 | top |  |
| 19 | Frostwolf Leather Belt (19089) | 17.7 |  |  |  | 17.7 | 20.9 | 19.0 | 17.1 | 18.1 | top |  |
| 20 | Shadowcraft Belt (16713) | 16.3 |  |  | 1.1 | 17.4 | 20.6 | 19.4 | 17.1 | 18.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Hivethrasher's Girdle (275614) | 17.2 |  |  |  | 17.2 | 20.4 | 18.3 | 16.4 | 17.5 | top, guide |  |
| 22 | Belt of the Trickster (22325) | 16.3 |  |  |  | 16.3 | 20.1 | 19.8 | 16.3 | 18.3 | top |  |
| 24 | Cloudrunner Girdle (13252) | 16.8 |  |  |  | 16.8 | 19.7 | 19.0 | 16.6 | 17.4 | top, guide |  |
| 26 | Adventurer's Belt of the Champion (10259, suffix 990374) | 17.7 |  |  |  | 17.7 | 19.5 | 18.0 | 17.2 | 16.0 | top |  |
| 27 | Supreme Sash of the Champion (15434, suffix 990374) | 17.6 |  |  |  | 17.6 | 19.4 | 17.9 | 17.1 | 15.9 | top |  |
| 31 | Defiler's Lizardhide Girdle (20171) | 15.3 |  |  | 1.0 | 16.3 | 18.4 | 17.1 | 15.0 | 15.5 | set partner |  |
| 35 | Feralheart Sash (226772) | 15.1 |  |  | 0.7 | 15.8 | 18.0 | 16.5 | 14.5 | 15.1 | set partner |  |
| 49 | Feralheart Cord (226780) | 14.0 |  |  | 0.7 | 14.7 | 16.2 | 15.0 | 13.8 | 13.7 | set partner |  |
| 55 | Wildheart Belt (16716) | 12.2 |  |  | 1.1 | 13.3 | 14.5 | 13.7 | 12.5 | 12.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Belt (16702) | 7.8 |  |  | 0.5 | 8.3 | 9.5 | 8.5 | 7.7 | 7.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 6.7 |  |  | 0.5 | 7.2 | 8.0 | 7.5 | 6.6 | 6.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Belt (16696) | 6.1 |  |  | 0.5 | 6.5 | 7.1 | 6.9 | 6.1 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (40 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 39.9 |  |  | 5.5 | 45.3 | 51.1 | 48.5 | 44.8 | 44.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 40.4 |  |  |  | 40.4 | 48.1 | 42.6 | 41.4 | 36.3 | top, guide |  |
| 3 | Nightsaber Leggings (279488) | 33.9 |  |  |  | 33.9 | 45.7 | 36.8 | 33.5 | 37.5 | top, current |  |
| 4 | Leggings of the White Summit (278319) | 33.9 |  |  |  | 33.9 | 45.5 | 32.0 | 32.2 | 34.7 | top |  |
| 5 | Dusksong Dungarees (278294) | 35.1 |  |  |  | 35.1 | 45.0 | 39.6 | 34.5 | 35.3 | top |  |
| 6 | Grovekeeper Leggings (273896) | 34.2 |  |  | 5.5 | 39.7 | 44.6 | 42.4 | 39.2 | 38.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Leggings of Forgotten Duty (278248) | 39.6 |  |  |  | 39.6 | 44.1 | 40.4 | 40.1 | 33.8 | top |  |
| 8 | Feralheart Legguards (226799) | 36.2 |  |  | 0.7 | 36.9 | 41.7 | 39.0 | 36.5 | 34.6 | top, guide |  |
| 9 | Outrider's Leather Pants (22740) | 33.6 |  |  |  | 33.6 | 41.1 | 38.4 | 32.5 | 36.0 | top |  |
| 10 | Grovekeeper Kilt (280995) | 32.9 |  |  | 0.4 | 33.3 | 38.8 | 35.6 | 31.9 | 33.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Outrider's Lizardhide Pants (22741) | 31.8 |  |  |  | 31.8 | 36.7 | 33.4 | 30.4 | 31.1 | top, guide |  |
| 12 | Warstrife Leggings (11821) | 31.7 |  |  |  | 31.7 | 35.8 | 35.0 | 30.1 | 28.3 | top, guide |  |
| 13 | Plaguehound Leggings (18736) | 24.9 |  |  |  | 24.9 | 34.9 | 28.1 | 25.1 | 28.8 | top |  |
| 14 | Blademaster Leggings (12963) | 26.3 |  |  |  | 26.3 | 34.7 | 28.4 | 22.9 | 23.8 | top |  |
| 15 | Grovekeeper Kilt (273888) | 28.8 |  |  | 0.4 | 29.2 | 34.2 | 31.2 | 28.0 | 29.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Dreadspun Legwraps (278934) | 21.0 |  |  |  | 21.0 | 32.1 | 19.7 | 19.3 | 22.9 | top |  |
| 17 | Leggings of Freedom and Sorrow (270115) | 27.9 |  |  |  | 27.9 | 31.7 | 31.3 | 28.0 | 26.9 | top |  |
| 18 | Grovekeeper Trousers (281001) | 26.6 |  |  | 1.5 | 28.2 | 31.2 | 28.6 | 26.3 | 26.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Warbear Woolies (15065) | 25.6 |  |  |  | 25.6 | 30.3 | 27.9 | 25.1 | 26.5 | top, guide |  |
| 20 | Feralheart Trousers (226791) | 25.7 |  |  | 0.7 | 26.4 | 30.3 | 27.9 | 25.4 | 26.1 | top |  |
| 22 | Cadaverous Leggings (14638) | 25.7 |  |  | 1.0 | 26.7 | 30.1 | 27.2 | 24.9 | 24.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 23 | Unbridled Leggings (18298) | 27.7 |  |  |  | 27.7 | 30.0 | 28.6 | 27.4 | 24.4 | top |  |
| 24 | Grovekeeper Legguards (280971) | 26.6 |  |  |  | 26.6 | 29.6 | 27.0 | 24.8 | 24.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 25 | Shadowcraft Pants (16709) | 23.6 |  |  | 1.1 | 24.7 | 29.5 | 28.7 | 24.4 | 26.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cured Staghide Leggings (276339) | 25.8 |  |  |  | 25.8 | 28.8 | 29.0 | 26.1 | 24.3 | top |  |
| 27 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 26.4 |  |  |  | 26.4 | 29.0 | 26.9 | 25.8 | 23.8 | top |  |
| 28 | Crypt Stalker Leggings (13531) | 26.5 |  |  |  | 26.5 | 28.9 | 27.8 | 24.4 | 23.9 | top |  |
| 29 | Mighty Leggings of the Champion (10152, suffix 990575) | 26.2 |  |  |  | 26.2 | 28.8 | 26.7 | 25.6 | 23.7 | top |  |
| 30 | Supreme Leggings of the Champion (15440, suffix 990575) | 26.2 |  |  |  | 26.2 | 28.8 | 26.7 | 25.6 | 23.7 | top |  |
| 37 | Grovekeeper Trousers (273884) | 23.0 |  |  | 1.5 | 24.6 | 27.2 | 24.9 | 22.9 | 23.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Defias Enforcer's Legguards (276746) | 19.0 |  |  |  | 19.0 | 27.1 | 20.5 | 19.0 | 21.6 | unvalued: set not in the sim |  |
| 40 | Grovekeeper Legguards (273892) | 23.0 |  |  |  | 23.0 | 25.6 | 23.4 | 21.4 | 21.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Wildheart Kilt (16719) | 21.3 |  |  | 1.1 | 22.4 | 24.7 | 22.6 | 21.2 | 21.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Pants (226787) | 20.7 |  |  | 0.7 | 21.4 | 23.4 | 21.8 | 20.1 | 19.9 | set partner |  |
| 55 | Stormshroud Pants (15057) | 19.9 |  |  |  | 19.9 | 23.0 | 22.6 | 17.2 | 17.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 60 | Feralheart Kilt (226779) | 20.1 |  |  | 0.7 | 20.7 | 22.6 | 21.2 | 19.5 | 19.3 | set partner |  |
| 84 | Magister's Leggings (16687) | 13.0 |  |  | 0.5 | 13.5 | 19.5 | 12.4 | 13.0 | 14.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dreadmist Leggings (16699) | 12.4 |  |  | 0.5 | 12.8 | 14.5 | 13.1 | 12.1 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | The Postmaster's Trousers (13389) | 11.5 |  |  | 0.6 | 12.1 | 13.5 | 12.5 | 11.4 | 11.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Skirt (16694) | 11.4 |  |  | 0.5 | 11.9 | 13.3 | 12.2 | 11.2 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 31.2 |  |  | 5.5 | 36.6 | 43.6 | 35.9 | 36.1 | 34.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 32.8 |  |  |  | 32.8 | 42.1 | 31.5 | 32.5 | 31.5 | top |  |
| 3 | Grovekeeper Treads (273899) | 27.3 |  |  | 5.5 | 32.7 | 38.8 | 32.1 | 32.3 | 31.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 23.3 |  |  |  | 23.3 | 35.2 | 20.7 | 22.5 | 24.8 | top |  |
| 5 | Drudge Boots (21532) | 28.0 |  |  |  | 28.0 | 33.1 | 30.2 | 26.7 | 28.7 | top |  |
| 6 | Stillwater Striders (278930) | 25.3 |  |  |  | 25.3 | 31.2 | 29.8 | 24.5 | 27.7 | top |  |
| 7 | Grovekeeper Sandals (280996) | 25.7 |  |  | 0.4 | 26.1 | 31.1 | 29.2 | 25.4 | 27.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 25.3 |  |  |  | 25.3 | 30.9 | 29.0 | 24.4 | 27.1 | top |  |
| 9 | Feralheart Treads (226803) | 26.0 |  |  | 0.7 | 26.7 | 30.7 | 27.9 | 26.0 | 26.0 | top, guide |  |
| 10 | Grovekeeper Stompers (281002) | 21.6 |  |  | 1.5 | 23.1 | 30.4 | 21.8 | 22.0 | 23.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Boots of Hidden Tracks (278503) | 24.2 |  |  |  | 24.2 | 29.4 | 29.0 | 24.1 | 26.7 | top |  |
| 12 | Grovewalker Treads (278211) | 20.3 |  |  |  | 20.3 | 28.7 | 21.9 | 20.5 | 23.0 | top |  |
| 13 | Ash Covered Boots (18716) | 23.1 |  |  |  | 23.1 | 27.0 | 27.2 | 21.8 | 21.7 | top, guide |  |
| 14 | Grovekeeper Sandals (273891) | 22.4 |  |  | 0.4 | 22.8 | 27.2 | 25.5 | 22.2 | 23.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Grovekeeper Stompers (273887) | 19.0 |  |  | 1.5 | 20.5 | 27.0 | 19.4 | 19.6 | 20.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Defiler's Leather Boots (20186) | 21.7 |  |  | 1.1 | 22.8 | 26.6 | 24.6 | 22.1 | 23.3 | top |  |
| 17 | Boots of Ferocity (22472) | 23.6 |  |  |  | 23.6 | 26.5 | 25.5 | 23.5 | 22.3 | top, guide |  |
| 18 | Defiler's Lizardhide Boots (20167) | 21.1 |  |  | 1.0 | 22.1 | 25.4 | 23.4 | 21.2 | 21.9 | top |  |
| 19 | Dawn Treaders (19052) | 20.9 |  |  |  | 20.9 | 24.9 | 22.9 | 20.3 | 21.7 | top |  |
| 20 | Shadowcraft Boots (16711) | 18.4 |  |  | 1.1 | 19.5 | 24.8 | 22.4 | 19.4 | 21.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Feralheart Walkers (226794) | 20.7 |  |  | 0.7 | 21.4 | 24.8 | 23.1 | 20.7 | 21.5 | top |  |
| 22 | Potent Treads (279906) | 22.9 |  |  |  | 22.9 | 24.7 | 23.7 | 22.6 | 20.1 | top |  |
| 23 | Cadaverous Walkers (14641) | 20.6 |  |  | 1.0 | 21.6 | 24.4 | 21.5 | 20.4 | 20.7 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 24 | Dunestalker's Boots (20715) | 19.9 |  |  |  | 19.9 | 23.9 | 22.8 | 19.7 | 21.3 | top |  |
| 25 | Coal Miner Boots (18043) | 21.5 |  |  |  | 21.5 | 23.6 | 21.8 | 20.9 | 19.4 | top |  |
| 27 | Mongoose Boots (18506) | 18.8 |  |  |  | 18.8 | 22.8 | 22.4 | 18.7 | 20.6 | top |  |
| 30 | Grovekeeper Boots (280967) | 20.0 |  |  |  | 20.0 | 22.2 | 20.4 | 18.6 | 18.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 49 | Defias Enforcer's Prowlers (287021) | 17.4 |  |  |  | 17.4 | 19.7 | 17.3 | 16.5 | 16.7 | unvalued: set not in the sim |  |
| 52 | Grovekeeper Boots (273895) | 17.6 |  |  |  | 17.6 | 19.5 | 18.0 | 16.4 | 16.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Feralheart Galoshes (226774) | 16.2 |  |  | 0.7 | 16.9 | 18.4 | 17.3 | 15.9 | 15.7 | set partner |  |
| 60 | Feralheart Sandals (226781) | 16.1 |  |  | 0.7 | 16.8 | 18.3 | 17.2 | 15.8 | 15.7 | set partner |  |
| 69 | Wildheart Boots (16715) | 14.6 |  |  | 1.1 | 15.7 | 17.0 | 16.0 | 14.8 | 14.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Sandals (16704) | 11.1 |  |  | 0.5 | 11.6 | 13.4 | 11.7 | 10.9 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | The Postmaster's Treads (13391) | 10.5 |  |  | 0.6 | 11.1 | 12.7 | 11.3 | 10.4 | 10.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 117 | Devout Sandals (16691) | 8.7 |  |  | 0.5 | 9.1 | 10.2 | 9.3 | 8.6 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 8.1 |  |  | 0.5 | 8.6 | 9.4 | 8.9 | 8.1 | 8.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Stormcloth Boots (10039) | 7.6 |  |  |  | 7.6 | 8.7 | 7.6 | 7.1 | 7.3 | unvalued: set not in the sim |  |

## finger (37 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 9.0 |  |  |  | 9.0 | 19.4 | 8.5 | 9.5 | 12.9 | top |  |
| 2 | Band of Fallen Ambition (280212) | 7.9 |  |  |  | 7.9 | 18.2 | 7.2 | 8.7 | 11.8 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 13.8 |  |  |  | 13.8 | 17.8 | 13.7 | 15.3 | 10.0 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 12.9 |  |  |  | 12.9 | 16.6 | 12.8 | 14.4 | 9.0 | top |  |
| 5 | Nordrassil's Ward (279518) | 14.6 |  |  |  | 14.6 | 16.5 | 15.2 | 14.9 | 12.7 | top, current |  |
| 6 | Warden's Signet of Ferocity (275981) | 9.0 |  |  |  | 9.0 | 16.0 | 7.0 | 8.9 | 10.6 | top |  |
| 7 | Ring of Root and Star (278506) | 11.0 |  |  |  | 11.0 | 15.3 | 10.3 | 12.3 | 7.9 | top |  |
| 8 | Tracker's Signet of Vigilance (275975) | 11.5 |  |  |  | 11.5 | 15.1 | 11.4 | 13.0 | 7.9 | top |  |
| 9 | The Uncertain Circle (278945) | 9.2 |  |  |  | 9.2 | 14.9 | 11.5 | 10.6 | 9.9 | top |  |
| 10 | Watcher's Signet of Ferocity (275976) | 8.0 |  |  |  | 8.0 | 14.8 | 6.1 | 8.0 | 9.6 | top |  |
| 11 | Don Julio's Band (19325) | 7.6 |  |  |  | 7.6 | 14.7 | 6.2 | 7.2 | 9.4 | top, guide |  |
| 12 | Ring of Last Light (278311) | 8.2 |  |  |  | 8.2 | 14.4 | 7.0 | 7.7 | 9.7 | top |  |
| 13 | Cutthroat's Signet (272408) | 6.7 |  |  |  | 6.7 | 14.2 | 7.2 | 7.2 | 10.0 | top, current |  |
| 14 | Tracker's Signet of Ferocity (275972) | 6.9 |  |  |  | 6.9 | 13.4 | 5.1 | 6.9 | 8.5 | top |  |
| 15 | Band of the Better Half (284716) | 8.5 |  |  |  | 8.5 | 13.2 | 7.2 | 9.7 | 6.1 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 9.5 |  |  |  | 9.5 | 12.8 | 9.3 | 11.0 | 6.1 | top |  |
| 17 | Initiate's Signet of Ferocity (275968) | 6.3 |  |  |  | 6.3 | 12.7 | 4.5 | 6.3 | 7.9 | top |  |
| 18 | Band of the Bound Wyrm (278395) | 4.7 |  |  |  | 4.7 | 12.1 | 2.6 | 4.9 | 6.7 | top |  |
| 19 | Signet of Darkhallow (278981) | 4.9 |  |  |  | 4.9 | 12.0 | 3.1 | 4.7 | 6.4 | top |  |
| 20 | Basaltus' Seal (278269) | 10.5 |  |  |  | 10.5 | 12.0 | 10.8 | 10.7 | 9.1 | top |  |
| 22 | Ring of Awareness (272409) | 10.9 |  |  |  | 10.9 | 11.8 | 11.6 | 11.6 | 8.8 | top, guide |  |
| 23 | Myrmidon's Signet (2246) | 8.4 |  |  |  | 8.4 | 11.1 | 9.1 | 8.2 | 9.3 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 10.0 |  |  |  | 10.0 | 11.0 | 10.4 | 10.4 | 8.3 | top, guide |  |
| 26 | Ezra's Seal of Authenticity (276396) | 8.9 |  |  |  | 8.9 | 10.5 | 9.7 | 8.3 | 7.5 | top |  |
| 27 | Drakeclaw Band of Eluding (10795, suffix 1769) | 7.3 |  |  |  | 7.3 | 8.8 | 10.5 | 6.8 | 5.9 | top |  |
| 30 | Band of Flesh (13373) | 7.5 |  |  |  | 7.5 | 9.6 | 7.7 | 7.2 | 7.9 | top, guide |  |
| 31 | Naglering (11669) | 8.2 | 0.4 |  |  | 8.6 | 9.5 | 9.1 | 8.7 | 7.4 | top, guide |  |
| 32 | Purified Loop (278927) | 8.5 |  |  |  | 8.5 | 9.5 | 9.2 | 8.8 | 7.1 | top |  |
| 33 | Ring of Binding (18813) | 7.8 |  |  |  | 7.8 | 9.5 | 8.3 | 8.1 | 4.9 | top |  |
| 34 | Ouroboros Ring (260216) | 7.6 |  |  |  | 7.6 | 9.3 | 7.4 | 7.1 | 7.5 | guide |  |
| 35 | Legionnaire's Band (19510) | 6.4 |  |  |  | 6.4 | 8.9 | 7.8 | 6.6 | 7.8 | top |  |
| 36 | Ring of Demonic Potency (18315) | 8.2 |  |  |  | 8.2 | 8.9 | 8.8 | 8.6 | 6.6 | top, guide |  |
| 40 | Innervating Band (18701) | 5.5 |  |  |  | 5.5 | 8.1 | 7.7 | 5.8 | 7.4 | top |  |
| 42 | Thrall's Resolve (12544) | 6.7 |  |  |  | 6.7 | 8.0 | 6.6 | 6.3 | 6.5 | guide |  |
| 50 | Ring of Protection (15855) | 6.4 |  |  |  | 6.4 | 7.7 | 6.4 | 5.9 | 6.2 | guide |  |
| 132 | The Postmaster's Seal (13392) | 1.9 |  |  | 0.6 | 2.5 | 3.1 | 2.5 | 2.4 | 2.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 10.4 |  |  |  | 10.4 | 10.9 | 11.3 | 11.1 | 8.0 | top | yes |
| 2 | Defender's Grip Stabilizer (272440) | 9.4 |  |  |  | 9.4 | 8.9 | 10.8 | 10.6 | 6.2 | top, guide |  |
| 3 | The Lion Horn of Stormwind (14557) | 5.8 | 3.9 |  |  | 9.7 | 9.4 | 10.5 | 10.4 | 7.7 | top, guide |  |
| 4 | Infernal Lasso (219345) | 0.0 | 10.2 |  |  | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | top, current |  |
| 5 | Frostwolf Insignia Rank 6 (17909) | 5.9 |  |  |  | 5.9 | 7.4 | 9.1 | 3.6 | 3.1 | top, guide: unmodelled use |  |
| 6 | The Hanging Thread (278939) | 7.0 |  |  |  | 7.0 | 8.7 | 7.2 | 5.8 | 7.2 | top |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | top, current |  |
| 8 | Cannonball Runner (13382) | 0.9 | 5.2 |  |  | 6.1 | 8.6 | 5.3 | 6.2 | 6.8 | top, guide | yes |
| 9 | Prism of Duality (278304) | 2.0 |  |  |  | 2.0 | 8.2 | 0.2 | 2.4 | 3.8 | top |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | top, current |  |
| 11 | Left Tusk of Umbrinoth (278990) | 1.9 |  |  |  | 1.9 | 7.5 | 0.2 | 2.2 | 3.5 | top |  |
| 12 | Adaptive Combat Assistant (272437) | 2.3 | 2.1 |  |  | 4.4 | 7.2 | 3.6 | 5.7 | 2.2 | top, guide |  |
| 13 | Smolderweb's Eye (13213) | 2.0 |  |  |  | 2.0 | 7.2 | 0.4 | 2.1 | 3.4 | top |  |
| 14 | Onyxia Blood Talisman (18406) | 6.0 |  |  |  | 6.0 | 5.8 | 6.4 | 6.4 | 3.8 | top |  |
| 15 | Rune of the Guard Captain (19120) | 2.2 |  |  |  | 2.2 | 6.0 | 1.0 | 2.4 | 3.2 | top |  |
| 16 | Demon's Blood (10779) | 4.5 |  |  |  | 4.5 | 4.7 | 5.5 | 4.0 | 3.7 | top |  |
| 17 | Shen'dralar Relic (277559) | 4.2 |  |  |  | 4.2 | 5.4 | 4.2 | 3.3 | 3.9 | top |  |
| 18 | Right Tusk of Umbrinoth (280573) | 2.3 |  |  |  | 2.3 | 5.1 | 1.4 | 3.5 | 0.0 | top |  |
| 19 | Relentless Raider's Seal (272060) | 3.9 |  |  |  | 3.9 | 5.1 | 3.9 | 3.3 | 3.8 | top |  |
| 20 | Fingerbreaker Stamp (276743) | 4.3 |  |  |  | 4.3 | 4.1 | 5.0 | 4.9 | 2.9 | top |  |
| 21 | Defiler's Talisman (20072) | 3.8 |  |  |  | 3.8 | 4.9 | 3.7 | 3.5 | 3.9 | top, guide: unmodelled use |  |
| 22 | Smotts' Compass (4130) | 2.9 |  |  |  | 2.9 | 3.7 | 4.6 | 1.8 | 1.5 | top |  |
| 23 | Mark of Tyranny (13966) | 2.9 |  |  |  | 2.9 | 3.7 | 4.6 | 1.8 | 1.5 | top, guide |  |
| 24 | Frostwolf Insignia Rank 3 (17906) | 2.9 |  |  |  | 2.9 | 3.7 | 4.6 | 1.8 | 1.5 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 4 (17907) | 2.9 |  |  |  | 2.9 | 3.7 | 4.6 | 1.8 | 1.5 | top, unvalued: unmodelled use |  |
| 26 | Frostwolf Insignia Rank 5 (17908) | 2.9 |  |  |  | 2.9 | 3.7 | 4.6 | 1.8 | 1.5 | top, unvalued: unmodelled use |  |
| 27 | Arena Grand Master (19024) | 2.9 |  |  |  | 2.9 | 3.7 | 4.6 | 1.8 | 1.5 | top, unvalued: unmodelled use |  |
| 28 | Defiler's Talisman (21115) | 3.1 |  |  |  | 3.1 | 4.1 | 3.0 | 2.9 | 3.2 | top, unvalued: unmodelled use |  |
| 29 | Darkspear Voodoo Seal (272061) | 3.1 |  |  |  | 3.1 | 4.0 | 3.0 | 2.9 | 3.2 | top |  |
| 30 | Force of Will (11810) | 2.9 | 0.4 |  |  | 3.2 | 3.1 | 3.7 | 3.6 | 2.3 | top, guide |  |
| 32 | Scalding Flamehoof (280074) | 2.7 |  |  |  | 2.7 | 3.6 | 3.2 | 2.7 | 3.1 | top |  |
| 33 | Heart of Wyrmthalak (22321) | 0.1 | 3.0 |  |  | 3.1 | 3.2 | 2.9 | 3.0 | 3.0 | top, guide |  |
| 34 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top, guide |  |
| 36 | Ultra-Flash Shadow Reflector (18639) | 2.2 |  |  |  | 2.2 | 2.7 | 3.0 | 1.0 | 2.3 | unvalued: unmodelled use |  |
| 43 | Mark of the Chosen (17774) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | guide |  |
| 47 | Vigilance Charm (18370) | 1.6 |  |  |  | 1.6 | 2.0 | 1.4 | 1.6 | 1.6 | guide |  |
| 48 | Bolt's Charged Eyeball (280032) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | guide |  |
| 49 | Smoking Heart of the Mountain (11811) | 1.2 |  |  |  | 1.2 | 1.5 | 1.3 | 0.5 | 1.2 | guide |  |
| 55 | Hand of Justice (11815) | 0.9 | 0.2 |  |  | 1.1 | 1.2 | 1.0 | 1.1 | 1.0 | guide |  |
| 62 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.9 | 0.6 | 0.4 | 0.6 | unvalued: unmodelled use |  |
| 64 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.2 | -0.2 | -0.1 | -0.0 | unvalued: unmodelled use |  |
| 68 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 76 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 77 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 109 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (66 of 922 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 3.5 | 41.9 |  |  | 45.5 | 46.6 | 45.9 | 45.6 | 46.0 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 23.6 |  |  |  | 23.6 | 28.1 | 26.2 | 23.5 | 22.5 | top, top two-hand, current | yes |
| 3 | Drazhuul, Harvester of Empires (278678) | 11.8 |  |  |  | 11.8 | 22.3 | 8.7 | 11.9 | 14.2 | top, top two-hand |  |
| 4 | Ancient Verdict (278991) | 18.6 |  |  |  | 18.6 | 22.0 | 18.5 | 18.2 | 17.0 | top, top two-hand |  |
| 5 | Tuskblade Halberd (280059) | 12.3 |  |  |  | 12.3 | 20.7 | 12.7 | 14.6 | 10.1 | top, top two-hand, guide |  |
| 6 | Unyielding Maul (18531) | 18.3 |  |  |  | 18.3 | 20.0 | 19.5 | 18.7 | 15.3 | top, top two-hand, guide |  |
| 7 | Worldspine Maul (278427) | 15.3 |  |  |  | 15.3 | 19.9 | 15.0 | 14.2 | 15.8 | top, top two-hand |  |
| 8 | Impervious Giant (11921) | 10.6 |  |  |  | 10.6 | 18.8 | 9.5 | 9.8 | 12.6 | top, top two-hand, guide |  |
| 9 | Sorlandris, Branch of a Thousand Shapes (278477) | 13.4 |  |  |  | 13.4 | 18.7 | 17.0 | 13.7 | 16.4 | top, top two-hand |  |
| 10 | Beastslayer's Trident (279910) | 7.4 |  |  |  | 7.4 | 18.6 | 8.9 | 8.6 | 12.9 | top, top two-hand |  |
| 11 | Ice Barbed Spear (19106) | 12.2 |  |  |  | 12.2 | 16.9 | 14.9 | 12.4 | 14.9 | top, top two-hand |  |
| 12 | Soulrip Staff (278229) | 12.4 |  |  |  | 12.4 | 16.8 | 13.2 | 10.9 | 13.0 | top, top two-hand |  |
| 13 | Legionite Glaive (250619) | 8.6 |  |  |  | 8.6 | 16.3 | 9.0 | 9.3 | 11.9 | top |  |
| 14 | Abysswalker Greathammer (280206) | 12.2 | 0.7 |  |  | 12.9 | 16.2 | 12.2 | 12.4 | 13.1 | top, top two-hand |  |
| 15 | Strataspike (278614) | 10.9 |  |  |  | 10.9 | 16.0 | 15.3 | 10.9 | 14.0 | top, top two-hand |  |
| 16 | Ironbark Staff (20220) | 12.1 |  |  |  | 12.1 | 15.9 | 13.0 | 10.6 | 12.4 | top |  |
| 17 | Lord Valthalak's Staff of Command (22335) | 8.6 |  |  |  | 8.6 | 15.7 | 7.2 | 8.3 | 10.0 | top |  |
| 18 | Nature's Cull (281588) | 12.6 |  |  |  | 12.6 | 15.7 | 12.2 | 11.8 | 12.6 | top, top two-hand |  |
| 19 | The Unstoppable Force (19323) | 11.7 |  |  |  | 11.7 | 15.6 | 11.9 | 10.4 | 12.3 | top, guide: unmodelled chance on hit |  |
| 20 | Headspike (10799) | 13.1 |  |  |  | 13.1 | 15.1 | 13.4 | 13.4 | 11.5 | top, top two-hand |  |
| 21 | Parallax (278671) | 10.5 |  |  |  | 10.5 | 15.0 | 11.1 | 8.6 | 11.7 | top |  |
| 22 | Fierce Mauler of the Champion (15266, suffix 990575) | 12.4 |  |  |  | 12.4 | 14.4 | 12.6 | 12.5 | 11.1 | top, top two-hand |  |
| 23 | Brutehammer of the Champion (15267, suffix 990575) | 12.4 |  |  |  | 12.4 | 14.4 | 12.6 | 12.5 | 11.1 | top, top two-hand |  |
| 24 | Hammer of Thundering Hooves (280018) | 10.9 |  |  |  | 10.9 | 14.2 | 10.7 | 10.1 | 11.3 | top |  |
| 25 | Greenhammer (279261) | 6.9 |  |  |  | 6.9 | 14.1 | 6.5 | 7.1 | 9.5 | top one-hand, guide |  |
| 26 | Gallowsbough (278664) | 10.5 |  |  |  | 10.5 | 14.1 | 11.3 | 9.2 | 10.7 | top |  |
| 27 | Thorium Poleaxe (250615) | 9.7 |  |  |  | 9.7 | 14.0 | 13.2 | 10.3 | 12.8 | top |  |
| 29 | Bear Poking Stick (274419) | 9.1 |  |  |  | 9.1 | 13.1 | 12.4 | 9.7 | 12.1 | top |  |
| 30 | Painbringer of the Champion (15265, suffix 990546) | 10.9 |  |  |  | 10.9 | 12.7 | 11.0 | 11.0 | 9.8 | top |  |
| 31 | Stormwraith's Talon (278220) | 7.6 |  |  |  | 7.6 | 12.6 | 7.8 | 8.6 | 6.4 | top one-hand |  |
| 35 | Backbreaker of the Champion (15264, suffix 990516) | 10.6 |  |  |  | 10.6 | 12.3 | 10.7 | 10.7 | 9.5 | top |  |
| 36 | Secare'alas, Edge of Shattering Skies (278461) | 4.7 | 0.1 |  |  | 4.8 | 12.2 | 2.7 | 5.0 | 6.8 | top one-hand |  |
| 44 | Dream's Divide (279513) | 5.2 |  |  |  | 5.2 | 11.4 | 3.7 | 5.2 | 6.7 | top one-hand |  |
| 48 | Mastersmith's Hammer (18048) | 4.8 |  |  |  | 4.8 | 10.9 | 3.2 | 4.9 | 6.4 | top one-hand |  |
| 58 | Bandalar's Grasp (278209) | 3.8 |  |  |  | 3.8 | 9.9 | 2.0 | 3.9 | 5.4 | top one-hand |  |
| 60 | Flame Wrath (11809) | 7.0 | 0.7 |  |  | 7.7 | 9.6 | 7.3 | 7.3 | 7.8 | guide |  |
| 69 | Shadowblade (2163) | 2.6 | 0.1 |  |  | 2.7 | 8.4 | 1.9 | 3.1 | 4.8 | top one-hand |  |
| 71 | Spire of the Stoneshaper (12532) | 6.5 |  |  |  | 6.5 | 8.4 | 6.6 | 6.0 | 6.5 | unvalued: unmodelled use |  |
| 75 | Might of Hakkar (10838) | 4.3 |  |  |  | 4.3 | 7.9 | 3.4 | 4.2 | 5.1 | top one-hand |  |
| 80 | Deceit (228162) | 5.8 |  |  |  | 5.8 | 7.3 | 7.3 | 4.4 | 4.5 | top one-hand |  |
| 81 | Timeworn Mace (18376) | 5.8 |  |  |  | 5.8 | 7.2 | 5.6 | 5.4 | 5.8 | top one-hand |  |
| 82 | Scarlet Kris (5267) | 4.9 |  |  |  | 4.9 | 7.0 | 6.4 | 5.0 | 6.2 | top one-hand |  |
| 87 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 5.8 |  |  |  | 5.8 | 6.7 | 5.9 | 5.9 | 5.1 | top one-hand |  |
| 88 | Bloodfist (11744) | 2.8 | 3.2 |  |  | 5.9 | 6.6 | 5.8 | 5.8 | 6.0 | top one-hand |  |
| 90 | Edge of Obsession (278670) | 4.4 |  |  |  | 4.4 | 6.6 | 6.5 | 4.7 | 6.2 | top one-hand |  |
| 93 | Hammer of the Vesper (18683) | 5.1 |  |  |  | 5.1 | 6.4 | 4.8 | 4.8 | 5.1 | top one-hand |  |
| 94 | Tunnelweb Pincer (280085) | 4.5 |  |  |  | 4.5 | 6.4 | 5.6 | 4.3 | 5.5 | top one-hand |  |
| 97 | Willey's Back Scratcher (22404) | 4.9 |  |  |  | 4.9 | 6.3 | 4.7 | 4.7 | 5.0 | top one-hand |  |
| 103 | Scout's Blade (19542) | 3.9 |  |  |  | 3.9 | 5.9 | 5.8 | 4.2 | 5.5 | top one-hand |  |
| 104 | Bagh Nakh (250618) | 3.9 |  |  |  | 3.9 | 5.9 | 5.8 | 4.2 | 5.5 | top one-hand |  |
| 133 | Fist of Stone (17733) | 3.4 |  |  |  | 3.4 | 4.4 | 3.3 | 3.2 | 3.6 | unvalued: unmodelled chance on hit |  |
| 148 | Enchanted Azsharite Felbane Staff (10698) | 3.0 |  |  |  | 3.0 | 3.5 | 2.6 | 2.9 | 2.9 | unvalued: unmodelled use |  |
| 160 | Hammer of the Titans (12796) | 2.5 |  |  |  | 2.5 | 3.0 | 2.1 | 2.4 | 2.4 | unvalued: unmodelled chance on hit |  |
| 196 | Fist of the Damned (10804) | 1.4 |  |  |  | 1.4 | 1.4 | 1.7 | 1.6 | 1.0 | unvalued: unmodelled chance on hit |  |
| 198 | Enchanted Azsharite Felbane Dagger (10697) | 1.3 |  |  |  | 1.3 | 1.6 | 1.2 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 208 | Fist of Stone (17943) | 0.9 |  |  |  | 0.9 | 1.1 | 1.0 | 0.9 | 0.9 | unvalued: unmodelled chance on hit |  |
| 216 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | set partner |  |
| 234 | Smoldering Claw (12243) | 0.1 |  |  |  | 0.1 | 0.1 | -0.1 | -0.0 | -0.0 | unvalued: unmodelled chance on hit |  |
| 237 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 238 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 240 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 2.9 |  |  |  | 2.9 | 8.3 | 1.5 | 2.4 | 4.3 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 5.4 |  |  |  | 5.4 | 7.7 | 7.0 | 5.5 | 6.9 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 5.4 |  |  |  | 5.4 | 7.7 | 7.0 | 5.5 | 6.9 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 5.4 |  |  |  | 5.4 | 7.7 | 7.0 | 5.5 | 6.9 | top |  |
| 5 | Tome of Knowledge (13385) | 5.4 |  |  |  | 5.4 | 7.3 | 6.5 | 5.4 | 6.3 | top |  |
| 6 | Elegant Scepter of the Monkey (15940, suffix 611) | 4.9 |  |  |  | 4.9 | 7.0 | 6.4 | 5.0 | 6.2 | top |  |
| 7 | Bonecaster's Star of the Monkey (15986, suffix 611) | 4.9 |  |  |  | 4.9 | 7.0 | 6.4 | 5.0 | 6.2 | top |  |
| 8 | Astral Orb of the Monkey (15987, suffix 611) | 4.9 |  |  |  | 4.9 | 7.0 | 6.4 | 5.0 | 6.2 | top |  |
| 9 | Resplendent Orb of the Monkey (15988, suffix 611) | 4.9 |  |  |  | 4.9 | 7.0 | 6.4 | 5.0 | 6.2 | top |  |
| 10 | Tome of the Darkspear Prophecy (272087) | 5.4 |  |  |  | 5.4 | 7.0 | 5.4 | 5.0 | 5.5 | top |  |
| 11 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 4.4 |  |  |  | 4.4 | 6.3 | 5.7 | 4.5 | 5.6 | top |  |
| 12 | Duskwoven Branch of the Monkey (15936, suffix 608) | 4.4 |  |  |  | 4.4 | 6.3 | 5.7 | 4.5 | 5.6 | top |  |
| 13 | Mystical Orb of the Monkey (15938, suffix 608) | 4.4 |  |  |  | 4.4 | 6.3 | 5.7 | 4.5 | 5.6 | top |  |
| 14 | Councillor's Scepter of the Monkey (15939, suffix 608) | 4.4 |  |  |  | 4.4 | 6.3 | 5.7 | 4.5 | 5.6 | top |  |
| 15 | Opulent Scepter of the Monkey (15984, suffix 608) | 4.4 |  |  |  | 4.4 | 6.3 | 5.7 | 4.5 | 5.6 | top |  |
| 16 | Arachnidian Branch of the Monkey (15985, suffix 608) | 4.4 |  |  |  | 4.4 | 6.3 | 5.7 | 4.5 | 5.6 | top |  |
| 17 | Despair's End (278405) | 4.9 |  |  |  | 4.9 | 6.3 | 4.9 | 4.5 | 4.9 | top |  |
| 18 | Scepter of Interminable Focus (22329) | 2.7 |  |  |  | 2.7 | 6.1 | 2.4 | 2.3 | 3.6 | top |  |
| 19 | Cloud Stone (17737) | 1.6 |  |  |  | 1.6 | 5.9 | 0.6 | 1.8 | 2.3 | top |  |
| 20 | Tome of the Darkspear Prophecy (272088) | 4.5 |  |  |  | 4.5 | 5.8 | 4.4 | 4.1 | 4.5 | top |  |
| 21 | Brightly Glowing Stone (18523) | 4.4 |  |  |  | 4.4 | 5.7 | 4.3 | 4.1 | 4.5 | top |  |
| 22 | Gossamer Rod of the Monkey (7557, suffix 605) | 3.9 |  |  |  | 3.9 | 5.6 | 5.1 | 4.0 | 5.0 | top |  |
| 23 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 3.9 |  |  |  | 3.9 | 5.6 | 5.1 | 4.0 | 5.0 | top |  |
| 24 | Gaea's Scepter of the Monkey (15983, suffix 605) | 3.9 |  |  |  | 3.9 | 5.6 | 5.1 | 4.0 | 5.0 | top |  |
| 25 | Faintly Glowing Orb (279912) | 4.1 |  |  |  | 4.1 | 5.3 | 4.0 | 3.8 | 4.2 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 3.1 |  |  |  | 3.1 | 4.1 | 3.0 | 2.9 | 3.2 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -2.6 |  |  |  | -2.6 | -4.4 | -4.8 | -3.1 | -4.5 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top, current |  |
| 2 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of the Ursine Twins (279251) | 0.0 | -0.7 |  |  | -0.7 | -0.7 | -0.7 | -0.7 | -0.7 | top, guide |  |

