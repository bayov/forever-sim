# Shortlist: druid_bear_max_threat

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `bdb07624a56021d5d5b1`, in 3m1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.4% (below 8% hit), Defense 408.0 (below 440 Defense).

Final set: hit 6.4% (below 8% hit), Defense 419.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 1.1584, Dodge 1.0834, Expertise 0.7446, Crit 0.6623, Defense 0.3601, MeleeHaste 0.2604
- below 8% hit: Hit 3.0171, Expertise 2.3678, Dodge 1.3780, Crit 0.8176, Defense 0.3503, MeleeHaste 0.2409
- above 8% hit: Dodge 1.5970, Expertise 1.1984, Crit 0.7869, MeleeHaste 0.5330, Defense 0.3858, Agility 0.1625
- below 440 Defense: Hit 1.4625, Expertise 1.0153, Crit 0.7262, MeleeHaste 0.5139, Dodge 0.4373, Defense 0.2728
- above 440 Defense: Hit 1.9621, Expertise 1.4969, Dodge 1.2890, MeleeHaste 1.0599, Crit 0.7616, Defense 0.2300

## head (37 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 17.0 |  |  | 2.0 | 19.1 | 20.0 | 18.8 | 16.9 | 16.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Roostkeeper's Visage (278273) | 17.8 |  |  |  | 17.8 | 19.9 | 17.1 | 16.4 | 15.7 | top, current |  |
| 3 | Hood of Fractured Halls (278972) | 15.2 |  |  |  | 15.2 | 19.9 | 13.7 | 14.8 | 15.9 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 15.5 |  |  |  | 15.5 | 18.7 | 16.0 | 14.7 | 15.6 | top |  |
| 5 | Mask of the Dreadmother (278936) | 17.4 |  |  |  | 17.4 | 18.5 | 16.9 | 15.6 | 14.9 | top |  |
| 6 | Mask of Festering Madness (278237) | 14.6 |  |  |  | 14.6 | 18.1 | 13.6 | 13.6 | 14.7 | top |  |
| 7 | Feralheart Faceguard (226801) | 15.1 |  |  | 0.3 | 15.3 | 16.5 | 14.6 | 14.1 | 13.7 | top, guide |  |
| 8 | Mask of the Unforgiven (13404) | 12.2 |  |  |  | 12.2 | 16.2 | 10.0 | 12.0 | 12.2 | top, guide |  |
| 9 | Outlaw's Collar (279253) | 14.7 |  |  |  | 14.7 | 16.0 | 14.3 | 13.5 | 13.4 | top, guide |  |
| 10 | Starsong Circlet (278457) | 11.9 |  |  |  | 11.9 | 15.7 | 9.6 | 12.1 | 12.2 | top |  |
| 11 | Warbear Helm (252485) | 13.9 |  |  |  | 13.9 | 15.2 | 13.0 | 12.9 | 12.7 | top, guide |  |
| 12 | Grovekeeper Antlers (280992) | 13.1 |  |  | 0.2 | 13.3 | 14.8 | 13.4 | 12.7 | 12.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Cowl (280998) | 11.2 |  |  | 0.8 | 12.0 | 14.6 | 10.8 | 12.2 | 11.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Tattered Leather Hood (18698) | 11.3 |  |  |  | 11.3 | 13.8 | 9.7 | 10.8 | 10.9 | top, guide |  |
| 15 | Feralheart Cap (226792) | 12.1 |  |  | 0.3 | 12.3 | 13.8 | 12.7 | 11.7 | 11.8 | top |  |
| 16 | Bone Ring Helm (14539) | 12.4 |  |  |  | 12.4 | 13.2 | 11.7 | 11.4 | 10.7 | top, guide |  |
| 17 | Shadowcraft Cap (16707) | 11.5 |  |  | 0.5 | 12.0 | 13.0 | 11.8 | 10.9 | 11.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Eye of Rend (12587) | 10.7 |  |  |  | 10.7 | 12.3 | 9.7 | 10.5 | 10.3 | top |  |
| 19 | Ghostshroud (11925) | 11.2 |  |  |  | 11.2 | 12.3 | 11.2 | 10.2 | 10.4 | top |  |
| 20 | Shapeshifter's Helm (270117) | 11.4 |  |  |  | 11.4 | 12.3 | 12.1 | 10.1 | 9.9 | top |  |
| 22 | Defias Enforcer's Mask (287019) | 9.5 |  |  |  | 9.5 | 11.7 | 9.1 | 9.3 | 9.3 | guide: set not in the sim |  |
| 23 | Supreme Crown of the Champion (15439, suffix 990575) | 11.1 |  |  |  | 11.1 | 11.5 | 10.4 | 10.1 | 9.2 | top |  |
| 23 | Supreme Crown of the Monkey (15439, suffix 638) | 10.5 |  |  |  | 10.5 | 11.4 | 10.4 | 9.4 | 9.5 | top |  |
| 24 | Felhide Cap (18325) | 10.6 |  |  |  | 10.6 | 11.4 | 10.8 | 9.4 | 9.8 | top |  |
| 25 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 11.0 |  |  |  | 11.0 | 11.4 | 10.3 | 10.0 | 9.2 | top |  |
| 29 | Cowl of Winter's Grace (278313) | 10.3 |  |  |  | 10.3 | 11.2 | 10.2 | 10.2 | 9.3 | top |  |
| 31 | Stormrage Cover (16900) | 10.1 |  |  |  | 10.1 | 10.9 | 10.4 | 10.0 | 9.2 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Grovekeeper Cover (280977) | 9.7 |  |  |  | 9.7 | 10.3 | 9.4 | 9.5 | 8.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Feralheart Headdress (226786) | 8.7 |  |  | 0.3 | 8.9 | 9.6 | 9.0 | 8.8 | 8.2 | set partner |  |
| 44 | Feralheart Cowl (226773) | 8.5 |  |  | 0.3 | 8.8 | 9.4 | 8.9 | 8.7 | 8.1 | set partner |  |
| 57 | Wildheart Cowl (16720) | 7.1 |  |  | 0.5 | 7.5 | 8.1 | 7.7 | 7.5 | 7.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Mask (16698) | 4.7 |  |  | 0.3 | 5.0 | 5.5 | 5.1 | 5.0 | 4.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Crown (16693) | 4.3 |  |  | 0.3 | 4.7 | 5.2 | 4.8 | 4.8 | 4.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 3.8 |  |  | 0.3 | 4.1 | 4.7 | 4.6 | 4.3 | 4.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | The Postmaster's Band (13390) | 3.9 |  |  | 0.3 | 4.2 | 4.7 | 4.5 | 4.3 | 4.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 131 | Twilight Cultist Cowl (20408) | 2.5 |  |  |  | 2.5 | 2.5 | 2.5 | 2.3 | 2.1 | unvalued: set not in the sim |  |
| 135 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 5.0 |  |  |  | 5.0 | 8.6 | 3.5 | 5.1 | 6.2 | top, current |  |
| 2 | Gorget of Remorse (278475) | 4.7 |  |  |  | 4.7 | 7.8 | 4.0 | 5.0 | 5.8 | top |  |
| 3 | Great Bear's Mark (278323) | 5.8 |  |  |  | 5.8 | 7.8 | 5.7 | 5.5 | 5.6 | top |  |
| 4 | Horn of Ve'han (275736) | 4.8 |  |  |  | 4.8 | 7.3 | 3.2 | 4.7 | 5.0 | top, guide |  |
| 5 | Locket of Forbidden Love (279498) | 4.5 |  |  |  | 4.5 | 6.9 | 5.2 | 4.5 | 5.3 | top |  |
| 6 | Oath of Elune (278538) | 6.1 |  |  |  | 6.1 | 6.8 | 6.0 | 4.9 | 5.3 | top |  |
| 7 | Skywarden Pendant (278298) | 4.1 |  |  |  | 4.1 | 6.5 | 3.4 | 4.0 | 4.9 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 4.0 |  |  |  | 4.0 | 6.3 | 3.0 | 4.0 | 4.8 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 4.7 |  |  |  | 4.7 | 5.6 | 4.8 | 4.0 | 4.7 | top, guide |  |
| 10 | Talisman of Evasion (13177) | 4.3 |  |  |  | 4.3 | 4.8 | 5.2 | 2.9 | 3.8 | top, guide |  |
| 11 | Everstaring Abomination Eye (284097) | 3.1 |  |  |  | 3.1 | 5.2 | 1.6 | 3.3 | 3.6 | top |  |
| 12 | Evil Eye Pendant (18381) | 4.5 |  |  |  | 4.5 | 4.9 | 5.2 | 3.4 | 3.7 | top, guide |  |
| 13 | Beads of Ogre Might (22150) | 2.9 |  |  |  | 2.9 | 5.1 | 1.6 | 3.1 | 3.7 | top, guide |  |
| 14 | Star of Mystaria (12103) | 2.5 |  |  |  | 2.5 | 5.0 | 1.1 | 2.9 | 3.5 | top |  |
| 15 | Medallion of Grand Marshal Morris (13091) | 4.7 |  |  |  | 4.7 | 4.7 | 4.7 | 3.8 | 3.2 | top, guide |  |
| 16 | Pendant of Celerity (22340) | 2.5 |  |  |  | 2.5 | 4.7 | 1.8 | 2.5 | 3.4 | top |  |
| 17 | Artifact Seeker's Pendant (277202) | 3.8 |  |  |  | 3.8 | 4.4 | 3.4 | 3.4 | 3.6 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 2.1 |  |  |  | 2.1 | 4.2 | 1.1 | 2.5 | 2.9 | top |  |
| 19 | Mark of Captivity (287024) | 3.9 |  |  |  | 3.9 | 4.2 | 3.5 | 3.4 | 3.0 | top |  |
| 20 | Scout's Medallion (19534) | 3.5 |  |  |  | 3.5 | 4.1 | 3.5 | 2.9 | 3.4 | top |  |
| 21 | Verek's Collar (11755) | 3.6 |  |  |  | 3.6 | 4.1 | 3.9 | 2.6 | 3.4 | top |  |
| 23 | Riptide Pendant (278933) | 3.3 |  |  |  | 3.3 | 3.9 | 2.9 | 3.3 | 3.4 | top |  |
| 24 | Eskhandar's Collar (18205) | 3.1 |  |  | 0.1 | 3.2 | 3.8 | 2.9 | 3.2 | 3.1 | top |  |
| 25 | Prismatic Pendant of Eluding (12048, suffix 1772) | 2.2 |  |  |  | 2.2 | 2.9 | 3.0 | 1.3 | 2.5 | top |  |
| 25 | Prismatic Pendant of the Champion (12048, suffix 990417) | 3.4 |  |  |  | 3.4 | 3.6 | 3.0 | 3.0 | 2.8 | top |  |
| 26 | Woven Ivy Necklace (19159) | 3.0 |  |  |  | 3.0 | 3.6 | 3.0 | 2.7 | 3.0 | top |  |
| 27 | Whisperchain Amulet (278453) | 3.0 |  |  |  | 3.0 | 3.5 | 2.9 | 3.0 | 3.0 | top |  |
| 30 | Granite Necklace of the Champion (12036, suffix 990421) | 3.1 |  |  |  | 3.1 | 3.4 | 2.8 | 2.8 | 2.5 | top |  |
| 31 | Jungle Necklace of Eluding (12046, suffix 1769) | 2.1 |  |  |  | 2.1 | 2.7 | 2.9 | 1.2 | 2.4 | top |  |
| 74 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 1.6 | 1.1 | 1.4 | 1.2 | unvalued: unmodelled use |  |

