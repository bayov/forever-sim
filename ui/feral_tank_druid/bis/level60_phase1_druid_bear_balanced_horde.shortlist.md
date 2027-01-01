# Shortlist: druid_bear_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6ac3f064812309e3f4c8`, in 3m34s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 5.9% (below 8% hit), Defense 442.0 (above 440 Defense).

Final set: hit 7.4% (below 8% hit), Defense 434.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 7.4369, Hit 7.2397, Crit 4.2610, Dodge 4.2545, MeleeHaste 2.2540, Defense 0.6871
- below 8% hit: Hit 8.5130, Expertise 4.5765, Dodge 4.0985, Crit 3.5451, MeleeHaste 1.1189, Defense 0.7070
- above 8% hit: Dodge 4.2231, Crit 1.9867, Expertise 1.2217, Defense 0.7167, MeleeHaste 0.5274, Hit 0.4738
- below 440 Defense: Expertise 8.5336, Hit 7.7964, Dodge 7.5600, Crit 4.5877, MeleeHaste 3.2580, Defense 1.3444
- above 440 Defense: Expertise 8.9093, Hit 7.9295, Dodge 4.3656, Crit 4.0887, MeleeHaste 2.4764, Defense 0.6189

## head (37 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 50.2 |  |  |  | 50.2 | 45.3 | 37.6 | 60.8 | 53.3 | top |  |
| 2 | Grovekeeper Headdress (280986) | 40.0 |  |  | 3.4 | 43.4 | 45.2 | 43.5 | 59.6 | 43.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Roostkeeper's Visage (278273) | 45.0 |  |  |  | 45.0 | 44.6 | 39.4 | 59.5 | 47.0 | top |  |
| 4 | Hood of Fractured Halls (278972) | 47.6 |  |  |  | 47.6 | 48.9 | 33.6 | 57.8 | 50.8 | top |  |
| 5 | Mask of the Dreadmother (278936) | 41.5 |  |  |  | 41.5 | 41.9 | 40.0 | 57.1 | 42.9 | top |  |
| 6 | Mask of Festering Madness (278237) | 44.1 |  |  |  | 44.1 | 44.0 | 33.0 | 55.9 | 47.5 | top |  |
| 7 | Outlaw's Collar (279253) | 40.6 |  |  |  | 40.6 | 39.0 | 35.7 | 52.2 | 43.2 | top, guide |  |
| 8 | Feralheart Faceguard (226801) | 36.4 |  |  | 0.8 | 37.3 | 37.8 | 36.0 | 48.6 | 39.0 | top, guide |  |
| 9 | Mask of the Unforgiven (13404) | 38.8 |  |  |  | 38.8 | 41.7 | 23.8 | 47.7 | 40.0 | top, guide |  |
| 10 | Grovekeeper Antlers (280992) | 34.3 |  |  | 1.6 | 35.9 | 35.8 | 34.0 | 44.3 | 38.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Warbear Helm (252485) | 34.7 |  |  |  | 34.7 | 35.0 | 32.9 | 44.2 | 37.1 | top, guide |  |
| 12 | Feralheart Cap (226792) | 34.3 |  |  | 0.8 | 35.2 | 33.9 | 31.0 | 43.4 | 36.8 | top |  |
| 13 | Grovekeeper Cowl (280998) | 30.7 |  |  | 5.5 | 36.2 | 39.0 | 30.4 | 42.1 | 37.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Starsong Circlet (278457) | 35.1 |  |  |  | 35.1 | 38.9 | 23.8 | 42.1 | 37.1 | top |  |
| 15 | Helm of Fire (8348) | 21.9 | 12.9 |  |  | 34.7 | 33.6 | 33.3 | 41.7 | 36.4 | top |  |
| 16 | Shapeshifter's Helm (270117) | 28.5 |  |  |  | 28.5 | 27.5 | 27.3 | 40.6 | 29.8 | top |  |
| 17 | Shadowcraft Cap (16707) | 29.8 |  |  | 1.3 | 31.1 | 30.2 | 29.3 | 40.3 | 33.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Tattered Leather Hood (18698) | 31.6 |  |  |  | 31.6 | 33.2 | 24.4 | 39.5 | 34.1 | top, guide |  |
| 19 | Ghostshroud (11925) | 29.5 |  |  |  | 29.5 | 28.6 | 27.3 | 38.4 | 31.5 | top |  |
| 20 | Bone Ring Helm (14539) | 28.6 |  |  |  | 28.6 | 29.9 | 28.6 | 38.2 | 29.9 | top, guide |  |
| 21 | Felhide Cap (18325) | 28.0 |  |  |  | 28.0 | 26.9 | 26.2 | 37.5 | 30.0 | top |  |
| 22 | Eye of Rend (12587) | 31.4 |  |  |  | 31.4 | 32.2 | 24.5 | 36.3 | 32.0 | top |  |
| 23 | Supreme Crown of the Monkey (15439, suffix 638) | 26.9 |  |  |  | 26.9 | 26.0 | 25.4 | 35.6 | 29.1 | top |  |
| 28 | Defias Enforcer's Mask (287019) | 27.8 |  |  |  | 27.8 | 26.2 | 21.5 | 33.1 | 30.0 | top, guide: set not in the sim |  |
| 30 | Cowl of Winter's Grace (278313) | 26.5 |  |  |  | 26.5 | 27.3 | 25.3 | 32.2 | 27.2 | top |  |
| 31 | Scarlet Executioner's Guise (284086) | 28.6 |  |  |  | 28.6 | 30.9 | 17.7 | 31.3 | 29.3 | top |  |
| 40 | Stormrage Cover (16900) | 24.2 |  |  |  | 24.2 | 25.6 | 25.1 | 30.1 | 24.8 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Feralheart Headdress (226786) | 22.8 |  |  | 0.8 | 23.6 | 24.0 | 22.2 | 28.1 | 23.9 | set partner |  |
| 46 | Feralheart Cowl (226773) | 22.4 |  |  | 0.8 | 23.3 | 23.6 | 21.9 | 27.6 | 23.6 | set partner |  |
| 48 | Grovekeeper Cover (280977) | 22.5 |  |  |  | 22.5 | 23.8 | 23.4 | 27.5 | 23.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Wildheart Cowl (16720) | 17.1 |  |  | 1.3 | 18.4 | 19.2 | 18.9 | 21.7 | 18.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Mask (16698) | 11.1 |  |  | 0.5 | 11.7 | 12.5 | 12.2 | 14.6 | 12.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | The Postmaster's Band (13390) | 9.4 |  |  | 2.2 | 11.6 | 12.2 | 12.2 | 13.9 | 12.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 101 | Devout Crown (16693) | 10.5 |  |  | 0.5 | 11.0 | 11.7 | 11.6 | 13.7 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Crown (16686) | 9.5 |  |  | 0.5 | 10.1 | 10.7 | 10.6 | 12.3 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Twilight Cultist Cowl (20408) | 5.6 |  |  |  | 5.6 | 5.8 | 5.9 | 6.5 | 5.5 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (27 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 21.8 |  |  |  | 21.8 | 17.2 | 11.1 | 27.0 | 24.3 | top |  |
| 2 | Hunter's Trophy (278980) | 20.8 |  |  |  | 20.8 | 22.0 | 8.7 | 25.9 | 23.4 | top, current | yes |
| 3 | Great Bear's Mark (278323) | 18.6 |  |  |  | 18.6 | 16.5 | 11.9 | 24.9 | 20.5 | top |  |
| 4 | Oath of Elune (278538) | 15.2 |  |  |  | 15.2 | 15.9 | 14.9 | 24.0 | 15.8 | top |  |
| 5 | Gorget of Remorse (278475) | 20.0 |  |  |  | 20.0 | 18.1 | 8.9 | 23.1 | 22.5 | top |  |
| 6 | Skywarden Pendant (278298) | 17.5 |  |  |  | 17.5 | 17.2 | 8.1 | 22.0 | 19.4 | top |  |
| 7 | Horn of Ve'han (275736) | 16.1 |  |  |  | 16.1 | 18.2 | 7.5 | 21.3 | 17.1 | top, guide |  |
| 8 | Talisman of Evasion (13177) | 12.2 |  |  |  | 12.2 | 11.3 | 11.4 | 21.3 | 12.5 | top, guide |  |
| 9 | Onyxia Tooth Pendant (18404) | 17.5 |  |  |  | 17.5 | 17.5 | 7.6 | 21.0 | 18.9 | top |  |
| 10 | Evil Eye Pendant (18381) | 11.9 |  |  |  | 11.9 | 10.4 | 10.5 | 20.0 | 12.7 | top, guide |  |
| 11 | Amulet of the Darkmoon (19491) | 14.4 |  |  |  | 14.4 | 12.7 | 11.7 | 20.0 | 16.3 | top, guide |  |
| 12 | Medallion of Grand Marshal Morris (13091) | 9.1 |  |  |  | 9.1 | 9.6 | 9.4 | 16.6 | 8.8 | top, guide |  |
| 13 | Verek's Collar (11755) | 9.9 |  |  |  | 9.9 | 10.1 | 9.6 | 16.0 | 10.1 | top |  |
| 14 | Scout's Medallion (19534) | 10.4 |  |  |  | 10.4 | 9.1 | 8.7 | 15.1 | 12.0 | top |  |
| 15 | Pendant of Celerity (22340) | 12.0 |  |  |  | 12.0 | 12.2 | 4.1 | 14.9 | 13.5 | top |  |
| 16 | Eskhandar's Collar (18205) | 10.2 |  |  | 2.1 | 12.3 | 12.2 | 9.6 | 14.1 | 12.7 | top |  |
| 17 | Prismatic Pendant of Eluding (12048, suffix 1772) | 8.5 |  |  |  | 8.5 | 7.4 | 7.5 | 13.9 | 9.4 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 10.2 |  |  |  | 10.2 | 10.0 | 8.9 | 13.8 | 11.5 | top |  |
| 19 | Everstaring Abomination Eye (284097) | 11.4 |  |  |  | 11.4 | 13.2 | 4.7 | 13.6 | 12.7 | top |  |
| 20 | Star of Mystaria (12103) | 11.7 |  |  |  | 11.7 | 13.6 | 2.9 | 13.2 | 12.9 | top |  |
| 21 | Beads of Ogre Might (22150) | 11.8 |  |  |  | 11.8 | 13.4 | 4.5 | 13.2 | 12.8 | top, guide |  |
| 23 | Mark of Captivity (287024) | 8.4 |  |  |  | 8.4 | 9.0 | 8.2 | 13.0 | 8.6 | top |  |
| 24 | Riptide Pendant (278933) | 11.1 |  |  |  | 11.1 | 10.9 | 8.0 | 12.6 | 11.4 | top |  |
| 28 | Woven Ivy Necklace (19159) | 8.8 |  |  |  | 8.8 | 8.2 | 7.5 | 12.1 | 10.0 | top |  |
| 34 | Sentimental Locket (276740) | 10.0 |  |  |  | 10.0 | 11.5 | 2.7 | 11.2 | 10.6 | top |  |
| 37 | Nacreous Shell Necklace (22403) | 9.5 |  |  |  | 9.5 | 11.1 | 2.8 | 10.9 | 10.5 | top |  |
| 76 | Lei of Lilies (1315) | 3.2 |  |  |  | 3.2 | 3.6 | 3.3 | 4.4 | 3.7 | unvalued: unmodelled use |  |

