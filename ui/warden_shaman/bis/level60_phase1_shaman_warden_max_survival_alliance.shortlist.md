# Shortlist: shaman_warden_max_survival

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `319900c262758c37a8e3`, in 13m22s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.5% (above 8% hit), Defense 407.0 (below 440 Defense), miss+dodge+parry+block 65.3% (below uncrushable).

Final set: hit 10.5% (above 8% hit), Defense 407.0 (below 440 Defense), miss+dodge+parry+block 65.3% (below uncrushable).

Weights per point (the six largest):

- current: Expertise -23.4948, Parry 19.2551, Dodge 18.7739, Crit 7.6798, Block -6.1865, Defense 4.9244
- below 8% hit: Parry 37.1500, Dodge 35.5074, Hit 19.9513, Crit 8.0161, Expertise -7.6857, Defense 5.4831
- above 8% hit: Expertise -23.4948, Parry 19.2551, Dodge 18.7739, Crit 7.6798, Block -6.1865, Defense 4.9244
- below 440 Defense: Parry 36.0025, Dodge 34.4488, Crit 9.2643, MeleeHaste 8.6247, Defense 6.5202, Block 4.2422
- above 440 Defense: Parry 30.3105, Dodge 29.7146, Crit 10.5617, MeleeHaste 7.5937, Block -4.3221, Defense 3.7745
- below uncrushable: Parry 29.9190, Dodge 28.7707, Crit 10.1478, Block 8.5030, MeleeHaste 7.0942, Defense 5.4162
- above uncrushable: Parry 22.4302, Dodge 21.9854, Expertise -11.8250, Crit 6.6946, MeleeHaste 3.0734, Defense 2.5845

## head (44 of 1930 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 182.9 |  |  |  | 182.9 | 200.7 | 182.9 | 208.1 | 215.4 | 190.1 | 151.1 | top, current | yes |
| 2 | Mask of the Dreadmother (278936) | 176.3 |  |  |  | 176.3 | 174.3 | 176.3 | 207.7 | 180.5 | 184.4 | 131.9 | top |  |
| 3 | Howling Peak Helm (279515) | 173.8 |  |  |  | 173.8 | 169.2 | 173.8 | 196.3 | 202.9 | 175.8 | 142.5 | top |  |
| 4 | Premier Field Marshal's Scalemail Helm (274203) | 166.4 |  |  | 21.1 | 187.6 | 187.6 | 187.6 | 200.0 | 189.6 | 173.9 | 148.9 | top |  |
| 5 | Premier Field Marshal's Flatmail Helm (274188) | 164.6 |  |  | 21.1 | 185.7 | 185.0 | 185.7 | 198.2 | 188.4 | 174.0 | 148.2 | top |  |
| 6 | Premier Field Marshal's Linkmail Helm (274211) | 161.7 |  |  | 21.1 | 182.9 | 182.4 | 182.9 | 195.7 | 184.1 | 166.1 | 145.0 | top |  |
| 7 | Roostkeeper's Visage (278273) | 147.7 |  |  |  | 147.7 | 166.9 | 147.7 | 194.5 | 156.4 | 169.6 | 112.2 | top |  |
| 8 | Helm of Narv (2245) | 170.5 |  |  |  | 170.5 | 161.3 | 170.5 | 189.9 | 183.9 | 171.7 | 136.6 | top, guide |  |
| 9 | Spiritcaller Headdress (280963) | 147.4 |  |  | 1.5 | 148.9 | 177.7 | 148.9 | 163.8 | 151.5 | 140.3 | 116.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Beaststalker's Cap (16677) | 149.1 |  |  | 7.1 | 156.2 | 152.0 | 156.2 | 175.3 | 177.1 | 156.0 | 128.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dinofrill Casque (280019) | 154.8 |  |  |  | 154.8 | 147.2 | 154.8 | 173.4 | 170.5 | 159.1 | 123.5 | top, guide |  |
| 12 | Outlaw's Collar (279253) | 150.0 |  |  |  | 150.0 | 139.8 | 150.0 | 172.2 | 173.2 | 159.9 | 125.2 | top |  |
| 13 | Black Dragonscale Helm (252605) | 134.6 |  |  |  | 134.6 | 139.4 | 134.6 | 151.5 | 165.9 | 132.9 | 110.8 | top |  |
| 14 | Backwood Helm (18421) | 140.0 |  |  |  | 140.0 | 137.3 | 140.0 | 159.0 | 162.9 | 143.1 | 113.8 | top, guide |  |
| 15 | Helm of the Murkwatch (278417) | 134.8 |  |  |  | 134.8 | 162.3 | 134.8 | 144.3 | 138.1 | 118.6 | 103.6 | top |  |
| 16 | Helmet of Ten Storms (16947) | 151.1 |  |  |  | 151.1 | 156.5 | 151.1 | 160.6 | 157.0 | 134.4 | 114.1 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Crown (280957) | 131.1 |  |  | 1.4 | 132.4 | 149.9 | 132.4 | 158.9 | 155.5 | 140.1 | 111.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Thaloruun, Crown of the Wild King (278488) | 107.3 |  |  |  | 107.3 | 116.5 | 107.3 | 146.9 | 157.7 | 145.0 | 101.0 | top |  |
| 19 | Savage Gladiator Helm (11729) | 138.4 |  |  | 2.4 | 140.8 | 134.3 | 140.8 | 155.4 | 150.4 | 140.2 | 112.3 | top, guide |  |
| 20 | Spiritcaller Helmet (280951) | 131.8 |  |  | 2.8 | 134.6 | 147.8 | 134.6 | 154.5 | 147.6 | 121.3 | 111.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Mask of Festering Madness (278237) | 128.7 |  |  |  | 128.7 | 142.1 | 128.7 | 147.8 | 154.0 | 140.9 | 109.4 | top |  |
| 22 | Hood of Fractured Halls (278972) | 124.5 |  |  |  | 124.5 | 153.7 | 124.5 | 141.3 | 150.8 | 129.8 | 107.1 | top |  |
| 23 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 136.1 |  |  |  | 136.1 | 128.3 | 136.1 | 153.0 | 151.7 | 140.5 | 109.3 | top |  |
| 24 | Shapeshifter's Helm (270117) | 126.7 |  |  |  | 126.7 | 126.7 | 126.7 | 151.9 | 138.9 | 134.0 | 96.5 | top |  |
| 25 | Dreamcaller's Visage (278206) | 130.0 |  |  |  | 130.0 | 139.7 | 130.0 | 151.8 | 142.3 | 120.9 | 105.8 | top |  |
| 26 | Phantomspeaker Mask (278450) | 138.8 |  |  |  | 138.8 | 145.6 | 138.8 | 150.2 | 148.2 | 122.5 | 107.0 | top |  |
| 27 | Warbear Helm (252485) | 133.4 |  |  |  | 133.4 | 125.0 | 133.4 | 149.9 | 148.9 | 136.1 | 111.5 | top |  |
| 28 | Masterwork Circlet of the Monkey (10272, suffix 635) | 131.3 |  |  |  | 131.3 | 123.9 | 131.3 | 147.3 | 145.9 | 135.2 | 105.1 | top |  |
| 31 | Face of The Five Thunders (227021) | 126.1 |  |  | 7.1 | 133.3 | 139.4 | 133.3 | 144.7 | 143.6 | 124.3 | 107.6 | set partner |  |
| 32 | Premier Scalemail Helm (274178) | 126.1 |  |  | 9.2 | 135.3 | 135.4 | 135.3 | 144.0 | 135.9 | 124.2 | 105.3 | top |  |
| 33 | Premier Flatmail Headguard (274196) | 124.8 |  |  | 8.7 | 133.5 | 133.6 | 133.5 | 142.4 | 135.0 | 123.2 | 104.5 | set partner |  |
| 34 | Starsong Circlet (278457) | 100.4 |  |  |  | 100.4 | 142.1 | 100.4 | 112.2 | 105.3 | 94.9 | 79.9 | top |  |
| 36 | Shadowcraft Cap (16707) | 111.4 |  |  | 7.1 | 118.5 | 111.4 | 118.5 | 137.1 | 140.7 | 125.0 | 102.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Coif of The Five Thunders (227002) | 121.2 |  |  | 7.1 | 128.3 | 137.5 | 128.3 | 138.9 | 136.3 | 118.2 | 100.6 | set partner |  |
| 43 | Crown of The Five Thunders (227013) | 119.0 |  |  | 7.1 | 126.1 | 131.5 | 126.1 | 136.3 | 134.4 | 113.2 | 98.8 | set partner |  |
| 56 | Coif of Elements (16667) | 106.3 |  |  | 7.3 | 113.6 | 120.3 | 113.6 | 121.1 | 120.1 | 98.0 | 89.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Cowl (16720) | 61.8 |  |  | 9.0 | 70.7 | 77.3 | 70.7 | 77.6 | 79.9 | 58.6 | 59.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Dreadmist Mask (16698) | 59.5 |  |  | 7.3 | 66.8 | 72.2 | 66.8 | 73.2 | 75.1 | 54.8 | 57.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Defias Enforcer's Mask (287019) | 48.4 |  |  |  | 48.4 | 61.7 | 48.4 | 75.0 | 66.9 | 67.8 | 43.9 | unvalued: set not in the sim |  |
| 130 | Devout Crown (16693) | 53.5 |  |  | 7.3 | 60.7 | 67.0 | 60.7 | 67.2 | 70.2 | 48.4 | 52.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Magister's Crown (16686) | 52.3 |  |  | 7.3 | 59.6 | 66.2 | 59.6 | 63.4 | 67.6 | 47.5 | 50.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Band (13390) | 50.7 |  |  | 3.2 | 53.9 | 60.5 | 53.9 | 59.0 | 62.9 | 42.3 | 46.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 188 | Twilight Cultist Cowl (20408) | 13.7 |  |  |  | 13.7 | 13.9 | 13.7 | 14.1 | 12.8 | 12.4 | 9.3 | unvalued: set not in the sim |  |
| 189 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 620 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 82.3 |  |  |  | 82.3 | 99.2 | 82.3 | 110.0 | 88.4 | 92.7 | 67.6 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 64.3 |  |  |  | 64.3 | 81.9 | 64.3 | 94.0 | 77.0 | 82.5 | 53.3 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 61.6 |  |  |  | 61.6 | 54.5 | 61.6 | 74.5 | 83.9 | 73.2 | 58.1 | top, guide |  |
| 4 | Evil Eye Pendant (18381) | 64.4 |  |  |  | 64.4 | 63.8 | 64.4 | 83.9 | 72.6 | 77.7 | 47.7 | top, guide |  |
| 5 | Medallion of Grand Marshal Morris (13091) | 63.2 |  |  |  | 63.2 | 67.7 | 63.2 | 80.8 | 51.4 | 67.1 | 37.2 | top |  |
| 6 | Hunter's Trophy (278980) | 45.9 |  |  |  | 45.9 | 72.4 | 45.9 | 55.1 | 58.3 | 52.2 | 41.4 | top |  |
| 7 | Verek's Collar (11755) | 49.7 |  |  |  | 49.7 | 67.2 | 49.7 | 71.8 | 58.3 | 60.6 | 43.7 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 44.6 |  |  |  | 44.6 | 71.7 | 44.6 | 54.8 | 38.3 | 45.6 | 29.1 | top |  |
| 9 | Great Bear's Mark (278323) | 37.5 |  |  |  | 37.5 | 53.9 | 37.5 | 70.4 | 55.0 | 63.1 | 32.3 | top |  |
| 10 | Sentinel's Medallion (19538) | 49.9 |  |  |  | 49.9 | 43.8 | 49.9 | 60.5 | 65.6 | 58.3 | 45.7 | top |  |
| 11 | Locket of Forbidden Love (279498) | 27.9 |  |  |  | 27.9 | 39.6 | 27.9 | 59.4 | 63.9 | 61.4 | 34.1 | top |  |
| 12 | Mark of Captivity (287024) | 49.1 |  |  |  | 49.1 | 50.3 | 49.1 | 59.6 | 42.8 | 50.0 | 33.2 | top |  |
| 13 | Prismatic Pendant of Eluding (12048, suffix 1772) | 36.7 |  |  |  | 36.7 | 50.7 | 36.7 | 57.4 | 57.4 | 52.6 | 39.7 | top |  |
| 13 | Prismatic Pendant of the Defender (12048, suffix 990423) | 46.1 |  |  |  | 46.1 | 46.6 | 46.1 | 55.2 | 41.7 | 46.3 | 32.2 | top |  |
| 14 | Artifact Seeker's Pendant (277202) | 47.2 |  |  |  | 47.2 | 42.8 | 47.2 | 54.9 | 57.3 | 51.1 | 42.4 | top |  |
| 15 | Skywarden Pendant (278298) | 41.7 |  |  |  | 41.7 | 57.0 | 41.7 | 51.1 | 57.0 | 50.6 | 38.7 | top |  |
| 16 | Jungle Necklace of Eluding (12046, suffix 1769) | 34.7 |  |  |  | 34.7 | 49.0 | 34.7 | 54.9 | 54.3 | 50.0 | 37.8 | top |  |
| 16 | Jungle Necklace of the Defender (12046, suffix 990424) | 44.1 |  |  |  | 44.1 | 44.8 | 44.1 | 53.0 | 39.8 | 44.5 | 30.6 | top |  |
| 17 | Onyxia Tooth Pendant (18404) | 37.6 |  |  |  | 37.6 | 54.5 | 37.6 | 44.9 | 47.7 | 43.8 | 33.4 | top |  |
| 18 | Vermilion Necklace of the Defender (12027, suffix 990424) | 44.1 |  |  |  | 44.1 | 44.8 | 44.1 | 53.0 | 39.8 | 44.5 | 30.6 | top |  |
| 18 | Vermilion Necklace of the Monkey (12027, suffix 611) | 39.9 |  |  |  | 39.9 | 35.3 | 39.9 | 47.7 | 50.2 | 45.0 | 35.9 | top |  |
| 19 | Granite Necklace of the Defender (12036, suffix 990424) | 44.1 |  |  |  | 44.1 | 44.8 | 44.1 | 53.0 | 39.8 | 44.5 | 30.6 | top |  |
| 19 | Granite Necklace of the Monkey (12036, suffix 611) | 39.9 |  |  |  | 39.9 | 35.3 | 39.9 | 47.7 | 50.2 | 45.0 | 35.9 | top |  |
| 20 | Sentinel's Medallion (19539) | 39.9 |  |  |  | 39.9 | 35.0 | 39.9 | 48.4 | 52.5 | 46.6 | 36.6 | top |  |
| 21 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 32.7 |  |  |  | 32.7 | 47.4 | 32.7 | 52.3 | 51.3 | 47.3 | 35.8 | top |  |
| 22 | Swamp Pendant of Eluding (12045, suffix 1768) | 32.7 |  |  |  | 32.7 | 47.4 | 32.7 | 52.3 | 51.3 | 47.3 | 35.8 | top |  |
| 23 | Sunprism Pendant (20649) | 37.9 |  |  |  | 37.9 | 33.2 | 37.9 | 46.2 | 50.5 | 44.8 | 35.0 | top |  |
| 24 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 41.7 |  |  |  | 41.7 | 42.5 | 41.7 | 50.3 | 37.3 | 42.2 | 28.5 | top |  |
| 25 | Obsidian Pendant of Eluding (12035, suffix 1760) | 28.8 |  |  |  | 28.8 | 44.0 | 28.8 | 47.2 | 45.1 | 42.0 | 31.8 | top |  |
| 25 | Obsidian Pendant of the Defender (12035, suffix 990244) | 41.7 |  |  |  | 41.7 | 42.5 | 41.7 | 50.3 | 37.3 | 42.2 | 28.5 | top |  |
| 26 | Shockseed Amulet (278546) | 42.2 |  |  |  | 42.2 | 43.6 | 42.2 | 50.0 | 47.1 | 45.8 | 36.0 | top |  |
| 27 | Arctic Pendant of Eluding (12044, suffix 1764) | 30.7 |  |  |  | 30.7 | 45.7 | 30.7 | 49.8 | 48.2 | 44.7 | 33.8 | top |  |
| 30 | Whisperchain Amulet (278453) | 42.8 |  |  |  | 42.8 | 40.3 | 42.8 | 45.3 | 45.8 | 43.3 | 34.4 | top |  |
| 37 | Eskhandar's Collar (18205) | 35.3 |  |  | 0.1 | 35.5 | 34.1 | 35.5 | 39.8 | 37.8 | 36.2 | 29.9 | set partner |  |
| 73 | Lei of Lilies (1315) | 18.5 |  |  |  | 18.5 | 18.7 | 18.5 | 23.0 | 20.6 | 15.5 | 16.2 | unvalued: unmodelled use |  |

