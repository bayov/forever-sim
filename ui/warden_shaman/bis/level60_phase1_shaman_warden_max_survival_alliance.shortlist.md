# Shortlist: shaman_warden_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2d61a4dfa199e6f41609`, in 11m58s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.5% (above 8% hit), Defense 374.0 (below 440 Defense), miss+dodge+parry+block 64.2% (below uncrushable).

Final set: hit 10.5% (above 8% hit), Defense 388.0 (below 440 Defense), miss+dodge+parry+block 63.0% (below uncrushable).

Weights per point (the six largest):

- current: Parry 17.7489, Dodge 17.0590, MeleeHaste 10.1866, Expertise 8.3389, Crit 7.9634, Block 7.4372
- below 8% hit: Hit 18.6585, Parry 16.7145, Dodge 15.8998, Expertise 7.3190, Crit 6.9758, Block 6.4570
- above 8% hit: Parry 18.2089, Dodge 17.0191, Expertise 11.0400, MeleeHaste 10.6782, Crit 7.9355, Block 7.4372
- below 440 Defense: Parry 12.3183, Dodge 11.8393, Expertise 9.6235, Crit 6.6974, Hit 6.1691, MeleeHaste 5.1224
- above 440 Defense: Parry 18.1892, Dodge 17.2923, Expertise 9.9603, Crit 8.7256, MeleeHaste 6.4196, Hit 6.2474
- below uncrushable: Parry 21.4742, Dodge 21.1718, Crit 8.2218, Hit 6.7985, Block 6.6731, MeleeHaste 5.8030
- above uncrushable: Parry 17.2100, Dodge 16.9633, Expertise 11.7843, Crit 9.1347, MeleeHaste 7.5394, Hit 6.8019

## head (36 of 1923 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 116.3 |  |  |  | 116.3 | 132.1 | 113.0 | 83.4 | 106.3 | 92.4 | 97.7 | top, current |  |
| 2 | Mask of Festering Madness (278237) | 91.0 |  |  |  | 91.0 | 105.2 | 88.3 | 64.0 | 80.2 | 71.8 | 76.6 | top |  |
| 3 | Howling Peak Helm (279515) | 101.3 |  |  |  | 101.3 | 101.7 | 100.2 | 72.8 | 93.2 | 78.3 | 84.0 | top |  |
| 4 | Mask of the Dreadmother (278936) | 95.9 |  |  |  | 95.9 | 100.4 | 95.7 | 66.7 | 94.5 | 81.8 | 80.2 | top |  |
| 5 | Helm of Narv (2245) | 95.9 |  |  |  | 95.9 | 99.0 | 95.6 | 69.9 | 89.7 | 69.7 | 78.0 | top, guide |  |
| 6 | Spiritcaller Headdress (280963) | 80.1 |  |  | 2.4 | 82.5 | 98.8 | 80.2 | 70.2 | 81.3 | 63.6 | 73.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Outlaw's Collar (279253) | 96.7 |  |  |  | 96.7 | 96.2 | 96.2 | 69.4 | 89.0 | 74.0 | 81.2 | top |  |
| 8 | Roostkeeper's Visage (278273) | 89.7 |  |  |  | 89.7 | 96.0 | 92.6 | 69.8 | 94.5 | 75.3 | 80.5 | top |  |
| 9 | Thaloruun, Crown of the Wild King (278488) | 93.6 |  |  |  | 93.6 | 91.5 | 95.7 | 71.2 | 90.2 | 75.8 | 86.3 | top |  |
| 10 | Helm of the Murkwatch (278417) | 75.4 |  |  |  | 75.4 | 94.9 | 73.3 | 65.5 | 76.9 | 57.9 | 66.8 | top |  |
| 11 | Starsong Circlet (278457) | 69.3 |  |  |  | 69.3 | 93.8 | 65.8 | 60.2 | 66.5 | 55.6 | 63.0 | top |  |
| 12 | Beaststalker's Cap (16677) | 85.3 |  |  | 4.4 | 89.8 | 91.0 | 89.0 | 66.3 | 83.9 | 68.8 | 74.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Dinofrill Casque (280019) | 88.8 |  |  |  | 88.8 | 90.1 | 88.4 | 64.7 | 84.3 | 67.1 | 74.8 | top, guide |  |
| 14 | Spiritcaller Crown (280957) | 79.8 |  |  | 3.7 | 83.5 | 87.9 | 85.8 | 73.8 | 86.3 | 63.5 | 77.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Helmet of Ten Storms (16947) | 82.3 |  |  |  | 82.3 | 87.2 | 82.4 | 70.9 | 83.0 | 60.5 | 74.8 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mask of the Unforgiven (13404) | 59.0 |  |  |  | 59.0 | 86.5 | 56.0 | 46.9 | 62.3 | 54.9 | 55.4 | top |  |
| 17 | Savage Gladiator Helm (11729) | 75.5 |  |  | 4.7 | 80.2 | 83.3 | 80.0 | 60.6 | 76.3 | 59.0 | 66.3 | top, guide |  |
| 18 | Warbear Helm (252485) | 80.5 |  |  |  | 80.5 | 83.1 | 80.5 | 59.5 | 74.2 | 58.4 | 65.2 | top |  |
| 19 | Backwood Helm (18421) | 82.5 |  |  |  | 82.5 | 82.3 | 81.7 | 60.1 | 78.8 | 65.3 | 70.9 | top, guide |  |
| 20 | Black Dragonscale Helm (252605) | 80.8 |  |  |  | 80.8 | 79.1 | 79.6 | 61.2 | 77.0 | 68.8 | 72.3 | top |  |
| 22 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 76.2 |  |  |  | 76.2 | 77.4 | 75.5 | 53.4 | 70.5 | 56.5 | 61.9 | top |  |
| 23 | Phantomspeaker Mask (278450) | 73.2 |  |  |  | 73.2 | 76.8 | 73.0 | 63.1 | 76.3 | 56.4 | 65.8 | top |  |
| 24 | Face of The Five Thunders (227021) | 68.9 |  |  | 4.4 | 73.2 | 76.3 | 73.0 | 62.9 | 75.7 | 58.6 | 67.0 | top |  |
| 26 | Shadowcraft Cap (16707) | 70.4 |  |  | 4.4 | 74.8 | 74.8 | 74.0 | 53.0 | 67.8 | 57.4 | 61.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Shapeshifter's Helm (270117) | 72.1 |  |  |  | 72.1 | 73.0 | 71.4 | 48.4 | 68.7 | 63.6 | 60.6 | top |  |
| 31 | Spiritcaller Helmet (280951) | 67.3 |  |  | 1.2 | 68.5 | 72.5 | 67.7 | 56.9 | 70.3 | 50.5 | 59.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 32 | Coif of The Five Thunders (227002) | 66.0 |  |  | 4.4 | 70.3 | 72.3 | 69.7 | 61.5 | 71.5 | 57.3 | 65.5 | top |  |
| 36 | Crown of The Five Thunders (227013) | 63.0 |  |  | 4.4 | 67.3 | 70.2 | 67.1 | 58.4 | 70.3 | 53.0 | 61.2 | set partner |  |
| 53 | Coif of Elements (16667) | 53.6 |  |  | 4.6 | 58.2 | 61.8 | 58.0 | 51.6 | 60.5 | 45.5 | 52.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Defias Enforcer's Mask (287019) | 46.8 |  |  |  | 46.8 | 49.0 | 49.8 | 40.9 | 47.9 | 31.9 | 43.3 | unvalued: set not in the sim |  |
| 107 | Wildheart Cowl (16720) | 34.9 |  |  | 6.0 | 40.8 | 42.8 | 40.5 | 37.1 | 42.1 | 32.8 | 36.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Mask (16698) | 36.5 |  |  | 4.6 | 41.1 | 42.8 | 40.9 | 37.7 | 40.7 | 32.5 | 36.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Crown (16693) | 33.0 |  |  | 4.6 | 37.6 | 39.1 | 37.5 | 34.7 | 37.5 | 29.8 | 33.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Magister's Crown (16686) | 31.6 |  |  | 4.6 | 36.2 | 37.4 | 36.0 | 34.4 | 35.6 | 29.9 | 33.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Twilight Cultist Cowl (20408) | 5.0 |  |  |  | 5.0 | 5.6 | 5.0 | 4.0 | 5.7 | 3.6 | 4.4 | unvalued: set not in the sim |  |
| 182 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 43.0 |  |  |  | 43.0 | 61.9 | 40.1 | 31.3 | 37.5 | 35.8 | 36.7 | top |  |
| 2 | Oath of Elune (278538) | 51.5 |  |  |  | 51.5 | 53.3 | 51.8 | 37.2 | 52.2 | 50.2 | 45.5 | top, current |  |
| 3 | Locket of Forbidden Love (279498) | 48.8 |  |  |  | 48.8 | 45.5 | 51.1 | 38.4 | 47.0 | 39.5 | 47.8 | top |  |
| 4 | Skywarden Pendant (278298) | 38.6 |  |  |  | 38.6 | 49.0 | 36.5 | 26.9 | 33.8 | 33.4 | 33.8 | top |  |
| 5 | Horn of Ve'han (275736) | 30.4 |  |  |  | 30.4 | 48.6 | 28.6 | 23.4 | 31.6 | 29.4 | 27.5 | top |  |
| 6 | Talisman of Evasion (13177) | 42.0 |  |  |  | 42.0 | 41.0 | 41.5 | 25.4 | 42.0 | 47.9 | 38.4 | top, guide |  |
| 7 | Onyxia Tooth Pendant (18404) | 35.4 |  |  |  | 35.4 | 46.4 | 33.6 | 26.9 | 32.8 | 30.8 | 32.5 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 46.0 |  |  |  | 46.0 | 44.0 | 45.3 | 29.3 | 38.4 | 36.8 | 36.9 | top, guide |  |
| 9 | Great Bear's Mark (278323) | 41.5 |  |  |  | 41.5 | 43.4 | 44.5 | 34.0 | 43.9 | 34.5 | 39.7 | top |  |
| 10 | Gorget of Remorse (278475) | 34.3 |  |  |  | 34.3 | 41.0 | 36.9 | 31.8 | 34.8 | 25.2 | 34.5 | top |  |
| 11 | Evil Eye Pendant (18381) | 38.2 |  |  |  | 38.2 | 37.5 | 37.5 | 20.9 | 35.9 | 39.0 | 32.2 | top, guide |  |
| 12 | Sentinel's Medallion (19538) | 36.5 |  |  |  | 36.5 | 35.0 | 36.0 | 23.1 | 30.2 | 28.2 | 28.8 | top |  |
| 13 | Star of Mystaria (12103) | 19.6 |  |  |  | 19.6 | 36.1 | 17.5 | 18.1 | 19.1 | 16.8 | 18.2 | top |  |
| 14 | Verek's Collar (11755) | 33.5 |  |  |  | 33.5 | 33.7 | 33.5 | 23.6 | 34.4 | 36.1 | 30.9 | top, guide |  |
| 15 | Everstaring Abomination Eye (284097) | 22.5 |  |  |  | 22.5 | 36.0 | 21.1 | 19.2 | 21.4 | 16.8 | 19.3 | top |  |
| 16 | Whisperchain Amulet (278453) | 33.2 |  |  |  | 33.2 | 34.1 | 33.5 | 28.2 | 30.1 | 23.6 | 31.3 | top |  |
| 17 | Prismatic Pendant of Eluding (12048, suffix 1772) | 31.6 |  |  |  | 31.6 | 29.0 | 31.1 | 19.8 | 28.6 | 33.6 | 28.6 | top |  |
| 18 | Pendant of Celerity (22340) | 22.4 |  |  |  | 22.4 | 33.2 | 20.4 | 15.0 | 18.9 | 20.6 | 19.6 | top |  |
| 19 | Nacreous Shell Necklace (22403) | 20.2 |  |  |  | 20.2 | 33.0 | 18.6 | 18.9 | 19.4 | 17.5 | 18.9 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 32.8 |  |  |  | 32.8 | 33.0 | 32.6 | 23.2 | 28.7 | 24.4 | 26.2 | top |  |
| 21 | Jungle Necklace of Eluding (12046, suffix 1769) | 30.0 |  |  |  | 30.0 | 27.6 | 29.6 | 18.9 | 27.4 | 32.2 | 27.2 | top |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 28.6 |  |  |  | 28.6 | 31.5 | 28.6 | 17.9 | 32.1 | 31.4 | 25.1 | top |  |
| 23 | Shockseed Amulet (278546) | 31.6 |  |  |  | 31.6 | 31.2 | 31.2 | 26.1 | 29.8 | 25.2 | 29.2 | top |  |
| 25 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 28.4 |  |  |  | 28.4 | 26.1 | 28.0 | 18.0 | 26.1 | 30.9 | 25.9 | top |  |
| 26 | Swamp Pendant of Eluding (12045, suffix 1768) | 28.4 |  |  |  | 28.4 | 26.1 | 28.0 | 18.0 | 26.1 | 30.9 | 25.9 | top |  |
| 28 | Arctic Pendant of Eluding (12044, suffix 1764) | 26.8 |  |  |  | 26.8 | 24.6 | 26.4 | 17.1 | 24.9 | 29.4 | 24.7 | top |  |
| 29 | Sentinel's Medallion (19539) | 29.2 |  |  |  | 29.2 | 28.1 | 28.8 | 18.5 | 24.1 | 22.6 | 23.0 | top |  |
| 30 | Eskhandar's Collar (18205) | 25.6 |  |  | 2.5 | 28.2 | 28.5 | 28.4 | 23.8 | 27.9 | 22.8 | 25.9 | top |  |
| 32 | Granite Necklace of Eluding (12036, suffix 1760) | 25.1 |  |  |  | 25.1 | 23.2 | 24.9 | 16.2 | 23.6 | 28.1 | 23.4 | top |  |
| 34 | Obsidian Pendant of Eluding (12035, suffix 1760) | 25.1 |  |  |  | 25.1 | 23.2 | 24.9 | 16.2 | 23.6 | 28.1 | 23.4 | top |  |
| 41 | Riptide Pendant (278933) | 25.2 |  |  |  | 25.2 | 25.5 | 25.4 | 21.1 | 25.3 | 20.9 | 23.6 | top |  |
| 42 | Umbrinoth's Heart (278913) | 23.1 |  |  |  | 23.1 | 23.9 | 22.9 | 20.8 | 22.3 | 17.5 | 19.9 | top |  |
| 44 | Lady Maye's Pendant (14558) | 22.1 |  |  |  | 22.1 | 22.7 | 21.9 | 20.7 | 20.8 | 17.4 | 19.5 | top |  |
| 73 | Lei of Lilies (1315) | 12.9 |  |  |  | 12.9 | 13.7 | 12.8 | 10.4 | 12.6 | 8.1 | 9.9 | unvalued: unmodelled use |  |

