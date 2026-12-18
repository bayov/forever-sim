# Shortlist: shaman_warden_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2d61a4dfa199e6f41609`, in 11m58s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.5% (above 8% hit), Defense 374.0 (below 440 Defense), miss+dodge+parry+block 64.2% (below uncrushable).

Final set: hit 10.5% (above 8% hit), Defense 388.0 (below 440 Defense), miss+dodge+parry+block 63.0% (below uncrushable).

Weights per point (the six largest):

- current: Parry 35.4978, Dodge 34.1180, MeleeHaste 20.3731, Expertise 16.6777, Crit 15.9267, Block 14.8744
- below 8% hit: Hit 37.3170, Parry 33.4291, Dodge 31.7996, Expertise 14.6379, Crit 13.9516, Block 12.9141
- above 8% hit: Parry 36.4177, Dodge 34.0381, Expertise 22.0800, MeleeHaste 21.3564, Crit 15.8709, Block 14.8744
- below 440 Defense: Parry 24.6365, Dodge 23.6787, Expertise 19.2471, Crit 13.3949, Hit 12.3381, MeleeHaste 10.2449
- above 440 Defense: Parry 36.3784, Dodge 34.5846, Expertise 19.9206, Crit 17.4513, MeleeHaste 12.8392, Hit 12.4948
- below uncrushable: Parry 42.9483, Dodge 42.3436, Crit 16.4436, Hit 13.5970, Block 13.3462, MeleeHaste 11.6061
- above uncrushable: Parry 34.4200, Dodge 33.9266, Expertise 23.5686, Crit 18.2693, MeleeHaste 15.0788, Hit 13.6038

## head (36 of 1923 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 232.6 |  |  |  | 232.6 | 264.2 | 226.1 | 166.8 | 212.6 | 184.8 | 195.4 | top, current |  |
| 2 | Mask of Festering Madness (278237) | 182.0 |  |  |  | 182.0 | 210.4 | 176.6 | 127.9 | 160.5 | 143.5 | 153.2 | top |  |
| 3 | Howling Peak Helm (279515) | 202.7 |  |  |  | 202.7 | 203.4 | 200.5 | 145.7 | 186.3 | 156.7 | 168.0 | top |  |
| 4 | Mask of the Dreadmother (278936) | 191.8 |  |  |  | 191.8 | 200.8 | 191.4 | 133.4 | 189.0 | 163.7 | 160.5 | top |  |
| 5 | Helm of Narv (2245) | 191.8 |  |  |  | 191.8 | 197.9 | 191.2 | 139.8 | 179.3 | 139.3 | 155.9 | top, guide |  |
| 6 | Spiritcaller Headdress (280963) | 160.2 |  |  | 4.7 | 164.9 | 197.7 | 160.5 | 140.3 | 162.6 | 127.2 | 147.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Outlaw's Collar (279253) | 193.4 |  |  |  | 193.4 | 192.3 | 192.3 | 138.8 | 177.9 | 147.9 | 162.5 | top |  |
| 8 | Roostkeeper's Visage (278273) | 179.4 |  |  |  | 179.4 | 192.1 | 185.2 | 139.5 | 188.9 | 150.7 | 161.1 | top |  |
| 9 | Thaloruun, Crown of the Wild King (278488) | 187.2 |  |  |  | 187.2 | 182.9 | 191.4 | 142.4 | 180.3 | 151.6 | 172.6 | top |  |
| 10 | Helm of the Murkwatch (278417) | 150.8 |  |  |  | 150.8 | 189.8 | 146.7 | 131.1 | 153.8 | 115.7 | 133.5 | top |  |
| 11 | Starsong Circlet (278457) | 138.6 |  |  |  | 138.6 | 187.6 | 131.5 | 120.4 | 133.1 | 111.2 | 126.0 | top |  |
| 12 | Beaststalker's Cap (16677) | 170.7 |  |  | 8.8 | 179.5 | 181.9 | 178.0 | 132.7 | 167.8 | 137.7 | 149.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Dinofrill Casque (280019) | 177.7 |  |  |  | 177.7 | 180.2 | 176.8 | 129.4 | 168.7 | 134.2 | 149.6 | top, guide |  |
| 14 | Spiritcaller Crown (280957) | 159.6 |  |  | 7.4 | 167.1 | 175.8 | 171.5 | 147.6 | 172.6 | 127.0 | 154.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Helmet of Ten Storms (16947) | 164.7 |  |  |  | 164.7 | 174.3 | 164.8 | 141.8 | 166.0 | 121.1 | 149.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mask of the Unforgiven (13404) | 118.0 |  |  |  | 118.0 | 173.0 | 112.0 | 93.8 | 124.6 | 109.7 | 110.7 | top |  |
| 17 | Savage Gladiator Helm (11729) | 151.1 |  |  | 9.3 | 160.4 | 166.6 | 160.1 | 121.3 | 152.7 | 118.1 | 132.6 | top, guide |  |
| 18 | Warbear Helm (252485) | 161.1 |  |  |  | 161.1 | 166.2 | 160.9 | 118.9 | 148.4 | 116.8 | 130.4 | top |  |
| 19 | Backwood Helm (18421) | 165.1 |  |  |  | 165.1 | 164.6 | 163.4 | 120.2 | 157.6 | 130.7 | 141.8 | top, guide |  |
| 20 | Black Dragonscale Helm (252605) | 161.6 |  |  |  | 161.6 | 158.2 | 159.2 | 122.5 | 154.1 | 137.5 | 144.6 | top |  |
| 22 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 152.3 |  |  |  | 152.3 | 154.8 | 151.1 | 106.7 | 140.9 | 113.1 | 123.8 | top |  |
| 23 | Phantomspeaker Mask (278450) | 146.4 |  |  |  | 146.4 | 153.6 | 146.0 | 126.3 | 152.6 | 112.8 | 131.7 | top |  |
| 24 | Face of The Five Thunders (227021) | 137.8 |  |  | 8.8 | 146.5 | 152.7 | 146.0 | 125.7 | 151.3 | 117.3 | 133.9 | top |  |
| 26 | Shadowcraft Cap (16707) | 140.8 |  |  | 8.8 | 149.5 | 149.5 | 148.1 | 105.9 | 135.7 | 114.8 | 122.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Shapeshifter's Helm (270117) | 144.2 |  |  |  | 144.2 | 146.0 | 142.8 | 96.7 | 137.4 | 127.2 | 121.2 | top |  |
| 31 | Spiritcaller Helmet (280951) | 134.7 |  |  | 2.4 | 137.1 | 144.9 | 135.4 | 113.7 | 140.7 | 101.0 | 118.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 32 | Coif of The Five Thunders (227002) | 131.9 |  |  | 8.8 | 140.6 | 144.7 | 139.4 | 123.1 | 143.1 | 114.6 | 131.0 | top |  |
| 36 | Crown of The Five Thunders (227013) | 125.9 |  |  | 8.8 | 134.6 | 140.5 | 134.2 | 116.7 | 140.7 | 106.0 | 122.4 | set partner |  |
| 53 | Coif of Elements (16667) | 107.2 |  |  | 9.2 | 116.4 | 123.6 | 116.0 | 103.2 | 120.9 | 90.9 | 103.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Defias Enforcer's Mask (287019) | 93.5 |  |  |  | 93.5 | 97.9 | 99.6 | 81.8 | 95.7 | 63.9 | 86.6 | unvalued: set not in the sim |  |
| 107 | Wildheart Cowl (16720) | 69.7 |  |  | 11.9 | 81.6 | 85.5 | 81.1 | 74.3 | 84.2 | 65.5 | 73.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Mask (16698) | 73.1 |  |  | 9.2 | 82.3 | 85.5 | 81.8 | 75.4 | 81.4 | 64.9 | 73.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Crown (16693) | 66.1 |  |  | 9.2 | 75.3 | 78.2 | 74.9 | 69.4 | 75.0 | 59.5 | 66.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Magister's Crown (16686) | 63.2 |  |  | 9.2 | 72.4 | 74.8 | 72.0 | 68.7 | 71.2 | 59.7 | 66.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Twilight Cultist Cowl (20408) | 10.0 |  |  |  | 10.0 | 11.2 | 10.0 | 8.1 | 11.3 | 7.2 | 8.8 | unvalued: set not in the sim |  |
| 182 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 85.9 |  |  |  | 85.9 | 123.7 | 80.2 | 62.6 | 75.1 | 71.5 | 73.4 | top |  |
| 2 | Oath of Elune (278538) | 103.1 |  |  |  | 103.1 | 106.6 | 103.5 | 74.4 | 104.4 | 100.4 | 91.1 | top, current |  |
| 3 | Locket of Forbidden Love (279498) | 97.5 |  |  |  | 97.5 | 91.1 | 102.2 | 76.7 | 93.9 | 78.9 | 95.6 | top |  |
| 4 | Skywarden Pendant (278298) | 77.3 |  |  |  | 77.3 | 98.0 | 73.1 | 53.8 | 67.5 | 66.8 | 67.5 | top |  |
| 5 | Horn of Ve'han (275736) | 60.9 |  |  |  | 60.9 | 97.2 | 57.1 | 46.7 | 63.1 | 58.9 | 55.0 | top |  |
| 6 | Talisman of Evasion (13177) | 84.0 |  |  |  | 84.0 | 81.9 | 83.1 | 50.9 | 83.9 | 95.7 | 76.7 | top, guide |  |
| 7 | Onyxia Tooth Pendant (18404) | 70.8 |  |  |  | 70.8 | 92.8 | 67.2 | 53.8 | 65.6 | 61.5 | 65.0 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 91.9 |  |  |  | 91.9 | 88.1 | 90.6 | 58.6 | 76.7 | 73.6 | 73.7 | top, guide |  |
| 9 | Great Bear's Mark (278323) | 83.1 |  |  |  | 83.1 | 86.7 | 89.0 | 68.1 | 87.8 | 69.0 | 79.4 | top |  |
| 10 | Gorget of Remorse (278475) | 68.6 |  |  |  | 68.6 | 82.1 | 73.7 | 63.6 | 69.5 | 50.5 | 68.9 | top |  |
| 11 | Evil Eye Pendant (18381) | 76.5 |  |  |  | 76.5 | 74.9 | 75.1 | 41.8 | 71.8 | 77.9 | 64.4 | top, guide |  |
| 12 | Sentinel's Medallion (19538) | 73.1 |  |  |  | 73.1 | 70.1 | 72.0 | 46.2 | 60.4 | 56.5 | 57.5 | top |  |
| 13 | Star of Mystaria (12103) | 39.1 |  |  |  | 39.1 | 72.3 | 35.0 | 36.1 | 38.1 | 33.6 | 36.4 | top |  |
| 14 | Verek's Collar (11755) | 66.9 |  |  |  | 66.9 | 67.4 | 67.0 | 47.3 | 68.7 | 72.2 | 61.8 | top, guide |  |
| 15 | Everstaring Abomination Eye (284097) | 45.0 |  |  |  | 45.0 | 72.0 | 42.1 | 38.4 | 42.9 | 33.6 | 38.6 | top |  |
| 16 | Whisperchain Amulet (278453) | 66.5 |  |  |  | 66.5 | 68.2 | 66.9 | 56.4 | 60.3 | 47.3 | 62.6 | top |  |
| 17 | Prismatic Pendant of Eluding (12048, suffix 1772) | 63.2 |  |  |  | 63.2 | 58.0 | 62.3 | 39.6 | 57.3 | 67.2 | 57.1 | top |  |
| 18 | Pendant of Celerity (22340) | 44.9 |  |  |  | 44.9 | 66.5 | 40.9 | 30.0 | 37.7 | 41.2 | 39.3 | top |  |
| 19 | Nacreous Shell Necklace (22403) | 40.4 |  |  |  | 40.4 | 66.1 | 37.1 | 37.7 | 38.7 | 35.0 | 37.8 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 65.6 |  |  |  | 65.6 | 65.9 | 65.3 | 46.5 | 57.4 | 48.7 | 52.4 | top |  |
| 21 | Jungle Necklace of Eluding (12046, suffix 1769) | 60.0 |  |  |  | 60.0 | 55.1 | 59.2 | 37.8 | 54.8 | 64.4 | 54.5 | top |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 57.2 |  |  |  | 57.2 | 63.0 | 57.3 | 35.7 | 64.3 | 62.8 | 50.1 | top |  |
| 23 | Shockseed Amulet (278546) | 63.3 |  |  |  | 63.3 | 62.4 | 62.5 | 52.2 | 59.5 | 50.5 | 58.5 | top |  |
| 25 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 56.7 |  |  |  | 56.7 | 52.2 | 56.0 | 36.0 | 52.2 | 61.7 | 51.9 | top |  |
| 26 | Swamp Pendant of Eluding (12045, suffix 1768) | 56.7 |  |  |  | 56.7 | 52.2 | 56.0 | 36.0 | 52.2 | 61.7 | 51.9 | top |  |
| 28 | Arctic Pendant of Eluding (12044, suffix 1764) | 53.5 |  |  |  | 53.5 | 49.3 | 52.9 | 34.3 | 49.7 | 58.9 | 49.4 | top |  |
| 29 | Sentinel's Medallion (19539) | 58.4 |  |  |  | 58.4 | 56.1 | 57.6 | 37.0 | 48.3 | 45.2 | 46.0 | top |  |
| 30 | Eskhandar's Collar (18205) | 51.3 |  |  | 5.1 | 56.4 | 57.0 | 56.7 | 47.5 | 55.7 | 45.5 | 51.8 | top |  |
| 32 | Granite Necklace of Eluding (12036, suffix 1760) | 50.3 |  |  |  | 50.3 | 46.4 | 49.8 | 32.5 | 47.2 | 56.1 | 46.8 | top |  |
| 34 | Obsidian Pendant of Eluding (12035, suffix 1760) | 50.3 |  |  |  | 50.3 | 46.4 | 49.8 | 32.5 | 47.2 | 56.1 | 46.8 | top |  |
| 41 | Riptide Pendant (278933) | 50.5 |  |  |  | 50.5 | 51.0 | 50.9 | 42.2 | 50.6 | 41.8 | 47.2 | top |  |
| 42 | Umbrinoth's Heart (278913) | 46.2 |  |  |  | 46.2 | 47.8 | 45.8 | 41.6 | 44.6 | 35.0 | 39.8 | top |  |
| 44 | Lady Maye's Pendant (14558) | 44.1 |  |  |  | 44.1 | 45.4 | 43.9 | 41.4 | 41.6 | 34.7 | 39.0 | top |  |
| 73 | Lei of Lilies (1315) | 25.8 |  |  |  | 25.8 | 27.4 | 25.7 | 20.9 | 25.2 | 16.1 | 19.9 | unvalued: unmodelled use |  |

