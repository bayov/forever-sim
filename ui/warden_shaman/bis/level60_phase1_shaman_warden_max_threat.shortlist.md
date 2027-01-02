# Shortlist: shaman_warden_max_threat

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2e351a3f850772609027`, in 8m13s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.2% (above 8% hit), Defense 353.0 (below 440 Defense), miss+dodge+parry+block 54.6% (below uncrushable).

Final set: hit 9.6% (above 8% hit), Defense 388.0 (below 440 Defense), miss+dodge+parry+block 63.2% (below uncrushable).

Weights per point (the six largest):

- current: Parry 33.3630, Dodge 32.9054, MeleeHaste 12.0756, Block 8.8545, Expertise 6.0249, Defense 5.4097
- below 8% hit: Parry 32.8914, Dodge 32.5215, Hit 11.5150, Block 8.1679, Expertise 6.5527, Defense 4.9738
- above 8% hit: Parry 33.3630, Dodge 32.9054, MeleeHaste 12.0756, Block 8.8545, Expertise 6.0249, Defense 5.4097
- below 440 Defense: Dodge 15.4969, Parry 13.3519, Expertise 5.3018, Crit 3.6141, MeleeHaste 3.0923, Defense 2.2819
- above 440 Defense: Parry 20.4976, Dodge 20.0183, Block 10.2613, Expertise 6.6382, Crit 3.8095, MeleeHaste 3.5440
- below uncrushable: Parry 24.6124, Dodge 24.0205, Block 15.1540, Expertise 5.9041, Crit 4.3291, Defense 3.7655
- above uncrushable: Parry 46.1538, Dodge 45.6813, Block 30.8283, Defense 6.3524, Expertise 6.1416, Crit 4.5416

## head (42 of 1933 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 226.2 |  |  |  | 226.2 | 239.5 | 226.2 | 111.9 | 130.9 | 126.6 | 165.0 | top | yes |
| 2 | Premier Warlord's Ringmail Helm (273349) | 190.8 |  |  | 24.2 | 215.1 | 214.9 | 215.1 | 114.7 | 117.6 | 115.6 | 111.8 | top |  |
| 3 | Premier Warlord's Mail Helm (273341) | 189.4 |  |  | 24.2 | 213.6 | 212.6 | 213.6 | 116.7 | 119.9 | 118.1 | 114.9 | top |  |
| 4 | Premier Warlord's Linked Helm (272543) | 189.1 |  |  | 24.2 | 213.3 | 212.8 | 213.3 | 116.7 | 119.8 | 118.4 | 115.2 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 5 | Howling Peak Helm (279515) | 212.5 |  |  |  | 212.5 | 210.4 | 212.5 | 105.4 | 121.8 | 118.3 | 150.6 | top |  |
| 6 | Helm of Narv (2245) | 208.5 |  |  |  | 208.5 | 209.4 | 208.5 | 100.8 | 112.8 | 108.5 | 127.8 | top, guide |  |
| 7 | Mask of the Dreadmother (278936) | 206.3 |  |  |  | 206.3 | 203.1 | 206.3 | 97.2 | 109.9 | 118.7 | 159.4 | top |  |
| 8 | Roostkeeper's Visage (278273) | 197.6 |  |  |  | 197.6 | 195.1 | 197.6 | 97.5 | 104.2 | 117.0 | 138.4 | top |  |
| 9 | Beaststalker's Cap (16677) | 183.7 |  |  | 5.8 | 189.5 | 187.8 | 189.5 | 95.7 | 108.1 | 105.3 | 128.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Dinofrill Casque (280019) | 187.1 |  |  |  | 187.1 | 186.0 | 187.1 | 91.7 | 102.9 | 99.7 | 118.8 | top, guide |  |
| 11 | Spiritcaller Headdress (280963) | 164.8 |  |  | 0.7 | 165.4 | 182.8 | 165.4 | 87.3 | 89.9 | 92.7 | 86.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 12 | Outlaw's Collar (279253) | 178.2 |  |  |  | 178.2 | 176.4 | 178.2 | 87.3 | 101.0 | 97.4 | 121.0 | top |  |
| 13 | Spiritcaller Crown (280957) | 172.7 |  |  | 2.7 | 175.5 | 176.4 | 175.5 | 96.0 | 98.7 | 100.0 | 94.0 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Savage Gladiator Helm (11729) | 169.1 |  |  | 5.8 | 174.9 | 175.8 | 174.9 | 87.5 | 95.9 | 92.8 | 105.3 | top, guide |  |
| 15 | Mask of Festering Madness (278237) | 157.9 |  |  |  | 157.9 | 171.7 | 157.9 | 78.0 | 93.7 | 89.7 | 121.9 | top |  |
| 16 | Triumphant Skullcap of Agility (15684, suffix 370) | 148.6 |  |  |  | 148.6 | 147.6 | 148.6 | 75.2 | 90.4 | 87.4 | 122.7 | top |  |
| 16 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 169.9 |  |  |  | 169.9 | 170.0 | 169.9 | 82.6 | 94.3 | 90.8 | 112.7 | top |  |
| 17 | Helmet of Ten Storms (16947) | 169.6 |  |  |  | 169.6 | 165.9 | 169.6 | 83.4 | 85.7 | 86.1 | 84.3 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Backwood Helm (18421) | 169.4 |  |  |  | 169.4 | 166.0 | 169.4 | 84.9 | 96.4 | 94.9 | 117.9 | top, guide |  |
| 19 | Helm of the Murkwatch (278417) | 155.1 |  |  |  | 155.1 | 167.8 | 155.1 | 76.3 | 78.3 | 77.8 | 75.6 | top |  |
| 20 | Hood of Fractured Halls (278972) | 147.6 |  |  |  | 147.6 | 166.8 | 147.6 | 75.0 | 87.1 | 85.1 | 108.8 | top |  |
| 21 | Masterwork Circlet of Agility (10272, suffix 370) | 147.5 |  |  |  | 147.5 | 146.5 | 147.5 | 74.7 | 89.9 | 86.9 | 122.1 | top |  |
| 21 | Masterwork Circlet of the Monkey (10272, suffix 635) | 163.9 |  |  |  | 163.9 | 164.0 | 163.9 | 79.7 | 90.7 | 87.4 | 108.2 | top |  |
| 22 | Mercurial Circlet of Agility (10160, suffix 369) | 143.8 |  |  |  | 143.8 | 142.8 | 143.8 | 72.8 | 87.5 | 84.6 | 118.6 | top |  |
| 22 | Mercurial Circlet of the Monkey (10160, suffix 635) | 162.8 |  |  |  | 162.8 | 162.9 | 162.8 | 79.1 | 90.2 | 86.9 | 107.7 | top |  |
| 23 | Spiritcaller Helmet (280951) | 161.8 |  |  | 0.7 | 162.4 | 158.8 | 162.4 | 83.0 | 84.8 | 87.3 | 81.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Magnificent Helmet of Agility (15670, suffix 369) | 142.7 |  |  |  | 142.7 | 141.8 | 142.7 | 72.3 | 86.9 | 84.0 | 118.0 | top |  |
| 29 | Impenetrable Helmet of Agility (15664, suffix 368) | 139.0 |  |  |  | 139.0 | 138.1 | 139.0 | 70.4 | 84.5 | 81.7 | 114.4 | top |  |
| 30 | Black Dragonscale Helm (252605) | 155.5 |  |  |  | 155.5 | 149.9 | 155.5 | 81.9 | 94.3 | 94.0 | 121.2 | top |  |
| 31 | Thaloruun, Crown of the Wild King (278488) | 155.3 |  |  |  | 155.3 | 154.3 | 155.3 | 83.6 | 97.0 | 94.9 | 119.3 | top |  |
| 34 | Premier Linked Headguard (272647) | 144.5 |  |  | 9.1 | 153.6 | 153.4 | 153.6 | 79.7 | 82.0 | 81.0 | 78.6 | set partner |  |
| 37 | Shapeshifter's Helm (270117) | 150.6 |  |  |  | 150.6 | 146.2 | 150.6 | 71.9 | 84.8 | 90.8 | 130.5 | top |  |
| 46 | Shadowcraft Cap (16707) | 139.8 |  |  | 2.8 | 142.6 | 141.6 | 142.6 | 70.8 | 82.6 | 80.2 | 103.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Coif of Elements (16667) | 121.5 |  |  | 3.0 | 124.5 | 122.3 | 124.5 | 64.2 | 65.6 | 66.3 | 65.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Defias Enforcer's Mask (287019) | 89.7 |  |  |  | 89.7 | 91.4 | 89.7 | 45.3 | 48.1 | 45.8 | 43.9 | unvalued: set not in the sim |  |
| 125 | Wildheart Cowl (16720) | 70.2 |  |  | 4.0 | 74.2 | 71.2 | 74.2 | 39.1 | 39.9 | 41.4 | 40.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Dreadmist Mask (16698) | 63.8 |  |  | 3.0 | 66.9 | 64.5 | 66.9 | 34.9 | 36.1 | 36.8 | 35.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Devout Crown (16693) | 58.2 |  |  | 5.5 | 63.7 | 60.7 | 63.7 | 34.1 | 35.2 | 36.2 | 35.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Magister's Crown (16686) | 52.7 |  |  | 3.0 | 55.7 | 53.6 | 55.7 | 30.5 | 31.7 | 32.3 | 31.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | The Postmaster's Band (13390) | 52.3 |  |  | 1.5 | 53.8 | 51.3 | 53.8 | 28.6 | 29.6 | 30.5 | 29.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 192 | Twilight Cultist Cowl (20408) | 17.1 |  |  |  | 17.1 | 17.1 | 17.1 | 8.4 | 8.5 | 8.4 | 8.4 | unvalued: set not in the sim |  |
| 193 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 86.3 |  |  |  | 86.3 | 83.0 | 86.3 | 40.1 | 50.7 | 61.0 | 108.3 | top, guide |  |
| 2 | Oath of Elune (278538) | 104.3 |  |  |  | 104.3 | 102.6 | 104.3 | 47.2 | 54.5 | 63.4 | 96.2 | top | yes |
| 3 | Evil Eye Pendant (18381) | 77.1 |  |  |  | 77.1 | 73.5 | 77.1 | 36.4 | 46.6 | 53.3 | 90.3 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 57.4 |  |  |  | 57.4 | 75.8 | 57.4 | 27.7 | 34.7 | 32.8 | 46.9 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 75.6 |  |  |  | 75.6 | 75.5 | 75.6 | 38.4 | 49.0 | 46.9 | 70.0 | top, guide |  |
| 6 | Great Bear's Mark (278323) | 73.5 |  |  |  | 73.5 | 72.9 | 73.5 | 35.9 | 39.8 | 44.2 | 55.8 | top |  |
| 7 | Prismatic Pendant of Eluding (12048, suffix 1773) | 56.5 |  |  |  | 56.5 | 55.7 | 56.5 | 27.7 | 37.0 | 40.2 | 73.2 | top |  |
| 8 | Verek's Collar (11755) | 67.0 |  |  |  | 67.0 | 65.8 | 67.0 | 30.9 | 36.8 | 44.0 | 72.8 | top, guide |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 70.6 |  |  |  | 70.6 | 66.6 | 70.6 | 30.0 | 33.7 | 44.8 | 70.0 | top |  |
| 10 | Jungle Necklace of Eluding (12046, suffix 1769) | 53.8 |  |  |  | 53.8 | 53.2 | 53.8 | 26.4 | 35.1 | 38.4 | 70.1 | top |  |
| 11 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 51.2 |  |  |  | 51.2 | 50.6 | 51.2 | 25.0 | 33.2 | 36.6 | 67.1 | top |  |
| 12 | Swamp Pendant of Eluding (12045, suffix 1767) | 51.2 |  |  |  | 51.2 | 50.6 | 51.2 | 25.0 | 33.2 | 36.6 | 67.1 | top |  |
| 13 | Arctic Pendant of Eluding (12044, suffix 1764) | 48.6 |  |  |  | 48.6 | 48.0 | 48.6 | 23.7 | 31.4 | 34.8 | 64.0 | top |  |
| 14 | Horn of Ve'han (275736) | 50.7 |  |  |  | 50.7 | 63.9 | 50.7 | 21.7 | 24.0 | 29.1 | 41.0 | top |  |
| 15 | Scout's Medallion (19534) | 62.9 |  |  |  | 62.9 | 62.7 | 62.9 | 30.7 | 39.3 | 37.2 | 55.1 | top |  |
| 16 | Locket of Forbidden Love (279498) | 62.4 |  |  |  | 62.4 | 60.7 | 62.4 | 34.6 | 42.2 | 40.6 | 52.8 | top, current |  |
| 17 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 18 | Vermilion Necklace of Eluding (12027, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 19 | Obsidian Pendant of Eluding (12035, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 20 | Granite Necklace of Eluding (12036, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 20 | Granite Necklace of the Monkey (12036, suffix 611) | 49.8 |  |  |  | 49.8 | 49.8 | 49.8 | 23.9 | 29.9 | 28.2 | 39.8 | top |  |
| 21 | Skywarden Pendant (278298) | 50.4 |  |  |  | 50.4 | 60.9 | 50.4 | 25.7 | 33.0 | 31.7 | 47.6 | top |  |
| 22 | Vanadium Talisman of Eluding (12024, suffix 1757) | 43.4 |  |  |  | 43.4 | 42.8 | 43.4 | 20.9 | 27.6 | 31.2 | 57.9 | top |  |
| 23 | Selenium Chain of Eluding (12025, suffix 1757) | 43.4 |  |  |  | 43.4 | 42.8 | 43.4 | 20.9 | 27.6 | 31.2 | 57.9 | top |  |
| 24 | Marble Necklace of Eluding (12034, suffix 1757) | 43.4 |  |  |  | 43.4 | 42.8 | 43.4 | 20.9 | 27.6 | 31.2 | 57.9 | top |  |
| 25 | Artifact Seeker's Pendant (277202) | 56.0 |  |  |  | 56.0 | 56.5 | 56.0 | 27.3 | 32.4 | 31.0 | 39.8 | top |  |
| 26 | Mark of Captivity (287024) | 54.5 |  |  |  | 54.5 | 52.9 | 54.5 | 24.2 | 26.5 | 31.5 | 43.3 | top |  |
| 27 | Onyxia Tooth Pendant (18404) | 41.6 |  |  |  | 41.6 | 51.7 | 41.6 | 21.4 | 25.8 | 25.1 | 33.3 | top |  |
| 28 | Gorget of Remorse (278475) | 43.2 |  |  |  | 43.2 | 51.1 | 43.2 | 24.0 | 26.5 | 25.0 | 23.9 | top |  |
| 29 | Scout's Medallion (19535) | 50.3 |  |  |  | 50.3 | 50.2 | 50.3 | 24.6 | 31.4 | 29.7 | 44.1 | top |  |
| 31 | Sunprism Pendant (20649) | 48.0 |  |  |  | 48.0 | 47.8 | 48.0 | 23.6 | 30.3 | 28.7 | 43.2 | top |  |
| 42 | Eskhandar's Collar (18205) | 34.8 |  |  | 1.7 | 36.5 | 35.8 | 36.5 | 19.7 | 20.7 | 20.4 | 19.4 | set partner |  |
| 68 | Lei of Lilies (1315) | 24.3 |  |  |  | 24.3 | 23.3 | 24.3 | 10.3 | 10.7 | 10.9 | 10.0 | unvalued: unmodelled use |  |

## shoulder (41 of 1645 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 179.8 |  |  |  | 179.8 | 191.0 | 179.8 | 88.9 | 100.6 | 97.9 | 120.5 | top | yes |
| 2 | Defiler's Chain Pauldrons (20158) | 183.8 |  |  | 6.3 | 190.1 | 188.6 | 190.1 | 97.0 | 109.4 | 106.6 | 130.1 | top, guide |  |
| 3 | Darkspear Epaulets (272106) | 187.9 |  |  |  | 187.9 | 186.0 | 187.9 | 94.4 | 110.1 | 106.8 | 139.8 | top, guide |  |
| 4 | Mantle of the Greatstag (278212) | 187.5 |  |  |  | 187.5 | 183.6 | 187.5 | 87.0 | 98.1 | 108.4 | 148.3 | top |  |
| 5 | Premier General's Mail Spaulders (273343) | 162.6 |  |  | 24.2 | 186.8 | 187.2 | 186.8 | 102.6 | 105.1 | 103.2 | 100.3 | top |  |
| 6 | Premier General's Linked Spaulders (272545) | 159.5 |  |  | 24.2 | 183.7 | 184.7 | 183.7 | 102.4 | 104.7 | 103.2 | 100.5 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 7 | Skullforged Pauldrons (278925) | 181.9 |  |  |  | 181.9 | 179.8 | 181.9 | 91.0 | 104.1 | 101.7 | 128.5 | top |  |
| 8 | Premier General's Ringmail Spaulders (273351) | 157.2 |  |  | 24.2 | 181.5 | 180.7 | 181.5 | 99.3 | 101.6 | 100.4 | 97.8 | top |  |
| 9 | Defiler's Mail Pauldrons (20203) | 160.5 |  |  | 6.3 | 166.8 | 164.9 | 166.8 | 85.8 | 93.1 | 91.8 | 102.9 | top |  |
| 10 | Defiler's Leather Shoulders (20194) | 160.0 |  |  | 6.3 | 166.3 | 166.7 | 166.3 | 85.6 | 96.6 | 93.4 | 114.3 | top |  |
| 11 | Doomwarden Spaulders (278987) | 160.0 |  |  |  | 160.0 | 158.2 | 160.0 | 76.9 | 83.1 | 91.5 | 112.6 | top |  |
| 12 | Spiritcaller Spaulders (280956) | 151.5 |  |  | 2.7 | 154.3 | 155.1 | 154.3 | 84.8 | 87.7 | 88.3 | 83.7 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Defiler's Lizardhide Shoulders (20175) | 147.4 |  |  | 6.3 | 153.7 | 153.3 | 153.7 | 79.7 | 87.7 | 85.5 | 99.0 | top |  |
| 14 | Stratholme Militia Shoulderguard (18742) | 152.4 |  |  |  | 152.4 | 151.5 | 152.4 | 75.9 | 88.6 | 85.8 | 112.6 | top |  |
| 15 | Beaststalker's Mantle (16679) | 143.1 |  |  | 5.8 | 148.9 | 148.0 | 148.9 | 75.1 | 82.4 | 80.5 | 92.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bone Golem Shoulders (18686) | 148.3 |  |  |  | 148.3 | 146.9 | 148.3 | 74.0 | 85.2 | 82.9 | 106.1 | top, guide |  |
| 17 | Spiritcaller Mantle (280962) | 147.2 |  |  | 0.7 | 147.9 | 145.8 | 147.9 | 78.1 | 79.9 | 81.4 | 76.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Gravesilk Mantle (278942) | 144.4 |  |  |  | 144.4 | 143.0 | 144.4 | 70.1 | 72.3 | 71.2 | 69.3 | top |  |
| 19 | Darkspear Pauldrons (272105) | 143.5 |  |  |  | 143.5 | 141.5 | 143.5 | 72.5 | 88.0 | 84.9 | 117.9 | top |  |
| 20 | Golem Fitted Pauldrons (22212) | 143.5 |  |  |  | 143.5 | 143.2 | 143.5 | 69.7 | 78.2 | 75.7 | 90.3 | top |  |
| 21 | Spiritcaller Epaulets (280944) | 142.3 |  |  | 0.7 | 143.0 | 141.0 | 143.0 | 73.3 | 74.7 | 76.5 | 71.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Demondash Spaulders (18320) | 141.6 |  |  |  | 141.6 | 141.9 | 141.6 | 69.9 | 78.6 | 76.3 | 92.5 | top |  |
| 26 | Masterwork Pauldrons of Agility (10274, suffix 363) | 123.5 |  |  |  | 123.5 | 122.8 | 123.5 | 62.4 | 73.8 | 71.5 | 97.9 | top |  |
| 27 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 123.5 |  |  |  | 123.5 | 122.8 | 123.5 | 62.4 | 73.8 | 71.5 | 97.9 | top |  |
| 28 | Spiritcaller Spaulders (273934) | 132.1 |  |  | 2.7 | 134.8 | 135.6 | 134.8 | 74.3 | 76.9 | 77.4 | 73.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 29 | Mercurial Pauldrons of Agility (10163, suffix 363) | 122.4 |  |  |  | 122.4 | 121.7 | 122.4 | 61.8 | 73.3 | 71.0 | 97.4 | top |  |
| 30 | Magnificent Shoulders of Agility (15677, suffix 363) | 121.3 |  |  |  | 121.3 | 120.6 | 121.3 | 61.3 | 72.8 | 70.5 | 96.9 | top |  |
| 33 | Premier Linked Shoulders (272489) | 122.0 |  |  | 9.1 | 131.2 | 131.8 | 131.2 | 68.9 | 70.6 | 69.5 | 67.7 | set partner |  |
| 36 | Spiritcaller Mantle (276540) | 128.2 |  |  | 0.7 | 128.8 | 126.9 | 128.8 | 68.1 | 69.6 | 70.9 | 66.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 39 | Savage Gladiator Shoulders (277117) | 109.0 |  |  | 5.8 | 114.8 | 127.4 | 114.8 | 58.7 | 60.0 | 59.0 | 57.3 | set partner |  |
| 40 | Spiritcaller Epaulets (273938) | 123.8 |  |  | 0.7 | 124.5 | 122.8 | 124.5 | 63.8 | 65.0 | 66.6 | 62.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 45 | Wyrmtongue Shoulders (13358) | 119.6 |  |  |  | 119.6 | 119.1 | 119.6 | 59.2 | 72.2 | 69.2 | 97.2 | top |  |
| 47 | Shadowcraft Spaulders (16708) | 113.3 |  |  | 2.8 | 116.1 | 117.9 | 116.1 | 59.0 | 71.4 | 68.5 | 95.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Pauldrons of Elements (16669) | 110.7 |  |  | 3.0 | 113.7 | 115.0 | 113.7 | 57.6 | 59.3 | 59.9 | 58.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Stormshroud Shoulders (15058) | 99.8 |  |  | 0.4 | 100.2 | 98.9 | 100.2 | 48.8 | 54.4 | 57.9 | 78.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Defias Enforcer's Shoulderpads (276741) | 66.7 |  |  |  | 66.7 | 66.8 | 66.7 | 33.2 | 34.3 | 33.5 | 32.2 | unvalued: set not in the sim |  |
| 120 | Wildheart Spaulders (16718) | 62.0 |  |  | 4.0 | 66.0 | 64.1 | 66.0 | 34.9 | 35.8 | 36.3 | 35.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Dreadmist Mantle (16701) | 56.4 |  |  | 3.0 | 59.4 | 58.8 | 59.4 | 30.9 | 32.1 | 31.7 | 30.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Magister's Mantle (16689) | 38.7 |  |  | 3.0 | 41.7 | 40.1 | 41.7 | 23.4 | 24.2 | 24.7 | 24.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Mantle (16695) | 33.4 |  |  | 5.5 | 38.9 | 36.4 | 38.9 | 22.8 | 23.4 | 24.5 | 24.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Twilight Cultist Mantle (20406) | 15.7 |  |  |  | 15.7 | 15.7 | 15.7 | 7.7 | 7.8 | 7.8 | 7.7 | unvalued: set not in the sim |  |

## back (37 of 1467 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 109.3 |  |  |  | 109.3 | 108.6 | 109.3 | 53.3 | 67.4 | 69.2 | 111.5 | top, guide | yes |
| 2 | Omenfur Pelt (278962) | 84.3 |  |  |  | 84.3 | 99.0 | 84.3 | 41.5 | 51.7 | 49.3 | 71.0 | top |  |
| 3 | Regent's Veil (278550) | 86.9 |  |  |  | 86.9 | 97.7 | 86.9 | 39.3 | 42.0 | 45.3 | 53.6 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 88.0 |  |  |  | 88.0 | 86.5 | 88.0 | 44.2 | 49.3 | 55.8 | 73.3 | top, current |  |
| 5 | Redoubt Cloak (18495) | 85.5 |  |  |  | 85.5 | 83.1 | 85.5 | 37.5 | 40.7 | 47.8 | 64.3 | top, guide |  |
| 6 | Cloak of Warding (18413) | 85.0 |  |  |  | 85.0 | 82.9 | 85.0 | 40.0 | 41.9 | 47.4 | 60.3 | top |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 81.0 |  |  |  | 81.0 | 81.5 | 81.0 | 39.4 | 44.7 | 43.1 | 51.8 | top, guide |  |
| 8 | Stalwart Cloak (272415) | 67.2 |  |  |  | 67.2 | 79.3 | 67.2 | 31.3 | 32.4 | 31.2 | 29.7 | top |  |
| 9 | Phantom Commander Cloak (278259) | 75.2 |  |  |  | 75.2 | 74.5 | 75.2 | 39.2 | 51.4 | 49.2 | 78.2 | top |  |
| 10 | Cloak of the Unerring (278412) | 64.8 |  |  |  | 64.8 | 77.0 | 64.8 | 32.6 | 37.2 | 36.2 | 43.9 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 75.9 |  |  |  | 75.9 | 75.3 | 75.9 | 38.5 | 45.3 | 44.3 | 57.1 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 75.3 |  |  |  | 75.3 | 75.1 | 75.3 | 37.1 | 46.2 | 44.0 | 63.2 | top |  |
| 13 | The Emperor's New Cape (11930) | 70.4 |  |  |  | 70.4 | 70.7 | 70.4 | 33.1 | 38.5 | 36.5 | 45.0 | top, guide |  |
| 14 | Predator's Shroud (287044) | 69.3 |  |  |  | 69.3 | 69.7 | 69.3 | 33.5 | 39.2 | 37.3 | 47.2 | top |  |
| 15 | Bloodmoon Cloak (12967) | 68.7 |  |  |  | 68.7 | 68.0 | 68.7 | 30.4 | 32.6 | 34.9 | 40.8 | top |  |
| 16 | Premier Sergeant's Cape (272589) | 67.6 |  |  |  | 67.6 | 68.3 | 67.6 | 31.2 | 32.4 | 31.1 | 29.4 | top |  |
| 17 | Premier Sergeant's Cape (272699) | 67.6 |  |  |  | 67.6 | 68.3 | 67.6 | 31.2 | 32.4 | 31.1 | 29.4 | top |  |
| 18 | Stoneshield Cloak (12551) | 65.6 |  |  |  | 65.6 | 65.9 | 65.6 | 31.6 | 32.2 | 31.5 | 30.9 | top |  |
| 19 | Cloak of the Tidemistress (276737) | 57.0 |  |  |  | 57.0 | 63.3 | 57.0 | 26.4 | 27.3 | 26.3 | 24.9 | top |  |
| 20 | Master's Cloak of Agility (10249, suffix 267) | 49.8 |  |  |  | 49.8 | 49.3 | 49.8 | 25.6 | 33.6 | 32.1 | 51.1 | top |  |
| 20 | Master's Cloak of the Monkey (10249, suffix 611) | 60.4 |  |  |  | 60.4 | 60.4 | 60.4 | 29.1 | 35.1 | 33.4 | 45.0 | top |  |
| 21 | Masterwork Cape of Agility (10267, suffix 267) | 49.8 |  |  |  | 49.8 | 49.3 | 49.8 | 25.6 | 33.6 | 32.1 | 51.1 | top |  |
| 21 | Masterwork Cape of the Monkey (10267, suffix 611) | 60.4 |  |  |  | 60.4 | 60.4 | 60.4 | 29.1 | 35.1 | 33.4 | 45.0 | top |  |
| 22 | Supreme Cape of Agility (15437, suffix 267) | 49.8 |  |  |  | 49.8 | 49.3 | 49.8 | 25.6 | 33.6 | 32.1 | 51.1 | top |  |
| 22 | Supreme Cape of the Monkey (15437, suffix 611) | 60.4 |  |  |  | 60.4 | 60.4 | 60.4 | 29.1 | 35.1 | 33.4 | 45.0 | top |  |
| 23 | Phantasmal Cloak (18689) | 59.5 |  |  |  | 59.5 | 60.3 | 59.5 | 29.2 | 30.1 | 29.6 | 28.5 | top |  |
| 25 | Adventurer's Cape of Agility (10258, suffix 267) | 49.8 |  |  |  | 49.8 | 49.3 | 49.8 | 25.6 | 33.6 | 32.1 | 51.1 | top |  |
| 25 | Adventurer's Cape of the Defender (10258, suffix 990424) | 59.4 |  |  |  | 59.4 | 58.1 | 59.4 | 26.8 | 28.8 | 32.7 | 41.9 | top |  |
| 25 | Adventurer's Cape of the Monkey (10258, suffix 609) | 58.0 |  |  |  | 58.0 | 58.0 | 58.0 | 28.1 | 34.0 | 32.4 | 44.1 | top |  |
| 26 | Blisterbane Wrap (12552) | 58.9 |  |  |  | 58.9 | 58.5 | 58.9 | 29.1 | 37.3 | 35.6 | 54.1 | top |  |
| 28 | Mighty Cloak of Agility (10148, suffix 267) | 49.6 |  |  |  | 49.6 | 49.0 | 49.6 | 25.5 | 33.5 | 32.0 | 50.9 | top |  |
| 29 | Mercurial Cloak of Agility (10159, suffix 267) | 49.6 |  |  |  | 49.6 | 49.0 | 49.6 | 25.5 | 33.5 | 32.0 | 50.9 | top |  |
| 29 | Mercurial Cloak of the Monkey (10159, suffix 609) | 57.7 |  |  |  | 57.7 | 57.7 | 57.7 | 28.0 | 33.9 | 32.3 | 44.0 | top |  |
| 30 | Triumphant Cloak of Agility (15681, suffix 267) | 49.6 |  |  |  | 49.6 | 49.0 | 49.6 | 25.5 | 33.5 | 32.0 | 50.9 | top |  |
| 42 | Eskhandar's Pelt (18204) | 43.1 |  |  | 1.7 | 44.8 | 55.4 | 44.8 | 23.8 | 24.7 | 24.5 | 23.6 | set partner |  |
| 52 | Cape of the Black Baron (13340) | 53.3 |  |  |  | 53.3 | 53.0 | 53.3 | 28.3 | 36.3 | 34.8 | 53.7 | top |  |
| 59 | Dark Phantom Cape (13122) | 50.1 |  |  |  | 50.1 | 49.0 | 50.1 | 25.6 | 33.5 | 32.4 | 51.4 | top |  |

## chest (45 of 2531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warhide Vest (278973) | 252.9 |  |  |  | 252.9 | 250.7 | 252.9 | 125.4 | 143.0 | 139.2 | 173.9 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 252.3 |  |  |  | 252.3 | 248.4 | 252.3 | 126.8 | 143.6 | 140.5 | 172.9 | top, current | yes |
| 3 | Premier Warlord's Mail Armor (273340) | 215.3 |  |  | 24.2 | 239.6 | 238.4 | 239.6 | 129.8 | 133.1 | 131.3 | 128.0 | top |  |
| 4 | Premier Warlord's Linked Armor (272542) | 214.8 |  |  | 24.2 | 239.0 | 238.4 | 239.0 | 129.6 | 132.9 | 131.4 | 128.2 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 5 | Premier Warlord's Ringmail Armor (273348) | 214.0 |  |  | 24.2 | 238.2 | 236.9 | 238.2 | 128.5 | 131.8 | 130.0 | 126.7 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 235.1 |  |  |  | 235.1 | 231.7 | 235.1 | 118.6 | 128.4 | 127.8 | 145.5 | top |  |
| 7 | Wildfang Chainmail (278544) | 221.2 |  |  |  | 221.2 | 230.6 | 221.2 | 109.9 | 124.1 | 121.1 | 148.7 | top |  |
| 8 | Dreambound Husk (278429) | 214.1 |  |  |  | 214.1 | 210.2 | 214.1 | 102.7 | 115.0 | 127.3 | 172.7 | top |  |
| 9 | Beaststalker's Tunic (16674) | 198.4 |  |  | 5.8 | 204.2 | 202.6 | 204.2 | 104.4 | 117.2 | 114.8 | 139.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Tunic of the Restless (278449) | 188.6 |  |  |  | 188.6 | 203.2 | 188.6 | 91.5 | 109.6 | 104.9 | 141.7 | top |  |
| 11 | Spiritcaller Armor (280955) | 196.4 |  |  | 2.7 | 199.1 | 197.5 | 199.1 | 107.2 | 109.3 | 111.8 | 106.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Ritualforged Breastplate (280210) | 186.5 |  |  |  | 186.5 | 198.6 | 186.5 | 94.6 | 96.7 | 96.2 | 94.2 | top |  |
| 13 | Spiritcaller Embrace (280961) | 196.1 |  |  | 0.7 | 196.8 | 193.8 | 196.8 | 103.0 | 105.0 | 107.3 | 101.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 14 | Furbolg Rib Protector (280084) | 179.4 |  |  |  | 179.4 | 196.5 | 179.4 | 87.8 | 99.9 | 96.5 | 120.1 | top, guide |  |
| 15 | Savage Gladiator Chain (11726) | 189.2 |  |  | 5.8 | 195.1 | 193.6 | 195.1 | 101.7 | 111.0 | 109.3 | 125.4 | top, guide |  |
| 16 | Spiritcaller Breastplate (280950) | 193.2 |  |  | 0.7 | 193.8 | 191.1 | 193.8 | 98.8 | 100.7 | 103.0 | 96.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 17 | Ogre Forged Hauberk (18530) | 190.1 |  |  |  | 190.1 | 188.0 | 190.1 | 96.2 | 108.5 | 106.4 | 130.5 | top, guide |  |
| 18 | Breastplate of Bloodthirst (12757) | 178.4 |  |  |  | 178.4 | 190.1 | 178.4 | 89.2 | 106.1 | 102.3 | 136.9 | top |  |
| 19 | Royal Decorated Armor (11820) | 188.0 |  |  |  | 188.0 | 188.9 | 188.0 | 91.1 | 99.6 | 96.5 | 108.9 | top |  |
| 20 | Masterwork Breastplate of Agility (10266, suffix 371) | 169.9 |  |  |  | 169.9 | 168.9 | 169.9 | 85.8 | 101.6 | 98.5 | 134.9 | top |  |
| 20 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 188.6 |  |  |  | 188.6 | 188.7 | 188.6 | 91.8 | 103.6 | 100.0 | 121.9 | top |  |
| 21 | Triumphant Chestpiece of Agility (15680, suffix 371) | 169.9 |  |  |  | 169.9 | 168.9 | 169.9 | 85.8 | 101.6 | 98.5 | 134.9 | top |  |
| 21 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 188.6 |  |  |  | 188.6 | 188.7 | 188.6 | 91.8 | 103.6 | 100.0 | 121.9 | top |  |
| 22 | Mercurial Breastplate of Agility (10157, suffix 371) | 168.5 |  |  |  | 168.5 | 167.5 | 168.5 | 85.1 | 101.0 | 97.8 | 134.3 | top |  |
| 22 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 187.3 |  |  |  | 187.3 | 187.4 | 187.3 | 91.1 | 102.9 | 99.3 | 121.2 | top |  |
| 23 | Scales of the Devourer (282027) | 184.4 |  |  |  | 184.4 | 185.4 | 184.4 | 92.7 | 101.7 | 99.3 | 115.1 | top |  |
| 24 | Scarletfang Vest (278935) | 161.6 |  |  |  | 161.6 | 183.8 | 161.6 | 84.9 | 106.8 | 102.1 | 150.3 | top |  |
| 25 | Chain of the Dark Elder (278314) | 181.4 |  |  |  | 181.4 | 180.4 | 181.4 | 96.8 | 107.6 | 107.1 | 131.3 | top |  |
| 26 | Magnificent Breastplate of Agility (15669, suffix 370) | 163.2 |  |  |  | 163.2 | 162.2 | 163.2 | 82.4 | 97.7 | 94.7 | 129.9 | top |  |
| 27 | Impenetrable Breastplate of Agility (15660, suffix 370) | 161.9 |  |  |  | 161.9 | 160.9 | 161.9 | 81.8 | 97.1 | 94.0 | 129.2 | top |  |
| 30 | Bloodmail Hauberk (14611) | 172.6 |  |  | 3.3 | 175.9 | 174.1 | 175.9 | 87.6 | 94.0 | 97.7 | 118.1 | set partner |  |
| 34 | Premier Linked Hauberk (272625) | 162.1 |  |  | 9.1 | 171.3 | 171.0 | 171.3 | 88.3 | 90.7 | 89.5 | 87.2 | set partner |  |
| 44 | Dawn Armor (252483) | 151.9 |  |  |  | 151.9 | 160.5 | 151.9 | 78.9 | 99.0 | 95.8 | 142.6 | top |  |
| 47 | Shadowcraft Tunic (16721) | 147.0 |  |  | 2.8 | 149.9 | 157.5 | 149.9 | 75.1 | 89.7 | 86.9 | 118.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Vest of Elements (16666) | 140.8 |  |  | 3.0 | 143.9 | 145.4 | 143.9 | 74.6 | 76.6 | 76.8 | 75.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Defias Enforcer's Chest (287020) | 128.9 |  |  |  | 128.9 | 129.0 | 128.9 | 65.2 | 77.7 | 75.2 | 101.9 | unvalued: set not in the sim |  |
| 92 | Dragonscale Breastplate (8367) | 118.7 |  |  |  | 118.7 | 119.0 | 118.7 | 61.2 | 62.1 | 64.1 | 57.1 | unvalued: unmodelled use |  |
| 119 | Cadaverous Armor (14637) | 92.3 |  |  | 1.4 | 93.7 | 94.7 | 93.7 | 48.0 | 51.1 | 52.2 | 62.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 136 | Wildheart Vest (16706) | 85.2 |  |  | 4.0 | 89.2 | 86.2 | 89.2 | 45.3 | 46.4 | 47.4 | 46.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Stormshroud Armor (15056) | 85.8 |  |  | 0.4 | 86.3 | 82.9 | 86.3 | 44.9 | 50.1 | 54.9 | 76.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 156 | Dreadmist Robe (16700) | 77.7 |  |  | 3.0 | 80.8 | 82.3 | 80.8 | 40.5 | 42.6 | 43.6 | 42.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Devout Robe (16690) | 63.0 |  |  | 5.5 | 68.5 | 65.6 | 68.5 | 36.6 | 37.7 | 38.6 | 37.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | The Postmaster's Tunic (13388) | 63.3 |  |  | 1.5 | 64.8 | 62.9 | 64.8 | 33.6 | 34.7 | 35.2 | 34.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 200 | Magister's Robes (16688) | 55.2 |  |  | 3.0 | 58.3 | 55.6 | 58.3 | 31.7 | 32.7 | 33.7 | 33.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Twilight Cultist Robe (20407) | 20.9 |  |  |  | 20.9 | 20.9 | 20.9 | 10.3 | 10.4 | 10.3 | 10.3 | unvalued: set not in the sim |  |

## wrist (40 of 1503 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 137.3 |  |  |  | 137.3 | 147.6 | 137.3 | 68.1 | 79.4 | 76.9 | 99.8 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 98.8 |  |  |  | 98.8 | 115.8 | 98.8 | 48.7 | 59.6 | 56.9 | 79.9 | top |  |
| 3 | Sky-Shorn Bracers (278473) | 108.9 |  |  |  | 108.9 | 107.4 | 108.9 | 54.8 | 63.6 | 62.1 | 80.7 | top |  |
| 4 | Premier Legionnaire's Linked Bracers (272541) | 105.5 |  |  |  | 105.5 | 106.1 | 105.5 | 51.0 | 52.7 | 51.7 | 49.7 | top |  |
| 5 | Premier Legionnaire's Mail Bracers (273339) | 106.0 |  |  |  | 106.0 | 106.1 | 106.0 | 51.2 | 52.9 | 51.7 | 49.6 | top |  |
| 6 | Astral Bindings (278300) | 105.9 |  |  |  | 105.9 | 104.8 | 105.9 | 50.7 | 55.1 | 60.4 | 74.3 | top |  |
| 7 | Premier Legionnaire's Ringmail Bracers (273347) | 105.3 |  |  |  | 105.3 | 105.2 | 105.3 | 50.4 | 52.2 | 51.0 | 49.0 | top |  |
| 8 | Beaststalker's Bindings (16681) | 98.3 |  |  | 5.8 | 104.0 | 103.8 | 104.0 | 54.2 | 62.9 | 60.7 | 78.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bracers of Unending Watch (278978) | 103.3 |  |  |  | 103.3 | 89.4 | 103.3 | 46.4 | 49.0 | 48.2 | 47.5 | top |  |
| 10 | Stillwind's Bindings (278502) | 91.5 |  |  |  | 91.5 | 102.9 | 91.5 | 44.7 | 53.5 | 51.2 | 69.0 | top |  |
| 11 | Destructive Bindings (278948) | 96.5 |  |  |  | 96.5 | 97.9 | 96.5 | 44.4 | 52.2 | 50.6 | 63.8 | top |  |
| 12 | Forest Stalker's Bracers (19587) | 94.4 |  |  |  | 94.4 | 94.3 | 94.4 | 48.0 | 58.7 | 56.6 | 79.8 | top |  |
| 13 | Rubicund Armguards (11679) | 93.5 |  |  |  | 93.5 | 93.5 | 93.5 | 45.0 | 50.4 | 48.6 | 57.2 | top, guide |  |
| 14 | Magistrate's Cuffs (18726) | 93.1 |  |  |  | 93.1 | 90.7 | 93.1 | 41.2 | 44.5 | 51.5 | 68.0 | top |  |
| 15 | Bracers of Elsewhere (278943) | 84.6 |  |  |  | 84.6 | 90.4 | 84.6 | 43.4 | 45.3 | 46.4 | 45.5 | top |  |
| 16 | Pyremail Wristguards of Agility (11765, suffix 267) | 79.4 |  |  |  | 79.4 | 78.8 | 79.4 | 40.2 | 48.3 | 46.7 | 65.6 | top |  |
| 16 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 89.9 |  |  |  | 89.9 | 90.0 | 89.9 | 43.7 | 49.8 | 48.0 | 59.5 | top |  |
| 17 | Marksman Bands (18296) | 89.9 |  |  |  | 89.9 | 89.8 | 89.9 | 44.1 | 51.2 | 49.3 | 63.5 | top |  |
| 18 | Bracers of Natural Order (278458) | 89.2 |  |  |  | 89.2 | 89.4 | 89.2 | 45.7 | 46.9 | 46.9 | 45.8 | top |  |
| 19 | Bands of the Abyss (278435) | 89.3 |  |  |  | 89.3 | 89.2 | 89.3 | 44.9 | 54.5 | 52.3 | 72.9 | top |  |
| 20 | Masterwork Bracers of Agility (10265, suffix 267) | 78.5 |  |  |  | 78.5 | 78.0 | 78.5 | 39.8 | 47.9 | 46.3 | 65.2 | top |  |
| 20 | Masterwork Bracers of the Monkey (10265, suffix 611) | 89.1 |  |  |  | 89.1 | 89.1 | 89.1 | 43.3 | 49.4 | 47.6 | 59.1 | top |  |
| 21 | Tranquil Wristguards (279256) | 88.5 |  |  |  | 88.5 | 88.6 | 88.5 | 44.1 | 45.4 | 45.2 | 44.0 | top, guide |  |
| 22 | Triumphant Bracers of Agility (15679, suffix 267) | 78.0 |  |  |  | 78.0 | 77.5 | 78.0 | 39.5 | 47.6 | 46.0 | 64.9 | top |  |
| 22 | Triumphant Bracers of the Monkey (15679, suffix 611) | 88.5 |  |  |  | 88.5 | 88.6 | 88.5 | 43.0 | 49.2 | 47.3 | 58.9 | top |  |
| 23 | Snowdrift Bindings (278321) | 88.0 |  |  |  | 88.0 | 86.2 | 88.0 | 44.2 | 45.7 | 45.7 | 44.8 | top |  |
| 24 | Slashclaw Bracers (13211) | 77.3 |  |  |  | 77.3 | 88.0 | 77.3 | 37.4 | 41.7 | 40.9 | 49.0 | guide |  |
| 25 | Vambraces of Echoing Stone (279494) | 85.8 |  |  |  | 85.8 | 84.4 | 85.8 | 45.3 | 46.3 | 46.5 | 45.9 | top |  |
| 26 | Mercurial Bracers of Agility (10156, suffix 267) | 77.5 |  |  |  | 77.5 | 76.9 | 77.5 | 39.2 | 47.4 | 45.8 | 64.7 | top |  |
| 28 | Magnificent Bracers of Agility (15668, suffix 267) | 76.4 |  |  |  | 76.4 | 75.8 | 76.4 | 38.7 | 46.8 | 45.2 | 64.1 | top |  |
| 31 | Forest Stalker's Bracers (19589) | 83.3 |  |  |  | 83.3 | 83.2 | 83.3 | 42.4 | 51.9 | 50.0 | 70.8 | top |  |
| 32 | Stormroot Bindings (278213) | 83.2 |  |  |  | 83.2 | 82.6 | 83.2 | 44.7 | 45.3 | 46.9 | 43.1 | top |  |
| 36 | Blackmaw Bindings (287030) | 80.3 |  |  |  | 80.3 | 79.4 | 80.3 | 41.4 | 48.8 | 47.8 | 65.4 | top |  |
| 39 | Satyrhide Armbands (270125) | 79.0 |  |  |  | 79.0 | 77.7 | 79.0 | 40.5 | 48.3 | 47.1 | 64.9 | top |  |
| 42 | Shadowcraft Bracers (16710) | 75.0 |  |  | 2.8 | 77.9 | 77.6 | 77.9 | 39.9 | 48.4 | 46.4 | 64.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Bindings of Elements (16671) | 60.1 |  |  | 3.0 | 63.2 | 65.4 | 63.2 | 32.4 | 33.1 | 33.4 | 32.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Dreadmist Bracers (16703) | 37.1 |  |  | 3.0 | 40.2 | 39.2 | 40.2 | 21.0 | 21.8 | 21.9 | 21.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Devout Bracers (16697) | 29.3 |  |  | 5.5 | 34.8 | 33.5 | 34.8 | 19.6 | 20.1 | 20.5 | 20.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Bindings (16683) | 27.6 |  |  | 3.0 | 30.7 | 31.5 | 30.7 | 17.0 | 17.9 | 19.0 | 18.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Bracers (16714) | 24.7 |  |  | 4.0 | 28.7 | 27.6 | 28.7 | 17.9 | 18.3 | 19.0 | 19.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felclaw Gauntlets (278655) | 174.1 |  |  |  | 174.1 | 172.7 | 174.1 | 86.2 | 99.5 | 96.5 | 122.9 | top |  |
| 2 | Mourning Handguards (279257) | 171.5 |  |  |  | 171.5 | 170.2 | 171.5 | 84.5 | 97.4 | 94.3 | 119.1 | top, guide |  |
| 3 | Premier Champion's Linked Gauntlets (272539) | 144.9 |  |  | 24.2 | 169.1 | 169.9 | 169.1 | 95.2 | 97.4 | 96.1 | 93.5 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 4 | Premier Champion's Mail Gauntlets (273337) | 144.1 |  |  | 24.2 | 168.3 | 168.4 | 168.3 | 94.1 | 96.4 | 94.8 | 92.2 | top |  |
| 5 | Premier Champion's Ringmail Gauntlets (273345) | 141.8 |  |  | 24.2 | 166.1 | 165.4 | 166.1 | 91.6 | 93.7 | 92.6 | 90.0 | top |  |
| 6 | Mooncrusher Handguards (278924) | 158.2 |  |  |  | 158.2 | 156.7 | 158.2 | 76.4 | 82.1 | 89.5 | 108.2 | top | yes |
| 7 | Gauntlets of Deftness (22410) | 156.3 |  |  |  | 156.3 | 155.5 | 156.3 | 77.5 | 89.3 | 86.5 | 110.7 | top, guide |  |
| 8 | Longwatch Handguards (278205) | 148.8 |  |  |  | 148.8 | 145.2 | 148.8 | 77.5 | 92.6 | 90.7 | 125.1 | top |  |
| 9 | Talons of the Iron Raven (279503) | 146.5 |  |  |  | 146.5 | 145.2 | 146.5 | 75.5 | 86.7 | 92.1 | 122.2 | top, current |  |
| 10 | Gloves of Bitter Service (278464) | 134.8 |  |  |  | 134.8 | 144.8 | 134.8 | 64.6 | 70.0 | 80.5 | 105.1 | top |  |
| 11 | Desertstalkers's Gauntlets (20713) | 142.5 |  |  |  | 142.5 | 141.6 | 142.5 | 70.0 | 79.9 | 77.4 | 96.2 | top |  |
| 12 | Raider Gloves (272099) | 141.9 |  |  |  | 141.9 | 141.8 | 141.9 | 71.1 | 86.5 | 83.1 | 115.7 | top |  |
| 13 | Raider Handguards (272101) | 141.4 |  |  |  | 141.4 | 140.4 | 141.4 | 70.5 | 72.3 | 71.7 | 70.4 | top |  |
| 14 | Spiritcaller Grips (280952) | 125.0 |  |  | 2.7 | 127.7 | 139.4 | 127.7 | 69.4 | 70.6 | 72.3 | 67.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Voone's Vice Grips (13963) | 118.9 |  |  |  | 118.9 | 136.5 | 118.9 | 57.2 | 63.3 | 61.1 | 70.8 | top, guide |  |
| 16 | Spiritcaller Gloves (280958) | 125.2 |  |  | 0.7 | 125.9 | 135.7 | 125.9 | 65.4 | 66.6 | 68.5 | 63.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Thunderwake Handguards (278510) | 119.4 |  |  |  | 119.4 | 135.7 | 119.4 | 58.9 | 60.5 | 59.5 | 57.7 | top |  |
| 18 | Scalegut Clenchers (275616) | 134.9 |  |  |  | 134.9 | 135.2 | 134.9 | 66.8 | 74.0 | 72.5 | 82.3 | top, guide |  |
| 19 | Legionmaster's Handgrips (278988) | 115.3 |  |  |  | 115.3 | 133.2 | 115.3 | 59.8 | 61.8 | 62.7 | 61.6 | top |  |
| 20 | Albinofur Grips (280026) | 136.5 |  | -4.2 |  | 132.3 | 132.6 | 132.3 | 61.5 | 69.4 | 66.6 | 79.9 | top |  |
| 21 | Quickdraw Gloves (18377) | 132.3 |  |  |  | 132.3 | 128.5 | 132.3 | 62.7 | 72.4 | 81.6 | 119.7 | top |  |
| 22 | Godhunter Grips (278390) | 124.6 |  |  |  | 124.6 | 130.8 | 124.6 | 62.8 | 74.0 | 71.6 | 94.1 | top |  |
| 23 | Gloves of Stolen Divinity (280209) | 129.5 |  |  |  | 129.5 | 128.0 | 129.5 | 66.7 | 79.5 | 77.4 | 104.2 | top |  |
| 24 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 128.4 |  |  |  | 128.4 | 128.5 | 128.4 | 62.5 | 71.6 | 69.0 | 86.4 | top |  |
| 25 | Beaststalker's Gloves (16676) | 122.4 |  |  | 5.8 | 128.1 | 126.2 | 128.1 | 66.1 | 74.5 | 73.2 | 90.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Spiritcaller Gauntlets (280949) | 126.2 |  |  | 0.7 | 126.8 | 125.4 | 126.8 | 66.4 | 67.9 | 69.4 | 64.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Masterwork Gauntlets of Agility (10268, suffix 363) | 111.9 |  |  |  | 111.9 | 111.1 | 111.9 | 56.6 | 68.0 | 65.8 | 92.2 | top |  |
| 29 | Triumphant Gauntlets of Agility (15682, suffix 363) | 111.9 |  |  |  | 111.9 | 111.1 | 111.9 | 56.6 | 68.0 | 65.8 | 92.2 | top |  |
| 30 | Savage Gladiator Grips (11730) | 118.0 |  |  | 5.8 | 123.8 | 123.1 | 123.8 | 64.0 | 70.2 | 68.8 | 78.8 | set partner |  |
| 32 | Spiritcaller Grips (273933) | 108.3 |  |  | 2.7 | 111.1 | 121.6 | 111.1 | 60.5 | 61.6 | 63.0 | 59.0 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 33 | Starbreaker Gauntlets (278496) | 121.1 |  |  |  | 121.1 | 119.7 | 121.1 | 65.0 | 66.4 | 67.4 | 66.9 | top |  |
| 34 | Raider Gloves (272100) | 120.0 |  |  |  | 120.0 | 119.9 | 120.0 | 60.3 | 73.4 | 70.6 | 98.4 | top |  |
| 35 | Plaguebat Fur Gloves (18744) | 120.0 |  |  |  | 120.0 | 118.3 | 120.0 | 55.6 | 65.0 | 67.2 | 92.3 | top |  |
| 36 | Premier Linked Grips (272485) | 110.1 |  |  | 9.1 | 119.2 | 119.7 | 119.2 | 63.0 | 64.6 | 63.7 | 61.8 | set partner |  |
| 39 | Spiritcaller Gloves (276539) | 108.9 |  |  | 0.7 | 109.5 | 118.5 | 109.5 | 57.0 | 58.0 | 59.6 | 55.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 49 | Spiritcaller Gauntlets (273937) | 109.7 |  |  | 0.7 | 110.3 | 109.1 | 110.3 | 57.7 | 59.1 | 60.3 | 56.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 67 | Bloodmail Gauntlets (14615) | 93.9 |  |  | 3.3 | 97.2 | 95.6 | 97.2 | 51.6 | 52.9 | 53.2 | 52.5 | set partner |  |
| 72 | Shadowcraft Gloves (16712) | 91.2 |  |  | 2.8 | 94.0 | 93.2 | 94.0 | 48.2 | 56.2 | 55.0 | 71.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Gauntlets of Elements (16672) | 73.0 |  |  | 3.0 | 76.0 | 84.3 | 76.0 | 39.2 | 39.7 | 40.6 | 40.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Cadaverous Gloves (14640) | 62.5 |  |  | 1.4 | 63.9 | 64.8 | 63.9 | 33.1 | 33.8 | 33.0 | 32.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 134 | Dreadmist Wraps (16705) | 47.8 |  |  | 3.0 | 50.8 | 60.8 | 50.8 | 25.0 | 25.9 | 26.2 | 25.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Stormshroud Gloves (21278) | 33.9 |  |  | 0.4 | 34.4 | 44.4 | 34.4 | 18.6 | 19.0 | 19.3 | 19.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 165 | Devout Gloves (16692) | 37.3 |  |  | 5.5 | 42.8 | 40.7 | 42.8 | 23.4 | 23.9 | 24.8 | 24.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Gloves (16684) | 38.6 |  |  | 3.0 | 41.6 | 39.5 | 41.6 | 22.1 | 22.7 | 23.6 | 23.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Wildheart Gloves (16717) | 32.5 |  |  | 4.0 | 36.5 | 33.8 | 36.5 | 20.4 | 20.3 | 21.9 | 22.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (44 of 1619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 203.8 |  |  |  | 203.8 | 198.4 | 203.8 | 96.5 | 115.2 | 125.8 | 188.1 | top | yes |
| 2 | Darklash Girdle (278951) | 171.2 |  |  |  | 171.2 | 168.1 | 171.2 | 86.3 | 99.7 | 97.4 | 124.0 | top, current |  |
| 3 | Blackmaw Chain Belt (280067) | 160.5 |  |  |  | 160.5 | 160.0 | 160.5 | 78.0 | 92.6 | 93.8 | 135.7 | top, guide |  |
| 4 | Belt of Endless Marches (278256) | 159.9 |  |  |  | 159.9 | 157.2 | 159.9 | 80.4 | 95.6 | 93.3 | 126.8 | top |  |
| 5 | Premier Legionnaire's Mail Waistband (273338) | 142.2 |  |  |  | 142.2 | 141.9 | 142.2 | 68.7 | 71.2 | 69.7 | 66.9 | top |  |
| 6 | Lover's Guile (278965) | 127.4 |  |  |  | 127.4 | 141.4 | 127.4 | 63.5 | 75.8 | 73.0 | 97.9 | top |  |
| 7 | Premier Legionnaire's Linked Waistband (272540) | 136.3 |  |  |  | 136.3 | 136.8 | 136.3 | 66.0 | 68.3 | 67.1 | 64.5 | top |  |
| 8 | Warbelt of the Wildlord (279497) | 125.6 |  |  |  | 125.6 | 135.4 | 125.6 | 64.0 | 65.7 | 65.6 | 64.0 | top |  |
| 9 | Premier Legionnaire's Ringmail Waistband (273346) | 134.8 |  |  |  | 134.8 | 134.0 | 134.8 | 64.0 | 66.1 | 65.1 | 62.5 | top |  |
| 10 | Scalegut Belt (275617) | 132.7 |  |  |  | 132.7 | 132.7 | 132.7 | 66.5 | 75.1 | 73.8 | 87.2 | top, guide |  |
| 11 | Waistband of Ala'ro (278320) | 118.4 |  |  |  | 118.4 | 129.8 | 118.4 | 58.6 | 60.3 | 59.4 | 57.5 | top |  |
| 12 | Sash of the Grand Hunt (22207) | 127.8 |  |  |  | 127.8 | 127.3 | 127.8 | 62.6 | 71.8 | 69.4 | 86.9 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 127.3 |  |  |  | 127.3 | 127.6 | 127.3 | 61.2 | 69.0 | 66.3 | 79.6 | top |  |
| 14 | Veilpiercer Girdle (280070) | 127.0 |  |  |  | 127.0 | 122.6 | 127.0 | 57.8 | 65.7 | 74.9 | 107.0 | top |  |
| 15 | Foresight Girdle of Agility (13387, suffix 362) | 107.1 |  |  |  | 107.1 | 106.4 | 107.1 | 54.2 | 65.1 | 62.9 | 88.1 | top |  |
| 15 | Foresight Girdle of the Monkey (13387, suffix 621) | 122.1 |  |  |  | 122.1 | 122.1 | 122.1 | 59.4 | 68.0 | 65.5 | 81.7 | top |  |
| 16 | Bloodmail Belt (14614) | 117.1 |  |  | 3.3 | 120.4 | 119.9 | 120.4 | 62.3 | 69.7 | 68.4 | 82.6 | top |  |
| 17 | Marksman's Girdle (22232) | 109.9 |  |  |  | 109.9 | 120.1 | 109.9 | 55.6 | 67.0 | 64.9 | 91.4 | top |  |
| 18 | Starcaller Cord (279489) | 115.4 |  |  |  | 115.4 | 118.7 | 115.4 | 58.6 | 60.7 | 61.1 | 59.5 | top |  |
| 19 | Masterwork Girdle of Agility (10269, suffix 362) | 103.0 |  |  |  | 103.0 | 102.3 | 103.0 | 52.2 | 63.0 | 60.9 | 86.1 | top |  |
| 19 | Masterwork Girdle of the Monkey (10269, suffix 621) | 118.0 |  |  |  | 118.0 | 118.0 | 118.0 | 57.4 | 65.9 | 63.5 | 79.7 | top |  |
| 20 | Girdle of Soothing Winds (278295) | 117.9 |  |  |  | 117.9 | 115.4 | 117.9 | 59.8 | 61.7 | 61.7 | 60.5 | top |  |
| 21 | Mercurial Girdle of Agility (10154, suffix 362) | 102.2 |  |  |  | 102.2 | 101.5 | 102.2 | 51.8 | 62.6 | 60.5 | 85.7 | top |  |
| 21 | Mercurial Girdle of the Monkey (10154, suffix 621) | 117.2 |  |  |  | 117.2 | 117.2 | 117.2 | 57.0 | 65.5 | 63.1 | 79.3 | top |  |
| 22 | Frostwolf Mail Belt (19088) | 116.8 |  |  |  | 116.8 | 115.7 | 116.8 | 57.5 | 65.1 | 63.4 | 77.4 | top, guide |  |
| 23 | Warpwood Binding (18393) | 115.9 |  |  |  | 115.9 | 113.8 | 115.9 | 58.7 | 66.7 | 65.4 | 81.1 | top, guide |  |
| 24 | Triumphant Girdle of Agility (15683, suffix 362) | 101.4 |  |  |  | 101.4 | 100.7 | 101.4 | 51.4 | 62.2 | 60.1 | 85.3 | top |  |
| 25 | Magnificent Belt of Agility (15673, suffix 361) | 97.4 |  |  |  | 97.4 | 96.7 | 97.4 | 49.4 | 59.7 | 57.6 | 81.6 | top |  |
| 26 | Vosh'gajin's Strand (13962) | 109.7 |  |  |  | 109.7 | 105.4 | 109.7 | 51.7 | 58.8 | 69.8 | 106.5 | top |  |
| 27 | Moonsplitter Cord (278308) | 100.6 |  |  |  | 100.6 | 108.6 | 100.6 | 53.5 | 66.8 | 65.4 | 96.1 | top |  |
| 29 | Nagmara's Whipping Belt (11866) | 107.6 |  |  |  | 107.6 | 104.5 | 107.6 | 48.6 | 52.5 | 62.2 | 84.1 | top |  |
| 36 | Belt of the Trickster (22325) | 105.1 |  |  |  | 105.1 | 104.7 | 105.1 | 52.2 | 64.5 | 61.7 | 88.5 | top |  |
| 40 | Beaststalker's Belt (16680) | 97.2 |  |  | 5.8 | 103.0 | 101.3 | 103.0 | 54.8 | 60.7 | 60.4 | 72.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Defiler's Mail Girdle (20195) | 88.7 |  |  | 6.3 | 95.0 | 92.5 | 95.0 | 51.2 | 52.6 | 52.9 | 52.2 | set partner |  |
| 56 | Defiler's Chain Girdle (20150) | 87.5 |  |  | 6.3 | 93.9 | 93.3 | 93.9 | 51.2 | 52.3 | 51.9 | 51.0 | set partner |  |
| 62 | Shadowcraft Belt (16713) | 88.0 |  |  | 2.8 | 90.8 | 89.9 | 90.8 | 46.6 | 54.5 | 53.4 | 70.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Cord of Elements (16673) | 73.5 |  |  | 3.0 | 76.5 | 77.2 | 76.5 | 40.8 | 42.0 | 43.5 | 43.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Cadaverous Belt (14636) | 74.8 |  |  | 1.4 | 76.2 | 77.0 | 76.2 | 38.2 | 41.3 | 42.4 | 52.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 98 | Defiler's Lizardhide Girdle (20171) | 68.4 |  |  | 6.3 | 74.7 | 72.0 | 74.7 | 41.6 | 42.7 | 43.2 | 42.9 | set partner |  |
| 100 | Defiler's Leather Girdle (20190) | 67.2 |  |  | 6.3 | 73.5 | 72.8 | 73.5 | 41.6 | 42.4 | 42.3 | 41.7 | set partner |  |
| 133 | Wildheart Belt (16716) | 52.1 |  |  | 4.0 | 56.0 | 54.0 | 56.0 | 29.6 | 30.4 | 31.0 | 30.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Dreadmist Belt (16702) | 42.0 |  |  | 3.0 | 45.1 | 44.7 | 45.1 | 24.1 | 25.1 | 25.9 | 25.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Magister's Belt (16685) | 33.5 |  |  | 3.0 | 36.6 | 36.2 | 36.6 | 21.0 | 21.9 | 22.7 | 22.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Devout Belt (16696) | 28.2 |  |  | 5.5 | 33.7 | 31.3 | 33.7 | 20.2 | 20.7 | 21.8 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2011 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Premier General's Linked Leggings (272544) | 230.7 |  |  | 24.2 | 255.0 | 255.7 | 255.0 | 135.3 | 143.1 | 145.6 | 165.6 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled | yes |
| 2 | Outrider's Chain Leggings (22673) | 230.1 |  |  |  | 230.1 | 239.4 | 230.1 | 115.3 | 135.5 | 131.2 | 173.9 | top |  |
| 3 | Prestor's Stride (278553) | 222.1 |  |  |  | 222.1 | 232.2 | 222.1 | 109.6 | 125.4 | 121.7 | 152.5 | top |  |
| 4 | Premier General's Mail Leggings (273342) | 200.2 |  |  | 24.2 | 224.4 | 223.2 | 224.4 | 122.3 | 125.5 | 123.8 | 120.6 | top |  |
| 5 | Premier General's Ringmail Leggings (273350) | 198.8 |  |  | 24.2 | 223.1 | 221.7 | 223.1 | 121.0 | 124.2 | 122.5 | 119.2 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 219.6 |  |  |  | 219.6 | 218.6 | 219.6 | 111.4 | 129.3 | 126.7 | 162.1 | top, guide |  |
| 7 | Greatbear Legguards (278958) | 211.6 |  |  |  | 211.6 | 208.9 | 211.6 | 102.3 | 116.2 | 124.4 | 165.5 | top |  |
| 8 | Outrider's Leather Pants (22740) | 204.6 |  |  |  | 204.6 | 203.2 | 204.6 | 100.7 | 117.8 | 113.4 | 146.2 | top |  |
| 9 | Nightsaber Leggings (279488) | 191.7 |  |  |  | 191.7 | 203.3 | 191.7 | 92.6 | 109.5 | 104.6 | 136.9 | top |  |
| 10 | Leggings of Borrowed Flesh (278436) | 196.5 |  |  |  | 196.5 | 192.0 | 196.5 | 101.8 | 119.9 | 117.7 | 158.5 | top |  |
| 11 | Leggings of Forgotten Duty (278248) | 187.6 |  |  |  | 187.6 | 183.5 | 187.6 | 87.7 | 94.6 | 109.5 | 143.5 | top |  |
| 12 | Dusksong Dungarees (278294) | 186.2 |  |  |  | 186.2 | 185.1 | 186.2 | 93.3 | 111.1 | 106.5 | 138.5 | top, current |  |
| 13 | Kaldorei Resistance Leggings (278511) | 185.9 |  |  |  | 185.9 | 185.7 | 185.9 | 93.0 | 100.4 | 99.0 | 109.6 | top |  |
| 14 | Tristam Legguards (12964) | 183.2 |  |  |  | 183.2 | 183.9 | 183.2 | 88.6 | 97.0 | 101.3 | 131.9 | top, guide |  |
| 15 | Spiritcaller Leggings (280954) | 179.8 |  |  | 2.7 | 182.5 | 181.0 | 182.5 | 98.5 | 100.5 | 103.0 | 97.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Spiritcaller Pants (280947) | 181.5 |  |  | 0.7 | 182.2 | 178.4 | 182.2 | 94.5 | 96.5 | 99.1 | 93.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 17 | Warstrife Leggings (11821) | 181.9 |  |  |  | 181.9 | 179.3 | 181.9 | 84.7 | 96.8 | 106.8 | 153.2 | top |  |
| 18 | Leggings of Destruction (18524) | 181.8 |  |  |  | 181.8 | 179.5 | 181.8 | 90.0 | 99.7 | 97.5 | 113.3 | top, guide |  |
| 19 | Spiritcaller Kilt (280960) | 180.7 |  |  | 0.7 | 181.3 | 180.7 | 181.3 | 95.1 | 97.0 | 98.4 | 92.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Savage Gladiator Leggings (11728) | 174.8 |  |  | 5.8 | 180.7 | 181.1 | 180.7 | 92.1 | 103.2 | 100.3 | 121.0 | top |  |
| 21 | Beaststalker's Pants (16678) | 172.0 |  |  | 5.8 | 177.8 | 175.3 | 177.8 | 92.6 | 107.1 | 105.2 | 137.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Masterwork Legplates of Agility (10273, suffix 371) | 156.9 |  |  |  | 156.9 | 155.9 | 156.9 | 79.4 | 95.2 | 92.0 | 128.5 | top |  |
| 23 | Masterwork Legplates of the Monkey (10273, suffix 638) | 175.6 |  |  |  | 175.6 | 175.7 | 175.6 | 85.4 | 97.1 | 93.6 | 115.5 | top |  |
| 24 | Premier Linked Leggings (272488) | 164.6 |  |  | 9.1 | 173.8 | 174.3 | 173.8 | 88.7 | 93.1 | 93.8 | 102.1 | top |  |
| 25 | Mercurial Legguards of Agility (10162, suffix 370) | 153.2 |  |  |  | 153.2 | 152.2 | 153.2 | 77.5 | 92.7 | 89.7 | 124.9 | top |  |
| 26 | Triumphant Legplates of Agility (15685, suffix 370) | 153.2 |  |  |  | 153.2 | 152.2 | 153.2 | 77.5 | 92.7 | 89.7 | 124.9 | top |  |
| 27 | Cenarion Reservist's Legguards (20702) | 167.3 |  |  |  | 167.3 | 167.0 | 167.3 | 91.8 | 99.1 | 102.5 | 107.2 | top |  |
| 28 | Magnificent Leggings of Agility (15676, suffix 370) | 150.8 |  |  |  | 150.8 | 149.8 | 150.8 | 76.3 | 91.5 | 88.5 | 123.7 | top |  |
| 30 | Leggings of Freedom and Sorrow (270115) | 165.1 |  |  |  | 165.1 | 161.7 | 165.1 | 77.0 | 89.4 | 95.8 | 134.8 | top |  |
| 31 | Bloodmail Legguards (14612) | 161.7 |  |  | 3.3 | 165.0 | 164.3 | 165.0 | 84.3 | 92.4 | 90.9 | 104.6 | set partner |  |
| 37 | Spiritcaller Leggings (273932) | 155.9 |  |  | 2.7 | 158.6 | 157.4 | 158.6 | 86.3 | 88.0 | 90.4 | 84.7 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 39 | Spearfisher's Waders (287031) | 158.3 |  |  |  | 158.3 | 155.7 | 158.3 | 79.8 | 93.3 | 95.4 | 135.1 | top |  |
| 41 | Spiritcaller Pants (273936) | 155.3 |  |  | 0.7 | 156.0 | 152.5 | 156.0 | 81.1 | 82.9 | 85.3 | 80.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 43 | Spiritcaller Kilt (276538) | 154.2 |  |  | 0.7 | 154.9 | 154.3 | 154.9 | 81.4 | 83.0 | 84.3 | 78.7 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 48 | Cured Staghide Leggings (276339) | 151.0 |  |  |  | 151.0 | 147.1 | 151.0 | 70.2 | 81.5 | 89.6 | 129.2 | top |  |
| 56 | Shadowcraft Pants (16709) | 139.8 |  |  | 2.8 | 142.7 | 141.0 | 142.7 | 71.3 | 85.4 | 82.7 | 112.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Kilt of Elements (16668) | 109.7 |  |  | 3.0 | 112.7 | 112.4 | 112.7 | 58.4 | 59.5 | 61.3 | 60.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Cadaverous Leggings (14638) | 104.5 |  |  | 1.4 | 105.9 | 107.1 | 105.9 | 52.6 | 56.2 | 56.8 | 65.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 116 | Defias Enforcer's Legguards (276746) | 89.8 |  |  |  | 89.8 | 100.5 | 89.8 | 45.6 | 56.4 | 54.4 | 79.6 | unvalued: set not in the sim |  |
| 133 | Wildheart Kilt (16719) | 82.1 |  |  | 4.0 | 86.1 | 84.6 | 86.1 | 45.2 | 46.3 | 47.0 | 45.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Stormshroud Pants (15057) | 79.1 |  |  | 0.4 | 79.5 | 76.2 | 79.5 | 41.6 | 46.7 | 51.6 | 73.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Dreadmist Leggings (16699) | 62.9 |  |  | 3.0 | 66.0 | 63.5 | 66.0 | 33.5 | 34.4 | 35.3 | 34.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Leggings (16687) | 55.1 |  |  | 3.0 | 58.2 | 65.8 | 58.2 | 29.6 | 30.4 | 31.5 | 30.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Devout Skirt (16694) | 55.4 |  |  | 5.5 | 60.9 | 58.0 | 60.9 | 32.3 | 33.0 | 34.2 | 33.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | The Postmaster's Trousers (13389) | 57.3 |  |  | 1.5 | 58.8 | 56.3 | 58.8 | 30.2 | 31.1 | 32.0 | 31.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (45 of 1685 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 173.8 |  |  |  | 173.8 | 185.6 | 173.8 | 86.9 | 100.0 | 97.5 | 124.4 | top, current | yes |
| 2 | Pulsewalker Boots (278919) | 173.0 |  |  |  | 173.0 | 171.2 | 173.0 | 86.8 | 100.9 | 98.0 | 127.1 | top |  |
| 3 | Premier Centurion's Mail Boots (273336) | 141.6 |  |  | 24.2 | 165.8 | 164.5 | 165.8 | 94.1 | 96.3 | 95.3 | 93.3 | top |  |
| 4 | Premier Centurion's Linked Boots (272538) | 140.4 |  |  | 24.2 | 164.7 | 165.3 | 164.7 | 93.7 | 95.7 | 94.7 | 92.6 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 5 | Premier Centurion's Ringmail Boots (273344) | 138.2 |  |  | 24.2 | 162.5 | 162.3 | 162.5 | 91.2 | 93.3 | 92.0 | 89.8 | top |  |
| 6 | Ashleaf Treads (278409) | 147.2 |  |  |  | 147.2 | 159.1 | 147.2 | 67.8 | 72.2 | 80.1 | 98.2 | top |  |
| 7 | Defiler's Chain Greaves (20154) | 148.2 |  |  | 6.3 | 154.5 | 153.9 | 154.5 | 78.8 | 88.3 | 85.7 | 103.0 | top, guide |  |
| 8 | Defiler's Mail Greaves (20199) | 148.2 |  |  | 6.3 | 154.5 | 153.9 | 154.5 | 78.8 | 88.3 | 85.7 | 103.0 | top |  |
| 9 | Drudge Boots (21532) | 148.7 |  |  |  | 148.7 | 149.0 | 148.7 | 81.4 | 91.2 | 93.2 | 104.5 | top |  |
| 10 | Stillwater Striders (278930) | 148.5 |  |  |  | 148.5 | 146.6 | 148.5 | 74.3 | 89.5 | 86.3 | 117.6 | top |  |
| 11 | Boots of Hidden Tracks (278503) | 148.3 |  |  |  | 148.3 | 147.7 | 148.3 | 73.6 | 90.5 | 86.6 | 123.2 | top |  |
| 12 | Beaststalker's Boots (16675) | 142.0 |  |  | 5.8 | 147.8 | 147.1 | 147.8 | 76.2 | 88.3 | 85.5 | 111.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Ash Covered Boots (18716) | 145.9 |  |  |  | 145.9 | 144.2 | 145.9 | 69.2 | 82.6 | 87.8 | 132.2 | top |  |
| 14 | Foreststalker Treads (278480) | 142.5 |  |  |  | 142.5 | 140.9 | 142.5 | 70.6 | 83.3 | 80.4 | 105.1 | top |  |
| 15 | Timmy's Galoshes (13402) | 141.8 |  |  |  | 141.8 | 140.7 | 141.8 | 70.3 | 81.0 | 78.7 | 100.3 | top, guide |  |
| 16 | Savage Gladiator Greaves (11731) | 135.1 |  |  | 5.8 | 140.9 | 141.2 | 140.9 | 72.7 | 81.8 | 79.5 | 97.1 | top, guide |  |
| 17 | Octoclaw Chain Boots (280017) | 139.3 |  |  |  | 139.3 | 138.3 | 139.3 | 68.1 | 75.6 | 73.7 | 86.0 | top |  |
| 18 | Swiftdart Battleboots (13284) | 137.0 |  |  |  | 137.0 | 135.9 | 137.0 | 67.9 | 78.1 | 75.8 | 96.2 | top, guide |  |
| 19 | Spiritcaller Boots (280959) | 134.4 |  |  | 0.7 | 135.1 | 134.9 | 135.1 | 71.5 | 72.8 | 73.9 | 69.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Spiritcaller Greaves (280945) | 132.4 |  |  | 0.7 | 133.1 | 131.4 | 133.1 | 68.8 | 69.9 | 71.8 | 67.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Wind Dancer Boots (13260) | 132.0 |  |  |  | 132.0 | 129.7 | 132.0 | 64.8 | 75.7 | 79.3 | 116.1 | top |  |
| 22 | Windreaver Greaves (13967) | 120.3 |  |  |  | 120.3 | 130.7 | 120.3 | 61.0 | 71.9 | 69.9 | 95.1 | top |  |
| 23 | Bloodmail Boots (14616) | 116.0 |  |  | 3.3 | 119.3 | 130.3 | 119.3 | 61.3 | 66.7 | 65.7 | 74.9 | set partner |  |
| 24 | Spiritcaller Treads (280953) | 127.4 |  |  | 2.7 | 130.2 | 128.9 | 130.2 | 72.7 | 73.8 | 76.2 | 72.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Masterwork Boots of Agility (10270, suffix 363) | 117.5 |  |  |  | 117.5 | 116.8 | 117.5 | 59.4 | 70.9 | 68.6 | 95.0 | top |  |
| 26 | Triumphant Sabatons of Agility (15678, suffix 363) | 117.5 |  |  |  | 117.5 | 116.8 | 117.5 | 59.4 | 70.9 | 68.6 | 95.0 | top |  |
| 28 | Defiler's Leather Boots (20186) | 119.8 |  |  | 6.3 | 126.1 | 126.5 | 126.1 | 64.8 | 72.5 | 70.0 | 83.4 | set partner |  |
| 32 | Fleetfoot Greaves (11627) | 124.5 |  |  |  | 124.5 | 123.5 | 124.5 | 62.3 | 73.1 | 70.9 | 94.3 | top |  |
| 39 | Boots of Ferocity (22472) | 121.3 |  |  |  | 121.3 | 119.3 | 121.3 | 57.7 | 65.4 | 70.9 | 96.5 | top |  |
| 41 | Premier Linked Greaves (272609) | 110.6 |  |  | 9.1 | 119.8 | 120.4 | 119.8 | 63.3 | 64.8 | 63.8 | 62.1 | set partner |  |
| 45 | Defiler's Lizardhide Boots (20167) | 111.3 |  |  | 6.3 | 117.7 | 117.5 | 117.7 | 60.9 | 66.5 | 64.7 | 73.3 | set partner |  |
| 46 | Spiritcaller Boots (276541) | 116.9 |  |  | 0.7 | 117.6 | 117.5 | 117.6 | 62.3 | 63.4 | 64.4 | 60.2 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 48 | Spiritcaller Greaves (273939) | 115.0 |  |  | 0.7 | 115.6 | 114.2 | 115.6 | 59.8 | 60.8 | 62.4 | 58.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Spiritcaller Treads (273935) | 111.9 |  |  | 2.7 | 114.6 | 113.2 | 114.6 | 64.0 | 65.1 | 67.2 | 63.6 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 54 | Mongoose Boots (18506) | 114.0 |  |  |  | 114.0 | 113.5 | 114.0 | 56.6 | 69.5 | 66.6 | 94.6 | top |  |
| 55 | Shadowcraft Boots (16711) | 107.4 |  |  | 2.8 | 110.2 | 113.2 | 110.2 | 56.0 | 67.9 | 65.1 | 90.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Boots of Elements (16670) | 92.1 |  |  | 3.0 | 95.1 | 93.4 | 95.1 | 49.9 | 54.7 | 54.7 | 66.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Cadaverous Walkers (14641) | 92.3 |  |  | 1.4 | 93.7 | 94.8 | 93.7 | 45.4 | 46.9 | 45.2 | 43.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 128 | Defias Enforcer's Prowlers (287021) | 68.9 |  |  |  | 68.9 | 69.9 | 68.9 | 33.1 | 34.3 | 33.1 | 31.4 | unvalued: set not in the sim |  |
| 143 | Dreadmist Sandals (16704) | 59.9 |  |  | 3.0 | 62.9 | 62.2 | 62.9 | 31.3 | 32.4 | 32.1 | 30.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Boots (16715) | 58.7 |  |  | 4.0 | 62.6 | 60.7 | 62.6 | 32.0 | 32.7 | 33.3 | 32.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | The Postmaster's Treads (13391) | 55.2 |  |  | 1.5 | 56.7 | 55.5 | 56.7 | 28.4 | 29.5 | 29.5 | 28.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 172 | Devout Sandals (16691) | 41.1 |  |  | 5.5 | 46.6 | 44.6 | 46.6 | 25.1 | 25.6 | 26.5 | 25.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Magister's Boots (16682) | 38.2 |  |  | 3.0 | 41.3 | 39.1 | 41.3 | 22.3 | 22.8 | 23.8 | 23.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Stormcloth Boots (10039) | 40.3 |  |  |  | 40.3 | 41.0 | 40.3 | 20.7 | 21.3 | 20.7 | 19.7 | unvalued: set not in the sim |  |

## finger (38 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 109.2 |  |  |  | 109.2 | 106.7 | 109.2 | 49.3 | 53.1 | 61.3 | 80.2 | top | yes |
| 2 | Drakeclaw Band of Eluding (10795, suffix 1769) | 75.5 |  |  |  | 75.5 | 73.0 | 75.5 | 35.5 | 45.5 | 53.4 | 95.6 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 94.2 |  |  |  | 94.2 | 92.0 | 94.2 | 43.2 | 48.3 | 55.5 | 74.5 | top, current | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 87.1 |  |  |  | 87.1 | 84.8 | 87.1 | 40.1 | 45.0 | 52.4 | 71.7 | top, guide |  |
| 5 | The Uncertain Circle (278945) | 86.1 |  |  |  | 86.1 | 86.3 | 86.1 | 44.4 | 56.9 | 53.5 | 77.8 | top, current |  |
| 6 | Gloomrunner's Ring (278426) | 64.8 |  |  |  | 64.8 | 82.0 | 64.8 | 31.1 | 38.8 | 36.7 | 51.8 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 77.0 |  |  |  | 77.0 | 75.0 | 77.0 | 35.7 | 40.2 | 46.6 | 63.5 | top, guide |  |
| 8 | Basaltus' Seal (278269) | 71.7 |  |  |  | 71.7 | 69.0 | 71.7 | 35.5 | 38.7 | 59.7 | 76.5 | top |  |
| 9 | Ring of Awareness (272409) | 74.1 |  |  |  | 74.1 | 70.8 | 74.1 | 32.6 | 36.1 | 46.2 | 68.5 | top |  |
| 10 | Prismatic Band of Eluding (12017, suffix 1772) | 56.5 |  |  |  | 56.5 | 55.7 | 56.5 | 27.7 | 37.0 | 40.2 | 73.2 | top |  |
| 11 | Jungle Ring of Eluding (12016, suffix 1771) | 53.8 |  |  |  | 53.8 | 53.2 | 53.8 | 26.4 | 35.1 | 38.4 | 70.1 | top |  |
| 12 | Band of the Steadfast Hero (22331) | 67.8 |  |  |  | 67.8 | 65.4 | 67.8 | 29.9 | 32.9 | 40.5 | 57.4 | top |  |
| 13 | Naglering (11669) | 66.9 | 0.5 |  |  | 67.5 | 65.7 | 67.5 | 30.3 | 32.6 | 37.6 | 49.5 | top |  |
| 14 | Dark Iron Ring of Eluding (11945, suffix 1766) | 51.2 |  |  |  | 51.2 | 50.6 | 51.2 | 25.0 | 33.2 | 36.6 | 67.1 | top |  |
| 15 | Arctic Ring of Eluding (12014, suffix 1766) | 51.2 |  |  |  | 51.2 | 50.6 | 51.2 | 25.0 | 33.2 | 36.6 | 67.1 | top |  |
| 16 | Swamp Ring of Eluding (12015, suffix 1766) | 51.2 |  |  |  | 51.2 | 50.6 | 51.2 | 25.0 | 33.2 | 36.6 | 67.1 | top |  |
| 17 | Cutthroat's Signet (272408) | 55.6 |  |  |  | 55.6 | 66.8 | 55.6 | 27.3 | 35.2 | 33.3 | 50.2 | top, guide |  |
| 18 | Ring of Root and Star (278506) | 65.3 |  |  |  | 65.3 | 64.9 | 65.3 | 32.0 | 35.7 | 38.7 | 47.9 | top |  |
| 19 | Purified Loop (278927) | 65.2 |  |  |  | 65.2 | 62.4 | 65.2 | 28.6 | 31.5 | 37.9 | 52.2 | top |  |
| 20 | Ezra's Seal of Authenticity (276396) | 63.0 |  |  |  | 63.0 | 62.3 | 63.0 | 29.0 | 32.9 | 37.9 | 55.3 | top |  |
| 21 | Ring of Protection (15855) | 61.9 |  |  |  | 61.9 | 62.3 | 61.9 | 29.3 | 30.1 | 29.3 | 28.3 | top |  |
| 22 | Initiate's Signet of Vigilance (275971) | 62.1 |  |  |  | 62.1 | 60.4 | 62.1 | 29.3 | 33.2 | 38.7 | 53.5 | top |  |
| 23 | Myrmidon's Signet (2246) | 60.9 |  |  |  | 60.9 | 61.6 | 60.9 | 29.5 | 34.3 | 32.8 | 40.0 | top, guide |  |
| 24 | Ring of Demonic Potency (18315) | 61.5 |  |  |  | 61.5 | 58.8 | 61.5 | 26.3 | 29.2 | 36.6 | 53.7 | top |  |
| 25 | Jasper Link of Eluding (11978, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 26 | Peridot Circle of Eluding (11979, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 27 | Opal Ring of Eluding (11980, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 28 | Quicksilver Ring of Eluding (11991, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 29 | Vermilion Band of Eluding (11992, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 30 | Obsidian Band of Eluding (12004, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 31 | Granite Ring of Eluding (12005, suffix 1760) | 46.0 |  |  |  | 46.0 | 45.4 | 46.0 | 22.3 | 29.5 | 33.0 | 61.0 | top |  |
| 32 | Innervating Band (18701) | 60.5 |  |  |  | 60.5 | 60.3 | 60.5 | 29.7 | 38.2 | 36.2 | 54.2 | top |  |
| 33 | Ouroboros Ring (260216) | 59.3 |  |  |  | 59.3 | 60.1 | 59.3 | 28.3 | 29.3 | 28.5 | 27.2 | top |  |
| 34 | Thrall's Resolve (12544) | 58.5 |  |  |  | 58.5 | 59.0 | 58.5 | 28.6 | 29.2 | 28.8 | 28.0 | top |  |
| 43 | Nighthunt Signet (278547) | 53.9 |  |  |  | 53.9 | 53.7 | 53.9 | 28.7 | 34.1 | 33.4 | 43.9 | top |  |
| 44 | Ring of Binding (18813) | 53.8 |  |  |  | 53.8 | 51.3 | 53.8 | 27.8 | 30.4 | 38.9 | 50.9 | top |  |
| 126 | The Postmaster's Seal (13392) | 18.0 |  |  | 1.5 | 19.5 | 18.5 | 19.5 | 10.6 | 10.8 | 11.4 | 10.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (48 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Lion Horn of Stormwind (14557) | 43.3 | 60.0 |  |  | 103.3 | 99.8 | 103.3 | 78.3 | 80.8 | 90.1 | 110.8 | top | yes |
| 2 | Onyxia Blood Talisman (18406) | 76.7 |  |  |  | 76.7 | 72.7 | 76.7 | 31.6 | 41.3 | 54.7 | 97.0 | top |  |
| 3 | Frostwolf Insignia Rank 6 (17909) | 65.8 |  |  |  | 65.8 | 65.0 | 65.8 | 31.0 | 40.0 | 48.0 | 91.4 | top, guide: unmodelled use |  |
| 4 | Defender's Grip Stabilizer (272440) | 70.3 | 3.0 |  |  | 73.3 | 67.6 | 73.3 | 32.6 | 36.8 | 51.9 | 85.6 | top, guide |  |
| 5 | Seed of Eternity (278208) | 77.7 |  |  |  | 77.7 | 73.8 | 77.7 | 33.1 | 37.0 | 47.9 | 72.8 | top, current | yes |
| 6 | Arena Grand Master (19024) | 32.9 | 7.7 |  |  | 40.6 | 40.2 | 40.6 | 23.2 | 27.7 | 31.7 | 53.3 | top |  |
| 7 | Mark of Tyranny (13966) | 32.9 | 0.4 |  |  | 33.3 | 33.0 | 33.3 | 15.9 | 20.4 | 24.4 | 46.1 | top, guide |  |
| 8 | Smotts' Compass (4130) | 32.9 |  |  |  | 32.9 | 32.5 | 32.9 | 15.5 | 20.0 | 24.0 | 45.7 | top |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 32.9 |  |  |  | 32.9 | 32.5 | 32.9 | 15.5 | 20.0 | 24.0 | 45.7 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 32.9 |  |  |  | 32.9 | 32.5 | 32.9 | 15.5 | 20.0 | 24.0 | 45.7 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 32.9 |  |  |  | 32.9 | 32.5 | 32.9 | 15.5 | 20.0 | 24.0 | 45.7 | top, unvalued: unmodelled use |  |
| 12 | Defiler's Talisman (20072) | 28.4 | 13.8 |  |  | 42.2 | 42.7 | 42.2 | 26.2 | 27.0 | 26.2 | 24.9 | top |  |
| 13 | Darkmoon Card: Heroism (19287) | 0.0 | 38.5 |  |  | 38.5 | 38.5 | 38.5 | 38.5 | 38.5 | 38.5 | 38.5 | top |  |
| 14 | Fingerbreaker Stamp (276743) | 32.5 |  |  |  | 32.5 | 29.8 | 32.5 | 13.7 | 15.6 | 22.6 | 38.1 | top |  |
| 15 | Defiler's Talisman (21115) | 23.6 | 12.2 |  |  | 35.9 | 36.3 | 35.9 | 22.5 | 23.2 | 22.5 | 21.5 | top |  |
| 16 | The Hanging Thread (278939) | 31.4 |  |  |  | 31.4 | 32.2 | 31.4 | 14.0 | 14.9 | 14.1 | 12.7 | top |  |
| 17 | Force of Will (11810) | 21.6 | 5.9 |  |  | 27.6 | 25.8 | 27.6 | 15.1 | 16.4 | 21.0 | 31.4 | top |  |
| 18 | Everlook Pathcarver (274759) | 11.8 | 11.0 |  |  | 22.9 | 22.5 | 22.9 | 24.9 | 24.3 | 29.0 | 20.9 | top |  |
| 19 | Mark of the Chosen (17774) | 0.0 | 28.9 |  |  | 28.9 | 28.9 | 28.9 | 28.9 | 28.9 | 28.9 | 28.9 | top |  |
| 20 | Shen'dralar Relic (277559) | 27.8 |  |  |  | 27.8 | 28.1 | 27.8 | 14.7 | 15.1 | 16.2 | 12.2 | top |  |
| 21 | Relentless Raider's Seal (272060) | 27.4 |  |  |  | 27.4 | 27.7 | 27.4 | 13.4 | 14.0 | 14.2 | 11.4 | top |  |
| 22 | Demon's Blood (10779) | 26.6 |  |  |  | 26.6 | 24.9 | 26.6 | 10.1 | 11.5 | 16.1 | 26.1 | top |  |
| 23 | Flamebreak Talisman (280071) | 0.0 | 25.6 |  |  | 25.6 | 25.6 | 25.6 | 25.6 | 25.6 | 25.6 | 25.6 | top |  |
| 27 | Smoking Heart of the Mountain (11811) | 6.5 | 14.2 |  |  | 20.7 | 20.5 | 20.7 | 19.5 | 19.3 | 21.0 | 18.0 | top |  |
| 28 | Vigilance Charm (18370) | 2.2 | 15.9 |  |  | 18.1 | 18.4 | 18.1 | 18.1 | 18.1 | 18.5 | 18.5 | top, guide |  |
| 32 | Blackhand's Breadth (13965) | 4.4 | 13.4 |  |  | 17.8 | 16.3 | 17.8 | 17.0 | 17.2 | 17.7 | 17.9 | top |  |
| 33 | Chained Essence of Eranikus (10455) | 0.0 | 17.6 |  |  | 17.6 | 17.6 | 17.6 | 17.6 | 17.6 | 17.6 | 17.6 | top, guide |  |
| 47 | Adaptive Combat Assistant (272437) | 6.6 | 4.9 |  |  | 11.5 | 12.1 | 11.5 | 10.7 | 12.2 | 11.4 | 11.7 | current |  |
| 50 | Heart of Noxxion (17744) | 7.1 |  |  |  | 7.1 | 6.9 | 7.1 | 8.4 | 8.0 | 10.8 | 5.9 | unvalued: unmodelled use |  |
| 60 | Ultra-Flash Shadow Reflector (18639) | 6.6 |  |  |  | 6.6 | 6.6 | 6.6 | 1.2 | 1.5 | 1.4 | 0.9 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (43 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 157.8 |  |  | 157.8 | 157.8 | 157.8 | 157.8 | 157.8 | 157.8 | 157.8 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 57.9 | 15.8 | 81.8 |  | 155.5 | 155.3 | 155.5 | 125.9 | 133.9 | 132.0 | 148.7 | top |  |
| 3 | Edge of Obsession (278670) | 50.8 |  | 69.2 |  | 120.0 | 119.7 | 120.0 | 94.4 | 102.2 | 100.5 | 117.5 | top |  |
| 4 | Well Balanced Axe (18347) | 50.1 |  | 69.5 |  | 119.6 | 119.5 | 119.6 | 93.8 | 100.2 | 98.5 | 111.5 | top |  |
| 5 | Premier High Warlord's Cleaver (272592) | 37.3 |  | 78.4 |  | 115.7 | 115.7 | 115.7 | 96.6 | 97.6 | 96.9 | 95.6 | top |  |
| 6 | Premier High Warlord's Right Claw (272597) | 37.3 |  | 78.4 |  | 115.7 | 115.7 | 115.7 | 96.6 | 97.6 | 96.9 | 95.6 | top |  |
| 7 | Premier High Warlord's Bludgeon (272600) | 37.3 |  | 78.4 |  | 115.7 | 115.7 | 115.7 | 96.6 | 97.6 | 96.9 | 95.6 | top |  |
| 8 | Deceit (228162) | 54.2 |  | 60.0 |  | 114.2 | 114.2 | 114.2 | 84.8 | 89.9 | 93.3 | 114.0 | top |  |
| 9 | Secare'alas, Edge of Shattering Skies (278461) | 18.9 | 10.1 | 63.2 |  | 92.1 | 107.4 | 92.1 | 81.5 | 82.0 | 81.4 | 80.6 | top |  |
| 10 | Stormwraith's Talon (278220) | 50.5 |  | 56.3 |  | 106.9 | 106.9 | 106.9 | 83.5 | 88.9 | 87.0 | 93.9 | top |  |
| 11 | Greenhammer (279261) | 49.3 |  | 45.9 |  | 95.2 | 106.9 | 95.2 | 69.2 | 74.2 | 72.6 | 81.5 | top, guide |  |
| 12 | Felstone Reaver of Agility (15239, suffix 173) | 31.4 |  | 68.1 |  | 99.6 | 99.1 | 99.6 | 84.5 | 90.8 | 89.7 | 104.8 | top |  |
| 12 | Felstone Reaver of the Monkey (15239, suffix 603) | 37.5 |  | 68.1 |  | 105.6 | 105.6 | 105.6 | 86.3 | 90.9 | 89.7 | 99.1 | top |  |
| 13 | Bandalar's Grasp (278209) | 33.0 |  | 55.1 |  | 88.1 | 102.4 | 88.1 | 79.8 | 79.7 | 80.1 | 79.5 | top |  |
| 14 | Dreadmire Hatchet (278227) | 19.2 |  | 80.8 |  | 100.0 | 100.6 | 100.0 | 90.7 | 91.1 | 91.1 | 90.4 | top |  |
| 15 | Bagh Nakh (250618) | 45.9 |  | 53.9 |  | 99.7 | 99.4 | 99.7 | 76.7 | 83.9 | 82.3 | 98.2 | top |  |
| 16 | Blesswind Hammer of Agility (15229, suffix 171) | 26.2 |  | 64.6 |  | 90.8 | 90.4 | 90.8 | 78.2 | 83.5 | 82.6 | 95.2 | top |  |
| 16 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 28.4 |  | 64.6 |  | 93.0 | 93.5 | 93.0 | 81.9 | 82.1 | 82.3 | 81.5 | top |  |
| 16 | Blesswind Hammer of the Defender (15229, suffix 990177) | 33.5 |  | 64.6 |  | 98.2 | 97.2 | 98.2 | 79.5 | 80.8 | 83.9 | 90.9 | top |  |
| 16 | Blesswind Hammer of the Monkey (15229, suffix 600) | 32.5 |  | 64.6 |  | 97.1 | 97.1 | 97.1 | 80.3 | 84.4 | 83.4 | 91.6 | top |  |
| 17 | Beastbreaker (278222) | 18.2 |  | 78.5 |  | 96.7 | 97.2 | 96.7 | 87.4 | 87.8 | 87.4 | 86.7 | top |  |
| 18 | Deepscar Knucklebreaker (278555) | 15.7 |  | 81.0 |  | 96.7 | 96.4 | 96.7 | 89.6 | 90.0 | 90.0 | 89.6 | top |  |
| 19 | Premier High Warlord's Battle Mace (272681) | 46.9 |  | 49.7 |  | 96.6 | 96.2 | 96.6 | 76.8 | 77.7 | 77.6 | 76.5 | top |  |
| 20 | The Tangleclaw (278668) | 40.3 |  | 48.0 |  | 88.3 | 92.7 | 88.3 | 77.2 | 77.9 | 79.5 | 78.9 | top |  |
| 21 | Timeworn Mace (18376) | 41.1 |  | 50.4 |  | 91.4 | 92.1 | 91.4 | 69.9 | 70.7 | 70.1 | 69.0 | top |  |
| 22 | Deathbringer (17068) | 0.0 | 11.0 | 80.6 |  | 91.6 | 91.6 | 91.6 | 91.6 | 91.6 | 91.6 | 91.6 | top |  |
| 29 | Eskhandar's Right Claw (18203) | 0.0 | 9.0 | 76.4 | 1.7 | 87.0 | 87.0 | 87.0 | 87.0 | 87.0 | 87.0 | 87.0 | top |  |
| 30 | Ironfoe (11684) | 0.0 | 29.1 | 57.1 |  | 86.2 | 86.2 | 86.2 | 86.2 | 86.2 | 86.2 | 86.2 | top, guide |  |
| 31 | King Mosh's Tooth (286613) | 30.0 |  | 50.6 |  | 80.6 | 80.3 | 80.6 | 66.8 | 72.6 | 71.6 | 85.4 | top |  |
| 37 | Lefty's Brass Knuckle (22317) | 33.2 |  | 44.3 |  | 77.5 | 77.3 | 77.5 | 62.4 | 68.7 | 67.9 | 83.1 | top |  |
| 39 | Riftbite (278665) | 0.0 |  | 82.3 |  | 82.3 | 82.3 | 82.3 | 82.3 | 82.3 | 82.3 | 82.3 | top |  |
| 42 | Wraith Scythe (11920) | 0.0 | 40.1 | 40.6 |  | 80.6 | 80.6 | 80.6 | 80.6 | 80.6 | 80.6 | 80.6 | top |  |
| 57 | Fist of Stone (17733) | 26.2 |  | 46.5 |  | 72.7 | 72.7 | 72.7 | 57.8 | 58.4 | 58.0 | 56.9 | unvalued: unmodelled chance on hit |  |
| 67 | Hand of Edward the Odd (2243) | 21.1 | -0.5 | 47.0 |  | 67.5 | 66.7 | 67.5 | 65.8 | 65.4 | 67.3 | 67.6 | guide |  |
| 79 | Masterwork Stormhammer (12794) | 0.0 | 2.8 | 58.8 |  | 61.6 | 61.6 | 61.6 | 61.6 | 61.6 | 61.6 | 61.6 | guide |  |
| 81 | Fist of Stone (17943) | 10.8 |  | 50.0 |  | 60.8 | 60.9 | 60.8 | 55.4 | 55.4 | 55.4 | 55.3 | unvalued: unmodelled chance on hit |  |
| 92 | Hurd Smasher (13198) | 0.0 |  | 58.4 |  | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | unvalued: unmodelled chance on hit |  |
| 116 | Demonfork (12621) | 0.0 |  | 52.1 |  | 52.1 | 52.1 | 52.1 | 52.1 | 52.1 | 52.1 | 52.1 | unvalued: unmodelled chance on hit |  |
| 132 | Serenity (12781) | 0.0 |  | 45.8 |  | 45.8 | 45.8 | 45.8 | 45.8 | 45.8 | 45.8 | 45.8 | unvalued: unmodelled chance on hit |  |
| 151 | Keris of Zul'Serak (12582) | 0.0 | -0.7 | 41.0 |  | 40.3 | 40.3 | 40.3 | 40.3 | 40.3 | 40.3 | 40.3 | guide |  |
| 158 | Fist of the Damned (10804) | 10.8 |  | 24.6 |  | 35.5 | 34.6 | 35.5 | 29.2 | 29.8 | 32.2 | 37.3 | unvalued: unmodelled chance on hit |  |
| 170 | Enchanted Azsharite Felbane Dagger (10697) | 1.7 |  | 28.3 |  | 30.0 | 30.2 | 30.0 | 30.0 | 30.0 | 30.0 | 30.0 | unvalued: unmodelled use |  |
| 174 | Julie's Dagger (6660) | 0.0 |  | 28.4 |  | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | unvalued: unmodelled chance on hit |  |

## offhand (58 of 2055 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 794.1 |  |  |  | 794.1 | 790.1 | 794.1 | 393.9 | 402.0 | 437.5 | 461.5 | top, top shield | yes |
| 2 | Barrow Bastion (278992) | 778.6 |  |  |  | 778.6 | 775.1 | 778.6 | 389.5 | 400.9 | 438.0 | 473.8 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 752.6 |  |  |  | 752.6 | 762.8 | 752.6 | 379.2 | 384.7 | 411.7 | 415.4 | top, top shield, current |  |
| 4 | Premier High Warlord's Barricade (278469) | 750.2 |  |  |  | 750.2 | 749.0 | 750.2 | 375.7 | 381.7 | 407.4 | 410.2 | top, top shield |  |
| 5 | Premier High Warlord's Shield Wall (272591) | 748.4 |  |  |  | 748.4 | 748.5 | 748.4 | 374.7 | 380.5 | 406.1 | 408.9 | top, top shield |  |
| 6 | Evergreen Shield (279262) | 715.6 |  |  |  | 715.6 | 714.0 | 715.6 | 359.5 | 365.0 | 389.3 | 392.1 | top, top shield, guide |  |
| 7 | The Immovable Object (19321) | 658.7 |  |  |  | 658.7 | 657.5 | 658.7 | 332.8 | 338.2 | 376.3 | 381.9 | top, top shield |  |
| 8 | Draconian Deflector (12602) | 656.9 |  |  |  | 656.9 | 652.0 | 656.9 | 325.1 | 332.6 | 366.4 | 395.4 | top, top shield |  |
| 9 | Darrowshire Strongguard (14002) | 638.1 |  |  |  | 638.1 | 635.2 | 638.1 | 321.6 | 327.3 | 357.6 | 369.5 | top, top shield |  |
| 10 | Skullflame Shield (1168) | 617.5 | 17.7 |  |  | 635.2 | 634.4 | 635.2 | 327.1 | 331.3 | 353.7 | 357.4 | top, top shield, guide |  |
| 11 | Antique Bulwark (281637) | 616.9 |  |  |  | 616.9 | 613.1 | 616.9 | 304.7 | 311.7 | 340.4 | 363.2 | top |  |
| 12 | Sacred Protector (16998) | 615.5 |  |  |  | 615.5 | 614.4 | 615.5 | 307.9 | 312.8 | 334.2 | 336.7 | top |  |
| 13 | Raptorscale Bulwark (280014) | 614.8 |  |  |  | 614.8 | 613.9 | 614.8 | 312.6 | 320.4 | 348.4 | 361.2 | top |  |
| 14 | Husk of Nerub'enkan (13529) | 612.1 |  |  |  | 612.1 | 610.6 | 612.1 | 311.4 | 315.9 | 342.6 | 344.3 | top |  |
| 15 | Draconian Aegis of the Legion (22336) | 606.2 |  |  |  | 606.2 | 605.9 | 606.2 | 305.6 | 309.9 | 332.2 | 335.4 | top |  |
| 16 | Argent Defender (13243) | 603.5 |  |  |  | 603.5 | 603.1 | 603.5 | 301.9 | 306.4 | 327.7 | 330.4 | top |  |
| 17 | Bloodfur Bulwark (280063) | 602.6 |  |  |  | 602.6 | 600.2 | 602.6 | 298.8 | 320.1 | 360.2 | 396.1 | top, top shield |  |
| 18 | Burrow Barricade (274418) | 600.5 |  |  |  | 600.5 | 600.4 | 600.5 | 299.5 | 304.1 | 323.2 | 325.2 | top |  |
| 19 | Rattlecage Buckler (14528) | 600.4 |  |  |  | 600.4 | 598.8 | 600.4 | 301.4 | 305.9 | 328.0 | 331.1 | top |  |
| 20 | Intricately Runed Shield (18696) | 599.4 |  |  |  | 599.4 | 598.1 | 599.4 | 304.3 | 308.9 | 345.2 | 351.0 | top |  |
| 21 | Avalanchion's Stony Hide (18673) | 598.8 |  |  |  | 598.8 | 598.2 | 598.8 | 300.6 | 305.5 | 333.5 | 337.1 | top |  |
| 22 | Observer's Shield (18485) | 588.9 |  |  |  | 588.9 | 598.6 | 588.9 | 295.9 | 300.4 | 321.9 | 325.1 | top |  |
| 23 | Barrier Shield (18499) | 597.0 |  |  |  | 597.0 | 593.9 | 597.0 | 298.7 | 319.6 | 366.1 | 404.1 | top, top shield |  |
| 25 | Dreadguard's Protector (18756) | 593.3 |  |  |  | 593.3 | 593.2 | 593.3 | 299.7 | 303.8 | 326.1 | 329.5 | top |  |
| 28 | Masterwork Shield of Blocking (10271, suffix 1678) | 575.9 |  |  |  | 575.9 | 572.7 | 575.9 | 281.1 | 318.1 | 359.7 | 426.3 | top, top shield |  |
| 29 | Hyperion Shield of Blocking (10367, suffix 1677) | 575.9 |  |  |  | 575.9 | 572.7 | 575.9 | 281.1 | 318.1 | 359.7 | 426.3 | top, top shield |  |
| 30 | Exalted Shield of Blocking (14982, suffix 1677) | 575.9 |  |  |  | 575.9 | 572.7 | 575.9 | 281.1 | 318.1 | 359.7 | 426.3 | top, top shield |  |
| 33 | Mercurial Guard of Blocking (10158, suffix 1677) | 568.0 |  |  |  | 568.0 | 564.8 | 568.0 | 277.1 | 314.0 | 355.0 | 421.4 | top, top shield |  |
| 35 | Petrified Bark Shield (18352) | 576.5 |  |  |  | 576.5 | 574.7 | 576.5 | 297.6 | 301.4 | 340.6 | 343.1 | top |  |
| 39 | Demon Guard of Blocking (10366, suffix 1675) | 551.5 |  |  |  | 551.5 | 549.0 | 551.5 | 271.2 | 299.7 | 335.3 | 385.9 | top |  |
| 43 | Heroic Guard of Blocking (15887, suffix 1675) | 543.9 |  |  |  | 543.9 | 541.4 | 543.9 | 267.5 | 295.9 | 331.5 | 382.2 | top |  |
| 47 | Engraved Wall of Blocking (10363, suffix 1674) | 528.3 |  |  |  | 528.3 | 525.9 | 528.3 | 259.5 | 287.8 | 322.2 | 372.6 | top |  |
| 48 | Glorious Shield of Blocking (14973, suffix 1674) | 528.3 |  |  |  | 528.3 | 525.9 | 528.3 | 259.5 | 287.8 | 322.2 | 372.6 | top |  |
| 54 | Emerald Shield of Blocking (10365, suffix 1674) | 520.6 |  |  |  | 520.6 | 518.2 | 520.6 | 255.6 | 283.9 | 317.6 | 368.0 | top |  |
| 94 | High Councillor's Scepter of Agility (15941, suffix 358) | 41.9 |  |  |  | 41.9 | 41.3 | 41.9 | 21.8 | 30.2 | 28.7 | 48.9 | top held |  |
| 94 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 54.8 |  |  |  | 54.8 | 54.8 | 54.8 | 26.3 | 32.8 | 31.0 | 43.8 | top held |  |
| 95 | Master's Rod of Agility (15942, suffix 358) | 41.9 |  |  |  | 41.9 | 41.3 | 41.9 | 21.8 | 30.2 | 28.7 | 48.9 | top held |  |
| 95 | Master's Rod of the Monkey (15942, suffix 614) | 54.8 |  |  |  | 54.8 | 54.8 | 54.8 | 26.3 | 32.8 | 31.0 | 43.8 | top held |  |
| 96 | Eternal Rod of Agility (15989, suffix 358) | 41.9 |  |  |  | 41.9 | 41.3 | 41.9 | 21.8 | 30.2 | 28.7 | 48.9 | top held |  |
| 96 | Eternal Rod of the Monkey (15989, suffix 614) | 54.8 |  |  |  | 54.8 | 54.8 | 54.8 | 26.3 | 32.8 | 31.0 | 43.8 | top held |  |
| 97 | Premier High Warlord's Tome of Destruction (272685) | 50.9 |  |  |  | 50.9 | 50.7 | 50.9 | 24.7 | 26.0 | 25.3 | 23.6 | top held |  |
| 98 | Elegant Scepter of Agility (15940, suffix 267) | 39.3 |  |  |  | 39.3 | 38.7 | 39.3 | 20.4 | 28.3 | 26.9 | 45.9 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 49.8 |  |  |  | 49.8 | 49.8 | 49.8 | 23.9 | 29.9 | 28.2 | 39.8 | top held |  |
| 99 | Bonecaster's Star of Agility (15986, suffix 267) | 39.3 |  |  |  | 39.3 | 38.7 | 39.3 | 20.4 | 28.3 | 26.9 | 45.9 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 49.8 |  |  |  | 49.8 | 49.8 | 49.8 | 23.9 | 29.9 | 28.2 | 39.8 | top held |  |
| 100 | Astral Orb of Agility (15987, suffix 267) | 39.3 |  |  |  | 39.3 | 38.7 | 39.3 | 20.4 | 28.3 | 26.9 | 45.9 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 49.8 |  |  |  | 49.8 | 49.8 | 49.8 | 23.9 | 29.9 | 28.2 | 39.8 | top held |  |
| 101 | Resplendent Orb of Agility (15988, suffix 267) | 39.3 |  |  |  | 39.3 | 38.7 | 39.3 | 20.4 | 28.3 | 26.9 | 45.9 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 49.8 |  |  |  | 49.8 | 49.8 | 49.8 | 23.9 | 29.9 | 28.2 | 39.8 | top held |  |
| 102 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 44.8 |  |  |  | 44.8 | 44.8 | 44.8 | 21.5 | 26.9 | 25.4 | 35.8 | top held |  |
| 104 | Mystical Orb of Agility (15938, suffix 212) | 36.7 |  |  |  | 36.7 | 36.1 | 36.7 | 19.1 | 26.5 | 25.1 | 42.8 | top held |  |
| 105 | Councillor's Scepter of Agility (15939, suffix 212) | 36.7 |  |  |  | 36.7 | 36.1 | 36.7 | 19.1 | 26.5 | 25.1 | 42.8 | top held |  |
| 107 | Arachnidian Branch of Agility (15985, suffix 212) | 36.7 |  |  |  | 36.7 | 36.1 | 36.7 | 19.1 | 26.5 | 25.1 | 42.8 | top held |  |
| 107 | Arachnidian Branch of the Monkey (15985, suffix 608) | 44.8 |  |  |  | 44.8 | 44.8 | 44.8 | 21.5 | 26.9 | 25.4 | 35.8 | top held |  |
| 109 | Tome of Knowledge (13385) | 43.7 |  |  |  | 43.7 | 43.2 | 43.7 | 22.4 | 27.3 | 26.6 | 36.0 | top held |  |
| 126 | Furbolg Medicine Pouch (16768) | 23.6 |  |  |  | 23.6 | 24.0 | 23.6 | 10.3 | 11.0 | 10.3 | 9.2 | unvalued: unmodelled use |  |
| 156 | Testament of Hope (13315) | 1.4 |  |  |  | 1.4 | 1.0 | 1.4 | 1.1 | 1.0 | 1.4 | 1.4 | unvalued: unmodelled use |  |
| 164 | Lapidis Tankard of Tidesippe (4696) | -37.2 |  |  |  | -37.2 | -38.6 | -37.2 | -19.5 | -27.6 | -25.0 | -43.8 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