## shoulder (39 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 15.3 |  |  | 2.0 | 17.4 | 18.3 | 16.9 | 15.8 | 15.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Doomwarden Spaulders (278987) | 15.2 |  |  |  | 15.2 | 17.6 | 14.9 | 14.2 | 13.7 | top |  |
| 3 | Mantle of the Greatstag (278212) | 15.6 |  |  |  | 15.6 | 16.3 | 15.2 | 13.7 | 12.9 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 13.2 |  |  | 2.0 | 15.3 | 16.1 | 14.8 | 14.0 | 13.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Spaulders of Lost Paths (278421) | 11.8 |  |  |  | 11.8 | 14.5 | 10.8 | 11.2 | 11.7 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 12.6 |  |  | 0.4 | 12.9 | 14.2 | 12.8 | 11.9 | 12.1 | top, guide |  |
| 7 | Twin Fang Mantle (278660) | 11.9 |  |  |  | 11.9 | 14.0 | 11.4 | 11.3 | 11.7 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 11.6 |  |  | 0.4 | 11.9 | 13.2 | 12.0 | 11.3 | 11.2 | top |  |
| 9 | Feralheart Pauldrons (226798) | 12.1 |  |  | 0.3 | 12.4 | 13.2 | 12.1 | 11.2 | 10.8 | top, guide |  |
| 10 | Grovekeeper Mantle (280993) | 11.6 |  |  | 0.2 | 11.8 | 13.0 | 11.7 | 11.2 | 11.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Darkspear Pauldrons (272105) | 11.8 |  |  |  | 11.8 | 12.9 | 12.3 | 10.6 | 11.0 | top, guide |  |
| 12 | Truestrike Shoulders (12927) | 9.0 |  |  |  | 9.0 | 12.1 | 7.0 | 9.1 | 9.4 | top, guide |  |
| 13 | Auroral Epaulets (278607) | 8.1 |  |  |  | 8.1 | 12.1 | 6.2 | 8.5 | 9.2 | top |  |
| 14 | Grovekeeper Mantle (273890) | 10.1 |  |  | 0.2 | 10.2 | 11.2 | 10.1 | 9.8 | 9.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Golden Mantle of the Dawn (19058) | 10.3 |  |  |  | 10.3 | 11.2 | 9.8 | 9.6 | 9.4 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 9.4 |  |  | 0.5 | 9.9 | 11.1 | 10.1 | 8.9 | 9.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Death's Clutch (14503) | 9.2 |  |  |  | 9.2 | 11.1 | 8.7 | 8.8 | 9.1 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 9.7 |  |  |  | 9.7 | 10.6 | 10.1 | 8.6 | 8.9 | top |  |
| 19 | Feralheart Spaulders (226778) | 8.0 |  |  | 0.3 | 8.2 | 10.4 | 7.2 | 8.3 | 8.2 | top |  |
| 20 | Deepburn Mantle (278946) | 7.3 |  |  |  | 7.3 | 10.4 | 5.5 | 7.5 | 7.9 | top |  |
| 21 | Feralheart Epaulets (226790) | 9.1 |  |  | 0.3 | 9.4 | 10.3 | 9.6 | 8.9 | 8.8 | top |  |
| 22 | Grovekeeper Shoulderpads (280999) | 8.6 |  |  | 0.8 | 9.3 | 9.8 | 9.2 | 9.1 | 8.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 23 | Spaulders of the Unseen (13116) | 8.9 |  |  |  | 8.9 | 9.8 | 9.4 | 7.9 | 8.3 | top |  |
| 24 | Flamescarred Shoulders (18374) | 8.9 |  |  |  | 8.9 | 9.7 | 8.8 | 8.2 | 8.3 | top |  |
| 25 | Dark Warder's Pauldrons (22241) | 8.8 |  |  |  | 8.8 | 9.6 | 8.9 | 7.9 | 8.2 | top |  |
| 26 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 8.8 |  |  |  | 8.8 | 9.5 | 8.8 | 8.0 | 8.0 | guide |  |
| 28 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 9.0 |  |  |  | 9.0 | 9.3 | 8.4 | 8.2 | 7.6 | top |  |
| 30 | Sunken Spaulders (278442) | 8.6 |  |  |  | 8.6 | 9.3 | 8.8 | 8.6 | 7.8 | top |  |
| 32 | Stormshroud Shoulders (15058) | 8.5 |  |  | 0.1 | 8.6 | 9.2 | 8.8 | 7.7 | 8.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Pauldrons (280976) | 8.4 |  |  |  | 8.4 | 8.9 | 8.2 | 8.2 | 7.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Shoulderpads (273886) | 7.5 |  |  | 0.8 | 8.3 | 8.8 | 8.2 | 8.1 | 7.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 48 | Defias Enforcer's Shoulderpads (276741) | 7.6 |  |  |  | 7.6 | 8.1 | 7.1 | 7.3 | 6.9 | unvalued: set not in the sim |  |
| 52 | Grovekeeper Pauldrons (273894) | 7.4 |  |  |  | 7.4 | 7.8 | 7.2 | 7.2 | 6.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 53 | Feralheart Mantle (226785) | 6.9 |  |  | 0.3 | 7.2 | 7.5 | 7.2 | 7.0 | 6.4 | set partner |  |
| 63 | Wildheart Spaulders (16718) | 6.0 |  |  | 0.5 | 6.5 | 6.9 | 6.7 | 6.5 | 5.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 4.4 |  |  | 0.3 | 4.7 | 5.1 | 4.6 | 4.7 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Mantle (16689) | 3.0 |  |  | 0.3 | 3.4 | 3.8 | 3.8 | 3.5 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Mantle (16695) | 2.8 |  |  | 0.3 | 3.0 | 3.5 | 3.5 | 3.2 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Mantle (20406) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | 2.1 | 1.9 | unvalued: set not in the sim |  |

