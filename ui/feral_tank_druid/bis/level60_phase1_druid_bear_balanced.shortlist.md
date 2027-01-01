# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e9af9142670403bebd52`, in 2m59s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 411.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 3.9850, Hit 2.7576, MeleeHaste 1.1402, Defense 1.0808, Crit 1.0145, Expertise 0.6480
- below 8% hit: Dodge 3.7825, Hit 3.3291, Crit 1.7349, Expertise 1.2848, Defense 0.9781, Agility 0.4128
- above 8% hit: Dodge 2.8213, Crit 1.4365, Expertise -1.1180, Defense 0.8923, Agility 0.3474, Stamina 0.3092
- below 440 Defense: Crit 1.8224, Hit 1.2498, Dodge 1.2273, MeleeHaste 0.9941, Defense 0.7330, Expertise 0.5859
- above 440 Defense: Dodge 5.9089, Hit 2.3730, MeleeHaste 1.9027, Expertise 1.8383, Crit 1.0934, Defense 0.8067

## head (35 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 47.0 |  |  | 3.8 | 50.7 | 48.5 | 46.0 | 42.0 | 47.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mask of the Dreadmother (278936) | 47.8 |  |  |  | 47.8 | 45.5 | 43.0 | 39.5 | 42.9 | top |  |
| 3 | Roostkeeper's Visage (278273) | 46.1 |  |  |  | 46.1 | 44.5 | 40.6 | 40.0 | 41.5 | top |  |
| 4 | Hood of Fractured Halls (278972) | 41.4 |  |  |  | 41.4 | 41.5 | 34.0 | 33.1 | 38.5 | top |  |
| 5 | Feralheart Faceguard (226801) | 40.5 |  |  | 0.8 | 41.4 | 39.8 | 38.0 | 35.7 | 38.1 | top, guide |  |
| 6 | Mask of Festering Madness (278237) | 41.0 |  |  |  | 41.0 | 40.4 | 33.9 | 31.9 | 38.2 | top |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 39.4 |  |  |  | 39.4 | 40.4 | 35.5 | 34.8 | 38.2 | top |  |
| 8 | Outlaw's Collar (279253) | 39.9 |  |  |  | 39.9 | 39.0 | 36.9 | 34.9 | 38.0 | top, guide |  |
| 9 | Warbear Helm (252485) | 37.0 |  |  |  | 37.0 | 35.6 | 33.8 | 32.2 | 35.1 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 36.1 |  |  | 0.8 | 37.0 | 36.0 | 34.4 | 32.0 | 34.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Grovekeeper Cowl (280998) | 31.2 |  |  | 2.7 | 33.9 | 33.2 | 29.9 | 30.4 | 30.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Shapeshifter's Helm (270117) | 33.9 |  |  |  | 33.9 | 32.0 | 30.2 | 26.6 | 30.3 | top |  |
| 13 | Bone Ring Helm (14539) | 33.8 |  |  |  | 33.8 | 32.1 | 30.9 | 29.6 | 30.9 | top, guide |  |
| 14 | Feralheart Cap (226792) | 32.7 |  |  | 0.8 | 33.5 | 33.5 | 31.6 | 29.6 | 31.7 | top |  |
| 15 | Shadowcraft Cap (16707) | 32.4 |  |  | 1.1 | 33.5 | 32.1 | 30.5 | 27.9 | 31.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mask of the Unforgiven (13404) | 32.5 |  |  |  | 32.5 | 33.0 | 25.7 | 26.9 | 28.1 | top, guide |  |
| 17 | Starsong Circlet (278457) | 32.5 |  |  |  | 32.5 | 32.4 | 26.2 | 27.1 | 28.7 | top |  |
| 18 | Ghostshroud (11925) | 31.4 |  |  |  | 31.4 | 30.3 | 28.2 | 25.9 | 29.4 | top |  |
| 19 | Felhide Cap (18325) | 30.8 |  |  |  | 30.8 | 29.1 | 27.2 | 24.7 | 28.8 | top |  |
| 20 | Tattered Leather Hood (18698) | 30.8 |  |  |  | 30.8 | 29.9 | 25.8 | 25.6 | 28.6 | top, guide |  |
| 21 | Supreme Crown of the Champion (15439, suffix 990575) | 29.6 |  |  |  | 29.6 | 28.4 | 27.4 | 26.1 | 26.1 | top |  |
| 21 | Supreme Crown of the Monkey (15439, suffix 638) | 29.9 |  |  |  | 29.9 | 28.6 | 27.2 | 24.6 | 28.3 | top |  |
| 25 | Stormrage Cover (16900) | 29.1 |  |  |  | 29.1 | 28.2 | 27.2 | 26.8 | 25.8 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cowl of Winter's Grace (278313) | 28.1 |  |  |  | 28.1 | 27.6 | 27.2 | 27.0 | 25.6 | top |  |
| 30 | Grovekeeper Cover (280977) | 27.3 |  |  |  | 27.3 | 26.1 | 26.2 | 25.4 | 24.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Feralheart Headdress (226786) | 23.6 |  |  | 0.8 | 24.4 | 24.4 | 23.9 | 23.6 | 22.2 | set partner |  |
| 42 | Feralheart Cowl (226773) | 23.2 |  |  | 0.8 | 24.1 | 24.0 | 23.6 | 23.4 | 21.8 | set partner |  |
| 47 | Defias Enforcer's Mask (287019) | 23.2 |  |  |  | 23.2 | 23.2 | 20.3 | 21.8 | 22.6 | guide: set not in the sim |  |
| 54 | Wildheart Cowl (16720) | 19.9 |  |  | 1.1 | 21.0 | 20.6 | 20.4 | 19.7 | 18.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mask (16698) | 13.4 |  |  | 0.8 | 14.2 | 13.6 | 13.4 | 13.3 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Crown (16693) | 12.7 |  |  | 0.8 | 13.5 | 12.9 | 12.8 | 12.7 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | The Postmaster's Band (13390) | 11.4 |  |  | 1.1 | 12.6 | 12.1 | 12.0 | 11.8 | 11.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 103 | Magister's Crown (16686) | 11.6 |  |  | 0.8 | 12.4 | 12.0 | 11.8 | 11.7 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Cowl (20408) | 7.0 |  |  |  | 7.0 | 6.9 | 7.0 | 6.5 | 6.0 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 16.8 |  |  |  | 16.8 | 15.7 | 13.7 | 11.9 | 17.6 | top |  |
| 2 | Talisman of Evasion (13177) | 13.9 |  |  |  | 13.9 | 12.9 | 10.9 | 7.5 | 14.4 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 14.2 |  |  |  | 14.2 | 13.1 | 11.4 | 8.7 | 12.4 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 13.7 |  |  |  | 13.7 | 13.9 | 7.7 | 8.6 | 13.4 | top, current |  |
| 5 | Amulet of the Darkmoon (19491) | 13.0 |  |  |  | 13.0 | 12.4 | 10.7 | 8.9 | 13.5 | top, guide |  |
| 6 | Medallion of Grand Marshal Morris (13091) | 13.3 |  |  |  | 13.3 | 12.1 | 11.1 | 9.7 | 10.7 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 13.2 |  |  |  | 13.2 | 13.0 | 9.5 | 11.0 | 13.2 | top |  |
| 8 | Horn of Ve'han (275736) | 12.7 |  |  |  | 12.7 | 12.5 | 7.7 | 8.7 | 10.9 | top, guide |  |
| 9 | Locket of Forbidden Love (279498) | 10.2 |  |  |  | 10.2 | 11.3 | 7.6 | 9.1 | 11.8 | top |  |
| 10 | Verek's Collar (11755) | 10.4 |  |  |  | 10.4 | 9.8 | 8.2 | 6.5 | 11.7 | top |  |
| 11 | Skywarden Pendant (278298) | 11.2 |  |  |  | 11.2 | 11.6 | 7.2 | 7.3 | 11.1 | top |  |
| 12 | Sentinel's Medallion (19538) | 10.2 |  |  |  | 10.2 | 9.5 | 8.3 | 7.0 | 10.6 | top |  |
| 13 | Gorget of Remorse (278475) | 8.9 |  |  |  | 8.9 | 9.8 | 4.8 | 7.8 | 10.3 | top |  |
| 14 | Onyxia Tooth Pendant (18404) | 9.8 |  |  |  | 9.8 | 10.3 | 6.5 | 7.5 | 9.7 | top |  |
| 15 | Mark of Captivity (287024) | 10.2 |  |  |  | 10.2 | 9.4 | 8.6 | 8.2 | 8.9 | top |  |
| 16 | Prismatic Pendant of Eluding (12048, suffix 1773) | 7.9 |  |  |  | 7.9 | 7.5 | 6.0 | 3.4 | 10.0 | top |  |
| 16 | Prismatic Pendant of the Champion (12048, suffix 990417) | 8.3 |  |  |  | 8.3 | 7.8 | 7.1 | 7.0 | 7.8 | top |  |
| 16 | Prismatic Pendant of the Defender (12048, suffix 990423) | 8.7 |  |  |  | 8.7 | 7.8 | 7.3 | 7.0 | 7.8 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 9.6 |  |  |  | 9.6 | 9.1 | 8.0 | 7.6 | 9.9 | top |  |
| 18 | Jungle Necklace of Eluding (12046, suffix 1769) | 7.5 |  |  |  | 7.5 | 7.1 | 5.6 | 3.1 | 9.6 | top |  |
| 18 | Jungle Necklace of the Defender (12046, suffix 990424) | 8.3 |  |  |  | 8.3 | 7.5 | 7.0 | 6.7 | 7.4 | top |  |
| 19 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 7.0 |  |  |  | 7.0 | 6.7 | 5.2 | 2.9 | 9.1 | top |  |
| 20 | Swamp Pendant of Eluding (12045, suffix 1766) | 7.0 |  |  |  | 7.0 | 6.7 | 5.2 | 2.9 | 9.1 | top |  |
| 22 | Sentinel's Medallion (19539) | 8.2 |  |  |  | 8.2 | 7.6 | 6.7 | 5.5 | 8.5 | top |  |
| 23 | Vermilion Necklace of the Defender (12027, suffix 990424) | 8.3 |  |  |  | 8.3 | 7.5 | 7.0 | 6.7 | 7.4 | top |  |
| 24 | Granite Necklace of the Defender (12036, suffix 990424) | 8.3 |  |  |  | 8.3 | 7.5 | 7.0 | 6.7 | 7.4 | top |  |
| 25 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 8.0 |  |  |  | 8.0 | 7.2 | 6.7 | 6.3 | 7.0 | top |  |
| 26 | Obsidian Pendant of the Defender (12035, suffix 990244) | 8.0 |  |  |  | 8.0 | 7.2 | 6.7 | 6.3 | 7.0 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 7.5 |  |  |  | 7.5 | 7.6 | 4.1 | 5.7 | 7.3 | top |  |
| 32 | Whisperchain Amulet (278453) | 7.2 |  |  |  | 7.2 | 7.6 | 6.1 | 7.3 | 6.9 | top |  |
| 34 | Riptide Pendant (278933) | 6.4 |  |  |  | 6.4 | 7.2 | 6.2 | 7.0 | 6.8 | top |  |
| 35 | Beads of Ogre Might (22150) | 6.5 |  |  |  | 6.5 | 7.0 | 3.4 | 4.8 | 6.2 | guide |  |
| 36 | Eskhandar's Collar (18205) | 6.5 |  |  |  | 6.5 | 7.0 | 6.2 | 7.0 | 6.8 | top |  |
| 67 | Lei of Lilies (1315) | 3.6 |  |  |  | 3.6 | 3.3 | 3.1 | 3.4 | 3.8 | unvalued: unmodelled use |  |

