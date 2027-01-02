# Shortlist: druid_bear_max_threat

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `64dca3bbe59968c56816`, in 3m15s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.6% (below 8% hit), Defense 419.0 (below 440 Defense).

Final set: hit 6.4% (below 8% hit), Defense 427.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 11.7529, Hit 5.0215, MeleeHaste 3.8163, Defense 3.1033, Crit 1.8629, Stamina 1.0959
- below 8% hit: Dodge 9.5790, Expertise -6.5167, Hit 4.1167, Defense 2.2446, Crit 2.1522, Stamina 1.0059
- above 8% hit: Dodge 11.6292, Expertise -3.4138, Defense 2.6245, Crit 2.1074, MeleeHaste 1.7926, Stamina 0.7761
- below 440 Defense: Dodge 12.2904, Hit 5.5137, Defense 3.1484, Expertise 1.6292, Crit 1.0768, Agility 0.9684
- above 440 Defense: Expertise 3.8298, Crit 2.4011, Dodge 1.8539, Hit 1.4117, MeleeHaste 0.9765, Agility 0.2572

## head (38 of 1259 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 116.1 |  |  | 8.9 | 125.0 | 102.0 | 103.1 | 121.5 | 26.5 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Roostkeeper's Visage (278273) | 112.6 |  |  |  | 112.6 | 84.5 | 84.6 | 107.5 | 20.6 | top, current | yes |
| 3 | Mask of the Dreadmother (278936) | 110.3 |  |  |  | 110.3 | 91.2 | 87.8 | 103.9 | 19.0 | top |  |
| 4 | Premier Warlord's Dragonhide Helmet (272515) | 90.5 |  |  | 10.8 | 101.3 | 90.3 | 81.5 | 92.1 | 28.1 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 5 | Feralheart Faceguard (226801) | 95.1 |  |  | 5.2 | 100.2 | 86.6 | 80.1 | 92.5 | 22.2 | top, guide |  |
| 6 | Outlaw's Collar (279253) | 88.2 |  |  |  | 88.2 | 76.3 | 66.9 | 78.7 | 18.7 | top, guide |  |
| 7 | Mask of Festering Madness (278237) | 84.6 |  |  |  | 84.6 | 71.6 | 58.9 | 79.4 | 18.7 | top |  |
| 8 | Hood of Fractured Halls (278972) | 84.2 |  |  |  | 84.2 | 71.8 | 58.8 | 80.1 | 20.2 | top |  |
| 9 | Grovekeeper Antlers (280992) | 81.6 |  |  | 2.4 | 84.0 | 70.4 | 62.3 | 78.8 | 19.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 10 | Premier Warlord's Wyrmhide Helmet (273406) | 71.7 |  |  | 10.8 | 82.5 | 73.4 | 67.8 | 75.0 | 22.0 | top |  |
| 11 | Warbear Helm (252485) | 81.9 |  |  |  | 81.9 | 71.4 | 62.8 | 73.9 | 16.7 | top, guide |  |
| 12 | Thaloruun, Crown of the Wild King (278488) | 79.3 |  |  |  | 79.3 | 61.5 | 58.8 | 74.2 | 26.1 | top |  |
| 13 | Premier Warlord's Kodohide Helmet (273414) | 68.4 |  |  | 10.8 | 79.2 | 70.3 | 65.4 | 72.3 | 21.5 | top |  |
| 14 | Bone Ring Helm (14539) | 77.2 |  |  |  | 77.2 | 65.4 | 61.2 | 70.9 | 12.3 | top, guide |  |
| 15 | Shapeshifter's Helm (270117) | 76.9 |  |  |  | 76.9 | 62.1 | 59.9 | 73.3 | 12.3 | top |  |
| 16 | Shadowcraft Cap (16707) | 69.9 |  |  | 5.2 | 75.1 | 64.7 | 57.6 | 69.2 | 18.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Grovekeeper Cowl (280998) | 69.7 |  |  | 5.0 | 74.7 | 62.2 | 53.6 | 70.9 | 16.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Feralheart Cap (226792) | 67.8 |  |  | 5.2 | 73.0 | 63.9 | 58.4 | 67.5 | 22.6 | top |  |
| 19 | Premier Dragonhide Helm (272471) | 66.5 |  |  | 4.2 | 70.7 | 62.3 | 56.5 | 64.5 | 17.1 | top |  |
| 20 | Mask of the Unforgiven (13404) | 68.5 |  |  |  | 68.5 | 56.2 | 49.8 | 66.8 | 12.8 | top, guide |  |
| 21 | Tattered Leather Hood (18698) | 66.6 |  |  |  | 66.6 | 57.1 | 47.2 | 61.1 | 11.8 | top, guide |  |
| 22 | Supreme Crown of the Champion (15439, suffix 990575) | 66.3 |  |  |  | 66.3 | 55.1 | 55.0 | 62.8 | 10.7 | top |  |
| 24 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 66.0 |  |  |  | 66.0 | 54.8 | 54.6 | 62.5 | 10.6 | top |  |
| 31 | Grovekeeper Cover (280977) | 61.4 |  |  |  | 61.4 | 50.1 | 46.3 | 57.8 | 9.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 37 | Premier Wyrmhide Headguard (273386) | 53.2 |  |  | 3.6 | 56.8 | 49.7 | 46.3 | 51.7 | 12.0 | set partner |  |
| 38 | Premier Kodohide Headguard (272641) | 53.2 |  |  | 3.6 | 56.8 | 49.7 | 46.3 | 51.7 | 11.9 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 41 | Stormrage Cover (16900) | 55.4 |  |  |  | 55.4 | 47.1 | 46.1 | 51.9 | 10.2 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Eye of Rend (12587) | 52.4 |  |  |  | 52.4 | 46.3 | 42.6 | 48.5 | 14.4 | top |  |
| 46 | Feralheart Headdress (226786) | 46.4 |  |  | 5.2 | 51.6 | 45.2 | 44.3 | 48.0 | 15.1 | top |  |
| 48 | Feralheart Cowl (226773) | 45.3 |  |  | 5.2 | 50.5 | 44.2 | 43.6 | 47.2 | 15.0 | top |  |
| 55 | Defias Enforcer's Mask (287019) | 47.8 |  |  |  | 47.8 | 34.5 | 35.0 | 44.6 | 13.5 | guide: set not in the sim |  |
| 65 | Wildheart Cowl (16720) | 37.4 |  |  | 5.2 | 42.6 | 37.0 | 37.2 | 41.1 | 12.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mask (16698) | 29.2 |  |  | 5.2 | 34.4 | 30.6 | 28.5 | 31.4 | 10.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Crown (16693) | 27.0 |  |  | 5.2 | 32.2 | 28.6 | 26.9 | 29.7 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Crown (16686) | 23.8 |  |  | 5.2 | 28.9 | 25.6 | 24.6 | 27.1 | 9.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | The Postmaster's Band (13390) | 23.6 |  |  | 2.0 | 25.6 | 22.2 | 21.3 | 23.7 | 6.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 134 | Twilight Cultist Cowl (20408) | 11.3 |  |  |  | 11.3 | 9.2 | 10.4 | 11.7 | 2.1 | unvalued: set not in the sim |  |
| 141 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 48.5 |  |  |  | 48.5 | 40.5 | 40.2 | 45.2 | 7.0 | top |  |
| 2 | Talisman of Evasion (13177) | 39.0 |  |  |  | 39.0 | 30.1 | 32.5 | 38.9 | 5.3 | top, guide |  |
| 3 | Medallion of Grand Marshal Morris (13091) | 38.7 |  |  |  | 38.7 | 29.5 | 31.7 | 37.6 | 3.3 | top, guide |  |
| 4 | Evil Eye Pendant (18381) | 37.9 |  |  |  | 37.9 | 29.0 | 27.9 | 36.6 | 5.5 | top, guide |  |
| 5 | Great Bear's Mark (278323) | 36.3 |  |  |  | 36.3 | 23.3 | 24.3 | 33.5 | 9.5 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 33.2 |  |  |  | 33.2 | 28.9 | 21.6 | 29.0 | 8.2 | top, guide |  |
| 7 | Horn of Ve'han (275736) | 33.0 |  |  |  | 33.0 | 26.6 | 21.0 | 31.6 | 4.4 | top, guide |  |
| 8 | Hunter's Trophy (278980) | 33.0 |  |  |  | 33.0 | 28.3 | 16.3 | 30.1 | 6.9 | top, current | yes |
| 9 | Verek's Collar (11755) | 29.8 |  |  |  | 29.8 | 24.6 | 26.0 | 28.9 | 4.7 | top |  |
| 10 | Mark of Captivity (287024) | 28.8 |  |  |  | 28.8 | 23.7 | 22.9 | 26.6 | 4.0 | top |  |
| 11 | Scout's Medallion (19534) | 27.1 |  |  |  | 27.1 | 23.3 | 17.3 | 23.3 | 5.2 | top |  |
| 12 | Skywarden Pendant (278298) | 26.5 |  |  |  | 26.5 | 22.7 | 14.1 | 23.9 | 6.8 | top |  |
| 13 | Artifact Seeker's Pendant (277202) | 25.6 |  |  |  | 25.6 | 23.0 | 17.6 | 21.6 | 5.7 | top |  |
| 14 | Locket of Forbidden Love (279498) | 25.6 |  |  |  | 25.6 | 15.6 | 13.9 | 21.7 | 11.4 | top |  |
| 15 | Prismatic Pendant of the Defender (12048, suffix 990423) | 25.6 |  |  |  | 25.6 | 21.0 | 19.8 | 23.1 | 2.6 | top |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 697) | 13.7 |  |  |  | 13.7 | 11.8 | 8.8 | 12.5 | 4.8 | top |  |
| 16 | Vermilion Necklace of the Defender (12027, suffix 990424) | 24.5 |  |  |  | 24.5 | 20.0 | 19.0 | 22.2 | 2.4 | top |  |
| 17 | Granite Necklace of the Defender (12036, suffix 990424) | 24.5 |  |  |  | 24.5 | 20.0 | 19.0 | 22.2 | 2.4 | top |  |
| 18 | Jungle Necklace of the Defender (12046, suffix 990424) | 24.5 |  |  |  | 24.5 | 20.0 | 19.0 | 22.2 | 2.4 | top |  |
| 19 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 23.4 |  |  |  | 23.4 | 19.0 | 18.3 | 21.3 | 2.3 | top |  |
| 20 | Obsidian Pendant of the Defender (12035, suffix 990244) | 23.4 |  |  |  | 23.4 | 19.0 | 18.3 | 21.3 | 2.3 | top |  |
| 21 | Swamp Pendant of the Defender (12045, suffix 990244) | 23.4 |  |  |  | 23.4 | 19.0 | 18.3 | 21.3 | 2.3 | top |  |
| 22 | Onyxia Tooth Pendant (18404) | 23.2 |  |  |  | 23.2 | 20.5 | 12.9 | 20.4 | 6.7 | top |  |
| 23 | Drake Tooth Necklace (21531) | 22.9 |  |  |  | 22.9 | 15.2 | 9.1 | 21.6 | 1.6 | top |  |
| 24 | Selenium Chain of the Defender (12025, suffix 990245) | 22.3 |  |  |  | 22.3 | 18.0 | 17.5 | 20.5 | 2.2 | top |  |
| 25 | Marble Necklace of the Defender (12034, suffix 990245) | 22.3 |  |  |  | 22.3 | 18.0 | 17.5 | 20.5 | 2.2 | top |  |
| 26 | Gorget of Remorse (278475) | 22.1 |  |  |  | 22.1 | 12.5 | 10.2 | 19.9 | 10.1 | top |  |
| 27 | Woven Ivy Necklace (19159) | 21.7 |  |  |  | 21.7 | 19.3 | 14.6 | 18.5 | 4.8 | top |  |
| 34 | Conqueror's Medallion (12059) | 19.2 |  |  |  | 19.2 | 17.5 | 13.5 | 16.3 | 4.7 | top |  |
| 37 | Eskhandar's Collar (18205) | 16.9 |  |  | 0.9 | 17.8 | 17.2 | 14.1 | 14.3 | 6.9 | top |  |
| 42 | Whisperchain Amulet (278453) | 16.6 |  |  |  | 16.6 | 15.6 | 12.7 | 12.9 | 4.9 | top |  |
| 46 | Riptide Pendant (278933) | 15.9 |  |  |  | 15.9 | 15.7 | 12.9 | 12.9 | 7.1 | top |  |
| 49 | Beads of Ogre Might (22150) | 14.7 |  |  |  | 14.7 | 13.5 | 7.5 | 13.7 | 4.5 | guide |  |
| 67 | Lei of Lilies (1315) | 10.9 |  |  |  | 10.9 | 10.0 | 7.7 | 8.7 | 1.4 | unvalued: unmodelled use |  |
| 88 | Seed of Unreason (278271) | 4.9 |  |  |  | 4.9 | 5.6 | 5.1 | 4.1 | 5.8 | top |  |
| 90 | Mark of Fordring (15411) | 4.1 |  |  |  | 4.1 | 4.6 | 4.3 | 3.3 | 4.7 | top |  |

