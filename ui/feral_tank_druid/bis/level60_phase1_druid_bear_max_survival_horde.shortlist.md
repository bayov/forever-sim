# Shortlist: druid_bear_max_survival

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1c7b7cd7be98a9a1cab3`, in 7m51s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.8% (below 8% hit), Defense 414.0 (below 440 Defense).

Final set: hit 5.8% (below 8% hit), Defense 422.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 8.6850, Crit 6.3954, Dodge 6.2655, MeleeHaste 3.9094, Expertise 2.8198, Defense 1.7213
- below 8% hit: Hit 21.0247, Expertise 20.5498, Dodge 12.2223, Crit 11.0389, MeleeHaste 3.9552, Defense 1.5725
- above 8% hit: Dodge 11.7318, Crit 4.8906, Expertise 4.5326, MeleeHaste 3.9800, Defense 2.4471, Agility 1.5285
- below 440 Defense: Hit 12.5383, Expertise 10.7855, Dodge 5.6835, Crit 5.3588, MeleeHaste 2.8863, Defense 2.2097
- above 440 Defense: Hit 10.4211, Crit 9.0778, Expertise 8.0155, Dodge 7.6894, MeleeHaste 2.8257, Defense 1.0566

## head (39 of 1259 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 103.8 |  |  |  | 103.8 | 130.5 | 112.0 | 115.0 | 105.1 | top |  |
| 2 | Grovekeeper Headdress (280986) | 97.8 |  |  | 13.7 | 111.5 | 116.5 | 127.5 | 118.7 | 107.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Hood of Fractured Halls (278972) | 103.8 |  |  |  | 103.8 | 125.9 | 100.0 | 115.3 | 98.6 | top |  |
| 4 | Mask of the Dreadmother (278936) | 105.3 |  |  |  | 105.3 | 104.1 | 120.5 | 115.1 | 94.5 | top |  |
| 5 | Roostkeeper's Visage (278273) | 101.5 |  |  |  | 101.5 | 115.9 | 113.8 | 117.2 | 101.1 | top |  |
| 6 | Mask of Festering Madness (278237) | 97.9 |  |  |  | 97.9 | 114.0 | 101.2 | 109.3 | 89.7 | top |  |
| 7 | Premier Warlord's Dragonhide Helmet (272515) | 94.0 |  |  | 8.9 | 102.8 | 102.3 | 109.9 | 107.7 | 101.7 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Feralheart Faceguard (226801) | 92.7 |  |  | 3.7 | 96.4 | 95.6 | 106.2 | 102.9 | 91.1 | top, guide |  |
| 9 | Outlaw's Collar (279253) | 95.4 |  |  |  | 95.4 | 101.1 | 104.5 | 100.6 | 93.0 | top, guide |  |
| 10 | Mask of the Unforgiven (13404) | 74.2 |  |  |  | 74.2 | 101.5 | 63.2 | 84.7 | 77.1 | top, guide |  |
| 11 | Warbear Helm (252485) | 88.6 |  |  |  | 88.6 | 88.7 | 97.2 | 94.1 | 85.1 | top, guide |  |
| 12 | Grovekeeper Antlers (280992) | 88.0 |  |  | 1.5 | 89.5 | 90.4 | 96.7 | 94.5 | 83.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Feralheart Cap (226792) | 82.6 |  |  | 3.7 | 86.3 | 91.6 | 92.1 | 89.6 | 82.5 | top |  |
| 14 | Starsong Circlet (278457) | 72.6 |  |  |  | 72.6 | 91.9 | 61.5 | 81.0 | 75.6 | top |  |
| 15 | Grovekeeper Cowl (280998) | 69.4 |  |  | 11.0 | 80.5 | 90.8 | 74.8 | 86.7 | 83.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Cap (16707) | 74.4 |  |  | 5.0 | 79.4 | 79.1 | 89.1 | 84.9 | 72.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Shapeshifter's Helm (270117) | 70.7 |  |  |  | 70.7 | 69.2 | 83.8 | 78.6 | 58.7 | top |  |
| 18 | Premier Warlord's Wyrmhide Helmet (273406) | 70.6 |  |  | 8.9 | 79.5 | 76.8 | 82.9 | 82.8 | 81.8 | top |  |
| 19 | Ghostshroud (11925) | 73.4 |  |  |  | 73.4 | 74.5 | 82.6 | 78.8 | 66.6 | top |  |
| 20 | Eye of Rend (12587) | 68.9 |  |  |  | 68.9 | 82.0 | 64.1 | 70.4 | 74.6 | top |  |
| 21 | Tattered Leather Hood (18698) | 70.3 |  |  |  | 70.3 | 81.3 | 69.3 | 78.2 | 69.7 | top, guide |  |
| 22 | Bone Ring Helm (14539) | 73.5 |  |  |  | 73.5 | 71.6 | 81.1 | 78.9 | 70.7 | top, guide |  |
| 23 | Premier Dragonhide Helm (272471) | 70.5 |  |  | 5.3 | 75.8 | 75.5 | 80.8 | 79.2 | 74.5 | top |  |
| 24 | Premier Warlord's Kodohide Helmet (273414) | 67.8 |  |  | 8.9 | 76.7 | 74.1 | 79.8 | 79.6 | 78.7 | top |  |
| 25 | Helm of Fire (8348) | 53.6 | 18.5 |  |  | 72.0 | 71.7 | 79.6 | 76.1 | 65.4 | top |  |
| 26 | Scarlet Executioner's Guise (284086) | 57.8 |  |  |  | 57.8 | 77.9 | 45.9 | 63.0 | 59.4 | top |  |
| 32 | Defias Enforcer's Mask (287019) | 55.3 |  |  |  | 55.3 | 72.9 | 58.7 | 64.8 | 61.8 | guide: set not in the sim |  |
| 44 | Stormrage Cover (16900) | 61.7 |  |  |  | 61.7 | 60.9 | 63.0 | 63.6 | 61.6 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Feralheart Headdress (226786) | 53.8 |  |  | 3.7 | 57.4 | 60.4 | 56.9 | 57.5 | 60.2 | set partner |  |
| 49 | Grovekeeper Cover (280977) | 58.0 |  |  |  | 58.0 | 56.1 | 59.5 | 60.0 | 58.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 51 | Feralheart Cowl (226773) | 52.9 |  |  | 3.7 | 56.6 | 59.6 | 55.9 | 56.6 | 59.3 | set partner |  |
| 54 | Premier Kodohide Headguard (272641) | 53.1 |  |  | 3.0 | 56.1 | 54.1 | 58.4 | 58.2 | 57.6 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 64 | Wildheart Cowl (16720) | 43.8 |  |  | 5.0 | 48.8 | 47.9 | 49.0 | 49.3 | 48.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Mask (16698) | 29.6 |  |  | 3.7 | 33.3 | 31.9 | 34.3 | 34.5 | 33.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Crown (16693) | 27.9 |  |  | 3.7 | 31.5 | 30.2 | 32.3 | 32.6 | 31.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | The Postmaster's Band (13390) | 25.0 |  |  | 4.4 | 29.4 | 28.3 | 29.9 | 30.2 | 29.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 108 | Magister's Crown (16686) | 25.4 |  |  | 3.7 | 29.1 | 28.0 | 29.5 | 29.9 | 28.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Twilight Cultist Cowl (20408) | 13.7 |  |  |  | 13.7 | 13.4 | 13.4 | 13.5 | 13.4 | unvalued: set not in the sim |  |
| 141 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 32.5 |  |  |  | 32.5 | 57.2 | 37.2 | 41.9 | 38.6 | top |  |
| 2 | Hunter's Trophy (278980) | 37.2 |  |  |  | 37.2 | 56.9 | 31.4 | 46.8 | 36.0 | top, current | yes |
| 3 | Gorget of Remorse (278475) | 29.9 |  |  |  | 29.9 | 56.6 | 29.5 | 41.9 | 37.7 | top |  |
| 4 | Great Bear's Mark (278323) | 32.7 |  |  |  | 32.7 | 50.1 | 39.7 | 44.6 | 36.0 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 30.1 |  |  |  | 30.1 | 46.9 | 24.9 | 35.0 | 32.3 | top |  |
| 6 | Skywarden Pendant (278298) | 31.8 |  |  |  | 31.8 | 46.7 | 29.6 | 38.3 | 30.1 | top |  |
| 7 | Oath of Elune (278538) | 35.6 |  |  |  | 35.6 | 40.7 | 46.6 | 39.2 | 35.3 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 36.2 |  |  |  | 36.2 | 37.4 | 44.9 | 40.9 | 29.1 | top, guide |  |
| 9 | Horn of Ve'han (275736) | 28.8 |  |  |  | 28.8 | 43.6 | 23.9 | 37.2 | 28.7 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 28.9 |  |  |  | 28.9 | 28.5 | 40.1 | 35.3 | 18.0 | top, guide |  |
| 11 | Talisman of Evasion (13177) | 25.6 |  |  |  | 25.6 | 31.0 | 38.6 | 29.5 | 19.7 | top, guide |  |
| 12 | Beads of Ogre Might (22150) | 21.2 |  |  |  | 21.2 | 34.3 | 14.5 | 25.7 | 23.6 | top, guide |  |
| 13 | Star of Mystaria (12103) | 17.8 |  |  |  | 17.8 | 33.3 | 8.8 | 23.4 | 20.4 | top |  |
| 14 | Scout's Medallion (19534) | 25.8 |  |  |  | 25.8 | 25.9 | 32.9 | 29.7 | 20.5 | top |  |
| 15 | Pendant of Celerity (22340) | 19.9 |  |  |  | 19.9 | 32.7 | 16.6 | 25.8 | 17.5 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 20.2 |  |  |  | 20.2 | 31.9 | 14.3 | 25.3 | 23.2 | top |  |
| 17 | Medallion of Grand Marshal Morris (13091) | 23.4 |  |  |  | 23.4 | 21.6 | 31.5 | 29.0 | 17.5 | top, guide |  |
| 18 | Artifact Seeker's Pendant (277202) | 26.8 |  |  |  | 26.8 | 27.2 | 31.5 | 29.7 | 24.7 | top |  |
| 19 | Riptide Pendant (278933) | 25.3 |  |  |  | 25.3 | 31.1 | 24.8 | 25.2 | 28.8 | top |  |
| 20 | Eskhandar's Collar (18205) | 22.8 |  |  | 2.3 | 25.2 | 30.2 | 25.0 | 25.3 | 29.0 | top |  |
| 21 | Sentimental Locket (276740) | 15.6 |  |  |  | 15.6 | 29.9 | 8.3 | 19.9 | 17.4 | top |  |
| 22 | Verek's Collar (11755) | 21.2 |  |  |  | 21.2 | 26.9 | 29.6 | 22.7 | 21.2 | top |  |
| 23 | Woven Ivy Necklace (19159) | 22.6 |  |  |  | 22.6 | 23.0 | 27.2 | 25.3 | 19.7 | top |  |
| 24 | Mark of Captivity (287024) | 22.3 |  |  |  | 22.3 | 21.7 | 27.1 | 25.8 | 20.0 | top |  |
| 25 | Nacreous Shell Necklace (22403) | 15.2 |  |  |  | 15.2 | 27.1 | 8.5 | 19.7 | 17.3 | top |  |
| 26 | Prismatic Pendant of the Beast (12048, suffix 990309) | 21.5 |  |  |  | 21.5 | 21.7 | 25.6 | 24.0 | 19.7 | top |  |
| 26 | Prismatic Pendant of the Monkey (12048, suffix 612) | 21.3 |  |  |  | 21.3 | 21.2 | 26.8 | 24.4 | 17.6 | top |  |
| 27 | Whisperchain Amulet (278453) | 21.0 |  |  |  | 21.0 | 26.5 | 21.2 | 21.8 | 25.1 | top |  |
| 28 | Scout's Medallion (19535) | 20.6 |  |  |  | 20.6 | 20.7 | 26.4 | 23.8 | 16.4 | top |  |
| 29 | Sunprism Pendant (20649) | 19.7 |  |  |  | 19.7 | 19.9 | 25.3 | 22.8 | 15.4 | top |  |
| 30 | Vermilion Necklace of the Monkey (12027, suffix 611) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top |  |
| 31 | Granite Necklace of the Monkey (12036, suffix 611) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top |  |
| 32 | Conqueror's Medallion (12059) | 21.3 |  |  |  | 21.3 | 21.9 | 24.5 | 23.3 | 20.1 | top |  |
| 42 | Shockseed Amulet (278546) | 18.4 |  |  |  | 18.4 | 21.8 | 18.8 | 18.6 | 21.8 | top |  |
| 76 | Lei of Lilies (1315) | 8.9 |  |  |  | 8.9 | 8.3 | 10.0 | 9.8 | 9.7 | unvalued: unmodelled use |  |

## shoulder (40 of 1120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 92.5 |  |  | 13.7 | 106.2 | 105.2 | 118.6 | 114.7 | 98.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 91.2 |  |  |  | 91.2 | 89.3 | 105.7 | 100.6 | 80.8 | top |  |
| 3 | Doomwarden Spaulders (278987) | 85.1 |  |  |  | 85.1 | 104.9 | 95.6 | 100.9 | 86.8 | top |  |
| 4 | Grovekeeper Spaulders (273898) | 79.3 |  |  | 13.7 | 93.0 | 92.1 | 103.2 | 100.1 | 86.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Defiler's Leather Shoulders (20194) | 81.1 |  |  | 3.6 | 84.7 | 85.0 | 93.0 | 89.4 | 77.9 | top, guide |  |
| 6 | Premier General's Dragonhide Epaulets (272516) | 77.6 |  |  | 8.9 | 86.5 | 85.7 | 92.1 | 90.4 | 84.8 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 7 | Darkspear Pauldrons (272105) | 79.5 |  |  |  | 79.5 | 84.0 | 89.7 | 84.6 | 71.4 | top, guide |  |
| 8 | Spaulders of Lost Paths (278421) | 76.5 |  |  |  | 76.5 | 88.3 | 77.6 | 85.5 | 71.7 | top |  |
| 9 | Twin Fang Mantle (278660) | 79.4 |  |  |  | 79.4 | 86.3 | 82.1 | 85.1 | 74.6 | top |  |
| 10 | Feralheart Pauldrons (226798) | 72.8 |  |  | 3.7 | 76.4 | 75.6 | 84.6 | 81.8 | 70.7 | top, guide |  |
| 11 | Grovekeeper Mantle (280993) | 75.8 |  |  | 1.5 | 77.3 | 77.7 | 82.7 | 81.3 | 73.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Defiler's Lizardhide Shoulders (20175) | 74.8 |  |  | 2.2 | 77.0 | 76.9 | 82.7 | 80.5 | 72.2 | top |  |
| 13 | Auroral Epaulets (278607) | 50.7 |  |  |  | 50.7 | 75.9 | 34.4 | 58.4 | 53.3 | top |  |
| 14 | Shadowcraft Spaulders (16708) | 62.0 |  |  | 5.0 | 67.1 | 69.4 | 75.0 | 72.7 | 58.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Truestrike Shoulders (12927) | 56.2 |  |  |  | 56.2 | 74.7 | 45.6 | 62.5 | 59.1 | top, guide |  |
| 16 | Premier General's Wyrmhide Epaulets (273407) | 63.3 |  |  | 8.9 | 72.2 | 69.8 | 74.6 | 74.5 | 73.8 | top |  |
| 17 | Wyrmtongue Shoulders (13358) | 63.4 |  |  |  | 63.4 | 63.3 | 73.3 | 68.5 | 54.2 | top |  |
| 18 | Golden Mantle of the Dawn (19058) | 65.8 |  |  |  | 65.8 | 66.0 | 71.8 | 69.5 | 62.4 | top |  |
| 19 | Grovekeeper Mantle (273890) | 65.3 |  |  | 1.5 | 66.9 | 67.2 | 71.3 | 70.2 | 64.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 20 | Premier General's Kodohide Epaulets (273415) | 59.5 |  |  | 8.9 | 68.4 | 66.2 | 70.9 | 70.8 | 70.1 | top |  |
| 21 | Deepburn Mantle (278946) | 47.2 |  |  |  | 47.2 | 69.5 | 35.5 | 52.8 | 53.2 | top |  |
| 22 | Spaulders of the Unseen (13116) | 59.1 |  |  |  | 59.1 | 59.0 | 68.2 | 63.8 | 49.9 | top |  |
| 23 | Death's Clutch (14503) | 60.1 |  |  |  | 60.1 | 67.6 | 60.0 | 64.9 | 56.8 | top |  |
| 24 | Feralheart Epaulets (226790) | 60.0 |  |  | 3.7 | 63.7 | 66.2 | 67.4 | 65.8 | 60.8 | top |  |
| 25 | Premier Dragonhide Spaulders (272469) | 57.0 |  |  | 5.3 | 62.2 | 61.8 | 65.9 | 64.8 | 61.3 | top |  |
| 27 | Grovekeeper Shoulderpads (280999) | 50.9 |  |  | 11.0 | 61.9 | 59.5 | 63.6 | 63.4 | 61.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 28 | Feralheart Spaulders (226778) | 48.4 |  |  | 3.7 | 52.1 | 63.2 | 45.2 | 56.6 | 53.8 | set partner |  |
| 30 | Stormshroud Shoulders (15058) | 50.6 |  |  | 2.0 | 52.6 | 62.1 | 57.5 | 51.8 | 57.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 31 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 54.8 |  |  |  | 54.8 | 54.0 | 61.0 | 58.3 | 50.0 | guide |  |
| 37 | Grovekeeper Shoulderpads (273886) | 44.8 |  |  | 11.0 | 55.8 | 53.5 | 57.3 | 57.1 | 55.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 51 | Grovekeeper Pauldrons (280976) | 50.0 |  |  |  | 50.0 | 48.5 | 51.1 | 51.5 | 50.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Premier Kodohide Shoulders (272642) | 45.6 |  |  | 3.0 | 48.6 | 46.9 | 50.2 | 50.1 | 49.6 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 56 | Defias Enforcer's Shoulderpads (276741) | 47.0 |  |  |  | 47.0 | 49.5 | 47.2 | 47.4 | 49.0 | unvalued: set not in the sim |  |
| 64 | Grovekeeper Pauldrons (273894) | 43.9 |  |  |  | 43.9 | 42.5 | 44.8 | 45.2 | 44.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 65 | Feralheart Mantle (226785) | 40.6 |  |  | 3.7 | 44.3 | 42.9 | 44.9 | 45.1 | 44.3 | set partner |  |
| 69 | Wildheart Spaulders (16718) | 36.2 |  |  | 5.0 | 41.3 | 40.0 | 41.5 | 41.8 | 40.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mantle (16701) | 26.9 |  |  | 3.7 | 30.6 | 29.4 | 31.6 | 31.7 | 31.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Mantle (16689) | 20.1 |  |  | 3.7 | 23.7 | 22.9 | 23.8 | 24.1 | 23.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Mantle (16695) | 18.2 |  |  | 3.7 | 21.9 | 21.1 | 21.8 | 22.1 | 21.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Twilight Cultist Mantle (20406) | 12.6 |  |  |  | 12.6 | 12.3 | 12.3 | 12.4 | 12.3 | unvalued: set not in the sim |  |

## back (31 of 1479 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 43.1 |  |  |  | 43.1 | 70.6 | 51.7 | 60.0 | 47.3 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 51.3 |  |  |  | 51.3 | 67.3 | 49.8 | 60.7 | 46.8 | top, guide |  |
| 3 | Cloak of the Unerring (278412) | 48.4 |  |  |  | 48.4 | 61.7 | 44.8 | 54.6 | 48.0 | top |  |
| 4 | Regent's Veil (278550) | 49.6 |  |  |  | 49.6 | 60.8 | 47.2 | 57.3 | 50.4 | top |  |
| 5 | Eskhandar's Pelt (18204) | 39.0 |  |  | 2.3 | 41.4 | 58.3 | 33.3 | 45.0 | 46.5 | top |  |
| 6 | Shifting Cloak (18511) | 42.9 |  |  |  | 42.9 | 49.0 | 55.9 | 46.3 | 37.8 | top |  |
| 7 | Phantom Commander Cloak (278259) | 39.8 |  |  |  | 39.8 | 40.9 | 48.8 | 44.2 | 29.9 | top |  |
| 8 | Stalwart Cloak (272415) | 35.3 |  |  |  | 35.3 | 46.5 | 29.1 | 40.3 | 38.0 | top, guide |  |
| 9 | Howler's Furs (272414) | 33.1 |  |  |  | 33.1 | 46.1 | 26.3 | 37.6 | 35.3 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 40.8 |  |  |  | 40.8 | 41.4 | 46.1 | 44.0 | 36.6 | top |  |
| 11 | Shadow Prowler's Cloak (22269) | 35.8 |  |  |  | 35.8 | 35.8 | 43.0 | 39.7 | 29.7 | top |  |
| 12 | Astral Veil (278539) | 30.1 |  |  |  | 30.1 | 42.9 | 22.7 | 35.2 | 32.3 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 37.7 |  |  |  | 37.7 | 37.7 | 42.2 | 40.5 | 35.4 | top, guide |  |
| 14 | Drape of the Black Thorn (278215) | 37.0 |  |  |  | 37.0 | 42.0 | 36.8 | 37.2 | 40.8 | top |  |
| 15 | Redoubt Cloak (18495) | 35.1 |  |  |  | 35.1 | 33.2 | 41.7 | 39.9 | 31.7 | top, guide |  |
| 16 | Predator's Shroud (287044) | 34.8 |  |  |  | 34.8 | 34.8 | 39.8 | 37.8 | 32.1 | top |  |
| 17 | Deathguard's Cloak (20068) | 35.2 |  |  |  | 35.2 | 36.1 | 38.1 | 37.0 | 33.8 | top |  |
| 18 | Decayer's Drape (278270) | 27.4 |  |  |  | 27.4 | 38.1 | 21.4 | 31.8 | 28.8 | top |  |
| 19 | Cape of the Black Baron (13340) | 31.9 |  |  |  | 31.9 | 33.2 | 37.7 | 34.7 | 25.4 | top |  |
| 20 | The Emperor's New Cape (11930) | 32.5 |  |  |  | 32.5 | 31.9 | 37.4 | 35.6 | 30.5 | top |  |
| 21 | Pale Moon Cloak (18734) | 31.2 |  |  |  | 31.2 | 36.5 | 30.3 | 33.9 | 32.7 | top |  |
| 22 | Blisterbane Wrap (12552) | 29.9 |  |  |  | 29.9 | 31.0 | 36.2 | 33.3 | 23.8 | top |  |
| 23 | Fel Cape (279269) | 31.4 |  |  |  | 31.4 | 35.1 | 31.6 | 31.8 | 35.4 | top |  |
| 24 | Drape of the Black March (278917) | 28.8 |  |  |  | 28.8 | 35.1 | 27.2 | 27.9 | 33.2 | top |  |
| 25 | Chromatic Cloak (18509) | 29.4 |  |  |  | 29.4 | 35.1 | 29.1 | 29.8 | 33.0 | top |  |
| 26 | Premier Sergeant's Cloak (272578) | 30.5 |  |  |  | 30.5 | 30.8 | 34.2 | 32.7 | 27.3 | top |  |
| 27 | Premier Sergeant's Cloak (272698) | 30.5 |  |  |  | 30.5 | 30.8 | 34.2 | 32.7 | 27.3 | top |  |
| 28 | Bloodmoon Cloak (12967) | 30.2 |  |  |  | 30.2 | 28.6 | 34.0 | 33.2 | 29.5 | top |  |
| 29 | Master's Cloak of the Monkey (10249, suffix 611) | 28.6 |  |  |  | 28.6 | 28.3 | 33.6 | 31.4 | 25.2 | top |  |
| 42 | Phantasmal Cloak (18689) | 30.1 |  |  |  | 30.1 | 30.3 | 30.9 | 30.9 | 30.7 | top |  |
| 52 | Cloak of Warding (18413) | 27.0 |  |  |  | 27.0 | 25.6 | 30.2 | 29.2 | 23.2 | guide |  |

## chest (36 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 107.7 |  |  |  | 107.7 | 152.5 | 109.3 | 131.1 | 100.1 | top |  |
| 2 | Grovekeeper Armor (280988) | 113.0 |  |  | 13.7 | 126.7 | 125.7 | 140.1 | 135.9 | 117.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Dreambound Husk (278429) | 120.1 |  |  |  | 120.1 | 120.0 | 135.2 | 129.8 | 107.4 | top |  |
| 4 | Tunic of the Restless (278449) | 112.5 |  |  |  | 112.5 | 129.5 | 117.1 | 125.6 | 103.0 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 108.2 |  |  |  | 108.2 | 128.8 | 106.4 | 114.8 | 106.7 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 110.3 |  |  |  | 110.3 | 123.7 | 115.9 | 121.3 | 100.9 | top |  |
| 7 | Feralheart Armor (226804) | 104.9 |  |  | 3.7 | 108.5 | 107.4 | 119.2 | 115.5 | 101.8 | top, guide |  |
| 8 | Grovekeeper Leathers (280994) | 105.8 |  |  | 1.5 | 107.3 | 108.1 | 117.5 | 113.8 | 98.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Dawn Armor (252483) | 97.3 |  |  |  | 97.3 | 114.9 | 102.5 | 106.9 | 85.4 | top |  |
| 10 | Premier Warlord's Dragonhide Hauberk (272514) | 95.0 |  |  | 8.9 | 103.9 | 107.3 | 105.6 | 105.9 | 109.1 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 11 | Grovekeeper Vest (281000) | 79.7 |  |  | 11.0 | 90.7 | 104.7 | 82.5 | 97.8 | 93.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Shadowcraft Tunic (16721) | 85.9 |  |  | 5.0 | 91.0 | 100.4 | 96.3 | 99.9 | 81.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Songbird Blouse (13378) | 86.9 |  |  |  | 86.9 | 85.8 | 97.7 | 93.9 | 79.3 | top, guide |  |
| 14 | Premier Warlord's Wyrmhide Hauberk (273405) | 84.1 |  |  | 8.9 | 92.9 | 95.2 | 94.2 | 94.7 | 97.7 | top |  |
| 15 | Feralheart Tunic (226795) | 88.4 |  |  | 3.7 | 92.1 | 97.0 | 97.4 | 95.0 | 88.6 | top |  |
| 16 | Timbermaw Tunic (252484) | 86.7 |  |  |  | 86.7 | 94.4 | 91.4 | 88.6 | 80.7 | top, guide |  |
| 17 | Ghansurok Hide Tunic (275708) | 78.7 |  |  |  | 78.7 | 78.8 | 89.8 | 85.3 | 68.3 | top |  |
| 18 | Premier Warlord's Kodohide Hauberk (273413) | 77.1 |  |  | 8.9 | 86.0 | 83.2 | 88.9 | 88.8 | 87.9 | top |  |
| 19 | Defias Enforcer's Chest (287020) | 76.6 |  |  |  | 76.6 | 77.6 | 86.0 | 81.6 | 67.7 | top, unvalued: set not in the sim |  |
| 20 | Hyena Hide Jerkin (18478) | 73.9 |  |  |  | 73.9 | 72.1 | 85.9 | 81.1 | 63.5 | top |  |
| 21 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 74.0 |  |  |  | 74.0 | 73.2 | 83.2 | 79.2 | 67.2 | top |  |
| 29 | Premier Dragonhide Breastplate (272472) | 69.7 |  |  | 5.3 | 74.9 | 76.3 | 76.3 | 76.4 | 77.7 | top |  |
| 31 | Tombstone Breastplate (13944) | 68.3 |  |  |  | 68.3 | 77.4 | 65.8 | 66.8 | 73.9 | top |  |
| 32 | Demonhide Harness (278608) | 73.9 |  |  |  | 73.9 | 76.3 | 74.0 | 74.4 | 77.2 | top |  |
| 35 | Cadaverous Armor (14637) | 65.1 |  |  | 5.3 | 70.4 | 74.8 | 73.4 | 70.5 | 71.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Grovekeeper Chestguard (280974) | 69.4 |  |  |  | 69.4 | 67.3 | 70.9 | 71.6 | 69.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Stormshroud Armor (15056) | 54.4 |  |  | 2.0 | 56.4 | 71.0 | 58.2 | 53.3 | 62.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Feralheart Embrace (226783) | 62.2 |  |  | 3.7 | 65.9 | 63.6 | 66.5 | 66.8 | 65.7 | set partner |  |
| 53 | Premier Kodohide Chestpiece (272626) | 60.1 |  |  | 3.0 | 63.0 | 60.9 | 65.2 | 65.1 | 64.4 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 58 | Feralheart Vest (226776) | 56.8 |  |  | 3.7 | 60.4 | 57.4 | 62.2 | 61.5 | 59.6 | set partner |  |
| 63 | Wildheart Vest (16706) | 50.5 |  |  | 5.0 | 55.5 | 53.8 | 56.0 | 56.2 | 55.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Dreadmist Robe (16700) | 38.3 |  |  | 3.7 | 42.0 | 39.7 | 44.0 | 43.6 | 42.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | The Postmaster's Tunic (13388) | 31.2 |  |  | 4.4 | 35.6 | 34.3 | 36.4 | 36.6 | 35.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 125 | Devout Robe (16690) | 31.8 |  |  | 3.7 | 35.4 | 34.0 | 36.2 | 36.4 | 35.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Robes (16688) | 28.4 |  |  | 3.7 | 32.0 | 30.8 | 32.3 | 32.6 | 31.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Twilight Cultist Robe (20407) | 16.7 |  |  |  | 16.7 | 16.4 | 16.4 | 16.5 | 16.3 | unvalued: set not in the sim |  |

## wrist (31 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 63.7 |  |  |  | 63.7 | 82.1 | 61.0 | 73.9 | 58.9 | top, current | yes |
| 2 | Destructive Bindings (278948) | 63.5 |  |  |  | 63.5 | 77.7 | 60.6 | 69.5 | 60.1 | top |  |
| 3 | Stillwind's Bindings (278502) | 56.4 |  |  |  | 56.4 | 68.4 | 55.9 | 64.0 | 52.5 | top |  |
| 4 | Astral Bindings (278300) | 53.4 |  |  |  | 53.4 | 68.2 | 60.9 | 65.0 | 55.3 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 53.6 |  |  |  | 53.6 | 54.7 | 61.7 | 57.9 | 46.0 | top |  |
| 6 | Premier Legionnaire's Dragonhide Bracers (272518) | 53.1 |  |  |  | 53.1 | 53.2 | 57.8 | 56.3 | 51.7 | top |  |
| 7 | Bands of the Abyss (278435) | 50.0 |  |  |  | 50.0 | 50.6 | 57.3 | 53.8 | 43.2 | top |  |
| 8 | Feralheart Wristguards (226796) | 46.8 |  |  | 3.7 | 50.5 | 49.9 | 56.1 | 54.3 | 47.5 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 42.0 |  |  |  | 42.0 | 54.9 | 35.9 | 47.3 | 44.7 | top, guide |  |
| 10 | Forest Stalker's Bracers (19589) | 46.9 |  |  |  | 46.9 | 47.8 | 54.2 | 50.7 | 40.1 | top |  |
| 11 | Shadowcraft Bracers (16710) | 38.5 |  |  | 5.0 | 43.5 | 43.5 | 50.1 | 47.0 | 37.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Feralheart Bands (226788) | 40.4 |  |  | 3.7 | 44.1 | 44.4 | 47.7 | 46.3 | 40.8 | top |  |
| 13 | Magistrate's Cuffs (18726) | 41.2 |  |  |  | 41.2 | 39.1 | 47.7 | 45.9 | 37.7 | top |  |
| 14 | Yeti Hide Bracers (19113) | 42.3 |  |  |  | 42.3 | 42.2 | 46.7 | 45.0 | 39.9 | top |  |
| 15 | Bracers of the Eclipse (18375) | 42.0 |  |  |  | 42.0 | 42.7 | 46.7 | 44.6 | 38.3 | top |  |
| 16 | Wristguards of Renown (22204) | 41.5 |  |  |  | 41.5 | 42.0 | 46.3 | 44.2 | 37.9 | top |  |
| 17 | Dreamsap Wristguards (278542) | 34.8 |  |  |  | 34.8 | 46.2 | 27.7 | 39.0 | 36.3 | top |  |
| 18 | Malefic Bracers (18700) | 40.0 |  |  |  | 40.0 | 38.9 | 45.4 | 43.5 | 37.4 | top, guide |  |
| 19 | Deepfury Bracers (13120) | 37.8 |  |  |  | 37.8 | 38.2 | 43.9 | 40.9 | 31.5 | top |  |
| 20 | Premier Legionnaire's Wyrmhide Bracers (273409) | 39.4 |  |  |  | 39.4 | 37.9 | 41.4 | 41.3 | 40.8 | top |  |
| 21 | Premier Dragonhide Armguards (272582) | 38.0 |  |  |  | 38.0 | 37.8 | 40.9 | 40.0 | 37.4 | top |  |
| 22 | Darkwater Bracers of the Monkey (10800, suffix 609) | 35.7 |  |  |  | 35.7 | 36.4 | 40.7 | 38.8 | 32.2 | top |  |
| 23 | Premier Legionnaire's Kodohide Bracers (273417) | 38.6 |  |  |  | 38.6 | 37.1 | 40.5 | 40.4 | 39.8 | top |  |
| 25 | Black Court Bindings (279047) | 28.4 |  |  |  | 28.4 | 40.1 | 21.9 | 33.1 | 30.9 | top |  |
| 27 | Moonwake Bands (278210) | 27.1 |  |  |  | 27.1 | 38.7 | 20.7 | 31.8 | 29.5 | top |  |
| 52 | Feralheart Wraps (226775) | 24.7 |  |  | 3.7 | 28.3 | 27.4 | 28.7 | 28.8 | 28.2 | set partner |  |
| 53 | Feralheart Bindings (226782) | 24.6 |  |  | 3.7 | 28.2 | 27.3 | 28.7 | 28.8 | 28.2 | set partner |  |
| 64 | Wildheart Bracers (16714) | 18.9 |  |  | 5.0 | 24.0 | 24.0 | 23.4 | 23.8 | 23.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 16.9 |  |  | 3.7 | 20.6 | 19.8 | 21.4 | 21.4 | 20.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Bracers (16697) | 14.1 |  |  | 3.7 | 17.8 | 17.1 | 18.3 | 18.3 | 17.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Bindings (16683) | 13.7 |  |  | 3.7 | 17.4 | 16.3 | 18.0 | 17.8 | 16.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (38 of 1181 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 81.6 |  |  |  | 81.6 | 117.1 | 94.7 | 103.6 | 83.5 | top |  |
| 2 | Gloves of Bitter Service (278464) | 82.6 |  |  |  | 82.6 | 109.4 | 84.1 | 99.1 | 82.7 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 76.9 |  |  | 13.7 | 90.7 | 109.1 | 100.8 | 105.9 | 91.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Mooncrusher Handguards (278924) | 78.6 |  |  |  | 78.6 | 96.8 | 88.0 | 92.9 | 80.3 | top |  |
| 5 | Grovekeeper Gauntlets (273897) | 65.5 |  |  | 13.7 | 79.2 | 94.4 | 87.3 | 91.5 | 80.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Premier Champion's Dragonhide Gloves (272520) | 74.6 |  |  | 8.9 | 83.5 | 83.4 | 89.8 | 87.6 | 81.1 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 7 | Raider Gloves (272099) | 76.9 |  |  |  | 76.9 | 77.7 | 88.9 | 83.3 | 66.4 | top |  |
| 8 | Feralheart Grips (226802) | 69.4 |  |  | 3.7 | 73.1 | 78.2 | 87.6 | 78.4 | 67.8 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 78.6 |  |  |  | 78.6 | 84.2 | 86.6 | 82.6 | 72.5 | top |  |
| 10 | Godhunter Grips (278390) | 78.1 |  |  |  | 78.1 | 85.4 | 83.0 | 84.8 | 71.7 | top |  |
| 11 | Songwood Grasps (278941) | 59.9 |  |  |  | 59.9 | 82.2 | 46.6 | 67.0 | 62.2 | top |  |
| 12 | Grovekeeper Mitts (280997) | 71.5 |  |  | 1.5 | 73.1 | 73.7 | 80.6 | 77.9 | 66.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Raider Gloves (272100) | 65.9 |  |  |  | 65.9 | 66.7 | 76.0 | 71.3 | 56.8 | top, guide |  |
| 14 | Quickdraw Gloves (18377) | 61.2 |  |  |  | 61.2 | 63.1 | 72.7 | 66.5 | 54.0 | top |  |
| 15 | Grovekeeper Mitts (273889) | 62.6 |  |  | 1.5 | 64.2 | 64.7 | 70.8 | 68.4 | 58.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Vaelorian's Clutches (278264) | 62.6 |  |  |  | 62.6 | 63.1 | 70.1 | 66.6 | 55.9 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 59.4 |  |  |  | 59.4 | 59.6 | 68.9 | 65.5 | 52.3 | top |  |
| 18 | Premier Champion's Wyrmhide Gloves (273411) | 54.0 |  |  | 8.9 | 62.9 | 60.8 | 65.5 | 65.4 | 64.6 | top |  |
| 19 | Timbermaw Brawlers (19049) | 59.4 |  |  |  | 59.4 | 61.0 | 65.4 | 62.6 | 53.7 | top |  |
| 20 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 57.7 |  |  |  | 57.7 | 56.9 | 64.8 | 61.7 | 52.2 | top, guide |  |
| 21 | Shadowcraft Gloves (16712) | 52.7 |  |  | 5.0 | 57.8 | 58.2 | 64.0 | 61.1 | 52.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Premier Champion's Kodohide Gloves (273419) | 52.2 |  |  | 8.9 | 61.1 | 59.1 | 63.5 | 63.4 | 62.6 | top |  |
| 23 | Premier Dragonhide Grips (272614) | 53.4 |  |  | 5.3 | 58.7 | 58.4 | 62.8 | 61.4 | 57.5 | top |  |
| 24 | Feralheart Fists (226793) | 53.3 |  |  | 3.7 | 57.0 | 57.5 | 62.2 | 59.9 | 51.9 | set partner |  |
| 26 | Grovekeeper Grips (281003) | 45.4 |  |  | 11.0 | 56.4 | 55.0 | 57.6 | 58.1 | 56.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Devilsaur Gauntlets (15063) | 44.1 |  |  | 8.7 | 52.8 | 57.8 | 51.8 | 52.3 | 55.8 | top |  |
| 28 | Stormshroud Gloves (21278) | 38.7 |  |  | 2.0 | 40.7 | 57.2 | 31.4 | 43.2 | 44.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Grovekeeper Handguards (280965) | 51.8 |  |  |  | 51.8 | 55.0 | 51.5 | 52.4 | 54.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 40 | Grovekeeper Grips (273885) | 39.9 |  |  | 11.0 | 50.9 | 49.7 | 52.0 | 52.4 | 51.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 42 | Cadaverous Gloves (14640) | 44.3 |  |  | 5.3 | 49.7 | 50.6 | 50.1 | 50.1 | 49.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 45 | Grovekeeper Handguards (273893) | 46.2 |  |  |  | 46.2 | 49.6 | 45.8 | 46.7 | 49.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Dreadmist Wraps (16705) | 31.8 |  |  | 3.7 | 35.5 | 46.8 | 29.2 | 40.4 | 37.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Premier Kodohide Gauntlets (272464) | 40.2 |  |  | 3.0 | 43.2 | 41.7 | 44.8 | 44.7 | 44.1 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 78 | Feralheart Hands (226777) | 33.7 |  |  | 3.7 | 37.3 | 36.1 | 38.0 | 38.1 | 37.3 | set partner |  |
| 79 | Feralheart Gauntlets (226784) | 32.7 |  |  | 3.7 | 36.4 | 35.2 | 36.9 | 37.0 | 36.3 | set partner |  |
| 101 | Wildheart Gloves (16717) | 23.1 |  |  | 5.0 | 28.2 | 27.5 | 27.6 | 27.8 | 27.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Gloves (16684) | 18.9 |  |  | 3.7 | 22.6 | 21.7 | 23.1 | 23.2 | 22.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 18.8 |  |  | 3.7 | 22.4 | 21.6 | 23.0 | 23.0 | 22.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 94.5 |  |  |  | 94.5 | 93.1 | 114.8 | 106.6 | 76.5 | top, current | yes |
| 2 | Lover's Guile (278965) | 80.9 |  |  |  | 80.9 | 96.5 | 81.7 | 90.9 | 75.2 | top |  |
| 3 | Moonsplitter Cord (278308) | 66.7 |  |  |  | 66.7 | 84.0 | 66.8 | 73.9 | 60.1 | top |  |
| 4 | Feralheart Waistguard (226797) | 66.8 |  |  | 3.7 | 70.4 | 69.5 | 80.7 | 77.1 | 63.2 | top, guide |  |
| 5 | Shifter's Belt (272396) | 67.6 |  |  |  | 67.6 | 68.9 | 78.0 | 73.1 | 58.0 | top, guide |  |
| 6 | Premier Legionnaire's Dragonhide Belt (272521) | 68.7 |  |  |  | 68.7 | 68.6 | 75.1 | 73.0 | 66.2 | top |  |
| 7 | Winterhide Cinch (278616) | 53.6 |  |  |  | 53.6 | 74.2 | 54.5 | 60.7 | 61.2 | top |  |
| 8 | Feralheart Girdle (226789) | 55.6 |  |  | 3.7 | 59.2 | 68.1 | 58.6 | 64.6 | 56.3 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 57.1 |  |  |  | 57.1 | 55.0 | 67.9 | 64.0 | 48.5 | top |  |
| 10 | Wildkeeper's Cord (278204) | 49.1 |  |  |  | 49.1 | 66.3 | 38.8 | 55.8 | 51.9 | top |  |
| 11 | Belt of the Trickster (22325) | 53.8 |  |  |  | 53.8 | 53.8 | 63.3 | 58.8 | 45.0 | top |  |
| 12 | Might of the Timbermaw (19044) | 56.3 |  |  |  | 56.3 | 58.0 | 62.4 | 59.6 | 50.7 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 55.7 |  |  |  | 55.7 | 54.6 | 62.1 | 59.5 | 51.9 | top, guide |  |
| 14 | Shadowcraft Belt (16713) | 50.1 |  |  | 5.0 | 55.2 | 55.6 | 61.5 | 58.6 | 49.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Frostbite Girdle (14502) | 53.2 |  |  |  | 53.2 | 53.0 | 60.6 | 57.4 | 47.9 | top |  |
| 16 | Serpentine Sash (13118) | 53.5 |  |  |  | 53.5 | 53.8 | 60.2 | 57.3 | 48.5 | top |  |
| 17 | Nagmara's Whipping Belt (11866) | 51.9 |  |  |  | 51.9 | 50.3 | 59.6 | 57.4 | 46.8 | top |  |
| 18 | Vosh'gajin's Strand (13962) | 48.9 |  |  |  | 48.9 | 57.9 | 57.5 | 50.5 | 49.2 | top |  |
| 19 | Frostwolf Leather Belt (19089) | 51.7 |  |  |  | 51.7 | 52.0 | 56.9 | 54.8 | 48.4 | top |  |
| 20 | Girdle of Beastial Fury (11686) | 51.1 |  |  |  | 51.1 | 51.4 | 56.1 | 54.7 | 47.5 | top |  |
| 21 | Cloudrunner Girdle (13252) | 50.3 |  |  |  | 50.3 | 51.3 | 55.2 | 52.7 | 43.7 | top, guide |  |
| 22 | Defiler's Leather Girdle (20190) | 46.2 |  |  | 3.6 | 49.8 | 55.0 | 48.5 | 49.0 | 52.5 | top |  |
| 23 | Premier Dragonhide Waistband (272463) | 50.9 |  |  |  | 50.9 | 50.8 | 54.9 | 53.6 | 49.5 | top |  |
| 24 | Cadaverous Belt (14636) | 45.3 |  |  | 5.3 | 50.7 | 54.4 | 54.2 | 51.2 | 52.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 25 | Premier Legionnaire's Wyrmhide Belt (273412) | 51.2 |  |  |  | 51.2 | 49.2 | 53.8 | 53.7 | 53.0 | top |  |
| 29 | Hivethrasher's Girdle (275614) | 47.3 |  |  |  | 47.3 | 46.3 | 52.2 | 50.7 | 46.1 | guide |  |
| 30 | Premier Legionnaire's Kodohide Belt (273420) | 49.3 |  |  |  | 49.3 | 47.4 | 51.8 | 51.6 | 50.9 | top |  |
| 42 | Feralheart Sash (226772) | 37.9 |  |  | 3.7 | 41.6 | 45.2 | 40.6 | 41.2 | 44.2 | set partner |  |
| 48 | Defiler's Lizardhide Girdle (20171) | 37.9 |  |  | 2.2 | 40.1 | 43.6 | 38.6 | 39.4 | 42.2 | set partner |  |
| 64 | Feralheart Cord (226780) | 33.3 |  |  | 3.7 | 36.9 | 35.7 | 37.7 | 37.8 | 37.0 | set partner |  |
| 73 | Wildheart Belt (16716) | 28.8 |  |  | 5.0 | 33.9 | 32.8 | 34.2 | 34.4 | 33.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Belt (16702) | 19.5 |  |  | 3.7 | 23.2 | 22.1 | 24.1 | 24.0 | 23.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Belt (16685) | 16.3 |  |  | 3.7 | 19.9 | 19.0 | 20.2 | 20.4 | 19.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Belt (16696) | 14.3 |  |  | 3.7 | 18.0 | 17.3 | 17.9 | 18.2 | 17.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (40 of 1321 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 112.4 |  |  | 13.7 | 126.2 | 126.0 | 141.3 | 136.1 | 115.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Dusksong Dungarees (278294) | 103.0 |  |  |  | 103.0 | 128.7 | 116.3 | 118.5 | 101.6 | top |  |
| 3 | Greatbear Legguards (278958) | 108.5 |  |  |  | 108.5 | 125.1 | 125.3 | 126.2 | 102.8 | top, guide |  |
| 4 | Premier General's Dragonhide Leggings (272517) | 100.8 |  |  | 8.9 | 109.7 | 115.8 | 123.1 | 114.0 | 109.0 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Leggings (273896) | 96.2 |  |  | 13.7 | 110.0 | 109.8 | 122.8 | 118.5 | 100.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Nightsaber Leggings (279488) | 105.8 |  |  |  | 105.8 | 117.1 | 112.3 | 117.5 | 97.8 | top |  |
| 7 | Leggings of the White Summit (278319) | 94.3 |  |  |  | 94.3 | 115.0 | 85.5 | 100.4 | 101.0 | top |  |
| 8 | Outrider's Leather Pants (22740) | 102.5 |  |  |  | 102.5 | 106.1 | 114.6 | 109.1 | 95.2 | top |  |
| 9 | Feralheart Legguards (226799) | 97.3 |  |  | 3.7 | 100.9 | 99.3 | 113.8 | 109.6 | 93.3 | top, guide |  |
| 10 | Leggings of Forgotten Duty (278248) | 98.5 |  |  |  | 98.5 | 105.7 | 111.3 | 111.1 | 93.1 | top |  |
| 11 | Grovekeeper Kilt (280995) | 93.9 |  |  | 1.5 | 95.4 | 96.2 | 103.3 | 100.8 | 89.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Warstrife Leggings (11821) | 81.7 |  |  |  | 81.7 | 86.0 | 96.9 | 87.6 | 76.9 | top, guide |  |
| 13 | Blademaster Leggings (12963) | 67.3 |  |  |  | 67.3 | 96.6 | 68.6 | 68.5 | 73.8 | top |  |
| 14 | Plaguehound Leggings (18736) | 83.4 |  |  |  | 83.4 | 95.9 | 88.5 | 93.7 | 72.8 | top |  |
| 15 | Premier General's Wyrmhide Leggings (273408) | 78.4 |  |  | 8.9 | 87.3 | 89.7 | 88.7 | 89.1 | 92.1 | top |  |
| 16 | Outrider's Lizardhide Pants (22741) | 86.9 |  |  |  | 86.9 | 87.0 | 91.9 | 90.3 | 82.8 | top, guide |  |
| 17 | Leggings of Freedom and Sorrow (270115) | 77.7 |  |  |  | 77.7 | 75.7 | 91.4 | 86.1 | 66.8 | top |  |
| 18 | Grovekeeper Kilt (273888) | 82.4 |  |  | 1.5 | 83.9 | 84.5 | 90.9 | 88.7 | 78.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 19 | Shadowcraft Pants (16709) | 73.1 |  |  | 5.0 | 78.1 | 77.7 | 89.2 | 84.0 | 68.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Premier General's Kodohide Leggings (273416) | 75.1 |  |  | 8.9 | 84.0 | 81.1 | 87.5 | 87.2 | 86.3 | top |  |
| 21 | Warbear Woolies (15065) | 78.3 |  |  |  | 78.3 | 80.4 | 86.0 | 82.5 | 71.0 | top, guide |  |
| 22 | Dreadspun Legwraps (278934) | 61.2 |  |  |  | 61.2 | 84.7 | 50.6 | 68.3 | 67.8 | top |  |
| 24 | Premier Dragonhide Trousers (272470) | 71.0 |  |  | 5.3 | 76.3 | 78.7 | 83.3 | 79.0 | 76.6 | top |  |
| 25 | Feralheart Trousers (226791) | 71.0 |  |  | 3.7 | 74.6 | 74.8 | 79.6 | 77.7 | 70.7 | set partner |  |
| 27 | Grovekeeper Trousers (281001) | 63.6 |  |  | 11.0 | 74.6 | 72.6 | 76.2 | 76.8 | 75.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Devilsaur Leggings (15062) | 61.2 |  |  | 8.7 | 69.9 | 75.4 | 69.0 | 69.5 | 73.0 | top |  |
| 33 | Cadaverous Leggings (14638) | 65.3 |  |  | 5.3 | 70.7 | 74.4 | 74.6 | 71.6 | 72.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 35 | Defias Enforcer's Legguards (276746) | 61.1 |  |  |  | 61.1 | 73.7 | 61.2 | 68.5 | 53.9 | unvalued: set not in the sim |  |
| 43 | Grovekeeper Trousers (273884) | 55.0 |  |  | 11.0 | 66.0 | 64.3 | 67.4 | 68.0 | 66.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 47 | Grovekeeper Legguards (280971) | 63.6 |  |  |  | 63.6 | 61.5 | 65.2 | 65.8 | 64.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Stormshroud Pants (15057) | 49.0 |  |  | 2.0 | 51.0 | 65.6 | 52.9 | 47.9 | 57.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 59 | Premier Kodohide Leggings (272627) | 55.6 |  |  | 3.0 | 58.6 | 56.6 | 60.8 | 60.7 | 59.9 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 68 | Wildheart Kilt (16719) | 52.6 |  |  | 5.0 | 57.6 | 57.2 | 58.3 | 58.5 | 57.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Grovekeeper Legguards (273892) | 55.0 |  |  |  | 55.0 | 53.3 | 56.4 | 57.0 | 55.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 80 | Feralheart Pants (226787) | 48.6 |  |  | 3.7 | 52.3 | 50.6 | 53.1 | 53.2 | 52.3 | set partner |  |
| 85 | Feralheart Kilt (226779) | 46.8 |  |  | 3.7 | 50.5 | 49.0 | 51.1 | 51.3 | 50.4 | set partner |  |
| 90 | Magister's Leggings (16687) | 35.5 |  |  | 3.7 | 39.2 | 49.1 | 33.3 | 43.5 | 40.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Leggings (16699) | 30.3 |  |  | 3.7 | 34.0 | 32.6 | 35.2 | 35.2 | 34.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | The Postmaster's Trousers (13389) | 27.9 |  |  | 4.4 | 32.3 | 31.1 | 33.0 | 33.2 | 32.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 27.7 |  |  | 3.7 | 31.4 | 30.1 | 32.2 | 32.3 | 31.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (40 of 1120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 81.9 |  |  | 13.7 | 95.6 | 104.5 | 97.2 | 104.6 | 93.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 87.9 |  |  |  | 87.9 | 101.2 | 87.1 | 98.5 | 86.4 | top, current | yes |
| 3 | Grovekeeper Treads (273899) | 71.6 |  |  | 13.7 | 85.3 | 93.1 | 86.7 | 93.2 | 83.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 80.4 |  |  |  | 80.4 | 84.7 | 90.7 | 85.7 | 73.2 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 77.6 |  |  |  | 77.6 | 77.6 | 90.4 | 84.3 | 65.5 | top |  |
| 6 | Drudge Boots (21532) | 81.5 |  |  |  | 81.5 | 82.3 | 90.0 | 87.5 | 75.8 | top |  |
| 7 | Premier Centurion's Dragonhide Boots (272519) | 74.4 |  |  | 8.9 | 83.3 | 83.0 | 89.5 | 87.4 | 80.6 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Grovekeeper Sandals (280996) | 78.3 |  |  | 1.5 | 79.9 | 80.6 | 89.3 | 85.6 | 71.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Foreststalker Treads (278480) | 77.5 |  |  |  | 77.5 | 81.4 | 86.0 | 82.1 | 72.6 | top |  |
| 10 | Summitrider Footpads (278274) | 64.3 |  |  |  | 64.3 | 86.0 | 51.4 | 72.9 | 68.0 | top |  |
| 11 | Feralheart Treads (226803) | 70.7 |  |  | 3.7 | 74.4 | 73.6 | 81.7 | 79.4 | 71.3 | top, guide |  |
| 12 | Grovewalker Treads (278211) | 66.6 |  |  |  | 66.6 | 80.1 | 66.6 | 74.0 | 59.3 | top |  |
| 13 | Grovekeeper Stompers (281002) | 55.9 |  |  | 11.0 | 66.9 | 77.8 | 60.6 | 72.3 | 69.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 14 | Grovekeeper Sandals (273891) | 68.1 |  |  | 1.5 | 69.6 | 70.3 | 77.8 | 74.6 | 62.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Ash Covered Boots (18716) | 63.2 |  |  |  | 63.2 | 68.1 | 77.1 | 67.6 | 57.9 | top, guide |  |
| 16 | Boots of Ferocity (22472) | 64.7 |  |  |  | 64.7 | 64.2 | 73.5 | 70.3 | 57.5 | top, guide |  |
| 17 | Shadowcraft Boots (16711) | 59.2 |  |  | 5.0 | 64.2 | 67.8 | 71.0 | 70.1 | 56.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defiler's Leather Boots (20186) | 61.3 |  |  | 3.6 | 64.9 | 64.7 | 71.0 | 68.5 | 60.8 | top |  |
| 19 | Grovekeeper Stompers (273887) | 49.3 |  |  | 11.0 | 60.3 | 70.2 | 54.6 | 65.2 | 62.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Dunestalker's Boots (20715) | 61.8 |  |  |  | 61.8 | 62.4 | 70.0 | 66.2 | 54.2 | top |  |
| 21 | Mongoose Boots (18506) | 59.9 |  |  |  | 59.9 | 59.9 | 69.7 | 65.0 | 50.6 | top |  |
| 22 | Dawn Treaders (19052) | 61.8 |  |  |  | 61.8 | 61.8 | 68.9 | 65.9 | 57.1 | top |  |
| 23 | Premier Centurion's Wyrmhide Boots (273410) | 56.8 |  |  | 8.9 | 65.7 | 63.6 | 68.3 | 68.2 | 67.4 | top |  |
| 24 | Feralheart Walkers (226794) | 59.0 |  |  | 3.7 | 62.7 | 62.9 | 67.8 | 65.7 | 58.1 | top |  |
| 26 | Premier Centurion's Kodohide Boots (273418) | 55.1 |  |  | 8.9 | 64.0 | 61.9 | 66.3 | 66.2 | 65.4 | top |  |
| 27 | Premier Dragonhide Boots (272462) | 56.0 |  |  | 5.3 | 61.3 | 61.2 | 65.2 | 63.9 | 59.8 | top |  |
| 29 | Defiler's Lizardhide Boots (20167) | 57.1 |  |  | 2.2 | 59.3 | 58.8 | 63.6 | 62.0 | 56.5 | set partner |  |
| 33 | Cadaverous Walkers (14641) | 51.7 |  |  | 5.3 | 57.1 | 56.6 | 58.7 | 58.6 | 58.3 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 56 | Grovekeeper Boots (280967) | 47.6 |  |  |  | 47.6 | 46.1 | 48.5 | 49.2 | 47.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Premier Kodohide Treads (272606) | 42.5 |  |  | 3.0 | 45.4 | 43.9 | 47.0 | 47.0 | 46.3 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 67 | Defias Enforcer's Prowlers (287021) | 44.3 |  |  |  | 44.3 | 44.3 | 45.6 | 45.5 | 45.3 | unvalued: set not in the sim |  |
| 73 | Grovekeeper Boots (273895) | 41.9 |  |  |  | 41.9 | 40.6 | 42.7 | 43.3 | 42.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 76 | Feralheart Galoshes (226774) | 37.9 |  |  | 3.7 | 41.6 | 40.3 | 42.1 | 42.3 | 41.4 | set partner |  |
| 77 | Feralheart Sandals (226781) | 37.8 |  |  | 3.7 | 41.5 | 40.1 | 42.0 | 42.1 | 41.3 | set partner |  |
| 80 | Wildheart Boots (16715) | 34.2 |  |  | 5.0 | 39.2 | 38.0 | 39.7 | 39.8 | 39.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 27.9 |  |  | 3.7 | 31.6 | 30.4 | 33.2 | 33.1 | 32.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | The Postmaster's Treads (13391) | 26.0 |  |  | 4.4 | 30.4 | 29.3 | 31.5 | 31.6 | 30.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 118 | Devout Sandals (16691) | 20.9 |  |  | 3.7 | 24.6 | 23.7 | 25.3 | 25.3 | 24.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Magister's Boots (16682) | 19.3 |  |  | 3.7 | 23.0 | 22.2 | 23.3 | 23.5 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Stormcloth Boots (10039) | 18.6 |  |  |  | 18.6 | 18.0 | 19.6 | 19.5 | 19.4 | unvalued: set not in the sim |  |

## finger (37 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 39.1 |  |  |  | 39.1 | 60.9 | 32.7 | 48.0 | 35.9 | top |  |
| 2 | Gloomrunner's Ring (278426) | 39.2 |  |  |  | 39.2 | 57.6 | 34.8 | 48.8 | 37.6 | top, current | yes |
| 3 | The Uncertain Circle (278945) | 35.7 |  |  |  | 35.7 | 51.9 | 46.7 | 48.0 | 33.2 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 33.4 |  |  |  | 33.4 | 49.1 | 43.1 | 47.2 | 35.2 | top, guide | yes |
| 5 | Watcher's Signet of Vigilance (275980) | 30.8 |  |  |  | 30.8 | 46.6 | 40.1 | 44.2 | 32.2 | top |  |
| 6 | Ring of Root and Star (278506) | 27.4 |  |  |  | 27.4 | 46.3 | 33.9 | 39.6 | 31.9 | top |  |
| 7 | Nordrassil's Ward (279518) | 38.7 |  |  |  | 38.7 | 37.1 | 46.3 | 44.2 | 34.9 | top |  |
| 8 | Band of the Better Half (284716) | 22.9 |  |  |  | 22.9 | 45.4 | 25.9 | 33.4 | 29.9 | top |  |
| 9 | Don Julio's Band (19325) | 27.6 |  |  |  | 27.6 | 44.8 | 19.8 | 31.4 | 33.0 | top, guide |  |
| 10 | Ring of Last Light (278311) | 29.3 |  |  |  | 29.3 | 44.5 | 22.9 | 32.3 | 34.2 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 31.2 |  |  |  | 31.2 | 44.4 | 25.4 | 36.5 | 34.3 | top |  |
| 12 | Cutthroat's Signet (272408) | 31.5 |  |  |  | 31.5 | 44.1 | 30.7 | 39.0 | 28.2 | top, current |  |
| 13 | Tracker's Signet of Vigilance (275975) | 27.3 |  |  |  | 27.3 | 43.3 | 35.7 | 40.0 | 29.2 | top |  |
| 14 | Watcher's Signet of Ferocity (275976) | 28.1 |  |  |  | 28.1 | 41.1 | 22.1 | 33.2 | 31.0 | top |  |
| 15 | Initiate's Signet of Vigilance (275971) | 22.0 |  |  |  | 22.0 | 38.4 | 29.2 | 33.9 | 24.2 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 24.8 |  |  |  | 24.8 | 37.6 | 18.5 | 29.6 | 27.5 | top |  |
| 17 | Ring of Awareness (272409) | 29.1 |  |  |  | 29.1 | 28.0 | 36.7 | 34.4 | 24.0 | top, guide |  |
| 18 | Initiate's Signet of Ferocity (275968) | 22.8 |  |  |  | 22.8 | 35.6 | 16.5 | 27.6 | 25.5 | top |  |
| 19 | Basaltus' Seal (278269) | 29.0 |  |  |  | 29.0 | 28.2 | 34.9 | 33.3 | 26.3 | top |  |
| 20 | Myrmidon's Signet (2246) | 29.5 |  |  |  | 29.5 | 30.0 | 34.1 | 32.5 | 28.1 | top |  |
| 21 | Drakeclaw Band of the Monkey (10795, suffix 609) | 26.1 |  |  |  | 26.1 | 25.5 | 34.1 | 30.9 | 20.2 | top |  |
| 22 | Band of the Bound Wyrm (278395) | 18.4 |  |  |  | 18.4 | 34.0 | 9.7 | 24.2 | 21.4 | top |  |
| 23 | Band of the Steadfast Hero (22331) | 26.8 |  |  |  | 26.8 | 25.9 | 33.2 | 31.4 | 23.3 | top, guide |  |
| 24 | Signet of Darkhallow (278981) | 19.2 |  |  |  | 19.2 | 32.9 | 11.6 | 24.7 | 21.3 | top |  |
| 25 | Tarnished Elven Ring (18500) | 20.4 |  |  |  | 20.4 | 32.7 | 16.7 | 26.1 | 17.5 | top |  |
| 28 | Innervating Band (18701) | 24.9 |  |  |  | 24.9 | 25.0 | 31.9 | 28.7 | 19.5 | top |  |
| 29 | Legionnaire's Band (19510) | 26.6 |  |  |  | 26.6 | 27.8 | 31.8 | 29.5 | 22.6 | top |  |
| 30 | Naglering (11669) | 20.6 | 5.8 |  |  | 26.5 | 25.1 | 31.1 | 29.8 | 24.0 | top, guide |  |
| 31 | Ezra's Seal of Authenticity (276396) | 24.3 |  |  |  | 24.3 | 27.1 | 30.4 | 26.6 | 24.1 | top |  |
| 32 | Magma Forged Band (22255) | 23.9 |  |  |  | 23.9 | 24.7 | 29.4 | 26.9 | 19.5 | top |  |
| 37 | Ring of Demonic Potency (18315) | 20.9 |  |  |  | 20.9 | 19.4 | 27.1 | 25.3 | 17.2 | guide |  |
| 41 | Band of Flesh (13373) | 23.2 |  |  |  | 23.2 | 23.0 | 26.1 | 25.3 | 23.4 | guide |  |
| 61 | Ouroboros Ring (260216) | 20.9 |  |  |  | 20.9 | 20.6 | 22.1 | 22.1 | 21.9 | guide |  |
| 79 | Thrall's Resolve (12544) | 17.6 |  |  |  | 17.6 | 17.4 | 18.1 | 18.1 | 18.0 | guide |  |
| 84 | Ring of Protection (15855) | 15.8 |  |  |  | 15.8 | 14.9 | 16.6 | 16.6 | 16.4 | guide |  |
| 112 | The Postmaster's Seal (13392) | 5.4 |  |  | 4.4 | 9.8 | 9.4 | 10.5 | 10.4 | 10.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 74.7 |  |  | 74.7 | 74.7 | 74.7 | 74.7 | 74.7 | top, guide |  |
| 2 | Cannonball Runner (13382) | 4.3 | 50.9 |  |  | 55.2 | 61.4 | 51.5 | 57.1 | 56.1 | top, guide |  |
| 3 | Everlook Pathcarver (274759) | 3.1 | 39.1 |  |  | 42.2 | 42.7 | 42.3 | 43.3 | 42.5 | top |  |
| 4 | Arena Grand Master (19024) | 6.3 | 29.6 |  |  | 35.9 | 41.9 | 41.4 | 35.3 | 37.3 | top, current | yes |
| 5 | Infernal Lasso (219345) | 0.0 | 41.3 |  |  | 41.3 | 41.3 | 41.3 | 41.3 | 41.3 | top, current | yes |
| 6 | Seed of Eternity (278208) | 26.1 |  |  |  | 26.1 | 24.1 | 34.5 | 31.9 | 20.4 | top |  |
| 7 | Everlook Delivery Bot (274760) | 0.0 | 34.2 |  |  | 34.2 | 34.2 | 34.2 | 34.2 | 34.2 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 22.4 |  |  |  | 22.4 | 20.4 | 31.8 | 28.7 | 13.7 | top, guide |  |
| 9 | Smokey's Lighter (13171) | 0.0 | 31.7 |  |  | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | top |  |
| 10 | Adaptive Combat Assistant (272437) | 3.1 | 8.2 |  |  | 11.3 | 30.8 | 13.2 | 20.1 | 17.1 | top, guide |  |
| 11 | Blackhand's Breadth (13965) | 6.4 | 17.2 |  |  | 23.6 | 28.2 | 22.1 | 22.5 | 26.3 | top |  |
| 12 | Vigilance Charm (18370) | 5.9 | 19.8 |  |  | 25.8 | 26.7 | 25.6 | 25.7 | 25.7 | top, guide |  |
| 13 | The Lion Horn of Stormwind (14557) | 13.8 | 5.7 |  |  | 19.4 | 18.2 | 25.2 | 23.3 | 14.1 | top, guide |  |
| 14 | Prism of Duality (278304) | 10.4 |  |  |  | 10.4 | 25.2 | 1.5 | 15.0 | 12.5 | top |  |
| 15 | Darkmoon Card: Heroism (19287) | 0.0 | 24.9 |  |  | 24.9 | 24.9 | 24.9 | 24.9 | 24.9 | top |  |
| 16 | Frostwolf Insignia Rank 6 (17909) | 12.5 |  |  |  | 12.5 | 24.4 | 23.5 | 11.4 | 15.4 | top, guide: unmodelled use |  |
| 17 | The Hanging Thread (278939) | 21.4 |  |  |  | 21.4 | 24.4 | 22.8 | 23.1 | 22.5 | top |  |
| 18 | Left Tusk of Umbrinoth (278990) | 9.6 |  |  |  | 9.6 | 23.1 | 1.4 | 13.8 | 11.5 | top |  |
| 19 | Defiler's Talisman (20072) | 10.6 | 10.9 |  |  | 21.5 | 20.9 | 22.9 | 22.7 | 22.7 | top, guide |  |
| 20 | Eye of the Beast (13968) | 6.4 | 11.6 |  |  | 18.0 | 22.6 | 16.5 | 16.9 | 20.6 | top |  |
| 21 | Right Tusk of Umbrinoth (280573) | 3.1 |  |  |  | 3.1 | 22.6 | 5.0 | 11.9 | 8.8 | top |  |
| 22 | Smolderweb's Eye (13213) | 9.5 |  |  |  | 9.5 | 21.9 | 2.1 | 13.6 | 11.3 | top |  |
| 23 | Onyxia Blood Talisman (18406) | 13.8 |  |  |  | 13.8 | 12.6 | 19.6 | 17.7 | 8.5 | top |  |
| 24 | Behemoth Bones (280065) | 9.0 | 8.8 |  |  | 17.7 | 19.2 | 17.6 | 17.6 | 17.6 | top |  |
| 25 | Defiler's Talisman (21115) | 8.9 | 9.0 |  |  | 17.9 | 17.4 | 19.0 | 18.9 | 18.9 | top |  |
| 27 | Ankh of Life (1713) | -0.0 | 17.3 |  |  | 17.3 | 17.2 | 17.3 | 17.3 | 17.3 | top |  |
| 28 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.5 |  |  | 15.5 | 15.5 | 15.5 | 15.5 | 15.5 | top, guide |  |
| 29 | Heart of Wyrmthalak (22321) | 0.0 | 15.1 |  |  | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | guide |  |
| 39 | Frostwolf Insignia Rank 3 (17906) | 6.3 |  |  |  | 6.3 | 12.2 | 11.7 | 5.7 | 7.7 | unvalued: unmodelled use |  |
| 40 | Frostwolf Insignia Rank 4 (17907) | 6.3 |  |  |  | 6.3 | 12.2 | 11.7 | 5.7 | 7.7 | unvalued: unmodelled use |  |
| 41 | Frostwolf Insignia Rank 5 (17908) | 6.3 |  |  |  | 6.3 | 12.2 | 11.7 | 5.7 | 7.7 | unvalued: unmodelled use |  |
| 42 | Mark of Tyranny (13966) | 6.3 | -0.6 |  |  | 5.7 | 11.6 | 11.1 | 5.1 | 7.1 | guide |  |
| 43 | Force of Will (11810) | 6.9 | 1.4 |  |  | 8.2 | 7.6 | 11.1 | 10.2 | 5.6 | guide |  |
| 44 | Hand of Justice (11815) | 3.2 | 6.9 |  |  | 10.0 | 10.5 | 10.0 | 10.0 | 10.0 | guide |  |
| 50 | Ultra-Flash Shadow Reflector (18639) | 6.2 |  |  |  | 6.2 | 9.1 | 6.6 | 7.2 | 6.5 | unvalued: unmodelled use |  |
| 54 | Smoking Heart of the Mountain (11811) | 3.3 | 4.1 |  |  | 7.4 | 8.6 | 7.6 | 8.2 | 7.6 | guide |  |
| 61 | Heart of the Scale (13164) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | guide |  |
| 66 | Mark of the Chosen (17774) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | guide |  |
| 69 | Bolt's Charged Eyeball (280032) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | guide |  |
| 75 | Heart of Noxxion (17744) | 1.9 |  |  |  | 1.9 | 2.2 | 1.9 | 2.6 | 2.1 | unvalued: unmodelled use |  |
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
| 98 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 114 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (66 of 931 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 15.1 | 113.3 |  |  | 128.4 | 130.1 | 130.2 | 129.3 | 126.1 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 71.8 |  |  |  | 71.8 | 72.6 | 87.4 | 82.8 | 63.3 | top, top two-hand, current | yes |
| 3 | Tuskblade Halberd (280059) | 37.4 |  |  |  | 37.4 | 72.5 | 48.5 | 57.8 | 43.7 | top, top two-hand, guide |  |
| 4 | Sorlandris, Branch of a Thousand Shapes (278477) | 55.7 |  |  |  | 55.7 | 57.2 | 67.5 | 62.4 | 46.3 | top, top two-hand |  |
| 5 | Drazhuul, Harvester of Empires (278678) | 42.9 |  |  |  | 42.9 | 64.2 | 32.6 | 50.5 | 47.0 | top, top two-hand |  |
| 6 | Beastslayer's Trident (279910) | 43.2 |  |  |  | 43.2 | 63.9 | 41.8 | 54.5 | 35.1 | top, top two-hand |  |
| 7 | Ancient Verdict (278991) | 52.8 |  |  |  | 52.8 | 52.6 | 61.2 | 60.0 | 51.1 | top, top two-hand |  |
| 8 | Ice Barbed Spear (19106) | 49.1 |  |  |  | 49.1 | 50.2 | 59.7 | 55.1 | 42.1 | top, top two-hand |  |
| 9 | Strataspike (278614) | 47.9 |  |  |  | 47.9 | 52.6 | 57.7 | 53.2 | 40.6 | top, top two-hand |  |
| 10 | Legionite Glaive (250619) | 40.9 |  |  |  | 40.9 | 56.2 | 39.7 | 47.8 | 35.8 | top, top two-hand |  |
| 11 | Thorium Poleaxe (250615) | 44.7 |  |  |  | 44.7 | 46.4 | 55.8 | 50.6 | 35.1 | top, top two-hand |  |
| 12 | Premier High Warlord's Pulverizer (272601) | 49.6 |  |  |  | 49.6 | 54.3 | 52.0 | 52.0 | 55.6 | top, top two-hand |  |
| 13 | Premier High Warlord's Pig Sticker (272602) | 49.6 |  |  |  | 49.6 | 54.3 | 52.0 | 52.0 | 55.6 | top, top two-hand |  |
| 14 | Impervious Giant (11921) | 35.8 |  |  |  | 35.8 | 54.2 | 28.1 | 39.9 | 43.3 | top, top two-hand, guide |  |
| 15 | Unyielding Maul (18531) | 44.8 |  |  |  | 44.8 | 41.7 | 54.1 | 51.4 | 38.5 | top, top two-hand, guide |  |
| 16 | Worldspine Maul (278427) | 47.8 |  |  |  | 47.8 | 53.0 | 49.7 | 49.8 | 53.4 | top, top two-hand |  |
| 17 | Bear Poking Stick (274419) | 42.1 |  |  |  | 42.1 | 43.8 | 52.7 | 47.7 | 32.9 | top, top two-hand |  |
| 18 | The Unstoppable Force (19323) | 38.5 |  |  |  | 38.5 | 48.7 | 37.2 | 38.0 | 45.4 | top, top two-hand, guide: unmodelled chance on hit |  |
| 19 | Soulrip Staff (278229) | 38.4 |  |  |  | 38.4 | 46.1 | 38.2 | 39.0 | 45.7 | top, top two-hand |  |
| 20 | Huntsman's Harpoon (22314) | 33.8 |  |  |  | 33.8 | 34.9 | 45.9 | 39.7 | 21.3 | top |  |
| 21 | Fierce Mauler of the Monkey (15266, suffix 635) | 36.2 |  |  |  | 36.2 | 36.1 | 45.5 | 41.6 | 30.5 | top |  |
| 22 | Brutehammer of the Monkey (15267, suffix 635) | 36.2 |  |  |  | 36.2 | 36.1 | 45.5 | 41.6 | 30.5 | top |  |
| 23 | Stormwraith's Talon (278220) | 22.8 |  |  |  | 22.8 | 44.3 | 27.6 | 33.3 | 28.4 | top one-hand, top |  |
| 24 | Headspike (10799) | 36.9 |  |  |  | 36.9 | 36.4 | 43.9 | 42.0 | 33.8 | top |  |
| 25 | Ironbark Staff (20220) | 35.6 |  |  |  | 35.6 | 43.5 | 34.2 | 35.2 | 41.9 | top |  |
| 26 | Painbringer of the Monkey (15265, suffix 632) | 34.2 |  |  |  | 34.2 | 34.1 | 43.0 | 39.3 | 28.8 | top |  |
| 27 | Magus Long Staff of the Monkey (15276, suffix 632) | 34.2 |  |  |  | 34.2 | 34.1 | 43.0 | 39.3 | 28.8 | top |  |
| 28 | Solstice Staff of the Monkey (15278, suffix 632) | 34.2 |  |  |  | 34.2 | 34.1 | 43.0 | 39.3 | 28.8 | top |  |
| 31 | Abysswalker Greathammer (280206) | 38.2 | 1.3 |  |  | 39.5 | 40.8 | 42.0 | 41.8 | 41.6 | top |  |
| 32 | Hammer of Thundering Hooves (280018) | 35.7 |  |  |  | 35.7 | 41.8 | 35.8 | 36.2 | 39.8 | top |  |
| 34 | Greenhammer (279261) | 28.3 |  |  |  | 28.3 | 40.4 | 25.5 | 35.0 | 27.9 | top one-hand, guide |  |
| 40 | Nature's Cull (281588) | 35.1 |  |  |  | 35.1 | 34.5 | 37.8 | 37.5 | 37.4 | top |  |
| 41 | Gallowsbough (278664) | 32.1 |  |  |  | 32.1 | 37.6 | 32.1 | 32.9 | 37.3 | top |  |
| 53 | Secare'alas, Edge of Shattering Skies (278461) | 18.4 | -3.4 |  |  | 15.0 | 30.7 | 6.3 | 20.8 | 18.1 | top one-hand |  |
| 55 | Dream's Divide (279513) | 18.7 |  |  |  | 18.7 | 30.4 | 12.4 | 23.6 | 21.2 | top one-hand |  |
| 58 | Mastersmith's Hammer (18048) | 17.6 |  |  |  | 17.6 | 29.4 | 11.3 | 22.4 | 20.3 | top one-hand |  |
| 59 | Shadowblade (2163) | 14.3 | 2.5 |  |  | 16.8 | 29.3 | 11.4 | 21.6 | 16.4 | top one-hand |  |
| 65 | Bandalar's Grasp (278209) | 14.9 |  |  |  | 14.9 | 28.2 | 7.4 | 19.7 | 17.4 | top one-hand |  |
| 66 | Flame Wrath (11809) | 21.0 | 5.1 |  |  | 26.1 | 26.3 | 28.0 | 27.8 | 27.7 | guide |  |
| 67 | Edge of Obsession (278670) | 21.1 |  |  |  | 21.1 | 21.3 | 27.4 | 24.5 | 15.8 | top one-hand |  |
| 70 | Scarlet Kris (5267) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top one-hand |  |
| 71 | Scout's Blade (19542) | 19.1 |  |  |  | 19.1 | 19.3 | 24.9 | 22.1 | 14.1 | top one-hand |  |
| 72 | Bagh Nakh (250618) | 19.1 |  |  |  | 19.1 | 19.3 | 24.9 | 22.1 | 14.1 | top one-hand |  |
| 73 | Premier High Warlord's Razor (272596) | 21.1 |  |  |  | 21.1 | 23.7 | 21.9 | 22.0 | 23.8 | top one-hand |  |
| 74 | Premier High Warlord's Right Claw (272597) | 21.1 |  |  |  | 21.1 | 23.7 | 21.9 | 22.0 | 23.8 | top one-hand |  |
| 75 | Premier High Warlord's Bludgeon (272600) | 21.1 |  |  |  | 21.1 | 23.7 | 21.9 | 22.0 | 23.8 | top one-hand |  |
| 79 | Lefty's Brass Knuckle (22317) | 18.2 |  |  |  | 18.2 | 19.5 | 23.0 | 20.6 | 13.2 | top one-hand |  |
| 93 | Spire of the Stoneshaper (12532) | 18.4 |  |  |  | 18.4 | 17.2 | 20.4 | 20.4 | 19.7 | unvalued: unmodelled use |  |
| 102 | Mindfang (20214) | 15.1 |  |  |  | 15.1 | 19.2 | 14.4 | 14.8 | 18.5 | top one-hand |  |
| 106 | Premier High Warlord's Spellblade (272683) | 16.0 |  |  |  | 16.0 | 17.6 | 16.7 | 16.9 | 18.3 | top one-hand |  |
| 146 | Enchanted Azsharite Felbane Staff (10698) | 10.5 |  |  |  | 10.5 | 12.3 | 10.4 | 10.4 | 10.4 | unvalued: unmodelled use |  |
| 158 | Fist of Stone (17733) | 9.8 |  |  |  | 9.8 | 9.2 | 11.0 | 10.8 | 10.8 | unvalued: unmodelled chance on hit |  |
| 165 | Hammer of the Titans (12796) | 8.9 |  |  |  | 8.9 | 10.3 | 8.7 | 8.8 | 8.7 | unvalued: unmodelled chance on hit |  |
| 197 | Enchanted Azsharite Felbane Dagger (10697) | 4.7 |  |  |  | 4.7 | 5.5 | 4.7 | 4.7 | 4.7 | unvalued: unmodelled use |  |
| 209 | Fist of the Damned (10804) | 3.4 |  |  |  | 3.4 | 3.1 | 4.9 | 4.4 | 2.1 | unvalued: unmodelled chance on hit |  |
| 227 | Fist of Stone (17943) | 2.1 |  |  |  | 2.1 | 2.0 | 2.0 | 2.1 | 2.0 | unvalued: unmodelled chance on hit |  |
| 247 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 250 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 252 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 253 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 254 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 255 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 256 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 260 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 265 | Eskhandar's Right Claw (18203) | 0.0 | -3.3 |  | 2.3 | -0.9 | -0.9 | -0.9 | -0.9 | -0.9 | set partner |  |

## offhand (29 of 724 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 22.1 |  |  |  | 22.1 | 22.0 | 27.8 | 25.4 | 18.6 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 22.1 |  |  |  | 22.1 | 22.0 | 27.8 | 25.4 | 18.6 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 22.1 |  |  |  | 22.1 | 22.0 | 27.8 | 25.4 | 18.6 | top |  |
| 4 | Skull of Burning Shadows (13524) | 11.8 |  |  |  | 11.8 | 25.6 | 4.6 | 16.2 | 13.7 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 20.1 |  |  |  | 20.1 | 20.0 | 25.3 | 23.1 | 16.9 | top |  |
| 9 | Tome of Knowledge (13385) | 21.2 |  |  |  | 21.2 | 21.7 | 25.1 | 23.5 | 18.2 | top |  |
| 10 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 18.1 |  |  |  | 18.1 | 18.0 | 22.8 | 20.8 | 15.2 | top |  |
| 11 | Duskwoven Branch of the Monkey (15936, suffix 608) | 18.1 |  |  |  | 18.1 | 18.0 | 22.8 | 20.8 | 15.2 | top |  |
| 12 | Mystical Orb of the Monkey (15938, suffix 608) | 18.1 |  |  |  | 18.1 | 18.0 | 22.8 | 20.8 | 15.2 | top |  |
| 13 | Councillor's Scepter of the Monkey (15939, suffix 608) | 18.1 |  |  |  | 18.1 | 18.0 | 22.8 | 20.8 | 15.2 | top |  |
| 14 | Opulent Scepter of the Monkey (15984, suffix 608) | 18.1 |  |  |  | 18.1 | 18.0 | 22.8 | 20.8 | 15.2 | top |  |
| 15 | Arachnidian Branch of the Monkey (15985, suffix 608) | 18.1 |  |  |  | 18.1 | 18.0 | 22.8 | 20.8 | 15.2 | top |  |
| 16 | Scepter of Interminable Focus (22329) | 11.1 |  |  |  | 11.1 | 21.7 | 5.7 | 11.9 | 14.2 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 16.1 |  |  |  | 16.1 | 16.0 | 20.2 | 18.5 | 13.5 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 16.1 |  |  |  | 16.1 | 16.0 | 20.2 | 18.5 | 13.5 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 16.1 |  |  |  | 16.1 | 16.0 | 20.2 | 18.5 | 13.5 | top |  |
| 20 | Premier High Warlord's Tome of Destruction (272685) | 17.3 |  |  |  | 17.3 | 16.3 | 19.3 | 19.2 | 18.7 | top |  |
| 21 | Tome of the Darkspear Prophecy (272087) | 15.4 |  |  |  | 15.4 | 14.5 | 17.2 | 17.0 | 16.7 | top |  |
| 22 | Cloud Stone (17737) | 7.7 |  |  |  | 7.7 | 17.1 | 1.4 | 10.7 | 8.4 | top |  |
| 23 | Drakestone of the Falcon (10796, suffix 441) | 11.6 |  |  |  | 11.6 | 11.9 | 15.5 | 13.6 | 7.1 | top |  |
| 24 | Despair's End (278405) | 13.8 |  |  |  | 13.8 | 12.9 | 15.3 | 15.3 | 14.8 | top |  |
| 25 | Tome of the Darkspear Prophecy (272088) | 12.7 |  |  |  | 12.7 | 11.9 | 14.1 | 14.0 | 13.8 | top |  |
| 26 | Brightly Glowing Stone (18523) | 12.4 |  |  |  | 12.4 | 11.8 | 14.0 | 13.8 | 13.8 | top |  |
| 32 | Furbolg Medicine Pouch (16768) | 8.9 |  |  |  | 8.9 | 8.4 | 10.0 | 9.9 | 9.8 | unvalued: unmodelled use |  |
| 61 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 71 | Lapidis Tankard of Tidesippe (4696) | -16.7 |  |  |  | -16.7 | -17.5 | -22.8 | -19.7 | -10.7 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top, guide |  |
| 2 | Enraged Idol (272428) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | top, guide |  |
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

