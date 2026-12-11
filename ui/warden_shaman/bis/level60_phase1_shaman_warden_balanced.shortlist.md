# Shortlist: shaman_warden_balanced

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `cbf6f4bc4ba3516c372b`, in 14m56s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 58.1% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 58.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 48.7068, Parry 31.8264, Dodge 28.4795, Crit 21.9096, Hit 14.9165, Block -3.9510
- below 8% hit: Hit 41.5442, Parry 31.6144, Dodge 27.6375, Expertise 25.5648, Crit 21.0249, Block -6.6814
- above 8% hit: Expertise 49.4036, Parry 31.9212, Dodge 28.5325, Crit 21.9018, Hit 14.8722, Block -3.9510
- below 440 Defense: Expertise 48.9160, Parry 28.4416, Dodge 24.6384, Crit 17.1934, Hit 15.3840, Block 4.0049
- above 440 Defense: Expertise 46.8229, Parry 39.1160, Dodge 34.3479, Crit 19.5779, Hit 13.1546, Block 8.1939
- below uncrushable: Parry 52.4427, Dodge 49.1290, Expertise 40.0717, Crit 22.0174, Hit 15.1241, Block 13.7875
- above uncrushable: Expertise 43.2756, Parry 38.5901, Dodge 35.1907, Crit 22.2859, Hit 14.8528, Defense 4.0319

## head (34 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 196.4 |  |  |  | 196.4 | 200.7 | 196.2 | 176.8 | 181.9 | 220.5 | 199.3 | top, current | yes |
| 2 | Howling Peak Helm (279515) | 187.4 |  |  |  | 187.4 | 190.7 | 187.2 | 170.3 | 174.7 | 206.2 | 188.3 | top |  |
| 3 | Mask of the Dreadmother (278936) | 164.6 |  |  |  | 164.6 | 164.9 | 164.7 | 148.9 | 169.7 | 201.9 | 171.1 | top |  |
| 4 | Black Dragonscale Helm (252605) | 178.9 |  |  |  | 178.9 | 179.0 | 178.6 | 161.0 | 165.1 | 196.3 | 182.1 | top |  |
| 5 | Mask of Festering Madness (278237) | 158.1 |  |  |  | 158.1 | 195.3 | 158.0 | 143.9 | 146.4 | 180.1 | 162.2 | top |  |
| 6 | Roostkeeper's Visage (278273) | 177.2 |  |  |  | 177.2 | 153.4 | 177.9 | 167.0 | 184.6 | 189.9 | 171.3 | top |  |
| 7 | Outlaw's Collar (279253) | 172.6 |  |  |  | 172.6 | 175.0 | 172.5 | 152.3 | 161.1 | 185.2 | 172.4 | top |  |
| 8 | Spiritcaller Headdress (280963) | 147.3 |  |  | 6.4 | 153.7 | 176.5 | 153.8 | 148.8 | 145.2 | 143.6 | 143.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Beaststalker's Cap (16677) | 153.2 |  |  | 9.1 | 162.4 | 164.5 | 162.2 | 148.4 | 152.1 | 173.6 | 160.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Spiritcaller Crown (280957) | 162.7 |  |  | 10.6 | 173.3 | 171.5 | 173.3 | 164.4 | 167.1 | 171.4 | 166.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Helm of the Murkwatch (278417) | 148.8 |  |  |  | 148.8 | 171.6 | 148.8 | 142.1 | 141.1 | 135.7 | 135.7 | top |  |
| 12 | Backwood Helm (18421) | 155.8 |  |  |  | 155.8 | 157.0 | 155.7 | 138.1 | 143.4 | 167.8 | 155.4 | top, guide |  |
| 13 | Helm of Narv (2245) | 161.9 |  |  |  | 161.9 | 164.3 | 161.9 | 148.4 | 153.3 | 167.6 | 156.1 | top, guide |  |
| 14 | Shapeshifter's Helm (270117) | 131.2 |  |  |  | 131.2 | 132.8 | 131.1 | 116.6 | 131.0 | 167.2 | 139.9 | top |  |
| 15 | Mask of the Unforgiven (13404) | 111.6 |  |  |  | 111.6 | 162.7 | 111.6 | 101.2 | 110.0 | 124.1 | 110.8 | top |  |
| 16 | Dinofrill Casque (280019) | 153.6 |  |  |  | 153.6 | 155.5 | 153.6 | 136.3 | 142.6 | 160.5 | 149.7 | top, guide |  |
| 17 | Face of The Five Thunders (227021) | 149.1 |  |  | 7.3 | 156.4 | 152.2 | 156.4 | 146.5 | 149.9 | 146.9 | 147.1 | top |  |
| 18 | Helmet of Ten Storms (16947) | 155.1 |  |  |  | 155.1 | 150.3 | 155.0 | 142.8 | 146.0 | 141.6 | 141.9 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Coif of The Five Thunders (227002) | 147.0 |  |  | 7.3 | 154.3 | 149.2 | 154.3 | 144.6 | 145.7 | 146.0 | 146.0 | top |  |
| 20 | Warbear Helm (252485) | 141.8 |  |  |  | 141.8 | 143.3 | 141.8 | 132.0 | 137.0 | 147.3 | 138.8 | top |  |
| 21 | Skyfury Helm (20134) | 146.5 |  |  |  | 146.5 | 142.1 | 146.5 | 133.9 | 138.8 | 136.4 | 136.9 | top |  |
| 22 | Shadowcraft Cap (16707) | 123.1 |  |  | 6.6 | 129.6 | 132.6 | 129.6 | 117.8 | 122.0 | 144.6 | 131.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Spiritcaller Helmet (280951) | 140.8 |  |  | 2.9 | 143.7 | 139.5 | 143.9 | 136.6 | 137.0 | 131.7 | 131.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 24 | Triumphant Skullcap of Agility (15684, suffix 370) | 115.7 |  |  |  | 115.7 | 121.3 | 115.6 | 101.1 | 104.2 | 141.9 | 122.7 | top |  |
| 27 | Crown of The Five Thunders (227013) | 130.5 |  |  | 7.3 | 137.9 | 133.6 | 137.8 | 126.9 | 129.9 | 127.0 | 127.4 | set partner |  |
| 38 | Savage Gladiator Helm (11729) | 126.5 |  |  |  | 126.5 | 127.8 | 126.5 | 116.4 | 120.0 | 128.2 | 120.6 | guide: set not in the sim |  |
| 47 | Coif of Elements (16667) | 116.4 |  |  | 7.1 | 123.5 | 119.6 | 123.5 | 118.0 | 118.5 | 114.3 | 114.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Mask (287019) | 116.8 |  |  |  | 116.8 | 92.5 | 117.5 | 114.1 | 113.9 | 100.3 | 103.9 | unvalued: set not in the sim |  |
| 87 | Wildheart Cowl (16720) | 82.1 |  |  | 12.2 | 94.2 | 90.9 | 94.2 | 90.6 | 91.0 | 88.9 | 89.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Mask (16698) | 87.1 |  |  | 7.1 | 94.2 | 90.9 | 94.1 | 90.8 | 91.6 | 88.6 | 89.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Crown (16686) | 82.6 |  |  | 7.1 | 89.7 | 86.6 | 89.6 | 87.1 | 87.5 | 85.6 | 85.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Crown (16693) | 79.6 |  |  | 7.1 | 86.7 | 83.5 | 86.6 | 83.5 | 84.1 | 81.7 | 82.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 7.6 |  |  |  | 7.6 | 7.5 | 7.6 | 6.9 | 6.8 | 6.3 | 6.2 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 71.2 |  |  |  | 71.2 | 71.3 | 71.3 | 60.3 | 80.8 | 119.2 | 86.7 | top, guide |  |
| 2 | Oath of Elune (278538) | 87.5 |  |  |  | 87.5 | 85.4 | 87.6 | 79.1 | 98.8 | 119.1 | 94.7 | top |  |
| 3 | Great Bear's Mark (278323) | 106.4 |  |  |  | 106.4 | 81.9 | 107.2 | 102.5 | 110.2 | 109.9 | 102.5 | top, current | yes |
| 4 | Onyxia Tooth Pendant (18404) | 79.6 |  |  |  | 79.6 | 108.6 | 79.6 | 76.0 | 76.3 | 88.1 | 82.1 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 85.7 |  |  |  | 85.7 | 89.3 | 85.6 | 77.5 | 81.0 | 105.5 | 93.2 | top, guide |  |
| 6 | Evil Eye Pendant (18381) | 66.5 |  |  |  | 66.5 | 68.8 | 66.5 | 55.9 | 69.2 | 104.8 | 79.4 | top, guide |  |
| 7 | Skywarden Pendant (278298) | 72.0 |  |  |  | 72.0 | 101.3 | 71.9 | 66.3 | 66.6 | 84.4 | 75.9 | top |  |
| 8 | Eskhandar's Collar (18205) | 76.9 |  |  | 6.8 | 83.7 | 81.8 | 83.8 | 73.9 | 87.3 | 100.8 | 87.6 | top |  |
| 9 | Horn of Ve'han (275736) | 54.4 |  |  |  | 54.4 | 88.2 | 54.4 | 50.9 | 57.1 | 67.2 | 56.1 | top |  |
| 10 | Verek's Collar (11755) | 58.0 |  |  |  | 58.0 | 56.4 | 58.1 | 51.8 | 67.2 | 86.3 | 66.0 | top, guide |  |
| 11 | Prismatic Pendant of Eluding (12048, suffix 1773) | 54.9 |  |  |  | 54.9 | 56.0 | 54.9 | 47.4 | 58.2 | 85.8 | 65.9 | top |  |
| 12 | Jungle Necklace of Eluding (12046, suffix 1769) | 51.9 |  |  |  | 51.9 | 52.8 | 52.0 | 44.9 | 55.6 | 81.7 | 62.5 | top |  |
| 13 | Star of Mystaria (12103) | 44.7 |  |  |  | 44.7 | 78.3 | 44.6 | 44.2 | 41.8 | 43.0 | 43.0 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 49.0 |  |  |  | 49.0 | 49.7 | 49.0 | 42.3 | 52.9 | 77.7 | 59.1 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1768) | 49.0 |  |  |  | 49.0 | 49.7 | 49.0 | 42.3 | 52.9 | 77.7 | 59.1 | top |  |
| 16 | Scout's Medallion (19534) | 62.9 |  |  |  | 62.9 | 66.0 | 62.9 | 56.0 | 58.8 | 77.5 | 67.8 | top |  |
| 17 | Gorget of Remorse (278475) | 75.2 |  |  |  | 75.2 | 75.9 | 75.5 | 74.7 | 74.1 | 68.7 | 70.6 | top |  |
| 18 | Nacreous Shell Necklace (22403) | 48.5 |  |  |  | 48.5 | 74.0 | 48.5 | 48.1 | 46.3 | 46.9 | 46.9 | top |  |
| 19 | Medallion of Grand Marshal Morris (13091) | 45.4 |  |  |  | 45.4 | 44.0 | 45.5 | 38.3 | 55.3 | 73.8 | 52.0 | top |  |
| 20 | Arctic Pendant of Eluding (12044, suffix 1763) | 46.1 |  |  |  | 46.1 | 46.5 | 46.1 | 39.8 | 50.3 | 73.6 | 55.7 | top |  |
| 21 | Pendant of Celerity (22340) | 44.2 |  |  |  | 44.2 | 73.0 | 44.2 | 40.7 | 39.7 | 55.9 | 49.0 | top |  |
| 22 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 43.1 |  |  |  | 43.1 | 43.4 | 43.2 | 37.3 | 47.6 | 69.5 | 52.2 | top |  |
| 23 | Vermilion Necklace of Eluding (12027, suffix 1760) | 43.1 |  |  |  | 43.1 | 43.4 | 43.2 | 37.3 | 47.6 | 69.5 | 52.2 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 43.1 |  |  |  | 43.1 | 43.4 | 43.2 | 37.3 | 47.6 | 69.5 | 52.2 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 43.1 |  |  |  | 43.1 | 43.4 | 43.2 | 37.3 | 47.6 | 69.5 | 52.2 | top |  |
| 26 | Shockseed Amulet (278546) | 69.0 |  |  |  | 69.0 | 66.5 | 68.9 | 63.4 | 65.3 | 66.9 | 67.6 | top |  |
| 27 | Everstaring Abomination Eye (284097) | 40.9 |  |  |  | 40.9 | 67.0 | 40.8 | 39.9 | 38.8 | 37.6 | 37.8 | top |  |
| 28 | Beads of Ogre Might (22150) | 40.3 |  |  |  | 40.3 | 66.4 | 40.3 | 40.5 | 39.1 | 38.7 | 38.7 | top |  |
| 29 | Artifact Seeker's Pendant (277202) | 59.9 |  |  |  | 59.9 | 61.1 | 59.9 | 55.7 | 58.2 | 66.1 | 61.2 | top |  |
| 33 | Scout's Medallion (19535) | 50.4 |  |  |  | 50.4 | 52.8 | 50.3 | 44.8 | 47.0 | 62.0 | 54.3 | top |  |
| 34 | King's Covenant (278495) | 47.1 |  |  |  | 47.1 | 61.3 | 47.2 | 46.9 | 45.4 | 47.3 | 47.1 | top |  |
| 36 | Woven Ivy Necklace (19159) | 52.0 |  |  |  | 52.0 | 53.5 | 51.9 | 47.6 | 49.8 | 60.1 | 54.4 | top |  |
| 37 | Lady Maye's Pendant (14558) | 57.6 |  |  |  | 57.6 | 55.5 | 57.5 | 56.1 | 56.7 | 55.0 | 55.3 | top |  |
| 39 | Riptide Pendant (278933) | 55.2 |  |  |  | 55.2 | 53.6 | 55.2 | 50.0 | 53.6 | 53.6 | 54.2 | top |  |
| 90 | Lei of Lilies (1315) | 22.2 |  |  |  | 22.2 | 21.4 | 22.3 | 20.8 | 21.5 | 19.5 | 19.9 | unvalued: unmodelled use |  |

