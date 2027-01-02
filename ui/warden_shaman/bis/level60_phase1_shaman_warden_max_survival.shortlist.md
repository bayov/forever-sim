# Shortlist: shaman_warden_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `60a54f2da5f53a296730`, in 5m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 408.0 (below 440 Defense), miss+dodge+parry+block 66.2% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 408.0 (below 440 Defense), miss+dodge+parry+block 66.2% (below uncrushable).

Weights per point (the six largest):

- current: Parry 28.8562, Dodge 27.4528, Block 13.7962, Crit 6.8411, MeleeHaste 6.8305, Defense 4.1580
- below 8% hit: Parry 20.6980, Dodge 20.4870, Hit 12.7588, SpellHaste -6.0997, Crit 5.3666, MeleeHaste 5.0157
- above 8% hit: Parry 28.8562, Dodge 27.4528, Block 13.7962, Crit 6.8411, MeleeHaste 6.8305, Defense 4.1580
- below 440 Defense: Parry 28.7068, Dodge 27.1239, MeleeHaste 6.5547, Block 5.6778, Crit 5.5692, Defense 4.0704
- above 440 Defense: Dodge 12.1257, Parry 12.0722, Block -8.6251, MeleeHaste 4.8569, Expertise 4.4088, Crit 4.2675
- below uncrushable: Parry 17.5590, Dodge 17.1411, Expertise -3.7813, Block 3.5671, MeleeHaste 3.4982, Defense 3.2192
- above uncrushable: Parry 18.7817, Dodge 18.4098, MeleeHaste 4.4815, Crit 4.4583, SpellHaste -1.8865, Defense 1.7236

## head (40 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 127.7 |  |  |  | 127.7 | 115.9 | 127.7 | 132.0 | 95.9 | 94.9 | 85.5 | top, current | yes |
| 2 | Mask of the Dreadmother (278936) | 128.3 |  |  |  | 128.3 | 103.7 | 128.3 | 132.0 | 82.7 | 96.6 | 77.2 | top |  |
| 3 | Howling Peak Helm (279515) | 118.9 |  |  |  | 118.9 | 93.1 | 118.9 | 123.3 | 91.2 | 88.9 | 81.1 | top |  |
| 4 | Helm of Narv (2245) | 113.3 |  |  |  | 113.3 | 93.0 | 113.3 | 118.8 | 91.7 | 83.1 | 77.5 | top, guide |  |
| 5 | Roostkeeper's Visage (278273) | 115.2 |  |  |  | 115.2 | 100.8 | 115.2 | 116.7 | 80.8 | 83.8 | 71.0 | top |  |
| 6 | Outlaw's Collar (279253) | 109.1 |  |  |  | 109.1 | 85.2 | 109.1 | 111.8 | 83.0 | 75.0 | 71.6 | top |  |
| 7 | Beaststalker's Cap (16677) | 101.3 |  |  | 3.0 | 104.4 | 81.1 | 104.4 | 108.8 | 81.6 | 77.9 | 72.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Dinofrill Casque (280019) | 104.3 |  |  |  | 104.3 | 85.0 | 104.3 | 107.4 | 82.0 | 73.5 | 70.6 | top, guide |  |
| 9 | Backwood Helm (18421) | 96.9 |  |  |  | 96.9 | 73.0 | 96.9 | 99.4 | 72.4 | 68.8 | 65.7 | top, guide |  |
| 10 | Mask of Festering Madness (278237) | 94.3 |  |  |  | 94.3 | 87.8 | 94.3 | 98.4 | 69.5 | 69.8 | 61.7 | top |  |
| 11 | Savage Gladiator Helm (11729) | 89.8 |  |  | 3.6 | 93.4 | 78.5 | 93.4 | 98.0 | 77.7 | 69.6 | 65.9 | top, guide |  |
| 12 | Helmet of Ten Storms (16947) | 90.5 |  |  |  | 90.5 | 75.0 | 90.5 | 97.7 | 80.7 | 65.6 | 68.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Shapeshifter's Helm (270117) | 96.0 |  |  |  | 96.0 | 73.5 | 96.0 | 97.7 | 58.2 | 72.4 | 56.5 | top |  |
| 14 | Warbear Helm (252485) | 91.6 |  |  |  | 91.6 | 74.5 | 91.6 | 96.8 | 74.8 | 67.7 | 63.0 | top |  |
| 15 | Spiritcaller Headdress (280963) | 88.9 |  |  | 1.0 | 89.9 | 96.1 | 89.9 | 92.6 | 79.6 | 68.2 | 68.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 91.9 |  |  |  | 91.9 | 74.0 | 91.9 | 95.4 | 71.4 | 67.3 | 61.7 | top |  |
| 17 | Thaloruun, Crown of the Wild King (278488) | 94.4 |  |  |  | 94.4 | 79.1 | 94.4 | 92.8 | 74.5 | 63.3 | 65.3 | top |  |
| 18 | Spiritcaller Crown (280957) | 86.2 |  |  | 4.6 | 90.8 | 86.3 | 90.8 | 93.6 | 87.2 | 69.0 | 72.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Black Dragonscale Helm (252605) | 91.3 |  |  |  | 91.3 | 70.4 | 91.3 | 92.3 | 68.1 | 67.9 | 64.5 | top |  |
| 20 | Masterwork Circlet of the Monkey (10272, suffix 635) | 88.2 |  |  |  | 88.2 | 71.2 | 88.2 | 91.6 | 68.7 | 64.7 | 59.4 | top |  |
| 22 | Dreamcaller's Visage (278206) | 84.0 |  |  |  | 84.0 | 65.8 | 84.0 | 91.1 | 73.9 | 62.0 | 62.8 | top |  |
| 23 | Hood of Fractured Halls (278972) | 87.4 |  |  |  | 87.4 | 90.6 | 87.4 | 90.8 | 67.2 | 66.6 | 60.7 | top |  |
| 25 | Spiritcaller Helmet (280951) | 82.2 |  |  | 1.4 | 83.5 | 61.4 | 83.5 | 90.0 | 71.8 | 62.5 | 63.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 26 | Shadowcraft Cap (16707) | 82.7 |  |  | 3.0 | 85.8 | 61.6 | 85.8 | 89.7 | 63.4 | 63.2 | 57.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Phantomspeaker Mask (278450) | 84.9 |  |  |  | 84.9 | 68.0 | 84.9 | 89.4 | 73.4 | 61.3 | 63.9 | top |  |
| 30 | Helm of the Murkwatch (278417) | 80.9 |  |  |  | 80.9 | 83.3 | 80.9 | 86.6 | 72.8 | 61.3 | 61.4 | top |  |
| 33 | Face of The Five Thunders (227021) | 77.2 |  |  | 3.3 | 80.5 | 70.1 | 80.5 | 84.0 | 71.6 | 60.3 | 63.0 | top |  |
| 34 | Starsong Circlet (278457) | 66.1 |  |  |  | 66.1 | 83.8 | 66.1 | 68.2 | 58.2 | 50.0 | 49.7 | top |  |
| 42 | Crown of The Five Thunders (227013) | 73.5 |  |  | 3.3 | 76.7 | 61.1 | 76.7 | 80.4 | 66.0 | 55.6 | 58.2 | set partner |  |
| 45 | Coif of The Five Thunders (227002) | 74.7 |  |  | 3.3 | 78.0 | 70.7 | 78.0 | 79.3 | 68.3 | 58.2 | 60.6 | set partner |  |
| 46 | Mask of the Unforgiven (13404) | 64.1 |  |  |  | 64.1 | 79.3 | 64.1 | 64.5 | 41.0 | 44.9 | 38.0 | top |  |
| 57 | Coif of Elements (16667) | 63.0 |  |  | 3.7 | 66.7 | 54.6 | 66.7 | 71.2 | 59.7 | 52.4 | 52.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Wildheart Cowl (16720) | 39.9 |  |  | 4.7 | 44.6 | 30.2 | 44.6 | 48.3 | 38.1 | 35.1 | 35.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Mask (16698) | 39.7 |  |  | 3.7 | 43.4 | 31.6 | 43.4 | 47.1 | 38.7 | 34.3 | 34.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defias Enforcer's Mask (287019) | 44.5 |  |  |  | 44.5 | 42.8 | 44.5 | 45.0 | 44.5 | 28.5 | 32.7 | unvalued: set not in the sim |  |
| 121 | Devout Crown (16693) | 36.0 |  |  | 3.7 | 39.7 | 26.7 | 39.7 | 43.3 | 34.7 | 31.2 | 31.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Crown (16686) | 32.5 |  |  | 3.7 | 36.2 | 30.3 | 36.2 | 38.8 | 34.2 | 30.2 | 30.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | The Postmaster's Band (13390) | 33.4 |  |  | 2.2 | 35.5 | 25.7 | 35.5 | 38.6 | 31.8 | 28.7 | 28.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | 7.2 | 6.3 | 5.2 | 5.4 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 74.4 |  |  |  | 74.4 | 59.0 | 74.4 | 76.2 | 42.4 | 52.3 | 45.6 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 67.3 |  |  |  | 67.3 | 49.9 | 67.3 | 66.3 | 28.0 | 47.5 | 37.4 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 56.9 |  |  |  | 56.9 | 41.2 | 56.9 | 56.2 | 24.4 | 43.2 | 28.3 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 51.0 |  |  |  | 51.0 | 36.6 | 51.0 | 52.4 | 34.6 | 38.1 | 32.3 | top, guide |  |
| 5 | Verek's Collar (11755) | 50.8 |  |  |  | 50.8 | 39.7 | 50.8 | 51.2 | 25.8 | 34.9 | 31.5 | top, guide |  |
| 6 | Medallion of Grand Marshal Morris (13091) | 51.1 |  |  |  | 51.1 | 40.8 | 51.1 | 51.1 | 21.1 | 38.8 | 23.7 | top |  |
| 7 | Hunter's Trophy (278980) | 37.2 |  |  |  | 37.2 | 47.2 | 37.2 | 38.6 | 26.3 | 27.0 | 23.1 | top |  |
| 8 | Great Bear's Mark (278323) | 45.7 |  |  |  | 45.7 | 41.3 | 45.7 | 44.9 | 33.1 | 30.5 | 27.1 | top |  |
| 9 | Horn of Ve'han (275736) | 34.4 |  |  |  | 34.4 | 44.2 | 34.4 | 35.3 | 18.6 | 25.6 | 17.8 | top |  |
| 10 | Prismatic Pendant of Eluding (12048, suffix 1772) | 44.2 |  |  |  | 44.2 | 31.4 | 44.2 | 43.8 | 21.6 | 29.5 | 28.1 | top |  |
| 10 | Prismatic Pendant of the Monkey (12048, suffix 613) | 33.5 |  |  |  | 33.5 | 24.4 | 33.5 | 34.9 | 24.2 | 24.2 | 20.9 | top |  |
| 11 | Locket of Forbidden Love (279498) | 43.0 |  |  |  | 43.0 | 35.3 | 43.0 | 39.6 | 33.8 | 22.9 | 27.5 | top |  |
| 12 | Scout's Medallion (19534) | 41.4 |  |  |  | 41.4 | 29.3 | 41.4 | 42.6 | 28.2 | 30.1 | 25.4 | top |  |
| 13 | Jungle Necklace of Eluding (12046, suffix 1769) | 42.3 |  |  |  | 42.3 | 30.2 | 42.3 | 41.9 | 20.5 | 28.2 | 27.1 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 40.4 |  |  |  | 40.4 | 29.0 | 40.4 | 40.1 | 19.5 | 26.8 | 26.0 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1767) | 40.4 |  |  |  | 40.4 | 29.0 | 40.4 | 40.1 | 19.5 | 26.8 | 26.0 | top |  |
| 16 | Arctic Pendant of Eluding (12044, suffix 1764) | 38.6 |  |  |  | 38.6 | 27.7 | 38.6 | 38.2 | 18.4 | 25.4 | 24.9 | top |  |
| 17 | Mark of Captivity (287024) | 37.2 |  |  |  | 37.2 | 30.4 | 37.2 | 38.3 | 21.3 | 28.0 | 20.2 | top |  |
| 18 | Skywarden Pendant (278298) | 35.7 |  |  |  | 35.7 | 37.9 | 35.7 | 35.8 | 23.3 | 24.7 | 21.8 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 35.8 |  |  |  | 35.8 | 27.5 | 35.8 | 37.8 | 27.8 | 26.5 | 23.8 | top |  |
| 20 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 36.7 |  |  |  | 36.7 | 26.5 | 36.7 | 36.4 | 17.4 | 24.0 | 23.8 | top |  |
| 21 | Vermilion Necklace of Eluding (12027, suffix 1760) | 36.7 |  |  |  | 36.7 | 26.5 | 36.7 | 36.4 | 17.4 | 24.0 | 23.8 | top |  |
| 21 | Vermilion Necklace of the Defender (12027, suffix 990424) | 33.3 |  |  |  | 33.3 | 27.3 | 33.3 | 34.4 | 20.4 | 25.0 | 18.7 | top |  |
| 21 | Vermilion Necklace of the Monkey (12027, suffix 611) | 32.1 |  |  |  | 32.1 | 23.3 | 32.1 | 33.4 | 23.0 | 23.3 | 20.0 | top |  |
| 22 | Obsidian Pendant of Eluding (12035, suffix 1760) | 36.7 |  |  |  | 36.7 | 26.5 | 36.7 | 36.4 | 17.4 | 24.0 | 23.8 | top |  |
| 23 | Granite Necklace of Eluding (12036, suffix 1760) | 36.7 |  |  |  | 36.7 | 26.5 | 36.7 | 36.4 | 17.4 | 24.0 | 23.8 | top |  |
| 23 | Granite Necklace of the Defender (12036, suffix 990424) | 33.3 |  |  |  | 33.3 | 27.3 | 33.3 | 34.4 | 20.4 | 25.0 | 18.7 | top |  |
| 23 | Granite Necklace of the Monkey (12036, suffix 611) | 32.1 |  |  |  | 32.1 | 23.3 | 32.1 | 33.4 | 23.0 | 23.3 | 20.0 | top |  |
| 24 | Onyxia Tooth Pendant (18404) | 30.7 |  |  |  | 30.7 | 35.5 | 30.7 | 30.6 | 21.6 | 19.6 | 19.4 | top |  |
| 28 | Scout's Medallion (19535) | 33.1 |  |  |  | 33.1 | 23.5 | 33.1 | 34.1 | 22.6 | 24.1 | 20.3 | top |  |
| 29 | Woven Ivy Necklace (19159) | 31.6 |  |  |  | 31.6 | 23.5 | 31.6 | 33.0 | 23.2 | 23.4 | 20.5 | top |  |
| 30 | Shockseed Amulet (278546) | 32.9 |  |  |  | 32.9 | 29.4 | 32.9 | 32.3 | 26.7 | 21.3 | 23.1 | top |  |
| 31 | Whisperchain Amulet (278453) | 29.5 |  |  |  | 29.5 | 25.6 | 29.5 | 32.7 | 27.1 | 19.3 | 21.1 | top |  |
| 33 | Gorget of Remorse (278475) | 22.8 |  |  |  | 22.8 | 32.3 | 22.8 | 21.6 | 26.2 | 13.2 | 17.8 | top |  |
| 35 | Eskhandar's Collar (18205) | 25.3 |  |  | 3.0 | 28.3 | 24.1 | 28.3 | 28.7 | 24.3 | 18.8 | 20.7 | top |  |
| 70 | Lei of Lilies (1315) | 15.3 |  |  |  | 15.3 | 5.9 | 15.3 | 17.5 | 11.5 | 9.9 | 9.9 | unvalued: unmodelled use |  |