## shoulder (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 42.1 |  |  | 3.8 | 45.9 | 43.9 | 42.0 | 39.0 | 41.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 43.1 |  |  |  | 43.1 | 40.9 | 38.6 | 35.4 | 38.1 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 36.2 |  |  | 3.8 | 40.0 | 38.3 | 36.7 | 34.4 | 36.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 39.0 |  |  |  | 39.0 | 38.1 | 33.8 | 34.0 | 35.6 | top |  |
| 5 | Highlander's Leather Shoulders (20059) | 34.9 |  |  | 1.0 | 35.9 | 34.9 | 33.4 | 30.4 | 33.6 | top |  |
| 6 | Feralheart Pauldrons (226798) | 33.2 |  |  | 0.8 | 34.0 | 32.7 | 31.4 | 29.1 | 30.6 | top, guide |  |
| 7 | Theramore Pauldrons (271955) | 33.7 |  |  |  | 33.7 | 33.1 | 31.1 | 27.6 | 31.9 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 33.5 |  |  |  | 33.5 | 32.6 | 28.3 | 26.7 | 30.9 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 32.2 |  |  | 1.0 | 33.2 | 32.4 | 31.3 | 29.0 | 30.9 | top |  |
| 10 | Grovekeeper Mantle (280993) | 31.8 |  |  | 0.8 | 32.5 | 31.6 | 30.4 | 28.8 | 30.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Twin Fang Mantle (278660) | 32.5 |  |  |  | 32.5 | 32.0 | 28.9 | 27.4 | 30.2 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 27.6 |  |  | 1.1 | 28.6 | 27.7 | 25.6 | 22.8 | 26.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Wyrmtongue Shoulders (13358) | 28.4 |  |  |  | 28.4 | 27.2 | 25.8 | 22.6 | 26.7 | top |  |
| 14 | Grovekeeper Mantle (273890) | 27.4 |  |  | 0.8 | 28.2 | 27.4 | 26.4 | 25.1 | 26.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 27.9 |  |  |  | 27.9 | 26.9 | 25.7 | 24.1 | 26.1 | top |  |
| 16 | Grovekeeper Shoulderpads (280999) | 24.6 |  |  | 2.7 | 27.3 | 26.3 | 26.1 | 24.9 | 24.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Spaulders of the Unseen (13116) | 26.6 |  |  |  | 26.6 | 25.6 | 24.2 | 20.9 | 24.8 | top |  |
| 18 | Feralheart Epaulets (226790) | 25.1 |  |  | 0.8 | 25.9 | 25.7 | 24.6 | 23.1 | 24.1 | top |  |
| 19 | Death's Clutch (14503) | 25.3 |  |  |  | 25.3 | 25.1 | 22.2 | 21.1 | 23.2 | top |  |
| 20 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 25.1 |  |  |  | 25.1 | 24.1 | 23.3 | 21.1 | 23.3 | top, guide |  |
| 21 | Dark Warder's Pauldrons (22241) | 24.7 |  |  |  | 24.7 | 24.1 | 22.8 | 20.2 | 23.1 | top |  |
| 23 | Grovekeeper Shoulderpads (273886) | 21.7 |  |  | 2.7 | 24.4 | 23.6 | 23.4 | 22.1 | 21.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Truestrike Shoulders (12927) | 23.3 |  |  |  | 23.3 | 23.9 | 18.7 | 19.9 | 20.8 | guide |  |
| 28 | Grovekeeper Pauldrons (280976) | 23.8 |  |  |  | 23.8 | 22.9 | 22.9 | 22.1 | 21.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Sunken Spaulders (278442) | 23.6 |  |  |  | 23.6 | 23.6 | 23.2 | 22.9 | 21.4 | top |  |
| 31 | Stormshroud Shoulders (15058) | 23.4 |  |  | 0.1 | 23.4 | 23.3 | 22.1 | 20.2 | 23.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Mantle of Malignant Ascension (279482) | 23.4 |  |  |  | 23.4 | 23.4 | 23.1 | 22.6 | 20.9 | top |  |
| 38 | Feralheart Spaulders (226778) | 21.9 |  |  | 0.8 | 22.8 | 22.8 | 19.5 | 19.9 | 20.2 | set partner |  |
| 45 | Grovekeeper Pauldrons (273894) | 20.9 |  |  |  | 20.9 | 20.1 | 20.1 | 19.4 | 18.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Feralheart Mantle (226785) | 19.6 |  |  | 0.8 | 20.4 | 19.8 | 19.8 | 19.1 | 18.2 | set partner |  |
| 54 | Defias Enforcer's Shoulderpads (276741) | 19.4 |  |  |  | 19.4 | 19.4 | 18.9 | 18.6 | 17.8 | unvalued: set not in the sim |  |
| 58 | Wildheart Spaulders (16718) | 17.4 |  |  | 1.1 | 18.5 | 17.9 | 18.0 | 17.3 | 16.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 12.2 |  |  | 0.8 | 13.1 | 12.5 | 12.3 | 12.2 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Mantle (16689) | 9.3 |  |  | 0.8 | 10.2 | 9.9 | 9.8 | 9.6 | 9.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 8.6 |  |  | 0.8 | 9.4 | 9.2 | 9.2 | 8.8 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | 6.0 | 5.5 | unvalued: set not in the sim |  |