## shoulder (37 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 161.5 |  |  |  | 161.5 | 165.7 | 161.5 | 141.2 | 147.6 | 182.8 | 164.9 | top, guide |  |
| 2 | Spaulders of Lost Paths (278421) | 144.4 |  |  |  | 144.4 | 173.5 | 144.4 | 130.6 | 141.5 | 178.6 | 152.6 | top |  |
| 3 | Spaulders of the King's Hunt (278410) | 150.7 |  |  |  | 150.7 | 178.0 | 150.6 | 139.5 | 140.0 | 155.5 | 146.1 | top |  |
| 4 | Defiler's Chain Pauldrons (20158) | 155.9 |  |  | 8.5 | 164.4 | 166.6 | 164.3 | 150.6 | 154.1 | 176.0 | 162.8 | top, current | yes |
| 5 | Pauldrons of the Hollow God (278431) | 131.1 |  |  |  | 131.1 | 168.0 | 130.9 | 126.1 | 123.4 | 120.9 | 120.4 | top |  |
| 6 | Darkspear Pauldrons (272105) | 141.7 |  |  |  | 141.7 | 146.2 | 141.6 | 123.3 | 129.9 | 166.4 | 148.9 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 131.4 |  |  | 8.5 | 139.9 | 142.4 | 139.9 | 128.5 | 132.1 | 150.6 | 138.7 | top |  |
| 8 | Defiler's Mail Pauldrons (20203) | 140.6 |  |  | 8.5 | 149.2 | 148.8 | 149.1 | 139.9 | 142.0 | 150.4 | 143.7 | top |  |
| 9 | Twin Fang Mantle (278660) | 134.6 |  |  |  | 134.6 | 148.9 | 134.5 | 126.1 | 128.4 | 144.1 | 135.0 | top |  |
| 10 | Spaulders of The Five Thunders (227019) | 139.0 |  |  | 7.3 | 146.4 | 120.9 | 147.0 | 142.2 | 140.8 | 129.6 | 132.6 | top |  |
| 11 | Mantle of the Greatstag (278212) | 121.6 |  |  |  | 121.6 | 121.7 | 121.7 | 108.2 | 122.8 | 145.8 | 123.7 | top |  |
| 12 | Defiler's Lizardhide Shoulders (20175) | 131.7 |  |  | 4.9 | 136.7 | 136.9 | 136.6 | 127.3 | 130.1 | 140.5 | 132.6 | top |  |
| 13 | Stratholme Militia Shoulderguard (18742) | 122.7 |  |  |  | 122.7 | 126.3 | 122.6 | 109.7 | 112.8 | 139.9 | 125.1 | top |  |
| 14 | Pauldrons of The Five Thunders (227003) | 105.9 |  |  | 7.3 | 113.3 | 137.4 | 113.3 | 108.9 | 107.1 | 104.6 | 104.2 | top |  |
| 15 | Bone Golem Shoulders (18686) | 123.8 |  |  |  | 123.8 | 126.4 | 123.7 | 111.8 | 114.5 | 137.4 | 124.6 | top, guide |  |
| 16 | Spiritcaller Spaulders (280956) | 122.6 |  |  | 10.6 | 133.2 | 130.3 | 133.2 | 127.7 | 129.4 | 122.3 | 122.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Spiritcaller Mantle (280962) | 126.0 |  |  | 6.4 | 132.4 | 128.8 | 132.4 | 122.0 | 125.2 | 121.8 | 122.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Spaulders (16708) | 99.9 |  |  | 6.6 | 106.5 | 116.2 | 106.4 | 95.4 | 98.3 | 126.6 | 112.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Wyrmtongue Shoulders (13358) | 102.4 |  |  |  | 102.4 | 106.9 | 102.3 | 90.6 | 94.2 | 123.2 | 108.0 | top |  |
| 20 | Spiritcaller Mantle (276540) | 116.0 |  |  | 6.4 | 122.4 | 119.2 | 122.4 | 112.5 | 115.6 | 112.6 | 112.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Spiritcaller Spaulders (273934) | 111.7 |  |  | 10.6 | 122.3 | 119.6 | 122.3 | 117.3 | 118.8 | 112.3 | 112.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Beaststalker's Mantle (16679) | 108.6 |  |  | 9.1 | 117.8 | 118.5 | 117.7 | 108.2 | 110.6 | 120.2 | 113.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Spaulders of the Unseen (13116) | 99.3 |  |  |  | 99.3 | 103.5 | 99.3 | 88.2 | 91.4 | 119.9 | 105.3 | top |  |
| 25 | Spaulders of Containment (287022) | 116.3 |  |  |  | 116.3 | 92.1 | 117.0 | 112.8 | 112.0 | 99.6 | 102.9 | top |  |
| 27 | Darkspear Shoulderguards (272958) | 115.7 |  |  |  | 115.7 | 112.1 | 115.6 | 110.1 | 110.4 | 106.0 | 105.9 | top |  |
| 30 | Savage Gladiator Shoulders (277117) | 88.1 |  |  |  | 88.1 | 113.5 | 88.0 | 84.5 | 83.6 | 79.5 | 79.3 | unvalued: set not in the sim |  |
| 39 | Spiritcaller Epaulets (280944) | 104.1 |  |  | 2.9 | 107.0 | 104.0 | 107.0 | 100.9 | 101.6 | 96.2 | 96.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 40 | Stormshroud Shoulders (15058) | 88.4 |  |  | 3.2 | 91.5 | 89.3 | 91.6 | 80.4 | 93.4 | 106.5 | 93.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Pauldrons of Elements (16669) | 92.9 |  |  | 7.1 | 100.0 | 97.2 | 100.0 | 95.6 | 95.3 | 91.9 | 91.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Spiritcaller Epaulets (273938) | 95.3 |  |  | 2.9 | 98.3 | 95.5 | 98.2 | 92.6 | 93.3 | 88.2 | 88.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 60 | Mantle of The Five Thunders (227011) | 86.7 |  |  | 7.3 | 94.0 | 91.5 | 94.0 | 88.7 | 89.2 | 84.8 | 84.7 | set partner |  |
| 80 | Wildheart Spaulders (16718) | 68.3 |  |  | 12.2 | 80.5 | 78.0 | 80.4 | 77.3 | 77.7 | 75.4 | 75.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mantle (16701) | 66.9 |  |  | 7.1 | 74.0 | 72.1 | 74.0 | 71.5 | 72.5 | 69.0 | 69.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Mantle (16689) | 59.5 |  |  | 7.1 | 66.6 | 64.3 | 66.5 | 64.6 | 64.8 | 63.6 | 63.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Defias Enforcer's Shoulderpads (276741) | 63.7 |  |  |  | 63.7 | 62.2 | 63.7 | 59.1 | 61.6 | 57.9 | 58.2 | unvalued: set not in the sim |  |
| 120 | Devout Mantle (16695) | 52.8 |  |  | 7.1 | 59.9 | 57.5 | 59.8 | 57.9 | 57.8 | 57.4 | 57.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 7.0 |  |  |  | 7.0 | 6.9 | 7.0 | 6.3 | 6.2 | 5.8 | 5.7 | unvalued: set not in the sim |  |

## back (31 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 99.3 |  |  |  | 99.3 | 101.9 | 99.3 | 87.3 | 99.8 | 136.3 | 111.2 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 116.7 |  |  |  | 116.7 | 91.9 | 117.4 | 110.8 | 121.7 | 125.0 | 113.1 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 96.6 |  |  |  | 96.6 | 113.5 | 96.6 | 87.5 | 90.1 | 112.0 | 100.4 | top |  |
| 4 | Cloak of the Unerring (278412) | 80.7 |  |  |  | 80.7 | 108.0 | 80.7 | 77.3 | 77.3 | 85.9 | 81.3 | top |  |
| 5 | Eskhandar's Pelt (18204) | 71.3 |  |  | 6.8 | 78.1 | 103.5 | 78.1 | 71.9 | 73.4 | 73.4 | 73.8 | top |  |
| 6 | Astral Veil (278539) | 73.1 |  |  |  | 73.1 | 100.6 | 73.1 | 71.7 | 69.9 | 69.7 | 69.6 | top |  |
| 7 | Phantom Commander Cloak (278259) | 75.6 |  |  |  | 75.6 | 80.1 | 75.6 | 66.3 | 69.0 | 99.7 | 85.0 | top |  |
| 8 | Shroud of Bygone Thrones (278514) | 89.6 |  |  |  | 89.6 | 90.4 | 89.5 | 83.6 | 86.1 | 98.8 | 91.8 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 69.4 |  |  |  | 69.4 | 72.7 | 69.4 | 61.6 | 64.4 | 84.4 | 74.0 | top |  |
| 10 | Stalwart Cloak (272415) | 56.7 |  |  |  | 56.7 | 82.8 | 56.6 | 54.4 | 53.3 | 50.5 | 50.5 | top |  |
| 11 | Decayer's Drape (278270) | 53.5 |  |  |  | 53.5 | 78.5 | 53.6 | 54.1 | 48.9 | 53.6 | 53.3 | top |  |
| 12 | Cape of the Black Baron (13340) | 59.5 |  |  |  | 59.5 | 62.3 | 59.5 | 53.2 | 55.2 | 75.7 | 65.7 | top |  |
| 13 | Howler's Furs (272414) | 49.8 |  |  |  | 49.8 | 75.7 | 49.8 | 49.4 | 48.0 | 46.9 | 46.8 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 69.1 |  |  |  | 69.1 | 70.1 | 69.0 | 63.7 | 66.0 | 73.1 | 68.1 | top, guide |  |
| 15 | Redoubt Cloak (18495) | 56.4 |  |  |  | 56.4 | 55.1 | 56.4 | 50.0 | 62.7 | 72.7 | 57.6 | top, guide |  |
| 16 | Arcanoweave Cloak (272411) | 47.3 |  |  |  | 47.3 | 72.6 | 47.3 | 46.9 | 44.4 | 46.6 | 46.2 | top |  |
| 17 | Regent's Veil (278550) | 64.5 |  |  |  | 64.5 | 63.3 | 64.5 | 59.8 | 68.3 | 70.8 | 62.6 | top |  |
| 18 | Blisterbane Wrap (12552) | 54.4 |  |  |  | 54.4 | 57.5 | 54.4 | 47.6 | 49.7 | 69.9 | 60.0 | top |  |
| 19 | Predator's Shroud (287044) | 63.7 |  |  |  | 63.7 | 65.1 | 63.7 | 58.4 | 60.9 | 69.4 | 63.8 | top |  |
| 20 | Drape of the Black Thorn (278215) | 69.2 |  |  |  | 69.2 | 67.6 | 69.2 | 62.4 | 66.5 | 63.5 | 64.2 | top |  |
| 21 | Blackveil Cape (11626) | 53.1 |  |  |  | 53.1 | 55.7 | 53.1 | 47.1 | 48.9 | 68.8 | 59.4 | top |  |
| 22 | Dark Phantom Cape (13122) | 50.0 |  |  |  | 50.0 | 52.9 | 50.0 | 43.3 | 45.0 | 66.3 | 56.3 | top |  |
| 23 | Sapphiron Drape (17078) | 65.4 |  |  |  | 65.4 | 63.2 | 65.4 | 61.2 | 62.9 | 62.0 | 62.4 | top |  |
| 24 | Master's Cloak of Agility (10249, suffix 267) | 48.7 |  |  |  | 48.7 | 51.9 | 48.7 | 42.2 | 44.0 | 65.0 | 55.0 | top |  |
| 25 | Adventurer's Cape of Agility (10258, suffix 267) | 48.7 |  |  |  | 48.7 | 51.9 | 48.7 | 42.2 | 44.0 | 65.0 | 55.0 | top |  |
| 26 | Masterwork Cape of Agility (10267, suffix 267) | 48.7 |  |  |  | 48.7 | 51.9 | 48.7 | 42.2 | 44.0 | 65.0 | 55.0 | top |  |
| 31 | The Emperor's New Cape (11930) | 59.0 |  |  |  | 59.0 | 60.4 | 59.0 | 53.8 | 56.2 | 63.0 | 58.2 | top, guide |  |
| 39 | Deathguard's Cloak (20068) | 58.8 |  |  |  | 58.8 | 58.9 | 58.8 | 55.6 | 57.4 | 60.5 | 57.5 | top |  |
| 41 | Fel Cape (279269) | 58.3 |  |  |  | 58.3 | 57.0 | 58.3 | 51.5 | 55.3 | 53.1 | 53.8 | top |  |
| 50 | Chromatic Cloak (18509) | 55.2 |  |  |  | 55.2 | 56.3 | 55.2 | 54.0 | 55.5 | 54.4 | 52.9 | top |  |
| 80 | Horseman's Unyielding Shroud (284100) | 43.6 |  |  |  | 43.6 | 42.8 | 43.6 | 42.3 | 43.6 | 39.3 | 39.6 | unvalued: set not in the sim |  |

