# Shortlist: druid_bear_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c6edee5d73cec46c4d40`, in 3m35s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 434.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 434.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 5.6631, Dodge 4.4631, Hit 3.8172, Crit 2.2296, Defense 0.6983, Agility 0.4000
- below 8% hit: Hit 8.2948, Expertise 5.8434, Dodge 3.2667, Crit 2.9411, MeleeHaste 1.4774, Defense 0.6365
- above 8% hit: Dodge 4.3236, Crit 2.9051, Expertise 1.0342, MeleeHaste 0.8108, Defense 0.7427, Hit 0.5456
- below 440 Defense: Expertise 5.2257, Hit 2.9254, Dodge 2.7518, Crit 1.9220, Defense 0.8321, Stamina 0.3646
- above 440 Defense: Expertise 4.8977, Hit 4.5146, Dodge 2.4624, Crit 2.2044, MeleeHaste 0.5366, Defense 0.5159

## head (37 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hood of Fractured Halls (278972) | 41.2 |  |  |  | 41.2 | 49.5 | 36.4 | 37.4 | 39.8 | top |  |
| 2 | Grovekeeper Headdress (280986) | 41.8 |  |  | 5.6 | 47.4 | 45.0 | 46.5 | 47.2 | 42.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 44.6 |  |  |  | 44.6 | 46.7 | 41.4 | 41.4 | 41.2 | top |  |
| 4 | Roostkeeper's Visage (278273) | 45.1 |  |  |  | 45.1 | 44.0 | 40.1 | 46.4 | 41.1 | top |  |
| 5 | Mask of Festering Madness (278237) | 39.3 |  |  |  | 39.3 | 44.6 | 36.6 | 34.6 | 37.0 | top |  |
| 6 | Mask of the Dreadmother (278936) | 41.9 |  |  |  | 41.9 | 41.2 | 42.3 | 41.8 | 37.9 | top |  |
| 7 | Mask of the Unforgiven (13404) | 31.1 |  |  |  | 31.1 | 39.9 | 25.0 | 30.0 | 30.4 | top, guide |  |
| 8 | Outlaw's Collar (279253) | 37.8 |  |  |  | 37.8 | 38.1 | 39.7 | 35.0 | 35.3 | top, guide |  |
| 9 | Starsong Circlet (278457) | 30.6 |  |  |  | 30.6 | 38.3 | 23.9 | 28.9 | 30.2 | top |  |
| 10 | Feralheart Faceguard (226801) | 37.1 |  |  | 0.9 | 38.0 | 37.4 | 37.9 | 37.4 | 35.3 | top, guide |  |
| 11 | Grovekeeper Cowl (280998) | 29.1 |  |  | 3.3 | 32.4 | 36.1 | 28.8 | 31.7 | 31.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Helm of Fire (8348) | 21.4 | 13.7 |  |  | 35.1 | 35.0 | 36.0 | 33.0 | 33.2 | top |  |
| 13 | Grovekeeper Antlers (280992) | 34.4 |  |  | 0.7 | 35.1 | 35.6 | 35.5 | 33.4 | 32.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Warbear Helm (252485) | 35.1 |  |  |  | 35.1 | 34.7 | 35.0 | 33.7 | 33.0 | top, guide |  |
| 15 | Feralheart Cap (226792) | 32.0 |  |  | 0.9 | 32.9 | 34.1 | 34.2 | 30.9 | 30.7 | top |  |
| 16 | Tattered Leather Hood (18698) | 29.0 |  |  |  | 29.0 | 32.7 | 25.8 | 27.0 | 28.0 | top, guide |  |
| 17 | Shadowcraft Cap (16707) | 29.5 |  |  | 1.4 | 31.0 | 30.8 | 31.8 | 28.6 | 28.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Scarlet Executioner's Guise (284086) | 23.6 |  |  |  | 23.6 | 31.2 | 17.8 | 22.4 | 23.5 | top |  |
| 19 | Eye of Rend (12587) | 27.6 |  |  |  | 27.6 | 30.8 | 26.1 | 27.0 | 26.8 | top |  |
| 20 | Bone Ring Helm (14539) | 29.9 |  |  |  | 29.9 | 28.9 | 29.7 | 30.2 | 27.7 | top, guide |  |
| 21 | Ghostshroud (11925) | 29.2 |  |  |  | 29.2 | 29.0 | 29.9 | 26.7 | 26.9 | top |  |
| 22 | Shapeshifter's Helm (270117) | 28.2 |  |  |  | 28.2 | 27.9 | 29.7 | 27.0 | 24.9 | top |  |
| 23 | Felhide Cap (18325) | 27.7 |  |  |  | 27.7 | 26.9 | 28.6 | 24.4 | 24.9 | top |  |
| 24 | Supreme Crown of the Monkey (15439, suffix 638) | 26.8 |  |  |  | 26.8 | 26.4 | 27.7 | 24.5 | 24.6 | top |  |
| 25 | Defias Enforcer's Mask (287019) | 27.0 |  |  |  | 27.0 | 26.9 | 21.6 | 26.9 | 25.3 | guide: set not in the sim |  |
| 26 | Adventurer's Bandana of the Monkey (10261, suffix 635) | 25.9 |  |  |  | 25.9 | 25.5 | 26.7 | 23.7 | 23.7 | top |  |
| 31 | Stormrage Cover (16900) | 26.1 |  |  |  | 26.1 | 25.3 | 25.9 | 25.8 | 24.4 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Grovekeeper Cover (280977) | 24.2 |  |  |  | 24.2 | 23.5 | 23.8 | 24.4 | 23.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Feralheart Headdress (226786) | 22.1 |  |  | 0.9 | 22.9 | 23.3 | 23.4 | 22.9 | 21.8 | set partner |  |
| 45 | Feralheart Cowl (226773) | 21.7 |  |  | 0.9 | 22.6 | 23.0 | 23.0 | 22.6 | 21.4 | set partner |  |
| 56 | Wildheart Cowl (16720) | 18.0 |  |  | 1.4 | 19.4 | 19.5 | 19.2 | 19.7 | 18.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 12.0 |  |  | 0.9 | 12.9 | 12.7 | 13.0 | 13.2 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Devout Crown (16693) | 11.3 |  |  | 0.9 | 12.2 | 12.0 | 12.3 | 12.4 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | The Postmaster's Band (13390) | 10.2 |  |  | 1.3 | 11.5 | 11.5 | 11.7 | 11.7 | 10.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 106 | Magister's Crown (16686) | 10.2 |  |  | 0.9 | 11.1 | 11.2 | 11.4 | 11.4 | 10.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Twilight Cultist Cowl (20408) | 5.9 |  |  |  | 5.9 | 5.9 | 5.8 | 6.0 | 5.5 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 14.8 |  |  |  | 14.8 | 21.8 | 10.4 | 11.9 | 15.2 | top, current |  |
| 2 | Gorget of Remorse (278475) | 16.3 |  |  |  | 16.3 | 18.9 | 9.1 | 15.6 | 15.8 | top |  |
| 3 | Locket of Forbidden Love (279498) | 16.6 |  |  |  | 16.6 | 17.6 | 13.6 | 14.4 | 15.1 | top |  |
| 4 | Great Bear's Mark (278323) | 17.1 |  |  |  | 17.1 | 16.8 | 12.3 | 17.6 | 15.4 | top |  |
| 5 | Horn of Ve'han (275736) | 12.0 |  |  |  | 12.0 | 17.1 | 7.9 | 11.6 | 12.0 | top, guide |  |
| 6 | Skywarden Pendant (278298) | 12.3 |  |  |  | 12.3 | 17.1 | 10.3 | 9.6 | 12.1 | top |  |
| 7 | Onyxia Tooth Pendant (18404) | 11.6 |  |  |  | 11.6 | 16.6 | 9.5 | 9.6 | 11.9 | top |  |
| 8 | Oath of Elune (278538) | 15.9 |  |  |  | 15.9 | 14.0 | 15.6 | 15.0 | 12.9 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 13.1 |  |  |  | 13.1 | 13.4 | 14.2 | 10.7 | 11.9 | top, guide |  |
| 10 | Star of Mystaria (12103) | 7.4 |  |  |  | 7.4 | 13.1 | 3.3 | 6.4 | 8.4 | top |  |
| 11 | Beads of Ogre Might (22150) | 8.3 |  |  |  | 8.3 | 13.0 | 4.8 | 7.6 | 9.0 | top, guide |  |
| 12 | Talisman of Evasion (13177) | 11.9 |  |  |  | 11.9 | 10.4 | 12.6 | 9.9 | 8.3 | top, guide |  |
| 13 | Pendant of Celerity (22340) | 7.8 |  |  |  | 7.8 | 12.5 | 5.3 | 5.6 | 7.9 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 8.4 |  |  |  | 8.4 | 12.4 | 5.0 | 7.7 | 9.1 | top |  |
| 15 | Evil Eye Pendant (18381) | 10.9 |  |  |  | 10.9 | 10.8 | 12.4 | 9.9 | 8.7 | top, guide |  |
| 16 | Sentimental Locket (276740) | 6.8 |  |  |  | 6.8 | 11.0 | 3.2 | 5.3 | 7.2 | top |  |
| 17 | Medallion of Grand Marshal Morris (13091) | 9.5 |  |  |  | 9.5 | 8.6 | 9.8 | 10.9 | 7.6 | top, guide |  |
| 18 | Nacreous Shell Necklace (22403) | 6.3 |  |  |  | 6.3 | 10.6 | 3.1 | 5.5 | 7.0 | top |  |
| 19 | Scout's Medallion (19534) | 9.6 |  |  |  | 9.6 | 9.5 | 10.6 | 7.7 | 8.6 | top |  |
| 20 | Verek's Collar (11755) | 10.2 |  |  |  | 10.2 | 8.8 | 10.0 | 9.0 | 7.6 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 9.9 |  |  |  | 9.9 | 9.8 | 10.2 | 9.0 | 9.4 | top |  |
| 22 | Eskhandar's Collar (18205) | 8.4 |  |  | 1.1 | 9.5 | 10.1 | 9.8 | 9.3 | 9.4 | top |  |
| 23 | Riptide Pendant (278933) | 9.0 |  |  |  | 9.0 | 10.0 | 9.2 | 8.9 | 9.0 | top |  |
| 24 | Mark of Captivity (287024) | 8.7 |  |  |  | 8.7 | 8.2 | 8.6 | 9.5 | 7.8 | top |  |
| 26 | Whisperchain Amulet (278453) | 8.6 |  |  |  | 8.6 | 8.3 | 9.0 | 7.8 | 8.3 | top |  |
| 27 | Woven Ivy Necklace (19159) | 8.3 |  |  |  | 8.3 | 8.3 | 8.8 | 7.2 | 7.7 | top |  |
| 28 | Prismatic Pendant of the Champion (12048, suffix 990417) | 7.7 |  |  |  | 7.7 | 7.3 | 7.5 | 8.2 | 7.1 | top |  |
| 28 | Prismatic Pendant of the Monkey (12048, suffix 612) | 8.0 |  |  |  | 8.0 | 7.8 | 8.7 | 6.6 | 7.3 | top |  |
| 75 | Lei of Lilies (1315) | 3.5 |  |  |  | 3.5 | 3.2 | 3.4 | 3.6 | 3.5 | unvalued: unmodelled use |  |

