# Shortlist: druid_bear_max_threat

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `9181531f981b163eaad9`, in 38m46s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.4% (below 8% hit), Defense 408.0 (below 440 Defense).

Final set: hit 6.4% (below 8% hit), Defense 408.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 4.2729, Hit 3.1589, Crit 2.5828, MeleeHaste 1.4666, Dodge 1.3766, Defense 0.3040
- below 8% hit: Hit 6.4484, Expertise 6.2808, Crit 1.8272, Dodge 1.5823, MeleeHaste 0.8250, Defense 0.3416
- above 8% hit: Expertise 2.8986, Crit 2.4767, Dodge 1.6691, MeleeHaste 0.8656, Defense 0.3280, Hit 0.3207
- below 440 Defense: Expertise 4.2895, Hit 3.2906, Crit 2.5313, Dodge 2.2933, MeleeHaste 1.0607, Defense 0.3695
- above 440 Defense: Expertise 4.2372, Hit 3.4256, Crit 2.6471, Dodge 2.0977, MeleeHaste 1.5446, Defense 0.4581

## head (34 of 1252 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 31.8 |  |  |  | 31.8 | 32.6 | 29.7 | 32.1 | 33.2 | top |  |
| 2 | Roostkeeper's Visage (278273) | 29.5 |  |  |  | 29.5 | 30.8 | 27.2 | 28.7 | 31.3 | top, current |  |
| 3 | Grovekeeper Headdress (280986) | 25.0 |  |  | 3.3 | 28.4 | 28.4 | 27.8 | 28.9 | 30.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mask of Festering Madness (278237) | 25.7 |  |  |  | 25.7 | 29.0 | 22.0 | 26.4 | 27.6 | top |  |
| 5 | Mask of the Dreadmother (278936) | 26.4 |  |  |  | 26.4 | 25.8 | 25.7 | 26.4 | 28.9 | top |  |
| 6 | Mask of the Unforgiven (13404) | 22.4 |  |  |  | 22.4 | 27.9 | 16.1 | 22.4 | 23.8 | top, guide |  |
| 7 | Starsong Circlet (278457) | 22.2 |  |  |  | 22.2 | 27.5 | 16.3 | 21.4 | 22.6 | top |  |
| 8 | Outlaw's Collar (279253) | 25.9 |  |  |  | 25.9 | 23.3 | 25.2 | 25.4 | 27.3 | top, guide |  |
| 9 | Feralheart Faceguard (226801) | 24.2 |  |  | 0.7 | 24.9 | 23.9 | 24.1 | 24.2 | 26.3 | top, guide |  |
| 10 | Grovekeeper Cowl (280998) | 20.3 |  |  | 2.9 | 23.2 | 25.6 | 19.5 | 22.1 | 23.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Grovekeeper Antlers (280992) | 22.7 |  |  | 1.1 | 23.8 | 23.5 | 23.2 | 23.6 | 24.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Warbear Helm (252485) | 23.4 |  |  |  | 23.4 | 22.2 | 22.4 | 22.5 | 24.4 | top, guide |  |
| 13 | Feralheart Cap (226792) | 22.3 |  |  | 0.7 | 22.9 | 21.9 | 22.3 | 22.9 | 24.0 | top |  |
| 14 | Scarlet Executioner's Guise (284086) | 17.5 |  |  |  | 17.5 | 23.2 | 12.7 | 17.9 | 17.9 | top |  |
| 15 | Tattered Leather Hood (18698) | 19.6 |  |  |  | 19.6 | 21.7 | 16.1 | 19.0 | 20.5 | top, guide |  |
| 16 | Eye of Rend (12587) | 21.1 |  |  |  | 21.1 | 21.3 | 18.6 | 20.3 | 21.3 | top |  |
| 17 | Shadowcraft Cap (16707) | 18.9 |  |  | 0.9 | 19.8 | 19.0 | 19.4 | 19.9 | 21.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defias Enforcer's Mask (287019) | 19.2 |  |  |  | 19.2 | 20.6 | 16.9 | 18.2 | 19.2 | top, guide: set not in the sim |  |
| 19 | Bone Ring Helm (14539) | 19.5 |  |  |  | 19.5 | 18.4 | 18.6 | 18.5 | 20.4 | top, guide |  |
| 20 | Ghostshroud (11925) | 18.7 |  |  |  | 18.7 | 18.1 | 18.3 | 18.8 | 19.9 | top |  |
| 21 | Cowl of Winter's Grace (278313) | 19.0 |  |  |  | 19.0 | 17.4 | 18.0 | 17.8 | 19.0 | top |  |
| 22 | Shapeshifter's Helm (270117) | 16.8 |  |  |  | 16.8 | 16.6 | 16.9 | 17.6 | 18.9 | top |  |
| 23 | Felhide Cap (18325) | 17.4 |  |  |  | 17.4 | 16.7 | 17.0 | 17.7 | 18.5 | top |  |
| 25 | Horns of Varrox (280076) | 17.8 |  |  |  | 17.8 | 17.7 | 16.7 | 16.9 | 17.8 | top |  |
| 30 | Stormrage Cover (16900) | 17.5 |  |  |  | 17.5 | 17.0 | 16.5 | 16.5 | 17.3 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Feralheart Headdress (226786) | 16.2 |  |  | 0.7 | 16.8 | 15.6 | 16.1 | 16.1 | 16.8 | set partner |  |
| 35 | Feralheart Cowl (226773) | 16.1 |  |  | 0.7 | 16.7 | 15.5 | 16.0 | 16.0 | 16.8 | set partner |  |
| 37 | Grovekeeper Cover (280977) | 16.3 |  |  | 0.0 | 16.3 | 15.6 | 15.5 | 15.3 | 16.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 56 | Wildheart Cowl (16720) | 12.4 |  |  | 1.0 | 13.4 | 13.4 | 12.8 | 13.0 | 13.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mask (16698) | 8.3 |  |  | 0.3 | 8.6 | 8.1 | 8.2 | 7.9 | 8.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Crown (16693) | 7.7 |  |  | 0.3 | 8.1 | 7.7 | 7.7 | 7.5 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 7.1 |  |  | 0.3 | 7.4 | 7.2 | 7.1 | 6.9 | 7.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 4.1 |  |  |  | 4.1 | 4.1 | 3.9 | 4.1 | 4.0 | unvalued: set not in the sim |  |
| 134 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gorget of Remorse (278475) | 12.3 |  |  |  | 12.3 | 15.8 | 8.9 | 11.7 | 12.6 | top |  |
| 2 | Hunter's Trophy (278980) | 10.2 |  |  |  | 10.2 | 14.8 | 5.7 | 10.4 | 11.4 | top, current |  |
| 3 | Locket of Forbidden Love (279498) | 12.6 |  |  |  | 12.6 | 12.9 | 11.1 | 12.5 | 13.3 | top |  |
| 4 | Great Bear's Mark (278323) | 11.5 |  |  |  | 11.5 | 13.2 | 9.8 | 11.0 | 12.4 | top |  |
| 5 | Horn of Ve'han (275736) | 8.0 |  |  |  | 8.0 | 12.0 | 4.2 | 8.0 | 9.2 | top, guide |  |
| 6 | Onyxia Tooth Pendant (18404) | 9.1 |  |  |  | 9.1 | 11.2 | 6.2 | 9.1 | 10.0 | top |  |
| 7 | Skywarden Pendant (278298) | 8.6 |  |  |  | 8.6 | 11.1 | 5.9 | 9.0 | 9.7 | top |  |
| 8 | Oath of Elune (278538) | 8.5 |  |  |  | 8.5 | 8.1 | 8.4 | 8.8 | 10.1 | top |  |
| 9 | Star of Mystaria (12103) | 5.8 |  |  |  | 5.8 | 9.8 | 2.0 | 5.6 | 6.2 | top |  |
| 10 | Beads of Ogre Might (22150) | 6.5 |  |  |  | 6.5 | 9.7 | 3.4 | 6.3 | 6.9 | top, guide |  |
| 11 | Amulet of the Darkmoon (19491) | 7.8 |  |  |  | 7.8 | 7.4 | 8.0 | 8.3 | 9.2 | top, guide |  |
| 12 | Everstaring Abomination Eye (284097) | 6.3 |  |  |  | 6.3 | 8.9 | 3.2 | 5.7 | 6.6 | top |  |
| 13 | Sentimental Locket (276740) | 5.0 |  |  |  | 5.0 | 8.6 | 2.0 | 5.2 | 5.3 | top |  |
| 14 | Pendant of Celerity (22340) | 5.2 |  |  |  | 5.2 | 8.4 | 2.6 | 5.8 | 6.1 | top |  |
| 15 | Riptide Pendant (278933) | 7.6 |  |  |  | 7.6 | 6.7 | 7.1 | 7.1 | 7.9 | top |  |
| 16 | Nacreous Shell Necklace (22403) | 4.9 |  |  |  | 4.9 | 7.9 | 2.0 | 4.7 | 5.3 | top |  |
| 17 | Eskhandar's Collar (18205) | 7.0 |  |  | 0.5 | 7.5 | 6.3 | 7.0 | 6.8 | 7.7 | top |  |
| 18 | King's Covenant (278495) | 3.7 |  |  |  | 3.7 | 7.3 | 0.7 | 3.9 | 4.1 | top |  |
| 19 | Evil Eye Pendant (18381) | 5.2 |  |  |  | 5.2 | 5.4 | 5.7 | 6.4 | 7.2 | top, guide |  |
| 20 | Artifact Seeker's Pendant (277202) | 6.4 |  |  |  | 6.4 | 5.8 | 6.2 | 6.1 | 7.1 | top |  |
| 21 | Talisman of Evasion (13177) | 4.8 |  |  |  | 4.8 | 5.2 | 5.5 | 6.6 | 7.0 | top, guide |  |
| 22 | Whisperchain Amulet (278453) | 6.6 |  |  |  | 6.6 | 5.3 | 6.1 | 5.9 | 6.8 | top |  |
| 23 | Scout's Medallion (19534) | 5.5 |  |  |  | 5.5 | 4.9 | 5.6 | 5.7 | 6.5 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 4.7 |  |  |  | 4.7 | 4.7 | 4.8 | 5.0 | 6.3 | top, guide |  |
| 25 | Verek's Collar (11755) | 4.9 |  |  |  | 4.9 | 5.0 | 5.1 | 5.7 | 6.2 | top |  |
| 26 | Shockseed Amulet (278546) | 5.9 |  |  |  | 5.9 | 4.6 | 5.6 | 5.2 | 6.1 | top |  |
| 27 | Mark of Captivity (287024) | 5.2 |  |  |  | 5.2 | 5.0 | 5.0 | 5.0 | 6.1 | top |  |
| 28 | Woven Ivy Necklace (19159) | 5.2 |  |  |  | 5.2 | 4.7 | 5.1 | 5.1 | 5.8 | top |  |
| 29 | Conqueror's Medallion (12059) | 5.2 |  |  |  | 5.2 | 4.8 | 5.0 | 4.9 | 5.7 | top |  |
| 76 | Lei of Lilies (1315) | 2.4 |  |  |  | 2.4 | 1.9 | 2.2 | 1.9 | 2.4 | unvalued: unmodelled use |  |

