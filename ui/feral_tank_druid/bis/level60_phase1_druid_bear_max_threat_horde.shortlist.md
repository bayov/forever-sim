# Shortlist: druid_bear_max_threat

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `bdb07624a56021d5d5b1`, in 3m1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.4% (below 8% hit), Defense 408.0 (below 440 Defense).

Final set: hit 6.4% (below 8% hit), Defense 419.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 2.3169, Dodge 2.1668, Expertise 1.4891, Crit 1.3246, Defense 0.7202, MeleeHaste 0.5207
- below 8% hit: Hit 6.0342, Expertise 4.7355, Dodge 2.7560, Crit 1.6353, Defense 0.7006, MeleeHaste 0.4817
- above 8% hit: Dodge 3.1939, Expertise 2.3967, Crit 1.5737, MeleeHaste 1.0659, Defense 0.7716, Agility 0.3249
- below 440 Defense: Hit 2.9250, Expertise 2.0307, Crit 1.4524, MeleeHaste 1.0277, Dodge 0.8745, Defense 0.5457
- above 440 Defense: Hit 3.9242, Expertise 2.9938, Dodge 2.5779, MeleeHaste 2.1198, Crit 1.5232, Defense 0.4600

## head (37 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 34.0 |  |  | 4.1 | 38.1 | 40.0 | 37.6 | 33.7 | 33.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Roostkeeper's Visage (278273) | 35.5 |  |  |  | 35.5 | 39.9 | 34.1 | 32.9 | 31.4 | top, current |  |
| 3 | Hood of Fractured Halls (278972) | 30.5 |  |  |  | 30.5 | 39.7 | 27.3 | 29.6 | 31.8 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 31.0 |  |  |  | 31.0 | 37.4 | 32.0 | 29.4 | 31.2 | top |  |
| 5 | Mask of the Dreadmother (278936) | 34.9 |  |  |  | 34.9 | 37.0 | 33.9 | 31.1 | 29.9 | top |  |
| 6 | Mask of Festering Madness (278237) | 29.1 |  |  |  | 29.1 | 36.3 | 27.2 | 27.2 | 29.4 | top |  |
| 7 | Feralheart Faceguard (226801) | 30.1 |  |  | 0.6 | 30.7 | 33.0 | 29.2 | 28.2 | 27.3 | top, guide |  |
| 8 | Mask of the Unforgiven (13404) | 24.5 |  |  |  | 24.5 | 32.5 | 20.0 | 24.0 | 24.4 | top, guide |  |
| 9 | Outlaw's Collar (279253) | 29.3 |  |  |  | 29.3 | 32.0 | 28.7 | 27.0 | 26.8 | top, guide |  |
| 10 | Starsong Circlet (278457) | 23.8 |  |  |  | 23.8 | 31.4 | 19.2 | 24.1 | 24.3 | top |  |
| 11 | Warbear Helm (252485) | 27.9 |  |  |  | 27.9 | 30.3 | 26.0 | 25.8 | 25.4 | top, guide |  |
| 12 | Grovekeeper Antlers (280992) | 26.2 |  |  | 0.4 | 26.6 | 29.7 | 26.8 | 25.3 | 25.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Cowl (280998) | 22.5 |  |  | 1.5 | 24.0 | 29.2 | 21.5 | 24.3 | 23.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Tattered Leather Hood (18698) | 22.6 |  |  |  | 22.6 | 27.7 | 19.4 | 21.6 | 21.8 | top, guide |  |
| 15 | Feralheart Cap (226792) | 24.2 |  |  | 0.6 | 24.7 | 27.6 | 25.3 | 23.4 | 23.7 | top |  |
| 16 | Bone Ring Helm (14539) | 24.9 |  |  |  | 24.9 | 26.4 | 23.4 | 22.9 | 21.3 | top, guide |  |
| 17 | Shadowcraft Cap (16707) | 23.0 |  |  | 0.9 | 24.0 | 26.0 | 23.7 | 21.8 | 22.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Eye of Rend (12587) | 21.4 |  |  |  | 21.4 | 24.7 | 19.3 | 21.0 | 20.6 | top |  |
| 19 | Ghostshroud (11925) | 22.4 |  |  |  | 22.4 | 24.6 | 22.3 | 20.4 | 20.9 | top |  |
| 20 | Shapeshifter's Helm (270117) | 22.8 |  |  |  | 22.8 | 24.6 | 24.1 | 20.1 | 19.8 | top |  |
| 22 | Defias Enforcer's Mask (287019) | 19.0 |  |  |  | 19.0 | 23.3 | 18.2 | 18.7 | 18.6 | guide: set not in the sim |  |
| 23 | Supreme Crown of the Champion (15439, suffix 990575) | 22.1 |  |  |  | 22.1 | 23.0 | 20.8 | 20.2 | 18.5 | top |  |
| 23 | Supreme Crown of the Monkey (15439, suffix 638) | 21.0 |  |  |  | 21.0 | 22.8 | 20.8 | 18.9 | 19.0 | top |  |
| 24 | Felhide Cap (18325) | 21.1 |  |  |  | 21.1 | 22.9 | 21.7 | 18.9 | 19.6 | top |  |
| 25 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 22.0 |  |  |  | 22.0 | 22.8 | 20.6 | 20.0 | 18.4 | top |  |
| 29 | Cowl of Winter's Grace (278313) | 20.7 |  |  |  | 20.7 | 22.3 | 20.4 | 20.3 | 18.7 | top |  |
| 31 | Stormrage Cover (16900) | 20.1 |  |  |  | 20.1 | 21.8 | 20.8 | 20.0 | 18.5 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Grovekeeper Cover (280977) | 19.4 |  |  |  | 19.4 | 20.6 | 18.9 | 19.0 | 17.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Feralheart Headdress (226786) | 17.3 |  |  | 0.6 | 17.9 | 19.2 | 18.0 | 17.7 | 16.3 | set partner |  |
| 44 | Feralheart Cowl (226773) | 17.0 |  |  | 0.6 | 17.6 | 18.8 | 17.8 | 17.4 | 16.1 | set partner |  |
| 57 | Wildheart Cowl (16720) | 14.2 |  |  | 0.9 | 15.1 | 16.2 | 15.4 | 14.9 | 14.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Mask (16698) | 9.3 |  |  | 0.6 | 9.9 | 11.1 | 10.2 | 10.1 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Crown (16693) | 8.7 |  |  | 0.6 | 9.3 | 10.4 | 9.7 | 9.5 | 8.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 7.6 |  |  | 0.6 | 8.2 | 9.4 | 9.2 | 8.7 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | The Postmaster's Band (13390) | 7.7 |  |  | 0.6 | 8.3 | 9.3 | 9.0 | 8.6 | 7.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 131 | Twilight Cultist Cowl (20408) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | 4.6 | 4.3 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 10.1 |  |  |  | 10.1 | 17.2 | 6.9 | 10.2 | 12.4 | top, current |  |
| 2 | Gorget of Remorse (278475) | 9.3 |  |  |  | 9.3 | 15.7 | 7.9 | 10.0 | 11.5 | top |  |
| 3 | Great Bear's Mark (278323) | 11.5 |  |  |  | 11.5 | 15.5 | 11.3 | 10.9 | 11.2 | top |  |
| 4 | Horn of Ve'han (275736) | 9.6 |  |  |  | 9.6 | 14.7 | 6.5 | 9.4 | 9.9 | top, guide |  |
| 5 | Locket of Forbidden Love (279498) | 9.1 |  |  |  | 9.1 | 13.8 | 10.3 | 9.0 | 10.6 | top |  |
| 6 | Oath of Elune (278538) | 12.2 |  |  |  | 12.2 | 13.6 | 12.1 | 9.8 | 10.7 | top |  |
| 7 | Skywarden Pendant (278298) | 8.2 |  |  |  | 8.2 | 13.1 | 6.7 | 7.9 | 9.8 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 7.9 |  |  |  | 7.9 | 12.6 | 6.0 | 8.1 | 9.5 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 9.3 |  |  |  | 9.3 | 11.2 | 9.6 | 7.9 | 9.4 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 8.6 |  |  |  | 8.6 | 9.6 | 10.4 | 5.7 | 7.5 | top, guide |  |
| 11 | Everstaring Abomination Eye (284097) | 6.2 |  |  |  | 6.2 | 10.3 | 3.2 | 6.6 | 7.2 | top |  |
| 12 | Evil Eye Pendant (18381) | 8.9 |  |  |  | 8.9 | 9.8 | 10.3 | 6.8 | 7.4 | top, guide |  |
| 13 | Beads of Ogre Might (22150) | 5.8 |  |  |  | 5.8 | 10.2 | 3.1 | 6.3 | 7.4 | top, guide |  |
| 14 | Star of Mystaria (12103) | 4.9 |  |  |  | 4.9 | 10.1 | 2.1 | 5.8 | 6.9 | top |  |
| 15 | Medallion of Grand Marshal Morris (13091) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | 7.5 | 6.4 | top, guide |  |
| 16 | Pendant of Celerity (22340) | 4.9 |  |  |  | 4.9 | 9.3 | 3.5 | 4.9 | 6.7 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 7.5 |  |  |  | 7.5 | 8.8 | 6.8 | 6.8 | 7.2 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 4.2 |  |  |  | 4.2 | 8.4 | 2.1 | 4.9 | 5.7 | top |  |
| 19 | Mark of Captivity (287024) | 7.8 |  |  |  | 7.8 | 8.3 | 7.1 | 6.8 | 6.1 | top |  |
| 20 | Scout's Medallion (19534) | 6.9 |  |  |  | 6.9 | 8.2 | 7.1 | 5.8 | 6.7 | top |  |
| 21 | Verek's Collar (11755) | 7.2 |  |  |  | 7.2 | 8.2 | 7.8 | 5.3 | 6.7 | top |  |
| 23 | Riptide Pendant (278933) | 6.6 |  |  |  | 6.6 | 7.8 | 5.8 | 6.6 | 6.7 | top |  |
| 24 | Eskhandar's Collar (18205) | 6.2 |  |  | 0.2 | 6.4 | 7.5 | 5.7 | 6.4 | 6.3 | top |  |
| 25 | Prismatic Pendant of Eluding (12048, suffix 1772) | 4.5 |  |  |  | 4.5 | 5.7 | 6.1 | 2.6 | 5.1 | top |  |
| 25 | Prismatic Pendant of the Champion (12048, suffix 990417) | 6.7 |  |  |  | 6.7 | 7.3 | 5.9 | 6.0 | 5.5 | top |  |
| 26 | Woven Ivy Necklace (19159) | 6.1 |  |  |  | 6.1 | 7.3 | 5.9 | 5.4 | 6.0 | top |  |
| 27 | Whisperchain Amulet (278453) | 6.0 |  |  |  | 6.0 | 7.0 | 5.7 | 6.0 | 5.9 | top |  |
| 30 | Granite Necklace of the Champion (12036, suffix 990421) | 6.3 |  |  |  | 6.3 | 6.8 | 5.5 | 5.6 | 5.1 | top |  |
| 31 | Jungle Necklace of Eluding (12046, suffix 1769) | 4.2 |  |  |  | 4.2 | 5.4 | 5.8 | 2.5 | 4.8 | top |  |
| 74 | Lei of Lilies (1315) | 3.0 |  |  |  | 3.0 | 3.3 | 2.3 | 2.8 | 2.5 | unvalued: unmodelled use |  |