## shoulder (37 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 37.0 |  |  | 5.6 | 42.7 | 41.9 | 42.8 | 42.5 | 39.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Doomwarden Spaulders (278987) | 40.0 |  |  |  | 40.0 | 39.4 | 33.8 | 41.1 | 36.2 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 31.8 |  |  | 5.6 | 37.5 | 36.7 | 37.5 | 37.5 | 34.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 36.7 |  |  |  | 36.7 | 35.7 | 37.1 | 37.0 | 32.8 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 31.2 |  |  |  | 31.2 | 35.3 | 28.7 | 28.0 | 29.7 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 32.3 |  |  | 1.7 | 34.1 | 34.2 | 34.7 | 31.9 | 31.7 | top, guide |  |
| 7 | Twin Fang Mantle (278660) | 31.3 |  |  |  | 31.3 | 34.1 | 30.0 | 29.4 | 29.6 | top |  |
| 8 | Darkspear Pauldrons (272105) | 31.3 |  |  |  | 31.3 | 32.0 | 33.5 | 27.6 | 28.4 | top, guide |  |
| 9 | Defiler's Lizardhide Shoulders (20175) | 29.9 |  |  | 1.3 | 31.2 | 31.4 | 31.6 | 29.9 | 29.1 | top |  |
| 10 | Auroral Epaulets (278607) | 22.0 |  |  |  | 22.0 | 31.5 | 14.9 | 20.2 | 22.3 | top |  |
| 11 | Grovekeeper Mantle (280993) | 30.0 |  |  | 0.7 | 30.7 | 30.8 | 30.7 | 29.6 | 28.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Pauldrons (226798) | 29.4 |  |  | 0.9 | 30.3 | 29.8 | 30.3 | 30.1 | 27.7 | top, guide |  |
| 13 | Truestrike Shoulders (12927) | 23.5 |  |  |  | 23.5 | 30.2 | 17.9 | 22.3 | 23.5 | top, guide |  |
| 14 | Shadowcraft Spaulders (16708) | 24.7 |  |  | 1.4 | 26.2 | 27.1 | 26.8 | 23.2 | 24.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Death's Clutch (14503) | 24.1 |  |  |  | 24.1 | 27.1 | 22.5 | 22.5 | 22.9 | top |  |
| 16 | Grovekeeper Mantle (273890) | 25.9 |  |  | 0.7 | 26.6 | 26.7 | 26.6 | 25.8 | 25.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Deepburn Mantle (278946) | 19.7 |  |  |  | 19.7 | 26.7 | 15.1 | 18.2 | 20.1 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 25.2 |  |  |  | 25.2 | 25.2 | 26.5 | 22.3 | 22.8 | top |  |
| 19 | Golden Mantle of the Dawn (19058) | 26.1 |  |  |  | 26.1 | 26.1 | 26.2 | 25.0 | 24.4 | top |  |
| 20 | Feralheart Spaulders (226778) | 20.5 |  |  | 0.9 | 21.4 | 25.6 | 17.9 | 20.8 | 21.1 | top |  |
| 21 | Feralheart Epaulets (226790) | 23.7 |  |  | 0.9 | 24.6 | 25.3 | 25.3 | 23.4 | 22.9 | top |  |
| 22 | Spaulders of the Unseen (13116) | 23.5 |  |  |  | 23.5 | 23.7 | 24.8 | 20.7 | 21.1 | top |  |
| 23 | Grovekeeper Shoulderpads (280999) | 21.2 |  |  | 3.3 | 24.5 | 24.3 | 23.8 | 24.2 | 23.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Dark Warder's Pauldrons (22241) | 22.9 |  |  |  | 22.9 | 23.3 | 23.6 | 20.8 | 20.9 | top |  |
| 26 | Stormshroud Shoulders (15058) | 22.8 |  |  | 0.3 | 23.1 | 22.2 | 23.2 | 21.3 | 20.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 29 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 22.4 |  |  |  | 22.4 | 22.0 | 23.0 | 20.8 | 20.6 | guide |  |
| 30 | Sunken Spaulders (278442) | 22.1 |  |  |  | 22.1 | 22.5 | 22.6 | 22.1 | 20.9 | top |  |
| 35 | Grovekeeper Shoulderpads (273886) | 18.6 |  |  | 3.3 | 22.0 | 21.8 | 21.3 | 21.6 | 20.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Pauldrons (280976) | 21.0 |  |  |  | 21.0 | 20.4 | 20.6 | 21.1 | 19.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Defias Enforcer's Shoulderpads (276741) | 18.9 |  |  |  | 18.9 | 19.3 | 18.6 | 19.0 | 18.0 | unvalued: set not in the sim |  |
| 52 | Grovekeeper Pauldrons (273894) | 18.4 |  |  |  | 18.4 | 17.9 | 18.1 | 18.5 | 17.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Feralheart Mantle (226785) | 17.1 |  |  | 0.9 | 18.0 | 17.7 | 17.7 | 18.2 | 16.9 | set partner |  |
| 62 | Wildheart Spaulders (16718) | 15.2 |  |  | 1.4 | 16.6 | 16.5 | 16.5 | 16.8 | 15.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Mantle (16701) | 11.0 |  |  | 0.9 | 11.9 | 11.6 | 11.9 | 12.1 | 11.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 8.2 |  |  | 0.9 | 9.1 | 9.1 | 9.3 | 9.2 | 8.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Mantle (16695) | 7.5 |  |  | 0.9 | 8.3 | 8.5 | 8.5 | 8.5 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Twilight Cultist Mantle (20406) | 5.5 |  |  |  | 5.5 | 5.5 | 5.3 | 5.5 | 5.0 | unvalued: set not in the sim |  |

## back (29 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 20.4 |  |  |  | 20.4 | 26.2 | 17.3 | 17.0 | 19.8 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 24.5 |  |  |  | 24.5 | 24.3 | 16.9 | 24.9 | 21.6 | top |  |
| 3 | Regent's Veil (278550) | 20.3 |  |  |  | 20.3 | 24.0 | 16.7 | 20.2 | 19.9 | top, current |  |
| 4 | Cloak of the Unerring (278412) | 19.0 |  |  |  | 19.0 | 23.8 | 15.7 | 17.4 | 18.8 | top |  |
| 5 | Eskhandar's Pelt (18204) | 15.7 |  |  | 1.1 | 16.8 | 21.9 | 13.8 | 15.7 | 17.1 | top |  |
| 6 | Shifting Cloak (18511) | 18.6 |  |  |  | 18.6 | 17.5 | 19.6 | 14.8 | 15.2 | top |  |
| 7 | Stalwart Cloak (272415) | 15.0 |  |  |  | 15.0 | 18.9 | 11.5 | 14.2 | 15.2 | top, guide |  |
| 8 | Howler's Furs (272414) | 13.4 |  |  |  | 13.4 | 18.0 | 9.7 | 12.6 | 13.7 | top, guide |  |
| 9 | Astral Veil (278539) | 12.7 |  |  |  | 12.7 | 17.3 | 9.0 | 11.8 | 13.0 | top |  |
| 10 | Phantom Commander Cloak (278259) | 15.0 |  |  |  | 15.0 | 15.6 | 16.5 | 12.0 | 13.1 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 15.5 |  |  |  | 15.5 | 15.8 | 16.1 | 14.3 | 14.4 | top |  |
| 12 | Decayer's Drape (278270) | 11.6 |  |  |  | 11.6 | 16.0 | 7.6 | 10.3 | 11.5 | top |  |
| 13 | Redoubt Cloak (18495) | 14.5 |  |  |  | 14.5 | 13.4 | 14.5 | 15.6 | 12.8 | top, guide |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 14.8 |  |  |  | 14.8 | 14.7 | 15.1 | 13.9 | 13.9 | top, guide |  |
| 15 | Drape of the Black Thorn (278215) | 14.3 |  |  |  | 14.3 | 15.0 | 14.4 | 14.2 | 13.9 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 13.8 |  |  |  | 13.8 | 13.8 | 14.9 | 11.8 | 12.5 | top |  |
| 17 | Predator's Shroud (287044) | 13.6 |  |  |  | 13.6 | 13.4 | 13.9 | 12.6 | 12.7 | top |  |
| 18 | Deathguard's Cloak (20068) | 13.5 |  |  |  | 13.5 | 13.8 | 13.4 | 13.0 | 12.8 | top |  |
| 19 | Pale Moon Cloak (18734) | 13.1 |  |  |  | 13.1 | 13.7 | 11.5 | 12.3 | 12.6 | top |  |
| 20 | The Emperor's New Cape (11930) | 12.9 |  |  |  | 12.9 | 12.5 | 13.3 | 12.1 | 12.1 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 11.4 |  |  |  | 11.4 | 13.1 | 9.6 | 11.1 | 11.4 | top |  |
| 22 | Fel Cape (279269) | 12.6 |  |  |  | 12.6 | 12.7 | 13.0 | 12.5 | 12.2 | top |  |
| 23 | Bloodmoon Cloak (12967) | 12.4 |  |  |  | 12.4 | 11.5 | 12.2 | 13.0 | 11.4 | top |  |
| 25 | Cape of the Black Baron (13340) | 11.9 |  |  |  | 11.9 | 12.6 | 12.8 | 10.0 | 10.7 | top |  |
| 26 | Blisterbane Wrap (12552) | 11.8 |  |  |  | 11.8 | 11.7 | 12.8 | 9.5 | 10.4 | top |  |
| 28 | Chromatic Cloak (18509) | 12.4 |  |  |  | 12.4 | 12.0 | 12.7 | 11.4 | 11.6 | top |  |
| 29 | Drape of the Black March (278917) | 11.4 |  |  |  | 11.4 | 12.2 | 12.3 | 11.0 | 10.9 | top |  |
| 30 | Cloak of Warding (18413) | 11.7 |  |  |  | 11.7 | 11.2 | 11.9 | 12.2 | 10.1 | top, guide |  |
| 31 | Phantasmal Cloak (18689) | 12.0 |  |  |  | 12.0 | 11.9 | 11.6 | 12.1 | 11.5 | top |  |

