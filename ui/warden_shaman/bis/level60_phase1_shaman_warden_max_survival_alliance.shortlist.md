# Shortlist: shaman_warden_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7824e8d107d5f646cd05`, in 5m29s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.5% (above 8% hit), Defense 388.0 (below 440 Defense), miss+dodge+parry+block 65.1% (below uncrushable).

Final set: hit 10.5% (above 8% hit), Defense 407.0 (below 440 Defense), miss+dodge+parry+block 65.3% (below uncrushable).

Weights per point (the six largest):

- current: Parry 7.8953, Dodge 7.5405, Expertise 6.7169, MeleeHaste 6.1829, Crit 5.4582, Block -3.3011
- below 8% hit: Hit 14.5751, Dodge 8.9471, Parry 8.7183, Crit 5.1633, MeleeHaste 4.8816, Defense 2.0014
- above 8% hit: Parry 7.8953, Dodge 7.5405, Expertise 6.7169, MeleeHaste 6.1829, Crit 5.4582, Block -3.3011
- below 440 Defense: Parry 28.2429, Dodge 27.2816, Crit 6.3253, Block 5.8504, MeleeHaste 5.0694, Defense 4.1710
- above 440 Defense: Parry 15.1946, Dodge 14.6122, MeleeHaste 3.4315, Crit 2.7665, Defense 1.6488, Block 1.5824
- below uncrushable: Dodge 26.9524, Parry 26.4176, Block 14.4828, Expertise 8.2608, MeleeHaste 7.6568, Crit 4.4565
- above uncrushable: Dodge 27.4155, Parry 27.2418, Block 16.6506, MeleeHaste 6.6467, Expertise 6.3899, Crit 5.3270

## head (44 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 90.7 |  |  |  | 90.7 | 117.4 | 90.7 | 121.4 | 94.4 | 126.2 | 122.0 | top, current | yes |
| 2 | Mask of the Dreadmother (278936) | 84.7 |  |  |  | 84.7 | 92.8 | 84.7 | 125.6 | 91.0 | 125.8 | 112.7 | top |  |
| 3 | Roostkeeper's Visage (278273) | 87.0 |  |  |  | 87.0 | 87.0 | 87.0 | 116.1 | 87.4 | 118.2 | 98.5 | top |  |
| 4 | Howling Peak Helm (279515) | 86.6 |  |  |  | 86.6 | 93.1 | 86.6 | 112.6 | 89.4 | 116.6 | 111.8 | top |  |
| 5 | Helm of Narv (2245) | 86.9 |  |  |  | 86.9 | 94.6 | 86.9 | 108.8 | 95.5 | 111.9 | 100.8 | top, guide |  |
| 6 | Outlaw's Collar (279253) | 79.2 |  |  |  | 79.2 | 87.2 | 79.2 | 104.9 | 85.4 | 107.2 | 99.9 | top |  |
| 7 | Beaststalker's Cap (16677) | 74.1 |  |  | 6.7 | 80.8 | 87.4 | 80.8 | 101.8 | 86.9 | 105.2 | 99.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Dinofrill Casque (280019) | 79.4 |  |  |  | 79.4 | 85.1 | 79.4 | 99.6 | 82.7 | 100.0 | 92.5 | top, guide |  |
| 9 | Thaloruun, Crown of the Wild King (278488) | 75.2 |  |  |  | 75.2 | 74.0 | 75.2 | 93.6 | 67.8 | 99.5 | 95.7 | top |  |
| 10 | Spiritcaller Headdress (280963) | 77.4 |  |  | 1.0 | 78.4 | 98.1 | 78.4 | 83.1 | 83.6 | 83.4 | 68.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 11 | Mask of Festering Madness (278237) | 66.1 |  |  |  | 66.1 | 90.7 | 66.1 | 91.8 | 70.1 | 96.6 | 94.8 | top |  |
| 12 | Hood of Fractured Halls (278972) | 63.3 |  |  |  | 63.3 | 94.2 | 63.3 | 83.6 | 67.2 | 88.1 | 84.3 | top |  |
| 13 | Shapeshifter's Helm (270117) | 59.4 |  |  |  | 59.4 | 64.9 | 59.4 | 92.8 | 60.6 | 93.8 | 88.9 | top |  |
| 14 | Warbear Helm (252485) | 69.8 |  |  |  | 69.8 | 77.5 | 69.8 | 88.8 | 80.4 | 93.4 | 82.8 | top |  |
| 15 | Savage Gladiator Helm (11729) | 70.6 |  |  | 3.7 | 74.3 | 79.8 | 74.3 | 89.8 | 81.0 | 91.9 | 82.1 | top, guide |  |
| 16 | Spiritcaller Crown (280957) | 82.7 |  |  | 4.5 | 87.2 | 83.9 | 87.2 | 88.6 | 84.2 | 91.8 | 78.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Helm of the Murkwatch (278417) | 69.6 |  |  |  | 69.6 | 90.7 | 69.6 | 74.4 | 76.9 | 74.3 | 63.8 | top |  |
| 18 | Backwood Helm (18421) | 69.9 |  |  |  | 69.9 | 75.5 | 69.9 | 89.6 | 72.3 | 90.7 | 88.7 | top, guide |  |
| 19 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 67.8 |  |  |  | 67.8 | 73.5 | 67.8 | 87.7 | 72.3 | 90.2 | 84.3 | top |  |
| 20 | Shadowcraft Cap (16707) | 55.2 |  |  | 6.7 | 61.9 | 70.5 | 61.9 | 83.9 | 72.9 | 89.3 | 86.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Starsong Circlet (278457) | 56.1 |  |  |  | 56.1 | 88.2 | 56.1 | 61.1 | 63.4 | 62.9 | 50.7 | top |  |
| 22 | Black Dragonscale Helm (252605) | 67.2 |  |  |  | 67.2 | 68.9 | 67.2 | 84.3 | 59.4 | 84.3 | 86.5 | top |  |
| 23 | Masterwork Circlet of Agility (10272, suffix 370) | 54.5 |  |  |  | 54.5 | 58.9 | 54.5 | 77.9 | 52.3 | 80.4 | 83.1 | top |  |
| 23 | Masterwork Circlet of the Monkey (10272, suffix 635) | 65.4 |  |  |  | 65.4 | 70.7 | 65.4 | 84.2 | 69.4 | 86.4 | 80.7 | top |  |
| 24 | Mercurial Circlet of Agility (10160, suffix 369) | 53.2 |  |  |  | 53.2 | 57.4 | 53.2 | 75.7 | 50.9 | 78.1 | 80.6 | top |  |
| 24 | Mercurial Circlet of the Monkey (10160, suffix 635) | 64.9 |  |  |  | 64.9 | 70.3 | 64.9 | 83.8 | 69.1 | 86.1 | 80.4 | top |  |
| 26 | Helmet of Ten Storms (16947) | 81.4 |  |  |  | 81.4 | 82.8 | 81.4 | 84.7 | 82.4 | 82.0 | 74.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Dreamcaller's Visage (278206) | 69.8 |  |  |  | 69.8 | 74.8 | 69.8 | 75.6 | 82.4 | 79.1 | 65.8 | top |  |
| 32 | Spiritcaller Helmet (280951) | 66.6 |  |  | 0.3 | 67.0 | 72.4 | 67.0 | 71.7 | 80.0 | 74.9 | 65.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Face of The Five Thunders (227021) | 67.6 |  |  | 6.7 | 74.3 | 76.0 | 74.3 | 78.2 | 74.9 | 76.7 | 68.5 | top |  |
| 41 | Phantomspeaker Mask (278450) | 71.7 |  |  |  | 71.7 | 74.8 | 71.7 | 76.5 | 76.0 | 74.6 | 66.9 | top |  |
| 42 | Mask of the Unforgiven (13404) | 44.9 |  |  |  | 44.9 | 76.1 | 44.9 | 62.3 | 44.2 | 57.9 | 50.3 | top |  |
| 44 | Crown of Tyranny (13359) | 70.0 |  |  |  | 70.0 | 71.7 | 70.0 | 75.4 | 69.1 | 71.8 | 59.7 | top |  |
| 45 | Coif of The Five Thunders (227002) | 65.4 |  |  | 6.7 | 72.0 | 74.0 | 72.0 | 75.0 | 70.1 | 72.5 | 64.3 | top |  |
| 51 | Crown of The Five Thunders (227013) | 61.3 |  |  | 6.7 | 68.0 | 71.1 | 68.0 | 72.4 | 72.5 | 70.7 | 64.5 | top |  |
| 63 | Coif of Elements (16667) | 53.9 |  |  | 6.7 | 60.6 | 62.9 | 60.6 | 63.1 | 64.9 | 63.1 | 57.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Defias Enforcer's Mask (287019) | 45.0 |  |  |  | 45.0 | 41.4 | 45.0 | 46.2 | 43.7 | 51.3 | 41.0 | unvalued: set not in the sim |  |
| 106 | Dreadmist Mask (16698) | 31.8 |  |  | 6.7 | 38.5 | 42.0 | 38.5 | 41.8 | 46.2 | 44.1 | 39.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Wildheart Cowl (16720) | 30.7 |  |  | 7.1 | 37.8 | 41.5 | 37.8 | 40.4 | 45.9 | 42.4 | 39.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Crown (16693) | 27.8 |  |  | 6.7 | 34.5 | 38.1 | 34.5 | 37.5 | 42.6 | 40.0 | 36.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Magister's Crown (16686) | 28.7 |  |  | 6.7 | 35.4 | 36.1 | 35.4 | 36.7 | 36.6 | 37.7 | 33.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | The Postmaster's Band (13390) | 27.1 |  |  | 2.1 | 29.2 | 31.5 | 29.2 | 31.2 | 34.3 | 32.9 | 30.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | 6.4 | 5.8 | 5.8 | 5.1 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 38.9 |  |  |  | 38.9 | 43.9 | 38.9 | 74.1 | 51.3 | 73.7 | 65.7 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 26.3 |  |  |  | 26.3 | 30.0 | 26.3 | 66.6 | 32.2 | 65.5 | 65.0 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 27.2 |  |  |  | 27.2 | 31.0 | 27.2 | 56.0 | 26.0 | 56.2 | 56.1 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 31.2 |  |  |  | 31.2 | 36.7 | 31.2 | 49.6 | 35.3 | 54.4 | 54.5 | top, guide |  |
| 5 | Great Bear's Mark (278323) | 36.7 |  |  |  | 36.7 | 33.3 | 36.7 | 48.8 | 34.3 | 53.2 | 43.5 | top |  |
| 6 | Medallion of Grand Marshal Morris (13091) | 26.6 |  |  |  | 26.6 | 29.0 | 26.6 | 51.1 | 26.9 | 48.0 | 41.3 | top |  |
| 7 | Hunter's Trophy (278980) | 23.6 |  |  |  | 23.6 | 51.0 | 23.6 | 36.2 | 28.0 | 39.5 | 37.8 | top |  |
| 8 | Verek's Collar (11755) | 22.3 |  |  |  | 22.3 | 25.3 | 22.3 | 50.5 | 31.2 | 49.9 | 46.6 | top, guide |  |
| 9 | Locket of Forbidden Love (279498) | 35.5 |  |  |  | 35.5 | 31.8 | 35.5 | 44.5 | 28.5 | 49.0 | 46.8 | top |  |
| 10 | Prismatic Pendant of Eluding (12048, suffix 1772) | 16.0 |  |  |  | 16.0 | 19.1 | 16.0 | 43.3 | 23.3 | 44.7 | 46.9 | top |  |
| 10 | Prismatic Pendant of the Defender (12048, suffix 990423) | 22.6 |  |  |  | 22.6 | 25.0 | 22.6 | 34.5 | 26.1 | 34.0 | 28.0 | top |  |
| 11 | Jungle Necklace of Eluding (12046, suffix 1769) | 15.0 |  |  |  | 15.0 | 18.0 | 15.0 | 41.6 | 22.3 | 42.8 | 44.8 | top |  |
| 11 | Jungle Necklace of the Defender (12046, suffix 990424) | 21.5 |  |  |  | 21.5 | 23.8 | 21.5 | 33.1 | 24.6 | 32.6 | 26.9 | top |  |
| 12 | Sentinel's Medallion (19538) | 25.3 |  |  |  | 25.3 | 29.8 | 25.3 | 40.2 | 29.4 | 44.0 | 43.3 | top |  |
| 13 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 14.1 |  |  |  | 14.1 | 16.9 | 14.1 | 39.8 | 21.4 | 40.8 | 42.6 | top |  |
| 14 | Swamp Pendant of Eluding (12045, suffix 1768) | 14.1 |  |  |  | 14.1 | 16.9 | 14.1 | 39.8 | 21.4 | 40.8 | 42.6 | top |  |
| 15 | Horn of Ve'han (275736) | 20.6 |  |  |  | 20.6 | 41.8 | 20.6 | 34.3 | 23.2 | 33.3 | 27.6 | top |  |
| 16 | Arctic Pendant of Eluding (12044, suffix 1764) | 13.2 |  |  |  | 13.2 | 15.7 | 13.2 | 38.0 | 20.4 | 38.8 | 40.4 | top |  |
| 17 | Skywarden Pendant (278298) | 21.6 |  |  |  | 21.6 | 39.6 | 21.6 | 34.4 | 22.9 | 36.5 | 37.3 | top |  |
| 18 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 12.2 |  |  |  | 12.2 | 14.6 | 12.2 | 36.2 | 19.4 | 36.8 | 38.3 | top |  |
| 19 | Vermilion Necklace of Eluding (12027, suffix 1760) | 12.2 |  |  |  | 12.2 | 14.6 | 12.2 | 36.2 | 19.4 | 36.8 | 38.3 | top |  |
| 20 | Obsidian Pendant of Eluding (12035, suffix 1760) | 12.2 |  |  |  | 12.2 | 14.6 | 12.2 | 36.2 | 19.4 | 36.8 | 38.3 | top |  |
| 21 | Granite Necklace of Eluding (12036, suffix 1760) | 12.2 |  |  |  | 12.2 | 14.6 | 12.2 | 36.2 | 19.4 | 36.8 | 38.3 | top |  |
| 21 | Granite Necklace of the Defender (12036, suffix 990424) | 21.5 |  |  |  | 21.5 | 23.8 | 21.5 | 33.1 | 24.6 | 32.6 | 26.9 | top |  |
| 22 | Artifact Seeker's Pendant (277202) | 25.2 |  |  |  | 25.2 | 29.1 | 25.2 | 35.1 | 30.4 | 38.1 | 34.7 | top |  |
| 23 | Onyxia Tooth Pendant (18404) | 21.0 |  |  |  | 21.0 | 37.9 | 21.0 | 29.6 | 21.8 | 30.0 | 29.1 | top |  |
| 24 | Mark of Captivity (287024) | 23.2 |  |  |  | 23.2 | 25.9 | 23.2 | 37.1 | 26.0 | 36.2 | 30.2 | top |  |
| 30 | Gorget of Remorse (278475) | 27.5 |  |  |  | 27.5 | 29.1 | 27.5 | 27.1 | 22.9 | 33.4 | 25.9 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 13.7 |  |  |  | 13.7 | 31.3 | 13.7 | 17.0 | 20.7 | 18.7 | 14.6 | top |  |
| 32 | Whisperchain Amulet (278453) | 28.7 |  |  |  | 28.7 | 29.2 | 28.7 | 31.0 | 28.5 | 29.8 | 27.3 | top |  |
| 33 | Shockseed Amulet (278546) | 26.4 |  |  |  | 26.4 | 30.3 | 26.4 | 30.8 | 29.9 | 30.9 | 25.2 | top |  |
| 34 | Star of Mystaria (12103) | 8.6 |  |  |  | 8.6 | 29.5 | 8.6 | 10.3 | 13.3 | 11.8 | 10.1 | top |  |
| 35 | Nacreous Shell Necklace (22403) | 12.2 |  |  |  | 12.2 | 27.8 | 12.2 | 13.6 | 14.3 | 14.4 | 11.9 | top |  |
| 36 | Eskhandar's Collar (18205) | 21.1 |  |  | 2.1 | 23.2 | 25.2 | 23.2 | 26.7 | 24.7 | 25.9 | 22.5 | top |  |
| 37 | Umbrinoth's Heart (278913) | 18.6 |  |  |  | 18.6 | 22.1 | 18.6 | 21.7 | 26.4 | 24.0 | 20.9 | top |  |
| 38 | Beads of Ogre Might (22150) | 10.3 |  |  |  | 10.3 | 26.3 | 10.3 | 11.8 | 12.6 | 12.4 | 9.9 | top |  |
| 40 | Anastari Heirloom (18728) | 18.4 |  |  |  | 18.4 | 22.1 | 18.4 | 22.1 | 24.9 | 24.0 | 17.4 | top |  |
| 60 | Lei of Lilies (1315) | 9.1 |  |  |  | 9.1 | 13.0 | 9.1 | 12.2 | 18.3 | 14.4 | 12.4 | unvalued: unmodelled use |  |

