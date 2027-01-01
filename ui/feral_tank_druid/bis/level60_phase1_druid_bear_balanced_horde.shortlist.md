# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `957c93cd8d627a2b4048`, in 3m1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 411.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 4.1531, Crit 1.1275, Hit 1.0515, MeleeHaste 1.0290, Defense 0.7820, Stamina 0.3796
- below 8% hit: Hit 3.8003, Dodge 2.5117, Crit 2.0581, Defense 0.7561, Stamina 0.3505, Expertise 0.3073
- above 8% hit: Dodge 4.5870, Crit 1.9588, MeleeHaste 1.1326, Defense 0.8018, Stamina 0.3413, Agility 0.2913
- below 440 Defense: Dodge 4.6882, Expertise 1.9456, Defense 0.9775, Hit 0.8806, Crit 0.8436, MeleeHaste 0.4660
- above 440 Defense: Crit 1.5788, Dodge 1.5156, Hit 0.7712, Expertise 0.5084, MeleeHaste 0.3986, Defense 0.3851

## head (38 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 43.0 |  |  | 5.2 | 48.2 | 45.1 | 47.8 | 49.5 | 37.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Roostkeeper's Visage (278273) | 41.4 |  |  |  | 41.4 | 40.4 | 40.2 | 43.9 | 33.5 | top |  |
| 3 | Mask of the Dreadmother (278936) | 39.9 |  |  |  | 39.9 | 39.5 | 41.0 | 43.0 | 32.2 | top |  |
| 4 | Feralheart Faceguard (226801) | 35.5 |  |  | 0.9 | 36.4 | 35.9 | 36.7 | 37.7 | 30.9 | top, guide |  |
| 5 | Hood of Fractured Halls (278972) | 31.6 |  |  |  | 31.6 | 37.0 | 32.6 | 34.0 | 28.0 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 31.9 |  |  |  | 31.9 | 34.7 | 35.4 | 36.2 | 30.1 | top |  |
| 7 | Outlaw's Collar (279253) | 32.7 |  |  |  | 32.7 | 34.0 | 36.0 | 34.6 | 29.6 | top, guide |  |
| 8 | Mask of Festering Madness (278237) | 29.9 |  |  |  | 29.9 | 34.0 | 32.5 | 33.5 | 26.4 | top |  |
| 9 | Warbear Helm (252485) | 32.2 |  |  |  | 32.2 | 32.1 | 33.0 | 33.4 | 28.6 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 30.8 |  |  | 0.3 | 31.1 | 31.4 | 32.5 | 32.6 | 27.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Mask of the Unforgiven (13404) | 26.4 |  |  |  | 26.4 | 31.8 | 25.4 | 26.0 | 21.3 | top, guide |  |
| 12 | Feralheart Cap (226792) | 27.2 |  |  | 0.9 | 28.1 | 29.5 | 30.7 | 29.8 | 25.8 | top |  |
| 13 | Bone Ring Helm (14539) | 30.4 |  |  |  | 30.4 | 29.4 | 30.1 | 30.6 | 25.3 | top, guide |  |
| 14 | Starsong Circlet (278457) | 27.2 |  |  |  | 27.2 | 30.6 | 25.2 | 25.5 | 22.9 | top |  |
| 15 | Grovekeeper Cowl (280998) | 28.2 |  |  | 0.6 | 28.8 | 30.1 | 27.2 | 27.1 | 24.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Cap (16707) | 25.4 |  |  | 1.1 | 26.6 | 27.1 | 28.9 | 29.2 | 23.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Shapeshifter's Helm (270117) | 25.4 |  |  |  | 25.4 | 25.6 | 27.9 | 29.2 | 20.3 | top |  |
| 18 | Stormrage Cover (16900) | 28.4 |  |  |  | 28.4 | 26.5 | 27.4 | 26.7 | 24.1 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Ghostshroud (11925) | 25.1 |  |  |  | 25.1 | 25.4 | 27.3 | 27.6 | 22.3 | top |  |
| 20 | Tattered Leather Hood (18698) | 25.2 |  |  |  | 25.2 | 27.4 | 25.1 | 25.6 | 21.9 | top, guide |  |
| 21 | Supreme Crown of the Champion (15439, suffix 990575) | 27.2 |  |  |  | 27.2 | 26.2 | 26.4 | 27.2 | 21.9 | top |  |
| 22 | Eye of Rend (12587) | 25.2 |  |  |  | 25.2 | 27.2 | 25.3 | 23.6 | 22.9 | top |  |
| 23 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 27.0 |  |  |  | 27.0 | 26.0 | 26.2 | 27.1 | 21.7 | top |  |
| 24 | Cowl of Winter's Grace (278313) | 27.0 |  |  |  | 27.0 | 26.6 | 27.0 | 25.3 | 23.8 | top |  |
| 25 | Mighty Helmet of the Champion (10150, suffix 990575) | 26.9 |  |  |  | 26.9 | 25.9 | 26.1 | 26.9 | 21.6 | top |  |
| 26 | Grand Crown of the Champion (15193, suffix 990575) | 26.9 |  |  |  | 26.9 | 25.9 | 26.1 | 26.9 | 21.6 | top |  |
| 29 | Horns of Varrox (280076) | 26.4 |  |  |  | 26.4 | 25.2 | 25.3 | 25.0 | 22.9 | top |  |
| 31 | Grovekeeper Cover (280977) | 26.0 |  |  |  | 26.0 | 24.6 | 25.3 | 24.6 | 22.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Feralheart Headdress (226786) | 22.6 |  |  | 0.9 | 23.5 | 23.3 | 23.8 | 22.1 | 20.9 | set partner |  |
| 37 | Feralheart Cowl (226773) | 22.2 |  |  | 0.9 | 23.1 | 22.9 | 23.4 | 21.8 | 20.6 | set partner |  |
| 39 | Defias Enforcer's Mask (287019) | 21.8 |  |  |  | 21.8 | 21.6 | 20.9 | 22.9 | 19.7 | guide: set not in the sim |  |
| 54 | Wildheart Cowl (16720) | 19.0 |  |  | 1.1 | 20.1 | 19.4 | 19.8 | 19.3 | 17.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mask (16698) | 13.0 |  |  | 0.9 | 13.9 | 13.2 | 13.3 | 13.2 | 12.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 12.2 |  |  | 0.9 | 13.1 | 12.4 | 12.7 | 12.4 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 11.1 |  |  | 0.9 | 12.0 | 11.4 | 11.7 | 11.4 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 11.0 |  |  | 0.2 | 11.2 | 10.6 | 10.8 | 10.6 | 9.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 6.5 |  |  |  | 6.5 | 6.2 | 6.5 | 6.2 | 5.5 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 15.9 |  |  |  | 15.9 | 13.8 | 15.7 | 16.9 | 10.4 | top |  |
| 2 | Great Bear's Mark (278323) | 11.3 |  |  |  | 11.3 | 11.5 | 10.7 | 14.0 | 9.3 | top |  |
| 3 | Talisman of Evasion (13177) | 9.9 |  |  |  | 9.9 | 8.7 | 11.8 | 13.2 | 5.0 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 7.5 |  |  |  | 7.5 | 12.4 | 7.7 | 9.2 | 6.6 | top, current |  |
| 5 | Medallion of Grand Marshal Morris (13091) | 10.5 |  |  |  | 10.5 | 10.0 | 10.4 | 12.2 | 6.2 | top, guide |  |
| 6 | Horn of Ve'han (275736) | 9.1 |  |  |  | 9.1 | 12.2 | 7.8 | 9.6 | 6.2 | top, guide |  |
| 7 | Evil Eye Pendant (18381) | 7.5 |  |  |  | 7.5 | 8.4 | 10.0 | 11.7 | 4.8 | top, guide |  |
| 8 | Amulet of the Darkmoon (19491) | 7.5 |  |  |  | 7.5 | 8.9 | 10.1 | 10.9 | 7.3 | top, guide |  |
| 9 | Verek's Collar (11755) | 9.9 |  |  |  | 9.9 | 8.2 | 10.1 | 10.8 | 5.8 | top |  |
| 10 | Onyxia Tooth Pendant (18404) | 6.0 |  |  |  | 6.0 | 10.1 | 6.7 | 6.8 | 5.8 | top |  |
| 11 | Locket of Forbidden Love (279498) | 6.6 |  |  |  | 6.6 | 8.9 | 9.1 | 9.9 | 7.6 | top |  |
| 12 | Gorget of Remorse (278475) | 7.8 |  |  |  | 7.8 | 9.7 | 6.7 | 9.7 | 7.8 | top |  |
| 13 | Mark of Captivity (287024) | 8.9 |  |  |  | 8.9 | 8.7 | 8.6 | 9.6 | 6.5 | top |  |
| 14 | Skywarden Pendant (278298) | 5.6 |  |  |  | 5.6 | 9.6 | 7.1 | 7.6 | 5.4 | top |  |
| 15 | Artifact Seeker's Pendant (277202) | 7.5 |  |  |  | 7.5 | 7.9 | 8.2 | 8.7 | 7.0 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 6.0 |  |  |  | 6.0 | 8.3 | 4.7 | 5.5 | 5.0 | top |  |
| 17 | Scout's Medallion (19534) | 5.8 |  |  |  | 5.8 | 6.6 | 7.8 | 8.3 | 5.5 | top |  |
| 18 | Whisperchain Amulet (278453) | 8.1 |  |  |  | 8.1 | 8.2 | 8.2 | 7.1 | 7.3 | top |  |
| 19 | Prismatic Pendant of the Champion (12048, suffix 990417) | 7.8 |  |  |  | 7.8 | 7.5 | 7.3 | 8.1 | 6.0 | top |  |
| 19 | Prismatic Pendant of the Defender (12048, suffix 990423) | 7.7 |  |  |  | 7.7 | 7.2 | 7.3 | 8.2 | 5.5 | top |  |
| 20 | Riptide Pendant (278933) | 7.0 |  |  |  | 7.0 | 8.1 | 7.3 | 6.5 | 7.1 | top |  |
| 21 | Eskhandar's Collar (18205) | 6.9 |  |  | 0.2 | 7.2 | 8.0 | 7.5 | 6.5 | 7.0 | top |  |
| 22 | Beads of Ogre Might (22150) | 5.0 |  |  |  | 5.0 | 7.8 | 4.0 | 4.8 | 4.5 | top, guide |  |
| 23 | Vermilion Necklace of the Defender (12027, suffix 990424) | 7.3 |  |  |  | 7.3 | 6.9 | 7.0 | 7.8 | 5.2 | top |  |
| 24 | Granite Necklace of the Defender (12036, suffix 990424) | 7.3 |  |  |  | 7.3 | 6.9 | 7.0 | 7.8 | 5.2 | top |  |
| 25 | Jungle Necklace of the Defender (12046, suffix 990424) | 7.3 |  |  |  | 7.3 | 6.9 | 7.0 | 7.8 | 5.2 | top |  |
| 27 | Obsidian Pendant of the Defender (12035, suffix 990244) | 6.9 |  |  |  | 6.9 | 6.5 | 6.6 | 7.4 | 4.8 | top |  |
| 34 | Abyssal War Beads (20695) | 6.8 |  |  |  | 6.8 | 6.6 | 6.2 | 6.5 | 6.1 | top |  |
| 35 | Conqueror's Medallion (12059) | 6.1 |  |  |  | 6.1 | 6.4 | 6.3 | 6.8 | 5.7 | top |  |
| 38 | Frostwolf Legionnaire's Pendant (19095) | 6.7 |  |  |  | 6.7 | 6.5 | 6.0 | 6.3 | 6.0 | top |  |
| 40 | Shockseed Amulet (278546) | 6.0 |  |  |  | 6.0 | 6.4 | 6.3 | 5.3 | 5.7 | top |  |
| 71 | Lei of Lilies (1315) | 3.8 |  |  |  | 3.8 | 3.5 | 3.4 | 3.5 | 3.3 | unvalued: unmodelled use |  |