## chest (39 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 48.4 |  |  |  | 48.4 | 58.3 | 39.2 | 41.2 | 45.0 | top |  |
| 2 | Tunic of the Restless (278449) | 46.1 |  |  |  | 46.1 | 51.2 | 43.3 | 40.4 | 43.1 | top |  |
| 3 | Grovekeeper Armor (280988) | 45.4 |  |  | 5.6 | 51.0 | 50.2 | 51.1 | 50.7 | 47.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Vest of the Lightless Sky (278509) | 42.6 |  |  |  | 42.6 | 48.8 | 40.7 | 39.2 | 40.6 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 43.7 |  |  |  | 43.7 | 48.6 | 41.6 | 39.3 | 41.1 | top |  |
| 6 | Dreambound Husk (278429) | 47.6 |  |  |  | 47.6 | 47.5 | 47.7 | 47.9 | 42.9 | top |  |
| 7 | Dawn Armor (252483) | 38.5 |  |  |  | 38.5 | 44.4 | 38.3 | 32.5 | 35.4 | top |  |
| 8 | Feralheart Armor (226804) | 42.3 |  |  | 0.9 | 43.2 | 42.5 | 43.2 | 42.6 | 39.9 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 41.7 |  |  | 0.7 | 42.4 | 42.7 | 43.1 | 39.8 | 39.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Grovekeeper Vest (281000) | 33.7 |  |  | 3.3 | 37.0 | 42.1 | 32.2 | 36.0 | 36.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Tunic (16721) | 34.7 |  |  | 1.4 | 36.1 | 39.7 | 34.9 | 32.2 | 33.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 34.8 |  |  | 0.9 | 35.6 | 36.7 | 36.7 | 33.7 | 33.2 | top |  |
| 13 | Timbermaw Tunic (252484) | 33.3 |  |  |  | 33.3 | 35.6 | 34.3 | 30.9 | 30.7 | top, guide |  |
| 14 | Songbird Blouse (13378) | 34.9 |  |  |  | 34.9 | 34.3 | 35.0 | 34.9 | 31.7 | top, guide |  |
| 15 | Ghansurok Hide Tunic (275708) | 31.5 |  |  |  | 31.5 | 31.4 | 32.8 | 28.0 | 28.7 | top |  |
| 16 | Defias Enforcer's Chest (287020) | 30.1 |  |  |  | 30.1 | 30.6 | 31.0 | 27.4 | 27.5 | top, unvalued: set not in the sim |  |
| 17 | Hyena Hide Jerkin (18478) | 30.0 |  |  |  | 30.0 | 29.4 | 30.9 | 29.2 | 26.6 | top |  |
| 18 | Demonhide Harness (278608) | 30.7 |  |  |  | 30.7 | 30.6 | 30.8 | 30.7 | 29.0 | top |  |
| 19 | Adventurer's Tunic of the Beast (10264, suffix 990594) | 29.5 |  |  |  | 29.5 | 29.3 | 29.6 | 28.3 | 27.5 | top |  |
| 19 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 29.5 |  |  |  | 29.5 | 28.7 | 28.8 | 30.6 | 27.1 | top |  |
| 19 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 29.9 |  |  |  | 29.9 | 29.5 | 30.7 | 27.7 | 27.5 | top |  |
| 20 | Supreme Breastplate of the Beast (15442, suffix 990594) | 29.5 |  |  |  | 29.5 | 29.3 | 29.6 | 28.3 | 27.5 | top |  |
| 20 | Supreme Breastplate of the Champion (15442, suffix 990595) | 29.5 |  |  |  | 29.5 | 28.7 | 28.8 | 30.6 | 27.1 | top |  |
| 20 | Supreme Breastplate of the Monkey (15442, suffix 638) | 29.9 |  |  |  | 29.9 | 29.5 | 30.7 | 27.7 | 27.5 | top |  |
| 21 | Mighty Tunic of the Champion (10151, suffix 990575) | 28.8 |  |  |  | 28.8 | 28.0 | 28.1 | 29.9 | 26.4 | top |  |
| 22 | Robe of Withered Boughs (278236) | 21.0 |  |  |  | 21.0 | 29.7 | 14.3 | 19.4 | 21.6 | top |  |
| 23 | Nightshade Tunic of the Champion (10220, suffix 990575) | 28.5 |  |  |  | 28.5 | 27.7 | 27.9 | 29.6 | 26.1 | top |  |
| 24 | Grand Breastplate of the Champion (15195, suffix 990575) | 28.3 |  |  |  | 28.3 | 27.5 | 27.7 | 29.4 | 26.0 | top |  |
| 25 | Grovekeeper Chestguard (280974) | 29.1 |  |  |  | 29.1 | 28.3 | 28.6 | 29.3 | 27.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 27 | Cadaverous Armor (14637) | 27.1 |  |  | 1.8 | 28.9 | 29.0 | 27.8 | 28.4 | 26.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 35 | Feralheart Embrace (226783) | 26.4 |  |  | 0.9 | 27.3 | 26.8 | 27.0 | 27.5 | 25.7 | set partner |  |
| 45 | Stormshroud Armor (15056) | 24.3 |  |  | 0.3 | 24.6 | 24.8 | 25.4 | 22.3 | 21.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 49 | Feralheart Vest (226776) | 23.7 |  |  | 0.9 | 24.6 | 24.5 | 23.8 | 24.4 | 22.7 | set partner |  |
| 56 | Wildheart Vest (16706) | 21.2 |  |  | 1.4 | 22.6 | 22.4 | 22.4 | 22.9 | 21.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Robe (16700) | 15.6 |  |  | 0.9 | 16.5 | 16.2 | 16.2 | 16.5 | 15.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | The Postmaster's Tunic (13388) | 12.8 |  |  | 1.3 | 14.2 | 13.9 | 14.2 | 14.4 | 13.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Robe (16690) | 13.0 |  |  | 0.9 | 13.9 | 13.7 | 14.0 | 14.2 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 11.6 |  |  | 0.9 | 12.5 | 12.5 | 12.7 | 12.7 | 11.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 7.3 |  |  |  | 7.3 | 7.2 | 7.1 | 7.3 | 6.7 | unvalued: set not in the sim |  |

