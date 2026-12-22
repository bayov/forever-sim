# Shortlist: druid_bear_max_threat

Made 2026-12-21 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1cff879275afc5cedb46`, in 39m3s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.4% (below 8% hit), Defense 408.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 408.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 4.6155, Hit 4.0931, Expertise 3.5650, MeleeHaste 2.2887, Crit 1.6877, Defense 0.6341
- below 8% hit: Dodge 5.4947, Expertise 5.3401, Hit 5.1767, Crit 1.8959, MeleeHaste 1.3778, Defense 0.7076
- above 8% hit: Dodge 3.5533, Crit 1.7020, Expertise 0.8724, Defense 0.5195, Agility 0.4333, MeleeHaste -0.1968
- below 440 Defense: Dodge 3.4943, Expertise 3.4604, Hit 2.6272, MeleeHaste 1.3339, Crit 1.1987, Defense 0.7975
- above 440 Defense: Expertise 4.2913, Hit 3.4903, Dodge 2.1341, Crit 1.2329, MeleeHaste 1.1386, Defense 0.3992

## head (38 of 1250 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 35.3 |  |  |  | 35.3 | 37.1 | 29.3 | 29.5 | 30.4 | top |  |
| 2 | Mask of Festering Madness (278237) | 35.3 |  |  |  | 35.3 | 35.7 | 26.5 | 26.8 | 27.9 | top |  |
| 3 | Grovekeeper Headdress (280986) | 32.9 |  |  | 1.3 | 34.2 | 34.8 | 28.7 | 32.4 | 27.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Roostkeeper's Visage (278273) | 33.4 |  |  |  | 33.4 | 34.4 | 26.0 | 32.1 | 29.9 | top, current | yes |
| 5 | Mask of the Dreadmother (278936) | 34.3 |  |  |  | 34.3 | 33.9 | 29.2 | 30.9 | 27.7 | top |  |
| 6 | Outlaw's Collar (279253) | 32.0 |  |  |  | 32.0 | 30.7 | 27.7 | 24.6 | 25.4 | top, guide |  |
| 7 | Feralheart Faceguard (226801) | 29.5 |  |  | 0.6 | 30.1 | 28.9 | 25.5 | 25.8 | 25.3 | top, guide |  |
| 8 | Grovekeeper Antlers (280992) | 27.3 |  |  | 2.3 | 29.6 | 29.1 | 26.5 | 25.0 | 25.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Warbear Helm (252485) | 28.3 |  |  |  | 28.3 | 26.9 | 23.9 | 22.7 | 23.7 | top, guide |  |
| 10 | Mask of the Unforgiven (13404) | 26.2 |  |  |  | 26.2 | 28.0 | 15.6 | 22.4 | 22.4 | top, guide |  |
| 11 | Feralheart Cap (226792) | 26.2 |  |  | 0.6 | 26.8 | 26.5 | 24.0 | 21.8 | 22.2 | top |  |
| 12 | Shadowcraft Cap (16707) | 25.3 |  |  | 0.9 | 26.3 | 25.3 | 22.9 | 20.8 | 21.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Grovekeeper Cowl (280998) | 22.6 |  |  | 3.5 | 26.0 | 25.9 | 19.5 | 22.3 | 24.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Starsong Circlet (278457) | 25.8 |  |  |  | 25.8 | 25.9 | 15.1 | 20.8 | 22.9 | top |  |
| 15 | Ghostshroud (11925) | 25.0 |  |  |  | 25.0 | 24.0 | 21.5 | 19.6 | 19.9 | top |  |
| 16 | Shapeshifter's Helm (270117) | 24.8 |  |  |  | 24.8 | 24.8 | 21.8 | 21.6 | 19.0 | top |  |
| 17 | Felhide Cap (18325) | 24.7 |  |  |  | 24.7 | 23.9 | 21.0 | 18.8 | 19.2 | top |  |
| 18 | Tattered Leather Hood (18698) | 24.6 |  |  |  | 24.6 | 24.3 | 17.3 | 19.0 | 20.7 | top, guide |  |
| 19 | Bone Ring Helm (14539) | 23.5 |  |  |  | 23.5 | 22.2 | 19.6 | 20.5 | 20.0 | top, guide |  |
| 20 | Supreme Crown of Agility (15439, suffix 370) | 22.2 |  |  |  | 22.2 | 22.3 | 20.4 | 17.2 | 16.5 | top |  |
| 20 | Supreme Crown of the Champion (15439, suffix 990575) | 19.6 |  |  |  | 19.6 | 18.9 | 16.5 | 18.7 | 17.1 | top |  |
| 20 | Supreme Crown of the Monkey (15439, suffix 638) | 23.2 |  |  |  | 23.2 | 22.3 | 20.2 | 18.1 | 18.4 | top |  |
| 21 | Adventurer's Bandana of Agility (10261, suffix 370) | 22.1 |  |  |  | 22.1 | 22.1 | 20.2 | 17.0 | 16.3 | top |  |
| 22 | Mighty Helmet of Agility (10150, suffix 369) | 21.6 |  |  |  | 21.6 | 21.6 | 19.7 | 16.7 | 16.0 | top |  |
| 23 | Grand Crown of Agility (15193, suffix 369) | 21.6 |  |  |  | 21.6 | 21.6 | 19.7 | 16.7 | 16.0 | top |  |
| 24 | Nightshade Helmet of Agility (10226, suffix 369) | 21.4 |  |  |  | 21.4 | 21.5 | 19.6 | 16.5 | 15.9 | top |  |
| 26 | Eye of Rend (12587) | 20.7 |  |  |  | 20.7 | 20.7 | 16.4 | 17.6 | 18.8 | top |  |
| 35 | Defias Enforcer's Mask (287019) | 19.2 |  |  |  | 19.2 | 19.9 | 14.0 | 17.2 | 18.8 | guide: set not in the sim |  |
| 36 | Stormrage Cover (16900) | 19.5 |  |  |  | 19.5 | 17.8 | 16.6 | 16.9 | 18.1 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Grovekeeper Cover (280977) | 17.6 |  |  | 0.0 | 17.6 | 16.5 | 15.4 | 15.6 | 16.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Feralheart Headdress (226786) | 16.3 |  |  | 0.6 | 16.9 | 16.2 | 15.1 | 14.9 | 15.7 | set partner |  |
| 50 | Feralheart Cowl (226773) | 16.1 |  |  | 0.6 | 16.7 | 16.2 | 15.0 | 14.8 | 15.5 | set partner |  |
| 58 | Wildheart Cowl (16720) | 13.0 |  |  | 1.0 | 14.0 | 13.5 | 12.7 | 13.0 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 9.1 |  |  | 0.6 | 9.6 | 9.0 | 8.4 | 8.3 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Crown (16693) | 8.4 |  |  | 0.6 | 9.0 | 8.5 | 8.0 | 7.8 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Crown (16686) | 7.6 |  |  | 0.6 | 8.2 | 7.9 | 7.5 | 7.3 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 4.2 |  |  |  | 4.2 | 4.1 | 3.9 | 4.2 | 4.2 | unvalued: set not in the sim |  |
| 132 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 15.3 |  |  |  | 15.3 | 16.7 | 7.4 | 9.9 | 11.4 | top, current | yes |
| 2 | Locket of Forbidden Love (279498) | 13.7 |  |  |  | 13.7 | 15.4 | 9.7 | 10.2 | 11.2 | top |  |
| 3 | Oath of Elune (278538) | 13.8 |  |  |  | 13.8 | 14.4 | 10.5 | 11.9 | 9.2 | top |  |
| 4 | Great Bear's Mark (278323) | 12.6 |  |  |  | 12.6 | 14.3 | 7.9 | 11.9 | 11.4 | top |  |
| 5 | Gorget of Remorse (278475) | 11.9 |  |  |  | 11.9 | 14.1 | 5.6 | 9.8 | 11.7 | top |  |
| 6 | Skywarden Pendant (278298) | 12.8 |  |  |  | 12.8 | 13.9 | 7.7 | 8.3 | 9.0 | top |  |
| 7 | Talisman of Evasion (13177) | 12.2 |  |  |  | 12.2 | 13.7 | 10.1 | 10.7 | 6.7 | top, guide |  |
| 8 | Amulet of the Darkmoon (19491) | 13.0 |  |  |  | 13.0 | 13.1 | 11.3 | 8.8 | 8.7 | top, guide |  |
| 9 | Horn of Ve'han (275736) | 11.3 |  |  |  | 11.3 | 12.6 | 4.6 | 9.3 | 8.8 | top, guide |  |
| 10 | Onyxia Tooth Pendant (18404) | 11.4 |  |  |  | 11.4 | 12.4 | 6.2 | 7.5 | 8.5 | top |  |
| 11 | Evil Eye Pendant (18381) | 11.6 |  |  |  | 11.6 | 12.3 | 10.1 | 10.1 | 6.9 | top, guide |  |
| 12 | Pendant of Celerity (22340) | 8.9 |  |  |  | 8.9 | 10.1 | 4.4 | 5.6 | 6.2 | top |  |
| 13 | Verek's Collar (11755) | 9.2 |  |  |  | 9.2 | 10.1 | 7.1 | 7.9 | 5.7 | top |  |
| 14 | Sentinel's Medallion (19538) | 9.9 |  |  |  | 9.9 | 9.7 | 8.4 | 6.4 | 6.4 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1773) | 8.9 |  |  |  | 8.9 | 9.9 | 7.5 | 6.2 | 4.6 | top |  |
| 16 | Jungle Necklace of Eluding (12046, suffix 1769) | 8.4 |  |  |  | 8.4 | 9.4 | 7.0 | 5.9 | 4.3 | top |  |
| 17 | Medallion of Grand Marshal Morris (13091) | 8.3 |  |  |  | 8.3 | 8.7 | 6.6 | 9.3 | 5.6 | top, guide |  |
| 18 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 8.0 |  |  |  | 8.0 | 8.9 | 6.6 | 5.6 | 4.0 | top |  |
| 19 | Swamp Pendant of Eluding (12045, suffix 1766) | 8.0 |  |  |  | 8.0 | 8.9 | 6.6 | 5.6 | 4.0 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 8.8 |  |  |  | 8.8 | 8.5 | 7.2 | 6.2 | 6.5 | top |  |
| 22 | Star of Mystaria (12103) | 7.3 |  |  |  | 7.3 | 8.4 | 1.5 | 4.7 | 6.2 | top |  |
| 23 | Beads of Ogre Might (22150) | 7.4 |  |  |  | 7.4 | 8.4 | 2.6 | 5.3 | 6.4 | top, guide |  |
| 24 | Everstaring Abomination Eye (284097) | 7.7 |  |  |  | 7.7 | 8.2 | 2.6 | 5.1 | 6.5 | top |  |
| 26 | Vermilion Necklace of Agility (12027, suffix 267) | 7.2 |  |  |  | 7.2 | 7.4 | 6.5 | 4.5 | 4.1 | top |  |
| 28 | Granite Necklace of Agility (12036, suffix 267) | 7.2 |  |  |  | 7.2 | 7.4 | 6.5 | 4.5 | 4.1 | top |  |
| 29 | Sentinel's Medallion (19539) | 8.0 |  |  |  | 8.0 | 7.8 | 6.8 | 5.1 | 5.1 | top |  |
| 30 | Sunprism Pendant (20649) | 7.7 |  |  |  | 7.7 | 7.5 | 6.6 | 4.9 | 4.9 | top |  |
| 34 | Eskhandar's Collar (18205) | 6.3 |  |  | 0.9 | 7.2 | 7.1 | 6.1 | 5.6 | 6.1 | top |  |
| 36 | Mark of Captivity (287024) | 7.1 |  |  |  | 7.1 | 7.1 | 5.5 | 6.9 | 5.4 | top |  |
| 71 | Lei of Lilies (1315) | 2.8 |  |  |  | 2.8 | 2.3 | 1.9 | 1.9 | 2.3 | unvalued: unmodelled use |  |

## shoulder (36 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 29.8 |  |  | 1.3 | 31.0 | 30.6 | 26.7 | 28.0 | 25.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 30.2 |  |  |  | 30.2 | 29.9 | 25.6 | 27.8 | 24.1 | top |  |
| 3 | Highlander's Leather Shoulders (20059) | 26.7 |  |  | 1.6 | 28.3 | 27.4 | 24.9 | 23.2 | 23.6 | top |  |
| 4 | Theramore Pauldrons (271955) | 27.9 |  |  |  | 27.9 | 27.5 | 25.0 | 21.4 | 21.3 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 27.2 |  |  |  | 27.2 | 27.5 | 20.4 | 21.0 | 22.2 | top |  |
| 6 | Grovekeeper Spaulders (273898) | 25.3 |  |  | 1.3 | 26.6 | 26.2 | 22.8 | 24.3 | 22.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Twin Fang Mantle (278660) | 25.8 |  |  |  | 25.8 | 25.9 | 21.1 | 21.1 | 21.9 | top |  |
| 8 | Grovekeeper Mantle (280993) | 23.3 |  |  | 2.3 | 25.6 | 25.0 | 22.8 | 21.9 | 22.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 23.8 |  |  | 1.1 | 24.9 | 24.0 | 22.0 | 20.9 | 21.6 | top |  |
| 10 | Feralheart Pauldrons (226798) | 23.4 |  |  | 0.6 | 24.0 | 23.4 | 20.6 | 21.5 | 20.2 | top, guide |  |
| 11 | Shadowcraft Spaulders (16708) | 22.4 |  |  | 0.9 | 23.3 | 23.1 | 20.1 | 18.2 | 18.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Wyrmtongue Shoulders (13358) | 22.6 |  |  |  | 22.6 | 22.1 | 20.2 | 17.6 | 17.4 | top |  |
| 13 | Grovekeeper Mantle (273890) | 20.0 |  |  | 2.3 | 22.3 | 21.7 | 19.9 | 19.2 | 19.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Spaulders of the Unseen (13116) | 21.1 |  |  |  | 21.1 | 20.8 | 19.0 | 16.5 | 16.3 | top |  |
| 15 | Golden Mantle of the Dawn (19058) | 21.1 |  |  |  | 21.1 | 20.2 | 18.1 | 17.2 | 17.8 | top |  |
| 16 | Auroral Epaulets (278607) | 18.7 |  |  |  | 18.7 | 20.9 | 9.6 | 15.6 | 17.4 | top |  |
| 17 | Death's Clutch (14503) | 20.0 |  |  |  | 20.0 | 20.3 | 15.7 | 16.4 | 17.1 | top |  |
| 18 | Truestrike Shoulders (12927) | 18.9 |  |  |  | 18.9 | 20.0 | 11.3 | 15.7 | 17.5 | top, guide |  |
| 19 | Feralheart Epaulets (226790) | 19.0 |  |  | 0.6 | 19.6 | 19.3 | 17.7 | 16.5 | 16.8 | top |  |
| 20 | Grovekeeper Shoulderpads (280999) | 16.1 |  |  | 3.5 | 19.6 | 18.0 | 16.8 | 17.7 | 18.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Dark Warder's Pauldrons (22241) | 19.6 |  |  |  | 19.6 | 19.4 | 17.5 | 15.9 | 15.7 | top |  |
| 22 | Stormshroud Shoulders (15058) | 18.1 |  |  | 0.4 | 18.6 | 18.7 | 15.9 | 15.7 | 15.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 23 | Atal'ai Spaulders of Agility (10783, suffix 362) | 18.4 |  |  |  | 18.4 | 18.2 | 16.8 | 14.6 | 14.2 | top |  |
| 23 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 18.7 |  |  |  | 18.7 | 17.7 | 16.3 | 14.9 | 15.3 | guide |  |
| 25 | Adventurer's Shoulders of Agility (10263, suffix 363) | 18.1 |  |  |  | 18.1 | 18.1 | 16.6 | 14.3 | 13.8 | top |  |
| 30 | Grovekeeper Shoulderpads (273886) | 14.3 |  |  | 3.5 | 17.7 | 16.2 | 15.2 | 16.0 | 16.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 33 | Feralheart Spaulders (226778) | 16.4 |  |  | 0.6 | 17.0 | 17.5 | 11.6 | 14.5 | 15.9 | set partner |  |
| 47 | Grovekeeper Pauldrons (280976) | 15.2 |  |  | 0.0 | 15.2 | 14.3 | 13.4 | 13.7 | 14.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Defias Enforcer's Shoulderpads (276741) | 13.8 |  |  |  | 13.8 | 13.2 | 12.0 | 12.3 | 12.8 | unvalued: set not in the sim |  |
| 55 | Grovekeeper Pauldrons (273894) | 13.3 |  |  | 0.0 | 13.3 | 12.5 | 11.7 | 12.0 | 12.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Feralheart Mantle (226785) | 12.5 |  |  | 0.6 | 13.1 | 12.3 | 11.7 | 11.9 | 12.6 | set partner |  |
| 61 | Wildheart Spaulders (16718) | 11.1 |  |  | 1.0 | 12.1 | 11.5 | 11.0 | 11.2 | 11.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mantle (16701) | 8.3 |  |  | 0.6 | 8.8 | 8.2 | 7.6 | 7.6 | 8.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Mantle (16689) | 6.0 |  |  | 0.6 | 6.6 | 6.4 | 6.1 | 6.0 | 6.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Mantle (16695) | 5.4 |  |  | 0.6 | 6.0 | 5.9 | 5.7 | 5.6 | 5.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 3.9 |  |  |  | 3.9 | 3.7 | 3.6 | 3.8 | 3.9 | unvalued: set not in the sim |  |

## back (28 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 20.1 |  |  |  | 20.1 | 21.1 | 12.9 | 14.0 | 15.1 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 17.8 |  |  |  | 17.8 | 20.7 | 11.4 | 17.8 | 16.8 | top |  |
| 3 | Shifting Cloak (18511) | 18.2 |  |  |  | 18.2 | 18.8 | 15.5 | 13.3 | 11.8 | top |  |
| 4 | Regent's Veil (278550) | 16.8 |  |  |  | 16.8 | 17.2 | 10.2 | 14.1 | 14.2 | top, current | yes |
| 5 | Cloak of the Unerring (278412) | 16.3 |  |  |  | 16.3 | 17.2 | 10.5 | 12.5 | 13.7 | top |  |
| 6 | Phantom Commander Cloak (278259) | 15.0 |  |  |  | 15.0 | 15.3 | 13.7 | 10.9 | 10.3 | top |  |
| 7 | Eskhandar's Pelt (18204) | 12.8 |  |  | 0.9 | 13.7 | 14.6 | 8.5 | 10.9 | 12.2 | top |  |
| 8 | Shroud of Bygone Thrones (278514) | 13.3 |  |  |  | 13.3 | 13.1 | 11.6 | 10.2 | 10.5 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 13.2 |  |  |  | 13.2 | 12.9 | 11.5 | 9.5 | 9.5 | top |  |
| 10 | Stalwart Cloak (272415) | 12.4 |  |  |  | 12.4 | 12.4 | 6.7 | 9.4 | 11.0 | top, guide |  |
| 11 | Stoneskin Gargoyle Cape (13397) | 12.3 |  |  |  | 12.3 | 11.7 | 10.4 | 9.5 | 9.9 | top, guide |  |
| 12 | Howler's Furs (272414) | 11.0 |  |  |  | 11.0 | 11.8 | 5.9 | 8.8 | 10.0 | top, guide |  |
| 13 | Astral Veil (278539) | 10.9 |  |  |  | 10.9 | 11.7 | 5.5 | 8.4 | 9.8 | top |  |
| 14 | Predator's Shroud (287044) | 11.7 |  |  |  | 11.7 | 11.2 | 9.9 | 8.8 | 9.2 | top |  |
| 15 | Redoubt Cloak (18495) | 11.6 |  |  |  | 11.6 | 11.3 | 9.4 | 11.4 | 9.2 | top, guide |  |
| 16 | Blisterbane Wrap (12552) | 11.6 |  |  |  | 11.6 | 11.3 | 10.0 | 8.3 | 8.1 | top |  |
| 17 | Cape of the Black Baron (13340) | 11.3 |  |  |  | 11.3 | 11.6 | 10.3 | 8.6 | 8.2 | top |  |
| 18 | The Emperor's New Cape (11930) | 11.2 |  |  |  | 11.2 | 10.4 | 9.3 | 8.3 | 8.7 | top |  |
| 19 | Cloak of the Honor Guard (20073) | 10.7 |  |  |  | 10.7 | 10.5 | 9.2 | 8.8 | 9.1 | top |  |
| 20 | Decayer's Drape (278270) | 10.7 |  |  |  | 10.7 | 10.6 | 4.7 | 8.1 | 8.9 | top |  |
| 21 | Drape of the Black Thorn (278215) | 10.5 |  |  |  | 10.5 | 10.2 | 9.0 | 8.7 | 9.3 | top |  |
| 22 | Pale Moon Cloak (18734) | 10.3 |  |  |  | 10.3 | 9.6 | 6.8 | 8.1 | 8.9 | top |  |
| 23 | Blackveil Cape (11626) | 10.0 |  |  |  | 10.0 | 10.2 | 9.1 | 7.5 | 7.1 | top |  |
| 24 | Master's Cloak of Agility (10249, suffix 267) | 9.8 |  |  |  | 9.8 | 9.9 | 8.9 | 7.1 | 6.7 | top |  |
| 25 | Masterwork Cape of Agility (10267, suffix 267) | 9.8 |  |  |  | 9.8 | 9.9 | 8.9 | 7.1 | 6.7 | top |  |
| 27 | Adventurer's Cape of Agility (10258, suffix 267) | 9.8 |  |  |  | 9.8 | 9.9 | 8.9 | 7.1 | 6.7 | top |  |
| 29 | Bloodmoon Cloak (12967) | 9.8 |  |  |  | 9.8 | 9.4 | 7.8 | 8.6 | 8.2 | top |  |
| 46 | Cloak of Warding (18413) | 8.8 |  |  |  | 8.8 | 8.6 | 7.6 | 9.2 | 7.5 | top, guide |  |

## chest (37 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 44.0 |  |  |  | 44.0 | 48.1 | 30.3 | 34.1 | 35.8 | top |  |
| 2 | Tunic of the Restless (278449) | 41.5 |  |  |  | 41.5 | 41.3 | 31.2 | 31.4 | 32.8 | top |  |
| 3 | Breastplate of Bloodthirst (12757) | 38.3 |  |  |  | 38.3 | 38.7 | 30.2 | 29.8 | 30.7 | top |  |
| 4 | Dreambound Husk (278429) | 38.1 |  |  |  | 38.1 | 38.3 | 33.0 | 35.7 | 31.5 | top |  |
| 5 | Grovekeeper Armor (280988) | 36.1 |  |  | 1.3 | 37.4 | 36.7 | 32.3 | 33.6 | 31.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 6 | Dawn Armor (252483) | 36.0 |  |  |  | 36.0 | 37.3 | 29.4 | 27.4 | 27.3 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 35.4 |  |  |  | 35.4 | 36.3 | 28.1 | 28.5 | 29.6 | top |  |
| 8 | Grovekeeper Leathers (280994) | 33.9 |  |  | 2.3 | 36.2 | 35.5 | 32.4 | 30.1 | 30.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Feralheart Armor (226804) | 33.5 |  |  | 0.6 | 34.1 | 32.8 | 29.1 | 29.7 | 28.8 | top, guide |  |
| 10 | Shadowcraft Tunic (16721) | 31.1 |  |  | 0.9 | 32.1 | 32.2 | 25.7 | 25.0 | 25.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Grovekeeper Vest (281000) | 26.2 |  |  | 3.5 | 29.6 | 29.8 | 21.9 | 25.6 | 27.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 27.9 |  |  | 0.6 | 28.5 | 28.1 | 25.6 | 23.7 | 24.2 | top |  |
| 13 | Songbird Blouse (13378) | 28.1 |  |  |  | 28.1 | 27.6 | 24.1 | 25.4 | 23.3 | top, guide |  |
| 14 | Timbermaw Tunic (252484) | 26.8 |  |  |  | 26.8 | 27.5 | 24.8 | 23.0 | 22.6 | top, guide |  |
| 15 | Ghansurok Hide Tunic (275708) | 27.2 |  |  |  | 27.2 | 26.8 | 24.5 | 21.5 | 21.5 | top |  |
| 16 | Defias Enforcer's Chest (287020) | 25.7 |  |  |  | 25.7 | 25.4 | 22.9 | 20.7 | 20.6 | top, unvalued: set not in the sim |  |
| 17 | Hyena Hide Jerkin (18478) | 25.6 |  |  |  | 25.6 | 25.3 | 22.3 | 22.8 | 20.2 | top |  |
| 18 | Adventurer's Tunic of Agility (10264, suffix 371) | 24.9 |  |  |  | 24.9 | 24.9 | 22.9 | 19.7 | 19.0 | top |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 22.2 |  |  |  | 22.2 | 21.4 | 18.8 | 21.2 | 19.7 | top |  |
| 18 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 25.5 |  |  |  | 25.5 | 24.4 | 22.2 | 20.3 | 20.6 | top |  |
| 19 | Supreme Breastplate of Agility (15442, suffix 371) | 24.9 |  |  |  | 24.9 | 24.9 | 22.9 | 19.7 | 19.0 | top |  |
| 19 | Supreme Breastplate of the Champion (15442, suffix 990595) | 22.2 |  |  |  | 22.2 | 21.4 | 18.8 | 21.2 | 19.7 | top |  |
| 19 | Supreme Breastplate of the Monkey (15442, suffix 638) | 25.5 |  |  |  | 25.5 | 24.4 | 22.2 | 20.3 | 20.6 | top |  |
| 20 | Mighty Tunic of Agility (10151, suffix 371) | 24.8 |  |  |  | 24.8 | 24.8 | 22.7 | 19.5 | 18.8 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 25.3 |  |  |  | 25.3 | 24.2 | 22.1 | 20.1 | 20.5 | top |  |
| 21 | Spiderchitin Wrap (280016) | 20.7 |  | 4.5 |  | 25.2 | 23.9 | 22.1 | 22.9 | 23.9 | top |  |
| 24 | Nightshade Tunic of Agility (10220, suffix 370) | 24.1 |  |  |  | 24.1 | 24.1 | 22.1 | 19.0 | 18.4 | top |  |
| 29 | Cadaverous Armor (14637) | 20.0 |  |  | 2.9 | 22.9 | 23.0 | 20.4 | 21.3 | 21.1 | top |  |
| 37 | Grovekeeper Chestguard (280974) | 21.1 |  |  | 0.0 | 21.1 | 19.8 | 18.6 | 18.9 | 20.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Stormshroud Armor (15056) | 19.0 |  |  | 0.4 | 19.4 | 20.2 | 17.6 | 17.1 | 15.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Feralheart Embrace (226783) | 19.2 |  |  | 0.6 | 19.8 | 18.4 | 17.4 | 17.9 | 18.9 | set partner |  |
| 51 | Feralheart Vest (226776) | 18.4 |  |  | 0.6 | 19.0 | 17.1 | 15.8 | 16.9 | 17.3 | set partner |  |
| 59 | Wildheart Vest (16706) | 15.5 |  |  | 1.0 | 16.5 | 15.6 | 14.9 | 15.1 | 15.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Robe (16700) | 12.1 |  |  | 0.6 | 12.7 | 11.2 | 10.3 | 10.6 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Robe (16690) | 9.7 |  |  | 0.6 | 10.2 | 9.6 | 9.1 | 9.0 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Robes (16688) | 8.6 |  |  | 0.6 | 9.1 | 8.8 | 8.4 | 8.3 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 5.2 |  |  |  | 5.2 | 5.0 | 4.8 | 5.1 | 5.1 | unvalued: set not in the sim |  |

## wrist (33 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 24.3 |  |  |  | 24.3 | 25.5 | 16.1 | 17.8 | 19.0 | top, current | yes |
| 2 | Stillwind's Bindings (278502) | 20.8 |  |  |  | 20.8 | 21.4 | 14.7 | 15.7 | 16.6 | top |  |
| 3 | Astral Bindings (278300) | 19.0 |  |  |  | 19.0 | 20.2 | 13.9 | 18.2 | 17.3 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 18.4 |  |  |  | 18.4 | 18.3 | 16.4 | 14.3 | 14.1 | top |  |
| 5 | Bands of the Abyss (278435) | 17.3 |  |  |  | 17.3 | 17.1 | 15.4 | 13.5 | 13.4 | top |  |
| 6 | Forest Stalker's Bracers (19589) | 16.2 |  |  |  | 16.2 | 16.1 | 14.4 | 12.5 | 12.3 | top |  |
| 7 | Feralheart Wristguards (226796) | 15.0 |  |  | 0.6 | 15.6 | 15.1 | 13.2 | 13.7 | 13.1 | top, guide |  |
| 8 | Shadowcraft Bracers (16710) | 13.9 |  |  | 0.9 | 14.8 | 14.5 | 13.2 | 11.5 | 11.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Blackmist Armguards (12966) | 14.7 |  |  |  | 14.7 | 14.6 | 8.4 | 11.5 | 13.0 | top, guide |  |
| 10 | Yeti Hide Bracers (19113) | 13.7 |  |  |  | 13.7 | 13.1 | 11.8 | 11.0 | 11.4 | top |  |
| 11 | Bracers of the Eclipse (18375) | 13.7 |  |  |  | 13.7 | 13.5 | 12.1 | 11.1 | 11.2 | top |  |
| 12 | Wristguards of Renown (22204) | 13.6 |  |  |  | 13.6 | 13.3 | 11.9 | 10.9 | 11.1 | top |  |
| 13 | Magistrate's Cuffs (18726) | 13.5 |  |  |  | 13.5 | 13.1 | 11.1 | 13.3 | 11.1 | top |  |
| 14 | Malefic Bracers (18700) | 13.4 |  |  |  | 13.4 | 12.7 | 11.2 | 11.2 | 10.9 | top, guide |  |
| 15 | Feralheart Bands (226788) | 12.8 |  |  | 0.6 | 13.4 | 13.2 | 12.0 | 11.2 | 11.4 | top |  |
| 16 | Deepfury Bracers (13120) | 13.4 |  |  |  | 13.4 | 13.3 | 12.0 | 10.3 | 10.1 | top |  |
| 17 | Darkwater Bracers of Agility (10800, suffix 267) | 12.8 |  |  |  | 12.8 | 12.4 | 11.2 | 9.6 | 9.3 | top |  |
| 17 | Darkwater Bracers of the Monkey (10800, suffix 609) | 12.9 |  |  |  | 12.9 | 12.0 | 10.7 | 9.8 | 10.0 | top |  |
| 18 | Dreamsap Wristguards (278542) | 12.2 |  |  |  | 12.2 | 12.9 | 7.2 | 10.0 | 11.2 | top |  |
| 19 | Cinderhide Armsplints of Agility (11764, suffix 267) | 11.9 |  |  |  | 11.9 | 11.9 | 10.8 | 9.2 | 8.9 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 12.3 |  |  |  | 12.3 | 11.8 | 10.6 | 9.6 | 9.8 | top |  |
| 20 | Adventurer's Bracers of Agility (10256, suffix 267) | 11.7 |  |  |  | 11.7 | 11.8 | 10.7 | 9.0 | 8.6 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 10.3 |  |  |  | 10.3 | 9.9 | 8.6 | 9.7 | 9.0 | top |  |
| 20 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 12.1 |  |  |  | 12.1 | 11.6 | 10.5 | 9.4 | 9.6 | top |  |
| 21 | Mighty Armsplints of Agility (10147, suffix 267) | 11.7 |  |  |  | 11.7 | 11.7 | 10.7 | 9.0 | 8.6 | top |  |
| 21 | Mighty Armsplints of the Champion (10147, suffix 990421) | 10.2 |  |  |  | 10.2 | 9.8 | 8.5 | 9.6 | 8.9 | top |  |
| 22 | Supreme Bracers of Agility (15436, suffix 267) | 11.7 |  |  |  | 11.7 | 11.7 | 10.7 | 9.0 | 8.6 | top |  |
| 47 | Feralheart Wraps (226775) | 7.6 |  |  | 0.6 | 8.2 | 7.7 | 7.3 | 7.4 | 7.8 | set partner |  |
| 48 | Feralheart Bindings (226782) | 7.6 |  |  | 0.6 | 8.2 | 7.7 | 7.3 | 7.4 | 7.8 | set partner |  |
| 61 | Wildheart Bracers (16714) | 5.4 |  |  | 1.0 | 6.4 | 6.4 | 6.2 | 6.3 | 6.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Bracers (16703) | 5.2 |  |  | 0.6 | 5.7 | 5.3 | 4.9 | 4.8 | 5.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Bindings (16683) | 4.4 |  |  | 0.6 | 4.9 | 4.4 | 4.1 | 4.2 | 4.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Bracers (16697) | 4.3 |  |  | 0.6 | 4.9 | 4.6 | 4.3 | 4.3 | 4.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (33 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 31.4 |  |  |  | 31.4 | 35.1 | 22.9 | 29.4 | 28.5 | top |  |
| 2 | Gloves of Bitter Service (278464) | 29.2 |  |  |  | 29.2 | 31.8 | 19.3 | 27.7 | 25.9 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 26.4 |  |  | 1.3 | 27.7 | 29.4 | 21.2 | 27.1 | 25.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Theramore Gloves (271948) | 26.7 |  |  |  | 26.7 | 26.2 | 23.5 | 20.5 | 20.4 | top |  |
| 5 | Feralheart Grips (226802) | 25.2 |  |  | 0.6 | 25.8 | 26.5 | 21.7 | 23.1 | 19.4 | top, guide |  |
| 6 | Godhunter Grips (278390) | 26.3 |  |  |  | 26.3 | 26.4 | 21.3 | 20.7 | 21.3 | top |  |
| 7 | Gloves of Stolen Divinity (280209) | 26.1 |  |  |  | 26.1 | 26.0 | 23.4 | 20.6 | 20.5 | top |  |
| 8 | Grovekeeper Mitts (280997) | 23.0 |  |  | 2.3 | 25.3 | 24.9 | 22.7 | 20.9 | 21.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Gauntlets (273897) | 22.3 |  |  | 1.3 | 23.6 | 24.9 | 18.2 | 22.9 | 21.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 10 | Songwood Grasps (278941) | 22.4 |  |  |  | 22.4 | 22.8 | 10.7 | 17.5 | 19.5 | top |  |
| 11 | Theramore Gloves (271949) | 22.8 |  |  |  | 22.8 | 22.5 | 20.1 | 17.6 | 17.5 | top |  |
| 12 | Grovekeeper Mitts (273889) | 20.1 |  |  | 2.3 | 22.4 | 22.1 | 20.1 | 18.6 | 19.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Quickdraw Gloves (18377) | 21.5 |  |  |  | 21.5 | 22.0 | 18.6 | 19.7 | 16.5 | top |  |
| 14 | Plaguebat Fur Gloves (18744) | 21.2 |  |  |  | 21.2 | 20.2 | 17.6 | 17.6 | 16.4 | top |  |
| 15 | Vaelorian's Clutches (278264) | 21.0 |  |  |  | 21.0 | 20.6 | 18.5 | 16.9 | 17.0 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 19.8 |  |  |  | 19.8 | 18.8 | 17.2 | 15.6 | 16.0 | top, guide |  |
| 17 | Timbermaw Brawlers (19049) | 18.9 |  |  |  | 18.9 | 18.8 | 16.8 | 15.6 | 15.6 | top |  |
| 18 | Shadowcraft Gloves (16712) | 17.6 |  |  | 0.9 | 18.5 | 18.2 | 16.5 | 15.1 | 15.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Panic Hands (260211) | 18.1 |  |  |  | 18.1 | 17.7 | 15.8 | 14.6 | 14.8 | top |  |
| 20 | Feralheart Fists (226793) | 17.2 |  |  | 0.6 | 17.8 | 17.6 | 16.0 | 14.7 | 14.9 | top |  |
| 21 | Grovekeeper Grips (281003) | 13.8 |  |  | 3.5 | 17.3 | 16.5 | 15.5 | 15.7 | 16.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Devilsaur Gauntlets (15063) | 12.7 |  |  | 4.1 | 16.8 | 16.6 | 15.4 | 15.4 | 15.8 | top |  |
| 34 | Grovekeeper Grips (273885) | 12.2 |  |  | 3.5 | 15.6 | 14.9 | 14.1 | 14.2 | 15.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 35 | Cadaverous Gloves (14640) | 12.6 |  |  | 2.9 | 15.5 | 15.2 | 14.0 | 14.6 | 15.0 | set partner |  |
| 36 | Grovekeeper Handguards (280965) | 15.4 |  |  | 0.0 | 15.4 | 14.7 | 13.7 | 13.3 | 14.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Stormshroud Gloves (21278) | 13.1 |  |  | 0.4 | 13.5 | 14.5 | 9.0 | 11.5 | 12.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 45 | Grovekeeper Handguards (273893) | 13.7 |  |  | 0.0 | 13.7 | 13.2 | 12.2 | 11.8 | 12.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 64 | Dreadmist Wraps (16705) | 11.2 |  |  | 0.6 | 11.8 | 12.2 | 6.5 | 9.1 | 10.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Feralheart Hands (226777) | 10.5 |  |  | 0.6 | 11.1 | 10.5 | 9.8 | 10.0 | 10.5 | set partner |  |
| 76 | Feralheart Gauntlets (226784) | 10.1 |  |  | 0.6 | 10.7 | 10.1 | 9.5 | 9.7 | 10.2 | set partner |  |
| 91 | Wildheart Gloves (16717) | 7.1 |  |  | 1.0 | 8.1 | 7.9 | 7.7 | 8.0 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Gloves (16684) | 5.8 |  |  | 0.6 | 6.3 | 6.0 | 5.6 | 5.6 | 6.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Gloves (16692) | 5.8 |  |  | 0.6 | 6.3 | 5.9 | 5.6 | 5.6 | 6.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 33.4 |  |  |  | 33.4 | 33.8 | 29.0 | 29.4 | 24.5 | top, current | yes |
| 2 | Lover's Guile (278965) | 28.8 |  |  |  | 28.8 | 29.6 | 20.9 | 21.8 | 22.9 | top |  |
| 3 | Moonsplitter Cord (278308) | 24.7 |  |  |  | 24.7 | 26.1 | 19.3 | 18.4 | 18.8 | top |  |
| 4 | Mugger's Belt (18505) | 12.5 |  | 11.8 |  | 24.2 | 23.4 | 22.5 | 22.3 | 23.0 | top |  |
| 5 | Shifter's Belt (272396) | 23.2 |  |  |  | 23.2 | 23.0 | 20.6 | 17.9 | 17.7 | top, guide |  |
| 6 | Feralheart Waistguard (226797) | 21.9 |  |  | 0.6 | 22.5 | 22.3 | 19.2 | 20.4 | 18.1 | top, guide |  |
| 7 | Big Basher's Belt (286619) | 6.5 |  | 13.4 |  | 19.9 | 19.8 | 19.4 | 19.8 | 19.8 | top |  |
| 8 | Feralheart Girdle (226789) | 18.8 |  |  | 0.6 | 19.4 | 19.8 | 14.7 | 15.5 | 16.4 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 19.7 |  |  |  | 19.7 | 19.6 | 16.7 | 18.5 | 15.2 | top |  |
| 10 | Belt of the Trickster (22325) | 19.5 |  |  |  | 19.5 | 19.2 | 17.3 | 14.8 | 14.6 | top |  |
| 11 | Vosh'gajin's Strand (13962) | 18.2 |  |  |  | 18.2 | 19.1 | 15.5 | 16.9 | 13.5 | top |  |
| 12 | Winterhide Cinch (278616) | 17.8 |  |  |  | 17.8 | 19.1 | 13.8 | 15.9 | 17.4 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 18.9 |  |  |  | 18.9 | 17.7 | 16.1 | 14.8 | 15.4 | top, guide |  |
| 14 | Frostbite Girdle (14502) | 18.3 |  |  |  | 18.3 | 17.6 | 15.9 | 14.2 | 14.5 | top |  |
| 15 | Wildkeeper's Cord (278204) | 17.3 |  |  |  | 17.3 | 18.3 | 9.8 | 13.9 | 15.8 | top |  |
| 16 | Might of the Timbermaw (19044) | 18.0 |  |  |  | 18.0 | 17.9 | 15.9 | 14.6 | 14.6 | top |  |
| 17 | Serpentine Sash (13118) | 17.9 |  |  |  | 17.9 | 17.3 | 15.5 | 14.1 | 14.3 | top |  |
| 18 | Shadowcraft Belt (16713) | 16.8 |  |  | 0.9 | 17.7 | 17.4 | 15.7 | 14.3 | 14.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Cadaverous Belt (14636) | 14.4 |  |  | 2.9 | 17.3 | 17.3 | 15.1 | 15.6 | 15.4 | top |  |
| 20 | Nagmara's Whipping Belt (11866) | 16.6 |  |  |  | 16.6 | 16.5 | 13.8 | 16.7 | 13.7 | top |  |
| 21 | Stormpike Leather Girdle (19093) | 16.7 |  |  |  | 16.7 | 16.1 | 14.4 | 13.5 | 13.8 | top |  |
| 22 | Cloudrunner Girdle (13252) | 16.5 |  |  |  | 16.5 | 16.4 | 15.0 | 13.7 | 13.5 | top, guide |  |
| 23 | Adventurer's Belt of Agility (10259, suffix 362) | 15.5 |  |  |  | 15.5 | 15.6 | 14.2 | 11.9 | 11.4 | top |  |
| 27 | Hivethrasher's Girdle (275614) | 15.5 |  |  |  | 15.5 | 14.4 | 13.0 | 12.3 | 13.1 | guide |  |
| 29 | Girdle of Beastial Fury (11686) | 15.2 |  |  |  | 15.2 | 15.4 | 13.0 | 15.2 | 13.3 | top |  |
| 30 | Highlander's Leather Girdle (20045) | 13.1 |  |  | 1.6 | 14.8 | 14.6 | 13.4 | 13.4 | 13.9 | top |  |
| 47 | Highlander's Lizardhide Girdle (20046) | 11.3 |  |  | 1.1 | 12.4 | 11.9 | 11.4 | 11.0 | 11.6 | set partner |  |
| 48 | Feralheart Sash (226772) | 11.4 |  |  | 0.6 | 12.0 | 11.7 | 10.9 | 10.6 | 11.1 | set partner |  |
| 60 | Feralheart Cord (226780) | 10.3 |  |  | 0.6 | 10.8 | 10.2 | 9.6 | 9.7 | 10.3 | set partner |  |
| 68 | Wildheart Belt (16716) | 8.8 |  |  | 1.0 | 9.8 | 9.3 | 8.8 | 8.9 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Belt (16702) | 6.1 |  |  | 0.6 | 6.7 | 6.1 | 5.7 | 5.7 | 6.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Belt (16685) | 5.0 |  |  | 0.6 | 5.6 | 5.2 | 5.0 | 4.9 | 5.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Belt (16696) | 4.2 |  |  | 0.6 | 4.8 | 4.7 | 4.6 | 4.4 | 4.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dusksong Dungarees (278294) | 39.2 |  |  |  | 39.2 | 39.4 | 31.1 | 30.8 | 32.1 | top |  |
| 2 | Greatbear Legguards (278958) | 38.0 |  |  |  | 38.0 | 39.4 | 30.3 | 34.5 | 32.1 | top, guide |  |
| 3 | Nightsaber Leggings (279488) | 37.9 |  |  |  | 37.9 | 37.5 | 29.3 | 28.8 | 30.1 | top |  |
| 4 | Grovekeeper Leggings (280989) | 36.3 |  |  | 1.3 | 37.6 | 37.3 | 32.6 | 33.3 | 30.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Sentinel's Leather Pants (22749) | 35.2 |  |  |  | 35.2 | 33.9 | 30.7 | 27.0 | 27.5 | top |  |
| 6 | Leggings of Forgotten Duty (278248) | 31.9 |  |  |  | 31.9 | 32.7 | 25.8 | 31.8 | 27.7 | top |  |
| 7 | Grovekeeper Leggings (273896) | 31.0 |  |  | 1.3 | 32.3 | 32.0 | 28.1 | 28.7 | 26.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Feralheart Legguards (226799) | 31.3 |  |  | 0.6 | 31.9 | 31.2 | 26.9 | 28.9 | 26.4 | top, guide |  |
| 9 | Plaguehound Leggings (18736) | 31.1 |  |  |  | 31.1 | 31.8 | 24.3 | 23.4 | 23.9 | top |  |
| 10 | Grovekeeper Kilt (280995) | 29.3 |  |  | 2.3 | 31.7 | 31.0 | 28.3 | 26.7 | 27.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Leggings of the White Summit (278319) | 29.5 |  |  |  | 29.5 | 29.8 | 20.8 | 24.5 | 26.8 | top |  |
| 12 | Blademaster Leggings (12963) | 26.7 |  |  |  | 26.7 | 29.5 | 19.7 | 22.4 | 20.6 | top |  |
| 13 | Warstrife Leggings (11821) | 29.2 |  |  |  | 29.2 | 29.4 | 24.4 | 25.9 | 22.5 | top, guide |  |
| 14 | Grovekeeper Kilt (273888) | 25.7 |  |  | 2.3 | 28.0 | 27.5 | 25.0 | 23.6 | 24.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 27.0 |  |  |  | 27.0 | 26.6 | 23.2 | 23.8 | 20.9 | top |  |
| 16 | Shadowcraft Pants (16709) | 25.9 |  |  | 0.9 | 26.9 | 26.1 | 23.8 | 21.1 | 21.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Sentinel's Lizardhide Pants (22750) | 26.7 |  |  |  | 26.7 | 25.8 | 23.4 | 22.6 | 23.5 | top |  |
| 18 | Warbear Woolies (15065) | 24.8 |  |  |  | 24.8 | 24.8 | 22.1 | 20.5 | 20.5 | top, guide |  |
| 19 | Cured Staghide Leggings (276339) | 24.7 |  |  |  | 24.7 | 24.6 | 21.3 | 22.4 | 19.0 | top |  |
| 20 | Adventurer's Legguards of Agility (10262, suffix 371) | 23.4 |  |  |  | 23.4 | 23.4 | 21.4 | 18.1 | 17.4 | top |  |
| 20 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 23.9 |  |  |  | 23.9 | 22.9 | 20.8 | 18.7 | 19.1 | top |  |
| 21 | Defias Enforcer's Legguards (276746) | 22.9 |  |  |  | 22.9 | 23.9 | 17.1 | 17.8 | 18.3 | top, unvalued: set not in the sim |  |
| 22 | Cadaverous Leggings (14638) | 20.3 |  |  | 2.9 | 23.2 | 22.9 | 20.2 | 20.9 | 21.0 | top |  |
| 23 | Mighty Leggings of Agility (10152, suffix 370) | 22.8 |  |  |  | 22.8 | 22.8 | 20.9 | 17.7 | 17.0 | top |  |
| 24 | Supreme Leggings of Agility (15440, suffix 370) | 22.8 |  |  |  | 22.8 | 22.8 | 20.9 | 17.7 | 17.0 | top |  |
| 26 | Grovekeeper Trousers (281001) | 19.4 |  |  | 3.5 | 22.8 | 21.7 | 20.4 | 20.7 | 21.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Feralheart Trousers (226791) | 22.2 |  |  | 0.6 | 22.8 | 22.1 | 20.2 | 19.4 | 19.9 | set partner |  |
| 33 | Devilsaur Leggings (15062) | 17.6 |  |  | 4.1 | 21.6 | 21.3 | 19.7 | 20.0 | 20.5 | top |  |
| 34 | Unbridled Leggings (18298) | 21.5 |  |  |  | 21.5 | 21.1 | 18.1 | 21.2 | 18.4 | top |  |
| 41 | Grovekeeper Trousers (273884) | 16.7 |  |  | 3.5 | 20.2 | 19.2 | 18.1 | 18.3 | 19.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 49 | Grovekeeper Legguards (280971) | 19.3 |  |  | 0.0 | 19.3 | 18.1 | 16.9 | 17.1 | 18.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Stormshroud Pants (15057) | 17.3 |  |  | 0.4 | 17.7 | 18.6 | 16.0 | 15.5 | 14.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 66 | Grovekeeper Legguards (273892) | 16.7 |  |  | 0.0 | 16.7 | 15.6 | 14.6 | 14.8 | 15.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 67 | Wildheart Kilt (16719) | 15.5 |  |  | 1.0 | 16.5 | 15.8 | 14.7 | 15.1 | 15.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Feralheart Pants (226787) | 15.0 |  |  | 0.6 | 15.6 | 14.7 | 13.8 | 14.1 | 14.9 | set partner |  |
| 82 | Feralheart Kilt (226779) | 14.6 |  |  | 0.6 | 15.2 | 14.4 | 13.5 | 13.9 | 14.5 | set partner |  |
| 96 | Magister's Leggings (16687) | 12.2 |  |  | 0.6 | 12.8 | 13.1 | 8.0 | 10.3 | 11.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Leggings (16699) | 9.4 |  |  | 0.6 | 9.9 | 9.2 | 8.5 | 8.6 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Skirt (16694) | 8.5 |  |  | 0.6 | 9.1 | 8.5 | 7.9 | 8.0 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ashleaf Treads (278409) | 28.8 |  |  |  | 28.8 | 29.4 | 20.0 | 26.0 | 24.9 | top |  |
| 2 | Grovekeeper Sandals (280996) | 25.8 |  |  | 2.3 | 28.1 | 27.7 | 25.2 | 22.9 | 23.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 3 | Stillwater Striders (278930) | 28.0 |  |  |  | 28.0 | 27.5 | 24.9 | 21.4 | 21.4 | top |  |
| 4 | Boots of Hidden Tracks (278503) | 28.0 |  |  |  | 28.0 | 27.4 | 24.9 | 21.4 | 21.2 | top |  |
| 5 | Grovekeeper Treads (280990) | 26.0 |  |  | 1.3 | 27.3 | 27.8 | 20.5 | 25.5 | 23.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 6 | Foreststalker Treads (278480) | 26.5 |  |  |  | 26.5 | 25.7 | 23.3 | 20.5 | 20.8 | top |  |
| 7 | Drudge Boots (21532) | 26.0 |  |  |  | 26.0 | 25.4 | 22.9 | 21.1 | 21.8 | top |  |
| 8 | Grovewalker Treads (278211) | 24.0 |  |  |  | 24.0 | 25.2 | 18.3 | 18.9 | 19.2 | top |  |
| 9 | Grovekeeper Sandals (273891) | 22.4 |  |  | 2.3 | 24.8 | 24.4 | 22.2 | 20.2 | 20.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Ash Covered Boots (18716) | 24.3 |  |  |  | 24.3 | 24.6 | 20.6 | 20.1 | 17.8 | top, guide |  |
| 11 | Grovekeeper Treads (273899) | 22.8 |  |  | 1.3 | 24.0 | 24.5 | 18.1 | 22.4 | 21.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 12 | Summitrider Footpads (278274) | 22.6 |  |  |  | 22.6 | 23.6 | 12.9 | 18.1 | 20.6 | top |  |
| 13 | Feralheart Treads (226803) | 22.5 |  |  | 0.6 | 23.1 | 22.1 | 19.5 | 19.9 | 19.6 | top, guide |  |
| 14 | Shadowcraft Boots (16711) | 21.5 |  |  | 0.9 | 22.4 | 22.3 | 19.0 | 17.4 | 17.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Grovekeeper Stompers (281002) | 18.5 |  |  | 3.5 | 21.9 | 22.2 | 16.1 | 18.9 | 20.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Highlander's Leather Boots (20052) | 20.2 |  |  | 1.6 | 21.8 | 20.9 | 19.1 | 18.0 | 18.4 | top |  |
| 17 | Mongoose Boots (18506) | 21.6 |  |  |  | 21.6 | 21.1 | 19.2 | 16.6 | 16.4 | top |  |
| 18 | Boots of Ferocity (22472) | 21.1 |  |  |  | 21.1 | 21.0 | 18.2 | 19.2 | 17.2 | top, guide |  |
| 19 | Dunestalker's Boots (20715) | 21.1 |  |  |  | 21.1 | 20.7 | 18.7 | 16.7 | 16.7 | top |  |
| 20 | Swiftwalker Boots (12553) | 20.6 |  |  |  | 20.6 | 20.3 | 18.4 | 16.1 | 15.9 | top |  |
| 21 | Dawn Treaders (19052) | 20.4 |  |  |  | 20.4 | 19.7 | 17.7 | 16.3 | 16.7 | top |  |
| 22 | Grovekeeper Stompers (273887) | 16.3 |  |  | 3.5 | 19.8 | 20.0 | 14.6 | 17.1 | 18.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 23 | Hivethrasher's Boots (275615) | 19.6 |  |  |  | 19.6 | 19.1 | 17.4 | 15.2 | 15.2 | top |  |
| 24 | Feralheart Walkers (226794) | 18.9 |  |  | 0.6 | 19.4 | 19.0 | 17.3 | 16.2 | 16.6 | set partner |  |
| 25 | Highlander's Lizardhide Boots (20053) | 18.3 |  |  | 1.1 | 19.4 | 18.5 | 17.0 | 16.3 | 16.9 | top |  |
| 27 | Cadaverous Walkers (14641) | 15.5 |  |  | 2.9 | 18.4 | 17.3 | 15.9 | 16.4 | 17.3 | top, guide |  |
| 34 | Ravasaur Hide Footpads (279905) | 17.5 |  |  |  | 17.5 | 17.3 | 15.0 | 17.3 | 15.2 | top |  |
| 54 | Grovekeeper Boots (280967) | 14.3 |  |  | 0.0 | 14.3 | 13.6 | 12.8 | 12.8 | 13.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Defias Enforcer's Prowlers (287021) | 13.1 |  |  |  | 13.1 | 12.3 | 11.1 | 11.6 | 12.2 | unvalued: set not in the sim |  |
| 65 | Grovekeeper Boots (273895) | 12.6 |  |  | 0.0 | 12.6 | 11.9 | 11.2 | 11.3 | 12.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 68 | Feralheart Galoshes (226774) | 11.8 |  |  | 0.6 | 12.4 | 11.8 | 11.1 | 11.3 | 11.8 | set partner |  |
| 69 | Feralheart Sandals (226781) | 11.7 |  |  | 0.6 | 12.2 | 11.5 | 10.9 | 11.2 | 11.7 | set partner |  |
| 74 | Wildheart Boots (16715) | 10.6 |  |  | 1.0 | 11.5 | 10.8 | 10.3 | 10.5 | 11.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Sandals (16704) | 8.7 |  |  | 0.6 | 9.3 | 8.4 | 7.7 | 7.7 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Sandals (16691) | 6.4 |  |  | 0.6 | 7.0 | 6.5 | 6.1 | 6.2 | 6.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Boots (16682) | 5.9 |  |  | 0.6 | 6.5 | 6.2 | 5.8 | 5.8 | 6.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Stormcloth Boots (10039) | 5.9 |  |  |  | 5.9 | 5.3 | 4.8 | 5.0 | 5.3 | unvalued: set not in the sim |  |

## finger (39 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 15.1 |  |  |  | 15.1 | 17.4 | 7.9 | 10.4 | 11.3 | top |  |
| 2 | The Uncertain Circle (278945) | 16.1 |  |  |  | 16.1 | 17.4 | 11.8 | 11.4 | 12.1 | top |  |
| 3 | Gloomrunner's Ring (278426) | 16.0 |  |  |  | 16.0 | 17.2 | 8.2 | 10.3 | 11.8 | top, current | yes |
| 4 | Warden's Signet of Vigilance (275984) | 13.7 |  |  |  | 13.7 | 15.2 | 8.5 | 13.3 | 11.6 | top, guide |  |
| 5 | Watcher's Signet of Vigilance (275980) | 13.1 |  |  |  | 13.1 | 14.7 | 8.1 | 12.9 | 11.2 | top |  |
| 6 | Cutthroat's Signet (272408) | 13.0 |  |  |  | 13.0 | 13.9 | 7.7 | 8.4 | 9.2 | top, guide |  |
| 7 | Tracker's Signet of Vigilance (275975) | 11.9 |  |  |  | 11.9 | 13.5 | 7.2 | 11.7 | 10.3 | top |  |
| 8 | Ring of Root and Star (278506) | 11.5 |  |  |  | 11.5 | 13.2 | 6.7 | 10.7 | 10.6 | top |  |
| 9 | Nordrassil's Ward (279518) | 12.3 |  |  |  | 12.3 | 12.0 | 9.6 | 11.8 | 9.5 | top, current | yes |
| 10 | Drakeclaw Band of Eluding (10795, suffix 1769) | 11.0 |  |  |  | 11.0 | 12.3 | 9.1 | 9.1 | 5.9 | top |  |
| 11 | Initiate's Signet of Vigilance (275971) | 10.2 |  |  |  | 10.2 | 11.9 | 5.9 | 10.1 | 9.0 | top |  |
| 12 | Band of the Better Half (284716) | 9.2 |  |  |  | 9.2 | 11.3 | 5.0 | 8.2 | 9.6 | top |  |
| 13 | Tarnished Elven Ring (18500) | 9.2 |  |  |  | 9.2 | 11.0 | 4.6 | 5.7 | 6.5 | top |  |
| 14 | Warden's Signet of Ferocity (275981) | 9.9 |  |  |  | 9.9 | 10.7 | 4.5 | 7.2 | 8.6 | top |  |
| 15 | Don Julio's Band (19325) | 9.3 |  |  |  | 9.3 | 10.3 | 4.4 | 6.5 | 7.8 | top, guide |  |
| 16 | Watcher's Signet of Ferocity (275976) | 9.4 |  |  |  | 9.4 | 10.2 | 4.1 | 6.8 | 8.1 | top |  |
| 17 | Ring of Last Light (278311) | 9.2 |  |  |  | 9.2 | 10.1 | 5.0 | 6.7 | 7.8 | top |  |
| 18 | Ring of Awareness (272409) | 9.5 |  |  |  | 9.5 | 9.8 | 7.5 | 10.1 | 6.8 | top, guide |  |
| 19 | Prismatic Band of Eluding (12017, suffix 1772) | 8.9 |  |  |  | 8.9 | 9.9 | 7.5 | 6.2 | 4.6 | top |  |
| 20 | Innervating Band (18701) | 9.7 |  |  |  | 9.7 | 9.5 | 8.3 | 6.2 | 6.2 | top |  |
| 21 | Jungle Ring of Eluding (12016, suffix 1770) | 8.4 |  |  |  | 8.4 | 9.4 | 7.0 | 5.9 | 4.3 | top |  |
| 22 | Myrmidon's Signet (2246) | 9.4 |  |  |  | 9.4 | 9.0 | 7.5 | 6.7 | 7.1 | top |  |
| 23 | Tracker's Signet of Ferocity (275972) | 8.5 |  |  |  | 8.5 | 9.3 | 3.4 | 6.1 | 7.3 | top |  |
| 24 | Basaltus' Seal (278269) | 9.1 |  |  |  | 9.1 | 9.0 | 7.0 | 8.7 | 6.9 | top |  |
| 25 | Protector's Band (19514) | 8.9 |  |  |  | 8.9 | 9.0 | 7.6 | 6.3 | 6.3 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 8.6 |  |  |  | 8.6 | 8.9 | 6.7 | 7.5 | 6.1 | top |  |
| 30 | Initiate's Signet of Ferocity (275968) | 8.0 |  |  |  | 8.0 | 8.8 | 3.0 | 5.7 | 6.9 | top |  |
| 32 | Band of the Steadfast Hero (22331) | 8.6 |  |  |  | 8.6 | 8.7 | 6.7 | 8.7 | 6.4 | top, guide |  |
| 34 | Magma Forged Band (22255) | 8.5 |  |  |  | 8.5 | 8.5 | 7.3 | 5.8 | 5.7 | top |  |
| 35 | Opal Ring of Agility (11980, suffix 358) | 7.6 |  |  |  | 7.6 | 7.9 | 6.9 | 4.8 | 4.4 | top |  |
| 36 | Nighthunt Signet (278547) | 8.3 |  |  |  | 8.3 | 8.3 | 7.0 | 5.8 | 6.0 | top |  |
| 47 | Ring of Demonic Potency (18315) | 7.2 |  |  |  | 7.2 | 7.3 | 5.6 | 7.5 | 5.1 | top, guide |  |
| 54 | Ring of Binding (18813) | 6.2 |  |  |  | 6.2 | 7.4 | 4.1 | 7.0 | 5.1 | top |  |
| 55 | Purified Loop (278927) | 7.4 |  |  |  | 7.4 | 7.3 | 5.8 | 7.3 | 5.4 | top |  |
| 58 | Band of Flesh (13373) | 7.2 |  |  |  | 7.2 | 6.6 | 5.6 | 5.2 | 5.8 | guide |  |
| 60 | Naglering (11669) | 6.9 | 0.1 |  |  | 7.0 | 6.7 | 5.4 | 6.7 | 5.2 | guide |  |
| 63 | Ouroboros Ring (260216) | 6.0 |  |  |  | 6.0 | 5.3 | 4.6 | 4.6 | 5.3 | guide |  |
| 73 | Ring of Protection (15855) | 4.9 |  |  |  | 4.9 | 4.1 | 3.7 | 3.7 | 4.3 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | top, current |  |
| 2 | Cannonball Runner (13382) | 2.0 | 11.1 |  |  | 13.2 | 13.7 | 11.1 | 12.4 | 12.9 | top, guide | yes |
| 3 | Stormpike Insignia Rank 6 (17904) | 9.2 |  |  |  | 9.2 | 11.0 | 7.1 | 7.0 | 4.3 | top, unvalued: unmodelled use |  |
| 4 | Adaptive Combat Assistant (272437) | 3.9 | 4.9 |  |  | 8.8 | 10.8 | 5.8 | 8.7 | 9.6 | top, guide |  |
| 5 | Infernal Lasso (219345) | 0.1 | 10.4 |  |  | 10.5 | 10.5 | 10.5 | 10.5 | 10.5 | top |  |
| 6 | Defender's Grip Stabilizer (272440) | 8.2 |  |  |  | 8.2 | 9.2 | 6.8 | 10.4 | 5.2 | top, guide |  |
| 7 | Everlook Pathcarver (274759) | 0.3 | 9.8 |  |  | 10.0 | 10.3 | 10.2 | 10.1 | 10.3 | top |  |
| 8 | Seed of Eternity (278208) | 9.1 |  |  |  | 9.1 | 9.4 | 7.1 | 9.9 | 6.3 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 9.9 |  |  | 9.9 | 9.9 | 9.9 | 9.9 | 9.9 | top, current | yes |
| 10 | Blackhand's Breadth (13965) | 1.7 | 6.5 |  |  | 8.2 | 8.4 | 8.2 | 7.7 | 7.7 | top |  |
| 11 | Smokey's Lighter (13171) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | top |  |
| 12 | Everlook Delivery Bot (274760) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top |  |
| 13 | The Hanging Thread (278939) | 6.9 |  |  |  | 6.9 | 6.0 | 4.6 | 5.1 | 5.6 | top |  |
| 14 | Onyxia Blood Talisman (18406) | 5.1 |  |  |  | 5.1 | 5.7 | 3.9 | 6.4 | 3.3 | top |  |
| 15 | The Lion Horn of Stormwind (14557) | 5.1 |  |  |  | 5.1 | 5.7 | 4.2 | 6.4 | 3.2 | top, guide |  |
| 16 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top, guide |  |
| 17 | Prism of Duality (278304) | 4.9 |  |  |  | 4.9 | 6.2 | 0.0 | 3.2 | 4.2 | top |  |
| 18 | Smotts' Compass (4130) | 4.6 |  |  |  | 4.6 | 5.5 | 3.6 | 3.5 | 2.1 | top |  |
| 19 | Mark of Tyranny (13966) | 4.6 |  |  |  | 4.6 | 5.5 | 3.6 | 3.5 | 2.1 | top, guide |  |
| 20 | Stormpike Insignia Rank 3 (17901) | 4.6 |  |  |  | 4.6 | 5.5 | 3.6 | 3.5 | 2.1 | unvalued: unmodelled use |  |
| 21 | Stormpike Insignia Rank 4 (17902) | 4.6 |  |  |  | 4.6 | 5.5 | 3.6 | 3.5 | 2.1 | unvalued: unmodelled use |  |
| 22 | Stormpike Insignia Rank 5 (17903) | 4.6 |  |  |  | 4.6 | 5.5 | 3.6 | 3.5 | 2.1 | unvalued: unmodelled use |  |
| 23 | Arena Grand Master (19024) | 4.6 |  |  |  | 4.6 | 5.5 | 3.6 | 3.5 | 2.1 | top, unvalued: unmodelled use |  |
| 25 | Golden Banana (270226) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | top |  |
| 26 | Eye of the Beast (13968) | 1.7 | 3.3 |  |  | 5.0 | 5.2 | 5.0 | 4.5 | 4.5 | top |  |
| 27 | Heart of Wyrmthalak (22321) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 4.8 | 5.0 | 5.0 | top, guide |  |
| 28 | Demon's Blood (10779) | 5.0 |  |  |  | 5.0 | 4.5 | 3.2 | 4.7 | 3.3 | top |  |
| 29 | Fingerbreaker Stamp (276743) | 3.8 |  |  |  | 3.8 | 4.2 | 3.1 | 4.8 | 2.4 | top |  |
| 30 | Hand of Justice (11815) | 0.7 | 3.8 |  |  | 4.5 | 4.6 | 4.4 | 4.5 | 4.5 | top, guide |  |
| 31 | Cleansed Vilebranch Medallion (270275) | 3.6 |  |  |  | 3.6 | 4.5 | 0.7 | 2.6 | 3.2 | guide |  |
| 32 | Linken's Boomerang (11905) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 33 | Mark of the Chosen (17774) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | guide |  |
| 35 | Force of Will (11810) | 2.5 | 0.4 |  |  | 2.9 | 3.2 | 2.5 | 3.6 | 2.0 | guide |  |
| 39 | Talisman of Arathor (20071) | 3.3 |  |  |  | 3.3 | 2.8 | 2.3 | 2.3 | 2.8 | unvalued: unmodelled use |  |
| 40 | Ultra-Flash Shadow Reflector (18639) | 3.3 |  |  |  | 3.3 | 2.2 | 1.5 | 2.0 | 2.2 | unvalued: unmodelled use |  |
| 43 | Talisman of Arathor (21117) | 2.8 |  |  |  | 2.8 | 2.3 | 1.9 | 1.9 | 2.3 | unvalued: unmodelled use |  |
| 54 | Vigilance Charm (18370) | 1.2 |  |  |  | 1.2 | 1.4 | 1.1 | 1.2 | 1.2 | guide |  |
| 56 | Smoking Heart of the Mountain (11811) | 1.2 |  |  |  | 1.2 | 1.0 | 0.6 | 0.8 | 1.0 | guide |  |
| 59 | Bolt's Charged Eyeball (280032) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.3 | 0.3 | 0.2 | 0.3 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | -0.2 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 74 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | 0.0 | -0.0 | unvalued: unmodelled use |  |
| 75 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | 0.0 | -0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 84 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 85 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (65 of 887 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 4.3 | 28.7 |  |  | 33.0 | 33.4 | 32.6 | 32.1 | 32.0 | top, top two-hand, guide |  |
| 2 | Sorlandris, Branch of a Thousand Shapes (278477) | 19.3 |  |  |  | 19.3 | 19.3 | 16.7 | 13.2 | 13.3 | top, top two-hand |  |
| 3 | Ancient Verdict (278991) | 15.4 |  |  |  | 15.4 | 15.1 | 12.0 | 14.0 | 12.5 | top, top two-hand |  |
| 4 | Unyielding Maul (18531) | 15.0 |  |  |  | 15.0 | 14.5 | 11.8 | 14.8 | 11.4 | top, top two-hand, guide |  |
| 5 | Brutehammer of Agility (15267, suffix 370) | 13.4 |  |  |  | 13.4 | 13.8 | 12.1 | 8.4 | 7.7 | top, top two-hand |  |
| 5 | Brutehammer of the Champion (15267, suffix 990575) | 10.7 |  |  |  | 10.7 | 10.5 | 8.2 | 9.9 | 8.3 | top, top two-hand |  |
| 5 | Brutehammer of the Monkey (15267, suffix 635) | 13.6 |  |  |  | 13.6 | 13.0 | 11.3 | 8.8 | 9.1 | top, top two-hand |  |
| 6 | Fierce Mauler of Agility (15266, suffix 369) | 12.9 |  |  |  | 12.9 | 13.3 | 11.7 | 8.1 | 7.4 | top, top two-hand |  |
| 6 | Fierce Mauler of the Champion (15266, suffix 990575) | 10.7 |  |  |  | 10.7 | 10.5 | 8.2 | 9.9 | 8.3 | top, top two-hand |  |
| 6 | Fierce Mauler of the Monkey (15266, suffix 635) | 13.6 |  |  |  | 13.6 | 13.0 | 11.3 | 8.8 | 9.1 | top, top two-hand |  |
| 7 | Worldspine Maul (278427) | 13.4 |  |  |  | 13.4 | 12.7 | 10.5 | 10.2 | 11.3 | top, top two-hand, current | yes |
| 8 | Painbringer of Agility (15265, suffix 367) | 11.9 |  |  |  | 11.9 | 12.3 | 10.8 | 7.5 | 6.8 | top, top two-hand |  |
| 8 | Painbringer of the Champion (15265, suffix 990546) | 9.4 |  |  |  | 9.4 | 9.1 | 7.2 | 8.6 | 7.3 | top, top two-hand |  |
| 8 | Painbringer of the Monkey (15265, suffix 632) | 12.8 |  |  |  | 12.8 | 12.3 | 10.7 | 8.4 | 8.6 | top, top two-hand |  |
| 9 | Magus Long Staff of Agility (15276, suffix 367) | 11.9 |  |  |  | 11.9 | 12.3 | 10.8 | 7.5 | 6.8 | top, top two-hand |  |
| 9 | Magus Long Staff of the Monkey (15276, suffix 632) | 12.8 |  |  |  | 12.8 | 12.3 | 10.7 | 8.4 | 8.6 | top, top two-hand |  |
| 10 | Solstice Staff of Agility (15278, suffix 368) | 12.4 |  |  |  | 12.4 | 12.8 | 11.3 | 7.8 | 7.1 | top, top two-hand |  |
| 10 | Solstice Staff of the Monkey (15278, suffix 632) | 12.8 |  |  |  | 12.8 | 12.3 | 10.7 | 8.4 | 8.6 | top, top two-hand |  |
| 11 | Parallax (278671) | 12.8 |  |  |  | 12.8 | 10.7 | 5.8 | 8.8 | 9.2 | top, top two-hand |  |
| 12 | Impervious Giant (11921) | 12.1 |  |  |  | 12.1 | 12.6 | 6.5 | 8.2 | 9.9 | top, top two-hand, guide |  |
| 13 | Stormwraith's Talon (278220) | 10.7 |  |  |  | 10.7 | 12.3 | 6.6 | 8.3 | 9.5 | top, top one-hand |  |
| 14 | Backbreaker of Agility (15264, suffix 366) | 11.4 |  |  |  | 11.4 | 11.8 | 10.4 | 7.2 | 6.6 | top |  |
| 14 | Backbreaker of the Champion (15264, suffix 990516) | 9.1 |  |  |  | 9.1 | 8.9 | 7.0 | 8.4 | 7.1 | top |  |
| 14 | Backbreaker of the Monkey (15264, suffix 629) | 12.1 |  |  |  | 12.1 | 11.6 | 10.0 | 7.9 | 8.1 | top |  |
| 15 | Greenhammer (279261) | 11.3 |  |  |  | 11.3 | 11.9 | 5.8 | 7.3 | 8.4 | top, top one-hand, guide |  |
| 16 | Soulrip Staff (278229) | 11.8 |  |  |  | 11.8 | 11.9 | 9.7 | 8.7 | 9.6 | top, top two-hand |  |
| 17 | Diviner Long Staff of Agility (15274, suffix 364) | 10.5 |  |  |  | 10.5 | 10.8 | 9.5 | 6.6 | 6.0 | top |  |
| 17 | Diviner Long Staff of the Monkey (15274, suffix 626) | 11.3 |  |  |  | 11.3 | 10.9 | 9.4 | 7.4 | 7.5 | top |  |
| 18 | Thaumaturgist Staff of Agility (15275, suffix 365) | 11.0 |  |  |  | 11.0 | 11.3 | 10.0 | 6.9 | 6.3 | top |  |
| 18 | Thaumaturgist Staff of the Monkey (15275, suffix 626) | 11.3 |  |  |  | 11.3 | 10.9 | 9.4 | 7.4 | 7.5 | top |  |
| 19 | Lord Valthalak's Staff of Command (22335) | 10.4 |  |  |  | 10.4 | 11.3 | 4.9 | 7.3 | 8.9 | top |  |
| 20 | Ironbark Staff (20069) | 10.9 |  |  |  | 10.9 | 11.0 | 9.2 | 8.3 | 9.0 | top |  |
| 21 | Abysswalker Greathammer (280206) | 10.2 | 0.6 |  |  | 10.8 | 10.2 | 8.4 | 8.6 | 9.5 | top, top two-hand |  |
| 22 | Enchanted Battlehammer (12776) | 8.3 |  |  |  | 8.3 | 10.7 | 0.2 | 5.3 | 7.1 | top |  |
| 23 | Royal Mallet of Agility (15263, suffix 363) | 10.0 |  |  |  | 10.0 | 10.3 | 9.1 | 6.3 | 5.7 | top |  |
| 24 | The Unstoppable Force (19323) | 10.3 |  |  |  | 10.3 | 10.3 | 8.7 | 7.8 | 8.5 | top, guide: unmodelled chance on hit |  |
| 26 | Wild Malleus (260215) | 10.1 |  |  |  | 10.1 | 10.0 | 8.5 | 7.2 | 7.3 | top |  |
| 27 | Ironfoe (11684) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | 10.0 | 10.0 | top one-hand, top |  |
| 28 | Copper Plated Pipe (275701) | 9.5 |  |  |  | 9.5 | 10.0 | 8.9 | 6.0 | 5.5 | top |  |
| 29 | Shadowblade (2163) | 6.5 | 2.1 |  |  | 8.5 | 9.7 | 4.3 | 6.2 | 6.9 | top one-hand |  |
| 33 | Dream's Divide (279513) | 7.8 |  |  |  | 7.8 | 9.1 | 2.8 | 5.6 | 6.6 | top one-hand |  |
| 34 | Secare'alas, Edge of Shattering Skies (278461) | 7.6 | 0.5 |  |  | 8.0 | 9.0 | 2.1 | 5.4 | 6.8 | top one-hand |  |
| 37 | Bandalar's Grasp (278209) | 6.8 |  |  |  | 6.8 | 8.5 | 1.7 | 5.0 | 5.8 | top one-hand |  |
| 38 | Mastersmith's Hammer (18048) | 7.3 |  |  |  | 7.3 | 8.5 | 2.4 | 5.2 | 6.2 | top one-hand |  |
| 39 | Edge of Obsession (278670) | 8.3 |  |  |  | 8.3 | 8.3 | 7.2 | 5.4 | 5.2 | top one-hand |  |
| 41 | Vilerend Slicer (11603) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | top one-hand, top |  |
| 43 | Sentinel's Blade (19546) | 7.6 |  |  |  | 7.6 | 7.6 | 6.6 | 4.9 | 4.7 | top one-hand |  |
| 44 | Bagh Nakh (250618) | 7.6 |  |  |  | 7.6 | 7.6 | 6.6 | 4.9 | 4.7 | top one-hand |  |
| 45 | Scarlet Kris (5267) | 7.6 |  |  |  | 7.6 | 7.2 | 6.3 | 4.9 | 5.0 | top one-hand |  |
| 48 | Lefty's Brass Knuckle (22317) | 6.7 |  |  |  | 6.7 | 7.0 | 6.1 | 4.6 | 4.2 | top one-hand |  |
| 51 | Felstriker (12590) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | top one-hand |  |
| 65 | Spire of the Stoneshaper (12532) | 6.0 |  |  |  | 6.0 | 5.7 | 4.5 | 4.4 | 5.1 | unvalued: unmodelled use |  |
| 133 | Fist of Stone (17733) | 3.1 |  |  |  | 3.1 | 2.6 | 2.1 | 2.1 | 2.5 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Staff (10698) | 2.2 |  |  |  | 2.2 | 2.6 | 2.0 | 2.3 | 2.2 | unvalued: unmodelled use |  |
| 158 | Hammer of the Titans (12796) | 1.8 |  |  |  | 1.8 | 2.1 | 1.6 | 1.8 | 1.8 | unvalued: unmodelled chance on hit |  |
| 172 | Fist of the Damned (10804) | 1.3 |  |  |  | 1.3 | 1.4 | 1.0 | 1.6 | 0.8 | unvalued: unmodelled chance on hit |  |
| 176 | Eskhandar's Right Claw (18203) | 0.0 | 0.6 |  | 0.9 | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | set partner |  |
| 190 | Enchanted Azsharite Felbane Dagger (10697) | 1.0 |  |  |  | 1.0 | 1.2 | 0.9 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 205 | Fist of Stone (17943) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | 0.5 | 0.6 | unvalued: unmodelled chance on hit |  |
| 215 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 218 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 220 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 223 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of Agility (15941, suffix 358) | 7.6 |  |  |  | 7.6 | 7.9 | 6.9 | 4.8 | 4.4 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.3 |  |  |  | 8.3 | 8.0 | 6.9 | 5.4 | 5.5 | top |  |
| 2 | Master's Rod of Agility (15942, suffix 358) | 7.6 |  |  |  | 7.6 | 7.9 | 6.9 | 4.8 | 4.4 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 8.3 |  |  |  | 8.3 | 8.0 | 6.9 | 5.4 | 5.5 | top |  |
| 3 | Eternal Rod of Agility (15989, suffix 358) | 7.6 |  |  |  | 7.6 | 7.9 | 6.9 | 4.8 | 4.4 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 8.3 |  |  |  | 8.3 | 8.0 | 6.9 | 5.4 | 5.5 | top |  |
| 4 | Elegant Scepter of Agility (15940, suffix 267) | 7.2 |  |  |  | 7.2 | 7.4 | 6.5 | 4.5 | 4.1 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 7.6 |  |  |  | 7.6 | 7.2 | 6.3 | 4.9 | 5.0 | top |  |
| 5 | Bonecaster's Star of Agility (15986, suffix 267) | 7.2 |  |  |  | 7.2 | 7.4 | 6.5 | 4.5 | 4.1 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 7.6 |  |  |  | 7.6 | 7.2 | 6.3 | 4.9 | 5.0 | top |  |
| 6 | Astral Orb of Agility (15987, suffix 267) | 7.2 |  |  |  | 7.2 | 7.4 | 6.5 | 4.5 | 4.1 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 7.6 |  |  |  | 7.6 | 7.2 | 6.3 | 4.9 | 5.0 | top |  |
| 7 | Resplendent Orb of Agility (15988, suffix 267) | 7.2 |  |  |  | 7.2 | 7.4 | 6.5 | 4.5 | 4.1 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 7.6 |  |  |  | 7.6 | 7.2 | 6.3 | 4.9 | 5.0 | top |  |
| 8 | Tome of Knowledge (13385) | 7.0 |  |  |  | 7.0 | 7.0 | 6.0 | 4.9 | 5.0 | top |  |
| 9 | Mystical Orb of Agility (15938, suffix 212) | 6.7 |  |  |  | 6.7 | 6.9 | 6.1 | 4.2 | 3.8 | top |  |
| 9 | Mystical Orb of the Monkey (15938, suffix 608) | 6.8 |  |  |  | 6.8 | 6.5 | 5.7 | 4.4 | 4.5 | top |  |
| 10 | Councillor's Scepter of Agility (15939, suffix 212) | 6.7 |  |  |  | 6.7 | 6.9 | 6.1 | 4.2 | 3.8 | top |  |
| 10 | Councillor's Scepter of the Monkey (15939, suffix 608) | 6.8 |  |  |  | 6.8 | 6.5 | 5.7 | 4.4 | 4.5 | top |  |
| 11 | Opulent Scepter of Agility (15984, suffix 212) | 6.7 |  |  |  | 6.7 | 6.9 | 6.1 | 4.2 | 3.8 | top |  |
| 11 | Opulent Scepter of the Monkey (15984, suffix 608) | 6.8 |  |  |  | 6.8 | 6.5 | 5.7 | 4.4 | 4.5 | top |  |
| 12 | Arachnidian Branch of Agility (15985, suffix 212) | 6.7 |  |  |  | 6.7 | 6.9 | 6.1 | 4.2 | 3.8 | top |  |
| 12 | Arachnidian Branch of the Monkey (15985, suffix 608) | 6.8 |  |  |  | 6.8 | 6.5 | 5.7 | 4.4 | 4.5 | top |  |
| 13 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 6.8 |  |  |  | 6.8 | 6.5 | 5.7 | 4.4 | 4.5 | top |  |
| 14 | Duskwoven Branch of the Monkey (15936, suffix 608) | 6.8 |  |  |  | 6.8 | 6.5 | 5.7 | 4.4 | 4.5 | top |  |
| 15 | Skull of Burning Shadows (13524) | 5.7 |  |  |  | 5.7 | 6.3 | 0.7 | 3.6 | 4.6 | top |  |
| 16 | Gossamer Rod of Agility (7557, suffix 173) | 5.7 |  |  |  | 5.7 | 5.9 | 5.2 | 3.6 | 3.3 | top |  |
| 16 | Gossamer Rod of the Monkey (7557, suffix 605) | 6.0 |  |  |  | 6.0 | 5.8 | 5.0 | 3.9 | 4.0 | top |  |
| 17 | Bloodwoven Rod of Agility (15982, suffix 173) | 5.7 |  |  |  | 5.7 | 5.9 | 5.2 | 3.6 | 3.3 | top |  |
| 17 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 6.0 |  |  |  | 6.0 | 5.8 | 5.0 | 3.9 | 4.0 | top |  |
| 18 | Gaea's Scepter of Agility (15983, suffix 173) | 5.7 |  |  |  | 5.7 | 5.9 | 5.2 | 3.6 | 3.3 | top |  |
| 18 | Gaea's Scepter of the Monkey (15983, suffix 605) | 6.0 |  |  |  | 6.0 | 5.8 | 5.0 | 3.9 | 4.0 | top |  |
| 19 | Cloud Stone (17737) | 3.6 |  |  |  | 3.6 | 5.1 | 0.4 | 2.2 | 3.1 | top |  |
| 20 | Drakestone of the Falcon (10796, suffix 441) | 4.8 |  |  |  | 4.8 | 5.0 | 4.5 | 3.0 | 2.8 | top |  |
| 21 | Insurgent's Manifesto (271932) | 4.8 |  |  |  | 4.8 | 4.1 | 3.5 | 3.3 | 4.0 | top |  |
| 23 | Despair's End (278405) | 4.3 |  |  |  | 4.3 | 3.8 | 3.2 | 3.0 | 3.6 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 2.8 |  |  |  | 2.8 | 2.3 | 1.9 | 1.9 | 2.3 | unvalued: unmodelled use |  |
| 33 | Ancient Cornerstone Grimoire (17067) | 2.4 |  |  |  | 2.4 | 2.3 | 1.9 | 1.7 | 2.0 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 2.2 |  |  |  | 2.2 | 2.0 | 1.8 | 1.5 | 1.9 | unvalued: unmodelled use |  |
| 64 | Testament of Hope (13315) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -7.2 |  |  |  | -7.2 | -7.3 | -6.4 | -4.5 | -4.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | top, current | yes |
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