## shoulder (38 of 1120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 101.1 |  |  | 8.9 | 110.0 | 90.9 | 86.3 | 104.6 | 25.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 100.9 |  |  |  | 100.9 | 82.4 | 80.8 | 95.7 | 15.8 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 87.0 |  |  | 8.9 | 95.8 | 79.4 | 75.7 | 91.2 | 22.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 87.6 |  |  |  | 87.6 | 63.5 | 67.7 | 84.2 | 18.7 | top |  |
| 5 | Premier General's Dragonhide Epaulets (272516) | 74.8 |  |  | 10.8 | 85.6 | 76.0 | 69.5 | 78.6 | 24.8 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Defiler's Leather Shoulders (20194) | 79.3 |  |  | 2.9 | 82.1 | 71.3 | 64.2 | 75.8 | 18.5 | top, guide |  |
| 7 | Feralheart Pauldrons (226798) | 76.0 |  |  | 5.2 | 81.2 | 68.8 | 66.3 | 76.6 | 18.2 | top, guide |  |
| 8 | Premier General's Wyrmhide Epaulets (273407) | 67.4 |  |  | 10.8 | 78.2 | 69.6 | 65.1 | 71.7 | 20.8 | top |  |
| 9 | Defiler's Lizardhide Shoulders (20175) | 72.8 |  |  | 2.9 | 75.7 | 66.0 | 60.4 | 70.0 | 17.2 | top |  |
| 10 | Spaulders of Lost Paths (278421) | 74.6 |  |  |  | 74.6 | 61.0 | 49.8 | 70.5 | 13.4 | top |  |
| 11 | Grovekeeper Mantle (280993) | 71.2 |  |  | 2.4 | 73.7 | 62.1 | 55.5 | 68.9 | 16.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Darkspear Pauldrons (272105) | 70.7 |  |  |  | 70.7 | 59.7 | 52.9 | 65.2 | 16.0 | top, guide |  |
| 13 | Premier General's Kodohide Epaulets (273415) | 59.5 |  |  | 10.8 | 70.3 | 62.4 | 58.6 | 64.7 | 20.1 | top |  |
| 14 | Twin Fang Mantle (278660) | 66.3 |  |  |  | 66.3 | 56.9 | 50.1 | 62.3 | 15.6 | top |  |
| 15 | Grovekeeper Mantle (273890) | 61.2 |  |  | 2.4 | 63.7 | 53.7 | 48.2 | 59.7 | 14.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Spaulders (16708) | 57.4 |  |  | 5.2 | 62.6 | 53.0 | 47.0 | 59.0 | 16.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Wyrmtongue Shoulders (13358) | 59.5 |  |  |  | 59.5 | 49.7 | 44.1 | 55.5 | 11.7 | top |  |
| 18 | Golden Mantle of the Dawn (19058) | 59.4 |  |  |  | 59.4 | 51.3 | 46.1 | 54.4 | 12.4 | top |  |
| 19 | Grovekeeper Shoulderpads (280999) | 52.8 |  |  | 5.0 | 57.7 | 44.9 | 43.3 | 55.3 | 13.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 57.4 |  |  |  | 57.4 | 49.0 | 44.1 | 52.6 | 9.6 | top, guide |  |
| 21 | Premier Dragonhide Spaulders (272469) | 52.0 |  |  | 4.2 | 56.2 | 49.3 | 45.6 | 51.9 | 14.5 | top |  |
| 22 | Feralheart Epaulets (226790) | 50.1 |  |  | 5.2 | 55.2 | 48.0 | 45.3 | 52.0 | 17.1 | top |  |
| 24 | Premier Wyrmhide Shoulders (273387) | 50.3 |  |  | 3.6 | 53.9 | 47.2 | 44.5 | 49.5 | 11.2 | top |  |
| 28 | Grovekeeper Pauldrons (280976) | 51.9 |  |  |  | 51.9 | 42.2 | 39.7 | 49.3 | 7.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Grovekeeper Shoulderpads (273886) | 46.4 |  |  | 5.0 | 51.4 | 39.7 | 38.4 | 49.3 | 12.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Stormshroud Shoulders (15058) | 49.5 |  |  | 0.4 | 49.8 | 42.5 | 44.1 | 47.6 | 10.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Premier Kodohide Shoulders (272642) | 44.8 |  |  | 3.6 | 48.4 | 42.2 | 40.0 | 44.6 | 10.8 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 44 | Feralheart Spaulders (226778) | 41.6 |  |  | 5.2 | 46.7 | 40.2 | 36.2 | 45.5 | 12.9 | top |  |
| 49 | Grovekeeper Pauldrons (273894) | 45.5 |  |  |  | 45.5 | 37.0 | 34.8 | 43.2 | 6.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Truestrike Shoulders (12927) | 43.7 |  |  |  | 43.7 | 37.3 | 31.1 | 43.0 | 10.0 | guide |  |
| 54 | Feralheart Mantle (226785) | 37.6 |  |  | 5.2 | 42.8 | 37.0 | 36.8 | 40.9 | 11.6 | set partner |  |
| 62 | Defias Enforcer's Shoulderpads (276741) | 38.3 |  |  |  | 38.3 | 33.6 | 32.4 | 35.6 | 9.4 | unvalued: set not in the sim |  |
| 64 | Wildheart Spaulders (16718) | 32.7 |  |  | 5.2 | 37.9 | 32.7 | 33.0 | 36.6 | 11.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Necropile Mantle (14633) | 30.3 |  |  | 5.0 | 35.4 | 31.6 | 28.9 | 31.9 | 9.7 | set partner |  |
| 84 | Dreadmist Mantle (16701) | 26.9 |  |  | 5.2 | 32.0 | 28.6 | 26.6 | 29.3 | 9.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Mantle (16689) | 18.1 |  |  | 5.2 | 23.3 | 20.5 | 20.4 | 22.3 | 8.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Mantle (16695) | 15.9 |  |  | 5.2 | 21.1 | 18.5 | 18.8 | 20.5 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Twilight Cultist Mantle (20406) | 10.4 |  |  |  | 10.4 | 8.5 | 9.5 | 10.8 | 2.0 | unvalued: set not in the sim |  |

## back (35 of 1479 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 51.1 |  |  |  | 51.1 | 43.2 | 36.7 | 47.4 | 8.3 | top, current | yes |
| 2 | Shifting Cloak (18511) | 47.5 |  |  |  | 47.5 | 39.7 | 36.5 | 44.6 | 8.9 | top |  |
| 3 | Redoubt Cloak (18495) | 46.3 |  |  |  | 46.3 | 37.4 | 37.4 | 43.5 | 5.2 | top, guide |  |
| 4 | Cloak of the Verdant Conclave (278446) | 45.9 |  |  |  | 45.9 | 25.3 | 31.4 | 45.2 | 12.9 | top |  |
| 5 | Omenfur Pelt (278962) | 45.9 |  |  |  | 45.9 | 38.6 | 27.5 | 42.6 | 9.5 | top, guide |  |
| 6 | Cloak of Warding (18413) | 42.1 |  |  |  | 42.1 | 34.5 | 35.5 | 40.3 | 4.1 | top, guide |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 38.6 |  |  |  | 38.6 | 34.0 | 28.9 | 34.2 | 7.3 | top, guide |  |
| 8 | Cloak of the Unerring (278412) | 38.3 |  |  |  | 38.3 | 33.5 | 25.6 | 35.7 | 9.8 | top |  |
| 9 | Stalwart Cloak (272415) | 37.4 |  |  |  | 37.4 | 32.9 | 25.7 | 34.0 | 5.6 | top, guide |  |
| 10 | Bloodmoon Cloak (12967) | 36.1 |  |  |  | 36.1 | 30.5 | 28.5 | 32.7 | 4.6 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 36.0 |  |  |  | 36.0 | 31.4 | 26.5 | 32.4 | 8.5 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 35.2 |  |  |  | 35.2 | 29.8 | 24.6 | 31.7 | 6.9 | top |  |
| 13 | Phantom Commander Cloak (278259) | 35.0 |  |  |  | 35.0 | 28.9 | 24.0 | 32.8 | 8.6 | top |  |
| 14 | The Emperor's New Cape (11930) | 33.9 |  |  |  | 33.9 | 29.4 | 24.6 | 29.7 | 5.7 | top |  |
| 15 | Predator's Shroud (287044) | 33.7 |  |  |  | 33.7 | 29.4 | 24.6 | 29.8 | 6.7 | top |  |
| 16 | Premier Sergeant's Cape (272589) | 32.6 |  |  |  | 32.6 | 29.0 | 25.5 | 28.4 | 4.2 | top |  |
| 17 | Premier Sergeant's Cape (272699) | 32.6 |  |  |  | 32.6 | 29.0 | 25.5 | 28.4 | 4.2 | top |  |
| 18 | Master's Cloak of the Defender (10249, suffix 990424) | 31.5 |  |  |  | 31.5 | 25.7 | 25.5 | 29.4 | 3.7 | top |  |
| 19 | Adventurer's Cape of the Defender (10258, suffix 990424) | 31.5 |  |  |  | 31.5 | 25.7 | 25.5 | 29.4 | 3.7 | top |  |
| 20 | Masterwork Cape of the Defender (10267, suffix 990424) | 31.5 |  |  |  | 31.5 | 25.7 | 25.5 | 29.4 | 3.7 | top |  |
| 21 | Supreme Cape of the Defender (15437, suffix 990424) | 31.5 |  |  |  | 31.5 | 25.7 | 25.5 | 29.4 | 3.7 | top |  |
| 22 | Hide of Mongress (284197) | 30.4 |  |  |  | 30.4 | 24.2 | 24.9 | 29.0 | 3.4 | top |  |
| 23 | Stoneshield Cloak (12551) | 30.2 |  |  |  | 30.2 | 26.8 | 24.6 | 27.1 | 3.5 | top |  |
| 31 | Cloak of the Tidemistress (276737) | 30.0 |  |  |  | 30.0 | 26.5 | 21.6 | 26.8 | 4.3 | top |  |
| 33 | Phantasmal Cloak (18689) | 29.8 |  |  |  | 29.8 | 26.9 | 24.2 | 26.7 | 5.9 | top |  |
| 34 | Deathguard's Cloak (20068) | 29.3 |  |  |  | 29.3 | 26.0 | 22.8 | 26.6 | 7.5 | top |  |
| 35 | Eskhandar's Pelt (18204) | 28.2 |  |  | 0.9 | 29.1 | 26.0 | 20.4 | 26.8 | 9.2 | top |  |
| 42 | Drape of the Black Thorn (278215) | 28.6 |  |  |  | 28.6 | 26.2 | 23.5 | 24.9 | 8.5 | top |  |
| 44 | Fel Cape (279269) | 28.4 |  |  |  | 28.4 | 25.5 | 22.7 | 24.3 | 6.3 | top |  |
| 51 | Premier Sergeant's Cloak (272578) | 26.6 |  |  |  | 26.6 | 23.0 | 19.8 | 24.2 | 6.3 | top |  |
| 52 | Premier Sergeant's Cloak (272698) | 26.6 |  |  |  | 26.6 | 23.0 | 19.8 | 24.2 | 6.3 | top |  |
| 63 | Cape of the Black Baron (13340) | 25.9 |  |  |  | 25.9 | 21.7 | 18.6 | 24.6 | 7.2 | top |  |
| 71 | Howler's Furs (272414) | 24.4 |  |  |  | 24.4 | 21.5 | 16.2 | 23.4 | 6.6 | top, guide |  |
| 80 | Chromatic Cloak (18509) | 22.1 |  |  |  | 22.1 | 19.7 | 18.3 | 19.3 | 6.3 | top |  |
| 86 | Drape of the Black March (278917) | 21.5 |  |  |  | 21.5 | 19.3 | 18.4 | 18.8 | 6.7 | top |  |