## shoulder (41 of 1642 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 160.2 |  |  |  | 160.2 | 160.0 | 160.2 | 190.4 | 158.6 | 167.2 | 115.7 | top, current | yes |
| 2 | Theramore Epaulets (271956) | 153.2 |  |  |  | 153.2 | 144.5 | 153.2 | 174.7 | 180.2 | 165.6 | 125.5 | top |  |
| 3 | Highlander's Chain Pauldrons (20055) | 150.6 |  |  | 5.0 | 155.6 | 152.1 | 155.6 | 173.6 | 176.5 | 154.8 | 126.7 | top |  |
| 4 | Skullforged Pauldrons (278925) | 148.8 |  |  |  | 148.8 | 146.7 | 148.8 | 166.7 | 172.5 | 148.8 | 120.2 | top |  |
| 5 | Premier Marshal's Scalemail Spaulders (274205) | 139.3 |  |  | 21.1 | 160.4 | 160.4 | 160.4 | 169.7 | 159.4 | 146.3 | 126.9 | top |  |
| 6 | Premier Marshal's Flatmail Spaulders (274190) | 138.1 |  |  | 21.1 | 159.3 | 158.8 | 159.3 | 167.9 | 160.0 | 147.4 | 127.4 | top |  |
| 7 | Spaulders of the King's Hunt (278410) | 146.8 |  |  |  | 146.8 | 165.6 | 146.8 | 163.6 | 165.8 | 145.9 | 117.4 | top |  |
| 8 | Premier Marshal's Linkmail Spaulders (274213) | 132.9 |  |  | 21.1 | 154.0 | 155.5 | 154.0 | 164.1 | 155.4 | 138.8 | 122.1 | top |  |
| 9 | Highlander's Mail Pauldrons (20056) | 130.0 |  |  | 5.0 | 135.1 | 139.5 | 135.1 | 154.0 | 153.0 | 131.1 | 111.9 | top |  |
| 10 | Doomwarden Spaulders (278987) | 105.2 |  |  |  | 105.2 | 126.5 | 105.2 | 151.7 | 120.9 | 133.8 | 79.3 | top |  |
| 11 | Highlander's Leather Shoulders (20059) | 130.9 |  |  | 5.0 | 135.9 | 128.9 | 135.9 | 151.6 | 150.9 | 140.3 | 111.3 | top |  |
| 12 | Theramore Pauldrons (271955) | 117.6 |  |  |  | 117.6 | 108.4 | 117.6 | 138.0 | 147.0 | 133.2 | 101.2 | top |  |
| 13 | Stratholme Militia Shoulderguard (18742) | 122.1 |  |  |  | 122.1 | 116.4 | 122.1 | 138.4 | 143.2 | 128.2 | 99.7 | top |  |
| 14 | Spiritcaller Mantle (280962) | 132.0 |  |  | 1.5 | 133.4 | 138.9 | 133.4 | 143.0 | 138.0 | 122.6 | 104.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Pauldrons of the Hollow God (278431) | 107.2 |  |  |  | 107.2 | 142.7 | 107.2 | 112.5 | 110.4 | 92.6 | 80.7 | top |  |
| 16 | Highlander's Lizardhide Shoulders (20060) | 123.9 |  |  | 5.0 | 128.9 | 126.8 | 128.9 | 141.7 | 140.6 | 125.6 | 104.3 | top |  |
| 17 | Bone Golem Shoulders (18686) | 120.3 |  |  |  | 120.3 | 117.1 | 120.3 | 135.3 | 139.7 | 122.4 | 97.5 | top, guide |  |
| 18 | Beaststalker's Mantle (16679) | 115.8 |  |  | 7.1 | 122.9 | 120.4 | 122.9 | 136.0 | 133.2 | 119.6 | 98.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Spiritcaller Spaulders (280956) | 101.9 |  |  | 1.4 | 103.3 | 125.1 | 103.3 | 134.5 | 130.8 | 119.4 | 89.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Spiritcaller Epaulets (280944) | 121.5 |  |  | 2.8 | 124.4 | 130.9 | 124.4 | 134.3 | 129.3 | 109.6 | 97.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Gravesilk Mantle (278942) | 119.9 |  |  |  | 119.9 | 126.4 | 119.9 | 133.8 | 127.1 | 108.6 | 94.0 | top |  |
| 22 | Golem Fitted Pauldrons (22212) | 116.6 |  |  |  | 116.6 | 112.4 | 116.6 | 129.6 | 127.8 | 116.0 | 92.5 | top |  |
| 23 | Demondash Spaulders (18320) | 115.2 |  |  |  | 115.2 | 109.9 | 115.2 | 128.0 | 128.0 | 117.9 | 92.4 | top |  |
| 24 | Pauldrons of The Five Thunders (227003) | 96.8 |  |  | 7.1 | 103.9 | 126.6 | 103.9 | 108.7 | 105.0 | 93.0 | 79.9 | top |  |
| 25 | Spiritcaller Mantle (276540) | 114.8 |  |  | 1.5 | 116.2 | 120.7 | 116.2 | 124.7 | 120.1 | 107.4 | 90.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Premier Scalemail Pauldrons (274197) | 105.0 |  |  | 9.2 | 114.2 | 114.5 | 114.2 | 120.9 | 113.0 | 103.4 | 88.2 | set partner |  |
| 33 | Premier Flatmail Shoulders (274181) | 104.7 |  |  | 8.7 | 113.4 | 113.3 | 113.4 | 119.8 | 113.5 | 104.3 | 88.5 | set partner |  |
| 36 | Shadowcraft Spaulders (16708) | 89.4 |  |  | 7.1 | 96.5 | 92.9 | 96.5 | 111.7 | 118.1 | 107.2 | 83.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Spiritcaller Epaulets (273938) | 105.6 |  |  | 2.8 | 108.4 | 114.1 | 108.4 | 117.1 | 112.6 | 95.5 | 85.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Spiritcaller Spaulders (273934) | 87.5 |  |  | 1.4 | 88.9 | 108.4 | 88.9 | 117.0 | 113.7 | 104.2 | 77.2 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 46 | Savage Gladiator Shoulders (277117) | 91.1 |  |  | 2.4 | 93.5 | 112.1 | 93.5 | 98.9 | 91.5 | 87.0 | 70.7 | set partner |  |
| 47 | Pauldrons of Elements (16669) | 94.8 |  |  | 7.3 | 102.1 | 107.2 | 102.1 | 110.7 | 104.2 | 91.9 | 79.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Mantle of The Five Thunders (227011) | 93.9 |  |  | 7.1 | 101.0 | 105.0 | 101.0 | 107.9 | 104.1 | 88.5 | 77.9 | set partner |  |
| 52 | Spaulders of The Five Thunders (227019) | 72.1 |  |  | 7.1 | 79.2 | 97.5 | 79.2 | 105.3 | 102.2 | 94.0 | 67.6 | set partner |  |
| 60 | Stormshroud Shoulders (15058) | 77.7 |  |  | 1.0 | 78.7 | 94.3 | 78.7 | 99.6 | 90.1 | 87.0 | 67.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 104 | Wildheart Spaulders (16718) | 55.8 |  |  | 9.0 | 64.8 | 69.5 | 64.8 | 69.4 | 70.8 | 54.6 | 53.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Defias Enforcer's Shoulderpads (276741) | 59.4 |  |  |  | 59.4 | 58.2 | 59.4 | 64.0 | 58.6 | 56.6 | 46.1 | unvalued: set not in the sim |  |
| 117 | Dreadmist Mantle (16701) | 52.6 |  |  | 7.3 | 59.8 | 62.0 | 59.8 | 64.0 | 63.7 | 51.9 | 50.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Magister's Mantle (16689) | 38.3 |  |  | 7.3 | 45.6 | 50.7 | 45.6 | 48.1 | 51.3 | 36.6 | 38.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Devout Mantle (16695) | 31.8 |  |  | 7.3 | 39.0 | 45.1 | 39.0 | 42.4 | 46.3 | 29.7 | 33.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Twilight Cultist Mantle (20406) | 12.6 |  |  |  | 12.6 | 12.8 | 12.6 | 13.0 | 11.7 | 11.5 | 8.6 | unvalued: set not in the sim |  |

