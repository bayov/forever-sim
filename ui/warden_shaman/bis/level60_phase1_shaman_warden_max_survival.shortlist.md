# Shortlist: shaman_warden_max_survival

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `163d2412676c23992775`, in 8m42s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 408.0 (below 440 Defense), miss+dodge+parry+block 66.2% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 410.0 (below 440 Defense), miss+dodge+parry+block 65.4% (below uncrushable).

Weights per point (the six largest):

- current: Parry 57.4049, Dodge 55.8280, Block 24.4372, Crit 9.6599, Defense 8.1695, MeleeHaste 4.5131
- below 8% hit: Parry 42.8565, Dodge 41.8708, Hit 11.1409, SpellHaste -9.9104, Crit 9.0651, Block 8.0557
- above 8% hit: Parry 57.4049, Dodge 55.8280, Block 24.4372, Crit 9.6599, Defense 8.1695, MeleeHaste 4.5131
- below 440 Defense: Parry 52.1848, Dodge 50.8039, Expertise -18.3711, Crit 11.6074, Block 8.1657, Defense 7.8808
- above 440 Defense: Dodge 17.2722, Parry 16.3964, Block -16.2841, Crit 7.5231, SpellHaste -4.4152, Stamina 2.2438
- below uncrushable: Parry 36.0544, Dodge 35.4619, Block 8.7306, Defense 6.4524, Crit 4.9526, MeleeHaste 4.8665
- above uncrushable: Parry 34.9566, Dodge 34.5630, Crit 9.3865, MeleeHaste 6.1212, Defense 3.8892, Expertise 3.5795

## head (44 of 1933 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 242.9 |  |  |  | 242.9 | 199.4 | 242.9 | 226.7 | 177.3 | 202.8 | 159.3 | top, current | yes |
| 2 | Mask of the Dreadmother (278936) | 239.0 |  |  |  | 239.0 | 193.8 | 239.0 | 233.4 | 150.4 | 197.4 | 147.6 | top |  |
| 3 | Howling Peak Helm (279515) | 225.1 |  |  |  | 225.1 | 170.6 | 225.1 | 212.3 | 169.3 | 188.5 | 149.4 | top |  |
| 4 | Roostkeeper's Visage (278273) | 213.2 |  |  |  | 213.2 | 190.4 | 213.2 | 201.1 | 145.9 | 175.5 | 139.9 | top |  |
| 5 | Premier Warlord's Mail Helm (273341) | 178.3 |  |  | 22.1 | 200.4 | 177.1 | 200.4 | 211.9 | 196.5 | 170.3 | 153.1 | top |  |
| 6 | Premier Warlord's Linked Helm (272543) | 176.4 |  |  | 22.1 | 198.5 | 177.0 | 198.5 | 210.3 | 194.8 | 169.3 | 152.4 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 7 | Helm of Narv (2245) | 209.7 |  |  |  | 209.7 | 171.8 | 209.7 | 205.5 | 172.7 | 175.2 | 141.3 | top, guide |  |
| 8 | Premier Warlord's Ringmail Helm (273349) | 174.1 |  |  | 22.1 | 196.3 | 165.3 | 196.3 | 206.3 | 189.8 | 168.9 | 146.7 | top |  |
| 9 | Beaststalker's Cap (16677) | 189.9 |  |  | 5.6 | 195.5 | 148.6 | 195.5 | 187.4 | 151.1 | 164.1 | 132.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Outlaw's Collar (279253) | 195.2 |  |  |  | 195.2 | 153.8 | 195.2 | 191.0 | 150.9 | 157.3 | 133.3 | top |  |
| 11 | Dinofrill Casque (280019) | 192.8 |  |  |  | 192.8 | 158.6 | 192.8 | 189.4 | 155.3 | 157.5 | 131.1 | top, guide |  |
| 12 | Shapeshifter's Helm (270117) | 182.3 |  |  |  | 182.3 | 137.1 | 182.3 | 171.2 | 103.6 | 149.7 | 109.5 | top |  |
| 13 | Backwood Helm (18421) | 180.9 |  |  |  | 180.9 | 135.4 | 180.9 | 173.7 | 133.7 | 147.5 | 122.4 | top, guide |  |
| 14 | Mask of Festering Madness (278237) | 177.1 |  |  |  | 177.1 | 148.2 | 177.1 | 164.0 | 123.8 | 147.4 | 115.3 | top |  |
| 15 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 174.4 |  |  |  | 174.4 | 140.3 | 174.4 | 166.4 | 134.9 | 145.1 | 114.7 | top |  |
| 16 | Black Dragonscale Helm (252605) | 173.4 |  |  |  | 173.4 | 126.0 | 173.4 | 163.0 | 126.4 | 143.8 | 119.5 | top |  |
| 17 | Helmet of Ten Storms (16947) | 159.7 |  |  |  | 159.7 | 127.8 | 159.7 | 170.9 | 150.1 | 132.5 | 117.8 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Thaloruun, Crown of the Wild King (278488) | 170.8 |  |  |  | 170.8 | 146.6 | 170.8 | 146.7 | 127.1 | 137.8 | 125.4 | top |  |
| 19 | Savage Gladiator Helm (11729) | 166.2 |  |  | 4.3 | 170.5 | 143.0 | 170.5 | 169.1 | 145.4 | 143.8 | 117.6 | top, guide |  |
| 20 | Spiritcaller Headdress (280963) | 166.1 |  |  | 1.5 | 167.6 | 157.5 | 167.6 | 166.1 | 154.5 | 141.0 | 121.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Masterwork Circlet of the Monkey (10272, suffix 635) | 167.6 |  |  |  | 167.6 | 135.3 | 167.6 | 160.1 | 130.1 | 139.5 | 110.3 | top |  |
| 24 | Warbear Helm (252485) | 164.4 |  |  |  | 164.4 | 132.8 | 164.4 | 162.7 | 137.2 | 138.6 | 113.7 | top |  |
| 25 | Spiritcaller Crown (280957) | 158.7 |  |  | 5.5 | 164.1 | 154.2 | 164.1 | 155.6 | 160.7 | 142.5 | 129.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Hood of Fractured Halls (278972) | 162.3 |  |  |  | 162.3 | 143.2 | 162.3 | 153.4 | 122.0 | 138.0 | 111.5 | top |  |
| 28 | Phantomspeaker Mask (278450) | 150.2 |  |  |  | 150.2 | 115.9 | 150.2 | 158.3 | 137.8 | 124.5 | 111.2 | top |  |
| 30 | Shadowcraft Cap (16707) | 152.4 |  |  | 5.6 | 158.0 | 112.4 | 158.0 | 148.8 | 111.8 | 131.7 | 105.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Spiritcaller Helmet (280951) | 151.1 |  |  | 1.7 | 152.9 | 107.1 | 152.9 | 157.8 | 135.1 | 130.0 | 112.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 32 | Dreamcaller's Visage (278206) | 149.4 |  |  |  | 149.4 | 111.8 | 149.4 | 157.3 | 137.7 | 125.8 | 107.6 | top |  |
| 35 | Premier Mail Helm (272486) | 134.6 |  |  | 9.5 | 144.0 | 127.3 | 144.0 | 151.9 | 141.2 | 122.3 | 107.7 | top |  |
| 39 | Premier Linked Headguard (272647) | 133.1 |  |  | 9.0 | 142.1 | 125.7 | 142.1 | 150.3 | 139.5 | 121.0 | 106.7 | top |  |
| 40 | Face of The Five Thunders (227021) | 136.9 |  |  | 5.6 | 142.5 | 121.2 | 142.5 | 150.2 | 135.4 | 120.9 | 110.2 | set partner |  |
| 45 | Crown of Tyranny (13359) | 138.6 |  |  |  | 138.6 | 134.7 | 138.6 | 147.5 | 139.3 | 114.8 | 101.9 | top |  |
| 46 | Premier Ringmail Helm (273356) | 129.8 |  |  | 9.2 | 139.0 | 116.2 | 139.0 | 146.0 | 133.4 | 118.5 | 101.6 | set partner |  |
| 48 | Crown of The Five Thunders (227013) | 129.8 |  |  | 5.6 | 135.4 | 105.0 | 135.4 | 142.4 | 122.8 | 112.4 | 101.6 | set partner |  |
| 50 | Coif of The Five Thunders (227002) | 133.5 |  |  | 5.6 | 139.1 | 118.1 | 139.1 | 141.6 | 128.3 | 115.4 | 104.7 | set partner |  |
| 63 | Coif of Elements (16667) | 113.4 |  |  | 6.3 | 119.7 | 92.1 | 119.7 | 124.2 | 111.2 | 103.8 | 90.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Wildheart Cowl (16720) | 68.1 |  |  | 8.0 | 76.1 | 45.3 | 76.1 | 79.1 | 65.3 | 66.0 | 58.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Defias Enforcer's Mask (287019) | 75.8 |  |  |  | 75.8 | 76.1 | 75.8 | 63.5 | 75.8 | 61.5 | 59.1 | unvalued: set not in the sim |  |
| 124 | Dreadmist Mask (16698) | 64.3 |  |  | 6.3 | 70.6 | 43.6 | 70.6 | 74.5 | 64.9 | 61.5 | 55.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Devout Crown (16693) | 58.4 |  |  | 6.3 | 64.7 | 35.4 | 64.7 | 68.2 | 57.5 | 56.1 | 50.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Crown (16686) | 53.6 |  |  | 6.3 | 59.9 | 41.8 | 59.9 | 63.2 | 59.9 | 53.7 | 48.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | The Postmaster's Band (13390) | 54.2 |  |  | 3.2 | 57.4 | 33.2 | 57.4 | 60.3 | 52.4 | 50.4 | 45.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 191 | Twilight Cultist Cowl (20408) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | 14.7 | 13.7 | 12.2 | 9.9 | unvalued: set not in the sim |  |
| 192 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 138.8 |  |  |  | 138.8 | 110.2 | 138.8 | 136.4 | 71.0 | 103.5 | 85.5 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 134.1 |  |  |  | 134.1 | 100.6 | 134.1 | 121.7 | 43.2 | 98.2 | 75.4 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 112.1 |  |  |  | 112.1 | 81.9 | 112.1 | 99.5 | 39.8 | 90.3 | 60.1 | top, guide |  |
| 4 | Verek's Collar (11755) | 97.8 |  |  |  | 97.8 | 76.6 | 97.8 | 93.5 | 41.4 | 70.0 | 59.8 | top, guide |  |
| 5 | Medallion of Grand Marshal Morris (13091) | 96.9 |  |  |  | 96.9 | 78.7 | 96.9 | 95.6 | 36.5 | 77.1 | 49.8 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 94.9 |  |  |  | 94.9 | 66.8 | 94.9 | 84.0 | 58.1 | 79.4 | 61.6 | top, guide |  |
| 7 | Prismatic Pendant of Eluding (12048, suffix 1773) | 88.8 |  |  |  | 88.8 | 63.2 | 88.8 | 77.4 | 32.4 | 62.5 | 54.3 | top |  |
| 7 | Prismatic Pendant of the Monkey (12048, suffix 613) | 60.5 |  |  |  | 60.5 | 43.2 | 60.5 | 55.9 | 41.5 | 49.9 | 39.0 | top |  |
| 8 | Jungle Necklace of Eluding (12046, suffix 1769) | 85.1 |  |  |  | 85.1 | 60.8 | 85.1 | 74.5 | 30.7 | 59.5 | 52.1 | top |  |
| 9 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 81.4 |  |  |  | 81.4 | 58.5 | 81.4 | 71.5 | 29.1 | 56.5 | 49.9 | top |  |
| 10 | Swamp Pendant of Eluding (12045, suffix 1767) | 81.4 |  |  |  | 81.4 | 58.5 | 81.4 | 71.5 | 29.1 | 56.5 | 49.9 | top |  |
| 11 | Great Bear's Mark (278323) | 79.0 |  |  |  | 79.0 | 74.2 | 79.0 | 64.0 | 49.9 | 62.6 | 53.2 | top |  |
| 12 | Arctic Pendant of Eluding (12044, suffix 1764) | 77.8 |  |  |  | 77.8 | 56.1 | 77.8 | 68.5 | 27.4 | 53.5 | 47.7 | top |  |
| 13 | Scout's Medallion (19534) | 76.6 |  |  |  | 76.6 | 53.3 | 76.6 | 68.3 | 47.7 | 63.1 | 48.4 | top |  |
| 14 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 74.1 |  |  |  | 74.1 | 53.7 | 74.1 | 65.6 | 25.7 | 50.5 | 45.5 | top |  |
| 15 | Vermilion Necklace of Eluding (12027, suffix 1760) | 74.1 |  |  |  | 74.1 | 53.7 | 74.1 | 65.6 | 25.7 | 50.5 | 45.5 | top |  |
| 15 | Vermilion Necklace of the Monkey (12027, suffix 611) | 58.3 |  |  |  | 58.3 | 41.5 | 58.3 | 53.5 | 39.3 | 48.1 | 37.4 | top |  |
| 16 | Obsidian Pendant of Eluding (12035, suffix 1760) | 74.1 |  |  |  | 74.1 | 53.7 | 74.1 | 65.6 | 25.7 | 50.5 | 45.5 | top |  |
| 17 | Granite Necklace of Eluding (12036, suffix 1760) | 74.1 |  |  |  | 74.1 | 53.7 | 74.1 | 65.6 | 25.7 | 50.5 | 45.5 | top |  |
| 17 | Granite Necklace of the Monkey (12036, suffix 611) | 58.3 |  |  |  | 58.3 | 41.5 | 58.3 | 53.5 | 39.3 | 48.1 | 37.4 | top |  |
| 18 | Locket of Forbidden Love (279498) | 71.8 |  |  |  | 71.8 | 62.9 | 71.8 | 52.6 | 49.7 | 51.9 | 55.1 | top |  |
| 20 | Selenium Chain of Eluding (12025, suffix 1757) | 70.5 |  |  |  | 70.5 | 51.3 | 70.5 | 62.6 | 24.0 | 47.5 | 43.3 | top |  |
| 21 | Marble Necklace of Eluding (12034, suffix 1757) | 70.5 |  |  |  | 70.5 | 51.3 | 70.5 | 62.6 | 24.0 | 47.5 | 43.3 | top |  |
| 22 | Mark of Captivity (287024) | 67.3 |  |  |  | 67.3 | 55.3 | 67.3 | 68.3 | 37.5 | 54.6 | 39.0 | top |  |
| 23 | Hunter's Trophy (278980) | 67.8 |  |  |  | 67.8 | 65.8 | 67.8 | 61.8 | 44.9 | 55.9 | 43.4 | top |  |
| 24 | Skywarden Pendant (278298) | 65.4 |  |  |  | 65.4 | 57.1 | 65.4 | 58.6 | 39.1 | 52.4 | 42.5 | top |  |
| 25 | Horn of Ve'han (275736) | 62.6 |  |  |  | 62.6 | 65.4 | 62.6 | 63.4 | 32.8 | 50.3 | 35.0 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 63.0 |  |  |  | 63.0 | 47.5 | 63.0 | 60.6 | 48.2 | 53.1 | 43.2 | top |  |
| 27 | Scout's Medallion (19535) | 61.3 |  |  |  | 61.3 | 42.6 | 61.3 | 54.6 | 38.2 | 50.5 | 38.7 | top |  |
| 29 | Woven Ivy Necklace (19159) | 56.9 |  |  |  | 56.9 | 41.5 | 56.9 | 52.9 | 39.8 | 47.6 | 37.9 | top |  |
| 30 | Shockseed Amulet (278546) | 52.1 |  |  |  | 52.1 | 44.4 | 52.1 | 52.9 | 44.9 | 39.1 | 39.6 | top |  |
| 32 | Whisperchain Amulet (278453) | 44.4 |  |  |  | 44.4 | 39.2 | 44.4 | 51.9 | 44.6 | 34.5 | 35.7 | top |  |
| 33 | Gorget of Remorse (278475) | 35.1 |  |  |  | 35.1 | 49.7 | 35.1 | 19.5 | 38.8 | 28.5 | 33.1 | top |  |
| 34 | Eskhandar's Collar (18205) | 39.4 |  |  | 3.7 | 43.1 | 38.0 | 43.1 | 47.7 | 41.7 | 33.9 | 35.4 | top |  |
| 73 | Lei of Lilies (1315) | 23.2 |  |  |  | 23.2 | 6.5 | 23.2 | 25.1 | 16.4 | 18.2 | 15.9 | unvalued: unmodelled use |  |