## chest (35 of 2522 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 217.9 |  |  |  | 217.9 | 220.2 | 217.7 | 195.2 | 202.2 | 232.6 | 215.7 | top, current | yes |
| 2 | Wildfang Chainmail (278544) | 203.5 |  |  |  | 203.5 | 232.2 | 203.2 | 187.4 | 189.0 | 215.9 | 200.3 | top |  |
| 3 | Scarletfang Vest (278935) | 165.3 |  |  |  | 165.3 | 224.2 | 165.2 | 151.9 | 148.1 | 201.9 | 178.9 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 207.5 |  |  |  | 207.5 | 207.9 | 207.4 | 192.3 | 195.9 | 212.3 | 200.7 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 179.5 |  |  |  | 179.5 | 211.1 | 179.4 | 164.9 | 168.2 | 204.9 | 185.7 | top |  |
| 6 | Dawn Armor (252483) | 167.9 |  |  |  | 167.9 | 201.4 | 167.8 | 146.5 | 151.0 | 206.6 | 181.7 | top |  |
| 7 | Tunic of the Restless (278449) | 168.4 |  |  |  | 168.4 | 200.8 | 168.3 | 152.4 | 155.7 | 193.0 | 173.1 | top |  |
| 8 | Ritualforged Breastplate (280210) | 186.4 |  |  |  | 186.4 | 187.7 | 186.4 | 172.5 | 176.5 | 195.6 | 182.9 | top |  |
| 9 | Chain of the Dark Elder (278314) | 178.8 |  |  |  | 178.8 | 179.0 | 178.7 | 166.6 | 168.7 | 193.8 | 180.5 | top |  |
| 10 | Furbolg Rib Protector (280084) | 150.3 |  |  |  | 150.3 | 193.7 | 150.2 | 137.6 | 137.6 | 162.4 | 148.6 | top, guide |  |
| 11 | Beaststalker's Tunic (16674) | 166.2 |  |  | 9.1 | 175.3 | 177.3 | 175.2 | 160.8 | 164.3 | 187.9 | 173.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Ogre Forged Hauberk (18530) | 170.1 |  |  |  | 170.1 | 171.7 | 170.0 | 151.9 | 157.5 | 182.5 | 169.3 | top, guide |  |
| 13 | Vest of the Lightless Sky (278509) | 167.4 |  |  |  | 167.4 | 168.8 | 167.4 | 151.9 | 158.8 | 179.6 | 168.4 | top |  |
| 14 | Savage Gladiator Chain (11726) | 170.2 |  |  |  | 170.2 | 170.3 | 170.2 | 152.1 | 158.9 | 175.1 | 166.1 | top, guide: set not in the sim |  |
| 15 | Spiritcaller Armor (280955) | 159.3 |  |  | 10.6 | 169.9 | 165.9 | 169.8 | 162.8 | 164.7 | 156.2 | 156.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Tunic (16721) | 136.7 |  |  | 6.6 | 143.3 | 169.2 | 143.2 | 129.5 | 131.8 | 166.0 | 148.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Chain of The Five Thunders (227024) | 160.7 |  |  | 7.3 | 168.0 | 163.4 | 168.0 | 157.2 | 160.7 | 156.7 | 156.9 | top |  |
| 18 | Dreambound Husk (278429) | 140.7 |  |  |  | 140.7 | 137.3 | 140.7 | 130.2 | 150.9 | 165.6 | 141.8 | top |  |
| 19 | Breastplate of the Drowned Moon (278931) | 164.3 |  |  |  | 164.3 | 159.8 | 164.3 | 154.1 | 156.5 | 149.6 | 149.8 | top |  |
| 20 | Spiritcaller Embrace (280961) | 154.8 |  |  | 6.4 | 161.3 | 156.6 | 161.3 | 148.7 | 151.9 | 147.3 | 147.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Bloodmail Hauberk (14611) | 136.9 |  |  | 11.8 | 148.7 | 145.5 | 148.7 | 139.4 | 149.6 | 159.0 | 144.8 | top |  |
| 22 | Breastplate of the Chosen (13090) | 151.7 |  |  |  | 151.7 | 151.6 | 151.6 | 140.1 | 142.6 | 157.2 | 147.8 | top |  |
| 23 | Scales of the Devourer (282027) | 150.7 |  |  |  | 150.7 | 151.5 | 150.7 | 139.5 | 142.6 | 155.4 | 146.0 | top |  |
| 31 | Vest of The Five Thunders (227004) | 140.4 |  |  | 7.3 | 147.7 | 142.7 | 147.8 | 141.7 | 139.4 | 138.0 | 137.7 | top |  |
| 34 | Tunic of The Five Thunders (227016) | 138.7 |  |  | 7.3 | 146.1 | 141.8 | 146.0 | 134.3 | 137.2 | 133.7 | 133.9 | set partner |  |
| 38 | Defias Enforcer's Chest (287020) | 119.6 |  |  |  | 119.6 | 123.4 | 119.6 | 108.4 | 112.3 | 139.7 | 125.1 | unvalued: set not in the sim |  |
| 39 | Spiritcaller Breastplate (280950) | 136.1 |  |  | 2.9 | 139.0 | 135.1 | 139.0 | 131.0 | 131.9 | 124.7 | 124.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Vest of Elements (16666) | 125.6 |  |  | 7.1 | 132.7 | 128.9 | 132.7 | 126.8 | 126.2 | 122.4 | 122.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Stormshroud Armor (15056) | 92.0 |  |  | 3.2 | 95.1 | 92.2 | 95.2 | 80.0 | 94.2 | 112.6 | 98.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 100 | Dreadmist Robe (16700) | 89.7 |  |  | 7.1 | 96.8 | 93.6 | 96.8 | 93.7 | 93.5 | 90.9 | 91.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Vest (16706) | 84.3 |  |  | 12.2 | 96.5 | 93.3 | 96.4 | 91.9 | 92.4 | 89.2 | 89.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Robes (16688) | 82.6 |  |  | 7.1 | 89.7 | 86.4 | 89.6 | 86.7 | 87.0 | 85.4 | 85.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Robe (16690) | 81.8 |  |  | 7.1 | 88.9 | 85.7 | 88.8 | 85.4 | 86.0 | 83.5 | 83.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Dragonscale Breastplate (8367) | 65.2 |  |  |  | 65.2 | 66.8 | 65.2 | 66.1 | 64.7 | 59.2 | 56.7 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 9.3 |  |  |  | 9.3 | 9.2 | 9.3 | 8.4 | 8.3 | 7.7 | 7.5 | unvalued: set not in the sim |  |

