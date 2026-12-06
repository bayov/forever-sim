# Shortlist: shaman_warden_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `98be19e414828c96c574`, in 11m10s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.0% (above 8% hit), Defense 309.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 309.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 66.9648, Parry 40.3754, Dodge 36.9587, Crit 19.2743, Hit 18.6630, Block 10.0150
- below 8% hit: Expertise 58.2908, Hit 47.5193, Parry 40.2118, Dodge 36.2250, Crit 19.2509, Block 10.3404
- above 8% hit: Expertise 67.0297, Parry 39.7141, Dodge 36.7035, Crit 19.3330, Hit 18.0765, Block 10.0150
- below 440 Defense: Expertise 67.6730, Parry 30.1608, Dodge 26.0481, Crit 18.7324, Hit 17.2890, Block -4.8618
- above 440 Defense: Expertise 67.5637, Parry 25.6800, Dodge 21.6797, Crit 19.9808, Hit 17.0031, Block 3.3918

## head (32 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 130.6 |  |  |  | 130.6 | 188.3 | 129.4 | 113.7 | 114.8 | top |  |
| 2 | Black Dragonscale Helm (252605) | 183.1 |  |  |  | 183.1 | 181.4 | 182.8 | 154.9 | 163.2 | top |  |
| 3 | Outlaw's Collar (279253) | 182.8 |  |  |  | 182.8 | 183.0 | 182.9 | 161.7 | 176.2 | top | yes |
| 4 | Helm of Narv (2245) | 178.0 |  |  |  | 178.0 | 177.8 | 178.0 | 158.4 | 171.9 | top, guide |  |
| 5 | Beaststalker's Cap (16677) | 166.6 |  |  | 6.6 | 173.1 | 172.7 | 173.0 | 149.5 | 160.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Dinofrill Casque (280019) | 168.0 |  |  |  | 168.0 | 168.1 | 168.0 | 147.6 | 160.1 | top, guide |  |
| 7 | Backwood Helm (18421) | 167.0 |  |  |  | 167.0 | 166.6 | 167.0 | 143.1 | 153.5 | top, guide |  |
| 8 | Face of The Five Thunders (227021) | 149.4 |  |  | 8.2 | 157.6 | 155.3 | 157.4 | 152.4 | 160.6 | top, current |  |
| 9 | Coif of The Five Thunders (227002) | 150.5 |  |  | 8.2 | 158.7 | 154.3 | 158.3 | 149.2 | 156.6 | top |  |
| 10 | Shapeshifter's Helm (270117) | 151.2 |  |  |  | 151.2 | 150.6 | 151.0 | 117.8 | 121.1 | top |  |
| 11 | Warbear Helm (252485) | 149.9 |  |  |  | 149.9 | 149.4 | 149.9 | 137.7 | 150.0 | top |  |
| 12 | Skyfury Helm (20134) | 144.8 |  |  |  | 144.8 | 143.6 | 144.8 | 139.7 | 149.0 | top |  |
| 13 | Tattered Leather Hood (18698) | 119.3 |  |  |  | 119.3 | 148.3 | 118.7 | 108.2 | 116.8 | top |  |
| 14 | Defias Enforcer's Mask (287019) | 136.6 |  |  |  | 136.6 | 127.5 | 136.7 | 137.6 | 143.3 | top, unvalued: set not in the sim |  |
| 15 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 142.6 |  |  |  | 142.6 | 142.7 | 142.6 | 120.9 | 131.1 | top |  |
| 16 | Crown of The Five Thunders (227013) | 131.7 |  |  | 8.2 | 139.9 | 138.4 | 139.7 | 133.7 | 141.2 | top |  |
| 17 | Blue Dragonscale Helm (252604) | 114.5 |  |  |  | 114.5 | 140.8 | 113.6 | 106.1 | 108.1 | top |  |
| 18 | Shadowcraft Cap (16707) | 134.5 |  |  | 6.2 | 140.6 | 140.6 | 140.6 | 120.6 | 130.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Savage Gladiator Helm (11729) | 139.2 |  |  |  | 139.2 | 139.0 | 139.2 | 125.3 | 136.0 | top, guide: set not in the sim |  |
| 20 | Masterwork Circlet of Agility (10272, suffix 370) | 137.0 |  |  |  | 137.0 | 137.0 | 137.0 | 104.9 | 112.4 | top |  |
| 20 | Masterwork Circlet of the Monkey (10272, suffix 635) | 136.7 |  |  |  | 136.7 | 136.8 | 136.7 | 115.9 | 125.7 | top |  |
| 21 | Mercurial Circlet of the Monkey (10160, suffix 635) | 136.1 |  |  |  | 136.1 | 136.2 | 136.1 | 115.4 | 125.1 | top |  |
| 22 | Magnificent Helmet of the Monkey (15670, suffix 635) | 135.5 |  |  |  | 135.5 | 135.6 | 135.5 | 114.9 | 124.6 | top |  |
| 23 | Crown of Tyranny (13359) | 128.4 |  |  |  | 128.4 | 127.7 | 128.5 | 125.7 | 135.2 | top |  |
| 25 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 129.6 |  |  |  | 129.6 | 129.7 | 129.6 | 109.9 | 119.2 | top |  |
| 30 | Coif of Elements (16667) | 117.2 |  |  | 8.1 | 125.3 | 123.2 | 125.0 | 119.9 | 125.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 72 | Dreadmist Mask (16698) | 81.8 |  |  | 8.1 | 89.9 | 88.1 | 89.6 | 88.6 | 93.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Cowl (16720) | 77.5 |  |  | 12.5 | 90.0 | 88.7 | 89.8 | 87.3 | 91.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Crown (16686) | 75.7 |  |  | 8.1 | 83.8 | 81.8 | 83.5 | 82.2 | 85.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Crown (16693) | 72.9 |  |  | 8.1 | 81.0 | 79.6 | 80.7 | 79.5 | 83.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Cowl (20408) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | 8.4 | 8.9 | unvalued: set not in the sim |  |
| 162 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 67.6 |  |  |  | 67.6 | 105.1 | 66.8 | 56.5 | 55.5 | top |  |
| 2 | Talisman of Evasion (13177) | 93.7 |  |  |  | 93.7 | 92.9 | 93.3 | 62.7 | 56.4 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 93.0 |  |  |  | 93.0 | 92.7 | 92.9 | 76.2 | 82.7 | top, current | yes |
| 4 | Evil Eye Pendant (18381) | 85.5 |  |  |  | 85.5 | 85.4 | 85.3 | 56.6 | 55.4 | top, guide |  |
| 5 | Star of Mystaria (12103) | 46.4 |  |  |  | 46.4 | 83.6 | 45.5 | 44.8 | 46.2 | top |  |
| 6 | Pendant of Celerity (22340) | 52.7 |  |  |  | 52.7 | 81.5 | 52.1 | 41.7 | 43.4 | top |  |
| 7 | Nacreous Shell Necklace (22403) | 50.5 |  |  |  | 50.5 | 78.4 | 49.8 | 49.4 | 50.8 | top |  |
| 8 | Everstaring Abomination Eye (284097) | 43.8 |  |  |  | 43.8 | 72.8 | 43.2 | 43.5 | 46.3 | top |  |
| 9 | Beads of Ogre Might (22150) | 42.4 |  |  |  | 42.4 | 70.9 | 41.8 | 42.2 | 43.8 | top |  |
| 10 | Verek's Collar (11755) | 70.6 |  |  |  | 70.6 | 69.7 | 70.3 | 54.5 | 50.2 | top, guide |  |
| 11 | Scout's Medallion (19534) | 69.7 |  |  |  | 69.7 | 69.8 | 69.7 | 56.3 | 61.6 | top |  |
| 12 | Prismatic Pendant of Eluding (12048, suffix 1772) | 67.6 |  |  |  | 67.6 | 66.8 | 67.3 | 48.0 | 45.4 | top |  |
| 12 | Prismatic Pendant of the Monkey (12048, suffix 612) | 56.1 |  |  |  | 56.1 | 56.2 | 56.1 | 46.5 | 51.1 | top |  |
| 13 | Jungle Necklace of Eluding (12046, suffix 1769) | 64.2 |  |  |  | 64.2 | 63.4 | 63.9 | 45.6 | 42.8 | top |  |
| 13 | Jungle Necklace of the Monkey (12046, suffix 609) | 50.9 |  |  |  | 50.9 | 50.9 | 50.9 | 42.1 | 46.2 | top |  |
| 14 | Medallion of Grand Marshal Morris (13091) | 62.3 |  |  |  | 62.3 | 62.3 | 62.2 | 42.4 | 38.1 | top |  |
| 15 | Artifact Seeker's Pendant (277202) | 62.1 |  |  |  | 62.1 | 61.8 | 62.1 | 56.2 | 61.4 | top |  |
| 16 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 60.8 |  |  |  | 60.8 | 60.0 | 60.5 | 43.1 | 40.1 | top |  |
| 17 | Swamp Pendant of Eluding (12045, suffix 1767) | 60.8 |  |  |  | 60.8 | 60.0 | 60.5 | 43.1 | 40.1 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1764) | 57.4 |  |  |  | 57.4 | 56.6 | 57.1 | 40.7 | 37.5 | top |  |
| 19 | Scout's Medallion (19535) | 55.8 |  |  |  | 55.8 | 55.9 | 55.8 | 45.0 | 49.3 | top |  |
| 20 | Woven Ivy Necklace (19159) | 55.1 |  |  |  | 55.1 | 55.0 | 55.1 | 47.7 | 52.1 | top |  |
| 21 | Lady Maye's Pendant (14558) | 52.2 |  |  |  | 52.2 | 50.7 | 52.0 | 52.3 | 55.0 | top |  |
| 23 | Sunprism Pendant (20649) | 53.9 |  |  |  | 53.9 | 54.0 | 53.9 | 43.1 | 47.1 | top |  |
| 24 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 54.0 |  |  |  | 54.0 | 53.2 | 53.7 | 38.2 | 34.9 | top |  |
| 25 | Vermilion Necklace of Eluding (12027, suffix 1760) | 54.0 |  |  |  | 54.0 | 53.2 | 53.7 | 38.2 | 34.9 | top |  |
| 25 | Vermilion Necklace of the Monkey (12027, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top |  |
| 26 | Obsidian Pendant of Eluding (12035, suffix 1760) | 54.0 |  |  |  | 54.0 | 53.2 | 53.7 | 38.2 | 34.9 | top |  |
| 27 | Granite Necklace of Eluding (12036, suffix 1760) | 54.0 |  |  |  | 54.0 | 53.2 | 53.7 | 38.2 | 34.9 | top |  |
| 27 | Granite Necklace of the Monkey (12036, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top |  |
| 32 | Emberfury Talisman (12929) | 46.3 |  |  |  | 46.3 | 45.9 | 46.2 | 46.7 | 49.4 | top |  |
| 33 | Conqueror's Medallion (12059) | 48.0 |  |  |  | 48.0 | 47.7 | 48.0 | 44.6 | 48.6 | top |  |
| 34 | Orb of the Darkmoon (19426) | 45.0 |  |  |  | 45.0 | 43.6 | 44.7 | 45.5 | 48.0 | top |  |
| 57 | Mark of Fordring (15411) | 30.8 |  |  |  | 30.8 | 30.3 | 30.8 | 30.8 | 32.2 | current |  |
| 76 | Lei of Lilies (1315) | 20.7 |  |  |  | 20.7 | 20.8 | 20.7 | 21.2 | 23.7 | unvalued: unmodelled use |  |

## shoulder (36 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 181.2 |  |  |  | 181.2 | 181.2 | 181.2 | 149.9 | 161.5 | top, guide |  |
| 2 | Defiler's Chain Pauldrons (20158) | 168.9 |  |  | 8.9 | 177.8 | 177.2 | 177.7 | 153.8 | 164.5 | top, guide | yes |
| 3 | Spaulders of The Five Thunders (227019) | 162.0 |  |  | 8.2 | 170.1 | 160.1 | 170.0 | 166.5 | 171.4 | top, current |  |
| 4 | Darkspear Pauldrons (272105) | 156.2 |  |  |  | 156.2 | 156.2 | 156.2 | 128.0 | 138.5 | top |  |
| 5 | Defiler's Mail Pauldrons (20203) | 146.6 |  |  | 8.9 | 155.5 | 154.5 | 155.4 | 141.0 | 150.2 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 145.7 |  |  | 8.9 | 154.6 | 154.2 | 154.6 | 134.7 | 144.3 | top |  |
| 7 | Pauldrons of The Five Thunders (227003) | 116.8 |  |  | 8.2 | 125.0 | 152.1 | 124.2 | 118.5 | 122.9 | top |  |
| 8 | Defiler's Lizardhide Shoulders (20175) | 139.1 |  |  | 5.1 | 144.2 | 143.2 | 144.1 | 129.6 | 138.2 | top |  |
| 9 | Spaulders of Containment (287022) | 140.2 |  |  |  | 140.2 | 131.2 | 140.3 | 138.5 | 143.9 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 139.2 |  |  |  | 139.2 | 138.9 | 139.1 | 113.6 | 122.1 | top |  |
| 11 | Bone Golem Shoulders (18686) | 137.1 |  |  |  | 137.1 | 136.6 | 137.0 | 114.0 | 122.1 | top, guide |  |
| 12 | Shadowcraft Spaulders (16708) | 114.8 |  |  | 6.2 | 120.9 | 126.8 | 120.8 | 98.0 | 105.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Savage Gladiator Shoulders (277117) | 98.0 |  |  |  | 98.0 | 126.5 | 97.4 | 93.9 | 99.5 | top, unvalued: set not in the sim |  |
| 14 | Beaststalker's Mantle (16679) | 118.8 |  |  | 6.6 | 125.4 | 125.2 | 125.3 | 110.9 | 119.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Demondash Spaulders (18320) | 121.9 |  |  |  | 121.9 | 121.6 | 121.8 | 105.3 | 113.5 | top |  |
| 16 | Death's Clutch (14503) | 105.0 |  |  |  | 105.0 | 121.6 | 104.6 | 93.3 | 98.8 | top |  |
| 17 | Golem Fitted Pauldrons (22212) | 121.1 |  |  |  | 121.1 | 120.9 | 121.1 | 105.2 | 113.7 | top |  |
| 18 | Truestrike Shoulders (12927) | 77.0 |  |  |  | 77.0 | 119.9 | 76.1 | 74.0 | 77.0 | top |  |
| 19 | Darkspear Shoulderguards (272958) | 118.1 |  |  |  | 118.1 | 115.8 | 117.7 | 112.1 | 117.5 | top |  |
| 20 | Wyrmtongue Shoulders (13358) | 117.1 |  |  |  | 117.1 | 117.2 | 117.1 | 93.4 | 101.3 | top |  |
| 22 | Spaulders of the Unseen (13116) | 112.2 |  |  |  | 112.2 | 112.1 | 112.2 | 89.1 | 96.1 | top |  |
| 23 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 110.6 |  |  |  | 110.6 | 110.6 | 110.6 | 93.5 | 101.2 | top |  |
| 24 | Triumphant Shoulder Pads of the Monkey (15686, suffix 621) | 110.6 |  |  |  | 110.6 | 110.6 | 110.6 | 93.5 | 101.2 | top |  |
| 28 | Golden Mantle of the Dawn (19058) | 107.1 |  |  |  | 107.1 | 106.7 | 107.1 | 96.6 | 104.9 | top |  |
| 29 | Crystalline Pauldrons (279904) | 102.9 |  |  |  | 102.9 | 101.9 | 102.8 | 99.0 | 106.0 | top |  |
| 31 | Pauldrons of Elements (16669) | 96.2 |  |  | 8.1 | 104.3 | 102.3 | 104.2 | 98.2 | 104.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 33 | Eternity Pauldrons (279255) | 101.0 |  |  |  | 101.0 | 100.5 | 100.9 | 96.4 | 103.6 | top |  |
| 34 | Defiler's Epaulets (20176) | 95.4 |  |  | 5.1 | 100.4 | 99.0 | 100.2 | 97.1 | 103.1 | top |  |
| 35 | Stormshroud Shoulders (15058) | 97.9 |  |  | 3.5 | 101.5 | 100.7 | 101.3 | 88.7 | 89.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 37 | Mantle of The Five Thunders (227011) | 90.9 |  |  | 8.2 | 99.1 | 98.1 | 98.9 | 93.9 | 99.0 | set partner |  |
| 67 | Wildheart Spaulders (16718) | 66.1 |  |  | 12.5 | 78.7 | 77.4 | 78.4 | 76.1 | 79.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Mantle (16701) | 64.9 |  |  | 8.1 | 73.0 | 71.7 | 72.8 | 72.4 | 76.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Defias Enforcer's Shoulderpads (276741) | 63.9 |  |  |  | 63.9 | 63.5 | 63.9 | 63.4 | 68.0 | unvalued: set not in the sim |  |
| 93 | Magister's Mantle (16689) | 54.8 |  |  | 8.1 | 62.9 | 61.4 | 62.6 | 61.3 | 63.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Mantle (16695) | 47.2 |  |  | 8.1 | 55.3 | 54.2 | 55.1 | 53.4 | 55.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 8.9 |  |  |  | 8.9 | 8.8 | 8.9 | 7.7 | 8.1 | unvalued: set not in the sim |  |

## back (32 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 117.1 |  |  |  | 117.1 | 116.4 | 116.8 | 89.7 | 90.9 | top, current | yes |
| 2 | Stalwart Cloak (272415) | 64.1 |  |  |  | 64.1 | 93.0 | 63.5 | 61.7 | 65.6 | top |  |
| 3 | Howler's Furs (272414) | 53.0 |  |  |  | 53.0 | 81.4 | 52.5 | 52.2 | 54.3 | top |  |
| 4 | Arcanoweave Cloak (272411) | 51.8 |  |  |  | 51.8 | 79.2 | 51.0 | 49.1 | 49.1 | top, current |  |
| 5 | Shadow Prowler's Cloak (22269) | 78.1 |  |  |  | 78.1 | 78.2 | 78.1 | 62.8 | 68.4 | top |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 74.5 |  |  |  | 74.5 | 74.3 | 74.5 | 66.7 | 72.5 | top, guide |  |
| 7 | Redoubt Cloak (18495) | 69.4 |  |  |  | 69.4 | 69.4 | 69.3 | 55.6 | 55.3 | top, guide |  |
| 8 | Predator's Shroud (287044) | 68.3 |  |  |  | 68.3 | 68.1 | 68.2 | 60.4 | 65.9 | top |  |
| 9 | Cape of the Black Baron (13340) | 66.7 |  |  |  | 66.7 | 66.4 | 66.7 | 51.9 | 55.3 | top |  |
| 10 | The Emperor's New Cape (11930) | 63.7 |  |  |  | 63.7 | 63.8 | 63.7 | 56.7 | 62.4 | top, guide |  |
| 11 | Cloak of the Tidemistress (276737) | 48.5 |  |  |  | 48.5 | 63.0 | 48.2 | 47.2 | 50.8 | top |  |
| 12 | Windserpent Scaled Cloak (284866) | 48.4 |  |  |  | 48.4 | 62.8 | 48.1 | 37.4 | 39.5 | top |  |
| 13 | Blisterbane Wrap (12552) | 62.6 |  |  |  | 62.6 | 62.6 | 62.6 | 47.7 | 51.7 | top |  |
| 14 | Fel Cape (279269) | 56.9 |  |  |  | 56.9 | 56.9 | 56.9 | 56.9 | 62.3 | top |  |
| 15 | Cloak of Flames (3475) | 31.9 |  |  |  | 31.9 | 60.8 | 31.3 | 30.0 | 29.6 | top |  |
| 16 | Deathguard's Cloak (20068) | 60.3 |  |  |  | 60.3 | 59.7 | 60.3 | 56.4 | 60.5 | top |  |
| 17 | Blackveil Cape (11626) | 59.7 |  |  |  | 59.7 | 59.5 | 59.7 | 45.8 | 49.0 | top |  |
| 18 | Master's Cloak of the Monkey (10249, suffix 611) | 58.7 |  |  |  | 58.7 | 58.8 | 58.7 | 49.3 | 53.9 | top |  |
| 19 | Masterwork Cape of the Monkey (10267, suffix 611) | 58.7 |  |  |  | 58.7 | 58.8 | 58.7 | 49.3 | 53.9 | top |  |
| 20 | Supreme Cape of the Monkey (15437, suffix 611) | 58.7 |  |  |  | 58.7 | 58.8 | 58.7 | 49.3 | 53.9 | top |  |
| 21 | Cloak of Earth and Sky (279270) | 54.5 |  |  |  | 54.5 | 53.6 | 54.4 | 54.5 | 58.6 | top |  |
| 22 | Chromatic Cloak (18509) | 55.0 |  |  |  | 55.0 | 55.1 | 55.0 | 55.1 | 58.3 | top |  |
| 23 | Dark Phantom Cape (13122) | 57.8 |  |  |  | 57.8 | 57.8 | 57.7 | 42.4 | 45.7 | top |  |
| 24 | Cloak of Warding (18413) | 57.3 |  |  |  | 57.3 | 57.2 | 57.2 | 42.9 | 41.4 | top |  |
| 25 | Adventurer's Cape of Agility (10258, suffix 267) | 57.0 |  |  |  | 57.0 | 57.0 | 56.9 | 41.8 | 45.1 | top |  |
| 25 | Adventurer's Cape of the Monkey (10258, suffix 609) | 56.8 |  |  |  | 56.8 | 56.9 | 56.8 | 47.3 | 51.7 | top |  |
| 26 | Mighty Cloak of Agility (10148, suffix 267) | 56.8 |  |  |  | 56.8 | 56.8 | 56.8 | 41.7 | 44.9 | top |  |
| 27 | Mercurial Cloak of Agility (10159, suffix 267) | 56.8 |  |  |  | 56.8 | 56.8 | 56.8 | 41.7 | 44.9 | top |  |
| 40 | Phantasmal Cloak (18689) | 49.5 |  |  |  | 49.5 | 49.1 | 49.5 | 49.1 | 52.9 | top |  |
| 44 | Hide of the Wild (18510) | 50.2 |  |  |  | 50.2 | 48.8 | 49.9 | 49.5 | 51.8 | top |  |
| 46 | Regal Direhorn Drape (280045) | 48.1 |  |  |  | 48.1 | 47.1 | 48.0 | 48.6 | 51.5 | top |  |
| 53 | Horseman's Unyielding Shroud (284100) | 43.0 |  |  |  | 43.0 | 42.6 | 43.0 | 44.0 | 47.6 | unvalued: set not in the sim |  |

## chest (30 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Scale Breastplate (15141) | 221.6 |  |  |  | 221.6 | 220.5 | 221.6 | 198.1 | 209.9 | top, current | yes |
| 2 | Dawn Armor (252483) | 192.3 |  |  |  | 192.3 | 221.2 | 191.7 | 151.3 | 160.9 | top |  |
| 3 | Furbolg Rib Protector (280084) | 175.7 |  |  |  | 175.7 | 219.0 | 174.8 | 149.4 | 158.9 | top, guide |  |
| 4 | Beaststalker's Tunic (16674) | 181.3 |  |  | 6.6 | 187.9 | 187.1 | 187.8 | 162.0 | 173.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Shadowcraft Tunic (16721) | 156.2 |  |  | 6.2 | 162.3 | 185.5 | 161.8 | 133.8 | 143.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Ogre Forged Hauberk (18530) | 184.2 |  |  |  | 184.2 | 183.6 | 184.2 | 158.9 | 170.1 | top, guide |  |
| 7 | Savage Gladiator Chain (11726) | 181.9 |  |  |  | 181.9 | 181.3 | 182.0 | 163.2 | 175.2 | top, guide: set not in the sim |  |
| 8 | Chain of The Five Thunders (227024) | 164.2 |  |  | 8.2 | 172.4 | 169.8 | 172.1 | 166.1 | 174.7 | top, current |  |
| 9 | Scales of the Devourer (282027) | 168.4 |  |  |  | 168.4 | 166.8 | 168.2 | 150.3 | 160.3 | top |  |
| 10 | Breastplate of the Chosen (13090) | 161.7 |  |  |  | 161.7 | 160.7 | 161.6 | 142.4 | 151.8 | top |  |
| 11 | Bloodmail Hauberk (14611) | 149.0 |  |  | 10.4 | 159.3 | 157.6 | 159.0 | 142.4 | 144.8 | top |  |
| 12 | Vest of The Five Thunders (227004) | 148.9 |  |  | 8.2 | 157.0 | 151.8 | 156.6 | 144.7 | 152.5 | top |  |
| 13 | Breastplate of Bloodthirst (12757) | 154.5 |  |  |  | 154.5 | 153.3 | 154.3 | 141.5 | 146.1 | top |  |
| 14 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 153.2 |  |  |  | 153.2 | 153.2 | 153.1 | 130.1 | 140.8 | top |  |
| 15 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 153.2 |  |  |  | 153.2 | 153.2 | 153.1 | 130.1 | 140.8 | top |  |
| 16 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 152.4 |  |  |  | 152.4 | 152.5 | 152.4 | 129.4 | 140.1 | top |  |
| 17 | Tunic of The Five Thunders (227016) | 142.8 |  |  | 8.2 | 151.0 | 149.5 | 150.7 | 143.4 | 151.4 | top |  |
| 18 | Royal Decorated Armor (11820) | 150.7 |  |  |  | 150.7 | 150.4 | 150.7 | 135.5 | 146.8 | top |  |
| 19 | Songbird Blouse (13378) | 148.3 |  |  |  | 148.3 | 147.8 | 148.2 | 124.0 | 128.6 | top |  |
| 20 | Cutthroat Chestguard (276739) | 119.4 |  |  |  | 119.4 | 147.7 | 118.8 | 114.6 | 121.5 | top |  |
| 21 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 146.8 |  |  |  | 146.8 | 146.5 | 146.8 | 126.7 | 136.4 | top |  |
| 26 | Vest of Elements (16666) | 134.8 |  |  | 8.1 | 142.8 | 139.1 | 142.4 | 134.0 | 140.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 34 | Defias Enforcer's Chest (287020) | 132.7 |  |  |  | 132.7 | 132.2 | 132.7 | 110.4 | 118.9 | unvalued: set not in the sim |  |
| 70 | Stormshroud Armor (15056) | 100.4 |  |  | 3.5 | 103.9 | 103.1 | 103.8 | 88.8 | 88.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Dreadmist Robe (16700) | 86.4 |  |  | 8.1 | 94.5 | 91.8 | 94.2 | 90.7 | 97.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Vest (16706) | 81.5 |  |  | 12.5 | 94.0 | 93.0 | 93.8 | 90.5 | 95.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Robe (16690) | 75.7 |  |  | 8.1 | 83.8 | 82.3 | 83.5 | 81.9 | 86.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Robes (16688) | 76.4 |  |  | 8.1 | 84.5 | 82.5 | 84.2 | 82.3 | 85.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dragonscale Breastplate (8367) | 75.9 |  |  |  | 75.9 | 75.9 | 75.9 | 71.7 | 75.4 | unvalued: unmodelled use |  |
| 214 | Twilight Cultist Robe (20407) | 11.8 |  |  |  | 11.8 | 11.7 | 11.8 | 10.3 | 10.8 | unvalued: set not in the sim |  |

## wrist (30 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 80.4 |  |  |  | 80.4 | 109.3 | 79.8 | 69.8 | 73.7 | top, guide |  |
| 2 | Forest Stalker's Bracers (19587) | 103.3 |  |  |  | 103.3 | 102.9 | 103.3 | 84.8 | 91.4 | top | yes |
| 3 | Time-Forgotten Bindings (287041) | 67.3 |  |  |  | 67.3 | 96.2 | 66.7 | 64.1 | 68.0 | top |  |
| 4 | Beaststalker's Bindings (16681) | 88.6 |  |  | 6.6 | 95.2 | 95.2 | 95.2 | 78.7 | 84.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Forest Stalker's Bracers (19589) | 91.0 |  |  |  | 91.0 | 90.7 | 91.0 | 74.4 | 80.3 | top |  |
| 6 | Blackmist Armguards (12966) | 59.6 |  |  |  | 59.6 | 88.3 | 59.0 | 58.2 | 61.7 | top |  |
| 7 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 83.4 |  |  |  | 83.4 | 83.5 | 83.4 | 72.4 | 77.2 | top |  |
| 8 | Bands of The Five Thunders (227017) | 72.8 |  |  | 8.2 | 80.9 | 79.6 | 80.8 | 78.8 | 82.7 | top, current |  |
| 9 | Blackmaw Bindings (287030) | 82.3 |  |  |  | 82.3 | 81.7 | 82.2 | 65.7 | 69.5 | top |  |
| 10 | Shadowcraft Bracers (16710) | 75.0 |  |  | 6.2 | 81.1 | 81.2 | 81.1 | 66.0 | 71.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Satyrhide Armbands (270125) | 80.5 |  |  |  | 80.5 | 80.1 | 80.5 | 63.9 | 67.9 | top |  |
| 12 | Bindings of The Five Thunders (227001) | 71.4 |  |  | 8.2 | 79.6 | 76.7 | 79.4 | 73.8 | 77.8 | top |  |
| 13 | Rubicund Armguards (11679) | 78.7 |  |  |  | 78.7 | 78.6 | 78.7 | 69.5 | 75.5 | top, guide |  |
| 14 | Marksman Bands (18296) | 78.1 |  |  |  | 78.1 | 78.1 | 78.1 | 64.5 | 69.8 | top |  |
| 15 | Lordly Armguards (13135) | 78.0 |  |  |  | 78.0 | 77.5 | 77.9 | 69.0 | 73.7 | top |  |
| 16 | Spitfire Bracers (20481) | 75.0 |  |  |  | 75.0 | 74.1 | 74.9 | 62.7 | 65.7 | top |  |
| 17 | Masterwork Bracers of the Monkey (10265, suffix 611) | 74.9 |  |  |  | 74.9 | 74.9 | 74.9 | 63.4 | 68.8 | top |  |
| 18 | Triumphant Bracers of the Monkey (15679, suffix 611) | 74.6 |  |  |  | 74.6 | 74.6 | 74.6 | 63.2 | 68.5 | top |  |
| 19 | Magistrate's Cuffs (18726) | 73.7 |  |  |  | 73.7 | 73.7 | 73.6 | 59.3 | 59.2 | top |  |
| 20 | Bindings of Elements (16671) | 57.1 |  |  | 8.1 | 65.2 | 73.2 | 64.9 | 62.0 | 64.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 21 | Bracers of the Eclipse (18375) | 73.1 |  |  |  | 73.1 | 72.7 | 73.1 | 63.4 | 68.2 | top |  |
| 22 | Deepfury Bracers (13120) | 72.9 |  |  |  | 72.9 | 72.8 | 72.9 | 57.8 | 62.3 | top |  |
| 23 | Wristguards of Renown (22204) | 72.7 |  |  |  | 72.7 | 72.4 | 72.7 | 63.1 | 68.3 | top |  |
| 26 | Yeti Hide Bracers (19113) | 71.9 |  |  |  | 71.9 | 71.7 | 71.9 | 64.5 | 70.1 | top |  |
| 29 | Windtalker's Wristguards (19582) | 69.7 |  |  |  | 69.7 | 68.7 | 69.6 | 67.4 | 71.0 | top |  |
| 31 | Bracers of The Five Thunders (227009) | 59.3 |  |  | 8.2 | 67.5 | 66.7 | 67.3 | 64.3 | 67.6 | top |  |
| 66 | Dreadmist Bracers (16703) | 42.7 |  |  | 8.1 | 50.8 | 50.0 | 50.6 | 50.5 | 53.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Wildheart Bracers (16714) | 36.4 |  |  | 12.5 | 48.9 | 47.8 | 48.8 | 47.3 | 48.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Bindings (16683) | 38.9 |  |  | 8.1 | 47.0 | 45.2 | 46.8 | 44.3 | 46.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Devout Bracers (16697) | 33.6 |  |  | 8.1 | 41.7 | 41.1 | 41.6 | 41.1 | 43.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (31 of 1737 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 84.1 | 77.9 |  |  | 162.1 | 189.7 | 161.3 | 156.9 | 159.7 | top, current |  |
| 2 | Voone's Vice Grips (13963) | 120.4 |  |  |  | 120.4 | 163.8 | 119.5 | 106.9 | 113.4 | top, guide |  |
| 3 | Mourning Handguards (279257) | 160.9 |  |  |  | 160.9 | 160.4 | 160.8 | 137.0 | 147.5 | top, guide | yes |
| 4 | Raider Gloves (272099) | 149.3 |  |  |  | 149.3 | 149.0 | 149.2 | 123.0 | 133.1 | top |  |
| 5 | Skyfury Gauntlets (20133) | 113.2 |  |  |  | 113.2 | 141.1 | 112.6 | 107.5 | 113.0 | top, current |  |
| 6 | Gauntlets of The Five Thunders (227006) | 105.2 |  |  | 8.2 | 113.4 | 140.8 | 112.5 | 107.9 | 112.3 | top |  |
| 7 | Gauntlets of Deftness (22410) | 138.1 |  |  |  | 138.1 | 137.8 | 138.0 | 114.0 | 122.5 | top, guide |  |
| 8 | Gauntlets of Accuracy (18349) | 105.7 |  |  |  | 105.7 | 134.6 | 105.1 | 85.3 | 89.6 | top |  |
| 9 | Quickdraw Gloves (18377) | 132.6 |  |  |  | 132.6 | 131.5 | 132.3 | 104.0 | 102.7 | top |  |
| 10 | Desertstalkers's Gauntlets (20713) | 129.3 |  |  |  | 129.3 | 128.9 | 129.2 | 110.5 | 119.1 | top |  |
| 11 | Raider Gloves (272100) | 126.8 |  |  |  | 126.8 | 126.5 | 126.8 | 104.3 | 112.8 | top |  |
| 12 | Raider Handguards (272101) | 124.1 |  |  |  | 124.1 | 122.1 | 123.8 | 117.7 | 124.0 | top |  |
| 13 | Beaststalker's Gloves (16676) | 112.4 |  |  | 6.6 | 119.0 | 118.7 | 118.9 | 101.7 | 108.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Albinofur Grips (280026) | 109.8 |  | 6.4 |  | 116.2 | 116.3 | 116.2 | 101.9 | 110.2 | top |  |
| 15 | Fists of The Five Thunders (227022) | 101.7 |  |  | 8.2 | 109.9 | 108.5 | 109.8 | 106.1 | 111.7 | top |  |
| 16 | Gauntlets of Elements (16672) | 77.5 |  |  | 8.1 | 85.6 | 110.8 | 84.9 | 79.7 | 82.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 17 | Wastewalker's Gauntlets (20712) | 110.4 |  |  |  | 110.4 | 109.7 | 110.3 | 97.3 | 103.8 | top |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 108.8 |  |  |  | 108.8 | 108.9 | 108.8 | 91.8 | 99.5 | top |  |
| 19 | Molten Fists (11814) | 108.1 |  |  |  | 108.1 | 107.7 | 108.0 | 95.6 | 101.3 | top |  |
| 20 | Savage Gladiator Grips (11730) | 107.6 |  |  |  | 107.6 | 107.0 | 107.5 | 96.1 | 103.1 | top, unvalued: set not in the sim |  |
| 21 | Bloodmail Gauntlets (14615) | 94.4 |  |  | 10.4 | 104.8 | 103.9 | 104.8 | 101.1 | 106.9 | top |  |
| 22 | Scalegut Clenchers (275616) | 105.8 |  |  |  | 105.8 | 105.9 | 105.8 | 92.9 | 101.1 | top, guide |  |
| 23 | Plaguebat Fur Gloves (18744) | 105.8 |  |  |  | 105.8 | 105.9 | 105.8 | 84.5 | 88.7 | top |  |
| 28 | Raider Handguards (272102) | 102.0 |  |  |  | 102.0 | 100.4 | 101.8 | 96.6 | 101.8 | top |  |
| 30 | Dreadmist Wraps (16705) | 63.2 |  |  | 8.1 | 71.3 | 99.8 | 70.6 | 69.4 | 72.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Shadowcraft Gloves (16712) | 92.5 |  |  | 6.2 | 98.6 | 98.4 | 98.6 | 84.3 | 90.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Stormshroud Gloves (21278) | 54.6 |  |  | 3.5 | 58.1 | 86.9 | 57.6 | 54.1 | 55.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Grasp of The Five Thunders (227014) | 77.2 |  |  | 8.2 | 85.3 | 84.4 | 85.1 | 81.0 | 85.2 | set partner |  |
| 113 | Magister's Gloves (16684) | 48.3 |  |  | 8.1 | 56.4 | 55.4 | 56.2 | 55.2 | 57.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Gloves (16692) | 42.5 |  |  | 8.1 | 50.6 | 49.9 | 50.5 | 49.5 | 52.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Wildheart Gloves (16717) | 33.8 |  |  | 12.5 | 46.3 | 45.7 | 46.2 | 43.3 | 44.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 1593 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Marksman's Girdle (22232) | 121.5 |  |  |  | 121.5 | 150.3 | 120.9 | 95.7 | 101.1 | top |  |
| 2 | Blackmaw Chain Belt (280067) | 148.1 |  |  |  | 148.1 | 147.4 | 147.8 | 118.1 | 121.4 | top, guide | yes |
| 3 | Girdle of The Five Thunders (227018) | 102.7 |  |  | 8.2 | 110.9 | 138.3 | 110.1 | 106.5 | 110.8 | top, current |  |
| 4 | Bloodmail Belt (14614) | 114.1 |  |  | 10.4 | 124.5 | 123.7 | 124.4 | 110.5 | 117.4 | top |  |
| 5 | Warpwood Binding (18393) | 118.1 |  |  |  | 118.1 | 117.8 | 118.1 | 101.8 | 109.3 | top, guide |  |
| 6 | Sash of the Grand Hunt (22207) | 114.5 |  |  |  | 114.5 | 114.3 | 114.4 | 97.4 | 105.2 | top |  |
| 7 | Veilpiercer Girdle (280070) | 111.7 |  |  |  | 111.7 | 111.7 | 111.6 | 84.6 | 84.7 | top |  |
| 8 | Vosh'gajin's Strand (13962) | 111.5 |  |  |  | 111.5 | 110.7 | 111.2 | 86.4 | 81.8 | top |  |
| 9 | Scalegut Belt (275617) | 108.9 |  |  |  | 108.9 | 109.0 | 108.9 | 93.4 | 101.6 | top, guide |  |
| 10 | Cord of The Five Thunders (227008) | 98.4 |  |  | 8.2 | 106.6 | 105.2 | 106.4 | 102.3 | 107.6 | top, current |  |
| 11 | Frostwolf Mail Belt (19088) | 107.5 |  |  |  | 107.5 | 107.0 | 107.4 | 92.8 | 99.7 | top, guide |  |
| 12 | Belt of the Trickster (22325) | 106.5 |  |  |  | 106.5 | 106.5 | 106.5 | 84.3 | 91.5 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 104.6 |  |  |  | 104.6 | 104.7 | 104.6 | 91.0 | 99.0 | top |  |
| 14 | Foresight Girdle of the Monkey (13387, suffix 621) | 102.8 |  |  |  | 102.8 | 102.8 | 102.8 | 86.7 | 94.0 | top |  |
| 15 | Beaststalker's Belt (16680) | 94.2 |  |  | 6.6 | 100.8 | 100.1 | 100.7 | 87.9 | 93.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Masterwork Girdle of the Monkey (10269, suffix 621) | 100.5 |  |  |  | 100.5 | 100.6 | 100.5 | 84.7 | 91.9 | top |  |
| 17 | Mercurial Girdle of the Monkey (10154, suffix 621) | 100.0 |  |  |  | 100.0 | 100.1 | 100.0 | 84.3 | 91.5 | top |  |
| 18 | Defiler's Mail Girdle (20195) | 89.3 |  |  | 8.9 | 98.2 | 97.5 | 98.2 | 94.1 | 99.4 | top |  |
| 19 | Might of the Timbermaw (19044) | 98.9 |  |  |  | 98.9 | 98.1 | 98.8 | 85.7 | 91.9 | top |  |
| 20 | Stormseeker's Girdle (272399) | 98.3 |  |  |  | 98.3 | 96.1 | 97.9 | 94.1 | 98.5 | top |  |
| 21 | Sash of The Five Thunders (227010) | 88.3 |  |  | 8.2 | 96.5 | 95.6 | 96.4 | 92.4 | 97.6 | top |  |
| 22 | Frostbite Girdle (14502) | 96.9 |  |  |  | 96.9 | 96.9 | 96.9 | 82.3 | 89.6 | top |  |
| 23 | Shadowcraft Belt (16713) | 90.7 |  |  | 6.2 | 96.8 | 96.6 | 96.8 | 82.7 | 88.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Windseeker's Belt (272410) | 93.8 |  |  |  | 93.8 | 91.8 | 93.6 | 91.8 | 96.5 | top |  |
| 27 | Defiler's Chain Girdle (20150) | 84.8 |  |  | 8.9 | 93.7 | 93.1 | 93.8 | 91.0 | 96.2 | top |  |
| 28 | Verek's Leash (22242) | 95.9 |  |  |  | 95.9 | 94.5 | 95.7 | 86.3 | 91.2 | top |  |
| 46 | Cord of Elements (16673) | 76.4 |  |  | 8.1 | 84.5 | 82.2 | 84.3 | 79.1 | 83.1 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 47 | Defiler's Cloth Girdle (20163) | 77.0 |  |  | 5.1 | 82.1 | 80.9 | 82.0 | 78.9 | 82.9 | set partner |  |
| 49 | Defiler's Leather Girdle (20190) | 71.7 |  |  | 8.9 | 80.6 | 80.0 | 80.7 | 78.5 | 82.7 | set partner |  |
| 51 | Defiler's Lizardhide Girdle (20171) | 76.2 |  |  | 5.1 | 81.3 | 80.5 | 81.2 | 77.8 | 82.1 | set partner |  |
| 83 | Wildheart Belt (16716) | 56.6 |  |  | 12.5 | 69.1 | 68.1 | 68.9 | 67.2 | 70.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Belt (16702) | 55.9 |  |  | 8.1 | 64.0 | 62.2 | 63.7 | 62.2 | 65.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Belt (16685) | 53.1 |  |  | 8.1 | 61.2 | 59.2 | 61.0 | 59.1 | 61.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Belt (16696) | 43.3 |  |  | 8.1 | 51.4 | 50.3 | 51.2 | 49.9 | 51.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 240.6 |  |  |  | 240.6 | 269.5 | 240.0 | 199.5 | 213.6 | top | yes |
| 2 | Legguards of the Chromatic Defier (12903) | 207.5 |  |  |  | 207.5 | 207.0 | 207.4 | 173.0 | 185.2 | top, current |  |
| 3 | Outrider's Leather Pants (22740) | 200.6 |  |  |  | 200.6 | 200.8 | 200.7 | 171.3 | 186.2 | top |  |
| 4 | Plaguehound Leggings (18736) | 160.7 |  |  |  | 160.7 | 189.7 | 160.1 | 128.5 | 137.4 | top |  |
| 5 | Outrider's Lizardhide Pants (22741) | 174.7 |  |  |  | 174.7 | 172.2 | 174.4 | 162.1 | 172.2 | top |  |
| 6 | Beaststalker's Pants (16678) | 166.6 |  |  | 6.6 | 173.2 | 172.6 | 173.1 | 142.4 | 151.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Blademaster Leggings (12963) | 146.0 |  |  |  | 146.0 | 172.9 | 144.9 | 119.9 | 113.3 | top |  |
| 8 | Leggings of Destruction (18524) | 170.6 |  |  |  | 170.6 | 170.1 | 170.6 | 152.0 | 163.5 | top, guide |  |
| 9 | Kilt of The Five Thunders (227005) | 134.7 |  |  | 8.2 | 142.9 | 169.8 | 142.0 | 135.2 | 140.5 | top, current |  |
| 10 | Warstrife Leggings (11821) | 166.1 |  |  |  | 166.1 | 165.1 | 165.7 | 133.8 | 133.2 | top |  |
| 11 | Bloodmail Legguards (14612) | 150.5 |  |  | 10.4 | 160.9 | 159.7 | 160.8 | 145.2 | 154.3 | top |  |
| 12 | Outrider's Mail Leggings (22676) | 156.5 |  |  |  | 156.5 | 155.1 | 156.4 | 150.1 | 160.1 | top |  |
| 13 | Spearfisher's Waders (287031) | 156.4 |  |  |  | 156.4 | 154.9 | 156.0 | 124.5 | 126.7 | top |  |
| 14 | Tristam Legguards (12964) | 155.4 |  |  |  | 155.4 | 153.7 | 155.0 | 135.5 | 135.7 | top, guide |  |
| 15 | Savage Gladiator Leggings (11728) | 153.5 |  |  |  | 153.5 | 153.1 | 153.5 | 133.0 | 143.6 | top, unvalued: set not in the sim |  |
| 16 | Defias Enforcer's Legguards (276746) | 120.6 |  |  |  | 120.6 | 149.6 | 120.0 | 98.2 | 101.9 | top, unvalued: set not in the sim |  |
| 17 | Leggings of Freedom and Sorrow (270115) | 148.6 |  |  |  | 148.6 | 148.6 | 148.4 | 115.8 | 119.4 | top |  |
| 18 | Masterwork Legplates of the Monkey (10273, suffix 638) | 145.8 |  |  |  | 145.8 | 145.9 | 145.8 | 123.7 | 134.1 | top |  |
| 19 | Silvermoon Leggings (18378) | 144.6 |  |  |  | 144.6 | 141.5 | 144.2 | 131.2 | 139.2 | top |  |
| 20 | Legplates of The Five Thunders (227020) | 133.4 |  |  | 8.2 | 141.6 | 139.4 | 141.4 | 136.9 | 144.1 | top |  |
| 21 | Shadowcraft Pants (16709) | 136.0 |  |  | 6.2 | 142.1 | 142.3 | 142.1 | 116.2 | 125.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Mercurial Legguards of the Monkey (10162, suffix 635) | 139.9 |  |  |  | 139.9 | 140.0 | 139.9 | 118.7 | 128.6 | top |  |
| 23 | Triumphant Legplates of the Monkey (15685, suffix 635) | 139.9 |  |  |  | 139.9 | 140.0 | 139.9 | 118.7 | 128.6 | top |  |
| 24 | Magnificent Leggings of the Monkey (15676, suffix 635) | 138.6 |  |  |  | 138.6 | 138.7 | 138.6 | 117.5 | 127.4 | top |  |
| 32 | Pristine Scorpid Leggings (252606) | 129.3 |  |  |  | 129.3 | 126.0 | 129.0 | 122.7 | 126.6 | top |  |
| 33 | Outrider's Silk Leggings (22747) | 124.6 |  |  |  | 124.6 | 122.0 | 124.2 | 121.8 | 128.8 | top |  |
| 40 | Leggings of The Five Thunders (227012) | 112.4 |  |  | 8.2 | 120.6 | 119.2 | 120.3 | 114.3 | 120.5 | set partner |  |
| 50 | Magister's Leggings (16687) | 78.3 |  |  | 8.1 | 86.4 | 111.4 | 85.7 | 83.6 | 87.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Kilt of Elements (16668) | 102.5 |  |  | 8.1 | 110.6 | 107.8 | 110.2 | 102.0 | 106.7 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 70 | Wildheart Kilt (16719) | 88.0 |  |  | 12.5 | 100.5 | 99.0 | 100.3 | 98.6 | 103.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Stormshroud Pants (15057) | 96.6 |  |  | 3.5 | 100.1 | 99.3 | 99.9 | 85.5 | 84.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 112 | Dreadmist Leggings (16699) | 71.3 |  |  | 8.1 | 79.4 | 78.1 | 79.1 | 78.1 | 82.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 63.7 |  |  | 8.1 | 71.8 | 70.8 | 71.6 | 70.2 | 73.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 122.5 |  |  | 10.4 | 132.8 | 160.9 | 132.1 | 120.1 | 126.0 | top |  |
| 2 | Windreaver Greaves (13967) | 129.0 |  |  |  | 129.0 | 157.6 | 128.3 | 103.5 | 109.0 | top, current |  |
| 3 | Ash Covered Boots (18716) | 138.3 |  |  |  | 138.3 | 137.6 | 138.0 | 107.7 | 108.0 | top |  |
| 4 | Defiler's Chain Greaves (20154) | 129.1 |  |  | 8.9 | 138.0 | 137.7 | 138.0 | 120.0 | 128.7 | top, guide |  |
| 5 | Defiler's Mail Greaves (20199) | 129.1 |  |  | 8.9 | 138.0 | 137.7 | 138.0 | 120.0 | 128.7 | top |  |
| 6 | Beaststalker's Boots (16675) | 128.3 |  |  | 6.6 | 134.9 | 134.8 | 134.9 | 110.9 | 119.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Drudge Boots (21532) | 131.6 |  |  |  | 131.6 | 131.2 | 131.6 | 114.9 | 124.5 | top | yes |
| 8 | Timmy's Galoshes (13402) | 130.6 |  |  |  | 130.6 | 130.2 | 130.5 | 109.3 | 117.4 | top, guide |  |
| 9 | Shadowcraft Boots (16711) | 111.4 |  |  | 6.2 | 117.6 | 126.3 | 117.4 | 95.6 | 102.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Swiftdart Battleboots (13284) | 125.9 |  |  |  | 125.9 | 125.5 | 125.8 | 105.8 | 113.6 | top, guide |  |
| 11 | Octoclaw Chain Boots (280017) | 122.4 |  |  |  | 122.4 | 121.8 | 122.3 | 108.0 | 116.0 | top |  |
| 12 | Greaves of Withering Despair (22240) | 93.8 |  |  |  | 93.8 | 121.5 | 93.0 | 88.7 | 92.4 | top, current |  |
| 13 | Savage Gladiator Greaves (11731) | 119.6 |  |  |  | 119.6 | 119.3 | 119.6 | 102.5 | 110.4 | top, guide: set not in the sim |  |
| 14 | Wind Dancer Boots (13260) | 117.6 |  |  |  | 117.6 | 116.9 | 117.3 | 90.0 | 89.8 | top |  |
| 15 | Fleetfoot Greaves (11627) | 116.0 |  |  |  | 116.0 | 115.8 | 116.0 | 94.0 | 100.8 | top |  |
| 16 | Treads of The Five Thunders (227023) | 105.2 |  |  | 8.2 | 113.4 | 111.6 | 113.2 | 108.9 | 114.5 | top |  |
| 17 | Defiler's Leather Boots (20186) | 105.5 |  |  | 8.9 | 114.4 | 114.2 | 114.4 | 101.3 | 108.9 | top |  |
| 18 | Boots of Ferocity (22472) | 114.0 |  |  |  | 114.0 | 113.6 | 113.9 | 92.7 | 95.2 | top |  |
| 19 | Mongoose Boots (18506) | 113.4 |  |  |  | 113.4 | 113.5 | 113.4 | 89.9 | 97.4 | top |  |
| 20 | Slippers of The Five Thunders (227007) | 105.2 |  |  | 8.2 | 113.4 | 111.3 | 113.0 | 108.2 | 113.1 | top |  |
| 21 | Dunestalker's Boots (20715) | 110.5 |  |  |  | 110.5 | 110.2 | 110.4 | 91.4 | 98.6 | top |  |
| 23 | Flame Walkers (18047) | 108.5 |  |  |  | 108.5 | 107.8 | 108.2 | 94.7 | 93.3 | top |  |
| 24 | Dawn Treaders (19052) | 107.4 |  |  |  | 107.4 | 107.1 | 107.4 | 94.0 | 102.1 | top |  |
| 25 | Masterwork Boots of the Monkey (10270, suffix 621) | 107.2 |  |  |  | 107.2 | 107.3 | 107.2 | 90.6 | 98.1 | top |  |
| 28 | Defiler's Lizardhide Boots (20167) | 101.1 |  |  | 5.1 | 106.1 | 105.6 | 106.1 | 96.6 | 103.5 | top |  |
| 41 | Greaves of The Five Thunders (227015) | 87.5 |  |  | 8.2 | 95.7 | 94.7 | 95.5 | 90.2 | 95.0 | set partner |  |
| 45 | Boots of Elements (16670) | 84.3 |  |  | 8.1 | 92.4 | 91.5 | 92.2 | 78.5 | 81.9 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 66 | Defiler's Cloth Boots (20159) | 76.5 |  |  | 5.1 | 81.5 | 80.4 | 81.3 | 79.5 | 84.5 | set partner |  |
| 87 | Dreadmist Sandals (16704) | 59.6 |  |  | 8.1 | 67.7 | 66.9 | 67.5 | 67.5 | 72.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Wildheart Boots (16715) | 53.5 |  |  | 12.5 | 66.0 | 65.4 | 65.9 | 63.9 | 67.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Defias Enforcer's Prowlers (287021) | 58.4 |  |  |  | 58.4 | 57.9 | 58.4 | 58.6 | 63.3 | unvalued: set not in the sim |  |
| 124 | Magister's Boots (16682) | 49.5 |  |  | 8.1 | 57.6 | 56.4 | 57.3 | 56.1 | 58.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Devout Sandals (16691) | 44.1 |  |  | 8.1 | 52.2 | 51.6 | 52.0 | 51.0 | 53.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Stormcloth Boots (10039) | 48.6 |  |  |  | 48.6 | 47.2 | 48.4 | 48.3 | 50.8 | unvalued: set not in the sim |  |

## finger (36 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cutthroat's Signet (272408) | 81.3 |  |  |  | 81.3 | 110.2 | 80.7 | 67.2 | 71.6 | top, guide | yes |
| 2 | Don Julio's Band (19325) | 62.9 |  |  |  | 62.9 | 91.5 | 62.3 | 62.2 | 65.6 | top | yes |
| 3 | Drakeclaw Band of Eluding (10795, suffix 1769) | 83.9 |  |  |  | 83.9 | 83.1 | 83.5 | 57.0 | 51.9 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 609) | 70.6 |  |  |  | 70.6 | 70.6 | 70.5 | 53.6 | 55.3 | top |  |
| 4 | Tarnished Elven Ring (18500) | 52.7 |  |  |  | 52.7 | 81.5 | 52.1 | 41.7 | 43.4 | top |  |
| 5 | Venomvessel Ring (280015) | 42.3 |  |  |  | 42.3 | 74.2 | 41.7 | 41.6 | 44.0 | top |  |
| 6 | Rune Band of Wizardry (22339) | 45.5 |  |  |  | 45.5 | 73.6 | 44.8 | 44.7 | 45.9 | top |  |
| 7 | Channeler's Ring (272406) | 44.3 |  |  |  | 44.3 | 71.9 | 43.5 | 42.3 | 42.2 | top, current |  |
| 8 | Ring of Awareness (272409) | 70.7 |  |  |  | 70.7 | 70.4 | 70.6 | 53.6 | 50.9 | top |  |
| 9 | Innervating Band (18701) | 67.9 |  |  |  | 67.9 | 67.9 | 67.9 | 54.3 | 59.4 | top |  |
| 10 | Prismatic Band of Eluding (12017, suffix 1772) | 67.6 |  |  |  | 67.6 | 66.8 | 67.3 | 48.0 | 45.4 | top |  |
| 10 | Prismatic Band of the Monkey (12017, suffix 612) | 56.1 |  |  |  | 56.1 | 56.2 | 56.1 | 46.5 | 51.1 | top |  |
| 11 | Myrmidon's Signet (2246) | 66.2 |  |  |  | 66.2 | 65.9 | 66.2 | 61.7 | 67.5 | top, guide |  |
| 12 | Blackstone Ring (17713) | 38.7 |  |  |  | 38.7 | 67.3 | 38.2 | 38.4 | 39.7 | top |  |
| 13 | Ezra's Seal of Authenticity (276396) | 64.4 |  |  |  | 64.4 | 63.7 | 64.2 | 54.4 | 53.6 | top |  |
| 14 | Jungle Ring of Eluding (12016, suffix 1771) | 64.2 |  |  |  | 64.2 | 63.4 | 63.9 | 45.6 | 42.8 | top |  |
| 14 | Jungle Ring of the Monkey (12016, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top |  |
| 15 | Legionnaire's Band (19510) | 63.9 |  |  |  | 63.9 | 63.5 | 63.9 | 54.8 | 59.2 | top |  |
| 16 | Band of the Steadfast Hero (22331) | 63.7 |  |  |  | 63.7 | 63.4 | 63.6 | 50.8 | 49.7 | top |  |
| 17 | Dark Iron Ring of Eluding (11945, suffix 1766) | 60.8 |  |  |  | 60.8 | 60.0 | 60.5 | 43.1 | 40.1 | top |  |
| 18 | Arctic Ring of Eluding (12014, suffix 1766) | 60.8 |  |  |  | 60.8 | 60.0 | 60.5 | 43.1 | 40.1 | top |  |
| 19 | Swamp Ring of Eluding (12015, suffix 1768) | 60.8 |  |  |  | 60.8 | 60.0 | 60.5 | 43.1 | 40.1 | top |  |
| 20 | Magma Forged Band (22255) | 60.7 |  |  |  | 60.7 | 60.4 | 60.6 | 50.2 | 54.4 | top |  |
| 22 | Opal Ring of the Monkey (11980, suffix 614) | 58.0 |  |  |  | 58.0 | 58.1 | 58.0 | 48.5 | 53.3 | top |  |
| 23 | Naglering (11669) | 52.5 | 5.4 |  |  | 57.9 | 57.9 | 57.8 | 47.4 | 47.2 | top |  |
| 24 | Eagle's Head Signet (260217) | 57.7 |  |  |  | 57.7 | 57.4 | 57.7 | 43.8 | 46.7 | top |  |
| 25 | Band of Flesh (13373) | 52.0 |  |  |  | 52.0 | 51.9 | 52.0 | 50.3 | 55.1 | top |  |
| 26 | Wrex's Pinky Ring (276734) | 54.3 |  |  |  | 54.3 | 54.3 | 54.3 | 44.6 | 48.9 | top |  |
| 28 | Peridot Circle of the Monkey (11979, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top |  |
| 30 | Vermilion Band of the Monkey (11992, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top |  |
| 32 | Granite Ring of Eluding (12005, suffix 1760) | 54.0 |  |  |  | 54.0 | 53.2 | 53.7 | 38.2 | 34.9 | top |  |
| 32 | Granite Ring of the Monkey (12005, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top |  |
| 33 | Don Mauricio's Band of Domination (22433) | 49.7 |  |  |  | 49.7 | 48.9 | 49.6 | 49.9 | 53.5 | top |  |
| 43 | Ouroboros Ring (260216) | 46.3 |  |  |  | 46.3 | 46.1 | 46.3 | 46.1 | 50.1 | top |  |
| 61 | Signet of the Soulless Rider (284102) | 24.0 |  |  |  | 24.0 | 37.9 | 23.7 | 23.8 | 24.2 | unvalued: set not in the sim |  |
| 126 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 140.0 |  |  | 140.0 | 140.0 | 140.0 | 140.0 | 140.0 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 73.7 | 51.9 |  |  | 125.5 | 116.0 | 125.6 | 126.3 | 126.2 | top, current | yes |
| 3 | Eye of the Beast (13968) | 19.3 | 77.4 |  |  | 96.7 | 96.7 | 96.7 | 96.1 | 97.4 | top |  |
| 4 | Blackhand's Breadth (13965) | 19.3 | 73.7 |  |  | 93.0 | 93.0 | 93.1 | 92.5 | 93.7 | top |  |
| 5 | Flamebreak Talisman (280071) | 13.7 | 76.2 |  |  | 89.8 | 89.9 | 89.8 | 90.7 | 89.7 | top |  |
| 6 | Everlook Delivery Bot (274760) | 0.0 | 76.5 |  |  | 76.5 | 76.5 | 76.5 | 76.5 | 76.5 | top |  |
| 7 | Frostwolf Insignia Rank 6 (17909) | 73.9 |  |  |  | 73.9 | 72.4 | 73.4 | 52.1 | 43.4 | top, guide: unmodelled use |  |
| 8 | Defender's Grip Stabilizer (272440) | 64.0 |  |  |  | 64.0 | 63.8 | 63.8 | 37.2 | 29.5 | top, guide |  |
| 9 | Everlook Pathcarver (274759) | 0.0 | 49.6 |  |  | 49.6 | 49.6 | 49.6 | 49.6 | 49.6 | top |  |
| 10 | Smolderweb's Eye (13213) | 18.7 |  |  |  | 18.7 | 47.5 | 18.1 | 17.3 | 17.0 | top |  |
| 11 | Golden Banana (270226) | 0.0 | 47.2 |  |  | 47.2 | 47.2 | 47.2 | 47.2 | 47.2 | top |  |
| 12 | Weakness Analyzer (272438) | 19.1 | 23.3 |  |  | 42.4 | 41.1 | 42.2 | 42.1 | 42.0 | top |  |
| 13 | Heart of Wyrmthalak (22321) | 10.5 | 29.7 |  |  | 40.1 | 40.2 | 40.1 | 40.8 | 40.0 | top |  |
| 14 | The Lion Horn of Stormwind (14557) | 39.4 |  |  |  | 39.4 | 39.3 | 39.2 | 22.9 | 18.1 | top |  |
| 15 | Rune of the Guard Captain (19120) | 19.3 |  |  |  | 19.3 | 39.2 | 18.8 | 18.6 | 18.5 | top |  |
| 16 | Smotts' Compass (4130) | 37.0 |  |  |  | 37.0 | 36.2 | 36.7 | 26.0 | 21.7 | top |  |
| 17 | Mark of Tyranny (13966) | 37.0 |  |  |  | 37.0 | 36.2 | 36.7 | 26.0 | 21.7 | top, guide |  |
| 18 | Frostwolf Insignia Rank 3 (17906) | 37.0 |  |  |  | 37.0 | 36.2 | 36.7 | 26.0 | 21.7 | top, unvalued: unmodelled use |  |
| 19 | Frostwolf Insignia Rank 4 (17907) | 37.0 |  |  |  | 37.0 | 36.2 | 36.7 | 26.0 | 21.7 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 5 (17908) | 37.0 |  |  |  | 37.0 | 36.2 | 36.7 | 26.0 | 21.7 | top, unvalued: unmodelled use |  |
| 21 | Arena Grand Master (19024) | 37.0 |  |  |  | 37.0 | 36.2 | 36.7 | 26.0 | 21.7 | top, unvalued: unmodelled use |  |
| 22 | Darkmoon Card: Heroism (19287) | 0.0 | 34.0 |  |  | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | top |  |
| 23 | Smokey's Lighter (13171) | 0.0 | 33.9 |  |  | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | top |  |
| 25 | Scalding Flamehoof (280074) | 30.1 |  |  |  | 30.1 | 29.8 | 30.0 | 26.6 | 28.5 | top |  |
| 27 | Defiler's Talisman (20072) | 22.5 |  |  |  | 22.5 | 22.5 | 22.5 | 23.6 | 26.5 | top, unvalued: unmodelled use |  |
| 28 | Shen'dralar Relic (277559) | 22.5 |  |  |  | 22.5 | 22.6 | 22.5 | 23.7 | 25.4 | top |  |
| 29 | Relentless Raider's Seal (272060) | 22.0 |  |  |  | 22.0 | 22.0 | 22.0 | 23.1 | 25.2 | top |  |
| 30 | Darkmoon Card: Maelstrom (19289) | 0.0 | 25.2 |  |  | 25.2 | 25.2 | 25.2 | 25.2 | 25.2 | top |  |
| 31 | Hand of Justice (11815) | 5.3 | 18.8 |  |  | 24.1 | 23.9 | 24.1 | 24.4 | 24.4 | top |  |
| 32 | Cannonball Runner (13382) | 9.3 |  |  |  | 9.3 | 23.8 | 9.0 | 8.6 | 8.5 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 18.7 |  |  |  | 18.7 | 18.8 | 18.7 | 19.7 | 22.1 | unvalued: unmodelled use |  |
| 43 | Hyper-Radiant Flame Reflector (18638) | 14.5 |  |  |  | 14.5 | 14.6 | 14.5 | 15.4 | 14.3 | unvalued: unmodelled use |  |
| 51 | Vigilance Charm (18370) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | 10.2 | 10.5 | guide |  |
| 60 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 710.7 |  |  | 710.7 | 710.7 | 710.7 | 710.7 | 710.7 | top, current | yes |
| 2 | Greenhammer (279261) | 68.3 |  | 165.4 |  | 233.7 | 262.7 | 233.1 | 225.8 | 230.0 | top, guide |  |
| 3 | Ironfoe (11684) | 0.0 | 104.4 | 146.7 |  | 251.1 | 251.1 | 251.1 | 251.1 | 251.1 | top, guide |  |
| 4 | Bagh Nakh (250618) | 53.6 |  | 155.0 |  | 208.6 | 208.7 | 208.6 | 196.6 | 200.4 | top |  |
| 5 | Darkspear Skirmisher's Bludgeon (272091) | 29.2 |  | 164.6 |  | 193.8 | 193.7 | 193.8 | 195.3 | 198.5 | top |  |
| 6 | Mass of McGowan (13006) | 28.3 |  | 160.6 |  | 188.9 | 188.6 | 188.9 | 190.4 | 193.1 | top |  |
| 7 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 82.0 |  | 108.1 |  | 190.1 | 185.8 | 189.4 | 189.5 | 190.7 | top |  |
| 8 | Axe of the Deep Woods (811) | 0.0 | 32.3 | 150.5 |  | 182.8 | 182.8 | 182.8 | 182.8 | 182.8 | top |  |
| 9 | Hurley's Tankard (18044) | 39.9 |  | 136.3 |  | 176.2 | 176.2 | 176.1 | 172.4 | 176.3 | top |  |
| 10 | Willey's Back Scratcher (22404) | 29.6 |  | 140.8 |  | 170.4 | 170.2 | 170.4 | 171.9 | 174.9 | top |  |
| 11 | Mastersmith's Hammer (18048) | 109.4 |  | 40.1 |  | 149.5 | 173.8 | 148.2 | 148.1 | 149.7 | top |  |
| 12 | Cinderedge Crescent (280029) | 34.6 |  | 134.9 |  | 169.5 | 169.3 | 169.5 | 170.5 | 173.6 | top |  |
| 13 | Frostbite (19103) | 14.4 |  | 157.6 |  | 172.0 | 171.4 | 172.0 | 172.8 | 173.3 | top |  |
| 14 | Lightcrest Hammer (276419) | 0.0 | 49.6 | 121.4 |  | 170.9 | 170.9 | 170.9 | 170.9 | 170.9 | top |  |
| 15 | Hammer of the Vesper (18683) | 30.2 |  | 135.6 |  | 165.8 | 165.6 | 165.8 | 167.4 | 170.5 | top |  |
| 16 | Ripsaw (9478) | 4.4 | 66.1 | 99.2 |  | 169.7 | 169.5 | 169.7 | 169.9 | 170.0 | top |  |
| 17 | Hand of Edward the Odd (2243) | 111.6 | 1.5 | 56.3 |  | 169.4 | 162.7 | 168.4 | 167.4 | 167.0 | top, guide |  |
| 18 | Cold Forged Hammer (20648) | 20.6 |  | 146.7 |  | 167.3 | 166.9 | 167.2 | 166.9 | 168.3 | top |  |
| 19 | Bloody Claws of Attack (280068) | 13.2 |  | 152.2 |  | 165.4 | 165.2 | 165.4 | 165.3 | 166.0 | top |  |
| 20 | Bone Slicing Hatchet (18737) | 53.6 |  | 111.7 |  | 165.3 | 165.3 | 165.3 | 153.2 | 157.0 | top |  |
| 21 | Timeworn Mace (18376) | 35.0 |  | 125.6 |  | 160.6 | 160.4 | 160.6 | 161.1 | 164.2 | top |  |
| 22 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 75.5 |  | 87.9 |  | 163.4 | 159.5 | 162.8 | 162.9 | 164.1 | top |  |
| 43 | Demonfork (12621) | 0.0 |  | 145.0 |  | 145.0 | 145.0 | 145.0 | 145.0 | 145.0 | unvalued: unmodelled chance on hit |  |
| 46 | Annihilator (12798) | 6.2 |  | 132.9 |  | 139.1 | 138.8 | 139.1 | 139.4 | 139.5 | current |  |
| 57 | Masterwork Stormhammer (12794) | 0.0 | 14.9 | 113.7 |  | 128.6 | 128.6 | 128.6 | 128.6 | 128.6 | guide |  |
| 68 | Serenity (12781) | 0.0 |  | 116.1 |  | 116.1 | 116.1 | 116.1 | 116.1 | 116.1 | unvalued: unmodelled chance on hit |  |
| 74 | Fist of Stone (17733) | 21.3 |  | 86.2 |  | 107.5 | 107.6 | 107.5 | 108.4 | 111.0 | unvalued: unmodelled chance on hit |  |
| 82 | Hurd Smasher (13198) | 0.0 |  | 105.2 |  | 105.2 | 105.2 | 105.2 | 105.2 | 105.2 | unvalued: unmodelled chance on hit |  |
| 88 | Fist of the Damned (10804) | 9.8 |  | 88.2 |  | 98.1 | 98.1 | 98.0 | 94.0 | 92.8 | unvalued: unmodelled chance on hit |  |
| 101 | Fist of Stone (17943) | 6.1 |  | 81.4 |  | 87.5 | 87.5 | 87.5 | 86.7 | 87.0 | unvalued: unmodelled chance on hit |  |
| 137 | Keris of Zul'Serak (12582) | 0.0 | 6.2 | 25.1 |  | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | guide |  |
| 146 | Julie's Dagger (6660) | 0.0 |  | 15.5 |  | 15.5 | 15.5 | 15.5 | 15.5 | 15.5 | unvalued: unmodelled chance on hit |  |
| 151 | Enchanted Azsharite Felbane Dagger (10697) | 8.0 |  | 1.0 |  | 8.9 | 8.6 | 8.9 | 9.4 | 9.5 | unvalued: unmodelled use |  |

## offhand (39 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 443.4 |  |  |  | 443.4 | 442.5 | 443.4 | 403.8 | 430.0 | top, top shield, current | yes |
| 2 | Draconian Deflector (12602) | 404.9 |  |  |  | 404.9 | 404.4 | 404.7 | 350.2 | 364.1 | top, top shield, current |  |
| 3 | Observer's Shield (18485) | 373.8 |  |  |  | 373.8 | 401.7 | 373.1 | 338.4 | 358.0 | top, top shield |  |
| 4 | The Immovable Object (19321) | 388.2 |  |  |  | 388.2 | 388.0 | 388.2 | 355.7 | 381.0 | top, top shield |  |
| 5 | Skullflame Shield (1168) | 359.8 | 28.0 |  |  | 387.9 | 387.5 | 387.9 | 351.3 | 370.1 | top, top shield, guide |  |
| 6 | Darrowshire Strongguard (14002) | 375.7 |  |  |  | 375.7 | 375.3 | 375.6 | 331.0 | 348.6 | top, top shield |  |
| 7 | Antique Bulwark (281637) | 374.8 |  |  |  | 374.8 | 374.4 | 374.7 | 326.9 | 342.4 | top, top shield |  |
| 8 | Crest of Supremacy (10835) | 373.1 |  |  |  | 373.1 | 372.2 | 372.9 | 326.1 | 342.9 | top, top shield |  |
| 9 | Raptorscale Bulwark (280014) | 371.8 |  |  |  | 371.8 | 370.9 | 371.4 | 331.3 | 347.6 | top, top shield |  |
| 10 | Sacred Protector (16998) | 370.6 |  |  |  | 370.6 | 369.9 | 370.5 | 337.0 | 359.1 | top, top shield |  |
| 11 | Draconian Aegis of the Legion (22336) | 368.3 |  |  |  | 368.3 | 366.7 | 368.1 | 333.6 | 353.7 | top, top shield |  |
| 12 | Triumphant Shield of the Monkey (15687, suffix 614) | 366.5 |  |  |  | 366.5 | 366.3 | 366.5 | 325.0 | 347.0 | top |  |
| 13 | Masterwork Shield of the Monkey (10271, suffix 612) | 364.7 |  |  |  | 364.7 | 364.4 | 364.7 | 323.1 | 344.8 | top |  |
| 14 | Hyperion Shield of the Monkey (10367, suffix 612) | 364.7 |  |  |  | 364.7 | 364.4 | 364.7 | 323.1 | 344.8 | top |  |
| 15 | Exalted Shield of the Monkey (14982, suffix 612) | 364.7 |  |  |  | 364.7 | 364.4 | 364.7 | 323.1 | 344.8 | top |  |
| 16 | Rattlecage Buckler (14528) | 363.8 |  |  |  | 363.8 | 362.5 | 363.6 | 329.3 | 349.4 | top, top shield |  |
| 17 | Bloodfur Bulwark (280063) | 362.6 |  |  |  | 362.6 | 363.0 | 362.6 | 302.5 | 340.5 | top |  |
| 18 | Mercurial Guard of the Monkey (10158, suffix 612) | 360.1 |  |  |  | 360.1 | 359.8 | 360.1 | 318.8 | 340.3 | top |  |
| 19 | A Bigger Shield (260210) | 357.7 |  |  |  | 357.7 | 357.4 | 357.6 | 311.8 | 329.1 | top |  |
| 20 | Dreadguard's Protector (18756) | 357.7 |  |  |  | 357.7 | 356.6 | 357.7 | 324.5 | 344.6 | top |  |
| 21 | Intricately Runed Shield (18696) | 356.7 |  |  |  | 356.7 | 356.0 | 356.6 | 326.1 | 348.4 | top, top shield |  |
| 22 | Rhombeard Protector (13205) | 355.7 |  |  |  | 355.7 | 353.9 | 355.4 | 320.6 | 338.8 | top |  |
| 26 | Avalanchion's Stony Hide (18673) | 353.3 |  |  |  | 353.3 | 353.0 | 353.3 | 323.0 | 345.7 | top |  |
| 87 | Tome of Knowledge (13385) | 59.1 |  |  |  | 59.1 | 58.5 | 59.0 | 52.3 | 56.2 | top held |  |
| 88 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 58.0 |  |  |  | 58.0 | 58.1 | 58.0 | 48.5 | 53.3 | top held |  |
| 89 | Master's Rod of the Monkey (15942, suffix 614) | 58.0 |  |  |  | 58.0 | 58.1 | 58.0 | 48.5 | 53.3 | top held |  |
| 90 | Eternal Rod of the Monkey (15989, suffix 614) | 58.0 |  |  |  | 58.0 | 58.1 | 58.0 | 48.5 | 53.3 | top held |  |
| 91 | Skull of Burning Shadows (13524) | 26.7 |  |  |  | 26.7 | 55.6 | 26.1 | 25.8 | 25.0 | top held |  |
| 92 | Tome of the Darkspear Prophecy (272087) | 48.4 |  |  |  | 48.4 | 47.6 | 48.2 | 49.6 | 53.7 | top held |  |
| 93 | Scepter of Interminable Focus (22329) | 38.9 |  |  |  | 38.9 | 53.0 | 38.6 | 37.1 | 38.4 | top held |  |
| 94 | Elegant Scepter of the Monkey (15940, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top held |  |
| 95 | Bonecaster's Star of the Monkey (15986, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top held |  |
| 96 | Astral Orb of the Monkey (15987, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top held |  |
| 97 | Resplendent Orb of the Monkey (15988, suffix 611) | 52.7 |  |  |  | 52.7 | 52.8 | 52.7 | 44.1 | 48.4 | top held |  |
| 101 | Arachnidian Branch of Agility (15985, suffix 212) | 47.6 |  |  |  | 47.6 | 47.6 | 47.6 | 34.2 | 36.9 | top held |  |
| 106 | Tome of the Lost (22253) | 42.1 |  |  |  | 42.1 | 40.6 | 41.9 | 42.4 | 44.3 | top held |  |
| 116 | Book of the Dead (13353) | 33.6 |  |  |  | 33.6 | 33.0 | 33.4 | 33.5 | 35.7 | unvalued: unmodelled use |  |
| 132 | Furbolg Medicine Pouch (16768) | 18.7 |  |  |  | 18.7 | 18.8 | 18.7 | 19.7 | 22.1 | unvalued: unmodelled use |  |
| 152 | Lapidis Tankard of Tidesippe (4696) | -43.1 |  |  |  | -43.1 | -43.3 | -43.2 | -29.4 | -32.2 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 19.7 |  |  | 19.7 | 19.7 | 19.7 | 19.7 | 19.7 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

