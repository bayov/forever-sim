# Shortlist: druid_bear_max_survival

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ca3586887ed68fd23ac7`, in 8m36s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 5.8% (below 8% hit), Defense 422.0 (below 440 Defense).

Final set: hit 5.8% (below 8% hit), Defense 422.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 10.8714, Crit 9.6486, MeleeHaste 3.5329, Expertise 2.0716, Dodge 1.8534, Defense 1.2984
- below 8% hit: Hit 11.9310, Crit 8.3281, Expertise 5.5344, MeleeHaste 4.1470, Dodge 3.0155, Defense 1.2692
- above 8% hit: Expertise 8.0339, Crit 7.6076, Dodge 6.7628, Defense 1.6681, Agility 0.9604, Stamina 0.8990
- below 440 Defense: Hit 11.7559, Crit 9.6173, Dodge 5.0866, MeleeHaste 4.1752, Expertise 2.6679, Defense 1.8402
- above 440 Defense: Hit 13.7775, Crit 10.1420, Dodge 9.9080, MeleeHaste 7.2614, Expertise 4.5452, Defense 1.8326

## head (37 of 1257 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 85.0 |  |  | 11.1 | 96.1 | 96.7 | 107.6 | 109.1 | 117.2 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Hood of Fractured Halls (278972) | 93.2 |  |  |  | 93.2 | 90.9 | 84.8 | 104.2 | 112.4 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 93.4 |  |  |  | 93.4 | 91.4 | 105.3 | 103.4 | 110.9 | top |  |
| 4 | Mask of the Dreadmother (278936) | 89.6 |  |  |  | 89.6 | 86.4 | 100.8 | 102.7 | 109.4 | top |  |
| 5 | Roostkeeper's Visage (278273) | 92.4 |  |  |  | 92.4 | 94.6 | 104.3 | 102.6 | 108.7 | top |  |
| 6 | Premier Field Marshal's Beasthide Helmet (272760) | 84.0 |  |  | 8.2 | 92.1 | 90.1 | 98.6 | 98.8 | 107.0 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 7 | Mask of Festering Madness (278237) | 82.7 |  |  |  | 82.7 | 78.7 | 82.7 | 95.4 | 105.8 | top |  |
| 8 | Outlaw's Collar (279253) | 85.7 |  |  |  | 85.7 | 79.2 | 93.2 | 95.3 | 105.0 | top, guide |  |
| 9 | Feralheart Faceguard (226801) | 81.0 |  |  | 1.2 | 82.3 | 80.0 | 90.4 | 91.3 | 98.4 | top, guide |  |
| 10 | Warbear Helm (252485) | 77.1 |  |  |  | 77.1 | 74.1 | 84.9 | 84.8 | 92.8 | top, guide |  |
| 11 | Grovekeeper Antlers (280992) | 76.7 |  |  | 3.6 | 80.3 | 76.3 | 86.9 | 88.6 | 92.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Mask of the Unforgiven (13404) | 77.3 |  |  |  | 77.3 | 78.0 | 58.9 | 84.6 | 90.2 | top, guide |  |
| 13 | Feralheart Cap (226792) | 74.2 |  |  | 1.2 | 75.5 | 70.6 | 80.3 | 83.4 | 88.0 | top |  |
| 14 | Starsong Circlet (278457) | 74.2 |  |  |  | 74.2 | 73.8 | 56.7 | 78.5 | 86.4 | top |  |
| 15 | Grovekeeper Cowl (280998) | 69.2 |  |  | 7.2 | 76.4 | 76.0 | 67.7 | 80.8 | 84.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Premier Field Marshal's Lunarhide Helmet (273394) | 67.1 |  |  | 8.2 | 75.3 | 73.9 | 77.6 | 79.2 | 84.3 | top |  |
| 17 | Premier Field Marshal's Dreamhide Helmet (273402) | 64.4 |  |  | 8.2 | 72.6 | 71.4 | 74.9 | 76.3 | 81.0 | top |  |
| 18 | Shadowcraft Cap (16707) | 60.8 |  |  | 3.3 | 64.1 | 60.1 | 73.5 | 72.9 | 79.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Premier Beasthide Shroud (272733) | 63.3 |  |  | 5.0 | 68.3 | 66.8 | 73.1 | 73.4 | 78.9 | top |  |
| 20 | Tattered Leather Hood (18698) | 64.4 |  |  |  | 64.4 | 63.3 | 60.4 | 71.0 | 78.8 | top, guide |  |
| 21 | Eye of Rend (12587) | 71.9 |  |  |  | 71.9 | 70.6 | 65.4 | 75.1 | 78.7 | top |  |
| 22 | Bone Ring Helm (14539) | 65.9 |  |  |  | 65.9 | 64.2 | 71.5 | 72.7 | 78.1 | top, guide |  |
| 23 | Ghostshroud (11925) | 60.2 |  |  |  | 60.2 | 56.3 | 69.1 | 69.0 | 76.0 | top |  |
| 24 | Shapeshifter's Helm (270117) | 56.2 |  |  |  | 56.2 | 52.1 | 66.4 | 67.8 | 71.7 | top |  |
| 33 | Stormrage Cover (16900) | 58.6 |  |  |  | 58.6 | 56.6 | 59.3 | 63.0 | 65.2 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Grovekeeper Cover (280977) | 55.7 |  |  |  | 55.7 | 54.4 | 56.9 | 59.1 | 60.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Feralheart Headdress (226786) | 54.8 |  |  | 1.2 | 56.0 | 53.9 | 54.9 | 58.9 | 60.0 | set partner |  |
| 43 | Defias Enforcer's Mask (287019) | 51.8 |  |  |  | 51.8 | 55.2 | 59.4 | 55.0 | 59.6 | guide: set not in the sim |  |
| 45 | Premier Dreamhide Headguard (273374) | 50.5 |  |  | 2.7 | 53.2 | 52.4 | 55.0 | 56.1 | 59.5 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 51 | Feralheart Cowl (226773) | 54.0 |  |  | 1.2 | 55.2 | 53.1 | 54.0 | 58.1 | 58.9 | set partner |  |
| 65 | Wildheart Cowl (16720) | 41.7 |  |  | 3.3 | 45.0 | 44.3 | 45.3 | 47.7 | 46.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mask (16698) | 28.3 |  |  | 1.2 | 29.5 | 28.3 | 29.7 | 31.3 | 32.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Crown (16693) | 26.7 |  |  | 1.2 | 27.9 | 26.6 | 27.9 | 29.7 | 30.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Band (13390) | 24.0 |  |  | 2.9 | 26.9 | 25.7 | 26.6 | 28.6 | 28.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 113 | Magister's Crown (16686) | 24.5 |  |  | 1.2 | 25.7 | 24.3 | 25.2 | 27.4 | 27.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Twilight Cultist Cowl (20408) | 13.0 |  |  |  | 13.0 | 13.2 | 13.3 | 13.9 | 13.1 | unvalued: set not in the sim |  |
| 139 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (27 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 33.6 |  |  |  | 33.6 | 32.7 | 22.8 | 39.0 | 47.1 | top, current |  |
| 2 | Oath of Elune (278538) | 27.9 |  |  |  | 27.9 | 28.4 | 35.6 | 34.5 | 43.2 | top |  |
| 3 | Locket of Forbidden Love (279498) | 30.8 |  |  |  | 30.8 | 30.0 | 38.0 | 34.7 | 41.5 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 31.3 |  |  |  | 31.3 | 29.5 | 22.4 | 34.6 | 40.2 | top |  |
| 5 | Skywarden Pendant (278298) | 28.3 |  |  |  | 28.3 | 26.0 | 22.5 | 33.3 | 39.5 | top |  |
| 6 | Horn of Ve'han (275736) | 29.0 |  |  |  | 29.0 | 29.9 | 18.5 | 33.2 | 38.0 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 28.7 |  |  |  | 28.7 | 31.5 | 37.2 | 32.6 | 37.9 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 25.0 |  |  |  | 25.0 | 21.1 | 32.6 | 31.2 | 37.2 | top, guide |  |
| 9 | Gorget of Remorse (278475) | 28.9 |  |  |  | 28.9 | 32.9 | 31.1 | 30.6 | 36.7 | top |  |
| 10 | Eskhandar's Collar (18205) | 25.2 |  |  | 4.0 | 29.1 | 27.5 | 27.7 | 29.6 | 32.7 | top |  |
| 11 | Riptide Pendant (278933) | 27.5 |  |  |  | 27.5 | 25.9 | 25.8 | 28.0 | 30.6 | top |  |
| 12 | Whisperchain Amulet (278453) | 23.2 |  |  |  | 23.2 | 20.9 | 22.0 | 24.3 | 29.7 | top |  |
| 13 | Talisman of Evasion (13177) | 14.3 |  |  |  | 14.3 | 13.8 | 24.5 | 23.2 | 29.6 | top, guide |  |
| 14 | Evil Eye Pendant (18381) | 17.8 |  |  |  | 17.8 | 14.7 | 26.1 | 26.2 | 29.1 | top, guide |  |
| 15 | Artifact Seeker's Pendant (277202) | 21.4 |  |  |  | 21.4 | 19.5 | 25.1 | 24.4 | 29.0 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 21.8 |  |  |  | 21.8 | 22.4 | 12.5 | 23.1 | 27.9 | top |  |
| 17 | Beads of Ogre Might (22150) | 22.7 |  |  |  | 22.7 | 23.6 | 12.9 | 23.9 | 27.4 | top, guide |  |
| 18 | Sentinel's Medallion (19538) | 17.1 |  |  |  | 17.1 | 13.9 | 23.4 | 22.0 | 27.2 | top |  |
| 19 | Verek's Collar (11755) | 15.0 |  |  |  | 15.0 | 15.8 | 21.3 | 20.1 | 26.4 | top |  |
| 20 | Shockseed Amulet (278546) | 21.3 |  |  |  | 21.3 | 18.5 | 19.4 | 21.3 | 26.2 | top |  |
| 21 | Medallion of Grand Marshal Morris (13091) | 18.9 |  |  |  | 18.9 | 18.3 | 23.0 | 24.5 | 25.9 | top, guide |  |
| 22 | Star of Mystaria (12103) | 20.3 |  |  |  | 20.3 | 21.2 | 7.4 | 21.8 | 25.6 | top |  |
| 23 | Mark of Captivity (287024) | 19.4 |  |  |  | 19.4 | 19.0 | 21.8 | 22.6 | 24.9 | top |  |
| 25 | Prismatic Pendant of the Beast (12048, suffix 990309) | 16.9 |  |  |  | 16.9 | 15.2 | 20.2 | 19.5 | 23.5 | top |  |
| 26 | Sentimental Locket (276740) | 17.1 |  |  |  | 17.1 | 17.8 | 7.1 | 18.8 | 22.6 | top |  |
| 40 | Seed of Unreason (278271) | 19.0 |  |  |  | 19.0 | 17.4 | 16.3 | 19.3 | 19.2 | top |  |
| 73 | Lei of Lilies (1315) | 8.4 |  |  |  | 8.4 | 8.0 | 9.0 | 8.7 | 10.9 | unvalued: unmodelled use |  |

## shoulder (37 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 80.0 |  |  | 11.1 | 91.1 | 88.4 | 100.4 | 102.1 | 107.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mantle of the Greatstag (278212) | 77.4 |  |  |  | 77.4 | 74.8 | 87.7 | 89.7 | 95.2 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 69.2 |  |  | 11.1 | 80.3 | 78.3 | 87.8 | 89.4 | 93.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 76.9 |  |  |  | 76.9 | 80.7 | 89.4 | 85.7 | 91.0 | top |  |
| 5 | Premier Marshal's Beasthide Spaulders (272758) | 69.6 |  |  | 8.2 | 77.8 | 75.9 | 83.0 | 83.7 | 89.5 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Highlander's Leather Shoulders (20059) | 68.0 |  |  | 5.2 | 73.2 | 70.2 | 81.9 | 81.8 | 87.8 | top |  |
| 7 | Theramore Pauldrons (271955) | 65.9 |  |  |  | 65.9 | 59.6 | 75.6 | 76.6 | 83.3 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 66.8 |  |  |  | 66.8 | 64.2 | 65.4 | 75.9 | 82.9 | top |  |
| 9 | Twin Fang Mantle (278660) | 69.8 |  |  |  | 69.8 | 67.3 | 71.0 | 77.6 | 82.2 | top |  |
| 10 | Grovekeeper Mantle (280993) | 67.5 |  |  | 3.6 | 71.0 | 68.3 | 76.0 | 77.4 | 80.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Highlander's Lizardhide Shoulders (20060) | 65.1 |  |  | 2.5 | 67.6 | 65.1 | 73.4 | 74.5 | 78.6 | top |  |
| 12 | Feralheart Pauldrons (226798) | 63.3 |  |  | 1.2 | 64.6 | 63.0 | 71.2 | 72.5 | 76.5 | top, guide |  |
| 13 | Premier Marshal's Lunarhide Spaulders (273392) | 60.1 |  |  | 8.2 | 68.2 | 67.6 | 70.5 | 71.7 | 75.9 | top |  |
| 14 | Premier Marshal's Dreamhide Spaulders (273400) | 56.5 |  |  | 8.2 | 64.7 | 63.9 | 66.8 | 68.0 | 71.7 | top |  |
| 15 | Grovekeeper Mantle (273890) | 58.5 |  |  | 3.6 | 62.0 | 59.8 | 66.1 | 67.4 | 70.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Golden Mantle of the Dawn (19058) | 57.0 |  |  |  | 57.0 | 54.8 | 62.8 | 63.0 | 67.8 | top |  |
| 17 | Shadowcraft Spaulders (16708) | 48.7 |  |  | 3.3 | 52.0 | 48.1 | 59.5 | 61.0 | 66.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Truestrike Shoulders (12927) | 57.2 |  |  |  | 57.2 | 59.0 | 43.3 | 60.8 | 64.4 | top, guide |  |
| 19 | Premier Beasthide Epaulets (272732) | 51.6 |  |  | 5.0 | 56.5 | 55.3 | 60.0 | 60.7 | 64.2 | top |  |
| 20 | Wyrmtongue Shoulders (13358) | 49.0 |  |  |  | 49.0 | 44.7 | 58.9 | 58.2 | 63.3 | top |  |
| 21 | Feralheart Epaulets (226790) | 54.0 |  |  | 1.2 | 55.2 | 52.3 | 58.6 | 60.8 | 63.0 | top |  |
| 23 | Grovekeeper Shoulderpads (280999) | 49.4 |  |  | 7.2 | 56.5 | 53.9 | 56.5 | 59.0 | 61.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Stormshroud Shoulders (15058) | 47.5 |  |  | 0.7 | 48.2 | 48.1 | 52.4 | 53.6 | 59.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 26 | Auroral Epaulets (278607) | 53.8 |  |  |  | 53.8 | 56.1 | 33.1 | 57.9 | 59.7 | top |  |
| 32 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 45.6 |  |  |  | 45.6 | 43.4 | 52.2 | 51.8 | 56.3 | guide |  |
| 33 | Grovekeeper Shoulderpads (273886) | 43.5 |  |  | 7.2 | 50.7 | 48.1 | 50.5 | 52.7 | 55.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Feralheart Spaulders (226778) | 48.7 |  |  | 1.2 | 49.9 | 50.6 | 40.7 | 53.3 | 55.3 | set partner |  |
| 43 | Grovekeeper Pauldrons (280976) | 48.0 |  |  |  | 48.0 | 47.1 | 49.1 | 51.0 | 51.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Premier Dreamhide Shoulders (273375) | 43.3 |  |  | 2.7 | 46.0 | 45.5 | 47.5 | 48.6 | 50.9 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 47 | Defias Enforcer's Shoulderpads (276741) | 46.3 |  |  |  | 46.3 | 45.8 | 46.5 | 48.5 | 50.1 | unvalued: set not in the sim |  |
| 57 | Grovekeeper Pauldrons (273894) | 42.1 |  |  |  | 42.1 | 41.4 | 43.1 | 44.7 | 45.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Feralheart Mantle (226785) | 38.7 |  |  | 1.2 | 39.9 | 39.4 | 40.7 | 42.4 | 42.6 | set partner |  |
| 68 | Wildheart Spaulders (16718) | 34.6 |  |  | 3.3 | 37.9 | 37.2 | 38.2 | 40.2 | 39.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mantle (16701) | 25.7 |  |  | 1.2 | 26.9 | 26.0 | 27.3 | 28.4 | 29.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Mantle (16689) | 19.3 |  |  | 1.2 | 20.5 | 19.6 | 20.1 | 21.9 | 21.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Mantle (16695) | 17.5 |  |  | 1.2 | 18.8 | 17.9 | 18.3 | 20.1 | 18.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Twilight Cultist Mantle (20406) | 11.9 |  |  |  | 11.9 | 12.2 | 12.2 | 12.8 | 12.0 | unvalued: set not in the sim |  |

## back (27 of 1478 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 43.3 |  |  |  | 43.3 | 41.1 | 38.0 | 51.0 | 58.8 | top, guide |  |
| 2 | Regent's Veil (278550) | 48.3 |  |  |  | 48.3 | 48.8 | 41.2 | 52.8 | 58.7 | top |  |
| 3 | Cloak of the Unerring (278412) | 45.0 |  |  |  | 45.0 | 44.7 | 38.4 | 49.4 | 54.7 | top |  |
| 4 | Eskhandar's Pelt (18204) | 43.2 |  |  | 4.0 | 47.1 | 46.8 | 35.8 | 49.1 | 53.2 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 37.5 |  |  |  | 37.5 | 42.7 | 50.3 | 43.4 | 47.8 | top, current |  |
| 6 | Shifting Cloak (18511) | 28.4 |  |  |  | 28.4 | 26.2 | 40.4 | 37.7 | 47.1 | top |  |
| 7 | Stalwart Cloak (272415) | 36.0 |  |  |  | 36.0 | 37.0 | 27.3 | 38.2 | 43.1 | top, guide |  |
| 8 | Drape of the Black Thorn (278215) | 38.6 |  |  |  | 38.6 | 37.1 | 37.5 | 39.9 | 42.8 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 33.4 |  |  |  | 33.4 | 30.7 | 37.9 | 38.1 | 41.6 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 31.8 |  |  |  | 31.8 | 30.2 | 35.9 | 35.5 | 39.9 | top, guide |  |
| 11 | Howler's Furs (272414) | 34.0 |  |  |  | 34.0 | 35.0 | 24.5 | 35.9 | 39.1 | top, guide |  |
| 12 | Redoubt Cloak (18495) | 30.9 |  |  |  | 30.9 | 30.4 | 34.7 | 35.8 | 38.5 | top, guide |  |
| 13 | Phantom Commander Cloak (278259) | 26.6 |  |  |  | 26.6 | 22.4 | 35.5 | 34.4 | 38.3 | top |  |
| 14 | Fel Cape (279269) | 33.4 |  |  |  | 33.4 | 31.7 | 32.5 | 34.6 | 37.9 | top |  |
| 15 | Chromatic Cloak (18509) | 31.1 |  |  |  | 31.1 | 29.0 | 30.0 | 32.9 | 37.4 | top |  |
| 16 | Astral Veil (278539) | 31.5 |  |  |  | 31.5 | 32.1 | 20.9 | 33.7 | 36.9 | top |  |
| 17 | Pale Moon Cloak (18734) | 30.0 |  |  |  | 30.0 | 29.6 | 27.9 | 32.1 | 36.8 | top |  |
| 18 | Predator's Shroud (287044) | 28.6 |  |  |  | 28.6 | 26.6 | 33.0 | 32.4 | 36.7 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 26.1 |  |  |  | 26.1 | 22.9 | 33.0 | 32.0 | 36.5 | top |  |
| 20 | Cloak of the Honor Guard (20073) | 30.9 |  |  |  | 30.9 | 29.8 | 33.5 | 33.6 | 36.3 | top |  |
| 21 | Decayer's Drape (278270) | 29.0 |  |  |  | 29.0 | 28.4 | 18.8 | 30.3 | 36.0 | top |  |
| 22 | Drape of the Black March (278917) | 32.8 |  |  |  | 32.8 | 30.5 | 30.2 | 33.9 | 35.4 | top |  |
| 23 | The Emperor's New Cape (11930) | 26.9 |  |  |  | 26.9 | 25.1 | 31.1 | 30.5 | 35.0 | top |  |
| 24 | Bloodmoon Cloak (12967) | 28.0 |  |  |  | 28.0 | 27.2 | 30.8 | 30.6 | 33.1 | top |  |
| 25 | Cloak of the Tidemistress (276737) | 26.9 |  |  |  | 26.9 | 27.3 | 23.0 | 28.4 | 32.2 | top |  |
| 26 | Phantasmal Cloak (18689) | 28.3 |  |  |  | 28.3 | 28.5 | 29.3 | 29.6 | 31.9 | top |  |
| 43 | Cloak of Warding (18413) | 23.8 |  |  |  | 23.8 | 24.3 | 26.4 | 27.6 | 28.0 | guide |  |

## chest (34 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 98.5 |  |  | 11.1 | 109.6 | 106.6 | 120.1 | 122.2 | 128.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Tunic of the Restless (278449) | 94.8 |  |  |  | 94.8 | 89.9 | 95.9 | 109.8 | 122.4 | top |  |
| 3 | Dreambound Husk (278429) | 103.3 |  |  |  | 103.3 | 100.8 | 114.6 | 118.0 | 122.2 | top |  |
| 4 | Vest of the Lightless Sky (278509) | 101.7 |  |  |  | 101.7 | 97.8 | 97.1 | 111.6 | 118.7 | top |  |
| 5 | Scarletfang Vest (278935) | 88.4 |  |  |  | 88.4 | 87.7 | 90.3 | 105.3 | 116.4 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 93.1 |  |  |  | 93.1 | 88.8 | 96.0 | 106.4 | 116.1 | top |  |
| 7 | Premier Field Marshal's Beasthide Breastplate (272761) | 93.9 |  |  | 8.2 | 102.1 | 99.9 | 102.8 | 106.5 | 112.4 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Feralheart Armor (226804) | 91.7 |  |  | 1.2 | 92.9 | 90.7 | 102.1 | 103.4 | 110.4 | top, guide |  |
| 9 | Grovekeeper Leathers (280994) | 90.2 |  |  | 3.6 | 93.8 | 88.7 | 103.6 | 104.8 | 110.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Dawn Armor (252483) | 80.6 |  |  |  | 80.6 | 73.9 | 83.5 | 95.4 | 103.0 | top |  |
| 11 | Premier Field Marshal's Lunarhide Breastplate (273395) | 83.7 |  |  | 8.2 | 91.9 | 89.4 | 92.1 | 96.2 | 100.8 | top |  |
| 12 | Grovekeeper Vest (281000) | 79.7 |  |  | 7.2 | 86.9 | 87.2 | 75.4 | 92.2 | 95.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 13 | Feralheart Tunic (226795) | 80.2 |  |  | 1.2 | 81.4 | 76.9 | 86.2 | 89.5 | 93.6 | top |  |
| 14 | Shadowcraft Tunic (16721) | 71.0 |  |  | 3.3 | 74.3 | 70.3 | 77.8 | 85.8 | 93.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Premier Field Marshal's Dreamhide Breastplate (273403) | 73.2 |  |  | 8.2 | 81.4 | 80.5 | 84.0 | 85.7 | 89.9 | top |  |
| 16 | Songbird Blouse (13378) | 75.1 |  |  |  | 75.1 | 73.0 | 83.5 | 85.2 | 89.8 | top, guide |  |
| 17 | Timbermaw Tunic (252484) | 76.9 |  |  |  | 76.9 | 73.1 | 82.2 | 85.5 | 87.1 | top, guide |  |
| 18 | Demonhide Harness (278608) | 73.8 |  |  |  | 73.8 | 71.9 | 73.6 | 77.8 | 79.8 | top |  |
| 19 | Premier Beasthide Tunic (272730) | 67.9 |  |  | 5.0 | 72.8 | 71.7 | 73.8 | 76.3 | 79.6 | top |  |
| 20 | Ghansurok Hide Tunic (275708) | 62.7 |  |  |  | 62.7 | 57.6 | 74.2 | 73.6 | 78.6 | top |  |
| 21 | Tombstone Breastplate (13944) | 71.8 |  |  |  | 71.8 | 69.5 | 69.2 | 74.8 | 76.2 | top |  |
| 22 | Defias Enforcer's Chest (287020) | 61.9 |  |  |  | 61.9 | 58.0 | 71.5 | 71.4 | 76.2 | unvalued: set not in the sim |  |
| 30 | Cadaverous Armor (14637) | 59.6 |  |  | 5.3 | 64.9 | 65.9 | 68.4 | 69.6 | 71.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 32 | Grovekeeper Chestguard (280974) | 66.6 |  |  |  | 66.6 | 65.3 | 68.0 | 70.7 | 71.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Premier Dreamhide Tunic (273380) | 57.0 |  |  | 2.7 | 59.8 | 59.1 | 61.8 | 63.1 | 66.1 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 43 | Feralheart Embrace (226783) | 59.1 |  |  | 1.2 | 60.3 | 60.2 | 61.9 | 64.0 | 65.1 | set partner |  |
| 45 | Stormshroud Armor (15056) | 54.7 |  |  | 0.7 | 55.4 | 54.5 | 57.1 | 60.9 | 64.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Feralheart Vest (226776) | 54.6 |  |  | 1.2 | 55.8 | 53.2 | 55.8 | 58.6 | 62.0 | set partner |  |
| 64 | Wildheart Vest (16706) | 48.1 |  |  | 3.3 | 51.4 | 50.7 | 52.1 | 54.6 | 54.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Robe (16700) | 36.8 |  |  | 1.2 | 38.0 | 35.8 | 38.1 | 39.9 | 43.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | The Postmaster's Tunic (13388) | 29.8 |  |  | 2.9 | 32.7 | 31.6 | 32.9 | 34.6 | 35.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 133 | Devout Robe (16690) | 30.4 |  |  | 1.2 | 31.6 | 30.4 | 31.7 | 33.6 | 33.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Robes (16688) | 27.2 |  |  | 1.2 | 28.4 | 27.2 | 28.1 | 30.4 | 29.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Twilight Cultist Robe (20407) | 15.8 |  |  |  | 15.8 | 16.1 | 16.3 | 17.0 | 16.0 | unvalued: set not in the sim |  |

## wrist (28 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 57.5 |  |  |  | 57.5 | 57.3 | 48.4 | 64.4 | 73.3 | top |  |
| 2 | Nightwarden Bindings (278977) | 55.1 |  |  |  | 55.1 | 53.1 | 48.4 | 63.9 | 71.7 | top, current |  |
| 3 | Stillwind's Bindings (278502) | 48.8 |  |  |  | 48.8 | 47.0 | 45.6 | 56.0 | 62.2 | top |  |
| 4 | Astral Bindings (278300) | 48.0 |  |  |  | 48.0 | 50.8 | 57.0 | 53.7 | 58.2 | top |  |
| 5 | Premier Knight-Captain's Beasthide Bracers (272754) | 46.9 |  |  |  | 46.9 | 45.3 | 51.1 | 51.1 | 55.9 | top |  |
| 6 | Forest Stalker's Bracers (19587) | 41.6 |  |  |  | 41.6 | 38.1 | 49.5 | 49.0 | 53.4 | top |  |
| 7 | Blackmist Armguards (12966) | 42.2 |  |  |  | 42.2 | 42.8 | 33.4 | 45.2 | 50.5 | top, guide |  |
| 8 | Feralheart Wristguards (226796) | 40.9 |  |  | 1.2 | 42.2 | 41.0 | 46.4 | 47.0 | 50.5 | top, guide |  |
| 9 | Bands of the Abyss (278435) | 39.1 |  |  |  | 39.1 | 36.0 | 46.4 | 45.9 | 49.9 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 36.2 |  |  |  | 36.2 | 33.1 | 43.3 | 42.8 | 46.7 | top |  |
| 11 | Magistrate's Cuffs (18726) | 36.7 |  |  |  | 36.7 | 36.3 | 40.6 | 42.0 | 44.3 | top |  |
| 12 | Yeti Hide Bracers (19113) | 36.1 |  |  |  | 36.1 | 34.5 | 40.3 | 40.2 | 43.9 | top |  |
| 13 | Premier Knight-Captain's Lunarhide Bracers (273389) | 37.5 |  |  |  | 37.5 | 36.7 | 38.8 | 39.6 | 42.7 | top |  |
| 14 | Malefic Bracers (18700) | 34.3 |  |  |  | 34.3 | 32.9 | 38.7 | 38.8 | 42.6 | top, guide |  |
| 15 | Bracers of the Eclipse (18375) | 35.0 |  |  |  | 35.0 | 33.1 | 39.5 | 39.5 | 42.5 | top |  |
| 16 | Wristguards of Renown (22204) | 34.4 |  |  |  | 34.4 | 32.5 | 39.1 | 39.0 | 42.2 | top |  |
| 17 | Shadowcraft Bracers (16710) | 29.2 |  |  | 3.3 | 32.5 | 29.7 | 39.0 | 38.3 | 42.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Feralheart Bands (226788) | 34.5 |  |  | 1.2 | 35.7 | 33.8 | 39.1 | 39.8 | 41.8 | top |  |
| 19 | Premier Knight-Captain's Dreamhide Bracers (273397) | 36.7 |  |  |  | 36.7 | 35.9 | 37.9 | 38.9 | 41.6 | top |  |
| 20 | Dreamsap Wristguards (278542) | 35.8 |  |  |  | 35.8 | 36.4 | 26.1 | 38.3 | 40.1 | top |  |
| 21 | Premier Beasthide Armsplints (272707) | 34.0 |  |  |  | 34.0 | 33.1 | 36.7 | 36.9 | 40.0 | top |  |
| 23 | Deepfury Bracers (13120) | 28.5 |  |  |  | 28.5 | 25.8 | 34.7 | 34.3 | 37.2 | top |  |
| 56 | Feralheart Wraps (226775) | 23.5 |  |  | 1.2 | 24.7 | 24.3 | 25.1 | 26.3 | 26.4 | set partner |  |
| 57 | Feralheart Bindings (226782) | 23.4 |  |  | 1.2 | 24.6 | 24.2 | 25.1 | 26.1 | 26.4 | set partner |  |
| 69 | Wildheart Bracers (16714) | 18.1 |  |  | 3.3 | 21.4 | 21.0 | 21.0 | 22.7 | 20.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Bracers (16703) | 16.1 |  |  | 1.2 | 17.3 | 16.7 | 17.6 | 18.3 | 19.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Bindings (16683) | 13.3 |  |  | 1.2 | 14.5 | 13.2 | 14.1 | 15.2 | 16.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Bracers (16697) | 13.5 |  |  | 1.2 | 14.7 | 14.2 | 14.9 | 15.5 | 16.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (38 of 1178 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 69.6 |  |  | 11.1 | 80.7 | 83.9 | 92.3 | 89.0 | 93.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Gloves of Bitter Service (278464) | 77.3 |  |  |  | 77.3 | 81.1 | 76.1 | 86.8 | 91.9 | top |  |
| 3 | Talons of the Iron Raven (279503) | 68.8 |  |  |  | 68.8 | 73.9 | 88.3 | 79.5 | 86.0 | top |  |
| 4 | Premier Lieutenant Commander's Beasthide Gauntlets (272757) | 65.7 |  |  | 8.2 | 73.9 | 71.8 | 79.8 | 79.9 | 86.4 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 5 | Mooncrusher Handguards (278924) | 71.1 |  |  |  | 71.1 | 74.7 | 82.5 | 79.0 | 84.4 | top |  |
| 6 | Gloves of Stolen Divinity (280209) | 67.3 |  |  |  | 67.3 | 62.0 | 74.8 | 76.5 | 82.3 | top |  |
| 7 | Godhunter Grips (278390) | 66.0 |  |  |  | 66.0 | 63.0 | 69.5 | 74.9 | 81.2 | top |  |
| 8 | Grovekeeper Gauntlets (273897) | 59.4 |  |  | 11.1 | 70.6 | 73.2 | 80.0 | 77.3 | 81.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 9 | Theramore Gloves (271948) | 59.7 |  |  |  | 59.7 | 54.6 | 71.3 | 70.4 | 77.4 | top |  |
| 10 | Feralheart Grips (226802) | 55.9 |  |  | 1.2 | 57.2 | 56.8 | 68.6 | 68.5 | 76.5 | top, guide |  |
| 11 | Grovekeeper Mitts (280997) | 60.5 |  |  | 3.6 | 64.1 | 60.2 | 71.0 | 71.8 | 76.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Songwood Grasps (278941) | 61.8 |  |  |  | 61.8 | 64.0 | 40.7 | 66.6 | 73.7 | top |  |
| 13 | Grovekeeper Mitts (273889) | 53.0 |  |  | 3.6 | 56.6 | 53.2 | 62.7 | 63.3 | 67.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Premier Lieutenant Commander's Lunarhide Gauntlets (273391) | 51.4 |  |  | 8.2 | 59.5 | 58.5 | 61.3 | 62.5 | 66.4 | top |  |
| 15 | Theramore Gloves (271949) | 51.3 |  |  |  | 51.3 | 46.9 | 61.1 | 60.3 | 66.1 | top |  |
| 16 | Premier Lieutenant Commander's Dreamhide Gauntlets (273399) | 49.7 |  |  | 8.2 | 57.9 | 56.8 | 59.5 | 60.7 | 64.2 | top |  |
| 17 | Quickdraw Gloves (18377) | 49.8 |  |  |  | 49.8 | 48.4 | 58.5 | 59.8 | 64.0 | top |  |
| 18 | Plaguebat Fur Gloves (18744) | 48.3 |  |  |  | 48.3 | 45.1 | 56.2 | 57.1 | 63.5 | top |  |
| 19 | Vaelorian's Clutches (278264) | 51.0 |  |  |  | 51.0 | 48.0 | 58.6 | 58.5 | 62.7 | top |  |
| 20 | Premier Beasthide Gloves (272709) | 47.6 |  |  | 5.0 | 52.6 | 51.3 | 56.5 | 56.7 | 60.9 | top |  |
| 21 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 47.6 |  |  |  | 47.6 | 45.2 | 54.7 | 54.2 | 59.5 | guide |  |
| 22 | Devilsaur Gauntlets (15063) | 45.3 |  |  | 10.9 | 56.2 | 55.1 | 55.1 | 58.1 | 59.2 | top |  |
| 23 | Timbermaw Brawlers (19049) | 49.4 |  |  |  | 49.4 | 46.9 | 55.5 | 55.7 | 59.0 | top |  |
| 24 | Grovekeeper Handguards (280965) | 53.2 |  |  |  | 53.2 | 50.9 | 52.1 | 55.9 | 57.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 26 | Shadowcraft Gloves (16712) | 43.2 |  |  | 3.3 | 46.4 | 43.9 | 52.7 | 52.6 | 56.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Feralheart Fists (226793) | 44.8 |  |  | 1.2 | 46.0 | 43.4 | 51.0 | 51.8 | 54.4 | set partner |  |
| 28 | Grovekeeper Grips (281003) | 43.6 |  |  | 7.2 | 50.8 | 49.8 | 51.7 | 53.4 | 54.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 32 | Grovekeeper Handguards (273893) | 47.9 |  |  |  | 47.9 | 45.7 | 46.8 | 50.2 | 51.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 38 | Cadaverous Gloves (14640) | 41.9 |  |  | 5.3 | 47.2 | 47.5 | 48.1 | 49.3 | 50.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Grovekeeper Grips (273885) | 38.3 |  |  | 7.2 | 45.5 | 44.6 | 46.3 | 47.8 | 48.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 46 | Stormshroud Gloves (21278) | 43.0 |  |  | 0.7 | 43.6 | 43.8 | 32.2 | 46.1 | 47.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Premier Dreamhide Gloves (273377) | 38.2 |  |  | 2.7 | 41.0 | 40.3 | 42.2 | 43.2 | 45.4 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 65 | Dreadmist Wraps (16705) | 32.9 |  |  | 1.2 | 34.1 | 34.5 | 24.7 | 36.3 | 40.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Feralheart Hands (226777) | 32.1 |  |  | 1.2 | 33.3 | 32.8 | 33.9 | 35.4 | 35.7 | set partner |  |
| 80 | Feralheart Gauntlets (226784) | 31.1 |  |  | 1.2 | 32.4 | 31.9 | 33.0 | 34.4 | 34.6 | set partner |  |
| 103 | Wildheart Gloves (16717) | 22.0 |  |  | 3.3 | 25.3 | 25.3 | 25.4 | 27.0 | 25.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Gloves (16684) | 18.1 |  |  | 1.2 | 19.3 | 18.6 | 19.4 | 20.5 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Gloves (16692) | 17.9 |  |  | 1.2 | 19.1 | 18.6 | 19.4 | 20.2 | 20.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 973 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 72.9 |  |  |  | 72.9 | 67.6 | 88.6 | 89.7 | 96.5 | top, current |  |
| 2 | Lover's Guile (278965) | 69.7 |  |  |  | 69.7 | 66.9 | 67.0 | 79.5 | 88.0 | top |  |
| 3 | Moonsplitter Cord (278308) | 58.0 |  |  |  | 58.0 | 52.9 | 55.0 | 67.9 | 73.1 | top |  |
| 4 | Premier Knight-Captain's Beasthide Waistguard (272756) | 60.3 |  |  |  | 60.3 | 57.7 | 65.7 | 66.1 | 72.0 | top |  |
| 5 | Feralheart Waistguard (226797) | 56.5 |  |  | 1.2 | 57.8 | 55.7 | 65.2 | 66.5 | 70.8 | top, guide |  |
| 6 | Shifter's Belt (272396) | 52.4 |  |  |  | 52.4 | 47.9 | 62.5 | 61.7 | 67.5 | top, guide |  |
| 7 | Feralheart Girdle (226789) | 49.7 |  |  | 1.2 | 51.0 | 49.4 | 48.3 | 56.7 | 60.6 | top, guide |  |
| 8 | Winterhide Cinch (278616) | 54.0 |  |  |  | 54.0 | 55.2 | 57.9 | 56.8 | 59.9 | top |  |
| 9 | Veilpiercer Girdle (280070) | 47.2 |  |  |  | 47.2 | 45.3 | 54.8 | 56.3 | 59.5 | top |  |
| 10 | Dinosaur Hide Belt (287040) | 46.9 |  |  |  | 46.9 | 44.7 | 53.3 | 52.8 | 58.5 | top, guide |  |
| 11 | Wildkeeper's Cord (278204) | 50.6 |  |  |  | 50.6 | 51.7 | 36.4 | 54.1 | 57.9 | top |  |
| 12 | Vosh'gajin's Strand (13962) | 43.9 |  |  |  | 43.9 | 43.7 | 49.8 | 51.9 | 57.3 | top |  |
| 13 | Might of the Timbermaw (19044) | 46.5 |  |  |  | 46.5 | 44.0 | 52.5 | 52.6 | 56.1 | top |  |
| 14 | Premier Knight-Captain's Lunarhide Waistguard (273390) | 48.7 |  |  |  | 48.7 | 47.6 | 50.4 | 51.4 | 55.5 | top |  |
| 15 | Highlander's Leather Girdle (20045) | 47.2 |  |  | 5.2 | 52.4 | 51.5 | 51.3 | 54.4 | 55.5 | top |  |
| 16 | Nagmara's Whipping Belt (11866) | 46.2 |  |  |  | 46.2 | 45.9 | 50.7 | 52.9 | 54.7 | top |  |
| 17 | Frostbite Girdle (14502) | 43.2 |  |  |  | 43.2 | 40.2 | 50.2 | 49.7 | 54.7 | top |  |
| 18 | Serpentine Sash (13118) | 43.8 |  |  |  | 43.8 | 41.1 | 50.3 | 50.0 | 54.6 | top |  |
| 19 | Belt of the Trickster (22325) | 40.3 |  |  |  | 40.3 | 36.2 | 49.7 | 48.7 | 53.9 | top |  |
| 20 | Shadowcraft Belt (16713) | 40.7 |  |  | 3.3 | 44.0 | 41.3 | 50.2 | 50.0 | 53.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Cadaverous Belt (14636) | 40.9 |  |  | 5.3 | 46.2 | 46.8 | 49.6 | 49.7 | 53.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Premier Knight-Captain's Dreamhide Waistguard (273398) | 46.9 |  |  |  | 46.9 | 45.9 | 48.5 | 49.6 | 53.3 | top |  |
| 23 | Premier Beasthide Girdle (272711) | 45.3 |  |  |  | 45.3 | 43.8 | 48.8 | 49.3 | 53.1 | top |  |
| 24 | Stormpike Leather Girdle (19093) | 44.1 |  |  |  | 44.1 | 42.1 | 49.1 | 49.1 | 53.1 | top |  |
| 25 | Girdle of Beastial Fury (11686) | 46.4 |  |  |  | 46.4 | 46.4 | 49.4 | 51.5 | 52.4 | top |  |
| 26 | Hivethrasher's Girdle (275614) | 41.6 |  |  |  | 41.6 | 39.8 | 46.0 | 45.8 | 50.5 | guide |  |
| 27 | Cloudrunner Girdle (13252) | 40.8 |  |  |  | 40.8 | 38.9 | 46.7 | 46.8 | 49.1 | guide |  |
| 34 | Highlander's Lizardhide Girdle (20046) | 39.6 |  |  | 2.5 | 42.1 | 40.4 | 40.4 | 44.1 | 44.3 | set partner |  |
| 36 | Feralheart Sash (226772) | 39.7 |  |  | 1.2 | 40.9 | 39.1 | 39.4 | 42.9 | 43.5 | set partner |  |
| 62 | Feralheart Cord (226780) | 31.7 |  |  | 1.2 | 32.9 | 32.3 | 33.5 | 34.9 | 35.5 | set partner |  |
| 73 | Wildheart Belt (16716) | 27.5 |  |  | 3.3 | 30.8 | 30.1 | 31.0 | 32.7 | 32.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Belt (16702) | 18.8 |  |  | 1.2 | 20.0 | 18.9 | 19.9 | 21.0 | 22.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Belt (16685) | 15.8 |  |  | 1.2 | 17.0 | 15.7 | 16.4 | 18.0 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Belt (16696) | 13.8 |  |  | 1.2 | 15.0 | 14.1 | 14.5 | 16.1 | 15.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1323 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 95.6 |  |  | 11.1 | 106.7 | 102.7 | 118.7 | 120.3 | 126.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Premier Marshal's Beasthide Legguards (272759) | 85.7 |  |  | 8.2 | 93.8 | 92.7 | 106.1 | 104.6 | 117.3 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 3 | Greatbear Legguards (278958) | 92.0 |  |  |  | 92.0 | 92.4 | 109.2 | 105.9 | 114.1 | top, guide |  |
| 4 | Nightsaber Leggings (279488) | 89.4 |  |  |  | 89.4 | 84.8 | 92.7 | 102.4 | 114.0 | top |  |
| 5 | Dusksong Dungarees (278294) | 87.1 |  |  |  | 87.1 | 83.6 | 104.2 | 100.4 | 113.6 | top |  |
| 6 | Grovekeeper Leggings (273896) | 82.0 |  |  | 11.1 | 93.1 | 89.8 | 103.3 | 104.7 | 110.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Sentinel's Leather Pants (22749) | 87.1 |  |  |  | 87.1 | 80.4 | 98.4 | 99.1 | 109.3 | top |  |
| 8 | Leggings of the White Summit (278319) | 96.3 |  |  |  | 96.3 | 96.3 | 83.6 | 101.2 | 108.1 | top |  |
| 9 | Feralheart Legguards (226799) | 84.8 |  |  | 1.2 | 86.0 | 83.7 | 95.2 | 97.1 | 103.5 | top, guide |  |
| 10 | Leggings of Forgotten Duty (278248) | 88.3 |  |  |  | 88.3 | 89.6 | 98.4 | 99.7 | 103.5 | top |  |
| 11 | Grovekeeper Kilt (280995) | 81.8 |  |  | 3.6 | 85.4 | 81.3 | 92.7 | 94.2 | 98.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Premier Marshal's Lunarhide Legguards (273393) | 78.4 |  |  | 8.2 | 86.5 | 84.0 | 86.6 | 90.5 | 95.4 | top |  |
| 13 | Premier Marshal's Dreamhide Legguards (273401) | 71.3 |  |  | 8.2 | 79.5 | 78.3 | 82.1 | 83.6 | 88.9 | top |  |
| 14 | Warstrife Leggings (11821) | 67.6 |  |  |  | 67.6 | 67.1 | 79.7 | 79.6 | 88.7 | top, guide |  |
| 15 | Sentinel's Lizardhide Pants (22750) | 77.5 |  |  |  | 77.5 | 75.0 | 82.4 | 84.6 | 88.3 | top |  |
| 16 | Plaguehound Leggings (18736) | 67.2 |  |  |  | 67.2 | 62.8 | 69.9 | 79.7 | 87.8 | top |  |
| 17 | Grovekeeper Kilt (273888) | 71.9 |  |  | 3.6 | 75.4 | 71.8 | 81.8 | 83.2 | 87.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 18 | Blademaster Leggings (12963) | 61.9 |  |  |  | 61.9 | 64.6 | 60.3 | 71.5 | 81.7 | top |  |
| 19 | Premier Beasthide Leggings (272731) | 62.8 |  |  | 5.0 | 67.7 | 67.2 | 74.3 | 74.0 | 81.1 | top |  |
| 20 | Leggings of Freedom and Sorrow (270115) | 63.2 |  |  |  | 63.2 | 59.8 | 74.0 | 75.0 | 80.3 | top |  |
| 22 | Warbear Woolies (15065) | 65.3 |  |  |  | 65.3 | 62.2 | 73.2 | 73.6 | 77.9 | top, guide |  |
| 23 | Shadowcraft Pants (16709) | 57.2 |  |  | 3.3 | 60.5 | 55.7 | 71.5 | 70.7 | 76.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Devilsaur Leggings (15062) | 61.6 |  |  | 10.9 | 72.5 | 71.4 | 71.6 | 75.2 | 76.3 | top |  |
| 25 | Cadaverous Leggings (14638) | 59.8 |  |  | 5.3 | 65.1 | 65.8 | 69.0 | 69.7 | 74.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 26 | Grovekeeper Trousers (281001) | 61.0 |  |  | 7.2 | 68.2 | 66.9 | 69.5 | 72.0 | 73.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Feralheart Trousers (226791) | 62.5 |  |  | 1.2 | 63.7 | 61.4 | 68.5 | 70.0 | 72.9 | set partner |  |
| 38 | Grovekeeper Legguards (280971) | 61.0 |  |  |  | 61.0 | 59.7 | 62.3 | 64.8 | 65.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Trousers (273884) | 52.8 |  |  | 7.2 | 60.0 | 58.8 | 61.1 | 63.3 | 64.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 43 | Defias Enforcer's Legguards (276746) | 50.9 |  |  |  | 50.9 | 48.7 | 49.2 | 59.9 | 64.2 | unvalued: set not in the sim |  |
| 46 | Premier Dreamhide Leggings (273373) | 52.9 |  |  | 2.7 | 55.6 | 54.8 | 57.3 | 58.7 | 61.8 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 49 | Stormshroud Pants (15057) | 49.6 |  |  | 0.7 | 50.2 | 49.3 | 51.8 | 55.4 | 59.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 58 | Grovekeeper Legguards (273892) | 52.8 |  |  |  | 52.8 | 51.6 | 54.0 | 56.1 | 57.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Wildheart Kilt (16719) | 50.0 |  |  | 3.3 | 53.2 | 52.8 | 54.0 | 56.2 | 56.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Feralheart Pants (226787) | 46.3 |  |  | 1.2 | 47.5 | 46.9 | 48.5 | 50.5 | 50.8 | set partner |  |
| 85 | Feralheart Kilt (226779) | 44.6 |  |  | 1.2 | 45.8 | 45.3 | 46.7 | 48.8 | 48.6 | set partner |  |
| 106 | Magister's Leggings (16687) | 36.2 |  |  | 1.2 | 37.4 | 37.6 | 28.8 | 39.9 | 42.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Dreadmist Leggings (16699) | 28.9 |  |  | 1.2 | 30.1 | 29.2 | 30.7 | 31.9 | 33.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | The Postmaster's Trousers (13389) | 26.7 |  |  | 2.9 | 29.6 | 28.5 | 29.7 | 31.3 | 31.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Devout Skirt (16694) | 26.4 |  |  | 1.2 | 27.6 | 26.8 | 28.0 | 29.3 | 30.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 77.4 |  |  | 11.1 | 88.5 | 88.8 | 85.2 | 96.5 | 100.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 83.8 |  |  |  | 83.8 | 84.6 | 76.8 | 92.2 | 98.4 | top, current |  |
| 3 | Grovekeeper Treads (273899) | 67.7 |  |  | 11.1 | 78.8 | 79.1 | 75.9 | 85.8 | 89.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Premier Knight-Champion's Beasthide Boots (272768) | 65.7 |  |  | 8.2 | 73.8 | 71.3 | 79.4 | 80.0 | 85.6 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 5 | Stillwater Striders (278930) | 67.3 |  |  |  | 67.3 | 60.9 | 76.7 | 77.7 | 85.1 | top |  |
| 6 | Drudge Boots (21532) | 70.0 |  |  |  | 70.0 | 66.1 | 78.2 | 78.2 | 83.5 | top |  |
| 7 | Foreststalker Treads (278480) | 66.9 |  |  |  | 66.9 | 61.4 | 74.6 | 75.9 | 82.9 | top |  |
| 8 | Grovekeeper Sandals (280996) | 64.5 |  |  | 3.6 | 68.1 | 63.5 | 77.1 | 77.3 | 82.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Boots of Hidden Tracks (278503) | 59.0 |  |  |  | 59.0 | 53.5 | 71.9 | 70.8 | 77.5 | top |  |
| 10 | Feralheart Treads (226803) | 62.6 |  |  | 1.2 | 63.8 | 62.1 | 69.6 | 70.4 | 75.7 | top, guide |  |
| 11 | Summitrider Footpads (278274) | 66.1 |  |  |  | 66.1 | 67.4 | 48.2 | 70.7 | 75.7 | top |  |
| 12 | Grovekeeper Sandals (273891) | 56.2 |  |  | 3.6 | 59.8 | 55.9 | 67.6 | 67.8 | 72.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Grovekeeper Stompers (281002) | 56.2 |  |  | 7.2 | 63.4 | 63.6 | 54.4 | 67.1 | 69.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Grovewalker Treads (278211) | 56.1 |  |  |  | 56.1 | 53.8 | 54.2 | 65.1 | 69.4 | top |  |
| 15 | Premier Knight-Champion's Lunarhide Boots (273396) | 54.0 |  |  | 8.2 | 62.2 | 61.2 | 64.0 | 65.3 | 69.1 | top |  |
| 16 | Highlander's Leather Boots (20052) | 52.2 |  |  | 5.2 | 57.4 | 55.3 | 63.6 | 63.5 | 68.2 | top |  |
| 17 | Ash Covered Boots (18716) | 48.5 |  |  |  | 48.5 | 47.1 | 60.9 | 59.5 | 68.2 | top, guide |  |
| 18 | Premier Knight-Champion's Dreamhide Boots (273404) | 52.4 |  |  | 8.2 | 60.5 | 59.6 | 62.2 | 63.6 | 66.9 | top |  |
| 19 | Boots of Ferocity (22472) | 54.9 |  |  |  | 54.9 | 53.1 | 61.7 | 63.1 | 66.2 | top, guide |  |
| 20 | Shadowcraft Boots (16711) | 46.7 |  |  | 3.3 | 50.0 | 46.4 | 56.1 | 58.6 | 63.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dawn Treaders (19052) | 51.7 |  |  |  | 51.7 | 48.9 | 58.6 | 58.3 | 63.5 | top |  |
| 22 | Premier Beasthide Footwraps (272705) | 50.2 |  |  | 5.0 | 55.1 | 53.7 | 58.8 | 59.4 | 63.0 | top |  |
| 23 | Grovekeeper Stompers (273887) | 49.6 |  |  | 7.2 | 56.8 | 57.0 | 48.7 | 60.1 | 62.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Dunestalker's Boots (20715) | 49.4 |  |  |  | 49.4 | 45.9 | 57.6 | 57.3 | 61.7 | top |  |
| 25 | Highlander's Lizardhide Boots (20053) | 50.3 |  |  | 2.5 | 52.7 | 51.0 | 57.0 | 57.8 | 61.2 | top |  |
| 26 | Feralheart Walkers (226794) | 50.7 |  |  | 1.2 | 51.9 | 49.4 | 56.8 | 57.8 | 60.5 | set partner |  |
| 27 | Cadaverous Walkers (14641) | 49.0 |  |  | 5.3 | 54.2 | 54.2 | 56.0 | 56.8 | 59.9 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 50 | Grovekeeper Boots (280967) | 45.8 |  |  |  | 45.8 | 44.5 | 46.4 | 48.8 | 48.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Premier Dreamhide Footwraps (273379) | 40.4 |  |  | 2.7 | 43.1 | 42.4 | 44.3 | 45.6 | 47.5 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 60 | Defias Enforcer's Prowlers (287021) | 42.0 |  |  |  | 42.0 | 41.9 | 43.3 | 44.1 | 46.2 | unvalued: set not in the sim |  |
| 66 | Grovekeeper Boots (273895) | 40.3 |  |  |  | 40.3 | 39.2 | 40.8 | 42.9 | 42.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 73 | Feralheart Galoshes (226774) | 36.1 |  |  | 1.2 | 37.4 | 36.8 | 37.9 | 39.8 | 39.6 | set partner |  |
| 75 | Feralheart Sandals (226781) | 36.0 |  |  | 1.2 | 37.2 | 36.7 | 37.9 | 39.6 | 39.6 | set partner |  |
| 80 | Wildheart Boots (16715) | 32.5 |  |  | 3.3 | 35.8 | 35.4 | 36.5 | 37.9 | 38.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Dreadmist Sandals (16704) | 26.5 |  |  | 1.2 | 27.8 | 27.1 | 28.7 | 29.2 | 31.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | The Postmaster's Treads (13391) | 24.8 |  |  | 2.9 | 27.7 | 26.8 | 28.1 | 29.2 | 30.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Sandals (16691) | 20.0 |  |  | 1.2 | 21.2 | 20.6 | 21.5 | 22.4 | 23.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Magister's Boots (16682) | 18.5 |  |  | 1.2 | 19.7 | 19.0 | 19.7 | 20.9 | 20.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Stormcloth Boots (10039) | 17.7 |  |  |  | 17.7 | 17.5 | 18.5 | 18.6 | 20.2 | unvalued: set not in the sim |  |

## finger (32 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 34.8 |  |  |  | 34.8 | 33.5 | 25.5 | 40.5 | 49.0 | top, current | yes |
| 2 | Band of Fallen Ambition (280212) | 34.4 |  |  |  | 34.4 | 33.5 | 23.5 | 40.3 | 46.3 | top |  |
| 3 | Nordrassil's Ward (279518) | 33.8 |  |  |  | 33.8 | 33.3 | 38.0 | 39.0 | 43.3 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 28.4 |  |  |  | 28.4 | 31.0 | 38.5 | 33.9 | 39.9 | top, current | yes |
| 5 | The Uncertain Circle (278945) | 23.6 |  |  |  | 23.6 | 22.5 | 37.2 | 30.6 | 38.9 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 32.1 |  |  |  | 32.1 | 32.8 | 22.8 | 33.7 | 38.9 | top |  |
| 7 | Ring of Last Light (278311) | 33.4 |  |  |  | 33.4 | 32.7 | 23.8 | 34.5 | 38.8 | top |  |
| 8 | Don Julio's Band (19325) | 32.4 |  |  |  | 32.4 | 31.8 | 20.8 | 33.6 | 38.3 | top, guide |  |
| 9 | Cutthroat's Signet (272408) | 25.7 |  |  |  | 25.7 | 23.9 | 21.5 | 31.1 | 37.7 | top, guide |  |
| 10 | Watcher's Signet of Vigilance (275980) | 25.9 |  |  |  | 25.9 | 28.6 | 35.8 | 31.3 | 36.6 | top |  |
| 11 | Watcher's Signet of Ferocity (275976) | 29.2 |  |  |  | 29.2 | 30.0 | 19.8 | 30.7 | 35.5 | top |  |
| 12 | Ring of Root and Star (278506) | 23.9 |  |  |  | 23.9 | 27.2 | 32.8 | 27.3 | 32.6 | top |  |
| 13 | Tracker's Signet of Vigilance (275975) | 22.9 |  |  |  | 22.9 | 25.7 | 32.3 | 27.7 | 32.6 | top |  |
| 14 | Basaltus' Seal (278269) | 25.4 |  |  |  | 25.4 | 24.8 | 28.4 | 29.2 | 32.4 | top |  |
| 15 | Myrmidon's Signet (2246) | 24.5 |  |  |  | 24.5 | 22.6 | 28.0 | 27.2 | 32.3 | top |  |
| 16 | Ring of Awareness (272409) | 24.5 |  |  |  | 24.5 | 24.0 | 28.3 | 29.8 | 31.9 | top, guide |  |
| 17 | Tracker's Signet of Ferocity (275972) | 26.1 |  |  |  | 26.1 | 26.8 | 16.5 | 27.4 | 31.8 | top |  |
| 18 | Band of the Steadfast Hero (22331) | 23.0 |  |  |  | 23.0 | 22.5 | 26.2 | 27.3 | 29.8 | top, guide |  |
| 19 | Initiate's Signet of Ferocity (275968) | 24.2 |  |  |  | 24.2 | 25.0 | 14.7 | 25.5 | 29.7 | top |  |
| 20 | Ezra's Seal of Authenticity (276396) | 19.9 |  |  |  | 19.9 | 20.1 | 24.0 | 23.6 | 28.6 | top |  |
| 21 | Band of the Better Half (284716) | 20.9 |  |  |  | 20.9 | 24.8 | 28.4 | 22.1 | 26.5 | top |  |
| 22 | Signet of Darkhallow (278981) | 21.7 |  |  |  | 21.7 | 21.3 | 9.2 | 22.8 | 28.3 | top |  |
| 23 | Drakeclaw Band of the Monkey (10795, suffix 609) | 18.6 |  |  |  | 18.6 | 16.2 | 24.4 | 24.1 | 28.0 | top |  |
| 24 | Protector's Band (19514) | 19.8 |  |  |  | 19.8 | 17.5 | 24.2 | 23.5 | 27.4 | top |  |
| 26 | Initiate's Signet of Vigilance (275971) | 18.3 |  |  |  | 18.3 | 21.2 | 27.0 | 22.4 | 26.4 | top |  |
| 28 | Band of Flesh (13373) | 20.4 |  |  |  | 20.4 | 19.5 | 22.6 | 22.0 | 26.3 | guide |  |
| 31 | Naglering (11669) | 17.8 | 2.3 |  |  | 20.1 | 19.8 | 22.7 | 23.2 | 25.8 | top, guide |  |
| 38 | Ouroboros Ring (260216) | 19.7 |  |  |  | 19.7 | 19.6 | 20.6 | 20.4 | 23.8 | guide |  |
| 39 | Ring of Demonic Potency (18315) | 17.5 |  |  |  | 17.5 | 17.0 | 20.7 | 21.6 | 23.7 | guide |  |
| 73 | Ring of Protection (15855) | 14.8 |  |  |  | 14.8 | 15.0 | 15.8 | 15.5 | 18.4 | guide |  |
| 129 | The Postmaster's Seal (13392) | 5.2 |  |  | 2.9 | 8.0 | 7.7 | 8.2 | 8.3 | 9.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arena Grand Master (19024) | 1.9 | 26.8 |  |  | 28.6 | 29.8 | 33.5 | 31.8 | 36.7 | top, current |  |
| 2 | Vigilance Charm (18370) | 5.5 | 30.3 |  |  | 35.9 | 35.9 | 35.7 | 36.0 | 35.9 | top, guide |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 35.6 |  |  | 35.6 | 35.6 | 35.6 | 35.6 | 35.6 | top, guide |  |
| 4 | Thunderbrew's Boot Flask (744) | -0.0 | 31.0 |  |  | 31.0 | 31.0 | 31.0 | 31.0 | 31.0 | top, current |  |
| 5 | Cannonball Runner (13382) | 5.4 | 23.5 |  |  | 29.0 | 29.5 | 24.0 | 29.4 | 30.4 | top, guide |  |
| 6 | Seed of Eternity (278208) | 21.4 |  |  |  | 21.4 | 20.8 | 25.7 | 27.1 | 29.2 | top |  |
| 7 | The Hanging Thread (278939) | 19.8 |  |  |  | 19.8 | 18.7 | 20.3 | 21.4 | 26.5 | top |  |
| 8 | Talisman of Arathor (20071) | 10.1 | 12.1 |  |  | 22.2 | 21.8 | 22.9 | 22.6 | 25.2 | top |  |
| 9 | Darkmoon Card: Heroism (19287) | 0.0 | 24.9 |  |  | 24.9 | 24.9 | 24.9 | 24.9 | 24.9 | top |  |
| 10 | Defender's Grip Stabilizer (272440) | 16.9 |  |  |  | 16.9 | 16.5 | 21.7 | 23.9 | 23.8 | top, guide |  |
| 11 | Behemoth Bones (280065) | 8.4 | 14.4 |  |  | 22.9 | 23.0 | 22.6 | 23.0 | 23.0 | top |  |
| 12 | Talisman of Arathor (21117) | 8.4 | 9.9 |  |  | 18.3 | 18.0 | 18.9 | 18.6 | 20.8 | top |  |
| 13 | The Lion Horn of Stormwind (14557) | 10.4 | 5.9 |  |  | 16.3 | 16.1 | 19.3 | 20.6 | 20.6 | top, guide |  |
| 14 | Stormpike Insignia Rank 6 (17904) | 3.7 |  |  |  | 3.7 | 6.0 | 13.5 | 10.2 | 19.8 | top, unvalued: unmodelled use |  |
| 15 | Infernal Lasso (219345) | 0.0 | 17.3 |  |  | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | top |  |
| 16 | Blackhand's Breadth (13965) | 9.6 | 7.1 |  |  | 16.7 | 15.4 | 14.7 | 16.7 | 17.2 | top |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | top |  |
| 18 | Ankh of Life (1713) | -0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | top |  |
| 19 | Everlook Pathcarver (274759) | 3.9 | 12.9 |  |  | 16.9 | 16.3 | 16.9 | 17.0 | 16.5 | top |  |
| 20 | Prism of Duality (278304) | 13.0 |  |  |  | 13.0 | 14.3 | 1.0 | 14.1 | 16.5 | top |  |
| 21 | Major Recombobulator (18637) | 0.0 | 16.5 |  |  | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | top |  |
| 22 | Lifestone (833) | 0.0 | 16.5 |  |  | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | top |  |
| 29 | Cleansed Vilebranch Medallion (270275) | 11.1 |  |  |  | 11.1 | 11.9 | 4.0 | 11.8 | 13.2 | guide |  |
| 32 | Smoking Heart of the Mountain (11811) | 3.2 | 6.0 |  |  | 9.2 | 8.7 | 9.3 | 9.8 | 11.0 | guide |  |
| 36 | Ultra-Flash Shadow Reflector (18639) | 5.2 |  |  |  | 5.2 | 4.2 | 5.5 | 6.8 | 10.8 | unvalued: unmodelled use |  |
| 39 | Mark of Tyranny (13966) | 1.9 | 0.5 |  |  | 2.4 | 3.6 | 7.3 | 5.6 | 10.5 | guide |  |
| 40 | Heart of Wyrmthalak (22321) | 0.0 | 10.4 |  |  | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | guide |  |
| 43 | Stormpike Insignia Rank 3 (17901) | 1.9 |  |  |  | 1.9 | 3.0 | 6.8 | 5.1 | 9.9 | unvalued: unmodelled use |  |
| 44 | Stormpike Insignia Rank 4 (17902) | 1.9 |  |  |  | 1.9 | 3.0 | 6.8 | 5.1 | 9.9 | unvalued: unmodelled use |  |
| 45 | Stormpike Insignia Rank 5 (17903) | 1.9 |  |  |  | 1.9 | 3.0 | 6.8 | 5.1 | 9.9 | unvalued: unmodelled use |  |
| 47 | Darkmoon Card: Maelstrom (19289) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | guide |  |
| 50 | Highborne Research Tablet (260205) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | guide |  |
| 53 | Force of Will (11810) | 5.2 | 0.5 |  |  | 5.7 | 5.5 | 7.1 | 7.8 | 7.8 | guide |  |
| 55 | Adaptive Combat Assistant (272437) | 2.3 | -1.2 |  |  | 1.1 | 4.9 | 7.7 | 1.8 | 3.8 | guide |  |
| 60 | Hand of Justice (11815) | 3.0 | 2.3 |  |  | 5.3 | 5.4 | 5.2 | 5.4 | 5.4 | guide |  |
| 66 | Bolt's Charged Eyeball (280032) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | guide |  |
| 68 | Heart of the Scale (13164) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | guide |  |
| 74 | Mark of the Chosen (17774) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | guide |  |
| 79 | Heart of Noxxion (17744) | 2.4 |  |  |  | 2.4 | 2.0 | 2.4 | 2.4 | 2.1 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 88 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (61 of 925 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 11.8 | 98.5 |  |  | 110.3 | 109.4 | 111.9 | 112.0 | 112.9 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 59.0 |  |  |  | 59.0 | 55.2 | 68.6 | 70.1 | 81.3 | top, top two-hand, current |  |
| 3 | Premier Grand Marshal's Battle Hammer (272848) | 50.4 |  |  |  | 50.4 | 48.1 | 50.2 | 51.7 | 60.0 | top, top two-hand |  |
| 4 | Premier Grand Marshal's Glaive (272849) | 50.4 |  |  |  | 50.4 | 48.1 | 50.2 | 51.7 | 60.0 | top, top two-hand |  |
| 5 | Ancient Verdict (278991) | 48.3 |  |  |  | 48.3 | 46.8 | 52.4 | 53.3 | 59.4 | top, top two-hand |  |
| 6 | Sorlandris, Branch of a Thousand Shapes (278477) | 40.7 |  |  |  | 40.7 | 34.7 | 50.3 | 49.4 | 57.5 | top, top two-hand |  |
| 7 | Worldspine Maul (278427) | 48.7 |  |  |  | 48.7 | 46.5 | 48.3 | 49.9 | 57.3 | top, top two-hand |  |
| 8 | Drazhuul, Harvester of Empires (278678) | 44.7 |  |  |  | 44.7 | 46.0 | 29.3 | 46.9 | 53.5 | top, top two-hand |  |
| 9 | Strataspike (278614) | 37.1 |  |  |  | 37.1 | 29.5 | 44.2 | 45.5 | 52.7 | top, top two-hand |  |
| 10 | Ice Barbed Spear (19106) | 36.2 |  |  |  | 36.2 | 31.6 | 45.2 | 43.4 | 51.9 | top, top two-hand |  |
| 11 | Soulrip Staff (278229) | 43.7 |  |  |  | 43.7 | 39.3 | 40.4 | 44.8 | 50.8 | top, top two-hand |  |
| 12 | Beastslayer's Trident (279910) | 32.5 |  |  |  | 32.5 | 29.2 | 26.3 | 41.9 | 50.3 | top |  |
| 13 | Impervious Giant (11921) | 41.9 |  |  |  | 41.9 | 40.5 | 30.0 | 43.4 | 50.3 | top, top two-hand, guide |  |
| 14 | Unyielding Maul (18531) | 38.5 |  |  |  | 38.5 | 38.5 | 44.2 | 45.5 | 50.2 | top, top two-hand, guide |  |
| 15 | The Unstoppable Force (19323) | 43.6 |  |  |  | 43.6 | 40.5 | 40.2 | 44.2 | 48.9 | top, top two-hand, guide: unmodelled chance on hit |  |
| 16 | Ironbark Staff (20069) | 41.0 |  |  |  | 41.0 | 37.5 | 37.6 | 42.0 | 46.8 | top |  |
| 17 | Premier Grand Marshal's Stave (272850) | 34.3 |  |  |  | 34.3 | 29.0 | 33.6 | 34.4 | 46.7 | top |  |
| 18 | Tuskblade Halberd (280059) | 27.4 |  |  |  | 27.4 | 31.1 | 45.7 | 33.4 | 43.9 | top, top two-hand, guide |  |
| 19 | Thorium Poleaxe (250615) | 30.2 |  |  |  | 30.2 | 25.1 | 40.0 | 38.3 | 45.4 | top |  |
| 20 | Legionite Glaive (250619) | 33.6 |  |  |  | 33.6 | 31.7 | 29.3 | 39.6 | 44.7 | top |  |
| 21 | Abysswalker Greathammer (280206) | 36.0 | 2.1 |  |  | 38.1 | 37.5 | 39.2 | 39.2 | 44.5 | top |  |
| 23 | Bear Poking Stick (274419) | 28.2 |  |  |  | 28.2 | 23.4 | 37.7 | 36.0 | 42.7 | top |  |
| 24 | Hammer of Thundering Hooves (280018) | 37.2 |  |  |  | 37.2 | 35.5 | 35.9 | 38.0 | 42.1 | top |  |
| 25 | Gallowsbough (278664) | 36.2 |  |  |  | 36.2 | 32.0 | 33.0 | 37.3 | 41.5 | top |  |
| 26 | Headspike (10799) | 32.5 |  |  |  | 32.5 | 31.8 | 36.0 | 37.0 | 40.9 | top |  |
| 28 | Brutehammer of the Champion (15267, suffix 990575) | 30.7 |  |  |  | 30.7 | 29.9 | 33.9 | 34.7 | 38.9 | top |  |
| 37 | Greenhammer (279261) | 25.6 |  |  |  | 25.6 | 24.7 | 19.3 | 29.3 | 35.5 | top one-hand, guide |  |
| 53 | Stormwraith's Talon (278220) | 19.8 |  |  |  | 19.8 | 21.5 | 28.3 | 22.6 | 28.6 | top one-hand |  |
| 56 | Secare'alas, Edge of Shattering Skies (278461) | 20.8 | 0.9 |  |  | 21.8 | 22.9 | 9.2 | 23.2 | 27.5 | top one-hand |  |
| 57 | Flame Wrath (11809) | 19.8 | 3.3 |  |  | 23.1 | 22.6 | 24.0 | 23.8 | 27.4 | guide |  |
| 60 | Dream's Divide (279513) | 20.4 |  |  |  | 20.4 | 20.8 | 10.8 | 21.8 | 25.8 | top one-hand |  |
| 61 | Premier Grand Marshal's Dirk (272843) | 21.8 |  |  |  | 21.8 | 20.7 | 21.5 | 22.3 | 25.6 | top one-hand |  |
| 62 | Premier Grand Marshal's Right Hand Blade (272844) | 21.8 |  |  |  | 21.8 | 20.7 | 21.5 | 22.3 | 25.6 | top one-hand |  |
| 63 | Premier Grand Marshal's Punisher (272847) | 21.8 |  |  |  | 21.8 | 20.7 | 21.5 | 22.3 | 25.6 | top one-hand |  |
| 66 | Mastersmith's Hammer (18048) | 19.3 |  |  |  | 19.3 | 20.0 | 9.9 | 20.5 | 24.7 | top one-hand |  |
| 75 | Spire of the Stoneshaper (12532) | 17.6 |  |  |  | 17.6 | 16.2 | 18.0 | 18.5 | 21.8 | unvalued: unmodelled use |  |
| 77 | Scarlet Kris (5267) | 14.2 |  |  |  | 14.2 | 12.0 | 18.6 | 17.6 | 21.8 | top one-hand |  |
| 78 | Edge of Obsession (278670) | 13.2 |  |  |  | 13.2 | 10.3 | 18.8 | 17.7 | 21.8 | top one-hand |  |
| 79 | Bandalar's Grasp (278209) | 17.0 |  |  |  | 17.0 | 18.0 | 6.3 | 18.2 | 21.7 | top one-hand |  |
| 80 | Shadowblade (2163) | 13.8 | 2.4 |  |  | 16.2 | 16.3 | 8.0 | 18.6 | 21.6 | top one-hand |  |
| 84 | Tunnelweb Pincer (280085) | 14.9 |  |  |  | 14.9 | 12.8 | 17.2 | 17.3 | 20.7 | top one-hand |  |
| 85 | Sageclaw (20070) | 17.8 |  |  |  | 17.8 | 16.3 | 16.3 | 18.1 | 20.6 | top one-hand |  |
| 86 | Premier Grand Marshal's Mageblade (272856) | 17.1 |  |  |  | 17.1 | 15.5 | 16.4 | 17.7 | 20.4 | top one-hand |  |
| 90 | Sentinel's Blade (19546) | 11.8 |  |  |  | 11.8 | 9.1 | 17.0 | 15.9 | 19.6 | top one-hand |  |
| 91 | Bagh Nakh (250618) | 11.8 |  |  |  | 11.8 | 9.1 | 17.0 | 15.9 | 19.6 | top one-hand |  |
| 143 | Fist of Stone (17733) | 9.2 |  |  |  | 9.2 | 8.9 | 9.9 | 9.6 | 12.0 | unvalued: unmodelled chance on hit |  |
| 156 | Enchanted Azsharite Felbane Staff (10698) | 9.9 |  |  |  | 9.9 | 10.0 | 9.7 | 10.1 | 10.0 | unvalued: unmodelled use |  |
| 168 | Hammer of the Titans (12796) | 8.3 |  |  |  | 8.3 | 8.4 | 8.1 | 8.5 | 8.4 | unvalued: unmodelled chance on hit |  |
| 198 | Enchanted Azsharite Felbane Dagger (10697) | 4.5 |  |  |  | 4.5 | 4.5 | 4.3 | 4.6 | 4.5 | unvalued: unmodelled use |  |
| 204 | Fist of the Damned (10804) | 2.6 |  |  |  | 2.6 | 2.5 | 3.3 | 3.7 | 3.7 | unvalued: unmodelled chance on hit |  |
| 214 | Fist of Stone (17943) | 1.9 |  |  |  | 1.9 | 2.1 | 2.1 | 2.0 | 2.3 | unvalued: unmodelled chance on hit |  |
| 236 | Eskhandar's Right Claw (18203) | 0.0 | -3.8 |  | 4.0 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | set partner |  |
| 237 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 238 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 240 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 242 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 245 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 249 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (39 of 728 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Bear (15941, suffix 1209) | 15.3 |  |  |  | 15.3 | 15.1 | 15.8 | 15.8 | 18.2 | top |  |
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 15.6 |  |  |  | 15.6 | 13.2 | 20.5 | 19.3 | 23.9 | top |  |
| 2 | Master's Rod of the Bear (15942, suffix 1209) | 15.3 |  |  |  | 15.3 | 15.1 | 15.8 | 15.8 | 18.2 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 15.6 |  |  |  | 15.6 | 13.2 | 20.5 | 19.3 | 23.9 | top |  |
| 3 | Eternal Rod of the Bear (15989, suffix 1209) | 15.3 |  |  |  | 15.3 | 15.1 | 15.8 | 15.8 | 18.2 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 15.6 |  |  |  | 15.6 | 13.2 | 20.5 | 19.3 | 23.9 | top |  |
| 4 | Tome of Knowledge (13385) | 16.2 |  |  |  | 16.2 | 14.1 | 19.2 | 19.1 | 21.9 | top |  |
| 5 | Elegant Scepter of the Bear (15940, suffix 1206) | 13.9 |  |  |  | 13.9 | 13.7 | 14.4 | 14.4 | 16.5 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 14.2 |  |  |  | 14.2 | 12.0 | 18.6 | 17.6 | 21.8 | top |  |
| 6 | Bonecaster's Star of the Bear (15986, suffix 1206) | 13.9 |  |  |  | 13.9 | 13.7 | 14.4 | 14.4 | 16.5 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 14.2 |  |  |  | 14.2 | 12.0 | 18.6 | 17.6 | 21.8 | top |  |
| 7 | Astral Orb of the Bear (15987, suffix 1206) | 13.9 |  |  |  | 13.9 | 13.7 | 14.4 | 14.4 | 16.5 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 14.2 |  |  |  | 14.2 | 12.0 | 18.6 | 17.6 | 21.8 | top |  |
| 8 | Resplendent Orb of the Bear (15988, suffix 1206) | 13.9 |  |  |  | 13.9 | 13.7 | 14.4 | 14.4 | 16.5 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 14.2 |  |  |  | 14.2 | 12.0 | 18.6 | 17.6 | 21.8 | top |  |
| 9 | Premier Grand Marshal's Tome of Power (278158) | 16.5 |  |  |  | 16.5 | 15.4 | 17.1 | 17.3 | 20.7 | top |  |
| 10 | Abjurer's Crystal of the Bear (9944, suffix 1203) | 12.5 |  |  |  | 12.5 | 12.3 | 13.0 | 12.9 | 14.9 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 12.8 |  |  |  | 12.8 | 10.8 | 16.7 | 15.8 | 19.6 | top |  |
| 11 | Duskwoven Branch of the Bear (15936, suffix 1203) | 12.5 |  |  |  | 12.5 | 12.3 | 13.0 | 12.9 | 14.9 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 12.8 |  |  |  | 12.8 | 10.8 | 16.7 | 15.8 | 19.6 | top |  |
| 12 | Mystical Orb of the Bear (15938, suffix 1203) | 12.5 |  |  |  | 12.5 | 12.3 | 13.0 | 12.9 | 14.9 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 12.8 |  |  |  | 12.8 | 10.8 | 16.7 | 15.8 | 19.6 | top |  |
| 13 | Councillor's Scepter of the Bear (15939, suffix 1203) | 12.5 |  |  |  | 12.5 | 12.3 | 13.0 | 12.9 | 14.9 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 12.8 |  |  |  | 12.8 | 10.8 | 16.7 | 15.8 | 19.6 | top |  |
| 14 | Opulent Scepter of the Bear (15984, suffix 1203) | 12.5 |  |  |  | 12.5 | 12.3 | 13.0 | 12.9 | 14.9 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 12.8 |  |  |  | 12.8 | 10.8 | 16.7 | 15.8 | 19.6 | top |  |
| 15 | Arachnidian Branch of the Bear (15985, suffix 1203) | 12.5 |  |  |  | 12.5 | 12.3 | 13.0 | 12.9 | 14.9 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 12.8 |  |  |  | 12.8 | 10.8 | 16.7 | 15.8 | 19.6 | top |  |
| 16 | Skull of Burning Shadows (13524) | 13.5 |  |  |  | 13.5 | 14.0 | 3.6 | 15.1 | 19.2 | top |  |
| 17 | Insurgent's Manifesto (271932) | 14.6 |  |  |  | 14.6 | 13.8 | 15.3 | 15.2 | 18.5 | top |  |
| 18 | Gossamer Rod of the Monkey (7557, suffix 605) | 11.4 |  |  |  | 11.4 | 9.6 | 14.9 | 14.1 | 17.4 | top |  |
| 19 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 11.4 |  |  |  | 11.4 | 9.6 | 14.9 | 14.1 | 17.4 | top |  |
| 20 | Gaea's Scepter of the Monkey (15983, suffix 605) | 11.4 |  |  |  | 11.4 | 9.6 | 14.9 | 14.1 | 17.4 | top |  |
| 21 | Scepter of Interminable Focus (22329) | 15.5 |  |  |  | 15.5 | 14.3 | 8.0 | 16.0 | 17.1 | top |  |
| 22 | Despair's End (278405) | 13.2 |  |  |  | 13.2 | 12.2 | 13.5 | 13.9 | 16.4 | top |  |
| 23 | Insurgent's Manifesto (271933) | 12.0 |  |  |  | 12.0 | 11.3 | 12.6 | 12.6 | 15.3 | top |  |
| 30 | Furbolg Medicine Pouch (16768) | 8.4 |  |  |  | 8.4 | 8.1 | 9.0 | 8.7 | 10.9 | unvalued: unmodelled use |  |
| 67 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 75 | Lapidis Tankard of Tidesippe (4696) | -8.5 |  |  |  | -8.5 | -5.9 | -14.4 | -13.0 | -16.3 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 9.5 |  |  | 9.5 | 9.5 | 9.5 | 9.5 | 9.5 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | 0.5 | 0.5 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