## shoulder (38 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 35.6 |  |  | 5.2 | 40.8 | 40.3 | 41.6 | 43.0 | 34.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 35.8 |  |  |  | 35.8 | 35.2 | 36.6 | 38.6 | 28.1 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 31.1 |  |  | 5.2 | 36.2 | 35.6 | 36.6 | 37.9 | 30.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 34.6 |  |  |  | 34.6 | 34.0 | 33.6 | 37.5 | 28.3 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 28.6 |  |  | 1.1 | 29.8 | 30.1 | 31.6 | 31.9 | 26.4 | top, guide |  |
| 6 | Feralheart Pauldrons (226798) | 28.6 |  |  | 0.9 | 29.5 | 29.1 | 29.9 | 30.9 | 24.4 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 27.8 |  |  | 1.1 | 28.9 | 28.9 | 29.9 | 30.0 | 25.6 | top |  |
| 8 | Darkspear Pauldrons (272105) | 24.4 |  |  |  | 24.4 | 26.4 | 29.1 | 28.3 | 22.4 | top, guide |  |
| 9 | Grovekeeper Mantle (280993) | 27.9 |  |  | 0.3 | 28.2 | 28.1 | 28.9 | 28.9 | 24.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Twin Fang Mantle (278660) | 26.6 |  |  |  | 26.6 | 28.4 | 27.7 | 28.1 | 23.6 | top |  |
| 11 | Spaulders of Lost Paths (278421) | 25.1 |  |  |  | 25.1 | 28.1 | 26.6 | 27.2 | 21.9 | top |  |
| 12 | Grovekeeper Mantle (273890) | 24.3 |  |  | 0.3 | 24.6 | 24.4 | 25.1 | 25.1 | 21.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Golden Mantle of the Dawn (19058) | 23.9 |  |  |  | 23.9 | 23.9 | 24.8 | 24.9 | 21.1 | top |  |
| 14 | Shadowcraft Spaulders (16708) | 19.6 |  |  | 1.1 | 20.8 | 22.1 | 23.8 | 24.1 | 18.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Wyrmtongue Shoulders (13358) | 20.4 |  |  |  | 20.4 | 21.2 | 23.6 | 23.9 | 18.1 | top |  |
| 16 | Feralheart Epaulets (226790) | 21.3 |  |  | 0.9 | 22.2 | 22.7 | 23.6 | 23.1 | 19.9 | top |  |
| 17 | Stormshroud Shoulders (15058) | 22.8 |  |  | 0.1 | 22.9 | 21.2 | 23.6 | 22.1 | 18.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 18 | Truestrike Shoulders (12927) | 19.9 |  |  |  | 19.9 | 23.5 | 18.4 | 18.9 | 17.1 | top, guide |  |
| 19 | Grovekeeper Shoulderpads (280999) | 22.4 |  |  | 0.6 | 23.0 | 21.6 | 22.6 | 21.8 | 19.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Sunken Spaulders (278442) | 22.6 |  |  |  | 22.6 | 22.4 | 22.9 | 21.2 | 20.0 | top |  |
| 21 | Mantle of Malignant Ascension (279482) | 22.2 |  |  |  | 22.2 | 22.1 | 22.6 | 20.9 | 19.6 | top |  |
| 22 | Grovekeeper Pauldrons (280976) | 22.6 |  |  |  | 22.6 | 21.4 | 22.1 | 21.4 | 19.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Auroral Epaulets (278607) | 17.4 |  |  |  | 17.4 | 22.6 | 15.8 | 16.4 | 14.6 | top |  |
| 24 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 22.2 |  |  |  | 22.2 | 21.4 | 21.7 | 22.1 | 18.1 | top |  |
| 25 | Supreme Shoulders of the Champion (15441, suffix 990458) | 22.2 |  |  |  | 22.2 | 21.4 | 21.7 | 22.1 | 18.1 | top |  |
| 26 | Death's Clutch (14503) | 20.4 |  |  |  | 20.4 | 22.2 | 21.1 | 21.4 | 17.9 | top |  |
| 27 | Spaulders of the Unseen (13116) | 18.9 |  |  |  | 18.9 | 19.6 | 22.1 | 22.2 | 16.8 | top |  |
| 29 | Feralheart Spaulders (226778) | 19.2 |  |  | 0.9 | 20.1 | 21.9 | 18.9 | 19.0 | 17.2 | set partner |  |
| 30 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 21.3 |  |  |  | 21.3 | 20.1 | 20.4 | 20.1 | 18.2 | top, guide |  |
| 39 | Grovekeeper Shoulderpads (273886) | 19.7 |  |  | 0.6 | 20.2 | 18.9 | 19.9 | 19.1 | 17.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Pauldrons (273894) | 19.9 |  |  |  | 19.9 | 18.8 | 19.4 | 18.8 | 17.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Feralheart Mantle (226785) | 18.5 |  |  | 0.9 | 19.4 | 18.4 | 18.9 | 18.4 | 16.8 | set partner |  |
| 49 | Defias Enforcer's Shoulderpads (276741) | 18.9 |  |  |  | 18.9 | 18.8 | 18.7 | 17.9 | 16.8 | unvalued: set not in the sim |  |
| 55 | Wildheart Spaulders (16718) | 16.4 |  |  | 1.1 | 17.6 | 16.8 | 17.3 | 16.8 | 15.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 11.9 |  |  | 0.9 | 12.8 | 12.1 | 12.2 | 12.1 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Mantle (16689) | 8.8 |  |  | 0.9 | 9.8 | 9.3 | 9.6 | 9.3 | 8.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Mantle (16695) | 8.1 |  |  | 0.9 | 9.0 | 8.6 | 8.8 | 8.6 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 6.0 |  |  |  | 6.0 | 5.7 | 6.0 | 5.7 | 5.0 | unvalued: set not in the sim |  |