## shoulder (42 of 1645 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 220.2 |  |  |  | 220.2 | 178.8 | 220.2 | 215.4 | 131.3 | 180.6 | 132.2 | top, current | yes |
| 2 | Darkspear Epaulets (272106) | 205.8 |  |  |  | 205.8 | 163.4 | 205.8 | 192.8 | 147.6 | 168.1 | 136.1 | top, guide |  |
| 3 | Defiler's Chain Pauldrons (20158) | 189.9 |  |  | 5.7 | 195.5 | 152.5 | 195.5 | 187.3 | 153.8 | 164.8 | 132.6 | top, guide |  |
| 4 | Skullforged Pauldrons (278925) | 190.4 |  |  |  | 190.4 | 146.0 | 190.4 | 179.4 | 143.9 | 159.9 | 126.6 | top |  |
| 5 | Spaulders of the King's Hunt (278410) | 184.2 |  |  |  | 184.2 | 156.7 | 184.2 | 176.0 | 143.9 | 154.5 | 123.0 | top |  |
| 6 | Premier General's Mail Spaulders (273343) | 147.8 |  |  | 22.1 | 170.0 | 150.8 | 170.0 | 178.0 | 168.1 | 147.7 | 128.6 | top |  |
| 7 | Premier General's Linked Spaulders (272545) | 146.5 |  |  | 22.1 | 168.6 | 152.4 | 168.6 | 176.2 | 166.5 | 147.8 | 129.4 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 8 | Defiler's Leather Shoulders (20194) | 166.8 |  |  | 5.7 | 172.5 | 140.9 | 172.5 | 164.7 | 134.9 | 145.3 | 117.0 | top |  |
| 9 | Premier General's Ringmail Spaulders (273351) | 142.6 |  |  | 22.1 | 164.8 | 138.2 | 164.8 | 172.3 | 158.4 | 142.5 | 124.0 | top |  |
| 10 | Darkspear Pauldrons (272105) | 168.3 |  |  |  | 168.3 | 127.1 | 168.3 | 154.6 | 112.0 | 136.4 | 110.4 | top |  |
| 11 | Doomwarden Spaulders (278987) | 167.5 |  |  |  | 167.5 | 154.2 | 167.5 | 150.4 | 112.7 | 135.4 | 109.3 | top |  |
| 12 | Defiler's Mail Pauldrons (20203) | 158.3 |  |  | 5.7 | 163.9 | 124.9 | 163.9 | 162.9 | 137.1 | 139.5 | 116.1 | top |  |
| 13 | Stratholme Militia Shoulderguard (18742) | 163.1 |  |  |  | 163.1 | 126.4 | 163.1 | 150.9 | 117.2 | 136.0 | 106.1 | top |  |
| 14 | Bone Golem Shoulders (18686) | 156.1 |  |  |  | 156.1 | 120.6 | 156.1 | 146.3 | 116.1 | 130.8 | 103.0 | top, guide |  |
| 15 | Defiler's Lizardhide Shoulders (20175) | 149.3 |  |  | 4.2 | 153.5 | 124.2 | 153.5 | 150.3 | 127.9 | 130.3 | 106.8 | top |  |
| 16 | Spiritcaller Mantle (280962) | 141.8 |  |  | 1.5 | 143.3 | 125.9 | 143.3 | 149.5 | 137.8 | 120.6 | 108.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Beaststalker's Mantle (16679) | 141.2 |  |  | 5.6 | 146.9 | 114.9 | 146.9 | 144.1 | 119.8 | 123.4 | 100.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Demondash Spaulders (18320) | 144.0 |  |  |  | 144.0 | 118.8 | 144.0 | 138.4 | 114.2 | 121.0 | 96.9 | top |  |
| 19 | Golem Fitted Pauldrons (22212) | 143.9 |  |  |  | 143.9 | 115.8 | 143.9 | 139.7 | 116.5 | 120.3 | 96.3 | top |  |
| 20 | Spaulders of Lost Paths (278421) | 140.5 |  |  |  | 140.5 | 120.5 | 140.5 | 130.8 | 103.8 | 117.7 | 93.6 | top |  |
| 21 | Spiritcaller Spaulders (280956) | 134.6 |  |  | 5.5 | 140.1 | 135.4 | 140.1 | 125.4 | 136.9 | 120.3 | 111.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Gravesilk Mantle (278942) | 132.4 |  |  |  | 132.4 | 105.6 | 132.4 | 138.8 | 125.2 | 112.2 | 95.6 | top |  |
| 23 | Spiritcaller Epaulets (280944) | 132.0 |  |  | 1.7 | 133.7 | 105.0 | 133.7 | 137.8 | 123.5 | 114.6 | 98.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Shadowcraft Spaulders (16708) | 129.1 |  |  | 5.6 | 134.7 | 104.1 | 134.7 | 121.8 | 90.4 | 112.5 | 87.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Spiritcaller Mantle (276540) | 123.6 |  |  | 1.5 | 125.1 | 110.2 | 125.1 | 130.8 | 120.1 | 104.8 | 94.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Premier Mail Pauldrons (272648) | 111.4 |  |  | 9.5 | 120.8 | 107.0 | 120.8 | 126.6 | 119.1 | 104.1 | 89.4 | top |  |
| 38 | Premier Linked Shoulders (272489) | 111.0 |  |  | 9.0 | 119.9 | 108.1 | 119.9 | 125.5 | 118.1 | 104.1 | 89.8 | top |  |
| 39 | Premier Ringmail Pauldrons (273360) | 108.6 |  |  | 9.2 | 117.8 | 99.2 | 117.8 | 123.3 | 113.0 | 100.9 | 86.5 | set partner |  |
| 40 | Spiritcaller Spaulders (273934) | 117.0 |  |  | 5.5 | 122.5 | 118.9 | 122.5 | 109.0 | 119.8 | 105.1 | 98.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 43 | Stormshroud Shoulders (15058) | 120.4 |  |  | 0.7 | 121.1 | 100.9 | 121.1 | 121.2 | 79.7 | 87.1 | 83.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Spiritcaller Epaulets (273938) | 114.7 |  |  | 1.7 | 116.4 | 91.5 | 116.4 | 120.0 | 107.7 | 99.7 | 85.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 53 | Pauldrons of Elements (16669) | 104.5 |  |  | 6.3 | 110.8 | 90.1 | 110.8 | 112.8 | 101.9 | 93.6 | 80.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Pauldrons of The Five Thunders (227003) | 101.7 |  |  | 5.6 | 107.3 | 106.7 | 107.3 | 111.1 | 104.6 | 93.2 | 80.0 | set partner |  |
| 55 | Mantle of The Five Thunders (227011) | 101.1 |  |  | 5.6 | 106.8 | 83.9 | 106.8 | 110.7 | 98.3 | 91.3 | 78.0 | set partner |  |
| 61 | Savage Gladiator Shoulders (277117) | 96.9 |  |  | 4.3 | 101.2 | 104.5 | 101.2 | 106.0 | 99.3 | 86.9 | 73.8 | set partner |  |
| 63 | Spaulders of The Five Thunders (227019) | 99.4 |  |  | 5.6 | 105.0 | 102.8 | 105.0 | 91.7 | 102.6 | 88.9 | 83.0 | set partner |  |
| 107 | Wildheart Spaulders (16718) | 59.6 |  |  | 8.0 | 67.6 | 48.1 | 67.6 | 70.4 | 62.8 | 59.1 | 52.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Defias Enforcer's Shoulderpads (276741) | 64.1 |  |  |  | 64.1 | 58.0 | 64.1 | 68.4 | 62.4 | 52.8 | 47.6 | unvalued: set not in the sim |  |
| 124 | Dreadmist Mantle (16701) | 55.2 |  |  | 6.3 | 61.5 | 48.7 | 61.5 | 65.2 | 61.7 | 54.0 | 48.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Magister's Mantle (16689) | 39.1 |  |  | 6.3 | 45.4 | 32.6 | 45.4 | 47.6 | 45.2 | 40.9 | 37.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Mantle (16695) | 34.0 |  |  | 6.3 | 40.3 | 21.0 | 40.3 | 41.8 | 35.5 | 35.8 | 32.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Twilight Cultist Mantle (20406) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | 13.5 | 12.6 | 11.2 | 9.1 | unvalued: set not in the sim |  |

## back (36 of 1467 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 146.4 |  |  |  | 146.4 | 107.0 | 146.4 | 131.4 | 74.3 | 110.3 | 91.7 | top, guide |  |
| 2 | Redoubt Cloak (18495) | 100.1 |  |  |  | 100.1 | 83.0 | 100.1 | 101.6 | 57.9 | 80.9 | 57.6 | top, guide |  |
| 3 | Omenfur Pelt (278962) | 99.0 |  |  |  | 99.0 | 86.0 | 99.0 | 88.8 | 63.6 | 81.8 | 62.8 | top |  |
| 4 | Phantom Commander Cloak (278259) | 97.7 |  |  |  | 97.7 | 67.8 | 97.7 | 81.8 | 51.6 | 80.9 | 60.2 | top |  |
| 5 | Regent's Veil (278550) | 92.8 |  |  |  | 92.8 | 89.3 | 92.8 | 96.6 | 69.3 | 76.6 | 59.4 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 93.3 |  |  |  | 93.3 | 92.6 | 93.3 | 66.1 | 51.0 | 72.2 | 61.4 | top, current | yes |
| 7 | Cloak of Warding (18413) | 89.8 |  |  |  | 89.8 | 80.5 | 89.8 | 89.2 | 56.8 | 73.7 | 53.0 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 88.4 |  |  |  | 88.4 | 63.9 | 88.4 | 79.3 | 56.9 | 73.0 | 56.1 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 85.9 |  |  |  | 85.9 | 61.9 | 85.9 | 81.5 | 64.5 | 73.1 | 59.5 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 83.8 |  |  |  | 83.8 | 67.5 | 83.8 | 81.8 | 67.8 | 70.4 | 57.1 | top, guide |  |
| 11 | Bloodmoon Cloak (12967) | 72.4 |  |  |  | 72.4 | 60.5 | 72.4 | 75.2 | 54.3 | 58.7 | 45.4 | top |  |
| 12 | Predator's Shroud (287044) | 75.0 |  |  |  | 75.0 | 57.7 | 75.0 | 72.0 | 57.7 | 62.4 | 50.0 | top |  |
| 13 | The Emperor's New Cape (11930) | 73.9 |  |  |  | 73.9 | 56.9 | 73.9 | 72.0 | 58.7 | 61.2 | 49.1 | top, guide |  |
| 14 | Blisterbane Wrap (12552) | 71.7 |  |  |  | 71.7 | 51.1 | 71.7 | 63.6 | 42.7 | 59.2 | 44.8 | top |  |
| 15 | Cloak of the Unerring (278412) | 70.0 |  |  |  | 70.0 | 67.5 | 70.0 | 68.1 | 56.3 | 59.9 | 49.5 | top |  |
| 16 | Master's Cloak of the Defender (10249, suffix 990424) | 68.0 |  |  |  | 68.0 | 57.3 | 68.0 | 69.4 | 43.9 | 55.7 | 41.3 | top |  |
| 16 | Master's Cloak of the Monkey (10249, suffix 611) | 67.2 |  |  |  | 67.2 | 50.1 | 67.2 | 62.6 | 47.7 | 55.6 | 43.5 | top |  |
| 17 | Adventurer's Cape of the Defender (10258, suffix 990424) | 68.0 |  |  |  | 68.0 | 57.3 | 68.0 | 69.4 | 43.9 | 55.7 | 41.3 | top |  |
| 18 | Masterwork Cape of the Defender (10267, suffix 990424) | 68.0 |  |  |  | 68.0 | 57.3 | 68.0 | 69.4 | 43.9 | 55.7 | 41.3 | top |  |
| 18 | Masterwork Cape of the Monkey (10267, suffix 611) | 67.2 |  |  |  | 67.2 | 50.1 | 67.2 | 62.6 | 47.7 | 55.6 | 43.5 | top |  |
| 19 | Supreme Cape of the Defender (15437, suffix 990424) | 68.0 |  |  |  | 68.0 | 57.3 | 68.0 | 69.4 | 43.9 | 55.7 | 41.3 | top |  |
| 19 | Supreme Cape of the Monkey (15437, suffix 611) | 67.2 |  |  |  | 67.2 | 50.1 | 67.2 | 62.6 | 47.7 | 55.6 | 43.5 | top |  |
| 20 | Cape of the Black Baron (13340) | 68.5 |  |  |  | 68.5 | 49.0 | 68.5 | 58.2 | 38.3 | 57.2 | 43.3 | top |  |
| 21 | Hide of Mongress (284197) | 66.0 |  |  |  | 66.0 | 54.9 | 66.0 | 66.5 | 35.7 | 53.2 | 37.2 | top |  |
| 22 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 65.2 |  |  |  | 65.2 | 54.8 | 65.2 | 66.4 | 41.0 | 53.3 | 39.1 | top |  |
| 25 | Eternal Cloak of the Defender (14331, suffix 990244) | 65.2 |  |  |  | 65.2 | 54.8 | 65.2 | 66.4 | 41.0 | 53.3 | 39.1 | top |  |
| 31 | Premier Sergeant's Cape (272589) | 59.9 |  |  |  | 59.9 | 52.8 | 59.9 | 63.9 | 59.7 | 50.1 | 42.1 | top |  |
| 32 | Premier Sergeant's Cape (272699) | 59.9 |  |  |  | 59.9 | 52.8 | 59.9 | 63.9 | 59.7 | 50.1 | 42.1 | top |  |
| 33 | Stalwart Cloak (272415) | 59.2 |  |  |  | 59.2 | 63.9 | 59.2 | 62.9 | 58.7 | 49.6 | 41.5 | top |  |
| 41 | Premier Sergeant's Cloak (272578) | 63.2 |  |  |  | 63.2 | 39.2 | 63.2 | 59.7 | 43.5 | 53.2 | 43.4 | top |  |
| 47 | Fel Cape (279269) | 55.9 |  |  |  | 55.9 | 48.6 | 55.9 | 61.6 | 54.3 | 43.4 | 42.1 | top |  |
| 48 | Drape of the Black Thorn (278215) | 56.2 |  |  |  | 56.2 | 50.0 | 56.2 | 61.5 | 54.3 | 44.5 | 43.7 | top |  |
| 50 | Stoneshield Cloak (12551) | 56.5 |  |  |  | 56.5 | 52.7 | 56.5 | 58.6 | 54.7 | 47.6 | 39.1 | top |  |
| 51 | Phantasmal Cloak (18689) | 54.4 |  |  |  | 54.4 | 49.6 | 54.4 | 57.5 | 53.8 | 47.0 | 40.3 | top |  |
| 55 | Sergeant's Cloak (272451) | 52.4 |  |  |  | 52.4 | 46.1 | 52.4 | 55.9 | 52.2 | 43.8 | 36.8 | top |  |
| 57 | Eskhandar's Pelt (18204) | 45.5 |  |  | 3.7 | 49.2 | 55.5 | 49.2 | 53.6 | 47.1 | 39.0 | 39.1 | top |  |