## wrist (38 of 1490 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 127.5 |  |  |  | 127.5 | 129.8 | 127.4 | 115.9 | 118.9 | 141.7 | 129.1 | top, current | yes |
| 2 | Astral Bindings (278300) | 117.7 |  |  |  | 117.7 | 95.3 | 118.4 | 111.7 | 121.3 | 121.6 | 111.7 | top |  |
| 3 | Sky-Shorn Bracers (278473) | 105.6 |  |  |  | 105.6 | 107.2 | 105.5 | 96.4 | 98.9 | 114.4 | 105.2 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 93.4 |  |  |  | 93.4 | 96.8 | 93.3 | 84.4 | 87.6 | 112.0 | 99.5 | top |  |
| 5 | Bracers of Natural Order (278458) | 101.2 |  |  |  | 101.2 | 100.9 | 101.1 | 95.0 | 97.0 | 104.5 | 99.2 | top |  |
| 6 | Bands of the Abyss (278435) | 90.1 |  |  |  | 90.1 | 92.8 | 90.0 | 81.6 | 84.8 | 103.1 | 92.7 | top |  |
| 7 | Vambraces of Echoing Stone (279494) | 100.7 |  |  |  | 100.7 | 97.6 | 100.7 | 92.1 | 95.0 | 93.6 | 93.8 | top |  |
| 8 | Forest Stalker's Bracers (19589) | 82.1 |  |  |  | 82.1 | 85.2 | 82.1 | 74.0 | 76.9 | 98.8 | 87.6 | top |  |
| 9 | Beaststalker's Bindings (16681) | 77.0 |  |  | 9.1 | 86.2 | 89.0 | 86.1 | 77.7 | 80.1 | 98.1 | 88.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Slashclaw Bracers (13211) | 69.4 |  |  |  | 69.4 | 96.7 | 69.4 | 64.3 | 63.2 | 72.4 | 67.5 | top, guide |  |
| 11 | Dreamsap Wristguards (278542) | 67.1 |  |  |  | 67.1 | 91.7 | 67.1 | 65.1 | 63.2 | 63.6 | 63.4 | top |  |
| 12 | Snowdrift Bindings (278321) | 91.2 |  |  |  | 91.2 | 89.0 | 91.2 | 84.7 | 87.2 | 82.7 | 83.2 | top |  |
| 13 | Shadowcraft Bracers (16710) | 65.8 |  |  | 6.6 | 72.4 | 75.4 | 72.4 | 64.9 | 67.3 | 86.2 | 76.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Satyrhide Armbands (270125) | 72.4 |  |  |  | 72.4 | 74.5 | 72.3 | 64.8 | 66.2 | 85.3 | 75.7 | top |  |
| 15 | Pyremail Wristguards of Agility (11765, suffix 267) | 69.0 |  |  |  | 69.0 | 73.8 | 69.0 | 65.3 | 65.6 | 85.3 | 73.4 | top |  |
| 15 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 73.3 |  |  |  | 73.3 | 76.8 | 73.3 | 70.7 | 71.3 | 81.2 | 73.0 | top |  |
| 16 | Time-Forgotten Bindings (287041) | 59.4 |  |  |  | 59.4 | 85.3 | 59.4 | 56.7 | 55.4 | 52.9 | 52.8 | top |  |
| 17 | Blackmaw Bindings (287030) | 70.1 |  |  |  | 70.1 | 72.2 | 70.2 | 62.4 | 63.8 | 82.9 | 73.3 | top |  |
| 18 | Tranquil Wristguards (279256) | 81.1 |  |  |  | 81.1 | 79.1 | 81.0 | 78.0 | 79.3 | 74.8 | 75.0 | top, guide |  |
| 19 | Blackmist Armguards (12966) | 54.4 |  |  |  | 54.4 | 80.4 | 54.3 | 52.9 | 51.9 | 49.9 | 49.9 | top |  |
| 20 | Deepfury Bracers (13120) | 64.3 |  |  |  | 64.3 | 67.2 | 64.3 | 57.2 | 59.5 | 79.3 | 69.3 | top |  |
| 21 | Bands of The Five Thunders (227017) | 70.9 |  |  | 7.3 | 78.2 | 76.3 | 78.2 | 75.4 | 76.1 | 72.8 | 72.8 | top |  |
| 22 | Cinderhide Armsplints of Agility (11764, suffix 267) | 59.7 |  |  |  | 59.7 | 64.6 | 59.7 | 56.9 | 57.3 | 77.6 | 65.8 | top |  |
| 23 | Lordly Armguards (13135) | 74.1 |  |  |  | 74.1 | 74.0 | 74.1 | 68.5 | 69.9 | 77.2 | 72.6 | top |  |
| 24 | Marksman Bands (18296) | 68.0 |  |  |  | 68.0 | 70.2 | 68.0 | 60.7 | 62.7 | 76.5 | 68.6 | top |  |
| 25 | Masterwork Bracers of Agility (10265, suffix 267) | 61.5 |  |  |  | 61.5 | 64.5 | 61.5 | 53.7 | 55.4 | 75.6 | 65.4 | top |  |
| 26 | Magistrate's Cuffs (18726) | 59.7 |  |  |  | 59.7 | 58.4 | 59.8 | 53.0 | 65.8 | 75.4 | 60.4 | top |  |
| 27 | Spitfire Bracers (20481) | 68.6 |  |  |  | 68.6 | 68.8 | 68.6 | 62.4 | 63.1 | 75.4 | 69.2 | top |  |
| 33 | Rubicund Armguards (11679) | 71.8 |  |  |  | 71.8 | 72.8 | 71.7 | 65.5 | 67.6 | 74.2 | 69.1 | top, guide |  |
| 34 | Bindings of The Five Thunders (227001) | 66.7 |  |  | 7.3 | 74.0 | 71.8 | 74.0 | 71.6 | 70.4 | 69.7 | 69.6 | top |  |
| 40 | Windtalker's Wristguards (19582) | 69.9 |  |  |  | 69.9 | 67.7 | 69.8 | 67.1 | 67.7 | 63.9 | 63.9 | top |  |
| 41 | Rootsilk Cuffs (279511) | 68.5 |  |  |  | 68.5 | 66.8 | 68.5 | 65.2 | 66.0 | 61.9 | 62.0 | top |  |
| 44 | Bindings of Elements (16671) | 54.4 |  |  | 7.1 | 61.5 | 67.8 | 61.5 | 58.7 | 58.2 | 56.5 | 56.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Bracers of The Five Thunders (227009) | 57.4 |  |  | 7.3 | 64.8 | 62.9 | 64.8 | 61.4 | 61.7 | 59.1 | 59.1 | set partner |  |
| 82 | Dreadmist Bracers (16703) | 45.4 |  |  | 7.1 | 52.5 | 51.0 | 52.5 | 50.7 | 51.3 | 49.1 | 49.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Wildheart Bracers (16714) | 39.6 |  |  | 12.2 | 51.8 | 50.2 | 51.7 | 50.7 | 50.6 | 50.7 | 50.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Bindings (16683) | 41.3 |  |  | 7.1 | 48.4 | 46.6 | 48.4 | 47.3 | 46.6 | 46.9 | 47.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Devout Bracers (16697) | 35.8 |  |  | 7.1 | 42.9 | 41.4 | 42.8 | 41.2 | 41.6 | 40.2 | 40.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 1761 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 151.9 |  |  |  | 151.9 | 155.4 | 151.8 | 132.9 | 138.2 | 177.4 | 159.3 | top |  |
| 2 | Mourning Handguards (279257) | 148.1 |  |  |  | 148.1 | 150.7 | 147.9 | 134.5 | 138.3 | 161.9 | 148.1 | top, current | yes |
| 3 | Raider Gloves (272099) | 134.6 |  |  |  | 134.6 | 139.6 | 134.5 | 121.3 | 126.1 | 159.7 | 142.1 | top |  |
| 4 | Gloves of Stolen Divinity (280209) | 131.3 |  |  |  | 131.3 | 134.2 | 131.3 | 116.1 | 122.2 | 150.8 | 137.2 | top |  |
| 5 | Quickdraw Gloves (18377) | 113.5 |  |  |  | 113.5 | 112.6 | 113.5 | 101.7 | 119.8 | 149.7 | 122.2 | top |  |
| 6 | Voone's Vice Grips (13963) | 103.9 |  |  |  | 103.9 | 145.1 | 103.8 | 97.0 | 95.9 | 105.9 | 99.6 | top, guide |  |
| 7 | Thunderwake Handguards (278510) | 120.0 |  |  |  | 120.0 | 143.9 | 120.0 | 115.2 | 114.0 | 110.0 | 109.9 | top |  |
| 8 | Spiritcaller Gloves (280958) | 111.8 |  |  | 6.4 | 118.2 | 141.9 | 118.2 | 113.2 | 111.8 | 108.7 | 108.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Raider Gloves (272100) | 114.2 |  |  |  | 114.2 | 118.5 | 114.2 | 103.0 | 107.0 | 135.9 | 120.8 | top |  |
| 10 | Gauntlets of Deftness (22410) | 121.7 |  |  |  | 121.7 | 124.9 | 121.7 | 109.2 | 112.1 | 135.8 | 122.4 | top, guide |  |
| 11 | Starbreaker Gauntlets (278496) | 133.0 |  |  |  | 133.0 | 129.8 | 133.1 | 123.7 | 127.8 | 123.6 | 124.0 | top |  |
| 12 | Gloves of Bitter Service (278464) | 106.8 |  |  |  | 106.8 | 130.8 | 106.8 | 99.1 | 113.1 | 129.3 | 109.4 | top |  |
| 13 | Godhunter Grips (278390) | 120.7 |  |  |  | 120.7 | 122.0 | 120.6 | 112.4 | 115.9 | 130.7 | 121.8 | top |  |
| 14 | Gauntlets of The Five Thunders (227006) | 98.7 |  |  | 7.3 | 106.0 | 130.0 | 106.0 | 102.0 | 100.2 | 98.3 | 98.1 | top |  |
| 15 | Spiritcaller Gloves (276539) | 101.7 |  |  | 6.4 | 108.1 | 129.4 | 108.1 | 103.5 | 102.2 | 99.5 | 99.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Desertstalkers's Gauntlets (20713) | 118.2 |  |  |  | 118.2 | 120.2 | 118.1 | 107.4 | 110.4 | 127.7 | 117.2 | top |  |
| 17 | Skyfury Gauntlets (20133) | 102.7 |  |  |  | 102.7 | 127.2 | 102.7 | 94.3 | 95.1 | 94.6 | 94.5 | top |  |
| 18 | Spiritcaller Grips (280952) | 112.4 |  |  | 10.6 | 123.0 | 120.0 | 123.0 | 118.6 | 119.8 | 114.6 | 114.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Beaststalker's Gloves (16676) | 103.5 |  |  | 9.1 | 112.6 | 113.9 | 112.6 | 102.9 | 105.0 | 121.3 | 112.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Raider Handguards (272101) | 118.2 |  |  |  | 118.2 | 115.0 | 118.2 | 111.9 | 112.5 | 106.7 | 106.6 | top |  |
| 21 | Gauntlets of Accuracy (18349) | 88.9 |  |  |  | 88.9 | 117.8 | 88.9 | 80.2 | 79.4 | 101.4 | 90.9 | top |  |
| 22 | Vaelorian's Clutches (278264) | 102.2 |  |  |  | 102.2 | 107.2 | 102.1 | 96.5 | 98.5 | 117.1 | 104.4 | top |  |
| 23 | Spiritcaller Grips (273933) | 103.7 |  |  | 10.6 | 114.3 | 111.5 | 114.3 | 110.2 | 111.3 | 106.4 | 106.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 24 | Plaguebat Fur Gloves (18744) | 90.0 |  |  |  | 90.0 | 91.8 | 90.0 | 79.7 | 89.0 | 111.1 | 93.9 | top |  |
| 25 | Wastewalker's Gauntlets (20712) | 104.3 |  |  |  | 104.3 | 104.3 | 104.3 | 96.4 | 98.3 | 108.9 | 102.3 | top |  |
| 26 | Fists of The Five Thunders (227022) | 101.0 |  |  | 7.3 | 108.4 | 105.4 | 108.4 | 100.1 | 103.2 | 101.9 | 102.1 | top |  |
| 27 | Spiritcaller Gauntlets (280949) | 105.4 |  |  | 2.9 | 108.4 | 105.4 | 108.3 | 103.2 | 104.0 | 98.8 | 98.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Timbermaw Brawlers (19049) | 94.2 |  |  |  | 94.2 | 96.1 | 94.1 | 87.2 | 90.1 | 107.1 | 97.9 | top |  |
| 29 | Bloodmail Gauntlets (14615) | 95.1 |  |  | 11.8 | 106.9 | 104.2 | 106.8 | 98.8 | 101.9 | 100.5 | 100.7 | top |  |
| 35 | Savage Gladiator Grips (11730) | 101.9 |  |  |  | 101.9 | 102.1 | 101.8 | 94.4 | 96.5 | 104.4 | 98.5 | unvalued: set not in the sim |  |
| 36 | Shadowcraft Gloves (16712) | 85.0 |  |  | 6.6 | 91.6 | 93.5 | 91.6 | 83.7 | 86.3 | 103.3 | 94.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Gauntlets of Elements (16672) | 71.4 |  |  | 7.1 | 78.5 | 100.2 | 78.4 | 75.1 | 72.8 | 72.9 | 72.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Spiritcaller Gauntlets (273937) | 95.5 |  |  | 2.9 | 98.4 | 95.8 | 98.3 | 93.7 | 94.4 | 89.7 | 89.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Scalegut Clenchers (275616) | 94.3 |  |  |  | 94.3 | 95.9 | 94.2 | 85.6 | 88.4 | 97.4 | 90.2 | guide |  |
| 53 | Dreadmist Wraps (16705) | 62.4 |  |  | 7.1 | 69.5 | 94.5 | 69.4 | 67.4 | 66.1 | 65.0 | 65.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Grasp of The Five Thunders (227014) | 74.6 |  |  | 7.3 | 81.9 | 79.4 | 81.9 | 77.4 | 77.7 | 74.5 | 74.5 | set partner |  |
| 93 | Stormshroud Gloves (21278) | 50.0 |  |  | 3.2 | 53.2 | 78.7 | 53.1 | 47.6 | 47.6 | 51.2 | 51.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 127 | Magister's Gloves (16684) | 52.0 |  |  | 7.1 | 59.1 | 56.8 | 59.0 | 56.8 | 57.1 | 55.7 | 56.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Gloves (16692) | 45.3 |  |  | 7.1 | 52.4 | 50.5 | 52.4 | 50.2 | 50.5 | 49.1 | 49.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Gloves (16717) | 34.8 |  |  | 12.2 | 47.0 | 45.0 | 47.0 | 44.7 | 44.3 | 44.6 | 44.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 154.6 |  |  |  | 154.6 | 155.4 | 154.7 | 137.3 | 161.2 | 199.2 | 163.3 | top, current | yes |
| 2 | Belt of Endless Marches (278256) | 146.7 |  |  |  | 146.7 | 150.6 | 146.6 | 131.6 | 135.7 | 167.4 | 150.3 | top |  |
| 3 | Winterhide Cinch (278616) | 156.8 |  |  |  | 156.8 | 136.8 | 157.3 | 149.3 | 150.3 | 158.9 | 153.4 | top |  |
| 4 | Blackmaw Chain Belt (280067) | 125.5 |  |  |  | 125.5 | 127.8 | 125.5 | 111.3 | 124.0 | 158.2 | 133.0 | top, guide |  |
| 5 | Warbelt of the Wildlord (279497) | 150.6 |  |  |  | 150.6 | 150.5 | 150.6 | 141.7 | 144.9 | 156.0 | 148.1 | top |  |
| 6 | Moonsplitter Cord (278308) | 120.6 |  |  |  | 120.6 | 123.5 | 120.6 | 106.1 | 108.2 | 148.4 | 132.3 | top |  |
| 7 | Waistband of Ala'ro (278320) | 116.9 |  |  |  | 116.9 | 140.8 | 116.8 | 112.4 | 111.2 | 107.4 | 107.3 | top |  |
| 8 | Marksman's Girdle (22232) | 101.9 |  |  |  | 101.9 | 132.8 | 101.8 | 91.5 | 91.4 | 122.0 | 107.3 | top |  |
| 9 | Wildkeeper's Cord (278204) | 93.3 |  |  |  | 93.3 | 131.8 | 93.2 | 90.8 | 88.2 | 86.9 | 86.8 | top |  |
| 10 | Girdle of The Five Thunders (227018) | 96.5 |  |  | 7.3 | 103.9 | 128.3 | 103.8 | 100.8 | 99.4 | 97.4 | 97.2 | top |  |
| 11 | Vosh'gajin's Strand (13962) | 92.5 |  |  |  | 92.5 | 89.7 | 92.6 | 78.4 | 100.8 | 127.9 | 101.0 | top |  |
| 12 | Bloodmail Belt (14614) | 107.1 |  |  | 11.8 | 118.9 | 119.8 | 118.8 | 110.9 | 113.3 | 126.4 | 118.4 | top |  |
| 13 | Veilpiercer Girdle (280070) | 90.5 |  |  |  | 90.5 | 90.3 | 90.6 | 78.9 | 95.6 | 121.3 | 96.5 | top |  |
| 14 | Belt of Faded Steps (278416) | 120.7 |  |  |  | 120.7 | 117.4 | 120.6 | 111.7 | 115.6 | 112.2 | 112.6 | top |  |
| 15 | Girdle of Soothing Winds (278295) | 119.7 |  |  |  | 119.7 | 116.0 | 119.6 | 110.2 | 113.4 | 111.0 | 111.3 | top |  |
| 16 | Warpwood Binding (18393) | 110.5 |  |  |  | 110.5 | 111.4 | 110.4 | 97.2 | 101.6 | 118.8 | 110.4 | top, guide |  |
| 17 | Starcaller Cord (279489) | 114.6 |  |  |  | 114.6 | 111.0 | 114.6 | 110.2 | 109.6 | 106.5 | 106.6 | top |  |
| 18 | Belt of the Trickster (22325) | 93.3 |  |  |  | 93.3 | 97.7 | 93.2 | 82.5 | 85.9 | 114.0 | 99.5 | top |  |
| 19 | Sash of the Grand Hunt (22207) | 103.5 |  |  |  | 103.5 | 105.7 | 103.5 | 93.7 | 96.5 | 112.8 | 103.0 | top |  |
| 20 | Grovemender's Cinch (278392) | 109.6 |  |  |  | 109.6 | 106.2 | 109.5 | 100.6 | 103.4 | 102.2 | 102.4 | top |  |
| 21 | Frostwolf Mail Belt (19088) | 99.9 |  |  |  | 99.9 | 101.0 | 99.8 | 91.4 | 93.5 | 106.3 | 98.4 | top, guide |  |
| 22 | Might of the Timbermaw (19044) | 92.5 |  |  |  | 92.5 | 94.4 | 92.4 | 85.7 | 88.6 | 105.7 | 96.6 | top |  |
| 23 | Cord of The Five Thunders (227008) | 97.9 |  |  | 7.3 | 105.2 | 102.2 | 105.2 | 96.6 | 99.4 | 98.2 | 98.4 | top |  |
| 24 | Scalegut Belt (275617) | 96.6 |  |  |  | 96.6 | 99.0 | 96.6 | 87.1 | 90.2 | 104.1 | 95.0 | top, guide |  |
| 25 | Beaststalker's Belt (16680) | 88.7 |  |  | 9.1 | 97.8 | 98.0 | 97.8 | 90.6 | 92.1 | 104.1 | 97.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Shadowcraft Belt (16713) | 83.6 |  |  | 6.6 | 90.2 | 92.0 | 90.1 | 82.4 | 85.0 | 102.1 | 93.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Defiler's Mail Girdle (20195) | 91.4 |  |  | 8.5 | 100.0 | 97.2 | 99.9 | 91.5 | 94.3 | 93.1 | 93.3 | top |  |
| 35 | Stormseeker's Girdle (272399) | 97.8 |  |  |  | 97.8 | 94.7 | 97.8 | 93.5 | 93.9 | 90.4 | 90.4 | top |  |
| 37 | Sash of The Five Thunders (227010) | 87.9 |  |  | 7.3 | 95.2 | 92.4 | 95.2 | 88.4 | 90.1 | 87.5 | 87.7 | set partner |  |
| 43 | Defiler's Chain Girdle (20150) | 83.2 |  |  | 8.5 | 91.7 | 89.6 | 91.7 | 84.1 | 87.4 | 84.8 | 85.1 | set partner |  |
| 61 | Defiler's Lizardhide Girdle (20171) | 79.8 |  |  | 4.9 | 84.8 | 82.1 | 84.6 | 77.1 | 79.7 | 79.7 | 79.9 | set partner |  |
| 63 | Cord of Elements (16673) | 76.5 |  |  | 7.1 | 83.6 | 80.8 | 83.6 | 80.9 | 80.0 | 79.5 | 79.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Defiler's Leather Girdle (20190) | 71.6 |  |  | 8.5 | 80.1 | 78.1 | 80.1 | 73.4 | 76.4 | 75.0 | 75.3 | set partner |  |
| 93 | Wildheart Belt (16716) | 60.0 |  |  | 12.2 | 72.2 | 69.9 | 72.1 | 69.4 | 69.8 | 67.8 | 68.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Dreadmist Belt (16702) | 58.3 |  |  | 7.1 | 65.4 | 63.1 | 65.4 | 63.4 | 63.4 | 62.1 | 62.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Belt (16685) | 57.3 |  |  | 7.1 | 64.4 | 62.1 | 64.4 | 63.0 | 62.6 | 62.3 | 62.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Belt (16696) | 49.1 |  |  | 7.1 | 56.2 | 54.0 | 56.1 | 54.4 | 54.4 | 54.1 | 54.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 211.9 |  |  |  | 211.9 | 244.3 | 211.7 | 187.9 | 193.2 | 240.6 | 217.2 | top, current | yes |
| 2 | Greatbear Legguards (278958) | 214.9 |  |  |  | 214.9 | 192.0 | 215.6 | 199.3 | 217.9 | 243.2 | 215.6 | top |  |
| 3 | Leggings of Borrowed Flesh (278436) | 190.4 |  |  |  | 190.4 | 193.5 | 190.2 | 168.0 | 173.4 | 218.2 | 197.3 | top |  |
| 4 | Legguards of the Chromatic Defier (12903) | 185.4 |  |  |  | 185.4 | 191.3 | 185.3 | 169.7 | 173.8 | 211.5 | 189.8 | top, guide |  |
| 5 | Prestor's Stride (278553) | 188.3 |  |  |  | 188.3 | 194.3 | 188.2 | 178.0 | 180.1 | 207.3 | 188.3 | top |  |
| 6 | Outrider's Leather Pants (22740) | 183.4 |  |  |  | 183.4 | 187.7 | 183.3 | 162.1 | 170.2 | 203.5 | 185.6 | top |  |
| 7 | Nightsaber Leggings (279488) | 168.1 |  |  |  | 168.1 | 199.8 | 168.0 | 153.1 | 156.5 | 188.1 | 170.5 | top |  |
| 8 | Spiritcaller Leggings (280954) | 176.0 |  |  | 10.6 | 186.6 | 186.0 | 186.6 | 175.5 | 178.6 | 190.1 | 181.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Leggings of Forgotten Duty (278248) | 160.4 |  |  |  | 160.4 | 146.0 | 160.8 | 146.1 | 171.1 | 185.1 | 156.7 | top |  |
| 10 | Overgrowth Leggings (279516) | 160.9 |  |  |  | 160.9 | 183.7 | 160.9 | 154.1 | 153.2 | 147.2 | 147.0 | top |  |
| 11 | Warstrife Leggings (11821) | 139.4 |  |  |  | 139.4 | 138.2 | 139.5 | 124.9 | 148.9 | 181.0 | 147.5 | top |  |
| 12 | Beaststalker's Pants (16678) | 149.9 |  |  | 9.1 | 159.0 | 162.4 | 158.9 | 143.8 | 147.0 | 180.9 | 163.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Dusksong Dungarees (278294) | 157.0 |  |  |  | 157.0 | 161.1 | 156.9 | 137.9 | 145.1 | 177.9 | 161.2 | top |  |
| 14 | Spiritcaller Leggings (273932) | 163.0 |  |  | 10.6 | 173.6 | 173.1 | 173.6 | 163.3 | 166.2 | 176.7 | 168.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Kaldorei Resistance Leggings (278511) | 173.9 |  |  |  | 173.9 | 173.3 | 173.8 | 163.1 | 166.6 | 175.4 | 167.6 | top |  |
| 16 | Outrider's Lizardhide Pants (22741) | 172.1 |  |  |  | 172.1 | 170.0 | 172.0 | 162.8 | 165.8 | 173.8 | 167.5 | top |  |
| 17 | Plaguehound Leggings (18736) | 138.3 |  |  |  | 138.3 | 171.0 | 138.2 | 124.1 | 126.2 | 167.3 | 147.1 | top |  |
| 18 | Spearfisher's Waders (287031) | 138.4 |  |  |  | 138.4 | 139.3 | 138.2 | 124.3 | 133.9 | 168.7 | 145.3 | top |  |
| 19 | Leggings of Destruction (18524) | 161.4 |  |  |  | 161.4 | 161.5 | 161.2 | 144.9 | 150.4 | 165.1 | 156.2 | top, guide |  |
| 20 | Leggings of Ancient Council (278443) | 164.7 |  |  |  | 164.7 | 160.2 | 164.7 | 150.5 | 155.6 | 150.9 | 151.4 | top |  |
| 21 | Blademaster Leggings (12963) | 124.5 |  |  |  | 124.5 | 147.8 | 124.6 | 111.1 | 130.7 | 162.9 | 134.7 | top |  |
| 22 | Outrider's Mail Leggings (22676) | 158.8 |  |  |  | 158.8 | 154.8 | 158.8 | 147.9 | 151.2 | 147.0 | 147.2 | top |  |
| 23 | Bloodmail Legguards (14612) | 142.5 |  |  | 11.8 | 154.3 | 154.3 | 154.2 | 144.5 | 147.2 | 158.3 | 150.4 | top |  |
| 25 | Kilt of The Five Thunders (227005) | 124.5 |  |  | 7.3 | 131.9 | 155.1 | 131.8 | 126.2 | 124.3 | 121.4 | 121.1 | top |  |
| 26 | Tristam Legguards (12964) | 135.2 |  |  |  | 135.2 | 132.3 | 135.3 | 124.5 | 140.6 | 154.6 | 133.7 | guide |  |
| 27 | Legguards of Bitter Cold (278611) | 154.1 |  |  |  | 154.1 | 149.9 | 153.9 | 144.0 | 147.9 | 143.7 | 144.0 | top |  |
| 29 | Spiritcaller Pants (280947) | 147.0 |  |  | 2.9 | 149.9 | 145.5 | 149.8 | 137.9 | 141.3 | 136.8 | 137.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Shadowcraft Pants (16709) | 121.0 |  |  | 6.6 | 127.6 | 131.9 | 127.6 | 114.0 | 118.0 | 149.2 | 132.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Savage Gladiator Leggings (11728) | 137.8 |  |  |  | 137.8 | 140.3 | 137.7 | 125.7 | 129.6 | 148.0 | 136.2 | unvalued: set not in the sim |  |
| 34 | Spiritcaller Kilt (280960) | 140.7 |  |  | 6.4 | 147.1 | 143.3 | 147.1 | 140.1 | 141.2 | 134.1 | 134.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 38 | Spiritcaller Pants (273936) | 139.0 |  |  | 2.9 | 142.0 | 137.8 | 141.9 | 130.5 | 133.9 | 129.7 | 130.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Spiritcaller Kilt (276538) | 132.3 |  |  | 6.4 | 138.7 | 135.1 | 138.7 | 132.1 | 133.2 | 126.5 | 126.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 42 | Legplates of The Five Thunders (227020) | 130.5 |  |  | 7.3 | 137.9 | 134.4 | 137.8 | 132.4 | 133.6 | 127.6 | 127.6 | set partner |  |
| 44 | Defias Enforcer's Legguards (276746) | 101.6 |  |  |  | 101.6 | 135.3 | 101.6 | 99.0 | 96.8 | 125.4 | 108.9 | unvalued: set not in the sim |  |
| 71 | Leggings of The Five Thunders (227012) | 107.7 |  |  | 7.3 | 115.0 | 111.7 | 115.0 | 108.5 | 109.0 | 103.8 | 103.8 | set partner |  |
| 79 | Stormshroud Pants (15057) | 89.0 |  |  | 3.2 | 92.1 | 89.3 | 92.2 | 77.2 | 91.5 | 110.1 | 96.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Magister's Leggings (16687) | 78.9 |  |  | 7.1 | 86.0 | 107.2 | 85.9 | 83.2 | 81.8 | 81.2 | 81.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Kilt of Elements (16668) | 96.1 |  |  | 7.1 | 103.2 | 99.5 | 103.3 | 98.0 | 96.8 | 95.4 | 95.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Wildheart Kilt (16719) | 90.2 |  |  | 12.2 | 102.3 | 99.3 | 102.3 | 98.8 | 99.8 | 96.3 | 96.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Dreadmist Leggings (16699) | 74.3 |  |  | 7.1 | 81.4 | 78.5 | 81.4 | 77.9 | 78.8 | 75.7 | 76.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Skirt (16694) | 67.7 |  |  | 7.1 | 74.8 | 72.0 | 74.8 | 71.5 | 72.1 | 69.9 | 70.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 1675 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 161.9 |  |  |  | 161.9 | 191.2 | 161.7 | 148.8 | 150.0 | 176.2 | 162.0 | top, current | yes |
| 2 | Pulsewalker Boots (278919) | 157.2 |  |  |  | 157.2 | 160.7 | 157.1 | 138.0 | 144.4 | 174.5 | 158.8 | top |  |
| 3 | Stillwater Striders (278930) | 139.1 |  |  |  | 139.1 | 142.9 | 139.0 | 121.6 | 128.2 | 159.5 | 144.1 | top |  |
| 4 | Summitrider Footpads (278274) | 108.1 |  |  |  | 108.1 | 153.9 | 108.0 | 104.6 | 102.2 | 99.7 | 99.8 | top |  |
| 5 | Ash Covered Boots (18716) | 115.1 |  |  |  | 115.1 | 116.3 | 115.2 | 101.6 | 118.8 | 153.8 | 124.8 | top |  |
| 6 | Bloodmail Boots (14616) | 112.0 |  |  | 11.8 | 123.8 | 150.4 | 123.7 | 117.3 | 116.8 | 126.0 | 120.4 | top |  |
| 7 | Ashleaf Treads (278409) | 119.2 |  |  |  | 119.2 | 146.4 | 119.2 | 111.9 | 123.4 | 132.3 | 117.2 | top |  |
| 8 | Foreststalker Treads (278480) | 129.0 |  |  |  | 129.0 | 131.5 | 129.0 | 113.6 | 119.9 | 141.6 | 130.3 | top |  |
| 9 | Windreaver Greaves (13967) | 109.4 |  |  |  | 109.4 | 139.6 | 109.3 | 98.8 | 98.7 | 127.3 | 113.3 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 126.4 |  |  |  | 126.4 | 130.0 | 126.4 | 114.2 | 118.9 | 139.2 | 126.5 | top |  |
| 11 | Beaststalker's Boots (16675) | 112.1 |  |  | 9.1 | 121.3 | 125.0 | 121.2 | 109.1 | 112.2 | 137.9 | 123.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Defiler's Chain Greaves (20154) | 117.1 |  |  | 8.5 | 125.6 | 127.5 | 125.6 | 114.9 | 117.8 | 133.2 | 123.3 | top, guide |  |
| 13 | Defiler's Mail Greaves (20199) | 117.1 |  |  | 8.5 | 125.6 | 127.5 | 125.6 | 114.9 | 117.8 | 133.2 | 123.3 | top |  |
| 14 | Drudge Boots (21532) | 120.9 |  |  |  | 120.9 | 123.5 | 120.9 | 110.9 | 114.9 | 133.0 | 121.9 | top |  |
| 15 | Timmy's Galoshes (13402) | 118.1 |  |  |  | 118.1 | 120.6 | 118.0 | 106.7 | 109.5 | 130.6 | 118.6 | top, guide |  |
| 16 | Wind Dancer Boots (13260) | 97.0 |  |  |  | 97.0 | 97.6 | 97.1 | 84.8 | 95.5 | 126.0 | 103.8 | top |  |
| 17 | Swiftdart Battleboots (13284) | 114.2 |  |  |  | 114.2 | 116.5 | 114.1 | 103.3 | 106.0 | 125.7 | 114.4 | top, guide |  |
| 18 | Spiritcaller Treads (280953) | 115.0 |  |  | 10.6 | 125.6 | 122.6 | 125.6 | 120.9 | 122.1 | 116.6 | 116.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Shadowcraft Boots (16711) | 97.0 |  |  | 6.6 | 103.6 | 115.8 | 103.5 | 93.1 | 95.7 | 122.9 | 108.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Boots of Ferocity (22472) | 97.8 |  |  |  | 97.8 | 98.1 | 97.8 | 88.2 | 100.4 | 121.2 | 102.2 | top |  |
| 21 | Mongoose Boots (18506) | 99.0 |  |  |  | 99.0 | 103.6 | 99.0 | 87.5 | 91.0 | 120.4 | 105.2 | top |  |
| 22 | Fleetfoot Greaves (11627) | 102.4 |  |  |  | 102.4 | 105.6 | 102.3 | 91.5 | 94.0 | 118.0 | 105.1 | top |  |
| 23 | Octoclaw Chain Boots (280017) | 114.3 |  |  |  | 114.3 | 114.9 | 114.2 | 105.1 | 107.4 | 117.3 | 110.1 | top |  |
| 24 | Spiritcaller Treads (273935) | 106.0 |  |  | 10.6 | 116.6 | 113.9 | 116.6 | 112.2 | 113.3 | 108.2 | 108.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Savage Gladiator Greaves (11731) | 106.7 |  |  |  | 106.7 | 108.9 | 106.7 | 97.0 | 100.0 | 116.2 | 106.2 | top, guide: set not in the sim |  |
| 28 | Spiritcaller Boots (280959) | 107.9 |  |  | 6.4 | 114.4 | 111.5 | 114.4 | 109.0 | 109.8 | 104.2 | 104.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Legionstriders (278266) | 111.2 |  |  |  | 111.2 | 108.8 | 111.1 | 105.8 | 107.8 | 98.9 | 99.2 | top |  |
| 32 | Defiler's Leather Boots (20186) | 95.5 |  |  | 8.5 | 104.0 | 105.7 | 104.0 | 95.8 | 98.6 | 109.7 | 101.9 | set partner |  |
| 33 | Treads of The Five Thunders (227023) | 102.0 |  |  | 7.3 | 109.3 | 106.8 | 109.4 | 105.1 | 105.6 | 101.5 | 101.4 | top |  |
| 37 | Slippers of The Five Thunders (227007) | 100.8 |  |  | 7.3 | 108.1 | 104.8 | 108.1 | 102.8 | 103.2 | 99.3 | 99.2 | set partner |  |
| 42 | Spiritcaller Boots (276541) | 98.4 |  |  | 6.4 | 104.8 | 102.2 | 104.9 | 99.9 | 100.6 | 95.6 | 95.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 47 | Spiritcaller Greaves (280945) | 99.5 |  |  | 2.9 | 102.4 | 99.6 | 102.4 | 96.7 | 97.5 | 92.2 | 92.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Defiler's Lizardhide Boots (20167) | 95.7 |  |  | 4.9 | 100.7 | 100.8 | 100.6 | 93.9 | 96.1 | 101.8 | 96.7 | set partner |  |
| 63 | Spiritcaller Greaves (273939) | 90.5 |  |  | 2.9 | 93.4 | 90.8 | 93.4 | 88.2 | 88.9 | 84.2 | 84.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 64 | Greaves of The Five Thunders (227015) | 85.0 |  |  | 7.3 | 92.3 | 89.5 | 92.4 | 87.1 | 87.2 | 83.8 | 83.8 | set partner |  |
| 81 | Boots of Elements (16670) | 72.1 |  |  | 7.1 | 79.2 | 79.4 | 79.3 | 72.0 | 72.6 | 84.3 | 78.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Dreadmist Sandals (16704) | 60.3 |  |  | 7.1 | 67.4 | 65.6 | 67.4 | 64.5 | 65.8 | 61.6 | 62.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Wildheart Boots (16715) | 54.1 |  |  | 12.2 | 66.3 | 64.3 | 66.3 | 63.1 | 63.6 | 61.1 | 61.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Magister's Boots (16682) | 52.7 |  |  | 7.1 | 59.8 | 57.4 | 59.7 | 57.5 | 57.7 | 56.6 | 56.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Defias Enforcer's Prowlers (287021) | 57.2 |  |  |  | 57.2 | 56.2 | 57.2 | 54.9 | 56.4 | 50.8 | 51.1 | unvalued: set not in the sim |  |
| 155 | Devout Sandals (16691) | 46.8 |  |  | 7.1 | 54.0 | 52.0 | 53.9 | 51.5 | 52.0 | 50.2 | 50.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Stormcloth Boots (10039) | 44.3 |  |  |  | 44.3 | 43.2 | 44.4 | 42.6 | 43.4 | 40.7 | 41.0 | unvalued: set not in the sim |  |