## shoulder (39 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 30.6 |  |  | 4.1 | 34.8 | 36.6 | 33.8 | 31.7 | 30.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Doomwarden Spaulders (278987) | 30.4 |  |  |  | 30.4 | 35.3 | 29.8 | 28.3 | 27.4 | top |  |
| 3 | Mantle of the Greatstag (278212) | 31.1 |  |  |  | 31.1 | 32.6 | 30.3 | 27.4 | 25.9 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 26.5 |  |  | 4.1 | 30.6 | 32.1 | 29.6 | 28.0 | 26.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Spaulders of Lost Paths (278421) | 23.6 |  |  |  | 23.6 | 29.0 | 21.6 | 22.3 | 23.3 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 25.1 |  |  | 0.8 | 25.9 | 28.4 | 25.7 | 23.8 | 24.1 | top, guide |  |
| 7 | Twin Fang Mantle (278660) | 23.8 |  |  |  | 23.8 | 28.0 | 22.8 | 22.7 | 23.3 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 23.1 |  |  | 0.8 | 23.9 | 26.4 | 24.0 | 22.6 | 22.4 | top |  |
| 9 | Feralheart Pauldrons (226798) | 24.2 |  |  | 0.6 | 24.8 | 26.3 | 24.1 | 22.5 | 21.6 | top, guide |  |
| 10 | Grovekeeper Mantle (280993) | 23.2 |  |  | 0.4 | 23.7 | 26.0 | 23.3 | 22.5 | 22.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Darkspear Pauldrons (272105) | 23.6 |  |  |  | 23.6 | 25.9 | 24.6 | 21.1 | 22.0 | top, guide |  |
| 12 | Truestrike Shoulders (12927) | 18.0 |  |  |  | 18.0 | 24.2 | 14.0 | 18.2 | 18.8 | top, guide |  |
| 13 | Auroral Epaulets (278607) | 16.1 |  |  |  | 16.1 | 24.2 | 12.4 | 17.0 | 18.3 | top |  |
| 14 | Grovekeeper Mantle (273890) | 20.1 |  |  | 0.4 | 20.5 | 22.5 | 20.2 | 19.6 | 19.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 20.7 |  |  |  | 20.7 | 22.4 | 19.7 | 19.1 | 18.9 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 18.8 |  |  | 0.9 | 19.8 | 22.2 | 20.1 | 17.8 | 18.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Death's Clutch (14503) | 18.3 |  |  |  | 18.3 | 22.1 | 17.3 | 17.6 | 18.1 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 19.3 |  |  |  | 19.3 | 21.1 | 20.1 | 17.1 | 17.8 | top |  |
| 19 | Feralheart Spaulders (226778) | 15.9 |  |  | 0.6 | 16.5 | 20.9 | 14.3 | 16.7 | 16.5 | top |  |
| 20 | Deepburn Mantle (278946) | 14.6 |  |  |  | 14.6 | 20.8 | 11.0 | 15.1 | 15.8 | top |  |
| 21 | Feralheart Epaulets (226790) | 18.2 |  |  | 0.6 | 18.8 | 20.6 | 19.2 | 17.8 | 17.7 | top |  |
| 22 | Grovekeeper Shoulderpads (280999) | 17.1 |  |  | 1.5 | 18.6 | 19.6 | 18.4 | 18.2 | 16.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 23 | Spaulders of the Unseen (13116) | 17.8 |  |  |  | 17.8 | 19.5 | 18.9 | 15.8 | 16.6 | top |  |
| 24 | Flamescarred Shoulders (18374) | 17.9 |  |  |  | 17.9 | 19.3 | 17.7 | 16.4 | 16.6 | top |  |
| 25 | Dark Warder's Pauldrons (22241) | 17.5 |  |  |  | 17.5 | 19.2 | 17.9 | 15.8 | 16.5 | top |  |
| 26 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 17.6 |  |  |  | 17.6 | 19.0 | 17.5 | 16.0 | 15.9 | guide |  |
| 28 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 18.0 |  |  |  | 18.0 | 18.6 | 16.9 | 16.5 | 15.2 | top |  |
| 30 | Sunken Spaulders (278442) | 17.2 |  |  |  | 17.2 | 18.6 | 17.6 | 17.1 | 15.7 | top |  |
| 32 | Stormshroud Shoulders (15058) | 17.0 |  |  | 0.2 | 17.2 | 18.4 | 17.6 | 15.3 | 15.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Pauldrons (280976) | 16.9 |  |  |  | 16.9 | 17.8 | 16.5 | 16.4 | 15.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Shoulderpads (273886) | 15.0 |  |  | 1.5 | 16.6 | 17.5 | 16.3 | 16.2 | 15.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Defias Enforcer's Shoulderpads (276741) | 15.2 |  |  |  | 15.2 | 16.2 | 14.2 | 14.6 | 13.8 | unvalued: set not in the sim |  |
| 52 | Grovekeeper Pauldrons (273894) | 14.8 |  |  |  | 14.8 | 15.6 | 14.5 | 14.4 | 13.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 53 | Feralheart Mantle (226785) | 13.8 |  |  | 0.6 | 14.4 | 15.1 | 14.3 | 14.0 | 12.8 | set partner |  |
| 63 | Wildheart Spaulders (16718) | 12.1 |  |  | 0.9 | 13.0 | 13.8 | 13.4 | 12.9 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 8.8 |  |  | 0.6 | 9.3 | 10.2 | 9.2 | 9.3 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 6.1 |  |  | 0.6 | 6.7 | 7.6 | 7.5 | 7.0 | 6.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Mantle (16695) | 5.5 |  |  | 0.6 | 6.1 | 6.9 | 7.1 | 6.4 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Mantle (20406) | 4.5 |  |  |  | 4.5 | 4.5 | 4.5 | 4.3 | 3.9 | unvalued: set not in the sim |  |

