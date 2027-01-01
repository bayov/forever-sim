# Shortlist: druid_bear_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6b21860b32b43c1962ab`, in 3m16s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.5% (below 8% hit), Defense 440.0 (at 440 Defense).

Final set: hit 6.4% (below 8% hit), Defense 444.0 (above 440 Defense).

Weights per point (the six largest):

- current: Hit 3.6550, Crit 2.2553, Expertise 1.8163, MeleeHaste 1.5410, Dodge 1.3958, Defense 0.4782
- below 8% hit: Hit 4.2521, Expertise 3.1368, Crit 2.1015, MeleeHaste 1.6119, Dodge 1.4268, Stamina 0.3700
- above 8% hit: Expertise -2.6219, Dodge 0.8431, Crit 0.6505, MeleeHaste -0.4911, Defense 0.4585, Stamina 0.2783
- below 440 Defense: Dodge 4.2586, Hit 4.0657, Crit 2.1565, Expertise 2.0060, MeleeHaste 1.8744, Defense 0.9820
- above 440 Defense: Dodge 2.7816, Hit 2.7815, Expertise 2.5733, Crit 2.3033, MeleeHaste 1.1700, Defense 0.4574

## head (35 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 34.4 |  |  | 4.1 | 38.4 | 38.7 | 35.3 | 50.8 | 39.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mask of the Dreadmother (278936) | 36.2 |  |  |  | 36.2 | 35.9 | 32.9 | 47.6 | 35.5 | top |  |
| 3 | Roostkeeper's Visage (278273) | 37.1 |  |  |  | 37.1 | 38.9 | 30.2 | 47.3 | 37.8 | top |  |
| 4 | Hood of Fractured Halls (278972) | 37.1 |  |  |  | 37.1 | 38.0 | 27.9 | 43.8 | 34.6 | top |  |
| 5 | Mask of Festering Madness (278237) | 34.6 |  |  |  | 34.6 | 34.6 | 27.1 | 42.6 | 31.9 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 36.7 |  |  |  | 36.7 | 37.6 | 26.7 | 42.6 | 36.6 | top |  |
| 7 | Feralheart Faceguard (226801) | 33.1 |  |  | 1.0 | 34.0 | 34.7 | 30.9 | 42.6 | 33.7 | top, guide |  |
| 8 | Outlaw's Collar (279253) | 34.1 |  |  |  | 34.1 | 34.5 | 28.9 | 42.1 | 33.5 | top, guide |  |
| 9 | Warbear Helm (252485) | 31.4 |  |  |  | 31.4 | 32.5 | 28.3 | 38.2 | 31.0 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 31.1 |  |  | 0.8 | 31.9 | 32.2 | 28.7 | 37.2 | 31.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Mask of the Unforgiven (13404) | 29.2 |  |  |  | 29.2 | 30.3 | 19.2 | 35.5 | 27.3 | top, guide |  |
| 12 | Grovekeeper Cowl (280998) | 28.4 |  |  | 3.0 | 31.4 | 33.3 | 25.9 | 35.4 | 30.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Feralheart Cap (226792) | 29.0 |  |  | 1.0 | 30.0 | 29.8 | 25.6 | 35.1 | 29.2 | top |  |
| 14 | Starsong Circlet (278457) | 29.4 |  |  |  | 29.4 | 31.8 | 20.8 | 34.5 | 27.6 | top |  |
| 15 | Bone Ring Helm (14539) | 27.2 |  |  |  | 27.2 | 28.1 | 24.9 | 34.3 | 27.0 | top, guide |  |
| 16 | Shadowcraft Cap (16707) | 26.1 |  |  | 1.3 | 27.4 | 27.5 | 24.9 | 33.8 | 26.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Shapeshifter's Helm (270117) | 24.2 |  |  |  | 24.2 | 23.0 | 22.1 | 32.8 | 23.1 | top |  |
| 18 | Tattered Leather Hood (18698) | 26.7 |  |  |  | 26.7 | 28.2 | 21.2 | 32.5 | 25.5 | top, guide |  |
| 19 | Ghostshroud (11925) | 25.7 |  |  |  | 25.7 | 25.5 | 22.9 | 31.8 | 24.5 | top |  |
| 20 | Felhide Cap (18325) | 24.4 |  |  |  | 24.4 | 23.9 | 21.7 | 31.0 | 22.5 | top |  |
| 22 | Helm of Fire (8348) | 19.0 | 6.0 |  |  | 25.0 | 24.7 | 23.4 | 29.8 | 24.2 | top |  |
| 23 | Stormrage Cover (16900) | 25.9 |  |  |  | 25.9 | 26.4 | 23.1 | 29.5 | 24.5 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Eye of Rend (12587) | 26.5 |  |  |  | 26.5 | 27.6 | 20.5 | 29.4 | 26.2 | top |  |
| 26 | Cowl of Winter's Grace (278313) | 25.8 |  |  |  | 25.8 | 26.9 | 22.3 | 29.4 | 25.7 | top |  |
| 32 | Grovekeeper Cover (280977) | 23.8 |  |  |  | 23.8 | 24.9 | 21.9 | 27.1 | 23.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Feralheart Headdress (226786) | 21.9 |  |  | 1.0 | 22.9 | 23.6 | 19.7 | 25.6 | 22.7 | set partner |  |
| 41 | Defias Enforcer's Mask (287019) | 22.0 |  |  |  | 22.0 | 24.5 | 15.8 | 25.2 | 22.9 | guide: set not in the sim |  |
| 42 | Feralheart Cowl (226773) | 21.6 |  |  | 1.0 | 22.6 | 23.2 | 19.5 | 25.1 | 22.4 | set partner |  |
| 57 | Wildheart Cowl (16720) | 17.9 |  |  | 1.3 | 19.2 | 19.6 | 17.6 | 21.0 | 18.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 11.9 |  |  | 1.0 | 12.8 | 13.5 | 11.6 | 14.8 | 12.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 11.2 |  |  | 1.0 | 12.2 | 12.8 | 11.1 | 13.9 | 12.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | The Postmaster's Band (13390) | 10.2 |  |  | 1.2 | 11.4 | 11.8 | 10.4 | 12.7 | 11.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 10.4 |  |  | 1.0 | 11.4 | 11.7 | 10.2 | 12.6 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 6.1 |  |  |  | 6.1 | 6.1 | 5.7 | 6.6 | 5.9 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 10.6 |  |  |  | 10.6 | 11.1 | 9.1 | 17.9 | 12.2 | top |  |
| 2 | Hunter's Trophy (278980) | 12.5 |  |  |  | 12.5 | 13.4 | 5.9 | 16.3 | 10.8 | top, current | yes |
| 3 | Great Bear's Mark (278323) | 11.0 |  |  |  | 11.0 | 12.6 | 5.5 | 15.3 | 11.9 | top |  |
| 4 | Horn of Ve'han (275736) | 10.3 |  |  |  | 10.3 | 11.0 | 5.2 | 14.5 | 9.2 | top, guide |  |
| 5 | Locket of Forbidden Love (279498) | 11.0 |  |  |  | 11.0 | 12.1 | 3.4 | 13.8 | 11.6 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 9.7 |  |  |  | 9.7 | 9.2 | 8.2 | 13.7 | 9.1 | top, guide |  |
| 7 | Talisman of Evasion (13177) | 6.4 |  |  |  | 6.4 | 5.3 | 5.4 | 13.6 | 7.3 | top, guide |  |
| 8 | Evil Eye Pendant (18381) | 7.4 |  |  |  | 7.4 | 5.7 | 6.6 | 13.3 | 6.6 | top, guide |  |
| 9 | Gorget of Remorse (278475) | 10.7 |  |  |  | 10.7 | 13.3 | 3.0 | 12.4 | 11.4 | top |  |
| 10 | Skywarden Pendant (278298) | 10.1 |  |  |  | 10.1 | 10.3 | 5.0 | 13.3 | 8.8 | top |  |
| 11 | Medallion of Grand Marshal Morris (13091) | 7.0 |  |  |  | 7.0 | 6.2 | 6.5 | 12.8 | 6.9 | top, guide |  |
| 12 | Onyxia Tooth Pendant (18404) | 10.3 |  |  |  | 10.3 | 10.9 | 4.6 | 12.6 | 9.3 | top |  |
| 13 | Verek's Collar (11755) | 5.9 |  |  |  | 5.9 | 6.0 | 4.9 | 11.0 | 7.4 | top |  |
| 14 | Sentinel's Medallion (19538) | 7.2 |  |  |  | 7.2 | 6.9 | 6.2 | 10.7 | 6.7 | top |  |
| 15 | Artifact Seeker's Pendant (277202) | 7.9 |  |  |  | 7.9 | 8.2 | 6.7 | 10.6 | 7.7 | top |  |
| 16 | Mark of Captivity (287024) | 6.8 |  |  |  | 6.8 | 6.9 | 6.1 | 10.5 | 6.9 | top |  |
| 17 | Eskhandar's Collar (18205) | 7.5 |  |  | 1.1 | 8.6 | 9.1 | 6.3 | 9.7 | 8.9 | top |  |
| 18 | Whisperchain Amulet (278453) | 8.0 |  |  |  | 8.0 | 8.1 | 5.1 | 9.7 | 7.2 | top |  |
| 19 | Everstaring Abomination Eye (284097) | 7.7 |  |  |  | 7.7 | 9.1 | 3.7 | 9.6 | 7.1 | top |  |
| 20 | Prismatic Pendant of the Champion (12048, suffix 990417) | 6.2 |  |  |  | 6.2 | 6.6 | 5.5 | 9.0 | 6.4 | top |  |
| 20 | Prismatic Pendant of the Defender (12048, suffix 990423) | 5.7 |  |  |  | 5.7 | 5.9 | 5.2 | 9.1 | 5.8 | top |  |
| 21 | Riptide Pendant (278933) | 7.9 |  |  |  | 7.9 | 8.3 | 5.4 | 8.6 | 8.1 | top |  |
| 22 | Vermilion Necklace of the Champion (12027, suffix 990421) | 5.8 |  |  |  | 5.8 | 6.0 | 5.1 | 8.4 | 5.9 | top |  |
| 23 | Granite Necklace of the Champion (12036, suffix 990421) | 5.8 |  |  |  | 5.8 | 6.0 | 5.1 | 8.4 | 5.9 | top |  |
| 24 | Jungle Necklace of the Champion (12046, suffix 990421) | 5.8 |  |  |  | 5.8 | 6.0 | 5.1 | 8.4 | 5.9 | top |  |
| 26 | Beads of Ogre Might (22150) | 7.4 |  |  |  | 7.4 | 8.4 | 3.3 | 8.5 | 6.7 | top, guide |  |
| 28 | Star of Mystaria (12103) | 7.0 |  |  |  | 7.0 | 8.2 | 2.1 | 8.3 | 5.9 | top |  |
| 36 | Abyssal War Beads (20695) | 6.0 |  |  |  | 6.0 | 6.9 | 5.2 | 7.6 | 6.3 | top |  |
| 37 | Stormpike Soldier's Pendant (19097) | 5.9 |  |  |  | 5.9 | 6.7 | 5.1 | 7.5 | 6.1 | top |  |
| 41 | Nacreous Shell Necklace (22403) | 6.0 |  |  |  | 6.0 | 6.9 | 2.0 | 7.1 | 5.1 | top |  |
| 68 | Lei of Lilies (1315) | 3.1 |  |  |  | 3.1 | 3.7 | 2.8 | 4.3 | 3.3 | unvalued: unmodelled use |  |