## back (33 of 1466 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 79.1 |  |  |  | 79.1 | 89.6 | 79.1 | 106.4 | 107.3 | 98.1 | 75.5 | top, guide |  |
| 2 | Regent's Veil (278550) | 75.5 |  |  |  | 75.5 | 94.7 | 75.5 | 87.0 | 70.7 | 73.9 | 55.1 | top |  |
| 3 | Redoubt Cloak (18495) | 74.1 |  |  |  | 74.1 | 75.9 | 74.1 | 89.0 | 64.7 | 74.6 | 49.0 | top, guide |  |
| 4 | Omenfur Pelt (278962) | 66.7 |  |  |  | 66.7 | 85.8 | 66.7 | 79.4 | 85.0 | 76.1 | 59.1 | top |  |
| 5 | Phantom Commander Cloak (278259) | 58.9 |  |  |  | 58.9 | 52.1 | 58.9 | 72.0 | 83.0 | 72.9 | 54.8 | top |  |
| 6 | Shroud of Bygone Thrones (278514) | 65.4 |  |  |  | 65.4 | 63.4 | 65.4 | 75.0 | 81.5 | 67.2 | 57.9 | top |  |
| 7 | Cloak of Warding (18413) | 71.1 |  |  |  | 71.1 | 74.6 | 71.1 | 80.5 | 62.2 | 69.4 | 44.6 | top |  |
| 8 | Cloak of the Verdant Conclave (278446) | 32.3 |  |  |  | 32.3 | 60.3 | 32.3 | 80.1 | 59.4 | 73.4 | 27.8 | top, current | yes |
| 9 | Shadow Prowler's Cloak (22269) | 59.6 |  |  |  | 59.6 | 53.5 | 59.6 | 70.9 | 75.9 | 68.0 | 52.8 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 66.9 |  |  |  | 66.9 | 62.8 | 66.9 | 75.2 | 75.1 | 68.8 | 55.4 | top, guide |  |
| 11 | Stalwart Cloak (272415) | 55.3 |  |  |  | 55.3 | 73.5 | 55.3 | 59.3 | 52.7 | 50.8 | 41.3 | top |  |
| 12 | Cloak of the Unerring (278412) | 55.6 |  |  |  | 55.6 | 72.1 | 55.6 | 62.6 | 65.4 | 58.4 | 48.3 | top |  |
| 13 | Bloodmoon Cloak (12967) | 58.6 |  |  |  | 58.6 | 57.9 | 58.6 | 68.0 | 53.9 | 57.2 | 42.2 | top |  |
| 14 | Astral Veil (278539) | 43.2 |  |  |  | 43.2 | 66.8 | 43.2 | 46.1 | 47.2 | 37.6 | 35.7 | top |  |
| 15 | The Emperor's New Cape (11930) | 57.2 |  |  |  | 57.2 | 52.4 | 57.2 | 65.6 | 64.4 | 59.3 | 48.0 | top, guide |  |
| 16 | Predator's Shroud (287044) | 57.1 |  |  |  | 57.1 | 52.4 | 57.1 | 65.6 | 65.5 | 60.1 | 48.6 | top |  |
| 17 | Blisterbane Wrap (12552) | 47.4 |  |  |  | 47.4 | 41.9 | 47.4 | 55.5 | 61.9 | 56.0 | 41.8 | top |  |
| 18 | Master's Cloak of the Defender (10249, suffix 990424) | 52.6 |  |  |  | 52.6 | 53.4 | 52.6 | 61.7 | 47.7 | 52.2 | 36.3 | top |  |
| 18 | Master's Cloak of the Monkey (10249, suffix 611) | 48.4 |  |  |  | 48.4 | 43.9 | 48.4 | 56.5 | 58.1 | 52.7 | 41.6 | top |  |
| 19 | Adventurer's Cape of the Defender (10258, suffix 990424) | 52.6 |  |  |  | 52.6 | 53.4 | 52.6 | 61.7 | 47.7 | 52.2 | 36.3 | top |  |
| 20 | Masterwork Cape of the Defender (10267, suffix 990424) | 52.6 |  |  |  | 52.6 | 53.4 | 52.6 | 61.7 | 47.7 | 52.2 | 36.3 | top |  |
| 20 | Masterwork Cape of the Monkey (10267, suffix 611) | 48.4 |  |  |  | 48.4 | 43.9 | 48.4 | 56.5 | 58.1 | 52.7 | 41.6 | top |  |
| 21 | Supreme Cape of the Defender (15437, suffix 990424) | 52.6 |  |  |  | 52.6 | 53.4 | 52.6 | 61.7 | 47.7 | 52.2 | 36.3 | top |  |
| 21 | Supreme Cape of the Monkey (15437, suffix 611) | 48.4 |  |  |  | 48.4 | 43.9 | 48.4 | 56.5 | 58.1 | 52.7 | 41.6 | top |  |
| 22 | Decayer's Drape (278270) | 37.5 |  |  |  | 37.5 | 61.2 | 37.5 | 45.1 | 39.5 | 40.3 | 30.4 | top |  |
| 23 | Eskhandar's Pelt (18204) | 41.2 |  |  | 0.1 | 41.3 | 60.3 | 41.3 | 45.5 | 43.0 | 41.4 | 33.1 | top |  |
| 24 | Premier Sergeant's Cape (272589) | 55.8 |  |  |  | 55.8 | 53.7 | 55.8 | 60.2 | 53.4 | 51.4 | 42.1 | top |  |
| 25 | Premier Sergeant's Cape (272699) | 55.8 |  |  |  | 55.8 | 53.7 | 55.8 | 60.2 | 53.4 | 51.4 | 42.1 | top |  |
| 26 | Premier Sergeant's Cloak (272578) | 46.8 |  |  |  | 46.8 | 46.4 | 46.8 | 54.8 | 59.8 | 47.2 | 41.9 | top |  |
| 27 | Premier Sergeant's Cloak (272698) | 46.8 |  |  |  | 46.8 | 46.4 | 46.8 | 54.8 | 59.8 | 47.2 | 41.9 | top |  |
| 33 | Cape of the Black Baron (13340) | 43.1 |  |  |  | 43.1 | 38.8 | 43.1 | 51.7 | 58.7 | 52.0 | 39.6 | top |  |
| 47 | Stoneshield Cloak (12551) | 53.2 |  |  |  | 53.2 | 52.9 | 53.2 | 55.9 | 50.1 | 48.6 | 37.8 | top |  |
| 51 | Cloak of the Tidemistress (276737) | 47.0 |  |  |  | 47.0 | 55.2 | 47.0 | 50.6 | 44.9 | 43.2 | 35.4 | top |  |

## chest (43 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 211.5 |  |  |  | 211.5 | 206.7 | 211.5 | 237.5 | 242.5 | 215.7 | 170.6 | top, current | yes |
| 2 | Warhide Vest (278973) | 206.3 |  |  |  | 206.3 | 201.5 | 206.3 | 230.9 | 236.0 | 206.7 | 166.2 | top |  |
| 3 | Premier Field Marshal's Scalemail Armor (274202) | 188.0 |  |  | 21.1 | 209.1 | 209.8 | 209.1 | 222.4 | 210.4 | 193.5 | 163.9 | top |  |
| 4 | Premier Field Marshal's Linkmail Armor (274210) | 186.3 |  |  | 21.1 | 207.5 | 208.0 | 207.5 | 220.7 | 209.7 | 191.8 | 162.3 | top |  |
| 5 | Premier Field Marshal's Flatmail Armor (274187) | 185.7 |  |  | 21.1 | 206.8 | 206.5 | 206.8 | 220.1 | 208.6 | 193.5 | 162.9 | top |  |
| 6 | Dreambound Husk (278429) | 185.8 |  |  |  | 185.8 | 186.9 | 185.8 | 218.6 | 189.5 | 195.2 | 137.1 | top |  |
| 7 | Onyxia Scale Breastplate (15141) | 196.5 |  |  |  | 196.5 | 197.3 | 196.5 | 216.3 | 216.5 | 191.4 | 154.1 | top |  |
| 8 | Wildfang Chainmail (278544) | 181.1 |  |  |  | 181.1 | 198.7 | 181.1 | 201.4 | 204.9 | 178.7 | 144.4 | top |  |
| 9 | Beaststalker's Tunic (16674) | 161.9 |  |  | 7.1 | 169.0 | 165.6 | 169.0 | 188.3 | 192.0 | 169.2 | 138.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Spiritcaller Armor (280955) | 176.4 |  |  | 1.4 | 177.7 | 185.0 | 177.7 | 189.5 | 186.3 | 164.3 | 140.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Ritualforged Breastplate (280210) | 164.7 |  |  |  | 164.7 | 187.9 | 164.7 | 173.2 | 169.0 | 149.5 | 126.6 | top |  |
| 12 | Spiritcaller Embrace (280961) | 172.9 |  |  | 1.5 | 174.4 | 182.1 | 174.4 | 187.7 | 180.6 | 158.6 | 136.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Chain of the Dark Elder (278314) | 157.4 |  |  |  | 157.4 | 158.6 | 157.4 | 171.6 | 185.2 | 157.9 | 128.9 | top |  |
| 14 | Ogre Forged Hauberk (18530) | 159.0 |  |  |  | 159.0 | 154.7 | 159.0 | 177.5 | 181.6 | 163.7 | 128.0 | top, guide |  |
| 15 | Savage Gladiator Chain (11726) | 161.4 |  |  | 2.4 | 163.8 | 158.9 | 163.8 | 180.6 | 180.7 | 167.9 | 130.9 | top, guide |  |
| 16 | Spiritcaller Breastplate (280950) | 164.5 |  |  | 2.8 | 167.3 | 176.1 | 167.3 | 180.6 | 173.7 | 147.0 | 130.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 17 | Tunic of the Restless (278449) | 152.3 |  |  |  | 152.3 | 165.5 | 152.3 | 173.7 | 180.2 | 165.7 | 127.1 | top |  |
| 18 | Breastplate of Bloodthirst (12757) | 145.3 |  |  |  | 145.3 | 154.4 | 145.3 | 167.4 | 176.9 | 158.9 | 125.2 | top |  |
| 19 | Blightbark Hauberk (278251) | 137.7 |  |  |  | 137.7 | 174.4 | 137.7 | 146.7 | 140.7 | 121.5 | 104.2 | top |  |
| 20 | Scales of the Devourer (282027) | 155.2 |  |  |  | 155.2 | 150.1 | 155.2 | 169.6 | 169.8 | 155.7 | 124.0 | top |  |
| 21 | Royal Decorated Armor (11820) | 153.8 |  |  |  | 153.8 | 147.5 | 153.8 | 168.8 | 162.6 | 151.8 | 120.6 | top |  |
| 22 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 151.1 |  |  |  | 151.1 | 143.5 | 151.1 | 168.4 | 165.7 | 154.1 | 119.5 | top |  |
| 23 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 151.1 |  |  |  | 151.1 | 143.5 | 151.1 | 168.4 | 165.7 | 154.1 | 119.5 | top |  |
| 24 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 150.0 |  |  |  | 150.0 | 142.4 | 150.0 | 167.3 | 164.7 | 153.1 | 118.8 | top |  |
| 25 | Bloodmail Hauberk (14611) | 132.4 |  |  | 4.9 | 137.4 | 161.6 | 137.4 | 166.0 | 154.4 | 137.0 | 115.5 | top |  |
| 26 | Furbolg Rib Protector (280084) | 143.2 |  |  |  | 143.2 | 165.8 | 143.2 | 160.0 | 159.2 | 147.6 | 113.7 | top, guide |  |
| 30 | Chain of The Five Thunders (227024) | 146.0 |  |  | 7.1 | 153.1 | 157.2 | 153.1 | 161.8 | 160.2 | 141.3 | 120.0 | top |  |
| 34 | Premier Scalemail Chestpiece (274179) | 140.0 |  |  | 9.2 | 149.2 | 149.7 | 149.2 | 158.5 | 148.8 | 136.6 | 114.7 | set partner |  |
| 36 | Premier Flatmail Hauberk (274194) | 138.7 |  |  | 8.7 | 147.4 | 147.8 | 147.4 | 156.8 | 147.7 | 135.9 | 113.8 | set partner |  |
| 41 | Vest of The Five Thunders (227004) | 131.9 |  |  | 7.1 | 139.0 | 150.7 | 139.0 | 152.8 | 144.5 | 125.5 | 107.3 | set partner |  |
| 42 | Tunic of The Five Thunders (227016) | 135.1 |  |  | 7.1 | 142.2 | 147.5 | 142.2 | 152.7 | 149.4 | 128.3 | 109.8 | set partner |  |
| 45 | Shadowcraft Tunic (16721) | 114.9 |  |  | 7.1 | 122.0 | 130.0 | 122.0 | 142.4 | 149.0 | 132.5 | 105.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Vest of Elements (16666) | 125.6 |  |  | 7.3 | 132.9 | 139.6 | 132.9 | 141.2 | 135.8 | 119.6 | 102.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Defias Enforcer's Chest (287020) | 104.9 |  |  |  | 104.9 | 97.4 | 104.9 | 120.8 | 129.1 | 115.6 | 90.5 | unvalued: set not in the sim |  |
| 97 | Dragonscale Breastplate (8367) | 100.4 |  |  |  | 100.4 | 102.7 | 100.4 | 105.5 | 95.7 | 95.7 | 75.5 | unvalued: unmodelled use |  |
| 117 | Stormshroud Armor (15056) | 69.5 |  |  | 1.0 | 70.5 | 88.4 | 70.5 | 90.4 | 84.8 | 82.2 | 60.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 118 | Cadaverous Armor (14637) | 76.8 |  |  | 2.3 | 79.1 | 87.0 | 79.1 | 90.4 | 81.6 | 79.3 | 65.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 123 | Wildheart Vest (16706) | 72.5 |  |  | 9.0 | 81.5 | 87.6 | 81.5 | 89.3 | 88.3 | 67.9 | 66.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Dreadmist Robe (16700) | 69.4 |  |  | 7.3 | 76.7 | 83.1 | 76.7 | 87.4 | 82.4 | 67.5 | 63.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Robe (16690) | 57.4 |  |  | 7.3 | 64.6 | 70.9 | 64.6 | 71.2 | 73.8 | 52.0 | 54.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | The Postmaster's Tunic (13388) | 59.6 |  |  | 3.2 | 62.8 | 67.7 | 62.8 | 68.4 | 70.4 | 51.9 | 52.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 175 | Magister's Robes (16688) | 53.1 |  |  | 7.3 | 60.3 | 67.6 | 60.3 | 65.1 | 69.1 | 47.8 | 51.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Twilight Cultist Robe (20407) | 16.7 |  |  |  | 16.7 | 17.0 | 16.7 | 17.2 | 15.6 | 15.2 | 11.4 | unvalued: set not in the sim |  |