## shoulder (40 of 1636 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 75.6 |  |  |  | 75.6 | 82.5 | 75.6 | 115.3 | 80.4 | 114.2 | 101.7 | top | yes |
| 2 | Theramore Epaulets (271956) | 76.4 |  |  |  | 76.4 | 82.1 | 76.4 | 102.4 | 75.4 | 103.6 | 102.2 | top, current |  |
| 3 | Highlander's Chain Pauldrons (20055) | 75.3 |  |  | 3.2 | 78.5 | 83.6 | 78.5 | 98.5 | 81.2 | 101.2 | 95.7 | top |  |
| 4 | Doomwarden Spaulders (278987) | 72.2 |  |  |  | 72.2 | 68.7 | 72.2 | 94.4 | 68.5 | 97.5 | 81.3 | top |  |
| 5 | Skullforged Pauldrons (278925) | 73.3 |  |  |  | 73.3 | 77.5 | 73.3 | 93.3 | 73.0 | 95.6 | 92.6 | top |  |
| 6 | Spaulders of the King's Hunt (278410) | 72.8 |  |  |  | 72.8 | 93.3 | 72.8 | 91.3 | 74.3 | 93.3 | 88.4 | top |  |
| 7 | Highlander's Leather Shoulders (20059) | 65.6 |  |  | 3.2 | 68.8 | 74.5 | 68.8 | 87.5 | 72.4 | 89.8 | 84.6 | top |  |
| 8 | Theramore Pauldrons (271955) | 59.5 |  |  |  | 59.5 | 65.8 | 59.5 | 85.7 | 60.4 | 88.5 | 88.8 | top |  |
| 9 | Highlander's Mail Pauldrons (20056) | 66.9 |  |  | 2.9 | 69.8 | 74.3 | 69.8 | 81.6 | 75.6 | 84.9 | 77.3 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 59.6 |  |  |  | 59.6 | 64.2 | 59.6 | 79.7 | 60.2 | 82.2 | 80.6 | top |  |
| 11 | Spiritcaller Spaulders (280956) | 72.7 |  |  | 4.5 | 77.2 | 71.1 | 77.2 | 76.7 | 70.8 | 80.9 | 69.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Highlander's Lizardhide Shoulders (20060) | 62.9 |  |  | 2.9 | 65.8 | 70.0 | 65.8 | 79.0 | 68.5 | 80.5 | 74.3 | top |  |
| 13 | Beaststalker's Mantle (16679) | 57.6 |  |  | 6.7 | 64.2 | 68.9 | 64.2 | 77.1 | 70.0 | 78.9 | 73.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Bone Golem Shoulders (18686) | 59.1 |  |  |  | 59.1 | 62.9 | 59.1 | 76.4 | 59.2 | 78.4 | 76.3 | top, guide |  |
| 15 | Pauldrons of the Hollow God (278431) | 55.0 |  |  |  | 55.0 | 76.8 | 55.0 | 56.2 | 53.7 | 54.4 | 47.7 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 43.8 |  |  | 6.7 | 50.5 | 58.7 | 50.5 | 71.0 | 53.1 | 74.7 | 74.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Golem Fitted Pauldrons (22212) | 58.5 |  |  |  | 58.5 | 62.6 | 58.5 | 72.8 | 62.0 | 74.4 | 68.4 | top |  |
| 18 | Demondash Spaulders (18320) | 57.4 |  |  |  | 57.4 | 61.5 | 57.4 | 72.1 | 59.9 | 73.6 | 68.8 | top |  |
| 19 | Spaulders of Lost Paths (278421) | 51.6 |  |  |  | 51.6 | 71.6 | 51.6 | 70.0 | 56.1 | 73.6 | 69.6 | top |  |
| 20 | Spiritcaller Mantle (280962) | 68.8 |  |  | 1.0 | 69.7 | 70.5 | 69.7 | 73.2 | 68.3 | 70.2 | 61.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Twin Fang Mantle (278660) | 53.8 |  |  |  | 53.8 | 65.8 | 53.8 | 68.7 | 57.4 | 72.1 | 67.7 | top |  |
| 22 | Wyrmtongue Shoulders (13358) | 46.4 |  |  |  | 46.4 | 52.0 | 46.4 | 67.9 | 49.3 | 71.9 | 71.4 | top |  |
| 23 | Pauldrons of The Five Thunders (227003) | 49.9 |  |  | 6.7 | 56.6 | 71.6 | 56.6 | 58.3 | 56.7 | 56.7 | 50.0 | top |  |
| 24 | Spiritcaller Spaulders (273934) | 63.5 |  |  | 4.5 | 68.0 | 62.5 | 68.0 | 67.5 | 62.2 | 71.3 | 61.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Gravesilk Mantle (278942) | 63.0 |  |  |  | 63.0 | 65.9 | 63.0 | 67.1 | 69.8 | 68.2 | 57.4 | top |  |
| 31 | Eternity Pauldrons (279255) | 56.5 |  |  |  | 56.5 | 61.4 | 56.5 | 61.8 | 67.3 | 62.1 | 53.2 | top |  |
| 32 | Spiritcaller Epaulets (280944) | 60.3 |  |  | 0.3 | 60.6 | 63.8 | 60.6 | 64.1 | 67.0 | 64.2 | 56.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Savage Gladiator Shoulders (277117) | 46.6 |  |  | 3.7 | 50.3 | 66.6 | 50.3 | 53.5 | 53.1 | 52.7 | 44.4 | top |  |
| 38 | Spaulders of The Five Thunders (227019) | 55.6 |  |  | 6.7 | 62.3 | 56.1 | 62.3 | 61.0 | 55.3 | 64.2 | 55.7 | top |  |
| 39 | Spiritcaller Mantle (276540) | 59.9 |  |  | 1.0 | 60.9 | 61.5 | 60.9 | 64.1 | 59.4 | 61.2 | 53.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 40 | Stormshroud Shoulders (15058) | 39.5 |  |  | 0.4 | 39.9 | 42.4 | 39.9 | 63.0 | 47.3 | 60.6 | 56.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 46 | Pauldrons of Elements (16669) | 48.6 |  |  | 6.7 | 55.3 | 58.4 | 55.3 | 58.3 | 59.6 | 58.5 | 50.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Spiritcaller Epaulets (273938) | 52.4 |  |  | 0.3 | 52.7 | 55.5 | 52.7 | 55.8 | 58.3 | 55.9 | 48.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Mantle of The Five Thunders (227011) | 46.8 |  |  | 6.7 | 53.4 | 55.8 | 53.4 | 56.0 | 58.2 | 55.6 | 49.8 | set partner |  |
| 92 | Wildheart Spaulders (16718) | 28.7 |  |  | 7.1 | 35.7 | 37.5 | 35.7 | 37.5 | 39.5 | 38.3 | 34.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mantle (16701) | 28.9 |  |  | 6.7 | 35.6 | 37.3 | 35.6 | 38.2 | 39.1 | 39.2 | 33.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defias Enforcer's Shoulderpads (276741) | 32.0 |  |  |  | 32.0 | 33.9 | 32.0 | 35.1 | 33.9 | 34.2 | 28.8 | unvalued: set not in the sim |  |
| 135 | Magister's Mantle (16689) | 20.8 |  |  | 6.7 | 27.5 | 27.7 | 27.5 | 28.1 | 27.7 | 28.6 | 26.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Devout Mantle (16695) | 16.2 |  |  | 6.7 | 22.8 | 24.1 | 22.8 | 23.6 | 25.7 | 24.7 | 23.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Twilight Cultist Mantle (20406) | 6.0 |  |  |  | 6.0 | 5.8 | 6.0 | 5.9 | 5.3 | 5.3 | 4.7 | unvalued: set not in the sim |  |

## back (47 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 37.4 |  |  |  | 37.4 | 43.2 | 37.4 | 73.3 | 47.4 | 76.4 | 76.8 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 42.9 |  |  |  | 42.9 | 34.4 | 42.9 | 56.3 | 33.0 | 61.6 | 51.6 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 33.2 |  |  |  | 33.2 | 57.1 | 33.2 | 50.7 | 36.9 | 54.5 | 53.8 | top |  |
| 4 | Regent's Veil (278550) | 38.0 |  |  |  | 38.0 | 56.3 | 38.0 | 51.8 | 44.1 | 51.8 | 42.1 | top |  |
| 5 | Phantom Commander Cloak (278259) | 27.9 |  |  |  | 27.9 | 32.4 | 27.9 | 47.4 | 27.9 | 51.2 | 55.1 | top |  |
| 6 | Redoubt Cloak (18495) | 34.6 |  |  |  | 34.6 | 37.7 | 34.6 | 53.9 | 38.0 | 52.2 | 43.4 | top, guide |  |
| 7 | Shroud of Bygone Thrones (278514) | 34.0 |  |  |  | 34.0 | 37.8 | 34.0 | 45.6 | 37.4 | 48.9 | 46.4 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 29.7 |  |  |  | 29.7 | 34.1 | 29.7 | 45.2 | 33.0 | 48.6 | 48.0 | top |  |
| 9 | Cloak of the Unerring (278412) | 29.1 |  |  |  | 29.1 | 47.0 | 29.1 | 37.7 | 32.9 | 40.0 | 36.6 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 34.4 |  |  |  | 34.4 | 38.0 | 34.4 | 44.2 | 38.7 | 46.2 | 41.8 | top, guide |  |
| 11 | Stalwart Cloak (272415) | 28.7 |  |  |  | 28.7 | 45.0 | 28.7 | 31.6 | 32.5 | 31.6 | 25.3 | top |  |
| 12 | Predator's Shroud (287044) | 29.7 |  |  |  | 29.7 | 33.7 | 29.7 | 40.4 | 34.5 | 42.9 | 39.2 | top |  |
| 13 | The Emperor's New Cape (11930) | 29.9 |  |  |  | 29.9 | 33.8 | 29.9 | 40.2 | 35.5 | 42.7 | 38.0 | top, guide |  |
| 14 | Cloak of Warding (18413) | 31.5 |  |  |  | 31.5 | 31.2 | 31.5 | 42.6 | 27.9 | 38.6 | 34.4 | top |  |
| 15 | Blisterbane Wrap (12552) | 25.0 |  |  |  | 25.0 | 27.5 | 25.0 | 37.5 | 24.8 | 40.0 | 42.2 | top |  |
| 16 | Eskhandar's Pelt (18204) | 23.4 |  |  | 2.1 | 25.5 | 41.5 | 25.5 | 28.5 | 25.8 | 27.0 | 23.8 | top |  |
| 17 | Astral Veil (278539) | 24.1 |  |  |  | 24.1 | 41.4 | 24.1 | 26.0 | 26.6 | 26.6 | 22.6 | top |  |
| 18 | Decayer's Drape (278270) | 22.3 |  |  |  | 22.3 | 41.4 | 22.3 | 25.0 | 27.0 | 26.6 | 20.1 | top |  |
| 19 | Bloodmoon Cloak (12967) | 30.1 |  |  |  | 30.1 | 32.4 | 30.1 | 40.0 | 34.8 | 40.1 | 32.9 | top |  |
| 20 | Cape of the Black Baron (13340) | 20.7 |  |  |  | 20.7 | 23.8 | 20.7 | 33.4 | 20.5 | 35.8 | 38.2 | top |  |
| 21 | Master's Cloak of Agility (10249, suffix 267) | 18.1 |  |  |  | 18.1 | 20.9 | 18.1 | 30.7 | 18.1 | 33.2 | 35.7 | top |  |
| 21 | Master's Cloak of the Defender (10249, suffix 990424) | 25.5 |  |  |  | 25.5 | 27.6 | 25.5 | 37.1 | 28.2 | 36.1 | 30.1 | top |  |
| 21 | Master's Cloak of the Monkey (10249, suffix 611) | 24.6 |  |  |  | 24.6 | 28.0 | 24.6 | 35.3 | 28.2 | 37.7 | 35.6 | top |  |
| 22 | Masterwork Cape of Agility (10267, suffix 267) | 18.1 |  |  |  | 18.1 | 20.9 | 18.1 | 30.7 | 18.1 | 33.2 | 35.7 | top |  |
| 22 | Masterwork Cape of the Defender (10267, suffix 990424) | 25.5 |  |  |  | 25.5 | 27.6 | 25.5 | 37.1 | 28.2 | 36.1 | 30.1 | top |  |
| 22 | Masterwork Cape of the Monkey (10267, suffix 611) | 24.6 |  |  |  | 24.6 | 28.0 | 24.6 | 35.3 | 28.2 | 37.7 | 35.6 | top |  |
| 23 | Supreme Cape of Agility (15437, suffix 267) | 18.1 |  |  |  | 18.1 | 20.9 | 18.1 | 30.7 | 18.1 | 33.2 | 35.7 | top |  |
| 23 | Supreme Cape of the Defender (15437, suffix 990424) | 25.5 |  |  |  | 25.5 | 27.6 | 25.5 | 37.1 | 28.2 | 36.1 | 30.1 | top |  |
| 23 | Supreme Cape of the Monkey (15437, suffix 611) | 24.6 |  |  |  | 24.6 | 28.0 | 24.6 | 35.3 | 28.2 | 37.7 | 35.6 | top |  |
| 24 | Adventurer's Cape of Agility (10258, suffix 267) | 18.1 |  |  |  | 18.1 | 20.9 | 18.1 | 30.7 | 18.1 | 33.2 | 35.7 | top |  |
| 24 | Adventurer's Cape of the Defender (10258, suffix 990424) | 25.5 |  |  |  | 25.5 | 27.6 | 25.5 | 37.1 | 28.2 | 36.1 | 30.1 | top |  |
| 24 | Adventurer's Cape of the Monkey (10258, suffix 609) | 23.5 |  |  |  | 23.5 | 26.7 | 23.5 | 33.9 | 26.7 | 36.2 | 34.5 | top |  |
| 25 | Dark Phantom Cape (13122) | 17.2 |  |  |  | 17.2 | 20.9 | 17.2 | 30.3 | 19.4 | 33.2 | 36.4 | top |  |
| 27 | Mercurial Cloak of Agility (10159, suffix 267) | 18.0 |  |  |  | 18.0 | 20.8 | 18.0 | 30.6 | 18.0 | 33.1 | 35.6 | top |  |
| 27 | Mercurial Cloak of the Monkey (10159, suffix 609) | 23.4 |  |  |  | 23.4 | 26.6 | 23.4 | 33.8 | 26.6 | 36.1 | 34.4 | top |  |
| 31 | Eternal Cloak of the Defender (14331, suffix 990244) | 24.0 |  |  |  | 24.0 | 26.0 | 24.0 | 35.4 | 26.3 | 34.3 | 28.7 | top |  |
| 34 | Cloak of Earth and Sky (279270) | 24.7 |  |  |  | 24.7 | 29.5 | 24.7 | 29.1 | 35.2 | 31.2 | 26.4 | top |  |
| 43 | Cloak of Wild Majesty (280205) | 31.4 |  |  |  | 31.4 | 30.3 | 31.4 | 31.3 | 30.8 | 33.8 | 30.7 | top |  |
| 46 | Cloak of the Honor Guard (20073) | 25.6 |  |  |  | 25.6 | 28.7 | 25.6 | 32.2 | 28.9 | 33.6 | 30.1 | top |  |
| 49 | Cloak of the Tidemistress (276737) | 24.6 |  |  |  | 24.6 | 33.6 | 24.6 | 27.3 | 28.3 | 27.5 | 21.9 | top |  |
| 50 | Drape of the Black Thorn (278215) | 29.1 |  |  |  | 29.1 | 31.3 | 29.1 | 33.0 | 30.8 | 31.9 | 27.2 | top |  |
| 51 | Fel Cape (279269) | 28.6 |  |  |  | 28.6 | 30.6 | 28.6 | 32.9 | 31.2 | 32.0 | 26.6 | top |  |
| 52 | Howler's Furs (272414) | 16.5 |  |  |  | 16.5 | 32.7 | 16.5 | 18.2 | 18.7 | 18.5 | 15.1 | top |  |
| 55 | Graverot Cape (11677) | 24.3 |  |  |  | 24.3 | 27.1 | 24.3 | 27.8 | 30.7 | 28.8 | 23.1 | top |  |
| 64 | Chromatic Cloak (18509) | 28.9 |  |  |  | 28.9 | 28.4 | 28.9 | 30.1 | 27.0 | 28.4 | 26.5 | top |  |
| 65 | Drape of the Black March (278917) | 27.2 |  |  |  | 27.2 | 27.8 | 27.2 | 30.1 | 25.1 | 27.6 | 25.5 | top |  |
| 66 | Phantasmal Cloak (18689) | 26.8 |  |  |  | 26.8 | 28.2 | 26.8 | 29.0 | 29.3 | 29.2 | 24.2 | top |  |