## back (27 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 18.4 |  |  |  | 18.4 | 20.4 | 16.8 | 18.2 | 14.7 | top, current |  |
| 2 | Cloak of the Verdant Conclave (278446) | 15.8 |  |  |  | 15.8 | 16.1 | 15.4 | 20.1 | 12.8 | top |  |
| 3 | Shifting Cloak (18511) | 14.3 |  |  |  | 14.3 | 13.6 | 17.2 | 17.7 | 10.8 | top |  |
| 4 | Cloak of the Unerring (278412) | 14.1 |  |  |  | 14.1 | 17.1 | 13.8 | 14.7 | 12.6 | top |  |
| 5 | Omenfur Pelt (278962) | 12.7 |  |  |  | 12.7 | 17.1 | 14.2 | 15.3 | 11.3 | top, guide |  |
| 6 | Redoubt Cloak (18495) | 15.8 |  |  |  | 15.8 | 14.9 | 15.3 | 16.6 | 11.6 | top, guide |  |
| 7 | Eskhandar's Pelt (18204) | 12.0 |  |  | 0.2 | 12.2 | 15.6 | 11.8 | 11.3 | 11.2 | top |  |
| 8 | Stalwart Cloak (272415) | 13.2 |  |  |  | 13.2 | 15.2 | 11.7 | 12.3 | 11.2 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 12.5 |  |  |  | 12.5 | 13.1 | 13.7 | 14.1 | 11.3 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 13.1 |  |  |  | 13.1 | 13.2 | 13.7 | 13.9 | 11.6 | top, guide |  |
| 11 | Drape of the Black Thorn (278215) | 13.2 |  |  |  | 13.2 | 13.8 | 13.3 | 12.3 | 12.2 | top |  |
| 12 | Bloodmoon Cloak (12967) | 13.6 |  |  |  | 13.6 | 12.7 | 12.9 | 13.4 | 10.8 | top |  |
| 13 | Cloak of Warding (18413) | 12.8 |  |  |  | 12.8 | 12.3 | 12.6 | 13.4 | 9.4 | top, guide |  |
| 14 | Phantom Commander Cloak (278259) | 8.9 |  |  |  | 8.9 | 10.6 | 12.6 | 13.1 | 8.4 | top |  |
| 15 | Howler's Furs (272414) | 10.3 |  |  |  | 10.3 | 13.0 | 9.2 | 9.8 | 9.1 | top, guide |  |
| 16 | Astral Veil (278539) | 10.3 |  |  |  | 10.3 | 12.8 | 9.1 | 9.6 | 8.7 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 10.2 |  |  |  | 10.2 | 10.9 | 12.3 | 12.8 | 9.2 | top |  |
| 18 | Predator's Shroud (287044) | 11.6 |  |  |  | 11.6 | 11.8 | 12.4 | 12.7 | 10.3 | top |  |
| 19 | Fel Cape (279269) | 12.3 |  |  |  | 12.3 | 12.6 | 12.6 | 11.3 | 11.2 | top |  |
| 20 | Pale Moon Cloak (18734) | 12.5 |  |  |  | 12.5 | 12.6 | 11.6 | 11.7 | 10.7 | top |  |
| 21 | The Emperor's New Cape (11930) | 11.6 |  |  |  | 11.6 | 11.5 | 12.2 | 12.4 | 10.2 | top |  |
| 22 | Deathguard's Cloak (20068) | 11.8 |  |  |  | 11.8 | 12.1 | 12.1 | 12.3 | 10.7 | top |  |
| 23 | Chromatic Cloak (18509) | 12.1 |  |  |  | 12.1 | 12.1 | 12.1 | 11.1 | 10.7 | top |  |
| 24 | Phantasmal Cloak (18689) | 12.0 |  |  |  | 12.0 | 11.7 | 11.3 | 11.4 | 10.6 | top |  |
| 25 | Master's Cloak of the Defender (10249, suffix 990424) | 11.3 |  |  |  | 11.3 | 10.7 | 10.9 | 11.6 | 8.6 | top |  |
| 26 | Adventurer's Cape of the Defender (10258, suffix 990424) | 11.3 |  |  |  | 11.3 | 10.7 | 10.9 | 11.6 | 8.6 | top |  |
| 30 | Drape of the Black March (278917) | 10.4 |  |  |  | 10.4 | 11.3 | 11.3 | 9.4 | 9.8 | top |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 43.9 |  |  | 5.2 | 49.0 | 48.4 | 50.0 | 51.2 | 41.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 45.3 |  |  |  | 45.3 | 45.2 | 46.5 | 48.6 | 36.5 | top |  |
| 3 | Feralheart Armor (226804) | 40.9 |  |  | 0.9 | 41.8 | 41.2 | 42.2 | 43.3 | 35.2 | top, guide |  |
| 4 | Tunic of the Restless (278449) | 36.6 |  |  |  | 36.6 | 40.5 | 39.6 | 40.5 | 31.9 | top |  |
| 5 | Grovekeeper Leathers (280994) | 36.8 |  |  | 0.3 | 37.0 | 37.5 | 39.5 | 39.6 | 32.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Vest of the Lightless Sky (278509) | 34.0 |  |  |  | 34.0 | 38.7 | 36.5 | 35.5 | 30.9 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 34.1 |  |  |  | 34.1 | 38.0 | 37.0 | 38.1 | 30.4 | top |  |
| 8 | Scarletfang Vest (278935) | 28.0 |  |  |  | 28.0 | 35.9 | 32.5 | 36.2 | 25.5 | top |  |
| 9 | Songbird Blouse (13378) | 33.9 |  |  |  | 33.9 | 33.4 | 34.6 | 35.8 | 27.6 | top, guide |  |
| 10 | Grovekeeper Vest (281000) | 32.3 |  |  | 0.6 | 32.9 | 34.8 | 31.1 | 31.1 | 28.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Feralheart Tunic (226795) | 30.6 |  |  | 0.9 | 31.4 | 32.6 | 33.9 | 32.8 | 28.5 | top |  |
| 12 | Dawn Armor (252483) | 26.3 |  |  |  | 26.3 | 31.9 | 32.2 | 32.0 | 24.1 | top |  |
| 13 | Shadowcraft Tunic (16721) | 27.3 |  |  | 1.1 | 28.4 | 31.4 | 31.4 | 32.1 | 25.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Demonhide Harness (278608) | 31.9 |  |  |  | 31.9 | 31.2 | 31.9 | 30.0 | 28.0 | top |  |
| 15 | Hyena Hide Jerkin (18478) | 28.2 |  |  |  | 28.2 | 28.1 | 30.2 | 31.4 | 22.6 | top |  |
| 16 | Grovekeeper Chestguard (280974) | 31.3 |  |  |  | 31.3 | 29.6 | 30.5 | 29.6 | 26.8 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 31.1 |  |  |  | 31.1 | 29.9 | 30.3 | 31.0 | 25.2 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 31.1 |  |  |  | 31.1 | 29.9 | 30.3 | 31.0 | 25.2 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 30.4 |  |  |  | 30.4 | 29.2 | 29.6 | 30.3 | 24.6 | top |  |
| 20 | Timbermaw Tunic (252484) | 26.9 |  |  |  | 26.9 | 29.1 | 30.2 | 29.2 | 24.8 | top, guide |  |
| 21 | Nightshade Tunic of the Champion (10220, suffix 990575) | 30.1 |  |  |  | 30.1 | 28.9 | 29.4 | 30.0 | 24.4 | top |  |
| 22 | Grand Breastplate of the Champion (15195, suffix 990575) | 29.9 |  |  |  | 29.9 | 28.8 | 29.1 | 29.8 | 24.1 | top |  |
| 23 | Ghansurok Hide Tunic (275708) | 26.1 |  |  |  | 26.1 | 26.8 | 29.8 | 29.9 | 23.1 | top |  |
| 24 | Peerless Armor of the Champion (15433, suffix 990575) | 29.7 |  |  |  | 29.7 | 28.6 | 28.9 | 29.6 | 24.0 | top |  |
| 25 | Feralheart Embrace (226783) | 28.7 |  |  | 0.9 | 29.6 | 28.1 | 28.7 | 28.1 | 25.4 | top |  |
| 26 | Wanderer's Armor of the Champion (10105, suffix 990543) | 29.1 |  |  |  | 29.1 | 28.0 | 28.4 | 29.1 | 23.5 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 24.9 |  |  |  | 24.9 | 25.9 | 27.8 | 28.1 | 22.2 | unvalued: set not in the sim |  |
| 29 | Cadaverous Armor (14637) | 26.9 |  |  | 0.8 | 27.8 | 26.6 | 27.4 | 27.1 | 23.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 39 | Feralheart Vest (226776) | 25.2 |  |  | 0.9 | 26.1 | 24.6 | 25.6 | 24.8 | 22.2 | set partner |  |
| 43 | Stormshroud Armor (15056) | 23.1 |  |  | 0.1 | 23.2 | 22.7 | 25.3 | 22.4 | 19.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Wildheart Vest (16706) | 23.0 |  |  | 1.1 | 24.1 | 23.0 | 23.7 | 23.0 | 20.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Robe (16700) | 16.6 |  |  | 0.9 | 17.5 | 16.4 | 16.9 | 16.6 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Robe (16690) | 14.1 |  |  | 0.9 | 14.9 | 14.2 | 14.5 | 14.2 | 13.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Tunic (13388) | 13.8 |  |  | 0.2 | 14.1 | 13.3 | 13.6 | 13.3 | 12.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 12.6 |  |  | 0.9 | 13.4 | 12.8 | 13.2 | 12.8 | 11.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | 7.5 | 6.8 | unvalued: set not in the sim |  |