## shoulder (35 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Doomwarden Spaulders (278987) | 40.8 |  |  |  | 40.8 | 39.1 | 33.5 | 53.3 | 42.8 | top |  |
| 2 | Grovekeeper Spaulders (280987) | 36.4 |  |  | 3.4 | 39.8 | 40.4 | 38.7 | 52.9 | 41.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Mantle of the Greatstag (278212) | 36.1 |  |  |  | 36.1 | 36.6 | 35.3 | 50.9 | 37.0 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 31.1 |  |  | 3.4 | 34.5 | 35.2 | 33.8 | 45.6 | 35.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Darkspear Pauldrons (272105) | 34.1 |  |  |  | 34.1 | 31.4 | 29.5 | 44.4 | 36.4 | top, guide |  |
| 6 | Defiler's Leather Shoulders (20194) | 32.6 |  |  | 2.4 | 35.0 | 34.2 | 33.1 | 44.0 | 37.0 | top, guide |  |
| 7 | Spaulders of Lost Paths (278421) | 34.5 |  |  |  | 34.5 | 35.0 | 26.4 | 43.4 | 37.3 | top |  |
| 8 | Twin Fang Mantle (278660) | 33.2 |  |  |  | 33.2 | 33.5 | 28.0 | 40.9 | 35.1 | top |  |
| 9 | Feralheart Pauldrons (226798) | 28.8 |  |  | 0.8 | 29.7 | 30.1 | 29.0 | 39.2 | 30.6 | top, guide |  |
| 10 | Grovekeeper Mantle (280993) | 29.5 |  |  | 1.6 | 31.1 | 31.5 | 29.9 | 38.2 | 32.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 29.7 |  |  | 0.5 | 30.2 | 30.0 | 29.1 | 37.8 | 31.7 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 26.1 |  |  | 1.3 | 27.5 | 26.1 | 24.2 | 35.7 | 29.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Wyrmtongue Shoulders (13358) | 25.9 |  |  |  | 25.9 | 24.2 | 23.9 | 34.5 | 28.0 | top |  |
| 14 | Grovekeeper Mantle (273890) | 25.4 |  |  | 1.6 | 27.1 | 27.5 | 26.1 | 33.0 | 28.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 25.9 |  |  |  | 25.9 | 26.0 | 24.6 | 32.8 | 27.5 | top |  |
| 16 | Spaulders of the Unseen (13116) | 24.2 |  |  |  | 24.2 | 22.5 | 22.3 | 32.1 | 26.1 | top |  |
| 17 | Death's Clutch (14503) | 26.1 |  |  |  | 26.1 | 26.7 | 21.1 | 31.9 | 27.6 | top |  |
| 18 | Stormshroud Shoulders (15058) | 23.6 |  |  | 1.3 | 24.9 | 25.0 | 23.2 | 31.9 | 25.2 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 19 | Truestrike Shoulders (12927) | 27.9 |  |  |  | 27.9 | 30.7 | 17.7 | 31.8 | 29.1 | top, guide |  |
| 20 | Auroral Epaulets (278607) | 28.4 |  |  |  | 28.4 | 31.5 | 14.9 | 31.7 | 29.6 | top |  |
| 21 | Feralheart Epaulets (226790) | 24.7 |  |  | 0.8 | 25.5 | 25.0 | 23.4 | 31.3 | 26.5 | top |  |
| 22 | Grovekeeper Shoulderpads (280999) | 19.6 |  |  | 5.5 | 25.1 | 26.4 | 25.9 | 30.2 | 25.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Deepburn Mantle (278946) | 26.1 |  |  |  | 26.1 | 28.0 | 14.0 | 29.8 | 27.3 | top |  |
| 26 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 22.2 |  |  |  | 22.2 | 21.6 | 21.4 | 29.0 | 23.7 | guide |  |
| 30 | Feralheart Spaulders (226778) | 22.9 |  |  | 0.8 | 23.7 | 25.9 | 17.7 | 27.6 | 24.7 | top |  |
| 31 | Grovekeeper Shoulderpads (273886) | 17.3 |  |  | 5.5 | 22.7 | 23.8 | 23.4 | 27.3 | 23.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 49 | Grovekeeper Pauldrons (280976) | 19.5 |  |  |  | 19.5 | 20.6 | 20.4 | 23.7 | 20.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Defias Enforcer's Shoulderpads (276741) | 19.2 |  |  |  | 19.2 | 19.9 | 18.0 | 22.7 | 19.5 | unvalued: set not in the sim |  |
| 58 | Grovekeeper Pauldrons (273894) | 17.1 |  |  |  | 17.1 | 18.1 | 17.9 | 20.8 | 17.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 59 | Feralheart Mantle (226785) | 16.0 |  |  | 0.8 | 16.8 | 17.7 | 17.5 | 20.3 | 17.2 | set partner |  |
| 63 | Wildheart Spaulders (16718) | 14.2 |  |  | 1.3 | 15.5 | 16.3 | 16.3 | 18.5 | 15.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Mantle (16701) | 10.2 |  |  | 0.5 | 10.7 | 11.5 | 11.2 | 13.4 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Mantle (16689) | 7.6 |  |  | 0.5 | 8.2 | 8.6 | 8.6 | 9.8 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Mantle (16695) | 7.0 |  |  | 0.5 | 7.5 | 7.8 | 8.0 | 8.9 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Twilight Cultist Mantle (20406) | 5.2 |  |  |  | 5.2 | 5.4 | 5.4 | 6.0 | 5.1 | unvalued: set not in the sim |  |

## back (29 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 26.9 |  |  |  | 26.9 | 23.1 | 16.9 | 35.2 | 29.1 | top |  |
| 2 | Omenfur Pelt (278962) | 25.6 |  |  |  | 25.6 | 25.9 | 15.1 | 32.5 | 28.4 | top, guide |  |
| 3 | Regent's Veil (278550) | 22.9 |  |  |  | 22.9 | 25.3 | 16.2 | 29.4 | 24.2 | top, current | yes |
| 4 | Shifting Cloak (18511) | 19.2 |  |  |  | 19.2 | 17.6 | 17.5 | 28.2 | 21.0 | top |  |
| 5 | Cloak of the Unerring (278412) | 22.7 |  |  |  | 22.7 | 23.9 | 14.5 | 27.1 | 24.3 | top |  |
| 6 | Eskhandar's Pelt (18204) | 20.7 |  |  | 2.1 | 22.8 | 24.0 | 13.6 | 25.6 | 23.7 | top |  |
| 7 | Phantom Commander Cloak (278259) | 16.5 |  |  |  | 16.5 | 14.2 | 13.9 | 22.7 | 18.2 | top |  |
| 8 | Stalwart Cloak (272415) | 17.7 |  |  |  | 17.7 | 19.6 | 11.3 | 21.0 | 19.0 | top, guide |  |
| 9 | Redoubt Cloak (18495) | 13.6 |  |  |  | 13.6 | 14.5 | 14.1 | 20.8 | 13.8 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 15.9 |  |  |  | 15.9 | 15.4 | 14.4 | 20.6 | 17.2 | top |  |
| 11 | Shadow Prowler's Cloak (22269) | 14.5 |  |  |  | 14.5 | 13.3 | 12.9 | 20.0 | 16.1 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 14.9 |  |  |  | 14.9 | 14.7 | 13.9 | 19.3 | 16.1 | top, guide |  |
| 13 | Howler's Furs (272414) | 16.6 |  |  |  | 16.6 | 18.4 | 9.4 | 18.8 | 17.6 | top, guide |  |
| 14 | Drape of the Black Thorn (278215) | 15.9 |  |  |  | 15.9 | 16.0 | 13.2 | 18.7 | 16.3 | top |  |
| 15 | Astral Veil (278539) | 15.8 |  |  |  | 15.8 | 17.8 | 8.7 | 18.4 | 17.0 | top |  |
| 16 | Predator's Shroud (287044) | 13.7 |  |  |  | 13.7 | 13.4 | 12.6 | 18.1 | 15.0 | top |  |
| 17 | Decayer's Drape (278270) | 14.4 |  |  |  | 14.4 | 16.2 | 7.8 | 17.5 | 15.4 | top |  |
| 18 | Blisterbane Wrap (12552) | 12.4 |  |  |  | 12.4 | 11.1 | 10.8 | 17.3 | 13.7 | top |  |
| 19 | The Emperor's New Cape (11930) | 12.8 |  |  |  | 12.8 | 12.7 | 12.1 | 17.3 | 14.1 | top |  |
| 20 | Cape of the Black Baron (13340) | 13.1 |  |  |  | 13.1 | 11.6 | 11.1 | 17.2 | 14.1 | top |  |
| 21 | Fel Cape (279269) | 13.9 |  |  |  | 13.9 | 14.0 | 11.9 | 16.9 | 14.4 | top |  |
| 22 | Deathguard's Cloak (20068) | 13.6 |  |  |  | 13.6 | 13.8 | 12.5 | 16.9 | 14.4 | top |  |
| 23 | Chromatic Cloak (18509) | 13.6 |  |  |  | 13.6 | 13.5 | 11.2 | 16.8 | 13.7 | top |  |
| 24 | Bloodmoon Cloak (12967) | 11.6 |  |  |  | 11.6 | 12.6 | 12.1 | 16.5 | 12.2 | top |  |
| 25 | Pale Moon Cloak (18734) | 13.3 |  |  |  | 13.3 | 14.5 | 10.8 | 16.3 | 13.9 | top |  |
| 26 | Drape of the Black March (278917) | 13.9 |  |  |  | 13.9 | 13.3 | 10.8 | 16.1 | 13.9 | top |  |
| 27 | Cloak of Warding (18413) | 11.2 |  |  |  | 11.2 | 11.3 | 11.8 | 16.0 | 10.8 | top, guide |  |
| 31 | Cloak of the Tidemistress (276737) | 12.5 |  |  |  | 12.5 | 13.7 | 9.4 | 15.2 | 13.4 | top |  |
| 49 | Phantasmal Cloak (18689) | 11.6 |  |  |  | 11.6 | 12.2 | 11.3 | 13.9 | 12.0 | top |  |