## back (27 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 16.0 |  |  |  | 16.0 | 21.7 | 16.9 | 15.2 | 15.8 | top |  |
| 2 | Regent's Veil (278550) | 16.5 |  |  |  | 16.5 | 21.0 | 13.0 | 15.9 | 15.7 | top, current |  |
| 3 | Omenfur Pelt (278962) | 14.6 |  |  |  | 14.6 | 20.9 | 12.4 | 13.9 | 16.0 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 14.1 |  |  |  | 14.1 | 19.2 | 11.3 | 13.8 | 15.1 | top |  |
| 5 | Eskhandar's Pelt (18204) | 11.5 |  |  | 0.2 | 11.7 | 16.3 | 9.1 | 12.1 | 12.7 | top |  |
| 6 | Stalwart Cloak (272415) | 11.6 |  |  |  | 11.6 | 15.9 | 8.5 | 11.7 | 11.9 | top, guide |  |
| 7 | Shifting Cloak (18511) | 12.8 |  |  |  | 12.8 | 14.7 | 14.3 | 10.1 | 12.5 | top |  |
| 8 | Howler's Furs (272414) | 10.0 |  |  |  | 10.0 | 14.4 | 7.1 | 10.3 | 11.0 | top, guide |  |
| 9 | Astral Veil (278539) | 9.3 |  |  |  | 9.3 | 14.0 | 6.9 | 9.9 | 10.4 | top |  |
| 10 | Redoubt Cloak (18495) | 13.1 |  |  |  | 13.1 | 13.4 | 12.3 | 11.4 | 10.1 | top, guide |  |
| 11 | Shroud of Bygone Thrones (278514) | 11.5 |  |  |  | 11.5 | 13.3 | 11.8 | 10.7 | 11.2 | top |  |
| 12 | Decayer's Drape (278270) | 9.0 |  |  |  | 9.0 | 12.9 | 6.2 | 9.2 | 9.7 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 11.6 |  |  |  | 11.6 | 12.9 | 11.0 | 10.6 | 10.7 | top, guide |  |
| 14 | Phantom Commander Cloak (278259) | 10.6 |  |  |  | 10.6 | 12.3 | 12.0 | 9.0 | 10.6 | top |  |
| 15 | Drape of the Black Thorn (278215) | 11.1 |  |  |  | 11.1 | 12.3 | 10.1 | 10.8 | 10.4 | top |  |
| 16 | Predator's Shroud (287044) | 10.6 |  |  |  | 10.6 | 11.8 | 10.0 | 9.6 | 9.7 | top |  |
| 17 | Pale Moon Cloak (18734) | 9.8 |  |  |  | 9.8 | 11.7 | 8.4 | 9.6 | 9.7 | top |  |
| 18 | Deathguard's Cloak (20068) | 10.5 |  |  |  | 10.5 | 11.7 | 9.8 | 9.8 | 9.9 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 10.4 |  |  |  | 10.4 | 11.7 | 10.8 | 9.0 | 9.7 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 9.0 |  |  |  | 9.0 | 11.4 | 7.1 | 9.0 | 8.8 | top |  |
| 21 | Bloodmoon Cloak (12967) | 11.0 |  |  |  | 11.0 | 11.3 | 9.8 | 9.9 | 8.8 | top |  |
| 22 | The Emperor's New Cape (11930) | 10.3 |  |  |  | 10.3 | 11.3 | 9.6 | 9.3 | 9.2 | top |  |
| 23 | Fel Cape (279269) | 10.1 |  |  |  | 10.1 | 10.8 | 9.1 | 9.7 | 9.0 | top |  |
| 24 | Phantasmal Cloak (18689) | 9.6 |  |  |  | 9.6 | 10.5 | 8.6 | 9.2 | 8.8 | top |  |
| 25 | Cloak of Warding (18413) | 10.0 |  |  |  | 10.0 | 10.4 | 10.4 | 8.9 | 8.2 | top, guide |  |
| 28 | Cape of the Black Baron (13340) | 8.6 |  |  |  | 8.6 | 9.9 | 9.4 | 7.4 | 8.6 | top |  |
| 35 | Blisterbane Wrap (12552) | 8.3 |  |  |  | 8.3 | 9.5 | 9.3 | 7.2 | 8.2 | top |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 32.2 |  |  |  | 32.2 | 45.6 | 31.6 | 30.7 | 35.5 | top |  |
| 2 | Grovekeeper Armor (280988) | 37.4 |  |  | 4.1 | 41.5 | 43.7 | 40.3 | 38.0 | 36.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Tunic of the Restless (278449) | 34.4 |  |  |  | 34.4 | 42.0 | 32.5 | 32.0 | 34.0 | top |  |
| 4 | Dreambound Husk (278429) | 39.5 |  |  |  | 39.5 | 41.9 | 38.9 | 35.3 | 34.2 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 33.0 |  |  |  | 33.0 | 39.7 | 31.1 | 30.6 | 32.5 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 32.0 |  |  |  | 32.0 | 38.5 | 29.9 | 30.5 | 31.9 | top |  |
| 7 | Feralheart Armor (226804) | 34.4 |  |  | 0.6 | 35.0 | 37.5 | 33.7 | 32.1 | 31.0 | top, guide |  |
| 8 | Grovekeeper Leathers (280994) | 31.9 |  |  | 0.4 | 32.4 | 35.7 | 32.6 | 30.2 | 30.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Dawn Armor (252483) | 27.9 |  |  |  | 27.9 | 34.3 | 28.5 | 25.4 | 28.3 | top |  |
| 10 | Grovekeeper Vest (281000) | 26.1 |  |  | 1.5 | 27.6 | 33.7 | 24.5 | 27.8 | 27.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Tunic (16721) | 26.3 |  |  | 0.9 | 27.2 | 32.2 | 26.3 | 25.1 | 26.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 29.0 |  |  |  | 29.0 | 30.6 | 28.2 | 26.1 | 24.9 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 26.6 |  |  | 0.6 | 27.1 | 29.8 | 27.5 | 25.6 | 25.6 | top |  |
| 14 | Timbermaw Tunic (252484) | 25.0 |  |  |  | 25.0 | 27.6 | 25.8 | 23.1 | 24.3 | top, guide |  |
| 15 | Hyena Hide Jerkin (18478) | 24.9 |  |  |  | 24.9 | 26.1 | 25.3 | 21.8 | 21.1 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 24.0 |  |  |  | 24.0 | 26.1 | 24.9 | 21.5 | 22.3 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 25.2 |  |  |  | 25.2 | 26.0 | 23.7 | 23.0 | 21.1 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 23.6 |  |  |  | 23.6 | 25.3 | 23.4 | 21.3 | 21.2 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 25.2 |  |  |  | 25.2 | 26.0 | 23.7 | 23.0 | 21.1 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 23.6 |  |  |  | 23.6 | 25.3 | 23.4 | 21.3 | 21.2 | top |  |
| 19 | Demonhide Harness (278608) | 24.7 |  |  |  | 24.7 | 25.9 | 23.9 | 23.9 | 21.9 | top |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 24.6 |  |  |  | 24.6 | 25.4 | 23.2 | 22.5 | 20.6 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 23.4 |  |  |  | 23.4 | 25.2 | 23.2 | 21.2 | 21.1 | top |  |
| 21 | Defias Enforcer's Chest (287020) | 23.1 |  |  |  | 23.1 | 25.3 | 23.4 | 20.8 | 21.6 | top, unvalued: set not in the sim |  |
| 22 | Nightshade Tunic of the Champion (10220, suffix 990575) | 24.3 |  |  |  | 24.3 | 25.1 | 22.9 | 22.2 | 20.4 | top |  |
| 25 | Grovekeeper Chestguard (280974) | 23.3 |  |  |  | 23.3 | 24.7 | 22.9 | 22.8 | 20.8 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Cadaverous Armor (14637) | 21.1 |  |  | 1.3 | 22.3 | 23.8 | 21.6 | 20.8 | 20.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 31 | Feralheart Embrace (226783) | 21.3 |  |  | 0.6 | 21.8 | 23.1 | 21.7 | 21.2 | 19.5 | set partner |  |
| 47 | Feralheart Vest (226776) | 19.5 |  |  | 0.6 | 20.0 | 21.0 | 19.7 | 19.4 | 17.8 | set partner |  |
| 54 | Stormshroud Armor (15056) | 17.6 |  |  | 0.2 | 17.8 | 18.9 | 19.3 | 16.0 | 16.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Wildheart Vest (16706) | 17.0 |  |  | 0.9 | 18.0 | 18.9 | 18.2 | 17.6 | 16.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Robe (16700) | 12.5 |  |  | 0.6 | 13.1 | 14.3 | 12.8 | 13.0 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 10.1 |  |  | 0.6 | 10.7 | 11.8 | 11.1 | 10.8 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Tunic (13388) | 10.1 |  |  | 0.6 | 10.7 | 11.7 | 10.9 | 10.7 | 9.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 8.8 |  |  | 0.6 | 9.4 | 10.5 | 10.3 | 9.7 | 8.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 6.0 |  |  |  | 6.0 | 6.0 | 6.0 | 5.7 | 5.2 | unvalued: set not in the sim |  |