## back (27 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 8.0 |  |  |  | 8.0 | 10.8 | 8.4 | 7.6 | 7.9 | top |  |
| 2 | Regent's Veil (278550) | 8.2 |  |  |  | 8.2 | 10.5 | 6.5 | 8.0 | 7.8 | top, current |  |
| 3 | Omenfur Pelt (278962) | 7.3 |  |  |  | 7.3 | 10.4 | 6.2 | 7.0 | 8.0 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 7.0 |  |  |  | 7.0 | 9.6 | 5.7 | 6.9 | 7.5 | top |  |
| 5 | Eskhandar's Pelt (18204) | 5.8 |  |  | 0.1 | 5.8 | 8.2 | 4.5 | 6.0 | 6.3 | top |  |
| 6 | Stalwart Cloak (272415) | 5.8 |  |  |  | 5.8 | 8.0 | 4.2 | 5.8 | 6.0 | top, guide |  |
| 7 | Shifting Cloak (18511) | 6.4 |  |  |  | 6.4 | 7.3 | 7.2 | 5.0 | 6.2 | top |  |
| 8 | Howler's Furs (272414) | 5.0 |  |  |  | 5.0 | 7.2 | 3.5 | 5.2 | 5.5 | top, guide |  |
| 9 | Astral Veil (278539) | 4.7 |  |  |  | 4.7 | 7.0 | 3.5 | 5.0 | 5.2 | top |  |
| 10 | Redoubt Cloak (18495) | 6.5 |  |  |  | 6.5 | 6.7 | 6.2 | 5.7 | 5.0 | top, guide |  |
| 11 | Shroud of Bygone Thrones (278514) | 5.8 |  |  |  | 5.8 | 6.7 | 5.9 | 5.3 | 5.6 | top |  |
| 12 | Decayer's Drape (278270) | 4.5 |  |  |  | 4.5 | 6.5 | 3.1 | 4.6 | 4.8 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 5.8 |  |  |  | 5.8 | 6.5 | 5.5 | 5.3 | 5.3 | top, guide |  |
| 14 | Phantom Commander Cloak (278259) | 5.3 |  |  |  | 5.3 | 6.2 | 6.0 | 4.5 | 5.3 | top |  |
| 15 | Drape of the Black Thorn (278215) | 5.5 |  |  |  | 5.5 | 6.2 | 5.0 | 5.4 | 5.2 | top |  |
| 16 | Predator's Shroud (287044) | 5.3 |  |  |  | 5.3 | 5.9 | 5.0 | 4.8 | 4.8 | top |  |
| 17 | Pale Moon Cloak (18734) | 4.9 |  |  |  | 4.9 | 5.8 | 4.2 | 4.8 | 4.8 | top |  |
| 18 | Deathguard's Cloak (20068) | 5.2 |  |  |  | 5.2 | 5.8 | 4.9 | 4.9 | 5.0 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 5.2 |  |  |  | 5.2 | 5.8 | 5.4 | 4.5 | 4.8 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 4.5 |  |  |  | 4.5 | 5.7 | 3.5 | 4.5 | 4.4 | top |  |
| 21 | Bloodmoon Cloak (12967) | 5.5 |  |  |  | 5.5 | 5.7 | 4.9 | 5.0 | 4.4 | top |  |
| 22 | The Emperor's New Cape (11930) | 5.2 |  |  |  | 5.2 | 5.7 | 4.8 | 4.7 | 4.6 | top |  |
| 23 | Fel Cape (279269) | 5.0 |  |  |  | 5.0 | 5.4 | 4.5 | 4.8 | 4.5 | top |  |
| 24 | Phantasmal Cloak (18689) | 4.8 |  |  |  | 4.8 | 5.2 | 4.3 | 4.6 | 4.4 | top |  |
| 25 | Cloak of Warding (18413) | 5.0 |  |  |  | 5.0 | 5.2 | 5.2 | 4.5 | 4.1 | top, guide |  |
| 28 | Cape of the Black Baron (13340) | 4.3 |  |  |  | 4.3 | 5.0 | 4.7 | 3.7 | 4.3 | top |  |
| 35 | Blisterbane Wrap (12552) | 4.2 |  |  |  | 4.2 | 4.8 | 4.7 | 3.6 | 4.1 | top |  |

## chest (36 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 16.1 |  |  |  | 16.1 | 22.8 | 15.8 | 15.3 | 17.8 | top |  |
| 2 | Grovekeeper Armor (280988) | 18.7 |  |  | 2.0 | 20.8 | 21.9 | 20.1 | 19.0 | 18.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Tunic of the Restless (278449) | 17.2 |  |  |  | 17.2 | 21.0 | 16.2 | 16.0 | 17.0 | top |  |
| 4 | Dreambound Husk (278429) | 19.8 |  |  |  | 19.8 | 20.9 | 19.4 | 17.6 | 17.1 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 16.5 |  |  |  | 16.5 | 19.9 | 15.6 | 15.3 | 16.2 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 16.0 |  |  |  | 16.0 | 19.2 | 14.9 | 15.2 | 15.9 | top |  |
| 7 | Feralheart Armor (226804) | 17.2 |  |  | 0.3 | 17.5 | 18.8 | 16.9 | 16.1 | 15.5 | top, guide |  |
| 8 | Grovekeeper Leathers (280994) | 15.9 |  |  | 0.2 | 16.2 | 17.9 | 16.3 | 15.1 | 15.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Dawn Armor (252483) | 13.9 |  |  |  | 13.9 | 17.1 | 14.2 | 12.7 | 14.2 | top |  |
| 10 | Grovekeeper Vest (281000) | 13.1 |  |  | 0.8 | 13.8 | 16.9 | 12.2 | 13.9 | 13.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Tunic (16721) | 13.2 |  |  | 0.5 | 13.6 | 16.1 | 13.2 | 12.6 | 13.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 14.5 |  |  |  | 14.5 | 15.3 | 14.1 | 13.1 | 12.4 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 13.3 |  |  | 0.3 | 13.6 | 14.9 | 13.8 | 12.8 | 12.8 | top |  |
| 14 | Timbermaw Tunic (252484) | 12.5 |  |  |  | 12.5 | 13.8 | 12.9 | 11.6 | 12.2 | top, guide |  |
| 15 | Hyena Hide Jerkin (18478) | 12.4 |  |  |  | 12.4 | 13.1 | 12.7 | 10.9 | 10.6 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 12.0 |  |  |  | 12.0 | 13.1 | 12.4 | 10.8 | 11.2 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 12.6 |  |  |  | 12.6 | 13.0 | 11.8 | 11.5 | 10.6 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 11.8 |  |  |  | 11.8 | 12.7 | 11.7 | 10.7 | 10.6 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 12.6 |  |  |  | 12.6 | 13.0 | 11.8 | 11.5 | 10.6 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 11.8 |  |  |  | 11.8 | 12.7 | 11.7 | 10.7 | 10.6 | top |  |
| 19 | Demonhide Harness (278608) | 12.3 |  |  |  | 12.3 | 12.9 | 11.9 | 11.9 | 10.9 | top |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 12.3 |  |  |  | 12.3 | 12.7 | 11.6 | 11.2 | 10.3 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 11.7 |  |  |  | 11.7 | 12.6 | 11.6 | 10.6 | 10.6 | top |  |
| 21 | Defias Enforcer's Chest (287020) | 11.6 |  |  |  | 11.6 | 12.7 | 11.7 | 10.4 | 10.8 | top, unvalued: set not in the sim |  |
| 22 | Nightshade Tunic of the Champion (10220, suffix 990575) | 12.2 |  |  |  | 12.2 | 12.6 | 11.4 | 11.1 | 10.2 | top |  |
| 25 | Grovekeeper Chestguard (280974) | 11.7 |  |  |  | 11.7 | 12.3 | 11.4 | 11.4 | 10.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Cadaverous Armor (14637) | 10.6 |  |  | 0.7 | 11.2 | 11.9 | 10.8 | 10.4 | 10.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 31 | Feralheart Embrace (226783) | 10.7 |  |  | 0.3 | 10.9 | 11.6 | 10.8 | 10.6 | 9.8 | set partner |  |
| 47 | Feralheart Vest (226776) | 9.8 |  |  | 0.3 | 10.0 | 10.5 | 9.8 | 9.7 | 8.9 | set partner |  |
| 54 | Stormshroud Armor (15056) | 8.8 |  |  | 0.1 | 8.9 | 9.4 | 9.7 | 8.0 | 8.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Wildheart Vest (16706) | 8.5 |  |  | 0.5 | 9.0 | 9.4 | 9.1 | 8.8 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Robe (16700) | 6.2 |  |  | 0.3 | 6.5 | 7.2 | 6.4 | 6.5 | 6.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 5.0 |  |  | 0.3 | 5.3 | 5.9 | 5.5 | 5.4 | 5.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Tunic (13388) | 5.0 |  |  | 0.3 | 5.3 | 5.8 | 5.5 | 5.3 | 4.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 4.4 |  |  | 0.3 | 4.7 | 5.2 | 5.2 | 4.8 | 4.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 2.9 | 2.6 | unvalued: set not in the sim |  |