## shoulder (39 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 117.6 |  |  |  | 117.6 | 94.9 | 117.6 | 120.5 | 72.2 | 88.4 | 68.4 | top, current | yes |
| 2 | Darkspear Epaulets (272106) | 107.8 |  |  |  | 107.8 | 84.8 | 107.8 | 109.3 | 78.7 | 76.8 | 71.3 | top, guide |  |
| 3 | Defiler's Chain Pauldrons (20158) | 100.7 |  |  | 4.3 | 104.9 | 84.5 | 104.9 | 109.0 | 83.3 | 79.4 | 73.6 | top, guide |  |
| 4 | Skullforged Pauldrons (278925) | 99.2 |  |  |  | 99.2 | 78.6 | 99.2 | 102.5 | 76.3 | 74.7 | 68.5 | top |  |
| 5 | Spaulders of the King's Hunt (278410) | 96.7 |  |  |  | 96.7 | 91.8 | 96.7 | 100.4 | 76.0 | 72.3 | 66.9 | top |  |
| 6 | Defiler's Leather Shoulders (20194) | 88.1 |  |  | 4.3 | 92.4 | 75.9 | 92.4 | 95.7 | 73.0 | 69.7 | 64.4 | top |  |
| 7 | Defiler's Mail Pauldrons (20203) | 85.5 |  |  | 4.3 | 89.8 | 71.4 | 89.8 | 94.8 | 74.4 | 68.5 | 66.2 | top |  |
| 8 | Doomwarden Spaulders (278987) | 92.3 |  |  |  | 92.3 | 82.6 | 92.3 | 92.3 | 66.0 | 64.8 | 56.5 | top |  |
| 9 | Darkspear Pauldrons (272105) | 89.7 |  |  |  | 89.7 | 67.3 | 89.7 | 90.4 | 62.4 | 63.2 | 57.3 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 84.1 |  |  |  | 84.1 | 66.0 | 84.1 | 86.5 | 62.4 | 62.6 | 56.3 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 80.1 |  |  | 2.5 | 82.6 | 68.6 | 82.6 | 86.3 | 68.0 | 62.8 | 59.3 | top |  |
| 12 | Bone Golem Shoulders (18686) | 81.0 |  |  |  | 81.0 | 64.1 | 81.0 | 83.6 | 61.6 | 60.7 | 55.4 | top, guide |  |
| 13 | Beaststalker's Mantle (16679) | 75.6 |  |  | 3.0 | 78.7 | 62.4 | 78.7 | 82.6 | 63.6 | 58.5 | 55.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Spiritcaller Mantle (280962) | 77.2 |  |  | 1.0 | 78.2 | 69.8 | 78.2 | 80.9 | 69.9 | 57.5 | 59.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Golem Fitted Pauldrons (22212) | 76.5 |  |  |  | 76.5 | 62.3 | 76.5 | 79.9 | 61.3 | 56.4 | 52.6 | top |  |
| 16 | Gravesilk Mantle (278942) | 73.4 |  |  |  | 73.4 | 61.0 | 73.4 | 78.8 | 65.7 | 55.0 | 55.4 | top |  |
| 17 | Spiritcaller Spaulders (280956) | 72.9 |  |  | 4.6 | 77.5 | 75.1 | 77.5 | 78.6 | 75.9 | 57.0 | 62.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Demondash Spaulders (18320) | 75.6 |  |  |  | 75.6 | 62.4 | 75.6 | 78.5 | 59.8 | 56.3 | 52.3 | top |  |
| 19 | Spiritcaller Epaulets (280944) | 70.8 |  |  | 1.4 | 72.2 | 58.6 | 72.2 | 77.0 | 63.9 | 54.9 | 55.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 20 | Spaulders of Lost Paths (278421) | 72.9 |  |  |  | 72.9 | 69.5 | 72.9 | 75.3 | 54.9 | 53.7 | 48.2 | top |  |
| 21 | Twin Fang Mantle (278660) | 71.9 |  |  |  | 71.9 | 63.9 | 71.9 | 75.1 | 56.9 | 54.9 | 50.7 | top |  |
| 24 | Pauldrons of the Hollow God (278431) | 60.6 |  |  |  | 60.6 | 74.0 | 60.6 | 64.1 | 55.9 | 47.6 | 47.9 | top |  |
| 30 | Shadowcraft Spaulders (16708) | 67.1 |  |  | 3.0 | 70.1 | 55.8 | 70.1 | 71.7 | 50.0 | 52.4 | 45.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Spiritcaller Mantle (276540) | 67.4 |  |  | 1.0 | 68.4 | 60.9 | 68.4 | 70.6 | 60.8 | 49.7 | 52.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 34 | Spiritcaller Spaulders (273934) | 63.4 |  |  | 4.6 | 68.1 | 66.1 | 68.1 | 68.9 | 66.8 | 50.0 | 54.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 37 | Spiritcaller Epaulets (273938) | 61.5 |  |  | 1.4 | 62.9 | 51.1 | 62.9 | 67.1 | 55.7 | 47.8 | 48.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Pauldrons of The Five Thunders (227003) | 55.2 |  |  | 3.3 | 58.4 | 66.6 | 58.4 | 61.6 | 54.1 | 46.1 | 46.3 | top |  |
| 43 | Stormshroud Shoulders (15058) | 64.5 |  |  | 0.5 | 65.1 | 53.3 | 65.1 | 65.6 | 44.4 | 41.8 | 45.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Skyhowl Spaulder (278959) | 52.4 |  |  |  | 52.4 | 64.6 | 52.4 | 52.3 | 45.3 | 41.0 | 41.5 | top |  |
| 45 | Savage Gladiator Shoulders (277117) | 52.3 |  |  | 3.6 | 55.9 | 64.1 | 55.9 | 59.2 | 51.2 | 42.6 | 42.7 | top |  |
| 47 | Pauldrons of Elements (16669) | 57.1 |  |  | 3.7 | 60.8 | 52.4 | 60.8 | 63.8 | 53.5 | 46.2 | 46.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Mantle of The Five Thunders (227011) | 55.2 |  |  | 3.3 | 58.5 | 47.6 | 58.5 | 62.5 | 51.8 | 44.7 | 45.1 | set partner |  |
| 58 | Spaulders of The Five Thunders (227019) | 54.6 |  |  | 3.3 | 57.9 | 56.7 | 57.9 | 58.3 | 57.2 | 41.4 | 46.2 | set partner |  |
| 103 | Wildheart Spaulders (16718) | 34.4 |  |  | 4.7 | 39.1 | 30.7 | 39.1 | 41.9 | 35.2 | 31.2 | 31.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Mantle (16701) | 33.2 |  |  | 3.7 | 36.9 | 31.8 | 36.9 | 39.5 | 34.6 | 29.4 | 29.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Shoulderpads (276741) | 36.6 |  |  |  | 36.6 | 32.5 | 36.6 | 38.3 | 32.5 | 25.8 | 26.8 | unvalued: set not in the sim |  |
| 141 | Magister's Mantle (16689) | 23.3 |  |  | 3.7 | 27.0 | 23.0 | 27.0 | 28.8 | 25.6 | 22.8 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Devout Mantle (16695) | 20.5 |  |  | 3.7 | 24.2 | 16.4 | 24.2 | 26.2 | 21.3 | 20.0 | 20.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | 6.7 | 5.8 | 4.8 | 4.9 | unvalued: set not in the sim |  |

## back (29 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 75.2 |  |  |  | 75.2 | 55.1 | 75.2 | 76.0 | 44.8 | 52.1 | 48.3 | top, guide |  |
| 2 | Regent's Veil (278550) | 52.4 |  |  |  | 52.4 | 56.7 | 52.4 | 55.2 | 37.8 | 38.8 | 32.4 | top |  |
| 3 | Redoubt Cloak (18495) | 54.5 |  |  |  | 54.5 | 44.6 | 54.5 | 56.0 | 31.8 | 40.5 | 29.7 | top, guide |  |
| 4 | Omenfur Pelt (278962) | 52.5 |  |  |  | 52.5 | 54.9 | 52.5 | 53.9 | 36.4 | 38.4 | 32.9 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 51.8 |  |  |  | 51.8 | 48.8 | 51.8 | 48.5 | 35.7 | 32.9 | 29.6 | top, current | yes |
| 6 | Shroud of Bygone Thrones (278514) | 47.6 |  |  |  | 47.6 | 36.4 | 47.6 | 49.8 | 36.7 | 36.3 | 32.9 | top |  |
| 7 | Phantom Commander Cloak (278259) | 49.5 |  |  |  | 49.5 | 34.5 | 49.5 | 49.5 | 30.3 | 37.0 | 30.3 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 46.9 |  |  |  | 46.9 | 34.2 | 46.9 | 48.2 | 32.5 | 34.3 | 29.4 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 45.8 |  |  |  | 45.8 | 37.1 | 45.8 | 48.1 | 36.7 | 33.9 | 31.3 | top, guide |  |
| 10 | Cloak of Warding (18413) | 44.5 |  |  |  | 44.5 | 39.4 | 44.5 | 45.0 | 27.5 | 33.9 | 26.8 | top |  |
| 11 | Cloak of the Unerring (278412) | 38.8 |  |  |  | 38.8 | 44.3 | 38.8 | 40.8 | 31.1 | 29.5 | 27.3 | top |  |
| 12 | The Emperor's New Cape (11930) | 41.3 |  |  |  | 41.3 | 32.2 | 41.3 | 43.6 | 32.6 | 29.8 | 27.0 | top, guide |  |
| 13 | Predator's Shroud (287044) | 41.6 |  |  |  | 41.6 | 32.3 | 41.6 | 43.6 | 32.2 | 30.4 | 27.4 | top |  |
| 14 | Bloodmoon Cloak (12967) | 41.2 |  |  |  | 41.2 | 34.1 | 41.2 | 43.1 | 29.6 | 29.6 | 24.9 | top |  |
| 15 | Stalwart Cloak (272415) | 33.0 |  |  |  | 33.0 | 41.9 | 33.0 | 35.4 | 30.0 | 23.8 | 23.6 | top |  |
| 16 | Decayer's Drape (278270) | 27.9 |  |  |  | 27.9 | 40.1 | 27.9 | 27.4 | 22.8 | 20.5 | 20.3 | top |  |
| 17 | Blisterbane Wrap (12552) | 37.6 |  |  |  | 37.6 | 27.3 | 37.6 | 39.7 | 25.7 | 27.9 | 23.5 | top |  |
| 18 | Eskhandar's Pelt (18204) | 27.6 |  |  | 3.0 | 30.5 | 39.3 | 30.5 | 30.8 | 26.2 | 20.5 | 22.5 | top |  |
| 19 | Master's Cloak of the Defender (10249, suffix 990424) | 37.6 |  |  |  | 37.6 | 31.5 | 37.6 | 38.9 | 24.3 | 28.3 | 22.0 | top |  |
| 20 | Adventurer's Cape of the Defender (10258, suffix 990424) | 37.6 |  |  |  | 37.6 | 31.5 | 37.6 | 38.9 | 24.3 | 28.3 | 22.0 | top |  |
| 21 | Masterwork Cape of the Defender (10267, suffix 990424) | 37.6 |  |  |  | 37.6 | 31.5 | 37.6 | 38.9 | 24.3 | 28.3 | 22.0 | top |  |
| 22 | Supreme Cape of the Defender (15437, suffix 990424) | 37.6 |  |  |  | 37.6 | 31.5 | 37.6 | 38.9 | 24.3 | 28.3 | 22.0 | top |  |
| 23 | Astral Veil (278539) | 27.4 |  |  |  | 27.4 | 38.1 | 27.4 | 29.3 | 25.7 | 21.9 | 21.7 | top |  |
| 27 | Eternal Cloak of the Defender (14331, suffix 990244) | 35.8 |  |  |  | 35.8 | 30.0 | 35.8 | 37.0 | 22.6 | 26.9 | 20.7 | top |  |
| 32 | Cloak of Wild Majesty (280205) | 34.7 |  |  |  | 34.7 | 20.7 | 34.7 | 36.6 | 28.8 | 24.7 | 24.3 | top |  |
| 34 | Cloak of Earth and Sky (279270) | 32.7 |  |  |  | 32.7 | 22.6 | 32.7 | 35.9 | 27.9 | 23.6 | 23.4 | top |  |
| 41 | Fel Cape (279269) | 34.1 |  |  |  | 34.1 | 28.6 | 34.1 | 35.2 | 29.2 | 21.6 | 23.4 | top |  |
| 42 | Drape of the Black Thorn (278215) | 34.2 |  |  |  | 34.2 | 29.4 | 34.2 | 35.1 | 29.4 | 22.5 | 24.4 | top |  |
| 52 | Phantasmal Cloak (18689) | 30.2 |  |  |  | 30.2 | 27.4 | 30.2 | 32.3 | 27.6 | 22.9 | 22.9 | top |  |