## back (26 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 21.3 |  |  |  | 21.3 | 20.8 | 16.6 | 17.5 | 19.2 | top, current |  |
| 2 | Shifting Cloak (18511) | 19.7 |  |  |  | 19.7 | 18.7 | 16.6 | 12.9 | 21.2 | top |  |
| 3 | Omenfur Pelt (278962) | 20.7 |  |  |  | 20.7 | 20.6 | 15.1 | 14.4 | 19.8 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 19.3 |  |  |  | 19.3 | 19.4 | 14.6 | 16.1 | 18.6 | top |  |
| 5 | Cloak of the Unerring (278412) | 17.9 |  |  |  | 17.9 | 18.1 | 13.8 | 14.3 | 16.9 | top |  |
| 6 | Redoubt Cloak (18495) | 18.1 |  |  |  | 18.1 | 16.8 | 15.9 | 14.9 | 15.6 | top, guide |  |
| 7 | Phantom Commander Cloak (278259) | 16.4 |  |  |  | 16.4 | 15.8 | 14.2 | 11.3 | 15.8 | top |  |
| 8 | Shroud of Bygone Thrones (278514) | 15.9 |  |  |  | 15.9 | 15.4 | 14.2 | 13.1 | 15.5 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 15.6 |  |  |  | 15.6 | 14.9 | 14.1 | 13.2 | 15.0 | top, guide |  |
| 10 | Shadow Prowler's Cloak (22269) | 15.3 |  |  |  | 15.3 | 14.5 | 13.3 | 11.5 | 14.9 | top |  |
| 11 | Stalwart Cloak (272415) | 15.1 |  |  |  | 15.1 | 15.1 | 11.7 | 12.7 | 13.8 | top, guide |  |
| 12 | Eskhandar's Pelt (18204) | 13.8 |  |  |  | 13.8 | 14.8 | 10.9 | 12.4 | 12.8 | top |  |
| 13 | Cloak of Warding (18413) | 14.8 |  |  |  | 14.8 | 14.1 | 14.0 | 12.2 | 12.1 | top, guide |  |
| 14 | Bloodmoon Cloak (12967) | 14.6 |  |  |  | 14.6 | 13.4 | 13.1 | 12.8 | 13.4 | top |  |
| 15 | Predator's Shroud (287044) | 14.4 |  |  |  | 14.4 | 13.7 | 12.8 | 11.9 | 14.0 | top |  |
| 16 | The Emperor's New Cape (11930) | 14.2 |  |  |  | 14.2 | 13.3 | 12.5 | 11.8 | 13.8 | top |  |
| 17 | Drape of the Black Thorn (278215) | 13.1 |  |  |  | 13.1 | 13.5 | 12.7 | 13.2 | 12.6 | top |  |
| 18 | Cloak of the Honor Guard (20073) | 13.4 |  |  |  | 13.4 | 13.2 | 12.3 | 11.8 | 12.8 | top |  |
| 19 | Blisterbane Wrap (12552) | 12.9 |  |  |  | 12.9 | 12.4 | 10.8 | 9.2 | 12.2 | top |  |
| 21 | Adventurer's Cape of the Defender (10258, suffix 990424) | 12.7 |  |  |  | 12.7 | 11.8 | 11.3 | 10.8 | 11.1 | top |  |
| 24 | Astral Veil (278539) | 12.5 |  |  |  | 12.5 | 12.7 | 9.0 | 10.2 | 11.3 | top |  |
| 25 | Howler's Furs (272414) | 12.2 |  |  |  | 12.2 | 12.7 | 9.0 | 10.1 | 11.2 | top, guide |  |
| 26 | Cape of the Black Baron (13340) | 12.6 |  |  |  | 12.6 | 12.3 | 11.2 | 9.2 | 12.1 | top |  |
| 28 | Fel Cape (279269) | 12.4 |  |  |  | 12.4 | 12.5 | 11.9 | 12.4 | 11.9 | top |  |
| 39 | Phantasmal Cloak (18689) | 12.0 |  |  |  | 12.0 | 11.8 | 11.4 | 11.2 | 11.2 | top |  |
| 40 | Chromatic Cloak (18509) | 11.8 |  |  |  | 11.8 | 11.8 | 10.7 | 11.5 | 10.5 | top |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 51.4 |  |  | 3.8 | 55.1 | 52.9 | 50.8 | 47.3 | 49.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 53.7 |  |  |  | 53.7 | 51.8 | 49.0 | 44.8 | 47.4 | top |  |
| 3 | Tunic of the Restless (278449) | 49.4 |  |  |  | 49.4 | 48.3 | 41.1 | 38.6 | 45.5 | top |  |
| 4 | Feralheart Armor (226804) | 46.9 |  |  | 0.8 | 47.7 | 46.0 | 44.1 | 41.1 | 43.5 | top, guide |  |
| 5 | Scarletfang Vest (278935) | 45.7 |  |  |  | 45.7 | 46.2 | 35.0 | 33.4 | 43.4 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 45.7 |  |  |  | 45.7 | 44.9 | 39.2 | 36.4 | 42.9 | top |  |
| 7 | Grovekeeper Leathers (280994) | 44.6 |  |  | 0.8 | 45.4 | 44.0 | 42.1 | 38.8 | 42.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 42.0 |  |  |  | 42.0 | 42.9 | 37.4 | 36.2 | 39.0 | top |  |
| 9 | Dawn Armor (252483) | 40.8 |  |  |  | 40.8 | 40.9 | 35.2 | 31.2 | 37.9 | top |  |
| 10 | Songbird Blouse (13378) | 39.8 |  |  |  | 39.8 | 38.1 | 36.4 | 33.6 | 35.6 | top, guide |  |
| 11 | Shadowcraft Tunic (16721) | 38.0 |  |  | 1.1 | 39.0 | 38.0 | 33.8 | 30.9 | 36.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Grovekeeper Vest (281000) | 36.1 |  |  | 2.7 | 38.9 | 38.4 | 34.2 | 34.6 | 34.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Feralheart Tunic (226795) | 36.0 |  |  | 0.8 | 36.9 | 36.7 | 35.0 | 32.9 | 34.4 | top |  |
| 14 | Hyena Hide Jerkin (18478) | 36.0 |  |  |  | 36.0 | 34.2 | 32.6 | 29.1 | 31.9 | top |  |
| 15 | Ghansurok Hide Tunic (275708) | 35.5 |  |  |  | 35.5 | 34.0 | 32.5 | 28.5 | 32.8 | top |  |
| 16 | Timbermaw Tunic (252484) | 33.1 |  |  |  | 33.1 | 33.9 | 31.9 | 28.9 | 30.5 | top, guide |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 33.8 |  |  |  | 33.8 | 32.5 | 31.4 | 29.9 | 29.6 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 33.6 |  |  |  | 33.6 | 32.2 | 30.9 | 28.1 | 31.4 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 33.8 |  |  |  | 33.8 | 32.5 | 31.4 | 29.9 | 29.6 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 33.6 |  |  |  | 33.6 | 32.2 | 30.9 | 28.1 | 31.4 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 33.1 |  |  |  | 33.1 | 31.8 | 30.8 | 29.3 | 29.0 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 33.5 |  |  |  | 33.5 | 32.0 | 30.6 | 27.9 | 31.2 | top |  |
| 20 | Demonhide Harness (278608) | 33.4 |  |  |  | 33.4 | 32.9 | 32.5 | 31.9 | 30.1 | top |  |
| 21 | Grovekeeper Chestguard (280974) | 33.0 |  |  |  | 33.0 | 31.6 | 31.7 | 30.6 | 29.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Nightshade Tunic of the Champion (10220, suffix 990575) | 32.8 |  |  |  | 32.8 | 31.4 | 30.5 | 28.9 | 28.7 | top |  |
| 24 | Defias Enforcer's Chest (287020) | 32.5 |  |  |  | 32.5 | 31.6 | 29.9 | 26.6 | 30.4 | top, unvalued: set not in the sim |  |
| 28 | Feralheart Embrace (226783) | 30.1 |  |  | 0.8 | 30.9 | 30.1 | 30.2 | 28.8 | 27.6 | set partner |  |
| 38 | Cadaverous Armor (14637) | 27.6 |  |  | 1.3 | 28.9 | 28.9 | 27.8 | 26.1 | 27.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Feralheart Vest (226776) | 27.8 |  |  | 0.8 | 28.6 | 27.6 | 27.4 | 25.9 | 25.1 | set partner |  |
| 52 | Wildheart Vest (16706) | 24.4 |  |  | 1.1 | 25.4 | 24.6 | 24.7 | 23.7 | 22.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Stormshroud Armor (15056) | 24.2 |  |  | 0.1 | 24.2 | 25.1 | 23.9 | 21.8 | 23.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 94 | Dreadmist Robe (16700) | 17.7 |  |  | 0.8 | 18.6 | 17.6 | 17.2 | 16.9 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | The Postmaster's Tunic (13388) | 14.4 |  |  | 1.1 | 15.5 | 14.9 | 14.8 | 14.6 | 14.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Robe (16690) | 14.7 |  |  | 0.8 | 15.5 | 14.9 | 14.8 | 14.5 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 13.2 |  |  | 0.8 | 14.1 | 13.6 | 13.6 | 13.2 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | 8.0 | 7.2 | unvalued: set not in the sim |  |