## chest (48 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 107.4 |  |  |  | 107.4 | 113.4 | 107.4 | 135.1 | 105.9 | 135.3 | 130.0 | top, current | yes |
| 2 | Warhide Vest (278973) | 102.2 |  |  |  | 102.2 | 108.7 | 102.2 | 129.9 | 104.0 | 133.2 | 127.3 | top |  |
| 3 | Dreambound Husk (278429) | 87.7 |  |  |  | 87.7 | 94.8 | 87.7 | 130.7 | 90.1 | 129.3 | 117.3 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 97.6 |  |  |  | 97.6 | 102.5 | 97.6 | 114.2 | 99.0 | 113.2 | 107.6 | top |  |
| 5 | Wildfang Chainmail (278544) | 89.6 |  |  |  | 89.6 | 109.0 | 89.6 | 111.4 | 90.0 | 113.4 | 108.0 | top |  |
| 6 | Tunic of the Restless (278449) | 79.2 |  |  |  | 79.2 | 105.2 | 79.2 | 108.1 | 82.9 | 113.2 | 111.3 | top |  |
| 7 | Beaststalker's Tunic (16674) | 79.9 |  |  | 6.7 | 86.6 | 92.5 | 86.6 | 107.4 | 90.2 | 110.2 | 105.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Breastplate of Bloodthirst (12757) | 72.9 |  |  |  | 72.9 | 95.9 | 72.9 | 101.8 | 78.8 | 107.6 | 104.2 | top |  |
| 9 | Scarletfang Vest (278935) | 64.1 |  |  |  | 64.1 | 92.4 | 64.1 | 92.8 | 55.3 | 102.9 | 106.1 | top |  |
| 10 | Savage Gladiator Chain (11726) | 83.1 |  |  | 3.7 | 86.8 | 90.8 | 86.8 | 103.5 | 85.4 | 101.7 | 95.6 | top, guide |  |
| 11 | Ritualforged Breastplate (280210) | 85.3 |  |  |  | 85.3 | 101.5 | 85.3 | 88.9 | 86.6 | 87.2 | 75.3 | top |  |
| 12 | Dawn Armor (252483) | 59.4 |  |  |  | 59.4 | 80.2 | 59.4 | 91.4 | 55.7 | 94.7 | 100.8 | top |  |
| 13 | Ogre Forged Hauberk (18530) | 80.2 |  |  |  | 80.2 | 84.3 | 80.2 | 100.1 | 78.1 | 100.0 | 96.5 | top, guide |  |
| 14 | Spiritcaller Armor (280955) | 91.3 |  |  | 4.5 | 95.8 | 97.0 | 95.8 | 99.9 | 93.8 | 96.8 | 85.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Furbolg Rib Protector (280084) | 70.5 |  |  |  | 70.5 | 97.3 | 70.5 | 90.2 | 72.8 | 92.0 | 87.1 | top, guide |  |
| 16 | Masterwork Breastplate of Agility (10266, suffix 371) | 63.0 |  |  |  | 63.0 | 67.3 | 63.0 | 87.1 | 59.9 | 89.1 | 91.2 | top |  |
| 16 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 75.0 |  |  |  | 75.0 | 80.3 | 75.0 | 94.8 | 78.6 | 96.5 | 89.9 | top |  |
| 17 | Triumphant Chestpiece of Agility (15680, suffix 371) | 63.0 |  |  |  | 63.0 | 67.3 | 63.0 | 87.1 | 59.9 | 89.1 | 91.2 | top |  |
| 17 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 75.0 |  |  |  | 75.0 | 80.3 | 75.0 | 94.8 | 78.6 | 96.5 | 89.9 | top |  |
| 18 | Songbird Blouse (13378) | 67.3 |  |  |  | 67.3 | 73.2 | 67.3 | 96.5 | 72.0 | 96.5 | 86.0 | top |  |
| 19 | Mercurial Breastplate of Agility (10157, suffix 371) | 62.5 |  |  |  | 62.5 | 66.8 | 62.5 | 86.6 | 59.5 | 88.6 | 90.8 | top |  |
| 19 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 74.4 |  |  |  | 74.4 | 79.8 | 74.4 | 94.2 | 78.1 | 96.1 | 89.5 | top |  |
| 20 | Blightbark Hauberk (278251) | 69.6 |  |  |  | 69.6 | 95.7 | 69.6 | 73.0 | 75.0 | 71.8 | 63.4 | top |  |
| 21 | Scales of the Devourer (282027) | 78.6 |  |  |  | 78.6 | 83.1 | 78.6 | 94.0 | 81.2 | 95.0 | 87.6 | top |  |
| 22 | Royal Decorated Armor (11820) | 77.9 |  |  |  | 77.9 | 83.2 | 77.9 | 93.4 | 83.8 | 94.7 | 84.3 | top |  |
| 23 | Spiritcaller Embrace (280961) | 88.7 |  |  | 1.0 | 89.6 | 92.2 | 89.6 | 94.5 | 92.1 | 91.7 | 81.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Chain of the Dark Elder (278314) | 77.9 |  |  |  | 77.9 | 80.1 | 77.9 | 93.1 | 72.1 | 93.6 | 93.1 | top |  |
| 25 | Shadowcraft Tunic (16721) | 55.4 |  |  | 6.7 | 62.1 | 82.0 | 62.1 | 87.5 | 70.1 | 92.9 | 92.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Magnificent Breastplate of Agility (15669, suffix 370) | 60.5 |  |  |  | 60.5 | 64.7 | 60.5 | 83.8 | 57.6 | 85.7 | 87.8 | top |  |
| 27 | Impenetrable Breastplate of Agility (15660, suffix 370) | 60.0 |  |  |  | 60.0 | 64.2 | 60.0 | 83.2 | 57.1 | 85.3 | 87.4 | top |  |
| 28 | Bloodmail Hauberk (14611) | 66.2 |  |  | 2.3 | 68.4 | 71.7 | 68.4 | 90.9 | 79.5 | 91.1 | 82.6 | top |  |
| 29 | Spiritcaller Breastplate (280950) | 81.5 |  |  | 0.3 | 81.9 | 86.2 | 81.9 | 86.6 | 90.5 | 86.6 | 75.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Vest of the Lightless Sky (278509) | 67.3 |  |  |  | 67.3 | 86.9 | 67.3 | 86.9 | 66.7 | 87.6 | 85.1 | top |  |
| 35 | Chain of The Five Thunders (227024) | 76.9 |  |  | 6.7 | 83.6 | 84.5 | 83.6 | 87.3 | 81.6 | 83.9 | 75.1 | top |  |
| 42 | Breastplate of the Drowned Moon (278931) | 79.3 |  |  |  | 79.3 | 78.7 | 79.3 | 82.0 | 73.4 | 76.5 | 69.3 | top |  |
| 44 | Vest of The Five Thunders (227004) | 68.4 |  |  | 6.7 | 75.0 | 80.2 | 75.0 | 78.5 | 80.7 | 78.9 | 68.2 | top |  |
| 45 | Tunic of The Five Thunders (227016) | 69.1 |  |  | 6.7 | 75.7 | 78.5 | 75.7 | 80.1 | 79.1 | 77.5 | 70.4 | top |  |
| 53 | Defias Enforcer's Chest (287020) | 52.1 |  |  |  | 52.1 | 57.8 | 52.1 | 73.0 | 54.8 | 77.0 | 75.8 | unvalued: set not in the sim |  |
| 60 | Vest of Elements (16666) | 65.4 |  |  | 6.7 | 72.0 | 73.7 | 72.0 | 74.3 | 72.4 | 72.7 | 63.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Stormshroud Armor (15056) | 35.3 |  |  | 0.4 | 35.7 | 35.9 | 35.7 | 56.9 | 35.6 | 51.2 | 51.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 101 | Dragonscale Breastplate (8367) | 54.9 |  |  |  | 54.9 | 51.9 | 54.9 | 52.7 | 51.2 | 51.0 | 47.0 | unvalued: unmodelled use |  |
| 103 | Dreadmist Robe (16700) | 37.6 |  |  | 6.7 | 44.3 | 50.2 | 44.3 | 49.2 | 54.5 | 52.4 | 43.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Wildheart Vest (16706) | 36.0 |  |  | 7.1 | 43.1 | 47.1 | 43.1 | 46.3 | 52.0 | 48.0 | 43.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Cadaverous Armor (14637) | 38.8 |  |  | 0.4 | 39.2 | 41.8 | 39.2 | 51.0 | 43.9 | 50.0 | 44.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 147 | Devout Robe (16690) | 29.7 |  |  | 6.7 | 36.4 | 39.9 | 36.4 | 39.4 | 44.3 | 41.6 | 37.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | The Postmaster's Tunic (13388) | 31.8 |  |  | 2.1 | 33.9 | 36.8 | 33.9 | 36.7 | 40.2 | 38.4 | 34.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 177 | Magister's Robes (16688) | 28.1 |  |  | 6.7 | 34.8 | 36.5 | 34.8 | 36.4 | 38.4 | 37.8 | 34.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | 7.8 | 7.1 | 7.1 | 6.3 | unvalued: set not in the sim |  |