## chest (35 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 59.0 |  |  |  | 59.0 | 54.9 | 35.2 | 73.2 | 64.7 | top |  |
| 2 | Tunic of the Restless (278449) | 50.7 |  |  |  | 50.7 | 50.6 | 39.2 | 65.0 | 54.6 | top |  |
| 3 | Dreambound Husk (278429) | 47.4 |  |  |  | 47.4 | 47.9 | 45.5 | 63.9 | 48.1 | top |  |
| 4 | Grovekeeper Armor (280988) | 44.5 |  |  | 3.4 | 47.9 | 48.7 | 46.8 | 62.8 | 49.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Breastplate of Bloodthirst (12757) | 48.0 |  |  |  | 48.0 | 47.6 | 38.0 | 60.5 | 51.6 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 49.5 |  |  |  | 49.5 | 49.0 | 37.0 | 59.4 | 51.7 | top |  |
| 7 | Dawn Armor (252483) | 45.8 |  |  |  | 45.8 | 42.8 | 33.4 | 58.0 | 48.9 | top |  |
| 8 | Feralheart Armor (226804) | 41.5 |  |  | 0.8 | 42.4 | 42.9 | 41.3 | 55.3 | 44.0 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 41.8 |  |  | 1.6 | 43.4 | 42.7 | 40.9 | 54.3 | 46.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Shadowcraft Tunic (16721) | 38.0 |  |  | 1.3 | 39.4 | 38.6 | 31.8 | 50.0 | 42.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Grovekeeper Vest (281000) | 36.1 |  |  | 5.5 | 41.6 | 44.9 | 34.0 | 48.1 | 43.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 34.3 |  |  |  | 34.3 | 34.9 | 33.5 | 46.3 | 35.4 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 36.8 |  |  | 0.8 | 37.6 | 36.5 | 33.7 | 46.2 | 39.1 | top |  |
| 14 | Timbermaw Tunic (252484) | 36.5 |  |  |  | 36.5 | 34.5 | 31.3 | 43.7 | 37.4 | top, guide |  |
| 15 | Hyena Hide Jerkin (18478) | 29.8 |  |  |  | 29.8 | 29.4 | 29.1 | 41.8 | 30.9 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 32.0 |  |  |  | 32.0 | 30.2 | 29.8 | 41.8 | 34.6 | top |  |
| 17 | Defias Enforcer's Chest (287020) | 30.9 |  |  |  | 30.9 | 29.5 | 28.4 | 39.6 | 32.9 | top, unvalued: set not in the sim |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 28.1 |  |  |  | 28.1 | 29.7 | 28.5 | 37.0 | 28.4 | top |  |
| 18 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 29.8 |  |  |  | 29.8 | 29.1 | 28.5 | 39.0 | 32.0 | top |  |
| 19 | Supreme Breastplate of the Monkey (15442, suffix 638) | 29.8 |  |  |  | 29.8 | 29.1 | 28.5 | 39.0 | 32.0 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 29.7 |  |  |  | 29.7 | 28.9 | 28.3 | 38.8 | 31.8 | top |  |
| 24 | Demonhide Harness (278608) | 30.8 |  |  |  | 30.8 | 31.7 | 29.7 | 37.1 | 31.4 | top |  |
| 30 | Tombstone Breastplate (13944) | 30.4 |  |  |  | 30.4 | 30.1 | 26.1 | 35.1 | 30.4 | top |  |
| 31 | Cadaverous Armor (14637) | 26.4 |  |  | 3.2 | 29.7 | 30.7 | 29.0 | 35.0 | 29.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Stormshroud Armor (15056) | 27.3 |  |  | 1.3 | 28.6 | 27.6 | 24.8 | 35.0 | 28.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Grovekeeper Chestguard (280974) | 27.0 |  |  |  | 27.0 | 28.7 | 28.2 | 32.9 | 28.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Feralheart Embrace (226783) | 24.8 |  |  | 0.8 | 25.6 | 26.7 | 26.8 | 31.0 | 26.1 | set partner |  |
| 45 | Robe of Withered Boughs (278236) | 26.9 |  |  |  | 26.9 | 30.3 | 14.0 | 30.9 | 28.7 | top |  |
| 54 | Feralheart Vest (226776) | 22.1 |  |  | 0.8 | 22.9 | 24.3 | 23.9 | 28.7 | 23.4 | set partner |  |
| 60 | Wildheart Vest (16706) | 19.8 |  |  | 1.3 | 21.2 | 22.2 | 22.2 | 25.4 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Robe (16700) | 14.4 |  |  | 0.5 | 15.0 | 16.0 | 15.5 | 19.2 | 15.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | The Postmaster's Tunic (13388) | 11.9 |  |  | 2.2 | 14.1 | 14.9 | 14.7 | 17.0 | 14.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 128 | Devout Robe (16690) | 12.1 |  |  | 0.5 | 12.6 | 13.4 | 13.3 | 15.5 | 13.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Robes (16688) | 10.8 |  |  | 0.5 | 11.3 | 12.0 | 12.0 | 13.8 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Robe (20407) | 6.9 |  |  |  | 6.9 | 7.1 | 7.2 | 8.0 | 6.7 | unvalued: set not in the sim |  |