## wrist (30 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 26.6 |  |  |  | 26.6 | 26.4 | 20.3 | 19.5 | 24.9 | top, current |  |
| 2 | Destructive Bindings (278948) | 24.9 |  |  |  | 24.9 | 23.7 | 18.8 | 19.9 | 24.1 | top |  |
| 3 | Astral Bindings (278300) | 24.2 |  |  |  | 24.2 | 23.6 | 20.5 | 21.1 | 22.5 | top |  |
| 4 | Stillwind's Bindings (278502) | 24.1 |  |  |  | 24.1 | 23.8 | 19.5 | 18.6 | 22.5 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 21.9 |  |  |  | 21.9 | 21.3 | 19.8 | 17.3 | 20.9 | top |  |
| 6 | Feralheart Wristguards (226796) | 20.9 |  |  | 0.8 | 21.8 | 20.8 | 19.8 | 18.8 | 19.9 | top, guide |  |
| 7 | Magistrate's Cuffs (18726) | 21.2 |  |  |  | 21.2 | 19.8 | 19.1 | 17.8 | 18.2 | top |  |
| 8 | Bands of the Abyss (278435) | 21.1 |  |  |  | 21.1 | 20.5 | 19.1 | 16.9 | 20.1 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 19.3 |  |  |  | 19.3 | 18.7 | 17.4 | 15.2 | 18.4 | top |  |
| 10 | Malefic Bracers (18700) | 18.6 |  |  |  | 18.6 | 17.6 | 16.9 | 15.8 | 17.2 | top, guide |  |
| 11 | Shadowcraft Bracers (16710) | 17.1 |  |  | 1.1 | 18.1 | 17.4 | 16.4 | 14.3 | 17.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Yeti Hide Bracers (19113) | 17.9 |  |  |  | 17.9 | 17.2 | 16.4 | 15.4 | 16.9 | top |  |
| 13 | Blackmist Armguards (12966) | 17.6 |  |  |  | 17.6 | 17.8 | 13.7 | 14.9 | 15.8 | top, guide |  |
| 14 | Feralheart Bands (226788) | 16.6 |  |  | 0.8 | 17.4 | 17.1 | 16.2 | 15.1 | 16.4 | top |  |
| 15 | Bracers of the Eclipse (18375) | 17.3 |  |  |  | 17.3 | 16.9 | 15.8 | 14.5 | 16.4 | top |  |
| 16 | Wristguards of Renown (22204) | 17.2 |  |  |  | 17.2 | 16.7 | 15.7 | 14.4 | 16.3 | top |  |
| 17 | Deepfury Bracers (13120) | 16.1 |  |  |  | 16.1 | 15.6 | 14.6 | 12.5 | 15.2 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 16.1 |  |  |  | 16.1 | 15.4 | 14.1 | 13.0 | 14.8 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 16.0 |  |  |  | 16.0 | 14.9 | 14.5 | 13.2 | 15.1 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 15.4 |  |  |  | 15.4 | 14.8 | 14.2 | 13.7 | 13.7 | top |  |
| 20 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 15.6 |  |  |  | 15.6 | 14.9 | 14.2 | 12.8 | 14.8 | top |  |
| 21 | Dreamsap Wristguards (278542) | 15.3 |  |  |  | 15.3 | 15.5 | 12.3 | 12.9 | 13.6 | top |  |
| 22 | Mighty Armsplints of the Champion (10147, suffix 990421) | 15.3 |  |  |  | 15.3 | 14.7 | 14.2 | 13.6 | 13.6 | top |  |
| 23 | Supreme Bracers of the Champion (15436, suffix 990421) | 15.3 |  |  |  | 15.3 | 14.7 | 14.2 | 13.6 | 13.6 | top |  |
| 40 | Feralheart Wraps (226775) | 11.7 |  |  | 0.8 | 12.6 | 12.2 | 12.2 | 11.8 | 11.3 | set partner |  |
| 41 | Feralheart Bindings (226782) | 11.7 |  |  | 0.8 | 12.6 | 12.2 | 12.2 | 11.8 | 11.3 | set partner |  |
| 57 | Wildheart Bracers (16714) | 8.4 |  |  | 1.1 | 9.4 | 9.5 | 9.4 | 8.9 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Bracers (16703) | 7.5 |  |  | 0.8 | 8.4 | 8.0 | 7.8 | 7.9 | 8.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Bracers (16697) | 6.5 |  |  | 0.8 | 7.3 | 7.0 | 6.9 | 6.8 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Magister's Bindings (16683) | 6.4 |  |  | 0.8 | 7.2 | 7.0 | 6.8 | 6.5 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 35.0 |  |  | 3.8 | 38.7 | 37.9 | 33.9 | 34.0 | 35.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Gloves of Bitter Service (278464) | 36.8 |  |  |  | 36.8 | 36.5 | 29.6 | 30.2 | 32.5 | top |  |
| 3 | Mooncrusher Handguards (278924) | 35.6 |  |  |  | 35.6 | 34.9 | 31.0 | 31.1 | 32.7 | top |  |
| 4 | Talons of the Iron Raven (279503) | 35.1 |  |  |  | 35.1 | 35.3 | 28.7 | 29.3 | 33.7 | top |  |
| 5 | Feralheart Grips (226802) | 33.2 |  |  | 0.8 | 34.1 | 32.5 | 30.1 | 26.4 | 32.6 | top, guide |  |
| 6 | Grovekeeper Gauntlets (273897) | 29.5 |  |  | 3.8 | 33.2 | 32.5 | 29.3 | 29.4 | 30.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Theramore Gloves (271948) | 32.1 |  |  |  | 32.1 | 31.0 | 28.9 | 25.4 | 30.8 | top |  |
| 8 | Godhunter Grips (278390) | 31.6 |  |  |  | 31.6 | 31.1 | 27.7 | 25.7 | 29.8 | top |  |
| 9 | Gloves of Stolen Divinity (280209) | 31.3 |  |  |  | 31.3 | 31.1 | 29.1 | 26.4 | 29.7 | top |  |
| 10 | Grovekeeper Mitts (280997) | 29.8 |  |  | 0.8 | 30.5 | 29.6 | 28.1 | 25.9 | 28.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 29.6 |  |  |  | 29.6 | 28.2 | 26.4 | 23.1 | 27.1 | top |  |
| 12 | Plaguebat Fur Gloves (18744) | 28.1 |  |  |  | 28.1 | 26.8 | 24.6 | 22.5 | 25.1 | top |  |
| 13 | Theramore Gloves (271949) | 27.5 |  |  |  | 27.5 | 26.6 | 24.8 | 21.8 | 26.2 | top |  |
| 14 | Grovekeeper Mitts (273889) | 26.1 |  |  | 0.8 | 26.9 | 26.0 | 24.8 | 22.8 | 25.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Vaelorian's Clutches (278264) | 26.8 |  |  |  | 26.8 | 25.7 | 24.6 | 22.1 | 25.1 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 26.1 |  |  |  | 26.1 | 25.1 | 24.1 | 21.9 | 24.4 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 26.2 |  |  |  | 26.2 | 25.1 | 24.2 | 21.8 | 24.5 | top, guide |  |
| 17 | Songwood Grasps (278941) | 25.4 |  |  |  | 25.4 | 24.7 | 18.2 | 21.1 | 23.4 | top |  |
| 18 | Grovekeeper Grips (281003) | 21.3 |  |  | 2.7 | 24.0 | 23.1 | 23.1 | 22.5 | 21.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Timbermaw Brawlers (19049) | 23.5 |  |  |  | 23.5 | 23.1 | 21.7 | 19.7 | 22.1 | top |  |
| 20 | Shadowcraft Gloves (16712) | 22.4 |  |  | 1.1 | 23.4 | 22.8 | 21.6 | 19.6 | 22.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Feralheart Fists (226793) | 22.1 |  |  | 0.8 | 23.0 | 22.5 | 21.4 | 19.6 | 21.6 | set partner |  |
| 23 | Rothide Handguards (278430) | 22.7 |  |  |  | 22.7 | 21.9 | 20.8 | 20.8 | 20.2 | top |  |
| 25 | Grovekeeper Handguards (280965) | 22.3 |  |  |  | 22.3 | 22.1 | 21.8 | 21.6 | 20.2 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Grovekeeper Grips (273885) | 18.7 |  |  | 2.7 | 21.4 | 20.6 | 20.6 | 20.1 | 19.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (273893) | 19.8 |  |  |  | 19.8 | 19.6 | 19.4 | 19.2 | 17.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Cadaverous Gloves (14640) | 18.1 |  |  | 1.3 | 19.4 | 19.4 | 18.9 | 18.3 | 17.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 54 | Stormshroud Gloves (21278) | 15.9 |  |  | 0.1 | 15.9 | 17.1 | 13.7 | 14.4 | 13.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Feralheart Hands (226777) | 16.1 |  |  | 0.8 | 16.9 | 16.4 | 16.3 | 15.8 | 15.2 | set partner |  |
| 59 | Feralheart Gauntlets (226784) | 15.7 |  |  | 0.8 | 16.6 | 16.0 | 16.0 | 15.4 | 14.8 | set partner |  |
| 79 | Dreadmist Wraps (16705) | 13.3 |  |  | 0.8 | 14.2 | 14.2 | 10.8 | 11.9 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Gloves (16717) | 11.7 |  |  | 1.1 | 12.8 | 12.6 | 12.8 | 11.9 | 10.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Gloves (16684) | 8.7 |  |  | 0.8 | 9.6 | 9.2 | 9.1 | 8.9 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Gloves (16692) | 8.7 |  |  | 0.8 | 9.6 | 9.2 | 9.1 | 8.9 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 44.5 |  |  |  | 44.5 | 42.0 | 39.0 | 33.8 | 39.7 | top, current |  |
| 2 | Lover's Guile (278965) | 32.8 |  |  |  | 32.8 | 32.4 | 26.7 | 25.4 | 30.9 | top |  |
| 3 | Feralheart Waistguard (226797) | 30.6 |  |  | 0.8 | 31.4 | 29.9 | 28.2 | 26.0 | 28.2 | top, guide |  |
| 4 | Veilpiercer Girdle (280070) | 28.8 |  |  |  | 28.8 | 27.1 | 25.6 | 22.9 | 24.9 | top |  |
| 5 | Shifter's Belt (272396) | 27.6 |  |  |  | 27.6 | 26.8 | 24.8 | 21.7 | 26.4 | top, guide |  |
| 6 | Moonsplitter Cord (278308) | 26.6 |  |  |  | 26.6 | 27.1 | 22.2 | 20.2 | 24.9 | top |  |
| 7 | Nagmara's Whipping Belt (11866) | 25.6 |  |  |  | 25.6 | 24.2 | 23.1 | 21.4 | 21.9 | top |  |
| 8 | Dinosaur Hide Belt (287040) | 25.2 |  |  |  | 25.2 | 24.1 | 23.2 | 21.4 | 23.7 | top, guide |  |
| 9 | Vosh'gajin's Strand (13962) | 24.2 |  |  |  | 24.2 | 23.8 | 22.1 | 19.4 | 23.1 | top |  |
| 10 | Belt of the Trickster (22325) | 23.8 |  |  |  | 23.8 | 22.7 | 21.2 | 18.4 | 22.6 | top |  |
| 11 | Feralheart Girdle (226789) | 22.8 |  |  | 0.8 | 23.6 | 23.4 | 20.1 | 19.4 | 21.9 | top, guide |  |
| 12 | Frostbite Girdle (14502) | 23.3 |  |  |  | 23.3 | 22.2 | 21.1 | 19.1 | 22.1 | top |  |
| 13 | Serpentine Sash (13118) | 22.4 |  |  |  | 22.4 | 21.6 | 20.4 | 18.6 | 21.3 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 22.3 |  |  |  | 22.3 | 21.8 | 20.6 | 19.4 | 19.4 | top |  |
| 15 | Shadowcraft Belt (16713) | 21.1 |  |  | 1.1 | 22.1 | 21.4 | 20.2 | 18.4 | 20.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Might of the Timbermaw (19044) | 21.9 |  |  |  | 21.9 | 21.6 | 20.1 | 18.2 | 20.8 | top |  |
| 17 | Stormpike Leather Girdle (19093) | 21.6 |  |  |  | 21.6 | 20.9 | 19.8 | 18.5 | 20.4 | top |  |
| 18 | Wildkeeper's Cord (278204) | 21.2 |  |  |  | 21.2 | 21.4 | 16.5 | 17.8 | 19.0 | top |  |
| 19 | Winterhide Cinch (278616) | 20.4 |  |  |  | 20.4 | 21.4 | 18.4 | 20.0 | 20.0 | top |  |
| 20 | Hivethrasher's Girdle (275614) | 21.4 |  |  |  | 21.4 | 20.2 | 19.6 | 18.6 | 20.1 | top, guide |  |
| 21 | Cloudrunner Girdle (13252) | 21.1 |  |  |  | 21.1 | 20.9 | 20.0 | 17.4 | 19.4 | top, guide |  |
| 22 | Flamescarred Girdle (13526) | 20.9 |  |  |  | 20.9 | 19.1 | 19.1 | 17.9 | 17.9 | top |  |
| 23 | Adventurer's Belt of the Monkey (10259, suffix 621) | 20.8 |  |  |  | 20.8 | 19.9 | 18.8 | 16.9 | 19.7 | top |  |
| 26 | Cadaverous Belt (14636) | 19.1 |  |  | 1.3 | 20.4 | 20.1 | 19.1 | 18.0 | 20.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Elderwild Waistcord (279252) | 20.1 |  |  |  | 20.1 | 19.1 | 18.9 | 18.6 | 18.4 | top |  |
| 30 | Highlander's Leather Girdle (20045) | 17.8 |  |  | 1.0 | 18.8 | 19.4 | 18.9 | 18.6 | 17.1 | top |  |
| 40 | Highlander's Lizardhide Girdle (20046) | 16.1 |  |  | 1.0 | 17.1 | 17.4 | 17.2 | 16.9 | 15.5 | set partner |  |
| 43 | Feralheart Sash (226772) | 16.1 |  |  | 0.8 | 16.9 | 17.1 | 16.8 | 16.6 | 15.4 | set partner |  |
| 47 | Feralheart Cord (226780) | 15.8 |  |  | 0.8 | 16.6 | 16.0 | 15.9 | 15.5 | 15.1 | set partner |  |
| 57 | Wildheart Belt (16716) | 13.7 |  |  | 1.1 | 14.7 | 14.2 | 14.2 | 13.8 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Belt (16702) | 8.9 |  |  | 0.8 | 9.8 | 9.3 | 9.2 | 9.0 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Belt (16685) | 7.5 |  |  | 0.8 | 8.3 | 8.1 | 8.0 | 7.7 | 7.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Belt (16696) | 6.6 |  |  | 0.8 | 7.5 | 7.2 | 7.2 | 7.0 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 49.9 |  |  | 3.8 | 53.6 | 51.5 | 49.0 | 45.1 | 48.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 48.7 |  |  |  | 48.7 | 47.1 | 42.2 | 40.4 | 44.9 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 42.7 |  |  | 3.8 | 46.5 | 44.7 | 42.5 | 39.2 | 42.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Nightsaber Leggings (279488) | 46.1 |  |  |  | 46.1 | 44.6 | 39.3 | 36.9 | 43.5 | top, current |  |
| 5 | Leggings of Forgotten Duty (278248) | 46.0 |  |  |  | 46.0 | 44.3 | 41.0 | 39.2 | 40.2 | top |  |
| 6 | Feralheart Legguards (226799) | 44.5 |  |  | 0.8 | 45.4 | 43.2 | 41.0 | 38.5 | 40.8 | top, guide |  |
| 7 | Sentinel's Leather Pants (22749) | 44.0 |  |  |  | 44.0 | 42.7 | 40.5 | 37.0 | 41.8 | top |  |
| 8 | Dusksong Dungarees (278294) | 44.0 |  |  |  | 44.0 | 43.8 | 37.5 | 36.6 | 42.0 | top |  |
| 9 | Grovekeeper Kilt (280995) | 39.1 |  |  | 0.8 | 39.9 | 38.8 | 37.1 | 34.6 | 37.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Warstrife Leggings (11821) | 39.5 |  |  |  | 39.5 | 37.6 | 35.1 | 31.3 | 37.5 | top, guide |  |
| 11 | Leggings of the White Summit (278319) | 37.0 |  |  |  | 37.0 | 37.8 | 32.4 | 33.9 | 34.0 | top |  |
| 12 | Leggings of Freedom and Sorrow (270115) | 37.6 |  |  |  | 37.6 | 35.5 | 33.6 | 30.1 | 33.5 | top |  |
| 13 | Sentinel's Lizardhide Pants (22750) | 36.3 |  |  |  | 36.3 | 35.5 | 34.2 | 32.2 | 33.7 | top |  |
| 14 | Plaguehound Leggings (18736) | 36.1 |  |  |  | 36.1 | 35.4 | 30.2 | 27.1 | 33.8 | top |  |
| 15 | Grovekeeper Kilt (273888) | 34.3 |  |  | 0.8 | 35.1 | 34.0 | 32.6 | 30.4 | 32.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Cured Staghide Leggings (276339) | 35.0 |  |  |  | 35.0 | 33.0 | 31.3 | 27.7 | 30.7 | top |  |
| 17 | Shadowcraft Pants (16709) | 32.8 |  |  | 1.1 | 33.8 | 32.5 | 30.8 | 27.2 | 31.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Unbridled Leggings (18298) | 33.0 |  |  |  | 33.0 | 31.5 | 30.3 | 28.4 | 28.5 | top |  |
| 19 | Grovekeeper Trousers (281001) | 29.9 |  |  | 2.7 | 32.6 | 31.4 | 31.4 | 30.6 | 29.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Crypt Stalker Leggings (13531) | 32.0 |  |  |  | 32.0 | 30.6 | 28.6 | 27.6 | 26.6 | top |  |
| 21 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 31.1 |  |  |  | 31.1 | 29.7 | 28.3 | 25.7 | 29.2 | top |  |
| 22 | Blademaster Leggings (12963) | 30.1 |  |  |  | 30.1 | 30.9 | 25.4 | 22.6 | 31.1 | top |  |
| 23 | Warbear Woolies (15065) | 30.9 |  |  |  | 30.9 | 30.6 | 28.6 | 26.1 | 29.1 | guide |  |
| 24 | Feralheart Trousers (226791) | 30.1 |  |  | 0.8 | 30.9 | 30.2 | 29.0 | 27.3 | 28.7 | top |  |
| 29 | Grovekeeper Legguards (280971) | 29.9 |  |  |  | 29.9 | 28.7 | 28.7 | 27.9 | 26.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 32 | Cadaverous Leggings (14638) | 27.8 |  |  | 1.3 | 29.1 | 28.6 | 27.4 | 26.1 | 27.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Cabochon-Stitched Leggings (278663) | 28.9 |  |  |  | 28.9 | 28.3 | 28.0 | 27.8 | 26.8 | top |  |
| 34 | Grovekeeper Trousers (273884) | 25.9 |  |  | 2.7 | 28.6 | 27.5 | 27.5 | 26.8 | 25.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Defias Enforcer's Legguards (276746) | 27.0 |  |  |  | 27.0 | 26.3 | 22.4 | 20.3 | 24.5 | unvalued: set not in the sim |  |
| 44 | Grovekeeper Legguards (273892) | 25.9 |  |  |  | 25.9 | 24.8 | 24.8 | 24.1 | 23.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 56 | Feralheart Pants (226787) | 23.3 |  |  | 0.8 | 24.1 | 23.4 | 23.4 | 22.6 | 21.6 | set partner |  |
| 57 | Wildheart Kilt (16719) | 23.1 |  |  | 1.1 | 24.1 | 23.6 | 23.3 | 22.6 | 21.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Feralheart Kilt (226779) | 22.6 |  |  | 0.8 | 23.4 | 22.7 | 22.7 | 21.9 | 20.9 | set partner |  |
| 65 | Stormshroud Pants (15057) | 21.4 |  |  | 0.1 | 21.4 | 22.4 | 21.1 | 19.2 | 21.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 109 | Magister's Leggings (16687) | 15.3 |  |  | 0.8 | 16.2 | 16.1 | 13.1 | 13.9 | 14.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Leggings (16699) | 13.9 |  |  | 0.8 | 14.8 | 14.2 | 13.9 | 13.8 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | The Postmaster's Trousers (13389) | 12.8 |  |  | 1.1 | 13.9 | 13.4 | 13.2 | 13.1 | 12.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 125 | Devout Skirt (16694) | 12.8 |  |  | 0.8 | 13.7 | 13.2 | 13.1 | 12.8 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 36.8 |  |  | 3.8 | 40.5 | 39.5 | 35.7 | 35.0 | 35.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 39.1 |  |  |  | 39.1 | 38.2 | 33.0 | 32.9 | 34.5 | top |  |
| 3 | Grovekeeper Treads (273899) | 32.2 |  |  | 3.8 | 36.0 | 35.0 | 31.8 | 31.0 | 31.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Drudge Boots (21532) | 34.6 |  |  |  | 34.6 | 33.4 | 32.0 | 29.4 | 32.1 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 34.5 |  |  |  | 34.5 | 33.1 | 31.2 | 27.1 | 32.6 | top |  |
| 6 | Stillwater Striders (278930) | 34.0 |  |  |  | 34.0 | 33.2 | 31.1 | 28.1 | 32.2 | top |  |
| 7 | Grovekeeper Sandals (280996) | 32.9 |  |  | 0.8 | 33.7 | 32.5 | 30.9 | 27.9 | 31.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 32.9 |  |  |  | 32.9 | 32.1 | 30.4 | 27.9 | 31.1 | top |  |
| 9 | Feralheart Treads (226803) | 31.2 |  |  | 0.8 | 32.0 | 30.7 | 29.4 | 28.0 | 29.6 | top, guide |  |
| 10 | Ash Covered Boots (18716) | 30.8 |  |  |  | 30.8 | 29.3 | 27.2 | 23.1 | 30.3 | top, guide |  |
| 11 | Boots of Ferocity (22472) | 29.6 |  |  |  | 29.6 | 28.4 | 26.9 | 24.4 | 26.3 | top, guide |  |
| 12 | Grovekeeper Sandals (273891) | 28.7 |  |  | 0.8 | 29.4 | 28.5 | 27.1 | 24.5 | 27.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Summitrider Footpads (278274) | 27.9 |  |  |  | 27.9 | 28.1 | 21.8 | 23.4 | 24.9 | top |  |
| 14 | Highlander's Leather Boots (20052) | 26.9 |  |  | 1.0 | 27.9 | 27.0 | 25.9 | 24.0 | 26.1 | top |  |
| 15 | Grovekeeper Stompers (281002) | 25.1 |  |  | 2.7 | 27.8 | 27.5 | 24.3 | 24.8 | 25.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Grovewalker Treads (278211) | 27.7 |  |  |  | 27.7 | 27.8 | 23.2 | 21.1 | 25.4 | top |  |
| 17 | Shadowcraft Boots (16711) | 26.1 |  |  | 1.1 | 27.1 | 26.3 | 24.0 | 21.4 | 25.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ravasaur Hide Footpads (279905) | 27.0 |  |  |  | 27.0 | 25.8 | 24.9 | 23.3 | 23.3 | top |  |
| 19 | Mongoose Boots (18506) | 26.8 |  |  |  | 26.8 | 25.6 | 24.1 | 20.9 | 25.1 | top |  |
| 20 | Dunestalker's Boots (20715) | 26.4 |  |  |  | 26.4 | 25.6 | 24.1 | 21.4 | 24.8 | top |  |
| 21 | Dawn Treaders (19052) | 26.4 |  |  |  | 26.4 | 25.4 | 24.1 | 22.2 | 24.9 | top |  |
| 22 | Highlander's Lizardhide Boots (20053) | 25.1 |  |  | 1.0 | 26.1 | 25.4 | 24.6 | 23.1 | 24.3 | top |  |
| 23 | Feralheart Walkers (226794) | 24.9 |  |  | 0.8 | 25.8 | 25.1 | 24.1 | 22.3 | 24.1 | top |  |
| 27 | Grovekeeper Stompers (273887) | 22.1 |  |  | 2.7 | 24.9 | 24.6 | 21.7 | 22.1 | 22.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Cadaverous Walkers (14641) | 22.6 |  |  | 1.3 | 23.9 | 23.3 | 22.9 | 22.4 | 22.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Grovekeeper Boots (280967) | 22.4 |  |  |  | 22.4 | 21.5 | 21.5 | 20.8 | 20.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Grovekeeper Boots (273895) | 19.7 |  |  |  | 19.7 | 18.9 | 18.9 | 18.3 | 17.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Feralheart Galoshes (226774) | 18.1 |  |  | 0.8 | 19.0 | 18.4 | 18.4 | 17.8 | 17.1 | set partner |  |
| 59 | Feralheart Sandals (226781) | 18.1 |  |  | 0.8 | 19.0 | 18.4 | 18.4 | 17.8 | 17.0 | set partner |  |
| 60 | Defias Enforcer's Prowlers (287021) | 18.9 |  |  |  | 18.9 | 18.4 | 17.9 | 17.7 | 17.4 | unvalued: set not in the sim |  |
| 71 | Wildheart Boots (16715) | 16.4 |  |  | 1.1 | 17.5 | 16.9 | 16.9 | 16.4 | 15.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Sandals (16704) | 12.7 |  |  | 0.8 | 13.6 | 12.8 | 12.6 | 12.7 | 12.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | The Postmaster's Treads (13391) | 11.8 |  |  | 1.1 | 12.9 | 12.3 | 12.1 | 12.1 | 12.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 114 | Devout Sandals (16691) | 9.8 |  |  | 0.8 | 10.6 | 10.2 | 10.1 | 9.9 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 9.0 |  |  | 0.8 | 9.8 | 9.6 | 9.5 | 9.2 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 8.7 |  |  |  | 8.7 | 8.2 | 8.1 | 8.1 | 8.1 | unvalued: set not in the sim |  |

