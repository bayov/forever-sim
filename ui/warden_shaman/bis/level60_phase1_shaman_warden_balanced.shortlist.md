# Shortlist: shaman_warden_balanced

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b81e0c652a0727d29447`, in 6m37s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 309.0 (below 440 Defense), miss+dodge+parry+block 53.4% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 58.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 47.3267, Parry 36.4109, Dodge 31.5385, Crit 19.1252, Hit 12.1700, Defense 4.1880
- below 8% hit: Expertise 76.7942, Hit 55.8377, Parry 35.1274, Dodge 31.7753, Crit 11.5938, Defense 4.3058
- above 8% hit: Expertise 48.0565, Parry 36.0258, Dodge 31.5204, Crit 19.4153, Hit 14.8205, Defense 4.2053
- below 440 Defense: Expertise 51.5128, Parry 33.3941, Dodge 29.9188, Crit 16.0181, Hit 13.3899, Defense 3.8154
- above 440 Defense: Expertise 53.1105, Parry 36.8094, Dodge 33.7320, Crit 16.5423, Hit 12.9055, Defense 4.5116
- below uncrushable: Expertise 48.1887, Parry 44.3102, Dodge 42.6595, Block 17.9562, Crit 17.0293, Hit 11.8040
- above uncrushable: Expertise 48.9334, Parry 34.4370, Dodge 31.2318, Crit 17.6137, Hit 11.8248, Defense 3.5186

## head (35 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Roostkeeper's Visage (278273) | 199.0 |  |  |  | 199.0 | 221.3 | 199.8 | 195.4 | 191.7 | 202.1 | 185.4 | top |  |
| 2 | Crown of the Crescent Hunt (278302) | 216.3 |  |  |  | 216.3 | 189.0 | 216.2 | 198.0 | 192.4 | 210.8 | 187.0 | top | yes |
| 3 | Howling Peak Helm (279515) | 208.6 |  |  |  | 208.6 | 182.7 | 208.6 | 191.3 | 184.2 | 202.4 | 181.6 | top |  |
| 4 | Spiritcaller Headdress (280963) | 159.4 |  |  | 6.2 | 165.7 | 203.5 | 168.9 | 159.4 | 146.0 | 150.9 | 152.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Helm of the Murkwatch (278417) | 164.4 |  |  |  | 164.4 | 203.2 | 167.7 | 154.9 | 142.1 | 145.7 | 148.3 | top |  |
| 6 | Mask of Festering Madness (278237) | 167.4 |  |  |  | 167.4 | 196.5 | 170.2 | 157.2 | 151.8 | 164.8 | 146.5 | top |  |
| 7 | Mask of the Dreadmother (278936) | 187.4 |  |  |  | 187.4 | 173.4 | 187.4 | 176.3 | 175.2 | 196.4 | 166.9 | top |  |
| 8 | Black Dragonscale Helm (252605) | 195.2 |  |  |  | 195.2 | 166.8 | 196.0 | 176.4 | 174.7 | 191.3 | 171.8 | top |  |
| 9 | Mask of the Unforgiven (13404) | 115.8 |  |  |  | 115.8 | 194.4 | 121.5 | 109.4 | 106.8 | 114.8 | 103.6 | top |  |
| 10 | Spiritcaller Crown (280957) | 179.6 |  |  | 11.5 | 191.1 | 178.1 | 191.4 | 180.7 | 169.7 | 179.4 | 174.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Outlaw's Collar (279253) | 183.5 |  |  |  | 183.5 | 152.4 | 183.6 | 168.1 | 160.4 | 172.5 | 161.6 | top, current |  |
| 12 | Beaststalker's Cap (16677) | 170.9 |  |  | 11.9 | 182.8 | 163.9 | 182.8 | 168.8 | 161.4 | 174.5 | 160.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Helm of Narv (2245) | 179.2 |  |  |  | 179.2 | 160.4 | 178.9 | 166.6 | 154.8 | 166.7 | 156.8 | top, guide |  |
| 14 | Helmet of Ten Storms (16947) | 173.0 |  |  |  | 173.0 | 160.6 | 174.0 | 157.8 | 146.0 | 152.1 | 154.1 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Face of The Five Thunders (227021) | 162.8 |  |  | 8.5 | 171.3 | 157.9 | 172.1 | 159.5 | 149.7 | 155.7 | 157.5 | top |  |
| 16 | Coif of The Five Thunders (227002) | 160.1 |  |  | 8.5 | 168.6 | 155.2 | 169.7 | 156.7 | 147.8 | 154.6 | 154.9 | top |  |
| 17 | Backwood Helm (18421) | 167.4 |  |  |  | 167.4 | 143.3 | 167.7 | 151.1 | 146.3 | 159.2 | 145.3 | top, guide |  |
| 18 | Dinofrill Casque (280019) | 165.5 |  |  |  | 165.5 | 141.5 | 165.6 | 150.3 | 141.2 | 153.9 | 143.8 | top, guide |  |
| 19 | Spiritcaller Helmet (280951) | 159.4 |  |  | 3.1 | 162.5 | 159.0 | 163.4 | 150.9 | 139.8 | 143.5 | 146.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 20 | Shapeshifter's Helm (270117) | 149.6 |  |  |  | 149.6 | 133.9 | 149.7 | 137.8 | 139.9 | 159.3 | 129.9 | top |  |
| 21 | Skyfury Helm (20134) | 157.7 |  |  |  | 157.7 | 142.5 | 158.5 | 145.0 | 135.8 | 140.3 | 143.2 | top |  |
| 22 | Warbear Helm (252485) | 156.8 |  |  |  | 156.8 | 141.0 | 156.6 | 149.1 | 139.3 | 147.3 | 141.9 | top |  |
| 23 | Crown of The Five Thunders (227013) | 143.7 |  |  | 8.5 | 152.2 | 141.7 | 153.1 | 139.4 | 130.5 | 134.6 | 136.7 | set partner |  |
| 24 | Blue Dragonscale Helm (252604) | 111.2 |  |  |  | 111.2 | 150.9 | 114.5 | 103.7 | 97.3 | 102.9 | 100.5 | top |  |
| 26 | Defias Enforcer's Mask (287019) | 123.7 |  |  |  | 123.7 | 149.7 | 124.5 | 124.8 | 118.5 | 114.2 | 118.2 | top, unvalued: set not in the sim |  |
| 27 | Tattered Leather Hood (18698) | 116.2 |  |  |  | 116.2 | 149.1 | 118.6 | 110.5 | 101.9 | 106.9 | 103.1 | top |  |
| 31 | Shadowcraft Cap (16707) | 134.2 |  |  | 8.8 | 143.0 | 126.6 | 142.8 | 133.6 | 129.7 | 138.8 | 126.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Coif of Elements (16667) | 132.9 |  |  | 9.3 | 142.2 | 137.9 | 142.9 | 132.9 | 124.6 | 128.7 | 129.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Savage Gladiator Helm (11729) | 141.0 |  |  |  | 141.0 | 127.6 | 140.8 | 131.1 | 120.6 | 130.1 | 124.1 | guide: set not in the sim |  |
| 68 | Dreadmist Mask (16698) | 100.4 |  |  | 9.3 | 109.7 | 106.5 | 110.4 | 104.5 | 99.5 | 99.6 | 101.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Wildheart Cowl (16720) | 94.3 |  |  | 14.2 | 108.5 | 106.8 | 109.1 | 102.7 | 98.8 | 98.8 | 100.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Magister's Crown (16686) | 96.4 |  |  | 9.3 | 105.7 | 100.8 | 106.4 | 100.5 | 96.1 | 98.1 | 98.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Crown (16693) | 92.8 |  |  | 9.3 | 102.1 | 99.7 | 102.8 | 96.9 | 92.8 | 92.4 | 94.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | 7.4 | 6.2 | 7.3 | 7.0 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (31 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 115.0 |  |  |  | 115.0 | 142.7 | 115.8 | 117.1 | 118.0 | 119.1 | 111.5 | top | yes |
| 2 | Horn of Ve'han (275736) | 59.1 |  |  |  | 59.1 | 115.4 | 62.6 | 58.2 | 58.1 | 62.8 | 53.4 | top |  |
| 3 | Oath of Elune (278538) | 101.5 |  |  |  | 101.5 | 99.9 | 101.6 | 97.4 | 99.5 | 114.4 | 95.2 | top |  |
| 4 | Gorget of Remorse (278475) | 77.6 |  |  |  | 77.6 | 112.4 | 79.3 | 80.3 | 77.8 | 73.6 | 77.0 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 79.6 |  |  |  | 79.6 | 111.3 | 82.5 | 74.3 | 73.2 | 76.6 | 74.5 | top |  |
| 6 | Skywarden Pendant (278298) | 73.9 |  |  |  | 73.9 | 106.7 | 76.3 | 71.0 | 69.8 | 74.3 | 65.8 | top |  |
| 7 | Talisman of Evasion (13177) | 80.9 |  |  |  | 80.9 | 75.8 | 80.8 | 74.9 | 84.3 | 104.6 | 73.0 | top, guide |  |
| 8 | Star of Mystaria (12103) | 45.8 |  |  |  | 45.8 | 102.0 | 49.4 | 46.0 | 43.8 | 41.4 | 42.9 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 90.8 |  |  |  | 90.8 | 74.9 | 90.6 | 85.8 | 86.4 | 94.7 | 81.3 | top, current |  |
| 10 | Eskhandar's Collar (18205) | 82.0 |  |  | 8.3 | 90.3 | 81.5 | 90.5 | 84.7 | 84.8 | 93.8 | 85.8 | top |  |
| 11 | Nacreous Shell Necklace (22403) | 50.5 |  |  |  | 50.5 | 92.2 | 53.3 | 50.3 | 47.6 | 46.8 | 47.9 | top |  |
| 12 | Evil Eye Pendant (18381) | 74.7 |  |  |  | 74.7 | 64.3 | 74.6 | 68.1 | 75.6 | 91.5 | 63.3 | top, guide |  |
| 13 | Everstaring Abomination Eye (284097) | 42.6 |  |  |  | 42.6 | 85.7 | 45.3 | 42.8 | 38.9 | 36.6 | 39.5 | top |  |
| 14 | Beads of Ogre Might (22150) | 39.5 |  |  |  | 39.5 | 81.8 | 42.2 | 40.9 | 38.5 | 36.4 | 37.9 | top |  |
| 15 | Verek's Collar (11755) | 66.3 |  |  |  | 66.3 | 65.8 | 66.4 | 63.6 | 67.5 | 80.1 | 63.3 | top, guide |  |
| 16 | Pendant of Celerity (22340) | 42.4 |  |  |  | 42.4 | 78.6 | 44.9 | 41.0 | 42.3 | 45.7 | 37.6 | top |  |
| 17 | Shockseed Amulet (278546) | 73.0 |  |  |  | 73.0 | 63.0 | 73.5 | 69.3 | 66.0 | 66.2 | 69.0 | top |  |
| 18 | Prismatic Pendant of Eluding (12048, suffix 1773) | 58.8 |  |  |  | 58.8 | 52.2 | 58.6 | 54.8 | 60.2 | 73.2 | 54.4 | top |  |
| 19 | King's Covenant (278495) | 48.1 |  |  |  | 48.1 | 72.3 | 50.1 | 47.4 | 46.9 | 47.1 | 46.8 | top |  |
| 20 | Medallion of Grand Marshal Morris (13091) | 57.5 |  |  |  | 57.5 | 57.9 | 57.7 | 53.4 | 58.2 | 71.0 | 49.5 | top |  |
| 21 | Jungle Necklace of Eluding (12046, suffix 1769) | 55.7 |  |  |  | 55.7 | 50.0 | 55.6 | 52.0 | 57.2 | 69.8 | 51.8 | top |  |
| 22 | Scout's Medallion (19534) | 67.7 |  |  |  | 67.7 | 55.4 | 67.5 | 63.2 | 62.8 | 69.3 | 59.1 | top |  |
| 23 | Lady Maye's Pendant (14558) | 66.7 |  |  |  | 66.7 | 63.3 | 67.2 | 64.0 | 60.9 | 61.4 | 62.8 | top |  |
| 24 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 52.7 |  |  |  | 52.7 | 47.7 | 52.6 | 49.3 | 54.3 | 66.4 | 49.3 | top |  |
| 25 | Swamp Pendant of Eluding (12045, suffix 1768) | 52.7 |  |  |  | 52.7 | 47.7 | 52.6 | 49.3 | 54.3 | 66.4 | 49.3 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 65.4 |  |  |  | 65.4 | 57.3 | 65.3 | 63.0 | 60.4 | 63.6 | 60.0 | top |  |
| 27 | Sentimental Locket (276740) | 19.9 |  |  |  | 19.9 | 63.1 | 22.5 | 21.5 | 21.2 | 20.1 | 20.2 | top |  |
| 28 | Arctic Pendant of Eluding (12044, suffix 1763) | 49.7 |  |  |  | 49.7 | 45.4 | 49.6 | 46.5 | 51.4 | 63.0 | 46.7 | top |  |
| 37 | Woven Ivy Necklace (19159) | 56.2 |  |  |  | 56.2 | 48.0 | 56.0 | 53.6 | 52.3 | 56.0 | 50.8 | top |  |
| 38 | Riptide Pendant (278933) | 55.8 |  |  |  | 55.8 | 46.4 | 56.1 | 52.9 | 50.7 | 50.9 | 53.6 | top |  |
| 86 | Lei of Lilies (1315) | 25.9 |  |  |  | 25.9 | 26.7 | 26.0 | 24.8 | 22.9 | 20.5 | 23.2 | unvalued: unmodelled use |  |

## shoulder (37 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of the Hollow God (278431) | 143.5 |  |  |  | 143.5 | 203.6 | 148.0 | 135.8 | 124.8 | 129.1 | 129.6 | top |  |
| 2 | Spaulders of the King's Hunt (278410) | 165.0 |  |  |  | 165.0 | 194.7 | 167.8 | 153.4 | 145.0 | 154.3 | 144.7 | top |  |
| 3 | Defiler's Chain Pauldrons (20158) | 174.4 |  |  | 9.4 | 183.7 | 163.8 | 183.7 | 169.3 | 161.7 | 176.2 | 161.2 | top, current | yes |
| 4 | Spaulders of The Five Thunders (227019) | 149.4 |  |  | 8.5 | 157.9 | 183.0 | 158.9 | 155.0 | 148.3 | 148.6 | 149.6 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 154.4 |  |  |  | 154.4 | 182.3 | 156.7 | 145.4 | 144.1 | 162.2 | 138.5 | top |  |
| 6 | Darkspear Epaulets (272106) | 170.5 |  |  |  | 170.5 | 140.1 | 170.4 | 153.2 | 149.2 | 167.0 | 146.3 | top, guide |  |
| 7 | Defiler's Mail Pauldrons (20203) | 159.2 |  |  | 9.8 | 169.0 | 156.7 | 169.2 | 157.1 | 148.4 | 157.7 | 151.2 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 115.0 |  |  | 8.5 | 123.5 | 162.9 | 126.6 | 116.7 | 107.6 | 112.0 | 112.2 | top |  |
| 9 | Twin Fang Mantle (278660) | 146.5 |  |  |  | 146.5 | 153.2 | 147.8 | 139.2 | 133.7 | 141.8 | 133.0 | top |  |
| 10 | Defiler's Leather Shoulders (20194) | 142.6 |  |  | 9.8 | 152.4 | 135.2 | 152.1 | 142.0 | 135.7 | 146.8 | 134.2 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 146.1 |  |  | 5.4 | 151.5 | 137.6 | 151.6 | 141.5 | 134.1 | 142.9 | 134.7 | top |  |
| 12 | Spaulders of Containment (287022) | 123.8 |  |  |  | 123.8 | 150.2 | 124.6 | 123.0 | 116.1 | 114.8 | 117.3 | top |  |
| 13 | Spiritcaller Spaulders (280956) | 138.1 |  |  | 11.5 | 149.6 | 143.5 | 149.9 | 141.7 | 129.8 | 135.2 | 137.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Darkspear Pauldrons (272105) | 148.0 |  |  |  | 148.0 | 118.3 | 147.9 | 134.0 | 133.0 | 147.9 | 128.1 | top |  |
| 15 | Spiritcaller Mantle (280962) | 138.6 |  |  | 6.2 | 144.8 | 132.1 | 145.6 | 132.7 | 122.4 | 128.7 | 130.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Mantle of the Greatstag (278212) | 140.3 |  |  |  | 140.3 | 131.8 | 140.4 | 129.8 | 127.9 | 141.6 | 121.3 | top |  |
| 17 | Dreamless Sky Epaulets (278441) | 102.3 |  |  |  | 102.3 | 141.6 | 105.4 | 99.0 | 93.1 | 93.9 | 95.5 | top |  |
| 18 | Bone Golem Shoulders (18686) | 136.9 |  |  |  | 136.9 | 119.4 | 136.9 | 124.6 | 120.3 | 133.7 | 118.1 | top, guide |  |
| 19 | Savage Gladiator Shoulders (277117) | 94.9 |  |  |  | 94.9 | 135.2 | 97.6 | 90.6 | 81.1 | 83.9 | 85.8 | top, unvalued: set not in the sim |  |
| 20 | Stratholme Militia Shoulderguard (18742) | 134.1 |  |  |  | 134.1 | 114.9 | 133.9 | 121.7 | 118.0 | 132.5 | 114.8 | top |  |
| 21 | Auroral Epaulets (278607) | 94.1 |  |  |  | 94.1 | 134.1 | 97.4 | 89.8 | 86.4 | 89.1 | 87.6 | top |  |
| 22 | Beaststalker's Mantle (16679) | 122.1 |  |  | 11.9 | 134.0 | 123.0 | 134.0 | 123.7 | 116.3 | 124.6 | 117.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Spiritcaller Mantle (276540) | 127.0 |  |  | 6.2 | 133.2 | 121.1 | 133.9 | 121.9 | 112.4 | 118.2 | 119.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Darkspear Shoulderguards (272958) | 133.1 |  |  |  | 133.1 | 127.1 | 133.7 | 123.0 | 113.6 | 119.9 | 119.6 | top |  |
| 25 | Truestrike Shoulders (12927) | 70.1 |  |  |  | 70.1 | 133.3 | 74.0 | 69.2 | 63.4 | 62.9 | 64.2 | top |  |
| 26 | Gravesilk Mantle (278942) | 128.8 |  |  |  | 128.8 | 124.3 | 129.3 | 118.8 | 107.4 | 112.4 | 114.3 | top |  |
| 29 | Spiritcaller Epaulets (280944) | 119.8 |  |  | 3.1 | 122.9 | 119.5 | 123.4 | 113.6 | 103.8 | 107.7 | 109.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Shadowcraft Spaulders (16708) | 106.6 |  |  | 8.8 | 115.3 | 106.1 | 115.5 | 106.6 | 105.4 | 117.1 | 100.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Pauldrons of Elements (16669) | 106.3 |  |  | 9.3 | 115.7 | 112.0 | 116.1 | 108.9 | 100.4 | 104.2 | 105.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Mantle of The Five Thunders (227011) | 99.6 |  |  | 8.5 | 108.1 | 105.7 | 108.5 | 99.8 | 91.9 | 95.4 | 96.2 | set partner |  |
| 58 | Stormshroud Shoulders (15058) | 94.8 |  |  | 2.7 | 97.5 | 88.4 | 97.7 | 89.4 | 87.9 | 99.2 | 90.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Wildheart Spaulders (16718) | 79.1 |  |  | 14.2 | 93.3 | 90.7 | 93.8 | 88.0 | 83.5 | 85.1 | 85.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Dreadmist Mantle (16701) | 77.2 |  |  | 9.3 | 86.5 | 82.8 | 86.9 | 82.7 | 77.2 | 78.6 | 80.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Mantle (16689) | 69.3 |  |  | 9.3 | 78.6 | 75.1 | 79.1 | 74.6 | 71.6 | 73.3 | 73.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Mantle (16695) | 61.8 |  |  | 9.3 | 71.2 | 69.3 | 71.7 | 67.2 | 65.5 | 65.9 | 66.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Defias Enforcer's Shoulderpads (276741) | 68.1 |  |  |  | 68.1 | 61.7 | 68.2 | 64.0 | 58.6 | 59.6 | 61.8 | unvalued: set not in the sim |  |
| 175 | Twilight Cultist Mantle (20406) | 8.0 |  |  |  | 8.0 | 7.7 | 8.0 | 6.8 | 5.7 | 6.8 | 6.4 | unvalued: set not in the sim |  |

## back (29 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 128.0 |  |  |  | 128.0 | 155.9 | 128.9 | 128.3 | 129.6 | 134.2 | 121.7 | top | yes |
| 2 | Astral Veil (278539) | 77.0 |  |  |  | 77.0 | 122.1 | 80.3 | 75.4 | 70.8 | 70.9 | 72.4 | top |  |
| 3 | Shifting Cloak (18511) | 107.4 |  |  |  | 107.4 | 93.9 | 107.2 | 99.9 | 103.4 | 120.6 | 96.7 | top, current |  |
| 4 | Cloak of the Unerring (278412) | 83.5 |  |  |  | 83.5 | 119.5 | 86.1 | 82.1 | 78.7 | 81.3 | 77.8 | top |  |
| 5 | Eskhandar's Pelt (18204) | 71.7 |  |  | 8.3 | 80.0 | 114.3 | 82.9 | 76.2 | 70.8 | 70.6 | 74.0 | top |  |
| 6 | Omenfur Pelt (278962) | 103.2 |  |  |  | 103.2 | 109.6 | 104.2 | 97.0 | 94.2 | 102.2 | 90.6 | top |  |
| 7 | Stalwart Cloak (272415) | 60.8 |  |  |  | 60.8 | 102.4 | 63.4 | 58.5 | 51.6 | 52.3 | 54.4 | top |  |
| 8 | Shroud of Bygone Thrones (278514) | 99.0 |  |  |  | 99.0 | 87.4 | 99.0 | 93.9 | 91.6 | 97.4 | 90.3 | top |  |
| 9 | Decayer's Drape (278270) | 52.6 |  |  |  | 52.6 | 95.1 | 55.4 | 55.1 | 51.4 | 50.7 | 51.9 | top |  |
| 10 | Howler's Furs (272414) | 50.1 |  |  |  | 50.1 | 91.9 | 52.7 | 50.5 | 47.0 | 45.6 | 47.0 | top |  |
| 11 | Arcanoweave Cloak (272411) | 47.5 |  |  |  | 47.5 | 89.6 | 50.4 | 46.7 | 45.3 | 45.6 | 45.1 | top |  |
| 12 | Phantom Commander Cloak (278259) | 78.3 |  |  |  | 78.3 | 61.3 | 78.0 | 71.8 | 74.8 | 85.3 | 67.1 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 76.1 |  |  |  | 76.1 | 67.8 | 76.0 | 71.6 | 67.3 | 72.2 | 68.0 | top, guide |  |
| 14 | Regent's Veil (278550) | 76.0 |  |  |  | 76.0 | 73.7 | 76.1 | 72.7 | 68.8 | 74.2 | 68.9 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 74.7 |  |  |  | 74.7 | 61.5 | 74.5 | 69.0 | 68.3 | 76.0 | 64.6 | top |  |
| 16 | Redoubt Cloak (18495) | 69.0 |  |  |  | 69.0 | 68.0 | 69.1 | 64.5 | 64.1 | 73.5 | 60.3 | top, guide |  |
| 17 | Drape of the Black Thorn (278215) | 73.1 |  |  |  | 73.1 | 63.0 | 73.4 | 68.1 | 62.5 | 62.9 | 66.8 | top |  |
| 18 | Sapphiron Drape (17078) | 71.0 |  |  |  | 71.0 | 64.3 | 71.5 | 66.5 | 63.0 | 64.6 | 66.0 | top |  |
| 19 | Cloak of Flames (3475) | 25.5 |  |  |  | 25.5 | 70.2 | 28.2 | 25.0 | 23.6 | 24.1 | 24.8 | top |  |
| 20 | Predator's Shroud (287044) | 69.8 |  |  |  | 69.8 | 61.1 | 69.7 | 65.9 | 62.6 | 66.7 | 62.0 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 48.5 |  |  |  | 48.5 | 68.5 | 49.8 | 46.3 | 40.4 | 41.2 | 43.2 | top |  |
| 22 | The Emperor's New Cape (11930) | 65.9 |  |  |  | 65.9 | 58.0 | 65.7 | 61.9 | 57.7 | 61.6 | 58.1 | top, guide |  |
| 23 | Cape of the Black Baron (13340) | 61.3 |  |  |  | 61.3 | 49.4 | 61.1 | 57.0 | 58.9 | 65.8 | 53.4 | top |  |
| 24 | Deathguard's Cloak (20068) | 63.2 |  |  |  | 63.2 | 57.1 | 63.1 | 61.0 | 58.0 | 59.7 | 57.5 | top |  |
| 25 | Fel Cape (279269) | 61.8 |  |  |  | 61.8 | 52.3 | 62.0 | 56.6 | 51.4 | 52.4 | 55.9 | top |  |
| 26 | Blisterbane Wrap (12552) | 57.4 |  |  |  | 57.4 | 45.7 | 57.2 | 52.5 | 53.5 | 60.9 | 49.1 | top |  |
| 27 | Blackveil Cape (11626) | 55.1 |  |  |  | 55.1 | 44.6 | 54.9 | 50.9 | 53.1 | 59.5 | 48.2 | top |  |
| 28 | Chromatic Cloak (18509) | 59.2 |  |  |  | 59.2 | 52.4 | 59.5 | 53.2 | 49.8 | 52.2 | 56.2 | top |  |
| 70 | Horseman's Unyielding Shroud (284100) | 48.3 |  |  |  | 48.3 | 46.0 | 48.3 | 47.2 | 42.8 | 42.3 | 44.7 | unvalued: set not in the sim |  |

## chest (36 of 2522 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildfang Chainmail (278544) | 223.4 |  |  |  | 223.4 | 243.7 | 226.1 | 206.7 | 196.6 | 213.3 | 195.5 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 237.5 |  |  |  | 237.5 | 204.6 | 237.7 | 216.0 | 206.3 | 225.6 | 207.0 | top | yes |
| 3 | Onyxia Scale Breastplate (15141) | 226.7 |  |  |  | 226.7 | 205.2 | 227.2 | 205.8 | 195.9 | 211.7 | 201.5 | top, current |  |
| 4 | Scarletfang Vest (278935) | 164.6 |  |  |  | 164.6 | 226.4 | 169.6 | 156.8 | 158.2 | 174.1 | 146.1 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 189.4 |  |  |  | 189.4 | 207.4 | 191.6 | 179.0 | 174.5 | 189.2 | 168.8 | top |  |
| 6 | Furbolg Rib Protector (280084) | 158.7 |  |  |  | 158.7 | 206.2 | 162.4 | 147.4 | 139.6 | 152.5 | 137.4 | top, guide |  |
| 7 | Ritualforged Breastplate (280210) | 201.3 |  |  |  | 201.3 | 181.2 | 201.2 | 187.4 | 177.6 | 193.4 | 179.7 | top |  |
| 8 | Tunic of the Restless (278449) | 179.2 |  |  |  | 179.2 | 197.1 | 181.4 | 167.1 | 161.7 | 177.0 | 155.9 | top |  |
| 9 | Beaststalker's Tunic (16674) | 183.8 |  |  | 11.9 | 195.7 | 175.7 | 195.7 | 180.7 | 173.5 | 188.6 | 172.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Chain of the Dark Elder (278314) | 192.3 |  |  |  | 192.3 | 172.4 | 192.6 | 178.6 | 174.9 | 191.6 | 173.4 | top |  |
| 11 | Spiritcaller Armor (280955) | 180.4 |  |  | 11.5 | 191.9 | 183.8 | 192.4 | 181.3 | 166.3 | 173.7 | 175.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Breastplate of the Drowned Moon (278931) | 184.2 |  |  |  | 184.2 | 173.0 | 185.1 | 170.0 | 155.6 | 163.8 | 165.6 | top |  |
| 13 | Chain of The Five Thunders (227024) | 175.0 |  |  | 8.5 | 183.5 | 169.2 | 184.3 | 170.5 | 159.1 | 166.8 | 168.1 | top |  |
| 14 | Ogre Forged Hauberk (18530) | 182.1 |  |  |  | 182.1 | 155.4 | 182.2 | 165.2 | 158.9 | 174.7 | 159.3 | top, guide |  |
| 15 | Savage Gladiator Chain (11726) | 179.5 |  |  |  | 179.5 | 153.4 | 179.8 | 163.6 | 155.1 | 168.1 | 159.2 | top, guide: set not in the sim |  |
| 16 | Spiritcaller Embrace (280961) | 170.9 |  |  | 6.2 | 177.2 | 164.9 | 178.1 | 162.1 | 149.5 | 156.1 | 158.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Vest of the Lightless Sky (278509) | 177.3 |  |  |  | 177.3 | 151.6 | 177.4 | 165.5 | 159.3 | 170.6 | 160.3 | top |  |
| 18 | Dawn Armor (252483) | 168.9 |  |  |  | 168.9 | 176.5 | 171.3 | 153.5 | 156.6 | 176.0 | 145.5 | top |  |
| 19 | Dreambound Husk (278429) | 163.1 |  |  |  | 163.1 | 159.0 | 163.3 | 155.4 | 152.8 | 169.7 | 148.6 | top |  |
| 20 | Bloodmail Hauberk (14611) | 156.7 |  |  | 11.9 | 168.7 | 164.5 | 169.0 | 157.2 | 150.6 | 165.2 | 154.6 | top |  |
| 21 | Breastplate of the Chosen (13090) | 168.5 |  |  |  | 168.5 | 154.5 | 168.6 | 155.5 | 148.4 | 159.2 | 148.7 | top |  |
| 22 | Shadowcraft Tunic (16721) | 144.4 |  |  | 8.8 | 153.2 | 168.1 | 155.0 | 142.6 | 140.6 | 152.5 | 133.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Vest of The Five Thunders (227004) | 157.9 |  |  | 8.5 | 166.5 | 161.7 | 167.3 | 156.7 | 146.3 | 152.0 | 152.1 | top |  |
| 24 | Starshaper Vestments (278307) | 165.6 |  |  |  | 165.6 | 151.1 | 166.6 | 153.7 | 144.2 | 148.9 | 151.5 | top |  |
| 26 | Tunic of The Five Thunders (227016) | 152.7 |  |  | 8.5 | 161.3 | 150.4 | 162.1 | 147.0 | 136.8 | 142.3 | 143.9 | set partner |  |
| 27 | Spiritcaller Breastplate (280950) | 156.5 |  |  | 3.1 | 159.6 | 155.3 | 160.3 | 147.4 | 134.3 | 139.5 | 141.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Robes of Dark Summons (280057) | 83.8 |  |  |  | 83.8 | 159.8 | 88.8 | 83.0 | 76.3 | 75.9 | 78.3 | top |  |
| 31 | Vest of Elements (16666) | 141.4 |  |  | 9.3 | 150.7 | 144.9 | 151.4 | 140.8 | 130.1 | 137.2 | 137.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Defias Enforcer's Chest (287020) | 128.0 |  |  |  | 128.0 | 108.8 | 127.6 | 119.2 | 117.3 | 129.6 | 113.1 | unvalued: set not in the sim |  |
| 75 | Dreadmist Robe (16700) | 104.0 |  |  | 9.3 | 113.3 | 109.9 | 113.9 | 109.1 | 102.3 | 102.3 | 105.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Wildheart Vest (16706) | 98.1 |  |  | 14.2 | 112.3 | 110.6 | 112.9 | 105.3 | 99.7 | 100.3 | 102.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Magister's Robes (16688) | 95.8 |  |  | 9.3 | 105.1 | 101.5 | 105.8 | 99.5 | 95.7 | 96.9 | 97.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Robe (16690) | 95.3 |  |  | 9.3 | 104.6 | 102.1 | 105.3 | 99.1 | 94.6 | 94.5 | 96.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Stormshroud Armor (15056) | 92.2 |  |  | 2.7 | 94.9 | 79.4 | 95.4 | 83.7 | 85.6 | 98.4 | 87.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Dragonscale Breastplate (8367) | 76.6 |  |  |  | 76.6 | 76.4 | 76.6 | 68.7 | 59.6 | 66.1 | 68.2 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | 9.0 | 7.6 | 9.0 | 8.5 | unvalued: set not in the sim |  |

## wrist (34 of 1490 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 129.5 |  |  |  | 129.5 | 153.9 | 130.3 | 128.7 | 127.5 | 131.2 | 121.3 | top |  |
| 2 | Kindred Bands (278499) | 141.8 |  |  |  | 141.8 | 123.8 | 141.9 | 130.3 | 126.2 | 138.5 | 123.8 | top | yes |
| 3 | Sky-Shorn Bracers (278473) | 118.1 |  |  |  | 118.1 | 104.2 | 118.1 | 108.7 | 104.0 | 113.4 | 103.3 | top |  |
| 4 | Dreamsap Wristguards (278542) | 71.2 |  |  |  | 71.2 | 113.7 | 74.2 | 68.7 | 65.3 | 64.5 | 65.6 | top |  |
| 5 | Bracers of Natural Order (278458) | 112.4 |  |  |  | 112.4 | 102.4 | 112.5 | 105.7 | 100.6 | 107.3 | 101.9 | top |  |
| 6 | Slashclaw Bracers (13211) | 72.4 |  |  |  | 72.4 | 110.6 | 75.0 | 67.9 | 64.4 | 67.7 | 63.0 | top, guide |  |
| 7 | Vambraces of Echoing Stone (279494) | 108.5 |  |  |  | 108.5 | 97.1 | 109.2 | 99.0 | 92.3 | 96.9 | 98.1 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 63.7 |  |  |  | 63.7 | 106.0 | 66.4 | 60.8 | 54.0 | 54.5 | 56.5 | top |  |
| 9 | Snowdrift Bindings (278321) | 102.6 |  |  |  | 102.6 | 94.7 | 103.0 | 94.9 | 86.4 | 89.8 | 92.3 | top |  |
| 10 | Forest Stalker's Bracers (19587) | 99.3 |  |  |  | 99.3 | 83.1 | 99.0 | 92.7 | 92.4 | 102.2 | 88.0 | top, current |  |
| 11 | Blackmist Armguards (12966) | 57.3 |  |  |  | 57.3 | 99.0 | 59.9 | 56.4 | 50.8 | 50.7 | 52.9 | top |  |
| 12 | Bands of the Abyss (278435) | 97.1 |  |  |  | 97.1 | 82.9 | 96.9 | 90.7 | 88.2 | 96.0 | 85.2 | top |  |
| 13 | Beaststalker's Bindings (16681) | 83.6 |  |  | 11.9 | 95.5 | 82.8 | 95.3 | 88.0 | 85.6 | 94.7 | 83.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Tranquil Wristguards (279256) | 92.0 |  |  |  | 92.0 | 87.8 | 92.2 | 87.4 | 80.3 | 83.4 | 84.9 | top, guide |  |
| 15 | Forest Stalker's Bracers (19589) | 87.3 |  |  |  | 87.3 | 72.9 | 87.0 | 81.4 | 81.2 | 89.9 | 77.2 | top |  |
| 16 | Bands of The Five Thunders (227017) | 79.6 |  |  | 8.5 | 88.2 | 84.6 | 88.4 | 83.7 | 77.8 | 80.9 | 81.7 | top |  |
| 17 | Black Court Bindings (279047) | 46.2 |  |  |  | 46.2 | 88.3 | 48.9 | 45.8 | 41.4 | 40.9 | 42.6 | top |  |
| 18 | Bindings of The Five Thunders (227001) | 74.7 |  |  | 8.5 | 83.2 | 80.3 | 83.6 | 79.3 | 73.9 | 77.0 | 77.2 | top |  |
| 19 | Lordly Armguards (13135) | 82.3 |  |  |  | 82.3 | 75.5 | 82.4 | 76.4 | 73.2 | 77.9 | 73.1 | top |  |
| 20 | Bindings of Elements (16671) | 61.0 |  |  | 9.3 | 70.3 | 82.4 | 71.4 | 66.0 | 61.8 | 62.9 | 63.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 82.2 |  |  |  | 82.2 | 74.7 | 82.1 | 74.9 | 70.9 | 78.8 | 73.3 | top |  |
| 22 | Shadowcraft Bracers (16710) | 70.8 |  |  | 8.8 | 79.6 | 67.3 | 79.3 | 73.7 | 73.0 | 80.8 | 69.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Rubicund Armguards (11679) | 80.6 |  |  |  | 80.6 | 72.2 | 80.5 | 74.4 | 69.0 | 74.8 | 70.2 | top, guide |  |
| 24 | Satyrhide Armbands (270125) | 79.0 |  |  |  | 79.0 | 66.9 | 78.9 | 71.4 | 71.1 | 80.3 | 67.8 | top |  |
| 25 | Rootsilk Cuffs (279511) | 79.1 |  |  |  | 79.1 | 75.6 | 79.4 | 73.8 | 67.1 | 69.9 | 71.2 | top |  |
| 26 | Windtalker's Wristguards (19582) | 77.6 |  |  |  | 77.6 | 75.0 | 77.8 | 73.3 | 68.4 | 69.4 | 70.0 | top |  |
| 27 | Magistrate's Cuffs (18726) | 72.9 |  |  |  | 72.9 | 71.8 | 73.0 | 67.8 | 66.9 | 76.8 | 63.4 | top |  |
| 28 | Blackmaw Bindings (287030) | 73.9 |  |  |  | 73.9 | 63.1 | 73.8 | 66.7 | 66.8 | 75.2 | 63.2 | top |  |
| 29 | Spitfire Bracers (20481) | 74.9 |  |  |  | 74.9 | 67.4 | 75.0 | 67.9 | 67.2 | 73.3 | 65.1 | top |  |
| 30 | Bracers of The Five Thunders (227009) | 65.8 |  |  | 8.5 | 74.3 | 73.1 | 74.6 | 69.1 | 64.4 | 66.0 | 66.8 | set partner |  |
| 53 | Dreadmist Bracers (16703) | 52.8 |  |  | 9.3 | 62.1 | 60.2 | 62.4 | 59.4 | 56.1 | 56.2 | 57.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Wildheart Bracers (16714) | 45.4 |  |  | 14.2 | 59.7 | 57.4 | 60.0 | 57.0 | 55.8 | 57.5 | 56.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Magister's Bindings (16683) | 47.6 |  |  | 9.3 | 57.0 | 55.6 | 57.3 | 55.2 | 53.3 | 53.1 | 53.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Bracers (16697) | 41.3 |  |  | 9.3 | 50.6 | 50.0 | 50.9 | 48.3 | 46.3 | 45.6 | 47.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1761 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thunderwake Handguards (278510) | 131.6 |  |  |  | 131.6 | 170.1 | 134.7 | 124.6 | 113.9 | 117.7 | 119.4 | top |  |
| 2 | Spiritcaller Gloves (280958) | 122.8 |  |  | 6.2 | 129.0 | 169.5 | 132.1 | 122.2 | 112.8 | 114.8 | 116.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 3 | Voone's Vice Grips (13963) | 109.4 |  |  |  | 109.4 | 165.6 | 113.2 | 103.4 | 95.7 | 101.6 | 96.1 | top, guide |  |
| 4 | Mourning Handguards (279257) | 164.8 |  |  |  | 164.8 | 144.6 | 164.8 | 151.5 | 145.0 | 158.9 | 143.6 | top, current | yes |
| 5 | Gloves of Bitter Service (278464) | 119.7 |  |  |  | 119.7 | 162.4 | 122.6 | 115.1 | 115.5 | 126.7 | 108.7 | top |  |
| 6 | Longwatch Handguards (278205) | 160.1 |  |  |  | 160.1 | 129.9 | 160.2 | 143.3 | 143.8 | 161.4 | 138.1 | top |  |
| 7 | Gauntlets of The Five Thunders (227006) | 107.9 |  |  | 8.5 | 116.5 | 157.3 | 119.6 | 110.5 | 103.0 | 104.9 | 106.0 | top |  |
| 8 | Spiritcaller Gloves (276539) | 111.7 |  |  | 6.2 | 117.9 | 154.3 | 120.7 | 111.6 | 103.1 | 105.0 | 106.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Raider Gloves (272099) | 144.2 |  |  |  | 144.2 | 121.2 | 143.8 | 134.4 | 132.6 | 146.5 | 127.0 | top |  |
| 10 | Quickdraw Gloves (18377) | 130.6 |  |  |  | 130.6 | 122.7 | 130.8 | 121.8 | 125.2 | 144.1 | 117.1 | top |  |
| 11 | Starbreaker Gauntlets (278496) | 141.2 |  |  |  | 141.2 | 128.6 | 141.7 | 132.0 | 121.9 | 127.5 | 130.3 | top |  |
| 12 | Skyfury Gauntlets (20133) | 105.0 |  |  |  | 105.0 | 138.4 | 108.1 | 97.0 | 88.9 | 92.7 | 94.2 | top |  |
| 13 | Spiritcaller Grips (280952) | 126.3 |  |  | 11.5 | 137.8 | 132.1 | 138.2 | 131.1 | 121.6 | 126.4 | 127.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Gloves of Stolen Divinity (280209) | 136.2 |  |  |  | 136.2 | 110.6 | 136.2 | 125.1 | 124.1 | 135.8 | 121.0 | top |  |
| 15 | Raider Handguards (272101) | 135.5 |  |  |  | 135.5 | 129.7 | 136.0 | 124.9 | 113.7 | 120.6 | 120.8 | top |  |
| 16 | Gauntlets of Deftness (22410) | 133.7 |  |  |  | 133.7 | 115.8 | 133.5 | 121.3 | 116.5 | 130.5 | 114.4 | top, guide |  |
| 17 | Godhunter Grips (278390) | 132.7 |  |  |  | 132.7 | 117.9 | 132.6 | 125.6 | 120.9 | 129.0 | 120.4 | top |  |
| 18 | Desertstalkers's Gauntlets (20713) | 131.8 |  |  |  | 131.8 | 116.2 | 131.7 | 120.9 | 115.0 | 126.1 | 114.5 | top |  |
| 19 | Edgemaster's Handguards (14551) | 74.9 |  | 28.0 |  | 103.0 | 131.7 | 103.7 | 103.1 | 101.0 | 99.6 | 99.2 | top |  |
| 20 | Beaststalker's Gloves (16676) | 115.1 |  |  | 11.9 | 127.0 | 114.8 | 127.0 | 116.9 | 113.2 | 121.9 | 111.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Spiritcaller Gauntlets (280949) | 122.3 |  |  | 3.1 | 125.4 | 119.8 | 125.9 | 116.8 | 106.9 | 111.9 | 112.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Storm Gauntlets (12632) | 74.1 | 10.0 |  |  | 84.1 | 125.5 | 86.9 | 80.1 | 73.5 | 76.4 | 76.6 | top |  |
| 23 | Gauntlets of Elements (16672) | 77.1 |  |  | 9.3 | 86.5 | 125.3 | 89.2 | 81.3 | 76.9 | 77.8 | 77.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Gauntlets of Accuracy (18349) | 91.5 |  |  |  | 91.5 | 124.7 | 94.0 | 83.8 | 82.9 | 90.7 | 77.7 | top |  |
| 25 | Raider Gloves (272100) | 122.2 |  |  |  | 122.2 | 102.6 | 121.9 | 113.9 | 112.6 | 124.5 | 107.7 | top |  |
| 26 | Dreadmist Wraps (16705) | 67.9 |  |  | 9.3 | 77.3 | 120.2 | 80.2 | 75.3 | 71.0 | 68.8 | 71.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Fists of The Five Thunders (227022) | 108.3 |  |  | 8.5 | 116.8 | 105.4 | 117.4 | 108.0 | 101.6 | 106.2 | 107.2 | top |  |
| 28 | Spiritcaller Grips (273933) | 116.7 |  |  |  | 116.7 | 111.4 | 117.0 | 110.4 | 101.5 | 105.9 | 107.2 | top |  |
| 30 | Wastewalker's Gauntlets (20712) | 115.8 |  |  |  | 115.8 | 105.9 | 115.9 | 107.2 | 102.7 | 109.9 | 102.6 | top |  |
| 31 | Bloodmail Gauntlets (14615) | 102.6 |  |  | 11.9 | 114.5 | 103.3 | 115.0 | 105.9 | 99.6 | 104.0 | 105.1 | set partner |  |
| 32 | Savage Gladiator Grips (11730) | 114.7 |  |  |  | 114.7 | 104.1 | 114.8 | 106.3 | 100.0 | 107.7 | 101.6 | top, unvalued: set not in the sim |  |
| 34 | Vaelorian's Clutches (278264) | 113.4 |  |  |  | 113.4 | 100.1 | 113.1 | 104.3 | 100.2 | 110.7 | 100.8 | top |  |
| 40 | Scalegut Clenchers (275616) | 105.3 |  |  |  | 105.3 | 94.1 | 105.2 | 97.0 | 89.1 | 97.3 | 91.0 | guide |  |
| 50 | Shadowcraft Gloves (16712) | 91.6 |  |  | 8.8 | 100.4 | 89.3 | 100.3 | 94.2 | 92.8 | 99.1 | 89.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Grasp of The Five Thunders (227014) | 85.2 |  |  | 8.5 | 93.8 | 92.7 | 94.2 | 86.8 | 81.1 | 82.7 | 83.8 | set partner |  |
| 78 | Stormshroud Gloves (21278) | 46.3 |  |  | 2.7 | 48.9 | 84.7 | 51.9 | 44.8 | 42.9 | 44.2 | 44.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 115 | Magister's Gloves (16684) | 60.0 |  |  | 9.3 | 69.3 | 68.4 | 69.8 | 65.8 | 63.5 | 62.8 | 64.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Gloves (16692) | 52.2 |  |  | 9.3 | 61.5 | 61.4 | 61.9 | 58.4 | 56.3 | 55.0 | 56.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Wildheart Gloves (16717) | 39.6 |  |  | 14.2 | 53.9 | 55.1 | 54.2 | 50.1 | 49.8 | 49.0 | 49.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 178.6 |  |  |  | 178.6 | 165.0 | 178.6 | 166.5 | 167.6 | 191.3 | 156.2 | top | yes |
| 2 | Winterhide Cinch (278616) | 167.4 |  |  |  | 167.4 | 180.0 | 168.1 | 164.2 | 162.0 | 165.3 | 157.3 | top |  |
| 3 | Waistband of Ala'ro (278320) | 128.0 |  |  |  | 128.0 | 166.6 | 131.1 | 121.6 | 111.3 | 114.7 | 116.5 | top |  |
| 4 | Wildkeeper's Cord (278204) | 102.8 |  |  |  | 102.8 | 165.5 | 107.1 | 98.9 | 91.1 | 90.6 | 93.4 | top |  |
| 5 | Warbelt of the Wildlord (279497) | 164.6 |  |  |  | 164.6 | 149.9 | 164.6 | 155.5 | 148.0 | 158.0 | 150.2 | top |  |
| 6 | Belt of Endless Marches (278256) | 160.7 |  |  |  | 160.7 | 138.8 | 160.5 | 147.1 | 143.5 | 158.0 | 138.7 | top |  |
| 7 | Girdle of The Five Thunders (227018) | 104.3 |  |  | 8.5 | 112.9 | 152.5 | 115.8 | 108.4 | 101.0 | 103.8 | 104.5 | top |  |
| 8 | Blackmaw Chain Belt (280067) | 137.5 |  |  |  | 137.5 | 122.9 | 137.3 | 126.6 | 126.1 | 145.9 | 121.9 | top, current |  |
| 9 | Girdle of Soothing Winds (278295) | 133.3 |  |  |  | 133.3 | 120.6 | 134.1 | 122.0 | 113.7 | 118.7 | 120.2 | top |  |
| 10 | Belt of Faded Steps (278416) | 132.2 |  |  |  | 132.2 | 119.5 | 132.8 | 122.7 | 114.0 | 118.4 | 120.9 | top |  |
| 11 | Marksman's Girdle (22232) | 104.9 |  |  |  | 104.9 | 132.5 | 107.3 | 96.1 | 95.8 | 107.5 | 89.4 | top |  |
| 12 | Bloodmail Belt (14614) | 118.1 |  |  | 11.9 | 130.1 | 117.4 | 130.1 | 122.0 | 117.4 | 126.3 | 117.4 | top |  |
| 13 | Starcaller Cord (279489) | 129.4 |  |  |  | 129.4 | 123.8 | 130.0 | 122.5 | 113.0 | 117.5 | 118.9 | top |  |
| 14 | Moonsplitter Cord (278308) | 120.4 |  |  |  | 120.4 | 94.4 | 120.5 | 111.2 | 114.0 | 127.0 | 107.3 | top |  |
| 15 | Grovemender's Cinch (278392) | 119.5 |  |  |  | 119.5 | 107.6 | 120.2 | 108.9 | 102.1 | 107.2 | 107.9 | top |  |
| 16 | Warpwood Binding (18393) | 117.2 |  |  |  | 117.2 | 97.5 | 117.4 | 105.4 | 101.8 | 111.6 | 102.1 | top, guide |  |
| 17 | Webwoven Sash (278659) | 73.0 |  |  |  | 73.0 | 117.4 | 76.0 | 71.1 | 66.6 | 63.0 | 66.9 | top |  |
| 18 | Vosh'gajin's Strand (13962) | 102.2 |  |  |  | 102.2 | 94.6 | 102.6 | 93.0 | 98.0 | 116.6 | 92.7 | top |  |
| 19 | Clutch of Andros (13956) | 75.6 |  |  |  | 75.6 | 116.1 | 78.7 | 73.4 | 68.9 | 68.9 | 70.1 | top |  |
| 20 | Veilpiercer Girdle (280070) | 106.1 |  |  |  | 106.1 | 100.4 | 106.2 | 97.6 | 100.3 | 115.7 | 91.1 | top |  |
| 21 | Cord of The Five Thunders (227008) | 106.2 |  |  | 8.5 | 114.7 | 103.4 | 115.4 | 105.1 | 98.6 | 103.2 | 104.1 | top |  |
| 22 | Sash of the Grand Hunt (22207) | 114.9 |  |  |  | 114.9 | 100.7 | 114.8 | 105.4 | 100.2 | 110.2 | 99.5 | top |  |
| 23 | Stormseeker's Girdle (272399) | 112.3 |  |  |  | 112.3 | 107.2 | 113.0 | 104.6 | 97.2 | 101.8 | 101.9 | top |  |
| 24 | Frostwolf Mail Belt (19088) | 112.2 |  |  |  | 112.2 | 99.8 | 112.2 | 103.0 | 97.9 | 106.8 | 97.9 | top, guide |  |
| 25 | Defiler's Mail Girdle (20195) | 100.8 |  |  | 9.8 | 110.6 | 99.4 | 111.2 | 101.0 | 94.7 | 99.0 | 99.8 | top |  |
| 26 | Ban'thok Sash (11662) | 69.4 |  |  |  | 69.4 | 110.3 | 72.4 | 67.9 | 63.6 | 63.5 | 65.0 | top |  |
| 27 | Beaststalker's Belt (16680) | 97.8 |  |  | 11.9 | 109.7 | 100.8 | 109.8 | 102.1 | 99.6 | 106.0 | 98.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Sash of The Five Thunders (227010) | 98.2 |  |  | 8.5 | 106.7 | 100.8 | 107.3 | 98.3 | 92.0 | 94.5 | 96.0 | set partner |  |
| 29 | Scalegut Belt (275617) | 106.9 |  |  |  | 106.9 | 93.7 | 106.7 | 98.4 | 92.0 | 101.3 | 92.2 | guide |  |
| 30 | Springtide Sash (279514) | 105.5 |  |  |  | 105.5 | 101.4 | 106.1 | 99.0 | 92.4 | 94.2 | 96.2 | top |  |
| 35 | Shadowcraft Belt (16713) | 89.9 |  |  | 8.8 | 98.7 | 87.7 | 98.6 | 92.8 | 91.6 | 97.7 | 88.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Cord of Elements (16673) | 86.7 |  |  | 9.3 | 96.0 | 93.2 | 96.5 | 91.2 | 86.7 | 89.3 | 89.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defiler's Chain Girdle (20150) | 86.7 |  |  | 9.4 | 96.0 | 85.7 | 96.3 | 88.9 | 82.9 | 85.7 | 87.1 | set partner |  |
| 46 | Defiler's Lizardhide Girdle (20171) | 87.4 |  |  | 5.4 | 92.7 | 82.1 | 93.4 | 84.3 | 79.8 | 83.4 | 83.9 | set partner |  |
| 61 | Wildheart Belt (16716) | 70.0 |  |  | 14.2 | 84.2 | 82.3 | 84.7 | 79.7 | 76.0 | 76.6 | 77.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Defiler's Leather Girdle (20190) | 73.2 |  |  | 9.8 | 83.0 | 73.2 | 83.3 | 77.0 | 72.9 | 74.9 | 75.9 | set partner |  |
| 86 | Dreadmist Belt (16702) | 66.5 |  |  | 9.3 | 75.8 | 74.0 | 76.3 | 72.9 | 69.7 | 69.5 | 71.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Belt (16685) | 66.3 |  |  | 9.3 | 75.7 | 72.4 | 76.2 | 72.6 | 69.9 | 71.2 | 71.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Belt (16696) | 57.6 |  |  | 9.3 | 66.9 | 65.2 | 67.4 | 63.4 | 62.0 | 62.1 | 62.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 236.6 |  |  |  | 236.6 | 251.9 | 237.3 | 229.3 | 229.6 | 246.1 | 217.2 | top |  |
| 2 | Outrider's Chain Leggings (22673) | 220.7 |  |  |  | 220.7 | 227.5 | 223.1 | 201.2 | 196.3 | 217.5 | 190.6 | top, current | yes |
| 3 | Overgrowth Leggings (279516) | 178.3 |  |  |  | 178.3 | 214.8 | 181.6 | 168.0 | 153.6 | 159.4 | 161.5 | top |  |
| 4 | Prestor's Stride (278553) | 211.4 |  |  |  | 211.4 | 190.0 | 211.3 | 193.1 | 184.8 | 203.9 | 187.2 | top |  |
| 5 | Spiritcaller Leggings (280954) | 194.9 |  |  | 11.5 | 206.4 | 189.7 | 206.6 | 194.0 | 183.7 | 196.0 | 187.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Leggings of Borrowed Flesh (278436) | 203.3 |  |  |  | 203.3 | 170.1 | 203.6 | 182.2 | 182.3 | 202.3 | 175.4 | top |  |
| 7 | Legguards of the Chromatic Defier (12903) | 202.5 |  |  |  | 202.5 | 175.8 | 202.2 | 185.8 | 180.4 | 200.8 | 177.2 | top, guide |  |
| 8 | Leggings of Forgotten Duty (278248) | 188.7 |  |  |  | 188.7 | 200.4 | 189.3 | 179.8 | 176.1 | 193.7 | 168.6 | top |  |
| 9 | Nightsaber Leggings (279488) | 180.2 |  |  |  | 180.2 | 199.9 | 182.4 | 169.0 | 161.8 | 175.1 | 157.8 | top |  |
| 10 | Outrider's Leather Pants (22740) | 196.2 |  |  |  | 196.2 | 163.8 | 196.1 | 179.3 | 172.4 | 188.8 | 170.8 | top |  |
| 11 | Kaldorei Resistance Leggings (278511) | 194.2 |  |  |  | 194.2 | 178.1 | 194.3 | 182.0 | 170.9 | 182.4 | 175.0 | top |  |
| 12 | Outrider's Lizardhide Pants (22741) | 191.6 |  |  |  | 191.6 | 177.9 | 192.1 | 181.0 | 172.6 | 180.6 | 175.2 | top |  |
| 13 | Kilt of The Five Thunders (227005) | 136.6 |  |  | 8.5 | 145.1 | 185.1 | 148.3 | 136.3 | 126.5 | 130.4 | 131.0 | top |  |
| 14 | Spiritcaller Leggings (273932) | 180.5 |  |  |  | 180.5 | 165.0 | 180.7 | 169.0 | 159.3 | 170.7 | 162.5 | top |  |
| 15 | Leggings of Ancient Council (278443) | 178.5 |  |  |  | 178.5 | 160.9 | 179.4 | 163.1 | 150.0 | 157.4 | 160.5 | top |  |
| 16 | Outrider's Mail Leggings (22676) | 177.9 |  |  |  | 177.9 | 164.8 | 178.7 | 163.6 | 151.8 | 157.7 | 160.4 | top |  |
| 17 | Wildweave Pants (278389) | 139.0 |  |  |  | 139.0 | 178.7 | 142.3 | 133.5 | 125.8 | 128.0 | 131.8 | top |  |
| 18 | Leggings of Destruction (18524) | 176.4 |  |  |  | 176.4 | 153.5 | 176.8 | 160.4 | 151.2 | 163.5 | 154.6 | top, guide |  |
| 19 | Beaststalker's Pants (16678) | 162.8 |  |  | 11.9 | 174.7 | 153.5 | 174.6 | 160.1 | 158.2 | 173.9 | 152.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Warstrife Leggings (11821) | 159.8 |  |  |  | 159.8 | 152.1 | 159.8 | 149.9 | 150.8 | 173.8 | 144.4 | top |  |
| 21 | Bloodmail Legguards (14612) | 159.0 |  |  | 11.9 | 170.9 | 156.5 | 171.0 | 159.8 | 151.8 | 162.6 | 153.9 | top |  |
| 22 | Legguards of Bitter Cold (278611) | 168.7 |  |  |  | 168.7 | 154.5 | 169.3 | 157.0 | 146.2 | 153.0 | 154.7 | top |  |
| 23 | Spiritcaller Pants (280947) | 163.8 |  |  | 3.1 | 166.9 | 155.0 | 167.8 | 152.8 | 141.0 | 146.1 | 148.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 24 | Spiritcaller Kilt (280960) | 159.6 |  |  | 6.2 | 165.8 | 158.8 | 166.5 | 154.8 | 141.3 | 148.4 | 149.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Dusksong Dungarees (278294) | 166.3 |  |  |  | 166.3 | 136.3 | 166.1 | 151.5 | 147.5 | 162.1 | 144.7 | top |  |
| 26 | Plaguehound Leggings (18736) | 143.9 |  |  |  | 143.9 | 163.5 | 146.1 | 133.6 | 132.9 | 147.7 | 124.4 | top |  |
| 27 | Blademaster Leggings (12963) | 127.3 |  |  |  | 127.3 | 162.6 | 130.2 | 119.6 | 124.7 | 143.8 | 120.7 | top |  |
| 28 | Spearfisher's Waders (287031) | 153.4 |  |  |  | 153.4 | 137.7 | 153.5 | 139.6 | 140.3 | 161.2 | 135.5 | top |  |
| 29 | Spiritcaller Kilt (276538) | 150.1 |  |  | 6.2 | 156.4 | 149.8 | 157.0 | 146.1 | 133.4 | 140.0 | 141.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Legplates of The Five Thunders (227020) | 147.6 |  |  | 8.5 | 156.2 | 149.6 | 156.6 | 147.2 | 136.3 | 142.5 | 143.5 | set partner |  |
| 32 | Tristam Legguards (12964) | 150.6 |  |  |  | 150.6 | 146.7 | 150.6 | 141.3 | 136.1 | 153.5 | 138.1 | guide |  |
| 34 | Savage Gladiator Leggings (11728) | 150.8 |  |  |  | 150.8 | 133.3 | 150.5 | 139.6 | 132.0 | 144.7 | 132.3 | unvalued: set not in the sim |  |
| 40 | Shadowcraft Pants (16709) | 130.8 |  |  | 8.8 | 139.6 | 120.5 | 139.3 | 128.6 | 127.2 | 138.7 | 121.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defias Enforcer's Legguards (276746) | 106.5 |  |  |  | 106.5 | 137.3 | 108.8 | 97.9 | 98.4 | 110.5 | 95.8 | unvalued: set not in the sim |  |
| 46 | Magister's Leggings (16687) | 86.6 |  |  | 9.3 | 96.0 | 134.6 | 98.9 | 92.5 | 88.6 | 86.3 | 88.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Leggings of The Five Thunders (227012) | 123.5 |  |  | 8.5 | 132.0 | 129.4 | 132.5 | 121.9 | 112.5 | 116.2 | 117.5 | set partner |  |
| 64 | Kilt of Elements (16668) | 107.9 |  |  | 9.3 | 117.2 | 115.8 | 117.9 | 108.9 | 102.5 | 105.7 | 105.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Wildheart Kilt (16719) | 101.8 |  |  | 14.2 | 116.1 | 113.3 | 116.5 | 110.9 | 105.3 | 106.2 | 108.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Stormshroud Pants (15057) | 88.7 |  |  | 2.7 | 91.4 | 76.1 | 92.0 | 80.8 | 83.1 | 95.5 | 84.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 118 | Dreadmist Leggings (16699) | 85.1 |  |  | 9.3 | 94.4 | 93.3 | 95.0 | 89.7 | 85.4 | 84.0 | 87.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Skirt (16694) | 77.9 |  |  | 9.3 | 87.2 | 86.8 | 87.8 | 82.6 | 79.3 | 77.7 | 80.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (40 of 1675 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 175.7 |  |  |  | 175.7 | 199.3 | 178.3 | 163.1 | 156.6 | 170.0 | 153.8 | top | yes |
| 2 | Summitrider Footpads (278274) | 117.4 |  |  |  | 117.4 | 193.0 | 122.5 | 113.8 | 104.6 | 103.4 | 107.0 | top |  |
| 3 | Ashleaf Treads (278409) | 133.7 |  |  |  | 133.7 | 178.5 | 136.8 | 129.1 | 123.9 | 133.3 | 121.7 | top |  |
| 4 | Pulsewalker Boots (278919) | 166.8 |  |  |  | 166.8 | 138.4 | 166.7 | 150.5 | 145.3 | 161.2 | 143.8 | top |  |
| 5 | Bloodmail Boots (14616) | 120.6 |  |  | 11.9 | 132.6 | 166.6 | 135.3 | 125.6 | 119.3 | 126.1 | 119.9 | top |  |
| 6 | Stillwater Striders (278930) | 146.2 |  |  |  | 146.2 | 118.3 | 146.1 | 133.0 | 130.4 | 143.7 | 127.2 | top |  |
| 7 | Ash Covered Boots (18716) | 128.7 |  |  |  | 128.7 | 117.6 | 128.5 | 119.3 | 121.5 | 141.8 | 114.9 | top |  |
| 8 | Windreaver Greaves (13967) | 113.8 |  |  |  | 113.8 | 141.1 | 116.3 | 104.4 | 102.9 | 115.3 | 97.5 | top |  |
| 9 | Spiritcaller Treads (280953) | 129.0 |  |  | 11.5 | 140.5 | 134.7 | 140.9 | 133.3 | 123.3 | 128.6 | 129.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Defiler's Mail Greaves (20199) | 130.6 |  |  | 9.8 | 140.4 | 125.6 | 140.4 | 129.5 | 122.7 | 133.7 | 123.0 | top |  |
| 11 | Defiler's Chain Greaves (20154) | 130.6 |  |  | 9.4 | 140.0 | 125.2 | 139.9 | 129.1 | 122.3 | 133.3 | 122.6 | top, current |  |
| 12 | Boots of Hidden Tracks (278503) | 139.6 |  |  |  | 139.6 | 121.2 | 139.3 | 129.6 | 122.6 | 133.5 | 121.6 | top |  |
| 13 | Foreststalker Treads (278480) | 137.0 |  |  |  | 137.0 | 113.2 | 137.0 | 125.1 | 120.3 | 130.7 | 120.0 | top |  |
| 14 | Beaststalker's Boots (16675) | 122.0 |  |  | 11.9 | 133.9 | 115.9 | 133.7 | 122.7 | 119.3 | 132.8 | 116.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Greaves of Withering Despair (22240) | 92.5 |  |  |  | 92.5 | 132.8 | 95.5 | 87.5 | 80.0 | 83.0 | 83.4 | top |  |
| 16 | Drudge Boots (21532) | 132.2 |  |  |  | 132.2 | 115.5 | 131.9 | 124.5 | 118.3 | 128.1 | 117.5 | top |  |
| 17 | Timmy's Galoshes (13402) | 130.7 |  |  |  | 130.7 | 113.9 | 130.6 | 119.3 | 114.7 | 127.1 | 112.9 | top, guide |  |
| 18 | Octoclaw Chain Boots (280017) | 129.4 |  |  |  | 129.4 | 117.0 | 129.5 | 118.9 | 111.4 | 120.8 | 113.1 | top |  |
| 19 | Spiritcaller Boots (280959) | 121.4 |  |  | 6.2 | 127.6 | 122.4 | 128.1 | 119.2 | 108.8 | 114.4 | 115.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Legionstriders (278266) | 126.7 |  |  |  | 126.7 | 121.0 | 126.9 | 119.1 | 107.0 | 110.6 | 113.4 | top |  |
| 21 | Swiftdart Battleboots (13284) | 126.5 |  |  |  | 126.5 | 110.6 | 126.5 | 115.6 | 111.0 | 122.7 | 109.5 | top, guide |  |
| 22 | Treads of The Five Thunders (227023) | 115.3 |  |  | 8.5 | 123.8 | 119.8 | 124.2 | 116.2 | 108.0 | 112.3 | 113.3 | top |  |
| 23 | Slippers of The Five Thunders (227007) | 113.9 |  |  | 8.5 | 122.5 | 119.1 | 123.1 | 114.0 | 106.3 | 110.0 | 110.8 | top |  |
| 24 | Kayser's Boots of Precision (22231) | 81.2 |  |  |  | 81.2 | 121.4 | 84.2 | 78.7 | 73.7 | 74.0 | 75.3 | top |  |
| 28 | Spiritcaller Greaves (280945) | 113.7 |  |  | 3.1 | 116.8 | 113.6 | 117.3 | 108.3 | 98.9 | 102.4 | 104.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Boots of Ferocity (22472) | 110.8 |  |  |  | 110.8 | 102.2 | 110.8 | 103.8 | 103.8 | 117.3 | 98.3 | top |  |
| 30 | Spiritcaller Boots (276541) | 110.5 |  |  | 6.2 | 116.8 | 112.0 | 117.2 | 109.1 | 99.6 | 104.8 | 105.7 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Savage Gladiator Greaves (11731) | 116.3 |  |  |  | 116.3 | 102.2 | 116.1 | 107.4 | 102.1 | 112.6 | 101.8 | guide: set not in the sim |  |
| 32 | Defiler's Leather Boots (20186) | 104.7 |  |  | 9.8 | 114.5 | 102.6 | 114.4 | 107.1 | 101.2 | 108.9 | 101.3 | set partner |  |
| 33 | Wind Dancer Boots (13260) | 105.5 |  |  |  | 105.5 | 97.8 | 105.4 | 95.2 | 97.9 | 114.3 | 92.4 | top |  |
| 34 | Shadowcraft Boots (16711) | 103.1 |  |  | 8.8 | 111.9 | 107.8 | 112.4 | 103.8 | 102.6 | 113.5 | 97.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Defiler's Lizardhide Boots (20167) | 107.1 |  |  | 5.4 | 112.5 | 102.8 | 112.5 | 105.3 | 98.7 | 104.8 | 100.2 | set partner |  |
| 44 | Greaves of The Five Thunders (227015) | 97.9 |  |  | 8.5 | 106.4 | 105.6 | 106.9 | 97.9 | 91.4 | 93.2 | 94.4 | set partner |  |
| 83 | Boots of Elements (16670) | 76.9 |  |  | 9.3 | 86.2 | 80.2 | 86.3 | 78.2 | 76.6 | 82.9 | 74.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Sandals (16704) | 69.1 |  |  | 9.3 | 78.5 | 76.6 | 78.8 | 75.1 | 69.6 | 69.2 | 72.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Wildheart Boots (16715) | 62.4 |  |  | 14.2 | 76.6 | 76.2 | 77.0 | 72.2 | 68.4 | 68.1 | 69.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Magister's Boots (16682) | 60.4 |  |  | 9.3 | 69.7 | 68.8 | 70.2 | 66.1 | 64.0 | 63.4 | 64.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Defias Enforcer's Prowlers (287021) | 63.9 |  |  |  | 63.9 | 61.0 | 63.9 | 61.4 | 54.9 | 55.4 | 58.0 | unvalued: set not in the sim |  |
| 148 | Devout Sandals (16691) | 54.2 |  |  | 9.3 | 63.5 | 63.3 | 63.9 | 60.2 | 57.7 | 56.5 | 58.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Stormcloth Boots (10039) | 48.0 |  |  |  | 48.0 | 46.0 | 48.2 | 46.0 | 42.0 | 43.1 | 44.9 | unvalued: set not in the sim |  |

## finger (36 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 121.1 |  |  |  | 121.1 | 149.5 | 121.9 | 121.1 | 122.9 | 127.8 | 113.9 | top, guide | yes |
| 2 | Watcher's Signet of Vigilance (275980) | 116.6 |  |  |  | 116.6 | 145.3 | 117.5 | 116.8 | 119.2 | 124.1 | 109.8 | top, guide |  |
| 3 | Gloomrunner's Ring (278426) | 86.6 |  |  |  | 86.6 | 141.0 | 90.4 | 84.2 | 81.9 | 85.7 | 77.8 | top | yes |
| 4 | Tracker's Signet of Vigilance (275975) | 107.9 |  |  |  | 107.9 | 136.7 | 108.8 | 108.6 | 110.9 | 114.6 | 102.2 | top, guide |  |
| 5 | Band of the Better Half (284716) | 98.9 |  |  |  | 98.9 | 132.1 | 99.8 | 104.5 | 103.9 | 97.6 | 100.6 | top, unvalued: set not in the sim |  |
| 6 | Initiate's Signet of Vigilance (275971) | 94.8 |  |  |  | 94.8 | 123.9 | 95.6 | 96.1 | 98.9 | 101.5 | 90.5 | top |  |
| 7 | Band of the Bound Wyrm (278395) | 60.8 |  |  |  | 60.8 | 111.1 | 64.1 | 61.1 | 55.9 | 54.5 | 57.6 | top |  |
| 8 | Ring of Violet Diamonds (278921) | 82.2 |  |  |  | 82.2 | 110.0 | 83.1 | 87.0 | 88.9 | 84.4 | 85.2 | top |  |
| 9 | Cutthroat's Signet (272408) | 72.4 |  |  |  | 72.4 | 104.7 | 74.8 | 69.4 | 69.0 | 74.0 | 64.3 | top, current |  |
| 10 | Warden's Signet of Ferocity (275981) | 60.1 |  |  |  | 60.1 | 101.3 | 62.7 | 61.2 | 56.9 | 54.2 | 57.1 | top |  |
| 11 | Nordrassil's Ward (279518) | 93.5 |  |  |  | 93.5 | 91.7 | 93.7 | 88.3 | 87.2 | 98.4 | 83.4 | top |  |
| 12 | Watcher's Signet of Ferocity (275976) | 55.9 |  |  |  | 55.9 | 97.3 | 58.5 | 57.0 | 52.9 | 50.4 | 53.1 | top |  |
| 13 | Don Julio's Band (19325) | 60.5 |  |  |  | 60.5 | 95.2 | 63.4 | 58.3 | 55.5 | 54.1 | 56.7 | top, current |  |
| 14 | Drakeclaw Band of Eluding (10795, suffix 1769) | 72.5 |  |  |  | 72.5 | 67.2 | 72.4 | 67.3 | 75.3 | 93.0 | 65.9 | top |  |
| 15 | Nighthunt Signet (278547) | 91.1 |  |  |  | 91.1 | 81.2 | 91.3 | 88.2 | 87.0 | 91.1 | 85.5 | top |  |
| 16 | Tracker's Signet of Ferocity (275972) | 48.5 |  |  |  | 48.5 | 90.3 | 51.1 | 49.6 | 46.0 | 43.8 | 46.1 | top |  |
| 17 | Venomvessel Ring (280015) | 40.1 |  |  |  | 40.1 | 88.1 | 43.1 | 40.5 | 37.3 | 34.5 | 37.1 | top |  |
| 18 | Ring of Root and Star (278506) | 83.6 |  |  |  | 83.6 | 76.5 | 83.5 | 80.0 | 79.8 | 87.6 | 75.9 | top |  |
| 19 | Channeler's Ring (272406) | 45.7 |  |  |  | 45.7 | 87.6 | 48.7 | 45.4 | 44.8 | 44.3 | 43.8 | top |  |
| 20 | Initiate's Signet of Ferocity (275968) | 44.3 |  |  |  | 44.3 | 86.3 | 47.0 | 45.4 | 42.1 | 40.0 | 42.1 | top |  |
| 21 | Rune Band of Wizardry (22339) | 39.6 |  |  |  | 39.6 | 82.0 | 42.4 | 40.1 | 37.5 | 36.5 | 37.9 | top |  |
| 22 | Ring of Awareness (272409) | 68.8 |  |  |  | 68.8 | 68.3 | 69.0 | 65.4 | 68.8 | 80.2 | 61.7 | top |  |
| 23 | Tarnished Elven Ring (18500) | 42.4 |  |  |  | 42.4 | 78.6 | 44.9 | 41.0 | 42.3 | 45.7 | 37.6 | top |  |
| 26 | Dragonslayer's Signet (18403) | 75.5 |  |  |  | 75.5 | 66.4 | 76.1 | 69.9 | 67.0 | 68.3 | 71.6 | top |  |
| 27 | Prismatic Band of Eluding (12017, suffix 1772) | 58.8 |  |  |  | 58.8 | 52.2 | 58.6 | 54.8 | 60.2 | 73.2 | 54.4 | top |  |
| 28 | Purified Loop (278927) | 68.7 |  |  |  | 68.7 | 67.1 | 68.9 | 64.8 | 65.1 | 72.7 | 61.3 | top |  |
| 29 | Ezra's Seal of Authenticity (276396) | 65.0 |  |  |  | 65.0 | 63.7 | 65.1 | 62.9 | 63.6 | 71.5 | 61.5 | top |  |
| 30 | Ring of Feral Hunger (279512) | 71.0 |  |  |  | 71.0 | 67.4 | 71.3 | 69.9 | 66.5 | 66.7 | 68.9 | top |  |
| 31 | Myrmidon's Signet (2246) | 71.3 |  |  |  | 71.3 | 63.5 | 71.2 | 69.1 | 65.5 | 68.1 | 65.9 | top, guide |  |
| 32 | Band of the Steadfast Hero (22331) | 63.8 |  |  |  | 63.8 | 62.9 | 64.0 | 60.9 | 62.4 | 71.1 | 57.5 | top |  |
| 33 | Jungle Ring of Eluding (12016, suffix 1771) | 55.7 |  |  |  | 55.7 | 50.0 | 55.6 | 52.0 | 57.2 | 69.8 | 51.8 | top |  |
| 34 | Basaltus' Seal (278269) | 65.4 |  |  |  | 65.4 | 64.1 | 65.5 | 62.0 | 60.8 | 68.0 | 57.9 | top |  |
| 36 | Innervating Band (18701) | 65.5 |  |  |  | 65.5 | 53.3 | 65.3 | 61.0 | 60.9 | 67.4 | 57.1 | top |  |
| 40 | Legionnaire's Band (19510) | 64.4 |  |  |  | 64.4 | 54.5 | 64.2 | 61.7 | 61.6 | 66.3 | 59.0 | top |  |
| 75 | Signet of the Soulless Rider (284102) | 23.6 |  |  |  | 23.6 | 45.8 | 25.0 | 24.8 | 25.6 | 23.8 | 24.2 | unvalued: set not in the sim |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 137.3 |  |  | 137.3 | 137.3 | 137.3 | 137.3 | 137.3 | 137.3 | 137.3 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 52.1 | 47.0 |  |  | 99.0 | 131.5 | 99.8 | 103.6 | 105.4 | 100.0 | 100.8 | top, current | yes |
| 3 | Onyxia Blood Talisman (18406) | 93.1 |  |  |  | 93.1 | 97.0 | 92.8 | 84.5 | 93.3 | 113.9 | 89.3 | top |  |
| 4 | Eye of the Beast (13968) | 19.1 | 85.0 |  |  | 104.1 | 96.6 | 104.4 | 101.0 | 101.5 | 102.0 | 102.6 | top |  |
| 5 | Frostwolf Insignia Rank 6 (17909) | 63.1 |  |  |  | 63.1 | 63.6 | 63.0 | 59.8 | 67.5 | 85.3 | 62.5 | top, guide: unmodelled use |  |
| 6 | Flamebreak Talisman (280071) | 15.8 | 59.5 |  |  | 75.2 | 78.1 | 75.2 | 73.4 | 73.3 | 75.2 | 77.6 | top |  |
| 7 | Seed of Eternity (278208) | 64.2 |  |  |  | 64.2 | 64.3 | 64.4 | 59.9 | 63.8 | 76.5 | 55.6 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 54.4 |  |  |  | 54.4 | 56.0 | 54.7 | 49.6 | 58.7 | 75.5 | 45.7 | top, guide |  |
| 9 | Blackhand's Breadth (13965) | 19.1 | 51.9 |  |  | 71.0 | 63.5 | 71.3 | 67.9 | 68.5 | 68.9 | 69.5 | top |  |
| 10 | Everlook Delivery Bot (274760) | 0.0 | 67.7 |  |  | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | top |  |
| 11 | Prism of Duality (278304) | 14.6 |  |  |  | 14.6 | 67.0 | 17.8 | 16.1 | 15.5 | 14.2 | 14.2 | top |  |
| 12 | Everlook Pathcarver (274759) | 0.3 | 59.4 |  |  | 59.7 | 59.4 | 59.7 | 60.2 | 59.4 | 59.4 | 59.4 | top |  |
| 13 | Golden Banana (270226) | 0.0 | 58.2 |  |  | 58.2 | 58.2 | 58.2 | 58.2 | 58.2 | 58.2 | 58.2 | top |  |
| 14 | Smolderweb's Eye (13213) | 12.2 |  |  |  | 12.2 | 55.8 | 14.9 | 13.6 | 12.9 | 11.8 | 11.8 | top |  |
| 15 | The Lion Horn of Stormwind (14557) | 33.5 |  |  |  | 33.5 | 34.4 | 33.6 | 30.5 | 36.1 | 46.4 | 28.1 | top |  |
| 16 | Rune of the Guard Captain (19120) | 15.4 |  |  |  | 15.4 | 45.6 | 17.2 | 16.6 | 16.3 | 15.1 | 15.1 | top |  |
| 17 | Second Wind (11819) | 5.1 | 37.6 |  |  | 42.7 | 42.5 | 42.7 | 42.6 | 42.6 | 42.7 | 42.7 | top |  |
| 18 | Smotts' Compass (4130) | 31.5 |  |  |  | 31.5 | 31.8 | 31.5 | 29.9 | 33.7 | 42.7 | 31.2 | top |  |
| 19 | Mark of Tyranny (13966) | 31.5 |  |  |  | 31.5 | 31.8 | 31.5 | 29.9 | 33.7 | 42.7 | 31.2 | top, guide |  |
| 20 | Frostwolf Insignia Rank 3 (17906) | 31.5 |  |  |  | 31.5 | 31.8 | 31.5 | 29.9 | 33.7 | 42.7 | 31.2 | top, unvalued: unmodelled use |  |
| 21 | Frostwolf Insignia Rank 4 (17907) | 31.5 |  |  |  | 31.5 | 31.8 | 31.5 | 29.9 | 33.7 | 42.7 | 31.2 | top, unvalued: unmodelled use |  |
| 22 | Frostwolf Insignia Rank 5 (17908) | 31.5 |  |  |  | 31.5 | 31.8 | 31.5 | 29.9 | 33.7 | 42.7 | 31.2 | top, unvalued: unmodelled use |  |
| 23 | Arena Grand Master (19024) | 31.5 |  |  |  | 31.5 | 31.8 | 31.5 | 29.9 | 33.7 | 42.7 | 31.2 | top, unvalued: unmodelled use |  |
| 24 | Heart of Wyrmthalak (22321) | 12.1 | 25.7 |  |  | 37.7 | 40.0 | 37.7 | 36.4 | 36.3 | 37.7 | 39.6 | top |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 37.9 |  |  | 37.9 | 37.9 | 37.9 | 37.9 | 37.9 | 37.9 | 37.9 | top |  |
| 26 | Smokey's Lighter (13171) | 0.0 | 36.2 |  |  | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | top |  |
| 28 | Scalding Flamehoof (280074) | 33.6 |  |  |  | 33.6 | 30.0 | 33.7 | 32.1 | 32.0 | 33.2 | 30.8 | top |  |
| 30 | Cannonball Runner (13382) | 6.1 |  |  |  | 6.1 | 27.9 | 7.4 | 6.7 | 6.5 | 5.9 | 5.9 | unvalued: unmodelled use |  |
| 32 | Defiler's Talisman (20072) | 26.8 |  |  |  | 26.8 | 25.5 | 26.8 | 26.1 | 22.5 | 22.1 | 24.5 | unvalued: unmodelled use |  |
| 39 | Defiler's Talisman (21115) | 22.3 |  |  |  | 22.3 | 21.3 | 22.3 | 21.7 | 18.7 | 18.4 | 20.5 | unvalued: unmodelled use |  |
| 42 | Hyper-Radiant Flame Reflector (18638) | 16.7 |  |  |  | 16.7 | 19.8 | 16.7 | 14.8 | 14.7 | 16.7 | 19.3 | unvalued: unmodelled use |  |
| 56 | Vigilance Charm (18370) | 11.0 |  |  |  | 11.0 | 10.4 | 11.0 | 11.6 | 11.9 | 11.9 | 11.9 | guide |  |
| 61 | Infernal Lasso (219345) | 7.3 |  |  |  | 7.3 | 7.0 | 7.3 | 7.1 | 7.1 | 7.3 | 7.3 | unvalued: unmodelled use |  |
| 67 | Ankh of Life (1713) | 2.8 |  |  |  | 2.8 | 4.4 | 2.9 | 2.4 | 3.4 | 1.7 | 2.2 | unvalued: unmodelled use |  |
| 74 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.0 | 0.2 | 0.5 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (34 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 632.4 |  |  | 632.4 | 632.4 | 632.4 | 632.4 | 632.4 | 632.4 | 632.4 | top, current | yes |
| 2 | Greenhammer (279261) | 63.2 |  | 174.4 |  | 237.6 | 273.9 | 240.1 | 235.9 | 233.3 | 235.4 | 231.4 | top, guide |  |
| 3 | Ironfoe (11684) | 0.0 | 101.8 | 156.9 |  | 258.7 | 258.7 | 258.7 | 258.7 | 258.7 | 258.7 | 258.7 | top, guide |  |
| 4 | Deepscar Knucklebreaker (278555) | 47.4 |  | 194.5 |  | 241.9 | 236.3 | 242.1 | 240.0 | 236.5 | 235.8 | 238.7 | top |  |
| 5 | Deathbringer (17068) | 0.0 | 17.5 | 220.7 |  | 238.2 | 238.2 | 238.2 | 238.2 | 238.2 | 238.2 | 238.2 | top |  |
| 6 | Dreadmire Hatchet (278227) | 41.1 |  | 196.1 |  | 237.2 | 235.1 | 237.2 | 237.1 | 233.5 | 233.1 | 235.8 | top |  |
| 7 | Stormwraith's Talon (278220) | 61.2 |  | 163.8 |  | 225.0 | 215.1 | 225.0 | 220.9 | 217.7 | 220.2 | 218.7 | top |  |
| 8 | Eskhandar's Right Claw (18203) | 0.0 | 55.5 | 155.0 | 8.3 | 218.8 | 218.8 | 218.8 | 218.8 | 218.8 | 218.8 | 218.8 | top |  |
| 9 | Bagh Nakh (250618) | 50.5 |  | 155.9 |  | 206.4 | 196.1 | 206.2 | 202.7 | 203.4 | 209.1 | 199.6 | top |  |
| 10 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 81.4 |  | 121.2 |  | 202.7 | 199.0 | 203.4 | 200.3 | 198.2 | 199.6 | 200.5 | top |  |
| 11 | Darkspear Skirmisher's Bludgeon (272091) | 34.4 |  | 165.7 |  | 200.1 | 198.4 | 200.1 | 199.5 | 195.7 | 195.0 | 197.6 | top |  |
| 12 | The Tangleclaw (278668) | 128.8 |  | 69.5 |  | 198.4 | 193.0 | 199.5 | 196.4 | 192.9 | 195.0 | 196.7 | top |  |
| 13 | Bandalar's Grasp (278209) | 112.2 |  | 84.6 |  | 196.8 | 193.4 | 197.7 | 194.0 | 191.0 | 191.5 | 194.1 | top |  |
| 14 | Mass of McGowan (13006) | 33.3 |  | 161.7 |  | 195.0 | 193.3 | 195.0 | 195.0 | 192.3 | 192.0 | 194.1 | top |  |
| 15 | Beastbreaker (278222) | 24.4 |  | 169.5 |  | 193.9 | 192.6 | 193.9 | 193.9 | 191.9 | 191.2 | 192.6 | top |  |
| 16 | Axe of the Deep Woods (811) | 0.0 | 31.5 | 156.7 |  | 188.2 | 188.2 | 188.2 | 188.2 | 188.2 | 188.2 | 188.2 | top |  |
| 17 | Frostbite (19103) | 16.5 |  | 165.0 |  | 181.4 | 180.6 | 181.5 | 182.4 | 182.8 | 182.7 | 182.8 | top |  |
| 18 | Willey's Back Scratcher (22404) | 34.6 |  | 146.5 |  | 181.2 | 179.4 | 181.2 | 180.8 | 177.4 | 176.5 | 178.9 | top |  |
| 19 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 75.1 |  | 103.1 |  | 178.2 | 174.8 | 178.8 | 176.1 | 173.9 | 175.2 | 176.1 | top |  |
| 20 | Cinderedge Crescent (280029) | 38.8 |  | 139.4 |  | 178.1 | 172.9 | 178.3 | 176.3 | 173.7 | 173.2 | 175.5 | top |  |
| 21 | Hammer of the Vesper (18683) | 35.6 |  | 142.6 |  | 178.2 | 176.4 | 178.2 | 177.9 | 174.5 | 174.2 | 176.6 | top |  |
| 22 | Cold Forged Hammer (20648) | 29.7 |  | 147.6 |  | 177.3 | 176.5 | 177.5 | 175.5 | 174.3 | 173.9 | 174.8 | top |  |
| 24 | Well Balanced Axe (18347) | 53.4 |  | 122.1 |  | 175.5 | 166.3 | 175.4 | 172.1 | 171.3 | 176.0 | 168.9 | top |  |
| 38 | Hand of Edward the Odd (2243) | 107.5 | 0.7 | 50.2 |  | 158.4 | 155.0 | 159.6 | 155.2 | 155.3 | 156.5 | 156.4 | guide |  |
| 51 | Demonfork (12621) | 0.0 |  | 149.6 |  | 149.6 | 149.6 | 149.6 | 149.6 | 149.6 | 149.6 | 149.6 | unvalued: unmodelled chance on hit |  |
| 69 | Masterwork Stormhammer (12794) | 0.0 | 10.8 | 118.2 |  | 129.0 | 129.0 | 129.0 | 129.0 | 129.0 | 129.0 | 129.0 | guide |  |
| 77 | Serenity (12781) | 0.0 |  | 124.2 |  | 124.2 | 124.2 | 124.2 | 124.2 | 124.2 | 124.2 | 124.2 | unvalued: unmodelled chance on hit |  |
| 82 | Fist of Stone (17733) | 25.8 |  | 92.3 |  | 118.0 | 117.5 | 118.1 | 117.2 | 114.3 | 113.3 | 115.7 | unvalued: unmodelled chance on hit |  |
| 83 | Hurd Smasher (13198) | 0.0 |  | 117.7 |  | 117.7 | 117.7 | 117.7 | 117.7 | 117.7 | 117.7 | 117.7 | unvalued: unmodelled chance on hit |  |
| 97 | Fist of the Damned (10804) | 8.4 |  | 95.1 |  | 103.5 | 103.7 | 103.5 | 102.7 | 104.1 | 106.7 | 102.1 | unvalued: unmodelled chance on hit |  |
| 104 | Fist of Stone (17943) | 5.5 |  | 92.6 |  | 98.1 | 97.9 | 98.1 | 97.3 | 96.5 | 97.2 | 97.0 | unvalued: unmodelled chance on hit |  |
| 144 | Keris of Zul'Serak (12582) | 0.0 | 5.4 | 31.5 |  | 36.9 | 36.9 | 36.9 | 36.9 | 36.9 | 36.9 | 36.9 | guide |  |
| 162 | Julie's Dagger (6660) | 0.0 |  | 10.8 |  | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | unvalued: unmodelled chance on hit |  |
| 163 | Enchanted Azsharite Felbane Dagger (10697) | 8.8 |  | 1.0 |  | 9.8 | 9.3 | 9.8 | 10.2 | 10.4 | 9.8 | 9.8 | unvalued: unmodelled use |  |

## offhand (53 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 434.4 |  |  |  | 434.4 | 423.8 | 434.4 | 386.1 | 344.8 | 464.1 | 431.2 | top, top shield | yes |
| 2 | Bulwark of Lost Seasons (278216) | 394.3 |  |  |  | 394.3 | 386.0 | 394.5 | 346.2 | 310.1 | 428.6 | 390.4 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 417.6 |  |  |  | 417.6 | 426.4 | 419.3 | 372.3 | 323.3 | 426.1 | 417.7 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 407.0 |  |  |  | 407.0 | 387.7 | 407.3 | 359.1 | 310.3 | 413.5 | 406.5 | top, top shield, current |  |
| 5 | The Immovable Object (19321) | 353.5 |  |  |  | 353.5 | 343.0 | 353.5 | 316.0 | 270.7 | 399.8 | 394.7 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 365.2 |  |  |  | 365.2 | 358.6 | 365.4 | 322.4 | 288.5 | 394.1 | 364.5 | top, top shield |  |
| 7 | Barrier Shield (18499) | 303.4 |  |  |  | 303.4 | 293.1 | 303.4 | 265.1 | 226.7 | 383.6 | 340.4 | top, top shield |  |
| 8 | Bloodfur Bulwark (280063) | 315.9 |  |  |  | 315.9 | 304.8 | 315.9 | 276.9 | 236.7 | 380.0 | 338.5 | top, top shield |  |
| 9 | Masterwork Shield of Blocking (10271, suffix 1678) | 298.8 |  |  |  | 298.8 | 286.3 | 298.7 | 256.1 | 220.2 | 377.8 | 297.7 | top |  |
| 9 | Masterwork Shield of the Falcon (10271, suffix 446) | 328.8 |  |  |  | 328.8 | 311.6 | 328.9 | 290.3 | 256.7 | 348.1 | 330.4 | top |  |
| 9 | Masterwork Shield of the Monkey (10271, suffix 612) | 331.2 |  |  |  | 331.2 | 314.1 | 331.1 | 293.2 | 256.6 | 347.5 | 332.1 | top |  |
| 10 | Hyperion Shield of Blocking (10367, suffix 1677) | 298.8 |  |  |  | 298.8 | 286.3 | 298.7 | 256.1 | 220.2 | 377.8 | 297.7 | top, top shield |  |
| 10 | Hyperion Shield of the Falcon (10367, suffix 446) | 328.8 |  |  |  | 328.8 | 311.6 | 328.9 | 290.3 | 256.7 | 348.1 | 330.4 | top |  |
| 10 | Hyperion Shield of the Monkey (10367, suffix 612) | 331.2 |  |  |  | 331.2 | 314.1 | 331.1 | 293.2 | 256.6 | 347.5 | 332.1 | top |  |
| 11 | Exalted Shield of Blocking (14982, suffix 1678) | 298.8 |  |  |  | 298.8 | 286.3 | 298.7 | 256.1 | 220.2 | 377.8 | 297.7 | top, top shield |  |
| 11 | Exalted Shield of the Defender (14982, suffix 990423) | 324.6 |  |  |  | 324.6 | 315.8 | 324.8 | 287.8 | 251.4 | 342.5 | 327.4 | top |  |
| 11 | Exalted Shield of the Falcon (14982, suffix 446) | 328.8 |  |  |  | 328.8 | 311.6 | 328.9 | 290.3 | 256.7 | 348.1 | 330.4 | top |  |
| 11 | Exalted Shield of the Monkey (14982, suffix 612) | 331.2 |  |  |  | 331.2 | 314.1 | 331.1 | 293.2 | 256.6 | 347.5 | 332.1 | top |  |
| 12 | Observer's Shield (18485) | 344.4 |  |  |  | 344.4 | 377.7 | 347.3 | 307.0 | 266.8 | 354.1 | 346.0 | top, top shield |  |
| 13 | Mercurial Guard of Blocking (10158, suffix 1678) | 294.7 |  |  |  | 294.7 | 282.3 | 294.6 | 252.4 | 217.0 | 372.8 | 292.7 | top |  |
| 13 | Mercurial Guard of the Falcon (10158, suffix 446) | 324.7 |  |  |  | 324.7 | 307.7 | 324.8 | 286.7 | 253.6 | 343.1 | 325.5 | top |  |
| 14 | Intricately Runed Shield (18696) | 321.8 |  |  |  | 321.8 | 312.3 | 321.8 | 287.3 | 246.9 | 367.9 | 362.2 | top, top shield |  |
| 15 | Crest of Supremacy (10835) | 343.1 |  |  |  | 343.1 | 329.8 | 343.2 | 304.9 | 272.7 | 363.2 | 339.7 | top, top shield |  |
| 16 | Antique Bulwark (281637) | 340.6 |  |  |  | 340.6 | 332.3 | 340.7 | 301.6 | 267.4 | 361.1 | 336.8 | top, top shield |  |
| 17 | Darrowshire Strongguard (14002) | 339.3 |  |  |  | 339.3 | 330.4 | 339.3 | 299.3 | 261.3 | 359.5 | 340.4 | top |  |
| 18 | Raptorscale Bulwark (280014) | 335.5 |  |  |  | 335.5 | 325.4 | 335.3 | 296.9 | 260.1 | 356.5 | 341.4 | top |  |
| 19 | Sacred Protector (16998) | 347.4 |  |  |  | 347.4 | 336.4 | 347.6 | 308.2 | 265.5 | 355.4 | 348.9 | top, top shield |  |
| 20 | Skullflame Shield (1168) | 323.7 | 13.6 |  |  | 337.3 | 330.2 | 337.3 | 296.4 | 255.7 | 350.6 | 342.2 | top, guide |  |
| 21 | Avalanchion's Stony Hide (18673) | 324.0 |  |  |  | 324.0 | 314.2 | 324.0 | 288.7 | 246.9 | 350.3 | 345.6 | top, top shield |  |
| 23 | Triumphant Shield of the Monkey (15687, suffix 614) | 333.5 |  |  |  | 333.5 | 316.3 | 333.3 | 295.4 | 258.5 | 349.3 | 334.2 | top |  |
| 24 | Rattlecage Buckler (14528) | 338.2 |  |  |  | 338.2 | 327.7 | 338.5 | 299.2 | 258.9 | 349.2 | 341.0 | top |  |
| 26 | Draconian Aegis of the Legion (22336) | 332.3 |  |  |  | 332.3 | 322.4 | 332.4 | 293.7 | 252.7 | 345.0 | 337.1 | top |  |
| 27 | Petrified Bark Shield (18352) | 294.2 |  |  |  | 294.2 | 285.8 | 294.2 | 261.2 | 223.4 | 344.0 | 336.9 | top |  |
| 28 | Blackskull Shield (1169) | 322.2 |  |  |  | 322.2 | 343.7 | 322.9 | 292.0 | 258.0 | 326.8 | 320.0 | top, top shield |  |
| 30 | Rhombeard Protector (13205) | 329.1 |  |  |  | 329.1 | 319.9 | 329.6 | 290.5 | 253.3 | 341.2 | 332.0 | top |  |
| 31 | Dreadguard's Protector (18756) | 326.7 |  |  |  | 326.7 | 316.8 | 326.8 | 290.3 | 251.1 | 340.9 | 332.9 | top |  |
| 92 | Skull of Burning Shadows (13524) | 21.4 |  |  |  | 21.4 | 66.8 | 24.1 | 21.6 | 21.1 | 21.1 | 22.5 | top held |  |
| 93 | Despair's End (278405) | 66.0 |  |  |  | 66.0 | 62.7 | 66.3 | 63.6 | 59.3 | 59.6 | 61.9 | top held |  |
| 94 | Tome of Knowledge (13385) | 65.4 |  |  |  | 65.4 | 57.2 | 65.4 | 62.5 | 61.7 | 65.2 | 60.1 | top held |  |
| 95 | Ancient Cornerstone Grimoire (17067) | 63.0 |  |  |  | 63.0 | 60.9 | 63.5 | 60.5 | 58.5 | 58.2 | 59.6 | top held, unvalued: unmodelled use |  |
| 96 | Cloud Stone (17737) | 24.2 |  |  |  | 24.2 | 58.3 | 26.5 | 24.4 | 24.0 | 23.3 | 23.1 | top held |  |
| 97 | Tome of the Darkspear Prophecy (272087) | 57.9 |  |  |  | 57.9 | 55.1 | 58.1 | 56.0 | 50.9 | 50.8 | 54.0 | top held |  |
| 98 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 57.9 |  |  |  | 57.9 | 48.4 | 57.7 | 54.3 | 52.9 | 57.6 | 50.8 | top held |  |
| 99 | Master's Rod of the Monkey (15942, suffix 614) | 57.9 |  |  |  | 57.9 | 48.4 | 57.7 | 54.3 | 52.9 | 57.6 | 50.8 | top held |  |
| 100 | Eternal Rod of the Monkey (15989, suffix 614) | 57.9 |  |  |  | 57.9 | 48.4 | 57.7 | 54.3 | 52.9 | 57.6 | 50.8 | top held |  |
| 101 | Scepter of Interminable Focus (22329) | 41.6 |  |  |  | 41.6 | 56.1 | 43.4 | 38.0 | 38.9 | 38.0 | 38.6 | top held |  |
| 102 | Elegant Scepter of the Monkey (15940, suffix 611) | 52.6 |  |  |  | 52.6 | 44.0 | 52.5 | 49.3 | 48.1 | 52.3 | 46.2 | top held |  |
| 103 | Bonecaster's Star of the Monkey (15986, suffix 611) | 52.6 |  |  |  | 52.6 | 44.0 | 52.5 | 49.3 | 48.1 | 52.3 | 46.2 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 52.6 |  |  |  | 52.6 | 44.0 | 52.5 | 49.3 | 48.1 | 52.3 | 46.2 | top held |  |
| 105 | Resplendent Orb of the Monkey (15988, suffix 611) | 52.6 |  |  |  | 52.6 | 44.0 | 52.5 | 49.3 | 48.1 | 52.3 | 46.2 | top held |  |
| 109 | Book of the Dead (13353) | 47.4 |  |  |  | 47.4 | 46.2 | 47.7 | 45.1 | 43.4 | 42.2 | 43.7 | unvalued: unmodelled use |  |
| 140 | Furbolg Medicine Pouch (16768) | 22.3 |  |  |  | 22.3 | 21.3 | 22.3 | 21.7 | 18.7 | 18.4 | 20.5 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -32.6 |  |  |  | -32.6 | -19.8 | -32.2 | -29.6 | -31.0 | -39.9 | -27.2 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 15.0 |  |  | 15.0 | 15.0 | 15.0 | 15.0 | 15.0 | 15.0 | 15.0 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