## shoulder (36 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 32.3 |  |  | 4.1 | 36.4 | 36.3 | 33.6 | 45.9 | 35.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 31.6 |  |  |  | 31.6 | 31.1 | 29.0 | 42.6 | 31.0 | top |  |
| 3 | Doomwarden Spaulders (278987) | 32.0 |  |  |  | 32.0 | 33.9 | 24.3 | 40.5 | 32.8 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 27.9 |  |  | 4.1 | 32.0 | 32.0 | 29.6 | 40.0 | 31.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Highlander's Leather Shoulders (20059) | 29.1 |  |  | 1.6 | 30.6 | 30.7 | 27.9 | 37.1 | 29.8 | top |  |
| 6 | Feralheart Pauldrons (226798) | 26.3 |  |  | 1.0 | 27.2 | 27.3 | 25.0 | 34.3 | 26.8 | top, guide |  |
| 7 | Spaulders of Lost Paths (278421) | 28.2 |  |  |  | 28.2 | 28.7 | 22.5 | 34.3 | 26.4 | top |  |
| 8 | Theramore Pauldrons (271955) | 27.5 |  |  |  | 27.5 | 26.6 | 23.6 | 34.2 | 26.3 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 27.6 |  |  | 0.7 | 28.3 | 28.6 | 25.6 | 33.6 | 27.6 | top |  |
| 10 | Twin Fang Mantle (278660) | 28.4 |  |  |  | 28.4 | 28.8 | 23.9 | 33.4 | 27.2 | top |  |
| 11 | Grovekeeper Mantle (280993) | 27.5 |  |  | 0.8 | 28.3 | 28.9 | 25.6 | 32.9 | 27.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Shadowcraft Spaulders (16708) | 21.7 |  |  | 1.3 | 23.0 | 22.4 | 20.4 | 28.6 | 21.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Grovekeeper Mantle (273890) | 23.8 |  |  | 0.8 | 24.6 | 25.2 | 22.3 | 28.5 | 24.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Golden Mantle of the Dawn (19058) | 23.5 |  |  |  | 23.5 | 24.1 | 21.3 | 28.4 | 23.2 | top |  |
| 15 | Wyrmtongue Shoulders (13358) | 22.0 |  |  |  | 22.0 | 21.3 | 20.0 | 27.8 | 20.9 | top |  |
| 16 | Grovekeeper Shoulderpads (280999) | 20.4 |  |  | 3.0 | 23.4 | 24.4 | 21.4 | 26.8 | 23.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Feralheart Epaulets (226790) | 22.0 |  |  | 1.0 | 22.9 | 22.9 | 20.2 | 26.5 | 22.3 | top |  |
| 18 | Death's Clutch (14503) | 22.2 |  |  |  | 22.2 | 22.6 | 18.2 | 25.9 | 21.1 | top |  |
| 19 | Spaulders of the Unseen (13116) | 20.6 |  |  |  | 20.6 | 19.7 | 18.7 | 25.8 | 19.4 | top |  |
| 20 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 20.4 |  |  |  | 20.4 | 20.5 | 18.6 | 25.4 | 19.8 | top, guide |  |
| 21 | Truestrike Shoulders (12927) | 22.6 |  |  |  | 22.6 | 24.1 | 15.9 | 25.2 | 21.2 | top, guide |  |
| 22 | Stormshroud Shoulders (15058) | 19.5 |  |  | 0.2 | 19.7 | 20.3 | 16.5 | 24.8 | 21.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 23 | Sunken Spaulders (278442) | 22.1 |  |  |  | 22.1 | 22.7 | 18.9 | 24.6 | 21.8 | top |  |
| 26 | Mantle of Malignant Ascension (279482) | 21.7 |  |  |  | 21.7 | 22.2 | 18.7 | 24.0 | 21.5 | top |  |
| 29 | Auroral Epaulets (278607) | 22.1 |  |  |  | 22.1 | 23.3 | 13.7 | 23.9 | 19.8 | top |  |
| 30 | Grovekeeper Shoulderpads (273886) | 17.9 |  |  | 3.0 | 20.8 | 21.7 | 19.1 | 23.9 | 20.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 32 | Feralheart Spaulders (226778) | 20.4 |  |  | 1.0 | 21.3 | 22.5 | 16.5 | 23.9 | 20.2 | top |  |
| 34 | Grovekeeper Pauldrons (280976) | 20.7 |  |  |  | 20.7 | 21.6 | 19.2 | 23.4 | 20.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Grovekeeper Pauldrons (273894) | 18.2 |  |  |  | 18.2 | 18.9 | 16.8 | 20.6 | 18.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Feralheart Mantle (226785) | 17.0 |  |  | 1.0 | 18.0 | 18.6 | 16.7 | 20.3 | 17.8 | set partner |  |
| 48 | Defias Enforcer's Shoulderpads (276741) | 18.1 |  |  |  | 18.1 | 18.8 | 15.9 | 20.2 | 18.2 | unvalued: set not in the sim |  |
| 58 | Wildheart Spaulders (16718) | 15.3 |  |  | 1.3 | 16.6 | 17.0 | 15.4 | 18.4 | 16.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Mantle (16701) | 10.8 |  |  | 1.0 | 11.7 | 12.4 | 10.7 | 13.6 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 8.3 |  |  | 1.0 | 9.3 | 9.5 | 8.5 | 10.2 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 7.7 |  |  | 1.0 | 8.7 | 8.8 | 7.9 | 9.3 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 5.6 |  |  |  | 5.6 | 5.6 | 5.3 | 6.0 | 5.5 | unvalued: set not in the sim |  |

## back (26 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 18.2 |  |  |  | 18.2 | 19.5 | 13.3 | 23.3 | 17.5 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 17.5 |  |  |  | 17.5 | 17.9 | 11.5 | 22.4 | 15.7 | top, guide |  |
| 3 | Cloak of the Verdant Conclave (278446) | 16.1 |  |  |  | 16.1 | 17.9 | 7.9 | 21.3 | 17.2 | top |  |
| 4 | Shifting Cloak (18511) | 13.1 |  |  |  | 13.1 | 12.6 | 11.3 | 19.9 | 13.8 | top |  |
| 5 | Cloak of the Unerring (278412) | 16.8 |  |  |  | 16.8 | 17.7 | 11.8 | 19.9 | 15.8 | top |  |
| 6 | Redoubt Cloak (18495) | 12.4 |  |  |  | 12.4 | 12.4 | 11.5 | 18.0 | 12.4 | top, guide |  |
| 7 | Eskhandar's Pelt (18204) | 14.9 |  |  | 1.1 | 16.0 | 17.1 | 10.1 | 17.8 | 15.3 | top |  |
| 8 | Stalwart Cloak (272415) | 14.4 |  |  |  | 14.4 | 15.9 | 9.9 | 17.3 | 13.6 | top, guide |  |
| 9 | Shroud of Bygone Thrones (278514) | 13.3 |  |  |  | 13.3 | 13.3 | 11.7 | 16.5 | 12.8 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 13.0 |  |  |  | 13.0 | 13.4 | 11.6 | 16.5 | 12.8 | top, guide |  |
| 11 | Phantom Commander Cloak (278259) | 11.8 |  |  |  | 11.8 | 10.6 | 10.5 | 15.8 | 10.7 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 11.4 |  |  |  | 11.4 | 11.1 | 10.2 | 15.4 | 10.8 | top |  |
| 13 | Bloodmoon Cloak (12967) | 11.1 |  |  |  | 11.1 | 11.8 | 10.3 | 15.1 | 11.2 | top |  |
| 14 | Drape of the Black Thorn (278215) | 13.3 |  |  |  | 13.3 | 13.9 | 10.6 | 15.0 | 13.5 | top |  |
| 15 | Predator's Shroud (287044) | 11.7 |  |  |  | 11.7 | 12.0 | 10.4 | 14.9 | 11.4 | top |  |
| 16 | Cloak of Warding (18413) | 10.8 |  |  |  | 10.8 | 10.3 | 10.0 | 14.8 | 10.5 | top, guide |  |
| 17 | The Emperor's New Cape (11930) | 11.3 |  |  |  | 11.3 | 11.8 | 10.2 | 14.7 | 11.1 | top |  |
| 18 | Fel Cape (279269) | 12.1 |  |  |  | 12.1 | 12.8 | 9.7 | 14.2 | 12.3 | top |  |
| 19 | Astral Veil (278539) | 12.3 |  |  |  | 12.3 | 13.5 | 7.6 | 14.2 | 11.3 | top |  |
| 20 | Pale Moon Cloak (18734) | 12.0 |  |  |  | 12.0 | 12.5 | 9.3 | 14.1 | 10.9 | top |  |
| 21 | Cloak of the Honor Guard (20073) | 11.8 |  |  |  | 11.8 | 12.2 | 10.6 | 14.0 | 11.7 | top |  |
| 22 | Howler's Furs (272414) | 12.4 |  |  |  | 12.4 | 13.5 | 8.0 | 13.9 | 11.6 | top, guide |  |
| 23 | Chromatic Cloak (18509) | 12.0 |  |  |  | 12.0 | 11.9 | 8.8 | 13.8 | 10.9 | top |  |
| 24 | Cloak of the Tidemistress (276737) | 10.9 |  |  |  | 10.9 | 12.0 | 8.4 | 13.3 | 10.6 | top |  |
| 26 | Phantasmal Cloak (18689) | 11.2 |  |  |  | 11.2 | 11.8 | 10.0 | 13.0 | 11.2 | top |  |
| 32 | Drape of the Black March (278917) | 11.3 |  |  |  | 11.3 | 11.5 | 8.2 | 12.4 | 11.3 | top |  |