## finger (31 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 18.1 |  |  |  | 18.1 | 16.9 | 15.7 | 14.8 | 15.9 | top, current |  |
| 2 | Warden's Signet of Vigilance (275984) | 16.2 |  |  |  | 16.2 | 15.4 | 11.9 | 12.9 | 15.5 | top, guide |  |
| 3 | The Uncertain Circle (278945) | 13.7 |  |  |  | 13.7 | 13.4 | 9.7 | 9.3 | 15.3 | top |  |
| 4 | Watcher's Signet of Vigilance (275980) | 15.2 |  |  |  | 15.2 | 14.4 | 10.9 | 11.9 | 14.3 | top |  |
| 5 | Gloomrunner's Ring (278426) | 14.6 |  |  |  | 14.6 | 14.7 | 8.7 | 9.4 | 14.4 | top |  |
| 6 | Ring of Awareness (272409) | 14.2 |  |  |  | 14.2 | 13.1 | 11.9 | 10.8 | 11.9 | top, guide |  |
| 7 | Tracker's Signet of Vigilance (275975) | 13.3 |  |  |  | 13.3 | 12.8 | 9.4 | 10.5 | 12.8 | top |  |
| 8 | Band of Fallen Ambition (280212) | 12.2 |  |  |  | 12.2 | 13.2 | 6.6 | 7.0 | 11.9 | top |  |
| 9 | Basaltus' Seal (278269) | 12.9 |  |  |  | 12.9 | 11.9 | 10.9 | 10.4 | 11.5 | top |  |
| 10 | Drakeclaw Band of Eluding (10795, suffix 1769) | 11.8 |  |  |  | 11.8 | 11.0 | 9.2 | 6.0 | 12.8 | top |  |
| 10 | Drakeclaw Band of the Monkey (10795, suffix 610) | 11.9 |  |  |  | 11.9 | 10.9 | 9.8 | 8.4 | 11.1 | top |  |
| 10 | Drakeclaw Band of the Monkey (10795, suffix 609) | 12.0 |  |  |  | 12.0 | 11.0 | 9.8 | 8.3 | 11.2 | top |  |
| 11 | Band of the Steadfast Hero (22331) | 12.7 |  |  |  | 12.7 | 11.7 | 10.7 | 9.9 | 10.9 | top, guide |  |
| 12 | Cutthroat's Signet (272408) | 11.8 |  |  |  | 11.8 | 11.8 | 7.4 | 7.3 | 11.8 | top, current |  |
| 13 | Ring of Root and Star (278506) | 11.2 |  |  |  | 11.2 | 11.2 | 7.7 | 9.4 | 11.7 | top |  |
| 14 | Purified Loop (278927) | 11.2 |  |  |  | 11.2 | 10.2 | 9.3 | 8.8 | 9.8 | top |  |
| 15 | Ring of Demonic Potency (18315) | 11.2 |  |  |  | 11.2 | 10.2 | 9.3 | 8.6 | 9.4 | top, guide |  |
| 16 | Ezra's Seal of Authenticity (276396) | 10.6 |  |  |  | 10.6 | 9.9 | 8.7 | 7.8 | 10.9 | top |  |
| 17 | Myrmidon's Signet (2246) | 10.4 |  |  |  | 10.4 | 9.9 | 8.8 | 8.6 | 10.8 | top |  |
| 18 | Initiate's Signet of Vigilance (275971) | 10.8 |  |  |  | 10.8 | 10.4 | 7.3 | 8.4 | 10.4 | top |  |
| 19 | Naglering (11669) | 10.7 | 0.1 |  |  | 10.8 | 9.8 | 9.3 | 8.6 | 9.3 | top, guide |  |
| 20 | Warden's Signet of Ferocity (275981) | 9.9 |  |  |  | 9.9 | 10.3 | 6.3 | 8.1 | 9.8 | top |  |
| 21 | Innervating Band (18701) | 9.8 |  |  |  | 9.8 | 9.2 | 8.0 | 6.6 | 10.2 | top |  |
| 22 | Prismatic Band of Eluding (12017, suffix 1772) | 7.9 |  |  |  | 7.9 | 7.5 | 6.0 | 3.4 | 10.0 | top |  |
| 26 | Protector's Band (19514) | 8.9 |  |  |  | 8.9 | 8.7 | 7.5 | 6.6 | 9.3 | top |  |
| 28 | Don Julio's Band (19325) | 8.1 |  |  |  | 8.1 | 9.2 | 5.2 | 7.2 | 8.0 | guide |  |
| 33 | Band of Flesh (13373) | 8.8 |  |  |  | 8.8 | 8.3 | 7.7 | 7.8 | 9.0 | top, guide |  |
| 44 | Ouroboros Ring (260216) | 8.1 |  |  |  | 8.1 | 7.8 | 7.5 | 7.5 | 8.0 | top, guide |  |
| 59 | Ring of Protection (15855) | 7.2 |  |  |  | 7.2 | 6.8 | 6.8 | 6.6 | 6.8 | guide |  |
| 122 | The Postmaster's Seal (13392) | 2.2 |  |  | 1.1 | 3.2 | 3.0 | 3.0 | 3.1 | 3.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 14.4 |  |  |  | 14.4 | 13.1 | 12.0 | 10.8 | 11.8 | top |  |
| 2 | Defender's Grip Stabilizer (272440) | 14.1 |  |  |  | 14.1 | 12.7 | 11.6 | 9.6 | 10.5 | top, guide |  |
| 3 | Stormpike Insignia Rank 6 (17904) | 8.0 |  |  |  | 8.0 | 7.5 | 5.7 | 2.5 | 11.8 | top, unvalued: unmodelled use |  |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 11.6 |  |  | 11.6 | 11.6 | 11.6 | 11.6 | 11.6 | top, current |  |
| 5 | Cannonball Runner (13382) | 1.4 | 7.7 |  |  | 9.1 | 9.3 | 7.7 | 8.3 | 8.8 | top, guide |  |
| 6 | Onyxia Blood Talisman (18406) | 8.8 |  |  |  | 8.8 | 7.2 | 7.2 | 5.9 | 6.5 | top |  |
| 7 | The Lion Horn of Stormwind (14557) | 8.7 |  |  |  | 8.7 | 7.8 | 7.2 | 5.8 | 6.5 | top, guide |  |
| 8 | The Hanging Thread (278939) | 7.3 |  |  |  | 7.3 | 7.4 | 5.4 | 6.5 | 6.7 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | top, current |  |
| 10 | Blackhand's Breadth (13965) | 1.0 | 5.5 |  |  | 6.5 | 7.2 | 6.8 | 7.2 | 6.5 | top |  |
| 11 | Demon's Blood (10779) | 6.5 |  |  |  | 6.5 | 6.2 | 4.5 | 4.5 | 4.5 | top |  |
| 12 | Fingerbreaker Stamp (276743) | 6.5 |  |  |  | 6.5 | 5.8 | 5.3 | 4.4 | 4.8 | top |  |
| 13 | Smotts' Compass (4130) | 4.0 |  |  |  | 4.0 | 3.8 | 2.8 | 1.2 | 5.9 | top |  |
| 14 | Mark of Tyranny (13966) | 4.0 |  |  |  | 4.0 | 3.8 | 2.8 | 1.2 | 5.9 | top, guide |  |
| 15 | Stormpike Insignia Rank 3 (17901) | 4.0 |  |  |  | 4.0 | 3.8 | 2.8 | 1.2 | 5.9 | top, unvalued: unmodelled use |  |
| 16 | Stormpike Insignia Rank 4 (17902) | 4.0 |  |  |  | 4.0 | 3.8 | 2.8 | 1.2 | 5.9 | top, unvalued: unmodelled use |  |
| 17 | Stormpike Insignia Rank 5 (17903) | 4.0 |  |  |  | 4.0 | 3.8 | 2.8 | 1.2 | 5.9 | top, unvalued: unmodelled use |  |
| 18 | Arena Grand Master (19024) | 4.0 |  |  |  | 4.0 | 3.8 | 2.8 | 1.2 | 5.9 | top, unvalued: unmodelled use |  |
| 19 | Adaptive Combat Assistant (272437) | 0.7 | 3.1 |  |  | 3.8 | 4.5 | 1.9 | 3.8 | 5.1 | top, guide |  |
| 20 | Everlook Pathcarver (274759) | 1.2 | 3.5 |  |  | 4.8 | 4.5 | 4.8 | 4.6 | 4.3 | top |  |
| 21 | Volunteer's Lucky Seal (271906) | 4.6 |  |  |  | 4.6 | 4.0 | 3.6 | 4.1 | 4.5 | top |  |
| 22 | Talisman of Arathor (20071) | 4.4 |  |  |  | 4.4 | 4.0 | 3.7 | 4.1 | 4.5 | top, unvalued: unmodelled use |  |
| 23 | Eye of the Beast (13968) | 1.0 | 2.6 |  |  | 3.6 | 4.4 | 4.1 | 4.5 | 3.8 | top |  |
| 24 | Force of Will (11810) | 4.3 | 0.1 |  |  | 4.3 | 4.0 | 3.6 | 3.0 | 3.3 | top, guide |  |
| 25 | Infernal Lasso (219345) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top |  |
| 26 | Everlook Delivery Bot (274760) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top |  |
| 27 | Smokey's Lighter (13171) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 28 | Prism of Duality (278304) | 3.3 |  |  |  | 3.3 | 4.0 | 0.1 | 1.5 | 2.9 | top |  |
| 29 | Talisman of Arathor (21117) | 3.6 |  |  |  | 3.6 | 3.3 | 3.1 | 3.4 | 3.8 | unvalued: unmodelled use |  |
| 34 | Golden Banana (270226) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | top |  |
| 36 | Cleansed Vilebranch Medallion (270275) | 2.6 |  |  |  | 2.6 | 3.1 | 0.7 | 1.6 | 2.4 | guide |  |
| 37 | Ultra-Flash Shadow Reflector (18639) | 3.0 |  |  |  | 3.0 | 3.1 | 1.2 | 2.1 | 1.8 | unvalued: unmodelled use |  |
| 41 | Heart of Wyrmthalak (22321) | 0.1 | 2.7 |  |  | 2.8 | 2.4 | 2.8 | 2.8 | 2.8 | guide |  |
| 42 | Mark of the Chosen (17774) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | guide |  |
| 49 | Hand of Justice (11815) | 0.6 | 1.1 |  |  | 1.7 | 1.9 | 1.7 | 1.7 | 1.8 | guide |  |
| 51 | Darkmoon Card: Maelstrom (19289) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 1.5 |  |  |  | 1.5 | 1.2 | 0.8 | 1.1 | 0.9 | guide |  |
| 58 | Vigilance Charm (18370) | 1.1 |  |  |  | 1.1 | 1.2 | 1.0 | 1.1 | 1.1 | guide |  |
| 68 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.6 | 0.8 | 0.6 | 0.5 | unvalued: unmodelled use |  |
| 69 | Bolt's Charged Eyeball (280032) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | guide |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | -0.5 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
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
| 1 | Halberd of Regret (278228) | 31.3 |  |  |  | 31.3 | 29.3 | 25.4 | 24.1 | 28.1 | top, top two-hand, guide | yes |
| 2 | Manual Crowd Pummeler (9449) | 3.9 | 26.6 |  |  | 30.4 | 30.7 | 29.9 | 29.5 | 30.6 | top, top two-hand, guide |  |
| 3 | Unyielding Maul (18531) | 23.6 |  |  |  | 23.6 | 21.9 | 20.9 | 18.8 | 20.1 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 21.5 |  |  |  | 21.5 | 20.0 | 18.4 | 18.2 | 19.8 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 19.6 |  |  |  | 19.6 | 18.8 | 16.2 | 14.2 | 20.4 | top, top two-hand, current |  |
| 6 | Ice Barbed Spear (19106) | 17.9 |  |  |  | 17.9 | 16.9 | 14.8 | 13.2 | 18.5 | top, top two-hand |  |
| 7 | Strataspike (278614) | 17.1 |  |  |  | 17.1 | 16.7 | 14.4 | 12.5 | 17.8 | top, top two-hand |  |
| 8 | Tuskblade Halberd (280059) | 14.0 |  |  |  | 14.0 | 14.3 | 8.2 | 10.6 | 16.9 | top, top two-hand, guide |  |
| 9 | Thorium Poleaxe (250615) | 15.9 |  |  |  | 15.9 | 15.3 | 13.1 | 10.7 | 16.6 | top, top two-hand |  |
| 10 | Beastslayer's Trident (279910) | 15.8 |  |  |  | 15.8 | 16.1 | 9.2 | 8.2 | 15.6 | top, top two-hand |  |
| 11 | Headspike (10799) | 15.7 |  |  |  | 15.7 | 14.7 | 13.3 | 12.8 | 14.1 | top, top two-hand |  |
| 12 | Bear Poking Stick (274419) | 15.1 |  |  |  | 15.1 | 14.5 | 12.3 | 10.1 | 15.7 | top, top two-hand |  |
| 13 | Worldspine Maul (278427) | 15.0 |  |  |  | 15.0 | 15.1 | 13.5 | 15.1 | 15.6 | top, top two-hand |  |
| 14 | Fierce Mauler of the Champion (15266, suffix 990575) | 14.9 |  |  |  | 14.9 | 13.8 | 12.7 | 12.4 | 13.6 | top |  |
| 14 | Fierce Mauler of the Monkey (15266, suffix 635) | 14.4 |  |  |  | 14.4 | 13.3 | 11.8 | 10.4 | 15.0 | top |  |
| 15 | Brutehammer of the Champion (15267, suffix 990575) | 14.9 |  |  |  | 14.9 | 13.8 | 12.7 | 12.4 | 13.6 | top |  |
| 15 | Brutehammer of the Monkey (15267, suffix 635) | 14.4 |  |  |  | 14.4 | 13.3 | 11.8 | 10.4 | 15.0 | top |  |
| 16 | Painbringer of the Champion (15265, suffix 990546) | 13.0 |  |  |  | 13.0 | 12.1 | 11.0 | 10.8 | 11.9 | top |  |
| 16 | Painbringer of the Monkey (15265, suffix 632) | 13.7 |  |  |  | 13.7 | 12.7 | 11.2 | 9.8 | 14.2 | top |  |
| 17 | Magus Long Staff of the Monkey (15276, suffix 632) | 13.7 |  |  |  | 13.7 | 12.7 | 11.2 | 9.8 | 14.2 | top |  |
| 18 | Solstice Staff of the Monkey (15278, suffix 632) | 13.7 |  |  |  | 13.7 | 12.7 | 11.2 | 9.8 | 14.2 | top |  |
| 19 | Parallax (278671) | 12.2 |  |  |  | 12.2 | 9.0 | 7.9 | 11.2 | 14.1 | top |  |
| 20 | Drazhuul, Harvester of Empires (278678) | 12.8 |  |  |  | 12.8 | 13.8 | 7.5 | 10.1 | 12.6 | top |  |
| 21 | Huntsman's Harpoon (22314) | 13.1 |  |  |  | 13.1 | 12.4 | 10.4 | 7.1 | 13.6 | top |  |
| 22 | Backbreaker of the Champion (15264, suffix 990516) | 12.7 |  |  |  | 12.7 | 11.8 | 10.7 | 10.5 | 11.6 | top |  |
| 22 | Backbreaker of the Monkey (15264, suffix 629) | 12.8 |  |  |  | 12.8 | 11.9 | 10.5 | 9.2 | 13.3 | top |  |
| 23 | Soulrip Staff (278229) | 12.3 |  |  |  | 12.3 | 12.8 | 11.6 | 13.2 | 12.8 | top, top two-hand |  |
| 24 | Legionite Glaive (250619) | 12.3 |  |  |  | 12.3 | 13.2 | 8.2 | 7.7 | 12.3 | top |  |
| 25 | Stoneraven (13059) | 12.5 |  |  |  | 12.5 | 11.9 | 10.4 | 9.6 | 13.0 | top |  |
| 26 | Impervious Giant (11921) | 11.7 |  |  |  | 11.7 | 12.7 | 8.6 | 10.8 | 11.5 | top, guide |  |
| 27 | Ironbark Staff (20069) | 11.8 |  |  |  | 11.8 | 12.5 | 11.7 | 12.6 | 11.8 | top, top two-hand |  |
| 30 | Abysswalker Greathammer (280206) | 11.9 | -0.2 |  |  | 11.7 | 11.4 | 10.2 | 11.2 | 12.2 | top |  |
| 33 | The Unstoppable Force (19323) | 10.1 |  |  |  | 10.1 | 11.3 | 9.9 | 11.3 | 10.6 | top, guide: unmodelled chance on hit |  |
| 35 | Gallowsbough (278664) | 10.3 |  |  |  | 10.3 | 10.6 | 9.6 | 10.9 | 10.8 | top |  |
| 36 | Greenhammer (279261) | 10.7 |  |  |  | 10.7 | 10.6 | 6.5 | 7.2 | 10.6 | top one-hand, guide |  |
| 45 | Stormwraith's Talon (278220) | 7.8 |  |  |  | 7.8 | 8.4 | 5.0 | 6.8 | 9.4 | top one-hand |  |
| 49 | Edge of Obsession (278670) | 8.3 |  |  |  | 8.3 | 7.8 | 6.7 | 5.3 | 8.7 | top one-hand |  |
| 50 | Scarlet Kris (5267) | 8.1 |  |  |  | 8.1 | 7.5 | 6.5 | 5.8 | 8.3 | top one-hand |  |
| 56 | Flame Wrath (11809) | 7.2 | 0.3 |  |  | 7.5 | 7.2 | 6.5 | 7.2 | 7.8 | guide |  |
| 57 | Sentinel's Blade (19546) | 7.5 |  |  |  | 7.5 | 7.0 | 6.0 | 4.8 | 7.8 | top one-hand |  |
| 58 | Bagh Nakh (250618) | 7.5 |  |  |  | 7.5 | 7.0 | 6.0 | 4.8 | 7.8 | top one-hand |  |
| 61 | Spire of the Stoneshaper (12532) | 7.3 |  |  |  | 7.3 | 6.6 | 6.2 | 6.8 | 7.6 | unvalued: unmodelled use |  |
| 62 | Secare'alas, Edge of Shattering Skies (278461) | 6.5 | 0.4 |  |  | 6.9 | 7.3 | 3.0 | 4.8 | 6.5 | top one-hand |  |
| 64 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 7.0 |  |  |  | 7.0 | 6.5 | 6.0 | 5.8 | 6.3 | top one-hand |  |
| 65 | Dream's Divide (279513) | 6.8 |  |  |  | 6.8 | 7.0 | 3.5 | 5.0 | 6.5 | top one-hand |  |
| 66 | Sentinel's Blade (19547) | 6.7 |  |  |  | 6.7 | 6.2 | 5.3 | 4.3 | 6.9 | top one-hand |  |
| 69 | Hurley's Tankard (18044) | 6.6 |  |  |  | 6.6 | 6.0 | 5.5 | 5.2 | 6.8 | top one-hand |  |
| 70 | Dire Nail of the Monkey (10828, suffix 603) | 6.8 |  |  |  | 6.8 | 6.4 | 5.2 | 4.8 | 6.8 | top one-hand |  |
| 72 | Tunnelweb Pincer (280085) | 6.4 |  |  |  | 6.4 | 6.2 | 5.5 | 5.2 | 6.7 | top one-hand |  |
| 74 | Mastersmith's Hammer (18048) | 6.4 |  |  |  | 6.4 | 6.7 | 3.1 | 4.7 | 6.2 | top one-hand |  |
| 85 | Timeworn Mace (18376) | 6.0 |  |  |  | 6.0 | 5.8 | 5.5 | 5.7 | 6.0 | top one-hand |  |
| 91 | Blade of the New Moon (18372) | 5.5 |  |  |  | 5.5 | 5.0 | 4.7 | 5.1 | 5.7 | top one-hand |  |
| 100 | Sageclaw (20070) | 4.7 |  |  |  | 4.7 | 5.2 | 4.7 | 5.2 | 4.8 | top one-hand |  |
| 124 | Fist of Stone (17733) | 4.0 |  |  |  | 4.0 | 3.6 | 3.4 | 3.8 | 4.2 | unvalued: unmodelled chance on hit |  |
| 154 | Enchanted Azsharite Felbane Staff (10698) | 1.9 |  |  |  | 1.9 | 2.4 | 1.9 | 1.9 | 2.0 | unvalued: unmodelled use |  |
| 160 | Fist of the Damned (10804) | 2.1 |  |  |  | 2.1 | 1.9 | 1.8 | 1.4 | 1.6 | unvalued: unmodelled chance on hit |  |
| 165 | Hammer of the Titans (12796) | 1.6 |  |  |  | 1.6 | 1.9 | 1.5 | 1.6 | 1.6 | unvalued: unmodelled chance on hit |  |
| 185 | Fist of Stone (17943) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | 0.9 | 0.9 | unvalued: unmodelled chance on hit |  |
| 186 | Enchanted Azsharite Felbane Dagger (10697) | 0.8 |  |  |  | 0.8 | 1.1 | 0.8 | 0.9 | 0.9 | unvalued: unmodelled use |  |
| 214 | Smoldering Claw (12243) | 0.1 |  |  |  | 0.1 | -0.2 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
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
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.8 |  |  |  | 8.8 | 8.2 | 7.2 | 6.3 | 9.2 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 8.8 |  |  |  | 8.8 | 8.2 | 7.2 | 6.3 | 9.2 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 8.8 |  |  |  | 8.8 | 8.2 | 7.2 | 6.3 | 9.2 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 8.1 |  |  |  | 8.1 | 7.5 | 6.5 | 5.8 | 8.3 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 8.1 |  |  |  | 8.1 | 7.5 | 6.5 | 5.8 | 8.3 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 8.1 |  |  |  | 8.1 | 7.5 | 6.5 | 5.8 | 8.3 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 8.1 |  |  |  | 8.1 | 7.5 | 6.5 | 5.8 | 8.3 | top |  |
| 8 | Tome of Knowledge (13385) | 7.2 |  |  |  | 7.2 | 7.0 | 6.0 | 5.5 | 7.5 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 7.2 |  |  |  | 7.2 | 6.7 | 5.9 | 5.2 | 7.5 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 7.2 |  |  |  | 7.2 | 6.7 | 5.9 | 5.2 | 7.5 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 7.2 |  |  |  | 7.2 | 6.7 | 5.9 | 5.2 | 7.5 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 7.2 |  |  |  | 7.2 | 6.7 | 5.9 | 5.2 | 7.5 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 7.2 |  |  |  | 7.2 | 6.7 | 5.9 | 5.2 | 7.5 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 7.2 |  |  |  | 7.2 | 6.7 | 5.9 | 5.2 | 7.5 | top |  |
| 15 | Gossamer Rod of the Monkey (7557, suffix 605) | 6.5 |  |  |  | 6.5 | 6.0 | 5.2 | 4.6 | 6.7 | top |  |
| 16 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 6.5 |  |  |  | 6.5 | 6.0 | 5.2 | 4.6 | 6.7 | top |  |
| 17 | Gaea's Scepter of the Monkey (15983, suffix 605) | 6.5 |  |  |  | 6.5 | 6.0 | 5.2 | 4.6 | 6.7 | top |  |
| 18 | Insurgent's Manifesto (271932) | 6.2 |  |  |  | 6.2 | 5.6 | 5.2 | 5.8 | 6.5 | top |  |
| 19 | Despair's End (278405) | 5.5 |  |  |  | 5.5 | 5.0 | 4.7 | 5.1 | 5.7 | top |  |
| 20 | Insurgent's Manifesto (271933) | 5.1 |  |  |  | 5.1 | 4.7 | 4.3 | 4.8 | 5.3 | top |  |
| 21 | Brightly Glowing Stone (18523) | 5.1 |  |  |  | 5.1 | 4.6 | 4.3 | 4.8 | 5.3 | top |  |
| 27 | Furbolg Medicine Pouch (16768) | 3.6 |  |  |  | 3.6 | 3.3 | 3.1 | 3.4 | 3.8 | unvalued: unmodelled use |  |
| 61 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -6.5 |  |  |  | -6.5 | -6.2 | -5.2 | -3.5 | -6.8 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | top, current |  |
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