## shoulder (37 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 176.0 |  |  |  | 176.0 | 205.8 | 171.2 | 132.0 | 166.2 | 139.0 | 150.1 | top |  |
| 2 | Theramore Epaulets (271956) | 182.3 |  |  |  | 182.3 | 179.6 | 180.2 | 124.8 | 168.8 | 144.9 | 154.2 | top | yes |
| 3 | Highlander's Chain Pauldrons (20055) | 170.6 |  |  | 6.2 | 176.8 | 179.1 | 175.3 | 131.0 | 165.2 | 136.3 | 147.8 | top |  |
| 4 | Mantle of the Greatstag (278212) | 168.5 |  |  |  | 168.5 | 177.6 | 168.2 | 115.7 | 168.8 | 147.6 | 141.5 | top |  |
| 5 | Skullforged Pauldrons (278925) | 167.1 |  |  |  | 167.1 | 168.0 | 165.2 | 121.1 | 156.0 | 130.8 | 140.1 | top |  |
| 6 | Pauldrons of the Hollow God (278431) | 120.7 |  |  |  | 120.7 | 164.8 | 115.6 | 108.1 | 125.0 | 98.7 | 111.4 | top |  |
| 7 | Spaulders of Lost Paths (278421) | 134.8 |  |  |  | 134.8 | 159.3 | 130.6 | 95.7 | 121.4 | 105.9 | 112.3 | top |  |
| 8 | Highlander's Leather Shoulders (20059) | 149.0 |  |  | 6.2 | 155.2 | 157.8 | 154.2 | 111.9 | 144.8 | 119.1 | 128.7 | top |  |
| 9 | Theramore Pauldrons (271955) | 156.2 |  |  |  | 156.2 | 150.5 | 154.1 | 103.7 | 139.3 | 126.1 | 131.2 | top |  |
| 10 | Highlander's Mail Pauldrons (20056) | 146.7 |  |  | 3.9 | 150.6 | 155.2 | 148.9 | 115.6 | 146.2 | 114.7 | 127.9 | top |  |
| 11 | Spiritcaller Spaulders (280956) | 140.3 |  |  | 7.4 | 147.7 | 154.5 | 153.8 | 132.4 | 154.6 | 111.7 | 140.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Twin Fang Mantle (278660) | 134.4 |  |  |  | 134.4 | 148.6 | 132.1 | 101.4 | 124.9 | 106.4 | 113.9 | top |  |
| 13 | Highlander's Lizardhide Shoulders (20060) | 138.1 |  |  | 3.9 | 142.0 | 146.3 | 141.4 | 108.8 | 135.6 | 108.5 | 119.6 | top |  |
| 14 | Pauldrons of The Five Thunders (227003) | 104.0 |  |  | 8.8 | 112.7 | 144.0 | 109.3 | 100.0 | 116.2 | 91.2 | 102.9 | top |  |
| 15 | Spiritcaller Mantle (280962) | 132.3 |  |  | 4.7 | 137.0 | 143.4 | 136.8 | 117.7 | 141.3 | 107.1 | 124.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Shoulders (277117) | 98.7 |  |  | 9.3 | 108.0 | 140.7 | 105.5 | 91.7 | 110.5 | 82.8 | 95.2 | top |  |
| 17 | Stratholme Militia Shoulderguard (18742) | 139.8 |  |  |  | 139.8 | 139.2 | 138.0 | 95.7 | 127.9 | 109.0 | 115.3 | top |  |
| 18 | Beaststalker's Mantle (16679) | 125.2 |  |  | 8.8 | 133.9 | 138.1 | 133.2 | 102.1 | 128.8 | 100.7 | 112.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Bone Golem Shoulders (18686) | 135.6 |  |  |  | 135.6 | 136.0 | 134.1 | 96.3 | 125.9 | 105.9 | 113.0 | top, guide |  |
| 20 | Spiritcaller Spaulders (273934) | 115.3 |  |  | 7.4 | 122.7 | 131.4 | 123.0 | 104.9 | 124.8 | 92.4 | 107.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Gravesilk Mantle (278942) | 123.4 |  |  |  | 123.4 | 131.3 | 122.3 | 101.8 | 125.4 | 89.1 | 105.7 | top |  |
| 22 | Golem Fitted Pauldrons (22212) | 127.8 |  |  |  | 127.8 | 131.2 | 127.1 | 93.5 | 120.3 | 94.5 | 105.0 | top |  |
| 23 | Demondash Spaulders (18320) | 126.0 |  |  |  | 126.0 | 129.1 | 125.2 | 90.3 | 119.0 | 94.8 | 104.0 | top |  |
| 25 | Shadowcraft Spaulders (16708) | 115.9 |  |  | 8.8 | 124.7 | 126.6 | 122.4 | 84.1 | 109.9 | 100.4 | 102.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Spiritcaller Epaulets (280944) | 115.4 |  |  | 2.4 | 117.8 | 126.1 | 117.6 | 101.0 | 121.9 | 87.0 | 102.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Spiritcaller Mantle (276540) | 115.8 |  |  | 4.7 | 120.5 | 125.8 | 120.4 | 103.1 | 124.3 | 94.3 | 109.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Spaulders of The Five Thunders (227019) | 107.3 |  |  | 8.8 | 116.0 | 121.2 | 121.5 | 105.3 | 123.2 | 88.0 | 111.7 | top |  |
| 47 | Pauldrons of Elements (16669) | 95.7 |  |  | 9.2 | 104.8 | 111.5 | 104.5 | 89.6 | 106.2 | 78.5 | 91.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (273938) | 100.3 |  |  | 2.4 | 102.7 | 110.0 | 102.5 | 88.0 | 106.1 | 75.8 | 89.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 52 | Mantle of The Five Thunders (227011) | 89.9 |  |  | 8.8 | 98.7 | 105.5 | 98.4 | 85.6 | 103.1 | 74.5 | 86.7 | set partner |  |
| 57 | Stormshroud Shoulders (15058) | 99.6 |  |  | 0.5 | 100.1 | 100.3 | 100.3 | 77.4 | 102.3 | 91.9 | 93.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 93 | Wildheart Spaulders (16718) | 60.4 |  |  | 11.9 | 72.2 | 75.6 | 71.9 | 66.0 | 73.4 | 58.0 | 65.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Mantle (16701) | 61.3 |  |  | 9.2 | 70.4 | 73.6 | 70.4 | 63.4 | 68.6 | 54.5 | 61.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Defias Enforcer's Shoulderpads (276741) | 65.6 |  |  |  | 65.6 | 69.6 | 66.1 | 53.9 | 66.5 | 48.4 | 57.2 | unvalued: set not in the sim |  |
| 127 | Magister's Mantle (16689) | 44.9 |  |  | 9.2 | 54.1 | 55.9 | 53.8 | 51.7 | 53.8 | 45.6 | 50.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Mantle (16695) | 38.3 |  |  | 9.2 | 47.5 | 48.8 | 47.0 | 45.8 | 48.4 | 40.5 | 44.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 9.2 |  |  |  | 9.2 | 10.3 | 9.2 | 7.5 | 10.4 | 6.7 | 8.1 | unvalued: set not in the sim |  |

## back (29 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 107.0 |  |  |  | 107.0 | 136.2 | 101.7 | 74.0 | 93.2 | 88.2 | 89.9 | top |  |
| 2 | Regent's Veil (278550) | 92.5 |  |  |  | 92.5 | 124.2 | 90.0 | 72.9 | 93.0 | 76.4 | 79.5 | top |  |
| 3 | Shifting Cloak (18511) | 116.4 |  |  |  | 116.4 | 111.0 | 115.0 | 75.6 | 104.2 | 106.9 | 99.5 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 82.7 |  |  |  | 82.7 | 109.0 | 79.4 | 63.9 | 77.0 | 66.9 | 71.3 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 93.7 |  |  |  | 93.7 | 96.9 | 102.7 | 78.1 | 104.4 | 82.3 | 95.9 | top, current |  |
| 6 | Stalwart Cloak (272415) | 67.0 |  |  |  | 67.0 | 96.6 | 64.3 | 56.1 | 66.7 | 49.2 | 57.7 | top |  |
| 7 | Eskhandar's Pelt (18204) | 65.3 |  |  | 5.1 | 70.4 | 96.2 | 67.5 | 60.8 | 71.1 | 60.2 | 67.1 | top |  |
| 8 | Astral Veil (278539) | 64.1 |  |  |  | 64.1 | 93.5 | 60.4 | 58.8 | 62.9 | 54.0 | 59.4 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 87.3 |  |  |  | 87.3 | 87.2 | 86.6 | 64.4 | 78.3 | 68.5 | 72.5 | top |  |
| 10 | Decayer's Drape (278270) | 61.0 |  |  |  | 61.0 | 86.2 | 56.5 | 51.5 | 55.9 | 50.2 | 56.7 | top |  |
| 11 | Phantom Commander Cloak (278259) | 85.3 |  |  |  | 85.3 | 79.1 | 83.3 | 49.7 | 70.2 | 72.1 | 69.1 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 79.3 |  |  |  | 79.3 | 81.3 | 79.1 | 57.5 | 73.1 | 58.2 | 64.4 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 81.0 |  |  |  | 81.0 | 78.4 | 79.8 | 51.8 | 68.8 | 62.9 | 64.5 | top |  |
| 14 | Redoubt Cloak (18495) | 72.0 |  |  |  | 72.0 | 78.8 | 72.3 | 50.6 | 75.9 | 64.4 | 60.5 | top, guide |  |
| 15 | Howler's Furs (272414) | 47.0 |  |  |  | 47.0 | 74.6 | 44.2 | 40.8 | 46.6 | 38.3 | 42.5 | top |  |
| 16 | Predator's Shroud (287044) | 73.2 |  |  |  | 73.2 | 73.9 | 72.9 | 51.7 | 65.1 | 53.8 | 58.5 | top |  |
| 17 | The Emperor's New Cape (11930) | 72.0 |  |  |  | 72.0 | 73.2 | 71.7 | 51.2 | 64.0 | 51.2 | 56.9 | top, guide |  |
| 18 | Pale Moon Cloak (18734) | 58.8 |  |  |  | 58.8 | 71.2 | 58.6 | 49.8 | 52.6 | 38.3 | 52.4 | top |  |
| 19 | Cloak of Wild Majesty (280205) | 69.6 |  |  |  | 69.6 | 62.6 | 70.5 | 54.3 | 64.0 | 49.8 | 60.3 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 53.6 |  |  |  | 53.6 | 70.1 | 52.4 | 44.2 | 53.0 | 37.6 | 45.0 | top |  |
| 21 | Blisterbane Wrap (12552) | 70.0 |  |  |  | 70.0 | 67.5 | 69.0 | 44.6 | 56.6 | 53.8 | 58.2 | top |  |
| 22 | Bloodmoon Cloak (12967) | 62.0 |  |  |  | 62.0 | 67.8 | 62.4 | 46.8 | 62.2 | 47.6 | 51.9 | top |  |
| 23 | Drape of the Black Thorn (278215) | 65.7 |  |  |  | 65.7 | 67.7 | 66.2 | 54.2 | 65.8 | 50.7 | 59.1 | top |  |
| 24 | Chromatic Cloak (18509) | 64.0 |  |  |  | 64.0 | 66.7 | 64.6 | 53.6 | 58.5 | 43.8 | 60.8 | top |  |
| 25 | Fel Cape (279269) | 63.2 |  |  |  | 63.2 | 65.0 | 63.6 | 51.3 | 62.5 | 46.4 | 55.5 | top |  |
| 26 | Master's Cloak of the Monkey (10249, suffix 611) | 63.1 |  |  |  | 63.1 | 62.5 | 62.5 | 42.4 | 54.8 | 47.2 | 50.1 | top |  |
| 29 | Cloak of Warding (18413) | 54.0 |  |  |  | 54.0 | 60.2 | 54.0 | 38.4 | 62.8 | 50.7 | 48.4 | top |  |
| 31 | Cape of the Black Baron (13340) | 61.0 |  |  |  | 61.0 | 57.4 | 59.7 | 37.1 | 51.5 | 51.8 | 50.2 | top |  |
| 37 | Sapphiron Drape (17078) | 57.3 |  |  |  | 57.3 | 58.9 | 56.9 | 51.4 | 57.2 | 47.2 | 54.7 | top |  |