## chest (44 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 143.1 |  |  |  | 143.1 | 114.5 | 143.1 | 146.2 | 110.1 | 102.4 | 98.0 | top, current | yes |
| 2 | Warhide Vest (278973) | 137.6 |  |  |  | 137.6 | 109.6 | 137.6 | 142.6 | 106.8 | 102.9 | 94.6 | top |  |
| 3 | Dreambound Husk (278429) | 133.6 |  |  |  | 133.6 | 109.7 | 133.6 | 136.6 | 83.2 | 102.5 | 80.8 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 124.4 |  |  |  | 124.4 | 99.7 | 124.4 | 128.9 | 99.3 | 90.8 | 89.3 | top |  |
| 5 | Wildfang Chainmail (278544) | 118.4 |  |  |  | 118.4 | 108.1 | 118.4 | 122.8 | 93.1 | 88.8 | 82.4 | top |  |
| 6 | Tunic of the Restless (278449) | 110.2 |  |  |  | 110.2 | 101.7 | 110.2 | 116.3 | 82.3 | 81.1 | 71.8 | top |  |
| 7 | Beaststalker's Tunic (16674) | 107.6 |  |  | 3.0 | 110.6 | 87.6 | 110.6 | 115.0 | 86.6 | 83.6 | 77.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Savage Gladiator Chain (11726) | 105.1 |  |  | 3.6 | 108.7 | 92.0 | 108.7 | 110.8 | 87.3 | 78.0 | 77.5 | top, guide |  |
| 9 | Spiritcaller Armor (280955) | 101.7 |  |  | 4.6 | 106.3 | 96.4 | 106.3 | 110.4 | 96.0 | 81.2 | 83.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Breastplate of Bloodthirst (12757) | 105.8 |  |  |  | 105.8 | 94.7 | 105.8 | 109.3 | 78.0 | 79.0 | 70.3 | top |  |
| 11 | Ogre Forged Hauberk (18530) | 105.9 |  |  |  | 105.9 | 86.2 | 105.9 | 108.1 | 81.7 | 76.6 | 73.3 | top, guide |  |
| 12 | Spiritcaller Embrace (280961) | 101.9 |  |  | 1.0 | 102.9 | 88.0 | 102.9 | 107.4 | 90.8 | 75.9 | 78.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Bloodmail Hauberk (14611) | 95.1 |  |  | 4.2 | 99.3 | 81.2 | 99.3 | 103.8 | 76.5 | 72.4 | 74.5 | top |  |
| 14 | Spiritcaller Breastplate (280950) | 95.9 |  |  | 1.4 | 97.2 | 78.7 | 97.2 | 103.7 | 85.9 | 73.7 | 74.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 15 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 99.5 |  |  |  | 99.5 | 81.3 | 99.5 | 103.4 | 78.2 | 73.1 | 67.6 | top |  |
| 16 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 99.5 |  |  |  | 99.5 | 81.3 | 99.5 | 103.4 | 78.2 | 73.1 | 67.6 | top |  |
| 17 | Scales of the Devourer (282027) | 98.7 |  |  |  | 98.7 | 84.7 | 98.7 | 102.9 | 81.4 | 75.0 | 71.1 | top |  |
| 18 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 99.0 |  |  |  | 99.0 | 80.8 | 99.0 | 102.8 | 77.7 | 72.7 | 67.2 | top |  |
| 19 | Royal Decorated Armor (11820) | 97.7 |  |  |  | 97.7 | 82.6 | 97.7 | 102.6 | 81.2 | 72.1 | 68.5 | top |  |
| 20 | Chain of the Dark Elder (278314) | 99.4 |  |  |  | 99.4 | 84.6 | 99.4 | 102.1 | 79.2 | 79.2 | 74.5 | top |  |
| 21 | Songbird Blouse (13378) | 98.9 |  |  |  | 98.9 | 80.8 | 98.9 | 102.0 | 66.0 | 74.4 | 60.7 | top |  |
| 22 | Ritualforged Breastplate (280210) | 94.4 |  |  |  | 94.4 | 99.7 | 94.4 | 100.0 | 86.9 | 73.8 | 74.2 | top |  |
| 25 | Furbolg Rib Protector (280084) | 94.9 |  |  |  | 94.9 | 96.3 | 94.9 | 98.2 | 73.4 | 69.9 | 64.2 | top, guide |  |
| 26 | Scarletfang Vest (278935) | 93.9 |  |  |  | 93.9 | 97.8 | 93.9 | 91.5 | 65.3 | 65.3 | 59.4 | top |  |
| 28 | Dawn Armor (252483) | 96.2 |  |  |  | 96.2 | 82.9 | 96.2 | 95.5 | 61.8 | 68.8 | 60.4 | top |  |
| 32 | Shadowcraft Tunic (16721) | 86.8 |  |  | 3.0 | 89.8 | 73.9 | 89.8 | 92.8 | 63.3 | 66.2 | 58.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Chain of The Five Thunders (227024) | 85.9 |  |  | 3.3 | 89.2 | 81.0 | 89.2 | 92.7 | 80.3 | 67.5 | 70.0 | top |  |
| 35 | Vest of the Lightless Sky (278509) | 90.9 |  |  |  | 90.9 | 86.0 | 90.9 | 92.0 | 68.6 | 64.5 | 62.6 | top |  |
| 37 | Spiderchitin Wrap (280016) | 56.1 |  | 30.6 |  | 86.6 | 80.6 | 86.6 | 90.8 | 81.8 | 72.4 | 72.2 | top |  |
| 38 | Breastplate of the Drowned Moon (278931) | 88.4 |  |  |  | 88.4 | 79.6 | 88.4 | 90.8 | 78.4 | 64.7 | 68.4 | top |  |
| 40 | Tunic of The Five Thunders (227016) | 81.5 |  |  | 3.3 | 84.8 | 69.5 | 84.8 | 88.8 | 73.4 | 61.8 | 64.4 | set partner |  |
| 42 | Blightbark Hauberk (278251) | 80.8 |  |  |  | 80.8 | 88.3 | 80.8 | 86.1 | 71.9 | 61.6 | 62.1 | top |  |
| 45 | Vest of The Five Thunders (227004) | 81.3 |  |  | 3.3 | 84.6 | 73.2 | 84.6 | 87.6 | 72.9 | 64.5 | 64.9 | set partner |  |
| 55 | Vest of Elements (16666) | 73.3 |  |  | 3.7 | 77.0 | 71.1 | 77.0 | 80.2 | 69.9 | 60.4 | 60.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Defias Enforcer's Chest (287020) | 76.1 |  |  |  | 76.1 | 59.0 | 76.1 | 78.3 | 55.4 | 57.2 | 50.8 | unvalued: set not in the sim |  |
| 100 | Stormshroud Armor (15056) | 59.2 |  |  | 0.5 | 59.7 | 49.2 | 59.7 | 57.5 | 37.4 | 35.7 | 41.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 102 | Dragonscale Breastplate (8367) | 54.3 |  |  |  | 54.3 | 50.7 | 54.3 | 59.6 | 50.5 | 40.1 | 40.8 | unvalued: unmodelled use |  |
| 111 | Cadaverous Armor (14637) | 52.4 |  |  | 1.6 | 54.0 | 47.9 | 54.0 | 56.0 | 43.0 | 40.0 | 40.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 115 | Wildheart Vest (16706) | 46.1 |  |  | 4.7 | 50.8 | 35.4 | 50.8 | 55.0 | 43.7 | 39.0 | 39.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Dreadmist Robe (16700) | 48.0 |  |  | 3.7 | 51.7 | 40.0 | 51.7 | 54.7 | 44.2 | 38.5 | 38.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Devout Robe (16690) | 38.0 |  |  | 3.7 | 41.7 | 28.6 | 41.7 | 45.4 | 36.4 | 32.7 | 32.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | The Postmaster's Tunic (13388) | 38.8 |  |  | 2.2 | 41.0 | 31.0 | 41.0 | 44.4 | 36.8 | 32.5 | 32.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 178 | Magister's Robes (16688) | 33.8 |  |  | 3.7 | 37.5 | 28.3 | 37.5 | 40.5 | 34.0 | 30.7 | 30.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 240 | Twilight Cultist Robe (20407) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | 8.9 | 7.7 | 6.4 | 6.6 | unvalued: set not in the sim |  |