## finger (40 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 85.1 |  |  |  | 85.1 | 127.7 | 85.0 | 79.4 | 78.9 | 96.9 | 88.3 | top, current | yes |
| 2 | Warden's Signet of Vigilance (275984) | 108.5 |  |  |  | 108.5 | 84.1 | 109.3 | 102.0 | 114.6 | 119.4 | 105.5 | top, current | yes |
| 3 | Watcher's Signet of Vigilance (275980) | 104.7 |  |  |  | 104.7 | 80.3 | 105.5 | 98.4 | 110.8 | 116.1 | 102.2 | top, guide |  |
| 4 | Drakeclaw Band of Eluding (10795, suffix 1769) | 64.8 |  |  |  | 64.8 | 65.2 | 64.9 | 55.2 | 72.4 | 106.7 | 78.6 | top |  |
| 5 | Tracker's Signet of Vigilance (275975) | 97.7 |  |  |  | 97.7 | 73.5 | 98.5 | 92.2 | 102.8 | 106.6 | 94.8 | top, guide |  |
| 6 | Cutthroat's Signet (272408) | 71.1 |  |  |  | 71.1 | 100.7 | 71.1 | 65.2 | 65.5 | 85.2 | 75.9 | top, guide |  |
| 7 | Band of the Better Half (284716) | 97.2 |  |  |  | 97.2 | 68.6 | 98.1 | 97.2 | 96.0 | 85.6 | 89.8 | top, unvalued: set not in the sim |  |
| 8 | Nordrassil's Ward (279518) | 78.3 |  |  |  | 78.3 | 76.5 | 78.4 | 70.9 | 85.7 | 96.7 | 79.5 | top |  |
| 9 | Initiate's Signet of Vigilance (275971) | 86.9 |  |  |  | 86.9 | 62.9 | 87.7 | 82.4 | 91.0 | 93.8 | 84.1 | top |  |
| 10 | Nighthunt Signet (278547) | 83.7 |  |  |  | 83.7 | 83.6 | 83.7 | 79.6 | 80.6 | 93.0 | 87.3 | top |  |
| 11 | Ring of Root and Star (278506) | 73.9 |  |  |  | 73.9 | 74.3 | 73.9 | 67.6 | 76.6 | 90.9 | 77.9 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 59.4 |  |  |  | 59.4 | 90.5 | 59.4 | 58.4 | 57.1 | 55.7 | 55.8 | top |  |
| 13 | Don Julio's Band (19325) | 62.9 |  |  |  | 62.9 | 88.2 | 62.8 | 57.9 | 59.1 | 60.5 | 60.9 | top |  |
| 14 | Prismatic Band of Eluding (12017, suffix 1772) | 54.9 |  |  |  | 54.9 | 56.0 | 54.9 | 47.4 | 58.2 | 85.8 | 65.9 | top |  |
| 15 | Ring of Violet Diamonds (278921) | 84.0 |  |  |  | 84.0 | 59.5 | 84.8 | 84.6 | 82.8 | 76.6 | 79.8 | top |  |
| 16 | Warden's Signet of Ferocity (275981) | 58.7 |  |  |  | 58.7 | 84.4 | 58.6 | 58.3 | 57.6 | 55.2 | 55.4 | top |  |
| 17 | Ring of Awareness (272409) | 56.7 |  |  |  | 56.7 | 55.1 | 56.7 | 50.3 | 66.1 | 81.9 | 62.4 | top |  |
| 18 | Jungle Ring of Eluding (12016, suffix 1771) | 51.9 |  |  |  | 51.9 | 52.8 | 52.0 | 44.9 | 55.6 | 81.7 | 62.5 | top |  |
| 19 | Watcher's Signet of Ferocity (275976) | 54.7 |  |  |  | 54.7 | 80.5 | 54.7 | 54.4 | 53.6 | 51.5 | 51.7 | top |  |
| 20 | Dark Iron Ring of Eluding (11945, suffix 1766) | 49.0 |  |  |  | 49.0 | 49.7 | 49.0 | 42.3 | 52.9 | 77.7 | 59.1 | top |  |
| 21 | Arctic Ring of Eluding (12014, suffix 1766) | 49.0 |  |  |  | 49.0 | 49.7 | 49.0 | 42.3 | 52.9 | 77.7 | 59.1 | top |  |
| 22 | Swamp Ring of Eluding (12015, suffix 1766) | 49.0 |  |  |  | 49.0 | 49.7 | 49.0 | 42.3 | 52.9 | 77.7 | 59.1 | top |  |
| 23 | Innervating Band (18701) | 61.0 |  |  |  | 61.0 | 64.2 | 61.0 | 54.2 | 56.9 | 75.8 | 66.2 | top |  |
| 24 | Tracker's Signet of Ferocity (275972) | 47.9 |  |  |  | 47.9 | 73.9 | 47.9 | 47.7 | 46.7 | 45.2 | 45.3 | top |  |
| 25 | Ezra's Seal of Authenticity (276396) | 56.5 |  |  |  | 56.5 | 55.2 | 56.6 | 51.9 | 63.0 | 73.5 | 60.3 | top |  |
| 26 | Tarnished Elven Ring (18500) | 44.2 |  |  |  | 44.2 | 73.0 | 44.2 | 40.7 | 39.7 | 55.9 | 49.0 | top |  |
| 27 | Legionnaire's Band (19510) | 60.6 |  |  |  | 60.6 | 62.4 | 60.6 | 55.9 | 58.3 | 72.0 | 65.0 | top |  |
| 28 | Band of the Steadfast Hero (22331) | 52.9 |  |  |  | 52.9 | 51.6 | 53.0 | 47.6 | 60.3 | 71.5 | 56.4 | top |  |
| 29 | Purified Loop (278927) | 55.9 |  |  |  | 55.9 | 54.3 | 55.9 | 50.7 | 61.6 | 70.6 | 57.8 | top |  |
| 31 | Initiate's Signet of Ferocity (275968) | 44.0 |  |  |  | 44.0 | 70.1 | 44.0 | 43.8 | 42.7 | 41.6 | 41.6 | top |  |
| 32 | Dragonslayer's Signet (18403) | 70.0 |  |  |  | 70.0 | 68.9 | 70.0 | 66.4 | 68.8 | 68.6 | 68.2 | top |  |
| 40 | Channeler's Ring (272406) | 44.2 |  |  |  | 44.2 | 69.4 | 44.1 | 44.2 | 41.8 | 44.4 | 44.2 | top |  |
| 41 | Myrmidon's Signet (2246) | 64.9 |  |  |  | 64.9 | 65.7 | 64.9 | 60.9 | 63.6 | 69.2 | 65.1 | top, guide |  |
| 43 | Venomvessel Ring (280015) | 39.2 |  |  |  | 39.2 | 67.9 | 39.2 | 38.4 | 36.9 | 36.5 | 36.6 | top |  |
| 44 | Basaltus' Seal (278269) | 53.4 |  |  |  | 53.4 | 52.3 | 53.4 | 47.9 | 59.4 | 66.8 | 54.2 | top |  |
| 45 | Rune Band of Wizardry (22339) | 40.3 |  |  |  | 40.3 | 66.2 | 40.3 | 40.0 | 38.3 | 38.7 | 38.6 | top |  |
| 52 | Ring of Feral Hunger (279512) | 64.1 |  |  |  | 64.1 | 62.1 | 64.1 | 63.1 | 64.3 | 61.9 | 62.4 | top |  |
| 54 | Warden's Signet of Brilliance (275982) | 60.5 |  |  |  | 60.5 | 58.7 | 60.6 | 54.5 | 57.9 | 57.4 | 58.1 | top |  |
| 87 | Signet of the Soulless Rider (284102) | 24.8 |  |  |  | 24.8 | 37.2 | 24.8 | 25.3 | 24.4 | 25.9 | 25.8 | unvalued: set not in the sim |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 75.3 |  |  |  | 75.3 | 78.7 | 75.5 | 77.2 | 97.4 | 125.8 | 90.1 | top |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 124.5 |  |  | 124.5 | 124.5 | 124.5 | 124.5 | 124.5 | 124.5 | 124.5 | top, current | yes |
| 3 | Frostwolf Insignia Rank 6 (17909) | 57.0 |  |  |  | 57.0 | 55.3 | 57.1 | 49.3 | 68.7 | 98.3 | 70.4 | top, guide: unmodelled use |  |
| 4 | Adaptive Combat Assistant (272437) | 53.6 | 41.8 |  |  | 95.4 | 69.9 | 96.1 | 95.6 | 93.3 | 85.9 | 89.4 | top, current | yes |
| 5 | Eye of the Beast (13968) | 21.9 | 71.7 |  |  | 93.6 | 92.7 | 93.6 | 88.9 | 91.3 | 93.7 | 94.0 | top |  |
| 6 | Blackhand's Breadth (13965) | 21.9 | 71.2 |  |  | 93.1 | 92.3 | 93.1 | 88.4 | 90.8 | 93.3 | 93.5 | top |  |
| 7 | Defender's Grip Stabilizer (272440) | 41.8 |  |  |  | 41.8 | 40.1 | 41.9 | 33.4 | 54.7 | 81.1 | 52.4 | top, guide |  |
| 8 | Seed of Eternity (278208) | 51.1 |  |  |  | 51.1 | 49.6 | 51.2 | 43.8 | 61.0 | 78.7 | 57.0 | top |  |
| 9 | Flamebreak Talisman (280071) | 12.1 | 57.9 |  |  | 70.0 | 73.1 | 70.0 | 77.0 | 74.6 | 73.8 | 71.0 | top |  |
| 10 | Everlook Delivery Bot (274760) | 0.0 | 56.9 |  |  | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | top |  |
| 11 | Golden Banana (270226) | 0.0 | 54.3 |  |  | 54.3 | 54.3 | 54.3 | 54.3 | 54.3 | 54.3 | 54.3 | top |  |
| 12 | Everlook Pathcarver (274759) | 0.0 | 50.9 |  |  | 50.9 | 50.9 | 50.9 | 50.9 | 50.9 | 51.1 | 50.9 | top |  |
| 13 | The Lion Horn of Stormwind (14557) | 25.7 |  |  |  | 25.7 | 24.7 | 25.8 | 20.6 | 33.7 | 49.9 | 32.3 | top |  |
| 14 | Prism of Duality (278304) | 17.9 |  |  |  | 17.9 | 49.9 | 17.8 | 18.5 | 15.8 | 18.1 | 17.8 | top |  |
| 15 | Smotts' Compass (4130) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 24.6 | 34.3 | 49.1 | 35.2 | top |  |
| 16 | Mark of Tyranny (13966) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 24.6 | 34.3 | 49.1 | 35.2 | top, guide |  |
| 17 | Frostwolf Insignia Rank 3 (17906) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 24.6 | 34.3 | 49.1 | 35.2 | top, unvalued: unmodelled use |  |
| 18 | Frostwolf Insignia Rank 4 (17907) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 24.6 | 34.3 | 49.1 | 35.2 | top, unvalued: unmodelled use |  |
| 19 | Frostwolf Insignia Rank 5 (17908) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 24.6 | 34.3 | 49.1 | 35.2 | top, unvalued: unmodelled use |  |
| 20 | Arena Grand Master (19024) | 28.5 |  |  |  | 28.5 | 27.6 | 28.5 | 24.6 | 34.3 | 49.1 | 35.2 | top, unvalued: unmodelled use |  |
| 21 | Heart of Wyrmthalak (22321) | 9.3 | 28.8 |  |  | 38.1 | 40.5 | 38.1 | 43.5 | 41.6 | 41.0 | 38.9 | top |  |
| 22 | Smolderweb's Eye (13213) | 14.9 |  |  |  | 14.9 | 41.5 | 14.9 | 15.4 | 13.2 | 15.2 | 14.9 | top |  |
| 24 | Rune of the Guard Captain (19120) | 17.5 |  |  |  | 17.5 | 35.9 | 17.5 | 18.0 | 16.6 | 17.7 | 17.5 | top |  |
| 25 | Scalding Flamehoof (280074) | 30.6 |  |  |  | 30.6 | 30.7 | 30.5 | 28.5 | 29.4 | 34.4 | 31.9 | top |  |
| 26 | Darkmoon Card: Heroism (19287) | 0.0 | 33.7 |  |  | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | top |  |
| 27 | Smokey's Lighter (13171) | 0.0 | 31.7 |  |  | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | top |  |
| 28 | Second Wind (11819) | 5.2 | 25.1 |  |  | 30.3 | 30.1 | 30.3 | 30.2 | 30.2 | 30.3 | 30.3 | top |  |
| 29 | Hand of Justice (11815) | 6.1 | 23.1 |  |  | 29.1 | 28.9 | 29.2 | 29.3 | 29.4 | 29.1 | 29.1 | top |  |
| 31 | Darkmoon Card: Maelstrom (19289) | 0.0 | 28.0 |  |  | 28.0 | 28.0 | 28.0 | 28.0 | 28.0 | 28.0 | 28.0 | top |  |
| 35 | Defiler's Talisman (20072) | 22.8 |  |  |  | 22.8 | 22.5 | 22.8 | 21.7 | 22.8 | 19.6 | 20.0 | unvalued: unmodelled use |  |
| 37 | Cannonball Runner (13382) | 7.5 |  |  |  | 7.5 | 20.8 | 7.4 | 7.7 | 6.6 | 7.6 | 7.4 | unvalued: unmodelled use |  |
| 38 | Hyper-Radiant Flame Reflector (18638) | 12.8 |  |  |  | 12.8 | 16.1 | 12.8 | 20.3 | 17.7 | 16.9 | 13.9 | unvalued: unmodelled use |  |
| 42 | Defiler's Talisman (21115) | 19.0 |  |  |  | 19.0 | 18.8 | 19.0 | 18.1 | 19.0 | 16.3 | 16.7 | unvalued: unmodelled use |  |
| 54 | Vigilance Charm (18370) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | 11.4 | 11.6 | 11.8 | 11.8 | guide |  |
| 60 | Infernal Lasso (219345) | 7.4 |  |  |  | 7.4 | 7.1 | 7.5 | 7.4 | 7.3 | 7.4 | 7.4 | unvalued: unmodelled use |  |
| 67 | Ankh of Life (1713) | 2.6 |  |  |  | 2.6 | 2.1 | 2.6 | 2.2 | 2.1 | 2.5 | 2.6 | unvalued: unmodelled use |  |
| 75 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 77 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (32 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 680.4 |  |  | 680.4 | 680.4 | 680.4 | 680.4 | 680.4 | 680.4 | 680.4 | top, current | yes |
| 2 | Ironfoe (11684) | 0.0 | 120.9 | 168.9 |  | 289.8 | 289.8 | 289.8 | 289.8 | 289.8 | 289.8 | 289.8 | top, guide |  |
| 3 | Greenhammer (279261) | 61.1 |  | 192.1 |  | 253.2 | 281.4 | 253.1 | 249.4 | 249.2 | 259.4 | 254.2 | top, guide |  |
| 4 | Deepscar Knucklebreaker (278555) | 44.7 |  | 226.0 |  | 270.7 | 269.6 | 270.7 | 267.4 | 269.9 | 267.3 | 267.9 | top |  |
| 5 | Dreadmire Hatchet (278227) | 36.8 |  | 229.3 |  | 266.1 | 265.4 | 266.1 | 265.3 | 266.7 | 263.5 | 263.9 | top |  |
| 6 | Deathbringer (17068) | 0.0 | 17.0 | 240.2 |  | 257.2 | 257.2 | 257.2 | 257.2 | 257.2 | 257.2 | 257.2 | top |  |
| 7 | Bagh Nakh (250618) | 47.6 |  | 183.6 |  | 231.2 | 234.0 | 231.2 | 225.5 | 227.6 | 244.8 | 236.3 | top |  |
| 8 | Stormwraith's Talon (278220) | 57.0 |  | 169.3 |  | 226.3 | 226.9 | 226.2 | 220.1 | 223.4 | 229.2 | 225.9 | top |  |
| 9 | Eskhandar's Right Claw (18203) | 0.0 | 63.0 | 155.0 | 6.8 | 224.9 | 224.9 | 224.9 | 224.9 | 224.9 | 224.9 | 224.9 | top |  |
| 10 | Darkspear Skirmisher's Bludgeon (272091) | 30.2 |  | 192.7 |  | 222.9 | 222.4 | 222.9 | 221.8 | 223.1 | 219.5 | 219.9 | top |  |
| 11 | Mass of McGowan (13006) | 30.0 |  | 187.2 |  | 217.2 | 216.7 | 217.2 | 216.7 | 217.8 | 215.3 | 215.7 | top |  |
| 12 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 77.8 |  | 136.2 |  | 214.0 | 210.8 | 214.2 | 212.6 | 212.8 | 212.5 | 212.6 | top |  |
| 13 | Axe of the Deep Woods (811) | 0.0 | 29.5 | 183.5 |  | 212.9 | 212.9 | 212.9 | 212.9 | 212.9 | 212.9 | 212.9 | top |  |
| 14 | Frostbite (19103) | 16.5 |  | 191.7 |  | 208.2 | 207.7 | 208.2 | 208.8 | 209.1 | 209.4 | 209.4 | top |  |
| 15 | Bandalar's Grasp (278209) | 110.4 |  | 98.1 |  | 208.5 | 204.0 | 209.1 | 206.2 | 206.7 | 205.7 | 206.0 | top |  |
| 16 | The Tangleclaw (278668) | 125.7 |  | 76.1 |  | 201.8 | 196.6 | 202.4 | 200.4 | 199.3 | 200.6 | 200.8 | top |  |
| 17 | Beastbreaker (278222) | 22.4 |  | 177.4 |  | 199.8 | 199.3 | 199.8 | 199.4 | 200.1 | 197.9 | 198.1 | top |  |
| 18 | Hurley's Tankard (18044) | 38.1 |  | 153.9 |  | 192.0 | 192.7 | 192.0 | 188.7 | 190.4 | 194.5 | 191.6 | top |  |
| 19 | Ripsaw (9478) | 5.1 | 64.1 | 124.7 |  | 193.9 | 193.7 | 193.9 | 194.0 | 194.1 | 193.9 | 193.9 | top |  |
| 20 | Willey's Back Scratcher (22404) | 30.9 |  | 162.1 |  | 193.0 | 192.5 | 193.0 | 192.1 | 193.3 | 189.8 | 190.2 | top |  |
| 21 | Lightcrest Hammer (276419) | 0.0 | 49.7 | 139.9 |  | 189.6 | 189.6 | 189.6 | 189.6 | 189.6 | 189.6 | 189.6 | top |  |
| 35 | Demonfork (12621) | 0.0 |  | 171.7 |  | 171.7 | 171.7 | 171.7 | 171.7 | 171.7 | 171.7 | 171.7 | unvalued: unmodelled chance on hit |  |
| 55 | Hand of Edward the Odd (2243) | 105.3 | 1.0 | 49.2 |  | 155.5 | 150.3 | 155.9 | 153.9 | 153.3 | 155.5 | 155.5 | guide |  |
| 70 | Masterwork Stormhammer (12794) | 0.0 | 14.7 | 121.7 |  | 136.5 | 136.5 | 136.5 | 136.5 | 136.5 | 136.5 | 136.5 | guide |  |
| 72 | Serenity (12781) | 0.0 |  | 131.7 |  | 131.7 | 131.7 | 131.7 | 131.7 | 131.7 | 131.7 | 131.7 | unvalued: unmodelled chance on hit |  |
| 87 | Hurd Smasher (13198) | 0.0 |  | 115.7 |  | 115.7 | 115.7 | 115.7 | 115.7 | 115.7 | 115.7 | 115.7 | unvalued: unmodelled chance on hit |  |
| 96 | Fist of Stone (17733) | 22.0 |  | 88.9 |  | 110.8 | 110.4 | 110.8 | 109.6 | 110.6 | 107.9 | 108.3 | unvalued: unmodelled chance on hit |  |
| 102 | Fist of the Damned (10804) | 6.4 |  | 94.8 |  | 101.2 | 100.9 | 101.2 | 99.9 | 103.2 | 107.2 | 102.8 | unvalued: unmodelled chance on hit |  |
| 107 | Fist of Stone (17943) | 4.8 |  | 89.4 |  | 94.3 | 94.2 | 94.3 | 93.8 | 93.7 | 93.4 | 93.3 | unvalued: unmodelled chance on hit |  |
| 146 | Keris of Zul'Serak (12582) | 0.0 | 5.2 | 24.5 |  | 29.7 | 29.7 | 29.7 | 29.7 | 29.7 | 29.7 | 29.7 | guide |  |
| 163 | Enchanted Azsharite Felbane Dagger (10697) | 9.1 |  | -7.0 |  | 2.1 | 1.7 | 2.1 | 2.3 | 2.5 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 165 | Julie's Dagger (6660) | 0.0 |  | -0.8 |  | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | -0.8 | unvalued: unmodelled chance on hit |  |

## offhand (59 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 380.3 |  |  |  | 380.3 | 376.7 | 380.4 | 349.5 | 370.3 | 419.3 | 395.5 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 342.7 |  |  |  | 342.7 | 339.4 | 342.8 | 313.3 | 332.7 | 383.0 | 359.5 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 371.3 |  |  |  | 371.3 | 381.0 | 371.3 | 348.1 | 347.9 | 371.8 | 375.1 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 364.6 |  |  |  | 364.6 | 361.4 | 364.7 | 336.6 | 340.3 | 364.6 | 368.3 | top, top shield, guide |  |
| 5 | Draconian Deflector (12602) | 316.6 |  |  |  | 316.6 | 315.3 | 316.7 | 294.2 | 310.1 | 352.4 | 332.1 | top, top shield |  |
| 6 | The Immovable Object (19321) | 312.3 |  |  |  | 312.3 | 312.1 | 312.3 | 295.0 | 298.0 | 344.4 | 351.8 | top, top shield |  |
| 7 | Observer's Shield (18485) | 306.7 |  |  |  | 306.7 | 330.6 | 306.5 | 287.9 | 286.0 | 309.4 | 312.0 | top, top shield |  |
| 8 | Barrier Shield (18499) | 256.7 |  |  |  | 256.7 | 251.4 | 256.7 | 258.0 | 268.0 | 326.5 | 305.6 | top, top shield |  |
| 9 | Crest of Supremacy (10835) | 301.9 |  |  |  | 301.9 | 300.4 | 301.9 | 278.8 | 288.3 | 326.4 | 314.1 | top, top shield |  |
| 10 | Intricately Runed Shield (18696) | 285.4 |  |  |  | 285.4 | 285.1 | 285.4 | 270.0 | 272.3 | 317.6 | 324.5 | top, top shield |  |
| 11 | Bloodfur Bulwark (280063) | 266.8 |  |  |  | 266.8 | 260.8 | 266.8 | 266.4 | 276.7 | 323.8 | 301.7 | top, top shield |  |
| 12 | Antique Bulwark (281637) | 296.1 |  |  |  | 296.1 | 293.5 | 296.2 | 272.3 | 286.5 | 320.7 | 306.0 | top, top shield |  |
| 13 | Masterwork Shield of Agility (10271, suffix 358) | 290.7 |  |  |  | 290.7 | 292.9 | 290.6 | 267.3 | 269.4 | 315.7 | 308.0 | top |  |
| 13 | Masterwork Shield of Blocking (10271, suffix 1678) | 241.2 |  |  |  | 241.2 | 228.6 | 241.2 | 256.5 | 273.6 | 319.8 | 267.5 | top |  |
| 13 | Masterwork Shield of the Monkey (10271, suffix 612) | 295.0 |  |  |  | 295.0 | 296.0 | 295.0 | 272.7 | 275.1 | 311.7 | 307.6 | top |  |
| 14 | Hyperion Shield of Agility (10367, suffix 358) | 290.7 |  |  |  | 290.7 | 292.9 | 290.6 | 267.3 | 269.4 | 315.7 | 308.0 | top |  |
| 14 | Hyperion Shield of Blocking (10367, suffix 1677) | 241.2 |  |  |  | 241.2 | 228.6 | 241.2 | 256.5 | 273.6 | 319.8 | 267.5 | top |  |
| 14 | Hyperion Shield of the Monkey (10367, suffix 612) | 295.0 |  |  |  | 295.0 | 296.0 | 295.0 | 272.7 | 275.1 | 311.7 | 307.6 | top |  |
| 15 | Exalted Shield of Agility (14982, suffix 358) | 290.7 |  |  |  | 290.7 | 292.9 | 290.6 | 267.3 | 269.4 | 315.7 | 308.0 | top |  |
| 15 | Exalted Shield of Blocking (14982, suffix 1678) | 241.2 |  |  |  | 241.2 | 228.6 | 241.2 | 256.5 | 273.6 | 319.8 | 267.5 | top |  |
| 15 | Exalted Shield of the Monkey (14982, suffix 612) | 295.0 |  |  |  | 295.0 | 296.0 | 295.0 | 272.7 | 275.1 | 311.7 | 307.6 | top |  |
| 16 | Raptorscale Bulwark (280014) | 297.8 |  |  |  | 297.8 | 295.8 | 297.9 | 277.6 | 284.2 | 316.8 | 311.3 | top, top shield |  |
| 17 | Triumphant Shield of Agility (15687, suffix 358) | 290.7 |  |  |  | 290.7 | 292.9 | 290.6 | 267.3 | 269.4 | 315.7 | 308.0 | top |  |
| 17 | Triumphant Shield of the Monkey (15687, suffix 614) | 296.9 |  |  |  | 296.9 | 297.9 | 296.8 | 274.5 | 277.0 | 313.3 | 309.2 | top |  |
| 18 | Mercurial Guard of Blocking (10158, suffix 1678) | 237.5 |  |  |  | 237.5 | 224.9 | 237.5 | 253.0 | 270.1 | 315.5 | 263.1 | top |  |
| 18 | Mercurial Guard of the Monkey (10158, suffix 612) | 291.3 |  |  |  | 291.3 | 292.3 | 291.3 | 269.2 | 271.6 | 307.4 | 303.2 | top |  |
| 19 | Darrowshire Strongguard (14002) | 296.8 |  |  |  | 296.8 | 294.6 | 296.8 | 274.1 | 283.0 | 315.5 | 307.5 | top |  |
| 20 | Sacred Protector (16998) | 304.9 |  |  |  | 304.9 | 302.5 | 304.9 | 284.8 | 286.1 | 305.9 | 309.2 | top, top shield |  |
| 21 | Avalanchion's Stony Hide (18673) | 285.6 |  |  |  | 285.6 | 284.8 | 285.6 | 268.3 | 270.6 | 301.7 | 307.0 | top |  |
| 22 | Skullflame Shield (1168) | 285.1 | 15.0 |  |  | 300.1 | 300.3 | 300.1 | 284.3 | 282.7 | 305.7 | 306.8 | top, top shield, guide |  |
| 23 | A Bigger Shield (260210) | 284.6 |  |  |  | 284.6 | 284.1 | 284.6 | 261.6 | 269.6 | 306.7 | 295.9 | top |  |
| 24 | Rattlecage Buckler (14528) | 297.9 |  |  |  | 297.9 | 295.3 | 297.9 | 278.5 | 278.9 | 301.1 | 304.1 | top |  |
| 27 | Draconian Aegis of the Legion (22336) | 295.5 |  |  |  | 295.5 | 293.2 | 295.6 | 276.0 | 276.6 | 299.3 | 302.4 | top |  |
| 31 | Dreadguard's Protector (18756) | 290.8 |  |  |  | 290.8 | 288.6 | 290.8 | 272.6 | 273.4 | 295.8 | 298.8 | top |  |
| 35 | Blackskull Shield (1169) | 291.2 |  |  |  | 291.2 | 266.4 | 291.9 | 273.6 | 271.6 | 279.5 | 284.5 | top |  |
| 92 | Tome of Knowledge (13385) | 59.4 |  |  |  | 59.4 | 60.1 | 59.3 | 55.5 | 57.3 | 67.0 | 62.0 | top held |  |
| 93 | High Councillor's Scepter of Agility (15941, suffix 358) | 46.9 |  |  |  | 46.9 | 50.4 | 46.9 | 40.5 | 42.4 | 65.2 | 54.6 | top held |  |
| 93 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 53.1 |  |  |  | 53.1 | 55.3 | 53.1 | 47.7 | 50.0 | 62.8 | 55.8 | top held |  |
| 94 | Master's Rod of Agility (15942, suffix 358) | 46.9 |  |  |  | 46.9 | 50.4 | 46.9 | 40.5 | 42.4 | 65.2 | 54.6 | top held |  |
| 94 | Master's Rod of the Monkey (15942, suffix 614) | 53.1 |  |  |  | 53.1 | 55.3 | 53.1 | 47.7 | 50.0 | 62.8 | 55.8 | top held |  |
| 95 | Eternal Rod of Agility (15989, suffix 358) | 46.9 |  |  |  | 46.9 | 50.4 | 46.9 | 40.5 | 42.4 | 65.2 | 54.6 | top held |  |
| 95 | Eternal Rod of the Monkey (15989, suffix 614) | 53.1 |  |  |  | 53.1 | 55.3 | 53.1 | 47.7 | 50.0 | 62.8 | 55.8 | top held |  |
| 96 | Elegant Scepter of Agility (15940, suffix 267) | 44.0 |  |  |  | 44.0 | 47.3 | 44.0 | 37.9 | 39.8 | 61.1 | 51.2 | top held |  |
| 96 | Elegant Scepter of the Monkey (15940, suffix 611) | 48.3 |  |  |  | 48.3 | 50.3 | 48.3 | 43.3 | 45.5 | 57.1 | 50.8 | top held |  |
| 97 | Bonecaster's Star of Agility (15986, suffix 267) | 44.0 |  |  |  | 44.0 | 47.3 | 44.0 | 37.9 | 39.8 | 61.1 | 51.2 | top held |  |
| 97 | Bonecaster's Star of the Monkey (15986, suffix 611) | 48.3 |  |  |  | 48.3 | 50.3 | 48.3 | 43.3 | 45.5 | 57.1 | 50.8 | top held |  |
| 98 | Astral Orb of Agility (15987, suffix 267) | 44.0 |  |  |  | 44.0 | 47.3 | 44.0 | 37.9 | 39.8 | 61.1 | 51.2 | top held |  |
| 98 | Astral Orb of the Monkey (15987, suffix 611) | 48.3 |  |  |  | 48.3 | 50.3 | 48.3 | 43.3 | 45.5 | 57.1 | 50.8 | top held |  |
| 99 | Resplendent Orb of Agility (15988, suffix 267) | 44.0 |  |  |  | 44.0 | 47.3 | 44.0 | 37.9 | 39.8 | 61.1 | 51.2 | top held |  |
| 100 | Despair's End (278405) | 57.4 |  |  |  | 57.4 | 55.7 | 57.4 | 55.7 | 56.8 | 53.8 | 54.2 | top held |  |
| 102 | Councillor's Scepter of Agility (15939, suffix 212) | 41.0 |  |  |  | 41.0 | 44.1 | 41.0 | 35.4 | 37.1 | 57.1 | 47.8 | top held |  |
| 104 | Arachnidian Branch of Agility (15985, suffix 212) | 41.0 |  |  |  | 41.0 | 44.1 | 41.0 | 35.4 | 37.1 | 57.1 | 47.8 | top held |  |
| 105 | Ancient Cornerstone Grimoire (17067) | 56.2 |  |  |  | 56.2 | 53.9 | 56.3 | 54.7 | 55.1 | 54.1 | 54.4 | top held, unvalued: unmodelled use |  |
| 106 | Scepter of Interminable Focus (22329) | 43.1 |  |  |  | 43.1 | 54.5 | 43.0 | 38.1 | 39.2 | 43.2 | 43.4 | top held |  |
| 110 | Skull of Burning Shadows (13524) | 22.0 |  |  |  | 22.0 | 50.5 | 22.0 | 26.6 | 23.0 | 24.5 | 22.6 | top held |  |
| 111 | Tome of the Darkspear Prophecy (272087) | 50.1 |  |  |  | 50.1 | 49.0 | 50.1 | 48.3 | 49.8 | 45.7 | 46.2 | top held |  |
| 119 | Book of the Dead (13353) | 39.8 |  |  |  | 39.8 | 38.0 | 39.7 | 38.3 | 38.8 | 37.6 | 37.9 | unvalued: unmodelled use |  |
| 141 | Furbolg Medicine Pouch (16768) | 19.0 |  |  |  | 19.0 | 18.8 | 19.0 | 18.1 | 19.0 | 16.3 | 16.7 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -33.0 |  |  |  | -33.0 | -37.4 | -33.0 | -27.7 | -29.8 | -50.3 | -40.2 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 15.6 |  |  | 15.6 | 15.6 | 15.6 | 15.6 | 15.6 | 15.6 | 15.6 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