## shoulder (37 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 88.0 |  |  |  | 88.0 | 102.9 | 85.6 | 66.0 | 83.1 | 69.5 | 75.0 | top |  |
| 2 | Theramore Epaulets (271956) | 91.2 |  |  |  | 91.2 | 89.8 | 90.1 | 62.4 | 84.4 | 72.5 | 77.1 | top | yes |
| 3 | Highlander's Chain Pauldrons (20055) | 85.3 |  |  | 3.1 | 88.4 | 89.5 | 87.7 | 65.5 | 82.6 | 68.2 | 73.9 | top |  |
| 4 | Mantle of the Greatstag (278212) | 84.2 |  |  |  | 84.2 | 88.8 | 84.1 | 57.9 | 84.4 | 73.8 | 70.8 | top |  |
| 5 | Skullforged Pauldrons (278925) | 83.5 |  |  |  | 83.5 | 84.0 | 82.6 | 60.5 | 78.0 | 65.4 | 70.0 | top |  |
| 6 | Pauldrons of the Hollow God (278431) | 60.4 |  |  |  | 60.4 | 82.4 | 57.8 | 54.0 | 62.5 | 49.4 | 55.7 | top |  |
| 7 | Spaulders of Lost Paths (278421) | 67.4 |  |  |  | 67.4 | 79.7 | 65.3 | 47.9 | 60.7 | 53.0 | 56.1 | top |  |
| 8 | Highlander's Leather Shoulders (20059) | 74.5 |  |  | 3.1 | 77.6 | 78.9 | 77.1 | 56.0 | 72.4 | 59.5 | 64.3 | top |  |
| 9 | Theramore Pauldrons (271955) | 78.1 |  |  |  | 78.1 | 75.2 | 77.0 | 51.9 | 69.7 | 63.0 | 65.6 | top |  |
| 10 | Highlander's Mail Pauldrons (20056) | 73.3 |  |  | 1.9 | 75.3 | 77.6 | 74.5 | 57.8 | 73.1 | 57.4 | 64.0 | top |  |
| 11 | Spiritcaller Spaulders (280956) | 70.2 |  |  | 3.7 | 73.8 | 77.2 | 76.9 | 66.2 | 77.3 | 55.9 | 70.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Twin Fang Mantle (278660) | 67.2 |  |  |  | 67.2 | 74.3 | 66.0 | 50.7 | 62.5 | 53.2 | 57.0 | top |  |
| 13 | Highlander's Lizardhide Shoulders (20060) | 69.0 |  |  | 1.9 | 71.0 | 73.2 | 70.7 | 54.4 | 67.8 | 54.2 | 59.8 | top |  |
| 14 | Pauldrons of The Five Thunders (227003) | 52.0 |  |  | 4.4 | 56.4 | 72.0 | 54.6 | 50.0 | 58.1 | 45.6 | 51.5 | top |  |
| 15 | Spiritcaller Mantle (280962) | 66.2 |  |  | 2.4 | 68.5 | 71.7 | 68.4 | 58.9 | 70.7 | 53.5 | 62.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Shoulders (277117) | 49.4 |  |  | 4.7 | 54.0 | 70.3 | 52.8 | 45.9 | 55.2 | 41.4 | 47.6 | top |  |
| 17 | Stratholme Militia Shoulderguard (18742) | 69.9 |  |  |  | 69.9 | 69.6 | 69.0 | 47.9 | 64.0 | 54.5 | 57.6 | top |  |
| 18 | Beaststalker's Mantle (16679) | 62.6 |  |  | 4.4 | 67.0 | 69.0 | 66.6 | 51.0 | 64.4 | 50.4 | 56.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Bone Golem Shoulders (18686) | 67.8 |  |  |  | 67.8 | 68.0 | 67.0 | 48.1 | 63.0 | 53.0 | 56.5 | top, guide |  |
| 20 | Spiritcaller Spaulders (273934) | 57.6 |  |  | 3.7 | 61.4 | 65.7 | 61.5 | 52.5 | 62.4 | 46.2 | 53.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Gravesilk Mantle (278942) | 61.7 |  |  |  | 61.7 | 65.7 | 61.1 | 50.9 | 62.7 | 44.5 | 52.9 | top |  |
| 22 | Golem Fitted Pauldrons (22212) | 63.9 |  |  |  | 63.9 | 65.6 | 63.5 | 46.8 | 60.1 | 47.2 | 52.5 | top |  |
| 23 | Demondash Spaulders (18320) | 63.0 |  |  |  | 63.0 | 64.5 | 62.6 | 45.1 | 59.5 | 47.4 | 52.0 | top |  |
| 25 | Shadowcraft Spaulders (16708) | 58.0 |  |  | 4.4 | 62.4 | 63.3 | 61.2 | 42.0 | 55.0 | 50.2 | 51.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Spiritcaller Epaulets (280944) | 57.7 |  |  | 1.2 | 58.9 | 63.0 | 58.8 | 50.5 | 61.0 | 43.5 | 51.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Spiritcaller Mantle (276540) | 57.9 |  |  | 2.4 | 60.2 | 62.9 | 60.2 | 51.5 | 62.1 | 47.1 | 54.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Spaulders of The Five Thunders (227019) | 53.6 |  |  | 4.4 | 58.0 | 60.6 | 60.8 | 52.6 | 61.6 | 44.0 | 55.9 | top |  |
| 47 | Pauldrons of Elements (16669) | 47.9 |  |  | 4.6 | 52.4 | 55.8 | 52.2 | 44.8 | 53.1 | 39.2 | 45.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (273938) | 50.1 |  |  | 1.2 | 51.4 | 55.0 | 51.2 | 44.0 | 53.0 | 37.9 | 44.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 52 | Mantle of The Five Thunders (227011) | 45.0 |  |  | 4.4 | 49.4 | 52.8 | 49.2 | 42.8 | 51.5 | 37.2 | 43.4 | set partner |  |
| 57 | Stormshroud Shoulders (15058) | 49.8 |  |  | 0.2 | 50.0 | 50.1 | 50.1 | 38.7 | 51.1 | 46.0 | 46.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 93 | Wildheart Spaulders (16718) | 30.2 |  |  | 6.0 | 36.1 | 37.8 | 36.0 | 33.0 | 36.7 | 29.0 | 32.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Mantle (16701) | 30.6 |  |  | 4.6 | 35.2 | 36.8 | 35.2 | 31.7 | 34.3 | 27.2 | 30.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Defias Enforcer's Shoulderpads (276741) | 32.8 |  |  |  | 32.8 | 34.8 | 33.0 | 26.9 | 33.2 | 24.2 | 28.6 | unvalued: set not in the sim |  |
| 127 | Magister's Mantle (16689) | 22.4 |  |  | 4.6 | 27.1 | 27.9 | 26.9 | 25.9 | 26.9 | 22.8 | 25.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Mantle (16695) | 19.1 |  |  | 4.6 | 23.8 | 24.4 | 23.5 | 22.9 | 24.2 | 20.2 | 22.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 4.6 |  |  |  | 4.6 | 5.2 | 4.6 | 3.8 | 5.2 | 3.4 | 4.0 | unvalued: set not in the sim |  |

## back (29 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 53.5 |  |  |  | 53.5 | 68.1 | 50.9 | 37.0 | 46.6 | 44.1 | 45.0 | top |  |
| 2 | Regent's Veil (278550) | 46.2 |  |  |  | 46.2 | 62.1 | 45.0 | 36.5 | 46.5 | 38.2 | 39.8 | top |  |
| 3 | Shifting Cloak (18511) | 58.2 |  |  |  | 58.2 | 55.5 | 57.5 | 37.8 | 52.1 | 53.5 | 49.8 | top, guide |  |
| 4 | Cloak of the Unerring (278412) | 41.4 |  |  |  | 41.4 | 54.5 | 39.7 | 31.9 | 38.5 | 33.5 | 35.6 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 46.9 |  |  |  | 46.9 | 48.5 | 51.4 | 39.0 | 52.2 | 41.1 | 48.0 | top, current |  |
| 6 | Stalwart Cloak (272415) | 33.5 |  |  |  | 33.5 | 48.3 | 32.1 | 28.1 | 33.4 | 24.6 | 28.9 | top |  |
| 7 | Eskhandar's Pelt (18204) | 32.6 |  |  | 2.5 | 35.2 | 48.1 | 33.8 | 30.4 | 35.5 | 30.1 | 33.5 | top |  |
| 8 | Astral Veil (278539) | 32.0 |  |  |  | 32.0 | 46.8 | 30.2 | 29.4 | 31.4 | 27.0 | 29.7 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 43.6 |  |  |  | 43.6 | 43.6 | 43.3 | 32.2 | 39.1 | 34.2 | 36.2 | top |  |
| 10 | Decayer's Drape (278270) | 30.5 |  |  |  | 30.5 | 43.1 | 28.2 | 25.8 | 27.9 | 25.1 | 28.4 | top |  |
| 11 | Phantom Commander Cloak (278259) | 42.6 |  |  |  | 42.6 | 39.5 | 41.6 | 24.9 | 35.1 | 36.0 | 34.5 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 39.6 |  |  |  | 39.6 | 40.6 | 39.5 | 28.8 | 36.5 | 29.1 | 32.2 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 40.5 |  |  |  | 40.5 | 39.2 | 39.9 | 25.9 | 34.4 | 31.4 | 32.2 | top |  |
| 14 | Redoubt Cloak (18495) | 36.0 |  |  |  | 36.0 | 39.4 | 36.1 | 25.3 | 38.0 | 32.2 | 30.2 | top, guide |  |
| 15 | Howler's Furs (272414) | 23.5 |  |  |  | 23.5 | 37.3 | 22.1 | 20.4 | 23.3 | 19.1 | 21.2 | top |  |
| 16 | Predator's Shroud (287044) | 36.6 |  |  |  | 36.6 | 37.0 | 36.5 | 25.9 | 32.5 | 26.9 | 29.2 | top |  |
| 17 | The Emperor's New Cape (11930) | 36.0 |  |  |  | 36.0 | 36.6 | 35.9 | 25.6 | 32.0 | 25.6 | 28.4 | top, guide |  |
| 18 | Pale Moon Cloak (18734) | 29.4 |  |  |  | 29.4 | 35.6 | 29.3 | 24.9 | 26.3 | 19.1 | 26.2 | top |  |
| 19 | Cloak of Wild Majesty (280205) | 34.8 |  |  |  | 34.8 | 31.3 | 35.2 | 27.1 | 32.0 | 24.9 | 30.1 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 26.8 |  |  |  | 26.8 | 35.0 | 26.2 | 22.1 | 26.5 | 18.8 | 22.5 | top |  |
| 21 | Blisterbane Wrap (12552) | 35.0 |  |  |  | 35.0 | 33.8 | 34.5 | 22.3 | 28.3 | 26.9 | 29.1 | top |  |
| 22 | Bloodmoon Cloak (12967) | 31.0 |  |  |  | 31.0 | 33.9 | 31.2 | 23.4 | 31.1 | 23.8 | 25.9 | top |  |
| 23 | Drape of the Black Thorn (278215) | 32.9 |  |  |  | 32.9 | 33.9 | 33.1 | 27.1 | 32.9 | 25.4 | 29.6 | top |  |
| 24 | Chromatic Cloak (18509) | 32.0 |  |  |  | 32.0 | 33.4 | 32.3 | 26.8 | 29.2 | 21.9 | 30.4 | top |  |
| 25 | Fel Cape (279269) | 31.6 |  |  |  | 31.6 | 32.5 | 31.8 | 25.6 | 31.2 | 23.2 | 27.8 | top |  |
| 26 | Master's Cloak of the Monkey (10249, suffix 611) | 31.6 |  |  |  | 31.6 | 31.2 | 31.2 | 21.2 | 27.4 | 23.6 | 25.1 | top |  |
| 29 | Cloak of Warding (18413) | 27.0 |  |  |  | 27.0 | 30.1 | 27.0 | 19.2 | 31.4 | 25.4 | 24.2 | top |  |
| 31 | Cape of the Black Baron (13340) | 30.5 |  |  |  | 30.5 | 28.7 | 29.9 | 18.6 | 25.8 | 25.9 | 25.1 | top |  |
| 37 | Sapphiron Drape (17078) | 28.6 |  |  |  | 28.6 | 29.4 | 28.4 | 25.7 | 28.6 | 23.6 | 27.4 | top |  |