## wrist (35 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 77.5 |  |  |  | 77.5 | 73.0 | 77.5 | 80.2 | 58.5 | 57.8 | 52.2 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 59.3 |  |  |  | 59.3 | 63.4 | 59.3 | 60.9 | 41.8 | 43.5 | 37.8 | top |  |
| 3 | Sky-Shorn Bracers (278473) | 60.4 |  |  |  | 60.4 | 47.1 | 60.4 | 62.1 | 45.4 | 45.6 | 41.4 | top |  |
| 4 | Astral Bindings (278300) | 61.6 |  |  |  | 61.6 | 55.1 | 61.6 | 61.6 | 44.5 | 42.6 | 37.5 | top |  |
| 5 | Beaststalker's Bindings (16681) | 55.1 |  |  | 3.0 | 58.1 | 45.9 | 58.1 | 59.7 | 43.5 | 43.6 | 39.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Forest Stalker's Bracers (19587) | 58.1 |  |  |  | 58.1 | 43.8 | 58.1 | 59.5 | 40.9 | 43.7 | 38.0 | top |  |
| 7 | Magistrate's Cuffs (18726) | 57.6 |  |  |  | 57.6 | 47.6 | 57.6 | 59.2 | 34.6 | 42.8 | 32.1 | top |  |
| 8 | Destructive Bindings (278948) | 55.4 |  |  |  | 55.4 | 51.4 | 55.4 | 56.6 | 40.9 | 39.4 | 35.9 | top |  |
| 9 | Bands of the Abyss (278435) | 54.0 |  |  |  | 54.0 | 40.9 | 54.0 | 55.4 | 38.3 | 40.1 | 35.0 | top |  |
| 10 | Stillwind's Bindings (278502) | 53.5 |  |  |  | 53.5 | 53.6 | 53.5 | 55.3 | 39.1 | 39.2 | 34.6 | top |  |
| 11 | Bracers of Unending Watch (278978) | 52.8 |  |  |  | 52.8 | 38.6 | 52.8 | 54.9 | 45.4 | 37.8 | 37.6 | top |  |
| 12 | Rubicund Armguards (11679) | 50.5 |  |  |  | 50.5 | 41.1 | 50.5 | 53.0 | 40.9 | 37.0 | 34.5 | top, guide |  |
| 13 | Forest Stalker's Bracers (19589) | 51.4 |  |  |  | 51.4 | 38.6 | 51.4 | 52.6 | 36.0 | 38.5 | 33.5 | top |  |
| 14 | Malefic Bracers (18700) | 49.2 |  |  |  | 49.2 | 39.4 | 49.2 | 51.4 | 35.9 | 35.9 | 30.8 | top |  |
| 15 | Marksman Bands (18296) | 49.3 |  |  |  | 49.3 | 39.1 | 49.3 | 50.9 | 37.1 | 36.3 | 32.8 | top |  |
| 16 | Bracers of Elsewhere (278943) | 49.9 |  |  |  | 49.9 | 47.1 | 49.9 | 50.6 | 42.8 | 37.2 | 37.2 | top |  |
| 17 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 48.5 |  |  |  | 48.5 | 39.1 | 48.5 | 50.6 | 37.7 | 35.7 | 32.6 | top |  |
| 18 | Snowdrift Bindings (278321) | 47.8 |  |  |  | 47.8 | 41.4 | 47.8 | 50.2 | 43.1 | 35.4 | 36.6 | top |  |
| 19 | Vambraces of Echoing Stone (279494) | 49.1 |  |  |  | 49.1 | 44.7 | 49.1 | 50.1 | 43.4 | 35.5 | 37.9 | top |  |
| 20 | Masterwork Bracers of the Monkey (10265, suffix 611) | 48.2 |  |  |  | 48.2 | 38.8 | 48.2 | 50.1 | 37.4 | 35.3 | 32.4 | top |  |
| 21 | Bracers of Natural Order (278458) | 46.9 |  |  |  | 46.9 | 42.6 | 46.9 | 49.9 | 43.3 | 37.1 | 37.2 | top |  |
| 23 | Shadowcraft Bracers (16710) | 45.2 |  |  | 3.0 | 48.2 | 36.6 | 48.2 | 49.4 | 34.6 | 36.2 | 31.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Tranquil Wristguards (279256) | 45.4 |  |  |  | 45.4 | 40.5 | 45.4 | 48.5 | 41.6 | 35.0 | 35.1 | top, guide |  |
| 30 | Stormroot Bindings (278213) | 43.4 |  |  |  | 43.4 | 37.2 | 43.4 | 46.0 | 39.2 | 33.9 | 34.0 | top |  |
| 36 | Demon Howl Wristguards (18394) | 41.8 |  |  |  | 41.8 | 37.2 | 41.8 | 44.8 | 38.1 | 30.4 | 30.3 | top |  |
| 37 | Bands of The Five Thunders (227017) | 39.0 |  |  | 3.3 | 42.3 | 38.6 | 42.3 | 44.7 | 39.2 | 33.8 | 33.9 | top |  |
| 42 | Bindings of The Five Thunders (227001) | 38.7 |  |  | 3.3 | 42.0 | 39.0 | 42.0 | 43.0 | 37.0 | 32.5 | 32.5 | set partner |  |
| 44 | Slashclaw Bracers (13211) | 40.7 |  |  |  | 40.7 | 42.5 | 40.7 | 42.8 | 30.9 | 29.5 | 27.6 | top, guide |  |
| 46 | Time-Forgotten Bindings (287041) | 35.4 |  |  |  | 35.4 | 42.1 | 35.4 | 38.1 | 31.3 | 25.4 | 25.4 | top |  |
| 51 | Bracers of The Five Thunders (227009) | 35.1 |  |  | 3.3 | 38.3 | 29.8 | 38.3 | 41.1 | 33.6 | 29.5 | 29.8 | set partner |  |
| 67 | Bindings of Elements (16671) | 30.6 |  |  | 3.7 | 34.3 | 30.4 | 34.3 | 36.7 | 30.1 | 26.5 | 26.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Bracers (16703) | 22.4 |  |  | 3.7 | 26.1 | 20.0 | 26.1 | 28.2 | 23.6 | 20.6 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Bracers (16697) | 18.0 |  |  | 3.7 | 21.7 | 14.4 | 21.7 | 23.6 | 18.7 | 17.0 | 17.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Bindings (16683) | 19.0 |  |  | 3.7 | 22.7 | 17.2 | 22.7 | 23.6 | 18.9 | 17.6 | 17.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Wildheart Bracers (16714) | 14.0 |  |  | 4.7 | 18.7 | 16.8 | 18.7 | 19.5 | 17.8 | 16.9 | 17.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felclaw Gauntlets (278655) | 96.6 |  |  |  | 96.6 | 76.0 | 96.6 | 100.1 | 74.0 | 72.1 | 65.7 | top |  |
| 2 | Mourning Handguards (279257) | 95.9 |  |  |  | 95.9 | 75.4 | 95.9 | 99.7 | 74.1 | 71.4 | 65.2 | top, guide |  |
| 3 | Mooncrusher Handguards (278924) | 89.0 |  |  |  | 89.0 | 80.2 | 89.0 | 89.3 | 65.1 | 62.8 | 55.7 | top, current | yes |
| 4 | Longwatch Handguards (278205) | 89.2 |  |  |  | 89.2 | 67.7 | 89.2 | 89.2 | 62.0 | 64.6 | 59.3 | top |  |
| 5 | Raider Gloves (272099) | 86.5 |  |  |  | 86.5 | 65.3 | 86.5 | 89.0 | 61.7 | 64.4 | 56.3 | top |  |
| 6 | Quickdraw Gloves (18377) | 87.3 |  |  |  | 87.3 | 68.8 | 87.3 | 88.6 | 50.3 | 64.8 | 52.6 | top |  |
| 7 | Gauntlets of Deftness (22410) | 84.5 |  |  |  | 84.5 | 67.4 | 84.5 | 87.1 | 64.1 | 62.9 | 57.2 | top, guide |  |
| 8 | Gloves of Bitter Service (278464) | 81.4 |  |  |  | 81.4 | 85.9 | 81.4 | 81.2 | 52.0 | 59.2 | 47.9 | top |  |
| 9 | Talons of the Iron Raven (279503) | 84.9 |  |  |  | 84.9 | 76.3 | 84.9 | 81.3 | 61.1 | 56.7 | 52.4 | top |  |
| 10 | Albinofur Grips (280026) | 72.3 |  | 8.8 |  | 81.1 | 68.2 | 81.1 | 84.4 | 66.9 | 61.7 | 58.1 | top |  |
| 11 | Gloves of Stolen Divinity (280209) | 81.7 |  |  |  | 81.7 | 62.9 | 81.7 | 82.6 | 58.5 | 58.3 | 54.0 | top |  |
| 12 | Desertstalkers's Gauntlets (20713) | 78.3 |  |  |  | 78.3 | 62.3 | 78.3 | 81.5 | 61.1 | 58.2 | 53.4 | top |  |
| 13 | Legionmaster's Handgrips (278988) | 66.9 |  |  |  | 66.9 | 78.3 | 66.9 | 67.1 | 56.9 | 47.3 | 49.7 | top |  |
| 14 | Plaguebat Fur Gloves (18744) | 73.4 |  |  |  | 73.4 | 58.3 | 73.4 | 78.0 | 50.1 | 54.6 | 44.6 | top |  |
| 15 | Godhunter Grips (278390) | 74.1 |  |  |  | 74.1 | 64.5 | 74.1 | 76.8 | 55.6 | 55.8 | 50.1 | top |  |
| 16 | Spiritcaller Grips (280952) | 63.3 |  |  | 4.6 | 68.0 | 75.3 | 68.0 | 71.5 | 63.0 | 54.6 | 54.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Raider Gloves (272100) | 73.2 |  |  |  | 73.2 | 55.2 | 73.2 | 75.2 | 52.0 | 54.5 | 47.7 | top |  |
| 18 | Raider Handguards (272101) | 70.4 |  |  |  | 70.4 | 63.3 | 70.4 | 74.6 | 64.7 | 54.3 | 54.6 | top |  |
| 19 | Scalegut Clenchers (275616) | 70.9 |  |  |  | 70.9 | 58.3 | 70.9 | 74.1 | 57.5 | 52.0 | 48.6 | top, guide |  |
| 20 | Beaststalker's Gloves (16676) | 67.5 |  |  | 3.0 | 70.6 | 52.4 | 70.6 | 73.6 | 53.9 | 52.9 | 49.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Thunderwake Handguards (278510) | 61.6 |  |  |  | 61.6 | 73.5 | 61.6 | 65.5 | 56.7 | 47.0 | 47.0 | top |  |
| 22 | Soulwake Gauntlets (278438) | 69.4 |  |  |  | 69.4 | 55.0 | 69.4 | 72.9 | 59.2 | 48.4 | 50.7 | top |  |
| 23 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 69.8 |  |  |  | 69.8 | 55.9 | 69.8 | 72.4 | 53.8 | 51.2 | 46.7 | top |  |
| 24 | Voone's Vice Grips (13963) | 61.6 |  |  |  | 61.6 | 70.4 | 61.6 | 64.4 | 50.2 | 45.0 | 42.4 | top, guide |  |
| 25 | Savage Gladiator Grips (11730) | 63.4 |  |  | 3.6 | 67.0 | 55.6 | 67.0 | 70.1 | 55.7 | 51.2 | 48.6 | top |  |
| 26 | Starbreaker Gauntlets (278496) | 67.3 |  |  |  | 67.3 | 61.5 | 67.3 | 69.4 | 60.2 | 51.0 | 53.7 | top |  |
| 29 | Spiritcaller Gauntlets (280949) | 63.8 |  |  | 1.4 | 65.1 | 57.5 | 65.1 | 69.0 | 60.1 | 51.0 | 51.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Spiritcaller Gloves (280958) | 63.5 |  |  | 1.0 | 64.5 | 64.9 | 64.5 | 68.8 | 57.1 | 49.2 | 49.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 34 | Spiritcaller Grips (273933) | 54.8 |  |  | 4.6 | 59.4 | 66.3 | 59.4 | 62.5 | 55.1 | 47.9 | 48.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 38 | Skyfury Gauntlets (20133) | 54.7 |  |  |  | 54.7 | 62.5 | 54.7 | 56.2 | 48.1 | 38.3 | 40.7 | top |  |
| 43 | Spiritcaller Gauntlets (273937) | 55.3 |  |  | 1.4 | 56.7 | 50.0 | 56.7 | 60.0 | 52.3 | 44.4 | 44.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 44 | Shadowcraft Gloves (16712) | 54.5 |  |  | 3.0 | 57.5 | 40.7 | 57.5 | 59.9 | 41.9 | 43.1 | 39.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Spiritcaller Gloves (276539) | 55.2 |  |  | 1.0 | 56.2 | 57.1 | 56.2 | 59.9 | 49.8 | 42.9 | 43.1 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 53 | Fists of The Five Thunders (227022) | 52.3 |  |  | 3.3 | 55.6 | 50.1 | 55.6 | 57.1 | 49.4 | 41.0 | 43.4 | set partner |  |
| 60 | Bloodmail Gauntlets (14615) | 50.4 |  |  | 4.2 | 54.6 | 48.9 | 54.6 | 56.1 | 48.3 | 40.0 | 42.5 | set partner |  |
| 61 | Gauntlets of The Five Thunders (227006) | 49.2 |  |  | 3.3 | 52.4 | 55.9 | 52.4 | 56.0 | 47.0 | 40.6 | 40.8 | set partner |  |
| 72 | Grasp of The Five Thunders (227014) | 46.0 |  |  | 3.3 | 49.3 | 36.6 | 49.3 | 53.0 | 42.4 | 37.5 | 37.9 | set partner |  |
| 110 | Gauntlets of Elements (16672) | 35.8 |  |  | 3.7 | 39.5 | 40.7 | 39.5 | 42.2 | 33.7 | 30.5 | 31.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Cadaverous Gloves (14640) | 31.8 |  |  | 1.6 | 33.5 | 31.1 | 33.5 | 35.3 | 30.7 | 26.0 | 26.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 131 | Dreadmist Wraps (16705) | 27.4 |  |  | 3.7 | 31.1 | 33.0 | 31.1 | 34.1 | 26.5 | 23.2 | 23.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Stormshroud Gloves (21278) | 18.9 |  |  | 0.5 | 19.4 | 30.3 | 19.4 | 18.6 | 15.6 | 11.8 | 14.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 146 | Magister's Gloves (16684) | 23.9 |  |  | 3.7 | 27.7 | 17.5 | 27.7 | 30.2 | 23.6 | 21.8 | 21.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Gloves (16692) | 23.0 |  |  | 3.7 | 26.7 | 15.6 | 26.7 | 29.3 | 22.1 | 20.5 | 20.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Gloves (16717) | 17.8 |  |  | 4.7 | 22.5 | 11.4 | 22.5 | 24.4 | 17.5 | 17.8 | 18.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 133.9 |  |  |  | 133.9 | 102.8 | 133.9 | 135.3 | 74.8 | 100.8 | 75.0 | top, current | yes |
| 2 | Darklash Girdle (278951) | 100.6 |  |  |  | 100.6 | 78.5 | 100.6 | 102.7 | 75.7 | 72.3 | 68.0 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 97.7 |  |  |  | 97.7 | 76.1 | 97.7 | 99.7 | 65.1 | 68.8 | 65.1 | top, guide |  |
| 4 | Belt of Endless Marches (278256) | 92.9 |  |  |  | 92.9 | 67.1 | 92.9 | 95.7 | 66.1 | 69.3 | 61.7 | top |  |
| 5 | Veilpiercer Girdle (280070) | 81.6 |  |  |  | 81.6 | 61.4 | 81.6 | 83.3 | 44.9 | 60.6 | 44.7 | top |  |
| 6 | Lover's Guile (278965) | 76.4 |  |  |  | 76.4 | 74.2 | 76.4 | 79.1 | 56.3 | 56.9 | 50.5 | top |  |
| 7 | Mugger's Belt (18505) | 38.1 |  | 39.0 |  | 77.1 | 71.7 | 77.1 | 78.2 | 71.7 | 63.7 | 65.6 | top |  |
| 8 | Vosh'gajin's Strand (13962) | 77.9 |  |  |  | 77.9 | 62.5 | 77.9 | 77.0 | 40.8 | 52.3 | 46.8 | top |  |
| 9 | Scalegut Belt (275617) | 71.5 |  |  |  | 71.5 | 57.5 | 71.5 | 74.3 | 56.1 | 52.5 | 48.3 | top, guide |  |
| 10 | Sash of the Grand Hunt (22207) | 70.5 |  |  |  | 70.5 | 56.0 | 70.5 | 73.3 | 54.6 | 52.1 | 47.7 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 68.5 |  |  |  | 68.5 | 55.7 | 68.5 | 71.7 | 54.7 | 50.0 | 46.3 | top |  |
| 12 | Bloodmail Belt (14614) | 64.6 |  |  | 4.2 | 68.8 | 56.8 | 68.8 | 71.5 | 55.5 | 53.3 | 49.9 | top |  |
| 13 | Warbelt of the Wildlord (279497) | 65.6 |  |  |  | 65.6 | 69.9 | 65.6 | 69.9 | 60.4 | 51.6 | 51.7 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 68.1 |  |  |  | 68.1 | 56.8 | 68.1 | 69.6 | 39.2 | 51.6 | 38.0 | top |  |
| 15 | Girdle of Soothing Winds (278295) | 66.1 |  |  |  | 66.1 | 57.6 | 66.1 | 68.7 | 58.9 | 48.1 | 50.3 | top |  |
| 16 | Foresight Girdle of the Monkey (13387, suffix 622) | 65.5 |  |  |  | 65.5 | 53.0 | 65.5 | 68.1 | 51.2 | 48.0 | 44.2 | top |  |
| 16 | Foresight Girdle of the Monkey (13387, suffix 621) | 66.0 |  |  |  | 66.0 | 53.1 | 66.0 | 68.5 | 51.0 | 48.4 | 44.3 | top |  |
| 17 | Waistband of Ala'ro (278320) | 62.2 |  |  |  | 62.2 | 68.4 | 62.2 | 66.3 | 57.4 | 47.7 | 47.6 | top |  |
| 18 | Starcaller Cord (279489) | 65.4 |  |  |  | 65.4 | 59.9 | 65.4 | 68.1 | 58.5 | 50.0 | 50.0 | top |  |
| 19 | Warpwood Binding (18393) | 67.2 |  |  |  | 67.2 | 53.6 | 67.2 | 68.0 | 50.8 | 47.1 | 45.6 | top, guide |  |
| 20 | Moonsplitter Cord (278308) | 67.1 |  |  |  | 67.1 | 60.9 | 67.1 | 66.6 | 44.0 | 48.0 | 43.3 | top |  |
| 21 | Masterwork Girdle of the Monkey (10269, suffix 621) | 64.4 |  |  |  | 64.4 | 51.5 | 64.4 | 66.8 | 49.6 | 47.2 | 43.0 | top |  |
| 21 | Masterwork Girdle of the Monkey (10269, suffix 622) | 63.9 |  |  |  | 63.9 | 51.4 | 63.9 | 66.4 | 49.7 | 46.8 | 42.9 | top |  |
| 22 | Frostwolf Mail Belt (19088) | 63.8 |  |  |  | 63.8 | 51.0 | 63.8 | 66.5 | 50.5 | 47.7 | 44.2 | top, guide |  |
| 27 | Marksman's Girdle (22232) | 61.9 |  |  |  | 61.9 | 58.0 | 61.9 | 63.0 | 41.9 | 45.8 | 40.2 | top |  |
| 29 | Grovemender's Cinch (278392) | 59.7 |  |  |  | 59.7 | 52.8 | 59.7 | 61.7 | 53.1 | 43.8 | 46.1 | top |  |
| 30 | Belt of Faded Steps (278416) | 59.5 |  |  |  | 59.5 | 52.5 | 59.5 | 61.7 | 52.5 | 43.2 | 45.6 | top |  |
| 36 | Beaststalker's Belt (16680) | 53.5 |  |  | 3.0 | 56.5 | 41.9 | 56.5 | 59.1 | 43.6 | 43.3 | 40.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Belt (16713) | 53.1 |  |  | 3.0 | 56.2 | 39.4 | 56.2 | 58.5 | 40.7 | 42.1 | 38.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Girdle of The Five Thunders (227018) | 46.0 |  |  | 3.3 | 49.3 | 57.7 | 49.3 | 52.2 | 45.6 | 39.2 | 39.4 | top |  |
| 41 | Sash of The Five Thunders (227010) | 50.3 |  |  | 3.3 | 53.6 | 42.2 | 53.6 | 56.6 | 46.4 | 39.5 | 40.8 | set partner |  |
| 43 | Cord of The Five Thunders (227008) | 51.0 |  |  | 3.3 | 54.2 | 48.2 | 54.2 | 55.7 | 48.2 | 39.7 | 42.0 | set partner |  |
| 52 | Defiler's Mail Girdle (20195) | 48.0 |  |  | 4.3 | 52.3 | 45.6 | 52.3 | 53.7 | 46.2 | 37.9 | 40.2 | set partner |  |
| 60 | Defiler's Chain Girdle (20150) | 46.9 |  |  | 4.3 | 51.2 | 46.7 | 51.2 | 52.2 | 45.0 | 36.8 | 39.1 | set partner |  |
| 70 | Cadaverous Belt (14636) | 44.8 |  |  | 1.6 | 46.4 | 40.0 | 46.4 | 48.3 | 36.1 | 33.7 | 34.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 81 | Big Basher's Belt (286619) | 10.8 |  | 35.8 |  | 46.6 | 46.5 | 46.6 | 47.1 | 45.7 | 44.7 | 44.9 | top |  |
| 84 | Cord of Elements (16673) | 39.6 |  |  | 3.7 | 43.4 | 36.5 | 43.4 | 45.2 | 37.6 | 34.1 | 34.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Defiler's Leather Girdle (20190) | 37.4 |  |  | 4.3 | 41.7 | 38.1 | 41.7 | 42.1 | 36.4 | 29.8 | 32.1 | set partner |  |
| 96 | Defiler's Lizardhide Girdle (20171) | 38.5 |  |  | 2.5 | 41.0 | 35.2 | 41.0 | 41.8 | 35.7 | 29.1 | 31.4 | set partner |  |
| 120 | Wildheart Belt (16716) | 29.5 |  |  | 4.7 | 34.2 | 25.1 | 34.2 | 36.9 | 30.3 | 27.2 | 27.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Belt (16702) | 27.4 |  |  | 3.7 | 31.1 | 23.1 | 31.1 | 33.2 | 27.0 | 24.4 | 24.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Magister's Belt (16685) | 22.2 |  |  | 3.7 | 25.9 | 22.2 | 25.9 | 27.2 | 23.9 | 21.6 | 21.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Devout Belt (16696) | 18.2 |  |  | 3.7 | 21.9 | 14.3 | 21.9 | 23.8 | 19.3 | 18.3 | 18.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (42 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 132.5 |  |  |  | 132.5 | 116.2 | 132.5 | 134.5 | 96.0 | 95.0 | 87.1 | top |  |
| 2 | Greatbear Legguards (278958) | 128.2 |  |  |  | 128.2 | 107.2 | 128.2 | 129.0 | 86.4 | 92.4 | 77.6 | top, current | yes |
| 3 | Legguards of the Chromatic Defier (12903) | 123.1 |  |  |  | 123.1 | 97.4 | 123.1 | 127.6 | 92.7 | 92.1 | 83.4 | top, guide |  |
| 4 | Prestor's Stride (278553) | 121.5 |  |  |  | 121.5 | 109.4 | 121.5 | 126.2 | 94.0 | 90.6 | 82.9 | top |  |
| 5 | Outrider's Leather Pants (22740) | 121.3 |  |  |  | 121.3 | 94.4 | 121.3 | 124.4 | 90.6 | 85.8 | 79.4 | top |  |
| 6 | Warstrife Leggings (11821) | 117.1 |  |  |  | 117.1 | 94.0 | 117.1 | 119.8 | 71.6 | 84.1 | 72.6 | top |  |
| 7 | Leggings of Forgotten Duty (278248) | 115.5 |  |  |  | 115.5 | 99.3 | 115.5 | 117.2 | 71.8 | 86.3 | 67.4 | top |  |
| 8 | Nightsaber Leggings (279488) | 111.7 |  |  |  | 111.7 | 98.7 | 111.7 | 116.2 | 83.9 | 81.4 | 72.6 | top |  |
| 9 | Leggings of Borrowed Flesh (278436) | 113.9 |  |  |  | 113.9 | 87.8 | 113.9 | 114.7 | 81.3 | 83.6 | 77.0 | top |  |
| 10 | Dusksong Dungarees (278294) | 109.9 |  |  |  | 109.9 | 89.7 | 109.9 | 113.1 | 87.7 | 73.4 | 72.4 | top |  |
| 11 | Tristam Legguards (12964) | 105.3 |  |  |  | 105.3 | 89.6 | 105.3 | 108.7 | 76.5 | 73.6 | 75.6 | top, guide |  |
| 12 | Leggings of Freedom and Sorrow (270115) | 102.7 |  |  |  | 102.7 | 80.6 | 102.7 | 104.9 | 62.9 | 76.4 | 59.4 | top |  |
| 13 | Leggings of Destruction (18524) | 100.7 |  |  |  | 100.7 | 82.3 | 100.7 | 103.9 | 80.8 | 71.9 | 70.0 | top, guide |  |
| 14 | Kaldorei Resistance Leggings (278511) | 98.1 |  |  |  | 98.1 | 83.5 | 98.1 | 103.2 | 83.3 | 74.9 | 72.2 | top |  |
| 15 | Beaststalker's Pants (16678) | 96.7 |  |  | 3.0 | 99.7 | 73.6 | 99.7 | 102.7 | 72.3 | 75.3 | 68.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Spiritcaller Leggings (280954) | 94.1 |  |  | 4.6 | 98.8 | 89.4 | 98.8 | 102.5 | 89.1 | 75.1 | 77.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Savage Gladiator Leggings (11728) | 94.7 |  |  | 3.6 | 98.2 | 81.2 | 98.2 | 102.0 | 78.2 | 74.0 | 68.8 | top |  |
| 18 | Spiritcaller Pants (280947) | 95.2 |  |  | 1.4 | 96.6 | 78.6 | 96.6 | 101.3 | 84.0 | 70.3 | 72.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 19 | Spiritcaller Kilt (280960) | 92.3 |  |  | 1.0 | 93.3 | 84.4 | 93.3 | 98.5 | 86.2 | 72.9 | 73.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Outrider's Lizardhide Pants (22741) | 92.4 |  |  |  | 92.4 | 73.7 | 92.4 | 97.9 | 77.2 | 71.2 | 68.4 | top |  |
| 21 | Masterwork Legplates of the Monkey (10273, suffix 638) | 94.2 |  |  |  | 94.2 | 76.2 | 94.2 | 97.8 | 73.4 | 69.1 | 63.5 | top |  |
| 22 | Cured Staghide Leggings (276339) | 95.4 |  |  |  | 95.4 | 74.9 | 95.4 | 96.7 | 54.9 | 71.3 | 53.6 | top |  |
| 23 | Leggings of Ancient Council (278443) | 91.7 |  |  |  | 91.7 | 82.5 | 91.7 | 94.6 | 81.5 | 66.4 | 69.9 | top |  |
| 24 | Bloodmail Legguards (14612) | 86.2 |  |  | 4.2 | 90.4 | 76.1 | 90.4 | 94.4 | 75.2 | 69.8 | 66.5 | set partner |  |
| 29 | Outrider's Mail Leggings (22676) | 87.5 |  |  |  | 87.5 | 70.1 | 87.5 | 92.6 | 75.7 | 63.0 | 66.0 | top |  |
| 30 | Overgrowth Leggings (279516) | 86.1 |  |  |  | 86.1 | 90.0 | 86.1 | 91.7 | 79.5 | 66.3 | 66.3 | top |  |
| 31 | Shadowcraft Pants (16709) | 83.7 |  |  | 3.0 | 86.7 | 60.1 | 86.7 | 89.8 | 60.8 | 63.7 | 56.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Spiritcaller Leggings (273932) | 82.1 |  |  | 4.6 | 86.7 | 78.5 | 86.7 | 89.7 | 78.0 | 65.6 | 68.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 36 | Spiritcaller Pants (273936) | 81.9 |  |  | 1.4 | 83.2 | 67.9 | 83.2 | 87.0 | 72.3 | 60.2 | 62.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 43 | Spiritcaller Kilt (276538) | 78.8 |  |  | 1.0 | 79.8 | 72.1 | 79.8 | 84.4 | 73.8 | 62.4 | 62.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 49 | Legplates of The Five Thunders (227020) | 72.5 |  |  | 3.3 | 75.8 | 68.9 | 75.8 | 80.4 | 70.0 | 60.0 | 60.3 | set partner |  |
| 60 | Leggings of The Five Thunders (227012) | 67.7 |  |  | 3.3 | 71.0 | 56.1 | 71.0 | 76.0 | 62.2 | 54.0 | 54.4 | set partner |  |
| 67 | Kilt of The Five Thunders (227005) | 66.1 |  |  | 3.3 | 69.4 | 71.2 | 69.4 | 73.8 | 62.2 | 53.8 | 54.2 | set partner |  |
| 83 | Cadaverous Leggings (14638) | 60.0 |  |  | 1.6 | 61.7 | 53.6 | 61.7 | 64.6 | 50.0 | 45.0 | 45.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 88 | Kilt of Elements (16668) | 57.5 |  |  | 3.7 | 61.2 | 48.0 | 61.2 | 64.3 | 51.7 | 46.8 | 47.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Stormshroud Pants (15057) | 56.4 |  |  | 0.5 | 56.9 | 46.5 | 56.9 | 54.7 | 34.9 | 33.7 | 39.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Wildheart Kilt (16719) | 46.3 |  |  | 4.7 | 51.0 | 39.4 | 51.0 | 55.0 | 45.2 | 40.3 | 40.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Defias Enforcer's Legguards (276746) | 52.4 |  |  |  | 52.4 | 51.7 | 52.4 | 53.1 | 34.8 | 39.3 | 33.4 | unvalued: set not in the sim |  |
| 141 | Dreadmist Leggings (16699) | 38.3 |  |  | 3.7 | 42.0 | 27.0 | 42.0 | 46.0 | 35.7 | 32.0 | 32.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Devout Skirt (16694) | 34.1 |  |  | 3.7 | 37.8 | 22.4 | 37.8 | 41.5 | 31.4 | 28.8 | 28.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | The Postmaster's Trousers (13389) | 35.4 |  |  | 2.2 | 37.6 | 25.4 | 37.6 | 41.1 | 32.7 | 29.3 | 29.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Magister's Leggings (16687) | 33.1 |  |  | 3.7 | 36.8 | 33.8 | 36.8 | 40.4 | 30.8 | 28.0 | 28.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pulsewalker Boots (278919) | 99.4 |  |  |  | 99.4 | 78.4 | 99.4 | 100.7 | 73.0 | 70.5 | 65.8 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 95.7 |  |  |  | 95.7 | 90.7 | 95.7 | 98.9 | 73.2 | 72.0 | 65.8 | top, current | yes |
| 3 | Ash Covered Boots (18716) | 94.8 |  |  |  | 94.8 | 73.3 | 94.8 | 96.3 | 57.5 | 66.9 | 59.7 | top |  |
| 4 | Stillwater Striders (278930) | 92.5 |  |  |  | 92.5 | 69.8 | 92.5 | 93.7 | 65.6 | 65.0 | 59.3 | top |  |
| 5 | Ashleaf Treads (278409) | 88.0 |  |  |  | 88.0 | 90.0 | 88.0 | 91.6 | 60.1 | 66.3 | 54.1 | top |  |
| 6 | Boots of Hidden Tracks (278503) | 88.9 |  |  |  | 88.9 | 66.1 | 88.9 | 91.0 | 61.7 | 65.5 | 56.5 | top |  |
| 7 | Foreststalker Treads (278480) | 87.2 |  |  |  | 87.2 | 67.1 | 87.2 | 88.9 | 64.1 | 60.9 | 56.7 | top |  |
| 8 | Defiler's Chain Greaves (20154) | 79.9 |  |  | 4.3 | 84.2 | 68.8 | 84.2 | 87.6 | 67.5 | 63.5 | 59.1 | top, guide |  |
| 9 | Defiler's Mail Greaves (20199) | 79.9 |  |  | 4.3 | 84.2 | 68.8 | 84.2 | 87.6 | 67.5 | 63.5 | 59.1 | top |  |
| 10 | Drudge Boots (21532) | 82.3 |  |  |  | 82.3 | 66.0 | 82.3 | 85.0 | 64.3 | 62.1 | 56.9 | top |  |
| 11 | Beaststalker's Boots (16675) | 78.6 |  |  | 3.0 | 81.6 | 64.6 | 81.6 | 83.8 | 61.0 | 61.3 | 55.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Timmy's Galoshes (13402) | 78.0 |  |  |  | 78.0 | 61.6 | 78.0 | 80.7 | 59.6 | 58.2 | 53.0 | top, guide |  |
| 13 | Wind Dancer Boots (13260) | 79.0 |  |  |  | 79.0 | 55.8 | 79.0 | 80.5 | 48.3 | 54.7 | 53.1 | top |  |
| 14 | Savage Gladiator Greaves (11731) | 73.3 |  |  | 3.6 | 76.9 | 63.4 | 76.9 | 79.6 | 60.7 | 58.2 | 53.9 | top, guide |  |
| 15 | Swiftdart Battleboots (13284) | 75.3 |  |  |  | 75.3 | 59.6 | 75.3 | 77.9 | 57.7 | 56.2 | 51.3 | top, guide |  |
| 16 | Octoclaw Chain Boots (280017) | 74.1 |  |  |  | 74.1 | 60.5 | 74.1 | 77.6 | 60.6 | 55.3 | 52.1 | top |  |
| 17 | Boots of Ferocity (22472) | 75.0 |  |  |  | 75.0 | 60.7 | 75.0 | 76.8 | 47.4 | 56.8 | 45.1 | top |  |
| 18 | Spiritcaller Treads (280953) | 67.8 |  |  | 4.6 | 72.5 | 66.7 | 72.5 | 74.3 | 65.1 | 55.4 | 58.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Spiritcaller Boots (280959) | 68.5 |  |  | 1.0 | 69.5 | 63.6 | 69.5 | 73.2 | 64.3 | 54.5 | 54.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Defiler's Leather Boots (20186) | 65.7 |  |  | 4.3 | 69.9 | 57.8 | 69.9 | 72.8 | 56.4 | 52.7 | 49.0 | top |  |
| 21 | Spiritcaller Greaves (280945) | 66.8 |  |  | 1.4 | 68.2 | 55.7 | 68.2 | 72.6 | 60.5 | 52.1 | 52.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Shadowcraft Boots (16711) | 63.9 |  |  | 3.0 | 67.0 | 54.6 | 67.0 | 68.5 | 47.8 | 50.1 | 43.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Bloodmail Boots (14616) | 60.4 |  |  | 4.2 | 64.6 | 67.9 | 64.6 | 67.3 | 54.2 | 50.1 | 48.0 | top |  |
| 38 | Snowrunners (278656) | 62.8 |  |  |  | 62.8 | 56.9 | 62.8 | 66.7 | 57.9 | 48.4 | 48.5 | top |  |
| 40 | Windreaver Greaves (13967) | 65.6 |  |  |  | 65.6 | 64.0 | 65.6 | 66.6 | 46.7 | 49.2 | 43.7 | top |  |
| 41 | Spiritcaller Treads (273935) | 60.0 |  |  | 4.6 | 64.7 | 59.3 | 64.7 | 66.1 | 57.9 | 49.1 | 51.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 43 | Defiler's Lizardhide Boots (20167) | 60.4 |  |  | 2.5 | 62.8 | 52.3 | 62.8 | 65.9 | 52.5 | 47.5 | 45.0 | set partner |  |
| 45 | Treads of The Five Thunders (227023) | 57.6 |  |  | 3.3 | 60.9 | 51.3 | 60.9 | 65.1 | 54.8 | 47.7 | 48.4 | set partner |  |
| 47 | Slippers of The Five Thunders (227007) | 57.2 |  |  | 3.3 | 60.5 | 50.2 | 60.5 | 64.5 | 54.2 | 47.3 | 47.6 | set partner |  |
| 49 | Spiritcaller Boots (276541) | 59.7 |  |  | 1.0 | 60.7 | 55.6 | 60.7 | 63.9 | 56.2 | 47.7 | 47.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 51 | Spiritcaller Greaves (273939) | 57.9 |  |  | 1.4 | 59.3 | 48.6 | 59.3 | 63.1 | 52.7 | 45.4 | 45.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 53 | Summitrider Footpads (278274) | 49.6 |  |  |  | 49.6 | 62.5 | 49.6 | 53.8 | 44.0 | 37.3 | 37.2 | top |  |
| 62 | Greaves of The Five Thunders (227015) | 53.0 |  |  | 3.3 | 56.3 | 39.7 | 56.3 | 60.9 | 47.6 | 42.4 | 43.0 | set partner |  |
| 82 | Boots of Elements (16670) | 49.2 |  |  | 3.7 | 52.9 | 38.7 | 52.9 | 55.0 | 40.0 | 40.6 | 38.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Cadaverous Walkers (14641) | 47.1 |  |  | 1.6 | 48.7 | 43.5 | 48.7 | 52.1 | 44.6 | 36.2 | 35.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 121 | Dreadmist Sandals (16704) | 35.1 |  |  | 3.7 | 38.8 | 29.2 | 38.8 | 42.1 | 34.4 | 29.4 | 29.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Wildheart Boots (16715) | 32.0 |  |  | 4.7 | 36.7 | 25.0 | 36.7 | 39.8 | 31.2 | 28.0 | 28.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Defias Enforcer's Prowlers (287021) | 36.2 |  |  |  | 36.2 | 32.1 | 36.2 | 38.8 | 33.1 | 26.7 | 26.5 | unvalued: set not in the sim |  |
| 139 | The Postmaster's Treads (13391) | 32.9 |  |  | 2.2 | 35.1 | 27.1 | 35.1 | 38.0 | 31.7 | 27.2 | 27.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 157 | Devout Sandals (16691) | 24.6 |  |  | 3.7 | 28.3 | 16.9 | 28.3 | 31.1 | 23.5 | 21.6 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Boots (16682) | 23.8 |  |  | 3.7 | 27.5 | 17.7 | 27.5 | 30.0 | 23.5 | 21.9 | 22.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Stormcloth Boots (10039) | 25.3 |  |  |  | 25.3 | 23.5 | 25.3 | 27.0 | 23.9 | 20.0 | 19.8 | unvalued: set not in the sim |  |

