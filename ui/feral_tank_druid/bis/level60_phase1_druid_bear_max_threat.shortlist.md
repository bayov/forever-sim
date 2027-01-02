# Shortlist: druid_bear_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `685e8dc368f94788204c`, in 3m31s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 421.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 421.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 1.1891, Crit 0.7709, Expertise 0.6035, MeleeHaste 0.3209, Defense 0.2616, Agility 0.1682
- below 8% hit: Hit 2.9517, Crit 1.0992, Dodge 1.0908, MeleeHaste 0.9133, Expertise 0.6014, Defense 0.2936
- above 8% hit: Dodge 1.1815, Crit 0.8726, Expertise 0.5562, MeleeHaste 0.2981, Defense 0.2654, Agility 0.1688
- below 440 Defense: Dodge 1.3688, Expertise 0.8727, Crit 0.7943, Defense 0.3369, MeleeHaste 0.3296, Stamina 0.1383
- above 440 Defense: Crit 0.7801, Dodge 0.5541, Expertise 0.3367, MeleeHaste 0.2767, Defense 0.1366, Stamina 0.1154

## head (44 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hood of Fractured Halls (278972) | 13.5 |  |  |  | 13.5 | 18.7 | 13.6 | 12.5 | 10.4 | top |  |
| 2 | Grovekeeper Headdress (280986) | 15.2 |  |  | 1.9 | 17.0 | 17.7 | 17.0 | 17.9 | 13.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Mask of Festering Madness (278237) | 13.6 |  |  |  | 13.6 | 16.9 | 13.7 | 12.4 | 10.1 | top |  |
| 4 | Mask of the Dreadmother (278936) | 16.1 |  |  |  | 16.1 | 16.5 | 16.2 | 16.1 | 12.0 | top |  |
| 5 | Roostkeeper's Visage (278273) | 15.6 |  |  |  | 15.6 | 16.4 | 15.6 | 16.5 | 12.2 | top, current | yes |
| 6 | Thaloruun, Crown of the Wild King (278488) | 15.3 |  |  |  | 15.3 | 16.3 | 15.4 | 14.7 | 12.0 | top |  |
| 7 | Mask of the Unforgiven (13404) | 9.1 |  |  |  | 9.1 | 15.3 | 9.4 | 9.5 | 7.5 | top, guide |  |
| 8 | Outlaw's Collar (279253) | 15.0 |  |  |  | 15.0 | 14.9 | 15.2 | 13.9 | 11.5 | top, guide |  |
| 9 | Feralheart Faceguard (226801) | 14.4 |  |  | 0.2 | 14.6 | 14.8 | 14.6 | 14.2 | 11.4 | top, guide |  |
| 10 | Starsong Circlet (278457) | 9.5 |  |  |  | 9.5 | 14.5 | 9.7 | 9.3 | 8.0 | top |  |
| 11 | Grovekeeper Antlers (280992) | 13.1 |  |  | 0.3 | 13.4 | 13.8 | 13.3 | 12.6 | 10.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Warbear Helm (252485) | 13.7 |  |  |  | 13.7 | 13.6 | 13.7 | 12.8 | 10.7 | top, guide |  |
| 13 | Feralheart Cap (226792) | 12.3 |  |  | 0.2 | 12.5 | 13.0 | 12.6 | 11.8 | 9.9 | top |  |
| 14 | Grovekeeper Cowl (280998) | 9.8 |  |  | 0.0 | 9.9 | 12.6 | 9.9 | 9.7 | 8.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Tattered Leather Hood (18698) | 10.1 |  |  |  | 10.1 | 12.6 | 10.2 | 9.5 | 7.9 | top, guide |  |
| 16 | Shadowcraft Cap (16707) | 11.7 |  |  | 0.4 | 12.1 | 11.8 | 12.1 | 11.1 | 9.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Eye of Rend (12587) | 9.6 |  |  |  | 9.6 | 11.9 | 9.8 | 9.6 | 8.5 | top |  |
| 18 | Bone Ring Helm (14539) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | 11.6 | 9.2 | top, guide |  |
| 19 | Scarlet Executioner's Guise (284086) | 6.5 |  |  |  | 6.5 | 11.7 | 6.5 | 6.5 | 5.9 | top |  |
| 20 | Helm of Fire (8348) | 8.5 | 3.1 |  |  | 11.6 | 11.4 | 11.6 | 10.9 | 9.3 | top |  |
| 21 | Ghostshroud (11925) | 11.3 |  |  |  | 11.3 | 11.2 | 11.3 | 10.4 | 8.6 | top |  |
| 22 | Shapeshifter's Helm (270117) | 11.1 |  |  |  | 11.1 | 11.1 | 11.2 | 10.8 | 7.7 | top |  |
| 23 | Felhide Cap (18325) | 10.8 |  |  |  | 10.8 | 10.5 | 10.8 | 9.9 | 8.1 | top |  |
| 24 | Supreme Crown of the Champion (15439, suffix 990575) | 9.9 |  |  |  | 9.9 | 10.2 | 9.9 | 10.2 | 7.9 | top |  |
| 24 | Supreme Crown of the Monkey (15439, suffix 638) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | 9.8 | 7.9 | top |  |
| 25 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 9.8 |  |  |  | 9.8 | 10.1 | 9.8 | 10.1 | 7.8 | top |  |
| 25 | Adventurer's Bandana of the Monkey (10261, suffix 635) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | 9.5 | 7.6 | top |  |
| 26 | Mighty Helmet of the Champion (10150, suffix 990575) | 9.8 |  |  |  | 9.8 | 10.1 | 9.8 | 10.1 | 7.8 | top |  |
| 27 | Grand Crown of the Champion (15193, suffix 990575) | 9.8 |  |  |  | 9.8 | 10.1 | 9.8 | 10.1 | 7.8 | top |  |
| 27 | Grand Crown of the Monkey (15193, suffix 635) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | 9.4 | 7.6 | top |  |
| 28 | Cowl of Winter's Grace (278313) | 10.1 |  |  |  | 10.1 | 10.2 | 10.2 | 10.0 | 8.7 | top |  |
| 30 | Horns of Varrox (280076) | 9.4 |  |  |  | 9.4 | 9.9 | 9.4 | 9.4 | 8.4 | top |  |
| 31 | Stormrage Cover (16900) | 9.9 |  |  |  | 9.9 | 9.7 | 9.9 | 9.8 | 8.7 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grovekeeper Cover (280977) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | 9.2 | 8.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Defias Enforcer's Mask (287019) | 8.8 |  |  |  | 8.8 | 9.0 | 8.7 | 8.9 | 7.3 | guide: set not in the sim |  |
| 43 | Feralheart Headdress (226786) | 8.5 |  |  | 0.2 | 8.7 | 9.0 | 8.8 | 8.7 | 7.6 | set partner |  |
| 45 | Feralheart Cowl (226773) | 8.3 |  |  | 0.2 | 8.6 | 8.8 | 8.7 | 8.5 | 7.5 | set partner |  |
| 58 | Wildheart Cowl (16720) | 6.8 |  |  | 0.4 | 7.3 | 7.4 | 7.2 | 7.2 | 6.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Mask (16698) | 4.8 |  |  | 0.2 | 4.9 | 4.8 | 4.9 | 4.8 | 4.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Crown (16693) | 4.5 |  |  | 0.2 | 4.6 | 4.5 | 4.6 | 4.5 | 3.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Crown (16686) | 4.0 |  |  | 0.2 | 4.2 | 4.1 | 4.2 | 4.1 | 3.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 4.0 |  |  | 0.0 | 4.0 | 3.9 | 4.0 | 3.9 | 3.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 2.2 |  |  |  | 2.2 | 2.3 | 2.2 | 2.3 | 2.0 | unvalued: set not in the sim |  |
| 133 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 3.8 |  |  |  | 3.8 | 8.0 | 3.9 | 3.1 | 2.4 | top, current | yes |
| 2 | Horn of Ve'han (275736) | 2.9 |  |  |  | 2.9 | 6.6 | 3.0 | 3.1 | 2.0 | top, guide |  |
| 3 | Skywarden Pendant (278298) | 3.5 |  |  |  | 3.5 | 6.3 | 3.7 | 2.9 | 2.2 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 3.2 |  |  |  | 3.2 | 6.2 | 3.4 | 2.9 | 2.4 | top |  |
| 5 | Oath of Elune (278538) | 5.6 |  |  |  | 5.6 | 5.6 | 5.6 | 6.0 | 3.7 | top |  |
| 6 | Great Bear's Mark (278323) | 5.0 |  |  |  | 5.0 | 5.2 | 4.9 | 5.4 | 3.5 | top |  |
| 7 | Gorget of Remorse (278475) | 3.7 |  |  |  | 3.7 | 5.4 | 3.7 | 3.9 | 3.0 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | 4.3 | 3.2 | top, guide |  |
| 9 | Locket of Forbidden Love (279498) | 4.9 |  |  |  | 4.9 | 5.1 | 5.0 | 4.7 | 3.4 | top |  |
| 10 | Beads of Ogre Might (22150) | 1.7 |  |  |  | 1.7 | 4.8 | 1.8 | 1.7 | 1.5 | top, guide |  |
| 11 | Star of Mystaria (12103) | 1.1 |  |  |  | 1.1 | 4.8 | 1.2 | 1.0 | 0.9 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 2.0 |  |  |  | 2.0 | 4.7 | 2.1 | 1.9 | 1.6 | top |  |
| 13 | Pendant of Celerity (22340) | 1.7 |  |  |  | 1.7 | 4.5 | 1.8 | 1.3 | 0.9 | top |  |
| 14 | Talisman of Evasion (13177) | 4.1 |  |  |  | 4.1 | 4.1 | 4.1 | 4.4 | 2.0 | top, guide |  |
| 15 | Evil Eye Pendant (18381) | 4.4 |  |  |  | 4.4 | 4.4 | 4.4 | 4.3 | 2.1 | top, guide |  |
| 16 | Medallion of Grand Marshal Morris (13091) | 3.7 |  |  |  | 3.7 | 3.9 | 3.7 | 4.3 | 2.2 | top, guide |  |
| 17 | Sentinel's Medallion (19538) | 4.0 |  |  |  | 4.0 | 3.7 | 4.0 | 3.3 | 2.3 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | 3.5 | 2.7 | top |  |
| 19 | Sentimental Locket (276740) | 0.8 |  |  |  | 0.8 | 3.9 | 0.9 | 0.9 | 1.0 | top |  |
| 20 | Nacreous Shell Necklace (22403) | 1.1 |  |  |  | 1.1 | 3.9 | 1.2 | 1.0 | 0.9 | top |  |
| 21 | Riptide Pendant (278933) | 3.2 |  |  |  | 3.2 | 3.9 | 3.3 | 3.1 | 2.9 | top |  |
| 22 | Eskhandar's Collar (18205) | 3.1 |  |  | 0.2 | 3.3 | 3.7 | 3.4 | 3.2 | 2.9 | top |  |
| 23 | Verek's Collar (11755) | 3.4 |  |  |  | 3.4 | 3.4 | 3.3 | 3.7 | 2.1 | top |  |
| 24 | Mark of Captivity (287024) | 3.3 |  |  |  | 3.3 | 3.5 | 3.3 | 3.6 | 2.3 | top |  |
| 25 | Prismatic Pendant of the Beast (12048, suffix 990309) | 3.2 |  |  |  | 3.2 | 3.1 | 3.2 | 2.8 | 2.2 | top |  |
| 25 | Prismatic Pendant of the Champion (12048, suffix 990417) | 3.0 |  |  |  | 3.0 | 3.1 | 3.0 | 3.1 | 2.2 | top |  |
| 25 | Prismatic Pendant of the Monkey (12048, suffix 612) | 3.3 |  |  |  | 3.3 | 3.0 | 3.3 | 2.8 | 2.0 | top |  |
| 27 | Sentinel's Medallion (19539) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top |  |
| 28 | Whisperchain Amulet (278453) | 3.1 |  |  |  | 3.1 | 3.2 | 3.2 | 3.0 | 2.9 | top |  |
| 30 | Granite Necklace of the Champion (12036, suffix 990421) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | 2.9 | 2.0 | top |  |
| 30 | Granite Necklace of the Monkey (12036, suffix 611) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top |  |
| 33 | Shockseed Amulet (278546) | 2.8 |  |  |  | 2.8 | 2.9 | 2.9 | 2.7 | 2.3 | top |  |
| 39 | Abyssal War Beads (20695) | 2.8 |  |  |  | 2.8 | 2.8 | 2.7 | 2.6 | 2.2 | top |  |
| 41 | Stormpike Soldier's Pendant (19097) | 2.7 |  |  |  | 2.7 | 2.7 | 2.7 | 2.5 | 2.2 | top |  |
| 71 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 1.3 | 1.5 | 1.4 | 1.2 | unvalued: unmodelled use |  |