## chest (37 of 2521 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 123.2 |  |  |  | 123.2 | 123.3 | 122.2 | 90.5 | 117.2 | 97.3 | 106.1 | top, current |  |
| 2 | Tunic of the Restless (278449) | 106.2 |  |  |  | 106.2 | 121.8 | 103.2 | 74.5 | 92.8 | 81.6 | 89.4 | top |  |
| 3 | Wildfang Chainmail (278544) | 105.5 |  |  |  | 105.5 | 119.4 | 103.0 | 79.1 | 100.0 | 83.2 | 89.9 | top |  |
| 4 | Scarletfang Vest (278935) | 99.5 |  |  |  | 99.5 | 118.9 | 97.6 | 69.7 | 89.8 | 84.2 | 89.8 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 97.8 |  |  |  | 97.8 | 109.5 | 95.3 | 68.2 | 87.8 | 78.0 | 81.3 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 104.2 |  |  |  | 104.2 | 107.2 | 103.5 | 80.2 | 104.7 | 81.5 | 91.0 | top |  |
| 7 | Furbolg Rib Protector (280084) | 87.0 |  |  |  | 87.0 | 106.8 | 84.0 | 63.4 | 82.0 | 68.5 | 73.8 | top, guide |  |
| 8 | Ritualforged Breastplate (280210) | 86.3 |  |  |  | 86.3 | 104.8 | 84.8 | 74.5 | 89.2 | 67.2 | 77.0 | top |  |
| 9 | Dreambound Husk (278429) | 97.7 |  |  |  | 97.7 | 102.8 | 97.5 | 68.0 | 98.9 | 87.3 | 83.5 | top |  |
| 10 | Blightbark Hauberk (278251) | 75.7 |  |  |  | 75.7 | 100.2 | 72.8 | 66.2 | 78.9 | 60.0 | 68.5 | top |  |
| 11 | Vest of the Lightless Sky (278509) | 88.2 |  |  |  | 88.2 | 99.8 | 86.1 | 65.8 | 83.9 | 73.5 | 78.5 | top |  |
| 12 | Savage Gladiator Chain (11726) | 90.8 |  |  | 4.7 | 95.4 | 97.0 | 95.0 | 72.8 | 93.9 | 75.9 | 84.0 | top, guide |  |
| 13 | Spiritcaller Armor (280955) | 88.1 |  |  | 3.7 | 91.8 | 96.9 | 91.9 | 78.9 | 95.2 | 72.3 | 83.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Dawn Armor (252483) | 88.9 |  |  |  | 88.9 | 96.1 | 85.7 | 57.5 | 78.5 | 76.8 | 76.7 | top |  |
| 15 | Beaststalker's Tunic (16674) | 90.2 |  |  | 4.4 | 94.6 | 96.1 | 93.8 | 70.2 | 89.8 | 73.8 | 79.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Spiritcaller Embrace (280961) | 85.7 |  |  | 2.4 | 88.0 | 92.5 | 87.8 | 75.4 | 91.2 | 68.0 | 79.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Ogre Forged Hauberk (18530) | 90.5 |  |  |  | 90.5 | 90.9 | 89.8 | 66.0 | 86.8 | 71.8 | 78.0 | top, guide |  |
| 18 | Shadowcraft Tunic (16721) | 77.5 |  |  | 4.4 | 81.8 | 90.3 | 79.5 | 56.9 | 73.8 | 66.0 | 68.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Chain of the Dark Elder (278314) | 84.8 |  |  |  | 84.8 | 85.8 | 83.7 | 64.5 | 82.8 | 71.0 | 74.8 | top |  |
| 20 | Scales of the Devourer (282027) | 82.5 |  |  |  | 82.5 | 85.3 | 82.0 | 62.0 | 79.9 | 63.0 | 69.7 | top |  |
| 21 | Royal Decorated Armor (11820) | 81.3 |  |  |  | 81.3 | 85.1 | 81.2 | 60.7 | 78.2 | 58.6 | 66.8 | top |  |
| 22 | Spiritcaller Breastplate (280950) | 78.1 |  |  | 1.2 | 79.3 | 85.0 | 79.1 | 67.8 | 82.1 | 58.3 | 68.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 23 | Chain of The Five Thunders (227024) | 75.3 |  |  | 4.4 | 79.7 | 83.7 | 79.7 | 69.0 | 82.9 | 63.6 | 72.8 | top |  |
| 24 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 81.7 |  |  |  | 81.7 | 83.5 | 81.0 | 57.8 | 76.7 | 60.5 | 66.8 | top |  |
| 28 | Breastplate of the Drowned Moon (278931) | 76.8 |  |  |  | 76.8 | 79.8 | 76.4 | 66.7 | 81.0 | 62.1 | 71.6 | top |  |
| 29 | Bloodmail Hauberk (14611) | 73.7 |  |  | 3.0 | 76.6 | 79.5 | 76.2 | 61.1 | 79.0 | 65.5 | 68.8 | top |  |
| 35 | Tunic of The Five Thunders (227016) | 68.7 |  |  | 4.4 | 73.1 | 76.7 | 72.9 | 63.0 | 76.8 | 57.2 | 66.3 | set partner |  |
| 37 | Vest of The Five Thunders (227004) | 67.8 |  |  | 4.4 | 72.2 | 75.7 | 71.2 | 62.2 | 72.8 | 55.6 | 64.6 | set partner |  |
| 46 | Vest of Elements (16666) | 61.2 |  |  | 4.6 | 65.8 | 69.6 | 65.3 | 57.4 | 67.2 | 51.1 | 59.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Defias Enforcer's Chest (287020) | 65.6 |  |  |  | 65.6 | 64.8 | 64.8 | 44.0 | 58.6 | 51.9 | 53.8 | unvalued: set not in the sim |  |
| 95 | Dragonscale Breastplate (8367) | 47.6 |  |  |  | 47.6 | 52.9 | 48.0 | 39.4 | 46.4 | 31.3 | 44.3 | unvalued: unmodelled use |  |
| 105 | Dreadmist Robe (16700) | 43.1 |  |  | 4.6 | 47.8 | 49.7 | 47.5 | 41.4 | 45.5 | 35.3 | 41.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Stormshroud Armor (15056) | 46.0 |  |  | 0.2 | 46.2 | 44.5 | 46.1 | 36.0 | 49.7 | 47.2 | 46.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Wildheart Vest (16706) | 39.2 |  |  | 6.0 | 45.1 | 47.5 | 44.9 | 40.4 | 46.4 | 34.9 | 39.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Robe (16690) | 34.5 |  |  | 4.6 | 39.1 | 40.7 | 38.9 | 35.9 | 39.1 | 30.8 | 34.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Robes (16688) | 31.7 |  |  | 4.6 | 36.3 | 37.5 | 36.0 | 34.3 | 36.4 | 30.0 | 33.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 235 | Twilight Cultist Robe (20407) | 6.1 |  |  |  | 6.1 | 6.8 | 6.2 | 5.0 | 7.0 | 4.4 | 5.4 | unvalued: set not in the sim |  |