## chest (33 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 40.3 |  |  | 4.1 | 44.3 | 44.4 | 40.9 | 54.9 | 43.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dreambound Husk (278429) | 41.4 |  |  |  | 41.4 | 40.5 | 37.7 | 53.0 | 40.5 | top |  |
| 3 | Tunic of the Restless (278449) | 41.2 |  |  |  | 41.2 | 41.0 | 32.7 | 50.9 | 37.6 | top |  |
| 4 | Feralheart Armor (226804) | 38.1 |  |  | 1.0 | 39.1 | 39.5 | 35.6 | 48.8 | 38.5 | top, guide |  |
| 5 | Scarletfang Vest (278935) | 39.2 |  |  |  | 39.2 | 39.8 | 24.6 | 47.9 | 36.3 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 38.5 |  |  |  | 38.5 | 38.7 | 31.5 | 47.0 | 36.4 | top |  |
| 7 | Grovekeeper Leathers (280994) | 37.5 |  |  | 0.8 | 38.3 | 38.3 | 34.6 | 45.4 | 37.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Vest of the Lightless Sky (278509) | 38.9 |  |  |  | 38.9 | 39.2 | 29.9 | 44.9 | 37.2 | top |  |
| 9 | Dawn Armor (252483) | 33.8 |  |  |  | 33.8 | 32.3 | 26.2 | 41.5 | 31.1 | top |  |
| 10 | Grovekeeper Vest (281000) | 33.1 |  |  | 3.0 | 36.1 | 38.1 | 29.3 | 40.4 | 34.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Songbird Blouse (13378) | 30.9 |  |  |  | 30.9 | 30.8 | 28.2 | 39.5 | 30.4 | top, guide |  |
| 12 | Shadowcraft Tunic (16721) | 30.9 |  |  | 1.3 | 32.2 | 32.0 | 26.9 | 39.5 | 30.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Feralheart Tunic (226795) | 31.9 |  |  | 1.0 | 32.9 | 32.8 | 28.5 | 38.1 | 32.1 | top |  |
| 14 | Hyena Hide Jerkin (18478) | 26.3 |  |  |  | 26.3 | 25.4 | 24.3 | 34.9 | 25.4 | top |  |
| 15 | Demonhide Harness (278608) | 30.3 |  |  |  | 30.3 | 31.4 | 26.6 | 34.4 | 30.2 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 27.8 |  |  |  | 27.8 | 27.0 | 25.4 | 34.2 | 26.4 | top |  |
| 17 | Timbermaw Tunic (252484) | 29.9 |  |  |  | 29.9 | 28.8 | 25.6 | 33.6 | 28.9 | top, guide |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 27.1 |  |  |  | 27.1 | 27.6 | 25.0 | 33.6 | 27.0 | top |  |
| 19 | Supreme Breastplate of the Champion (15442, suffix 990595) | 27.1 |  |  |  | 27.1 | 27.6 | 25.0 | 33.6 | 27.0 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 26.7 |  |  |  | 26.7 | 26.8 | 24.5 | 33.2 | 25.9 | top |  |
| 21 | Grovekeeper Chestguard (280974) | 28.7 |  |  |  | 28.7 | 29.9 | 26.5 | 32.5 | 28.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 24 | Defias Enforcer's Chest (287020) | 26.4 |  |  |  | 26.4 | 25.9 | 23.9 | 32.2 | 25.4 | unvalued: set not in the sim |  |
| 27 | Feralheart Embrace (226783) | 26.5 |  |  | 1.0 | 27.4 | 28.3 | 25.4 | 31.4 | 27.1 | top |  |
| 33 | Cadaverous Armor (14637) | 24.3 |  |  | 2.1 | 26.4 | 27.0 | 24.1 | 29.9 | 27.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 36 | Tombstone Breastplate (13944) | 26.8 |  |  |  | 26.8 | 27.2 | 21.9 | 29.1 | 26.8 | top |  |
| 42 | Feralheart Vest (226776) | 22.9 |  |  | 1.0 | 23.9 | 25.0 | 21.7 | 27.9 | 23.5 | set partner |  |
| 50 | Stormshroud Armor (15056) | 21.6 |  |  | 0.2 | 21.8 | 21.5 | 17.2 | 25.7 | 23.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Wildheart Vest (16706) | 21.3 |  |  | 1.3 | 22.6 | 23.2 | 21.0 | 25.2 | 22.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Robe (16700) | 14.9 |  |  | 1.0 | 15.9 | 17.0 | 14.2 | 19.0 | 15.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | The Postmaster's Tunic (13388) | 12.7 |  |  | 1.2 | 13.9 | 14.5 | 12.7 | 15.8 | 13.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Robe (16690) | 13.0 |  |  | 1.0 | 13.9 | 14.5 | 12.7 | 15.8 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 11.8 |  |  | 1.0 | 12.8 | 13.1 | 11.6 | 14.1 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Twilight Cultist Robe (20407) | 7.4 |  |  |  | 7.4 | 7.4 | 7.0 | 8.0 | 7.3 | unvalued: set not in the sim |  |