## shoulder (39 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 14.2 |  |  | 1.9 | 16.1 | 16.5 | 16.1 | 16.1 | 12.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 14.2 |  |  |  | 14.2 | 14.5 | 14.2 | 14.4 | 10.4 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 12.2 |  |  | 1.9 | 14.1 | 14.4 | 14.1 | 14.1 | 11.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 13.3 |  |  |  | 13.3 | 13.9 | 13.3 | 14.2 | 10.4 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 10.8 |  |  |  | 10.8 | 13.5 | 10.9 | 10.0 | 8.1 | top |  |
| 6 | Highlander's Leather Shoulders (20059) | 12.7 |  |  | 0.4 | 13.1 | 13.1 | 13.1 | 12.2 | 10.1 | top |  |
| 7 | Twin Fang Mantle (278660) | 11.3 |  |  |  | 11.3 | 13.0 | 11.3 | 10.6 | 8.9 | top |  |
| 8 | Theramore Pauldrons (271955) | 12.4 |  |  |  | 12.4 | 12.3 | 12.5 | 11.2 | 9.0 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 11.7 |  |  | 0.3 | 12.0 | 12.1 | 12.0 | 11.3 | 9.6 | top |  |
| 10 | Grovekeeper Mantle (280993) | 11.4 |  |  | 0.3 | 11.7 | 12.0 | 11.7 | 11.2 | 9.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Feralheart Pauldrons (226798) | 11.3 |  |  | 0.2 | 11.6 | 11.8 | 11.6 | 11.5 | 9.0 | top, guide |  |
| 12 | Auroral Epaulets (278607) | 5.4 |  |  |  | 5.4 | 11.6 | 5.6 | 5.5 | 4.9 | top |  |
| 13 | Truestrike Shoulders (12927) | 6.8 |  |  |  | 6.8 | 11.4 | 6.9 | 6.8 | 6.0 | top, guide |  |
| 14 | Grovekeeper Mantle (273890) | 9.9 |  |  | 0.3 | 10.1 | 10.4 | 10.1 | 9.7 | 8.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Death's Clutch (14503) | 8.4 |  |  |  | 8.4 | 10.3 | 8.5 | 8.0 | 6.7 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 9.6 |  |  | 0.4 | 10.0 | 10.3 | 10.0 | 9.0 | 7.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Golden Mantle of the Dawn (19058) | 10.1 |  |  |  | 10.1 | 10.2 | 10.1 | 9.5 | 8.0 | top |  |
| 18 | Wyrmtongue Shoulders (13358) | 10.1 |  |  |  | 10.1 | 9.7 | 10.1 | 9.0 | 7.1 | top |  |
| 19 | Deepburn Mantle (278946) | 5.5 |  |  |  | 5.5 | 10.0 | 5.7 | 5.4 | 4.8 | top |  |
| 20 | Feralheart Epaulets (226790) | 9.1 |  |  | 0.2 | 9.4 | 9.6 | 9.4 | 8.9 | 7.5 | top |  |
| 21 | Feralheart Spaulders (226778) | 6.5 |  |  | 0.2 | 6.8 | 9.6 | 6.9 | 6.7 | 5.9 | set partner |  |
| 22 | Spaulders of the Unseen (13116) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | 8.4 | 6.6 | top |  |
| 24 | Dark Warder's Pauldrons (22241) | 8.9 |  |  |  | 8.9 | 9.0 | 8.9 | 8.1 | 6.6 | top |  |
| 25 | Flamescarred Shoulders (18374) | 8.8 |  |  |  | 8.8 | 9.0 | 8.8 | 8.3 | 6.9 | top |  |
| 26 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 8.9 |  |  |  | 8.9 | 8.6 | 8.9 | 8.2 | 6.7 | top, guide |  |
| 27 | Sunken Spaulders (278442) | 8.5 |  |  |  | 8.5 | 8.7 | 8.6 | 8.4 | 7.4 | top |  |
| 29 | Mantle of Malignant Ascension (279482) | 8.3 |  |  |  | 8.3 | 8.6 | 8.4 | 8.3 | 7.3 | top |  |
| 32 | Stormshroud Shoulders (15058) | 8.2 |  |  | 0.2 | 8.4 | 8.5 | 8.5 | 8.5 | 6.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 34 | Grovekeeper Shoulderpads (280999) | 8.3 |  |  | 0.0 | 8.3 | 8.3 | 8.3 | 8.1 | 6.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Pauldrons (280976) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | 8.0 | 6.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Defias Enforcer's Shoulderpads (276741) | 7.1 |  |  |  | 7.1 | 7.6 | 7.2 | 7.1 | 6.2 | unvalued: set not in the sim |  |
| 48 | Grovekeeper Shoulderpads (273886) | 7.3 |  |  | 0.0 | 7.3 | 7.3 | 7.3 | 7.2 | 6.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 51 | Grovekeeper Pauldrons (273894) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | 7.0 | 6.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Feralheart Mantle (226785) | 6.6 |  |  | 0.2 | 6.9 | 6.8 | 6.9 | 6.8 | 5.9 | set partner |  |
| 62 | Wildheart Spaulders (16718) | 5.9 |  |  | 0.4 | 6.3 | 6.3 | 6.3 | 6.2 | 5.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mantle (16701) | 4.4 |  |  | 0.2 | 4.5 | 4.4 | 4.5 | 4.4 | 3.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Mantle (16689) | 3.2 |  |  | 0.2 | 3.4 | 3.3 | 3.4 | 3.3 | 2.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Mantle (16695) | 2.9 |  |  | 0.2 | 3.1 | 3.1 | 3.1 | 3.0 | 2.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 1.8 | unvalued: set not in the sim |  |