## chest (37 of 2521 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 246.5 |  |  |  | 246.5 | 246.6 | 244.4 | 181.1 | 234.4 | 194.7 | 212.2 | top, current |  |
| 2 | Tunic of the Restless (278449) | 212.3 |  |  |  | 212.3 | 243.7 | 206.4 | 149.1 | 185.6 | 163.2 | 178.8 | top |  |
| 3 | Wildfang Chainmail (278544) | 210.9 |  |  |  | 210.9 | 238.8 | 205.9 | 158.2 | 199.9 | 166.4 | 179.8 | top |  |
| 4 | Scarletfang Vest (278935) | 198.9 |  |  |  | 198.9 | 237.8 | 195.2 | 139.3 | 179.7 | 168.3 | 179.7 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 195.7 |  |  |  | 195.7 | 219.0 | 190.7 | 136.5 | 175.6 | 155.9 | 162.7 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 208.4 |  |  |  | 208.4 | 214.4 | 207.1 | 160.5 | 209.3 | 163.1 | 182.0 | top |  |
| 7 | Furbolg Rib Protector (280084) | 174.1 |  |  |  | 174.1 | 213.7 | 168.1 | 126.8 | 163.9 | 137.1 | 147.6 | top, guide |  |
| 8 | Ritualforged Breastplate (280210) | 172.6 |  |  |  | 172.6 | 209.5 | 169.5 | 149.0 | 178.4 | 134.3 | 154.1 | top |  |
| 9 | Dreambound Husk (278429) | 195.3 |  |  |  | 195.3 | 205.6 | 194.9 | 136.0 | 197.8 | 174.7 | 167.1 | top |  |
| 10 | Blightbark Hauberk (278251) | 151.4 |  |  |  | 151.4 | 200.3 | 145.7 | 132.4 | 157.8 | 120.0 | 137.0 | top |  |
| 11 | Vest of the Lightless Sky (278509) | 176.4 |  |  |  | 176.4 | 199.7 | 172.2 | 131.5 | 167.8 | 147.0 | 156.9 | top |  |
| 12 | Savage Gladiator Chain (11726) | 181.5 |  |  | 9.3 | 190.8 | 193.9 | 190.1 | 145.6 | 187.8 | 151.8 | 167.9 | top, guide |  |
| 13 | Spiritcaller Armor (280955) | 176.2 |  |  | 7.4 | 183.7 | 193.8 | 183.8 | 157.8 | 190.3 | 144.6 | 166.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Dawn Armor (252483) | 177.8 |  |  |  | 177.8 | 192.2 | 171.4 | 115.1 | 157.0 | 153.6 | 153.3 | top |  |
| 15 | Beaststalker's Tunic (16674) | 180.5 |  |  | 8.8 | 189.2 | 192.2 | 187.6 | 140.3 | 179.5 | 147.6 | 159.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Spiritcaller Embrace (280961) | 171.3 |  |  | 4.7 | 175.9 | 185.0 | 175.5 | 150.8 | 182.5 | 135.9 | 158.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Ogre Forged Hauberk (18530) | 181.0 |  |  |  | 181.0 | 181.8 | 179.5 | 132.1 | 173.5 | 143.6 | 156.0 | top, guide |  |
| 18 | Shadowcraft Tunic (16721) | 155.0 |  |  | 8.8 | 163.7 | 180.7 | 159.0 | 113.7 | 147.5 | 132.0 | 136.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Chain of the Dark Elder (278314) | 169.5 |  |  |  | 169.5 | 171.6 | 167.3 | 128.9 | 165.7 | 141.9 | 149.6 | top |  |
| 20 | Scales of the Devourer (282027) | 165.1 |  |  |  | 165.1 | 170.7 | 164.1 | 124.1 | 159.8 | 126.0 | 139.4 | top |  |
| 21 | Royal Decorated Armor (11820) | 162.7 |  |  |  | 162.7 | 170.2 | 162.4 | 121.4 | 156.5 | 117.3 | 133.6 | top |  |
| 22 | Spiritcaller Breastplate (280950) | 156.2 |  |  | 2.4 | 158.6 | 169.9 | 158.2 | 135.6 | 164.2 | 116.6 | 137.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 23 | Chain of The Five Thunders (227024) | 150.6 |  |  | 8.8 | 159.4 | 167.4 | 159.3 | 137.9 | 165.8 | 127.2 | 145.6 | top |  |
| 24 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 163.3 |  |  |  | 163.3 | 167.0 | 162.1 | 115.6 | 153.3 | 121.0 | 133.5 | top |  |
| 28 | Breastplate of the Drowned Moon (278931) | 153.5 |  |  |  | 153.5 | 159.5 | 152.8 | 133.4 | 162.0 | 124.3 | 143.2 | top |  |
| 29 | Bloodmail Hauberk (14611) | 147.3 |  |  | 5.9 | 153.2 | 159.1 | 152.3 | 122.2 | 158.0 | 131.0 | 137.7 | top |  |
| 35 | Tunic of The Five Thunders (227016) | 137.4 |  |  | 8.8 | 146.2 | 153.4 | 145.8 | 125.9 | 153.7 | 114.4 | 132.6 | set partner |  |
| 37 | Vest of The Five Thunders (227004) | 135.5 |  |  | 8.8 | 144.3 | 151.3 | 142.5 | 124.4 | 145.6 | 111.2 | 129.2 | set partner |  |
| 46 | Vest of Elements (16666) | 122.4 |  |  | 9.2 | 131.6 | 139.2 | 130.7 | 114.8 | 134.5 | 102.3 | 118.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Defias Enforcer's Chest (287020) | 131.2 |  |  |  | 131.2 | 129.6 | 129.7 | 88.1 | 117.2 | 103.7 | 107.6 | unvalued: set not in the sim |  |
| 95 | Dragonscale Breastplate (8367) | 95.3 |  |  |  | 95.3 | 105.8 | 96.0 | 78.8 | 92.7 | 62.6 | 88.6 | unvalued: unmodelled use |  |
| 105 | Dreadmist Robe (16700) | 86.3 |  |  | 9.2 | 95.5 | 99.4 | 94.9 | 82.8 | 91.1 | 70.6 | 82.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Stormshroud Armor (15056) | 91.9 |  |  | 0.5 | 92.4 | 89.1 | 92.2 | 71.9 | 99.4 | 94.5 | 93.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Wildheart Vest (16706) | 78.4 |  |  | 11.9 | 90.2 | 95.1 | 89.8 | 80.7 | 92.7 | 69.7 | 79.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Robe (16690) | 69.0 |  |  | 9.2 | 78.2 | 81.4 | 77.7 | 71.8 | 78.3 | 61.6 | 69.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Robes (16688) | 63.4 |  |  | 9.2 | 72.6 | 75.0 | 72.0 | 68.6 | 72.7 | 60.0 | 66.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 235 | Twilight Cultist Robe (20407) | 12.2 |  |  |  | 12.2 | 13.6 | 12.3 | 9.9 | 13.9 | 8.8 | 10.8 | unvalued: set not in the sim |  |

