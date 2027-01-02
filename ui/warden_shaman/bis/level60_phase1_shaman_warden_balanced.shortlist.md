# Shortlist: shaman_warden_balanced

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c63c6bd6fe76a3c9993a`, in 7m46s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.3% (above 8% hit), Defense 380.0 (below 440 Defense), miss+dodge+parry+block 62.0% (below uncrushable).

Final set: hit 8.3% (above 8% hit), Defense 383.0 (below 440 Defense), miss+dodge+parry+block 66.3% (below uncrushable).

Weights per point (the six largest):

- current: Parry 12.5779, Dodge 11.9557, Block -9.1707, Expertise 8.6166, Crit 7.3348, MeleeHaste 6.4039
- below 8% hit: Hit 11.6794, Block -7.9219, Crit 7.5091, Parry 4.4642, Dodge 3.6514, SpellHaste -2.6426
- above 8% hit: Parry 12.5779, Dodge 11.9557, Block -9.1707, Expertise 8.6166, Crit 7.3348, MeleeHaste 6.4039
- below 440 Defense: Parry 17.1975, Dodge 16.0986, Expertise -7.5523, Crit 7.2795, MeleeHaste 5.9367, Block 4.6651
- above 440 Defense: Parry 12.6049, Dodge 12.3736, MeleeHaste 7.2543, Crit 7.1851, Expertise -6.1281, Block -4.0067
- below uncrushable: Dodge 17.9529, Parry 16.4277, Expertise -15.6858, Crit 6.9596, Defense 2.4385, Block 1.9980
- above uncrushable: Parry 47.2379, Dodge 46.5405, Block 23.2086, Crit 7.6857, MeleeHaste 7.6123, Expertise 6.6648

## head (49 of 1933 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 159.3 |  |  |  | 159.3 | 126.7 | 159.3 | 137.7 | 127.4 | 116.4 | 196.4 | top, current | yes |
| 2 | Howling Peak Helm (279515) | 149.4 |  |  |  | 149.4 | 107.8 | 149.4 | 129.7 | 120.6 | 106.3 | 179.4 | top |  |
| 3 | Mask of the Dreadmother (278936) | 137.0 |  |  |  | 137.0 | 93.7 | 137.0 | 124.1 | 99.9 | 104.6 | 170.2 | top |  |
| 4 | Helm of Narv (2245) | 139.6 |  |  |  | 139.6 | 103.5 | 139.6 | 121.0 | 113.6 | 105.4 | 150.3 | top, guide |  |
| 5 | Outlaw's Collar (279253) | 126.9 |  |  |  | 126.9 | 91.0 | 126.9 | 112.4 | 104.1 | 96.7 | 148.7 | top |  |
| 6 | Beaststalker's Cap (16677) | 126.1 |  |  | 2.9 | 129.0 | 95.3 | 129.0 | 112.2 | 105.0 | 93.8 | 148.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Mask of Festering Madness (278237) | 113.8 |  |  |  | 113.8 | 89.9 | 113.8 | 99.4 | 90.8 | 87.8 | 148.4 | top |  |
| 8 | Black Dragonscale Helm (252605) | 119.8 |  |  |  | 119.8 | 92.3 | 119.8 | 105.1 | 98.8 | 80.7 | 147.6 | top |  |
| 9 | Thaloruun, Crown of the Wild King (278488) | 124.6 |  |  |  | 124.6 | 88.0 | 124.6 | 95.3 | 90.2 | 78.1 | 147.4 | top |  |
| 10 | Triumphant Skullcap of Agility (15684, suffix 370) | 107.7 |  |  |  | 107.7 | 71.2 | 107.7 | 90.5 | 83.5 | 84.0 | 143.5 | top |  |
| 10 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 114.7 |  |  |  | 114.7 | 82.0 | 114.7 | 98.2 | 91.7 | 86.9 | 131.2 | top |  |
| 11 | Masterwork Circlet of Agility (10272, suffix 370) | 107.0 |  |  |  | 107.0 | 70.6 | 107.0 | 90.0 | 82.9 | 83.5 | 142.9 | top |  |
| 11 | Masterwork Circlet of the Monkey (10272, suffix 635) | 110.4 |  |  |  | 110.4 | 79.2 | 110.4 | 94.5 | 88.3 | 83.7 | 125.7 | top |  |
| 12 | Shapeshifter's Helm (270117) | 103.9 |  |  |  | 103.9 | 67.0 | 103.9 | 93.6 | 74.8 | 74.5 | 142.8 | top |  |
| 13 | Roostkeeper's Visage (278273) | 131.4 |  |  |  | 131.4 | 94.4 | 131.4 | 106.4 | 86.1 | 79.9 | 142.5 | top |  |
| 14 | Backwood Helm (18421) | 121.2 |  |  |  | 121.2 | 90.9 | 121.2 | 105.1 | 98.9 | 90.4 | 141.0 | top, guide |  |
| 15 | Dinofrill Casque (280019) | 128.5 |  |  |  | 128.5 | 96.1 | 128.5 | 111.3 | 104.8 | 98.2 | 140.1 | top, guide |  |
| 16 | Premier Warlord's Mail Helm (273341) | 125.6 |  |  | 14.3 | 139.9 | 122.5 | 139.9 | 125.5 | 121.8 | 104.6 | 120.7 | top |  |
| 17 | Premier Warlord's Linked Helm (272543) | 125.4 |  |  | 14.3 | 139.7 | 122.4 | 139.7 | 125.2 | 121.7 | 106.4 | 121.0 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 18 | Mercurial Circlet of Agility (10160, suffix 369) | 104.2 |  |  |  | 104.2 | 68.9 | 104.2 | 87.6 | 80.8 | 81.3 | 138.6 | top |  |
| 18 | Mercurial Circlet of the Monkey (10160, suffix 635) | 109.8 |  |  |  | 109.8 | 78.6 | 109.8 | 93.9 | 87.8 | 83.2 | 125.2 | top |  |
| 19 | Magnificent Helmet of Agility (15670, suffix 369) | 103.5 |  |  |  | 103.5 | 68.3 | 103.5 | 87.0 | 80.2 | 80.7 | 138.1 | top |  |
| 19 | Magnificent Helmet of the Monkey (15670, suffix 635) | 109.1 |  |  |  | 109.1 | 78.0 | 109.1 | 93.4 | 87.2 | 82.7 | 124.6 | top |  |
| 20 | Premier Warlord's Ringmail Helm (273349) | 120.1 |  |  | 14.3 | 134.4 | 115.9 | 134.4 | 119.7 | 116.0 | 99.5 | 115.0 | top |  |
| 21 | Impenetrable Helmet of Agility (15664, suffix 368) | 100.6 |  |  |  | 100.6 | 66.7 | 100.6 | 84.6 | 78.1 | 78.5 | 133.7 | top |  |
| 22 | Hood of Fractured Halls (278972) | 108.5 |  |  |  | 108.5 | 98.8 | 108.5 | 96.0 | 89.1 | 81.1 | 133.4 | top |  |
| 23 | Engraved Helm of Agility (10235, suffix 368) | 100.0 |  |  |  | 100.0 | 66.1 | 100.0 | 84.1 | 77.5 | 78.0 | 133.2 | top |  |
| 25 | Spiritcaller Crown (280957) | 123.8 |  |  | 3.0 | 126.8 | 108.6 | 126.8 | 99.6 | 99.7 | 78.0 | 110.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Shadowcraft Cap (16707) | 97.7 |  |  | 2.9 | 100.5 | 70.0 | 100.5 | 88.4 | 81.5 | 77.2 | 125.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Savage Gladiator Helm (11729) | 111.7 |  |  | 3.8 | 115.4 | 88.5 | 115.4 | 100.4 | 95.0 | 88.3 | 119.4 | top, guide |  |
| 35 | Warbear Helm (252485) | 108.7 |  |  |  | 108.7 | 80.4 | 108.7 | 96.5 | 89.9 | 82.6 | 119.3 | top |  |
| 38 | Spiritcaller Headdress (280963) | 114.9 |  |  | 1.1 | 116.0 | 114.3 | 116.0 | 100.0 | 99.6 | 81.9 | 98.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 42 | Helmet of Ten Storms (16947) | 114.1 |  |  |  | 114.1 | 101.7 | 114.1 | 101.5 | 98.5 | 80.1 | 100.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Spiritcaller Helmet (280951) | 107.3 |  |  | 0.7 | 108.0 | 96.0 | 108.0 | 94.5 | 93.3 | 76.0 | 96.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Phantomspeaker Mask (278450) | 107.3 |  |  |  | 107.3 | 95.7 | 107.3 | 94.9 | 92.5 | 74.3 | 94.6 | top |  |
| 53 | Helm of the Murkwatch (278417) | 102.4 |  |  |  | 102.4 | 103.5 | 102.4 | 90.1 | 87.5 | 72.1 | 87.8 | top |  |
| 54 | Face of The Five Thunders (227021) | 100.3 |  |  | 2.7 | 103.0 | 92.8 | 103.0 | 92.0 | 89.9 | 76.5 | 91.3 | top |  |
| 56 | Skyfury Helm (20134) | 101.8 |  |  |  | 101.8 | 91.1 | 101.8 | 90.1 | 88.2 | 76.6 | 90.0 | top |  |
| 66 | Coif of The Five Thunders (227002) | 95.1 |  |  | 2.7 | 97.7 | 88.9 | 97.7 | 86.5 | 85.1 | 66.9 | 85.8 | set partner |  |
| 71 | Crown of The Five Thunders (227013) | 92.3 |  |  | 2.7 | 95.0 | 85.0 | 95.0 | 84.1 | 82.2 | 68.3 | 84.0 | set partner |  |
| 80 | Coif of Elements (16667) | 82.8 |  |  | 3.1 | 85.8 | 77.4 | 85.8 | 76.2 | 74.4 | 59.1 | 76.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defias Enforcer's Mask (287019) | 62.5 |  |  |  | 62.5 | 46.4 | 62.5 | 40.2 | 39.8 | 24.7 | 51.3 | unvalued: set not in the sim |  |
| 124 | Wildheart Cowl (16720) | 48.9 |  |  | 4.7 | 53.6 | 49.5 | 53.6 | 49.3 | 48.0 | 35.3 | 51.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Dreadmist Mask (16698) | 45.6 |  |  | 3.1 | 48.6 | 44.2 | 48.6 | 46.1 | 44.1 | 29.2 | 46.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Devout Crown (16693) | 41.0 |  |  | 3.1 | 44.1 | 40.3 | 44.1 | 41.8 | 40.0 | 25.0 | 43.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Magister's Crown (16686) | 39.7 |  |  | 3.1 | 42.8 | 39.9 | 42.8 | 41.0 | 39.2 | 22.5 | 41.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | The Postmaster's Band (13390) | 39.4 |  |  | 2.4 | 41.8 | 39.0 | 41.8 | 39.9 | 38.2 | 23.7 | 41.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 191 | Twilight Cultist Cowl (20408) | 10.6 |  |  |  | 10.6 | 9.3 | 10.6 | 8.6 | 8.6 | 8.3 | 8.3 | unvalued: set not in the sim |  |
| 192 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (44 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 48.8 |  |  |  | 48.8 | 22.0 | 48.8 | 50.2 | 33.5 | 46.2 | 109.6 | top, guide |  |
| 2 | Oath of Elune (278538) | 56.2 |  |  |  | 56.2 | 34.4 | 56.2 | 58.3 | 43.8 | 50.6 | 98.0 | top | yes |
| 3 | Evil Eye Pendant (18381) | 55.3 |  |  |  | 55.3 | 27.5 | 55.3 | 50.5 | 33.9 | 42.6 | 95.2 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 58.9 |  |  |  | 58.9 | 35.4 | 58.9 | 52.5 | 46.7 | 45.9 | 88.2 | top, guide |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1773) | 31.5 |  |  |  | 31.5 | 13.4 | 31.5 | 33.1 | 27.0 | 33.3 | 80.9 | top |  |
| 5 | Prismatic Pendant of the Monkey (12048, suffix 612) | 37.9 |  |  |  | 37.9 | 22.7 | 37.9 | 33.7 | 30.0 | 28.3 | 53.5 | top |  |
| 6 | Jungle Necklace of Eluding (12046, suffix 1769) | 29.3 |  |  |  | 29.3 | 12.3 | 29.3 | 31.2 | 25.4 | 31.6 | 77.0 | top |  |
| 6 | Jungle Necklace of the Monkey (12046, suffix 609) | 34.3 |  |  |  | 34.3 | 20.5 | 34.3 | 30.5 | 27.1 | 25.6 | 48.6 | top |  |
| 7 | Verek's Collar (11755) | 33.6 |  |  |  | 33.6 | 18.5 | 33.6 | 36.9 | 27.1 | 34.4 | 73.5 | top, guide |  |
| 8 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 27.2 |  |  |  | 27.2 | 11.2 | 27.2 | 29.3 | 23.8 | 29.9 | 73.2 | top |  |
| 9 | Swamp Pendant of Eluding (12045, suffix 1767) | 27.2 |  |  |  | 27.2 | 11.2 | 27.2 | 29.3 | 23.8 | 29.9 | 73.2 | top |  |
| 10 | Arctic Pendant of Eluding (12044, suffix 1764) | 25.0 |  |  |  | 25.0 | 10.1 | 25.0 | 27.4 | 22.2 | 28.2 | 69.4 | top |  |
| 11 | Scout's Medallion (19534) | 46.6 |  |  |  | 46.6 | 27.0 | 46.6 | 41.2 | 36.5 | 35.1 | 68.8 | top |  |
| 12 | Locket of Forbidden Love (279498) | 55.3 |  |  |  | 55.3 | 34.0 | 55.3 | 35.2 | 33.0 | 21.3 | 67.9 | top, current |  |
| 13 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 14 | Vermilion Necklace of Eluding (12027, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 14 | Vermilion Necklace of the Monkey (12027, suffix 611) | 35.7 |  |  |  | 35.7 | 21.6 | 35.7 | 31.8 | 28.3 | 26.6 | 49.7 | top |  |
| 15 | Obsidian Pendant of Eluding (12035, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 16 | Granite Necklace of Eluding (12036, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 16 | Granite Necklace of the Monkey (12036, suffix 611) | 35.7 |  |  |  | 35.7 | 21.6 | 35.7 | 31.8 | 28.3 | 26.6 | 49.7 | top |  |
| 17 | Medallion of Grand Marshal Morris (13091) | 42.2 |  |  |  | 42.2 | 23.7 | 42.2 | 40.8 | 22.0 | 31.1 | 62.5 | top |  |
| 18 | Vanadium Talisman of Eluding (12024, suffix 1757) | 20.6 |  |  |  | 20.6 | 8.0 | 20.6 | 23.6 | 18.9 | 24.8 | 61.8 | top |  |
| 19 | Selenium Chain of Eluding (12025, suffix 1757) | 20.6 |  |  |  | 20.6 | 8.0 | 20.6 | 23.6 | 18.9 | 24.8 | 61.8 | top |  |
| 20 | Marble Necklace of Eluding (12034, suffix 1757) | 20.6 |  |  |  | 20.6 | 8.0 | 20.6 | 23.6 | 18.9 | 24.8 | 61.8 | top |  |
| 21 | Skywarden Pendant (278298) | 40.3 |  |  |  | 40.3 | 36.0 | 40.3 | 35.9 | 32.0 | 31.3 | 60.4 | top |  |
| 22 | Hunter's Trophy (278980) | 41.4 |  |  |  | 41.4 | 43.5 | 41.4 | 36.9 | 32.8 | 30.9 | 58.5 | top |  |
| 23 | Great Bear's Mark (278323) | 51.5 |  |  |  | 51.5 | 31.3 | 51.5 | 33.5 | 24.4 | 16.7 | 57.4 | top |  |
| 24 | Scout's Medallion (19535) | 37.3 |  |  |  | 37.3 | 21.6 | 37.3 | 33.0 | 29.2 | 28.0 | 55.0 | top |  |
| 25 | Sunprism Pendant (20649) | 35.9 |  |  |  | 35.9 | 20.5 | 35.9 | 31.7 | 28.0 | 27.1 | 53.9 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 40.2 |  |  |  | 40.2 | 27.4 | 40.2 | 36.6 | 33.2 | 30.7 | 50.5 | top |  |
| 27 | Woven Ivy Necklace (19159) | 35.7 |  |  |  | 35.7 | 22.9 | 35.7 | 32.1 | 28.9 | 27.3 | 48.4 | top |  |
| 28 | Onyxia Tooth Pendant (18404) | 33.7 |  |  |  | 33.7 | 35.4 | 33.7 | 30.9 | 28.2 | 26.5 | 43.7 | top |  |
| 29 | Mark of Captivity (287024) | 34.1 |  |  |  | 34.1 | 22.6 | 34.1 | 32.6 | 22.5 | 25.2 | 42.5 | top |  |
| 31 | Horn of Ve'han (275736) | 30.2 |  |  |  | 30.2 | 34.0 | 30.2 | 28.8 | 18.8 | 21.8 | 38.8 | top |  |
| 34 | Gorget of Remorse (278475) | 35.1 |  |  |  | 35.1 | 28.8 | 35.1 | 15.9 | 16.2 | 2.9 | 30.0 | top |  |
| 35 | Shockseed Amulet (278546) | 33.0 |  |  |  | 33.0 | 29.1 | 33.0 | 30.8 | 29.8 | 24.6 | 29.3 | top |  |
| 36 | Eskhandar's Collar (18205) | 27.8 |  |  | 2.7 | 30.5 | 27.1 | 30.5 | 29.1 | 27.9 | 24.8 | 28.0 | top |  |
| 37 | Whisperchain Amulet (278453) | 29.4 |  |  |  | 29.4 | 25.9 | 29.4 | 28.9 | 27.1 | 23.8 | 27.1 | top |  |
| 38 | Drake Tooth Necklace (21531) | 26.8 |  |  |  | 26.8 | 26.4 | 26.8 | 24.6 | 26.2 | 16.1 | 29.2 | top |  |
| 39 | Riptide Pendant (278933) | 27.5 |  |  |  | 27.5 | 25.2 | 27.5 | 26.5 | 25.5 | 23.4 | 26.4 | top |  |
| 40 | Everstaring Abomination Eye (284097) | 18.3 |  |  |  | 18.3 | 26.1 | 18.3 | 17.1 | 15.9 | 12.6 | 15.9 | top |  |
| 41 | Star of Mystaria (12103) | 12.4 |  |  |  | 12.4 | 25.9 | 12.4 | 12.1 | 11.3 | 6.2 | 12.4 | top |  |
| 42 | Nacreous Shell Necklace (22403) | 15.4 |  |  |  | 15.4 | 25.4 | 15.4 | 15.1 | 14.2 | 8.7 | 14.7 | top |  |
| 81 | Lei of Lilies (1315) | 14.4 |  |  |  | 14.4 | 11.7 | 14.4 | 13.5 | 12.7 | 9.9 | 13.7 | unvalued: unmodelled use |  |

## shoulder (47 of 1645 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 135.3 |  |  |  | 135.3 | 95.6 | 135.3 | 116.1 | 108.1 | 105.2 | 165.7 | top, guide | yes |
| 2 | Mantle of the Greatstag (278212) | 122.0 |  |  |  | 122.0 | 81.8 | 122.0 | 110.9 | 86.0 | 92.3 | 153.7 | top |  |
| 3 | Skullforged Pauldrons (278925) | 128.0 |  |  |  | 128.0 | 94.2 | 128.0 | 110.3 | 103.3 | 91.0 | 151.4 | top |  |
| 4 | Defiler's Chain Pauldrons (20158) | 127.1 |  |  | 4.6 | 131.7 | 98.4 | 131.7 | 114.7 | 107.6 | 95.1 | 150.9 | top, guide |  |
| 5 | Darkspear Pauldrons (272105) | 107.7 |  |  |  | 107.7 | 71.4 | 107.7 | 93.8 | 85.8 | 83.7 | 144.1 | top |  |
| 6 | Spaulders of the King's Hunt (278410) | 123.9 |  |  |  | 123.9 | 104.9 | 123.9 | 106.7 | 100.2 | 89.1 | 141.1 | top |  |
| 7 | Stratholme Militia Shoulderguard (18742) | 107.3 |  |  |  | 107.3 | 75.0 | 107.3 | 91.6 | 85.1 | 80.3 | 132.2 | top |  |
| 8 | Defiler's Leather Shoulders (20194) | 111.4 |  |  | 4.6 | 116.0 | 85.8 | 116.0 | 100.6 | 94.6 | 90.3 | 132.1 | top |  |
| 9 | Bone Golem Shoulders (18686) | 104.2 |  |  |  | 104.2 | 75.4 | 104.2 | 89.4 | 83.5 | 75.6 | 124.6 | top, guide |  |
| 10 | Defiler's Mail Pauldrons (20203) | 109.7 |  |  | 4.6 | 114.3 | 92.5 | 114.3 | 100.6 | 95.9 | 82.9 | 118.9 | top |  |
| 11 | Premier General's Linked Spaulders (272545) | 104.2 |  |  | 14.3 | 118.5 | 104.1 | 118.5 | 105.6 | 102.9 | 91.3 | 101.8 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 12 | Premier General's Mail Spaulders (273343) | 104.0 |  |  | 14.3 | 118.3 | 103.0 | 118.3 | 105.4 | 102.4 | 88.0 | 101.0 | top |  |
| 13 | Wyrmtongue Shoulders (13358) | 86.2 |  |  |  | 86.2 | 55.1 | 86.2 | 74.3 | 67.5 | 66.0 | 116.7 | top |  |
| 14 | Shadowcraft Spaulders (16708) | 81.8 |  |  | 2.9 | 84.6 | 57.4 | 84.6 | 73.3 | 66.8 | 65.5 | 114.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Defiler's Lizardhide Shoulders (20175) | 102.5 |  |  | 3.7 | 106.2 | 83.2 | 106.2 | 93.1 | 88.3 | 78.1 | 113.9 | top |  |
| 16 | Premier General's Ringmail Spaulders (273351) | 99.6 |  |  | 14.3 | 113.9 | 99.5 | 113.9 | 101.3 | 98.5 | 84.0 | 98.2 | top |  |
| 17 | Masterwork Pauldrons of Agility (10274, suffix 363) | 88.3 |  |  |  | 88.3 | 59.9 | 88.3 | 73.9 | 68.7 | 68.8 | 113.5 | top |  |
| 17 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 91.2 |  |  |  | 91.2 | 66.4 | 91.2 | 77.6 | 72.9 | 69.4 | 101.9 | top |  |
| 18 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 88.3 |  |  |  | 88.3 | 59.9 | 88.3 | 73.9 | 68.7 | 68.8 | 113.5 | top |  |
| 19 | Doomwarden Spaulders (278987) | 106.4 |  |  |  | 106.4 | 72.4 | 106.4 | 78.8 | 62.0 | 54.1 | 113.1 | top |  |
| 20 | Spaulders of Lost Paths (278421) | 91.6 |  |  |  | 91.6 | 75.8 | 91.6 | 79.1 | 74.1 | 69.5 | 112.9 | top |  |
| 21 | Mercurial Pauldrons of Agility (10163, suffix 363) | 87.6 |  |  |  | 87.6 | 59.3 | 87.6 | 73.4 | 68.1 | 68.3 | 112.9 | top |  |
| 22 | Magnificent Shoulders of Agility (15677, suffix 363) | 86.9 |  |  |  | 86.9 | 58.7 | 86.9 | 72.9 | 67.6 | 67.8 | 112.4 | top |  |
| 23 | Spiritcaller Spaulders (280956) | 109.2 |  |  | 3.0 | 112.2 | 93.4 | 112.2 | 81.6 | 82.4 | 59.8 | 97.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 24 | Spaulders of the Unseen (13116) | 80.7 |  |  |  | 80.7 | 51.9 | 80.7 | 69.6 | 63.3 | 60.6 | 110.9 | top |  |
| 26 | Demondash Spaulders (18320) | 96.7 |  |  |  | 96.7 | 71.9 | 96.7 | 82.9 | 78.1 | 74.6 | 107.5 | top |  |
| 29 | Golem Fitted Pauldrons (22212) | 96.2 |  |  |  | 96.2 | 71.6 | 96.2 | 82.9 | 77.9 | 70.5 | 105.1 | top |  |
| 30 | Spiritcaller Mantle (280962) | 103.2 |  |  | 1.1 | 104.3 | 93.6 | 104.3 | 91.6 | 90.6 | 75.9 | 91.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Beaststalker's Mantle (16679) | 95.1 |  |  | 2.9 | 97.9 | 75.5 | 97.9 | 84.8 | 80.4 | 72.2 | 103.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Spiritcaller Spaulders (273934) | 95.3 |  |  | 3.0 | 98.3 | 81.6 | 98.3 | 71.0 | 71.7 | 51.8 | 85.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 39 | Spiritcaller Epaulets (280944) | 94.4 |  |  | 0.7 | 95.0 | 84.4 | 95.0 | 82.5 | 81.7 | 66.9 | 83.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 44 | Gravesilk Mantle (278942) | 93.3 |  |  |  | 93.3 | 80.8 | 93.3 | 81.5 | 79.1 | 65.1 | 79.4 | top |  |
| 49 | Spiritcaller Mantle (276540) | 89.9 |  |  | 1.1 | 91.0 | 81.6 | 91.0 | 79.9 | 79.0 | 66.6 | 79.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 50 | Pauldrons of the Hollow God (278431) | 82.1 |  |  |  | 82.1 | 91.0 | 82.1 | 71.6 | 70.1 | 55.8 | 70.5 | top |  |
| 56 | Stormshroud Shoulders (15058) | 57.3 |  |  | 0.6 | 57.9 | 43.3 | 57.9 | 56.6 | 51.8 | 53.5 | 85.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 58 | Spaulders of The Five Thunders (227019) | 82.1 |  |  | 2.7 | 84.8 | 68.9 | 84.8 | 58.8 | 59.0 | 40.5 | 71.7 | set partner |  |
| 63 | Spiritcaller Epaulets (273938) | 82.0 |  |  | 0.7 | 82.7 | 73.4 | 82.7 | 71.8 | 71.0 | 58.1 | 72.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 66 | Pauldrons of The Five Thunders (227003) | 73.7 |  |  | 2.7 | 76.3 | 79.4 | 76.3 | 66.5 | 65.2 | 55.4 | 64.7 | top |  |
| 71 | Pauldrons of Elements (16669) | 73.4 |  |  | 3.1 | 76.5 | 67.4 | 76.5 | 66.6 | 65.3 | 52.4 | 65.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Mantle of The Five Thunders (227011) | 71.9 |  |  | 2.7 | 74.6 | 65.9 | 74.6 | 64.9 | 63.5 | 52.8 | 64.3 | set partner |  |
| 75 | Savage Gladiator Shoulders (277117) | 69.2 |  |  | 3.8 | 72.9 | 74.6 | 72.9 | 63.1 | 61.7 | 56.8 | 60.5 | set partner |  |
| 124 | Wildheart Spaulders (16718) | 42.6 |  |  | 4.7 | 47.3 | 43.1 | 47.3 | 43.3 | 42.0 | 30.6 | 43.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Defias Enforcer's Shoulderpads (276741) | 45.9 |  |  |  | 45.9 | 39.8 | 45.9 | 40.7 | 39.6 | 35.7 | 38.8 | unvalued: set not in the sim |  |
| 136 | Dreadmist Mantle (16701) | 39.0 |  |  | 3.1 | 42.0 | 37.2 | 42.0 | 39.3 | 37.6 | 26.8 | 38.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Magister's Mantle (16689) | 29.3 |  |  | 3.1 | 32.3 | 30.4 | 32.3 | 30.7 | 29.6 | 17.5 | 31.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Devout Mantle (16695) | 25.1 |  |  | 3.1 | 28.2 | 27.0 | 28.2 | 26.8 | 25.9 | 14.7 | 28.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Twilight Cultist Mantle (20406) | 9.8 |  |  |  | 9.8 | 8.5 | 9.8 | 7.9 | 7.9 | 7.6 | 7.7 | unvalued: set not in the sim |  |

## back (43 of 1467 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 68.2 |  |  |  | 68.2 | 37.7 | 68.2 | 65.0 | 56.2 | 60.8 | 127.0 | top, guide | yes |
| 2 | Phantom Commander Cloak (278259) | 60.4 |  |  |  | 60.4 | 34.3 | 60.4 | 52.1 | 46.2 | 47.6 | 96.2 | top |  |
| 3 | Omenfur Pelt (278962) | 61.5 |  |  |  | 61.5 | 52.8 | 61.5 | 53.7 | 48.2 | 46.7 | 86.8 | top |  |
| 4 | Shadow Prowler's Cloak (22269) | 54.9 |  |  |  | 54.9 | 33.6 | 54.9 | 47.9 | 43.0 | 41.7 | 77.4 | top |  |
| 5 | Shroud of Bygone Thrones (278514) | 56.9 |  |  |  | 56.9 | 41.0 | 56.9 | 51.5 | 47.3 | 40.1 | 72.2 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 63.2 |  |  |  | 63.2 | 35.9 | 63.2 | 34.1 | 22.8 | 12.7 | 71.6 | top, current |  |
| 7 | Blisterbane Wrap (12552) | 44.2 |  |  |  | 44.2 | 26.2 | 44.2 | 38.8 | 34.4 | 34.6 | 66.9 | top |  |
| 8 | Cape of the Black Baron (13340) | 43.5 |  |  |  | 43.5 | 26.4 | 43.5 | 37.7 | 33.9 | 34.8 | 66.5 | top |  |
| 9 | Dark Phantom Cape (13122) | 39.3 |  |  |  | 39.3 | 22.3 | 39.3 | 33.8 | 30.0 | 30.8 | 63.2 | top |  |
| 10 | Master's Cloak of Agility (10249, suffix 267) | 39.2 |  |  |  | 39.2 | 21.9 | 39.2 | 33.6 | 29.8 | 30.6 | 62.3 | top |  |
| 10 | Master's Cloak of the Monkey (10249, suffix 611) | 42.3 |  |  |  | 42.3 | 27.4 | 42.3 | 37.1 | 33.6 | 31.7 | 54.9 | top |  |
| 11 | Adventurer's Cape of Agility (10258, suffix 267) | 39.2 |  |  |  | 39.2 | 21.9 | 39.2 | 33.6 | 29.8 | 30.6 | 62.3 | top |  |
| 12 | Masterwork Cape of Agility (10267, suffix 267) | 39.2 |  |  |  | 39.2 | 21.9 | 39.2 | 33.6 | 29.8 | 30.6 | 62.3 | top |  |
| 12 | Masterwork Cape of the Monkey (10267, suffix 611) | 42.3 |  |  |  | 42.3 | 27.4 | 42.3 | 37.1 | 33.6 | 31.7 | 54.9 | top |  |
| 13 | Supreme Cape of Agility (15437, suffix 267) | 39.2 |  |  |  | 39.2 | 21.9 | 39.2 | 33.6 | 29.8 | 30.6 | 62.3 | top |  |
| 13 | Supreme Cape of the Monkey (15437, suffix 611) | 42.3 |  |  |  | 42.3 | 27.4 | 42.3 | 37.1 | 33.6 | 31.7 | 54.9 | top |  |
| 14 | Mighty Cloak of Agility (10148, suffix 267) | 39.0 |  |  |  | 39.0 | 21.8 | 39.0 | 33.4 | 29.6 | 30.5 | 62.2 | top |  |
| 15 | Mercurial Cloak of Agility (10159, suffix 267) | 39.0 |  |  |  | 39.0 | 21.8 | 39.0 | 33.4 | 29.6 | 30.5 | 62.2 | top |  |
| 16 | Triumphant Cloak of Agility (15681, suffix 267) | 39.0 |  |  |  | 39.0 | 21.8 | 39.0 | 33.4 | 29.6 | 30.5 | 62.2 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 55.3 |  |  |  | 55.3 | 40.4 | 55.3 | 48.6 | 45.3 | 42.2 | 62.1 | top, guide |  |
| 18 | Blackveil Cape (11626) | 39.1 |  |  |  | 39.1 | 23.4 | 39.1 | 33.9 | 30.4 | 31.3 | 61.5 | top |  |
| 19 | Redoubt Cloak (18495) | 51.2 |  |  |  | 51.2 | 34.1 | 51.2 | 47.8 | 33.7 | 37.3 | 61.4 | top, guide |  |
| 21 | Eternal Cloak of Agility (14331, suffix 212) | 36.8 |  |  |  | 36.8 | 20.7 | 36.8 | 31.6 | 28.0 | 28.8 | 58.4 | top |  |
| 27 | Predator's Shroud (287044) | 48.2 |  |  |  | 48.2 | 33.2 | 48.2 | 42.8 | 39.2 | 36.2 | 58.1 | top |  |
| 28 | Regent's Veil (278550) | 53.6 |  |  |  | 53.6 | 51.3 | 53.6 | 49.6 | 40.4 | 39.5 | 55.9 | top |  |
| 29 | Cloak of Warding (18413) | 52.2 |  |  |  | 52.2 | 39.6 | 52.2 | 44.9 | 35.9 | 40.2 | 55.4 | top |  |
| 31 | The Emperor's New Cape (11930) | 47.0 |  |  |  | 47.0 | 32.3 | 47.0 | 41.7 | 38.2 | 34.5 | 54.7 | top, guide |  |
| 32 | Cloak of the Unerring (278412) | 46.9 |  |  |  | 46.9 | 46.6 | 46.9 | 42.0 | 39.1 | 37.0 | 54.5 | top |  |
| 40 | Premier Sergeant's Cloak (272578) | 41.7 |  |  |  | 41.7 | 30.5 | 41.7 | 37.7 | 34.8 | 29.6 | 53.7 | top |  |
| 41 | Premier Sergeant's Cloak (272698) | 41.7 |  |  |  | 41.7 | 30.5 | 41.7 | 37.7 | 34.8 | 29.6 | 53.7 | top |  |
| 51 | Stalwart Cloak (272415) | 40.8 |  |  |  | 40.8 | 45.4 | 40.8 | 35.3 | 34.0 | 29.9 | 32.9 | top |  |
| 52 | Deathguard's Cloak (20068) | 40.4 |  |  |  | 40.4 | 30.8 | 40.4 | 36.1 | 33.8 | 31.3 | 44.1 | top |  |
| 53 | Eskhandar's Pelt (18204) | 32.4 |  |  | 2.7 | 35.1 | 42.9 | 35.1 | 32.3 | 31.3 | 28.4 | 31.2 | top |  |
| 55 | Bloodmoon Cloak (12967) | 41.1 |  |  |  | 41.1 | 30.0 | 41.1 | 37.8 | 30.9 | 29.6 | 42.2 | top |  |
| 57 | Astral Veil (278539) | 32.1 |  |  |  | 32.1 | 41.6 | 32.1 | 30.0 | 28.7 | 21.3 | 29.1 | top |  |
| 59 | Premier Sergeant's Cape (272589) | 40.9 |  |  |  | 40.9 | 33.5 | 40.9 | 35.7 | 34.2 | 29.7 | 33.1 | top |  |
| 60 | Premier Sergeant's Cape (272699) | 40.9 |  |  |  | 40.9 | 33.5 | 40.9 | 35.7 | 34.2 | 29.7 | 33.1 | top |  |
| 63 | Stoneshield Cloak (12551) | 40.4 |  |  |  | 40.4 | 34.4 | 40.4 | 33.6 | 33.1 | 30.6 | 32.0 | top |  |
| 64 | Drape of the Black Thorn (278215) | 40.0 |  |  |  | 40.0 | 35.0 | 40.0 | 36.8 | 35.5 | 31.6 | 35.2 | top |  |
| 67 | Phantasmal Cloak (18689) | 39.0 |  |  |  | 39.0 | 33.5 | 39.0 | 34.2 | 33.2 | 30.3 | 32.8 | top |  |
| 68 | Cloak of Wild Majesty (280205) | 37.8 |  |  |  | 37.8 | 27.4 | 37.8 | 35.2 | 35.4 | 20.8 | 38.7 | top |  |
| 70 | Decayer's Drape (278270) | 29.3 |  |  |  | 29.3 | 37.4 | 29.3 | 25.3 | 25.2 | 20.0 | 24.0 | top |  |
| 75 | Cloak of the Tidemistress (276737) | 34.5 |  |  |  | 34.5 | 34.2 | 34.5 | 30.0 | 28.9 | 25.1 | 27.9 | top |  |

## chest (50 of 2531 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 180.4 |  |  |  | 180.4 | 135.9 | 180.4 | 156.7 | 147.4 | 133.1 | 206.1 | top, current | yes |
| 2 | Warhide Vest (278973) | 175.7 |  |  |  | 175.7 | 129.1 | 175.7 | 151.5 | 141.8 | 126.3 | 204.5 | top |  |
| 3 | Dreambound Husk (278429) | 144.7 |  |  |  | 144.7 | 101.0 | 144.7 | 131.2 | 104.3 | 113.0 | 181.4 | top |  |
| 4 | Scarletfang Vest (278935) | 126.6 |  |  |  | 126.6 | 95.9 | 126.6 | 91.2 | 83.1 | 74.2 | 179.3 | top |  |
| 5 | Wildfang Chainmail (278544) | 153.1 |  |  |  | 153.1 | 126.4 | 153.1 | 131.7 | 123.9 | 109.1 | 173.8 | top |  |
| 6 | Dawn Armor (252483) | 119.2 |  |  |  | 119.2 | 86.7 | 119.2 | 102.4 | 92.9 | 94.3 | 173.5 | top |  |
| 7 | Tunic of the Restless (278449) | 132.1 |  |  |  | 132.1 | 102.9 | 132.1 | 115.2 | 105.0 | 101.3 | 171.0 | top |  |
| 8 | Onyxia Scale Breastplate (15141) | 163.9 |  |  |  | 163.9 | 133.0 | 163.9 | 141.0 | 135.6 | 123.7 | 169.4 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 129.2 |  |  |  | 129.2 | 99.4 | 129.2 | 112.7 | 103.5 | 100.2 | 166.0 | top |  |
| 10 | Beaststalker's Tunic (16674) | 137.9 |  |  | 2.9 | 140.8 | 106.0 | 140.8 | 121.7 | 114.7 | 104.5 | 160.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Premier Warlord's Mail Armor (273340) | 142.4 |  |  | 14.3 | 156.7 | 137.4 | 156.7 | 139.4 | 135.7 | 117.5 | 134.3 | top |  |
| 12 | Masterwork Breastplate of Agility (10266, suffix 371) | 121.5 |  |  |  | 121.5 | 82.4 | 121.5 | 101.8 | 94.5 | 94.7 | 156.4 | top |  |
| 12 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 126.3 |  |  |  | 126.3 | 92.1 | 126.3 | 107.6 | 101.1 | 95.9 | 140.3 | top |  |
| 13 | Triumphant Chestpiece of Agility (15680, suffix 371) | 121.5 |  |  |  | 121.5 | 82.4 | 121.5 | 101.8 | 94.5 | 94.7 | 156.4 | top |  |
| 13 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 126.3 |  |  |  | 126.3 | 92.1 | 126.3 | 107.6 | 101.1 | 95.9 | 140.3 | top |  |
| 14 | Premier Warlord's Linked Armor (272542) | 141.9 |  |  | 14.3 | 156.3 | 137.0 | 156.3 | 138.7 | 135.2 | 119.5 | 134.3 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 15 | Mercurial Breastplate of Agility (10157, suffix 371) | 120.6 |  |  |  | 120.6 | 81.7 | 120.6 | 101.1 | 93.8 | 94.1 | 155.7 | top |  |
| 15 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 125.5 |  |  |  | 125.5 | 91.4 | 125.5 | 106.9 | 100.4 | 95.3 | 139.6 | top |  |
| 16 | Chain of the Dark Elder (278314) | 136.5 |  |  |  | 136.5 | 108.7 | 136.5 | 117.8 | 112.6 | 104.8 | 155.3 | top |  |
| 17 | Premier Warlord's Ringmail Armor (273348) | 140.2 |  |  | 14.3 | 154.6 | 135.1 | 154.6 | 137.2 | 133.5 | 115.3 | 132.2 | top |  |
| 18 | Ogre Forged Hauberk (18530) | 136.1 |  |  |  | 136.1 | 103.3 | 136.1 | 117.5 | 111.0 | 103.7 | 154.3 | top, guide |  |
| 19 | Magnificent Breastplate of Agility (15669, suffix 370) | 116.8 |  |  |  | 116.8 | 79.1 | 116.8 | 97.9 | 90.8 | 91.1 | 150.6 | top |  |
| 20 | Impenetrable Breastplate of Agility (15660, suffix 370) | 115.9 |  |  |  | 115.9 | 78.4 | 115.9 | 97.2 | 90.2 | 90.4 | 149.9 | top |  |
| 21 | Ghansurok Hide Tunic (275708) | 110.5 |  |  |  | 110.5 | 75.8 | 110.5 | 94.8 | 89.1 | 85.1 | 146.2 | top |  |
| 22 | Savage Gladiator Chain (11726) | 134.6 |  |  | 3.8 | 138.4 | 110.4 | 138.4 | 120.4 | 115.2 | 110.1 | 145.0 | top, guide |  |
| 23 | Atal'ai Breastplate of Agility (10784, suffix 368) | 112.6 |  |  |  | 112.6 | 77.8 | 112.6 | 94.9 | 88.4 | 88.6 | 143.9 | top |  |
| 24 | Spiritcaller Armor (280955) | 139.3 |  |  | 3.0 | 142.3 | 128.8 | 142.3 | 125.2 | 124.1 | 106.4 | 125.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Shadowcraft Tunic (16721) | 104.6 |  |  | 2.9 | 107.5 | 80.9 | 107.5 | 93.1 | 85.4 | 82.9 | 142.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Furbolg Rib Protector (280084) | 121.4 |  |  |  | 121.4 | 105.1 | 121.4 | 103.1 | 96.7 | 92.6 | 138.3 | top, guide |  |
| 29 | Spiritcaller Embrace (280961) | 135.7 |  |  | 1.1 | 136.8 | 122.5 | 136.8 | 119.7 | 118.4 | 100.0 | 120.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 33 | Scales of the Devourer (282027) | 127.6 |  |  |  | 127.6 | 99.6 | 127.6 | 109.9 | 104.7 | 99.9 | 133.7 | top |  |
| 41 | Bloodmail Hauberk (14611) | 103.1 |  |  | 6.1 | 109.3 | 89.9 | 109.3 | 101.2 | 95.7 | 89.0 | 130.8 | set partner |  |
| 44 | Spiritcaller Breastplate (280950) | 127.6 |  |  | 0.7 | 128.3 | 113.8 | 128.3 | 111.3 | 110.0 | 90.0 | 112.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Ritualforged Breastplate (280210) | 126.6 |  |  |  | 126.6 | 123.8 | 126.6 | 110.4 | 108.1 | 94.4 | 107.8 | top |  |
| 55 | Defias Enforcer's Chest (287020) | 94.6 |  |  |  | 94.6 | 64.3 | 94.6 | 82.1 | 75.5 | 74.0 | 123.1 | unvalued: set not in the sim |  |
| 61 | Breastplate of the Drowned Moon (278931) | 117.3 |  |  |  | 117.3 | 106.2 | 117.3 | 103.0 | 101.1 | 85.0 | 101.9 | top |  |
| 62 | Chain of The Five Thunders (227024) | 113.7 |  |  | 2.7 | 116.3 | 104.7 | 116.3 | 102.9 | 100.8 | 87.1 | 101.4 | top |  |
| 69 | Blightbark Hauberk (278251) | 106.1 |  |  |  | 106.1 | 112.5 | 106.1 | 91.9 | 90.0 | 77.2 | 90.4 | top |  |
| 73 | Tunic of The Five Thunders (227016) | 104.6 |  |  | 2.7 | 107.2 | 95.6 | 107.2 | 93.9 | 92.1 | 78.2 | 93.3 | set partner |  |
| 74 | Vest of The Five Thunders (227004) | 103.4 |  |  | 2.7 | 106.1 | 95.0 | 106.1 | 91.8 | 90.7 | 70.4 | 91.3 | set partner |  |
| 81 | Vest of Elements (16666) | 96.5 |  |  | 3.1 | 99.6 | 88.9 | 99.6 | 86.6 | 85.1 | 69.5 | 84.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Stormshroud Armor (15056) | 54.1 |  |  | 0.6 | 54.7 | 43.2 | 54.7 | 53.4 | 49.5 | 53.8 | 84.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Dragonscale Breastplate (8367) | 75.8 |  |  |  | 75.8 | 67.7 | 75.8 | 64.9 | 65.3 | 59.2 | 65.2 | unvalued: unmodelled use |  |
| 115 | Cadaverous Armor (14637) | 59.0 |  |  | 1.1 | 60.1 | 49.9 | 60.1 | 55.4 | 52.7 | 52.3 | 68.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 131 | Wildheart Vest (16706) | 56.5 |  |  | 4.7 | 61.2 | 55.1 | 61.2 | 55.4 | 53.8 | 40.0 | 56.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Dreadmist Robe (16700) | 53.3 |  |  | 3.1 | 56.4 | 49.3 | 56.4 | 51.6 | 49.7 | 32.5 | 51.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | The Postmaster's Tunic (13388) | 45.6 |  |  | 2.4 | 48.0 | 43.7 | 48.0 | 45.1 | 43.3 | 30.2 | 45.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 177 | Devout Robe (16690) | 44.0 |  |  | 3.1 | 47.1 | 42.9 | 47.1 | 44.2 | 42.5 | 27.4 | 45.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Magister's Robes (16688) | 41.2 |  |  | 3.1 | 44.3 | 41.5 | 44.3 | 42.0 | 40.4 | 24.6 | 43.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 244 | Twilight Cultist Robe (20407) | 13.0 |  |  |  | 13.0 | 11.3 | 13.0 | 10.5 | 10.5 | 10.1 | 10.2 | unvalued: set not in the sim |  |

## wrist (44 of 1503 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 96.9 |  |  |  | 96.9 | 80.2 | 96.9 | 84.0 | 77.8 | 69.9 | 118.9 | top, current | yes |
| 2 | Forest Stalker's Bracers (19587) | 71.0 |  |  |  | 71.0 | 46.3 | 71.0 | 61.9 | 56.4 | 55.7 | 97.7 | top |  |
| 3 | Nightwarden Bindings (278977) | 71.1 |  |  |  | 71.1 | 62.7 | 71.1 | 61.6 | 55.8 | 54.2 | 96.5 | top |  |
| 4 | Sky-Shorn Bracers (278473) | 77.9 |  |  |  | 77.9 | 56.4 | 77.9 | 67.2 | 62.6 | 55.3 | 95.6 | top |  |
| 5 | Beaststalker's Bindings (16681) | 68.7 |  |  | 2.9 | 71.6 | 49.5 | 71.6 | 61.6 | 57.1 | 55.4 | 88.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Bands of the Abyss (278435) | 66.0 |  |  |  | 66.0 | 43.1 | 66.0 | 57.3 | 52.2 | 51.0 | 88.7 | top |  |
| 7 | Forest Stalker's Bracers (19589) | 62.6 |  |  |  | 62.6 | 40.6 | 62.6 | 54.6 | 49.7 | 49.1 | 86.6 | top |  |
| 8 | Stillwind's Bindings (278502) | 64.3 |  |  |  | 64.3 | 54.0 | 64.3 | 55.7 | 50.9 | 48.7 | 82.8 | top |  |
| 9 | Destructive Bindings (278948) | 65.8 |  |  |  | 65.8 | 54.2 | 65.8 | 58.1 | 56.1 | 47.0 | 82.4 | top |  |
| 10 | Shadowcraft Bracers (16710) | 54.3 |  |  | 2.9 | 57.2 | 37.1 | 57.2 | 49.9 | 45.4 | 44.4 | 77.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Blackmaw Bindings (287030) | 59.5 |  |  |  | 59.5 | 41.3 | 59.5 | 50.6 | 47.0 | 47.1 | 77.5 | top |  |
| 12 | Satyrhide Armbands (270125) | 58.5 |  |  |  | 58.5 | 40.5 | 58.5 | 50.0 | 46.3 | 42.3 | 77.1 | top |  |
| 13 | Pyremail Wristguards of Agility (11765, suffix 267) | 57.5 |  |  |  | 57.5 | 38.0 | 57.5 | 48.4 | 44.6 | 44.9 | 76.7 | top |  |
| 13 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 60.6 |  |  |  | 60.6 | 43.4 | 60.6 | 51.9 | 48.5 | 45.9 | 69.3 | top |  |
| 14 | Masterwork Bracers of Agility (10265, suffix 267) | 57.0 |  |  |  | 57.0 | 37.5 | 57.0 | 48.0 | 44.2 | 44.5 | 76.3 | top |  |
| 14 | Masterwork Bracers of the Monkey (10265, suffix 611) | 60.1 |  |  |  | 60.1 | 43.0 | 60.1 | 51.5 | 48.1 | 45.6 | 68.9 | top |  |
| 15 | Triumphant Bracers of Agility (15679, suffix 267) | 56.7 |  |  |  | 56.7 | 37.3 | 56.7 | 47.7 | 43.9 | 44.2 | 76.1 | top |  |
| 15 | Triumphant Bracers of the Monkey (15679, suffix 611) | 59.8 |  |  |  | 59.8 | 42.7 | 59.8 | 51.2 | 47.8 | 45.3 | 68.6 | top |  |
| 16 | Mercurial Bracers of Agility (10156, suffix 267) | 56.3 |  |  |  | 56.3 | 37.0 | 56.3 | 47.4 | 43.6 | 44.0 | 75.8 | top |  |
| 17 | Magnificent Bracers of Agility (15668, suffix 267) | 55.7 |  |  |  | 55.7 | 36.4 | 55.7 | 46.9 | 43.1 | 43.4 | 75.3 | top |  |
| 18 | Astral Bindings (278300) | 70.5 |  |  |  | 70.5 | 46.8 | 70.5 | 51.0 | 39.7 | 33.1 | 75.0 | top |  |
| 19 | Marksman Bands (18296) | 61.9 |  |  |  | 61.9 | 43.1 | 61.9 | 52.8 | 49.1 | 47.2 | 74.3 | top |  |
| 20 | Deepfury Bracers (13120) | 51.3 |  |  |  | 51.3 | 32.3 | 51.3 | 44.3 | 40.1 | 40.0 | 72.6 | top |  |
| 23 | Premier Legionnaire's Mail Bracers (273339) | 68.6 |  |  |  | 68.6 | 58.6 | 68.6 | 60.8 | 58.5 | 47.8 | 57.9 | top |  |
| 24 | Premier Legionnaire's Linked Bracers (272541) | 68.2 |  |  |  | 68.2 | 58.3 | 68.2 | 60.2 | 58.2 | 49.2 | 57.7 | top |  |
| 25 | Premier Legionnaire's Ringmail Bracers (273347) | 67.4 |  |  |  | 67.4 | 57.4 | 67.4 | 59.7 | 57.4 | 45.7 | 56.9 | top |  |
| 27 | Rubicund Armguards (11679) | 62.1 |  |  |  | 62.1 | 46.0 | 62.1 | 53.8 | 50.5 | 45.4 | 67.0 | top, guide |  |
| 35 | Bracers of Unending Watch (278978) | 64.7 |  |  |  | 64.7 | 48.6 | 64.7 | 57.0 | 57.7 | 40.6 | 60.3 | top |  |
| 39 | Vambraces of Echoing Stone (279494) | 63.2 |  |  |  | 63.2 | 57.1 | 63.2 | 56.0 | 54.8 | 48.4 | 54.9 | top |  |
| 42 | Bracers of Natural Order (278458) | 62.1 |  |  |  | 62.1 | 55.5 | 62.1 | 55.1 | 53.8 | 45.3 | 54.3 | top |  |
| 49 | Snowdrift Bindings (278321) | 60.9 |  |  |  | 60.9 | 54.2 | 60.9 | 54.4 | 52.8 | 39.9 | 53.6 | top |  |
| 50 | Bracers of Elsewhere (278943) | 60.4 |  |  |  | 60.4 | 53.1 | 60.4 | 51.8 | 51.2 | 40.8 | 50.0 | top |  |
| 52 | Tranquil Wristguards (279256) | 59.5 |  |  |  | 59.5 | 52.3 | 59.5 | 52.7 | 51.2 | 42.8 | 51.6 | top, guide |  |
| 54 | Stormroot Bindings (278213) | 58.3 |  |  |  | 58.3 | 52.6 | 58.3 | 51.1 | 50.8 | 43.1 | 51.7 | top |  |
| 58 | Slashclaw Bracers (13211) | 51.3 |  |  |  | 51.3 | 50.1 | 51.3 | 43.7 | 41.3 | 39.1 | 56.5 | top, guide |  |
| 62 | Bands of The Five Thunders (227017) | 51.3 |  |  | 2.7 | 54.0 | 48.2 | 54.0 | 48.0 | 46.9 | 39.7 | 47.1 | top |  |
| 73 | Bindings of The Five Thunders (227001) | 48.5 |  |  | 2.7 | 51.1 | 45.6 | 51.1 | 44.5 | 43.9 | 34.1 | 43.5 | set partner |  |
| 78 | Time-Forgotten Bindings (287041) | 44.4 |  |  |  | 44.4 | 48.8 | 44.4 | 38.1 | 37.0 | 32.9 | 36.2 | top |  |
| 82 | Bracers of The Five Thunders (227009) | 44.6 |  |  | 2.7 | 47.3 | 42.1 | 47.3 | 41.6 | 40.7 | 33.5 | 41.6 | set partner |  |
| 88 | Bindings of Elements (16671) | 39.3 |  |  | 3.1 | 42.4 | 41.3 | 42.4 | 37.4 | 36.6 | 30.2 | 37.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dreadmist Bracers (16703) | 25.4 |  |  | 3.1 | 28.4 | 25.3 | 28.4 | 26.9 | 25.7 | 17.8 | 26.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Wildheart Bracers (16714) | 19.9 |  |  | 4.7 | 24.7 | 24.2 | 24.7 | 23.1 | 22.7 | 15.5 | 24.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Magister's Bindings (16683) | 20.8 |  |  | 3.1 | 23.9 | 22.0 | 23.9 | 22.2 | 21.6 | 12.6 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Devout Bracers (16697) | 19.9 |  |  | 3.1 | 23.0 | 20.9 | 23.0 | 21.7 | 20.9 | 15.1 | 22.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (50 of 1774 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 114.3 |  |  |  | 114.3 | 80.1 | 114.3 | 98.6 | 91.4 | 85.6 | 151.0 | top |  |
| 2 | Felclaw Gauntlets (278655) | 121.8 |  |  |  | 121.8 | 87.6 | 121.8 | 105.3 | 98.0 | 87.8 | 145.6 | top |  |
| 3 | Mourning Handguards (279257) | 119.4 |  |  |  | 119.4 | 86.0 | 119.4 | 103.8 | 96.4 | 85.6 | 141.8 | top, guide |  |
| 4 | Raider Gloves (272099) | 104.4 |  |  |  | 104.4 | 67.9 | 104.4 | 91.1 | 82.9 | 80.8 | 141.2 | top |  |
| 5 | Talons of the Iron Raven (279503) | 109.1 |  |  |  | 109.1 | 65.9 | 109.1 | 67.8 | 54.3 | 40.5 | 130.2 | top, current | yes |
| 6 | Gauntlets of Deftness (22410) | 108.5 |  |  |  | 108.5 | 77.6 | 108.5 | 92.6 | 86.5 | 81.1 | 129.1 | top, guide |  |
| 7 | Gloves of Stolen Divinity (280209) | 99.2 |  |  |  | 99.2 | 69.2 | 99.2 | 87.3 | 80.6 | 78.7 | 128.6 | top |  |
| 8 | Quickdraw Gloves (18377) | 84.0 |  |  |  | 84.0 | 55.0 | 84.0 | 79.2 | 61.5 | 65.5 | 124.9 | top |  |
| 9 | Raider Gloves (272100) | 88.6 |  |  |  | 88.6 | 57.7 | 88.6 | 77.3 | 70.3 | 68.8 | 120.1 | top |  |
| 10 | Godhunter Grips (278390) | 90.9 |  |  |  | 90.9 | 69.1 | 90.9 | 79.7 | 73.5 | 71.1 | 114.7 | top |  |
| 11 | Desertstalkers's Gauntlets (20713) | 98.1 |  |  |  | 98.1 | 71.5 | 98.1 | 84.9 | 79.3 | 70.8 | 113.6 | top |  |
| 12 | Premier Champion's Linked Gauntlets (272539) | 95.2 |  |  | 14.3 | 109.6 | 96.4 | 109.6 | 98.6 | 95.8 | 83.5 | 95.1 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 13 | Mooncrusher Handguards (278924) | 105.0 |  |  |  | 105.0 | 73.3 | 105.0 | 78.2 | 63.3 | 55.6 | 109.1 | top |  |
| 14 | Premier Champion's Mail Gauntlets (273337) | 93.6 |  |  | 14.3 | 107.9 | 94.6 | 107.9 | 97.0 | 94.1 | 79.6 | 93.3 | top |  |
| 15 | Masterwork Gauntlets of Agility (10268, suffix 363) | 81.0 |  |  |  | 81.0 | 53.6 | 81.0 | 68.1 | 62.8 | 63.2 | 107.8 | top |  |
| 16 | Triumphant Gauntlets of Agility (15682, suffix 363) | 81.0 |  |  |  | 81.0 | 53.6 | 81.0 | 68.1 | 62.8 | 63.2 | 107.8 | top |  |
| 17 | Premier Champion's Ringmail Gauntlets (273345) | 89.6 |  |  | 14.3 | 103.9 | 90.6 | 103.9 | 93.0 | 90.3 | 77.4 | 90.1 | top |  |
| 18 | Mercurial Gauntlets of Agility (10161, suffix 362) | 77.8 |  |  |  | 77.8 | 51.6 | 77.8 | 65.4 | 60.4 | 60.7 | 103.2 | top |  |
| 19 | Plaguebat Fur Gloves (18744) | 79.5 |  |  |  | 79.5 | 52.5 | 79.5 | 71.6 | 59.2 | 60.7 | 103.0 | top |  |
| 20 | Magnificent Gauntlets of Agility (15672, suffix 362) | 77.3 |  |  |  | 77.3 | 51.2 | 77.3 | 65.0 | 60.0 | 60.3 | 102.8 | top |  |
| 21 | Gloves of Bitter Service (278464) | 89.8 |  |  |  | 89.8 | 73.5 | 89.8 | 70.4 | 52.0 | 51.5 | 102.7 | top |  |
| 22 | Beaststalker's Gloves (16676) | 84.8 |  |  | 2.9 | 87.7 | 65.4 | 87.7 | 76.1 | 71.5 | 64.1 | 102.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 87.0 |  |  |  | 87.0 | 61.8 | 87.0 | 74.5 | 69.5 | 66.0 | 100.8 | top |  |
| 26 | Scalegut Clenchers (275616) | 89.9 |  |  |  | 89.9 | 67.6 | 89.9 | 77.3 | 73.4 | 67.7 | 96.3 | top, guide |  |
| 28 | Raider Handguards (272101) | 93.9 |  |  |  | 93.9 | 82.8 | 93.9 | 81.7 | 79.8 | 64.5 | 79.7 | top |  |
| 30 | Spiritcaller Grips (280952) | 87.5 |  |  | 3.0 | 90.5 | 93.4 | 90.5 | 79.7 | 79.1 | 67.8 | 80.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 33 | Starbreaker Gauntlets (278496) | 90.9 |  |  |  | 90.9 | 83.6 | 90.9 | 81.0 | 79.6 | 69.3 | 81.1 | top |  |
| 36 | Savage Gladiator Grips (11730) | 80.6 |  |  | 3.8 | 84.4 | 66.5 | 84.4 | 74.1 | 70.3 | 61.0 | 89.9 | set partner |  |
| 44 | Spiritcaller Gloves (280958) | 84.4 |  |  | 1.1 | 85.5 | 88.0 | 85.5 | 74.8 | 74.1 | 60.8 | 75.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 45 | Legionmaster's Handgrips (278988) | 83.3 |  |  |  | 83.3 | 87.7 | 83.3 | 71.5 | 70.8 | 63.7 | 69.1 | top |  |
| 46 | Shadowcraft Gloves (16712) | 65.6 |  |  | 2.9 | 68.5 | 48.5 | 68.5 | 60.2 | 55.8 | 53.9 | 87.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Gauntlets (280949) | 86.0 |  |  | 0.7 | 86.6 | 77.5 | 86.6 | 76.3 | 75.2 | 57.5 | 76.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Soulwake Gauntlets (278438) | 85.5 |  |  |  | 85.5 | 75.0 | 85.5 | 75.3 | 73.3 | 62.6 | 74.2 | top |  |
| 53 | Thunderwake Handguards (278510) | 78.7 |  |  |  | 78.7 | 84.6 | 78.7 | 68.9 | 66.9 | 56.6 | 66.1 | top |  |
| 59 | Spiritcaller Grips (273933) | 75.8 |  |  | 3.0 | 78.8 | 81.7 | 78.8 | 69.4 | 68.9 | 59.3 | 69.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 60 | Voone's Vice Grips (13963) | 77.8 |  |  |  | 77.8 | 76.0 | 77.8 | 66.4 | 62.8 | 58.6 | 80.9 | top, guide |  |
| 65 | Spiritcaller Gloves (276539) | 73.3 |  |  | 1.1 | 74.4 | 77.0 | 74.4 | 65.2 | 64.5 | 53.0 | 65.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 71 | Spiritcaller Gauntlets (273937) | 74.6 |  |  | 0.7 | 75.3 | 67.3 | 75.3 | 66.3 | 65.4 | 49.9 | 66.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 77 | Skyfury Gauntlets (20133) | 70.4 |  |  |  | 70.4 | 73.4 | 70.4 | 61.1 | 59.9 | 55.4 | 58.9 | top |  |
| 78 | Bloodmail Gauntlets (14615) | 66.7 |  |  | 6.1 | 72.8 | 66.0 | 72.8 | 64.9 | 63.8 | 55.6 | 64.4 | set partner |  |
| 82 | Fists of The Five Thunders (227022) | 68.4 |  |  | 2.7 | 71.1 | 64.4 | 71.1 | 63.3 | 62.1 | 53.9 | 62.7 | set partner |  |
| 87 | Gauntlets of The Five Thunders (227006) | 63.2 |  |  | 2.7 | 65.8 | 70.2 | 65.8 | 58.2 | 56.7 | 46.0 | 57.6 | set partner |  |
| 104 | Grasp of The Five Thunders (227014) | 58.3 |  |  | 2.7 | 61.0 | 54.4 | 61.0 | 53.5 | 52.4 | 43.3 | 53.9 | set partner |  |
| 116 | Gauntlets of Elements (16672) | 48.1 |  |  | 3.1 | 51.1 | 56.9 | 51.1 | 44.3 | 43.8 | 36.8 | 45.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Cadaverous Gloves (14640) | 43.1 |  |  | 1.1 | 44.2 | 38.9 | 44.2 | 38.7 | 37.9 | 35.1 | 37.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 137 | Dreadmist Wraps (16705) | 30.4 |  |  | 3.1 | 33.5 | 40.8 | 33.5 | 31.1 | 29.7 | 21.8 | 31.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Stormshroud Gloves (21278) | 25.7 |  |  | 0.6 | 26.3 | 35.8 | 26.3 | 22.7 | 22.6 | 21.8 | 22.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Magister's Gloves (16684) | 27.3 |  |  | 3.1 | 30.4 | 28.1 | 30.4 | 28.8 | 27.7 | 18.7 | 29.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Gloves (16692) | 25.4 |  |  | 3.1 | 28.5 | 26.0 | 28.5 | 26.7 | 25.7 | 18.5 | 27.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Wildheart Gloves (16717) | 22.6 |  |  | 4.7 | 27.3 | 26.3 | 27.3 | 24.6 | 24.5 | 19.4 | 27.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (48 of 1619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 139.9 |  |  |  | 139.9 | 84.8 | 139.9 | 126.1 | 96.3 | 107.0 | 201.2 | top, current | yes |
| 2 | Belt of Endless Marches (278256) | 116.3 |  |  |  | 116.3 | 80.2 | 116.3 | 100.6 | 92.7 | 84.2 | 152.5 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 99.7 |  |  |  | 99.7 | 64.7 | 99.7 | 91.1 | 82.0 | 84.8 | 152.0 | top, guide |  |
| 4 | Darklash Girdle (278951) | 124.8 |  |  |  | 124.8 | 91.4 | 124.8 | 109.1 | 101.7 | 91.0 | 150.0 | top |  |
| 5 | Moonsplitter Cord (278308) | 82.7 |  |  |  | 82.7 | 66.6 | 82.7 | 72.7 | 66.2 | 61.0 | 119.9 | top |  |
| 6 | Lover's Guile (278965) | 92.3 |  |  |  | 92.3 | 76.2 | 92.3 | 80.8 | 74.0 | 71.3 | 119.2 | top |  |
| 7 | Veilpiercer Girdle (280070) | 81.2 |  |  |  | 81.2 | 51.9 | 81.2 | 74.0 | 54.4 | 60.9 | 108.4 | top |  |
| 8 | Marksman's Girdle (22232) | 79.8 |  |  |  | 79.8 | 64.3 | 79.8 | 67.3 | 62.0 | 62.3 | 107.5 | top |  |
| 9 | Belt of the Trickster (22325) | 76.7 |  |  |  | 76.7 | 47.8 | 76.7 | 66.3 | 59.9 | 58.7 | 107.1 | top |  |
| 10 | Vosh'gajin's Strand (13962) | 63.1 |  |  |  | 63.1 | 41.3 | 63.1 | 63.1 | 47.9 | 57.7 | 106.3 | top |  |
| 11 | Scalegut Belt (275617) | 90.6 |  |  |  | 90.6 | 66.1 | 90.6 | 77.9 | 73.6 | 68.5 | 103.2 | top, guide |  |
| 12 | Foresight Girdle of Agility (13387, suffix 362) | 77.5 |  |  |  | 77.5 | 51.3 | 77.5 | 65.1 | 60.1 | 60.5 | 102.9 | top |  |
| 12 | Foresight Girdle of the Monkey (13387, suffix 621) | 82.6 |  |  |  | 82.6 | 58.9 | 82.6 | 70.7 | 66.0 | 62.7 | 95.1 | top |  |
| 13 | Sash of the Grand Hunt (22207) | 87.8 |  |  |  | 87.8 | 63.0 | 87.8 | 75.8 | 70.6 | 64.4 | 102.5 | top |  |
| 14 | Masterwork Girdle of Agility (10269, suffix 362) | 75.0 |  |  |  | 75.0 | 49.1 | 75.0 | 63.1 | 58.1 | 58.5 | 100.9 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 621) | 80.1 |  |  |  | 80.1 | 56.7 | 80.1 | 68.7 | 63.9 | 60.7 | 93.2 | top |  |
| 15 | Bloodmail Belt (14614) | 83.0 |  |  | 6.1 | 89.1 | 69.1 | 89.1 | 78.4 | 74.2 | 67.5 | 100.6 | top |  |
| 16 | Mercurial Girdle of Agility (10154, suffix 362) | 74.5 |  |  |  | 74.5 | 48.7 | 74.5 | 62.7 | 57.7 | 58.1 | 100.5 | top |  |
| 16 | Mercurial Girdle of the Monkey (10154, suffix 621) | 79.6 |  |  |  | 79.6 | 56.3 | 79.6 | 68.2 | 63.5 | 60.3 | 92.8 | top |  |
| 17 | Triumphant Girdle of Agility (15683, suffix 362) | 74.0 |  |  |  | 74.0 | 48.2 | 74.0 | 62.3 | 57.2 | 57.7 | 100.2 | top |  |
| 18 | Warpwood Binding (18393) | 84.3 |  |  |  | 84.3 | 63.4 | 84.3 | 73.3 | 68.9 | 63.5 | 97.2 | top, guide |  |
| 19 | Magnificent Belt of Agility (15673, suffix 361) | 70.9 |  |  |  | 70.9 | 46.4 | 70.9 | 59.7 | 54.9 | 55.4 | 95.7 | top |  |
| 20 | Dinosaur Hide Belt (287040) | 84.4 |  |  |  | 84.4 | 61.4 | 84.4 | 72.7 | 68.1 | 63.4 | 92.6 | top |  |
| 21 | Premier Legionnaire's Mail Waistband (273338) | 92.6 |  |  |  | 92.6 | 79.4 | 92.6 | 82.7 | 79.5 | 62.2 | 79.1 | top |  |
| 22 | Frostwolf Mail Belt (19088) | 80.5 |  |  |  | 80.5 | 60.0 | 80.5 | 69.9 | 65.5 | 56.8 | 91.5 | top, guide |  |
| 27 | Premier Legionnaire's Linked Waistband (272540) | 88.5 |  |  |  | 88.5 | 75.9 | 88.5 | 78.4 | 75.7 | 62.7 | 75.4 | top |  |
| 31 | Warbelt of the Wildlord (279497) | 86.8 |  |  |  | 86.8 | 86.5 | 86.8 | 76.9 | 75.0 | 64.5 | 75.6 | top |  |
| 35 | Premier Legionnaire's Ringmail Waistband (273346) | 85.5 |  |  |  | 85.5 | 72.8 | 85.5 | 75.5 | 72.8 | 59.1 | 72.9 | top |  |
| 36 | Shadowcraft Belt (16713) | 63.6 |  |  | 2.9 | 66.5 | 46.7 | 66.5 | 58.6 | 54.2 | 52.4 | 85.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Girdle of Soothing Winds (278295) | 83.0 |  |  |  | 83.0 | 74.1 | 83.0 | 74.2 | 72.1 | 56.8 | 72.9 | top |  |
| 41 | Beaststalker's Belt (16680) | 68.9 |  |  | 2.9 | 71.8 | 56.0 | 71.8 | 62.6 | 59.4 | 53.5 | 82.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Starcaller Cord (279489) | 80.7 |  |  |  | 80.7 | 71.1 | 80.7 | 70.9 | 69.2 | 55.1 | 68.6 | top |  |
| 47 | Waistband of Ala'ro (278320) | 78.8 |  |  |  | 78.8 | 80.3 | 78.8 | 69.6 | 67.4 | 55.0 | 67.0 | top |  |
| 52 | Belt of Faded Steps (278416) | 77.7 |  |  |  | 77.7 | 69.9 | 77.7 | 69.4 | 67.7 | 57.0 | 68.9 | top |  |
| 53 | Grovemender's Cinch (278392) | 76.3 |  |  |  | 76.3 | 68.8 | 76.3 | 67.9 | 66.2 | 53.2 | 67.1 | top |  |
| 67 | Girdle of The Five Thunders (227018) | 61.4 |  |  | 2.7 | 64.1 | 68.8 | 64.1 | 56.6 | 55.3 | 46.7 | 55.5 | top |  |
| 68 | Cord of The Five Thunders (227008) | 65.6 |  |  | 2.7 | 68.3 | 61.7 | 68.3 | 61.0 | 59.6 | 49.3 | 60.2 | set partner |  |
| 72 | Defiler's Mail Girdle (20195) | 62.2 |  |  | 4.6 | 66.9 | 60.3 | 66.9 | 59.8 | 58.4 | 46.7 | 59.3 | set partner |  |
| 73 | Defiler's Chain Girdle (20150) | 62.1 |  |  | 4.6 | 66.7 | 59.7 | 66.7 | 58.7 | 57.8 | 54.1 | 57.1 | set partner |  |
| 77 | Sash of The Five Thunders (227010) | 63.2 |  |  | 2.7 | 65.9 | 58.7 | 65.9 | 58.4 | 57.0 | 46.6 | 58.3 | set partner |  |
| 92 | Cadaverous Belt (14636) | 45.8 |  |  | 1.1 | 46.9 | 37.4 | 46.9 | 44.5 | 41.6 | 41.0 | 57.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 94 | Cord of Elements (16673) | 52.1 |  |  | 3.1 | 55.2 | 50.5 | 55.2 | 48.6 | 48.0 | 36.6 | 49.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Defiler's Leather Girdle (20190) | 49.6 |  |  | 4.6 | 54.3 | 49.2 | 54.3 | 48.2 | 47.5 | 44.8 | 47.1 | set partner |  |
| 99 | Defiler's Lizardhide Girdle (20171) | 49.8 |  |  | 3.7 | 53.5 | 49.0 | 53.5 | 48.4 | 47.3 | 36.6 | 48.5 | set partner |  |
| 129 | Wildheart Belt (16716) | 35.6 |  |  | 4.7 | 40.4 | 36.8 | 40.4 | 37.4 | 36.1 | 25.4 | 38.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Dreadmist Belt (16702) | 30.6 |  |  | 3.1 | 33.6 | 30.6 | 33.6 | 31.6 | 30.4 | 20.5 | 32.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Magister's Belt (16685) | 26.5 |  |  | 3.1 | 29.6 | 27.9 | 29.6 | 28.2 | 27.2 | 15.1 | 28.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Belt (16696) | 21.7 |  |  | 3.1 | 24.8 | 24.0 | 24.8 | 24.0 | 23.1 | 12.4 | 25.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (54 of 2011 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 165.7 |  |  |  | 165.7 | 126.8 | 165.7 | 142.1 | 131.9 | 128.5 | 206.6 | top, current | yes |
| 2 | Legguards of the Chromatic Defier (12903) | 156.8 |  |  |  | 156.8 | 112.0 | 156.8 | 135.4 | 126.5 | 119.4 | 193.8 | top, guide |  |
| 3 | Leggings of Borrowed Flesh (278436) | 148.2 |  |  |  | 148.2 | 106.4 | 148.2 | 127.5 | 118.8 | 109.1 | 189.6 | top |  |
| 4 | Prestor's Stride (278553) | 153.7 |  |  |  | 153.7 | 123.3 | 153.7 | 132.5 | 123.7 | 111.6 | 179.5 | top |  |
| 5 | Outrider's Leather Pants (22740) | 145.2 |  |  |  | 145.2 | 101.2 | 145.2 | 126.7 | 117.1 | 110.9 | 176.5 | top |  |
| 6 | Greatbear Legguards (278958) | 145.2 |  |  |  | 145.2 | 94.7 | 145.2 | 116.1 | 93.4 | 88.7 | 176.5 | top |  |
| 7 | Premier General's Linked Leggings (272544) | 138.0 |  |  | 14.3 | 152.3 | 125.1 | 152.3 | 141.1 | 133.7 | 125.1 | 169.5 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 8 | Dusksong Dungarees (278294) | 137.9 |  |  |  | 137.9 | 90.3 | 137.9 | 105.5 | 97.4 | 82.7 | 169.4 | top |  |
| 9 | Nightsaber Leggings (279488) | 132.4 |  |  |  | 132.4 | 100.3 | 132.4 | 115.4 | 105.6 | 99.4 | 164.7 | top |  |
| 10 | Beaststalker's Pants (16678) | 123.9 |  |  | 2.9 | 126.8 | 90.9 | 126.8 | 109.0 | 101.8 | 95.8 | 159.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Warstrife Leggings (11821) | 107.8 |  |  |  | 107.8 | 70.7 | 107.8 | 102.6 | 82.3 | 90.1 | 159.2 | top |  |
| 12 | Spearfisher's Waders (287031) | 104.2 |  |  |  | 104.2 | 73.3 | 104.2 | 93.8 | 86.0 | 81.4 | 152.2 | top |  |
| 13 | Masterwork Legplates of Agility (10273, suffix 371) | 113.4 |  |  |  | 113.4 | 75.3 | 113.4 | 95.3 | 88.0 | 88.5 | 150.0 | top |  |
| 13 | Masterwork Legplates of the Monkey (10273, suffix 638) | 118.2 |  |  |  | 118.2 | 85.1 | 118.2 | 101.1 | 94.6 | 89.6 | 134.0 | top |  |
| 14 | Premier General's Mail Leggings (273342) | 133.0 |  |  | 14.3 | 147.3 | 129.2 | 147.3 | 131.8 | 128.0 | 110.2 | 126.9 | top |  |
| 15 | Mercurial Legguards of Agility (10162, suffix 370) | 110.5 |  |  |  | 110.5 | 73.7 | 110.5 | 92.8 | 85.8 | 86.2 | 145.7 | top |  |
| 16 | Triumphant Legplates of Agility (15685, suffix 370) | 110.5 |  |  |  | 110.5 | 73.7 | 110.5 | 92.8 | 85.8 | 86.2 | 145.7 | top |  |
| 17 | Premier General's Ringmail Leggings (273350) | 130.8 |  |  | 14.3 | 145.1 | 126.9 | 145.1 | 129.6 | 125.9 | 108.0 | 124.8 | top |  |
| 18 | Plaguehound Leggings (18736) | 103.4 |  |  |  | 103.4 | 76.2 | 103.4 | 88.9 | 80.4 | 79.5 | 144.9 | top |  |
| 19 | Magnificent Leggings of Agility (15676, suffix 370) | 109.0 |  |  |  | 109.0 | 72.3 | 109.0 | 91.6 | 84.6 | 85.1 | 144.5 | top |  |
| 20 | Leggings of Freedom and Sorrow (270115) | 109.1 |  |  |  | 109.1 | 69.9 | 109.1 | 97.6 | 77.4 | 82.0 | 143.6 | top |  |
| 21 | Windrunner Legguards (13130) | 108.0 |  |  |  | 108.0 | 72.6 | 108.0 | 90.8 | 84.1 | 84.3 | 142.9 | top |  |
| 22 | Leggings of Forgotten Duty (278248) | 121.1 |  |  |  | 121.1 | 84.2 | 121.1 | 104.1 | 77.3 | 81.7 | 140.2 | top |  |
| 23 | Tristam Legguards (12964) | 104.1 |  |  |  | 104.1 | 79.4 | 104.1 | 97.8 | 90.7 | 93.0 | 139.9 | top, guide |  |
| 24 | Savage Gladiator Leggings (11728) | 119.9 |  |  | 3.8 | 123.7 | 92.1 | 123.7 | 107.0 | 100.7 | 96.2 | 138.6 | top |  |
| 26 | Shadowcraft Pants (16709) | 99.5 |  |  | 2.9 | 102.4 | 67.9 | 102.4 | 89.1 | 81.5 | 78.8 | 136.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Leggings of Destruction (18524) | 126.2 |  |  |  | 126.2 | 98.2 | 126.2 | 110.0 | 104.2 | 92.0 | 134.3 | top, guide |  |
| 30 | Spiritcaller Leggings (280954) | 127.9 |  |  | 3.0 | 131.0 | 118.4 | 131.0 | 115.6 | 114.5 | 98.4 | 116.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 35 | Kaldorei Resistance Leggings (278511) | 127.7 |  |  |  | 127.7 | 103.8 | 127.7 | 111.6 | 106.8 | 93.5 | 128.8 | top |  |
| 36 | Cenarion Reservist's Legguards (20702) | 117.1 |  |  |  | 117.1 | 93.4 | 117.1 | 98.9 | 97.7 | 90.1 | 126.8 | top |  |
| 38 | Bloodmail Legguards (14612) | 112.2 |  |  | 6.1 | 118.3 | 94.8 | 118.3 | 103.7 | 98.9 | 87.8 | 125.3 | top |  |
| 39 | Spiritcaller Pants (280947) | 124.6 |  |  | 0.7 | 125.3 | 112.0 | 125.3 | 110.0 | 108.7 | 88.8 | 111.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 44 | Spiritcaller Kilt (280960) | 123.8 |  |  | 1.1 | 124.9 | 111.3 | 124.9 | 109.6 | 108.1 | 88.8 | 108.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 46 | Outrider's Lizardhide Pants (22741) | 116.1 |  |  |  | 116.1 | 95.0 | 116.1 | 103.7 | 98.6 | 83.0 | 122.6 | top |  |
| 49 | Leggings of Ancient Council (278443) | 117.8 |  |  |  | 117.8 | 105.1 | 117.8 | 104.0 | 101.6 | 87.6 | 101.4 | top |  |
| 55 | Spiritcaller Leggings (273932) | 111.5 |  |  | 3.0 | 114.5 | 103.5 | 114.5 | 101.1 | 100.3 | 87.3 | 101.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 57 | Outrider's Mail Leggings (22676) | 112.7 |  |  |  | 112.7 | 100.0 | 112.7 | 100.0 | 97.3 | 79.8 | 99.7 | top |  |
| 61 | Overgrowth Leggings (279516) | 110.6 |  |  |  | 110.6 | 108.5 | 110.6 | 97.4 | 94.5 | 77.0 | 94.1 | top |  |
| 62 | Kilt of Eternal Devotion (278967) | 109.7 |  |  |  | 109.7 | 98.6 | 109.7 | 96.8 | 94.6 | 75.7 | 96.7 | top |  |
| 63 | Legguards of Bitter Cold (278611) | 109.2 |  |  |  | 109.2 | 97.8 | 109.2 | 96.3 | 94.3 | 80.8 | 95.4 | top |  |
| 67 | Spiritcaller Pants (273936) | 107.1 |  |  | 0.7 | 107.8 | 96.4 | 107.8 | 94.8 | 93.7 | 76.4 | 95.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 69 | Spiritcaller Kilt (276538) | 105.7 |  |  | 1.1 | 106.8 | 95.3 | 106.8 | 93.9 | 92.6 | 75.8 | 93.2 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 78 | Legplates of The Five Thunders (227020) | 97.1 |  |  | 2.7 | 99.8 | 89.0 | 99.8 | 88.0 | 86.0 | 71.9 | 86.6 | set partner |  |
| 87 | Defias Enforcer's Legguards (276746) | 66.7 |  |  |  | 66.7 | 53.6 | 66.7 | 56.4 | 51.4 | 52.1 | 94.5 | unvalued: set not in the sim |  |
| 94 | Kilt of The Five Thunders (227005) | 87.0 |  |  | 2.7 | 89.7 | 91.6 | 89.7 | 78.3 | 76.7 | 64.2 | 77.5 | set partner |  |
| 97 | Leggings of The Five Thunders (227012) | 87.2 |  |  | 2.7 | 89.9 | 79.5 | 89.9 | 78.3 | 76.6 | 63.5 | 77.9 | set partner |  |
| 110 | Stormshroud Pants (15057) | 49.9 |  |  | 0.6 | 50.5 | 39.6 | 50.5 | 50.0 | 46.1 | 50.5 | 80.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 113 | Kilt of Elements (16668) | 74.8 |  |  | 3.1 | 77.9 | 70.5 | 77.9 | 67.3 | 66.6 | 54.8 | 68.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Cadaverous Leggings (14638) | 65.1 |  |  | 1.1 | 66.3 | 53.8 | 66.3 | 61.5 | 58.1 | 55.7 | 73.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 140 | Wildheart Kilt (16719) | 56.9 |  |  | 4.7 | 61.7 | 55.8 | 61.7 | 56.3 | 54.7 | 44.2 | 56.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Leggings (16687) | 37.5 |  |  | 3.1 | 40.5 | 47.2 | 40.5 | 37.9 | 36.4 | 25.8 | 39.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Dreadmist Leggings (16699) | 42.9 |  |  | 3.1 | 46.0 | 41.2 | 46.0 | 43.0 | 41.2 | 30.3 | 43.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | The Postmaster's Trousers (13389) | 40.9 |  |  | 2.4 | 43.3 | 39.7 | 43.3 | 40.9 | 39.2 | 26.3 | 41.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 183 | Devout Skirt (16694) | 37.8 |  |  | 3.1 | 40.9 | 37.2 | 40.9 | 38.3 | 36.8 | 26.1 | 39.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (49 of 1685 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pulsewalker Boots (278919) | 124.4 |  |  |  | 124.4 | 88.5 | 124.4 | 106.9 | 99.7 | 96.7 | 150.9 | top, current | yes |
| 2 | Boots of Hidden Tracks (278503) | 107.7 |  |  |  | 107.7 | 67.9 | 107.7 | 92.9 | 84.2 | 82.5 | 148.5 | top |  |
| 3 | Boots of Emerald Lightning (278444) | 122.8 |  |  |  | 122.8 | 103.6 | 122.8 | 106.0 | 99.0 | 87.3 | 147.1 | top |  |
| 4 | Stillwater Striders (278930) | 109.9 |  |  |  | 109.9 | 73.6 | 109.9 | 96.2 | 88.0 | 84.9 | 144.0 | top |  |
| 5 | Ash Covered Boots (18716) | 88.0 |  |  |  | 88.0 | 53.9 | 88.0 | 83.0 | 69.3 | 75.3 | 143.1 | top |  |
| 6 | Drudge Boots (21532) | 108.8 |  |  |  | 108.8 | 82.2 | 108.8 | 94.8 | 91.2 | 84.3 | 129.6 | top |  |
| 7 | Foreststalker Treads (278480) | 103.3 |  |  |  | 103.3 | 71.5 | 103.3 | 90.7 | 83.5 | 79.3 | 128.4 | top |  |
| 8 | Wind Dancer Boots (13260) | 80.1 |  |  |  | 80.1 | 53.9 | 80.1 | 72.9 | 66.2 | 71.1 | 127.1 | top |  |
| 9 | Beaststalker's Boots (16675) | 99.7 |  |  | 2.9 | 102.5 | 71.8 | 102.5 | 87.9 | 81.7 | 78.3 | 126.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Timmy's Galoshes (13402) | 99.1 |  |  |  | 99.1 | 71.2 | 99.1 | 85.3 | 79.5 | 72.1 | 118.3 | top, guide |  |
| 11 | Defiler's Chain Greaves (20154) | 100.7 |  |  | 4.6 | 105.3 | 78.8 | 105.3 | 91.4 | 86.0 | 78.1 | 117.8 | top, guide |  |
| 12 | Defiler's Mail Greaves (20199) | 100.7 |  |  | 4.6 | 105.3 | 78.8 | 105.3 | 91.4 | 86.0 | 78.1 | 117.8 | top |  |
| 13 | Mongoose Boots (18506) | 82.8 |  |  |  | 82.8 | 52.2 | 82.8 | 71.3 | 64.7 | 63.4 | 114.0 | top |  |
| 14 | Swiftdart Battleboots (13284) | 95.5 |  |  |  | 95.5 | 69.0 | 95.5 | 82.3 | 76.8 | 69.4 | 113.4 | top, guide |  |
| 15 | Fleetfoot Greaves (11627) | 88.5 |  |  |  | 88.5 | 61.5 | 88.5 | 75.6 | 70.1 | 66.0 | 111.0 | top |  |
| 16 | Windreaver Greaves (13967) | 86.5 |  |  |  | 86.5 | 71.2 | 86.5 | 72.8 | 67.7 | 66.0 | 110.7 | top |  |
| 17 | Savage Gladiator Greaves (11731) | 93.3 |  |  | 3.8 | 97.1 | 71.9 | 97.1 | 83.9 | 78.9 | 75.9 | 110.6 | top, guide |  |
| 18 | Masterwork Boots of Agility (10270, suffix 363) | 84.6 |  |  |  | 84.6 | 56.7 | 84.6 | 71.0 | 65.7 | 66.0 | 110.6 | top |  |
| 19 | Triumphant Sabatons of Agility (15678, suffix 363) | 84.6 |  |  |  | 84.6 | 56.7 | 84.6 | 71.0 | 65.7 | 66.0 | 110.6 | top |  |
| 20 | Mercurial Greaves of Agility (10155, suffix 363) | 83.5 |  |  |  | 83.5 | 55.8 | 83.5 | 70.1 | 64.9 | 65.2 | 109.8 | top |  |
| 21 | Premier Centurion's Mail Boots (273336) | 94.9 |  |  | 14.3 | 109.2 | 96.7 | 109.2 | 97.7 | 95.3 | 83.5 | 94.7 | top |  |
| 22 | Shadowcraft Boots (16711) | 77.6 |  |  | 2.9 | 80.4 | 55.7 | 80.4 | 69.7 | 63.6 | 62.2 | 108.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Premier Centurion's Linked Boots (272538) | 92.9 |  |  | 14.3 | 107.2 | 95.1 | 107.2 | 95.9 | 93.6 | 82.5 | 93.0 | top, unvalued: Warlord's Earthshaker: 4 piece bonus not modelled |  |
| 29 | Premier Centurion's Ringmail Boots (273344) | 88.9 |  |  | 14.3 | 103.2 | 90.8 | 103.2 | 92.0 | 89.6 | 76.2 | 88.8 | top |  |
| 32 | Octoclaw Chain Boots (280017) | 94.1 |  |  |  | 94.1 | 72.3 | 94.1 | 81.6 | 77.1 | 66.0 | 100.7 | top |  |
| 35 | Ashleaf Treads (278409) | 92.3 |  |  |  | 92.3 | 82.6 | 92.3 | 84.6 | 67.7 | 69.8 | 99.4 | top |  |
| 37 | Spiritcaller Treads (280953) | 94.0 |  |  | 3.0 | 97.0 | 89.0 | 97.0 | 85.5 | 85.2 | 75.6 | 86.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 39 | Defiler's Leather Boots (20186) | 81.6 |  |  | 4.6 | 86.3 | 64.4 | 86.3 | 75.2 | 70.8 | 66.7 | 95.5 | set partner |  |
| 43 | Spiritcaller Boots (280959) | 92.5 |  |  | 1.1 | 93.6 | 83.6 | 93.6 | 81.9 | 81.0 | 68.3 | 81.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 56 | Bloodmail Boots (14616) | 79.7 |  |  | 6.1 | 85.9 | 81.2 | 85.9 | 75.0 | 71.9 | 64.4 | 89.3 | top |  |
| 57 | Spiritcaller Greaves (280945) | 88.5 |  |  | 0.7 | 89.2 | 79.4 | 89.2 | 77.6 | 76.8 | 63.4 | 78.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 59 | Spiritcaller Treads (273935) | 82.6 |  |  | 3.0 | 85.6 | 78.5 | 85.6 | 75.6 | 75.3 | 66.5 | 76.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 60 | Flickerstep Treads (278937) | 85.6 |  |  |  | 85.6 | 76.3 | 85.6 | 75.0 | 73.4 | 60.8 | 74.4 | top |  |
| 61 | Defiler's Lizardhide Boots (20167) | 75.7 |  |  | 3.7 | 79.4 | 62.4 | 79.4 | 69.9 | 66.3 | 58.3 | 83.1 | set partner |  |
| 66 | Spiritcaller Boots (276541) | 80.5 |  |  | 1.1 | 81.6 | 72.9 | 81.6 | 71.4 | 70.6 | 59.8 | 70.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 73 | Treads of The Five Thunders (227023) | 76.0 |  |  | 2.7 | 78.6 | 70.3 | 78.6 | 69.6 | 68.0 | 58.1 | 69.1 | set partner |  |
| 81 | Spiritcaller Greaves (273939) | 76.8 |  |  | 0.7 | 77.4 | 68.9 | 77.4 | 67.4 | 66.7 | 55.1 | 68.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 83 | Slippers of The Five Thunders (227007) | 74.0 |  |  | 2.7 | 76.6 | 68.7 | 76.6 | 67.7 | 66.2 | 54.3 | 67.3 | set partner |  |
| 87 | Boots of Elements (16670) | 64.8 |  |  | 3.1 | 67.9 | 53.7 | 67.9 | 57.7 | 55.5 | 54.6 | 75.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Summitrider Footpads (278274) | 59.3 |  |  |  | 59.3 | 74.1 | 59.3 | 53.7 | 51.6 | 39.3 | 52.8 | top |  |
| 98 | Greaves of The Five Thunders (227015) | 67.6 |  |  | 2.7 | 70.2 | 62.6 | 70.2 | 61.5 | 60.2 | 49.7 | 62.4 | set partner |  |
| 119 | Cadaverous Walkers (14641) | 58.6 |  |  | 1.1 | 59.7 | 50.3 | 59.7 | 52.5 | 50.7 | 45.0 | 49.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 149 | Defias Enforcer's Prowlers (287021) | 44.8 |  |  |  | 44.8 | 37.8 | 44.8 | 39.6 | 38.2 | 33.8 | 37.1 | unvalued: set not in the sim |  |
| 152 | Wildheart Boots (16715) | 38.1 |  |  | 4.7 | 42.9 | 38.3 | 42.9 | 38.8 | 37.7 | 30.2 | 39.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Dreadmist Sandals (16704) | 39.0 |  |  | 3.1 | 42.1 | 36.3 | 42.1 | 39.0 | 37.2 | 29.3 | 37.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | The Postmaster's Treads (13391) | 37.8 |  |  | 2.4 | 40.2 | 35.7 | 40.2 | 37.7 | 36.0 | 25.2 | 37.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 177 | Magister's Boots (16682) | 27.6 |  |  | 3.1 | 30.6 | 28.5 | 30.6 | 28.9 | 27.9 | 19.2 | 30.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Sandals (16691) | 27.5 |  |  | 3.1 | 30.6 | 27.6 | 30.6 | 28.5 | 27.4 | 20.0 | 29.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Stormcloth Boots (10039) | 29.0 |  |  |  | 29.0 | 25.3 | 29.0 | 26.6 | 25.5 | 22.9 | 24.9 | unvalued: set not in the sim |  |

## finger (52 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 42.3 |  |  |  | 42.3 | 18.7 | 42.3 | 43.9 | 30.8 | 41.3 | 98.8 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 609) | 47.3 |  |  |  | 47.3 | 27.0 | 47.3 | 43.2 | 32.6 | 35.4 | 70.3 | top |  |
| 2 | The Uncertain Circle (278945) | 68.0 |  |  |  | 68.0 | 35.6 | 68.0 | 46.5 | 41.5 | 31.4 | 96.2 | top, current | yes |
| 3 | Prismatic Band of Eluding (12017, suffix 1772) | 31.5 |  |  |  | 31.5 | 13.4 | 31.5 | 33.1 | 27.0 | 33.3 | 80.9 | top |  |
| 3 | Prismatic Band of the Monkey (12017, suffix 612) | 37.9 |  |  |  | 37.9 | 22.7 | 37.9 | 33.7 | 30.0 | 28.3 | 53.5 | top |  |
| 4 | Nordrassil's Ward (279518) | 67.5 |  |  |  | 67.5 | 47.3 | 67.5 | 62.6 | 46.4 | 50.5 | 78.3 | top | yes |
| 5 | Jungle Ring of Eluding (12016, suffix 1771) | 29.3 |  |  |  | 29.3 | 12.3 | 29.3 | 31.2 | 25.4 | 31.6 | 77.0 | top |  |
| 6 | Basaltus' Seal (278269) | 48.7 |  |  |  | 48.7 | 34.9 | 48.7 | 45.5 | 34.8 | 53.0 | 76.9 | top |  |
| 7 | Dark Iron Ring of Eluding (11945, suffix 1766) | 27.2 |  |  |  | 27.2 | 11.2 | 27.2 | 29.3 | 23.8 | 29.9 | 73.2 | top |  |
| 8 | Arctic Ring of Eluding (12014, suffix 1766) | 27.2 |  |  |  | 27.2 | 11.2 | 27.2 | 29.3 | 23.8 | 29.9 | 73.2 | top |  |
| 9 | Swamp Ring of Eluding (12015, suffix 1766) | 27.2 |  |  |  | 27.2 | 11.2 | 27.2 | 29.3 | 23.8 | 29.9 | 73.2 | top |  |
| 10 | Warden's Signet of Vigilance (275984) | 61.1 |  |  |  | 61.1 | 34.6 | 61.1 | 42.5 | 27.6 | 22.0 | 72.2 | top, current |  |
| 11 | Watcher's Signet of Vigilance (275980) | 56.9 |  |  |  | 56.9 | 31.3 | 56.9 | 38.6 | 24.0 | 19.1 | 68.7 | top, guide |  |
| 12 | Innervating Band (18701) | 45.2 |  |  |  | 45.2 | 25.9 | 45.2 | 39.9 | 35.3 | 34.1 | 67.6 | top |  |
| 13 | Jasper Link of Eluding (11978, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 14 | Peridot Circle of Eluding (11979, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 15 | Opal Ring of Eluding (11980, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 15 | Opal Ring of the Monkey (11980, suffix 614) | 39.3 |  |  |  | 39.3 | 23.8 | 39.3 | 35.0 | 31.2 | 29.2 | 54.7 | top |  |
| 16 | Quicksilver Ring of Eluding (11991, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 17 | Vermilion Band of Eluding (11992, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 18 | Obsidian Band of Eluding (12004, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 19 | Granite Ring of Eluding (12005, suffix 1760) | 22.8 |  |  |  | 22.8 | 9.1 | 22.8 | 25.5 | 20.5 | 26.5 | 65.6 | top |  |
| 20 | Gloomrunner's Ring (278426) | 46.4 |  |  |  | 46.4 | 45.6 | 46.4 | 41.4 | 36.8 | 34.5 | 64.7 | top |  |
| 21 | Ring of Awareness (272409) | 46.0 |  |  |  | 46.0 | 28.5 | 46.0 | 44.5 | 27.2 | 34.8 | 63.9 | top |  |
| 22 | Cutthroat's Signet (272408) | 41.6 |  |  |  | 41.6 | 35.4 | 41.6 | 36.8 | 32.4 | 31.4 | 62.7 | top, guide |  |
| 29 | Tracker's Signet of Vigilance (275975) | 50.8 |  |  |  | 50.8 | 27.6 | 50.8 | 32.8 | 20.2 | 14.8 | 60.9 | top, guide |  |
| 30 | Band of Fallen Ambition (280212) | 36.3 |  |  |  | 36.3 | 40.3 | 36.3 | 32.3 | 28.7 | 30.3 | 60.1 | top |  |
| 32 | Nighthunt Signet (278547) | 44.0 |  |  |  | 44.0 | 32.0 | 44.0 | 40.8 | 37.3 | 32.1 | 57.8 | top |  |
| 33 | Ezra's Seal of Authenticity (276396) | 35.7 |  |  |  | 35.7 | 23.3 | 35.7 | 36.5 | 28.0 | 31.4 | 57.3 | top |  |
| 34 | Magma Forged Band (22255) | 38.4 |  |  |  | 38.4 | 23.3 | 38.4 | 34.3 | 30.6 | 29.9 | 56.8 | top |  |
| 35 | Legionnaire's Band (19510) | 39.5 |  |  |  | 39.5 | 25.4 | 39.5 | 35.5 | 32.0 | 31.2 | 56.3 | top |  |
| 36 | Band of the Steadfast Hero (22331) | 42.0 |  |  |  | 42.0 | 27.1 | 42.0 | 40.4 | 26.5 | 31.4 | 54.9 | top |  |
| 37 | Wrex's Pinky Ring (276734) | 36.5 |  |  |  | 36.5 | 21.6 | 36.5 | 32.4 | 28.8 | 27.3 | 52.4 | top |  |
| 38 | Purified Loop (278927) | 40.4 |  |  |  | 40.4 | 26.9 | 40.4 | 39.1 | 26.7 | 26.3 | 51.4 | top |  |
| 39 | Myrmidon's Signet (2246) | 43.0 |  |  |  | 43.0 | 30.4 | 43.0 | 39.3 | 36.0 | 32.6 | 51.0 | top, guide |  |
| 40 | Initiate's Signet of Vigilance (275971) | 42.0 |  |  |  | 42.0 | 21.6 | 42.0 | 24.5 | 14.0 | 8.5 | 50.9 | top |  |
| 41 | Ring of Demonic Potency (18315) | 36.6 |  |  |  | 36.6 | 22.1 | 36.6 | 35.2 | 21.5 | 26.6 | 49.6 | top |  |
| 42 | Ring of Root and Star (278506) | 45.9 |  |  |  | 45.9 | 26.8 | 45.9 | 26.4 | 19.3 | 9.7 | 49.4 | top |  |
| 45 | Naglering (11669) | 40.3 | 0.0 |  |  | 40.3 | 27.7 | 40.3 | 37.0 | 27.0 | 29.6 | 46.7 | top |  |
| 50 | Ring of Protection (15855) | 37.9 |  |  |  | 37.9 | 31.8 | 37.9 | 32.0 | 31.3 | 28.3 | 30.2 | top |  |
| 51 | Band of Flesh (13373) | 37.8 |  |  |  | 37.8 | 28.8 | 37.8 | 34.1 | 31.8 | 28.1 | 37.8 | top |  |
| 52 | Ouroboros Ring (260216) | 37.6 |  |  |  | 37.6 | 31.6 | 37.6 | 33.0 | 31.9 | 28.4 | 31.2 | top |  |
| 53 | Thrall's Resolve (12544) | 37.2 |  |  |  | 37.2 | 32.1 | 37.2 | 31.7 | 31.1 | 28.8 | 30.4 | top |  |
| 54 | Signet of Darkhallow (278981) | 23.5 |  |  |  | 23.5 | 35.2 | 23.5 | 22.1 | 21.4 | 13.2 | 21.5 | top |  |
| 55 | Warden's Signet of Ferocity (275981) | 26.8 |  |  |  | 26.8 | 34.2 | 26.8 | 25.2 | 23.9 | 20.2 | 23.3 | top |  |
| 57 | Don Julio's Band (19325) | 23.7 |  |  |  | 23.7 | 32.5 | 23.7 | 22.6 | 21.5 | 18.9 | 21.6 | top |  |
| 58 | Ring of Last Light (278311) | 25.7 |  |  |  | 25.7 | 32.5 | 25.7 | 24.7 | 23.7 | 21.4 | 24.3 | top |  |
| 59 | Warden's Signet of Brilliance (275982) | 31.1 |  |  |  | 31.1 | 27.5 | 31.1 | 29.9 | 28.4 | 25.0 | 28.4 | top |  |
| 60 | Watcher's Signet of Ferocity (275976) | 23.2 |  |  |  | 23.2 | 31.1 | 23.2 | 21.8 | 20.6 | 17.5 | 20.1 | top |  |
| 64 | Band of the Bound Wyrm (278395) | 15.9 |  |  |  | 15.9 | 28.8 | 15.9 | 15.1 | 14.3 | 12.3 | 14.0 | top |  |
| 116 | The Postmaster's Seal (13392) | 13.8 |  |  | 2.4 | 16.2 | 15.1 | 16.2 | 16.0 | 15.3 | 12.2 | 16.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (51 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Frostwolf Insignia Rank 6 (17909) | 23.9 |  |  |  | 23.9 | 7.3 | 23.9 | 32.2 | 24.7 | 35.9 | 93.1 | top, guide: unmodelled use |  |
| 2 | Onyxia Blood Talisman (18406) | 38.5 |  |  |  | 38.5 | 17.4 | 38.5 | 42.6 | 23.5 | 35.9 | 90.7 | top |  |
| 3 | The Lion Horn of Stormwind (14557) | 25.9 | 40.7 |  |  | 66.6 | 53.6 | 66.6 | 66.1 | 51.5 | 60.2 | 84.1 | top | yes |
| 4 | Defender's Grip Stabilizer (272440) | 42.1 | 3.4 |  |  | 45.5 | 24.3 | 45.5 | 44.7 | 21.0 | 35.1 | 74.0 | top, current |  |
| 5 | Seed of Eternity (278208) | 46.4 |  |  |  | 46.4 | 26.9 | 46.4 | 44.7 | 25.6 | 33.9 | 65.9 | top | yes |
| 6 | Arena Grand Master (19024) | 12.0 | 3.0 |  |  | 15.0 | 6.7 | 15.0 | 19.1 | 15.4 | 21.0 | 49.6 | top |  |
| 7 | Mark of Tyranny (13966) | 12.0 | 0.2 |  |  | 12.2 | 3.9 | 12.2 | 16.3 | 12.6 | 18.2 | 46.7 | top, guide |  |
| 8 | Smotts' Compass (4130) | 12.0 |  |  |  | 12.0 | 3.7 | 12.0 | 16.1 | 12.4 | 18.0 | 46.5 | top |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 12.0 |  |  |  | 12.0 | 3.7 | 12.0 | 16.1 | 12.4 | 18.0 | 46.5 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 12.0 |  |  |  | 12.0 | 3.7 | 12.0 | 16.1 | 12.4 | 18.0 | 46.5 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 12.0 |  |  |  | 12.0 | 3.7 | 12.0 | 16.1 | 12.4 | 18.0 | 46.5 | top, unvalued: unmodelled use |  |
| 12 | Fingerbreaker Stamp (276743) | 19.4 |  |  |  | 19.4 | 9.7 | 19.4 | 19.0 | 8.1 | 14.6 | 32.6 | top |  |
| 13 | Force of Will (11810) | 13.0 | 7.5 |  |  | 20.4 | 13.9 | 20.4 | 20.2 | 12.9 | 17.2 | 29.2 | top |  |
| 14 | Vigilance Charm (18370) | 3.7 | 23.2 |  |  | 26.8 | 27.2 | 26.8 | 26.8 | 26.9 | 27.2 | 27.3 | top, current |  |
| 15 | Demon's Blood (10779) | 15.0 |  |  |  | 15.0 | 9.0 | 15.0 | 16.1 | 8.1 | 12.7 | 24.5 | top |  |
| 16 | Scalding Flamehoof (280074) | 17.2 |  |  |  | 17.2 | 12.1 | 17.2 | 15.9 | 14.5 | 12.0 | 24.0 | top |  |
| 17 | Darkmoon Card: Heroism (19287) | 0.0 | 22.6 |  |  | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | top |  |
| 18 | Everlook Pathcarver (274759) | 12.9 | 5.8 |  |  | 18.7 | 19.9 | 18.7 | 16.6 | 19.2 | 16.3 | 21.3 | top |  |
| 19 | The Hanging Thread (278939) | 21.1 |  |  |  | 21.1 | 18.8 | 21.1 | 21.3 | 19.7 | 17.5 | 19.5 | top |  |
| 20 | Defiler's Talisman (20072) | 16.8 | 3.3 |  |  | 20.1 | 16.3 | 20.1 | 18.9 | 17.8 | 14.8 | 17.2 | top |  |
| 21 | Shen'dralar Relic (277559) | 18.1 |  |  |  | 18.1 | 16.1 | 18.1 | 17.3 | 17.1 | 13.8 | 17.6 | top |  |
| 22 | Royal Seal of Eldre'Thalas (18471) | 15.3 |  |  |  | 15.3 | 16.5 | 15.3 | 13.8 | 15.6 | 13.5 | 17.3 | top |  |
| 23 | Prism of Duality (278304) | 0.0 | 3.1 |  |  | 3.1 | 17.2 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 24 | Relentless Raider's Seal (272060) | 17.1 |  |  |  | 17.1 | 14.5 | 17.1 | 16.2 | 15.6 | 12.5 | 15.7 | top |  |
| 25 | Defiler's Talisman (21115) | 14.0 | 2.8 |  |  | 16.8 | 13.6 | 16.8 | 15.8 | 14.8 | 12.3 | 14.4 | top |  |
| 26 | Mark of the Chosen (17774) | 0.0 | 16.5 |  |  | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | top |  |
| 27 | Wild God's Favor (278487) | 12.9 |  |  |  | 12.9 | 14.1 | 12.9 | 10.8 | 13.4 | 10.5 | 15.5 | top |  |
| 28 | Wild God's Blessing (291869) | 12.9 |  |  |  | 12.9 | 14.1 | 12.9 | 10.8 | 13.4 | 10.5 | 15.5 | top |  |
| 29 | Smolderweb's Eye (13213) | 3.2 |  |  |  | 3.2 | 15.2 | 3.2 | 2.7 | 3.3 | 2.6 | 3.9 | top |  |
| 30 | Chained Essence of Eranikus (10455) | 0.0 | 15.1 |  |  | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | 15.1 | top, guide |  |
| 31 | Cannonball Runner (13382) | 0.0 | 8.8 |  |  | 8.8 | 14.7 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | top |  |
| 47 | Heart of Noxxion (17744) | 7.7 |  |  |  | 7.7 | 8.4 | 7.7 | 6.5 | 8.0 | 6.3 | 9.3 | unvalued: unmodelled use |  |
| 63 | Ultra-Flash Shadow Reflector (18639) | 2.7 |  |  |  | 2.7 | 3.4 | 2.7 | 4.5 | 3.5 | 3.9 | 3.8 | unvalued: unmodelled use |  |
| 89 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (35 of 606 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 211.2 |  |  | 211.2 | 211.2 | 211.2 | 211.2 | 211.2 | 211.2 | 211.2 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 43.0 | 23.2 | 73.6 |  | 139.8 | 121.6 | 139.8 | 134.9 | 130.4 | 129.2 | 160.6 | top |  |
| 3 | Stormwraith's Talon (278220) | 41.6 |  | 87.8 |  | 129.3 | 111.2 | 129.3 | 108.7 | 107.6 | 94.7 | 134.6 | top |  |
| 4 | Deathbringer (17068) | 0.0 | 19.9 | 111.7 |  | 131.6 | 131.6 | 131.6 | 131.6 | 131.6 | 131.6 | 131.6 | top |  |
| 5 | Deceit (228162) | 24.5 |  | 72.9 |  | 97.4 | 86.3 | 97.4 | 100.7 | 96.1 | 99.5 | 129.9 | top |  |
| 6 | Premier High Warlord's Cleaver (272592) | 26.8 |  | 101.8 |  | 128.5 | 124.4 | 128.5 | 127.0 | 125.7 | 122.2 | 125.4 | top |  |
| 7 | Premier High Warlord's Right Claw (272597) | 26.8 |  | 101.8 |  | 128.5 | 124.4 | 128.5 | 127.0 | 125.7 | 122.2 | 125.4 | top |  |
| 8 | Premier High Warlord's Bludgeon (272600) | 26.8 |  | 101.8 |  | 128.5 | 124.4 | 128.5 | 127.0 | 125.7 | 122.2 | 125.4 | top |  |
| 9 | Deepscar Knucklebreaker (278555) | 13.7 |  | 108.4 |  | 122.1 | 120.8 | 122.1 | 121.5 | 121.0 | 119.7 | 121.1 | top |  |
| 10 | Greenhammer (279261) | 34.2 |  | 76.2 |  | 110.4 | 109.5 | 110.4 | 106.9 | 103.7 | 101.3 | 120.7 | top, guide |  |
| 11 | Dreadmire Hatchet (278227) | 14.2 |  | 106.5 |  | 120.6 | 118.9 | 120.6 | 120.0 | 119.4 | 118.1 | 119.6 | top |  |
| 12 | Ironfoe (11684) | 0.0 | 39.1 | 79.9 |  | 119.0 | 119.0 | 119.0 | 119.0 | 119.0 | 119.0 | 119.0 | top, guide |  |
| 13 | Bagh Nakh (250618) | 35.2 |  | 57.8 |  | 93.0 | 77.2 | 93.0 | 88.8 | 85.0 | 84.7 | 113.2 | top |  |
| 14 | Bandalar's Grasp (278209) | 39.0 |  | 61.5 |  | 100.5 | 113.1 | 100.5 | 100.4 | 99.0 | 97.9 | 99.1 | top |  |
| 15 | The Tangleclaw (278668) | 47.4 |  | 63.4 |  | 110.9 | 110.2 | 110.9 | 109.9 | 108.6 | 101.4 | 109.0 | top |  |
| 16 | Edge of Obsession (278670) | 38.8 |  | 50.1 |  | 88.9 | 71.7 | 88.9 | 84.2 | 80.1 | 79.6 | 110.4 | top |  |
| 17 | Secare'alas, Edge of Shattering Skies (278461) | 11.2 | 12.8 | 73.6 |  | 97.6 | 110.2 | 97.6 | 96.8 | 96.0 | 94.0 | 95.7 | top |  |
| 18 | Bone Slicing Hatchet (18737) | 35.2 |  | 53.2 |  | 88.4 | 72.6 | 88.4 | 84.2 | 80.4 | 80.1 | 108.6 | top |  |
| 19 | Beastbreaker (278222) | 12.8 |  | 94.3 |  | 107.1 | 105.1 | 107.1 | 106.3 | 105.7 | 104.0 | 105.4 | top |  |
| 20 | Eskhandar's Right Claw (18203) | 0.0 | 11.9 | 91.2 | 2.7 | 105.8 | 105.8 | 105.8 | 105.8 | 105.8 | 105.8 | 105.8 | top |  |
| 21 | Riftbite (278665) | 0.0 |  | 104.8 |  | 104.8 | 104.8 | 104.8 | 104.8 | 104.8 | 104.8 | 104.8 | top |  |
| 22 | Timeworn Mace (18376) | 26.4 |  | 75.4 |  | 101.8 | 97.5 | 101.8 | 99.1 | 98.1 | 95.4 | 97.7 | top |  |
| 23 | Cinderedge Crescent (280029) | 20.0 |  | 77.8 |  | 97.8 | 94.9 | 97.8 | 96.7 | 95.8 | 93.2 | 95.6 | top |  |
| 25 | Premier High Warlord's Battle Mace (272681) | 41.1 |  | 56.2 |  | 97.3 | 94.4 | 97.3 | 96.7 | 94.7 | 88.0 | 96.0 | top |  |
| 38 | Hand of Edward the Odd (2243) | 32.9 | -0.0 | 50.9 |  | 83.8 | 86.3 | 83.8 | 84.9 | 84.0 | 78.0 | 86.5 | guide |  |
| 56 | Masterwork Stormhammer (12794) | 0.0 | 5.7 | 72.3 |  | 78.0 | 78.0 | 78.0 | 78.0 | 78.0 | 78.0 | 78.0 | guide |  |
| 78 | Fist of Stone (17733) | 15.5 |  | 58.1 |  | 73.6 | 70.2 | 73.6 | 72.5 | 71.5 | 68.7 | 71.5 | unvalued: unmodelled chance on hit |  |
| 88 | Hurd Smasher (13198) | 0.0 |  | 69.0 |  | 69.0 | 69.0 | 69.0 | 69.0 | 69.0 | 69.0 | 69.0 | unvalued: unmodelled chance on hit |  |
| 91 | Demonfork (12621) | 0.0 |  | 68.7 |  | 68.7 | 68.7 | 68.7 | 68.7 | 68.7 | 68.7 | 68.7 | unvalued: unmodelled chance on hit |  |
| 104 | Fist of Stone (17943) | 6.7 |  | 57.4 |  | 64.1 | 63.3 | 64.1 | 62.8 | 62.9 | 62.6 | 62.7 | unvalued: unmodelled chance on hit |  |
| 113 | Serenity (12781) | 0.0 |  | 60.0 |  | 60.0 | 60.0 | 60.0 | 60.0 | 60.0 | 60.0 | 60.0 | unvalued: unmodelled chance on hit |  |
| 130 | Fist of the Damned (10804) | 6.5 |  | 42.1 |  | 48.6 | 45.4 | 48.6 | 48.5 | 44.9 | 47.0 | 53.0 | unvalued: unmodelled chance on hit |  |
| 154 | Keris of Zul'Serak (12582) | 0.0 | 0.2 | 41.9 |  | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | guide |  |
| 173 | Julie's Dagger (6660) | 0.0 |  | 28.1 |  | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | unvalued: unmodelled chance on hit |  |
| 176 | Enchanted Azsharite Felbane Dagger (10697) | 3.0 |  | 19.3 |  | 22.3 | 22.6 | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | unvalued: unmodelled use |  |

## offhand (62 of 2055 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 500.2 |  |  |  | 500.2 | 427.6 | 500.2 | 409.1 | 397.6 | 421.0 | 456.0 | top, top shield, current | yes |
| 2 | Barrow Bastion (278992) | 484.2 |  |  |  | 484.2 | 410.2 | 484.2 | 402.2 | 391.4 | 414.5 | 474.3 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 481.2 |  |  |  | 481.2 | 434.9 | 481.2 | 391.5 | 394.3 | 404.4 | 421.2 | top, top shield |  |
| 4 | Premier High Warlord's Barricade (278469) | 476.7 |  |  |  | 476.7 | 417.4 | 476.7 | 388.4 | 390.5 | 397.9 | 416.7 | top, top shield |  |
| 5 | Premier High Warlord's Shield Wall (272591) | 474.7 |  |  |  | 474.7 | 415.1 | 474.7 | 385.9 | 388.3 | 401.6 | 413.8 | top, top shield |  |
| 6 | Evergreen Shield (279262) | 457.6 |  |  |  | 457.6 | 401.1 | 457.6 | 372.7 | 375.0 | 387.1 | 398.8 | top, top shield, guide |  |
| 7 | The Immovable Object (19321) | 419.9 |  |  |  | 419.9 | 367.9 | 419.9 | 339.8 | 343.8 | 372.0 | 385.0 | top, top shield |  |
| 8 | Draconian Deflector (12602) | 413.6 |  |  |  | 413.6 | 350.0 | 413.6 | 339.6 | 324.3 | 348.6 | 386.9 | top, top shield |  |
| 9 | Darrowshire Strongguard (14002) | 405.3 |  |  |  | 405.3 | 350.1 | 405.3 | 330.4 | 325.4 | 342.6 | 368.6 | top, top shield |  |
| 10 | Skullflame Shield (1168) | 390.2 | 12.1 |  |  | 402.3 | 355.3 | 402.3 | 327.1 | 330.1 | 345.0 | 352.0 | top, top shield, guide |  |
| 11 | Masterwork Shield of Blocking (10271, suffix 1678) | 308.7 |  |  |  | 308.7 | 272.8 | 308.7 | 297.3 | 266.0 | 305.3 | 396.8 | top, top shield |  |
| 12 | Hyperion Shield of Blocking (10367, suffix 1677) | 308.7 |  |  |  | 308.7 | 272.8 | 308.7 | 297.3 | 266.0 | 305.3 | 396.8 | top, top shield |  |
| 13 | Exalted Shield of Blocking (14982, suffix 1677) | 308.7 |  |  |  | 308.7 | 272.8 | 308.7 | 297.3 | 266.0 | 305.3 | 396.8 | top, top shield |  |
| 14 | Mercurial Guard of Blocking (10158, suffix 1677) | 303.6 |  |  |  | 303.6 | 268.3 | 303.6 | 293.2 | 261.8 | 300.6 | 392.0 | top, top shield |  |
| 15 | Husk of Nerub'enkan (13529) | 390.4 |  |  |  | 390.4 | 341.0 | 390.4 | 317.2 | 317.9 | 329.7 | 348.1 | top |  |
| 16 | Sacred Protector (16998) | 390.3 |  |  |  | 390.3 | 341.6 | 390.3 | 317.6 | 319.4 | 325.8 | 341.3 | top |  |
| 17 | Raptorscale Bulwark (280014) | 389.9 |  |  |  | 389.9 | 340.9 | 389.9 | 318.9 | 321.0 | 337.5 | 365.6 | top |  |
| 18 | Barrier Shield (18499) | 352.5 |  |  |  | 352.5 | 311.0 | 352.5 | 307.2 | 294.9 | 336.8 | 388.7 | top |  |
| 19 | Antique Bulwark (281637) | 387.9 |  |  |  | 387.9 | 328.9 | 387.9 | 318.8 | 306.2 | 325.1 | 358.0 | top |  |
| 20 | Draconian Aegis of the Legion (22336) | 386.9 |  |  |  | 386.9 | 339.9 | 386.9 | 313.5 | 316.3 | 329.8 | 338.2 | top |  |
| 21 | Intricately Runed Shield (18696) | 383.9 |  |  |  | 383.9 | 337.5 | 383.9 | 310.2 | 314.4 | 342.4 | 353.5 | top |  |
| 22 | Bloodfur Bulwark (280063) | 353.8 |  |  |  | 353.8 | 310.3 | 353.8 | 310.1 | 296.2 | 330.0 | 382.8 | top |  |
| 23 | Rattlecage Buckler (14528) | 382.3 |  |  |  | 382.3 | 336.6 | 382.3 | 311.2 | 313.3 | 320.9 | 335.8 | top |  |
| 24 | Argent Defender (13243) | 381.2 |  |  |  | 381.2 | 333.3 | 381.2 | 308.5 | 310.9 | 322.9 | 332.0 | top |  |
| 25 | Triumphant Shield of Agility (15687, suffix 358) | 375.8 |  |  |  | 375.8 | 317.0 | 375.8 | 304.4 | 303.7 | 319.6 | 359.9 | top |  |
| 25 | Triumphant Shield of the Monkey (15687, suffix 614) | 380.3 |  |  |  | 380.3 | 323.5 | 380.3 | 309.3 | 308.8 | 321.6 | 353.6 | top |  |
| 26 | Avalanchion's Stony Hide (18673) | 379.8 |  |  |  | 379.8 | 331.9 | 379.8 | 308.0 | 310.8 | 329.1 | 340.4 | top |  |
| 27 | Dreadguard's Protector (18756) | 379.4 |  |  |  | 379.4 | 334.1 | 379.4 | 307.4 | 310.4 | 324.5 | 332.5 | top |  |
| 30 | Plague Defiled Buckler (276456) | 376.6 |  |  |  | 376.6 | 331.7 | 376.6 | 305.3 | 309.1 | 320.1 | 330.9 | top |  |
| 31 | Crest of Supremacy (10835) | 376.4 |  |  |  | 376.4 | 319.6 | 376.4 | 308.9 | 300.6 | 314.7 | 353.9 | top |  |
| 33 | Observer's Shield (18485) | 374.9 |  |  |  | 374.9 | 341.3 | 374.9 | 304.3 | 306.7 | 312.7 | 328.6 | top |  |
| 34 | Petrified Bark Shield (18352) | 371.9 |  |  |  | 371.9 | 329.2 | 371.9 | 298.9 | 305.3 | 333.9 | 345.8 | top |  |
| 37 | Demon Guard of Blocking (10366, suffix 1675) | 307.9 |  |  |  | 307.9 | 271.9 | 307.9 | 284.6 | 261.8 | 294.1 | 364.0 | top |  |
| 40 | Heroic Guard of Blocking (15887, suffix 1675) | 303.2 |  |  |  | 303.2 | 267.8 | 303.2 | 280.8 | 258.0 | 290.4 | 360.3 | top |  |
| 94 | High Councillor's Scepter of Agility (15941, suffix 358) | 34.8 |  |  |  | 34.8 | 17.3 | 34.8 | 30.2 | 26.1 | 27.2 | 61.0 | top held |  |
| 94 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 39.3 |  |  |  | 39.3 | 23.8 | 39.3 | 35.0 | 31.2 | 29.2 | 54.7 | top held |  |
| 95 | Master's Rod of Agility (15942, suffix 358) | 34.8 |  |  |  | 34.8 | 17.3 | 34.8 | 30.2 | 26.1 | 27.2 | 61.0 | top held |  |
| 95 | Master's Rod of the Monkey (15942, suffix 614) | 39.3 |  |  |  | 39.3 | 23.8 | 39.3 | 35.0 | 31.2 | 29.2 | 54.7 | top held |  |
| 96 | Eternal Rod of Agility (15989, suffix 358) | 34.8 |  |  |  | 34.8 | 17.3 | 34.8 | 30.2 | 26.1 | 27.2 | 61.0 | top held |  |
| 96 | Eternal Rod of the Monkey (15989, suffix 614) | 39.3 |  |  |  | 39.3 | 23.8 | 39.3 | 35.0 | 31.2 | 29.2 | 54.7 | top held |  |
| 97 | Elegant Scepter of Agility (15940, suffix 267) | 32.6 |  |  |  | 32.6 | 16.2 | 32.6 | 28.3 | 24.4 | 25.5 | 57.2 | top held |  |
| 97 | Elegant Scepter of the Monkey (15940, suffix 611) | 35.7 |  |  |  | 35.7 | 21.6 | 35.7 | 31.8 | 28.3 | 26.6 | 49.7 | top held |  |
| 98 | Bonecaster's Star of Agility (15986, suffix 267) | 32.6 |  |  |  | 32.6 | 16.2 | 32.6 | 28.3 | 24.4 | 25.5 | 57.2 | top held |  |
| 98 | Bonecaster's Star of the Monkey (15986, suffix 611) | 35.7 |  |  |  | 35.7 | 21.6 | 35.7 | 31.8 | 28.3 | 26.6 | 49.7 | top held |  |
| 99 | Astral Orb of Agility (15987, suffix 267) | 32.6 |  |  |  | 32.6 | 16.2 | 32.6 | 28.3 | 24.4 | 25.5 | 57.2 | top held |  |
| 99 | Astral Orb of the Monkey (15987, suffix 611) | 35.7 |  |  |  | 35.7 | 21.6 | 35.7 | 31.8 | 28.3 | 26.6 | 49.7 | top held |  |
| 100 | Resplendent Orb of Agility (15988, suffix 267) | 32.6 |  |  |  | 32.6 | 16.2 | 32.6 | 28.3 | 24.4 | 25.5 | 57.2 | top held |  |
| 100 | Resplendent Orb of the Monkey (15988, suffix 611) | 35.7 |  |  |  | 35.7 | 21.6 | 35.7 | 31.8 | 28.3 | 26.6 | 49.7 | top held |  |
| 101 | Mystical Orb of Agility (15938, suffix 212) | 30.4 |  |  |  | 30.4 | 15.1 | 30.4 | 26.4 | 22.8 | 23.8 | 53.4 | top held |  |
| 102 | Councillor's Scepter of Agility (15939, suffix 212) | 30.4 |  |  |  | 30.4 | 15.1 | 30.4 | 26.4 | 22.8 | 23.8 | 53.4 | top held |  |
| 102 | Councillor's Scepter of the Monkey (15939, suffix 608) | 32.1 |  |  |  | 32.1 | 19.4 | 32.1 | 28.6 | 25.5 | 23.9 | 44.8 | top held |  |
| 104 | Arachnidian Branch of Agility (15985, suffix 212) | 30.4 |  |  |  | 30.4 | 15.1 | 30.4 | 26.4 | 22.8 | 23.8 | 53.4 | top held |  |
| 104 | Arachnidian Branch of the Monkey (15985, suffix 608) | 32.1 |  |  |  | 32.1 | 19.4 | 32.1 | 28.6 | 25.5 | 23.9 | 44.8 | top held |  |
| 105 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 32.1 |  |  |  | 32.1 | 19.4 | 32.1 | 28.6 | 25.5 | 23.9 | 44.8 | top held |  |
| 107 | Tome of Knowledge (13385) | 34.2 |  |  |  | 34.2 | 23.7 | 34.2 | 31.6 | 28.6 | 23.7 | 46.9 | top held |  |
| 112 | Premier High Warlord's Tome of Destruction (272685) | 35.4 |  |  |  | 35.4 | 30.3 | 35.4 | 34.1 | 31.9 | 21.7 | 32.3 | top held |  |
| 113 | Despair's End (278405) | 28.9 |  |  |  | 28.9 | 25.0 | 28.9 | 28.1 | 26.2 | 16.5 | 26.9 | top held |  |
| 114 | Tome of the Darkspear Prophecy (272087) | 28.7 |  |  |  | 28.7 | 23.8 | 28.7 | 27.3 | 25.5 | 18.1 | 25.5 | top held |  |
| 115 | Ancient Cornerstone Grimoire (17067) | 22.8 | 2.2 |  |  | 25.0 | 23.8 | 25.0 | 25.0 | 23.8 | 15.2 | 25.6 | top held |  |
| 132 | Furbolg Medicine Pouch (16768) | 14.0 |  |  |  | 14.0 | 10.8 | 14.0 | 13.0 | 12.0 | 9.6 | 11.6 | unvalued: unmodelled use |  |
| 156 | Testament of Hope (13315) | 2.0 |  |  |  | 2.0 | 2.3 | 2.0 | 2.1 | 2.1 | 2.0 | 2.6 | unvalued: unmodelled use |  |
| 164 | Lapidis Tankard of Tidesippe (4696) | -30.5 |  |  |  | -30.5 | -13.3 | -30.5 | -25.7 | -21.9 | -25.6 | -52.6 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