## back (30 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 6.4 |  |  |  | 6.4 | 9.8 | 6.5 | 5.5 | 4.3 | top, guide |  |
| 2 | Regent's Veil (278550) | 6.5 |  |  |  | 6.5 | 9.4 | 6.6 | 6.6 | 5.1 | top, current | yes |
| 3 | Cloak of the Unerring (278412) | 5.8 |  |  |  | 5.8 | 9.0 | 5.9 | 5.5 | 4.6 | top |  |
| 4 | Eskhandar's Pelt (18204) | 4.5 |  |  | 0.2 | 4.7 | 8.0 | 4.9 | 4.7 | 4.2 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 6.8 |  |  |  | 6.8 | 7.2 | 6.7 | 7.6 | 4.9 | top |  |
| 6 | Stalwart Cloak (272415) | 4.6 |  |  |  | 4.6 | 7.2 | 4.6 | 4.4 | 3.8 | top, guide |  |
| 7 | Shifting Cloak (18511) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | 6.4 | 4.3 | top |  |
| 8 | Howler's Furs (272414) | 3.6 |  |  |  | 3.6 | 6.8 | 3.7 | 3.6 | 3.2 | top, guide |  |
| 9 | Astral Veil (278539) | 3.4 |  |  |  | 3.4 | 6.5 | 3.5 | 3.3 | 2.9 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 6.0 |  |  |  | 6.0 | 6.1 | 6.0 | 5.5 | 4.4 | top |  |
| 11 | Redoubt Cloak (18495) | 5.7 |  |  |  | 5.7 | 5.7 | 5.7 | 6.1 | 4.1 | top, guide |  |
| 12 | Decayer's Drape (278270) | 3.2 |  |  |  | 3.2 | 6.0 | 3.3 | 3.1 | 2.6 | top |  |
| 13 | Phantom Commander Cloak (278259) | 6.0 |  |  |  | 6.0 | 5.9 | 6.0 | 5.0 | 3.7 | top |  |
| 14 | Drape of the Black Thorn (278215) | 5.4 |  |  |  | 5.4 | 5.9 | 5.5 | 5.3 | 4.7 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 5.9 |  |  |  | 5.9 | 5.8 | 5.9 | 5.4 | 4.4 | top, guide |  |
| 16 | Shadow Prowler's Cloak (22269) | 5.6 |  |  |  | 5.6 | 5.3 | 5.6 | 4.9 | 3.7 | top |  |
| 17 | Predator's Shroud (287044) | 5.4 |  |  |  | 5.4 | 5.3 | 5.4 | 4.9 | 4.0 | top |  |
| 18 | Cloak of the Honor Guard (20073) | 5.1 |  |  |  | 5.1 | 5.4 | 5.1 | 4.9 | 4.1 | top |  |
| 19 | The Emperor's New Cape (11930) | 5.3 |  |  |  | 5.3 | 4.9 | 5.3 | 4.8 | 3.8 | top |  |
| 20 | Pale Moon Cloak (18734) | 4.3 |  |  |  | 4.3 | 5.3 | 4.3 | 4.2 | 3.9 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 3.9 |  |  |  | 3.9 | 5.1 | 3.9 | 3.7 | 3.2 | top |  |
| 22 | Fel Cape (279269) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | 4.8 | 4.2 | top |  |
| 23 | Bloodmoon Cloak (12967) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | 5.0 | 3.8 | top |  |
| 25 | Cloak of Warding (18413) | 4.5 |  |  |  | 4.5 | 4.7 | 4.5 | 4.8 | 3.4 | top, guide |  |
| 26 | Cape of the Black Baron (13340) | 4.6 |  |  |  | 4.6 | 4.8 | 4.6 | 4.0 | 3.1 | top |  |
| 27 | Phantasmal Cloak (18689) | 4.5 |  |  |  | 4.5 | 4.7 | 4.5 | 4.4 | 3.9 | top |  |
| 28 | Drape of the Black March (278917) | 4.3 |  |  |  | 4.3 | 4.7 | 4.5 | 4.3 | 3.8 | top |  |
| 29 | Chromatic Cloak (18509) | 4.4 |  |  |  | 4.4 | 4.7 | 4.5 | 4.5 | 4.2 | top |  |
| 31 | Blisterbane Wrap (12552) | 4.6 |  |  |  | 4.6 | 4.4 | 4.6 | 4.0 | 3.1 | top |  |
| 32 | Master's Cloak of the Monkey (10249, suffix 611) | 4.6 |  |  |  | 4.6 | 4.3 | 4.6 | 4.1 | 3.2 | top |  |

## chest (37 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 14.5 |  |  |  | 14.5 | 20.0 | 14.6 | 13.3 | 10.0 | top |  |
| 2 | Grovekeeper Armor (280988) | 17.4 |  |  | 1.9 | 19.3 | 19.7 | 19.3 | 19.1 | 15.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Tunic of the Restless (278449) | 16.1 |  |  |  | 16.1 | 19.4 | 16.2 | 14.8 | 12.1 | top |  |
| 4 | Dreambound Husk (278429) | 17.9 |  |  |  | 17.9 | 19.0 | 18.0 | 18.2 | 13.7 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 14.8 |  |  |  | 14.8 | 18.6 | 15.0 | 14.0 | 11.9 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 15.6 |  |  |  | 15.6 | 18.5 | 15.7 | 14.3 | 11.6 | top |  |
| 7 | Feralheart Armor (226804) | 16.4 |  |  | 0.2 | 16.6 | 16.8 | 16.6 | 16.2 | 13.0 | top, guide |  |
| 8 | Dawn Armor (252483) | 13.7 |  |  |  | 13.7 | 16.7 | 13.9 | 12.3 | 9.7 | top |  |
| 9 | Grovekeeper Leathers (280994) | 16.0 |  |  | 0.3 | 16.3 | 16.6 | 16.3 | 15.3 | 12.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Shadowcraft Tunic (16721) | 12.6 |  |  | 0.4 | 13.0 | 15.0 | 13.1 | 11.9 | 9.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Grovekeeper Vest (281000) | 11.1 |  |  | 0.0 | 11.2 | 14.9 | 11.2 | 11.0 | 9.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 13.3 |  |  | 0.2 | 13.6 | 14.1 | 13.6 | 12.9 | 10.9 | top |  |
| 13 | Songbird Blouse (13378) | 13.4 |  |  |  | 13.4 | 13.8 | 13.5 | 13.4 | 10.3 | top, guide |  |
| 14 | Timbermaw Tunic (252484) | 12.3 |  |  |  | 12.3 | 13.6 | 12.4 | 11.7 | 9.9 | top, guide |  |
| 15 | Ghansurok Hide Tunic (275708) | 12.3 |  |  |  | 12.3 | 12.2 | 12.3 | 11.2 | 9.0 | top |  |
| 16 | Demonhide Harness (278608) | 11.8 |  |  |  | 11.8 | 12.0 | 11.9 | 11.7 | 10.2 | top |  |
| 17 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 11.2 |  |  |  | 11.2 | 11.6 | 11.2 | 11.6 | 9.1 | top |  |
| 17 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | 11.0 | 8.9 | top |  |
| 18 | Supreme Breastplate of the Champion (15442, suffix 990595) | 11.2 |  |  |  | 11.2 | 11.6 | 11.2 | 11.6 | 9.1 | top |  |
| 18 | Supreme Breastplate of the Monkey (15442, suffix 638) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | 11.0 | 8.9 | top |  |
| 19 | Mighty Tunic of the Champion (10151, suffix 990575) | 11.0 |  |  |  | 11.0 | 11.3 | 11.0 | 11.3 | 8.9 | top |  |
| 19 | Mighty Tunic of the Monkey (10151, suffix 638) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | 10.9 | 8.8 | top |  |
| 20 | Hyena Hide Jerkin (18478) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | 11.6 | 8.5 | top |  |
| 21 | Defias Enforcer's Chest (287020) | 11.7 |  |  |  | 11.7 | 11.8 | 11.7 | 10.7 | 8.7 | top, unvalued: set not in the sim |  |
| 22 | Nightshade Tunic of the Champion (10220, suffix 990575) | 10.9 |  |  |  | 10.9 | 11.2 | 10.9 | 11.2 | 8.8 | top |  |
| 26 | Grovekeeper Chestguard (280974) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | 11.1 | 9.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 27 | Tombstone Breastplate (13944) | 10.2 |  |  |  | 10.2 | 11.2 | 10.4 | 10.2 | 9.1 | top |  |
| 34 | Cadaverous Armor (14637) | 9.8 |  |  | 0.1 | 9.9 | 10.7 | 9.8 | 10.0 | 8.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 35 | Feralheart Embrace (226783) | 10.3 |  |  | 0.2 | 10.6 | 10.4 | 10.5 | 10.4 | 9.1 | top |  |
| 48 | Feralheart Vest (226776) | 9.4 |  |  | 0.2 | 9.6 | 9.5 | 9.6 | 9.4 | 8.1 | set partner |  |
| 49 | Stormshroud Armor (15056) | 8.5 |  |  | 0.2 | 8.7 | 9.4 | 8.9 | 9.0 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 57 | Wildheart Vest (16706) | 8.2 |  |  | 0.4 | 8.6 | 8.6 | 8.6 | 8.6 | 7.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Robe (16700) | 6.3 |  |  | 0.2 | 6.5 | 6.2 | 6.4 | 6.2 | 5.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Robe (16690) | 5.1 |  |  | 0.2 | 5.3 | 5.2 | 5.3 | 5.2 | 4.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | The Postmaster's Tunic (13388) | 5.0 |  |  | 0.0 | 5.0 | 4.9 | 5.0 | 4.9 | 4.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 138 | Magister's Robes (16688) | 4.5 |  |  | 0.2 | 4.7 | 4.6 | 4.7 | 4.6 | 4.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Robe (20407) | 2.7 |  |  |  | 2.7 | 2.8 | 2.7 | 2.8 | 2.4 | unvalued: set not in the sim |  |