## wrist (33 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 25.7 |  |  |  | 25.7 | 32.4 | 22.0 | 22.0 | 24.9 | top, current |  |
| 2 | Destructive Bindings (278948) | 23.7 |  |  |  | 23.7 | 30.4 | 21.2 | 21.3 | 23.6 | top |  |
| 3 | Stillwind's Bindings (278502) | 22.9 |  |  |  | 22.9 | 27.2 | 20.4 | 20.2 | 21.9 | top |  |
| 4 | Astral Bindings (278300) | 25.7 |  |  |  | 25.7 | 25.1 | 21.2 | 26.3 | 23.2 | top |  |
| 5 | Blackmist Armguards (12966) | 17.9 |  |  |  | 17.9 | 21.7 | 14.1 | 16.7 | 17.8 | top, guide |  |
| 6 | Forest Stalker's Bracers (19587) | 20.6 |  |  |  | 20.6 | 21.1 | 21.6 | 18.3 | 18.8 | top |  |
| 7 | Bands of the Abyss (278435) | 19.5 |  |  |  | 19.5 | 19.8 | 20.4 | 17.4 | 17.7 | top |  |
| 8 | Feralheart Wristguards (226796) | 18.7 |  |  | 0.9 | 19.6 | 19.2 | 19.6 | 19.6 | 18.2 | top, guide |  |
| 9 | Dreamsap Wristguards (278542) | 14.8 |  |  |  | 14.8 | 19.1 | 11.4 | 14.0 | 14.8 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 18.1 |  |  |  | 18.1 | 18.5 | 18.9 | 16.0 | 16.4 | top |  |
| 11 | Magistrate's Cuffs (18726) | 17.1 |  |  |  | 17.1 | 16.1 | 17.0 | 18.2 | 15.3 | top |  |
| 12 | Shadowcraft Bracers (16710) | 15.2 |  |  | 1.4 | 16.6 | 16.6 | 17.5 | 14.7 | 15.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Feralheart Bands (226788) | 15.7 |  |  | 0.9 | 16.6 | 16.9 | 16.9 | 15.8 | 15.5 | top |  |
| 14 | Yeti Hide Bracers (19113) | 16.8 |  |  |  | 16.8 | 16.6 | 16.9 | 15.9 | 15.7 | top |  |
| 15 | Bracers of the Eclipse (18375) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | 15.3 | 15.2 | top |  |
| 16 | Wristguards of Renown (22204) | 16.2 |  |  |  | 16.2 | 16.4 | 16.5 | 15.1 | 15.0 | top |  |
| 17 | Malefic Bracers (18700) | 16.3 |  |  |  | 16.3 | 15.6 | 16.4 | 15.9 | 15.0 | top, guide |  |
| 18 | Black Court Bindings (279047) | 12.1 |  |  |  | 12.1 | 16.2 | 8.6 | 11.3 | 12.4 | top |  |
| 19 | Moonwake Bands (278210) | 11.5 |  |  |  | 11.5 | 15.6 | 8.0 | 10.7 | 11.9 | top |  |
| 20 | Deepfury Bracers (13120) | 14.7 |  |  |  | 14.7 | 15.0 | 15.6 | 12.8 | 13.2 | top |  |
| 21 | Darkwater Bracers of the Monkey (10800, suffix 609) | 14.7 |  |  |  | 14.7 | 14.1 | 15.1 | 13.0 | 13.3 | top |  |
| 21 | Darkwater Bracers of the Monkey (10800, suffix 610) | 14.6 |  |  |  | 14.6 | 14.0 | 14.9 | 13.1 | 13.4 | top |  |
| 22 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 14.2 |  |  |  | 14.2 | 13.9 | 14.7 | 13.0 | 13.0 | top |  |
| 23 | War Painted Cuffs (277222) | 13.6 |  |  |  | 13.6 | 12.9 | 13.6 | 14.5 | 12.0 | top |  |
| 24 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 13.6 |  |  |  | 13.6 | 13.2 | 13.3 | 14.1 | 12.5 | top |  |
| 24 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 14.0 |  |  |  | 14.0 | 13.8 | 14.4 | 12.8 | 12.8 | top |  |
| 25 | Mighty Armsplints of the Champion (10147, suffix 990421) | 13.5 |  |  |  | 13.5 | 13.1 | 13.2 | 14.0 | 12.4 | top |  |
| 47 | Feralheart Wraps (226775) | 10.3 |  |  | 0.9 | 11.2 | 11.0 | 11.1 | 11.3 | 10.6 | set partner |  |
| 48 | Feralheart Bindings (226782) | 10.3 |  |  | 0.9 | 11.2 | 11.0 | 11.1 | 11.3 | 10.6 | set partner |  |
| 58 | Wildheart Bracers (16714) | 7.6 |  |  | 1.4 | 9.1 | 9.5 | 9.1 | 9.2 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Dreadmist Bracers (16703) | 6.9 |  |  | 0.9 | 7.7 | 7.5 | 7.8 | 7.9 | 7.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Bracers (16697) | 5.8 |  |  | 0.9 | 6.7 | 6.5 | 6.7 | 6.8 | 6.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Bindings (16683) | 5.5 |  |  | 0.9 | 6.4 | 6.5 | 6.3 | 6.3 | 6.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 36.1 |  |  | 5.6 | 41.7 | 41.0 | 36.0 | 42.6 | 38.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Gloves of Bitter Service (278464) | 37.3 |  |  |  | 37.3 | 41.8 | 29.5 | 37.6 | 34.6 | top |  |
| 3 | Talons of the Iron Raven (279503) | 41.4 |  |  |  | 41.4 | 41.8 | 32.3 | 40.4 | 36.9 | top |  |
| 4 | Mooncrusher Handguards (278924) | 36.9 |  |  |  | 36.9 | 36.3 | 31.3 | 37.8 | 33.5 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 30.5 |  |  | 5.6 | 36.1 | 35.6 | 31.4 | 36.8 | 33.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Songwood Grasps (278941) | 23.9 |  |  |  | 23.9 | 33.5 | 18.2 | 22.3 | 24.7 | top |  |
| 7 | Godhunter Grips (278390) | 30.6 |  |  |  | 30.6 | 33.3 | 29.6 | 27.9 | 28.8 | top |  |
| 8 | Gloves of Stolen Divinity (280209) | 30.4 |  |  |  | 30.4 | 31.5 | 32.1 | 27.4 | 28.0 | top |  |
| 9 | Raider Gloves (272099) | 29.8 |  |  |  | 29.8 | 30.2 | 31.2 | 26.5 | 27.2 | top |  |
| 10 | Feralheart Grips (226802) | 29.8 |  |  | 0.9 | 30.6 | 29.0 | 30.7 | 29.2 | 26.1 | top, guide |  |
| 11 | Grovekeeper Mitts (280997) | 28.0 |  |  | 0.7 | 28.7 | 28.9 | 29.3 | 26.7 | 26.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Raider Gloves (272100) | 25.5 |  |  |  | 25.5 | 25.9 | 26.7 | 22.7 | 23.3 | top, guide |  |
| 13 | Quickdraw Gloves (18377) | 25.5 |  |  |  | 25.5 | 24.6 | 26.0 | 24.7 | 21.9 | top |  |
| 14 | Grovekeeper Mitts (273889) | 24.5 |  |  | 0.7 | 25.2 | 25.4 | 25.8 | 23.5 | 23.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Vaelorian's Clutches (278264) | 24.6 |  |  |  | 24.6 | 24.8 | 25.3 | 22.6 | 22.6 | top |  |
| 16 | Plaguebat Fur Gloves (18744) | 24.5 |  |  |  | 24.5 | 23.4 | 25.1 | 22.8 | 21.8 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 23.4 |  |  |  | 23.4 | 23.1 | 24.2 | 21.6 | 21.5 | top, guide |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 23.4 |  |  |  | 23.4 | 23.0 | 24.1 | 21.7 | 21.5 | top |  |
| 18 | Timbermaw Brawlers (19049) | 22.9 |  |  |  | 22.9 | 23.6 | 23.2 | 21.3 | 21.2 | top |  |
| 19 | Shadowcraft Gloves (16712) | 20.8 |  |  | 1.4 | 22.2 | 22.4 | 22.7 | 20.5 | 20.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Grovekeeper Grips (281003) | 18.9 |  |  | 3.3 | 22.2 | 21.7 | 21.9 | 22.4 | 21.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Feralheart Fists (226793) | 20.8 |  |  | 0.9 | 21.7 | 22.1 | 22.2 | 20.4 | 20.1 | top |  |
| 22 | Devilsaur Gauntlets (15063) | 17.5 |  |  | 3.8 | 21.3 | 22.2 | 21.4 | 21.2 | 20.5 | top |  |
| 23 | Panic Hands (260211) | 21.7 |  |  |  | 21.7 | 21.9 | 22.1 | 20.2 | 20.1 | top |  |
| 24 | Stormshroud Gloves (21278) | 16.3 |  |  | 0.3 | 16.6 | 21.8 | 13.7 | 15.5 | 16.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 25 | Grovekeeper Handguards (280965) | 21.1 |  |  |  | 21.1 | 21.3 | 21.5 | 20.9 | 20.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 31 | Grovekeeper Grips (273885) | 16.6 |  |  | 3.3 | 19.9 | 19.5 | 19.7 | 20.1 | 19.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Cadaverous Gloves (14640) | 17.7 |  |  | 1.8 | 19.6 | 20.0 | 18.8 | 19.8 | 18.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Grovekeeper Handguards (273893) | 18.8 |  |  |  | 18.8 | 19.1 | 19.2 | 18.6 | 18.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Dreadmist Wraps (16705) | 13.3 |  |  | 0.9 | 14.2 | 18.3 | 10.8 | 13.5 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Feralheart Hands (226777) | 14.1 |  |  | 0.9 | 15.0 | 14.7 | 14.8 | 15.2 | 14.1 | set partner |  |
| 70 | Feralheart Gauntlets (226784) | 13.7 |  |  | 0.9 | 14.6 | 14.4 | 14.4 | 14.8 | 13.8 | set partner |  |
| 93 | Wildheart Gloves (16717) | 9.9 |  |  | 1.4 | 11.3 | 11.4 | 11.2 | 11.4 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Magister's Gloves (16684) | 7.7 |  |  | 0.9 | 8.6 | 8.5 | 8.7 | 8.8 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Gloves (16692) | 7.7 |  |  | 0.9 | 8.6 | 8.5 | 8.6 | 8.8 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 37.2 |  |  |  | 37.2 | 36.7 | 39.2 | 35.6 | 32.5 | top, current |  |
| 2 | Lover's Guile (278965) | 32.1 |  |  |  | 32.1 | 37.7 | 29.1 | 28.5 | 30.7 | top |  |
| 3 | Moonsplitter Cord (278308) | 26.1 |  |  |  | 26.1 | 31.9 | 25.4 | 21.9 | 24.4 | top |  |
| 4 | Feralheart Waistguard (226797) | 26.6 |  |  | 0.9 | 27.5 | 26.9 | 27.8 | 27.5 | 24.8 | top, guide |  |
| 5 | Shifter's Belt (272396) | 26.0 |  |  |  | 26.0 | 26.5 | 27.2 | 23.0 | 23.7 | top, guide |  |
| 6 | Wildkeeper's Cord (278204) | 20.8 |  |  |  | 20.8 | 27.2 | 15.7 | 19.7 | 21.0 | top |  |
| 7 | Feralheart Girdle (226789) | 22.1 |  |  | 0.9 | 23.0 | 26.4 | 21.1 | 21.3 | 22.1 | top, guide |  |
| 8 | Winterhide Cinch (278616) | 25.2 |  |  |  | 25.2 | 26.2 | 21.3 | 24.8 | 23.7 | top |  |
| 9 | Veilpiercer Girdle (280070) | 23.2 |  |  |  | 23.2 | 22.3 | 23.9 | 23.6 | 20.4 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 22.7 |  |  |  | 22.7 | 22.1 | 23.2 | 21.3 | 21.1 | top, guide |  |
| 11 | Nagmara's Whipping Belt (11866) | 21.2 |  |  |  | 21.2 | 20.4 | 21.0 | 22.6 | 18.8 | top |  |
| 12 | Belt of the Trickster (22325) | 21.1 |  |  |  | 21.1 | 21.2 | 22.5 | 18.4 | 19.0 | top |  |
| 13 | Vosh'gajin's Strand (13962) | 22.0 |  |  |  | 22.0 | 20.9 | 22.4 | 20.9 | 18.1 | top |  |
| 14 | Might of the Timbermaw (19044) | 21.6 |  |  |  | 21.6 | 22.3 | 21.9 | 19.9 | 20.0 | top |  |
| 15 | Frostbite Girdle (14502) | 21.1 |  |  |  | 21.1 | 21.0 | 21.8 | 19.4 | 19.5 | top |  |
| 16 | Shadowcraft Belt (16713) | 19.6 |  |  | 1.4 | 21.1 | 21.3 | 21.6 | 19.4 | 19.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Serpentine Sash (13118) | 21.0 |  |  |  | 21.0 | 21.0 | 21.5 | 19.3 | 19.4 | top |  |
| 18 | Girdle of Beastial Fury (11686) | 20.2 |  |  |  | 20.2 | 20.3 | 19.7 | 21.2 | 18.4 | top |  |
| 19 | Defiler's Leather Girdle (20190) | 18.4 |  |  | 1.7 | 20.1 | 21.1 | 20.2 | 19.9 | 19.2 | top |  |
| 20 | Cadaverous Belt (14636) | 19.0 |  |  | 1.8 | 20.9 | 20.5 | 20.1 | 20.2 | 19.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 21 | Cloudrunner Girdle (13252) | 19.9 |  |  |  | 19.9 | 20.5 | 20.5 | 18.0 | 18.1 | top, guide |  |
| 22 | Frostwolf Leather Belt (19089) | 20.4 |  |  |  | 20.4 | 20.4 | 20.5 | 19.3 | 19.0 | top |  |
| 24 | Hivethrasher's Girdle (275614) | 19.3 |  |  |  | 19.3 | 18.6 | 19.3 | 18.5 | 18.2 | guide |  |
| 33 | Defiler's Lizardhide Girdle (20171) | 15.5 |  |  | 1.3 | 16.7 | 17.4 | 17.4 | 16.6 | 15.9 | set partner |  |
| 35 | Feralheart Sash (226772) | 15.4 |  |  | 0.9 | 16.3 | 16.8 | 16.9 | 16.2 | 15.5 | set partner |  |
| 53 | Feralheart Cord (226780) | 13.9 |  |  | 0.9 | 14.8 | 14.5 | 14.6 | 15.0 | 14.0 | set partner |  |
| 62 | Wildheart Belt (16716) | 12.0 |  |  | 1.4 | 13.4 | 13.3 | 13.4 | 13.6 | 12.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Belt (16702) | 7.9 |  |  | 0.9 | 8.8 | 8.7 | 8.8 | 8.9 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Belt (16685) | 6.5 |  |  | 0.9 | 7.4 | 7.5 | 7.5 | 7.5 | 7.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Belt (16696) | 5.8 |  |  | 0.9 | 6.6 | 6.8 | 6.9 | 6.8 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 44.6 |  |  | 5.6 | 50.2 | 49.7 | 50.7 | 49.1 | 46.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 47.8 |  |  |  | 47.8 | 47.2 | 43.5 | 47.2 | 43.0 | top, guide |  |
| 3 | Dusksong Dungarees (278294) | 46.8 |  |  |  | 46.8 | 46.6 | 43.5 | 41.7 | 42.4 | top |  |
| 4 | Nightsaber Leggings (279488) | 42.7 |  |  |  | 42.7 | 46.6 | 40.8 | 38.5 | 40.2 | top, current |  |
| 5 | Leggings of the White Summit (278319) | 38.2 |  |  |  | 38.2 | 44.4 | 33.4 | 37.2 | 37.7 | top |  |
| 6 | Grovekeeper Leggings (273896) | 38.2 |  |  | 5.6 | 43.8 | 43.4 | 44.2 | 42.9 | 40.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Leggings of Forgotten Duty (278248) | 42.0 |  |  |  | 42.0 | 41.2 | 39.1 | 44.1 | 37.7 | top |  |
| 8 | Outrider's Leather Pants (22740) | 40.8 |  |  |  | 40.8 | 40.9 | 42.9 | 37.1 | 37.6 | top |  |
| 9 | Feralheart Legguards (226799) | 39.0 |  |  | 0.9 | 39.9 | 38.9 | 39.9 | 40.4 | 36.5 | top, guide |  |
| 10 | Plaguehound Leggings (18736) | 33.3 |  |  |  | 33.3 | 38.0 | 31.9 | 28.7 | 31.0 | top |  |
| 11 | Grovekeeper Kilt (280995) | 36.9 |  |  | 0.7 | 37.6 | 37.9 | 38.0 | 35.8 | 35.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Warstrife Leggings (11821) | 35.1 |  |  |  | 35.1 | 33.0 | 35.0 | 33.7 | 30.2 | top, guide |  |
| 13 | Outrider's Lizardhide Pants (22741) | 34.4 |  |  |  | 34.4 | 34.8 | 34.6 | 33.5 | 32.3 | top, guide |  |
| 14 | Blademaster Leggings (12963) | 31.5 |  |  |  | 31.5 | 34.7 | 28.1 | 27.0 | 27.0 | top |  |
| 15 | Grovekeeper Kilt (273888) | 32.4 |  |  | 0.7 | 33.1 | 33.3 | 33.4 | 31.5 | 31.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Leggings of Freedom and Sorrow (270115) | 31.4 |  |  |  | 31.4 | 30.5 | 32.4 | 30.6 | 27.9 | top |  |
| 17 | Dreadspun Legwraps (278934) | 25.9 |  |  |  | 25.9 | 32.0 | 21.2 | 23.7 | 25.8 | top |  |
| 18 | Shadowcraft Pants (16709) | 29.1 |  |  | 1.4 | 30.5 | 30.5 | 31.9 | 27.4 | 27.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Warbear Woolies (15065) | 30.2 |  |  |  | 30.2 | 31.1 | 30.5 | 28.1 | 27.9 | top, guide |  |
| 20 | Grovekeeper Trousers (281001) | 26.5 |  |  | 3.3 | 29.9 | 29.1 | 29.5 | 30.1 | 28.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Cured Staghide Leggings (276339) | 28.7 |  |  |  | 28.7 | 27.9 | 29.7 | 28.2 | 25.2 | top |  |
| 22 | Defias Enforcer's Legguards (276746) | 24.7 |  |  |  | 24.7 | 29.5 | 22.7 | 21.3 | 23.1 | top, unvalued: set not in the sim |  |
| 23 | Unbridled Leggings (18298) | 28.0 |  |  |  | 28.0 | 27.1 | 27.6 | 29.5 | 25.2 | top |  |
| 24 | Feralheart Trousers (226791) | 28.2 |  |  | 0.9 | 29.1 | 29.3 | 29.2 | 28.1 | 27.2 | top |  |
| 25 | Devilsaur Leggings (15062) | 24.3 |  |  | 3.8 | 28.2 | 29.2 | 27.9 | 28.1 | 27.0 | top |  |
| 26 | Cadaverous Leggings (14638) | 27.2 |  |  | 1.8 | 29.0 | 28.6 | 27.9 | 28.5 | 26.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 35 | Grovekeeper Legguards (280971) | 26.5 |  |  |  | 26.5 | 25.8 | 26.1 | 26.7 | 25.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 37 | Grovekeeper Trousers (273884) | 22.9 |  |  | 3.3 | 26.3 | 25.7 | 25.9 | 26.4 | 25.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 51 | Wildheart Kilt (16719) | 21.4 |  |  | 1.4 | 22.8 | 22.9 | 22.3 | 23.1 | 21.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Grovekeeper Legguards (273892) | 22.9 |  |  |  | 22.9 | 22.3 | 22.6 | 23.1 | 21.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 53 | Stormshroud Pants (15057) | 21.9 |  |  | 0.3 | 22.2 | 22.4 | 23.1 | 20.0 | 19.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Feralheart Pants (226787) | 20.4 |  |  | 0.9 | 21.3 | 20.9 | 21.0 | 21.6 | 20.1 | set partner |  |
| 70 | Feralheart Kilt (226779) | 19.7 |  |  | 0.9 | 20.6 | 20.3 | 20.3 | 20.8 | 19.4 | set partner |  |
| 78 | Magister's Leggings (16687) | 14.9 |  |  | 0.9 | 15.8 | 19.5 | 12.8 | 15.1 | 15.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 12.5 |  |  | 0.9 | 13.4 | 13.0 | 13.3 | 13.6 | 12.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | The Postmaster's Trousers (13389) | 11.4 |  |  | 1.3 | 12.8 | 12.6 | 12.8 | 13.0 | 12.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 124 | Devout Skirt (16694) | 11.4 |  |  | 0.9 | 12.3 | 12.1 | 12.3 | 12.5 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 33.4 |  |  | 5.6 | 39.0 | 41.8 | 35.8 | 39.6 | 37.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 36.0 |  |  |  | 36.0 | 40.5 | 31.5 | 36.4 | 34.3 | top |  |
| 3 | Grovekeeper Treads (273899) | 29.2 |  |  | 5.6 | 34.8 | 37.3 | 32.0 | 35.3 | 33.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 27.2 |  |  |  | 27.2 | 35.2 | 20.7 | 25.8 | 27.4 | top |  |
| 5 | Stillwater Striders (278930) | 31.6 |  |  |  | 31.6 | 32.2 | 33.8 | 28.1 | 28.9 | top |  |
| 6 | Drudge Boots (21532) | 32.3 |  |  |  | 32.3 | 32.1 | 32.7 | 30.1 | 30.3 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 30.7 |  |  |  | 30.7 | 30.8 | 32.5 | 26.9 | 27.7 | top |  |
| 8 | Foreststalker Treads (278480) | 30.7 |  |  |  | 30.7 | 31.1 | 32.4 | 27.8 | 28.3 | top |  |
| 9 | Grovekeeper Sandals (280996) | 30.6 |  |  | 0.7 | 31.3 | 31.6 | 32.3 | 28.7 | 29.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Grovewalker Treads (278211) | 26.5 |  |  |  | 26.5 | 31.8 | 24.3 | 23.1 | 24.9 | top |  |
| 11 | Grovekeeper Stompers (281002) | 23.6 |  |  | 3.3 | 26.9 | 30.9 | 23.3 | 26.1 | 26.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Feralheart Treads (226803) | 28.4 |  |  | 0.9 | 29.3 | 28.7 | 29.1 | 29.1 | 27.3 | top, guide |  |
| 13 | Grovekeeper Sandals (273891) | 26.7 |  |  | 0.7 | 27.4 | 27.6 | 28.2 | 25.1 | 25.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Ash Covered Boots (18716) | 27.5 |  |  |  | 27.5 | 25.9 | 28.0 | 24.7 | 23.2 | top, guide |  |
| 15 | Grovekeeper Stompers (273887) | 20.8 |  |  | 3.3 | 24.2 | 27.7 | 20.9 | 23.5 | 23.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Defiler's Leather Boots (20186) | 24.7 |  |  | 1.7 | 26.4 | 26.3 | 26.7 | 25.0 | 24.6 | top |  |
| 17 | Shadowcraft Boots (16711) | 23.6 |  |  | 1.4 | 25.0 | 26.4 | 25.3 | 22.1 | 23.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Boots of Ferocity (22472) | 25.8 |  |  |  | 25.8 | 25.5 | 26.1 | 25.7 | 23.2 | top, guide |  |
| 19 | Dunestalker's Boots (20715) | 24.3 |  |  |  | 24.3 | 24.6 | 25.2 | 22.0 | 22.2 | top |  |
| 20 | Mongoose Boots (18506) | 23.7 |  |  |  | 23.7 | 23.8 | 25.1 | 20.8 | 21.4 | top |  |
| 21 | Dawn Treaders (19052) | 24.5 |  |  |  | 24.5 | 24.4 | 24.9 | 22.9 | 22.7 | top |  |
| 22 | Feralheart Walkers (226794) | 23.3 |  |  | 0.9 | 24.2 | 24.5 | 24.5 | 23.0 | 22.5 | top |  |
| 23 | Defiler's Lizardhide Boots (20167) | 23.1 |  |  | 1.3 | 24.3 | 24.2 | 24.5 | 23.5 | 22.8 | top |  |
| 25 | Potent Treads (279906) | 22.9 |  |  |  | 22.9 | 22.4 | 22.8 | 24.1 | 20.7 | top |  |
| 26 | Cadaverous Walkers (14641) | 21.2 |  |  | 1.8 | 23.0 | 22.7 | 22.3 | 23.3 | 22.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 45 | Grovekeeper Boots (280967) | 19.8 |  |  |  | 19.8 | 19.4 | 19.6 | 19.9 | 18.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Defias Enforcer's Prowlers (287021) | 18.0 |  |  |  | 18.0 | 17.8 | 17.3 | 18.2 | 17.1 | unvalued: set not in the sim |  |
| 60 | Grovekeeper Boots (273895) | 17.4 |  |  |  | 17.4 | 17.1 | 17.3 | 17.5 | 16.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 65 | Feralheart Galoshes (226774) | 15.9 |  |  | 0.9 | 16.8 | 16.6 | 16.6 | 17.0 | 15.8 | set partner |  |
| 66 | Feralheart Sandals (226781) | 15.9 |  |  | 0.9 | 16.8 | 16.5 | 16.6 | 17.0 | 15.8 | set partner |  |
| 73 | Wildheart Boots (16715) | 14.4 |  |  | 1.4 | 15.8 | 15.5 | 15.6 | 16.0 | 14.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 11.5 |  |  | 0.9 | 12.4 | 11.8 | 12.2 | 12.6 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | The Postmaster's Treads (13391) | 10.6 |  |  | 1.3 | 12.0 | 11.6 | 11.9 | 12.2 | 11.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 8.7 |  |  | 0.9 | 9.6 | 9.3 | 9.5 | 9.7 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 8.0 |  |  | 0.9 | 8.8 | 8.8 | 8.9 | 9.0 | 8.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 7.8 |  |  |  | 7.8 | 7.4 | 7.6 | 7.9 | 7.4 | unvalued: set not in the sim |  |

