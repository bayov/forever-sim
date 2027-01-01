# Shortlist: shaman_warden_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a2a76dd55ed4a79b6a6e`, in 5m10s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.5% (above 8% hit), Defense 374.0 (below 440 Defense), miss+dodge+parry+block 66.8% (below uncrushable).

Final set: hit 9.5% (above 8% hit), Defense 388.0 (below 440 Defense), miss+dodge+parry+block 66.1% (below uncrushable).

Weights per point (the six largest):

- current: Parry 21.2586, Dodge 20.2222, Crit 6.2633, MeleeHaste 6.1328, Defense 3.3866, SpellHaste -2.9403
- below 8% hit: Dodge 20.5933, Parry 19.9050, Hit 13.0250, Crit 5.7354, MeleeHaste 5.3040, Defense 3.2716
- above 8% hit: Parry 21.2586, Dodge 20.2222, Crit 6.2633, MeleeHaste 6.1328, Defense 3.3866, SpellHaste -2.9403
- below 440 Defense: Parry 10.8420, Dodge 10.2369, Block -5.5617, Crit 4.8517, MeleeHaste 4.4646, Defense 2.6186
- above 440 Defense: Dodge 21.8140, Parry 18.8495, Crit 4.9952, Defense 2.7536, SpellHaste -2.5807, MeleeHaste 1.6820
- below uncrushable: Parry 34.4646, Dodge 34.1091, Block 12.3631, SpellHaste -4.8532, Defense 4.7113, Crit 4.4459
- above uncrushable: Parry 44.7293, Dodge 43.6198, Block 26.2576, Crit 6.2003, Defense 5.6141, MeleeHaste 5.3443

