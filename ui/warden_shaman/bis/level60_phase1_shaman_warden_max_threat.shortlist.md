# Shortlist: shaman_warden_max_threat

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `9b4b720689d748b0e9bb`, in 7m27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 11.0% (above 8% hit), Defense 309.0 (below 440 Defense), miss+dodge+parry+block 49.3% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 50.4% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 72.1061, Hit 17.3497, Parry 16.5394, Crit 16.4451, Dodge 11.9615, SpellPenetration 2.7813
- below 8% hit: Expertise 75.3527, Hit 53.7826, Parry 16.6977, Crit 13.3038, Dodge 12.7495, SpellPenetration 2.6193
- above 8% hit: Expertise 70.0752, Crit 16.9768, Hit 15.8734, Parry 15.5794, Dodge 10.9977, SpellPenetration 2.7184
- below 440 Defense: Expertise 71.6623, Crit 17.5839, Hit 16.3009, Parry 13.9231, Dodge 10.8533, SpellPenetration 2.7246
- above 440 Defense: Expertise 71.8881, Parry 21.4437, Dodge 17.9717, Crit 17.5909, Hit 15.8790, SpellPenetration 2.8495
- below uncrushable: Expertise 71.8937, Parry 23.8511, Dodge 19.2718, Hit 17.4049, Crit 16.4261, Block 4.7403
- above uncrushable: Expertise 72.0087, Parry 20.0263, Hit 17.4049, Crit 16.3889, Dodge 15.4490, SpellPenetration 2.8456