## chest (39 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 120.2 |  |  | 8.9 | 129.0 | 106.6 | 101.1 | 122.8 | 29.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Dreambound Husk (278429) | 119.0 |  |  |  | 119.0 | 97.7 | 97.4 | 114.6 | 22.6 | top |  |
| 3 | Feralheart Armor (226804) | 110.0 |  |  | 5.2 | 115.1 | 98.7 | 92.8 | 107.0 | 24.1 | top, guide |  |
| 4 | Grovekeeper Leathers (280994) | 98.8 |  |  | 2.4 | 101.3 | 84.6 | 75.1 | 95.1 | 22.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 5 | Tunic of the Restless (278449) | 100.1 |  |  |  | 100.1 | 83.9 | 70.3 | 94.1 | 20.4 | top |  |
| 6 | Premier Warlord's Dragonhide Hauberk (272514) | 84.9 |  |  | 10.8 | 95.7 | 85.6 | 80.2 | 87.3 | 28.5 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 7 | Breastplate of Bloodthirst (12757) | 95.5 |  |  |  | 95.5 | 81.1 | 68.4 | 89.4 | 21.3 | top |  |
| 8 | Scarletfang Vest (278935) | 89.0 |  |  |  | 89.0 | 64.6 | 54.3 | 87.6 | 23.7 | top |  |
| 9 | Premier Warlord's Wyrmhide Hauberk (273405) | 78.2 |  |  | 10.8 | 89.0 | 78.9 | 74.8 | 81.5 | 25.5 | top |  |
| 10 | Songbird Blouse (13378) | 88.9 |  |  |  | 88.9 | 73.6 | 71.5 | 84.1 | 15.5 | top, guide |  |
| 11 | Premier Warlord's Kodohide Hauberk (273413) | 76.2 |  |  | 10.8 | 87.0 | 76.6 | 72.5 | 80.3 | 22.9 | top |  |
| 12 | Vest of the Lightless Sky (278509) | 83.3 |  |  |  | 83.3 | 71.8 | 62.9 | 78.4 | 22.8 | top |  |
| 13 | Shadowcraft Tunic (16721) | 77.9 |  |  | 5.2 | 83.1 | 70.2 | 60.8 | 78.7 | 20.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Ghansurok Hide Tunic (275708) | 82.4 |  |  |  | 82.4 | 65.3 | 56.1 | 78.3 | 14.3 | top |  |
| 15 | Grovekeeper Vest (281000) | 77.0 |  |  | 5.0 | 81.9 | 67.8 | 59.4 | 78.9 | 17.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Dawn Armor (252483) | 80.4 |  |  |  | 80.4 | 66.3 | 56.5 | 77.1 | 19.6 | top |  |
| 17 | Hyena Hide Jerkin (18478) | 79.8 |  |  |  | 79.8 | 64.5 | 63.3 | 76.5 | 12.5 | top |  |
| 18 | Feralheart Tunic (226795) | 72.9 |  |  | 5.2 | 78.0 | 67.9 | 63.3 | 72.8 | 23.3 | top |  |
| 19 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 73.5 |  |  |  | 73.5 | 61.1 | 61.4 | 70.0 | 12.1 | top |  |
| 20 | Supreme Breastplate of the Champion (15442, suffix 990595) | 73.5 |  |  |  | 73.5 | 61.1 | 61.4 | 70.0 | 12.1 | top |  |
| 21 | Mighty Tunic of the Champion (10151, suffix 990575) | 71.9 |  |  |  | 71.9 | 59.6 | 60.1 | 68.6 | 11.8 | top |  |
| 22 | Grovekeeper Chestguard (280974) | 71.5 |  |  |  | 71.5 | 58.5 | 55.1 | 67.7 | 11.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 23 | Feralheart Embrace (226783) | 66.2 |  |  | 5.2 | 71.4 | 62.1 | 60.5 | 67.0 | 15.1 | top |  |
| 24 | Nightshade Tunic of the Champion (10220, suffix 990575) | 71.4 |  |  |  | 71.4 | 59.2 | 59.6 | 68.0 | 11.7 | top |  |
| 29 | Defias Enforcer's Chest (287020) | 66.4 |  |  |  | 66.4 | 56.1 | 50.7 | 62.4 | 15.1 | top, unvalued: set not in the sim |  |
| 30 | Premier Dragonhide Breastplate (272472) | 61.9 |  |  | 4.2 | 66.0 | 58.3 | 55.2 | 60.8 | 16.9 | top |  |
| 35 | Premier Wyrmhide Chestpiece (273384) | 59.9 |  |  | 3.6 | 63.5 | 55.5 | 52.6 | 58.2 | 14.3 | set partner |  |
| 37 | Premier Kodohide Chestpiece (272626) | 58.9 |  |  | 3.6 | 62.5 | 54.4 | 51.6 | 57.7 | 13.0 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 41 | Timbermaw Tunic (252484) | 60.9 |  |  |  | 60.9 | 52.1 | 50.3 | 59.2 | 19.7 | top, guide |  |
| 46 | Feralheart Vest (226776) | 53.0 |  |  | 5.2 | 58.2 | 46.5 | 47.1 | 55.6 | 14.6 | set partner |  |
| 48 | Cadaverous Armor (14637) | 52.9 |  |  | 4.2 | 57.1 | 49.9 | 51.1 | 56.1 | 17.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 57 | Wildheart Vest (16706) | 45.9 |  |  | 5.2 | 51.1 | 43.8 | 44.2 | 49.1 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Stormshroud Armor (15056) | 44.8 |  |  | 0.4 | 45.2 | 38.0 | 43.0 | 45.0 | 12.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 89 | Necropile Robe (14626) | 39.8 |  |  | 5.0 | 44.8 | 39.8 | 36.4 | 40.4 | 11.2 | set partner |  |
| 91 | Dreadmist Robe (16700) | 38.5 |  |  | 5.2 | 43.6 | 36.9 | 34.5 | 39.8 | 11.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Robe (16690) | 30.3 |  |  | 5.2 | 35.4 | 31.2 | 29.9 | 33.0 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Tunic (13388) | 29.9 |  |  | 2.0 | 31.9 | 27.7 | 26.4 | 29.5 | 7.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Magister's Robes (16688) | 25.9 |  |  | 5.2 | 31.1 | 27.2 | 26.8 | 29.5 | 9.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 13.9 |  |  |  | 13.9 | 11.2 | 12.7 | 14.3 | 2.6 | unvalued: set not in the sim |  |