## wrist (33 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 9.4 |  |  |  | 9.4 | 12.9 | 8.1 | 8.9 | 10.0 | top, current |  |
| 2 | Destructive Bindings (278948) | 9.1 |  |  |  | 9.1 | 11.8 | 8.2 | 9.1 | 10.3 | top |  |
| 3 | Astral Bindings (278300) | 9.6 |  |  |  | 9.6 | 11.4 | 9.4 | 8.9 | 8.7 | top |  |
| 4 | Stillwind's Bindings (278502) | 8.6 |  |  |  | 8.6 | 11.1 | 7.6 | 8.1 | 8.7 | top |  |
| 5 | Blackmist Armguards (12966) | 6.8 |  |  |  | 6.8 | 8.9 | 5.3 | 6.8 | 7.0 | top, guide |  |
| 6 | Forest Stalker's Bracers (19587) | 7.8 |  |  |  | 7.8 | 8.7 | 8.0 | 6.9 | 7.4 | top |  |
| 7 | Feralheart Wristguards (226796) | 7.8 |  |  | 0.3 | 8.1 | 8.6 | 7.7 | 7.3 | 7.0 | top, guide |  |
| 8 | Bands of the Abyss (278435) | 7.4 |  |  |  | 7.4 | 8.2 | 7.6 | 6.6 | 7.0 | top |  |
| 9 | Magistrate's Cuffs (18726) | 7.7 |  |  |  | 7.7 | 7.8 | 7.2 | 6.8 | 6.0 | top |  |
| 10 | Dreamsap Wristguards (278542) | 5.5 |  |  |  | 5.5 | 7.7 | 4.6 | 5.8 | 5.9 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 6.8 |  |  |  | 6.8 | 7.6 | 7.0 | 6.0 | 6.5 | top |  |
| 12 | Yeti Hide Bracers (19113) | 6.7 |  |  |  | 6.7 | 7.2 | 6.3 | 6.1 | 6.0 | top |  |
| 13 | Malefic Bracers (18700) | 6.8 |  |  |  | 6.8 | 7.2 | 6.4 | 6.1 | 5.8 | top, guide |  |
| 14 | Feralheart Bands (226788) | 6.0 |  |  | 0.3 | 6.3 | 7.0 | 6.4 | 6.0 | 6.0 | top |  |
| 15 | Bracers of the Eclipse (18375) | 6.3 |  |  |  | 6.3 | 7.0 | 6.2 | 5.8 | 6.0 | top |  |
| 16 | Wristguards of Renown (22204) | 6.3 |  |  |  | 6.3 | 6.9 | 6.2 | 5.8 | 5.8 | top |  |
| 17 | Shadowcraft Bracers (16710) | 5.8 |  |  | 0.5 | 6.2 | 6.8 | 6.5 | 5.5 | 5.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Black Court Bindings (279047) | 4.6 |  |  |  | 4.6 | 6.6 | 3.2 | 4.8 | 4.9 | top |  |
| 19 | Moonwake Bands (278210) | 4.4 |  |  |  | 4.4 | 6.3 | 3.0 | 4.5 | 4.7 | top |  |
| 20 | War Painted Cuffs (277222) | 6.1 |  |  |  | 6.1 | 6.2 | 5.9 | 5.3 | 4.8 | top |  |
| 21 | Deepfury Bracers (13120) | 5.5 |  |  |  | 5.5 | 6.2 | 5.8 | 4.8 | 5.2 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 609) | 5.5 |  |  |  | 5.5 | 6.0 | 5.6 | 5.0 | 5.2 | top |  |
| 23 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 5.6 |  |  |  | 5.6 | 6.0 | 5.5 | 5.0 | 5.1 | top |  |
| 24 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 5.8 |  |  |  | 5.8 | 6.0 | 5.4 | 5.3 | 4.8 | top |  |
| 24 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 5.5 |  |  |  | 5.5 | 6.0 | 5.4 | 4.9 | 5.0 | top |  |
| 25 | Mighty Armsplints of the Champion (10147, suffix 990421) | 5.8 |  |  |  | 5.8 | 6.0 | 5.3 | 5.2 | 4.8 | top |  |
| 26 | Supreme Bracers of the Champion (15436, suffix 990421) | 5.8 |  |  |  | 5.8 | 6.0 | 5.3 | 5.2 | 4.8 | top |  |
| 46 | Feralheart Wraps (226775) | 4.1 |  |  | 0.3 | 4.4 | 4.7 | 4.5 | 4.3 | 4.0 | set partner |  |
| 47 | Feralheart Bindings (226782) | 4.2 |  |  | 0.3 | 4.5 | 4.7 | 4.4 | 4.3 | 4.0 | set partner |  |
| 64 | Wildheart Bracers (16714) | 2.9 |  |  | 0.5 | 3.4 | 3.6 | 3.8 | 3.4 | 3.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 2.7 |  |  | 0.3 | 3.0 | 3.3 | 3.0 | 3.0 | 2.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Devout Bracers (16697) | 2.3 |  |  | 0.3 | 2.6 | 2.8 | 2.5 | 2.6 | 2.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Bindings (16683) | 2.1 |  |  | 0.3 | 2.5 | 2.7 | 2.5 | 2.5 | 2.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 14.2 |  |  |  | 14.2 | 18.0 | 13.0 | 13.5 | 13.6 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 13.6 |  |  | 2.0 | 15.7 | 17.9 | 15.4 | 14.8 | 14.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Talons of the Iron Raven (279503) | 13.9 |  |  |  | 13.9 | 17.9 | 14.7 | 13.1 | 13.8 | top |  |
| 4 | Mooncrusher Handguards (278924) | 13.9 |  |  |  | 13.9 | 16.3 | 13.7 | 13.1 | 12.7 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 11.5 |  |  | 2.0 | 13.6 | 15.5 | 13.3 | 12.8 | 12.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Godhunter Grips (278390) | 11.7 |  |  |  | 11.7 | 13.7 | 11.0 | 10.8 | 11.3 | top |  |
| 7 | Songwood Grasps (278941) | 9.2 |  |  |  | 9.2 | 13.1 | 7.5 | 9.8 | 10.8 | top |  |
| 8 | Feralheart Grips (226802) | 11.8 |  |  | 0.3 | 12.1 | 12.9 | 12.3 | 10.2 | 10.6 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 11.4 |  |  |  | 11.4 | 12.7 | 11.7 | 10.4 | 10.9 | top |  |
| 10 | Raider Gloves (272099) | 11.3 |  |  |  | 11.3 | 12.6 | 11.6 | 10.1 | 10.7 | top |  |
| 11 | Grovekeeper Mitts (280997) | 10.6 |  |  | 0.2 | 10.8 | 12.1 | 10.9 | 10.2 | 10.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Quickdraw Gloves (18377) | 10.2 |  |  |  | 10.2 | 10.9 | 10.7 | 8.8 | 8.8 | top |  |
| 13 | Raider Gloves (272100) | 9.7 |  |  |  | 9.7 | 10.8 | 9.9 | 8.6 | 9.2 | top, guide |  |
| 14 | Grovekeeper Mitts (273889) | 9.3 |  |  | 0.2 | 9.5 | 10.6 | 9.7 | 8.9 | 9.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Vaelorian's Clutches (278264) | 9.6 |  |  |  | 9.6 | 10.4 | 9.6 | 8.7 | 8.9 | top |  |
| 16 | Plaguebat Fur Gloves (18744) | 9.7 |  |  |  | 9.7 | 10.3 | 9.8 | 8.6 | 8.5 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 9.2 |  |  |  | 9.2 | 9.9 | 9.2 | 8.3 | 8.3 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 9.2 |  |  |  | 9.2 | 9.9 | 9.1 | 8.3 | 8.3 | top, guide |  |
| 18 | Timbermaw Brawlers (19049) | 8.8 |  |  |  | 8.8 | 9.7 | 8.7 | 8.0 | 8.3 | top |  |
| 19 | Panic Hands (260211) | 8.4 |  |  |  | 8.4 | 9.2 | 8.2 | 7.7 | 7.8 | top |  |
| 20 | Shadowcraft Gloves (16712) | 8.0 |  |  | 0.5 | 8.5 | 9.2 | 8.5 | 7.8 | 8.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Feralheart Fists (226793) | 7.9 |  |  | 0.3 | 8.2 | 9.1 | 8.4 | 7.7 | 7.8 | top |  |
| 22 | Grovekeeper Handguards (280965) | 8.2 |  |  |  | 8.2 | 8.9 | 8.2 | 8.2 | 7.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Grovekeeper Grips (281003) | 7.5 |  |  | 0.8 | 8.3 | 8.8 | 8.2 | 8.2 | 7.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 33 | Cadaverous Gloves (14640) | 7.1 |  |  | 0.7 | 7.7 | 8.2 | 7.2 | 7.4 | 7.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 34 | Stormshroud Gloves (21278) | 6.1 |  |  | 0.1 | 6.2 | 8.2 | 5.3 | 6.3 | 6.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Handguards (273893) | 7.3 |  |  |  | 7.3 | 7.9 | 7.2 | 7.2 | 6.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Grovekeeper Grips (273885) | 6.7 |  |  | 0.8 | 7.4 | 7.8 | 7.2 | 7.3 | 6.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 45 | Dreadmist Wraps (16705) | 5.0 |  |  | 0.3 | 5.3 | 7.5 | 4.0 | 5.5 | 5.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Hands (226777) | 5.7 |  |  | 0.3 | 6.0 | 6.3 | 6.0 | 5.8 | 5.3 | set partner |  |
| 68 | Feralheart Gauntlets (226784) | 5.5 |  |  | 0.3 | 5.8 | 6.2 | 5.8 | 5.7 | 5.2 | set partner |  |
| 92 | Wildheart Gloves (16717) | 4.0 |  |  | 0.5 | 4.4 | 4.5 | 4.7 | 4.3 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Gloves (16684) | 3.0 |  |  | 0.3 | 3.3 | 3.6 | 3.4 | 3.4 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Gloves (16692) | 3.0 |  |  | 0.3 | 3.4 | 3.6 | 3.4 | 3.4 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 15.3 |  |  |  | 15.3 | 16.4 | 15.8 | 13.1 | 13.1 | top, current |  |
| 2 | Lover's Guile (278965) | 11.9 |  |  |  | 11.9 | 15.3 | 10.7 | 11.2 | 12.2 | top |  |
| 3 | Feralheart Waistguard (226797) | 11.1 |  |  | 0.3 | 11.4 | 12.1 | 11.1 | 10.2 | 9.8 | top, guide |  |
| 4 | Moonsplitter Cord (278308) | 9.1 |  |  |  | 9.1 | 12.1 | 9.3 | 8.7 | 9.8 | top |  |
| 5 | Wildkeeper's Cord (278204) | 7.8 |  |  |  | 7.8 | 11.0 | 6.2 | 8.2 | 8.3 | top |  |
| 6 | Shifter's Belt (272396) | 9.8 |  |  |  | 9.8 | 10.9 | 10.0 | 8.7 | 9.3 | top, guide |  |
| 7 | Winterhide Cinch (278616) | 8.4 |  |  |  | 8.4 | 10.7 | 8.7 | 8.6 | 8.7 | top |  |
| 8 | Feralheart Girdle (226789) | 8.2 |  |  | 0.3 | 8.6 | 10.7 | 8.0 | 8.3 | 8.7 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 10.1 |  |  |  | 10.1 | 10.4 | 10.1 | 8.7 | 8.1 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 8.9 |  |  |  | 8.9 | 9.8 | 8.7 | 8.2 | 8.1 | top, guide |  |
| 11 | Nagmara's Whipping Belt (11866) | 9.3 |  |  |  | 9.3 | 9.6 | 9.0 | 8.2 | 7.5 | top |  |
| 12 | Might of the Timbermaw (19044) | 8.2 |  |  |  | 8.2 | 9.2 | 8.2 | 7.5 | 7.8 | top |  |
| 13 | Vosh'gajin's Strand (13962) | 8.6 |  |  |  | 8.6 | 9.0 | 9.1 | 7.2 | 7.4 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 8.6 |  |  |  | 8.6 | 9.0 | 8.2 | 7.8 | 7.3 | top |  |
| 15 | Frostbite Girdle (14502) | 8.2 |  |  |  | 8.2 | 9.0 | 8.2 | 7.5 | 7.5 | top |  |
| 16 | Serpentine Sash (13118) | 8.2 |  |  |  | 8.2 | 8.9 | 8.0 | 7.3 | 7.5 | top |  |
| 17 | Belt of the Trickster (22325) | 8.0 |  |  |  | 8.0 | 8.8 | 8.4 | 7.0 | 7.5 | top |  |
| 18 | Shadowcraft Belt (16713) | 7.5 |  |  | 0.5 | 8.0 | 8.8 | 8.1 | 7.3 | 7.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Frostwolf Leather Belt (19089) | 8.0 |  |  |  | 8.0 | 8.8 | 7.7 | 7.3 | 7.3 | top |  |
| 20 | Cadaverous Belt (14636) | 7.3 |  |  | 0.7 | 8.0 | 8.6 | 7.6 | 7.3 | 7.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 21 | Hivethrasher's Girdle (275614) | 7.8 |  |  |  | 7.8 | 8.3 | 7.2 | 7.2 | 6.8 | top, guide |  |
| 22 | Cloudrunner Girdle (13252) | 7.5 |  |  |  | 7.5 | 8.3 | 7.8 | 6.8 | 7.2 | top, guide |  |
| 23 | Defiler's Leather Girdle (20190) | 7.1 |  |  | 0.4 | 7.5 | 8.2 | 7.3 | 7.3 | 7.1 | top |  |
| 42 | Defiler's Lizardhide Girdle (20171) | 5.8 |  |  | 0.4 | 6.2 | 6.8 | 6.7 | 6.3 | 5.9 | set partner |  |
| 45 | Feralheart Sash (226772) | 6.0 |  |  | 0.3 | 6.2 | 6.8 | 6.4 | 6.2 | 5.8 | set partner |  |
| 53 | Feralheart Cord (226780) | 5.6 |  |  | 0.3 | 5.9 | 6.2 | 5.8 | 5.8 | 5.2 | set partner |  |
| 62 | Wildheart Belt (16716) | 4.7 |  |  | 0.5 | 5.2 | 5.5 | 5.3 | 5.2 | 4.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Belt (16702) | 3.1 |  |  | 0.3 | 3.4 | 3.8 | 3.5 | 3.5 | 3.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 2.4 |  |  | 0.3 | 2.7 | 3.1 | 3.1 | 2.9 | 2.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 2.1 |  |  | 0.3 | 2.4 | 2.8 | 2.8 | 2.5 | 2.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (37 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 18.1 |  |  | 2.0 | 20.1 | 21.4 | 19.8 | 18.3 | 18.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 18.2 |  |  |  | 18.2 | 20.9 | 18.2 | 16.6 | 16.5 | top, guide |  |
| 3 | Nightsaber Leggings (279488) | 16.4 |  |  |  | 16.4 | 19.6 | 15.2 | 15.2 | 15.8 | top |  |
| 4 | Dusksong Dungarees (278294) | 15.9 |  |  |  | 15.9 | 19.2 | 16.9 | 14.9 | 15.8 | top |  |
| 5 | Leggings of Forgotten Duty (278248) | 17.4 |  |  |  | 17.4 | 18.8 | 16.9 | 15.7 | 14.8 | top |  |
| 6 | Grovekeeper Leggings (273896) | 15.5 |  |  | 2.0 | 17.6 | 18.6 | 17.2 | 16.0 | 15.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Leggings of the White Summit (278319) | 14.8 |  |  |  | 14.8 | 18.2 | 12.4 | 14.7 | 14.7 | top |  |
| 8 | Feralheart Legguards (226799) | 16.4 |  |  | 0.3 | 16.7 | 17.6 | 15.9 | 15.1 | 14.2 | top, guide |  |
| 9 | Outrider's Leather Pants (22740) | 15.7 |  |  |  | 15.7 | 17.2 | 15.7 | 14.2 | 14.4 | top |  |
| 10 | Grovekeeper Kilt (280995) | 14.2 |  |  | 0.2 | 14.3 | 15.9 | 14.4 | 13.6 | 13.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Plaguehound Leggings (18736) | 12.3 |  |  |  | 12.3 | 15.3 | 11.9 | 11.3 | 12.4 | top |  |
| 12 | Warstrife Leggings (11821) | 14.0 |  |  |  | 14.0 | 14.9 | 14.0 | 12.0 | 12.2 | top, guide |  |
| 13 | Outrider's Lizardhide Pants (22741) | 13.3 |  |  |  | 13.3 | 14.8 | 13.2 | 12.8 | 12.5 | top, guide |  |
| 14 | Grovekeeper Kilt (273888) | 12.4 |  |  | 0.2 | 12.6 | 14.0 | 12.6 | 11.9 | 11.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 13.1 |  |  |  | 13.1 | 13.8 | 13.1 | 11.4 | 11.0 | top |  |
| 16 | Blademaster Leggings (12963) | 10.7 |  |  |  | 10.7 | 13.5 | 10.8 | 9.4 | 11.3 | top |  |
| 17 | Dreadspun Legwraps (278934) | 9.3 |  |  |  | 9.3 | 12.8 | 7.7 | 9.7 | 10.0 | top |  |
| 18 | Warbear Woolies (15065) | 11.6 |  |  |  | 11.6 | 12.8 | 11.4 | 10.6 | 11.0 | top, guide |  |
| 19 | Shadowcraft Pants (16709) | 11.2 |  |  | 0.5 | 11.7 | 12.7 | 12.0 | 10.4 | 10.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cured Staghide Leggings (276339) | 12.1 |  |  |  | 12.1 | 12.6 | 12.2 | 10.4 | 10.0 | top |  |
| 21 | Unbridled Leggings (18298) | 12.2 |  |  |  | 12.2 | 12.5 | 11.6 | 10.9 | 9.9 | top |  |
| 22 | Feralheart Trousers (226791) | 11.0 |  |  | 0.3 | 11.3 | 12.3 | 11.2 | 10.7 | 10.5 | top |  |
| 23 | Cadaverous Leggings (14638) | 10.7 |  |  | 0.7 | 11.2 | 12.1 | 10.7 | 10.5 | 10.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 24 | Grovekeeper Trousers (281001) | 10.6 |  |  | 0.8 | 11.3 | 12.1 | 11.2 | 11.2 | 10.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 11.4 |  |  |  | 11.4 | 11.8 | 10.8 | 10.4 | 9.6 | top |  |
| 29 | Defias Enforcer's Legguards (276746) | 9.2 |  |  |  | 9.2 | 11.7 | 8.8 | 8.6 | 9.5 | unvalued: set not in the sim |  |
| 36 | Grovekeeper Legguards (280971) | 10.6 |  |  |  | 10.6 | 11.3 | 10.4 | 10.4 | 9.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Trousers (273884) | 9.2 |  |  | 0.8 | 9.9 | 10.6 | 9.8 | 9.8 | 8.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 46 | Grovekeeper Legguards (273892) | 9.2 |  |  |  | 9.2 | 9.8 | 9.0 | 9.0 | 8.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Wildheart Kilt (16719) | 8.6 |  |  | 0.5 | 9.0 | 9.6 | 8.8 | 8.8 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Pants (226787) | 8.2 |  |  | 0.3 | 8.6 | 9.0 | 8.4 | 8.3 | 7.6 | set partner |  |
| 67 | Stormshroud Pants (15057) | 7.8 |  |  | 0.1 | 7.9 | 8.5 | 8.7 | 7.1 | 7.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Feralheart Kilt (226779) | 8.0 |  |  | 0.3 | 8.2 | 8.7 | 8.2 | 8.1 | 7.3 | set partner |  |
| 80 | Magister's Leggings (16687) | 5.5 |  |  | 0.3 | 5.8 | 7.9 | 5.0 | 6.1 | 6.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 5.0 |  |  | 0.3 | 5.3 | 5.7 | 5.2 | 5.2 | 4.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | The Postmaster's Trousers (13389) | 4.5 |  |  | 0.3 | 4.8 | 5.2 | 4.9 | 4.8 | 4.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 4.5 |  |  | 0.3 | 4.8 | 5.2 | 4.8 | 4.8 | 4.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 13.8 |  |  | 2.0 | 15.9 | 17.9 | 14.4 | 15.0 | 14.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 14.9 |  |  |  | 14.9 | 17.7 | 12.8 | 14.0 | 13.7 | top |  |
| 3 | Grovekeeper Treads (273899) | 12.1 |  |  | 2.0 | 14.2 | 15.9 | 12.8 | 13.4 | 12.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 10.3 |  |  |  | 10.3 | 14.3 | 8.2 | 10.7 | 10.9 | top |  |
| 5 | Drudge Boots (21532) | 12.4 |  |  |  | 12.4 | 13.6 | 12.2 | 11.6 | 11.7 | top |  |
| 6 | Stillwater Striders (278930) | 12.0 |  |  |  | 12.0 | 13.2 | 12.3 | 10.8 | 11.2 | top |  |
| 7 | Grovekeeper Sandals (280996) | 11.6 |  |  | 0.2 | 11.8 | 13.2 | 12.1 | 10.9 | 11.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 11.8 |  |  |  | 11.8 | 12.9 | 11.8 | 10.7 | 10.8 | top |  |
| 9 | Boots of Hidden Tracks (278503) | 11.7 |  |  |  | 11.7 | 12.8 | 12.2 | 10.3 | 10.8 | top |  |
| 10 | Feralheart Treads (226803) | 11.7 |  |  | 0.3 | 11.9 | 12.8 | 11.2 | 11.0 | 10.5 | top, guide |  |
| 11 | Grovewalker Treads (278211) | 9.8 |  |  |  | 9.8 | 12.4 | 9.3 | 9.1 | 10.1 | top |  |
| 12 | Grovekeeper Stompers (281002) | 9.1 |  |  | 0.8 | 9.8 | 12.2 | 8.7 | 9.9 | 9.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Sandals (273891) | 10.2 |  |  | 0.2 | 10.3 | 11.4 | 10.6 | 9.6 | 9.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Boots of Ferocity (22472) | 10.7 |  |  |  | 10.7 | 11.3 | 10.6 | 9.5 | 9.2 | top, guide |  |
| 15 | Ash Covered Boots (18716) | 10.4 |  |  |  | 10.4 | 11.3 | 10.9 | 8.8 | 9.4 | top, guide |  |
| 16 | Defiler's Leather Boots (20186) | 9.7 |  |  | 0.4 | 10.1 | 10.9 | 9.8 | 9.3 | 9.2 | top |  |
| 17 | Grovekeeper Stompers (273887) | 8.0 |  |  | 0.8 | 8.8 | 10.8 | 7.7 | 8.9 | 8.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Boots (16711) | 8.9 |  |  | 0.5 | 9.4 | 10.8 | 9.4 | 8.5 | 9.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Dawn Treaders (19052) | 9.6 |  |  |  | 9.6 | 10.4 | 9.3 | 8.8 | 8.8 | top |  |
| 20 | Defiler's Lizardhide Boots (20167) | 9.1 |  |  | 0.4 | 9.4 | 10.3 | 9.3 | 8.9 | 8.7 | top |  |
| 21 | Dunestalker's Boots (20715) | 9.3 |  |  |  | 9.3 | 10.2 | 9.4 | 8.3 | 8.7 | top |  |
| 22 | Potent Treads (279906) | 9.8 |  |  |  | 9.8 | 10.2 | 9.7 | 8.9 | 8.2 | top |  |
| 23 | Feralheart Walkers (226794) | 8.9 |  |  | 0.3 | 9.2 | 10.2 | 9.3 | 8.7 | 8.7 | top |  |
| 24 | Mongoose Boots (18506) | 9.1 |  |  |  | 9.1 | 9.9 | 9.4 | 8.0 | 8.3 | top |  |
| 25 | Cadaverous Walkers (14641) | 8.7 |  |  | 0.7 | 9.3 | 9.8 | 8.5 | 8.9 | 8.3 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Grovekeeper Boots (280967) | 7.8 |  |  |  | 7.8 | 8.4 | 7.9 | 7.8 | 7.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Defias Enforcer's Prowlers (287021) | 7.3 |  |  |  | 7.3 | 7.8 | 6.7 | 7.0 | 6.5 | unvalued: set not in the sim |  |
| 58 | Grovekeeper Boots (273895) | 6.8 |  |  |  | 6.8 | 7.4 | 7.0 | 6.8 | 6.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 64 | Feralheart Galoshes (226774) | 6.3 |  |  | 0.3 | 6.7 | 7.0 | 6.7 | 6.5 | 6.0 | set partner |  |
| 65 | Feralheart Sandals (226781) | 6.4 |  |  | 0.3 | 6.7 | 7.0 | 6.7 | 6.5 | 6.0 | set partner |  |
| 73 | Wildheart Boots (16715) | 5.8 |  |  | 0.5 | 6.3 | 6.6 | 6.2 | 6.1 | 5.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Sandals (16704) | 4.7 |  |  | 0.3 | 5.0 | 5.3 | 4.6 | 4.8 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | The Postmaster's Treads (13391) | 4.2 |  |  | 0.3 | 4.5 | 5.0 | 4.5 | 4.5 | 4.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 116 | Devout Sandals (16691) | 3.5 |  |  | 0.3 | 3.8 | 4.0 | 3.7 | 3.7 | 3.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 3.1 |  |  | 0.3 | 3.4 | 3.7 | 3.5 | 3.4 | 3.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 3.2 |  |  |  | 3.2 | 3.4 | 2.9 | 3.1 | 2.8 | unvalued: set not in the sim |  |

## finger (36 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 5.4 |  |  |  | 5.4 | 8.8 | 3.8 | 5.3 | 6.4 | top, current |  |
| 2 | Band of Fallen Ambition (280212) | 4.8 |  |  |  | 4.8 | 8.4 | 3.4 | 4.8 | 6.3 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 6.5 |  |  |  | 6.5 | 8.3 | 6.5 | 5.9 | 5.8 | top, guide |  |
| 4 | Watcher's Signet of Vigilance (275980) | 6.0 |  |  |  | 6.0 | 7.8 | 6.1 | 5.5 | 5.3 | top |  |
| 5 | The Uncertain Circle (278945) | 5.1 |  |  |  | 5.1 | 7.4 | 5.7 | 4.6 | 5.7 | top |  |
| 6 | Nordrassil's Ward (279518) | 6.8 |  |  |  | 6.8 | 7.3 | 6.3 | 6.0 | 5.5 | top, current |  |
| 7 | Tracker's Signet of Vigilance (275975) | 5.3 |  |  |  | 5.3 | 7.2 | 5.5 | 5.0 | 4.9 | top |  |
| 8 | Ring of Root and Star (278506) | 5.0 |  |  |  | 5.0 | 7.1 | 5.0 | 4.8 | 5.0 | top |  |
| 9 | Warden's Signet of Ferocity (275981) | 4.5 |  |  |  | 4.5 | 6.8 | 2.8 | 4.7 | 5.1 | top |  |
| 10 | Cutthroat's Signet (272408) | 4.2 |  |  |  | 4.2 | 6.6 | 3.4 | 4.0 | 4.9 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 4.0 |  |  |  | 4.0 | 6.3 | 2.4 | 4.2 | 4.7 | top |  |
| 12 | Initiate's Signet of Vigilance (275971) | 4.4 |  |  |  | 4.4 | 6.2 | 4.7 | 4.1 | 4.2 | top |  |
| 13 | Don Julio's Band (19325) | 3.8 |  |  |  | 3.8 | 6.0 | 2.4 | 4.0 | 4.5 | top, guide |  |
| 14 | Band of the Better Half (284716) | 3.6 |  |  |  | 3.6 | 6.0 | 3.6 | 3.9 | 4.5 | top |  |
| 15 | Ring of Last Light (278311) | 3.9 |  |  |  | 3.9 | 5.9 | 2.8 | 4.1 | 4.5 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 3.5 |  |  |  | 3.5 | 5.8 | 2.0 | 3.8 | 4.2 | top |  |
| 17 | Ring of Awareness (272409) | 5.2 |  |  |  | 5.2 | 5.5 | 5.0 | 4.4 | 4.0 | top, guide |  |
| 18 | Initiate's Signet of Ferocity (275968) | 3.2 |  |  |  | 3.2 | 5.5 | 1.8 | 3.5 | 4.0 | top |  |
| 19 | Basaltus' Seal (278269) | 5.0 |  |  |  | 5.0 | 5.3 | 4.5 | 4.4 | 4.0 | top |  |
| 20 | Band of the Bound Wyrm (278395) | 2.7 |  |  |  | 2.7 | 5.2 | 1.1 | 3.0 | 3.5 | top |  |
| 23 | Band of the Steadfast Hero (22331) | 4.8 |  |  |  | 4.8 | 5.0 | 4.5 | 4.1 | 3.7 | top, guide |  |
| 24 | Myrmidon's Signet (2246) | 4.2 |  |  |  | 4.2 | 4.9 | 3.7 | 3.9 | 4.0 | top |  |
| 27 | Drakeclaw Band of Eluding (10795, suffix 1769) | 3.5 |  |  |  | 3.5 | 4.1 | 4.5 | 2.3 | 3.3 | top |  |
| 27 | Drakeclaw Band of the Monkey (10795, suffix 610) | 4.1 |  |  |  | 4.1 | 4.5 | 4.2 | 3.4 | 3.5 | top |  |
| 28 | Ezra's Seal of Authenticity (276396) | 4.0 |  |  |  | 4.0 | 4.5 | 3.9 | 3.4 | 3.5 | top |  |
| 29 | Ring of Binding (18813) | 3.5 |  |  |  | 3.5 | 4.3 | 4.0 | 3.0 | 3.2 | top |  |
| 30 | Purified Loop (278927) | 4.0 |  |  |  | 4.0 | 4.2 | 3.9 | 3.5 | 3.0 | top |  |
| 33 | Ring of Demonic Potency (18315) | 4.0 |  |  |  | 4.0 | 4.1 | 3.9 | 3.4 | 2.9 | top, guide |  |
| 34 | Naglering (11669) | 3.9 | 0.1 |  |  | 3.9 | 4.1 | 3.7 | 3.4 | 3.0 | top, guide |  |
| 35 | Band of Flesh (13373) | 3.5 |  |  |  | 3.5 | 4.0 | 3.0 | 3.4 | 3.2 | guide |  |
| 36 | Innervating Band (18701) | 3.3 |  |  |  | 3.3 | 4.0 | 3.5 | 2.8 | 3.2 | top |  |
| 38 | Ouroboros Ring (260216) | 3.3 |  |  |  | 3.3 | 3.8 | 2.8 | 3.2 | 3.0 | guide |  |
| 57 | Thrall's Resolve (12544) | 2.8 |  |  |  | 2.8 | 3.2 | 2.5 | 2.7 | 2.6 | guide |  |
| 60 | Ring of Protection (15855) | 2.7 |  |  |  | 2.7 | 3.0 | 2.4 | 2.6 | 2.4 | guide |  |
| 131 | The Postmaster's Seal (13392) | 0.8 |  |  | 0.3 | 1.1 | 1.3 | 1.0 | 1.1 | 1.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 14.3 |  |  | 14.3 | 14.3 | 14.3 | 14.3 | 14.3 | top, current |  |
| 2 | Cannonball Runner (13382) | 0.6 | 10.8 |  |  | 11.3 | 12.2 | 10.8 | 11.4 | 11.7 | top, guide |  |
| 3 | Infernal Lasso (219345) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | top |  |
| 4 | Everlook Pathcarver (274759) | 0.2 | 8.8 |  |  | 9.1 | 9.2 | 9.1 | 9.2 | 9.2 | top |  |
| 5 | Everlook Delivery Bot (274760) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | 8.7 | 8.7 | top |  |
| 6 | Adaptive Combat Assistant (272437) | 0.8 | 4.2 |  |  | 5.0 | 6.8 | 5.5 | 5.2 | 5.8 | top, guide |  |
| 7 | Smokey's Lighter (13171) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | top |  |
| 8 | Blackhand's Breadth (13965) | 0.7 | 4.8 |  |  | 5.5 | 5.7 | 5.7 | 5.6 | 5.6 | top |  |
| 9 | Seed of Eternity (278208) | 5.1 |  |  |  | 5.1 | 5.2 | 5.0 | 4.2 | 3.5 | top |  |
| 10 | Defender's Grip Stabilizer (272440) | 4.7 |  |  |  | 4.7 | 4.5 | 5.0 | 3.5 | 3.0 | top, guide |  |
| 11 | Darkmoon Card: Heroism (19287) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, current |  |
| 12 | Prism of Duality (278304) | 1.4 |  |  |  | 1.4 | 3.6 | 0.1 | 1.8 | 2.4 | top |  |
| 13 | Golden Banana (270226) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | top |  |
| 14 | The Hanging Thread (278939) | 3.0 |  |  |  | 3.0 | 3.5 | 2.8 | 3.0 | 3.1 | top |  |
| 15 | Eye of the Beast (13968) | 0.7 | 2.7 |  |  | 3.4 | 3.5 | 3.5 | 3.4 | 3.5 | top |  |
| 16 | Left Tusk of Umbrinoth (278990) | 1.2 |  |  |  | 1.2 | 3.3 | 0.1 | 1.6 | 2.1 | top |  |
| 17 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | top, guide |  |
| 18 | Frostwolf Insignia Rank 6 (17909) | 2.1 |  |  |  | 2.1 | 2.8 | 3.2 | 0.8 | 2.6 | top, guide: unmodelled use |  |
| 19 | Onyxia Blood Talisman (18406) | 2.9 |  |  |  | 2.9 | 2.8 | 3.1 | 2.2 | 2.0 | top |  |
| 20 | Smolderweb's Eye (13213) | 1.2 |  |  |  | 1.2 | 3.1 | 0.2 | 1.6 | 2.0 | top |  |
| 21 | The Lion Horn of Stormwind (14557) | 2.9 |  |  |  | 2.9 | 2.8 | 3.1 | 2.2 | 1.9 | top, guide |  |
| 22 | Flamebreak Talisman (280071) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.9 | 2.8 | 2.9 | top |  |
| 25 | Heart of Wyrmthalak (22321) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.6 | top, guide |  |
| 26 | Second Wind (11819) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top |  |
| 29 | Linken's Boomerang (11905) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | top |  |
| 31 | Defiler's Talisman (20072) | 1.8 |  |  |  | 1.8 | 2.0 | 1.4 | 1.7 | 1.5 | guide: unmodelled use |  |
| 33 | Hand of Justice (11815) | 0.3 | 1.4 |  |  | 1.7 | 1.8 | 1.6 | 1.7 | 1.8 | guide |  |
| 34 | Force of Will (11810) | 1.4 | 0.1 |  |  | 1.6 | 1.6 | 1.7 | 1.2 | 1.1 | guide |  |
| 35 | Defiler's Talisman (21115) | 1.5 |  |  |  | 1.5 | 1.6 | 1.1 | 1.4 | 1.2 | unvalued: unmodelled use |  |
| 39 | Mark of Tyranny (13966) | 1.1 |  |  |  | 1.1 | 1.4 | 1.6 | 0.5 | 1.3 | guide |  |
| 40 | Frostwolf Insignia Rank 3 (17906) | 1.1 |  |  |  | 1.1 | 1.4 | 1.6 | 0.5 | 1.3 | unvalued: unmodelled use |  |
| 41 | Frostwolf Insignia Rank 4 (17907) | 1.1 |  |  |  | 1.1 | 1.4 | 1.6 | 0.5 | 1.3 | unvalued: unmodelled use |  |
| 42 | Frostwolf Insignia Rank 5 (17908) | 1.1 |  |  |  | 1.1 | 1.4 | 1.6 | 0.5 | 1.3 | unvalued: unmodelled use |  |
| 43 | Arena Grand Master (19024) | 1.1 |  |  |  | 1.1 | 1.4 | 1.6 | 0.5 | 1.3 | unvalued: unmodelled use |  |
| 46 | Bolt's Charged Eyeball (280032) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | guide |  |
| 49 | Ultra-Flash Shadow Reflector (18639) | 0.8 |  |  |  | 0.8 | 1.1 | 1.1 | 0.8 | 1.1 | unvalued: unmodelled use |  |
| 56 | Vigilance Charm (18370) | 0.7 |  |  |  | 0.7 | 0.8 | 0.6 | 0.7 | 0.8 | guide |  |
| 57 | Smoking Heart of the Mountain (11811) | 0.4 |  |  |  | 0.4 | 0.5 | 0.5 | 0.5 | 0.6 | guide |  |
| 67 | Mark of the Chosen (17774) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | guide |  |
| 69 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.2 | 0.2 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | -0.0 | 0.1 | 0.0 | 0.1 | unvalued: unmodelled use |  |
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
| 1 | Manual Crowd Pummeler (9449) | 1.7 | 17.1 |  |  | 18.8 | 19.2 | 18.8 | 18.6 | 19.0 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 11.6 |  |  |  | 11.6 | 12.7 | 11.1 | 10.1 | 9.9 | top, top two-hand, guide | yes |
| 3 | Tuskblade Halberd (280059) | 6.0 |  |  |  | 6.0 | 10.0 | 6.7 | 6.0 | 7.2 | top, top two-hand, guide |  |
| 4 | Drazhuul, Harvester of Empires (278678) | 5.9 |  |  |  | 5.9 | 9.6 | 3.5 | 6.3 | 7.2 | top, top two-hand |  |
| 5 | Ancient Verdict (278991) | 8.6 |  |  |  | 8.6 | 9.4 | 7.5 | 7.8 | 7.3 | top, top two-hand |  |
| 6 | Beastslayer's Trident (279910) | 5.2 |  |  |  | 5.2 | 9.1 | 4.5 | 4.9 | 6.7 | top, top two-hand |  |
| 7 | Unyielding Maul (18531) | 8.3 |  |  |  | 8.3 | 8.8 | 8.2 | 7.2 | 6.5 | top, top two-hand, guide |  |
| 8 | Sorlandris, Branch of a Thousand Shapes (278477) | 7.0 |  |  |  | 7.0 | 8.7 | 7.4 | 6.3 | 7.2 | top, top two-hand |  |
| 9 | Worldspine Maul (278427) | 7.0 |  |  |  | 7.0 | 8.0 | 5.7 | 6.8 | 6.5 | top, top two-hand, current |  |
| 10 | Ice Barbed Spear (19106) | 6.6 |  |  |  | 6.6 | 7.8 | 6.5 | 5.8 | 6.5 | top, top two-hand |  |
| 11 | Legionite Glaive (250619) | 4.8 |  |  |  | 4.8 | 7.7 | 4.1 | 4.7 | 6.0 | top |  |
| 12 | Impervious Giant (11921) | 5.2 |  |  |  | 5.2 | 7.5 | 3.6 | 5.4 | 5.7 | top, guide |  |
| 13 | Strataspike (278614) | 5.7 |  |  |  | 5.7 | 7.2 | 6.8 | 5.2 | 6.0 | top, top two-hand |  |
| 14 | Thorium Poleaxe (250615) | 5.6 |  |  |  | 5.6 | 6.8 | 6.0 | 4.8 | 5.8 | top, top two-hand |  |
| 15 | Abysswalker Greathammer (280206) | 5.5 | 0.3 |  |  | 5.9 | 6.8 | 4.8 | 5.8 | 5.7 | top, top two-hand |  |
| 16 | Headspike (10799) | 6.2 |  |  |  | 6.2 | 6.7 | 5.6 | 5.5 | 5.1 | top, top two-hand |  |
| 17 | Lord Valthalak's Staff of Command (22335) | 4.0 |  |  |  | 4.0 | 6.5 | 2.8 | 4.5 | 4.7 | top |  |
| 18 | Bear Poking Stick (274419) | 5.2 |  |  |  | 5.2 | 6.4 | 5.6 | 4.5 | 5.4 | top |  |
| 19 | Nature's Cull (281588) | 5.6 |  |  |  | 5.6 | 6.3 | 4.6 | 5.4 | 5.1 | top |  |
| 20 | Fierce Mauler of the Champion (15266, suffix 990575) | 5.9 |  |  |  | 5.9 | 6.3 | 5.2 | 5.2 | 4.8 | top |  |
| 21 | Brutehammer of the Champion (15267, suffix 990575) | 5.9 |  |  |  | 5.9 | 6.3 | 5.2 | 5.2 | 4.8 | top |  |
| 22 | Greenhammer (279261) | 4.0 |  |  |  | 4.0 | 6.3 | 2.8 | 4.0 | 4.6 | top one-hand, guide |  |
| 23 | Soulrip Staff (278229) | 5.2 |  |  |  | 5.2 | 6.3 | 5.0 | 5.5 | 5.1 | top |  |
| 25 | The Unstoppable Force (19323) | 5.0 |  |  |  | 5.0 | 6.0 | 4.5 | 5.1 | 5.1 | top, guide: unmodelled chance on hit |  |
| 26 | Ironbark Staff (20220) | 4.8 |  |  |  | 4.8 | 5.8 | 5.0 | 5.1 | 4.8 | top |  |
| 27 | Stormwraith's Talon (278220) | 3.6 |  |  |  | 3.6 | 5.8 | 4.0 | 3.6 | 4.2 | top one-hand |  |
| 31 | Painbringer of the Champion (15265, suffix 990546) | 5.2 |  |  |  | 5.2 | 5.5 | 4.5 | 4.6 | 4.2 | top |  |
| 31 | Painbringer of the Monkey (15265, suffix 632) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.1 | 4.5 | top |  |
| 32 | Magus Long Staff of the Monkey (15276, suffix 632) | 4.8 |  |  |  | 4.8 | 5.6 | 4.7 | 4.1 | 4.5 | top |  |
| 33 | Parallax (278671) | 4.2 |  |  |  | 4.2 | 5.0 | 4.5 | 4.9 | 5.5 | top |  |
| 34 | Secare'alas, Edge of Shattering Skies (278461) | 2.7 | 0.2 |  |  | 3.0 | 5.5 | 1.4 | 3.3 | 3.9 | top one-hand |  |
| 42 | Huntsman's Harpoon (22314) | 3.9 |  |  |  | 3.9 | 4.9 | 4.8 | 3.0 | 4.2 | top |  |
| 44 | Dream's Divide (279513) | 2.7 |  |  |  | 2.7 | 4.8 | 1.5 | 3.0 | 3.4 | top one-hand |  |
| 47 | Mastersmith's Hammer (18048) | 2.6 |  |  |  | 2.6 | 4.7 | 1.3 | 2.9 | 3.2 | top one-hand |  |
| 55 | Flame Wrath (11809) | 3.2 | 0.7 |  |  | 3.9 | 4.3 | 3.2 | 3.8 | 3.6 | guide |  |
| 56 | Bandalar's Grasp (278209) | 2.2 |  |  |  | 2.2 | 4.3 | 0.8 | 2.5 | 2.9 | top one-hand |  |
| 57 | Shadowblade (2163) | 1.8 | 0.4 |  |  | 2.2 | 4.2 | 1.4 | 2.4 | 3.0 | top one-hand |  |
| 70 | Might of Hakkar (10838) | 2.2 |  |  |  | 2.2 | 3.4 | 1.3 | 2.3 | 2.4 | top one-hand |  |
| 72 | Spire of the Stoneshaper (12532) | 2.8 |  |  |  | 2.8 | 3.3 | 2.5 | 2.9 | 2.5 | unvalued: unmodelled use |  |
| 74 | Scarlet Kris (5267) | 2.8 |  |  |  | 2.8 | 3.3 | 2.8 | 2.4 | 2.6 | top one-hand |  |
| 75 | Edge of Obsession (278670) | 2.7 |  |  |  | 2.7 | 3.3 | 3.0 | 2.2 | 2.7 | top one-hand |  |
| 82 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 2.8 |  |  |  | 2.8 | 3.0 | 2.5 | 2.5 | 2.2 | top one-hand |  |
| 83 | Scout's Blade (19542) | 2.5 |  |  |  | 2.5 | 3.0 | 2.7 | 2.0 | 2.5 | top one-hand |  |
| 84 | Bagh Nakh (250618) | 2.5 |  |  |  | 2.5 | 3.0 | 2.7 | 2.0 | 2.5 | top one-hand |  |
| 85 | Timeworn Mace (18376) | 2.5 |  |  |  | 2.5 | 2.9 | 2.1 | 2.5 | 2.4 | top one-hand |  |
| 87 | Bloodfist (11744) | 1.2 | 1.4 |  |  | 2.6 | 2.9 | 2.4 | 2.6 | 2.5 | top one-hand |  |
| 88 | Tunnelweb Pincer (280085) | 2.4 |  |  |  | 2.4 | 2.8 | 2.4 | 2.1 | 2.3 | top one-hand |  |
| 92 | Dire Nail of the Monkey (10828, suffix 603) | 2.3 |  |  |  | 2.3 | 2.7 | 2.4 | 2.0 | 2.2 | top one-hand |  |
| 97 | Lefty's Brass Knuckle (22317) | 2.1 |  |  |  | 2.1 | 2.6 | 2.4 | 1.7 | 2.3 | top one-hand |  |
| 132 | Fist of Stone (17733) | 1.6 |  |  |  | 1.6 | 1.8 | 1.2 | 1.6 | 1.4 | unvalued: unmodelled chance on hit |  |
| 145 | Enchanted Azsharite Felbane Staff (10698) | 1.1 |  |  |  | 1.1 | 1.5 | 1.0 | 1.2 | 1.4 | unvalued: unmodelled use |  |
| 159 | Hammer of the Titans (12796) | 1.0 |  |  |  | 1.0 | 1.2 | 0.8 | 1.0 | 1.2 | unvalued: unmodelled chance on hit |  |
| 193 | Fist of the Damned (10804) | 0.7 |  |  |  | 0.7 | 0.7 | 0.8 | 0.6 | 0.5 | unvalued: unmodelled chance on hit |  |
| 201 | Enchanted Azsharite Felbane Dagger (10697) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | 0.6 | 0.7 | unvalued: unmodelled use |  |
| 208 | Eskhandar's Right Claw (18203) | 0.0 | 0.5 |  | 0.1 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | set partner |  |
| 216 | Fist of Stone (17943) | 0.3 |  |  |  | 0.3 | 0.4 | 0.3 | 0.3 | 0.3 | unvalued: unmodelled chance on hit |  |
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
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 3.1 |  |  |  | 3.1 | 3.6 | 3.0 | 2.6 | 2.9 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 3.1 |  |  |  | 3.1 | 3.6 | 3.0 | 2.6 | 2.9 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 3.1 |  |  |  | 3.1 | 3.6 | 3.0 | 2.6 | 2.9 | top |  |
| 4 | Skull of Burning Shadows (13524) | 1.6 |  |  |  | 1.6 | 3.5 | 0.7 | 1.9 | 2.6 | top |  |
| 5 | Tome of Knowledge (13385) | 2.6 |  |  |  | 2.6 | 3.3 | 2.8 | 2.5 | 2.8 | top |  |
| 6 | Elegant Scepter of the Monkey (15940, suffix 611) | 2.8 |  |  |  | 2.8 | 3.3 | 2.8 | 2.4 | 2.6 | top |  |
| 7 | Bonecaster's Star of the Monkey (15986, suffix 611) | 2.8 |  |  |  | 2.8 | 3.3 | 2.8 | 2.4 | 2.6 | top |  |
| 8 | Astral Orb of the Monkey (15987, suffix 611) | 2.8 |  |  |  | 2.8 | 3.3 | 2.8 | 2.4 | 2.6 | top |  |
| 9 | Resplendent Orb of the Monkey (15988, suffix 611) | 2.8 |  |  |  | 2.8 | 3.3 | 2.8 | 2.4 | 2.6 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.2 | 2.4 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.2 | 2.4 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.2 | 2.4 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.2 | 2.4 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.2 | 2.4 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 2.5 |  |  |  | 2.5 | 3.0 | 2.5 | 2.2 | 2.4 | top |  |
| 16 | Tome of the Darkspear Prophecy (272087) | 2.5 |  |  |  | 2.5 | 2.8 | 2.0 | 2.5 | 2.1 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 2.2 |  |  |  | 2.2 | 2.6 | 2.2 | 1.9 | 2.1 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 2.2 |  |  |  | 2.2 | 2.6 | 2.2 | 1.9 | 2.1 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 2.2 |  |  |  | 2.2 | 2.6 | 2.2 | 1.9 | 2.1 | top |  |
| 20 | Despair's End (278405) | 2.0 |  |  |  | 2.0 | 2.5 | 1.9 | 2.1 | 1.9 | top |  |
| 22 | Brightly Glowing Stone (18523) | 2.1 |  |  |  | 2.1 | 2.3 | 1.6 | 2.0 | 1.8 | top |  |
| 23 | Tome of the Darkspear Prophecy (272088) | 2.0 |  |  |  | 2.0 | 2.3 | 1.6 | 2.0 | 1.8 | top |  |
| 29 | Drakestone of the Falcon (10796, suffix 441) | 1.1 |  |  |  | 1.1 | 1.6 | 1.8 | 1.0 | 1.4 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 1.5 |  |  |  | 1.5 | 1.6 | 1.1 | 1.4 | 1.2 | unvalued: unmodelled use |  |
| 62 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 69 | Lapidis Tankard of Tidesippe (4696) | -2.0 |  |  |  | -2.0 | -2.5 | -2.4 | -1.5 | -2.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | top, current |  |
| 2 | Enraged Idol (272428) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | top, guide |  |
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