## shoulder (37 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 23.3 |  |  | 3.3 | 26.6 | 26.1 | 26.0 | 26.5 | 28.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Grovekeeper Spaulders (273898) | 20.1 |  |  | 3.3 | 23.4 | 23.0 | 22.9 | 23.2 | 25.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Mantle of the Greatstag (278212) | 22.6 |  |  |  | 22.6 | 22.2 | 22.1 | 22.7 | 25.0 | top |  |
| 4 | Auroral Epaulets (278607) | 16.4 |  |  |  | 16.4 | 23.5 | 10.1 | 16.8 | 16.8 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 21.1 |  |  | 0.8 | 21.9 | 21.3 | 21.6 | 21.9 | 23.0 | top, guide |  |
| 6 | Spaulders of Lost Paths (278421) | 20.4 |  |  |  | 20.4 | 22.9 | 17.3 | 20.7 | 21.7 | top |  |
| 7 | Twin Fang Mantle (278660) | 21.2 |  |  |  | 21.2 | 22.6 | 19.2 | 21.2 | 22.2 | top |  |
| 8 | Darkspear Pauldrons (272105) | 20.5 |  |  |  | 20.5 | 19.2 | 20.4 | 21.3 | 22.1 | top, guide |  |
| 9 | Truestrike Shoulders (12927) | 17.1 |  |  |  | 17.1 | 22.0 | 12.2 | 16.9 | 17.5 | top, guide |  |
| 10 | Grovekeeper Mantle (280993) | 20.0 |  |  | 1.1 | 21.1 | 20.7 | 20.4 | 20.6 | 21.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 19.9 |  |  | 0.5 | 20.4 | 19.9 | 19.9 | 20.1 | 21.1 | top |  |
| 12 | Feralheart Pauldrons (226798) | 18.9 |  |  | 0.7 | 19.6 | 19.2 | 19.0 | 19.4 | 20.9 | top, guide |  |
| 13 | Deepburn Mantle (278946) | 15.5 |  |  |  | 15.5 | 19.2 | 10.8 | 15.2 | 16.0 | top |  |
| 14 | Grovekeeper Mantle (273890) | 17.3 |  |  | 1.1 | 18.4 | 18.0 | 17.8 | 18.0 | 18.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Feralheart Spaulders (226778) | 14.7 |  |  | 0.7 | 15.4 | 18.4 | 12.0 | 15.1 | 15.6 | top |  |
| 16 | Death's Clutch (14503) | 16.3 |  |  |  | 16.3 | 18.2 | 14.2 | 16.5 | 17.1 | top |  |
| 17 | Golden Mantle of the Dawn (19058) | 17.4 |  |  |  | 17.4 | 16.8 | 16.8 | 17.0 | 18.1 | top |  |
| 18 | Wyrmhide Spaulders (12082) | 12.8 |  |  |  | 12.8 | 18.1 | 8.2 | 13.1 | 13.1 | top |  |
| 19 | Shadowcraft Spaulders (16708) | 15.5 |  |  | 0.9 | 16.4 | 16.6 | 15.8 | 17.1 | 17.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Feralheart Epaulets (226790) | 16.3 |  |  | 0.7 | 17.0 | 16.4 | 16.5 | 17.0 | 17.6 | top |  |
| 21 | Grovekeeper Shoulderpads (280999) | 14.4 |  |  | 2.9 | 17.3 | 17.0 | 16.7 | 16.5 | 17.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Wyrmtongue Shoulders (13358) | 15.6 |  |  |  | 15.6 | 15.1 | 15.6 | 16.3 | 16.9 | top |  |
| 23 | Dreamless Sky Epaulets (278441) | 12.6 |  |  |  | 12.6 | 16.8 | 8.3 | 12.3 | 13.0 | top |  |
| 24 | Sunken Spaulders (278442) | 16.2 |  |  |  | 16.2 | 15.0 | 15.4 | 15.5 | 16.2 | top |  |
| 25 | Mantle of Malignant Ascension (279482) | 16.1 |  |  |  | 16.1 | 15.0 | 15.4 | 15.5 | 16.1 | top |  |
| 26 | Stormshroud Shoulders (15058) | 15.0 |  |  | 0.3 | 15.3 | 14.3 | 14.9 | 15.6 | 16.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 30 | Grovekeeper Shoulderpads (273886) | 12.7 |  |  | 2.9 | 15.6 | 15.3 | 15.1 | 14.9 | 15.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 31 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 14.3 |  |  |  | 14.3 | 13.6 | 14.1 | 14.3 | 15.0 | guide |  |
| 35 | Grovekeeper Pauldrons (280976) | 14.2 |  |  | 0.0 | 14.2 | 13.7 | 13.5 | 13.4 | 14.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Defias Enforcer's Shoulderpads (276741) | 13.8 |  |  |  | 13.8 | 13.2 | 13.0 | 13.1 | 13.8 | unvalued: set not in the sim |  |
| 51 | Grovekeeper Pauldrons (273894) | 12.4 |  |  | 0.0 | 12.4 | 12.0 | 11.9 | 11.8 | 12.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Feralheart Mantle (226785) | 11.7 |  |  | 0.7 | 12.4 | 12.0 | 11.8 | 11.8 | 12.3 | set partner |  |
| 61 | Wildheart Spaulders (16718) | 10.4 |  |  | 1.0 | 11.4 | 11.2 | 10.9 | 11.0 | 11.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Mantle (16701) | 7.6 |  |  | 0.3 | 7.9 | 7.4 | 7.5 | 7.2 | 8.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 5.6 |  |  | 0.3 | 6.0 | 5.9 | 5.8 | 5.7 | 6.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Mantle (16695) | 5.1 |  |  | 0.3 | 5.5 | 5.5 | 5.3 | 5.3 | 5.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Mantle (20406) | 3.7 |  |  |  | 3.7 | 3.8 | 3.6 | 3.8 | 3.7 | unvalued: set not in the sim |  |