## wrist (31 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 56.6 |  |  |  | 56.6 | 40.3 | 42.6 | 53.9 | 12.1 | top |  |
| 2 | Nightwarden Bindings (278977) | 55.9 |  |  |  | 55.9 | 46.8 | 35.4 | 52.8 | 11.6 | top, current | yes |
| 3 | Feralheart Wristguards (226796) | 47.9 |  |  | 5.2 | 53.1 | 45.6 | 43.1 | 49.5 | 13.5 | top, guide |  |
| 4 | Destructive Bindings (278948) | 52.7 |  |  |  | 52.7 | 41.3 | 35.2 | 45.6 | 12.5 | top |  |
| 5 | Magistrate's Cuffs (18726) | 51.3 |  |  |  | 51.3 | 41.4 | 42.0 | 48.7 | 6.1 | top |  |
| 6 | Stillwind's Bindings (278502) | 50.7 |  |  |  | 50.7 | 42.6 | 34.1 | 47.6 | 10.1 | top |  |
| 7 | Premier Legionnaire's Dragonhide Bracers (272518) | 48.9 |  |  |  | 48.9 | 42.9 | 37.7 | 44.0 | 10.0 | top |  |
| 8 | Forest Stalker's Bracers (19587) | 46.7 |  |  |  | 46.7 | 39.7 | 34.4 | 43.3 | 11.0 | top |  |
| 9 | Bands of the Abyss (278435) | 44.6 |  |  |  | 44.6 | 37.7 | 33.2 | 41.5 | 9.9 | top |  |
| 10 | Malefic Bracers (18700) | 43.2 |  |  |  | 43.2 | 36.4 | 33.3 | 39.4 | 6.6 | top, guide |  |
| 11 | Shadowcraft Bracers (16710) | 36.6 |  |  | 5.2 | 41.7 | 35.8 | 31.8 | 39.0 | 12.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Forest Stalker's Bracers (19589) | 41.1 |  |  |  | 41.1 | 34.9 | 30.2 | 38.1 | 9.6 | top |  |
| 13 | War Painted Cuffs (277222) | 40.4 |  |  |  | 40.4 | 32.1 | 33.6 | 39.0 | 4.8 | top |  |
| 14 | Premier Legionnaire's Wyrmhide Bracers (273409) | 40.3 |  |  |  | 40.3 | 35.3 | 31.9 | 35.9 | 6.2 | top |  |
| 15 | Feralheart Bands (226788) | 34.5 |  |  | 5.2 | 39.7 | 34.9 | 32.0 | 37.2 | 13.2 | top |  |
| 16 | Premier Legionnaire's Kodohide Bracers (273417) | 39.2 |  |  |  | 39.2 | 34.2 | 31.1 | 35.1 | 6.1 | top |  |
| 17 | Yeti Hide Bracers (19113) | 39.1 |  |  |  | 39.1 | 33.8 | 29.9 | 35.5 | 7.9 | top |  |
| 18 | Wristguards of Renown (22204) | 36.7 |  |  |  | 36.7 | 31.5 | 27.9 | 33.8 | 8.2 | top |  |
| 19 | Bracers of the Eclipse (18375) | 36.3 |  |  |  | 36.3 | 31.3 | 27.8 | 33.7 | 8.5 | top |  |
| 20 | Premier Dragonhide Armguards (272582) | 35.3 |  |  |  | 35.3 | 30.9 | 27.6 | 32.0 | 6.9 | top |  |
| 21 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 34.7 |  |  |  | 34.7 | 28.9 | 28.7 | 32.8 | 5.7 | top |  |
| 22 | Mighty Armsplints of the Champion (10147, suffix 990421) | 34.5 |  |  |  | 34.5 | 28.8 | 28.5 | 32.6 | 5.6 | top |  |
| 23 | Supreme Bracers of the Champion (15436, suffix 990421) | 34.5 |  |  |  | 34.5 | 28.8 | 28.5 | 32.6 | 5.6 | top |  |
| 25 | Blackmist Armguards (12966) | 34.4 |  |  |  | 34.4 | 29.7 | 24.1 | 32.4 | 7.3 | guide |  |
| 47 | Feralheart Wraps (226775) | 23.0 |  |  | 5.2 | 28.1 | 24.7 | 24.3 | 26.8 | 9.1 | top |  |
| 48 | Feralheart Bindings (226782) | 23.0 |  |  | 5.2 | 28.1 | 24.7 | 24.3 | 26.8 | 9.1 | top |  |
| 54 | Necropile Cuffs (14629) | 20.0 |  |  | 5.0 | 25.0 | 22.6 | 20.6 | 22.6 | 8.1 | top |  |
| 68 | Dreadmist Bracers (16703) | 17.3 |  |  | 5.2 | 22.4 | 20.3 | 18.7 | 20.4 | 7.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Wildheart Bracers (16714) | 13.7 |  |  | 5.2 | 18.9 | 16.5 | 17.7 | 19.2 | 8.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Bracers (16697) | 14.0 |  |  | 5.2 | 19.1 | 17.3 | 16.3 | 17.8 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Magister's Bindings (16683) | 13.2 |  |  | 5.2 | 18.4 | 15.4 | 15.0 | 17.3 | 7.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1181 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 84.9 |  |  | 8.9 | 93.7 | 68.9 | 71.1 | 90.9 | 25.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Feralheart Grips (226802) | 78.9 |  |  | 5.2 | 84.1 | 69.7 | 71.0 | 81.4 | 18.2 | top, guide |  |
| 3 | Mooncrusher Handguards (278924) | 83.9 |  |  |  | 83.9 | 61.9 | 64.8 | 79.9 | 17.4 | top |  |
| 4 | Premier Champion's Dragonhide Gloves (272520) | 70.8 |  |  | 10.8 | 81.6 | 72.8 | 65.7 | 74.7 | 24.8 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 5 | Gloves of Bitter Service (278464) | 81.4 |  |  |  | 81.4 | 60.3 | 60.7 | 80.3 | 17.2 | top |  |
| 6 | Grovekeeper Gauntlets (273897) | 71.2 |  |  | 8.9 | 80.0 | 59.5 | 61.0 | 77.5 | 23.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Talons of the Iron Raven (279503) | 76.4 |  |  |  | 76.4 | 48.0 | 53.7 | 74.9 | 22.0 | top |  |
| 8 | Grovekeeper Mitts (280997) | 68.1 |  |  | 2.4 | 70.5 | 59.0 | 51.4 | 65.8 | 16.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Raider Gloves (272099) | 69.6 |  |  |  | 69.6 | 59.2 | 51.0 | 64.1 | 15.3 | top |  |
| 10 | Quickdraw Gloves (18377) | 68.1 |  |  |  | 68.1 | 55.0 | 56.2 | 66.2 | 11.2 | top |  |
| 11 | Godhunter Grips (278390) | 66.3 |  |  |  | 66.3 | 56.8 | 48.6 | 61.8 | 15.6 | top |  |
| 12 | Premier Champion's Wyrmhide Gloves (273411) | 54.8 |  |  | 10.8 | 65.6 | 58.6 | 54.4 | 59.9 | 19.3 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 65.2 |  |  |  | 65.2 | 55.9 | 49.8 | 60.1 | 16.7 | top |  |
| 14 | Premier Champion's Kodohide Gloves (273419) | 52.7 |  |  | 10.8 | 63.4 | 56.6 | 52.8 | 58.1 | 19.1 | top |  |
| 15 | Grovekeeper Mitts (273889) | 59.7 |  |  | 2.4 | 62.2 | 52.0 | 45.4 | 58.0 | 14.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 61.7 |  |  |  | 61.7 | 52.9 | 46.9 | 56.3 | 10.3 | top |  |
| 16 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 61.7 |  |  |  | 61.7 | 53.0 | 47.0 | 56.2 | 10.1 | top, guide |  |
| 17 | Plaguebat Fur Gloves (18744) | 60.8 |  |  |  | 60.8 | 50.0 | 47.0 | 57.0 | 10.4 | top |  |
| 18 | Raider Gloves (272100) | 59.2 |  |  |  | 59.2 | 50.2 | 43.5 | 54.6 | 13.1 | top, guide |  |
| 19 | Stonebark Gauntlets (18344) | 56.3 |  |  |  | 56.3 | 43.9 | 36.7 | 53.3 | 8.8 | top |  |
| 20 | Vaelorian's Clutches (278264) | 55.2 |  |  |  | 55.2 | 46.8 | 42.2 | 51.6 | 12.1 | top |  |
| 21 | Premier Dragonhide Grips (272614) | 49.3 |  |  | 4.2 | 53.4 | 47.1 | 42.7 | 48.9 | 14.0 | top |  |
| 23 | Grovekeeper Grips (281003) | 48.3 |  |  | 5.0 | 53.3 | 44.4 | 41.2 | 50.3 | 12.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Shadowcraft Gloves (16712) | 46.6 |  |  | 5.2 | 51.7 | 44.7 | 40.7 | 48.5 | 15.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Feralheart Fists (226793) | 45.5 |  |  | 5.2 | 50.7 | 44.0 | 40.5 | 47.7 | 15.7 | top |  |
| 26 | Grovekeeper Handguards (280965) | 50.2 |  |  |  | 50.2 | 41.6 | 38.3 | 46.4 | 9.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 34 | Grovekeeper Grips (273885) | 42.5 |  |  | 5.0 | 47.4 | 39.7 | 36.8 | 44.8 | 11.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 37 | Premier Wyrmhide Gauntlets (273382) | 42.1 |  |  | 3.6 | 45.7 | 40.2 | 37.3 | 41.6 | 10.2 | set partner |  |
| 39 | Grovekeeper Handguards (273893) | 44.3 |  |  |  | 44.3 | 36.9 | 34.0 | 40.9 | 8.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Premier Kodohide Gauntlets (272464) | 39.9 |  |  | 3.6 | 43.5 | 38.2 | 35.8 | 39.9 | 9.9 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 49 | Cadaverous Gloves (14640) | 36.1 |  |  | 4.2 | 40.4 | 36.1 | 35.2 | 38.5 | 13.3 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 58 | Devilsaur Gauntlets (15063) | 32.6 |  |  | 5.0 | 37.7 | 33.9 | 33.4 | 35.4 | 14.7 | top |  |
| 63 | Feralheart Hands (226777) | 31.5 |  |  | 5.2 | 36.7 | 31.9 | 31.4 | 34.8 | 10.5 | set partner |  |
| 66 | Feralheart Gauntlets (226784) | 30.4 |  |  | 5.2 | 35.6 | 30.9 | 30.7 | 33.9 | 10.3 | set partner |  |
| 71 | Dreadmist Wraps (16705) | 28.6 |  |  | 5.2 | 33.8 | 29.9 | 23.9 | 31.7 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Stormshroud Gloves (21278) | 26.5 |  |  | 0.4 | 26.9 | 22.5 | 20.5 | 27.2 | 7.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Wildheart Gloves (16717) | 18.9 |  |  | 5.2 | 24.1 | 20.4 | 22.4 | 24.6 | 8.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Gloves (16684) | 18.1 |  |  | 5.2 | 23.3 | 20.8 | 19.9 | 21.8 | 8.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Gloves (16692) | 18.1 |  |  | 5.2 | 23.3 | 20.7 | 19.9 | 21.8 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 105.4 |  |  |  | 105.4 | 84.7 | 81.5 | 100.5 | 17.1 | top, current | yes |
| 2 | Feralheart Waistguard (226797) | 71.5 |  |  | 5.2 | 76.7 | 64.1 | 62.0 | 72.5 | 17.1 | top, guide |  |
| 3 | Lover's Guile (278965) | 69.6 |  |  |  | 69.6 | 59.3 | 47.5 | 65.0 | 15.6 | top |  |
| 4 | Veilpiercer Girdle (280070) | 68.2 |  |  |  | 68.2 | 54.5 | 54.7 | 65.4 | 9.2 | top |  |
| 5 | Premier Legionnaire's Dragonhide Belt (272521) | 63.6 |  |  |  | 63.6 | 55.6 | 48.8 | 57.2 | 13.0 | top |  |
| 6 | Dinosaur Hide Belt (287040) | 61.1 |  |  |  | 61.1 | 52.8 | 46.5 | 55.0 | 9.7 | top, guide |  |
| 7 | Nagmara's Whipping Belt (11866) | 60.8 |  |  |  | 60.8 | 48.9 | 50.6 | 58.5 | 8.5 | top |  |
| 8 | Shifter's Belt (272396) | 59.2 |  |  |  | 59.2 | 50.3 | 43.4 | 54.7 | 13.9 | top, guide |  |
| 9 | Vosh'gajin's Strand (13962) | 55.9 |  |  |  | 55.9 | 45.1 | 49.8 | 55.1 | 9.7 | top |  |
| 10 | Moonsplitter Cord (278308) | 52.7 |  |  |  | 52.7 | 43.7 | 35.7 | 50.4 | 14.0 | top |  |
| 11 | Premier Legionnaire's Wyrmhide Belt (273412) | 52.5 |  |  |  | 52.5 | 45.9 | 41.4 | 46.7 | 8.1 | top |  |
| 12 | Feralheart Girdle (226789) | 46.5 |  |  | 5.2 | 51.7 | 44.9 | 38.7 | 49.1 | 15.8 | top, guide |  |
| 13 | Belt of the Trickster (22325) | 51.0 |  |  |  | 51.0 | 42.7 | 36.9 | 47.2 | 10.2 | top |  |
| 14 | Frostbite Girdle (14502) | 50.8 |  |  |  | 50.8 | 43.3 | 37.8 | 46.4 | 9.8 | top |  |
| 15 | Hivethrasher's Girdle (275614) | 50.3 |  |  |  | 50.3 | 42.5 | 36.8 | 45.5 | 7.9 | top, guide |  |
| 16 | Premier Legionnaire's Kodohide Belt (273420) | 50.3 |  |  |  | 50.3 | 43.9 | 39.9 | 44.9 | 7.8 | top |  |
| 17 | Girdle of Beastial Fury (11686) | 49.6 |  |  |  | 49.6 | 41.0 | 42.1 | 48.1 | 10.0 | top |  |
| 18 | Shadowcraft Belt (16713) | 44.4 |  |  | 5.2 | 49.6 | 43.0 | 38.7 | 46.3 | 15.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Serpentine Sash (13118) | 48.6 |  |  |  | 48.6 | 41.7 | 36.5 | 44.5 | 10.4 | top |  |
| 20 | Cloudrunner Girdle (13252) | 47.7 |  |  |  | 47.7 | 40.8 | 37.6 | 45.1 | 10.4 | top, guide |  |
| 22 | Flamescarred Girdle (13526) | 46.3 |  |  |  | 46.3 | 37.6 | 38.6 | 44.4 | 6.1 | top |  |
| 23 | Adventurer's Belt of the Champion (10259, suffix 990374) | 46.3 |  |  |  | 46.3 | 38.7 | 38.2 | 43.7 | 7.5 | top |  |
| 24 | Frostwolf Leather Belt (19089) | 46.3 |  |  |  | 46.3 | 40.0 | 35.6 | 42.4 | 10.0 | top |  |
| 26 | Supreme Sash of the Champion (15434, suffix 990374) | 46.2 |  |  |  | 46.2 | 38.5 | 38.1 | 43.5 | 7.5 | top |  |
| 27 | Might of the Timbermaw (19044) | 45.5 |  |  |  | 45.5 | 39.3 | 35.0 | 42.5 | 12.0 | top |  |
| 31 | Cadaverous Belt (14636) | 39.9 |  |  | 4.2 | 44.1 | 39.1 | 38.7 | 42.2 | 13.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 40 | Winterhide Cinch (278616) | 40.5 |  |  |  | 40.5 | 29.2 | 30.5 | 37.7 | 14.2 | top |  |
| 42 | Defiler's Leather Girdle (20190) | 36.8 |  |  | 2.9 | 39.7 | 35.7 | 34.9 | 37.1 | 13.2 | top |  |
| 50 | Defiler's Lizardhide Girdle (20171) | 34.0 |  |  | 2.9 | 36.9 | 32.5 | 32.1 | 34.3 | 10.4 | top |  |
| 52 | Feralheart Cord (226780) | 31.5 |  |  | 5.2 | 36.7 | 32.1 | 31.2 | 34.5 | 10.4 | top |  |
| 53 | Feralheart Sash (226772) | 31.2 |  |  | 5.2 | 36.4 | 32.2 | 31.8 | 33.9 | 12.6 | top |  |
| 69 | Wildheart Belt (16716) | 26.6 |  |  | 5.2 | 31.8 | 27.7 | 27.4 | 30.3 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Belt (16702) | 19.4 |  |  | 5.2 | 24.6 | 21.4 | 20.2 | 22.6 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Belt (16685) | 15.1 |  |  | 5.2 | 20.2 | 17.4 | 17.1 | 19.2 | 8.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Belt (16696) | 12.7 |  |  | 5.2 | 17.8 | 15.9 | 15.8 | 17.2 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 1321 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 118.1 |  |  | 8.9 | 127.0 | 104.9 | 98.2 | 120.8 | 29.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Greatbear Legguards (278958) | 111.4 |  |  |  | 111.4 | 84.6 | 84.6 | 105.8 | 22.9 | top, guide |  |
| 3 | Grovekeeper Leggings (273896) | 101.4 |  |  | 8.9 | 110.3 | 91.2 | 85.6 | 105.1 | 26.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Premier General's Dragonhide Leggings (272517) | 99.3 |  |  | 10.8 | 110.1 | 96.6 | 91.1 | 102.7 | 30.1 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 5 | Feralheart Legguards (226799) | 103.3 |  |  | 5.2 | 108.5 | 91.1 | 87.8 | 101.9 | 22.3 | top, guide |  |
| 6 | Leggings of Forgotten Duty (278248) | 105.8 |  |  |  | 105.8 | 82.4 | 86.5 | 102.3 | 18.9 | top |  |
| 7 | Nightsaber Leggings (279488) | 100.1 |  |  |  | 100.1 | 84.9 | 70.7 | 92.1 | 18.8 | top |  |
| 8 | Outrider's Leather Pants (22740) | 99.3 |  |  |  | 99.3 | 85.3 | 74.7 | 89.7 | 19.7 | top |  |
| 9 | Warstrife Leggings (11821) | 92.5 |  |  |  | 92.5 | 76.2 | 76.7 | 88.5 | 14.7 | top, guide |  |
| 10 | Grovekeeper Kilt (280995) | 87.7 |  |  | 2.4 | 90.2 | 75.6 | 67.1 | 84.5 | 20.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Dusksong Dungarees (278294) | 89.0 |  |  |  | 89.0 | 67.4 | 62.8 | 82.3 | 23.8 | top |  |
| 12 | Premier General's Kodohide Leggings (273416) | 75.9 |  |  | 10.8 | 86.7 | 76.8 | 71.3 | 79.0 | 22.6 | top |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 86.6 |  |  |  | 86.6 | 70.3 | 67.8 | 82.0 | 13.1 | top |  |
| 14 | Premier General's Wyrmhide Leggings (273408) | 73.5 |  |  | 10.8 | 84.3 | 75.1 | 70.5 | 76.7 | 24.7 | top |  |
| 15 | Grovekeeper Kilt (273888) | 78.1 |  |  | 2.4 | 80.6 | 67.4 | 59.4 | 75.4 | 18.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Cured Staghide Leggings (276339) | 80.5 |  |  |  | 80.5 | 64.5 | 63.8 | 77.2 | 11.8 | top |  |
| 17 | Outrider's Lizardhide Pants (22741) | 79.9 |  |  |  | 79.9 | 69.6 | 63.9 | 73.7 | 16.8 | top, guide |  |
| 18 | Crypt Stalker Leggings (13531) | 75.6 |  |  |  | 75.6 | 57.5 | 55.4 | 73.8 | 10.1 | top |  |
| 19 | Leggings of the White Summit (278319) | 75.3 |  |  |  | 75.3 | 66.3 | 57.4 | 69.9 | 18.4 | top |  |
| 20 | Unbridled Leggings (18298) | 74.9 |  |  |  | 74.9 | 61.0 | 62.6 | 72.0 | 11.4 | top |  |
| 21 | Plaguehound Leggings (18736) | 74.5 |  |  |  | 74.5 | 61.9 | 51.1 | 70.6 | 15.5 | top |  |
| 22 | Shadowcraft Pants (16709) | 69.2 |  |  | 5.2 | 74.4 | 63.2 | 56.6 | 69.4 | 18.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Premier Dragonhide Trousers (272470) | 68.6 |  |  | 4.2 | 72.8 | 63.6 | 59.9 | 67.5 | 17.3 | top |  |
| 24 | Grovekeeper Trousers (281001) | 66.7 |  |  | 5.0 | 71.6 | 59.6 | 55.6 | 67.6 | 15.0 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 30 | Grovekeeper Legguards (280971) | 66.7 |  |  |  | 66.7 | 54.6 | 50.6 | 62.7 | 10.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 31 | Feralheart Trousers (226791) | 61.1 |  |  | 5.2 | 66.3 | 57.7 | 53.9 | 62.3 | 18.7 | top |  |
| 33 | Warbear Woolies (15065) | 63.2 |  |  |  | 63.2 | 54.4 | 49.2 | 59.3 | 16.5 | guide |  |
| 35 | Grovekeeper Trousers (273884) | 57.9 |  |  | 5.0 | 62.9 | 52.3 | 48.8 | 59.4 | 13.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 37 | Cadaverous Leggings (14638) | 57.0 |  |  | 4.2 | 61.2 | 54.0 | 53.0 | 58.3 | 17.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 41 | Premier Wyrmhide Leggings (273385) | 56.1 |  |  | 3.6 | 59.7 | 52.4 | 49.2 | 54.3 | 13.6 | set partner |  |
| 43 | Premier Kodohide Leggings (272627) | 55.2 |  |  | 3.6 | 58.8 | 51.3 | 48.1 | 53.8 | 12.4 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 48 | Grovekeeper Legguards (273892) | 57.9 |  |  |  | 57.9 | 47.4 | 43.8 | 54.5 | 8.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 59 | Defias Enforcer's Legguards (276746) | 51.4 |  |  |  | 51.4 | 41.9 | 35.5 | 50.5 | 11.2 | unvalued: set not in the sim |  |
| 62 | Devilsaur Leggings (15062) | 45.5 |  |  | 5.0 | 50.6 | 45.2 | 44.6 | 47.9 | 18.2 | top |  |
| 63 | Feralheart Pants (226787) | 45.3 |  |  | 5.2 | 50.4 | 43.5 | 43.1 | 47.9 | 12.9 | set partner |  |
| 65 | Wildheart Kilt (16719) | 44.5 |  |  | 5.2 | 49.7 | 43.5 | 42.9 | 47.4 | 14.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Feralheart Kilt (226779) | 43.1 |  |  | 5.2 | 48.2 | 41.5 | 41.6 | 46.2 | 12.6 | set partner |  |
| 90 | Necropile Leggings (14632) | 36.7 |  |  | 5.0 | 41.7 | 37.2 | 33.8 | 37.5 | 10.8 | set partner |  |
| 94 | Stormshroud Pants (15057) | 40.3 |  |  | 0.4 | 40.7 | 34.4 | 38.9 | 40.4 | 11.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 106 | Magister's Leggings (16687) | 31.4 |  |  | 5.2 | 36.5 | 32.0 | 27.0 | 34.7 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Dreadmist Leggings (16699) | 30.1 |  |  | 5.2 | 35.3 | 31.3 | 29.3 | 32.3 | 10.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Skirt (16694) | 26.8 |  |  | 5.2 | 32.0 | 28.3 | 26.9 | 29.7 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | The Postmaster's Trousers (13389) | 26.8 |  |  | 2.0 | 28.8 | 25.1 | 23.8 | 26.6 | 6.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (41 of 1120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 87.0 |  |  | 8.9 | 95.8 | 79.0 | 74.5 | 92.8 | 23.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 88.2 |  |  |  | 88.2 | 73.3 | 67.9 | 84.1 | 15.1 | top |  |
| 3 | Drudge Boots (21532) | 85.8 |  |  |  | 85.8 | 68.8 | 58.0 | 80.7 | 15.3 | top |  |
| 4 | Grovekeeper Treads (273899) | 75.9 |  |  | 8.9 | 84.7 | 70.0 | 66.2 | 82.2 | 21.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Premier Centurion's Dragonhide Boots (272519) | 68.3 |  |  | 10.8 | 79.1 | 70.2 | 63.8 | 72.8 | 24.7 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Grovekeeper Sandals (280996) | 74.5 |  |  | 2.4 | 77.0 | 64.1 | 55.7 | 72.0 | 17.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 7 | Feralheart Treads (226803) | 70.4 |  |  | 5.2 | 75.5 | 65.2 | 60.7 | 69.8 | 17.8 | top, guide |  |
| 8 | Boots of Hidden Tracks (278503) | 73.0 |  |  |  | 73.0 | 60.9 | 53.5 | 67.9 | 14.5 | top |  |
| 9 | Stillwater Striders (278930) | 72.8 |  |  |  | 72.8 | 61.8 | 54.2 | 66.4 | 16.0 | top |  |
| 10 | Foreststalker Treads (278480) | 70.7 |  |  |  | 70.7 | 60.4 | 53.4 | 64.2 | 15.2 | top |  |
| 11 | Ash Covered Boots (18716) | 70.5 |  |  |  | 70.5 | 58.1 | 57.3 | 67.6 | 11.7 | top, guide |  |
| 12 | Premier Centurion's Wyrmhide Boots (273410) | 57.2 |  |  | 10.8 | 68.0 | 60.5 | 56.5 | 62.3 | 19.8 | top |  |
| 13 | Grovekeeper Sandals (273891) | 64.9 |  |  | 2.4 | 67.4 | 56.1 | 48.9 | 63.1 | 15.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Boots of Ferocity (22472) | 66.0 |  |  |  | 66.0 | 54.2 | 53.1 | 63.0 | 11.8 | top, guide |  |
| 15 | Premier Centurion's Kodohide Boots (273418) | 55.0 |  |  | 10.8 | 65.8 | 58.5 | 54.9 | 60.5 | 19.5 | top |  |
| 16 | Defiler's Leather Boots (20186) | 60.2 |  |  | 2.9 | 63.1 | 54.7 | 49.5 | 58.1 | 14.2 | top |  |
| 17 | Potent Treads (279906) | 60.3 |  |  |  | 60.3 | 49.1 | 50.6 | 58.2 | 9.5 | top |  |
| 18 | Shadowcraft Boots (16711) | 54.7 |  |  | 5.2 | 59.8 | 50.8 | 44.4 | 56.3 | 16.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Grovekeeper Stompers (281002) | 54.6 |  |  | 5.0 | 59.5 | 49.4 | 42.6 | 57.3 | 13.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Defiler's Lizardhide Boots (20167) | 55.9 |  |  | 2.9 | 58.8 | 51.2 | 47.0 | 54.2 | 13.3 | top |  |
| 22 | Feralheart Walkers (226794) | 51.1 |  |  | 5.2 | 56.3 | 48.9 | 45.3 | 52.9 | 16.6 | top |  |
| 24 | Coal Miner Boots (18043) | 56.0 |  |  |  | 56.0 | 46.5 | 46.4 | 53.0 | 9.0 | top |  |
| 25 | Bramblewood Boots (22760) | 55.9 |  |  |  | 55.9 | 41.5 | 35.6 | 54.3 | 6.6 | top |  |
| 29 | Premier Dragonhide Boots (272462) | 50.4 |  |  | 4.2 | 54.5 | 48.0 | 44.0 | 50.3 | 14.6 | top |  |
| 30 | Slitherscale Boots (10801) | 54.5 |  |  |  | 54.5 | 43.9 | 45.7 | 52.7 | 7.7 | top |  |
| 31 | Cadaverous Walkers (14641) | 49.6 |  |  | 4.2 | 53.8 | 47.8 | 44.7 | 49.5 | 13.5 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 32 | Grovekeeper Stompers (273887) | 48.0 |  |  | 5.0 | 53.0 | 44.1 | 38.1 | 51.1 | 12.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 40 | Grovekeeper Boots (280967) | 49.6 |  |  |  | 49.6 | 40.4 | 37.6 | 46.9 | 7.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Premier Wyrmhide Treads (273383) | 42.8 |  |  | 3.6 | 46.4 | 40.6 | 38.2 | 42.6 | 10.4 | set partner |  |
| 54 | Premier Kodohide Treads (272606) | 41.7 |  |  | 3.6 | 45.3 | 39.6 | 37.4 | 41.7 | 10.3 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 58 | Grovekeeper Boots (273895) | 43.6 |  |  |  | 43.6 | 35.5 | 33.1 | 41.2 | 6.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 65 | Feralheart Galoshes (226774) | 34.9 |  |  | 5.2 | 40.1 | 34.7 | 34.6 | 38.3 | 11.2 | set partner |  |
| 66 | Feralheart Sandals (226781) | 34.9 |  |  | 5.2 | 40.1 | 34.7 | 34.6 | 38.3 | 11.1 | set partner |  |
| 69 | Defias Enforcer's Prowlers (287021) | 38.8 |  |  |  | 38.8 | 34.1 | 32.0 | 35.8 | 8.3 | unvalued: set not in the sim |  |
| 73 | Wildheart Boots (16715) | 31.7 |  |  | 5.2 | 36.8 | 31.9 | 31.8 | 35.2 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Sandals (16704) | 29.1 |  |  | 5.2 | 34.2 | 30.7 | 27.9 | 30.8 | 9.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Necropile Boots (14631) | 27.2 |  |  | 5.0 | 32.3 | 28.9 | 26.5 | 29.3 | 9.3 | set partner |  |
| 108 | The Postmaster's Treads (13391) | 26.2 |  |  | 2.0 | 28.1 | 24.8 | 22.7 | 25.4 | 6.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 114 | Devout Sandals (16691) | 20.3 |  |  | 5.2 | 25.5 | 22.6 | 21.7 | 23.8 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Magister's Boots (16682) | 18.1 |  |  | 5.2 | 23.3 | 20.6 | 20.1 | 22.0 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Stormcloth Boots (10039) | 19.1 |  |  |  | 19.1 | 16.6 | 15.2 | 17.1 | 2.9 | unvalued: set not in the sim |  |

## finger (38 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 54.8 |  |  |  | 54.8 | 45.6 | 43.5 | 50.1 | 6.5 | top, current | yes |
| 2 | Warden's Signet of Vigilance (275984) | 46.7 |  |  |  | 46.7 | 30.6 | 32.3 | 43.4 | 8.3 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 43.4 |  |  |  | 43.4 | 27.5 | 30.0 | 40.8 | 7.9 | top |  |
| 4 | Ring of Awareness (272409) | 40.3 |  |  |  | 40.3 | 31.9 | 32.8 | 38.5 | 5.0 | top, guide |  |
| 5 | Tracker's Signet of Vigilance (275975) | 38.1 |  |  |  | 38.1 | 23.3 | 25.8 | 35.9 | 7.4 | top |  |
| 6 | Basaltus' Seal (278269) | 36.7 |  |  |  | 36.7 | 30.4 | 29.0 | 33.6 | 5.2 | top |  |
| 7 | Band of the Steadfast Hero (22331) | 36.1 |  |  |  | 36.1 | 29.2 | 29.0 | 33.8 | 4.6 | top, guide |  |
| 8 | Gloomrunner's Ring (278426) | 35.8 |  |  |  | 35.8 | 30.8 | 18.5 | 32.2 | 7.2 | top, current | yes |
| 9 | The Uncertain Circle (278945) | 35.6 |  |  |  | 35.6 | 23.9 | 18.9 | 31.3 | 10.2 | top |  |
| 10 | Naglering (11669) | 33.1 | 0.7 |  |  | 33.8 | 27.9 | 26.9 | 31.0 | 3.7 | top, guide |  |
| 11 | Drakeclaw Band of Eluding (10795, suffix 1769) | 32.8 |  |  |  | 32.8 | 25.6 | 27.2 | 32.6 | 4.8 | top |  |
| 11 | Drakeclaw Band of the Monkey (10795, suffix 610) | 33.1 |  |  |  | 33.1 | 27.0 | 24.0 | 30.0 | 4.6 | top |  |
| 12 | Purified Loop (278927) | 32.9 |  |  |  | 32.9 | 26.5 | 25.8 | 30.3 | 3.3 | top |  |
| 13 | Ring of Demonic Potency (18315) | 32.7 |  |  |  | 32.7 | 25.8 | 26.1 | 30.8 | 3.0 | top, guide |  |
| 14 | Ring of Root and Star (278506) | 31.3 |  |  |  | 31.3 | 18.3 | 19.7 | 28.8 | 8.5 | top |  |
| 15 | Initiate's Signet of Vigilance (275971) | 30.6 |  |  |  | 30.6 | 17.0 | 20.1 | 29.3 | 6.6 | top |  |
| 16 | Ring of Binding (18813) | 30.1 |  |  |  | 30.1 | 17.9 | 19.5 | 30.2 | 4.5 | top |  |
| 17 | Ezra's Seal of Authenticity (276396) | 30.0 |  |  |  | 30.0 | 25.4 | 24.6 | 27.7 | 5.0 | top |  |
| 18 | Cutthroat's Signet (272408) | 28.9 |  |  |  | 28.9 | 24.6 | 15.2 | 26.1 | 6.1 | top, guide |  |
| 19 | Myrmidon's Signet (2246) | 28.2 |  |  |  | 28.2 | 25.6 | 19.6 | 23.6 | 6.3 | top |  |
| 20 | Ouroboros Ring (260216) | 26.5 |  |  |  | 26.5 | 24.4 | 20.3 | 22.3 | 4.0 | top, guide |  |
| 21 | Ring of Protection (15855) | 26.3 |  |  |  | 26.3 | 24.0 | 20.3 | 22.3 | 2.5 | top, guide |  |
| 22 | Band of Flesh (13373) | 26.2 |  |  |  | 26.2 | 24.0 | 19.0 | 21.8 | 4.5 | top, guide |  |
| 23 | Band of Fallen Ambition (280212) | 26.0 |  |  |  | 26.0 | 22.3 | 11.9 | 25.3 | 8.9 | top |  |
| 25 | Opal Ring of the Defender (11980, suffix 990423) | 25.6 |  |  |  | 25.6 | 21.0 | 19.8 | 23.1 | 2.6 | top |  |
| 26 | Prismatic Band of the Defender (12017, suffix 990423) | 25.6 |  |  |  | 25.6 | 21.0 | 19.8 | 23.1 | 2.6 | top |  |
| 28 | Thrall's Resolve (12544) | 25.2 |  |  |  | 25.2 | 23.2 | 19.9 | 21.7 | 3.4 | top, guide |  |
| 33 | Warden's Signet of Ferocity (275981) | 24.4 |  |  |  | 24.4 | 22.5 | 14.7 | 21.6 | 6.6 | top |  |
| 39 | Legionnaire's Band (19510) | 22.8 |  |  |  | 22.8 | 20.2 | 15.4 | 19.8 | 6.2 | top |  |
| 40 | Nighthunt Signet (278547) | 22.3 |  |  |  | 22.3 | 19.9 | 15.1 | 19.1 | 5.6 | top |  |
| 47 | Watcher's Signet of Ferocity (275976) | 21.8 |  |  |  | 21.8 | 20.1 | 12.7 | 19.4 | 5.9 | top |  |
| 54 | Don Julio's Band (19325) | 19.0 |  |  |  | 19.0 | 17.7 | 11.1 | 16.5 | 6.4 | top, guide |  |
| 55 | Ring of Last Light (278311) | 19.0 |  |  |  | 19.0 | 18.0 | 12.1 | 16.4 | 7.2 | top |  |
| 71 | Band of the Better Half (284716) | 15.5 |  |  |  | 15.5 | 5.9 | 6.9 | 14.0 | 9.4 | top |  |
| 122 | The Postmaster's Seal (13392) | 6.6 |  |  | 2.0 | 8.5 | 8.0 | 6.6 | 7.2 | 2.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 135 | Ring of Violet Diamonds (278921) | 3.1 |  |  |  | 3.1 | -4.3 | -1.4 | 3.6 | 6.1 | top |  |
| 136 | Loop of Lingering Echoes (278433) | 5.1 |  |  |  | 5.1 | 5.8 | 5.3 | 4.3 | 6.0 | top |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Lion Horn of Stormwind (14557) | 24.8 | 20.0 |  |  | 44.8 | 38.0 | 41.0 | 45.2 | 21.8 | top, guide | yes |
| 2 | Seed of Eternity (278208) | 42.0 |  |  |  | 42.0 | 32.5 | 34.0 | 40.2 | 3.7 | top |  |
| 3 | Defender's Grip Stabilizer (272440) | 40.3 |  |  |  | 40.3 | 29.2 | 34.1 | 40.9 | 3.0 | top, guide |  |
| 4 | Arena Grand Master (19024) | 11.8 | 14.7 |  |  | 26.5 | 24.3 | 26.4 | 27.0 | 16.6 | top |  |
| 5 | Onyxia Blood Talisman (18406) | 24.9 |  |  |  | 24.9 | 18.0 | 21.0 | 25.2 | 1.8 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 23.5 |  |  |  | 23.5 | 19.2 | 23.3 | 24.6 | 3.7 | top, guide: unmodelled use |  |
| 7 | Smoking Heart of the Mountain (11811) | 5.7 | 16.8 |  |  | 22.5 | 19.9 | 18.4 | 22.6 | 17.5 | top, guide |  |
| 8 | Darkmoon Card: Heroism (19287) | 0.0 | 20.1 |  |  | 20.1 | 20.1 | 20.1 | 20.1 | 20.1 | top | yes |
| 9 | Fingerbreaker Stamp (276743) | 18.6 |  |  |  | 18.6 | 13.5 | 15.7 | 18.9 | 1.4 | top |  |
| 10 | Force of Will (11810) | 12.4 | 3.8 |  |  | 16.2 | 12.8 | 14.3 | 16.4 | 4.7 | top, guide |  |
| 11 | Everlook Pathcarver (274759) | 15.2 | 0.8 |  |  | 15.9 | 8.9 | 4.4 | 16.2 | 1.2 | top |  |
| 12 | Shen'dralar Relic (277559) | 15.6 |  |  |  | 15.6 | 12.3 | 8.6 | 13.7 | 2.0 | top |  |
| 13 | Wild God's Favor (278487) | 15.2 |  |  |  | 15.2 | 8.2 | 3.7 | 15.4 | 0.4 | top |  |
| 14 | Wild God's Blessing (291869) | 15.2 |  |  |  | 15.2 | 8.2 | 3.7 | 15.4 | 0.4 | top |  |
| 15 | The Hanging Thread (278939) | 14.3 |  |  |  | 14.3 | 13.5 | 11.0 | 12.0 | 5.2 | top |  |
| 16 | Relentless Raider's Seal (272060) | 14.2 |  |  |  | 14.2 | 11.9 | 8.7 | 12.0 | 1.8 | top |  |
| 17 | Defiler's Talisman (21115) | 11.0 | 2.6 |  |  | 13.5 | 12.6 | 10.3 | 11.3 | 3.9 | top |  |
| 18 | Demon's Blood (10779) | 13.2 |  |  |  | 13.2 | 9.6 | 11.2 | 13.4 | 2.0 | top |  |
| 19 | Defiler's Talisman (20072) | 13.2 | -0.0 |  |  | 13.1 | 12.1 | 9.3 | 10.5 | 1.6 | top, guide |  |
| 20 | Vigilance Charm (18370) | 1.8 | 10.5 |  |  | 12.3 | 12.5 | 12.3 | 12.3 | 12.4 | top, guide |  |
| 21 | Smotts' Compass (4130) | 11.8 |  |  |  | 11.8 | 9.6 | 11.6 | 12.3 | 1.9 | top |  |
| 22 | Frostwolf Insignia Rank 3 (17906) | 11.8 |  |  |  | 11.8 | 9.6 | 11.6 | 12.3 | 1.9 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 4 (17907) | 11.8 |  |  |  | 11.8 | 9.6 | 11.6 | 12.3 | 1.9 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 5 (17908) | 11.8 |  |  |  | 11.8 | 9.6 | 11.6 | 12.3 | 1.9 | top, unvalued: unmodelled use |  |
| 25 | Mark of Tyranny (13966) | 11.8 | -0.3 |  |  | 11.4 | 9.2 | 11.3 | 12.0 | 1.5 | top, guide |  |
| 30 | Darkspear Voodoo Seal (272061) | 10.9 |  |  |  | 10.9 | 10.0 | 7.7 | 8.7 | 1.4 | top |  |
| 36 | Heart of Noxxion (17744) | 9.1 |  |  |  | 9.1 | 4.9 | 2.2 | 9.3 | 0.3 | unvalued: unmodelled use |  |
| 37 | Infernal Lasso (219345) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | top, current |  |
| 39 | Chained Essence of Eranikus (10455) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | top, guide |  |
| 40 | Cannonball Runner (13382) | 2.5 | 4.0 |  |  | 6.6 | 6.1 | 4.1 | 6.8 | 4.8 | top, guide |  |
| 41 | Prism of Duality (278304) | 6.0 |  |  |  | 6.0 | 4.9 | 0.1 | 6.6 | 1.7 | current |  |
| 44 | Adaptive Combat Assistant (272437) | 1.2 | 1.5 |  |  | 2.6 | -5.7 | -2.3 | 3.2 | 5.7 | top, guide |  |
| 45 | Behemoth Bones (280065) | 2.9 | 2.2 |  |  | 5.1 | 5.5 | 5.1 | 5.1 | 5.3 | top |  |
| 47 | Toy Soldier (274386) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top |  |
| 48 | Prismcharm (15867) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top |  |
| 49 | Heart of Wyrmthalak (22321) | 0.0 | 4.2 |  |  | 4.3 | 4.2 | 4.3 | 4.3 | 4.2 | top, guide |  |
| 50 | Right Tusk of Umbrinoth (280573) | 1.2 |  |  |  | 1.2 | -7.2 | -3.8 | 1.8 | 4.2 | top |  |
| 51 | Mark of the Chosen (17774) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top, guide |  |
| 52 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top, guide |  |
| 59 | Ultra-Flash Shadow Reflector (18639) | 1.0 |  |  |  | 1.0 | 0.8 | 0.9 | 1.0 | 1.5 | unvalued: unmodelled use |  |
| 62 | Bolt's Charged Eyeball (280032) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | guide |  |
| 66 | Heart of the Scale (13164) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | guide |  |
| 69 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 79 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 117 | Hand of Justice (11815) | 1.0 | -6.7 |  |  | -5.7 | -5.6 | -5.7 | -5.7 | -5.7 | guide |  |

## mainhand (66 of 931 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Halberd of Regret (278228) | 82.6 |  |  |  | 82.6 | 68.7 | 63.0 | 75.2 | 13.6 | top, top two-hand, current | yes |
| 2 | Unyielding Maul (18531) | 76.9 |  |  |  | 76.9 | 63.6 | 61.9 | 70.9 | 6.7 | top, top two-hand, guide |  |
| 3 | Ancient Verdict (278991) | 69.6 |  |  |  | 69.6 | 56.1 | 48.0 | 63.5 | 9.9 | top, top two-hand |  |
| 4 | Sorlandris, Branch of a Thousand Shapes (278477) | 50.8 |  |  |  | 50.8 | 44.7 | 33.7 | 43.9 | 12.6 | top, top two-hand |  |
| 5 | Ice Barbed Spear (19106) | 46.9 |  |  |  | 46.9 | 41.4 | 31.2 | 40.2 | 10.7 | top, top two-hand |  |
| 6 | Premier High Warlord's Pulverizer (272601) | 44.8 |  |  |  | 44.8 | 42.3 | 33.5 | 36.0 | 11.0 | top, top two-hand |  |
| 7 | Premier High Warlord's Pig Sticker (272602) | 44.8 |  |  |  | 44.8 | 42.3 | 33.5 | 36.0 | 11.0 | top, top two-hand |  |
| 8 | Headspike (10799) | 44.2 |  |  |  | 44.2 | 36.9 | 35.1 | 40.5 | 7.0 | top, top two-hand |  |
| 9 | Strataspike (278614) | 44.1 |  |  |  | 44.1 | 38.4 | 28.9 | 37.5 | 11.2 | top, top two-hand |  |
| 10 | Nature's Cull (281588) | 43.1 |  |  |  | 43.1 | 39.8 | 32.3 | 35.8 | 6.6 | top, top two-hand |  |
| 11 | Manual Crowd Pummeler (9449) | 8.3 | 34.4 |  |  | 42.7 | 42.1 | 40.4 | 42.1 | 38.7 | top, top two-hand, guide |  |
| 12 | Fierce Mauler of the Champion (15266, suffix 990575) | 42.5 |  |  |  | 42.5 | 35.8 | 33.3 | 38.4 | 6.2 | top, top two-hand |  |
| 13 | Brutehammer of the Champion (15267, suffix 990575) | 42.5 |  |  |  | 42.5 | 35.8 | 33.3 | 38.4 | 6.2 | top, top two-hand |  |
| 14 | Premier High Warlord's War Staff (272603) | 42.4 |  |  |  | 42.4 | 32.6 | 25.9 | 34.5 | 6.3 | top |  |
| 15 | Worldspine Maul (278427) | 40.9 |  |  |  | 40.9 | 38.9 | 30.9 | 33.0 | 11.0 | top, top two-hand |  |
| 16 | Thorium Poleaxe (250615) | 40.2 |  |  |  | 40.2 | 34.9 | 26.0 | 35.3 | 10.3 | top |  |
| 17 | Bear Poking Stick (274419) | 38.0 |  |  |  | 38.0 | 32.9 | 24.5 | 33.4 | 9.8 | top |  |
| 18 | Parallax (278671) | 37.2 |  |  |  | 37.2 | 26.8 | 24.5 | 23.0 | 6.1 | top |  |
| 19 | Painbringer of the Champion (15265, suffix 990546) | 37.1 |  |  |  | 37.1 | 31.4 | 28.9 | 33.3 | 5.5 | top |  |
| 20 | Tuskblade Halberd (280059) | 36.9 |  |  |  | 36.9 | 17.5 | 16.0 | 32.5 | 13.7 | top, top two-hand, guide |  |
| 21 | Magus Long Staff of the Monkey (15276, suffix 632) | 36.9 |  |  |  | 36.9 | 32.1 | 24.0 | 31.3 | 6.7 | top |  |
| 23 | Ironbark Staff (20220) | 36.6 |  |  |  | 36.6 | 34.3 | 28.9 | 29.5 | 8.6 | top |  |
| 24 | Beastslayer's Trident (279910) | 36.0 |  |  |  | 36.0 | 29.6 | 16.7 | 34.0 | 8.9 | top |  |
| 25 | Backbreaker of the Champion (15264, suffix 990516) | 36.0 |  |  |  | 36.0 | 30.4 | 28.1 | 32.4 | 5.4 | top |  |
| 26 | Soulrip Staff (278229) | 34.4 |  |  |  | 34.4 | 32.5 | 26.0 | 26.6 | 9.0 | top |  |
| 28 | Abysswalker Greathammer (280206) | 32.3 | 0.6 |  |  | 32.9 | 31.3 | 24.9 | 27.4 | 9.2 | top |  |
| 34 | Impervious Giant (11921) | 30.8 |  |  |  | 30.8 | 28.4 | 19.9 | 25.8 | 7.7 | guide |  |
| 36 | Drazhuul, Harvester of Empires (278678) | 30.1 |  |  |  | 30.1 | 27.8 | 17.1 | 27.4 | 9.3 | top |  |
| 45 | Legionite Glaive (250619) | 26.8 |  |  |  | 26.8 | 23.4 | 14.8 | 25.6 | 10.4 | top |  |
| 46 | Greenhammer (279261) | 26.8 |  |  |  | 26.8 | 23.3 | 14.5 | 23.7 | 5.1 | top one-hand, guide |  |
| 48 | The Unstoppable Force (19323) | 25.6 |  |  |  | 25.6 | 25.1 | 20.7 | 20.3 | 10.6 | top, top two-hand, guide: unmodelled chance on hit |  |
| 50 | Hammer of Thundering Hooves (280018) | 24.9 |  |  |  | 24.9 | 24.2 | 19.6 | 20.3 | 9.4 | top |  |
| 58 | Spire of the Stoneshaper (12532) | 21.9 |  |  |  | 21.9 | 20.1 | 15.5 | 17.5 | 3.0 | unvalued: unmodelled use |  |
| 60 | Scarlet Kris (5267) | 21.7 |  |  |  | 21.7 | 18.9 | 14.1 | 18.4 | 3.9 | top one-hand |  |
| 61 | Edge of Obsession (278670) | 21.6 |  |  |  | 21.6 | 18.4 | 13.6 | 18.8 | 4.4 | top one-hand |  |
| 62 | Deceit (228162) | 21.6 |  |  |  | 21.6 | 18.6 | 18.6 | 20.2 | 3.1 | top one-hand |  |
| 64 | Flame Wrath (11809) | 20.5 | 0.9 |  |  | 21.3 | 20.0 | 15.9 | 17.5 | 5.1 | guide |  |
| 67 | Stormwraith's Talon (278220) | 20.6 |  |  |  | 20.6 | 10.3 | 9.6 | 17.8 | 8.5 | top one-hand |  |
| 69 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 20.1 |  |  |  | 20.1 | 16.8 | 15.8 | 18.2 | 2.9 | top one-hand |  |
| 71 | Scout's Blade (19542) | 19.5 |  |  |  | 19.5 | 16.5 | 12.1 | 17.0 | 4.0 | top one-hand |  |
| 72 | Bagh Nakh (250618) | 19.5 |  |  |  | 19.5 | 16.5 | 12.1 | 17.0 | 4.0 | top one-hand |  |
| 73 | Timeworn Mace (18376) | 18.8 |  |  |  | 18.8 | 17.5 | 14.3 | 15.7 | 3.3 | top one-hand |  |
| 74 | Hurley's Tankard (18044) | 18.5 |  |  |  | 18.5 | 16.5 | 12.5 | 15.3 | 2.9 | top one-hand |  |
| 77 | Premier High Warlord's Razor (272596) | 18.0 |  |  |  | 18.0 | 17.2 | 13.7 | 14.5 | 5.0 | top one-hand |  |
| 78 | Premier High Warlord's Right Claw (272597) | 18.0 |  |  |  | 18.0 | 17.2 | 13.7 | 14.5 | 5.0 | top one-hand |  |
| 79 | Premier High Warlord's Bludgeon (272600) | 18.0 |  |  |  | 18.0 | 17.2 | 13.7 | 14.5 | 5.0 | top one-hand |  |
| 90 | Tooth of the Matriarch (280021) | 17.0 |  |  |  | 17.0 | 12.8 | 8.7 | 15.6 | 3.9 | top one-hand |  |
| 91 | Blesswind Hammer of the Defender (15229, suffix 990177) | 17.0 |  |  |  | 17.0 | 13.8 | 13.3 | 15.6 | 1.6 | top one-hand |  |
| 108 | Lefty's Brass Knuckle (22317) | 14.4 |  |  |  | 14.4 | 12.3 | 9.1 | 13.1 | 4.6 | top one-hand |  |
| 117 | King Mosh's Tooth (286613) | 12.9 |  |  |  | 12.9 | 11.0 | 8.1 | 11.7 | 4.0 | top one-hand |  |
| 126 | Fist of Stone (17733) | 12.0 |  |  |  | 12.0 | 11.1 | 8.5 | 9.6 | 1.5 | unvalued: unmodelled chance on hit |  |
| 169 | Fist of the Damned (10804) | 6.2 |  |  |  | 6.2 | 4.5 | 5.2 | 6.3 | 0.5 | unvalued: unmodelled chance on hit |  |
| 184 | Fist of Stone (17943) | 4.4 |  |  |  | 4.4 | 4.0 | 3.6 | 3.9 | 0.3 | unvalued: unmodelled chance on hit |  |
| 188 | Enchanted Azsharite Felbane Staff (10698) | 3.4 |  |  |  | 3.4 | 3.8 | 3.3 | 3.4 | 3.6 | unvalued: unmodelled use |  |
| 190 | Hammer of the Titans (12796) | 2.7 |  |  |  | 2.7 | 3.1 | 2.7 | 2.7 | 2.9 | unvalued: unmodelled chance on hit |  |
| 206 | Enchanted Azsharite Felbane Dagger (10697) | 1.5 |  |  |  | 1.5 | 1.7 | 1.5 | 1.5 | 1.6 | unvalued: unmodelled use |  |
| 230 | Eskhandar's Right Claw (18203) | 0.0 | -0.3 |  | 0.9 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | set partner |  |
| 249 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 250 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 251 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 253 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 255 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 256 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 257 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 258 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 261 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (41 of 724 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 23.9 |  |  |  | 23.9 | 20.8 | 15.5 | 20.3 | 4.3 | top |  |
| 1 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 13.8 |  |  |  | 13.8 | 12.0 | 9.0 | 12.7 | 5.0 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 23.9 |  |  |  | 23.9 | 20.8 | 15.5 | 20.3 | 4.3 | top |  |
| 2 | Master's Rod of the Tiger (15942, suffix 699) | 13.8 |  |  |  | 13.8 | 12.0 | 9.0 | 12.7 | 5.0 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 23.9 |  |  |  | 23.9 | 20.8 | 15.5 | 20.3 | 4.3 | top |  |
| 3 | Eternal Rod of the Tiger (15989, suffix 699) | 13.8 |  |  |  | 13.8 | 12.0 | 9.0 | 12.7 | 5.0 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 21.7 |  |  |  | 21.7 | 18.9 | 14.1 | 18.4 | 3.9 | top |  |
| 4 | Elegant Scepter of the Tiger (15940, suffix 696) | 12.6 |  |  |  | 12.6 | 10.9 | 8.2 | 11.5 | 4.5 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 21.7 |  |  |  | 21.7 | 18.9 | 14.1 | 18.4 | 3.9 | top |  |
| 5 | Bonecaster's Star of the Tiger (15986, suffix 696) | 12.6 |  |  |  | 12.6 | 10.9 | 8.2 | 11.5 | 4.5 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 21.7 |  |  |  | 21.7 | 18.9 | 14.1 | 18.4 | 3.9 | top |  |
| 6 | Astral Orb of the Tiger (15987, suffix 696) | 12.6 |  |  |  | 12.6 | 10.9 | 8.2 | 11.5 | 4.5 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 21.7 |  |  |  | 21.7 | 18.9 | 14.1 | 18.4 | 3.9 | top |  |
| 7 | Resplendent Orb of the Tiger (15988, suffix 696) | 12.6 |  |  |  | 12.6 | 10.9 | 8.2 | 11.5 | 4.5 | top |  |
| 8 | Premier High Warlord's Tome of Destruction (272685) | 20.8 |  |  |  | 20.8 | 19.1 | 14.8 | 16.6 | 2.8 | top |  |
| 9 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 19.5 |  |  |  | 19.5 | 17.0 | 12.7 | 16.6 | 3.5 | top |  |
| 9 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 11.3 |  |  |  | 11.3 | 9.8 | 7.3 | 10.4 | 4.1 | top |  |
| 10 | Duskwoven Branch of the Monkey (15936, suffix 608) | 19.5 |  |  |  | 19.5 | 17.0 | 12.7 | 16.6 | 3.5 | top |  |
| 10 | Duskwoven Branch of the Tiger (15936, suffix 693) | 11.3 |  |  |  | 11.3 | 9.8 | 7.3 | 10.4 | 4.1 | top |  |
| 11 | Mystical Orb of the Monkey (15938, suffix 608) | 19.5 |  |  |  | 19.5 | 17.0 | 12.7 | 16.6 | 3.5 | top |  |
| 11 | Mystical Orb of the Tiger (15938, suffix 693) | 11.3 |  |  |  | 11.3 | 9.8 | 7.3 | 10.4 | 4.1 | top |  |
| 12 | Councillor's Scepter of the Monkey (15939, suffix 608) | 19.5 |  |  |  | 19.5 | 17.0 | 12.7 | 16.6 | 3.5 | top |  |
| 12 | Councillor's Scepter of the Tiger (15939, suffix 693) | 11.3 |  |  |  | 11.3 | 9.8 | 7.3 | 10.4 | 4.1 | top |  |
| 13 | Opulent Scepter of the Monkey (15984, suffix 608) | 19.5 |  |  |  | 19.5 | 17.0 | 12.7 | 16.6 | 3.5 | top |  |
| 13 | Opulent Scepter of the Tiger (15984, suffix 693) | 11.3 |  |  |  | 11.3 | 9.8 | 7.3 | 10.4 | 4.1 | top |  |
| 14 | Arachnidian Branch of the Monkey (15985, suffix 608) | 19.5 |  |  |  | 19.5 | 17.0 | 12.7 | 16.6 | 3.5 | top |  |
| 14 | Arachnidian Branch of the Tiger (15985, suffix 693) | 11.3 |  |  |  | 11.3 | 9.8 | 7.3 | 10.4 | 4.1 | top |  |
| 15 | Tome of Knowledge (13385) | 18.8 |  |  |  | 18.8 | 16.8 | 12.7 | 16.2 | 4.8 | top |  |
| 16 | Tome of the Darkspear Prophecy (272087) | 18.6 |  |  |  | 18.6 | 17.1 | 13.2 | 14.9 | 2.5 | top |  |
| 17 | Gossamer Rod of the Monkey (7557, suffix 605) | 17.4 |  |  |  | 17.4 | 15.1 | 11.3 | 14.7 | 3.2 | top |  |
| 17 | Gossamer Rod of the Tiger (7557, suffix 690) | 10.1 |  |  |  | 10.1 | 8.7 | 6.5 | 9.2 | 3.6 | top |  |
| 18 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 17.4 |  |  |  | 17.4 | 15.1 | 11.3 | 14.7 | 3.2 | top |  |
| 18 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 10.1 |  |  |  | 10.1 | 8.7 | 6.5 | 9.2 | 3.6 | top |  |
| 19 | Gaea's Scepter of the Monkey (15983, suffix 605) | 17.4 |  |  |  | 17.4 | 15.1 | 11.3 | 14.7 | 3.2 | top |  |
| 19 | Gaea's Scepter of the Tiger (15983, suffix 690) | 10.1 |  |  |  | 10.1 | 8.7 | 6.5 | 9.2 | 3.6 | top |  |
| 20 | Despair's End (278405) | 16.5 |  |  |  | 16.5 | 15.1 | 11.7 | 13.1 | 2.3 | top |  |
| 27 | Drakestone of the Falcon (10796, suffix 441) | 10.8 |  |  |  | 10.8 | 8.9 | 6.4 | 9.7 | 2.7 | top |  |
| 28 | Furbolg Medicine Pouch (16768) | 11.0 |  |  |  | 11.0 | 10.1 | 7.8 | 8.7 | 1.4 | unvalued: unmodelled use |  |
| 49 | Scepter of Interminable Focus (22329) | 4.4 |  |  |  | 4.4 | 4.2 | 2.1 | 3.8 | 3.2 | top |  |
| 65 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 71 | Lapidis Tankard of Tidesippe (4696) | -16.1 |  |  |  | -16.1 | -13.3 | -9.5 | -14.5 | -3.8 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | 0.5 | 0.5 | top, current | yes |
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