## wrist (36 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 8.1 |  |  |  | 8.1 | 12.2 | 8.2 | 7.3 | 5.8 | top, current | yes |
| 2 | Destructive Bindings (278948) | 7.9 |  |  |  | 7.9 | 11.9 | 8.0 | 7.4 | 6.2 | top |  |
| 3 | Stillwind's Bindings (278502) | 7.7 |  |  |  | 7.7 | 10.3 | 7.8 | 7.0 | 5.6 | top |  |
| 4 | Astral Bindings (278300) | 8.4 |  |  |  | 8.4 | 8.7 | 8.4 | 9.0 | 6.5 | top |  |
| 5 | Blackmist Armguards (12966) | 5.3 |  |  |  | 5.3 | 8.2 | 5.4 | 5.2 | 4.7 | top, guide |  |
| 6 | Forest Stalker's Bracers (19587) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | 7.2 | 5.7 | top |  |
| 7 | Bands of the Abyss (278435) | 7.7 |  |  |  | 7.7 | 7.6 | 7.7 | 6.9 | 5.5 | top |  |
| 8 | Feralheart Wristguards (226796) | 7.3 |  |  | 0.2 | 7.5 | 7.6 | 7.5 | 7.4 | 5.8 | top, guide |  |
| 9 | Dreamsap Wristguards (278542) | 4.3 |  |  |  | 4.3 | 7.2 | 4.4 | 4.3 | 3.7 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | 6.3 | 5.0 | top |  |
| 11 | Magistrate's Cuffs (18726) | 6.7 |  |  |  | 6.7 | 6.7 | 6.7 | 7.1 | 5.0 | top |  |
| 12 | Yeti Hide Bracers (19113) | 6.6 |  |  |  | 6.6 | 6.5 | 6.6 | 6.1 | 5.1 | top |  |
| 13 | Shadowcraft Bracers (16710) | 6.1 |  |  | 0.4 | 6.5 | 6.3 | 6.5 | 5.8 | 4.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Bracers of the Eclipse (18375) | 6.4 |  |  |  | 6.4 | 6.5 | 6.3 | 5.9 | 4.8 | top |  |
| 15 | Malefic Bracers (18700) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | 6.2 | 4.9 | top, guide |  |
| 16 | Feralheart Bands (226788) | 6.1 |  |  | 0.2 | 6.3 | 6.4 | 6.3 | 5.9 | 5.0 | top |  |
| 17 | Wristguards of Renown (22204) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | 5.8 | 4.8 | top |  |
| 18 | Black Court Bindings (279047) | 3.3 |  |  |  | 3.3 | 6.1 | 3.4 | 3.3 | 2.8 | top |  |
| 19 | Moonwake Bands (278210) | 3.1 |  |  |  | 3.1 | 5.9 | 3.2 | 3.0 | 2.6 | top |  |
| 20 | Deepfury Bracers (13120) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 5.2 | 4.0 | top |  |
| 21 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | 5.2 | 4.2 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 609) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | 5.2 | 4.3 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 610) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | 5.2 | 4.4 | top |  |
| 23 | Adventurer's Bracers of the Beast (10256, suffix 990420) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | 5.0 | 4.2 | top |  |
| 23 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 5.2 |  |  |  | 5.2 | 5.3 | 5.2 | 5.3 | 4.2 | top |  |
| 23 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | 5.1 | 4.1 | top |  |
| 24 | Mighty Armsplints of the Champion (10147, suffix 990421) | 5.1 |  |  |  | 5.1 | 5.3 | 5.1 | 5.3 | 4.1 | top |  |
| 24 | Mighty Armsplints of the Monkey (10147, suffix 609) | 5.4 |  |  |  | 5.4 | 5.2 | 5.4 | 4.9 | 3.9 | top |  |
| 25 | Supreme Bracers of the Champion (15436, suffix 990421) | 5.1 |  |  |  | 5.1 | 5.3 | 5.1 | 5.3 | 4.1 | top |  |
| 29 | Tattered Explorer's Cuffs (287039) | 5.0 |  |  |  | 5.0 | 5.1 | 5.0 | 4.9 | 4.3 | top |  |
| 45 | Feralheart Wraps (226775) | 4.0 |  |  | 0.2 | 4.3 | 4.2 | 4.2 | 4.2 | 3.7 | set partner |  |
| 46 | Feralheart Bindings (226782) | 4.0 |  |  | 0.2 | 4.3 | 4.2 | 4.2 | 4.2 | 3.7 | set partner |  |
| 59 | Wildheart Bracers (16714) | 2.8 |  |  | 0.4 | 3.2 | 3.4 | 3.2 | 3.3 | 2.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Dreadmist Bracers (16703) | 2.7 |  |  | 0.2 | 2.9 | 2.8 | 2.9 | 2.8 | 2.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Bracers (16697) | 2.3 |  |  | 0.2 | 2.5 | 2.4 | 2.5 | 2.4 | 2.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Bindings (16683) | 2.2 |  |  | 0.2 | 2.4 | 2.3 | 2.4 | 2.3 | 2.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 11.2 |  |  |  | 11.2 | 15.2 | 11.3 | 12.1 | 8.7 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 11.9 |  |  | 1.9 | 13.7 | 14.4 | 13.7 | 14.6 | 11.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 12.6 |  |  |  | 12.6 | 13.2 | 12.5 | 13.2 | 9.3 | top |  |
| 4 | Mooncrusher Handguards (278924) | 12.3 |  |  |  | 12.3 | 12.8 | 12.3 | 13.0 | 9.6 | top |  |
| 5 | Songwood Grasps (278941) | 6.9 |  |  |  | 6.9 | 12.9 | 7.0 | 6.8 | 6.0 | top |  |
| 6 | Godhunter Grips (278390) | 11.1 |  |  |  | 11.1 | 12.8 | 11.2 | 10.2 | 8.4 | top |  |
| 7 | Grovekeeper Gauntlets (273897) | 10.1 |  |  | 1.9 | 12.0 | 12.5 | 11.9 | 12.6 | 9.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Gloves of Stolen Divinity (280209) | 11.8 |  |  |  | 11.8 | 12.1 | 11.8 | 10.8 | 8.8 | top |  |
| 9 | Theramore Gloves (271948) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | 10.5 | 8.3 | top |  |
| 10 | Feralheart Grips (226802) | 10.9 |  |  | 0.2 | 11.1 | 11.4 | 11.1 | 11.5 | 8.1 | top, guide |  |
| 11 | Grovekeeper Mitts (280997) | 10.8 |  |  | 0.3 | 11.1 | 11.2 | 11.0 | 10.3 | 8.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Theramore Gloves (271949) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | 9.0 | 7.2 | top |  |
| 13 | Grovekeeper Mitts (273889) | 9.4 |  |  | 0.3 | 9.7 | 9.9 | 9.7 | 9.1 | 7.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Quickdraw Gloves (18377) | 9.5 |  |  |  | 9.5 | 9.8 | 9.5 | 9.8 | 6.8 | top |  |
| 15 | Vaelorian's Clutches (278264) | 9.6 |  |  |  | 9.6 | 9.7 | 9.6 | 8.9 | 7.2 | top |  |
| 16 | Plaguebat Fur Gloves (18744) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | 9.1 | 7.0 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | 8.6 | 7.0 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | 8.6 | 7.0 | top, guide |  |
| 18 | Timbermaw Brawlers (19049) | 8.7 |  |  |  | 8.7 | 9.1 | 8.7 | 8.1 | 6.7 | top |  |
| 19 | Shadowcraft Gloves (16712) | 8.1 |  |  | 0.4 | 8.5 | 8.5 | 8.5 | 7.9 | 6.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Panic Hands (260211) | 8.4 |  |  |  | 8.4 | 8.5 | 8.4 | 7.8 | 6.4 | top |  |
| 21 | Feralheart Fists (226793) | 8.0 |  |  | 0.2 | 8.3 | 8.4 | 8.3 | 7.7 | 6.4 | top |  |
| 22 | Grovekeeper Handguards (280965) | 8.1 |  |  |  | 8.1 | 8.3 | 8.2 | 8.0 | 7.0 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Stormshroud Gloves (21278) | 4.7 |  |  | 0.2 | 4.9 | 8.2 | 5.0 | 4.9 | 4.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 27 | Rothide Handguards (278430) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | 7.7 | 6.8 | top |  |
| 35 | Grovekeeper Handguards (273893) | 7.2 |  |  |  | 7.2 | 7.5 | 7.3 | 7.1 | 6.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Grovekeeper Grips (281003) | 7.3 |  |  | 0.0 | 7.3 | 7.3 | 7.3 | 7.2 | 6.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 40 | Cadaverous Gloves (14640) | 6.6 |  |  | 0.1 | 6.7 | 7.2 | 6.7 | 6.6 | 5.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 49 | Dreadmist Wraps (16705) | 3.8 |  |  | 0.2 | 4.0 | 6.7 | 4.1 | 3.9 | 3.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Grovekeeper Grips (273885) | 6.4 |  |  | 0.0 | 6.4 | 6.4 | 6.4 | 6.4 | 5.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 69 | Feralheart Hands (226777) | 5.5 |  |  | 0.2 | 5.7 | 5.7 | 5.7 | 5.7 | 4.9 | set partner |  |
| 71 | Feralheart Gauntlets (226784) | 5.3 |  |  | 0.2 | 5.6 | 5.5 | 5.6 | 5.5 | 4.8 | set partner |  |
| 94 | Wildheart Gloves (16717) | 3.7 |  |  | 0.4 | 4.1 | 4.3 | 4.1 | 4.2 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Gloves (16684) | 3.0 |  |  | 0.2 | 3.2 | 3.1 | 3.2 | 3.2 | 2.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Gloves (16692) | 3.0 |  |  | 0.2 | 3.2 | 3.1 | 3.2 | 3.2 | 2.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 14.6 |  |  |  | 14.6 | 14.7 | 14.6 | 14.3 | 9.7 | top, current | yes |
| 2 | Lover's Guile (278965) | 10.9 |  |  |  | 10.9 | 14.3 | 10.9 | 9.9 | 8.0 | top |  |
| 3 | Moonsplitter Cord (278308) | 8.8 |  |  |  | 8.8 | 11.9 | 9.0 | 7.9 | 6.3 | top |  |
| 4 | Feralheart Waistguard (226797) | 10.3 |  |  | 0.2 | 10.5 | 10.8 | 10.5 | 10.5 | 7.8 | top, guide |  |
| 5 | Wildkeeper's Cord (278204) | 6.0 |  |  |  | 6.0 | 10.2 | 6.1 | 5.9 | 5.1 | top |  |
| 6 | Shifter's Belt (272396) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | 9.1 | 7.2 | top, guide |  |
| 7 | Feralheart Girdle (226789) | 7.6 |  |  | 0.2 | 7.8 | 9.9 | 7.8 | 7.3 | 6.1 | top, guide |  |
| 8 | Veilpiercer Girdle (280070) | 9.1 |  |  |  | 9.1 | 9.2 | 9.1 | 9.3 | 6.4 | top |  |
| 9 | Dinosaur Hide Belt (287040) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | 8.4 | 6.9 | top, guide |  |
| 10 | Winterhide Cinch (278616) | 8.1 |  |  |  | 8.1 | 8.7 | 8.1 | 8.3 | 6.9 | top |  |
| 11 | Nagmara's Whipping Belt (11866) | 8.1 |  |  |  | 8.1 | 8.4 | 8.1 | 8.6 | 6.1 | top |  |
| 12 | Might of the Timbermaw (19044) | 8.2 |  |  |  | 8.2 | 8.6 | 8.2 | 7.5 | 6.2 | top |  |
| 13 | Belt of the Trickster (22325) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | 7.5 | 5.8 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 7.8 |  |  |  | 7.8 | 8.2 | 7.9 | 8.4 | 5.9 | top |  |
| 15 | Frostbite Girdle (14502) | 8.4 |  |  |  | 8.4 | 8.2 | 8.4 | 7.7 | 6.2 | top |  |
| 16 | Girdle of Beastial Fury (11686) | 7.5 |  |  |  | 7.5 | 8.2 | 7.5 | 7.9 | 6.0 | top |  |
| 17 | Serpentine Sash (13118) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | 7.5 | 6.1 | top |  |
| 18 | Shadowcraft Belt (16713) | 7.7 |  |  | 0.4 | 8.1 | 8.1 | 8.1 | 7.4 | 6.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Highlander's Leather Girdle (20045) | 6.8 |  |  | 0.4 | 7.2 | 8.0 | 7.3 | 7.2 | 6.5 | top |  |
| 20 | Stormpike Leather Girdle (19093) | 7.9 |  |  |  | 7.9 | 8.0 | 7.9 | 7.4 | 6.1 | top |  |
| 21 | Cloudrunner Girdle (13252) | 7.6 |  |  |  | 7.6 | 7.9 | 7.6 | 7.0 | 5.8 | top, guide |  |
| 22 | Hivethrasher's Girdle (275614) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | 7.2 | 6.0 | top, guide |  |
| 23 | Adventurer's Belt of the Monkey (10259, suffix 621) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | 6.8 | 5.4 | top |  |
| 26 | Cadaverous Belt (14636) | 6.9 |  |  | 0.1 | 7.0 | 7.4 | 7.0 | 7.0 | 5.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 30 | Elderwild Waistcord (279252) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | 6.9 | 5.9 | top |  |
| 34 | Highlander's Lizardhide Girdle (20046) | 5.9 |  |  | 0.3 | 6.3 | 6.6 | 6.4 | 6.2 | 5.5 | set partner |  |
| 38 | Feralheart Sash (226772) | 5.9 |  |  | 0.2 | 6.1 | 6.4 | 6.2 | 6.1 | 5.4 | set partner |  |
| 55 | Feralheart Cord (226780) | 5.4 |  |  | 0.2 | 5.7 | 5.6 | 5.7 | 5.6 | 4.9 | set partner |  |
| 64 | Wildheart Belt (16716) | 4.6 |  |  | 0.4 | 5.1 | 5.0 | 5.1 | 5.0 | 4.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Belt (16702) | 3.2 |  |  | 0.2 | 3.3 | 3.2 | 3.3 | 3.2 | 2.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Belt (16685) | 2.6 |  |  | 0.2 | 2.8 | 2.7 | 2.8 | 2.7 | 2.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Belt (16696) | 2.2 |  |  | 0.2 | 2.4 | 2.4 | 2.4 | 2.4 | 2.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 17.0 |  |  | 1.9 | 18.9 | 19.5 | 18.9 | 18.6 | 14.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Nightsaber Leggings (279488) | 15.6 |  |  |  | 15.6 | 17.9 | 15.7 | 14.2 | 11.5 | top |  |
| 3 | Greatbear Legguards (278958) | 16.8 |  |  |  | 16.8 | 17.2 | 16.8 | 17.1 | 12.4 | top, guide |  |
| 4 | Leggings of the White Summit (278319) | 12.6 |  |  |  | 12.6 | 17.1 | 12.8 | 12.4 | 11.0 | top |  |
| 5 | Grovekeeper Leggings (273896) | 14.6 |  |  | 1.9 | 16.5 | 17.0 | 16.5 | 16.2 | 12.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Sentinel's Leather Pants (22749) | 16.2 |  |  |  | 16.2 | 15.9 | 16.3 | 14.8 | 12.0 | top |  |
| 7 | Dusksong Dungarees (278294) | 16.2 |  |  |  | 16.2 | 16.1 | 16.3 | 15.4 | 12.4 | top |  |
| 8 | Leggings of Forgotten Duty (278248) | 15.0 |  |  |  | 15.0 | 16.0 | 15.0 | 16.1 | 11.6 | top |  |
| 9 | Feralheart Legguards (226799) | 15.1 |  |  | 0.2 | 15.3 | 15.6 | 15.3 | 15.4 | 11.7 | top, guide |  |
| 10 | Grovekeeper Kilt (280995) | 14.1 |  |  | 0.3 | 14.4 | 14.7 | 14.4 | 13.6 | 11.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Plaguehound Leggings (18736) | 11.9 |  |  |  | 11.9 | 14.4 | 11.9 | 10.6 | 8.3 | top |  |
| 12 | Sentinel's Lizardhide Pants (22750) | 13.2 |  |  |  | 13.2 | 13.5 | 13.2 | 12.6 | 10.7 | top |  |
| 13 | Warstrife Leggings (11821) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | 13.3 | 9.6 | top, guide |  |
| 14 | Grovekeeper Kilt (273888) | 12.4 |  |  | 0.3 | 12.7 | 13.0 | 12.6 | 12.0 | 10.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Blademaster Leggings (12963) | 9.3 |  |  |  | 9.3 | 12.8 | 9.5 | 9.8 | 7.5 | top |  |
| 16 | Leggings of Freedom and Sorrow (270115) | 12.4 |  |  |  | 12.4 | 12.3 | 12.4 | 12.2 | 8.8 | top |  |
| 17 | Shadowcraft Pants (16709) | 11.6 |  |  | 0.4 | 12.0 | 11.7 | 12.0 | 10.9 | 8.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Dreadspun Legwraps (278934) | 7.6 |  |  |  | 7.6 | 12.0 | 7.8 | 7.5 | 6.8 | top |  |
| 19 | Warbear Woolies (15065) | 11.4 |  |  |  | 11.4 | 12.0 | 11.4 | 10.6 | 8.8 | top, guide |  |
| 20 | Feralheart Trousers (226791) | 10.8 |  |  | 0.2 | 11.1 | 11.3 | 11.0 | 10.5 | 8.9 | top |  |
| 21 | Cured Staghide Leggings (276339) | 11.2 |  |  |  | 11.2 | 11.3 | 11.3 | 11.3 | 7.9 | top |  |
| 22 | Defias Enforcer's Legguards (276746) | 8.3 |  |  |  | 8.3 | 11.2 | 8.4 | 7.6 | 6.1 | unvalued: set not in the sim |  |
| 23 | Unbridled Leggings (18298) | 10.6 |  |  |  | 10.6 | 11.1 | 10.6 | 11.2 | 8.3 | top |  |
| 24 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | 10.1 | 8.2 | top |  |
| 29 | Cabochon-Stitched Leggings (278663) | 10.4 |  |  |  | 10.4 | 10.6 | 10.5 | 10.3 | 9.0 | top |  |
| 30 | Cadaverous Leggings (14638) | 10.0 |  |  | 0.1 | 10.1 | 10.6 | 10.0 | 10.1 | 8.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Grovekeeper Trousers (281001) | 10.2 |  |  | 0.0 | 10.3 | 10.2 | 10.3 | 10.1 | 8.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Grovekeeper Legguards (280971) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | 10.1 | 8.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Grovekeeper Trousers (273884) | 8.9 |  |  | 0.0 | 8.9 | 8.8 | 8.9 | 8.8 | 7.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 53 | Grovekeeper Legguards (273892) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | 8.7 | 7.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 56 | Wildheart Kilt (16719) | 8.1 |  |  | 0.4 | 8.5 | 8.8 | 8.5 | 8.4 | 7.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Stormshroud Pants (15057) | 7.6 |  |  | 0.2 | 7.8 | 8.5 | 8.0 | 8.1 | 6.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 69 | Feralheart Pants (226787) | 7.9 |  |  | 0.2 | 8.2 | 8.1 | 8.2 | 8.1 | 7.0 | set partner |  |
| 75 | Feralheart Kilt (226779) | 7.6 |  |  | 0.2 | 7.9 | 7.8 | 7.9 | 7.8 | 6.8 | set partner |  |
| 87 | Magister's Leggings (16687) | 4.5 |  |  | 0.2 | 4.7 | 7.2 | 4.8 | 4.6 | 4.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Dreadmist Leggings (16699) | 4.9 |  |  | 0.2 | 5.1 | 4.9 | 5.1 | 5.0 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 4.5 |  |  | 0.2 | 4.7 | 4.5 | 4.7 | 4.6 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Trousers (13389) | 4.5 |  |  | 0.0 | 4.5 | 4.4 | 4.5 | 4.4 | 3.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (39 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 11.4 |  |  | 1.9 | 13.3 | 16.3 | 13.4 | 13.8 | 11.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 12.1 |  |  |  | 12.1 | 16.0 | 12.2 | 12.5 | 9.6 | top |  |
| 3 | Grovekeeper Treads (273899) | 10.0 |  |  | 1.9 | 11.9 | 14.5 | 11.9 | 12.3 | 9.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 7.9 |  |  |  | 7.9 | 13.3 | 8.1 | 7.8 | 6.8 | top |  |
| 5 | Stillwater Striders (278930) | 12.5 |  |  |  | 12.5 | 12.4 | 12.7 | 11.4 | 9.1 | top |  |
| 6 | Drudge Boots (21532) | 12.4 |  |  |  | 12.4 | 12.6 | 12.3 | 11.6 | 9.5 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | 11.0 | 8.6 | top |  |
| 8 | Foreststalker Treads (278480) | 12.2 |  |  |  | 12.2 | 12.0 | 12.3 | 11.2 | 9.1 | top |  |
| 9 | Grovekeeper Sandals (280996) | 11.9 |  |  | 0.3 | 12.2 | 12.3 | 12.1 | 11.2 | 9.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Grovewalker Treads (278211) | 8.8 |  |  |  | 8.8 | 11.9 | 8.9 | 8.1 | 6.5 | top |  |
| 11 | Feralheart Treads (226803) | 11.0 |  |  | 0.2 | 11.3 | 11.3 | 11.3 | 11.0 | 8.9 | top, guide |  |
| 12 | Grovekeeper Sandals (273891) | 10.3 |  |  | 0.3 | 10.6 | 10.7 | 10.6 | 9.8 | 8.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Stompers (281002) | 7.7 |  |  | 0.0 | 7.7 | 10.6 | 7.8 | 7.6 | 6.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Ash Covered Boots (18716) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | 10.1 | 7.2 | top, guide |  |
| 15 | Boots of Ferocity (22472) | 9.9 |  |  |  | 9.9 | 10.2 | 9.9 | 9.9 | 7.4 | top, guide |  |
| 16 | Highlander's Leather Boots (20052) | 9.7 |  |  | 0.4 | 10.1 | 10.0 | 10.1 | 9.5 | 7.9 | top |  |
| 17 | Shadowcraft Boots (16711) | 9.0 |  |  | 0.4 | 9.4 | 10.0 | 9.4 | 8.5 | 6.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Dawn Treaders (19052) | 9.6 |  |  |  | 9.6 | 9.5 | 9.6 | 8.9 | 7.3 | top |  |
| 19 | Dunestalker's Boots (20715) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | 8.7 | 7.0 | top |  |
| 20 | Mongoose Boots (18506) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | 8.5 | 6.6 | top |  |
| 21 | Highlander's Lizardhide Boots (20053) | 9.0 |  |  | 0.3 | 9.4 | 9.3 | 9.4 | 8.9 | 7.5 | top |  |
| 22 | Feralheart Walkers (226794) | 9.0 |  |  | 0.2 | 9.2 | 9.4 | 9.2 | 8.7 | 7.3 | top |  |
| 23 | Grovekeeper Stompers (273887) | 6.7 |  |  | 0.0 | 6.8 | 9.3 | 6.8 | 6.7 | 5.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Ravasaur Hide Footpads (279905) | 8.7 |  |  |  | 8.7 | 9.1 | 8.7 | 9.1 | 6.9 | top |  |
| 25 | Swiftwalker Boots (12553) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | 8.2 | 6.5 | top |  |
| 27 | Coal Miner Boots (18043) | 8.3 |  |  |  | 8.3 | 8.6 | 8.3 | 8.6 | 6.7 | top |  |
| 30 | Cadaverous Walkers (14641) | 8.2 |  |  | 0.1 | 8.3 | 8.4 | 8.3 | 8.1 | 7.1 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 31 | Rootbinder's Boots (278456) | 8.3 |  |  |  | 8.3 | 8.0 | 8.2 | 8.1 | 7.0 | top |  |
| 46 | Grovekeeper Boots (280967) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | 7.5 | 6.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 56 | Defias Enforcer's Prowlers (287021) | 6.9 |  |  |  | 6.9 | 7.1 | 6.8 | 6.7 | 5.9 | unvalued: set not in the sim |  |
| 58 | Grovekeeper Boots (273895) | 6.7 |  |  |  | 6.7 | 6.7 | 6.7 | 6.6 | 5.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 66 | Feralheart Galoshes (226774) | 6.2 |  |  | 0.2 | 6.4 | 6.4 | 6.4 | 6.4 | 5.5 | set partner |  |
| 67 | Feralheart Sandals (226781) | 6.2 |  |  | 0.2 | 6.4 | 6.4 | 6.4 | 6.3 | 5.5 | set partner |  |
| 73 | Wildheart Boots (16715) | 5.6 |  |  | 0.4 | 6.0 | 5.9 | 6.0 | 5.9 | 5.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 4.6 |  |  | 0.2 | 4.8 | 4.5 | 4.8 | 4.6 | 4.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | The Postmaster's Treads (13391) | 4.2 |  |  | 0.0 | 4.2 | 4.0 | 4.2 | 4.1 | 3.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 116 | Devout Sandals (16691) | 3.4 |  |  | 0.2 | 3.6 | 3.5 | 3.6 | 3.5 | 3.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Boots (16682) | 3.1 |  |  | 0.2 | 3.3 | 3.2 | 3.3 | 3.2 | 2.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Stormcloth Boots (10039) | 3.1 |  |  |  | 3.1 | 3.0 | 3.1 | 3.0 | 2.6 | unvalued: set not in the sim |  |