## back (29 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 16.4 |  |  |  | 16.4 | 19.7 | 13.9 | 16.4 | 17.5 | top |  |
| 2 | Omenfur Pelt (278962) | 13.4 |  |  |  | 13.4 | 17.1 | 9.8 | 14.0 | 14.9 | top, guide |  |
| 3 | Cloak of the Unerring (278412) | 13.4 |  |  |  | 13.4 | 16.5 | 10.2 | 13.3 | 14.3 | top |  |
| 4 | Regent's Veil (278550) | 13.9 |  |  |  | 13.9 | 16.5 | 10.5 | 13.2 | 14.9 | top, current |  |
| 5 | Eskhandar's Pelt (18204) | 12.5 |  |  | 0.5 | 12.9 | 15.2 | 9.6 | 12.5 | 13.3 | top |  |
| 6 | Stalwart Cloak (272415) | 10.7 |  |  |  | 10.7 | 13.3 | 7.5 | 10.1 | 11.0 | top, guide |  |
| 7 | Howler's Furs (272414) | 10.0 |  |  |  | 10.0 | 13.2 | 6.8 | 9.7 | 10.3 | top, guide |  |
| 8 | Astral Veil (278539) | 9.4 |  |  |  | 9.4 | 12.6 | 6.0 | 9.1 | 9.7 | top |  |
| 9 | Decayer's Drape (278270) | 8.6 |  |  |  | 8.6 | 11.7 | 5.6 | 8.3 | 8.9 | top |  |
| 10 | Shifting Cloak (18511) | 9.9 |  |  |  | 9.9 | 9.6 | 10.3 | 11.3 | 11.6 | top |  |
| 11 | Drape of the Black Thorn (278215) | 11.1 |  |  |  | 11.1 | 10.0 | 10.5 | 10.4 | 11.3 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 10.1 |  |  |  | 10.1 | 9.8 | 9.9 | 10.0 | 10.8 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 9.7 |  |  |  | 9.7 | 9.1 | 9.5 | 9.4 | 10.3 | top, guide |  |
| 14 | Phantom Commander Cloak (278259) | 8.7 |  |  |  | 8.7 | 8.8 | 9.2 | 10.0 | 10.1 | top |  |
| 15 | Cloak of Flames (3475) | 6.4 |  |  |  | 6.4 | 9.8 | 3.4 | 6.5 | 6.6 | top |  |
| 16 | Fel Cape (279269) | 9.7 |  |  |  | 9.7 | 8.2 | 9.1 | 8.8 | 9.7 | top |  |
| 17 | Redoubt Cloak (18495) | 8.6 |  |  |  | 8.6 | 8.2 | 8.4 | 8.3 | 9.7 | top, guide |  |
| 18 | Deathguard's Cloak (20068) | 9.2 |  |  |  | 9.2 | 9.1 | 8.9 | 9.0 | 9.7 | top |  |
| 19 | Pale Moon Cloak (18734) | 8.9 |  |  |  | 8.9 | 9.7 | 7.5 | 8.4 | 9.0 | top |  |
| 20 | Arcanoweave Cloak (272411) | 6.2 |  |  |  | 6.2 | 9.6 | 3.4 | 6.4 | 6.5 | top |  |
| 21 | Predator's Shroud (287044) | 8.7 |  |  |  | 8.7 | 8.1 | 8.5 | 8.5 | 9.4 | top |  |
| 22 | Shadow Prowler's Cloak (22269) | 8.3 |  |  |  | 8.3 | 7.8 | 8.4 | 8.7 | 9.3 | top |  |
| 23 | Chromatic Cloak (18509) | 9.1 |  |  |  | 9.1 | 8.1 | 8.5 | 8.6 | 9.2 | top |  |
| 24 | Cloak of the Tidemistress (276737) | 8.0 |  |  |  | 8.0 | 9.0 | 6.3 | 7.4 | 8.2 | top |  |
| 25 | The Emperor's New Cape (11930) | 8.3 |  |  |  | 8.3 | 7.4 | 8.0 | 7.8 | 8.8 | top |  |
| 26 | Phantasmal Cloak (18689) | 8.4 |  |  |  | 8.4 | 8.1 | 8.0 | 7.8 | 8.5 | top |  |
| 27 | Bloodmoon Cloak (12967) | 8.1 |  |  |  | 8.1 | 7.3 | 7.6 | 7.4 | 8.5 | top |  |
| 28 | Cape of the Black Baron (13340) | 7.3 |  |  |  | 7.3 | 7.5 | 7.5 | 8.2 | 8.3 | top |  |
| 31 | Cloak of Warding (18413) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | 7.2 | 7.7 | guide |  |

## chest (36 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 32.0 |  |  |  | 32.0 | 40.8 | 25.2 | 34.4 | 34.6 | top |  |
| 2 | Grovekeeper Armor (280988) | 28.9 |  |  | 3.3 | 32.3 | 31.7 | 31.4 | 32.0 | 34.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Dreambound Husk (278429) | 30.3 |  |  |  | 30.3 | 30.6 | 29.6 | 30.9 | 33.1 | top |  |
| 4 | Tunic of the Restless (278449) | 29.7 |  |  |  | 29.7 | 33.1 | 25.6 | 30.5 | 31.7 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 30.6 |  |  |  | 30.6 | 32.6 | 27.0 | 30.9 | 32.1 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 28.8 |  |  |  | 28.8 | 31.5 | 25.6 | 29.5 | 30.9 | top |  |
| 7 | Grovekeeper Vest (281000) | 23.6 |  |  | 2.9 | 26.5 | 30.1 | 21.9 | 25.6 | 26.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Feralheart Armor (226804) | 27.5 |  |  | 0.7 | 28.2 | 27.3 | 27.4 | 27.6 | 29.8 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 27.2 |  |  | 1.1 | 28.3 | 27.8 | 27.6 | 28.3 | 29.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 25.4 |  |  |  | 25.4 | 27.9 | 22.8 | 27.5 | 27.7 | top |  |
| 11 | Feralheart Tunic (226795) | 24.1 |  |  | 0.7 | 24.8 | 23.8 | 24.1 | 24.8 | 25.8 | top |  |
| 12 | Shadowcraft Tunic (16721) | 22.3 |  |  | 0.9 | 23.2 | 25.2 | 20.8 | 24.1 | 24.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Timbermaw Tunic (252484) | 23.4 |  |  |  | 23.4 | 23.5 | 22.9 | 24.5 | 24.6 | top, guide |  |
| 14 | Songbird Blouse (13378) | 22.3 |  |  |  | 22.3 | 21.9 | 21.6 | 22.2 | 24.0 | top, guide |  |
| 15 | Robe of Withered Boughs (278236) | 15.6 |  |  |  | 15.6 | 21.8 | 9.6 | 15.4 | 16.2 | top |  |
| 16 | Tombstone Breastplate (13944) | 21.1 |  |  |  | 21.1 | 19.5 | 20.1 | 20.5 | 21.2 | top |  |
| 17 | Ghansurok Hide Tunic (275708) | 19.3 |  |  |  | 19.3 | 18.9 | 19.3 | 20.1 | 20.8 | top |  |
| 18 | Defias Enforcer's Chest (287020) | 19.4 |  |  |  | 19.4 | 19.2 | 19.1 | 20.0 | 20.7 | top, unvalued: set not in the sim |  |
| 19 | Cadaverous Armor (14637) | 18.3 |  |  | 1.7 | 20.0 | 20.5 | 19.3 | 20.1 | 20.5 | top |  |
| 20 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 19.5 |  |  |  | 19.5 | 18.8 | 18.8 | 19.2 | 20.3 | top |  |
| 20 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 19.4 |  |  |  | 19.4 | 19.0 | 18.5 | 18.8 | 20.3 | top |  |
| 20 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 19.1 |  |  |  | 19.1 | 18.2 | 18.7 | 19.2 | 20.2 | top |  |
| 21 | Supreme Breastplate of the Beast (15442, suffix 990594) | 19.5 |  |  |  | 19.5 | 18.8 | 18.8 | 19.2 | 20.3 | top |  |
| 21 | Supreme Breastplate of the Champion (15442, suffix 990595) | 19.4 |  |  |  | 19.4 | 19.0 | 18.5 | 18.8 | 20.3 | top |  |
| 21 | Supreme Breastplate of the Monkey (15442, suffix 638) | 19.1 |  |  |  | 19.1 | 18.2 | 18.7 | 19.2 | 20.2 | top |  |
| 25 | Robes of Dark Summons (280057) | 14.6 |  |  |  | 14.6 | 19.9 | 9.1 | 14.2 | 15.2 | top |  |
| 26 | Grovekeeper Chestguard (280974) | 19.7 |  |  | 0.0 | 19.7 | 19.0 | 18.7 | 18.6 | 19.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Nightbrace Tunic (12603) | 19.0 |  |  |  | 19.0 | 19.4 | 18.2 | 19.0 | 19.5 | top |  |
| 33 | Feralheart Embrace (226783) | 18.0 |  |  | 0.7 | 18.7 | 18.0 | 18.0 | 17.8 | 18.6 | set partner |  |
| 35 | Stormshroud Armor (15056) | 17.0 |  |  | 0.3 | 17.4 | 16.3 | 17.0 | 18.3 | 18.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 46 | Feralheart Vest (226776) | 16.5 |  |  | 0.7 | 17.1 | 16.8 | 16.4 | 16.3 | 17.0 | set partner |  |
| 54 | Wildheart Vest (16706) | 14.5 |  |  | 1.0 | 15.5 | 15.2 | 14.8 | 14.9 | 15.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Robe (16700) | 10.7 |  |  | 0.3 | 11.0 | 10.4 | 10.4 | 10.0 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 8.9 |  |  | 0.3 | 9.3 | 8.9 | 8.8 | 8.6 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 8.0 |  |  | 0.3 | 8.3 | 8.2 | 8.0 | 7.9 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 5.0 |  |  |  | 5.0 | 5.1 | 4.7 | 5.0 | 4.9 | unvalued: set not in the sim |  |