## wrist (38 of 1494 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 72.2 |  |  |  | 72.2 | 84.5 | 69.9 | 52.6 | 66.2 | 57.9 | 61.1 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 59.9 |  |  |  | 59.9 | 77.2 | 56.9 | 41.9 | 53.1 | 49.4 | 50.7 | top |  |
| 3 | Stillwind's Bindings (278502) | 51.8 |  |  |  | 51.8 | 63.6 | 49.6 | 36.5 | 46.3 | 41.4 | 43.3 | top |  |
| 4 | Astral Bindings (278300) | 51.4 |  |  |  | 51.4 | 54.5 | 54.1 | 41.1 | 54.7 | 42.4 | 47.7 | top |  |
| 5 | Slashclaw Bracers (13211) | 38.9 |  |  |  | 38.9 | 52.1 | 37.0 | 29.6 | 37.7 | 30.9 | 33.6 | top, guide |  |
| 6 | Sky-Shorn Bracers (278473) | 51.0 |  |  |  | 51.0 | 50.8 | 50.4 | 36.4 | 47.1 | 40.5 | 42.9 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 50.6 |  |  |  | 50.6 | 49.4 | 50.0 | 33.1 | 44.2 | 40.5 | 41.3 | top |  |
| 8 | Beaststalker's Bindings (16681) | 45.9 |  |  | 4.4 | 50.2 | 49.9 | 49.6 | 35.0 | 45.6 | 39.6 | 41.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bracers of Unending Watch (278978) | 49.4 |  |  |  | 49.4 | 46.0 | 50.1 | 37.8 | 47.0 | 34.8 | 42.8 | top |  |
| 10 | Time-Forgotten Bindings (287041) | 34.8 |  |  |  | 34.8 | 49.7 | 33.4 | 29.1 | 35.3 | 25.7 | 30.1 | top |  |
| 11 | Blackmist Armguards (12966) | 34.5 |  |  |  | 34.5 | 49.4 | 33.2 | 29.4 | 32.3 | 24.5 | 30.9 | top |  |
| 12 | Bands of the Abyss (278435) | 46.6 |  |  |  | 46.6 | 45.6 | 46.0 | 30.6 | 40.8 | 36.8 | 37.9 | top |  |
| 13 | Vambraces of Echoing Stone (279494) | 43.1 |  |  |  | 43.1 | 44.4 | 42.9 | 37.2 | 45.1 | 35.3 | 40.5 | top |  |
| 14 | Snowdrift Bindings (278321) | 42.6 |  |  |  | 42.6 | 44.7 | 42.5 | 37.2 | 43.5 | 32.8 | 38.2 | top |  |
| 15 | Forest Stalker's Bracers (19589) | 44.7 |  |  |  | 44.7 | 43.5 | 44.1 | 29.1 | 38.9 | 35.8 | 36.4 | top |  |
| 16 | Bracers of Natural Order (278458) | 41.4 |  |  |  | 41.4 | 44.3 | 41.4 | 35.6 | 42.4 | 31.5 | 36.4 | top |  |
| 17 | Rubicund Armguards (11679) | 42.5 |  |  |  | 42.5 | 43.9 | 42.4 | 31.2 | 39.8 | 30.9 | 34.6 | top, guide |  |
| 18 | Bracers of Elsewhere (278943) | 42.0 |  |  |  | 42.0 | 43.8 | 41.4 | 34.9 | 40.6 | 31.4 | 37.1 | top |  |
| 19 | Tranquil Wristguards (279256) | 40.0 |  |  |  | 40.0 | 43.1 | 40.1 | 33.9 | 40.6 | 29.3 | 34.4 | top, guide |  |
| 20 | Shadowcraft Bracers (16710) | 38.5 |  |  | 4.4 | 42.9 | 41.8 | 42.3 | 29.1 | 37.6 | 34.5 | 35.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreamsap Wristguards (278542) | 29.3 |  |  |  | 29.3 | 42.9 | 27.5 | 26.8 | 29.9 | 24.6 | 27.2 | top |  |
| 22 | Magistrate's Cuffs (18726) | 38.2 |  |  |  | 38.2 | 41.9 | 38.4 | 27.1 | 40.5 | 33.8 | 32.2 | top |  |
| 23 | Marksman Bands (18296) | 40.9 |  |  |  | 40.9 | 41.0 | 40.4 | 27.9 | 37.3 | 31.0 | 33.2 | top |  |
| 24 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 40.2 |  |  |  | 40.2 | 40.9 | 39.9 | 28.2 | 37.2 | 29.9 | 32.7 | top |  |
| 26 | Bands of The Five Thunders (227017) | 33.9 |  |  | 4.4 | 38.2 | 40.6 | 38.2 | 33.5 | 39.0 | 29.9 | 34.0 | top |  |
| 27 | Masterwork Bracers of the Monkey (10265, suffix 611) | 40.0 |  |  |  | 40.0 | 40.6 | 39.6 | 28.0 | 37.0 | 29.7 | 32.5 | top |  |
| 33 | Bindings of The Five Thunders (227001) | 32.9 |  |  | 4.4 | 37.2 | 38.8 | 36.8 | 32.1 | 36.7 | 29.0 | 33.5 | top |  |
| 36 | Stormroot Bindings (278213) | 35.8 |  |  |  | 35.8 | 37.9 | 35.5 | 31.0 | 36.6 | 27.4 | 31.6 | top |  |
| 37 | Blackmaw Bindings (287030) | 37.8 |  |  |  | 37.8 | 36.8 | 37.0 | 25.2 | 34.7 | 31.2 | 31.8 | top |  |
| 38 | Satyrhide Armbands (270125) | 37.6 |  |  |  | 37.6 | 36.6 | 37.0 | 25.6 | 34.1 | 30.9 | 31.6 | top |  |
| 40 | Rootsilk Cuffs (279511) | 34.9 |  |  |  | 34.9 | 37.2 | 34.9 | 30.0 | 35.0 | 25.4 | 29.9 | top |  |
| 43 | Bindings of Elements (16671) | 26.9 |  |  | 4.6 | 31.4 | 37.0 | 30.9 | 27.9 | 32.7 | 24.9 | 28.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Spiritbound Wristguards (278257) | 34.5 |  |  |  | 34.5 | 36.9 | 34.3 | 29.8 | 36.1 | 25.6 | 30.0 | top |  |
| 49 | Bracers of The Five Thunders (227009) | 28.8 |  |  | 4.4 | 33.1 | 35.1 | 33.0 | 29.1 | 34.5 | 25.6 | 29.4 | set partner |  |
| 90 | Dreadmist Bracers (16703) | 20.6 |  |  | 4.6 | 25.1 | 26.2 | 25.1 | 22.8 | 24.6 | 19.6 | 22.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Bindings (16683) | 17.4 |  |  | 4.6 | 22.1 | 22.4 | 21.8 | 19.9 | 21.1 | 17.8 | 19.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Bracers (16697) | 15.9 |  |  | 4.6 | 20.6 | 21.3 | 20.4 | 18.8 | 20.6 | 16.4 | 18.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Wildheart Bracers (16714) | 13.4 |  |  | 6.0 | 19.4 | 20.0 | 19.3 | 19.0 | 20.1 | 17.8 | 18.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 68.2 |  |  |  | 68.2 | 86.3 | 69.0 | 53.9 | 74.0 | 62.9 | 64.5 | top |  |
| 2 | Talons of the Iron Raven (279503) | 78.5 |  |  |  | 78.5 | 79.2 | 83.7 | 61.9 | 81.8 | 66.7 | 76.3 | top, current |  |
| 3 | Mourning Handguards (279257) | 81.7 |  |  |  | 81.7 | 82.2 | 81.0 | 58.7 | 75.0 | 62.4 | 67.3 | top, guide |  |
| 4 | Thunderwake Handguards (278510) | 60.6 |  |  |  | 60.6 | 81.6 | 58.4 | 52.8 | 61.4 | 47.3 | 54.1 | top |  |
| 5 | Legionmaster's Handgrips (278988) | 64.1 |  |  |  | 64.1 | 80.8 | 61.6 | 54.0 | 64.8 | 52.3 | 60.0 | top |  |
| 6 | Voone's Vice Grips (13963) | 60.0 |  |  |  | 60.0 | 80.5 | 57.5 | 46.1 | 57.5 | 46.6 | 51.5 | top, guide |  |
| 7 | Spiritcaller Grips (280952) | 60.4 |  |  | 3.7 | 64.0 | 80.2 | 62.5 | 56.2 | 65.3 | 51.6 | 58.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Longwatch Handguards (278205) | 76.9 |  |  |  | 76.9 | 73.9 | 75.6 | 52.5 | 70.7 | 65.0 | 66.8 | top |  |
| 9 | Spiritcaller Gloves (280958) | 58.4 |  |  | 2.4 | 60.6 | 76.5 | 59.0 | 53.1 | 62.1 | 47.5 | 54.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Songwood Grasps (278941) | 55.6 |  |  |  | 55.6 | 76.3 | 53.1 | 46.5 | 53.2 | 44.8 | 51.1 | top |  |
| 11 | Theramore Gloves (271948) | 75.1 |  |  |  | 75.1 | 73.5 | 74.2 | 49.5 | 65.5 | 59.0 | 60.8 | top |  |
| 12 | Godhunter Grips (278390) | 68.0 |  |  |  | 68.0 | 74.1 | 66.7 | 47.9 | 61.5 | 53.9 | 56.5 | top |  |
| 13 | Albinofur Grips (280026) | 59.9 |  | 12.2 |  | 72.2 | 74.0 | 71.8 | 55.5 | 68.5 | 55.7 | 60.9 | top |  |
| 14 | Gloves of Stolen Divinity (280209) | 72.8 |  |  |  | 72.8 | 70.8 | 72.0 | 50.0 | 66.2 | 59.2 | 62.0 | top |  |
| 15 | Gauntlets of Deftness (22410) | 69.9 |  |  |  | 69.9 | 70.2 | 69.1 | 48.6 | 64.8 | 54.0 | 57.8 | top, guide |  |
| 16 | Spiritcaller Gloves (276539) | 50.9 |  |  | 2.4 | 53.2 | 67.5 | 51.6 | 46.6 | 54.5 | 41.9 | 47.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Skyfury Gauntlets (20133) | 52.6 |  |  |  | 52.6 | 67.2 | 51.0 | 44.6 | 54.8 | 42.5 | 48.8 | top |  |
| 18 | Desertstalkers's Gauntlets (20713) | 66.2 |  |  |  | 66.2 | 67.0 | 65.7 | 47.8 | 61.4 | 50.1 | 54.6 | top |  |
| 19 | Gauntlets of The Five Thunders (227006) | 47.4 |  |  | 4.4 | 51.8 | 66.9 | 50.0 | 46.1 | 53.1 | 41.7 | 47.0 | top |  |
| 20 | Theramore Gloves (271949) | 63.5 |  |  |  | 63.5 | 62.0 | 62.6 | 41.8 | 55.4 | 50.0 | 51.5 | top |  |
| 21 | Quickdraw Gloves (18377) | 61.7 |  |  |  | 61.7 | 63.4 | 61.4 | 43.0 | 62.1 | 59.0 | 54.1 | top |  |
| 22 | Starbreaker Gauntlets (278496) | 60.1 |  |  |  | 60.1 | 62.8 | 60.0 | 52.3 | 63.2 | 49.2 | 56.0 | top |  |
| 23 | Theramore Handguards (271950) | 58.9 |  |  |  | 58.9 | 63.1 | 58.8 | 51.0 | 61.0 | 44.0 | 51.6 | top |  |
| 24 | Plaguebat Fur Gloves (18744) | 61.0 |  |  |  | 61.0 | 62.9 | 60.8 | 42.2 | 55.3 | 47.6 | 51.6 | top |  |
| 25 | Soulwake Gauntlets (278438) | 59.3 |  |  |  | 59.3 | 62.2 | 59.2 | 49.8 | 61.5 | 44.5 | 52.6 | top |  |
| 26 | Beaststalker's Gloves (16676) | 56.2 |  |  | 4.4 | 60.6 | 61.1 | 60.0 | 45.1 | 57.2 | 47.5 | 51.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Savage Gladiator Grips (11730) | 54.2 |  |  | 4.7 | 58.9 | 60.6 | 58.6 | 46.1 | 56.5 | 45.5 | 50.0 | set partner |  |
| 29 | Scalegut Clenchers (275616) | 58.6 |  |  |  | 58.6 | 60.5 | 58.4 | 42.5 | 54.9 | 42.3 | 47.6 | guide |  |
| 31 | Spiritcaller Gauntlets (280949) | 54.3 |  |  | 1.2 | 55.5 | 59.1 | 55.5 | 48.6 | 56.3 | 41.9 | 48.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Spiritcaller Grips (273933) | 50.2 |  |  | 3.7 | 54.0 | 57.5 | 54.0 | 46.9 | 54.9 | 41.8 | 47.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 42 | Fists of The Five Thunders (227022) | 46.6 |  |  | 4.4 | 51.0 | 53.0 | 51.0 | 44.2 | 53.2 | 41.8 | 47.5 | set partner |  |
| 47 | Gauntlets of Elements (16672) | 33.8 |  |  | 4.6 | 38.4 | 51.5 | 36.7 | 34.5 | 40.9 | 31.9 | 35.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Gauntlets (273937) | 47.1 |  |  | 1.2 | 48.4 | 51.5 | 48.3 | 42.3 | 49.0 | 36.4 | 42.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Shadowcraft Gloves (16712) | 46.4 |  |  | 4.4 | 50.8 | 50.5 | 50.1 | 36.2 | 46.5 | 40.4 | 42.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Bloodmail Gauntlets (14615) | 45.0 |  |  | 3.0 | 47.9 | 50.0 | 48.0 | 41.0 | 50.1 | 38.4 | 44.1 | set partner |  |
| 56 | Dreadmist Wraps (16705) | 30.1 |  |  | 4.6 | 34.8 | 48.6 | 33.1 | 31.1 | 34.5 | 27.8 | 31.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Grasp of The Five Thunders (227014) | 37.3 |  |  | 4.4 | 41.7 | 44.3 | 41.5 | 36.5 | 43.8 | 31.9 | 36.9 | set partner |  |
| 116 | Stormshroud Gloves (21278) | 22.9 |  |  | 0.2 | 23.1 | 35.5 | 21.6 | 20.1 | 25.1 | 21.6 | 23.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 145 | Magister's Gloves (16684) | 21.4 |  |  | 4.6 | 26.0 | 26.9 | 25.8 | 24.1 | 26.2 | 20.9 | 23.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Gloves (16692) | 19.9 |  |  | 4.6 | 24.4 | 25.4 | 24.2 | 22.3 | 24.9 | 19.4 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Wildheart Gloves (16717) | 13.7 |  |  | 6.0 | 19.6 | 20.3 | 19.3 | 18.6 | 21.6 | 17.1 | 18.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 1608 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 96.5 |  |  |  | 96.5 | 97.7 | 95.5 | 60.8 | 92.3 | 87.8 | 80.6 | top, current |  |
| 2 | Lover's Guile (278965) | 74.0 |  |  |  | 74.0 | 88.3 | 71.5 | 52.5 | 66.4 | 59.6 | 62.1 | top |  |
| 3 | Belt of Endless Marches (278256) | 78.5 |  |  |  | 78.5 | 77.0 | 77.2 | 53.9 | 71.0 | 62.8 | 65.1 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 62.9 |  |  |  | 62.9 | 77.1 | 61.8 | 54.3 | 64.2 | 49.0 | 55.9 | top |  |
| 5 | Waistband of Ala'ro (278320) | 59.5 |  |  |  | 59.5 | 75.4 | 57.9 | 51.9 | 59.9 | 45.9 | 52.8 | top |  |
| 6 | Blackmaw Chain Belt (280067) | 75.3 |  |  |  | 75.3 | 74.4 | 74.7 | 51.6 | 70.5 | 65.3 | 64.3 | top, guide |  |
| 7 | Moonsplitter Cord (278308) | 66.5 |  |  |  | 66.5 | 75.0 | 63.8 | 46.5 | 59.8 | 59.0 | 59.3 | top |  |
| 8 | Marksman's Girdle (22232) | 56.8 |  |  |  | 56.8 | 67.3 | 54.0 | 37.4 | 51.4 | 47.8 | 48.4 | top |  |
| 9 | Girdle of The Five Thunders (227018) | 45.9 |  |  | 4.4 | 50.2 | 65.5 | 48.7 | 44.5 | 51.4 | 40.9 | 45.9 | top |  |
| 10 | Wildkeeper's Cord (278204) | 43.7 |  |  |  | 43.7 | 63.4 | 40.5 | 37.4 | 43.2 | 35.9 | 40.0 | top |  |
| 11 | Girdle of Soothing Winds (278295) | 59.0 |  |  |  | 59.0 | 61.5 | 59.0 | 51.3 | 60.6 | 46.3 | 53.7 | top |  |
| 12 | Scalegut Belt (275617) | 59.3 |  |  |  | 59.3 | 60.4 | 59.0 | 41.9 | 54.5 | 43.8 | 48.1 | top, guide |  |
| 13 | Sash of the Grand Hunt (22207) | 59.4 |  |  |  | 59.4 | 60.0 | 58.9 | 42.2 | 54.7 | 44.8 | 48.6 | top |  |
| 14 | Bloodmail Belt (14614) | 55.7 |  |  | 3.0 | 58.6 | 59.8 | 58.2 | 44.2 | 55.5 | 46.1 | 49.8 | top |  |
| 15 | Starcaller Cord (279489) | 56.1 |  |  |  | 56.1 | 59.0 | 55.5 | 48.0 | 55.5 | 42.1 | 49.4 | top |  |
| 16 | Dinosaur Hide Belt (287040) | 57.1 |  |  |  | 57.1 | 58.7 | 56.9 | 41.0 | 53.1 | 41.5 | 46.2 | top |  |
| 17 | Warpwood Binding (18393) | 58.2 |  |  |  | 58.2 | 57.8 | 57.7 | 42.5 | 55.5 | 46.6 | 50.7 | top, guide |  |
| 18 | Veilpiercer Girdle (280070) | 55.0 |  |  |  | 55.0 | 57.7 | 54.6 | 36.2 | 56.0 | 50.1 | 46.2 | top |  |
| 19 | Belt of Faded Steps (278416) | 54.0 |  |  |  | 54.0 | 56.7 | 54.2 | 46.0 | 56.0 | 42.5 | 49.1 | top |  |
| 20 | Vosh'gajin's Strand (13962) | 52.0 |  |  |  | 52.0 | 52.5 | 52.0 | 37.1 | 55.9 | 55.0 | 49.5 | top |  |
| 21 | Foresight Girdle of the Monkey (13387, suffix 621) | 54.6 |  |  |  | 54.6 | 55.5 | 54.2 | 38.1 | 50.5 | 40.8 | 44.5 | top |  |
| 22 | Grovemender's Cinch (278392) | 53.1 |  |  |  | 53.1 | 55.1 | 53.0 | 46.5 | 55.2 | 42.8 | 49.2 | top |  |
| 23 | Stormpike Mail Girdle (19092) | 54.2 |  |  |  | 54.2 | 55.1 | 53.8 | 40.1 | 50.7 | 41.2 | 45.1 | top, guide |  |
| 24 | Belt of the Trickster (22325) | 54.4 |  |  |  | 54.4 | 52.5 | 53.5 | 34.5 | 46.6 | 42.8 | 43.6 | top |  |
| 28 | Winterhide Cinch (278616) | 50.0 |  |  |  | 50.0 | 50.5 | 52.5 | 45.0 | 52.0 | 38.8 | 49.3 | top |  |
| 31 | Cord of The Five Thunders (227008) | 45.2 |  |  | 4.4 | 49.6 | 51.2 | 49.5 | 43.5 | 51.5 | 40.5 | 46.2 | top |  |
| 33 | Mugger's Belt (18505) | 34.2 |  | 15.6 |  | 49.8 | 51.0 | 50.0 | 43.4 | 50.0 | 40.8 | 45.8 | top |  |
| 34 | Beaststalker's Belt (16680) | 44.9 |  |  | 4.4 | 49.2 | 50.0 | 48.8 | 37.8 | 47.7 | 39.7 | 42.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Shadowcraft Belt (16713) | 45.4 |  |  | 4.4 | 49.8 | 49.4 | 49.2 | 35.5 | 45.5 | 39.6 | 41.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Sash of The Five Thunders (227010) | 42.9 |  |  | 4.4 | 47.2 | 49.5 | 47.1 | 41.1 | 49.0 | 36.9 | 42.5 | top |  |
| 38 | Nagmara's Whipping Belt (11866) | 44.6 |  |  |  | 44.6 | 48.9 | 44.8 | 31.5 | 48.1 | 41.5 | 38.5 | top |  |
| 46 | Highlander's Chain Girdle (20043) | 41.3 |  |  | 3.1 | 44.4 | 46.5 | 44.6 | 37.1 | 46.5 | 35.3 | 40.8 | set partner |  |
| 47 | Highlander's Mail Girdle (20044) | 42.9 |  |  | 1.9 | 44.8 | 46.5 | 44.8 | 38.8 | 46.5 | 35.6 | 41.2 | set partner |  |
| 74 | Cord of Elements (16673) | 34.1 |  |  | 4.6 | 38.7 | 40.7 | 38.5 | 34.1 | 39.5 | 30.9 | 35.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Highlander's Leather Girdle (20045) | 33.8 |  |  | 3.1 | 36.9 | 38.2 | 37.0 | 31.1 | 38.8 | 30.2 | 34.5 | set partner |  |
| 85 | Highlander's Lizardhide Girdle (20046) | 35.2 |  |  | 1.9 | 37.2 | 38.1 | 37.1 | 32.7 | 38.8 | 30.5 | 35.0 | set partner |  |
| 110 | Wildheart Belt (16716) | 26.2 |  |  | 6.0 | 32.1 | 33.5 | 32.0 | 29.4 | 32.5 | 25.7 | 28.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Belt (16702) | 24.9 |  |  | 4.6 | 29.6 | 30.4 | 29.2 | 26.8 | 28.9 | 23.5 | 26.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Magister's Belt (16685) | 21.6 |  |  | 4.6 | 26.2 | 26.8 | 25.9 | 24.8 | 25.4 | 22.1 | 24.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Devout Belt (16696) | 17.4 |  |  | 4.6 | 21.9 | 22.4 | 21.8 | 21.4 | 22.2 | 18.9 | 20.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 118.2 |  |  |  | 118.2 | 128.7 | 115.2 | 82.0 | 108.8 | 95.5 | 100.7 | top |  |
| 2 | Prestor's Stride (278553) | 108.4 |  |  |  | 108.4 | 121.8 | 105.9 | 79.3 | 101.0 | 84.8 | 91.2 | top | yes |
| 3 | Nightsaber Leggings (279488) | 101.8 |  |  |  | 101.8 | 114.0 | 99.4 | 71.2 | 90.8 | 77.9 | 83.2 | top |  |
| 4 | Dusksong Dungarees (278294) | 111.2 |  |  |  | 111.2 | 109.5 | 113.4 | 82.6 | 100.2 | 82.5 | 100.2 | top |  |
| 5 | Greatbear Legguards (278958) | 103.5 |  |  |  | 103.5 | 107.0 | 106.0 | 75.8 | 103.8 | 87.2 | 91.5 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 105.7 |  |  |  | 105.7 | 106.0 | 104.6 | 73.7 | 95.5 | 81.7 | 88.9 | top, guide |  |
| 7 | Sentinel's Leather Pants (22749) | 104.9 |  |  |  | 104.9 | 104.0 | 104.0 | 73.0 | 95.5 | 80.7 | 87.0 | top |  |
| 8 | Leggings of Borrowed Flesh (278436) | 97.4 |  |  |  | 97.4 | 94.6 | 95.8 | 68.0 | 90.5 | 81.5 | 84.5 | top |  |
| 9 | Overgrowth Leggings (279516) | 79.5 |  |  |  | 79.5 | 96.9 | 77.8 | 69.3 | 80.7 | 61.0 | 70.5 | top |  |
| 10 | Leggings of the White Summit (278319) | 71.2 |  |  |  | 71.2 | 91.0 | 69.7 | 59.7 | 71.4 | 55.1 | 63.5 | top |  |
| 11 | Spiritcaller Leggings (273932) | 83.7 |  |  | 3.7 | 87.4 | 90.3 | 87.0 | 69.0 | 84.6 | 68.3 | 75.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Spiritcaller Leggings (280954) | 82.0 |  |  | 3.7 | 85.7 | 90.2 | 85.8 | 73.5 | 88.3 | 67.4 | 77.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Leggings of Forgotten Duty (278248) | 82.5 |  |  |  | 82.5 | 89.4 | 84.2 | 61.3 | 89.1 | 74.7 | 73.7 | top |  |
| 14 | Kaldorei Resistance Leggings (278511) | 84.6 |  |  |  | 84.6 | 88.7 | 84.5 | 66.6 | 82.9 | 63.8 | 71.8 | top |  |
| 15 | Leggings of Destruction (18524) | 86.8 |  |  |  | 86.8 | 88.3 | 86.3 | 65.8 | 83.7 | 66.5 | 74.5 | top, guide |  |
| 16 | Plaguehound Leggings (18736) | 77.9 |  |  |  | 77.9 | 87.7 | 75.2 | 51.3 | 68.0 | 63.8 | 64.5 | top |  |
| 17 | Dreadspun Legwraps (278934) | 66.5 |  |  |  | 66.5 | 87.3 | 64.3 | 58.7 | 63.0 | 51.7 | 62.9 | top |  |
| 18 | Spiritcaller Pants (280947) | 80.6 |  |  | 1.2 | 81.8 | 86.0 | 81.7 | 70.0 | 84.6 | 62.4 | 73.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 19 | Warstrife Leggings (11821) | 83.2 |  |  |  | 83.2 | 86.0 | 83.2 | 58.8 | 83.4 | 76.4 | 72.2 | top |  |
| 20 | Savage Gladiator Leggings (11728) | 79.5 |  |  | 4.7 | 84.2 | 86.0 | 83.7 | 61.5 | 79.2 | 64.5 | 70.0 | top |  |
| 21 | Spiritcaller Kilt (280960) | 77.5 |  |  | 2.4 | 79.8 | 84.8 | 79.6 | 69.3 | 81.2 | 60.5 | 70.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Sentinel's Lizardhide Pants (22750) | 81.8 |  |  |  | 81.8 | 84.7 | 81.4 | 65.8 | 79.3 | 63.2 | 70.0 | top |  |
| 23 | Beaststalker's Pants (16678) | 80.2 |  |  | 4.4 | 84.7 | 83.8 | 83.4 | 59.6 | 78.7 | 68.5 | 71.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Leggings of Ancient Council (278443) | 79.8 |  |  |  | 79.8 | 83.1 | 79.6 | 68.3 | 83.0 | 63.0 | 73.1 | top |  |
| 25 | Tristam Legguards (12964) | 78.5 |  |  |  | 78.5 | 81.7 | 78.8 | 60.9 | 80.7 | 69.0 | 70.2 | top, guide |  |
| 26 | Kilt of The Five Thunders (227005) | 60.5 |  |  | 4.4 | 64.9 | 81.1 | 63.1 | 57.5 | 67.5 | 51.9 | 58.9 | set partner |  |
| 27 | Bloodmail Legguards (14612) | 73.8 |  |  | 3.0 | 76.8 | 79.4 | 76.5 | 59.7 | 74.3 | 59.4 | 65.5 | set partner |  |
| 30 | Kilt of Eternal Devotion (278967) | 73.7 |  |  |  | 73.7 | 77.2 | 73.4 | 64.1 | 77.2 | 57.8 | 67.0 | top |  |
| 31 | Leggings of Freedom and Sorrow (270115) | 75.0 |  |  |  | 75.0 | 77.1 | 74.5 | 49.5 | 72.3 | 64.5 | 62.0 | top |  |
| 32 | Legguards of Bitter Cold (278611) | 72.8 |  |  |  | 72.8 | 77.0 | 73.0 | 61.8 | 75.8 | 56.5 | 65.5 | top |  |
| 36 | Infernal Trickster Leggings (17754) | 56.5 |  | 18.2 |  | 74.8 | 73.8 | 73.7 | 56.5 | 70.8 | 64.0 | 65.7 | top |  |
| 37 | Blademaster Leggings (12963) | 63.8 |  |  |  | 63.8 | 74.5 | 62.2 | 49.4 | 66.8 | 69.3 | 63.8 | top |  |
| 38 | Shadowcraft Pants (16709) | 70.1 |  |  | 4.4 | 74.5 | 73.0 | 73.4 | 50.5 | 66.5 | 58.5 | 60.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Spiritcaller Pants (273936) | 69.7 |  |  | 1.2 | 70.9 | 74.4 | 70.8 | 60.5 | 73.2 | 54.2 | 63.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 40 | Spiritcaller Kilt (276538) | 66.3 |  |  | 2.4 | 68.6 | 72.9 | 68.5 | 59.6 | 69.7 | 52.0 | 60.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Spearfisher's Waders (287031) | 72.4 |  |  |  | 72.4 | 71.3 | 71.5 | 52.0 | 69.5 | 65.0 | 64.0 | top |  |
| 44 | Legplates of The Five Thunders (227020) | 62.6 |  |  | 4.4 | 67.0 | 71.7 | 67.0 | 58.3 | 69.0 | 51.6 | 59.3 | set partner |  |
| 62 | Leggings of The Five Thunders (227012) | 55.1 |  |  | 4.4 | 59.5 | 63.6 | 59.4 | 51.6 | 62.2 | 44.9 | 52.2 | set partner |  |
| 71 | Defias Enforcer's Legguards (276746) | 49.6 |  |  |  | 49.6 | 60.0 | 47.1 | 32.7 | 43.9 | 42.3 | 42.2 | unvalued: set not in the sim |  |
| 92 | Kilt of Elements (16668) | 46.0 |  |  | 4.6 | 50.6 | 53.4 | 50.0 | 44.2 | 53.1 | 39.8 | 45.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Leggings (16687) | 34.5 |  |  | 4.6 | 39.1 | 51.7 | 37.5 | 35.8 | 39.5 | 32.0 | 35.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Kilt (16719) | 40.9 |  |  | 6.0 | 46.8 | 49.4 | 46.7 | 41.6 | 47.7 | 36.9 | 41.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Stormshroud Pants (15057) | 44.0 |  |  | 0.2 | 44.2 | 42.4 | 44.1 | 34.4 | 47.5 | 45.8 | 45.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 143 | Dreadmist Leggings (16699) | 33.6 |  |  | 4.6 | 38.1 | 39.8 | 37.9 | 34.1 | 38.3 | 29.3 | 33.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Devout Skirt (16694) | 29.7 |  |  | 4.6 | 34.3 | 35.7 | 34.0 | 31.1 | 34.8 | 26.8 | 30.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 88.4 |  |  |  | 88.4 | 103.5 | 85.6 | 65.7 | 82.5 | 71.5 | 75.8 | top, current |  |
| 2 | Ashleaf Treads (278409) | 71.7 |  |  |  | 71.7 | 92.3 | 70.2 | 55.3 | 74.2 | 61.8 | 62.4 | top |  |
| 3 | Pulsewalker Boots (278919) | 84.2 |  |  |  | 84.2 | 83.1 | 83.3 | 58.1 | 78.3 | 66.8 | 71.4 | top |  |
| 4 | Summitrider Footpads (278274) | 55.1 |  |  |  | 55.1 | 81.2 | 52.0 | 49.2 | 55.1 | 44.4 | 49.9 | top |  |
| 5 | Stillwater Striders (278930) | 80.8 |  |  |  | 80.8 | 78.5 | 79.9 | 54.5 | 72.2 | 64.3 | 67.6 | top |  |
| 6 | Foreststalker Treads (278480) | 76.5 |  |  |  | 76.5 | 75.2 | 75.8 | 53.0 | 69.3 | 59.6 | 64.0 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 75.4 |  |  |  | 75.4 | 73.1 | 74.2 | 48.1 | 65.2 | 59.2 | 60.6 | top |  |
| 8 | Bloodmail Boots (14616) | 57.4 |  |  | 3.0 | 60.3 | 74.7 | 58.5 | 48.4 | 59.0 | 48.7 | 53.1 | top |  |
| 9 | Highlander's Chain Greaves (20050) | 67.0 |  |  | 3.1 | 70.2 | 71.5 | 69.7 | 51.8 | 65.8 | 53.3 | 58.3 | top, guide |  |
| 10 | Windreaver Greaves (13967) | 59.6 |  |  |  | 59.6 | 71.0 | 57.2 | 41.4 | 55.1 | 50.0 | 51.3 | top |  |
| 11 | Drudge Boots (21532) | 69.8 |  |  |  | 69.8 | 70.5 | 69.5 | 49.5 | 63.0 | 53.2 | 57.4 | top |  |
| 12 | Highlander's Mail Greaves (20051) | 67.0 |  |  | 1.9 | 69.0 | 70.3 | 68.5 | 50.6 | 64.6 | 52.1 | 57.1 | top |  |
| 13 | Beaststalker's Boots (16675) | 65.2 |  |  | 4.4 | 69.5 | 69.2 | 68.7 | 48.5 | 63.6 | 55.0 | 57.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Ash Covered Boots (18716) | 69.4 |  |  |  | 69.4 | 69.2 | 69.0 | 47.0 | 66.2 | 63.5 | 59.8 | top |  |
| 15 | Savage Gladiator Greaves (11731) | 61.4 |  |  | 4.7 | 66.0 | 67.1 | 65.6 | 48.0 | 62.0 | 51.2 | 55.2 | top, guide |  |
| 16 | Timmy's Galoshes (13402) | 65.5 |  |  |  | 65.5 | 65.8 | 64.8 | 46.5 | 60.5 | 50.6 | 54.3 | top, guide |  |
| 17 | Spiritcaller Treads (280953) | 59.2 |  |  | 3.7 | 62.9 | 65.7 | 62.9 | 54.4 | 65.7 | 51.5 | 58.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Octoclaw Chain Boots (280017) | 62.7 |  |  |  | 62.7 | 64.6 | 62.4 | 47.5 | 59.7 | 46.8 | 52.2 | top |  |
| 19 | Swiftdart Battleboots (13284) | 63.3 |  |  |  | 63.3 | 63.7 | 62.6 | 45.1 | 58.5 | 48.8 | 52.5 | top, guide |  |
| 20 | Grovewalker Treads (278211) | 52.4 |  |  |  | 52.4 | 63.0 | 50.0 | 35.2 | 46.9 | 45.2 | 45.0 | top |  |
| 21 | Spiritcaller Boots (280959) | 57.0 |  |  | 2.4 | 59.3 | 63.0 | 59.1 | 51.5 | 60.5 | 45.4 | 52.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Shadowcraft Boots (16711) | 56.0 |  |  | 4.4 | 60.4 | 62.6 | 59.1 | 41.0 | 53.2 | 48.8 | 50.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Highlander's Leather Boots (20052) | 55.5 |  |  | 3.1 | 58.7 | 60.0 | 58.4 | 43.0 | 54.8 | 44.2 | 48.5 | top |  |
| 24 | Spiritcaller Greaves (280945) | 54.5 |  |  | 1.2 | 55.8 | 59.5 | 55.6 | 48.0 | 57.5 | 41.5 | 48.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Spiritcaller Treads (273935) | 52.1 |  |  | 3.7 | 55.8 | 59.5 | 55.8 | 48.4 | 57.0 | 43.0 | 49.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Flickerstep Treads (278937) | 54.5 |  |  |  | 54.5 | 58.9 | 54.7 | 46.8 | 56.5 | 41.1 | 47.8 | top |  |
| 30 | Boots of Ferocity (22472) | 55.5 |  |  |  | 55.5 | 57.9 | 55.2 | 38.1 | 55.0 | 48.3 | 46.8 | top |  |
| 36 | Treads of The Five Thunders (227023) | 49.5 |  |  | 4.4 | 53.8 | 56.8 | 53.2 | 45.4 | 55.2 | 41.9 | 47.8 | set partner |  |
| 37 | Wind Dancer Boots (13260) | 56.8 |  |  |  | 56.8 | 55.8 | 56.0 | 39.0 | 56.1 | 52.4 | 50.2 | top |  |
| 41 | Highlander's Lizardhide Boots (20053) | 52.0 |  |  | 1.9 | 53.9 | 55.8 | 53.8 | 41.6 | 51.4 | 40.4 | 45.0 | set partner |  |
| 46 | Slippers of The Five Thunders (227007) | 47.8 |  |  | 4.4 | 52.1 | 55.1 | 51.9 | 46.1 | 54.0 | 40.7 | 46.6 | set partner |  |
| 47 | Spiritcaller Boots (276541) | 49.6 |  |  | 2.4 | 52.0 | 55.1 | 51.8 | 45.1 | 53.0 | 39.9 | 46.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 56 | Spiritcaller Greaves (273939) | 47.3 |  |  | 1.2 | 48.5 | 51.8 | 48.4 | 41.6 | 50.0 | 36.1 | 42.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Greaves of The Five Thunders (227015) | 42.9 |  |  | 4.4 | 47.2 | 50.0 | 46.8 | 40.5 | 49.7 | 36.0 | 41.6 | set partner |  |
| 95 | Boots of Elements (16670) | 38.1 |  |  | 4.6 | 42.8 | 43.1 | 42.0 | 32.6 | 42.9 | 35.4 | 37.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Dreadmist Sandals (16704) | 30.9 |  |  | 4.6 | 35.5 | 37.2 | 35.4 | 30.9 | 34.7 | 26.1 | 30.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Defias Enforcer's Prowlers (287021) | 31.8 |  |  |  | 31.8 | 34.4 | 32.0 | 25.9 | 31.4 | 21.8 | 26.1 | unvalued: set not in the sim |  |
| 130 | Wildheart Boots (16715) | 26.6 |  |  | 6.0 | 32.5 | 34.2 | 32.4 | 28.9 | 33.5 | 25.1 | 28.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Sandals (16691) | 21.2 |  |  | 4.6 | 25.8 | 26.9 | 25.6 | 23.3 | 26.2 | 20.1 | 22.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Boots (16682) | 21.2 |  |  | 4.6 | 25.8 | 26.6 | 25.6 | 24.0 | 26.2 | 21.1 | 23.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Stormcloth Boots (10039) | 21.9 |  |  |  | 21.9 | 22.9 | 21.8 | 19.1 | 21.4 | 16.6 | 19.0 | unvalued: set not in the sim |  |