## chest (46 of 2531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 267.5 |  |  |  | 267.5 | 212.0 | 267.5 | 258.5 | 207.4 | 219.3 | 182.4 | top, current | yes |
| 2 | Warhide Vest (278973) | 262.4 |  |  |  | 262.4 | 203.6 | 262.4 | 249.0 | 201.3 | 219.9 | 174.5 | top |  |
| 3 | Dreambound Husk (278429) | 252.6 |  |  |  | 252.6 | 208.6 | 252.6 | 246.0 | 152.7 | 210.0 | 156.1 | top |  |
| 4 | Premier Warlord's Mail Armor (273340) | 201.0 |  |  | 22.1 | 223.2 | 198.7 | 223.2 | 235.2 | 218.0 | 189.4 | 169.2 | top |  |
| 5 | Onyxia Scale Breastplate (15141) | 234.5 |  |  |  | 234.5 | 186.9 | 234.5 | 232.0 | 190.5 | 194.9 | 163.7 | top |  |
| 6 | Premier Warlord's Ringmail Armor (273348) | 199.2 |  |  | 22.1 | 221.4 | 196.9 | 221.4 | 233.5 | 216.3 | 187.7 | 167.4 | top |  |
| 7 | Premier Warlord's Linked Armor (272542) | 198.7 |  |  | 22.1 | 220.9 | 198.7 | 220.9 | 233.1 | 215.8 | 188.0 | 168.1 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 8 | Wildfang Chainmail (278544) | 226.2 |  |  |  | 226.2 | 188.1 | 226.2 | 216.1 | 177.0 | 190.0 | 151.4 | top |  |
| 9 | Beaststalker's Tunic (16674) | 204.5 |  |  | 5.6 | 210.1 | 163.3 | 210.1 | 200.9 | 162.6 | 177.4 | 143.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Tunic of the Restless (278449) | 207.1 |  |  |  | 207.1 | 172.7 | 207.1 | 193.4 | 146.4 | 171.7 | 133.8 | top |  |
| 11 | Spiritcaller Armor (280955) | 188.5 |  |  | 5.5 | 194.0 | 172.9 | 194.0 | 201.7 | 187.2 | 166.7 | 149.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Ogre Forged Hauberk (18530) | 200.4 |  |  |  | 200.4 | 162.9 | 200.4 | 193.1 | 155.5 | 165.5 | 137.1 | top, guide |  |
| 13 | Savage Gladiator Chain (11726) | 195.1 |  |  | 4.3 | 199.4 | 171.2 | 199.4 | 198.2 | 165.4 | 164.4 | 142.0 | top, guide |  |
| 14 | Breastplate of Bloodthirst (12757) | 199.3 |  |  |  | 199.3 | 164.3 | 199.3 | 184.4 | 141.2 | 167.2 | 131.9 | top |  |
| 15 | Spiritcaller Embrace (280961) | 187.3 |  |  | 1.5 | 188.8 | 158.6 | 188.8 | 196.2 | 177.1 | 159.1 | 141.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Chain of the Dark Elder (278314) | 193.4 |  |  |  | 193.4 | 159.1 | 193.4 | 182.5 | 150.5 | 167.3 | 136.4 | top |  |
| 17 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 190.1 |  |  |  | 190.1 | 155.6 | 190.1 | 182.5 | 149.9 | 158.5 | 125.5 | top |  |
| 18 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 190.1 |  |  |  | 190.1 | 155.6 | 190.1 | 182.5 | 149.9 | 158.5 | 125.5 | top |  |
| 19 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 189.0 |  |  |  | 189.0 | 154.5 | 189.0 | 181.3 | 148.8 | 157.5 | 124.8 | top |  |
| 20 | Bloodmail Hauberk (14611) | 181.2 |  |  | 6.2 | 187.5 | 149.1 | 187.5 | 187.9 | 141.1 | 148.6 | 131.5 | top |  |
| 21 | Dawn Armor (252483) | 187.8 |  |  |  | 187.8 | 149.2 | 187.8 | 164.5 | 110.4 | 152.4 | 119.8 | top |  |
| 22 | Scales of the Devourer (282027) | 186.1 |  |  |  | 186.1 | 158.9 | 186.1 | 181.8 | 155.1 | 158.3 | 129.3 | top |  |
| 23 | Spiritcaller Breastplate (280950) | 178.5 |  |  | 1.7 | 180.2 | 141.2 | 180.2 | 186.0 | 166.5 | 154.2 | 132.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 24 | Scarletfang Vest (278935) | 184.7 |  |  |  | 184.7 | 166.2 | 184.7 | 139.8 | 107.5 | 150.0 | 119.3 | top |  |
| 26 | Furbolg Rib Protector (280084) | 183.0 |  |  |  | 183.0 | 165.5 | 183.0 | 173.7 | 140.6 | 152.5 | 120.1 | top, guide |  |
| 27 | Royal Decorated Armor (11820) | 182.4 |  |  |  | 182.4 | 154.4 | 182.4 | 181.3 | 156.4 | 153.3 | 124.6 | top |  |
| 29 | Ritualforged Breastplate (280210) | 173.3 |  |  |  | 173.3 | 166.9 | 173.3 | 180.4 | 169.1 | 150.6 | 129.0 | top |  |
| 37 | Shadowcraft Tunic (16721) | 164.8 |  |  | 5.6 | 170.4 | 129.2 | 170.4 | 155.5 | 111.9 | 141.4 | 110.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Spiderchitin Wrap (280016) | 99.1 |  | 63.7 |  | 162.8 | 152.6 | 162.8 | 169.1 | 162.3 | 148.6 | 136.5 | top |  |
| 41 | Chain of The Five Thunders (227024) | 154.8 |  |  | 5.6 | 160.5 | 143.3 | 160.5 | 168.3 | 154.8 | 136.7 | 123.1 | top |  |
| 43 | Premier Mail Chestpiece (272487) | 149.2 |  |  | 9.5 | 158.7 | 141.0 | 158.7 | 166.9 | 155.1 | 134.6 | 117.6 | top |  |
| 45 | Premier Ringmail Chestpiece (273357) | 147.9 |  |  | 9.2 | 157.0 | 139.3 | 157.0 | 165.3 | 153.6 | 133.0 | 116.0 | top |  |
| 46 | Premier Linked Hauberk (272625) | 147.8 |  |  | 9.0 | 156.8 | 139.9 | 156.8 | 165.3 | 153.4 | 133.3 | 116.6 | set partner |  |
| 50 | Tunic of The Five Thunders (227016) | 146.6 |  |  | 5.6 | 152.2 | 122.6 | 152.2 | 159.5 | 139.2 | 126.8 | 113.3 | set partner |  |
| 53 | Vest of The Five Thunders (227004) | 149.1 |  |  | 5.6 | 154.7 | 122.1 | 154.7 | 153.3 | 136.1 | 129.1 | 110.5 | set partner |  |
| 62 | Defias Enforcer's Chest (287020) | 145.3 |  |  |  | 145.3 | 111.9 | 145.3 | 133.1 | 100.7 | 122.1 | 95.9 | unvalued: set not in the sim |  |
| 65 | Vest of Elements (16666) | 135.1 |  |  | 6.3 | 141.4 | 123.2 | 141.4 | 143.6 | 134.0 | 121.3 | 104.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Stormshroud Armor (15056) | 112.4 |  |  | 0.7 | 113.1 | 96.8 | 113.1 | 112.7 | 68.4 | 77.6 | 79.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Dragonscale Breastplate (8367) | 106.0 |  |  |  | 106.0 | 99.2 | 106.0 | 110.6 | 103.2 | 90.1 | 76.8 | unvalued: unmodelled use |  |
| 112 | Cadaverous Armor (14637) | 99.1 |  |  | 2.7 | 101.8 | 90.1 | 101.8 | 102.2 | 80.8 | 81.8 | 72.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 127 | Wildheart Vest (16706) | 79.8 |  |  | 8.0 | 87.8 | 55.3 | 87.8 | 91.6 | 76.8 | 75.1 | 65.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Dreadmist Robe (16700) | 80.4 |  |  | 6.3 | 86.7 | 57.9 | 86.7 | 88.0 | 76.6 | 71.7 | 63.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Devout Robe (16690) | 62.5 |  |  | 6.3 | 68.8 | 39.4 | 68.8 | 72.4 | 61.4 | 59.6 | 53.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | The Postmaster's Tunic (13388) | 64.0 |  |  | 3.2 | 67.3 | 44.0 | 67.3 | 70.7 | 62.1 | 58.6 | 52.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 193 | Magister's Robes (16688) | 56.0 |  |  | 6.3 | 62.3 | 38.6 | 62.3 | 65.2 | 58.0 | 55.2 | 49.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 244 | Twilight Cultist Robe (20407) | 17.6 |  |  |  | 17.6 | 17.0 | 17.6 | 17.9 | 16.7 | 14.9 | 12.1 | unvalued: set not in the sim |  |

