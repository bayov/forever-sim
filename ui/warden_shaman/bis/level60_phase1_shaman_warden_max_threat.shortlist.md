# Shortlist: shaman_warden_max_threat

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5997b82a4ef6bb8f6767`, in 17m58s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 50.4% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 50.4% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 37.5961, Crit 20.1372, Hit 19.1863, Parry 18.3092, Dodge 14.8581, SpellPenetration 3.0318
- below 8% hit: Hit 50.7157, Expertise 35.1925, Crit 20.0714, Parry 17.8840, Dodge 14.1919, SpellPenetration 2.7780
- above 8% hit: Expertise 38.4741, Crit 20.0907, Hit 18.3410, Parry 17.8652, Dodge 14.3381, SpellPenetration 3.0553
- below 440 Defense: Expertise 36.7044, Crit 21.0215, Hit 20.1225, Parry 18.6573, Dodge 14.5087, SpellPenetration 2.9741
- above 440 Defense: Expertise 41.6460, Crit 21.6912, Hit 20.2278, Parry 19.6395, Dodge 15.4480, SpellPenetration 2.9502
- below uncrushable: Expertise 37.7407, Parry 27.2198, Dodge 23.7648, Crit 20.1839, Hit 19.1809, Block 6.1015
- above uncrushable: Expertise 37.6581, Parry 21.5127, Crit 20.1789, Hit 19.1844, Dodge 18.0584, SpellPenetration 3.1296

## head (38 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 86.5 |  |  |  | 86.5 | 149.6 | 84.4 | 83.6 | 87.5 | 91.0 | 84.3 | top |  |
| 2 | Spiritcaller Headdress (280963) | 109.3 |  |  | 8.7 | 118.0 | 147.3 | 117.4 | 115.5 | 113.1 | 112.9 | 111.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 3 | Mask of Festering Madness (278237) | 99.2 |  |  |  | 99.2 | 136.7 | 98.1 | 94.5 | 95.4 | 110.2 | 97.4 | top |  |
| 4 | Black Dragonscale Helm (252605) | 127.5 |  |  |  | 127.5 | 127.4 | 127.2 | 128.4 | 128.8 | 136.2 | 126.8 | top, current | yes |
| 5 | Helm of the Murkwatch (278417) | 104.8 |  |  |  | 104.8 | 135.6 | 104.0 | 102.8 | 100.9 | 99.2 | 97.7 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 114.8 |  |  |  | 114.8 | 114.7 | 114.5 | 109.0 | 109.5 | 127.1 | 112.0 | top |  |
| 7 | Spiritcaller Crown (280957) | 110.9 |  |  | 11.7 | 122.6 | 120.7 | 122.7 | 119.8 | 118.2 | 122.1 | 117.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Howling Peak Helm (279515) | 112.1 |  |  |  | 112.1 | 111.9 | 111.9 | 107.6 | 107.5 | 121.8 | 108.9 | top |  |
| 9 | Coif of The Five Thunders (227002) | 111.1 |  |  | 7.4 | 118.5 | 116.8 | 118.5 | 118.4 | 116.9 | 114.5 | 113.7 | top |  |
| 10 | Roostkeeper's Visage (278273) | 110.7 |  |  |  | 110.7 | 107.7 | 110.9 | 101.1 | 111.0 | 118.3 | 106.9 | top |  |
| 11 | Face of The Five Thunders (227021) | 108.8 |  |  | 7.4 | 116.2 | 115.0 | 116.1 | 116.1 | 115.0 | 112.0 | 111.0 | top |  |
| 12 | Blue Dragonscale Helm (252604) | 85.6 |  |  |  | 85.6 | 116.0 | 84.8 | 86.1 | 84.2 | 82.6 | 82.3 | top |  |
| 13 | Scarlet Executioner's Guise (284086) | 68.7 |  |  |  | 68.7 | 115.3 | 67.4 | 70.7 | 70.7 | 68.1 | 68.2 | top |  |
| 14 | Mask of the Dreadmother (278936) | 96.4 |  |  |  | 96.4 | 95.5 | 95.7 | 86.5 | 93.0 | 112.0 | 94.7 | top |  |
| 15 | Outlaw's Collar (279253) | 103.1 |  |  |  | 103.1 | 102.8 | 103.0 | 98.2 | 99.6 | 109.9 | 99.2 | top |  |
| 16 | Backwood Helm (18421) | 97.4 |  |  |  | 97.4 | 97.4 | 97.2 | 94.3 | 94.8 | 103.8 | 94.7 | top, guide |  |
| 17 | Skyfury Helm (20134) | 103.5 |  |  |  | 103.5 | 103.0 | 103.4 | 103.4 | 102.8 | 99.2 | 98.1 | top |  |
| 18 | Beaststalker's Cap (16677) | 88.2 |  |  | 9.2 | 97.3 | 97.3 | 97.2 | 92.9 | 92.6 | 103.4 | 93.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Helmet of Ten Storms (16947) | 102.1 |  |  |  | 102.1 | 102.0 | 102.0 | 101.0 | 99.5 | 96.4 | 95.0 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Tempestwing Circlet (278280) | 97.1 |  |  |  | 97.1 | 96.7 | 97.0 | 98.6 | 99.0 | 94.3 | 93.2 | top |  |
| 21 | Spiritcaller Helmet (280951) | 95.7 |  |  | 2.6 | 98.3 | 97.5 | 98.3 | 95.9 | 94.4 | 93.2 | 91.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Moon Guard Warhelm (278524) | 98.2 |  |  |  | 98.2 | 96.9 | 98.2 | 96.9 | 96.0 | 93.0 | 91.7 | top |  |
| 23 | Braincage (12549) | 66.2 |  |  |  | 66.2 | 98.0 | 65.2 | 67.2 | 66.0 | 63.3 | 62.8 | top |  |
| 27 | Crown of The Five Thunders (227013) | 87.6 |  |  | 7.4 | 94.9 | 94.8 | 94.8 | 93.9 | 93.0 | 90.4 | 89.3 | top |  |
| 28 | Starsong Circlet (278457) | 94.1 |  |  |  | 94.1 | 91.6 | 94.3 | 91.5 | 90.1 | 90.1 | 89.0 | top |  |
| 30 | Shapeshifter's Helm (270117) | 77.5 |  |  |  | 77.5 | 77.4 | 76.9 | 70.8 | 75.9 | 93.2 | 77.7 | top |  |
| 31 | Helm of Narv (2245) | 88.9 |  |  |  | 88.9 | 88.2 | 88.8 | 82.5 | 81.8 | 92.4 | 82.9 | guide |  |
| 32 | Dinofrill Casque (280019) | 87.6 |  |  |  | 87.6 | 87.4 | 87.5 | 82.6 | 82.5 | 91.6 | 82.9 | guide |  |
| 34 | Coif of Elements (16667) | 80.9 |  |  | 7.0 | 88.0 | 87.5 | 87.9 | 87.5 | 86.0 | 84.1 | 83.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Shadowcraft Cap (16707) | 70.4 |  |  | 6.5 | 76.9 | 76.6 | 76.7 | 72.3 | 73.2 | 84.6 | 75.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defias Enforcer's Mask (287019) | 78.1 |  |  |  | 78.1 | 75.1 | 79.0 | 75.2 | 79.3 | 74.9 | 73.8 | unvalued: set not in the sim |  |
| 60 | Magister's Crown (16686) | 64.0 |  |  | 6.7 | 70.6 | 70.3 | 70.6 | 72.1 | 71.7 | 69.0 | 68.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Cowl (16720) | 59.2 |  |  | 12.3 | 71.5 | 71.5 | 71.3 | 72.0 | 71.7 | 69.3 | 68.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Mask (16698) | 63.7 |  |  | 6.7 | 70.3 | 70.1 | 70.3 | 70.6 | 70.4 | 68.1 | 67.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Savage Gladiator Helm (11729) | 68.4 |  |  |  | 68.4 | 67.9 | 68.4 | 63.4 | 62.5 | 69.9 | 63.3 | guide: set not in the sim |  |
| 82 | Devout Crown (16693) | 57.1 |  |  | 6.7 | 63.7 | 63.9 | 63.6 | 64.4 | 64.4 | 61.8 | 61.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 3.1 | 2.7 | 2.9 | 2.8 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 63.1 |  |  |  | 63.1 | 94.4 | 62.1 | 62.4 | 63.2 | 65.0 | 61.8 | top |  |
| 2 | Star of Mystaria (12103) | 41.6 |  |  |  | 41.6 | 82.8 | 40.5 | 42.9 | 43.2 | 40.9 | 40.5 | top |  |
| 3 | Horn of Ve'han (275736) | 41.6 |  |  |  | 41.6 | 82.6 | 40.2 | 38.8 | 42.1 | 46.4 | 40.9 | top |  |
| 4 | Skywarden Pendant (278298) | 51.2 |  |  |  | 51.2 | 82.5 | 50.3 | 49.8 | 50.8 | 57.2 | 51.2 | top |  |
| 5 | Great Bear's Mark (278323) | 73.0 |  |  |  | 73.0 | 70.1 | 73.6 | 68.3 | 76.6 | 77.8 | 72.1 | top, current | yes |
| 6 | Nacreous Shell Necklace (22403) | 44.8 |  |  |  | 44.8 | 75.9 | 43.9 | 45.7 | 45.7 | 44.0 | 43.7 | top |  |
| 7 | Gorget of Remorse (278475) | 59.7 |  |  |  | 59.7 | 73.7 | 59.7 | 59.3 | 62.0 | 58.8 | 58.3 | top |  |
| 8 | Beads of Ogre Might (22150) | 38.6 |  |  |  | 38.6 | 69.6 | 37.7 | 39.4 | 39.6 | 37.8 | 37.5 | top |  |
| 9 | Pendant of Celerity (22340) | 37.3 |  |  |  | 37.3 | 68.7 | 36.4 | 37.2 | 38.1 | 42.8 | 38.5 | top |  |
| 10 | King's Covenant (278495) | 49.5 |  |  |  | 49.5 | 67.3 | 49.1 | 50.7 | 50.7 | 49.5 | 49.5 | top |  |
| 11 | Amulet of the Darkmoon (19491) | 55.0 |  |  |  | 55.0 | 54.3 | 54.9 | 52.7 | 54.1 | 64.6 | 56.1 | top, guide |  |
| 12 | Everstaring Abomination Eye (284097) | 31.2 |  |  |  | 31.2 | 62.9 | 30.3 | 30.8 | 31.0 | 29.8 | 29.2 | top |  |
| 13 | Oath of Elune (278538) | 48.0 |  |  |  | 48.0 | 47.0 | 47.1 | 43.3 | 47.4 | 61.0 | 49.5 | top |  |
| 14 | Eskhandar's Collar (18205) | 46.8 |  |  | 6.5 | 53.2 | 52.5 | 52.7 | 52.3 | 53.8 | 60.7 | 54.3 | top |  |
| 15 | Talisman of Evasion (13177) | 39.2 |  |  |  | 39.2 | 38.5 | 38.3 | 34.5 | 40.0 | 59.6 | 44.4 | top, guide |  |
| 16 | Sentimental Locket (276740) | 27.7 |  |  |  | 27.7 | 58.9 | 26.9 | 29.1 | 29.2 | 27.9 | 28.0 | top |  |
| 17 | Evil Eye Pendant (18381) | 38.7 |  |  |  | 38.7 | 38.5 | 38.2 | 33.0 | 38.7 | 55.1 | 41.7 | top, guide |  |
| 18 | Shockseed Amulet (278546) | 53.8 |  |  |  | 53.8 | 53.1 | 53.8 | 54.2 | 54.8 | 52.6 | 52.1 | top |  |
| 19 | Lady Maye's Pendant (14558) | 45.0 |  |  |  | 45.0 | 44.7 | 45.0 | 45.8 | 45.8 | 44.0 | 43.5 | top |  |
| 20 | Riptide Pendant (278933) | 44.4 |  |  |  | 44.4 | 43.7 | 44.3 | 45.0 | 45.7 | 43.7 | 43.3 | top |  |
| 21 | Prismatic Pendant of Eluding (12048, suffix 1773) | 31.2 |  |  |  | 31.2 | 30.4 | 30.6 | 29.9 | 31.5 | 45.0 | 35.4 | top |  |
| 22 | Seed of Unreason (278271) | 42.0 |  |  |  | 42.0 | 41.4 | 41.9 | 43.8 | 44.9 | 42.1 | 42.0 | top |  |
| 23 | Verek's Collar (11755) | 33.0 |  |  |  | 33.0 | 32.1 | 32.3 | 30.5 | 33.4 | 44.8 | 35.8 | top, guide |  |
| 24 | Scout's Medallion (19534) | 35.6 |  |  |  | 35.6 | 35.4 | 35.5 | 33.1 | 34.1 | 42.7 | 35.8 | top |  |
| 25 | Jungle Necklace of Eluding (12046, suffix 1769) | 29.4 |  |  |  | 29.4 | 28.6 | 28.8 | 28.2 | 29.7 | 42.6 | 33.5 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 37.2 |  |  |  | 37.2 | 36.7 | 37.2 | 35.5 | 36.1 | 40.3 | 36.3 | top |  |
| 32 | Mark of Fordring (15411) | 34.8 |  |  |  | 34.8 | 34.2 | 34.7 | 36.3 | 37.1 | 34.8 | 34.8 | top |  |
| 38 | Beads of Ogre Mojo (22149) | 34.9 |  |  |  | 34.9 | 34.4 | 35.0 | 35.3 | 35.2 | 34.2 | 33.8 | top |  |
| 95 | Lei of Lilies (1315) | 11.1 |  |  |  | 11.1 | 11.4 | 11.0 | 10.1 | 10.4 | 10.0 | 9.5 | unvalued: unmodelled use |  |

## shoulder (40 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of the Hollow God (278431) | 98.8 |  |  |  | 98.8 | 145.7 | 97.6 | 98.9 | 97.0 | 94.4 | 93.3 | top |  |
| 2 | Spaulders of the King's Hunt (278410) | 97.5 |  |  |  | 97.5 | 129.1 | 96.5 | 94.8 | 94.2 | 100.4 | 93.2 | top |  |
| 3 | Spaulders of Lost Paths (278421) | 88.2 |  |  |  | 88.2 | 118.9 | 86.8 | 84.6 | 85.9 | 103.9 | 89.7 | top |  |
| 4 | Pauldrons of The Five Thunders (227003) | 79.0 |  |  | 7.4 | 86.4 | 117.1 | 85.6 | 85.5 | 83.6 | 82.5 | 81.7 | top |  |
| 5 | Auroral Epaulets (278607) | 81.3 |  |  |  | 81.3 | 111.7 | 80.5 | 83.1 | 82.3 | 79.9 | 79.7 | top |  |
| 6 | Dreamless Sky Epaulets (278441) | 78.3 |  |  |  | 78.3 | 109.0 | 77.5 | 79.0 | 78.5 | 76.2 | 75.5 | top |  |
| 7 | Twin Fang Mantle (278660) | 92.7 |  |  |  | 92.7 | 107.7 | 92.2 | 91.1 | 91.4 | 97.5 | 90.7 | top |  |
| 8 | Darkspear Epaulets (272106) | 96.3 |  |  |  | 96.3 | 95.9 | 96.1 | 91.4 | 92.0 | 106.9 | 94.5 | top, current | yes |
| 9 | Spaulders of The Five Thunders (227019) | 97.5 |  |  | 7.4 | 104.9 | 101.7 | 105.8 | 102.8 | 105.9 | 101.5 | 100.7 | top |  |
| 10 | Defiler's Chain Pauldrons (20158) | 91.7 |  |  | 7.1 | 98.8 | 98.6 | 98.6 | 94.8 | 94.3 | 104.9 | 95.1 | top, guide |  |
| 11 | Truestrike Shoulders (12927) | 57.8 |  |  |  | 57.8 | 104.6 | 56.5 | 58.0 | 57.4 | 55.5 | 54.9 | top |  |
| 12 | Darkspear Pauldrons (272105) | 87.3 |  |  |  | 87.3 | 86.9 | 87.1 | 83.3 | 85.0 | 99.5 | 87.2 | top |  |
| 13 | Hermit's Pauldron (275737) | 56.7 |  |  |  | 56.7 | 97.4 | 55.5 | 57.0 | 55.9 | 54.2 | 53.9 | top |  |
| 14 | Defiler's Mail Pauldrons (20203) | 88.7 |  |  | 7.1 | 95.7 | 95.5 | 95.5 | 93.7 | 92.9 | 96.8 | 91.3 | top |  |
| 15 | Spiritcaller Mantle (280962) | 85.2 |  |  | 8.7 | 93.9 | 93.3 | 93.9 | 92.9 | 91.4 | 89.4 | 88.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Spiritcaller Spaulders (280956) | 80.7 |  |  | 11.7 | 92.4 | 91.2 | 92.5 | 90.3 | 88.3 | 87.7 | 86.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Savage Gladiator Shoulders (277117) | 60.0 |  |  |  | 60.0 | 91.0 | 59.1 | 58.4 | 56.9 | 56.2 | 55.3 | top, unvalued: set not in the sim |  |
| 18 | Defiler's Leather Shoulders (20194) | 77.9 |  |  | 7.1 | 85.0 | 84.2 | 84.9 | 80.7 | 80.4 | 90.6 | 81.9 | top |  |
| 19 | Death's Clutch (14503) | 71.0 |  |  |  | 71.0 | 89.5 | 70.5 | 70.4 | 70.5 | 74.5 | 69.7 | top |  |
| 20 | Wyrmhide Spaulders (12082) | 41.7 |  |  |  | 41.7 | 88.8 | 40.5 | 42.8 | 42.3 | 40.7 | 40.6 | top |  |
| 21 | Defiler's Lizardhide Shoulders (20175) | 83.4 |  |  | 2.1 | 85.5 | 84.8 | 85.4 | 83.1 | 82.4 | 87.9 | 81.7 | top |  |
| 22 | Spiritcaller Mantle (276540) | 78.1 |  |  | 8.7 | 86.8 | 86.3 | 86.8 | 85.7 | 84.3 | 82.6 | 81.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Spiritcaller Spaulders (273934) | 73.3 |  |  | 11.7 | 85.0 | 83.9 | 85.0 | 83.1 | 81.2 | 80.7 | 79.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Skyhowl Spaulder (278959) | 81.3 |  |  |  | 81.3 | 78.8 | 81.6 | 80.5 | 78.3 | 78.7 | 78.6 | top |  |
| 26 | Bone Golem Shoulders (18686) | 73.4 |  |  |  | 73.4 | 73.2 | 73.3 | 70.2 | 69.9 | 80.3 | 71.5 | top, guide |  |
| 27 | Darkspear Shoulderguards (272958) | 79.6 |  |  |  | 79.6 | 79.0 | 79.6 | 79.1 | 77.1 | 75.5 | 74.5 | top |  |
| 28 | Stratholme Militia Shoulderguard (18742) | 70.2 |  |  |  | 70.2 | 70.0 | 70.1 | 66.1 | 66.1 | 78.9 | 68.7 | top |  |
| 30 | Shadowcraft Spaulders (16708) | 58.2 |  |  | 6.5 | 64.7 | 70.7 | 64.4 | 61.0 | 61.8 | 74.6 | 64.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Beaststalker's Mantle (16679) | 59.6 |  |  | 9.2 | 68.8 | 68.9 | 68.7 | 65.1 | 64.4 | 70.6 | 64.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Pauldrons of Elements (16669) | 60.1 |  |  | 7.0 | 67.1 | 66.6 | 67.1 | 65.8 | 64.3 | 63.4 | 62.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Spiritcaller Epaulets (280944) | 63.5 |  |  | 2.6 | 66.1 | 66.1 | 66.0 | 64.2 | 62.5 | 61.6 | 60.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Stormshroud Shoulders (15058) | 52.0 |  |  | 3.4 | 55.4 | 54.7 | 54.8 | 54.0 | 54.7 | 61.9 | 55.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Spiritcaller Epaulets (273938) | 57.6 |  |  | 2.6 | 60.2 | 60.1 | 60.1 | 58.3 | 56.7 | 55.9 | 55.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Mantle of The Five Thunders (227011) | 52.5 |  |  | 7.4 | 59.8 | 59.8 | 59.8 | 58.2 | 56.7 | 56.0 | 55.1 | set partner |  |
| 56 | Wildheart Spaulders (16718) | 47.3 |  |  | 12.3 | 59.6 | 59.6 | 59.6 | 59.7 | 59.2 | 57.6 | 56.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Magister's Mantle (16689) | 46.4 |  |  | 6.7 | 53.0 | 52.8 | 53.0 | 54.2 | 53.8 | 51.8 | 51.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Mantle (16701) | 46.5 |  |  | 6.7 | 53.1 | 52.7 | 53.2 | 52.7 | 52.2 | 51.1 | 50.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Mantle (16695) | 41.0 |  |  | 6.7 | 47.7 | 47.8 | 47.6 | 49.0 | 49.0 | 46.8 | 46.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Defias Enforcer's Shoulderpads (276741) | 43.1 |  |  |  | 43.1 | 42.5 | 43.1 | 42.2 | 41.9 | 40.6 | 39.9 | unvalued: set not in the sim |  |
| 175 | Twilight Cultist Mantle (20406) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | 2.8 | 2.5 | 2.6 | 2.6 | unvalued: set not in the sim |  |

## back (29 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 63.4 |  |  |  | 63.4 | 97.3 | 62.6 | 63.9 | 63.6 | 61.9 | 61.3 | top |  |
| 2 | Cloak of the Unerring (278412) | 63.0 |  |  |  | 63.0 | 93.7 | 62.1 | 62.6 | 62.9 | 65.4 | 62.0 | top |  |
| 3 | Eskhandar's Pelt (18204) | 54.7 |  |  | 6.5 | 61.2 | 92.6 | 60.3 | 61.1 | 61.5 | 59.1 | 58.4 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 76.6 |  |  |  | 76.6 | 73.8 | 77.1 | 70.3 | 79.5 | 83.2 | 75.5 | top, current | yes |
| 5 | Decayer's Drape (278270) | 49.9 |  |  |  | 49.9 | 79.6 | 49.2 | 49.3 | 48.9 | 48.8 | 48.8 | top |  |
| 6 | Arcanoweave Cloak (272411) | 48.2 |  |  |  | 48.2 | 79.0 | 47.4 | 49.4 | 49.2 | 47.8 | 47.7 | top |  |
| 7 | Howler's Furs (272414) | 44.2 |  |  |  | 44.2 | 75.2 | 43.4 | 44.7 | 44.6 | 42.9 | 42.5 | top |  |
| 8 | Omenfur Pelt (278962) | 58.4 |  |  |  | 58.4 | 74.0 | 57.9 | 55.1 | 56.1 | 66.1 | 57.6 | top |  |
| 9 | Shifting Cloak (18511) | 55.0 |  |  |  | 55.0 | 54.1 | 54.4 | 51.9 | 53.7 | 71.9 | 58.5 | top, guide |  |
| 10 | Stalwart Cloak (272415) | 37.9 |  |  |  | 37.9 | 69.4 | 37.0 | 36.6 | 35.8 | 35.2 | 34.4 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 61.2 |  |  |  | 61.2 | 60.6 | 61.1 | 60.3 | 60.9 | 65.8 | 60.5 | top |  |
| 12 | Phantom Commander Cloak (278259) | 48.2 |  |  |  | 48.2 | 47.7 | 48.1 | 46.0 | 47.4 | 59.8 | 50.4 | top |  |
| 13 | Cloak of Flames (3475) | 24.9 |  |  |  | 24.9 | 56.5 | 24.1 | 24.9 | 24.4 | 23.7 | 23.8 | top |  |
| 14 | Sapphiron Drape (17078) | 51.0 |  |  |  | 51.0 | 50.2 | 51.0 | 51.1 | 51.0 | 49.6 | 49.1 | top |  |
| 15 | Cape of the Black Baron (13340) | 40.9 |  |  |  | 40.9 | 40.3 | 40.8 | 39.6 | 40.6 | 48.7 | 42.2 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 39.0 |  |  |  | 39.0 | 38.8 | 39.0 | 36.2 | 37.1 | 46.4 | 39.1 | top |  |
| 17 | Drape of the Black Thorn (278215) | 45.9 |  |  |  | 45.9 | 45.6 | 45.9 | 45.0 | 45.3 | 43.5 | 42.6 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 29.5 |  |  |  | 29.5 | 45.2 | 29.1 | 28.8 | 29.4 | 34.7 | 30.4 | top |  |
| 19 | Blackveil Cape (11626) | 35.5 |  |  |  | 35.5 | 35.1 | 35.4 | 34.2 | 35.2 | 43.0 | 37.0 | top |  |
| 20 | Stoneskin Gargoyle Cape (13397) | 40.0 |  |  |  | 40.0 | 39.5 | 39.9 | 37.6 | 37.5 | 42.1 | 38.0 | top, guide |  |
| 21 | Cloak of the Tidemistress (276737) | 25.9 |  |  |  | 25.9 | 41.6 | 25.4 | 24.4 | 23.8 | 23.5 | 22.8 | top |  |
| 22 | Deathguard's Cloak (20068) | 40.2 |  |  |  | 40.2 | 39.4 | 40.2 | 39.1 | 39.3 | 41.3 | 38.6 | top |  |
| 23 | Predator's Shroud (287044) | 36.6 |  |  |  | 36.6 | 36.3 | 36.6 | 34.3 | 34.7 | 39.7 | 35.1 | top |  |
| 24 | Blisterbane Wrap (12552) | 31.8 |  |  |  | 31.8 | 31.6 | 31.8 | 29.8 | 30.7 | 39.4 | 32.8 | top |  |
| 31 | Heliotrope Cloak (18496) | 36.1 |  |  |  | 36.1 | 36.1 | 36.0 | 37.8 | 38.3 | 35.8 | 35.7 | top |  |
| 38 | Hide of the Wild (18510) | 36.6 |  |  |  | 36.6 | 36.0 | 36.7 | 36.4 | 36.0 | 35.3 | 34.9 | top |  |
| 62 | Redoubt Cloak (18495) | 26.6 |  |  |  | 26.6 | 26.7 | 26.1 | 20.6 | 24.8 | 32.8 | 25.0 | guide |  |
| 65 | The Emperor's New Cape (11930) | 30.3 |  |  |  | 30.3 | 30.2 | 30.3 | 27.6 | 27.8 | 32.6 | 28.4 | guide |  |
| 80 | Horseman's Unyielding Shroud (284100) | 28.5 |  |  |  | 28.5 | 28.0 | 28.6 | 27.6 | 27.4 | 26.7 | 26.1 | unvalued: set not in the sim |  |

## chest (35 of 2522 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 127.2 |  |  |  | 127.2 | 188.3 | 125.5 | 124.2 | 125.5 | 143.7 | 129.7 | top |  |
| 2 | Wildfang Chainmail (278544) | 130.5 |  |  |  | 130.5 | 161.9 | 129.5 | 126.9 | 126.1 | 137.2 | 125.9 | top |  |
| 3 | Breastplate of Bloodthirst (12757) | 119.7 |  |  |  | 119.7 | 150.1 | 118.7 | 115.5 | 116.6 | 132.1 | 118.7 | top |  |
| 4 | Dawn Armor (252483) | 116.6 |  |  |  | 116.6 | 147.6 | 115.6 | 113.6 | 116.0 | 135.2 | 119.2 | top |  |
| 5 | Furbolg Rib Protector (280084) | 96.2 |  |  |  | 96.2 | 143.2 | 94.8 | 92.0 | 91.5 | 102.4 | 92.8 | top, guide |  |
| 6 | Cuirass of the Broken Oath (278275) | 132.1 |  |  |  | 132.1 | 131.8 | 131.9 | 127.1 | 127.0 | 140.0 | 127.3 | top |  |
| 7 | Chain of the Dark Elder (278314) | 131.8 |  |  |  | 131.8 | 129.5 | 131.8 | 130.5 | 129.6 | 139.1 | 130.8 | top |  |
| 8 | Onyxia Scale Breastplate (15141) | 133.7 |  |  |  | 133.7 | 133.2 | 133.5 | 129.8 | 128.3 | 134.8 | 127.3 | top, current | yes |
| 9 | Tunic of the Restless (278449) | 102.9 |  |  |  | 102.9 | 134.0 | 101.9 | 97.4 | 98.3 | 115.1 | 101.0 | top |  |
| 10 | Robes of Dark Summons (280057) | 71.4 |  |  |  | 71.4 | 127.1 | 70.0 | 70.8 | 70.2 | 69.1 | 68.3 | top |  |
| 11 | Ritualforged Breastplate (280210) | 119.8 |  |  |  | 119.8 | 117.6 | 119.9 | 114.2 | 113.0 | 124.8 | 115.4 | top |  |
| 12 | Chain of The Five Thunders (227024) | 115.8 |  |  | 7.4 | 123.2 | 121.7 | 123.2 | 122.5 | 120.8 | 118.3 | 117.2 | top |  |
| 13 | Spiritcaller Armor (280955) | 105.8 |  |  | 11.7 | 117.5 | 116.2 | 117.5 | 115.6 | 112.9 | 111.5 | 110.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Vest of the Lightless Sky (278509) | 110.9 |  |  |  | 110.9 | 109.6 | 110.8 | 107.8 | 108.6 | 117.1 | 108.4 | top |  |
| 15 | Shadowcraft Tunic (16721) | 85.2 |  |  | 6.5 | 91.7 | 116.8 | 90.8 | 87.4 | 88.6 | 102.9 | 91.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Beaststalker's Tunic (16674) | 100.4 |  |  | 9.2 | 109.5 | 109.1 | 109.4 | 105.4 | 104.9 | 116.2 | 106.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Ogre Forged Hauberk (18530) | 108.0 |  |  |  | 108.0 | 107.4 | 107.8 | 104.7 | 104.6 | 114.5 | 105.0 | top, guide |  |
| 18 | Savage Gladiator Chain (11726) | 110.4 |  |  |  | 110.4 | 109.4 | 110.3 | 107.3 | 107.0 | 113.2 | 106.2 | top, guide: set not in the sim |  |
| 19 | Spiritcaller Embrace (280961) | 103.8 |  |  | 8.7 | 112.5 | 111.9 | 112.5 | 110.3 | 108.4 | 106.6 | 105.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Timbermaw Tunic (252484) | 103.2 |  |  |  | 103.2 | 101.4 | 103.1 | 103.1 | 104.3 | 112.3 | 104.7 | top |  |
| 21 | Breastplate of the Drowned Moon (278931) | 109.9 |  |  |  | 109.9 | 108.7 | 110.0 | 107.5 | 105.0 | 103.6 | 102.1 | top |  |
| 22 | Starshaper Vestments (278307) | 108.4 |  |  |  | 108.4 | 107.7 | 108.4 | 109.0 | 108.3 | 104.4 | 103.2 | top |  |
| 23 | Vest of The Five Thunders (227004) | 99.8 |  |  | 7.4 | 107.2 | 105.5 | 107.2 | 105.5 | 103.2 | 102.4 | 101.5 | top |  |
| 26 | Bloodmail Hauberk (14611) | 82.8 |  |  | 11.4 | 94.2 | 93.4 | 93.5 | 92.6 | 91.7 | 98.5 | 91.7 | set partner |  |
| 27 | Tunic of The Five Thunders (227016) | 91.0 |  |  | 7.4 | 98.4 | 98.2 | 98.3 | 96.8 | 95.4 | 93.2 | 92.0 | set partner |  |
| 30 | Vest of Elements (16666) | 87.0 |  |  | 7.0 | 94.0 | 92.5 | 94.1 | 92.1 | 89.6 | 89.3 | 88.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Spiritcaller Breastplate (280950) | 82.5 |  |  | 2.6 | 85.1 | 85.0 | 85.0 | 82.5 | 80.2 | 79.1 | 77.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Defias Enforcer's Chest (287020) | 74.7 |  |  |  | 74.7 | 73.8 | 74.6 | 71.3 | 72.0 | 84.5 | 74.6 | unvalued: set not in the sim |  |
| 56 | Stormshroud Armor (15056) | 64.1 |  |  | 3.4 | 67.5 | 66.7 | 66.8 | 67.9 | 69.2 | 74.9 | 69.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Magister's Robes (16688) | 63.8 |  |  | 6.7 | 70.4 | 70.2 | 70.4 | 71.7 | 71.4 | 68.7 | 68.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Wildheart Vest (16706) | 55.3 |  |  | 12.3 | 67.6 | 68.0 | 67.5 | 67.3 | 66.7 | 64.7 | 63.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Robe (16700) | 61.2 |  |  | 6.7 | 67.9 | 67.5 | 67.8 | 67.4 | 67.0 | 65.1 | 64.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Devout Robe (16690) | 58.1 |  |  | 6.7 | 64.7 | 64.9 | 64.6 | 65.3 | 65.1 | 62.6 | 61.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dragonscale Breastplate (8367) | 30.8 |  |  |  | 30.8 | 30.8 | 30.8 | 26.9 | 24.1 | 25.5 | 25.1 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 3.8 | 3.3 | 3.5 | 3.4 | unvalued: set not in the sim |  |

## wrist (31 of 1490 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreamsap Wristguards (278542) | 57.1 |  |  |  | 57.1 | 88.3 | 56.2 | 57.6 | 57.5 | 55.6 | 55.1 | top |  |
| 2 | Kindred Bands (278499) | 77.8 |  |  |  | 77.8 | 77.6 | 77.6 | 75.1 | 75.2 | 85.0 | 76.0 | top, current | yes |
| 3 | Slashclaw Bracers (13211) | 47.9 |  |  |  | 47.9 | 79.5 | 46.9 | 46.5 | 46.3 | 49.5 | 46.0 | top, guide |  |
| 4 | Astral Bindings (278300) | 74.8 |  |  |  | 74.8 | 72.3 | 75.2 | 68.6 | 76.4 | 79.2 | 72.2 | top |  |
| 5 | Vambraces of Echoing Stone (279494) | 72.7 |  |  |  | 72.7 | 72.0 | 72.8 | 72.3 | 71.5 | 69.7 | 68.9 | top |  |
| 6 | Blackmist Armguards (12966) | 40.4 |  |  |  | 40.4 | 71.7 | 39.6 | 39.9 | 39.4 | 38.4 | 37.8 | top |  |
| 7 | Time-Forgotten Bindings (287041) | 39.5 |  |  |  | 39.5 | 71.2 | 38.6 | 38.2 | 37.4 | 36.7 | 35.9 | top |  |
| 8 | Bracers of Natural Order (278458) | 67.8 |  |  |  | 67.8 | 67.1 | 67.8 | 66.8 | 66.3 | 69.7 | 65.6 | top |  |
| 9 | Forest Stalker's Bracers (19587) | 59.3 |  |  |  | 59.3 | 58.5 | 59.2 | 56.7 | 57.6 | 68.3 | 59.8 | top |  |
| 10 | Sky-Shorn Bracers (278473) | 62.7 |  |  |  | 62.7 | 62.6 | 62.5 | 60.1 | 60.0 | 67.3 | 60.5 | top |  |
| 11 | Black Court Bindings (279047) | 35.7 |  |  |  | 35.7 | 66.9 | 34.9 | 35.4 | 35.1 | 34.1 | 33.6 | top |  |
| 12 | Bands of the Abyss (278435) | 53.6 |  |  |  | 53.6 | 53.1 | 53.6 | 50.6 | 51.3 | 60.2 | 52.7 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 51.8 |  |  |  | 51.8 | 51.1 | 51.7 | 49.4 | 50.3 | 59.9 | 52.3 | top |  |
| 14 | Snowdrift Bindings (278321) | 57.4 |  |  |  | 57.4 | 57.2 | 57.4 | 56.1 | 55.2 | 53.8 | 52.8 | top |  |
| 15 | Beaststalker's Bindings (16681) | 42.0 |  |  | 9.2 | 51.2 | 51.0 | 51.1 | 48.0 | 48.1 | 57.2 | 50.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bands of The Five Thunders (227017) | 49.6 |  |  | 7.4 | 56.9 | 56.2 | 57.0 | 56.3 | 55.2 | 54.6 | 54.0 | top |  |
| 17 | Bindings of The Five Thunders (227001) | 47.8 |  |  | 7.4 | 55.2 | 54.1 | 55.2 | 54.2 | 53.0 | 52.9 | 52.5 | top |  |
| 18 | Tranquil Wristguards (279256) | 54.9 |  |  |  | 54.9 | 54.2 | 54.9 | 54.4 | 53.3 | 52.1 | 51.4 | top, guide |  |
| 19 | Bindings of Elements (16671) | 37.3 |  |  | 7.0 | 44.4 | 53.9 | 44.1 | 43.8 | 43.2 | 42.3 | 41.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Satyrhide Armbands (270125) | 45.8 |  |  |  | 45.8 | 45.6 | 45.7 | 44.4 | 44.6 | 52.1 | 45.9 | top |  |
| 21 | Blackmaw Bindings (287030) | 44.6 |  |  |  | 44.6 | 44.0 | 44.5 | 42.1 | 42.3 | 50.8 | 44.7 | top |  |
| 22 | Spitfire Bracers (20481) | 46.8 |  |  |  | 46.8 | 46.5 | 46.7 | 45.7 | 45.7 | 50.2 | 46.2 | top |  |
| 23 | Windtalker's Wristguards (19582) | 50.2 |  |  |  | 50.2 | 49.7 | 50.2 | 50.1 | 49.4 | 47.7 | 47.1 | top |  |
| 24 | Shadowcraft Bracers (16710) | 37.0 |  |  | 6.5 | 43.4 | 43.2 | 43.4 | 40.8 | 41.4 | 50.2 | 43.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Lordly Armguards (13135) | 47.3 |  |  |  | 47.3 | 47.1 | 47.2 | 46.0 | 45.9 | 49.1 | 45.6 | top |  |
| 28 | Wildheart Bracers (16714) | 33.4 |  |  | 12.3 | 45.7 | 45.4 | 45.6 | 47.1 | 46.7 | 45.2 | 45.1 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Bracers of The Five Thunders (227009) | 36.0 |  |  | 7.4 | 43.3 | 43.3 | 43.3 | 42.4 | 41.6 | 41.0 | 40.4 | set partner |  |
| 49 | Rubicund Armguards (11679) | 38.2 |  |  |  | 38.2 | 38.1 | 38.2 | 35.4 | 35.0 | 39.8 | 35.5 | guide |  |
| 53 | Magister's Bindings (16683) | 31.8 |  |  | 6.7 | 38.5 | 38.2 | 38.5 | 38.9 | 38.9 | 37.7 | 37.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Dreadmist Bracers (16703) | 31.1 |  |  | 6.7 | 37.8 | 37.7 | 37.7 | 37.6 | 37.5 | 36.4 | 35.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Devout Bracers (16697) | 24.4 |  |  | 6.7 | 31.1 | 31.1 | 31.0 | 30.9 | 31.0 | 30.0 | 29.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (38 of 1761 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 54.5 | 109.1 |  |  | 163.6 | 194.3 | 162.9 | 162.3 | 160.9 | 160.8 | 160.3 | top, current | yes |
| 2 | Spiritcaller Gloves (280958) | 80.4 |  |  | 8.7 | 89.1 | 120.3 | 88.3 | 88.1 | 86.7 | 85.1 | 84.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 3 | Thunderwake Handguards (278510) | 87.2 |  |  |  | 87.2 | 117.8 | 86.4 | 85.9 | 84.2 | 82.8 | 81.7 | top |  |
| 4 | Voone's Vice Grips (13963) | 69.8 |  |  |  | 69.8 | 117.0 | 68.5 | 67.5 | 66.8 | 71.1 | 66.3 | top, guide |  |
| 5 | Longwatch Handguards (278205) | 101.1 |  |  |  | 101.1 | 100.7 | 100.8 | 99.1 | 100.2 | 113.5 | 101.7 | top |  |
| 6 | Gauntlets of The Five Thunders (227006) | 73.9 |  |  | 7.4 | 81.3 | 112.5 | 80.4 | 80.9 | 79.8 | 78.0 | 77.1 | top |  |
| 7 | Spiritcaller Gloves (276539) | 73.3 |  |  | 8.7 | 82.0 | 110.1 | 81.3 | 81.1 | 79.8 | 78.3 | 77.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 8 | Skyfury Gauntlets (20133) | 76.7 |  |  |  | 76.7 | 107.5 | 75.9 | 75.6 | 74.7 | 73.1 | 72.3 | top |  |
| 9 | Gloves of Bitter Service (278464) | 75.8 |  |  |  | 75.8 | 106.8 | 74.4 | 70.3 | 75.8 | 84.3 | 74.7 | top |  |
| 10 | Gloves of Stolen Divinity (280209) | 87.6 |  |  |  | 87.6 | 86.8 | 87.5 | 85.1 | 86.6 | 97.1 | 87.6 | top |  |
| 11 | Starbreaker Gauntlets (278496) | 95.9 |  |  |  | 95.9 | 94.0 | 96.0 | 94.1 | 92.8 | 91.7 | 90.7 | top |  |
| 12 | Raider Gloves (272099) | 81.7 |  |  |  | 81.7 | 80.8 | 81.6 | 77.4 | 78.6 | 94.0 | 81.7 | top |  |
| 13 | Mourning Handguards (279257) | 86.6 |  |  |  | 86.6 | 86.4 | 86.4 | 82.5 | 82.4 | 93.8 | 83.6 | top, guide |  |
| 14 | Gauntlets of Accuracy (18349) | 61.0 |  |  |  | 61.0 | 92.6 | 60.0 | 59.1 | 59.3 | 67.2 | 60.5 | top |  |
| 15 | Spiritcaller Grips (280952) | 78.9 |  |  | 11.7 | 90.7 | 89.4 | 90.7 | 89.8 | 88.1 | 87.0 | 86.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Gauntlets of Elements (16672) | 54.9 |  |  | 7.0 | 62.0 | 90.5 | 61.1 | 62.1 | 61.2 | 59.6 | 59.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Dreadmist Wraps (16705) | 47.8 |  |  | 6.7 | 54.4 | 86.3 | 53.5 | 54.7 | 54.8 | 52.6 | 51.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Spiritcaller Grips (273933) | 72.3 |  |  | 11.7 | 84.1 | 83.0 | 84.1 | 83.2 | 81.6 | 80.6 | 79.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Godhunter Grips (278390) | 78.9 |  |  |  | 78.9 | 78.0 | 78.8 | 76.7 | 77.1 | 83.9 | 77.1 | top |  |
| 20 | Quickdraw Gloves (18377) | 68.6 |  |  |  | 68.6 | 68.0 | 67.8 | 63.2 | 68.2 | 83.8 | 70.0 | top |  |
| 21 | Fists of The Five Thunders (227022) | 74.1 |  |  | 7.4 | 81.5 | 80.7 | 81.5 | 81.5 | 80.8 | 78.7 | 78.0 | top |  |
| 22 | Raider Gloves (272100) | 69.9 |  |  |  | 69.9 | 69.1 | 69.8 | 66.3 | 67.3 | 80.5 | 70.0 | top |  |
| 23 | Stormshroud Gloves (21278) | 45.3 |  |  | 3.4 | 48.7 | 80.1 | 47.8 | 49.9 | 49.9 | 47.7 | 47.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 24 | Bloodmail Gauntlets (14615) | 67.9 |  |  | 11.4 | 79.3 | 78.8 | 79.2 | 79.5 | 78.8 | 76.5 | 75.9 | top |  |
| 25 | Raider Handguards (272101) | 76.6 |  |  |  | 76.6 | 76.0 | 76.6 | 74.9 | 72.5 | 71.7 | 70.6 | top |  |
| 26 | Gloves of Unbound Thought (279485) | 75.8 |  |  |  | 75.8 | 75.3 | 75.7 | 76.6 | 76.1 | 73.2 | 72.3 | top |  |
| 28 | Gauntlets of Deftness (22410) | 68.8 |  |  |  | 68.8 | 68.6 | 68.7 | 64.7 | 64.3 | 76.0 | 66.7 | top, guide |  |
| 29 | Beaststalker's Gloves (16676) | 61.2 |  |  | 9.2 | 70.3 | 70.4 | 70.2 | 67.7 | 67.6 | 75.0 | 68.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Gemcutter's Grips (278918) | 71.7 |  |  |  | 71.7 | 70.7 | 71.7 | 70.9 | 70.0 | 68.4 | 67.7 | top |  |
| 33 | Spiritcaller Gauntlets (280949) | 67.9 |  |  | 2.6 | 70.5 | 70.2 | 70.5 | 69.6 | 67.9 | 66.4 | 65.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Shadowcraft Gloves (16712) | 52.5 |  |  | 6.5 | 58.9 | 58.6 | 58.8 | 56.4 | 57.1 | 64.8 | 58.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Spiritcaller Gauntlets (273937) | 61.5 |  |  | 2.6 | 64.1 | 63.9 | 64.1 | 63.4 | 61.8 | 60.4 | 59.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Savage Gladiator Grips (11730) | 62.1 |  |  |  | 62.1 | 61.9 | 62.0 | 60.1 | 59.4 | 63.7 | 59.0 | unvalued: set not in the sim |  |
| 69 | Grasp of The Five Thunders (227014) | 46.6 |  |  | 7.4 | 54.0 | 54.1 | 53.9 | 52.7 | 51.8 | 50.9 | 50.2 | set partner |  |
| 90 | Scalegut Clenchers (275616) | 47.7 |  |  |  | 47.7 | 47.6 | 47.7 | 43.4 | 42.7 | 49.7 | 43.9 | guide |  |
| 109 | Magister's Gloves (16684) | 38.0 |  |  | 6.7 | 44.7 | 44.7 | 44.6 | 44.9 | 44.9 | 43.4 | 42.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Wildheart Gloves (16717) | 25.7 |  |  | 12.3 | 38.0 | 38.3 | 37.9 | 38.2 | 38.2 | 37.1 | 36.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Devout Gloves (16692) | 31.1 |  |  | 6.7 | 37.8 | 38.0 | 37.7 | 37.6 | 37.8 | 36.5 | 36.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 71.3 |  |  |  | 71.3 | 119.0 | 69.8 | 71.9 | 71.7 | 68.4 | 67.3 | top |  |
| 2 | Waistband of Ala'ro (278320) | 85.7 |  |  |  | 85.7 | 116.4 | 85.0 | 84.6 | 83.1 | 81.6 | 80.5 | top |  |
| 3 | Winterhide Cinch (278616) | 110.0 |  |  |  | 110.0 | 107.2 | 110.7 | 108.0 | 112.8 | 115.2 | 108.9 | top, current | yes |
| 4 | Girdle of The Five Thunders (227018) | 75.1 |  |  | 7.4 | 82.5 | 113.3 | 81.7 | 82.7 | 81.5 | 79.6 | 79.0 | top |  |
| 5 | Warbelt of the Wildlord (279497) | 102.9 |  |  |  | 102.9 | 101.2 | 102.9 | 100.5 | 99.8 | 105.8 | 99.7 | top |  |
| 6 | Cord of Ancient Burden (278497) | 84.1 |  |  |  | 84.1 | 83.7 | 83.3 | 72.5 | 80.6 | 102.7 | 83.0 | top |  |
| 7 | Marksman's Girdle (22232) | 69.2 |  |  |  | 69.2 | 100.6 | 68.2 | 66.9 | 67.5 | 78.8 | 69.6 | top |  |
| 8 | Moonsplitter Cord (278308) | 87.9 |  |  |  | 87.9 | 86.0 | 87.9 | 85.4 | 87.0 | 100.3 | 90.3 | top |  |
| 9 | Belt of Endless Marches (278256) | 84.9 |  |  |  | 84.9 | 84.8 | 84.7 | 80.2 | 80.9 | 95.4 | 83.3 | top |  |
| 10 | Clutch of Andros (13956) | 56.2 |  |  |  | 56.2 | 87.9 | 55.3 | 57.8 | 57.6 | 54.7 | 54.2 | top |  |
| 11 | Ban'thok Sash (11662) | 55.3 |  |  |  | 55.3 | 86.3 | 54.5 | 55.8 | 55.5 | 53.8 | 53.3 | top |  |
| 12 | Belt of Faded Steps (278416) | 84.3 |  |  |  | 84.3 | 83.7 | 84.2 | 84.2 | 83.5 | 80.6 | 79.6 | top |  |
| 13 | Bloodmail Belt (14614) | 69.0 |  |  | 11.4 | 80.3 | 79.7 | 80.2 | 78.4 | 78.1 | 84.2 | 78.4 | top |  |
| 14 | Webwoven Sash (278659) | 52.6 |  |  |  | 52.6 | 84.1 | 51.8 | 51.4 | 51.7 | 50.5 | 49.6 | top |  |
| 15 | Girdle of Soothing Winds (278295) | 83.2 |  |  |  | 83.2 | 83.1 | 83.1 | 83.6 | 82.8 | 79.5 | 78.5 | top |  |
| 16 | Blackmaw Chain Belt (280067) | 66.8 |  |  |  | 66.8 | 66.0 | 66.2 | 62.4 | 63.2 | 81.9 | 68.1 | top, guide |  |
| 17 | Starcaller Cord (279489) | 81.0 |  |  |  | 81.0 | 79.6 | 81.1 | 79.6 | 77.9 | 77.2 | 76.3 | top |  |
| 18 | Grovemender's Cinch (278392) | 78.6 |  |  |  | 78.6 | 78.0 | 78.6 | 78.8 | 77.9 | 75.4 | 74.7 | top |  |
| 19 | Cord of The Five Thunders (227008) | 70.1 |  |  | 7.4 | 77.5 | 77.0 | 77.4 | 77.4 | 76.6 | 74.5 | 73.8 | top |  |
| 20 | Warpwood Binding (18393) | 70.5 |  |  |  | 70.5 | 70.3 | 70.4 | 68.6 | 69.0 | 74.9 | 68.7 | top, guide |  |
| 21 | Belt of the Archmage (18405) | 72.8 |  |  |  | 72.8 | 71.9 | 72.8 | 73.7 | 73.9 | 71.3 | 70.7 | top |  |
| 22 | Defiler's Mail Girdle (20195) | 63.2 |  |  | 7.1 | 70.2 | 70.3 | 70.1 | 70.6 | 70.0 | 67.3 | 66.6 | top |  |
| 23 | Beaststalker's Belt (16680) | 57.7 |  |  | 9.2 | 66.9 | 66.7 | 66.8 | 65.6 | 65.5 | 70.2 | 65.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Might of the Timbermaw (19044) | 63.6 |  |  |  | 63.6 | 62.5 | 63.6 | 62.0 | 62.6 | 70.0 | 63.7 | top |  |
| 25 | Vosh'gajin's Strand (13962) | 55.1 |  |  |  | 55.1 | 54.4 | 54.2 | 50.9 | 55.8 | 69.6 | 57.5 | top |  |
| 26 | Stormseeker's Girdle (272399) | 69.5 |  |  |  | 69.5 | 68.9 | 69.5 | 69.3 | 67.9 | 66.3 | 65.5 | top |  |
| 27 | Defiler's Chain Girdle (20150) | 59.1 |  |  | 7.1 | 66.1 | 65.4 | 66.1 | 65.6 | 65.1 | 63.2 | 62.5 | top |  |
| 29 | Sash of The Five Thunders (227010) | 57.6 |  |  | 7.4 | 65.0 | 65.0 | 64.9 | 64.2 | 63.5 | 61.8 | 61.0 | set partner |  |
| 30 | Cord of Elements (16673) | 57.1 |  |  | 7.0 | 64.1 | 63.5 | 64.1 | 64.6 | 63.6 | 62.1 | 61.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Shadowcraft Belt (16713) | 51.8 |  |  | 6.5 | 58.3 | 57.9 | 58.2 | 55.8 | 56.6 | 64.3 | 57.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Frostwolf Mail Belt (19088) | 59.1 |  |  |  | 59.1 | 59.1 | 59.0 | 56.8 | 56.4 | 62.6 | 56.7 | guide |  |
| 37 | Defiler's Leather Girdle (20190) | 53.9 |  |  | 7.1 | 60.9 | 60.2 | 60.9 | 61.0 | 60.8 | 58.7 | 58.2 | set partner |  |
| 38 | Defiler's Lizardhide Girdle (20171) | 57.9 |  |  | 2.1 | 60.0 | 60.0 | 59.9 | 61.0 | 60.7 | 57.9 | 57.3 | set partner |  |
| 55 | Scalegut Belt (275617) | 50.3 |  |  |  | 50.3 | 50.1 | 50.2 | 46.0 | 45.7 | 54.3 | 47.4 | guide |  |
| 56 | Wildheart Belt (16716) | 41.5 |  |  | 12.3 | 53.9 | 54.0 | 53.8 | 54.1 | 53.8 | 52.1 | 51.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Magister's Belt (16685) | 46.1 |  |  | 6.7 | 52.8 | 52.3 | 52.7 | 53.9 | 53.6 | 51.8 | 51.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Belt (16702) | 43.4 |  |  | 6.7 | 50.1 | 49.7 | 50.1 | 50.1 | 50.0 | 48.7 | 48.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Belt (16696) | 38.7 |  |  | 6.7 | 45.4 | 45.5 | 45.2 | 46.7 | 46.7 | 44.6 | 44.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (40 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 135.3 |  |  |  | 135.3 | 166.3 | 134.3 | 129.9 | 131.0 | 149.6 | 133.5 | top, current | yes |
| 2 | Greatbear Legguards (278958) | 134.7 |  |  |  | 134.7 | 131.4 | 134.9 | 123.8 | 135.2 | 150.3 | 133.0 | top |  |
| 3 | Overgrowth Leggings (279516) | 114.3 |  |  |  | 114.3 | 144.7 | 113.5 | 112.4 | 110.0 | 108.3 | 106.8 | top |  |
| 4 | Leggings of Borrowed Flesh (278436) | 126.7 |  |  |  | 126.7 | 126.6 | 126.4 | 124.5 | 125.6 | 140.5 | 126.7 | top |  |
| 5 | Nightsaber Leggings (279488) | 101.2 |  |  |  | 101.2 | 132.4 | 100.2 | 95.5 | 96.3 | 111.3 | 98.3 | top |  |
| 6 | Spiritcaller Leggings (280954) | 117.0 |  |  | 11.7 | 128.7 | 127.2 | 128.7 | 125.9 | 124.5 | 130.8 | 124.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Wildweave Pants (278389) | 100.2 |  |  |  | 100.2 | 130.6 | 99.4 | 99.8 | 98.7 | 96.4 | 95.5 | top |  |
| 8 | Kilt of The Five Thunders (227005) | 91.0 |  |  | 7.4 | 98.4 | 129.3 | 97.5 | 97.4 | 95.5 | 93.9 | 92.9 | top |  |
| 9 | Legguards of the Chromatic Defier (12903) | 110.6 |  |  |  | 110.6 | 109.8 | 110.4 | 104.7 | 104.6 | 122.5 | 108.3 | top, guide |  |
| 10 | Spiritcaller Leggings (273932) | 108.0 |  |  | 11.7 | 119.7 | 118.3 | 119.7 | 117.0 | 115.7 | 121.6 | 115.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Outrider's Lizardhide Pants (22741) | 120.2 |  |  |  | 120.2 | 118.9 | 120.1 | 118.8 | 118.2 | 121.5 | 116.0 | top |  |
| 12 | Blademaster Leggings (12963) | 91.0 |  |  |  | 91.0 | 120.6 | 89.1 | 91.8 | 93.6 | 107.4 | 95.8 | top |  |
| 13 | Plaguehound Leggings (18736) | 89.5 |  |  |  | 89.5 | 120.6 | 88.5 | 85.6 | 86.9 | 103.5 | 90.1 | top |  |
| 14 | Outrider's Leather Pants (22740) | 106.4 |  |  |  | 106.4 | 106.0 | 106.2 | 100.3 | 101.4 | 116.7 | 103.2 | top |  |
| 15 | Prestor's Stride (278553) | 109.0 |  |  |  | 109.0 | 108.8 | 108.9 | 102.5 | 101.3 | 115.6 | 103.8 | top |  |
| 16 | Kaldorei Resistance Leggings (278511) | 111.7 |  |  |  | 111.7 | 110.7 | 111.6 | 108.9 | 107.7 | 113.0 | 106.5 | top |  |
| 17 | Beaststalker's Pants (16678) | 92.5 |  |  | 9.2 | 101.7 | 101.4 | 101.5 | 98.0 | 98.4 | 112.6 | 100.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Leggings of Ancient Council (278443) | 111.8 |  |  |  | 111.8 | 110.8 | 111.9 | 109.7 | 108.2 | 106.0 | 104.4 | top |  |
| 19 | Legguards of Bitter Cold (278611) | 110.1 |  |  |  | 110.1 | 109.0 | 110.0 | 110.3 | 108.8 | 105.6 | 104.5 | top |  |
| 20 | Outrider's Mail Leggings (22676) | 108.2 |  |  |  | 108.2 | 108.1 | 108.0 | 108.2 | 107.2 | 103.1 | 101.7 | top |  |
| 21 | Bloodmail Legguards (14612) | 91.2 |  |  | 11.4 | 102.6 | 101.8 | 102.5 | 100.3 | 99.3 | 104.9 | 98.8 | top |  |
| 22 | Dusksong Dungarees (278294) | 93.6 |  |  |  | 93.6 | 93.2 | 93.4 | 88.8 | 90.2 | 104.1 | 91.8 | top |  |
| 23 | Miststalker Leggings (278414) | 100.1 |  |  |  | 100.1 | 98.5 | 100.2 | 102.2 | 101.7 | 98.6 | 98.4 | top |  |
| 24 | Spiritcaller Kilt (280960) | 93.1 |  |  | 8.7 | 101.9 | 100.6 | 102.0 | 99.3 | 96.7 | 96.3 | 95.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Leggings of Destruction (18524) | 98.7 |  |  |  | 98.7 | 98.5 | 98.5 | 95.5 | 95.0 | 101.2 | 93.8 | guide |  |
| 26 | Defias Enforcer's Legguards (276746) | 69.9 |  |  |  | 69.9 | 101.2 | 69.0 | 66.5 | 66.5 | 77.9 | 69.4 | unvalued: set not in the sim |  |
| 29 | Spiritcaller Pants (280947) | 95.3 |  |  | 2.6 | 98.0 | 97.9 | 97.8 | 96.6 | 95.2 | 92.5 | 91.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Magister's Leggings (16687) | 62.6 |  |  | 6.7 | 69.2 | 97.8 | 68.4 | 69.9 | 70.0 | 67.3 | 66.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Legplates of The Five Thunders (227020) | 90.2 |  |  | 7.4 | 97.6 | 96.4 | 97.6 | 96.7 | 94.6 | 93.1 | 92.1 | set partner |  |
| 32 | Spiritcaller Kilt (276538) | 87.6 |  |  | 8.7 | 96.3 | 95.1 | 96.4 | 93.9 | 91.5 | 91.0 | 89.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Spiritcaller Pants (273936) | 90.4 |  |  | 2.6 | 93.0 | 93.0 | 92.9 | 91.8 | 90.5 | 87.8 | 86.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Shadowcraft Pants (16709) | 67.8 |  |  | 6.5 | 74.3 | 74.2 | 74.1 | 69.4 | 70.7 | 85.1 | 73.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Tristam Legguards (12964) | 76.6 |  |  |  | 76.6 | 74.8 | 75.8 | 73.3 | 72.7 | 85.0 | 75.2 | guide |  |
| 43 | Savage Gladiator Leggings (11728) | 79.4 |  |  |  | 79.4 | 78.7 | 79.4 | 74.6 | 74.1 | 84.8 | 76.0 | unvalued: set not in the sim |  |
| 56 | Wildheart Kilt (16719) | 64.0 |  |  | 12.3 | 76.3 | 75.8 | 76.2 | 76.0 | 75.5 | 73.8 | 73.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Kilt of Elements (16668) | 66.9 |  |  | 7.0 | 73.9 | 73.3 | 73.9 | 72.6 | 71.1 | 70.4 | 69.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Stormshroud Pants (15057) | 62.7 |  |  | 3.4 | 66.1 | 65.3 | 65.5 | 66.7 | 68.1 | 73.8 | 67.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Leggings of The Five Thunders (227012) | 66.0 |  |  | 7.4 | 73.4 | 73.4 | 73.3 | 71.3 | 69.6 | 68.7 | 67.6 | set partner |  |
| 124 | Dreadmist Leggings (16699) | 51.3 |  |  | 6.7 | 58.0 | 58.0 | 57.9 | 57.3 | 57.3 | 55.7 | 54.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Devout Skirt (16694) | 46.6 |  |  | 6.7 | 53.3 | 53.5 | 53.2 | 53.1 | 53.2 | 51.4 | 50.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (38 of 1675 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 81.4 |  |  |  | 81.4 | 138.5 | 79.8 | 81.5 | 81.0 | 77.8 | 76.6 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 106.0 |  |  |  | 106.0 | 137.4 | 105.0 | 103.2 | 103.0 | 113.3 | 103.3 | top, current | yes |
| 3 | Bloodmail Boots (14616) | 80.2 |  |  | 11.4 | 91.6 | 122.7 | 90.7 | 90.8 | 90.0 | 92.9 | 88.8 | top |  |
| 4 | Ashleaf Treads (278409) | 79.4 |  |  |  | 79.4 | 113.4 | 78.0 | 73.8 | 77.5 | 84.0 | 75.9 | top |  |
| 5 | Windreaver Greaves (13967) | 74.4 |  |  |  | 74.4 | 105.7 | 73.5 | 72.3 | 72.4 | 83.1 | 74.3 | top |  |
| 6 | Pulsewalker Boots (278919) | 92.8 |  |  |  | 92.8 | 92.4 | 92.6 | 87.9 | 88.5 | 101.6 | 90.3 | top |  |
| 7 | Greaves of Withering Despair (22240) | 63.9 |  |  |  | 63.9 | 95.0 | 63.1 | 63.4 | 62.1 | 60.8 | 60.1 | top |  |
| 8 | Stillwater Striders (278930) | 84.6 |  |  |  | 84.6 | 84.2 | 84.4 | 80.6 | 82.1 | 94.8 | 83.6 | top |  |
| 9 | Spiritcaller Treads (280953) | 80.0 |  |  | 11.7 | 91.7 | 90.4 | 91.8 | 90.5 | 88.7 | 87.8 | 86.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Kayser's Boots of Precision (22231) | 60.2 |  |  |  | 60.2 | 91.6 | 59.3 | 61.5 | 61.2 | 58.5 | 57.9 | top |  |
| 11 | Spiritcaller Treads (273935) | 73.3 |  |  | 11.7 | 85.0 | 83.8 | 85.0 | 83.8 | 82.1 | 81.3 | 80.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Foreststalker Treads (278480) | 77.0 |  |  |  | 77.0 | 76.8 | 76.9 | 73.3 | 74.3 | 83.5 | 74.7 | top |  |
| 13 | Phasewalkers (278301) | 81.3 |  |  |  | 81.3 | 78.8 | 81.5 | 80.7 | 78.7 | 78.9 | 78.8 | top |  |
| 14 | Spiritcaller Boots (280959) | 71.8 |  |  | 8.7 | 80.5 | 79.3 | 80.7 | 78.1 | 76.0 | 76.2 | 75.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Beaststalker's Boots (16675) | 62.9 |  |  | 9.2 | 72.1 | 71.8 | 72.0 | 67.9 | 67.9 | 80.4 | 70.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Treads of The Five Thunders (227023) | 70.9 |  |  | 7.4 | 78.2 | 77.4 | 78.2 | 77.3 | 76.0 | 74.8 | 73.9 | top |  |
| 17 | Drudge Boots (21532) | 72.0 |  |  |  | 72.0 | 71.2 | 72.0 | 68.3 | 68.4 | 78.1 | 70.0 | top |  |
| 18 | Ash Covered Boots (18716) | 60.8 |  |  |  | 60.8 | 59.9 | 60.0 | 55.3 | 58.3 | 77.8 | 62.8 | top |  |
| 19 | Defiler's Chain Greaves (20154) | 65.5 |  |  | 7.1 | 72.6 | 72.5 | 72.5 | 68.8 | 68.2 | 76.8 | 69.3 | top, guide |  |
| 20 | Defiler's Mail Greaves (20199) | 65.5 |  |  | 7.1 | 72.6 | 72.5 | 72.5 | 68.8 | 68.2 | 76.8 | 69.3 | top |  |
| 21 | Slippers of The Five Thunders (227007) | 68.9 |  |  | 7.4 | 76.3 | 75.6 | 76.3 | 74.8 | 73.4 | 72.6 | 71.7 | top |  |
| 22 | Timmy's Galoshes (13402) | 68.9 |  |  |  | 68.9 | 68.7 | 68.8 | 65.6 | 65.3 | 75.3 | 66.8 | top, guide |  |
| 23 | Spiritcaller Boots (276541) | 65.7 |  |  | 8.7 | 74.4 | 73.3 | 74.6 | 72.3 | 70.3 | 70.5 | 69.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Shadowcraft Boots (16711) | 57.7 |  |  | 6.5 | 64.2 | 73.3 | 63.8 | 60.7 | 61.5 | 73.6 | 64.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Swiftdart Battleboots (13284) | 66.7 |  |  |  | 66.7 | 66.5 | 66.5 | 63.5 | 63.2 | 72.6 | 64.6 | guide |  |
| 36 | Savage Gladiator Greaves (11731) | 61.8 |  |  |  | 61.8 | 61.3 | 61.8 | 58.2 | 57.8 | 66.8 | 59.6 | guide: set not in the sim |  |
| 39 | Defiler's Leather Boots (20186) | 54.1 |  |  | 7.1 | 61.2 | 60.7 | 61.1 | 57.7 | 57.4 | 64.4 | 58.3 | set partner |  |
| 41 | Spiritcaller Greaves (280945) | 60.7 |  |  | 2.6 | 63.3 | 63.1 | 63.3 | 61.2 | 59.6 | 59.0 | 58.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Defiler's Lizardhide Boots (20167) | 57.8 |  |  | 2.1 | 59.9 | 59.5 | 59.8 | 57.6 | 57.1 | 60.9 | 56.5 | set partner |  |
| 49 | Greaves of The Five Thunders (227015) | 52.8 |  |  | 7.4 | 60.2 | 60.5 | 60.0 | 58.8 | 57.9 | 56.7 | 55.8 | set partner |  |
| 55 | Spiritcaller Greaves (273939) | 55.4 |  |  | 2.6 | 58.0 | 57.8 | 58.0 | 56.2 | 54.7 | 54.1 | 53.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 59 | Boots of Elements (16670) | 46.1 |  |  | 7.0 | 53.2 | 52.7 | 53.1 | 50.6 | 50.2 | 55.9 | 51.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Boots (16715) | 33.9 |  |  | 12.3 | 46.2 | 46.5 | 46.1 | 45.4 | 45.1 | 44.1 | 43.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Boots (16682) | 39.4 |  |  | 6.7 | 46.1 | 46.1 | 46.0 | 46.4 | 46.4 | 44.9 | 44.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Dreadmist Sandals (16704) | 37.6 |  |  | 6.7 | 44.3 | 44.1 | 44.2 | 42.8 | 42.5 | 41.9 | 41.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Devout Sandals (16691) | 31.3 |  |  | 6.7 | 38.0 | 38.2 | 37.9 | 37.7 | 37.8 | 36.6 | 36.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Defias Enforcer's Prowlers (287021) | 35.0 |  |  |  | 35.0 | 34.4 | 35.0 | 33.4 | 32.8 | 32.3 | 31.4 | unvalued: set not in the sim |  |
| 158 | Stormcloth Boots (10039) | 31.6 |  |  |  | 31.6 | 30.7 | 31.8 | 29.9 | 29.5 | 30.1 | 29.6 | unvalued: set not in the sim |  |

## finger (34 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 63.3 |  |  |  | 63.3 | 110.4 | 62.0 | 62.0 | 63.1 | 69.0 | 62.8 | top |  |
| 2 | Don Julio's Band (19325) | 55.6 |  |  |  | 55.6 | 86.8 | 54.7 | 56.8 | 57.5 | 54.6 | 54.1 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 49.3 |  |  |  | 49.3 | 86.5 | 48.4 | 48.6 | 48.6 | 47.6 | 46.9 | top |  |
| 4 | Cutthroat's Signet (272408) | 51.3 |  |  |  | 51.3 | 82.6 | 50.4 | 50.0 | 51.1 | 58.1 | 51.7 | top, guide |  |
| 5 | Warden's Signet of Ferocity (275981) | 50.1 |  |  |  | 50.1 | 80.9 | 49.3 | 50.5 | 50.6 | 48.6 | 47.9 | top |  |
| 6 | Band of the Better Half (284716) | 75.4 |  |  |  | 75.4 | 71.8 | 76.5 | 74.4 | 80.4 | 75.0 | 74.6 | top, current: set not in the sim | yes |
| 7 | Ring of Violet Diamonds (278921) | 75.6 |  |  |  | 75.6 | 71.5 | 76.6 | 75.3 | 80.3 | 76.1 | 76.2 | top, current | yes |
| 8 | Channeler's Ring (272406) | 47.0 |  |  |  | 47.0 | 78.2 | 46.2 | 49.3 | 49.4 | 47.1 | 47.0 | top |  |
| 9 | Watcher's Signet of Ferocity (275976) | 47.0 |  |  |  | 47.0 | 77.9 | 46.2 | 47.4 | 47.5 | 45.6 | 45.0 | top |  |
| 10 | Warden's Signet of Vigilance (275984) | 65.9 |  |  |  | 65.9 | 63.6 | 66.3 | 58.4 | 68.4 | 73.5 | 64.6 | top, guide |  |
| 11 | Tracker's Signet of Ferocity (275972) | 41.9 |  |  |  | 41.9 | 73.0 | 41.1 | 42.4 | 42.5 | 40.7 | 40.2 | top |  |
| 12 | Watcher's Signet of Vigilance (275980) | 64.2 |  |  |  | 64.2 | 61.9 | 64.6 | 56.9 | 67.0 | 72.0 | 63.2 | top, guide |  |
| 13 | Initiate's Signet of Ferocity (275968) | 38.9 |  |  |  | 38.9 | 70.0 | 38.0 | 39.3 | 39.4 | 37.8 | 37.3 | top |  |
| 14 | Tarnished Elven Ring (18500) | 37.3 |  |  |  | 37.3 | 68.7 | 36.4 | 37.2 | 38.1 | 42.8 | 38.5 | top |  |
| 15 | Rune Band of Wizardry (22339) | 37.7 |  |  |  | 37.7 | 68.6 | 37.0 | 37.7 | 37.7 | 37.0 | 36.6 | top |  |
| 16 | Nighthunt Signet (278547) | 64.0 |  |  |  | 64.0 | 62.7 | 64.0 | 63.6 | 64.3 | 68.2 | 64.0 | top |  |
| 17 | Tracker's Signet of Vigilance (275975) | 60.9 |  |  |  | 60.9 | 58.5 | 61.3 | 54.4 | 63.8 | 67.7 | 60.0 | top, guide |  |
| 18 | Venomvessel Ring (280015) | 32.0 |  |  |  | 32.0 | 66.8 | 31.0 | 31.9 | 32.2 | 30.8 | 30.3 | top |  |
| 19 | Blackstone Ring (17713) | 35.5 |  |  |  | 35.5 | 66.6 | 34.7 | 36.3 | 36.5 | 34.8 | 34.5 | top |  |
| 20 | Ring of Demonic Guile (18314) | 34.6 |  |  |  | 34.6 | 66.4 | 33.6 | 36.7 | 37.3 | 34.6 | 34.6 | top |  |
| 21 | Initiate's Signet of Vigilance (275971) | 55.9 |  |  |  | 55.9 | 53.5 | 56.4 | 50.4 | 59.2 | 62.0 | 55.4 | top |  |
| 22 | Loop of Lingering Echoes (278433) | 51.3 |  |  |  | 51.3 | 50.5 | 51.2 | 53.9 | 54.8 | 51.4 | 51.3 | top |  |
| 23 | Dragonslayer's Signet (18403) | 53.8 |  |  |  | 53.8 | 53.5 | 53.8 | 54.0 | 54.4 | 52.0 | 51.6 | top |  |
| 24 | Drakeclaw Band of Eluding (10795, suffix 1769) | 35.9 |  |  |  | 35.9 | 35.2 | 35.1 | 32.4 | 36.6 | 53.9 | 40.8 | top |  |
| 25 | Ring of Feral Hunger (279512) | 52.2 |  |  |  | 52.2 | 51.1 | 52.3 | 52.6 | 52.6 | 51.3 | 50.8 | top |  |
| 26 | Ring of Root and Star (278506) | 45.3 |  |  |  | 45.3 | 44.7 | 45.0 | 41.3 | 44.4 | 52.5 | 44.9 | top |  |
| 28 | Nordrassil's Ward (279518) | 42.4 |  |  |  | 42.4 | 42.1 | 41.9 | 35.8 | 40.5 | 49.3 | 40.5 | top |  |
| 29 | Ring of Last Light (278311) | 46.8 |  |  |  | 46.8 | 46.1 | 46.8 | 47.5 | 48.3 | 46.2 | 45.8 | top |  |
| 30 | Warden's Signet of Brilliance (275982) | 46.8 |  |  |  | 46.8 | 45.9 | 46.9 | 46.2 | 46.7 | 45.5 | 45.0 | top |  |
| 31 | Legionnaire's Band (19510) | 41.3 |  |  |  | 41.3 | 40.6 | 41.2 | 40.0 | 40.9 | 46.8 | 41.8 | top |  |
| 34 | Signet of the Soulless Rider (284102) | 28.2 |  |  |  | 28.2 | 43.6 | 27.8 | 29.5 | 30.0 | 28.6 | 28.8 | unvalued: set not in the sim |  |
| 35 | Watcher's Signet of Brilliance (275977) | 43.1 |  |  |  | 43.1 | 42.4 | 43.2 | 42.8 | 43.3 | 42.1 | 41.6 | top |  |
| 36 | Myrmidon's Signet (2246) | 40.4 |  |  |  | 40.4 | 39.8 | 40.4 | 38.6 | 39.1 | 42.7 | 39.0 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 123.5 |  |  | 123.5 | 123.5 | 123.5 | 123.5 | 123.5 | 123.5 | 123.5 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 41.4 | 25.1 |  |  | 66.5 | 63.9 | 67.5 | 65.5 | 71.0 | 66.7 | 66.6 | top, current | yes |
| 3 | Prism of Duality (278304) | 23.0 |  |  |  | 23.0 | 60.9 | 22.0 | 24.1 | 24.3 | 23.0 | 23.0 | top |  |
| 4 | Onyxia Blood Talisman (18406) | 42.2 |  |  |  | 42.2 | 41.9 | 41.3 | 35.5 | 40.5 | 57.9 | 44.6 | top |  |
| 5 | Smolderweb's Eye (13213) | 19.2 |  |  |  | 19.2 | 50.7 | 18.3 | 20.2 | 20.2 | 19.2 | 19.2 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 29.7 |  |  |  | 29.7 | 28.4 | 28.7 | 29.0 | 30.9 | 47.5 | 36.1 | top, guide: unmodelled use |  |
| 7 | Heart of Wyrmthalak (22321) | 5.6 | 41.5 |  |  | 47.1 | 47.1 | 47.1 | 45.9 | 45.3 | 45.7 | 45.9 | top |  |
| 8 | Rune of the Guard Captain (19120) | 21.3 |  |  |  | 21.3 | 43.1 | 20.7 | 22.3 | 22.5 | 21.3 | 21.3 | top |  |
| 9 | Eye of the Beast (13968) | 20.1 | 15.7 |  |  | 35.9 | 35.8 | 35.8 | 36.7 | 37.4 | 35.9 | 35.9 | top |  |
| 10 | Defender's Grip Stabilizer (272440) | 21.4 |  |  |  | 21.4 | 21.5 | 20.5 | 13.6 | 22.1 | 36.6 | 23.7 | top, guide |  |
| 11 | Seed of Eternity (278208) | 24.8 |  |  |  | 24.8 | 24.9 | 24.2 | 17.9 | 24.3 | 35.5 | 25.1 | top |  |
| 12 | Darkmoon Card: Maelstrom (19289) | 0.0 | 35.3 |  |  | 35.3 | 35.3 | 35.3 | 35.3 | 35.3 | 35.3 | 35.3 | top |  |
| 13 | Hand of Justice (11815) | 6.7 | 24.3 |  |  | 31.0 | 30.8 | 31.0 | 31.3 | 31.4 | 31.0 | 31.0 | top |  |
| 14 | Second Wind (11819) | 4.9 | 24.9 |  |  | 29.8 | 29.5 | 29.8 | 29.7 | 29.7 | 29.8 | 29.8 | top |  |
| 15 | Cannonball Runner (13382) | 9.6 |  |  |  | 9.6 | 25.4 | 9.2 | 10.1 | 10.1 | 9.6 | 9.6 | top, unvalued: unmodelled use |  |
| 16 | Smotts' Compass (4130) | 14.9 |  |  |  | 14.9 | 14.2 | 14.3 | 14.5 | 15.4 | 23.8 | 18.1 | top |  |
| 17 | Mark of Tyranny (13966) | 14.9 |  |  |  | 14.9 | 14.2 | 14.3 | 14.5 | 15.4 | 23.8 | 18.1 | top, guide |  |
| 18 | Frostwolf Insignia Rank 3 (17906) | 14.9 |  |  |  | 14.9 | 14.2 | 14.3 | 14.5 | 15.4 | 23.8 | 18.1 | top, unvalued: unmodelled use |  |
| 19 | Frostwolf Insignia Rank 4 (17907) | 14.9 |  |  |  | 14.9 | 14.2 | 14.3 | 14.5 | 15.4 | 23.8 | 18.1 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 5 (17908) | 14.9 |  |  |  | 14.9 | 14.2 | 14.3 | 14.5 | 15.4 | 23.8 | 18.1 | top, unvalued: unmodelled use |  |
| 21 | Arena Grand Master (19024) | 14.9 |  |  |  | 14.9 | 14.2 | 14.3 | 14.5 | 15.4 | 23.8 | 18.1 | top, unvalued: unmodelled use |  |
| 22 | Scalding Flamehoof (280074) | 21.7 |  |  |  | 21.7 | 21.5 | 21.6 | 21.5 | 21.9 | 23.5 | 21.7 | top |  |
| 23 | The Lion Horn of Stormwind (14557) | 13.1 |  |  |  | 13.1 | 13.2 | 12.6 | 8.4 | 13.6 | 22.5 | 14.6 | top |  |
| 24 | Bolt's Charged Eyeball (280032) | 0.0 | 21.0 |  |  | 21.0 | 21.0 | 21.0 | 21.0 | 21.0 | 21.0 | 21.0 | top |  |
| 25 | Behemoth Bones (280065) | 19.1 |  |  |  | 19.1 | 18.4 | 19.1 | 20.0 | 20.2 | 19.1 | 19.1 | top |  |
| 26 | Blackhand's Breadth (13965) | 20.1 | -2.0 |  |  | 18.1 | 18.0 | 18.0 | 19.0 | 19.6 | 18.1 | 18.1 | top |  |
| 27 | Jewel of the Guard Captain (270225) | 17.9 |  |  |  | 17.9 | 17.4 | 17.9 | 18.2 | 18.5 | 17.9 | 17.9 | top |  |
| 28 | Counterattack Lodestone (18537) | 16.9 |  |  |  | 16.9 | 16.3 | 16.9 | 17.6 | 17.8 | 16.9 | 16.9 | top |  |
| 29 | The Hanging Thread (278939) | 16.9 |  |  |  | 16.9 | 16.3 | 16.9 | 17.6 | 17.8 | 16.9 | 16.9 | top |  |
| 30 | Royal Seal of Eldre'Thalas (18471) | 17.5 |  |  |  | 17.5 | 16.7 | 17.6 | 17.4 | 17.2 | 17.5 | 17.7 | top |  |
| 37 | Vigilance Charm (18370) | 12.2 |  |  |  | 12.2 | 11.7 | 12.2 | 12.8 | 12.9 | 12.4 | 12.5 | guide |  |
| 44 | Defiler's Talisman (20072) | 10.1 |  |  |  | 10.1 | 10.1 | 10.1 | 8.9 | 8.8 | 8.8 | 8.2 | unvalued: unmodelled use |  |
| 47 | Defiler's Talisman (21115) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | 7.4 | 7.3 | 7.3 | 6.9 | unvalued: unmodelled use |  |
| 48 | Infernal Lasso (219345) | 7.8 |  |  |  | 7.8 | 7.4 | 7.8 | 7.7 | 7.6 | 7.8 | 7.8 | unvalued: unmodelled use |  |
| 49 | Hyper-Radiant Flame Reflector (18638) | 7.8 |  |  |  | 7.8 | 7.8 | 7.8 | 6.1 | 5.2 | 5.8 | 6.1 | unvalued: unmodelled use |  |
| 58 | Ankh of Life (1713) | 2.1 |  |  |  | 2.1 | 2.4 | 2.1 | 2.1 | 2.5 | 2.2 | 2.1 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 69 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 747.2 |  |  | 747.2 | 747.2 | 747.2 | 747.2 | 747.2 | 747.2 | 747.2 | top, current | yes |
| 2 | Ironfoe (11684) | 0.0 | 138.8 | 194.6 |  | 333.4 | 333.4 | 333.4 | 333.4 | 333.4 | 333.4 | 333.4 | top, guide |  |
| 3 | Deathbringer (17068) | 0.0 | 21.8 | 274.7 |  | 296.5 | 296.5 | 296.5 | 296.5 | 296.5 | 296.5 | 296.5 | top |  |
| 4 | Greenhammer (279261) | 43.8 |  | 215.5 |  | 259.3 | 290.8 | 258.4 | 258.2 | 258.8 | 262.4 | 258.4 | top, guide |  |
| 5 | Deepscar Knucklebreaker (278555) | 31.1 |  | 250.2 |  | 281.4 | 281.0 | 281.4 | 280.9 | 281.3 | 280.0 | 279.4 | top |  |
| 6 | Dreadmire Hatchet (278227) | 24.3 |  | 251.8 |  | 276.1 | 275.7 | 276.2 | 275.5 | 275.5 | 275.0 | 274.5 | top |  |
| 7 | Eskhandar's Right Claw (18203) | 0.0 | 79.8 | 182.6 | 6.5 | 268.9 | 268.9 | 268.9 | 268.9 | 268.9 | 268.9 | 268.9 | top |  |
| 8 | Axe of the Deep Woods (811) | 0.0 | 38.8 | 205.7 |  | 244.5 | 244.5 | 244.5 | 244.5 | 244.5 | 244.5 | 244.5 | top |  |
| 9 | Bagh Nakh (250618) | 27.8 |  | 203.2 |  | 231.0 | 230.8 | 230.9 | 229.1 | 230.1 | 237.6 | 231.7 | top |  |
| 10 | Darkspear Skirmisher's Bludgeon (272091) | 17.1 |  | 219.6 |  | 236.8 | 236.5 | 236.8 | 235.7 | 235.7 | 235.4 | 234.7 | top |  |
| 11 | Mass of McGowan (13006) | 20.6 |  | 215.2 |  | 235.8 | 235.4 | 235.8 | 235.4 | 235.4 | 235.0 | 234.6 | top |  |
| 12 | Frostbite (19103) | 18.3 |  | 214.5 |  | 232.7 | 232.1 | 232.7 | 233.6 | 233.8 | 233.1 | 233.3 | top |  |
| 13 | Stormwraith's Talon (278220) | 33.6 |  | 196.0 |  | 229.6 | 229.5 | 229.5 | 227.9 | 228.6 | 231.3 | 228.0 | top |  |
| 14 | Lightcrest Hammer (276419) | 0.0 | 60.9 | 162.6 |  | 223.5 | 223.5 | 223.5 | 223.5 | 223.5 | 223.5 | 223.5 | top |  |
| 15 | Bandalar's Grasp (278209) | 102.5 |  | 116.9 |  | 219.4 | 215.1 | 220.0 | 216.8 | 216.6 | 218.2 | 217.7 | top |  |
| 16 | Demon's Claw of Magic (15240, suffix 990634) | 71.8 |  | 145.4 |  | 217.2 | 214.6 | 217.6 | 217.6 | 217.4 | 217.2 | 217.2 | top |  |
| 16 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 72.8 |  | 145.4 |  | 218.2 | 215.6 | 218.6 | 217.6 | 217.4 | 217.5 | 217.2 | top |  |
| 17 | Bloody Claws of Attack (280068) | 14.6 |  | 200.0 |  | 214.6 | 214.4 | 214.6 | 215.2 | 215.6 | 214.6 | 214.6 | top |  |
| 18 | Ripsaw (9478) | 5.6 | 66.4 | 140.9 |  | 213.0 | 212.8 | 213.0 | 213.2 | 213.3 | 213.0 | 213.0 | top |  |
| 19 | Beastbreaker (278222) | 16.0 |  | 196.7 |  | 212.7 | 212.3 | 212.7 | 212.4 | 212.5 | 211.9 | 211.6 | top |  |
| 20 | The Tangleclaw (278668) | 119.9 |  | 91.0 |  | 210.9 | 205.8 | 211.6 | 209.1 | 208.6 | 210.0 | 209.6 | top |  |
| 21 | Cold Forged Hammer (20648) | 17.8 |  | 192.0 |  | 209.8 | 210.0 | 209.6 | 210.3 | 210.6 | 209.3 | 209.0 | top |  |
| 29 | Demonfork (12621) | 0.0 |  | 199.2 |  | 199.2 | 199.2 | 199.2 | 199.2 | 199.2 | 199.2 | 199.2 | unvalued: unmodelled chance on hit |  |
| 54 | Hand of Edward the Odd (2243) | 107.1 | 2.0 | 61.5 |  | 170.6 | 166.6 | 171.1 | 170.5 | 170.5 | 170.6 | 170.6 | guide |  |
| 63 | Serenity (12781) | 0.0 |  | 161.6 |  | 161.6 | 161.6 | 161.6 | 161.6 | 161.6 | 161.6 | 161.6 | unvalued: unmodelled chance on hit |  |
| 64 | Masterwork Stormhammer (12794) | 0.0 | 17.5 | 141.5 |  | 158.9 | 158.9 | 158.9 | 158.9 | 158.9 | 158.9 | 158.9 | guide |  |
| 79 | Hurd Smasher (13198) | 0.0 |  | 136.7 |  | 136.7 | 136.7 | 136.7 | 136.7 | 136.7 | 136.7 | 136.7 | unvalued: unmodelled chance on hit |  |
| 98 | Fist of the Damned (10804) | 3.3 |  | 112.6 |  | 115.9 | 115.9 | 115.7 | 114.7 | 116.0 | 118.2 | 116.2 | unvalued: unmodelled chance on hit |  |
| 101 | Fist of Stone (17733) | 10.1 |  | 106.4 |  | 116.6 | 116.7 | 116.5 | 115.4 | 115.5 | 115.4 | 114.9 | unvalued: unmodelled chance on hit |  |
| 107 | Fist of Stone (17943) | 2.2 |  | 106.7 |  | 108.9 | 108.9 | 108.9 | 108.7 | 108.4 | 108.6 | 108.5 | unvalued: unmodelled chance on hit |  |
| 137 | Keris of Zul'Serak (12582) | 0.0 | 9.4 | 31.2 |  | 40.7 | 40.7 | 40.7 | 40.7 | 40.7 | 40.7 | 40.7 | guide |  |
| 155 | Enchanted Azsharite Felbane Dagger (10697) | 10.1 |  | -2.2 |  | 7.9 | 7.5 | 7.9 | 8.4 | 8.5 | 7.9 | 7.9 | unvalued: unmodelled use |  |
| 160 | Julie's Dagger (6660) | 0.0 |  | 3.2 |  | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | unvalued: unmodelled chance on hit |  |

## offhand (46 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 190.4 |  |  |  | 190.4 | 205.4 | 190.1 | 178.5 | 162.1 | 191.1 | 190.5 | top, top shield, current | yes |
| 2 | Observer's Shield (18485) | 159.7 |  |  |  | 159.7 | 191.4 | 158.8 | 151.4 | 137.8 | 161.3 | 161.1 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 173.8 |  |  |  | 173.8 | 173.2 | 172.9 | 156.6 | 145.0 | 190.4 | 178.2 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 177.9 |  |  |  | 177.9 | 177.5 | 177.9 | 165.2 | 149.4 | 178.4 | 177.7 | top, top shield, guide |  |
| 5 | Bulwark of Lost Seasons (278216) | 156.2 |  |  |  | 156.2 | 156.3 | 155.5 | 137.2 | 128.8 | 172.5 | 160.6 | top, top shield |  |
| 6 | Crest of Supremacy (10835) | 148.6 |  |  |  | 148.6 | 148.3 | 148.2 | 136.2 | 127.2 | 159.2 | 151.5 | top, top shield |  |
| 7 | Draconian Deflector (12602) | 144.9 |  |  |  | 144.9 | 145.0 | 144.3 | 127.3 | 119.2 | 157.8 | 147.9 | top, top shield |  |
| 8 | The Immovable Object (19321) | 139.2 |  |  |  | 139.2 | 139.2 | 139.2 | 128.3 | 112.7 | 154.0 | 154.9 | top, top shield |  |
| 9 | Masterwork Shield of the Falcon (10271, suffix 446) | 144.3 |  |  |  | 144.3 | 144.2 | 144.2 | 135.0 | 122.8 | 153.6 | 149.2 | top |  |
| 10 | Hyperion Shield of the Falcon (10367, suffix 446) | 144.3 |  |  |  | 144.3 | 144.2 | 144.2 | 135.0 | 122.8 | 153.6 | 149.2 | top, top shield |  |
| 11 | Exalted Shield of the Falcon (14982, suffix 446) | 144.3 |  |  |  | 144.3 | 144.2 | 144.2 | 135.0 | 122.8 | 153.6 | 149.2 | top, top shield |  |
| 12 | Raptorscale Bulwark (280014) | 144.7 |  |  |  | 144.7 | 143.9 | 144.5 | 135.5 | 121.9 | 153.2 | 150.2 | top, top shield |  |
| 13 | Triumphant Shield of the Falcon (15687, suffix 444) | 142.9 |  |  |  | 142.9 | 142.8 | 142.8 | 133.5 | 121.4 | 152.3 | 147.8 | top |  |
| 13 | Triumphant Shield of the Tiger (15687, suffix 699) | 142.6 |  |  |  | 142.6 | 142.0 | 142.6 | 132.9 | 120.8 | 152.3 | 147.9 | top |  |
| 14 | Mercurial Guard of the Falcon (10158, suffix 446) | 142.6 |  |  |  | 142.6 | 142.6 | 142.5 | 133.5 | 121.5 | 151.7 | 147.2 | top |  |
| 15 | Rhombeard Protector (13205) | 147.6 |  |  |  | 147.6 | 147.3 | 147.6 | 138.9 | 125.3 | 149.9 | 150.0 | top, top shield |  |
| 16 | Blackskull Shield (1169) | 146.5 |  |  |  | 146.5 | 144.1 | 147.4 | 135.8 | 128.3 | 145.6 | 145.2 | top, top shield |  |
| 17 | Intricately Runed Shield (18696) | 130.5 |  |  |  | 130.5 | 130.3 | 130.6 | 120.9 | 106.5 | 145.3 | 146.4 | top |  |
| 18 | Skullflame Shield (1168) | 129.1 | 16.2 |  |  | 145.3 | 145.3 | 145.3 | 133.5 | 118.2 | 146.1 | 146.3 | top, top shield, guide |  |
| 19 | Rattlecage Buckler (14528) | 144.5 |  |  |  | 144.5 | 144.3 | 144.5 | 134.8 | 120.8 | 146.3 | 146.1 | top, top shield |  |
| 20 | Demon Guard of the Falcon (10366, suffix 443) | 137.9 |  |  |  | 137.9 | 137.8 | 137.8 | 128.8 | 117.0 | 146.1 | 142.0 | top |  |
| 21 | Dreadguard's Protector (18756) | 143.5 |  |  |  | 143.5 | 142.7 | 143.5 | 133.9 | 120.0 | 145.9 | 146.1 | top |  |
| 22 | Barrier Shield (18499) | 115.1 |  |  |  | 115.1 | 115.2 | 115.1 | 108.2 | 94.8 | 145.8 | 135.1 | top |  |
| 26 | Draconian Aegis of the Legion (22336) | 142.5 |  |  |  | 142.5 | 141.7 | 142.7 | 131.3 | 117.0 | 144.6 | 144.5 | top |  |
| 27 | Sacred Protector (16998) | 143.6 |  |  |  | 143.6 | 143.7 | 143.6 | 133.0 | 119.0 | 144.6 | 144.0 | top |  |
| 91 | Scepter of Interminable Focus (22329) | 42.1 |  |  |  | 42.1 | 58.0 | 41.5 | 44.3 | 45.3 | 42.2 | 42.1 | top held |  |
| 92 | Skull of Burning Shadows (13524) | 23.5 |  |  |  | 23.5 | 55.0 | 22.7 | 23.5 | 23.1 | 22.4 | 22.6 | top held |  |
| 94 | Cloud Stone (17737) | 26.3 |  |  |  | 26.3 | 51.5 | 25.6 | 27.9 | 28.0 | 26.3 | 26.3 | top held |  |
| 95 | Ancient Cornerstone Grimoire (17067) | 46.5 |  |  |  | 46.5 | 45.8 | 46.6 | 46.9 | 47.0 | 45.7 | 45.3 | top held, unvalued: unmodelled use |  |
| 96 | Tome of Knowledge (13385) | 41.9 |  |  |  | 41.9 | 41.5 | 41.8 | 41.6 | 42.2 | 45.6 | 41.9 | top held |  |
| 97 | Despair's End (278405) | 40.2 |  |  |  | 40.2 | 39.8 | 40.2 | 40.0 | 39.9 | 38.7 | 38.0 | top held |  |
| 98 | High Councillor's Scepter of the Falcon (15941, suffix 444) | 33.6 |  |  |  | 33.6 | 33.5 | 33.5 | 33.5 | 34.4 | 39.6 | 34.9 | top held |  |
| 98 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 33.3 |  |  |  | 33.3 | 32.7 | 33.3 | 32.9 | 33.8 | 39.7 | 35.0 | top held |  |
| 99 | Master's Rod of the Falcon (15942, suffix 444) | 33.6 |  |  |  | 33.6 | 33.5 | 33.5 | 33.5 | 34.4 | 39.6 | 34.9 | top held |  |
| 99 | Master's Rod of the Tiger (15942, suffix 699) | 33.3 |  |  |  | 33.3 | 32.7 | 33.3 | 32.9 | 33.8 | 39.7 | 35.0 | top held |  |
| 100 | Eternal Rod of the Falcon (15989, suffix 444) | 33.6 |  |  |  | 33.6 | 33.5 | 33.5 | 33.5 | 34.4 | 39.6 | 34.9 | top held |  |
| 100 | Eternal Rod of the Tiger (15989, suffix 699) | 33.3 |  |  |  | 33.3 | 32.7 | 33.3 | 32.9 | 33.8 | 39.7 | 35.0 | top held |  |
| 101 | Obsidian Bauble (18316) | 36.9 |  |  |  | 36.9 | 36.3 | 37.0 | 38.1 | 38.4 | 37.0 | 37.0 | top held |  |
| 102 | Elegant Scepter of the Falcon (15940, suffix 443) | 31.8 |  |  |  | 31.8 | 31.7 | 31.7 | 31.8 | 32.6 | 37.3 | 33.0 | top held |  |
| 103 | Astral Orb of the Falcon (15987, suffix 443) | 31.8 |  |  |  | 31.8 | 31.7 | 31.7 | 31.8 | 32.6 | 37.3 | 33.0 | top held |  |
| 104 | Resplendent Orb of the Falcon (15988, suffix 443) | 31.8 |  |  |  | 31.8 | 31.7 | 31.7 | 31.8 | 32.6 | 37.3 | 33.0 | top held |  |
| 109 | Tome of the Lost (22253) | 33.8 |  |  |  | 33.8 | 33.0 | 33.9 | 33.4 | 33.3 | 32.9 | 32.6 | top held |  |
| 110 | Spellbound Tome (18695) | 32.9 |  |  |  | 32.9 | 32.5 | 32.9 | 33.9 | 33.9 | 32.4 | 32.2 | top held |  |
| 117 | Book of the Dead (13353) | 29.0 |  |  |  | 29.0 | 29.3 | 28.9 | 29.7 | 30.0 | 28.2 | 27.7 | unvalued: unmodelled use |  |
| 146 | Furbolg Medicine Pouch (16768) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | 7.4 | 7.3 | 7.3 | 6.9 | unvalued: unmodelled use |  |
| 158 | Lapidis Tankard of Tidesippe (4696) | -17.5 |  |  |  | -17.5 | -16.9 | -17.5 | -15.5 | -16.1 | -25.7 | -19.3 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 18.8 |  |  | 18.8 | 18.8 | 18.8 | 18.8 | 18.8 | 18.8 | 18.8 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