## finger (36 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 46.4 |  |  |  | 46.4 | 64.1 | 43.6 | 33.5 | 40.4 | 38.0 | 39.2 | top |  |
| 2 | The Uncertain Circle (278945) | 54.5 |  |  |  | 54.5 | 51.6 | 56.2 | 38.1 | 47.7 | 41.9 | 47.7 | top, current |  |
| 3 | Band of Fallen Ambition (280212) | 37.4 |  |  |  | 37.4 | 55.3 | 34.4 | 26.6 | 32.6 | 35.0 | 33.6 | top |  |
| 4 | Nordrassil's Ward (279518) | 46.9 |  |  |  | 46.9 | 51.2 | 47.0 | 33.8 | 49.4 | 41.5 | 39.8 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 46.5 |  |  |  | 46.5 | 48.9 | 49.4 | 36.1 | 49.6 | 40.2 | 43.5 | top, current |  |
| 6 | Cutthroat's Signet (272408) | 38.8 |  |  |  | 38.8 | 49.6 | 36.6 | 26.4 | 33.0 | 32.1 | 32.4 | top, guide |  |
| 7 | Watcher's Signet of Vigilance (275980) | 44.0 |  |  |  | 44.0 | 46.2 | 46.9 | 34.1 | 47.4 | 38.8 | 41.6 | top, guide |  |
| 8 | Signet of Darkhallow (278981) | 29.8 |  |  |  | 29.8 | 44.8 | 27.4 | 26.9 | 27.4 | 25.6 | 28.1 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 39.5 |  |  |  | 39.5 | 41.4 | 42.4 | 31.1 | 42.8 | 34.6 | 38.0 | top, guide |  |
| 10 | Drakeclaw Band of Eluding (10795, suffix 1769) | 38.0 |  |  |  | 38.0 | 36.5 | 37.5 | 23.3 | 37.1 | 42.6 | 34.6 | top |  |
| 11 | Warden's Signet of Ferocity (275981) | 28.0 |  |  |  | 28.0 | 42.0 | 26.7 | 24.1 | 26.8 | 21.9 | 24.5 | top |  |
| 12 | Ring of Root and Star (278506) | 37.6 |  |  |  | 37.6 | 39.0 | 40.9 | 31.6 | 39.8 | 30.2 | 36.6 | top |  |
| 13 | Don Julio's Band (19325) | 28.4 |  |  |  | 28.4 | 40.9 | 26.9 | 24.4 | 28.2 | 24.4 | 27.2 | top |  |
| 14 | Watcher's Signet of Ferocity (275976) | 26.2 |  |  |  | 26.2 | 40.1 | 24.9 | 22.6 | 25.1 | 20.6 | 23.0 | top |  |
| 15 | Basaltus' Seal (278269) | 34.3 |  |  |  | 34.3 | 37.0 | 34.5 | 25.4 | 38.5 | 39.9 | 39.5 | top |  |
| 16 | Ring of Last Light (278311) | 28.8 |  |  |  | 28.8 | 38.9 | 27.8 | 24.7 | 28.8 | 24.8 | 27.6 | top |  |
| 17 | Band of the Bound Wyrm (278395) | 22.1 |  |  |  | 22.1 | 38.7 | 20.0 | 20.1 | 21.2 | 19.2 | 20.8 | top |  |
| 18 | Tracker's Signet of Ferocity (275972) | 23.0 |  |  |  | 23.0 | 36.6 | 21.6 | 19.9 | 22.0 | 18.2 | 20.4 | top |  |
| 19 | Nighthunt Signet (278547) | 36.1 |  |  |  | 36.1 | 35.5 | 35.7 | 27.4 | 32.0 | 29.5 | 30.6 | top |  |
| 20 | Myrmidon's Signet (2246) | 35.5 |  |  |  | 35.5 | 36.1 | 35.4 | 25.9 | 31.4 | 25.8 | 28.4 | top, guide |  |
| 21 | Initiate's Signet of Vigilance (275971) | 32.6 |  |  |  | 32.6 | 33.9 | 35.4 | 26.1 | 35.8 | 29.0 | 32.3 | top |  |
| 22 | Ring of Awareness (272409) | 32.6 |  |  |  | 32.6 | 35.8 | 32.8 | 21.9 | 35.6 | 33.5 | 28.4 | top |  |
| 24 | Innervating Band (18701) | 35.3 |  |  |  | 35.3 | 33.8 | 34.8 | 22.1 | 29.1 | 27.5 | 27.8 | top |  |
| 27 | Band of the Steadfast Hero (22331) | 30.8 |  |  |  | 30.8 | 33.6 | 30.9 | 21.4 | 32.7 | 29.4 | 26.4 | top |  |
| 28 | Prismatic Band of Eluding (12017, suffix 1772) | 31.6 |  |  |  | 31.6 | 29.0 | 31.1 | 19.8 | 28.6 | 33.6 | 28.6 | top |  |
| 29 | Purified Loop (278927) | 30.8 |  |  |  | 30.8 | 33.3 | 30.9 | 22.6 | 31.9 | 28.2 | 26.2 | top |  |
| 30 | Ezra's Seal of Authenticity (276396) | 31.9 |  |  |  | 31.9 | 33.3 | 32.1 | 23.4 | 32.2 | 30.2 | 28.0 | top |  |
| 32 | Jungle Ring of Eluding (12016, suffix 1770) | 30.0 |  |  |  | 30.0 | 27.6 | 29.6 | 18.9 | 27.4 | 32.2 | 27.2 | top |  |
| 33 | Opal Ring of the Monkey (11980, suffix 614) | 31.3 |  |  |  | 31.3 | 30.6 | 30.9 | 20.6 | 26.3 | 23.5 | 24.6 | top |  |
| 34 | Protector's Band (19514) | 31.1 |  |  |  | 31.1 | 30.4 | 30.8 | 20.8 | 26.6 | 24.9 | 25.2 | top |  |
| 35 | Band of the Better Half (284716) | 27.6 |  |  |  | 27.6 | 27.6 | 31.1 | 26.2 | 28.9 | 19.9 | 28.9 | top |  |
| 37 | Dark Iron Ring of Eluding (11945, suffix 1766) | 28.4 |  |  |  | 28.4 | 26.1 | 28.0 | 18.0 | 26.1 | 30.9 | 25.9 | top |  |
| 38 | Arctic Ring of Eluding (12014, suffix 1766) | 28.4 |  |  |  | 28.4 | 26.1 | 28.0 | 18.0 | 26.1 | 30.9 | 25.9 | top |  |
| 39 | Swamp Ring of Eluding (12015, suffix 1766) | 28.4 |  |  |  | 28.4 | 26.1 | 28.0 | 18.0 | 26.1 | 30.9 | 25.9 | top |  |
| 53 | Dragonslayer's Signet (18403) | 27.3 |  |  |  | 27.3 | 27.1 | 27.2 | 24.0 | 26.8 | 22.4 | 25.6 | top |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 33.8 |  |  |  | 33.8 | 34.5 | 34.1 | 21.1 | 37.6 | 42.4 | 31.9 | top, current | yes |
| 2 | Stormpike Insignia Rank 6 (17904) | 34.1 |  |  |  | 34.1 | 31.8 | 34.0 | 23.7 | 34.6 | 42.4 | 34.0 | top, guide: unmodelled use |  |
| 3 | Seed of Eternity (278208) | 32.3 |  |  |  | 32.3 | 35.5 | 32.4 | 20.8 | 35.5 | 33.6 | 27.9 | top | yes |
| 4 | Defender's Grip Stabilizer (272440) | 26.0 |  |  |  | 26.0 | 28.9 | 25.9 | 14.2 | 31.6 | 33.9 | 24.0 | top, guide |  |
| 5 | The Hanging Thread (278939) | 26.2 |  |  |  | 26.2 | 28.6 | 26.6 | 22.4 | 21.6 | 15.7 | 23.9 | top |  |
| 6 | Prism of Duality (278304) | 7.5 | 3.2 |  |  | 10.8 | 25.6 | 8.9 | 10.6 | 10.7 | 11.3 | 11.3 | top |  |
| 7 | Smotts' Compass (4130) | 17.1 |  |  |  | 17.1 | 15.9 | 17.0 | 11.8 | 17.3 | 21.1 | 16.9 | top |  |
| 8 | Mark of Tyranny (13966) | 17.1 |  |  |  | 17.1 | 15.9 | 17.0 | 11.8 | 17.3 | 21.1 | 16.9 | top, guide |  |
| 9 | Stormpike Insignia Rank 3 (17901) | 17.1 |  |  |  | 17.1 | 15.9 | 17.0 | 11.8 | 17.3 | 21.1 | 16.9 | top, unvalued: unmodelled use |  |
| 10 | Stormpike Insignia Rank 4 (17902) | 17.1 |  |  |  | 17.1 | 15.9 | 17.0 | 11.8 | 17.3 | 21.1 | 16.9 | top, unvalued: unmodelled use |  |
| 11 | Stormpike Insignia Rank 5 (17903) | 17.1 |  |  |  | 17.1 | 15.9 | 17.0 | 11.8 | 17.3 | 21.1 | 16.9 | top, unvalued: unmodelled use |  |
| 12 | Arena Grand Master (19024) | 17.1 |  |  |  | 17.1 | 15.9 | 17.0 | 11.8 | 17.3 | 21.1 | 16.9 | top, unvalued: unmodelled use |  |
| 13 | The Lion Horn of Stormwind (14557) | 16.0 |  |  |  | 16.0 | 17.8 | 15.9 | 8.8 | 19.4 | 20.9 | 14.8 | top |  |
| 14 | Demon's Blood (10779) | 17.9 |  |  |  | 17.9 | 20.1 | 18.1 | 13.3 | 15.9 | 14.6 | 17.9 | top |  |
| 15 | Smolderweb's Eye (13213) | 6.7 |  |  |  | 6.7 | 19.0 | 5.1 | 6.5 | 6.5 | 7.2 | 7.2 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 18.3 |  |  | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | 18.3 | top |  |
| 17 | Eye of the Beast (13968) | 8.0 | 8.2 |  |  | 16.2 | 15.2 | 16.1 | 14.9 | 16.9 | 16.4 | 17.4 | top |  |
| 18 | Adaptive Combat Assistant (272437) | 9.2 | 4.2 |  |  | 13.3 | 12.2 | 16.3 | 14.8 | 15.1 | 10.5 | 17.1 | top |  |
| 19 | Volunteer's Lucky Seal (271906) | 15.7 |  |  |  | 15.7 | 17.1 | 15.9 | 12.9 | 13.6 | 9.4 | 13.6 | top |  |
| 20 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | 15.9 | top, guide |  |
| 21 | Talisman of Arathor (20071) | 14.8 |  |  |  | 14.8 | 15.8 | 14.9 | 11.8 | 13.5 | 9.1 | 11.3 | top, unvalued: unmodelled use |  |
| 22 | Fingerbreaker Stamp (276743) | 12.0 |  |  |  | 12.0 | 13.3 | 11.9 | 6.5 | 14.6 | 15.7 | 11.1 | top |  |
| 24 | Ultra-Flash Shadow Reflector (18639) | 13.2 |  |  |  | 13.2 | 14.8 | 13.6 | 11.9 | 8.2 | 5.6 | 14.1 | top, unvalued: unmodelled use |  |
| 25 | Parachute-Priest Pager (274761) | 13.2 |  |  |  | 13.2 | 14.8 | 13.6 | 11.9 | 8.2 | 5.6 | 14.1 | top |  |
| 26 | Sayaad Charm (284231) | 13.2 |  |  |  | 13.2 | 14.8 | 13.6 | 11.9 | 8.2 | 5.6 | 14.1 | top |  |
| 27 | Inverted Stopwatch (278975) | 13.7 |  |  |  | 13.7 | 6.5 | 14.5 | 6.5 | 10.1 | 8.3 | 11.8 | top |  |
| 28 | Scalding Flamehoof (280074) | 14.2 |  |  |  | 14.2 | 13.9 | 13.9 | 10.3 | 12.6 | 11.2 | 11.7 | top |  |
| 30 | Talisman of Arathor (21117) | 12.3 |  |  |  | 12.3 | 13.2 | 12.4 | 9.8 | 11.2 | 7.5 | 9.4 | unvalued: unmodelled use |  |
| 31 | Blackhand's Breadth (13965) | 8.0 | 4.0 |  |  | 11.9 | 10.9 | 11.9 | 10.7 | 12.7 | 12.2 | 13.1 | top |  |
| 35 | Cannonball Runner (13382) | 3.1 |  |  |  | 3.1 | 9.3 | 2.4 | 3.1 | 3.1 | 3.4 | 3.4 | unvalued: unmodelled use |  |
| 56 | Vigilance Charm (18370) | 3.0 |  |  |  | 3.0 | 3.1 | 3.0 | 2.7 | 3.1 | 3.0 | 3.0 | guide |  |
| 70 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 0.8 | 0.9 | 0.8 | 0.6 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 71 | Ankh of Life (1713) | 0.5 |  |  |  | 0.5 | 0.4 | 0.3 | 0.5 | 1.1 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 76 | Thunderbrew's Boot Flask (744) | 0.3 |  |  |  | 0.3 | 0.2 | 0.2 | 0.3 | 0.7 | 0.2 | 0.2 | unvalued: unmodelled use |  |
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
| 1 | Iceblade Hacker (13952) | 0.0 | 218.3 |  |  | 218.3 | 218.3 | 218.3 | 218.3 | 218.3 | 218.3 | 218.3 | top, current |  |
| 2 | Stormwraith's Talon (278220) | 36.4 |  | 63.3 |  | 99.7 | 98.1 | 102.5 | 93.4 | 98.6 | 90.3 | 99.0 | top |  |
| 3 | Greenhammer (279261) | 34.0 |  | 54.5 |  | 88.3 | 100.6 | 86.7 | 79.5 | 84.3 | 81.3 | 82.8 | top, guide |  |
| 4 | Eskhandar's Right Claw (18203) | 0.0 | 11.9 | 83.4 | 2.5 | 97.9 | 97.9 | 97.9 | 97.9 | 97.9 | 97.9 | 97.9 | top |  |
| 5 | Amalgamation Splitter (280207) | 33.7 |  | 63.5 |  | 97.2 | 95.8 | 96.8 | 84.8 | 91.3 | 89.7 | 90.0 | top |  |
| 6 | Secare'alas, Edge of Shattering Skies (278461) | 18.0 | 4.8 | 53.9 |  | 76.7 | 93.5 | 74.8 | 74.5 | 75.8 | 73.5 | 75.0 | top |  |
| 7 | Bandalar's Grasp (278209) | 41.0 |  | 32.5 |  | 73.7 | 86.5 | 70.7 | 72.8 | 73.0 | 73.0 | 74.0 | top |  |
| 8 | Beastbreaker (278222) | 11.0 |  | 69.8 |  | 80.8 | 81.5 | 80.8 | 78.8 | 80.2 | 77.4 | 78.7 | top |  |
| 9 | Hand of Edward the Odd (2243) | 29.6 | 1.2 | 46.4 |  | 77.3 | 75.9 | 76.0 | 78.7 | 77.6 | 78.5 | 78.8 | top, guide |  |
| 10 | Deepscar Knucklebreaker (278555) | 12.5 |  | 64.3 |  | 76.8 | 77.0 | 76.9 | 74.8 | 76.8 | 74.5 | 76.0 | top |  |
| 11 | Deathbringer (17068) | 0.0 | 6.6 | 68.5 |  | 75.2 | 75.2 | 75.2 | 75.2 | 75.2 | 75.2 | 75.2 | top |  |
| 12 | The Tangleclaw (278668) | 43.1 |  | 32.0 |  | 75.2 | 74.0 | 73.5 | 73.1 | 72.8 | 72.0 | 74.3 | top |  |
| 13 | Blood Talon (12795) | 0.0 | 8.6 | 66.5 |  | 75.0 | 75.0 | 75.0 | 75.0 | 75.0 | 75.0 | 75.0 | top |  |
| 14 | Matron's Call (278551) | 33.6 |  | 40.7 |  | 74.3 | 74.3 | 73.5 | 73.0 | 73.8 | 71.2 | 72.8 | top |  |
| 15 | The Jaw Breaker (22322) | 8.8 |  | 63.5 |  | 72.2 | 71.3 | 72.2 | 71.0 | 73.0 | 72.5 | 73.4 | top |  |
| 16 | Dreadmire Hatchet (278227) | 12.2 |  | 59.9 |  | 72.0 | 73.0 | 72.2 | 70.0 | 71.5 | 68.8 | 70.1 | top |  |
| 17 | Lefty's Brass Knuckle (22317) | 21.8 |  | 48.6 |  | 70.4 | 68.7 | 69.9 | 61.4 | 66.2 | 67.6 | 66.5 | top |  |
| 18 | Well Balanced Axe (18347) | 28.9 |  | 41.2 |  | 70.0 | 69.1 | 69.7 | 59.8 | 65.2 | 63.2 | 63.9 | top |  |
| 19 | Timeworn Mace (18376) | 19.6 |  | 48.6 |  | 68.2 | 69.8 | 68.3 | 64.5 | 67.7 | 61.9 | 64.5 | top |  |
| 20 | Riftbite (278665) | 0.0 |  | 69.2 |  | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | top |  |
| 21 | Ironfoe (11684) | 0.0 | 20.6 | 48.5 |  | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | 69.2 | top, guide |  |
| 22 | Mastersmith's Hammer (18048) | 37.1 |  | 19.6 |  | 56.8 | 69.1 | 54.5 | 54.7 | 55.7 | 53.6 | 55.5 | top |  |
| 23 | Bloodfist (11744) | 8.9 | 7.7 | 51.6 |  | 68.2 | 68.9 | 68.3 | 66.7 | 67.7 | 65.4 | 66.5 | top |  |
| 24 | Masterwork Stormhammer (12794) | 0.0 | 4.3 | 64.0 |  | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | top, guide |  |
| 25 | Flurry Axe (871) | 0.0 | 18.4 | 48.8 |  | 67.2 | 67.2 | 67.2 | 67.2 | 67.2 | 67.2 | 67.2 | top |  |
| 83 | Fist of Stone (17733) | 13.7 |  | 30.6 |  | 44.2 | 45.2 | 44.4 | 41.6 | 43.4 | 39.0 | 41.1 | unvalued: unmodelled chance on hit |  |
| 90 | Hurd Smasher (13198) | 0.0 |  | 43.3 |  | 43.3 | 43.3 | 43.3 | 43.3 | 43.3 | 43.3 | 43.3 | unvalued: unmodelled chance on hit |  |
| 112 | Fist of the Damned (10804) | 4.0 |  | 32.2 |  | 36.2 | 36.8 | 36.2 | 34.5 | 37.1 | 37.5 | 36.0 | unvalued: unmodelled chance on hit |  |
| 117 | Demonfork (12621) | 0.0 |  | 36.1 |  | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | unvalued: unmodelled chance on hit |  |
| 120 | Serenity (12781) | 0.0 |  | 35.1 |  | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of Stone (17943) | 3.2 |  | 31.4 |  | 34.5 | 34.9 | 34.5 | 33.9 | 35.0 | 33.6 | 34.1 | unvalued: unmodelled chance on hit |  |
| 130 | Julie's Dagger (6660) | 0.0 |  | 33.0 |  | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Dagger (10697) | 2.4 |  | 24.4 |  | 26.9 | 27.0 | 26.9 | 26.6 | 26.9 | 26.8 | 26.8 | unvalued: unmodelled use |  |
| 157 | Keris of Zul'Serak (12582) | 0.0 | 2.3 | 18.6 |  | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | guide |  |