## wrist (38 of 1494 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 144.4 |  |  |  | 144.4 | 168.9 | 139.8 | 105.2 | 132.5 | 115.7 | 122.3 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 119.8 |  |  |  | 119.8 | 154.4 | 113.7 | 83.8 | 106.2 | 98.7 | 101.4 | top |  |
| 3 | Stillwind's Bindings (278502) | 103.5 |  |  |  | 103.5 | 127.3 | 99.3 | 73.0 | 92.6 | 82.8 | 86.6 | top |  |
| 4 | Astral Bindings (278300) | 102.8 |  |  |  | 102.8 | 108.9 | 108.2 | 82.3 | 109.4 | 84.8 | 95.4 | top |  |
| 5 | Slashclaw Bracers (13211) | 77.8 |  |  |  | 77.8 | 104.2 | 74.0 | 59.1 | 75.4 | 61.9 | 67.2 | top, guide |  |
| 6 | Sky-Shorn Bracers (278473) | 102.0 |  |  |  | 102.0 | 101.6 | 100.7 | 72.8 | 94.3 | 81.1 | 85.7 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 101.2 |  |  |  | 101.2 | 98.7 | 99.9 | 66.3 | 88.4 | 81.0 | 82.6 | top |  |
| 8 | Beaststalker's Bindings (16681) | 91.7 |  |  | 8.8 | 100.4 | 99.8 | 99.3 | 70.0 | 91.3 | 79.2 | 83.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bracers of Unending Watch (278978) | 98.8 |  |  |  | 98.8 | 91.9 | 100.3 | 75.6 | 94.1 | 69.6 | 85.5 | top |  |
| 10 | Time-Forgotten Bindings (287041) | 69.5 |  |  |  | 69.5 | 99.4 | 66.7 | 58.3 | 70.6 | 51.4 | 60.2 | top |  |
| 11 | Blackmist Armguards (12966) | 69.0 |  |  |  | 69.0 | 98.8 | 66.5 | 58.9 | 64.6 | 49.0 | 61.8 | top |  |
| 12 | Bands of the Abyss (278435) | 93.2 |  |  |  | 93.2 | 91.2 | 92.0 | 61.2 | 81.6 | 73.5 | 75.7 | top |  |
| 13 | Vambraces of Echoing Stone (279494) | 86.2 |  |  |  | 86.2 | 88.7 | 85.7 | 74.5 | 90.3 | 70.6 | 80.9 | top |  |
| 14 | Snowdrift Bindings (278321) | 85.2 |  |  |  | 85.2 | 89.4 | 85.1 | 74.4 | 87.1 | 65.6 | 76.4 | top |  |
| 15 | Forest Stalker's Bracers (19589) | 89.4 |  |  |  | 89.4 | 87.0 | 88.2 | 58.3 | 77.8 | 71.5 | 72.8 | top |  |
| 16 | Bracers of Natural Order (278458) | 82.7 |  |  |  | 82.7 | 88.6 | 82.8 | 71.3 | 84.7 | 63.0 | 72.7 | top |  |
| 17 | Rubicund Armguards (11679) | 85.1 |  |  |  | 85.1 | 87.7 | 84.8 | 62.5 | 79.6 | 61.7 | 69.3 | top, guide |  |
| 18 | Bracers of Elsewhere (278943) | 84.1 |  |  |  | 84.1 | 87.5 | 82.7 | 69.7 | 81.3 | 62.7 | 74.3 | top |  |
| 19 | Tranquil Wristguards (279256) | 79.9 |  |  |  | 79.9 | 86.2 | 80.3 | 67.7 | 81.2 | 58.6 | 68.7 | top, guide |  |
| 20 | Shadowcraft Bracers (16710) | 77.0 |  |  | 8.8 | 85.7 | 83.5 | 84.6 | 58.2 | 75.2 | 68.9 | 70.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreamsap Wristguards (278542) | 58.6 |  |  |  | 58.6 | 85.7 | 55.0 | 53.5 | 59.9 | 49.1 | 54.4 | top |  |
| 22 | Magistrate's Cuffs (18726) | 76.5 |  |  |  | 76.5 | 83.7 | 76.8 | 54.2 | 80.9 | 67.6 | 64.4 | top |  |
| 23 | Marksman Bands (18296) | 81.7 |  |  |  | 81.7 | 82.0 | 80.8 | 55.7 | 74.6 | 62.0 | 66.5 | top |  |
| 24 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 80.4 |  |  |  | 80.4 | 81.8 | 79.8 | 56.4 | 74.4 | 59.7 | 65.4 | top |  |
| 26 | Bands of The Five Thunders (227017) | 67.8 |  |  | 8.8 | 76.5 | 81.3 | 76.5 | 67.1 | 78.1 | 59.9 | 68.1 | top |  |
| 27 | Masterwork Bracers of the Monkey (10265, suffix 611) | 79.9 |  |  |  | 79.9 | 81.2 | 79.3 | 56.0 | 73.9 | 59.4 | 65.0 | top |  |
| 33 | Bindings of The Five Thunders (227001) | 65.7 |  |  | 8.8 | 74.4 | 77.6 | 73.6 | 64.3 | 73.4 | 58.0 | 66.9 | top |  |
| 36 | Stormroot Bindings (278213) | 71.6 |  |  |  | 71.6 | 75.8 | 71.1 | 62.0 | 73.3 | 54.7 | 63.3 | top |  |
| 37 | Blackmaw Bindings (287030) | 75.5 |  |  |  | 75.5 | 73.5 | 73.9 | 50.5 | 69.4 | 62.4 | 63.6 | top |  |
| 38 | Satyrhide Armbands (270125) | 75.2 |  |  |  | 75.2 | 73.3 | 73.9 | 51.1 | 68.2 | 61.9 | 63.3 | top |  |
| 40 | Rootsilk Cuffs (279511) | 69.7 |  |  |  | 69.7 | 74.5 | 69.7 | 60.0 | 70.0 | 50.7 | 59.8 | top |  |
| 43 | Bindings of Elements (16671) | 53.7 |  |  | 9.2 | 62.9 | 73.9 | 61.7 | 55.8 | 65.4 | 49.9 | 56.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Spiritbound Wristguards (278257) | 69.0 |  |  |  | 69.0 | 73.7 | 68.6 | 59.5 | 72.2 | 51.1 | 60.0 | top |  |
| 49 | Bracers of The Five Thunders (227009) | 57.5 |  |  | 8.8 | 66.3 | 70.3 | 66.0 | 58.3 | 69.0 | 51.2 | 58.7 | set partner |  |
| 90 | Dreadmist Bracers (16703) | 41.1 |  |  | 9.2 | 50.3 | 52.4 | 50.2 | 45.6 | 49.2 | 39.2 | 44.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Bindings (16683) | 34.9 |  |  | 9.2 | 44.1 | 44.9 | 43.5 | 39.8 | 42.1 | 35.5 | 39.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Bracers (16697) | 31.9 |  |  | 9.2 | 41.1 | 42.6 | 40.8 | 37.5 | 41.1 | 32.8 | 36.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Wildheart Bracers (16714) | 26.9 |  |  | 11.9 | 38.8 | 40.0 | 38.6 | 38.0 | 40.1 | 35.6 | 37.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 136.5 |  |  |  | 136.5 | 172.6 | 137.9 | 107.8 | 148.1 | 125.8 | 129.1 | top |  |
| 2 | Talons of the Iron Raven (279503) | 157.1 |  |  |  | 157.1 | 158.5 | 167.4 | 123.7 | 163.7 | 133.3 | 152.7 | top, current |  |
| 3 | Mourning Handguards (279257) | 163.4 |  |  |  | 163.4 | 164.5 | 161.9 | 117.4 | 150.0 | 124.8 | 134.7 | top, guide |  |
| 4 | Thunderwake Handguards (278510) | 121.2 |  |  |  | 121.2 | 163.2 | 116.7 | 105.5 | 122.7 | 94.6 | 108.3 | top |  |
| 5 | Legionmaster's Handgrips (278988) | 128.2 |  |  |  | 128.2 | 161.5 | 123.2 | 107.9 | 129.7 | 104.6 | 120.0 | top |  |
| 6 | Voone's Vice Grips (13963) | 119.9 |  |  |  | 119.9 | 160.9 | 114.9 | 92.3 | 115.1 | 93.3 | 102.9 | top, guide |  |
| 7 | Spiritcaller Grips (280952) | 120.7 |  |  | 7.4 | 128.1 | 160.5 | 125.0 | 112.4 | 130.6 | 103.2 | 116.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Longwatch Handguards (278205) | 153.8 |  |  |  | 153.8 | 147.8 | 151.2 | 105.1 | 141.4 | 129.9 | 133.6 | top |  |
| 9 | Spiritcaller Gloves (280958) | 116.7 |  |  | 4.7 | 121.3 | 153.1 | 117.9 | 106.3 | 124.3 | 95.1 | 108.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Songwood Grasps (278941) | 111.3 |  |  |  | 111.3 | 152.7 | 106.2 | 93.0 | 106.4 | 89.5 | 102.3 | top |  |
| 11 | Theramore Gloves (271948) | 150.2 |  |  |  | 150.2 | 147.0 | 148.3 | 99.0 | 131.0 | 117.9 | 121.6 | top |  |
| 12 | Godhunter Grips (278390) | 136.0 |  |  |  | 136.0 | 148.2 | 133.3 | 95.8 | 122.9 | 107.8 | 113.1 | top |  |
| 13 | Albinofur Grips (280026) | 119.7 |  | 24.5 |  | 144.3 | 147.9 | 143.7 | 110.9 | 137.0 | 111.4 | 121.8 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 145.5 |  |  |  | 145.5 | 141.7 | 143.9 | 100.1 | 132.3 | 118.5 | 124.1 | top |  |
| 15 | Gauntlets of Deftness (22410) | 139.8 |  |  |  | 139.8 | 140.4 | 138.2 | 97.3 | 129.6 | 107.9 | 115.5 | top, guide |  |
| 16 | Spiritcaller Gloves (276539) | 101.8 |  |  | 4.7 | 106.5 | 134.9 | 103.3 | 93.3 | 109.0 | 83.7 | 95.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Skyfury Gauntlets (20133) | 105.2 |  |  |  | 105.2 | 134.3 | 102.0 | 89.2 | 109.5 | 84.9 | 97.6 | top |  |
| 18 | Desertstalkers's Gauntlets (20713) | 132.4 |  |  |  | 132.4 | 134.1 | 131.3 | 95.6 | 122.7 | 100.3 | 109.2 | top |  |
| 19 | Gauntlets of The Five Thunders (227006) | 94.7 |  |  | 8.8 | 103.5 | 133.8 | 100.1 | 92.3 | 106.2 | 83.4 | 94.0 | top |  |
| 20 | Theramore Gloves (271949) | 126.9 |  |  |  | 126.9 | 124.1 | 125.3 | 83.5 | 110.8 | 100.0 | 102.9 | top |  |
| 21 | Quickdraw Gloves (18377) | 123.4 |  |  |  | 123.4 | 126.8 | 122.8 | 86.1 | 124.2 | 117.9 | 108.2 | top |  |
| 22 | Starbreaker Gauntlets (278496) | 120.3 |  |  |  | 120.3 | 125.6 | 120.1 | 104.6 | 126.5 | 98.5 | 111.9 | top |  |
| 23 | Theramore Handguards (271950) | 117.8 |  |  |  | 117.8 | 126.3 | 117.6 | 101.9 | 121.9 | 87.9 | 103.3 | top |  |
| 24 | Plaguebat Fur Gloves (18744) | 122.1 |  |  |  | 122.1 | 125.8 | 121.6 | 84.5 | 110.6 | 95.3 | 103.2 | top |  |
| 25 | Soulwake Gauntlets (278438) | 118.6 |  |  |  | 118.6 | 124.4 | 118.4 | 99.6 | 123.1 | 89.1 | 105.2 | top |  |
| 26 | Beaststalker's Gloves (16676) | 112.4 |  |  | 8.8 | 121.2 | 122.2 | 119.9 | 90.2 | 114.5 | 95.1 | 102.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Savage Gladiator Grips (11730) | 108.5 |  |  | 9.3 | 117.8 | 121.3 | 117.3 | 92.3 | 112.9 | 90.9 | 100.1 | set partner |  |
| 29 | Scalegut Clenchers (275616) | 117.2 |  |  |  | 117.2 | 121.0 | 116.8 | 85.1 | 109.8 | 84.6 | 95.3 | guide |  |
| 31 | Spiritcaller Gauntlets (280949) | 108.6 |  |  | 2.4 | 111.0 | 118.2 | 110.9 | 97.2 | 112.6 | 83.7 | 97.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Spiritcaller Grips (273933) | 100.5 |  |  | 7.4 | 107.9 | 114.9 | 108.0 | 93.8 | 109.7 | 83.5 | 95.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 42 | Fists of The Five Thunders (227022) | 93.3 |  |  | 8.8 | 102.1 | 105.9 | 102.0 | 88.5 | 106.4 | 83.5 | 95.0 | set partner |  |
| 47 | Gauntlets of Elements (16672) | 67.5 |  |  | 9.2 | 76.7 | 103.1 | 73.4 | 69.0 | 81.7 | 63.9 | 71.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Gauntlets (273937) | 94.3 |  |  | 2.4 | 96.7 | 102.9 | 96.6 | 84.6 | 98.0 | 72.8 | 84.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Shadowcraft Gloves (16712) | 92.7 |  |  | 8.8 | 101.5 | 100.9 | 100.3 | 72.4 | 93.1 | 80.7 | 84.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Bloodmail Gauntlets (14615) | 89.9 |  |  | 5.9 | 95.7 | 99.9 | 96.0 | 81.9 | 100.2 | 76.8 | 88.3 | set partner |  |
| 56 | Dreadmist Wraps (16705) | 60.3 |  |  | 9.2 | 69.5 | 97.2 | 66.3 | 62.3 | 69.0 | 55.6 | 62.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Grasp of The Five Thunders (227014) | 74.6 |  |  | 8.8 | 83.4 | 88.6 | 83.0 | 73.0 | 87.5 | 63.9 | 73.7 | set partner |  |
| 116 | Stormshroud Gloves (21278) | 45.8 |  |  | 0.5 | 46.3 | 71.1 | 43.2 | 40.3 | 50.1 | 43.1 | 47.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 145 | Magister's Gloves (16684) | 42.8 |  |  | 9.2 | 52.0 | 53.8 | 51.6 | 48.1 | 52.5 | 41.9 | 46.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Gloves (16692) | 39.7 |  |  | 9.2 | 48.9 | 50.8 | 48.5 | 44.6 | 49.8 | 38.8 | 43.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Wildheart Gloves (16717) | 27.4 |  |  | 11.9 | 39.3 | 40.6 | 38.6 | 37.1 | 43.3 | 34.3 | 37.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 1608 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 192.9 |  |  |  | 192.9 | 195.4 | 190.9 | 121.6 | 184.6 | 175.6 | 161.2 | top, current |  |
| 2 | Lover's Guile (278965) | 148.1 |  |  |  | 148.1 | 176.7 | 143.0 | 105.0 | 132.8 | 119.2 | 124.3 | top |  |
| 3 | Belt of Endless Marches (278256) | 157.1 |  |  |  | 157.1 | 154.0 | 154.5 | 107.7 | 141.9 | 125.6 | 130.2 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 125.7 |  |  |  | 125.7 | 154.2 | 123.6 | 108.6 | 128.3 | 98.0 | 111.8 | top |  |
| 5 | Waistband of Ala'ro (278320) | 118.9 |  |  |  | 118.9 | 150.8 | 115.7 | 103.7 | 119.8 | 91.7 | 105.5 | top |  |
| 6 | Blackmaw Chain Belt (280067) | 150.7 |  |  |  | 150.7 | 148.8 | 149.4 | 103.3 | 140.9 | 130.6 | 128.7 | top, guide |  |
| 7 | Moonsplitter Cord (278308) | 133.0 |  |  |  | 133.0 | 150.0 | 127.5 | 93.0 | 119.5 | 118.1 | 118.6 | top |  |
| 8 | Marksman's Girdle (22232) | 113.5 |  |  |  | 113.5 | 134.6 | 108.0 | 74.8 | 102.7 | 95.6 | 96.8 | top |  |
| 9 | Girdle of The Five Thunders (227018) | 91.7 |  |  | 8.8 | 100.5 | 131.1 | 97.4 | 89.1 | 102.8 | 81.8 | 91.7 | top |  |
| 10 | Wildkeeper's Cord (278204) | 87.4 |  |  |  | 87.4 | 126.8 | 81.1 | 74.8 | 86.5 | 71.8 | 79.9 | top |  |
| 11 | Girdle of Soothing Winds (278295) | 118.1 |  |  |  | 118.1 | 123.0 | 118.0 | 102.6 | 121.2 | 92.6 | 107.4 | top |  |
| 12 | Scalegut Belt (275617) | 118.6 |  |  |  | 118.6 | 120.7 | 117.9 | 83.8 | 109.0 | 87.6 | 96.3 | top, guide |  |
| 13 | Sash of the Grand Hunt (22207) | 118.8 |  |  |  | 118.8 | 120.1 | 117.8 | 84.5 | 109.4 | 89.6 | 97.3 | top |  |
| 14 | Bloodmail Belt (14614) | 111.4 |  |  | 5.9 | 117.3 | 119.5 | 116.5 | 88.5 | 111.0 | 92.3 | 99.5 | top |  |
| 15 | Starcaller Cord (279489) | 112.2 |  |  |  | 112.2 | 117.9 | 111.1 | 95.9 | 110.9 | 84.3 | 98.7 | top |  |
| 16 | Dinosaur Hide Belt (287040) | 114.3 |  |  |  | 114.3 | 117.4 | 113.8 | 82.0 | 106.3 | 82.9 | 92.5 | top |  |
| 17 | Warpwood Binding (18393) | 116.5 |  |  |  | 116.5 | 115.6 | 115.4 | 84.9 | 111.1 | 93.3 | 101.4 | top, guide |  |
| 18 | Veilpiercer Girdle (280070) | 109.9 |  |  |  | 109.9 | 115.4 | 109.2 | 72.5 | 112.1 | 100.3 | 92.5 | top |  |
| 19 | Belt of Faded Steps (278416) | 108.1 |  |  |  | 108.1 | 113.4 | 108.5 | 92.1 | 112.1 | 85.0 | 98.3 | top |  |
| 20 | Vosh'gajin's Strand (13962) | 103.9 |  |  |  | 103.9 | 105.1 | 103.9 | 74.2 | 111.8 | 110.1 | 99.0 | top |  |
| 21 | Foresight Girdle of the Monkey (13387, suffix 621) | 109.3 |  |  |  | 109.3 | 110.9 | 108.4 | 76.3 | 101.0 | 81.5 | 88.9 | top |  |
| 22 | Grovemender's Cinch (278392) | 106.3 |  |  |  | 106.3 | 110.2 | 106.0 | 93.0 | 110.4 | 85.6 | 98.5 | top |  |
| 23 | Stormpike Mail Girdle (19092) | 108.5 |  |  |  | 108.5 | 110.3 | 107.6 | 80.2 | 101.4 | 82.5 | 90.2 | top, guide |  |
| 24 | Belt of the Trickster (22325) | 108.7 |  |  |  | 108.7 | 105.1 | 106.9 | 69.1 | 93.3 | 85.5 | 87.2 | top |  |
| 28 | Winterhide Cinch (278616) | 99.9 |  |  |  | 99.9 | 101.0 | 105.1 | 90.1 | 104.0 | 77.6 | 98.6 | top |  |
| 31 | Cord of The Five Thunders (227008) | 90.5 |  |  | 8.8 | 99.2 | 102.5 | 99.0 | 86.9 | 102.9 | 81.0 | 92.4 | top |  |
| 33 | Mugger's Belt (18505) | 68.4 |  | 31.2 |  | 99.5 | 102.1 | 99.9 | 86.7 | 100.1 | 81.5 | 91.5 | top |  |
| 34 | Beaststalker's Belt (16680) | 89.8 |  |  | 8.8 | 98.5 | 100.0 | 97.5 | 75.6 | 95.4 | 79.4 | 84.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Shadowcraft Belt (16713) | 90.8 |  |  | 8.8 | 99.6 | 98.8 | 98.4 | 70.9 | 90.9 | 79.3 | 82.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Sash of The Five Thunders (227010) | 85.7 |  |  | 8.8 | 94.4 | 99.0 | 94.2 | 82.3 | 98.1 | 73.7 | 85.0 | top |  |
| 38 | Nagmara's Whipping Belt (11866) | 89.3 |  |  |  | 89.3 | 97.8 | 89.6 | 63.0 | 96.3 | 83.1 | 76.9 | top |  |
| 46 | Highlander's Chain Girdle (20043) | 82.6 |  |  | 6.2 | 88.8 | 93.1 | 89.2 | 74.3 | 93.1 | 70.6 | 81.5 | set partner |  |
| 47 | Highlander's Mail Girdle (20044) | 85.7 |  |  | 3.9 | 89.5 | 92.9 | 89.6 | 77.6 | 93.0 | 71.2 | 82.5 | set partner |  |
| 74 | Cord of Elements (16673) | 68.3 |  |  | 9.2 | 77.4 | 81.4 | 76.9 | 68.3 | 79.1 | 61.9 | 70.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Highlander's Leather Girdle (20045) | 67.5 |  |  | 6.2 | 73.7 | 76.5 | 74.0 | 62.1 | 77.6 | 60.4 | 68.9 | set partner |  |
| 85 | Highlander's Lizardhide Girdle (20046) | 70.5 |  |  | 3.9 | 74.4 | 76.3 | 74.3 | 65.4 | 77.5 | 61.0 | 70.0 | set partner |  |
| 110 | Wildheart Belt (16716) | 52.4 |  |  | 11.9 | 64.3 | 67.1 | 64.0 | 58.9 | 65.0 | 51.4 | 57.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Belt (16702) | 49.9 |  |  | 9.2 | 59.1 | 60.9 | 58.5 | 53.6 | 57.7 | 47.0 | 52.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Magister's Belt (16685) | 43.3 |  |  | 9.2 | 52.4 | 53.6 | 51.9 | 49.6 | 50.8 | 44.1 | 48.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Devout Belt (16696) | 34.7 |  |  | 9.2 | 43.9 | 44.9 | 43.5 | 42.7 | 44.4 | 37.8 | 41.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 236.4 |  |  |  | 236.4 | 257.4 | 230.5 | 163.9 | 217.6 | 191.1 | 201.3 | top |  |
| 2 | Prestor's Stride (278553) | 216.8 |  |  |  | 216.8 | 243.7 | 211.8 | 158.7 | 202.0 | 169.7 | 182.5 | top | yes |
| 3 | Nightsaber Leggings (279488) | 203.6 |  |  |  | 203.6 | 228.1 | 198.8 | 142.5 | 181.7 | 155.8 | 166.3 | top |  |
| 4 | Dusksong Dungarees (278294) | 222.3 |  |  |  | 222.3 | 219.0 | 226.8 | 165.2 | 200.3 | 164.9 | 200.3 | top |  |
| 5 | Greatbear Legguards (278958) | 207.0 |  |  |  | 207.0 | 213.9 | 211.9 | 151.5 | 207.7 | 174.4 | 183.0 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 211.4 |  |  |  | 211.4 | 212.0 | 209.2 | 147.3 | 191.1 | 163.4 | 177.8 | top, guide |  |
| 7 | Sentinel's Leather Pants (22749) | 209.8 |  |  |  | 209.8 | 208.1 | 208.0 | 146.0 | 190.9 | 161.3 | 174.0 | top |  |
| 8 | Leggings of Borrowed Flesh (278436) | 194.8 |  |  |  | 194.8 | 189.2 | 191.6 | 135.9 | 181.1 | 163.0 | 169.1 | top |  |
| 9 | Overgrowth Leggings (279516) | 159.1 |  |  |  | 159.1 | 193.8 | 155.7 | 138.7 | 161.4 | 121.9 | 140.9 | top |  |
| 10 | Leggings of the White Summit (278319) | 142.5 |  |  |  | 142.5 | 181.9 | 139.4 | 119.4 | 142.8 | 110.2 | 127.0 | top |  |
| 11 | Spiritcaller Leggings (273932) | 167.4 |  |  | 7.4 | 174.8 | 180.6 | 174.0 | 138.1 | 169.2 | 136.7 | 150.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Spiritcaller Leggings (280954) | 163.9 |  |  | 7.4 | 171.3 | 180.4 | 171.5 | 146.9 | 176.7 | 134.8 | 155.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Leggings of Forgotten Duty (278248) | 165.0 |  |  |  | 165.0 | 178.8 | 168.4 | 122.6 | 178.2 | 149.4 | 147.3 | top |  |
| 14 | Kaldorei Resistance Leggings (278511) | 169.2 |  |  |  | 169.2 | 177.3 | 169.0 | 133.2 | 165.8 | 127.6 | 143.6 | top |  |
| 15 | Leggings of Destruction (18524) | 173.5 |  |  |  | 173.5 | 176.6 | 172.7 | 131.7 | 167.4 | 133.1 | 148.9 | top, guide |  |
| 16 | Plaguehound Leggings (18736) | 155.8 |  |  |  | 155.8 | 175.4 | 150.3 | 102.6 | 135.9 | 127.5 | 129.1 | top |  |
| 17 | Dreadspun Legwraps (278934) | 133.0 |  |  |  | 133.0 | 174.7 | 128.6 | 117.4 | 126.1 | 103.4 | 125.7 | top |  |
| 18 | Spiritcaller Pants (280947) | 161.2 |  |  | 2.4 | 163.6 | 172.1 | 163.4 | 139.9 | 169.2 | 124.7 | 146.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 19 | Warstrife Leggings (11821) | 166.4 |  |  |  | 166.4 | 172.0 | 166.3 | 117.5 | 166.8 | 152.8 | 144.3 | top |  |
| 20 | Savage Gladiator Leggings (11728) | 159.0 |  |  | 9.3 | 168.3 | 171.9 | 167.3 | 123.0 | 158.4 | 128.9 | 140.1 | top |  |
| 21 | Spiritcaller Kilt (280960) | 155.0 |  |  | 4.7 | 159.6 | 169.7 | 159.2 | 138.7 | 162.3 | 121.1 | 140.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Sentinel's Lizardhide Pants (22750) | 163.6 |  |  |  | 163.6 | 169.3 | 162.8 | 131.5 | 158.7 | 126.5 | 140.1 | top |  |
| 23 | Beaststalker's Pants (16678) | 160.5 |  |  | 8.8 | 169.3 | 167.7 | 166.8 | 119.3 | 157.4 | 137.1 | 142.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Leggings of Ancient Council (278443) | 159.7 |  |  |  | 159.7 | 166.2 | 159.2 | 136.7 | 166.0 | 126.0 | 146.2 | top |  |
| 25 | Tristam Legguards (12964) | 157.0 |  |  |  | 157.0 | 163.4 | 157.6 | 121.8 | 161.4 | 137.9 | 140.3 | top, guide |  |
| 26 | Kilt of The Five Thunders (227005) | 121.1 |  |  | 8.8 | 129.8 | 162.2 | 126.2 | 114.9 | 134.9 | 103.8 | 117.8 | set partner |  |
| 27 | Bloodmail Legguards (14612) | 147.7 |  |  | 5.9 | 153.6 | 158.8 | 152.9 | 119.4 | 148.7 | 118.8 | 130.9 | set partner |  |
| 30 | Kilt of Eternal Devotion (278967) | 147.4 |  |  |  | 147.4 | 154.4 | 146.8 | 128.2 | 154.4 | 115.5 | 134.0 | top |  |
| 31 | Leggings of Freedom and Sorrow (270115) | 149.9 |  |  |  | 149.9 | 154.2 | 148.9 | 98.9 | 144.6 | 129.0 | 124.1 | top |  |
| 32 | Legguards of Bitter Cold (278611) | 145.5 |  |  |  | 145.5 | 154.1 | 146.0 | 123.5 | 151.6 | 112.9 | 131.0 | top |  |
| 36 | Infernal Trickster Leggings (17754) | 113.0 |  | 36.5 |  | 149.5 | 147.6 | 147.4 | 113.0 | 141.6 | 128.1 | 131.3 | top |  |
| 37 | Blademaster Leggings (12963) | 127.6 |  |  |  | 127.6 | 149.0 | 124.4 | 98.7 | 133.5 | 138.7 | 127.6 | top |  |
| 38 | Shadowcraft Pants (16709) | 140.2 |  |  | 8.8 | 148.9 | 146.1 | 146.8 | 100.9 | 132.9 | 117.0 | 121.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Spiritcaller Pants (273936) | 139.4 |  |  | 2.4 | 141.8 | 148.8 | 141.7 | 121.1 | 146.5 | 108.5 | 127.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 40 | Spiritcaller Kilt (276538) | 132.6 |  |  | 4.7 | 137.2 | 145.8 | 136.9 | 119.3 | 139.3 | 104.1 | 120.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Spearfisher's Waders (287031) | 144.8 |  |  |  | 144.8 | 142.6 | 143.0 | 104.0 | 139.0 | 130.0 | 128.0 | top |  |
| 44 | Legplates of The Five Thunders (227020) | 125.2 |  |  | 8.8 | 134.0 | 143.3 | 134.1 | 116.6 | 137.9 | 103.2 | 118.6 | set partner |  |
| 62 | Leggings of The Five Thunders (227012) | 110.3 |  |  | 8.8 | 119.1 | 127.2 | 118.7 | 103.3 | 124.5 | 89.8 | 104.5 | set partner |  |
| 71 | Defias Enforcer's Legguards (276746) | 99.2 |  |  |  | 99.2 | 120.1 | 94.3 | 65.4 | 87.8 | 84.6 | 84.4 | unvalued: set not in the sim |  |
| 92 | Kilt of Elements (16668) | 92.1 |  |  | 9.2 | 101.3 | 106.7 | 100.0 | 88.4 | 106.3 | 79.5 | 91.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Leggings (16687) | 69.1 |  |  | 9.2 | 78.2 | 103.4 | 75.0 | 71.6 | 79.0 | 64.1 | 71.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Kilt (16719) | 81.8 |  |  | 11.9 | 93.6 | 98.7 | 93.4 | 83.2 | 95.4 | 73.7 | 83.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Stormshroud Pants (15057) | 87.9 |  |  | 0.5 | 88.4 | 84.7 | 88.3 | 68.7 | 94.9 | 91.6 | 90.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 143 | Dreadmist Leggings (16699) | 67.2 |  |  | 9.2 | 76.3 | 79.6 | 75.8 | 68.3 | 76.6 | 58.6 | 66.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Devout Skirt (16694) | 59.4 |  |  | 9.2 | 68.6 | 71.4 | 68.1 | 62.2 | 69.6 | 53.6 | 60.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 176.8 |  |  |  | 176.8 | 207.0 | 171.2 | 131.3 | 165.1 | 143.1 | 151.7 | top, current |  |
| 2 | Ashleaf Treads (278409) | 143.3 |  |  |  | 143.3 | 184.6 | 140.3 | 110.6 | 148.4 | 123.5 | 124.7 | top |  |
| 3 | Pulsewalker Boots (278919) | 168.5 |  |  |  | 168.5 | 166.2 | 166.6 | 116.2 | 156.6 | 133.7 | 142.8 | top |  |
| 4 | Summitrider Footpads (278274) | 110.2 |  |  |  | 110.2 | 162.4 | 104.0 | 98.4 | 110.2 | 88.8 | 99.7 | top |  |
| 5 | Stillwater Striders (278930) | 161.7 |  |  |  | 161.7 | 156.9 | 159.8 | 108.9 | 144.5 | 128.6 | 135.2 | top |  |
| 6 | Foreststalker Treads (278480) | 152.9 |  |  |  | 152.9 | 150.3 | 151.5 | 106.0 | 138.7 | 119.3 | 128.0 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 150.8 |  |  |  | 150.8 | 146.2 | 148.5 | 96.3 | 130.3 | 118.5 | 121.3 | top |  |
| 8 | Bloodmail Boots (14616) | 114.7 |  |  | 5.9 | 120.6 | 149.3 | 117.0 | 96.8 | 118.1 | 97.4 | 106.2 | top |  |
| 9 | Highlander's Chain Greaves (20050) | 134.0 |  |  | 6.2 | 140.3 | 142.9 | 139.3 | 103.5 | 131.6 | 106.6 | 116.6 | top, guide |  |
| 10 | Windreaver Greaves (13967) | 119.3 |  |  |  | 119.3 | 142.1 | 114.4 | 82.7 | 110.2 | 99.9 | 102.6 | top |  |
| 11 | Drudge Boots (21532) | 139.7 |  |  |  | 139.7 | 140.9 | 138.9 | 99.1 | 126.0 | 106.4 | 114.7 | top |  |
| 12 | Highlander's Mail Greaves (20051) | 134.0 |  |  | 3.9 | 137.9 | 140.6 | 137.0 | 101.2 | 129.2 | 104.3 | 114.3 | top |  |
| 13 | Beaststalker's Boots (16675) | 130.3 |  |  | 8.8 | 139.0 | 138.3 | 137.4 | 96.9 | 127.3 | 110.0 | 115.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Ash Covered Boots (18716) | 138.8 |  |  |  | 138.8 | 138.3 | 137.9 | 94.0 | 132.5 | 127.1 | 119.6 | top |  |
| 15 | Savage Gladiator Greaves (11731) | 122.8 |  |  | 9.3 | 132.1 | 134.2 | 131.2 | 96.1 | 124.0 | 102.5 | 110.4 | top, guide |  |
| 16 | Timmy's Galoshes (13402) | 131.1 |  |  |  | 131.1 | 131.7 | 129.7 | 93.0 | 121.1 | 101.3 | 108.6 | top, guide |  |
| 17 | Spiritcaller Treads (280953) | 118.4 |  |  | 7.4 | 125.8 | 131.3 | 125.7 | 108.7 | 131.4 | 103.0 | 116.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Octoclaw Chain Boots (280017) | 125.4 |  |  |  | 125.4 | 129.2 | 124.7 | 95.1 | 119.4 | 93.6 | 104.5 | top |  |
| 19 | Swiftdart Battleboots (13284) | 126.6 |  |  |  | 126.6 | 127.4 | 125.3 | 90.2 | 117.1 | 97.6 | 104.9 | top, guide |  |
| 20 | Grovewalker Treads (278211) | 104.7 |  |  |  | 104.7 | 126.0 | 99.9 | 70.5 | 93.7 | 90.4 | 90.1 | top |  |
| 21 | Spiritcaller Boots (280959) | 113.9 |  |  | 4.7 | 118.6 | 126.0 | 118.2 | 103.0 | 121.0 | 90.8 | 105.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Shadowcraft Boots (16711) | 112.0 |  |  | 8.8 | 120.8 | 125.3 | 118.2 | 82.1 | 106.5 | 97.6 | 100.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Highlander's Leather Boots (20052) | 111.1 |  |  | 6.2 | 117.4 | 120.0 | 116.8 | 86.1 | 109.6 | 88.5 | 96.9 | top |  |
| 24 | Spiritcaller Greaves (280945) | 109.1 |  |  | 2.4 | 111.5 | 119.1 | 111.2 | 95.9 | 115.1 | 83.1 | 97.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Spiritcaller Treads (273935) | 104.2 |  |  | 7.4 | 111.6 | 119.0 | 111.6 | 96.7 | 113.9 | 86.1 | 98.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Flickerstep Treads (278937) | 109.0 |  |  |  | 109.0 | 117.7 | 109.4 | 93.5 | 113.0 | 82.2 | 95.6 | top |  |
| 30 | Boots of Ferocity (22472) | 110.9 |  |  |  | 110.9 | 115.7 | 110.5 | 76.2 | 109.9 | 96.6 | 93.5 | top |  |
| 36 | Treads of The Five Thunders (227023) | 98.9 |  |  | 8.8 | 107.6 | 113.5 | 106.5 | 90.8 | 110.5 | 83.7 | 95.6 | set partner |  |
| 37 | Wind Dancer Boots (13260) | 113.5 |  |  |  | 113.5 | 111.6 | 112.0 | 77.9 | 112.2 | 104.8 | 100.5 | top |  |
| 41 | Highlander's Lizardhide Boots (20053) | 103.9 |  |  | 3.9 | 107.8 | 111.6 | 107.5 | 83.2 | 102.7 | 80.7 | 90.1 | set partner |  |
| 46 | Slippers of The Five Thunders (227007) | 95.5 |  |  | 8.8 | 104.3 | 110.3 | 103.7 | 92.3 | 108.1 | 81.4 | 93.2 | set partner |  |
| 47 | Spiritcaller Boots (276541) | 99.3 |  |  | 4.7 | 103.9 | 110.3 | 103.6 | 90.3 | 106.0 | 79.7 | 92.1 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 56 | Spiritcaller Greaves (273939) | 94.6 |  |  | 2.4 | 97.0 | 103.6 | 96.8 | 83.3 | 100.1 | 72.2 | 84.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Greaves of The Five Thunders (227015) | 85.8 |  |  | 8.8 | 94.5 | 100.0 | 93.5 | 80.9 | 99.4 | 72.0 | 83.2 | set partner |  |
| 95 | Boots of Elements (16670) | 76.3 |  |  | 9.2 | 85.5 | 86.3 | 83.9 | 65.2 | 85.8 | 70.8 | 75.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Dreadmist Sandals (16704) | 61.7 |  |  | 9.2 | 70.9 | 74.5 | 70.8 | 61.7 | 69.4 | 52.3 | 60.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Defias Enforcer's Prowlers (287021) | 63.5 |  |  |  | 63.5 | 68.8 | 64.0 | 51.8 | 62.8 | 43.6 | 52.3 | unvalued: set not in the sim |  |
| 130 | Wildheart Boots (16715) | 53.2 |  |  | 11.9 | 65.1 | 68.5 | 64.8 | 57.7 | 66.9 | 50.3 | 57.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Sandals (16691) | 42.4 |  |  | 9.2 | 51.6 | 53.8 | 51.3 | 46.6 | 52.4 | 40.3 | 45.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Boots (16682) | 42.4 |  |  | 9.2 | 51.6 | 53.3 | 51.1 | 48.0 | 52.4 | 42.3 | 46.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Stormcloth Boots (10039) | 43.9 |  |  |  | 43.9 | 45.8 | 43.6 | 38.2 | 42.8 | 33.1 | 38.0 | unvalued: set not in the sim |  |