## wrist (32 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 17.1 |  |  |  | 17.1 | 21.5 | 12.8 | 17.8 | 18.6 | top, current |  |
| 2 | Astral Bindings (278300) | 17.1 |  |  |  | 17.1 | 18.5 | 15.3 | 16.6 | 18.1 | top |  |
| 3 | Stillwind's Bindings (278502) | 15.1 |  |  |  | 15.1 | 17.9 | 12.2 | 15.5 | 16.3 | top |  |
| 4 | Blackmist Armguards (12966) | 12.6 |  |  |  | 12.6 | 15.5 | 9.2 | 12.1 | 12.9 | top, guide |  |
| 5 | Forest Stalker's Bracers (19587) | 13.1 |  |  |  | 13.1 | 12.9 | 13.0 | 13.7 | 14.3 | top |  |
| 6 | Dreamsap Wristguards (278542) | 10.7 |  |  |  | 10.7 | 13.8 | 7.6 | 10.6 | 11.0 | top |  |
| 7 | Feralheart Wristguards (226796) | 12.1 |  |  | 0.7 | 12.8 | 12.3 | 12.4 | 12.5 | 13.6 | top, guide |  |
| 8 | Bands of the Abyss (278435) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | 12.8 | 13.4 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | 11.9 | 12.5 | top |  |
| 10 | Black Court Bindings (279047) | 9.0 |  |  |  | 9.0 | 11.8 | 5.9 | 8.7 | 9.4 | top |  |
| 11 | Feralheart Bands (226788) | 10.4 |  |  | 0.7 | 11.1 | 11.0 | 10.8 | 11.1 | 11.6 | top |  |
| 12 | Yeti Hide Bracers (19113) | 11.1 |  |  |  | 11.1 | 10.5 | 10.7 | 10.8 | 11.6 | top |  |
| 13 | Magistrate's Cuffs (18726) | 10.4 |  |  |  | 10.4 | 10.0 | 10.1 | 10.2 | 11.5 | top |  |
| 14 | Bracers of the Eclipse (18375) | 10.8 |  |  |  | 10.8 | 10.6 | 10.5 | 10.9 | 11.4 | top |  |
| 15 | Moonwake Bands (278210) | 8.5 |  |  |  | 8.5 | 11.3 | 5.4 | 8.2 | 8.8 | top |  |
| 16 | Wristguards of Renown (22204) | 10.6 |  |  |  | 10.6 | 10.3 | 10.4 | 10.7 | 11.3 | top |  |
| 17 | Shadowcraft Bracers (16710) | 9.3 |  |  | 0.9 | 10.2 | 9.9 | 10.3 | 10.7 | 11.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Malefic Bracers (18700) | 10.3 |  |  |  | 10.3 | 9.6 | 10.0 | 10.0 | 11.0 | top, guide |  |
| 19 | Deepfury Bracers (13120) | 9.1 |  |  |  | 9.1 | 9.0 | 9.2 | 9.7 | 10.0 | top |  |
| 20 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | 9.1 | 9.7 | top |  |
| 21 | Darkwater Bracers of the Monkey (10800, suffix 610) | 9.1 |  |  |  | 9.1 | 8.7 | 8.8 | 9.1 | 9.6 | top |  |
| 21 | Darkwater Bracers of the Monkey (10800, suffix 609) | 9.1 |  |  |  | 9.1 | 8.7 | 8.8 | 9.1 | 9.6 | top |  |
| 22 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 9.0 |  |  |  | 9.0 | 8.6 | 8.7 | 8.8 | 9.4 | top |  |
| 22 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 8.8 |  |  |  | 8.8 | 8.3 | 8.7 | 8.9 | 9.4 | top |  |
| 23 | Mighty Armsplints of the Beast (10147, suffix 990420) | 9.0 |  |  |  | 9.0 | 8.6 | 8.7 | 8.7 | 9.4 | top |  |
| 25 | Tattered Explorer's Cuffs (287039) | 9.2 |  |  |  | 9.2 | 8.8 | 8.6 | 8.6 | 9.2 | top |  |
| 45 | Feralheart Wraps (226775) | 7.1 |  |  | 0.7 | 7.7 | 7.5 | 7.4 | 7.4 | 7.7 | set partner |  |
| 46 | Feralheart Bindings (226782) | 7.1 |  |  | 0.7 | 7.7 | 7.5 | 7.4 | 7.4 | 7.7 | set partner |  |
| 55 | Wildheart Bracers (16714) | 5.4 |  |  | 1.0 | 6.3 | 6.6 | 6.1 | 6.4 | 6.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Bracers (16703) | 4.7 |  |  | 0.3 | 5.0 | 4.7 | 4.8 | 4.5 | 5.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Devout Bracers (16697) | 4.0 |  |  | 0.3 | 4.3 | 4.1 | 4.1 | 4.0 | 4.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Bindings (16683) | 3.8 |  |  | 0.3 | 4.1 | 4.0 | 3.9 | 3.8 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1173 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 27.7 |  |  |  | 27.7 | 31.9 | 24.5 | 28.2 | 29.3 | top |  |
| 2 | Gloves of Bitter Service (278464) | 25.1 |  |  |  | 25.1 | 30.6 | 20.3 | 25.3 | 27.0 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 23.7 |  |  | 3.3 | 27.1 | 29.1 | 24.8 | 26.6 | 28.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Grovekeeper Gauntlets (273897) | 20.2 |  |  | 3.3 | 23.5 | 25.2 | 21.6 | 23.1 | 24.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Songwood Grasps (278941) | 18.9 |  |  |  | 18.9 | 24.2 | 12.4 | 18.3 | 19.5 | top |  |
| 6 | Gloves of Stolen Divinity (280209) | 20.6 |  |  |  | 20.6 | 19.6 | 20.3 | 21.2 | 22.1 | top |  |
| 7 | Godhunter Grips (278390) | 20.3 |  |  |  | 20.3 | 21.6 | 18.5 | 20.7 | 21.7 | top |  |
| 8 | Raider Gloves (272099) | 18.8 |  |  |  | 18.8 | 18.2 | 18.7 | 19.4 | 20.5 | top |  |
| 9 | Grovekeeper Mitts (280997) | 18.1 |  |  | 1.1 | 19.2 | 18.8 | 18.8 | 19.2 | 20.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Grips (226802) | 17.2 |  |  | 0.7 | 17.9 | 17.9 | 17.8 | 18.9 | 20.2 | top, guide |  |
| 11 | Grovekeeper Mitts (273889) | 15.9 |  |  | 1.1 | 17.0 | 16.6 | 16.6 | 17.0 | 17.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Raider Gloves (272100) | 16.1 |  |  |  | 16.1 | 15.7 | 16.0 | 16.7 | 17.5 | top, guide |  |
| 13 | Vaelorian's Clutches (278264) | 15.9 |  |  |  | 15.9 | 15.7 | 15.7 | 16.3 | 17.0 | top |  |
| 14 | Quickdraw Gloves (18377) | 15.0 |  |  |  | 15.0 | 15.1 | 14.9 | 15.8 | 16.9 | top |  |
| 15 | Devilsaur Gauntlets (15063) | 13.3 |  |  | 3.2 | 16.5 | 15.7 | 15.8 | 16.0 | 16.6 | top |  |
| 16 | Timbermaw Brawlers (19049) | 15.2 |  |  |  | 15.2 | 15.2 | 14.8 | 15.5 | 16.1 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 14.8 |  |  |  | 14.8 | 14.3 | 14.4 | 15.0 | 16.1 | top |  |
| 18 | Grovekeeper Grips (281003) | 12.9 |  |  | 2.9 | 15.8 | 15.2 | 15.2 | 15.0 | 15.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 14.9 |  |  |  | 14.9 | 14.1 | 14.7 | 14.8 | 15.7 | top, guide |  |
| 19 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 14.9 |  |  |  | 14.9 | 14.1 | 14.7 | 14.9 | 15.8 | top |  |
| 20 | Stormshroud Gloves (21278) | 12.8 |  |  | 0.3 | 13.1 | 15.8 | 9.8 | 13.2 | 13.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 21 | Grovekeeper Handguards (280965) | 15.3 |  |  | 0.0 | 15.3 | 14.0 | 14.6 | 14.4 | 15.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Shadowcraft Gloves (16712) | 13.4 |  |  | 0.9 | 14.3 | 14.1 | 14.1 | 14.6 | 15.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Feralheart Fists (226793) | 13.7 |  |  | 0.7 | 14.3 | 14.2 | 14.1 | 14.5 | 15.1 | set partner |  |
| 25 | Cadaverous Gloves (14640) | 12.6 |  |  | 1.7 | 14.3 | 14.4 | 13.7 | 13.9 | 14.4 | top |  |
| 27 | Grovekeeper Grips (273885) | 11.3 |  |  | 2.9 | 14.2 | 13.7 | 13.7 | 13.5 | 14.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 32 | Grovekeeper Handguards (273893) | 13.8 |  |  | 0.0 | 13.8 | 12.5 | 13.1 | 13.0 | 13.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Dreadmist Wraps (16705) | 9.6 |  |  | 0.3 | 10.0 | 12.7 | 6.7 | 9.4 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Feralheart Hands (226777) | 9.7 |  |  | 0.7 | 10.4 | 10.1 | 10.0 | 9.9 | 10.4 | set partner |  |
| 63 | Feralheart Gauntlets (226784) | 9.4 |  |  | 0.7 | 10.1 | 9.8 | 9.6 | 9.6 | 10.0 | set partner |  |
| 92 | Wildheart Gloves (16717) | 6.8 |  |  | 1.0 | 7.7 | 8.0 | 7.5 | 7.8 | 7.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Magister's Gloves (16684) | 5.3 |  |  | 0.3 | 5.7 | 5.4 | 5.4 | 5.3 | 5.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Gloves (16692) | 5.3 |  |  | 0.3 | 5.6 | 5.4 | 5.4 | 5.3 | 5.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 21.7 |  |  |  | 21.7 | 21.5 | 21.9 | 23.1 | 25.2 | top, current |  |
| 2 | Lover's Guile (278965) | 21.4 |  |  |  | 21.4 | 24.8 | 17.7 | 21.9 | 23.1 | top |  |
| 3 | Moonsplitter Cord (278308) | 17.8 |  |  |  | 17.8 | 20.4 | 15.2 | 19.2 | 19.5 | top |  |
| 4 | Winterhide Cinch (278616) | 19.0 |  |  |  | 19.0 | 19.8 | 16.9 | 18.3 | 19.0 | top |  |
| 5 | Wildkeeper's Cord (278204) | 15.1 |  |  |  | 15.1 | 19.6 | 10.4 | 14.7 | 15.5 | top |  |
| 6 | Feralheart Waistguard (226797) | 16.6 |  |  | 0.7 | 17.3 | 16.9 | 16.9 | 17.3 | 18.9 | top, guide |  |
| 7 | Shifter's Belt (272396) | 16.4 |  |  |  | 16.4 | 16.1 | 16.4 | 17.2 | 18.0 | top, guide |  |
| 8 | Feralheart Girdle (226789) | 15.0 |  |  | 0.7 | 15.7 | 17.8 | 13.4 | 15.8 | 16.5 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 13.7 |  |  |  | 13.7 | 13.5 | 13.6 | 14.1 | 15.6 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 14.6 |  |  |  | 14.6 | 13.6 | 14.3 | 14.2 | 15.3 | top, guide |  |
| 11 | Might of the Timbermaw (19044) | 14.3 |  |  |  | 14.3 | 14.3 | 14.0 | 14.6 | 15.3 | top |  |
| 12 | Vosh'gajin's Strand (13962) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | 14.4 | 15.0 | top |  |
| 13 | Defiler's Leather Girdle (20190) | 13.9 |  |  | 0.8 | 14.7 | 14.0 | 14.2 | 14.3 | 14.8 | top |  |
| 14 | Cadaverous Belt (14636) | 12.6 |  |  | 1.7 | 14.3 | 14.3 | 13.8 | 14.2 | 14.8 | top |  |
| 15 | Nagmara's Whipping Belt (11866) | 13.1 |  |  |  | 13.1 | 13.0 | 12.7 | 13.0 | 14.5 | top |  |
| 16 | Serpentine Sash (13118) | 13.6 |  |  |  | 13.6 | 13.1 | 13.3 | 13.6 | 14.5 | top |  |
| 17 | Shadowcraft Belt (16713) | 12.6 |  |  | 0.9 | 13.5 | 13.3 | 13.4 | 13.8 | 14.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Frostbite Girdle (14502) | 13.5 |  |  |  | 13.5 | 12.8 | 13.2 | 13.5 | 14.4 | top |  |
| 19 | Girdle of Beastial Fury (11686) | 13.3 |  |  |  | 13.3 | 13.6 | 12.8 | 13.2 | 14.3 | top |  |
| 20 | Belt of the Trickster (22325) | 12.9 |  |  |  | 12.9 | 12.4 | 13.0 | 13.6 | 14.2 | top |  |
| 21 | Frostwolf Leather Belt (19089) | 13.5 |  |  |  | 13.5 | 13.0 | 13.0 | 13.3 | 14.2 | top |  |
| 22 | Cloudrunner Girdle (13252) | 12.9 |  |  |  | 12.9 | 13.0 | 12.9 | 13.5 | 13.7 | top, guide |  |
| 23 | Webwoven Sash (278659) | 10.9 |  |  |  | 10.9 | 13.6 | 7.7 | 10.3 | 11.2 | top |  |
| 24 | Hivethrasher's Girdle (275614) | 12.6 |  |  |  | 12.6 | 11.6 | 12.0 | 11.8 | 13.0 | guide |  |
| 28 | Feralheart Sash (226772) | 11.6 |  |  | 0.7 | 12.3 | 11.3 | 11.8 | 11.8 | 12.3 | set partner |  |
| 31 | Defiler's Lizardhide Girdle (20171) | 11.6 |  |  | 0.5 | 12.1 | 11.1 | 11.7 | 11.7 | 12.1 | set partner |  |
| 52 | Feralheart Cord (226780) | 9.5 |  |  | 0.7 | 10.2 | 9.8 | 9.7 | 9.6 | 10.1 | set partner |  |
| 61 | Wildheart Belt (16716) | 8.2 |  |  | 1.0 | 9.1 | 8.9 | 8.8 | 8.7 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Belt (16702) | 5.5 |  |  | 0.3 | 5.8 | 5.5 | 5.6 | 5.3 | 5.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 4.5 |  |  | 0.3 | 4.8 | 4.8 | 4.7 | 4.6 | 4.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Belt (16696) | 4.0 |  |  | 0.3 | 4.3 | 4.3 | 4.2 | 4.1 | 4.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (36 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 28.1 |  |  | 3.3 | 31.4 | 31.0 | 30.8 | 31.6 | 33.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 30.8 |  |  |  | 30.8 | 32.3 | 28.8 | 30.9 | 33.2 | top, guide |  |
| 3 | Dusksong Dungarees (278294) | 31.0 |  |  |  | 31.0 | 31.6 | 28.9 | 31.3 | 32.5 | top |  |
| 4 | Leggings of the White Summit (278319) | 28.4 |  |  |  | 28.4 | 31.2 | 23.3 | 27.2 | 28.9 | top |  |
| 5 | Nightsaber Leggings (279488) | 27.7 |  |  |  | 27.7 | 29.6 | 24.5 | 27.9 | 29.6 | top |  |
| 6 | Grovekeeper Leggings (273896) | 24.1 |  |  | 3.3 | 27.4 | 27.1 | 26.9 | 27.6 | 29.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Leggings of Forgotten Duty (278248) | 27.0 |  |  |  | 27.0 | 28.1 | 25.5 | 26.8 | 29.3 | top |  |
| 8 | Outrider's Leather Pants (22740) | 26.9 |  |  |  | 26.9 | 24.7 | 26.5 | 26.9 | 28.6 | top |  |
| 9 | Feralheart Legguards (226799) | 24.8 |  |  | 0.7 | 25.5 | 24.8 | 24.7 | 25.0 | 27.5 | top, guide |  |
| 10 | Grovekeeper Kilt (280995) | 24.4 |  |  | 1.1 | 25.5 | 25.0 | 24.7 | 25.2 | 26.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Outrider's Lizardhide Pants (22741) | 23.4 |  |  |  | 23.4 | 22.9 | 22.6 | 22.8 | 24.1 | top, guide |  |
| 12 | Plaguehound Leggings (18736) | 21.3 |  |  |  | 21.3 | 24.1 | 18.6 | 22.5 | 23.2 | top |  |
| 13 | Blademaster Leggings (12963) | 20.1 |  |  |  | 20.1 | 23.5 | 17.2 | 22.1 | 21.7 | top |  |
| 14 | Grovekeeper Kilt (273888) | 21.3 |  |  | 1.1 | 22.4 | 22.0 | 21.8 | 22.1 | 23.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Warstrife Leggings (11821) | 20.8 |  |  |  | 20.8 | 20.4 | 20.4 | 21.4 | 23.0 | top, guide |  |
| 16 | Dreadspun Legwraps (278934) | 19.3 |  |  |  | 19.3 | 22.7 | 14.1 | 18.4 | 19.7 | top |  |
| 17 | Devilsaur Leggings (15062) | 18.2 |  |  | 3.2 | 21.4 | 20.6 | 20.4 | 20.8 | 21.5 | top |  |
| 18 | Warbear Woolies (15065) | 20.1 |  |  |  | 20.1 | 20.1 | 19.6 | 20.5 | 21.3 | top, guide |  |
| 19 | Leggings of Freedom and Sorrow (270115) | 18.9 |  |  |  | 18.9 | 18.4 | 18.8 | 19.4 | 21.1 | top |  |
| 20 | Grovekeeper Trousers (281001) | 18.0 |  |  | 2.9 | 20.9 | 20.1 | 20.1 | 19.8 | 20.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Wildweave Pants (278389) | 15.9 |  |  |  | 15.9 | 20.5 | 10.8 | 15.2 | 16.5 | top |  |
| 22 | Shadowcraft Pants (16709) | 18.1 |  |  | 0.9 | 19.0 | 18.4 | 19.0 | 19.7 | 20.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Cadaverous Leggings (14638) | 18.3 |  |  | 1.7 | 20.0 | 19.9 | 19.2 | 19.6 | 20.5 | top |  |
| 24 | Feralheart Trousers (226791) | 18.9 |  |  | 0.7 | 19.6 | 19.3 | 18.9 | 19.3 | 20.2 | top |  |
| 25 | Cabochon-Stitched Leggings (278663) | 19.9 |  |  |  | 19.9 | 18.0 | 18.7 | 18.7 | 19.8 | top |  |
| 26 | Defias Enforcer's Legguards (276746) | 16.1 |  |  |  | 16.1 | 19.5 | 13.4 | 17.4 | 17.6 | unvalued: set not in the sim |  |
| 30 | Grovekeeper Trousers (273884) | 15.6 |  |  | 2.9 | 18.5 | 17.8 | 17.7 | 17.5 | 18.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Grovekeeper Legguards (280971) | 17.9 |  |  | 0.0 | 17.9 | 17.2 | 17.1 | 16.8 | 17.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Stormshroud Pants (15057) | 15.4 |  |  | 0.3 | 15.7 | 14.6 | 15.4 | 16.7 | 16.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 47 | Wildheart Kilt (16719) | 14.9 |  |  | 1.0 | 15.9 | 15.8 | 15.2 | 15.3 | 15.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Grovekeeper Legguards (273892) | 15.5 |  |  | 0.0 | 15.5 | 14.9 | 14.7 | 14.5 | 15.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 63 | Feralheart Pants (226787) | 14.0 |  |  | 0.7 | 14.7 | 14.2 | 14.0 | 14.0 | 14.6 | set partner |  |
| 68 | Feralheart Kilt (226779) | 13.6 |  |  | 0.7 | 14.3 | 13.9 | 13.7 | 13.8 | 14.3 | set partner |  |
| 74 | Magister's Leggings (16687) | 10.7 |  |  | 0.3 | 11.0 | 13.6 | 8.1 | 10.6 | 11.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Leggings (16699) | 8.6 |  |  | 0.3 | 8.9 | 8.4 | 8.5 | 8.2 | 8.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Skirt (16694) | 7.8 |  |  | 0.3 | 8.2 | 7.8 | 7.8 | 7.6 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 22.1 |  |  | 3.3 | 25.4 | 27.9 | 22.4 | 25.0 | 26.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 24.2 |  |  |  | 24.2 | 27.7 | 19.9 | 23.7 | 25.9 | top |  |
| 3 | Summitrider Footpads (278274) | 19.7 |  |  |  | 19.7 | 25.3 | 13.6 | 19.1 | 20.2 | top |  |
| 4 | Grovekeeper Treads (273899) | 19.3 |  |  | 3.3 | 22.7 | 24.8 | 20.0 | 22.3 | 24.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Stillwater Striders (278930) | 20.8 |  |  |  | 20.8 | 19.3 | 20.7 | 21.4 | 22.4 | top |  |
| 6 | Grovekeeper Stompers (281002) | 16.5 |  |  | 2.9 | 19.4 | 22.2 | 16.0 | 18.8 | 19.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Grovekeeper Sandals (280996) | 19.6 |  |  | 1.1 | 20.7 | 20.3 | 20.4 | 21.0 | 22.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 20.5 |  |  |  | 20.5 | 18.9 | 20.2 | 20.6 | 21.8 | top |  |
| 9 | Drudge Boots (21532) | 20.7 |  |  |  | 20.7 | 20.1 | 20.3 | 20.6 | 21.8 | top |  |
| 10 | Grovewalker Treads (278211) | 17.6 |  |  |  | 17.6 | 21.1 | 14.8 | 18.8 | 19.0 | top |  |
| 11 | Boots of Hidden Tracks (278503) | 18.9 |  |  |  | 18.9 | 18.3 | 19.0 | 19.9 | 20.6 | top |  |
| 12 | Feralheart Treads (226803) | 18.7 |  |  | 0.7 | 19.3 | 18.5 | 18.5 | 18.6 | 20.3 | top, guide |  |
| 13 | Grovekeeper Stompers (273887) | 14.6 |  |  | 2.9 | 17.5 | 20.0 | 14.4 | 17.0 | 17.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Grovekeeper Sandals (273891) | 17.1 |  |  | 1.1 | 18.2 | 17.8 | 17.9 | 18.4 | 19.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Boots of Ferocity (22472) | 16.3 |  |  |  | 16.3 | 16.2 | 15.9 | 16.5 | 17.8 | top, guide |  |
| 16 | Defiler's Leather Boots (20186) | 16.1 |  |  | 0.8 | 16.9 | 16.3 | 16.6 | 16.7 | 17.7 | top |  |
| 17 | Ash Covered Boots (18716) | 15.7 |  |  |  | 15.7 | 15.4 | 15.8 | 16.8 | 17.6 | top, guide |  |
| 18 | Shadowcraft Boots (16711) | 14.8 |  |  | 0.9 | 15.7 | 16.3 | 14.9 | 16.4 | 17.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Dawn Treaders (19052) | 15.9 |  |  |  | 15.9 | 15.3 | 15.5 | 15.8 | 16.8 | top |  |
| 20 | Feralheart Walkers (226794) | 15.4 |  |  | 0.7 | 16.1 | 15.9 | 15.7 | 16.1 | 16.8 | top |  |
| 21 | Dunestalker's Boots (20715) | 15.5 |  |  |  | 15.5 | 15.2 | 15.3 | 16.0 | 16.6 | top |  |
| 22 | Cadaverous Walkers (14641) | 14.7 |  |  | 1.7 | 16.4 | 15.7 | 15.6 | 15.4 | 16.5 | top, guide |  |
| 23 | Defiler's Lizardhide Boots (20167) | 15.3 |  |  | 0.5 | 15.8 | 15.3 | 15.4 | 15.4 | 16.3 | top |  |
| 43 | Grovekeeper Boots (280967) | 13.4 |  |  | 0.0 | 13.4 | 12.9 | 12.7 | 12.6 | 13.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 53 | Defias Enforcer's Prowlers (287021) | 12.6 |  |  |  | 12.6 | 12.2 | 11.8 | 11.8 | 12.6 | unvalued: set not in the sim |  |
| 61 | Grovekeeper Boots (273895) | 11.8 |  |  | 0.0 | 11.8 | 11.4 | 11.2 | 11.1 | 11.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 63 | Feralheart Galoshes (226774) | 11.0 |  |  | 0.7 | 11.7 | 11.4 | 11.2 | 11.2 | 11.6 | set partner |  |
| 65 | Feralheart Sandals (226781) | 10.9 |  |  | 0.7 | 11.5 | 11.2 | 11.0 | 11.1 | 11.4 | set partner |  |
| 71 | Wildheart Boots (16715) | 9.8 |  |  | 1.0 | 10.8 | 10.5 | 10.3 | 10.4 | 10.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Sandals (16704) | 7.9 |  |  | 0.3 | 8.2 | 7.5 | 7.8 | 7.4 | 8.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Sandals (16691) | 5.9 |  |  | 0.3 | 6.3 | 6.0 | 6.0 | 5.8 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Magister's Boots (16682) | 5.5 |  |  | 0.3 | 5.8 | 5.6 | 5.6 | 5.5 | 5.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Stormcloth Boots (10039) | 5.4 |  |  |  | 5.4 | 4.9 | 5.1 | 4.9 | 5.4 | unvalued: set not in the sim |  |

## finger (35 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 10.4 |  |  |  | 10.4 | 15.9 | 6.1 | 11.3 | 11.8 | top |  |
| 2 | Gloomrunner's Ring (278426) | 10.5 |  |  |  | 10.5 | 14.7 | 6.3 | 10.7 | 11.8 | top, current |  |
| 3 | Band of the Better Half (284716) | 10.3 |  |  |  | 10.3 | 12.6 | 8.3 | 9.8 | 10.5 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 11.0 |  |  |  | 11.0 | 12.4 | 9.5 | 10.6 | 12.3 | top, guide |  |
| 5 | Ring of Root and Star (278506) | 10.6 |  |  |  | 10.6 | 12.4 | 8.8 | 10.1 | 11.3 | top |  |
| 6 | The Uncertain Circle (278945) | 10.8 |  |  |  | 10.8 | 11.9 | 9.8 | 11.2 | 12.1 | top |  |
| 7 | Watcher's Signet of Vigilance (275980) | 10.6 |  |  |  | 10.6 | 12.1 | 9.0 | 10.2 | 11.8 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 8.9 |  |  |  | 8.9 | 11.8 | 5.6 | 8.3 | 9.4 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 9.8 |  |  |  | 9.8 | 11.3 | 8.3 | 9.5 | 10.9 | top |  |
| 10 | Watcher's Signet of Ferocity (275976) | 8.4 |  |  |  | 8.4 | 11.3 | 5.2 | 7.8 | 8.8 | top |  |
| 11 | Don Julio's Band (19325) | 9.1 |  |  |  | 9.1 | 11.3 | 5.9 | 8.7 | 9.6 | top, guide |  |
| 12 | Ring of Last Light (278311) | 9.4 |  |  |  | 9.4 | 11.0 | 6.7 | 8.9 | 9.8 | top |  |
| 13 | Cutthroat's Signet (272408) | 7.9 |  |  |  | 7.9 | 10.7 | 5.3 | 8.4 | 9.1 | top, guide |  |
| 14 | Nordrassil's Ward (279518) | 9.3 |  |  |  | 9.3 | 8.7 | 9.0 | 8.7 | 10.6 | top, current |  |
| 15 | Tracker's Signet of Ferocity (275972) | 7.5 |  |  |  | 7.5 | 10.4 | 4.3 | 7.0 | 7.9 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 8.5 |  |  |  | 8.5 | 10.2 | 7.1 | 8.4 | 9.4 | top |  |
| 17 | Band of the Bound Wyrm (278395) | 6.2 |  |  |  | 6.2 | 10.0 | 2.3 | 5.9 | 6.6 | top |  |
| 18 | Initiate's Signet of Ferocity (275968) | 7.0 |  |  |  | 7.0 | 9.9 | 3.8 | 6.6 | 7.3 | top |  |
| 19 | Signet of Darkhallow (278981) | 6.2 |  |  |  | 6.2 | 9.8 | 2.7 | 5.9 | 6.6 | top |  |
| 20 | Venomvessel Ring (280015) | 6.1 |  |  |  | 6.1 | 9.2 | 2.8 | 5.7 | 6.5 | top |  |
| 21 | Blackstone Ring (17713) | 6.0 |  |  |  | 6.0 | 9.2 | 3.0 | 5.8 | 6.4 | top |  |
| 25 | Basaltus' Seal (278269) | 6.8 |  |  |  | 6.8 | 6.5 | 6.6 | 6.4 | 7.9 | top |  |
| 26 | Ring of Awareness (272409) | 6.4 |  |  |  | 6.4 | 6.4 | 6.3 | 6.5 | 7.9 | top, guide |  |
| 27 | Myrmidon's Signet (2246) | 7.2 |  |  |  | 7.2 | 6.6 | 6.9 | 6.7 | 7.9 | top |  |
| 28 | Band of the Steadfast Hero (22331) | 6.1 |  |  |  | 6.1 | 5.9 | 5.9 | 5.9 | 7.3 | top, guide |  |
| 29 | Legionnaire's Band (19510) | 6.0 |  |  |  | 6.0 | 5.8 | 6.0 | 6.2 | 6.9 | top |  |
| 30 | Ezra's Seal of Authenticity (276396) | 5.9 |  |  |  | 5.9 | 5.7 | 5.8 | 5.9 | 6.8 | top |  |
| 34 | Nighthunt Signet (278547) | 5.8 |  |  |  | 5.8 | 5.4 | 5.7 | 5.7 | 6.5 | top |  |
| 35 | Naglering (11669) | 4.9 | 0.8 |  |  | 5.6 | 5.2 | 5.6 | 5.4 | 6.5 | guide |  |
| 36 | Band of Flesh (13373) | 6.0 |  |  |  | 6.0 | 5.3 | 5.7 | 5.3 | 6.3 | top, guide |  |
| 40 | Ouroboros Ring (260216) | 5.8 |  |  |  | 5.8 | 5.1 | 5.5 | 5.0 | 5.9 | guide |  |
| 45 | Ring of Demonic Potency (18315) | 4.5 |  |  |  | 4.5 | 4.3 | 4.5 | 4.5 | 5.7 | guide |  |
| 63 | Thrall's Resolve (12544) | 4.9 |  |  |  | 4.9 | 4.5 | 4.9 | 4.4 | 5.0 | guide |  |
| 74 | Ring of Protection (15855) | 4.5 |  |  |  | 4.5 | 3.8 | 4.4 | 3.9 | 4.5 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 28.0 |  |  | 28.0 | 28.0 | 28.0 | 28.0 | 28.0 | top, current | yes |
| 2 | Infernal Lasso (219345) | 0.1 | 17.7 |  |  | 17.8 | 17.8 | 17.8 | 17.8 | 17.8 | top |  |
| 3 | Everlook Pathcarver (274759) | 0.4 | 17.0 |  |  | 17.4 | 17.5 | 17.5 | 17.4 | 17.4 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 17.4 |  |  | 17.4 | 17.4 | 17.4 | 17.4 | 17.4 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 4.7 | 5.8 |  |  | 10.5 | 12.8 | 9.0 | 10.6 | 10.5 | top, guide |  |
| 6 | Smokey's Lighter (13171) | 0.0 | 11.8 |  |  | 11.8 | 11.8 | 11.8 | 11.8 | 11.8 | top |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 10.5 |  |  | 10.5 | 10.5 | 10.5 | 10.5 | 10.5 | top, current | yes |
| 8 | Blackhand's Breadth (13965) | 2.6 | 6.6 |  |  | 9.2 | 8.4 | 9.1 | 9.1 | 9.3 | top |  |
| 9 | Golden Banana (270226) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 10 | Prism of Duality (278304) | 3.8 |  |  |  | 3.8 | 7.7 | 0.4 | 3.9 | 4.1 | top |  |
| 11 | Eye of the Beast (13968) | 2.6 | 4.6 |  |  | 7.2 | 6.4 | 7.1 | 7.1 | 7.2 | top |  |
| 12 | Seed of Eternity (278208) | 5.4 |  |  |  | 5.4 | 5.3 | 5.5 | 5.6 | 7.0 | top |  |
| 13 | Smolderweb's Eye (13213) | 3.3 |  |  |  | 3.3 | 6.6 | 0.4 | 3.4 | 3.5 | top |  |
| 14 | Weakness Analyzer (272438) | 0.1 | 6.1 |  |  | 6.3 | 6.2 | 6.3 | 6.3 | 6.3 | top |  |
| 15 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | top, guide |  |
| 16 | Defender's Grip Stabilizer (272440) | 4.0 |  |  |  | 4.0 | 4.4 | 4.3 | 4.8 | 6.0 | top, guide |  |
| 17 | The Hanging Thread (278939) | 5.8 |  |  |  | 5.8 | 5.7 | 5.3 | 5.2 | 5.9 | top |  |
| 18 | Rune of the Guard Captain (19120) | 3.2 |  |  |  | 3.2 | 5.6 | 1.2 | 3.3 | 3.4 | top |  |
| 19 | Heart of Wyrmthalak (22321) | 0.0 | 5.3 |  |  | 5.3 | 5.4 | 5.3 | 5.3 | 5.4 | top, guide |  |
| 20 | Linken's Boomerang (11905) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | top |  |
| 21 | Hand of Justice (11815) | 0.8 | 3.7 |  |  | 4.5 | 4.7 | 4.5 | 4.5 | 4.6 | top, guide |  |
| 22 | Frostwolf Insignia Rank 6 (17909) | 2.8 |  |  |  | 2.8 | 3.2 | 3.3 | 4.6 | 4.2 | top, guide: unmodelled use |  |
| 23 | Flamebreak Talisman (280071) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.6 | top |  |
| 24 | Second Wind (11819) | 0.0 | 4.0 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top |  |
| 26 | The Lion Horn of Stormwind (14557) | 2.4 |  |  |  | 2.4 | 2.7 | 2.6 | 3.0 | 3.7 | guide |  |
| 27 | Cannonball Runner (13382) | 1.6 |  |  |  | 1.6 | 3.2 | 0.2 | 1.6 | 1.7 | guide: unmodelled use |  |
| 31 | Defiler's Talisman (20072) | 2.9 |  |  |  | 2.9 | 2.3 | 2.6 | 2.2 | 3.0 | guide: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 2.4 |  |  |  | 2.4 | 1.9 | 2.2 | 1.9 | 2.5 | unvalued: unmodelled use |  |
| 40 | Mark of Tyranny (13966) | 1.4 |  |  |  | 1.4 | 1.6 | 1.7 | 2.3 | 2.1 | guide |  |
| 41 | Frostwolf Insignia Rank 3 (17906) | 1.4 |  |  |  | 1.4 | 1.6 | 1.7 | 2.3 | 2.1 | unvalued: unmodelled use |  |
| 42 | Frostwolf Insignia Rank 4 (17907) | 1.4 |  |  |  | 1.4 | 1.6 | 1.7 | 2.3 | 2.1 | unvalued: unmodelled use |  |
| 43 | Frostwolf Insignia Rank 5 (17908) | 1.4 |  |  |  | 1.4 | 1.6 | 1.7 | 2.3 | 2.1 | unvalued: unmodelled use |  |
| 44 | Arena Grand Master (19024) | 1.4 |  |  |  | 1.4 | 1.6 | 1.7 | 2.3 | 2.1 | unvalued: unmodelled use |  |
| 47 | Force of Will (11810) | 1.2 | 0.2 |  |  | 1.4 | 1.5 | 1.5 | 1.6 | 2.0 | guide |  |
| 49 | Ultra-Flash Shadow Reflector (18639) | 1.7 |  |  |  | 1.7 | 1.9 | 1.4 | 1.7 | 1.6 | unvalued: unmodelled use |  |
| 52 | Bolt's Charged Eyeball (280032) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | guide |  |
| 53 | Vigilance Charm (18370) | 1.6 |  |  |  | 1.6 | 1.8 | 1.5 | 1.6 | 1.6 | guide |  |
| 57 | Mark of the Chosen (17774) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | guide |  |
| 58 | Smoking Heart of the Mountain (11811) | 0.7 |  |  |  | 0.7 | 0.9 | 0.7 | 0.7 | 0.8 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.3 | 0.3 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 74 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 76 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 83 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 84 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (57 of 891 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 3.5 | 37.5 |  |  | 41.0 | 41.3 | 41.0 | 41.3 | 41.5 | top, top two-hand, guide |  |
| 2 | Worldspine Maul (278427) | 13.9 |  |  |  | 13.9 | 11.9 | 12.9 | 12.2 | 14.4 | top, top two-hand, current |  |
| 3 | Ancient Verdict (278991) | 12.7 |  |  |  | 12.7 | 12.0 | 12.1 | 11.6 | 14.1 | top, top two-hand |  |
| 4 | Sorlandris, Branch of a Thousand Shapes (278477) | 12.3 |  |  |  | 12.3 | 11.7 | 12.4 | 12.6 | 14.1 | top, top two-hand |  |
| 5 | Soulrip Staff (278229) | 12.7 |  |  |  | 12.7 | 9.7 | 12.2 | 11.2 | 13.3 | top, top two-hand |  |
| 6 | Impervious Giant (11921) | 11.8 |  |  |  | 11.8 | 13.0 | 8.5 | 10.9 | 12.3 | top, top two-hand, guide |  |
| 7 | Enchanted Battlehammer (12776) | 6.5 |  |  |  | 6.5 | 13.0 | 0.7 | 6.7 | 6.9 | top, top two-hand |  |
| 8 | Abysswalker Greathammer (280206) | 10.2 | 2.2 |  |  | 12.4 | 11.7 | 11.6 | 11.1 | 12.8 | top, top two-hand |  |
| 9 | Ironbark Staff (20220) | 12.0 |  |  |  | 12.0 | 9.4 | 11.8 | 11.0 | 12.6 | top, top two-hand |  |
| 10 | Unyielding Maul (18531) | 10.7 |  |  |  | 10.7 | 10.0 | 10.8 | 10.3 | 12.5 | top, top two-hand, guide |  |
| 11 | The Unstoppable Force (19323) | 12.1 |  |  |  | 12.1 | 10.1 | 11.3 | 11.1 | 12.4 | top, top two-hand, guide: unmodelled chance on hit |  |
| 12 | Ironfoe (11684) | 0.0 | 11.7 |  |  | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | top, top one-hand |  |
| 13 | Stormwraith's Talon (278220) | 9.9 |  |  |  | 9.9 | 11.1 | 8.2 | 9.6 | 10.3 | top, top one-hand |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 8.8 |  |  |  | 8.8 | 11.0 | 5.8 | 7.9 | 9.4 | top, top two-hand |  |
| 15 | Secare'alas, Edge of Shattering Skies (278461) | 6.0 | 1.0 |  |  | 7.1 | 10.9 | 3.2 | 6.8 | 7.5 | top one-hand, top |  |
| 16 | Parallax (278671) | 10.2 |  |  |  | 10.2 | 7.5 | 8.8 | 8.1 | 10.9 | top |  |
| 17 | Pylon Poker (287046) | 7.0 |  |  |  | 7.0 | 10.9 | 4.0 | 7.2 | 7.5 | top, top two-hand |  |
| 18 | Hammer of Thundering Hooves (280018) | 10.4 |  |  |  | 10.4 | 9.3 | 9.7 | 9.5 | 10.8 | top |  |
| 19 | Gallowsbough (278664) | 10.1 |  |  |  | 10.1 | 7.9 | 9.7 | 8.9 | 10.6 | top, top two-hand |  |
| 20 | Greenhammer (279261) | 7.7 |  |  |  | 7.7 | 10.3 | 4.8 | 7.6 | 8.5 | top one-hand, top, guide |  |
| 21 | Staff of Sorrow (280082) | 5.2 |  |  |  | 5.2 | 10.2 | 1.2 | 5.5 | 5.9 | top, top two-hand |  |
| 22 | Fierce Mauler of the Beast (15266, suffix 990574) | 8.5 |  |  |  | 8.5 | 7.6 | 8.2 | 8.0 | 9.3 | top |  |
| 22 | Fierce Mauler of the Champion (15266, suffix 990575) | 8.3 |  |  |  | 8.3 | 7.8 | 8.0 | 7.7 | 9.5 | top |  |
| 22 | Fierce Mauler of the Monkey (15266, suffix 635) | 8.0 |  |  |  | 8.0 | 7.0 | 8.1 | 8.0 | 9.2 | top |  |
| 23 | Brutehammer of the Beast (15267, suffix 990574) | 8.5 |  |  |  | 8.5 | 7.6 | 8.2 | 8.0 | 9.3 | top |  |
| 23 | Brutehammer of the Champion (15267, suffix 990575) | 8.3 |  |  |  | 8.3 | 7.8 | 8.0 | 7.7 | 9.5 | top |  |
| 23 | Brutehammer of the Monkey (15267, suffix 635) | 8.0 |  |  |  | 8.0 | 7.0 | 8.1 | 8.0 | 9.2 | top |  |
| 24 | Dream's Divide (279513) | 6.5 |  |  |  | 6.5 | 9.1 | 3.7 | 6.2 | 7.2 | top one-hand, top |  |
| 25 | Headmaster's Charge (13937) | 7.9 | 0.7 |  |  | 8.6 | 6.9 | 8.2 | 7.1 | 9.1 | top |  |
| 26 | Solstice Staff of the Beast (15278, suffix 990542) | 8.1 |  |  |  | 8.1 | 7.2 | 7.9 | 7.6 | 8.9 | top |  |
| 27 | Hand of the Zealous (276397) | 8.4 |  |  |  | 8.4 | 6.5 | 8.1 | 7.3 | 8.9 | top |  |
| 28 | Bandalar's Grasp (278209) | 5.7 |  |  |  | 5.7 | 8.8 | 2.7 | 5.7 | 6.4 | top one-hand |  |
| 29 | Mastersmith's Hammer (18048) | 6.1 |  |  |  | 6.1 | 8.7 | 3.2 | 5.8 | 6.7 | top one-hand |  |
| 33 | Alcaz Willcrusher (276732) | 7.1 |  |  |  | 7.1 | 6.9 | 7.1 | 8.0 | 8.0 | top |  |
| 35 | Shadowblade (2163) | 4.2 | 0.5 |  |  | 4.7 | 7.9 | 2.0 | 5.1 | 5.2 | top one-hand |  |
| 47 | Felstriker (12590) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | 6.7 | 6.7 | top one-hand |  |
| 48 | Swiftstrike Cudgel (11964) | 3.5 |  |  |  | 3.5 | 6.1 | 1.4 | 3.9 | 4.1 | top one-hand |  |
| 50 | Mindfang (20214) | 5.7 |  |  |  | 5.7 | 4.3 | 5.7 | 5.3 | 6.1 | top one-hand |  |
| 55 | Spire of the Stoneshaper (12532) | 5.3 |  |  |  | 5.3 | 4.3 | 5.1 | 4.3 | 5.7 | unvalued: unmodelled use |  |
| 60 | Lightcrest Hammer (276419) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | top one-hand |  |
| 64 | Edge of Obsession (278670) | 4.3 |  |  |  | 4.3 | 3.9 | 4.5 | 4.7 | 5.2 | top one-hand |  |
| 69 | Scarlet Kris (5267) | 4.5 |  |  |  | 4.5 | 3.9 | 4.5 | 4.4 | 5.1 | top one-hand |  |
| 70 | Tunnelweb Pincer (280085) | 4.5 |  |  |  | 4.5 | 3.7 | 4.4 | 4.4 | 5.0 | top one-hand |  |
| 71 | Grove Subjugator's Blade (287034) | 4.6 |  |  |  | 4.6 | 3.4 | 4.5 | 4.3 | 4.9 | top one-hand |  |
| 120 | Enchanted Azsharite Felbane Staff (10698) | 2.8 |  |  |  | 2.8 | 3.2 | 2.6 | 2.8 | 2.9 | unvalued: unmodelled use |  |
| 139 | Fist of Stone (17733) | 2.6 |  |  |  | 2.6 | 2.1 | 2.4 | 2.1 | 2.7 | unvalued: unmodelled chance on hit |  |
| 141 | Hammer of the Titans (12796) | 2.3 |  |  |  | 2.3 | 2.7 | 2.2 | 2.4 | 2.5 | unvalued: unmodelled chance on hit |  |
| 158 | Eskhandar's Right Claw (18203) | 0.0 | 1.5 |  | 0.5 | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | set partner |  |
| 180 | Enchanted Azsharite Felbane Dagger (10697) | 1.2 |  |  |  | 1.2 | 1.4 | 1.2 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 197 | Fist of the Damned (10804) | 0.6 |  |  |  | 0.6 | 0.7 | 0.7 | 0.7 | 0.9 | unvalued: unmodelled chance on hit |  |
| 204 | Fist of Stone (17943) | 0.6 |  |  |  | 0.6 | 0.6 | 0.7 | 0.6 | 0.6 | unvalued: unmodelled chance on hit |  |
| 217 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 220 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 221 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 222 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 225 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 4.0 |  |  |  | 4.0 | 7.5 | 1.0 | 4.1 | 4.3 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 4.9 |  |  |  | 4.9 | 4.3 | 4.9 | 4.9 | 5.6 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 4.9 |  |  |  | 4.9 | 4.3 | 4.9 | 4.9 | 5.6 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 4.9 |  |  |  | 4.9 | 4.3 | 4.9 | 4.9 | 5.6 | top |  |
| 5 | Tome of Knowledge (13385) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | 4.8 | 5.4 | top |  |
| 6 | Cloud Stone (17737) | 2.9 |  |  |  | 2.9 | 5.4 | 0.5 | 2.9 | 3.0 | top |  |
| 7 | Elegant Scepter of the Monkey (15940, suffix 611) | 4.5 |  |  |  | 4.5 | 3.9 | 4.5 | 4.4 | 5.1 | top |  |
| 8 | Bonecaster's Star of the Monkey (15986, suffix 611) | 4.5 |  |  |  | 4.5 | 3.9 | 4.5 | 4.4 | 5.1 | top |  |
| 9 | Astral Orb of the Monkey (15987, suffix 611) | 4.5 |  |  |  | 4.5 | 3.9 | 4.5 | 4.4 | 5.1 | top |  |
| 10 | Resplendent Orb of the Monkey (15988, suffix 611) | 4.5 |  |  |  | 4.5 | 3.9 | 4.5 | 4.4 | 5.1 | top |  |
| 11 | Scepter of Interminable Focus (22329) | 4.2 |  |  |  | 4.2 | 5.1 | 2.7 | 4.2 | 4.3 | top |  |
| 12 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 4.0 | 4.6 | top |  |
| 13 | Duskwoven Branch of the Monkey (15936, suffix 608) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 4.0 | 4.6 | top |  |
| 14 | Mystical Orb of the Monkey (15938, suffix 608) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 4.0 | 4.6 | top |  |
| 15 | Councillor's Scepter of the Monkey (15939, suffix 608) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 4.0 | 4.6 | top |  |
| 16 | Opulent Scepter of the Monkey (15984, suffix 608) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 4.0 | 4.6 | top |  |
| 17 | Arachnidian Branch of the Monkey (15985, suffix 608) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 4.0 | 4.6 | top |  |
| 18 | Tome of the Darkspear Prophecy (272087) | 4.2 |  |  |  | 4.2 | 3.3 | 3.8 | 3.3 | 4.3 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 3.6 |  |  |  | 3.6 | 3.1 | 3.6 | 3.5 | 4.1 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 3.6 |  |  |  | 3.6 | 3.1 | 3.6 | 3.5 | 4.1 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 3.6 |  |  |  | 3.6 | 3.1 | 3.6 | 3.5 | 4.1 | top |  |
| 22 | Despair's End (278405) | 3.7 |  |  |  | 3.7 | 3.0 | 3.4 | 2.9 | 3.8 | top |  |
| 23 | Brightly Glowing Stone (18523) | 3.5 |  |  |  | 3.5 | 2.7 | 3.2 | 2.7 | 3.6 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 2.4 |  |  |  | 2.4 | 1.9 | 2.2 | 1.9 | 2.5 | unvalued: unmodelled use |  |
| 33 | Ancient Cornerstone Grimoire (17067) | 2.1 |  |  |  | 2.1 | 1.7 | 2.0 | 1.7 | 2.2 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 1.9 |  |  |  | 1.9 | 1.6 | 1.8 | 1.5 | 2.0 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -3.1 |  |  |  | -3.1 | -2.9 | -3.4 | -3.8 | -4.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | top, current |  |
| 2 | Enraged Idol (272428) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | top, guide |  |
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