## wrist (35 of 1501 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 111.6 |  |  |  | 111.6 | 127.4 | 111.6 | 126.7 | 131.5 | 114.8 | 92.1 | top, current | yes |
| 2 | Sky-Shorn Bracers (278473) | 88.9 |  |  |  | 88.9 | 87.6 | 88.9 | 100.3 | 105.5 | 90.1 | 72.7 | top |  |
| 3 | Nightwarden Bindings (278977) | 78.3 |  |  |  | 78.3 | 101.2 | 78.3 | 91.8 | 97.0 | 87.5 | 67.5 | top |  |
| 4 | Astral Bindings (278300) | 66.7 |  |  |  | 66.7 | 82.0 | 66.7 | 100.1 | 79.1 | 88.3 | 51.1 | top |  |
| 5 | Beaststalker's Bindings (16681) | 78.0 |  |  | 7.1 | 85.1 | 79.8 | 85.1 | 96.3 | 98.8 | 90.9 | 71.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Premier Knight-Captain's Scalemail Bracers (274201) | 92.2 |  |  |  | 92.2 | 92.4 | 92.2 | 98.6 | 92.7 | 82.4 | 71.0 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 76.6 |  |  |  | 76.6 | 70.2 | 76.6 | 89.7 | 98.1 | 87.0 | 68.0 | top |  |
| 8 | Premier Knight-Captain's Linkmail Bracers (274209) | 91.3 |  |  |  | 91.3 | 91.9 | 91.3 | 97.7 | 92.7 | 80.8 | 70.1 | top |  |
| 9 | Premier Knight-Captain's Flatmail Bracers (274186) | 90.5 |  |  |  | 90.5 | 89.9 | 90.5 | 96.9 | 91.3 | 82.4 | 70.2 | top |  |
| 10 | Magistrate's Cuffs (18726) | 80.2 |  |  |  | 80.2 | 82.0 | 80.2 | 95.3 | 70.4 | 80.1 | 53.1 | top |  |
| 11 | Bracers of Unending Watch (278978) | 67.7 |  |  |  | 67.7 | 78.7 | 67.7 | 89.3 | 87.5 | 75.1 | 61.2 | top |  |
| 12 | Bands of the Abyss (278435) | 72.1 |  |  |  | 72.1 | 66.1 | 72.1 | 84.0 | 88.8 | 80.4 | 62.5 | top |  |
| 13 | Destructive Bindings (278948) | 61.0 |  |  |  | 61.0 | 86.5 | 61.0 | 84.9 | 88.6 | 79.2 | 61.2 | top |  |
| 14 | Bracers of Elsewhere (278943) | 77.8 |  |  |  | 77.8 | 83.7 | 77.8 | 87.4 | 79.7 | 74.9 | 59.6 | top |  |
| 15 | Stillwind's Bindings (278502) | 72.9 |  |  |  | 72.9 | 86.9 | 72.9 | 84.4 | 87.2 | 79.3 | 61.7 | top |  |
| 16 | Forest Stalker's Bracers (19589) | 67.5 |  |  |  | 67.5 | 61.7 | 67.5 | 79.1 | 86.5 | 76.8 | 60.0 | top |  |
| 17 | Vambraces of Echoing Stone (279494) | 81.1 |  |  |  | 81.1 | 83.2 | 81.1 | 86.1 | 85.6 | 76.2 | 62.7 | top |  |
| 18 | Snowdrift Bindings (278321) | 80.0 |  |  |  | 80.0 | 84.0 | 80.0 | 85.5 | 85.1 | 69.9 | 61.7 | top |  |
| 19 | Bracers of Natural Order (278458) | 80.5 |  |  |  | 80.5 | 82.7 | 80.5 | 85.0 | 84.9 | 72.6 | 63.6 | top |  |
| 20 | Rubicund Armguards (11679) | 76.2 |  |  |  | 76.2 | 72.8 | 76.2 | 84.9 | 82.9 | 75.7 | 60.8 | top, guide |  |
| 21 | Tranquil Wristguards (279256) | 77.5 |  |  |  | 77.5 | 78.9 | 77.5 | 82.4 | 80.5 | 69.9 | 60.8 | top, guide |  |
| 22 | Marksman Bands (18296) | 71.6 |  |  |  | 71.6 | 67.2 | 71.6 | 81.1 | 82.1 | 75.5 | 58.2 | top |  |
| 23 | Shadowcraft Bracers (16710) | 59.3 |  |  | 7.1 | 66.4 | 61.0 | 66.4 | 76.8 | 81.3 | 73.9 | 58.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 72.0 |  |  |  | 72.0 | 67.9 | 72.0 | 80.9 | 80.2 | 74.6 | 57.8 | top |  |
| 28 | Stormroot Bindings (278213) | 74.3 |  |  |  | 74.3 | 78.2 | 74.3 | 79.9 | 77.7 | 67.1 | 59.9 | top |  |
| 31 | Slashclaw Bracers (13211) | 60.7 |  |  |  | 60.7 | 79.0 | 60.7 | 68.6 | 67.2 | 60.3 | 48.1 | top, guide |  |
| 32 | Time-Forgotten Bindings (287041) | 59.1 |  |  |  | 59.1 | 78.1 | 59.1 | 63.8 | 57.0 | 53.7 | 44.0 | top |  |
| 33 | Bands of The Five Thunders (227017) | 67.0 |  |  | 7.1 | 74.1 | 75.8 | 74.1 | 77.8 | 76.9 | 67.2 | 59.4 | top |  |
| 36 | Bindings of The Five Thunders (227001) | 62.5 |  |  | 7.1 | 69.6 | 74.6 | 69.6 | 76.3 | 71.5 | 64.8 | 54.6 | set partner |  |
| 50 | Bracers of The Five Thunders (227009) | 58.0 |  |  | 7.1 | 65.1 | 68.1 | 65.1 | 69.9 | 68.5 | 56.7 | 51.6 | set partner |  |
| 55 | Bindings of Elements (16671) | 50.5 |  |  | 7.3 | 57.8 | 66.5 | 57.8 | 62.1 | 59.8 | 50.3 | 45.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Bracers (16703) | 33.7 |  |  | 7.3 | 41.0 | 43.0 | 41.0 | 44.6 | 44.4 | 34.9 | 35.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Wildheart Bracers (16714) | 25.1 |  |  | 9.0 | 34.0 | 38.3 | 34.0 | 35.1 | 39.1 | 28.3 | 29.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Magister's Bindings (16683) | 26.0 |  |  | 7.3 | 33.3 | 38.3 | 33.3 | 38.4 | 37.4 | 29.1 | 28.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Devout Bracers (16697) | 26.0 |  |  | 7.3 | 33.2 | 35.5 | 33.2 | 36.8 | 37.4 | 28.0 | 29.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 1772 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felclaw Gauntlets (278655) | 141.7 |  |  |  | 141.7 | 137.2 | 141.7 | 159.8 | 164.4 | 144.1 | 115.7 | top |  |
| 2 | Mourning Handguards (279257) | 140.0 |  |  |  | 140.0 | 135.3 | 140.0 | 158.1 | 161.9 | 141.8 | 114.7 | top, guide |  |
| 3 | Premier Lieutenant Commander's Flatmail Gauntlets (274184) | 126.6 |  |  | 21.1 | 147.8 | 147.7 | 147.8 | 156.2 | 149.6 | 136.3 | 119.6 | top |  |
| 4 | Longwatch Handguards (278205) | 123.4 |  |  |  | 123.4 | 119.7 | 123.4 | 142.3 | 155.2 | 134.5 | 103.7 | top |  |
| 5 | Premier Lieutenant Commander's Scalemail Gauntlets (274199) | 125.4 |  |  | 21.1 | 146.6 | 147.3 | 146.6 | 155.0 | 147.4 | 133.1 | 117.5 | top |  |
| 6 | Premier Lieutenant Commander's Linkmail Gauntlets (274207) | 120.1 |  |  | 21.1 | 141.2 | 142.0 | 141.2 | 151.1 | 143.3 | 127.8 | 113.3 | top |  |
| 7 | Mooncrusher Handguards (278924) | 105.8 |  |  |  | 105.8 | 125.4 | 105.8 | 148.4 | 120.1 | 131.1 | 79.5 | top |  |
| 8 | Gauntlets of Deftness (22410) | 125.5 |  |  |  | 125.5 | 120.4 | 125.5 | 141.1 | 144.1 | 129.7 | 101.1 | top, guide |  |
| 9 | Theramore Gloves (271948) | 114.6 |  |  |  | 114.6 | 104.7 | 114.6 | 133.9 | 143.8 | 128.5 | 100.6 | top |  |
| 10 | Spiritcaller Grips (280952) | 111.6 |  |  | 1.4 | 113.0 | 137.5 | 113.0 | 120.0 | 117.9 | 103.3 | 90.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Quickdraw Gloves (18377) | 109.8 |  |  |  | 109.8 | 120.9 | 109.8 | 136.6 | 117.8 | 117.6 | 83.9 | top |  |
| 12 | Gloves of Stolen Divinity (280209) | 109.4 |  |  |  | 109.4 | 102.0 | 109.4 | 127.0 | 136.6 | 122.8 | 95.1 | top |  |
| 13 | Gloves of Bitter Service (278464) | 96.5 |  |  |  | 96.5 | 135.3 | 96.5 | 133.9 | 103.8 | 117.6 | 68.9 | top |  |
| 14 | Spiritcaller Gloves (280958) | 107.7 |  |  | 1.5 | 109.1 | 135.1 | 109.1 | 118.3 | 113.2 | 96.3 | 86.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Legionmaster's Handgrips (278988) | 106.4 |  |  |  | 106.4 | 133.9 | 106.4 | 117.0 | 108.5 | 105.5 | 80.7 | top |  |
| 16 | Thunderwake Handguards (278510) | 104.7 |  |  |  | 104.7 | 133.7 | 104.7 | 110.9 | 105.4 | 94.0 | 79.8 | top |  |
| 17 | Desertstalkers's Gauntlets (20713) | 116.1 |  |  |  | 116.1 | 112.3 | 116.1 | 130.4 | 132.1 | 116.9 | 94.0 | top |  |
| 18 | Talons of the Iron Raven (279503) | 69.0 |  |  |  | 69.0 | 100.6 | 69.0 | 132.0 | 116.4 | 125.2 | 63.1 | top, current | yes |
| 19 | Theramore Handguards (271950) | 123.3 |  |  |  | 123.3 | 128.0 | 123.3 | 129.9 | 125.2 | 107.7 | 92.6 | top |  |
| 20 | Godhunter Grips (278390) | 103.0 |  |  |  | 103.0 | 105.7 | 103.0 | 117.9 | 125.0 | 111.9 | 89.1 | top |  |
| 21 | Spiritcaller Gauntlets (280949) | 112.0 |  |  | 2.8 | 114.9 | 121.9 | 114.9 | 122.4 | 120.5 | 100.3 | 90.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Theramore Gloves (271949) | 97.0 |  |  |  | 97.0 | 88.7 | 97.0 | 113.3 | 122.0 | 108.9 | 85.2 | top |  |
| 23 | Scalegut Clenchers (275616) | 109.3 |  |  |  | 109.3 | 105.1 | 109.3 | 122.0 | 117.7 | 110.0 | 88.0 | top, guide |  |
| 24 | Voone's Vice Grips (13963) | 95.8 |  |  |  | 95.8 | 121.4 | 95.8 | 105.8 | 101.6 | 95.3 | 74.7 | top, guide |  |
| 25 | Beaststalker's Gloves (16676) | 98.4 |  |  | 7.1 | 105.5 | 104.1 | 105.5 | 118.9 | 121.4 | 104.8 | 87.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Starbreaker Gauntlets (278496) | 113.7 |  |  |  | 113.7 | 118.4 | 113.7 | 120.3 | 121.1 | 105.8 | 90.0 | top |  |
| 27 | Soulwake Gauntlets (278438) | 110.9 |  |  |  | 110.9 | 113.3 | 110.9 | 121.0 | 116.3 | 101.1 | 85.4 | top |  |
| 28 | Spiritcaller Grips (273933) | 96.6 |  |  | 1.4 | 98.0 | 119.8 | 98.0 | 104.1 | 102.2 | 89.8 | 78.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 29 | Spiritcaller Gloves (276539) | 93.6 |  |  | 1.5 | 95.1 | 118.2 | 95.1 | 103.0 | 98.6 | 84.0 | 75.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Plaguebat Fur Gloves (18744) | 100.9 |  |  |  | 100.9 | 96.4 | 100.9 | 116.5 | 106.5 | 107.4 | 76.5 | top |  |
| 31 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 102.8 |  |  |  | 102.8 | 96.7 | 102.8 | 115.7 | 115.3 | 106.6 | 82.8 | top |  |
| 32 | Gauntlets of The Five Thunders (227006) | 82.2 |  |  | 7.1 | 89.3 | 113.0 | 89.3 | 95.3 | 92.4 | 78.0 | 70.2 | set partner |  |
| 35 | Savage Gladiator Grips (11730) | 98.5 |  |  | 2.4 | 100.9 | 99.9 | 100.9 | 111.0 | 111.3 | 97.3 | 81.1 | set partner |  |
| 38 | Premier Flatmail Grips (274177) | 95.4 |  |  | 8.7 | 104.1 | 104.3 | 104.1 | 110.3 | 105.0 | 95.2 | 82.2 | set partner |  |
| 39 | Premier Scalemail Vices (274193) | 94.9 |  |  | 9.2 | 104.1 | 104.7 | 104.1 | 110.3 | 104.3 | 94.0 | 81.6 | set partner |  |
| 42 | Spiritcaller Gauntlets (273937) | 97.2 |  |  | 2.8 | 100.1 | 106.2 | 100.1 | 106.7 | 104.8 | 87.4 | 79.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Fists of The Five Thunders (227022) | 87.2 |  |  | 7.1 | 94.3 | 96.8 | 94.3 | 100.1 | 99.5 | 88.5 | 74.7 | set partner |  |
| 55 | Shadowcraft Gloves (16712) | 73.0 |  |  | 7.1 | 80.1 | 76.1 | 80.1 | 92.5 | 97.1 | 85.2 | 70.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Bloodmail Gauntlets (14615) | 84.7 |  |  | 4.9 | 89.6 | 92.0 | 89.6 | 95.4 | 94.0 | 83.9 | 70.1 | set partner |  |
| 68 | Gauntlets of Elements (16672) | 60.4 |  |  | 7.3 | 67.6 | 90.2 | 67.6 | 72.7 | 70.5 | 58.0 | 52.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Grasp of The Five Thunders (227014) | 75.3 |  |  | 7.1 | 82.5 | 86.7 | 82.5 | 89.2 | 87.3 | 71.3 | 65.0 | set partner |  |
| 115 | Dreadmist Wraps (16705) | 39.6 |  |  | 7.3 | 46.9 | 68.9 | 46.9 | 52.5 | 50.3 | 39.7 | 39.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Cadaverous Gloves (14640) | 55.1 |  |  | 2.3 | 57.4 | 56.8 | 57.4 | 60.4 | 55.0 | 53.5 | 44.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 145 | Stormshroud Gloves (21278) | 31.3 |  |  | 1.0 | 32.3 | 53.0 | 32.3 | 34.6 | 33.6 | 32.7 | 23.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 157 | Magister's Gloves (16684) | 34.6 |  |  | 7.3 | 41.9 | 46.1 | 41.9 | 46.5 | 47.8 | 33.9 | 36.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Gloves (16692) | 32.4 |  |  | 7.3 | 39.6 | 43.2 | 39.6 | 44.6 | 45.6 | 32.6 | 34.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Gloves (16717) | 26.5 |  |  | 9.0 | 35.5 | 40.7 | 35.5 | 39.6 | 41.2 | 28.4 | 30.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (42 of 1616 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 170.6 |  |  |  | 170.6 | 167.7 | 170.6 | 208.6 | 184.0 | 189.4 | 128.2 | top, current | yes |
| 2 | Darklash Girdle (278951) | 143.7 |  |  |  | 143.7 | 139.7 | 143.7 | 163.3 | 170.0 | 148.8 | 118.6 | top |  |
| 3 | Belt of Endless Marches (278256) | 128.3 |  |  |  | 128.3 | 124.4 | 128.3 | 148.5 | 159.0 | 134.6 | 108.4 | top |  |
| 4 | Blackmaw Chain Belt (280067) | 120.5 |  |  |  | 120.5 | 130.8 | 120.5 | 149.7 | 146.3 | 136.0 | 104.8 | top, guide |  |
| 5 | Premier Knight-Captain's Scalemail Waistband (274200) | 124.4 |  |  |  | 124.4 | 125.9 | 124.4 | 133.3 | 126.4 | 109.6 | 96.4 | top |  |
| 6 | Warbelt of the Wildlord (279497) | 112.4 |  |  |  | 112.4 | 130.4 | 112.4 | 118.9 | 118.0 | 102.6 | 88.9 | top |  |
| 7 | Veilpiercer Girdle (280070) | 106.5 |  |  |  | 106.5 | 108.3 | 106.5 | 130.1 | 104.1 | 111.6 | 74.4 | top |  |
| 8 | Lover's Guile (278965) | 103.9 |  |  |  | 103.9 | 119.7 | 103.9 | 120.1 | 126.9 | 113.8 | 90.1 | top |  |
| 9 | Waistband of Ala'ro (278320) | 104.9 |  |  |  | 104.9 | 126.7 | 104.9 | 111.3 | 106.9 | 93.1 | 80.7 | top |  |
| 10 | Premier Knight-Captain's Flatmail Waistband (274185) | 117.3 |  |  |  | 117.3 | 117.4 | 117.3 | 125.7 | 119.1 | 106.0 | 91.3 | top |  |
| 11 | Premier Knight-Captain's Linkmail Waistband (274208) | 114.5 |  |  |  | 114.5 | 115.6 | 114.5 | 124.3 | 117.1 | 101.0 | 88.4 | top |  |
| 12 | Scalegut Belt (275617) | 107.1 |  |  |  | 107.1 | 102.4 | 107.1 | 121.0 | 119.3 | 110.5 | 88.2 | top, guide |  |
| 13 | Sash of the Grand Hunt (22207) | 103.5 |  |  |  | 103.5 | 99.0 | 103.5 | 116.7 | 117.8 | 105.6 | 84.1 | top |  |
| 14 | Bloodmail Belt (14614) | 97.9 |  |  | 4.9 | 102.9 | 100.8 | 102.9 | 113.8 | 117.6 | 103.2 | 85.3 | top |  |
| 15 | Vosh'gajin's Strand (13962) | 88.6 |  |  |  | 88.6 | 108.4 | 88.6 | 117.4 | 93.8 | 101.3 | 67.9 | top |  |
| 16 | Girdle of Soothing Winds (278295) | 109.1 |  |  |  | 109.1 | 113.5 | 109.1 | 116.7 | 117.0 | 97.8 | 84.5 | top |  |
| 17 | Moonsplitter Cord (278308) | 85.1 |  |  |  | 85.1 | 101.8 | 85.1 | 101.3 | 115.8 | 97.1 | 75.8 | top |  |
| 18 | Starcaller Cord (279489) | 105.8 |  |  |  | 105.8 | 111.1 | 105.8 | 115.1 | 109.5 | 96.9 | 82.0 | top |  |
| 19 | Dinosaur Hide Belt (287040) | 102.6 |  |  |  | 102.6 | 96.8 | 102.6 | 114.7 | 111.8 | 104.1 | 81.9 | top |  |
| 20 | Warpwood Binding (18393) | 97.9 |  |  |  | 97.9 | 95.1 | 97.9 | 110.4 | 113.1 | 101.8 | 79.2 | top, guide |  |
| 21 | Nagmara's Whipping Belt (11866) | 94.5 |  |  |  | 94.5 | 97.9 | 94.5 | 112.7 | 84.0 | 95.7 | 62.6 | top |  |
| 22 | Foresight Girdle of the Monkey (13387, suffix 621) | 97.7 |  |  |  | 97.7 | 92.1 | 97.7 | 109.8 | 109.3 | 101.1 | 78.5 | top |  |
| 23 | Girdle of The Five Thunders (227018) | 79.9 |  |  | 7.1 | 87.1 | 109.3 | 87.1 | 91.5 | 89.8 | 78.6 | 68.8 | top |  |
| 24 | Stormpike Mail Girdle (19092) | 96.0 |  |  |  | 96.0 | 94.3 | 96.0 | 107.3 | 108.8 | 94.6 | 77.4 | top, guide |  |
| 25 | Grovemender's Cinch (278392) | 99.7 |  |  |  | 99.7 | 104.4 | 99.7 | 106.1 | 108.1 | 89.8 | 77.1 | top |  |
| 26 | Masterwork Girdle of the Monkey (10269, suffix 621) | 94.4 |  |  |  | 94.4 | 88.8 | 94.4 | 106.5 | 106.2 | 98.1 | 76.3 | top |  |
| 28 | Belt of Faded Steps (278416) | 98.9 |  |  |  | 98.9 | 101.9 | 98.9 | 105.9 | 105.6 | 91.6 | 77.7 | top |  |
| 29 | Mercurial Girdle of the Monkey (10154, suffix 621) | 93.8 |  |  |  | 93.8 | 88.1 | 93.8 | 105.8 | 105.6 | 97.5 | 75.8 | top |  |
| 33 | Beaststalker's Belt (16680) | 79.5 |  |  | 7.1 | 86.6 | 87.0 | 86.6 | 96.8 | 100.4 | 85.1 | 72.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Cord of The Five Thunders (227008) | 84.4 |  |  | 7.1 | 91.5 | 94.8 | 91.5 | 97.3 | 96.1 | 84.0 | 71.8 | set partner |  |
| 38 | Sash of The Five Thunders (227010) | 81.6 |  |  | 7.1 | 88.7 | 92.6 | 88.7 | 95.8 | 93.9 | 78.7 | 70.0 | set partner |  |
| 43 | Shadowcraft Belt (16713) | 70.4 |  |  | 7.1 | 77.5 | 73.5 | 77.5 | 89.8 | 94.7 | 82.8 | 68.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Highlander's Mail Girdle (20044) | 79.8 |  |  | 5.0 | 84.9 | 88.7 | 84.9 | 90.8 | 88.8 | 76.6 | 65.6 | set partner |  |
| 56 | Highlander's Chain Girdle (20043) | 78.5 |  |  | 5.0 | 83.5 | 83.3 | 83.5 | 88.8 | 82.9 | 80.6 | 64.4 | set partner |  |
| 72 | Cord of Elements (16673) | 65.2 |  |  | 7.3 | 72.5 | 79.4 | 72.5 | 79.1 | 77.7 | 64.4 | 57.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Cadaverous Belt (14636) | 61.1 |  |  | 2.3 | 63.4 | 70.6 | 63.4 | 74.7 | 66.9 | 64.9 | 53.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 93 | Highlander's Lizardhide Girdle (20046) | 63.2 |  |  | 5.0 | 68.3 | 72.4 | 68.3 | 73.1 | 73.1 | 61.4 | 53.5 | set partner |  |
| 97 | Highlander's Leather Girdle (20045) | 61.9 |  |  | 5.0 | 66.9 | 67.0 | 66.9 | 71.2 | 67.2 | 65.3 | 52.3 | set partner |  |
| 120 | Wildheart Belt (16716) | 46.3 |  |  | 9.0 | 55.2 | 59.7 | 55.2 | 60.0 | 60.9 | 45.8 | 46.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Dreadmist Belt (16702) | 39.4 |  |  | 7.3 | 46.7 | 51.0 | 46.7 | 52.1 | 52.2 | 40.0 | 40.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Belt (16685) | 34.4 |  |  | 7.3 | 41.7 | 47.3 | 41.7 | 45.2 | 47.5 | 34.4 | 35.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Devout Belt (16696) | 27.4 |  |  | 7.3 | 34.7 | 40.5 | 34.7 | 37.9 | 41.9 | 26.1 | 30.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2011 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Premier Marshal's Flatmail Leggings (274189) | 186.0 |  |  | 21.1 | 207.1 | 224.2 | 207.1 | 235.2 | 218.6 | 203.5 | 171.8 | top |  |
| 2 | Sentinel's Chain Leggings (22748) | 186.4 |  |  |  | 186.4 | 195.0 | 186.4 | 213.4 | 221.2 | 202.6 | 153.8 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 179.2 |  |  |  | 179.2 | 171.7 | 179.2 | 202.8 | 211.0 | 190.0 | 149.3 | top, guide |  |
| 4 | Premier Marshal's Scalemail Leggings (274204) | 175.9 |  |  | 21.1 | 197.0 | 197.5 | 197.0 | 209.8 | 199.0 | 182.4 | 155.7 | top |  |
| 5 | Premier Marshal's Linkmail Leggings (274212) | 174.2 |  |  | 21.1 | 195.3 | 195.7 | 195.3 | 208.1 | 198.4 | 180.7 | 154.0 | top |  |
| 6 | Prestor's Stride (278553) | 180.5 |  |  |  | 180.5 | 194.5 | 180.5 | 202.7 | 206.2 | 182.9 | 145.9 | top, current | yes |
| 7 | Greatbear Legguards (278958) | 152.1 |  |  |  | 152.1 | 166.1 | 152.1 | 204.5 | 177.6 | 184.9 | 119.3 | top |  |
| 8 | Leggings of Borrowed Flesh (278436) | 162.7 |  |  |  | 162.7 | 160.0 | 162.7 | 185.5 | 200.4 | 172.3 | 134.6 | top |  |
| 9 | Sentinel's Leather Pants (22749) | 167.9 |  |  |  | 167.9 | 156.4 | 167.9 | 192.9 | 196.4 | 180.4 | 140.0 | top |  |
| 10 | Leggings of Forgotten Duty (278248) | 151.5 |  |  |  | 151.5 | 164.7 | 151.5 | 191.2 | 147.9 | 165.5 | 105.4 | top |  |
| 11 | Warstrife Leggings (11821) | 145.3 |  |  |  | 145.3 | 161.1 | 145.3 | 182.1 | 154.4 | 157.9 | 114.3 | top |  |
| 12 | Nightsaber Leggings (279488) | 153.6 |  |  |  | 153.6 | 161.2 | 153.6 | 177.1 | 179.8 | 164.3 | 129.3 | top |  |
| 13 | Spiritcaller Pants (280947) | 159.0 |  |  | 2.8 | 161.8 | 170.2 | 161.8 | 175.8 | 170.5 | 145.6 | 127.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 14 | Spiritcaller Leggings (280954) | 162.0 |  |  | 1.4 | 163.4 | 169.6 | 163.4 | 174.7 | 171.5 | 151.8 | 130.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Dusksong Dungarees (278294) | 125.0 |  |  |  | 125.0 | 130.5 | 125.0 | 168.2 | 174.4 | 165.7 | 112.0 | top |  |
| 16 | Beaststalker's Pants (16678) | 137.4 |  |  | 7.1 | 144.6 | 140.9 | 144.6 | 164.7 | 174.0 | 150.6 | 121.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Kilt (280960) | 160.8 |  |  | 1.5 | 162.2 | 169.1 | 162.2 | 172.4 | 166.7 | 145.1 | 127.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Kaldorei Resistance Leggings (278511) | 158.0 |  |  |  | 158.0 | 157.5 | 158.0 | 171.8 | 172.1 | 150.9 | 125.9 | top |  |
| 19 | Tristam Legguards (12964) | 140.8 |  |  |  | 140.8 | 164.5 | 140.8 | 170.6 | 151.6 | 146.9 | 116.4 | top, guide |  |
| 20 | Overgrowth Leggings (279516) | 146.7 |  |  |  | 146.7 | 170.1 | 146.7 | 155.3 | 149.5 | 129.6 | 112.3 | top |  |
| 21 | Leggings of Destruction (18524) | 153.2 |  |  |  | 153.2 | 150.4 | 153.2 | 170.1 | 169.0 | 151.5 | 121.5 | top, guide |  |
| 22 | Leggings of Freedom and Sorrow (270115) | 137.2 |  |  |  | 137.2 | 134.4 | 137.2 | 163.9 | 142.4 | 146.3 | 101.7 | top |  |
| 23 | Leggings of Ancient Council (278443) | 152.6 |  |  |  | 152.6 | 156.0 | 152.6 | 162.4 | 158.4 | 141.3 | 116.9 | top |  |
| 24 | Savage Gladiator Leggings (11728) | 142.5 |  |  | 2.4 | 144.9 | 137.8 | 144.9 | 161.3 | 161.9 | 149.0 | 117.7 | top |  |
| 25 | Sentinel's Lizardhide Pants (22750) | 141.9 |  |  |  | 141.9 | 143.8 | 141.9 | 156.4 | 161.8 | 133.8 | 117.5 | top |  |
| 26 | Premier Flatmail Leggings (274180) | 135.0 |  |  | 8.7 | 143.7 | 151.7 | 143.7 | 159.8 | 148.8 | 137.6 | 115.5 | top |  |
| 28 | Bloodmail Legguards (14612) | 136.0 |  |  | 4.9 | 141.0 | 140.1 | 141.0 | 154.1 | 156.1 | 136.7 | 113.9 | set partner |  |
| 31 | Spiritcaller Leggings (273932) | 140.7 |  |  | 1.4 | 142.1 | 147.0 | 142.1 | 152.3 | 149.1 | 133.5 | 113.8 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 35 | Spiritcaller Pants (273936) | 136.4 |  |  | 2.8 | 139.2 | 146.4 | 139.2 | 151.4 | 146.7 | 125.8 | 110.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 37 | Premier Scalemail Legguards (274195) | 132.0 |  |  | 9.2 | 141.2 | 140.7 | 141.2 | 150.3 | 140.9 | 130.2 | 109.4 | set partner |  |
| 40 | Spiritcaller Kilt (276538) | 137.2 |  |  | 1.5 | 138.7 | 144.7 | 138.7 | 147.6 | 142.6 | 124.1 | 109.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 42 | Kilt of The Five Thunders (227005) | 112.9 |  |  | 7.1 | 120.0 | 144.9 | 120.0 | 127.4 | 123.2 | 105.4 | 92.6 | set partner |  |
| 46 | Shadowcraft Pants (16709) | 109.0 |  |  | 7.1 | 116.1 | 108.5 | 116.1 | 136.3 | 142.7 | 126.1 | 101.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Legplates of The Five Thunders (227020) | 126.2 |  |  | 7.1 | 133.3 | 137.4 | 133.3 | 140.2 | 138.1 | 119.5 | 104.6 | set partner |  |
| 60 | Leggings of The Five Thunders (227012) | 113.7 |  |  | 7.1 | 120.8 | 126.0 | 120.8 | 129.6 | 125.7 | 105.1 | 93.3 | set partner |  |
| 83 | Kilt of Elements (16668) | 94.0 |  |  | 7.3 | 101.3 | 109.5 | 101.3 | 110.6 | 106.1 | 89.3 | 78.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Cadaverous Leggings (14638) | 86.6 |  |  | 2.3 | 88.9 | 95.4 | 88.9 | 101.9 | 91.4 | 88.5 | 73.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 124 | Wildheart Kilt (16719) | 73.6 |  |  | 9.0 | 82.5 | 86.6 | 82.5 | 89.3 | 91.1 | 72.5 | 69.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Defias Enforcer's Legguards (276746) | 69.9 |  |  |  | 69.9 | 84.2 | 69.9 | 82.0 | 89.5 | 80.8 | 59.9 | unvalued: set not in the sim |  |
| 133 | Stormshroud Pants (15057) | 64.1 |  |  | 1.0 | 65.0 | 82.9 | 65.0 | 84.8 | 79.8 | 77.3 | 56.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 145 | Magister's Leggings (16687) | 47.5 |  |  | 7.3 | 54.8 | 77.5 | 54.8 | 61.6 | 61.7 | 44.7 | 47.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Dreadmist Leggings (16699) | 55.1 |  |  | 7.3 | 62.4 | 66.6 | 62.4 | 69.8 | 69.5 | 52.2 | 53.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Skirt (16694) | 48.6 |  |  | 7.3 | 55.9 | 60.9 | 55.9 | 62.9 | 64.6 | 45.6 | 48.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | The Postmaster's Trousers (13389) | 52.6 |  |  | 3.2 | 55.9 | 61.4 | 55.9 | 61.9 | 63.8 | 44.8 | 47.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (44 of 1682 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 142.1 |  |  |  | 142.1 | 163.6 | 142.1 | 159.7 | 165.9 | 142.9 | 115.5 | top, current | yes |
| 2 | Pulsewalker Boots (278919) | 141.6 |  |  |  | 141.6 | 133.7 | 141.6 | 161.2 | 165.7 | 152.5 | 115.7 | top |  |
| 3 | Premier Knight-Champion's Scalemail Boots (274198) | 124.5 |  |  | 21.1 | 145.6 | 146.3 | 145.6 | 154.6 | 147.1 | 136.1 | 115.7 | top |  |
| 4 | Ashleaf Treads (278409) | 128.4 |  |  |  | 128.4 | 153.7 | 128.4 | 148.2 | 119.5 | 126.9 | 91.1 | top |  |
| 5 | Premier Knight-Champion's Flatmail Boots (274183) | 122.4 |  |  | 21.1 | 143.6 | 144.3 | 143.6 | 151.0 | 145.5 | 132.4 | 115.6 | top |  |
| 6 | Stillwater Striders (278930) | 122.1 |  |  |  | 122.1 | 112.5 | 122.1 | 142.7 | 150.3 | 136.6 | 104.7 | top |  |
| 7 | Premier Knight-Champion's Linkmail Boots (274206) | 119.7 |  |  | 21.1 | 140.8 | 142.2 | 140.8 | 148.3 | 142.5 | 127.5 | 111.8 | top |  |
| 8 | Boots of Hidden Tracks (278503) | 117.0 |  |  |  | 117.0 | 106.5 | 117.0 | 137.5 | 146.7 | 132.0 | 101.2 | top |  |
| 9 | Drudge Boots (21532) | 123.7 |  |  |  | 123.7 | 121.6 | 123.7 | 141.9 | 144.2 | 131.3 | 109.9 | top |  |
| 10 | Ash Covered Boots (18716) | 111.0 |  |  |  | 111.0 | 123.9 | 111.0 | 142.5 | 130.2 | 126.9 | 93.8 | top |  |
| 11 | Foreststalker Treads (278480) | 118.1 |  |  |  | 118.1 | 109.6 | 118.1 | 136.6 | 140.7 | 128.9 | 99.7 | top |  |
| 12 | Beaststalker's Boots (16675) | 113.2 |  |  | 7.1 | 120.3 | 114.1 | 120.3 | 135.8 | 139.9 | 127.2 | 99.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Highlander's Chain Greaves (20050) | 120.5 |  |  | 5.0 | 125.5 | 121.4 | 125.5 | 139.6 | 139.5 | 125.7 | 101.5 | top, guide |  |
| 14 | Highlander's Mail Greaves (20051) | 120.5 |  |  | 5.0 | 125.5 | 121.4 | 125.5 | 139.6 | 139.5 | 125.7 | 101.5 | top |  |
| 15 | Timmy's Galoshes (13402) | 115.0 |  |  |  | 115.0 | 111.2 | 115.0 | 129.5 | 133.1 | 117.4 | 93.5 | top, guide |  |
| 16 | Spiritcaller Boots (280959) | 119.9 |  |  | 1.5 | 121.4 | 126.1 | 121.4 | 128.7 | 124.3 | 109.7 | 95.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Swiftdart Battleboots (13284) | 111.2 |  |  |  | 111.2 | 107.7 | 111.2 | 125.2 | 128.4 | 113.1 | 90.3 | top, guide |  |
| 18 | Octoclaw Chain Boots (280017) | 115.0 |  |  |  | 115.0 | 113.6 | 115.0 | 127.0 | 126.2 | 110.6 | 91.0 | top |  |
| 19 | Spiritcaller Treads (280953) | 117.3 |  |  | 1.4 | 118.7 | 123.8 | 118.7 | 126.5 | 126.1 | 112.2 | 95.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Spiritcaller Greaves (280945) | 114.4 |  |  | 2.8 | 117.2 | 123.3 | 117.2 | 126.5 | 123.1 | 103.8 | 92.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Savage Gladiator Greaves (11731) | 109.8 |  |  | 2.4 | 112.1 | 106.6 | 112.1 | 125.1 | 126.4 | 116.2 | 91.5 | top, guide |  |
| 23 | Bloodmail Boots (14616) | 97.0 |  |  | 4.9 | 101.9 | 121.5 | 101.9 | 110.8 | 111.3 | 98.4 | 81.5 | top |  |
| 25 | Summitrider Footpads (278274) | 78.1 |  |  |  | 78.1 | 119.1 | 78.1 | 85.2 | 82.9 | 66.9 | 62.3 | top |  |
| 29 | Flickerstep Treads (278937) | 110.2 |  |  |  | 110.2 | 114.2 | 110.2 | 116.3 | 115.0 | 98.1 | 85.2 | top |  |
| 32 | Highlander's Leather Boots (20052) | 97.8 |  |  | 5.0 | 102.9 | 97.5 | 102.9 | 114.4 | 112.5 | 105.0 | 84.0 | set partner |  |
| 37 | Treads of The Five Thunders (227023) | 93.8 |  |  | 7.1 | 100.9 | 108.0 | 100.9 | 112.6 | 109.5 | 93.6 | 83.1 | set partner |  |
| 38 | Shadowcraft Boots (16711) | 84.8 |  |  | 7.1 | 91.9 | 90.5 | 91.9 | 106.5 | 112.5 | 102.2 | 80.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Spiritcaller Boots (276541) | 104.4 |  |  | 1.5 | 105.9 | 109.9 | 105.9 | 112.3 | 108.5 | 95.8 | 83.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Spiritcaller Treads (273935) | 103.2 |  |  | 1.4 | 104.5 | 109.0 | 104.5 | 111.6 | 111.0 | 99.0 | 83.7 | unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 47 | Spiritcaller Greaves (273939) | 99.3 |  |  | 2.8 | 102.1 | 107.3 | 102.1 | 110.1 | 107.0 | 90.6 | 80.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Premier Scalemail Walkers (274176) | 94.5 |  |  | 9.2 | 103.6 | 104.1 | 103.6 | 110.0 | 103.6 | 95.7 | 80.2 | set partner |  |
| 49 | Slippers of The Five Thunders (227007) | 95.9 |  |  | 7.1 | 103.0 | 107.9 | 103.0 | 109.6 | 107.5 | 90.0 | 81.0 | set partner |  |
| 50 | Premier Flatmail Greaves (274192) | 94.8 |  |  | 8.7 | 103.5 | 103.3 | 103.5 | 109.2 | 103.2 | 95.3 | 80.7 | set partner |  |
| 52 | Highlander's Lizardhide Boots (20053) | 93.2 |  |  | 5.0 | 98.2 | 96.1 | 98.2 | 107.8 | 105.6 | 95.2 | 79.4 | set partner |  |
| 64 | Greaves of The Five Thunders (227015) | 84.4 |  |  | 7.1 | 91.5 | 98.7 | 91.5 | 102.4 | 98.8 | 79.9 | 73.2 | set partner |  |
| 80 | Boots of Elements (16670) | 74.2 |  |  | 7.3 | 81.4 | 81.8 | 81.4 | 90.5 | 92.5 | 80.9 | 66.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Cadaverous Walkers (14641) | 78.2 |  |  | 2.3 | 80.5 | 78.2 | 80.5 | 86.2 | 77.3 | 74.6 | 62.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 130 | Dreadmist Sandals (16704) | 52.1 |  |  | 7.3 | 59.4 | 60.1 | 59.4 | 65.3 | 62.5 | 52.6 | 49.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Wildheart Boots (16715) | 49.0 |  |  | 9.0 | 58.0 | 61.2 | 58.0 | 63.8 | 62.3 | 49.7 | 47.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Defias Enforcer's Prowlers (287021) | 59.4 |  |  |  | 59.4 | 57.5 | 59.4 | 63.8 | 57.1 | 55.1 | 46.1 | unvalued: set not in the sim |  |
| 153 | The Postmaster's Treads (13391) | 50.3 |  |  | 3.2 | 53.5 | 56.3 | 53.5 | 58.5 | 58.2 | 45.0 | 44.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 167 | Magister's Boots (16682) | 34.7 |  |  | 7.3 | 42.0 | 46.5 | 42.0 | 46.5 | 48.2 | 34.0 | 36.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Devout Sandals (16691) | 35.1 |  |  | 7.3 | 42.4 | 45.8 | 42.4 | 47.6 | 47.8 | 35.0 | 36.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Stormcloth Boots (10039) | 39.5 |  |  |  | 39.5 | 38.6 | 39.5 | 42.0 | 40.8 | 37.2 | 32.6 | unvalued: set not in the sim |  |

## finger (37 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 95.6 |  |  |  | 95.6 | 97.8 | 95.6 | 113.1 | 86.2 | 96.0 | 65.2 | top, current | yes |
| 2 | Basaltus' Seal (278269) | 65.8 |  |  |  | 65.8 | 69.5 | 65.8 | 81.7 | 68.3 | 94.5 | 76.0 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 53.8 |  |  |  | 53.8 | 71.1 | 53.8 | 92.1 | 65.0 | 79.7 | 39.5 | top, current | yes |
| 4 | Watcher's Signet of Vigilance (275980) | 47.8 |  |  |  | 47.8 | 65.6 | 47.8 | 85.4 | 59.2 | 74.1 | 34.7 | top, guide |  |
| 5 | Ring of Awareness (272409) | 67.2 |  |  |  | 67.2 | 70.9 | 67.2 | 83.9 | 58.2 | 70.7 | 43.0 | top |  |
| 6 | The Uncertain Circle (278945) | 42.7 |  |  |  | 42.7 | 49.0 | 42.7 | 75.7 | 83.0 | 76.3 | 48.2 | top |  |
| 7 | Drakeclaw Band of Eluding (10795, suffix 1769) | 54.4 |  |  |  | 54.4 | 71.0 | 54.4 | 80.9 | 69.4 | 71.6 | 48.1 | top |  |
| 7 | Drakeclaw Band of the Monkey (10795, suffix 609) | 57.6 |  |  |  | 57.6 | 55.4 | 57.6 | 71.6 | 63.4 | 64.8 | 44.6 | top |  |
| 8 | Gloomrunner's Ring (278426) | 51.9 |  |  |  | 51.9 | 75.8 | 51.9 | 62.1 | 65.3 | 58.5 | 46.6 | top |  |
| 9 | Band of the Steadfast Hero (22331) | 61.0 |  |  |  | 61.0 | 63.2 | 61.0 | 74.9 | 54.0 | 63.2 | 40.6 | top |  |
| 10 | Tracker's Signet of Vigilance (275975) | 38.9 |  |  |  | 38.9 | 56.4 | 38.9 | 74.5 | 51.5 | 65.0 | 28.9 | top, guide |  |
| 11 | Purified Loop (278927) | 58.8 |  |  |  | 58.8 | 62.2 | 58.8 | 71.6 | 53.4 | 57.4 | 39.8 | top |  |
| 12 | Naglering (11669) | 57.6 | 0.7 |  |  | 58.3 | 59.8 | 58.3 | 69.0 | 51.2 | 58.2 | 38.7 | top |  |
| 13 | Ring of Demonic Potency (18315) | 54.4 |  |  |  | 54.4 | 56.8 | 54.4 | 67.9 | 45.9 | 56.4 | 34.2 | top |  |
| 14 | Ezra's Seal of Authenticity (276396) | 51.4 |  |  |  | 51.4 | 59.8 | 51.4 | 66.8 | 54.9 | 56.8 | 42.1 | top |  |
| 15 | Nighthunt Signet (278547) | 50.3 |  |  |  | 50.3 | 48.6 | 50.3 | 57.9 | 65.7 | 52.9 | 46.9 | top |  |
| 16 | Innervating Band (18701) | 47.9 |  |  |  | 47.9 | 41.9 | 47.9 | 58.3 | 63.7 | 56.4 | 44.1 | top |  |
| 17 | Band of Fallen Ambition (280212) | 33.9 |  |  |  | 33.9 | 62.0 | 33.9 | 41.8 | 52.7 | 44.1 | 34.8 | top |  |
| 18 | Myrmidon's Signet (2246) | 52.0 |  |  |  | 52.0 | 47.5 | 52.0 | 59.8 | 61.2 | 54.8 | 46.2 | top, guide |  |
| 19 | Ring of Root and Star (278506) | 26.4 |  |  |  | 26.4 | 43.8 | 26.4 | 59.6 | 46.1 | 53.8 | 24.7 | top |  |
| 20 | Initiate's Signet of Vigilance (275971) | 26.0 |  |  |  | 26.0 | 43.6 | 26.0 | 59.1 | 39.9 | 52.2 | 19.8 | top |  |
| 21 | Cutthroat's Signet (272408) | 43.9 |  |  |  | 43.9 | 58.3 | 43.9 | 53.5 | 58.6 | 51.9 | 40.5 | top, guide |  |
| 22 | Signet of Darkhallow (278981) | 30.7 |  |  |  | 30.7 | 58.6 | 30.7 | 36.3 | 35.5 | 29.6 | 26.9 | top |  |
| 23 | Prismatic Band of Eluding (12017, suffix 1772) | 36.7 |  |  |  | 36.7 | 50.7 | 36.7 | 57.4 | 57.4 | 52.6 | 39.7 | top |  |
| 23 | Prismatic Band of the Defender (12017, suffix 990423) | 46.1 |  |  |  | 46.1 | 46.6 | 46.1 | 55.2 | 41.7 | 46.3 | 32.2 | top |  |
| 24 | Protector's Band (19514) | 42.4 |  |  |  | 42.4 | 38.1 | 42.4 | 50.4 | 56.6 | 49.2 | 40.0 | top |  |
| 26 | Opal Ring of the Defender (11980, suffix 990423) | 46.1 |  |  |  | 46.1 | 46.6 | 46.1 | 55.2 | 41.7 | 46.3 | 32.2 | top |  |
| 26 | Opal Ring of the Monkey (11980, suffix 614) | 43.9 |  |  |  | 43.9 | 38.8 | 43.9 | 52.5 | 55.2 | 49.5 | 39.5 | top |  |
| 27 | Jungle Ring of Eluding (12016, suffix 1770) | 34.7 |  |  |  | 34.7 | 49.0 | 34.7 | 54.9 | 54.3 | 50.0 | 37.8 | top |  |
| 28 | Magma Forged Band (22255) | 40.5 |  |  |  | 40.5 | 36.0 | 40.5 | 48.8 | 54.8 | 47.8 | 38.1 | top |  |
| 29 | Band of Flesh (13373) | 48.8 |  |  |  | 48.8 | 45.7 | 48.8 | 54.4 | 52.0 | 48.1 | 40.4 | top |  |
| 30 | Ouroboros Ring (260216) | 50.2 |  |  |  | 50.2 | 48.7 | 50.2 | 53.9 | 49.7 | 46.9 | 38.9 | top |  |
| 31 | Warden's Signet of Ferocity (275981) | 35.8 |  |  |  | 35.8 | 53.7 | 35.8 | 39.2 | 35.1 | 33.7 | 30.1 | top |  |
| 32 | Ring of Protection (15855) | 50.5 |  |  |  | 50.5 | 49.6 | 50.5 | 53.6 | 47.9 | 46.3 | 36.7 | top |  |
| 43 | Watcher's Signet of Ferocity (275976) | 31.0 |  |  |  | 31.0 | 49.2 | 31.0 | 33.9 | 30.4 | 29.1 | 26.1 | top |  |
| 120 | The Postmaster's Seal (13392) | 17.4 |  |  | 3.2 | 20.6 | 22.1 | 20.6 | 23.8 | 24.9 | 17.5 | 19.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (48 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 64.0 | 16.7 |  |  | 80.7 | 88.0 | 80.7 | 101.5 | 65.8 | 87.1 | 50.3 | top, guide |  |
| 2 | Onyxia Blood Talisman (18406) | 58.7 |  |  |  | 58.7 | 81.0 | 58.7 | 88.2 | 60.5 | 74.0 | 43.1 | top, current | yes |
| 3 | Seed of Eternity (278208) | 69.2 | 0.5 |  |  | 69.7 | 73.7 | 69.7 | 87.9 | 57.7 | 73.2 | 42.5 | top, current | yes |
| 4 | The Lion Horn of Stormwind (14557) | 39.4 | 28.2 |  |  | 67.6 | 72.1 | 67.6 | 80.4 | 58.4 | 71.6 | 48.9 | top |  |
| 5 | Vigilance Charm (18370) | 3.7 | 66.1 |  |  | 69.8 | 70.1 | 69.8 | 69.9 | 72.1 | 70.5 | 70.6 | top, guide |  |
| 6 | Stormpike Insignia Rank 6 (17904) | 37.5 |  |  |  | 37.5 | 71.0 | 37.5 | 68.9 | 59.4 | 57.5 | 44.0 | top, guide: unmodelled use |  |
| 7 | Arena Grand Master (19024) | 18.8 | 30.7 |  |  | 49.4 | 66.2 | 49.4 | 65.1 | 60.4 | 59.4 | 52.7 | top |  |
| 8 | Darkmoon Card: Heroism (19287) | 0.0 | 54.1 |  |  | 54.1 | 54.1 | 54.1 | 54.1 | 54.1 | 54.1 | 54.1 | top |  |
| 9 | Talisman of Arathor (20071) | 23.9 | 24.5 |  |  | 48.4 | 46.5 | 48.4 | 51.1 | 47.8 | 46.7 | 43.9 | top |  |
| 10 | Talisman of Arathor (21117) | 19.9 | 21.8 |  |  | 41.7 | 40.1 | 41.7 | 44.0 | 41.2 | 40.3 | 37.9 | top |  |
| 11 | Mark of Tyranny (13966) | 18.8 | 6.2 |  |  | 25.0 | 41.7 | 25.0 | 40.6 | 35.9 | 35.0 | 28.2 | top, guide |  |
| 12 | Fingerbreaker Stamp (276743) | 29.5 |  |  |  | 29.5 | 32.9 | 29.5 | 39.1 | 22.6 | 32.5 | 15.5 | top |  |
| 13 | Smotts' Compass (4130) | 18.8 |  |  |  | 18.8 | 35.5 | 18.8 | 34.4 | 29.7 | 28.8 | 22.0 | top |  |
| 14 | Stormpike Insignia Rank 3 (17901) | 18.8 |  |  |  | 18.8 | 35.5 | 18.8 | 34.4 | 29.7 | 28.8 | 22.0 | top, unvalued: unmodelled use |  |
| 15 | Stormpike Insignia Rank 4 (17902) | 18.8 |  |  |  | 18.8 | 35.5 | 18.8 | 34.4 | 29.7 | 28.8 | 22.0 | top, unvalued: unmodelled use |  |
| 16 | Stormpike Insignia Rank 5 (17903) | 18.8 |  |  |  | 18.8 | 35.5 | 18.8 | 34.4 | 29.7 | 28.8 | 22.0 | top, unvalued: unmodelled use |  |
| 17 | Force of Will (11810) | 19.7 | 8.4 |  |  | 28.1 | 30.3 | 28.1 | 34.5 | 23.5 | 30.1 | 18.7 | top |  |
| 18 | The Hanging Thread (278939) | 32.5 |  |  |  | 32.5 | 29.8 | 32.5 | 31.9 | 29.6 | 31.0 | 25.1 | top |  |
| 19 | Demon's Blood (10779) | 27.2 |  |  |  | 27.2 | 28.0 | 27.2 | 30.7 | 20.1 | 29.1 | 14.3 | top |  |
| 20 | Lucky Shovelnose Tuft (280060) | 3.0 | 21.9 |  |  | 25.0 | 26.5 | 25.0 | 26.6 | 29.4 | 24.5 | 26.9 | top |  |
| 21 | Prism of Duality (278304) | 0.0 | 4.0 |  |  | 4.0 | 27.9 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 22 | Volunteer's Lucky Seal (271906) | 24.3 |  |  |  | 24.3 | 23.6 | 24.3 | 26.8 | 23.8 | 23.7 | 20.5 | top |  |
| 23 | Scalding Flamehoof (280074) | 18.7 |  |  |  | 18.7 | 18.5 | 18.7 | 22.6 | 25.5 | 19.4 | 17.8 | top |  |
| 26 | Everlook Pathcarver (274759) | 11.2 | 7.3 |  |  | 18.5 | 23.8 | 18.5 | 21.5 | 20.8 | 20.0 | 22.4 | top |  |
| 27 | Smoking Heart of the Mountain (11811) | 7.4 | 14.9 |  |  | 22.3 | 23.5 | 22.3 | 22.1 | 22.0 | 23.0 | 22.0 | top |  |
| 28 | Toy Soldier (274386) | 0.0 | 23.1 |  |  | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | 23.1 | top |  |
| 29 | Mark of Resolution (17759) | 0.0 | 22.5 |  |  | 22.5 | 22.5 | 22.5 | 22.5 | 22.5 | 22.5 | 22.5 | top |  |
| 35 | Chained Essence of Eranikus (10455) | 0.0 | 20.0 |  |  | 20.0 | 20.0 | 20.0 | 20.0 | 20.0 | 20.0 | 20.0 | guide |  |
| 57 | Ultra-Flash Shadow Reflector (18639) | 10.0 |  |  |  | 10.0 | 8.1 | 10.0 | 6.2 | 6.7 | 9.9 | 5.2 | unvalued: unmodelled use |  |
| 60 | Heart of Noxxion (17744) | 6.7 |  |  |  | 6.7 | 9.9 | 6.7 | 8.5 | 8.1 | 7.6 | 9.1 | unvalued: unmodelled use |  |
| 85 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.5 | 0.0 | unvalued: unmodelled use |  |
| 88 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 114 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (37 of 602 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 226.4 |  |  | 226.4 | 226.4 | 226.4 | 226.4 | 226.4 | 226.4 | 226.4 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 11.9 |  | 117.4 |  | 129.3 | 143.3 | 129.3 | 159.3 | 160.2 | 160.1 | 137.3 | top |  |
| 3 | Amalgamation Splitter (280207) | 45.9 | 20.8 | 65.8 |  | 132.5 | 126.8 | 132.5 | 142.3 | 147.2 | 140.4 | 128.8 | top |  |
| 4 | Deceit (228162) | 36.7 |  | 75.5 |  | 112.2 | 127.5 | 112.2 | 129.9 | 122.7 | 120.9 | 112.0 | top |  |
| 5 | Greenhammer (279261) | 39.9 |  | 66.4 |  | 106.3 | 121.9 | 106.3 | 113.5 | 114.4 | 109.8 | 101.6 | top, guide |  |
| 6 | Premier Grand Marshal's Mageblade (272856) | 75.8 |  | 27.6 |  | 103.3 | 106.4 | 103.3 | 107.3 | 119.9 | 99.1 | 97.4 | top |  |
| 7 | Matron's Call (278551) | 50.7 |  | 46.9 |  | 97.7 | 100.4 | 97.7 | 100.9 | 119.6 | 93.5 | 95.2 | top |  |
| 8 | The Tangleclaw (278668) | 62.0 |  | 39.5 |  | 101.5 | 107.3 | 101.5 | 106.5 | 117.0 | 100.8 | 98.0 | top |  |
| 9 | Premier Grand Marshal's Warhammer (272857) | 57.3 |  | 31.3 |  | 88.7 | 94.4 | 88.7 | 98.0 | 114.0 | 87.1 | 87.9 | top |  |
| 10 | Secare'alas, Edge of Shattering Skies (278461) | 16.0 | 7.3 | 63.3 |  | 86.6 | 111.3 | 86.6 | 88.4 | 86.2 | 85.4 | 83.5 | top |  |
| 11 | Bandalar's Grasp (278209) | 52.2 |  | 34.3 |  | 86.5 | 109.8 | 86.5 | 87.5 | 99.4 | 85.6 | 84.2 | top |  |
| 12 | Premier Grand Marshal's Handaxe (272839) | 35.3 |  | 69.7 |  | 105.0 | 103.1 | 105.0 | 108.9 | 105.7 | 104.2 | 99.2 | top |  |
| 13 | Premier Grand Marshal's Right Hand Blade (272844) | 35.3 |  | 69.7 |  | 105.0 | 103.1 | 105.0 | 108.9 | 105.7 | 104.2 | 99.2 | top |  |
| 14 | Premier Grand Marshal's Punisher (272847) | 35.3 |  | 69.7 |  | 105.0 | 103.1 | 105.0 | 108.9 | 105.7 | 104.2 | 99.2 | top |  |
| 15 | Premier Grand Marshal's Dirk (272843) | 35.3 |  | 65.0 |  | 100.3 | 98.4 | 100.3 | 104.3 | 101.0 | 99.5 | 94.5 | top |  |
| 16 | Fang of the Forlorn (278223) | 58.4 |  | 24.1 |  | 82.5 | 83.4 | 82.5 | 87.0 | 103.1 | 79.0 | 78.4 | top |  |
| 17 | Edge of Obsession (278670) | 39.9 |  | 47.5 |  | 87.4 | 82.2 | 87.4 | 96.5 | 102.2 | 95.7 | 84.8 | top |  |
| 18 | Dream's Divide (279513) | 61.8 |  | 17.8 |  | 79.6 | 101.7 | 79.6 | 81.9 | 93.0 | 75.8 | 75.3 | top |  |
| 19 | Timeworn Mace (18376) | 35.4 |  | 63.4 |  | 98.8 | 97.4 | 98.8 | 101.7 | 99.1 | 96.7 | 91.7 | top |  |
| 20 | Dreadmire Hatchet (278227) | 18.4 |  | 80.2 |  | 98.6 | 97.8 | 98.6 | 100.2 | 101.0 | 98.4 | 96.8 | top |  |
| 21 | Beastbreaker (278222) | 17.0 |  | 82.1 |  | 99.1 | 98.2 | 99.1 | 100.7 | 98.8 | 98.1 | 96.5 | top |  |
| 22 | Hand of Edward the Odd (2243) | 41.4 | -0.6 | 41.7 |  | 82.5 | 89.1 | 82.5 | 84.1 | 99.8 | 77.4 | 83.3 | top, guide |  |
| 23 | Bone Slicing Hatchet (18737) | 35.9 |  | 49.4 |  | 85.4 | 80.6 | 85.4 | 93.7 | 99.2 | 93.2 | 83.2 | top |  |
| 24 | Deepscar Knucklebreaker (278555) | 16.9 |  | 80.2 |  | 97.1 | 96.6 | 97.1 | 99.0 | 98.3 | 97.6 | 94.7 | top |  |
| 25 | Riftbite (278665) | 0.0 |  | 95.5 |  | 95.5 | 95.5 | 95.5 | 95.5 | 95.5 | 95.5 | 95.5 | top |  |
| 26 | Eskhandar's Right Claw (18203) | 0.0 | 3.3 | 90.8 | 0.1 | 94.1 | 94.1 | 94.1 | 94.1 | 94.1 | 94.1 | 94.1 | top |  |
| 30 | Ironfoe (11684) | 0.0 | 38.4 | 50.6 |  | 88.9 | 88.9 | 88.9 | 88.9 | 88.9 | 88.9 | 88.9 | top, guide |  |
| 55 | Fist of Stone (17733) | 21.5 |  | 47.6 |  | 69.0 | 67.9 | 69.0 | 72.3 | 69.3 | 66.9 | 65.4 | unvalued: unmodelled chance on hit |  |
| 65 | Masterwork Stormhammer (12794) | 0.0 | 4.0 | 62.3 |  | 66.3 | 66.3 | 66.3 | 66.3 | 66.3 | 66.3 | 66.3 | guide |  |
| 76 | Hurd Smasher (13198) | 0.0 |  | 61.8 |  | 61.8 | 61.8 | 61.8 | 61.8 | 61.8 | 61.8 | 61.8 | unvalued: unmodelled chance on hit |  |
| 84 | Fist of Stone (17943) | 8.7 |  | 51.1 |  | 59.8 | 59.9 | 59.8 | 60.0 | 59.2 | 59.0 | 57.0 | unvalued: unmodelled chance on hit |  |
| 120 | Serenity (12781) | 0.0 |  | 48.9 |  | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | unvalued: unmodelled chance on hit |  |
| 146 | Keris of Zul'Serak (12582) | 0.0 | 4.6 | 35.6 |  | 40.2 | 40.2 | 40.2 | 40.2 | 40.2 | 40.2 | 40.2 | guide |  |
| 149 | Fist of the Damned (10804) | 9.8 |  | 25.2 |  | 35.1 | 36.2 | 35.1 | 38.3 | 32.8 | 36.1 | 30.4 | unvalued: unmodelled chance on hit |  |
| 152 | Demonfork (12621) | 0.0 |  | 36.2 |  | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | unvalued: unmodelled chance on hit |  |
| 165 | Enchanted Azsharite Felbane Dagger (10697) | 3.0 |  | 22.9 |  | 25.9 | 26.1 | 25.9 | 25.9 | 25.9 | 25.9 | 25.9 | unvalued: unmodelled use |  |
| 180 | Julie's Dagger (6660) | 0.0 |  | 12.9 |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | unvalued: unmodelled chance on hit |  |

## offhand (43 of 2057 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 645.4 |  |  |  | 645.4 | 662.0 | 645.4 | 685.4 | 614.4 | 653.3 | 500.5 | top, top shield |  |
| 2 | Barrow Bastion (278992) | 625.0 |  |  |  | 625.0 | 658.5 | 625.0 | 677.7 | 609.4 | 641.1 | 496.3 | top, top shield, current | yes |
| 3 | Crystalline Rampart (278658) | 614.4 |  |  |  | 614.4 | 650.1 | 614.4 | 641.5 | 598.2 | 615.2 | 488.8 | top, top shield |  |
| 4 | Premier Grand Marshal's Barricade (278468) | 610.7 |  |  |  | 610.7 | 624.8 | 610.7 | 639.1 | 594.4 | 610.3 | 485.7 | top, top shield |  |
| 5 | Premier Grand Marshal's Aegis (272838) | 606.7 |  |  |  | 606.7 | 617.9 | 606.7 | 634.8 | 587.8 | 610.7 | 482.6 | top, top shield |  |
| 6 | Evergreen Shield (279262) | 584.8 |  |  |  | 584.8 | 596.0 | 584.8 | 612.6 | 569.3 | 589.5 | 463.6 | top, top shield, guide |  |
| 7 | Draconian Deflector (12602) | 535.5 |  |  |  | 535.5 | 551.6 | 535.5 | 572.9 | 506.8 | 545.5 | 411.9 | top, top shield |  |
| 8 | The Immovable Object (19321) | 533.5 |  |  |  | 533.5 | 546.3 | 533.5 | 560.8 | 523.1 | 565.6 | 454.3 | top, top shield |  |
| 9 | Darrowshire Strongguard (14002) | 518.5 |  |  |  | 518.5 | 534.3 | 518.5 | 549.7 | 496.6 | 526.4 | 408.2 | top, top shield |  |
| 10 | Antique Bulwark (281637) | 502.6 |  |  |  | 502.6 | 515.7 | 502.6 | 536.6 | 476.7 | 508.9 | 387.3 | top, top shield |  |
| 11 | Skullflame Shield (1168) | 499.6 | 11.6 |  |  | 511.2 | 522.3 | 511.2 | 529.9 | 491.2 | 515.4 | 404.2 | top, top shield, guide |  |
| 12 | Raptorscale Bulwark (280014) | 493.9 |  |  |  | 493.9 | 519.3 | 493.9 | 525.4 | 487.6 | 507.7 | 401.1 | top |  |
| 13 | Husk of Nerub'enkan (13529) | 496.3 |  |  |  | 496.3 | 511.1 | 496.3 | 523.3 | 478.6 | 501.8 | 395.2 | top |  |
| 14 | Sacred Protector (16998) | 499.3 |  |  |  | 499.3 | 510.9 | 499.3 | 522.6 | 484.5 | 499.3 | 396.9 | top |  |
| 15 | Intricately Runed Shield (18696) | 486.6 |  |  |  | 486.6 | 499.4 | 486.6 | 510.8 | 478.4 | 518.1 | 416.3 | top, top shield |  |
| 16 | Barrier Shield (18499) | 455.8 |  |  |  | 455.8 | 484.6 | 455.8 | 499.1 | 450.9 | 517.9 | 404.2 | top |  |
| 17 | Draconian Aegis of the Legion (22336) | 493.6 |  |  |  | 493.6 | 504.6 | 493.6 | 515.0 | 478.8 | 498.5 | 393.4 | top |  |
| 18 | Bloodfur Bulwark (280063) | 460.7 |  |  |  | 460.7 | 486.7 | 460.7 | 504.7 | 453.0 | 511.9 | 398.2 | top |  |
| 19 | Observer's Shield (18485) | 477.9 |  |  |  | 477.9 | 511.6 | 477.9 | 499.2 | 464.7 | 477.3 | 379.5 | top |  |
| 20 | Rattlecage Buckler (14528) | 490.3 |  |  |  | 490.3 | 503.1 | 490.3 | 510.5 | 476.8 | 490.8 | 389.2 | top |  |
| 21 | Crest of Supremacy (10835) | 479.0 |  |  |  | 479.0 | 491.1 | 479.0 | 509.9 | 467.2 | 486.8 | 376.3 | top |  |
| 22 | Argent Defender (13243) | 487.1 |  |  |  | 487.1 | 496.9 | 487.1 | 509.2 | 469.8 | 490.9 | 386.4 | top |  |
| 23 | Avalanchion's Stony Hide (18673) | 484.6 |  |  |  | 484.6 | 494.6 | 484.6 | 508.8 | 471.9 | 502.0 | 400.4 | top |  |
| 24 | Burrow Barricade (274418) | 485.0 |  |  |  | 485.0 | 493.6 | 485.0 | 507.2 | 467.0 | 485.4 | 382.0 | top |  |
| 27 | Exalted Shield of the Monkey (14982, suffix 612) | 475.3 |  |  |  | 475.3 | 481.2 | 475.3 | 502.1 | 471.7 | 488.0 | 383.4 | top |  |
| 28 | Triumphant Shield of the Monkey (15687, suffix 614) | 477.3 |  |  |  | 477.3 | 483.1 | 477.3 | 504.3 | 473.6 | 489.9 | 385.1 | top |  |
| 31 | Petrified Bark Shield (18352) | 466.8 |  |  |  | 466.8 | 483.3 | 466.8 | 490.5 | 459.8 | 500.9 | 403.7 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 43.9 |  |  |  | 43.9 | 38.8 | 43.9 | 52.5 | 55.2 | 49.5 | 39.5 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 43.9 |  |  |  | 43.9 | 38.8 | 43.9 | 52.5 | 55.2 | 49.5 | 39.5 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 43.9 |  |  |  | 43.9 | 38.8 | 43.9 | 52.5 | 55.2 | 49.5 | 39.5 | top held |  |
| 95 | Premier Grand Marshal's Tome of Power (278158) | 49.0 |  |  |  | 49.0 | 49.5 | 49.0 | 53.7 | 53.3 | 42.6 | 41.7 | top held |  |
| 96 | Tome of Knowledge (13385) | 38.2 |  |  |  | 38.2 | 36.8 | 38.2 | 44.8 | 50.5 | 40.4 | 35.5 | top held |  |
| 97 | Elegant Scepter of the Monkey (15940, suffix 611) | 39.9 |  |  |  | 39.9 | 35.3 | 39.9 | 47.7 | 50.2 | 45.0 | 35.9 | top held |  |
| 98 | Bonecaster's Star of the Monkey (15986, suffix 611) | 39.9 |  |  |  | 39.9 | 35.3 | 39.9 | 47.7 | 50.2 | 45.0 | 35.9 | top held |  |
| 99 | Astral Orb of the Monkey (15987, suffix 611) | 39.9 |  |  |  | 39.9 | 35.3 | 39.9 | 47.7 | 50.2 | 45.0 | 35.9 | top held |  |
| 100 | Resplendent Orb of the Monkey (15988, suffix 611) | 39.9 |  |  |  | 39.9 | 35.3 | 39.9 | 47.7 | 50.2 | 45.0 | 35.9 | top held |  |
| 101 | Despair's End (278405) | 41.0 |  |  |  | 41.0 | 42.3 | 41.0 | 44.8 | 47.2 | 34.8 | 35.2 | top held |  |
| 102 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 35.9 |  |  |  | 35.9 | 31.8 | 35.9 | 43.0 | 45.2 | 40.5 | 32.3 | top held |  |
| 107 | Arachnidian Branch of the Monkey (15985, suffix 608) | 35.9 |  |  |  | 35.9 | 31.8 | 35.9 | 43.0 | 45.2 | 40.5 | 32.3 | top held |  |
| 108 | Insurgent's Manifesto (271932) | 40.1 |  |  |  | 40.1 | 39.4 | 40.1 | 44.2 | 42.2 | 35.5 | 33.6 | top held |  |
| 128 | Furbolg Medicine Pouch (16768) | 19.9 |  |  |  | 19.9 | 18.4 | 19.9 | 22.2 | 19.4 | 18.5 | 16.2 | unvalued: unmodelled use |  |
| 155 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 3.3 | 2.6 | 3.3 | 5.2 | 2.0 | 3.1 | unvalued: unmodelled use |  |
| 166 | Lapidis Tankard of Tidesippe (4696) | -29.4 |  |  |  | -29.4 | -21.7 | -29.4 | -35.2 | -41.6 | -42.5 | -27.5 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