## finger (36 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 92.8 |  |  |  | 92.8 | 128.2 | 87.3 | 67.1 | 80.8 | 75.9 | 78.4 | top |  |
| 2 | The Uncertain Circle (278945) | 109.1 |  |  |  | 109.1 | 103.2 | 112.5 | 76.3 | 95.4 | 83.7 | 95.4 | top, current |  |
| 3 | Band of Fallen Ambition (280212) | 74.8 |  |  |  | 74.8 | 110.6 | 68.7 | 53.1 | 65.3 | 70.0 | 67.3 | top |  |
| 4 | Nordrassil's Ward (279518) | 93.7 |  |  |  | 93.7 | 102.4 | 94.1 | 67.5 | 98.8 | 82.9 | 79.5 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 92.9 |  |  |  | 92.9 | 97.8 | 98.7 | 72.2 | 99.3 | 80.5 | 87.1 | top, current |  |
| 6 | Cutthroat's Signet (272408) | 77.5 |  |  |  | 77.5 | 99.2 | 73.3 | 52.8 | 65.9 | 64.3 | 64.8 | top, guide |  |
| 7 | Watcher's Signet of Vigilance (275980) | 88.0 |  |  |  | 88.0 | 92.5 | 93.7 | 68.3 | 94.8 | 77.5 | 83.3 | top, guide |  |
| 8 | Signet of Darkhallow (278981) | 59.6 |  |  |  | 59.6 | 89.5 | 54.9 | 53.7 | 54.8 | 51.1 | 56.1 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 79.1 |  |  |  | 79.1 | 82.8 | 84.8 | 62.1 | 85.5 | 69.2 | 75.9 | top, guide |  |
| 10 | Drakeclaw Band of Eluding (10795, suffix 1769) | 76.0 |  |  |  | 76.0 | 72.9 | 75.1 | 46.6 | 74.2 | 85.3 | 69.3 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 56.0 |  |  |  | 56.0 | 84.0 | 53.4 | 48.2 | 53.5 | 43.7 | 49.0 | top |  |
| 12 | Ring of Root and Star (278506) | 75.3 |  |  |  | 75.3 | 77.9 | 81.7 | 63.2 | 79.5 | 60.4 | 73.2 | top |  |
| 13 | Don Julio's Band (19325) | 56.8 |  |  |  | 56.8 | 81.7 | 53.9 | 48.8 | 56.4 | 48.8 | 54.4 | top |  |
| 14 | Watcher's Signet of Ferocity (275976) | 52.5 |  |  |  | 52.5 | 80.2 | 49.8 | 45.2 | 50.1 | 41.1 | 46.0 | top |  |
| 15 | Basaltus' Seal (278269) | 68.6 |  |  |  | 68.6 | 73.9 | 69.0 | 50.9 | 76.9 | 79.8 | 78.9 | top |  |
| 16 | Ring of Last Light (278311) | 57.6 |  |  |  | 57.6 | 77.7 | 55.5 | 49.4 | 57.5 | 49.6 | 55.2 | top |  |
| 17 | Band of the Bound Wyrm (278395) | 44.2 |  |  |  | 44.2 | 77.4 | 40.0 | 40.2 | 42.5 | 38.5 | 41.5 | top |  |
| 18 | Tracker's Signet of Ferocity (275972) | 46.0 |  |  |  | 46.0 | 73.2 | 43.3 | 39.8 | 44.0 | 36.5 | 40.7 | top |  |
| 19 | Nighthunt Signet (278547) | 72.3 |  |  |  | 72.3 | 71.1 | 71.4 | 54.8 | 64.0 | 59.0 | 61.3 | top |  |
| 20 | Myrmidon's Signet (2246) | 70.9 |  |  |  | 70.9 | 72.2 | 70.8 | 51.8 | 62.9 | 51.6 | 56.7 | top, guide |  |
| 21 | Initiate's Signet of Vigilance (275971) | 65.2 |  |  |  | 65.2 | 67.8 | 70.8 | 52.1 | 71.6 | 58.0 | 64.6 | top |  |
| 22 | Ring of Awareness (272409) | 65.3 |  |  |  | 65.3 | 71.5 | 65.5 | 43.7 | 71.2 | 66.9 | 56.9 | top |  |
| 24 | Innervating Band (18701) | 70.6 |  |  |  | 70.6 | 67.5 | 69.5 | 44.2 | 58.1 | 55.0 | 55.6 | top |  |
| 27 | Band of the Steadfast Hero (22331) | 61.6 |  |  |  | 61.6 | 67.3 | 61.9 | 42.7 | 65.4 | 58.9 | 52.7 | top |  |
| 28 | Prismatic Band of Eluding (12017, suffix 1772) | 63.2 |  |  |  | 63.2 | 58.0 | 62.3 | 39.6 | 57.3 | 67.2 | 57.1 | top |  |
| 29 | Purified Loop (278927) | 61.6 |  |  |  | 61.6 | 66.6 | 61.8 | 45.3 | 63.9 | 56.5 | 52.5 | top |  |
| 30 | Ezra's Seal of Authenticity (276396) | 63.8 |  |  |  | 63.8 | 66.6 | 64.2 | 46.9 | 64.5 | 60.4 | 56.0 | top |  |
| 32 | Jungle Ring of Eluding (12016, suffix 1770) | 60.0 |  |  |  | 60.0 | 55.1 | 59.2 | 37.8 | 54.8 | 64.4 | 54.5 | top |  |
| 33 | Opal Ring of the Monkey (11980, suffix 614) | 62.6 |  |  |  | 62.6 | 61.1 | 61.9 | 41.1 | 52.6 | 47.0 | 49.1 | top |  |
| 34 | Protector's Band (19514) | 62.3 |  |  |  | 62.3 | 60.7 | 61.6 | 41.6 | 53.3 | 49.7 | 50.5 | top |  |
| 35 | Band of the Better Half (284716) | 55.2 |  |  |  | 55.2 | 55.3 | 62.1 | 52.5 | 57.7 | 39.8 | 57.8 | top |  |
| 37 | Dark Iron Ring of Eluding (11945, suffix 1766) | 56.7 |  |  |  | 56.7 | 52.2 | 56.0 | 36.0 | 52.2 | 61.7 | 51.9 | top |  |
| 38 | Arctic Ring of Eluding (12014, suffix 1766) | 56.7 |  |  |  | 56.7 | 52.2 | 56.0 | 36.0 | 52.2 | 61.7 | 51.9 | top |  |
| 39 | Swamp Ring of Eluding (12015, suffix 1766) | 56.7 |  |  |  | 56.7 | 52.2 | 56.0 | 36.0 | 52.2 | 61.7 | 51.9 | top |  |
| 53 | Dragonslayer's Signet (18403) | 54.6 |  |  |  | 54.6 | 54.3 | 54.5 | 48.0 | 53.6 | 44.8 | 51.1 | top |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 67.5 |  |  |  | 67.5 | 69.1 | 68.3 | 42.1 | 75.2 | 84.7 | 63.9 | top, current | yes |
| 2 | Stormpike Insignia Rank 6 (17904) | 68.2 |  |  |  | 68.2 | 63.6 | 68.1 | 47.4 | 69.2 | 84.7 | 67.9 | top, guide: unmodelled use |  |
| 3 | Seed of Eternity (278208) | 64.6 |  |  |  | 64.6 | 71.0 | 64.7 | 41.6 | 71.1 | 67.3 | 55.8 | top | yes |
| 4 | Defender's Grip Stabilizer (272440) | 52.0 |  |  |  | 52.0 | 57.9 | 51.8 | 28.4 | 63.1 | 67.8 | 48.0 | top, guide |  |
| 5 | The Hanging Thread (278939) | 52.5 |  |  |  | 52.5 | 57.2 | 53.3 | 44.9 | 43.2 | 31.3 | 47.9 | top |  |
| 6 | Prism of Duality (278304) | 15.1 | 6.4 |  |  | 21.5 | 51.2 | 17.8 | 21.2 | 21.4 | 22.7 | 22.7 | top |  |
| 7 | Smotts' Compass (4130) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.3 | 33.9 | top |  |
| 8 | Mark of Tyranny (13966) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.3 | 33.9 | top, guide |  |
| 9 | Stormpike Insignia Rank 3 (17901) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.3 | 33.9 | top, unvalued: unmodelled use |  |
| 10 | Stormpike Insignia Rank 4 (17902) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.3 | 33.9 | top, unvalued: unmodelled use |  |
| 11 | Stormpike Insignia Rank 5 (17903) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.3 | 33.9 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.3 | 33.9 | top, unvalued: unmodelled use |  |
| 13 | The Lion Horn of Stormwind (14557) | 32.0 |  |  |  | 32.0 | 35.6 | 31.9 | 17.5 | 38.8 | 41.7 | 29.5 | top |  |
| 14 | Demon's Blood (10779) | 35.9 |  |  |  | 35.9 | 40.1 | 36.3 | 26.7 | 31.8 | 29.2 | 35.9 | top |  |
| 15 | Smolderweb's Eye (13213) | 13.3 |  |  |  | 13.3 | 38.0 | 10.2 | 13.0 | 12.9 | 14.5 | 14.5 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 36.6 |  |  | 36.6 | 36.6 | 36.6 | 36.6 | 36.6 | 36.6 | 36.6 | top |  |
| 17 | Eye of the Beast (13968) | 15.9 | 16.4 |  |  | 32.4 | 30.4 | 32.3 | 29.8 | 33.9 | 32.9 | 34.7 | top |  |
| 18 | Adaptive Combat Assistant (272437) | 18.3 | 8.3 |  |  | 26.6 | 24.4 | 32.6 | 29.5 | 30.2 | 21.0 | 34.2 | top |  |
| 19 | Volunteer's Lucky Seal (271906) | 31.4 |  |  |  | 31.4 | 34.1 | 31.8 | 25.8 | 27.2 | 18.9 | 27.2 | top |  |
| 20 | Chained Essence of Eranikus (10455) | 0.0 | 31.8 |  |  | 31.8 | 31.8 | 31.8 | 31.8 | 31.8 | 31.8 | 31.8 | top, guide |  |
| 21 | Talisman of Arathor (20071) | 29.5 |  |  |  | 29.5 | 31.7 | 29.8 | 23.6 | 27.0 | 18.1 | 22.7 | top, unvalued: unmodelled use |  |
| 22 | Fingerbreaker Stamp (276743) | 24.0 |  |  |  | 24.0 | 26.7 | 23.9 | 13.1 | 29.1 | 31.3 | 22.1 | top |  |
| 24 | Ultra-Flash Shadow Reflector (18639) | 26.5 |  |  |  | 26.5 | 29.7 | 27.1 | 23.9 | 16.5 | 11.2 | 28.2 | top, unvalued: unmodelled use |  |
| 25 | Parachute-Priest Pager (274761) | 26.5 |  |  |  | 26.5 | 29.7 | 27.1 | 23.9 | 16.5 | 11.2 | 28.2 | top |  |
| 26 | Sayaad Charm (284231) | 26.5 |  |  |  | 26.5 | 29.7 | 27.1 | 23.9 | 16.5 | 11.2 | 28.2 | top |  |
| 27 | Inverted Stopwatch (278975) | 27.3 |  |  |  | 27.3 | 13.0 | 29.0 | 12.9 | 20.1 | 16.6 | 23.6 | top |  |
| 28 | Scalding Flamehoof (280074) | 28.3 |  |  |  | 28.3 | 27.8 | 27.9 | 20.7 | 25.1 | 22.5 | 23.4 | top |  |
| 30 | Talisman of Arathor (21117) | 24.6 |  |  |  | 24.6 | 26.4 | 24.8 | 19.7 | 22.5 | 15.1 | 18.9 | unvalued: unmodelled use |  |
| 31 | Blackhand's Breadth (13965) | 15.9 | 7.9 |  |  | 23.9 | 21.9 | 23.8 | 21.3 | 25.4 | 24.4 | 26.2 | top |  |
| 35 | Cannonball Runner (13382) | 6.3 |  |  |  | 6.3 | 18.7 | 4.7 | 6.2 | 6.2 | 6.8 | 6.8 | unvalued: unmodelled use |  |
| 56 | Vigilance Charm (18370) | 5.9 |  |  |  | 5.9 | 6.3 | 6.0 | 5.4 | 6.3 | 6.0 | 5.9 | guide |  |
| 70 | Heart of Noxxion (17744) | 1.9 |  |  |  | 1.9 | 1.6 | 1.9 | 1.6 | 1.1 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 71 | Ankh of Life (1713) | 1.0 |  |  |  | 1.0 | 0.8 | 0.7 | 1.0 | 2.1 | 0.8 | 0.8 | unvalued: unmodelled use |  |
| 76 | Thunderbrew's Boot Flask (744) | 0.6 |  |  |  | 0.6 | 0.5 | 0.5 | 0.7 | 1.4 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 79 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (34 of 594 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 436.7 |  |  | 436.7 | 436.7 | 436.7 | 436.7 | 436.7 | 436.7 | 436.7 | top, current |  |
| 2 | Stormwraith's Talon (278220) | 72.7 |  | 126.6 |  | 199.4 | 196.2 | 205.0 | 186.8 | 197.2 | 180.7 | 197.9 | top |  |
| 3 | Greenhammer (279261) | 67.9 |  | 108.9 |  | 176.7 | 201.2 | 173.3 | 159.0 | 168.6 | 162.7 | 165.7 | top, guide |  |
| 4 | Eskhandar's Right Claw (18203) | 0.0 | 23.9 | 166.8 | 5.1 | 195.8 | 195.8 | 195.8 | 195.8 | 195.8 | 195.8 | 195.8 | top |  |
| 5 | Amalgamation Splitter (280207) | 67.4 |  | 127.1 |  | 194.5 | 191.7 | 193.5 | 169.5 | 182.7 | 179.3 | 180.1 | top |  |
| 6 | Secare'alas, Edge of Shattering Skies (278461) | 36.0 | 9.5 | 107.8 |  | 153.3 | 186.9 | 149.5 | 149.1 | 151.6 | 147.1 | 150.1 | top |  |
| 7 | Bandalar's Grasp (278209) | 82.1 |  | 65.1 |  | 147.3 | 172.9 | 141.4 | 145.5 | 145.9 | 145.9 | 148.1 | top |  |
| 8 | Beastbreaker (278222) | 22.0 |  | 139.5 |  | 161.5 | 163.1 | 161.7 | 157.6 | 160.3 | 154.8 | 157.4 | top |  |
| 9 | Hand of Edward the Odd (2243) | 59.3 | 2.5 | 92.8 |  | 154.6 | 151.8 | 151.9 | 157.3 | 155.2 | 157.1 | 157.5 | top, guide |  |
| 10 | Deepscar Knucklebreaker (278555) | 25.0 |  | 128.6 |  | 153.7 | 153.9 | 153.8 | 149.5 | 153.6 | 149.1 | 151.9 | top |  |
| 11 | Deathbringer (17068) | 0.0 | 13.2 | 137.1 |  | 150.3 | 150.3 | 150.3 | 150.3 | 150.3 | 150.3 | 150.3 | top |  |
| 12 | The Tangleclaw (278668) | 86.2 |  | 64.1 |  | 150.3 | 148.0 | 147.1 | 146.2 | 145.7 | 144.1 | 148.7 | top |  |
| 13 | Blood Talon (12795) | 0.0 | 17.1 | 133.0 |  | 150.1 | 150.1 | 150.1 | 150.1 | 150.1 | 150.1 | 150.1 | top |  |
| 14 | Matron's Call (278551) | 67.3 |  | 81.4 |  | 148.7 | 148.6 | 147.1 | 145.9 | 147.6 | 142.3 | 145.6 | top |  |
| 15 | The Jaw Breaker (22322) | 17.5 |  | 127.0 |  | 144.5 | 142.7 | 144.5 | 141.9 | 146.1 | 145.0 | 146.8 | top |  |
| 16 | Dreadmire Hatchet (278227) | 24.3 |  | 119.8 |  | 144.1 | 145.9 | 144.4 | 140.1 | 143.1 | 137.6 | 140.2 | top |  |
| 17 | Lefty's Brass Knuckle (22317) | 43.5 |  | 97.2 |  | 140.8 | 137.3 | 139.8 | 122.8 | 132.5 | 135.2 | 132.9 | top |  |
| 18 | Well Balanced Axe (18347) | 57.7 |  | 82.4 |  | 140.1 | 138.2 | 139.3 | 119.5 | 130.4 | 126.4 | 127.7 | top |  |
| 19 | Timeworn Mace (18376) | 39.1 |  | 97.2 |  | 136.3 | 139.5 | 136.7 | 129.0 | 135.4 | 123.8 | 129.1 | top |  |
| 20 | Riftbite (278665) | 0.0 |  | 138.5 |  | 138.5 | 138.5 | 138.5 | 138.5 | 138.5 | 138.5 | 138.5 | top |  |
| 21 | Ironfoe (11684) | 0.0 | 41.3 | 97.1 |  | 138.4 | 138.4 | 138.4 | 138.4 | 138.4 | 138.4 | 138.4 | top, guide |  |
| 22 | Mastersmith's Hammer (18048) | 74.3 |  | 39.2 |  | 113.5 | 138.2 | 108.9 | 109.4 | 111.4 | 107.3 | 111.0 | top |  |
| 23 | Bloodfist (11744) | 17.9 | 15.3 | 103.2 |  | 136.5 | 137.8 | 136.7 | 133.3 | 135.4 | 130.8 | 133.0 | top |  |
| 24 | Masterwork Stormhammer (12794) | 0.0 | 8.7 | 127.9 |  | 136.7 | 136.7 | 136.7 | 136.7 | 136.7 | 136.7 | 136.7 | top, guide |  |
| 25 | Flurry Axe (871) | 0.0 | 36.8 | 97.6 |  | 134.4 | 134.4 | 134.4 | 134.4 | 134.4 | 134.4 | 134.4 | top |  |
| 83 | Fist of Stone (17733) | 27.4 |  | 61.1 |  | 88.5 | 90.5 | 88.7 | 83.2 | 86.8 | 78.1 | 82.2 | unvalued: unmodelled chance on hit |  |
| 90 | Hurd Smasher (13198) | 0.0 |  | 86.6 |  | 86.6 | 86.6 | 86.6 | 86.6 | 86.6 | 86.6 | 86.6 | unvalued: unmodelled chance on hit |  |
| 112 | Fist of the Damned (10804) | 8.0 |  | 64.5 |  | 72.5 | 73.5 | 72.5 | 68.9 | 74.2 | 75.0 | 71.9 | unvalued: unmodelled chance on hit |  |
| 117 | Demonfork (12621) | 0.0 |  | 72.2 |  | 72.2 | 72.2 | 72.2 | 72.2 | 72.2 | 72.2 | 72.2 | unvalued: unmodelled chance on hit |  |
| 120 | Serenity (12781) | 0.0 |  | 70.2 |  | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of Stone (17943) | 6.4 |  | 62.7 |  | 69.0 | 69.7 | 69.0 | 67.8 | 69.9 | 67.2 | 68.3 | unvalued: unmodelled chance on hit |  |
| 130 | Julie's Dagger (6660) | 0.0 |  | 66.1 |  | 66.1 | 66.1 | 66.1 | 66.1 | 66.1 | 66.1 | 66.1 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Dagger (10697) | 4.8 |  | 48.9 |  | 53.7 | 54.0 | 53.8 | 53.3 | 53.9 | 53.6 | 53.6 | unvalued: unmodelled use |  |
| 157 | Keris of Zul'Serak (12582) | 0.0 | 4.6 | 37.2 |  | 41.8 | 41.8 | 41.8 | 41.8 | 41.8 | 41.8 | 41.8 | guide |  |