## wrist (29 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 31.5 |  |  |  | 31.5 | 32.0 | 19.6 | 39.4 | 34.4 | top, current | yes |
| 2 | Destructive Bindings (278948) | 30.2 |  |  |  | 30.2 | 29.9 | 19.4 | 37.1 | 32.4 | top |  |
| 3 | Astral Bindings (278300) | 26.4 |  |  |  | 26.4 | 25.0 | 20.9 | 34.8 | 28.0 | top |  |
| 4 | Stillwind's Bindings (278502) | 26.6 |  |  |  | 26.6 | 26.9 | 18.6 | 33.4 | 28.8 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 21.6 |  |  |  | 21.6 | 20.2 | 19.3 | 28.3 | 23.3 | top |  |
| 6 | Bands of the Abyss (278435) | 20.2 |  |  |  | 20.2 | 19.0 | 18.3 | 26.5 | 21.8 | top |  |
| 7 | Feralheart Wristguards (226796) | 18.3 |  |  | 0.8 | 19.2 | 19.6 | 18.7 | 25.4 | 20.0 | top, guide |  |
| 8 | Forest Stalker's Bracers (19589) | 18.9 |  |  |  | 18.9 | 17.6 | 16.9 | 24.8 | 20.5 | top |  |
| 9 | Blackmist Armguards (12966) | 20.4 |  |  |  | 20.4 | 22.5 | 13.6 | 24.2 | 21.5 | top, guide |  |
| 10 | Magistrate's Cuffs (18726) | 16.1 |  |  |  | 16.1 | 17.1 | 16.7 | 23.7 | 16.3 | top |  |
| 11 | Shadowcraft Bracers (16710) | 15.7 |  |  | 1.3 | 17.1 | 15.9 | 15.7 | 22.5 | 18.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Malefic Bracers (18700) | 15.8 |  |  |  | 15.8 | 16.1 | 15.6 | 21.5 | 16.8 | top, guide |  |
| 13 | Yeti Hide Bracers (19113) | 16.7 |  |  |  | 16.7 | 16.6 | 15.8 | 21.4 | 17.8 | top |  |
| 14 | Bracers of the Eclipse (18375) | 16.7 |  |  |  | 16.7 | 16.3 | 15.4 | 21.3 | 17.8 | top |  |
| 15 | Wristguards of Renown (22204) | 16.5 |  |  |  | 16.5 | 16.1 | 15.2 | 21.1 | 17.6 | top |  |
| 16 | Feralheart Bands (226788) | 15.9 |  |  | 0.8 | 16.7 | 16.5 | 15.7 | 20.8 | 17.6 | top |  |
| 17 | Deepfury Bracers (13120) | 15.4 |  |  |  | 15.4 | 14.2 | 13.8 | 20.4 | 16.7 | top |  |
| 18 | Dreamsap Wristguards (278542) | 17.5 |  |  |  | 17.5 | 19.3 | 11.2 | 20.2 | 18.4 | top |  |
| 19 | Darkwater Bracers of the Monkey (10800, suffix 609) | 14.5 |  |  |  | 14.5 | 14.1 | 13.6 | 19.5 | 15.6 | top |  |
| 20 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 14.4 |  |  |  | 14.4 | 13.8 | 13.5 | 19.0 | 15.5 | top |  |
| 21 | War Painted Cuffs (277222) | 12.9 |  |  |  | 12.9 | 13.6 | 13.4 | 18.9 | 12.8 | top |  |
| 26 | Black Court Bindings (279047) | 14.9 |  |  |  | 14.9 | 16.8 | 8.4 | 17.4 | 16.0 | top |  |
| 31 | Moonwake Bands (278210) | 14.4 |  |  |  | 14.4 | 16.1 | 7.8 | 16.8 | 15.5 | top |  |
| 49 | Feralheart Wraps (226775) | 9.6 |  |  | 0.8 | 10.4 | 11.0 | 10.9 | 12.6 | 10.7 | set partner |  |
| 50 | Feralheart Bindings (226782) | 9.6 |  |  | 0.8 | 10.4 | 11.0 | 10.9 | 12.6 | 10.7 | set partner |  |
| 64 | Wildheart Bracers (16714) | 7.4 |  |  | 1.3 | 8.7 | 9.0 | 8.9 | 9.8 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 6.3 |  |  | 0.5 | 6.9 | 7.4 | 7.1 | 8.6 | 7.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Devout Bracers (16697) | 5.4 |  |  | 0.5 | 5.9 | 6.2 | 6.1 | 7.3 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Bindings (16683) | 5.1 |  |  | 0.5 | 5.6 | 6.0 | 5.9 | 7.2 | 5.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 45.0 |  |  |  | 45.0 | 39.3 | 31.2 | 57.5 | 48.5 | top |  |
| 2 | Gloves of Bitter Service (278464) | 41.6 |  |  |  | 41.6 | 42.0 | 29.1 | 53.4 | 43.3 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 36.8 |  |  | 3.4 | 40.2 | 38.7 | 33.4 | 51.7 | 42.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mooncrusher Handguards (278924) | 37.7 |  |  |  | 37.7 | 36.0 | 30.9 | 49.1 | 39.6 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 31.1 |  |  | 3.4 | 34.5 | 33.3 | 28.9 | 43.9 | 36.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Feralheart Grips (226802) | 29.2 |  |  | 0.8 | 30.0 | 30.2 | 29.3 | 42.9 | 30.7 | top, guide |  |
| 7 | Gloves of Stolen Divinity (280209) | 33.3 |  |  |  | 33.3 | 31.1 | 28.5 | 42.2 | 35.2 | top |  |
| 8 | Godhunter Grips (278390) | 33.0 |  |  |  | 33.0 | 32.6 | 27.1 | 41.4 | 35.3 | top |  |
| 9 | Raider Gloves (272099) | 31.0 |  |  |  | 31.0 | 29.1 | 27.9 | 40.9 | 33.6 | top |  |
| 10 | Grovekeeper Mitts (280997) | 28.1 |  |  | 1.6 | 29.8 | 29.2 | 27.9 | 37.4 | 31.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Songwood Grasps (278941) | 31.5 |  |  |  | 31.5 | 33.7 | 17.7 | 37.0 | 33.4 | top |  |
| 12 | Quickdraw Gloves (18377) | 25.2 |  |  |  | 25.2 | 25.1 | 24.7 | 36.1 | 25.7 | top |  |
| 13 | Raider Gloves (272100) | 26.6 |  |  |  | 26.6 | 24.9 | 23.9 | 34.9 | 28.7 | top, guide |  |
| 14 | Plaguebat Fur Gloves (18744) | 24.1 |  |  |  | 24.1 | 23.8 | 23.0 | 33.7 | 25.2 | top |  |
| 15 | Grovekeeper Mitts (273889) | 24.6 |  |  | 1.6 | 26.3 | 25.8 | 24.6 | 32.9 | 28.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Vaelorian's Clutches (278264) | 25.3 |  |  |  | 25.3 | 24.2 | 23.3 | 32.4 | 26.9 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 23.4 |  |  |  | 23.4 | 22.6 | 22.4 | 30.7 | 25.1 | top, guide |  |
| 18 | Timbermaw Brawlers (19049) | 23.6 |  |  |  | 23.6 | 22.8 | 21.4 | 29.4 | 24.9 | top |  |
| 19 | Devilsaur Gauntlets (15063) | 19.0 |  |  | 7.2 | 26.3 | 26.3 | 23.8 | 29.2 | 26.3 | top |  |
| 20 | Shadowcraft Gloves (16712) | 21.2 |  |  | 1.3 | 22.5 | 21.7 | 20.9 | 28.5 | 23.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Feralheart Fists (226793) | 21.1 |  |  | 0.8 | 21.9 | 21.4 | 20.5 | 27.5 | 23.1 | set partner |  |
| 23 | Grovekeeper Grips (281003) | 17.5 |  |  | 5.5 | 23.0 | 24.2 | 23.7 | 27.0 | 23.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Grovekeeper Handguards (280965) | 21.8 |  |  |  | 21.8 | 22.2 | 20.3 | 26.1 | 22.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Stormshroud Gloves (21278) | 21.2 |  |  | 1.3 | 22.5 | 23.4 | 14.0 | 25.0 | 22.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Grovekeeper Grips (273885) | 15.4 |  |  | 5.5 | 20.9 | 21.9 | 21.5 | 24.4 | 21.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (273893) | 19.7 |  |  |  | 19.7 | 20.0 | 18.0 | 23.5 | 20.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Cadaverous Gloves (14640) | 17.3 |  |  | 3.2 | 20.6 | 21.4 | 20.0 | 23.4 | 20.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 62 | Dreadmist Wraps (16705) | 16.1 |  |  | 0.5 | 16.6 | 18.5 | 10.2 | 19.5 | 17.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Feralheart Hands (226777) | 13.2 |  |  | 0.8 | 14.0 | 14.7 | 14.6 | 16.9 | 14.3 | set partner |  |
| 78 | Feralheart Gauntlets (226784) | 12.8 |  |  | 0.8 | 13.7 | 14.3 | 14.3 | 16.5 | 14.0 | set partner |  |
| 99 | Wildheart Gloves (16717) | 9.3 |  |  | 1.3 | 10.7 | 10.9 | 11.2 | 12.2 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Gloves (16684) | 7.2 |  |  | 0.5 | 7.7 | 8.2 | 8.1 | 9.5 | 8.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 7.2 |  |  | 0.5 | 7.7 | 8.1 | 8.1 | 9.5 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 38.1 |  |  |  | 38.1 | 36.5 | 35.7 | 55.7 | 39.8 | top, current |  |
| 2 | Lover's Guile (278965) | 36.9 |  |  |  | 36.9 | 37.2 | 26.3 | 46.1 | 39.9 | top |  |
| 3 | Moonsplitter Cord (278308) | 32.8 |  |  |  | 32.8 | 31.1 | 21.6 | 40.9 | 35.0 | top |  |
| 4 | Feralheart Waistguard (226797) | 26.3 |  |  | 0.8 | 27.2 | 27.4 | 26.3 | 37.5 | 28.0 | top, guide |  |
| 5 | Shifter's Belt (272396) | 27.2 |  |  |  | 27.2 | 25.4 | 24.2 | 35.6 | 29.4 | top, guide |  |
| 6 | Veilpiercer Girdle (280070) | 22.8 |  |  |  | 22.8 | 22.9 | 22.7 | 33.6 | 23.3 | top |  |
| 7 | Vosh'gajin's Strand (13962) | 23.0 |  |  |  | 23.0 | 22.8 | 21.4 | 32.7 | 22.7 | top |  |
| 8 | Winterhide Cinch (278616) | 28.1 |  |  |  | 28.1 | 25.8 | 20.2 | 32.7 | 29.7 | top |  |
| 9 | Feralheart Girdle (226789) | 24.6 |  |  | 0.8 | 25.4 | 26.0 | 19.6 | 30.9 | 27.0 | top, guide |  |
| 10 | Belt of the Trickster (22325) | 22.0 |  |  |  | 22.0 | 20.3 | 20.0 | 29.7 | 24.0 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 22.4 |  |  |  | 22.4 | 22.0 | 21.7 | 29.4 | 24.1 | top, guide |  |
| 12 | Nagmara's Whipping Belt (11866) | 20.3 |  |  |  | 20.3 | 21.4 | 20.6 | 29.2 | 20.2 | top |  |
| 13 | Wildkeeper's Cord (278204) | 24.9 |  |  |  | 24.9 | 27.7 | 15.4 | 29.0 | 26.4 | top |  |
| 14 | Frostbite Girdle (14502) | 21.3 |  |  |  | 21.3 | 20.6 | 20.0 | 28.1 | 23.1 | top |  |
| 15 | Might of the Timbermaw (19044) | 22.3 |  |  |  | 22.3 | 21.5 | 20.1 | 28.0 | 23.6 | top |  |
| 16 | Serpentine Sash (13118) | 21.3 |  |  |  | 21.3 | 20.6 | 19.7 | 27.6 | 22.9 | top |  |
| 17 | Shadowcraft Belt (16713) | 20.1 |  |  | 1.3 | 21.4 | 20.6 | 19.8 | 27.2 | 22.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Girdle of Beastial Fury (11686) | 19.9 |  |  |  | 19.9 | 20.8 | 19.3 | 26.3 | 19.7 | top |  |
| 19 | Cadaverous Belt (14636) | 18.5 |  |  | 3.2 | 21.7 | 22.5 | 21.2 | 26.2 | 22.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Frostwolf Leather Belt (19089) | 20.4 |  |  |  | 20.4 | 20.3 | 19.2 | 25.9 | 21.7 | top |  |
| 21 | Cloudrunner Girdle (13252) | 20.6 |  |  |  | 20.6 | 19.3 | 18.9 | 25.8 | 21.5 | top, guide |  |
| 22 | Defiler's Leather Girdle (20190) | 20.0 |  |  | 2.4 | 22.4 | 22.3 | 19.8 | 25.3 | 22.3 | top |  |
| 26 | Hivethrasher's Girdle (275614) | 18.6 |  |  |  | 18.6 | 19.0 | 18.3 | 24.1 | 20.1 | guide |  |
| 40 | Feralheart Sash (226772) | 16.6 |  |  | 0.8 | 17.4 | 17.4 | 15.7 | 20.4 | 17.5 | set partner |  |
| 43 | Defiler's Lizardhide Girdle (20171) | 16.7 |  |  | 0.5 | 17.2 | 17.0 | 15.6 | 20.1 | 17.2 | set partner |  |
| 62 | Feralheart Cord (226780) | 12.9 |  |  | 0.8 | 13.8 | 14.5 | 14.4 | 16.7 | 14.2 | set partner |  |
| 70 | Wildheart Belt (16716) | 11.2 |  |  | 1.3 | 12.5 | 13.1 | 13.1 | 15.0 | 12.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Belt (16702) | 7.3 |  |  | 0.5 | 7.9 | 8.4 | 8.2 | 9.9 | 8.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Belt (16685) | 6.1 |  |  | 0.5 | 6.6 | 7.0 | 6.9 | 8.2 | 6.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 5.4 |  |  | 0.5 | 5.9 | 6.2 | 6.3 | 7.1 | 6.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (36 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 49.1 |  |  |  | 49.1 | 46.7 | 41.5 | 65.8 | 52.0 | top, guide |  |
| 2 | Dusksong Dungarees (278294) | 50.6 |  |  |  | 50.6 | 45.5 | 39.0 | 64.9 | 54.8 | top |  |
| 3 | Grovekeeper Leggings (280989) | 44.4 |  |  | 3.4 | 47.8 | 47.8 | 45.7 | 63.0 | 49.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Nightsaber Leggings (279488) | 46.3 |  |  |  | 46.3 | 46.3 | 37.3 | 59.6 | 50.3 | top, current | yes |
| 5 | Leggings of Forgotten Duty (278248) | 41.6 |  |  |  | 41.6 | 42.1 | 38.5 | 56.7 | 42.2 | top |  |
| 6 | Outrider's Leather Pants (22740) | 43.0 |  |  |  | 43.0 | 40.9 | 38.6 | 56.1 | 46.1 | top |  |
| 7 | Grovekeeper Leggings (273896) | 38.0 |  |  | 3.4 | 41.4 | 41.4 | 39.6 | 54.4 | 43.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Feralheart Legguards (226799) | 38.1 |  |  | 0.8 | 38.9 | 40.0 | 38.2 | 53.1 | 40.2 | top, guide |  |
| 9 | Leggings of the White Summit (278319) | 43.3 |  |  |  | 43.3 | 46.1 | 32.0 | 50.4 | 45.0 | top |  |
| 10 | Plaguehound Leggings (18736) | 37.9 |  |  |  | 37.9 | 36.8 | 28.5 | 48.8 | 41.2 | top |  |
| 11 | Warstrife Leggings (11821) | 34.0 |  |  |  | 34.0 | 34.6 | 33.7 | 48.3 | 35.0 | top, guide |  |
| 12 | Grovekeeper Kilt (280995) | 36.7 |  |  | 1.6 | 38.4 | 38.3 | 36.4 | 47.5 | 40.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Blademaster Leggings (12963) | 36.0 |  |  |  | 36.0 | 36.8 | 27.0 | 45.8 | 36.5 | top |  |
| 14 | Leggings of Freedom and Sorrow (270115) | 31.2 |  |  |  | 31.2 | 30.8 | 30.3 | 44.4 | 32.6 | top |  |
| 15 | Outrider's Lizardhide Pants (22741) | 34.0 |  |  |  | 34.0 | 34.3 | 32.8 | 41.9 | 35.5 | top, guide |  |
| 16 | Grovekeeper Kilt (273888) | 32.2 |  |  | 1.6 | 33.8 | 33.8 | 32.1 | 41.9 | 35.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Cured Staghide Leggings (276339) | 28.5 |  |  |  | 28.5 | 28.1 | 27.8 | 41.2 | 29.4 | top |  |
| 18 | Shadowcraft Pants (16709) | 29.8 |  |  | 1.3 | 31.1 | 29.3 | 29.0 | 40.8 | 33.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Warbear Woolies (15065) | 31.1 |  |  |  | 31.1 | 30.1 | 28.2 | 38.7 | 32.7 | top, guide |  |
| 20 | Dreadspun Legwraps (278934) | 31.5 |  |  |  | 31.5 | 34.0 | 19.4 | 37.4 | 33.1 | top |  |
| 22 | Devilsaur Leggings (15062) | 25.7 |  |  | 7.2 | 33.0 | 33.3 | 30.3 | 36.9 | 33.0 | top |  |
| 24 | Defias Enforcer's Legguards (276746) | 29.2 |  |  |  | 29.2 | 28.6 | 20.6 | 36.5 | 31.2 | unvalued: set not in the sim |  |
| 25 | Grovekeeper Trousers (281001) | 24.6 |  |  | 5.5 | 30.1 | 31.7 | 31.2 | 35.6 | 31.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 26 | Cadaverous Leggings (14638) | 26.3 |  |  | 3.2 | 29.5 | 30.8 | 29.0 | 35.5 | 30.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Feralheart Trousers (226791) | 27.9 |  |  | 0.8 | 28.7 | 28.8 | 27.6 | 35.4 | 30.0 | set partner |  |
| 37 | Stormshroud Pants (15057) | 25.1 |  |  | 1.3 | 26.4 | 25.3 | 22.4 | 32.4 | 25.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Trousers (273884) | 21.3 |  |  | 5.5 | 26.8 | 28.1 | 27.7 | 31.5 | 27.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 45 | Grovekeeper Legguards (280971) | 24.6 |  |  |  | 24.6 | 26.2 | 25.7 | 30.1 | 25.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 66 | Grovekeeper Legguards (273892) | 21.3 |  |  |  | 21.3 | 22.6 | 22.2 | 26.1 | 22.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 68 | Wildheart Kilt (16719) | 20.4 |  |  | 1.3 | 21.8 | 22.8 | 21.9 | 25.6 | 22.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Feralheart Pants (226787) | 19.1 |  |  | 0.8 | 19.9 | 21.0 | 20.8 | 24.1 | 20.4 | set partner |  |
| 81 | Feralheart Kilt (226779) | 18.4 |  |  | 0.8 | 19.3 | 20.3 | 20.1 | 23.2 | 19.6 | set partner |  |
| 94 | Magister's Leggings (16687) | 17.1 |  |  | 0.5 | 17.7 | 19.5 | 12.1 | 20.8 | 18.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | The Postmaster's Trousers (13389) | 10.6 |  |  | 2.2 | 12.8 | 13.5 | 13.4 | 15.4 | 13.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 116 | Dreadmist Leggings (16699) | 11.6 |  |  | 0.5 | 12.1 | 12.9 | 12.6 | 15.1 | 12.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Skirt (16694) | 10.6 |  |  | 0.5 | 11.1 | 11.8 | 11.6 | 13.7 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ashleaf Treads (278409) | 38.8 |  |  |  | 38.8 | 42.1 | 30.8 | 50.0 | 40.0 | top |  |
| 2 | Grovekeeper Treads (280990) | 34.9 |  |  | 3.4 | 38.3 | 40.9 | 32.9 | 48.6 | 39.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Stillwater Striders (278930) | 34.3 |  |  |  | 34.3 | 31.9 | 29.8 | 44.8 | 36.8 | top |  |
| 4 | Grovekeeper Treads (273899) | 30.5 |  |  | 3.4 | 34.0 | 36.2 | 29.2 | 42.9 | 34.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Foreststalker Treads (278480) | 32.9 |  |  |  | 32.9 | 31.1 | 29.0 | 42.6 | 35.1 | top |  |
| 6 | Boots of Hidden Tracks (278503) | 31.8 |  |  |  | 31.8 | 29.4 | 29.1 | 42.5 | 34.5 | top |  |
| 7 | Grovekeeper Sandals (280996) | 31.1 |  |  | 1.6 | 32.8 | 31.7 | 30.4 | 41.6 | 35.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Drudge Boots (21532) | 32.2 |  |  |  | 32.2 | 31.8 | 30.2 | 40.7 | 34.6 | top |  |
| 9 | Ash Covered Boots (18716) | 27.2 |  |  |  | 27.2 | 26.6 | 26.4 | 38.8 | 28.6 | top, guide |  |
| 10 | Grovewalker Treads (278211) | 31.0 |  |  |  | 31.0 | 30.5 | 22.0 | 38.2 | 33.0 | top |  |
| 11 | Summitrider Footpads (278274) | 32.4 |  |  |  | 32.4 | 36.0 | 20.3 | 37.8 | 34.3 | top |  |
| 12 | Feralheart Treads (226803) | 27.6 |  |  | 0.8 | 28.5 | 29.3 | 27.8 | 37.1 | 29.8 | top, guide |  |
| 13 | Grovekeeper Sandals (273891) | 27.1 |  |  | 1.6 | 28.7 | 27.8 | 26.7 | 36.4 | 30.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Grovekeeper Stompers (281002) | 25.6 |  |  | 5.5 | 31.1 | 33.5 | 25.1 | 35.6 | 32.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Boots of Ferocity (22472) | 25.7 |  |  |  | 25.7 | 25.7 | 24.8 | 35.0 | 26.4 | top, guide |  |
| 16 | Shadowcraft Boots (16711) | 25.3 |  |  | 1.3 | 26.6 | 25.5 | 22.8 | 34.5 | 28.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Defiler's Leather Boots (20186) | 24.5 |  |  | 2.4 | 27.0 | 26.7 | 25.9 | 33.8 | 28.5 | top |  |
| 18 | Mongoose Boots (18506) | 24.5 |  |  |  | 24.5 | 22.8 | 22.5 | 32.8 | 26.6 | top |  |
| 19 | Dunestalker's Boots (20715) | 25.0 |  |  |  | 25.0 | 23.7 | 22.9 | 32.4 | 26.7 | top |  |
| 20 | Grovekeeper Stompers (273887) | 22.7 |  |  | 5.5 | 28.1 | 30.3 | 22.7 | 32.2 | 29.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Dawn Treaders (19052) | 24.5 |  |  |  | 24.5 | 24.1 | 23.0 | 31.6 | 26.3 | top |  |
| 23 | Feralheart Walkers (226794) | 23.3 |  |  | 0.8 | 24.1 | 23.8 | 22.9 | 30.1 | 25.4 | top |  |
| 27 | Defiler's Lizardhide Boots (20167) | 22.6 |  |  | 0.5 | 23.1 | 23.3 | 22.6 | 29.0 | 24.3 | set partner |  |
| 30 | Cadaverous Walkers (14641) | 20.2 |  |  | 3.2 | 23.4 | 24.6 | 23.5 | 27.8 | 24.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 53 | Grovekeeper Boots (280967) | 18.4 |  |  |  | 18.4 | 19.6 | 19.2 | 22.4 | 19.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Defias Enforcer's Prowlers (287021) | 17.2 |  |  |  | 17.2 | 18.2 | 17.0 | 20.7 | 17.7 | unvalued: set not in the sim |  |
| 67 | Grovekeeper Boots (273895) | 16.2 |  |  |  | 16.2 | 17.2 | 16.9 | 19.7 | 16.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Feralheart Galoshes (226774) | 14.8 |  |  | 0.8 | 15.7 | 16.5 | 16.4 | 18.9 | 16.0 | set partner |  |
| 72 | Feralheart Sandals (226781) | 14.8 |  |  | 0.8 | 15.7 | 16.4 | 16.4 | 18.9 | 16.0 | set partner |  |
| 75 | Wildheart Boots (16715) | 13.5 |  |  | 1.3 | 14.8 | 15.5 | 15.4 | 17.7 | 15.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | The Postmaster's Treads (13391) | 9.8 |  |  | 2.2 | 12.0 | 12.8 | 12.5 | 14.6 | 12.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 97 | Dreadmist Sandals (16704) | 10.6 |  |  | 0.5 | 11.2 | 12.0 | 11.5 | 14.1 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Sandals (16691) | 8.1 |  |  | 0.5 | 8.6 | 9.1 | 9.0 | 10.5 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Magister's Boots (16682) | 7.4 |  |  | 0.5 | 7.9 | 8.4 | 8.3 | 9.6 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Stormcloth Boots (10039) | 7.2 |  |  |  | 7.2 | 7.8 | 7.5 | 9.1 | 7.6 | unvalued: set not in the sim |  |

## finger (40 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 19.1 |  |  |  | 19.1 | 17.1 | 13.1 | 27.7 | 20.9 | top, current | yes |
| 2 | The Uncertain Circle (278945) | 20.1 |  |  |  | 20.1 | 15.8 | 12.3 | 27.2 | 23.6 | top |  |
| 3 | Gloomrunner's Ring (278426) | 21.2 |  |  |  | 21.2 | 22.2 | 9.7 | 26.7 | 23.9 | top | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 18.1 |  |  |  | 18.1 | 16.0 | 12.2 | 26.4 | 19.8 | top |  |
| 5 | Band of Fallen Ambition (280212) | 21.7 |  |  |  | 21.7 | 22.2 | 8.4 | 25.8 | 23.8 | top |  |
| 6 | Tracker's Signet of Vigilance (275975) | 16.8 |  |  |  | 16.8 | 14.6 | 10.8 | 24.2 | 18.4 | top |  |
| 7 | Ring of Root and Star (278506) | 17.3 |  |  |  | 17.3 | 14.8 | 10.2 | 22.9 | 19.3 | top |  |
| 8 | Nordrassil's Ward (279518) | 14.8 |  |  |  | 14.8 | 15.7 | 14.8 | 22.7 | 15.1 | top, current |  |
| 9 | Cutthroat's Signet (272408) | 16.5 |  |  |  | 16.5 | 16.5 | 8.2 | 21.3 | 18.7 | top, guide |  |
| 10 | Initiate's Signet of Vigilance (275971) | 14.8 |  |  |  | 14.8 | 12.4 | 8.8 | 21.0 | 16.3 | top |  |
| 11 | Drakeclaw Band of Eluding (10795, suffix 1769) | 10.8 |  |  |  | 10.8 | 9.8 | 10.0 | 18.6 | 11.3 | top |  |
| 12 | Band of the Better Half (284716) | 16.0 |  |  |  | 16.0 | 13.0 | 7.6 | 18.5 | 18.2 | top |  |
| 13 | Ring of Awareness (272409) | 11.1 |  |  |  | 11.1 | 11.7 | 11.0 | 18.2 | 11.0 | top, guide |  |
| 14 | Don Julio's Band (19325) | 16.1 |  |  |  | 16.1 | 17.1 | 6.7 | 18.2 | 17.0 | top, guide |  |
| 15 | Warden's Signet of Ferocity (275981) | 15.4 |  |  |  | 15.4 | 17.4 | 7.8 | 17.8 | 16.8 | top |  |
| 16 | Ring of Last Light (278311) | 15.8 |  |  |  | 15.8 | 16.6 | 7.5 | 17.8 | 16.7 | top |  |
| 17 | Basaltus' Seal (278269) | 10.9 |  |  |  | 10.9 | 11.6 | 10.6 | 16.6 | 11.2 | top |  |
| 18 | Watcher's Signet of Ferocity (275976) | 14.3 |  |  |  | 14.3 | 16.2 | 6.8 | 16.4 | 15.6 | top |  |
| 19 | Band of the Steadfast Hero (22331) | 10.2 |  |  |  | 10.2 | 10.8 | 10.0 | 16.2 | 10.3 | top, guide |  |
| 20 | Ring of Binding (18813) | 10.5 |  |  |  | 10.5 | 9.5 | 7.6 | 16.0 | 10.9 | top |  |
| 21 | Tarnished Elven Ring (18500) | 12.2 |  |  |  | 12.2 | 12.6 | 4.5 | 15.3 | 13.6 | top |  |
| 22 | Naglering (11669) | 8.0 | 2.5 |  |  | 10.5 | 10.9 | 10.8 | 15.3 | 10.6 | top, guide |  |
| 23 | Ezra's Seal of Authenticity (276396) | 10.0 |  |  |  | 10.0 | 10.5 | 9.6 | 15.0 | 10.4 | top |  |
| 24 | Tracker's Signet of Ferocity (275972) | 13.1 |  |  |  | 13.1 | 14.9 | 5.8 | 15.0 | 14.3 | top |  |
| 25 | Myrmidon's Signet (2246) | 11.2 |  |  |  | 11.2 | 11.1 | 9.8 | 14.8 | 12.5 | top |  |
| 26 | Innervating Band (18701) | 10.0 |  |  |  | 10.0 | 8.7 | 8.4 | 14.6 | 11.7 | top |  |
| 27 | Initiate's Signet of Ferocity (275968) | 12.4 |  |  |  | 12.4 | 14.1 | 5.2 | 14.1 | 13.5 | top |  |
| 28 | Band of the Bound Wyrm (278395) | 12.0 |  |  |  | 12.0 | 14.0 | 3.2 | 13.7 | 13.3 | top |  |
| 30 | Signet of Darkhallow (278981) | 11.7 |  |  |  | 11.7 | 13.6 | 3.6 | 13.9 | 12.9 | top |  |
| 31 | Legionnaire's Band (19510) | 10.4 |  |  |  | 10.4 | 9.5 | 8.5 | 13.9 | 11.6 | top |  |
| 32 | Ring of Demonic Potency (18315) | 8.0 |  |  |  | 8.0 | 8.6 | 8.3 | 13.9 | 8.0 | top, guide |  |
| 33 | Purified Loop (278927) | 8.3 |  |  |  | 8.3 | 9.0 | 8.6 | 13.9 | 8.5 | top |  |
| 34 | Venomvessel Ring (280015) | 11.5 |  |  |  | 11.5 | 13.3 | 4.1 | 13.5 | 12.8 | top |  |
| 39 | Blackstone Ring (17713) | 11.1 |  |  |  | 11.1 | 12.6 | 3.9 | 12.4 | 12.0 | top |  |
| 44 | Band of Flesh (13373) | 8.8 |  |  |  | 8.8 | 9.1 | 8.2 | 11.6 | 9.8 | guide |  |
| 62 | Ouroboros Ring (260216) | 7.9 |  |  |  | 7.9 | 8.4 | 7.8 | 10.0 | 8.6 | guide |  |
| 73 | Thrall's Resolve (12544) | 6.9 |  |  |  | 6.9 | 7.1 | 6.8 | 8.5 | 7.3 | guide |  |
| 79 | Ring of Protection (15855) | 6.3 |  |  |  | 6.3 | 6.5 | 6.5 | 8.2 | 6.7 | guide |  |
| 108 | The Postmaster's Seal (13392) | 1.9 |  |  | 2.2 | 4.1 | 4.3 | 4.2 | 4.9 | 4.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 19.8 |  |  | 19.8 | 19.8 | 19.8 | 19.8 | 19.8 | top, guide |  |
| 2 | Seed of Eternity (278208) | 10.1 |  |  |  | 10.1 | 10.7 | 10.4 | 17.9 | 9.9 | top, current | yes |
| 3 | Defender's Grip Stabilizer (272440) | 8.9 |  |  |  | 8.9 | 9.2 | 9.3 | 17.5 | 8.0 | top, current | yes |
| 4 | Cannonball Runner (13382) | 3.6 | 13.0 |  |  | 16.6 | 17.2 | 13.2 | 16.9 | 16.9 | top, guide |  |
| 5 | Adaptive Combat Assistant (272437) | 8.2 | 5.4 |  |  | 13.6 | 10.5 | 6.8 | 14.8 | 15.2 | top, guide |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | 15.1 | 8.7 | top, guide: unmodelled use |  |
| 7 | Everlook Pathcarver (274759) | 1.0 | 11.6 |  |  | 12.6 | 12.7 | 12.5 | 12.4 | 13.0 | top |  |
| 8 | The Lion Horn of Stormwind (14557) | 5.5 | 2.2 |  |  | 7.7 | 7.8 | 7.9 | 12.9 | 7.1 | top, guide |  |
| 9 | Infernal Lasso (219345) | 0.0 | 12.9 |  |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | top |  |
| 10 | Arena Grand Master (19024) | 4.3 | 4.8 |  |  | 9.1 | 8.9 | 9.0 | 12.4 | 9.2 | top |  |
| 11 | Eye of the Beast (13968) | 4.3 | 7.2 |  |  | 11.5 | 10.8 | 9.2 | 11.8 | 11.3 | top |  |
| 12 | Blackhand's Breadth (13965) | 4.3 | 6.6 |  |  | 10.8 | 10.1 | 8.6 | 11.2 | 10.7 | top |  |
| 13 | Onyxia Blood Talisman (18406) | 5.7 |  |  |  | 5.7 | 5.7 | 5.7 | 11.0 | 5.1 | top |  |
| 14 | The Hanging Thread (278939) | 8.3 |  |  |  | 8.3 | 9.0 | 7.2 | 10.6 | 8.6 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 10.4 |  |  | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | top |  |
| 16 | Prism of Duality (278304) | 8.7 |  |  |  | 8.7 | 10.2 | 0.6 | 9.4 | 9.5 | top |  |
| 17 | Vigilance Charm (18370) | 2.1 | 7.8 |  |  | 9.9 | 10.0 | 9.4 | 9.9 | 9.9 | top, guide |  |
| 18 | Right Tusk of Umbrinoth (280573) | 8.2 |  |  |  | 8.2 | 5.0 | 1.3 | 9.4 | 9.8 | top |  |
| 19 | Defiler's Talisman (20072) | 3.9 | 4.4 |  |  | 8.3 | 8.8 | 8.4 | 9.8 | 8.9 | top, guide |  |
| 20 | Left Tusk of Umbrinoth (278990) | 8.0 |  |  |  | 8.0 | 9.4 | 0.5 | 8.6 | 8.7 | top |  |
| 21 | Smokey's Lighter (13171) | 0.0 | 9.0 |  |  | 9.0 | 9.0 | 9.0 | 9.0 | 9.0 | top |  |
| 22 | Smolderweb's Eye (13213) | 7.5 |  |  |  | 7.5 | 8.8 | 0.7 | 8.0 | 8.3 | top |  |
| 24 | Darkmoon Card: Heroism (19287) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 25 | Mark of Tyranny (13966) | 4.3 | 0.7 |  |  | 5.0 | 4.8 | 4.9 | 8.3 | 5.1 | guide |  |
| 27 | Defiler's Talisman (21115) | 3.2 | 3.3 |  |  | 6.5 | 6.9 | 6.6 | 7.8 | 7.0 | top |  |
| 29 | Frostwolf Insignia Rank 3 (17906) | 4.3 |  |  |  | 4.3 | 4.1 | 4.2 | 7.6 | 4.4 | unvalued: unmodelled use |  |
| 30 | Frostwolf Insignia Rank 4 (17907) | 4.3 |  |  |  | 4.3 | 4.1 | 4.2 | 7.6 | 4.4 | unvalued: unmodelled use |  |
| 31 | Frostwolf Insignia Rank 5 (17908) | 4.3 |  |  |  | 4.3 | 4.1 | 4.2 | 7.6 | 4.4 | unvalued: unmodelled use |  |
| 33 | Flamebreak Talisman (280071) | 0.1 | 7.0 |  |  | 7.2 | 7.0 | 7.0 | 7.2 | 7.1 | top |  |
| 37 | Force of Will (11810) | 2.7 | 0.3 |  |  | 3.1 | 3.1 | 3.2 | 5.7 | 2.8 | guide |  |
| 45 | Ultra-Flash Shadow Reflector (18639) | 2.9 |  |  |  | 2.9 | 3.2 | 2.5 | 4.4 | 2.7 | unvalued: unmodelled use |  |
| 48 | Heart of Wyrmthalak (22321) | 0.1 | 4.3 |  |  | 4.4 | 4.3 | 4.3 | 4.4 | 4.3 | guide |  |
| 49 | Smoking Heart of the Mountain (11811) | 1.4 | 2.5 |  |  | 3.9 | 4.0 | 3.7 | 4.4 | 4.0 | guide |  |
| 50 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | guide |  |
| 59 | Mark of the Chosen (17774) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | guide |  |
| 66 | Heart of the Scale (13164) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | guide |  |
| 67 | Bolt's Charged Eyeball (280032) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | guide |  |
| 68 | Hand of Justice (11815) | 1.2 | 0.4 |  |  | 1.5 | 1.6 | 1.2 | 1.5 | 1.5 | guide |  |
| 78 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.7 | 0.5 | 0.5 | 0.8 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.2 |  |  |  | 0.2 | 0.0 | 0.0 | 0.2 | 0.1 | unvalued: unmodelled use |  |
| 84 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 92 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (64 of 922 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 5.8 | 66.5 |  |  | 72.3 | 71.8 | 70.8 | 73.4 | 72.6 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 27.8 |  |  |  | 27.8 | 28.4 | 25.9 | 42.1 | 29.2 | top, top two-hand, current |  |
| 3 | Tuskblade Halberd (280059) | 27.3 |  |  |  | 27.3 | 20.8 | 13.4 | 35.0 | 32.3 | top, top two-hand, guide |  |
| 4 | Beastslayer's Trident (279910) | 24.0 |  |  |  | 24.0 | 23.1 | 10.2 | 30.9 | 27.1 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 21.7 |  |  |  | 21.7 | 19.7 | 18.1 | 29.7 | 24.5 | top, top two-hand |  |
| 6 | Strataspike (278614) | 20.7 |  |  |  | 20.7 | 17.8 | 15.8 | 28.5 | 23.1 | top, top two-hand |  |
| 7 | Unyielding Maul (18531) | 17.8 |  |  |  | 17.8 | 18.4 | 18.5 | 28.1 | 17.8 | top, top two-hand, guide |  |
| 8 | Ancient Verdict (278991) | 19.5 |  |  |  | 19.5 | 21.0 | 18.7 | 27.5 | 20.7 | top, top two-hand |  |
| 9 | Ice Barbed Spear (19106) | 19.2 |  |  |  | 19.2 | 17.7 | 16.2 | 26.5 | 21.8 | top, top two-hand |  |
| 10 | Thorium Poleaxe (250615) | 17.9 |  |  |  | 17.9 | 15.6 | 14.4 | 24.9 | 20.3 | top, top two-hand |  |
| 11 | Drazhuul, Harvester of Empires (278678) | 22.1 |  |  |  | 22.1 | 24.8 | 10.0 | 24.8 | 23.9 | top, top two-hand |  |
| 12 | Legionite Glaive (250619) | 20.0 |  |  |  | 20.0 | 19.6 | 10.1 | 24.3 | 21.9 | top, top two-hand |  |
| 13 | Bear Poking Stick (274419) | 16.9 |  |  |  | 16.9 | 14.7 | 13.5 | 23.6 | 19.2 | top, top two-hand |  |
| 14 | Impervious Giant (11921) | 20.1 |  |  |  | 20.1 | 21.0 | 10.0 | 23.5 | 21.4 | top, top two-hand, guide |  |
| 15 | Worldspine Maul (278427) | 19.3 |  |  |  | 19.3 | 19.9 | 15.9 | 23.4 | 20.6 | top, top two-hand |  |
| 16 | Soulrip Staff (278229) | 17.5 |  |  |  | 17.5 | 17.2 | 13.2 | 21.6 | 18.6 | top |  |
| 17 | Huntsman's Harpoon (22314) | 14.3 |  |  |  | 14.3 | 11.0 | 10.9 | 21.3 | 16.6 | top |  |
| 18 | Stormwraith's Talon (278220) | 16.7 |  |  |  | 16.7 | 13.0 | 8.1 | 20.8 | 19.2 | top, top one-hand |  |
| 19 | Fierce Mauler of the Champion (15266, suffix 990575) | 12.9 |  |  |  | 12.9 | 13.9 | 12.6 | 19.3 | 13.4 | top |  |
| 19 | Fierce Mauler of the Monkey (15266, suffix 635) | 14.4 |  |  |  | 14.4 | 13.1 | 12.4 | 20.8 | 16.7 | top |  |
| 20 | Brutehammer of the Champion (15267, suffix 990575) | 12.9 |  |  |  | 12.9 | 13.9 | 12.6 | 19.3 | 13.4 | top |  |
| 20 | Brutehammer of the Monkey (15267, suffix 635) | 14.4 |  |  |  | 14.4 | 13.1 | 12.4 | 20.8 | 16.7 | top |  |
| 21 | Headspike (10799) | 13.8 |  |  |  | 13.8 | 14.7 | 13.3 | 20.6 | 14.2 | top |  |
| 22 | Ironbark Staff (20220) | 17.0 |  |  |  | 17.0 | 16.2 | 12.8 | 20.5 | 17.6 | top |  |
| 23 | The Unstoppable Force (19323) | 17.9 |  |  |  | 17.9 | 17.2 | 12.4 | 20.5 | 18.3 | top, guide: unmodelled chance on hit |  |
| 25 | Magus Long Staff of the Monkey (15276, suffix 632) | 13.6 |  |  |  | 13.6 | 12.4 | 11.7 | 19.6 | 15.7 | top |  |
| 27 | Greenhammer (279261) | 14.9 |  |  |  | 14.9 | 15.8 | 7.3 | 18.8 | 16.8 | top, top one-hand, guide |  |
| 32 | Abysswalker Greathammer (280206) | 13.8 | 0.6 |  |  | 14.4 | 15.5 | 13.0 | 17.4 | 15.5 | top |  |
| 35 | Enchanted Battlehammer (12776) | 14.6 |  |  |  | 14.6 | 17.2 | 1.1 | 15.8 | 15.9 | top |  |
| 37 | Lord Valthalak's Staff of Command (22335) | 14.0 |  |  |  | 14.0 | 16.1 | 7.5 | 17.1 | 15.7 | top |  |
| 38 | Nature's Cull (281588) | 13.2 |  |  |  | 13.2 | 14.2 | 12.9 | 17.0 | 14.4 | top |  |
| 42 | Secare'alas, Edge of Shattering Skies (278461) | 12.0 | 1.9 |  |  | 13.8 | 15.8 | 5.1 | 15.6 | 15.1 | top one-hand, top |  |
| 50 | Dream's Divide (279513) | 10.8 |  |  |  | 10.8 | 12.5 | 4.1 | 12.7 | 12.0 | top one-hand |  |
| 52 | Edge of Obsession (278670) | 8.6 |  |  |  | 8.6 | 7.3 | 7.0 | 12.6 | 10.0 | top one-hand |  |
| 56 | Mastersmith's Hammer (18048) | 10.5 |  |  |  | 10.5 | 12.1 | 3.7 | 12.2 | 11.6 | top one-hand |  |
| 57 | Deceit (228162) | 7.2 |  |  |  | 7.2 | 7.4 | 7.2 | 11.6 | 7.7 | top one-hand |  |
| 58 | Bandalar's Grasp (278209) | 9.9 |  |  |  | 9.9 | 11.5 | 2.5 | 11.2 | 10.9 | top one-hand |  |
| 59 | Scarlet Kris (5267) | 8.0 |  |  |  | 8.0 | 7.3 | 6.9 | 11.5 | 9.3 | top one-hand |  |
| 60 | Shadowblade (2163) | 9.6 | 0.1 |  |  | 9.7 | 10.5 | 2.4 | 11.5 | 10.8 | top one-hand |  |
| 61 | Scout's Blade (19542) | 7.8 |  |  |  | 7.8 | 6.6 | 6.3 | 11.4 | 9.1 | top one-hand |  |
| 62 | Bagh Nakh (250618) | 7.8 |  |  |  | 7.8 | 6.6 | 6.3 | 11.4 | 9.1 | top one-hand |  |
| 68 | Tunnelweb Pincer (280085) | 7.7 |  |  |  | 7.7 | 7.0 | 6.0 | 10.5 | 8.6 | top one-hand |  |
| 74 | Swiftstrike Cudgel (11964) | 8.2 |  |  |  | 8.2 | 8.6 | 2.2 | 9.8 | 9.1 | top one-hand |  |
| 84 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 6.0 |  |  |  | 6.0 | 6.5 | 5.9 | 9.1 | 6.2 | top one-hand |  |
| 89 | Spire of the Stoneshaper (12532) | 6.4 |  |  |  | 6.4 | 7.3 | 6.6 | 8.9 | 7.4 | unvalued: unmodelled use |  |
| 92 | Flame Wrath (11809) | 7.6 | -0.8 |  |  | 6.8 | 7.5 | 6.3 | 8.9 | 7.6 | guide |  |
| 93 | Might of Hakkar (10838) | 7.2 |  |  |  | 7.2 | 8.2 | 3.8 | 8.8 | 8.0 | top one-hand |  |
| 100 | Timeworn Mace (18376) | 6.2 |  |  |  | 6.2 | 6.6 | 5.9 | 7.8 | 6.7 | top one-hand |  |
| 139 | Fist of Stone (17733) | 3.5 |  |  |  | 3.5 | 4.0 | 3.6 | 4.9 | 4.1 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Staff (10698) | 3.8 |  |  |  | 3.8 | 3.9 | 2.8 | 3.8 | 3.8 | unvalued: unmodelled use |  |
| 166 | Hammer of the Titans (12796) | 3.2 |  |  |  | 3.2 | 3.3 | 2.4 | 3.1 | 3.2 | unvalued: unmodelled chance on hit |  |
| 176 | Fist of the Damned (10804) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 2.7 | 1.2 | unvalued: unmodelled chance on hit |  |
| 191 | Eskhandar's Right Claw (18203) | 0.0 | -0.0 |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | set partner |  |
| 197 | Enchanted Azsharite Felbane Dagger (10697) | 1.7 |  |  |  | 1.7 | 1.8 | 1.3 | 1.7 | 1.7 | unvalued: unmodelled use |  |
| 212 | Fist of Stone (17943) | 0.9 |  |  |  | 0.9 | 0.9 | 1.0 | 1.1 | 0.9 | unvalued: unmodelled chance on hit |  |
| 228 | Smoldering Claw (12243) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.1 | 0.1 | unvalued: unmodelled chance on hit |  |
| 239 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 240 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 247 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 251 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.8 |  |  |  | 8.8 | 8.0 | 7.6 | 12.7 | 10.2 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 8.8 |  |  |  | 8.8 | 8.0 | 7.6 | 12.7 | 10.2 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 8.8 |  |  |  | 8.8 | 8.0 | 7.6 | 12.7 | 10.2 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 8.0 |  |  |  | 8.0 | 7.3 | 6.9 | 11.5 | 9.3 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 8.0 |  |  |  | 8.0 | 7.3 | 6.9 | 11.5 | 9.3 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 8.0 |  |  |  | 8.0 | 7.3 | 6.9 | 11.5 | 9.3 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 8.0 |  |  |  | 8.0 | 7.3 | 6.9 | 11.5 | 9.3 | top |  |
| 8 | Tome of Knowledge (13385) | 8.1 |  |  |  | 8.1 | 7.6 | 6.8 | 10.9 | 9.1 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 7.2 |  |  |  | 7.2 | 6.6 | 6.2 | 10.4 | 8.3 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 7.2 |  |  |  | 7.2 | 6.6 | 6.2 | 10.4 | 8.3 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 7.2 |  |  |  | 7.2 | 6.6 | 6.2 | 10.4 | 8.3 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 7.2 |  |  |  | 7.2 | 6.6 | 6.2 | 10.4 | 8.3 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 7.2 |  |  |  | 7.2 | 6.6 | 6.2 | 10.4 | 8.3 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 7.2 |  |  |  | 7.2 | 6.6 | 6.2 | 10.4 | 8.3 | top |  |
| 15 | Skull of Burning Shadows (13524) | 8.8 |  |  |  | 8.8 | 10.1 | 1.7 | 10.1 | 9.4 | top |  |
| 16 | Gossamer Rod of the Monkey (7557, suffix 605) | 6.4 |  |  |  | 6.4 | 5.8 | 5.5 | 9.2 | 7.4 | top |  |
| 17 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 6.4 |  |  |  | 6.4 | 5.8 | 5.5 | 9.2 | 7.4 | top |  |
| 18 | Gaea's Scepter of the Monkey (15983, suffix 605) | 6.4 |  |  |  | 6.4 | 5.8 | 5.5 | 9.2 | 7.4 | top |  |
| 19 | Scepter of Interminable Focus (22329) | 7.9 |  |  |  | 7.9 | 7.8 | 2.3 | 8.5 | 8.1 | top |  |
| 20 | Tome of the Darkspear Prophecy (272087) | 5.5 |  |  |  | 5.5 | 6.2 | 5.6 | 7.6 | 6.3 | top |  |
| 21 | Cloud Stone (17737) | 6.0 |  |  |  | 6.0 | 7.2 | 0.9 | 6.7 | 6.5 | top |  |
| 23 | Despair's End (278405) | 4.8 |  |  |  | 4.8 | 5.4 | 5.0 | 6.7 | 5.6 | top |  |
| 25 | Tome of the Darkspear Prophecy (272088) | 4.5 |  |  |  | 4.5 | 5.1 | 4.6 | 6.2 | 5.2 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 3.2 |  |  |  | 3.2 | 3.6 | 3.3 | 4.4 | 3.7 | unvalued: unmodelled use |  |
| 60 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -7.1 |  |  |  | -7.1 | -5.6 | -5.4 | -10.6 | -8.3 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | top, current | yes |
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