## wrist (43 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 55.4 |  |  |  | 55.4 | 74.5 | 55.4 | 73.5 | 57.4 | 76.4 | 73.8 | top, current | yes |
| 2 | Astral Bindings (278300) | 48.6 |  |  |  | 48.6 | 45.9 | 48.6 | 63.5 | 46.4 | 66.4 | 54.9 | top |  |
| 3 | Nightwarden Bindings (278977) | 38.7 |  |  |  | 38.7 | 65.5 | 38.7 | 56.9 | 41.9 | 60.5 | 59.6 | top |  |
| 4 | Beaststalker's Bindings (16681) | 38.3 |  |  | 6.7 | 45.0 | 48.6 | 45.0 | 59.3 | 46.7 | 61.3 | 59.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Destructive Bindings (278948) | 43.7 |  |  |  | 43.7 | 59.8 | 43.7 | 52.6 | 40.7 | 56.5 | 54.5 | top |  |
| 6 | Forest Stalker's Bracers (19587) | 38.1 |  |  |  | 38.1 | 42.9 | 38.1 | 55.9 | 40.4 | 59.6 | 59.6 | top |  |
| 7 | Sky-Shorn Bracers (278473) | 43.5 |  |  |  | 43.5 | 46.2 | 43.5 | 56.7 | 42.8 | 58.4 | 57.6 | top |  |
| 8 | Magistrate's Cuffs (18726) | 37.5 |  |  |  | 37.5 | 40.5 | 37.5 | 56.8 | 40.6 | 54.7 | 45.7 | top |  |
| 9 | Stillwind's Bindings (278502) | 36.4 |  |  |  | 36.4 | 55.3 | 36.4 | 51.4 | 39.8 | 54.3 | 52.2 | top |  |
| 10 | Bands of the Abyss (278435) | 35.8 |  |  |  | 35.8 | 40.3 | 35.8 | 51.9 | 38.1 | 54.9 | 54.4 | top |  |
| 11 | Shadowcraft Bracers (16710) | 29.2 |  |  | 6.7 | 35.9 | 39.7 | 35.9 | 50.1 | 38.2 | 52.9 | 52.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Forest Stalker's Bracers (19589) | 33.5 |  |  |  | 33.5 | 37.8 | 33.5 | 49.4 | 35.6 | 52.7 | 52.8 | top |  |
| 13 | Bracers of Unending Watch (278978) | 50.2 |  |  |  | 50.2 | 46.8 | 50.2 | 49.0 | 44.5 | 50.0 | 44.6 | top |  |
| 14 | Rubicund Armguards (11679) | 38.7 |  |  |  | 38.7 | 41.9 | 38.7 | 48.3 | 42.3 | 49.7 | 44.8 | top, guide |  |
| 15 | Malefic Bracers (18700) | 34.8 |  |  |  | 34.8 | 38.5 | 34.8 | 47.9 | 39.6 | 49.0 | 42.8 | top |  |
| 16 | Marksman Bands (18296) | 35.3 |  |  |  | 35.3 | 38.3 | 35.3 | 47.0 | 37.0 | 48.5 | 46.5 | top |  |
| 17 | Pyremail Wristguards of Agility (11765, suffix 267) | 29.3 |  |  |  | 29.3 | 31.7 | 29.3 | 41.8 | 28.4 | 43.4 | 44.6 | top |  |
| 17 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 35.9 |  |  |  | 35.9 | 38.8 | 35.9 | 46.3 | 38.5 | 47.9 | 44.5 | top |  |
| 18 | Masterwork Bracers of Agility (10265, suffix 267) | 29.0 |  |  |  | 29.0 | 31.4 | 29.0 | 41.5 | 27.8 | 42.9 | 44.3 | top |  |
| 18 | Masterwork Bracers of the Monkey (10265, suffix 611) | 35.6 |  |  |  | 35.6 | 38.5 | 35.6 | 46.0 | 37.9 | 47.4 | 44.3 | top |  |
| 19 | Triumphant Bracers of Agility (15679, suffix 267) | 28.8 |  |  |  | 28.8 | 31.2 | 28.8 | 41.3 | 27.6 | 42.7 | 44.2 | top |  |
| 19 | Triumphant Bracers of the Monkey (15679, suffix 611) | 35.4 |  |  |  | 35.4 | 38.3 | 35.4 | 45.8 | 37.7 | 47.2 | 44.1 | top |  |
| 20 | Slashclaw Bracers (13211) | 29.1 |  |  |  | 29.1 | 46.9 | 29.1 | 36.9 | 33.5 | 38.1 | 36.3 | top, guide |  |
| 21 | Time-Forgotten Bindings (287041) | 29.9 |  |  |  | 29.9 | 46.7 | 29.9 | 32.8 | 34.8 | 32.9 | 27.2 | top |  |
| 22 | Bracers of Elsewhere (278943) | 42.3 |  |  |  | 42.3 | 46.5 | 42.3 | 45.2 | 46.0 | 45.8 | 36.9 | top |  |
| 23 | Blackmaw Bindings (287030) | 30.7 |  |  |  | 30.7 | 33.8 | 30.7 | 42.8 | 31.6 | 44.4 | 46.2 | top |  |
| 24 | Vambraces of Echoing Stone (279494) | 43.8 |  |  |  | 43.8 | 43.9 | 43.8 | 46.0 | 41.3 | 42.9 | 38.8 | top |  |
| 27 | Satyrhide Armbands (270125) | 30.6 |  |  |  | 30.6 | 32.5 | 30.6 | 42.0 | 28.8 | 43.4 | 44.7 | top |  |
| 29 | Snowdrift Bindings (278321) | 42.4 |  |  |  | 42.4 | 43.0 | 42.4 | 44.6 | 42.2 | 43.4 | 37.8 | top |  |
| 30 | Bracers of Natural Order (278458) | 42.2 |  |  |  | 42.2 | 43.4 | 42.2 | 44.3 | 43.5 | 44.2 | 38.1 | top |  |
| 31 | Bands of The Five Thunders (227017) | 35.0 |  |  | 6.7 | 41.7 | 42.6 | 41.7 | 43.5 | 42.8 | 43.2 | 38.0 | top |  |
| 33 | Blackmist Armguards (12966) | 27.9 |  |  |  | 27.9 | 43.4 | 27.9 | 29.6 | 30.1 | 29.8 | 25.4 | top |  |
| 34 | Tranquil Wristguards (279256) | 40.4 |  |  |  | 40.4 | 42.0 | 40.4 | 43.0 | 42.7 | 43.2 | 36.5 | top, guide |  |
| 39 | Bindings of The Five Thunders (227001) | 33.4 |  |  | 6.7 | 40.1 | 42.4 | 40.1 | 41.8 | 41.9 | 42.0 | 35.7 | top |  |
| 42 | Stormroot Bindings (278213) | 37.8 |  |  |  | 37.8 | 39.5 | 37.8 | 39.8 | 41.0 | 39.7 | 34.8 | top |  |
| 43 | Demon Howl Wristguards (18394) | 36.6 |  |  |  | 36.6 | 38.8 | 36.6 | 40.1 | 41.0 | 40.0 | 32.3 | top |  |
| 46 | Spiritbound Wristguards (278257) | 34.1 |  |  |  | 34.1 | 37.1 | 34.1 | 36.7 | 40.6 | 37.3 | 33.4 | top |  |
| 48 | Bracers of The Five Thunders (227009) | 28.8 |  |  | 6.7 | 35.5 | 37.6 | 35.5 | 37.4 | 40.0 | 37.7 | 34.3 | set partner |  |
| 59 | Bindings of Elements (16671) | 25.0 |  |  | 6.7 | 31.7 | 37.9 | 31.7 | 33.4 | 35.8 | 33.6 | 30.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Bracers (16703) | 18.1 |  |  | 6.7 | 24.8 | 26.8 | 24.8 | 27.0 | 29.3 | 28.2 | 25.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Bracers (16697) | 13.3 |  |  | 6.7 | 19.9 | 22.3 | 19.9 | 21.8 | 25.3 | 23.2 | 21.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Magister's Bindings (16683) | 14.2 |  |  | 6.7 | 20.9 | 23.6 | 20.9 | 22.5 | 25.1 | 24.2 | 21.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Wildheart Bracers (16714) | 13.0 |  |  | 7.1 | 20.1 | 19.6 | 20.1 | 19.6 | 18.3 | 19.4 | 18.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (50 of 1766 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 68.1 |  |  |  | 68.1 | 59.1 | 68.1 | 89.2 | 55.4 | 97.8 | 87.5 | top, current | yes |
| 2 | Felclaw Gauntlets (278655) | 70.3 |  |  |  | 70.3 | 75.6 | 70.3 | 91.5 | 72.5 | 94.5 | 90.7 | top |  |
| 3 | Mourning Handguards (279257) | 70.1 |  |  |  | 70.1 | 75.7 | 70.1 | 91.1 | 73.6 | 94.5 | 89.6 | top, guide |  |
| 4 | Mooncrusher Handguards (278924) | 70.9 |  |  |  | 70.9 | 67.4 | 70.9 | 90.5 | 67.0 | 93.0 | 77.9 | top |  |
| 5 | Theramore Gloves (271948) | 57.2 |  |  |  | 57.2 | 64.6 | 57.2 | 83.3 | 62.0 | 88.9 | 87.5 | top |  |
| 6 | Longwatch Handguards (278205) | 60.7 |  |  |  | 60.7 | 64.4 | 60.7 | 83.7 | 55.2 | 84.8 | 88.4 | top |  |
| 7 | Quickdraw Gloves (18377) | 50.6 |  |  |  | 50.6 | 54.8 | 50.6 | 85.1 | 54.6 | 84.1 | 78.4 | top |  |
| 8 | Gloves of Bitter Service (278464) | 59.0 |  |  |  | 59.0 | 73.0 | 59.0 | 82.7 | 54.8 | 83.1 | 70.8 | top |  |
| 9 | Gauntlets of Deftness (22410) | 61.4 |  |  |  | 61.4 | 65.7 | 61.4 | 80.0 | 62.1 | 81.9 | 79.4 | top, guide |  |
| 10 | Gloves of Stolen Divinity (280209) | 56.2 |  |  |  | 56.2 | 61.8 | 56.2 | 78.3 | 56.9 | 80.7 | 80.2 | top |  |
| 11 | Legionmaster's Handgrips (278988) | 57.8 |  |  |  | 57.8 | 78.5 | 57.8 | 61.7 | 58.1 | 59.0 | 50.2 | top |  |
| 12 | Spiritcaller Grips (280952) | 57.3 |  |  | 4.5 | 61.8 | 77.7 | 61.8 | 64.2 | 62.9 | 63.8 | 55.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Thunderwake Handguards (278510) | 54.8 |  |  |  | 54.8 | 77.0 | 54.8 | 58.2 | 57.9 | 57.4 | 48.4 | top |  |
| 14 | Desertstalkers's Gauntlets (20713) | 58.1 |  |  |  | 58.1 | 62.5 | 58.1 | 74.3 | 60.9 | 76.7 | 72.2 | top |  |
| 15 | Godhunter Grips (278390) | 52.1 |  |  |  | 52.1 | 65.3 | 52.1 | 71.4 | 56.4 | 75.6 | 72.6 | top |  |
| 16 | Theramore Gloves (271949) | 48.3 |  |  |  | 48.3 | 54.5 | 48.3 | 70.4 | 52.1 | 75.0 | 74.1 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 52.0 |  |  |  | 52.0 | 55.6 | 52.0 | 73.7 | 53.3 | 74.5 | 70.6 | top |  |
| 18 | Voone's Vice Grips (13963) | 48.1 |  |  |  | 48.1 | 73.2 | 48.1 | 58.7 | 51.4 | 59.5 | 53.7 | top, guide |  |
| 19 | Spiritcaller Gloves (280958) | 53.8 |  |  | 1.0 | 54.8 | 72.5 | 54.8 | 58.1 | 61.2 | 58.5 | 51.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Beaststalker's Gloves (16676) | 47.8 |  |  | 6.7 | 54.5 | 59.3 | 54.5 | 68.6 | 59.2 | 71.1 | 69.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Scalegut Clenchers (275616) | 54.8 |  |  |  | 54.8 | 59.1 | 54.8 | 67.8 | 59.5 | 69.6 | 62.6 | top, guide |  |
| 22 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 51.1 |  |  |  | 51.1 | 55.5 | 51.1 | 66.7 | 54.4 | 68.7 | 64.5 | top |  |
| 23 | Songwood Grasps (278941) | 43.0 |  |  |  | 43.0 | 68.5 | 43.0 | 42.6 | 39.6 | 43.9 | 39.1 | top |  |
| 24 | Spiritcaller Grips (273933) | 49.6 |  |  | 4.5 | 54.1 | 68.3 | 54.1 | 56.2 | 55.1 | 55.8 | 48.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Albinofur Grips (280026) | 55.3 |  | -4.8 |  | 50.5 | 54.8 | 50.5 | 64.3 | 54.8 | 65.8 | 59.4 | top |  |
| 26 | Theramore Handguards (271950) | 63.4 |  |  |  | 63.4 | 63.9 | 63.4 | 65.6 | 63.6 | 63.9 | 55.1 | top |  |
| 27 | Masterwork Gauntlets of Agility (10268, suffix 363) | 41.3 |  |  |  | 41.3 | 44.6 | 41.3 | 58.9 | 39.6 | 60.7 | 62.7 | top |  |
| 27 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 49.4 |  |  |  | 49.4 | 53.4 | 49.4 | 63.8 | 52.2 | 65.5 | 61.5 | top |  |
| 28 | Triumphant Gauntlets of Agility (15682, suffix 363) | 41.3 |  |  |  | 41.3 | 44.6 | 41.3 | 58.9 | 39.6 | 60.7 | 62.7 | top |  |
| 28 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 49.4 |  |  |  | 49.4 | 53.4 | 49.4 | 63.8 | 52.2 | 65.5 | 61.5 | top |  |
| 29 | Gauntlets of The Five Thunders (227006) | 41.8 |  |  | 6.7 | 48.5 | 65.2 | 48.5 | 51.0 | 52.9 | 51.0 | 45.5 | top |  |
| 30 | Savage Gladiator Grips (11730) | 49.9 |  |  | 3.7 | 53.6 | 56.6 | 53.6 | 63.7 | 55.9 | 65.0 | 59.8 | top |  |
| 32 | Vaelorian's Clutches (278264) | 43.7 |  |  |  | 43.7 | 48.4 | 43.7 | 60.4 | 46.9 | 63.8 | 61.7 | top |  |
| 33 | Skyfury Gauntlets (20133) | 48.4 |  |  |  | 48.4 | 63.7 | 48.4 | 51.6 | 47.3 | 48.2 | 42.3 | top |  |
| 34 | Spiritcaller Gloves (276539) | 46.8 |  |  | 1.0 | 47.8 | 63.6 | 47.8 | 50.7 | 53.3 | 51.0 | 44.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Soulwake Gauntlets (278438) | 57.6 |  |  |  | 57.6 | 61.2 | 57.6 | 62.8 | 63.4 | 61.4 | 54.3 | top |  |
| 36 | Starbreaker Gauntlets (278496) | 60.6 |  |  |  | 60.6 | 61.2 | 60.6 | 63.0 | 57.0 | 60.0 | 54.6 | top |  |
| 39 | Shadowcraft Gloves (16712) | 35.6 |  |  | 6.7 | 42.3 | 48.0 | 42.3 | 56.9 | 49.1 | 60.6 | 59.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Spiritcaller Gauntlets (280949) | 57.3 |  |  | 0.3 | 57.6 | 58.6 | 57.6 | 59.9 | 58.7 | 59.4 | 50.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Fists of The Five Thunders (227022) | 46.5 |  |  | 6.7 | 53.2 | 53.6 | 53.2 | 55.7 | 50.9 | 53.0 | 48.2 | set partner |  |
| 64 | Spiritcaller Gauntlets (273937) | 49.7 |  |  | 0.3 | 50.0 | 50.9 | 50.0 | 52.0 | 51.0 | 51.6 | 44.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 71 | Grasp of The Five Thunders (227014) | 37.0 |  |  | 6.7 | 43.7 | 46.9 | 43.7 | 46.3 | 50.7 | 46.8 | 43.0 | set partner |  |
| 72 | Gauntlets of Elements (16672) | 28.8 |  |  | 6.7 | 35.4 | 50.6 | 35.4 | 36.7 | 39.7 | 36.5 | 34.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Bloodmail Gauntlets (14615) | 44.7 |  |  | 2.3 | 47.0 | 47.4 | 47.0 | 49.5 | 44.7 | 46.9 | 42.1 | set partner |  |
| 97 | Dreadmist Wraps (16705) | 20.2 |  |  | 6.7 | 26.8 | 45.2 | 26.8 | 30.2 | 35.6 | 32.3 | 28.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Stormshroud Gloves (21278) | 16.7 |  |  | 0.4 | 17.2 | 31.0 | 17.2 | 17.8 | 13.2 | 14.9 | 14.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 135 | Magister's Gloves (16684) | 17.6 |  |  | 6.7 | 24.3 | 27.2 | 24.3 | 26.5 | 31.0 | 28.3 | 26.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Cadaverous Gloves (14640) | 28.6 |  |  | 0.4 | 29.1 | 30.7 | 29.1 | 30.9 | 30.4 | 30.2 | 25.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 138 | Devout Gloves (16692) | 16.0 |  |  | 6.7 | 22.7 | 26.1 | 22.7 | 25.1 | 30.7 | 27.1 | 25.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Gloves (16717) | 11.3 |  |  | 7.1 | 18.4 | 21.0 | 18.4 | 19.2 | 24.3 | 20.3 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (45 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 78.1 |  |  |  | 78.1 | 86.7 | 78.1 | 130.9 | 80.2 | 131.6 | 125.0 | top, current | yes |
| 2 | Darklash Girdle (278951) | 73.2 |  |  |  | 73.2 | 78.2 | 73.2 | 95.2 | 72.9 | 96.7 | 94.0 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 57.8 |  |  |  | 57.8 | 63.6 | 57.8 | 94.3 | 67.5 | 96.2 | 93.6 | top, guide |  |
| 4 | Belt of Endless Marches (278256) | 61.9 |  |  |  | 61.9 | 68.4 | 61.9 | 86.3 | 65.0 | 90.8 | 91.7 | top |  |
| 5 | Veilpiercer Girdle (280070) | 47.9 |  |  |  | 47.9 | 53.4 | 47.9 | 78.5 | 52.7 | 77.5 | 70.5 | top |  |
| 6 | Lover's Guile (278965) | 52.4 |  |  |  | 52.4 | 76.3 | 52.4 | 73.7 | 57.4 | 78.2 | 75.4 | top |  |
| 7 | Vosh'gajin's Strand (13962) | 40.8 |  |  |  | 40.8 | 43.2 | 40.8 | 76.4 | 45.0 | 71.5 | 67.2 | top |  |
| 8 | Warbelt of the Wildlord (279497) | 58.9 |  |  |  | 58.9 | 72.6 | 58.9 | 62.2 | 61.3 | 62.2 | 53.3 | top |  |
| 9 | Waistband of Ala'ro (278320) | 55.3 |  |  |  | 55.3 | 71.7 | 55.3 | 58.8 | 58.7 | 58.3 | 49.2 | top |  |
| 10 | Scalegut Belt (275617) | 53.2 |  |  |  | 53.2 | 57.9 | 53.2 | 68.4 | 57.6 | 70.9 | 65.3 | top, guide |  |
| 11 | Moonsplitter Cord (278308) | 42.5 |  |  |  | 42.5 | 60.8 | 42.5 | 63.2 | 38.6 | 65.2 | 69.7 | top |  |
| 12 | Sash of the Grand Hunt (22207) | 51.8 |  |  |  | 51.8 | 56.0 | 51.8 | 67.1 | 54.8 | 69.4 | 65.3 | top |  |
| 13 | Dinosaur Hide Belt (287040) | 51.8 |  |  |  | 51.8 | 56.2 | 51.8 | 65.7 | 56.6 | 67.5 | 61.4 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 43.5 |  |  |  | 43.5 | 46.7 | 43.5 | 67.2 | 45.5 | 64.4 | 54.7 | top |  |
| 15 | Bloodmail Belt (14614) | 49.2 |  |  | 2.3 | 51.5 | 54.8 | 51.5 | 63.6 | 52.9 | 65.4 | 61.9 | top |  |
| 16 | Belt of the Trickster (22325) | 40.7 |  |  |  | 40.7 | 46.1 | 40.7 | 61.2 | 43.6 | 65.2 | 65.3 | top |  |
| 17 | Foresight Girdle of the Monkey (13387, suffix 621) | 48.6 |  |  |  | 48.6 | 52.6 | 48.6 | 63.0 | 51.5 | 64.8 | 60.8 | top |  |
| 17 | Foresight Girdle of the Monkey (13387, suffix 622) | 48.8 |  |  |  | 48.8 | 52.7 | 48.8 | 62.6 | 52.0 | 64.2 | 59.7 | top |  |
| 18 | Girdle of The Five Thunders (227018) | 41.4 |  |  | 6.7 | 48.1 | 63.6 | 48.1 | 50.0 | 48.9 | 49.4 | 43.5 | top |  |
| 19 | Warpwood Binding (18393) | 50.0 |  |  |  | 50.0 | 52.8 | 50.0 | 63.5 | 48.4 | 63.0 | 61.2 | top, guide |  |
| 20 | Masterwork Girdle of the Monkey (10269, suffix 622) | 47.2 |  |  |  | 47.2 | 51.2 | 47.2 | 61.0 | 50.6 | 62.9 | 58.5 | top |  |
| 20 | Masterwork Girdle of the Monkey (10269, suffix 621) | 47.0 |  |  |  | 47.0 | 51.1 | 47.0 | 61.5 | 50.1 | 63.4 | 59.6 | top |  |
| 21 | Mercurial Girdle of the Monkey (10154, suffix 621) | 46.7 |  |  |  | 46.7 | 50.8 | 46.7 | 61.2 | 49.8 | 63.1 | 59.3 | top |  |
| 22 | Marksman's Girdle (22232) | 39.8 |  |  |  | 39.8 | 58.2 | 39.8 | 57.5 | 40.0 | 60.5 | 62.4 | top |  |
| 23 | Stormpike Mail Girdle (19092) | 48.2 |  |  |  | 48.2 | 51.3 | 48.2 | 60.3 | 50.0 | 62.0 | 58.2 | top, guide |  |
| 24 | Girdle of Soothing Winds (278295) | 58.3 |  |  |  | 58.3 | 59.2 | 58.3 | 61.8 | 57.5 | 59.4 | 52.2 | top |  |
| 25 | Starcaller Cord (279489) | 56.9 |  |  |  | 56.9 | 60.5 | 56.9 | 60.6 | 61.0 | 60.8 | 50.5 | top |  |
| 29 | Shadowcraft Belt (16713) | 34.3 |  |  | 6.7 | 41.0 | 46.8 | 41.0 | 55.7 | 48.0 | 59.5 | 58.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Beaststalker's Belt (16680) | 38.4 |  |  | 6.7 | 45.1 | 48.8 | 45.1 | 55.0 | 48.8 | 57.0 | 56.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Wildkeeper's Cord (278204) | 31.2 |  |  |  | 31.2 | 56.0 | 31.2 | 34.1 | 38.6 | 37.0 | 31.1 | top |  |
| 37 | Belt of Faded Steps (278416) | 52.7 |  |  |  | 52.7 | 53.6 | 52.7 | 55.9 | 51.4 | 53.9 | 47.6 | top |  |
| 38 | Grovemender's Cinch (278392) | 53.2 |  |  |  | 53.2 | 53.3 | 53.2 | 55.6 | 50.6 | 52.7 | 47.3 | top |  |
| 44 | Cord of The Five Thunders (227008) | 45.1 |  |  | 6.7 | 51.8 | 52.0 | 51.8 | 54.2 | 49.6 | 51.4 | 46.7 | top |  |
| 48 | Sash of The Five Thunders (227010) | 41.7 |  |  | 6.7 | 48.4 | 50.9 | 48.4 | 51.5 | 52.7 | 50.9 | 46.3 | top |  |
| 52 | Broodwatcher's Belt (275620) | 45.9 |  |  |  | 45.9 | 48.5 | 45.9 | 50.2 | 51.3 | 50.2 | 40.6 | top |  |
| 69 | Highlander's Chain Girdle (20043) | 41.6 |  |  | 3.2 | 44.8 | 45.8 | 44.8 | 47.6 | 43.1 | 44.5 | 39.7 | set partner |  |
| 71 | Highlander's Mail Girdle (20044) | 42.3 |  |  | 2.9 | 45.2 | 45.2 | 45.2 | 47.4 | 42.8 | 44.9 | 40.3 | set partner |  |
| 81 | Cadaverous Belt (14636) | 31.3 |  |  | 0.4 | 31.7 | 34.6 | 31.7 | 44.1 | 38.2 | 43.9 | 38.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 86 | Cord of Elements (16673) | 33.3 |  |  | 6.7 | 40.0 | 42.3 | 40.0 | 41.3 | 42.4 | 41.9 | 37.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Highlander's Leather Girdle (20045) | 33.1 |  |  | 3.2 | 36.4 | 37.1 | 36.4 | 38.5 | 34.2 | 35.7 | 32.4 | set partner |  |
| 99 | Highlander's Lizardhide Girdle (20046) | 33.8 |  |  | 2.9 | 36.7 | 36.5 | 36.7 | 38.4 | 33.9 | 36.1 | 33.0 | set partner |  |
| 113 | Wildheart Belt (16716) | 23.7 |  |  | 7.1 | 30.7 | 33.0 | 30.7 | 32.7 | 35.7 | 33.9 | 31.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dreadmist Belt (16702) | 21.3 |  |  | 6.7 | 28.0 | 31.1 | 28.0 | 30.5 | 34.1 | 32.3 | 28.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Belt (16685) | 19.2 |  |  | 6.7 | 25.9 | 26.9 | 25.9 | 26.8 | 26.8 | 27.7 | 24.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Devout Belt (16696) | 14.1 |  |  | 6.7 | 20.7 | 22.1 | 20.7 | 21.5 | 23.8 | 22.8 | 22.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 90.9 |  |  |  | 90.9 | 92.1 | 90.9 | 128.5 | 89.8 | 133.2 | 118.5 | top |  |
| 2 | Sentinel's Chain Leggings (22748) | 92.7 |  |  |  | 92.7 | 114.7 | 92.7 | 126.0 | 92.4 | 128.4 | 127.0 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 90.2 |  |  |  | 90.2 | 96.0 | 90.2 | 117.6 | 90.7 | 122.0 | 120.2 | top, guide |  |
| 4 | Dusksong Dungarees (278294) | 89.7 |  |  |  | 89.7 | 87.9 | 89.7 | 112.4 | 82.4 | 120.0 | 116.7 | top |  |
| 5 | Sentinel's Leather Pants (22749) | 86.0 |  |  |  | 86.0 | 94.6 | 86.0 | 116.3 | 91.5 | 119.8 | 114.0 | top |  |
| 6 | Prestor's Stride (278553) | 89.7 |  |  |  | 89.7 | 110.6 | 89.7 | 115.1 | 92.9 | 118.7 | 112.7 | top, current | yes |
| 7 | Leggings of Forgotten Duty (278248) | 79.7 |  |  |  | 79.7 | 81.6 | 79.7 | 115.4 | 79.5 | 113.5 | 96.5 | top |  |
| 8 | Warstrife Leggings (11821) | 68.6 |  |  |  | 68.6 | 75.3 | 68.6 | 115.0 | 80.6 | 114.1 | 103.7 | top |  |
| 9 | Nightsaber Leggings (279488) | 77.8 |  |  |  | 77.8 | 101.7 | 77.8 | 107.7 | 87.2 | 113.7 | 106.9 | top |  |
| 10 | Leggings of Borrowed Flesh (278436) | 79.7 |  |  |  | 79.7 | 83.7 | 79.7 | 106.6 | 72.5 | 107.6 | 111.0 | top |  |
| 11 | Tristam Legguards (12964) | 68.8 |  |  |  | 68.8 | 73.1 | 68.8 | 101.9 | 82.0 | 99.7 | 90.7 | top, guide |  |
| 12 | Beaststalker's Pants (16678) | 65.6 |  |  | 6.7 | 72.3 | 78.8 | 72.3 | 95.7 | 75.5 | 99.5 | 100.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Leggings of Freedom and Sorrow (270115) | 64.4 |  |  |  | 64.4 | 70.9 | 64.4 | 100.2 | 68.2 | 100.4 | 92.3 | top |  |
| 14 | Savage Gladiator Leggings (11728) | 71.4 |  |  | 3.7 | 75.1 | 80.7 | 75.1 | 94.2 | 79.1 | 96.6 | 90.4 | top |  |
| 15 | Leggings of Destruction (18524) | 78.7 |  |  |  | 78.7 | 82.9 | 78.7 | 95.3 | 79.8 | 95.0 | 88.0 | top, guide |  |
| 16 | Kaldorei Resistance Leggings (278511) | 80.6 |  |  |  | 80.6 | 84.6 | 80.6 | 93.0 | 83.5 | 94.3 | 85.0 | top |  |
| 17 | Overgrowth Leggings (279516) | 76.8 |  |  |  | 76.8 | 93.5 | 76.8 | 81.1 | 80.3 | 80.1 | 68.0 | top |  |
| 18 | Cured Staghide Leggings (276339) | 57.9 |  |  |  | 57.9 | 63.3 | 57.9 | 93.1 | 59.6 | 92.3 | 85.2 | top |  |
| 19 | Spiritcaller Leggings (280954) | 84.3 |  |  | 4.5 | 88.8 | 90.2 | 88.8 | 93.0 | 87.6 | 90.3 | 79.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Masterwork Legplates of Agility (10273, suffix 371) | 58.0 |  |  |  | 58.0 | 62.5 | 58.0 | 82.2 | 55.5 | 84.7 | 87.3 | top |  |
| 20 | Masterwork Legplates of the Monkey (10273, suffix 638) | 70.0 |  |  |  | 70.0 | 75.6 | 70.0 | 89.9 | 74.2 | 92.1 | 86.0 | top |  |
| 21 | Shadowcraft Pants (16709) | 52.6 |  |  | 6.7 | 59.3 | 68.0 | 59.3 | 84.2 | 68.7 | 90.0 | 89.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Sentinel's Lizardhide Pants (22750) | 73.0 |  |  |  | 73.0 | 78.7 | 73.0 | 86.0 | 80.1 | 89.2 | 81.9 | top |  |
| 23 | Spearfisher's Waders (287031) | 57.9 |  |  |  | 57.9 | 60.7 | 57.9 | 87.7 | 59.8 | 88.2 | 89.1 | top |  |
| 26 | Spiritcaller Kilt (280960) | 83.0 |  |  | 1.0 | 83.9 | 85.7 | 83.9 | 87.7 | 86.3 | 86.5 | 74.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 28 | Plaguehound Leggings (18736) | 53.9 |  |  |  | 53.9 | 75.2 | 53.9 | 81.1 | 56.4 | 86.1 | 87.1 | top |  |
| 29 | Spiritcaller Pants (280947) | 81.0 |  |  | 0.3 | 81.3 | 84.9 | 81.3 | 86.7 | 86.5 | 85.1 | 75.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Leggings of Ancient Council (278443) | 81.5 |  |  |  | 81.5 | 82.3 | 81.5 | 86.1 | 79.1 | 81.3 | 72.1 | top |  |
| 31 | Bloodmail Legguards (14612) | 68.6 |  |  | 2.3 | 70.9 | 74.4 | 70.9 | 83.8 | 72.5 | 85.2 | 78.8 | set partner |  |
| 35 | Leggings of the White Summit (278319) | 60.2 |  |  |  | 60.2 | 83.0 | 60.2 | 67.1 | 65.4 | 66.5 | 55.7 | top |  |
| 36 | Spiritcaller Leggings (273932) | 73.4 |  |  | 4.5 | 77.8 | 79.3 | 77.8 | 81.9 | 77.0 | 79.5 | 70.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 38 | Kilt of The Five Thunders (227005) | 57.0 |  |  | 6.7 | 63.7 | 80.4 | 63.7 | 66.3 | 67.7 | 65.4 | 58.7 | top |  |
| 46 | Kilt of Eternal Devotion (278967) | 73.4 |  |  |  | 73.4 | 75.4 | 73.4 | 77.2 | 75.0 | 74.6 | 67.3 | top |  |
| 47 | Legguards of Bitter Cold (278611) | 73.1 |  |  |  | 73.1 | 74.2 | 73.1 | 76.9 | 71.4 | 74.2 | 65.3 | top |  |
| 50 | Spiritcaller Kilt (276538) | 70.9 |  |  | 1.0 | 71.8 | 73.4 | 71.8 | 75.1 | 74.0 | 74.2 | 63.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 51 | Legplates of The Five Thunders (227020) | 65.4 |  |  | 6.7 | 72.0 | 73.3 | 72.0 | 74.8 | 73.1 | 73.9 | 64.7 | set partner |  |
| 52 | Spiritcaller Pants (273936) | 69.7 |  |  | 0.3 | 70.0 | 73.0 | 70.0 | 74.8 | 73.9 | 73.2 | 64.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 62 | Leggings of The Five Thunders (227012) | 56.4 |  |  | 6.7 | 63.1 | 66.6 | 63.1 | 66.6 | 70.5 | 66.5 | 59.8 | set partner |  |
| 97 | Kilt of Elements (16668) | 46.5 |  |  | 6.7 | 53.2 | 57.1 | 53.2 | 55.4 | 59.5 | 55.6 | 50.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Cadaverous Leggings (14638) | 44.7 |  |  | 0.4 | 45.1 | 48.9 | 45.1 | 58.7 | 53.1 | 58.6 | 50.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 107 | Defias Enforcer's Legguards (276746) | 33.0 |  |  |  | 33.0 | 50.9 | 33.0 | 49.7 | 32.5 | 52.5 | 54.6 | unvalued: set not in the sim |  |
| 109 | Stormshroud Pants (15057) | 32.7 |  |  | 0.4 | 33.1 | 33.4 | 33.1 | 54.4 | 33.3 | 48.9 | 49.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Wildheart Kilt (16719) | 37.8 |  |  | 7.1 | 44.9 | 48.6 | 44.9 | 48.3 | 52.5 | 50.0 | 45.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Magister's Leggings (16687) | 23.8 |  |  | 6.7 | 30.5 | 48.1 | 30.5 | 33.9 | 40.9 | 36.5 | 33.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Dreadmist Leggings (16699) | 28.3 |  |  | 6.7 | 35.0 | 40.0 | 35.0 | 39.1 | 46.5 | 41.9 | 38.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Devout Skirt (16694) | 24.3 |  |  | 6.7 | 31.0 | 35.8 | 31.0 | 34.5 | 42.1 | 37.2 | 34.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | The Postmaster's Trousers (13389) | 27.5 |  |  | 2.1 | 29.6 | 33.1 | 29.6 | 32.5 | 37.5 | 34.6 | 31.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (47 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pulsewalker Boots (278919) | 70.9 |  |  |  | 70.9 | 76.1 | 70.9 | 94.4 | 70.2 | 95.3 | 93.6 | top |  |
| 2 | Ash Covered Boots (18716) | 52.1 |  |  |  | 52.1 | 58.1 | 52.1 | 92.5 | 62.4 | 93.5 | 89.3 | top |  |
| 3 | Boots of Emerald Lightning (278444) | 70.1 |  |  |  | 70.1 | 91.9 | 70.1 | 90.1 | 70.1 | 92.7 | 90.0 | top, current | yes |
| 4 | Stillwater Striders (278930) | 62.3 |  |  |  | 62.3 | 69.1 | 62.3 | 88.6 | 64.7 | 91.7 | 90.4 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 57.4 |  |  |  | 57.4 | 64.5 | 57.4 | 85.3 | 61.0 | 90.5 | 90.4 | top |  |
| 6 | Ashleaf Treads (278409) | 62.6 |  |  |  | 62.6 | 84.9 | 62.6 | 86.5 | 68.4 | 84.8 | 70.8 | top |  |
| 7 | Foreststalker Treads (278480) | 61.0 |  |  |  | 61.0 | 67.3 | 61.0 | 83.7 | 64.4 | 86.1 | 82.8 | top |  |
| 8 | Beaststalker's Boots (16675) | 55.3 |  |  | 6.7 | 62.0 | 66.5 | 62.0 | 81.3 | 63.0 | 83.8 | 82.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Drudge Boots (21532) | 61.1 |  |  |  | 61.1 | 67.1 | 61.1 | 79.2 | 66.4 | 83.7 | 77.6 | top |  |
| 10 | Highlander's Chain Greaves (20050) | 60.3 |  |  | 3.2 | 63.5 | 67.8 | 63.5 | 79.1 | 66.5 | 81.1 | 75.8 | top, guide |  |
| 11 | Highlander's Mail Greaves (20051) | 60.3 |  |  | 2.9 | 63.2 | 67.5 | 63.2 | 78.8 | 66.2 | 80.8 | 75.5 | top |  |
| 12 | Timmy's Galoshes (13402) | 56.8 |  |  |  | 56.8 | 60.9 | 56.8 | 73.9 | 58.1 | 76.1 | 73.3 | top, guide |  |
| 13 | Savage Gladiator Greaves (11731) | 54.7 |  |  | 3.7 | 58.4 | 62.6 | 58.4 | 73.7 | 60.8 | 75.6 | 71.5 | top, guide |  |
| 14 | Wind Dancer Boots (13260) | 42.0 |  |  |  | 42.0 | 47.2 | 42.0 | 72.5 | 52.5 | 73.4 | 75.3 | top |  |
| 15 | Swiftdart Battleboots (13284) | 55.0 |  |  |  | 55.0 | 59.0 | 55.0 | 71.3 | 56.4 | 73.4 | 70.5 | top, guide |  |
| 16 | Boots of Ferocity (22472) | 49.1 |  |  |  | 49.1 | 53.4 | 49.1 | 73.2 | 51.3 | 73.0 | 66.4 | top |  |
| 17 | Summitrider Footpads (278274) | 40.9 |  |  |  | 40.9 | 72.3 | 40.9 | 44.9 | 49.0 | 46.4 | 39.8 | top |  |
| 18 | Shadowcraft Boots (16711) | 41.6 |  |  | 6.7 | 48.3 | 57.8 | 48.3 | 68.0 | 51.0 | 71.6 | 71.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Octoclaw Chain Boots (280017) | 58.0 |  |  |  | 58.0 | 61.3 | 58.0 | 70.1 | 60.5 | 71.4 | 65.4 | top |  |
| 20 | Mongoose Boots (18506) | 44.0 |  |  |  | 44.0 | 49.5 | 44.0 | 65.4 | 46.7 | 69.3 | 69.3 | top |  |
| 21 | Spiritcaller Treads (280953) | 61.2 |  |  | 4.5 | 65.6 | 66.0 | 65.6 | 68.1 | 62.4 | 65.1 | 58.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Highlander's Leather Boots (20052) | 49.5 |  |  | 3.2 | 52.7 | 57.2 | 52.7 | 66.2 | 56.8 | 68.0 | 62.8 | top |  |
| 23 | Fleetfoot Greaves (11627) | 48.5 |  |  |  | 48.5 | 52.2 | 48.5 | 65.4 | 48.5 | 67.6 | 66.9 | top |  |
| 24 | Bloodmail Boots (14616) | 48.6 |  |  | 2.3 | 50.9 | 67.5 | 50.9 | 59.2 | 51.3 | 59.7 | 55.3 | top |  |
| 28 | Flame Walkers (18047) | 44.7 |  |  |  | 44.7 | 46.7 | 44.7 | 66.3 | 53.1 | 64.7 | 58.7 | top |  |
| 30 | Spiritcaller Boots (280959) | 61.8 |  |  | 1.0 | 62.8 | 63.9 | 62.8 | 65.4 | 64.2 | 64.2 | 55.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Windreaver Greaves (13967) | 45.2 |  |  |  | 45.2 | 62.6 | 45.2 | 61.7 | 42.8 | 63.1 | 64.5 | top |  |
| 40 | Spiritcaller Greaves (280945) | 57.0 |  |  | 0.3 | 57.3 | 60.4 | 57.3 | 60.6 | 63.4 | 60.7 | 53.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Highlander's Lizardhide Boots (20053) | 47.7 |  |  | 2.9 | 50.6 | 54.1 | 50.6 | 60.4 | 54.1 | 61.7 | 55.8 | set partner |  |
| 43 | Treads of The Five Thunders (227023) | 49.7 |  |  | 6.7 | 56.3 | 58.5 | 56.3 | 58.9 | 60.8 | 60.1 | 52.8 | top |  |
| 44 | Spiritcaller Treads (273935) | 54.0 |  |  | 4.5 | 58.4 | 58.7 | 58.4 | 60.8 | 55.5 | 57.9 | 52.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 46 | Slippers of The Five Thunders (227007) | 48.9 |  |  | 6.7 | 55.6 | 57.9 | 55.6 | 58.1 | 60.0 | 57.8 | 52.2 | top |  |
| 48 | Boots of Gentle Rain (279492) | 52.9 |  |  |  | 52.9 | 55.5 | 52.9 | 55.9 | 59.6 | 57.8 | 49.3 | top |  |
| 49 | Snowrunners (278656) | 56.3 |  |  |  | 56.3 | 57.5 | 56.3 | 59.1 | 58.2 | 57.9 | 49.4 | top |  |
| 50 | Flickerstep Treads (278937) | 56.6 |  |  |  | 56.6 | 57.5 | 56.6 | 58.7 | 56.8 | 58.1 | 50.3 | top |  |
| 54 | Greaves of The Five Thunders (227015) | 41.7 |  |  | 6.7 | 48.4 | 52.4 | 48.4 | 51.4 | 57.7 | 52.8 | 48.4 | set partner |  |
| 58 | Spiritcaller Boots (276541) | 53.9 |  |  | 1.0 | 54.8 | 55.9 | 54.8 | 57.1 | 56.1 | 56.1 | 48.3 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 70 | Spiritcaller Greaves (273939) | 49.4 |  |  | 0.3 | 49.8 | 52.4 | 49.8 | 52.7 | 55.1 | 52.7 | 46.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 82 | Boots of Elements (16670) | 34.6 |  |  | 6.7 | 41.2 | 44.7 | 41.2 | 49.6 | 45.0 | 50.3 | 51.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Cadaverous Walkers (14641) | 41.2 |  |  | 0.4 | 41.6 | 44.5 | 41.6 | 45.8 | 46.9 | 45.9 | 37.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 110 | Dreadmist Sandals (16704) | 27.8 |  |  | 6.7 | 34.4 | 38.3 | 34.4 | 38.6 | 43.3 | 40.5 | 35.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Boots (16715) | 24.1 |  |  | 7.1 | 31.2 | 34.8 | 31.2 | 34.0 | 39.3 | 35.5 | 32.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Defias Enforcer's Prowlers (287021) | 31.6 |  |  |  | 31.6 | 34.2 | 31.6 | 35.0 | 36.1 | 35.3 | 28.6 | unvalued: set not in the sim |  |
| 143 | The Postmaster's Treads (13391) | 27.1 |  |  | 2.1 | 29.2 | 31.8 | 29.2 | 32.1 | 35.0 | 33.7 | 28.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 151 | Devout Sandals (16691) | 17.4 |  |  | 6.7 | 24.1 | 27.6 | 24.1 | 26.7 | 32.3 | 28.7 | 26.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Magister's Boots (16682) | 17.7 |  |  | 6.7 | 24.3 | 27.1 | 24.3 | 26.3 | 30.6 | 27.9 | 26.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Stormcloth Boots (10039) | 22.3 |  |  |  | 22.3 | 24.1 | 22.3 | 24.6 | 25.5 | 24.9 | 20.8 | unvalued: set not in the sim |  |

## finger (40 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 45.2 |  |  |  | 45.2 | 48.9 | 45.2 | 67.5 | 49.0 | 65.5 | 54.9 | top | yes |
| 2 | Warden's Signet of Vigilance (275984) | 43.1 |  |  |  | 43.1 | 40.3 | 43.1 | 62.6 | 41.3 | 65.8 | 53.8 | top, current | yes |
| 3 | The Uncertain Circle (278945) | 38.2 |  |  |  | 38.2 | 38.0 | 38.2 | 55.2 | 37.0 | 64.1 | 62.0 | top, current |  |
| 4 | Watcher's Signet of Vigilance (275980) | 39.7 |  |  |  | 39.7 | 36.5 | 39.7 | 58.6 | 36.8 | 61.5 | 50.6 | top, guide |  |
| 5 | Basaltus' Seal (278269) | 31.4 |  |  |  | 31.4 | 35.7 | 31.4 | 50.7 | 37.5 | 59.9 | 54.3 | top |  |
| 6 | Drakeclaw Band of Eluding (10795, suffix 1769) | 22.5 |  |  |  | 22.5 | 26.0 | 22.5 | 58.2 | 28.9 | 57.9 | 58.3 | top |  |
| 6 | Drakeclaw Band of the Monkey (10795, suffix 610) | 27.2 |  |  |  | 27.2 | 31.0 | 27.2 | 46.2 | 30.2 | 47.3 | 43.8 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 35.6 |  |  |  | 35.6 | 31.9 | 35.6 | 51.7 | 32.1 | 54.9 | 45.1 | top, guide |  |
| 8 | Gloomrunner's Ring (278426) | 26.8 |  |  |  | 26.8 | 53.3 | 26.8 | 40.7 | 32.0 | 44.3 | 42.1 | top |  |
| 9 | Ring of Awareness (272409) | 29.9 |  |  |  | 29.9 | 32.7 | 29.9 | 52.8 | 31.4 | 50.5 | 43.2 | top |  |
| 10 | Ring of Root and Star (278506) | 33.3 |  |  |  | 33.3 | 28.8 | 33.3 | 42.5 | 30.1 | 47.5 | 38.4 | top |  |
| 11 | Prismatic Band of Eluding (12017, suffix 1772) | 16.0 |  |  |  | 16.0 | 19.1 | 16.0 | 43.3 | 23.3 | 44.7 | 46.9 | top |  |
| 12 | Band of the Steadfast Hero (22331) | 28.1 |  |  |  | 28.1 | 31.0 | 28.1 | 46.9 | 30.8 | 45.5 | 38.3 | top |  |
| 13 | Initiate's Signet of Vigilance (275971) | 29.2 |  |  |  | 29.2 | 24.8 | 29.2 | 42.2 | 24.5 | 45.4 | 37.4 | top |  |
| 14 | Jungle Ring of Eluding (12016, suffix 1770) | 15.0 |  |  |  | 15.0 | 18.0 | 15.0 | 41.6 | 22.3 | 42.8 | 44.8 | top |  |
| 15 | Ezra's Seal of Authenticity (276396) | 24.8 |  |  |  | 24.8 | 28.0 | 24.8 | 44.3 | 32.0 | 44.3 | 39.0 | top |  |
| 16 | Purified Loop (278927) | 27.8 |  |  |  | 27.8 | 30.4 | 27.8 | 44.2 | 30.7 | 43.3 | 36.3 | top |  |
| 17 | Band of Fallen Ambition (280212) | 16.6 |  |  |  | 16.6 | 42.9 | 16.6 | 28.5 | 16.8 | 31.7 | 34.4 | top |  |
| 18 | Ring of Demonic Potency (18315) | 24.4 |  |  |  | 24.4 | 26.8 | 24.4 | 42.6 | 26.5 | 40.9 | 34.4 | top |  |
| 19 | Dark Iron Ring of Eluding (11945, suffix 1766) | 14.1 |  |  |  | 14.1 | 16.9 | 14.1 | 39.8 | 21.4 | 40.8 | 42.6 | top |  |
| 20 | Arctic Ring of Eluding (12014, suffix 1766) | 14.1 |  |  |  | 14.1 | 16.9 | 14.1 | 39.8 | 21.4 | 40.8 | 42.6 | top |  |
| 21 | Swamp Ring of Eluding (12015, suffix 1766) | 14.1 |  |  |  | 14.1 | 16.9 | 14.1 | 39.8 | 21.4 | 40.8 | 42.6 | top |  |
| 22 | Innervating Band (18701) | 24.1 |  |  |  | 24.1 | 28.5 | 24.1 | 38.9 | 27.9 | 42.5 | 42.2 | top |  |
| 23 | Myrmidon's Signet (2246) | 28.0 |  |  |  | 28.0 | 32.3 | 28.0 | 37.8 | 34.3 | 41.0 | 36.3 | top, guide |  |
| 24 | Cutthroat's Signet (272408) | 22.1 |  |  |  | 22.1 | 40.7 | 22.1 | 35.7 | 25.5 | 39.1 | 38.9 | top, guide |  |
| 25 | Naglering (11669) | 26.8 | 0.2 |  |  | 27.0 | 29.0 | 27.0 | 40.6 | 28.9 | 39.0 | 32.8 | top |  |
| 26 | Nighthunt Signet (278547) | 27.3 |  |  |  | 27.3 | 30.7 | 27.3 | 37.0 | 30.6 | 40.1 | 38.3 | top |  |
| 27 | Signet of Darkhallow (278981) | 18.9 |  |  |  | 18.9 | 39.7 | 18.9 | 21.3 | 23.1 | 23.1 | 18.1 | top |  |
| 35 | Warden's Signet of Ferocity (275981) | 20.3 |  |  |  | 20.3 | 37.9 | 20.3 | 23.7 | 25.6 | 25.0 | 19.6 | top |  |
| 43 | Ring of Binding (18813) | 26.2 |  |  |  | 26.2 | 21.3 | 26.2 | 35.9 | 18.5 | 35.9 | 33.7 | top |  |
| 45 | Watcher's Signet of Ferocity (275976) | 17.6 |  |  |  | 17.6 | 34.7 | 17.6 | 20.5 | 22.1 | 21.6 | 17.0 | top |  |
| 47 | Don Julio's Band (19325) | 18.1 |  |  |  | 18.1 | 34.2 | 18.1 | 21.2 | 19.0 | 20.2 | 17.5 | top |  |
| 48 | Band of Flesh (13373) | 26.2 |  |  |  | 26.2 | 29.3 | 26.2 | 32.3 | 31.6 | 34.0 | 28.5 | top |  |
| 49 | Band of the Bound Wyrm (278395) | 13.0 |  |  |  | 13.0 | 33.3 | 13.0 | 14.9 | 15.9 | 15.5 | 12.6 | top |  |
| 51 | Ring of Last Light (278311) | 19.3 |  |  |  | 19.3 | 32.5 | 19.3 | 22.4 | 20.1 | 21.8 | 19.1 | top |  |
| 52 | Tracker's Signet of Ferocity (275972) | 14.7 |  |  |  | 14.7 | 31.5 | 14.7 | 17.2 | 18.6 | 18.2 | 14.2 | top |  |
| 55 | Ouroboros Ring (260216) | 26.5 |  |  |  | 26.5 | 28.2 | 26.5 | 29.2 | 30.0 | 29.5 | 23.9 | top |  |
| 60 | Ring of Protection (15855) | 25.6 |  |  |  | 25.6 | 26.4 | 25.6 | 27.4 | 27.2 | 26.6 | 21.9 | top |  |
| 110 | The Postmaster's Seal (13392) | 9.2 |  |  | 2.1 | 11.3 | 14.1 | 11.3 | 13.3 | 17.7 | 15.0 | 14.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (52 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vigilance Charm (18370) | 2.2 | 81.9 |  |  | 84.1 | 84.3 | 84.1 | 84.2 | 84.0 | 84.5 | 84.5 | top, guide |  |
| 2 | Defender's Grip Stabilizer (272440) | 24.4 | 12.3 |  |  | 36.6 | 38.3 | 36.6 | 66.5 | 33.7 | 61.6 | 56.2 | top, guide |  |
| 3 | Onyxia Blood Talisman (18406) | 22.9 |  |  |  | 22.9 | 24.7 | 22.9 | 61.6 | 29.1 | 57.3 | 54.3 | top, current | yes |
| 4 | Arena Grand Master (19024) | 7.5 | 32.1 |  |  | 39.6 | 41.0 | 39.6 | 59.4 | 46.7 | 59.0 | 59.5 | top |  |
| 5 | Seed of Eternity (278208) | 30.0 | 0.3 |  |  | 30.3 | 33.1 | 30.3 | 55.5 | 31.7 | 52.6 | 44.8 | top, current | yes |
| 6 | Stormpike Insignia Rank 6 (17904) | 15.1 |  |  |  | 15.1 | 17.9 | 15.1 | 54.6 | 29.2 | 53.9 | 54.8 | top, guide: unmodelled use |  |
| 7 | The Lion Horn of Stormwind (14557) | 15.0 | 17.9 |  |  | 32.9 | 33.9 | 32.9 | 51.3 | 31.1 | 48.2 | 44.9 | top |  |
| 8 | Talisman of Arathor (20071) | 13.5 | 25.0 |  |  | 38.4 | 40.4 | 38.4 | 41.1 | 42.9 | 42.2 | 37.9 | top |  |
| 9 | Talisman of Arathor (21117) | 11.2 | 18.7 |  |  | 29.9 | 31.5 | 29.9 | 32.1 | 33.6 | 33.0 | 29.4 | top |  |
| 10 | Mark of Tyranny (13966) | 7.5 | 2.2 |  |  | 9.8 | 11.2 | 9.8 | 29.5 | 16.8 | 29.2 | 29.6 | top, guide |  |
| 11 | Darkmoon Card: Heroism (19287) | 0.0 | 28.2 |  |  | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | top |  |
| 12 | Smotts' Compass (4130) | 7.5 |  |  |  | 7.5 | 8.9 | 7.5 | 27.3 | 14.6 | 27.0 | 27.4 | top |  |
| 13 | Stormpike Insignia Rank 3 (17901) | 7.5 |  |  |  | 7.5 | 8.9 | 7.5 | 27.3 | 14.6 | 27.0 | 27.4 | top, unvalued: unmodelled use |  |
| 14 | Stormpike Insignia Rank 4 (17902) | 7.5 |  |  |  | 7.5 | 8.9 | 7.5 | 27.3 | 14.6 | 27.0 | 27.4 | top, unvalued: unmodelled use |  |
| 15 | Stormpike Insignia Rank 5 (17903) | 7.5 |  |  |  | 7.5 | 8.9 | 7.5 | 27.3 | 14.6 | 27.0 | 27.4 | top, unvalued: unmodelled use |  |
| 16 | Fingerbreaker Stamp (276743) | 11.3 |  |  |  | 11.3 | 12.0 | 11.3 | 25.0 | 9.9 | 22.8 | 20.3 | top |  |
| 17 | Flamebreak Talisman (280071) | 0.0 | 24.2 |  |  | 24.2 | 24.2 | 24.2 | 24.2 | 24.7 | 24.6 | 24.2 | top |  |
| 18 | Mark of Resolution (17759) | 0.0 | 24.6 |  |  | 24.6 | 24.6 | 24.6 | 24.6 | 24.6 | 24.6 | 24.6 | top |  |
| 19 | The Hanging Thread (278939) | 23.2 |  |  |  | 23.2 | 23.4 | 23.2 | 23.2 | 23.3 | 23.5 | 21.9 | top |  |
| 20 | Demon's Blood (10779) | 16.5 |  |  |  | 16.5 | 15.1 | 16.5 | 23.5 | 12.2 | 21.4 | 21.7 | top |  |
| 21 | Golden Banana (270226) | 0.0 | 21.6 |  |  | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | top |  |
| 22 | Adaptive Combat Assistant (272437) | 7.4 | 12.0 |  |  | 19.4 | 11.9 | 19.4 | 16.1 | 11.7 | 21.1 | 19.0 | top |  |
| 23 | Smoking Heart of the Mountain (11811) | 5.5 | 15.0 |  |  | 20.5 | 19.6 | 20.5 | 19.3 | 18.9 | 19.4 | 20.0 | top |  |
| 24 | Ankh of Life (1713) | -1.7 | 16.8 |  |  | 15.1 | 16.9 | 15.1 | 15.8 | 19.5 | 16.9 | 18.1 | top |  |
| 25 | Prism of Duality (278304) | 0.0 | 1.7 |  |  | 1.7 | 19.2 | 1.7 | 1.7 | 1.7 | 1.7 | 1.7 | top |  |
| 27 | Enriched Seal (271903) | 9.5 |  |  |  | 9.5 | 12.4 | 9.5 | 12.1 | 17.7 | 15.6 | 11.8 | top |  |
| 28 | Lucky Shovelnose Tuft (280060) | 0.8 | 12.8 |  |  | 13.7 | 15.5 | 13.7 | 14.3 | 17.5 | 15.6 | 16.8 | top |  |
| 29 | Major Recombobulator (18637) | 0.0 | 17.5 |  |  | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | top |  |
| 30 | Volunteer's Lucky Seal (271906) | 15.0 |  |  |  | 15.0 | 15.5 | 15.0 | 15.9 | 17.4 | 17.0 | 14.2 | top |  |
| 31 | Prismcharm (15867) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | top |  |
| 32 | Lifestone (833) | 0.0 | 16.2 |  |  | 16.2 | 16.2 | 16.2 | 16.2 | 16.2 | 16.2 | 16.2 | top |  |
| 38 | Chained Essence of Eranikus (10455) | 0.0 | 13.7 |  |  | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | guide |  |
| 40 | Ultra-Flash Shadow Reflector (18639) | 12.0 |  |  |  | 12.0 | 9.4 | 12.0 | 9.0 | 7.5 | 8.2 | 10.9 | unvalued: unmodelled use |  |
| 83 | Heart of Noxxion (17744) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | 1.9 | 1.9 | 2.3 | 1.9 | unvalued: unmodelled use |  |
| 88 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.5 | 0.4 | 0.0 | unvalued: unmodelled use |  |
| 91 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 595 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 175.0 |  |  | 175.0 | 175.0 | 175.0 | 175.0 | 175.0 | 175.0 | 175.0 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 23.2 | 12.2 | 48.9 |  | 84.4 | 88.6 | 84.4 | 98.3 | 88.1 | 101.7 | 101.2 | top |  |
| 3 | Greenhammer (279261) | 21.0 |  | 53.7 |  | 74.7 | 92.7 | 74.7 | 84.1 | 79.3 | 86.7 | 83.9 | top, guide |  |
| 4 | Deceit (228162) | 17.6 |  | 46.3 |  | 63.9 | 66.8 | 63.9 | 85.7 | 74.3 | 86.1 | 83.4 | top |  |
| 5 | Stormwraith's Talon (278220) | 28.1 |  | 41.4 |  | 69.5 | 64.8 | 69.5 | 74.2 | 64.7 | 80.4 | 75.9 | top |  |
| 6 | Bandalar's Grasp (278209) | 33.0 |  | 28.9 |  | 61.8 | 79.6 | 61.8 | 63.7 | 64.0 | 63.8 | 61.5 | top |  |
| 7 | Edge of Obsession (278670) | 19.8 |  | 41.5 |  | 61.4 | 65.1 | 61.4 | 74.6 | 64.0 | 77.8 | 78.3 | top |  |
| 8 | Matron's Call (278551) | 29.6 |  | 39.0 |  | 68.6 | 72.2 | 68.6 | 71.5 | 75.6 | 73.3 | 70.9 | top |  |
| 9 | Bone Slicing Hatchet (18737) | 17.8 |  | 38.4 |  | 56.2 | 59.6 | 56.2 | 68.4 | 58.5 | 71.3 | 72.0 | top |  |
| 10 | The Tangleclaw (278668) | 39.5 |  | 25.8 |  | 65.3 | 69.1 | 65.3 | 67.9 | 69.1 | 69.3 | 64.4 | top |  |
| 11 | Lefty's Brass Knuckle (22317) | 13.0 |  | 40.6 |  | 53.6 | 56.1 | 53.6 | 63.8 | 53.8 | 66.3 | 68.7 | top |  |
| 12 | Secare'alas, Edge of Shattering Skies (278461) | 9.0 | 4.8 | 33.8 |  | 47.6 | 67.8 | 47.6 | 49.4 | 50.5 | 50.1 | 47.2 | top |  |
| 13 | Fang of the Forlorn (278223) | 33.7 |  | 23.7 |  | 57.4 | 62.2 | 57.4 | 61.7 | 67.3 | 63.9 | 59.9 | top |  |
| 14 | Beastbreaker (278222) | 9.7 |  | 54.8 |  | 64.5 | 65.9 | 64.5 | 66.0 | 66.9 | 66.6 | 64.1 | top |  |
| 15 | Well Balanced Axe (18347) | 20.4 |  | 31.6 |  | 52.0 | 55.6 | 52.0 | 63.3 | 55.6 | 66.2 | 65.1 | top |  |
| 16 | Dream's Divide (279513) | 38.1 |  | 10.4 |  | 48.6 | 65.4 | 48.6 | 51.3 | 52.2 | 52.1 | 48.1 | top |  |
| 17 | Eskhandar's Right Claw (18203) | 0.0 | 6.7 | 56.5 | 2.1 | 65.3 | 65.3 | 65.3 | 65.3 | 65.3 | 65.3 | 65.3 | top |  |
| 18 | Timeworn Mace (18376) | 19.0 |  | 40.8 |  | 59.9 | 61.5 | 59.9 | 62.2 | 63.2 | 62.9 | 58.5 | top |  |
| 19 | Bagh Nakh (250618) | 17.8 |  | 29.0 |  | 46.8 | 50.1 | 46.8 | 58.9 | 49.0 | 61.8 | 62.5 | top |  |
| 20 | Dreadmire Hatchet (278227) | 10.5 |  | 48.6 |  | 59.1 | 60.4 | 59.1 | 60.7 | 61.5 | 61.7 | 59.2 | top |  |
| 21 | Ironfoe (11684) | 0.0 | 29.2 | 31.5 |  | 60.7 | 60.7 | 60.7 | 60.7 | 60.7 | 60.7 | 60.7 | top, guide |  |
| 22 | Deathbringer (17068) | 0.0 | 7.1 | 52.8 |  | 59.9 | 59.9 | 59.9 | 59.9 | 59.9 | 59.9 | 59.9 | top |  |
| 23 | Deepscar Knucklebreaker (278555) | 10.1 |  | 48.2 |  | 58.3 | 59.3 | 58.3 | 59.9 | 58.7 | 59.4 | 58.0 | top |  |
| 25 | Guerrilla's Jagged Mace (271936) | 15.6 |  | 38.4 |  | 54.0 | 56.3 | 54.0 | 56.9 | 58.7 | 58.1 | 53.4 | top |  |
| 26 | Hand of Edward the Odd (2243) | 25.8 | 7.9 | 21.6 |  | 55.3 | 57.2 | 55.3 | 56.0 | 58.2 | 56.9 | 57.9 | top, guide |  |
| 27 | Bloodfist (11744) | 7.9 | 16.7 | 30.5 |  | 55.1 | 56.3 | 55.1 | 56.5 | 57.2 | 57.0 | 54.8 | top |  |
| 50 | Fist of Stone (17733) | 11.6 |  | 28.8 |  | 40.5 | 43.0 | 40.5 | 43.2 | 46.4 | 44.6 | 41.2 | unvalued: unmodelled chance on hit |  |
| 100 | Fist of the Damned (10804) | 3.8 |  | 25.9 |  | 29.7 | 29.9 | 29.7 | 34.3 | 29.2 | 33.5 | 32.7 | unvalued: unmodelled chance on hit |  |
| 106 | Masterwork Stormhammer (12794) | 0.0 | 1.5 | 31.5 |  | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | 33.0 | guide |  |
| 112 | Hurd Smasher (13198) | 0.0 |  | 31.5 |  | 31.5 | 31.5 | 31.5 | 31.5 | 31.5 | 31.5 | 31.5 | unvalued: unmodelled chance on hit |  |
| 123 | Fist of Stone (17943) | 4.1 |  | 24.3 |  | 28.5 | 28.3 | 28.5 | 28.4 | 28.0 | 28.0 | 27.6 | unvalued: unmodelled chance on hit |  |
| 129 | Demonfork (12621) | 0.0 |  | 25.5 |  | 25.5 | 25.5 | 25.5 | 25.5 | 25.5 | 25.5 | 25.5 | unvalued: unmodelled chance on hit |  |
| 145 | Serenity (12781) | 0.0 |  | 20.2 |  | 20.2 | 20.2 | 20.2 | 20.2 | 20.2 | 20.2 | 20.2 | unvalued: unmodelled chance on hit |  |
| 146 | Julie's Dagger (6660) | 0.0 |  | 19.9 |  | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | unvalued: unmodelled chance on hit |  |
| 152 | Keris of Zul'Serak (12582) | 0.0 | 3.4 | 13.9 |  | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | 17.3 | guide |  |
| 165 | Enchanted Azsharite Felbane Dagger (10697) | 1.8 |  | 10.3 |  | 12.1 | 12.4 | 12.1 | 12.1 | 12.0 | 12.1 | 12.1 | unvalued: unmodelled use |  |

## offhand (61 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 295.0 |  |  |  | 295.0 | 291.4 | 295.0 | 331.7 | 281.9 | 324.9 | 296.8 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 305.6 |  |  |  | 305.6 | 300.0 | 305.6 | 327.1 | 282.9 | 319.2 | 289.6 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 296.1 |  |  |  | 296.1 | 303.6 | 296.1 | 298.6 | 273.8 | 293.8 | 268.3 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 283.5 |  |  |  | 283.5 | 277.7 | 283.5 | 288.1 | 262.7 | 281.7 | 256.5 | top, top shield, guide |  |
| 5 | Draconian Deflector (12602) | 251.3 |  |  |  | 251.3 | 246.7 | 251.3 | 276.1 | 231.1 | 268.7 | 244.3 | top, top shield |  |
| 6 | The Immovable Object (19321) | 256.2 |  |  |  | 256.2 | 251.9 | 256.2 | 261.8 | 241.4 | 268.3 | 247.0 | top, top shield |  |
| 7 | Masterwork Shield of Blocking (10271, suffix 1678) | 195.7 |  |  |  | 195.7 | 200.5 | 195.7 | 232.7 | 196.0 | 264.0 | 256.8 | top, top shield |  |
| 7 | Masterwork Shield of the Defender (10271, suffix 990423) | 228.8 |  |  |  | 228.8 | 224.9 | 228.8 | 241.1 | 213.3 | 237.0 | 215.1 | top |  |
| 8 | Hyperion Shield of Blocking (10367, suffix 1678) | 195.7 |  |  |  | 195.7 | 200.5 | 195.7 | 232.7 | 196.0 | 264.0 | 256.8 | top, top shield |  |
| 8 | Hyperion Shield of the Defender (10367, suffix 990423) | 228.8 |  |  |  | 228.8 | 224.9 | 228.8 | 241.1 | 213.3 | 237.0 | 215.1 | top |  |
| 9 | Exalted Shield of Blocking (14982, suffix 1677) | 195.7 |  |  |  | 195.7 | 200.5 | 195.7 | 232.7 | 196.0 | 264.0 | 256.8 | top, top shield |  |
| 9 | Exalted Shield of the Defender (14982, suffix 990423) | 228.8 |  |  |  | 228.8 | 224.9 | 228.8 | 241.1 | 213.3 | 237.0 | 215.1 | top |  |
| 10 | Bloodfur Bulwark (280063) | 220.2 |  |  |  | 220.2 | 221.2 | 220.2 | 242.4 | 215.1 | 262.6 | 248.1 | top, top shield |  |
| 11 | Mercurial Guard of Blocking (10158, suffix 1677) | 192.6 |  |  |  | 192.6 | 197.5 | 192.6 | 229.6 | 193.2 | 260.8 | 253.7 | top, top shield |  |
| 12 | Barrier Shield (18499) | 216.1 |  |  |  | 216.1 | 215.6 | 216.1 | 236.8 | 207.4 | 259.3 | 248.7 | top, top shield |  |
| 13 | Antique Bulwark (281637) | 237.7 |  |  |  | 237.7 | 234.2 | 237.7 | 259.1 | 221.3 | 252.6 | 228.3 | top, top shield |  |
| 14 | Darrowshire Strongguard (14002) | 245.0 |  |  |  | 245.0 | 239.8 | 245.0 | 258.2 | 225.7 | 252.9 | 230.1 | top, top shield |  |
| 15 | Raptorscale Bulwark (280014) | 234.0 |  |  |  | 234.0 | 227.6 | 234.0 | 246.2 | 217.0 | 241.3 | 224.0 | top, top shield |  |
| 16 | Skullflame Shield (1168) | 241.4 | 4.1 |  |  | 245.5 | 236.7 | 245.5 | 244.2 | 221.6 | 238.4 | 221.0 | top, top shield, guide |  |
| 17 | Crest of Supremacy (10835) | 227.3 |  |  |  | 227.3 | 223.8 | 227.3 | 245.4 | 209.6 | 241.2 | 222.1 | top, top shield |  |
| 18 | Sacred Protector (16998) | 240.6 |  |  |  | 240.6 | 235.8 | 240.6 | 243.9 | 225.0 | 240.9 | 218.3 | top, top shield |  |
| 19 | Intricately Runed Shield (18696) | 233.3 |  |  |  | 233.3 | 228.6 | 233.3 | 237.5 | 217.8 | 243.4 | 225.6 | top |  |
| 20 | Demon Guard of Blocking (10366, suffix 1675) | 192.9 |  |  |  | 192.9 | 195.1 | 192.9 | 220.7 | 188.9 | 243.1 | 234.1 | top |  |
| 21 | Husk of Nerub'enkan (13529) | 235.8 |  |  |  | 235.8 | 230.7 | 235.8 | 242.4 | 218.3 | 238.3 | 216.3 | top |  |
| 22 | Triumphant Shield of the Defender (15687, suffix 990423) | 228.8 |  |  |  | 228.8 | 224.9 | 228.8 | 241.1 | 213.3 | 237.0 | 215.1 | top |  |
| 22 | Triumphant Shield of the Monkey (15687, suffix 614) | 228.9 |  |  |  | 228.9 | 226.4 | 228.9 | 241.0 | 214.3 | 240.5 | 222.8 | top |  |
| 23 | Heroic Guard of Blocking (15887, suffix 1676) | 190.1 |  |  |  | 190.1 | 192.4 | 190.1 | 217.9 | 186.3 | 240.6 | 231.8 | top |  |
| 24 | Avalanchion's Stony Hide (18673) | 233.4 |  |  |  | 233.4 | 229.7 | 233.4 | 238.3 | 220.4 | 240.4 | 219.2 | top |  |
| 25 | A Bigger Shield (260210) | 223.3 |  |  |  | 223.3 | 220.0 | 223.3 | 240.2 | 206.5 | 236.2 | 217.6 | top |  |
| 26 | Draconian Aegis of the Legion (22336) | 237.4 |  |  |  | 237.4 | 231.6 | 237.4 | 239.4 | 219.2 | 235.4 | 215.3 | top |  |
| 27 | Rattlecage Buckler (14528) | 238.0 |  |  |  | 238.0 | 231.0 | 238.0 | 238.4 | 217.7 | 234.5 | 215.7 | top, top shield |  |
| 28 | Observer's Shield (18485) | 229.2 |  |  |  | 229.2 | 237.7 | 229.2 | 230.6 | 210.7 | 226.9 | 207.5 | top, top shield |  |
| 29 | Burrow Barricade (274418) | 233.4 |  |  |  | 233.4 | 228.9 | 233.4 | 236.8 | 218.6 | 232.6 | 210.1 | top |  |
| 30 | Argent Defender (13243) | 233.7 |  |  |  | 233.7 | 228.5 | 233.7 | 236.4 | 217.2 | 232.8 | 211.5 | top |  |
| 31 | Engraved Wall of Blocking (10363, suffix 1674) | 184.1 |  |  |  | 184.1 | 186.5 | 184.1 | 211.8 | 180.8 | 234.2 | 225.8 | top |  |
| 32 | Glorious Shield of Blocking (14973, suffix 1674) | 184.1 |  |  |  | 184.1 | 186.5 | 184.1 | 211.8 | 180.8 | 234.2 | 225.8 | top |  |
| 33 | Dreadguard's Protector (18756) | 230.9 |  |  |  | 230.9 | 225.1 | 230.9 | 232.3 | 211.9 | 228.7 | 209.7 | top |  |
| 34 | Milli's Shield (18535) | 230.2 |  |  |  | 230.2 | 224.4 | 230.2 | 231.9 | 212.1 | 227.1 | 207.1 | top |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 22.6 |  |  |  | 22.6 | 26.6 | 22.6 | 34.4 | 27.0 | 37.5 | 35.7 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 22.6 |  |  |  | 22.6 | 26.6 | 22.6 | 34.4 | 27.0 | 37.5 | 35.7 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 22.6 |  |  |  | 22.6 | 26.6 | 22.6 | 34.4 | 27.0 | 37.5 | 35.7 | top held |  |
| 93 | Elegant Scepter of Agility (15940, suffix 267) | 14.0 |  |  |  | 14.0 | 17.0 | 14.0 | 26.8 | 14.5 | 29.6 | 32.5 | top held |  |
| 93 | Elegant Scepter of the Monkey (15940, suffix 611) | 20.6 |  |  |  | 20.6 | 24.1 | 20.6 | 31.3 | 24.6 | 34.1 | 32.4 | top held |  |
| 94 | Bonecaster's Star of Agility (15986, suffix 267) | 14.0 |  |  |  | 14.0 | 17.0 | 14.0 | 26.8 | 14.5 | 29.6 | 32.5 | top held |  |
| 94 | Bonecaster's Star of the Monkey (15986, suffix 611) | 20.6 |  |  |  | 20.6 | 24.1 | 20.6 | 31.3 | 24.6 | 34.1 | 32.4 | top held |  |
| 95 | Astral Orb of Agility (15987, suffix 267) | 14.0 |  |  |  | 14.0 | 17.0 | 14.0 | 26.8 | 14.5 | 29.6 | 32.5 | top held |  |
| 95 | Astral Orb of the Monkey (15987, suffix 611) | 20.6 |  |  |  | 20.6 | 24.1 | 20.6 | 31.3 | 24.6 | 34.1 | 32.4 | top held |  |
| 96 | Resplendent Orb of Agility (15988, suffix 267) | 14.0 |  |  |  | 14.0 | 17.0 | 14.0 | 26.8 | 14.5 | 29.6 | 32.5 | top held |  |
| 96 | Resplendent Orb of the Monkey (15988, suffix 611) | 20.6 |  |  |  | 20.6 | 24.1 | 20.6 | 31.3 | 24.6 | 34.1 | 32.4 | top held |  |
| 97 | Tome of Knowledge (13385) | 20.1 |  |  |  | 20.1 | 22.9 | 20.1 | 28.5 | 22.7 | 31.2 | 30.0 | top held |  |
| 98 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 18.5 |  |  |  | 18.5 | 21.7 | 18.5 | 28.2 | 22.1 | 30.7 | 29.2 | top held |  |
| 100 | Mystical Orb of Agility (15938, suffix 212) | 13.1 |  |  |  | 13.1 | 15.9 | 13.1 | 25.0 | 13.5 | 27.7 | 30.3 | top held |  |
| 101 | Councillor's Scepter of Agility (15939, suffix 212) | 13.1 |  |  |  | 13.1 | 15.9 | 13.1 | 25.0 | 13.5 | 27.7 | 30.3 | top held |  |
| 103 | Arachnidian Branch of Agility (15985, suffix 212) | 13.1 |  |  |  | 13.1 | 15.9 | 13.1 | 25.0 | 13.5 | 27.7 | 30.3 | top held |  |
| 103 | Arachnidian Branch of the Monkey (15985, suffix 608) | 18.5 |  |  |  | 18.5 | 21.7 | 18.5 | 28.2 | 22.1 | 30.7 | 29.2 | top held |  |
| 104 | Insurgent's Manifesto (271932) | 22.9 |  |  |  | 22.9 | 25.5 | 22.9 | 26.5 | 28.8 | 28.2 | 22.2 | top held |  |
| 105 | Despair's End (278405) | 23.6 |  |  |  | 23.6 | 25.8 | 23.6 | 26.6 | 28.3 | 28.2 | 23.0 | top held |  |
| 106 | Ancient Cornerstone Grimoire (17067) | 17.0 | 6.3 |  |  | 23.3 | 25.4 | 23.3 | 25.2 | 27.9 | 26.8 | 24.8 | top held |  |
| 124 | Furbolg Medicine Pouch (16768) | 11.2 |  |  |  | 11.2 | 12.8 | 11.2 | 13.4 | 14.9 | 14.3 | 10.7 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 1.2 |  |  |  | 1.2 | 2.0 | 1.2 | 1.6 | 3.0 | 2.0 | 2.5 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -15.1 |  |  |  | -15.1 | -15.7 | -15.1 | -27.0 | -10.0 | -28.3 | -29.5 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of the Maelstrom (272432) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 2 | Totem of Rage (22395) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top, current | yes |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