## wrist (33 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 18.8 |  |  |  | 18.8 | 25.9 | 16.2 | 17.9 | 20.0 | top, current |  |
| 2 | Destructive Bindings (278948) | 18.2 |  |  |  | 18.2 | 23.7 | 16.3 | 18.2 | 20.7 | top |  |
| 3 | Astral Bindings (278300) | 19.1 |  |  |  | 19.1 | 22.8 | 18.8 | 17.9 | 17.4 | top |  |
| 4 | Stillwind's Bindings (278502) | 17.1 |  |  |  | 17.1 | 22.1 | 15.2 | 16.2 | 17.4 | top |  |
| 5 | Blackmist Armguards (12966) | 13.5 |  |  |  | 13.5 | 17.9 | 10.6 | 13.6 | 14.0 | top, guide |  |
| 6 | Forest Stalker's Bracers (19587) | 15.5 |  |  |  | 15.5 | 17.4 | 16.0 | 13.8 | 14.8 | top |  |
| 7 | Feralheart Wristguards (226796) | 15.5 |  |  | 0.6 | 16.1 | 17.1 | 15.3 | 14.7 | 14.0 | top, guide |  |
| 8 | Bands of the Abyss (278435) | 14.8 |  |  |  | 14.8 | 16.4 | 15.2 | 13.2 | 13.9 | top |  |
| 9 | Magistrate's Cuffs (18726) | 15.3 |  |  |  | 15.3 | 15.6 | 14.5 | 13.5 | 12.0 | top |  |
| 10 | Dreamsap Wristguards (278542) | 11.1 |  |  |  | 11.1 | 15.3 | 9.2 | 11.5 | 11.8 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 13.6 |  |  |  | 13.6 | 15.2 | 14.0 | 12.1 | 13.0 | top |  |
| 12 | Yeti Hide Bracers (19113) | 13.3 |  |  |  | 13.3 | 14.4 | 12.6 | 12.2 | 12.1 | top |  |
| 13 | Malefic Bracers (18700) | 13.5 |  |  |  | 13.5 | 14.3 | 12.8 | 12.2 | 11.5 | top, guide |  |
| 14 | Feralheart Bands (226788) | 12.0 |  |  | 0.6 | 12.6 | 14.0 | 12.8 | 11.9 | 12.0 | top |  |
| 15 | Bracers of the Eclipse (18375) | 12.7 |  |  |  | 12.7 | 14.0 | 12.5 | 11.6 | 11.9 | top |  |
| 16 | Wristguards of Renown (22204) | 12.6 |  |  |  | 12.6 | 13.8 | 12.3 | 11.5 | 11.7 | top |  |
| 17 | Shadowcraft Bracers (16710) | 11.6 |  |  | 0.9 | 12.5 | 13.7 | 12.9 | 11.1 | 11.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Black Court Bindings (279047) | 9.2 |  |  |  | 9.2 | 13.2 | 6.5 | 9.5 | 9.8 | top |  |
| 19 | Moonwake Bands (278210) | 8.8 |  |  |  | 8.8 | 12.7 | 6.0 | 9.0 | 9.4 | top |  |
| 20 | War Painted Cuffs (277222) | 12.2 |  |  |  | 12.2 | 12.3 | 11.8 | 10.7 | 9.5 | top |  |
| 21 | Deepfury Bracers (13120) | 11.0 |  |  |  | 11.0 | 12.3 | 11.6 | 9.7 | 10.5 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 609) | 11.0 |  |  |  | 11.0 | 12.1 | 11.2 | 10.0 | 10.3 | top |  |
| 23 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 11.2 |  |  |  | 11.2 | 12.1 | 11.1 | 10.1 | 10.2 | top |  |
| 24 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 11.6 |  |  |  | 11.6 | 12.0 | 10.8 | 10.6 | 9.7 | top |  |
| 24 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 10.9 |  |  |  | 10.9 | 11.9 | 10.8 | 9.8 | 9.9 | top |  |
| 25 | Mighty Armsplints of the Champion (10147, suffix 990421) | 11.5 |  |  |  | 11.5 | 12.0 | 10.7 | 10.5 | 9.7 | top |  |
| 26 | Supreme Bracers of the Champion (15436, suffix 990421) | 11.5 |  |  |  | 11.5 | 12.0 | 10.7 | 10.5 | 9.7 | top |  |
| 46 | Feralheart Wraps (226775) | 8.2 |  |  | 0.6 | 8.8 | 9.4 | 8.9 | 8.7 | 8.0 | set partner |  |
| 47 | Feralheart Bindings (226782) | 8.3 |  |  | 0.6 | 8.9 | 9.4 | 8.8 | 8.7 | 8.0 | set partner |  |
| 64 | Wildheart Bracers (16714) | 5.7 |  |  | 0.9 | 6.7 | 7.3 | 7.5 | 6.8 | 6.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 5.4 |  |  | 0.6 | 6.0 | 6.6 | 5.9 | 6.0 | 5.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Bracers (16697) | 4.6 |  |  | 0.6 | 5.2 | 5.6 | 5.1 | 5.2 | 4.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Bindings (16683) | 4.3 |  |  | 0.6 | 4.9 | 5.4 | 5.1 | 5.0 | 4.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 28.5 |  |  |  | 28.5 | 36.0 | 26.0 | 27.0 | 27.2 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 27.2 |  |  | 4.1 | 31.3 | 35.9 | 30.9 | 29.5 | 28.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Talons of the Iron Raven (279503) | 27.8 |  |  |  | 27.8 | 35.8 | 29.3 | 26.2 | 27.6 | top |  |
| 4 | Mooncrusher Handguards (278924) | 27.8 |  |  |  | 27.8 | 32.6 | 27.3 | 26.1 | 25.3 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 23.0 |  |  | 4.1 | 27.1 | 31.0 | 26.7 | 25.6 | 25.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Godhunter Grips (278390) | 23.3 |  |  |  | 23.3 | 27.4 | 22.0 | 21.5 | 22.7 | top |  |
| 7 | Songwood Grasps (278941) | 18.4 |  |  |  | 18.4 | 26.1 | 14.9 | 19.7 | 21.5 | top |  |
| 8 | Feralheart Grips (226802) | 23.5 |  |  | 0.6 | 24.1 | 25.8 | 24.6 | 20.4 | 21.2 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 22.9 |  |  |  | 22.9 | 25.4 | 23.4 | 20.8 | 21.8 | top |  |
| 10 | Raider Gloves (272099) | 22.6 |  |  |  | 22.6 | 25.2 | 23.1 | 20.1 | 21.3 | top |  |
| 11 | Grovekeeper Mitts (280997) | 21.2 |  |  | 0.4 | 21.6 | 24.1 | 21.9 | 20.3 | 20.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Quickdraw Gloves (18377) | 20.4 |  |  |  | 20.4 | 21.9 | 21.4 | 17.7 | 17.7 | top |  |
| 13 | Raider Gloves (272100) | 19.4 |  |  |  | 19.4 | 21.5 | 19.8 | 17.2 | 18.3 | top, guide |  |
| 14 | Grovekeeper Mitts (273889) | 18.6 |  |  | 0.4 | 19.0 | 21.2 | 19.3 | 17.8 | 18.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Vaelorian's Clutches (278264) | 19.1 |  |  |  | 19.1 | 20.8 | 19.2 | 17.3 | 17.8 | top |  |
| 16 | Plaguebat Fur Gloves (18744) | 19.4 |  |  |  | 19.4 | 20.7 | 19.7 | 17.2 | 17.0 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 18.3 |  |  |  | 18.3 | 19.9 | 18.3 | 16.6 | 16.6 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 18.3 |  |  |  | 18.3 | 19.9 | 18.2 | 16.7 | 16.6 | top, guide |  |
| 18 | Timbermaw Brawlers (19049) | 17.5 |  |  |  | 17.5 | 19.4 | 17.4 | 16.0 | 16.7 | top |  |
| 19 | Panic Hands (260211) | 16.8 |  |  |  | 16.8 | 18.5 | 16.5 | 15.4 | 15.7 | top |  |
| 20 | Shadowcraft Gloves (16712) | 16.0 |  |  | 0.9 | 17.0 | 18.5 | 17.0 | 15.5 | 15.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Feralheart Fists (226793) | 15.8 |  |  | 0.6 | 16.4 | 18.2 | 16.8 | 15.3 | 15.6 | top |  |
| 22 | Grovekeeper Handguards (280965) | 16.4 |  |  |  | 16.4 | 17.8 | 16.3 | 16.3 | 15.1 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Grovekeeper Grips (281003) | 15.1 |  |  | 1.5 | 16.6 | 17.6 | 16.3 | 16.3 | 15.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 33 | Cadaverous Gloves (14640) | 14.2 |  |  | 1.3 | 15.4 | 16.5 | 14.5 | 14.8 | 14.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 34 | Stormshroud Gloves (21278) | 12.2 |  |  | 0.2 | 12.4 | 16.4 | 10.6 | 12.6 | 13.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Handguards (273893) | 14.6 |  |  |  | 14.6 | 15.8 | 14.5 | 14.5 | 13.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Grovekeeper Grips (273885) | 13.3 |  |  | 1.5 | 14.8 | 15.7 | 14.5 | 14.6 | 13.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 45 | Dreadmist Wraps (16705) | 10.0 |  |  | 0.6 | 10.6 | 14.9 | 8.1 | 11.0 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Hands (226777) | 11.3 |  |  | 0.6 | 11.9 | 12.6 | 11.9 | 11.7 | 10.7 | set partner |  |
| 68 | Feralheart Gauntlets (226784) | 11.1 |  |  | 0.6 | 11.7 | 12.3 | 11.6 | 11.4 | 10.4 | set partner |  |
| 92 | Wildheart Gloves (16717) | 7.9 |  |  | 0.9 | 8.8 | 9.0 | 9.4 | 8.6 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Gloves (16684) | 6.0 |  |  | 0.6 | 6.6 | 7.2 | 6.8 | 6.7 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Gloves (16692) | 6.1 |  |  | 0.6 | 6.7 | 7.2 | 6.7 | 6.7 | 6.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 30.6 |  |  |  | 30.6 | 32.8 | 31.7 | 26.1 | 26.1 | top, current |  |
| 2 | Lover's Guile (278965) | 23.9 |  |  |  | 23.9 | 30.6 | 21.4 | 22.5 | 24.4 | top |  |
| 3 | Feralheart Waistguard (226797) | 22.2 |  |  | 0.6 | 22.8 | 24.2 | 22.2 | 20.3 | 19.5 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 18.2 |  |  |  | 18.2 | 24.1 | 18.7 | 17.3 | 19.6 | top |  |
| 5 | Wildkeeper's Cord (278204) | 15.7 |  |  |  | 15.7 | 22.0 | 12.3 | 16.3 | 16.7 | top |  |
| 6 | Shifter's Belt (272396) | 19.5 |  |  |  | 19.5 | 21.9 | 20.0 | 17.4 | 18.7 | top, guide |  |
| 7 | Winterhide Cinch (278616) | 16.9 |  |  |  | 16.9 | 21.4 | 17.4 | 17.2 | 17.3 | top |  |
| 8 | Feralheart Girdle (226789) | 16.5 |  |  | 0.6 | 17.1 | 21.3 | 16.0 | 16.6 | 17.4 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 20.1 |  |  |  | 20.1 | 20.8 | 20.1 | 17.3 | 16.2 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 17.9 |  |  |  | 17.9 | 19.5 | 17.4 | 16.4 | 16.1 | top, guide |  |
| 11 | Nagmara's Whipping Belt (11866) | 18.7 |  |  |  | 18.7 | 19.2 | 18.0 | 16.5 | 15.0 | top |  |
| 12 | Might of the Timbermaw (19044) | 16.4 |  |  |  | 16.4 | 18.3 | 16.3 | 15.0 | 15.7 | top |  |
| 13 | Vosh'gajin's Strand (13962) | 17.1 |  |  |  | 17.1 | 18.0 | 18.2 | 14.3 | 14.8 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 17.1 |  |  |  | 17.1 | 18.0 | 16.3 | 15.5 | 14.7 | top |  |
| 15 | Frostbite Girdle (14502) | 16.5 |  |  |  | 16.5 | 18.0 | 16.3 | 14.9 | 15.0 | top |  |
| 16 | Serpentine Sash (13118) | 16.3 |  |  |  | 16.3 | 17.9 | 16.0 | 14.7 | 15.1 | top |  |
| 17 | Belt of the Trickster (22325) | 16.0 |  |  |  | 16.0 | 17.7 | 16.8 | 14.1 | 14.9 | top |  |
| 18 | Shadowcraft Belt (16713) | 15.1 |  |  | 0.9 | 16.0 | 17.5 | 16.1 | 14.6 | 15.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Frostwolf Leather Belt (19089) | 16.0 |  |  |  | 16.0 | 17.5 | 15.3 | 14.7 | 14.7 | top |  |
| 20 | Cadaverous Belt (14636) | 14.6 |  |  | 1.3 | 15.9 | 17.2 | 15.2 | 14.6 | 15.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 21 | Hivethrasher's Girdle (275614) | 15.5 |  |  |  | 15.5 | 16.6 | 14.4 | 14.4 | 13.7 | top, guide |  |
| 22 | Cloudrunner Girdle (13252) | 14.9 |  |  |  | 14.9 | 16.6 | 15.7 | 13.6 | 14.4 | top, guide |  |
| 23 | Defiler's Leather Girdle (20190) | 14.2 |  |  | 0.8 | 15.1 | 16.3 | 14.6 | 14.6 | 14.2 | top |  |
| 42 | Defiler's Lizardhide Girdle (20171) | 11.7 |  |  | 0.8 | 12.5 | 13.7 | 13.3 | 12.6 | 11.8 | set partner |  |
| 45 | Feralheart Sash (226772) | 11.9 |  |  | 0.6 | 12.5 | 13.5 | 12.8 | 12.4 | 11.6 | set partner |  |
| 53 | Feralheart Cord (226780) | 11.2 |  |  | 0.6 | 11.8 | 12.5 | 11.6 | 11.5 | 10.5 | set partner |  |
| 62 | Wildheart Belt (16716) | 9.4 |  |  | 0.9 | 10.4 | 11.1 | 10.7 | 10.4 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Belt (16702) | 6.2 |  |  | 0.6 | 6.8 | 7.5 | 6.9 | 6.9 | 6.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 4.8 |  |  | 0.6 | 5.4 | 6.2 | 6.2 | 5.8 | 5.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 4.2 |  |  | 0.6 | 4.7 | 5.5 | 5.6 | 5.1 | 4.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 36.2 |  |  | 4.1 | 40.3 | 42.9 | 39.6 | 36.6 | 36.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 36.5 |  |  |  | 36.5 | 41.9 | 36.5 | 33.2 | 33.0 | top, guide |  |
| 3 | Nightsaber Leggings (279488) | 32.8 |  |  |  | 32.8 | 39.1 | 30.3 | 30.3 | 31.5 | top |  |
| 4 | Dusksong Dungarees (278294) | 31.9 |  |  |  | 31.9 | 38.5 | 33.8 | 29.9 | 31.7 | top |  |
| 5 | Leggings of Forgotten Duty (278248) | 34.8 |  |  |  | 34.8 | 37.6 | 33.7 | 31.4 | 29.5 | top |  |
| 6 | Grovekeeper Leggings (273896) | 31.0 |  |  | 4.1 | 35.1 | 37.3 | 34.5 | 32.0 | 31.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Leggings of the White Summit (278319) | 29.7 |  |  |  | 29.7 | 36.4 | 24.8 | 29.4 | 29.3 | top |  |
| 8 | Feralheart Legguards (226799) | 32.8 |  |  | 0.6 | 33.4 | 35.2 | 31.9 | 30.1 | 28.4 | top, guide |  |
| 9 | Outrider's Leather Pants (22740) | 31.4 |  |  |  | 31.4 | 34.4 | 31.4 | 28.5 | 28.8 | top |  |
| 10 | Grovekeeper Kilt (280995) | 28.3 |  |  | 0.4 | 28.7 | 31.8 | 28.8 | 27.2 | 27.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Plaguehound Leggings (18736) | 24.7 |  |  |  | 24.7 | 30.6 | 23.9 | 22.6 | 24.8 | top |  |
| 12 | Warstrife Leggings (11821) | 28.0 |  |  |  | 28.0 | 29.8 | 28.0 | 24.0 | 24.3 | top, guide |  |
| 13 | Outrider's Lizardhide Pants (22741) | 26.6 |  |  |  | 26.6 | 29.5 | 26.5 | 25.5 | 25.0 | top, guide |  |
| 14 | Grovekeeper Kilt (273888) | 24.8 |  |  | 0.4 | 25.2 | 28.0 | 25.2 | 23.9 | 23.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 26.2 |  |  |  | 26.2 | 27.5 | 26.2 | 22.8 | 22.0 | top |  |
| 16 | Blademaster Leggings (12963) | 21.4 |  |  |  | 21.4 | 27.0 | 21.5 | 18.9 | 22.7 | top |  |
| 17 | Dreadspun Legwraps (278934) | 18.7 |  |  |  | 18.7 | 25.7 | 15.3 | 19.4 | 20.0 | top |  |
| 18 | Warbear Woolies (15065) | 23.1 |  |  |  | 23.1 | 25.6 | 22.9 | 21.1 | 22.0 | top, guide |  |
| 19 | Shadowcraft Pants (16709) | 22.4 |  |  | 0.9 | 23.4 | 25.4 | 24.0 | 20.9 | 21.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cured Staghide Leggings (276339) | 24.1 |  |  |  | 24.1 | 25.2 | 24.5 | 20.9 | 20.0 | top |  |
| 21 | Unbridled Leggings (18298) | 24.3 |  |  |  | 24.3 | 25.0 | 23.2 | 21.8 | 19.9 | top |  |
| 22 | Feralheart Trousers (226791) | 22.0 |  |  | 0.6 | 22.6 | 24.6 | 22.4 | 21.3 | 21.0 | top |  |
| 23 | Cadaverous Leggings (14638) | 21.3 |  |  | 1.3 | 22.5 | 24.2 | 21.3 | 21.0 | 20.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 24 | Grovekeeper Trousers (281001) | 21.2 |  |  | 1.5 | 22.7 | 24.1 | 22.3 | 22.3 | 20.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 22.9 |  |  |  | 22.9 | 23.7 | 21.5 | 20.9 | 19.2 | top |  |
| 29 | Defias Enforcer's Legguards (276746) | 18.3 |  |  |  | 18.3 | 23.3 | 17.6 | 17.1 | 19.0 | unvalued: set not in the sim |  |
| 36 | Grovekeeper Legguards (280971) | 21.2 |  |  |  | 21.2 | 22.6 | 20.8 | 20.8 | 19.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Trousers (273884) | 18.3 |  |  | 1.5 | 19.8 | 21.1 | 19.5 | 19.5 | 17.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 46 | Grovekeeper Legguards (273892) | 18.3 |  |  |  | 18.3 | 19.5 | 18.0 | 18.0 | 16.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Wildheart Kilt (16719) | 17.1 |  |  | 0.9 | 18.0 | 19.2 | 17.6 | 17.6 | 16.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Pants (226787) | 16.5 |  |  | 0.6 | 17.1 | 18.0 | 16.9 | 16.6 | 15.2 | set partner |  |
| 67 | Stormshroud Pants (15057) | 15.6 |  |  | 0.2 | 15.8 | 17.0 | 17.3 | 14.2 | 15.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Feralheart Kilt (226779) | 15.9 |  |  | 0.6 | 16.5 | 17.3 | 16.5 | 16.1 | 14.7 | set partner |  |
| 80 | Magister's Leggings (16687) | 11.1 |  |  | 0.6 | 11.7 | 15.8 | 9.9 | 12.2 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 10.0 |  |  | 0.6 | 10.6 | 11.4 | 10.3 | 10.5 | 9.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | The Postmaster's Trousers (13389) | 8.9 |  |  | 0.6 | 9.5 | 10.5 | 9.8 | 9.6 | 8.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 9.1 |  |  | 0.6 | 9.6 | 10.4 | 9.6 | 9.6 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 27.7 |  |  | 4.1 | 31.8 | 35.9 | 28.8 | 30.0 | 29.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 29.8 |  |  |  | 29.8 | 35.4 | 25.5 | 28.0 | 27.3 | top |  |
| 3 | Grovekeeper Treads (273899) | 24.2 |  |  | 4.1 | 28.3 | 31.9 | 25.7 | 26.8 | 25.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 20.6 |  |  |  | 20.6 | 28.6 | 16.3 | 21.3 | 21.8 | top |  |
| 5 | Drudge Boots (21532) | 24.9 |  |  |  | 24.9 | 27.2 | 24.4 | 23.1 | 23.3 | top |  |
| 6 | Stillwater Striders (278930) | 24.0 |  |  |  | 24.0 | 26.4 | 24.7 | 21.6 | 22.3 | top |  |
| 7 | Grovekeeper Sandals (280996) | 23.2 |  |  | 0.4 | 23.7 | 26.3 | 24.1 | 21.8 | 22.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 23.6 |  |  |  | 23.6 | 25.8 | 23.7 | 21.4 | 21.7 | top |  |
| 9 | Boots of Hidden Tracks (278503) | 23.4 |  |  |  | 23.4 | 25.7 | 24.4 | 20.6 | 21.7 | top |  |
| 10 | Feralheart Treads (226803) | 23.3 |  |  | 0.6 | 23.9 | 25.5 | 22.4 | 22.0 | 21.0 | top, guide |  |
| 11 | Grovewalker Treads (278211) | 19.5 |  |  |  | 19.5 | 24.8 | 18.6 | 18.2 | 20.2 | top |  |
| 12 | Grovekeeper Stompers (281002) | 18.2 |  |  | 1.5 | 19.7 | 24.3 | 17.3 | 19.9 | 19.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Sandals (273891) | 20.3 |  |  | 0.4 | 20.7 | 22.9 | 21.1 | 19.1 | 19.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Boots of Ferocity (22472) | 21.4 |  |  |  | 21.4 | 22.6 | 21.1 | 19.0 | 18.4 | top, guide |  |
| 15 | Ash Covered Boots (18716) | 20.9 |  |  |  | 20.9 | 22.6 | 21.9 | 17.5 | 18.8 | top, guide |  |
| 16 | Defiler's Leather Boots (20186) | 19.4 |  |  | 0.8 | 20.2 | 21.9 | 19.7 | 18.7 | 18.5 | top |  |
| 17 | Grovekeeper Stompers (273887) | 16.0 |  |  | 1.5 | 17.5 | 21.7 | 15.4 | 17.8 | 17.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Boots (16711) | 17.9 |  |  | 0.9 | 18.8 | 21.5 | 18.9 | 17.0 | 18.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Dawn Treaders (19052) | 19.2 |  |  |  | 19.2 | 20.9 | 18.6 | 17.5 | 17.6 | top |  |
| 20 | Defiler's Lizardhide Boots (20167) | 18.1 |  |  | 0.8 | 18.9 | 20.6 | 18.6 | 17.9 | 17.4 | top |  |
| 21 | Dunestalker's Boots (20715) | 18.6 |  |  |  | 18.6 | 20.4 | 18.9 | 16.7 | 17.4 | top |  |
| 22 | Potent Treads (279906) | 19.5 |  |  |  | 19.5 | 20.4 | 19.3 | 17.9 | 16.3 | top |  |
| 23 | Feralheart Walkers (226794) | 17.9 |  |  | 0.6 | 18.5 | 20.3 | 18.7 | 17.4 | 17.4 | top |  |
| 24 | Mongoose Boots (18506) | 18.1 |  |  |  | 18.1 | 19.8 | 18.9 | 16.0 | 16.7 | top |  |
| 25 | Cadaverous Walkers (14641) | 17.4 |  |  | 1.3 | 18.6 | 19.7 | 17.0 | 17.8 | 16.7 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Grovekeeper Boots (280967) | 15.6 |  |  |  | 15.6 | 16.8 | 15.8 | 15.5 | 14.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Defias Enforcer's Prowlers (287021) | 14.7 |  |  |  | 14.7 | 15.6 | 13.3 | 14.0 | 13.1 | unvalued: set not in the sim |  |
| 58 | Grovekeeper Boots (273895) | 13.7 |  |  |  | 13.7 | 14.8 | 13.9 | 13.6 | 12.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 64 | Feralheart Galoshes (226774) | 12.7 |  |  | 0.6 | 13.3 | 14.1 | 13.4 | 13.1 | 12.0 | set partner |  |
| 65 | Feralheart Sandals (226781) | 12.8 |  |  | 0.6 | 13.4 | 14.0 | 13.3 | 13.1 | 12.0 | set partner |  |
| 73 | Wildheart Boots (16715) | 11.7 |  |  | 0.9 | 12.6 | 13.2 | 12.4 | 12.2 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Sandals (16704) | 9.4 |  |  | 0.6 | 10.0 | 10.7 | 9.2 | 9.7 | 8.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | The Postmaster's Treads (13391) | 8.4 |  |  | 0.6 | 9.0 | 9.9 | 8.9 | 9.0 | 8.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 116 | Devout Sandals (16691) | 6.9 |  |  | 0.6 | 7.5 | 8.0 | 7.4 | 7.4 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 6.2 |  |  | 0.6 | 6.8 | 7.4 | 7.1 | 6.8 | 6.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 6.5 |  |  |  | 6.5 | 6.8 | 5.8 | 6.2 | 5.6 | unvalued: set not in the sim |  |