## wrist (30 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 21.4 |  |  |  | 21.4 | 21.1 | 20.8 | 23.6 | 17.6 | top |  |
| 2 | Nightwarden Bindings (278977) | 17.6 |  |  |  | 17.6 | 22.4 | 19.1 | 20.2 | 15.4 | top, current |  |
| 3 | Destructive Bindings (278948) | 19.1 |  |  |  | 19.1 | 21.6 | 19.6 | 19.6 | 16.3 | top |  |
| 4 | Stillwind's Bindings (278502) | 17.2 |  |  |  | 17.2 | 20.3 | 18.4 | 19.1 | 15.1 | top |  |
| 5 | Feralheart Wristguards (226796) | 18.2 |  |  | 0.9 | 19.1 | 18.8 | 19.2 | 19.9 | 16.0 | top, guide |  |
| 6 | Magistrate's Cuffs (18726) | 18.6 |  |  |  | 18.6 | 17.8 | 18.2 | 19.3 | 14.1 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 15.8 |  |  |  | 15.8 | 16.9 | 18.4 | 18.8 | 14.3 | top |  |
| 8 | Bands of the Abyss (278435) | 15.4 |  |  |  | 15.4 | 16.2 | 17.8 | 18.1 | 13.9 | top |  |
| 9 | Blackmist Armguards (12966) | 15.9 |  |  |  | 15.9 | 17.8 | 14.4 | 14.8 | 13.5 | top, guide |  |
| 10 | Malefic Bracers (18700) | 15.8 |  |  |  | 15.8 | 15.4 | 16.2 | 16.6 | 13.2 | top, guide |  |
| 11 | Forest Stalker's Bracers (19589) | 13.8 |  |  |  | 13.8 | 14.7 | 16.1 | 16.4 | 12.5 | top |  |
| 12 | Yeti Hide Bracers (19113) | 15.2 |  |  |  | 15.2 | 15.2 | 15.8 | 15.9 | 13.4 | top |  |
| 13 | Feralheart Bands (226788) | 13.8 |  |  | 0.9 | 14.8 | 14.9 | 15.6 | 15.7 | 13.2 | top |  |
| 14 | War Painted Cuffs (277222) | 14.9 |  |  |  | 14.9 | 14.2 | 14.7 | 15.5 | 11.1 | top |  |
| 15 | Shadowcraft Bracers (16710) | 11.9 |  |  | 1.1 | 13.1 | 13.7 | 15.2 | 15.4 | 11.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of the Eclipse (18375) | 13.9 |  |  |  | 13.9 | 14.3 | 15.1 | 15.2 | 12.4 | top |  |
| 17 | Wristguards of Renown (22204) | 13.8 |  |  |  | 13.8 | 14.2 | 14.9 | 15.2 | 12.4 | top |  |
| 18 | Dreamsap Wristguards (278542) | 12.9 |  |  |  | 12.9 | 15.1 | 11.9 | 12.2 | 10.9 | top |  |
| 19 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 14.2 |  |  |  | 14.2 | 13.7 | 13.8 | 14.2 | 11.5 | top |  |
| 20 | Mighty Armsplints of the Champion (10147, suffix 990421) | 14.2 |  |  |  | 14.2 | 13.6 | 13.8 | 14.2 | 11.4 | top |  |
| 21 | Supreme Bracers of the Champion (15436, suffix 990421) | 14.2 |  |  |  | 14.2 | 13.6 | 13.8 | 14.2 | 11.4 | top |  |
| 22 | Darkwater Bracers of Stamina (10800, suffix 287) | 13.8 |  |  |  | 13.8 | 12.8 | 13.2 | 12.9 | 11.8 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 610) | 13.2 |  |  |  | 13.2 | 12.9 | 14.1 | 14.1 | 11.4 | top |  |
| 27 | Tattered Explorer's Cuffs (287039) | 13.6 |  |  |  | 13.6 | 13.1 | 12.9 | 12.8 | 11.8 | top |  |
| 39 | Feralheart Wraps (226775) | 11.2 |  |  | 0.9 | 12.1 | 11.4 | 11.8 | 11.4 | 10.4 | set partner |  |
| 40 | Feralheart Bindings (226782) | 11.2 |  |  | 0.9 | 12.1 | 11.4 | 11.8 | 11.4 | 10.4 | set partner |  |
| 64 | Wildheart Bracers (16714) | 7.9 |  |  | 1.1 | 9.1 | 8.9 | 9.1 | 8.8 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 7.4 |  |  | 0.9 | 8.3 | 7.8 | 7.9 | 7.8 | 7.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Bracers (16697) | 6.2 |  |  | 0.9 | 7.2 | 6.8 | 6.9 | 6.8 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Bindings (16683) | 5.8 |  |  | 0.9 | 6.7 | 6.3 | 6.5 | 6.3 | 5.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 30.8 |  |  | 5.2 | 36.0 | 35.5 | 35.2 | 38.9 | 30.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mooncrusher Handguards (278924) | 31.9 |  |  |  | 31.9 | 31.3 | 30.9 | 34.5 | 26.1 | top |  |
| 3 | Talons of the Iron Raven (279503) | 27.8 |  |  |  | 27.8 | 28.9 | 28.9 | 34.4 | 23.9 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 26.2 |  |  | 5.2 | 31.4 | 30.9 | 30.6 | 33.6 | 26.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Gloves of Bitter Service (278464) | 30.6 |  |  |  | 30.6 | 33.3 | 29.2 | 33.2 | 24.2 | top |  |
| 6 | Feralheart Grips (226802) | 28.7 |  |  | 0.9 | 29.6 | 27.7 | 30.6 | 32.0 | 21.9 | top, guide |  |
| 7 | Gloves of Stolen Divinity (280209) | 24.0 |  |  |  | 24.0 | 25.9 | 27.7 | 27.0 | 22.1 | top |  |
| 8 | Raider Gloves (272099) | 23.3 |  |  |  | 23.3 | 24.6 | 26.9 | 27.4 | 21.1 | top |  |
| 9 | Godhunter Grips (278390) | 24.4 |  |  |  | 24.4 | 26.6 | 26.3 | 27.0 | 21.9 | top |  |
| 10 | Quickdraw Gloves (18377) | 24.5 |  |  |  | 24.5 | 23.4 | 25.6 | 26.9 | 18.4 | top |  |
| 11 | Grovekeeper Mitts (280997) | 24.2 |  |  | 0.3 | 24.5 | 24.9 | 26.3 | 26.5 | 21.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Plaguebat Fur Gloves (18744) | 22.8 |  |  |  | 22.8 | 22.2 | 24.1 | 24.9 | 18.6 | top |  |
| 13 | Songwood Grasps (278941) | 21.1 |  |  |  | 21.1 | 24.6 | 19.2 | 19.2 | 17.3 | top |  |
| 14 | Raider Gloves (272100) | 19.9 |  |  |  | 19.9 | 21.1 | 23.1 | 23.5 | 18.1 | top, guide |  |
| 15 | Grovekeeper Mitts (273889) | 21.2 |  |  | 0.3 | 21.6 | 21.9 | 23.1 | 23.2 | 19.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Vaelorian's Clutches (278264) | 20.6 |  |  |  | 20.6 | 21.4 | 22.6 | 23.2 | 18.4 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 21.1 |  |  |  | 21.1 | 21.1 | 22.6 | 22.8 | 18.5 | top, guide |  |
| 18 | Rothide Handguards (278430) | 22.4 |  |  |  | 22.4 | 20.8 | 21.4 | 20.9 | 18.9 | top |  |
| 19 | Grovekeeper Handguards (280965) | 21.4 |  |  |  | 21.4 | 21.2 | 21.6 | 20.1 | 19.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Grovekeeper Grips (281003) | 20.4 |  |  | 0.6 | 20.9 | 19.8 | 20.3 | 19.8 | 18.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Timbermaw Brawlers (19049) | 18.9 |  |  |  | 18.9 | 19.7 | 20.6 | 20.9 | 17.1 | top |  |
| 22 | Shadowcraft Gloves (16712) | 17.6 |  |  | 1.1 | 18.7 | 19.2 | 20.4 | 20.6 | 16.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Feralheart Fists (226793) | 17.9 |  |  | 0.9 | 18.9 | 19.3 | 20.3 | 20.4 | 16.9 | top |  |
| 25 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 20.2 |  |  |  | 20.2 | 19.4 | 19.6 | 20.1 | 16.4 | top |  |
| 30 | Grovekeeper Handguards (273893) | 19.0 |  |  |  | 19.0 | 18.9 | 19.3 | 17.8 | 16.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 36 | Cadaverous Gloves (14640) | 17.6 |  |  | 0.8 | 18.5 | 18.2 | 17.9 | 17.8 | 16.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 37 | Grovekeeper Grips (273885) | 17.9 |  |  | 0.6 | 18.4 | 17.4 | 17.9 | 17.4 | 15.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 49 | Stormshroud Gloves (21278) | 13.4 |  |  | 0.1 | 13.4 | 16.6 | 13.5 | 12.5 | 11.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Feralheart Hands (226777) | 15.2 |  |  | 0.9 | 16.1 | 15.3 | 15.8 | 15.3 | 14.0 | set partner |  |
| 57 | Feralheart Gauntlets (226784) | 14.8 |  |  | 0.9 | 15.8 | 15.0 | 15.4 | 15.0 | 13.7 | set partner |  |
| 66 | Dreadmist Wraps (16705) | 11.3 |  |  | 0.9 | 12.2 | 14.3 | 10.9 | 11.4 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Gloves (16717) | 10.8 |  |  | 1.1 | 11.9 | 11.5 | 11.9 | 11.4 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Gloves (16684) | 8.3 |  |  | 0.9 | 9.2 | 8.8 | 9.0 | 8.8 | 8.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Gloves (16692) | 8.3 |  |  | 0.9 | 9.2 | 8.8 | 8.9 | 8.8 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 32.2 |  |  |  | 32.2 | 33.0 | 36.0 | 38.5 | 25.1 | top, current |  |
| 2 | Feralheart Waistguard (226797) | 25.4 |  |  | 0.9 | 26.2 | 26.1 | 27.0 | 28.4 | 21.2 | top, guide |  |
| 3 | Lover's Guile (278965) | 23.8 |  |  |  | 23.8 | 27.9 | 25.4 | 26.6 | 21.1 | top |  |
| 4 | Veilpiercer Girdle (280070) | 23.0 |  |  |  | 23.0 | 22.6 | 23.9 | 25.4 | 17.4 | top |  |
| 5 | Shifter's Belt (272396) | 19.8 |  |  |  | 19.8 | 21.1 | 23.1 | 23.6 | 18.0 | top, guide |  |
| 6 | Nagmara's Whipping Belt (11866) | 22.5 |  |  |  | 22.5 | 21.6 | 22.1 | 23.5 | 16.9 | top |  |
| 7 | Vosh'gajin's Strand (13962) | 22.0 |  |  |  | 22.0 | 20.6 | 23.1 | 22.9 | 15.7 | top |  |
| 8 | Dinosaur Hide Belt (287040) | 21.0 |  |  |  | 21.0 | 20.8 | 22.0 | 22.2 | 18.3 | top, guide |  |
| 9 | Moonsplitter Cord (278308) | 16.8 |  |  |  | 16.8 | 21.7 | 20.6 | 20.4 | 15.6 | top |  |
| 10 | Wildkeeper's Cord (278204) | 17.9 |  |  |  | 17.9 | 21.1 | 16.2 | 16.8 | 15.2 | top |  |
| 11 | Feralheart Girdle (226789) | 17.9 |  |  | 0.9 | 18.9 | 21.0 | 19.4 | 19.9 | 16.8 | top, guide |  |
| 12 | Girdle of Beastial Fury (11686) | 20.3 |  |  |  | 20.3 | 20.0 | 19.9 | 20.9 | 16.1 | top |  |
| 13 | Winterhide Cinch (278616) | 19.3 |  |  |  | 19.3 | 20.1 | 19.5 | 20.1 | 18.1 | top |  |
| 14 | Frostbite Girdle (14502) | 18.1 |  |  |  | 18.1 | 18.4 | 19.9 | 20.1 | 16.1 | top |  |
| 15 | Belt of the Trickster (22325) | 16.3 |  |  |  | 16.3 | 17.2 | 19.4 | 19.8 | 14.7 | top |  |
| 16 | Cadaverous Belt (14636) | 18.8 |  |  | 0.8 | 19.7 | 18.6 | 19.3 | 19.2 | 16.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 17 | Serpentine Sash (13118) | 17.8 |  |  |  | 17.8 | 18.2 | 19.4 | 19.6 | 15.8 | top |  |
| 18 | Might of the Timbermaw (19044) | 17.4 |  |  |  | 17.4 | 18.4 | 19.1 | 19.5 | 15.8 | top |  |
| 19 | Shadowcraft Belt (16713) | 16.3 |  |  | 1.1 | 17.5 | 18.1 | 19.2 | 19.5 | 15.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Elderwild Waistcord (279252) | 19.4 |  |  |  | 19.4 | 18.2 | 18.6 | 18.2 | 16.6 | top |  |
| 21 | Frostwolf Leather Belt (19089) | 18.1 |  |  |  | 18.1 | 18.3 | 19.1 | 19.2 | 16.1 | top |  |
| 22 | Defiler's Leather Girdle (20190) | 17.4 |  |  | 1.1 | 18.6 | 19.2 | 18.9 | 17.6 | 16.9 | top |  |
| 23 | Hivethrasher's Girdle (275614) | 18.6 |  |  |  | 18.6 | 18.1 | 19.0 | 18.9 | 16.2 | top, guide |  |
| 24 | Adventurer's Belt of the Champion (10259, suffix 990374) | 18.9 |  |  |  | 18.9 | 18.2 | 18.4 | 18.9 | 15.3 | top |  |
| 25 | Supreme Sash of the Champion (15434, suffix 990374) | 18.9 |  |  |  | 18.9 | 18.1 | 18.3 | 18.9 | 15.2 | top |  |
| 26 | Flamescarred Girdle (13526) | 18.2 |  |  |  | 18.2 | 17.5 | 17.4 | 18.7 | 14.2 | top |  |
| 27 | Cloudrunner Girdle (13252) | 16.4 |  |  |  | 16.4 | 17.1 | 18.2 | 18.5 | 14.6 | guide |  |
| 28 | Mighty Girdle of the Champion (10145, suffix 990438) | 18.3 |  |  |  | 18.3 | 17.6 | 17.8 | 18.3 | 14.8 | top |  |
| 35 | Defiler's Lizardhide Girdle (20171) | 15.6 |  |  | 1.1 | 16.7 | 16.9 | 17.1 | 15.7 | 15.0 | set partner |  |
| 38 | Feralheart Sash (226772) | 15.4 |  |  | 0.9 | 16.3 | 16.5 | 16.8 | 15.2 | 14.7 | set partner |  |
| 45 | Feralheart Cord (226780) | 15.0 |  |  | 0.9 | 15.9 | 15.2 | 15.5 | 15.1 | 13.8 | set partner |  |
| 51 | Wildheart Belt (16716) | 12.9 |  |  | 1.1 | 14.2 | 13.4 | 13.8 | 13.4 | 12.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Belt (16702) | 8.5 |  |  | 0.9 | 9.4 | 8.8 | 9.1 | 8.9 | 8.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Belt (16685) | 7.0 |  |  | 0.9 | 7.8 | 7.5 | 7.7 | 7.5 | 6.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 6.2 |  |  | 0.9 | 7.2 | 6.8 | 7.0 | 6.8 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 41.1 |  |  | 5.2 | 46.2 | 46.2 | 48.1 | 49.7 | 39.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 39.9 |  |  |  | 39.9 | 40.1 | 41.1 | 45.1 | 32.9 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 35.3 |  |  | 5.2 | 40.5 | 40.5 | 42.0 | 43.4 | 34.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Leggings of Forgotten Duty (278248) | 40.8 |  |  |  | 40.8 | 39.8 | 39.9 | 43.1 | 31.8 | top |  |
| 5 | Feralheart Legguards (226799) | 38.5 |  |  | 0.9 | 39.4 | 38.5 | 39.6 | 41.2 | 32.0 | top, guide |  |
| 6 | Dusksong Dungarees (278294) | 34.4 |  |  |  | 34.4 | 35.7 | 38.4 | 39.7 | 31.3 | top |  |
| 7 | Outrider's Leather Pants (22740) | 34.5 |  |  |  | 34.5 | 35.8 | 38.5 | 37.8 | 30.9 | top |  |
| 8 | Nightsaber Leggings (279488) | 34.6 |  |  |  | 34.6 | 37.8 | 37.2 | 38.1 | 30.5 | top, current |  |
| 9 | Leggings of the White Summit (278319) | 34.2 |  |  |  | 34.2 | 37.7 | 32.8 | 32.2 | 30.4 | top |  |
| 10 | Warstrife Leggings (11821) | 34.7 |  |  |  | 34.7 | 32.3 | 35.5 | 36.7 | 26.1 | top, guide |  |
| 11 | Grovekeeper Kilt (280995) | 33.3 |  |  | 0.3 | 33.6 | 33.8 | 35.1 | 35.2 | 29.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Outrider's Lizardhide Pants (22741) | 32.5 |  |  |  | 32.5 | 32.3 | 32.9 | 33.0 | 28.6 | top, guide |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 29.4 |  |  |  | 29.4 | 29.2 | 31.4 | 32.9 | 23.4 | top |  |
| 14 | Grovekeeper Kilt (273888) | 29.2 |  |  | 0.3 | 29.6 | 29.6 | 30.9 | 30.9 | 26.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Cured Staghide Leggings (276339) | 27.1 |  |  |  | 27.1 | 26.9 | 28.9 | 30.6 | 21.1 | top |  |
| 16 | Unbridled Leggings (18298) | 29.6 |  |  |  | 29.6 | 28.6 | 29.0 | 30.3 | 23.1 | top |  |
| 17 | Crypt Stalker Leggings (13531) | 29.9 |  |  |  | 29.9 | 27.8 | 29.2 | 29.4 | 23.5 | top |  |
| 18 | Grovekeeper Trousers (281001) | 28.6 |  |  | 0.6 | 29.1 | 27.6 | 28.3 | 27.6 | 25.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Shadowcraft Pants (16709) | 24.0 |  |  | 1.1 | 25.2 | 25.9 | 28.6 | 28.9 | 22.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Plaguehound Leggings (18736) | 24.1 |  |  |  | 24.1 | 28.1 | 27.7 | 28.6 | 21.4 | top |  |
| 21 | Grovekeeper Legguards (280971) | 28.6 |  |  |  | 28.6 | 27.0 | 27.7 | 27.0 | 24.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Blademaster Leggings (12963) | 27.6 |  |  |  | 27.6 | 27.6 | 28.5 | 27.6 | 20.2 | top |  |
| 23 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 28.2 |  |  |  | 28.2 | 27.1 | 27.5 | 28.2 | 22.8 | top |  |
| 24 | Cadaverous Leggings (14638) | 27.2 |  |  | 0.8 | 28.1 | 26.7 | 27.4 | 27.2 | 23.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Elderwild Pants (279254) | 28.0 |  |  |  | 28.0 | 26.4 | 26.9 | 26.4 | 24.1 | top |  |
| 28 | Feralheart Trousers (226791) | 26.2 |  |  | 0.9 | 27.1 | 27.1 | 27.9 | 27.9 | 24.1 | top |  |
| 29 | Cabochon-Stitched Leggings (278663) | 27.9 |  |  |  | 27.9 | 27.1 | 27.7 | 26.1 | 24.5 | top |  |
| 32 | Warbear Woolies (15065) | 25.0 |  |  |  | 25.0 | 26.1 | 27.1 | 27.6 | 22.6 | guide |  |
| 36 | Grovekeeper Trousers (273884) | 24.7 |  |  | 0.6 | 25.2 | 23.9 | 24.6 | 23.9 | 21.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Legguards (273892) | 24.7 |  |  |  | 24.7 | 23.4 | 23.9 | 23.4 | 21.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Wildheart Kilt (16719) | 22.2 |  |  | 1.1 | 23.4 | 22.6 | 22.8 | 22.4 | 20.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Feralheart Pants (226787) | 22.1 |  |  | 0.9 | 23.0 | 21.9 | 22.4 | 21.9 | 19.9 | set partner |  |
| 49 | Stormshroud Pants (15057) | 20.6 |  |  | 0.1 | 20.6 | 20.2 | 22.8 | 20.0 | 16.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Feralheart Kilt (226779) | 21.4 |  |  | 0.9 | 22.2 | 21.2 | 21.8 | 21.1 | 19.2 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 17.6 |  |  |  | 17.6 | 21.4 | 19.7 | 20.9 | 15.5 | unvalued: set not in the sim |  |
| 105 | Magister's Leggings (16687) | 13.3 |  |  | 0.9 | 14.2 | 16.0 | 13.1 | 13.3 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 13.5 |  |  | 0.9 | 14.4 | 13.7 | 13.8 | 13.6 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Devout Skirt (16694) | 12.3 |  |  | 0.9 | 13.2 | 12.6 | 12.8 | 12.6 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | The Postmaster's Trousers (13389) | 12.3 |  |  | 0.2 | 12.6 | 11.9 | 12.2 | 11.9 | 10.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (37 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 32.4 |  |  | 5.2 | 37.5 | 38.7 | 36.1 | 37.8 | 30.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 34.2 |  |  |  | 34.2 | 36.3 | 32.2 | 34.2 | 27.2 | top |  |
| 3 | Grovekeeper Treads (273899) | 28.3 |  |  | 5.2 | 33.5 | 34.5 | 32.2 | 33.7 | 27.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Drudge Boots (21532) | 28.5 |  |  |  | 28.5 | 28.7 | 30.4 | 30.4 | 25.2 | top |  |
| 5 | Stillwater Striders (278930) | 25.1 |  |  |  | 25.1 | 26.9 | 29.4 | 28.6 | 22.9 | top |  |
| 6 | Feralheart Treads (226803) | 27.7 |  |  | 0.9 | 28.6 | 28.0 | 28.6 | 29.2 | 24.3 | top, guide |  |
| 7 | Foreststalker Treads (278480) | 25.6 |  |  |  | 25.6 | 26.9 | 29.1 | 28.1 | 23.2 | top |  |
| 8 | Grovekeeper Sandals (280996) | 25.7 |  |  | 0.3 | 26.0 | 26.7 | 28.6 | 28.9 | 23.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Boots of Hidden Tracks (278503) | 24.2 |  |  |  | 24.2 | 25.4 | 28.6 | 28.9 | 21.7 | top |  |
| 10 | Ash Covered Boots (18716) | 25.3 |  |  |  | 25.3 | 23.6 | 27.4 | 27.9 | 19.1 | top, guide |  |
| 11 | Summitrider Footpads (278274) | 23.6 |  |  |  | 23.6 | 27.7 | 21.5 | 22.1 | 20.0 | top |  |
| 12 | Boots of Ferocity (22472) | 24.4 |  |  |  | 24.4 | 24.4 | 25.4 | 26.4 | 19.8 | top, guide |  |
| 13 | Grovekeeper Sandals (273891) | 22.5 |  |  | 0.3 | 22.8 | 23.4 | 25.1 | 25.2 | 20.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Defiler's Leather Boots (20186) | 22.6 |  |  | 1.1 | 23.7 | 23.7 | 24.8 | 24.9 | 21.0 | top |  |
| 15 | Potent Treads (279906) | 24.2 |  |  |  | 24.2 | 23.4 | 23.8 | 24.7 | 19.0 | top |  |
| 16 | Grovekeeper Stompers (281002) | 22.3 |  |  | 0.6 | 22.9 | 24.5 | 21.6 | 21.6 | 19.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Defiler's Lizardhide Boots (20167) | 22.0 |  |  | 1.1 | 23.2 | 22.9 | 23.6 | 23.6 | 20.4 | top |  |
| 18 | Dawn Treaders (19052) | 21.5 |  |  |  | 21.5 | 21.8 | 22.9 | 23.2 | 19.1 | top |  |
| 19 | Feralheart Walkers (226794) | 20.9 |  |  | 0.9 | 21.8 | 22.0 | 22.9 | 23.0 | 19.4 | top |  |
| 20 | Coal Miner Boots (18043) | 22.9 |  |  |  | 22.9 | 22.1 | 22.1 | 23.0 | 18.4 | top |  |
| 21 | Cadaverous Walkers (14641) | 22.1 |  |  | 0.8 | 22.9 | 22.1 | 22.0 | 21.9 | 20.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Grovewalker Treads (278211) | 18.9 |  |  |  | 18.9 | 22.8 | 21.2 | 21.9 | 16.9 | top |  |
| 23 | Rootbinder's Boots (278456) | 22.8 |  |  |  | 22.8 | 21.5 | 21.9 | 21.5 | 19.6 | top |  |
| 24 | Dunestalker's Boots (20715) | 19.9 |  |  |  | 19.9 | 20.6 | 22.4 | 22.6 | 17.8 | top |  |
| 25 | Shadowcraft Boots (16711) | 18.4 |  |  | 1.1 | 19.5 | 21.1 | 22.2 | 22.6 | 17.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Grovekeeper Stompers (273887) | 19.6 |  |  | 0.6 | 20.2 | 21.7 | 19.1 | 19.1 | 17.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 31 | Grovekeeper Boots (280967) | 21.3 |  |  |  | 21.3 | 20.1 | 20.7 | 20.1 | 18.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Grovekeeper Boots (273895) | 18.8 |  |  |  | 18.8 | 17.7 | 18.2 | 17.7 | 16.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 18.4 |  |  |  | 18.4 | 17.8 | 17.7 | 17.6 | 16.1 | unvalued: set not in the sim |  |
| 56 | Feralheart Galoshes (226774) | 17.2 |  |  | 0.9 | 18.1 | 17.2 | 17.7 | 17.2 | 15.7 | set partner |  |
| 57 | Feralheart Sandals (226781) | 17.2 |  |  | 0.9 | 18.1 | 17.2 | 17.7 | 17.2 | 15.7 | set partner |  |
| 65 | Wildheart Boots (16715) | 15.6 |  |  | 1.1 | 16.8 | 15.9 | 16.4 | 15.9 | 14.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Sandals (16704) | 12.4 |  |  | 0.9 | 13.3 | 12.6 | 12.7 | 12.6 | 11.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | The Postmaster's Treads (13391) | 11.4 |  |  | 0.2 | 11.7 | 11.1 | 11.2 | 11.1 | 10.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 9.3 |  |  | 0.9 | 10.2 | 9.8 | 9.9 | 9.8 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 8.6 |  |  | 0.9 | 9.5 | 9.1 | 9.2 | 9.1 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 8.4 |  |  |  | 8.4 | 8.0 | 8.1 | 8.0 | 7.2 | unvalued: set not in the sim |  |

## finger (34 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 16.1 |  |  |  | 16.1 | 15.6 | 15.4 | 17.1 | 11.8 | top, current |  |
| 2 | Warden's Signet of Vigilance (275984) | 13.3 |  |  |  | 13.3 | 13.0 | 12.7 | 16.4 | 9.8 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 12.2 |  |  |  | 12.2 | 11.9 | 11.7 | 15.4 | 8.9 | top |  |
| 4 | Tracker's Signet of Vigilance (275975) | 10.6 |  |  |  | 10.6 | 10.5 | 10.2 | 13.7 | 7.8 | top |  |
| 5 | Ring of Awareness (272409) | 11.8 |  |  |  | 11.8 | 11.5 | 11.6 | 13.3 | 7.8 | top, guide |  |
| 6 | Gloomrunner's Ring (278426) | 8.2 |  |  |  | 8.2 | 12.9 | 8.7 | 10.1 | 7.3 | top |  |
| 7 | The Uncertain Circle (278945) | 7.0 |  |  |  | 7.0 | 8.6 | 9.8 | 12.4 | 7.3 | top |  |
| 8 | Basaltus' Seal (278269) | 11.5 |  |  |  | 11.5 | 11.2 | 10.9 | 12.3 | 8.4 | top |  |
| 9 | Ring of Root and Star (278506) | 9.5 |  |  |  | 9.5 | 9.7 | 8.9 | 12.2 | 8.0 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 10.9 |  |  |  | 10.9 | 10.6 | 10.5 | 11.9 | 7.5 | top, guide |  |
| 11 | Warden's Signet of Ferocity (275981) | 8.7 |  |  |  | 8.7 | 11.4 | 7.2 | 8.2 | 7.8 | top |  |
| 12 | Band of Fallen Ambition (280212) | 5.5 |  |  |  | 5.5 | 11.4 | 6.4 | 8.0 | 5.3 | top |  |
| 13 | Initiate's Signet of Vigilance (275971) | 8.3 |  |  |  | 8.3 | 8.3 | 8.1 | 11.3 | 6.1 | top |  |
| 14 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.3 |  |  |  | 8.3 | 7.2 | 10.1 | 11.2 | 4.2 | top |  |
| 14 | Drakeclaw Band of Stamina (10795, suffix 287) | 8.8 |  |  |  | 8.8 | 8.3 | 8.3 | 9.2 | 6.5 | top |  |
| 15 | Ezra's Seal of Authenticity (276396) | 10.1 |  |  |  | 10.1 | 9.1 | 9.8 | 10.7 | 7.0 | top |  |
| 16 | Purified Loop (278927) | 9.7 |  |  |  | 9.7 | 9.1 | 9.2 | 10.4 | 6.6 | top |  |
| 17 | Ring of Last Light (278311) | 7.2 |  |  |  | 7.2 | 10.4 | 7.0 | 6.6 | 7.0 | top |  |
| 18 | Watcher's Signet of Ferocity (275976) | 7.7 |  |  |  | 7.7 | 10.4 | 6.3 | 7.2 | 6.8 | top |  |
| 19 | Ring of Demonic Potency (18315) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | 10.3 | 6.0 | top, guide |  |
| 20 | Don Julio's Band (19325) | 6.8 |  |  |  | 6.8 | 10.3 | 6.4 | 6.0 | 6.5 | top, guide |  |
| 21 | Naglering (11669) | 9.2 | -0.0 |  |  | 9.2 | 8.8 | 8.8 | 9.8 | 6.5 | top, guide |  |
| 22 | Ring of Binding (18813) | 7.8 |  |  |  | 7.8 | 7.2 | 7.3 | 9.7 | 5.0 | top |  |
| 23 | Myrmidon's Signet (2246) | 8.8 |  |  |  | 8.8 | 9.1 | 9.1 | 9.7 | 8.1 | top |  |
| 24 | Cutthroat's Signet (272408) | 6.0 |  |  |  | 6.0 | 9.5 | 7.1 | 8.2 | 5.5 | top, current |  |
| 25 | Tracker's Signet of Ferocity (275972) | 6.5 |  |  |  | 6.5 | 9.3 | 5.3 | 6.2 | 5.8 | top |  |
| 27 | Ouroboros Ring (260216) | 8.4 |  |  |  | 8.4 | 8.1 | 7.7 | 8.0 | 7.3 | top, guide |  |
| 28 | Band of Flesh (13373) | 8.2 |  |  |  | 8.2 | 8.1 | 8.0 | 8.3 | 7.3 | top, guide |  |
| 30 | Opal Ring of the Champion (11980, suffix 990417) | 7.8 |  |  |  | 7.8 | 7.5 | 7.3 | 8.1 | 6.0 | top |  |
| 33 | Innervating Band (18701) | 5.4 |  |  |  | 5.4 | 6.2 | 7.5 | 8.0 | 5.2 | top |  |
| 47 | Ring of Protection (15855) | 7.3 |  |  |  | 7.3 | 6.9 | 6.7 | 6.9 | 6.2 | guide |  |
| 48 | Thrall's Resolve (12544) | 7.3 |  |  |  | 7.3 | 7.1 | 6.7 | 7.0 | 6.3 | guide |  |
| 136 | The Postmaster's Seal (13392) | 2.2 |  |  | 0.2 | 2.5 | 2.4 | 2.3 | 2.4 | 2.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 17.4 |  |  | 17.4 | 17.4 | 17.4 | 17.4 | 17.4 | top, current |  |
| 2 | Cannonball Runner (13382) | 0.6 | 11.6 |  |  | 12.2 | 13.5 | 11.8 | 12.1 | 12.0 | top, guide |  |
| 3 | Seed of Eternity (278208) | 11.6 |  |  |  | 11.6 | 11.1 | 11.4 | 13.3 | 7.2 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 10.2 |  |  |  | 10.2 | 9.8 | 10.4 | 12.7 | 5.0 | top, guide |  |
| 5 | Darkmoon Card: Heroism (19287) | 0.0 | 9.8 |  |  | 9.8 | 9.8 | 9.8 | 9.8 | 9.8 | top, current |  |
| 6 | Blackhand's Breadth (13965) | 1.1 | 7.3 |  |  | 8.4 | 9.4 | 9.3 | 8.2 | 8.9 | top |  |
| 7 | Frostwolf Insignia Rank 6 (17909) | 8.3 |  |  |  | 8.3 | 5.0 | 9.2 | 9.4 | 3.0 | top, guide: unmodelled use |  |
| 8 | Infernal Lasso (219345) | 0.0 | 8.9 |  |  | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | top |  |
| 9 | Everlook Pathcarver (274759) | 1.1 | 7.7 |  |  | 8.7 | 8.6 | 8.8 | 8.7 | 8.5 | top |  |
| 10 | The Hanging Thread (278939) | 8.4 |  |  |  | 8.4 | 7.8 | 7.7 | 7.8 | 7.2 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 12 | The Lion Horn of Stormwind (14557) | 6.2 |  |  |  | 6.2 | 6.0 | 6.4 | 7.8 | 3.1 | top, guide |  |
| 13 | Onyxia Blood Talisman (18406) | 5.9 |  |  |  | 5.9 | 5.9 | 5.5 | 7.8 | 2.8 | top |  |
| 14 | Adaptive Combat Assistant (272437) | -0.2 | 4.5 |  |  | 4.2 | 4.8 | 4.2 | 6.5 | 5.0 | top, guide |  |
| 15 | Demon's Blood (10779) | 6.1 |  |  |  | 6.1 | 5.3 | 5.9 | 6.5 | 3.8 | top |  |
| 16 | Eye of the Beast (13968) | 1.1 | 4.1 |  |  | 5.2 | 6.2 | 6.0 | 5.0 | 5.7 | top |  |
| 17 | Fingerbreaker Stamp (276743) | 4.7 |  |  |  | 4.7 | 4.5 | 4.8 | 5.8 | 2.3 | top |  |
| 18 | Shen'dralar Relic (277559) | 5.2 |  |  |  | 5.2 | 4.5 | 4.5 | 4.8 | 4.3 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | top |  |
| 20 | Relentless Raider's Seal (272060) | 4.8 |  |  |  | 4.8 | 4.2 | 4.2 | 4.5 | 4.0 | top |  |
| 22 | Mark of Tyranny (13966) | 4.2 |  |  |  | 4.2 | 2.5 | 4.6 | 4.7 | 1.5 | guide |  |
| 23 | Frostwolf Insignia Rank 3 (17906) | 4.2 |  |  |  | 4.2 | 2.5 | 4.6 | 4.7 | 1.5 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 4 (17907) | 4.2 |  |  |  | 4.2 | 2.5 | 4.6 | 4.7 | 1.5 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 5 (17908) | 4.2 |  |  |  | 4.2 | 2.5 | 4.6 | 4.7 | 1.5 | unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 4.2 |  |  |  | 4.2 | 2.5 | 4.6 | 4.7 | 1.5 | top, unvalued: unmodelled use |  |
| 27 | Force of Will (11810) | 3.1 | 0.7 |  |  | 3.9 | 3.7 | 3.9 | 4.6 | 2.2 | guide |  |
| 28 | Prism of Duality (278304) | 1.2 |  |  |  | 1.2 | 4.5 | 0.3 | 1.1 | 0.9 | top |  |
| 29 | Defiler's Talisman (20072) | 4.5 |  |  |  | 4.5 | 4.2 | 4.1 | 4.2 | 4.0 | top, guide: unmodelled use |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 4.0 |  |  |  | 4.0 | 3.0 | 3.6 | 3.4 | 3.0 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 3.8 |  |  |  | 3.8 | 3.5 | 3.4 | 3.5 | 3.3 | top, unvalued: unmodelled use |  |
| 36 | Darkspear Voodoo Seal (272061) | 3.8 |  |  |  | 3.8 | 3.5 | 3.4 | 3.5 | 3.3 | top |  |
| 37 | Hand of Justice (11815) | 0.7 | 3.0 |  |  | 3.6 | 3.8 | 3.5 | 3.6 | 3.6 | top, guide |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | guide |  |
| 45 | Heart of Wyrmthalak (22321) | -0.2 | 2.2 |  |  | 2.0 | 2.1 | 1.8 | 2.2 | 2.0 | guide |  |
| 54 | Smoking Heart of the Mountain (11811) | 1.6 |  |  |  | 1.6 | 1.4 | 1.4 | 1.5 | 1.2 | guide |  |
| 56 | Vigilance Charm (18370) | 1.2 |  |  |  | 1.2 | 1.5 | 1.1 | 1.3 | 1.3 | guide |  |
| 57 | Mark of the Chosen (17774) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.6 | 0.7 | 0.6 | 0.5 | unvalued: unmodelled use |  |
| 70 | Bolt's Charged Eyeball (280032) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | guide |  |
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
| 119 | Hyper-Radiant Flame Reflector (18638) | -0.2 |  |  |  | -0.2 | -0.1 | -0.7 | -0.1 | -0.2 | unvalued: unmodelled use |  |

## mainhand (70 of 920 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 2.6 | 31.9 |  |  | 34.5 | 35.3 | 35.1 | 35.5 | 34.6 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 26.4 |  |  |  | 26.4 | 25.8 | 26.6 | 29.3 | 20.1 | top, top two-hand, guide | yes |
| 3 | Unyielding Maul (18531) | 20.6 |  |  |  | 20.6 | 19.6 | 19.7 | 21.9 | 14.3 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 20.1 |  |  |  | 20.1 | 19.5 | 19.0 | 20.7 | 15.8 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 12.7 |  |  |  | 12.7 | 14.3 | 15.8 | 16.9 | 12.1 | top, top two-hand, current |  |
| 6 | Worldspine Maul (278427) | 16.0 |  |  |  | 16.0 | 16.6 | 15.4 | 14.9 | 15.0 | top, top two-hand |  |
| 7 | Ice Barbed Spear (19106) | 12.0 |  |  |  | 12.0 | 13.3 | 14.4 | 15.4 | 11.3 | top, top two-hand |  |
| 8 | Drazhuul, Harvester of Empires (278678) | 10.8 |  |  |  | 10.8 | 15.4 | 8.8 | 10.2 | 9.8 | top, top two-hand |  |
| 9 | Headspike (10799) | 14.2 |  |  |  | 14.2 | 13.8 | 13.5 | 15.1 | 10.6 | top, top two-hand |  |
| 10 | Tuskblade Halberd (280059) | 8.3 |  |  |  | 8.3 | 9.8 | 9.8 | 14.7 | 9.0 | top, top two-hand, guide |  |
| 11 | Fierce Mauler of the Champion (15266, suffix 990575) | 13.7 |  |  |  | 13.7 | 13.2 | 12.9 | 14.3 | 10.3 | top, top two-hand |  |
| 12 | Brutehammer of the Champion (15267, suffix 990575) | 13.7 |  |  |  | 13.7 | 13.2 | 12.9 | 14.3 | 10.3 | top, top two-hand |  |
| 13 | Nature's Cull (281588) | 14.2 |  |  |  | 14.2 | 13.5 | 12.8 | 13.3 | 12.4 | top, top two-hand |  |
| 14 | Strataspike (278614) | 9.8 |  |  |  | 9.8 | 12.1 | 14.1 | 13.8 | 9.8 | top, top two-hand |  |
| 15 | Impervious Giant (11921) | 10.3 |  |  |  | 10.3 | 13.9 | 10.1 | 9.2 | 9.8 | top, top two-hand, guide |  |
| 16 | Soulrip Staff (278229) | 12.9 |  |  |  | 12.9 | 13.9 | 13.5 | 11.5 | 12.4 | top, top two-hand |  |
| 17 | Ironbark Staff (20220) | 12.2 |  |  |  | 12.2 | 13.4 | 12.9 | 11.0 | 11.7 | top, top two-hand |  |
| 18 | Thorium Poleaxe (250615) | 8.7 |  |  |  | 8.7 | 10.6 | 12.2 | 13.2 | 8.6 | top |  |
| 19 | The Unstoppable Force (19323) | 10.9 |  |  |  | 10.9 | 12.8 | 11.8 | 10.0 | 11.1 | top, guide: unmodelled chance on hit |  |
| 20 | Painbringer of the Champion (15265, suffix 990546) | 12.0 |  |  |  | 12.0 | 11.6 | 11.3 | 12.5 | 9.2 | top |  |
| 21 | Bear Poking Stick (274419) | 8.1 |  |  |  | 8.1 | 9.9 | 11.4 | 12.4 | 8.0 | top |  |
| 22 | Parallax (278671) | 12.3 |  |  |  | 12.3 | 10.0 | 11.5 | 10.4 | 9.7 | top |  |
| 23 | Backbreaker of the Champion (15264, suffix 990516) | 11.6 |  |  |  | 11.6 | 11.2 | 10.9 | 12.2 | 8.8 | top |  |
| 24 | Abysswalker Greathammer (280206) | 12.8 | -1.0 |  |  | 11.8 | 11.8 | 10.6 | 11.2 | 10.8 | top |  |
| 25 | Hammer of Thundering Hooves (280018) | 10.6 |  |  |  | 10.6 | 11.7 | 10.5 | 9.9 | 10.3 | top |  |
| 26 | Headmaster's Charge (13937) | 11.3 | 0.2 |  |  | 11.6 | 10.7 | 10.4 | 10.7 | 10.1 | top |  |
| 27 | Gallowsbough (278664) | 10.8 |  |  |  | 10.8 | 11.5 | 11.2 | 9.7 | 10.3 | top |  |
| 28 | Magus Long Staff of the Monkey (15276, suffix 632) | 8.7 |  |  |  | 8.7 | 9.4 | 10.8 | 11.4 | 8.1 | top |  |
| 29 | Solstice Staff of the Monkey (15278, suffix 632) | 8.7 |  |  |  | 8.7 | 9.4 | 10.8 | 11.4 | 8.1 | top |  |
| 44 | Greenhammer (279261) | 6.7 |  |  |  | 6.7 | 9.7 | 6.7 | 7.7 | 5.9 | top one-hand, guide |  |
| 50 | Secare'alas, Edge of Shattering Skies (278461) | 4.4 | 0.8 |  |  | 5.2 | 8.5 | 3.9 | 4.7 | 4.4 | top one-hand |  |
| 51 | Flame Wrath (11809) | 7.7 | 0.7 |  |  | 8.4 | 8.2 | 7.7 | 8.0 | 7.6 | guide |  |
| 52 | Stormwraith's Talon (278220) | 5.3 |  |  |  | 5.3 | 6.5 | 6.3 | 8.3 | 5.8 | top one-hand |  |
| 60 | Dream's Divide (279513) | 5.2 |  |  |  | 5.2 | 7.7 | 4.0 | 4.8 | 4.4 | top one-hand |  |
| 61 | Spire of the Stoneshaper (12532) | 7.6 |  |  |  | 7.6 | 7.0 | 6.8 | 7.0 | 6.6 | unvalued: unmodelled use |  |
| 65 | Mastersmith's Hammer (18048) | 4.8 |  |  |  | 4.8 | 7.3 | 3.7 | 4.4 | 4.1 | top one-hand |  |
| 71 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 6.4 |  |  |  | 6.4 | 6.2 | 6.0 | 6.8 | 4.8 | top one-hand |  |
| 72 | Scarlet Kris (5267) | 5.1 |  |  |  | 5.1 | 5.5 | 6.3 | 6.8 | 4.8 | top one-hand |  |
| 74 | Edge of Obsession (278670) | 4.2 |  |  |  | 4.2 | 5.0 | 6.2 | 6.6 | 4.0 | top one-hand |  |
| 77 | Timeworn Mace (18376) | 6.3 |  |  |  | 6.3 | 6.2 | 5.8 | 6.0 | 5.6 | top one-hand |  |
| 78 | Bandalar's Grasp (278209) | 3.5 |  |  |  | 3.5 | 6.3 | 2.4 | 3.1 | 2.9 | top one-hand |  |
| 82 | Scout's Blade (19542) | 3.6 |  |  |  | 3.6 | 4.5 | 5.5 | 6.0 | 3.5 | top one-hand |  |
| 83 | Bagh Nakh (250618) | 3.6 |  |  |  | 3.6 | 4.5 | 5.5 | 6.0 | 3.5 | top one-hand |  |
| 84 | Dire Nail of Stamina (10828, suffix 188) | 5.5 |  |  |  | 5.5 | 5.0 | 5.0 | 5.0 | 4.7 | top one-hand |  |
| 84 | Dire Nail of the Monkey (10828, suffix 604) | 5.0 |  |  |  | 5.0 | 5.0 | 5.7 | 5.9 | 4.4 | top one-hand |  |
| 86 | Hurley's Tankard (18044) | 5.2 |  |  |  | 5.2 | 5.2 | 5.5 | 5.8 | 4.7 | top one-hand |  |
| 87 | Might of Hakkar (10838) | 4.7 |  |  |  | 4.7 | 5.8 | 3.9 | 4.3 | 4.0 | top one-hand |  |
| 89 | Blade of the New Moon (18372) | 5.7 |  |  |  | 5.7 | 5.2 | 5.1 | 5.2 | 5.0 | top one-hand |  |
| 91 | Tunnelweb Pincer (280085) | 4.5 |  |  |  | 4.5 | 5.2 | 5.6 | 5.5 | 4.3 | top one-hand |  |
| 92 | Mindfang (20214) | 5.0 |  |  |  | 5.0 | 5.6 | 5.4 | 4.4 | 4.8 | top one-hand |  |
| 93 | Hammer of the Vesper (18683) | 5.5 |  |  |  | 5.5 | 5.4 | 5.0 | 5.2 | 5.0 | top one-hand |  |
| 94 | Darkspear Skirmisher's Bludgeon (272091) | 5.5 |  |  |  | 5.5 | 5.3 | 5.0 | 5.2 | 5.0 | top one-hand |  |
| 97 | Willey's Back Scratcher (22404) | 5.5 |  |  |  | 5.5 | 5.3 | 5.0 | 5.2 | 4.9 | top one-hand |  |
| 101 | Fang of the Forlorn (278223) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top one-hand |  |
| 123 | Fist of Stone (17733) | 4.2 |  |  |  | 4.2 | 3.9 | 3.8 | 3.9 | 3.6 | unvalued: unmodelled chance on hit |  |
| 153 | Enchanted Azsharite Felbane Staff (10698) | 2.2 |  |  |  | 2.2 | 2.7 | 2.1 | 2.4 | 2.3 | unvalued: unmodelled use |  |
| 166 | Hammer of the Titans (12796) | 1.9 |  |  |  | 1.9 | 2.2 | 1.8 | 1.9 | 1.9 | unvalued: unmodelled chance on hit |  |
| 175 | Fist of the Damned (10804) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 1.9 | 0.8 | unvalued: unmodelled chance on hit |  |
| 192 | Enchanted Azsharite Felbane Dagger (10697) | 1.0 |  |  |  | 1.0 | 1.2 | 0.9 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 197 | Fist of Stone (17943) | 1.1 |  |  |  | 1.1 | 1.0 | 0.9 | 1.0 | 0.8 | unvalued: unmodelled chance on hit |  |
| 214 | Eskhandar's Right Claw (18203) | 0.0 | -0.1 |  | 0.2 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | set partner |  |
| 226 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 227 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 229 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 234 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 238 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Smoldering Claw (12243) | -0.1 |  |  |  | -0.1 | -0.1 | -0.3 | -0.0 | -0.1 | unvalued: unmodelled chance on hit |  |

## offhand (48 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 6.3 |  |  |  | 6.3 | 5.5 | 5.8 | 5.8 | 5.2 | top |  |
| 1 | High Councillor's Scepter of Stamina (15941, suffix 333) | 6.0 |  |  |  | 6.0 | 5.6 | 5.5 | 5.6 | 5.3 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 5.7 |  |  |  | 5.7 | 6.1 | 7.0 | 7.4 | 5.2 | top |  |
| 2 | Master's Rod of Shadow Protection (15942, suffix 990319) | 6.3 |  |  |  | 6.3 | 5.5 | 5.8 | 5.8 | 5.2 | top |  |
| 2 | Master's Rod of Stamina (15942, suffix 333) | 6.0 |  |  |  | 6.0 | 5.6 | 5.5 | 5.6 | 5.3 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 5.7 |  |  |  | 5.7 | 6.1 | 7.0 | 7.4 | 5.2 | top |  |
| 3 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 6.3 |  |  |  | 6.3 | 5.5 | 5.8 | 5.8 | 5.2 | top |  |
| 3 | Eternal Rod of Stamina (15989, suffix 333) | 6.0 |  |  |  | 6.0 | 5.6 | 5.5 | 5.6 | 5.3 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 5.7 |  |  |  | 5.7 | 6.1 | 7.0 | 7.4 | 5.2 | top |  |
| 4 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 5.8 |  |  |  | 5.8 | 5.0 | 5.2 | 5.2 | 4.8 | top |  |
| 4 | Elegant Scepter of Stamina (15940, suffix 287) | 5.7 |  |  |  | 5.7 | 5.2 | 5.1 | 5.2 | 5.0 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.1 |  |  |  | 5.1 | 5.5 | 6.3 | 6.8 | 4.8 | top |  |
| 5 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 5.8 |  |  |  | 5.8 | 5.0 | 5.2 | 5.2 | 4.8 | top |  |
| 5 | Bonecaster's Star of Stamina (15986, suffix 287) | 5.7 |  |  |  | 5.7 | 5.2 | 5.1 | 5.2 | 5.0 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.1 |  |  |  | 5.1 | 5.5 | 6.3 | 6.8 | 4.8 | top |  |
| 6 | Astral Orb of Shadow Protection (15987, suffix 990414) | 5.8 |  |  |  | 5.8 | 5.0 | 5.2 | 5.2 | 4.8 | top |  |
| 6 | Astral Orb of Stamina (15987, suffix 287) | 5.7 |  |  |  | 5.7 | 5.2 | 5.1 | 5.2 | 5.0 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 5.1 |  |  |  | 5.1 | 5.5 | 6.3 | 6.8 | 4.8 | top |  |
| 7 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 5.8 |  |  |  | 5.8 | 5.0 | 5.2 | 5.2 | 4.8 | top |  |
| 7 | Resplendent Orb of Stamina (15988, suffix 287) | 5.7 |  |  |  | 5.7 | 5.2 | 5.1 | 5.2 | 5.0 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 5.1 |  |  |  | 5.1 | 5.5 | 6.3 | 6.8 | 4.8 | top |  |
| 8 | Tome of the Darkspear Prophecy (272087) | 6.5 |  |  |  | 6.5 | 6.0 | 5.8 | 6.0 | 5.6 | top |  |
| 9 | Tome of Knowledge (13385) | 5.1 |  |  |  | 5.1 | 5.7 | 6.0 | 6.4 | 4.8 | top |  |
| 10 | Abjurer's Crystal of Shadow Protection (9944, suffix 990075) | 5.2 |  |  |  | 5.2 | 4.5 | 4.7 | 4.7 | 4.3 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 4.6 |  |  |  | 4.6 | 5.0 | 5.7 | 6.0 | 4.2 | top |  |
| 11 | Duskwoven Branch of Shadow Protection (15936, suffix 990075) | 5.2 |  |  |  | 5.2 | 4.5 | 4.7 | 4.7 | 4.3 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 4.6 |  |  |  | 4.6 | 5.0 | 5.7 | 6.0 | 4.2 | top |  |
| 12 | Mystical Orb of Stamina (15938, suffix 218) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 4.6 |  |  |  | 4.6 | 5.0 | 5.7 | 6.0 | 4.2 | top |  |
| 13 | Councillor's Scepter of Stamina (15939, suffix 218) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 4.6 |  |  |  | 4.6 | 5.0 | 5.7 | 6.0 | 4.2 | top |  |
| 14 | Opulent Scepter of Stamina (15984, suffix 218) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 4.6 |  |  |  | 4.6 | 5.0 | 5.7 | 6.0 | 4.2 | top |  |
| 15 | Arachnidian Branch of Stamina (15985, suffix 218) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 4.6 |  |  |  | 4.6 | 5.0 | 5.7 | 6.0 | 4.2 | top |  |
| 16 | Despair's End (278405) | 5.7 |  |  |  | 5.7 | 5.2 | 5.2 | 5.2 | 5.0 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 4.1 |  |  |  | 4.1 | 4.5 | 5.0 | 5.4 | 3.8 | top |  |
| 18 | Bloodwoven Rod of Shadow Protection (15982, suffix 990208) | 4.7 |  |  |  | 4.7 | 4.0 | 4.2 | 4.2 | 3.9 | top |  |
| 18 | Bloodwoven Rod of Stamina (15982, suffix 188) | 4.5 |  |  |  | 4.5 | 4.2 | 4.1 | 4.2 | 4.0 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 4.1 |  |  |  | 4.1 | 4.5 | 5.0 | 5.4 | 3.8 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 4.1 |  |  |  | 4.1 | 4.5 | 5.0 | 5.4 | 3.8 | top |  |
| 20 | Brightly Glowing Stone (18523) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top |  |
| 21 | Tome of the Darkspear Prophecy (272088) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | 4.9 | 4.7 | top |  |
| 22 | Skull of Burning Shadows (13524) | 2.9 |  |  |  | 2.9 | 5.2 | 1.8 | 2.5 | 2.1 | top |  |
| 23 | Faintly Glowing Orb (279912) | 4.9 |  |  |  | 4.9 | 4.5 | 4.5 | 4.5 | 4.3 | top |  |
| 28 | Furbolg Medicine Pouch (16768) | 3.8 |  |  |  | 3.8 | 3.5 | 3.4 | 3.5 | 3.3 | unvalued: unmodelled use |  |
| 59 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 68 | Lapidis Tankard of Tidesippe (4696) | -2.0 |  |  |  | -2.0 | -3.1 | -4.3 | -4.8 | -2.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | top, guide |  |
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