## finger (36 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 68.3 |  |  |  | 68.3 | 57.0 | 68.3 | 70.5 | 42.0 | 51.5 | 39.2 | top, current | yes |
| 2 | Warden's Signet of Vigilance (275984) | 59.6 |  |  |  | 59.6 | 51.6 | 59.6 | 58.7 | 38.0 | 40.0 | 32.0 | top, current | yes |
| 3 | Drakeclaw Band of Eluding (10795, suffix 1769) | 58.9 |  |  |  | 58.9 | 43.3 | 58.9 | 58.2 | 25.5 | 41.0 | 34.0 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 610) | 46.9 |  |  |  | 46.9 | 35.2 | 46.9 | 47.8 | 26.9 | 34.8 | 25.8 | top |  |
| 4 | Watcher's Signet of Vigilance (275980) | 55.6 |  |  |  | 55.6 | 48.2 | 55.6 | 54.3 | 34.2 | 37.1 | 29.3 | top, guide |  |
| 5 | Basaltus' Seal (278269) | 49.3 |  |  |  | 49.3 | 42.3 | 49.3 | 54.4 | 31.2 | 48.3 | 41.4 | top |  |
| 6 | The Uncertain Circle (278945) | 53.9 |  |  |  | 53.9 | 41.2 | 53.9 | 53.0 | 39.9 | 35.5 | 33.4 | top |  |
| 7 | Ring of Awareness (272409) | 52.8 |  |  |  | 52.8 | 42.8 | 52.8 | 53.4 | 25.3 | 40.4 | 26.7 | top |  |
| 8 | Gloomrunner's Ring (278426) | 41.8 |  |  |  | 41.8 | 49.4 | 41.8 | 43.4 | 29.9 | 30.2 | 26.0 | top |  |
| 9 | Tracker's Signet of Vigilance (275975) | 48.7 |  |  |  | 48.7 | 42.7 | 48.7 | 47.2 | 30.5 | 32.0 | 25.7 | top, guide |  |
| 10 | Band of the Steadfast Hero (22331) | 46.9 |  |  |  | 46.9 | 38.2 | 46.9 | 48.0 | 25.1 | 35.6 | 24.9 | top |  |
| 11 | Purified Loop (278927) | 44.7 |  |  |  | 44.7 | 35.5 | 44.7 | 46.2 | 25.7 | 33.8 | 24.4 | top |  |
| 12 | Ezra's Seal of Authenticity (276396) | 44.5 |  |  |  | 44.5 | 35.7 | 44.5 | 45.8 | 26.6 | 31.8 | 27.7 | top |  |
| 13 | Prismatic Band of Eluding (12017, suffix 1772) | 44.2 |  |  |  | 44.2 | 31.4 | 44.2 | 43.8 | 21.6 | 29.5 | 28.1 | top |  |
| 14 | Ring of Demonic Potency (18315) | 42.7 |  |  |  | 42.7 | 34.2 | 42.7 | 43.4 | 21.1 | 32.0 | 21.3 | top |  |
| 15 | Naglering (11669) | 41.0 | 0.3 |  |  | 41.3 | 34.4 | 41.3 | 42.5 | 24.9 | 30.9 | 23.2 | top |  |
| 16 | Jungle Ring of Eluding (12016, suffix 1771) | 42.3 |  |  |  | 42.3 | 30.2 | 42.3 | 41.9 | 20.5 | 28.2 | 27.1 | top |  |
| 17 | Band of Fallen Ambition (280212) | 29.5 |  |  |  | 29.5 | 41.2 | 29.5 | 29.6 | 18.2 | 23.3 | 19.2 | top |  |
| 18 | Innervating Band (18701) | 40.1 |  |  |  | 40.1 | 28.2 | 40.1 | 41.2 | 27.0 | 29.2 | 24.5 | top |  |
| 19 | Myrmidon's Signet (2246) | 38.5 |  |  |  | 38.5 | 30.2 | 38.5 | 40.9 | 30.9 | 28.5 | 26.0 | top, guide |  |
| 20 | Dark Iron Ring of Eluding (11945, suffix 1766) | 40.4 |  |  |  | 40.4 | 29.0 | 40.4 | 40.1 | 19.5 | 26.8 | 26.0 | top |  |
| 21 | Arctic Ring of Eluding (12014, suffix 1766) | 40.4 |  |  |  | 40.4 | 29.0 | 40.4 | 40.1 | 19.5 | 26.8 | 26.0 | top |  |
| 22 | Swamp Ring of Eluding (12015, suffix 1766) | 40.4 |  |  |  | 40.4 | 29.0 | 40.4 | 40.1 | 19.5 | 26.8 | 26.0 | top |  |
| 23 | Nighthunt Signet (278547) | 38.3 |  |  |  | 38.3 | 29.8 | 38.3 | 40.1 | 30.0 | 30.2 | 27.3 | top |  |
| 24 | Ring of Root and Star (278506) | 39.2 |  |  |  | 39.2 | 36.0 | 39.2 | 37.9 | 30.0 | 24.7 | 23.3 | top |  |
| 25 | Initiate's Signet of Vigilance (275971) | 39.1 |  |  |  | 39.1 | 34.9 | 39.1 | 37.2 | 24.3 | 25.0 | 20.3 | top |  |
| 26 | Cutthroat's Signet (272408) | 36.8 |  |  |  | 36.8 | 38.6 | 36.8 | 37.8 | 24.7 | 26.9 | 22.5 | top, guide |  |
| 27 | Opal Ring of the Monkey (11980, suffix 614) | 35.4 |  |  |  | 35.4 | 25.6 | 35.4 | 36.7 | 25.3 | 25.6 | 22.0 | top |  |
| 34 | Signet of Darkhallow (278981) | 23.3 |  |  |  | 23.3 | 36.5 | 23.3 | 23.7 | 20.1 | 18.0 | 17.7 | top |  |
| 35 | Band of Flesh (13373) | 33.0 |  |  |  | 33.0 | 27.3 | 33.0 | 35.4 | 28.3 | 24.1 | 22.9 | top |  |
| 46 | Warden's Signet of Ferocity (275981) | 23.9 |  |  |  | 23.9 | 33.3 | 23.9 | 25.9 | 22.0 | 17.7 | 17.3 | top |  |
| 47 | Ouroboros Ring (260216) | 30.3 |  |  |  | 30.3 | 26.9 | 30.3 | 32.5 | 27.7 | 22.4 | 22.3 | top |  |
| 50 | Ring of Protection (15855) | 28.8 |  |  |  | 28.8 | 26.1 | 28.8 | 30.7 | 26.2 | 21.0 | 21.1 | top |  |
| 53 | Warden's Signet of Brilliance (275982) | 29.6 |  |  |  | 29.6 | 25.5 | 29.6 | 30.2 | 25.7 | 19.7 | 21.5 | top |  |
| 107 | The Postmaster's Seal (13392) | 14.0 |  |  | 2.2 | 16.2 | 9.2 | 16.2 | 17.8 | 13.4 | 12.7 | 12.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (48 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vigilance Charm (18370) | 2.2 | 67.0 |  |  | 69.3 | 69.5 | 69.3 | 69.4 | 69.2 | 69.5 | 69.6 | top, guide |  |
| 2 | Defender's Grip Stabilizer (272440) | 54.1 | 13.1 |  |  | 67.2 | 55.9 | 67.2 | 66.0 | 29.2 | 55.0 | 35.5 | top, guide |  |
| 3 | Onyxia Blood Talisman (18406) | 62.1 |  |  |  | 62.1 | 47.0 | 62.1 | 61.6 | 22.0 | 43.7 | 32.6 | top, current | yes |
| 4 | Seed of Eternity (278208) | 55.2 | 0.2 |  |  | 55.4 | 44.4 | 55.4 | 55.8 | 25.1 | 41.9 | 26.7 | top |  |
| 5 | Frostwolf Insignia Rank 6 (17909) | 54.9 |  |  |  | 54.9 | 41.0 | 54.9 | 54.2 | 24.3 | 34.3 | 36.8 | top, current: unmodelled use | yes |
| 6 | The Lion Horn of Stormwind (14557) | 33.3 | 14.5 |  |  | 47.7 | 40.8 | 47.7 | 47.0 | 24.4 | 40.2 | 28.3 | top |  |
| 7 | Arena Grand Master (19024) | 27.5 | 16.0 |  |  | 43.4 | 36.5 | 43.4 | 43.1 | 28.1 | 33.1 | 34.4 | top |  |
| 8 | Defiler's Talisman (20072) | 16.3 | 19.0 |  |  | 35.3 | 32.4 | 35.3 | 36.9 | 34.0 | 30.4 | 30.1 | top |  |
| 9 | Defiler's Talisman (21115) | 13.6 | 18.8 |  |  | 32.4 | 30.0 | 32.4 | 33.7 | 31.2 | 28.3 | 28.0 | top |  |
| 10 | Lucky Shovelnose Tuft (280060) | 3.7 | 29.0 |  |  | 32.7 | 27.8 | 32.7 | 33.5 | 30.6 | 32.1 | 32.3 | top |  |
| 11 | Ankh of Life (1713) | 1.4 | 26.7 |  |  | 28.1 | 22.5 | 28.1 | 28.8 | 25.9 | 27.0 | 27.2 | top |  |
| 12 | Mark of Tyranny (13966) | 27.5 | 0.3 |  |  | 27.7 | 20.8 | 27.7 | 27.4 | 12.4 | 17.4 | 18.7 | top, guide |  |
| 13 | Smotts' Compass (4130) | 27.5 |  |  |  | 27.5 | 20.5 | 27.5 | 27.1 | 12.1 | 17.1 | 18.4 | top |  |
| 14 | Frostwolf Insignia Rank 3 (17906) | 27.5 |  |  |  | 27.5 | 20.5 | 27.5 | 27.1 | 12.1 | 17.1 | 18.4 | top, unvalued: unmodelled use |  |
| 15 | Frostwolf Insignia Rank 4 (17907) | 27.5 |  |  |  | 27.5 | 20.5 | 27.5 | 27.1 | 12.1 | 17.1 | 18.4 | top, unvalued: unmodelled use |  |
| 16 | Frostwolf Insignia Rank 5 (17908) | 27.5 |  |  |  | 27.5 | 20.5 | 27.5 | 27.1 | 12.1 | 17.1 | 18.4 | top, unvalued: unmodelled use |  |
| 17 | Major Recombobulator (18637) | 0.0 | 27.0 |  |  | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | top |  |
| 18 | Lifestone (833) | 0.0 | 26.6 |  |  | 26.6 | 26.6 | 26.6 | 26.6 | 26.6 | 26.6 | 26.6 | top |  |
| 19 | The Hanging Thread (278939) | 20.0 |  |  |  | 20.0 | 18.5 | 20.0 | 25.4 | 21.0 | 15.4 | 15.1 | top |  |
| 20 | Flamebreak Talisman (280071) | 0.0 | 25.0 |  |  | 25.0 | 25.0 | 25.0 | 25.2 | 25.0 | 25.2 | 25.0 | top |  |
| 21 | Fingerbreaker Stamp (276743) | 24.9 |  |  |  | 24.9 | 19.8 | 24.9 | 24.4 | 7.4 | 19.3 | 10.3 | top |  |
| 23 | Mark of Resolution (17759) | 0.0 | 22.9 |  |  | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | 22.9 | top |  |
| 24 | Toy Soldier (274386) | 0.0 | 22.5 |  |  | 22.5 | 22.5 | 22.5 | 22.5 | 22.5 | 22.5 | 22.5 | top |  |
| 25 | Adaptive Combat Assistant (272437) | 0.6 | 17.0 |  |  | 17.7 | 21.4 | 17.7 | 14.7 | 21.9 | 12.9 | 17.9 | top |  |
| 26 | Smoking Heart of the Mountain (11811) | 2.8 | 16.6 |  |  | 19.4 | 19.6 | 19.4 | 21.1 | 20.3 | 19.2 | 19.2 | top |  |
| 27 | Behemoth Bones (280065) | 3.4 | 17.4 |  |  | 20.8 | 21.1 | 20.8 | 20.9 | 20.6 | 20.8 | 20.8 | top |  |
| 28 | Darkmoon Card: Heroism (19287) | 0.0 | 20.4 |  |  | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | top |  |
| 35 | Chained Essence of Eranikus (10455) | 0.0 | 14.9 |  |  | 14.9 | 14.9 | 14.9 | 14.9 | 14.9 | 14.9 | 14.9 | guide |  |
| 45 | Ultra-Flash Shadow Reflector (18639) | 4.5 |  |  |  | 4.5 | 5.5 | 4.5 | 9.9 | 7.6 | 3.8 | 3.9 | unvalued: unmodelled use |  |
| 79 | Heart of Noxxion (17744) | 2.1 |  |  |  | 2.1 | 1.9 | 2.1 | 1.7 | 1.9 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 84 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.3 | 0.0 | 0.3 | 0.0 | unvalued: unmodelled use |  |
| 87 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 181.1 |  |  | 181.1 | 181.1 | 181.1 | 181.1 | 181.1 | 181.1 | 181.1 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 38.2 | 9.2 | 71.4 |  | 118.9 | 107.7 | 118.9 | 120.0 | 106.6 | 108.5 | 104.1 | top |  |
| 3 | Stormwraith's Talon (278220) | 30.1 |  | 68.4 |  | 98.5 | 95.0 | 98.5 | 96.3 | 95.4 | 84.0 | 88.0 | top |  |
| 4 | Greenhammer (279261) | 31.1 |  | 52.4 |  | 83.5 | 88.2 | 83.5 | 85.0 | 75.7 | 74.8 | 72.1 | top, guide |  |
| 5 | Edge of Obsession (278670) | 34.1 |  | 45.3 |  | 79.5 | 69.0 | 79.5 | 80.2 | 67.5 | 70.3 | 66.0 | top |  |
| 6 | Well Balanced Axe (18347) | 32.6 |  | 46.2 |  | 78.8 | 69.5 | 78.8 | 79.9 | 68.9 | 69.8 | 66.3 | top |  |
| 7 | Bandalar's Grasp (278209) | 35.8 |  | 28.4 |  | 64.2 | 79.6 | 64.2 | 65.7 | 64.2 | 61.9 | 61.6 | top |  |
| 8 | Deceit (228162) | 39.7 |  | 38.0 |  | 77.7 | 68.6 | 77.7 | 78.5 | 61.3 | 63.7 | 64.7 | top |  |
| 9 | Secare'alas, Edge of Shattering Skies (278461) | 10.9 | 5.8 | 46.1 |  | 62.8 | 77.5 | 62.8 | 63.9 | 61.9 | 59.5 | 59.3 | top |  |
| 10 | Bagh Nakh (250618) | 30.9 |  | 45.3 |  | 76.2 | 66.6 | 76.2 | 76.8 | 65.2 | 67.9 | 64.0 | top |  |
| 11 | Lefty's Brass Knuckle (22317) | 24.0 |  | 50.5 |  | 74.6 | 67.0 | 74.6 | 74.6 | 64.9 | 69.0 | 65.5 | top |  |
| 12 | Beastbreaker (278222) | 11.3 |  | 61.4 |  | 72.7 | 71.2 | 72.7 | 73.7 | 71.8 | 69.9 | 69.7 | top |  |
| 13 | The Tangleclaw (278668) | 44.9 |  | 26.4 |  | 71.2 | 71.9 | 71.2 | 72.1 | 68.7 | 66.4 | 66.1 | top |  |
| 14 | Eskhandar's Right Claw (18203) | 0.0 | 4.0 | 63.5 | 3.0 | 70.4 | 70.4 | 70.4 | 70.4 | 70.4 | 70.4 | 70.4 | top |  |
| 15 | Scarlet Kris (5267) | 32.1 |  | 36.2 |  | 68.3 | 59.5 | 68.3 | 69.6 | 59.2 | 59.5 | 56.2 | top |  |
| 16 | Bone Slicing Hatchet (18737) | 30.9 |  | 36.8 |  | 67.7 | 58.1 | 67.7 | 68.3 | 56.7 | 59.5 | 55.5 | top |  |
| 17 | Demon's Claw of the Channeler (15240, suffix 990630) | 29.0 |  | 37.3 |  | 66.3 | 63.0 | 66.3 | 68.3 | 64.6 | 62.2 | 61.9 | top |  |
| 17 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 26.6 |  | 37.3 |  | 63.9 | 63.1 | 63.9 | 65.4 | 63.6 | 61.6 | 61.3 | top |  |
| 18 | Hurley's Tankard (18044) | 25.9 |  | 40.1 |  | 66.0 | 58.5 | 66.0 | 67.7 | 60.1 | 58.5 | 56.7 | top |  |
| 19 | Matron's Call (278551) | 35.6 |  | 29.3 |  | 64.8 | 58.8 | 64.8 | 67.6 | 62.4 | 60.5 | 60.2 | top |  |
| 20 | Ironfoe (11684) | 0.0 | 28.0 | 38.2 |  | 66.2 | 66.2 | 66.2 | 66.2 | 66.2 | 66.2 | 66.2 | top, guide |  |
| 21 | Dreadmire Hatchet (278227) | 12.1 |  | 52.3 |  | 64.5 | 63.1 | 64.5 | 65.6 | 63.6 | 61.9 | 61.8 | top |  |
| 22 | Dream's Divide (279513) | 42.2 |  | 11.1 |  | 53.3 | 65.2 | 53.3 | 55.7 | 52.7 | 48.9 | 48.5 | top |  |
| 23 | Felstone Reaver of the Channeler (15239, suffix 990622) | 26.2 |  | 37.0 |  | 63.2 | 60.0 | 63.2 | 65.0 | 61.6 | 59.5 | 59.3 | top |  |
| 23 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 25.0 |  | 37.0 |  | 61.9 | 61.0 | 61.9 | 63.3 | 61.6 | 59.5 | 59.3 | top |  |
| 24 | Deepscar Knucklebreaker (278555) | 12.0 |  | 51.6 |  | 63.6 | 61.8 | 63.6 | 63.7 | 61.7 | 59.3 | 60.2 | top |  |
| 25 | Bloodfist (11744) | 9.4 | 14.8 | 38.2 |  | 62.4 | 61.0 | 62.4 | 63.2 | 61.6 | 59.9 | 59.7 | top |  |
| 26 | Hand of Edward the Odd (2243) | 30.0 | 0.6 | 30.2 |  | 60.8 | 57.2 | 60.8 | 62.4 | 59.5 | 60.1 | 60.1 | top, guide |  |
| 69 | Masterwork Stormhammer (12794) | 0.0 | 2.6 | 43.9 |  | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | guide |  |
| 71 | Fist of Stone (17733) | 15.5 |  | 28.4 |  | 43.9 | 39.0 | 43.9 | 45.7 | 41.8 | 39.0 | 38.7 | unvalued: unmodelled chance on hit |  |
| 84 | Fist of the Damned (10804) | 8.3 |  | 33.4 |  | 41.7 | 40.0 | 41.7 | 41.6 | 35.9 | 39.9 | 36.9 | unvalued: unmodelled chance on hit |  |
| 107 | Hurd Smasher (13198) | 0.0 |  | 35.0 |  | 35.0 | 35.0 | 35.0 | 35.0 | 35.0 | 35.0 | 35.0 | unvalued: unmodelled chance on hit |  |
| 124 | Fist of Stone (17943) | 4.4 |  | 27.2 |  | 31.7 | 31.5 | 31.7 | 31.8 | 31.2 | 30.6 | 30.7 | unvalued: unmodelled chance on hit |  |
| 138 | Demonfork (12621) | 0.0 |  | 28.3 |  | 28.3 | 28.3 | 28.3 | 28.3 | 28.3 | 28.3 | 28.3 | unvalued: unmodelled chance on hit |  |
| 156 | Serenity (12781) | 0.0 |  | 23.4 |  | 23.4 | 23.4 | 23.4 | 23.4 | 23.4 | 23.4 | 23.4 | unvalued: unmodelled chance on hit |  |
| 160 | Julie's Dagger (6660) | 0.0 |  | 21.4 |  | 21.4 | 21.4 | 21.4 | 21.4 | 21.4 | 21.4 | 21.4 | unvalued: unmodelled chance on hit |  |
| 162 | Enchanted Azsharite Felbane Dagger (10697) | 1.8 |  | 18.4 |  | 20.2 | 20.3 | 20.2 | 20.2 | 20.1 | 20.2 | 20.2 | unvalued: unmodelled use |  |
| 167 | Keris of Zul'Serak (12582) | 0.0 | 1.4 | 17.4 |  | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | guide |  |

