# Shortlist: druid_bear_max_survival

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c7439e3882a8212676a7`, in 3m53s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 3.7% (below 8% hit), Defense 422.0 (below 440 Defense).

Final set: hit 6.8% (below 8% hit), Defense 414.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 20.7304, Hit 18.5433, Dodge 8.4704, MeleeHaste 6.8953, Crit 5.9227, Defense 1.8989
- below 8% hit: Hit 12.0665, Crit 7.3574, Dodge 6.5249, MeleeHaste 5.9575, Expertise 5.7773, Defense 1.7622
- above 8% hit: Crit 7.4794, Expertise 6.0441, Dodge 4.8715, Defense 1.6658, Hit 1.6161, Stamina 0.9985
- below 440 Defense: Expertise 27.8265, Hit 19.5461, Dodge 10.0071, Crit 8.5771, MeleeHaste 7.2194, Defense 1.7679
- above 440 Defense: Hit 17.5715, Expertise 14.2039, Dodge 7.1957, Crit 6.7623, MeleeHaste 4.4234, Agility 0.9821

## head (37 of 1257 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 117.0 |  |  |  | 117.0 | 95.3 | 99.0 | 128.4 | 109.5 | top |  |
| 2 | Roostkeeper's Visage (278273) | 119.8 |  |  |  | 119.8 | 102.5 | 103.7 | 125.3 | 100.6 | top |  |
| 3 | Hood of Fractured Halls (278972) | 116.1 |  |  |  | 116.1 | 96.9 | 82.8 | 118.1 | 112.6 | top |  |
| 4 | Grovekeeper Headdress (280986) | 102.2 |  |  | 14.3 | 116.5 | 110.9 | 109.4 | 117.3 | 101.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Mask of Festering Madness (278237) | 104.7 |  |  |  | 104.7 | 87.5 | 80.3 | 106.1 | 102.7 | top |  |
| 6 | Mask of the Dreadmother (278936) | 104.3 |  |  |  | 104.3 | 96.5 | 99.6 | 103.4 | 92.6 | top |  |
| 7 | Premier Field Marshal's Beasthide Helmet (272760) | 91.7 |  |  | 8.7 | 100.5 | 95.7 | 99.9 | 101.0 | 99.3 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Mask of the Unforgiven (13404) | 94.3 |  |  |  | 94.3 | 82.0 | 61.1 | 98.7 | 85.4 | top, guide |  |
| 9 | Outlaw's Collar (279253) | 90.7 |  |  |  | 90.7 | 85.1 | 91.8 | 94.9 | 91.6 | top, guide |  |
| 10 | Feralheart Faceguard (226801) | 91.4 |  |  | 2.4 | 93.8 | 87.9 | 91.3 | 93.7 | 88.5 | top, guide |  |
| 11 | Starsong Circlet (278457) | 88.4 |  |  |  | 88.4 | 78.0 | 60.4 | 91.7 | 88.1 | top |  |
| 12 | Grovekeeper Cowl (280998) | 78.5 |  |  | 9.9 | 88.4 | 81.8 | 73.2 | 89.9 | 85.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Antlers (280992) | 84.4 |  |  | 4.0 | 88.4 | 81.6 | 85.2 | 88.7 | 86.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Warbear Helm (252485) | 86.0 |  |  |  | 86.0 | 79.5 | 84.3 | 86.4 | 85.2 | top, guide |  |
| 15 | Feralheart Cap (226792) | 78.4 |  |  | 2.4 | 80.8 | 75.9 | 79.3 | 83.8 | 80.2 | top |  |
| 16 | Premier Field Marshal's Lunarhide Helmet (273394) | 69.9 |  |  | 8.7 | 78.7 | 78.8 | 81.9 | 79.3 | 77.6 | top |  |
| 17 | Defias Enforcer's Mask (287019) | 73.5 |  |  |  | 73.5 | 57.5 | 58.6 | 81.1 | 65.5 | top, guide: set not in the sim |  |
| 18 | Tattered Leather Hood (18698) | 78.2 |  |  |  | 78.2 | 68.0 | 61.4 | 79.5 | 76.7 | top, guide |  |
| 19 | Premier Field Marshal's Dreamhide Helmet (273402) | 67.2 |  |  | 8.7 | 75.9 | 76.0 | 78.8 | 76.6 | 74.8 | top |  |
| 20 | Eye of Rend (12587) | 72.9 |  |  |  | 72.9 | 70.8 | 66.1 | 78.0 | 71.7 | top |  |
| 21 | Premier Beasthide Shroud (272733) | 69.2 |  |  | 5.5 | 74.7 | 71.0 | 73.8 | 75.1 | 73.5 | top |  |
| 22 | Shadowcraft Cap (16707) | 70.4 |  |  | 3.8 | 74.3 | 66.6 | 71.6 | 74.4 | 73.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Helm of Fire (8348) | 50.2 | 23.2 |  |  | 73.4 | 67.5 | 71.0 | 73.5 | 72.6 | top |  |
| 25 | Bone Ring Helm (14539) | 73.0 |  |  |  | 73.0 | 70.2 | 72.9 | 73.0 | 68.0 | top, guide |  |
| 26 | Ghostshroud (11925) | 69.7 |  |  |  | 69.7 | 63.1 | 67.2 | 70.0 | 69.1 | top |  |
| 36 | Stormrage Cover (16900) | 60.2 |  |  |  | 60.2 | 62.9 | 63.0 | 61.1 | 58.3 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Grovekeeper Cover (280977) | 57.2 |  |  |  | 57.2 | 57.1 | 58.6 | 57.8 | 55.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Feralheart Headdress (226786) | 52.4 |  |  | 2.4 | 54.8 | 56.7 | 57.5 | 58.0 | 53.8 | set partner |  |
| 44 | Premier Dreamhide Headguard (273374) | 52.7 |  |  | 2.9 | 55.6 | 55.6 | 57.6 | 56.1 | 54.5 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 47 | Feralheart Cowl (226773) | 51.5 |  |  | 2.4 | 53.9 | 55.9 | 56.6 | 57.1 | 52.9 | set partner |  |
| 64 | Wildheart Cowl (16720) | 42.7 |  |  | 3.8 | 46.5 | 46.8 | 46.6 | 47.0 | 44.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Mask (16698) | 28.7 |  |  | 1.6 | 30.3 | 30.8 | 32.0 | 30.5 | 29.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Crown (16693) | 26.9 |  |  | 1.6 | 28.5 | 29.0 | 30.0 | 28.7 | 27.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | The Postmaster's Band (13390) | 24.0 |  |  | 3.9 | 27.9 | 28.6 | 29.2 | 28.2 | 27.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 110 | Magister's Crown (16686) | 24.2 |  |  | 1.6 | 25.8 | 26.7 | 27.2 | 26.0 | 25.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Twilight Cultist Cowl (20408) | 13.5 |  |  |  | 13.5 | 13.6 | 13.1 | 13.7 | 12.4 | unvalued: set not in the sim |  |
| 139 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (28 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gorget of Remorse (278475) | 54.8 |  |  |  | 54.8 | 33.7 | 29.8 | 63.2 | 47.3 | top |  |
| 2 | Locket of Forbidden Love (279498) | 48.0 |  |  |  | 48.0 | 31.4 | 35.0 | 58.9 | 43.6 | top |  |
| 3 | Great Bear's Mark (278323) | 51.8 |  |  |  | 51.8 | 35.0 | 36.3 | 58.3 | 40.5 | top |  |
| 4 | Hunter's Trophy (278980) | 50.8 |  |  |  | 50.8 | 36.0 | 22.9 | 52.2 | 50.3 | top | yes |
| 5 | Horn of Ve'han (275736) | 42.6 |  |  |  | 42.6 | 33.3 | 20.4 | 43.3 | 36.7 | top, guide |  |
| 6 | Onyxia Tooth Pendant (18404) | 38.2 |  |  |  | 38.2 | 30.5 | 22.5 | 41.8 | 38.8 | top |  |
| 7 | Skywarden Pendant (278298) | 39.1 |  |  |  | 39.1 | 28.6 | 21.5 | 41.2 | 39.4 | top |  |
| 8 | Oath of Elune (278538) | 38.9 |  |  |  | 38.9 | 35.3 | 35.1 | 39.9 | 33.1 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 32.8 |  |  |  | 32.8 | 25.1 | 29.7 | 32.5 | 33.8 | top, current |  |
| 10 | Beads of Ogre Might (22150) | 31.5 |  |  |  | 31.5 | 24.0 | 14.1 | 32.5 | 30.5 | top, guide |  |
| 11 | Star of Mystaria (12103) | 30.4 |  |  |  | 30.4 | 22.0 | 9.3 | 31.7 | 29.5 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 30.2 |  |  |  | 30.2 | 23.4 | 14.6 | 31.3 | 29.9 | top |  |
| 13 | Pendant of Celerity (22340) | 27.9 |  |  |  | 27.9 | 17.9 | 9.4 | 28.7 | 27.4 | top |  |
| 14 | Talisman of Evasion (13177) | 27.4 |  |  |  | 27.4 | 21.8 | 21.1 | 28.0 | 20.3 | top, guide |  |
| 15 | Riptide Pendant (278933) | 25.0 |  |  |  | 25.0 | 25.1 | 25.8 | 27.7 | 25.9 | top |  |
| 16 | Eskhandar's Collar (18205) | 22.8 |  |  | 2.0 | 24.8 | 25.3 | 26.5 | 27.6 | 26.0 | top |  |
| 17 | Evil Eye Pendant (18381) | 27.4 |  |  |  | 27.4 | 21.1 | 23.3 | 26.2 | 20.8 | top, guide |  |
| 18 | Sentimental Locket (276740) | 25.5 |  |  |  | 25.5 | 20.1 | 8.8 | 26.7 | 24.6 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 25.5 |  |  |  | 25.5 | 21.7 | 24.6 | 25.4 | 26.2 | top |  |
| 20 | Nacreous Shell Necklace (22403) | 24.9 |  |  |  | 24.9 | 18.5 | 8.8 | 25.9 | 24.2 | top |  |
| 21 | Medallion of Grand Marshal Morris (13091) | 25.3 |  |  |  | 25.3 | 23.8 | 23.6 | 24.0 | 15.3 | top, guide |  |
| 22 | Verek's Collar (11755) | 24.0 |  |  |  | 24.0 | 21.1 | 19.8 | 25.2 | 19.8 | top |  |
| 23 | Whisperchain Amulet (278453) | 20.8 |  |  |  | 20.8 | 23.6 | 24.6 | 23.6 | 22.5 | top |  |
| 24 | Sentinel's Medallion (19538) | 23.1 |  |  |  | 23.1 | 17.5 | 21.7 | 22.8 | 24.2 | top |  |
| 25 | Mark of Captivity (287024) | 23.5 |  |  |  | 23.5 | 22.1 | 22.7 | 22.9 | 18.7 | top |  |
| 27 | Prismatic Pendant of the Champion (12048, suffix 990417) | 20.7 |  |  |  | 20.7 | 19.5 | 20.4 | 20.3 | 17.9 | top |  |
| 28 | Shockseed Amulet (278546) | 17.4 |  |  |  | 17.4 | 19.0 | 20.8 | 20.6 | 20.8 | top |  |
| 72 | Lei of Lilies (1315) | 9.0 |  |  |  | 9.0 | 8.7 | 10.0 | 9.0 | 9.5 | unvalued: unmodelled use |  |

## shoulder (38 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Doomwarden Spaulders (278987) | 108.1 |  |  |  | 108.1 | 87.6 | 88.0 | 116.1 | 88.9 | top |  |
| 2 | Grovekeeper Spaulders (280987) | 91.9 |  |  | 14.3 | 106.2 | 99.6 | 102.5 | 105.5 | 96.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Grovekeeper Spaulders (273898) | 79.1 |  |  | 14.3 | 93.3 | 88.1 | 90.4 | 92.8 | 84.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 91.0 |  |  |  | 91.0 | 84.7 | 87.0 | 89.9 | 78.5 | top |  |
| 5 | Premier Marshal's Beasthide Spaulders (272758) | 75.8 |  |  | 8.7 | 84.6 | 80.9 | 84.1 | 85.0 | 83.3 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Spaulders of Lost Paths (278421) | 82.9 |  |  |  | 82.9 | 69.6 | 63.7 | 84.0 | 81.0 | top |  |
| 7 | Twin Fang Mantle (278660) | 81.0 |  |  |  | 81.0 | 71.9 | 69.4 | 81.9 | 78.8 | top |  |
| 8 | Highlander's Leather Shoulders (20059) | 77.9 |  |  | 3.3 | 81.2 | 74.0 | 77.6 | 81.4 | 79.8 | top |  |
| 9 | Grovekeeper Mantle (280993) | 73.4 |  |  | 4.0 | 77.3 | 72.6 | 75.4 | 77.7 | 75.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Theramore Pauldrons (271955) | 73.7 |  |  |  | 73.7 | 65.7 | 71.2 | 76.4 | 73.8 | top |  |
| 11 | Highlander's Lizardhide Shoulders (20060) | 72.3 |  |  | 2.1 | 74.4 | 69.7 | 72.1 | 74.7 | 72.7 | top |  |
| 12 | Feralheart Pauldrons (226798) | 72.0 |  |  | 2.4 | 74.5 | 70.1 | 71.7 | 74.2 | 67.8 | top, guide |  |
| 13 | Premier Marshal's Lunarhide Spaulders (273392) | 62.8 |  |  | 8.7 | 71.6 | 71.7 | 73.7 | 72.1 | 70.2 | top |  |
| 14 | Auroral Epaulets (278607) | 70.6 |  |  |  | 70.6 | 57.7 | 34.4 | 73.2 | 66.0 | top |  |
| 15 | Truestrike Shoulders (12927) | 71.0 |  |  |  | 71.0 | 60.6 | 44.7 | 73.0 | 67.5 | top, guide |  |
| 16 | Premier Marshal's Dreamhide Spaulders (273400) | 59.0 |  |  | 8.7 | 67.8 | 67.8 | 70.0 | 68.4 | 66.5 | top |  |
| 17 | Grovekeeper Mantle (273890) | 63.4 |  |  | 4.0 | 67.3 | 63.4 | 65.7 | 67.7 | 65.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 18 | Deepburn Mantle (278946) | 61.4 |  |  |  | 61.4 | 53.1 | 38.1 | 65.8 | 59.9 | top |  |
| 19 | Death's Clutch (14503) | 63.4 |  |  |  | 63.4 | 55.8 | 51.2 | 64.4 | 61.3 | top |  |
| 20 | Golden Mantle of the Dawn (19058) | 63.6 |  |  |  | 63.6 | 58.7 | 61.7 | 63.9 | 62.5 | top |  |
| 21 | Shadowcraft Spaulders (16708) | 59.6 |  |  | 3.8 | 63.4 | 54.4 | 56.6 | 63.7 | 62.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Premier Beasthide Epaulets (272732) | 55.8 |  |  | 5.5 | 61.3 | 58.9 | 60.8 | 61.7 | 60.0 | top |  |
| 23 | Feralheart Spaulders (226778) | 57.5 |  |  | 2.4 | 59.9 | 54.0 | 43.6 | 61.4 | 57.2 | set partner |  |
| 24 | Feralheart Epaulets (226790) | 57.3 |  |  | 2.4 | 59.7 | 56.6 | 58.4 | 61.3 | 58.5 | top |  |
| 25 | Grovekeeper Shoulderpads (280999) | 49.0 |  |  | 9.9 | 58.9 | 59.9 | 60.9 | 60.2 | 60.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 28 | Stormshroud Shoulders (15058) | 52.1 |  |  | 0.3 | 52.5 | 52.0 | 50.9 | 57.1 | 50.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Grovekeeper Shoulderpads (273886) | 43.0 |  |  | 9.9 | 52.8 | 53.8 | 54.7 | 54.1 | 54.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 52.3 |  |  |  | 52.3 | 47.7 | 50.7 | 52.4 | 51.4 | guide |  |
| 42 | Grovekeeper Pauldrons (280976) | 49.4 |  |  |  | 49.4 | 49.3 | 50.3 | 49.9 | 47.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Premier Dreamhide Shoulders (273375) | 45.1 |  |  | 2.9 | 48.1 | 48.2 | 49.5 | 48.5 | 46.9 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 47 | Defias Enforcer's Shoulderpads (276741) | 47.0 |  |  |  | 47.0 | 46.8 | 47.0 | 48.8 | 45.7 | unvalued: set not in the sim |  |
| 57 | Grovekeeper Pauldrons (273894) | 43.3 |  |  |  | 43.3 | 43.3 | 44.1 | 43.8 | 41.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 58 | Feralheart Mantle (226785) | 39.9 |  |  | 2.4 | 42.3 | 42.7 | 43.0 | 42.8 | 40.5 | set partner |  |
| 68 | Wildheart Spaulders (16718) | 35.2 |  |  | 3.8 | 39.1 | 39.7 | 39.7 | 39.5 | 37.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mantle (16701) | 26.3 |  |  | 1.6 | 27.9 | 28.2 | 29.3 | 28.1 | 27.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Mantle (16689) | 19.1 |  |  | 1.6 | 20.7 | 21.4 | 21.5 | 20.9 | 19.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Mantle (16695) | 17.3 |  |  | 1.6 | 18.9 | 19.6 | 19.5 | 19.1 | 18.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Twilight Cultist Mantle (20406) | 12.4 |  |  |  | 12.4 | 12.5 | 12.1 | 12.6 | 11.4 | unvalued: set not in the sim |  |

## back (26 of 1478 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 72.9 |  |  |  | 72.9 | 47.3 | 47.5 | 83.6 | 54.6 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 60.7 |  |  |  | 60.7 | 45.8 | 36.5 | 61.9 | 59.8 | top, guide |  |
| 3 | Regent's Veil (278550) | 60.3 |  |  |  | 60.3 | 52.5 | 43.5 | 61.0 | 55.1 | top |  |
| 4 | Cloak of the Unerring (278412) | 57.0 |  |  |  | 57.0 | 46.8 | 38.2 | 58.1 | 55.5 | top |  |
| 5 | Eskhandar's Pelt (18204) | 48.6 |  |  | 2.0 | 50.6 | 45.0 | 35.2 | 54.5 | 49.9 | top |  |
| 6 | Stalwart Cloak (272415) | 45.2 |  |  |  | 45.2 | 38.6 | 29.3 | 46.3 | 44.0 | top, guide |  |
| 7 | Howler's Furs (272414) | 43.3 |  |  |  | 43.3 | 35.8 | 25.6 | 44.5 | 41.6 | top, guide |  |
| 8 | Shifting Cloak (18511) | 41.9 |  |  |  | 41.9 | 33.8 | 36.1 | 43.3 | 40.9 | top |  |
| 9 | Astral Veil (278539) | 40.5 |  |  |  | 40.5 | 33.6 | 22.9 | 41.8 | 39.0 | top |  |
| 10 | Drape of the Black Thorn (278215) | 36.9 |  |  |  | 36.9 | 37.3 | 38.3 | 39.8 | 37.2 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 38.4 |  |  |  | 38.4 | 33.9 | 36.7 | 38.4 | 38.3 | top |  |
| 12 | Decayer's Drape (278270) | 36.0 |  |  |  | 36.0 | 30.4 | 20.6 | 38.0 | 37.9 | top |  |
| 13 | Redoubt Cloak (18495) | 36.4 |  |  |  | 36.4 | 35.2 | 36.0 | 35.7 | 29.1 | top, guide |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 36.3 |  |  |  | 36.3 | 32.8 | 35.4 | 36.3 | 36.3 | top, guide |  |
| 15 | Phantom Commander Cloak (278259) | 35.4 |  |  |  | 35.4 | 27.1 | 31.0 | 35.2 | 35.5 | top |  |
| 16 | Pale Moon Cloak (18734) | 34.3 |  |  |  | 34.3 | 33.3 | 30.2 | 34.9 | 33.8 | top |  |
| 17 | Cloak of the Honor Guard (20073) | 34.6 |  |  |  | 34.6 | 31.7 | 33.0 | 34.8 | 34.1 | top |  |
| 18 | Fel Cape (279269) | 31.0 |  |  |  | 31.0 | 32.2 | 33.8 | 33.9 | 31.8 | top |  |
| 19 | Predator's Shroud (287044) | 33.3 |  |  |  | 33.3 | 29.5 | 32.4 | 33.3 | 33.5 | top |  |
| 20 | Shadow Prowler's Cloak (22269) | 32.7 |  |  |  | 32.7 | 27.0 | 30.8 | 32.6 | 33.1 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 32.1 |  |  |  | 32.1 | 28.7 | 24.6 | 32.7 | 31.5 | top |  |
| 22 | Chromatic Cloak (18509) | 28.9 |  |  |  | 28.9 | 32.3 | 32.4 | 32.0 | 29.7 | top |  |
| 23 | Bloodmoon Cloak (12967) | 31.0 |  |  |  | 31.0 | 30.6 | 32.1 | 30.7 | 27.4 | top |  |
| 24 | Drape of the Black March (278917) | 27.8 |  |  |  | 27.8 | 30.2 | 30.8 | 32.0 | 28.6 | top |  |
| 25 | The Emperor's New Cape (11930) | 31.1 |  |  |  | 31.1 | 28.0 | 31.1 | 31.1 | 31.5 | top |  |
| 36 | Cloak of Warding (18413) | 27.9 |  |  |  | 27.9 | 27.5 | 26.2 | 27.3 | 21.7 | guide |  |

## chest (34 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 139.3 |  |  |  | 139.3 | 97.0 | 82.1 | 149.2 | 128.4 | top |  |
| 2 | Grovekeeper Armor (280988) | 111.9 |  |  | 14.3 | 126.2 | 118.6 | 121.9 | 125.7 | 115.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Tunic of the Restless (278449) | 119.2 |  |  |  | 119.2 | 101.6 | 94.0 | 120.9 | 117.0 | top |  |
| 4 | Dreambound Husk (278429) | 119.4 |  |  |  | 119.4 | 111.1 | 112.0 | 118.5 | 104.1 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 113.6 |  |  |  | 113.6 | 101.5 | 94.1 | 119.0 | 111.4 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 114.4 |  |  |  | 114.4 | 96.6 | 92.0 | 115.7 | 112.0 | top |  |
| 7 | Premier Field Marshal's Beasthide Breastplate (272761) | 94.1 |  |  | 8.7 | 102.8 | 103.4 | 106.0 | 106.5 | 101.7 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Feralheart Armor (226804) | 103.4 |  |  | 2.4 | 105.9 | 99.6 | 102.6 | 105.6 | 98.8 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 101.0 |  |  | 4.0 | 104.9 | 95.7 | 100.7 | 105.3 | 102.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Grovekeeper Vest (281000) | 91.6 |  |  | 9.9 | 101.5 | 93.1 | 80.8 | 103.5 | 97.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 11 | Dawn Armor (252483) | 99.1 |  |  |  | 99.1 | 81.5 | 76.8 | 102.7 | 97.5 | top |  |
| 12 | Premier Field Marshal's Lunarhide Breastplate (273395) | 82.7 |  |  | 8.7 | 91.5 | 93.3 | 95.8 | 95.1 | 90.5 | top |  |
| 13 | Shadowcraft Tunic (16721) | 88.5 |  |  | 3.8 | 92.3 | 78.0 | 74.9 | 93.3 | 90.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Feralheart Tunic (226795) | 84.3 |  |  | 2.4 | 86.8 | 82.2 | 85.2 | 89.8 | 85.5 | top |  |
| 15 | Premier Field Marshal's Dreamhide Breastplate (273403) | 76.4 |  |  | 8.7 | 85.1 | 85.3 | 87.7 | 85.9 | 83.2 | top |  |
| 16 | Songbird Blouse (13378) | 86.1 |  |  |  | 86.1 | 80.6 | 82.6 | 85.6 | 77.2 | top, guide |  |
| 17 | Timbermaw Tunic (252484) | 82.4 |  |  |  | 82.4 | 75.7 | 76.6 | 85.4 | 80.0 | top, guide |  |
| 18 | Premier Beasthide Tunic (272730) | 69.0 |  |  | 5.5 | 74.5 | 74.6 | 76.0 | 76.5 | 73.0 | top |  |
| 19 | Cadaverous Armor (14637) | 66.5 |  |  | 8.3 | 74.8 | 72.1 | 70.2 | 76.3 | 71.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Demonhide Harness (278608) | 72.6 |  |  |  | 72.6 | 74.4 | 75.5 | 76.0 | 70.8 | top |  |
| 21 | Ghansurok Hide Tunic (275708) | 73.7 |  |  |  | 73.7 | 63.9 | 69.4 | 73.7 | 72.5 | top |  |
| 23 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 72.7 |  |  |  | 72.7 | 71.0 | 71.2 | 72.5 | 64.4 | top |  |
| 25 | Defias Enforcer's Chest (287020) | 72.2 |  |  |  | 72.2 | 63.6 | 67.4 | 72.4 | 70.7 | unvalued: set not in the sim |  |
| 31 | Grovekeeper Chestguard (280974) | 68.4 |  |  |  | 68.4 | 68.5 | 69.9 | 69.1 | 65.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 39 | Feralheart Embrace (226783) | 61.3 |  |  | 2.4 | 63.7 | 64.4 | 64.5 | 64.3 | 61.2 | set partner |  |
| 40 | Premier Dreamhide Tunic (273380) | 59.5 |  |  | 2.9 | 62.4 | 62.5 | 64.3 | 63.1 | 60.8 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 45 | Stormshroud Armor (15056) | 55.1 |  |  | 0.3 | 55.5 | 56.8 | 54.0 | 62.9 | 53.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Feralheart Vest (226776) | 54.4 |  |  | 2.4 | 56.8 | 58.5 | 59.1 | 58.4 | 58.4 | set partner |  |
| 61 | Wildheart Vest (16706) | 49.3 |  |  | 3.8 | 53.1 | 53.8 | 53.9 | 53.8 | 50.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Dreadmist Robe (16700) | 36.8 |  |  | 1.6 | 38.4 | 39.3 | 41.0 | 39.2 | 39.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Tunic (13388) | 30.3 |  |  | 3.9 | 34.2 | 34.8 | 35.6 | 34.6 | 33.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 133 | Devout Robe (16690) | 30.7 |  |  | 1.6 | 32.3 | 32.9 | 33.7 | 32.6 | 31.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Magister's Robes (16688) | 27.1 |  |  | 1.6 | 28.7 | 29.6 | 29.9 | 29.0 | 27.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Twilight Cultist Robe (20407) | 16.5 |  |  |  | 16.5 | 16.7 | 16.0 | 16.7 | 15.2 | unvalued: set not in the sim |  |

## wrist (28 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 75.4 |  |  |  | 75.4 | 62.6 | 46.4 | 77.1 | 70.7 | top |  |
| 2 | Astral Bindings (278300) | 70.6 |  |  |  | 70.6 | 55.4 | 56.2 | 76.5 | 57.6 | top |  |
| 3 | Nightwarden Bindings (278977) | 74.7 |  |  |  | 74.7 | 58.3 | 46.7 | 76.2 | 73.0 | top, current | yes |
| 4 | Stillwind's Bindings (278502) | 63.2 |  |  |  | 63.2 | 51.5 | 44.4 | 64.3 | 61.8 | top |  |
| 5 | Blackmist Armguards (12966) | 51.9 |  |  |  | 51.9 | 46.2 | 36.0 | 53.3 | 50.3 | top, guide |  |
| 6 | Premier Knight-Captain's Beasthide Bracers (272754) | 51.8 |  |  |  | 51.8 | 48.3 | 51.0 | 52.1 | 51.3 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 49.9 |  |  |  | 49.9 | 42.5 | 46.1 | 49.9 | 49.4 | top |  |
| 8 | Feralheart Wristguards (226796) | 46.4 |  |  | 2.4 | 48.9 | 46.0 | 47.6 | 48.7 | 45.2 | top, guide |  |
| 9 | Bands of the Abyss (278435) | 46.8 |  |  |  | 46.8 | 40.3 | 43.6 | 46.8 | 46.2 | top |  |
| 10 | Dreamsap Wristguards (278542) | 44.1 |  |  |  | 44.1 | 37.9 | 27.6 | 45.4 | 41.9 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 43.6 |  |  |  | 43.6 | 37.0 | 40.2 | 43.6 | 43.2 | top |  |
| 12 | Magistrate's Cuffs (18726) | 42.4 |  |  |  | 42.4 | 41.3 | 41.8 | 41.8 | 34.7 | top |  |
| 13 | Feralheart Bands (226788) | 38.4 |  |  | 2.4 | 40.9 | 37.6 | 39.2 | 41.0 | 40.0 | top |  |
| 14 | Premier Knight-Captain's Lunarhide Bracers (273389) | 39.1 |  |  |  | 39.1 | 39.1 | 41.0 | 39.4 | 38.6 | top |  |
| 15 | Yeti Hide Bracers (19113) | 40.7 |  |  |  | 40.7 | 37.3 | 39.7 | 40.9 | 40.3 | top |  |
| 16 | Bracers of the Eclipse (18375) | 40.3 |  |  |  | 40.3 | 36.0 | 38.1 | 40.5 | 39.6 | top |  |
| 17 | Premier Knight-Captain's Dreamhide Bracers (273397) | 38.2 |  |  |  | 38.2 | 38.3 | 40.0 | 38.5 | 37.6 | top |  |
| 18 | Wristguards of Renown (22204) | 39.5 |  |  |  | 39.5 | 35.4 | 37.6 | 39.7 | 39.0 | top |  |
| 19 | Black Court Bindings (279047) | 38.2 |  |  |  | 38.2 | 31.7 | 22.0 | 39.4 | 36.9 | top |  |
| 20 | Shadowcraft Bracers (16710) | 35.5 |  |  | 3.8 | 39.3 | 34.1 | 37.2 | 39.3 | 39.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Malefic Bracers (18700) | 39.2 |  |  |  | 39.2 | 36.6 | 38.9 | 39.1 | 37.0 | top, guide |  |
| 23 | Premier Beasthide Armsplints (272707) | 37.2 |  |  |  | 37.2 | 35.2 | 36.9 | 37.5 | 36.7 | top |  |
| 51 | Feralheart Wraps (226775) | 24.1 |  |  | 2.4 | 26.5 | 26.8 | 27.1 | 26.8 | 25.5 | set partner |  |
| 52 | Feralheart Bindings (226782) | 24.1 |  |  | 2.4 | 26.5 | 26.8 | 27.1 | 26.8 | 25.5 | set partner |  |
| 64 | Wildheart Bracers (16714) | 18.2 |  |  | 3.8 | 22.0 | 22.3 | 21.5 | 22.2 | 20.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Bracers (16703) | 16.5 |  |  | 1.6 | 18.1 | 18.3 | 19.2 | 18.2 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Bracers (16697) | 13.8 |  |  | 1.6 | 15.4 | 15.5 | 16.1 | 15.5 | 15.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Bindings (16683) | 12.7 |  |  | 1.6 | 14.3 | 15.0 | 15.5 | 14.8 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (38 of 1178 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 116.5 |  |  |  | 116.5 | 80.9 | 82.3 | 130.2 | 94.4 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 98.3 |  |  | 14.3 | 112.6 | 93.2 | 93.8 | 119.7 | 94.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Gloves of Bitter Service (278464) | 109.4 |  |  |  | 109.4 | 87.7 | 75.5 | 115.4 | 90.7 | top |  |
| 4 | Mooncrusher Handguards (278924) | 99.7 |  |  |  | 99.7 | 80.9 | 81.3 | 107.0 | 82.5 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 82.9 |  |  | 14.3 | 97.2 | 81.2 | 81.8 | 103.0 | 82.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Songwood Grasps (278941) | 80.9 |  |  |  | 80.9 | 68.1 | 42.3 | 83.6 | 75.0 | top |  |
| 7 | Premier Lieutenant Commander's Beasthide Gauntlets (272757) | 72.7 |  |  | 8.7 | 81.5 | 76.6 | 80.1 | 81.8 | 80.5 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Godhunter Grips (278390) | 79.3 |  |  |  | 79.3 | 68.1 | 66.7 | 80.0 | 77.7 | top |  |
| 9 | Gloves of Stolen Divinity (280209) | 73.7 |  |  |  | 73.7 | 66.6 | 70.8 | 76.5 | 73.5 | top |  |
| 10 | Feralheart Grips (226802) | 71.5 |  |  | 2.4 | 73.9 | 67.7 | 67.2 | 74.8 | 64.3 | top, guide |  |
| 11 | Grovekeeper Mitts (280997) | 68.1 |  |  | 4.0 | 72.0 | 65.3 | 69.2 | 72.2 | 71.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Theramore Gloves (271948) | 71.6 |  |  |  | 71.6 | 61.3 | 67.0 | 71.6 | 71.2 | top |  |
| 13 | Devilsaur Gauntlets (15063) | 43.7 |  |  | 18.5 | 62.3 | 62.9 | 62.8 | 65.4 | 61.5 | top |  |
| 14 | Premier Lieutenant Commander's Lunarhide Gauntlets (273391) | 53.5 |  |  | 8.7 | 62.2 | 62.3 | 64.7 | 62.7 | 61.4 | top |  |
| 15 | Grovekeeper Mitts (273889) | 59.6 |  |  | 4.0 | 63.6 | 57.7 | 61.1 | 63.7 | 62.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Premier Lieutenant Commander's Dreamhide Gauntlets (273399) | 51.7 |  |  | 8.7 | 60.4 | 60.5 | 62.7 | 60.9 | 59.5 | top |  |
| 17 | Quickdraw Gloves (18377) | 61.5 |  |  |  | 61.5 | 56.6 | 56.7 | 61.6 | 52.4 | top |  |
| 18 | Theramore Gloves (271949) | 61.4 |  |  |  | 61.4 | 52.6 | 57.3 | 61.4 | 60.9 | top |  |
| 19 | Vaelorian's Clutches (278264) | 59.1 |  |  |  | 59.1 | 52.5 | 55.7 | 59.3 | 58.0 | top |  |
| 20 | Premier Beasthide Gloves (272709) | 52.2 |  |  | 5.5 | 57.7 | 54.8 | 57.1 | 58.1 | 56.9 | top |  |
| 21 | Plaguebat Fur Gloves (18744) | 57.5 |  |  |  | 57.5 | 54.1 | 56.3 | 57.3 | 53.2 | top |  |
| 22 | Timbermaw Brawlers (19049) | 56.6 |  |  |  | 56.6 | 50.3 | 52.5 | 56.8 | 55.3 | top |  |
| 23 | Grovekeeper Grips (281003) | 44.7 |  |  | 9.9 | 54.6 | 54.6 | 55.8 | 55.0 | 53.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 54.8 |  |  |  | 54.8 | 49.6 | 53.1 | 54.9 | 54.2 | guide |  |
| 25 | Shadowcraft Gloves (16712) | 49.9 |  |  | 3.8 | 53.7 | 48.1 | 50.9 | 53.9 | 52.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Grovekeeper Handguards (280965) | 50.7 |  |  |  | 50.7 | 52.1 | 53.4 | 53.7 | 50.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 27 | Cadaverous Gloves (14640) | 44.7 |  |  | 8.3 | 53.0 | 51.7 | 51.1 | 53.4 | 51.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 29 | Feralheart Fists (226793) | 50.5 |  |  | 2.4 | 52.9 | 48.2 | 50.4 | 53.1 | 51.7 | set partner |  |
| 30 | Stormshroud Gloves (21278) | 47.8 |  |  | 0.3 | 48.1 | 43.3 | 32.1 | 52.1 | 46.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 31 | Grovekeeper Grips (273885) | 39.3 |  |  | 9.9 | 49.2 | 49.2 | 50.3 | 49.6 | 48.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Grovekeeper Handguards (273893) | 45.3 |  |  |  | 45.3 | 46.6 | 47.9 | 48.3 | 44.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Premier Dreamhide Gloves (273377) | 39.8 |  |  | 2.9 | 42.7 | 42.8 | 44.2 | 43.1 | 41.8 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 51 | Dreadmist Wraps (16705) | 41.4 |  |  | 1.6 | 42.9 | 36.5 | 27.2 | 44.2 | 41.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Feralheart Hands (226777) | 33.0 |  |  | 2.4 | 35.4 | 35.8 | 36.2 | 35.8 | 34.1 | set partner |  |
| 72 | Feralheart Gauntlets (226784) | 32.1 |  |  | 2.4 | 34.5 | 34.8 | 35.2 | 34.9 | 33.1 | set partner |  |
| 103 | Wildheart Gloves (16717) | 22.4 |  |  | 3.8 | 26.2 | 26.7 | 25.9 | 26.6 | 24.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Magister's Gloves (16684) | 18.3 |  |  | 1.6 | 19.9 | 20.2 | 20.8 | 20.1 | 19.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Gloves (16692) | 18.3 |  |  | 1.6 | 19.9 | 20.1 | 20.7 | 20.1 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 973 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 91.5 |  |  |  | 91.5 | 80.2 | 84.6 | 90.0 | 78.7 | top, current | yes |
| 2 | Lover's Guile (278965) | 88.7 |  |  |  | 88.7 | 72.6 | 64.7 | 90.0 | 86.9 | top |  |
| 3 | Winterhide Cinch (278616) | 68.6 |  |  |  | 68.6 | 56.1 | 56.7 | 78.1 | 62.0 | top |  |
| 4 | Moonsplitter Cord (278308) | 70.7 |  |  |  | 70.7 | 57.9 | 51.2 | 74.3 | 69.8 | top |  |
| 5 | Feralheart Waistguard (226797) | 66.3 |  |  | 2.4 | 68.7 | 63.7 | 65.7 | 68.0 | 60.7 | top, guide |  |
| 6 | Premier Knight-Captain's Beasthide Waistguard (272756) | 66.6 |  |  |  | 66.6 | 62.0 | 65.8 | 66.9 | 66.0 | top |  |
| 7 | Wildkeeper's Cord (278204) | 63.2 |  |  |  | 63.2 | 53.8 | 38.8 | 65.2 | 60.5 | top |  |
| 8 | Feralheart Girdle (226789) | 60.0 |  |  | 2.4 | 62.4 | 54.0 | 48.8 | 63.3 | 60.7 | top, guide |  |
| 9 | Shifter's Belt (272396) | 63.0 |  |  |  | 63.0 | 53.5 | 58.2 | 62.9 | 62.4 | top, guide |  |
| 10 | Veilpiercer Girdle (280070) | 57.0 |  |  |  | 57.0 | 52.9 | 54.4 | 56.1 | 47.1 | top |  |
| 11 | Cadaverous Belt (14636) | 46.8 |  |  | 8.3 | 55.1 | 52.8 | 52.0 | 56.3 | 52.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 12 | Vosh'gajin's Strand (13962) | 51.5 |  |  |  | 51.5 | 50.3 | 48.1 | 55.2 | 43.5 | top |  |
| 13 | Might of the Timbermaw (19044) | 53.6 |  |  |  | 53.6 | 47.2 | 49.6 | 53.7 | 52.5 | top |  |
| 14 | Dinosaur Hide Belt (287040) | 53.5 |  |  |  | 53.5 | 49.2 | 52.6 | 53.6 | 53.1 | top, guide |  |
| 15 | Nagmara's Whipping Belt (11866) | 53.5 |  |  |  | 53.5 | 51.6 | 51.4 | 52.6 | 43.1 | top |  |
| 16 | Premier Knight-Captain's Lunarhide Waistguard (273390) | 50.7 |  |  |  | 50.7 | 50.8 | 53.3 | 51.2 | 50.1 | top |  |
| 17 | Girdle of Beastial Fury (11686) | 52.4 |  |  |  | 52.4 | 50.1 | 49.3 | 52.1 | 44.6 | top |  |
| 18 | Highlander's Leather Girdle (20045) | 45.9 |  |  | 3.3 | 49.2 | 49.7 | 49.2 | 52.3 | 48.2 | top |  |
| 19 | Shadowcraft Belt (16713) | 47.3 |  |  | 3.8 | 51.2 | 45.5 | 48.4 | 51.3 | 50.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Premier Knight-Captain's Dreamhide Waistguard (273398) | 48.9 |  |  |  | 48.9 | 48.9 | 51.2 | 49.3 | 48.2 | top |  |
| 21 | Serpentine Sash (13118) | 50.7 |  |  |  | 50.7 | 45.1 | 48.4 | 50.9 | 50.2 | top |  |
| 22 | Frostbite Girdle (14502) | 50.3 |  |  |  | 50.3 | 44.7 | 48.5 | 50.4 | 49.9 | top |  |
| 23 | Stormpike Leather Girdle (19093) | 49.7 |  |  |  | 49.7 | 45.3 | 47.9 | 49.9 | 49.0 | top |  |
| 24 | Premier Beasthide Girdle (272711) | 49.6 |  |  |  | 49.6 | 46.7 | 48.9 | 49.9 | 48.8 | top |  |
| 25 | Belt of the Trickster (22325) | 49.5 |  |  |  | 49.5 | 41.7 | 46.3 | 49.4 | 49.2 | top |  |
| 26 | Cloudrunner Girdle (13252) | 47.5 |  |  |  | 47.5 | 42.0 | 43.2 | 47.5 | 46.0 | guide |  |
| 28 | Hivethrasher's Girdle (275614) | 46.1 |  |  |  | 46.1 | 43.1 | 46.4 | 46.3 | 45.8 | guide |  |
| 35 | Feralheart Sash (226772) | 36.7 |  |  | 2.4 | 39.2 | 41.1 | 41.5 | 42.2 | 38.7 | set partner |  |
| 36 | Highlander's Lizardhide Girdle (20046) | 36.6 |  |  | 2.1 | 38.7 | 40.8 | 40.7 | 41.7 | 38.1 | set partner |  |
| 56 | Feralheart Cord (226780) | 32.6 |  |  | 2.4 | 35.0 | 35.3 | 36.0 | 35.4 | 33.8 | set partner |  |
| 67 | Wildheart Belt (16716) | 28.0 |  |  | 3.8 | 31.8 | 32.3 | 32.6 | 32.1 | 30.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Belt (16702) | 18.8 |  |  | 1.6 | 20.3 | 20.8 | 21.6 | 20.7 | 20.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Belt (16685) | 15.2 |  |  | 1.6 | 16.8 | 17.6 | 17.9 | 17.1 | 16.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Belt (16696) | 13.4 |  |  | 1.6 | 15.0 | 15.6 | 15.7 | 15.2 | 14.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (40 of 1323 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 125.4 |  |  |  | 125.4 | 102.7 | 105.9 | 131.7 | 107.0 | top, guide |  |
| 2 | Dusksong Dungarees (278294) | 117.0 |  |  |  | 117.0 | 95.0 | 100.6 | 127.9 | 110.1 | top |  |
| 3 | Grovekeeper Leggings (280989) | 110.5 |  |  | 14.3 | 124.8 | 115.2 | 119.1 | 124.1 | 114.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Leggings of Forgotten Duty (278248) | 109.8 |  |  |  | 109.8 | 98.7 | 98.1 | 112.2 | 89.6 | top |  |
| 5 | Premier Marshal's Beasthide Legguards (272759) | 101.0 |  |  | 8.7 | 109.8 | 102.2 | 104.6 | 112.0 | 106.9 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Nightsaber Leggings (279488) | 110.2 |  |  |  | 110.2 | 93.7 | 90.6 | 111.4 | 108.8 | top |  |
| 7 | Leggings of the White Summit (278319) | 106.6 |  |  |  | 106.6 | 97.9 | 85.6 | 111.2 | 103.9 | top |  |
| 8 | Grovekeeper Leggings (273896) | 94.7 |  |  | 14.3 | 109.0 | 100.8 | 104.1 | 108.3 | 100.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 9 | Feralheart Legguards (226799) | 97.1 |  |  | 2.4 | 99.6 | 93.8 | 96.5 | 98.9 | 89.0 | top, guide |  |
| 10 | Sentinel's Leather Pants (22749) | 96.6 |  |  |  | 96.6 | 88.0 | 95.3 | 99.4 | 97.0 | top |  |
| 11 | Grovekeeper Kilt (280995) | 90.2 |  |  | 4.0 | 94.1 | 87.0 | 91.0 | 94.5 | 92.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Premier Marshal's Lunarhide Legguards (273393) | 77.2 |  |  | 8.7 | 85.9 | 87.7 | 90.4 | 89.5 | 85.4 | top |  |
| 13 | Plaguehound Leggings (18736) | 87.3 |  |  |  | 87.3 | 70.4 | 65.5 | 88.3 | 85.5 | top |  |
| 14 | Blademaster Leggings (12963) | 80.9 |  |  |  | 80.9 | 71.6 | 56.3 | 88.2 | 75.3 | top |  |
| 15 | Premier Marshal's Dreamhide Legguards (273401) | 74.4 |  |  | 8.7 | 83.2 | 83.2 | 86.3 | 83.9 | 81.9 | top |  |
| 16 | Warstrife Leggings (11821) | 83.7 |  |  |  | 83.7 | 77.6 | 77.8 | 84.7 | 73.9 | top, guide |  |
| 17 | Sentinel's Lizardhide Pants (22750) | 84.0 |  |  |  | 84.0 | 79.7 | 81.8 | 84.4 | 81.8 | top |  |
| 18 | Grovekeeper Kilt (273888) | 79.2 |  |  | 4.0 | 83.1 | 76.8 | 80.5 | 83.4 | 81.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 19 | Devilsaur Leggings (15062) | 61.0 |  |  | 18.5 | 79.6 | 79.6 | 79.3 | 82.9 | 77.9 | top |  |
| 20 | Dreadspun Legwraps (278934) | 75.2 |  |  |  | 75.2 | 69.1 | 54.2 | 79.9 | 74.2 | top |  |
| 21 | Premier Beasthide Leggings (272731) | 71.1 |  |  | 5.5 | 76.6 | 72.9 | 74.5 | 77.9 | 74.6 | top |  |
| 22 | Cadaverous Leggings (14638) | 66.8 |  |  | 8.3 | 75.1 | 72.5 | 71.8 | 76.6 | 72.2 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 23 | Leggings of Freedom and Sorrow (270115) | 75.9 |  |  |  | 75.9 | 69.1 | 72.4 | 75.1 | 66.9 | top |  |
| 24 | Warbear Woolies (15065) | 74.7 |  |  |  | 74.7 | 66.5 | 69.3 | 74.9 | 72.9 | guide |  |
| 25 | Grovekeeper Trousers (281001) | 62.7 |  |  | 9.9 | 72.5 | 72.6 | 74.2 | 73.2 | 70.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 26 | Shadowcraft Pants (16709) | 68.1 |  |  | 3.8 | 71.9 | 63.1 | 68.4 | 72.0 | 71.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Feralheart Trousers (226791) | 68.4 |  |  | 2.4 | 70.8 | 66.6 | 68.7 | 71.2 | 68.9 | set partner |  |
| 32 | Defias Enforcer's Legguards (276746) | 66.8 |  |  |  | 66.8 | 53.6 | 45.9 | 67.9 | 64.4 | unvalued: set not in the sim |  |
| 37 | Grovekeeper Trousers (273884) | 54.2 |  |  | 9.9 | 64.1 | 64.1 | 65.5 | 64.6 | 62.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 40 | Grovekeeper Legguards (280971) | 62.7 |  |  |  | 62.7 | 62.7 | 64.3 | 63.3 | 60.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Premier Dreamhide Leggings (273373) | 55.0 |  |  | 2.9 | 58.0 | 58.1 | 60.0 | 58.5 | 56.7 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 50 | Stormshroud Pants (15057) | 49.8 |  |  | 0.3 | 50.1 | 51.4 | 48.9 | 57.5 | 48.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 54 | Wildheart Kilt (16719) | 51.8 |  |  | 3.8 | 55.6 | 55.2 | 55.3 | 56.2 | 53.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Legguards (273892) | 54.2 |  |  |  | 54.2 | 54.2 | 55.6 | 54.8 | 52.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Pants (226787) | 47.7 |  |  | 2.4 | 50.1 | 50.6 | 51.1 | 50.7 | 48.1 | set partner |  |
| 78 | Feralheart Kilt (226779) | 45.9 |  |  | 2.4 | 48.3 | 48.9 | 49.1 | 48.9 | 46.2 | set partner |  |
| 84 | Magister's Leggings (16687) | 43.7 |  |  | 1.6 | 45.3 | 39.8 | 31.2 | 46.5 | 43.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Leggings (16699) | 29.7 |  |  | 1.6 | 31.3 | 31.5 | 32.7 | 31.6 | 30.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | The Postmaster's Trousers (13389) | 27.0 |  |  | 3.9 | 31.0 | 31.5 | 32.3 | 31.3 | 30.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 127 | Devout Skirt (16694) | 27.0 |  |  | 1.6 | 28.6 | 28.9 | 29.8 | 28.9 | 27.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 91.2 |  |  | 14.3 | 105.5 | 97.5 | 89.5 | 105.8 | 94.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 101.1 |  |  |  | 101.1 | 91.0 | 79.0 | 101.9 | 90.1 | top, current | yes |
| 3 | Grovekeeper Treads (273899) | 79.8 |  |  | 14.3 | 94.1 | 87.1 | 80.0 | 94.3 | 84.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Summitrider Footpads (278274) | 82.2 |  |  |  | 82.2 | 70.3 | 51.4 | 84.7 | 78.8 | top |  |
| 5 | Premier Knight-Champion's Beasthide Boots (272768) | 72.1 |  |  | 8.7 | 80.9 | 76.4 | 79.9 | 81.3 | 79.9 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Drudge Boots (21532) | 78.6 |  |  |  | 78.6 | 70.5 | 75.3 | 78.7 | 77.3 | top |  |
| 7 | Grovekeeper Sandals (280996) | 74.0 |  |  | 4.0 | 78.0 | 69.5 | 74.2 | 78.1 | 76.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Stillwater Striders (278930) | 74.8 |  |  |  | 74.8 | 67.1 | 73.0 | 77.6 | 75.2 | top |  |
| 9 | Grovekeeper Stompers (281002) | 65.1 |  |  | 9.9 | 75.0 | 68.5 | 59.1 | 76.5 | 72.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 10 | Foreststalker Treads (278480) | 72.9 |  |  |  | 72.9 | 66.8 | 72.1 | 75.7 | 73.1 | top |  |
| 11 | Grovewalker Treads (278211) | 72.3 |  |  |  | 72.3 | 58.4 | 50.4 | 73.4 | 69.7 | top |  |
| 12 | Feralheart Treads (226803) | 69.9 |  |  | 2.4 | 72.4 | 68.4 | 71.1 | 72.4 | 68.3 | top, guide |  |
| 13 | Boots of Hidden Tracks (278503) | 71.6 |  |  |  | 71.6 | 61.1 | 67.1 | 71.6 | 71.0 | top |  |
| 14 | Grovekeeper Stompers (273887) | 57.7 |  |  | 9.9 | 67.5 | 61.7 | 53.2 | 68.9 | 65.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Grovekeeper Sandals (273891) | 64.4 |  |  | 4.0 | 68.4 | 61.1 | 65.1 | 68.5 | 67.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Premier Knight-Champion's Lunarhide Boots (273396) | 56.3 |  |  | 8.7 | 65.0 | 65.2 | 67.4 | 65.5 | 64.0 | top |  |
| 17 | Premier Knight-Champion's Dreamhide Boots (273404) | 54.4 |  |  | 8.7 | 63.2 | 63.4 | 65.4 | 63.7 | 62.1 | top |  |
| 18 | Ash Covered Boots (18716) | 63.3 |  |  |  | 63.3 | 56.3 | 57.5 | 64.6 | 58.1 | top, guide |  |
| 19 | Boots of Ferocity (22472) | 63.9 |  |  |  | 63.9 | 59.1 | 60.4 | 63.4 | 56.4 | top, guide |  |
| 20 | Highlander's Leather Boots (20052) | 59.1 |  |  | 3.3 | 62.4 | 57.7 | 60.5 | 62.6 | 61.4 | top |  |
| 21 | Shadowcraft Boots (16711) | 57.9 |  |  | 3.8 | 61.7 | 52.5 | 53.5 | 62.1 | 60.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Cadaverous Walkers (14641) | 51.9 |  |  | 8.3 | 60.3 | 59.4 | 60.4 | 60.7 | 58.9 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 23 | Premier Beasthide Footwraps (272705) | 54.7 |  |  | 5.5 | 60.2 | 57.2 | 59.3 | 60.5 | 59.1 | top |  |
| 24 | Dawn Treaders (19052) | 59.0 |  |  |  | 59.0 | 53.4 | 57.0 | 59.2 | 58.4 | top |  |
| 25 | Feralheart Walkers (226794) | 56.3 |  |  | 2.4 | 58.7 | 54.4 | 56.6 | 59.0 | 57.3 | set partner |  |
| 27 | Highlander's Lizardhide Boots (20053) | 55.3 |  |  | 2.1 | 57.5 | 54.4 | 56.5 | 57.8 | 56.3 | set partner |  |
| 46 | Grovekeeper Boots (280967) | 46.6 |  |  |  | 46.6 | 46.9 | 47.9 | 47.1 | 45.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Premier Dreamhide Footwraps (273379) | 41.9 |  |  | 2.9 | 44.8 | 45.1 | 46.3 | 45.3 | 43.8 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 44.6 |  |  |  | 44.6 | 43.6 | 44.2 | 45.0 | 43.2 | unvalued: set not in the sim |  |
| 65 | Grovekeeper Boots (273895) | 41.0 |  |  |  | 41.0 | 41.3 | 42.1 | 41.4 | 39.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Feralheart Galoshes (226774) | 37.0 |  |  | 2.4 | 39.5 | 40.0 | 40.2 | 39.9 | 37.8 | set partner |  |
| 72 | Feralheart Sandals (226781) | 37.0 |  |  | 2.4 | 39.4 | 39.8 | 40.2 | 39.9 | 37.8 | set partner |  |
| 76 | Wildheart Boots (16715) | 33.6 |  |  | 3.8 | 37.4 | 37.7 | 37.9 | 37.8 | 35.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | The Postmaster's Treads (13391) | 25.4 |  |  | 3.9 | 29.4 | 29.7 | 30.8 | 29.6 | 29.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 95 | Dreadmist Sandals (16704) | 27.7 |  |  | 1.6 | 29.3 | 29.2 | 30.8 | 29.5 | 29.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Sandals (16691) | 20.5 |  |  | 1.6 | 22.1 | 22.3 | 22.9 | 22.3 | 21.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Magister's Boots (16682) | 18.7 |  |  | 1.6 | 20.3 | 20.6 | 21.0 | 20.5 | 19.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Stormcloth Boots (10039) | 18.6 |  |  |  | 18.6 | 18.5 | 19.3 | 18.8 | 18.3 | unvalued: set not in the sim |  |

## finger (35 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 53.0 |  |  |  | 53.0 | 36.6 | 38.3 | 59.1 | 39.1 | top, guide |  |
| 2 | Watcher's Signet of Vigilance (275980) | 50.3 |  |  |  | 50.3 | 33.9 | 35.3 | 56.4 | 36.3 | top |  |
| 3 | Ring of Root and Star (278506) | 48.1 |  |  |  | 48.1 | 30.3 | 31.7 | 55.4 | 37.3 | top |  |
| 4 | The Uncertain Circle (278945) | 48.2 |  |  |  | 48.2 | 27.4 | 33.0 | 54.3 | 43.8 | top |  |
| 5 | Band of Fallen Ambition (280212) | 52.3 |  |  |  | 52.3 | 35.9 | 21.4 | 53.7 | 50.9 | top |  |
| 6 | Band of the Better Half (284716) | 44.6 |  |  |  | 44.6 | 25.2 | 26.1 | 53.2 | 36.7 | top |  |
| 7 | Gloomrunner's Ring (278426) | 51.7 |  |  |  | 51.7 | 37.1 | 25.5 | 53.0 | 51.4 | top | yes |
| 8 | Tracker's Signet of Vigilance (275975) | 46.6 |  |  |  | 46.6 | 30.4 | 31.7 | 52.8 | 33.5 | top |  |
| 9 | Initiate's Signet of Vigilance (275971) | 41.1 |  |  |  | 41.1 | 25.1 | 26.0 | 47.5 | 28.9 | top |  |
| 10 | Warden's Signet of Ferocity (275981) | 41.7 |  |  |  | 41.7 | 33.7 | 24.6 | 42.8 | 41.0 | top |  |
| 11 | Don Julio's Band (19325) | 37.3 |  |  |  | 37.3 | 31.6 | 22.3 | 41.0 | 37.5 | top, guide |  |
| 12 | Ring of Last Light (278311) | 36.9 |  |  |  | 36.9 | 32.1 | 24.7 | 40.4 | 37.1 | top |  |
| 13 | Nordrassil's Ward (279518) | 40.4 |  |  |  | 40.4 | 38.4 | 39.4 | 39.3 | 32.6 | top, current |  |
| 14 | Cutthroat's Signet (272408) | 38.9 |  |  |  | 38.9 | 27.3 | 20.5 | 39.6 | 38.9 | top, current | yes |
| 15 | Watcher's Signet of Ferocity (275976) | 38.5 |  |  |  | 38.5 | 30.8 | 21.5 | 39.6 | 37.8 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 35.1 |  |  |  | 35.1 | 27.6 | 18.1 | 36.1 | 34.3 | top |  |
| 17 | Ring of Violet Diamonds (278921) | 27.3 |  |  |  | 27.3 | 11.9 | 11.7 | 34.4 | 20.4 | top |  |
| 18 | Initiate's Signet of Ferocity (275968) | 33.1 |  |  |  | 33.1 | 25.7 | 16.2 | 34.1 | 32.3 | top |  |
| 19 | Band of the Bound Wyrm (278395) | 31.3 |  |  |  | 31.3 | 22.7 | 10.1 | 32.6 | 30.4 | top |  |
| 20 | Signet of Darkhallow (278981) | 30.1 |  |  |  | 30.1 | 22.9 | 11.5 | 31.8 | 31.4 | top |  |
| 21 | Venomvessel Ring (280015) | 30.3 |  |  |  | 30.3 | 22.9 | 12.8 | 31.4 | 29.7 | top |  |
| 23 | Ring of Awareness (272409) | 30.9 |  |  |  | 30.9 | 28.8 | 28.9 | 29.7 | 21.8 | top, guide |  |
| 25 | Basaltus' Seal (278269) | 30.3 |  |  |  | 30.3 | 28.5 | 29.4 | 29.5 | 24.5 | top |  |
| 27 | Myrmidon's Signet (2246) | 28.4 |  |  |  | 28.4 | 24.8 | 27.8 | 28.4 | 29.2 | top |  |
| 28 | Band of the Steadfast Hero (22331) | 28.3 |  |  |  | 28.3 | 26.6 | 27.1 | 27.4 | 21.4 | top, guide |  |
| 29 | Ezra's Seal of Authenticity (276396) | 26.1 |  |  |  | 26.1 | 23.8 | 23.8 | 26.5 | 22.7 | top |  |
| 32 | Drakeclaw Band of the Monkey (10795, suffix 610) | 25.0 |  |  |  | 25.0 | 21.1 | 23.7 | 24.4 | 21.8 | top |  |
| 33 | Band of Flesh (13373) | 22.9 |  |  |  | 22.9 | 21.1 | 23.3 | 22.9 | 23.6 | top, guide |  |
| 34 | Naglering (11669) | 21.7 | 1.8 |  |  | 23.5 | 22.6 | 23.2 | 22.8 | 18.7 | top, guide |  |
| 37 | Purified Loop (278927) | 23.1 |  |  |  | 23.1 | 22.2 | 23.2 | 22.4 | 17.5 | top |  |
| 39 | Ring of Demonic Potency (18315) | 22.3 |  |  |  | 22.3 | 21.1 | 21.6 | 21.4 | 15.5 | guide |  |
| 40 | Ouroboros Ring (260216) | 21.2 |  |  |  | 21.2 | 20.5 | 21.6 | 21.1 | 21.4 | guide |  |
| 79 | Ring of Protection (15855) | 16.0 |  |  |  | 16.0 | 16.0 | 16.7 | 16.0 | 16.2 | guide |  |
| 116 | The Postmaster's Seal (13392) | 5.4 |  |  | 3.9 | 9.3 | 9.2 | 10.0 | 9.4 | 9.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thunderbrew's Boot Flask (744) | -0.0 | 54.1 |  |  | 54.1 | 54.1 | 54.1 | 54.1 | 54.1 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 44.8 |  |  | 44.8 | 44.8 | 44.8 | 44.8 | 44.8 | top, guide |  |
| 3 | Arena Grand Master (19024) | 8.5 | 27.3 |  |  | 35.7 | 33.8 | 32.1 | 37.3 | 34.4 | top, current | yes |
| 4 | Cannonball Runner (13382) | 9.3 | 26.8 |  |  | 36.1 | 32.9 | 27.6 | 36.6 | 35.6 | top, guide |  |
| 5 | Adaptive Combat Assistant (272437) | 22.8 | 6.0 |  |  | 28.8 | 12.3 | 12.6 | 36.6 | 21.6 | top, guide |  |
| 6 | Vigilance Charm (18370) | 5.9 | 30.5 |  |  | 36.5 | 35.8 | 35.5 | 36.5 | 36.2 | top, guide |  |
| 7 | Right Tusk of Umbrinoth (280573) | 22.8 |  |  |  | 22.8 | 6.4 | 6.6 | 30.6 | 15.6 | top |  |
| 8 | Darkmoon Card: Heroism (19287) | 0.0 | 30.0 |  |  | 30.0 | 30.0 | 30.0 | 30.0 | 30.0 | top |  |
| 9 | Seed of Eternity (278208) | 28.0 |  |  |  | 28.0 | 26.4 | 26.6 | 26.7 | 18.1 | top |  |
| 10 | Talisman of Arathor (20071) | 10.8 | 14.7 |  |  | 25.5 | 25.2 | 26.7 | 25.5 | 26.1 | top |  |
| 11 | The Lion Horn of Stormwind (14557) | 15.2 | 11.2 |  |  | 26.4 | 25.3 | 24.5 | 25.4 | 18.1 | top, guide |  |
| 12 | Defender's Grip Stabilizer (272440) | 24.7 |  |  |  | 24.7 | 22.9 | 21.7 | 23.0 | 11.3 | top, guide |  |
| 13 | Blackhand's Breadth (13965) | 5.9 | 15.5 |  |  | 21.5 | 22.9 | 23.0 | 24.1 | 22.3 | top |  |
| 14 | Prism of Duality (278304) | 22.3 |  |  |  | 22.3 | 14.5 | 1.9 | 23.5 | 21.1 | top |  |
| 15 | The Hanging Thread (278939) | 22.0 |  |  |  | 22.0 | 23.4 | 23.0 | 22.3 | 22.4 | top |  |
| 16 | Talisman of Arathor (21117) | 9.0 | 12.4 |  |  | 21.4 | 21.2 | 22.4 | 21.4 | 21.9 | top |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 22.3 |  |  | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | top |  |
| 18 | Everlook Pathcarver (274759) | 3.6 | 18.1 |  |  | 21.7 | 20.6 | 21.4 | 21.5 | 21.7 | top |  |
| 19 | Left Tusk of Umbrinoth (278990) | 20.4 |  |  |  | 20.4 | 13.3 | 1.8 | 21.5 | 19.3 | top |  |
| 20 | Infernal Lasso (219345) | 0.0 | 21.0 |  |  | 21.0 | 21.0 | 21.0 | 21.0 | 21.0 | top |  |
| 21 | Behemoth Bones (280065) | 9.4 | 11.2 |  |  | 20.5 | 19.4 | 18.9 | 20.6 | 20.1 | top |  |
| 22 | Smolderweb's Eye (13213) | 19.4 |  |  |  | 19.4 | 12.7 | 2.4 | 20.4 | 18.5 | top |  |
| 23 | Stormpike Insignia Rank 6 (17904) | 16.9 |  |  |  | 16.9 | 13.0 | 9.7 | 20.0 | 14.4 | unvalued: unmodelled use |  |
| 24 | Ankh of Life (1713) | -0.0 | 20.0 |  |  | 20.0 | 19.9 | 20.0 | 20.0 | 20.0 | top |  |
| 25 | Major Recombobulator (18637) | 0.0 | 18.7 |  |  | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | top |  |
| 26 | Smokey's Lighter (13171) | 0.0 | 18.3 |  |  | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | top |  |
| 27 | Cleansed Vilebranch Medallion (270275) | 16.8 |  |  |  | 16.8 | 11.9 | 4.3 | 17.6 | 16.0 | guide |  |
| 30 | Highborne Research Tablet (260205) | 0.0 | 15.7 |  |  | 15.7 | 15.7 | 15.7 | 15.7 | 15.7 | guide |  |
| 34 | Heart of Wyrmthalak (22321) | 0.0 | 13.7 |  |  | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | guide |  |
| 35 | Mark of Tyranny (13966) | 8.5 | 3.1 |  |  | 11.5 | 9.6 | 7.9 | 13.1 | 10.3 | guide |  |
| 37 | Smoking Heart of the Mountain (11811) | 3.4 | 7.6 |  |  | 11.1 | 11.9 | 11.7 | 11.1 | 11.3 | guide |  |
| 40 | Darkmoon Card: Maelstrom (19289) | 0.0 | 10.7 |  |  | 10.7 | 10.7 | 10.7 | 10.7 | 10.7 | guide |  |
| 43 | Stormpike Insignia Rank 3 (17901) | 8.5 |  |  |  | 8.5 | 6.5 | 4.9 | 10.0 | 7.2 | unvalued: unmodelled use |  |
| 44 | Stormpike Insignia Rank 4 (17902) | 8.5 |  |  |  | 8.5 | 6.5 | 4.9 | 10.0 | 7.2 | unvalued: unmodelled use |  |
| 45 | Stormpike Insignia Rank 5 (17903) | 8.5 |  |  |  | 8.5 | 6.5 | 4.9 | 10.0 | 7.2 | unvalued: unmodelled use |  |
| 49 | Ultra-Flash Shadow Reflector (18639) | 6.3 |  |  |  | 6.3 | 9.7 | 8.3 | 6.6 | 6.8 | unvalued: unmodelled use |  |
| 53 | Force of Will (11810) | 7.6 | 1.4 |  |  | 9.0 | 8.4 | 8.0 | 8.4 | 4.8 | guide |  |
| 60 | Bolt's Charged Eyeball (280032) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | guide |  |
| 71 | Hand of Justice (11815) | 3.3 | -0.3 |  |  | 3.0 | 2.6 | 2.5 | 3.0 | 2.9 | guide |  |
| 78 | Mark of the Chosen (17774) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | guide |  |
| 79 | Heart of Noxxion (17744) | 2.1 |  |  |  | 2.1 | 1.5 | 2.0 | 2.0 | 2.1 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | guide |  |
| 83 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 89 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (59 of 925 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 14.2 | 125.0 |  |  | 139.2 | 136.3 | 136.7 | 139.1 | 139.0 | top, top two-hand, guide |  |
| 2 | Tuskblade Halberd (280059) | 70.8 |  |  |  | 70.8 | 35.5 | 41.0 | 84.8 | 59.2 | top, top two-hand, guide |  |
| 3 | Halberd of Regret (278228) | 72.4 |  |  |  | 72.4 | 67.7 | 70.8 | 71.1 | 62.8 | top, top two-hand, current | yes |
| 4 | Drazhuul, Harvester of Empires (278678) | 58.9 |  |  |  | 58.9 | 46.5 | 30.9 | 60.6 | 57.5 | top, top two-hand |  |
| 5 | Beastslayer's Trident (279910) | 54.0 |  |  |  | 54.0 | 34.5 | 22.8 | 55.2 | 53.7 | top, top two-hand |  |
| 6 | Ancient Verdict (278991) | 54.9 |  |  |  | 54.9 | 51.0 | 53.9 | 54.0 | 48.5 | top, top two-hand |  |
| 7 | Premier Grand Marshal's Battle Hammer (272848) | 49.6 |  |  |  | 49.6 | 49.0 | 52.8 | 52.4 | 51.7 | top, top two-hand |  |
| 8 | Premier Grand Marshal's Glaive (272849) | 49.6 |  |  |  | 49.6 | 49.0 | 52.8 | 52.4 | 51.7 | top, top two-hand |  |
| 9 | Sorlandris, Branch of a Thousand Shapes (278477) | 50.7 |  |  |  | 50.7 | 40.7 | 47.3 | 50.3 | 52.2 | top, top two-hand |  |
| 10 | Worldspine Maul (278427) | 47.8 |  |  |  | 47.8 | 47.0 | 50.3 | 50.6 | 49.6 | top, top two-hand |  |
| 11 | Stormwraith's Talon (278220) | 41.3 |  |  |  | 41.3 | 23.2 | 26.0 | 50.4 | 35.3 | top, top one-hand |  |
| 12 | Impervious Giant (11921) | 45.2 |  |  |  | 45.2 | 40.5 | 32.4 | 50.2 | 46.3 | top, top two-hand, guide |  |
| 13 | Legionite Glaive (250619) | 48.4 |  |  |  | 48.4 | 34.5 | 26.4 | 49.3 | 47.5 | top, top two-hand |  |
| 14 | Unyielding Maul (18531) | 47.1 |  |  |  | 47.1 | 45.4 | 45.7 | 45.5 | 36.1 | top, top two-hand, guide |  |
| 15 | Ice Barbed Spear (19106) | 45.4 |  |  |  | 45.4 | 36.7 | 42.7 | 45.1 | 47.0 | top, top two-hand |  |
| 16 | Strataspike (278614) | 42.0 |  |  |  | 42.0 | 35.0 | 41.6 | 44.2 | 44.6 | top |  |
| 17 | Soulrip Staff (278229) | 37.1 |  |  |  | 37.1 | 39.9 | 43.5 | 42.5 | 40.1 | top, top two-hand |  |
| 18 | The Unstoppable Force (19323) | 37.9 |  |  |  | 37.9 | 39.1 | 40.8 | 43.2 | 39.8 | top, guide: unmodelled chance on hit |  |
| 19 | Thorium Poleaxe (250615) | 40.2 |  |  |  | 40.2 | 30.2 | 35.9 | 39.8 | 41.4 | top |  |
| 20 | Abysswalker Greathammer (280206) | 38.6 | 2.0 |  |  | 40.5 | 38.1 | 40.2 | 40.7 | 41.0 | top |  |
| 21 | Premier Grand Marshal's Stave (272850) | 32.6 |  |  |  | 32.6 | 34.0 | 38.7 | 34.2 | 40.9 | top |  |
| 22 | Ironbark Staff (20069) | 34.4 |  |  |  | 34.4 | 37.4 | 39.5 | 39.7 | 36.8 | top |  |
| 24 | Bear Poking Stick (274419) | 38.0 |  |  |  | 38.0 | 28.5 | 33.8 | 37.7 | 39.2 | top |  |
| 25 | Parallax (278671) | 38.1 |  |  |  | 38.1 | 36.4 | 26.9 | 38.8 | 34.4 | top |  |
| 27 | Headspike (10799) | 38.4 |  |  |  | 38.4 | 36.0 | 37.0 | 37.6 | 31.6 | top |  |
| 28 | Hammer of Thundering Hooves (280018) | 35.5 |  |  |  | 35.5 | 34.9 | 36.3 | 38.2 | 36.5 | top |  |
| 29 | Greenhammer (279261) | 36.9 |  |  |  | 36.9 | 27.3 | 19.8 | 37.7 | 36.8 | top one-hand, guide |  |
| 30 | Secare'alas, Edge of Shattering Skies (278461) | 31.3 | 3.8 |  |  | 35.1 | 26.5 | 13.9 | 36.4 | 34.2 | top one-hand |  |
| 31 | Gallowsbough (278664) | 30.5 |  |  |  | 30.5 | 33.1 | 36.1 | 34.6 | 32.9 | top |  |
| 48 | Dream's Divide (279513) | 28.5 |  |  |  | 28.5 | 21.9 | 12.8 | 29.5 | 28.0 | top one-hand |  |
| 53 | Mastersmith's Hammer (18048) | 27.6 |  |  |  | 27.6 | 20.8 | 11.6 | 28.6 | 27.0 | top one-hand |  |
| 60 | Bandalar's Grasp (278209) | 25.8 |  |  |  | 25.8 | 18.5 | 7.8 | 26.9 | 25.0 | top one-hand |  |
| 63 | Flame Wrath (11809) | 21.3 | 2.9 |  |  | 24.1 | 23.0 | 24.8 | 24.2 | 24.6 | guide |  |
| 66 | Premier Grand Marshal's Dirk (272843) | 21.4 |  |  |  | 21.4 | 21.1 | 22.5 | 22.8 | 22.2 | top one-hand |  |
| 67 | Premier Grand Marshal's Right Hand Blade (272844) | 21.4 |  |  |  | 21.4 | 21.1 | 22.5 | 22.8 | 22.2 | top one-hand |  |
| 68 | Premier Grand Marshal's Punisher (272847) | 21.4 |  |  |  | 21.4 | 21.1 | 22.5 | 22.8 | 22.2 | top one-hand |  |
| 70 | Shadowblade (2163) | 23.2 | -2.0 |  |  | 21.2 | 13.0 | 3.5 | 22.2 | 20.5 | top one-hand |  |
| 77 | Spire of the Stoneshaper (12532) | 18.0 |  |  |  | 18.0 | 18.1 | 20.5 | 18.1 | 19.0 | unvalued: unmodelled use |  |
| 84 | Edge of Obsession (278670) | 18.5 |  |  |  | 18.5 | 13.4 | 16.9 | 18.3 | 19.4 | top one-hand |  |
| 85 | Scarlet Kris (5267) | 18.4 |  |  |  | 18.4 | 14.6 | 17.8 | 18.2 | 19.3 | top one-hand |  |
| 89 | Premier Grand Marshal's Mageblade (272856) | 15.6 |  |  |  | 15.6 | 16.3 | 18.0 | 16.9 | 16.7 | top one-hand |  |
| 93 | Sageclaw (20070) | 14.7 |  |  |  | 14.7 | 16.0 | 17.0 | 17.4 | 15.9 | top one-hand |  |
| 96 | Timeworn Mace (18376) | 16.7 |  |  |  | 16.7 | 16.0 | 17.0 | 16.7 | 17.0 | top one-hand |  |
| 142 | Enchanted Azsharite Felbane Staff (10698) | 11.0 |  |  |  | 11.0 | 9.7 | 9.1 | 11.1 | 10.5 | unvalued: unmodelled use |  |
| 146 | Fist of Stone (17733) | 9.9 |  |  |  | 9.9 | 9.6 | 11.0 | 9.9 | 10.4 | unvalued: unmodelled chance on hit |  |
| 161 | Hammer of the Titans (12796) | 8.9 |  |  |  | 8.9 | 7.9 | 7.4 | 8.9 | 8.5 | unvalued: unmodelled chance on hit |  |
| 191 | Enchanted Azsharite Felbane Dagger (10697) | 5.0 |  |  |  | 5.0 | 4.4 | 4.1 | 5.0 | 4.7 | unvalued: unmodelled use |  |
| 199 | Fist of the Damned (10804) | 3.8 |  |  |  | 3.8 | 3.5 | 3.3 | 3.5 | 1.7 | unvalued: unmodelled chance on hit |  |
| 211 | Fist of Stone (17943) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | unvalued: unmodelled chance on hit |  |
| 212 | Eskhandar's Right Claw (18203) | 0.0 | -0.1 |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | set partner |  |
| 239 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 240 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 247 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 251 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 728 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 21.7 |  |  |  | 21.7 | 16.9 | 5.7 | 22.8 | 21.0 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 20.2 |  |  |  | 20.2 | 16.1 | 19.5 | 20.1 | 21.2 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 20.2 |  |  |  | 20.2 | 16.1 | 19.5 | 20.1 | 21.2 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 20.2 |  |  |  | 20.2 | 16.1 | 19.5 | 20.1 | 21.2 | top |  |
| 5 | Tome of Knowledge (13385) | 19.5 |  |  |  | 19.5 | 16.2 | 18.4 | 19.4 | 20.0 | top |  |
| 6 | Premier Grand Marshal's Tome of Power (278158) | 17.1 |  |  |  | 17.1 | 17.1 | 19.3 | 17.2 | 18.0 | top |  |
| 7 | Elegant Scepter of the Monkey (15940, suffix 611) | 18.4 |  |  |  | 18.4 | 14.6 | 17.8 | 18.2 | 19.3 | top |  |
| 8 | Bonecaster's Star of the Monkey (15986, suffix 611) | 18.4 |  |  |  | 18.4 | 14.6 | 17.8 | 18.2 | 19.3 | top |  |
| 9 | Astral Orb of the Monkey (15987, suffix 611) | 18.4 |  |  |  | 18.4 | 14.6 | 17.8 | 18.2 | 19.3 | top |  |
| 10 | Resplendent Orb of the Monkey (15988, suffix 611) | 18.4 |  |  |  | 18.4 | 14.6 | 17.8 | 18.2 | 19.3 | top |  |
| 11 | Scepter of Interminable Focus (22329) | 15.2 |  |  |  | 15.2 | 13.6 | 8.5 | 18.3 | 15.5 | top |  |
| 12 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 16.5 |  |  |  | 16.5 | 13.1 | 16.0 | 16.4 | 17.4 | top |  |
| 13 | Duskwoven Branch of the Monkey (15936, suffix 608) | 16.5 |  |  |  | 16.5 | 13.1 | 16.0 | 16.4 | 17.4 | top |  |
| 14 | Mystical Orb of the Monkey (15938, suffix 608) | 16.5 |  |  |  | 16.5 | 13.1 | 16.0 | 16.4 | 17.4 | top |  |
| 15 | Councillor's Scepter of the Monkey (15939, suffix 608) | 16.5 |  |  |  | 16.5 | 13.1 | 16.0 | 16.4 | 17.4 | top |  |
| 16 | Opulent Scepter of the Monkey (15984, suffix 608) | 16.5 |  |  |  | 16.5 | 13.1 | 16.0 | 16.4 | 17.4 | top |  |
| 17 | Arachnidian Branch of the Monkey (15985, suffix 608) | 16.5 |  |  |  | 16.5 | 13.1 | 16.0 | 16.4 | 17.4 | top |  |
| 18 | Insurgent's Manifesto (271932) | 15.3 |  |  |  | 15.3 | 15.1 | 17.2 | 15.4 | 16.1 | top |  |
| 19 | Cloud Stone (17737) | 15.6 |  |  |  | 15.6 | 11.3 | 3.1 | 16.2 | 13.6 | top |  |
| 20 | Gossamer Rod of the Monkey (7557, suffix 605) | 14.7 |  |  |  | 14.7 | 11.7 | 14.2 | 14.6 | 15.4 | top |  |
| 21 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 14.7 |  |  |  | 14.7 | 11.7 | 14.2 | 14.6 | 15.4 | top |  |
| 22 | Gaea's Scepter of the Monkey (15983, suffix 605) | 14.7 |  |  |  | 14.7 | 11.7 | 14.2 | 14.6 | 15.4 | top |  |
| 23 | Despair's End (278405) | 13.5 |  |  |  | 13.5 | 13.6 | 15.3 | 13.6 | 14.2 | top |  |
| 24 | Insurgent's Manifesto (271933) | 12.6 |  |  |  | 12.6 | 12.5 | 14.1 | 12.6 | 13.3 | top |  |
| 31 | Furbolg Medicine Pouch (16768) | 9.0 |  |  |  | 9.0 | 8.8 | 10.0 | 9.0 | 9.5 | unvalued: unmodelled use |  |
| 67 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 75 | Lapidis Tankard of Tidesippe (4696) | -14.1 |  |  |  | -14.1 | -8.7 | -11.5 | -13.8 | -14.8 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