## wrist (29 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 22.8 |  |  |  | 22.8 | 23.2 | 15.8 | 28.3 | 20.6 | top, current | yes |
| 2 | Destructive Bindings (278948) | 22.9 |  |  |  | 22.9 | 23.7 | 15.1 | 27.3 | 21.1 | top |  |
| 3 | Astral Bindings (278300) | 19.9 |  |  |  | 19.9 | 21.4 | 14.4 | 25.6 | 20.6 | top |  |
| 4 | Stillwind's Bindings (278502) | 20.5 |  |  |  | 20.5 | 20.9 | 15.4 | 25.3 | 18.9 | top |  |
| 5 | Feralheart Wristguards (226796) | 16.6 |  |  | 1.0 | 17.5 | 17.8 | 16.1 | 22.2 | 17.4 | top, guide |  |
| 6 | Forest Stalker's Bracers (19587) | 17.5 |  |  |  | 17.5 | 16.9 | 15.6 | 21.9 | 16.7 | top |  |
| 7 | Bands of the Abyss (278435) | 16.8 |  |  |  | 16.8 | 16.3 | 15.1 | 21.0 | 16.0 | top |  |
| 8 | Magistrate's Cuffs (18726) | 15.1 |  |  |  | 15.1 | 15.1 | 14.0 | 20.9 | 15.0 | top |  |
| 9 | Blackmist Armguards (12966) | 17.0 |  |  |  | 17.0 | 18.0 | 11.9 | 19.7 | 15.5 | top, guide |  |
| 10 | Forest Stalker's Bracers (19589) | 15.3 |  |  |  | 15.3 | 14.8 | 13.7 | 19.2 | 14.5 | top |  |
| 11 | Malefic Bracers (18700) | 14.5 |  |  |  | 14.5 | 14.9 | 13.3 | 18.9 | 14.3 | top, guide |  |
| 12 | Yeti Hide Bracers (19113) | 15.0 |  |  |  | 15.0 | 15.3 | 13.5 | 18.3 | 14.7 | top |  |
| 13 | Shadowcraft Bracers (16710) | 13.0 |  |  | 1.3 | 14.4 | 13.9 | 13.1 | 18.1 | 13.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Feralheart Bands (226788) | 14.2 |  |  | 1.0 | 15.1 | 15.2 | 13.6 | 17.8 | 14.7 | top |  |
| 15 | Bracers of the Eclipse (18375) | 14.4 |  |  |  | 14.4 | 14.4 | 13.0 | 17.4 | 14.0 | top |  |
| 16 | Wristguards of Renown (22204) | 14.3 |  |  |  | 14.3 | 14.3 | 12.8 | 17.4 | 13.9 | top |  |
| 17 | Dreamsap Wristguards (278542) | 14.6 |  |  |  | 14.6 | 15.6 | 10.2 | 16.4 | 13.6 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 610) | 13.0 |  |  |  | 13.0 | 12.8 | 11.4 | 16.4 | 12.0 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 12.6 |  |  |  | 12.6 | 12.7 | 11.5 | 15.9 | 12.2 | top |  |
| 20 | Deepfury Bracers (13120) | 12.5 |  |  |  | 12.5 | 11.9 | 11.3 | 15.8 | 11.8 | top |  |
| 21 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 12.3 |  |  |  | 12.3 | 12.6 | 11.3 | 15.5 | 12.3 | top |  |
| 28 | Tattered Explorer's Cuffs (287039) | 12.4 |  |  |  | 12.4 | 13.1 | 11.3 | 14.3 | 12.5 | top |  |
| 37 | Black Court Bindings (279047) | 11.6 |  |  |  | 11.6 | 12.8 | 7.4 | 13.5 | 10.8 | top |  |
| 43 | Feralheart Wraps (226775) | 10.3 |  |  | 1.0 | 11.2 | 11.6 | 10.4 | 12.6 | 11.1 | set partner |  |
| 44 | Feralheart Bindings (226782) | 10.2 |  |  | 1.0 | 11.2 | 11.6 | 10.4 | 12.6 | 11.1 | set partner |  |
| 63 | Wildheart Bracers (16714) | 7.8 |  |  | 1.3 | 9.1 | 9.0 | 8.4 | 9.4 | 8.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Bracers (16703) | 6.7 |  |  | 1.0 | 7.6 | 8.1 | 7.0 | 8.9 | 7.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Bracers (16697) | 5.7 |  |  | 1.0 | 6.6 | 7.0 | 6.1 | 7.6 | 6.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Bindings (16683) | 5.3 |  |  | 1.0 | 6.2 | 6.6 | 5.5 | 7.3 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 28.4 |  |  | 4.1 | 32.5 | 34.1 | 25.4 | 40.2 | 33.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Gloves of Bitter Service (278464) | 30.6 |  |  |  | 30.6 | 32.1 | 21.1 | 38.7 | 30.1 | top |  |
| 3 | Mooncrusher Handguards (278924) | 29.6 |  |  |  | 29.6 | 31.4 | 22.4 | 37.5 | 30.4 | top |  |
| 4 | Talons of the Iron Raven (279503) | 29.7 |  |  |  | 29.7 | 31.7 | 18.5 | 37.4 | 30.7 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 24.3 |  |  | 4.1 | 28.3 | 29.7 | 22.5 | 34.6 | 28.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Feralheart Grips (226802) | 23.3 |  |  | 1.0 | 24.3 | 24.0 | 21.9 | 34.2 | 25.3 | top, guide |  |
| 7 | Godhunter Grips (278390) | 26.9 |  |  |  | 26.9 | 27.0 | 22.5 | 32.5 | 25.6 | top |  |
| 8 | Gloves of Stolen Divinity (280209) | 26.7 |  |  |  | 26.7 | 26.1 | 22.7 | 32.3 | 25.8 | top |  |
| 9 | Theramore Gloves (271948) | 25.4 |  |  |  | 25.4 | 24.8 | 22.8 | 32.2 | 24.3 | top |  |
| 10 | Grovekeeper Mitts (280997) | 24.9 |  |  | 0.8 | 25.7 | 25.7 | 23.1 | 30.6 | 24.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 21.0 |  |  |  | 21.0 | 20.2 | 19.0 | 28.9 | 21.0 | top |  |
| 12 | Songwood Grasps (278941) | 25.0 |  |  |  | 25.0 | 26.9 | 15.0 | 28.4 | 22.8 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 21.3 |  |  |  | 21.3 | 20.5 | 18.9 | 28.1 | 19.7 | top |  |
| 14 | Theramore Gloves (271949) | 21.8 |  |  |  | 21.8 | 21.2 | 19.5 | 27.5 | 20.8 | top |  |
| 15 | Grovekeeper Mitts (273889) | 21.8 |  |  | 0.8 | 22.6 | 22.7 | 20.4 | 27.0 | 21.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 21.2 |  |  |  | 21.2 | 21.3 | 19.3 | 26.6 | 20.6 | top, guide |  |
| 17 | Vaelorian's Clutches (278264) | 21.8 |  |  |  | 21.8 | 21.6 | 19.7 | 26.6 | 21.0 | top |  |
| 18 | Grovekeeper Grips (281003) | 18.6 |  |  | 3.0 | 21.6 | 22.4 | 20.1 | 24.1 | 21.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Timbermaw Brawlers (19049) | 20.0 |  |  |  | 20.0 | 19.7 | 17.8 | 23.7 | 19.3 | top |  |
| 20 | Shadowcraft Gloves (16712) | 18.3 |  |  | 1.3 | 19.6 | 19.4 | 17.9 | 23.7 | 19.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Rothide Handguards (278430) | 20.1 |  |  |  | 20.1 | 20.6 | 17.8 | 23.4 | 19.0 | top |  |
| 22 | Grovekeeper Handguards (280965) | 20.8 |  |  |  | 20.8 | 21.6 | 17.7 | 23.3 | 20.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 24 | Feralheart Fists (226793) | 18.6 |  |  | 1.0 | 19.6 | 19.5 | 17.7 | 23.2 | 19.0 | set partner |  |
| 26 | Devilsaur Gauntlets (15063) | 16.8 |  |  | 3.7 | 20.5 | 20.9 | 17.7 | 22.0 | 20.5 | top |  |
| 31 | Grovekeeper Grips (273885) | 16.3 |  |  | 3.0 | 19.3 | 20.1 | 18.0 | 21.6 | 19.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Handguards (273893) | 18.6 |  |  |  | 18.6 | 19.2 | 15.7 | 20.8 | 18.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 37 | Cadaverous Gloves (14640) | 16.7 |  |  | 2.1 | 18.8 | 19.3 | 17.3 | 20.5 | 18.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 52 | Stormshroud Gloves (21278) | 16.4 |  |  | 0.2 | 16.6 | 17.0 | 10.8 | 17.7 | 15.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Feralheart Hands (226777) | 14.0 |  |  | 1.0 | 15.0 | 15.6 | 13.9 | 16.9 | 14.8 | set partner |  |
| 63 | Feralheart Gauntlets (226784) | 13.7 |  |  | 1.0 | 14.7 | 15.2 | 13.6 | 16.5 | 14.5 | set partner |  |
| 67 | Dreadmist Wraps (16705) | 12.9 |  |  | 1.0 | 13.8 | 15.1 | 9.4 | 16.0 | 13.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Wildheart Gloves (16717) | 10.2 |  |  | 1.3 | 11.5 | 11.5 | 10.9 | 12.2 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Gloves (16684) | 7.7 |  |  | 1.0 | 8.7 | 9.0 | 7.9 | 9.8 | 8.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Gloves (16692) | 7.6 |  |  | 1.0 | 8.6 | 9.0 | 7.9 | 9.8 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 30.5 |  |  |  | 30.5 | 28.5 | 27.8 | 43.2 | 29.1 | top, current |  |
| 2 | Lover's Guile (278965) | 28.2 |  |  |  | 28.2 | 28.6 | 21.5 | 34.5 | 26.3 | top |  |
| 3 | Feralheart Waistguard (226797) | 22.8 |  |  | 1.0 | 23.8 | 23.5 | 21.8 | 31.4 | 23.4 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 23.2 |  |  |  | 23.2 | 22.3 | 16.3 | 28.0 | 21.0 | top |  |
| 5 | Veilpiercer Girdle (280070) | 19.9 |  |  |  | 19.9 | 19.1 | 18.4 | 27.9 | 19.3 | top |  |
| 6 | Shifter's Belt (272396) | 21.9 |  |  |  | 21.9 | 21.3 | 19.6 | 27.6 | 20.9 | top, guide |  |
| 7 | Dinosaur Hide Belt (287040) | 20.6 |  |  |  | 20.6 | 21.1 | 18.8 | 26.0 | 20.2 | top, guide |  |
| 8 | Nagmara's Whipping Belt (11866) | 18.4 |  |  |  | 18.4 | 18.2 | 17.0 | 25.1 | 18.3 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 17.5 |  |  |  | 17.5 | 17.1 | 14.6 | 24.8 | 18.8 | top |  |
| 10 | Feralheart Girdle (226789) | 20.1 |  |  | 1.0 | 21.1 | 21.5 | 16.8 | 24.7 | 19.9 | top, guide |  |
| 11 | Frostbite Girdle (14502) | 18.6 |  |  |  | 18.6 | 18.6 | 16.9 | 23.4 | 18.0 | top |  |
| 12 | Belt of the Trickster (22325) | 18.1 |  |  |  | 18.1 | 17.4 | 16.3 | 23.3 | 17.1 | top |  |
| 13 | Wildkeeper's Cord (278204) | 20.4 |  |  |  | 20.4 | 22.0 | 13.9 | 23.2 | 18.9 | top |  |
| 14 | Winterhide Cinch (278616) | 21.1 |  |  |  | 21.1 | 22.8 | 13.8 | 23.2 | 21.7 | top |  |
| 15 | Serpentine Sash (13118) | 18.3 |  |  |  | 18.3 | 18.4 | 16.5 | 22.7 | 17.8 | top |  |
| 16 | Shadowcraft Belt (16713) | 17.2 |  |  | 1.3 | 18.5 | 18.3 | 16.8 | 22.4 | 17.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Might of the Timbermaw (19044) | 18.6 |  |  |  | 18.6 | 18.4 | 16.6 | 22.2 | 18.0 | top |  |
| 18 | Girdle of Beastial Fury (11686) | 17.7 |  |  |  | 17.7 | 17.6 | 16.1 | 22.2 | 17.6 | top |  |
| 19 | Stormpike Leather Girdle (19093) | 18.1 |  |  |  | 18.1 | 18.5 | 16.4 | 22.0 | 17.8 | top |  |
| 20 | Hivethrasher's Girdle (275614) | 17.6 |  |  |  | 17.6 | 18.4 | 16.1 | 21.8 | 17.5 | top, guide |  |
| 21 | Cadaverous Belt (14636) | 16.4 |  |  | 2.1 | 18.5 | 19.2 | 16.8 | 21.7 | 19.2 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Cloudrunner Girdle (13252) | 17.7 |  |  |  | 17.7 | 17.0 | 16.0 | 21.3 | 16.9 | top, guide |  |
| 23 | Highlander's Leather Girdle (20045) | 17.7 |  |  | 1.6 | 19.3 | 19.5 | 16.3 | 20.9 | 19.2 | top |  |
| 27 | Elderwild Waistcord (279252) | 17.3 |  |  |  | 17.3 | 18.5 | 16.0 | 20.5 | 17.4 | top |  |
| 37 | Feralheart Sash (226772) | 15.4 |  |  | 1.0 | 16.4 | 16.7 | 13.7 | 18.0 | 16.2 | set partner |  |
| 38 | Highlander's Lizardhide Girdle (20046) | 15.7 |  |  | 0.7 | 16.3 | 16.5 | 13.6 | 18.0 | 16.1 | set partner |  |
| 48 | Feralheart Cord (226780) | 13.8 |  |  | 1.0 | 14.7 | 15.3 | 13.6 | 16.7 | 14.6 | set partner |  |
| 57 | Wildheart Belt (16716) | 12.0 |  |  | 1.3 | 13.3 | 13.7 | 12.3 | 14.8 | 13.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Belt (16702) | 7.7 |  |  | 1.0 | 8.7 | 9.2 | 7.8 | 10.1 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Magister's Belt (16685) | 6.5 |  |  | 1.0 | 7.5 | 7.7 | 6.7 | 8.4 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Belt (16696) | 6.0 |  |  | 1.0 | 6.9 | 7.0 | 6.3 | 7.5 | 6.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 38.7 |  |  | 4.1 | 42.7 | 42.3 | 39.2 | 53.5 | 41.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 38.3 |  |  |  | 38.3 | 39.2 | 30.6 | 49.8 | 38.3 | top, current | yes |
| 3 | Nightsaber Leggings (279488) | 38.0 |  |  |  | 38.0 | 38.7 | 31.3 | 47.6 | 36.0 | top |  |
| 4 | Dusksong Dungarees (278294) | 38.2 |  |  |  | 38.2 | 38.6 | 27.8 | 46.9 | 36.4 | top |  |
| 5 | Grovekeeper Leggings (273896) | 33.1 |  |  | 4.1 | 37.2 | 36.8 | 34.2 | 46.4 | 36.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Leggings of Forgotten Duty (278248) | 35.3 |  |  |  | 35.3 | 35.7 | 30.3 | 46.1 | 35.5 | top |  |
| 7 | Feralheart Legguards (226799) | 34.2 |  |  | 1.0 | 35.2 | 35.4 | 32.2 | 45.6 | 34.8 | top, guide |  |
| 8 | Sentinel's Leather Pants (22749) | 36.3 |  |  |  | 36.3 | 36.2 | 31.6 | 45.5 | 35.2 | top |  |
| 9 | Leggings of the White Summit (278319) | 36.2 |  |  |  | 36.2 | 38.5 | 27.4 | 40.9 | 35.3 | top |  |
| 10 | Grovekeeper Kilt (280995) | 33.5 |  |  | 0.8 | 34.3 | 34.6 | 30.9 | 40.1 | 33.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Warstrife Leggings (11821) | 28.6 |  |  |  | 28.6 | 28.7 | 25.8 | 39.6 | 29.6 | top, guide |  |
| 12 | Sentinel's Lizardhide Pants (22750) | 32.0 |  |  |  | 32.0 | 32.6 | 28.7 | 37.4 | 31.3 | top |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 27.0 |  |  |  | 27.0 | 26.3 | 24.9 | 36.7 | 26.2 | top |  |
| 14 | Plaguehound Leggings (18736) | 29.1 |  |  |  | 29.1 | 28.6 | 23.3 | 36.5 | 26.8 | top |  |
| 15 | Grovekeeper Kilt (273888) | 29.3 |  |  | 0.8 | 30.1 | 30.5 | 27.2 | 35.3 | 29.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Cured Staghide Leggings (276339) | 24.5 |  |  |  | 24.5 | 23.5 | 22.7 | 33.8 | 23.7 | top |  |
| 17 | Shadowcraft Pants (16709) | 25.5 |  |  | 1.3 | 26.8 | 26.3 | 24.5 | 33.6 | 25.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Grovekeeper Trousers (281001) | 26.1 |  |  | 3.0 | 29.1 | 30.3 | 27.0 | 32.7 | 28.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Unbridled Leggings (18298) | 25.0 |  |  |  | 25.0 | 25.0 | 23.2 | 32.5 | 24.9 | top |  |
| 20 | Blademaster Leggings (12963) | 25.1 |  |  |  | 25.1 | 25.6 | 17.7 | 32.2 | 26.8 | top |  |
| 22 | Warbear Woolies (15065) | 26.4 |  |  |  | 26.4 | 26.1 | 23.6 | 31.2 | 25.6 | top, guide |  |
| 23 | Feralheart Trousers (226791) | 25.9 |  |  | 1.0 | 26.9 | 27.3 | 24.4 | 31.2 | 26.3 | top |  |
| 25 | Cadaverous Leggings (14638) | 24.2 |  |  | 2.1 | 26.2 | 27.3 | 23.9 | 30.5 | 27.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 28 | Cabochon-Stitched Leggings (278663) | 26.3 |  |  |  | 26.3 | 27.6 | 22.9 | 30.4 | 26.2 | top |  |
| 31 | Grovekeeper Legguards (280971) | 26.1 |  |  |  | 26.1 | 27.3 | 24.1 | 29.7 | 25.8 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 34 | Devilsaur Leggings (15062) | 23.3 |  |  | 3.7 | 26.9 | 27.5 | 23.6 | 29.0 | 26.9 | top |  |
| 36 | Grovekeeper Trousers (273884) | 22.6 |  |  | 3.0 | 25.6 | 26.6 | 23.8 | 28.7 | 25.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Defias Enforcer's Legguards (276746) | 22.3 |  |  |  | 22.3 | 21.9 | 17.2 | 27.0 | 20.3 | unvalued: set not in the sim |  |
| 44 | Grovekeeper Legguards (273892) | 22.6 |  |  |  | 22.6 | 23.6 | 20.8 | 25.7 | 22.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 49 | Wildheart Kilt (16719) | 20.8 |  |  | 1.3 | 22.1 | 22.8 | 20.2 | 24.5 | 21.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Feralheart Pants (226787) | 20.3 |  |  | 1.0 | 21.3 | 22.1 | 19.7 | 24.0 | 21.0 | set partner |  |
| 63 | Feralheart Kilt (226779) | 19.7 |  |  | 1.0 | 20.7 | 21.3 | 19.2 | 23.2 | 20.4 | set partner |  |
| 64 | Stormshroud Pants (15057) | 19.2 |  |  | 0.2 | 19.4 | 19.1 | 14.9 | 23.1 | 20.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Magister's Leggings (16687) | 14.6 |  |  | 1.0 | 15.5 | 16.7 | 11.3 | 17.7 | 14.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 12.2 |  |  | 1.0 | 13.2 | 14.0 | 12.1 | 15.3 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | The Postmaster's Trousers (13389) | 11.3 |  |  | 1.2 | 12.5 | 13.1 | 11.5 | 14.2 | 12.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Skirt (16694) | 11.3 |  |  | 1.0 | 12.3 | 12.9 | 11.2 | 14.0 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 30.1 |  |  | 4.1 | 34.2 | 34.9 | 29.1 | 41.6 | 33.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 32.6 |  |  |  | 32.6 | 33.9 | 26.0 | 40.9 | 31.5 | top |  |
| 3 | Grovekeeper Treads (273899) | 26.3 |  |  | 4.1 | 30.4 | 31.1 | 26.0 | 36.9 | 29.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 27.8 |  |  |  | 27.8 | 27.2 | 23.9 | 34.8 | 26.7 | top |  |
| 5 | Drudge Boots (21532) | 28.8 |  |  |  | 28.8 | 29.0 | 26.2 | 34.4 | 28.0 | top |  |
| 6 | Foreststalker Treads (278480) | 27.4 |  |  |  | 27.4 | 27.2 | 23.6 | 33.9 | 26.6 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 26.5 |  |  |  | 26.5 | 25.6 | 24.1 | 33.9 | 25.1 | top |  |
| 8 | Grovekeeper Sandals (280996) | 26.9 |  |  | 0.8 | 27.8 | 27.5 | 25.1 | 33.6 | 26.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Feralheart Treads (226803) | 25.4 |  |  | 1.0 | 26.4 | 27.2 | 24.1 | 32.8 | 26.3 | top, guide |  |
| 10 | Ash Covered Boots (18716) | 21.7 |  |  |  | 21.7 | 21.5 | 19.5 | 30.6 | 22.5 | top, guide |  |
| 11 | Summitrider Footpads (278274) | 26.7 |  |  |  | 26.7 | 28.7 | 18.3 | 30.4 | 24.8 | top |  |
| 12 | Grovekeeper Sandals (273891) | 23.5 |  |  | 0.8 | 24.3 | 24.1 | 22.0 | 29.4 | 23.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Boots of Ferocity (22472) | 22.5 |  |  |  | 22.5 | 22.0 | 20.5 | 29.1 | 22.0 | top, guide |  |
| 14 | Grovekeeper Stompers (281002) | 23.1 |  |  | 3.0 | 26.1 | 27.6 | 21.1 | 29.1 | 25.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Highlander's Leather Boots (20052) | 22.4 |  |  | 1.6 | 24.0 | 24.3 | 21.9 | 28.9 | 23.5 | top |  |
| 16 | Grovewalker Treads (278211) | 23.6 |  |  |  | 23.6 | 23.1 | 18.2 | 28.1 | 21.6 | top |  |
| 17 | Shadowcraft Boots (16711) | 20.6 |  |  | 1.3 | 21.9 | 21.5 | 19.1 | 27.3 | 20.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Dawn Treaders (19052) | 21.7 |  |  |  | 21.7 | 22.0 | 19.6 | 26.7 | 21.2 | top |  |
| 19 | Ravasaur Hide Footpads (279905) | 20.8 |  |  |  | 20.8 | 20.7 | 19.1 | 26.5 | 20.5 | top |  |
| 20 | Highlander's Lizardhide Boots (20053) | 21.4 |  |  | 0.7 | 22.1 | 22.6 | 20.1 | 26.3 | 21.7 | top |  |
| 22 | Dunestalker's Boots (20715) | 21.2 |  |  |  | 21.2 | 20.7 | 19.2 | 26.2 | 20.3 | top |  |
| 23 | Grovekeeper Stompers (273887) | 20.4 |  |  | 3.0 | 23.4 | 24.7 | 18.9 | 26.1 | 22.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Feralheart Walkers (226794) | 21.2 |  |  | 1.0 | 22.2 | 22.2 | 20.0 | 26.0 | 21.5 | top |  |
| 25 | Cadaverous Walkers (14641) | 20.2 |  |  | 2.1 | 22.2 | 23.4 | 20.5 | 25.5 | 22.3 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Grovekeeper Boots (280967) | 19.6 |  |  |  | 19.6 | 20.4 | 18.0 | 22.1 | 19.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Grovekeeper Boots (273895) | 17.3 |  |  |  | 17.3 | 18.0 | 15.8 | 19.4 | 17.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Defias Enforcer's Prowlers (287021) | 17.0 |  |  |  | 17.0 | 17.9 | 15.5 | 19.4 | 17.0 | unvalued: set not in the sim |  |
| 59 | Feralheart Galoshes (226774) | 15.9 |  |  | 1.0 | 16.9 | 17.4 | 15.6 | 18.9 | 16.6 | set partner |  |
| 60 | Feralheart Sandals (226781) | 15.8 |  |  | 1.0 | 16.8 | 17.4 | 15.6 | 18.9 | 16.6 | set partner |  |
| 70 | Wildheart Boots (16715) | 14.3 |  |  | 1.3 | 15.6 | 16.2 | 14.6 | 17.5 | 15.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Sandals (16704) | 11.0 |  |  | 1.0 | 12.0 | 12.9 | 11.0 | 14.3 | 12.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | The Postmaster's Treads (13391) | 10.4 |  |  | 1.2 | 11.6 | 12.3 | 10.6 | 13.4 | 11.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 8.5 |  |  | 1.0 | 9.5 | 10.0 | 8.8 | 10.9 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Boots (16682) | 8.0 |  |  | 1.0 | 8.9 | 9.3 | 8.2 | 10.0 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Stormcloth Boots (10039) | 7.5 |  |  |  | 7.5 | 8.0 | 6.9 | 9.0 | 7.5 | unvalued: set not in the sim |  |