## offhand (47 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 351.9 |  |  |  | 351.9 | 329.3 | 351.9 | 369.8 | 291.9 | 282.0 | 283.2 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 348.3 |  |  |  | 348.3 | 331.1 | 348.3 | 367.7 | 296.4 | 284.6 | 282.3 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 320.6 |  |  |  | 320.6 | 322.8 | 320.6 | 340.9 | 292.3 | 265.2 | 275.0 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 308.6 |  |  |  | 308.6 | 296.9 | 308.6 | 326.7 | 279.0 | 249.7 | 260.7 | top, top shield, guide |  |
| 5 | Draconian Deflector (12602) | 293.2 |  |  |  | 293.2 | 277.2 | 293.2 | 308.5 | 241.2 | 240.1 | 233.1 | top, top shield |  |
| 6 | The Immovable Object (19321) | 278.7 |  |  |  | 278.7 | 270.8 | 278.7 | 300.3 | 254.9 | 240.1 | 251.0 | top, top shield |  |
| 7 | Darrowshire Strongguard (14002) | 275.5 |  |  |  | 275.5 | 263.4 | 275.5 | 290.9 | 237.9 | 226.6 | 227.2 | top, top shield |  |
| 8 | Antique Bulwark (281637) | 275.1 |  |  |  | 275.1 | 259.7 | 275.1 | 290.0 | 229.8 | 223.8 | 219.0 | top, top shield |  |
| 9 | Masterwork Shield of Blocking (10271, suffix 1678) | 280.0 |  |  |  | 280.0 | 234.3 | 280.0 | 261.8 | 170.2 | 202.5 | 197.8 | top, top shield |  |
| 10 | Hyperion Shield of Blocking (10367, suffix 1678) | 280.0 |  |  |  | 280.0 | 234.3 | 280.0 | 261.8 | 170.2 | 202.5 | 197.8 | top, top shield |  |
| 10 | Hyperion Shield of the Defender (10367, suffix 990423) | 256.8 |  |  |  | 256.8 | 245.5 | 256.8 | 272.2 | 223.7 | 211.2 | 212.6 | top |  |
| 11 | Exalted Shield of Blocking (14982, suffix 1678) | 280.0 |  |  |  | 280.0 | 234.3 | 280.0 | 261.8 | 170.2 | 202.5 | 197.8 | top, top shield |  |
| 11 | Exalted Shield of the Defender (14982, suffix 990423) | 256.8 |  |  |  | 256.8 | 245.5 | 256.8 | 272.2 | 223.7 | 211.2 | 212.6 | top |  |
| 12 | Raptorscale Bulwark (280014) | 263.8 |  |  |  | 263.8 | 253.3 | 263.8 | 278.7 | 231.5 | 216.4 | 225.5 | top, top shield |  |
| 13 | Sacred Protector (16998) | 261.5 |  |  |  | 261.5 | 251.1 | 261.5 | 278.7 | 238.1 | 214.8 | 222.5 | top, top shield |  |
| 14 | Skullflame Shield (1168) | 255.8 | 3.6 |  |  | 259.4 | 253.8 | 259.4 | 277.9 | 237.9 | 215.4 | 223.8 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1678) | 276.7 |  |  |  | 276.7 | 231.1 | 276.7 | 258.3 | 167.1 | 199.5 | 194.7 | top, top shield |  |
| 16 | Crest of Supremacy (10835) | 261.6 |  |  |  | 261.6 | 245.8 | 261.6 | 275.8 | 221.5 | 214.2 | 212.1 | top |  |
| 17 | Bloodfur Bulwark (280063) | 273.8 |  |  |  | 273.8 | 246.5 | 273.8 | 275.6 | 207.5 | 216.9 | 219.8 | top |  |
| 18 | Husk of Nerub'enkan (13529) | 259.3 |  |  |  | 259.3 | 249.4 | 259.3 | 274.6 | 230.8 | 213.3 | 218.0 | top |  |
| 19 | Triumphant Shield of the Monkey (15687, suffix 614) | 257.6 |  |  |  | 257.6 | 242.7 | 257.6 | 273.1 | 227.4 | 210.8 | 215.0 | top |  |
| 20 | Draconian Aegis of the Legion (22336) | 256.7 |  |  |  | 256.7 | 249.8 | 256.7 | 272.9 | 234.0 | 212.9 | 221.0 | top, top shield |  |
| 21 | Rattlecage Buckler (14528) | 254.5 |  |  |  | 254.5 | 246.2 | 254.5 | 272.6 | 233.1 | 210.8 | 218.7 | top |  |
| 22 | Intricately Runed Shield (18696) | 253.1 |  |  |  | 253.1 | 247.2 | 253.1 | 272.5 | 231.6 | 219.8 | 230.1 | top, top shield |  |
| 23 | Avalanchion's Stony Hide (18673) | 254.1 |  |  |  | 254.1 | 245.6 | 254.1 | 272.5 | 231.8 | 213.8 | 222.5 | top |  |
| 24 | Barrier Shield (18499) | 268.1 |  |  |  | 268.1 | 243.6 | 268.1 | 270.2 | 202.7 | 217.6 | 221.9 | top, top shield |  |
| 26 | Burrow Barricade (274418) | 253.6 |  |  |  | 253.6 | 244.3 | 253.6 | 269.8 | 230.6 | 206.8 | 214.1 | top |  |
| 27 | Argent Defender (13243) | 253.4 |  |  |  | 253.4 | 245.1 | 253.4 | 269.8 | 230.5 | 208.4 | 216.2 | top |  |
| 29 | Dreadguard's Protector (18756) | 249.2 |  |  |  | 249.2 | 242.8 | 249.2 | 265.0 | 226.9 | 207.1 | 215.2 | top |  |
| 31 | Observer's Shield (18485) | 248.1 |  |  |  | 248.1 | 251.9 | 248.1 | 264.0 | 225.8 | 205.1 | 212.8 | top |  |
| 32 | Demon Guard of Blocking (10366, suffix 1675) | 259.8 |  |  |  | 259.8 | 224.3 | 259.8 | 249.1 | 172.8 | 193.1 | 191.2 | top |  |
| 39 | Petrified Bark Shield (18352) | 238.7 |  |  |  | 238.7 | 234.6 | 238.7 | 256.6 | 218.4 | 209.6 | 220.1 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 35.4 |  |  |  | 35.4 | 25.6 | 35.4 | 36.7 | 25.3 | 25.6 | 22.0 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 35.4 |  |  |  | 35.4 | 25.6 | 35.4 | 36.7 | 25.3 | 25.6 | 22.0 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 35.4 |  |  |  | 35.4 | 25.6 | 35.4 | 36.7 | 25.3 | 25.6 | 22.0 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 32.1 |  |  |  | 32.1 | 23.3 | 32.1 | 33.4 | 23.0 | 23.3 | 20.0 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 32.1 |  |  |  | 32.1 | 23.3 | 32.1 | 33.4 | 23.0 | 23.3 | 20.0 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 32.1 |  |  |  | 32.1 | 23.3 | 32.1 | 33.4 | 23.0 | 23.3 | 20.0 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 32.1 |  |  |  | 32.1 | 23.3 | 32.1 | 33.4 | 23.0 | 23.3 | 20.0 | top held |  |
| 99 | Tome of Knowledge (13385) | 29.6 |  |  |  | 29.6 | 21.7 | 29.6 | 30.9 | 22.2 | 22.7 | 20.2 | top held |  |
| 100 | Despair's End (278405) | 27.6 |  |  |  | 27.6 | 22.7 | 27.6 | 30.1 | 25.9 | 21.5 | 21.0 | top held |  |
| 101 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 28.9 |  |  |  | 28.9 | 21.0 | 28.9 | 30.1 | 20.7 | 20.9 | 18.0 | top held |  |
| 106 | Arachnidian Branch of the Monkey (15985, suffix 608) | 28.9 |  |  |  | 28.9 | 21.0 | 28.9 | 30.1 | 20.7 | 20.9 | 18.0 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272087) | 27.2 |  |  |  | 27.2 | 22.5 | 27.2 | 29.7 | 25.3 | 20.2 | 19.8 | top held |  |
| 124 | Furbolg Medicine Pouch (16768) | 13.6 |  |  |  | 13.6 | 11.2 | 13.6 | 14.9 | 12.4 | 9.5 | 9.2 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 0.4 | 2.6 | 2.9 | 1.7 | 2.2 | 2.2 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -24.7 |  |  |  | -24.7 | -23.0 | -24.7 | -23.5 | -15.5 | -18.9 | -14.2 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

