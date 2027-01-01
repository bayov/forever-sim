# Shortlist: shaman_warden_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ede3d712b5a7d898df29`, in 4m51s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.5% (above 8% hit), Defense 386.0 (below 440 Defense), miss+dodge+parry+block 66.8% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 408.0 (below 440 Defense), miss+dodge+parry+block 66.2% (below uncrushable).

Weights per point (the six largest):

- current: Parry 27.3906, Dodge 25.8628, Block 9.2660, MeleeHaste 7.7339, Crit 4.9316, Defense 4.1286
- below 8% hit: Parry 22.3550, Dodge 22.1046, Hit 15.2663, Block 7.9637, Crit 6.2741, Expertise 4.7514
- above 8% hit: Parry 27.3906, Dodge 25.8628, Block 9.2660, MeleeHaste 7.7339, Crit 4.9316, Defense 4.1286
- below 440 Defense: Parry 8.1981, Crit 6.8654, Dodge 6.7487, Block -6.7421, Expertise 5.8978, MeleeHaste 3.9604
- above 440 Defense: Parry 13.7963, Dodge 11.7049, Crit 4.3050, MeleeHaste 3.4676, Block -3.0216, Expertise 2.2014
- below uncrushable: Parry 35.0334, Dodge 34.0492, Block 15.0535, MeleeHaste 6.7758, Defense 4.5088, Crit 3.9874
- above uncrushable: Parry 35.6958, Dodge 35.1922, Block 13.4393, Crit 4.8130, MeleeHaste 4.6097, Defense 4.2676