## wrist (40 of 1503 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 147.2 |  |  |  | 147.2 | 122.5 | 147.2 | 137.7 | 108.2 | 123.0 | 96.9 | top, current | yes |
| 2 | Sky-Shorn Bracers (278473) | 116.5 |  |  |  | 116.5 | 87.7 | 116.5 | 108.3 | 85.0 | 97.8 | 77.0 | top |  |
| 3 | Nightwarden Bindings (278977) | 112.7 |  |  |  | 112.7 | 100.3 | 112.7 | 102.0 | 74.8 | 93.3 | 71.9 | top |  |
| 4 | Beaststalker's Bindings (16681) | 106.1 |  |  | 5.6 | 111.7 | 88.1 | 111.7 | 103.6 | 80.9 | 93.8 | 74.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Forest Stalker's Bracers (19587) | 110.6 |  |  |  | 110.6 | 82.7 | 110.6 | 99.6 | 72.6 | 92.8 | 72.4 | top |  |
| 6 | Astral Bindings (278300) | 110.6 |  |  |  | 110.6 | 101.8 | 110.6 | 97.7 | 74.4 | 88.8 | 72.4 | top |  |
| 7 | Magistrate's Cuffs (18726) | 106.5 |  |  |  | 106.5 | 89.2 | 106.5 | 108.1 | 64.0 | 86.3 | 62.0 | top |  |
| 8 | Premier Legionnaire's Mail Bracers (273339) | 97.8 |  |  |  | 97.8 | 83.6 | 97.8 | 103.4 | 97.0 | 83.3 | 71.1 | top |  |
| 9 | Bands of the Abyss (278435) | 102.8 |  |  |  | 102.8 | 77.2 | 102.8 | 93.1 | 68.7 | 85.6 | 66.5 | top |  |
| 10 | Premier Legionnaire's Ringmail Bracers (273347) | 96.7 |  |  |  | 96.7 | 81.6 | 96.7 | 102.5 | 96.0 | 82.2 | 70.0 | top |  |
| 11 | Premier Legionnaire's Linked Bracers (272541) | 96.1 |  |  |  | 96.1 | 83.6 | 96.1 | 101.9 | 95.4 | 82.2 | 70.3 | top |  |
| 12 | Stillwind's Bindings (278502) | 101.0 |  |  |  | 101.0 | 87.7 | 101.0 | 93.3 | 71.0 | 83.7 | 65.1 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 97.9 |  |  |  | 97.9 | 73.0 | 97.9 | 87.9 | 63.9 | 82.1 | 63.9 | top |  |
| 14 | Destructive Bindings (278948) | 94.7 |  |  |  | 94.7 | 76.5 | 94.7 | 92.1 | 65.0 | 80.9 | 66.3 | top |  |
| 15 | Marksman Bands (18296) | 94.7 |  |  |  | 94.7 | 75.0 | 94.7 | 88.6 | 69.8 | 78.7 | 61.6 | top |  |
| 16 | Rubicund Armguards (11679) | 93.5 |  |  |  | 93.5 | 75.2 | 93.5 | 91.7 | 77.0 | 78.0 | 62.8 | top, guide |  |
| 17 | Bracers of Unending Watch (278978) | 86.3 |  |  |  | 86.3 | 61.9 | 86.3 | 92.7 | 75.8 | 75.0 | 65.0 | top |  |
| 18 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 92.1 |  |  |  | 92.1 | 74.2 | 92.1 | 88.1 | 71.4 | 76.8 | 60.6 | top |  |
| 19 | Shadowcraft Bracers (16710) | 86.3 |  |  | 5.6 | 91.9 | 69.3 | 91.9 | 83.3 | 62.0 | 77.1 | 60.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Masterwork Bracers of the Monkey (10265, suffix 611) | 91.5 |  |  |  | 91.5 | 73.5 | 91.5 | 87.3 | 70.7 | 76.1 | 60.2 | top |  |
| 21 | Vambraces of Echoing Stone (279494) | 86.8 |  |  |  | 86.8 | 78.6 | 86.8 | 91.4 | 82.5 | 71.9 | 66.7 | top |  |
| 22 | Triumphant Bracers of the Monkey (15679, suffix 611) | 91.0 |  |  |  | 91.0 | 73.1 | 91.0 | 86.8 | 70.3 | 75.7 | 59.9 | top |  |
| 23 | Blackmaw Bindings (287030) | 91.0 |  |  |  | 91.0 | 66.8 | 91.0 | 81.6 | 58.4 | 76.0 | 59.0 | top |  |
| 24 | Bracers of Elsewhere (278943) | 90.9 |  |  |  | 90.9 | 78.0 | 90.9 | 87.8 | 79.7 | 74.1 | 63.1 | top |  |
| 25 | Malefic Bracers (18700) | 89.5 |  |  |  | 89.5 | 71.8 | 89.5 | 88.6 | 65.8 | 73.7 | 57.0 | top |  |
| 26 | Snowdrift Bindings (278321) | 84.5 |  |  |  | 84.5 | 69.4 | 84.5 | 89.5 | 82.1 | 71.0 | 63.3 | top |  |
| 29 | Bracers of Natural Order (278458) | 84.4 |  |  |  | 84.4 | 73.9 | 84.4 | 88.3 | 82.9 | 74.0 | 64.2 | top |  |
| 31 | Tranquil Wristguards (279256) | 81.6 |  |  |  | 81.6 | 70.8 | 81.6 | 86.0 | 80.5 | 70.9 | 61.1 | top, guide |  |
| 35 | Stormroot Bindings (278213) | 80.6 |  |  |  | 80.6 | 66.8 | 80.6 | 82.4 | 75.5 | 70.1 | 61.0 | top |  |
| 39 | Demon Howl Wristguards (18394) | 75.2 |  |  |  | 75.2 | 67.4 | 75.2 | 79.7 | 74.5 | 63.2 | 53.2 | top |  |
| 41 | Bands of The Five Thunders (227017) | 70.3 |  |  | 5.6 | 76.0 | 67.1 | 76.0 | 79.2 | 74.6 | 66.9 | 58.5 | top |  |
| 45 | Premier Mail Wristguards (273353) | 73.2 |  |  |  | 73.2 | 63.4 | 73.2 | 77.3 | 72.4 | 62.2 | 52.8 | top |  |
| 46 | Slashclaw Bracers (13211) | 77.1 |  |  |  | 77.1 | 67.7 | 77.1 | 74.2 | 57.5 | 63.7 | 50.8 | guide |  |
| 48 | Bindings of The Five Thunders (227001) | 70.9 |  |  | 5.6 | 76.5 | 65.0 | 76.5 | 75.3 | 69.4 | 64.2 | 55.4 | set partner |  |
| 65 | Bracers of The Five Thunders (227009) | 63.1 |  |  | 5.6 | 68.7 | 51.0 | 68.7 | 71.2 | 61.9 | 59.0 | 51.0 | set partner |  |
| 80 | Bindings of Elements (16671) | 55.1 |  |  | 6.3 | 61.4 | 48.8 | 61.4 | 63.5 | 55.1 | 52.7 | 45.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Bracers (16703) | 36.4 |  |  | 6.3 | 42.6 | 29.2 | 42.6 | 45.2 | 40.5 | 37.3 | 33.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Magister's Bindings (16683) | 31.7 |  |  | 6.3 | 38.0 | 22.9 | 38.0 | 37.1 | 31.3 | 31.6 | 28.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Devout Bracers (16697) | 29.2 |  |  | 6.3 | 35.5 | 20.4 | 35.5 | 37.2 | 30.6 | 30.8 | 27.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Wildheart Bracers (16714) | 25.2 |  |  | 8.0 | 33.1 | 26.0 | 33.1 | 33.9 | 32.4 | 30.9 | 28.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felclaw Gauntlets (278655) | 183.6 |  |  |  | 183.6 | 140.8 | 183.6 | 173.1 | 138.0 | 153.6 | 121.5 | top |  |
| 2 | Mourning Handguards (279257) | 180.5 |  |  |  | 180.5 | 138.0 | 180.5 | 171.3 | 137.4 | 151.0 | 119.9 | top, guide |  |
| 3 | Longwatch Handguards (278205) | 172.7 |  |  |  | 172.7 | 129.4 | 172.7 | 157.1 | 114.3 | 141.2 | 114.1 | top |  |
| 4 | Quickdraw Gloves (18377) | 166.9 |  |  |  | 166.9 | 130.2 | 166.9 | 159.8 | 88.7 | 132.3 | 101.1 | top |  |
| 5 | Premier Champion's Linked Gauntlets (272539) | 134.3 |  |  | 22.1 | 156.4 | 139.7 | 156.4 | 163.8 | 155.0 | 137.5 | 121.0 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 6 | Gauntlets of Deftness (22410) | 163.6 |  |  |  | 163.6 | 129.0 | 163.6 | 153.2 | 121.5 | 136.6 | 107.2 | top, guide |  |
| 7 | Raider Gloves (272099) | 163.6 |  |  |  | 163.6 | 122.3 | 163.6 | 148.6 | 109.8 | 136.7 | 106.6 | top |  |
| 8 | Mooncrusher Handguards (278924) | 162.7 |  |  |  | 162.7 | 150.5 | 162.7 | 147.2 | 113.4 | 132.1 | 107.2 | top, current | yes |
| 9 | Premier Champion's Mail Gauntlets (273337) | 132.9 |  |  | 22.1 | 155.1 | 136.1 | 155.1 | 162.4 | 153.7 | 135.5 | 118.9 | top |  |
| 10 | Premier Champion's Ringmail Gauntlets (273345) | 129.7 |  |  | 22.1 | 151.9 | 125.4 | 151.9 | 159.1 | 145.1 | 131.4 | 114.9 | top |  |
| 11 | Talons of the Iron Raven (279503) | 157.0 |  |  |  | 157.0 | 145.9 | 157.0 | 116.8 | 94.1 | 125.2 | 105.6 | top |  |
| 12 | Albinofur Grips (280026) | 135.8 |  | 16.3 |  | 152.1 | 127.8 | 152.1 | 148.7 | 127.0 | 129.5 | 106.8 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 151.7 |  |  |  | 151.7 | 117.4 | 151.7 | 141.6 | 105.3 | 124.2 | 103.0 | top |  |
| 14 | Gloves of Bitter Service (278464) | 151.1 |  |  |  | 151.1 | 148.8 | 151.1 | 138.5 | 89.8 | 122.7 | 94.5 | top |  |
| 15 | Desertstalkers's Gauntlets (20713) | 147.6 |  |  |  | 147.6 | 114.8 | 147.6 | 141.0 | 114.5 | 123.5 | 98.3 | top |  |
| 16 | Godhunter Grips (278390) | 138.7 |  |  |  | 138.7 | 113.5 | 138.7 | 129.5 | 100.7 | 117.1 | 93.4 | top |  |
| 17 | Raider Gloves (272100) | 138.6 |  |  |  | 138.6 | 103.8 | 138.6 | 125.7 | 92.8 | 115.9 | 90.4 | top |  |
| 18 | Plaguebat Fur Gloves (18744) | 136.5 |  |  |  | 136.5 | 107.7 | 136.5 | 132.4 | 87.8 | 111.9 | 83.9 | top |  |
| 19 | Raider Handguards (272101) | 129.4 |  |  |  | 129.4 | 111.3 | 129.4 | 134.6 | 126.1 | 111.1 | 94.3 | top |  |
| 20 | Scalegut Clenchers (275616) | 134.4 |  |  |  | 134.4 | 110.9 | 134.4 | 131.1 | 111.2 | 112.7 | 91.1 | top, guide |  |
| 21 | Beaststalker's Gloves (16676) | 127.4 |  |  | 5.6 | 133.1 | 96.4 | 133.1 | 126.5 | 98.7 | 111.7 | 90.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Soulwake Gauntlets (278438) | 121.8 |  |  |  | 121.8 | 95.8 | 121.8 | 129.0 | 110.8 | 99.3 | 89.3 | top |  |
| 24 | Spiritcaller Grips (280952) | 118.6 |  |  | 5.5 | 124.1 | 122.0 | 124.1 | 127.8 | 121.2 | 109.7 | 96.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 27 | Starbreaker Gauntlets (278496) | 120.5 |  |  |  | 120.5 | 107.8 | 120.5 | 126.3 | 115.3 | 102.8 | 94.3 | top |  |
| 29 | Legionmaster's Handgrips (278988) | 121.4 |  |  |  | 121.4 | 124.6 | 121.4 | 121.7 | 108.7 | 97.5 | 87.5 | top |  |
| 30 | Spiritcaller Gauntlets (280949) | 118.6 |  |  | 1.7 | 120.3 | 100.6 | 120.3 | 124.5 | 117.8 | 104.7 | 90.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Spiritcaller Gloves (280958) | 117.3 |  |  | 1.5 | 118.8 | 103.8 | 118.8 | 122.3 | 109.6 | 102.0 | 88.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Savage Gladiator Grips (11730) | 117.9 |  |  | 4.3 | 122.1 | 98.1 | 122.1 | 120.2 | 103.0 | 103.9 | 85.5 | set partner |  |
| 37 | Voone's Vice Grips (13963) | 116.0 |  |  |  | 116.0 | 113.6 | 116.0 | 114.0 | 96.7 | 96.8 | 77.7 | top, guide |  |
| 38 | Thunderwake Handguards (278510) | 110.6 |  |  |  | 110.6 | 112.8 | 110.6 | 115.8 | 108.6 | 94.8 | 80.8 | top |  |
| 39 | Premier Linked Grips (272485) | 101.1 |  |  | 9.0 | 110.1 | 97.6 | 110.1 | 115.5 | 108.7 | 95.7 | 83.0 | top |  |
| 40 | Premier Mail Vices (272617) | 100.5 |  |  | 9.5 | 110.0 | 96.4 | 110.0 | 115.3 | 108.7 | 95.2 | 82.4 | set partner |  |
| 45 | Premier Ringmail Vices (273358) | 97.6 |  |  | 9.2 | 106.8 | 89.4 | 106.8 | 112.0 | 102.5 | 91.4 | 78.7 | set partner |  |
| 46 | Spiritcaller Grips (273933) | 102.8 |  |  | 5.5 | 108.2 | 106.9 | 108.2 | 111.4 | 105.7 | 95.8 | 83.9 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 48 | Edgemaster's Handguards (14551) | 44.9 |  | 58.1 |  | 103.0 | 110.4 | 103.0 | 86.5 | 100.9 | 93.5 | 93.2 | top |  |
| 51 | Spiritcaller Gauntlets (273937) | 102.9 |  |  | 1.7 | 104.7 | 87.4 | 104.7 | 108.3 | 102.5 | 91.1 | 78.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Shadowcraft Gloves (16712) | 101.4 |  |  | 5.6 | 107.0 | 75.2 | 107.0 | 99.7 | 73.3 | 90.0 | 72.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Spiritcaller Gloves (276539) | 102.0 |  |  | 1.5 | 103.4 | 91.1 | 103.4 | 106.5 | 95.6 | 88.9 | 76.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 59 | Fists of The Five Thunders (227022) | 93.2 |  |  | 5.6 | 98.8 | 88.4 | 98.8 | 104.2 | 94.7 | 83.0 | 77.0 | set partner |  |
| 63 | Bloodmail Gauntlets (14615) | 90.6 |  |  | 6.2 | 96.8 | 86.4 | 96.8 | 102.4 | 92.8 | 81.1 | 75.0 | set partner |  |
| 72 | Gauntlets of The Five Thunders (227006) | 88.1 |  |  | 5.6 | 93.8 | 84.6 | 93.8 | 97.5 | 87.5 | 80.7 | 69.7 | set partner |  |
| 81 | Grasp of The Five Thunders (227014) | 82.7 |  |  | 5.6 | 88.3 | 62.6 | 88.3 | 91.4 | 77.5 | 75.3 | 64.9 | set partner |  |
| 117 | Gauntlets of Elements (16672) | 66.3 |  |  | 6.3 | 72.6 | 61.3 | 72.6 | 74.3 | 62.3 | 62.1 | 53.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Cadaverous Gloves (14640) | 58.3 |  |  | 2.7 | 61.0 | 56.8 | 61.0 | 63.6 | 59.7 | 52.8 | 45.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 143 | Dreadmist Wraps (16705) | 44.8 |  |  | 6.3 | 51.1 | 40.7 | 51.1 | 54.2 | 44.5 | 43.2 | 38.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Magister's Gloves (16684) | 38.7 |  |  | 6.3 | 45.0 | 23.3 | 45.0 | 47.1 | 38.1 | 39.0 | 35.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Devout Gloves (16692) | 37.2 |  |  | 6.3 | 43.5 | 21.1 | 43.5 | 45.4 | 35.1 | 37.3 | 33.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Stormshroud Gloves (21278) | 34.6 |  |  | 0.7 | 35.3 | 45.0 | 35.3 | 37.7 | 31.9 | 26.8 | 27.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 174 | Wildheart Gloves (16717) | 31.4 |  |  | 8.0 | 39.4 | 16.7 | 39.4 | 39.6 | 27.7 | 33.9 | 30.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 256.9 |  |  |  | 256.9 | 198.2 | 256.9 | 239.1 | 132.0 | 209.8 | 149.6 | top, current | yes |
| 2 | Blackmaw Chain Belt (280067) | 190.3 |  |  |  | 190.3 | 148.2 | 190.3 | 176.8 | 116.6 | 147.3 | 122.1 | top, guide |  |
| 3 | Darklash Girdle (278951) | 187.2 |  |  |  | 187.2 | 143.6 | 187.2 | 178.6 | 139.8 | 153.5 | 126.9 | top |  |
| 4 | Belt of Endless Marches (278256) | 178.2 |  |  |  | 178.2 | 124.8 | 178.2 | 162.3 | 118.8 | 148.4 | 115.6 | top |  |
| 5 | Mugger's Belt (18505) | 64.7 |  | 97.5 |  | 162.2 | 154.9 | 162.2 | 167.9 | 160.0 | 148.4 | 145.6 | top |  |
| 6 | Veilpiercer Girdle (280070) | 154.0 |  |  |  | 154.0 | 117.1 | 154.0 | 148.9 | 79.1 | 124.4 | 88.1 | top |  |
| 7 | Vosh'gajin's Strand (13962) | 149.3 |  |  |  | 149.3 | 122.4 | 149.3 | 146.2 | 71.3 | 108.3 | 91.5 | top |  |
| 8 | Lover's Guile (278965) | 143.0 |  |  |  | 143.0 | 122.5 | 143.0 | 132.5 | 101.3 | 119.9 | 94.7 | top |  |
| 9 | Premier Legionnaire's Mail Waistband (273338) | 131.7 |  |  |  | 131.7 | 109.8 | 131.7 | 139.6 | 130.8 | 112.3 | 96.2 | top |  |
| 10 | Scalegut Belt (275617) | 136.8 |  |  |  | 136.8 | 110.2 | 136.8 | 130.6 | 107.7 | 114.6 | 91.9 | top, guide |  |
| 11 | Sash of the Grand Hunt (22207) | 133.0 |  |  |  | 133.0 | 103.9 | 133.0 | 126.6 | 102.1 | 111.0 | 88.0 | top |  |
| 12 | Premier Legionnaire's Linked Waistband (272540) | 124.4 |  |  |  | 124.4 | 107.0 | 124.4 | 132.0 | 123.5 | 106.6 | 91.3 | top |  |
| 13 | Premier Legionnaire's Ringmail Waistband (273346) | 123.7 |  |  |  | 123.7 | 96.5 | 123.7 | 130.9 | 117.3 | 104.2 | 88.7 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 127.3 |  |  |  | 127.3 | 107.4 | 127.3 | 128.2 | 72.3 | 103.9 | 74.2 | top |  |
| 15 | Dinosaur Hide Belt (287040) | 128.0 |  |  |  | 128.0 | 104.0 | 128.0 | 124.4 | 103.3 | 106.6 | 85.1 | top |  |
| 16 | Bloodmail Belt (14614) | 121.8 |  |  | 6.2 | 128.0 | 103.0 | 128.0 | 123.3 | 102.7 | 109.6 | 89.9 | top |  |
| 17 | Moonsplitter Cord (278308) | 127.6 |  |  |  | 127.6 | 100.5 | 127.6 | 113.6 | 76.9 | 103.4 | 84.2 | top |  |
| 18 | Foresight Girdle of the Monkey (13387, suffix 621) | 125.6 |  |  |  | 125.6 | 101.0 | 125.6 | 119.5 | 96.5 | 104.6 | 82.5 | top |  |
| 19 | Warpwood Binding (18393) | 125.2 |  |  |  | 125.2 | 100.0 | 125.2 | 121.0 | 95.7 | 101.5 | 85.7 | top, guide |  |
| 20 | Warbelt of the Wildlord (279497) | 118.2 |  |  |  | 118.2 | 113.6 | 118.2 | 123.9 | 116.3 | 103.6 | 89.7 | top |  |
| 21 | Marksman's Girdle (22232) | 123.5 |  |  |  | 123.5 | 101.4 | 123.5 | 109.6 | 77.2 | 102.2 | 77.9 | top |  |
| 22 | Girdle of Soothing Winds (278295) | 115.9 |  |  |  | 115.9 | 97.7 | 115.9 | 123.0 | 112.0 | 96.5 | 87.7 | top |  |
| 26 | Frostwolf Mail Belt (19088) | 119.9 |  |  |  | 119.9 | 92.7 | 119.9 | 115.3 | 94.8 | 100.6 | 80.6 | guide |  |
| 27 | Starcaller Cord (279489) | 116.7 |  |  |  | 116.7 | 99.4 | 116.7 | 117.7 | 109.0 | 98.3 | 84.5 | top |  |
| 29 | Waistband of Ala'ro (278320) | 110.6 |  |  |  | 110.6 | 106.2 | 110.6 | 116.1 | 108.9 | 95.0 | 81.4 | top |  |
| 31 | Big Basher's Belt (286619) | 21.6 |  | 92.9 |  | 114.5 | 114.3 | 114.5 | 115.0 | 113.6 | 112.2 | 109.5 | top |  |
| 32 | Belt of Faded Steps (278416) | 105.4 |  |  |  | 105.4 | 91.8 | 105.4 | 112.1 | 101.6 | 88.3 | 81.0 | top |  |
| 33 | Grovemender's Cinch (278392) | 105.8 |  |  |  | 105.8 | 90.5 | 105.8 | 111.7 | 101.4 | 88.2 | 80.7 | top |  |
| 39 | Beaststalker's Belt (16680) | 101.1 |  |  | 5.6 | 106.7 | 76.9 | 106.7 | 102.0 | 79.7 | 90.7 | 74.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Shadowcraft Belt (16713) | 98.6 |  |  | 5.6 | 104.2 | 72.5 | 104.2 | 96.9 | 70.7 | 87.7 | 70.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Cord of The Five Thunders (227008) | 90.1 |  |  | 5.6 | 95.7 | 83.3 | 95.7 | 101.1 | 91.7 | 79.8 | 73.9 | set partner |  |
| 54 | Sash of The Five Thunders (227010) | 88.9 |  |  | 5.6 | 94.6 | 71.9 | 94.6 | 99.2 | 85.9 | 79.2 | 70.8 | set partner |  |
| 58 | Defiler's Mail Girdle (20195) | 85.2 |  |  | 5.7 | 90.9 | 77.0 | 90.9 | 96.4 | 87.1 | 75.1 | 69.5 | set partner |  |
| 62 | Defiler's Chain Girdle (20150) | 84.7 |  |  | 5.7 | 90.3 | 84.5 | 90.3 | 95.4 | 86.2 | 74.6 | 68.9 | set partner |  |
| 67 | Girdle of The Five Thunders (227018) | 84.0 |  |  | 5.6 | 89.6 | 90.2 | 89.6 | 93.3 | 87.8 | 78.5 | 68.1 | set partner |  |
| 76 | Cadaverous Belt (14636) | 82.9 |  |  | 2.7 | 85.6 | 73.5 | 85.6 | 86.2 | 65.8 | 67.5 | 60.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 92 | Cord of Elements (16673) | 72.7 |  |  | 6.3 | 79.0 | 60.4 | 79.0 | 79.0 | 70.0 | 67.5 | 58.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defiler's Leather Girdle (20190) | 66.9 |  |  | 5.7 | 72.6 | 68.4 | 72.6 | 76.8 | 68.9 | 59.7 | 56.6 | set partner |  |
| 97 | Defiler's Lizardhide Girdle (20171) | 67.5 |  |  | 4.2 | 71.7 | 59.4 | 71.7 | 76.4 | 68.3 | 58.8 | 55.7 | set partner |  |
| 130 | Wildheart Belt (16716) | 50.1 |  |  | 8.0 | 58.0 | 37.6 | 58.0 | 60.7 | 52.7 | 50.6 | 45.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Dreadmist Belt (16702) | 44.7 |  |  | 6.3 | 51.0 | 32.0 | 51.0 | 52.2 | 44.8 | 43.7 | 39.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Magister's Belt (16685) | 36.9 |  |  | 6.3 | 43.1 | 30.2 | 43.1 | 43.9 | 41.2 | 38.1 | 34.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Devout Belt (16696) | 29.5 |  |  | 6.3 | 35.8 | 17.1 | 35.8 | 37.2 | 31.2 | 31.9 | 29.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 2011 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Premier General's Linked Leggings (272544) | 236.4 |  |  | 22.1 | 258.6 | 222.8 | 258.6 | 263.1 | 214.7 | 210.8 | 187.2 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 2 | Outrider's Chain Leggings (22673) | 253.5 |  |  |  | 253.5 | 210.3 | 253.5 | 235.7 | 179.0 | 207.6 | 166.4 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 237.2 |  |  |  | 237.2 | 185.6 | 237.2 | 221.0 | 173.0 | 199.1 | 157.6 | top, guide |  |
| 4 | Greatbear Legguards (278958) | 237.1 |  |  |  | 237.1 | 201.2 | 237.1 | 214.1 | 148.6 | 193.2 | 150.6 | top, current | yes |
| 5 | Prestor's Stride (278553) | 231.0 |  |  |  | 231.0 | 191.0 | 231.0 | 219.3 | 176.7 | 193.4 | 153.1 | top |  |
| 6 | Outrider's Leather Pants (22740) | 224.0 |  |  |  | 224.0 | 174.9 | 224.0 | 213.3 | 165.8 | 182.8 | 149.2 | top |  |
| 7 | Warstrife Leggings (11821) | 222.3 |  |  |  | 222.3 | 179.0 | 222.3 | 215.9 | 127.1 | 172.5 | 137.4 | top |  |
| 8 | Premier General's Mail Leggings (273342) | 188.2 |  |  | 22.1 | 210.4 | 186.3 | 210.4 | 222.1 | 205.8 | 178.6 | 160.4 | top |  |
| 9 | Leggings of Borrowed Flesh (278436) | 221.3 |  |  |  | 221.3 | 167.1 | 221.3 | 203.0 | 151.7 | 182.4 | 146.9 | top |  |
| 10 | Premier General's Ringmail Leggings (273350) | 186.4 |  |  | 22.1 | 208.6 | 184.5 | 208.6 | 220.5 | 204.2 | 176.8 | 158.6 | top |  |
| 11 | Leggings of Forgotten Duty (278248) | 214.5 |  |  |  | 214.5 | 187.3 | 214.5 | 208.1 | 128.8 | 175.5 | 131.3 | top |  |
| 12 | Nightsaber Leggings (279488) | 207.5 |  |  |  | 207.5 | 169.7 | 207.5 | 195.1 | 152.1 | 172.0 | 135.2 | top |  |
| 13 | Tristam Legguards (12964) | 203.3 |  |  |  | 203.3 | 173.2 | 203.3 | 201.2 | 142.7 | 154.7 | 137.0 | top, guide |  |
| 14 | Dusksong Dungarees (278294) | 198.4 |  |  |  | 198.4 | 163.8 | 198.4 | 171.8 | 144.8 | 158.5 | 136.8 | top |  |
| 15 | Leggings of Freedom and Sorrow (270115) | 194.5 |  |  |  | 194.5 | 153.4 | 194.5 | 185.6 | 113.8 | 158.8 | 115.7 | top |  |
| 16 | Beaststalker's Pants (16678) | 187.3 |  |  | 5.6 | 192.9 | 140.1 | 192.9 | 177.4 | 132.4 | 161.9 | 128.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Leggings (280954) | 173.6 |  |  | 5.5 | 179.1 | 159.7 | 179.1 | 186.5 | 173.0 | 153.7 | 138.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Leggings of Destruction (18524) | 185.4 |  |  |  | 185.4 | 150.1 | 185.4 | 183.9 | 153.4 | 152.3 | 128.3 | top, guide |  |
| 19 | Spearfisher's Waders (287031) | 184.5 |  |  |  | 184.5 | 140.1 | 184.5 | 170.2 | 115.5 | 145.9 | 120.3 | top |  |
| 20 | Savage Gladiator Leggings (11728) | 179.3 |  |  | 4.3 | 183.6 | 151.1 | 183.6 | 176.5 | 145.8 | 155.0 | 125.0 | top |  |
| 21 | Spiritcaller Pants (280947) | 173.6 |  |  | 1.7 | 175.3 | 139.4 | 175.3 | 182.8 | 162.1 | 146.9 | 131.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Cured Staghide Leggings (276339) | 182.5 |  |  |  | 182.5 | 144.4 | 182.5 | 173.5 | 99.4 | 148.5 | 106.1 | top |  |
| 23 | Kaldorei Resistance Leggings (278511) | 182.0 |  |  |  | 182.0 | 151.2 | 182.0 | 182.2 | 159.6 | 155.8 | 129.3 | top |  |
| 25 | Spiritcaller Kilt (280960) | 170.7 |  |  | 1.5 | 172.2 | 149.8 | 172.2 | 177.8 | 168.2 | 149.7 | 129.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 26 | Premier Linked Leggings (272488) | 161.3 |  |  | 9.0 | 170.2 | 147.9 | 170.2 | 175.0 | 149.1 | 140.6 | 122.9 | top |  |
| 29 | Leggings of Ancient Council (278443) | 163.1 |  |  |  | 163.1 | 145.2 | 163.1 | 172.0 | 156.3 | 135.3 | 122.9 | top |  |
| 32 | Bloodmail Legguards (14612) | 161.8 |  |  | 6.2 | 168.0 | 137.6 | 168.0 | 165.1 | 141.8 | 144.0 | 119.0 | set partner |  |
| 38 | Spiritcaller Leggings (273932) | 151.5 |  |  | 5.5 | 156.9 | 141.0 | 156.9 | 163.5 | 151.4 | 134.4 | 122.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 39 | Shadowcraft Pants (16709) | 157.5 |  |  | 5.6 | 163.2 | 112.4 | 163.2 | 149.1 | 106.1 | 135.2 | 106.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Overgrowth Leggings (279516) | 154.4 |  |  |  | 154.4 | 144.1 | 154.4 | 161.6 | 151.7 | 132.8 | 113.5 | top |  |
| 45 | Premier Mail Legguards (272636) | 141.0 |  |  | 9.5 | 150.5 | 134.1 | 150.5 | 158.7 | 147.5 | 127.6 | 112.0 | top |  |
| 46 | Spiritcaller Pants (273936) | 149.0 |  |  | 1.7 | 150.8 | 120.5 | 150.8 | 157.5 | 139.6 | 125.9 | 113.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Premier Ringmail Legguards (273359) | 137.8 |  |  | 9.2 | 147.0 | 129.6 | 147.0 | 155.1 | 144.0 | 124.4 | 109.1 | set partner |  |
| 52 | Spiritcaller Kilt (276538) | 145.8 |  |  | 1.5 | 147.3 | 128.0 | 147.3 | 152.1 | 144.0 | 128.2 | 110.9 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 58 | Legplates of The Five Thunders (227020) | 132.4 |  |  | 5.6 | 138.0 | 120.8 | 138.0 | 143.9 | 135.2 | 120.7 | 104.4 | set partner |  |
| 72 | Leggings of The Five Thunders (227012) | 123.0 |  |  | 5.6 | 128.7 | 97.8 | 128.7 | 133.5 | 116.8 | 109.7 | 93.8 | set partner |  |
| 74 | Kilt of The Five Thunders (227005) | 120.7 |  |  | 5.6 | 126.3 | 113.4 | 126.3 | 130.7 | 117.6 | 108.7 | 93.2 | set partner |  |
| 92 | Cadaverous Leggings (14638) | 110.1 |  |  | 2.7 | 112.8 | 98.0 | 112.8 | 114.9 | 92.7 | 90.6 | 80.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 101 | Kilt of Elements (16668) | 105.9 |  |  | 6.3 | 112.1 | 82.0 | 112.1 | 112.3 | 95.1 | 94.5 | 81.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Stormshroud Pants (15057) | 106.7 |  |  | 0.7 | 107.4 | 91.2 | 107.4 | 106.9 | 62.9 | 72.8 | 75.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Defias Enforcer's Legguards (276746) | 104.7 |  |  |  | 104.7 | 89.1 | 104.7 | 91.5 | 63.6 | 87.1 | 65.5 | unvalued: set not in the sim |  |
| 132 | Wildheart Kilt (16719) | 79.9 |  |  | 8.0 | 87.8 | 63.4 | 87.8 | 91.8 | 80.1 | 76.9 | 68.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Dreadmist Leggings (16699) | 62.2 |  |  | 6.3 | 68.5 | 37.9 | 68.5 | 72.0 | 58.2 | 58.5 | 52.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Devout Skirt (16694) | 55.4 |  |  | 6.3 | 61.7 | 30.1 | 61.7 | 64.6 | 50.3 | 52.6 | 47.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | The Postmaster's Trousers (13389) | 57.7 |  |  | 3.2 | 61.0 | 33.9 | 61.0 | 64.1 | 53.5 | 52.6 | 47.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 177 | Magister's Leggings (16687) | 54.0 |  |  | 6.3 | 60.2 | 40.4 | 60.2 | 63.2 | 49.8 | 51.3 | 45.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1685 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pulsewalker Boots (278919) | 188.9 |  |  |  | 188.9 | 150.5 | 188.9 | 177.9 | 136.9 | 154.0 | 125.5 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 183.4 |  |  |  | 183.4 | 153.0 | 183.4 | 172.3 | 137.2 | 153.9 | 121.7 | top, current | yes |
| 3 | Ash Covered Boots (18716) | 183.1 |  |  |  | 183.1 | 141.8 | 183.1 | 171.5 | 100.1 | 140.1 | 113.4 | top |  |
| 4 | Stillwater Striders (278930) | 171.8 |  |  |  | 171.8 | 130.3 | 171.8 | 159.6 | 117.8 | 139.2 | 113.3 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 170.8 |  |  |  | 170.8 | 126.3 | 170.8 | 153.0 | 110.6 | 141.4 | 108.3 | top |  |
| 6 | Ashleaf Treads (278409) | 160.7 |  |  |  | 160.7 | 150.9 | 160.7 | 165.0 | 112.1 | 133.1 | 101.1 | top |  |
| 7 | Premier Centurion's Mail Boots (273336) | 133.5 |  |  | 22.1 | 155.6 | 139.7 | 155.6 | 163.9 | 151.5 | 132.3 | 120.3 | top |  |
| 8 | Drudge Boots (21532) | 161.2 |  |  |  | 161.2 | 129.5 | 161.2 | 151.5 | 125.9 | 138.1 | 113.9 | top |  |
| 9 | Foreststalker Treads (278480) | 160.0 |  |  |  | 160.0 | 123.8 | 160.0 | 152.0 | 116.1 | 129.6 | 107.0 | top |  |
| 10 | Premier Centurion's Linked Boots (272538) | 129.5 |  |  | 22.1 | 151.6 | 136.7 | 151.6 | 158.1 | 149.5 | 133.7 | 117.6 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 11 | Beaststalker's Boots (16675) | 152.4 |  |  | 5.6 | 158.0 | 124.2 | 158.0 | 146.3 | 114.3 | 132.5 | 104.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Wind Dancer Boots (13260) | 157.8 |  |  |  | 157.8 | 113.0 | 157.8 | 145.0 | 84.6 | 119.5 | 100.0 | top |  |
| 13 | Defiler's Chain Greaves (20154) | 150.9 |  |  | 5.7 | 156.5 | 125.3 | 156.5 | 150.9 | 125.1 | 131.8 | 106.3 | top, guide |  |
| 14 | Defiler's Mail Greaves (20199) | 150.9 |  |  | 5.7 | 156.5 | 125.3 | 156.5 | 150.9 | 125.1 | 131.8 | 106.3 | top |  |
| 15 | Premier Centurion's Ringmail Boots (273344) | 126.4 |  |  | 22.1 | 148.6 | 131.4 | 148.6 | 155.1 | 146.6 | 130.0 | 113.6 | top |  |
| 16 | Timmy's Galoshes (13402) | 149.2 |  |  |  | 149.2 | 115.3 | 149.2 | 140.3 | 111.7 | 124.8 | 98.5 | top, guide |  |
| 17 | Savage Gladiator Greaves (11731) | 139.7 |  |  | 4.3 | 144.0 | 118.1 | 144.0 | 137.5 | 112.5 | 121.7 | 97.9 | top, guide |  |
| 18 | Swiftdart Battleboots (13284) | 143.7 |  |  |  | 143.7 | 111.1 | 143.7 | 135.5 | 108.3 | 120.3 | 95.0 | top, guide |  |
| 19 | Boots of Ferocity (22472) | 141.6 |  |  |  | 141.6 | 115.1 | 141.6 | 137.1 | 86.8 | 117.1 | 87.1 | top |  |
| 20 | Octoclaw Chain Boots (280017) | 138.5 |  |  |  | 138.5 | 109.7 | 138.5 | 135.8 | 115.0 | 116.4 | 94.1 | top |  |
| 21 | Spiritcaller Treads (280953) | 126.1 |  |  | 5.5 | 131.5 | 120.0 | 131.5 | 136.3 | 125.9 | 113.0 | 103.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Flame Walkers (18047) | 134.9 |  |  |  | 134.9 | 115.2 | 134.9 | 133.5 | 94.1 | 102.3 | 89.5 | top |  |
| 24 | Spiritcaller Boots (280959) | 127.5 |  |  | 1.5 | 129.0 | 114.3 | 129.0 | 132.7 | 125.7 | 112.4 | 97.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Spiritcaller Greaves (280945) | 124.3 |  |  | 1.7 | 126.0 | 99.7 | 126.0 | 129.7 | 116.5 | 108.3 | 93.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Defiler's Leather Boots (20186) | 122.7 |  |  | 5.7 | 128.4 | 105.4 | 128.4 | 124.3 | 103.6 | 108.2 | 87.9 | set partner |  |
| 32 | Shadowcraft Boots (16711) | 122.7 |  |  | 5.6 | 128.3 | 100.2 | 128.3 | 116.0 | 86.1 | 107.2 | 83.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Spiritcaller Treads (273935) | 111.1 |  |  | 5.5 | 116.5 | 106.1 | 116.5 | 121.1 | 111.4 | 99.6 | 92.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 42 | Bloodmail Boots (14616) | 114.5 |  |  | 6.2 | 120.7 | 111.5 | 120.7 | 118.8 | 102.8 | 103.6 | 85.7 | set partner |  |
| 43 | Flickerstep Treads (278937) | 115.4 |  |  |  | 115.4 | 100.1 | 115.4 | 120.6 | 112.9 | 100.6 | 86.3 | top |  |
| 50 | Premier Mail Walkers (272484) | 100.9 |  |  | 9.5 | 110.4 | 98.8 | 110.4 | 116.1 | 107.5 | 93.5 | 82.8 | set partner |  |
| 51 | Spiritcaller Boots (276541) | 111.1 |  |  | 1.5 | 112.5 | 99.8 | 112.5 | 115.8 | 109.7 | 98.1 | 84.9 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 52 | Defiler's Lizardhide Boots (20167) | 111.0 |  |  | 4.2 | 115.3 | 93.8 | 115.3 | 114.2 | 98.4 | 97.7 | 80.6 | set partner |  |
| 53 | Premier Linked Greaves (272609) | 100.5 |  |  | 9.0 | 109.5 | 99.0 | 109.5 | 114.4 | 107.7 | 95.0 | 82.0 | set partner |  |
| 54 | Treads of The Five Thunders (227023) | 104.3 |  |  | 5.6 | 109.9 | 88.5 | 109.9 | 114.3 | 102.8 | 95.5 | 83.3 | set partner |  |
| 57 | Premier Ringmail Walkers (273355) | 99.0 |  |  | 9.2 | 108.2 | 95.2 | 108.2 | 113.3 | 106.6 | 93.3 | 80.2 | set partner |  |
| 59 | Spiritcaller Greaves (273939) | 107.8 |  |  | 1.7 | 109.5 | 87.0 | 109.5 | 112.8 | 101.5 | 94.2 | 81.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 63 | Slippers of The Five Thunders (227007) | 102.7 |  |  | 5.6 | 108.3 | 85.2 | 108.3 | 112.1 | 100.4 | 93.6 | 81.0 | set partner |  |
| 74 | Greaves of The Five Thunders (227015) | 95.5 |  |  | 5.6 | 101.1 | 67.4 | 101.1 | 104.7 | 86.5 | 85.6 | 73.7 | set partner |  |
| 81 | Boots of Elements (16670) | 95.3 |  |  | 6.3 | 101.6 | 74.0 | 101.6 | 95.8 | 72.4 | 85.9 | 70.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Cadaverous Walkers (14641) | 83.6 |  |  | 2.7 | 86.3 | 77.5 | 86.3 | 91.5 | 85.7 | 73.3 | 62.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 139 | Dreadmist Sandals (16704) | 57.5 |  |  | 6.3 | 63.8 | 45.1 | 63.8 | 67.8 | 59.3 | 54.6 | 48.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Defias Enforcer's Prowlers (287021) | 63.5 |  |  |  | 63.5 | 56.6 | 63.5 | 67.5 | 63.2 | 53.8 | 46.0 | unvalued: set not in the sim |  |
| 145 | Wildheart Boots (16715) | 55.0 |  |  | 8.0 | 63.0 | 39.7 | 63.0 | 65.6 | 53.9 | 53.8 | 47.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | The Postmaster's Treads (13391) | 54.0 |  |  | 3.2 | 57.3 | 39.4 | 57.3 | 60.9 | 54.6 | 49.4 | 43.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 173 | Devout Sandals (16691) | 40.2 |  |  | 6.3 | 46.5 | 23.6 | 46.5 | 48.7 | 38.0 | 39.7 | 35.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Magister's Boots (16682) | 38.8 |  |  | 6.3 | 45.1 | 23.7 | 45.1 | 46.9 | 37.9 | 39.2 | 35.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Stormcloth Boots (10039) | 42.0 |  |  |  | 42.0 | 38.0 | 42.0 | 44.2 | 41.8 | 36.7 | 32.6 | unvalued: set not in the sim |  |

