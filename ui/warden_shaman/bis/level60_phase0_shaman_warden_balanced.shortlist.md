# Shortlist: shaman_warden_balanced

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `76d76c24c6d8d958066e`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 309.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 309.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 50.2560, Parry 34.6719, Dodge 31.4565, Crit 15.3267, Hit 12.0312, Block 4.6293
- below 8% hit: Expertise 81.2203, Hit 59.9559, Parry 32.4340, Dodge 28.5596, Crit 9.1876, Defense 5.0637
- above 8% hit: Expertise 50.5510, Parry 34.8710, Dodge 31.6257, Crit 15.3229, Hit 13.0200, Block 4.6293
- below 440 Defense: Expertise 49.4293, Parry 32.9825, Dodge 29.0069, Crit 15.3597, Hit 11.7662, Defense 3.7850
- above 440 Defense: Expertise 56.1348, Parry 38.4789, Dodge 34.8119, Crit 16.9301, Hit 12.1843, Defense 4.0638

## head (34 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 112.5 |  |  |  | 112.5 | 205.5 | 114.5 | 105.3 | 106.5 | top |  |
| 2 | Helm of Narv (2245) | 174.1 |  |  |  | 174.1 | 163.8 | 174.3 | 167.4 | 162.7 | top, guide |  |
| 3 | Outlaw's Collar (279253) | 172.3 |  |  |  | 172.3 | 152.1 | 172.5 | 167.6 | 167.7 | top, current | yes |
| 4 | Black Dragonscale Helm (252605) | 168.2 |  |  |  | 168.2 | 150.7 | 169.1 | 157.6 | 159.4 | top |  |
| 5 | Beaststalker's Cap (16677) | 158.9 |  |  | 8.3 | 167.2 | 156.8 | 167.6 | 158.9 | 156.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Dinofrill Casque (280019) | 157.8 |  |  |  | 157.8 | 142.4 | 157.9 | 150.7 | 148.1 | top, guide |  |
| 7 | Face of The Five Thunders (227021) | 147.3 |  |  | 7.9 | 155.2 | 147.6 | 155.8 | 148.9 | 146.0 | top |  |
| 8 | Tattered Leather Hood (18698) | 112.5 |  |  |  | 112.5 | 155.1 | 113.6 | 109.0 | 106.8 | top |  |
| 9 | Defias Enforcer's Mask (287019) | 124.7 |  |  |  | 124.7 | 154.7 | 125.0 | 122.4 | 126.0 | top, unvalued: set not in the sim |  |
| 10 | Backwood Helm (18421) | 153.6 |  |  |  | 153.6 | 137.8 | 153.9 | 145.5 | 144.9 | top, guide |  |
| 11 | Coif of The Five Thunders (227002) | 143.0 |  |  | 7.9 | 150.9 | 144.0 | 151.6 | 144.3 | 141.0 | top |  |
| 12 | Warbear Helm (252485) | 151.1 |  |  |  | 151.1 | 142.6 | 151.2 | 148.3 | 145.4 | top |  |
| 13 | Blue Dragonscale Helm (252604) | 103.0 |  |  |  | 103.0 | 149.4 | 104.6 | 94.9 | 91.8 | top |  |
| 14 | Carrion Scorpid Helm (18479) | 95.7 |  |  |  | 95.7 | 142.5 | 96.9 | 90.2 | 85.7 | top |  |
| 15 | Shapeshifter's Helm (270117) | 141.8 |  |  |  | 141.8 | 136.3 | 142.3 | 132.1 | 134.1 | top |  |
| 16 | Skyfury Helm (20134) | 141.7 |  |  |  | 141.7 | 131.7 | 141.9 | 135.9 | 133.6 | top |  |
| 17 | Savage Gladiator Helm (11729) | 137.0 |  |  |  | 137.0 | 130.0 | 137.1 | 131.4 | 126.9 | top, guide: set not in the sim |  |
| 18 | Shadowcraft Cap (16707) | 127.8 |  |  | 8.2 | 136.0 | 126.0 | 136.2 | 132.0 | 131.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Crown of The Five Thunders (227013) | 127.8 |  |  | 7.9 | 135.8 | 129.7 | 136.2 | 128.4 | 125.8 | top |  |
| 20 | Scarlet Executioner's Guise (284086) | 64.6 |  |  |  | 64.6 | 135.9 | 66.1 | 62.9 | 62.3 | top |  |
| 21 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 134.4 |  |  |  | 134.4 | 124.2 | 134.5 | 127.5 | 124.2 | top |  |
| 22 | Braincage (12549) | 83.9 |  |  |  | 83.9 | 132.0 | 85.3 | 77.4 | 75.3 | top |  |
| 23 | Bone Ring Helm (14539) | 130.0 |  |  |  | 130.0 | 129.2 | 130.2 | 124.2 | 121.9 | top |  |
| 24 | Crown of Tyranny (13359) | 129.0 |  |  |  | 129.0 | 120.8 | 129.0 | 124.4 | 119.8 | top |  |
| 25 | Masterwork Circlet of the Monkey (10272, suffix 635) | 128.8 |  |  |  | 128.8 | 119.1 | 128.9 | 122.0 | 118.8 | top |  |
| 26 | Mercurial Circlet of the Monkey (10160, suffix 635) | 128.2 |  |  |  | 128.2 | 118.5 | 128.4 | 121.6 | 118.4 | top |  |
| 27 | Magnificent Helmet of the Monkey (15670, suffix 635) | 127.6 |  |  |  | 127.6 | 118.0 | 127.8 | 121.1 | 118.0 | top |  |
| 28 | Coif of Elements (16667) | 118.0 |  |  | 9.1 | 127.1 | 126.5 | 127.6 | 120.1 | 116.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Mask (16698) | 85.3 |  |  | 9.1 | 94.4 | 94.5 | 95.0 | 91.3 | 90.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Wildheart Cowl (16720) | 79.6 |  |  | 14.0 | 93.6 | 94.0 | 94.0 | 89.7 | 88.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Crown (16686) | 79.4 |  |  | 9.1 | 88.5 | 87.9 | 89.1 | 84.9 | 84.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Crown (16693) | 76.6 |  |  | 9.1 | 85.7 | 86.2 | 86.2 | 82.5 | 82.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Cowl (20408) | 8.8 |  |  |  | 8.8 | 8.7 | 8.8 | 7.6 | 6.7 | unvalued: set not in the sim |  |
| 162 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 59.5 |  |  |  | 59.5 | 124.6 | 60.8 | 55.6 | 56.8 | top |  |
| 2 | Star of Mystaria (12103) | 40.0 |  |  |  | 40.0 | 102.8 | 41.4 | 39.2 | 39.9 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 45.6 |  |  |  | 45.6 | 93.2 | 46.8 | 44.7 | 45.0 | top |  |
| 4 | Everstaring Abomination Eye (284097) | 40.4 |  |  |  | 40.4 | 88.7 | 41.3 | 40.2 | 39.8 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 86.9 |  |  |  | 86.9 | 76.5 | 87.1 | 85.9 | 87.4 | top, current | yes |
| 6 | Beads of Ogre Might (22150) | 38.6 |  |  |  | 38.6 | 85.8 | 39.6 | 38.9 | 39.0 | top |  |
| 7 | Pendant of Celerity (22340) | 41.0 |  |  |  | 41.0 | 83.7 | 42.1 | 39.8 | 41.4 | top |  |
| 8 | Talisman of Evasion (13177) | 81.6 |  |  |  | 81.6 | 78.0 | 81.9 | 74.2 | 82.6 | top, guide |  |
| 9 | Evil Eye Pendant (18381) | 74.9 |  |  |  | 74.9 | 71.1 | 75.1 | 68.6 | 72.3 | top, guide |  |
| 10 | Verek's Collar (11755) | 66.2 |  |  |  | 66.2 | 64.7 | 66.4 | 62.0 | 68.2 | top, guide |  |
| 11 | Sentimental Locket (276740) | 19.4 |  |  |  | 19.4 | 66.9 | 20.4 | 19.6 | 20.0 | top |  |
| 12 | Medallion of Grand Marshal Morris (13091) | 59.9 |  |  |  | 59.9 | 65.6 | 60.0 | 52.8 | 55.1 | top |  |
| 13 | Scout's Medallion (19534) | 64.8 |  |  |  | 64.8 | 57.0 | 64.9 | 63.5 | 64.5 | top |  |
| 14 | Artifact Seeker's Pendant (277202) | 62.5 |  |  |  | 62.5 | 57.9 | 62.6 | 62.5 | 62.4 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1772) | 57.5 |  |  |  | 57.5 | 50.0 | 57.8 | 54.3 | 61.1 | top |  |
| 15 | Prismatic Pendant of the Defender (12048, suffix 990423) | 49.3 |  |  |  | 49.3 | 51.4 | 49.4 | 46.5 | 46.6 | top |  |
| 16 | Jungle Necklace of Eluding (12046, suffix 1769) | 54.6 |  |  |  | 54.6 | 47.6 | 54.9 | 51.5 | 58.2 | top |  |
| 16 | Jungle Necklace of the Defender (12046, suffix 990424) | 47.2 |  |  |  | 47.2 | 49.3 | 47.3 | 44.3 | 44.6 | top |  |
| 17 | Lady Maye's Pendant (14558) | 55.7 |  |  |  | 55.7 | 55.2 | 56.1 | 54.2 | 54.5 | top |  |
| 18 | Mark of Captivity (287024) | 53.2 |  |  |  | 53.2 | 55.6 | 53.2 | 50.1 | 50.7 | top |  |
| 19 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 51.7 |  |  |  | 51.7 | 45.2 | 52.0 | 48.7 | 55.3 | top |  |
| 20 | Swamp Pendant of Eluding (12045, suffix 1767) | 51.7 |  |  |  | 51.7 | 45.2 | 52.0 | 48.7 | 55.3 | top |  |
| 21 | Woven Ivy Necklace (19159) | 53.7 |  |  |  | 53.7 | 48.7 | 53.8 | 53.4 | 53.7 | top |  |
| 22 | Arctic Pendant of Eluding (12044, suffix 1764) | 48.8 |  |  |  | 48.8 | 42.8 | 49.1 | 45.9 | 52.3 | top |  |
| 23 | Scout's Medallion (19535) | 51.8 |  |  |  | 51.8 | 45.6 | 51.9 | 50.8 | 51.6 | top |  |
| 24 | Vermilion Necklace of the Defender (12027, suffix 990424) | 47.2 |  |  |  | 47.2 | 49.3 | 47.3 | 44.3 | 44.6 | top |  |
| 24 | Vermilion Necklace of the Monkey (12027, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top |  |
| 25 | Granite Necklace of the Defender (12036, suffix 990424) | 47.2 |  |  |  | 47.2 | 49.3 | 47.3 | 44.3 | 44.6 | top |  |
| 25 | Granite Necklace of the Monkey (12036, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top |  |
| 26 | Sunprism Pendant (20649) | 49.7 |  |  |  | 49.7 | 43.5 | 49.8 | 48.7 | 49.5 | top |  |
| 29 | Conqueror's Medallion (12059) | 49.0 |  |  |  | 49.0 | 46.3 | 49.1 | 49.3 | 49.3 | top |  |
| 76 | Lei of Lilies (1315) | 22.8 |  |  |  | 22.8 | 23.7 | 22.8 | 22.8 | 22.5 | unvalued: unmodelled use |  |

## shoulder (35 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of The Five Thunders (227019) | 145.6 |  |  | 7.9 | 153.5 | 183.1 | 154.1 | 147.0 | 149.5 | top |  |
| 2 | Defiler's Chain Pauldrons (20158) | 161.1 |  |  | 8.7 | 169.8 | 159.0 | 170.3 | 161.0 | 158.5 | top, current | yes |
| 3 | Pauldrons of The Five Thunders (227003) | 108.6 |  |  | 7.9 | 116.6 | 163.3 | 118.0 | 109.7 | 105.8 | top |  |
| 4 | Darkspear Epaulets (272106) | 162.6 |  |  |  | 162.6 | 142.1 | 162.9 | 154.4 | 153.7 | top, guide |  |
| 5 | Spaulders of Containment (287022) | 125.3 |  |  |  | 125.3 | 155.3 | 125.6 | 120.7 | 123.0 | top |  |
| 6 | Defiler's Mail Pauldrons (20203) | 144.5 |  |  | 8.7 | 153.1 | 147.9 | 153.8 | 145.8 | 142.7 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 138.9 |  |  | 8.7 | 147.6 | 137.1 | 147.7 | 141.8 | 139.1 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 136.5 |  |  | 5.6 | 142.1 | 134.7 | 142.5 | 136.1 | 133.5 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 93.2 |  |  |  | 93.2 | 140.1 | 94.2 | 88.8 | 84.5 | top, unvalued: set not in the sim |  |
| 10 | Truestrike Shoulders (12927) | 69.0 |  |  |  | 69.0 | 140.0 | 70.5 | 66.7 | 64.9 | top |  |
| 11 | Darkspear Pauldrons (272105) | 139.8 |  |  |  | 139.8 | 119.5 | 140.0 | 134.7 | 136.3 | top |  |
| 12 | Hermit's Pauldron (275737) | 67.1 |  |  |  | 67.1 | 129.1 | 68.4 | 62.1 | 59.5 | top |  |
| 13 | Bone Golem Shoulders (18686) | 127.5 |  |  |  | 127.5 | 117.3 | 127.9 | 119.8 | 118.1 | top, guide |  |
| 14 | Stratholme Militia Shoulderguard (18742) | 127.5 |  |  |  | 127.5 | 115.8 | 127.8 | 120.1 | 118.5 | top |  |
| 15 | Beaststalker's Mantle (16679) | 114.7 |  |  | 8.3 | 123.0 | 117.4 | 123.2 | 116.5 | 113.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Death's Clutch (14503) | 98.8 |  |  |  | 98.8 | 121.6 | 99.7 | 95.3 | 94.7 | top |  |
| 17 | Darkspear Shoulderguards (272958) | 118.3 |  |  |  | 118.3 | 117.1 | 118.9 | 110.2 | 106.4 | top |  |
| 18 | Golem Fitted Pauldrons (22212) | 116.3 |  |  |  | 116.3 | 109.3 | 116.5 | 110.1 | 107.1 | top |  |
| 19 | Demondash Spaulders (18320) | 115.9 |  |  |  | 115.9 | 107.7 | 116.0 | 110.4 | 107.3 | top |  |
| 20 | Shadowcraft Spaulders (16708) | 103.0 |  |  | 8.2 | 111.2 | 109.3 | 111.6 | 106.9 | 107.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Wyrmhide Spaulders (12082) | 39.6 |  |  |  | 39.6 | 111.0 | 41.1 | 37.3 | 36.4 | top |  |
| 23 | Wyrmtongue Shoulders (13358) | 106.4 |  |  |  | 106.4 | 94.3 | 106.6 | 101.9 | 101.9 | top |  |
| 24 | Golden Mantle of the Dawn (19058) | 106.2 |  |  |  | 106.2 | 99.6 | 106.3 | 103.7 | 101.7 | top |  |
| 25 | Pauldrons of Elements (16669) | 96.1 |  |  | 9.1 | 105.2 | 105.4 | 105.6 | 100.4 | 96.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Defiler's Epaulets (20176) | 97.7 |  |  | 5.6 | 103.3 | 103.6 | 104.0 | 98.4 | 95.8 | top |  |
| 27 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 103.6 |  |  |  | 103.6 | 96.0 | 103.7 | 97.6 | 94.6 | top |  |
| 31 | Spaulders of the Unseen (13116) | 101.7 |  |  |  | 101.7 | 90.1 | 101.9 | 97.0 | 97.4 | top |  |
| 36 | Mantle of The Five Thunders (227011) | 90.5 |  |  | 7.9 | 98.4 | 98.4 | 98.7 | 91.9 | 88.1 | set partner |  |
| 44 | Stormshroud Shoulders (15058) | 90.0 |  |  | 1.9 | 91.9 | 82.7 | 92.0 | 87.1 | 91.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Wildheart Spaulders (16718) | 67.6 |  |  | 14.0 | 81.6 | 81.6 | 82.0 | 77.8 | 76.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Dreadmist Mantle (16701) | 68.1 |  |  | 9.1 | 77.3 | 76.7 | 77.6 | 74.9 | 73.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Magister's Mantle (16689) | 56.9 |  |  | 9.1 | 66.1 | 65.6 | 66.5 | 63.2 | 63.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Shoulderpads (276741) | 65.0 |  |  |  | 65.0 | 61.0 | 65.0 | 63.5 | 61.9 | unvalued: set not in the sim |  |
| 94 | Devout Mantle (16695) | 48.8 |  |  | 9.1 | 58.0 | 58.3 | 58.4 | 55.2 | 55.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | 7.0 | 6.2 | unvalued: set not in the sim |  |

## back (33 of 1448 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Cloak (272415) | 59.5 |  |  |  | 59.5 | 107.3 | 60.5 | 56.9 | 54.5 | top |  |
| 2 | Shifting Cloak (18511) | 104.5 |  |  |  | 104.5 | 92.7 | 104.8 | 99.6 | 106.1 | top, current |  |
| 3 | Howler's Furs (272414) | 49.0 |  |  |  | 49.0 | 96.1 | 50.0 | 48.6 | 48.0 | top |  |
| 4 | Arcanoweave Cloak (272411) | 43.8 |  |  |  | 43.8 | 91.0 | 45.1 | 41.8 | 42.0 | top |  |
| 5 | Cloak of Flames (3475) | 25.0 |  |  |  | 25.0 | 74.1 | 26.0 | 24.1 | 24.1 | top |  |
| 6 | Redoubt Cloak (18495) | 69.8 |  |  |  | 69.8 | 73.7 | 69.8 | 64.0 | 64.2 | top, guide |  |
| 7 | Stoneskin Gargoyle Cape (13397) | 73.5 |  |  |  | 73.5 | 68.9 | 73.6 | 71.6 | 70.1 | top, guide |  |
| 8 | Shadow Prowler's Cloak (22269) | 71.8 |  |  |  | 71.8 | 63.5 | 72.0 | 69.6 | 70.1 | top |  |
| 9 | Cloak of the Tidemistress (276737) | 47.3 |  |  |  | 47.3 | 71.1 | 47.8 | 45.4 | 43.2 | top |  |
| 10 | Predator's Shroud (287044) | 67.3 |  |  |  | 67.3 | 62.3 | 67.3 | 66.0 | 65.4 | top |  |
| 11 | The Emperor's New Cape (11930) | 63.3 |  |  |  | 63.3 | 59.2 | 63.4 | 61.9 | 61.0 | top, guide |  |
| 12 | Deathguard's Cloak (20068) | 61.4 |  |  |  | 61.4 | 57.8 | 61.4 | 60.8 | 60.1 | top |  |
| 13 | Cape of the Black Baron (13340) | 59.4 |  |  |  | 59.4 | 51.0 | 59.5 | 57.7 | 58.9 | top |  |
| 14 | Pale Moon Cloak (18734) | 44.8 |  |  |  | 44.8 | 58.6 | 45.1 | 44.6 | 43.2 | top |  |
| 15 | Windserpent Scaled Cloak (284866) | 39.6 |  |  |  | 39.6 | 58.3 | 40.2 | 37.9 | 38.8 | top |  |
| 16 | Bloodmoon Cloak (12967) | 56.0 |  |  |  | 56.0 | 57.7 | 56.1 | 53.2 | 52.1 | top |  |
| 17 | Fel Cape (279269) | 56.4 |  |  |  | 56.4 | 50.3 | 56.4 | 55.6 | 55.3 | top |  |
| 18 | Cloak of Earth and Sky (279270) | 56.0 |  |  |  | 56.0 | 56.2 | 56.2 | 54.9 | 53.3 | top |  |
| 19 | Master's Cloak of the Defender (10249, suffix 990424) | 52.7 |  |  |  | 52.7 | 54.6 | 52.7 | 49.0 | 48.7 | top |  |
| 19 | Master's Cloak of the Monkey (10249, suffix 611) | 55.7 |  |  |  | 55.7 | 50.5 | 55.8 | 54.2 | 54.0 | top |  |
| 20 | Masterwork Cape of the Defender (10267, suffix 990424) | 52.7 |  |  |  | 52.7 | 54.6 | 52.7 | 49.0 | 48.7 | top |  |
| 20 | Masterwork Cape of the Monkey (10267, suffix 611) | 55.7 |  |  |  | 55.7 | 50.5 | 55.8 | 54.2 | 54.0 | top |  |
| 21 | Supreme Cape of the Monkey (15437, suffix 611) | 55.7 |  |  |  | 55.7 | 50.5 | 55.8 | 54.2 | 54.0 | top |  |
| 22 | Blisterbane Wrap (12552) | 55.3 |  |  |  | 55.3 | 47.5 | 55.4 | 53.2 | 54.2 | top |  |
| 23 | Cloak of Warding (18413) | 52.3 |  |  |  | 52.3 | 54.8 | 52.4 | 44.7 | 43.0 | top |  |
| 24 | Adventurer's Cape of the Defender (10258, suffix 990424) | 52.7 |  |  |  | 52.7 | 54.6 | 52.7 | 49.0 | 48.7 | top |  |
| 24 | Adventurer's Cape of the Monkey (10258, suffix 609) | 53.6 |  |  |  | 53.6 | 48.4 | 53.7 | 52.0 | 51.9 | top |  |
| 25 | Chromatic Cloak (18509) | 53.7 |  |  |  | 53.7 | 49.7 | 53.6 | 53.3 | 54.1 | top |  |
| 26 | Mighty Cloak of the Monkey (10148, suffix 609) | 53.5 |  |  |  | 53.5 | 48.3 | 53.6 | 51.9 | 51.8 | top |  |
| 27 | Mercurial Cloak of the Monkey (10159, suffix 609) | 53.5 |  |  |  | 53.5 | 48.3 | 53.6 | 51.9 | 51.8 | top |  |
| 29 | Blackveil Cape (11626) | 52.5 |  |  |  | 52.5 | 45.1 | 52.7 | 50.9 | 52.2 | top |  |
| 30 | Cape of the Fire Salamander (11812) | 51.5 |  |  |  | 51.5 | 52.6 | 51.6 | 50.0 | 52.5 | top |  |
| 53 | Horseman's Unyielding Shroud (284100) | 46.9 |  |  |  | 46.9 | 46.1 | 46.9 | 46.8 | 45.4 | unvalued: set not in the sim |  |

## chest (31 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Furbolg Rib Protector (280084) | 155.1 |  |  |  | 155.1 | 216.2 | 156.8 | 146.6 | 143.5 | top, guide |  |
| 2 | Onyxia Scale Breastplate (15141) | 209.6 |  |  |  | 209.6 | 196.5 | 210.0 | 198.1 | 194.4 | top, current |  |
| 3 | Dawn Armor (252483) | 160.6 |  |  |  | 160.6 | 183.0 | 161.9 | 153.5 | 157.1 | top |  |
| 4 | Beaststalker's Tunic (16674) | 171.8 |  |  | 8.3 | 180.2 | 168.7 | 180.6 | 170.9 | 167.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Shadowcraft Tunic (16721) | 138.4 |  |  | 8.2 | 146.6 | 172.0 | 147.6 | 140.7 | 140.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Ogre Forged Hauberk (18530) | 170.3 |  |  |  | 170.3 | 152.8 | 170.7 | 161.6 | 159.9 | top, guide |  |
| 7 | Savage Gladiator Chain (11726) | 170.2 |  |  |  | 170.2 | 152.3 | 170.4 | 163.1 | 160.6 | top, guide: set not in the sim |  |
| 8 | Chain of The Five Thunders (227024) | 161.0 |  |  | 7.9 | 168.9 | 160.5 | 169.4 | 161.1 | 156.9 | top |  |
| 9 | Robes of Dark Summons (280057) | 83.4 |  |  |  | 83.4 | 168.7 | 85.4 | 81.0 | 79.4 | top |  |
| 10 | Cutthroat Chestguard (276739) | 115.1 |  |  |  | 115.1 | 161.7 | 116.1 | 109.5 | 104.1 | top |  |
| 11 | Scales of the Devourer (282027) | 161.0 |  |  |  | 161.0 | 151.7 | 161.3 | 153.5 | 148.6 | top |  |
| 12 | Breastplate of the Chosen (13090) | 155.6 |  |  |  | 155.6 | 147.9 | 156.0 | 147.2 | 143.9 | top |  |
| 13 | Bloodmail Hauberk (14611) | 144.7 |  |  | 10.1 | 154.9 | 151.8 | 155.6 | 145.2 | 146.1 | top |  |
| 14 | Vest of The Five Thunders (227004) | 142.9 |  |  | 7.9 | 150.8 | 151.3 | 151.5 | 143.8 | 137.5 | top |  |
| 15 | Royal Decorated Armor (11820) | 147.7 |  |  |  | 147.7 | 140.5 | 147.8 | 140.8 | 135.3 | top |  |
| 16 | Tunic of The Five Thunders (227016) | 137.8 |  |  | 7.9 | 145.7 | 139.4 | 146.1 | 137.1 | 133.3 | top |  |
| 17 | Songbird Blouse (13378) | 145.1 |  |  |  | 145.1 | 142.9 | 145.3 | 137.1 | 136.3 | top |  |
| 18 | Breastplate of Bloodthirst (12757) | 145.0 |  |  |  | 145.0 | 128.8 | 145.1 | 139.9 | 144.7 | top |  |
| 19 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 144.0 |  |  |  | 144.0 | 133.7 | 144.1 | 135.8 | 131.6 | top |  |
| 20 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 144.0 |  |  |  | 144.0 | 133.7 | 144.1 | 135.8 | 131.6 | top |  |
| 21 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 143.3 |  |  |  | 143.3 | 133.0 | 143.4 | 135.2 | 131.0 | top |  |
| 22 | Vest of Elements (16666) | 131.0 |  |  | 9.1 | 140.1 | 139.0 | 140.7 | 132.2 | 126.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 139.5 |  |  |  | 139.5 | 129.7 | 139.7 | 132.7 | 129.1 | top |  |
| 34 | Defias Enforcer's Chest (287020) | 123.7 |  |  |  | 123.7 | 111.2 | 123.9 | 119.7 | 119.3 | unvalued: set not in the sim |  |
| 76 | Dreadmist Robe (16700) | 89.1 |  |  | 9.1 | 98.3 | 99.4 | 98.7 | 96.6 | 94.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Wildheart Vest (16706) | 83.5 |  |  | 14.0 | 97.4 | 98.2 | 97.8 | 92.6 | 90.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Robe (16690) | 79.1 |  |  | 9.1 | 88.2 | 88.7 | 88.7 | 84.7 | 84.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Magister's Robes (16688) | 79.0 |  |  | 9.1 | 88.1 | 87.9 | 88.7 | 84.2 | 84.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Stormshroud Armor (15056) | 84.8 |  |  | 1.9 | 86.7 | 71.3 | 86.9 | 81.2 | 87.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Dragonscale Breastplate (8367) | 75.2 |  |  |  | 75.2 | 77.1 | 75.2 | 69.9 | 65.8 | unvalued: unmodelled use |  |
| 215 | Twilight Cultist Robe (20407) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | 9.3 | 8.2 | unvalued: set not in the sim |  |

## wrist (30 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 69.7 |  |  |  | 69.7 | 114.4 | 70.8 | 65.9 | 64.7 | top, guide |  |
| 2 | Time-Forgotten Bindings (287041) | 61.9 |  |  |  | 61.9 | 109.9 | 62.9 | 58.7 | 56.1 | top |  |
| 3 | Blackmist Armguards (12966) | 55.8 |  |  |  | 55.8 | 103.3 | 56.8 | 54.4 | 52.8 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 95.7 |  |  |  | 95.7 | 85.1 | 95.8 | 93.1 | 93.5 | top, current |  |
| 5 | Beaststalker's Bindings (16681) | 81.2 |  |  | 8.3 | 89.5 | 81.5 | 89.6 | 85.4 | 84.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Forest Stalker's Bracers (19589) | 84.1 |  |  |  | 84.1 | 74.7 | 84.3 | 81.8 | 82.2 | top |  |
| 7 | Bands of The Five Thunders (227017) | 74.0 |  |  | 7.9 | 81.9 | 80.8 | 82.2 | 78.6 | 76.0 | top |  |
| 8 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 79.5 |  |  |  | 79.5 | 76.0 | 79.6 | 76.3 | 75.1 | top |  |
| 9 | Bindings of Elements (16671) | 55.0 |  |  | 9.1 | 64.1 | 78.7 | 64.6 | 60.5 | 58.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Magistrate's Cuffs (18726) | 73.7 |  |  |  | 73.7 | 77.6 | 73.7 | 67.4 | 67.2 | top |  |
| 11 | Bindings of The Five Thunders (227001) | 68.6 |  |  | 7.9 | 76.5 | 76.6 | 76.9 | 73.9 | 70.7 | top |  |
| 12 | Rubicund Armguards (11679) | 76.7 |  |  |  | 76.7 | 72.4 | 76.9 | 73.2 | 71.2 | top, guide |  |
| 13 | Shadowcraft Bracers (16710) | 68.3 |  |  | 8.2 | 76.5 | 68.6 | 76.6 | 73.8 | 74.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Lordly Armguards (13135) | 75.6 |  |  |  | 75.6 | 71.8 | 75.8 | 72.0 | 70.8 | top |  |
| 15 | Satyrhide Armbands (270125) | 72.5 |  |  |  | 72.5 | 65.0 | 72.7 | 67.8 | 67.8 | top |  |
| 16 | Marksman Bands (18296) | 72.2 |  |  |  | 72.2 | 65.8 | 72.3 | 68.4 | 67.1 | top |  |
| 17 | Blackmaw Bindings (287030) | 72.0 |  |  |  | 72.0 | 64.5 | 72.3 | 67.7 | 67.2 | top |  |
| 18 | Windtalker's Wristguards (19582) | 71.5 |  |  |  | 71.5 | 70.6 | 71.7 | 68.4 | 66.2 | top |  |
| 19 | Yeti Hide Bracers (19113) | 71.1 |  |  |  | 71.1 | 66.5 | 71.2 | 69.5 | 68.3 | top |  |
| 20 | Malefic Bracers (18700) | 70.6 |  |  |  | 70.6 | 68.5 | 70.6 | 67.3 | 66.3 | top |  |
| 21 | Masterwork Bracers of the Monkey (10265, suffix 611) | 70.5 |  |  |  | 70.5 | 65.2 | 70.6 | 66.9 | 65.2 | top |  |
| 22 | Bracers of the Eclipse (18375) | 70.4 |  |  |  | 70.4 | 64.4 | 70.5 | 68.7 | 68.2 | top |  |
| 23 | Triumphant Bracers of the Monkey (15679, suffix 611) | 70.2 |  |  |  | 70.2 | 64.9 | 70.3 | 66.7 | 65.0 | top |  |
| 24 | Wristguards of Renown (22204) | 70.1 |  |  |  | 70.1 | 64.3 | 70.2 | 68.4 | 67.8 | top |  |
| 25 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 68.8 |  |  |  | 68.8 | 65.4 | 68.9 | 67.0 | 66.9 | top |  |
| 29 | Bracers of The Five Thunders (227009) | 59.1 |  |  | 7.9 | 67.0 | 67.2 | 67.2 | 63.1 | 61.0 | top |  |
| 54 | Dreadmist Bracers (16703) | 45.3 |  |  | 9.1 | 54.4 | 54.5 | 54.6 | 52.9 | 52.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Wildheart Bracers (16714) | 37.1 |  |  | 14.0 | 51.1 | 50.6 | 51.4 | 49.0 | 48.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Magister's Bindings (16683) | 39.1 |  |  | 9.1 | 48.2 | 48.9 | 48.5 | 47.6 | 47.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Devout Bracers (16697) | 35.0 |  |  | 9.1 | 44.1 | 44.5 | 44.3 | 42.8 | 42.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1739 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Voone's Vice Grips (13963) | 107.0 |  |  |  | 107.0 | 173.9 | 108.5 | 101.6 | 99.0 | top, guide |  |
| 2 | Gauntlets of The Five Thunders (227006) | 98.6 |  |  | 7.9 | 106.6 | 154.2 | 107.9 | 100.9 | 98.3 | top |  |
| 3 | Mourning Handguards (279257) | 153.0 |  |  |  | 153.0 | 141.8 | 153.5 | 145.3 | 143.5 | top, current |  |
| 4 | Skyfury Gauntlets (20133) | 101.1 |  |  |  | 101.1 | 142.0 | 102.2 | 96.0 | 93.4 | top |  |
| 5 | Raider Gloves (272099) | 138.9 |  |  |  | 138.9 | 124.2 | 139.2 | 135.0 | 135.3 | top |  |
| 6 | Storm Gauntlets (12632) | 74.6 | 10.5 |  |  | 85.2 | 132.0 | 86.3 | 80.4 | 77.1 | top |  |
| 7 | Edgemaster's Handguards (14551) | 78.3 |  | 22.5 |  | 100.8 | 131.4 | 101.0 | 96.1 | 99.9 | top |  |
| 8 | Gauntlets of Accuracy (18349) | 88.1 |  |  |  | 88.1 | 128.7 | 89.2 | 82.1 | 81.5 | top |  |
| 9 | Gauntlets of Deftness (22410) | 127.4 |  |  |  | 127.4 | 116.6 | 127.7 | 119.7 | 117.4 | top, guide |  |
| 10 | Quickdraw Gloves (18377) | 125.5 |  |  |  | 125.5 | 123.4 | 125.9 | 116.4 | 120.5 | top |  |
| 11 | Raider Handguards (272101) | 123.9 |  |  |  | 123.9 | 122.7 | 124.4 | 115.3 | 110.2 | top |  |
| 12 | Desertstalkers's Gauntlets (20713) | 123.1 |  |  |  | 123.1 | 114.5 | 123.4 | 116.7 | 114.7 | top |  |
| 13 | Gauntlets of Elements (16672) | 69.6 |  |  | 9.1 | 78.7 | 122.2 | 79.8 | 73.4 | 71.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Raider Gloves (272100) | 117.8 |  |  |  | 117.8 | 105.2 | 118.0 | 114.4 | 114.7 | top |  |
| 15 | Dreadmist Wraps (16705) | 59.6 |  |  | 9.1 | 68.8 | 117.5 | 69.9 | 66.9 | 66.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Beaststalker's Gloves (16676) | 105.8 |  |  | 8.3 | 114.1 | 107.2 | 114.4 | 108.0 | 106.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Albinofur Grips (280026) | 105.4 |  | 5.9 |  | 111.3 | 104.8 | 111.4 | 106.0 | 102.7 | top |  |
| 18 | Grimm's Packing Gloves (276395) | 62.0 |  |  |  | 62.0 | 109.9 | 63.0 | 60.9 | 59.0 | top |  |
| 19 | Compound Gloves (287018) | 61.1 |  |  |  | 61.1 | 108.6 | 62.2 | 59.9 | 58.4 | top |  |
| 20 | Wastewalker's Gauntlets (20712) | 106.5 |  |  |  | 106.5 | 101.0 | 106.8 | 101.2 | 99.3 | top |  |
| 21 | Fists of The Five Thunders (227022) | 98.4 |  |  | 7.9 | 106.3 | 98.9 | 106.6 | 101.9 | 100.1 | top |  |
| 22 | Darkspinner Claws (13532) | 63.6 |  |  |  | 63.6 | 106.4 | 64.4 | 59.1 | 55.8 | top |  |
| 23 | Savage Gladiator Grips (11730) | 105.7 |  |  |  | 105.7 | 100.4 | 106.0 | 100.4 | 98.1 | top, unvalued: set not in the sim |  |
| 24 | Molten Fists (11814) | 104.8 |  |  |  | 104.8 | 101.1 | 105.1 | 99.5 | 97.9 | top |  |
| 25 | Scalegut Clenchers (275616) | 102.4 |  |  |  | 102.4 | 96.4 | 102.5 | 97.4 | 94.3 | top, guide |  |
| 26 | Bloodmail Gauntlets (14615) | 92.1 |  |  | 10.1 | 102.3 | 95.2 | 102.5 | 98.1 | 96.4 | top |  |
| 27 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 102.2 |  |  |  | 102.2 | 94.2 | 102.3 | 97.0 | 94.7 | top |  |
| 28 | Raider Handguards (272102) | 101.6 |  |  |  | 101.6 | 100.6 | 102.1 | 94.5 | 90.2 | top |  |
| 32 | Timbermaw Brawlers (19049) | 96.8 |  |  |  | 96.8 | 88.1 | 96.9 | 94.9 | 94.4 | top |  |
| 34 | Shadowcraft Gloves (16712) | 87.1 |  |  | 8.2 | 95.3 | 88.0 | 95.4 | 92.6 | 92.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Stormshroud Gloves (21278) | 42.6 |  |  | 1.9 | 44.5 | 86.1 | 45.5 | 42.1 | 42.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Grasp of The Five Thunders (227014) | 76.5 |  |  | 7.9 | 84.4 | 84.9 | 84.7 | 79.2 | 76.5 | set partner |  |
| 103 | Magister's Gloves (16684) | 49.9 |  |  | 9.1 | 59.0 | 59.5 | 59.3 | 56.9 | 56.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Gloves (16692) | 43.8 |  |  | 9.1 | 52.9 | 53.7 | 53.2 | 51.1 | 50.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Wildheart Gloves (16717) | 32.2 |  |  | 14.0 | 46.1 | 47.1 | 46.3 | 43.3 | 43.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (35 of 1593 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 97.3 |  |  | 7.9 | 105.2 | 151.9 | 106.5 | 100.7 | 97.9 | top |  |
| 2 | Marksman's Girdle (22232) | 101.4 |  |  |  | 101.4 | 138.7 | 102.7 | 95.3 | 95.5 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 134.5 |  |  |  | 134.5 | 122.5 | 134.8 | 126.7 | 130.7 | top, current | yes |
| 4 | Bloodmail Belt (14614) | 110.3 |  |  | 10.1 | 120.4 | 113.2 | 120.7 | 115.7 | 114.0 | top |  |
| 5 | Clutch of Andros (13956) | 64.0 |  |  |  | 64.0 | 111.9 | 65.3 | 61.5 | 61.6 | top |  |
| 6 | Ban'thok Sash (11662) | 63.4 |  |  |  | 63.4 | 110.8 | 64.7 | 61.5 | 61.0 | top |  |
| 7 | Sash of the Grand Hunt (22207) | 108.6 |  |  |  | 108.6 | 100.6 | 108.8 | 103.1 | 101.3 | top |  |
| 8 | Warpwood Binding (18393) | 107.9 |  |  |  | 107.9 | 94.7 | 108.1 | 102.5 | 102.4 | top, guide |  |
| 9 | Veilpiercer Girdle (280070) | 105.7 |  |  |  | 105.7 | 107.0 | 105.8 | 96.8 | 98.1 | top |  |
| 10 | Scalegut Belt (275617) | 103.7 |  |  |  | 103.7 | 96.3 | 103.9 | 98.9 | 96.6 | top, guide |  |
| 11 | Frostwolf Mail Belt (19088) | 103.1 |  |  |  | 103.1 | 96.7 | 103.5 | 97.5 | 95.9 | top, guide |  |
| 12 | Cord of The Five Thunders (227008) | 94.6 |  |  | 7.9 | 102.5 | 95.6 | 102.9 | 97.4 | 95.9 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 100.6 |  |  |  | 100.6 | 94.2 | 100.8 | 95.9 | 93.1 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 99.8 |  |  |  | 99.8 | 94.1 | 100.0 | 91.4 | 98.6 | top |  |
| 15 | Stormseeker's Girdle (272399) | 99.1 |  |  |  | 99.1 | 98.1 | 99.7 | 93.1 | 90.5 | top |  |
| 16 | Beaststalker's Belt (16680) | 89.4 |  |  | 8.3 | 97.7 | 92.5 | 98.0 | 93.0 | 91.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Belt of the Trickster (22325) | 96.4 |  |  |  | 96.4 | 84.9 | 96.6 | 92.7 | 93.2 | top |  |
| 18 | Foresight Girdle of the Monkey (13387, suffix 621) | 96.5 |  |  |  | 96.5 | 89.0 | 96.6 | 91.4 | 89.2 | top |  |
| 19 | Defiler's Mail Girdle (20195) | 87.0 |  |  | 8.7 | 95.6 | 89.2 | 95.9 | 90.6 | 89.4 | top |  |
| 20 | Nagmara's Whipping Belt (11866) | 91.2 |  |  |  | 91.2 | 95.7 | 91.3 | 83.7 | 83.9 | top |  |
| 21 | Sash of The Five Thunders (227010) | 87.0 |  |  | 7.9 | 94.9 | 92.0 | 95.2 | 89.8 | 87.8 | top |  |
| 22 | Might of the Timbermaw (19044) | 94.8 |  |  |  | 94.8 | 86.2 | 94.9 | 93.2 | 92.9 | top |  |
| 23 | Masterwork Girdle of the Monkey (10269, suffix 621) | 94.4 |  |  |  | 94.4 | 86.9 | 94.5 | 89.6 | 87.6 | top |  |
| 24 | Windseeker's Belt (272410) | 94.3 |  |  |  | 94.3 | 91.9 | 94.5 | 91.5 | 87.6 | top |  |
| 26 | Shadowcraft Belt (16713) | 85.4 |  |  | 8.2 | 93.6 | 86.4 | 93.7 | 91.1 | 91.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Serpentine Sash (13118) | 92.7 |  |  |  | 92.7 | 84.8 | 92.8 | 90.4 | 89.7 | top |  |
| 30 | Defiler's Chain Girdle (20150) | 82.1 |  |  | 8.7 | 90.8 | 83.4 | 90.8 | 87.7 | 85.8 | set partner |  |
| 37 | Cord of Elements (16673) | 75.7 |  |  | 9.1 | 84.8 | 84.8 | 85.2 | 81.4 | 79.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Defiler's Lizardhide Girdle (20171) | 73.7 |  |  | 5.6 | 79.3 | 73.0 | 79.6 | 75.2 | 75.0 | set partner |  |
| 53 | Defiler's Cloth Girdle (20163) | 72.1 |  |  | 5.6 | 77.7 | 70.8 | 78.0 | 74.3 | 73.4 | set partner |  |
| 54 | Defiler's Leather Girdle (20190) | 68.9 |  |  | 8.7 | 77.5 | 70.2 | 77.5 | 75.4 | 74.4 | set partner |  |
| 66 | Wildheart Belt (16716) | 58.6 |  |  | 14.0 | 72.6 | 72.9 | 72.9 | 69.6 | 68.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Belt (16702) | 57.0 |  |  | 9.1 | 66.2 | 66.5 | 66.5 | 64.7 | 64.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Belt (16685) | 54.5 |  |  | 9.1 | 63.6 | 63.5 | 64.1 | 61.7 | 61.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Belt (16696) | 45.1 |  |  | 9.1 | 54.2 | 54.5 | 54.6 | 51.8 | 52.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (30 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 211.5 |  |  |  | 211.5 | 234.7 | 212.8 | 201.3 | 201.0 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 193.0 |  |  |  | 193.0 | 176.8 | 193.4 | 183.9 | 182.3 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 186.5 |  |  |  | 186.5 | 165.6 | 186.8 | 179.8 | 179.2 | top |  |
| 4 | Kilt of The Five Thunders (227005) | 126.4 |  |  | 7.9 | 134.3 | 181.6 | 135.8 | 126.1 | 121.9 | top |  |
| 5 | Outrider's Lizardhide Pants (22741) | 174.7 |  |  |  | 174.7 | 167.9 | 175.3 | 168.5 | 166.0 | top |  |
| 6 | Plaguehound Leggings (18736) | 139.3 |  |  |  | 139.3 | 171.5 | 140.6 | 133.6 | 134.5 | top |  |
| 7 | Leggings of Destruction (18524) | 162.2 |  |  |  | 162.2 | 148.3 | 162.5 | 154.0 | 151.7 | top, guide |  |
| 8 | Beaststalker's Pants (16678) | 152.0 |  |  | 8.3 | 160.3 | 146.8 | 160.7 | 151.7 | 150.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Warstrife Leggings (11821) | 158.6 |  |  |  | 158.6 | 155.5 | 158.9 | 148.5 | 153.4 | top |  |
| 10 | Blademaster Leggings (12963) | 123.3 |  |  |  | 123.3 | 158.4 | 124.7 | 115.8 | 127.4 | top |  |
| 11 | Bloodmail Legguards (14612) | 147.4 |  |  | 10.1 | 157.5 | 150.0 | 157.9 | 150.4 | 147.1 | top |  |
| 12 | Outrider's Mail Leggings (22676) | 156.4 |  |  |  | 156.4 | 150.5 | 157.2 | 148.8 | 145.6 | top |  |
| 13 | Tristam Legguards (12964) | 149.1 |  |  |  | 149.1 | 143.3 | 149.4 | 140.3 | 143.3 | top, guide |  |
| 14 | Savage Gladiator Leggings (11728) | 146.6 |  |  |  | 146.6 | 136.2 | 146.8 | 140.2 | 136.7 | top, unvalued: set not in the sim |  |
| 15 | Legplates of The Five Thunders (227020) | 135.8 |  |  | 7.9 | 143.7 | 141.8 | 144.2 | 136.9 | 132.0 | top |  |
| 16 | Defias Enforcer's Legguards (276746) | 102.9 |  |  |  | 102.9 | 143.2 | 104.1 | 98.9 | 100.5 | top, unvalued: set not in the sim |  |
| 17 | Spearfisher's Waders (287031) | 141.2 |  |  |  | 141.2 | 129.6 | 141.9 | 130.6 | 134.2 | top |  |
| 18 | Leggings of Freedom and Sorrow (270115) | 140.0 |  |  |  | 140.0 | 136.1 | 140.2 | 130.4 | 131.1 | top |  |
| 19 | Silvermoon Leggings (18378) | 138.9 |  |  |  | 138.9 | 135.6 | 139.5 | 131.9 | 127.4 | top |  |
| 20 | Masterwork Legplates of the Monkey (10273, suffix 638) | 137.3 |  |  |  | 137.3 | 127.0 | 137.5 | 130.0 | 126.5 | top |  |
| 21 | Shadowcraft Pants (16709) | 124.6 |  |  | 8.2 | 132.7 | 120.5 | 133.0 | 127.7 | 127.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Mercurial Legguards of the Monkey (10162, suffix 635) | 131.7 |  |  |  | 131.7 | 122.0 | 131.9 | 124.6 | 121.1 | top |  |
| 26 | Magister's Leggings (16687) | 74.6 |  |  | 9.1 | 83.7 | 127.7 | 84.9 | 80.8 | 80.7 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Warbear Woolies (15065) | 127.0 |  |  |  | 127.0 | 115.8 | 127.2 | 124.5 | 123.9 | top |  |
| 35 | Leggings of The Five Thunders (227012) | 111.8 |  |  | 7.9 | 119.7 | 119.9 | 120.1 | 112.0 | 107.5 | set partner |  |
| 53 | Kilt of Elements (16668) | 97.5 |  |  | 9.1 | 106.7 | 107.2 | 107.1 | 100.2 | 96.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Wildheart Kilt (16719) | 90.8 |  |  | 14.0 | 104.8 | 104.4 | 105.1 | 101.6 | 99.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Stormshroud Pants (15057) | 81.4 |  |  | 1.9 | 83.3 | 67.9 | 83.4 | 78.2 | 85.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 107 | Dreadmist Leggings (16699) | 73.7 |  |  | 9.1 | 82.8 | 83.5 | 83.1 | 80.2 | 79.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Skirt (16694) | 65.7 |  |  | 9.1 | 74.9 | 75.8 | 75.2 | 72.2 | 71.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 113.0 |  |  | 10.1 | 123.1 | 166.0 | 124.4 | 117.3 | 115.1 | top |  |
| 2 | Windreaver Greaves (13967) | 109.4 |  |  |  | 109.4 | 146.6 | 110.7 | 102.4 | 101.8 | top |  |
| 3 | Greaves of Withering Despair (22240) | 86.8 |  |  |  | 86.8 | 134.0 | 88.1 | 81.6 | 78.7 | top |  |
| 4 | Defiler's Chain Greaves (20154) | 123.2 |  |  | 8.7 | 131.8 | 123.7 | 132.1 | 125.2 | 122.5 | top, guide | yes |
| 5 | Defiler's Mail Greaves (20199) | 123.2 |  |  | 8.7 | 131.8 | 123.7 | 132.1 | 125.2 | 122.5 | top |  |
| 6 | Drudge Boots (21532) | 127.3 |  |  |  | 127.3 | 117.6 | 127.5 | 123.8 | 122.6 | top, current |  |
| 7 | Ash Covered Boots (18716) | 126.8 |  |  |  | 126.8 | 118.7 | 127.1 | 118.9 | 124.3 | top |  |
| 8 | Beaststalker's Boots (16675) | 117.3 |  |  | 8.3 | 125.6 | 114.4 | 125.8 | 119.0 | 117.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Timmy's Galoshes (13402) | 122.2 |  |  |  | 122.2 | 112.5 | 122.5 | 115.3 | 113.6 | top, guide |  |
| 10 | Octoclaw Chain Boots (280017) | 119.1 |  |  |  | 119.1 | 113.1 | 119.5 | 112.4 | 109.6 | top |  |
| 11 | Swiftdart Battleboots (13284) | 118.1 |  |  |  | 118.1 | 109.0 | 118.5 | 111.5 | 109.8 | top, guide |  |
| 12 | Kayser's Boots of Precision (22231) | 70.2 |  |  |  | 70.2 | 117.9 | 71.6 | 67.6 | 67.4 | top |  |
| 13 | Treads of The Five Thunders (227023) | 105.7 |  |  | 7.9 | 113.6 | 113.0 | 114.2 | 108.2 | 104.6 | top |  |
| 14 | Savage Gladiator Greaves (11731) | 113.1 |  |  |  | 113.1 | 104.5 | 113.3 | 108.0 | 105.5 | top, guide: set not in the sim |  |
| 15 | Slippers of The Five Thunders (227007) | 103.9 |  |  | 7.9 | 111.9 | 111.3 | 112.4 | 105.3 | 101.8 | top |  |
| 16 | Shadowcraft Boots (16711) | 99.7 |  |  | 8.2 | 107.9 | 111.2 | 108.4 | 103.8 | 104.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Defiler's Leather Boots (20186) | 101.9 |  |  | 8.7 | 110.5 | 103.7 | 110.7 | 106.5 | 104.2 | top |  |
| 18 | Boots of Ferocity (22472) | 109.9 |  |  |  | 109.9 | 107.8 | 110.0 | 103.4 | 103.5 | top |  |
| 19 | Defiler's Lizardhide Boots (20167) | 100.3 |  |  | 5.6 | 105.9 | 101.1 | 106.1 | 101.7 | 99.4 | top |  |
| 20 | Fleetfoot Greaves (11627) | 105.7 |  |  |  | 105.7 | 95.6 | 106.0 | 99.5 | 98.5 | top |  |
| 21 | Potent Treads (279906) | 101.3 |  |  |  | 101.3 | 104.6 | 101.6 | 93.9 | 93.9 | top |  |
| 22 | Dawn Treaders (19052) | 104.3 |  |  |  | 104.3 | 96.4 | 104.5 | 101.6 | 100.3 | top |  |
| 23 | Flame Walkers (18047) | 103.2 |  |  |  | 103.2 | 103.3 | 103.4 | 96.8 | 99.2 | top |  |
| 24 | Dunestalker's Boots (20715) | 102.7 |  |  |  | 102.7 | 92.2 | 102.9 | 99.4 | 99.1 | top |  |
| 36 | Greaves of The Five Thunders (227015) | 86.6 |  |  | 7.9 | 94.5 | 95.6 | 94.9 | 88.3 | 85.3 | set partner |  |
| 57 | Defiler's Cloth Boots (20159) | 78.1 |  |  | 5.6 | 83.7 | 83.0 | 84.0 | 80.0 | 76.9 | set partner |  |
| 58 | Boots of Elements (16670) | 74.6 |  |  | 9.1 | 83.7 | 79.1 | 83.9 | 78.0 | 76.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Sandals (16704) | 62.7 |  |  | 9.1 | 71.8 | 72.0 | 72.1 | 70.2 | 68.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Boots (16715) | 54.5 |  |  | 14.0 | 68.5 | 69.2 | 68.6 | 65.5 | 64.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Defias Enforcer's Prowlers (287021) | 62.3 |  |  |  | 62.3 | 61.4 | 62.3 | 61.1 | 58.6 | unvalued: set not in the sim |  |
| 117 | Magister's Boots (16682) | 50.5 |  |  | 9.1 | 59.7 | 60.1 | 60.0 | 57.4 | 57.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Sandals (16691) | 45.7 |  |  | 9.1 | 54.8 | 55.6 | 55.0 | 52.9 | 52.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Stormcloth Boots (10039) | 48.3 |  |  |  | 48.3 | 47.3 | 48.5 | 47.0 | 45.5 | unvalued: set not in the sim |  |

## finger (34 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cutthroat's Signet (272408) | 69.6 |  |  |  | 69.6 | 110.4 | 70.8 | 68.2 | 69.6 | top, current | yes |
| 2 | Don Julio's Band (19325) | 55.5 |  |  |  | 55.5 | 96.9 | 56.5 | 55.6 | 56.9 | top, current | yes |
| 3 | Venomvessel Ring (280015) | 37.6 |  |  |  | 37.6 | 90.9 | 38.7 | 37.3 | 37.2 | top |  |
| 4 | Rune Band of Wizardry (22339) | 39.4 |  |  |  | 39.4 | 86.8 | 40.5 | 39.0 | 38.8 | top |  |
| 5 | Channeler's Ring (272406) | 38.2 |  |  |  | 38.2 | 85.7 | 39.5 | 36.8 | 38.0 | top |  |
| 6 | Tarnished Elven Ring (18500) | 41.0 |  |  |  | 41.0 | 83.7 | 42.1 | 39.8 | 41.4 | top |  |
| 7 | Blackstone Ring (17713) | 34.5 |  |  |  | 34.5 | 81.9 | 35.5 | 34.7 | 34.8 | top |  |
| 8 | Ring of Awareness (272409) | 70.2 |  |  |  | 70.2 | 74.9 | 70.3 | 64.4 | 66.2 | top |  |
| 9 | Drakeclaw Band of Eluding (10795, suffix 1769) | 72.6 |  |  |  | 72.6 | 67.8 | 72.9 | 66.6 | 74.4 | top |  |
| 10 | Ring of Demonic Guile (18314) | 25.3 |  |  |  | 25.3 | 74.2 | 26.7 | 24.2 | 25.6 | top |  |
| 11 | Myrmidon's Signet (2246) | 68.1 |  |  |  | 68.1 | 63.9 | 68.2 | 68.3 | 67.9 | top, guide |  |
| 12 | Band of the Steadfast Hero (22331) | 64.4 |  |  |  | 64.4 | 68.0 | 64.5 | 60.0 | 61.1 | top |  |
| 13 | Ezra's Seal of Authenticity (276396) | 64.3 |  |  |  | 64.3 | 64.0 | 64.4 | 61.6 | 64.5 | top |  |
| 14 | Magus Ring (13283) | 38.8 |  |  |  | 38.8 | 63.2 | 39.5 | 37.8 | 38.4 | top |  |
| 15 | Innervating Band (18701) | 62.6 |  |  |  | 62.6 | 54.9 | 62.8 | 61.4 | 62.4 | top |  |
| 16 | Legionnaire's Band (19510) | 61.5 |  |  |  | 61.5 | 55.2 | 61.7 | 61.4 | 62.1 | top |  |
| 17 | Prismatic Band of Eluding (12017, suffix 1773) | 57.5 |  |  |  | 57.5 | 50.0 | 57.8 | 54.3 | 61.1 | top |  |
| 18 | Naglering (11669) | 52.2 | 3.6 |  |  | 55.8 | 58.6 | 55.8 | 51.2 | 50.9 | top |  |
| 19 | Jungle Ring of Eluding (12016, suffix 1770) | 54.6 |  |  |  | 54.6 | 47.6 | 54.9 | 51.5 | 58.2 | top |  |
| 20 | Magma Forged Band (22255) | 57.0 |  |  |  | 57.0 | 50.4 | 57.2 | 56.5 | 57.4 | top |  |
| 21 | Ring of Demonic Potency (18315) | 52.8 |  |  |  | 52.8 | 56.8 | 52.9 | 47.9 | 49.1 | top |  |
| 22 | Opal Ring of the Defender (11980, suffix 990423) | 49.3 |  |  |  | 49.3 | 51.4 | 49.4 | 46.5 | 46.6 | top |  |
| 22 | Opal Ring of the Monkey (11980, suffix 614) | 55.3 |  |  |  | 55.3 | 49.7 | 55.4 | 54.4 | 54.8 | top |  |
| 23 | Dark Iron Ring of Eluding (11945, suffix 1766) | 51.7 |  |  |  | 51.7 | 45.2 | 52.0 | 48.7 | 55.3 | top |  |
| 24 | Arctic Ring of Eluding (12014, suffix 1766) | 51.7 |  |  |  | 51.7 | 45.2 | 52.0 | 48.7 | 55.3 | top |  |
| 25 | Swamp Ring of Eluding (12015, suffix 1768) | 51.7 |  |  |  | 51.7 | 45.2 | 52.0 | 48.7 | 55.3 | top |  |
| 26 | Band of Flesh (13373) | 54.7 |  |  |  | 54.7 | 52.8 | 54.8 | 54.2 | 52.8 | top |  |
| 27 | Eagle's Head Signet (260217) | 51.2 |  |  |  | 51.2 | 44.4 | 51.5 | 49.4 | 51.7 | top |  |
| 28 | Wrex's Pinky Ring (276734) | 51.1 |  |  |  | 51.1 | 45.4 | 51.2 | 50.2 | 50.7 | top |  |
| 29 | Peridot Circle of the Monkey (11979, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top |  |
| 30 | Vermilion Band of the Monkey (11992, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top |  |
| 31 | Granite Ring of the Monkey (12005, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top |  |
| 47 | Signet of the Soulless Rider (284102) | 21.6 |  |  |  | 21.6 | 45.3 | 22.1 | 22.3 | 22.9 | unvalued: set not in the sim |  |
| 127 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 139.3 |  |  | 139.3 | 139.3 | 139.3 | 139.3 | 139.3 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 55.3 | 47.8 |  |  | 103.1 | 137.1 | 103.4 | 102.2 | 109.5 | top, current |  |
| 3 | Eye of the Beast (13968) | 15.3 | 72.9 |  |  | 88.2 | 82.1 | 88.2 | 88.2 | 89.8 | top |  |
| 4 | Flamebreak Talisman (280071) | 14.6 | 61.3 |  |  | 75.9 | 79.0 | 75.9 | 76.6 | 77.5 | top |  |
| 5 | Golden Banana (270226) | 0.0 | 70.3 |  |  | 70.3 | 70.3 | 70.3 | 70.3 | 70.3 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 62.9 |  |  |  | 62.9 | 57.1 | 63.3 | 58.0 | 69.6 | top, guide: unmodelled use |  |
| 7 | Everlook Delivery Bot (274760) | 0.0 | 69.2 |  |  | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | top |  |
| 8 | Defender's Grip Stabilizer (272440) | 58.4 |  |  |  | 58.4 | 65.8 | 58.6 | 49.2 | 52.8 | top, guide |  |
| 9 | Blackhand's Breadth (13965) | 15.3 | 48.5 |  |  | 63.8 | 57.6 | 63.8 | 63.8 | 65.4 | top |  |
| 10 | Smolderweb's Eye (13213) | 12.0 |  |  |  | 12.0 | 60.0 | 13.0 | 11.8 | 12.3 | top |  |
| 11 | Everlook Pathcarver (274759) | 0.0 | 48.5 |  |  | 48.5 | 48.5 | 48.5 | 48.5 | 49.0 | top |  |
| 12 | Rune of the Guard Captain (19120) | 15.2 |  |  |  | 15.2 | 48.3 | 15.9 | 15.3 | 15.7 | top |  |
| 13 | Weakness Analyzer (272438) | 17.3 | 23.6 |  |  | 40.9 | 40.1 | 41.1 | 40.6 | 40.5 | top |  |
| 14 | Heart of Wyrmthalak (22321) | 11.1 | 27.1 |  |  | 38.3 | 40.7 | 38.3 | 38.8 | 39.5 | top |  |
| 15 | The Lion Horn of Stormwind (14557) | 36.0 |  |  |  | 36.0 | 40.5 | 36.0 | 30.3 | 32.5 | top |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 35.9 |  |  | 35.9 | 35.9 | 35.9 | 35.9 | 35.9 | top |  |
| 17 | Smotts' Compass (4130) | 31.5 |  |  |  | 31.5 | 28.6 | 31.6 | 29.0 | 34.8 | top |  |
| 18 | Mark of Tyranny (13966) | 31.5 |  |  |  | 31.5 | 28.6 | 31.6 | 29.0 | 34.8 | top, guide |  |
| 19 | Frostwolf Insignia Rank 3 (17906) | 31.5 |  |  |  | 31.5 | 28.6 | 31.6 | 29.0 | 34.8 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 4 (17907) | 31.5 |  |  |  | 31.5 | 28.6 | 31.6 | 29.0 | 34.8 | top, unvalued: unmodelled use |  |
| 21 | Frostwolf Insignia Rank 5 (17908) | 31.5 |  |  |  | 31.5 | 28.6 | 31.6 | 29.0 | 34.8 | top, unvalued: unmodelled use |  |
| 22 | Arena Grand Master (19024) | 31.5 |  |  |  | 31.5 | 28.6 | 31.6 | 29.0 | 34.8 | top, unvalued: unmodelled use |  |
| 23 | Darkmoon Card: Heroism (19287) | 0.0 | 33.4 |  |  | 33.4 | 33.4 | 33.4 | 33.4 | 33.4 | top |  |
| 24 | Fingerbreaker Stamp (276743) | 27.0 |  |  |  | 27.0 | 30.4 | 27.0 | 22.7 | 24.4 | top |  |
| 25 | Cannonball Runner (13382) | 6.0 |  |  |  | 6.0 | 30.0 | 6.5 | 5.9 | 6.1 | top, unvalued: unmodelled use |  |
| 26 | Scalding Flamehoof (280074) | 29.7 |  |  |  | 29.7 | 27.7 | 29.8 | 29.4 | 29.9 | top |  |
| 28 | Defiler's Talisman (20072) | 25.6 |  |  |  | 25.6 | 25.6 | 25.6 | 25.7 | 24.8 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 21.3 |  |  |  | 21.3 | 21.4 | 21.3 | 21.4 | 20.6 | unvalued: unmodelled use |  |
| 40 | Hyper-Radiant Flame Reflector (18638) | 15.4 |  |  |  | 15.4 | 18.8 | 15.4 | 16.1 | 17.1 | unvalued: unmodelled use |  |
| 51 | Vigilance Charm (18370) | 10.5 |  |  |  | 10.5 | 9.9 | 10.5 | 11.1 | 11.2 | guide |  |
| 60 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 1.9 | 1.1 | 1.1 | 1.5 | unvalued: unmodelled use |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.3 | unvalued: unmodelled use |  |
| 66 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (34 of 583 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 736.6 |  |  | 736.6 | 736.6 | 736.6 | 736.6 | 736.6 | top, current |  |
| 2 | Greenhammer (279261) | 60.8 |  | 177.2 |  | 238.0 | 281.9 | 239.1 | 237.2 | 237.6 | top, guide |  |
| 3 | Ironfoe (11684) | 0.0 | 105.3 | 151.3 |  | 256.6 | 256.6 | 256.6 | 256.6 | 256.6 | top, guide |  |
| 4 | Bagh Nakh (250618) | 48.3 |  | 159.2 |  | 207.5 | 200.8 | 207.6 | 206.4 | 207.5 | top |  |
| 5 | Darkspear Skirmisher's Bludgeon (272091) | 33.1 |  | 165.1 |  | 198.2 | 197.9 | 198.2 | 198.5 | 197.6 | top |  |
| 6 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 78.7 |  | 117.6 |  | 196.3 | 193.9 | 197.0 | 194.7 | 194.4 | top |  |
| 7 | Mass of McGowan (13006) | 31.9 |  | 161.3 |  | 193.1 | 192.6 | 193.1 | 193.8 | 193.1 | top |  |
| 8 | Axe of the Deep Woods (811) | 0.0 | 28.3 | 152.3 |  | 180.6 | 180.6 | 180.6 | 180.6 | 180.6 | top |  |
| 9 | Frostbite (19103) | 15.8 |  | 160.2 |  | 176.0 | 175.1 | 176.0 | 176.9 | 177.1 | top |  |
| 10 | Willey's Back Scratcher (22404) | 33.3 |  | 142.9 |  | 176.3 | 175.9 | 176.3 | 176.7 | 175.9 | top |  |
| 11 | Cinderedge Crescent (280029) | 35.8 |  | 139.4 |  | 175.1 | 171.7 | 175.1 | 175.5 | 175.7 | top |  |
| 12 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 72.7 |  | 101.2 |  | 173.8 | 171.6 | 174.5 | 172.4 | 172.1 | top |  |
| 13 | Mastersmith's Hammer (18048) | 98.6 |  | 30.8 |  | 129.4 | 174.4 | 131.0 | 128.0 | 127.2 | top |  |
| 14 | Hurley's Tankard (18044) | 40.4 |  | 133.8 |  | 174.2 | 171.8 | 174.2 | 173.8 | 173.5 | top |  |
| 15 | Ripsaw (9478) | 4.8 | 72.6 | 96.2 |  | 173.6 | 173.3 | 173.6 | 173.9 | 173.9 | top |  |
| 16 | Bloody Claws of Attack (280068) | 11.5 |  | 161.3 |  | 172.8 | 169.5 | 172.8 | 173.0 | 173.8 | top |  |
| 17 | Tooth of Eranikus (10837) | 18.3 |  | 107.4 |  | 125.7 | 173.3 | 126.7 | 125.8 | 126.3 | top |  |
| 18 | Cold Forged Hammer (20648) | 22.5 |  | 148.4 |  | 170.9 | 171.7 | 171.3 | 170.2 | 170.7 | top |  |
| 19 | Warlord's Axe of the Sorcerer (15238, suffix 990629) | 72.7 |  | 95.9 |  | 168.6 | 166.4 | 169.2 | 167.2 | 166.8 | top |  |
| 20 | Bloodfist (11744) | 18.6 | 54.3 | 95.0 |  | 167.9 | 167.6 | 167.9 | 168.2 | 167.9 | top |  |
| 21 | Well Balanced Axe (18347) | 51.1 |  | 116.7 |  | 167.8 | 162.1 | 167.9 | 166.9 | 167.5 | top |  |
| 22 | Corpse Harvester of the Sorcerer (15237, suffix 990621) | 66.7 |  | 100.1 |  | 166.8 | 164.7 | 167.4 | 165.4 | 165.2 | top |  |
| 23 | Lightcrest Hammer (276419) | 0.0 | 43.7 | 123.6 |  | 167.3 | 167.3 | 167.3 | 167.3 | 167.3 | top |  |
| 33 | Hand of Edward the Odd (2243) | 103.5 | 1.5 | 50.4 |  | 155.4 | 152.2 | 156.5 | 153.0 | 153.5 | guide |  |
| 41 | Demonfork (12621) | 0.0 |  | 147.9 |  | 147.9 | 147.9 | 147.9 | 147.9 | 147.9 | unvalued: unmodelled chance on hit |  |
| 65 | Masterwork Stormhammer (12794) | 0.0 | 6.4 | 113.9 |  | 120.4 | 120.4 | 120.4 | 120.4 | 120.4 | guide |  |
| 69 | Serenity (12781) | 0.0 |  | 115.6 |  | 115.6 | 115.6 | 115.6 | 115.6 | 115.6 | unvalued: unmodelled chance on hit |  |
| 74 | Hurd Smasher (13198) | 0.0 |  | 113.0 |  | 113.0 | 113.0 | 113.0 | 113.0 | 113.0 | unvalued: unmodelled chance on hit |  |
| 76 | Fist of Stone (17733) | 24.0 |  | 87.9 |  | 111.8 | 112.1 | 111.8 | 111.9 | 111.2 | unvalued: unmodelled chance on hit |  |
| 86 | Fist of the Damned (10804) | 9.0 |  | 92.2 |  | 101.1 | 102.3 | 101.2 | 99.7 | 100.3 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17943) | 5.6 |  | 88.3 |  | 93.8 | 93.8 | 93.8 | 93.1 | 92.5 | unvalued: unmodelled chance on hit |  |
| 134 | Keris of Zul'Serak (12582) | 0.0 | 4.6 | 25.3 |  | 29.9 | 29.9 | 29.9 | 29.9 | 29.9 | guide |  |
| 145 | Enchanted Azsharite Felbane Dagger (10697) | 8.7 |  | 1.6 |  | 10.3 | 9.8 | 10.3 | 10.7 | 10.8 | unvalued: unmodelled use |  |
| 153 | Julie's Dagger (6660) | 0.0 |  | 5.7 |  | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | unvalued: unmodelled chance on hit |  |

## offhand (43 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 411.0 |  |  |  | 411.0 | 398.9 | 411.0 | 367.3 | 331.7 | top, top shield, current |  |
| 2 | Observer's Shield (18485) | 343.5 |  |  |  | 343.5 | 386.6 | 344.7 | 305.4 | 275.7 | top, top shield |  |
| 3 | Draconian Deflector (12602) | 375.0 |  |  |  | 375.0 | 377.2 | 375.1 | 330.4 | 301.6 | top, top shield |  |
| 4 | The Immovable Object (19321) | 362.6 |  |  |  | 362.6 | 356.2 | 362.6 | 324.3 | 289.3 | top, top shield |  |
| 5 | Blackskull Shield (1169) | 331.2 |  |  |  | 331.2 | 358.0 | 331.5 | 296.6 | 275.4 | top, top shield |  |
| 6 | Antique Bulwark (281637) | 349.0 |  |  |  | 349.0 | 349.0 | 349.1 | 308.2 | 280.4 | top, top shield |  |
| 7 | Sacred Protector (16998) | 348.2 |  |  |  | 348.2 | 343.3 | 348.3 | 310.2 | 278.7 | top, top shield |  |
| 8 | Darrowshire Strongguard (14002) | 347.8 |  |  |  | 347.8 | 345.7 | 347.9 | 306.4 | 276.0 | top, top shield |  |
| 9 | Crest of Supremacy (10835) | 346.0 |  |  |  | 346.0 | 341.0 | 346.3 | 307.8 | 281.7 | top, top shield |  |
| 10 | Skullflame Shield (1168) | 331.2 | 13.1 |  |  | 344.3 | 340.9 | 344.3 | 304.8 | 272.5 | top, top shield, guide |  |
| 11 | Raptorscale Bulwark (280014) | 341.7 |  |  |  | 341.7 | 334.6 | 341.8 | 303.5 | 275.8 | top, top shield |  |
| 12 | Draconian Aegis of the Legion (22336) | 340.5 |  |  |  | 340.5 | 334.7 | 340.6 | 302.3 | 270.2 | top |  |
| 13 | Rattlecage Buckler (14528) | 338.9 |  |  |  | 338.9 | 333.8 | 339.2 | 300.6 | 269.9 | top |  |
| 14 | Triumphant Shield of the Defender (15687, suffix 990423) | 332.4 |  |  |  | 332.4 | 329.8 | 332.5 | 294.9 | 266.2 | top |  |
| 14 | Triumphant Shield of the Monkey (15687, suffix 614) | 338.4 |  |  |  | 338.4 | 328.1 | 338.5 | 302.8 | 274.4 | top |  |
| 15 | Masterwork Shield of the Defender (10271, suffix 990423) | 332.4 |  |  |  | 332.4 | 329.8 | 332.5 | 294.9 | 266.2 | top |  |
| 15 | Masterwork Shield of the Monkey (10271, suffix 612) | 336.3 |  |  |  | 336.3 | 325.9 | 336.4 | 300.7 | 272.3 | top |  |
| 16 | Hyperion Shield of the Defender (10367, suffix 990423) | 332.4 |  |  |  | 332.4 | 329.8 | 332.5 | 294.9 | 266.2 | top |  |
| 16 | Hyperion Shield of the Monkey (10367, suffix 612) | 336.3 |  |  |  | 336.3 | 325.9 | 336.4 | 300.7 | 272.3 | top |  |
| 17 | Exalted Shield of the Defender (14982, suffix 990423) | 332.4 |  |  |  | 332.4 | 329.8 | 332.5 | 294.9 | 266.2 | top |  |
| 17 | Exalted Shield of the Monkey (14982, suffix 612) | 336.3 |  |  |  | 336.3 | 325.9 | 336.4 | 300.7 | 272.3 | top |  |
| 18 | Dreadguard's Protector (18756) | 333.2 |  |  |  | 333.2 | 327.2 | 333.2 | 297.0 | 265.8 | top |  |
| 19 | Mercurial Guard of the Defender (10158, suffix 990423) | 328.2 |  |  |  | 328.2 | 325.6 | 328.2 | 291.1 | 262.8 | top |  |
| 19 | Mercurial Guard of the Monkey (10158, suffix 612) | 332.0 |  |  |  | 332.0 | 321.8 | 332.1 | 296.9 | 269.0 | top |  |
| 20 | Intricately Runed Shield (18696) | 331.0 |  |  |  | 331.0 | 324.8 | 331.1 | 295.5 | 263.4 | top |  |
| 21 | Avalanchion's Stony Hide (18673) | 331.0 |  |  |  | 331.0 | 325.7 | 331.0 | 295.9 | 264.4 | top |  |
| 22 | A Bigger Shield (260210) | 329.4 |  |  |  | 329.4 | 323.6 | 329.5 | 291.9 | 265.1 | top |  |
| 89 | Skull of Burning Shadows (13524) | 20.6 |  |  |  | 20.6 | 70.4 | 21.6 | 20.7 | 21.7 | top held |  |
| 90 | Tome of Knowledge (13385) | 58.7 |  |  |  | 58.7 | 54.1 | 58.9 | 58.0 | 58.8 | top held |  |
| 91 | Cloud Stone (17737) | 19.6 |  |  |  | 19.6 | 58.0 | 20.6 | 18.9 | 19.7 | top held |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 55.3 |  |  |  | 55.3 | 49.7 | 55.4 | 54.4 | 54.8 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 55.3 |  |  |  | 55.3 | 49.7 | 55.4 | 54.4 | 54.8 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 55.3 |  |  |  | 55.3 | 49.7 | 55.4 | 54.4 | 54.8 | top held |  |
| 95 | Tome of the Darkspear Prophecy (272087) | 52.7 |  |  |  | 52.7 | 52.4 | 52.9 | 52.2 | 51.3 | top held |  |
| 96 | Scepter of Interminable Focus (22329) | 32.1 |  |  |  | 32.1 | 50.4 | 32.8 | 31.4 | 34.0 | top held |  |
| 97 | Elegant Scepter of the Monkey (15940, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top held |  |
| 98 | Bonecaster's Star of the Monkey (15986, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top held |  |
| 99 | Astral Orb of the Monkey (15987, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top held |  |
| 100 | Resplendent Orb of the Monkey (15988, suffix 611) | 50.3 |  |  |  | 50.3 | 45.2 | 50.4 | 49.5 | 49.9 | top held |  |
| 101 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 45.3 |  |  |  | 45.3 | 40.6 | 45.4 | 44.5 | 44.9 | top held |  |
| 117 | Book of the Dead (13353) | 36.8 |  |  |  | 36.8 | 37.4 | 37.1 | 35.8 | 36.4 | unvalued: unmodelled use |  |
| 133 | Furbolg Medicine Pouch (16768) | 21.3 |  |  |  | 21.3 | 21.4 | 21.3 | 21.4 | 20.6 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -35.6 |  |  |  | -35.6 | -26.9 | -35.7 | -34.7 | -35.6 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