## head (40 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spiritcaller Headdress (280963) | 114.0 |  |  | 8.4 | 122.4 | 153.7 | 120.1 | 112.9 | 112.4 | 112.6 | 116.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 2 | Mask of the Unforgiven (13404) | 78.7 |  |  |  | 78.7 | 148.5 | 75.5 | 73.4 | 80.3 | 81.4 | 77.7 | top |  |
| 3 | Roostkeeper's Visage (278273) | 140.8 |  |  |  | 140.8 | 142.4 | 137.7 | 133.9 | 146.7 | 143.6 | 138.8 | top |  |
| 4 | Helm of the Murkwatch (278417) | 112.3 |  |  |  | 112.3 | 143.9 | 110.3 | 102.9 | 101.2 | 102.0 | 105.1 | top |  |
| 5 | Black Dragonscale Helm (252605) | 125.3 |  |  |  | 125.3 | 113.0 | 125.4 | 121.9 | 131.3 | 130.1 | 125.9 | top, current | yes |
| 6 | Mask of Festering Madness (278237) | 91.9 |  |  |  | 91.9 | 129.7 | 89.3 | 85.4 | 98.0 | 94.7 | 91.5 | top |  |
| 7 | Spiritcaller Crown (280957) | 114.3 |  |  | 10.6 | 124.8 | 118.1 | 124.2 | 118.0 | 121.5 | 118.8 | 120.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Coif of The Five Thunders (227002) | 115.3 |  |  | 7.4 | 122.6 | 113.5 | 122.6 | 117.1 | 116.4 | 115.6 | 117.6 | top |  |
| 9 | Blue Dragonscale Helm (252604) | 88.9 |  |  |  | 88.9 | 120.8 | 87.0 | 83.0 | 82.2 | 85.4 | 85.9 | top |  |
| 10 | Face of The Five Thunders (227021) | 112.1 |  |  | 7.4 | 119.4 | 111.3 | 119.7 | 114.4 | 113.7 | 111.5 | 114.0 | top |  |
| 11 | Crown of the Crescent Hunt (278302) | 111.4 |  |  |  | 111.4 | 102.8 | 110.5 | 104.0 | 119.1 | 114.7 | 110.4 | top |  |
| 12 | Scarlet Executioner's Guise (284086) | 65.2 |  |  |  | 65.2 | 118.7 | 62.9 | 63.2 | 62.9 | 64.4 | 64.8 | top |  |
| 13 | Defias Enforcer's Mask (287019) | 115.5 |  |  |  | 115.5 | 117.3 | 113.5 | 111.3 | 111.3 | 108.3 | 110.8 | top, unvalued: set not in the sim |  |
| 14 | Howling Peak Helm (279515) | 111.4 |  |  |  | 111.4 | 102.7 | 110.7 | 104.0 | 116.6 | 113.0 | 109.7 | top |  |
| 15 | Helmet of Ten Storms (16947) | 108.8 |  |  |  | 108.8 | 101.0 | 109.1 | 101.4 | 100.1 | 98.6 | 101.4 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Spiritcaller Helmet (280951) | 105.5 |  |  | 2.8 | 108.4 | 103.1 | 107.7 | 100.1 | 98.6 | 98.8 | 101.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 17 | Skyfury Helm (20134) | 103.9 |  |  |  | 103.9 | 96.0 | 104.7 | 99.6 | 99.1 | 95.6 | 98.2 | top |  |
| 18 | Braincage (12549) | 70.5 |  |  |  | 70.5 | 104.1 | 69.1 | 65.2 | 64.0 | 66.3 | 67.2 | top |  |
| 19 | Mask of the Dreadmother (278936) | 89.9 |  |  |  | 89.9 | 86.1 | 88.2 | 83.9 | 103.7 | 99.6 | 91.0 | top |  |
| 20 | Chief Architect's Monocle (11839) | 69.4 |  |  |  | 69.4 | 102.4 | 68.0 | 65.9 | 64.1 | 65.9 | 67.0 | top |  |
| 21 | Tempestwing Circlet (278280) | 100.8 |  |  |  | 100.8 | 91.2 | 101.5 | 98.2 | 96.4 | 94.2 | 96.4 | top |  |
| 22 | Starsong Circlet (278457) | 101.2 |  |  |  | 101.2 | 95.3 | 100.3 | 94.6 | 93.8 | 92.3 | 95.6 | top |  |
| 23 | Outlaw's Collar (279253) | 96.1 |  |  |  | 96.1 | 86.4 | 96.3 | 91.2 | 101.1 | 94.0 | 92.9 | top |  |
| 24 | Beaststalker's Cap (16677) | 88.5 |  |  | 9.8 | 98.3 | 92.1 | 97.8 | 91.4 | 100.6 | 97.3 | 95.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Crown of The Five Thunders (227013) | 91.9 |  |  | 7.4 | 99.3 | 92.6 | 99.6 | 93.6 | 92.5 | 91.1 | 93.4 | top |  |
| 26 | Carrion Scorpid Helm (18479) | 64.7 |  |  |  | 64.7 | 99.1 | 62.8 | 57.8 | 57.3 | 57.9 | 59.9 | top |  |
| 27 | Tattered Leather Hood (18698) | 65.0 |  |  |  | 65.0 | 98.6 | 63.2 | 58.5 | 62.6 | 60.5 | 61.2 | top |  |
| 28 | Backwood Helm (18421) | 92.8 |  |  |  | 92.8 | 84.2 | 92.8 | 88.0 | 97.0 | 93.3 | 91.0 | top, guide |  |
| 29 | Moon Guard Warhelm (278524) | 95.5 |  |  |  | 95.5 | 88.4 | 96.3 | 91.3 | 91.7 | 86.0 | 88.8 | top |  |
| 30 | Coif of Elements (16667) | 88.9 |  |  | 7.1 | 96.1 | 91.3 | 95.9 | 90.3 | 89.2 | 89.2 | 91.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Helm of Narv (2245) | 88.6 |  |  |  | 88.6 | 83.3 | 88.0 | 80.3 | 89.0 | 83.2 | 83.3 | guide |  |
| 40 | Dinofrill Casque (280019) | 83.4 |  |  |  | 83.4 | 76.0 | 83.4 | 77.0 | 85.3 | 80.0 | 79.4 | guide |  |
| 47 | Magister's Crown (16686) | 72.0 |  |  | 6.9 | 79.0 | 73.9 | 78.9 | 76.2 | 74.6 | 75.3 | 76.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Shadowcraft Cap (16707) | 67.2 |  |  | 6.3 | 73.6 | 68.9 | 72.9 | 69.2 | 78.7 | 74.5 | 72.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Dreadmist Mask (16698) | 71.5 |  |  | 6.9 | 78.5 | 74.1 | 78.2 | 75.0 | 73.3 | 73.4 | 75.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Wildheart Cowl (16720) | 65.6 |  |  | 12.2 | 77.8 | 74.4 | 77.7 | 74.7 | 73.4 | 73.5 | 74.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Devout Crown (16693) | 64.8 |  |  | 6.9 | 71.7 | 67.9 | 71.6 | 68.7 | 67.0 | 67.3 | 68.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Savage Gladiator Helm (11729) | 69.3 |  |  |  | 69.3 | 65.5 | 68.9 | 62.2 | 68.1 | 63.9 | 64.6 | guide: set not in the sim |  |
| 182 | Twilight Cultist Cowl (20408) | 3.7 |  |  |  | 3.7 | 3.7 | 3.7 | 2.9 | 3.0 | 3.0 | 3.1 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (28 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 106.5 |  |  |  | 106.5 | 109.1 | 103.8 | 104.1 | 110.5 | 108.9 | 106.3 | top | yes |
| 2 | Gorget of Remorse (278475) | 77.2 |  |  |  | 77.2 | 95.8 | 75.4 | 75.5 | 75.2 | 73.9 | 75.5 | top |  |
| 3 | Star of Mystaria (12103) | 42.0 |  |  |  | 42.0 | 88.4 | 40.1 | 39.6 | 38.4 | 40.1 | 40.8 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 55.9 |  |  |  | 55.9 | 87.6 | 54.7 | 55.1 | 57.2 | 56.4 | 56.5 | top |  |
| 5 | Horn of Ve'han (275736) | 38.2 |  |  |  | 38.2 | 85.7 | 35.6 | 34.8 | 40.5 | 41.9 | 38.6 | top |  |
| 6 | Nacreous Shell Necklace (22403) | 45.8 |  |  |  | 45.8 | 80.3 | 44.1 | 43.5 | 42.5 | 43.9 | 44.6 | top |  |
| 7 | Skywarden Pendant (278298) | 46.4 |  |  |  | 46.4 | 80.1 | 44.5 | 44.0 | 49.7 | 48.8 | 47.0 | top |  |
| 8 | Beads of Ogre Might (22150) | 37.1 |  |  |  | 37.1 | 72.7 | 35.6 | 35.7 | 35.2 | 35.2 | 35.9 | top |  |
| 9 | King's Covenant (278495) | 50.6 |  |  |  | 50.6 | 69.2 | 49.1 | 49.5 | 48.6 | 50.6 | 50.6 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 31.7 |  |  |  | 31.7 | 67.9 | 30.2 | 28.8 | 27.9 | 28.1 | 29.5 | top |  |
| 11 | Pendant of Celerity (22340) | 31.9 |  |  |  | 31.9 | 66.4 | 30.1 | 30.9 | 35.5 | 35.9 | 33.7 | top |  |
| 12 | Sentimental Locket (276740) | 25.3 |  |  |  | 25.3 | 61.4 | 23.9 | 24.7 | 24.4 | 25.6 | 25.7 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 49.2 |  |  |  | 49.2 | 44.8 | 48.6 | 48.4 | 57.8 | 54.3 | 51.2 | top, current |  |
| 14 | Oath of Elune (278538) | 44.8 |  |  |  | 44.8 | 45.1 | 43.2 | 41.1 | 54.3 | 53.8 | 47.5 | top |  |
| 15 | Shockseed Amulet (278546) | 53.6 |  |  |  | 53.6 | 48.3 | 54.0 | 52.6 | 52.1 | 49.9 | 51.4 | top |  |
| 16 | Eskhandar's Collar (18205) | 42.6 |  |  | 6.3 | 48.9 | 46.1 | 48.5 | 46.9 | 53.6 | 52.3 | 49.9 | top |  |
| 17 | Lady Maye's Pendant (14558) | 50.6 |  |  |  | 50.6 | 47.0 | 50.5 | 48.9 | 47.6 | 47.8 | 48.8 | top |  |
| 18 | Talisman of Evasion (13177) | 30.2 |  |  |  | 30.2 | 30.0 | 28.2 | 28.5 | 47.4 | 48.4 | 37.5 | top, guide |  |
| 19 | Evil Eye Pendant (18381) | 29.5 |  |  |  | 29.5 | 27.3 | 28.1 | 28.8 | 45.5 | 44.5 | 35.0 | top, guide |  |
| 20 | Riptide Pendant (278933) | 41.4 |  |  |  | 41.4 | 37.3 | 41.9 | 41.9 | 41.8 | 39.0 | 40.1 | top |  |
| 21 | Seed of Unreason (278271) | 37.2 |  |  |  | 37.2 | 33.3 | 37.7 | 39.4 | 39.5 | 37.2 | 37.1 | top |  |
| 22 | Beads of Ogre Mojo (22149) | 38.6 |  |  |  | 38.6 | 35.8 | 38.4 | 37.3 | 36.5 | 36.6 | 37.3 | top |  |
| 23 | Verek's Collar (11755) | 29.2 |  |  |  | 29.2 | 29.7 | 27.8 | 27.1 | 38.0 | 38.6 | 32.9 | top, guide |  |
| 24 | Artifact Seeker's Pendant (277202) | 36.1 |  |  |  | 36.1 | 33.7 | 35.9 | 34.7 | 38.4 | 35.6 | 35.4 | top |  |
| 25 | Scout's Medallion (19534) | 32.0 |  |  |  | 32.0 | 28.8 | 31.5 | 30.6 | 37.8 | 35.1 | 32.9 | top |  |
| 27 | Museum Keeper's Chain (281636) | 36.6 |  |  |  | 36.6 | 34.1 | 36.3 | 34.9 | 34.0 | 33.7 | 34.8 | top |  |
| 28 | Jeweled Amulet of Cainwyn (1443) | 36.0 |  |  |  | 36.0 | 33.4 | 35.9 | 35.9 | 34.9 | 36.0 | 35.9 | top |  |
| 92 | Lei of Lilies (1315) | 13.2 |  |  |  | 13.2 | 13.1 | 13.1 | 11.8 | 11.2 | 10.3 | 11.4 | unvalued: unmodelled use |  |

## shoulder (42 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of the Hollow God (278431) | 104.3 |  |  |  | 104.3 | 154.6 | 101.9 | 96.0 | 94.4 | 96.6 | 98.8 | top |  |
| 2 | Spaulders of The Five Thunders (227019) | 136.7 |  |  | 7.4 | 144.1 | 144.1 | 141.9 | 138.5 | 138.5 | 137.8 | 139.7 | top, current |  |
| 3 | Spaulders of the King's Hunt (278410) | 98.2 |  |  |  | 98.2 | 129.5 | 96.3 | 90.3 | 96.0 | 95.2 | 94.6 | top |  |
| 4 | Pauldrons of The Five Thunders (227003) | 82.9 |  |  | 7.4 | 90.2 | 123.0 | 88.4 | 83.3 | 82.4 | 83.9 | 85.6 | top |  |
| 5 | Auroral Epaulets (278607) | 84.5 |  |  |  | 84.5 | 116.0 | 82.5 | 80.8 | 79.6 | 82.8 | 83.0 | top |  |
| 6 | Dreamless Sky Epaulets (278441) | 82.7 |  |  |  | 82.7 | 114.8 | 80.9 | 78.4 | 76.7 | 78.3 | 79.8 | top |  |
| 7 | Spaulders of Containment (287022) | 112.6 |  |  |  | 112.6 | 114.6 | 110.5 | 107.3 | 107.7 | 105.8 | 108.0 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 80.6 |  |  |  | 80.6 | 113.7 | 77.6 | 74.1 | 89.5 | 88.9 | 83.2 | top |  |
| 9 | Truestrike Shoulders (12927) | 56.4 |  |  |  | 56.4 | 110.1 | 54.2 | 52.3 | 51.8 | 52.2 | 53.6 | top |  |
| 10 | Twin Fang Mantle (278660) | 91.5 |  |  |  | 91.5 | 104.1 | 90.4 | 87.3 | 93.6 | 90.9 | 90.1 | top |  |
| 11 | Defiler's Chain Pauldrons (20158) | 92.4 |  |  | 7.0 | 99.5 | 92.6 | 99.0 | 92.6 | 101.8 | 98.8 | 96.9 | top, guide |  |
| 12 | Hermit's Pauldron (275737) | 54.9 |  |  |  | 54.9 | 101.6 | 52.9 | 50.6 | 50.5 | 51.9 | 52.4 | top |  |
| 13 | Defiler's Mail Pauldrons (20203) | 92.8 |  |  | 7.0 | 99.9 | 94.4 | 99.7 | 93.4 | 97.7 | 95.6 | 95.9 | top |  |
| 14 | Spiritcaller Mantle (280962) | 89.0 |  |  | 8.4 | 97.4 | 90.4 | 97.7 | 91.6 | 90.9 | 89.3 | 91.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Spiritcaller Spaulders (280956) | 86.9 |  |  | 10.6 | 97.5 | 93.3 | 97.2 | 90.8 | 90.3 | 88.5 | 91.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Shoulders (277117) | 61.2 |  |  |  | 61.2 | 96.3 | 59.7 | 55.0 | 54.7 | 54.2 | 56.5 | top, unvalued: set not in the sim |  |
| 17 | Darkspear Epaulets (272106) | 86.4 |  |  |  | 86.4 | 77.5 | 86.1 | 81.6 | 95.3 | 90.3 | 86.2 | top, guide | yes |
| 18 | Wyrmhide Spaulders (12082) | 39.0 |  |  |  | 39.0 | 93.3 | 36.8 | 36.2 | 35.9 | 37.8 | 38.1 | top |  |
| 19 | Spiritcaller Mantle (276540) | 81.0 |  |  | 8.4 | 89.4 | 82.9 | 89.7 | 84.1 | 83.5 | 81.9 | 84.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Soulstealer Mantle (13374) | 55.5 |  |  |  | 55.5 | 89.0 | 54.2 | 53.5 | 52.2 | 54.9 | 54.9 | top |  |
| 21 | Darkspear Shoulderguards (272958) | 88.6 |  |  |  | 88.6 | 83.2 | 88.3 | 82.1 | 81.0 | 81.6 | 83.5 | top |  |
| 22 | Defiler's Lizardhide Shoulders (20175) | 84.6 |  |  | 2.8 | 87.3 | 82.0 | 87.0 | 82.1 | 87.7 | 84.4 | 84.0 | top |  |
| 23 | Death's Clutch (14503) | 69.9 |  |  |  | 69.9 | 87.6 | 68.8 | 66.6 | 71.0 | 69.9 | 69.1 | top |  |
| 24 | Darkspear Pauldrons (272105) | 76.7 |  |  |  | 76.7 | 67.9 | 76.4 | 74.1 | 87.6 | 82.4 | 78.0 | top |  |
| 25 | Defiler's Leather Shoulders (20194) | 74.5 |  |  | 7.0 | 81.6 | 76.6 | 81.0 | 76.5 | 85.6 | 81.0 | 79.4 | top |  |
| 26 | Skyhowl Spaulder (278959) | 84.9 |  |  |  | 84.9 | 79.5 | 84.0 | 79.8 | 80.1 | 81.3 | 82.2 | top |  |
| 27 | Spiritcaller Spaulders (273934) | 78.9 |  |  |  | 78.9 | 75.1 | 78.7 | 72.8 | 72.4 | 70.7 | 73.4 | top |  |
| 28 | Darkspear Shoulders (272104) | 78.0 |  |  |  | 78.0 | 72.9 | 77.8 | 73.4 | 71.9 | 72.0 | 73.9 | top |  |
| 30 | Bone Golem Shoulders (18686) | 71.8 |  |  |  | 71.8 | 66.1 | 71.3 | 66.7 | 75.9 | 73.7 | 71.0 | guide |  |
| 32 | Spiritcaller Epaulets (280944) | 71.2 |  |  | 2.8 | 74.1 | 70.7 | 73.9 | 67.3 | 66.3 | 66.0 | 68.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Pauldrons of Elements (16669) | 65.9 |  |  | 7.1 | 73.1 | 69.9 | 73.0 | 67.5 | 67.1 | 66.2 | 68.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Beaststalker's Mantle (16679) | 61.4 |  |  | 9.8 | 71.2 | 67.5 | 70.8 | 65.1 | 70.1 | 67.7 | 67.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Shadowcraft Spaulders (16708) | 52.1 |  |  | 6.3 | 58.5 | 61.2 | 57.5 | 55.3 | 66.2 | 63.3 | 59.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Mantle of The Five Thunders (227011) | 58.8 |  |  | 7.4 | 66.1 | 63.5 | 66.0 | 60.3 | 59.6 | 59.5 | 61.3 | set partner |  |
| 42 | Wildheart Spaulders (16718) | 53.3 |  |  | 12.2 | 65.5 | 62.4 | 65.4 | 62.3 | 61.2 | 61.5 | 62.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Mantle (16701) | 52.2 |  |  | 6.9 | 59.2 | 55.9 | 59.0 | 56.0 | 54.9 | 54.5 | 56.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Magister's Mantle (16689) | 52.1 |  |  | 6.9 | 59.1 | 55.3 | 59.0 | 57.1 | 55.9 | 56.6 | 57.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Necropile Mantle (14633) | 48.9 |  |  | 8.8 | 57.7 | 55.2 | 57.5 | 54.2 | 53.1 | 52.2 | 54.1 | set partner |  |
| 68 | Stormshroud Shoulders (15058) | 48.0 |  |  | 4.1 | 52.1 | 49.3 | 51.7 | 48.7 | 55.7 | 54.6 | 52.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 75 | Devout Mantle (16695) | 46.4 |  |  | 6.9 | 53.4 | 50.3 | 53.3 | 51.8 | 50.6 | 51.5 | 52.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Defias Enforcer's Shoulderpads (276741) | 43.0 |  |  |  | 43.0 | 40.2 | 43.2 | 40.9 | 40.8 | 38.0 | 39.6 | unvalued: set not in the sim |  |
| 175 | Twilight Cultist Mantle (20406) | 3.4 |  |  |  | 3.4 | 3.4 | 3.4 | 2.6 | 2.7 | 2.8 | 2.9 | unvalued: set not in the sim |  |

## back (33 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 109.4 |  |  |  | 109.4 | 112.2 | 106.4 | 105.9 | 115.0 | 113.7 | 109.4 | top | yes |
| 2 | Astral Veil (278539) | 65.5 |  |  |  | 65.5 | 102.5 | 63.5 | 61.9 | 60.6 | 62.1 | 63.3 | top |  |
| 3 | Cloak of the Unerring (278412) | 59.8 |  |  |  | 59.8 | 93.7 | 58.1 | 57.2 | 60.3 | 59.2 | 59.1 | top |  |
| 4 | Eskhandar's Pelt (18204) | 52.0 |  |  | 6.3 | 58.3 | 91.1 | 57.3 | 55.5 | 54.7 | 53.5 | 55.2 | top |  |
| 5 | Decayer's Drape (278270) | 47.9 |  |  |  | 47.9 | 82.9 | 46.0 | 44.6 | 44.9 | 45.0 | 46.5 | top |  |
| 6 | Arcanoweave Cloak (272411) | 48.3 |  |  |  | 48.3 | 82.4 | 46.5 | 46.3 | 45.5 | 47.8 | 47.9 | top |  |
| 7 | Howler's Furs (272414) | 42.9 |  |  |  | 42.9 | 78.4 | 41.4 | 40.9 | 40.5 | 40.2 | 41.2 | top |  |
| 8 | Stalwart Cloak (272415) | 39.0 |  |  |  | 39.0 | 74.9 | 37.5 | 34.2 | 33.6 | 33.7 | 35.5 | top |  |
| 9 | Omenfur Pelt (278962) | 54.1 |  |  |  | 54.1 | 68.3 | 52.8 | 50.6 | 59.0 | 56.2 | 54.1 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 60.9 |  |  |  | 60.9 | 56.4 | 60.6 | 59.1 | 64.0 | 61.7 | 60.7 | top |  |
| 11 | Shifting Cloak (18511) | 47.7 |  |  |  | 47.7 | 44.9 | 46.2 | 44.8 | 60.3 | 59.0 | 52.3 | top, current |  |
| 12 | Cloak of Flames (3475) | 23.0 |  |  |  | 23.0 | 59.3 | 21.5 | 21.4 | 20.6 | 22.4 | 23.1 | top |  |
| 13 | Sapphiron Drape (17078) | 53.2 |  |  |  | 53.2 | 48.6 | 53.1 | 51.5 | 50.7 | 50.1 | 51.1 | top |  |
| 14 | Phantom Commander Cloak (278259) | 40.2 |  |  |  | 40.2 | 35.8 | 39.6 | 39.9 | 51.1 | 48.5 | 43.7 | top |  |
| 15 | Drape of the Black Thorn (278215) | 45.0 |  |  |  | 45.0 | 40.9 | 45.5 | 43.3 | 42.9 | 39.4 | 41.4 | top |  |
| 16 | Cloak of the Tidemistress (276737) | 27.6 |  |  |  | 27.6 | 45.3 | 26.9 | 23.9 | 23.4 | 22.9 | 24.5 | top |  |
| 17 | Cape of the Black Baron (13340) | 35.0 |  |  |  | 35.0 | 31.6 | 34.6 | 35.0 | 42.7 | 40.5 | 37.3 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 25.2 |  |  |  | 25.2 | 41.5 | 24.1 | 24.2 | 29.1 | 28.8 | 26.7 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 35.1 |  |  |  | 35.1 | 31.7 | 34.6 | 33.2 | 41.0 | 38.4 | 35.9 | top |  |
| 20 | Deathguard's Cloak (20068) | 39.3 |  |  |  | 39.3 | 37.1 | 39.1 | 38.0 | 40.4 | 37.6 | 37.8 | top |  |
| 21 | Stoneskin Gargoyle Cape (13397) | 39.4 |  |  |  | 39.4 | 37.0 | 39.2 | 36.5 | 40.4 | 37.8 | 37.8 | top, guide |  |
| 22 | Hide of the Wild (18510) | 40.3 |  |  |  | 40.3 | 37.7 | 40.0 | 38.2 | 37.5 | 37.5 | 38.4 | top |  |
| 23 | Pale Moon Cloak (18734) | 30.3 |  |  |  | 30.3 | 40.3 | 29.8 | 28.1 | 27.9 | 26.7 | 28.1 | top |  |
| 24 | Tattered Kirin Tor Cloak (286994) | 22.7 |  |  |  | 22.7 | 39.8 | 22.0 | 21.8 | 21.2 | 22.4 | 22.4 | top |  |
| 25 | Shroud of Arcane Mastery (22330) | 39.4 |  |  |  | 39.4 | 37.2 | 39.2 | 37.1 | 36.9 | 36.1 | 37.5 | top |  |
| 26 | Shroud of the Exile (15421) | 38.6 |  |  |  | 38.6 | 36.2 | 38.3 | 36.7 | 35.9 | 36.1 | 36.9 | top |  |
| 27 | Cloak of the Cosmos (18389) | 38.5 |  |  |  | 38.5 | 35.8 | 38.4 | 36.7 | 35.8 | 36.0 | 36.8 | top |  |
| 28 | Predator's Shroud (287044) | 35.6 |  |  |  | 35.6 | 33.2 | 35.3 | 33.4 | 37.6 | 34.8 | 34.4 | top |  |
| 29 | Royal Tribunal Cloak (13376) | 37.5 |  |  |  | 37.5 | 34.8 | 37.4 | 36.0 | 35.2 | 35.6 | 36.2 | top |  |
| 30 | Blackveil Cape (11626) | 30.3 |  |  |  | 30.3 | 27.3 | 29.8 | 30.2 | 37.3 | 35.6 | 32.6 | top |  |
| 67 | The Emperor's New Cape (11930) | 30.4 |  |  |  | 30.4 | 28.4 | 30.2 | 27.5 | 31.1 | 28.6 | 28.7 | guide |  |
| 69 | Redoubt Cloak (18495) | 25.5 |  |  |  | 25.5 | 25.7 | 24.6 | 22.0 | 30.8 | 29.9 | 25.4 | guide |  |
| 71 | Horseman's Unyielding Shroud (284100) | 30.0 |  |  |  | 30.0 | 28.9 | 30.0 | 28.3 | 28.1 | 25.8 | 27.3 | unvalued: set not in the sim |  |

## chest (38 of 2522 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 111.1 |  |  |  | 111.1 | 176.5 | 106.8 | 106.1 | 122.9 | 122.1 | 115.6 | top |  |
| 2 | Wildfang Chainmail (278544) | 130.2 |  |  |  | 130.2 | 158.4 | 128.1 | 120.5 | 130.7 | 129.0 | 126.9 | top |  |
| 3 | Furbolg Rib Protector (280084) | 90.4 |  |  |  | 90.4 | 140.5 | 87.6 | 82.1 | 91.6 | 90.4 | 88.3 | top, guide |  |
| 4 | Breastplate of Bloodthirst (12757) | 110.5 |  |  |  | 110.5 | 139.7 | 108.1 | 105.1 | 119.1 | 114.9 | 111.1 | top |  |
| 5 | Robes of Dark Summons (280057) | 71.0 |  |  |  | 71.0 | 134.5 | 67.9 | 65.6 | 64.4 | 66.2 | 67.9 | top |  |
| 6 | Chain of the Dark Elder (278314) | 128.4 |  |  |  | 128.4 | 119.2 | 127.4 | 123.9 | 133.7 | 132.1 | 128.8 | top |  |
| 7 | Cuirass of the Broken Oath (278275) | 128.3 |  |  |  | 128.3 | 117.0 | 128.1 | 120.2 | 132.5 | 127.2 | 124.8 | top |  |
| 8 | Onyxia Scale Breastplate (15141) | 131.3 |  |  |  | 131.3 | 121.9 | 131.3 | 123.8 | 130.6 | 127.2 | 127.2 | top, current | yes |
| 9 | Chain of The Five Thunders (227024) | 119.1 |  |  | 7.4 | 126.5 | 118.0 | 126.7 | 120.4 | 120.0 | 117.8 | 120.4 | top |  |
| 10 | Spiritcaller Armor (280955) | 114.4 |  |  | 10.6 | 125.0 | 119.3 | 124.8 | 116.5 | 115.8 | 113.8 | 117.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Tunic of the Restless (278449) | 95.0 |  |  |  | 95.0 | 124.9 | 92.6 | 88.2 | 102.4 | 98.6 | 94.7 | top |  |
| 12 | Dawn Armor (252483) | 98.7 |  |  |  | 98.7 | 124.8 | 96.7 | 96.4 | 114.8 | 111.4 | 103.6 | top |  |
| 13 | Ritualforged Breastplate (280210) | 117.0 |  |  |  | 117.0 | 109.6 | 115.9 | 109.3 | 119.1 | 114.9 | 113.8 | top |  |
| 14 | Breastplate of the Drowned Moon (278931) | 118.7 |  |  |  | 118.7 | 110.9 | 118.4 | 109.6 | 108.4 | 107.4 | 110.7 | top |  |
| 15 | Spiritcaller Embrace (280961) | 109.4 |  |  | 8.4 | 117.8 | 110.2 | 117.9 | 109.8 | 108.8 | 107.4 | 110.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Starshaper Vestments (278307) | 115.5 |  |  |  | 115.5 | 106.2 | 115.8 | 110.5 | 108.6 | 107.3 | 109.9 | top |  |
| 17 | Vest of The Five Thunders (227004) | 108.1 |  |  | 7.4 | 115.4 | 109.5 | 114.8 | 107.5 | 106.9 | 107.0 | 109.6 | top |  |
| 18 | Beaststalker's Tunic (16674) | 99.4 |  |  | 9.8 | 109.2 | 102.4 | 108.6 | 102.3 | 112.4 | 109.1 | 106.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Vest of the Lightless Sky (278509) | 103.9 |  |  |  | 103.9 | 95.2 | 103.9 | 100.4 | 109.4 | 103.1 | 102.1 | top |  |
| 20 | Cutthroat Chestguard (276739) | 73.6 |  |  |  | 73.6 | 108.3 | 72.1 | 66.1 | 65.8 | 64.3 | 67.1 | top |  |
| 21 | Shadowcraft Tunic (16721) | 77.8 |  |  | 6.3 | 84.1 | 108.0 | 82.1 | 79.1 | 91.5 | 88.8 | 84.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Ogre Forged Hauberk (18530) | 102.0 |  |  |  | 102.0 | 92.9 | 102.0 | 96.8 | 106.8 | 102.4 | 100.1 | top, guide |  |
| 23 | Savage Gladiator Chain (11726) | 103.5 |  |  |  | 103.5 | 94.3 | 103.8 | 98.5 | 105.8 | 100.3 | 99.9 | top, guide: set not in the sim |  |
| 24 | Tunic of The Five Thunders (227016) | 95.4 |  |  | 7.4 | 102.8 | 96.1 | 103.1 | 96.1 | 95.2 | 93.9 | 96.2 | top |  |
| 25 | Timbermaw Tunic (252484) | 91.4 |  |  |  | 91.4 | 82.8 | 91.4 | 92.0 | 101.9 | 97.5 | 94.0 | top |  |
| 26 | Vest of Elements (16666) | 94.5 |  |  | 7.1 | 101.7 | 96.2 | 101.1 | 94.1 | 93.5 | 93.8 | 96.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Vest of Unshackled Beasts (278541) | 99.9 |  |  |  | 99.9 | 93.7 | 99.3 | 94.5 | 93.3 | 92.2 | 95.2 | top |  |
| 29 | Bloodmail Hauberk (14611) | 86.9 |  |  | 9.6 | 96.5 | 94.0 | 95.6 | 88.7 | 95.3 | 95.8 | 94.3 | set partner |  |
| 30 | Spiritcaller Breastplate (280950) | 92.5 |  |  | 2.8 | 95.3 | 91.1 | 95.1 | 86.3 | 85.1 | 84.6 | 87.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Magister's Robes (16688) | 71.6 |  |  | 6.9 | 78.5 | 73.7 | 78.3 | 75.7 | 74.1 | 74.9 | 76.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Defias Enforcer's Chest (287020) | 68.4 |  |  |  | 68.4 | 63.0 | 67.7 | 65.6 | 76.8 | 72.8 | 69.5 | unvalued: set not in the sim |  |
| 52 | Dreadmist Robe (16700) | 68.7 |  |  | 6.9 | 75.7 | 72.0 | 75.6 | 71.4 | 70.1 | 69.0 | 71.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Wildheart Vest (16706) | 62.9 |  |  | 12.2 | 75.1 | 72.0 | 75.0 | 70.7 | 69.3 | 69.4 | 71.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Devout Robe (16690) | 65.9 |  |  | 6.9 | 72.8 | 69.0 | 72.7 | 69.6 | 67.9 | 68.1 | 69.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Necropile Robe (14626) | 63.4 |  |  | 8.8 | 72.1 | 68.9 | 71.8 | 67.5 | 66.1 | 64.9 | 67.4 | set partner |  |
| 85 | Stormshroud Armor (15056) | 54.5 |  |  | 4.1 | 58.6 | 53.0 | 58.7 | 57.5 | 65.0 | 64.0 | 60.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 203 | Dragonscale Breastplate (8367) | 33.3 |  |  |  | 33.3 | 32.6 | 33.3 | 27.9 | 27.2 | 26.9 | 29.8 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 4.6 |  |  |  | 4.6 | 4.5 | 4.6 | 3.5 | 3.6 | 3.7 | 3.8 | unvalued: set not in the sim |  |

## wrist (35 of 1490 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 105.3 |  |  |  | 105.3 | 107.7 | 102.7 | 101.1 | 108.8 | 106.9 | 103.8 | top |  |
| 2 | Dreamsap Wristguards (278542) | 59.2 |  |  |  | 59.2 | 93.3 | 57.4 | 55.7 | 54.5 | 56.3 | 57.1 | top |  |
| 3 | Kindred Bands (278499) | 77.2 |  |  |  | 77.2 | 70.9 | 76.7 | 72.5 | 81.3 | 79.0 | 76.5 | top | yes |
| 4 | Slashclaw Bracers (13211) | 45.7 |  |  |  | 45.7 | 80.6 | 43.9 | 41.5 | 44.5 | 44.8 | 44.3 | top, guide |  |
| 5 | Time-Forgotten Bindings (287041) | 40.7 |  |  |  | 40.7 | 76.7 | 39.2 | 35.7 | 35.1 | 35.4 | 37.1 | top |  |
| 6 | Blackmist Armguards (12966) | 40.8 |  |  |  | 40.8 | 76.5 | 39.3 | 37.1 | 36.5 | 36.5 | 38.1 | top |  |
| 7 | Vambraces of Echoing Stone (279494) | 74.4 |  |  |  | 74.4 | 67.9 | 74.6 | 70.8 | 70.1 | 68.9 | 70.4 | top |  |
| 8 | Black Court Bindings (279047) | 35.7 |  |  |  | 35.7 | 71.4 | 34.1 | 32.6 | 32.0 | 32.4 | 33.6 | top |  |
| 9 | Bracers of Natural Order (278458) | 68.9 |  |  |  | 68.9 | 64.6 | 68.7 | 65.5 | 69.2 | 67.1 | 67.1 | top |  |
| 10 | Sky-Shorn Bracers (278473) | 63.1 |  |  |  | 63.1 | 58.3 | 62.7 | 58.7 | 65.1 | 63.0 | 61.6 | top |  |
| 11 | Snowdrift Bindings (278321) | 61.9 |  |  |  | 61.9 | 57.6 | 62.1 | 57.2 | 56.4 | 54.8 | 57.0 | top |  |
| 12 | Forest Stalker's Bracers (19587) | 53.4 |  |  |  | 53.4 | 48.9 | 52.8 | 51.8 | 61.4 | 58.1 | 55.0 | top, current |  |
| 13 | Bands of The Five Thunders (227017) | 53.2 |  |  | 7.4 | 60.6 | 57.8 | 60.4 | 57.2 | 56.8 | 56.1 | 57.6 | top |  |
| 14 | Tranquil Wristguards (279256) | 58.9 |  |  |  | 58.9 | 56.1 | 58.9 | 55.3 | 54.9 | 53.4 | 55.3 | top, guide |  |
| 15 | Bindings of The Five Thunders (227001) | 51.4 |  |  | 7.4 | 58.8 | 55.8 | 58.4 | 55.0 | 54.8 | 54.6 | 56.0 | top |  |
| 16 | Bindings of Elements (16671) | 40.5 |  |  | 7.1 | 47.7 | 57.0 | 47.1 | 44.2 | 43.6 | 44.0 | 45.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bands of the Abyss (278435) | 50.0 |  |  |  | 50.0 | 46.1 | 49.5 | 47.4 | 55.3 | 51.7 | 49.8 | top |  |
| 18 | Forest Stalker's Bracers (19589) | 46.6 |  |  |  | 46.6 | 42.6 | 46.0 | 45.1 | 53.7 | 50.8 | 48.0 | top |  |
| 19 | Beaststalker's Bindings (16681) | 38.7 |  |  | 9.8 | 48.5 | 45.3 | 48.1 | 45.4 | 52.9 | 50.6 | 48.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Windtalker's Wristguards (19582) | 52.8 |  |  |  | 52.8 | 50.5 | 52.8 | 50.2 | 50.0 | 48.5 | 49.7 | top |  |
| 21 | Wildheart Bracers (16714) | 36.3 |  |  | 12.2 | 48.5 | 46.0 | 48.5 | 47.7 | 47.2 | 47.9 | 48.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Lordly Armguards (13135) | 47.9 |  |  |  | 47.9 | 45.1 | 47.7 | 45.1 | 48.3 | 46.9 | 46.6 | top |  |
| 23 | Spitfire Bracers (20481) | 46.3 |  |  |  | 46.3 | 42.8 | 45.9 | 44.0 | 48.2 | 48.1 | 46.4 | top |  |
| 24 | Satyrhide Armbands (270125) | 43.2 |  |  |  | 43.2 | 39.3 | 42.8 | 41.2 | 48.1 | 47.1 | 44.3 | top |  |
| 25 | Rootsilk Cuffs (279511) | 47.9 |  |  |  | 47.9 | 45.3 | 47.8 | 43.8 | 43.0 | 42.5 | 44.2 | top |  |
| 26 | Bracers of The Five Thunders (227009) | 40.2 |  |  | 7.4 | 47.6 | 45.7 | 47.4 | 44.0 | 43.4 | 43.4 | 44.5 | top |  |
| 27 | Necropile Cuffs (14629) | 38.3 |  |  | 8.8 | 47.1 | 44.9 | 47.0 | 44.7 | 43.8 | 43.3 | 44.6 | top |  |
| 28 | Dryad's Wrist Bindings (19595) | 46.2 |  |  |  | 46.2 | 43.3 | 45.7 | 44.1 | 43.3 | 43.5 | 44.4 | top |  |
| 30 | Blackmaw Bindings (287030) | 40.5 |  |  |  | 40.5 | 37.0 | 39.8 | 38.3 | 45.4 | 44.3 | 41.5 | top |  |
| 31 | Pyremail Wristguards of the Falcon (11765, suffix 443) | 42.8 |  |  |  | 42.8 | 39.4 | 42.5 | 40.9 | 45.0 | 45.0 | 43.8 | top |  |
| 32 | Shadowcraft Bracers (16710) | 33.1 |  |  | 6.3 | 39.5 | 36.3 | 39.0 | 37.5 | 44.9 | 42.7 | 40.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Dreadmist Bracers (16703) | 35.3 |  |  | 6.9 | 42.3 | 40.2 | 42.2 | 40.2 | 39.4 | 39.0 | 40.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Magister's Bindings (16683) | 35.3 |  |  | 6.9 | 42.2 | 40.1 | 42.1 | 40.7 | 40.1 | 40.1 | 40.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Rubicund Armguards (11679) | 39.0 |  |  |  | 39.0 | 36.5 | 38.8 | 35.0 | 38.7 | 36.6 | 36.7 | guide |  |
| 65 | Devout Bracers (16697) | 27.6 |  |  | 6.9 | 34.6 | 33.2 | 34.5 | 33.0 | 32.3 | 32.2 | 33.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1761 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 55.0 | 101.4 |  |  | 156.4 | 191.0 | 154.5 | 151.1 | 150.7 | 152.0 | 153.2 | top, current | yes |
| 2 | Spiritcaller Gloves (280958) | 85.5 |  |  | 8.4 | 94.0 | 127.1 | 92.2 | 86.8 | 85.4 | 86.5 | 88.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 3 | Thunderwake Handguards (278510) | 92.5 |  |  |  | 92.5 | 124.8 | 90.6 | 84.9 | 83.6 | 84.6 | 87.0 | top |  |
| 4 | Voone's Vice Grips (13963) | 67.4 |  |  |  | 67.4 | 119.7 | 65.0 | 60.7 | 64.5 | 64.4 | 64.5 | top, guide |  |
| 5 | Gauntlets of The Five Thunders (227006) | 78.2 |  |  | 7.4 | 85.6 | 118.9 | 83.9 | 79.5 | 78.2 | 79.7 | 81.4 | top |  |
| 6 | Spiritcaller Gloves (276539) | 77.9 |  |  | 8.4 | 86.4 | 116.1 | 84.8 | 79.8 | 78.6 | 79.7 | 81.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Gloves of Bitter Service (278464) | 70.9 |  |  |  | 70.9 | 106.8 | 68.2 | 66.3 | 77.5 | 77.8 | 71.7 | top |  |
| 8 | Skyfury Gauntlets (20133) | 74.5 |  |  |  | 74.5 | 106.1 | 73.2 | 69.2 | 68.7 | 68.3 | 70.0 | top |  |
| 9 | Longwatch Handguards (278205) | 91.5 |  |  |  | 91.5 | 81.3 | 91.3 | 89.1 | 102.5 | 99.3 | 93.7 | top |  |
| 10 | Edgemaster's Handguards (14551) | 84.0 |  | 15.1 |  | 99.1 | 102.2 | 97.1 | 95.9 | 96.5 | 96.6 | 97.1 | top |  |
| 11 | Gauntlets of Elements (16672) | 57.4 |  |  | 7.1 | 64.5 | 95.5 | 63.0 | 59.9 | 59.0 | 60.9 | 61.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Starbreaker Gauntlets (278496) | 95.3 |  |  |  | 95.3 | 88.8 | 95.4 | 90.6 | 90.8 | 87.2 | 90.0 | top |  |
| 13 | Spiritcaller Grips (280952) | 84.6 |  |  | 10.6 | 95.2 | 90.7 | 94.9 | 89.9 | 89.4 | 88.2 | 90.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Dreadmist Wraps (16705) | 50.5 |  |  | 6.9 | 57.5 | 92.5 | 56.0 | 53.8 | 52.4 | 53.2 | 54.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mourning Handguards (279257) | 86.1 |  |  |  | 86.1 | 79.5 | 85.5 | 79.9 | 89.7 | 86.5 | 84.2 | top, guide |  |
| 16 | Gauntlets of Accuracy (18349) | 55.2 |  |  |  | 55.2 | 88.8 | 53.2 | 51.1 | 58.4 | 58.6 | 55.7 | top |  |
| 17 | Gloves of Stolen Divinity (280209) | 78.0 |  |  |  | 78.0 | 69.8 | 77.9 | 76.6 | 87.2 | 82.2 | 79.0 | top |  |
| 18 | Raider Handguards (272101) | 85.1 |  |  |  | 85.1 | 80.3 | 84.8 | 77.6 | 76.7 | 76.8 | 79.0 | top |  |
| 19 | Raider Gloves (272099) | 74.4 |  |  |  | 74.4 | 68.1 | 73.5 | 71.2 | 84.7 | 79.9 | 75.8 | top |  |
| 20 | Fists of The Five Thunders (227022) | 74.6 |  |  | 7.4 | 81.9 | 75.8 | 82.3 | 78.9 | 78.6 | 76.8 | 78.3 | top |  |
| 21 | Gloves of Unbound Thought (279485) | 82.1 |  |  |  | 82.1 | 75.7 | 82.2 | 78.7 | 77.2 | 76.8 | 78.4 | top |  |
| 22 | Compound Gloves (287018) | 46.1 |  |  |  | 46.1 | 81.2 | 44.4 | 42.1 | 41.2 | 41.4 | 43.2 | top |  |
| 23 | Godhunter Grips (278390) | 77.8 |  |  |  | 77.8 | 72.5 | 77.4 | 74.6 | 81.1 | 77.5 | 76.7 | top |  |
| 24 | Spiritcaller Gauntlets (280949) | 76.5 |  |  | 2.8 | 79.3 | 74.9 | 79.2 | 73.1 | 72.0 | 71.8 | 74.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Bloodmail Gauntlets (14615) | 68.1 |  |  | 9.6 | 77.7 | 72.1 | 78.3 | 74.9 | 74.7 | 72.6 | 74.2 | top |  |
| 26 | Spiritcaller Grips (273933) | 77.7 |  |  |  | 77.7 | 73.6 | 77.4 | 72.7 | 72.2 | 71.1 | 73.3 | top |  |
| 27 | Stormshroud Gloves (21278) | 40.3 |  |  | 4.1 | 44.4 | 77.5 | 43.4 | 42.9 | 42.7 | 43.1 | 43.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 28 | Grimm's Packing Gloves (276395) | 40.7 |  |  |  | 40.7 | 76.5 | 39.2 | 36.1 | 35.1 | 34.5 | 36.8 | top |  |
| 29 | Quickdraw Gloves (18377) | 64.0 |  |  |  | 64.0 | 61.5 | 62.4 | 60.1 | 76.4 | 76.0 | 67.5 | top |  |
| 30 | Gloves of Flourishing Grace (278407) | 72.6 |  |  |  | 72.6 | 66.4 | 73.0 | 69.4 | 68.1 | 65.4 | 68.0 | top |  |
| 31 | Beaststalker's Gloves (16676) | 61.1 |  |  | 9.8 | 70.9 | 66.6 | 70.5 | 66.5 | 72.9 | 71.2 | 69.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Gauntlets of Deftness (22410) | 65.9 |  |  |  | 65.9 | 60.7 | 65.3 | 60.5 | 70.4 | 67.8 | 65.0 | guide |  |
| 47 | Savage Gladiator Grips (11730) | 64.3 |  |  |  | 64.3 | 60.1 | 64.1 | 59.6 | 63.6 | 61.7 | 61.6 | unvalued: set not in the sim |  |
| 54 | Shadowcraft Gloves (16712) | 49.2 |  |  | 6.3 | 55.6 | 52.2 | 55.1 | 53.3 | 60.1 | 57.4 | 55.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grasp of The Five Thunders (227014) | 52.1 |  |  | 7.4 | 59.4 | 57.2 | 59.2 | 54.8 | 54.0 | 54.0 | 55.5 | set partner |  |
| 81 | Magister's Gloves (16684) | 42.8 |  |  | 6.9 | 49.7 | 47.3 | 49.6 | 47.7 | 46.6 | 46.9 | 47.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Scalegut Clenchers (275616) | 48.1 |  |  |  | 48.1 | 45.2 | 47.7 | 42.4 | 47.7 | 44.6 | 44.8 | guide |  |
| 123 | Devout Gloves (16692) | 35.2 |  |  | 6.9 | 42.1 | 40.5 | 42.0 | 40.2 | 39.2 | 39.3 | 40.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Wildheart Gloves (16717) | 28.5 |  |  | 12.2 | 40.7 | 39.5 | 40.5 | 39.2 | 38.6 | 39.5 | 39.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Winterhide Cinch (278616) | 140.9 |  |  |  | 140.9 | 138.4 | 138.7 | 137.8 | 143.8 | 141.1 | 140.1 | top | yes |
| 2 | Wildkeeper's Cord (278204) | 75.7 |  |  |  | 75.7 | 128.0 | 73.6 | 69.7 | 67.9 | 69.4 | 71.5 | top |  |
| 3 | Waistband of Ala'ro (278320) | 91.0 |  |  |  | 91.0 | 123.3 | 89.1 | 83.7 | 82.4 | 83.3 | 85.7 | top |  |
| 4 | Girdle of The Five Thunders (227018) | 77.7 |  |  | 7.4 | 85.0 | 118.3 | 83.4 | 79.8 | 79.1 | 79.9 | 81.5 | top, current |  |
| 5 | Warbelt of the Wildlord (279497) | 102.6 |  |  |  | 102.6 | 96.4 | 102.1 | 97.7 | 103.7 | 100.1 | 100.1 | top |  |
| 6 | Clutch of Andros (13956) | 60.1 |  |  |  | 60.1 | 93.7 | 58.7 | 56.8 | 55.3 | 56.8 | 57.9 | top |  |
| 7 | Marksman's Girdle (22232) | 61.1 |  |  |  | 61.1 | 93.4 | 59.0 | 57.2 | 67.6 | 67.2 | 63.0 | top |  |
| 8 | Cord of Ancient Burden (278497) | 76.7 |  |  |  | 76.7 | 73.7 | 74.7 | 70.5 | 93.1 | 89.7 | 78.9 | top |  |
| 9 | Ban'thok Sash (11662) | 57.4 |  |  |  | 57.4 | 91.3 | 55.7 | 54.1 | 52.9 | 54.2 | 55.3 | top |  |
| 10 | Webwoven Sash (278659) | 54.5 |  |  |  | 54.5 | 89.8 | 52.6 | 50.3 | 48.9 | 49.4 | 51.2 | top |  |
| 11 | Girdle of Soothing Winds (278295) | 88.0 |  |  |  | 88.0 | 80.6 | 88.5 | 83.5 | 82.3 | 81.0 | 83.0 | top |  |
| 12 | Starcaller Cord (279489) | 88.4 |  |  |  | 88.4 | 83.2 | 87.9 | 82.1 | 81.4 | 80.9 | 83.4 | top |  |
| 13 | Belt of Endless Marches (278256) | 81.1 |  |  |  | 81.1 | 74.6 | 80.3 | 75.7 | 88.2 | 84.5 | 80.8 | top |  |
| 14 | Belt of Faded Steps (278416) | 86.5 |  |  |  | 86.5 | 79.9 | 87.0 | 82.5 | 82.0 | 79.1 | 81.5 | top |  |
| 15 | Moonsplitter Cord (278308) | 74.7 |  |  |  | 74.7 | 65.9 | 74.1 | 74.0 | 87.0 | 82.9 | 78.2 | top |  |
| 16 | Grovemender's Cinch (278392) | 81.4 |  |  |  | 81.4 | 74.3 | 81.7 | 77.5 | 76.7 | 75.9 | 77.3 | top |  |
| 17 | Bloodmail Belt (14614) | 68.4 |  |  | 9.6 | 77.9 | 73.3 | 77.6 | 74.3 | 80.1 | 77.7 | 76.7 | top |  |
| 18 | Cord of The Five Thunders (227008) | 72.0 |  |  | 7.4 | 79.3 | 73.0 | 79.7 | 75.8 | 75.2 | 74.0 | 75.5 | top |  |
| 19 | Stormseeker's Girdle (272399) | 77.2 |  |  |  | 77.2 | 72.3 | 77.0 | 72.3 | 71.1 | 71.7 | 73.2 | top |  |
| 20 | Belt of the Archmage (18405) | 74.4 |  |  |  | 74.4 | 67.3 | 74.5 | 73.0 | 71.9 | 71.0 | 72.1 | top |  |
| 21 | Defiler's Mail Girdle (20195) | 65.5 |  |  | 7.0 | 72.5 | 66.7 | 73.2 | 69.3 | 68.6 | 67.3 | 68.7 | top |  |
| 22 | Blackmaw Chain Belt (280067) | 60.9 |  |  |  | 60.9 | 57.9 | 59.4 | 55.3 | 70.9 | 69.3 | 63.4 | top, guide |  |
| 23 | Springtide Sash (279514) | 70.5 |  |  |  | 70.5 | 66.3 | 70.5 | 66.3 | 64.7 | 64.7 | 66.6 | top |  |
| 24 | Warpwood Binding (18393) | 65.9 |  |  |  | 65.9 | 59.0 | 66.0 | 62.9 | 69.2 | 66.2 | 64.6 | top, guide |  |
| 25 | Sash of The Five Thunders (227010) | 61.7 |  |  | 7.4 | 69.1 | 65.0 | 69.2 | 64.9 | 64.0 | 63.2 | 64.9 | top |  |
| 26 | Beaststalker's Belt (16680) | 57.5 |  |  | 9.8 | 67.3 | 63.6 | 67.0 | 64.3 | 69.0 | 67.7 | 66.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cord of Elements (16673) | 61.4 |  |  | 7.1 | 68.5 | 65.2 | 68.4 | 65.3 | 65.0 | 64.9 | 66.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Defiler's Chain Girdle (20150) | 56.8 |  |  | 7.0 | 63.9 | 59.4 | 64.4 | 61.6 | 61.9 | 58.7 | 60.1 | set partner |  |
| 32 | Defiler's Lizardhide Girdle (20171) | 59.5 |  |  | 2.8 | 62.3 | 56.6 | 62.9 | 60.2 | 59.5 | 58.5 | 59.5 | set partner |  |
| 35 | Frostwolf Mail Belt (19088) | 60.2 |  |  |  | 60.2 | 55.8 | 59.9 | 55.7 | 61.1 | 59.3 | 58.3 | guide |  |
| 38 | Shadowcraft Belt (16713) | 48.5 |  |  | 6.3 | 54.9 | 51.5 | 54.4 | 52.8 | 59.6 | 56.8 | 55.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Belt (16716) | 47.2 |  |  | 12.2 | 59.4 | 56.7 | 59.3 | 56.7 | 55.6 | 55.8 | 56.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Defiler's Leather Girdle (20190) | 50.9 |  |  | 7.0 | 57.9 | 53.6 | 58.4 | 56.8 | 57.1 | 54.1 | 55.2 | set partner |  |
| 43 | Magister's Belt (16685) | 51.3 |  |  | 6.9 | 58.2 | 54.6 | 58.1 | 56.5 | 55.5 | 56.0 | 56.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Belt (16702) | 48.2 |  |  | 6.9 | 55.1 | 52.3 | 54.9 | 52.8 | 51.9 | 51.8 | 52.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Scalegut Belt (275617) | 49.1 |  |  |  | 49.1 | 45.7 | 48.7 | 44.0 | 50.8 | 47.7 | 46.9 | guide |  |
| 66 | Devout Belt (16696) | 43.8 |  |  | 6.9 | 50.7 | 47.8 | 50.7 | 49.4 | 48.3 | 49.1 | 49.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 162.8 |  |  |  | 162.8 | 162.3 | 159.0 | 156.2 | 176.2 | 172.1 | 163.6 | top |  |
| 2 | Overgrowth Leggings (279516) | 122.6 |  |  |  | 122.6 | 153.1 | 120.6 | 112.5 | 110.9 | 111.7 | 115.0 | top |  |
| 3 | Outrider's Chain Leggings (22673) | 121.5 |  |  |  | 121.5 | 147.4 | 119.5 | 114.6 | 131.9 | 127.2 | 121.8 | top, current | yes |
| 4 | Wildweave Pants (278389) | 106.1 |  |  |  | 106.1 | 136.8 | 104.1 | 100.9 | 98.1 | 100.0 | 102.8 | top |  |
| 5 | Kilt of The Five Thunders (227005) | 96.5 |  |  | 7.4 | 103.9 | 136.2 | 102.0 | 95.9 | 94.7 | 96.4 | 98.4 | top |  |
| 6 | Spiritcaller Leggings (280954) | 119.3 |  |  | 10.6 | 129.9 | 122.4 | 129.3 | 122.9 | 128.9 | 125.9 | 126.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Leggings of Borrowed Flesh (278436) | 118.0 |  |  |  | 118.0 | 106.1 | 117.7 | 114.2 | 129.2 | 126.2 | 119.9 | top |  |
| 8 | Nightsaber Leggings (279488) | 95.3 |  |  |  | 95.3 | 125.6 | 93.0 | 87.9 | 100.4 | 96.3 | 93.7 | top |  |
| 9 | Outrider's Lizardhide Pants (22741) | 124.6 |  |  |  | 124.6 | 117.0 | 124.1 | 118.9 | 122.8 | 120.1 | 120.8 | top |  |
| 10 | Leggings of Ancient Council (278443) | 115.0 |  |  |  | 115.0 | 105.7 | 115.4 | 107.8 | 106.9 | 104.1 | 107.3 | top |  |
| 11 | Outrider's Mail Leggings (22676) | 114.3 |  |  |  | 114.3 | 106.6 | 114.9 | 107.7 | 106.7 | 104.3 | 107.4 | top |  |
| 12 | Kaldorei Resistance Leggings (278511) | 114.7 |  |  |  | 114.7 | 108.0 | 114.3 | 107.5 | 113.0 | 109.3 | 110.0 | top |  |
| 13 | Blademaster Leggings (12963) | 79.5 |  |  |  | 79.5 | 113.6 | 76.6 | 75.9 | 90.2 | 92.4 | 85.0 | top |  |
| 14 | Legguards of Bitter Cold (278611) | 112.6 |  |  |  | 112.6 | 104.9 | 113.1 | 107.5 | 107.3 | 104.1 | 106.8 | top |  |
| 15 | Legguards of the Chromatic Defier (12903) | 104.2 |  |  |  | 104.2 | 96.1 | 103.2 | 97.9 | 113.0 | 108.6 | 104.5 | top, guide |  |
| 16 | Spiritcaller Kilt (280960) | 102.6 |  |  | 8.4 | 111.1 | 105.2 | 110.5 | 102.4 | 101.3 | 101.0 | 104.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Prestor's Stride (278553) | 107.4 |  |  |  | 107.4 | 99.7 | 106.7 | 99.8 | 110.6 | 107.5 | 106.0 | top |  |
| 18 | Spiritcaller Leggings (273932) | 110.1 |  |  |  | 110.1 | 103.2 | 109.5 | 103.5 | 109.1 | 106.2 | 106.4 | top |  |
| 19 | Plaguehound Leggings (18736) | 79.2 |  |  |  | 79.2 | 109.5 | 76.8 | 74.8 | 89.4 | 86.9 | 81.6 | top |  |
| 20 | Leggings of Forgotten Duty (278248) | 99.1 |  |  |  | 99.1 | 100.8 | 96.4 | 89.8 | 107.2 | 104.8 | 96.8 | top |  |
| 21 | Outrider's Leather Pants (22740) | 98.4 |  |  |  | 98.4 | 88.9 | 98.1 | 92.5 | 106.1 | 99.3 | 96.5 | top |  |
| 22 | Beaststalker's Pants (16678) | 87.5 |  |  | 9.8 | 97.3 | 90.5 | 96.5 | 92.5 | 105.4 | 102.6 | 98.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Spiritcaller Kilt (276538) | 96.6 |  |  | 8.4 | 105.0 | 99.5 | 104.5 | 96.9 | 95.8 | 95.5 | 98.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Legplates of The Five Thunders (227020) | 97.3 |  |  | 7.4 | 104.6 | 99.5 | 104.4 | 98.2 | 97.6 | 96.5 | 99.0 | top |  |
| 25 | Spiritcaller Pants (280947) | 101.3 |  |  | 2.8 | 104.2 | 97.1 | 104.6 | 97.1 | 95.8 | 94.0 | 97.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 26 | Magister's Leggings (16687) | 66.8 |  |  | 6.9 | 73.8 | 104.0 | 72.3 | 70.0 | 68.3 | 69.6 | 70.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Miststalker Leggings (278414) | 102.7 |  |  |  | 102.7 | 93.2 | 102.5 | 100.7 | 99.6 | 100.7 | 100.9 | top |  |
| 28 | Cabochon-Stitched Leggings (278663) | 102.2 |  |  |  | 102.2 | 94.0 | 102.5 | 97.3 | 95.7 | 93.8 | 96.5 | top |  |
| 29 | Bloodmail Legguards (14612) | 93.0 |  |  | 9.6 | 102.5 | 96.7 | 102.2 | 96.7 | 102.3 | 99.7 | 99.4 | top |  |
| 31 | Leggings of Destruction (18524) | 97.7 |  |  |  | 97.7 | 89.2 | 97.8 | 91.3 | 97.6 | 93.6 | 93.4 | guide |  |
| 37 | Defias Enforcer's Legguards (276746) | 60.7 |  |  |  | 60.7 | 93.2 | 58.6 | 58.2 | 66.9 | 67.1 | 64.2 | unvalued: set not in the sim |  |
| 44 | Wildheart Kilt (16719) | 69.4 |  |  | 12.2 | 81.6 | 78.2 | 81.4 | 78.1 | 77.1 | 76.3 | 78.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Leggings of The Five Thunders (227012) | 73.8 |  |  | 7.4 | 81.1 | 77.8 | 80.9 | 74.1 | 73.2 | 73.1 | 75.2 | set partner |  |
| 49 | Savage Gladiator Leggings (11728) | 76.7 |  |  |  | 76.7 | 71.8 | 76.2 | 70.7 | 79.8 | 75.6 | 74.3 | unvalued: set not in the sim |  |
| 50 | Kilt of Elements (16668) | 72.6 |  |  | 7.1 | 79.7 | 76.2 | 79.3 | 74.0 | 73.5 | 74.1 | 75.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Tristam Legguards (12964) | 75.4 |  |  |  | 75.4 | 74.8 | 73.9 | 67.8 | 78.7 | 77.6 | 74.5 | guide |  |
| 55 | Shadowcraft Pants (16709) | 62.3 |  |  | 6.3 | 68.6 | 63.6 | 67.8 | 64.7 | 76.8 | 72.9 | 69.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Necropile Leggings (14632) | 64.2 |  |  | 8.8 | 73.0 | 69.6 | 72.8 | 68.8 | 67.1 | 66.2 | 68.5 | set partner |  |
| 95 | Dreadmist Leggings (16699) | 57.6 |  |  | 6.9 | 64.6 | 61.7 | 64.3 | 61.2 | 59.8 | 59.4 | 61.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Stormshroud Pants (15057) | 53.0 |  |  | 4.1 | 57.1 | 51.5 | 57.2 | 56.4 | 63.8 | 62.8 | 59.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 113 | Devout Skirt (16694) | 52.6 |  |  | 6.9 | 59.6 | 57.0 | 59.4 | 56.7 | 55.3 | 55.3 | 56.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1675 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 85.5 |  |  |  | 85.5 | 148.7 | 82.9 | 78.5 | 76.5 | 77.8 | 80.4 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 103.5 |  |  |  | 103.5 | 133.3 | 101.5 | 96.4 | 105.8 | 104.5 | 102.0 | top | yes |
| 3 | Bloodmail Boots (14616) | 79.7 |  |  | 9.6 | 89.3 | 121.8 | 87.6 | 83.9 | 87.3 | 87.2 | 87.0 | top, current |  |
| 4 | Ashleaf Treads (278409) | 77.3 |  |  |  | 77.3 | 116.3 | 74.8 | 70.8 | 79.2 | 78.3 | 75.2 | top |  |
| 5 | Greaves of Withering Despair (22240) | 66.8 |  |  |  | 66.8 | 100.6 | 65.2 | 61.1 | 60.2 | 61.6 | 63.1 | top |  |
| 6 | Windreaver Greaves (13967) | 67.4 |  |  |  | 67.4 | 99.2 | 65.3 | 63.0 | 72.8 | 72.6 | 68.6 | top |  |
| 7 | Kayser's Boots of Precision (22231) | 64.1 |  |  |  | 64.1 | 97.5 | 62.6 | 60.5 | 59.0 | 60.4 | 61.6 | top |  |
| 8 | Spiritcaller Treads (280953) | 85.6 |  |  | 10.6 | 96.1 | 91.7 | 95.8 | 90.5 | 90.1 | 88.8 | 91.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Pulsewalker Boots (278919) | 84.6 |  |  |  | 84.6 | 76.1 | 84.4 | 79.5 | 91.6 | 86.4 | 83.3 | top |  |
| 10 | Spiritcaller Boots (280959) | 78.5 |  |  | 8.4 | 86.9 | 82.5 | 86.3 | 80.1 | 79.4 | 79.1 | 81.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 11 | Phasewalkers (278301) | 84.9 |  |  |  | 84.9 | 79.4 | 84.0 | 80.2 | 80.3 | 81.6 | 82.5 | top |  |
| 12 | Stillwater Striders (278930) | 75.7 |  |  |  | 75.7 | 67.4 | 75.5 | 72.7 | 84.5 | 79.2 | 75.8 | top |  |
| 13 | Treads of The Five Thunders (227023) | 76.5 |  |  | 7.4 | 83.9 | 80.1 | 83.7 | 78.7 | 78.2 | 77.6 | 79.5 | top |  |
| 14 | Slippers of The Five Thunders (227007) | 75.8 |  |  | 7.4 | 83.1 | 79.0 | 82.7 | 77.4 | 76.4 | 76.7 | 78.5 | top |  |
| 15 | Spiritcaller Boots (276541) | 71.7 |  |  | 8.4 | 80.2 | 76.1 | 79.6 | 74.0 | 73.4 | 73.2 | 75.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Spiritcaller Treads (273935) | 78.5 |  |  |  | 78.5 | 74.5 | 78.2 | 73.2 | 72.8 | 71.7 | 74.0 | top |  |
| 17 | Foreststalker Treads (278480) | 71.0 |  |  |  | 71.0 | 63.7 | 71.0 | 67.4 | 76.1 | 71.0 | 69.4 | top |  |
| 18 | Beaststalker's Boots (16675) | 58.6 |  |  | 9.8 | 68.4 | 63.5 | 67.8 | 63.9 | 74.4 | 71.5 | 68.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Snowrunners (278656) | 74.1 |  |  |  | 74.1 | 70.0 | 73.7 | 67.5 | 66.7 | 66.3 | 68.6 | top |  |
| 20 | Defiler's Chain Greaves (20154) | 65.7 |  |  | 7.0 | 72.7 | 68.1 | 72.3 | 66.9 | 74.0 | 71.3 | 70.2 | top, guide |  |
| 21 | Defiler's Mail Greaves (20199) | 65.7 |  |  | 7.0 | 72.7 | 68.1 | 72.3 | 66.9 | 74.0 | 71.3 | 70.2 | top |  |
| 22 | Legionstriders (278266) | 73.8 |  |  |  | 73.8 | 70.7 | 73.8 | 67.2 | 66.7 | 63.8 | 66.9 | top |  |
| 23 | Drudge Boots (21532) | 69.2 |  |  |  | 69.2 | 64.5 | 68.7 | 64.9 | 73.3 | 68.9 | 68.0 | top |  |
| 24 | Shriekstep Slippers (278463) | 28.6 |  |  |  | 28.6 | 72.5 | 26.7 | 26.4 | 25.7 | 27.8 | 27.9 | top |  |
| 25 | Boots of Gentle Rain (279492) | 71.5 |  |  |  | 71.5 | 68.0 | 71.4 | 64.9 | 64.0 | 64.0 | 66.1 | top |  |
| 26 | Timmy's Galoshes (13402) | 67.5 |  |  |  | 67.5 | 62.2 | 67.0 | 62.5 | 71.2 | 68.8 | 66.4 | top, guide |  |
| 27 | Spiritcaller Greaves (280945) | 67.7 |  |  | 2.8 | 70.6 | 67.4 | 70.3 | 64.1 | 63.2 | 62.8 | 65.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Swiftdart Battleboots (13284) | 65.5 |  |  |  | 65.5 | 60.4 | 65.1 | 60.7 | 68.8 | 66.5 | 64.4 | guide |  |
| 32 | Greaves of The Five Thunders (227015) | 59.3 |  |  | 7.4 | 66.7 | 64.3 | 66.6 | 61.3 | 60.4 | 60.6 | 62.2 | set partner |  |
| 33 | Shadowcraft Boots (16711) | 51.7 |  |  | 6.3 | 58.0 | 64.6 | 57.0 | 54.9 | 65.2 | 62.6 | 59.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Defiler's Lizardhide Boots (20167) | 59.5 |  |  | 2.8 | 62.3 | 58.7 | 62.1 | 57.9 | 61.5 | 58.9 | 59.2 | set partner |  |
| 38 | Savage Gladiator Greaves (11731) | 59.1 |  |  |  | 59.1 | 55.2 | 58.6 | 54.6 | 62.3 | 59.1 | 57.7 | guide: set not in the sim |  |
| 42 | Defiler's Leather Boots (20186) | 52.8 |  |  | 7.0 | 59.9 | 56.6 | 59.5 | 55.6 | 61.5 | 58.1 | 57.6 | set partner |  |
| 53 | Necropile Boots (14631) | 49.0 |  |  | 8.8 | 57.7 | 55.1 | 57.5 | 54.5 | 53.5 | 52.8 | 54.5 | set partner |  |
| 66 | Boots of Elements (16670) | 44.5 |  |  | 7.1 | 51.7 | 48.9 | 51.0 | 48.2 | 52.8 | 52.5 | 50.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Magister's Boots (16682) | 44.1 |  |  | 6.9 | 51.0 | 48.5 | 50.8 | 49.1 | 48.0 | 48.4 | 49.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Boots (16715) | 38.4 |  |  | 12.2 | 50.6 | 49.0 | 50.5 | 47.5 | 46.7 | 46.5 | 47.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Sandals (16704) | 42.5 |  |  | 6.9 | 49.4 | 47.4 | 49.2 | 46.0 | 45.0 | 44.0 | 45.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Sandals (16691) | 35.6 |  |  | 6.9 | 42.5 | 40.9 | 42.4 | 40.4 | 39.4 | 39.3 | 40.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Defias Enforcer's Prowlers (287021) | 37.2 |  |  |  | 37.2 | 35.9 | 37.2 | 34.2 | 34.1 | 31.5 | 33.4 | unvalued: set not in the sim |  |
| 159 | Stormcloth Boots (10039) | 33.8 |  |  |  | 33.8 | 31.8 | 33.3 | 31.3 | 30.9 | 30.5 | 31.6 | unvalued: set not in the sim |  |

## finger (33 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Better Half (284716) | 117.2 |  |  |  | 117.2 | 119.8 | 114.8 | 116.3 | 116.5 | 114.7 | 116.0 | top, unvalued: set not in the sim | yes |
| 2 | Gloomrunner's Ring (278426) | 58.1 |  |  |  | 58.1 | 109.9 | 55.5 | 54.7 | 60.2 | 59.7 | 58.3 | top |  |
| 3 | Ring of Violet Diamonds (278921) | 109.0 |  |  |  | 109.0 | 109.9 | 106.5 | 109.2 | 109.6 | 109.3 | 109.5 | top | yes |
| 4 | Warden's Signet of Vigilance (275984) | 99.1 |  |  |  | 99.1 | 102.6 | 96.1 | 95.2 | 105.3 | 104.2 | 99.2 | top, guide |  |
| 5 | Watcher's Signet of Vigilance (275980) | 97.1 |  |  |  | 97.1 | 100.6 | 94.0 | 93.5 | 103.6 | 102.7 | 97.5 | top, guide |  |
| 6 | Tracker's Signet of Vigilance (275975) | 94.0 |  |  |  | 94.0 | 97.4 | 91.0 | 90.8 | 99.7 | 98.9 | 94.3 | top, guide |  |
| 7 | Initiate's Signet of Vigilance (275971) | 88.8 |  |  |  | 88.8 | 92.3 | 86.0 | 86.3 | 94.0 | 93.5 | 89.4 | top |  |
| 8 | Band of the Bound Wyrm (278395) | 49.8 |  |  |  | 49.8 | 91.9 | 47.7 | 46.1 | 45.0 | 45.6 | 47.2 | top |  |
| 9 | Warden's Signet of Ferocity (275981) | 49.4 |  |  |  | 49.4 | 84.6 | 47.9 | 47.3 | 46.7 | 45.5 | 47.1 | top |  |
| 10 | Don Julio's Band (19325) | 51.3 |  |  |  | 51.3 | 83.9 | 50.3 | 50.3 | 49.7 | 48.5 | 49.6 | top, current |  |
| 11 | Channeler's Ring (272406) | 48.1 |  |  |  | 48.1 | 82.0 | 46.4 | 46.8 | 45.7 | 48.1 | 48.1 | top |  |
| 12 | Watcher's Signet of Ferocity (275976) | 46.3 |  |  |  | 46.3 | 81.6 | 44.8 | 44.2 | 43.6 | 42.7 | 44.1 | top |  |
| 13 | Cutthroat's Signet (272408) | 45.8 |  |  |  | 45.8 | 79.4 | 43.9 | 43.7 | 50.0 | 49.2 | 47.0 | top, current |  |
| 14 | Tracker's Signet of Ferocity (275972) | 41.1 |  |  |  | 41.1 | 76.6 | 39.6 | 39.2 | 38.5 | 38.1 | 39.3 | top |  |
| 15 | Initiate's Signet of Ferocity (275968) | 38.0 |  |  |  | 38.0 | 73.6 | 36.5 | 36.1 | 35.5 | 35.2 | 36.3 | top |  |
| 16 | Rune Band of Wizardry (22339) | 37.2 |  |  |  | 37.2 | 72.4 | 35.4 | 34.9 | 34.2 | 35.3 | 36.0 | top |  |
| 17 | Venomvessel Ring (280015) | 32.1 |  |  |  | 32.1 | 72.0 | 30.4 | 29.4 | 28.4 | 29.0 | 30.2 | top |  |
| 18 | Ring of Demonic Guile (18314) | 35.3 |  |  |  | 35.3 | 70.6 | 34.0 | 34.1 | 33.1 | 35.4 | 35.3 | top |  |
| 19 | Blackstone Ring (17713) | 34.0 |  |  |  | 34.0 | 69.7 | 32.5 | 32.6 | 32.1 | 32.3 | 33.0 | top |  |
| 20 | Nighthunt Signet (278547) | 63.7 |  |  |  | 63.7 | 58.9 | 63.2 | 62.6 | 66.6 | 64.7 | 64.0 | top |  |
| 21 | Tarnished Elven Ring (18500) | 31.9 |  |  |  | 31.9 | 66.4 | 30.1 | 30.9 | 35.5 | 35.9 | 33.7 | top |  |
| 22 | Ring of Feral Hunger (279512) | 55.4 |  |  |  | 55.4 | 52.0 | 55.1 | 54.2 | 53.5 | 52.4 | 53.8 | top |  |
| 23 | Dragonslayer's Signet (18403) | 53.9 |  |  |  | 53.9 | 48.5 | 54.3 | 53.5 | 52.1 | 50.8 | 52.4 | top |  |
| 25 | Loop of Lingering Echoes (278433) | 47.9 |  |  |  | 47.9 | 42.8 | 48.4 | 50.0 | 49.9 | 47.9 | 47.8 | top |  |
| 26 | Ring of Root and Star (278506) | 42.3 |  |  |  | 42.3 | 40.3 | 41.6 | 40.4 | 48.8 | 46.4 | 43.0 | top |  |
| 27 | Nordrassil's Ward (279518) | 40.9 |  |  |  | 40.9 | 40.6 | 39.9 | 36.8 | 47.0 | 45.5 | 40.6 | top |  |
| 28 | Warden's Signet of Brilliance (275982) | 45.3 |  |  |  | 45.3 | 40.5 | 45.4 | 44.4 | 43.9 | 41.9 | 43.2 | top |  |
| 29 | Ring of Last Light (278311) | 43.7 |  |  |  | 43.7 | 39.4 | 44.2 | 44.3 | 44.2 | 41.3 | 42.5 | top |  |
| 30 | Signet of the Soulless Rider (284102) | 26.5 |  |  |  | 26.5 | 44.1 | 25.7 | 26.8 | 26.7 | 26.9 | 27.0 | unvalued: set not in the sim |  |
| 31 | Drakeclaw Band of Eluding (10795, suffix 1769) | 28.0 |  |  |  | 28.0 | 27.6 | 26.3 | 26.5 | 42.8 | 43.7 | 34.5 | top |  |
| 33 | Watcher's Signet of Brilliance (275977) | 41.3 |  |  |  | 41.3 | 36.7 | 41.5 | 40.8 | 40.3 | 38.5 | 39.5 | top |  |
| 34 | Myrmidon's Signet (2246) | 40.0 |  |  |  | 40.0 | 37.5 | 39.8 | 38.2 | 41.3 | 38.3 | 38.7 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 120.8 |  |  | 120.8 | 120.8 | 120.8 | 120.8 | 120.8 | 120.8 | 120.8 | top, current | yes |
| 2 | Adaptive Combat Assistant (272437) | 79.3 | 24.0 |  |  | 103.3 | 106.9 | 101.1 | 102.8 | 103.1 | 103.1 | 103.2 | top, current | yes |
| 3 | Prism of Duality (278304) | 20.8 |  |  |  | 20.8 | 64.5 | 19.0 | 19.6 | 19.1 | 20.9 | 20.9 | top |  |
| 4 | Smolderweb's Eye (13213) | 17.4 |  |  |  | 17.4 | 53.8 | 15.9 | 16.3 | 15.9 | 17.4 | 17.5 | top |  |
| 5 | Onyxia Blood Talisman (18406) | 34.8 |  |  |  | 34.8 | 35.6 | 32.8 | 31.9 | 48.0 | 52.3 | 43.4 | top |  |
| 6 | Rune of the Guard Captain (19120) | 19.5 |  |  |  | 19.5 | 44.7 | 18.5 | 19.2 | 19.0 | 19.6 | 19.6 | top |  |
| 7 | Heart of Wyrmthalak (22321) | 4.9 | 36.8 |  |  | 41.7 | 41.7 | 41.7 | 42.0 | 41.1 | 41.7 | 42.7 | top |  |
| 8 | Frostwolf Insignia Rank 6 (17909) | 23.9 |  |  |  | 23.9 | 25.5 | 22.0 | 21.7 | 35.9 | 38.5 | 30.9 | top, guide: unmodelled use |  |
| 9 | Second Wind (11819) | 4.9 | 29.9 |  |  | 34.8 | 34.4 | 34.7 | 34.8 | 34.7 | 34.8 | 34.8 | top |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 33.5 |  |  | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | top |  |
| 11 | Seed of Eternity (278208) | 21.1 |  |  |  | 21.1 | 21.7 | 19.8 | 18.6 | 31.3 | 31.2 | 23.4 | top |  |
| 12 | Defender's Grip Stabilizer (272440) | 14.2 |  |  |  | 14.2 | 15.5 | 12.6 | 12.9 | 29.8 | 31.0 | 19.6 | top, guide |  |
| 13 | Cannonball Runner (13382) | 8.7 |  |  |  | 8.7 | 26.9 | 7.9 | 8.2 | 7.9 | 8.7 | 8.7 | top, unvalued: unmodelled use |  |
| 14 | Hand of Justice (11815) | 6.3 | 19.5 |  |  | 25.8 | 25.5 | 25.8 | 26.2 | 26.2 | 25.8 | 25.8 | top |  |
| 15 | Scalding Flamehoof (280074) | 21.5 |  |  |  | 21.5 | 20.0 | 21.4 | 21.2 | 22.9 | 22.1 | 21.6 | top |  |
| 16 | Eye of the Beast (13968) | 16.4 | 2.9 |  |  | 19.4 | 16.2 | 19.9 | 20.5 | 20.5 | 19.3 | 19.3 | top |  |
| 17 | Smotts' Compass (4130) | 12.0 |  |  |  | 12.0 | 12.7 | 11.0 | 10.9 | 18.0 | 19.3 | 15.4 | top |  |
| 18 | Mark of Tyranny (13966) | 12.0 |  |  |  | 12.0 | 12.7 | 11.0 | 10.9 | 18.0 | 19.3 | 15.4 | top, guide |  |
| 19 | Frostwolf Insignia Rank 3 (17906) | 12.0 |  |  |  | 12.0 | 12.7 | 11.0 | 10.9 | 18.0 | 19.3 | 15.4 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 4 (17907) | 12.0 |  |  |  | 12.0 | 12.7 | 11.0 | 10.9 | 18.0 | 19.3 | 15.4 | top, unvalued: unmodelled use |  |
| 21 | Frostwolf Insignia Rank 5 (17908) | 12.0 |  |  |  | 12.0 | 12.7 | 11.0 | 10.9 | 18.0 | 19.3 | 15.4 | top, unvalued: unmodelled use |  |
| 22 | Arena Grand Master (19024) | 12.0 |  |  |  | 12.0 | 12.7 | 11.0 | 10.9 | 18.0 | 19.3 | 15.4 | top, unvalued: unmodelled use |  |
| 23 | The Lion Horn of Stormwind (14557) | 8.8 |  |  |  | 8.8 | 9.5 | 7.7 | 7.9 | 18.4 | 19.1 | 12.0 | top |  |
| 24 | Behemoth Bones (280065) | 17.9 |  |  |  | 17.9 | 17.0 | 17.9 | 18.8 | 19.1 | 17.9 | 17.9 | top |  |
| 25 | Bolt's Charged Eyeball (280032) | 0.0 | 18.4 |  |  | 18.4 | 18.4 | 18.4 | 18.4 | 18.4 | 18.4 | 18.4 | top |  |
| 26 | Royal Seal of Eldre'Thalas (18471) | 17.7 |  |  |  | 17.7 | 16.3 | 17.3 | 17.4 | 17.3 | 17.7 | 17.9 | top |  |
| 27 | Counterattack Lodestone (18537) | 15.8 |  |  |  | 15.8 | 15.0 | 15.8 | 16.6 | 16.8 | 15.8 | 15.8 | top |  |
| 28 | The Hanging Thread (278939) | 15.8 |  |  |  | 15.8 | 15.0 | 15.8 | 16.6 | 16.8 | 15.8 | 15.8 | top |  |
| 29 | Jewel of the Guard Captain (270225) | 16.1 |  |  |  | 16.1 | 13.9 | 16.1 | 16.5 | 16.5 | 16.1 | 16.0 | top |  |
| 38 | Vigilance Charm (18370) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | 12.0 | 12.2 | 11.7 | 11.8 | guide |  |
| 39 | Defiler's Talisman (20072) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | 10.4 | 10.0 | 8.8 | 10.1 | unvalued: unmodelled use |  |
| 43 | Defiler's Talisman (21115) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | 8.7 | 8.4 | 7.3 | 8.4 | unvalued: unmodelled use |  |
| 49 | Hyper-Radiant Flame Reflector (18638) | 6.8 |  |  |  | 6.8 | 6.8 | 6.8 | 7.3 | 5.9 | 6.8 | 8.2 | unvalued: unmodelled use |  |
| 50 | Infernal Lasso (219345) | 7.8 |  |  |  | 7.8 | 7.2 | 7.7 | 7.7 | 7.7 | 7.8 | 7.8 | unvalued: unmodelled use |  |
| 57 | Ankh of Life (1713) | 2.4 |  |  |  | 2.4 | 2.6 | 2.4 | 2.5 | 2.3 | 2.4 | 2.4 | unvalued: unmodelled use |  |
| 65 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | 0.2 | unvalued: unmodelled use |  |
| 67 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (32 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 686.6 |  |  | 686.6 | 686.6 | 686.6 | 686.6 | 686.6 | 686.6 | 686.6 | top, current | yes |
| 2 | Ironfoe (11684) | 0.0 | 118.7 | 179.6 |  | 298.4 | 298.4 | 298.4 | 298.4 | 298.4 | 298.4 | 298.4 | top, guide |  |
| 3 | Greenhammer (279261) | 41.2 |  | 203.1 |  | 244.2 | 278.8 | 242.5 | 241.5 | 244.7 | 244.1 | 243.6 | top, guide |  |
| 4 | Deathbringer (17068) | 0.0 | 21.6 | 245.0 |  | 266.6 | 266.6 | 266.6 | 266.6 | 266.6 | 266.6 | 266.6 | top |  |
| 5 | Deepscar Knucklebreaker (278555) | 30.9 |  | 226.2 |  | 257.1 | 254.7 | 257.3 | 256.3 | 256.0 | 253.4 | 254.8 | top |  |
| 6 | Dreadmire Hatchet (278227) | 25.7 |  | 226.3 |  | 252.0 | 251.0 | 252.0 | 250.8 | 250.6 | 248.7 | 250.2 | top |  |
| 7 | Eskhandar's Right Claw (18203) | 0.0 | 71.5 | 170.4 | 6.3 | 248.2 | 248.2 | 248.2 | 248.2 | 248.2 | 248.2 | 248.2 | top |  |
| 8 | Axe of the Deep Woods (811) | 0.0 | 42.1 | 181.8 |  | 223.9 | 223.9 | 223.9 | 223.9 | 223.9 | 223.9 | 223.9 | top |  |
| 9 | Stormwraith's Talon (278220) | 32.2 |  | 188.9 |  | 221.1 | 217.9 | 221.2 | 219.5 | 222.0 | 219.2 | 219.5 | top |  |
| 10 | Demon's Claw of Magic (15240, suffix 990634) | 74.7 |  | 140.1 |  | 214.7 | 208.7 | 213.4 | 213.8 | 212.8 | 214.7 | 214.7 | top |  |
| 10 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 76.1 |  | 140.1 |  | 216.1 | 210.3 | 214.8 | 214.3 | 213.3 | 214.4 | 215.0 | top |  |
| 11 | Bagh Nakh (250618) | 24.0 |  | 185.8 |  | 209.8 | 207.1 | 209.4 | 209.1 | 215.4 | 213.5 | 211.2 | top |  |
| 12 | Darkspear Skirmisher's Bludgeon (272091) | 19.0 |  | 192.4 |  | 211.3 | 210.7 | 211.3 | 209.8 | 209.4 | 207.7 | 209.1 | top |  |
| 13 | Mass of McGowan (13006) | 21.6 |  | 188.3 |  | 209.9 | 209.0 | 209.9 | 209.0 | 208.9 | 207.4 | 208.5 | top |  |
| 14 | Lightcrest Hammer (276419) | 0.0 | 58.6 | 149.6 |  | 208.2 | 208.2 | 208.2 | 208.2 | 208.2 | 208.2 | 208.2 | top |  |
| 15 | Frostbite (19103) | 17.1 |  | 189.9 |  | 207.0 | 206.2 | 207.0 | 207.9 | 208.2 | 207.5 | 207.6 | top |  |
| 16 | The Tangleclaw (278668) | 123.2 |  | 83.3 |  | 206.5 | 197.4 | 204.1 | 203.3 | 202.4 | 203.6 | 204.9 | top |  |
| 17 | Bandalar's Grasp (278209) | 105.4 |  | 100.7 |  | 206.1 | 198.6 | 203.8 | 203.0 | 201.9 | 202.9 | 204.1 | top |  |
| 18 | Beastbreaker (278222) | 16.6 |  | 182.8 |  | 199.3 | 198.7 | 199.3 | 198.8 | 198.7 | 197.4 | 198.1 | top |  |
| 19 | Bloody Claws of Attack (280068) | 12.4 |  | 182.8 |  | 195.2 | 193.4 | 195.5 | 196.0 | 196.1 | 195.2 | 195.2 | top |  |
| 20 | Bonechill Hammer (14487) | 0.0 | 36.4 | 158.6 |  | 195.0 | 195.0 | 195.0 | 195.0 | 195.0 | 195.0 | 195.0 | top |  |
| 39 | Demonfork (12621) | 0.0 |  | 172.4 |  | 172.4 | 172.4 | 172.4 | 172.4 | 172.4 | 172.4 | 172.4 | unvalued: unmodelled chance on hit |  |
| 40 | Hand of Edward the Odd (2243) | 110.6 | 2.5 | 58.3 |  | 171.4 | 162.9 | 169.3 | 170.0 | 168.6 | 171.4 | 171.3 | guide |  |
| 62 | Masterwork Stormhammer (12794) | 0.0 | 16.3 | 132.6 |  | 148.9 | 148.9 | 148.9 | 148.9 | 148.9 | 148.9 | 148.9 | guide |  |
| 70 | Serenity (12781) | 0.0 |  | 140.4 |  | 140.4 | 140.4 | 140.4 | 140.4 | 140.4 | 140.4 | 140.4 | unvalued: unmodelled chance on hit |  |
| 80 | Hurd Smasher (13198) | 0.0 |  | 126.2 |  | 126.2 | 126.2 | 126.2 | 126.2 | 126.2 | 126.2 | 126.2 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of the Damned (10804) | 2.2 |  | 108.1 |  | 110.3 | 110.5 | 110.1 | 110.1 | 112.7 | 112.9 | 111.2 | unvalued: unmodelled chance on hit |  |
| 100 | Fist of Stone (17733) | 12.2 |  | 99.0 |  | 111.2 | 110.9 | 111.1 | 109.6 | 109.2 | 108.1 | 109.2 | unvalued: unmodelled chance on hit |  |
| 108 | Fist of Stone (17943) | 2.4 |  | 98.3 |  | 100.7 | 100.6 | 100.7 | 100.1 | 100.2 | 100.2 | 100.3 | unvalued: unmodelled chance on hit |  |
| 140 | Keris of Zul'Serak (12582) | 0.0 | 8.4 | 30.0 |  | 38.5 | 38.5 | 38.5 | 38.5 | 38.5 | 38.5 | 38.5 | guide |  |
| 156 | Julie's Dagger (6660) | 0.0 |  | 13.8 |  | 13.8 | 13.8 | 13.8 | 13.8 | 13.8 | 13.8 | 13.8 | unvalued: unmodelled chance on hit |  |
| 162 | Enchanted Azsharite Felbane Dagger (10697) | 9.5 |  | -0.6 |  | 8.9 | 8.4 | 8.9 | 9.4 | 9.5 | 8.9 | 8.9 | unvalued: unmodelled use |  |

## offhand (44 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 206.7 |  |  |  | 206.7 | 218.5 | 205.6 | 170.4 | 175.1 | 199.8 | 208.8 | top, top shield | yes |
| 2 | Observer's Shield (18485) | 172.5 |  |  |  | 172.5 | 204.2 | 171.1 | 142.1 | 145.8 | 168.4 | 175.6 | top, top shield |  |
| 3 | Blackskull Shield (1169) | 191.4 |  |  |  | 191.4 | 192.1 | 189.3 | 164.5 | 169.0 | 185.3 | 191.5 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 189.5 |  |  |  | 189.5 | 182.1 | 189.8 | 154.8 | 160.2 | 181.9 | 191.2 | top, top shield, current |  |
| 5 | Barrow Bastion (278992) | 182.8 |  |  |  | 182.8 | 180.5 | 181.0 | 145.5 | 165.8 | 190.5 | 190.8 | top, top shield |  |
| 6 | Bulwark of Lost Seasons (278216) | 162.2 |  |  |  | 162.2 | 160.1 | 160.6 | 127.5 | 149.1 | 174.6 | 171.6 | top, top shield |  |
| 7 | The Immovable Object (19321) | 154.0 |  |  |  | 154.0 | 150.2 | 153.9 | 121.3 | 127.1 | 161.5 | 171.7 | top, top shield |  |
| 8 | Rhombeard Protector (13205) | 161.3 |  |  |  | 161.3 | 155.9 | 161.0 | 132.8 | 136.9 | 159.1 | 165.5 | top, top shield |  |
| 9 | Rattlecage Buckler (14528) | 158.9 |  |  |  | 158.9 | 154.0 | 158.8 | 129.1 | 133.4 | 155.0 | 162.3 | top, top shield |  |
| 10 | Crest of Supremacy (10835) | 155.7 |  |  |  | 155.7 | 151.0 | 154.8 | 128.4 | 142.1 | 160.7 | 161.7 | top, top shield |  |
| 11 | Skullflame Shield (1168) | 140.0 | 16.7 |  |  | 156.7 | 153.8 | 156.7 | 126.4 | 131.1 | 153.8 | 161.5 | top, top shield, guide |  |
| 12 | Raptorscale Bulwark (280014) | 153.8 |  |  |  | 153.8 | 150.4 | 153.1 | 123.8 | 133.6 | 156.7 | 161.4 | top |  |
| 13 | Intricately Runed Shield (18696) | 143.5 |  |  |  | 143.5 | 139.6 | 143.3 | 113.9 | 119.4 | 152.3 | 161.2 | top |  |
| 14 | Sacred Protector (16998) | 159.0 |  |  |  | 159.0 | 154.5 | 159.0 | 128.1 | 132.2 | 152.8 | 161.0 | top, top shield |  |
| 15 | Draconian Deflector (12602) | 151.2 |  |  |  | 151.2 | 149.1 | 149.9 | 120.2 | 137.6 | 160.3 | 159.6 | top, top shield |  |
| 16 | Masterwork Shield of the Falcon (10271, suffix 446) | 152.6 |  |  |  | 152.6 | 146.5 | 152.3 | 125.9 | 135.7 | 156.1 | 159.9 | top |  |
| 17 | Hyperion Shield of the Falcon (10367, suffix 446) | 152.6 |  |  |  | 152.6 | 146.5 | 152.3 | 125.9 | 135.7 | 156.1 | 159.9 | top |  |
| 18 | Exalted Shield of the Falcon (14982, suffix 446) | 152.6 |  |  |  | 152.6 | 146.5 | 152.3 | 125.9 | 135.7 | 156.1 | 159.9 | top, top shield |  |
| 19 | Draconian Aegis of the Legion (22336) | 154.8 |  |  |  | 154.8 | 150.4 | 154.4 | 124.4 | 129.3 | 151.1 | 158.6 | top |  |
| 20 | Triumphant Shield of the Falcon (15687, suffix 445) | 151.2 |  |  |  | 151.2 | 145.2 | 150.9 | 124.4 | 133.8 | 154.3 | 158.3 | top |  |
| 20 | Triumphant Shield of the Falcon (15687, suffix 444) | 151.1 |  |  |  | 151.1 | 145.1 | 150.7 | 124.3 | 134.2 | 154.6 | 158.4 | top |  |
| 20 | Triumphant Shield of the Sorcerer (15687, suffix 990403) | 151.2 |  |  |  | 151.2 | 146.3 | 151.0 | 123.3 | 127.3 | 148.3 | 155.3 | top |  |
| 21 | Dreadguard's Protector (18756) | 153.8 |  |  |  | 153.8 | 149.9 | 153.7 | 125.4 | 130.6 | 151.0 | 158.2 | top |  |
| 22 | Mercurial Guard of the Falcon (10158, suffix 446) | 150.8 |  |  |  | 150.8 | 144.8 | 150.5 | 124.5 | 134.2 | 154.1 | 157.8 | top |  |
| 23 | Demon Guard of the Falcon (10366, suffix 443) | 146.1 |  |  |  | 146.1 | 140.4 | 145.8 | 120.1 | 129.3 | 148.7 | 152.5 | top |  |
| 92 | Skull of Burning Shadows (13524) | 21.1 |  |  |  | 21.1 | 57.5 | 19.7 | 20.3 | 19.2 | 21.2 | 21.9 | top held |  |
| 93 | Cloud Stone (17737) | 26.4 |  |  |  | 26.4 | 54.5 | 25.2 | 25.5 | 24.8 | 26.4 | 26.4 | top held |  |
| 94 | Scepter of Interminable Focus (22329) | 39.2 |  |  |  | 39.2 | 53.4 | 39.0 | 39.9 | 39.1 | 39.2 | 39.2 | top held |  |
| 95 | Ancient Cornerstone Grimoire (17067) | 51.0 |  |  |  | 51.0 | 47.5 | 50.6 | 49.5 | 48.4 | 48.8 | 49.6 | top held, unvalued: unmodelled use |  |
| 96 | Despair's End (278405) | 45.3 |  |  |  | 45.3 | 42.3 | 45.1 | 43.0 | 41.9 | 41.3 | 42.8 | top held |  |
| 97 | Tome of Knowledge (13385) | 41.4 |  |  |  | 41.4 | 38.2 | 41.2 | 40.7 | 44.2 | 42.6 | 41.7 | top held |  |
| 98 | Obsidian Bauble (18316) | 37.0 |  |  |  | 37.0 | 33.1 | 37.0 | 37.3 | 36.8 | 37.0 | 36.9 | top held |  |
| 99 | Tome of the Lost (22253) | 36.7 |  |  |  | 36.7 | 34.2 | 36.3 | 35.2 | 34.5 | 34.4 | 35.3 | top held |  |
| 100 | High Councillor's Scepter of the Falcon (15941, suffix 444) | 31.6 |  |  |  | 31.6 | 28.3 | 31.3 | 31.6 | 36.7 | 36.0 | 33.6 | top held |  |
| 101 | Master's Rod of the Falcon (15942, suffix 444) | 31.6 |  |  |  | 31.6 | 28.3 | 31.3 | 31.6 | 36.7 | 36.0 | 33.6 | top held |  |
| 102 | Eternal Rod of the Falcon (15989, suffix 445) | 31.7 |  |  |  | 31.7 | 28.4 | 31.5 | 31.7 | 36.2 | 35.7 | 33.5 | top held |  |
| 102 | Eternal Rod of the Falcon (15989, suffix 444) | 31.6 |  |  |  | 31.6 | 28.3 | 31.3 | 31.6 | 36.7 | 36.0 | 33.6 | top held |  |
| 102 | Eternal Rod of the Sorcerer (15989, suffix 990403) | 31.7 |  |  |  | 31.7 | 29.5 | 31.7 | 30.6 | 29.8 | 29.8 | 30.5 | top held |  |
| 103 | Spellbound Tome (18695) | 36.7 |  |  |  | 36.7 | 34.1 | 36.6 | 35.6 | 34.9 | 34.9 | 35.7 | top held |  |
| 104 | Tome of the Darkspear Prophecy (272087) | 36.0 |  |  |  | 36.0 | 34.0 | 35.9 | 33.4 | 32.5 | 31.2 | 33.1 | top held |  |
| 106 | Astral Orb of the Falcon (15987, suffix 443) | 30.2 |  |  |  | 30.2 | 27.0 | 29.9 | 30.2 | 34.7 | 34.2 | 31.9 | top held |  |
| 108 | Book of the Dead (13353) | 33.6 |  |  |  | 33.6 | 31.6 | 33.6 | 32.4 | 31.3 | 31.3 | 32.1 | top held, unvalued: unmodelled use |  |
| 145 | Furbolg Medicine Pouch (16768) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | 8.7 | 8.4 | 7.3 | 8.4 | unvalued: unmodelled use |  |
| 158 | Lapidis Tankard of Tidesippe (4696) | -10.8 |  |  |  | -10.8 | -8.3 | -10.4 | -10.8 | -18.8 | -16.8 | -13.5 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 18.7 |  |  | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