## finger (33 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 125.7 |  |  |  | 125.7 | 105.9 | 125.7 | 127.9 | 77.3 | 102.9 | 75.1 | top, current | yes |
| 2 | Drakeclaw Band of Eluding (10795, suffix 1769) | 117.8 |  |  |  | 117.8 | 87.3 | 117.8 | 106.0 | 39.0 | 85.3 | 67.6 | top |  |
| 2 | Drakeclaw Band of the Monkey (10795, suffix 610) | 87.3 |  |  |  | 87.3 | 65.6 | 87.3 | 82.1 | 45.9 | 70.9 | 50.8 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 105.6 |  |  |  | 105.6 | 94.6 | 105.6 | 90.2 | 58.4 | 82.3 | 64.2 | top, current | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 99.1 |  |  |  | 99.1 | 89.2 | 99.1 | 83.0 | 51.7 | 76.9 | 59.5 | top, guide |  |
| 5 | The Uncertain Circle (278945) | 98.3 |  |  |  | 98.3 | 75.7 | 98.3 | 71.3 | 59.9 | 78.5 | 65.6 | top |  |
| 6 | Ring of Awareness (272409) | 98.2 |  |  |  | 98.2 | 80.6 | 98.2 | 97.9 | 44.1 | 79.5 | 54.1 | top |  |
| 7 | Basaltus' Seal (278269) | 89.2 |  |  |  | 89.2 | 78.2 | 89.2 | 96.0 | 56.2 | 97.6 | 82.9 | top |  |
| 8 | Prismatic Band of Eluding (12017, suffix 1772) | 88.8 |  |  |  | 88.8 | 63.2 | 88.8 | 77.4 | 32.4 | 62.5 | 54.3 | top |  |
| 9 | Band of the Steadfast Hero (22331) | 85.9 |  |  |  | 85.9 | 70.5 | 85.9 | 86.6 | 44.0 | 69.7 | 48.9 | top |  |
| 10 | Tracker's Signet of Vigilance (275975) | 86.6 |  |  |  | 86.6 | 79.0 | 86.6 | 70.3 | 45.1 | 66.8 | 52.5 | top, guide |  |
| 11 | Jungle Ring of Eluding (12016, suffix 1771) | 85.1 |  |  |  | 85.1 | 60.8 | 85.1 | 74.5 | 30.7 | 59.5 | 52.1 | top |  |
| 12 | Ezra's Seal of Authenticity (276396) | 81.8 |  |  |  | 81.8 | 65.8 | 81.8 | 81.2 | 45.1 | 62.5 | 51.6 | top |  |
| 13 | Purified Loop (278927) | 80.2 |  |  |  | 80.2 | 62.1 | 80.2 | 81.6 | 44.6 | 65.1 | 46.5 | top |  |
| 14 | Dark Iron Ring of Eluding (11945, suffix 1766) | 81.4 |  |  |  | 81.4 | 58.5 | 81.4 | 71.5 | 29.1 | 56.5 | 49.9 | top |  |
| 15 | Arctic Ring of Eluding (12014, suffix 1766) | 81.4 |  |  |  | 81.4 | 58.5 | 81.4 | 71.5 | 29.1 | 56.5 | 49.9 | top |  |
| 16 | Swamp Ring of Eluding (12015, suffix 1766) | 81.4 |  |  |  | 81.4 | 58.5 | 81.4 | 71.5 | 29.1 | 56.5 | 49.9 | top |  |
| 17 | Ring of Demonic Potency (18315) | 78.9 |  |  |  | 78.9 | 64.1 | 78.9 | 79.1 | 37.0 | 63.2 | 42.7 | top |  |
| 18 | Naglering (11669) | 76.3 | 0.4 |  |  | 76.7 | 64.6 | 76.7 | 77.8 | 46.3 | 62.3 | 44.8 | top |  |
| 19 | Gloomrunner's Ring (278426) | 75.8 |  |  |  | 75.8 | 70.6 | 75.8 | 69.6 | 51.1 | 62.5 | 48.6 | top |  |
| 20 | Innervating Band (18701) | 74.4 |  |  |  | 74.4 | 51.5 | 74.4 | 65.9 | 45.5 | 61.3 | 46.8 | top |  |
| 34 | Initiate's Signet of Vigilance (275971) | 69.7 |  |  |  | 69.7 | 65.3 | 69.7 | 52.9 | 34.1 | 53.2 | 42.4 | top |  |
| 35 | Cutthroat's Signet (272408) | 68.6 |  |  |  | 68.6 | 58.5 | 68.6 | 60.5 | 41.5 | 56.5 | 43.1 | top, guide |  |
| 36 | Nighthunt Signet (278547) | 66.8 |  |  |  | 66.8 | 48.0 | 66.8 | 62.9 | 49.6 | 57.7 | 48.1 | top |  |
| 37 | Ring of Root and Star (278506) | 66.7 |  |  |  | 66.7 | 64.6 | 66.7 | 49.9 | 43.6 | 51.9 | 45.9 | top |  |
| 38 | Myrmidon's Signet (2246) | 66.6 |  |  |  | 66.6 | 51.3 | 66.6 | 65.6 | 54.0 | 56.3 | 46.6 | top, guide |  |
| 39 | Ring of Binding (18813) | 66.5 |  |  |  | 66.5 | 60.9 | 66.5 | 56.9 | 29.6 | 52.6 | 39.5 | top |  |
| 43 | Band of Flesh (13373) | 57.1 |  |  |  | 57.1 | 46.8 | 57.1 | 58.8 | 51.8 | 48.1 | 40.3 | top |  |
| 45 | Ouroboros Ring (260216) | 53.7 |  |  |  | 53.7 | 48.1 | 53.7 | 57.1 | 53.4 | 45.7 | 39.0 | top |  |
| 46 | Ring of Protection (15855) | 53.9 |  |  |  | 53.9 | 49.2 | 53.9 | 56.5 | 52.7 | 45.2 | 37.5 | top |  |
| 49 | Thrall's Resolve (12544) | 51.7 |  |  |  | 51.7 | 48.1 | 51.7 | 54.0 | 50.4 | 44.2 | 37.1 | top |  |
| 118 | The Postmaster's Seal (13392) | 20.8 |  |  | 3.2 | 24.0 | 10.2 | 24.0 | 25.1 | 18.3 | 20.8 | 19.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (49 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 122.8 |  |  |  | 122.8 | 95.8 | 122.8 | 115.6 | 33.0 | 88.0 | 66.1 | top, current | yes |
| 2 | Defender's Grip Stabilizer (272440) | 106.2 | 13.1 |  |  | 119.3 | 99.2 | 119.3 | 115.6 | 40.1 | 97.0 | 63.7 | top, guide |  |
| 3 | Frostwolf Insignia Rank 6 (17909) | 111.7 |  |  |  | 111.7 | 83.7 | 111.7 | 101.6 | 34.5 | 70.9 | 69.1 | top, current: unmodelled use | yes |
| 4 | Seed of Eternity (278208) | 103.4 | 0.3 |  |  | 103.7 | 84.3 | 103.7 | 103.0 | 43.4 | 82.8 | 54.7 | top |  |
| 5 | The Lion Horn of Stormwind (14557) | 65.4 | 32.6 |  |  | 98.0 | 85.6 | 98.0 | 95.7 | 49.2 | 84.2 | 63.7 | top |  |
| 6 | Vigilance Charm (18370) | 3.7 | 68.3 |  |  | 72.1 | 72.4 | 72.1 | 72.2 | 72.0 | 72.6 | 72.8 | top, guide |  |
| 7 | Arena Grand Master (19024) | 55.8 | 15.4 |  |  | 71.2 | 57.3 | 71.2 | 66.2 | 32.7 | 50.9 | 50.0 | top |  |
| 8 | Mark of Tyranny (13966) | 55.8 | 0.2 |  |  | 56.0 | 42.1 | 56.0 | 51.0 | 17.5 | 35.7 | 34.8 | top, guide |  |
| 9 | Smotts' Compass (4130) | 55.8 |  |  |  | 55.8 | 41.9 | 55.8 | 50.8 | 17.3 | 35.5 | 34.6 | top |  |
| 10 | Frostwolf Insignia Rank 3 (17906) | 55.8 |  |  |  | 55.8 | 41.9 | 55.8 | 50.8 | 17.3 | 35.5 | 34.6 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 4 (17907) | 55.8 |  |  |  | 55.8 | 41.9 | 55.8 | 50.8 | 17.3 | 35.5 | 34.6 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 5 (17908) | 55.8 |  |  |  | 55.8 | 41.9 | 55.8 | 50.8 | 17.3 | 35.5 | 34.6 | top, unvalued: unmodelled use |  |
| 13 | Fingerbreaker Stamp (276743) | 49.0 |  |  |  | 49.0 | 39.7 | 49.0 | 47.3 | 12.4 | 38.7 | 23.3 | top |  |
| 14 | Defiler's Talisman (20072) | 26.1 | 18.5 |  |  | 44.6 | 39.9 | 44.6 | 47.3 | 45.5 | 40.1 | 37.2 | top |  |
| 15 | Defiler's Talisman (21115) | 21.7 | 18.3 |  |  | 40.0 | 36.1 | 40.0 | 42.3 | 40.8 | 36.3 | 33.8 | top |  |
| 16 | Demon's Blood (10779) | 36.1 |  |  |  | 36.1 | 30.6 | 36.1 | 39.0 | 14.0 | 28.7 | 18.5 | top |  |
| 17 | The Hanging Thread (278939) | 30.2 |  |  |  | 30.2 | 27.2 | 30.2 | 36.5 | 33.0 | 25.9 | 23.5 | top |  |
| 18 | Force of Will (11810) | 32.7 | 3.4 |  |  | 36.1 | 29.9 | 36.1 | 35.0 | 11.7 | 29.2 | 19.0 | top |  |
| 19 | Darkmoon Card: Heroism (19287) | 0.0 | 36.0 |  |  | 36.0 | 36.0 | 36.0 | 36.0 | 36.0 | 36.0 | 36.0 | top |  |
| 20 | Lucky Shovelnose Tuft (280060) | 5.2 | 28.2 |  |  | 33.4 | 24.4 | 33.4 | 33.3 | 27.9 | 33.0 | 33.4 | top |  |
| 21 | Shen'dralar Relic (277559) | 27.3 |  |  |  | 27.3 | 23.4 | 27.3 | 29.9 | 28.0 | 23.1 | 21.1 | top |  |
| 22 | Relentless Raider's Seal (272060) | 26.1 |  |  |  | 26.1 | 22.0 | 26.1 | 28.7 | 26.9 | 21.9 | 19.6 | top |  |
| 23 | Everlook Pathcarver (274759) | 15.0 | 12.1 |  |  | 27.2 | 26.0 | 27.2 | 24.1 | 25.9 | 27.4 | 27.5 | top |  |
| 27 | Flamebreak Talisman (280071) | 0.0 | 24.7 |  |  | 24.7 | 24.7 | 24.7 | 25.0 | 24.7 | 24.9 | 24.7 | top |  |
| 28 | Smoking Heart of the Mountain (11811) | 6.8 | 16.6 |  |  | 23.4 | 23.3 | 23.4 | 24.3 | 24.1 | 23.4 | 23.3 | top |  |
| 29 | Lifestone (833) | 0.0 | 23.1 |  |  | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | top |  |
| 30 | Toy Soldier (274386) | 0.0 | 22.9 |  |  | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | top |  |
| 31 | Mark of Resolution (17759) | 0.0 | 22.6 |  |  | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | top |  |
| 34 | Chained Essence of Eranikus (10455) | 0.0 | 19.9 |  |  | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | guide |  |
| 58 | Ultra-Flash Shadow Reflector (18639) | 4.5 |  |  |  | 4.5 | 5.5 | 4.5 | 9.9 | 7.6 | 3.8 | 3.9 | unvalued: unmodelled use |  |
| 62 | Heart of Noxxion (17744) | 9.0 |  |  |  | 9.0 | 8.3 | 9.0 | 7.2 | 8.3 | 9.2 | 9.2 | unvalued: unmodelled use |  |
| 83 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.3 | 0.0 | 0.3 | 0.0 | unvalued: unmodelled use |  |
| 85 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (41 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amalgamation Splitter (280207) | 70.8 | 18.8 | 121.4 |  | 210.9 | 189.3 | 210.9 | 203.1 | 183.9 | 198.4 | 184.8 | top |  |
| 2 | Iceblade Hacker (13952) | 0.0 | 210.0 |  |  | 210.0 | 210.0 | 210.0 | 210.0 | 210.0 | 210.0 | 210.0 | top, current | yes |
| 3 | Stormwraith's Talon (278220) | 49.5 |  | 113.2 |  | 162.7 | 160.0 | 162.7 | 142.8 | 150.8 | 149.6 | 152.0 | top |  |
| 4 | Greenhammer (279261) | 55.3 |  | 91.5 |  | 146.8 | 142.9 | 146.8 | 143.9 | 131.9 | 137.2 | 127.7 | top, guide |  |
| 5 | Well Balanced Axe (18347) | 59.8 |  | 84.7 |  | 144.5 | 126.7 | 144.5 | 138.8 | 123.4 | 134.0 | 122.7 | top |  |
| 6 | Edge of Obsession (278670) | 64.3 |  | 78.1 |  | 142.4 | 121.9 | 142.4 | 133.9 | 115.1 | 131.0 | 118.1 | top |  |
| 7 | Deceit (228162) | 75.4 |  | 64.5 |  | 139.9 | 122.4 | 139.9 | 136.9 | 102.0 | 116.2 | 113.1 | top |  |
| 8 | Lefty's Brass Knuckle (22317) | 46.9 |  | 89.5 |  | 136.4 | 121.2 | 136.4 | 128.0 | 112.7 | 129.0 | 119.3 | top |  |
| 9 | Bagh Nakh (250618) | 58.4 |  | 77.2 |  | 135.6 | 116.8 | 135.6 | 127.6 | 110.3 | 125.2 | 113.4 | top |  |
| 10 | Bone Slicing Hatchet (18737) | 58.4 |  | 74.0 |  | 132.4 | 113.7 | 132.4 | 124.4 | 107.1 | 122.1 | 110.2 | top |  |
| 11 | Scarlet Kris (5267) | 58.3 |  | 66.7 |  | 125.0 | 108.2 | 125.0 | 120.2 | 106.0 | 114.7 | 104.1 | top |  |
| 12 | Premier High Warlord's Cleaver (272592) | 38.8 |  | 75.2 |  | 113.9 | 108.3 | 113.9 | 118.1 | 113.7 | 106.4 | 105.1 | top |  |
| 13 | Premier High Warlord's Right Claw (272597) | 38.8 |  | 75.2 |  | 113.9 | 108.3 | 113.9 | 118.1 | 113.7 | 106.4 | 105.1 | top |  |
| 14 | Premier High Warlord's Bludgeon (272600) | 38.8 |  | 75.2 |  | 113.9 | 108.3 | 113.9 | 118.1 | 113.7 | 106.4 | 105.1 | top |  |
| 15 | Tunnelweb Pincer (280085) | 47.1 |  | 67.3 |  | 114.5 | 102.0 | 114.5 | 112.2 | 100.3 | 104.9 | 99.1 | top |  |
| 16 | Demon's Claw of the Champion (15240, suffix 990241) | 45.9 |  | 66.5 |  | 112.4 | 104.4 | 112.4 | 113.6 | 94.8 | 104.2 | 94.4 | top |  |
| 16 | Demon's Claw of the Channeler (15240, suffix 990630) | 44.1 |  | 66.5 |  | 110.6 | 102.5 | 110.6 | 111.9 | 107.4 | 106.8 | 104.6 | top |  |
| 16 | Demon's Claw of the Monkey (15240, suffix 605) | 46.6 |  | 66.5 |  | 113.1 | 99.7 | 113.1 | 109.3 | 97.9 | 104.9 | 96.4 | top |  |
| 17 | Felstone Reaver of the Channeler (15239, suffix 990622) | 39.8 |  | 68.0 |  | 107.9 | 100.1 | 107.9 | 109.0 | 104.7 | 104.5 | 102.5 | top |  |
| 17 | Felstone Reaver of the Defender (15239, suffix 990169) | 43.6 |  | 68.0 |  | 111.6 | 103.9 | 111.6 | 112.5 | 93.8 | 103.5 | 93.8 | top |  |
| 17 | Felstone Reaver of the Monkey (15239, suffix 603) | 44.5 |  | 68.0 |  | 112.5 | 99.4 | 112.5 | 108.5 | 97.2 | 104.7 | 96.4 | top |  |
| 17 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 37.9 |  | 68.0 |  | 105.9 | 100.4 | 105.9 | 106.9 | 105.6 | 103.7 | 102.2 | top |  |
| 18 | Secare'alas, Edge of Shattering Skies (278461) | 17.4 | 8.2 | 74.9 |  | 100.5 | 111.8 | 100.5 | 102.3 | 101.1 | 97.5 | 95.5 | top |  |
| 19 | Scout's Blade (19542) | 58.4 |  | 50.6 |  | 109.0 | 90.3 | 109.0 | 101.0 | 83.7 | 98.7 | 86.8 | top |  |
| 20 | Beastbreaker (278222) | 18.2 |  | 87.8 |  | 106.0 | 103.4 | 106.0 | 107.6 | 106.4 | 103.4 | 101.6 | top |  |
| 21 | Ironfoe (11684) | 0.0 | 47.1 | 59.4 |  | 106.5 | 106.5 | 106.5 | 106.5 | 106.5 | 106.5 | 106.5 | top, guide |  |
| 22 | Bandalar's Grasp (278209) | 54.3 |  | 40.2 |  | 94.5 | 105.3 | 94.5 | 94.8 | 93.4 | 92.4 | 90.8 | top |  |
| 23 | Premier High Warlord's Battle Mace (272681) | 65.4 |  | 36.1 |  | 101.6 | 84.3 | 101.6 | 104.8 | 97.1 | 95.7 | 92.6 | top |  |
| 26 | Dreadmire Hatchet (278227) | 19.7 |  | 81.0 |  | 100.7 | 98.3 | 100.7 | 102.4 | 101.1 | 98.7 | 97.2 | top |  |
| 37 | Eskhandar's Right Claw (18203) | 0.0 | -12.2 | 105.7 | 3.7 | 97.2 | 97.2 | 97.2 | 97.2 | 97.2 | 97.2 | 97.2 | set partner |  |
| 39 | Hand of Edward the Odd (2243) | 43.6 | 0.5 | 48.9 |  | 93.0 | 79.4 | 93.0 | 92.3 | 86.8 | 92.3 | 92.4 | guide |  |
| 67 | Masterwork Stormhammer (12794) | 0.0 | 4.6 | 71.8 |  | 76.4 | 76.4 | 76.4 | 76.4 | 76.4 | 76.4 | 76.4 | guide |  |
| 68 | Fist of the Damned (10804) | 16.3 |  | 59.9 |  | 76.2 | 73.1 | 76.2 | 75.6 | 64.0 | 72.8 | 67.6 | unvalued: unmodelled chance on hit |  |
| 84 | Fist of Stone (17733) | 24.4 |  | 42.1 |  | 66.5 | 57.9 | 66.5 | 68.8 | 64.8 | 61.9 | 59.3 | unvalued: unmodelled chance on hit |  |
| 125 | Hurd Smasher (13198) | 0.0 |  | 51.2 |  | 51.2 | 51.2 | 51.2 | 51.2 | 51.2 | 51.2 | 51.2 | unvalued: unmodelled chance on hit |  |
| 127 | Demonfork (12621) | 0.0 |  | 50.9 |  | 50.9 | 50.9 | 50.9 | 50.9 | 50.9 | 50.9 | 50.9 | unvalued: unmodelled chance on hit |  |
| 132 | Fist of Stone (17943) | 9.1 |  | 39.8 |  | 49.0 | 48.7 | 49.0 | 49.1 | 48.5 | 47.5 | 46.1 | unvalued: unmodelled chance on hit |  |
| 150 | Enchanted Azsharite Felbane Dagger (10697) | 3.0 |  | 37.9 |  | 40.9 | 41.1 | 40.9 | 40.9 | 40.8 | 40.9 | 40.9 | unvalued: unmodelled use |  |
| 154 | Serenity (12781) | 0.0 |  | 39.5 |  | 39.5 | 39.5 | 39.5 | 39.5 | 39.5 | 39.5 | 39.5 | unvalued: unmodelled chance on hit |  |
| 172 | Keris of Zul'Serak (12582) | 0.0 | 2.1 | 26.0 |  | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | guide |  |
| 180 | Julie's Dagger (6660) | 0.0 |  | 20.4 |  | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | unvalued: unmodelled chance on hit |  |

## offhand (47 of 2055 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 717.3 |  |  |  | 717.3 | 676.9 | 717.3 | 732.5 | 618.3 | 640.3 | 537.9 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 707.2 |  |  |  | 707.2 | 678.4 | 707.2 | 729.5 | 633.4 | 645.6 | 533.7 | top, top shield | yes |
| 3 | Crystalline Rampart (278658) | 649.5 |  |  |  | 649.5 | 640.2 | 649.5 | 673.8 | 624.2 | 602.4 | 511.6 | top, top shield |  |
| 4 | Premier High Warlord's Barricade (278469) | 646.2 |  |  |  | 646.2 | 622.4 | 646.2 | 672.0 | 622.4 | 597.6 | 507.2 | top, top shield |  |
| 5 | Premier High Warlord's Shield Wall (272591) | 642.8 |  |  |  | 642.8 | 624.7 | 642.8 | 668.3 | 618.8 | 594.7 | 504.4 | top, top shield |  |
| 6 | Evergreen Shield (279262) | 621.0 |  |  |  | 621.0 | 603.5 | 621.0 | 646.5 | 595.5 | 569.4 | 487.5 | top, top shield, guide |  |
| 7 | Draconian Deflector (12602) | 596.5 |  |  |  | 596.5 | 569.3 | 596.5 | 613.2 | 515.0 | 542.8 | 443.8 | top, top shield |  |
| 8 | The Immovable Object (19321) | 566.4 |  |  |  | 566.4 | 555.2 | 566.4 | 593.8 | 547.6 | 549.3 | 473.9 | top, top shield |  |
| 9 | Darrowshire Strongguard (14002) | 565.4 |  |  |  | 565.4 | 544.9 | 565.4 | 582.1 | 513.8 | 519.9 | 433.6 | top, top shield |  |
| 10 | Antique Bulwark (281637) | 556.1 |  |  |  | 556.1 | 530.1 | 556.1 | 573.0 | 488.7 | 504.9 | 414.7 | top, top shield |  |
| 11 | Masterwork Shield of Blocking (10271, suffix 1678) | 560.8 |  |  |  | 560.8 | 487.6 | 560.8 | 512.5 | 378.7 | 468.7 | 374.2 | top |  |
| 12 | Hyperion Shield of Blocking (10367, suffix 1677) | 560.8 |  |  |  | 560.8 | 487.6 | 560.8 | 512.5 | 378.7 | 468.7 | 374.2 | top |  |
| 12 | Hyperion Shield of the Defender (10367, suffix 990423) | 519.8 |  |  |  | 519.8 | 500.9 | 519.8 | 538.0 | 477.1 | 478.6 | 400.0 | top |  |
| 13 | Exalted Shield of Blocking (14982, suffix 1677) | 560.8 |  |  |  | 560.8 | 487.6 | 560.8 | 512.5 | 378.7 | 468.7 | 374.2 | top, top shield |  |
| 13 | Exalted Shield of the Defender (14982, suffix 990423) | 519.8 |  |  |  | 519.8 | 500.9 | 519.8 | 538.0 | 477.1 | 478.6 | 400.0 | top |  |
| 14 | Raptorscale Bulwark (280014) | 546.0 |  |  |  | 546.0 | 528.1 | 546.0 | 559.4 | 499.7 | 500.0 | 428.0 | top |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1677) | 554.0 |  |  |  | 554.0 | 480.8 | 554.0 | 505.4 | 372.1 | 461.9 | 368.3 | top |  |
| 16 | Skullflame Shield (1168) | 525.4 | 4.4 |  |  | 529.8 | 520.6 | 529.8 | 551.0 | 509.2 | 492.0 | 416.5 | top, top shield, guide |  |
| 17 | Bloodfur Bulwark (280063) | 550.7 |  |  |  | 550.7 | 507.9 | 550.7 | 540.7 | 451.5 | 498.3 | 415.5 | top |  |
| 18 | Husk of Nerub'enkan (13529) | 534.0 |  |  |  | 534.0 | 517.2 | 534.0 | 550.5 | 501.0 | 493.1 | 416.0 | top |  |
| 19 | Sacred Protector (16998) | 528.4 |  |  |  | 528.4 | 508.9 | 528.4 | 549.5 | 508.8 | 488.8 | 414.6 | top |  |
| 20 | Barrier Shield (18499) | 545.2 |  |  |  | 545.2 | 507.4 | 545.2 | 535.4 | 445.6 | 503.7 | 422.7 | top |  |
| 21 | Crest of Supremacy (10835) | 530.5 |  |  |  | 530.5 | 501.1 | 530.5 | 542.5 | 469.8 | 484.3 | 400.7 | top |  |
| 22 | Draconian Aegis of the Legion (22336) | 522.4 |  |  |  | 522.4 | 510.8 | 522.4 | 541.7 | 501.6 | 485.8 | 412.5 | top |  |
| 23 | Intricately Runed Shield (18696) | 516.3 |  |  |  | 516.3 | 508.1 | 516.3 | 540.6 | 498.6 | 503.2 | 434.8 | top, top shield |  |
| 25 | Avalanchion's Stony Hide (18673) | 514.3 |  |  |  | 514.3 | 501.3 | 514.3 | 537.6 | 496.6 | 488.0 | 417.8 | top |  |
| 26 | Rattlecage Buckler (14528) | 516.0 |  |  |  | 516.0 | 499.2 | 516.0 | 537.3 | 496.8 | 479.2 | 406.9 | top |  |
| 27 | Argent Defender (13243) | 516.0 |  |  |  | 516.0 | 502.7 | 516.0 | 536.0 | 496.0 | 478.0 | 404.7 | top |  |
| 28 | Burrow Barricade (274418) | 513.9 |  |  |  | 513.9 | 498.8 | 513.9 | 533.9 | 494.4 | 472.8 | 399.6 | top |  |
| 30 | Dreadguard's Protector (18756) | 509.7 |  |  |  | 509.7 | 499.4 | 509.7 | 528.5 | 489.2 | 474.8 | 403.3 | top |  |
| 36 | Petrified Bark Shield (18352) | 496.5 |  |  |  | 496.5 | 491.2 | 496.5 | 517.6 | 478.1 | 487.7 | 422.6 | top |  |
| 94 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 64.1 |  |  |  | 64.1 | 45.6 | 64.1 | 58.9 | 43.2 | 52.9 | 41.2 | top held |  |
| 95 | Master's Rod of the Monkey (15942, suffix 614) | 64.1 |  |  |  | 64.1 | 45.6 | 64.1 | 58.9 | 43.2 | 52.9 | 41.2 | top held |  |
| 96 | Eternal Rod of the Monkey (15989, suffix 614) | 64.1 |  |  |  | 64.1 | 45.6 | 64.1 | 58.9 | 43.2 | 52.9 | 41.2 | top held |  |
| 97 | Elegant Scepter of the Monkey (15940, suffix 611) | 58.3 |  |  |  | 58.3 | 41.5 | 58.3 | 53.5 | 39.3 | 48.1 | 37.4 | top held |  |
| 98 | Bonecaster's Star of the Monkey (15986, suffix 611) | 58.3 |  |  |  | 58.3 | 41.5 | 58.3 | 53.5 | 39.3 | 48.1 | 37.4 | top held |  |
| 99 | Astral Orb of the Monkey (15987, suffix 611) | 58.3 |  |  |  | 58.3 | 41.5 | 58.3 | 53.5 | 39.3 | 48.1 | 37.4 | top held |  |
| 100 | Resplendent Orb of the Monkey (15988, suffix 611) | 58.3 |  |  |  | 58.3 | 41.5 | 58.3 | 53.5 | 39.3 | 48.1 | 37.4 | top held |  |
| 101 | Premier High Warlord's Tome of Destruction (272685) | 52.0 |  |  |  | 52.0 | 39.1 | 52.0 | 56.4 | 53.3 | 44.9 | 40.2 | top held |  |
| 102 | Tome of Knowledge (13385) | 52.6 |  |  |  | 52.6 | 35.7 | 52.6 | 49.1 | 37.4 | 44.8 | 36.4 | top held |  |
| 103 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 52.5 |  |  |  | 52.5 | 37.3 | 52.5 | 48.2 | 35.3 | 43.3 | 33.7 | top held |  |
| 108 | Arachnidian Branch of the Monkey (15985, suffix 608) | 52.5 |  |  |  | 52.5 | 37.3 | 52.5 | 48.2 | 35.3 | 43.3 | 33.7 | top held |  |
| 109 | Despair's End (278405) | 43.2 |  |  |  | 43.2 | 31.4 | 43.2 | 46.8 | 44.2 | 37.6 | 33.9 | top held |  |
| 110 | Tome of the Darkspear Prophecy (272087) | 42.9 |  |  |  | 42.9 | 33.0 | 42.9 | 46.8 | 44.0 | 36.5 | 32.3 | top held |  |
| 125 | Furbolg Medicine Pouch (16768) | 21.7 |  |  |  | 21.7 | 17.8 | 21.7 | 24.0 | 22.4 | 18.0 | 15.5 | unvalued: unmodelled use |  |
| 154 | Testament of Hope (13315) | 3.6 |  |  |  | 3.6 | -0.6 | 3.6 | 3.5 | 1.0 | 3.2 | 3.2 | unvalued: unmodelled use |  |
| 164 | Lapidis Tankard of Tidesippe (4696) | -51.5 |  |  |  | -51.5 | -48.0 | -51.5 | -41.1 | -29.8 | -43.1 | -30.6 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

