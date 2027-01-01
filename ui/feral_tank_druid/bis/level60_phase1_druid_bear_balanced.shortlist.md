# Shortlist: druid_bear_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7ccb5048f2304c8ed214`, in 3m29s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 421.0 (below 440 Defense).

Final set: hit 7.4% (below 8% hit), Defense 421.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 3.1919, Hit 2.5750, Crit 1.7156, Expertise 1.2766, Defense 0.7925, Stamina 0.3715
- below 8% hit: Hit 6.1990, Dodge 3.3249, Expertise 2.8747, Crit 2.6938, MeleeHaste 1.1323, Defense 0.7147
- above 8% hit: Dodge 3.1150, Crit 1.2723, Expertise 1.1847, Defense 0.8867, MeleeHaste -0.5648, Stamina 0.3784
- below 440 Defense: Dodge 3.8947, Hit 3.4420, Expertise 2.2952, Crit 1.8769, Defense 0.9420, Stamina 0.4234
- above 440 Defense: Dodge 4.3913, Hit 3.0539, Expertise 2.5374, Crit 1.7030, Defense 0.6289, MeleeHaste 0.5355

## head (36 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 42.8 |  |  | 4.9 | 47.8 | 48.0 | 48.8 | 51.2 | 44.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Roostkeeper's Visage (278273) | 43.6 |  |  |  | 43.6 | 45.4 | 44.6 | 47.5 | 39.6 | top |  |
| 3 | Hood of Fractured Halls (278972) | 38.7 |  |  |  | 38.7 | 45.4 | 35.4 | 40.1 | 36.4 | top |  |
| 4 | Mask of the Dreadmother (278936) | 43.2 |  |  |  | 43.2 | 43.1 | 44.8 | 45.3 | 38.3 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 38.9 |  |  |  | 38.9 | 42.2 | 38.8 | 39.8 | 36.9 | top |  |
| 6 | Mask of Festering Madness (278237) | 36.9 |  |  |  | 36.9 | 41.2 | 35.4 | 37.8 | 34.5 | top |  |
| 7 | Feralheart Faceguard (226801) | 38.1 |  |  | 1.4 | 39.4 | 40.0 | 40.3 | 41.1 | 35.4 | top, guide |  |
| 8 | Outlaw's Collar (279253) | 37.6 |  |  |  | 37.6 | 39.5 | 38.4 | 38.4 | 34.3 | top, guide |  |
| 9 | Mask of the Unforgiven (13404) | 30.5 |  |  |  | 30.5 | 38.4 | 25.9 | 33.8 | 28.5 | top, guide |  |
| 10 | Starsong Circlet (278457) | 31.0 |  |  |  | 31.0 | 38.1 | 26.7 | 33.6 | 28.9 | top |  |
| 11 | Grovekeeper Cowl (280998) | 30.0 |  |  | 2.0 | 32.0 | 36.9 | 30.1 | 34.1 | 29.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Warbear Helm (252485) | 35.4 |  |  |  | 35.4 | 36.2 | 36.1 | 36.3 | 32.1 | top, guide |  |
| 13 | Grovekeeper Antlers (280992) | 34.2 |  |  |  | 34.2 | 35.4 | 35.0 | 34.6 | 31.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Feralheart Cap (226792) | 31.4 |  |  | 1.4 | 32.8 | 34.4 | 33.1 | 33.0 | 30.1 | top |  |
| 15 | Bone Ring Helm (14539) | 31.7 |  |  |  | 31.7 | 32.3 | 32.6 | 33.6 | 28.4 | top, guide |  |
| 16 | Tattered Leather Hood (18698) | 28.8 |  |  |  | 28.8 | 32.8 | 27.2 | 30.4 | 26.7 | top, guide |  |
| 17 | Shadowcraft Cap (16707) | 29.5 |  |  | 1.6 | 31.1 | 31.3 | 32.3 | 31.1 | 28.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Eye of Rend (12587) | 27.6 |  |  |  | 27.6 | 31.3 | 25.6 | 28.9 | 25.5 | top |  |
| 19 | Helm of Fire (8348) | 21.5 | 8.5 |  |  | 30.0 | 29.9 | 31.1 | 29.7 | 27.7 | top |  |
| 20 | Shapeshifter's Helm (270117) | 29.0 |  |  |  | 29.0 | 28.6 | 30.8 | 29.9 | 25.6 | top |  |
| 21 | Cowl of Winter's Grace (278313) | 28.0 |  |  |  | 28.0 | 29.9 | 27.9 | 29.4 | 25.5 | top |  |
| 22 | Stormrage Cover (16900) | 28.1 |  |  |  | 28.1 | 28.8 | 28.3 | 29.7 | 25.8 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Ghostshroud (11925) | 28.7 |  |  |  | 28.7 | 28.8 | 29.7 | 28.9 | 26.2 | top |  |
| 24 | Supreme Crown of the Champion (15439, suffix 990575) | 27.9 |  |  |  | 27.9 | 27.9 | 28.4 | 29.6 | 24.6 | top |  |
| 29 | Felhide Cap (18325) | 27.3 |  |  |  | 27.3 | 26.9 | 28.6 | 27.4 | 24.5 | top |  |
| 33 | Grovekeeper Cover (280977) | 26.3 |  |  |  | 26.3 | 27.4 | 26.9 | 27.4 | 23.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 34 | Feralheart Headdress (226786) | 23.6 |  |  | 1.4 | 24.9 | 26.5 | 24.8 | 25.9 | 22.8 | set partner |  |
| 37 | Feralheart Cowl (226773) | 23.2 |  |  | 1.4 | 24.6 | 26.1 | 24.4 | 25.5 | 22.5 | set partner |  |
| 38 | Defias Enforcer's Mask (287019) | 24.0 |  |  |  | 24.0 | 26.1 | 23.8 | 25.8 | 23.0 | guide: set not in the sim |  |
| 57 | Wildheart Cowl (16720) | 19.6 |  |  | 1.6 | 21.2 | 21.7 | 21.3 | 21.7 | 19.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Mask (16698) | 13.1 |  |  | 1.4 | 14.5 | 15.3 | 14.7 | 15.3 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 12.4 |  |  | 1.4 | 13.7 | 14.6 | 13.9 | 14.5 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Crown (16686) | 11.3 |  |  | 1.4 | 12.6 | 13.5 | 12.8 | 13.3 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | The Postmaster's Band (13390) | 11.2 |  |  | 0.8 | 11.9 | 12.7 | 12.1 | 12.6 | 11.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 128 | Twilight Cultist Cowl (20408) | 6.7 |  |  |  | 6.7 | 6.6 | 6.8 | 6.6 | 6.0 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 11.9 |  |  |  | 11.9 | 18.0 | 8.7 | 13.4 | 12.0 | top, current |  |
| 2 | Oath of Elune (278538) | 15.0 |  |  |  | 15.0 | 15.5 | 15.3 | 17.4 | 14.7 | top |  |
| 3 | Horn of Ve'han (275736) | 11.0 |  |  |  | 11.0 | 15.7 | 8.4 | 13.4 | 10.5 | top, guide |  |
| 4 | Great Bear's Mark (278323) | 13.0 |  |  |  | 13.0 | 14.8 | 13.1 | 15.5 | 12.8 | top |  |
| 5 | Gorget of Remorse (278475) | 10.4 |  |  |  | 10.4 | 14.7 | 8.7 | 12.6 | 11.4 | top |  |
| 6 | Onyxia Tooth Pendant (18404) | 9.5 |  |  |  | 9.5 | 14.2 | 7.0 | 10.6 | 9.1 | top |  |
| 7 | Locket of Forbidden Love (279498) | 10.7 |  |  |  | 10.7 | 14.0 | 10.5 | 12.0 | 11.3 | top |  |
| 8 | Skywarden Pendant (278298) | 9.7 |  |  |  | 9.7 | 13.9 | 7.7 | 10.4 | 9.6 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 10.5 |  |  |  | 10.5 | 10.0 | 11.5 | 12.4 | 8.7 | top, guide |  |
| 10 | Amulet of the Darkmoon (19491) | 11.1 |  |  |  | 11.1 | 11.3 | 11.9 | 10.8 | 10.2 | top, guide |  |
| 11 | Talisman of Evasion (13177) | 10.4 |  |  |  | 10.4 | 10.0 | 11.3 | 11.7 | 10.4 | top, guide |  |
| 12 | Evil Eye Pendant (18381) | 10.2 |  |  |  | 10.2 | 9.5 | 11.6 | 10.6 | 8.7 | top, guide |  |
| 13 | Everstaring Abomination Eye (284097) | 7.4 |  |  |  | 7.4 | 11.5 | 5.0 | 8.9 | 7.5 | top |  |
| 14 | Star of Mystaria (12103) | 5.9 |  |  |  | 5.9 | 11.1 | 2.8 | 7.5 | 6.4 | top |  |
| 15 | Beads of Ogre Might (22150) | 6.8 |  |  |  | 6.8 | 10.8 | 4.1 | 8.0 | 7.0 | top, guide |  |
| 16 | Verek's Collar (11755) | 9.1 |  |  |  | 9.1 | 9.3 | 9.2 | 10.5 | 9.5 | top |  |
| 17 | Mark of Captivity (287024) | 9.1 |  |  |  | 9.1 | 9.1 | 9.4 | 10.4 | 7.8 | top |  |
| 18 | Eskhandar's Collar (18205) | 7.7 |  |  | 0.6 | 8.3 | 9.8 | 7.6 | 9.0 | 7.8 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 9.0 |  |  |  | 9.0 | 9.5 | 9.3 | 9.4 | 8.3 | top |  |
| 20 | Riptide Pendant (278933) | 8.0 |  |  |  | 8.0 | 9.5 | 7.1 | 8.5 | 7.4 | top |  |
| 21 | Nacreous Shell Necklace (22403) | 5.2 |  |  |  | 5.2 | 9.2 | 2.8 | 6.5 | 5.5 | top |  |
| 22 | Sentinel's Medallion (19538) | 8.3 |  |  |  | 8.3 | 8.5 | 9.2 | 8.3 | 7.7 | top |  |
| 24 | Whisperchain Amulet (278453) | 7.8 |  |  |  | 7.8 | 9.0 | 7.3 | 9.1 | 7.6 | top |  |
| 25 | Prismatic Pendant of the Champion (12048, suffix 990417) | 7.9 |  |  |  | 7.9 | 8.1 | 8.1 | 8.9 | 6.9 | top |  |
| 25 | Prismatic Pendant of the Defender (12048, suffix 990423) | 7.6 |  |  |  | 7.6 | 7.7 | 8.1 | 8.8 | 6.6 | top |  |
| 26 | Vermilion Necklace of the Defender (12027, suffix 990424) | 7.3 |  |  |  | 7.3 | 7.3 | 7.7 | 8.4 | 6.2 | top |  |
| 27 | Granite Necklace of the Defender (12036, suffix 990424) | 7.3 |  |  |  | 7.3 | 7.3 | 7.7 | 8.4 | 6.2 | top |  |
| 28 | Jungle Necklace of the Defender (12046, suffix 990424) | 7.3 |  |  |  | 7.3 | 7.3 | 7.7 | 8.4 | 6.2 | top |  |
| 71 | Lei of Lilies (1315) | 3.7 |  |  |  | 3.7 | 4.0 | 3.8 | 4.2 | 3.4 | unvalued: unmodelled use |  |