## finger (41 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 3.3 |  |  |  | 3.3 | 8.3 | 3.5 | 2.8 | 2.1 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 4.2 |  |  |  | 4.2 | 8.2 | 4.3 | 3.5 | 2.7 | top, current | yes |
| 3 | Nordrassil's Ward (279518) | 6.0 |  |  |  | 6.0 | 6.1 | 6.0 | 6.4 | 4.2 | top |  |
| 4 | Warden's Signet of Ferocity (275981) | 3.2 |  |  |  | 3.2 | 6.3 | 3.3 | 3.1 | 2.7 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 5.5 |  |  |  | 5.5 | 5.4 | 5.5 | 6.2 | 3.6 | top, guide |  |
| 6 | Cutthroat's Signet (272408) | 3.6 |  |  |  | 3.6 | 6.2 | 3.7 | 2.9 | 2.1 | top, guide |  |
| 7 | Don Julio's Band (19325) | 2.7 |  |  |  | 2.7 | 5.9 | 2.9 | 2.6 | 2.4 | top, guide |  |
| 8 | Watcher's Signet of Ferocity (275976) | 2.8 |  |  |  | 2.8 | 5.8 | 2.8 | 2.7 | 2.3 | top |  |
| 9 | Ring of Last Light (278311) | 3.0 |  |  |  | 3.0 | 5.8 | 3.1 | 2.9 | 2.7 | top |  |
| 10 | Watcher's Signet of Vigilance (275980) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | 5.8 | 3.3 | top |  |
| 11 | The Uncertain Circle (278945) | 5.7 |  |  |  | 5.7 | 5.2 | 5.7 | 5.0 | 3.3 | top |  |
| 12 | Tracker's Signet of Ferocity (275972) | 2.3 |  |  |  | 2.3 | 5.3 | 2.4 | 2.2 | 2.0 | top |  |
| 13 | Tracker's Signet of Vigilance (275975) | 4.5 |  |  |  | 4.5 | 4.5 | 4.5 | 5.2 | 2.9 | top |  |
| 14 | Initiate's Signet of Ferocity (275968) | 2.1 |  |  |  | 2.1 | 5.1 | 2.1 | 2.0 | 1.7 | top |  |
| 15 | Band of the Bound Wyrm (278395) | 1.3 |  |  |  | 1.3 | 4.9 | 1.4 | 1.2 | 1.0 | top |  |
| 16 | Ring of Awareness (272409) | 4.3 |  |  |  | 4.3 | 4.6 | 4.3 | 4.9 | 2.8 | top, guide |  |
| 17 | Signet of Darkhallow (278981) | 1.5 |  |  |  | 1.5 | 4.8 | 1.6 | 1.4 | 1.1 | top |  |
| 18 | Ring of Root and Star (278506) | 4.3 |  |  |  | 4.3 | 4.4 | 4.3 | 4.8 | 3.0 | top |  |
| 19 | Venomvessel Ring (280015) | 1.7 |  |  |  | 1.7 | 4.7 | 1.8 | 1.6 | 1.4 | top |  |
| 20 | Tarnished Elven Ring (18500) | 1.8 |  |  |  | 1.8 | 4.6 | 1.9 | 1.4 | 0.9 | top |  |
| 21 | Basaltus' Seal (278269) | 4.3 |  |  |  | 4.3 | 4.5 | 4.3 | 4.6 | 3.0 | top |  |
| 22 | Blackstone Ring (17713) | 1.5 |  |  |  | 1.5 | 4.5 | 1.5 | 1.4 | 1.3 | top |  |
| 23 | Band of the Steadfast Hero (22331) | 4.0 |  |  |  | 4.0 | 4.2 | 4.0 | 4.4 | 2.7 | top, guide |  |
| 24 | Myrmidon's Signet (2246) | 4.3 |  |  |  | 4.3 | 4.3 | 4.3 | 3.9 | 3.1 | top |  |
| 25 | Initiate's Signet of Vigilance (275971) | 3.7 |  |  |  | 3.7 | 3.7 | 3.6 | 4.3 | 2.3 | top |  |
| 26 | Drakeclaw Band of the Monkey (10795, suffix 610) | 4.0 |  |  |  | 4.0 | 3.9 | 4.1 | 3.9 | 2.4 | top |  |
| 26 | Drakeclaw Band of the Monkey (10795, suffix 609) | 4.1 |  |  |  | 4.1 | 3.9 | 4.1 | 3.9 | 2.4 | top |  |
| 28 | Innervating Band (18701) | 3.9 |  |  |  | 3.9 | 3.5 | 3.9 | 3.1 | 2.2 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 3.7 |  |  |  | 3.7 | 3.8 | 3.7 | 3.9 | 2.6 | top |  |
| 30 | Purified Loop (278927) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 3.8 | 2.3 | top |  |
| 31 | Protector's Band (19514) | 3.7 |  |  |  | 3.7 | 3.8 | 3.7 | 3.2 | 2.4 | top |  |
| 32 | Ring of Demonic Potency (18315) | 3.3 |  |  |  | 3.3 | 3.4 | 3.3 | 3.7 | 2.1 | top, guide |  |
| 33 | Band of Flesh (13373) | 3.6 |  |  |  | 3.6 | 3.5 | 3.6 | 3.3 | 2.7 | top, guide |  |
| 34 | Band of the Better Half (284716) | 3.2 |  |  |  | 3.2 | 3.6 | 3.1 | 3.4 | 2.5 | top |  |
| 35 | Nighthunt Signet (278547) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 3.0 | 2.3 | top |  |
| 37 | Naglering (11669) | 3.4 | -0.1 |  |  | 3.2 | 3.2 | 3.2 | 3.5 | 2.2 | top, guide |  |
| 39 | Ring of Binding (18813) | 2.7 |  |  |  | 2.7 | 3.1 | 2.7 | 3.4 | 1.9 | top |  |
| 41 | Ouroboros Ring (260216) | 3.3 |  |  |  | 3.3 | 3.2 | 3.3 | 3.1 | 2.7 | top, guide |  |
| 62 | Ring of Protection (15855) | 2.8 |  |  |  | 2.8 | 2.6 | 2.8 | 2.6 | 2.2 | guide |  |
| 136 | The Postmaster's Seal (13392) | 0.9 |  |  | 0.0 | 0.9 | 0.8 | 0.9 | 0.8 | 0.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 156 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cannonball Runner (13382) | 0.0 | 5.2 |  |  | 5.2 | 6.7 | 5.3 | 5.2 | 5.2 | top, guide |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | top, guide |  |
| 3 | Seed of Eternity (278208) | 4.1 |  |  |  | 4.1 | 4.2 | 4.1 | 4.8 | 2.5 | top, current | yes |
| 4 | Everlook Pathcarver (274759) | 0.2 | 4.0 |  |  | 4.3 | 4.5 | 4.3 | 4.3 | 4.3 | top |  |
| 5 | Defender's Grip Stabilizer (272440) | 3.4 |  |  |  | 3.4 | 3.8 | 3.5 | 4.4 | 1.8 | top, guide |  |
| 6 | The Lion Horn of Stormwind (14557) | 2.1 | 1.5 |  |  | 3.6 | 3.8 | 3.6 | 4.2 | 2.6 | top, guide |  |
| 7 | Thunderbrew's Boot Flask (744) | -0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top, current | yes |
| 8 | Infernal Lasso (219345) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | top |  |
| 9 | Everlook Delivery Bot (274760) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | 3.7 | 3.7 | top |  |
| 10 | Prism of Duality (278304) | 0.1 |  |  |  | 0.1 | 3.5 | 0.2 | 0.1 | 0.1 | top |  |
| 11 | Blackhand's Breadth (13965) | 0.8 | 2.4 |  |  | 3.2 | 3.5 | 3.3 | 3.2 | 3.2 | top |  |
| 12 | Arena Grand Master (19024) | 1.2 | 2.0 |  |  | 3.2 | 3.1 | 3.2 | 3.3 | 2.5 | top |  |
| 13 | Left Tusk of Umbrinoth (278990) | 0.1 |  |  |  | 0.1 | 3.2 | 0.1 | 0.1 | 0.1 | top |  |
| 14 | The Hanging Thread (278939) | 2.9 |  |  |  | 2.9 | 3.1 | 2.8 | 2.8 | 2.8 | top |  |
| 15 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 3.1 | 0.2 | 0.1 | 0.2 | top |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | top |  |
| 17 | Talisman of Arathor (20071) | 1.8 | 1.2 |  |  | 3.0 | 2.7 | 3.0 | 2.8 | 2.6 | top |  |
| 18 | Vigilance Charm (18370) | 0.6 | 2.1 |  |  | 2.6 | 2.9 | 2.6 | 2.6 | 2.6 | top, guide |  |
| 19 | Adaptive Combat Assistant (272437) | 0.7 | 2.0 |  |  | 2.6 | 2.6 | 2.6 | 2.9 | 2.3 | top, guide |  |
| 20 | Stormpike Insignia Rank 6 (17904) | 2.4 |  |  |  | 2.4 | 2.2 | 2.4 | 2.7 | 1.1 | top, unvalued: unmodelled use |  |
| 21 | Onyxia Blood Talisman (18406) | 2.1 |  |  |  | 2.1 | 2.4 | 2.1 | 2.7 | 1.1 | top |  |
| 22 | Flamebreak Talisman (280071) | 0.0 | 2.6 |  |  | 2.6 | 2.7 | 2.6 | 2.7 | 2.7 | top |  |
| 23 | Cleansed Vilebranch Medallion (270275) | 0.4 |  |  |  | 0.4 | 2.6 | 0.5 | 0.4 | 0.4 | top, guide |  |
| 24 | Darkmoon Card: Heroism (19287) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top |  |
| 25 | Talisman of Arathor (21117) | 1.5 | 0.9 |  |  | 2.4 | 2.2 | 2.4 | 2.3 | 2.1 | top |  |
| 26 | Golden Banana (270226) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top |  |
| 31 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | top, guide |  |
| 33 | Mark of Tyranny (13966) | 1.2 | 0.5 |  |  | 1.7 | 1.6 | 1.6 | 1.8 | 1.0 | guide |  |
| 34 | Highborne Research Tablet (260205) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | guide |  |
| 36 | Heart of Wyrmthalak (22321) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | guide |  |
| 37 | Force of Will (11810) | 1.0 | 0.3 |  |  | 1.3 | 1.4 | 1.3 | 1.6 | 0.8 | guide |  |
| 41 | Smoking Heart of the Mountain (11811) | 0.4 | 0.9 |  |  | 1.3 | 1.4 | 1.3 | 1.3 | 1.4 | guide |  |
| 44 | Stormpike Insignia Rank 3 (17901) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | 1.4 | 0.6 | unvalued: unmodelled use |  |
| 45 | Stormpike Insignia Rank 4 (17902) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | 1.4 | 0.6 | unvalued: unmodelled use |  |
| 46 | Stormpike Insignia Rank 5 (17903) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | 1.4 | 0.6 | unvalued: unmodelled use |  |
| 52 | Ultra-Flash Shadow Reflector (18639) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | 0.9 | 1.2 | unvalued: unmodelled use |  |
| 61 | Hand of Justice (11815) | 0.3 | 0.3 |  |  | 0.6 | 0.8 | 0.6 | 0.6 | 0.6 | guide |  |
| 63 | Heart of the Scale (13164) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | guide |  |
| 64 | Mark of the Chosen (17774) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | guide |  |
| 70 | Bolt's Charged Eyeball (280032) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | guide |  |
| 79 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.3 | 0.1 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 93 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 118 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (74 of 915 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 1.7 | 16.5 |  |  | 18.2 | 18.6 | 18.2 | 18.0 | 17.7 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 10.6 |  |  |  | 10.6 | 10.8 | 10.6 | 10.8 | 7.5 | top, top two-hand, current | yes |
| 3 | Drazhuul, Harvester of Empires (278678) | 3.9 |  |  |  | 3.9 | 9.0 | 4.0 | 3.7 | 3.3 | top, top two-hand |  |
| 4 | Beastslayer's Trident (279910) | 4.5 |  |  |  | 4.5 | 8.8 | 4.6 | 3.4 | 2.2 | top, top two-hand |  |
| 5 | Ancient Verdict (278991) | 7.6 |  |  |  | 7.6 | 8.1 | 7.6 | 7.8 | 5.7 | top, top two-hand |  |
| 6 | Sorlandris, Branch of a Thousand Shapes (278477) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | 6.7 | 5.1 | top, top two-hand |  |
| 7 | Unyielding Maul (18531) | 7.4 |  |  |  | 7.4 | 7.4 | 7.4 | 7.9 | 5.1 | top, top two-hand, guide |  |
| 8 | Legionite Glaive (250619) | 4.2 |  |  |  | 4.2 | 7.6 | 4.2 | 3.5 | 2.7 | top, top two-hand |  |
| 9 | Impervious Giant (11921) | 4.2 |  |  |  | 4.2 | 7.2 | 4.4 | 4.0 | 3.6 | top, top two-hand, guide |  |
| 10 | Ice Barbed Spear (19106) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | 6.1 | 4.7 | top, top two-hand |  |
| 11 | Worldspine Maul (278427) | 6.8 |  |  |  | 6.8 | 7.2 | 6.8 | 6.5 | 5.7 | top, top two-hand |  |
| 12 | Strataspike (278614) | 7.1 |  |  |  | 7.1 | 6.8 | 7.2 | 5.9 | 4.4 | top, top two-hand |  |
| 13 | Thorium Poleaxe (250615) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | 5.3 | 3.8 | top, top two-hand |  |
| 14 | Tuskblade Halberd (280059) | 6.2 |  |  |  | 6.2 | 5.7 | 6.2 | 6.0 | 3.8 | top, top two-hand, guide |  |
| 15 | Bear Poking Stick (274419) | 6.1 |  |  |  | 6.1 | 6.0 | 6.1 | 5.0 | 3.6 | top |  |
| 16 | The Unstoppable Force (19323) | 5.1 |  |  |  | 5.1 | 6.0 | 5.3 | 5.0 | 4.5 | top, guide: unmodelled chance on hit |  |
| 17 | Enchanted Battlehammer (12776) | 0.2 |  |  |  | 0.2 | 6.0 | 0.3 | 0.2 | 0.2 | top |  |
| 18 | Soulrip Staff (278229) | 5.7 |  |  |  | 5.7 | 5.9 | 5.9 | 5.5 | 4.8 | top, top two-hand |  |
| 19 | Greenhammer (279261) | 3.2 |  |  |  | 3.2 | 5.8 | 3.3 | 2.7 | 2.1 | top one-hand, top, guide |  |
| 20 | Abysswalker Greathammer (280206) | 5.2 | 0.2 |  |  | 5.4 | 5.7 | 5.4 | 5.1 | 4.5 | top, top two-hand |  |
| 21 | Fierce Mauler of the Champion (15266, suffix 990575) | 5.2 |  |  |  | 5.2 | 5.3 | 5.2 | 5.4 | 3.7 | top |  |
| 21 | Fierce Mauler of the Monkey (15266, suffix 635) | 5.7 |  |  |  | 5.7 | 5.2 | 5.7 | 4.8 | 3.5 | top |  |
| 22 | Brutehammer of the Champion (15267, suffix 990575) | 5.2 |  |  |  | 5.2 | 5.3 | 5.2 | 5.4 | 3.7 | top |  |
| 22 | Brutehammer of the Monkey (15267, suffix 635) | 5.7 |  |  |  | 5.7 | 5.2 | 5.7 | 4.8 | 3.5 | top |  |
| 24 | Headspike (10799) | 5.4 |  |  |  | 5.4 | 5.7 | 5.4 | 5.7 | 3.8 | top, top two-hand |  |
| 25 | Ironbark Staff (20069) | 5.4 |  |  |  | 5.4 | 5.7 | 5.6 | 5.2 | 4.6 | top, top two-hand |  |
| 26 | Painbringer of the Champion (15265, suffix 990546) | 4.5 |  |  |  | 4.5 | 4.7 | 4.5 | 4.7 | 3.3 | top |  |
| 26 | Painbringer of the Monkey (15265, suffix 632) | 5.4 |  |  |  | 5.4 | 4.9 | 5.4 | 4.5 | 3.3 | top |  |
| 27 | Magus Long Staff of the Monkey (15276, suffix 632) | 5.4 |  |  |  | 5.4 | 4.9 | 5.4 | 4.5 | 3.3 | top |  |
| 28 | Solstice Staff of the Monkey (15278, suffix 632) | 5.4 |  |  |  | 5.4 | 4.9 | 5.4 | 4.5 | 3.3 | top |  |
| 29 | Hammer of Thundering Hooves (280018) | 4.6 |  |  |  | 4.6 | 5.4 | 4.7 | 4.5 | 4.0 | top |  |
| 33 | Backbreaker of the Champion (15264, suffix 990516) | 4.4 |  |  |  | 4.4 | 4.6 | 4.4 | 4.6 | 3.2 | top |  |
| 35 | Secare'alas, Edge of Shattering Skies (278461) | 1.3 | 0.2 |  |  | 1.4 | 5.1 | 1.5 | 1.4 | 1.2 | top one-hand |  |
| 36 | Gallowsbough (278664) | 4.7 |  |  |  | 4.7 | 4.8 | 4.9 | 4.5 | 3.9 | top |  |
| 39 | Headmaster's Charge (13937) | 4.5 | 0.2 |  |  | 4.7 | 4.1 | 4.7 | 4.4 | 3.7 | top |  |
| 44 | Dream's Divide (279513) | 1.7 |  |  |  | 1.7 | 4.4 | 1.8 | 1.6 | 1.4 | top one-hand |  |
| 46 | Shadowblade (2163) | 0.9 | 0.6 |  |  | 1.5 | 4.4 | 1.6 | 1.3 | 1.1 | top one-hand |  |
| 48 | Mastersmith's Hammer (18048) | 1.6 |  |  |  | 1.6 | 4.3 | 1.6 | 1.4 | 1.2 | top one-hand |  |
| 53 | Bandalar's Grasp (278209) | 1.0 |  |  |  | 1.0 | 4.0 | 1.0 | 0.9 | 0.8 | top one-hand |  |
| 58 | Stormwraith's Talon (278220) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | 3.6 | 2.5 | top one-hand |  |
| 61 | Flame Wrath (11809) | 3.1 | 0.2 |  |  | 3.3 | 3.3 | 3.3 | 3.2 | 2.7 | guide |  |
| 64 | Edge of Obsession (278670) | 3.2 |  |  |  | 3.2 | 3.0 | 3.3 | 2.6 | 1.8 | top one-hand |  |
| 66 | Scarlet Kris (5267) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top one-hand |  |
| 67 | Swiftstrike Cudgel (11964) | 0.9 |  |  |  | 0.9 | 3.1 | 1.0 | 0.7 | 0.5 | top one-hand |  |
| 72 | Spire of the Stoneshaper (12532) | 3.0 |  |  |  | 3.0 | 2.6 | 3.0 | 2.8 | 2.3 | unvalued: unmodelled use |  |
| 76 | Sentinel's Blade (19546) | 2.9 |  |  |  | 2.9 | 2.7 | 2.9 | 2.3 | 1.6 | top one-hand |  |
| 77 | Bagh Nakh (250618) | 2.9 |  |  |  | 2.9 | 2.7 | 2.9 | 2.3 | 1.6 | top one-hand |  |
| 78 | Might of Hakkar (10838) | 1.7 |  |  |  | 1.7 | 2.9 | 1.7 | 1.6 | 1.3 | top one-hand |  |
| 81 | Tunnelweb Pincer (280085) | 2.7 |  |  |  | 2.7 | 2.6 | 2.7 | 2.3 | 1.8 | top one-hand |  |
| 83 | Hurley's Tankard (18044) | 2.6 |  |  |  | 2.6 | 2.4 | 2.6 | 2.3 | 1.8 | top one-hand |  |
| 84 | Deceit (228162) | 2.5 |  |  |  | 2.5 | 2.3 | 2.5 | 2.6 | 1.6 | top one-hand |  |
| 85 | Sentinel's Blade (19547) | 2.6 |  |  |  | 2.6 | 2.4 | 2.6 | 2.1 | 1.4 | top one-hand |  |
| 86 | Dire Nail of the Monkey (10828, suffix 603) | 2.6 |  |  |  | 2.6 | 2.4 | 2.6 | 2.2 | 1.7 | top one-hand |  |
| 89 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 2.4 |  |  |  | 2.4 | 2.5 | 2.4 | 2.5 | 1.7 | top one-hand |  |
| 90 | Timeworn Mace (18376) | 2.5 |  |  |  | 2.5 | 2.5 | 2.5 | 2.4 | 2.0 | top one-hand |  |
| 93 | Sageclaw (20070) | 2.2 |  |  |  | 2.2 | 2.4 | 2.3 | 2.2 | 1.9 | top one-hand |  |
| 100 | Hammer of the Vesper (18683) | 2.2 |  |  |  | 2.2 | 2.3 | 2.2 | 2.1 | 1.8 | top one-hand |  |
| 104 | Willey's Back Scratcher (22404) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | 2.1 | 1.8 | top one-hand |  |
| 132 | Fist of Stone (17733) | 1.6 |  |  |  | 1.6 | 1.4 | 1.6 | 1.5 | 1.3 | unvalued: unmodelled chance on hit |  |
| 138 | Enchanted Azsharite Felbane Staff (10698) | 1.0 |  |  |  | 1.0 | 1.6 | 1.0 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 155 | Hammer of the Titans (12796) | 0.8 |  |  |  | 0.8 | 1.3 | 0.8 | 0.8 | 0.8 | unvalued: unmodelled chance on hit |  |
| 193 | Enchanted Azsharite Felbane Dagger (10697) | 0.5 |  |  |  | 0.5 | 0.7 | 0.5 | 0.5 | 0.4 | unvalued: unmodelled use |  |
| 199 | Fist of the Damned (10804) | 0.5 |  |  |  | 0.5 | 0.6 | 0.5 | 0.7 | 0.3 | unvalued: unmodelled chance on hit |  |
| 207 | Eskhandar's Right Claw (18203) | 0.0 | 0.3 |  | 0.2 | 0.5 | 0.5 | 0.5 | 0.5 | 0.5 | set partner |  |
| 211 | Fist of Stone (17943) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | 0.4 | 0.3 | unvalued: unmodelled chance on hit |  |
| 224 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 228 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 229 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 234 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 235 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 237 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 3.5 |  |  |  | 3.5 | 3.2 | 3.5 | 2.9 | 2.1 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 3.5 |  |  |  | 3.5 | 3.2 | 3.5 | 2.9 | 2.1 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 3.5 |  |  |  | 3.5 | 3.2 | 3.5 | 2.9 | 2.1 | top |  |
| 4 | Skull of Burning Shadows (13524) | 0.4 |  |  |  | 0.4 | 3.4 | 0.5 | 0.5 | 0.7 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 3.2 |  |  |  | 3.2 | 2.9 | 3.2 | 2.6 | 1.9 | top |  |
| 9 | Tome of Knowledge (13385) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 2.6 | 2.0 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 2.4 | 1.7 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 2.4 | 1.7 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 2.4 | 1.7 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 2.4 | 1.7 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 2.4 | 1.7 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 2.9 |  |  |  | 2.9 | 2.6 | 2.9 | 2.4 | 1.7 | top |  |
| 16 | Scepter of Interminable Focus (22329) | 0.8 |  |  |  | 0.8 | 2.6 | 0.9 | 0.8 | 0.8 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 2.5 |  |  |  | 2.5 | 2.3 | 2.5 | 2.1 | 1.6 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 2.5 |  |  |  | 2.5 | 2.3 | 2.5 | 2.1 | 1.6 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 2.5 |  |  |  | 2.5 | 2.3 | 2.5 | 2.1 | 1.6 | top |  |
| 20 | Insurgent's Manifesto (271932) | 2.5 |  |  |  | 2.5 | 2.2 | 2.5 | 2.4 | 2.0 | top |  |
| 21 | Cloud Stone (17737) | 0.1 |  |  |  | 0.1 | 2.5 | 0.2 | 0.1 | 0.1 | top |  |
| 22 | Despair's End (278405) | 2.2 |  |  |  | 2.2 | 2.0 | 2.2 | 2.1 | 1.7 | top |  |
| 23 | Brightly Glowing Stone (18523) | 2.1 |  |  |  | 2.1 | 1.8 | 2.1 | 1.9 | 1.6 | top |  |
| 24 | Insurgent's Manifesto (271933) | 2.1 |  |  |  | 2.1 | 1.8 | 2.1 | 1.9 | 1.6 | top |  |
| 29 | Furbolg Medicine Pouch (16768) | 1.5 |  |  |  | 1.5 | 1.3 | 1.5 | 1.4 | 1.2 | unvalued: unmodelled use |  |
| 56 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -2.5 |  |  |  | -2.5 | -2.3 | -2.5 | -1.9 | -1.2 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | top, current | yes |
| 2 | Enraged Idol (272428) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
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