## finger (36 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 12.6 |  |  |  | 12.6 | 12.7 | 11.4 | 19.1 | 12.7 | top, current | yes |
| 2 | Warden's Signet of Vigilance (275984) | 11.6 |  |  |  | 11.6 | 13.0 | 6.3 | 18.0 | 12.5 | top, guide |  |
| 3 | Gloomrunner's Ring (278426) | 13.0 |  |  |  | 13.0 | 14.0 | 6.7 | 17.2 | 11.4 | top | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 10.7 |  |  |  | 10.7 | 11.9 | 5.5 | 16.7 | 11.5 | top |  |
| 5 | The Uncertain Circle (278945) | 10.8 |  |  |  | 10.8 | 11.5 | 5.5 | 15.5 | 10.8 | top |  |
| 6 | Tracker's Signet of Vigilance (275975) | 9.6 |  |  |  | 9.6 | 10.8 | 4.5 | 14.9 | 10.4 | top |  |
| 7 | Band of Fallen Ambition (280212) | 12.0 |  |  |  | 12.0 | 12.1 | 5.2 | 14.6 | 10.0 | top, current |  |
| 8 | Ring of Awareness (272409) | 8.6 |  |  |  | 8.6 | 8.1 | 7.8 | 14.2 | 8.6 | top, guide |  |
| 9 | Basaltus' Seal (278269) | 8.9 |  |  |  | 8.9 | 9.0 | 8.0 | 13.5 | 9.0 | top |  |
| 10 | Cutthroat's Signet (272408) | 9.9 |  |  |  | 9.9 | 10.2 | 5.5 | 13.5 | 8.6 | top, guide |  |
| 11 | Ring of Root and Star (278506) | 9.6 |  |  |  | 9.6 | 11.5 | 3.9 | 13.5 | 10.6 | top |  |
| 12 | Band of the Steadfast Hero (22331) | 8.1 |  |  |  | 8.1 | 8.0 | 7.4 | 12.9 | 8.2 | top, guide |  |
| 13 | Warden's Signet of Ferocity (275981) | 10.7 |  |  |  | 10.7 | 12.1 | 6.1 | 12.5 | 10.1 | top |  |
| 14 | Initiate's Signet of Vigilance (275971) | 7.8 |  |  |  | 7.8 | 9.0 | 2.9 | 12.2 | 8.6 | top |  |
| 15 | Drakeclaw Band of the Monkey (10795, suffix 610) | 7.5 |  |  |  | 7.5 | 7.1 | 6.7 | 12.0 | 7.1 | top |  |
| 16 | Myrmidon's Signet (2246) | 8.8 |  |  |  | 8.8 | 9.4 | 7.6 | 11.7 | 8.8 | top |  |
| 17 | Purified Loop (278927) | 7.1 |  |  |  | 7.1 | 7.0 | 6.4 | 11.4 | 7.0 | top |  |
| 18 | Ezra's Seal of Authenticity (276396) | 7.2 |  |  |  | 7.2 | 7.6 | 6.2 | 11.4 | 8.1 | top |  |
| 19 | Watcher's Signet of Ferocity (275976) | 9.7 |  |  |  | 9.7 | 11.0 | 5.3 | 11.4 | 9.1 | top |  |
| 20 | Don Julio's Band (19325) | 10.0 |  |  |  | 10.0 | 11.0 | 4.3 | 11.3 | 9.3 | top, guide |  |
| 21 | Ring of Last Light (278311) | 10.1 |  |  |  | 10.1 | 11.0 | 4.9 | 11.2 | 9.6 | top |  |
| 22 | Ring of Demonic Potency (18315) | 6.5 |  |  |  | 6.5 | 6.2 | 6.0 | 11.1 | 6.5 | top, guide |  |
| 24 | Innervating Band (18701) | 6.8 |  |  |  | 6.8 | 6.5 | 5.9 | 10.3 | 6.3 | top |  |
| 25 | Tracker's Signet of Ferocity (275972) | 8.7 |  |  |  | 8.7 | 9.9 | 4.4 | 10.2 | 8.0 | top |  |
| 26 | Naglering (11669) | 7.0 | -0.9 |  |  | 6.1 | 6.1 | 5.5 | 10.2 | 6.1 | guide |  |
| 27 | Band of Flesh (13373) | 7.7 |  |  |  | 7.7 | 8.4 | 6.7 | 10.2 | 7.8 | top, guide |  |
| 28 | Band of the Better Half (284716) | 8.0 |  |  |  | 8.0 | 10.1 | 1.7 | 9.0 | 9.1 | top |  |
| 29 | Protector's Band (19514) | 7.2 |  |  |  | 7.2 | 7.1 | 6.1 | 9.7 | 6.9 | top |  |
| 30 | Ouroboros Ring (260216) | 7.5 |  |  |  | 7.5 | 8.3 | 6.6 | 9.6 | 7.7 | top, guide |  |
| 31 | Initiate's Signet of Ferocity (275968) | 8.1 |  |  |  | 8.1 | 9.3 | 3.9 | 9.5 | 7.4 | top |  |
| 32 | Opal Ring of the Monkey (11980, suffix 614) | 6.4 |  |  |  | 6.4 | 6.4 | 5.6 | 9.4 | 6.1 | top |  |
| 33 | Nighthunt Signet (278547) | 7.0 |  |  |  | 7.0 | 7.0 | 5.9 | 9.3 | 6.7 | top |  |
| 34 | Venomvessel Ring (280015) | 7.5 |  |  |  | 7.5 | 8.7 | 3.2 | 9.2 | 6.7 | top |  |
| 45 | Ring of Protection (15855) | 6.5 |  |  |  | 6.5 | 7.1 | 5.8 | 8.5 | 6.6 | top, guide |  |
| 126 | The Postmaster's Seal (13392) | 1.9 |  |  | 1.2 | 3.1 | 3.4 | 2.9 | 3.8 | 3.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Seed of Eternity (278208) | 7.9 |  |  |  | 7.9 | 7.3 | 7.4 | 14.1 | 7.9 | top, current | yes |
| 2 | Defender's Grip Stabilizer (272440) | 6.2 |  |  |  | 6.2 | 4.7 | 6.0 | 12.8 | 5.9 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 11.1 |  |  | 11.1 | 11.1 | 11.1 | 11.1 | 11.1 | top, guide |  |
| 4 | The Lion Horn of Stormwind (14557) | 3.8 | 2.8 |  |  | 6.6 | 5.7 | 6.5 | 10.6 | 6.5 | top, guide |  |
| 5 | Vigilance Charm (18370) | 1.5 | 9.2 |  |  | 10.6 | 10.6 | 10.3 | 10.5 | 10.6 | top, guide |  |
| 6 | The Hanging Thread (278939) | 7.6 |  |  |  | 7.6 | 7.4 | 5.7 | 9.0 | 6.2 | top |  |
| 7 | Arena Grand Master (19024) | 1.4 | 4.5 |  |  | 5.9 | 6.0 | 5.4 | 8.8 | 7.3 | top |  |
| 8 | Talisman of Arathor (20071) | 3.8 | 3.6 |  |  | 7.4 | 8.0 | 6.9 | 8.7 | 7.6 | top |  |
| 9 | Cannonball Runner (13382) | 1.8 | 6.6 |  |  | 8.4 | 8.7 | 6.6 | 8.6 | 8.0 | top, guide |  |
| 10 | Stormpike Insignia Rank 6 (17904) | 2.8 |  |  |  | 2.8 | 2.9 | 1.7 | 8.5 | 5.6 | top, unvalued: unmodelled use |  |
| 11 | Onyxia Blood Talisman (18406) | 3.8 |  |  |  | 3.8 | 3.0 | 3.7 | 7.9 | 3.7 | top |  |
| 12 | Darkmoon Card: Heroism (19287) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | top |  |
| 13 | Talisman of Arathor (21117) | 3.1 | 3.3 |  |  | 6.4 | 7.0 | 6.1 | 7.6 | 6.6 | top |  |
| 14 | Blackhand's Breadth (13965) | 2.3 | 4.9 |  |  | 7.1 | 7.0 | 5.5 | 7.0 | 7.2 | top |  |
| 15 | Demon's Blood (10779) | 4.4 |  |  |  | 4.4 | 3.2 | 3.1 | 6.9 | 2.8 | top |  |
| 16 | Thunderbrew's Boot Flask (744) | -0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | top |  |
| 17 | Adaptive Combat Assistant (272437) | 2.0 | 2.6 |  |  | 4.6 | 6.1 | -0.3 | 4.8 | 5.4 | top, guide |  |
| 18 | Fingerbreaker Stamp (276743) | 2.9 |  |  |  | 2.9 | 2.2 | 2.8 | 5.9 | 2.7 | top |  |
| 19 | Behemoth Bones (280065) | 2.2 | 3.4 |  |  | 5.6 | 5.6 | 5.2 | 5.4 | 5.7 | top |  |
| 20 | Volunteer's Lucky Seal (271906) | 4.0 |  |  |  | 4.0 | 4.5 | 3.4 | 5.3 | 3.7 | top |  |
| 21 | Ankh of Life (1713) | -0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | 5.3 | 5.3 | top |  |
| 22 | Prism of Duality (278304) | 4.4 |  |  |  | 4.4 | 5.1 | 0.1 | 4.9 | 3.3 | top |  |
| 23 | Major Recombobulator (18637) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 24 | Lucky Shovelnose Tuft (280060) | 1.6 | 3.2 |  |  | 4.8 | 4.8 | 4.5 | 4.6 | 4.8 | top |  |
| 25 | Infernal Lasso (219345) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 27 | Force of Will (11810) | 1.9 | 0.6 |  |  | 2.5 | 2.0 | 2.4 | 4.5 | 2.4 | guide |  |
| 29 | Everlook Delivery Bot (274760) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top |  |
| 31 | Mark of Tyranny (13966) | 1.4 | 0.1 |  |  | 1.5 | 1.6 | 1.0 | 4.4 | 2.9 | guide |  |
| 32 | Smoking Heart of the Mountain (11811) | 1.5 | 2.8 |  |  | 4.3 | 4.0 | 3.7 | 4.4 | 3.5 | guide |  |
| 33 | Lifestone (833) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top |  |
| 37 | Stormpike Insignia Rank 3 (17901) | 1.4 |  |  |  | 1.4 | 1.4 | 0.8 | 4.3 | 2.8 | unvalued: unmodelled use |  |
| 38 | Stormpike Insignia Rank 4 (17902) | 1.4 |  |  |  | 1.4 | 1.4 | 0.8 | 4.3 | 2.8 | unvalued: unmodelled use |  |
| 39 | Stormpike Insignia Rank 5 (17903) | 1.4 |  |  |  | 1.4 | 1.4 | 0.8 | 4.3 | 2.8 | unvalued: unmodelled use |  |
| 43 | Ultra-Flash Shadow Reflector (18639) | 3.3 |  |  |  | 3.3 | 2.3 | 1.7 | 3.9 | 1.2 | unvalued: unmodelled use |  |
| 46 | Cleansed Vilebranch Medallion (270275) | 3.5 |  |  |  | 3.5 | 3.9 | 0.8 | 3.7 | 2.9 | guide |  |
| 47 | Mark of the Chosen (17774) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | guide |  |
| 49 | Hand of Justice (11815) | 0.8 | 3.0 |  |  | 3.8 | 3.8 | 3.6 | 3.7 | 3.8 | guide |  |
| 52 | Heart of Wyrmthalak (22321) | 0.0 | 3.1 |  |  | 3.1 | 3.2 | 3.1 | 3.1 | 3.1 | guide |  |
| 54 | Highborne Research Tablet (260205) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | guide |  |
| 56 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | guide |  |
| 64 | Heart of the Scale (13164) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | guide |  |
| 78 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | 0.4 | 0.6 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Bolt's Charged Eyeball (280032) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | guide |  |
| 85 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 91 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (66 of 915 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 3.7 | 39.3 |  |  | 43.0 | 42.7 | 42.2 | 43.5 | 42.8 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 22.3 |  |  |  | 22.3 | 21.6 | 19.0 | 33.1 | 20.8 | top, top two-hand, current |  |
| 3 | Unyielding Maul (18531) | 15.8 |  |  |  | 15.8 | 15.5 | 14.5 | 24.7 | 15.7 | top, top two-hand, guide |  |
| 4 | Ancient Verdict (278991) | 16.5 |  |  |  | 16.5 | 17.4 | 14.6 | 22.8 | 16.8 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 15.4 |  |  |  | 15.4 | 15.0 | 12.9 | 21.0 | 14.4 | top, top two-hand |  |
| 6 | Ice Barbed Spear (19106) | 13.8 |  |  |  | 13.8 | 13.8 | 11.8 | 19.2 | 13.2 | top, top two-hand |  |
| 7 | Strataspike (278614) | 13.7 |  |  |  | 13.7 | 12.8 | 10.2 | 18.8 | 12.6 | top, top two-hand |  |
| 8 | Worldspine Maul (278427) | 15.5 |  |  |  | 15.5 | 17.2 | 12.1 | 18.7 | 16.1 | top, top two-hand |  |
| 9 | Tuskblade Halberd (280059) | 13.0 |  |  |  | 13.0 | 15.9 | 2.9 | 17.7 | 14.2 | top, top two-hand, guide |  |
| 10 | Beastslayer's Trident (279910) | 12.8 |  |  |  | 12.8 | 12.3 | 6.0 | 17.6 | 10.3 | top, top two-hand |  |
| 11 | Thorium Poleaxe (250615) | 11.7 |  |  |  | 11.7 | 10.9 | 10.0 | 16.6 | 10.8 | top, top two-hand |  |
| 12 | Drazhuul, Harvester of Empires (278678) | 14.5 |  |  |  | 14.5 | 16.4 | 7.5 | 16.6 | 13.4 | top, top two-hand |  |
| 13 | Headspike (10799) | 11.2 |  |  |  | 11.2 | 11.4 | 9.9 | 16.5 | 11.4 | top |  |
| 14 | Soulrip Staff (278229) | 13.6 |  |  |  | 13.6 | 14.7 | 9.1 | 16.3 | 13.9 | top, top two-hand |  |
| 15 | Impervious Giant (11921) | 13.4 |  |  |  | 13.4 | 14.8 | 6.7 | 15.9 | 12.9 | top, top two-hand, guide |  |
| 16 | Fierce Mauler of the Champion (15266, suffix 990575) | 10.8 |  |  |  | 10.8 | 11.2 | 9.6 | 15.9 | 11.0 | top |  |
| 17 | Brutehammer of the Champion (15267, suffix 990575) | 10.8 |  |  |  | 10.8 | 11.2 | 9.6 | 15.9 | 11.0 | top |  |
| 18 | Ironbark Staff (20069) | 13.3 |  |  |  | 13.3 | 13.9 | 9.0 | 15.8 | 13.4 | top, top two-hand |  |
| 19 | Bear Poking Stick (274419) | 11.0 |  |  |  | 11.0 | 10.2 | 9.4 | 15.7 | 10.2 | top |  |
| 20 | Parallax (278671) | 11.9 |  |  |  | 11.9 | 13.4 | 6.5 | 15.3 | 11.3 | top |  |
| 21 | Abysswalker Greathammer (280206) | 11.8 | 0.3 |  |  | 12.1 | 13.5 | 10.4 | 14.5 | 12.6 | top, top two-hand |  |
| 23 | Magus Long Staff of the Monkey (15276, suffix 632) | 9.9 |  |  |  | 9.9 | 9.9 | 8.6 | 14.5 | 9.4 | top |  |
| 24 | Solstice Staff of the Beast (15278, suffix 990542) | 10.1 |  |  |  | 10.1 | 10.5 | 8.7 | 13.9 | 9.9 | top |  |
| 25 | Legionite Glaive (250619) | 11.5 |  |  |  | 11.5 | 11.2 | 6.6 | 14.0 | 10.0 | top |  |
| 26 | The Unstoppable Force (19323) | 12.5 |  |  |  | 12.5 | 13.1 | 8.1 | 13.9 | 12.9 | top, guide: unmodelled chance on hit |  |
| 28 | Stoneraven (13059) | 10.1 |  |  |  | 10.1 | 10.2 | 8.6 | 13.7 | 9.8 | top |  |
| 29 | Gallowsbough (278664) | 11.4 |  |  |  | 11.4 | 12.3 | 7.7 | 13.5 | 11.4 | top |  |
| 30 | Headmaster's Charge (13937) | 9.4 | 0.4 |  |  | 9.8 | 11.5 | 8.8 | 13.2 | 10.3 | top |  |
| 31 | Lord Valthalak's Staff of Command (22335) | 10.5 |  |  |  | 10.5 | 12.2 | 5.9 | 13.0 | 9.7 | top |  |
| 35 | Greenhammer (279261) | 9.6 |  |  |  | 9.6 | 10.4 | 5.2 | 12.6 | 8.5 | top one-hand, guide |  |
| 36 | Hammer of Thundering Hooves (280018) | 11.1 |  |  |  | 11.1 | 11.9 | 8.1 | 12.6 | 11.5 | top |  |
| 47 | Stormwraith's Talon (278220) | 8.2 |  |  |  | 8.2 | 9.8 | 1.9 | 10.5 | 8.9 | top one-hand |  |
| 48 | Secare'alas, Edge of Shattering Skies (278461) | 7.3 | 0.6 |  |  | 7.9 | 9.1 | 3.0 | 9.3 | 6.9 | top one-hand |  |
| 57 | Flame Wrath (11809) | 6.8 | 0.3 |  |  | 7.1 | 8.1 | 6.2 | 8.9 | 7.4 | guide |  |
| 58 | Dream's Divide (279513) | 7.2 |  |  |  | 7.2 | 8.4 | 3.2 | 8.8 | 6.4 | top one-hand |  |
| 60 | Spire of the Stoneshaper (12532) | 6.5 |  |  |  | 6.5 | 7.5 | 5.6 | 8.5 | 6.6 | unvalued: unmodelled use |  |
| 61 | Scarlet Kris (5267) | 5.8 |  |  |  | 5.8 | 5.8 | 5.1 | 8.5 | 5.5 | top one-hand |  |
| 62 | Edge of Obsession (278670) | 5.6 |  |  |  | 5.6 | 5.2 | 4.8 | 8.5 | 5.1 | top one-hand |  |
| 64 | Mastersmith's Hammer (18048) | 6.8 |  |  |  | 6.8 | 8.0 | 2.9 | 8.3 | 6.1 | top one-hand |  |
| 67 | Deceit (228162) | 4.2 |  |  |  | 4.2 | 4.8 | 3.3 | 8.1 | 5.7 | top one-hand |  |
| 70 | Sentinel's Blade (19546) | 5.1 |  |  |  | 5.1 | 4.6 | 4.3 | 7.7 | 4.6 | top one-hand |  |
| 71 | Bagh Nakh (250618) | 5.1 |  |  |  | 5.1 | 4.6 | 4.3 | 7.7 | 4.6 | top one-hand |  |
| 74 | Bloodfist (11744) | 2.7 | 4.4 |  |  | 7.1 | 7.4 | 6.7 | 7.7 | 7.2 | top one-hand |  |
| 75 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 5.0 |  |  |  | 5.0 | 5.1 | 4.5 | 7.4 | 5.1 | top one-hand |  |
| 79 | Hurley's Tankard (18044) | 5.1 |  |  |  | 5.1 | 5.5 | 4.5 | 7.3 | 5.1 | top one-hand |  |
| 80 | Timeworn Mace (18376) | 5.7 |  |  |  | 5.7 | 6.3 | 5.0 | 7.2 | 5.9 | top one-hand |  |
| 81 | Bandalar's Grasp (278209) | 5.9 |  |  |  | 5.9 | 6.9 | 1.8 | 7.0 | 5.0 | top one-hand |  |
| 88 | Might of Hakkar (10838) | 5.3 |  |  |  | 5.3 | 6.2 | 3.1 | 6.7 | 5.0 | top one-hand |  |
| 90 | Sageclaw (20070) | 5.5 |  |  |  | 5.5 | 5.8 | 3.5 | 6.5 | 5.7 | top one-hand |  |
| 97 | Hammer of the Vesper (18683) | 4.9 |  |  |  | 4.9 | 5.6 | 4.3 | 6.2 | 5.1 | top one-hand |  |
| 126 | Fist of Stone (17733) | 3.4 |  |  |  | 3.4 | 4.1 | 3.1 | 4.7 | 3.6 | unvalued: unmodelled chance on hit |  |
| 158 | Enchanted Azsharite Felbane Staff (10698) | 2.6 |  |  |  | 2.6 | 2.6 | 2.1 | 2.3 | 2.7 | unvalued: unmodelled use |  |
| 166 | Hammer of the Titans (12796) | 2.2 |  |  |  | 2.2 | 2.2 | 1.7 | 2.0 | 2.2 | unvalued: unmodelled chance on hit |  |
| 179 | Fist of the Damned (10804) | 1.0 |  |  |  | 1.0 | 0.7 | 0.9 | 2.0 | 0.9 | unvalued: unmodelled chance on hit |  |
| 184 | Eskhandar's Right Claw (18203) | 0.0 | 0.5 |  | 1.1 | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | set partner |  |
| 196 | Fist of Stone (17943) | 1.0 |  |  |  | 1.0 | 1.0 | 0.9 | 1.3 | 1.0 | unvalued: unmodelled chance on hit |  |
| 197 | Enchanted Azsharite Felbane Dagger (10697) | 1.2 |  |  |  | 1.2 | 1.2 | 1.0 | 1.0 | 1.2 | unvalued: unmodelled use |  |
| 231 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 234 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 235 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 237 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 239 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 240 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 241 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 6.4 |  |  |  | 6.4 | 6.4 | 5.6 | 9.4 | 6.1 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 6.4 |  |  |  | 6.4 | 6.4 | 5.6 | 9.4 | 6.1 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 6.4 |  |  |  | 6.4 | 6.4 | 5.6 | 9.4 | 6.1 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.8 |  |  |  | 5.8 | 5.8 | 5.1 | 8.5 | 5.5 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.8 |  |  |  | 5.8 | 5.8 | 5.1 | 8.5 | 5.5 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 5.8 |  |  |  | 5.8 | 5.8 | 5.1 | 8.5 | 5.5 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 5.8 |  |  |  | 5.8 | 5.8 | 5.1 | 8.5 | 5.5 | top |  |
| 8 | Tome of Knowledge (13385) | 5.9 |  |  |  | 5.9 | 5.9 | 5.0 | 7.9 | 5.6 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 5.2 |  |  |  | 5.2 | 5.2 | 4.5 | 7.7 | 5.0 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 5.2 |  |  |  | 5.2 | 5.2 | 4.5 | 7.7 | 5.0 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 5.2 |  |  |  | 5.2 | 5.2 | 4.5 | 7.7 | 5.0 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 5.2 |  |  |  | 5.2 | 5.2 | 4.5 | 7.7 | 5.0 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 5.2 |  |  |  | 5.2 | 5.2 | 4.5 | 7.7 | 5.0 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 5.2 |  |  |  | 5.2 | 5.2 | 4.5 | 7.7 | 5.0 | top |  |
| 15 | Insurgent's Manifesto (271932) | 5.4 |  |  |  | 5.4 | 6.3 | 4.7 | 7.3 | 5.6 | top |  |
| 16 | Gossamer Rod of the Monkey (7557, suffix 605) | 4.7 |  |  |  | 4.7 | 4.7 | 4.0 | 6.8 | 4.4 | top |  |
| 17 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 4.7 |  |  |  | 4.7 | 4.7 | 4.0 | 6.8 | 4.4 | top |  |
| 18 | Gaea's Scepter of the Monkey (15983, suffix 605) | 4.7 |  |  |  | 4.7 | 4.7 | 4.0 | 6.8 | 4.4 | top |  |
| 19 | Despair's End (278405) | 4.9 |  |  |  | 4.9 | 5.6 | 4.2 | 6.4 | 5.0 | top |  |
| 20 | Skull of Burning Shadows (13524) | 5.3 |  |  |  | 5.3 | 5.5 | 1.0 | 6.0 | 3.4 | top |  |
| 21 | Brightly Glowing Stone (18523) | 4.4 |  |  |  | 4.4 | 5.2 | 3.9 | 6.0 | 4.6 | top |  |
| 22 | Insurgent's Manifesto (271933) | 4.5 |  |  |  | 4.5 | 5.2 | 3.9 | 6.0 | 4.6 | top |  |
| 23 | Faintly Glowing Orb (279912) | 4.1 |  |  |  | 4.1 | 4.8 | 3.6 | 5.6 | 4.3 | top |  |
| 28 | Furbolg Medicine Pouch (16768) | 3.1 |  |  |  | 3.1 | 3.7 | 2.8 | 4.3 | 3.3 | unvalued: unmodelled use |  |
| 65 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -4.0 |  |  |  | -4.0 | -3.2 | -3.4 | -6.4 | -3.4 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | top, current |  |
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