## shoulder (37 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 38.2 |  |  | 4.9 | 43.2 | 43.3 | 44.6 | 45.0 | 38.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Doomwarden Spaulders (278987) | 37.2 |  |  |  | 37.2 | 39.1 | 37.9 | 40.8 | 34.5 | top |  |
| 3 | Mantle of the Greatstag (278212) | 38.4 |  |  |  | 38.4 | 38.0 | 40.1 | 40.6 | 33.8 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 33.0 |  |  | 4.9 | 38.0 | 38.2 | 39.2 | 39.6 | 34.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Highlander's Leather Shoulders (20059) | 32.4 |  |  | 1.4 | 33.8 | 34.1 | 34.7 | 34.0 | 30.6 | top |  |
| 6 | Spaulders of Lost Paths (278421) | 30.1 |  |  |  | 30.1 | 34.0 | 29.0 | 30.9 | 27.9 | top |  |
| 7 | Feralheart Pauldrons (226798) | 30.6 |  |  | 1.4 | 32.0 | 32.0 | 32.9 | 33.3 | 28.5 | top, guide |  |
| 8 | Twin Fang Mantle (278660) | 30.7 |  |  |  | 30.7 | 33.1 | 30.1 | 31.3 | 28.3 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 30.6 |  |  | 1.2 | 31.8 | 32.4 | 32.4 | 32.3 | 28.8 | top |  |
| 10 | Theramore Pauldrons (271955) | 30.2 |  |  |  | 30.2 | 31.0 | 31.5 | 29.8 | 27.5 | top |  |
| 11 | Grovekeeper Mantle (280993) | 30.4 |  |  |  | 30.4 | 31.4 | 31.0 | 30.9 | 27.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Auroral Epaulets (278607) | 21.1 |  |  |  | 21.1 | 28.6 | 16.2 | 22.9 | 20.5 | top |  |
| 13 | Truestrike Shoulders (12927) | 22.9 |  |  |  | 22.9 | 28.5 | 19.2 | 24.6 | 21.8 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 26.3 |  |  |  | 26.3 | 27.2 | 26.8 | 26.8 | 23.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 26.5 |  |  |  | 26.5 | 26.9 | 27.0 | 26.9 | 24.0 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 24.2 |  |  | 1.6 | 25.8 | 26.3 | 26.6 | 25.4 | 23.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Feralheart Spaulders (226778) | 21.1 |  |  | 1.4 | 22.5 | 26.4 | 20.2 | 23.9 | 21.1 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 24.9 |  |  |  | 24.9 | 24.7 | 26.3 | 24.3 | 22.5 | top |  |
| 19 | Death's Clutch (14503) | 23.8 |  |  |  | 23.8 | 26.2 | 22.8 | 24.3 | 22.0 | top |  |
| 20 | Feralheart Epaulets (226790) | 24.0 |  |  | 1.4 | 25.3 | 26.1 | 25.6 | 25.5 | 23.2 | top |  |
| 21 | Grovekeeper Shoulderpads (280999) | 23.3 |  |  | 2.0 | 25.3 | 26.1 | 25.5 | 26.1 | 22.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Sunken Spaulders (278442) | 23.7 |  |  |  | 23.7 | 25.3 | 23.5 | 24.6 | 21.5 | top |  |
| 24 | Mantle of Malignant Ascension (279482) | 23.3 |  |  |  | 23.3 | 24.7 | 23.1 | 24.0 | 21.2 | top |  |
| 25 | Spaulders of the Unseen (13116) | 23.1 |  |  |  | 23.1 | 22.9 | 24.5 | 22.5 | 20.9 | top |  |
| 26 | Stormshroud Shoulders (15058) | 22.8 |  |  |  | 22.8 | 24.0 | 22.5 | 24.1 | 22.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 29 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 22.9 |  |  |  | 22.9 | 23.0 | 23.8 | 23.1 | 20.6 | top, guide |  |
| 31 | Grovekeeper Pauldrons (280976) | 22.9 |  |  |  | 22.9 | 23.7 | 23.4 | 23.7 | 20.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 32 | Flamescarred Shoulders (18374) | 23.0 |  |  |  | 23.0 | 23.0 | 23.6 | 22.8 | 20.4 | top |  |
| 35 | Grovekeeper Shoulderpads (273886) | 20.5 |  |  | 2.0 | 22.5 | 23.2 | 22.7 | 23.2 | 20.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 47 | Feralheart Mantle (226785) | 18.9 |  |  | 1.4 | 20.3 | 20.7 | 20.5 | 20.8 | 18.4 | set partner |  |
| 49 | Grovekeeper Pauldrons (273894) | 20.1 |  |  |  | 20.1 | 20.8 | 20.5 | 20.8 | 18.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Defias Enforcer's Shoulderpads (276741) | 19.8 |  |  |  | 19.8 | 20.7 | 19.5 | 20.4 | 18.0 | unvalued: set not in the sim |  |
| 56 | Wildheart Spaulders (16718) | 16.8 |  |  | 1.6 | 18.4 | 18.9 | 18.7 | 18.9 | 16.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Mantle (16701) | 12.0 |  |  | 1.4 | 13.4 | 14.0 | 13.5 | 14.1 | 12.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Mantle (16689) | 9.0 |  |  | 1.4 | 10.4 | 11.0 | 10.5 | 10.8 | 9.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 8.3 |  |  | 1.4 | 9.6 | 10.1 | 9.7 | 9.9 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 6.2 |  |  |  | 6.2 | 6.0 | 6.2 | 6.1 | 5.5 | unvalued: set not in the sim |  |

## back (25 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 20.1 |  |  |  | 20.1 | 24.1 | 18.1 | 22.6 | 18.6 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 17.9 |  |  |  | 17.9 | 22.7 | 15.8 | 18.8 | 17.2 | top, guide |  |
| 3 | Cloak of the Verdant Conclave (278446) | 18.5 |  |  |  | 18.5 | 20.9 | 18.9 | 21.6 | 18.4 | top |  |
| 4 | Cloak of the Unerring (278412) | 17.3 |  |  |  | 17.3 | 21.3 | 15.0 | 18.4 | 16.5 | top |  |
| 5 | Eskhandar's Pelt (18204) | 14.4 |  |  | 0.6 | 15.0 | 19.9 | 12.0 | 16.5 | 14.5 | top |  |
| 6 | Stalwart Cloak (272415) | 14.7 |  |  |  | 14.7 | 18.7 | 12.4 | 16.5 | 13.9 | top, guide |  |
| 7 | Redoubt Cloak (18495) | 15.9 |  |  |  | 15.9 | 15.8 | 16.7 | 17.7 | 13.8 | top, guide |  |
| 8 | Shifting Cloak (18511) | 16.5 |  |  |  | 16.5 | 16.6 | 17.5 | 16.9 | 16.5 | top |  |
| 9 | Astral Veil (278539) | 12.1 |  |  |  | 12.1 | 16.5 | 9.5 | 13.6 | 11.7 | top |  |
| 10 | Howler's Furs (272414) | 12.4 |  |  |  | 12.4 | 16.3 | 9.7 | 13.5 | 11.9 | top, guide |  |
| 11 | Drape of the Black Thorn (278215) | 14.2 |  |  |  | 14.2 | 15.6 | 13.5 | 14.9 | 13.0 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 14.8 |  |  |  | 14.8 | 15.4 | 15.2 | 14.9 | 13.5 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | 15.1 | 13.2 | top, guide |  |
| 14 | Decayer's Drape (278270) | 11.3 |  |  |  | 11.3 | 15.0 | 8.7 | 12.5 | 10.5 | top |  |
| 15 | Bloodmoon Cloak (12967) | 13.6 |  |  |  | 13.6 | 13.8 | 14.1 | 14.9 | 12.0 | top |  |
| 16 | Phantom Commander Cloak (278259) | 13.3 |  |  |  | 13.3 | 13.0 | 14.5 | 12.3 | 12.2 | top |  |
| 17 | Fel Cape (279269) | 13.0 |  |  |  | 13.0 | 14.4 | 12.7 | 13.9 | 11.9 | top |  |
| 18 | Cloak of Warding (18413) | 12.9 |  |  |  | 12.9 | 12.6 | 13.5 | 14.1 | 11.0 | top, guide |  |
| 19 | Shadow Prowler's Cloak (22269) | 13.1 |  |  |  | 13.1 | 13.1 | 14.0 | 12.8 | 11.9 | top |  |
| 20 | Predator's Shroud (287044) | 13.3 |  |  |  | 13.3 | 13.7 | 13.8 | 13.6 | 12.1 | top |  |
| 21 | Pale Moon Cloak (18734) | 12.5 |  |  |  | 12.5 | 13.7 | 11.5 | 13.8 | 11.9 | top |  |
| 22 | Cloak of the Tidemistress (276737) | 11.6 |  |  |  | 11.6 | 13.8 | 10.5 | 12.8 | 10.7 | top |  |
| 23 | Cloak of the Honor Guard (20073) | 13.3 |  |  |  | 13.3 | 13.7 | 13.3 | 13.5 | 12.1 | top |  |
| 24 | The Emperor's New Cape (11930) | 13.0 |  |  |  | 13.0 | 13.4 | 13.6 | 13.4 | 11.8 | top |  |
| 27 | Phantasmal Cloak (18689) | 12.3 |  |  |  | 12.3 | 12.8 | 12.1 | 13.0 | 11.1 | top |  |

