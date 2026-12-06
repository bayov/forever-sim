# Shortlist: druid_bear_balanced

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `12927f98b095fd23e9f3`, in 1m59s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.8% (below 8% hit), Defense 320.0 (below 440 Defense).

Final set: hit 5.0% (below 8% hit), Defense 322.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 92.6599, Crit 38.8489, Dodge 20.5424, Hit 8.9203, Strength 3.5401, Agility 2.9424
- below 8% hit: Expertise 91.1797, Hit 72.3283, Crit 36.9122, Dodge 20.9276, Strength 3.3723, Agility 3.2288
- above 8% hit: Expertise 87.9047, Crit 39.0015, Dodge 22.4159, Strength 3.5476, Agility 3.0570, Defense 2.7679
- below 440 Defense: Expertise 93.0188, Crit 46.7485, Dodge 28.8620, Hit 13.3908, Agility 4.5315, Defense 4.0812
- above 440 Defense: Expertise 101.6959, Crit 44.9565, Dodge 23.4372, Hit 8.3746, Agility 4.1713, Defense 3.6656

## head (32 of 1231 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 180.8 |  |  |  | 180.8 | 309.9 | 168.3 | 187.3 | 160.1 | top, guide | yes |
| 2 | Outlaw's Collar (279253) | 285.2 |  |  |  | 285.2 | 291.6 | 291.1 | 309.4 | 278.6 | top, guide |  |
| 3 | Feralheart Cap (226792) | 275.2 |  |  | 13.5 | 288.7 | 289.6 | 292.7 | 300.6 | 278.0 | top, current |  |
| 4 | Feralheart Faceguard (226801) | 274.2 |  |  | 13.5 | 287.7 | 293.5 | 293.0 | 288.7 | 262.7 | top, guide |  |
| 5 | Warbear Helm (252485) | 269.7 |  |  |  | 269.7 | 274.3 | 274.9 | 273.0 | 247.3 | top, guide |  |
| 6 | Scarlet Executioner's Guise (284086) | 182.8 |  |  |  | 182.8 | 272.9 | 172.2 | 168.1 | 151.6 | top |  |
| 7 | Eye of Rend (12587) | 239.6 |  |  |  | 239.6 | 267.3 | 238.2 | 233.9 | 213.9 | top |  |
| 8 | Defias Enforcer's Mask (287019) | 260.9 |  |  |  | 260.9 | 259.0 | 258.4 | 244.8 | 238.9 | top, current: set not in the sim |  |
| 9 | Tattered Leather Hood (18698) | 172.1 |  |  |  | 172.1 | 241.0 | 168.4 | 175.4 | 150.1 | top, guide |  |
| 10 | Shadowcraft Cap (16707) | 209.2 |  |  | 19.3 | 228.5 | 235.0 | 233.1 | 241.0 | 218.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ghostshroud (11925) | 210.7 |  |  |  | 210.7 | 216.1 | 215.0 | 222.8 | 201.6 | top |  |
| 12 | Supreme Crown of the Tiger (15439, suffix 723) | 202.5 |  |  |  | 202.5 | 203.8 | 205.2 | 212.5 | 197.2 | top |  |
| 13 | Blue Suede Hat (252482) | 199.2 |  |  |  | 199.2 | 200.9 | 202.1 | 206.0 | 189.9 | top |  |
| 14 | Horns of Varrox (280076) | 203.5 |  |  |  | 203.5 | 201.3 | 205.7 | 184.3 | 169.4 | top |  |
| 15 | Bone Ring Helm (14539) | 198.5 |  |  |  | 198.5 | 204.3 | 202.7 | 193.9 | 171.6 | top, guide |  |
| 16 | Adventurer's Bandana of the Tiger (10261, suffix 720) | 194.8 |  |  |  | 194.8 | 196.0 | 197.4 | 203.5 | 188.7 | top |  |
| 17 | Mighty Helmet of the Tiger (10150, suffix 720) | 194.2 |  |  |  | 194.2 | 195.4 | 196.8 | 203.1 | 188.3 | top |  |
| 18 | Grand Crown of the Tiger (15193, suffix 720) | 194.2 |  |  |  | 194.2 | 195.4 | 196.8 | 203.1 | 188.3 | top |  |
| 19 | Ragefury Eyepatch (11735) | 200.5 |  |  |  | 200.5 | 196.1 | 202.2 | 197.1 | 181.7 | top |  |
| 20 | Nightshade Helmet of the Tiger (10226, suffix 720) | 193.0 |  |  |  | 193.0 | 194.2 | 195.6 | 202.2 | 187.6 | top |  |
| 21 | Felhide Cap (18325) | 187.5 |  |  |  | 187.5 | 193.1 | 191.7 | 199.6 | 177.7 | top |  |
| 22 | Shapeshifter's Helm (270117) | 174.9 |  |  |  | 174.9 | 184.5 | 179.1 | 194.8 | 173.4 | top |  |
| 23 | Peerless Headband of the Tiger (15430, suffix 717) | 185.3 |  |  |  | 185.3 | 186.4 | 187.8 | 193.2 | 179.1 | top |  |
| 24 | Feralheart Cowl (226773) | 170.0 |  |  | 13.5 | 183.5 | 182.1 | 185.4 | 169.0 | 152.8 | top |  |
| 26 | Feralheart Headdress (226786) | 168.4 |  |  | 13.5 | 182.0 | 180.8 | 183.9 | 167.6 | 151.1 | set partner |  |
| 28 | Praetorian Coif of the Tiger (15185, suffix 714) | 175.8 |  |  |  | 175.8 | 176.8 | 178.2 | 182.9 | 169.4 | top |  |
| 40 | Wildheart Cowl (16720) | 130.8 |  |  | 20.8 | 151.6 | 150.6 | 152.7 | 130.0 | 117.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Mask (16698) | 81.2 |  |  | 4.4 | 85.6 | 86.7 | 86.9 | 75.3 | 66.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Crown (16693) | 75.1 |  |  | 4.4 | 79.5 | 80.3 | 80.6 | 68.9 | 60.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Crown (16686) | 70.0 |  |  | 4.4 | 74.4 | 74.7 | 75.2 | 63.2 | 55.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Twilight Cultist Cowl (20408) | 37.8 |  |  |  | 37.8 | 37.4 | 38.1 | 28.0 | 23.9 | unvalued: set not in the sim |  |
| 113 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 113.6 |  |  |  | 113.6 | 118.8 | 116.7 | 145.4 | 135.3 | top, current | yes |
| 2 | Horn of Ve'han (275736) | 47.1 |  |  |  | 47.1 | 133.7 | 38.8 | 61.4 | 49.5 | top, current |  |
| 3 | Beads of Ogre Might (22150) | 63.9 |  |  |  | 63.9 | 126.4 | 57.0 | 69.5 | 62.3 | top, guide |  |
| 4 | Star of Mystaria (12103) | 27.7 |  |  |  | 27.7 | 111.0 | 18.4 | 34.0 | 25.3 | top |  |
| 5 | Pendant of Celerity (22340) | 38.3 |  |  |  | 38.3 | 104.6 | 32.0 | 58.7 | 50.1 | top |  |
| 6 | Everstaring Abomination Eye (284097) | 37.8 |  |  |  | 37.8 | 103.1 | 31.4 | 44.0 | 34.7 | top |  |
| 7 | Artifact Seeker's Pendant (277202) | 86.6 |  |  |  | 86.6 | 89.4 | 88.8 | 101.4 | 93.9 | top |  |
| 8 | Evil Eye Pendant (18381) | 62.6 |  |  |  | 62.6 | 70.9 | 65.2 | 96.5 | 88.2 | top, guide |  |
| 9 | Sentimental Locket (276740) | 33.7 |  |  |  | 33.7 | 95.9 | 26.2 | 38.4 | 33.4 | top |  |
| 10 | Sentinel's Medallion (19538) | 66.4 |  |  |  | 66.4 | 72.1 | 69.0 | 91.6 | 82.9 | top |  |
| 11 | Nacreous Shell Necklace (22403) | 27.3 |  |  |  | 27.3 | 91.5 | 20.4 | 32.4 | 25.2 | top |  |
| 12 | Mark of Fordring (15411) | 81.5 |  |  |  | 81.5 | 77.5 | 81.7 | 89.7 | 88.0 | top |  |
| 13 | Talisman of Evasion (13177) | 59.9 |  |  |  | 59.9 | 66.0 | 63.5 | 89.6 | 78.8 | top, guide |  |
| 14 | Prismatic Pendant of the Tiger (12048, suffix 698) | 68.4 |  |  |  | 68.4 | 69.4 | 69.6 | 84.5 | 81.0 | top |  |
| 14 | Prismatic Pendant of the Tiger (12048, suffix 697) | 67.8 |  |  |  | 67.8 | 69.2 | 69.1 | 85.5 | 81.6 | top |  |
| 15 | Vermilion Necklace of the Tiger (12027, suffix 696) | 64.8 |  |  |  | 64.8 | 66.0 | 66.0 | 81.0 | 77.5 | top |  |
| 16 | Granite Necklace of the Tiger (12036, suffix 696) | 64.8 |  |  |  | 64.8 | 66.0 | 66.0 | 81.0 | 77.5 | top |  |
| 17 | Verek's Collar (11755) | 65.3 |  |  |  | 65.3 | 67.4 | 68.2 | 79.0 | 70.1 | top |  |
| 18 | Jungle Necklace of the Tiger (12046, suffix 695) | 61.9 |  |  |  | 61.9 | 62.8 | 63.0 | 76.5 | 73.3 | top |  |
| 18 | Jungle Necklace of the Tiger (12046, suffix 694) | 61.3 |  |  |  | 61.3 | 62.6 | 62.5 | 77.4 | 73.9 | top |  |
| 19 | Emberfury Talisman (12929) | 67.9 |  |  |  | 67.9 | 66.1 | 68.9 | 75.4 | 70.3 | top |  |
| 20 | Sentinel's Medallion (19539) | 53.1 |  |  |  | 53.1 | 57.7 | 55.2 | 73.2 | 66.3 | top |  |
| 21 | Will of the Martyr (17044) | 71.4 |  |  |  | 71.4 | 70.5 | 72.4 | 73.1 | 69.9 | top |  |
| 22 | Selenium Chain of the Tiger (12025, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 23 | Quicksilver Pendant of the Tiger (12026, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 24 | Marble Necklace of the Tiger (12034, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 25 | Obsidian Pendant of the Tiger (12035, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 26 | Swamp Pendant of the Tiger (12045, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 27 | Imperial Jewel (11933) | 70.3 |  |  |  | 70.3 | 68.9 | 71.1 | 71.7 | 69.2 | top |  |
| 28 | Mark of Captivity (287024) | 62.3 |  |  |  | 62.3 | 65.5 | 63.9 | 71.1 | 65.5 | top |  |
| 31 | Abyssal War Beads (20695) | 66.2 |  |  |  | 66.2 | 66.8 | 67.6 | 68.4 | 63.5 | top |  |
| 32 | Stormpike Soldier's Pendant (19097) | 62.9 |  |  |  | 62.9 | 63.6 | 64.3 | 65.1 | 60.2 | top |  |
| 35 | Medallion of Grand Marshal Morris (13091) | 42.0 |  |  |  | 42.0 | 48.6 | 43.9 | 57.3 | 50.9 | guide |  |
| 59 | Lei of Lilies (1315) | 22.1 |  |  |  | 22.1 | 23.5 | 23.0 | 23.4 | 20.1 | unvalued: unmodelled use |  |

## shoulder (30 of 1092 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Leather Shoulders (20059) | 245.6 |  |  | 16.6 | 262.2 | 266.7 | 266.7 | 265.3 | 242.2 | top | yes |
| 2 | Theramore Pauldrons (271955) | 233.9 |  |  |  | 233.9 | 240.3 | 238.7 | 263.1 | 238.0 | top, current |  |
| 3 | Truestrike Shoulders (12927) | 152.5 |  |  |  | 152.5 | 246.2 | 142.6 | 140.6 | 121.5 | top, current |  |
| 4 | Highlander's Lizardhide Shoulders (20060) | 228.9 |  |  | 5.8 | 234.6 | 237.2 | 238.3 | 227.6 | 206.9 | top |  |
| 5 | Feralheart Pauldrons (226798) | 208.6 |  |  | 13.5 | 222.1 | 226.9 | 226.0 | 221.2 | 200.8 | top, guide |  |
| 6 | Death's Clutch (14503) | 172.0 |  |  |  | 172.0 | 211.5 | 169.9 | 171.1 | 152.9 | top |  |
| 7 | Feralheart Epaulets (226790) | 191.3 |  |  | 13.5 | 204.9 | 205.4 | 207.4 | 204.6 | 187.8 | top |  |
| 8 | Golden Mantle of the Dawn (19058) | 200.4 |  |  |  | 200.4 | 203.3 | 204.0 | 200.7 | 181.8 | top |  |
| 9 | Shadowcraft Spaulders (16708) | 162.9 |  |  | 19.3 | 182.2 | 201.5 | 184.4 | 199.3 | 179.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Feralheart Spaulders (226778) | 120.7 |  |  | 13.5 | 134.2 | 197.9 | 128.1 | 118.3 | 101.0 | top |  |
| 11 | Wyrmhide Spaulders (12082) | 100.9 |  |  |  | 100.9 | 194.3 | 90.1 | 90.1 | 75.3 | top |  |
| 12 | Flamescarred Shoulders (18374) | 189.2 |  |  |  | 189.2 | 189.9 | 192.1 | 187.2 | 170.2 | top |  |
| 13 | Dark Warder's Pauldrons (22241) | 177.8 |  |  |  | 177.8 | 181.0 | 180.9 | 187.0 | 170.7 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 169.3 |  |  |  | 169.3 | 176.3 | 173.2 | 186.4 | 166.3 | top |  |
| 15 | Spaulders of the Unseen (13116) | 158.1 |  |  |  | 158.1 | 164.4 | 161.7 | 173.6 | 155.1 | top |  |
| 16 | Stormshroud Shoulders (15058) | 161.8 |  |  | 7.6 | 169.4 | 168.6 | 172.9 | 167.5 | 148.1 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 17 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 162.8 |  |  |  | 162.8 | 163.6 | 165.0 | 166.7 | 153.9 | top |  |
| 18 | Supreme Shoulders of the Tiger (15441, suffix 708) | 162.8 |  |  |  | 162.8 | 163.6 | 165.0 | 166.7 | 153.9 | top |  |
| 19 | Defias Enforcer's Shoulderpads (276741) | 163.4 |  |  |  | 163.4 | 161.2 | 165.1 | 151.3 | 138.8 | top, unvalued: set not in the sim |  |
| 20 | Mighty Spaulders of the Tiger (10153, suffix 705) | 155.8 |  |  |  | 155.8 | 156.4 | 157.7 | 158.1 | 145.8 | top |  |
| 21 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 155.0 |  |  |  | 155.0 | 154.1 | 156.9 | 135.7 | 123.1 | top, guide |  |
| 22 | Nightshade Spaulders of the Tiger (10228, suffix 705) | 153.4 |  |  |  | 153.4 | 154.1 | 155.3 | 156.3 | 144.3 | top |  |
| 23 | Grand Shoulders of the Tiger (15693, suffix 705) | 152.8 |  |  |  | 152.8 | 153.5 | 154.7 | 155.9 | 143.9 | top |  |
| 24 | Peerless Shoulders of the Tiger (15432, suffix 705) | 152.2 |  |  |  | 152.2 | 152.9 | 154.1 | 155.5 | 143.5 | top |  |
| 43 | Feralheart Mantle (226785) | 111.0 |  |  | 13.5 | 124.5 | 125.0 | 125.9 | 104.2 | 91.6 | set partner |  |
| 45 | Wildheart Spaulders (16718) | 99.4 |  |  | 20.8 | 120.2 | 120.2 | 121.2 | 100.6 | 89.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Mantle (16701) | 73.5 |  |  | 4.4 | 77.9 | 79.1 | 79.2 | 69.0 | 60.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Magister's Mantle (16689) | 55.5 |  |  | 4.4 | 59.9 | 59.9 | 60.4 | 49.6 | 43.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Mantle (16695) | 49.9 |  |  | 4.4 | 54.3 | 54.0 | 54.6 | 43.8 | 38.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Twilight Cultist Mantle (20406) | 34.8 |  |  |  | 34.8 | 34.4 | 35.0 | 25.8 | 22.0 | unvalued: set not in the sim |  |

## back (32 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 100.3 |  |  |  | 100.3 | 162.3 | 93.7 | 98.9 | 88.4 | top, current | yes |
| 2 | Shifting Cloak (18511) | 117.2 |  |  |  | 117.2 | 123.3 | 121.9 | 146.1 | 128.8 | top |  |
| 3 | Stalwart Cloak (272415) | 79.8 |  |  |  | 79.8 | 145.2 | 74.0 | 75.4 | 61.7 | top, guide |  |
| 4 | Cloak of the Honor Guard (20073) | 125.0 |  |  |  | 125.0 | 125.0 | 126.8 | 127.0 | 118.4 | top |  |
| 5 | Cape of the Black Baron (13340) | 104.0 |  |  |  | 104.0 | 106.4 | 105.9 | 121.0 | 112.7 | top, current |  |
| 6 | Stoneskin Gargoyle Cape (13397) | 113.5 |  |  |  | 113.5 | 116.5 | 116.0 | 119.1 | 108.1 | top, guide |  |
| 7 | Shadow Prowler's Cloak (22269) | 94.2 |  |  |  | 94.2 | 99.7 | 96.9 | 113.7 | 102.1 | top |  |
| 8 | Predator's Shroud (287044) | 101.5 |  |  |  | 101.5 | 104.9 | 104.0 | 111.1 | 100.4 | top |  |
| 9 | Cloak of Flames (3475) | 48.8 |  |  |  | 48.8 | 110.8 | 41.5 | 43.9 | 35.0 | top |  |
| 10 | Chromatic Cloak (18509) | 106.8 |  |  |  | 106.8 | 104.2 | 108.1 | 105.9 | 96.5 | top |  |
| 11 | Fel Cape (279269) | 104.5 |  |  |  | 104.5 | 104.5 | 106.3 | 106.7 | 96.4 | top |  |
| 12 | Pale Moon Cloak (18734) | 87.7 |  |  |  | 87.7 | 106.6 | 86.7 | 84.0 | 75.7 | top |  |
| 13 | Shroud of Domination (22337) | 105.0 |  |  |  | 105.0 | 103.0 | 106.0 | 99.5 | 94.1 | top |  |
| 14 | Phantasmal Cloak (18689) | 104.0 |  |  |  | 104.0 | 103.5 | 105.5 | 95.8 | 88.4 | top |  |
| 15 | Arcanoweave Cloak (272411) | 41.1 |  |  |  | 41.1 | 103.9 | 33.7 | 38.0 | 30.1 | top |  |
| 16 | Blackveil Cape (11626) | 85.2 |  |  |  | 85.2 | 87.9 | 87.0 | 101.7 | 94.2 | top |  |
| 17 | Horseman's Unyielding Shroud (284100) | 99.6 |  |  |  | 99.6 | 99.1 | 101.0 | 94.8 | 87.7 | top, unvalued: set not in the sim |  |
| 18 | Master's Cloak of the Tiger (10249, suffix 696) | 88.3 |  |  |  | 88.3 | 89.2 | 89.6 | 98.3 | 92.2 | top |  |
| 19 | Adventurer's Cape of the Tiger (10258, suffix 696) | 88.3 |  |  |  | 88.3 | 89.2 | 89.6 | 98.3 | 92.2 | top |  |
| 20 | Masterwork Cape of the Tiger (10267, suffix 696) | 88.3 |  |  |  | 88.3 | 89.2 | 89.6 | 98.3 | 92.2 | top |  |
| 21 | Supreme Cape of the Tiger (15437, suffix 696) | 88.3 |  |  |  | 88.3 | 89.2 | 89.6 | 98.3 | 92.2 | top |  |
| 22 | Cloak of the Tidemistress (276737) | 64.7 |  |  |  | 64.7 | 98.2 | 62.4 | 60.2 | 50.2 | top |  |
| 23 | The Emperor's New Cape (11930) | 85.0 |  |  |  | 85.0 | 89.3 | 87.5 | 93.1 | 82.1 | top |  |
| 24 | Blisterbane Wrap (12552) | 74.2 |  |  |  | 74.2 | 78.7 | 76.4 | 92.4 | 83.4 | top |  |
| 25 | Stormpike Soldier's Cloak (19084) | 89.7 |  |  |  | 89.7 | 89.1 | 90.9 | 84.7 | 78.3 | top |  |
| 26 | Shadewood Cloak (18328) | 89.3 |  |  |  | 89.3 | 87.8 | 90.2 | 83.9 | 78.6 | top |  |
| 27 | High Councillor's Cloak of the Tiger (10138, suffix 693) | 81.2 |  |  |  | 81.2 | 82.0 | 82.4 | 89.8 | 84.1 | top |  |
| 29 | Mercurial Cloak of the Tiger (10159, suffix 693) | 81.2 |  |  |  | 81.2 | 82.0 | 82.4 | 89.8 | 84.1 | top |  |
| 30 | Eternal Cloak of the Tiger (14331, suffix 693) | 81.2 |  |  |  | 81.2 | 82.0 | 82.4 | 89.8 | 84.1 | top |  |
| 45 | Tattered Hakkari Cape (20219) | 86.5 |  |  |  | 86.5 | 85.7 | 87.5 | 81.5 | 75.5 | top |  |
| 49 | Redoubt Cloak (18495) | 78.9 |  |  |  | 78.9 | 84.7 | 81.3 | 83.9 | 73.1 | guide |  |
| 66 | Cloak of Warding (18413) | 65.4 |  |  |  | 65.4 | 68.5 | 66.7 | 58.1 | 50.9 | guide |  |

## chest (29 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 269.0 |  |  |  | 269.0 | 339.7 | 266.5 | 310.8 | 278.6 | top, current | yes |
| 2 | Timbermaw Tunic (252484) | 321.0 |  |  |  | 321.0 | 317.3 | 324.1 | 329.1 | 308.9 | top, current |  |
| 3 | Feralheart Armor (226804) | 306.1 |  |  | 13.5 | 319.7 | 326.1 | 325.4 | 315.9 | 286.4 | top, guide |  |
| 4 | Feralheart Tunic (226795) | 289.5 |  |  | 13.5 | 303.0 | 303.5 | 306.9 | 307.8 | 283.3 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 303.0 |  |  |  | 303.0 | 298.7 | 307.6 | 300.3 | 272.4 | top |  |
| 6 | Shadowcraft Tunic (16721) | 218.2 |  |  | 19.3 | 237.5 | 296.2 | 236.2 | 256.5 | 227.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Tombstone Breastplate (13944) | 251.4 |  |  |  | 251.4 | 246.0 | 253.5 | 241.9 | 223.1 | top |  |
| 8 | Songbird Blouse (13378) | 245.6 |  |  |  | 245.6 | 252.0 | 250.2 | 249.0 | 224.6 | top, guide |  |
| 9 | Cadaverous Armor (14637) | 234.2 |  |  | 12.4 | 246.6 | 242.3 | 249.2 | 225.8 | 208.9 | top |  |
| 10 | Defias Enforcer's Chest (287020) | 232.5 |  |  |  | 232.5 | 236.9 | 236.6 | 244.8 | 223.3 | top, unvalued: set not in the sim |  |
| 11 | Nightbrace Tunic (12603) | 239.2 |  |  |  | 239.2 | 235.8 | 241.7 | 221.6 | 204.2 | top |  |
| 12 | Mixologist's Tunic (12793) | 228.2 |  |  |  | 228.2 | 229.4 | 231.5 | 222.1 | 202.5 | top |  |
| 13 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 222.3 |  |  |  | 222.3 | 223.3 | 225.2 | 227.1 | 209.7 | top |  |
| 14 | Supreme Breastplate of the Tiger (15442, suffix 723) | 222.3 |  |  |  | 222.3 | 223.3 | 225.2 | 227.1 | 209.7 | top |  |
| 15 | Mighty Tunic of the Tiger (10151, suffix 723) | 221.1 |  |  |  | 221.1 | 222.1 | 224.0 | 226.3 | 209.0 | top |  |
| 16 | Nightshade Tunic of the Tiger (10220, suffix 723) | 219.3 |  |  |  | 219.3 | 220.4 | 222.1 | 224.9 | 207.8 | top |  |
| 17 | Ghansurok Hide Tunic (275708) | 204.7 |  |  |  | 204.7 | 212.3 | 209.2 | 220.1 | 196.0 | top |  |
| 18 | Robes of Dark Summons (280057) | 102.8 |  |  |  | 102.8 | 218.2 | 90.9 | 99.6 | 80.5 | top |  |
| 19 | Grand Breastplate of the Tiger (15195, suffix 720) | 211.6 |  |  |  | 211.6 | 212.6 | 214.3 | 215.9 | 199.3 | top |  |
| 20 | Peerless Armor of the Tiger (15433, suffix 720) | 210.4 |  |  |  | 210.4 | 211.4 | 213.1 | 215.0 | 198.6 | top |  |
| 21 | Stormshroud Armor (15056) | 196.2 |  |  | 7.6 | 203.8 | 199.1 | 206.5 | 202.3 | 182.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Wanderer's Armor of the Tiger (10105, suffix 717) | 202.7 |  |  |  | 202.7 | 203.6 | 205.3 | 206.1 | 190.1 | top |  |
| 33 | Feralheart Embrace (226783) | 172.0 |  |  | 13.5 | 185.5 | 186.5 | 187.9 | 151.6 | 132.7 | set partner |  |
| 39 | Feralheart Vest (226776) | 159.4 |  |  | 13.5 | 172.9 | 174.1 | 174.4 | 146.4 | 127.1 | set partner |  |
| 43 | Wildheart Vest (16706) | 137.0 |  |  | 20.8 | 157.8 | 158.0 | 159.3 | 131.0 | 115.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Robe (16700) | 100.9 |  |  | 4.4 | 105.3 | 107.4 | 106.8 | 93.5 | 80.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Robe (16690) | 85.9 |  |  | 4.4 | 90.3 | 91.0 | 91.4 | 76.9 | 67.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Robes (16688) | 78.6 |  |  | 4.4 | 83.0 | 83.0 | 83.8 | 68.9 | 60.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Twilight Cultist Robe (20407) | 46.3 |  |  |  | 46.3 | 45.7 | 46.5 | 34.2 | 29.2 | unvalued: set not in the sim |  |

## wrist (30 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Forest Stalker's Bracers (19587) | 164.3 |  |  |  | 164.3 | 168.4 | 167.6 | 182.4 | 167.4 | top |  |
| 2 | Blackmist Armguards (12966) | 101.8 |  |  |  | 101.8 | 165.7 | 95.8 | 96.1 | 81.8 | top, current | yes |
| 3 | Forest Stalker's Bracers (19589) | 142.5 |  |  |  | 142.5 | 146.3 | 145.4 | 159.0 | 145.7 | top |  |
| 4 | Feralheart Wristguards (226796) | 134.1 |  |  | 13.5 | 147.6 | 151.0 | 150.3 | 149.8 | 136.4 | top, guide |  |
| 5 | Feralheart Bands (226788) | 127.2 |  |  | 13.5 | 140.7 | 141.8 | 142.6 | 142.0 | 131.3 | top |  |
| 6 | Bracers of the Eclipse (18375) | 134.5 |  |  |  | 134.5 | 136.2 | 136.7 | 139.9 | 128.5 | top |  |
| 7 | Shadowcraft Bracers (16710) | 102.4 |  |  | 19.3 | 121.7 | 126.5 | 124.3 | 135.3 | 123.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Wristguards of Renown (22204) | 128.0 |  |  |  | 128.0 | 130.2 | 130.4 | 133.9 | 122.2 | top |  |
| 9 | Yeti Hide Bracers (19113) | 125.8 |  |  |  | 125.8 | 128.3 | 128.2 | 128.4 | 116.0 | top |  |
| 10 | Deepfury Bracers (13120) | 108.7 |  |  |  | 108.7 | 112.3 | 111.0 | 122.3 | 111.1 | top |  |
| 11 | Cinderhide Armsplints of the Tiger (11764, suffix 693) | 115.0 |  |  |  | 115.0 | 114.2 | 116.5 | 116.3 | 107.5 | top |  |
| 12 | Warpwood Bracers (270124) | 107.5 |  |  |  | 107.5 | 108.1 | 108.9 | 112.5 | 104.4 | top |  |
| 13 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 105.7 |  |  |  | 105.7 | 106.4 | 107.1 | 111.2 | 103.2 | top |  |
| 14 | Wild Wristguards (275739) | 110.1 |  |  |  | 110.1 | 108.2 | 111.1 | 99.7 | 92.6 | top |  |
| 15 | Mighty Armsplints of the Tiger (10147, suffix 696) | 105.1 |  |  |  | 105.1 | 105.8 | 106.5 | 110.7 | 102.9 | top |  |
| 16 | Supreme Bracers of the Tiger (15436, suffix 696) | 105.1 |  |  |  | 105.1 | 105.8 | 106.5 | 110.7 | 102.9 | top |  |
| 17 | Malefic Bracers (18700) | 101.8 |  |  |  | 101.8 | 106.4 | 104.4 | 105.1 | 92.1 | top, guide |  |
| 18 | Blue Suede Bracers (252559) | 104.9 |  |  |  | 104.9 | 104.1 | 106.1 | 100.3 | 93.0 | top |  |
| 19 | Tattered Explorer's Cuffs (287039) | 102.9 |  |  |  | 102.9 | 102.9 | 104.4 | 93.3 | 84.3 | top |  |
| 20 | Nightshade Armguards of the Tiger (10223, suffix 693) | 98.0 |  |  |  | 98.0 | 98.6 | 99.3 | 102.2 | 94.7 | top |  |
| 21 | Grand Armguards of the Tiger (15188, suffix 693) | 97.4 |  |  |  | 97.4 | 98.0 | 98.7 | 101.7 | 94.4 | top |  |
| 22 | Magistrate's Cuffs (18726) | 95.8 |  |  |  | 95.8 | 101.3 | 98.2 | 96.4 | 83.8 | top |  |
| 23 | Peerless Bracers of the Tiger (15425, suffix 693) | 96.2 |  |  |  | 96.2 | 96.8 | 97.5 | 100.9 | 93.6 | top |  |
| 24 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 95.6 |  |  |  | 95.6 | 96.2 | 96.9 | 100.4 | 93.2 | top |  |
| 35 | Wildheart Bracers (16714) | 62.3 |  |  | 20.8 | 83.1 | 81.4 | 83.2 | 71.4 | 67.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Feralheart Wraps (226775) | 68.0 |  |  | 13.5 | 81.5 | 81.8 | 82.4 | 69.6 | 62.0 | set partner |  |
| 38 | Feralheart Bindings (226782) | 67.3 |  |  | 13.5 | 80.8 | 81.2 | 81.7 | 69.1 | 61.4 | set partner |  |
| 59 | Dreadmist Bracers (16703) | 45.3 |  |  | 4.4 | 49.7 | 50.7 | 50.6 | 45.0 | 39.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Devout Bracers (16697) | 38.1 |  |  | 4.4 | 42.5 | 43.1 | 43.2 | 37.6 | 33.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Magister's Bindings (16683) | 36.3 |  |  | 4.4 | 40.7 | 41.2 | 40.9 | 35.7 | 30.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1147 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Gloves (271948) | 225.7 |  |  |  | 225.7 | 232.8 | 230.6 | 251.6 | 229.0 | top | yes |
| 2 | Devilsaur Gauntlets (15063) | 166.7 |  |  | 78.9 | 245.5 | 241.9 | 246.9 | 238.8 | 227.5 | top, current |  |
| 3 | Feralheart Grips (226802) | 196.9 |  |  | 13.5 | 210.4 | 216.2 | 215.7 | 225.2 | 202.5 | top, guide |  |
| 4 | Theramore Gloves (271949) | 194.7 |  |  |  | 194.7 | 200.5 | 198.8 | 216.2 | 197.0 | top |  |
| 5 | Timbermaw Brawlers (19049) | 199.9 |  |  |  | 199.9 | 200.8 | 202.8 | 207.1 | 192.3 | top, current |  |
| 6 | Shadowcraft Gloves (16712) | 158.3 |  |  | 19.3 | 177.6 | 180.7 | 180.5 | 184.9 | 169.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Feralheart Fists (226793) | 165.7 |  |  | 13.5 | 179.2 | 181.0 | 181.7 | 182.5 | 168.1 | top |  |
| 8 | Stormshroud Gloves (21278) | 113.3 |  |  | 7.6 | 120.8 | 181.5 | 113.8 | 116.1 | 102.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 9 | Panic Hands (260211) | 173.3 |  |  |  | 173.3 | 176.0 | 176.4 | 180.3 | 165.0 | top |  |
| 10 | Quickdraw Gloves (18377) | 165.6 |  |  |  | 165.6 | 171.3 | 169.5 | 176.5 | 157.8 | top |  |
| 11 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 173.1 |  |  |  | 173.1 | 174.6 | 175.6 | 176.1 | 162.5 | top |  |
| 11 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 173.7 |  |  |  | 173.7 | 174.8 | 176.1 | 175.1 | 161.9 | top, guide |  |
| 12 | Cadaverous Gloves (14640) | 161.0 |  |  | 12.4 | 173.3 | 170.5 | 174.7 | 157.0 | 146.8 | top |  |
| 13 | Gargoyle Slashers (13957) | 165.3 |  |  |  | 165.3 | 162.6 | 166.9 | 158.2 | 145.6 | top |  |
| 14 | Gordok's Gloves (18368) | 152.1 |  |  |  | 152.1 | 153.2 | 154.4 | 158.5 | 143.4 | top |  |
| 15 | Skul's Fingerbone Claws (13395) | 155.2 |  |  |  | 155.2 | 152.5 | 156.5 | 140.2 | 130.2 | top |  |
| 16 | Adventurer's Gloves of the Tiger (10260, suffix 706) | 147.3 |  |  |  | 147.3 | 148.4 | 149.3 | 154.2 | 142.8 | top |  |
| 16 | Adventurer's Gloves of the Tiger (10260, suffix 707) | 147.9 |  |  |  | 147.9 | 148.5 | 149.8 | 153.3 | 142.2 | top |  |
| 17 | Supreme Gloves of the Tiger (15438, suffix 706) | 147.3 |  |  |  | 147.3 | 148.4 | 149.3 | 154.2 | 142.8 | top |  |
| 17 | Supreme Gloves of the Tiger (15438, suffix 707) | 147.9 |  |  |  | 147.9 | 148.5 | 149.8 | 153.3 | 142.2 | top |  |
| 18 | Plaguebat Fur Gloves (18744) | 141.9 |  |  |  | 141.9 | 149.1 | 145.4 | 154.0 | 136.3 | top |  |
| 19 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 145.5 |  |  |  | 145.5 | 146.6 | 147.5 | 152.9 | 141.6 | top |  |
| 19 | Mighty Gauntlets of the Tiger (10149, suffix 707) | 146.1 |  |  |  | 146.1 | 146.7 | 148.0 | 151.9 | 141.1 | top |  |
| 20 | Grimm's Packing Gloves (276395) | 84.7 |  |  |  | 84.7 | 150.6 | 79.1 | 83.7 | 68.7 | top |  |
| 21 | Blight Leather Gloves (15708) | 140.9 |  |  |  | 140.9 | 143.7 | 143.4 | 148.1 | 134.7 | top |  |
| 22 | Grand Gauntlets of the Tiger (15192, suffix 705) | 141.9 |  |  |  | 141.9 | 142.8 | 143.9 | 147.9 | 137.1 | top |  |
| 23 | Nightshade Gloves of the Tiger (10225, suffix 705) | 141.3 |  |  |  | 141.3 | 142.2 | 143.2 | 147.5 | 136.7 | top |  |
| 24 | Peerless Gloves of the Tiger (15429, suffix 705) | 140.7 |  |  |  | 140.7 | 141.6 | 142.6 | 147.0 | 136.3 | top |  |
| 26 | Dreadmist Wraps (16705) | 69.7 |  |  | 4.4 | 74.1 | 138.8 | 67.7 | 71.6 | 59.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Feralheart Hands (226777) | 94.9 |  |  | 13.5 | 108.4 | 108.8 | 109.7 | 92.3 | 81.9 | set partner |  |
| 50 | Feralheart Gauntlets (226784) | 89.7 |  |  | 13.5 | 103.3 | 103.7 | 104.4 | 87.1 | 77.0 | set partner |  |
| 65 | Wildheart Gloves (16717) | 64.5 |  |  | 20.8 | 85.3 | 84.4 | 85.6 | 68.4 | 61.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Gloves (16684) | 51.7 |  |  | 4.4 | 56.1 | 56.6 | 56.8 | 48.3 | 42.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Devout Gloves (16692) | 50.9 |  |  | 4.4 | 55.3 | 55.8 | 56.0 | 47.7 | 41.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 955 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifter's Belt (272396) | 207.2 |  |  |  | 207.2 | 212.5 | 211.3 | 230.8 | 211.9 | top, current | yes |
| 2 | Feralheart Girdle (226789) | 157.7 |  |  | 13.5 | 171.3 | 217.4 | 168.4 | 175.5 | 158.3 | top, guide |  |
| 3 | Feralheart Waistguard (226797) | 185.3 |  |  | 13.5 | 198.8 | 205.3 | 202.7 | 209.9 | 191.2 | top, guide |  |
| 4 | Might of the Timbermaw (19044) | 191.5 |  |  |  | 191.5 | 192.5 | 194.3 | 200.9 | 187.0 | top |  |
| 5 | Highlander's Leather Girdle (20045) | 178.7 |  |  | 16.6 | 195.3 | 191.2 | 196.7 | 186.4 | 175.1 | top |  |
| 6 | Shadowcraft Belt (16713) | 151.1 |  |  | 19.3 | 170.4 | 173.6 | 173.2 | 179.6 | 165.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Cadaverous Belt (14636) | 160.8 |  |  | 12.4 | 173.2 | 171.3 | 175.6 | 164.2 | 151.4 | top |  |
| 8 | Girdle of Beastial Fury (11686) | 169.1 |  |  |  | 169.1 | 169.6 | 171.2 | 165.7 | 154.3 | top |  |
| 9 | Serpentine Sash (13118) | 159.5 |  |  |  | 159.5 | 163.3 | 162.7 | 169.4 | 153.9 | top |  |
| 10 | Cloudrunner Girdle (13252) | 162.4 |  |  |  | 162.4 | 164.0 | 164.9 | 164.8 | 152.1 | top, guide |  |
| 11 | Belt of the Trickster (22325) | 143.1 |  |  |  | 143.1 | 149.9 | 146.7 | 164.0 | 146.8 | top |  |
| 12 | Stormpike Leather Girdle (19093) | 158.9 |  |  |  | 158.9 | 161.3 | 161.7 | 162.1 | 147.5 | top |  |
| 13 | Frostbite Girdle (14502) | 147.0 |  |  |  | 147.0 | 152.2 | 150.4 | 157.6 | 140.9 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 145.7 |  |  |  | 145.7 | 147.7 | 149.3 | 156.4 | 138.6 | top |  |
| 15 | Dinosaur Hide Belt (287040) | 148.8 |  |  |  | 148.8 | 154.4 | 152.4 | 150.6 | 132.7 | top, guide |  |
| 16 | Adventurer's Belt of the Tiger (10259, suffix 706) | 140.7 |  |  |  | 140.7 | 141.9 | 142.7 | 149.3 | 138.6 | top |  |
| 16 | Adventurer's Belt of the Tiger (10259, suffix 707) | 141.3 |  |  |  | 141.3 | 142.0 | 143.2 | 148.4 | 138.0 | top |  |
| 17 | Supreme Sash of the Tiger (15434, suffix 707) | 140.7 |  |  |  | 140.7 | 141.4 | 142.6 | 147.9 | 137.6 | top |  |
| 17 | Supreme Sash of the Tiger (15434, suffix 706) | 140.1 |  |  |  | 140.1 | 141.3 | 142.1 | 148.9 | 138.2 | top |  |
| 18 | Veilpiercer Girdle (280070) | 134.5 |  |  |  | 134.5 | 142.9 | 138.0 | 146.6 | 129.4 | top |  |
| 19 | Highlander's Leather Girdle (20115) | 144.2 |  |  |  | 144.2 | 141.1 | 145.4 | 137.5 | 127.5 | top |  |
| 20 | Mighty Girdle of the Tiger (10145, suffix 705) | 135.9 |  |  |  | 135.9 | 136.8 | 137.8 | 143.5 | 133.3 | top |  |
| 21 | Nightshade Girdle of the Tiger (10221, suffix 705) | 134.7 |  |  |  | 134.7 | 135.7 | 136.6 | 142.6 | 132.5 | top |  |
| 22 | Nagmara's Whipping Belt (11866) | 136.8 |  |  |  | 136.8 | 141.8 | 139.5 | 137.8 | 123.7 | top |  |
| 23 | Feralheart Sash (226772) | 126.2 |  |  | 13.5 | 139.7 | 138.1 | 141.0 | 132.3 | 120.8 | top |  |
| 27 | Highlander's Lizardhide Girdle (20046) | 124.4 |  |  | 5.8 | 130.1 | 128.4 | 131.2 | 119.9 | 108.8 | set partner |  |
| 35 | Hivethrasher's Girdle (275614) | 123.4 |  |  |  | 123.4 | 127.6 | 126.3 | 122.5 | 107.1 | guide |  |
| 48 | Feralheart Cord (226780) | 90.5 |  |  | 13.5 | 104.1 | 104.7 | 105.3 | 89.0 | 78.6 | set partner |  |
| 54 | Wildheart Belt (16716) | 78.1 |  |  | 20.8 | 98.9 | 99.2 | 99.8 | 84.7 | 75.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Dreadmist Belt (16702) | 53.5 |  |  | 4.4 | 57.9 | 58.8 | 58.8 | 51.6 | 45.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Belt (16685) | 44.8 |  |  | 4.4 | 49.2 | 49.4 | 49.6 | 42.0 | 37.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Belt (16696) | 39.0 |  |  | 4.4 | 43.4 | 43.3 | 43.7 | 35.8 | 31.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (29 of 1294 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Leather Pants (22749) | 294.4 |  |  |  | 294.4 | 303.2 | 300.9 | 320.5 | 287.7 | top | yes |
| 2 | Devilsaur Leggings (15062) | 229.9 |  |  | 78.9 | 308.7 | 303.9 | 310.6 | 295.6 | 280.4 | top, current |  |
| 3 | Feralheart Legguards (226799) | 272.1 |  |  | 13.5 | 285.6 | 293.8 | 291.1 | 292.3 | 264.8 | top, guide |  |
| 4 | Sentinel's Lizardhide Pants (22750) | 278.2 |  |  |  | 278.2 | 279.1 | 282.1 | 265.4 | 242.5 | top |  |
| 5 | Plaguehound Leggings (18736) | 208.6 |  |  |  | 208.6 | 280.7 | 205.8 | 238.1 | 209.4 | top |  |
| 6 | Blademaster Leggings (12963) | 220.7 |  |  |  | 220.7 | 280.0 | 217.7 | 225.9 | 198.3 | top |  |
| 7 | Warbear Woolies (15065) | 264.1 |  |  |  | 264.1 | 265.2 | 267.9 | 272.8 | 253.4 | top, current |  |
| 8 | Cadaverous Leggings (14638) | 225.7 |  |  | 12.4 | 238.1 | 235.7 | 241.3 | 221.7 | 203.5 | top |  |
| 9 | Defias Enforcer's Legguards (276746) | 173.1 |  |  |  | 173.1 | 239.0 | 168.5 | 184.3 | 161.6 | top, unvalued: set not in the sim |  |
| 10 | Feralheart Trousers (226791) | 220.9 |  |  | 13.5 | 234.4 | 235.6 | 237.6 | 227.3 | 208.0 | top |  |
| 11 | Warstrife Leggings (11821) | 223.5 |  |  |  | 223.5 | 230.5 | 229.5 | 233.5 | 206.1 | top, guide |  |
| 12 | Shadowcraft Pants (16709) | 194.7 |  |  | 19.3 | 214.0 | 222.1 | 218.6 | 232.1 | 208.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Adventurer's Legguards of the Tiger (10262, suffix 723) | 208.5 |  |  |  | 208.5 | 209.7 | 211.3 | 216.9 | 201.0 | top |  |
| 14 | Mighty Leggings of the Tiger (10152, suffix 723) | 207.3 |  |  |  | 207.3 | 208.5 | 210.1 | 216.0 | 200.3 | top |  |
| 15 | Supreme Leggings of the Tiger (15440, suffix 723) | 207.3 |  |  |  | 207.3 | 208.5 | 210.1 | 216.0 | 200.3 | top |  |
| 16 | Leggings of Freedom and Sorrow (270115) | 191.2 |  |  |  | 191.2 | 201.8 | 196.1 | 208.9 | 184.9 | top |  |
| 17 | Nightshade Leggings of the Tiger (10227, suffix 720) | 199.6 |  |  |  | 199.6 | 200.7 | 202.2 | 207.1 | 191.8 | top |  |
| 18 | Grand Legguards of the Tiger (15194, suffix 720) | 198.4 |  |  |  | 198.4 | 199.5 | 201.0 | 206.2 | 191.0 | top |  |
| 19 | Traveler's Leggings (8300) | 191.3 |  |  |  | 191.3 | 192.3 | 193.8 | 197.6 | 182.9 | top |  |
| 20 | Peerless Leggings of the Tiger (15431, suffix 717) | 190.1 |  |  |  | 190.1 | 191.1 | 192.6 | 196.7 | 182.1 | top |  |
| 21 | Wanderer's Leggings of the Tiger (10112, suffix 717) | 188.9 |  |  |  | 188.9 | 190.0 | 191.4 | 195.8 | 181.4 | top |  |
| 22 | Unbridled Leggings (18298) | 186.9 |  |  |  | 186.9 | 191.7 | 190.2 | 180.6 | 161.9 | top |  |
| 23 | Stormshroud Pants (15057) | 181.1 |  |  | 7.6 | 188.7 | 184.2 | 191.4 | 191.2 | 173.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 24 | Wildheart Kilt (16719) | 166.7 |  |  | 20.8 | 187.5 | 186.0 | 189.1 | 165.4 | 151.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Feralheart Pants (226787) | 133.0 |  |  | 13.5 | 146.5 | 147.2 | 148.2 | 122.7 | 107.6 | set partner |  |
| 55 | Feralheart Kilt (226779) | 132.3 |  |  | 13.5 | 145.8 | 146.0 | 147.4 | 121.7 | 107.3 | set partner |  |
| 60 | Magister's Leggings (16687) | 83.1 |  |  | 4.4 | 87.5 | 145.4 | 81.8 | 80.4 | 67.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Leggings (16699) | 82.8 |  |  | 4.4 | 87.2 | 88.5 | 88.7 | 76.6 | 67.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Skirt (16694) | 75.2 |  |  | 4.4 | 79.6 | 80.5 | 80.8 | 68.6 | 59.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1086 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 234.8 |  |  |  | 234.8 | 239.0 | 239.1 | 239.8 | 217.1 | top, current | yes |
| 2 | Feralheart Treads (226803) | 205.2 |  |  | 13.5 | 218.7 | 223.2 | 222.7 | 218.0 | 197.5 | top, guide |  |
| 3 | Highlander's Leather Boots (20052) | 178.9 |  |  | 16.6 | 195.5 | 199.3 | 199.0 | 195.3 | 177.1 | top |  |
| 4 | Shadowcraft Boots (16711) | 153.6 |  |  | 19.3 | 172.9 | 198.4 | 174.3 | 190.8 | 171.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Feralheart Walkers (226794) | 180.9 |  |  | 13.5 | 194.5 | 196.3 | 197.2 | 193.5 | 177.2 | top |  |
| 6 | Dunestalker's Boots (20715) | 182.7 |  |  |  | 182.7 | 187.2 | 186.3 | 195.5 | 177.6 | top |  |
| 7 | Boots of Ferocity (22472) | 184.7 |  |  |  | 184.7 | 189.6 | 188.1 | 191.1 | 173.5 | top, guide |  |
| 8 | Dawn Treaders (19052) | 181.6 |  |  |  | 181.6 | 185.9 | 185.3 | 188.6 | 170.3 | top |  |
| 9 | Ash Covered Boots (18716) | 166.6 |  |  |  | 166.6 | 173.3 | 171.8 | 183.1 | 159.8 | top, guide |  |
| 10 | Swiftwalker Boots (12553) | 166.4 |  |  |  | 166.4 | 171.9 | 169.9 | 182.9 | 165.3 | top |  |
| 11 | Mongoose Boots (18506) | 159.8 |  |  |  | 159.8 | 166.8 | 163.6 | 178.7 | 159.7 | top |  |
| 12 | Highlander's Lizardhide Boots (20053) | 167.8 |  |  | 5.8 | 173.6 | 176.1 | 176.5 | 166.6 | 149.9 | top |  |
| 13 | Cadaverous Walkers (14641) | 160.8 |  |  | 12.4 | 173.2 | 173.4 | 175.6 | 155.8 | 141.1 | top, guide |  |
| 14 | Apprentice's Protective Treads (280078) | 165.2 |  |  |  | 165.2 | 167.3 | 168.1 | 174.6 | 157.7 | top |  |
| 15 | Pads of the Dread Wolf (13210) | 166.4 |  |  |  | 166.4 | 164.5 | 168.2 | 150.6 | 138.6 | top |  |
| 16 | Shadefiend Boots (11675) | 162.2 |  |  |  | 162.2 | 164.7 | 165.0 | 164.6 | 149.3 | top |  |
| 17 | Supreme Shoes of the Tiger (15435, suffix 708) | 156.8 |  |  |  | 156.8 | 157.7 | 158.9 | 162.2 | 150.2 | top |  |
| 18 | Coal Miner Boots (18043) | 158.6 |  |  |  | 158.6 | 160.7 | 161.3 | 149.5 | 134.0 | top |  |
| 19 | Hivethrasher's Boots (275615) | 146.8 |  |  |  | 146.8 | 152.8 | 150.2 | 160.3 | 142.8 | top |  |
| 20 | Ravasaur Hide Footpads (279905) | 154.5 |  |  |  | 154.5 | 157.9 | 156.9 | 147.3 | 132.2 | top |  |
| 21 | Adventurer's Boots of the Tiger (10257, suffix 705) | 149.8 |  |  |  | 149.8 | 150.5 | 151.7 | 153.7 | 142.0 | top |  |
| 22 | Highlander's Leather Boots (20112) | 150.1 |  |  |  | 150.1 | 153.6 | 153.1 | 151.2 | 135.7 | top |  |
| 23 | Swiftfoot Treads (15861) | 145.8 |  |  |  | 145.8 | 150.0 | 148.8 | 153.1 | 137.2 | top |  |
| 24 | Mighty Boots of the Tiger (10146, suffix 705) | 148.6 |  |  |  | 148.6 | 149.3 | 150.5 | 152.8 | 141.3 | top |  |
| 25 | Grand Boots of the Tiger (15189, suffix 705) | 148.0 |  |  |  | 148.0 | 148.7 | 149.9 | 152.3 | 140.9 | top |  |
| 29 | Defias Enforcer's Prowlers (287021) | 144.6 |  |  |  | 144.6 | 143.9 | 146.5 | 130.6 | 118.6 | unvalued: set not in the sim |  |
| 46 | Feralheart Galoshes (226774) | 107.3 |  |  | 13.5 | 120.8 | 121.0 | 122.1 | 101.6 | 90.0 | set partner |  |
| 48 | Feralheart Sandals (226781) | 103.2 |  |  | 13.5 | 116.7 | 117.1 | 118.0 | 97.7 | 86.0 | set partner |  |
| 51 | Wildheart Boots (16715) | 92.8 |  |  | 20.8 | 113.6 | 114.0 | 114.8 | 96.5 | 85.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Dreadmist Sandals (16704) | 75.3 |  |  | 4.4 | 79.7 | 81.5 | 81.4 | 72.5 | 63.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Devout Sandals (16691) | 56.4 |  |  | 4.4 | 60.8 | 61.5 | 61.7 | 52.5 | 45.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Magister's Boots (16682) | 53.6 |  |  | 4.4 | 58.0 | 58.2 | 58.6 | 49.1 | 43.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Stormcloth Boots (10039) | 51.2 |  |  |  | 51.2 | 52.3 | 52.3 | 45.5 | 39.3 | unvalued: set not in the sim |  |

## finger (37 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 153.9 |  |  |  | 153.9 | 159.5 | 151.7 | 168.1 | 167.5 | top, guide | yes |
| 2 | Watcher's Signet of Vigilance (275980) | 149.4 |  |  |  | 149.4 | 154.7 | 147.1 | 163.4 | 163.5 | top, current | yes |
| 3 | Warden's Signet of Ferocity (275981) | 95.8 |  |  |  | 95.8 | 158.6 | 89.7 | 102.6 | 93.0 | top |  |
| 4 | Tracker's Signet of Vigilance (275975) | 142.3 |  |  |  | 142.3 | 146.8 | 139.7 | 154.6 | 155.8 | top, current |  |
| 5 | Don Julio's Band (19325) | 93.0 |  |  |  | 93.0 | 154.8 | 86.6 | 106.8 | 96.8 | top, guide |  |
| 6 | Watcher's Signet of Ferocity (275976) | 87.1 |  |  |  | 87.1 | 150.0 | 80.8 | 93.6 | 84.4 | top |  |
| 7 | Initiate's Signet of Vigilance (275971) | 130.8 |  |  |  | 130.8 | 134.1 | 127.7 | 141.1 | 144.0 | top |  |
| 8 | Cutthroat's Signet (272408) | 67.9 |  |  |  | 67.9 | 136.5 | 62.7 | 95.7 | 83.0 | top, current |  |
| 9 | Tracker's Signet of Ferocity (275972) | 72.8 |  |  |  | 72.8 | 135.9 | 66.3 | 79.0 | 70.4 | top |  |
| 10 | Initiate's Signet of Ferocity (275968) | 64.0 |  |  |  | 64.0 | 127.2 | 57.4 | 70.0 | 61.8 | top |  |
| 11 | Blackstone Ring (17713) | 55.1 |  |  |  | 55.1 | 117.8 | 48.2 | 60.6 | 53.6 | top |  |
| 12 | Protector's Band (19514) | 92.7 |  |  |  | 92.7 | 94.9 | 94.7 | 111.5 | 105.0 | top, current |  |
| 13 | Myrmidon's Signet (2246) | 97.4 |  |  |  | 97.4 | 100.0 | 99.8 | 111.0 | 103.0 | top |  |
| 14 | Venomvessel Ring (280015) | 34.2 |  |  |  | 34.2 | 105.5 | 26.9 | 40.6 | 31.4 | top |  |
| 15 | Tarnished Elven Ring (18500) | 38.3 |  |  |  | 38.3 | 104.6 | 32.0 | 58.7 | 50.1 | top |  |
| 16 | Magma Forged Band (22255) | 75.7 |  |  |  | 75.7 | 78.9 | 77.7 | 95.9 | 89.3 | top |  |
| 17 | Drakeclaw Band of the Tiger (10795, suffix 694) | 71.9 |  |  |  | 71.9 | 75.5 | 73.6 | 93.7 | 88.5 | top |  |
| 17 | Drakeclaw Band of the Tiger (10795, suffix 695) | 72.5 |  |  |  | 72.5 | 75.6 | 74.1 | 92.8 | 87.9 | top |  |
| 18 | Rune Band of Wizardry (22339) | 27.7 |  |  |  | 27.7 | 92.0 | 20.9 | 33.1 | 25.8 | top |  |
| 19 | Protector's Band (19516) | 75.2 |  |  |  | 75.2 | 77.0 | 76.9 | 90.6 | 85.5 | top |  |
| 20 | Magni's Will (12548) | 81.5 |  |  |  | 81.5 | 79.5 | 82.4 | 90.6 | 86.2 | top |  |
| 21 | Queen Guard's Royal Seal (284282) | 75.8 |  |  |  | 75.8 | 77.1 | 77.4 | 89.6 | 84.9 | top |  |
| 22 | Innervating Band (18701) | 64.2 |  |  |  | 64.2 | 69.8 | 66.7 | 89.2 | 80.8 | top |  |
| 23 | Opal Ring of the Tiger (11980, suffix 699) | 71.3 |  |  |  | 71.3 | 72.6 | 72.7 | 89.1 | 85.2 | top |  |
| 24 | Ring of Awareness (272409) | 74.4 |  |  |  | 74.4 | 79.5 | 76.4 | 88.8 | 81.9 | top, guide |  |
| 25 | Painweaver Band (13098) | 78.6 |  |  |  | 78.6 | 77.0 | 79.5 | 87.8 | 83.1 | top |  |
| 26 | Ezra's Seal of Authenticity (276396) | 76.8 |  |  |  | 76.8 | 78.9 | 79.2 | 87.1 | 79.2 | top |  |
| 27 | Prismatic Band of the Tiger (12017, suffix 697) | 67.8 |  |  |  | 67.8 | 69.2 | 69.1 | 85.5 | 81.6 | top |  |
| 28 | Signet of the Soulless Rider (284102) | 53.9 |  |  |  | 53.9 | 83.3 | 50.3 | 56.5 | 54.1 | top, unvalued: set not in the sim |  |
| 29 | Band of the Steadfast Hero (22331) | 70.0 |  |  |  | 70.0 | 74.5 | 72.0 | 81.8 | 75.0 | guide |  |
| 34 | Band of the Ogre King (18522) | 78.5 |  |  |  | 78.5 | 78.0 | 79.8 | 80.6 | 76.4 | top |  |
| 36 | Band of Flesh (13373) | 71.8 |  |  |  | 71.8 | 74.0 | 73.7 | 77.0 | 70.1 | top, guide |  |
| 51 | Ouroboros Ring (260216) | 68.9 |  |  |  | 68.9 | 69.9 | 70.4 | 66.3 | 60.7 | guide |  |
| 64 | Naglering (11669) | 44.6 | 7.9 |  |  | 52.5 | 56.9 | 54.2 | 58.3 | 52.1 | guide |  |
| 70 | Ring of Demonic Potency (18315) | 40.8 |  |  |  | 40.8 | 46.1 | 42.5 | 52.2 | 45.9 | guide |  |
| 73 | Ring of Protection (15855) | 42.7 |  |  |  | 42.7 | 44.6 | 44.1 | 37.2 | 32.2 | guide |  |
| 137 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 306.4 |  |  | 306.4 | 306.4 | 306.4 | 306.4 | 306.4 | top, current | yes |
| 2 | Everlook Delivery Bot (274760) | 0.0 | 173.4 |  |  | 173.4 | 173.4 | 173.4 | 173.4 | 173.4 | top |  |
| 3 | Blackhand's Breadth (13965) | 38.8 | 124.6 |  |  | 163.4 | 161.5 | 163.6 | 171.3 | 169.5 | top |  |
| 4 | Adaptive Combat Assistant (272437) | 101.9 | 46.3 |  |  | 148.3 | 146.6 | 143.0 | 148.6 | 158.2 | top, current | yes |
| 5 | Everlook Pathcarver (274759) | 0.5 | 156.9 |  |  | 157.4 | 157.2 | 157.4 | 156.9 | 157.0 | top |  |
| 6 | Heart of Wyrmthalak (22321) | 18.2 | 87.8 |  |  | 106.0 | 104.2 | 106.2 | 103.3 | 102.0 | top, guide |  |
| 7 | Smokey's Lighter (13171) | 0.0 | 93.1 |  |  | 93.1 | 93.1 | 93.1 | 93.1 | 93.1 | top |  |
| 8 | Darkmoon Card: Maelstrom (19289) | 0.0 | 80.6 |  |  | 80.6 | 80.6 | 80.6 | 80.6 | 80.6 | top, current |  |
| 9 | Cleansed Vilebranch Medallion (270275) | 29.2 |  |  |  | 29.2 | 72.5 | 24.0 | 32.5 | 29.0 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 9.0 |  |  |  | 9.0 | 72.4 | 1.5 | 13.4 | 8.4 | top |  |
| 11 | Darkmoon Card: Heroism (19287) | 0.0 | 72.1 |  |  | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | top |  |
| 12 | Flamebreak Talisman (280071) | 23.8 | 33.8 |  |  | 57.6 | 55.3 | 57.9 | 54.0 | 52.4 | top |  |
| 13 | Stormpike Insignia Rank 6 (17904) | 41.1 |  |  |  | 41.1 | 41.9 | 44.8 | 57.7 | 46.9 | top, unvalued: unmodelled use |  |
| 14 | Golden Banana (270226) | 0.0 | 56.6 |  |  | 56.6 | 56.6 | 56.6 | 56.6 | 56.6 | top |  |
| 15 | Behemoth Bones (280065) | 55.7 |  |  |  | 55.7 | 53.1 | 55.8 | 56.1 | 56.3 | top |  |
| 16 | Defender's Grip Stabilizer (272440) | 34.3 |  |  |  | 34.3 | 41.7 | 36.0 | 53.1 | 47.7 | top, guide |  |
| 17 | Counterattack Lodestone (18537) | 49.2 |  |  |  | 49.2 | 46.8 | 49.3 | 49.5 | 49.6 | top |  |
| 18 | Hand of Justice (11815) | 19.7 | 28.0 |  |  | 47.6 | 46.7 | 47.7 | 47.8 | 47.8 | top, guide |  |
| 19 | Scalding Flamehoof (280074) | 35.1 |  |  |  | 35.1 | 36.1 | 35.9 | 41.9 | 39.2 | top |  |
| 20 | Lucky Shovelnose Tuft (280060) | 38.8 |  |  |  | 38.8 | 37.0 | 38.9 | 39.1 | 39.2 | top |  |
| 21 | Thaelemaches' Talisman (276337) | 37.9 |  |  |  | 37.9 | 35.7 | 38.1 | 36.9 | 36.3 | top |  |
| 22 | Cannonball Runner (13382) | 4.5 |  |  |  | 4.5 | 36.2 | 0.7 | 6.7 | 4.2 | top, guide: unmodelled use |  |
| 23 | Vigilance Charm (18370) | 35.4 |  |  |  | 35.4 | 33.7 | 35.5 | 35.7 | 35.7 | top, guide |  |
| 24 | The Lion Horn of Stormwind (14557) | 21.1 |  |  |  | 21.1 | 25.6 | 22.1 | 32.6 | 29.3 | guide |  |
| 29 | Mark of Tyranny (13966) | 20.5 |  |  |  | 20.5 | 20.9 | 22.4 | 28.9 | 23.4 | guide |  |
| 30 | Stormpike Insignia Rank 3 (17901) | 20.5 |  |  |  | 20.5 | 20.9 | 22.4 | 28.9 | 23.4 | unvalued: unmodelled use |  |
| 31 | Stormpike Insignia Rank 4 (17902) | 20.5 |  |  |  | 20.5 | 20.9 | 22.4 | 28.9 | 23.4 | unvalued: unmodelled use |  |
| 32 | Stormpike Insignia Rank 5 (17903) | 20.5 |  |  |  | 20.5 | 20.9 | 22.4 | 28.9 | 23.4 | unvalued: unmodelled use |  |
| 33 | Arena Grand Master (19024) | 20.5 |  |  |  | 20.5 | 20.9 | 22.4 | 28.9 | 23.4 | unvalued: unmodelled use |  |
| 34 | Talisman of Arathor (20071) | 26.7 |  |  |  | 26.7 | 28.4 | 27.8 | 28.3 | 24.3 | unvalued: unmodelled use |  |
| 38 | Force of Will (11810) | 10.6 | 9.9 |  |  | 20.5 | 22.7 | 21.0 | 26.2 | 24.6 | guide |  |
| 39 | Hyper-Radiant Flame Reflector (18638) | 25.2 |  |  |  | 25.2 | 22.7 | 25.5 | 21.4 | 19.6 | unvalued: unmodelled use |  |
| 42 | Mark of the Chosen (17774) | 0.0 | 23.7 |  |  | 23.7 | 23.7 | 23.7 | 23.7 | 23.7 | guide |  |
| 43 | Talisman of Arathor (21117) | 22.3 |  |  |  | 22.3 | 23.7 | 23.2 | 23.6 | 20.3 | unvalued: unmodelled use |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 23.1 |  |  | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | guide |  |
| 57 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 65 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 66 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 103 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.1 | -0.2 | -0.2 | -0.2 | unvalued: unmodelled use |  |

## mainhand (45 of 866 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Unstoppable Force (19323) | 179.3 |  | 60.3 |  | 239.6 | 235.1 | 241.5 | 258.1 | 249.0 | top, top two-hand, guide: unmodelled chance on hit | yes |
| 2 | Manual Crowd Pummeler (9449) | 71.4 | 688.9 | -574.3 |  | 185.9 | 184.7 | 186.6 | 194.3 | 192.6 | top, top two-hand, guide |  |
| 3 | Hammer of Thundering Hooves (280018) | 161.7 |  |  |  | 161.7 | 158.1 | 163.5 | 172.4 | 165.2 | top, top two-hand, current |  |
| 4 | Crystal Spiked Maul (20696) | 134.3 |  | -3.2 |  | 131.1 | 124.5 | 131.5 | 147.3 | 143.9 | top, top two-hand, current |  |
| 5 | Bonecrusher (18420) | 130.9 |  | -2.5 |  | 128.4 | 122.1 | 128.7 | 137.0 | 135.4 | top, top two-hand |  |
| 6 | Pylon Poker (287046) | 97.2 |  | -34.4 |  | 62.9 | 122.1 | 55.5 | 68.0 | 63.2 | top, top two-hand |  |
| 7 | Unyielding Maul (18531) | 98.8 |  | -19.0 |  | 79.8 | 89.0 | 83.4 | 86.9 | 74.1 | top, top two-hand, guide |  |
| 8 | Slavedriver's Cane (13372) | 129.4 |  | -60.3 |  | 69.1 | 65.9 | 70.4 | 71.4 | 67.7 | top, top two-hand |  |
| 9 | Fist of Omokk (13167) | 129.4 |  | -61.4 |  | 68.0 | 64.9 | 69.3 | 70.4 | 66.6 | top, top two-hand |  |
| 10 | Impervious Giant (11921) | 111.8 |  | -110.6 |  | 1.2 | 64.4 | -4.4 | 18.5 | 4.5 | top, top two-hand, guide |  |
| 11 | Shimmering Platinum Warhammer (15418) | 0.0 | 56.1 | -7.5 |  | 48.6 | 48.6 | 48.6 | 48.6 | 48.6 | top, top two-hand |  |
| 12 | Lorekeeper's Staff (19570) | 47.6 |  | -2.8 |  | 44.8 | 47.5 | 46.5 | 46.9 | 40.1 | top |  |
| 13 | Hammer of the Titans (12796) | 53.1 |  | -6.4 |  | 46.7 | 44.2 | 46.8 | 47.1 | 47.2 | top, unvalued: unmodelled chance on hit |  |
| 14 | Scarlet Bonebreaker (276403) | 87.1 |  | -61.5 |  | 25.6 | 27.2 | 27.7 | 28.9 | 21.4 | top |  |
| 15 | Seeping Willow (12969) | 0.0 | 35.1 | -7.1 |  | 28.0 | 28.0 | 28.0 | 28.0 | 28.0 | top |  |
| 16 | Brutehammer of the Tiger (15267, suffix 720) | 116.7 |  | -118.2 |  | -1.5 | 0.6 | 0.7 | 27.6 | 21.2 | top |  |
| 17 | Enchanted Battlehammer (12776) | 17.8 |  | -135.2 |  | -117.4 | 9.4 | -132.4 | -108.4 | -118.5 | top |  |
| 18 | Twig of the World Tree (13047) | 96.2 |  | -95.8 |  | 0.4 | 1.0 | 2.3 | 3.5 | -3.4 | top |  |
| 19 | Taran Icebreaker (2915) | 31.2 | 38.0 | -74.7 |  | -5.5 | -3.5 | -4.3 | -3.7 | -8.3 | top |  |
| 20 | Greenhammer (279261) | 59.2 |  | -139.2 |  | -80.0 | -12.6 | -85.6 | -61.3 | -73.1 | top one-hand, top, guide |  |
| 21 | Fierce Mauler of the Tiger (15266, suffix 720) | 116.7 |  | -160.7 |  | -44.0 | -41.8 | -41.8 | -14.9 | -21.2 | top |  |
| 22 | Lavastone Hammer (22208) | 83.0 |  | -99.8 |  | -16.8 | -17.3 | -15.4 | -15.1 | -19.4 | top |  |
| 23 | Staff of Hale Magefire (13000) | 1.7 |  | -28.6 |  | -26.8 | -27.3 | -27.2 | -28.0 | -27.7 | top |  |
| 27 | Malown's Slam (13393) | 0.0 |  | -47.9 |  | -47.9 | -47.9 | -47.9 | -47.9 | -47.9 | unvalued: unmodelled chance on hit |  |
| 35 | Ironfoe (11684) | 0.0 | 154.4 | -244.4 |  | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | top one-hand |  |
| 37 | Enchanted Azsharite Felbane Staff (10698) | 65.6 |  | -173.9 |  | -108.3 | -111.4 | -108.2 | -107.8 | -107.7 | unvalued: unmodelled use |  |
| 43 | Dark Iron Pulverizer (11608) | 0.0 |  | -155.0 |  | -155.0 | -155.0 | -155.0 | -155.0 | -155.0 | unvalued: unmodelled chance on hit |  |
| 47 | Princess Theradras' Scepter (17766) | 0.0 |  | -177.1 |  | -177.1 | -177.1 | -177.1 | -177.1 | -177.1 | unvalued: unmodelled chance on hit |  |
| 50 | Felstriker (12590) | 0.0 | 69.2 | -271.0 |  | -201.7 | -201.7 | -201.7 | -201.7 | -201.7 | top one-hand |  |
| 51 | Stormstrike Hammer (19104) | 53.1 |  | -263.4 |  | -210.3 | -212.9 | -210.2 | -209.9 | -209.8 | top one-hand |  |
| 52 | The Judge's Gavel (12528) | 0.0 |  | -210.9 |  | -210.9 | -210.9 | -210.9 | -210.9 | -210.9 | unvalued: unmodelled chance on hit |  |
| 55 | Bagh Nakh (250618) | 49.4 |  | -286.5 |  | -237.1 | -232.7 | -235.2 | -215.8 | -222.2 | top one-hand |  |
| 59 | Lefty's Brass Knuckle (22317) | 63.6 |  | -317.2 |  | -253.6 | -251.5 | -252.1 | -234.3 | -238.6 | top one-hand |  |
| 60 | Alcor's Sunrazor (14555) | 14.0 | 24.4 | -274.0 |  | -235.6 | -237.0 | -235.4 | -237.7 | -238.7 | top one-hand |  |
| 61 | Mass of McGowan (13006) | 57.7 |  | -303.2 |  | -245.5 | -245.8 | -244.6 | -243.9 | -247.2 | top one-hand |  |
| 62 | Guerrilla's Jagged Mace (271936) | 45.4 |  | -291.7 |  | -246.3 | -245.2 | -245.1 | -244.5 | -248.7 | top one-hand |  |
| 64 | Timeworn Mace (18376) | 56.9 |  | -307.6 |  | -250.7 | -250.1 | -249.5 | -251.3 | -255.6 | top one-hand |  |
| 101 | Hurd Smasher (13198) | 0.0 |  | -338.8 |  | -338.8 | -338.8 | -338.8 | -338.8 | -338.8 | unvalued: unmodelled chance on hit |  |
| 114 | Spire of the Stoneshaper (12532) | 61.4 |  | -423.5 |  | -362.2 | -360.0 | -360.1 | -360.2 | -366.4 | unvalued: unmodelled use |  |
| 123 | Serenity (12781) | 0.0 |  | -381.4 |  | -381.4 | -381.4 | -381.4 | -381.4 | -381.4 | unvalued: unmodelled chance on hit |  |
| 137 | Fist of Stone (17733) | 24.4 |  | -433.9 |  | -409.5 | -407.9 | -408.5 | -408.1 | -411.7 | unvalued: unmodelled chance on hit |  |
| 139 | Fist of the Damned (10804) | 5.3 |  | -422.4 |  | -417.1 | -416.0 | -416.9 | -414.2 | -415.1 | unvalued: unmodelled chance on hit |  |
| 144 | Fist of Stone (17943) | 6.1 |  | -434.5 |  | -428.4 | -428.3 | -428.3 | -430.2 | -430.7 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 29.5 |  | -499.9 |  | -470.4 | -471.8 | -470.3 | -470.2 | -470.1 | unvalued: unmodelled use |  |
| 165 | Julie's Dagger (6660) | 0.0 |  | -480.0 |  | -480.0 | -480.0 | -480.0 | -480.0 | -480.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 723 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 71.3 |  |  |  | 71.3 | 72.6 | 72.7 | 89.1 | 85.2 | top |  |
| 2 | Master's Rod of the Tiger (15942, suffix 699) | 71.3 |  |  |  | 71.3 | 72.6 | 72.7 | 89.1 | 85.2 | top |  |
| 3 | Eternal Rod of the Tiger (15989, suffix 699) | 71.3 |  |  |  | 71.3 | 72.6 | 72.7 | 89.1 | 85.2 | top |  |
| 4 | Skull of Burning Shadows (13524) | 22.9 |  |  |  | 22.9 | 85.0 | 15.6 | 25.3 | 19.3 | top |  |
| 5 | Tome of Knowledge (13385) | 70.3 |  |  |  | 70.3 | 72.3 | 71.9 | 83.9 | 78.6 | top |  |
| 6 | Elegant Scepter of the Tiger (15940, suffix 696) | 64.8 |  |  |  | 64.8 | 66.0 | 66.0 | 81.0 | 77.5 | top |  |
| 7 | Bonecaster's Star of the Tiger (15986, suffix 696) | 64.8 |  |  |  | 64.8 | 66.0 | 66.0 | 81.0 | 77.5 | top |  |
| 8 | Astral Orb of the Tiger (15987, suffix 696) | 64.8 |  |  |  | 64.8 | 66.0 | 66.0 | 81.0 | 77.5 | top |  |
| 9 | Resplendent Orb of the Tiger (15988, suffix 696) | 64.8 |  |  |  | 64.8 | 66.0 | 66.0 | 81.0 | 77.5 | top |  |
| 10 | Scepter of Interminable Focus (22329) | 43.9 |  |  |  | 43.9 | 73.5 | 40.1 | 53.6 | 49.4 | top |  |
| 11 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 12 | Duskwoven Branch of the Tiger (15936, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 13 | Mystical Orb of the Tiger (15938, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 14 | Councillor's Scepter of the Tiger (15939, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 15 | Opulent Scepter of the Tiger (15984, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 16 | Arachnidian Branch of the Tiger (15985, suffix 693) | 58.3 |  |  |  | 58.3 | 59.4 | 59.4 | 72.9 | 69.7 | top |  |
| 17 | Gossamer Rod of the Tiger (7557, suffix 690) | 51.9 |  |  |  | 51.9 | 52.8 | 52.8 | 64.8 | 62.0 | top |  |
| 18 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 51.9 |  |  |  | 51.9 | 52.8 | 52.8 | 64.8 | 62.0 | top |  |
| 19 | Gaea's Scepter of the Tiger (15983, suffix 690) | 51.9 |  |  |  | 51.9 | 52.8 | 52.8 | 64.8 | 62.0 | top |  |
| 20 | Cloud Stone (17737) | 7.8 |  |  |  | 7.8 | 58.4 | 1.7 | 11.0 | 7.1 | top |  |
| 21 | Drakestone of the Falcon (10796, suffix 441) | 30.2 |  |  |  | 30.2 | 32.9 | 31.2 | 45.6 | 42.1 | top |  |
| 22 | Insurgent's Manifesto (271932) | 40.4 |  |  |  | 40.4 | 42.6 | 41.8 | 42.3 | 36.8 | top |  |
| 23 | Magmus Stone (11935) | 37.3 |  |  |  | 37.3 | 36.2 | 38.2 | 35.1 | 31.3 | top |  |
| 32 | Furbolg Medicine Pouch (16768) | 22.3 |  |  |  | 22.3 | 23.7 | 23.2 | 23.6 | 20.3 | unvalued: unmodelled use |  |
| 36 | Book of the Dead (13353) | 18.9 |  |  |  | 18.9 | 19.8 | 19.4 | 19.2 | 16.8 | unvalued: unmodelled use |  |
| 70 | Lapidis Tankard of Tidesippe (4696) | -43.9 |  |  |  | -43.9 | -48.3 | -45.7 | -68.0 | -62.6 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 17.8 |  |  | 17.8 | 17.8 | 17.8 | 17.8 | 17.8 | top, current |  |
| 2 | Enraged Idol (272428) | 0.0 | 14.1 |  |  | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | top, guide | yes |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

