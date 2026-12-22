# Shortlist: druid_bear_balanced

Made 2026-12-21 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c2dca2d52dc805da81db`, in 2s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Final set: hit 6.9% (below 8% hit), Defense 400.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 6.2134, Hit 4.1206, Crit 4.1058, MeleeHaste 3.0691, Expertise 2.9263, Defense 1.6776
- below 8% hit: Hit 10.2768, Expertise 8.4375, MeleeHaste 4.0915, Crit 4.0842, Dodge 2.8484, Defense 1.4058
- above 8% hit: Dodge 5.5265, Crit 3.0268, Defense 1.6594, Hit -1.1508, Agility 0.5989, Expertise -0.5982
- below 440 Defense: Dodge 6.4155, Expertise 6.0118, Crit 5.2820, Hit 4.2808, MeleeHaste 2.2992, Defense 1.2766
- above 440 Defense: Dodge 8.8020, Hit 3.4309, MeleeHaste 3.1472, Crit 2.7553, Expertise 2.3125, Defense 1.6657

## head (36 of 1250 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 75.5 |  |  | 7.7 | 83.2 | 82.5 | 81.8 | 87.2 | 89.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Roostkeeper's Visage (278273) | 75.7 |  |  |  | 75.7 | 84.8 | 72.0 | 84.0 | 79.2 | top |  |
| 3 | Mask of the Dreadmother (278936) | 74.0 |  |  |  | 74.0 | 78.1 | 75.1 | 75.7 | 83.2 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 66.8 |  |  |  | 66.8 | 78.0 | 62.9 | 72.9 | 74.4 | top |  |
| 5 | Feralheart Faceguard (226801) | 62.9 |  |  | 2.5 | 65.4 | 71.3 | 65.8 | 71.1 | 74.3 | top, guide |  |
| 6 | Outlaw's Collar (279253) | 62.4 |  |  |  | 62.4 | 68.9 | 63.8 | 69.1 | 73.1 | top, guide |  |
| 7 | Mask of Festering Madness (278237) | 60.9 |  |  |  | 60.9 | 72.8 | 56.9 | 60.4 | 72.5 | top |  |
| 8 | Starsong Circlet (278457) | 53.0 |  |  |  | 53.0 | 67.9 | 42.1 | 60.2 | 53.5 | top |  |
| 9 | Mask of the Unforgiven (13404) | 54.1 |  |  |  | 54.1 | 67.7 | 42.1 | 57.9 | 53.3 | top, guide |  |
| 10 | Warbear Helm (252485) | 56.8 |  |  |  | 56.8 | 64.1 | 58.4 | 63.6 | 66.7 | top, guide |  |
| 11 | Grovekeeper Antlers (280992) | 56.2 |  |  | 0.3 | 56.5 | 62.5 | 57.5 | 60.0 | 65.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Grovekeeper Cowl (280998) | 50.1 |  |  | 3.3 | 53.4 | 64.3 | 47.7 | 61.0 | 55.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Feralheart Cap (226792) | 53.0 |  |  | 2.5 | 55.5 | 60.5 | 55.6 | 58.8 | 62.7 | top |  |
| 14 | Shadowcraft Cap (16707) | 47.9 |  |  | 2.8 | 50.7 | 55.7 | 53.0 | 52.7 | 61.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Bone Ring Helm (14539) | 52.9 |  |  |  | 52.9 | 57.7 | 53.5 | 59.2 | 58.7 | top, guide |  |
| 16 | Shapeshifter's Helm (270117) | 50.4 |  |  |  | 50.4 | 51.8 | 52.2 | 47.8 | 59.2 | top |  |
| 17 | Tattered Leather Hood (18698) | 46.4 |  |  |  | 46.4 | 57.6 | 42.7 | 52.1 | 53.2 | top, guide |  |
| 18 | Cowl of Winter's Grace (278313) | 48.3 |  |  |  | 48.3 | 52.7 | 46.7 | 56.7 | 49.7 | top |  |
| 19 | Ghostshroud (11925) | 47.4 |  |  |  | 47.4 | 51.6 | 48.9 | 48.4 | 56.6 | top |  |
| 20 | Eye of Rend (12587) | 47.6 |  |  |  | 47.6 | 55.0 | 42.7 | 55.3 | 47.6 | top |  |
| 21 | Felhide Cap (18325) | 46.5 |  |  |  | 46.5 | 48.7 | 48.0 | 45.6 | 54.8 | top |  |
| 22 | Stormrage Cover (16900) | 49.2 |  |  |  | 49.2 | 51.9 | 47.1 | 54.3 | 49.8 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Supreme Crown of the Champion (15439, suffix 990575) | 48.0 |  |  |  | 48.0 | 50.9 | 47.6 | 52.1 | 50.7 | top |  |
| 23 | Supreme Crown of the Monkey (15439, suffix 638) | 43.8 |  |  |  | 43.8 | 48.2 | 46.2 | 45.7 | 54.1 | top |  |
| 24 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 47.6 |  |  |  | 47.6 | 50.5 | 47.2 | 51.7 | 50.3 | top |  |
| 26 | Grand Crown of the Champion (15193, suffix 990575) | 47.5 |  |  |  | 47.5 | 50.3 | 47.0 | 51.5 | 50.1 | top |  |
| 28 | Grovekeeper Cover (280977) | 44.2 |  |  | 0.0 | 44.3 | 48.6 | 43.8 | 51.0 | 46.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Feralheart Headdress (226786) | 41.3 |  |  | 2.5 | 43.8 | 47.1 | 42.1 | 50.3 | 44.4 | set partner |  |
| 30 | Defias Enforcer's Mask (287019) | 40.1 |  |  |  | 40.1 | 50.1 | 36.1 | 49.6 | 42.1 | guide: set not in the sim |  |
| 34 | Feralheart Cowl (226773) | 41.1 |  |  | 2.5 | 43.6 | 46.8 | 41.6 | 49.8 | 43.9 | set partner |  |
| 57 | Wildheart Cowl (16720) | 33.7 |  |  | 2.9 | 36.6 | 39.3 | 35.5 | 40.3 | 37.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Mask (16698) | 21.9 |  |  | 2.5 | 24.5 | 27.0 | 24.1 | 28.6 | 25.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Crown (16693) | 20.8 |  |  | 2.5 | 23.3 | 25.5 | 22.9 | 26.9 | 24.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Crown (16686) | 19.4 |  |  | 2.5 | 21.9 | 23.7 | 21.3 | 24.6 | 22.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 11.9 |  |  |  | 11.9 | 12.4 | 11.5 | 12.5 | 12.1 | unvalued: set not in the sim |  |
| 132 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 25.9 |  |  |  | 25.9 | 24.2 | 25.6 | 28.7 | 30.6 | top |  |
| 2 | Hunter's Trophy (278980) | 18.0 |  |  |  | 18.0 | 29.9 | 11.6 | 18.3 | 23.0 | top, current | yes |
| 3 | Great Bear's Mark (278323) | 22.5 |  |  |  | 22.5 | 29.6 | 19.1 | 27.7 | 23.7 | top |  |
| 4 | Gorget of Remorse (278475) | 16.6 |  |  |  | 16.6 | 28.7 | 10.1 | 23.7 | 17.2 | top |  |
| 5 | Horn of Ve'han (275736) | 19.0 |  |  |  | 19.0 | 27.1 | 12.4 | 19.7 | 19.2 | top, guide |  |
| 6 | Locket of Forbidden Love (279498) | 19.0 |  |  |  | 19.0 | 26.3 | 15.6 | 24.2 | 21.6 | top |  |
| 7 | Talisman of Evasion (13177) | 20.0 |  |  |  | 20.0 | 15.3 | 20.3 | 16.0 | 25.8 | top, guide |  |
| 8 | Amulet of the Darkmoon (19491) | 16.5 |  |  |  | 16.5 | 19.2 | 19.0 | 14.8 | 25.3 | top, guide |  |
| 9 | Evil Eye Pendant (18381) | 18.8 |  |  |  | 18.8 | 17.4 | 20.6 | 12.6 | 24.7 | top, guide |  |
| 10 | Onyxia Tooth Pendant (18404) | 15.9 |  |  |  | 15.9 | 23.5 | 10.8 | 17.7 | 16.9 | top |  |
| 11 | Skywarden Pendant (278298) | 15.4 |  |  |  | 15.4 | 22.9 | 11.5 | 14.8 | 20.0 | top |  |
| 12 | Medallion of Grand Marshal Morris (13091) | 20.4 |  |  |  | 20.4 | 18.7 | 20.5 | 18.2 | 21.2 | top, guide |  |
| 13 | Verek's Collar (11755) | 16.3 |  |  |  | 16.3 | 13.5 | 15.7 | 17.1 | 19.7 | top |  |
| 14 | Sentinel's Medallion (19538) | 12.3 |  |  |  | 12.3 | 14.3 | 14.6 | 11.4 | 19.5 | top |  |
| 15 | Eskhandar's Collar (18205) | 12.8 |  |  | 2.1 | 14.9 | 17.1 | 13.9 | 19.1 | 14.9 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 10.9 |  |  |  | 10.9 | 19.0 | 6.2 | 14.4 | 11.8 | top |  |
| 17 | Beads of Ogre Might (22150) | 10.4 |  |  |  | 10.4 | 18.1 | 5.1 | 12.4 | 10.5 | top, guide |  |
| 18 | Star of Mystaria (12103) | 9.1 |  |  |  | 9.1 | 18.1 | 2.5 | 11.0 | 9.0 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 13.2 |  |  |  | 13.2 | 16.0 | 14.5 | 15.0 | 18.1 | top |  |
| 20 | Whisperchain Amulet (278453) | 14.7 |  |  |  | 14.7 | 15.3 | 12.8 | 17.8 | 13.1 | top |  |
| 21 | Riptide Pendant (278933) | 13.3 |  |  |  | 13.3 | 15.6 | 12.1 | 17.1 | 13.1 | top |  |
| 22 | Mark of Captivity (287024) | 15.8 |  |  |  | 15.8 | 16.4 | 15.9 | 16.6 | 17.0 | top |  |
| 23 | Shockseed Amulet (278546) | 12.1 |  |  |  | 12.1 | 13.7 | 11.0 | 16.6 | 11.7 | top |  |
| 24 | Prismatic Pendant of Eluding (12048, suffix 1773) | 10.4 |  |  |  | 10.4 | 7.4 | 10.9 | 8.6 | 16.6 | top |  |
| 24 | Prismatic Pendant of the Champion (12048, suffix 990417) | 13.0 |  |  |  | 13.0 | 14.3 | 13.2 | 14.8 | 14.3 | top |  |
| 24 | Prismatic Pendant of the Defender (12048, suffix 990423) | 13.1 |  |  |  | 13.1 | 13.8 | 13.5 | 14.6 | 14.5 | top |  |
| 25 | Jungle Necklace of Eluding (12046, suffix 1769) | 10.0 |  |  |  | 10.0 | 6.9 | 10.3 | 8.4 | 15.8 | top |  |
| 25 | Jungle Necklace of the Defender (12046, suffix 990424) | 12.6 |  |  |  | 12.6 | 13.1 | 12.9 | 13.8 | 13.8 | top |  |
| 26 | Sentinel's Medallion (19539) | 9.8 |  |  |  | 9.8 | 11.4 | 11.7 | 9.2 | 15.6 | top |  |
| 27 | Pendant of Celerity (22340) | 8.8 |  |  |  | 8.8 | 15.3 | 4.8 | 6.7 | 12.1 | top |  |
| 29 | Vermilion Necklace of the Defender (12027, suffix 990424) | 12.6 |  |  |  | 12.6 | 13.1 | 12.9 | 13.8 | 13.8 | top |  |
| 30 | Granite Necklace of the Defender (12036, suffix 990424) | 12.6 |  |  |  | 12.6 | 13.1 | 12.9 | 13.8 | 13.8 | top |  |
| 30 | Granite Necklace of the Monkey (12036, suffix 611) | 9.9 |  |  |  | 9.9 | 11.8 | 11.6 | 10.2 | 15.2 | top |  |
| 39 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 12.1 |  |  |  | 12.1 | 12.4 | 12.3 | 13.0 | 13.2 | top |  |
| 41 | Obsidian Pendant of the Defender (12035, suffix 990244) | 12.1 |  |  |  | 12.1 | 12.4 | 12.3 | 13.0 | 13.2 | top |  |
| 69 | Lei of Lilies (1315) | 5.2 |  |  |  | 5.2 | 6.7 | 5.6 | 7.8 | 6.5 | unvalued: unmodelled use |  |

## shoulder (37 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 65.1 |  |  | 7.7 | 72.8 | 76.7 | 73.8 | 75.2 | 80.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 66.7 |  |  |  | 66.7 | 69.3 | 67.6 | 67.5 | 74.2 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 56.4 |  |  | 7.7 | 64.1 | 67.4 | 64.7 | 66.6 | 70.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Highlander's Leather Shoulders (20059) | 52.9 |  |  | 2.4 | 55.3 | 60.6 | 55.9 | 58.0 | 65.9 | top |  |
| 5 | Theramore Pauldrons (271955) | 51.0 |  |  |  | 51.0 | 54.8 | 53.0 | 50.7 | 62.3 | top |  |
| 6 | Feralheart Pauldrons (226798) | 52.0 |  |  | 2.5 | 54.5 | 57.9 | 54.5 | 57.1 | 60.6 | top, guide |  |
| 7 | Spaulders of Lost Paths (278421) | 49.2 |  |  |  | 49.2 | 59.5 | 46.2 | 50.9 | 58.1 | top |  |
| 8 | Highlander's Lizardhide Shoulders (20060) | 50.3 |  |  | 1.0 | 51.3 | 56.3 | 51.0 | 55.2 | 59.3 | top |  |
| 9 | Twin Fang Mantle (278660) | 50.7 |  |  |  | 50.7 | 58.7 | 48.8 | 53.2 | 58.0 | top |  |
| 10 | Grovekeeper Mantle (280993) | 49.9 |  |  | 0.3 | 50.2 | 55.6 | 50.8 | 54.7 | 56.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Spaulders (16708) | 39.8 |  |  | 2.8 | 42.6 | 46.9 | 44.0 | 41.3 | 52.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Wyrmtongue Shoulders (13358) | 40.9 |  |  |  | 40.9 | 44.2 | 43.5 | 39.7 | 51.7 | top |  |
| 13 | Auroral Epaulets (278607) | 37.3 |  |  |  | 37.3 | 51.3 | 24.9 | 38.9 | 35.8 | top |  |
| 14 | Truestrike Shoulders (12927) | 38.4 |  |  |  | 38.4 | 50.6 | 29.7 | 42.5 | 38.8 | top, guide |  |
| 15 | Golden Mantle of the Dawn (19058) | 43.0 |  |  |  | 43.0 | 48.0 | 44.0 | 47.0 | 50.1 | top |  |
| 16 | Grovekeeper Shoulderpads (280999) | 40.5 |  |  | 3.3 | 43.7 | 46.7 | 42.4 | 49.2 | 44.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Grovekeeper Mantle (273890) | 43.2 |  |  | 0.3 | 43.5 | 48.3 | 43.9 | 47.6 | 49.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 18 | Spaulders of the Unseen (13116) | 38.4 |  |  |  | 38.4 | 41.2 | 40.7 | 36.5 | 48.4 | top |  |
| 19 | Feralheart Epaulets (226790) | 40.7 |  |  | 2.5 | 43.2 | 46.6 | 43.1 | 45.6 | 48.0 | top |  |
| 20 | Sunken Spaulders (278442) | 41.6 |  |  |  | 41.6 | 44.8 | 39.7 | 47.8 | 42.0 | top |  |
| 21 | Feralheart Spaulders (226778) | 36.2 |  |  | 2.5 | 38.7 | 47.4 | 32.6 | 42.7 | 39.3 | top |  |
| 22 | Stormshroud Shoulders (15058) | 40.4 |  |  | 1.1 | 41.5 | 40.8 | 39.5 | 47.3 | 44.5 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 23 | Mantle of Malignant Ascension (279482) | 41.6 |  |  |  | 41.6 | 44.5 | 39.5 | 47.1 | 41.6 | top |  |
| 24 | Death's Clutch (14503) | 39.6 |  |  |  | 39.6 | 46.6 | 36.9 | 41.2 | 44.6 | top |  |
| 25 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 37.4 |  |  |  | 37.4 | 40.9 | 38.2 | 39.6 | 45.2 | top, guide |  |
| 26 | Dark Warder's Pauldrons (22241) | 37.2 |  |  |  | 37.2 | 40.4 | 38.6 | 36.5 | 45.2 | top |  |
| 27 | Grovekeeper Pauldrons (280976) | 38.8 |  |  | 0.0 | 38.8 | 42.3 | 38.3 | 44.2 | 40.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Grovekeeper Shoulderpads (273886) | 35.7 |  |  | 3.3 | 39.0 | 41.5 | 37.7 | 43.8 | 39.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 31 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 39.3 |  |  |  | 39.3 | 41.8 | 38.8 | 42.8 | 41.4 | top |  |
| 43 | Feralheart Mantle (226785) | 32.3 |  |  | 2.5 | 34.8 | 37.5 | 34.2 | 39.0 | 36.4 | set partner |  |
| 45 | Grovekeeper Pauldrons (273894) | 34.0 |  |  | 0.0 | 34.1 | 37.1 | 33.6 | 38.8 | 35.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Defias Enforcer's Shoulderpads (276741) | 33.6 |  |  |  | 33.6 | 37.0 | 32.5 | 38.7 | 34.7 | unvalued: set not in the sim |  |
| 56 | Wildheart Spaulders (16718) | 29.1 |  |  | 2.9 | 32.0 | 34.2 | 31.3 | 35.3 | 33.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Mantle (16701) | 19.9 |  |  | 2.5 | 22.4 | 24.9 | 22.2 | 26.3 | 23.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Mantle (16689) | 15.8 |  |  | 2.5 | 18.3 | 19.5 | 17.7 | 20.1 | 18.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Mantle (16695) | 14.6 |  |  | 2.5 | 17.1 | 18.1 | 16.5 | 18.4 | 17.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Twilight Cultist Mantle (20406) | 10.9 |  |  |  | 10.9 | 11.4 | 10.6 | 11.5 | 11.1 | unvalued: set not in the sim |  |

## back (29 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 34.2 |  |  |  | 34.2 | 43.5 | 28.2 | 39.5 | 34.4 | top |  |
| 2 | Regent's Veil (278550) | 33.3 |  |  |  | 33.3 | 42.2 | 28.2 | 37.8 | 35.2 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 28.5 |  |  |  | 28.5 | 39.0 | 24.1 | 27.7 | 36.2 | top, guide |  |
| 4 | Shifting Cloak (18511) | 27.4 |  |  |  | 27.4 | 26.2 | 29.0 | 26.3 | 38.0 | top |  |
| 5 | Cloak of the Unerring (278412) | 27.6 |  |  |  | 27.6 | 37.0 | 22.9 | 29.9 | 31.3 | top |  |
| 6 | Eskhandar's Pelt (18204) | 24.6 |  |  | 2.1 | 26.7 | 35.1 | 20.2 | 31.1 | 26.0 | top |  |
| 7 | Stalwart Cloak (272415) | 23.3 |  |  |  | 23.3 | 32.1 | 17.6 | 28.1 | 25.2 | top, guide |  |
| 8 | Phantom Commander Cloak (278259) | 21.7 |  |  |  | 21.7 | 23.2 | 24.2 | 17.0 | 31.0 | top |  |
| 9 | Redoubt Cloak (18495) | 28.1 |  |  |  | 28.1 | 28.7 | 28.3 | 29.6 | 30.0 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 23.6 |  |  |  | 23.6 | 26.7 | 24.7 | 24.6 | 29.4 | top |  |
| 11 | Drape of the Black Thorn (278215) | 23.9 |  |  |  | 23.9 | 27.0 | 22.7 | 29.2 | 24.3 | top |  |
| 12 | Astral Veil (278539) | 20.2 |  |  |  | 20.2 | 28.7 | 14.1 | 23.2 | 20.4 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 23.0 |  |  |  | 23.0 | 26.2 | 23.6 | 25.6 | 28.4 | top, guide |  |
| 14 | Howler's Furs (272414) | 20.0 |  |  |  | 20.0 | 28.4 | 14.4 | 22.7 | 20.4 | top, guide |  |
| 15 | Shadow Prowler's Cloak (22269) | 20.7 |  |  |  | 20.7 | 23.0 | 22.9 | 19.9 | 28.4 | top |  |
| 16 | Fel Cape (279269) | 21.9 |  |  |  | 21.9 | 24.6 | 21.2 | 27.7 | 22.7 | top |  |
| 17 | Decayer's Drape (278270) | 19.6 |  |  |  | 19.6 | 26.8 | 13.4 | 22.4 | 19.1 | top |  |
| 18 | Bloodmoon Cloak (12967) | 22.8 |  |  |  | 22.8 | 24.5 | 23.3 | 26.5 | 25.0 | top |  |
| 19 | Predator's Shroud (287044) | 20.9 |  |  |  | 20.9 | 23.8 | 22.2 | 22.9 | 26.3 | top |  |
| 20 | Chromatic Cloak (18509) | 23.0 |  |  |  | 23.0 | 23.2 | 20.5 | 25.6 | 20.0 | top |  |
| 21 | The Emperor's New Cape (11930) | 20.3 |  |  |  | 20.3 | 23.2 | 21.7 | 23.0 | 25.5 | top |  |
| 22 | Cloak of Warding (18413) | 23.4 |  |  |  | 23.4 | 22.9 | 21.4 | 23.2 | 25.0 | top, guide |  |
| 23 | Cloak of the Honor Guard (20073) | 21.2 |  |  |  | 21.2 | 24.2 | 21.5 | 23.5 | 24.6 | top |  |
| 24 | Pale Moon Cloak (18734) | 21.6 |  |  |  | 21.6 | 24.6 | 18.7 | 23.8 | 21.1 | top |  |
| 25 | Cape of the Black Baron (13340) | 17.7 |  |  |  | 17.7 | 19.1 | 19.1 | 14.8 | 23.8 | top |  |
| 26 | Cloak of the Tidemistress (276737) | 18.2 |  |  |  | 18.2 | 23.7 | 15.3 | 22.5 | 20.1 | top |  |
| 27 | Blisterbane Wrap (12552) | 18.1 |  |  |  | 18.1 | 18.6 | 19.2 | 15.1 | 23.6 | top |  |
| 28 | Phantasmal Cloak (18689) | 19.6 |  |  |  | 19.6 | 22.4 | 18.8 | 23.5 | 21.7 | top |  |
| 35 | Adventurer's Cape of the Defender (10258, suffix 990424) | 20.0 |  |  |  | 20.0 | 20.8 | 20.0 | 21.5 | 21.3 | top |  |

## chest (36 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 79.9 |  |  | 7.7 | 87.6 | 92.7 | 88.6 | 91.1 | 96.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Dreambound Husk (278429) | 85.5 |  |  |  | 85.5 | 89.1 | 85.5 | 85.4 | 93.5 | top |  |
| 3 | Scarletfang Vest (278935) | 67.9 |  |  |  | 67.9 | 89.3 | 57.2 | 65.2 | 81.7 | top |  |
| 4 | Tunic of the Restless (278449) | 73.6 |  |  |  | 73.6 | 85.9 | 69.1 | 72.8 | 86.4 | top |  |
| 5 | Feralheart Armor (226804) | 73.1 |  |  | 2.5 | 75.6 | 81.6 | 75.4 | 81.2 | 85.3 | top, guide |  |
| 6 | Breastplate of Bloodthirst (12757) | 68.0 |  |  |  | 68.0 | 80.5 | 65.6 | 68.8 | 81.8 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 69.1 |  |  |  | 69.1 | 80.8 | 63.2 | 72.9 | 75.9 | top |  |
| 8 | Grovekeeper Leathers (280994) | 68.3 |  |  | 0.3 | 68.6 | 75.4 | 70.4 | 71.5 | 80.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Grovekeeper Vest (281000) | 58.6 |  |  | 3.3 | 61.9 | 74.7 | 54.2 | 69.5 | 63.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 60.9 |  |  |  | 60.9 | 69.8 | 58.2 | 55.8 | 74.2 | top |  |
| 11 | Shadowcraft Tunic (16721) | 55.5 |  |  | 2.8 | 58.3 | 67.4 | 56.9 | 57.7 | 70.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Songbird Blouse (13378) | 62.4 |  |  |  | 62.4 | 66.0 | 63.0 | 64.7 | 69.3 | top, guide |  |
| 13 | Feralheart Tunic (226795) | 58.9 |  |  | 2.5 | 61.4 | 66.5 | 61.1 | 65.3 | 68.3 | top |  |
| 14 | Ghansurok Hide Tunic (275708) | 51.0 |  |  |  | 51.0 | 55.0 | 54.1 | 49.7 | 63.3 | top |  |
| 15 | Hyena Hide Jerkin (18478) | 54.6 |  |  |  | 54.6 | 56.3 | 56.1 | 53.4 | 62.6 | top |  |
| 16 | Timbermaw Tunic (252484) | 55.5 |  |  |  | 55.5 | 59.3 | 54.6 | 54.7 | 61.7 | top, guide |  |
| 17 | Grovekeeper Chestguard (280974) | 53.6 |  |  | 0.0 | 53.7 | 58.6 | 53.0 | 61.4 | 56.6 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 55.0 |  |  |  | 55.0 | 58.3 | 54.4 | 59.7 | 57.9 | top |  |
| 18 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 50.0 |  |  |  | 50.0 | 54.7 | 52.2 | 52.3 | 60.4 | top |  |
| 19 | Supreme Breastplate of the Champion (15442, suffix 990595) | 55.0 |  |  |  | 55.0 | 58.3 | 54.4 | 59.7 | 57.9 | top |  |
| 19 | Supreme Breastplate of the Monkey (15442, suffix 638) | 50.0 |  |  |  | 50.0 | 54.7 | 52.2 | 52.3 | 60.4 | top |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 53.9 |  |  |  | 53.9 | 56.9 | 53.2 | 58.3 | 56.6 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 49.6 |  |  |  | 49.6 | 54.3 | 51.9 | 51.9 | 60.0 | top |  |
| 21 | Defias Enforcer's Chest (287020) | 48.8 |  |  |  | 48.8 | 53.1 | 50.7 | 48.3 | 59.3 | top, unvalued: set not in the sim |  |
| 22 | Feralheart Embrace (226783) | 49.3 |  |  | 2.5 | 51.8 | 55.9 | 49.6 | 58.6 | 55.2 | top |  |
| 23 | Nightshade Tunic of the Champion (10220, suffix 990575) | 53.3 |  |  |  | 53.3 | 56.3 | 52.7 | 57.7 | 56.0 | top |  |
| 24 | Grand Breastplate of the Champion (15195, suffix 990575) | 52.9 |  |  |  | 52.9 | 56.0 | 52.3 | 57.3 | 55.6 | top |  |
| 25 | Tombstone Breastplate (13944) | 50.1 |  |  |  | 50.1 | 53.8 | 47.0 | 57.4 | 49.3 | top |  |
| 32 | Cadaverous Armor (14637) | 47.3 |  |  | 3.2 | 50.5 | 53.0 | 48.6 | 55.0 | 53.3 | set partner |  |
| 33 | Feralheart Vest (226776) | 46.5 |  |  | 2.5 | 49.0 | 52.1 | 47.1 | 55.0 | 50.0 | set partner |  |
| 44 | Stormshroud Armor (15056) | 45.2 |  |  | 1.1 | 46.3 | 44.1 | 42.5 | 50.6 | 46.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Wildheart Vest (16706) | 40.4 |  |  | 2.9 | 43.3 | 46.4 | 42.4 | 48.1 | 45.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Robe (16700) | 28.5 |  |  | 2.5 | 31.0 | 34.2 | 30.5 | 36.8 | 32.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Robe (16690) | 24.2 |  |  | 2.5 | 26.7 | 29.1 | 26.2 | 30.5 | 28.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Magister's Robes (16688) | 22.2 |  |  | 2.5 | 24.8 | 26.6 | 24.0 | 27.4 | 25.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Robe (20407) | 14.5 |  |  |  | 14.5 | 15.1 | 14.1 | 15.3 | 14.7 | unvalued: set not in the sim |  |

## wrist (34 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 38.1 |  |  |  | 38.1 | 50.2 | 32.5 | 37.6 | 46.1 | top, current | yes |
| 2 | Astral Bindings (278300) | 40.7 |  |  |  | 40.7 | 47.8 | 37.3 | 46.6 | 42.4 | top |  |
| 3 | Stillwind's Bindings (278502) | 35.2 |  |  |  | 35.2 | 44.3 | 31.8 | 35.8 | 42.2 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 31.9 |  |  |  | 31.9 | 35.0 | 33.8 | 30.6 | 40.7 | top |  |
| 5 | Feralheart Wristguards (226796) | 32.5 |  |  | 2.5 | 35.1 | 37.8 | 35.5 | 37.6 | 39.1 | top, guide |  |
| 6 | Bands of the Abyss (278435) | 30.9 |  |  |  | 30.9 | 33.7 | 32.6 | 30.0 | 38.9 | top |  |
| 7 | Blackmist Armguards (12966) | 29.2 |  |  |  | 29.2 | 37.1 | 22.9 | 32.5 | 29.0 | top, guide |  |
| 8 | Forest Stalker's Bracers (19589) | 27.9 |  |  |  | 27.9 | 30.6 | 29.6 | 26.6 | 35.7 | top |  |
| 9 | Magistrate's Cuffs (18726) | 33.4 |  |  |  | 33.4 | 34.2 | 33.4 | 35.2 | 35.3 | top |  |
| 10 | Shadowcraft Bracers (16710) | 24.1 |  |  | 2.8 | 26.9 | 29.0 | 28.7 | 26.0 | 34.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dreamsap Wristguards (278542) | 25.2 |  |  |  | 25.2 | 33.0 | 19.3 | 27.8 | 25.3 | top |  |
| 12 | Feralheart Bands (226788) | 25.9 |  |  | 2.5 | 28.4 | 31.0 | 28.8 | 29.6 | 32.7 | top |  |
| 13 | Malefic Bracers (18700) | 28.1 |  |  |  | 28.1 | 30.7 | 29.1 | 30.8 | 32.7 | top, guide |  |
| 14 | Yeti Hide Bracers (19113) | 27.3 |  |  |  | 27.3 | 30.5 | 28.2 | 29.8 | 32.3 | top |  |
| 15 | Bracers of the Eclipse (18375) | 26.4 |  |  |  | 26.4 | 29.2 | 27.2 | 27.2 | 31.6 | top |  |
| 16 | Wristguards of Renown (22204) | 26.0 |  |  |  | 26.0 | 28.8 | 27.0 | 27.1 | 31.4 | top |  |
| 17 | Deepfury Bracers (13120) | 23.1 |  |  |  | 23.1 | 24.9 | 24.6 | 21.4 | 29.8 | top |  |
| 18 | Darkwater Bracers of Stamina (10800, suffix 287) | 22.9 |  |  |  | 22.9 | 24.6 | 22.2 | 26.4 | 23.6 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 610) | 24.5 |  |  |  | 24.5 | 25.8 | 24.8 | 24.7 | 28.2 | top |  |
| 18 | Darkwater Bracers of the Monkey (10800, suffix 609) | 24.4 |  |  |  | 24.4 | 25.6 | 24.8 | 24.2 | 28.4 | top |  |
| 19 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 23.5 |  |  |  | 23.5 | 25.9 | 24.8 | 24.5 | 28.3 | top |  |
| 20 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 25.0 |  |  |  | 25.0 | 26.6 | 24.8 | 27.4 | 26.5 | top |  |
| 20 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 22.8 |  |  |  | 22.8 | 25.1 | 24.1 | 23.8 | 28.2 | top |  |
| 21 | Black Court Bindings (279047) | 19.5 |  |  |  | 19.5 | 27.5 | 13.9 | 22.5 | 19.8 | top |  |
| 22 | Mighty Armsplints of the Champion (10147, suffix 990421) | 24.8 |  |  |  | 24.8 | 26.4 | 24.6 | 27.2 | 26.3 | top |  |
| 22 | Mighty Armsplints of the Monkey (10147, suffix 609) | 22.0 |  |  |  | 22.0 | 24.2 | 23.3 | 22.8 | 27.3 | top |  |
| 23 | Supreme Bracers of the Champion (15436, suffix 990421) | 24.8 |  |  |  | 24.8 | 26.4 | 24.6 | 27.2 | 26.3 | top |  |
| 25 | Tattered Explorer's Cuffs (287039) | 22.8 |  |  |  | 22.8 | 25.6 | 22.5 | 26.8 | 24.4 | top |  |
| 35 | Feralheart Wraps (226775) | 19.5 |  |  | 2.5 | 22.0 | 23.6 | 21.5 | 24.6 | 22.9 | set partner |  |
| 37 | Feralheart Bindings (226782) | 19.4 |  |  | 2.5 | 21.9 | 23.6 | 21.5 | 24.6 | 22.9 | set partner |  |
| 59 | Wildheart Bracers (16714) | 14.9 |  |  | 2.9 | 17.8 | 18.5 | 16.9 | 18.3 | 17.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Bracers (16703) | 12.1 |  |  | 2.5 | 14.6 | 16.3 | 14.6 | 17.4 | 15.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Devout Bracers (16697) | 10.5 |  |  | 2.5 | 13.0 | 14.2 | 12.9 | 15.0 | 13.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Magister's Bindings (16683) | 10.6 |  |  | 2.5 | 13.1 | 13.9 | 12.6 | 14.8 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 58.3 |  |  | 7.7 | 66.0 | 74.6 | 61.6 | 72.6 | 68.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Gloves of Bitter Service (278464) | 61.2 |  |  |  | 61.2 | 73.9 | 51.6 | 65.1 | 61.9 | top |  |
| 3 | Talons of the Iron Raven (279503) | 59.5 |  |  |  | 59.5 | 72.8 | 52.6 | 65.1 | 63.9 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 49.3 |  |  | 7.7 | 57.0 | 64.4 | 53.4 | 62.8 | 58.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Feralheart Grips (226802) | 52.1 |  |  | 2.5 | 54.6 | 53.1 | 54.2 | 55.4 | 61.9 | top, guide |  |
| 6 | Theramore Gloves (271948) | 46.3 |  |  |  | 46.3 | 51.0 | 49.3 | 45.3 | 59.2 | top |  |
| 7 | Gloves of Stolen Divinity (280209) | 49.0 |  |  |  | 49.0 | 53.2 | 50.1 | 49.7 | 58.3 | top |  |
| 8 | Songwood Grasps (278941) | 42.5 |  |  |  | 42.5 | 57.9 | 28.3 | 46.2 | 42.7 | top |  |
| 9 | Godhunter Grips (278390) | 47.8 |  |  |  | 47.8 | 55.6 | 46.8 | 48.8 | 57.1 | top |  |
| 10 | Grovekeeper Mitts (280997) | 45.0 |  |  | 0.3 | 45.3 | 50.0 | 46.7 | 47.2 | 53.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 46.2 |  |  |  | 46.2 | 45.5 | 46.1 | 45.2 | 51.9 | top |  |
| 12 | Theramore Gloves (271949) | 39.8 |  |  |  | 39.8 | 43.7 | 42.3 | 38.8 | 50.7 | top |  |
| 13 | Plaguebat Fur Gloves (18744) | 43.2 |  |  |  | 43.2 | 44.1 | 43.5 | 42.0 | 48.6 | top |  |
| 14 | Vaelorian's Clutches (278264) | 40.4 |  |  |  | 40.4 | 44.1 | 42.0 | 40.7 | 48.2 | top |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 38.5 |  |  |  | 38.5 | 42.2 | 39.4 | 40.6 | 47.4 | top |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 38.6 |  |  |  | 38.6 | 42.4 | 39.4 | 41.1 | 47.2 | top, guide |  |
| 16 | Grovekeeper Mitts (273889) | 39.4 |  |  | 0.3 | 39.7 | 43.9 | 41.0 | 41.4 | 47.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Grovekeeper Handguards (280965) | 38.5 |  |  | 0.0 | 38.5 | 41.9 | 37.1 | 45.1 | 39.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Gloves (16712) | 33.7 |  |  | 2.8 | 36.5 | 39.7 | 37.8 | 37.0 | 43.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Grovekeeper Grips (281003) | 34.7 |  |  | 3.3 | 38.0 | 41.5 | 37.5 | 43.3 | 39.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Timbermaw Brawlers (19049) | 36.4 |  |  |  | 36.4 | 40.1 | 37.2 | 36.7 | 43.3 | top |  |
| 21 | Feralheart Fists (226793) | 34.2 |  |  | 2.5 | 36.7 | 40.0 | 37.5 | 37.6 | 42.8 | top |  |
| 22 | Rothide Handguards (278430) | 38.2 |  |  |  | 38.2 | 40.6 | 36.6 | 42.8 | 38.7 | top |  |
| 23 | Panic Hands (260211) | 34.8 |  |  |  | 34.8 | 38.6 | 36.0 | 36.3 | 41.8 | top |  |
| 24 | Grovekeeper Handguards (273893) | 34.3 |  |  | 0.0 | 34.3 | 37.3 | 33.0 | 40.3 | 34.8 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 25 | Gloves of Unbound Thought (279485) | 34.8 |  |  |  | 34.8 | 37.5 | 33.0 | 40.2 | 34.9 | top |  |
| 32 | Grovekeeper Grips (273885) | 30.5 |  |  | 3.3 | 33.8 | 36.8 | 33.4 | 38.5 | 35.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Cadaverous Gloves (14640) | 30.9 |  |  | 3.2 | 34.1 | 37.3 | 32.8 | 37.8 | 35.6 | set partner |  |
| 40 | Stormshroud Gloves (21278) | 28.8 |  |  | 1.1 | 29.9 | 36.9 | 22.9 | 32.4 | 28.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Feralheart Hands (226777) | 26.8 |  |  | 2.5 | 29.3 | 31.6 | 28.6 | 32.9 | 30.5 | set partner |  |
| 56 | Feralheart Gauntlets (226784) | 26.0 |  |  | 2.5 | 28.5 | 30.7 | 27.9 | 31.9 | 29.7 | set partner |  |
| 58 | Dreadmist Wraps (16705) | 20.9 |  |  | 2.5 | 23.4 | 31.8 | 18.2 | 27.3 | 24.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Gloves (16717) | 20.0 |  |  | 2.9 | 22.9 | 23.7 | 22.1 | 23.9 | 23.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Gloves (16684) | 14.4 |  |  | 2.5 | 16.9 | 18.4 | 16.6 | 19.2 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Gloves (16692) | 14.3 |  |  | 2.5 | 16.8 | 18.3 | 16.5 | 19.2 | 17.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 65.4 |  |  |  | 65.4 | 66.6 | 68.2 | 59.9 | 77.8 | top, current | yes |
| 2 | Lover's Guile (278965) | 48.2 |  |  |  | 48.2 | 60.2 | 44.2 | 49.0 | 58.1 | top |  |
| 3 | Feralheart Waistguard (226797) | 47.2 |  |  | 2.5 | 49.7 | 52.1 | 50.5 | 50.6 | 55.7 | top, guide |  |
| 4 | Shifter's Belt (272396) | 39.9 |  |  |  | 39.9 | 43.9 | 42.4 | 38.4 | 51.1 | top, guide |  |
| 5 | Veilpiercer Girdle (280070) | 44.0 |  |  |  | 44.0 | 44.4 | 44.8 | 42.9 | 48.9 | top |  |
| 6 | Moonsplitter Cord (278308) | 40.6 |  |  |  | 40.6 | 48.4 | 36.5 | 37.5 | 48.3 | top |  |
| 7 | Winterhide Cinch (278616) | 38.3 |  |  |  | 38.3 | 46.7 | 33.3 | 46.8 | 38.1 | top |  |
| 8 | Wildkeeper's Cord (278204) | 34.5 |  |  |  | 34.5 | 46.4 | 26.0 | 38.9 | 35.0 | top |  |
| 9 | Dinosaur Hide Belt (287040) | 37.3 |  |  |  | 37.3 | 41.4 | 38.1 | 41.0 | 45.5 | top, guide |  |
| 10 | Feralheart Girdle (226789) | 35.1 |  |  | 2.5 | 37.6 | 45.1 | 34.6 | 39.2 | 42.5 | top, guide |  |
| 11 | Vosh'gajin's Strand (13962) | 41.4 |  |  |  | 41.4 | 38.0 | 39.2 | 43.0 | 43.6 | top |  |
| 12 | Belt of the Trickster (22325) | 33.3 |  |  |  | 33.3 | 36.2 | 36.0 | 31.7 | 43.5 | top |  |
| 13 | Nagmara's Whipping Belt (11866) | 41.1 |  |  |  | 41.1 | 41.8 | 40.7 | 42.0 | 42.9 | top |  |
| 14 | Frostbite Girdle (14502) | 34.1 |  |  |  | 34.1 | 37.7 | 35.9 | 35.6 | 42.2 | top |  |
| 15 | Shadowcraft Belt (16713) | 31.5 |  |  | 2.8 | 34.2 | 37.4 | 35.6 | 34.6 | 41.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Serpentine Sash (13118) | 33.4 |  |  |  | 33.4 | 37.1 | 34.9 | 34.8 | 40.9 | top |  |
| 17 | Might of the Timbermaw (19044) | 33.7 |  |  |  | 33.7 | 37.3 | 34.7 | 33.9 | 40.6 | top |  |
| 18 | Cadaverous Belt (14636) | 32.1 |  |  | 3.2 | 35.2 | 37.0 | 34.2 | 39.5 | 38.1 | top |  |
| 19 | Highlander's Leather Girdle (20045) | 32.5 |  |  | 2.4 | 34.9 | 37.6 | 32.4 | 39.4 | 35.1 | top |  |
| 20 | Cloudrunner Girdle (13252) | 32.3 |  |  |  | 32.3 | 34.5 | 32.0 | 31.1 | 39.2 | top, guide |  |
| 21 | Stormpike Leather Girdle (19093) | 33.0 |  |  |  | 33.0 | 36.9 | 34.0 | 35.6 | 39.1 | top |  |
| 22 | Girdle of Beastial Fury (11686) | 37.2 |  |  |  | 37.2 | 38.8 | 36.3 | 38.4 | 38.5 | top |  |
| 23 | Elderwild Waistcord (279252) | 32.2 |  |  |  | 32.2 | 36.0 | 32.2 | 38.6 | 34.9 | top |  |
| 24 | Hivethrasher's Girdle (275614) | 32.0 |  |  |  | 32.0 | 36.1 | 33.3 | 36.8 | 37.6 | top, guide |  |
| 25 | Adventurer's Belt of the Champion (10259, suffix 990374) | 33.2 |  |  |  | 33.2 | 35.4 | 33.0 | 36.4 | 35.2 | top |  |
| 26 | Supreme Sash of the Champion (15434, suffix 990374) | 33.0 |  |  |  | 33.0 | 35.2 | 32.8 | 36.2 | 35.0 | top |  |
| 29 | Feralheart Sash (226772) | 29.1 |  |  | 2.5 | 31.6 | 33.7 | 29.9 | 36.1 | 31.4 | top |  |
| 31 | Flamescarred Girdle (13526) | 33.6 |  |  |  | 33.6 | 34.7 | 33.3 | 35.6 | 33.8 | top |  |
| 33 | Highlander's Lizardhide Girdle (20046) | 29.1 |  |  | 1.0 | 30.1 | 32.0 | 27.9 | 34.3 | 30.2 | set partner |  |
| 43 | Feralheart Cord (226780) | 25.9 |  |  | 2.5 | 28.4 | 30.8 | 28.0 | 32.3 | 29.9 | set partner |  |
| 54 | Wildheart Belt (16716) | 22.6 |  |  | 2.9 | 25.5 | 27.4 | 25.0 | 28.5 | 26.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Belt (16702) | 14.6 |  |  | 2.5 | 17.2 | 18.8 | 16.8 | 19.9 | 18.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Magister's Belt (16685) | 12.6 |  |  | 2.5 | 15.1 | 16.1 | 14.6 | 16.8 | 15.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Belt (16696) | 11.2 |  |  | 2.5 | 13.7 | 14.5 | 13.2 | 14.8 | 13.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 76.5 |  |  | 7.7 | 84.2 | 89.1 | 85.8 | 85.6 | 94.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 77.5 |  |  |  | 77.5 | 87.0 | 75.0 | 82.2 | 86.0 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 65.7 |  |  | 7.7 | 73.4 | 77.5 | 74.7 | 74.5 | 82.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Nightsaber Leggings (279488) | 67.2 |  |  |  | 67.2 | 80.0 | 65.6 | 70.3 | 81.8 | top, current | yes |
| 5 | Leggings of Forgotten Duty (278248) | 75.8 |  |  |  | 75.8 | 80.8 | 72.9 | 79.7 | 78.5 | top |  |
| 6 | Dusksong Dungarees (278294) | 71.1 |  |  |  | 71.1 | 80.6 | 67.6 | 74.9 | 80.4 | top |  |
| 7 | Sentinel's Leather Pants (22749) | 66.4 |  |  |  | 66.4 | 72.8 | 68.4 | 70.4 | 80.6 | top |  |
| 8 | Feralheart Legguards (226799) | 69.5 |  |  | 2.5 | 72.0 | 76.4 | 72.8 | 76.0 | 79.6 | top, guide |  |
| 9 | Leggings of the White Summit (278319) | 63.1 |  |  |  | 63.1 | 77.6 | 54.4 | 73.5 | 64.6 | top |  |
| 10 | Grovekeeper Kilt (280995) | 60.7 |  |  | 0.3 | 61.0 | 67.4 | 62.1 | 64.9 | 70.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Warstrife Leggings (11821) | 61.8 |  |  |  | 61.8 | 61.5 | 61.7 | 64.8 | 70.1 | top, guide |  |
| 12 | Sentinel's Lizardhide Pants (22750) | 58.2 |  |  |  | 58.2 | 64.3 | 57.3 | 63.6 | 65.5 | top |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 56.4 |  |  |  | 56.4 | 58.5 | 58.2 | 55.6 | 65.3 | top |  |
| 14 | Plaguehound Leggings (18736) | 51.6 |  |  |  | 51.6 | 61.3 | 49.7 | 48.9 | 64.5 | top |  |
| 15 | Shadowcraft Pants (16709) | 47.4 |  |  | 2.8 | 50.1 | 54.2 | 53.0 | 49.6 | 62.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Grovekeeper Kilt (273888) | 53.0 |  |  | 0.3 | 53.3 | 59.1 | 54.4 | 57.0 | 61.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Cured Staghide Leggings (276339) | 52.8 |  |  |  | 52.8 | 53.7 | 54.2 | 50.7 | 60.3 | top |  |
| 18 | Grovekeeper Trousers (281001) | 48.8 |  |  | 3.3 | 52.1 | 56.8 | 51.4 | 59.4 | 54.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 19 | Cabochon-Stitched Leggings (278663) | 50.3 |  |  |  | 50.3 | 54.3 | 48.8 | 59.0 | 51.8 | top |  |
| 20 | Warbear Woolies (15065) | 48.1 |  |  |  | 48.1 | 53.0 | 49.1 | 48.6 | 57.0 | top, guide |  |
| 21 | Feralheart Trousers (226791) | 47.7 |  |  | 2.5 | 50.2 | 55.0 | 50.5 | 53.8 | 56.5 | top |  |
| 22 | Grovekeeper Legguards (280971) | 48.6 |  |  | 0.0 | 48.6 | 53.3 | 48.1 | 56.0 | 51.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Cadaverous Leggings (14638) | 46.5 |  |  | 3.2 | 49.7 | 53.0 | 48.4 | 56.0 | 53.4 | top |  |
| 24 | Unbridled Leggings (18298) | 53.5 |  |  |  | 53.5 | 55.3 | 52.9 | 56.0 | 55.9 | top |  |
| 25 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 45.7 |  |  |  | 45.7 | 50.2 | 48.0 | 47.7 | 56.0 | top |  |
| 26 | Blademaster Leggings (12963) | 52.3 |  |  |  | 52.3 | 53.4 | 43.3 | 55.7 | 55.8 | top |  |
| 27 | Elderwild Pants (279254) | 47.1 |  |  |  | 47.1 | 52.3 | 46.9 | 55.7 | 50.7 | top |  |
| 28 | Dreadspun Legwraps (278934) | 43.1 |  |  |  | 43.1 | 54.3 | 32.5 | 48.7 | 40.9 | top |  |
| 33 | Crypt Stalker Leggings (13531) | 53.0 |  |  |  | 53.0 | 52.3 | 50.6 | 53.3 | 51.8 | top |  |
| 35 | Grovekeeper Trousers (273884) | 42.2 |  |  | 3.3 | 45.5 | 49.6 | 44.9 | 51.8 | 47.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Legguards (273892) | 42.0 |  |  | 0.0 | 42.0 | 46.1 | 41.6 | 48.4 | 44.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Defias Enforcer's Legguards (276746) | 39.9 |  |  |  | 39.9 | 47.8 | 36.3 | 36.9 | 46.5 | unvalued: set not in the sim |  |
| 45 | Wildheart Kilt (16719) | 38.9 |  |  | 2.9 | 41.8 | 45.4 | 40.7 | 46.6 | 43.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Feralheart Pants (226787) | 38.5 |  |  | 2.5 | 41.0 | 44.3 | 40.3 | 46.2 | 42.9 | set partner |  |
| 54 | Stormshroud Pants (15057) | 40.5 |  |  | 1.1 | 41.6 | 39.2 | 37.9 | 45.6 | 41.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Feralheart Kilt (226779) | 37.8 |  |  | 2.5 | 40.3 | 43.3 | 39.3 | 44.9 | 41.8 | set partner |  |
| 97 | Magister's Leggings (16687) | 24.7 |  |  | 2.5 | 27.2 | 35.0 | 22.2 | 30.9 | 28.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Leggings (16699) | 22.7 |  |  | 2.5 | 25.2 | 27.9 | 24.9 | 29.5 | 26.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Skirt (16694) | 21.1 |  |  | 2.5 | 23.6 | 25.8 | 23.2 | 27.1 | 24.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 59.2 |  |  | 7.7 | 66.9 | 74.7 | 62.1 | 70.7 | 69.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 62.9 |  |  |  | 62.9 | 73.8 | 56.1 | 68.1 | 65.4 | top |  |
| 3 | Grovekeeper Treads (273899) | 51.8 |  |  | 7.7 | 59.5 | 66.3 | 55.3 | 62.8 | 61.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Boots of Hidden Tracks (278503) | 49.2 |  |  |  | 49.2 | 53.2 | 52.7 | 47.1 | 63.2 | top |  |
| 5 | Stillwater Striders (278930) | 51.3 |  |  |  | 51.3 | 55.6 | 53.4 | 52.1 | 62.7 | top |  |
| 6 | Drudge Boots (21532) | 51.7 |  |  |  | 51.7 | 57.3 | 53.8 | 54.7 | 61.4 | top |  |
| 7 | Foreststalker Treads (278480) | 50.5 |  |  |  | 50.5 | 55.1 | 52.1 | 53.3 | 60.3 | top |  |
| 8 | Summitrider Footpads (278274) | 45.0 |  |  |  | 45.0 | 60.3 | 34.4 | 51.1 | 45.8 | top |  |
| 9 | Grovekeeper Sandals (280996) | 48.9 |  |  | 0.3 | 49.2 | 54.1 | 51.3 | 50.0 | 59.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Feralheart Treads (226803) | 48.7 |  |  | 2.5 | 51.2 | 56.0 | 52.0 | 56.4 | 57.4 | top, guide |  |
| 11 | Ash Covered Boots (18716) | 46.4 |  |  |  | 46.4 | 45.5 | 47.2 | 47.0 | 56.1 | top, guide |  |
| 12 | Grovekeeper Stompers (281002) | 40.6 |  |  | 3.3 | 43.8 | 53.4 | 38.1 | 49.3 | 45.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Sandals (273891) | 42.7 |  |  | 0.3 | 43.0 | 47.3 | 44.8 | 43.8 | 52.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Boots of Ferocity (22472) | 46.2 |  |  |  | 46.2 | 48.3 | 46.6 | 46.3 | 51.5 | top, guide |  |
| 15 | Highlander's Leather Boots (20052) | 41.0 |  |  | 2.4 | 43.3 | 47.6 | 44.0 | 46.5 | 50.9 | top |  |
| 16 | Shadowcraft Boots (16711) | 37.5 |  |  | 2.8 | 40.3 | 45.1 | 41.1 | 39.1 | 49.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Grovewalker Treads (278211) | 41.5 |  |  |  | 41.5 | 49.9 | 37.7 | 38.6 | 49.2 | top |  |
| 18 | Mongoose Boots (18506) | 38.1 |  |  |  | 38.1 | 41.2 | 40.8 | 36.5 | 48.8 | top |  |
| 19 | Dunestalker's Boots (20715) | 39.1 |  |  |  | 39.1 | 42.6 | 40.9 | 38.6 | 48.2 | top |  |
| 20 | Dawn Treaders (19052) | 39.6 |  |  |  | 39.6 | 44.1 | 41.2 | 42.3 | 47.7 | top |  |
| 21 | Grovekeeper Stompers (273887) | 35.8 |  |  | 3.3 | 39.0 | 47.6 | 33.9 | 43.8 | 40.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 22 | Feralheart Walkers (226794) | 38.9 |  |  | 2.5 | 41.5 | 45.2 | 42.0 | 43.4 | 47.5 | top |  |
| 23 | Cadaverous Walkers (14641) | 36.9 |  |  | 3.2 | 40.1 | 44.6 | 39.5 | 46.8 | 43.2 | top, guide |  |
| 24 | Swiftwalker Boots (12553) | 36.9 |  |  |  | 36.9 | 40.0 | 39.1 | 35.4 | 46.6 | top |  |
| 25 | Highlander's Lizardhide Boots (20053) | 39.2 |  |  | 1.0 | 40.2 | 44.3 | 40.3 | 44.1 | 46.1 | top |  |
| 26 | Ravasaur Hide Footpads (279905) | 44.0 |  |  |  | 44.0 | 45.4 | 43.3 | 45.9 | 45.7 | top |  |
| 27 | Rootbinder's Boots (278456) | 38.5 |  |  |  | 38.5 | 42.6 | 38.2 | 45.2 | 41.2 | top |  |
| 29 | Coal Miner Boots (18043) | 40.7 |  |  |  | 40.7 | 43.1 | 40.3 | 44.2 | 42.5 | top |  |
| 32 | Grovekeeper Boots (280967) | 36.5 |  |  | 0.0 | 36.5 | 39.9 | 36.0 | 41.7 | 38.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Feralheart Galoshes (226774) | 30.5 |  |  | 2.5 | 33.0 | 35.4 | 32.1 | 36.7 | 34.2 | set partner |  |
| 55 | Grovekeeper Boots (273895) | 32.1 |  |  | 0.0 | 32.2 | 35.1 | 31.7 | 36.7 | 33.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Feralheart Sandals (226781) | 30.1 |  |  | 2.5 | 32.6 | 35.1 | 31.9 | 36.5 | 34.0 | set partner |  |
| 58 | Defias Enforcer's Prowlers (287021) | 31.2 |  |  |  | 31.2 | 35.0 | 30.8 | 36.5 | 33.4 | unvalued: set not in the sim |  |
| 66 | Wildheart Boots (16715) | 27.2 |  |  | 2.9 | 30.1 | 32.3 | 29.6 | 33.7 | 31.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Sandals (16704) | 20.2 |  |  | 2.5 | 22.7 | 25.5 | 22.8 | 27.4 | 24.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Sandals (16691) | 15.9 |  |  | 2.5 | 18.4 | 20.1 | 18.2 | 21.1 | 19.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Boots (16682) | 15.0 |  |  | 2.5 | 17.6 | 18.9 | 17.1 | 19.6 | 18.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Stormcloth Boots (10039) | 13.9 |  |  |  | 13.9 | 15.7 | 13.9 | 16.9 | 15.2 | unvalued: set not in the sim |  |

## finger (36 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 25.8 |  |  |  | 25.8 | 31.7 | 22.8 | 30.3 | 27.3 | top, guide |  |
| 2 | Gloomrunner's Ring (278426) | 19.1 |  |  |  | 19.1 | 30.7 | 13.4 | 19.7 | 24.9 | top |  |
| 3 | Nordrassil's Ward (279518) | 27.9 |  |  |  | 27.9 | 29.0 | 27.5 | 29.9 | 30.7 | top, current | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 24.7 |  |  |  | 24.7 | 30.4 | 21.7 | 28.7 | 26.0 | top |  |
| 5 | Band of Fallen Ambition (280212) | 16.9 |  |  |  | 16.9 | 28.1 | 9.8 | 14.0 | 21.3 | top |  |
| 6 | Tracker's Signet of Vigilance (275975) | 22.0 |  |  |  | 22.0 | 27.7 | 18.9 | 25.9 | 23.0 | top |  |
| 7 | The Uncertain Circle (278945) | 18.3 |  |  |  | 18.3 | 25.8 | 18.2 | 19.6 | 27.2 | top |  |
| 8 | Ring of Root and Star (278506) | 19.4 |  |  |  | 19.4 | 27.0 | 15.9 | 25.1 | 20.5 | top |  |
| 9 | Warden's Signet of Ferocity (275981) | 15.2 |  |  |  | 15.2 | 24.2 | 9.9 | 18.9 | 16.1 | top |  |
| 10 | Initiate's Signet of Vigilance (275971) | 18.2 |  |  |  | 18.2 | 23.6 | 15.0 | 21.5 | 18.8 | top |  |
| 11 | Ring of Awareness (272409) | 22.2 |  |  |  | 22.2 | 21.6 | 22.2 | 21.2 | 23.3 | top, guide |  |
| 12 | Watcher's Signet of Ferocity (275976) | 14.2 |  |  |  | 14.2 | 23.0 | 9.0 | 17.7 | 15.0 | top |  |
| 13 | Don Julio's Band (19325) | 15.0 |  |  |  | 15.0 | 22.9 | 8.8 | 18.9 | 14.1 | top, guide |  |
| 14 | Cutthroat's Signet (272408) | 14.9 |  |  |  | 14.9 | 22.7 | 11.7 | 13.9 | 20.8 | top, current | yes |
| 15 | Drakeclaw Band of Eluding (10795, suffix 1769) | 16.7 |  |  |  | 16.7 | 12.5 | 17.0 | 13.5 | 22.4 | top |  |
| 15 | Drakeclaw Band of Stamina (10795, suffix 287) | 14.6 |  |  |  | 14.6 | 15.7 | 15.1 | 16.8 | 16.3 | top |  |
| 15 | Drakeclaw Band of the Monkey (10795, suffix 609) | 16.1 |  |  |  | 16.1 | 16.7 | 17.7 | 14.6 | 21.2 | top |  |
| 16 | Ring of Last Light (278311) | 15.5 |  |  |  | 15.5 | 22.4 | 10.2 | 19.3 | 14.7 | top |  |
| 17 | Band of the Better Half (284716) | 13.0 |  |  |  | 13.0 | 22.0 | 8.5 | 19.3 | 13.3 | top |  |
| 18 | Basaltus' Seal (278269) | 20.0 |  |  |  | 20.0 | 21.1 | 20.2 | 21.5 | 21.7 | top |  |
| 19 | Band of the Steadfast Hero (22331) | 19.7 |  |  |  | 19.7 | 19.9 | 19.8 | 19.9 | 21.0 | top, guide |  |
| 20 | Tracker's Signet of Ferocity (275972) | 12.5 |  |  |  | 12.5 | 20.8 | 7.3 | 15.5 | 13.1 | top |  |
| 21 | Initiate's Signet of Ferocity (275968) | 11.5 |  |  |  | 11.5 | 19.6 | 6.4 | 14.3 | 12.0 | top |  |
| 22 | Myrmidon's Signet (2246) | 14.8 |  |  |  | 14.8 | 18.1 | 16.0 | 17.6 | 19.6 | top |  |
| 24 | Ezra's Seal of Authenticity (276396) | 16.5 |  |  |  | 16.5 | 16.2 | 16.3 | 18.5 | 19.2 | top |  |
| 26 | Innervating Band (18701) | 11.8 |  |  |  | 11.8 | 13.6 | 14.1 | 10.7 | 18.9 | top |  |
| 28 | Purified Loop (278927) | 17.0 |  |  |  | 17.0 | 17.2 | 17.3 | 17.8 | 18.4 | top |  |
| 29 | Ring of Demonic Potency (18315) | 17.0 |  |  |  | 17.0 | 16.5 | 17.3 | 16.7 | 18.1 | top, guide |  |
| 30 | Protector's Band (19514) | 12.2 |  |  |  | 12.2 | 14.3 | 13.5 | 11.7 | 17.5 | top |  |
| 31 | Naglering (11669) | 16.0 | -0.5 |  |  | 15.5 | 15.8 | 15.3 | 16.5 | 17.2 | top, guide |  |
| 33 | Opal Ring of the Defender (11980, suffix 990423) | 13.1 |  |  |  | 13.1 | 13.8 | 13.5 | 14.6 | 14.5 | top |  |
| 34 | Prismatic Band of the Defender (12017, suffix 990423) | 13.1 |  |  |  | 13.1 | 13.8 | 13.5 | 14.6 | 14.5 | top |  |
| 36 | Ouroboros Ring (260216) | 12.4 |  |  |  | 12.4 | 15.0 | 11.8 | 16.5 | 14.8 | guide |  |
| 37 | Band of Flesh (13373) | 12.8 |  |  |  | 12.8 | 15.7 | 13.2 | 16.5 | 16.3 | guide |  |
| 52 | Ring of Protection (15855) | 10.6 |  |  |  | 10.6 | 12.4 | 9.6 | 14.1 | 13.1 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 24.8 |  |  | 24.8 | 24.8 | 24.8 | 24.8 | 24.8 | top, current | yes |
| 2 | Seed of Eternity (278208) | 22.0 |  |  |  | 22.0 | 20.8 | 22.2 | 20.6 | 23.1 | top |  |
| 3 | Cannonball Runner (13382) | 2.1 | 17.9 |  |  | 20.0 | 23.1 | 17.3 | 20.1 | 19.6 | top, guide |  |
| 4 | Darkmoon Card: Heroism (19287) | 0.0 | 22.8 |  |  | 22.8 | 22.8 | 22.8 | 22.8 | 22.8 | top, current | yes |
| 5 | Defender's Grip Stabilizer (272440) | 21.8 |  |  |  | 21.8 | 18.3 | 21.6 | 16.6 | 21.7 | top, guide |  |
| 6 | Stormpike Insignia Rank 6 (17904) | 12.4 |  |  |  | 12.4 | 5.7 | 11.1 | 12.8 | 17.6 | top, unvalued: unmodelled use |  |
| 7 | Adaptive Combat Assistant (272437) | 3.2 | 6.3 |  |  | 9.5 | 15.6 | 5.7 | 12.9 | 8.9 | top, guide |  |
| 8 | Blackhand's Breadth (13965) | 4.1 | 10.2 |  |  | 14.3 | 14.3 | 13.2 | 15.5 | 13.0 | top |  |
| 9 | The Hanging Thread (278939) | 14.0 |  |  |  | 14.0 | 14.1 | 12.0 | 14.5 | 12.4 | top |  |
| 10 | Onyxia Blood Talisman (18406) | 13.9 |  |  |  | 13.9 | 11.7 | 13.7 | 10.7 | 12.1 | top |  |
| 11 | The Lion Horn of Stormwind (14557) | 13.4 |  |  |  | 13.4 | 11.2 | 13.3 | 10.2 | 13.3 | top, guide |  |
| 12 | Everlook Pathcarver (274759) | 0.8 | 11.6 |  |  | 12.4 | 12.6 | 12.8 | 12.4 | 12.5 | top |  |
| 13 | Infernal Lasso (219345) | 0.2 | 12.3 |  |  | 12.4 | 12.4 | 12.3 | 12.4 | 12.4 | top |  |
| 14 | Prism of Duality (278304) | 4.9 |  |  |  | 4.9 | 12.3 | -1.4 | 5.1 | 4.1 | top |  |
| 15 | Demon's Blood (10779) | 12.2 |  |  |  | 12.2 | 9.1 | 10.2 | 8.5 | 9.4 | top |  |
| 16 | Eye of the Beast (13968) | 4.1 | 6.5 |  |  | 10.7 | 10.6 | 9.6 | 11.8 | 9.3 | top |  |
| 17 | Golden Banana (270226) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | top |  |
| 18 | Smolderweb's Eye (13213) | 4.3 |  |  |  | 4.3 | 10.5 | -0.9 | 4.5 | 3.6 | top |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 10.3 |  |  | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | top |  |
| 20 | Fingerbreaker Stamp (276743) | 10.1 |  |  |  | 10.1 | 8.4 | 10.0 | 7.7 | 10.0 | top |  |
| 21 | Talisman of Arathor (20071) | 6.3 |  |  |  | 6.3 | 8.0 | 6.8 | 9.4 | 7.7 | top, unvalued: unmodelled use |  |
| 22 | Volunteer's Lucky Seal (271906) | 7.2 |  |  |  | 7.2 | 8.0 | 7.3 | 9.3 | 7.5 | top |  |
| 23 | Cleansed Vilebranch Medallion (270275) | 4.4 |  |  |  | 4.4 | 9.0 | 0.5 | 4.5 | 3.9 | top, guide |  |
| 25 | Mark of Tyranny (13966) | 6.2 |  |  |  | 6.2 | 2.8 | 5.5 | 6.4 | 8.8 | top, guide |  |
| 26 | Stormpike Insignia Rank 3 (17901) | 6.2 |  |  |  | 6.2 | 2.8 | 5.5 | 6.4 | 8.8 | unvalued: unmodelled use |  |
| 27 | Stormpike Insignia Rank 4 (17902) | 6.2 |  |  |  | 6.2 | 2.8 | 5.5 | 6.4 | 8.8 | unvalued: unmodelled use |  |
| 28 | Stormpike Insignia Rank 5 (17903) | 6.2 |  |  |  | 6.2 | 2.8 | 5.5 | 6.4 | 8.8 | unvalued: unmodelled use |  |
| 29 | Arena Grand Master (19024) | 6.2 |  |  |  | 6.2 | 2.8 | 5.5 | 6.4 | 8.8 | top, unvalued: unmodelled use |  |
| 30 | Smokey's Lighter (13171) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | top |  |
| 31 | Force of Will (11810) | 6.7 | 1.7 |  |  | 8.4 | 7.3 | 8.3 | 6.8 | 8.4 | top, guide |  |
| 32 | Talisman of Arathor (21117) | 5.2 |  |  |  | 5.2 | 6.7 | 5.6 | 7.8 | 6.5 | unvalued: unmodelled use |  |
| 34 | Flamebreak Talisman (280071) | 0.3 | 7.2 |  |  | 7.5 | 7.5 | 7.5 | 7.5 | 6.4 | top |  |
| 35 | Ultra-Flash Shadow Reflector (18639) | 7.3 |  |  |  | 7.3 | 4.6 | 4.8 | 4.6 | 3.7 | unvalued: unmodelled use |  |
| 38 | Hand of Justice (11815) | 1.3 | 5.6 |  |  | 6.9 | 7.2 | 6.7 | 6.9 | 6.9 | guide |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | 6.7 | 6.7 | guide |  |
| 43 | Heart of Wyrmthalak (22321) | 0.3 | 5.5 |  |  | 5.8 | 5.8 | 5.8 | 5.8 | 4.9 | guide |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | guide |  |
| 48 | Mark of the Chosen (17774) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | guide |  |
| 53 | Smoking Heart of the Mountain (11811) | 3.0 |  |  |  | 3.0 | 2.1 | 2.2 | 2.0 | 1.2 | guide |  |
| 55 | Vigilance Charm (18370) | 2.3 |  |  |  | 2.3 | 2.9 | 2.0 | 2.4 | 2.3 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.5 |  |  |  | 0.5 | 0.6 | 0.7 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 69 | Hyper-Radiant Flame Reflector (18638) | 0.4 |  |  |  | 0.4 | 0.4 | 0.3 | 0.3 | -0.9 | unvalued: unmodelled use |  |
| 75 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 85 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 86 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 116 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (63 of 887 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 6.1 | 53.1 |  |  | 59.2 | 60.2 | 59.3 | 58.1 | 61.1 | top, top two-hand, guide |  |
| 2 | Unyielding Maul (18531) | 35.8 |  |  |  | 35.8 | 35.8 | 33.9 | 37.1 | 39.7 | top, top two-hand, guide |  |
| 3 | Sorlandris, Branch of a Thousand Shapes (278477) | 25.9 |  |  |  | 25.9 | 30.4 | 29.2 | 24.9 | 37.9 | top, top two-hand, current | yes |
| 4 | Ancient Verdict (278991) | 32.8 |  |  |  | 32.8 | 36.4 | 33.5 | 37.7 | 36.2 | top, top two-hand |  |
| 5 | Worldspine Maul (278427) | 26.5 |  |  |  | 26.5 | 32.2 | 25.7 | 35.7 | 28.6 | top, top two-hand |  |
| 6 | Soulrip Staff (278229) | 25.3 |  |  |  | 25.3 | 29.3 | 22.8 | 33.9 | 24.6 | top, top two-hand |  |
| 7 | Ironbark Staff (20069) | 24.5 |  |  |  | 24.5 | 27.5 | 20.7 | 31.6 | 23.9 | top, top two-hand |  |
| 8 | Impervious Giant (11921) | 20.9 |  |  |  | 20.9 | 29.7 | 14.5 | 27.7 | 20.6 | top, top two-hand, guide |  |
| 9 | Parallax (278671) | 22.8 |  |  |  | 22.8 | 28.7 | 15.4 | 27.2 | 24.8 | top, top two-hand |  |
| 10 | The Unstoppable Force (19323) | 21.3 |  |  |  | 21.3 | 24.7 | 19.3 | 28.1 | 20.6 | top, top two-hand, guide: unmodelled chance on hit |  |
| 11 | Gallowsbough (278664) | 20.6 |  |  |  | 20.6 | 23.9 | 18.7 | 27.6 | 20.3 | top, top two-hand |  |
| 12 | Ironfoe (11684) | 0.0 | 27.3 |  |  | 27.3 | 27.3 | 27.3 | 27.3 | 27.3 | top, top one-hand |  |
| 13 | Fierce Mauler of the Champion (15266, suffix 990575) | 23.1 |  |  |  | 23.1 | 25.0 | 23.5 | 25.8 | 25.4 | top, top two-hand |  |
| 13 | Fierce Mauler of the Monkey (15266, suffix 635) | 17.9 |  |  |  | 17.9 | 21.2 | 20.9 | 18.4 | 27.3 | top, top two-hand |  |
| 14 | Brutehammer of the Champion (15267, suffix 990575) | 23.1 |  |  |  | 23.1 | 25.0 | 23.5 | 25.8 | 25.4 | top, top two-hand |  |
| 14 | Brutehammer of the Monkey (15267, suffix 635) | 17.9 |  |  |  | 17.9 | 21.2 | 20.9 | 18.4 | 27.3 | top, top two-hand |  |
| 15 | Lord Valthalak's Staff of Command (22335) | 17.0 |  |  |  | 17.0 | 26.2 | 11.4 | 21.8 | 17.8 | top, top two-hand |  |
| 16 | Headmaster's Charge (13937) | 17.6 | 1.2 |  |  | 18.9 | 23.3 | 18.9 | 26.0 | 21.6 | top |  |
| 17 | Painbringer of the Champion (15265, suffix 990546) | 20.2 |  |  |  | 20.2 | 21.9 | 20.5 | 22.8 | 22.2 | top, top two-hand |  |
| 17 | Painbringer of the Monkey (15265, suffix 632) | 16.9 |  |  |  | 16.9 | 20.0 | 19.8 | 17.4 | 25.8 | top, top two-hand |  |
| 18 | Magus Long Staff of the Monkey (15276, suffix 632) | 16.9 |  |  |  | 16.9 | 20.0 | 19.8 | 17.4 | 25.8 | top, top two-hand |  |
| 19 | Solstice Staff of the Monkey (15278, suffix 632) | 16.9 |  |  |  | 16.9 | 20.0 | 19.8 | 17.4 | 25.8 | top, top two-hand |  |
| 20 | Abysswalker Greathammer (280206) | 19.4 | -1.3 |  |  | 18.2 | 23.2 | 18.3 | 24.6 | 21.0 | top |  |
| 21 | Backbreaker of the Champion (15264, suffix 990516) | 19.6 |  |  |  | 19.6 | 21.3 | 19.9 | 22.0 | 21.6 | top |  |
| 21 | Backbreaker of the Monkey (15264, suffix 629) | 15.9 |  |  |  | 15.9 | 18.8 | 18.6 | 16.4 | 24.3 | top |  |
| 22 | Hammer of Thundering Hooves (280018) | 18.6 |  |  |  | 18.6 | 22.3 | 17.5 | 24.2 | 19.2 | top |  |
| 23 | Hand of the Zealous (276397) | 17.4 |  |  |  | 17.4 | 20.5 | 16.1 | 23.5 | 17.7 | top |  |
| 24 | Secare'alas, Edge of Shattering Skies (278461) | 9.6 | 4.5 |  |  | 14.1 | 23.2 | 7.5 | 16.3 | 14.1 | top one-hand, top |  |
| 25 | Diviner Long Staff of the Monkey (15274, suffix 626) | 14.9 |  |  |  | 14.9 | 17.6 | 17.5 | 15.3 | 22.7 | top |  |
| 26 | Thaumaturgist Staff of the Monkey (15275, suffix 626) | 14.9 |  |  |  | 14.9 | 17.6 | 17.5 | 15.3 | 22.7 | top |  |
| 27 | Greenhammer (279261) | 14.2 |  |  |  | 14.2 | 22.4 | 10.4 | 15.6 | 18.1 | top one-hand, top, guide |  |
| 28 | Stormwraith's Talon (278220) | 13.9 |  |  |  | 13.9 | 21.7 | 10.7 | 19.3 | 16.2 | top one-hand |  |
| 29 | Royal Mallet of the Monkey (15263, suffix 623) | 13.9 |  |  |  | 13.9 | 16.5 | 16.3 | 14.3 | 21.2 | top |  |
| 34 | Dream's Divide (279513) | 11.9 |  |  |  | 11.9 | 19.7 | 5.9 | 14.3 | 11.5 | top one-hand |  |
| 36 | Mastersmith's Hammer (18048) | 10.8 |  |  |  | 10.8 | 18.5 | 5.1 | 13.1 | 10.6 | top one-hand |  |
| 37 | Bandalar's Grasp (278209) | 9.8 |  |  |  | 9.8 | 17.5 | 3.0 | 10.9 | 8.7 | top one-hand |  |
| 44 | Spire of the Stoneshaper (12532) | 12.1 |  |  |  | 12.1 | 15.0 | 11.9 | 16.6 | 13.6 | unvalued: unmodelled use |  |
| 51 | Edge of Obsession (278670) | 9.7 |  |  |  | 9.7 | 11.1 | 11.8 | 8.1 | 16.1 | top one-hand |  |
| 53 | Scarlet Kris (5267) | 9.9 |  |  |  | 9.9 | 11.8 | 11.6 | 10.2 | 15.2 | top one-hand |  |
| 54 | Sentinel's Blade (19546) | 8.7 |  |  |  | 8.7 | 9.9 | 10.6 | 7.1 | 14.6 | top one-hand |  |
| 55 | Bagh Nakh (250618) | 8.7 |  |  |  | 8.7 | 9.9 | 10.6 | 7.1 | 14.6 | top one-hand |  |
| 58 | Sageclaw (20070) | 11.4 |  |  |  | 11.4 | 12.7 | 9.2 | 14.3 | 10.3 | top one-hand |  |
| 62 | Shadowblade (2163) | 6.5 | 0.9 |  |  | 7.3 | 13.7 | 2.7 | 6.3 | 8.6 | top one-hand |  |
| 67 | Sentinel's Blade (19547) | 7.8 |  |  |  | 7.8 | 8.9 | 9.4 | 6.6 | 12.8 | top one-hand |  |
| 68 | Timeworn Mace (18376) | 9.4 |  |  |  | 9.4 | 11.5 | 9.1 | 12.6 | 11.1 | top one-hand |  |
| 69 | Might of Hakkar (10838) | 7.8 |  |  |  | 7.8 | 12.5 | 5.6 | 10.7 | 8.8 | top one-hand |  |
| 70 | Tunnelweb Pincer (280085) | 9.2 |  |  |  | 9.2 | 10.7 | 10.0 | 10.2 | 12.4 | top one-hand |  |
| 71 | Dire Nail of the Monkey (10828, suffix 603) | 9.2 |  |  |  | 9.2 | 9.9 | 9.9 | 8.5 | 12.4 | top one-hand |  |
| 74 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 10.9 |  |  |  | 10.9 | 11.7 | 11.1 | 12.0 | 11.9 | top one-hand |  |
| 76 | Fang of the Forlorn (278223) | 8.6 |  |  |  | 8.6 | 10.7 | 8.4 | 11.9 | 9.7 | top one-hand |  |
| 111 | Fist of Stone (17733) | 5.8 |  |  |  | 5.8 | 7.4 | 6.2 | 8.6 | 7.1 | unvalued: unmodelled chance on hit |  |
| 142 | Enchanted Azsharite Felbane Staff (10698) | 4.4 |  |  |  | 4.4 | 5.3 | 3.8 | 4.4 | 4.2 | unvalued: unmodelled use |  |
| 153 | Hammer of the Titans (12796) | 3.5 |  |  |  | 3.5 | 4.3 | 3.0 | 3.5 | 3.4 | unvalued: unmodelled chance on hit |  |
| 162 | Fist of the Damned (10804) | 3.4 |  |  |  | 3.4 | 2.8 | 3.3 | 2.6 | 3.3 | unvalued: unmodelled chance on hit |  |
| 169 | Eskhandar's Right Claw (18203) | 0.0 | 0.7 |  | 2.1 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | set partner |  |
| 175 | Enchanted Azsharite Felbane Dagger (10697) | 2.0 |  |  |  | 2.0 | 2.4 | 1.7 | 2.0 | 1.9 | unvalued: unmodelled use |  |
| 180 | Fist of Stone (17943) | 1.6 |  |  |  | 1.6 | 1.7 | 1.2 | 1.9 | 1.9 | unvalued: unmodelled chance on hit |  |
| 205 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 207 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 208 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 210 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (42 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of Stamina (15941, suffix 333) | 8.4 |  |  |  | 8.4 | 10.7 | 9.0 | 12.5 | 10.3 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 10.9 |  |  |  | 10.9 | 12.9 | 12.8 | 11.2 | 16.7 | top |  |
| 2 | Master's Rod of Stamina (15942, suffix 333) | 8.4 |  |  |  | 8.4 | 10.7 | 9.0 | 12.5 | 10.3 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 10.9 |  |  |  | 10.9 | 12.9 | 12.8 | 11.2 | 16.7 | top |  |
| 3 | Eternal Rod of Stamina (15989, suffix 333) | 8.4 |  |  |  | 8.4 | 10.7 | 9.0 | 12.5 | 10.3 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 10.9 |  |  |  | 10.9 | 12.9 | 12.8 | 11.2 | 16.7 | top |  |
| 4 | Elegant Scepter of Stamina (15940, suffix 287) | 7.9 |  |  |  | 7.9 | 10.1 | 8.5 | 11.7 | 9.7 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 9.9 |  |  |  | 9.9 | 11.8 | 11.6 | 10.2 | 15.2 | top |  |
| 5 | Bonecaster's Star of Stamina (15986, suffix 287) | 7.9 |  |  |  | 7.9 | 10.1 | 8.5 | 11.7 | 9.7 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 9.9 |  |  |  | 9.9 | 11.8 | 11.6 | 10.2 | 15.2 | top |  |
| 6 | Astral Orb of Stamina (15987, suffix 287) | 7.9 |  |  |  | 7.9 | 10.1 | 8.5 | 11.7 | 9.7 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 9.9 |  |  |  | 9.9 | 11.8 | 11.6 | 10.2 | 15.2 | top |  |
| 7 | Resplendent Orb of Stamina (15988, suffix 287) | 7.9 |  |  |  | 7.9 | 10.1 | 8.5 | 11.7 | 9.7 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 9.9 |  |  |  | 9.9 | 11.8 | 11.6 | 10.2 | 15.2 | top |  |
| 8 | Tome of Knowledge (13385) | 10.0 |  |  |  | 10.0 | 11.8 | 10.9 | 10.1 | 14.0 | top |  |
| 9 | Abjurer's Crystal of Stamina (9944, suffix 217) | 6.8 |  |  |  | 6.8 | 8.7 | 7.3 | 10.1 | 8.4 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 8.9 |  |  |  | 8.9 | 10.6 | 10.5 | 9.2 | 13.6 | top |  |
| 10 | Duskwoven Branch of Stamina (15936, suffix 217) | 6.8 |  |  |  | 6.8 | 8.7 | 7.3 | 10.1 | 8.4 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 8.9 |  |  |  | 8.9 | 10.6 | 10.5 | 9.2 | 13.6 | top |  |
| 11 | Mystical Orb of Stamina (15938, suffix 218) | 7.3 |  |  |  | 7.3 | 9.4 | 7.9 | 10.9 | 9.0 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 8.9 |  |  |  | 8.9 | 10.6 | 10.5 | 9.2 | 13.6 | top |  |
| 12 | Councillor's Scepter of Stamina (15939, suffix 218) | 7.3 |  |  |  | 7.3 | 9.4 | 7.9 | 10.9 | 9.0 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 8.9 |  |  |  | 8.9 | 10.6 | 10.5 | 9.2 | 13.6 | top |  |
| 13 | Opulent Scepter of Stamina (15984, suffix 218) | 7.3 |  |  |  | 7.3 | 9.4 | 7.9 | 10.9 | 9.0 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 8.9 |  |  |  | 8.9 | 10.6 | 10.5 | 9.2 | 13.6 | top |  |
| 14 | Arachnidian Branch of Stamina (15985, suffix 218) | 7.3 |  |  |  | 7.3 | 9.4 | 7.9 | 10.9 | 9.0 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 8.9 |  |  |  | 8.9 | 10.6 | 10.5 | 9.2 | 13.6 | top |  |
| 15 | Insurgent's Manifesto (271932) | 9.2 |  |  |  | 9.2 | 11.6 | 9.7 | 13.4 | 11.1 | top |  |
| 16 | Skull of Burning Shadows (13524) | 8.0 |  |  |  | 8.0 | 12.8 | 1.4 | 6.7 | 4.8 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 7.9 |  |  |  | 7.9 | 9.4 | 9.3 | 8.2 | 12.1 | top |  |
| 18 | Bloodwoven Rod of Stamina (15982, suffix 188) | 6.3 |  |  |  | 6.3 | 8.0 | 6.8 | 9.4 | 7.7 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 7.9 |  |  |  | 7.9 | 9.4 | 9.3 | 8.2 | 12.1 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 7.9 |  |  |  | 7.9 | 9.4 | 9.3 | 8.2 | 12.1 | top |  |
| 20 | Despair's End (278405) | 8.3 |  |  |  | 8.3 | 10.4 | 8.6 | 11.9 | 9.8 | top |  |
| 21 | Brightly Glowing Stone (18523) | 7.6 |  |  |  | 7.6 | 9.6 | 8.0 | 11.1 | 9.1 | top |  |
| 22 | Insurgent's Manifesto (271933) | 7.6 |  |  |  | 7.6 | 9.6 | 8.0 | 11.0 | 9.1 | top |  |
| 23 | Faintly Glowing Orb (279912) | 7.1 |  |  |  | 7.1 | 8.9 | 7.4 | 10.3 | 8.5 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 5.2 |  |  |  | 5.2 | 6.7 | 5.6 | 7.8 | 6.5 | unvalued: unmodelled use |  |
| 32 | Ancient Cornerstone Grimoire (17067) | 4.9 |  |  |  | 4.9 | 6.0 | 4.7 | 6.6 | 5.4 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 4.5 |  |  |  | 4.5 | 5.5 | 4.5 | 6.2 | 5.2 | unvalued: unmodelled use |  |
| 64 | Testament of Hope (13315) | 0.1 |  |  |  | 0.1 | 0.1 | 0.0 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -7.0 |  |  |  | -7.0 | -7.6 | -9.0 | -3.7 | -13.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | top, current | yes |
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
| 12 | Idol of the Ursine Twins (279251) | 0.0 | -1.7 |  |  | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | top, guide |  |