## offhand (47 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 244.8 |  |  |  | 244.8 | 271.2 | 245.1 | 195.1 | 280.9 | 203.8 | 236.6 | top, top shield |  |
| 2 | Barrow Bastion (278992) | 246.8 |  |  |  | 246.8 | 270.1 | 247.1 | 195.7 | 279.4 | 210.2 | 238.2 | top, top shield, current |  |
| 3 | Crystalline Rampart (278658) | 241.7 |  |  |  | 241.7 | 278.2 | 240.1 | 200.3 | 274.6 | 197.5 | 236.2 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 228.8 |  |  |  | 228.8 | 251.0 | 229.0 | 187.0 | 259.6 | 184.2 | 222.1 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 202.8 |  |  |  | 202.8 | 224.2 | 203.1 | 165.8 | 234.1 | 171.3 | 206.9 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 201.9 |  |  |  | 201.9 | 223.8 | 202.0 | 159.1 | 233.3 | 172.7 | 196.1 | top, top shield |  |
| 7 | Darrowshire Strongguard (14002) | 193.9 |  |  |  | 193.9 | 214.7 | 194.1 | 155.3 | 222.8 | 161.2 | 188.7 | top, top shield |  |
| 8 | Antique Bulwark (281637) | 192.4 |  |  |  | 192.4 | 213.1 | 192.6 | 152.3 | 220.2 | 161.1 | 184.9 | top, top shield |  |
| 9 | Observer's Shield (18485) | 187.9 |  |  |  | 187.9 | 219.3 | 186.5 | 155.8 | 214.0 | 153.7 | 184.0 | top, top shield |  |
| 10 | Sacred Protector (16998) | 192.7 |  |  |  | 192.7 | 212.8 | 192.9 | 158.0 | 218.4 | 153.8 | 186.1 | top, top shield |  |
| 11 | Skullflame Shield (1168) | 188.1 | 2.8 |  |  | 190.8 | 211.6 | 191.1 | 156.6 | 217.3 | 152.8 | 188.0 | top, top shield, guide |  |
| 12 | Raptorscale Bulwark (280014) | 188.2 |  |  |  | 188.2 | 206.8 | 188.7 | 152.6 | 216.2 | 158.7 | 185.8 | top |  |
| 13 | Rattlecage Buckler (14528) | 189.8 |  |  |  | 189.8 | 209.7 | 190.0 | 156.8 | 214.7 | 152.2 | 185.9 | top, top shield |  |
| 14 | Draconian Aegis of the Legion (22336) | 186.8 |  |  |  | 186.8 | 206.2 | 186.8 | 153.2 | 213.9 | 151.8 | 182.8 | top |  |
| 15 | Intricately Runed Shield (18696) | 183.3 |  |  |  | 183.3 | 202.6 | 183.5 | 150.4 | 212.9 | 157.0 | 189.1 | top, top shield |  |
| 16 | Avalanchion's Stony Hide (18673) | 185.8 |  |  |  | 185.8 | 205.3 | 186.2 | 151.6 | 212.3 | 152.3 | 184.4 | top |  |
| 17 | Bloodfur Bulwark (280063) | 193.5 |  |  |  | 193.5 | 210.5 | 193.7 | 146.1 | 212.3 | 162.4 | 180.2 | top, top shield |  |
| 18 | Crest of Supremacy (10835) | 187.8 |  |  |  | 187.8 | 205.8 | 187.7 | 148.7 | 212.1 | 157.2 | 180.8 | top |  |
| 19 | Husk of Nerub'enkan (13529) | 185.6 |  |  |  | 185.6 | 205.2 | 185.8 | 150.1 | 211.8 | 150.8 | 179.9 | top |  |
| 20 | Triumphant Shield of the Monkey (15687, suffix 614) | 190.3 |  |  |  | 190.3 | 207.1 | 190.1 | 150.2 | 211.1 | 153.7 | 182.1 | top |  |
| 21 | Argent Defender (13243) | 184.2 |  |  |  | 184.2 | 203.9 | 184.4 | 150.0 | 210.5 | 147.3 | 178.7 | top |  |
| 22 | Burrow Barricade (274418) | 185.3 |  |  |  | 185.3 | 205.2 | 185.7 | 150.8 | 210.4 | 146.4 | 177.8 | top |  |
| 23 | Masterwork Shield of Blocking (10271, suffix 1678) | 192.3 |  |  |  | 192.3 | 206.1 | 192.4 | 133.2 | 200.9 | 160.5 | 161.1 | top |  |
| 23 | Masterwork Shield of the Monkey (10271, suffix 612) | 189.1 |  |  |  | 189.1 | 205.7 | 188.8 | 149.2 | 209.9 | 152.9 | 181.1 | top |  |
| 24 | Hyperion Shield of Blocking (10367, suffix 1678) | 192.3 |  |  |  | 192.3 | 206.1 | 192.4 | 133.2 | 200.9 | 160.5 | 161.1 | top |  |
| 24 | Hyperion Shield of the Monkey (10367, suffix 612) | 189.1 |  |  |  | 189.1 | 205.7 | 188.8 | 149.2 | 209.9 | 152.9 | 181.1 | top |  |
| 25 | Exalted Shield of Blocking (14982, suffix 1677) | 192.3 |  |  |  | 192.3 | 206.1 | 192.4 | 133.2 | 200.9 | 160.5 | 161.1 | top |  |
| 25 | Exalted Shield of the Monkey (14982, suffix 612) | 189.1 |  |  |  | 189.1 | 205.7 | 188.8 | 149.2 | 209.9 | 152.9 | 181.1 | top |  |
| 27 | Barrier Shield (18499) | 186.8 |  |  |  | 186.8 | 203.3 | 186.8 | 140.9 | 208.4 | 162.6 | 179.8 | top, top shield |  |
| 29 | Mercurial Guard of Blocking (10158, suffix 1677) | 189.9 |  |  |  | 189.9 | 203.4 | 190.1 | 131.2 | 198.2 | 158.4 | 158.6 | top |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 31.3 |  |  |  | 31.3 | 30.6 | 30.9 | 20.6 | 26.3 | 23.5 | 24.6 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 31.3 |  |  |  | 31.3 | 30.6 | 30.9 | 20.6 | 26.3 | 23.5 | 24.6 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 31.3 |  |  |  | 31.3 | 30.6 | 30.9 | 20.6 | 26.3 | 23.5 | 24.6 | top held |  |
| 93 | Elegant Scepter of the Monkey (15940, suffix 611) | 28.4 |  |  |  | 28.4 | 27.8 | 28.1 | 18.7 | 23.9 | 21.4 | 22.3 | top held |  |
| 94 | Bonecaster's Star of the Monkey (15986, suffix 611) | 28.4 |  |  |  | 28.4 | 27.8 | 28.1 | 18.7 | 23.9 | 21.4 | 22.3 | top held |  |
| 95 | Astral Orb of the Monkey (15987, suffix 611) | 28.4 |  |  |  | 28.4 | 27.8 | 28.1 | 18.7 | 23.9 | 21.4 | 22.3 | top held |  |
| 96 | Resplendent Orb of the Monkey (15988, suffix 611) | 28.4 |  |  |  | 28.4 | 27.8 | 28.1 | 18.7 | 23.9 | 21.4 | 22.3 | top held |  |
| 97 | Tome of Knowledge (13385) | 27.9 |  |  |  | 27.9 | 27.6 | 27.7 | 20.4 | 24.4 | 22.3 | 23.1 | top held |  |
| 98 | Despair's End (278405) | 26.7 |  |  |  | 26.7 | 27.9 | 26.7 | 23.9 | 25.1 | 19.8 | 22.8 | top held |  |
| 99 | Insurgent's Manifesto (271932) | 25.6 |  |  |  | 25.6 | 26.9 | 25.6 | 21.9 | 23.8 | 17.6 | 20.9 | top held |  |
| 101 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 25.6 |  |  |  | 25.6 | 25.0 | 25.3 | 16.8 | 21.5 | 19.2 | 20.1 | top held |  |
| 106 | Arachnidian Branch of Agility (15985, suffix 212) | 22.6 |  |  |  | 22.6 | 20.4 | 22.0 | 12.3 | 17.6 | 19.3 | 18.0 | top held |  |
| 112 | Ancient Cornerstone Grimoire (17067) | 20.9 |  |  |  | 20.9 | 21.1 | 20.5 | 19.8 | 20.2 | 17.2 | 18.9 | top held, unvalued: unmodelled use |  |
| 120 | Book of the Dead (13353) | 15.6 |  |  |  | 15.6 | 16.1 | 15.5 | 14.4 | 15.1 | 11.6 | 13.3 | unvalued: unmodelled use |  |
| 127 | Furbolg Medicine Pouch (16768) | 12.3 |  |  |  | 12.3 | 13.2 | 12.4 | 9.8 | 11.2 | 7.5 | 9.4 | unvalued: unmodelled use |  |
| 153 | Testament of Hope (13315) | 2.1 |  |  |  | 2.1 | 2.0 | 2.0 | 2.2 | 2.4 | 2.2 | 2.2 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -21.8 |  |  |  | -21.8 | -19.6 | -21.4 | -10.6 | -15.8 | -18.4 | -17.0 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