## chest (33 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 47.0 |  |  | 4.9 | 52.0 | 52.2 | 53.6 | 53.8 | 46.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Dreambound Husk (278429) | 49.1 |  |  |  | 49.1 | 48.6 | 50.5 | 51.0 | 43.4 | top |  |
| 3 | Tunic of the Restless (278449) | 44.0 |  |  |  | 44.0 | 48.3 | 42.6 | 45.1 | 41.1 | top |  |
| 4 | Scarletfang Vest (278935) | 40.1 |  |  |  | 40.1 | 48.3 | 37.3 | 41.2 | 39.2 | top |  |
| 5 | Feralheart Armor (226804) | 43.8 |  |  | 1.4 | 45.1 | 45.5 | 46.3 | 47.0 | 40.4 | top, guide |  |
| 6 | Vest of the Lightless Sky (278509) | 40.6 |  |  |  | 40.6 | 45.9 | 38.2 | 41.5 | 37.7 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 41.7 |  |  |  | 41.7 | 45.5 | 40.7 | 42.1 | 38.5 | top |  |
| 8 | Grovekeeper Leathers (280994) | 41.5 |  |  |  | 41.5 | 42.5 | 42.8 | 41.6 | 37.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Vest (281000) | 34.7 |  |  | 2.0 | 36.7 | 42.4 | 34.1 | 38.9 | 34.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 35.6 |  |  |  | 35.6 | 39.4 | 34.9 | 34.9 | 33.1 | top |  |
| 11 | Songbird Blouse (13378) | 36.4 |  |  |  | 36.4 | 36.3 | 37.6 | 38.0 | 32.3 | top, guide |  |
| 12 | Shadowcraft Tunic (16721) | 33.6 |  |  | 1.6 | 35.2 | 37.9 | 34.9 | 35.4 | 32.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Feralheart Tunic (226795) | 34.7 |  |  | 1.4 | 36.0 | 37.5 | 36.3 | 36.3 | 32.9 | top |  |
| 14 | Demonhide Harness (278608) | 33.1 |  |  |  | 33.1 | 34.7 | 33.1 | 34.3 | 30.0 | top |  |
| 15 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 31.9 |  |  |  | 31.9 | 31.9 | 32.5 | 33.6 | 28.2 | top |  |
| 16 | Supreme Breastplate of the Champion (15442, suffix 990595) | 31.9 |  |  |  | 31.9 | 31.9 | 32.5 | 33.6 | 28.2 | top |  |
| 17 | Hyena Hide Jerkin (18478) | 31.4 |  |  |  | 31.4 | 30.8 | 33.1 | 32.3 | 27.7 | top |  |
| 18 | Ghansurok Hide Tunic (275708) | 30.9 |  |  |  | 30.9 | 31.1 | 32.9 | 30.3 | 28.0 | top |  |
| 19 | Grovekeeper Chestguard (280974) | 31.8 |  |  |  | 31.8 | 32.9 | 32.4 | 32.9 | 28.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 31.1 |  |  |  | 31.1 | 31.1 | 31.8 | 32.9 | 27.6 | top |  |
| 21 | Timbermaw Tunic (252484) | 32.1 |  |  |  | 32.1 | 32.8 | 31.9 | 31.1 | 29.2 | top, guide |  |
| 22 | Nightshade Tunic of the Champion (10220, suffix 990575) | 30.8 |  |  |  | 30.8 | 30.8 | 31.4 | 32.5 | 27.3 | top |  |
| 25 | Feralheart Embrace (226783) | 29.1 |  |  | 1.4 | 30.5 | 31.1 | 30.8 | 31.7 | 27.4 | set partner |  |
| 27 | Defias Enforcer's Chest (287020) | 29.5 |  |  |  | 29.5 | 29.5 | 30.6 | 29.0 | 26.8 | unvalued: set not in the sim |  |
| 29 | Cadaverous Armor (14637) | 27.7 |  |  | 1.5 | 29.3 | 29.6 | 28.8 | 29.8 | 27.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 39 | Feralheart Vest (226776) | 26.5 |  |  | 1.4 | 27.8 | 28.3 | 27.9 | 28.7 | 24.8 | set partner |  |
| 50 | Wildheart Vest (16706) | 23.5 |  |  | 1.6 | 25.1 | 25.6 | 25.4 | 25.8 | 22.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Stormshroud Armor (15056) | 24.0 |  |  |  | 24.0 | 25.7 | 23.2 | 24.8 | 23.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 88 | Dreadmist Robe (16700) | 17.1 |  |  | 1.4 | 18.5 | 19.4 | 18.6 | 19.6 | 16.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Robe (16690) | 14.3 |  |  | 1.4 | 15.6 | 16.4 | 15.8 | 16.4 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Tunic (13388) | 14.1 |  |  | 0.8 | 14.9 | 15.6 | 15.1 | 15.6 | 13.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 133 | Magister's Robes (16688) | 12.8 |  |  | 1.4 | 14.2 | 14.9 | 14.3 | 14.7 | 13.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 8.2 |  |  |  | 8.2 | 8.0 | 8.3 | 8.1 | 7.3 | unvalued: set not in the sim |  |