## offhand (47 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 489.6 |  |  |  | 489.6 | 542.4 | 490.1 | 390.1 | 561.9 | 407.6 | 473.1 | top, top shield |  |
| 2 | Barrow Bastion (278992) | 493.6 |  |  |  | 493.6 | 540.3 | 494.1 | 391.3 | 558.9 | 420.4 | 476.4 | top, top shield, current |  |
| 3 | Crystalline Rampart (278658) | 483.4 |  |  |  | 483.4 | 556.4 | 480.2 | 400.6 | 549.1 | 395.0 | 472.4 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 457.6 |  |  |  | 457.6 | 502.0 | 458.0 | 374.0 | 519.3 | 368.5 | 444.2 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 405.6 |  |  |  | 405.6 | 448.3 | 406.2 | 331.7 | 468.1 | 342.7 | 413.9 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 403.8 |  |  |  | 403.8 | 447.7 | 404.0 | 318.2 | 466.6 | 345.4 | 392.1 | top, top shield |  |
| 7 | Darrowshire Strongguard (14002) | 387.8 |  |  |  | 387.8 | 429.4 | 388.1 | 310.6 | 445.5 | 322.5 | 377.3 | top, top shield |  |
| 8 | Antique Bulwark (281637) | 384.8 |  |  |  | 384.8 | 426.1 | 385.2 | 304.6 | 440.3 | 322.2 | 369.8 | top, top shield |  |
| 9 | Observer's Shield (18485) | 375.9 |  |  |  | 375.9 | 438.7 | 373.0 | 311.6 | 428.0 | 307.4 | 368.0 | top, top shield |  |
| 10 | Sacred Protector (16998) | 385.3 |  |  |  | 385.3 | 425.5 | 385.8 | 316.0 | 436.9 | 307.7 | 372.1 | top, top shield |  |
| 11 | Skullflame Shield (1168) | 376.2 | 5.5 |  |  | 381.7 | 423.2 | 382.2 | 313.2 | 434.6 | 305.5 | 376.0 | top, top shield, guide |  |
| 12 | Raptorscale Bulwark (280014) | 376.5 |  |  |  | 376.5 | 413.6 | 377.4 | 305.1 | 432.5 | 317.3 | 371.5 | top |  |
| 13 | Rattlecage Buckler (14528) | 379.7 |  |  |  | 379.7 | 419.3 | 380.0 | 313.7 | 429.3 | 304.4 | 371.8 | top, top shield |  |
| 14 | Draconian Aegis of the Legion (22336) | 373.6 |  |  |  | 373.6 | 412.5 | 373.5 | 306.5 | 427.9 | 303.6 | 365.6 | top |  |
| 15 | Intricately Runed Shield (18696) | 366.7 |  |  |  | 366.7 | 405.1 | 367.0 | 300.8 | 425.8 | 314.0 | 378.2 | top, top shield |  |
| 16 | Avalanchion's Stony Hide (18673) | 371.6 |  |  |  | 371.6 | 410.7 | 372.3 | 303.2 | 424.7 | 304.6 | 368.8 | top |  |
| 17 | Bloodfur Bulwark (280063) | 387.0 |  |  |  | 387.0 | 421.0 | 387.4 | 292.1 | 424.7 | 324.9 | 360.5 | top, top shield |  |
| 18 | Crest of Supremacy (10835) | 375.7 |  |  |  | 375.7 | 411.6 | 375.4 | 297.4 | 424.1 | 314.3 | 361.5 | top |  |
| 19 | Husk of Nerub'enkan (13529) | 371.1 |  |  |  | 371.1 | 410.5 | 371.5 | 300.1 | 423.7 | 301.7 | 359.9 | top |  |
| 20 | Triumphant Shield of the Monkey (15687, suffix 614) | 380.6 |  |  |  | 380.6 | 414.1 | 380.1 | 300.5 | 422.1 | 307.4 | 364.1 | top |  |
| 21 | Argent Defender (13243) | 368.4 |  |  |  | 368.4 | 407.9 | 368.9 | 300.0 | 421.0 | 294.7 | 357.3 | top |  |
| 22 | Burrow Barricade (274418) | 370.7 |  |  |  | 370.7 | 410.3 | 371.3 | 301.6 | 420.8 | 292.9 | 355.5 | top |  |
| 23 | Masterwork Shield of Blocking (10271, suffix 1678) | 384.6 |  |  |  | 384.6 | 412.2 | 384.9 | 266.3 | 401.9 | 321.0 | 322.1 | top |  |
| 23 | Masterwork Shield of the Monkey (10271, suffix 612) | 378.2 |  |  |  | 378.2 | 411.4 | 377.6 | 298.5 | 419.8 | 305.9 | 362.2 | top |  |
| 24 | Hyperion Shield of Blocking (10367, suffix 1678) | 384.6 |  |  |  | 384.6 | 412.2 | 384.9 | 266.3 | 401.9 | 321.0 | 322.1 | top |  |
| 24 | Hyperion Shield of the Monkey (10367, suffix 612) | 378.2 |  |  |  | 378.2 | 411.4 | 377.6 | 298.5 | 419.8 | 305.9 | 362.2 | top |  |
| 25 | Exalted Shield of Blocking (14982, suffix 1677) | 384.6 |  |  |  | 384.6 | 412.2 | 384.9 | 266.3 | 401.9 | 321.0 | 322.1 | top |  |
| 25 | Exalted Shield of the Monkey (14982, suffix 612) | 378.2 |  |  |  | 378.2 | 411.4 | 377.6 | 298.5 | 419.8 | 305.9 | 362.2 | top |  |
| 27 | Barrier Shield (18499) | 373.5 |  |  |  | 373.5 | 406.7 | 373.7 | 281.9 | 416.9 | 325.1 | 359.6 | top, top shield |  |
| 29 | Mercurial Guard of Blocking (10158, suffix 1677) | 379.9 |  |  |  | 379.9 | 406.9 | 380.2 | 262.4 | 396.3 | 316.8 | 317.1 | top |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 62.6 |  |  |  | 62.6 | 61.1 | 61.9 | 41.1 | 52.6 | 47.0 | 49.1 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 62.6 |  |  |  | 62.6 | 61.1 | 61.9 | 41.1 | 52.6 | 47.0 | 49.1 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 62.6 |  |  |  | 62.6 | 61.1 | 61.9 | 41.1 | 52.6 | 47.0 | 49.1 | top held |  |
| 93 | Elegant Scepter of the Monkey (15940, suffix 611) | 56.9 |  |  |  | 56.9 | 55.5 | 56.3 | 37.4 | 47.8 | 42.7 | 44.6 | top held |  |
| 94 | Bonecaster's Star of the Monkey (15986, suffix 611) | 56.9 |  |  |  | 56.9 | 55.5 | 56.3 | 37.4 | 47.8 | 42.7 | 44.6 | top held |  |
| 95 | Astral Orb of the Monkey (15987, suffix 611) | 56.9 |  |  |  | 56.9 | 55.5 | 56.3 | 37.4 | 47.8 | 42.7 | 44.6 | top held |  |
| 96 | Resplendent Orb of the Monkey (15988, suffix 611) | 56.9 |  |  |  | 56.9 | 55.5 | 56.3 | 37.4 | 47.8 | 42.7 | 44.6 | top held |  |
| 97 | Tome of Knowledge (13385) | 55.9 |  |  |  | 55.9 | 55.1 | 55.4 | 40.7 | 48.7 | 44.6 | 46.2 | top held |  |
| 98 | Despair's End (278405) | 53.4 |  |  |  | 53.4 | 55.7 | 53.4 | 47.7 | 50.1 | 39.5 | 45.5 | top held |  |
| 99 | Insurgent's Manifesto (271932) | 51.1 |  |  |  | 51.1 | 53.9 | 51.3 | 43.7 | 47.5 | 35.2 | 41.8 | top held |  |
| 101 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 51.2 |  |  |  | 51.2 | 50.0 | 50.6 | 33.6 | 43.0 | 38.4 | 40.2 | top held |  |
| 106 | Arachnidian Branch of Agility (15985, suffix 212) | 45.3 |  |  |  | 45.3 | 40.8 | 44.0 | 24.7 | 35.3 | 38.6 | 36.0 | top held |  |
| 112 | Ancient Cornerstone Grimoire (17067) | 41.7 |  |  |  | 41.7 | 42.3 | 41.0 | 39.5 | 40.4 | 34.5 | 37.9 | top held, unvalued: unmodelled use |  |
| 120 | Book of the Dead (13353) | 31.1 |  |  |  | 31.1 | 32.2 | 31.0 | 28.8 | 30.1 | 23.2 | 26.6 | unvalued: unmodelled use |  |
| 127 | Furbolg Medicine Pouch (16768) | 24.6 |  |  |  | 24.6 | 26.4 | 24.8 | 19.7 | 22.5 | 15.1 | 18.9 | unvalued: unmodelled use |  |
| 153 | Testament of Hope (13315) | 4.3 |  |  |  | 4.3 | 4.1 | 4.1 | 4.5 | 4.8 | 4.5 | 4.5 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -43.6 |  |  |  | -43.6 | -39.2 | -42.7 | -21.1 | -31.6 | -36.9 | -34.0 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 11.2 |  |  | 11.2 | 11.2 | 11.2 | 11.2 | 11.2 | 11.2 | 11.2 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