## head (47 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 128.4 |  |  |  | 128.4 | 137.8 | 128.4 | 96.6 | 91.9 | 123.5 | 179.2 | top, current | yes |
| 2 | Mask of the Dreadmother (278936) | 128.1 |  |  |  | 128.1 | 124.2 | 128.1 | 103.0 | 94.1 | 129.4 | 166.6 | top |  |
| 3 | Howling Peak Helm (279515) | 120.3 |  |  |  | 120.3 | 114.6 | 120.3 | 92.5 | 86.6 | 113.4 | 161.3 | top |  |
| 4 | Outlaw's Collar (279253) | 114.9 |  |  |  | 114.9 | 108.6 | 114.9 | 89.4 | 80.8 | 102.0 | 143.6 | top |  |
| 5 | Helm of Narv (2245) | 122.7 |  |  |  | 122.7 | 118.0 | 122.7 | 99.1 | 85.8 | 105.8 | 141.8 | top, guide |  |
| 6 | Mask of Festering Madness (278237) | 94.3 |  |  |  | 94.3 | 103.5 | 94.3 | 70.6 | 67.1 | 95.0 | 141.1 | top |  |
| 7 | Beaststalker's Cap (16677) | 103.7 |  |  | 4.3 | 107.9 | 104.1 | 107.9 | 86.5 | 78.8 | 99.0 | 136.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Shapeshifter's Helm (270117) | 90.2 |  |  |  | 90.2 | 85.8 | 90.2 | 68.0 | 67.3 | 98.4 | 135.6 | top |  |
| 9 | Roostkeeper's Visage (278273) | 121.1 |  |  |  | 121.1 | 119.5 | 121.1 | 103.7 | 86.8 | 112.5 | 133.2 | top |  |
| 10 | Dinofrill Casque (280019) | 110.7 |  |  |  | 110.7 | 105.1 | 110.7 | 87.8 | 77.8 | 95.8 | 130.5 | top, guide |  |
| 11 | Thaloruun, Crown of the Wild King (278488) | 95.9 |  |  |  | 95.9 | 90.3 | 95.9 | 73.8 | 67.8 | 88.0 | 129.4 | top |  |
| 12 | Triumphant Skullcap of Agility (15684, suffix 370) | 77.6 |  |  |  | 77.6 | 69.9 | 77.6 | 52.8 | 56.2 | 82.7 | 128.4 | top |  |
| 12 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 96.2 |  |  |  | 96.2 | 90.7 | 96.2 | 74.5 | 67.4 | 87.3 | 122.3 | top |  |
| 13 | Masterwork Circlet of Agility (10272, suffix 370) | 77.2 |  |  |  | 77.2 | 69.5 | 77.2 | 52.4 | 55.9 | 82.4 | 128.0 | top |  |
| 13 | Masterwork Circlet of the Monkey (10272, suffix 635) | 92.4 |  |  |  | 92.4 | 87.2 | 92.4 | 71.7 | 64.8 | 83.6 | 116.9 | top |  |
| 14 | Backwood Helm (18421) | 95.7 |  |  |  | 95.7 | 91.8 | 95.7 | 75.3 | 70.3 | 88.2 | 124.7 | top, guide |  |
| 15 | Mercurial Circlet of Agility (10160, suffix 369) | 75.1 |  |  |  | 75.1 | 67.7 | 75.1 | 51.1 | 54.4 | 79.9 | 124.0 | top |  |
| 15 | Mercurial Circlet of the Monkey (10160, suffix 635) | 91.9 |  |  |  | 91.9 | 86.7 | 91.9 | 71.3 | 64.4 | 83.3 | 116.5 | top |  |
| 16 | Magnificent Helmet of Agility (15670, suffix 369) | 74.6 |  |  |  | 74.6 | 67.2 | 74.6 | 50.7 | 54.0 | 79.6 | 123.6 | top |  |
| 17 | Black Dragonscale Helm (252605) | 85.7 |  |  |  | 85.7 | 82.6 | 85.7 | 65.2 | 65.3 | 84.1 | 121.2 | top |  |
| 18 | Hood of Fractured Halls (278972) | 88.6 |  |  |  | 88.6 | 107.7 | 88.6 | 69.1 | 64.9 | 85.0 | 120.6 | top |  |
| 19 | Shadowcraft Cap (16707) | 82.4 |  |  | 4.3 | 86.7 | 83.3 | 86.7 | 68.6 | 64.2 | 83.5 | 119.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Impenetrable Helmet of Agility (15664, suffix 368) | 72.6 |  |  |  | 72.6 | 65.4 | 72.6 | 49.4 | 52.5 | 77.2 | 119.6 | top |  |
| 22 | Spiritcaller Headdress (280963) | 98.9 |  |  | 1.0 | 99.9 | 115.7 | 99.9 | 88.0 | 71.9 | 75.1 | 83.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Warbear Helm (252485) | 100.8 |  |  |  | 100.8 | 98.0 | 100.8 | 82.7 | 70.8 | 86.8 | 115.6 | top |  |
| 34 | Savage Gladiator Helm (11729) | 98.5 |  |  | 1.2 | 99.7 | 96.5 | 99.7 | 82.1 | 70.0 | 84.2 | 109.7 | top, guide |  |
| 35 | Helm of the Murkwatch (278417) | 89.1 |  |  |  | 89.1 | 107.2 | 89.1 | 81.5 | 65.5 | 67.8 | 75.4 | top |  |
| 41 | Spiritcaller Crown (280957) | 98.0 |  |  | 2.9 | 100.9 | 101.8 | 100.9 | 90.9 | 72.9 | 76.9 | 87.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 43 | Starsong Circlet (278457) | 73.3 |  |  |  | 73.3 | 100.5 | 73.3 | 65.2 | 52.8 | 55.0 | 60.9 | top |  |
| 45 | Helmet of Ten Storms (16947) | 97.6 |  |  |  | 97.6 | 99.9 | 97.6 | 91.4 | 71.7 | 76.2 | 86.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Bone Ring Helm (14539) | 92.5 |  |  |  | 92.5 | 91.4 | 92.5 | 78.5 | 65.7 | 80.9 | 98.7 | top |  |
| 51 | Dreamcaller's Visage (278206) | 94.8 |  |  |  | 94.8 | 95.6 | 94.8 | 85.1 | 67.8 | 69.6 | 78.4 | top |  |
| 55 | Phantomspeaker Mask (278450) | 89.9 |  |  |  | 89.9 | 92.7 | 89.9 | 82.4 | 67.6 | 68.5 | 77.7 | top |  |
| 57 | Spiritcaller Helmet (280951) | 87.6 |  |  | 0.7 | 88.3 | 91.0 | 88.3 | 81.6 | 66.5 | 67.2 | 76.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 58 | Crown of Tyranny (13359) | 90.7 |  |  |  | 90.7 | 89.2 | 90.7 | 78.7 | 62.6 | 66.0 | 74.2 | top |  |
| 60 | Face of The Five Thunders (227021) | 84.4 |  |  | 4.3 | 88.7 | 90.1 | 88.7 | 80.0 | 66.9 | 68.5 | 76.6 | top |  |
| 63 | Coif of The Five Thunders (227002) | 79.5 |  |  | 4.3 | 83.7 | 86.5 | 83.7 | 74.6 | 63.3 | 64.5 | 71.7 | set partner |  |
| 70 | Crown of The Five Thunders (227013) | 77.1 |  |  | 4.3 | 81.3 | 83.7 | 81.3 | 75.0 | 62.5 | 63.0 | 71.3 | set partner |  |
| 78 | Coif of Elements (16667) | 66.4 |  |  | 4.5 | 70.9 | 74.4 | 70.9 | 66.6 | 55.3 | 56.2 | 62.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Defias Enforcer's Mask (287019) | 53.9 |  |  |  | 53.9 | 53.3 | 53.9 | 48.0 | 34.7 | 37.4 | 45.3 | unvalued: set not in the sim |  |
| 118 | Dreadmist Mask (16698) | 41.4 |  |  | 4.5 | 45.9 | 49.7 | 45.9 | 44.7 | 37.1 | 37.2 | 41.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Wildheart Cowl (16720) | 38.9 |  |  | 5.4 | 44.3 | 48.6 | 44.3 | 44.3 | 37.3 | 36.7 | 41.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Devout Crown (16693) | 36.3 |  |  | 4.5 | 40.8 | 44.8 | 40.8 | 40.5 | 33.7 | 33.4 | 37.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Crown (16686) | 34.9 |  |  | 4.5 | 39.4 | 42.3 | 39.4 | 37.4 | 31.7 | 32.1 | 34.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | The Postmaster's Band (13390) | 33.7 |  |  | 2.1 | 35.8 | 39.5 | 35.8 | 35.2 | 29.6 | 29.4 | 32.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | 6.6 | 5.4 | 5.7 | 6.3 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 53.1 |  |  |  | 53.1 | 50.8 | 53.1 | 32.7 | 47.6 | 78.9 | 106.1 | top, guide |  |
| 2 | Oath of Elune (278538) | 69.7 |  |  |  | 69.7 | 70.0 | 69.7 | 52.9 | 57.8 | 81.4 | 98.6 | top, current |  |
| 3 | Evil Eye Pendant (18381) | 47.2 |  |  |  | 47.2 | 42.7 | 47.2 | 30.9 | 36.6 | 63.9 | 93.2 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 49.0 |  |  |  | 49.0 | 44.9 | 49.0 | 33.6 | 35.6 | 53.6 | 84.6 | top, guide |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 34.3 |  |  |  | 34.3 | 32.5 | 34.3 | 17.8 | 32.2 | 52.6 | 76.0 | top |  |
| 5 | Prismatic Pendant of the Defender (12048, suffix 990423) | 35.8 |  |  |  | 35.8 | 35.5 | 35.8 | 30.5 | 26.2 | 35.1 | 40.7 | top |  |
| 6 | Jungle Necklace of Eluding (12046, suffix 1769) | 32.7 |  |  |  | 32.7 | 31.1 | 32.7 | 16.9 | 31.1 | 50.6 | 72.4 | top |  |
| 6 | Jungle Necklace of the Defender (12046, suffix 990424) | 34.1 |  |  |  | 34.1 | 33.8 | 34.1 | 28.9 | 25.1 | 33.8 | 39.3 | top |  |
| 7 | Verek's Collar (11755) | 43.7 |  |  |  | 43.7 | 44.0 | 43.7 | 30.3 | 39.4 | 58.1 | 71.6 | top, guide |  |
| 8 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 31.2 |  |  |  | 31.2 | 29.8 | 31.2 | 16.1 | 29.9 | 48.5 | 68.8 | top |  |
| 9 | Swamp Pendant of Eluding (12045, suffix 1767) | 31.2 |  |  |  | 31.2 | 29.8 | 31.2 | 16.1 | 29.9 | 48.5 | 68.8 | top |  |
| 10 | Scout's Medallion (19534) | 40.6 |  |  |  | 40.6 | 37.0 | 40.6 | 27.9 | 28.7 | 43.0 | 67.8 | top |  |
| 11 | Medallion of Grand Marshal Morris (13091) | 45.9 |  |  |  | 45.9 | 44.7 | 45.9 | 36.9 | 35.5 | 55.6 | 65.8 | top |  |
| 12 | Arctic Pendant of Eluding (12044, suffix 1764) | 29.6 |  |  |  | 29.6 | 28.5 | 29.6 | 15.3 | 28.7 | 46.5 | 65.2 | top |  |
| 13 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 13 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 32.1 |  |  |  | 32.1 | 31.8 | 32.1 | 27.2 | 23.7 | 32.4 | 37.6 | top |  |
| 14 | Vermilion Necklace of Eluding (12027, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 14 | Vermilion Necklace of the Defender (12027, suffix 990424) | 34.1 |  |  |  | 34.1 | 33.8 | 34.1 | 28.9 | 25.1 | 33.8 | 39.3 | top |  |
| 15 | Obsidian Pendant of Eluding (12035, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 15 | Obsidian Pendant of the Defender (12035, suffix 990244) | 32.1 |  |  |  | 32.1 | 31.8 | 32.1 | 27.2 | 23.7 | 32.4 | 37.6 | top |  |
| 16 | Granite Necklace of Eluding (12036, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 16 | Granite Necklace of the Defender (12036, suffix 990424) | 34.1 |  |  |  | 34.1 | 33.8 | 34.1 | 28.9 | 25.1 | 33.8 | 39.3 | top |  |
| 17 | Locket of Forbidden Love (279498) | 43.9 |  |  |  | 43.9 | 39.7 | 43.9 | 32.1 | 28.9 | 38.6 | 61.6 | top |  |
| 18 | Hunter's Trophy (278980) | 37.6 |  |  |  | 37.6 | 55.6 | 37.6 | 27.0 | 26.4 | 38.1 | 58.4 | top |  |
| 19 | Skywarden Pendant (278298) | 33.8 |  |  |  | 33.8 | 43.4 | 33.8 | 22.5 | 24.4 | 36.3 | 58.1 | top |  |
| 20 | Vanadium Talisman of Eluding (12024, suffix 1757) | 26.5 |  |  |  | 26.5 | 25.9 | 26.5 | 13.6 | 26.4 | 42.3 | 58.0 | top |  |
| 21 | Selenium Chain of Eluding (12025, suffix 1757) | 26.5 |  |  |  | 26.5 | 25.9 | 26.5 | 13.6 | 26.4 | 42.3 | 58.0 | top |  |
| 22 | Marble Necklace of Eluding (12034, suffix 1757) | 26.5 |  |  |  | 26.5 | 25.9 | 26.5 | 13.6 | 26.4 | 42.3 | 58.0 | top |  |
| 23 | Great Bear's Mark (278323) | 48.6 |  |  |  | 48.6 | 47.8 | 48.6 | 41.6 | 33.1 | 45.0 | 55.7 | top |  |
| 26 | Horn of Ve'han (275736) | 34.1 |  |  |  | 34.1 | 50.5 | 34.1 | 28.5 | 25.1 | 35.7 | 41.9 | top |  |
| 27 | Artifact Seeker's Pendant (277202) | 38.4 |  |  |  | 38.4 | 37.0 | 38.4 | 30.3 | 27.2 | 35.6 | 50.4 | top |  |
| 29 | Mark of Captivity (287024) | 37.2 |  |  |  | 37.2 | 37.0 | 37.2 | 31.5 | 27.7 | 38.3 | 44.7 | top |  |
| 30 | Onyxia Tooth Pendant (18404) | 31.4 |  |  |  | 31.4 | 42.2 | 31.4 | 23.2 | 22.4 | 28.6 | 42.4 | top |  |
| 31 | Shockseed Amulet (278546) | 36.2 |  |  |  | 36.2 | 37.5 | 36.2 | 31.3 | 26.0 | 26.5 | 30.9 | top |  |
| 34 | Gorget of Remorse (278475) | 30.1 |  |  |  | 30.1 | 35.9 | 30.1 | 26.5 | 17.8 | 20.2 | 26.2 | top |  |
| 36 | Everstaring Abomination Eye (284097) | 21.6 |  |  |  | 21.6 | 35.3 | 21.6 | 20.2 | 15.1 | 15.6 | 18.1 | top |  |
| 37 | Whisperchain Amulet (278453) | 34.1 |  |  |  | 34.1 | 34.0 | 34.1 | 32.7 | 23.8 | 27.5 | 32.0 | top |  |
| 40 | Eskhandar's Collar (18205) | 28.9 |  |  | 1.0 | 29.9 | 30.0 | 29.9 | 26.5 | 21.7 | 22.1 | 25.8 | set partner |  |
| 79 | Lei of Lilies (1315) | 15.3 |  |  |  | 15.3 | 17.1 | 15.3 | 16.0 | 12.1 | 11.7 | 14.2 | unvalued: unmodelled use |  |

## shoulder (47 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 116.0 |  |  |  | 116.0 | 112.3 | 116.0 | 93.1 | 85.5 | 119.5 | 152.0 | top | yes |
| 2 | Darkspear Epaulets (272106) | 107.1 |  |  |  | 107.1 | 99.0 | 107.1 | 78.9 | 76.6 | 102.8 | 151.0 | top, current |  |
| 3 | Defiler's Chain Pauldrons (20158) | 103.6 |  |  | 4.1 | 107.7 | 103.5 | 107.7 | 85.5 | 78.3 | 98.7 | 135.4 | top, guide |  |
| 4 | Darkspear Pauldrons (272105) | 87.1 |  |  |  | 87.1 | 79.5 | 87.1 | 61.5 | 62.6 | 88.0 | 134.6 | top |  |
| 5 | Skullforged Pauldrons (278925) | 99.2 |  |  |  | 99.2 | 94.7 | 99.2 | 76.4 | 72.0 | 93.7 | 132.6 | top |  |
| 6 | Spaulders of the King's Hunt (278410) | 99.3 |  |  |  | 99.3 | 109.4 | 99.3 | 77.9 | 71.2 | 90.6 | 125.5 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 91.5 |  |  | 4.1 | 95.6 | 91.2 | 95.6 | 75.6 | 69.2 | 87.9 | 120.8 | top |  |
| 8 | Stratholme Militia Shoulderguard (18742) | 83.5 |  |  |  | 83.5 | 77.8 | 83.5 | 61.8 | 59.8 | 81.4 | 119.3 | top |  |
| 9 | Bone Golem Shoulders (18686) | 81.0 |  |  |  | 81.0 | 76.6 | 81.0 | 61.5 | 58.4 | 77.2 | 110.5 | top, guide |  |
| 10 | Wyrmtongue Shoulders (13358) | 69.2 |  |  |  | 69.2 | 63.2 | 69.2 | 48.6 | 49.3 | 71.4 | 109.7 | top |  |
| 11 | Shadowcraft Spaulders (16708) | 65.3 |  |  | 4.3 | 69.6 | 66.4 | 69.6 | 49.9 | 50.8 | 71.9 | 108.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Doomwarden Spaulders (278987) | 96.9 |  |  |  | 96.9 | 95.2 | 96.9 | 82.8 | 67.9 | 89.0 | 107.0 | top |  |
| 13 | Spaulders of Lost Paths (278421) | 75.2 |  |  |  | 75.2 | 83.2 | 75.2 | 56.5 | 53.2 | 71.5 | 103.5 | top |  |
| 14 | Spaulders of the Unseen (13116) | 62.9 |  |  |  | 62.9 | 57.6 | 62.9 | 43.8 | 45.4 | 66.2 | 102.4 | top |  |
| 15 | Defiler's Mail Pauldrons (20203) | 90.5 |  |  | 4.1 | 94.6 | 93.5 | 94.6 | 80.0 | 69.7 | 80.4 | 102.4 | top |  |
| 16 | Defiler's Lizardhide Shoulders (20175) | 84.6 |  |  | 4.1 | 88.7 | 86.9 | 88.7 | 73.4 | 65.0 | 77.9 | 101.7 | top |  |
| 17 | Masterwork Pauldrons of Agility (10274, suffix 363) | 63.7 |  |  |  | 63.7 | 57.7 | 63.7 | 44.3 | 46.0 | 66.1 | 100.7 | top |  |
| 17 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 75.0 |  |  |  | 75.0 | 70.8 | 75.0 | 58.4 | 52.7 | 67.4 | 93.5 | top |  |
| 18 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 63.7 |  |  |  | 63.7 | 57.7 | 63.7 | 44.3 | 46.0 | 66.1 | 100.7 | top |  |
| 19 | Mercurial Pauldrons of Agility (10163, suffix 363) | 63.2 |  |  |  | 63.2 | 57.3 | 63.2 | 43.9 | 45.6 | 65.7 | 100.3 | top |  |
| 20 | Magnificent Shoulders of Agility (15677, suffix 363) | 62.7 |  |  |  | 62.7 | 56.8 | 62.7 | 43.5 | 45.3 | 65.3 | 99.9 | top |  |
| 21 | Demondash Spaulders (18320) | 79.2 |  |  |  | 79.2 | 75.6 | 79.2 | 62.6 | 56.2 | 71.2 | 97.6 | top |  |
| 22 | Golem Fitted Pauldrons (22212) | 81.2 |  |  |  | 81.2 | 77.8 | 81.2 | 64.8 | 57.2 | 71.2 | 96.4 | top |  |
| 24 | Beaststalker's Mantle (16679) | 79.3 |  |  | 4.3 | 83.6 | 81.6 | 83.6 | 69.6 | 61.0 | 72.7 | 95.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Twin Fang Mantle (278660) | 74.3 |  |  |  | 74.3 | 79.1 | 74.3 | 59.7 | 54.3 | 68.8 | 94.8 | top |  |
| 31 | Pauldrons of the Hollow God (278431) | 66.3 |  |  |  | 66.3 | 87.4 | 66.3 | 59.7 | 49.1 | 50.9 | 55.7 | top |  |
| 34 | Spiritcaller Mantle (280962) | 85.5 |  |  | 1.0 | 86.4 | 86.7 | 86.4 | 76.5 | 63.4 | 65.5 | 73.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Spiritcaller Spaulders (280956) | 83.1 |  |  | 2.9 | 86.0 | 86.1 | 86.0 | 77.1 | 60.9 | 64.5 | 74.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 37 | Gravesilk Mantle (278942) | 82.6 |  |  |  | 82.6 | 83.4 | 82.6 | 74.1 | 59.2 | 61.2 | 68.4 | top |  |
| 48 | Pauldrons of The Five Thunders (227003) | 61.3 |  |  | 4.3 | 65.6 | 79.4 | 65.6 | 59.2 | 49.0 | 51.0 | 55.6 | top |  |
| 49 | Spiritcaller Epaulets (280944) | 76.4 |  |  | 0.7 | 77.0 | 79.3 | 77.0 | 70.9 | 57.7 | 59.2 | 66.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Stormshroud Shoulders (15058) | 62.4 |  |  | 0.0 | 62.4 | 61.9 | 62.4 | 46.9 | 51.3 | 64.5 | 79.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Eternity Pauldrons (279255) | 75.1 |  |  |  | 75.1 | 76.7 | 75.1 | 69.1 | 54.7 | 56.4 | 63.9 | top |  |
| 53 | Spiritcaller Mantle (276540) | 74.6 |  |  | 1.0 | 75.6 | 75.6 | 75.6 | 66.8 | 55.4 | 57.1 | 64.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 56 | Spiritcaller Spaulders (273934) | 72.4 |  |  | 2.9 | 75.4 | 75.4 | 75.4 | 67.6 | 53.3 | 56.4 | 65.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 57 | Savage Gladiator Shoulders (277117) | 60.7 |  |  | 1.2 | 61.9 | 74.8 | 61.9 | 55.2 | 43.6 | 46.1 | 51.4 | set partner |  |
| 58 | Crystalline Pauldrons (279904) | 73.2 |  |  |  | 73.2 | 72.6 | 73.2 | 64.5 | 51.6 | 54.1 | 60.8 | top |  |
| 67 | Pauldrons of Elements (16669) | 62.1 |  |  | 4.5 | 66.6 | 69.1 | 66.6 | 60.8 | 49.5 | 50.9 | 56.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Spiritcaller Epaulets (273938) | 66.5 |  |  | 0.7 | 67.1 | 69.1 | 67.1 | 61.7 | 50.2 | 51.5 | 57.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 72 | Spaulders of The Five Thunders (227019) | 61.9 |  |  | 4.3 | 66.2 | 66.1 | 66.2 | 59.5 | 46.6 | 49.3 | 57.4 | set partner |  |
| 74 | Mantle of The Five Thunders (227011) | 58.9 |  |  | 4.3 | 63.2 | 65.2 | 63.2 | 58.7 | 48.2 | 49.2 | 54.6 | set partner |  |
| 119 | Dreadmist Mantle (16701) | 37.9 |  |  | 4.5 | 42.4 | 43.9 | 42.4 | 39.2 | 32.2 | 33.3 | 36.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Spaulders (16718) | 35.9 |  |  | 5.4 | 41.3 | 43.8 | 41.3 | 39.5 | 33.2 | 33.5 | 36.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Defias Enforcer's Shoulderpads (276741) | 42.0 |  |  |  | 42.0 | 42.2 | 42.0 | 37.4 | 29.8 | 31.0 | 35.1 | unvalued: set not in the sim |  |
| 140 | Magister's Mantle (16689) | 24.8 |  |  | 4.5 | 29.3 | 31.4 | 29.3 | 27.8 | 23.9 | 24.2 | 25.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Mantle (16695) | 19.1 |  |  | 4.5 | 23.6 | 26.6 | 23.6 | 24.0 | 21.0 | 20.4 | 22.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 7.1 |  |  |  | 7.1 | 6.9 | 7.1 | 6.1 | 5.0 | 5.2 | 5.8 | unvalued: set not in the sim |  |

## back (37 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 66.4 |  |  |  | 66.4 | 62.5 | 66.4 | 41.8 | 54.7 | 83.2 | 120.6 | top, guide |  |
| 2 | Phantom Commander Cloak (278259) | 43.2 |  |  |  | 43.2 | 37.7 | 43.2 | 25.8 | 32.0 | 53.0 | 88.8 | top |  |
| 3 | Omenfur Pelt (278962) | 51.4 |  |  |  | 51.4 | 63.8 | 51.4 | 35.7 | 36.5 | 53.7 | 83.5 | top |  |
| 4 | Shadow Prowler's Cloak (22269) | 45.9 |  |  |  | 45.9 | 41.9 | 45.9 | 32.0 | 32.6 | 47.9 | 74.5 | top |  |
| 5 | Regent's Veil (278550) | 57.4 |  |  |  | 57.4 | 70.2 | 57.4 | 49.9 | 40.9 | 50.7 | 58.4 | top |  |
| 6 | Shroud of Bygone Thrones (278514) | 48.4 |  |  |  | 48.4 | 47.3 | 48.4 | 38.1 | 35.6 | 46.5 | 66.1 | top |  |
| 7 | Blisterbane Wrap (12552) | 35.1 |  |  |  | 35.1 | 31.4 | 35.1 | 24.5 | 24.9 | 40.8 | 65.1 | top |  |
| 8 | Cloak of the Verdant Conclave (278446) | 52.3 |  |  |  | 52.3 | 50.3 | 52.3 | 43.5 | 35.1 | 51.0 | 65.0 | top, current | yes |
| 9 | Redoubt Cloak (18495) | 54.9 |  |  |  | 54.9 | 54.0 | 54.9 | 46.1 | 40.2 | 55.3 | 64.5 | top, guide |  |
| 10 | Cape of the Black Baron (13340) | 30.8 |  |  |  | 30.8 | 27.5 | 30.8 | 19.4 | 23.1 | 36.8 | 60.3 | top |  |
| 11 | Stoneskin Gargoyle Cape (13397) | 49.4 |  |  |  | 49.4 | 47.6 | 49.4 | 39.8 | 34.8 | 43.6 | 59.2 | top, guide |  |
| 12 | Dark Phantom Cape (13122) | 27.5 |  |  |  | 27.5 | 24.4 | 27.5 | 16.9 | 21.0 | 34.2 | 58.0 | top |  |
| 13 | Master's Cloak of Agility (10249, suffix 267) | 28.2 |  |  |  | 28.2 | 24.4 | 28.2 | 16.7 | 20.7 | 34.4 | 57.8 | top |  |
| 13 | Master's Cloak of the Defender (10249, suffix 990424) | 38.8 |  |  |  | 38.8 | 38.4 | 38.8 | 33.1 | 28.5 | 37.4 | 43.2 | top |  |
| 14 | Adventurer's Cape of Agility (10258, suffix 267) | 28.2 |  |  |  | 28.2 | 24.4 | 28.2 | 16.7 | 20.7 | 34.4 | 57.8 | top |  |
| 14 | Adventurer's Cape of the Defender (10258, suffix 990424) | 38.8 |  |  |  | 38.8 | 38.4 | 38.8 | 33.1 | 28.5 | 37.4 | 43.2 | top |  |
| 15 | Masterwork Cape of Agility (10267, suffix 267) | 28.2 |  |  |  | 28.2 | 24.4 | 28.2 | 16.7 | 20.7 | 34.4 | 57.8 | top |  |
| 15 | Masterwork Cape of the Defender (10267, suffix 990424) | 38.8 |  |  |  | 38.8 | 38.4 | 38.8 | 33.1 | 28.5 | 37.4 | 43.2 | top |  |
| 16 | Supreme Cape of Agility (15437, suffix 267) | 28.2 |  |  |  | 28.2 | 24.4 | 28.2 | 16.7 | 20.7 | 34.4 | 57.8 | top |  |
| 16 | Supreme Cape of the Defender (15437, suffix 990424) | 38.8 |  |  |  | 38.8 | 38.4 | 38.8 | 33.1 | 28.5 | 37.4 | 43.2 | top |  |
| 17 | Mighty Cloak of Agility (10148, suffix 267) | 28.1 |  |  |  | 28.1 | 24.3 | 28.1 | 16.6 | 20.6 | 34.3 | 57.7 | top |  |
| 18 | Mercurial Cloak of Agility (10159, suffix 267) | 28.1 |  |  |  | 28.1 | 24.3 | 28.1 | 16.6 | 20.6 | 34.3 | 57.7 | top |  |
| 19 | Triumphant Cloak of Agility (15681, suffix 267) | 28.1 |  |  |  | 28.1 | 24.3 | 28.1 | 16.6 | 20.6 | 34.3 | 57.7 | top |  |
| 20 | Predator's Shroud (287044) | 44.3 |  |  |  | 44.3 | 42.3 | 44.3 | 34.7 | 31.1 | 40.4 | 57.0 | top |  |
| 22 | The Emperor's New Cape (11930) | 45.2 |  |  |  | 45.2 | 43.2 | 45.2 | 35.8 | 31.1 | 39.8 | 55.2 | top, guide |  |
| 30 | Cloak of the Unerring (278412) | 41.5 |  |  |  | 41.5 | 53.6 | 41.5 | 33.8 | 29.9 | 37.6 | 51.1 | top |  |
| 32 | Stalwart Cloak (272415) | 39.4 |  |  |  | 39.4 | 52.0 | 39.4 | 34.8 | 26.7 | 28.4 | 31.9 | top |  |
| 40 | Cloak of Warding (18413) | 43.0 |  |  |  | 43.0 | 41.8 | 43.0 | 35.7 | 32.1 | 42.8 | 49.4 | top |  |
| 48 | Astral Veil (278539) | 30.7 |  |  |  | 30.7 | 46.4 | 30.7 | 28.2 | 23.1 | 24.0 | 26.2 | top |  |
| 49 | Decayer's Drape (278270) | 30.1 |  |  |  | 30.1 | 45.6 | 30.1 | 25.9 | 21.3 | 22.1 | 24.7 | top |  |
| 50 | Bloodmoon Cloak (12967) | 45.6 |  |  |  | 45.6 | 44.8 | 45.6 | 38.8 | 31.8 | 38.9 | 45.3 | top |  |
| 52 | Eskhandar's Pelt (18204) | 31.0 |  |  | 1.0 | 32.0 | 44.8 | 32.0 | 28.1 | 23.2 | 23.6 | 27.5 | top |  |
| 57 | Cloak of the Tidemistress (276737) | 34.1 |  |  |  | 34.1 | 40.4 | 34.1 | 30.2 | 23.1 | 24.5 | 27.6 | top |  |
| 58 | Fel Cape (279269) | 39.8 |  |  |  | 39.8 | 39.2 | 39.8 | 34.7 | 27.5 | 28.4 | 33.3 | top |  |
| 59 | Cloak of Wild Majesty (280205) | 33.9 |  |  |  | 33.9 | 39.3 | 33.9 | 33.1 | 22.6 | 20.5 | 32.5 | top |  |
| 61 | Drape of the Black Thorn (278215) | 39.0 |  |  |  | 39.0 | 39.0 | 39.0 | 34.5 | 27.9 | 28.6 | 33.1 | top |  |
| 64 | Cloak of Earth and Sky (279270) | 35.5 |  |  |  | 35.5 | 37.5 | 35.5 | 33.9 | 26.6 | 27.2 | 31.1 | top |  |

## chest (50 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 145.6 |  |  |  | 145.6 | 138.6 | 145.6 | 113.6 | 104.9 | 131.6 | 183.5 | top, current | yes |
| 2 | Warhide Vest (278973) | 139.9 |  |  |  | 139.9 | 133.5 | 139.9 | 108.6 | 100.6 | 129.7 | 182.0 | top |  |
| 3 | Dreambound Husk (278429) | 130.1 |  |  |  | 130.1 | 126.9 | 130.1 | 105.0 | 97.8 | 135.9 | 172.8 | top |  |
| 4 | Tunic of the Restless (278449) | 111.2 |  |  |  | 111.2 | 120.1 | 111.2 | 84.3 | 78.0 | 111.7 | 165.2 | top |  |
| 5 | Scarletfang Vest (278935) | 86.3 |  |  |  | 86.3 | 101.3 | 86.3 | 54.7 | 59.8 | 95.8 | 159.8 | top |  |
| 6 | Dawn Armor (252483) | 86.9 |  |  |  | 86.9 | 89.8 | 86.9 | 55.6 | 63.8 | 97.5 | 157.9 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 106.4 |  |  |  | 106.4 | 112.8 | 106.4 | 79.1 | 76.4 | 105.1 | 155.1 | top |  |
| 8 | Wildfang Chainmail (278544) | 120.8 |  |  |  | 120.8 | 128.9 | 120.8 | 94.9 | 87.0 | 110.4 | 152.5 | top |  |
| 9 | Beaststalker's Tunic (16674) | 108.9 |  |  | 4.3 | 113.2 | 109.3 | 113.2 | 90.7 | 83.5 | 104.6 | 143.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Onyxia Scale Breastplate (15141) | 126.9 |  |  |  | 126.9 | 124.8 | 126.9 | 105.9 | 93.7 | 108.8 | 142.4 | top |  |
| 11 | Masterwork Breastplate of Agility (10266, suffix 371) | 87.6 |  |  |  | 87.6 | 79.4 | 87.6 | 60.9 | 63.3 | 91.0 | 138.8 | top |  |
| 11 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 104.6 |  |  |  | 104.6 | 98.9 | 104.6 | 81.8 | 73.3 | 93.5 | 129.2 | top |  |
| 12 | Triumphant Chestpiece of Agility (15680, suffix 371) | 87.6 |  |  |  | 87.6 | 79.4 | 87.6 | 60.9 | 63.3 | 91.0 | 138.8 | top |  |
| 12 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 104.6 |  |  |  | 104.6 | 98.9 | 104.6 | 81.8 | 73.3 | 93.5 | 129.2 | top |  |
| 13 | Mercurial Breastplate of Agility (10157, suffix 371) | 87.0 |  |  |  | 87.0 | 78.8 | 87.0 | 60.4 | 62.8 | 90.5 | 138.3 | top |  |
| 13 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 103.9 |  |  |  | 103.9 | 98.3 | 103.9 | 81.2 | 72.9 | 93.0 | 128.7 | top |  |
| 14 | Ogre Forged Hauberk (18530) | 107.6 |  |  |  | 107.6 | 102.3 | 107.6 | 83.9 | 77.8 | 97.8 | 136.1 | top, guide |  |
| 15 | Magnificent Breastplate of Agility (15669, suffix 370) | 84.2 |  |  |  | 84.2 | 76.3 | 84.2 | 58.5 | 60.8 | 87.6 | 133.8 | top |  |
| 16 | Shadowcraft Tunic (16721) | 82.9 |  |  | 4.3 | 87.2 | 92.1 | 87.2 | 65.1 | 64.7 | 89.1 | 133.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Impenetrable Breastplate of Agility (15660, suffix 370) | 83.6 |  |  |  | 83.6 | 75.7 | 83.6 | 58.0 | 60.4 | 87.1 | 133.3 | top |  |
| 18 | Ghansurok Hide Tunic (275708) | 83.5 |  |  |  | 83.5 | 76.2 | 83.5 | 59.1 | 60.2 | 85.5 | 129.4 | top |  |
| 19 | Chain of the Dark Elder (278314) | 97.1 |  |  |  | 97.1 | 94.9 | 97.1 | 77.3 | 74.3 | 93.3 | 127.2 | top |  |
| 20 | Hyena Hide Jerkin (18478) | 88.2 |  |  |  | 88.2 | 83.3 | 88.2 | 67.1 | 64.6 | 93.6 | 126.5 | top |  |
| 22 | Savage Gladiator Chain (11726) | 110.5 |  |  | 1.2 | 111.7 | 107.3 | 111.7 | 90.6 | 80.6 | 95.6 | 126.5 | top, guide |  |
| 23 | Furbolg Rib Protector (280084) | 98.2 |  |  |  | 98.2 | 111.8 | 98.2 | 75.5 | 69.2 | 89.9 | 126.3 | top, guide |  |
| 24 | Songbird Blouse (13378) | 100.1 |  |  |  | 100.1 | 97.2 | 100.1 | 81.2 | 73.1 | 98.4 | 125.6 | top |  |
| 30 | Ritualforged Breastplate (280210) | 105.6 |  |  |  | 105.6 | 120.5 | 105.6 | 95.1 | 77.3 | 81.0 | 89.2 | top |  |
| 32 | Vest of the Lightless Sky (278509) | 92.1 |  |  |  | 92.1 | 100.7 | 92.1 | 71.6 | 67.4 | 85.1 | 120.1 | top |  |
| 34 | Scales of the Devourer (282027) | 104.7 |  |  |  | 104.7 | 101.6 | 104.7 | 85.6 | 75.5 | 91.5 | 119.7 | top |  |
| 40 | Spiritcaller Armor (280955) | 112.3 |  |  | 2.9 | 115.3 | 116.6 | 115.3 | 103.2 | 85.9 | 88.9 | 99.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 43 | Royal Decorated Armor (11820) | 107.1 |  |  |  | 107.1 | 103.8 | 107.1 | 88.4 | 75.0 | 89.4 | 115.6 | top |  |
| 45 | Defias Enforcer's Chest (287020) | 75.2 |  |  |  | 75.2 | 70.2 | 75.2 | 55.1 | 54.4 | 76.0 | 113.3 | unvalued: set not in the sim |  |
| 47 | Spiritcaller Embrace (280961) | 110.7 |  |  | 1.0 | 111.7 | 113.1 | 111.7 | 100.4 | 83.0 | 85.3 | 96.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 50 | Blightbark Hauberk (278251) | 86.6 |  |  |  | 86.6 | 109.9 | 86.6 | 79.4 | 64.8 | 66.7 | 74.1 | top |  |
| 51 | Bloodmail Hauberk (14611) | 95.4 |  |  | 3.2 | 98.5 | 99.9 | 98.5 | 81.0 | 79.3 | 93.2 | 109.4 | top |  |
| 55 | Spiritcaller Breastplate (280950) | 103.4 |  |  | 0.7 | 104.0 | 107.1 | 104.0 | 95.7 | 77.8 | 79.8 | 89.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 64 | Chain of The Five Thunders (227024) | 94.3 |  |  | 4.3 | 98.6 | 99.9 | 98.6 | 88.6 | 73.9 | 76.3 | 84.9 | top |  |
| 68 | Breastplate of the Drowned Moon (278931) | 94.9 |  |  |  | 94.9 | 95.7 | 94.9 | 84.1 | 70.7 | 72.3 | 81.2 | top |  |
| 69 | Vest of The Five Thunders (227004) | 85.1 |  |  | 4.3 | 89.4 | 94.5 | 89.4 | 81.4 | 67.5 | 68.8 | 76.2 | set partner |  |
| 71 | Tunic of The Five Thunders (227016) | 86.3 |  |  | 4.3 | 90.5 | 92.5 | 90.5 | 82.8 | 68.8 | 69.8 | 78.7 | top |  |
| 78 | Vest of Elements (16666) | 80.1 |  |  | 4.5 | 84.6 | 86.9 | 84.6 | 76.0 | 63.1 | 65.4 | 71.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormshroud Armor (15056) | 52.6 |  |  | 0.0 | 52.6 | 51.4 | 52.6 | 37.2 | 45.8 | 57.7 | 72.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 108 | Dragonscale Breastplate (8367) | 63.5 |  |  |  | 63.5 | 61.4 | 63.5 | 57.1 | 43.0 | 48.6 | 55.3 | unvalued: unmodelled use |  |
| 115 | Cadaverous Armor (14637) | 53.8 |  |  | 2.3 | 56.0 | 57.3 | 56.0 | 47.0 | 45.0 | 52.6 | 60.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Dreadmist Robe (16700) | 51.7 |  |  | 4.5 | 56.2 | 60.5 | 56.2 | 52.6 | 42.4 | 42.9 | 48.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Wildheart Vest (16706) | 46.7 |  |  | 5.4 | 52.1 | 55.9 | 52.1 | 50.8 | 42.0 | 41.8 | 46.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Devout Robe (16690) | 38.5 |  |  | 4.5 | 43.0 | 47.0 | 43.0 | 42.4 | 35.3 | 35.0 | 38.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | The Postmaster's Tunic (13388) | 40.7 |  |  | 2.1 | 42.8 | 46.1 | 42.8 | 41.2 | 34.1 | 34.4 | 38.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 184 | Magister's Robes (16688) | 34.3 |  |  | 4.5 | 38.8 | 42.4 | 38.8 | 37.9 | 32.3 | 32.1 | 35.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | 8.1 | 6.6 | 6.9 | 7.7 | unvalued: set not in the sim |  |

## wrist (47 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 77.9 |  |  |  | 77.9 | 86.7 | 77.9 | 58.9 | 56.0 | 74.7 | 107.9 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 58.3 |  |  |  | 58.3 | 72.9 | 58.3 | 41.2 | 41.4 | 59.8 | 91.5 | top |  |
| 3 | Forest Stalker's Bracers (19587) | 56.2 |  |  |  | 56.2 | 52.0 | 56.2 | 39.9 | 40.9 | 59.2 | 90.7 | top |  |
| 4 | Beaststalker's Bindings (16681) | 55.2 |  |  | 4.3 | 59.5 | 55.4 | 59.5 | 44.7 | 43.4 | 58.2 | 84.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Sky-Shorn Bracers (278473) | 59.2 |  |  |  | 59.2 | 56.1 | 59.2 | 44.6 | 43.2 | 57.7 | 83.5 | top |  |
| 6 | Bands of the Abyss (278435) | 52.7 |  |  |  | 52.7 | 48.7 | 52.7 | 37.7 | 38.0 | 54.3 | 82.6 | top |  |
| 7 | Forest Stalker's Bracers (19589) | 49.6 |  |  |  | 49.6 | 45.8 | 49.6 | 35.0 | 36.1 | 52.4 | 80.5 | top |  |
| 8 | Stillwind's Bindings (278502) | 54.1 |  |  |  | 54.1 | 63.2 | 54.1 | 39.7 | 38.2 | 53.0 | 78.8 | top |  |
| 9 | Shadowcraft Bracers (16710) | 44.1 |  |  | 4.3 | 48.4 | 44.5 | 48.4 | 35.1 | 35.6 | 50.1 | 74.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Destructive Bindings (278948) | 53.6 |  |  |  | 53.6 | 69.4 | 53.6 | 43.2 | 35.0 | 43.5 | 73.5 | top |  |
| 11 | Astral Bindings (278300) | 65.3 |  |  |  | 65.3 | 64.1 | 65.3 | 55.8 | 45.3 | 59.5 | 71.9 | top |  |
| 12 | Marksman Bands (18296) | 50.3 |  |  |  | 50.3 | 46.9 | 50.3 | 37.8 | 35.5 | 47.6 | 68.8 | top |  |
| 13 | Pyremail Wristguards of Agility (11765, suffix 267) | 42.0 |  |  |  | 42.0 | 37.8 | 42.0 | 28.4 | 30.2 | 44.2 | 68.7 | top |  |
| 13 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 51.3 |  |  |  | 51.3 | 48.4 | 51.3 | 39.6 | 35.8 | 46.1 | 64.5 | top |  |
| 14 | Blackmaw Bindings (287030) | 42.5 |  |  |  | 42.5 | 39.6 | 42.5 | 30.7 | 32.2 | 45.2 | 68.5 | top |  |
| 15 | Masterwork Bracers of Agility (10265, suffix 267) | 41.1 |  |  |  | 41.1 | 37.0 | 41.1 | 27.9 | 29.8 | 44.0 | 68.4 | top |  |
| 15 | Masterwork Bracers of the Monkey (10265, suffix 611) | 50.4 |  |  |  | 50.4 | 47.6 | 50.4 | 39.1 | 35.4 | 45.8 | 64.2 | top |  |
| 16 | Triumphant Bracers of Agility (15679, suffix 267) | 40.9 |  |  |  | 40.9 | 36.8 | 40.9 | 27.7 | 29.6 | 43.8 | 68.2 | top |  |
| 16 | Triumphant Bracers of the Monkey (15679, suffix 611) | 50.2 |  |  |  | 50.2 | 47.4 | 50.2 | 38.8 | 35.2 | 45.6 | 64.0 | top |  |
| 17 | Mercurial Bracers of Agility (10156, suffix 267) | 40.6 |  |  |  | 40.6 | 36.5 | 40.6 | 27.5 | 29.4 | 43.6 | 68.0 | top |  |
| 17 | Mercurial Bracers of the Monkey (10156, suffix 609) | 48.2 |  |  |  | 48.2 | 45.4 | 48.2 | 37.1 | 33.9 | 44.2 | 62.4 | top |  |
| 18 | Magnificent Bracers of Agility (15668, suffix 267) | 40.1 |  |  |  | 40.1 | 36.0 | 40.1 | 27.0 | 29.1 | 43.2 | 67.6 | top |  |
| 19 | Deepfury Bracers (13120) | 39.6 |  |  |  | 39.6 | 35.9 | 39.6 | 26.9 | 28.7 | 42.9 | 67.3 | top |  |
| 20 | Magistrate's Cuffs (18726) | 58.3 |  |  |  | 58.3 | 57.3 | 58.3 | 49.1 | 42.6 | 57.8 | 67.3 | top |  |
| 25 | Rubicund Armguards (11679) | 54.5 |  |  |  | 54.5 | 52.5 | 54.5 | 44.0 | 38.1 | 47.0 | 63.0 | top, guide |  |
| 26 | Malefic Bracers (18700) | 52.4 |  |  |  | 52.4 | 50.5 | 52.4 | 42.5 | 36.8 | 47.7 | 62.1 | top |  |
| 32 | Bracers of Unending Watch (278978) | 54.5 |  |  |  | 54.5 | 59.6 | 54.5 | 50.4 | 35.2 | 33.5 | 49.5 | top |  |
| 37 | Bracers of Elsewhere (278943) | 54.2 |  |  |  | 54.2 | 57.0 | 54.2 | 47.5 | 38.7 | 40.2 | 44.7 | top |  |
| 46 | Bracers of Natural Order (278458) | 52.4 |  |  |  | 52.4 | 54.0 | 52.4 | 47.7 | 38.8 | 40.5 | 44.7 | top |  |
| 47 | Snowdrift Bindings (278321) | 52.7 |  |  |  | 52.7 | 53.9 | 52.7 | 47.4 | 38.7 | 39.7 | 44.5 | top |  |
| 48 | Time-Forgotten Bindings (287041) | 40.6 |  |  |  | 40.6 | 53.7 | 40.6 | 36.5 | 28.3 | 29.6 | 33.5 | top |  |
| 49 | Vambraces of Echoing Stone (279494) | 53.0 |  |  |  | 53.0 | 53.2 | 53.0 | 46.8 | 39.6 | 40.6 | 45.7 | top |  |
| 51 | Tranquil Wristguards (279256) | 51.6 |  |  |  | 51.6 | 52.9 | 51.6 | 46.9 | 37.4 | 39.2 | 43.5 | top, guide |  |
| 53 | War Painted Cuffs (277222) | 43.8 |  |  |  | 43.8 | 42.9 | 43.8 | 36.5 | 32.4 | 45.2 | 52.7 | top |  |
| 54 | Slashclaw Bracers (13211) | 40.7 |  |  |  | 40.7 | 52.6 | 40.7 | 33.3 | 29.8 | 36.6 | 50.5 | top, guide |  |
| 59 | Demon Howl Wristguards (18394) | 49.6 |  |  |  | 49.6 | 49.4 | 49.6 | 44.0 | 34.0 | 36.0 | 40.4 | top |  |
| 60 | Bands of The Five Thunders (227017) | 43.7 |  |  | 4.3 | 47.9 | 49.1 | 47.9 | 43.9 | 36.4 | 37.8 | 41.2 | top |  |
| 64 | Stormroot Bindings (278213) | 47.1 |  |  |  | 47.1 | 48.4 | 47.1 | 43.0 | 35.7 | 36.9 | 40.9 | top |  |
| 65 | Bindings of The Five Thunders (227001) | 42.0 |  |  | 4.3 | 46.3 | 48.4 | 46.3 | 41.4 | 34.5 | 35.6 | 39.0 | top |  |
| 70 | Rootsilk Cuffs (279511) | 45.9 |  |  |  | 45.9 | 46.8 | 45.9 | 41.4 | 33.0 | 34.4 | 38.1 | top |  |
| 71 | Spiritbound Wristguards (278257) | 43.6 |  |  |  | 43.6 | 45.9 | 43.6 | 41.3 | 33.6 | 33.9 | 38.2 | top |  |
| 75 | Bracers of The Five Thunders (227009) | 36.5 |  |  | 4.3 | 40.8 | 42.6 | 40.8 | 38.7 | 32.1 | 32.5 | 36.0 | set partner |  |
| 80 | Bindings of Elements (16671) | 31.8 |  |  | 4.5 | 36.3 | 41.8 | 36.3 | 34.5 | 28.8 | 29.0 | 32.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Bracers (16703) | 24.4 |  |  | 4.5 | 28.9 | 30.6 | 28.9 | 27.7 | 22.9 | 23.2 | 25.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Bindings (16683) | 18.8 |  |  | 4.5 | 23.3 | 26.0 | 23.3 | 22.4 | 19.1 | 18.8 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Bracers (16697) | 18.0 |  |  | 4.5 | 22.5 | 24.4 | 22.5 | 22.5 | 19.0 | 18.8 | 20.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Wildheart Bracers (16714) | 13.8 |  |  | 5.4 | 19.2 | 20.7 | 19.2 | 18.6 | 17.0 | 17.0 | 17.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (51 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Raider Gloves (272099) | 85.3 |  |  |  | 85.3 | 78.9 | 85.3 | 61.2 | 61.3 | 87.5 | 132.8 | top |  |
| 2 | Longwatch Handguards (278205) | 82.8 |  |  |  | 82.8 | 76.1 | 82.8 | 58.0 | 61.5 | 86.1 | 131.8 | top |  |
| 3 | Felclaw Gauntlets (278655) | 97.8 |  |  |  | 97.8 | 92.9 | 97.8 | 75.0 | 70.2 | 92.1 | 131.2 | top |  |
| 4 | Mourning Handguards (279257) | 98.2 |  |  |  | 98.2 | 93.7 | 98.2 | 76.1 | 70.2 | 91.4 | 129.1 | top, guide |  |
| 5 | Gloves of Stolen Divinity (280209) | 80.3 |  |  |  | 80.3 | 74.8 | 80.3 | 58.9 | 58.5 | 79.4 | 118.5 | top |  |
| 6 | Quickdraw Gloves (18377) | 80.1 |  |  |  | 80.1 | 78.4 | 80.1 | 60.8 | 63.8 | 91.9 | 118.1 | top |  |
| 7 | Gauntlets of Deftness (22410) | 85.1 |  |  |  | 85.1 | 79.9 | 85.1 | 64.3 | 60.8 | 80.8 | 115.9 | top, guide |  |
| 8 | Talons of the Iron Raven (279503) | 84.5 |  |  |  | 84.5 | 80.0 | 84.5 | 66.7 | 57.9 | 83.7 | 115.7 | top, current |  |
| 9 | Raider Gloves (272100) | 71.8 |  |  |  | 71.8 | 66.5 | 71.8 | 51.5 | 51.7 | 74.0 | 112.5 | top |  |
| 10 | Godhunter Grips (278390) | 75.2 |  |  |  | 75.2 | 77.7 | 75.2 | 57.0 | 54.3 | 73.4 | 106.6 | top |  |
| 11 | Plaguebat Fur Gloves (18744) | 73.3 |  |  |  | 73.3 | 69.5 | 73.3 | 59.1 | 52.2 | 76.6 | 104.0 | top |  |
| 12 | Desertstalkers's Gauntlets (20713) | 80.9 |  |  |  | 80.9 | 77.3 | 80.9 | 63.2 | 57.6 | 74.0 | 103.3 | top |  |
| 13 | Mooncrusher Handguards (278924) | 93.9 |  |  |  | 93.9 | 92.3 | 93.9 | 80.5 | 65.8 | 84.9 | 101.6 | top | yes |
| 14 | Gloves of Bitter Service (278464) | 81.3 |  |  |  | 81.3 | 94.4 | 81.3 | 68.7 | 59.1 | 81.2 | 97.0 | top |  |
| 15 | Masterwork Gauntlets of Agility (10268, suffix 363) | 58.4 |  |  |  | 58.4 | 52.6 | 58.4 | 39.8 | 42.3 | 62.2 | 96.4 | top |  |
| 15 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 69.8 |  |  |  | 69.8 | 65.7 | 69.8 | 53.9 | 49.0 | 63.6 | 89.2 | top |  |
| 16 | Triumphant Gauntlets of Agility (15682, suffix 363) | 58.4 |  |  |  | 58.4 | 52.6 | 58.4 | 39.8 | 42.3 | 62.2 | 96.4 | top |  |
| 16 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 69.8 |  |  |  | 69.8 | 65.7 | 69.8 | 53.9 | 49.0 | 63.6 | 89.2 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 72.8 |  |  |  | 72.8 | 68.8 | 72.8 | 56.6 | 51.0 | 65.7 | 91.7 | top |  |
| 17 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 72.7 |  |  |  | 72.7 | 68.4 | 72.7 | 55.9 | 51.0 | 66.6 | 93.9 | top |  |
| 18 | Beaststalker's Gloves (16676) | 66.4 |  |  | 4.3 | 70.7 | 68.7 | 70.7 | 57.2 | 53.2 | 66.6 | 92.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mercurial Gauntlets of Agility (10161, suffix 362) | 56.1 |  |  |  | 56.1 | 50.6 | 56.1 | 38.3 | 40.6 | 59.6 | 92.2 | top |  |
| 19 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 69.0 |  |  |  | 69.0 | 65.0 | 69.0 | 53.2 | 48.5 | 63.0 | 88.6 | top |  |
| 20 | Magnificent Gauntlets of Agility (15672, suffix 362) | 55.8 |  |  |  | 55.8 | 50.2 | 55.8 | 38.0 | 40.4 | 59.3 | 91.9 | top |  |
| 22 | Legionmaster's Handgrips (278988) | 72.7 |  |  |  | 72.7 | 89.3 | 72.7 | 62.8 | 52.2 | 53.9 | 61.0 | top |  |
| 23 | Thunderwake Handguards (278510) | 70.0 |  |  |  | 70.0 | 89.0 | 70.0 | 62.7 | 50.3 | 52.8 | 58.3 | top |  |
| 24 | Scalegut Clenchers (275616) | 77.0 |  |  |  | 77.0 | 73.6 | 77.0 | 61.9 | 53.7 | 66.2 | 88.4 | top, guide |  |
| 25 | Spiritcaller Grips (280952) | 71.0 |  |  | 2.9 | 73.9 | 88.3 | 73.9 | 66.9 | 55.4 | 57.9 | 63.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 29 | Spiritcaller Gloves (280958) | 68.4 |  |  | 1.0 | 69.4 | 84.6 | 69.4 | 64.0 | 52.4 | 53.7 | 60.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Voone's Vice Grips (13963) | 66.7 |  |  |  | 66.7 | 83.4 | 66.7 | 53.9 | 46.4 | 56.7 | 75.1 | top, guide |  |
| 35 | Shadowcraft Gloves (16712) | 52.4 |  |  | 4.3 | 56.6 | 54.7 | 56.6 | 45.0 | 43.3 | 56.5 | 81.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Raider Handguards (272101) | 78.2 |  |  |  | 78.2 | 79.6 | 78.2 | 70.2 | 56.9 | 59.3 | 65.2 | top |  |
| 47 | Savage Gladiator Grips (11730) | 67.3 |  |  | 1.2 | 68.5 | 67.1 | 68.5 | 56.6 | 49.5 | 59.3 | 77.6 | set partner |  |
| 49 | Spiritcaller Grips (273933) | 61.4 |  |  | 2.9 | 64.4 | 77.3 | 64.4 | 58.3 | 48.4 | 50.5 | 55.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 50 | Songwood Grasps (278941) | 47.4 |  |  |  | 47.4 | 76.8 | 47.4 | 44.1 | 31.7 | 30.5 | 43.1 | top |  |
| 52 | Soulwake Gauntlets (278438) | 74.6 |  |  |  | 74.6 | 76.1 | 74.6 | 67.9 | 55.1 | 56.0 | 64.3 | top |  |
| 55 | Spiritcaller Gloves (276539) | 59.5 |  |  | 1.0 | 60.5 | 74.1 | 60.5 | 55.8 | 45.7 | 46.9 | 52.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 56 | Starbreaker Gauntlets (278496) | 72.2 |  |  |  | 72.2 | 74.0 | 72.2 | 65.0 | 54.9 | 56.4 | 63.1 | top |  |
| 60 | Spiritcaller Gauntlets (280949) | 71.2 |  |  | 0.7 | 71.9 | 73.4 | 71.9 | 64.8 | 53.0 | 55.0 | 60.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 63 | Gauntlets of The Five Thunders (227006) | 52.8 |  |  | 4.3 | 57.0 | 72.1 | 57.0 | 53.1 | 43.8 | 44.7 | 49.4 | set partner |  |
| 85 | Spiritcaller Gauntlets (273937) | 61.8 |  |  | 0.7 | 62.5 | 63.8 | 62.5 | 56.3 | 46.0 | 47.8 | 52.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 90 | Fists of The Five Thunders (227022) | 57.0 |  |  | 4.3 | 61.2 | 61.7 | 61.2 | 54.9 | 46.4 | 47.5 | 53.2 | set partner |  |
| 92 | Bloodmail Gauntlets (14615) | 55.2 |  |  | 3.2 | 58.4 | 58.7 | 58.4 | 52.1 | 43.6 | 44.6 | 50.4 | set partner |  |
| 102 | Grasp of The Five Thunders (227014) | 47.0 |  |  | 4.3 | 51.2 | 54.0 | 51.2 | 49.1 | 40.6 | 40.8 | 45.6 | set partner |  |
| 105 | Gauntlets of Elements (16672) | 35.1 |  |  | 4.5 | 39.6 | 53.7 | 39.6 | 38.3 | 32.3 | 32.2 | 35.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Wraps (16705) | 28.7 |  |  | 4.5 | 33.2 | 48.6 | 33.2 | 32.7 | 26.4 | 26.4 | 29.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Cadaverous Gloves (14640) | 36.2 |  |  | 2.3 | 38.5 | 39.2 | 38.5 | 35.1 | 28.4 | 29.6 | 32.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | Stormshroud Gloves (21278) | 19.5 |  |  | 0.0 | 19.6 | 31.7 | 19.6 | 16.4 | 14.4 | 14.3 | 17.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 151 | Magister's Gloves (16684) | 23.1 |  |  | 4.5 | 27.6 | 30.6 | 27.6 | 28.0 | 23.7 | 23.2 | 25.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Devout Gloves (16692) | 21.7 |  |  | 4.5 | 26.2 | 29.1 | 26.2 | 27.0 | 22.7 | 22.1 | 24.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Wildheart Gloves (16717) | 13.3 |  |  | 5.4 | 18.8 | 21.9 | 18.8 | 20.7 | 18.7 | 17.3 | 19.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (50 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 123.7 |  |  |  | 123.7 | 116.1 | 123.7 | 91.1 | 92.4 | 141.2 | 195.8 | top, current | yes |
| 2 | Blackmaw Chain Belt (280067) | 92.0 |  |  |  | 92.0 | 87.6 | 92.0 | 64.3 | 72.4 | 101.9 | 141.5 | top, guide |  |
| 3 | Belt of Endless Marches (278256) | 87.7 |  |  |  | 87.7 | 82.7 | 87.7 | 64.6 | 65.0 | 90.1 | 135.7 | top |  |
| 4 | Darklash Girdle (278951) | 100.9 |  |  |  | 100.9 | 95.6 | 100.9 | 77.2 | 73.0 | 94.3 | 134.8 | top |  |
| 5 | Lover's Guile (278965) | 77.2 |  |  |  | 77.2 | 88.1 | 77.2 | 57.5 | 55.3 | 76.1 | 112.4 | top |  |
| 6 | Veilpiercer Girdle (280070) | 76.1 |  |  |  | 76.1 | 73.8 | 76.1 | 60.8 | 57.5 | 83.2 | 107.1 | top |  |
| 7 | Moonsplitter Cord (278308) | 60.0 |  |  |  | 60.0 | 67.5 | 60.0 | 39.8 | 45.2 | 66.5 | 106.2 | top |  |
| 8 | Vosh'gajin's Strand (13962) | 68.7 |  |  |  | 68.7 | 67.5 | 68.7 | 50.1 | 58.3 | 82.7 | 101.3 | top |  |
| 9 | Belt of the Trickster (22325) | 61.7 |  |  |  | 61.7 | 56.0 | 61.7 | 42.5 | 44.0 | 65.0 | 101.2 | top |  |
| 10 | Marksman's Girdle (22232) | 57.5 |  |  |  | 57.5 | 64.8 | 57.5 | 39.1 | 41.8 | 61.3 | 95.7 | top |  |
| 11 | Scalegut Belt (275617) | 75.8 |  |  |  | 75.8 | 71.6 | 75.8 | 59.1 | 53.2 | 68.1 | 94.5 | top, guide |  |
| 12 | Sash of the Grand Hunt (22207) | 72.9 |  |  |  | 72.9 | 69.2 | 72.9 | 56.5 | 51.7 | 67.1 | 94.3 | top |  |
| 13 | Foresight Girdle of Agility (13387, suffix 362) | 55.9 |  |  |  | 55.9 | 50.4 | 55.9 | 38.1 | 40.4 | 59.4 | 92.0 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 622) | 68.9 |  |  |  | 68.9 | 65.2 | 68.9 | 53.7 | 48.3 | 62.0 | 86.2 | top |  |
| 13 | Foresight Girdle of the Monkey (13387, suffix 621) | 68.8 |  |  |  | 68.8 | 64.8 | 68.8 | 53.0 | 48.3 | 62.8 | 88.4 | top |  |
| 14 | Masterwork Girdle of Agility (10269, suffix 362) | 54.1 |  |  |  | 54.1 | 48.6 | 54.1 | 36.5 | 39.2 | 58.0 | 90.5 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 621) | 67.0 |  |  |  | 67.0 | 63.0 | 67.0 | 51.5 | 47.0 | 61.5 | 86.9 | top |  |
| 14 | Masterwork Girdle of the Monkey (10269, suffix 622) | 67.1 |  |  |  | 67.1 | 63.4 | 67.1 | 52.2 | 47.0 | 60.6 | 84.7 | top |  |
| 15 | Mercurial Girdle of Agility (10154, suffix 362) | 53.7 |  |  |  | 53.7 | 48.2 | 53.7 | 36.2 | 38.9 | 57.8 | 90.2 | top |  |
| 15 | Mercurial Girdle of the Monkey (10154, suffix 622) | 66.7 |  |  |  | 66.7 | 63.0 | 66.7 | 51.8 | 46.7 | 60.4 | 84.4 | top |  |
| 15 | Mercurial Girdle of the Monkey (10154, suffix 621) | 66.6 |  |  |  | 66.6 | 62.6 | 66.6 | 51.1 | 46.8 | 61.2 | 86.6 | top |  |
| 16 | Triumphant Girdle of Agility (15683, suffix 362) | 53.3 |  |  |  | 53.3 | 47.9 | 53.3 | 35.9 | 38.6 | 57.5 | 89.9 | top |  |
| 17 | Dinosaur Hide Belt (287040) | 73.6 |  |  |  | 73.6 | 70.1 | 73.6 | 58.5 | 51.2 | 64.3 | 87.7 | top |  |
| 18 | Warpwood Binding (18393) | 67.9 |  |  |  | 67.9 | 64.1 | 67.9 | 52.3 | 48.9 | 61.6 | 86.7 | top, guide |  |
| 19 | Bloodmail Belt (14614) | 66.6 |  |  | 3.2 | 69.8 | 67.8 | 69.8 | 56.4 | 51.6 | 64.1 | 86.5 | top |  |
| 20 | Warbelt of the Wildlord (279497) | 73.9 |  |  |  | 73.9 | 86.4 | 73.9 | 67.3 | 54.3 | 56.9 | 63.0 | top |  |
| 21 | Magnificent Belt of Agility (15673, suffix 361) | 51.1 |  |  |  | 51.1 | 46.0 | 51.1 | 34.5 | 37.1 | 55.0 | 85.9 | top |  |
| 23 | Waistband of Ala'ro (278320) | 70.6 |  |  |  | 70.6 | 84.8 | 70.6 | 63.5 | 51.0 | 53.3 | 58.9 | top |  |
| 24 | Frostwolf Mail Belt (19088) | 66.0 |  |  |  | 66.0 | 63.6 | 66.0 | 52.4 | 47.3 | 59.6 | 82.0 | top, guide |  |
| 30 | Nagmara's Whipping Belt (11866) | 67.0 |  |  |  | 67.0 | 66.2 | 67.0 | 56.4 | 50.1 | 69.3 | 80.7 | top |  |
| 32 | Shadowcraft Belt (16713) | 50.9 |  |  | 4.3 | 55.2 | 53.3 | 55.2 | 43.7 | 42.3 | 55.4 | 80.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Starcaller Cord (279489) | 72.3 |  |  |  | 72.3 | 75.0 | 72.3 | 64.5 | 52.5 | 54.6 | 60.3 | top |  |
| 42 | Girdle of Soothing Winds (278295) | 72.6 |  |  |  | 72.6 | 73.6 | 72.6 | 64.8 | 53.4 | 54.7 | 61.6 | top |  |
| 49 | Beaststalker's Belt (16680) | 51.6 |  |  | 4.3 | 55.9 | 55.4 | 55.9 | 46.7 | 43.5 | 52.9 | 71.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Girdle of The Five Thunders (227018) | 51.5 |  |  | 4.3 | 55.7 | 69.9 | 55.7 | 50.8 | 42.0 | 43.6 | 47.7 | top |  |
| 60 | Belt of Faded Steps (278416) | 65.4 |  |  |  | 65.4 | 66.5 | 65.4 | 58.6 | 48.2 | 49.6 | 56.2 | top |  |
| 61 | Grovemender's Cinch (278392) | 64.5 |  |  |  | 64.5 | 65.5 | 64.5 | 57.5 | 48.1 | 49.2 | 55.2 | top |  |
| 70 | Broodwatcher's Belt (275620) | 62.0 |  |  |  | 62.0 | 61.5 | 62.0 | 54.9 | 42.8 | 45.4 | 50.9 | top |  |
| 74 | Cord of The Five Thunders (227008) | 55.3 |  |  | 4.3 | 59.6 | 60.0 | 59.6 | 53.3 | 45.1 | 46.0 | 51.4 | top |  |
| 75 | Sash of The Five Thunders (227010) | 52.9 |  |  | 4.3 | 57.2 | 59.1 | 57.2 | 53.2 | 44.2 | 44.6 | 50.2 | set partner |  |
| 78 | Defiler's Mail Girdle (20195) | 52.2 |  |  | 4.1 | 56.3 | 56.7 | 56.3 | 50.3 | 42.2 | 42.9 | 48.3 | set partner |  |
| 82 | Defiler's Chain Girdle (20150) | 51.9 |  |  | 4.1 | 56.0 | 55.7 | 56.0 | 49.7 | 41.5 | 42.6 | 48.0 | set partner |  |
| 86 | Cadaverous Belt (14636) | 46.2 |  |  | 2.3 | 48.5 | 49.4 | 48.5 | 40.2 | 39.0 | 46.4 | 54.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 92 | Cord of Elements (16673) | 40.7 |  |  | 4.5 | 45.2 | 48.4 | 45.2 | 42.2 | 35.6 | 35.9 | 39.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Defiler's Lizardhide Girdle (20171) | 41.1 |  |  | 4.1 | 45.2 | 45.8 | 45.2 | 40.5 | 34.6 | 34.8 | 39.3 | set partner |  |
| 98 | Defiler's Leather Girdle (20190) | 40.8 |  |  | 4.1 | 44.9 | 44.7 | 44.9 | 39.9 | 33.9 | 34.5 | 39.0 | set partner |  |
| 123 | Wildheart Belt (16716) | 30.3 |  |  | 5.4 | 35.7 | 38.4 | 35.7 | 34.8 | 29.2 | 29.2 | 32.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Dreadmist Belt (16702) | 28.1 |  |  | 4.5 | 32.6 | 35.6 | 32.6 | 31.6 | 26.5 | 26.5 | 29.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Magister's Belt (16685) | 23.3 |  |  | 4.5 | 27.8 | 30.2 | 27.8 | 26.3 | 22.6 | 22.8 | 24.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Belt (16696) | 16.7 |  |  | 4.5 | 21.2 | 24.2 | 21.2 | 21.9 | 19.2 | 18.6 | 20.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (51 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 131.1 |  |  |  | 131.1 | 133.9 | 131.1 | 95.7 | 93.7 | 127.6 | 189.1 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 123.5 |  |  |  | 123.5 | 115.6 | 123.5 | 93.3 | 88.5 | 120.5 | 174.9 | top, guide |  |
| 3 | Greatbear Legguards (278958) | 128.8 |  |  |  | 128.8 | 123.9 | 128.8 | 103.3 | 92.0 | 127.9 | 168.3 | top |  |
| 4 | Outrider's Leather Pants (22740) | 124.7 |  |  |  | 124.7 | 116.7 | 124.7 | 94.4 | 88.1 | 115.9 | 167.4 | top |  |
| 5 | Leggings of Borrowed Flesh (278436) | 106.9 |  |  |  | 106.9 | 99.3 | 106.9 | 76.8 | 79.3 | 108.8 | 163.4 | top |  |
| 6 | Prestor's Stride (278553) | 124.8 |  |  |  | 124.8 | 131.7 | 124.8 | 96.5 | 89.0 | 115.1 | 162.0 | top |  |
| 7 | Dusksong Dungarees (278294) | 113.1 |  |  |  | 113.1 | 104.5 | 113.1 | 88.4 | 76.3 | 108.2 | 161.2 | top |  |
| 8 | Nightsaber Leggings (279488) | 115.9 |  |  |  | 115.9 | 121.6 | 115.9 | 87.5 | 81.1 | 109.5 | 159.1 | top |  |
| 9 | Warstrife Leggings (11821) | 111.8 |  |  |  | 111.8 | 109.8 | 111.8 | 85.3 | 88.3 | 123.1 | 154.8 | top |  |
| 10 | Beaststalker's Pants (16678) | 91.1 |  |  | 4.3 | 95.4 | 90.8 | 95.4 | 72.8 | 72.3 | 96.5 | 141.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Leggings of Freedom and Sorrow (270115) | 99.8 |  |  |  | 99.8 | 94.6 | 99.8 | 76.6 | 72.8 | 105.0 | 141.1 | top |  |
| 12 | Leggings of Forgotten Duty (278248) | 115.6 |  |  |  | 115.6 | 114.4 | 115.6 | 98.0 | 85.3 | 115.9 | 136.2 | top |  |
| 13 | Plaguehound Leggings (18736) | 80.9 |  |  |  | 80.9 | 86.1 | 80.9 | 55.0 | 58.0 | 86.4 | 135.5 | top |  |
| 14 | Masterwork Legplates of Agility (10273, suffix 371) | 81.8 |  |  |  | 81.8 | 73.7 | 81.8 | 55.9 | 59.2 | 86.7 | 134.1 | top |  |
| 14 | Masterwork Legplates of the Monkey (10273, suffix 638) | 98.7 |  |  |  | 98.7 | 93.2 | 98.7 | 76.7 | 69.2 | 89.2 | 124.4 | top |  |
| 15 | Cured Staghide Leggings (276339) | 90.4 |  |  |  | 90.4 | 85.6 | 90.4 | 68.9 | 66.8 | 98.7 | 131.7 | top |  |
| 16 | Spearfisher's Waders (287031) | 84.0 |  |  |  | 84.0 | 81.0 | 84.0 | 59.1 | 68.0 | 94.4 | 131.3 | top |  |
| 17 | Mercurial Legguards of Agility (10162, suffix 370) | 79.7 |  |  |  | 79.7 | 72.0 | 79.7 | 54.6 | 57.7 | 84.3 | 130.1 | top |  |
| 18 | Triumphant Legplates of Agility (15685, suffix 370) | 79.7 |  |  |  | 79.7 | 72.0 | 79.7 | 54.6 | 57.7 | 84.3 | 130.1 | top |  |
| 19 | Magnificent Leggings of Agility (15676, suffix 370) | 78.6 |  |  |  | 78.6 | 70.9 | 78.6 | 53.6 | 56.9 | 83.4 | 129.2 | top |  |
| 20 | Shadowcraft Pants (16709) | 79.7 |  |  | 4.3 | 83.9 | 79.0 | 83.9 | 63.1 | 62.6 | 85.8 | 128.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Tristam Legguards (12964) | 104.2 |  |  |  | 104.2 | 104.8 | 104.2 | 81.1 | 84.6 | 105.8 | 126.1 | top, guide |  |
| 23 | Savage Gladiator Leggings (11728) | 99.3 |  |  | 1.2 | 100.5 | 95.9 | 100.5 | 79.6 | 71.7 | 90.8 | 124.7 | top |  |
| 26 | Leggings of Destruction (18524) | 106.3 |  |  |  | 106.3 | 102.6 | 106.3 | 86.2 | 75.8 | 90.6 | 120.5 | top, guide |  |
| 36 | Overgrowth Leggings (279516) | 97.2 |  |  |  | 97.2 | 111.8 | 97.2 | 87.4 | 70.4 | 73.6 | 81.1 | top |  |
| 37 | Kaldorei Resistance Leggings (278511) | 105.8 |  |  |  | 105.8 | 105.1 | 105.8 | 89.8 | 76.6 | 88.7 | 111.6 | top |  |
| 38 | Blademaster Leggings (12963) | 67.7 |  |  |  | 67.7 | 81.1 | 67.7 | 44.0 | 64.1 | 88.8 | 111.0 | top |  |
| 39 | Spiritcaller Leggings (280954) | 104.4 |  |  | 2.9 | 107.3 | 108.4 | 107.3 | 96.0 | 79.9 | 82.7 | 92.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 43 | Bloodmail Legguards (14612) | 90.8 |  |  | 3.2 | 94.0 | 92.4 | 94.0 | 78.2 | 69.0 | 82.2 | 106.6 | set partner |  |
| 45 | Spiritcaller Kilt (280960) | 103.5 |  |  | 1.0 | 104.5 | 106.0 | 104.5 | 93.7 | 76.9 | 80.3 | 88.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 46 | Outrider's Lizardhide Pants (22741) | 96.4 |  |  |  | 96.4 | 97.9 | 96.4 | 83.6 | 72.4 | 83.3 | 105.7 | top |  |
| 47 | Spiritcaller Pants (280947) | 102.5 |  |  | 0.7 | 103.1 | 105.3 | 103.1 | 93.7 | 77.0 | 78.5 | 89.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Leggings of Ancient Council (278443) | 100.7 |  |  |  | 100.7 | 101.0 | 100.7 | 89.0 | 73.8 | 76.1 | 85.7 | top |  |
| 59 | Leggings of the White Summit (278319) | 80.7 |  |  |  | 80.7 | 97.9 | 80.7 | 71.9 | 57.1 | 59.7 | 68.2 | top |  |
| 60 | Outrider's Mail Leggings (22676) | 96.0 |  |  |  | 96.0 | 97.3 | 96.0 | 86.1 | 70.1 | 71.2 | 81.2 | top |  |
| 66 | Spiritcaller Leggings (273932) | 91.3 |  |  | 2.9 | 94.2 | 94.9 | 94.2 | 84.1 | 70.1 | 72.6 | 81.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 71 | Kilt of Eternal Devotion (278967) | 90.2 |  |  |  | 90.2 | 92.9 | 90.2 | 82.3 | 68.1 | 69.0 | 77.9 | top |  |
| 78 | Spiritcaller Kilt (276538) | 88.5 |  |  | 1.0 | 89.5 | 90.8 | 89.5 | 80.3 | 65.9 | 68.8 | 75.7 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 81 | Spiritcaller Pants (273936) | 88.3 |  |  | 0.7 | 88.9 | 90.6 | 88.9 | 80.5 | 66.3 | 67.5 | 76.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 82 | Kilt of The Five Thunders (227005) | 70.7 |  |  | 4.3 | 74.9 | 90.3 | 74.9 | 69.2 | 57.2 | 58.7 | 64.7 | set partner |  |
| 85 | Legplates of The Five Thunders (227020) | 80.9 |  |  | 4.3 | 85.2 | 87.2 | 85.2 | 77.6 | 63.7 | 66.2 | 72.6 | set partner |  |
| 90 | Defias Enforcer's Legguards (276746) | 48.8 |  |  |  | 48.8 | 56.5 | 48.8 | 31.7 | 35.3 | 53.6 | 85.7 | unvalued: set not in the sim |  |
| 101 | Leggings of The Five Thunders (227012) | 71.4 |  |  | 4.3 | 75.7 | 78.6 | 75.7 | 70.8 | 58.1 | 59.0 | 65.8 | set partner |  |
| 110 | Stormshroud Pants (15057) | 49.6 |  |  | 0.0 | 49.6 | 48.5 | 49.6 | 34.5 | 43.7 | 55.5 | 69.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 112 | Cadaverous Leggings (14638) | 64.1 |  |  | 2.3 | 66.3 | 67.5 | 66.3 | 56.2 | 51.5 | 59.6 | 68.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 113 | Kilt of Elements (16668) | 57.1 |  |  | 4.5 | 61.6 | 65.7 | 61.6 | 58.2 | 49.0 | 49.0 | 54.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Wildheart Kilt (16719) | 48.6 |  |  | 5.4 | 54.0 | 57.5 | 54.0 | 52.0 | 43.3 | 43.8 | 48.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Magister's Leggings (16687) | 32.2 |  |  | 4.5 | 36.7 | 52.3 | 36.7 | 37.2 | 30.9 | 30.2 | 34.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Dreadmist Leggings (16699) | 38.5 |  |  | 4.5 | 43.0 | 47.0 | 43.0 | 42.9 | 35.4 | 35.0 | 39.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | The Postmaster's Trousers (13389) | 35.6 |  |  | 2.1 | 37.8 | 41.6 | 37.8 | 37.4 | 30.9 | 30.7 | 34.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Devout Skirt (16694) | 32.7 |  |  | 4.5 | 37.2 | 41.4 | 37.2 | 38.0 | 31.7 | 30.9 | 34.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Hidden Tracks (278503) | 86.1 |  |  |  | 86.1 | 78.4 | 86.1 | 59.7 | 61.5 | 90.2 | 139.7 | top |  |
| 2 | Pulsewalker Boots (278919) | 99.2 |  |  |  | 99.2 | 92.0 | 99.2 | 73.6 | 70.9 | 94.2 | 137.6 | top |  |
| 3 | Ash Covered Boots (18716) | 87.4 |  |  |  | 87.4 | 83.9 | 87.4 | 61.4 | 70.0 | 101.5 | 136.9 | top |  |
| 4 | Stillwater Striders (278930) | 91.5 |  |  |  | 91.5 | 84.3 | 91.5 | 66.1 | 65.3 | 90.1 | 135.9 | top |  |
| 5 | Boots of Emerald Lightning (278444) | 95.5 |  |  |  | 95.5 | 106.6 | 95.5 | 73.1 | 69.3 | 90.9 | 129.5 | top, current |  |
| 6 | Foreststalker Treads (278480) | 88.9 |  |  |  | 88.9 | 82.8 | 88.9 | 66.5 | 63.0 | 83.5 | 122.0 | top |  |
| 7 | Beaststalker's Boots (16675) | 78.1 |  |  | 4.3 | 82.4 | 76.8 | 82.4 | 61.7 | 60.0 | 80.7 | 116.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Drudge Boots (21532) | 86.6 |  |  |  | 86.6 | 82.3 | 86.6 | 67.5 | 62.5 | 80.5 | 112.4 | top |  |
| 9 | Wind Dancer Boots (13260) | 67.1 |  |  |  | 67.1 | 65.7 | 67.1 | 47.0 | 57.6 | 80.6 | 111.7 | top |  |
| 10 | Ashleaf Treads (278409) | 92.6 |  |  |  | 92.6 | 107.9 | 92.6 | 79.9 | 67.5 | 86.0 | 99.2 | top |  |
| 11 | Defiler's Chain Greaves (20154) | 83.6 |  |  | 4.1 | 87.7 | 84.0 | 87.7 | 70.1 | 63.3 | 79.0 | 107.2 | top, guide |  |
| 12 | Defiler's Mail Greaves (20199) | 83.6 |  |  | 4.1 | 87.7 | 84.0 | 87.7 | 70.1 | 63.3 | 79.0 | 107.2 | top |  |
| 13 | Mongoose Boots (18506) | 66.0 |  |  |  | 66.0 | 60.1 | 66.0 | 45.8 | 47.1 | 69.1 | 107.1 | top |  |
| 14 | Timmy's Galoshes (13402) | 78.8 |  |  |  | 78.8 | 74.6 | 78.8 | 60.1 | 56.5 | 74.4 | 106.3 | top, guide |  |
| 15 | Shadowcraft Boots (16711) | 62.3 |  |  | 4.3 | 66.5 | 65.0 | 66.5 | 47.8 | 48.6 | 68.8 | 103.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Swiftdart Battleboots (13284) | 76.2 |  |  |  | 76.2 | 72.3 | 76.2 | 58.5 | 54.7 | 71.7 | 101.9 | top, guide |  |
| 17 | Fleetfoot Greaves (11627) | 67.8 |  |  |  | 67.8 | 63.0 | 67.8 | 49.6 | 48.8 | 67.3 | 99.5 | top |  |
| 18 | Swiftwalker Boots (12553) | 61.6 |  |  |  | 61.6 | 56.4 | 61.6 | 43.2 | 44.4 | 64.5 | 99.3 | top |  |
| 19 | Boots of Ferocity (22472) | 73.6 |  |  |  | 73.6 | 71.1 | 73.6 | 58.5 | 54.5 | 76.0 | 98.8 | top |  |
| 20 | Savage Gladiator Greaves (11731) | 76.0 |  |  | 1.2 | 77.2 | 73.4 | 77.2 | 60.5 | 55.3 | 71.0 | 98.6 | top, guide |  |
| 31 | Octoclaw Chain Boots (280017) | 78.6 |  |  |  | 78.6 | 76.4 | 78.6 | 64.1 | 56.0 | 67.9 | 89.9 | top |  |
| 33 | Defiler's Leather Boots (20186) | 69.7 |  |  | 4.1 | 73.8 | 70.8 | 73.8 | 59.5 | 53.2 | 66.0 | 88.9 | top |  |
| 43 | Flame Walkers (18047) | 68.8 |  |  |  | 68.8 | 68.3 | 68.8 | 52.5 | 55.1 | 68.9 | 82.5 | top |  |
| 46 | Summitrider Footpads (278274) | 53.9 |  |  |  | 53.9 | 81.4 | 53.9 | 50.5 | 40.4 | 41.4 | 46.4 | top |  |
| 51 | Bloodmail Boots (14616) | 63.7 |  |  | 3.2 | 66.9 | 78.6 | 66.9 | 55.8 | 49.3 | 58.2 | 74.7 | top |  |
| 52 | Spiritcaller Boots (280959) | 76.7 |  |  | 1.0 | 77.7 | 78.6 | 77.7 | 69.6 | 57.4 | 60.0 | 65.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 54 | Spiritcaller Treads (280953) | 73.8 |  |  | 2.9 | 76.8 | 77.5 | 76.8 | 68.6 | 58.3 | 60.1 | 67.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 57 | Defiler's Lizardhide Boots (20167) | 65.1 |  |  | 4.1 | 69.2 | 67.9 | 69.2 | 58.0 | 50.4 | 59.4 | 76.1 | set partner |  |
| 61 | Spiritcaller Greaves (280945) | 72.0 |  |  | 0.7 | 72.7 | 74.8 | 72.7 | 66.9 | 54.7 | 56.1 | 62.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 67 | Flickerstep Treads (278937) | 69.7 |  |  |  | 69.7 | 71.7 | 69.7 | 63.4 | 51.3 | 53.4 | 59.1 | top |  |
| 69 | Snowrunners (278656) | 70.7 |  |  |  | 70.7 | 71.6 | 70.7 | 63.4 | 51.2 | 53.6 | 59.0 | top |  |
| 73 | Boots of Gentle Rain (279492) | 69.2 |  |  |  | 69.2 | 70.2 | 69.2 | 62.3 | 50.5 | 51.5 | 57.7 | top |  |
| 76 | Treads of The Five Thunders (227023) | 63.4 |  |  | 4.3 | 67.7 | 69.1 | 67.7 | 61.7 | 51.1 | 52.5 | 57.9 | top |  |
| 77 | Shadowy Mail Greaves (18694) | 69.0 |  |  |  | 69.0 | 68.8 | 69.0 | 64.0 | 47.0 | 52.9 | 59.1 | top |  |
| 78 | Spiritcaller Treads (273935) | 65.3 |  |  | 2.9 | 68.3 | 68.7 | 68.3 | 60.9 | 51.8 | 53.3 | 59.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 79 | Spiritcaller Boots (276541) | 66.9 |  |  | 1.0 | 67.9 | 68.6 | 67.9 | 60.8 | 50.1 | 52.4 | 57.6 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 82 | Slippers of The Five Thunders (227007) | 60.6 |  |  | 4.3 | 64.9 | 67.5 | 64.9 | 60.5 | 50.4 | 51.4 | 56.6 | set partner |  |
| 88 | Spiritcaller Greaves (273939) | 62.6 |  |  | 0.7 | 63.2 | 65.0 | 63.2 | 58.1 | 47.5 | 48.8 | 54.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 89 | Boots of Elements (16670) | 45.0 |  |  | 4.5 | 49.5 | 49.0 | 49.5 | 41.7 | 39.9 | 48.0 | 65.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Greaves of The Five Thunders (227015) | 53.8 |  |  | 4.3 | 58.1 | 61.1 | 58.1 | 55.5 | 45.9 | 45.7 | 51.5 | set partner |  |
| 103 | Cadaverous Walkers (14641) | 55.8 |  |  | 2.3 | 58.0 | 58.2 | 58.0 | 52.1 | 40.9 | 43.1 | 47.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 134 | Dreadmist Sandals (16704) | 38.9 |  |  | 4.5 | 43.4 | 45.3 | 43.4 | 41.2 | 33.2 | 33.9 | 37.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Defias Enforcer's Prowlers (287021) | 42.8 |  |  |  | 42.8 | 43.3 | 42.8 | 38.5 | 29.9 | 31.5 | 35.2 | unvalued: set not in the sim |  |
| 152 | The Postmaster's Treads (13391) | 36.1 |  |  | 2.1 | 38.2 | 40.4 | 38.2 | 36.1 | 29.3 | 29.8 | 33.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 153 | Wildheart Boots (16715) | 32.2 |  |  | 5.4 | 37.6 | 40.3 | 37.6 | 37.0 | 30.7 | 30.5 | 34.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Devout Sandals (16691) | 23.8 |  |  | 4.5 | 28.3 | 31.2 | 28.3 | 28.8 | 24.0 | 23.5 | 26.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Magister's Boots (16682) | 22.7 |  |  | 4.5 | 27.2 | 30.2 | 27.2 | 27.6 | 23.6 | 23.1 | 25.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Stormcloth Boots (10039) | 29.2 |  |  |  | 29.2 | 29.7 | 29.2 | 26.3 | 21.5 | 22.7 | 24.9 | unvalued: set not in the sim |  |

## finger (39 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 46.3 |  |  |  | 46.3 | 44.2 | 46.3 | 27.4 | 42.1 | 69.4 | 94.8 | top |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 39.3 |  |  |  | 39.3 | 38.9 | 39.3 | 33.5 | 28.1 | 37.1 | 43.2 | top |  |
| 2 | The Uncertain Circle (278945) | 53.4 |  |  |  | 53.4 | 47.6 | 53.4 | 36.2 | 35.4 | 55.0 | 90.7 | top, current |  |
| 3 | Nordrassil's Ward (279518) | 69.4 |  |  |  | 69.4 | 68.7 | 69.4 | 58.9 | 51.2 | 68.6 | 79.8 | top |  |
| 4 | Prismatic Band of Eluding (12017, suffix 1772) | 34.3 |  |  |  | 34.3 | 32.5 | 34.3 | 17.8 | 32.2 | 52.6 | 76.0 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 61.4 |  |  |  | 61.4 | 59.5 | 61.4 | 51.3 | 42.1 | 59.9 | 73.7 | top, current |  |
| 6 | Basaltus' Seal (278269) | 49.8 |  |  |  | 49.8 | 49.3 | 49.8 | 43.7 | 39.4 | 60.3 | 73.5 | top |  |
| 7 | Jungle Ring of Eluding (12016, suffix 1771) | 32.7 |  |  |  | 32.7 | 31.1 | 32.7 | 16.9 | 31.1 | 50.6 | 72.4 | top |  |
| 8 | Watcher's Signet of Vigilance (275980) | 56.2 |  |  |  | 56.2 | 54.4 | 56.2 | 46.7 | 38.7 | 56.3 | 69.5 | top, guide |  |
| 9 | Dark Iron Ring of Eluding (11945, suffix 1766) | 31.2 |  |  |  | 31.2 | 29.8 | 31.2 | 16.1 | 29.9 | 48.5 | 68.8 | top |  |
| 10 | Arctic Ring of Eluding (12014, suffix 1766) | 31.2 |  |  |  | 31.2 | 29.8 | 31.2 | 16.1 | 29.9 | 48.5 | 68.8 | top |  |
| 11 | Swamp Ring of Eluding (12015, suffix 1766) | 31.2 |  |  |  | 31.2 | 29.8 | 31.2 | 16.1 | 29.9 | 48.5 | 68.8 | top |  |
| 12 | Innervating Band (18701) | 38.9 |  |  |  | 38.9 | 35.3 | 38.9 | 26.4 | 27.6 | 41.8 | 66.4 | top |  |
| 13 | Ring of Awareness (272409) | 49.3 |  |  |  | 49.3 | 48.8 | 49.3 | 40.8 | 37.9 | 56.4 | 66.3 | top |  |
| 14 | Gloomrunner's Ring (278426) | 42.6 |  |  |  | 42.6 | 59.0 | 42.6 | 30.9 | 29.8 | 42.6 | 64.7 | top |  |
| 15 | Jasper Link of Eluding (11978, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 16 | Peridot Circle of Eluding (11979, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 17 | Opal Ring of Eluding (11980, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 18 | Quicksilver Ring of Eluding (11991, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 20 | Obsidian Band of Eluding (12004, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 21 | Granite Ring of Eluding (12005, suffix 1760) | 28.0 |  |  |  | 28.0 | 27.2 | 28.0 | 14.4 | 27.6 | 44.4 | 61.6 | top |  |
| 22 | Cutthroat's Signet (272408) | 35.6 |  |  |  | 35.6 | 45.2 | 35.6 | 24.0 | 25.3 | 38.6 | 61.4 | top, guide |  |
| 23 | Tracker's Signet of Vigilance (275975) | 49.4 |  |  |  | 49.4 | 47.7 | 49.4 | 41.0 | 33.7 | 49.2 | 61.1 | top, guide |  |
| 30 | Band of the Steadfast Hero (22331) | 45.8 |  |  |  | 45.8 | 45.4 | 45.8 | 38.4 | 34.5 | 49.2 | 57.6 | top |  |
| 31 | Ezra's Seal of Authenticity (276396) | 42.7 |  |  |  | 42.7 | 43.1 | 42.7 | 33.5 | 34.8 | 47.9 | 57.5 | top |  |
| 33 | Band of Fallen Ambition (280212) | 25.3 |  |  |  | 25.3 | 43.6 | 25.3 | 15.5 | 19.7 | 32.6 | 54.3 | top |  |
| 34 | Nighthunt Signet (278547) | 38.6 |  |  |  | 38.6 | 38.1 | 38.6 | 30.6 | 29.3 | 38.2 | 53.9 | top |  |
| 36 | Purified Loop (278927) | 44.3 |  |  |  | 44.3 | 44.3 | 44.3 | 37.6 | 33.1 | 45.7 | 53.3 | top |  |
| 37 | Ring of Demonic Potency (18315) | 40.9 |  |  |  | 40.9 | 40.1 | 40.9 | 33.7 | 30.7 | 45.1 | 53.1 | top |  |
| 40 | Myrmidon's Signet (2246) | 42.4 |  |  |  | 42.4 | 41.4 | 42.4 | 34.6 | 29.9 | 37.6 | 51.4 | top, guide |  |
| 41 | Initiate's Signet of Vigilance (275971) | 39.2 |  |  |  | 39.2 | 37.5 | 39.2 | 32.2 | 26.4 | 39.6 | 50.0 | top |  |
| 42 | Naglering (11669) | 41.4 | 0.5 |  |  | 41.9 | 41.1 | 41.9 | 35.3 | 30.8 | 41.6 | 48.4 | top |  |
| 43 | Ring of Root and Star (278506) | 42.6 |  |  |  | 42.6 | 41.5 | 42.6 | 36.4 | 28.0 | 37.8 | 47.7 | top |  |
| 46 | Signet of Darkhallow (278981) | 25.2 |  |  |  | 25.2 | 43.5 | 25.2 | 22.7 | 18.7 | 19.2 | 21.2 | top |  |
| 48 | Warden's Signet of Ferocity (275981) | 29.0 |  |  |  | 29.0 | 42.9 | 29.0 | 26.6 | 20.4 | 21.5 | 24.0 | top |  |
| 51 | Band of Flesh (13373) | 38.3 |  |  |  | 38.3 | 37.8 | 38.3 | 32.7 | 26.4 | 30.6 | 38.4 | top |  |
| 57 | Ouroboros Ring (260216) | 35.9 |  |  |  | 35.9 | 36.1 | 35.9 | 32.2 | 24.9 | 26.4 | 29.7 | top |  |
| 120 | The Postmaster's Seal (13392) | 13.0 |  |  | 2.1 | 15.1 | 17.2 | 15.1 | 15.9 | 13.6 | 13.2 | 14.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 49.5 |  |  |  | 49.5 | 47.2 | 49.5 | 32.4 | 41.4 | 72.2 | 89.6 | top, current |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 40.4 |  |  |  | 40.4 | 41.2 | 40.4 | 20.5 | 43.6 | 68.2 | 87.2 | top, current: unmodelled use |  |
| 3 | Defender's Grip Stabilizer (272440) | 44.0 |  |  |  | 44.0 | 42.5 | 44.0 | 34.0 | 35.8 | 61.2 | 73.0 | top, guide |  |
| 4 | Vigilance Charm (18370) | 2.1 | 67.4 |  |  | 69.5 | 70.1 | 69.5 | 69.8 | 69.7 | 69.8 | 69.9 | top, guide |  |
| 5 | Seed of Eternity (278208) | 51.0 |  |  |  | 51.0 | 49.9 | 51.0 | 41.6 | 38.9 | 59.3 | 70.0 | top |  |
| 6 | The Lion Horn of Stormwind (14557) | 27.1 | 20.5 |  |  | 47.6 | 46.7 | 47.6 | 41.5 | 42.6 | 58.2 | 65.5 | top |  |
| 7 | Smotts' Compass (4130) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 10.2 | 21.8 | 34.1 | 43.6 | top |  |
| 8 | Mark of Tyranny (13966) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 10.2 | 21.8 | 34.1 | 43.6 | top, guide |  |
| 9 | Frostwolf Insignia Rank 3 (17906) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 10.2 | 21.8 | 34.1 | 43.6 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 4 (17907) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 10.2 | 21.8 | 34.1 | 43.6 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 5 (17908) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 10.2 | 21.8 | 34.1 | 43.6 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 10.2 | 21.8 | 34.1 | 43.6 | top, unvalued: unmodelled use |  |
| 13 | Fingerbreaker Stamp (276743) | 20.3 |  |  |  | 20.3 | 19.6 | 20.3 | 15.7 | 16.5 | 28.3 | 33.7 | top |  |
| 14 | Demon's Blood (10779) | 17.8 |  |  |  | 17.8 | 17.6 | 17.8 | 18.5 | 13.1 | 25.8 | 30.2 | top |  |
| 15 | The Hanging Thread (278939) | 24.2 |  |  |  | 24.2 | 25.2 | 24.2 | 26.5 | 16.3 | 21.9 | 24.4 | top |  |
| 16 | Force of Will (11810) | 13.5 | 1.0 |  |  | 14.6 | 14.1 | 14.6 | 11.5 | 12.0 | 19.9 | 23.5 | top |  |
| 17 | Darkmoon Card: Heroism (19287) | 0.0 | 23.0 |  |  | 23.0 | 23.0 | 23.0 | 23.0 | 23.0 | 23.0 | 23.0 | top |  |
| 18 | Scalding Flamehoof (280074) | 14.3 |  |  |  | 14.3 | 14.4 | 14.3 | 11.6 | 11.2 | 14.7 | 21.8 | top |  |
| 19 | Defiler's Talisman (20072) | 20.6 |  |  |  | 20.6 | 20.6 | 20.6 | 18.4 | 13.7 | 14.6 | 16.6 | top, unvalued: unmodelled use |  |
| 20 | Shen'dralar Relic (277559) | 20.3 |  |  |  | 20.3 | 19.7 | 20.3 | 18.9 | 13.2 | 15.7 | 18.4 | top |  |
| 21 | Relentless Raider's Seal (272060) | 20.0 |  |  |  | 20.0 | 19.6 | 20.0 | 18.3 | 13.1 | 14.9 | 17.2 | top |  |
| 22 | Darkspear Voodoo Seal (272061) | 17.4 |  |  |  | 17.4 | 17.5 | 17.4 | 15.8 | 12.0 | 11.8 | 14.1 | top |  |
| 24 | Defiler's Talisman (21115) | 17.2 |  |  |  | 17.2 | 17.2 | 17.2 | 15.4 | 11.4 | 12.2 | 13.8 | top, unvalued: unmodelled use |  |
| 25 | Flamebreak Talisman (280071) | 0.8 | 16.1 |  |  | 16.9 | 16.8 | 16.9 | 16.5 | 16.4 | 16.1 | 16.1 | top |  |
| 26 | Adaptive Combat Assistant (272437) | 1.9 | 13.7 |  |  | 15.5 | 14.4 | 15.5 | 14.9 | 12.0 | 12.7 | 16.4 | top |  |
| 27 | Guardian Talisman (1490) | 15.4 |  |  |  | 15.4 | 15.5 | 15.4 | 13.8 | 10.2 | 10.9 | 12.4 | top |  |
| 31 | Chained Essence of Eranikus (10455) | 0.0 | 12.2 |  |  | 12.2 | 12.2 | 12.2 | 12.2 | 12.2 | 12.2 | 12.2 | top, guide |  |
| 35 | Ultra-Flash Shadow Reflector (18639) | 5.7 |  |  |  | 5.7 | 6.0 | 5.7 | 10.7 | 2.8 | 9.3 | 10.4 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 2.4 |  |  |  | 2.4 | 2.1 | 2.4 | 1.8 | 2.3 | 2.5 | 2.9 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | 0.4 | 0.4 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ankh of Life (1713) | -1.5 |  |  |  | -1.5 | -0.1 | -1.5 | 0.5 | 0.5 | -0.4 | 0.3 | unvalued: unmodelled use |  |
| 78 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (41 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 184.9 |  |  | 184.9 | 184.9 | 184.9 | 184.9 | 184.9 | 184.9 | 184.9 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 37.3 | 14.3 | 47.6 |  | 99.2 | 95.8 | 99.2 | 87.5 | 88.3 | 101.7 | 124.7 | top |  |
| 3 | Stormwraith's Talon (278220) | 33.3 |  | 59.1 |  | 92.3 | 89.5 | 92.3 | 84.7 | 79.4 | 86.1 | 101.7 | top |  |
| 4 | Greenhammer (279261) | 33.1 |  | 52.1 |  | 85.2 | 96.3 | 85.2 | 77.3 | 75.0 | 83.2 | 97.5 | top, guide |  |
| 5 | Bandalar's Grasp (278209) | 37.1 |  | 43.0 |  | 80.1 | 97.2 | 80.1 | 77.8 | 75.6 | 77.0 | 78.1 | top |  |
| 6 | Deceit (228162) | 35.7 |  | 40.4 |  | 76.1 | 76.5 | 76.1 | 64.5 | 72.4 | 85.4 | 96.5 | top |  |
| 7 | Edge of Obsession (278670) | 32.2 |  | 37.3 |  | 69.4 | 66.0 | 69.4 | 58.2 | 60.3 | 73.4 | 95.9 | top |  |
| 8 | Bone Slicing Hatchet (18737) | 28.9 |  | 32.9 |  | 61.8 | 58.7 | 61.8 | 51.5 | 53.6 | 65.8 | 86.6 | top |  |
| 9 | Matron's Call (278551) | 35.4 |  | 46.7 |  | 82.1 | 85.8 | 82.1 | 81.6 | 78.1 | 78.4 | 80.7 | top |  |
| 10 | Well Balanced Axe (18347) | 32.6 |  | 33.3 |  | 65.9 | 63.2 | 65.9 | 56.3 | 56.2 | 66.9 | 85.3 | top |  |
| 11 | Dreadmire Hatchet (278227) | 14.5 |  | 68.5 |  | 83.0 | 83.7 | 83.0 | 82.1 | 79.1 | 79.8 | 81.2 | top |  |
| 12 | Bagh Nakh (250618) | 28.9 |  | 29.7 |  | 58.6 | 55.4 | 58.6 | 48.3 | 50.4 | 62.5 | 83.3 | top |  |
| 13 | Deepscar Knucklebreaker (278555) | 13.4 |  | 69.7 |  | 83.1 | 83.3 | 83.1 | 81.7 | 79.6 | 79.7 | 81.4 | top |  |
| 14 | Beastbreaker (278222) | 13.7 |  | 67.4 |  | 81.1 | 81.6 | 81.1 | 80.0 | 77.1 | 77.6 | 78.7 | top |  |
| 15 | The Tangleclaw (278668) | 45.7 |  | 30.1 |  | 75.7 | 80.6 | 75.7 | 72.3 | 68.9 | 70.2 | 72.1 | top |  |
| 16 | Dream's Divide (279513) | 44.9 |  | 19.1 |  | 64.0 | 80.2 | 64.0 | 61.1 | 56.8 | 58.4 | 60.3 | top |  |
| 17 | Secare'alas, Edge of Shattering Skies (278461) | 13.7 | 6.1 | 42.7 |  | 62.5 | 79.5 | 62.5 | 61.1 | 57.9 | 58.5 | 59.9 | top |  |
| 18 | Ironfoe (11684) | 0.0 | 34.7 | 42.8 |  | 77.5 | 77.5 | 77.5 | 77.5 | 77.5 | 77.5 | 77.5 | top, guide |  |
| 19 | Lefty's Brass Knuckle (22317) | 20.5 |  | 32.2 |  | 52.7 | 50.2 | 52.7 | 44.1 | 47.9 | 58.8 | 77.3 | top |  |
| 20 | Eskhandar's Right Claw (18203) | 0.0 | 12.8 | 62.8 | 1.0 | 76.6 | 76.6 | 76.6 | 76.6 | 76.6 | 76.6 | 76.6 | top |  |
| 21 | Deathbringer (17068) | 0.0 | 10.5 | 61.6 |  | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | 72.1 | top |  |
| 22 | Scout's Blade (19542) | 28.9 |  | 17.8 |  | 46.7 | 43.6 | 46.7 | 36.4 | 38.5 | 50.7 | 71.5 | top |  |
| 23 | Timeworn Mace (18376) | 26.4 |  | 44.7 |  | 71.1 | 71.4 | 71.1 | 68.5 | 63.0 | 64.2 | 66.6 | top |  |
| 26 | Riftbite (278665) | 0.0 |  | 69.6 |  | 69.6 | 69.6 | 69.6 | 69.6 | 69.6 | 69.6 | 69.6 | top |  |
| 28 | Bloodfist (11744) | 11.4 | 20.1 | 37.0 |  | 68.4 | 68.8 | 68.4 | 67.5 | 65.0 | 65.4 | 66.4 | top |  |
| 29 | Fang of the Forlorn (278223) | 42.7 |  | 22.0 |  | 64.7 | 68.2 | 64.7 | 63.5 | 58.1 | 58.8 | 62.0 | top |  |
| 30 | Flurry Axe (871) | 0.0 | 36.0 | 31.7 |  | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | top |  |
| 31 | Scarlet Malice (276398) | 18.6 |  | 48.3 |  | 67.0 | 67.4 | 67.0 | 65.3 | 61.2 | 62.0 | 63.6 | top |  |
| 35 | Willey's Back Scratcher (22404) | 22.1 |  | 43.7 |  | 65.8 | 66.2 | 65.8 | 63.8 | 58.9 | 59.8 | 61.8 | top |  |
| 40 | Hand of Edward the Odd (2243) | 26.0 | 3.1 | 29.2 |  | 58.4 | 63.3 | 58.4 | 59.3 | 59.4 | 59.2 | 59.8 | guide |  |
| 49 | Axe of the Deep Woods (811) | 0.0 | 11.0 | 49.5 |  | 60.5 | 60.5 | 60.5 | 60.5 | 60.5 | 60.5 | 60.5 | top |  |
| 59 | Fist of Stone (17733) | 18.3 |  | 37.0 |  | 55.3 | 55.9 | 55.3 | 54.1 | 49.7 | 50.2 | 52.3 | unvalued: unmodelled chance on hit |  |
| 101 | Hurd Smasher (13198) | 0.0 |  | 46.1 |  | 46.1 | 46.1 | 46.1 | 46.1 | 46.1 | 46.1 | 46.1 | unvalued: unmodelled chance on hit |  |
| 109 | Fist of the Damned (10804) | 6.8 |  | 33.5 |  | 40.2 | 40.0 | 40.2 | 38.7 | 39.0 | 42.9 | 44.7 | unvalued: unmodelled chance on hit |  |
| 116 | Masterwork Stormhammer (12794) | 0.0 | 3.0 | 39.3 |  | 42.3 | 42.3 | 42.3 | 42.3 | 42.3 | 42.3 | 42.3 | guide |  |
| 117 | Fist of Stone (17943) | 4.9 |  | 37.0 |  | 41.8 | 41.7 | 41.8 | 41.2 | 40.4 | 40.6 | 41.0 | unvalued: unmodelled chance on hit |  |
| 127 | Demonfork (12621) | 0.0 |  | 38.4 |  | 38.4 | 38.4 | 38.4 | 38.4 | 38.4 | 38.4 | 38.4 | unvalued: unmodelled chance on hit |  |
| 143 | Serenity (12781) | 0.0 |  | 33.3 |  | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | unvalued: unmodelled chance on hit |  |
| 146 | Keris of Zul'Serak (12582) | 0.0 | 2.2 | 29.6 |  | 31.9 | 31.9 | 31.9 | 31.9 | 31.9 | 31.9 | 31.9 | guide |  |
| 152 | Julie's Dagger (6660) | 0.0 |  | 30.5 |  | 30.5 | 30.5 | 30.5 | 30.5 | 30.5 | 30.5 | 30.5 | unvalued: unmodelled chance on hit |  |
| 176 | Enchanted Azsharite Felbane Dagger (10697) | 1.7 |  | 14.6 |  | 16.3 | 16.8 | 16.3 | 16.5 | 16.4 | 16.3 | 16.3 | unvalued: unmodelled use |  |

## offhand (65 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 372.3 |  |  |  | 372.3 | 363.5 | 372.3 | 316.4 | 276.2 | 327.5 | 378.6 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 375.3 |  |  |  | 375.3 | 365.6 | 375.3 | 326.0 | 271.5 | 316.3 | 361.6 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 352.2 |  |  |  | 352.2 | 358.0 | 352.2 | 309.5 | 254.7 | 283.6 | 321.3 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 340.4 |  |  |  | 340.4 | 331.9 | 340.4 | 297.8 | 244.6 | 271.3 | 309.1 | top, top shield, guide |  |
| 5 | Masterwork Shield of Blocking (10271, suffix 1678) | 235.1 |  |  |  | 235.1 | 242.4 | 235.1 | 193.7 | 178.0 | 249.6 | 332.6 | top, top shield |  |
| 5 | Masterwork Shield of the Defender (10271, suffix 990423) | 279.3 |  |  |  | 279.3 | 272.4 | 279.3 | 243.6 | 201.8 | 232.4 | 265.3 | top |  |
| 6 | Hyperion Shield of Blocking (10367, suffix 1678) | 235.1 |  |  |  | 235.1 | 242.4 | 235.1 | 193.7 | 178.0 | 249.6 | 332.6 | top, top shield |  |
| 6 | Hyperion Shield of the Defender (10367, suffix 990423) | 279.3 |  |  |  | 279.3 | 272.4 | 279.3 | 243.6 | 201.8 | 232.4 | 265.3 | top |  |
| 7 | Exalted Shield of Blocking (14982, suffix 1678) | 235.1 |  |  |  | 235.1 | 242.4 | 235.1 | 193.7 | 178.0 | 249.6 | 332.6 | top, top shield |  |
| 7 | Exalted Shield of the Defender (14982, suffix 990423) | 279.3 |  |  |  | 279.3 | 272.4 | 279.3 | 243.6 | 201.8 | 232.4 | 265.3 | top |  |
| 8 | Mercurial Guard of Blocking (10158, suffix 1678) | 231.5 |  |  |  | 231.5 | 238.9 | 231.5 | 190.5 | 175.3 | 246.5 | 329.0 | top, top shield |  |
| 9 | Draconian Deflector (12602) | 311.6 |  |  |  | 311.6 | 303.2 | 311.6 | 269.3 | 226.8 | 270.0 | 309.6 | top, top shield |  |
| 10 | Bloodfur Bulwark (280063) | 266.4 |  |  |  | 266.4 | 266.0 | 266.4 | 227.9 | 196.3 | 249.3 | 310.1 | top, top shield |  |
| 11 | Barrier Shield (18499) | 257.8 |  |  |  | 257.8 | 257.0 | 257.8 | 220.3 | 191.9 | 247.5 | 309.3 | top, top shield |  |
| 12 | The Immovable Object (19321) | 308.3 |  |  |  | 308.3 | 300.3 | 308.3 | 271.4 | 223.2 | 257.1 | 296.0 | top, top shield |  |
| 13 | Demon Guard of Blocking (10366, suffix 1675) | 230.8 |  |  |  | 230.8 | 235.0 | 230.8 | 193.0 | 172.8 | 231.1 | 299.2 | top |  |
| 14 | Darrowshire Strongguard (14002) | 298.1 |  |  |  | 298.1 | 290.0 | 298.1 | 259.0 | 216.0 | 249.7 | 285.4 | top, top shield |  |
| 15 | Heroic Guard of Blocking (15887, suffix 1675) | 227.3 |  |  |  | 227.3 | 231.6 | 227.3 | 190.0 | 170.4 | 228.5 | 296.5 | top |  |
| 16 | Antique Bulwark (281637) | 295.1 |  |  |  | 295.1 | 287.5 | 295.1 | 255.8 | 213.7 | 251.5 | 287.9 | top, top shield |  |
| 17 | Engraved Wall of Blocking (10363, suffix 1674) | 220.2 |  |  |  | 220.2 | 224.7 | 220.2 | 183.8 | 165.2 | 222.4 | 289.3 | top |  |
| 18 | Glorious Shield of Blocking (14973, suffix 1674) | 220.2 |  |  |  | 220.2 | 224.7 | 220.2 | 183.8 | 165.2 | 222.4 | 289.3 | top |  |
| 19 | Sacred Protector (16998) | 289.2 |  |  |  | 289.2 | 283.0 | 289.2 | 254.1 | 207.6 | 231.3 | 262.7 | top, top shield |  |
| 20 | Emerald Shield of Blocking (10365, suffix 1674) | 216.7 |  |  |  | 216.7 | 221.4 | 216.7 | 180.7 | 162.7 | 219.4 | 285.8 | top |  |
| 21 | Nimble Buckler (18303) | 227.4 |  |  |  | 227.4 | 225.9 | 227.4 | 187.8 | 167.8 | 219.6 | 285.3 | top |  |
| 22 | Husk of Nerub'enkan (13529) | 284.4 |  |  |  | 284.4 | 276.8 | 284.4 | 248.0 | 205.1 | 232.3 | 264.6 | top, top shield |  |
| 23 | Skullflame Shield (1168) | 281.3 | 2.1 |  |  | 283.4 | 275.9 | 283.4 | 250.7 | 203.7 | 230.4 | 261.4 | top, top shield, guide |  |
| 24 | Raptorscale Bulwark (280014) | 282.7 |  |  |  | 282.7 | 275.0 | 282.7 | 243.0 | 207.1 | 239.9 | 276.1 | top, top shield |  |
| 25 | Draconian Aegis of the Legion (22336) | 282.3 |  |  |  | 282.3 | 275.6 | 282.3 | 247.6 | 203.9 | 227.8 | 258.4 | top |  |
| 28 | Triumphant Shield of the Defender (15687, suffix 990423) | 279.3 |  |  |  | 279.3 | 272.4 | 279.3 | 243.6 | 201.8 | 232.4 | 265.3 | top |  |
| 28 | Triumphant Shield of the Monkey (15687, suffix 614) | 279.6 |  |  |  | 279.6 | 270.3 | 279.6 | 239.2 | 200.8 | 233.4 | 279.4 | top |  |
| 29 | Avalanchion's Stony Hide (18673) | 282.0 |  |  |  | 282.0 | 274.9 | 282.0 | 247.8 | 202.8 | 230.3 | 263.7 | top |  |
| 30 | Burrow Barricade (274418) | 281.4 |  |  |  | 281.4 | 274.5 | 281.4 | 246.6 | 201.0 | 223.7 | 254.0 | top |  |
| 31 | Argent Defender (13243) | 280.3 |  |  |  | 280.3 | 273.2 | 280.3 | 245.5 | 200.8 | 224.4 | 255.1 | top |  |
| 32 | Crest of Supremacy (10835) | 278.9 |  |  |  | 278.9 | 271.3 | 278.9 | 239.9 | 202.8 | 239.0 | 280.2 | top |  |
| 33 | Observer's Shield (18485) | 272.3 |  |  |  | 272.3 | 279.6 | 272.3 | 239.2 | 196.5 | 218.9 | 248.5 | top, top shield |  |
| 34 | Rattlecage Buckler (14528) | 279.5 |  |  |  | 279.5 | 273.8 | 279.5 | 247.6 | 201.6 | 226.8 | 257.3 | top |  |
| 35 | Intricately Runed Shield (18696) | 278.6 |  |  |  | 278.6 | 271.4 | 278.6 | 245.3 | 202.7 | 234.1 | 269.5 | top |  |
| 37 | A Bigger Shield (260210) | 274.3 |  |  |  | 274.3 | 265.7 | 274.3 | 235.1 | 198.3 | 233.5 | 275.2 | top |  |
| 92 | High Councillor's Scepter of Agility (15941, suffix 358) | 25.0 |  |  |  | 25.0 | 21.1 | 25.0 | 13.4 | 18.5 | 33.0 | 57.5 | top held |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 36.1 |  |  |  | 36.1 | 33.4 | 36.1 | 26.1 | 25.2 | 36.0 | 54.8 | top held |  |
| 93 | Master's Rod of Agility (15942, suffix 358) | 25.0 |  |  |  | 25.0 | 21.1 | 25.0 | 13.4 | 18.5 | 33.0 | 57.5 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 36.1 |  |  |  | 36.1 | 33.4 | 36.1 | 26.1 | 25.2 | 36.0 | 54.8 | top held |  |
| 94 | Eternal Rod of Agility (15989, suffix 358) | 25.0 |  |  |  | 25.0 | 21.1 | 25.0 | 13.4 | 18.5 | 33.0 | 57.5 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 36.1 |  |  |  | 36.1 | 33.4 | 36.1 | 26.1 | 25.2 | 36.0 | 54.8 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 23.5 |  |  |  | 23.5 | 19.8 | 23.5 | 12.6 | 17.3 | 30.9 | 53.9 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 32.8 |  |  |  | 32.8 | 30.4 | 32.8 | 23.8 | 22.9 | 32.7 | 49.8 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 23.5 |  |  |  | 23.5 | 19.8 | 23.5 | 12.6 | 17.3 | 30.9 | 53.9 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 32.8 |  |  |  | 32.8 | 30.4 | 32.8 | 23.8 | 22.9 | 32.7 | 49.8 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 23.5 |  |  |  | 23.5 | 19.8 | 23.5 | 12.6 | 17.3 | 30.9 | 53.9 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 32.8 |  |  |  | 32.8 | 30.4 | 32.8 | 23.8 | 22.9 | 32.7 | 49.8 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 23.5 |  |  |  | 23.5 | 19.8 | 23.5 | 12.6 | 17.3 | 30.9 | 53.9 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 32.8 |  |  |  | 32.8 | 30.4 | 32.8 | 23.8 | 22.9 | 32.7 | 49.8 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 21.9 |  |  |  | 21.9 | 18.5 | 21.9 | 11.7 | 16.2 | 28.8 | 50.3 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 21.9 |  |  |  | 21.9 | 18.5 | 21.9 | 11.7 | 16.2 | 28.8 | 50.3 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 21.9 |  |  |  | 21.9 | 18.5 | 21.9 | 11.7 | 16.2 | 28.8 | 50.3 | top held |  |
| 102 | Arachnidian Branch of the Monkey (15985, suffix 608) | 29.5 |  |  |  | 29.5 | 27.3 | 29.5 | 21.4 | 20.6 | 29.5 | 44.8 | top held |  |
| 103 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 29.5 |  |  |  | 29.5 | 27.3 | 29.5 | 21.4 | 20.6 | 29.5 | 44.8 | top held |  |
| 105 | Tome of Knowledge (13385) | 29.6 |  |  |  | 29.6 | 28.8 | 29.6 | 22.8 | 22.0 | 29.7 | 43.4 | top held |  |
| 110 | Tome of the Darkspear Prophecy (272087) | 32.8 |  |  |  | 32.8 | 33.7 | 32.8 | 29.9 | 23.0 | 24.2 | 27.1 | top held |  |
| 111 | Despair's End (278405) | 32.0 |  |  |  | 32.0 | 33.6 | 32.0 | 29.7 | 23.6 | 24.5 | 27.0 | top held |  |
| 112 | Brightly Glowing Stone (18523) | 27.3 |  |  |  | 27.3 | 27.7 | 27.3 | 24.7 | 19.1 | 20.3 | 22.6 | top held |  |
| 113 | Tome of the Darkspear Prophecy (272088) | 26.6 |  |  |  | 26.6 | 27.4 | 26.6 | 24.3 | 18.6 | 19.6 | 21.9 | top held |  |
| 122 | Furbolg Medicine Pouch (16768) | 17.2 |  |  |  | 17.2 | 17.2 | 17.2 | 15.4 | 11.4 | 12.2 | 13.8 | unvalued: unmodelled use |  |
| 153 | Testament of Hope (13315) | 1.3 |  |  |  | 1.3 | 2.1 | 1.3 | 2.1 | 2.1 | 1.8 | 2.1 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -24.4 |  |  |  | -24.4 | -18.4 | -24.4 | -10.7 | -15.5 | -30.4 | -52.6 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of the Maelstrom (272432) | 0.0 | -3.0 |  |  | -3.0 | -3.0 | -3.0 | -3.0 | -3.0 | -3.0 | -3.0 | top |  |