## head (48 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 133.5 |  |  |  | 133.5 | 142.4 | 133.5 | 90.4 | 97.7 | 127.9 | 140.1 | top, current |  |
| 2 | Mask of the Dreadmother (278936) | 132.1 |  |  |  | 132.1 | 121.0 | 132.1 | 89.4 | 90.5 | 127.3 | 128.1 | top |  |
| 3 | Howling Peak Helm (279515) | 125.4 |  |  |  | 125.4 | 115.6 | 125.4 | 85.7 | 91.6 | 117.5 | 126.9 | top |  |
| 4 | Roostkeeper's Visage (278273) | 118.4 |  |  |  | 118.4 | 114.9 | 118.4 | 90.5 | 84.1 | 107.7 | 100.4 | top |  |
| 5 | Helm of Narv (2245) | 118.0 |  |  |  | 118.0 | 110.8 | 118.0 | 86.9 | 91.5 | 105.9 | 109.5 | top, guide |  |
| 6 | Hood of Fractured Halls (278972) | 92.0 |  |  |  | 92.0 | 111.1 | 92.0 | 63.8 | 69.0 | 87.8 | 95.3 | top |  |
| 7 | Outlaw's Collar (279253) | 110.6 |  |  |  | 110.6 | 104.2 | 110.6 | 82.4 | 84.9 | 101.5 | 109.7 | top |  |
| 8 | Beaststalker's Cap (16677) | 106.5 |  |  | 3.5 | 110.1 | 101.4 | 110.1 | 77.6 | 80.6 | 100.9 | 106.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Mask of Festering Madness (278237) | 98.3 |  |  |  | 98.3 | 108.7 | 98.3 | 66.5 | 73.4 | 97.9 | 109.6 | top |  |
| 10 | Spiritcaller Headdress (280963) | 91.7 |  |  | 1.0 | 92.7 | 108.9 | 92.7 | 77.6 | 74.5 | 76.5 | 69.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 11 | Dinofrill Casque (280019) | 106.2 |  |  |  | 106.2 | 101.0 | 106.2 | 80.5 | 81.7 | 95.9 | 100.6 | top, guide |  |
| 12 | Shapeshifter's Helm (270117) | 99.6 |  |  |  | 99.6 | 89.3 | 99.6 | 62.3 | 64.6 | 99.5 | 105.2 | top |  |
| 13 | Triumphant Skullcap of Agility (15684, suffix 370) | 84.3 |  |  |  | 84.3 | 76.7 | 84.3 | 54.8 | 60.0 | 87.8 | 100.6 | top |  |
| 13 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 95.1 |  |  |  | 95.1 | 88.4 | 95.1 | 67.7 | 71.8 | 88.7 | 94.5 | top |  |
| 14 | Helm of the Murkwatch (278417) | 86.1 |  |  |  | 86.1 | 100.6 | 86.1 | 68.4 | 65.2 | 67.4 | 61.4 | top |  |
| 15 | Masterwork Circlet of Agility (10272, suffix 370) | 83.9 |  |  |  | 83.9 | 76.2 | 83.9 | 54.4 | 59.7 | 87.5 | 100.3 | top |  |
| 15 | Masterwork Circlet of the Monkey (10272, suffix 635) | 91.3 |  |  |  | 91.3 | 85.0 | 91.3 | 65.1 | 69.0 | 85.0 | 90.4 | top |  |
| 16 | Thaloruun, Crown of the Wild King (278488) | 94.3 |  |  |  | 94.3 | 94.7 | 94.3 | 77.2 | 74.8 | 90.3 | 99.3 | top |  |
| 17 | Backwood Helm (18421) | 99.1 |  |  |  | 99.1 | 91.9 | 99.1 | 71.5 | 70.3 | 91.0 | 98.0 | top, guide |  |
| 18 | Black Dragonscale Helm (252605) | 95.7 |  |  |  | 95.7 | 90.0 | 95.7 | 66.4 | 67.1 | 90.0 | 98.6 | top |  |
| 19 | Spiritcaller Crown (280957) | 90.6 |  |  | 3.9 | 94.5 | 97.2 | 94.5 | 83.9 | 79.3 | 77.6 | 71.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Mercurial Circlet of Agility (10160, suffix 369) | 81.5 |  |  |  | 81.5 | 74.1 | 81.5 | 53.0 | 58.1 | 84.9 | 97.2 | top |  |
| 20 | Mercurial Circlet of the Monkey (10160, suffix 635) | 90.8 |  |  |  | 90.8 | 84.5 | 90.8 | 64.7 | 68.6 | 84.6 | 90.1 | top |  |
| 21 | Magnificent Helmet of Agility (15670, suffix 369) | 81.1 |  |  |  | 81.1 | 73.7 | 81.1 | 52.6 | 57.7 | 84.5 | 96.8 | top |  |
| 22 | Starsong Circlet (278457) | 68.6 |  |  |  | 68.6 | 96.7 | 68.6 | 56.6 | 55.4 | 56.4 | 50.8 | top |  |
| 23 | Helmet of Ten Storms (16947) | 96.3 |  |  |  | 96.3 | 94.8 | 96.3 | 79.8 | 72.4 | 75.8 | 70.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Savage Gladiator Helm (11729) | 93.6 |  |  | 2.6 | 96.2 | 91.1 | 96.2 | 72.9 | 75.7 | 85.2 | 86.4 | top, guide |  |
| 25 | Warbear Helm (252485) | 96.2 |  |  |  | 96.2 | 90.0 | 96.2 | 70.8 | 75.6 | 86.0 | 89.0 | top |  |
| 26 | Impenetrable Helmet of Agility (15664, suffix 368) | 78.7 |  |  |  | 78.7 | 71.6 | 78.7 | 51.2 | 56.1 | 81.9 | 93.7 | top |  |
| 27 | Engraved Helm of Agility (10235, suffix 368) | 78.3 |  |  |  | 78.3 | 71.2 | 78.3 | 50.8 | 55.7 | 81.5 | 93.4 | top |  |
| 28 | Shadowcraft Cap (16707) | 86.1 |  |  | 3.1 | 89.3 | 79.6 | 89.3 | 60.5 | 63.2 | 84.4 | 92.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Mask of the Unforgiven (13404) | 63.6 |  |  |  | 63.6 | 91.3 | 63.6 | 48.2 | 43.5 | 57.5 | 54.1 | top |  |
| 32 | Dreamcaller's Visage (278206) | 89.5 |  |  |  | 89.5 | 84.1 | 89.5 | 69.8 | 64.3 | 68.7 | 62.6 | top |  |
| 33 | Spiritcaller Helmet (280951) | 87.6 |  |  | 1.3 | 89.0 | 82.0 | 89.0 | 68.4 | 59.8 | 68.5 | 63.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Phantomspeaker Mask (278450) | 89.0 |  |  |  | 89.0 | 85.4 | 89.0 | 71.9 | 64.5 | 68.7 | 63.7 | top |  |
| 45 | Face of The Five Thunders (227021) | 80.1 |  |  | 3.1 | 83.2 | 82.6 | 83.2 | 70.6 | 65.7 | 67.1 | 62.7 | top |  |
| 50 | Coif of The Five Thunders (227002) | 76.8 |  |  | 3.1 | 79.9 | 81.3 | 79.9 | 68.1 | 63.3 | 65.2 | 60.2 | set partner |  |
| 53 | Crown of Tyranny (13359) | 78.3 |  |  |  | 78.3 | 80.3 | 78.3 | 69.2 | 68.4 | 63.1 | 58.0 | top |  |
| 58 | Crown of The Five Thunders (227013) | 76.2 |  |  | 3.1 | 79.3 | 76.1 | 79.3 | 65.2 | 57.7 | 62.0 | 57.9 | set partner |  |
| 63 | Coif of Elements (16667) | 68.1 |  |  | 3.7 | 71.8 | 68.1 | 71.8 | 56.4 | 52.4 | 56.7 | 52.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Defias Enforcer's Mask (287019) | 46.6 |  |  |  | 46.6 | 49.9 | 46.6 | 44.0 | 40.7 | 36.1 | 32.7 | unvalued: set not in the sim |  |
| 112 | Wildheart Cowl (16720) | 44.1 |  |  | 4.7 | 48.9 | 43.7 | 48.9 | 36.2 | 31.4 | 37.6 | 35.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Mask (16698) | 44.5 |  |  | 3.7 | 48.3 | 44.0 | 48.3 | 35.9 | 33.7 | 36.9 | 34.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Crown (16693) | 40.8 |  |  | 3.7 | 44.6 | 39.8 | 44.6 | 32.1 | 29.1 | 33.5 | 31.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Crown (16686) | 37.6 |  |  | 3.7 | 41.3 | 39.5 | 41.3 | 31.3 | 31.4 | 32.2 | 29.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | The Postmaster's Band (13390) | 37.9 |  |  | 2.1 | 40.0 | 36.5 | 40.0 | 29.2 | 27.1 | 30.5 | 28.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 7.1 |  |  |  | 7.1 | 7.2 | 7.1 | 6.1 | 5.6 | 5.8 | 5.1 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (41 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 65.8 |  |  |  | 65.8 | 56.6 | 65.8 | 28.4 | 33.5 | 78.9 | 83.1 | top, guide |  |
| 2 | Oath of Elune (278538) | 74.7 |  |  |  | 74.7 | 67.0 | 74.7 | 40.7 | 45.2 | 78.5 | 76.6 | top, current | yes |
| 3 | Evil Eye Pendant (18381) | 57.4 |  |  |  | 57.4 | 49.3 | 57.4 | 30.9 | 32.5 | 64.9 | 71.7 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 53.0 |  |  |  | 53.0 | 47.0 | 53.0 | 32.8 | 38.5 | 55.8 | 65.6 | top, guide |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 42.9 |  |  |  | 42.9 | 36.6 | 42.9 | 15.7 | 23.1 | 54.1 | 60.3 | top |  |
| 5 | Prismatic Pendant of the Defender (12048, suffix 990423) | 35.8 |  |  |  | 35.8 | 32.7 | 35.8 | 24.5 | 24.0 | 32.9 | 30.7 | top |  |
| 5 | Prismatic Pendant of the Monkey (12048, suffix 612) | 35.5 |  |  |  | 35.5 | 31.5 | 35.5 | 22.5 | 26.1 | 35.5 | 40.7 | top |  |
| 6 | Hunter's Trophy (278980) | 38.9 |  |  |  | 38.9 | 58.9 | 38.9 | 24.6 | 28.5 | 38.8 | 44.5 | top |  |
| 7 | Jungle Necklace of Eluding (12046, suffix 1769) | 41.0 |  |  |  | 41.0 | 35.0 | 41.0 | 14.7 | 21.8 | 51.9 | 57.5 | top |  |
| 7 | Jungle Necklace of the Defender (12046, suffix 990424) | 34.3 |  |  |  | 34.3 | 31.3 | 34.3 | 23.4 | 22.8 | 31.8 | 29.7 | top |  |
| 8 | Verek's Collar (11755) | 49.9 |  |  |  | 49.9 | 44.1 | 49.9 | 23.0 | 27.5 | 56.8 | 56.5 | top, guide |  |
| 9 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 39.1 |  |  |  | 39.1 | 33.4 | 39.1 | 13.7 | 20.5 | 49.6 | 54.7 | top |  |
| 10 | Swamp Pendant of Eluding (12045, suffix 1767) | 39.1 |  |  |  | 39.1 | 33.4 | 39.1 | 13.7 | 20.5 | 49.6 | 54.7 | top |  |
| 11 | Medallion of Grand Marshal Morris (13091) | 51.5 |  |  |  | 51.5 | 45.6 | 51.5 | 30.8 | 28.0 | 52.8 | 49.7 | top |  |
| 12 | Arctic Pendant of Eluding (12044, suffix 1764) | 37.2 |  |  |  | 37.2 | 31.8 | 37.2 | 12.7 | 19.3 | 47.4 | 51.9 | top |  |
| 13 | Scout's Medallion (19534) | 43.1 |  |  |  | 43.1 | 38.0 | 43.1 | 26.5 | 31.1 | 44.4 | 51.8 | top |  |
| 14 | Horn of Ve'han (275736) | 35.3 |  |  |  | 35.3 | 51.6 | 35.3 | 22.9 | 21.9 | 33.5 | 31.3 | top |  |
| 15 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 16 | Vermilion Necklace of Eluding (12027, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 16 | Vermilion Necklace of the Defender (12027, suffix 990424) | 34.3 |  |  |  | 34.3 | 31.3 | 34.3 | 23.4 | 22.8 | 31.8 | 29.7 | top |  |
| 16 | Vermilion Necklace of the Monkey (12027, suffix 611) | 33.6 |  |  |  | 33.6 | 29.9 | 33.6 | 21.5 | 24.8 | 33.3 | 37.9 | top |  |
| 17 | Obsidian Pendant of Eluding (12035, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 18 | Granite Necklace of Eluding (12036, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 18 | Granite Necklace of the Defender (12036, suffix 990424) | 34.3 |  |  |  | 34.3 | 31.3 | 34.3 | 23.4 | 22.8 | 31.8 | 29.7 | top |  |
| 18 | Granite Necklace of the Monkey (12036, suffix 611) | 33.6 |  |  |  | 33.6 | 29.9 | 33.6 | 21.5 | 24.8 | 33.3 | 37.9 | top |  |
| 19 | Great Bear's Mark (278323) | 47.1 |  |  |  | 47.1 | 47.9 | 47.1 | 38.5 | 34.2 | 42.9 | 40.0 | top |  |
| 20 | Skywarden Pendant (278298) | 35.9 |  |  |  | 35.9 | 47.6 | 35.9 | 23.3 | 25.9 | 37.5 | 44.7 | top |  |
| 21 | Vanadium Talisman of Eluding (12024, suffix 1757) | 33.5 |  |  |  | 33.5 | 28.5 | 33.5 | 10.7 | 16.8 | 43.0 | 46.3 | top |  |
| 22 | Selenium Chain of Eluding (12025, suffix 1757) | 33.5 |  |  |  | 33.5 | 28.5 | 33.5 | 10.7 | 16.8 | 43.0 | 46.3 | top |  |
| 23 | Marble Necklace of Eluding (12034, suffix 1757) | 33.5 |  |  |  | 33.5 | 28.5 | 33.5 | 10.7 | 16.8 | 43.0 | 46.3 | top |  |
| 24 | Locket of Forbidden Love (279498) | 41.2 |  |  |  | 41.2 | 44.1 | 41.2 | 37.7 | 33.5 | 38.9 | 44.6 | top |  |
| 25 | Onyxia Tooth Pendant (18404) | 29.9 |  |  |  | 29.9 | 43.9 | 29.9 | 23.4 | 22.9 | 28.4 | 32.3 | top |  |
| 26 | Scout's Medallion (19535) | 34.5 |  |  |  | 34.5 | 30.4 | 34.5 | 21.2 | 24.9 | 35.5 | 41.5 | top |  |
| 28 | Artifact Seeker's Pendant (277202) | 37.8 |  |  |  | 37.8 | 34.5 | 37.8 | 26.2 | 29.3 | 35.5 | 38.6 | top |  |
| 29 | Mark of Captivity (287024) | 38.3 |  |  |  | 38.3 | 34.9 | 38.3 | 25.6 | 24.7 | 36.2 | 33.9 | top |  |
| 30 | Gorget of Remorse (278475) | 24.1 |  |  |  | 24.1 | 36.9 | 24.1 | 26.7 | 24.8 | 19.3 | 17.7 | top |  |
| 31 | Woven Ivy Necklace (19159) | 33.1 |  |  |  | 33.1 | 29.8 | 33.1 | 21.9 | 24.9 | 32.6 | 36.6 | top |  |
| 32 | Shockseed Amulet (278546) | 31.4 |  |  |  | 31.4 | 33.2 | 31.4 | 29.1 | 26.6 | 26.1 | 24.8 | top |  |
| 34 | Whisperchain Amulet (278453) | 30.6 |  |  |  | 30.6 | 32.5 | 30.6 | 29.2 | 26.9 | 25.2 | 24.7 | top |  |
| 43 | Eskhandar's Collar (18205) | 24.8 |  |  | 1.3 | 26.2 | 26.7 | 26.2 | 24.3 | 22.6 | 20.8 | 20.5 | top |  |
| 75 | Lei of Lilies (1315) | 16.6 |  |  |  | 16.6 | 12.8 | 16.6 | 10.9 | 8.2 | 11.3 | 10.6 | unvalued: unmodelled use |  |

## shoulder (44 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 120.6 |  |  |  | 120.6 | 110.0 | 120.6 | 80.4 | 80.3 | 116.9 | 116.4 | top, current |  |
| 2 | Darkspear Epaulets (272106) | 108.8 |  |  |  | 108.8 | 101.8 | 108.8 | 77.7 | 80.7 | 105.9 | 117.4 | top, guide |  |
| 3 | Spaulders of the King's Hunt (278410) | 101.6 |  |  |  | 101.6 | 111.5 | 101.6 | 71.6 | 75.1 | 93.5 | 98.8 | top |  |
| 4 | Defiler's Chain Pauldrons (20158) | 106.1 |  |  | 5.0 | 111.1 | 103.6 | 111.1 | 79.2 | 83.4 | 102.4 | 108.2 | top, guide |  |
| 5 | Skullforged Pauldrons (278925) | 104.4 |  |  |  | 104.4 | 96.9 | 104.4 | 71.9 | 75.9 | 97.9 | 105.2 | top |  |
| 6 | Darkspear Pauldrons (272105) | 90.4 |  |  |  | 90.4 | 83.1 | 90.4 | 61.9 | 66.1 | 90.9 | 104.1 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 91.2 |  |  | 5.0 | 96.1 | 90.2 | 96.1 | 70.5 | 74.4 | 90.5 | 96.2 | top |  |
| 8 | Defiler's Mail Pauldrons (20203) | 90.9 |  |  | 5.0 | 95.9 | 89.8 | 95.9 | 71.4 | 70.6 | 83.1 | 83.5 | top |  |
| 9 | Doomwarden Spaulders (278987) | 94.6 |  |  |  | 94.6 | 93.8 | 94.6 | 74.6 | 67.7 | 85.7 | 79.3 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 87.2 |  |  |  | 87.2 | 80.2 | 87.2 | 59.2 | 63.6 | 84.9 | 93.4 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 84.6 |  |  | 5.0 | 89.5 | 84.8 | 89.5 | 66.9 | 69.4 | 80.3 | 82.4 | top |  |
| 12 | Bone Golem Shoulders (18686) | 84.8 |  |  |  | 84.8 | 78.4 | 84.8 | 58.2 | 61.8 | 80.5 | 87.1 | top, guide |  |
| 13 | Pauldrons of the Hollow God (278431) | 65.0 |  |  |  | 65.0 | 86.9 | 65.0 | 52.4 | 50.6 | 51.7 | 46.8 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 73.1 |  |  |  | 73.1 | 65.8 | 73.1 | 47.2 | 52.9 | 74.3 | 84.8 | top |  |
| 15 | Spaulders of Lost Paths (278421) | 75.5 |  |  |  | 75.5 | 84.6 | 75.5 | 52.1 | 56.5 | 72.8 | 80.0 | top |  |
| 16 | Spiritcaller Spaulders (280956) | 76.4 |  |  | 3.9 | 80.3 | 84.6 | 80.3 | 73.7 | 68.0 | 65.6 | 60.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Shadowcraft Spaulders (16708) | 69.2 |  |  | 3.1 | 72.3 | 68.4 | 72.3 | 47.7 | 53.1 | 73.6 | 83.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Beaststalker's Mantle (16679) | 79.3 |  |  | 3.5 | 82.9 | 77.0 | 82.9 | 60.9 | 61.4 | 73.1 | 74.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Spiritcaller Mantle (280962) | 79.6 |  |  | 1.0 | 80.5 | 80.6 | 80.5 | 68.8 | 64.5 | 64.6 | 60.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Golem Fitted Pauldrons (22212) | 80.0 |  |  |  | 80.0 | 74.9 | 80.0 | 57.9 | 60.6 | 72.2 | 75.0 | top |  |
| 21 | Spaulders of the Unseen (13116) | 68.1 |  |  |  | 68.1 | 61.2 | 68.1 | 43.3 | 48.6 | 69.6 | 79.8 | top |  |
| 22 | Masterwork Pauldrons of Agility (10274, suffix 363) | 68.2 |  |  |  | 68.2 | 62.6 | 68.2 | 45.4 | 49.0 | 70.0 | 79.1 | top |  |
| 23 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 68.2 |  |  |  | 68.2 | 62.6 | 68.2 | 45.4 | 49.0 | 70.0 | 79.1 | top |  |
| 24 | Mercurial Pauldrons of Agility (10163, suffix 363) | 67.8 |  |  |  | 67.8 | 62.1 | 67.8 | 45.0 | 48.6 | 69.6 | 78.7 | top |  |
| 25 | Twin Fang Mantle (278660) | 76.1 |  |  |  | 76.1 | 78.6 | 76.1 | 53.9 | 57.6 | 70.7 | 75.1 | top |  |
| 26 | Magnificent Shoulders of Agility (15677, suffix 363) | 67.3 |  |  |  | 67.3 | 61.6 | 67.3 | 44.6 | 48.3 | 69.2 | 78.4 | top |  |
| 27 | Gravesilk Mantle (278942) | 78.3 |  |  |  | 78.3 | 74.9 | 78.3 | 61.9 | 58.5 | 60.8 | 55.1 | top |  |
| 28 | Demondash Spaulders (18320) | 78.1 |  |  |  | 78.1 | 73.5 | 78.1 | 57.1 | 59.8 | 72.5 | 76.3 | top |  |
| 29 | Spiritcaller Epaulets (280944) | 75.3 |  |  | 1.3 | 76.7 | 72.7 | 76.7 | 60.7 | 55.8 | 60.1 | 55.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Pauldrons of The Five Thunders (227003) | 58.3 |  |  | 3.1 | 61.4 | 75.9 | 61.4 | 51.0 | 49.6 | 49.9 | 45.5 | top |  |
| 33 | Spiritcaller Spaulders (273934) | 66.5 |  |  | 3.9 | 70.3 | 74.2 | 70.3 | 64.9 | 59.7 | 57.5 | 52.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 35 | Savage Gladiator Shoulders (277117) | 54.5 |  |  | 2.6 | 57.1 | 71.6 | 57.1 | 48.1 | 47.3 | 46.3 | 42.0 | set partner |  |
| 39 | Spiritcaller Mantle (276540) | 69.1 |  |  | 1.0 | 70.1 | 70.3 | 70.1 | 60.3 | 56.2 | 56.2 | 52.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 47 | Spiritcaller Epaulets (273938) | 65.5 |  |  | 1.3 | 66.8 | 63.3 | 66.8 | 52.9 | 48.7 | 52.4 | 48.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Spaulders of The Five Thunders (227019) | 57.4 |  |  | 3.1 | 60.5 | 64.4 | 60.5 | 56.0 | 51.0 | 48.8 | 44.3 | set partner |  |
| 57 | Pauldrons of Elements (16669) | 60.4 |  |  | 3.7 | 64.2 | 62.6 | 64.2 | 51.6 | 48.7 | 51.3 | 46.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Stormshroud Shoulders (15058) | 62.5 |  |  | 0.5 | 63.0 | 59.7 | 63.0 | 40.0 | 42.3 | 63.3 | 62.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 62 | Mantle of The Five Thunders (227011) | 58.8 |  |  | 3.1 | 61.9 | 58.5 | 61.9 | 49.1 | 45.0 | 48.6 | 44.4 | set partner |  |
| 107 | Wildheart Spaulders (16718) | 38.0 |  |  | 4.7 | 42.7 | 40.0 | 42.7 | 33.0 | 30.9 | 33.5 | 31.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Mantle (16701) | 36.7 |  |  | 3.7 | 40.4 | 38.9 | 40.4 | 32.1 | 32.6 | 32.0 | 29.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Defias Enforcer's Shoulderpads (276741) | 37.4 |  |  |  | 37.4 | 37.4 | 37.4 | 32.4 | 31.1 | 29.8 | 27.6 | unvalued: set not in the sim |  |
| 140 | Magister's Mantle (16689) | 27.0 |  |  | 3.7 | 30.7 | 29.5 | 30.7 | 23.5 | 23.5 | 24.2 | 22.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Devout Mantle (16695) | 23.9 |  |  | 3.7 | 27.6 | 24.8 | 27.6 | 19.7 | 17.5 | 21.0 | 19.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 6.5 |  |  |  | 6.5 | 6.6 | 6.5 | 5.6 | 5.2 | 5.3 | 4.7 | unvalued: set not in the sim |  |

## back (42 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 75.2 |  |  |  | 75.2 | 66.0 | 75.2 | 37.6 | 47.2 | 85.1 | 94.5 | top, guide |  |
| 2 | Phantom Commander Cloak (278259) | 50.5 |  |  |  | 50.5 | 44.1 | 50.5 | 29.0 | 34.7 | 57.0 | 69.4 | top |  |
| 3 | Omenfur Pelt (278962) | 54.4 |  |  |  | 54.4 | 68.3 | 54.4 | 34.3 | 39.3 | 55.6 | 64.2 | top |  |
| 4 | Regent's Veil (278550) | 54.8 |  |  |  | 54.8 | 66.3 | 54.8 | 39.9 | 39.6 | 47.7 | 44.1 | top |  |
| 5 | Shadow Prowler's Cloak (22269) | 48.6 |  |  |  | 48.6 | 43.3 | 48.6 | 30.7 | 35.1 | 49.6 | 57.3 | top |  |
| 6 | Redoubt Cloak (18495) | 55.9 |  |  |  | 55.9 | 51.0 | 55.9 | 37.5 | 35.9 | 52.2 | 48.5 | top, guide |  |
| 7 | Cloak of the Verdant Conclave (278446) | 52.3 |  |  |  | 52.3 | 55.3 | 52.3 | 44.4 | 36.5 | 49.5 | 46.1 | top, current |  |
| 8 | Cloak of the Unerring (278412) | 40.7 |  |  |  | 40.7 | 53.3 | 40.7 | 29.7 | 32.0 | 37.8 | 40.0 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 51.0 |  |  |  | 51.0 | 46.7 | 51.0 | 34.4 | 37.8 | 48.0 | 52.3 | top |  |
| 10 | Blisterbane Wrap (12552) | 39.5 |  |  |  | 39.5 | 36.0 | 39.5 | 25.0 | 28.5 | 42.8 | 50.5 | top |  |
| 11 | Stalwart Cloak (272415) | 34.7 |  |  |  | 34.7 | 48.9 | 34.7 | 28.3 | 28.3 | 27.0 | 24.2 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 47.9 |  |  |  | 47.9 | 44.7 | 47.9 | 34.8 | 37.2 | 43.6 | 45.7 | top, guide |  |
| 13 | Cape of the Black Baron (13340) | 35.6 |  |  |  | 35.6 | 31.6 | 35.6 | 21.4 | 25.0 | 39.6 | 47.6 | top |  |
| 14 | Astral Veil (278539) | 29.8 |  |  |  | 29.8 | 45.6 | 29.8 | 23.8 | 24.0 | 23.7 | 22.0 | top |  |
| 15 | Dark Phantom Cape (13122) | 33.6 |  |  |  | 33.6 | 28.2 | 33.6 | 18.5 | 20.8 | 37.1 | 45.2 | top |  |
| 16 | Master's Cloak of Agility (10249, suffix 267) | 32.8 |  |  |  | 32.8 | 28.6 | 32.8 | 18.7 | 22.4 | 37.0 | 45.0 | top |  |
| 16 | Master's Cloak of the Defender (10249, suffix 990424) | 38.7 |  |  |  | 38.7 | 35.7 | 38.7 | 27.2 | 26.3 | 35.4 | 32.9 | top |  |
| 16 | Master's Cloak of the Monkey (10249, suffix 611) | 38.0 |  |  |  | 38.0 | 34.3 | 38.0 | 25.3 | 28.3 | 36.8 | 41.0 | top |  |
| 17 | Adventurer's Cape of Agility (10258, suffix 267) | 32.8 |  |  |  | 32.8 | 28.6 | 32.8 | 18.7 | 22.4 | 37.0 | 45.0 | top |  |
| 17 | Adventurer's Cape of the Defender (10258, suffix 990424) | 38.7 |  |  |  | 38.7 | 35.7 | 38.7 | 27.2 | 26.3 | 35.4 | 32.9 | top |  |
| 18 | Masterwork Cape of Agility (10267, suffix 267) | 32.8 |  |  |  | 32.8 | 28.6 | 32.8 | 18.7 | 22.4 | 37.0 | 45.0 | top |  |
| 18 | Masterwork Cape of the Defender (10267, suffix 990424) | 38.7 |  |  |  | 38.7 | 35.7 | 38.7 | 27.2 | 26.3 | 35.4 | 32.9 | top |  |
| 18 | Masterwork Cape of the Monkey (10267, suffix 611) | 38.0 |  |  |  | 38.0 | 34.3 | 38.0 | 25.3 | 28.3 | 36.8 | 41.0 | top |  |
| 19 | Supreme Cape of Agility (15437, suffix 267) | 32.8 |  |  |  | 32.8 | 28.6 | 32.8 | 18.7 | 22.4 | 37.0 | 45.0 | top |  |
| 19 | Supreme Cape of the Defender (15437, suffix 990424) | 38.7 |  |  |  | 38.7 | 35.7 | 38.7 | 27.2 | 26.3 | 35.4 | 32.9 | top |  |
| 19 | Supreme Cape of the Monkey (15437, suffix 611) | 38.0 |  |  |  | 38.0 | 34.3 | 38.0 | 25.3 | 28.3 | 36.8 | 41.0 | top |  |
| 20 | Mighty Cloak of Agility (10148, suffix 267) | 32.7 |  |  |  | 32.7 | 28.5 | 32.7 | 18.6 | 22.3 | 36.9 | 44.9 | top |  |
| 21 | Mercurial Cloak of Agility (10159, suffix 267) | 32.7 |  |  |  | 32.7 | 28.5 | 32.7 | 18.6 | 22.3 | 36.9 | 44.9 | top |  |
| 22 | Triumphant Cloak of Agility (15681, suffix 267) | 32.7 |  |  |  | 32.7 | 28.5 | 32.7 | 18.6 | 22.3 | 36.9 | 44.9 | top |  |
| 23 | Cloak of Warding (18413) | 44.7 |  |  |  | 44.7 | 42.3 | 44.7 | 32.0 | 28.7 | 42.2 | 38.7 | top |  |
| 24 | Decayer's Drape (278270) | 27.2 |  |  |  | 27.2 | 44.3 | 27.2 | 23.7 | 22.5 | 24.0 | 21.2 | top |  |
| 25 | Eskhandar's Pelt (18204) | 26.9 |  |  | 1.3 | 28.2 | 44.2 | 28.2 | 26.2 | 23.9 | 22.6 | 21.9 | top |  |
| 26 | Blackveil Cape (11626) | 32.7 |  |  |  | 32.7 | 28.1 | 32.7 | 18.8 | 21.4 | 36.3 | 43.8 | top |  |
| 27 | Predator's Shroud (287044) | 43.6 |  |  |  | 43.6 | 40.0 | 43.6 | 30.4 | 33.4 | 40.5 | 43.7 | top |  |
| 28 | The Emperor's New Cape (11930) | 43.5 |  |  |  | 43.5 | 39.9 | 43.5 | 30.6 | 33.4 | 39.4 | 41.8 | top, guide |  |
| 29 | Bloodmoon Cloak (12967) | 43.2 |  |  |  | 43.2 | 39.7 | 43.2 | 31.1 | 30.9 | 36.6 | 33.8 | top |  |
| 38 | Cloak of Wild Majesty (280205) | 40.3 |  |  |  | 40.3 | 31.9 | 40.3 | 28.0 | 26.4 | 31.1 | 26.6 | top |  |
| 46 | Cloak of the Tidemistress (276737) | 29.9 |  |  |  | 29.9 | 36.6 | 29.9 | 24.3 | 24.5 | 23.2 | 20.9 | top |  |
| 59 | Drape of the Black Thorn (278215) | 34.0 |  |  |  | 34.0 | 34.5 | 34.0 | 30.7 | 28.7 | 26.9 | 25.8 | top |  |
| 60 | Fel Cape (279269) | 34.0 |  |  |  | 34.0 | 34.0 | 34.0 | 30.1 | 28.2 | 26.2 | 24.9 | top |  |
| 63 | Chromatic Cloak (18509) | 29.6 |  |  |  | 29.6 | 32.0 | 29.6 | 29.0 | 25.7 | 24.5 | 23.7 | top |  |
| 64 | Drape of the Black March (278917) | 30.7 |  |  |  | 30.7 | 32.0 | 30.7 | 29.0 | 25.3 | 24.4 | 24.2 | top |  |

## chest (51 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 146.6 |  |  |  | 146.6 | 139.0 | 146.6 | 108.2 | 109.5 | 134.8 | 144.1 | top, current |  |
| 2 | Warhide Vest (278973) | 144.5 |  |  |  | 144.5 | 134.2 | 144.5 | 100.7 | 106.2 | 134.4 | 143.4 | top |  |
| 3 | Dreambound Husk (278429) | 136.8 |  |  |  | 136.8 | 125.9 | 136.8 | 92.8 | 92.2 | 134.3 | 134.4 | top |  |
| 4 | Wildfang Chainmail (278544) | 124.6 |  |  |  | 124.6 | 131.6 | 124.6 | 87.8 | 91.7 | 114.4 | 120.7 | top |  |
| 5 | Onyxia Scale Breastplate (15141) | 127.8 |  |  |  | 127.8 | 121.3 | 127.8 | 98.0 | 92.9 | 112.0 | 113.9 | top |  |
| 6 | Tunic of the Restless (278449) | 115.6 |  |  |  | 115.6 | 126.7 | 115.6 | 78.9 | 86.3 | 114.5 | 127.6 | top |  |
| 7 | Dawn Armor (252483) | 96.1 |  |  |  | 96.1 | 102.4 | 96.1 | 61.8 | 67.6 | 103.5 | 123.1 | top |  |
| 8 | Scarletfang Vest (278935) | 95.3 |  |  |  | 95.3 | 120.2 | 95.3 | 64.2 | 68.6 | 103.0 | 122.0 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 109.6 |  |  |  | 109.6 | 115.5 | 109.6 | 74.2 | 81.8 | 108.3 | 120.6 | top |  |
| 10 | Beaststalker's Tunic (16674) | 112.6 |  |  | 3.5 | 116.2 | 107.8 | 116.2 | 82.9 | 85.4 | 107.4 | 113.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Furbolg Rib Protector (280084) | 97.9 |  |  |  | 97.9 | 114.2 | 97.9 | 69.8 | 73.5 | 92.0 | 98.2 | top, guide |  |
| 12 | Ritualforged Breastplate (280210) | 99.5 |  |  |  | 99.5 | 113.7 | 99.5 | 82.6 | 80.6 | 80.8 | 73.6 | top |  |
| 13 | Spiritcaller Armor (280955) | 105.4 |  |  | 3.9 | 109.3 | 109.6 | 109.3 | 93.7 | 88.7 | 89.4 | 83.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Masterwork Breastplate of Agility (10266, suffix 371) | 94.0 |  |  |  | 94.0 | 86.1 | 94.0 | 62.4 | 67.4 | 96.4 | 109.0 | top |  |
| 14 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 102.9 |  |  |  | 102.9 | 96.2 | 102.9 | 74.3 | 78.0 | 95.0 | 100.1 | top |  |
| 15 | Triumphant Chestpiece of Agility (15680, suffix 371) | 94.0 |  |  |  | 94.0 | 86.1 | 94.0 | 62.4 | 67.4 | 96.4 | 109.0 | top |  |
| 15 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 102.9 |  |  |  | 102.9 | 96.2 | 102.9 | 74.3 | 78.0 | 95.0 | 100.1 | top |  |
| 16 | Mercurial Breastplate of Agility (10157, suffix 371) | 93.4 |  |  |  | 93.4 | 85.5 | 93.4 | 61.9 | 67.0 | 95.9 | 108.6 | top |  |
| 16 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 102.3 |  |  |  | 102.3 | 95.7 | 102.3 | 73.8 | 77.5 | 94.6 | 99.7 | top |  |
| 17 | Savage Gladiator Chain (11726) | 105.5 |  |  | 2.6 | 108.1 | 105.4 | 108.1 | 86.9 | 85.2 | 97.5 | 100.9 | top, guide |  |
| 18 | Ogre Forged Hauberk (18530) | 108.0 |  |  |  | 108.0 | 102.8 | 108.0 | 80.5 | 81.4 | 100.5 | 107.2 | top, guide |  |
| 19 | Spiritcaller Embrace (280961) | 105.5 |  |  | 1.0 | 106.4 | 104.3 | 106.4 | 88.9 | 81.7 | 84.7 | 78.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Blightbark Hauberk (278251) | 85.1 |  |  |  | 85.1 | 105.7 | 85.1 | 68.2 | 63.0 | 67.2 | 61.2 | top |  |
| 21 | Magnificent Breastplate of Agility (15669, suffix 370) | 90.4 |  |  |  | 90.4 | 82.8 | 90.4 | 60.0 | 64.8 | 92.8 | 105.0 | top |  |
| 22 | Chain of the Dark Elder (278314) | 103.4 |  |  |  | 103.4 | 98.7 | 103.4 | 76.0 | 77.8 | 99.0 | 104.8 | top |  |
| 23 | Impenetrable Breastplate of Agility (15660, suffix 370) | 89.8 |  |  |  | 89.8 | 82.2 | 89.8 | 59.5 | 64.4 | 92.3 | 104.6 | top |  |
| 24 | Spiritcaller Breastplate (280950) | 102.0 |  |  | 1.3 | 103.4 | 97.9 | 103.4 | 81.6 | 74.9 | 80.8 | 74.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Shadowcraft Tunic (16721) | 89.7 |  |  | 3.1 | 92.8 | 94.3 | 92.8 | 60.5 | 64.2 | 91.7 | 103.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Vest of the Lightless Sky (278509) | 91.0 |  |  |  | 91.0 | 102.6 | 91.0 | 69.8 | 70.4 | 86.5 | 94.3 | top |  |
| 27 | Songbird Blouse (13378) | 101.9 |  |  |  | 101.9 | 94.0 | 101.9 | 70.4 | 71.0 | 96.8 | 96.7 | top |  |
| 28 | Scales of the Devourer (282027) | 101.9 |  |  |  | 101.9 | 97.3 | 101.9 | 77.7 | 79.9 | 92.7 | 94.9 | top |  |
| 29 | Royal Decorated Armor (11820) | 101.6 |  |  |  | 101.6 | 96.6 | 101.6 | 77.2 | 79.5 | 89.2 | 89.7 | top |  |
| 30 | Bloodmail Hauberk (14611) | 98.0 |  |  | 3.3 | 101.3 | 94.8 | 101.3 | 67.2 | 68.2 | 93.8 | 89.5 | top |  |
| 31 | Ghansurok Hide Tunic (275708) | 87.2 |  |  |  | 87.2 | 79.4 | 87.2 | 57.9 | 63.5 | 88.6 | 100.9 | top |  |
| 35 | Spiderchitin Wrap (280016) | 59.1 |  | 38.9 |  | 98.0 | 96.6 | 98.0 | 87.7 | 88.0 | 86.1 | 81.8 | top |  |
| 37 | Hyena Hide Jerkin (18478) | 93.7 |  |  |  | 93.7 | 84.8 | 93.7 | 60.7 | 62.1 | 93.4 | 97.2 | top |  |
| 46 | Chain of The Five Thunders (227024) | 88.8 |  |  | 3.1 | 91.9 | 92.2 | 91.9 | 79.0 | 74.7 | 74.9 | 69.6 | top |  |
| 48 | Breastplate of the Drowned Moon (278931) | 90.4 |  |  |  | 90.4 | 91.4 | 90.4 | 78.1 | 71.8 | 72.5 | 67.6 | top |  |
| 53 | Defias Enforcer's Chest (287020) | 78.6 |  |  |  | 78.6 | 71.9 | 78.6 | 52.9 | 58.3 | 79.0 | 88.6 | unvalued: set not in the sim |  |
| 54 | Vest of The Five Thunders (227004) | 85.2 |  |  | 3.1 | 88.3 | 87.0 | 88.3 | 70.9 | 65.2 | 71.4 | 64.2 | set partner |  |
| 56 | Tunic of The Five Thunders (227016) | 84.2 |  |  | 3.1 | 87.4 | 84.4 | 87.4 | 72.4 | 64.6 | 68.8 | 63.9 | set partner |  |
| 71 | Vest of Elements (16666) | 77.1 |  |  | 3.7 | 80.8 | 80.6 | 80.8 | 66.9 | 64.4 | 66.1 | 59.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dragonscale Breastplate (8367) | 58.2 |  |  |  | 58.2 | 58.9 | 58.2 | 50.9 | 47.5 | 47.9 | 44.1 | unvalued: unmodelled use |  |
| 106 | Stormshroud Armor (15056) | 54.0 |  |  | 0.5 | 54.5 | 53.6 | 54.5 | 36.7 | 35.3 | 57.4 | 58.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 115 | Dreadmist Robe (16700) | 52.2 |  |  | 3.7 | 55.9 | 52.9 | 55.9 | 42.4 | 40.1 | 43.3 | 39.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Wildheart Vest (16706) | 50.7 |  |  | 4.7 | 55.4 | 49.9 | 55.4 | 41.3 | 36.4 | 42.2 | 39.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Cadaverous Armor (14637) | 53.2 |  |  | 1.7 | 54.8 | 53.0 | 54.8 | 39.3 | 41.3 | 51.7 | 49.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 149 | Devout Robe (16690) | 42.9 |  |  | 3.7 | 46.6 | 41.8 | 46.6 | 33.9 | 30.7 | 35.1 | 32.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | The Postmaster's Tunic (13388) | 43.1 |  |  | 2.1 | 45.2 | 41.7 | 45.2 | 34.1 | 32.1 | 34.8 | 32.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 170 | Magister's Robes (16688) | 38.7 |  |  | 3.7 | 42.4 | 39.2 | 42.4 | 31.4 | 29.5 | 32.6 | 30.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 240 | Twilight Cultist Robe (20407) | 8.6 |  |  |  | 8.6 | 8.7 | 8.6 | 7.4 | 6.8 | 7.1 | 6.2 | unvalued: set not in the sim |  |

## wrist (42 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 81.4 |  |  |  | 81.4 | 90.0 | 81.4 | 55.1 | 59.4 | 77.5 | 84.5 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 61.3 |  |  |  | 61.3 | 78.0 | 61.3 | 39.5 | 44.5 | 61.9 | 70.6 | top |  |
| 3 | Forest Stalker's Bracers (19587) | 60.0 |  |  |  | 60.0 | 54.2 | 60.0 | 39.0 | 43.9 | 61.8 | 70.8 | top |  |
| 4 | Destructive Bindings (278948) | 60.4 |  |  |  | 60.4 | 66.7 | 60.4 | 40.2 | 42.7 | 56.3 | 57.3 | top |  |
| 5 | Sky-Shorn Bracers (278473) | 63.5 |  |  |  | 63.5 | 58.5 | 63.5 | 42.8 | 45.6 | 60.8 | 66.3 | top |  |
| 6 | Stillwind's Bindings (278502) | 55.5 |  |  |  | 55.5 | 65.6 | 55.5 | 37.0 | 40.9 | 54.4 | 60.7 | top |  |
| 7 | Beaststalker's Bindings (16681) | 56.8 |  |  | 3.5 | 60.3 | 55.6 | 60.3 | 42.0 | 45.4 | 59.3 | 65.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Bands of the Abyss (278435) | 55.7 |  |  |  | 55.7 | 50.5 | 55.7 | 36.5 | 40.9 | 56.6 | 64.4 | top |  |
| 9 | Astral Bindings (278300) | 63.3 |  |  |  | 63.3 | 63.0 | 63.3 | 50.3 | 45.6 | 57.0 | 52.7 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 53.0 |  |  |  | 53.0 | 47.9 | 53.0 | 34.3 | 38.8 | 54.7 | 62.8 | top |  |
| 11 | Bracers of Unending Watch (278978) | 59.4 |  |  |  | 59.4 | 50.4 | 59.4 | 44.2 | 42.8 | 47.0 | 39.9 | top |  |
| 12 | Magistrate's Cuffs (18726) | 59.1 |  |  |  | 59.1 | 54.2 | 59.1 | 40.2 | 38.4 | 54.8 | 50.8 | top |  |
| 13 | Shadowcraft Bracers (16710) | 46.7 |  |  | 3.1 | 49.8 | 45.0 | 49.8 | 33.0 | 36.9 | 50.7 | 57.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Blackmaw Bindings (287030) | 47.3 |  |  |  | 47.3 | 42.4 | 47.3 | 31.2 | 32.4 | 48.1 | 54.5 | top |  |
| 15 | Pyremail Wristguards of Agility (11765, suffix 267) | 45.1 |  |  |  | 45.1 | 41.0 | 45.1 | 29.6 | 32.1 | 47.0 | 53.8 | top |  |
| 15 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 50.2 |  |  |  | 50.2 | 46.7 | 50.2 | 36.1 | 38.0 | 46.8 | 49.9 | top |  |
| 16 | Masterwork Bracers of Agility (10265, suffix 267) | 44.7 |  |  |  | 44.7 | 40.6 | 44.7 | 29.0 | 31.8 | 46.7 | 53.6 | top |  |
| 16 | Masterwork Bracers of the Monkey (10265, suffix 611) | 49.9 |  |  |  | 49.9 | 46.4 | 49.9 | 35.5 | 37.7 | 46.6 | 49.6 | top |  |
| 17 | Triumphant Bracers of Agility (15679, suffix 267) | 44.5 |  |  |  | 44.5 | 40.4 | 44.5 | 28.8 | 31.6 | 46.5 | 53.4 | top |  |
| 18 | Marksman Bands (18296) | 50.9 |  |  |  | 50.9 | 47.0 | 50.9 | 35.3 | 37.9 | 48.9 | 53.3 | top |  |
| 19 | Satyrhide Armbands (270125) | 46.8 |  |  |  | 46.8 | 42.6 | 46.8 | 30.1 | 32.7 | 47.1 | 53.3 | top |  |
| 20 | Mercurial Bracers of Agility (10156, suffix 267) | 44.3 |  |  |  | 44.3 | 40.2 | 44.3 | 28.6 | 31.5 | 46.3 | 53.2 | top |  |
| 21 | Slashclaw Bracers (13211) | 42.1 |  |  |  | 42.1 | 53.2 | 42.1 | 29.6 | 28.7 | 37.7 | 39.4 | top, guide |  |
| 22 | Rubicund Armguards (11679) | 52.9 |  |  |  | 52.9 | 49.5 | 52.9 | 38.5 | 40.5 | 47.1 | 48.6 | top, guide |  |
| 23 | Magnificent Bracers of Agility (15668, suffix 267) | 43.8 |  |  |  | 43.8 | 39.7 | 43.8 | 28.2 | 31.1 | 46.0 | 52.9 | top |  |
| 24 | Deepfury Bracers (13120) | 43.0 |  |  |  | 43.0 | 38.5 | 43.0 | 27.2 | 30.9 | 45.1 | 52.4 | top |  |
| 25 | Bracers of Elsewhere (278943) | 50.8 |  |  |  | 50.8 | 52.3 | 50.8 | 42.5 | 40.5 | 42.4 | 37.6 | top |  |
| 26 | Malefic Bracers (18700) | 51.2 |  |  |  | 51.2 | 47.1 | 51.2 | 35.9 | 37.4 | 46.6 | 47.1 | top |  |
| 27 | Snowdrift Bindings (278321) | 51.0 |  |  |  | 51.0 | 50.2 | 51.0 | 41.5 | 39.6 | 39.6 | 36.5 | top |  |
| 28 | Time-Forgotten Bindings (287041) | 37.1 |  |  |  | 37.1 | 50.5 | 37.1 | 29.7 | 28.3 | 28.6 | 25.8 | top |  |
| 29 | Vambraces of Echoing Stone (279494) | 49.2 |  |  |  | 49.2 | 50.1 | 49.2 | 43.9 | 40.2 | 40.1 | 37.8 | top |  |
| 31 | Bracers of Natural Order (278458) | 50.1 |  |  |  | 50.1 | 49.4 | 50.1 | 41.0 | 40.4 | 40.6 | 37.1 | top |  |
| 34 | Tranquil Wristguards (279256) | 48.7 |  |  |  | 48.7 | 47.7 | 48.7 | 39.4 | 39.1 | 38.8 | 35.3 | top, guide |  |
| 45 | Stormroot Bindings (278213) | 45.6 |  |  |  | 45.6 | 44.0 | 45.6 | 37.2 | 34.9 | 36.8 | 34.2 | top |  |
| 49 | Bands of The Five Thunders (227017) | 41.6 |  |  | 3.1 | 44.7 | 44.0 | 44.7 | 37.1 | 36.6 | 36.6 | 33.7 | top |  |
| 52 | Bindings of The Five Thunders (227001) | 40.3 |  |  | 3.1 | 43.4 | 44.0 | 43.4 | 36.1 | 34.6 | 36.0 | 32.4 | set partner |  |
| 66 | Bracers of The Five Thunders (227009) | 37.5 |  |  | 3.1 | 40.6 | 37.7 | 40.6 | 31.8 | 28.6 | 31.8 | 29.3 | set partner |  |
| 72 | Bindings of Elements (16671) | 32.7 |  |  | 3.7 | 36.4 | 38.4 | 36.4 | 28.6 | 25.7 | 28.7 | 26.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Bracers (16703) | 25.0 |  |  | 3.7 | 28.7 | 26.6 | 28.7 | 22.0 | 21.3 | 22.3 | 20.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Bindings (16683) | 20.8 |  |  | 3.7 | 24.5 | 23.3 | 24.5 | 18.5 | 16.8 | 19.5 | 17.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Bracers (16697) | 20.0 |  |  | 3.7 | 23.7 | 20.9 | 23.7 | 17.7 | 15.6 | 18.2 | 17.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Wildheart Bracers (16714) | 16.1 |  |  | 4.7 | 20.9 | 20.5 | 20.9 | 16.8 | 16.3 | 17.5 | 16.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 90.5 |  |  |  | 90.5 | 83.9 | 90.5 | 61.6 | 64.2 | 91.4 | 104.4 | top |  |
| 2 | Raider Gloves (272099) | 89.6 |  |  |  | 89.6 | 81.0 | 89.6 | 58.6 | 65.9 | 90.7 | 103.1 | top |  |
| 3 | Felclaw Gauntlets (278655) | 101.4 |  |  |  | 101.4 | 93.6 | 101.4 | 69.7 | 74.4 | 95.4 | 103.0 | top |  |
| 4 | Mourning Handguards (279257) | 101.0 |  |  |  | 101.0 | 93.2 | 101.0 | 69.6 | 74.4 | 94.1 | 101.1 | top, guide |  |
| 5 | Gloves of Bitter Service (278464) | 82.9 |  |  |  | 82.9 | 97.3 | 82.9 | 62.0 | 55.9 | 78.5 | 73.1 | top |  |
| 6 | Quickdraw Gloves (18377) | 89.1 |  |  |  | 89.1 | 80.3 | 89.1 | 52.8 | 55.0 | 91.6 | 92.6 | top |  |
| 7 | Gloves of Stolen Divinity (280209) | 82.3 |  |  |  | 82.3 | 76.8 | 82.3 | 58.6 | 61.6 | 81.8 | 92.4 | top |  |
| 8 | Mooncrusher Handguards (278924) | 91.2 |  |  |  | 91.2 | 90.7 | 91.2 | 72.6 | 66.0 | 82.0 | 75.7 | top, current |  |
| 9 | Gauntlets of Deftness (22410) | 87.7 |  |  |  | 87.7 | 81.2 | 87.7 | 60.8 | 64.5 | 83.8 | 90.8 | top, guide |  |
| 10 | Talons of the Iron Raven (279503) | 86.1 |  |  |  | 86.1 | 88.2 | 86.1 | 69.5 | 62.3 | 84.2 | 85.2 | top |  |
| 11 | Raider Gloves (272100) | 75.7 |  |  |  | 75.7 | 68.4 | 75.7 | 49.5 | 55.6 | 76.9 | 87.5 | top |  |
| 12 | Legionmaster's Handgrips (278988) | 65.4 |  |  |  | 65.4 | 86.5 | 65.4 | 58.8 | 53.8 | 54.7 | 50.1 | top |  |
| 13 | Spiritcaller Grips (280952) | 67.0 |  |  | 3.9 | 70.9 | 85.5 | 70.9 | 59.5 | 58.1 | 58.7 | 54.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Thunderwake Handguards (278510) | 65.1 |  |  |  | 65.1 | 85.2 | 65.1 | 53.3 | 52.5 | 51.8 | 47.1 | top |  |
| 15 | Godhunter Grips (278390) | 76.9 |  |  |  | 76.9 | 78.4 | 76.9 | 53.0 | 58.1 | 75.4 | 83.2 | top |  |
| 16 | Voone's Vice Grips (13963) | 63.9 |  |  |  | 63.9 | 83.2 | 63.9 | 47.6 | 49.3 | 56.8 | 58.0 | top, guide |  |
| 17 | Desertstalkers's Gauntlets (20713) | 82.3 |  |  |  | 82.3 | 76.3 | 82.3 | 57.6 | 61.1 | 75.9 | 80.8 | top |  |
| 18 | Albinofur Grips (280026) | 75.1 |  | 6.6 |  | 81.7 | 77.0 | 81.7 | 61.6 | 64.2 | 74.3 | 76.8 | top |  |
| 19 | Spiritcaller Gloves (280958) | 67.5 |  |  | 1.0 | 68.4 | 80.0 | 68.4 | 54.2 | 49.9 | 53.8 | 49.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Plaguebat Fur Gloves (18744) | 77.1 |  |  |  | 77.1 | 71.8 | 77.1 | 52.8 | 54.5 | 76.1 | 79.9 | top |  |
| 21 | Masterwork Gauntlets of Agility (10268, suffix 363) | 63.4 |  |  |  | 63.4 | 57.7 | 63.4 | 41.2 | 45.2 | 66.0 | 75.6 | top |  |
| 22 | Triumphant Gauntlets of Agility (15682, suffix 363) | 63.4 |  |  |  | 63.4 | 57.7 | 63.4 | 41.2 | 45.2 | 66.0 | 75.6 | top |  |
| 23 | Raider Handguards (272101) | 75.2 |  |  |  | 75.2 | 73.8 | 75.2 | 60.7 | 59.0 | 59.5 | 53.8 | top |  |
| 24 | Spiritcaller Grips (273933) | 57.9 |  |  | 3.9 | 61.8 | 75.0 | 61.8 | 52.0 | 50.8 | 51.3 | 47.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Beaststalker's Gloves (16676) | 71.0 |  |  | 3.5 | 74.5 | 67.6 | 74.5 | 51.7 | 52.2 | 68.5 | 73.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Scalegut Clenchers (275616) | 73.7 |  |  |  | 73.7 | 69.3 | 73.7 | 54.5 | 56.8 | 66.1 | 68.3 | top, guide |  |
| 28 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 72.2 |  |  |  | 72.2 | 67.0 | 72.2 | 51.1 | 54.4 | 67.8 | 72.6 | top |  |
| 29 | Mercurial Gauntlets of Agility (10161, suffix 362) | 60.8 |  |  |  | 60.8 | 55.4 | 60.8 | 39.6 | 43.4 | 63.2 | 72.3 | top |  |
| 32 | Soulwake Gauntlets (278438) | 71.3 |  |  |  | 71.3 | 68.4 | 71.3 | 58.8 | 52.3 | 55.1 | 51.3 | top |  |
| 34 | Spiritcaller Gauntlets (280949) | 69.0 |  |  | 1.3 | 70.3 | 68.7 | 70.3 | 56.4 | 55.0 | 55.7 | 51.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 35 | Spiritcaller Gloves (276539) | 58.6 |  |  | 1.0 | 59.6 | 70.2 | 59.6 | 47.3 | 43.6 | 46.9 | 43.2 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 36 | Starbreaker Gauntlets (278496) | 69.1 |  |  |  | 69.1 | 70.1 | 69.1 | 60.1 | 56.1 | 56.9 | 53.3 | top |  |
| 37 | Savage Gladiator Grips (11730) | 67.2 |  |  | 2.6 | 69.8 | 66.0 | 69.8 | 51.7 | 53.4 | 61.8 | 63.0 | set partner |  |
| 39 | Gauntlets of The Five Thunders (227006) | 52.7 |  |  | 3.1 | 55.8 | 68.2 | 55.8 | 44.2 | 41.3 | 44.0 | 40.3 | set partner |  |
| 49 | Shadowcraft Gloves (16712) | 56.5 |  |  | 3.1 | 59.6 | 53.0 | 59.6 | 40.3 | 41.5 | 57.4 | 63.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Spiritcaller Gauntlets (273937) | 59.9 |  |  | 1.3 | 61.2 | 59.8 | 61.2 | 49.1 | 47.9 | 48.5 | 44.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 67 | Fists of The Five Thunders (227022) | 53.2 |  |  | 3.1 | 56.3 | 57.0 | 56.3 | 49.6 | 46.1 | 46.0 | 43.3 | set partner |  |
| 74 | Bloodmail Gauntlets (14615) | 51.4 |  |  | 3.3 | 54.7 | 55.3 | 54.7 | 48.0 | 44.5 | 44.4 | 41.7 | set partner |  |
| 88 | Grasp of The Five Thunders (227014) | 49.1 |  |  | 3.1 | 52.2 | 47.8 | 52.2 | 40.3 | 35.2 | 40.5 | 37.3 | set partner |  |
| 89 | Gauntlets of Elements (16672) | 38.0 |  |  | 3.7 | 41.8 | 52.0 | 41.8 | 32.4 | 27.4 | 32.7 | 30.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Wraps (16705) | 30.3 |  |  | 3.7 | 34.0 | 45.1 | 34.0 | 25.0 | 22.3 | 25.4 | 23.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Cadaverous Gloves (14640) | 33.2 |  |  | 1.7 | 34.8 | 34.7 | 34.8 | 29.8 | 29.4 | 28.7 | 26.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Stormshroud Gloves (21278) | 17.2 |  |  | 0.5 | 17.6 | 34.4 | 17.6 | 17.8 | 14.4 | 14.4 | 14.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 143 | Magister's Gloves (16684) | 26.9 |  |  | 3.7 | 30.6 | 26.8 | 30.6 | 22.1 | 19.2 | 23.2 | 21.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Gloves (16692) | 25.4 |  |  | 3.7 | 29.1 | 24.9 | 29.1 | 20.9 | 17.3 | 21.9 | 20.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Wildheart Gloves (16717) | 19.4 |  |  | 4.7 | 24.1 | 19.9 | 24.1 | 17.1 | 11.6 | 18.5 | 17.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (48 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 136.5 |  |  |  | 136.5 | 121.7 | 136.5 | 84.1 | 87.2 | 141.7 | 150.6 | top, current |  |
| 2 | Blackmaw Chain Belt (280067) | 98.4 |  |  |  | 98.4 | 89.0 | 98.4 | 57.0 | 65.7 | 103.6 | 111.0 | top, guide |  |
| 3 | Belt of Endless Marches (278256) | 97.3 |  |  |  | 97.3 | 87.1 | 97.3 | 62.4 | 66.5 | 95.4 | 107.1 | top |  |
| 4 | Darklash Girdle (278951) | 103.6 |  |  |  | 103.6 | 97.1 | 103.6 | 74.1 | 76.4 | 97.1 | 105.8 | top |  |
| 5 | Lover's Guile (278965) | 79.3 |  |  |  | 79.3 | 90.7 | 79.3 | 53.5 | 59.3 | 78.2 | 87.2 | top |  |
| 6 | Moonsplitter Cord (278308) | 68.1 |  |  |  | 68.1 | 77.5 | 68.1 | 44.2 | 47.2 | 71.0 | 83.9 | top |  |
| 7 | Veilpiercer Girdle (280070) | 83.3 |  |  |  | 83.3 | 73.7 | 83.3 | 52.4 | 49.9 | 81.7 | 81.9 | top |  |
| 8 | Warbelt of the Wildlord (279497) | 69.8 |  |  |  | 69.8 | 81.1 | 69.8 | 57.5 | 56.8 | 56.7 | 51.9 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 75.0 |  |  |  | 75.0 | 69.0 | 75.0 | 43.3 | 43.4 | 80.4 | 79.3 | top |  |
| 10 | Waistband of Ala'ro (278320) | 66.4 |  |  |  | 66.4 | 80.1 | 66.4 | 53.8 | 53.2 | 52.5 | 47.8 | top |  |
| 11 | Belt of the Trickster (22325) | 65.8 |  |  |  | 65.8 | 58.9 | 65.8 | 41.7 | 47.3 | 67.8 | 78.2 | top |  |
| 12 | Marksman's Girdle (22232) | 63.1 |  |  |  | 63.1 | 71.8 | 63.1 | 40.2 | 43.0 | 65.3 | 75.1 | top |  |
| 13 | Scalegut Belt (275617) | 74.1 |  |  |  | 74.1 | 69.0 | 74.1 | 53.2 | 56.3 | 68.7 | 73.1 | top, guide |  |
| 14 | Sash of the Grand Hunt (22207) | 73.7 |  |  |  | 73.7 | 68.2 | 73.7 | 51.5 | 54.9 | 68.6 | 73.4 | top |  |
| 15 | Foresight Girdle of Agility (13387, suffix 362) | 60.6 |  |  |  | 60.6 | 55.2 | 60.6 | 39.4 | 43.2 | 63.0 | 72.1 | top |  |
| 15 | Foresight Girdle of the Monkey (13387, suffix 622) | 67.9 |  |  |  | 67.9 | 63.2 | 67.9 | 48.6 | 51.4 | 62.9 | 66.6 | top |  |
| 15 | Foresight Girdle of the Monkey (13387, suffix 621) | 68.3 |  |  |  | 68.3 | 63.4 | 68.3 | 48.4 | 51.5 | 64.0 | 68.4 | top |  |
| 16 | Dinosaur Hide Belt (287040) | 71.3 |  |  |  | 71.3 | 66.5 | 71.3 | 51.7 | 54.6 | 64.6 | 67.4 | top |  |
| 17 | Bloodmail Belt (14614) | 67.9 |  |  | 3.3 | 71.3 | 67.1 | 71.3 | 52.1 | 54.5 | 66.1 | 69.5 | top |  |
| 18 | Masterwork Girdle of Agility (10269, suffix 362) | 58.9 |  |  |  | 58.9 | 53.4 | 58.9 | 38.0 | 41.8 | 61.7 | 70.9 | top |  |
| 18 | Masterwork Girdle of the Monkey (10269, suffix 621) | 66.6 |  |  |  | 66.6 | 61.7 | 66.6 | 47.0 | 50.1 | 62.6 | 67.2 | top |  |
| 19 | Mercurial Girdle of Agility (10154, suffix 362) | 58.6 |  |  |  | 58.6 | 53.1 | 58.6 | 37.7 | 41.6 | 61.4 | 70.7 | top |  |
| 19 | Mercurial Girdle of the Monkey (10154, suffix 621) | 66.3 |  |  |  | 66.3 | 61.4 | 66.3 | 46.7 | 49.9 | 62.3 | 66.9 | top |  |
| 20 | Triumphant Girdle of Agility (15683, suffix 362) | 58.3 |  |  |  | 58.3 | 52.8 | 58.3 | 37.4 | 41.3 | 61.1 | 70.4 | top |  |
| 21 | Mugger's Belt (18505) | 37.9 |  | 31.5 |  | 69.4 | 69.6 | 69.4 | 65.1 | 62.8 | 61.0 | 59.3 | top |  |
| 22 | Nagmara's Whipping Belt (11866) | 69.5 |  |  |  | 69.5 | 63.8 | 69.5 | 47.0 | 44.4 | 66.2 | 61.7 | top |  |
| 23 | Girdle of Soothing Winds (278295) | 69.0 |  |  |  | 69.0 | 68.7 | 69.0 | 57.9 | 54.4 | 54.2 | 50.4 | top |  |
| 24 | Starcaller Cord (279489) | 68.5 |  |  |  | 68.5 | 68.5 | 68.5 | 56.2 | 54.7 | 55.7 | 50.2 | top |  |
| 25 | Warpwood Binding (18393) | 67.9 |  |  |  | 67.9 | 64.7 | 67.9 | 50.9 | 50.9 | 62.9 | 67.9 | top, guide |  |
| 26 | Frostwolf Mail Belt (19088) | 67.5 |  |  |  | 67.5 | 62.8 | 67.5 | 47.5 | 49.9 | 61.3 | 64.5 | top, guide |  |
| 27 | Magnificent Belt of Agility (15673, suffix 361) | 55.8 |  |  |  | 55.8 | 50.6 | 55.8 | 35.9 | 39.6 | 58.4 | 67.2 | top |  |
| 28 | Girdle of The Five Thunders (227018) | 49.1 |  |  | 3.1 | 52.2 | 66.7 | 52.2 | 43.2 | 42.4 | 42.5 | 39.0 | top |  |
| 36 | Shadowcraft Belt (16713) | 55.2 |  |  | 3.1 | 58.3 | 51.6 | 58.3 | 39.2 | 40.4 | 56.3 | 62.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grovemender's Cinch (278392) | 61.9 |  |  |  | 61.9 | 62.1 | 61.9 | 52.6 | 48.9 | 49.1 | 45.9 | top |  |
| 38 | Belt of Faded Steps (278416) | 61.5 |  |  |  | 61.5 | 61.8 | 61.5 | 52.6 | 49.3 | 49.2 | 45.9 | top |  |
| 44 | Beaststalker's Belt (16680) | 56.3 |  |  | 3.5 | 59.8 | 54.4 | 59.8 | 42.3 | 41.4 | 54.8 | 57.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Sash of The Five Thunders (227010) | 52.8 |  |  | 3.1 | 56.0 | 53.1 | 56.0 | 45.2 | 40.4 | 43.6 | 40.6 | set partner |  |
| 55 | Cord of The Five Thunders (227008) | 52.3 |  |  | 3.1 | 55.4 | 55.7 | 55.4 | 48.0 | 44.5 | 44.5 | 41.8 | top |  |
| 60 | Defiler's Mail Girdle (20195) | 49.7 |  |  | 5.0 | 54.7 | 54.8 | 54.7 | 46.9 | 43.5 | 43.5 | 40.8 | set partner |  |
| 73 | Defiler's Chain Girdle (20150) | 46.5 |  |  | 5.0 | 51.5 | 52.6 | 51.5 | 46.9 | 43.5 | 42.6 | 40.2 | set partner |  |
| 88 | Cadaverous Belt (14636) | 45.6 |  |  | 1.7 | 47.2 | 44.9 | 47.2 | 32.3 | 34.9 | 45.0 | 43.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 89 | Cord of Elements (16673) | 42.4 |  |  | 3.7 | 46.1 | 44.9 | 46.1 | 36.6 | 33.6 | 37.4 | 34.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defiler's Lizardhide Girdle (20171) | 39.8 |  |  | 5.0 | 44.8 | 45.1 | 44.8 | 38.7 | 35.5 | 35.7 | 33.9 | set partner |  |
| 98 | Defiler's Leather Girdle (20190) | 36.6 |  |  | 5.0 | 41.6 | 42.9 | 41.6 | 38.7 | 35.5 | 34.8 | 33.2 | set partner |  |
| 119 | Wildheart Belt (16716) | 33.0 |  |  | 4.7 | 37.8 | 34.6 | 37.8 | 28.5 | 26.1 | 29.2 | 27.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Dreadmist Belt (16702) | 30.1 |  |  | 3.7 | 33.8 | 31.3 | 33.8 | 25.7 | 23.7 | 26.5 | 24.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Magister's Belt (16685) | 25.3 |  |  | 3.7 | 29.0 | 28.3 | 29.0 | 22.4 | 22.2 | 23.2 | 21.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Devout Belt (16696) | 21.5 |  |  | 3.7 | 25.2 | 22.4 | 25.2 | 17.8 | 15.7 | 19.1 | 18.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (49 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 134.2 |  |  |  | 134.2 | 140.0 | 134.2 | 94.2 | 99.1 | 131.8 | 146.9 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 128.4 |  |  |  | 128.4 | 119.1 | 128.4 | 89.2 | 95.1 | 125.1 | 137.3 | top, guide |  |
| 3 | Prestor's Stride (278553) | 127.3 |  |  |  | 127.3 | 133.3 | 127.3 | 89.0 | 94.1 | 118.7 | 127.0 | top |  |
| 4 | Greatbear Legguards (278958) | 131.5 |  |  |  | 131.5 | 125.0 | 131.5 | 94.7 | 92.1 | 126.3 | 127.2 | top | yes |
| 5 | Leggings of Borrowed Flesh (278436) | 116.7 |  |  |  | 116.7 | 108.5 | 116.7 | 79.8 | 82.8 | 115.6 | 130.0 | top |  |
| 6 | Outrider's Leather Pants (22740) | 123.8 |  |  |  | 123.8 | 115.1 | 123.8 | 88.4 | 93.2 | 117.4 | 128.8 | top |  |
| 7 | Nightsaber Leggings (279488) | 116.3 |  |  |  | 116.3 | 121.3 | 116.3 | 79.1 | 87.0 | 111.1 | 122.0 | top |  |
| 8 | Dusksong Dungarees (278294) | 113.6 |  |  |  | 113.6 | 113.0 | 113.6 | 89.2 | 88.9 | 110.1 | 121.8 | top |  |
| 9 | Warstrife Leggings (11821) | 118.3 |  |  |  | 118.3 | 107.3 | 118.3 | 70.7 | 75.6 | 120.7 | 120.3 | top |  |
| 10 | Leggings of Forgotten Duty (278248) | 118.1 |  |  |  | 118.1 | 111.6 | 118.1 | 84.6 | 78.6 | 111.4 | 103.7 | top |  |
| 11 | Beaststalker's Pants (16678) | 100.4 |  |  | 3.5 | 103.9 | 93.8 | 103.9 | 69.7 | 71.9 | 101.3 | 112.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Leggings of Freedom and Sorrow (270115) | 105.3 |  |  |  | 105.3 | 95.1 | 105.3 | 68.2 | 69.9 | 104.1 | 107.9 | top |  |
| 13 | Spearfisher's Waders (287031) | 95.2 |  |  |  | 95.2 | 86.8 | 95.2 | 55.5 | 61.9 | 98.8 | 105.8 | top |  |
| 14 | Tristam Legguards (12964) | 105.5 |  |  |  | 105.5 | 99.2 | 105.5 | 66.0 | 72.3 | 104.6 | 101.0 | top, guide |  |
| 15 | Overgrowth Leggings (279516) | 91.9 |  |  |  | 91.9 | 105.1 | 91.9 | 74.4 | 73.3 | 72.8 | 66.2 | top |  |
| 16 | Masterwork Legplates of Agility (10273, suffix 371) | 88.6 |  |  |  | 88.6 | 80.7 | 88.6 | 57.8 | 63.2 | 92.0 | 105.1 | top |  |
| 16 | Masterwork Legplates of the Monkey (10273, suffix 638) | 97.5 |  |  |  | 97.5 | 90.8 | 97.5 | 69.7 | 73.7 | 90.6 | 96.2 | top |  |
| 17 | Plaguehound Leggings (18736) | 87.2 |  |  |  | 87.2 | 93.3 | 87.2 | 55.0 | 62.3 | 90.6 | 105.0 | top |  |
| 18 | Leggings of Destruction (18524) | 103.8 |  |  |  | 103.8 | 99.3 | 103.8 | 78.9 | 79.1 | 91.4 | 94.3 | top, guide |  |
| 19 | Kaldorei Resistance Leggings (278511) | 103.8 |  |  |  | 103.8 | 99.4 | 103.8 | 79.0 | 80.5 | 90.0 | 89.3 | top |  |
| 20 | Mercurial Legguards of Agility (10162, suffix 370) | 86.2 |  |  |  | 86.2 | 78.6 | 86.2 | 56.4 | 61.5 | 89.4 | 102.0 | top |  |
| 21 | Triumphant Legplates of Agility (15685, suffix 370) | 86.2 |  |  |  | 86.2 | 78.6 | 86.2 | 56.4 | 61.5 | 89.4 | 102.0 | top |  |
| 22 | Spiritcaller Leggings (280954) | 97.4 |  |  | 3.9 | 101.3 | 101.5 | 101.3 | 87.1 | 82.6 | 82.9 | 77.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Magnificent Leggings of Agility (15676, suffix 370) | 85.2 |  |  |  | 85.2 | 77.6 | 85.2 | 55.5 | 60.7 | 88.6 | 101.2 | top |  |
| 24 | Cured Staghide Leggings (276339) | 97.3 |  |  |  | 97.3 | 87.5 | 97.3 | 61.8 | 62.5 | 97.9 | 100.9 | top |  |
| 25 | Spiritcaller Pants (280947) | 99.3 |  |  | 1.3 | 100.7 | 97.2 | 100.7 | 82.4 | 74.5 | 78.8 | 73.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 26 | Savage Gladiator Leggings (11728) | 98.0 |  |  | 2.6 | 100.6 | 94.5 | 100.6 | 73.8 | 77.6 | 93.8 | 98.9 | top |  |
| 27 | Shadowcraft Pants (16709) | 86.6 |  |  | 3.1 | 89.7 | 78.8 | 89.7 | 58.0 | 61.3 | 88.2 | 99.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Spiritcaller Kilt (280960) | 98.0 |  |  | 1.0 | 99.0 | 97.3 | 99.0 | 81.2 | 79.3 | 79.6 | 73.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Outrider's Lizardhide Pants (22741) | 98.8 |  |  |  | 98.8 | 92.5 | 98.8 | 72.9 | 73.1 | 85.2 | 85.7 | top |  |
| 33 | Bloodmail Legguards (14612) | 91.0 |  |  | 3.3 | 94.4 | 89.7 | 94.4 | 70.7 | 72.6 | 84.3 | 85.9 | set partner |  |
| 34 | Leggings of Ancient Council (278443) | 93.4 |  |  |  | 93.4 | 94.0 | 93.4 | 81.1 | 75.5 | 74.9 | 69.9 | top |  |
| 36 | Outrider's Mail Leggings (22676) | 91.8 |  |  |  | 91.8 | 88.8 | 91.8 | 74.4 | 67.1 | 71.1 | 65.8 | top |  |
| 43 | Kilt of Eternal Devotion (278967) | 89.5 |  |  |  | 89.5 | 86.8 | 89.5 | 72.9 | 65.8 | 69.7 | 64.6 | top |  |
| 48 | Spiritcaller Leggings (273932) | 84.4 |  |  | 3.9 | 88.2 | 88.7 | 88.2 | 76.7 | 72.5 | 72.5 | 68.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 49 | Spiritcaller Pants (273936) | 85.2 |  |  | 1.3 | 86.5 | 83.8 | 86.5 | 71.2 | 64.4 | 67.7 | 63.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Kilt of The Five Thunders (227005) | 70.2 |  |  | 3.1 | 73.3 | 85.4 | 73.3 | 58.8 | 54.6 | 58.2 | 53.3 | set partner |  |
| 54 | Spiritcaller Kilt (276538) | 83.8 |  |  | 1.0 | 84.8 | 83.3 | 84.8 | 69.5 | 67.9 | 68.2 | 62.6 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 65 | Legplates of The Five Thunders (227020) | 77.6 |  |  | 3.1 | 80.7 | 79.4 | 80.7 | 66.2 | 64.9 | 65.3 | 59.7 | set partner |  |
| 76 | Leggings of The Five Thunders (227012) | 72.2 |  |  | 3.1 | 75.3 | 70.4 | 75.3 | 59.0 | 53.4 | 58.7 | 53.7 | set partner |  |
| 97 | Defias Enforcer's Legguards (276746) | 53.4 |  |  |  | 53.4 | 63.1 | 53.4 | 33.8 | 37.5 | 57.2 | 66.9 | unvalued: set not in the sim |  |
| 104 | Kilt of Elements (16668) | 60.2 |  |  | 3.7 | 63.9 | 60.3 | 63.9 | 50.3 | 43.4 | 51.0 | 46.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Cadaverous Leggings (14638) | 61.6 |  |  | 1.7 | 63.2 | 60.6 | 63.2 | 45.6 | 48.2 | 57.7 | 54.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 122 | Stormshroud Pants (15057) | 51.2 |  |  | 0.5 | 51.7 | 50.8 | 51.7 | 34.2 | 33.0 | 55.1 | 56.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 125 | Wildheart Kilt (16719) | 50.2 |  |  | 4.7 | 55.0 | 51.1 | 55.0 | 43.1 | 39.8 | 43.6 | 40.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Magister's Leggings (16687) | 36.7 |  |  | 3.7 | 40.4 | 48.7 | 40.4 | 29.0 | 24.5 | 30.2 | 28.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Dreadmist Leggings (16699) | 42.1 |  |  | 3.7 | 45.8 | 40.2 | 45.8 | 33.6 | 29.3 | 34.6 | 32.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | The Postmaster's Trousers (13389) | 39.6 |  |  | 2.1 | 41.7 | 37.3 | 41.7 | 30.3 | 27.2 | 31.4 | 29.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 161 | Devout Skirt (16694) | 37.8 |  |  | 3.7 | 41.5 | 35.6 | 41.5 | 29.6 | 24.7 | 31.0 | 29.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (49 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 100.8 |  |  |  | 100.8 | 111.5 | 100.8 | 68.9 | 73.1 | 95.0 | 102.6 | top, current | yes |
| 2 | Boots of Hidden Tracks (278503) | 91.7 |  |  |  | 91.7 | 82.3 | 91.7 | 58.5 | 66.1 | 94.0 | 108.0 | top |  |
| 3 | Pulsewalker Boots (278919) | 100.2 |  |  |  | 100.2 | 94.0 | 100.2 | 72.2 | 74.6 | 96.9 | 106.9 | top |  |
| 4 | Ash Covered Boots (18716) | 95.2 |  |  |  | 95.2 | 85.2 | 95.2 | 52.9 | 60.3 | 101.6 | 106.8 | top |  |
| 5 | Stillwater Striders (278930) | 93.5 |  |  |  | 93.5 | 86.3 | 93.5 | 64.8 | 69.1 | 92.4 | 104.7 | top |  |
| 6 | Ashleaf Treads (278409) | 91.0 |  |  |  | 91.0 | 103.4 | 91.0 | 65.7 | 63.8 | 82.0 | 75.9 | top |  |
| 7 | Foreststalker Treads (278480) | 88.4 |  |  |  | 88.4 | 82.3 | 88.4 | 63.3 | 66.5 | 84.6 | 93.8 | top |  |
| 8 | Beaststalker's Boots (16675) | 81.2 |  |  | 3.5 | 84.7 | 78.1 | 84.7 | 58.6 | 63.0 | 83.0 | 91.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Wind Dancer Boots (13260) | 78.4 |  |  |  | 78.4 | 68.4 | 78.4 | 41.9 | 44.5 | 83.7 | 89.3 | top |  |
| 10 | Defiler's Chain Greaves (20154) | 83.7 |  |  | 5.0 | 88.7 | 83.0 | 88.7 | 64.6 | 67.7 | 81.5 | 85.4 | top, guide |  |
| 11 | Defiler's Mail Greaves (20199) | 83.7 |  |  | 5.0 | 88.7 | 83.0 | 88.7 | 64.6 | 67.7 | 81.5 | 85.4 | top |  |
| 12 | Drudge Boots (21532) | 85.3 |  |  |  | 85.3 | 79.7 | 85.3 | 61.7 | 65.5 | 81.3 | 88.0 | top |  |
| 13 | Timmy's Galoshes (13402) | 81.6 |  |  |  | 81.6 | 75.5 | 81.6 | 56.2 | 59.9 | 77.2 | 83.4 | top, guide |  |
| 14 | Mongoose Boots (18506) | 70.3 |  |  |  | 70.3 | 63.1 | 70.3 | 44.9 | 50.6 | 72.1 | 82.9 | top |  |
| 15 | Swiftdart Battleboots (13284) | 78.8 |  |  |  | 78.8 | 73.0 | 78.8 | 54.5 | 57.9 | 74.2 | 80.0 | top, guide |  |
| 16 | Shadowcraft Boots (16711) | 65.9 |  |  | 3.1 | 69.0 | 67.0 | 69.0 | 45.5 | 50.8 | 70.3 | 80.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bloodmail Boots (14616) | 63.6 |  |  | 3.3 | 67.0 | 79.2 | 67.0 | 50.8 | 51.7 | 59.7 | 60.4 | top |  |
| 18 | Summitrider Footpads (278274) | 53.8 |  |  |  | 53.8 | 78.9 | 53.8 | 41.1 | 38.7 | 41.1 | 37.7 | top |  |
| 19 | Savage Gladiator Greaves (11731) | 75.8 |  |  | 2.6 | 78.4 | 73.5 | 78.4 | 57.1 | 60.2 | 74.0 | 78.6 | top, guide |  |
| 20 | Octoclaw Chain Boots (280017) | 78.5 |  |  |  | 78.5 | 73.8 | 78.5 | 56.9 | 59.0 | 69.2 | 70.8 | top |  |
| 21 | Fleetfoot Greaves (11627) | 71.7 |  |  |  | 71.7 | 65.8 | 71.7 | 48.1 | 51.9 | 70.5 | 78.1 | top |  |
| 22 | Masterwork Boots of Agility (10270, suffix 363) | 65.8 |  |  |  | 65.8 | 60.1 | 65.8 | 43.2 | 47.0 | 67.9 | 77.3 | top |  |
| 22 | Masterwork Boots of the Monkey (10270, suffix 621) | 71.6 |  |  |  | 71.6 | 66.7 | 71.6 | 51.2 | 54.0 | 66.7 | 70.8 | top |  |
| 23 | Triumphant Sabatons of Agility (15678, suffix 363) | 65.8 |  |  |  | 65.8 | 60.1 | 65.8 | 43.2 | 47.0 | 67.9 | 77.3 | top |  |
| 23 | Triumphant Sabatons of the Monkey (15678, suffix 621) | 71.6 |  |  |  | 71.6 | 66.7 | 71.6 | 51.2 | 54.0 | 66.7 | 70.8 | top |  |
| 24 | Swiftwalker Boots (12553) | 65.6 |  |  |  | 65.6 | 59.2 | 65.6 | 42.4 | 47.6 | 67.4 | 77.2 | top |  |
| 25 | Windreaver Greaves (13967) | 67.3 |  |  |  | 67.3 | 77.0 | 67.3 | 44.6 | 48.0 | 68.2 | 76.8 | top |  |
| 26 | Boots of Ferocity (22472) | 76.9 |  |  |  | 76.9 | 70.5 | 76.9 | 51.7 | 52.2 | 75.3 | 76.4 | top |  |
| 29 | Spiritcaller Treads (280953) | 68.9 |  |  | 3.9 | 72.8 | 74.0 | 72.8 | 64.5 | 60.1 | 60.8 | 57.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 33 | Defiler's Leather Boots (20186) | 68.2 |  |  | 5.0 | 73.2 | 68.8 | 73.2 | 54.5 | 57.4 | 67.6 | 70.8 | top |  |
| 34 | Spiritcaller Boots (280959) | 72.2 |  |  | 1.0 | 73.1 | 72.2 | 73.1 | 60.8 | 59.1 | 59.5 | 54.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 36 | Spiritcaller Greaves (280945) | 70.9 |  |  | 1.3 | 72.2 | 68.6 | 72.2 | 57.5 | 53.0 | 57.0 | 52.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Defiler's Lizardhide Boots (20167) | 63.8 |  |  | 5.0 | 68.8 | 65.2 | 68.8 | 52.1 | 54.0 | 60.8 | 61.6 | set partner |  |
| 50 | Flickerstep Treads (278937) | 67.3 |  |  |  | 67.3 | 66.3 | 67.3 | 54.5 | 53.3 | 54.0 | 49.0 | top |  |
| 53 | Spiritcaller Treads (273935) | 60.8 |  |  | 3.9 | 64.7 | 65.8 | 64.7 | 57.6 | 53.4 | 53.9 | 51.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 54 | Treads of The Five Thunders (227023) | 61.3 |  |  | 3.1 | 64.4 | 62.0 | 64.4 | 52.1 | 48.6 | 51.8 | 47.6 | set partner |  |
| 57 | Slippers of The Five Thunders (227007) | 61.1 |  |  | 3.1 | 64.2 | 61.0 | 64.2 | 51.1 | 47.5 | 51.0 | 46.9 | set partner |  |
| 59 | Spiritcaller Boots (276541) | 62.9 |  |  | 1.0 | 63.8 | 63.0 | 63.8 | 53.1 | 51.7 | 51.9 | 47.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 66 | Spiritcaller Greaves (273939) | 61.5 |  |  | 1.3 | 62.8 | 59.7 | 62.8 | 50.1 | 46.2 | 49.6 | 45.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 76 | Greaves of The Five Thunders (227015) | 56.7 |  |  | 3.1 | 59.8 | 54.1 | 59.8 | 45.3 | 38.4 | 45.8 | 42.2 | set partner |  |
| 95 | Boots of Elements (16670) | 50.1 |  |  | 3.7 | 53.8 | 48.4 | 53.8 | 38.9 | 35.7 | 50.0 | 52.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Cadaverous Walkers (14641) | 49.6 |  |  | 1.7 | 51.2 | 50.0 | 51.2 | 42.4 | 42.6 | 40.7 | 37.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 127 | Dreadmist Sandals (16704) | 38.0 |  |  | 3.7 | 41.7 | 38.2 | 41.7 | 32.4 | 30.8 | 32.3 | 30.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Wildheart Boots (16715) | 34.7 |  |  | 4.7 | 39.4 | 35.1 | 39.4 | 29.8 | 25.8 | 30.3 | 28.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | The Postmaster's Treads (13391) | 36.5 |  |  | 2.1 | 38.6 | 35.9 | 38.6 | 29.3 | 28.5 | 29.6 | 27.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 148 | Defias Enforcer's Prowlers (287021) | 38.2 |  |  |  | 38.2 | 37.2 | 38.2 | 31.4 | 31.8 | 30.2 | 27.4 | unvalued: set not in the sim |  |
| 164 | Devout Sandals (16691) | 27.2 |  |  | 3.7 | 30.9 | 26.6 | 30.9 | 22.3 | 18.7 | 23.2 | 21.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Boots (16682) | 26.6 |  |  | 3.7 | 30.4 | 26.7 | 30.4 | 22.1 | 19.0 | 23.2 | 21.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Stormcloth Boots (10039) | 26.4 |  |  |  | 26.4 | 25.9 | 26.4 | 22.4 | 22.7 | 21.8 | 20.3 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 57.6 |  |  |  | 57.6 | 49.4 | 57.6 | 23.8 | 29.6 | 69.9 | 74.6 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 48.2 |  |  |  | 48.2 | 42.7 | 48.2 | 29.6 | 31.3 | 49.1 | 52.2 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 609) | 48.7 |  |  |  | 48.7 | 42.9 | 48.7 | 29.4 | 31.4 | 50.2 | 54.0 | top |  |
| 2 | Nordrassil's Ward (279518) | 70.3 |  |  |  | 70.3 | 64.7 | 70.3 | 48.5 | 46.5 | 65.3 | 60.7 | top | yes |
| 3 | The Uncertain Circle (278945) | 55.7 |  |  |  | 55.7 | 53.1 | 55.7 | 39.1 | 41.8 | 57.4 | 67.3 | top, current |  |
| 4 | Gloomrunner's Ring (278426) | 43.7 |  |  |  | 43.7 | 61.8 | 43.7 | 27.9 | 32.2 | 43.2 | 49.3 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 61.1 |  |  |  | 61.1 | 59.7 | 61.1 | 46.0 | 40.9 | 56.6 | 52.7 | top, current | yes |
| 6 | Prismatic Band of Eluding (12017, suffix 1772) | 42.9 |  |  |  | 42.9 | 36.6 | 42.9 | 15.7 | 23.1 | 54.1 | 60.3 | top |  |
| 7 | Basaltus' Seal (278269) | 53.3 |  |  |  | 53.3 | 47.2 | 53.3 | 37.7 | 35.3 | 59.3 | 58.0 | top |  |
| 8 | Jungle Ring of Eluding (12016, suffix 1771) | 41.0 |  |  |  | 41.0 | 35.0 | 41.0 | 14.7 | 21.8 | 51.9 | 57.5 | top |  |
| 9 | Watcher's Signet of Vigilance (275980) | 56.7 |  |  |  | 56.7 | 55.6 | 56.7 | 42.5 | 37.3 | 53.3 | 49.7 | top, guide |  |
| 10 | Dark Iron Ring of Eluding (11945, suffix 1766) | 39.1 |  |  |  | 39.1 | 33.4 | 39.1 | 13.7 | 20.5 | 49.6 | 54.7 | top |  |
| 11 | Arctic Ring of Eluding (12014, suffix 1766) | 39.1 |  |  |  | 39.1 | 33.4 | 39.1 | 13.7 | 20.5 | 49.6 | 54.7 | top |  |
| 12 | Swamp Ring of Eluding (12015, suffix 1766) | 39.1 |  |  |  | 39.1 | 33.4 | 39.1 | 13.7 | 20.5 | 49.6 | 54.7 | top |  |
| 13 | Ring of Awareness (272409) | 53.7 |  |  |  | 53.7 | 48.2 | 53.7 | 33.8 | 31.6 | 53.6 | 50.5 | top |  |
| 14 | Band of Fallen Ambition (280212) | 30.3 |  |  |  | 30.3 | 51.1 | 30.3 | 17.7 | 21.4 | 35.3 | 43.2 | top |  |
| 15 | Innervating Band (18701) | 41.6 |  |  |  | 41.6 | 36.6 | 41.6 | 25.3 | 29.9 | 43.3 | 50.8 | top |  |
| 16 | Tracker's Signet of Vigilance (275975) | 49.6 |  |  |  | 49.6 | 49.3 | 49.6 | 37.9 | 32.9 | 46.6 | 43.4 | top, guide |  |
| 17 | Jasper Link of Eluding (11978, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 18 | Peridot Circle of Eluding (11979, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 19 | Opal Ring of Eluding (11980, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 19 | Opal Ring of the Monkey (11980, suffix 614) | 37.0 |  |  |  | 37.0 | 32.9 | 37.0 | 23.6 | 27.3 | 36.6 | 41.7 | top |  |
| 20 | Quicksilver Ring of Eluding (11991, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 22 | Obsidian Band of Eluding (12004, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 23 | Granite Ring of Eluding (12005, suffix 1760) | 35.3 |  |  |  | 35.3 | 30.2 | 35.3 | 11.7 | 18.0 | 45.2 | 49.1 | top |  |
| 24 | Cutthroat's Signet (272408) | 38.3 |  |  |  | 38.3 | 48.9 | 38.3 | 23.2 | 27.4 | 40.0 | 47.0 | top, guide |  |
| 25 | Band of the Steadfast Hero (22331) | 48.1 |  |  |  | 48.1 | 43.5 | 48.1 | 31.3 | 29.9 | 46.6 | 43.7 | top |  |
| 26 | Purified Loop (278927) | 47.0 |  |  |  | 47.0 | 42.4 | 47.0 | 30.2 | 29.2 | 43.5 | 40.6 | top |  |
| 33 | Ezra's Seal of Authenticity (276396) | 45.0 |  |  |  | 45.0 | 40.7 | 45.0 | 26.1 | 28.4 | 46.1 | 44.7 | top |  |
| 34 | Ring of Demonic Potency (18315) | 43.6 |  |  |  | 43.6 | 39.0 | 43.6 | 27.4 | 25.8 | 42.6 | 39.9 | top |  |
| 35 | Nighthunt Signet (278547) | 40.9 |  |  |  | 40.9 | 37.5 | 40.9 | 28.0 | 31.1 | 39.3 | 43.3 | top |  |
| 36 | Signet of Darkhallow (278981) | 24.5 |  |  |  | 24.5 | 43.3 | 24.5 | 19.8 | 19.6 | 20.4 | 18.5 | top |  |
| 37 | Naglering (11669) | 42.0 | 0.3 |  |  | 42.3 | 38.9 | 42.3 | 29.0 | 27.6 | 39.4 | 36.5 | top |  |
| 39 | Ring of Root and Star (278506) | 40.4 |  |  |  | 40.4 | 42.1 | 40.4 | 34.5 | 30.1 | 35.9 | 33.4 | top |  |
| 42 | Myrmidon's Signet (2246) | 40.8 |  |  |  | 40.8 | 37.6 | 40.8 | 29.1 | 32.1 | 37.1 | 39.4 | top, guide |  |
| 43 | Initiate's Signet of Vigilance (275971) | 39.6 |  |  |  | 39.6 | 40.1 | 39.6 | 31.0 | 26.1 | 37.7 | 35.1 | top |  |
| 44 | Warden's Signet of Ferocity (275981) | 25.6 |  |  |  | 25.6 | 40.0 | 25.6 | 20.9 | 21.9 | 20.2 | 18.7 | top |  |
| 48 | Ring of Binding (18813) | 35.0 |  |  |  | 35.0 | 34.9 | 35.0 | 26.5 | 21.3 | 35.9 | 34.3 | top |  |
| 51 | Band of Flesh (13373) | 35.0 |  |  |  | 35.0 | 33.0 | 35.0 | 26.7 | 28.2 | 29.5 | 29.2 | top |  |
| 62 | Warden's Signet of Brilliance (275982) | 29.0 |  |  |  | 29.0 | 29.5 | 29.0 | 26.7 | 25.0 | 23.3 | 22.8 | top |  |
| 114 | The Postmaster's Seal (13392) | 15.1 |  |  | 2.1 | 17.3 | 14.5 | 17.3 | 12.7 | 10.4 | 13.3 | 12.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 60.4 |  |  |  | 60.4 | 51.1 | 60.4 | 27.2 | 29.4 | 71.1 | 69.8 | top, current |  |
| 2 | Vigilance Charm (18370) | 2.3 | 68.4 |  |  | 70.8 | 71.0 | 70.8 | 70.7 | 70.8 | 71.0 | 71.0 | top, guide |  |
| 3 | Frostwolf Insignia Rank 6 (17909) | 51.7 |  |  |  | 51.7 | 44.2 | 51.7 | 13.5 | 23.4 | 68.1 | 70.4 | top, current: unmodelled use |  |
| 4 | The Lion Horn of Stormwind (14557) | 33.0 | 27.2 |  |  | 60.2 | 56.0 | 60.2 | 45.4 | 42.8 | 63.3 | 61.3 | top |  |
| 5 | Defender's Grip Stabilizer (272440) | 53.7 |  |  |  | 53.7 | 46.7 | 53.7 | 29.5 | 25.3 | 58.6 | 55.5 | top, guide |  |
| 6 | Seed of Eternity (278208) | 55.9 |  |  |  | 55.9 | 49.8 | 55.9 | 34.2 | 31.6 | 56.1 | 52.7 | top |  |
| 7 | Smotts' Compass (4130) | 25.9 |  |  |  | 25.9 | 22.1 | 25.9 | 6.7 | 11.7 | 34.0 | 35.2 | top |  |
| 8 | Mark of Tyranny (13966) | 25.9 |  |  |  | 25.9 | 22.1 | 25.9 | 6.7 | 11.7 | 34.0 | 35.2 | top, guide |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 25.9 |  |  |  | 25.9 | 22.1 | 25.9 | 6.7 | 11.7 | 34.0 | 35.2 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 25.9 |  |  |  | 25.9 | 22.1 | 25.9 | 6.7 | 11.7 | 34.0 | 35.2 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 25.9 |  |  |  | 25.9 | 22.1 | 25.9 | 6.7 | 11.7 | 34.0 | 35.2 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 25.9 |  |  |  | 25.9 | 22.1 | 25.9 | 6.7 | 11.7 | 34.0 | 35.2 | top, unvalued: unmodelled use |  |
| 13 | Flamebreak Talisman (280071) | 0.0 | 33.7 |  |  | 33.7 | 33.7 | 33.7 | 34.2 | 33.7 | 33.7 | 33.7 | top |  |
| 14 | Fingerbreaker Stamp (276743) | 24.8 |  |  |  | 24.8 | 21.6 | 24.8 | 13.6 | 11.7 | 27.1 | 25.6 | top |  |
| 15 | The Hanging Thread (278939) | 23.6 |  |  |  | 23.6 | 25.4 | 23.6 | 21.6 | 21.5 | 20.6 | 19.4 | top |  |
| 16 | Demon's Blood (10779) | 22.3 |  |  |  | 22.3 | 22.5 | 22.3 | 16.1 | 14.0 | 24.5 | 23.4 | top |  |
| 17 | Darkmoon Card: Heroism (19287) | 0.0 | 24.4 |  |  | 24.4 | 24.4 | 24.4 | 24.4 | 24.4 | 24.4 | 24.4 | top |  |
| 18 | Adaptive Combat Assistant (272437) | 0.2 | 14.8 |  |  | 15.0 | 20.0 | 15.0 | 21.3 | 17.2 | 14.4 | 14.2 | top |  |
| 19 | Prism of Duality (278304) | 0.0 | 2.1 |  |  | 2.1 | 20.4 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | top |  |
| 20 | Force of Will (11810) | 16.5 | 1.8 |  |  | 18.3 | 16.2 | 18.3 | 10.9 | 9.6 | 19.9 | 18.9 | top |  |
| 21 | Shen'dralar Relic (277559) | 18.2 |  |  |  | 18.2 | 18.0 | 18.2 | 15.7 | 15.4 | 14.6 | 14.0 | top |  |
| 22 | Defiler's Talisman (20072) | 17.6 |  |  |  | 17.6 | 16.6 | 17.6 | 13.8 | 14.6 | 13.2 | 12.0 | top, unvalued: unmodelled use |  |
| 23 | Relentless Raider's Seal (272060) | 17.5 |  |  |  | 17.5 | 17.0 | 17.5 | 14.5 | 14.7 | 13.7 | 12.9 | top |  |
| 24 | Scalding Flamehoof (280074) | 16.5 |  |  |  | 16.5 | 14.2 | 16.5 | 10.2 | 10.6 | 15.5 | 17.3 | top |  |
| 28 | Golden Banana (270226) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | top |  |
| 30 | Defiler's Talisman (21115) | 14.7 |  |  |  | 14.7 | 13.8 | 14.7 | 11.5 | 12.2 | 11.0 | 10.0 | top, unvalued: unmodelled use |  |
| 31 | Blackhand's Breadth (13965) | 4.9 | 7.5 |  |  | 12.4 | 13.8 | 12.4 | 14.4 | 11.8 | 11.5 | 12.3 | top |  |
| 33 | Chained Essence of Eranikus (10455) | 0.0 | 13.2 |  |  | 13.2 | 13.2 | 13.2 | 13.2 | 13.2 | 13.2 | 13.2 | top, guide |  |
| 36 | Everlook Pathcarver (274759) | 3.2 | 7.6 |  |  | 10.8 | 11.3 | 10.8 | 11.2 | 10.3 | 11.4 | 12.2 | top |  |
| 37 | Ultra-Flash Shadow Reflector (18639) | 7.7 |  |  |  | 7.7 | 10.8 | 7.7 | 9.4 | 8.2 | 8.6 | 8.4 | unvalued: unmodelled use |  |
| 69 | Heart of Noxxion (17744) | 1.9 |  |  |  | 1.9 | 2.2 | 1.9 | 2.2 | 1.6 | 2.3 | 2.8 | unvalued: unmodelled use |  |
| 74 | Ankh of Life (1713) | 1.5 |  |  |  | 1.5 | -0.8 | 1.5 | -0.5 | -3.2 | 0.2 | 0.5 | unvalued: unmodelled use |  |
| 78 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.6 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (39 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 183.3 |  |  | 183.3 | 183.3 | 183.3 | 183.3 | 183.3 | 183.3 | 183.3 | top, current |  |
| 2 | Amalgamation Splitter (280207) | 39.7 | 13.7 | 45.5 |  | 98.9 | 94.1 | 98.9 | 83.5 | 87.8 | 100.2 | 107.2 | top |  |
| 3 | Greenhammer (279261) | 32.8 |  | 55.6 |  | 88.3 | 100.3 | 88.3 | 77.4 | 80.3 | 86.6 | 89.9 | top, guide |  |
| 4 | Bandalar's Grasp (278209) | 36.1 |  | 41.3 |  | 77.4 | 94.9 | 77.4 | 74.9 | 75.1 | 75.0 | 74.5 | top |  |
| 5 | The Tangleclaw (278668) | 45.5 |  | 43.6 |  | 89.0 | 90.6 | 89.0 | 84.3 | 83.9 | 85.3 | 83.6 | top |  |
| 6 | Stormwraith's Talon (278220) | 30.2 |  | 56.5 |  | 86.7 | 89.7 | 86.7 | 85.0 | 82.0 | 83.5 | 86.1 | top |  |
| 7 | Deceit (228162) | 39.1 |  | 44.9 |  | 84.0 | 79.5 | 84.0 | 62.1 | 67.6 | 88.9 | 89.1 | top |  |
| 8 | Edge of Obsession (278670) | 35.4 |  | 37.9 |  | 73.3 | 68.8 | 73.3 | 58.8 | 62.9 | 75.7 | 83.0 | top |  |
| 9 | Beastbreaker (278222) | 12.1 |  | 70.5 |  | 82.6 | 82.2 | 82.6 | 80.4 | 80.9 | 80.1 | 79.4 | top |  |
| 10 | Secare'alas, Edge of Shattering Skies (278461) | 11.7 | 6.7 | 44.6 |  | 63.1 | 82.2 | 63.1 | 60.6 | 61.1 | 60.1 | 59.3 | top |  |
| 11 | Dreadmire Hatchet (278227) | 13.1 |  | 68.7 |  | 81.7 | 81.4 | 81.7 | 79.5 | 80.0 | 79.5 | 78.8 | top |  |
| 12 | Deepscar Knucklebreaker (278555) | 11.7 |  | 69.2 |  | 80.9 | 81.3 | 80.9 | 80.2 | 79.3 | 78.6 | 78.5 | top |  |
| 13 | Dream's Divide (279513) | 44.0 |  | 20.7 |  | 64.7 | 79.9 | 64.7 | 59.3 | 60.0 | 59.6 | 58.5 | top |  |
| 14 | Eskhandar's Right Claw (18203) | 0.0 | 7.7 | 69.5 | 1.3 | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | top |  |
| 15 | Ironfoe (11684) | 0.0 | 23.4 | 52.8 |  | 76.2 | 76.2 | 76.2 | 76.2 | 76.2 | 76.2 | 76.2 | top, guide |  |
| 16 | Mastersmith's Hammer (18048) | 33.6 |  | 27.2 |  | 60.8 | 76.1 | 60.8 | 57.3 | 57.8 | 57.0 | 56.1 | top |  |
| 17 | Bagh Nakh (250618) | 32.0 |  | 33.7 |  | 65.7 | 61.5 | 65.7 | 52.4 | 56.2 | 68.1 | 74.9 | top |  |
| 18 | Well Balanced Axe (18347) | 34.1 |  | 35.0 |  | 69.0 | 65.1 | 69.0 | 56.3 | 59.8 | 69.4 | 74.7 | top |  |
| 19 | Matron's Call (278551) | 37.4 |  | 36.5 |  | 73.9 | 71.6 | 73.9 | 67.8 | 65.6 | 68.4 | 67.9 | top |  |
| 20 | Timeworn Mace (18376) | 23.4 |  | 50.1 |  | 73.4 | 72.7 | 73.4 | 69.2 | 69.6 | 68.6 | 66.9 | top |  |
| 21 | Lefty's Brass Knuckle (22317) | 24.6 |  | 37.5 |  | 62.1 | 58.9 | 62.1 | 51.3 | 54.5 | 66.2 | 73.0 | top |  |
| 22 | Bone Slicing Hatchet (18737) | 32.0 |  | 31.4 |  | 63.4 | 59.2 | 63.4 | 50.1 | 53.9 | 65.8 | 72.6 | top |  |
| 23 | Deathbringer (17068) | 0.0 | 9.7 | 60.5 |  | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | top |  |
| 24 | Riftbite (278665) | 0.0 |  | 70.0 |  | 70.0 | 70.0 | 70.0 | 70.0 | 70.0 | 70.0 | 70.0 | top |  |
| 25 | Cinderedge Crescent (280029) | 18.6 |  | 50.9 |  | 69.5 | 69.5 | 69.5 | 67.3 | 66.7 | 65.4 | 64.8 | top |  |
| 29 | Bloodfist (11744) | 10.0 | 7.6 | 46.8 |  | 64.5 | 64.1 | 64.5 | 62.6 | 63.0 | 62.3 | 61.7 | top |  |
| 33 | Wraith Scythe (11920) | 0.0 | 20.9 | 42.1 |  | 63.0 | 63.0 | 63.0 | 63.0 | 63.0 | 63.0 | 63.0 | top |  |
| 34 | Flurry Axe (871) | 0.0 | 23.3 | 39.3 |  | 62.6 | 62.6 | 62.6 | 62.6 | 62.6 | 62.6 | 62.6 | top |  |
| 50 | Hand of Edward the Odd (2243) | 31.5 | 1.6 | 24.6 |  | 57.8 | 56.5 | 57.8 | 53.0 | 50.7 | 54.8 | 54.9 | guide |  |
| 55 | Fist of Stone (17733) | 16.8 |  | 39.7 |  | 56.4 | 54.5 | 56.4 | 52.1 | 51.7 | 51.9 | 50.9 | unvalued: unmodelled chance on hit |  |
| 95 | Hurd Smasher (13198) | 0.0 |  | 47.1 |  | 47.1 | 47.1 | 47.1 | 47.1 | 47.1 | 47.1 | 47.1 | unvalued: unmodelled chance on hit |  |
| 104 | Fist of the Damned (10804) | 8.3 |  | 37.1 |  | 45.3 | 44.2 | 45.3 | 41.6 | 40.9 | 46.1 | 45.6 | unvalued: unmodelled chance on hit |  |
| 114 | Fist of Stone (17943) | 4.5 |  | 38.7 |  | 43.2 | 43.3 | 43.2 | 42.6 | 42.3 | 42.4 | 42.0 | unvalued: unmodelled chance on hit |  |
| 121 | Masterwork Stormhammer (12794) | 0.0 | 2.5 | 38.7 |  | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | guide |  |
| 125 | Serenity (12781) | 0.0 |  | 39.8 |  | 39.8 | 39.8 | 39.8 | 39.8 | 39.8 | 39.8 | 39.8 | unvalued: unmodelled chance on hit |  |
| 135 | Demonfork (12621) | 0.0 |  | 36.4 |  | 36.4 | 36.4 | 36.4 | 36.4 | 36.4 | 36.4 | 36.4 | unvalued: unmodelled chance on hit |  |
| 152 | Keris of Zul'Serak (12582) | 0.0 | 1.9 | 29.4 |  | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | guide |  |
| 166 | Julie's Dagger (6660) | 0.0 |  | 25.4 |  | 25.4 | 25.4 | 25.4 | 25.4 | 25.4 | 25.4 | 25.4 | unvalued: unmodelled chance on hit |  |
| 167 | Enchanted Azsharite Felbane Dagger (10697) | 1.9 |  | 22.4 |  | 24.3 | 24.5 | 24.3 | 24.2 | 24.3 | 24.3 | 24.3 | unvalued: unmodelled use |  |

## offhand (59 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 359.8 |  |  |  | 359.8 | 351.5 | 359.8 | 286.5 | 268.5 | 331.8 | 306.9 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 358.3 |  |  |  | 358.3 | 352.5 | 358.3 | 298.1 | 273.2 | 321.2 | 292.9 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 332.0 |  |  |  | 332.0 | 345.7 | 332.0 | 285.0 | 262.6 | 291.1 | 264.8 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 316.7 |  |  |  | 316.7 | 316.4 | 316.7 | 275.0 | 251.9 | 276.5 | 252.3 | top, top shield, guide |  |
| 5 | Draconian Deflector (12602) | 301.0 |  |  |  | 301.0 | 294.6 | 301.0 | 246.9 | 224.9 | 273.8 | 250.3 | top, top shield |  |
| 6 | The Immovable Object (19321) | 290.5 |  |  |  | 290.5 | 287.0 | 290.5 | 250.6 | 229.9 | 264.2 | 242.9 | top, top shield |  |
| 7 | Darrowshire Strongguard (14002) | 283.4 |  |  |  | 283.4 | 279.9 | 283.4 | 238.2 | 217.8 | 254.3 | 232.3 | top, top shield |  |
| 8 | Antique Bulwark (281637) | 282.9 |  |  |  | 282.9 | 277.2 | 282.9 | 232.8 | 213.7 | 254.4 | 232.3 | top, top shield |  |
| 9 | Bloodfur Bulwark (280063) | 274.4 |  |  |  | 274.4 | 269.3 | 274.4 | 207.3 | 196.4 | 260.9 | 238.3 | top, top shield |  |
| 10 | Sacred Protector (16998) | 271.6 |  |  |  | 271.6 | 269.6 | 271.6 | 231.9 | 214.3 | 236.6 | 214.9 | top, top shield |  |
| 11 | Observer's Shield (18485) | 257.7 |  |  |  | 257.7 | 271.5 | 257.7 | 220.2 | 202.4 | 225.3 | 204.6 | top, top shield |  |
| 12 | Raptorscale Bulwark (280014) | 270.3 |  |  |  | 270.3 | 267.3 | 270.3 | 225.3 | 209.4 | 247.0 | 227.5 | top |  |
| 13 | Crest of Supremacy (10835) | 269.9 |  |  |  | 269.9 | 264.5 | 269.9 | 221.5 | 205.1 | 244.6 | 227.7 | top |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1678) | 268.9 |  |  |  | 268.9 | 263.5 | 268.9 | 174.1 | 171.6 | 266.8 | 241.8 | top, top shield |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1678) | 268.9 |  |  |  | 268.9 | 263.5 | 268.9 | 174.1 | 171.6 | 266.8 | 241.8 | top, top shield |  |
| 15 | Hyperion Shield of the Defender (10367, suffix 990423) | 264.9 |  |  |  | 264.9 | 261.3 | 264.9 | 222.8 | 204.9 | 236.4 | 215.7 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1678) | 268.9 |  |  |  | 268.9 | 263.5 | 268.9 | 174.1 | 171.6 | 266.8 | 241.8 | top, top shield |  |
| 16 | Exalted Shield of the Defender (14982, suffix 990423) | 264.9 |  |  |  | 264.9 | 261.3 | 264.9 | 222.8 | 204.9 | 236.4 | 215.7 | top |  |
| 16 | Exalted Shield of the Monkey (14982, suffix 612) | 264.6 |  |  |  | 264.6 | 260.1 | 264.6 | 220.7 | 206.9 | 239.0 | 225.6 | top |  |
| 17 | Barrier Shield (18499) | 268.6 |  |  |  | 268.6 | 263.8 | 268.6 | 203.7 | 191.1 | 261.0 | 239.4 | top, top shield |  |
| 18 | Skullflame Shield (1168) | 264.9 | 1.7 |  |  | 266.6 | 267.9 | 266.6 | 232.5 | 212.0 | 236.5 | 214.9 | top, top shield, guide |  |
| 19 | Husk of Nerub'enkan (13529) | 267.2 |  |  |  | 267.2 | 265.3 | 267.2 | 228.0 | 209.1 | 236.8 | 216.2 | top |  |
| 20 | Triumphant Shield of Agility (15687, suffix 358) | 259.4 |  |  |  | 259.4 | 254.3 | 259.4 | 214.2 | 201.0 | 239.1 | 229.5 | top |  |
| 20 | Triumphant Shield of the Monkey (15687, suffix 614) | 266.1 |  |  |  | 266.1 | 261.5 | 266.1 | 221.9 | 208.1 | 240.1 | 226.6 | top |  |
| 21 | Mercurial Guard of Blocking (10158, suffix 1678) | 265.5 |  |  |  | 265.5 | 260.1 | 265.5 | 171.0 | 168.9 | 263.5 | 238.8 | top, top shield |  |
| 22 | Rattlecage Buckler (14528) | 265.1 |  |  |  | 265.1 | 264.8 | 265.1 | 228.0 | 209.5 | 233.0 | 212.0 | top |  |
| 23 | Draconian Aegis of the Legion (22336) | 264.7 |  |  |  | 264.7 | 263.9 | 264.7 | 228.8 | 210.4 | 233.7 | 212.7 | top |  |
| 24 | Avalanchion's Stony Hide (18673) | 264.0 |  |  |  | 264.0 | 261.3 | 264.0 | 227.0 | 209.3 | 235.6 | 215.4 | top |  |
| 25 | A Bigger Shield (260210) | 263.5 |  |  |  | 263.5 | 258.4 | 263.5 | 217.4 | 201.6 | 238.9 | 222.9 | top |  |
| 26 | Intricately Runed Shield (18696) | 263.5 |  |  |  | 263.5 | 260.7 | 263.5 | 228.1 | 208.6 | 241.4 | 222.2 | top |  |
| 27 | Burrow Barricade (274418) | 262.0 |  |  |  | 262.0 | 260.5 | 262.0 | 224.9 | 207.8 | 228.1 | 206.8 | top |  |
| 28 | Argent Defender (13243) | 261.8 |  |  |  | 261.8 | 260.4 | 261.8 | 225.2 | 207.4 | 229.6 | 208.4 | top |  |
| 32 | Demon Guard of Blocking (10366, suffix 1675) | 252.9 |  |  |  | 252.9 | 248.8 | 252.9 | 174.9 | 169.3 | 245.3 | 222.4 | top |  |
| 35 | Heroic Guard of Blocking (15887, suffix 1675) | 249.7 |  |  |  | 249.7 | 245.6 | 249.7 | 172.2 | 166.8 | 242.7 | 220.1 | top |  |
| 92 | High Councillor's Scepter of Agility (15941, suffix 358) | 30.4 |  |  |  | 30.4 | 25.8 | 30.4 | 16.0 | 20.2 | 35.6 | 44.6 | top held |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 37.0 |  |  |  | 37.0 | 32.9 | 37.0 | 23.6 | 27.3 | 36.6 | 41.7 | top held |  |
| 93 | Master's Rod of Agility (15942, suffix 358) | 30.4 |  |  |  | 30.4 | 25.8 | 30.4 | 16.0 | 20.2 | 35.6 | 44.6 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 37.0 |  |  |  | 37.0 | 32.9 | 37.0 | 23.6 | 27.3 | 36.6 | 41.7 | top held |  |
| 94 | Eternal Rod of Agility (15989, suffix 358) | 30.4 |  |  |  | 30.4 | 25.8 | 30.4 | 16.0 | 20.2 | 35.6 | 44.6 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 37.0 |  |  |  | 37.0 | 32.9 | 37.0 | 23.6 | 27.3 | 36.6 | 41.7 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 28.5 |  |  |  | 28.5 | 24.2 | 28.5 | 15.0 | 18.9 | 33.4 | 41.8 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 33.6 |  |  |  | 33.6 | 29.9 | 33.6 | 21.5 | 24.8 | 33.3 | 37.9 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 28.5 |  |  |  | 28.5 | 24.2 | 28.5 | 15.0 | 18.9 | 33.4 | 41.8 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 33.6 |  |  |  | 33.6 | 29.9 | 33.6 | 21.5 | 24.8 | 33.3 | 37.9 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 28.5 |  |  |  | 28.5 | 24.2 | 28.5 | 15.0 | 18.9 | 33.4 | 41.8 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 33.6 |  |  |  | 33.6 | 29.9 | 33.6 | 21.5 | 24.8 | 33.3 | 37.9 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 28.5 |  |  |  | 28.5 | 24.2 | 28.5 | 15.0 | 18.9 | 33.4 | 41.8 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 33.6 |  |  |  | 33.6 | 29.9 | 33.6 | 21.5 | 24.8 | 33.3 | 37.9 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 26.6 |  |  |  | 26.6 | 22.5 | 26.6 | 14.0 | 17.7 | 31.2 | 39.0 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 26.6 |  |  |  | 26.6 | 22.5 | 26.6 | 14.0 | 17.7 | 31.2 | 39.0 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 26.6 |  |  |  | 26.6 | 22.5 | 26.6 | 14.0 | 17.7 | 31.2 | 39.0 | top held |  |
| 103 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 30.3 |  |  |  | 30.3 | 26.9 | 30.3 | 19.3 | 22.3 | 29.9 | 34.1 | top held |  |
| 105 | Tome of Knowledge (13385) | 31.9 |  |  |  | 31.9 | 28.8 | 31.9 | 20.7 | 23.4 | 30.8 | 34.3 | top held |  |
| 109 | Despair's End (278405) | 30.9 |  |  |  | 30.9 | 29.3 | 30.9 | 23.6 | 24.6 | 23.6 | 21.9 | top held |  |
| 111 | Tome of the Darkspear Prophecy (272087) | 29.9 |  |  |  | 29.9 | 28.3 | 29.9 | 23.2 | 24.3 | 22.8 | 21.0 | top held |  |
| 112 | Ancient Cornerstone Grimoire (17067) | 24.0 | 3.3 |  |  | 27.4 | 25.0 | 27.4 | 20.8 | 19.8 | 21.7 | 20.9 | top held |  |
| 128 | Furbolg Medicine Pouch (16768) | 14.7 |  |  |  | 14.7 | 13.8 | 14.7 | 11.5 | 12.2 | 11.0 | 10.0 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 2.7 |  |  |  | 2.7 | 1.8 | 2.7 | 1.8 | 0.6 | 2.1 | 2.2 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -24.4 |  |  |  | -24.4 | -23.4 | -24.4 | -14.6 | -22.1 | -31.7 | -39.9 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | 5.1 | 5.1 | 5.1 | 5.1 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