## wrist (31 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 23.4 |  |  |  | 23.4 | 28.8 | 20.9 | 24.4 | 22.3 | top, current | yes |
| 2 | Destructive Bindings (278948) | 22.1 |  |  |  | 22.1 | 27.5 | 19.2 | 23.4 | 21.4 | top |  |
| 3 | Astral Bindings (278300) | 23.2 |  |  |  | 23.2 | 24.7 | 23.7 | 25.8 | 21.7 | top |  |
| 4 | Stillwind's Bindings (278502) | 21.6 |  |  |  | 21.6 | 25.2 | 20.1 | 22.3 | 20.3 | top |  |
| 5 | Feralheart Wristguards (226796) | 19.5 |  |  | 1.4 | 20.8 | 21.0 | 21.3 | 21.8 | 18.7 | top, guide |  |
| 6 | Blackmist Armguards (12966) | 17.2 |  |  |  | 17.2 | 21.0 | 14.7 | 19.0 | 16.5 | top, guide |  |
| 7 | Magistrate's Cuffs (18726) | 18.9 |  |  |  | 18.9 | 18.7 | 19.7 | 20.6 | 16.4 | top |  |
| 8 | Forest Stalker's Bracers (19587) | 19.6 |  |  |  | 19.6 | 19.6 | 20.5 | 19.1 | 17.8 | top |  |
| 9 | Bands of the Abyss (278435) | 18.9 |  |  |  | 18.9 | 18.9 | 19.8 | 18.5 | 17.2 | top |  |
| 10 | Dreamsap Wristguards (278542) | 14.7 |  |  |  | 14.7 | 18.6 | 12.4 | 16.0 | 14.0 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 17.2 |  |  |  | 17.2 | 17.2 | 18.0 | 16.7 | 15.6 | top |  |
| 12 | Malefic Bracers (18700) | 17.0 |  |  |  | 17.0 | 17.2 | 17.7 | 17.8 | 15.2 | top, guide |  |
| 13 | Feralheart Bands (226788) | 15.7 |  |  | 1.4 | 17.0 | 17.4 | 17.4 | 17.1 | 15.6 | top |  |
| 14 | Yeti Hide Bracers (19113) | 16.9 |  |  |  | 16.9 | 17.2 | 17.3 | 17.2 | 15.3 | top |  |
| 15 | Shadowcraft Bracers (16710) | 14.8 |  |  | 1.6 | 16.4 | 16.3 | 17.3 | 16.1 | 15.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of the Eclipse (18375) | 16.2 |  |  |  | 16.2 | 16.3 | 16.6 | 16.1 | 14.7 | top |  |
| 17 | Wristguards of Renown (22204) | 16.0 |  |  |  | 16.0 | 16.2 | 16.5 | 16.0 | 14.5 | top |  |
| 18 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 14.6 |  |  |  | 14.6 | 14.6 | 14.9 | 15.5 | 12.9 | top |  |
| 19 | Black Court Bindings (279047) | 11.6 |  |  |  | 11.6 | 15.5 | 9.3 | 12.9 | 11.2 | top |  |
| 20 | Mighty Armsplints of the Champion (10147, suffix 990421) | 14.5 |  |  |  | 14.5 | 14.5 | 14.8 | 15.4 | 12.8 | top |  |
| 21 | Supreme Bracers of the Champion (15436, suffix 990421) | 14.5 |  |  |  | 14.5 | 14.5 | 14.8 | 15.4 | 12.8 | top |  |
| 22 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 14.4 |  |  |  | 14.4 | 14.4 | 15.0 | 14.4 | 12.6 | top |  |
| 23 | Darkwater Bracers of the Monkey (10800, suffix 610) | 14.4 |  |  |  | 14.4 | 14.3 | 14.9 | 14.8 | 13.3 | top |  |
| 25 | Deepfury Bracers (13120) | 14.0 |  |  |  | 14.0 | 13.9 | 14.9 | 13.6 | 12.7 | top |  |
| 26 | Moonwake Bands (278210) | 11.0 |  |  |  | 11.0 | 14.8 | 8.6 | 12.3 | 10.6 | top |  |
| 38 | Feralheart Wraps (226775) | 11.4 |  |  | 1.4 | 12.7 | 13.1 | 12.9 | 13.1 | 11.6 | set partner |  |
| 40 | Feralheart Bindings (226782) | 11.4 |  |  | 1.4 | 12.7 | 13.0 | 12.9 | 13.1 | 11.6 | set partner |  |
| 57 | Wildheart Bracers (16714) | 8.3 |  |  | 1.6 | 9.9 | 10.1 | 9.8 | 9.9 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Bracers (16703) | 7.4 |  |  | 1.4 | 8.8 | 9.3 | 8.9 | 9.3 | 8.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Bracers (16697) | 6.3 |  |  | 1.4 | 7.7 | 8.0 | 7.8 | 8.1 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Bindings (16683) | 6.1 |  |  | 1.4 | 7.5 | 7.9 | 7.4 | 7.8 | 6.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 33.1 |  |  | 4.9 | 38.0 | 39.9 | 38.8 | 41.3 | 35.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 34.4 |  |  |  | 34.4 | 39.3 | 32.4 | 38.2 | 32.1 | top |  |
| 3 | Mooncrusher Handguards (278924) | 34.2 |  |  |  | 34.2 | 36.0 | 34.7 | 37.6 | 31.6 | top |  |
| 4 | Talons of the Iron Raven (279503) | 33.4 |  |  |  | 33.4 | 36.3 | 34.1 | 36.4 | 32.4 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 28.1 |  |  | 4.9 | 33.0 | 34.7 | 33.6 | 35.7 | 30.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Feralheart Grips (226802) | 29.6 |  |  | 1.4 | 30.9 | 30.8 | 31.8 | 33.0 | 29.0 | top, guide |  |
| 7 | Songwood Grasps (278941) | 23.3 |  |  |  | 23.3 | 31.7 | 18.3 | 25.8 | 22.9 | top |  |
| 8 | Godhunter Grips (278390) | 29.3 |  |  |  | 29.3 | 31.4 | 28.9 | 29.5 | 27.0 | top |  |
| 9 | Gloves of Stolen Divinity (280209) | 29.1 |  |  |  | 29.1 | 30.2 | 29.8 | 28.8 | 26.6 | top |  |
| 10 | Theramore Gloves (271948) | 28.6 |  |  |  | 28.6 | 28.7 | 30.0 | 28.1 | 26.0 | top |  |
| 11 | Grovekeeper Mitts (280997) | 27.6 |  |  |  | 27.6 | 28.4 | 28.5 | 27.7 | 25.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Quickdraw Gloves (18377) | 26.0 |  |  |  | 26.0 | 25.8 | 27.0 | 27.5 | 23.6 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 24.6 |  |  |  | 24.6 | 24.1 | 25.7 | 25.8 | 22.3 | top |  |
| 14 | Theramore Gloves (271949) | 24.5 |  |  |  | 24.5 | 24.6 | 25.7 | 24.0 | 22.3 | top |  |
| 15 | Vaelorian's Clutches (278264) | 24.5 |  |  |  | 24.5 | 24.4 | 25.3 | 24.1 | 21.7 | top |  |
| 16 | Grovekeeper Mitts (273889) | 24.2 |  |  |  | 24.2 | 24.9 | 25.0 | 24.3 | 21.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 23.8 |  |  |  | 23.8 | 24.0 | 24.8 | 24.2 | 21.4 | top, guide |  |
| 18 | Grovekeeper Handguards (280965) | 22.2 |  |  |  | 22.2 | 24.1 | 22.2 | 23.3 | 20.2 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 19 | Grovekeeper Grips (281003) | 20.5 |  |  | 2.0 | 22.5 | 23.4 | 22.9 | 23.4 | 20.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Rothide Handguards (278430) | 21.9 |  |  |  | 21.9 | 22.3 | 22.1 | 23.4 | 20.2 | top |  |
| 21 | Shadowcraft Gloves (16712) | 20.5 |  |  | 1.6 | 22.1 | 22.2 | 22.8 | 21.9 | 20.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Feralheart Fists (226793) | 20.7 |  |  | 1.4 | 22.0 | 22.4 | 22.6 | 22.0 | 20.1 | top |  |
| 23 | Timbermaw Brawlers (19049) | 22.2 |  |  |  | 22.2 | 22.3 | 22.6 | 21.8 | 20.1 | top |  |
| 29 | Grovekeeper Handguards (273893) | 19.8 |  |  |  | 19.8 | 21.5 | 19.7 | 20.7 | 18.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Grovekeeper Grips (273885) | 18.1 |  |  | 2.0 | 20.0 | 20.8 | 20.4 | 20.8 | 18.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Cadaverous Gloves (14640) | 18.5 |  |  | 1.5 | 20.0 | 20.4 | 19.7 | 20.4 | 18.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Stormshroud Gloves (21278) | 15.9 |  |  |  | 15.9 | 20.2 | 13.1 | 16.8 | 15.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Dreadmist Wraps (16705) | 12.9 |  |  | 1.4 | 14.3 | 18.4 | 12.0 | 15.8 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Feralheart Hands (226777) | 15.6 |  |  | 1.4 | 16.9 | 17.3 | 17.1 | 17.5 | 15.4 | set partner |  |
| 61 | Feralheart Gauntlets (226784) | 15.2 |  |  | 1.4 | 16.5 | 16.9 | 16.7 | 17.0 | 15.1 | set partner |  |
| 87 | Wildheart Gloves (16717) | 11.1 |  |  | 1.6 | 12.7 | 12.7 | 12.9 | 12.7 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Gloves (16684) | 8.5 |  |  | 1.4 | 9.8 | 10.3 | 10.0 | 10.3 | 9.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Gloves (16692) | 8.5 |  |  | 1.4 | 9.8 | 10.2 | 10.0 | 10.3 | 9.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 37.4 |  |  |  | 37.4 | 36.6 | 40.0 | 38.8 | 32.9 | top, current | yes |
| 2 | Lover's Guile (278965) | 29.8 |  |  |  | 29.8 | 34.4 | 28.0 | 30.7 | 28.0 | top |  |
| 3 | Feralheart Waistguard (226797) | 27.5 |  |  | 1.4 | 28.8 | 28.7 | 29.9 | 30.3 | 25.6 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 23.5 |  |  |  | 23.5 | 27.9 | 22.0 | 23.5 | 22.2 | top |  |
| 5 | Wildkeeper's Cord (278204) | 20.5 |  |  |  | 20.5 | 26.4 | 17.0 | 22.4 | 19.6 | top |  |
| 6 | Veilpiercer Girdle (280070) | 24.7 |  |  |  | 24.7 | 24.2 | 26.2 | 26.3 | 21.6 | top |  |
| 7 | Shifter's Belt (272396) | 24.6 |  |  |  | 24.6 | 24.7 | 25.7 | 24.0 | 22.4 | top, guide |  |
| 8 | Feralheart Girdle (226789) | 21.3 |  |  | 1.4 | 22.7 | 25.6 | 21.4 | 23.3 | 21.2 | top, guide |  |
| 9 | Nagmara's Whipping Belt (11866) | 23.0 |  |  |  | 23.0 | 22.6 | 23.8 | 24.9 | 20.0 | top |  |
| 10 | Winterhide Cinch (278616) | 21.8 |  |  |  | 21.8 | 24.9 | 21.2 | 23.5 | 21.1 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 23.2 |  |  |  | 23.2 | 23.6 | 24.1 | 23.9 | 20.9 | top, guide |  |
| 12 | Vosh'gajin's Strand (13962) | 22.0 |  |  |  | 22.0 | 22.6 | 22.2 | 24.0 | 20.9 | top |  |
| 13 | Girdle of Beastial Fury (11686) | 21.2 |  |  |  | 21.2 | 21.1 | 21.4 | 22.4 | 18.7 | top |  |
| 14 | Frostbite Girdle (14502) | 21.1 |  |  |  | 21.1 | 21.2 | 22.0 | 21.1 | 19.1 | top |  |
| 15 | Belt of the Trickster (22325) | 20.5 |  |  |  | 20.5 | 20.3 | 21.8 | 19.9 | 18.6 | top |  |
| 16 | Shadowcraft Belt (16713) | 19.3 |  |  | 1.6 | 20.9 | 20.9 | 21.5 | 20.7 | 19.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Cadaverous Belt (14636) | 19.1 |  |  | 1.5 | 20.7 | 21.1 | 20.3 | 21.4 | 19.6 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 18 | Serpentine Sash (13118) | 20.6 |  |  |  | 20.6 | 20.9 | 21.4 | 20.7 | 18.7 | top |  |
| 19 | Highlander's Leather Girdle (20045) | 18.7 |  |  | 1.4 | 20.0 | 21.3 | 19.4 | 20.6 | 18.3 | top |  |
| 20 | Might of the Timbermaw (19044) | 20.7 |  |  |  | 20.7 | 20.9 | 21.0 | 20.4 | 18.8 | top |  |
| 21 | Stormpike Leather Girdle (19093) | 20.4 |  |  |  | 20.4 | 20.7 | 20.9 | 20.6 | 18.5 | top |  |
| 22 | Hivethrasher's Girdle (275614) | 20.0 |  |  |  | 20.0 | 20.6 | 20.7 | 20.7 | 18.1 | top, guide |  |
| 23 | Adventurer's Belt of the Champion (10259, suffix 990374) | 19.4 |  |  |  | 19.4 | 19.5 | 19.8 | 20.6 | 17.2 | top |  |
| 27 | Cloudrunner Girdle (13252) | 19.4 |  |  |  | 19.4 | 19.3 | 19.9 | 19.0 | 17.4 | guide |  |
| 32 | Feralheart Sash (226772) | 16.3 |  |  | 1.4 | 17.6 | 19.0 | 17.4 | 18.3 | 16.2 | set partner |  |
| 34 | Highlander's Lizardhide Girdle (20046) | 16.3 |  |  | 1.2 | 17.5 | 19.0 | 17.3 | 18.3 | 16.0 | set partner |  |
| 45 | Feralheart Cord (226780) | 15.3 |  |  | 1.4 | 16.6 | 17.1 | 16.8 | 17.3 | 15.2 | set partner |  |
| 54 | Wildheart Belt (16716) | 13.2 |  |  | 1.6 | 14.8 | 15.3 | 15.0 | 15.3 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Belt (16702) | 8.7 |  |  | 1.4 | 10.0 | 10.6 | 10.1 | 10.6 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Magister's Belt (16685) | 7.2 |  |  | 1.4 | 8.5 | 9.1 | 8.6 | 9.0 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Belt (16696) | 6.4 |  |  | 1.4 | 7.7 | 8.2 | 7.8 | 8.0 | 7.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 45.2 |  |  | 4.9 | 50.1 | 50.3 | 51.8 | 51.6 | 45.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 44.8 |  |  |  | 44.8 | 46.2 | 46.3 | 47.8 | 41.0 | top, guide |  |
| 3 | Leggings of Forgotten Duty (278248) | 42.6 |  |  |  | 42.6 | 43.0 | 43.6 | 46.1 | 38.0 | top |  |
| 4 | Nightsaber Leggings (279488) | 41.6 |  |  |  | 41.6 | 45.5 | 41.0 | 42.6 | 38.4 | top, current |  |
| 5 | Grovekeeper Leggings (273896) | 38.7 |  |  | 4.9 | 43.7 | 43.8 | 45.1 | 45.0 | 39.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Feralheart Legguards (226799) | 40.8 |  |  | 1.4 | 42.2 | 42.2 | 43.5 | 44.5 | 37.5 | top, guide |  |
| 7 | Leggings of the White Summit (278319) | 37.8 |  |  |  | 37.8 | 44.2 | 34.0 | 40.2 | 35.2 | top |  |
| 8 | Dusksong Dungarees (278294) | 40.7 |  |  |  | 40.7 | 43.1 | 41.8 | 42.6 | 39.1 | top |  |
| 9 | Sentinel's Leather Pants (22749) | 40.3 |  |  |  | 40.3 | 41.6 | 41.7 | 40.7 | 36.6 | top |  |
| 10 | Grovekeeper Kilt (280995) | 37.0 |  |  |  | 37.0 | 38.1 | 37.8 | 37.3 | 33.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Warstrife Leggings (11821) | 35.6 |  |  |  | 35.6 | 35.6 | 36.6 | 38.0 | 33.0 | top, guide |  |
| 12 | Sentinel's Lizardhide Pants (22750) | 35.2 |  |  |  | 35.2 | 36.3 | 35.5 | 36.0 | 31.8 | top |  |
| 13 | Plaguehound Leggings (18736) | 31.3 |  |  |  | 31.3 | 34.6 | 30.7 | 31.3 | 29.1 | top |  |
| 14 | Leggings of Freedom and Sorrow (270115) | 32.6 |  |  |  | 32.6 | 32.2 | 34.5 | 34.0 | 28.8 | top |  |
| 15 | Grovekeeper Kilt (273888) | 32.4 |  |  |  | 32.4 | 33.5 | 33.2 | 32.7 | 29.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Blademaster Leggings (12963) | 28.7 |  |  |  | 28.7 | 33.3 | 25.5 | 30.9 | 29.7 | top |  |
| 17 | Unbridled Leggings (18298) | 30.3 |  |  |  | 30.3 | 30.0 | 31.2 | 32.4 | 26.6 | top |  |
| 18 | Shadowcraft Pants (16709) | 28.9 |  |  | 1.6 | 30.5 | 30.3 | 32.1 | 30.0 | 27.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Grovekeeper Trousers (281001) | 28.9 |  |  | 2.0 | 30.9 | 32.0 | 31.4 | 32.0 | 28.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Cured Staghide Leggings (276339) | 30.0 |  |  |  | 30.0 | 29.3 | 31.8 | 31.3 | 26.3 | top |  |
| 21 | Crypt Stalker Leggings (13531) | 28.9 |  |  |  | 28.9 | 28.6 | 29.7 | 31.2 | 26.1 | top |  |
| 22 | Dreadspun Legwraps (278934) | 24.3 |  |  |  | 24.3 | 31.1 | 20.2 | 27.4 | 23.7 | top |  |
| 23 | Feralheart Trousers (226791) | 28.8 |  |  | 1.4 | 30.1 | 30.7 | 30.6 | 30.4 | 27.4 | top |  |
| 27 | Cabochon-Stitched Leggings (278663) | 28.9 |  |  |  | 28.9 | 30.4 | 28.9 | 30.1 | 26.1 | top |  |
| 28 | Cadaverous Leggings (14638) | 27.8 |  |  | 1.5 | 29.3 | 29.9 | 29.0 | 30.3 | 27.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 30 | Grovekeeper Legguards (280971) | 28.9 |  |  |  | 28.9 | 30.1 | 29.5 | 30.0 | 26.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 32 | Warbear Woolies (15065) | 29.3 |  |  |  | 29.3 | 29.5 | 29.8 | 28.9 | 26.6 | guide |  |
| 36 | Grovekeeper Trousers (273884) | 25.0 |  |  | 2.0 | 26.9 | 28.0 | 27.4 | 28.0 | 24.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 41 | Defias Enforcer's Legguards (276746) | 23.5 |  |  |  | 23.5 | 26.5 | 22.2 | 23.3 | 21.3 | unvalued: set not in the sim |  |
| 44 | Grovekeeper Legguards (273892) | 25.0 |  |  |  | 25.0 | 26.0 | 25.5 | 26.0 | 22.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Wildheart Kilt (16719) | 22.9 |  |  | 1.6 | 24.5 | 25.1 | 24.5 | 25.1 | 22.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Feralheart Pants (226787) | 22.6 |  |  | 1.4 | 23.9 | 24.4 | 24.2 | 24.7 | 21.7 | set partner |  |
| 54 | Feralheart Kilt (226779) | 21.8 |  |  | 1.4 | 23.2 | 23.6 | 23.5 | 23.8 | 21.0 | set partner |  |
| 65 | Stormshroud Pants (15057) | 21.3 |  |  |  | 21.3 | 23.1 | 20.5 | 22.2 | 20.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 86 | Magister's Leggings (16687) | 14.8 |  |  | 1.4 | 16.2 | 20.0 | 14.2 | 17.6 | 15.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Leggings (16699) | 13.6 |  |  | 1.4 | 15.0 | 15.7 | 15.2 | 15.8 | 13.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Skirt (16694) | 12.5 |  |  | 1.4 | 13.9 | 14.5 | 14.1 | 14.5 | 12.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | The Postmaster's Trousers (13389) | 12.5 |  |  | 0.8 | 13.3 | 14.0 | 13.5 | 14.0 | 12.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (37 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 34.3 |  |  | 4.9 | 39.3 | 42.4 | 38.1 | 42.0 | 35.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 36.8 |  |  |  | 36.8 | 41.2 | 34.5 | 40.1 | 33.4 | top |  |
| 3 | Grovekeeper Treads (273899) | 30.0 |  |  | 4.9 | 35.0 | 37.7 | 33.9 | 37.3 | 31.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 26.9 |  |  |  | 26.9 | 34.4 | 22.5 | 29.4 | 25.7 | top |  |
| 5 | Drudge Boots (21532) | 31.9 |  |  |  | 31.9 | 32.8 | 33.2 | 32.0 | 28.9 | top |  |
| 6 | Feralheart Treads (226803) | 29.5 |  |  | 1.4 | 30.8 | 31.3 | 31.5 | 32.2 | 27.8 | top, guide |  |
| 7 | Stillwater Striders (278930) | 30.7 |  |  |  | 30.7 | 31.6 | 31.9 | 30.5 | 28.0 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 30.0 |  |  |  | 30.0 | 29.8 | 31.8 | 29.2 | 27.2 | top |  |
| 9 | Foreststalker Treads (278480) | 30.3 |  |  |  | 30.3 | 31.3 | 31.2 | 30.4 | 27.5 | top |  |
| 10 | Grovekeeper Sandals (280996) | 30.0 |  |  |  | 30.0 | 30.5 | 31.2 | 29.8 | 27.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Grovekeeper Stompers (281002) | 24.1 |  |  | 2.0 | 26.1 | 30.5 | 24.1 | 27.7 | 24.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Ash Covered Boots (18716) | 27.0 |  |  |  | 27.0 | 26.9 | 28.1 | 28.1 | 25.6 | top, guide |  |
| 13 | Grovewalker Treads (278211) | 24.7 |  |  |  | 24.7 | 27.9 | 23.2 | 24.6 | 23.1 | top |  |
| 14 | Boots of Ferocity (22472) | 26.7 |  |  |  | 26.7 | 26.4 | 27.7 | 27.7 | 23.6 | top, guide |  |
| 15 | Grovekeeper Sandals (273891) | 26.1 |  |  |  | 26.1 | 26.7 | 27.2 | 26.0 | 23.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Highlander's Leather Boots (20052) | 25.1 |  |  | 1.4 | 26.5 | 26.8 | 27.2 | 26.8 | 24.0 | top |  |
| 17 | Grovekeeper Stompers (273887) | 21.3 |  |  | 2.0 | 23.2 | 27.2 | 21.4 | 24.7 | 21.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Ravasaur Hide Footpads (279905) | 24.8 |  |  |  | 24.8 | 24.9 | 25.5 | 26.5 | 21.9 | top |  |
| 19 | Highlander's Lizardhide Boots (20053) | 23.9 |  |  | 1.2 | 25.1 | 25.6 | 25.6 | 25.6 | 22.7 | top |  |
| 20 | Feralheart Walkers (226794) | 23.5 |  |  | 1.4 | 24.9 | 25.3 | 25.4 | 25.0 | 22.7 | top |  |
| 21 | Shadowcraft Boots (16711) | 22.8 |  |  | 1.6 | 24.4 | 25.4 | 25.0 | 24.2 | 22.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Dawn Treaders (19052) | 24.5 |  |  |  | 24.5 | 24.8 | 25.2 | 24.7 | 22.2 | top |  |
| 23 | Cadaverous Walkers (14641) | 22.6 |  |  | 1.5 | 24.2 | 24.7 | 24.2 | 25.1 | 21.9 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 24 | Coal Miner Boots (18043) | 23.5 |  |  |  | 23.5 | 23.5 | 24.0 | 25.0 | 20.6 | top |  |
| 25 | Dunestalker's Boots (20715) | 23.8 |  |  |  | 23.8 | 23.8 | 24.8 | 23.4 | 21.6 | top |  |
| 26 | Mongoose Boots (18506) | 23.2 |  |  |  | 23.2 | 23.0 | 24.6 | 22.6 | 21.0 | top |  |
| 34 | Grovekeeper Boots (280967) | 21.5 |  |  |  | 21.5 | 22.6 | 22.0 | 22.4 | 19.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Grovekeeper Boots (273895) | 19.0 |  |  |  | 19.0 | 19.8 | 19.3 | 19.7 | 17.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Defias Enforcer's Prowlers (287021) | 19.0 |  |  |  | 19.0 | 19.5 | 18.9 | 19.7 | 17.2 | unvalued: set not in the sim |  |
| 59 | Feralheart Galoshes (226774) | 17.6 |  |  | 1.4 | 18.9 | 19.4 | 19.2 | 19.5 | 17.2 | set partner |  |
| 60 | Feralheart Sandals (226781) | 17.6 |  |  | 1.4 | 18.9 | 19.3 | 19.2 | 19.5 | 17.2 | set partner |  |
| 64 | Wildheart Boots (16715) | 15.9 |  |  | 1.6 | 17.5 | 17.8 | 17.7 | 18.0 | 16.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Sandals (16704) | 12.5 |  |  | 1.4 | 13.8 | 14.4 | 14.0 | 14.7 | 12.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | The Postmaster's Treads (13391) | 11.6 |  |  | 0.8 | 12.4 | 13.1 | 12.5 | 13.1 | 11.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 9.5 |  |  | 1.4 | 10.8 | 11.3 | 11.0 | 11.3 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Boots (16682) | 8.8 |  |  | 1.4 | 10.1 | 10.5 | 10.2 | 10.5 | 9.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Stormcloth Boots (10039) | 8.5 |  |  |  | 8.5 | 8.7 | 8.6 | 9.0 | 7.7 | unvalued: set not in the sim |  |

## finger (36 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 16.2 |  |  |  | 16.2 | 16.4 | 16.9 | 18.5 | 13.9 | top, current |  |
| 2 | Gloomrunner's Ring (278426) | 12.7 |  |  |  | 12.7 | 18.5 | 9.8 | 14.2 | 12.7 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 14.7 |  |  |  | 14.7 | 16.3 | 15.5 | 17.9 | 14.0 | top, guide |  |
| 4 | Band of Fallen Ambition (280212) | 10.8 |  |  |  | 10.8 | 16.7 | 7.2 | 11.5 | 11.1 | top |  |
| 5 | Watcher's Signet of Vigilance (275980) | 13.6 |  |  |  | 13.6 | 15.1 | 14.3 | 16.6 | 13.0 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 10.6 |  |  |  | 10.6 | 14.9 | 7.8 | 12.1 | 10.4 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 12.0 |  |  |  | 12.0 | 13.6 | 12.7 | 14.8 | 11.7 | top |  |
| 8 | Don Julio's Band (19325) | 9.0 |  |  |  | 9.0 | 14.0 | 6.0 | 10.5 | 9.0 | top, guide |  |
| 9 | Ring of Awareness (272409) | 12.0 |  |  |  | 12.0 | 11.8 | 12.7 | 13.9 | 10.2 | top, guide |  |
| 10 | Watcher's Signet of Ferocity (275976) | 9.5 |  |  |  | 9.5 | 13.7 | 6.7 | 10.9 | 9.4 | top |  |
| 11 | Ring of Root and Star (278506) | 11.2 |  |  |  | 11.2 | 13.2 | 11.4 | 13.6 | 11.4 | top |  |
| 12 | Cutthroat's Signet (272408) | 9.9 |  |  |  | 9.9 | 13.6 | 8.2 | 10.6 | 9.8 | top, current |  |
| 13 | Ring of Last Light (278311) | 9.3 |  |  |  | 9.3 | 13.6 | 6.6 | 10.6 | 9.2 | top |  |
| 14 | The Uncertain Circle (278945) | 11.8 |  |  |  | 11.8 | 13.4 | 12.8 | 12.5 | 12.1 | top |  |
| 15 | Basaltus' Seal (278269) | 11.7 |  |  |  | 11.7 | 11.8 | 12.1 | 13.3 | 10.1 | top |  |
| 16 | Band of the Steadfast Hero (22331) | 11.0 |  |  |  | 11.0 | 11.0 | 11.6 | 12.7 | 9.4 | top, guide |  |
| 17 | Tracker's Signet of Ferocity (275972) | 8.3 |  |  |  | 8.3 | 12.4 | 5.6 | 9.7 | 8.3 | top |  |
| 18 | Initiate's Signet of Vigilance (275971) | 9.7 |  |  |  | 9.7 | 11.2 | 10.3 | 12.2 | 9.7 | top |  |
| 19 | Initiate's Signet of Ferocity (275968) | 7.7 |  |  |  | 7.7 | 11.7 | 5.0 | 9.0 | 7.7 | top |  |
| 20 | Signet of Darkhallow (278981) | 6.7 |  |  |  | 6.7 | 11.5 | 3.6 | 8.3 | 6.8 | top |  |
| 21 | Band of the Bound Wyrm (278395) | 6.3 |  |  |  | 6.3 | 11.3 | 3.2 | 7.9 | 6.7 | top |  |
| 22 | Venomvessel Ring (280015) | 6.9 |  |  |  | 6.9 | 11.3 | 4.3 | 8.4 | 7.1 | top |  |
| 23 | Purified Loop (278927) | 9.6 |  |  |  | 9.6 | 9.7 | 10.2 | 11.2 | 8.2 | top |  |
| 24 | Ezra's Seal of Authenticity (276396) | 9.8 |  |  |  | 9.8 | 10.1 | 9.9 | 11.1 | 9.4 | top |  |
| 25 | Ring of Demonic Potency (18315) | 9.3 |  |  |  | 9.3 | 9.1 | 10.0 | 10.8 | 7.8 | top, guide |  |
| 26 | Myrmidon's Signet (2246) | 10.1 |  |  |  | 10.1 | 10.7 | 10.3 | 10.6 | 9.3 | top |  |
| 27 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.8 |  |  |  | 8.8 | 8.6 | 9.6 | 9.8 | 9.2 | top |  |
| 27 | Drakeclaw Band of the Monkey (10795, suffix 610) | 9.7 |  |  |  | 9.7 | 9.6 | 10.6 | 10.4 | 8.5 | top |  |
| 29 | Naglering (11669) | 9.2 | -0.5 |  |  | 8.7 | 8.7 | 9.2 | 10.1 | 7.3 | top, guide |  |
| 31 | Ring of Binding (18813) | 7.9 |  |  |  | 7.9 | 8.2 | 8.6 | 9.8 | 7.1 | top |  |
| 32 | Band of Flesh (13373) | 8.8 |  |  |  | 8.8 | 9.4 | 8.9 | 9.6 | 8.0 | top, guide |  |
| 33 | Ouroboros Ring (260216) | 8.4 |  |  |  | 8.4 | 9.0 | 8.3 | 9.3 | 7.5 | guide |  |
| 38 | Innervating Band (18701) | 8.0 |  |  |  | 8.0 | 8.1 | 8.8 | 7.8 | 7.3 | top |  |
| 45 | Ring of Protection (15855) | 7.1 |  |  |  | 7.1 | 7.6 | 7.2 | 8.0 | 6.2 | guide |  |
| 129 | The Postmaster's Seal (13392) | 2.2 |  |  | 0.8 | 3.0 | 3.3 | 3.1 | 3.3 | 2.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 11.6 |  |  |  | 11.6 | 11.2 | 12.7 | 13.7 | 9.7 | top, current | yes |
| 2 | Defender's Grip Stabilizer (272440) | 10.3 |  |  |  | 10.3 | 9.3 | 11.5 | 12.2 | 8.2 | top, guide |  |
| 3 | Cannonball Runner (13382) | 1.3 | 9.1 |  |  | 10.4 | 12.2 | 9.2 | 10.8 | 10.6 | top, guide | yes |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 11.7 |  |  | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | top, current |  |
| 5 | The Lion Horn of Stormwind (14557) | 6.3 | 4.1 |  |  | 10.4 | 9.8 | 11.2 | 11.6 | 9.1 | top, guide |  |
| 6 | The Hanging Thread (278939) | 7.7 |  |  |  | 7.7 | 7.8 | 7.2 | 8.9 | 7.6 | top |  |
| 7 | Stormpike Insignia Rank 6 (17904) | 6.4 |  |  |  | 6.4 | 6.6 | 6.2 | 7.8 | 8.8 | top, unvalued: unmodelled use |  |
| 8 | Blackhand's Breadth (13965) | 1.7 | 5.6 |  |  | 7.3 | 8.2 | 6.8 | 7.4 | 7.3 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top, current |  |
| 10 | Onyxia Blood Talisman (18406) | 6.5 |  |  |  | 6.5 | 5.7 | 7.1 | 7.6 | 4.1 | top |  |
| 11 | Prism of Duality (278304) | 3.1 |  |  |  | 3.1 | 7.4 | 0.1 | 4.1 | 3.7 | top |  |
| 12 | Left Tusk of Umbrinoth (278990) | 2.8 |  |  |  | 2.8 | 6.8 | 0.1 | 3.8 | 3.4 | top |  |
| 13 | Adaptive Combat Assistant (272437) | 1.4 | 3.5 |  |  | 4.9 | 6.6 | 4.8 | 6.0 | 6.2 | top, guide |  |
| 14 | Smolderweb's Eye (13213) | 2.8 |  |  |  | 2.8 | 6.5 | 0.4 | 3.6 | 3.2 | top |  |
| 15 | Demon's Blood (10779) | 5.1 |  |  |  | 5.1 | 4.3 | 5.2 | 6.4 | 4.8 | top |  |
| 16 | Fingerbreaker Stamp (276743) | 4.8 |  |  |  | 4.8 | 4.3 | 5.3 | 5.7 | 3.8 | top |  |
| 17 | Hand of Justice (11815) | 0.8 | 4.5 |  |  | 5.4 | 5.4 | 5.2 | 5.3 | 5.3 | top, guide |  |
| 18 | Cleansed Vilebranch Medallion (270275) | 2.8 |  |  |  | 2.8 | 5.4 | 0.9 | 3.3 | 3.0 | top, guide |  |
| 19 | Volunteer's Lucky Seal (271906) | 4.5 |  |  |  | 4.5 | 4.8 | 4.6 | 5.2 | 4.0 | top |  |
| 20 | Talisman of Arathor (20071) | 4.5 |  |  |  | 4.5 | 4.9 | 4.5 | 5.1 | 4.1 | top, unvalued: unmodelled use |  |
| 21 | Eye of the Beast (13968) | 1.7 | 2.4 |  |  | 4.1 | 5.0 | 3.6 | 4.2 | 4.1 | top |  |
| 22 | Everlook Pathcarver (274759) | 0.7 | 3.5 |  |  | 4.2 | 4.8 | 4.6 | 4.2 | 4.1 | top |  |
| 23 | Infernal Lasso (219345) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top |  |
| 24 | Smokey's Lighter (13171) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | top |  |
| 25 | Everlook Delivery Bot (274760) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | top |  |
| 26 | Force of Will (11810) | 3.2 | 0.7 |  |  | 3.8 | 3.5 | 4.2 | 4.4 | 3.2 | top, guide |  |
| 27 | Smotts' Compass (4130) | 3.2 |  |  |  | 3.2 | 3.3 | 3.1 | 3.9 | 4.4 | top |  |
| 28 | Mark of Tyranny (13966) | 3.2 |  |  |  | 3.2 | 3.3 | 3.1 | 3.9 | 4.4 | top, guide |  |
| 29 | Stormpike Insignia Rank 3 (17901) | 3.2 |  |  |  | 3.2 | 3.3 | 3.1 | 3.9 | 4.4 | top, unvalued: unmodelled use |  |
| 30 | Stormpike Insignia Rank 4 (17902) | 3.2 |  |  |  | 3.2 | 3.3 | 3.1 | 3.9 | 4.4 | top, unvalued: unmodelled use |  |
| 31 | Stormpike Insignia Rank 5 (17903) | 3.2 |  |  |  | 3.2 | 3.3 | 3.1 | 3.9 | 4.4 | unvalued: unmodelled use |  |
| 32 | Arena Grand Master (19024) | 3.2 |  |  |  | 3.2 | 3.3 | 3.1 | 3.9 | 4.4 | top, unvalued: unmodelled use |  |
| 33 | Flamebreak Talisman (280071) | 0.1 | 4.2 |  |  | 4.3 | 4.2 | 4.2 | 4.3 | 3.6 | top |  |
| 34 | Talisman of Arathor (21117) | 3.7 |  |  |  | 3.7 | 4.1 | 3.8 | 4.2 | 3.4 | unvalued: unmodelled use |  |
| 36 | Mark of the Chosen (17774) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | guide |  |
| 39 | Ultra-Flash Shadow Reflector (18639) | 2.6 |  |  |  | 2.6 | 2.0 | 2.2 | 3.5 | 3.0 | unvalued: unmodelled use |  |
| 42 | Heart of Wyrmthalak (22321) | 0.1 | 3.4 |  |  | 3.5 | 3.4 | 3.4 | 3.4 | 2.9 | guide |  |
| 43 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | guide |  |
| 56 | Vigilance Charm (18370) | 1.5 |  |  |  | 1.5 | 1.6 | 1.2 | 1.4 | 1.4 | guide |  |
| 57 | Smoking Heart of the Mountain (11811) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.5 | 1.0 | guide |  |
| 68 | Heart of Noxxion (17744) | 0.4 |  |  |  | 0.4 | 0.8 | 0.7 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 70 | Bolt's Charged Eyeball (280032) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | guide |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | -0.0 | 0.0 | 0.0 | -0.7 | unvalued: unmodelled use |  |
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
| 119 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (63 of 915 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 3.9 | 42.4 |  |  | 46.3 | 46.4 | 46.1 | 46.0 | 46.0 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 27.5 |  |  |  | 27.5 | 27.4 | 28.6 | 30.9 | 24.6 | top, top two-hand, current | yes |
| 3 | Unyielding Maul (18531) | 20.3 |  |  |  | 20.3 | 20.2 | 21.5 | 23.5 | 17.1 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 20.2 |  |  |  | 20.2 | 21.4 | 20.8 | 22.7 | 17.8 | top, top two-hand |  |
| 5 | Drazhuul, Harvester of Empires (278678) | 13.8 |  |  |  | 13.8 | 20.4 | 9.3 | 15.9 | 13.8 | top, top two-hand |  |
| 6 | Worldspine Maul (278427) | 16.9 |  |  |  | 16.9 | 19.2 | 16.1 | 18.6 | 15.6 | top, top two-hand |  |
| 7 | Sorlandris, Branch of a Thousand Shapes (278477) | 17.3 |  |  |  | 17.3 | 18.3 | 18.3 | 17.3 | 16.0 | top, top two-hand |  |
| 8 | Impervious Giant (11921) | 12.6 |  |  |  | 12.6 | 18.3 | 9.6 | 14.7 | 12.3 | top, top two-hand, guide |  |
| 9 | Beastslayer's Trident (279910) | 12.1 |  |  |  | 12.1 | 17.7 | 9.6 | 12.5 | 12.3 | top, top two-hand |  |
| 10 | Tuskblade Halberd (280059) | 13.6 |  |  |  | 13.6 | 17.2 | 14.2 | 16.0 | 15.2 | top, top two-hand, guide |  |
| 11 | Soulrip Staff (278229) | 13.8 |  |  |  | 13.8 | 17.2 | 13.1 | 15.7 | 13.0 | top |  |
| 12 | Ice Barbed Spear (19106) | 15.8 |  |  |  | 15.8 | 16.5 | 16.8 | 16.0 | 14.6 | top, top two-hand |  |
| 13 | Strataspike (278614) | 14.6 |  |  |  | 14.6 | 16.4 | 15.6 | 14.7 | 13.7 | top, top two-hand |  |
| 14 | Headspike (10799) | 14.5 |  |  |  | 14.5 | 14.7 | 14.9 | 16.4 | 12.6 | top, top two-hand |  |
| 15 | Ironbark Staff (20069) | 13.1 |  |  |  | 13.1 | 16.2 | 12.4 | 14.9 | 12.1 | top |  |
| 16 | Fierce Mauler of the Champion (15266, suffix 990575) | 13.8 |  |  |  | 13.8 | 14.1 | 14.2 | 15.7 | 12.1 | top |  |
| 17 | Brutehammer of the Champion (15267, suffix 990575) | 13.8 |  |  |  | 13.8 | 14.1 | 14.2 | 15.7 | 12.1 | top |  |
| 18 | Abysswalker Greathammer (280206) | 13.3 | 0.8 |  |  | 14.1 | 15.2 | 13.5 | 15.2 | 13.0 | top, top two-hand |  |
| 19 | Lord Valthalak's Staff of Command (22335) | 10.4 |  |  |  | 10.4 | 15.2 | 8.1 | 12.5 | 10.3 | top |  |
| 20 | The Unstoppable Force (19323) | 12.4 |  |  |  | 12.4 | 15.1 | 11.2 | 13.5 | 11.6 | top, guide: unmodelled chance on hit |  |
| 21 | Legionite Glaive (250619) | 11.2 |  |  |  | 11.2 | 15.0 | 9.0 | 11.3 | 11.1 | top |  |
| 22 | Gallowsbough (278664) | 11.5 |  |  |  | 11.5 | 14.5 | 11.0 | 13.2 | 10.9 | top |  |
| 23 | Thorium Poleaxe (250615) | 13.4 |  |  |  | 13.4 | 13.6 | 14.4 | 12.8 | 12.3 | top, top two-hand |  |
| 25 | Painbringer of the Champion (15265, suffix 990546) | 12.1 |  |  |  | 12.1 | 12.5 | 12.5 | 13.8 | 10.6 | top |  |
| 25 | Painbringer of the Monkey (15265, suffix 632) | 11.6 |  |  |  | 11.6 | 12.0 | 12.6 | 11.8 | 10.6 | top |  |
| 26 | Bear Poking Stick (274419) | 12.6 |  |  |  | 12.6 | 12.8 | 13.6 | 12.0 | 11.6 | top |  |
| 27 | Greenhammer (279261) | 9.5 |  |  |  | 9.5 | 13.5 | 7.6 | 10.7 | 9.4 | top one-hand, guide |  |
| 29 | Backbreaker of the Champion (15264, suffix 990516) | 11.8 |  |  |  | 11.8 | 12.1 | 12.1 | 13.3 | 10.3 | top |  |
| 31 | Magus Long Staff of the Monkey (15276, suffix 632) | 11.6 |  |  |  | 11.6 | 12.0 | 12.6 | 11.8 | 10.6 | top |  |
| 32 | Solstice Staff of the Monkey (15278, suffix 632) | 11.6 |  |  |  | 11.6 | 12.0 | 12.6 | 11.8 | 10.6 | top |  |
| 37 | Secare'alas, Edge of Shattering Skies (278461) | 6.3 | 0.5 |  |  | 6.8 | 11.8 | 3.6 | 8.3 | 7.1 | top one-hand |  |
| 47 | Dream's Divide (279513) | 6.7 |  |  |  | 6.7 | 10.8 | 4.3 | 8.2 | 6.8 | top one-hand |  |
| 49 | Stormwraith's Talon (278220) | 8.2 |  |  |  | 8.2 | 10.8 | 8.3 | 9.7 | 9.1 | top one-hand |  |
| 50 | Mastersmith's Hammer (18048) | 6.3 |  |  |  | 6.3 | 10.3 | 3.9 | 7.7 | 6.4 | top one-hand |  |
| 57 | Bandalar's Grasp (278209) | 5.1 |  |  |  | 5.1 | 9.3 | 2.4 | 6.3 | 5.4 | top one-hand |  |
| 64 | Spire of the Stoneshaper (12532) | 7.4 |  |  |  | 7.4 | 8.5 | 7.6 | 8.6 | 6.9 | unvalued: unmodelled use |  |
| 65 | Flame Wrath (11809) | 7.8 | -0.1 |  |  | 7.7 | 8.4 | 7.6 | 8.6 | 7.1 | guide |  |
| 69 | Shadowblade (2163) | 4.1 | 0.2 |  |  | 4.3 | 7.9 | 2.1 | 4.9 | 4.6 | top one-hand |  |
| 71 | Deceit (228162) | 6.5 |  |  |  | 6.5 | 7.0 | 6.5 | 7.7 | 7.4 | top one-hand |  |
| 73 | Might of Hakkar (10838) | 5.4 |  |  |  | 5.4 | 7.6 | 4.2 | 6.4 | 5.3 | top one-hand |  |
| 75 | Scarlet Kris (5267) | 6.8 |  |  |  | 6.8 | 7.0 | 7.4 | 6.9 | 6.2 | top one-hand |  |
| 76 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 6.5 |  |  |  | 6.5 | 6.6 | 6.7 | 7.4 | 5.6 | top one-hand |  |
| 77 | Edge of Obsession (278670) | 6.6 |  |  |  | 6.6 | 6.6 | 7.3 | 6.3 | 6.0 | top one-hand |  |
| 79 | Timeworn Mace (18376) | 6.4 |  |  |  | 6.4 | 6.9 | 6.3 | 7.1 | 5.8 | top one-hand |  |
| 87 | Sentinel's Blade (19546) | 5.9 |  |  |  | 5.9 | 5.9 | 6.6 | 5.6 | 5.4 | top one-hand |  |
| 88 | Bagh Nakh (250618) | 5.9 |  |  |  | 5.9 | 5.9 | 6.6 | 5.6 | 5.4 | top one-hand |  |
| 92 | Hurley's Tankard (18044) | 6.0 |  |  |  | 6.0 | 6.4 | 6.3 | 6.4 | 5.5 | top one-hand |  |
| 125 | Fist of Stone (17733) | 4.1 |  |  |  | 4.1 | 4.5 | 4.2 | 4.7 | 3.7 | unvalued: unmodelled chance on hit |  |
| 154 | Enchanted Azsharite Felbane Staff (10698) | 2.8 |  |  |  | 2.8 | 3.0 | 2.3 | 2.7 | 2.6 | unvalued: unmodelled use |  |
| 164 | Hammer of the Titans (12796) | 2.2 |  |  |  | 2.2 | 2.4 | 1.8 | 2.1 | 2.1 | unvalued: unmodelled chance on hit |  |
| 177 | Fist of the Damned (10804) | 1.6 |  |  |  | 1.6 | 1.4 | 1.8 | 1.9 | 1.3 | unvalued: unmodelled chance on hit |  |
| 182 | Eskhandar's Right Claw (18203) | 0.0 | 1.0 |  | 0.6 | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | set partner |  |
| 188 | Enchanted Azsharite Felbane Dagger (10697) | 1.2 |  |  |  | 1.2 | 1.3 | 1.0 | 1.2 | 1.2 | unvalued: unmodelled use |  |
| 194 | Fist of Stone (17943) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | 1.1 | 0.9 | unvalued: unmodelled chance on hit |  |
| 226 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | 0.0 | -0.4 | unvalued: unmodelled chance on hit |  |
| 227 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 228 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 230 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 232 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 234 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 235 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 238 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 7.5 |  |  |  | 7.5 | 7.7 | 8.1 | 7.6 | 6.9 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 7.5 |  |  |  | 7.5 | 7.7 | 8.1 | 7.6 | 6.9 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 7.5 |  |  |  | 7.5 | 7.7 | 8.1 | 7.6 | 6.9 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 6.8 |  |  |  | 6.8 | 7.0 | 7.4 | 6.9 | 6.2 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 6.8 |  |  |  | 6.8 | 7.0 | 7.4 | 6.9 | 6.2 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 6.8 |  |  |  | 6.8 | 7.0 | 7.4 | 6.9 | 6.2 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 6.8 |  |  |  | 6.8 | 7.0 | 7.4 | 6.9 | 6.2 | top |  |
| 8 | Insurgent's Manifesto (271932) | 6.3 |  |  |  | 6.3 | 7.1 | 6.4 | 7.2 | 5.8 | top |  |
| 9 | Skull of Burning Shadows (13524) | 3.9 |  |  |  | 3.9 | 7.2 | 1.2 | 5.2 | 4.2 | top |  |
| 10 | Tome of Knowledge (13385) | 6.6 |  |  |  | 6.6 | 7.1 | 6.9 | 6.7 | 6.1 | top |  |
| 11 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 6.1 |  |  |  | 6.1 | 6.3 | 6.7 | 6.2 | 5.6 | top |  |
| 12 | Duskwoven Branch of the Monkey (15936, suffix 608) | 6.1 |  |  |  | 6.1 | 6.3 | 6.7 | 6.2 | 5.6 | top |  |
| 13 | Mystical Orb of the Monkey (15938, suffix 608) | 6.1 |  |  |  | 6.1 | 6.3 | 6.7 | 6.2 | 5.6 | top |  |
| 14 | Councillor's Scepter of the Monkey (15939, suffix 608) | 6.1 |  |  |  | 6.1 | 6.3 | 6.7 | 6.2 | 5.6 | top |  |
| 15 | Opulent Scepter of the Monkey (15984, suffix 608) | 6.1 |  |  |  | 6.1 | 6.3 | 6.7 | 6.2 | 5.6 | top |  |
| 16 | Arachnidian Branch of the Monkey (15985, suffix 608) | 6.1 |  |  |  | 6.1 | 6.3 | 6.7 | 6.2 | 5.6 | top |  |
| 17 | Despair's End (278405) | 5.6 |  |  |  | 5.6 | 6.4 | 5.7 | 6.4 | 5.1 | top |  |
| 18 | Scepter of Interminable Focus (22329) | 3.0 |  |  |  | 3.0 | 6.0 | 1.3 | 3.7 | 3.3 | top |  |
| 19 | Insurgent's Manifesto (271933) | 5.2 |  |  |  | 5.2 | 5.8 | 5.3 | 6.0 | 4.8 | top |  |
| 20 | Brightly Glowing Stone (18523) | 5.2 |  |  |  | 5.2 | 5.7 | 5.3 | 5.9 | 4.7 | top |  |
| 21 | Gossamer Rod of the Monkey (7557, suffix 605) | 5.4 |  |  |  | 5.4 | 5.6 | 5.9 | 5.5 | 5.0 | top |  |
| 22 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 5.4 |  |  |  | 5.4 | 5.6 | 5.9 | 5.5 | 5.0 | top |  |
| 23 | Gaea's Scepter of the Monkey (15983, suffix 605) | 5.4 |  |  |  | 5.4 | 5.6 | 5.9 | 5.5 | 5.0 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 3.7 |  |  |  | 3.7 | 4.1 | 3.8 | 4.2 | 3.4 | unvalued: unmodelled use |  |
| 65 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -4.6 |  |  |  | -4.6 | -4.4 | -5.4 | -4.0 | -4.3 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | top, current |  |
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
| 12 | Idol of the Ursine Twins (279251) | 0.0 | -0.4 |  |  | -0.4 | -0.4 | -0.4 | -0.4 | -0.4 | top, guide |  |