## finger (40 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 14.7 |  |  |  | 14.7 | 22.8 | 10.3 | 11.5 | 15.0 | top |  |
| 2 | Gloomrunner's Ring (278426) | 15.5 |  |  |  | 15.5 | 22.0 | 11.5 | 12.6 | 15.8 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 18.0 |  |  |  | 18.0 | 17.0 | 13.5 | 18.8 | 15.8 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 16.9 |  |  |  | 16.9 | 16.0 | 12.5 | 17.7 | 14.7 | top |  |
| 5 | The Uncertain Circle (278945) | 17.4 |  |  |  | 17.4 | 17.5 | 14.6 | 14.5 | 15.4 | top |  |
| 6 | Cutthroat's Signet (272408) | 12.3 |  |  |  | 12.3 | 16.7 | 10.0 | 9.6 | 12.1 | top, current |  |
| 7 | Warden's Signet of Ferocity (275981) | 12.1 |  |  |  | 12.1 | 16.7 | 8.4 | 11.4 | 12.8 | top |  |
| 8 | Nordrassil's Ward (279518) | 15.4 |  |  |  | 15.4 | 14.4 | 15.4 | 16.6 | 13.8 | top, current |  |
| 9 | Tracker's Signet of Vigilance (275975) | 15.5 |  |  |  | 15.5 | 14.7 | 11.0 | 16.2 | 13.5 | top |  |
| 10 | Ring of Root and Star (278506) | 15.7 |  |  |  | 15.7 | 15.3 | 10.5 | 15.9 | 14.1 | top |  |
| 11 | Don Julio's Band (19325) | 10.8 |  |  |  | 10.8 | 15.8 | 8.0 | 9.7 | 11.5 | top, guide |  |
| 12 | Watcher's Signet of Ferocity (275976) | 11.0 |  |  |  | 11.0 | 15.5 | 7.3 | 10.3 | 11.7 | top |  |
| 13 | Ring of Last Light (278311) | 11.1 |  |  |  | 11.1 | 15.5 | 8.8 | 10.2 | 11.6 | top |  |
| 14 | Band of the Better Half (284716) | 13.8 |  |  |  | 13.8 | 14.3 | 7.8 | 13.4 | 12.8 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 9.8 |  |  |  | 9.8 | 14.3 | 6.2 | 9.0 | 10.5 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 13.4 |  |  |  | 13.4 | 12.8 | 8.9 | 13.9 | 11.5 | top |  |
| 17 | Initiate's Signet of Ferocity (275968) | 9.1 |  |  |  | 9.1 | 13.5 | 5.5 | 8.3 | 9.8 | top |  |
| 18 | Band of the Bound Wyrm (278395) | 7.8 |  |  |  | 7.8 | 13.3 | 3.5 | 6.7 | 8.7 | top |  |
| 19 | Signet of Darkhallow (278981) | 7.9 |  |  |  | 7.9 | 13.2 | 3.8 | 6.7 | 8.5 | top |  |
| 20 | Ring of Awareness (272409) | 11.4 |  |  |  | 11.4 | 10.7 | 11.5 | 12.7 | 9.7 | top, guide |  |
| 21 | Venomvessel Ring (280015) | 8.1 |  |  |  | 8.1 | 12.6 | 4.4 | 7.2 | 8.9 | top |  |
| 24 | Basaltus' Seal (278269) | 11.2 |  |  |  | 11.2 | 10.6 | 11.1 | 12.2 | 10.1 | top |  |
| 25 | Band of the Steadfast Hero (22331) | 10.5 |  |  |  | 10.5 | 9.9 | 10.5 | 11.6 | 9.2 | top, guide |  |
| 26 | Drakeclaw Band of Eluding (10795, suffix 1769) | 10.5 |  |  |  | 10.5 | 9.2 | 11.1 | 8.2 | 7.2 | top |  |
| 27 | Myrmidon's Signet (2246) | 10.9 |  |  |  | 10.9 | 10.8 | 11.1 | 10.2 | 10.5 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 10.3 |  |  |  | 10.3 | 9.4 | 10.0 | 10.0 | 8.7 | top |  |
| 30 | Innervating Band (18701) | 9.2 |  |  |  | 9.2 | 9.2 | 10.3 | 7.3 | 8.3 | top |  |
| 31 | Legionnaire's Band (19510) | 9.5 |  |  |  | 9.5 | 9.9 | 10.1 | 8.2 | 8.8 | top |  |
| 32 | Ring of Binding (18813) | 10.0 |  |  |  | 10.0 | 9.0 | 7.7 | 9.7 | 8.1 | top |  |
| 33 | Purified Loop (278927) | 8.8 |  |  |  | 8.8 | 8.1 | 9.1 | 9.8 | 7.7 | top |  |
| 34 | Ring of Demonic Potency (18315) | 8.4 |  |  |  | 8.4 | 7.6 | 8.6 | 9.5 | 7.2 | guide |  |
| 35 | Nighthunt Signet (278547) | 8.9 |  |  |  | 8.9 | 9.1 | 9.4 | 7.8 | 8.3 | top |  |
| 36 | Magma Forged Band (22255) | 8.6 |  |  |  | 8.6 | 8.9 | 9.3 | 7.1 | 7.9 | top |  |
| 38 | Band of Flesh (13373) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | 8.7 | 8.7 | guide |  |
| 43 | Naglering (11669) | 8.5 | -0.7 |  |  | 7.7 | 7.0 | 7.8 | 8.4 | 6.7 | guide |  |
| 44 | Ouroboros Ring (260216) | 8.3 |  |  |  | 8.3 | 8.0 | 8.1 | 8.4 | 8.1 | guide |  |
| 66 | Thrall's Resolve (12544) | 7.2 |  |  |  | 7.2 | 7.0 | 7.1 | 7.2 | 6.9 | guide |  |
| 75 | Ring of Protection (15855) | 6.8 |  |  |  | 6.8 | 6.3 | 6.7 | 6.7 | 6.5 | guide |  |
| 125 | The Postmaster's Seal (13392) | 2.1 |  |  | 1.3 | 3.5 | 3.3 | 3.5 | 3.5 | 3.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 18.7 |  |  | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | top, guide |  |
| 2 | Cannonball Runner (13382) | 1.9 | 10.8 |  |  | 12.7 | 14.9 | 11.0 | 12.2 | 13.0 | top, current |  |
| 3 | Seed of Eternity (278208) | 10.5 |  |  |  | 10.5 | 9.5 | 10.9 | 12.0 | 8.7 | top, current | yes |
| 4 | Adaptive Combat Assistant (272437) | 6.2 | 5.5 |  |  | 11.7 | 11.9 | 6.6 | 11.2 | 10.9 | top, guide |  |
| 5 | Blackhand's Breadth (13965) | 2.2 | 8.0 |  |  | 10.2 | 10.9 | 10.9 | 9.9 | 10.2 | top |  |
| 6 | Defender's Grip Stabilizer (272440) | 9.1 |  |  |  | 9.1 | 8.3 | 9.7 | 10.8 | 6.7 | top, current | yes |
| 7 | Everlook Pathcarver (274759) | 1.3 | 9.3 |  |  | 10.6 | 10.4 | 10.5 | 10.2 | 10.8 | top |  |
| 8 | Arena Grand Master (19024) | 4.5 | 6.3 |  |  | 10.8 | 9.6 | 10.6 | 9.1 | 8.8 | top |  |
| 9 | Vigilance Charm (18370) | 1.9 | 7.8 |  |  | 9.7 | 10.1 | 9.5 | 9.8 | 9.7 | top, guide |  |
| 10 | Prism of Duality (278304) | 4.6 |  |  |  | 4.6 | 10.0 | 0.7 | 3.5 | 5.4 | top |  |
| 11 | The Lion Horn of Stormwind (14557) | 5.6 | 2.8 |  |  | 8.4 | 7.9 | 8.8 | 9.5 | 7.0 | top, guide |  |
| 12 | Infernal Lasso (219345) | 0.0 | 9.5 |  |  | 9.5 | 9.5 | 9.5 | 9.5 | 9.5 | top |  |
| 13 | Left Tusk of Umbrinoth (278990) | 4.2 |  |  |  | 4.2 | 9.1 | 0.6 | 3.2 | 5.0 | top |  |
| 14 | Frostwolf Insignia Rank 6 (17909) | 8.9 |  |  |  | 8.9 | 6.5 | 8.6 | 5.5 | 4.9 | top, guide: unmodelled use |  |
| 15 | The Hanging Thread (278939) | 8.8 |  |  |  | 8.8 | 8.1 | 8.2 | 7.9 | 8.3 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | top |  |
| 17 | Eye of the Beast (13968) | 2.2 | 5.7 |  |  | 7.9 | 8.6 | 8.6 | 7.6 | 7.9 | top |  |
| 18 | Smolderweb's Eye (13213) | 4.1 |  |  |  | 4.1 | 8.6 | 0.8 | 3.1 | 4.9 | top |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 20 | Defiler's Talisman (20072) | 4.3 | 4.0 |  |  | 8.2 | 7.8 | 8.1 | 8.3 | 8.2 | top, guide |  |
| 21 | Smokey's Lighter (13171) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | top |  |
| 23 | Defiler's Talisman (21115) | 3.6 | 3.3 |  |  | 6.9 | 6.5 | 6.7 | 6.9 | 6.9 | top |  |
| 24 | Onyxia Blood Talisman (18406) | 5.4 |  |  |  | 5.4 | 4.8 | 5.8 | 6.5 | 4.0 | top |  |
| 25 | Right Tusk of Umbrinoth (280573) | 6.2 |  |  |  | 6.2 | 6.4 | 1.1 | 5.7 | 5.4 | top |  |
| 30 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | guide |  |
| 33 | Mark of Tyranny (13966) | 4.5 | 0.0 |  |  | 4.5 | 3.3 | 4.4 | 2.8 | 2.5 | guide |  |
| 35 | Frostwolf Insignia Rank 3 (17906) | 4.5 |  |  |  | 4.5 | 3.3 | 4.3 | 2.8 | 2.5 | unvalued: unmodelled use |  |
| 36 | Frostwolf Insignia Rank 4 (17907) | 4.5 |  |  |  | 4.5 | 3.3 | 4.3 | 2.8 | 2.5 | unvalued: unmodelled use |  |
| 37 | Frostwolf Insignia Rank 5 (17908) | 4.5 |  |  |  | 4.5 | 3.3 | 4.3 | 2.8 | 2.5 | unvalued: unmodelled use |  |
| 42 | Hand of Justice (11815) | 1.0 | 2.4 |  |  | 3.4 | 3.6 | 3.3 | 3.5 | 3.4 | guide |  |
| 44 | Force of Will (11810) | 2.8 | 0.3 |  |  | 3.1 | 2.9 | 3.3 | 3.6 | 2.4 | guide |  |
| 46 | Ultra-Flash Shadow Reflector (18639) | 3.6 |  |  |  | 3.6 | 2.5 | 3.3 | 2.2 | 3.0 | unvalued: unmodelled use |  |
| 49 | Heart of Wyrmthalak (22321) | -0.1 | 3.5 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 1.6 | 1.2 |  |  | 2.8 | 2.4 | 2.7 | 2.2 | 2.7 | guide |  |
| 64 | Mark of the Chosen (17774) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | guide |  |
| 75 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 0.6 | 0.7 | 0.5 | 0.9 | unvalued: unmodelled use |  |
| 77 | Heart of the Scale (13164) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | guide |  |
| 78 | Bolt's Charged Eyeball (280032) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | guide |  |
| 79 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 87 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 119 | Hyper-Radiant Flame Reflector (18638) | -0.1 |  |  |  | -0.1 | -0.2 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |

## mainhand (67 of 922 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 5.0 | 56.4 |  |  | 61.4 | 62.1 | 61.5 | 60.8 | 61.1 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 28.3 |  |  |  | 28.3 | 26.5 | 28.6 | 27.9 | 25.2 | top, top two-hand, current |  |
| 3 | Beastslayer's Trident (279910) | 16.5 |  |  |  | 16.5 | 24.2 | 13.3 | 11.7 | 16.0 | top, top two-hand |  |
| 4 | Drazhuul, Harvester of Empires (278678) | 16.5 |  |  |  | 16.5 | 24.0 | 10.6 | 15.4 | 17.6 | top, top two-hand |  |
| 5 | Tuskblade Halberd (280059) | 23.3 |  |  |  | 23.3 | 23.3 | 14.9 | 20.8 | 20.9 | top, top two-hand, guide |  |
| 6 | Sorlandris, Branch of a Thousand Shapes (278477) | 20.0 |  |  |  | 20.0 | 20.6 | 21.7 | 17.0 | 18.4 | top, top two-hand |  |
| 7 | Ancient Verdict (278991) | 20.3 |  |  |  | 20.3 | 19.3 | 19.8 | 21.3 | 19.1 | top, top two-hand |  |
| 8 | Legionite Glaive (250619) | 14.8 |  |  |  | 14.8 | 20.6 | 12.3 | 11.9 | 14.5 | top, top two-hand |  |
| 9 | Strataspike (278614) | 17.2 |  |  |  | 17.2 | 18.2 | 20.2 | 13.8 | 15.6 | top, top two-hand |  |
| 10 | Unyielding Maul (18531) | 18.7 |  |  |  | 18.7 | 17.2 | 19.1 | 20.1 | 16.3 | top, top two-hand, guide |  |
| 11 | Ice Barbed Spear (19106) | 18.0 |  |  |  | 18.0 | 18.1 | 19.1 | 15.5 | 16.7 | top, top two-hand |  |
| 12 | Impervious Giant (11921) | 14.3 |  |  |  | 14.3 | 19.1 | 11.8 | 13.1 | 14.9 | top, top two-hand, guide |  |
| 13 | Worldspine Maul (278427) | 17.8 |  |  |  | 17.8 | 18.1 | 17.7 | 17.9 | 17.7 | top, top two-hand |  |
| 14 | Thorium Poleaxe (250615) | 16.0 |  |  |  | 16.0 | 16.6 | 17.6 | 12.9 | 14.5 | top, top two-hand |  |
| 15 | Bear Poking Stick (274419) | 15.1 |  |  |  | 15.1 | 15.7 | 16.6 | 12.1 | 13.6 | top, top two-hand |  |
| 16 | Enchanted Battlehammer (12776) | 7.7 |  |  |  | 7.7 | 16.6 | 1.1 | 5.9 | 9.0 | top |  |
| 17 | Soulrip Staff (278229) | 14.4 |  |  |  | 14.4 | 15.0 | 15.8 | 14.1 | 14.3 | top |  |
| 18 | Greenhammer (279261) | 11.3 |  |  |  | 11.3 | 15.5 | 8.5 | 9.4 | 11.5 | top one-hand, top, guide |  |
| 19 | The Unstoppable Force (19323) | 13.9 |  |  |  | 13.9 | 15.4 | 14.7 | 13.5 | 13.8 | top, guide: unmodelled chance on hit |  |
| 20 | Headspike (10799) | 14.1 |  |  |  | 14.1 | 13.6 | 13.9 | 15.3 | 12.8 | top, top two-hand |  |
| 21 | Lord Valthalak's Staff of Command (22335) | 11.3 |  |  |  | 11.3 | 15.3 | 8.2 | 10.7 | 12.0 | top |  |
| 22 | Abysswalker Greathammer (280206) | 14.0 | 0.8 |  |  | 14.9 | 14.9 | 14.0 | 15.2 | 14.8 | top |  |
| 23 | Ironbark Staff (20220) | 13.7 |  |  |  | 13.7 | 14.5 | 15.2 | 13.2 | 13.4 | top |  |
| 24 | Fierce Mauler of the Champion (15266, suffix 990575) | 13.4 |  |  |  | 13.4 | 12.7 | 13.2 | 14.4 | 12.3 | top |  |
| 24 | Fierce Mauler of the Monkey (15266, suffix 635) | 13.6 |  |  |  | 13.6 | 13.3 | 14.8 | 11.4 | 12.5 | top |  |
| 25 | Brutehammer of the Champion (15267, suffix 990575) | 13.4 |  |  |  | 13.4 | 12.7 | 13.2 | 14.4 | 12.3 | top |  |
| 25 | Brutehammer of the Monkey (15267, suffix 635) | 13.6 |  |  |  | 13.6 | 13.3 | 14.8 | 11.4 | 12.5 | top |  |
| 26 | Huntsman's Harpoon (22314) | 12.0 |  |  |  | 12.0 | 12.6 | 14.4 | 8.1 | 10.1 | top |  |
| 27 | Secare'alas, Edge of Shattering Skies (278461) | 7.8 | 0.9 |  |  | 8.8 | 14.3 | 4.4 | 7.7 | 9.7 | top one-hand |  |
| 28 | Nature's Cull (281588) | 13.9 |  |  |  | 13.9 | 13.2 | 13.5 | 14.1 | 13.7 | top |  |
| 29 | Painbringer of the Monkey (15265, suffix 632) | 12.8 |  |  |  | 12.8 | 12.5 | 14.0 | 10.8 | 11.8 | top |  |
| 30 | Magus Long Staff of the Monkey (15276, suffix 632) | 12.8 |  |  |  | 12.8 | 12.5 | 14.0 | 10.8 | 11.8 | top |  |
| 33 | Stormwraith's Talon (278220) | 13.7 |  |  |  | 13.7 | 13.9 | 9.2 | 12.3 | 12.4 | top one-hand |  |
| 41 | Dream's Divide (279513) | 7.7 |  |  |  | 7.7 | 11.9 | 4.5 | 7.0 | 8.4 | top one-hand |  |
| 47 | Mastersmith's Hammer (18048) | 7.4 |  |  |  | 7.4 | 11.5 | 4.0 | 6.6 | 8.1 | top one-hand |  |
| 49 | Shadowblade (2163) | 5.8 | 0.8 |  |  | 6.6 | 11.1 | 3.7 | 5.0 | 7.0 | top one-hand |  |
| 50 | Bandalar's Grasp (278209) | 6.3 |  |  |  | 6.3 | 11.0 | 2.7 | 5.4 | 7.1 | top one-hand |  |
| 60 | Flame Wrath (11809) | 7.9 | 1.3 |  |  | 9.2 | 8.9 | 8.8 | 9.4 | 9.2 | guide |  |
| 64 | Edge of Obsession (278670) | 7.7 |  |  |  | 7.7 | 7.8 | 8.8 | 5.9 | 6.9 | top one-hand |  |
| 65 | Swiftstrike Cudgel (11964) | 5.1 |  |  |  | 5.1 | 8.7 | 2.8 | 3.7 | 5.3 | top one-hand |  |
| 68 | Scarlet Kris (5267) | 7.6 |  |  |  | 7.6 | 7.4 | 8.2 | 6.3 | 6.9 | top one-hand |  |
| 71 | Scout's Blade (19542) | 7.0 |  |  |  | 7.0 | 7.0 | 7.9 | 5.3 | 6.2 | top one-hand |  |
| 72 | Bagh Nakh (250618) | 7.0 |  |  |  | 7.0 | 7.0 | 7.9 | 5.3 | 6.2 | top one-hand |  |
| 78 | Deceit (228162) | 7.7 |  |  |  | 7.7 | 6.1 | 7.4 | 6.0 | 5.7 | top one-hand |  |
| 81 | Might of Hakkar (10838) | 5.8 |  |  |  | 5.8 | 7.6 | 4.0 | 5.5 | 6.2 | top one-hand |  |
| 83 | Spire of the Stoneshaper (12532) | 7.1 |  |  |  | 7.1 | 6.6 | 7.2 | 7.4 | 7.1 | unvalued: unmodelled use |  |
| 85 | Tunnelweb Pincer (280085) | 6.6 |  |  |  | 6.6 | 6.7 | 7.3 | 5.6 | 6.2 | top one-hand |  |
| 86 | Lefty's Brass Knuckle (22317) | 6.3 |  |  |  | 6.3 | 6.9 | 7.1 | 4.8 | 5.6 | top one-hand |  |
| 87 | Dire Nail of the Monkey (10828, suffix 603) | 6.6 |  |  |  | 6.6 | 6.2 | 7.1 | 5.3 | 5.9 | top one-hand |  |
| 91 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | 6.7 | 5.7 | top one-hand |  |
| 96 | Timeworn Mace (18376) | 6.4 |  |  |  | 6.4 | 6.2 | 6.2 | 6.5 | 6.3 | top one-hand |  |
| 139 | Enchanted Azsharite Felbane Staff (10698) | 3.4 |  |  |  | 3.4 | 4.1 | 3.1 | 3.5 | 3.4 | unvalued: unmodelled use |  |
| 144 | Fist of Stone (17733) | 3.9 |  |  |  | 3.9 | 3.5 | 3.8 | 4.0 | 3.9 | unvalued: unmodelled chance on hit |  |
| 154 | Hammer of the Titans (12796) | 2.8 |  |  |  | 2.8 | 3.4 | 2.6 | 2.9 | 2.8 | unvalued: unmodelled chance on hit |  |
| 188 | Enchanted Azsharite Felbane Dagger (10697) | 1.5 |  |  |  | 1.5 | 1.9 | 1.4 | 1.6 | 1.5 | unvalued: unmodelled use |  |
| 196 | Fist of the Damned (10804) | 1.4 |  |  |  | 1.4 | 1.3 | 1.5 | 1.7 | 1.0 | unvalued: unmodelled chance on hit |  |
| 201 | Eskhandar's Right Claw (18203) | 0.0 | 0.3 |  | 1.1 | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | set partner |  |
| 210 | Fist of Stone (17943) | 0.9 |  |  |  | 0.9 | 0.9 | 1.0 | 0.9 | 0.9 | unvalued: unmodelled chance on hit |  |
| 236 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 237 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 239 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 241 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 253 | Smoldering Claw (12243) | -0.1 |  |  |  | -0.1 | -0.1 | -0.0 | -0.1 | -0.0 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 5.5 |  |  |  | 5.5 | 9.4 | 2.2 | 4.0 | 6.0 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.3 |  |  |  | 8.3 | 8.1 | 9.0 | 7.0 | 7.6 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 8.3 |  |  |  | 8.3 | 8.1 | 9.0 | 7.0 | 7.6 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 8.3 |  |  |  | 8.3 | 8.1 | 9.0 | 7.0 | 7.6 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 7.6 |  |  |  | 7.6 | 7.4 | 8.2 | 6.3 | 6.9 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 7.6 |  |  |  | 7.6 | 7.4 | 8.2 | 6.3 | 6.9 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 7.6 |  |  |  | 7.6 | 7.4 | 8.2 | 6.3 | 6.9 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 7.6 |  |  |  | 7.6 | 7.4 | 8.2 | 6.3 | 6.9 | top |  |
| 9 | Tome of Knowledge (13385) | 7.6 |  |  |  | 7.6 | 7.8 | 8.1 | 6.7 | 7.1 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 6.8 |  |  |  | 6.8 | 6.6 | 7.4 | 5.7 | 6.2 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 6.8 |  |  |  | 6.8 | 6.6 | 7.4 | 5.7 | 6.2 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 6.8 |  |  |  | 6.8 | 6.6 | 7.4 | 5.7 | 6.2 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 6.8 |  |  |  | 6.8 | 6.6 | 7.4 | 5.7 | 6.2 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 6.8 |  |  |  | 6.8 | 6.6 | 7.4 | 5.7 | 6.2 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 6.8 |  |  |  | 6.8 | 6.6 | 7.4 | 5.7 | 6.2 | top |  |
| 16 | Scepter of Interminable Focus (22329) | 4.1 |  |  |  | 4.1 | 7.2 | 3.3 | 3.4 | 4.5 | top |  |
| 17 | Cloud Stone (17737) | 3.2 |  |  |  | 3.2 | 6.8 | 0.6 | 2.4 | 3.5 | top |  |
| 18 | Gossamer Rod of the Monkey (7557, suffix 605) | 6.0 |  |  |  | 6.0 | 5.9 | 6.6 | 5.1 | 5.5 | top |  |
| 19 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 6.0 |  |  |  | 6.0 | 5.9 | 6.6 | 5.1 | 5.5 | top |  |
| 20 | Gaea's Scepter of the Monkey (15983, suffix 605) | 6.0 |  |  |  | 6.0 | 5.9 | 6.6 | 5.1 | 5.5 | top |  |
| 21 | Tome of the Darkspear Prophecy (272087) | 6.0 |  |  |  | 6.0 | 5.5 | 6.0 | 6.2 | 6.0 | top |  |
| 22 | Despair's End (278405) | 5.3 |  |  |  | 5.3 | 4.9 | 5.4 | 5.5 | 5.3 | top |  |
| 23 | Tome of the Darkspear Prophecy (272088) | 5.0 |  |  |  | 5.0 | 4.5 | 4.9 | 5.1 | 5.0 | top |  |
| 24 | Brightly Glowing Stone (18523) | 5.0 |  |  |  | 5.0 | 4.4 | 4.8 | 5.1 | 5.0 | top |  |
| 25 | Drakestone of the Falcon (10796, suffix 441) | 4.0 |  |  |  | 4.0 | 4.3 | 5.0 | 2.7 | 3.4 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 3.6 |  |  |  | 3.6 | 3.2 | 3.4 | 3.6 | 3.5 | unvalued: unmodelled use |  |
| 59 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -6.0 |  |  |  | -6.0 | -6.2 | -7.1 | -4.0 | -5.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | top, guide |  |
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