## finger (36 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 10.8 |  |  |  | 10.8 | 17.6 | 7.6 | 10.7 | 12.8 | top, current |  |
| 2 | Band of Fallen Ambition (280212) | 9.5 |  |  |  | 9.5 | 16.9 | 6.8 | 9.5 | 12.7 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 13.0 |  |  |  | 13.0 | 16.6 | 12.9 | 11.8 | 11.5 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 12.1 |  |  |  | 12.1 | 15.6 | 12.2 | 11.0 | 10.7 | top |  |
| 5 | The Uncertain Circle (278945) | 10.2 |  |  |  | 10.2 | 14.8 | 11.4 | 9.2 | 11.3 | top |  |
| 6 | Nordrassil's Ward (279518) | 13.7 |  |  |  | 13.7 | 14.6 | 12.7 | 12.0 | 10.9 | top, current |  |
| 7 | Tracker's Signet of Vigilance (275975) | 10.7 |  |  |  | 10.7 | 14.3 | 11.0 | 9.9 | 9.8 | top |  |
| 8 | Ring of Root and Star (278506) | 10.0 |  |  |  | 10.0 | 14.2 | 9.9 | 9.6 | 10.0 | top |  |
| 9 | Warden's Signet of Ferocity (275981) | 8.9 |  |  |  | 8.9 | 13.6 | 5.5 | 9.3 | 10.2 | top |  |
| 10 | Cutthroat's Signet (272408) | 8.4 |  |  |  | 8.4 | 13.2 | 6.7 | 8.0 | 9.8 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 8.0 |  |  |  | 8.0 | 12.6 | 4.8 | 8.4 | 9.3 | top |  |
| 12 | Initiate's Signet of Vigilance (275971) | 8.8 |  |  |  | 8.8 | 12.3 | 9.3 | 8.2 | 8.3 | top |  |
| 13 | Don Julio's Band (19325) | 7.5 |  |  |  | 7.5 | 12.0 | 4.8 | 8.1 | 9.0 | top, guide |  |
| 14 | Band of the Better Half (284716) | 7.2 |  |  |  | 7.2 | 12.0 | 7.2 | 7.7 | 9.0 | top |  |
| 15 | Ring of Last Light (278311) | 7.8 |  |  |  | 7.8 | 11.8 | 5.5 | 8.2 | 9.1 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 7.0 |  |  |  | 7.0 | 11.5 | 4.0 | 7.5 | 8.4 | top |  |
| 17 | Ring of Awareness (272409) | 10.5 |  |  |  | 10.5 | 11.0 | 10.1 | 8.8 | 7.9 | top, guide |  |
| 18 | Initiate's Signet of Ferocity (275968) | 6.5 |  |  |  | 6.5 | 10.9 | 3.6 | 7.0 | 7.9 | top |  |
| 19 | Basaltus' Seal (278269) | 10.0 |  |  |  | 10.0 | 10.7 | 9.1 | 8.8 | 8.0 | top |  |
| 20 | Band of the Bound Wyrm (278395) | 5.4 |  |  |  | 5.4 | 10.5 | 2.2 | 6.1 | 7.1 | top |  |
| 23 | Band of the Steadfast Hero (22331) | 9.6 |  |  |  | 9.6 | 10.1 | 8.9 | 8.2 | 7.4 | top, guide |  |
| 24 | Myrmidon's Signet (2246) | 8.4 |  |  |  | 8.4 | 9.8 | 7.4 | 7.7 | 8.0 | top |  |
| 27 | Drakeclaw Band of Eluding (10795, suffix 1769) | 7.1 |  |  |  | 7.1 | 8.2 | 8.9 | 4.6 | 6.6 | top |  |
| 27 | Drakeclaw Band of the Monkey (10795, suffix 610) | 8.2 |  |  |  | 8.2 | 9.1 | 8.3 | 6.8 | 6.9 | top |  |
| 28 | Ezra's Seal of Authenticity (276396) | 8.0 |  |  |  | 8.0 | 9.0 | 7.7 | 6.7 | 7.1 | top |  |
| 29 | Ring of Binding (18813) | 6.9 |  |  |  | 6.9 | 8.6 | 8.0 | 6.1 | 6.4 | top |  |
| 30 | Purified Loop (278927) | 8.0 |  |  |  | 8.0 | 8.5 | 7.8 | 7.0 | 6.1 | top |  |
| 33 | Ring of Demonic Potency (18315) | 8.1 |  |  |  | 8.1 | 8.2 | 7.7 | 6.7 | 5.8 | top, guide |  |
| 34 | Naglering (11669) | 7.7 | 0.2 |  |  | 7.8 | 8.2 | 7.4 | 6.8 | 6.0 | top, guide |  |
| 35 | Band of Flesh (13373) | 7.1 |  |  |  | 7.1 | 8.1 | 6.0 | 6.7 | 6.5 | guide |  |
| 36 | Innervating Band (18701) | 6.6 |  |  |  | 6.6 | 7.9 | 6.9 | 5.5 | 6.4 | top |  |
| 38 | Ouroboros Ring (260216) | 6.6 |  |  |  | 6.6 | 7.5 | 5.6 | 6.4 | 6.1 | guide |  |
| 57 | Thrall's Resolve (12544) | 5.5 |  |  |  | 5.5 | 6.4 | 5.1 | 5.4 | 5.3 | guide |  |
| 60 | Ring of Protection (15855) | 5.4 |  |  |  | 5.4 | 6.1 | 4.8 | 5.2 | 4.8 | guide |  |
| 131 | The Postmaster's Seal (13392) | 1.7 |  |  | 0.6 | 2.3 | 2.6 | 2.0 | 2.3 | 2.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 28.6 |  |  | 28.6 | 28.6 | 28.6 | 28.6 | 28.6 | top, current |  |
| 2 | Cannonball Runner (13382) | 1.2 | 21.5 |  |  | 22.6 | 24.5 | 21.6 | 22.9 | 23.4 | top, guide |  |
| 3 | Infernal Lasso (219345) | 0.0 | 19.2 |  |  | 19.2 | 19.2 | 19.2 | 19.2 | 19.2 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.5 | 17.6 |  |  | 18.1 | 18.4 | 18.2 | 18.4 | 18.5 | top |  |
| 5 | Everlook Delivery Bot (274760) | 0.0 | 17.4 |  |  | 17.4 | 17.4 | 17.4 | 17.4 | 17.4 | top |  |
| 6 | Adaptive Combat Assistant (272437) | 1.6 | 8.3 |  |  | 9.9 | 13.5 | 10.9 | 10.5 | 11.6 | top, guide |  |
| 7 | Smokey's Lighter (13171) | 0.0 | 13.1 |  |  | 13.1 | 13.1 | 13.1 | 13.1 | 13.1 | top |  |
| 8 | Blackhand's Breadth (13965) | 1.3 | 9.7 |  |  | 11.0 | 11.3 | 11.3 | 11.2 | 11.2 | top |  |
| 9 | Seed of Eternity (278208) | 10.2 |  |  |  | 10.2 | 10.3 | 10.0 | 8.3 | 7.1 | top |  |
| 10 | Defender's Grip Stabilizer (272440) | 9.4 |  |  |  | 9.4 | 9.1 | 10.0 | 7.1 | 6.0 | top, guide |  |
| 11 | Darkmoon Card: Heroism (19287) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top, current |  |
| 12 | Prism of Duality (278304) | 2.8 |  |  |  | 2.8 | 7.2 | 0.3 | 3.5 | 4.7 | top |  |
| 13 | Golden Banana (270226) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | top |  |
| 14 | The Hanging Thread (278939) | 6.0 |  |  |  | 6.0 | 7.1 | 5.5 | 5.9 | 6.3 | top |  |
| 15 | Eye of the Beast (13968) | 1.3 | 5.4 |  |  | 6.7 | 7.0 | 7.0 | 6.8 | 6.9 | top |  |
| 16 | Left Tusk of Umbrinoth (278990) | 2.5 |  |  |  | 2.5 | 6.6 | 0.3 | 3.2 | 4.3 | top |  |
| 17 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | top, guide |  |
| 18 | Frostwolf Insignia Rank 6 (17909) | 4.3 |  |  |  | 4.3 | 5.5 | 6.4 | 1.7 | 5.2 | top, guide: unmodelled use |  |
| 19 | Onyxia Blood Talisman (18406) | 5.8 |  |  |  | 5.8 | 5.6 | 6.3 | 4.4 | 4.0 | top |  |
| 20 | Smolderweb's Eye (13213) | 2.5 |  |  |  | 2.5 | 6.2 | 0.4 | 3.1 | 4.1 | top |  |
| 21 | The Lion Horn of Stormwind (14557) | 5.8 |  |  |  | 5.8 | 5.6 | 6.2 | 4.4 | 3.7 | top, guide |  |
| 22 | Flamebreak Talisman (280071) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.7 | 5.6 | 5.8 | top |  |
| 25 | Heart of Wyrmthalak (22321) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.1 | 5.1 | 5.2 | top, guide |  |
| 26 | Second Wind (11819) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top |  |
| 29 | Linken's Boomerang (11905) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | top |  |
| 31 | Defiler's Talisman (20072) | 3.6 |  |  |  | 3.6 | 4.0 | 2.7 | 3.4 | 3.0 | guide: unmodelled use |  |
| 33 | Hand of Justice (11815) | 0.7 | 2.7 |  |  | 3.4 | 3.6 | 3.3 | 3.4 | 3.6 | guide |  |
| 34 | Force of Will (11810) | 2.9 | 0.3 |  |  | 3.2 | 3.1 | 3.4 | 2.5 | 2.1 | guide |  |
| 35 | Defiler's Talisman (21115) | 3.0 |  |  |  | 3.0 | 3.3 | 2.3 | 2.9 | 2.5 | unvalued: unmodelled use |  |
| 39 | Mark of Tyranny (13966) | 2.2 |  |  |  | 2.2 | 2.8 | 3.2 | 0.9 | 2.6 | guide |  |
| 40 | Frostwolf Insignia Rank 3 (17906) | 2.2 |  |  |  | 2.2 | 2.8 | 3.2 | 0.9 | 2.6 | unvalued: unmodelled use |  |
| 41 | Frostwolf Insignia Rank 4 (17907) | 2.2 |  |  |  | 2.2 | 2.8 | 3.2 | 0.9 | 2.6 | unvalued: unmodelled use |  |
| 42 | Frostwolf Insignia Rank 5 (17908) | 2.2 |  |  |  | 2.2 | 2.8 | 3.2 | 0.9 | 2.6 | unvalued: unmodelled use |  |
| 43 | Arena Grand Master (19024) | 2.2 |  |  |  | 2.2 | 2.8 | 3.2 | 0.9 | 2.6 | unvalued: unmodelled use |  |
| 46 | Bolt's Charged Eyeball (280032) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | guide |  |
| 49 | Ultra-Flash Shadow Reflector (18639) | 1.6 |  |  |  | 1.6 | 2.1 | 2.2 | 1.7 | 2.2 | unvalued: unmodelled use |  |
| 56 | Vigilance Charm (18370) | 1.3 |  |  |  | 1.3 | 1.7 | 1.2 | 1.3 | 1.6 | guide |  |
| 57 | Smoking Heart of the Mountain (11811) | 0.8 |  |  |  | 0.8 | 1.0 | 1.0 | 0.9 | 1.2 | guide |  |
| 67 | Mark of the Chosen (17774) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | guide |  |
| 69 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.5 | 0.4 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | -0.0 | 0.1 | 0.0 | 0.2 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 83 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 84 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 116 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (65 of 920 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 3.4 | 34.1 |  |  | 37.5 | 38.4 | 37.6 | 37.2 | 38.0 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 23.2 |  |  |  | 23.2 | 25.4 | 22.2 | 20.2 | 19.8 | top, top two-hand, guide | yes |
| 3 | Tuskblade Halberd (280059) | 12.0 |  |  |  | 12.0 | 20.0 | 13.4 | 12.0 | 14.4 | top, top two-hand, guide |  |
| 4 | Drazhuul, Harvester of Empires (278678) | 11.8 |  |  |  | 11.8 | 19.1 | 7.0 | 12.6 | 14.3 | top, top two-hand |  |
| 5 | Ancient Verdict (278991) | 17.1 |  |  |  | 17.1 | 18.8 | 15.0 | 15.6 | 14.7 | top, top two-hand |  |
| 6 | Beastslayer's Trident (279910) | 10.5 |  |  |  | 10.5 | 18.1 | 8.9 | 9.8 | 13.4 | top, top two-hand |  |
| 7 | Unyielding Maul (18531) | 16.7 |  |  |  | 16.7 | 17.6 | 16.3 | 14.5 | 12.9 | top, top two-hand, guide |  |
| 8 | Sorlandris, Branch of a Thousand Shapes (278477) | 14.0 |  |  |  | 14.0 | 17.3 | 14.8 | 12.6 | 14.4 | top, top two-hand |  |
| 9 | Worldspine Maul (278427) | 13.9 |  |  |  | 13.9 | 15.9 | 11.4 | 13.5 | 13.1 | top, top two-hand, current |  |
| 10 | Ice Barbed Spear (19106) | 13.2 |  |  |  | 13.2 | 15.6 | 12.9 | 11.6 | 12.9 | top, top two-hand |  |
| 11 | Legionite Glaive (250619) | 9.6 |  |  |  | 9.6 | 15.3 | 8.2 | 9.3 | 12.1 | top |  |
| 12 | Impervious Giant (11921) | 10.3 |  |  |  | 10.3 | 15.1 | 7.3 | 10.8 | 11.3 | top, guide |  |
| 13 | Strataspike (278614) | 11.3 |  |  |  | 11.3 | 14.4 | 13.5 | 10.4 | 12.0 | top, top two-hand |  |
| 14 | Thorium Poleaxe (250615) | 11.2 |  |  |  | 11.2 | 13.6 | 11.9 | 9.5 | 11.5 | top, top two-hand |  |
| 15 | Abysswalker Greathammer (280206) | 11.1 | 0.7 |  |  | 11.8 | 13.5 | 9.5 | 11.5 | 11.3 | top, top two-hand |  |
| 16 | Headspike (10799) | 12.4 |  |  |  | 12.4 | 13.4 | 11.2 | 11.0 | 10.2 | top, top two-hand |  |
| 17 | Lord Valthalak's Staff of Command (22335) | 8.0 |  |  |  | 8.0 | 13.0 | 5.6 | 8.9 | 9.3 | top |  |
| 18 | Bear Poking Stick (274419) | 10.5 |  |  |  | 10.5 | 12.8 | 11.2 | 8.9 | 10.8 | top |  |
| 19 | Nature's Cull (281588) | 11.2 |  |  |  | 11.2 | 12.7 | 9.2 | 10.8 | 10.2 | top |  |
| 20 | Fierce Mauler of the Champion (15266, suffix 990575) | 11.8 |  |  |  | 11.8 | 12.7 | 10.4 | 10.5 | 9.6 | top |  |
| 21 | Brutehammer of the Champion (15267, suffix 990575) | 11.8 |  |  |  | 11.8 | 12.7 | 10.4 | 10.5 | 9.6 | top |  |
| 22 | Greenhammer (279261) | 8.0 |  |  |  | 8.0 | 12.6 | 5.6 | 7.9 | 9.2 | top one-hand, guide |  |
| 23 | Soulrip Staff (278229) | 10.5 |  |  |  | 10.5 | 12.6 | 10.0 | 10.9 | 10.2 | top |  |
| 25 | The Unstoppable Force (19323) | 10.1 |  |  |  | 10.1 | 11.9 | 9.1 | 10.2 | 10.2 | top, guide: unmodelled chance on hit |  |
| 26 | Ironbark Staff (20220) | 9.7 |  |  |  | 9.7 | 11.7 | 9.9 | 10.2 | 9.7 | top |  |
| 27 | Stormwraith's Talon (278220) | 7.2 |  |  |  | 7.2 | 11.6 | 7.9 | 7.3 | 8.5 | top one-hand |  |
| 31 | Painbringer of the Champion (15265, suffix 990546) | 10.3 |  |  |  | 10.3 | 11.1 | 9.1 | 9.2 | 8.4 | top |  |
| 31 | Painbringer of the Monkey (15265, suffix 632) | 9.5 |  |  |  | 9.5 | 11.2 | 9.4 | 8.2 | 9.0 | top |  |
| 32 | Magus Long Staff of the Monkey (15276, suffix 632) | 9.5 |  |  |  | 9.5 | 11.2 | 9.4 | 8.2 | 9.0 | top |  |
| 33 | Parallax (278671) | 8.4 |  |  |  | 8.4 | 9.9 | 8.9 | 9.8 | 11.1 | top |  |
| 34 | Secare'alas, Edge of Shattering Skies (278461) | 5.4 | 0.5 |  |  | 6.0 | 11.0 | 2.7 | 6.6 | 7.7 | top one-hand |  |
| 42 | Huntsman's Harpoon (22314) | 7.8 |  |  |  | 7.8 | 9.8 | 9.7 | 5.9 | 8.3 | top |  |
| 44 | Dream's Divide (279513) | 5.4 |  |  |  | 5.4 | 9.7 | 3.0 | 6.1 | 6.7 | top one-hand |  |
| 47 | Mastersmith's Hammer (18048) | 5.3 |  |  |  | 5.3 | 9.4 | 2.6 | 5.8 | 6.5 | top one-hand |  |
| 55 | Flame Wrath (11809) | 6.4 | 1.4 |  |  | 7.8 | 8.7 | 6.4 | 7.6 | 7.3 | guide |  |
| 56 | Bandalar's Grasp (278209) | 4.4 |  |  |  | 4.4 | 8.6 | 1.7 | 4.9 | 5.8 | top one-hand |  |
| 57 | Shadowblade (2163) | 3.6 | 0.8 |  |  | 4.4 | 8.5 | 2.7 | 4.7 | 6.1 | top one-hand |  |
| 70 | Might of Hakkar (10838) | 4.5 |  |  |  | 4.5 | 6.7 | 2.6 | 4.6 | 4.8 | top one-hand |  |
| 72 | Spire of the Stoneshaper (12532) | 5.5 |  |  |  | 5.5 | 6.6 | 5.0 | 5.7 | 5.1 | unvalued: unmodelled use |  |
| 74 | Scarlet Kris (5267) | 5.6 |  |  |  | 5.6 | 6.6 | 5.5 | 4.8 | 5.3 | top one-hand |  |
| 75 | Edge of Obsession (278670) | 5.4 |  |  |  | 5.4 | 6.6 | 5.9 | 4.5 | 5.4 | top one-hand |  |
| 82 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 5.5 |  |  |  | 5.5 | 5.9 | 4.9 | 4.9 | 4.5 | top one-hand |  |
| 83 | Scout's Blade (19542) | 4.9 |  |  |  | 4.9 | 5.9 | 5.4 | 4.0 | 4.9 | top one-hand |  |
| 84 | Bagh Nakh (250618) | 4.9 |  |  |  | 4.9 | 5.9 | 5.4 | 4.0 | 4.9 | top one-hand |  |
| 85 | Timeworn Mace (18376) | 5.1 |  |  |  | 5.1 | 5.8 | 4.2 | 5.0 | 4.7 | top one-hand |  |
| 87 | Bloodfist (11744) | 2.5 | 2.8 |  |  | 5.3 | 5.7 | 4.7 | 5.2 | 5.1 | top one-hand |  |
| 88 | Tunnelweb Pincer (280085) | 4.8 |  |  |  | 4.8 | 5.6 | 4.8 | 4.3 | 4.6 | top one-hand |  |
| 92 | Dire Nail of the Monkey (10828, suffix 603) | 4.6 |  |  |  | 4.6 | 5.4 | 4.8 | 4.0 | 4.5 | top one-hand |  |
| 97 | Lefty's Brass Knuckle (22317) | 4.2 |  |  |  | 4.2 | 5.2 | 4.8 | 3.4 | 4.6 | top one-hand |  |
| 132 | Fist of Stone (17733) | 3.3 |  |  |  | 3.3 | 3.6 | 2.5 | 3.1 | 2.8 | unvalued: unmodelled chance on hit |  |
| 145 | Enchanted Azsharite Felbane Staff (10698) | 2.3 |  |  |  | 2.3 | 3.0 | 2.0 | 2.4 | 2.8 | unvalued: unmodelled use |  |
| 159 | Hammer of the Titans (12796) | 2.0 |  |  |  | 2.0 | 2.5 | 1.7 | 2.0 | 2.4 | unvalued: unmodelled chance on hit |  |
| 193 | Fist of the Damned (10804) | 1.4 |  |  |  | 1.4 | 1.4 | 1.5 | 1.1 | 0.9 | unvalued: unmodelled chance on hit |  |
| 201 | Enchanted Azsharite Felbane Dagger (10697) | 1.0 |  |  |  | 1.0 | 1.4 | 0.9 | 1.1 | 1.3 | unvalued: unmodelled use |  |
| 208 | Eskhandar's Right Claw (18203) | 0.0 | 1.0 |  | 0.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | set partner |  |
| 216 | Fist of Stone (17943) | 0.7 |  |  |  | 0.7 | 0.8 | 0.7 | 0.7 | 0.7 | unvalued: unmodelled chance on hit |  |
| 238 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled chance on hit |  |
| 240 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 241 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 247 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 249 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 252 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 6.2 |  |  |  | 6.2 | 7.2 | 6.1 | 5.3 | 5.8 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 6.2 |  |  |  | 6.2 | 7.2 | 6.1 | 5.3 | 5.8 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 6.2 |  |  |  | 6.2 | 7.2 | 6.1 | 5.3 | 5.8 | top |  |
| 4 | Skull of Burning Shadows (13524) | 3.1 |  |  |  | 3.1 | 7.1 | 1.4 | 3.8 | 5.2 | top |  |
| 5 | Tome of Knowledge (13385) | 5.3 |  |  |  | 5.3 | 6.6 | 5.6 | 4.9 | 5.5 | top |  |
| 6 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.6 |  |  |  | 5.6 | 6.6 | 5.5 | 4.8 | 5.3 | top |  |
| 7 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.6 |  |  |  | 5.6 | 6.6 | 5.5 | 4.8 | 5.3 | top |  |
| 8 | Astral Orb of the Monkey (15987, suffix 611) | 5.6 |  |  |  | 5.6 | 6.6 | 5.5 | 4.8 | 5.3 | top |  |
| 9 | Resplendent Orb of the Monkey (15988, suffix 611) | 5.6 |  |  |  | 5.6 | 6.6 | 5.5 | 4.8 | 5.3 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 5.1 |  |  |  | 5.1 | 5.9 | 5.0 | 4.4 | 4.8 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 5.1 |  |  |  | 5.1 | 5.9 | 5.0 | 4.4 | 4.8 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 5.1 |  |  |  | 5.1 | 5.9 | 5.0 | 4.4 | 4.8 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 5.1 |  |  |  | 5.1 | 5.9 | 5.0 | 4.4 | 4.8 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 5.1 |  |  |  | 5.1 | 5.9 | 5.0 | 4.4 | 4.8 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 5.1 |  |  |  | 5.1 | 5.9 | 5.0 | 4.4 | 4.8 | top |  |
| 16 | Tome of the Darkspear Prophecy (272087) | 4.9 |  |  |  | 4.9 | 5.6 | 4.1 | 4.9 | 4.3 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 4.5 |  |  |  | 4.5 | 5.3 | 4.4 | 3.9 | 4.2 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 4.5 |  |  |  | 4.5 | 5.3 | 4.4 | 3.9 | 4.2 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 4.5 |  |  |  | 4.5 | 5.3 | 4.4 | 3.9 | 4.2 | top |  |
| 20 | Despair's End (278405) | 4.1 |  |  |  | 4.1 | 5.0 | 3.8 | 4.3 | 3.8 | top |  |
| 22 | Brightly Glowing Stone (18523) | 4.2 |  |  |  | 4.2 | 4.6 | 3.2 | 4.0 | 3.6 | top |  |
| 23 | Tome of the Darkspear Prophecy (272088) | 4.0 |  |  |  | 4.0 | 4.6 | 3.3 | 4.0 | 3.6 | top |  |
| 29 | Drakestone of the Falcon (10796, suffix 441) | 2.3 |  |  |  | 2.3 | 3.3 | 3.5 | 2.0 | 2.8 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 3.0 |  |  |  | 3.0 | 3.3 | 2.3 | 2.9 | 2.5 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -4.1 |  |  |  | -4.1 | -4.9 | -4.8 | -3.0 | -4.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | top, current |  |
| 2 | Enraged Idol (272428) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | top, guide |  |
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

