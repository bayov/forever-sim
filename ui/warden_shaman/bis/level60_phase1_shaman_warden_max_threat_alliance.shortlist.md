# Shortlist: shaman_warden_max_threat

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `197eba081534fd16020a`, in 5m52s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.5% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 50.0% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 47.6% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 35.9493, Crit 19.1316, Hit 18.2564, Parry 17.1119, Dodge 12.6484, SpellPenetration 2.8599
- below 8% hit: Hit 49.3703, Expertise 34.4153, Crit 19.2647, Parry 16.9461, Dodge 12.9422, SpellPenetration 2.7466
- above 8% hit: Expertise 35.8083, Crit 19.1151, Hit 18.0696, Parry 17.3414, Dodge 13.0532, SpellPenetration 2.8508
- below 440 Defense: Expertise 37.8115, Crit 21.1496, Hit 19.7133, Parry 15.7000, Dodge 11.5616, SpellPenetration 2.9371
- above 440 Defense: Expertise 37.5739, Crit 21.6642, Parry 21.0865, Hit 20.0997, Dodge 16.1727, SpellPenetration 2.8846
- below uncrushable: Expertise 35.7870, Parry 23.8579, Dodge 19.3964, Crit 19.3618, Hit 18.2457, Block 6.2576
- above uncrushable: Expertise 35.8175, Crit 19.3509, Hit 18.3547, Parry 17.8249, Dodge 13.3516, SpellPenetration 2.9050

## head (38 of 1921 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spiritcaller Headdress (280963) | 105.1 |  |  | 10.4 | 115.5 | 144.5 | 115.2 | 116.6 | 114.7 | 113.2 | 111.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 2 | Mask of the Unforgiven (13404) | 76.7 |  |  |  | 76.7 | 140.0 | 76.5 | 84.0 | 86.7 | 83.8 | 76.7 | top |  |
| 3 | Helm of the Murkwatch (278417) | 101.6 |  |  |  | 101.6 | 131.3 | 101.5 | 102.5 | 100.6 | 99.0 | 97.5 | top |  |
| 4 | Black Dragonscale Helm (252605) | 119.1 |  |  |  | 119.1 | 120.4 | 119.6 | 130.0 | 125.0 | 123.7 | 117.2 | top, current |  |
| 5 | Mask of Festering Madness (278237) | 85.1 |  |  |  | 85.1 | 124.6 | 85.3 | 98.7 | 93.3 | 93.3 | 82.9 | top |  |
| 6 | Coif of The Five Thunders (227002) | 108.7 |  |  | 7.5 | 116.2 | 114.4 | 116.1 | 117.8 | 116.3 | 114.1 | 113.3 | top |  |
| 7 | Spiritcaller Crown (280957) | 104.4 |  |  | 7.4 | 111.8 | 110.2 | 111.9 | 115.7 | 112.6 | 112.6 | 108.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Face of The Five Thunders (227021) | 105.3 |  |  | 7.5 | 112.8 | 111.4 | 112.9 | 115.4 | 114.1 | 111.1 | 110.0 | top |  |
| 9 | Blue Dragonscale Helm (252604) | 84.6 |  |  |  | 84.6 | 114.0 | 84.4 | 84.7 | 83.5 | 82.0 | 82.2 | top |  |
| 10 | Crown of the Crescent Hunt (278302) | 100.3 |  |  |  | 100.3 | 102.8 | 101.0 | 113.9 | 106.0 | 108.6 | 96.7 | top |  |
| 11 | Scarlet Executioner's Guise (284086) | 65.9 |  |  |  | 65.9 | 111.8 | 65.9 | 68.9 | 68.9 | 65.5 | 65.8 | top |  |
| 12 | Howling Peak Helm (279515) | 99.8 |  |  |  | 99.8 | 101.6 | 100.3 | 111.4 | 104.6 | 106.3 | 96.3 | top |  |
| 13 | Roostkeeper's Visage (278273) | 95.8 |  |  |  | 95.8 | 95.0 | 96.0 | 103.1 | 105.7 | 108.2 | 95.5 | top |  |
| 14 | Outlaw's Collar (279253) | 90.1 |  |  |  | 90.1 | 91.9 | 90.3 | 102.6 | 98.4 | 96.6 | 87.3 | top |  |
| 15 | Helmet of Ten Storms (16947) | 99.2 |  |  |  | 99.2 | 98.7 | 99.4 | 100.8 | 98.9 | 96.4 | 95.0 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Tempestwing Circlet (278280) | 94.5 |  |  |  | 94.5 | 93.9 | 94.6 | 98.5 | 98.2 | 94.3 | 92.9 | top |  |
| 17 | Backwood Helm (18421) | 87.5 |  |  |  | 87.5 | 89.1 | 88.0 | 97.3 | 92.7 | 91.9 | 84.8 | top, guide |  |
| 18 | Spiritcaller Helmet (280951) | 94.0 |  |  | 2.8 | 96.7 | 95.2 | 97.1 | 96.3 | 93.5 | 94.2 | 92.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 19 | Moon Guard Warhelm (278524) | 92.4 |  |  |  | 92.4 | 91.4 | 92.4 | 96.2 | 95.6 | 90.3 | 88.8 | top |  |
| 20 | Beaststalker's Cap (16677) | 78.3 |  |  | 9.2 | 87.5 | 88.9 | 87.9 | 96.0 | 90.6 | 92.0 | 84.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Braincage (12549) | 64.9 |  |  |  | 64.9 | 95.9 | 65.0 | 66.1 | 65.0 | 62.9 | 62.7 | top |  |
| 22 | Mask of the Dreadmother (278936) | 78.1 |  |  |  | 78.1 | 79.9 | 78.7 | 89.6 | 89.9 | 95.4 | 78.4 | top |  |
| 23 | Chief Architect's Monocle (11839) | 63.3 |  |  |  | 63.3 | 94.2 | 63.3 | 65.5 | 65.1 | 62.7 | 62.3 | top |  |
| 24 | Crown of The Five Thunders (227013) | 85.0 |  |  | 7.5 | 92.6 | 92.1 | 92.8 | 94.1 | 92.5 | 90.4 | 89.3 | top |  |
| 25 | Starsong Circlet (278457) | 91.1 |  |  |  | 91.1 | 88.6 | 91.0 | 91.5 | 89.9 | 90.3 | 88.4 | top |  |
| 26 | Cap of the Scarlet Savant (12752) | 86.1 |  |  |  | 86.1 | 86.1 | 86.1 | 91.1 | 91.1 | 86.0 | 84.5 | top |  |
| 30 | Coif of Elements (16667) | 79.6 |  |  | 7.2 | 86.8 | 85.7 | 87.0 | 86.9 | 85.0 | 84.7 | 83.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Dinofrill Casque (280019) | 76.9 |  |  |  | 76.9 | 78.3 | 77.1 | 85.9 | 81.8 | 80.8 | 73.4 | guide |  |
| 33 | Helm of Narv (2245) | 77.4 |  |  |  | 77.4 | 78.4 | 77.7 | 85.6 | 80.7 | 81.4 | 73.1 | guide |  |
| 40 | Defias Enforcer's Mask (287019) | 73.4 |  |  |  | 73.4 | 71.3 | 73.3 | 76.2 | 75.3 | 72.5 | 71.0 | unvalued: set not in the sim |  |
| 41 | Shadowcraft Cap (16707) | 60.2 |  |  | 6.6 | 66.8 | 68.3 | 67.3 | 76.0 | 71.3 | 72.9 | 64.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Crown (16686) | 64.1 |  |  | 7.1 | 71.1 | 70.1 | 71.3 | 71.8 | 70.9 | 70.5 | 69.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Wildheart Cowl (16720) | 58.6 |  |  | 12.5 | 71.0 | 70.5 | 71.4 | 71.6 | 70.3 | 70.0 | 69.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Mask (16698) | 63.1 |  |  | 7.1 | 70.2 | 69.3 | 70.4 | 70.8 | 69.6 | 69.6 | 68.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Savage Gladiator Helm (11729) | 60.1 |  |  |  | 60.1 | 60.7 | 60.3 | 65.6 | 62.0 | 62.5 | 56.6 | guide: set not in the sim |  |
| 66 | Devout Crown (16693) | 56.8 |  |  | 7.1 | 63.8 | 63.4 | 64.2 | 64.6 | 63.4 | 63.3 | 62.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Twilight Cultist Cowl (20408) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | 3.0 | 2.8 | 2.8 | 2.8 | unvalued: set not in the sim |  |
| 180 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 616 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 58.1 |  |  |  | 58.1 | 89.8 | 58.0 | 63.8 | 62.7 | 59.2 | 56.0 | top |  |
| 2 | Star of Mystaria (12103) | 40.1 |  |  |  | 40.1 | 80.6 | 40.0 | 42.5 | 42.6 | 40.1 | 39.8 | top |  |
| 3 | Skywarden Pendant (278298) | 44.3 |  |  |  | 44.3 | 76.4 | 44.3 | 51.7 | 49.6 | 48.8 | 43.9 | top |  |
| 4 | Horn of Ve'han (275736) | 34.9 |  |  |  | 34.9 | 76.1 | 34.9 | 39.2 | 41.4 | 41.5 | 35.6 | top |  |
| 5 | Nacreous Shell Necklace (22403) | 43.5 |  |  |  | 43.5 | 74.0 | 43.3 | 45.2 | 45.3 | 43.5 | 43.1 | top |  |
| 6 | Great Bear's Mark (278323) | 64.9 |  |  |  | 64.9 | 63.6 | 64.9 | 69.9 | 71.4 | 71.7 | 65.4 | top, current |  |
| 7 | Gorget of Remorse (278475) | 56.4 |  |  |  | 56.4 | 70.6 | 56.3 | 59.4 | 59.4 | 56.9 | 56.0 | top |  |
| 8 | Beads of Ogre Might (22150) | 36.4 |  |  |  | 36.4 | 67.0 | 36.2 | 38.7 | 39.1 | 36.5 | 36.0 | top |  |
| 9 | King's Covenant (278495) | 49.5 |  |  |  | 49.5 | 66.5 | 49.3 | 50.1 | 50.1 | 49.4 | 49.5 | top |  |
| 10 | Pendant of Celerity (22340) | 32.5 |  |  |  | 32.5 | 64.4 | 32.5 | 38.3 | 36.9 | 35.9 | 32.8 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 29.1 |  |  |  | 29.1 | 60.3 | 29.0 | 31.0 | 31.0 | 29.2 | 28.3 | top |  |
| 12 | Sentimental Locket (276740) | 26.4 |  |  |  | 26.4 | 57.2 | 26.2 | 28.3 | 28.8 | 26.6 | 26.8 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 46.2 |  |  |  | 46.2 | 47.3 | 46.5 | 55.4 | 51.9 | 53.1 | 46.2 | top, guide |  |
| 14 | Eskhandar's Collar (18205) | 42.2 |  |  | 5.9 | 48.1 | 48.5 | 48.5 | 49.5 | 54.4 | 55.2 | 48.1 | top |  |
| 15 | Shockseed Amulet (278546) | 51.4 |  |  |  | 51.4 | 51.1 | 51.5 | 54.4 | 54.4 | 51.9 | 50.9 | top |  |
| 16 | Oath of Elune (278538) | 39.1 |  |  |  | 39.1 | 39.8 | 39.8 | 41.1 | 47.4 | 52.8 | 40.1 | top |  |
| 17 | Talisman of Evasion (13177) | 28.6 |  |  |  | 28.6 | 30.4 | 29.4 | 33.4 | 38.8 | 45.8 | 30.9 | top, guide |  |
| 18 | Lady Maye's Pendant (14558) | 44.9 |  |  |  | 44.9 | 44.0 | 45.0 | 45.5 | 45.1 | 44.9 | 44.2 | top |  |
| 19 | Riptide Pendant (278933) | 41.7 |  |  |  | 41.7 | 41.3 | 41.7 | 44.8 | 45.3 | 42.4 | 41.7 | top |  |
| 20 | Seed of Unreason (278271) | 40.2 |  |  |  | 40.2 | 39.8 | 40.4 | 43.2 | 43.7 | 40.5 | 40.5 | top |  |
| 21 | Evil Eye Pendant (18381) | 26.7 |  |  |  | 26.7 | 28.9 | 27.2 | 36.0 | 35.9 | 40.9 | 28.7 | top, guide |  |
| 22 | Verek's Collar (11755) | 27.1 |  |  |  | 27.1 | 27.6 | 27.6 | 27.8 | 33.5 | 38.0 | 28.3 | top, guide |  |
| 23 | Artifact Seeker's Pendant (277202) | 32.3 |  |  |  | 32.3 | 32.6 | 32.5 | 36.8 | 35.2 | 35.5 | 31.8 | top |  |
| 24 | Mark of Fordring (15411) | 33.2 |  |  |  | 33.2 | 32.8 | 33.1 | 35.8 | 36.5 | 33.4 | 33.4 | top |  |
| 25 | Whisperchain Amulet (278453) | 33.4 |  |  |  | 33.4 | 33.1 | 33.4 | 35.6 | 35.9 | 33.7 | 33.0 | top |  |
| 26 | Emberfury Talisman (12929) | 34.3 |  |  |  | 34.3 | 34.0 | 34.2 | 35.7 | 35.6 | 33.5 | 32.6 | top |  |
| 29 | Beads of Ogre Mojo (22149) | 34.8 |  |  |  | 34.8 | 33.9 | 34.8 | 35.1 | 34.7 | 34.8 | 34.3 | top |  |
| 31 | Jeweled Amulet of Cainwyn (1443) | 33.1 |  |  |  | 33.1 | 32.6 | 33.3 | 33.5 | 33.0 | 32.9 | 33.1 | top |  |
| 89 | Lei of Lilies (1315) | 10.3 |  |  |  | 10.3 | 10.5 | 10.5 | 10.7 | 10.2 | 10.4 | 9.6 | unvalued: unmodelled use |  |

## shoulder (39 of 1631 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of the Hollow God (278431) | 96.0 |  |  |  | 96.0 | 141.7 | 95.8 | 97.8 | 96.6 | 93.6 | 92.7 | top |  |
| 2 | Spaulders of the King's Hunt (278410) | 89.2 |  |  |  | 89.2 | 121.4 | 89.4 | 96.5 | 92.5 | 91.6 | 85.9 | top |  |
| 3 | Pauldrons of The Five Thunders (227003) | 76.8 |  |  | 7.5 | 84.3 | 114.1 | 84.1 | 84.9 | 83.7 | 82.1 | 81.4 | top |  |
| 4 | Auroral Epaulets (278607) | 80.9 |  |  |  | 80.9 | 110.2 | 80.7 | 81.8 | 81.2 | 79.6 | 79.9 | top |  |
| 5 | Spaulders of Lost Paths (278421) | 76.2 |  |  |  | 76.2 | 109.0 | 76.7 | 84.4 | 85.2 | 88.0 | 75.0 | top |  |
| 6 | Dreamless Sky Epaulets (278441) | 76.7 |  |  |  | 76.7 | 106.4 | 76.5 | 78.4 | 77.9 | 76.1 | 75.3 | top |  |
| 7 | Spaulders of The Five Thunders (227019) | 94.0 |  |  | 7.5 | 101.5 | 98.9 | 101.3 | 103.3 | 101.7 | 99.4 | 98.7 | top |  |
| 8 | Truestrike Shoulders (12927) | 54.5 |  |  |  | 54.5 | 100.6 | 54.2 | 57.1 | 57.1 | 53.5 | 52.9 | top |  |
| 9 | Twin Fang Mantle (278660) | 84.3 |  |  |  | 84.3 | 100.1 | 84.5 | 92.4 | 89.2 | 88.5 | 82.7 | top |  |
| 10 | Highlander's Chain Pauldrons (20055) | 82.1 |  |  | 6.6 | 88.6 | 90.0 | 89.0 | 97.1 | 91.8 | 93.0 | 85.3 | top |  |
| 11 | Theramore Epaulets (271956) | 82.8 |  |  |  | 82.8 | 85.0 | 83.2 | 95.7 | 90.0 | 89.9 | 80.2 | top | yes |
| 12 | Hermit's Pauldron (275737) | 54.2 |  |  |  | 54.2 | 94.4 | 54.2 | 55.7 | 55.1 | 52.1 | 52.3 | top |  |
| 13 | Spiritcaller Mantle (280962) | 82.5 |  |  | 10.4 | 92.8 | 92.0 | 92.8 | 94.3 | 93.1 | 90.7 | 89.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 14 | Highlander's Mail Pauldrons (20056) | 82.5 |  |  | 2.3 | 84.8 | 85.2 | 85.2 | 89.8 | 86.1 | 86.1 | 81.7 | top |  |
| 15 | Theramore Pauldrons (271955) | 74.3 |  |  |  | 74.3 | 76.5 | 74.7 | 87.9 | 82.7 | 82.7 | 72.9 | top |  |
| 16 | Spiritcaller Mantle (276540) | 75.4 |  |  | 10.4 | 85.8 | 85.0 | 85.7 | 87.3 | 86.1 | 83.8 | 82.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Savage Gladiator Shoulders (277117) | 56.2 |  |  |  | 56.2 | 86.8 | 56.0 | 57.8 | 57.1 | 54.7 | 53.6 | top, unvalued: set not in the sim |  |
| 18 | Wyrmhide Spaulders (12082) | 39.7 |  |  |  | 39.7 | 86.2 | 39.4 | 41.7 | 42.0 | 38.8 | 39.0 | top |  |
| 19 | Spiritcaller Spaulders (280956) | 77.5 |  |  | 7.4 | 85.0 | 83.4 | 84.9 | 85.3 | 83.7 | 83.1 | 81.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Highlander's Lizardhide Shoulders (20060) | 76.2 |  |  | 2.3 | 78.5 | 78.7 | 78.7 | 84.3 | 80.9 | 80.6 | 75.5 | top |  |
| 21 | Death's Clutch (14503) | 65.2 |  |  |  | 65.2 | 84.1 | 65.3 | 71.1 | 68.8 | 67.9 | 64.0 | top |  |
| 22 | Soulstealer Mantle (13374) | 52.5 |  |  |  | 52.5 | 83.4 | 52.5 | 54.3 | 54.2 | 51.9 | 52.1 | top |  |
| 23 | Highlander's Leather Shoulders (20059) | 67.9 |  |  | 6.6 | 74.5 | 75.3 | 74.8 | 82.6 | 78.2 | 78.8 | 71.6 | top |  |
| 24 | Skyhowl Spaulder (278959) | 80.4 |  |  |  | 80.4 | 78.0 | 80.3 | 79.3 | 77.6 | 78.2 | 78.2 | top |  |
| 25 | Theramore Shoulderguards (272957) | 78.8 |  |  |  | 78.8 | 77.5 | 78.8 | 78.3 | 76.5 | 76.2 | 75.5 | top |  |
| 26 | Spaulders of Containment (287022) | 70.9 |  |  |  | 70.9 | 68.9 | 70.7 | 72.9 | 71.6 | 69.3 | 68.3 | top |  |
| 27 | Bone Golem Shoulders (18686) | 64.9 |  |  |  | 64.9 | 66.3 | 65.3 | 72.7 | 67.9 | 69.2 | 62.5 | guide |  |
| 32 | Beaststalker's Mantle (16679) | 53.3 |  |  | 9.2 | 62.5 | 63.4 | 62.8 | 67.0 | 63.5 | 64.3 | 59.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Pauldrons of Elements (16669) | 58.0 |  |  | 7.2 | 65.2 | 64.7 | 65.3 | 65.5 | 63.8 | 63.4 | 62.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Spiritcaller Epaulets (280944) | 61.9 |  |  | 2.8 | 64.6 | 64.1 | 64.8 | 64.2 | 62.2 | 62.2 | 61.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 37 | Shadowcraft Spaulders (16708) | 48.4 |  |  | 6.6 | 55.0 | 62.9 | 55.2 | 64.6 | 60.1 | 61.5 | 53.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Wildheart Spaulders (16718) | 47.0 |  |  | 12.5 | 59.4 | 58.9 | 59.6 | 59.6 | 58.5 | 58.4 | 57.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Mantle of The Five Thunders (227011) | 51.2 |  |  | 7.5 | 58.7 | 58.3 | 58.9 | 58.2 | 56.4 | 56.5 | 55.7 | set partner |  |
| 58 | Stormshroud Shoulders (15058) | 47.3 |  |  | 2.4 | 49.7 | 50.1 | 50.1 | 50.5 | 55.0 | 55.8 | 48.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 63 | Magister's Mantle (16689) | 46.5 |  |  | 7.1 | 53.6 | 52.9 | 53.7 | 54.0 | 53.3 | 53.0 | 52.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Mantle (16701) | 45.6 |  |  | 7.1 | 52.7 | 51.8 | 52.7 | 53.1 | 52.3 | 52.2 | 51.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Mantle (16695) | 41.4 |  |  | 7.1 | 48.5 | 48.1 | 48.7 | 48.9 | 48.1 | 47.9 | 47.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Defias Enforcer's Shoulderpads (276741) | 40.3 |  |  |  | 40.3 | 39.8 | 40.3 | 42.0 | 41.7 | 39.6 | 38.6 | unvalued: set not in the sim |  |
| 172 | Twilight Cultist Mantle (20406) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 2.8 | 2.6 | 2.6 | 2.6 | unvalued: set not in the sim |  |

## back (32 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 61.8 |  |  |  | 61.8 | 94.8 | 61.5 | 63.4 | 63.3 | 61.4 | 60.8 | top |  |
| 2 | Eskhandar's Pelt (18204) | 51.1 |  |  | 5.9 | 57.1 | 88.3 | 56.9 | 60.9 | 61.3 | 57.0 | 56.0 | top |  |
| 3 | Cloak of the Unerring (278412) | 57.3 |  |  |  | 57.3 | 88.3 | 57.2 | 62.8 | 61.7 | 59.8 | 56.8 | top |  |
| 4 | Arcanoweave Cloak (272411) | 47.6 |  |  |  | 47.6 | 77.6 | 47.3 | 48.7 | 48.7 | 47.1 | 47.3 | top |  |
| 5 | Decayer's Drape (278270) | 46.8 |  |  |  | 46.8 | 77.1 | 46.6 | 48.9 | 48.6 | 46.9 | 46.3 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 66.7 |  |  |  | 66.7 | 65.7 | 66.8 | 72.2 | 74.2 | 75.6 | 67.2 | top, current |  |
| 7 | Howler's Furs (272414) | 41.7 |  |  |  | 41.7 | 72.2 | 41.5 | 43.9 | 44.1 | 41.4 | 40.9 | top |  |
| 8 | Stalwart Cloak (272415) | 35.2 |  |  |  | 35.2 | 66.3 | 35.0 | 36.7 | 36.3 | 34.3 | 33.4 | top |  |
| 9 | Omenfur Pelt (278962) | 49.3 |  |  |  | 49.3 | 66.3 | 49.5 | 58.2 | 54.7 | 55.2 | 48.2 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 55.5 |  |  |  | 55.5 | 55.8 | 55.8 | 61.4 | 59.0 | 59.2 | 54.8 | top |  |
| 11 | Shifting Cloak (18511) | 45.4 |  |  |  | 45.4 | 47.0 | 46.0 | 51.7 | 53.0 | 57.6 | 45.4 | top, guide |  |
| 12 | Cloak of Flames (3475) | 24.2 |  |  |  | 24.2 | 55.3 | 24.0 | 24.7 | 24.4 | 22.7 | 22.5 | top |  |
| 13 | Sapphiron Drape (17078) | 50.0 |  |  |  | 50.0 | 48.9 | 50.0 | 51.0 | 50.7 | 49.7 | 49.1 | top |  |
| 14 | Phantom Commander Cloak (278259) | 39.4 |  |  |  | 39.4 | 40.9 | 39.7 | 49.0 | 44.9 | 46.5 | 39.3 | top |  |
| 15 | Drape of the Black Thorn (278215) | 42.7 |  |  |  | 42.7 | 42.5 | 42.6 | 45.4 | 45.5 | 42.7 | 41.3 | top |  |
| 16 | Windserpent Scaled Cloak (284866) | 25.1 |  |  |  | 25.1 | 41.5 | 25.2 | 30.1 | 28.3 | 28.3 | 25.1 | top |  |
| 17 | Cape of the Black Baron (13340) | 34.5 |  |  |  | 34.5 | 35.3 | 34.8 | 41.4 | 38.6 | 39.3 | 34.4 | top |  |
| 18 | Cloak of the Honor Guard (20073) | 36.3 |  |  |  | 36.3 | 36.0 | 36.3 | 39.4 | 38.3 | 37.7 | 35.2 | top |  |
| 19 | Cloak of the Tidemistress (276737) | 23.8 |  |  |  | 23.8 | 39.4 | 23.7 | 24.6 | 24.2 | 23.2 | 22.3 | top |  |
| 20 | Shadow Prowler's Cloak (22269) | 31.9 |  |  |  | 31.9 | 33.1 | 32.1 | 39.0 | 35.7 | 37.0 | 31.1 | top |  |
| 21 | Stoneskin Gargoyle Cape (13397) | 34.9 |  |  |  | 34.9 | 35.2 | 35.0 | 38.9 | 36.9 | 37.2 | 33.6 | top, guide |  |
| 22 | Heliotrope Cloak (18496) | 35.4 |  |  |  | 35.4 | 35.4 | 35.5 | 37.5 | 37.8 | 35.3 | 35.3 | top |  |
| 23 | Tattered Kirin Tor Cloak (286994) | 21.7 |  |  |  | 21.7 | 37.1 | 21.6 | 22.5 | 22.5 | 21.4 | 21.5 | top |  |
| 24 | Hide of the Wild (18510) | 36.2 |  |  |  | 36.2 | 35.2 | 36.2 | 36.2 | 35.7 | 35.8 | 35.3 | top |  |
| 25 | Pale Moon Cloak (18734) | 27.2 |  |  |  | 27.2 | 36.1 | 27.1 | 28.4 | 28.2 | 27.2 | 26.4 | top |  |
| 26 | Fel Cape (279269) | 33.6 |  |  |  | 33.6 | 33.8 | 33.6 | 36.0 | 36.0 | 33.6 | 32.4 | top |  |
| 28 | Shroud of Arcane Mastery (22330) | 35.2 |  |  |  | 35.2 | 34.6 | 35.2 | 35.9 | 35.2 | 35.1 | 34.3 | top |  |
| 30 | Chromatic Cloak (18509) | 34.7 |  |  |  | 34.7 | 34.9 | 34.7 | 35.7 | 35.0 | 32.8 | 31.6 | top |  |
| 36 | Shroud of the Exile (15421) | 34.7 |  |  |  | 34.7 | 33.9 | 34.8 | 34.8 | 34.1 | 34.3 | 33.8 | top |  |
| 63 | The Emperor's New Cape (11930) | 25.6 |  |  |  | 25.6 | 26.2 | 25.7 | 29.4 | 27.5 | 28.1 | 24.3 | guide |  |
| 77 | Redoubt Cloak (18495) | 18.8 |  |  |  | 18.8 | 19.8 | 19.0 | 21.9 | 24.1 | 27.6 | 19.2 | guide |  |
| 78 | Horseman's Unyielding Shroud (284100) | 26.5 |  |  |  | 26.5 | 26.0 | 26.5 | 27.4 | 27.2 | 26.3 | 25.3 | unvalued: set not in the sim |  |

## chest (35 of 2520 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 111.0 |  |  |  | 111.0 | 175.1 | 111.1 | 127.9 | 121.7 | 121.0 | 110.4 | top |  |
| 2 | Wildfang Chainmail (278544) | 118.5 |  |  |  | 118.5 | 151.1 | 118.8 | 129.6 | 123.6 | 123.1 | 114.4 | top |  |
| 3 | Breastplate of Bloodthirst (12757) | 104.3 |  |  |  | 104.3 | 136.9 | 104.5 | 119.2 | 113.5 | 113.3 | 102.5 | top |  |
| 4 | Dawn Armor (252483) | 99.9 |  |  |  | 99.9 | 134.1 | 100.3 | 118.7 | 112.2 | 111.3 | 99.3 | top |  |
| 5 | Furbolg Rib Protector (280084) | 84.7 |  |  |  | 84.7 | 132.9 | 84.7 | 94.7 | 90.1 | 88.9 | 81.5 | top, guide |  |
| 6 | Onyxia Scale Breastplate (15141) | 124.3 |  |  |  | 124.3 | 124.9 | 124.7 | 131.5 | 126.0 | 124.4 | 118.2 | top, current |  |
| 7 | Cuirass of the Broken Oath (278275) | 118.2 |  |  |  | 118.2 | 120.2 | 118.7 | 131.1 | 124.7 | 124.1 | 114.0 | top |  |
| 8 | Chain of the Dark Elder (278314) | 122.8 |  |  |  | 122.8 | 121.7 | 123.0 | 130.9 | 125.9 | 126.6 | 120.7 | top |  |
| 9 | Robes of Dark Summons (280057) | 68.2 |  |  |  | 68.2 | 122.9 | 67.7 | 70.5 | 70.5 | 67.6 | 66.8 | top |  |
| 10 | Chain of The Five Thunders (227024) | 112.1 |  |  | 7.5 | 119.6 | 117.8 | 119.6 | 121.6 | 120.2 | 117.3 | 116.2 | top |  |
| 11 | Tunic of the Restless (278449) | 87.7 |  |  |  | 87.7 | 121.1 | 87.9 | 102.1 | 96.0 | 96.5 | 85.2 | top |  |
| 12 | Ritualforged Breastplate (280210) | 108.5 |  |  |  | 108.5 | 107.8 | 108.7 | 116.4 | 111.2 | 112.5 | 104.8 | top |  |
| 13 | Spiritcaller Embrace (280961) | 100.6 |  |  | 10.4 | 111.0 | 109.9 | 111.1 | 112.0 | 109.9 | 108.0 | 106.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 14 | Vest of the Lightless Sky (278509) | 99.0 |  |  |  | 99.0 | 99.5 | 99.3 | 110.1 | 106.5 | 104.7 | 97.2 | top |  |
| 15 | Spiritcaller Armor (280955) | 102.0 |  |  | 7.4 | 109.5 | 107.6 | 109.5 | 110.1 | 107.9 | 106.9 | 105.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Chain (11726) | 99.9 |  |  |  | 99.9 | 100.5 | 100.1 | 109.1 | 105.8 | 102.8 | 96.9 | top, guide: set not in the sim |  |
| 17 | Starshaper Vestments (278307) | 106.2 |  |  |  | 106.2 | 104.8 | 106.2 | 108.6 | 107.5 | 104.9 | 103.5 | top |  |
| 18 | Beaststalker's Tunic (16674) | 89.9 |  |  | 9.2 | 99.1 | 100.3 | 99.5 | 108.0 | 102.4 | 103.6 | 95.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Ogre Forged Hauberk (18530) | 96.9 |  |  |  | 96.9 | 98.1 | 97.2 | 107.3 | 102.5 | 101.4 | 94.0 | top, guide |  |
| 20 | Breastplate of the Drowned Moon (278931) | 107.1 |  |  |  | 107.1 | 105.2 | 107.0 | 107.2 | 105.0 | 104.0 | 102.4 | top |  |
| 21 | Shadowcraft Tunic (16721) | 72.8 |  |  | 6.6 | 79.4 | 106.5 | 79.8 | 91.6 | 86.1 | 87.0 | 77.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Vest of The Five Thunders (227004) | 97.7 |  |  | 7.5 | 105.2 | 103.6 | 105.4 | 104.9 | 102.3 | 102.5 | 101.5 | top |  |
| 23 | Timbermaw Tunic (252484) | 93.1 |  |  |  | 93.1 | 93.2 | 93.3 | 104.0 | 101.0 | 98.9 | 93.2 | top |  |
| 25 | Tunic of The Five Thunders (227016) | 88.2 |  |  | 7.5 | 95.7 | 95.2 | 95.9 | 97.0 | 95.1 | 93.0 | 91.9 | top |  |
| 27 | Bloodmail Hauberk (14611) | 78.3 |  |  | 10.1 | 88.4 | 88.4 | 89.1 | 87.7 | 90.3 | 92.7 | 85.7 | set partner |  |
| 28 | Vest of Elements (16666) | 85.2 |  |  | 7.2 | 92.4 | 90.6 | 92.4 | 91.6 | 89.5 | 89.6 | 88.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Spiritcaller Breastplate (280950) | 80.3 |  |  | 2.8 | 83.1 | 82.3 | 83.3 | 82.5 | 79.8 | 79.9 | 78.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Defias Enforcer's Chest (287020) | 64.1 |  |  |  | 64.1 | 65.1 | 64.4 | 74.1 | 69.6 | 70.8 | 62.9 | unvalued: set not in the sim |  |
| 50 | Magister's Robes (16688) | 63.9 |  |  | 7.1 | 71.0 | 70.1 | 71.2 | 71.5 | 70.4 | 70.2 | 69.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Stormshroud Armor (15056) | 59.4 |  |  | 2.4 | 61.8 | 62.4 | 62.2 | 64.1 | 69.1 | 67.8 | 61.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Dreadmist Robe (16700) | 59.5 |  |  | 7.1 | 66.6 | 66.1 | 66.8 | 67.7 | 66.4 | 66.1 | 64.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Wildheart Vest (16706) | 54.6 |  |  | 12.5 | 67.1 | 66.9 | 67.5 | 67.4 | 65.7 | 65.7 | 64.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Devout Robe (16690) | 57.7 |  |  | 7.1 | 64.8 | 64.3 | 65.1 | 65.4 | 64.2 | 64.1 | 63.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dragonscale Breastplate (8367) | 29.5 |  |  |  | 29.5 | 29.5 | 29.5 | 27.3 | 25.1 | 25.1 | 23.9 | unvalued: unmodelled use |  |
| 235 | Twilight Cultist Robe (20407) | 4.0 |  |  |  | 4.0 | 4.0 | 4.0 | 3.7 | 3.4 | 3.4 | 3.4 | unvalued: set not in the sim |  |

## wrist (30 of 1489 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreamsap Wristguards (278542) | 55.8 |  |  |  | 55.8 | 86.2 | 55.8 | 57.2 | 56.7 | 55.1 | 54.8 | top |  |
| 2 | Kindred Bands (278499) | 69.4 |  |  |  | 69.4 | 70.6 | 69.7 | 77.6 | 73.0 | 74.2 | 67.2 | top, current |  |
| 3 | Slashclaw Bracers (13211) | 43.2 |  |  |  | 43.2 | 75.0 | 43.2 | 47.4 | 45.6 | 44.4 | 41.7 | top, guide |  |
| 4 | Astral Bindings (278300) | 65.5 |  |  |  | 65.5 | 64.6 | 65.6 | 70.4 | 71.8 | 72.6 | 65.0 | top |  |
| 5 | Vambraces of Echoing Stone (279494) | 70.7 |  |  |  | 70.7 | 69.7 | 70.6 | 72.2 | 71.5 | 69.3 | 68.5 | top |  |
| 6 | Blackmist Armguards (12966) | 37.8 |  |  |  | 37.8 | 68.7 | 37.6 | 39.6 | 39.6 | 37.4 | 36.5 | top |  |
| 7 | Time-Forgotten Bindings (287041) | 36.9 |  |  |  | 36.9 | 68.1 | 36.8 | 38.2 | 37.7 | 35.8 | 34.9 | top |  |
| 8 | Bracers of Natural Order (278458) | 62.8 |  |  |  | 62.8 | 62.6 | 63.0 | 67.1 | 64.8 | 64.5 | 61.2 | top |  |
| 9 | Black Court Bindings (279047) | 33.6 |  |  |  | 33.6 | 64.4 | 33.4 | 35.2 | 35.3 | 33.3 | 32.6 | top |  |
| 10 | Sky-Shorn Bracers (278473) | 56.0 |  |  |  | 56.0 | 56.9 | 56.3 | 62.1 | 58.5 | 59.4 | 53.9 | top |  |
| 11 | Forest Stalker's Bracers (19587) | 50.4 |  |  |  | 50.4 | 51.4 | 50.7 | 59.2 | 55.4 | 56.6 | 49.8 | top |  |
| 12 | Snowdrift Bindings (278321) | 55.2 |  |  |  | 55.2 | 54.7 | 55.2 | 56.2 | 55.3 | 53.9 | 52.6 | top |  |
| 13 | Bands of The Five Thunders (227017) | 48.1 |  |  | 7.5 | 55.6 | 54.6 | 55.6 | 55.8 | 55.0 | 54.6 | 53.9 | top |  |
| 14 | Bindings of The Five Thunders (227001) | 46.5 |  |  | 7.5 | 54.0 | 53.1 | 54.0 | 54.0 | 52.9 | 52.9 | 52.3 | top |  |
| 15 | Tranquil Wristguards (279256) | 52.6 |  |  |  | 52.6 | 51.8 | 52.7 | 53.5 | 52.7 | 51.7 | 50.8 | top, guide |  |
| 16 | Bands of the Abyss (278435) | 45.6 |  |  |  | 45.6 | 46.5 | 45.8 | 53.0 | 49.7 | 50.5 | 44.3 | top |  |
| 17 | Bindings of Elements (16671) | 36.4 |  |  | 7.2 | 43.6 | 52.7 | 43.7 | 43.8 | 42.9 | 42.4 | 42.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Forest Stalker's Bracers (19589) | 43.9 |  |  |  | 43.9 | 44.8 | 44.1 | 51.7 | 48.3 | 49.4 | 43.4 | top |  |
| 19 | Beaststalker's Bindings (16681) | 35.1 |  |  | 9.2 | 44.3 | 45.4 | 44.5 | 50.4 | 47.0 | 48.3 | 42.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Windtalker's Wristguards (19582) | 48.5 |  |  |  | 48.5 | 47.7 | 48.6 | 49.2 | 48.3 | 47.1 | 46.5 | top |  |
| 21 | Lordly Armguards (13135) | 43.4 |  |  |  | 43.4 | 43.7 | 43.7 | 46.7 | 44.6 | 44.8 | 42.0 | top |  |
| 22 | Spitfire Bracers (20481) | 43.3 |  |  |  | 43.3 | 43.6 | 43.6 | 46.7 | 44.1 | 45.1 | 42.2 | top |  |
| 23 | Wildheart Bracers (16714) | 33.6 |  |  | 12.5 | 46.0 | 45.4 | 46.1 | 46.4 | 45.9 | 45.5 | 45.6 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Satyrhide Armbands (270125) | 40.3 |  |  |  | 40.3 | 41.3 | 40.6 | 46.1 | 42.9 | 43.9 | 39.4 | top |  |
| 27 | Shadowcraft Bracers (16710) | 30.3 |  |  | 6.6 | 36.9 | 38.1 | 37.1 | 43.4 | 40.3 | 41.5 | 36.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Bracers of The Five Thunders (227009) | 35.2 |  |  | 7.5 | 42.8 | 42.4 | 42.9 | 42.5 | 41.3 | 41.5 | 40.9 | set partner |  |
| 40 | Magister's Bindings (16683) | 31.4 |  |  | 7.1 | 38.5 | 38.2 | 38.6 | 39.1 | 38.4 | 38.3 | 37.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Dreadmist Bracers (16703) | 30.6 |  |  | 7.1 | 37.6 | 37.3 | 37.7 | 38.0 | 37.5 | 37.4 | 36.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Rubicund Armguards (11679) | 33.5 |  |  |  | 33.5 | 34.1 | 33.6 | 36.9 | 34.7 | 35.2 | 31.5 | guide |  |
| 73 | Devout Bracers (16697) | 24.1 |  |  | 7.1 | 31.1 | 31.0 | 31.3 | 31.4 | 30.8 | 30.9 | 30.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (36 of 1759 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 52.4 | 107.3 |  |  | 159.7 | 189.7 | 159.4 | 160.1 | 159.4 | 158.0 | 157.6 | top, current |  |
| 2 | Spiritcaller Gloves (280958) | 77.9 |  |  | 10.4 | 88.3 | 118.6 | 88.2 | 89.4 | 87.9 | 86.3 | 85.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 3 | Thunderwake Handguards (278510) | 84.4 |  |  |  | 84.4 | 114.1 | 84.2 | 85.4 | 84.2 | 82.4 | 81.3 | top |  |
| 4 | Voone's Vice Grips (13963) | 62.9 |  |  |  | 62.9 | 110.2 | 62.7 | 68.6 | 66.4 | 64.3 | 60.4 | top, guide |  |
| 5 | Gauntlets of The Five Thunders (227006) | 71.9 |  |  | 7.5 | 79.4 | 109.8 | 79.4 | 80.5 | 79.4 | 77.7 | 77.0 | top |  |
| 6 | Spiritcaller Gloves (276539) | 71.1 |  |  | 10.4 | 81.5 | 108.7 | 81.4 | 82.4 | 81.1 | 79.6 | 78.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Skyfury Gauntlets (20133) | 73.0 |  |  |  | 73.0 | 103.3 | 72.7 | 75.5 | 75.2 | 71.3 | 70.5 | top |  |
| 8 | Longwatch Handguards (278205) | 89.5 |  |  |  | 89.5 | 91.5 | 89.9 | 102.5 | 97.0 | 96.8 | 88.1 | top |  |
| 9 | Gloves of Bitter Service (278464) | 64.4 |  |  |  | 64.4 | 96.2 | 64.7 | 70.5 | 73.5 | 75.7 | 65.4 | top |  |
| 10 | Starbreaker Gauntlets (278496) | 91.2 |  |  |  | 91.2 | 89.3 | 91.0 | 93.5 | 92.7 | 89.9 | 88.5 | top |  |
| 11 | Gauntlets of Elements (16672) | 53.7 |  |  | 7.2 | 60.9 | 88.6 | 60.9 | 61.6 | 60.6 | 59.1 | 59.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Gloves of Stolen Divinity (280209) | 76.5 |  |  |  | 76.5 | 77.8 | 76.8 | 88.2 | 84.4 | 83.4 | 75.7 | top |  |
| 13 | Gauntlets of Accuracy (18349) | 53.8 |  |  |  | 53.8 | 86.3 | 54.0 | 60.9 | 57.5 | 57.1 | 52.4 | top |  |
| 14 | Mourning Handguards (279257) | 76.6 |  |  |  | 76.6 | 78.0 | 76.9 | 85.6 | 80.3 | 81.7 | 73.6 | top, guide |  |
| 15 | Spiritcaller Grips (280952) | 76.5 |  |  | 7.4 | 83.9 | 82.3 | 83.9 | 84.5 | 83.1 | 82.4 | 81.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Dreadmist Wraps (16705) | 45.9 |  |  | 7.1 | 53.0 | 84.2 | 53.1 | 55.0 | 54.5 | 52.6 | 51.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Theramore Gloves (271948) | 68.9 |  |  |  | 68.9 | 70.6 | 69.4 | 81.3 | 75.8 | 77.6 | 67.7 | top |  |
| 18 | Fists of The Five Thunders (227022) | 71.5 |  |  | 7.5 | 79.1 | 78.1 | 79.0 | 81.1 | 80.5 | 77.8 | 77.2 | top |  |
| 19 | Godhunter Grips (278390) | 70.9 |  |  |  | 70.9 | 71.1 | 71.1 | 78.2 | 75.0 | 75.3 | 69.4 | top |  |
| 20 | Bloodmail Gauntlets (14615) | 65.2 |  |  | 10.1 | 75.3 | 74.8 | 75.3 | 77.6 | 77.1 | 74.1 | 73.4 | top |  |
| 21 | Stormshroud Gloves (21278) | 43.1 |  |  | 2.4 | 45.5 | 76.7 | 45.3 | 48.5 | 49.0 | 44.9 | 45.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 22 | Gloves of Unbound Thought (279485) | 74.7 |  |  |  | 74.7 | 73.7 | 74.7 | 76.1 | 75.2 | 73.8 | 72.9 | top |  |
| 23 | Theramore Handguards (271950) | 75.1 |  |  |  | 75.1 | 73.8 | 75.1 | 74.3 | 72.3 | 72.2 | 71.2 | top |  |
| 25 | Quickdraw Gloves (18377) | 57.0 |  |  |  | 57.0 | 58.4 | 57.6 | 63.2 | 66.1 | 71.5 | 57.9 | top |  |
| 26 | Spiritcaller Grips (273933) | 70.1 |  |  |  | 70.1 | 68.6 | 70.1 | 70.5 | 69.3 | 68.7 | 67.7 | top |  |
| 27 | Gemcutter's Grips (278918) | 67.6 |  |  |  | 67.6 | 66.8 | 67.5 | 70.2 | 69.7 | 66.5 | 65.5 | top |  |
| 28 | Beaststalker's Gloves (16676) | 54.7 |  |  | 9.2 | 63.9 | 65.0 | 64.3 | 69.7 | 65.9 | 67.0 | 61.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Spiritcaller Gauntlets (280949) | 66.6 |  |  | 2.8 | 69.3 | 68.5 | 69.4 | 69.3 | 67.6 | 67.3 | 66.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 32 | Gauntlets of Deftness (22410) | 59.6 |  |  |  | 59.6 | 61.0 | 59.9 | 67.6 | 62.6 | 64.1 | 56.9 | guide |  |
| 44 | Savage Gladiator Grips (11730) | 56.9 |  |  |  | 56.9 | 57.3 | 57.1 | 61.1 | 58.3 | 58.5 | 54.6 | unvalued: set not in the sim |  |
| 49 | Shadowcraft Gloves (16712) | 45.5 |  |  | 6.6 | 52.1 | 52.9 | 52.4 | 58.6 | 55.4 | 56.3 | 51.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Grasp of The Five Thunders (227014) | 45.7 |  |  | 7.5 | 53.2 | 52.9 | 53.5 | 52.9 | 51.3 | 51.5 | 50.8 | set partner |  |
| 90 | Scalegut Clenchers (275616) | 41.0 |  |  |  | 41.0 | 41.9 | 41.2 | 45.6 | 42.4 | 43.2 | 38.2 | guide |  |
| 91 | Magister's Gloves (16684) | 37.8 |  |  | 7.1 | 44.9 | 44.5 | 45.1 | 45.2 | 44.4 | 44.5 | 44.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Gloves (16717) | 26.0 |  |  | 12.5 | 38.5 | 38.4 | 38.8 | 38.3 | 37.3 | 37.6 | 37.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Gloves (16692) | 30.8 |  |  | 7.1 | 37.9 | 37.7 | 38.2 | 38.2 | 37.3 | 37.5 | 36.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (37 of 1607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 68.5 |  |  |  | 68.5 | 115.4 | 68.6 | 71.7 | 70.9 | 67.8 | 66.7 | top |  |
| 2 | Waistband of Ala'ro (278320) | 83.1 |  |  |  | 83.1 | 112.8 | 82.8 | 84.1 | 83.0 | 81.3 | 80.1 | top |  |
| 3 | Winterhide Cinch (278616) | 101.7 |  |  |  | 101.7 | 100.6 | 101.9 | 110.2 | 107.0 | 105.6 | 100.4 | top, current |  |
| 4 | Girdle of The Five Thunders (227018) | 72.5 |  |  | 7.5 | 80.1 | 110.1 | 79.9 | 81.7 | 81.0 | 78.7 | 78.1 | top |  |
| 5 | Warbelt of the Wildlord (279497) | 94.9 |  |  |  | 94.9 | 94.0 | 95.0 | 101.1 | 97.8 | 97.7 | 92.6 | top |  |
| 6 | Marksman's Girdle (22232) | 59.7 |  |  |  | 59.7 | 92.6 | 59.9 | 69.6 | 65.3 | 65.2 | 58.5 | top |  |
| 7 | Moonsplitter Cord (278308) | 76.3 |  |  |  | 76.3 | 77.6 | 76.6 | 88.8 | 84.2 | 84.2 | 76.3 | top |  |
| 8 | Clutch of Andros (13956) | 55.0 |  |  |  | 55.0 | 85.8 | 54.9 | 57.1 | 56.8 | 54.5 | 54.0 | top |  |
| 9 | Cord of Ancient Burden (278497) | 64.5 |  |  |  | 64.5 | 67.1 | 65.2 | 76.6 | 77.5 | 84.6 | 65.2 | top |  |
| 10 | Belt of Endless Marches (278256) | 73.2 |  |  |  | 73.2 | 75.2 | 73.7 | 84.3 | 78.2 | 80.3 | 70.7 | top |  |
| 11 | Ban'thok Sash (11662) | 53.7 |  |  |  | 53.7 | 84.0 | 53.5 | 55.4 | 55.2 | 53.4 | 52.8 | top |  |
| 12 | Belt of Faded Steps (278416) | 80.7 |  |  |  | 80.7 | 80.1 | 80.8 | 83.6 | 82.9 | 79.6 | 78.3 | top |  |
| 13 | Girdle of Soothing Winds (278295) | 81.1 |  |  |  | 81.1 | 80.6 | 81.2 | 83.2 | 82.2 | 79.5 | 78.5 | top |  |
| 14 | Webwoven Sash (278659) | 50.3 |  |  |  | 50.3 | 81.0 | 50.4 | 51.9 | 51.2 | 50.0 | 48.9 | top |  |
| 15 | Starcaller Cord (279489) | 79.1 |  |  |  | 79.1 | 77.4 | 79.1 | 79.1 | 77.4 | 77.5 | 76.3 | top |  |
| 16 | Grovemender's Cinch (278392) | 76.8 |  |  |  | 76.8 | 75.9 | 76.8 | 78.4 | 77.5 | 75.1 | 74.5 | top |  |
| 17 | Bloodmail Belt (14614) | 62.5 |  |  | 10.1 | 72.6 | 72.9 | 72.8 | 78.3 | 75.2 | 75.5 | 70.8 | top |  |
| 18 | Cord of The Five Thunders (227008) | 68.1 |  |  | 7.5 | 75.7 | 75.0 | 75.7 | 77.3 | 76.6 | 74.2 | 73.6 | top |  |
| 19 | Belt of the Archmage (18405) | 71.4 |  |  |  | 71.4 | 70.2 | 71.4 | 73.6 | 73.4 | 71.2 | 70.6 | top |  |
| 20 | Warpwood Binding (18393) | 63.3 |  |  |  | 63.3 | 64.4 | 63.5 | 70.6 | 67.8 | 66.4 | 61.5 | top, guide |  |
| 21 | Stormseeker's Girdle (272399) | 68.9 |  |  |  | 68.9 | 67.6 | 68.9 | 68.7 | 67.2 | 67.1 | 66.4 | top |  |
| 22 | Blackmaw Chain Belt (280067) | 56.3 |  |  |  | 56.3 | 57.9 | 57.0 | 62.2 | 62.8 | 67.4 | 54.9 | top, guide |  |
| 23 | Beaststalker's Belt (16680) | 52.8 |  |  | 9.2 | 62.0 | 62.5 | 62.4 | 66.5 | 63.6 | 64.1 | 60.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Highlander's Mail Girdle (20044) | 61.3 |  |  | 2.3 | 63.6 | 63.5 | 63.6 | 65.5 | 64.9 | 62.1 | 61.5 | top |  |
| 25 | Highlander's Chain Girdle (20043) | 55.7 |  |  | 6.6 | 62.3 | 61.7 | 62.2 | 64.6 | 64.4 | 61.0 | 60.2 | top |  |
| 26 | Sash of The Five Thunders (227010) | 56.0 |  |  | 7.5 | 63.6 | 63.3 | 63.7 | 64.4 | 63.1 | 62.0 | 61.2 | top |  |
| 27 | Cord of Elements (16673) | 55.9 |  |  | 7.2 | 63.1 | 62.4 | 63.3 | 63.7 | 62.5 | 61.9 | 61.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Windseeker's Belt (272410) | 63.1 |  |  |  | 63.1 | 61.1 | 63.0 | 63.6 | 62.8 | 62.2 | 61.5 | top |  |
| 31 | Highlander's Lizardhide Girdle (20046) | 56.5 |  |  | 2.3 | 58.8 | 58.7 | 58.8 | 60.9 | 60.4 | 57.7 | 57.3 | set partner |  |
| 33 | Highlander's Leather Girdle (20045) | 50.9 |  |  | 6.6 | 57.5 | 57.0 | 57.5 | 60.0 | 59.9 | 56.6 | 56.0 | set partner |  |
| 36 | Stormpike Mail Girdle (19092) | 53.3 |  |  |  | 53.3 | 54.0 | 53.5 | 58.4 | 55.1 | 55.8 | 51.1 | guide |  |
| 38 | Shadowcraft Belt (16713) | 44.8 |  |  | 6.6 | 51.4 | 52.3 | 51.8 | 58.0 | 54.8 | 55.8 | 50.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Wildheart Belt (16716) | 41.2 |  |  | 12.5 | 53.7 | 53.4 | 53.9 | 54.0 | 53.1 | 52.9 | 52.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Magister's Belt (16685) | 46.1 |  |  | 7.1 | 53.2 | 52.4 | 53.2 | 53.7 | 53.0 | 52.8 | 52.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Dreadmist Belt (16702) | 42.9 |  |  | 7.1 | 49.9 | 49.3 | 50.1 | 50.4 | 49.6 | 49.6 | 49.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Scalegut Belt (275617) | 42.7 |  |  |  | 42.7 | 43.7 | 42.9 | 48.6 | 45.0 | 46.1 | 40.2 | guide |  |
| 76 | Devout Belt (16696) | 39.1 |  |  | 7.1 | 46.2 | 45.8 | 46.4 | 46.6 | 45.9 | 45.7 | 45.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 2003 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 117.4 |  |  |  | 117.4 | 151.4 | 117.7 | 135.1 | 128.1 | 126.8 | 114.4 | top |  |
| 2 | Overgrowth Leggings (279516) | 111.0 |  |  |  | 111.0 | 140.2 | 110.7 | 111.8 | 109.9 | 108.2 | 106.6 | top |  |
| 3 | Greatbear Legguards (278958) | 114.7 |  |  |  | 114.7 | 115.0 | 115.2 | 128.0 | 128.0 | 131.7 | 114.7 | top |  |
| 4 | Leggings of Borrowed Flesh (278436) | 113.7 |  |  |  | 113.7 | 116.2 | 114.4 | 128.3 | 121.4 | 121.5 | 111.6 | top |  |
| 5 | Wildweave Pants (278389) | 98.7 |  |  |  | 98.7 | 128.0 | 98.5 | 99.5 | 98.1 | 96.5 | 95.0 | top |  |
| 6 | Kilt of The Five Thunders (227005) | 88.7 |  |  | 7.5 | 96.2 | 126.2 | 96.2 | 96.8 | 95.1 | 93.6 | 92.8 | top |  |
| 7 | Spiritcaller Leggings (280954) | 108.8 |  |  | 7.4 | 116.2 | 115.5 | 116.4 | 122.4 | 118.2 | 118.4 | 112.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Nightsaber Leggings (279488) | 86.6 |  |  |  | 86.6 | 119.8 | 86.8 | 100.1 | 94.4 | 94.7 | 83.9 | top |  |
| 9 | Sentinel's Lizardhide Pants (22750) | 113.4 |  |  |  | 113.4 | 112.4 | 113.7 | 119.0 | 115.6 | 115.4 | 110.7 | top |  |
| 10 | Blademaster Leggings (12963) | 83.6 |  |  |  | 83.6 | 115.0 | 84.2 | 84.9 | 94.6 | 96.1 | 84.2 | top |  |
| 11 | Leggings of Ancient Council (278443) | 107.7 |  |  |  | 107.7 | 106.3 | 107.6 | 109.9 | 108.6 | 105.3 | 103.5 | top |  |
| 12 | Kaldorei Resistance Leggings (278511) | 103.3 |  |  |  | 103.3 | 103.0 | 103.5 | 109.5 | 105.6 | 105.3 | 99.7 | top |  |
| 13 | Plaguehound Leggings (18736) | 75.7 |  |  |  | 75.7 | 109.1 | 75.9 | 89.9 | 84.1 | 84.8 | 74.4 | top |  |
| 14 | Legguards of the Chromatic Defier (12903) | 96.3 |  |  |  | 96.3 | 98.2 | 96.8 | 109.0 | 101.5 | 103.6 | 92.3 | top, guide |  |
| 15 | Legguards of Bitter Cold (278611) | 105.7 |  |  |  | 105.7 | 104.5 | 105.7 | 108.8 | 107.7 | 103.9 | 102.7 | top |  |
| 16 | Prestor's Stride (278553) | 97.7 |  |  |  | 97.7 | 99.4 | 98.1 | 106.6 | 99.2 | 101.0 | 91.0 | top |  |
| 17 | Spiritcaller Leggings (273932) | 100.3 |  |  |  | 100.3 | 99.6 | 100.5 | 106.0 | 102.1 | 102.3 | 97.1 | top |  |
| 18 | Sentinel's Leather Pants (22749) | 91.3 |  |  |  | 91.3 | 93.6 | 91.7 | 105.5 | 99.6 | 99.5 | 88.3 | top |  |
| 19 | Spiritcaller Kilt (280960) | 91.0 |  |  | 10.4 | 101.4 | 99.4 | 101.3 | 100.6 | 98.4 | 98.6 | 97.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Beaststalker's Pants (16678) | 81.3 |  |  | 9.2 | 90.5 | 92.3 | 91.1 | 101.3 | 95.0 | 97.0 | 88.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Miststalker Leggings (278414) | 99.9 |  |  |  | 99.9 | 97.6 | 99.8 | 101.1 | 100.5 | 98.6 | 98.8 | top |  |
| 22 | Bloodmail Legguards (14612) | 84.0 |  |  | 10.1 | 94.1 | 94.2 | 94.3 | 99.8 | 96.2 | 96.2 | 91.2 | top |  |
| 23 | Leggings of Destruction (18524) | 89.9 |  |  |  | 89.9 | 90.9 | 90.1 | 97.7 | 93.9 | 92.4 | 86.3 | top, guide |  |
| 24 | Spiritcaller Pants (280947) | 92.3 |  |  | 2.8 | 95.0 | 94.6 | 95.2 | 96.8 | 94.9 | 92.5 | 91.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Cabochon-Stitched Leggings (278663) | 93.6 |  |  |  | 93.6 | 92.6 | 93.7 | 96.1 | 95.1 | 92.6 | 91.0 | top |  |
| 26 | Pristine Scorpid Leggings (252606) | 95.2 |  |  |  | 95.2 | 92.3 | 95.0 | 96.0 | 95.3 | 93.3 | 93.3 | top |  |
| 27 | Magister's Leggings (16687) | 61.2 |  |  | 7.1 | 68.3 | 96.0 | 68.5 | 70.0 | 69.2 | 67.7 | 67.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Spiritcaller Kilt (276538) | 85.6 |  |  | 10.4 | 96.0 | 94.1 | 95.9 | 95.3 | 93.2 | 93.4 | 92.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Legplates of The Five Thunders (227020) | 87.6 |  |  | 7.5 | 95.1 | 93.5 | 95.1 | 95.6 | 93.9 | 93.0 | 91.9 | top |  |
| 30 | Defias Enforcer's Legguards (276746) | 61.6 |  |  |  | 61.6 | 94.2 | 61.7 | 69.5 | 64.7 | 64.7 | 57.8 | unvalued: set not in the sim |  |
| 43 | Tristam Legguards (12964) | 69.7 |  |  |  | 69.7 | 69.4 | 70.3 | 68.3 | 73.9 | 77.4 | 67.0 | guide |  |
| 45 | Savage Gladiator Leggings (11728) | 69.2 |  |  |  | 69.2 | 70.1 | 69.5 | 77.2 | 72.6 | 73.5 | 66.3 | unvalued: set not in the sim |  |
| 47 | Wildheart Kilt (16719) | 62.4 |  |  | 12.5 | 74.8 | 73.9 | 75.1 | 75.6 | 74.4 | 74.0 | 73.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Shadowcraft Pants (16709) | 56.5 |  |  | 6.6 | 63.1 | 65.3 | 63.7 | 73.9 | 68.3 | 70.6 | 61.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Kilt of Elements (16668) | 65.9 |  |  | 7.2 | 73.1 | 72.1 | 73.3 | 72.3 | 70.2 | 70.7 | 70.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Leggings of The Five Thunders (227012) | 64.5 |  |  | 7.5 | 72.0 | 71.4 | 72.2 | 71.4 | 69.2 | 69.3 | 68.3 | set partner |  |
| 64 | Stormshroud Pants (15057) | 58.1 |  |  | 2.4 | 60.5 | 61.1 | 60.9 | 62.9 | 68.0 | 66.7 | 60.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 104 | Dreadmist Leggings (16699) | 50.5 |  |  | 7.1 | 57.6 | 57.0 | 57.9 | 58.0 | 56.7 | 57.0 | 56.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Skirt (16694) | 46.1 |  |  | 7.1 | 53.2 | 52.9 | 53.6 | 53.6 | 52.4 | 52.6 | 51.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (40 of 1672 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 77.9 |  |  |  | 77.9 | 133.8 | 77.7 | 81.1 | 80.5 | 76.9 | 75.5 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 95.4 |  |  |  | 95.4 | 127.9 | 95.5 | 105.7 | 100.7 | 100.3 | 92.5 | top, current |  |
| 3 | Bloodmail Boots (14616) | 74.5 |  |  | 10.1 | 84.6 | 115.8 | 84.6 | 89.7 | 87.5 | 85.7 | 82.5 | top |  |
| 4 | Ashleaf Treads (278409) | 68.5 |  |  |  | 68.5 | 103.2 | 68.6 | 74.1 | 76.3 | 77.2 | 68.1 | top |  |
| 5 | Windreaver Greaves (13967) | 65.3 |  |  |  | 65.3 | 97.9 | 65.4 | 74.5 | 70.3 | 70.1 | 63.7 | top |  |
| 6 | Greaves of Withering Despair (22240) | 61.9 |  |  |  | 61.9 | 92.2 | 61.6 | 62.8 | 62.0 | 60.2 | 59.6 | top |  |
| 7 | Pulsewalker Boots (278919) | 80.2 |  |  |  | 80.2 | 82.1 | 80.5 | 92.0 | 86.8 | 86.5 | 77.4 | top |  |
| 8 | Kayser's Boots of Precision (22231) | 58.8 |  |  |  | 58.8 | 89.4 | 58.7 | 60.8 | 60.5 | 58.3 | 57.7 | top |  |
| 9 | Spiritcaller Treads (280953) | 77.4 |  |  | 7.4 | 84.9 | 83.2 | 84.8 | 85.2 | 83.8 | 83.1 | 82.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Stillwater Striders (278930) | 72.4 |  |  |  | 72.4 | 74.4 | 72.7 | 84.8 | 80.2 | 79.8 | 70.8 | top |  |
| 11 | Phasewalkers (278301) | 80.5 |  |  |  | 80.5 | 78.0 | 80.4 | 79.5 | 77.8 | 78.4 | 78.5 | top |  |
| 12 | Spiritcaller Boots (280959) | 70.1 |  |  | 10.4 | 80.4 | 78.7 | 80.3 | 79.6 | 77.9 | 78.3 | 77.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Treads of The Five Thunders (227023) | 69.0 |  |  | 7.5 | 76.5 | 75.4 | 76.7 | 76.9 | 75.2 | 74.8 | 74.0 | top |  |
| 14 | Foreststalker Treads (278480) | 66.8 |  |  |  | 66.8 | 68.3 | 67.0 | 76.8 | 73.1 | 72.2 | 64.8 | top |  |
| 15 | Slippers of The Five Thunders (227007) | 67.9 |  |  | 7.5 | 75.4 | 74.1 | 75.5 | 74.7 | 73.0 | 73.3 | 72.5 | top |  |
| 16 | Spiritcaller Boots (276541) | 64.2 |  |  | 10.4 | 74.5 | 72.9 | 74.5 | 73.7 | 72.2 | 72.5 | 71.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Spiritcaller Treads (273935) | 70.9 |  |  |  | 70.9 | 69.4 | 70.9 | 71.2 | 69.9 | 69.3 | 68.3 | top |  |
| 18 | Beaststalker's Boots (16675) | 53.4 |  |  | 9.2 | 62.6 | 64.1 | 62.9 | 71.1 | 66.2 | 67.9 | 60.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Drudge Boots (21532) | 62.4 |  |  |  | 62.4 | 63.2 | 62.7 | 70.7 | 66.7 | 67.6 | 60.5 | top |  |
| 20 | Highlander's Chain Greaves (20050) | 57.8 |  |  | 6.6 | 64.4 | 65.4 | 64.6 | 70.6 | 66.6 | 67.6 | 61.5 | top, guide |  |
| 21 | Timmy's Galoshes (13402) | 60.6 |  |  |  | 60.6 | 61.9 | 60.9 | 68.1 | 63.6 | 64.9 | 58.2 | top, guide |  |
| 22 | Shriekstep Slippers (278463) | 28.9 |  |  |  | 28.9 | 66.5 | 28.9 | 30.4 | 30.2 | 28.3 | 28.5 | top |  |
| 23 | Highlander's Mail Greaves (20051) | 57.8 |  |  | 2.3 | 60.1 | 61.1 | 60.3 | 66.3 | 62.3 | 63.3 | 57.2 | top |  |
| 24 | Swiftdart Battleboots (13284) | 58.8 |  |  |  | 58.8 | 60.0 | 59.1 | 65.9 | 61.6 | 62.7 | 56.4 | guide |  |
| 25 | Shadowcraft Boots (16711) | 48.1 |  |  | 6.6 | 54.7 | 65.7 | 55.0 | 64.1 | 59.9 | 61.0 | 53.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Snowrunners (278656) | 65.6 |  |  |  | 65.6 | 64.2 | 65.5 | 64.9 | 63.2 | 63.4 | 62.3 | top |  |
| 29 | Legionstriders (278266) | 64.0 |  |  |  | 64.0 | 63.2 | 64.1 | 64.8 | 63.3 | 61.9 | 60.2 | top |  |
| 30 | Ash Covered Boots (18716) | 49.3 |  |  |  | 49.3 | 51.0 | 50.0 | 55.0 | 57.7 | 63.5 | 49.1 | top |  |
| 33 | Spiritcaller Greaves (280945) | 59.0 |  |  | 2.8 | 61.8 | 61.1 | 62.0 | 61.4 | 59.5 | 59.6 | 58.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Savage Gladiator Greaves (11731) | 53.7 |  |  |  | 53.7 | 54.5 | 53.9 | 60.2 | 56.5 | 57.4 | 51.5 | guide: set not in the sim |  |
| 36 | Greaves of The Five Thunders (227015) | 51.8 |  |  | 7.5 | 59.4 | 59.2 | 59.8 | 59.1 | 57.1 | 57.3 | 56.6 | set partner |  |
| 38 | Highlander's Leather Boots (20052) | 47.1 |  |  | 6.6 | 53.6 | 54.2 | 53.8 | 59.1 | 56.0 | 56.5 | 51.3 | set partner |  |
| 39 | Highlander's Lizardhide Boots (20053) | 52.6 |  |  | 2.3 | 54.9 | 55.1 | 55.0 | 58.8 | 56.3 | 56.3 | 52.5 | set partner |  |
| 56 | Boots of Elements (16670) | 42.2 |  |  | 7.2 | 49.4 | 49.5 | 49.7 | 52.1 | 49.1 | 50.6 | 47.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Boots (16682) | 39.3 |  |  | 7.1 | 46.4 | 45.9 | 46.7 | 46.7 | 45.8 | 45.9 | 45.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Wildheart Boots (16715) | 33.2 |  |  | 12.5 | 45.7 | 45.6 | 45.9 | 45.8 | 44.6 | 44.8 | 44.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Sandals (16704) | 36.2 |  |  | 7.1 | 43.3 | 42.8 | 43.4 | 43.6 | 42.8 | 42.9 | 41.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Devout Sandals (16691) | 30.9 |  |  | 7.1 | 38.0 | 37.8 | 38.2 | 38.3 | 37.4 | 37.5 | 36.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Defias Enforcer's Prowlers (287021) | 32.5 |  |  |  | 32.5 | 31.9 | 32.4 | 33.3 | 32.7 | 31.8 | 30.6 | unvalued: set not in the sim |  |
| 157 | Stormcloth Boots (10039) | 30.7 |  |  |  | 30.7 | 29.4 | 30.6 | 30.3 | 29.8 | 30.4 | 29.7 | unvalued: set not in the sim |  |

## finger (31 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 55.6 |  |  |  | 55.6 | 103.3 | 55.5 | 63.9 | 61.9 | 60.1 | 55.1 | top |  |
| 2 | Don Julio's Band (19325) | 52.4 |  |  |  | 52.4 | 83.3 | 52.2 | 56.5 | 57.3 | 52.7 | 52.0 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 46.8 |  |  |  | 46.8 | 83.3 | 46.5 | 48.7 | 48.8 | 46.9 | 45.9 | top |  |
| 4 | Warden's Signet of Ferocity (275981) | 47.0 |  |  |  | 47.0 | 77.4 | 46.8 | 49.8 | 50.1 | 47.1 | 46.2 | top |  |
| 5 | Channeler's Ring (272406) | 46.7 |  |  |  | 46.7 | 77.2 | 46.6 | 48.4 | 48.5 | 46.6 | 46.8 | top |  |
| 6 | Cutthroat's Signet (272408) | 44.2 |  |  |  | 44.2 | 76.4 | 44.2 | 52.0 | 49.7 | 49.0 | 44.0 | top, guide |  |
| 7 | Ring of Violet Diamonds (278921) | 73.2 |  |  |  | 73.2 | 69.9 | 73.0 | 75.6 | 75.4 | 73.5 | 73.6 | top, current |  |
| 8 | Band of the Better Half (284716) | 71.6 |  |  |  | 71.6 | 69.0 | 71.4 | 75.2 | 74.9 | 72.0 | 71.3 | top, current: set not in the sim |  |
| 9 | Watcher's Signet of Ferocity (275976) | 44.1 |  |  |  | 44.1 | 74.6 | 43.9 | 46.7 | 47.1 | 44.2 | 43.3 | top |  |
| 10 | Tracker's Signet of Ferocity (275972) | 39.4 |  |  |  | 39.4 | 70.0 | 39.2 | 41.8 | 42.1 | 39.5 | 38.7 | top |  |
| 11 | Initiate's Signet of Ferocity (275968) | 36.5 |  |  |  | 36.5 | 67.2 | 36.3 | 38.8 | 39.1 | 36.6 | 35.9 | top |  |
| 12 | Rune Band of Wizardry (22339) | 36.2 |  |  |  | 36.2 | 66.5 | 35.9 | 37.6 | 37.8 | 36.2 | 35.8 | top |  |
| 13 | Warden's Signet of Vigilance (275984) | 55.4 |  |  |  | 55.4 | 55.0 | 55.5 | 61.1 | 63.5 | 65.7 | 56.0 | top, guide |  |
| 14 | Ring of Demonic Guile (18314) | 34.2 |  |  |  | 34.2 | 65.5 | 34.3 | 36.2 | 36.2 | 34.1 | 34.4 | top |  |
| 15 | Tarnished Elven Ring (18500) | 32.5 |  |  |  | 32.5 | 64.4 | 32.5 | 38.3 | 36.9 | 35.9 | 32.8 | top |  |
| 16 | Nighthunt Signet (278547) | 59.3 |  |  |  | 59.3 | 58.8 | 59.4 | 64.4 | 62.4 | 62.7 | 59.1 | top |  |
| 17 | Venomvessel Ring (280015) | 30.0 |  |  |  | 30.0 | 64.3 | 29.9 | 32.0 | 32.0 | 30.1 | 29.3 | top |  |
| 18 | Watcher's Signet of Vigilance (275980) | 53.9 |  |  |  | 53.9 | 53.6 | 54.1 | 59.5 | 61.9 | 64.2 | 54.7 | top, guide |  |
| 19 | Blackstone Ring (17713) | 33.5 |  |  |  | 33.5 | 64.2 | 33.3 | 35.7 | 36.0 | 33.6 | 33.2 | top |  |
| 20 | Tracker's Signet of Vigilance (275975) | 51.6 |  |  |  | 51.6 | 51.2 | 51.8 | 56.8 | 58.9 | 60.7 | 52.3 | top, guide |  |
| 21 | Initiate's Signet of Vigilance (275971) | 47.9 |  |  |  | 47.9 | 47.3 | 48.0 | 52.5 | 54.3 | 55.6 | 48.6 | top |  |
| 22 | Dragonslayer's Signet (18403) | 52.5 |  |  |  | 52.5 | 52.0 | 52.5 | 54.4 | 54.1 | 51.8 | 50.8 | top |  |
| 23 | Loop of Lingering Echoes (278433) | 49.8 |  |  |  | 49.8 | 49.1 | 49.8 | 52.9 | 53.5 | 50.0 | 50.0 | top |  |
| 24 | Ring of Feral Hunger (279512) | 50.9 |  |  |  | 50.9 | 49.4 | 50.9 | 52.0 | 51.8 | 51.3 | 50.5 | top |  |
| 26 | Ring of Last Light (278311) | 44.1 |  |  |  | 44.1 | 43.6 | 44.1 | 47.3 | 47.8 | 44.8 | 44.1 | top |  |
| 27 | Warden's Signet of Brilliance (275982) | 44.7 |  |  |  | 44.7 | 43.8 | 44.6 | 46.8 | 47.0 | 45.0 | 44.1 | top |  |
| 28 | Ring of Root and Star (278506) | 37.0 |  |  |  | 37.0 | 37.7 | 37.3 | 42.8 | 42.9 | 45.0 | 37.5 | top |  |
| 29 | Watcher's Signet of Brilliance (275977) | 41.2 |  |  |  | 41.2 | 40.5 | 41.2 | 43.3 | 43.5 | 41.6 | 40.8 | top |  |
| 31 | Signet of the Soulless Rider (284102) | 27.2 |  |  |  | 27.2 | 42.3 | 27.2 | 28.7 | 28.9 | 27.6 | 27.7 | unvalued: set not in the sim |  |
| 36 | Myrmidon's Signet (2246) | 35.5 |  |  |  | 35.5 | 35.5 | 35.6 | 39.7 | 38.3 | 38.3 | 34.8 | guide |  |
| 158 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 130.8 |  |  | 130.8 | 130.8 | 130.8 | 130.8 | 130.8 | 130.8 | 130.8 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 39.5 | 25.5 |  |  | 65.0 | 63.3 | 64.9 | 67.1 | 66.8 | 64.9 | 64.9 | top, current |  |
| 3 | Prism of Duality (278304) | 21.9 |  |  |  | 21.9 | 59.2 | 21.7 | 23.7 | 24.1 | 21.9 | 22.0 | top |  |
| 4 | Smolderweb's Eye (13213) | 18.3 |  |  |  | 18.3 | 49.4 | 18.1 | 19.7 | 20.1 | 18.2 | 18.4 | top |  |
| 5 | Onyxia Blood Talisman (18406) | 35.0 |  |  |  | 35.0 | 36.0 | 35.5 | 34.2 | 40.9 | 48.1 | 32.9 | top |  |
| 6 | Heart of Wyrmthalak (22321) | 6.2 | 39.4 |  |  | 45.6 | 45.5 | 45.6 | 44.2 | 43.4 | 43.5 | 43.1 | top |  |
| 7 | Cleansed Vilebranch Medallion (270275) | 20.3 |  |  |  | 20.3 | 41.8 | 20.2 | 21.7 | 22.0 | 20.3 | 20.4 | top |  |
| 8 | Stormpike Insignia Rank 6 (17904) | 25.3 |  |  |  | 25.3 | 25.9 | 26.1 | 23.1 | 32.3 | 38.8 | 26.7 | top, guide: unmodelled use |  |
| 9 | Eye of the Beast (13968) | 19.1 | 12.8 |  |  | 31.9 | 32.1 | 31.9 | 33.9 | 34.5 | 32.2 | 32.1 | top |  |
| 10 | Darkmoon Card: Maelstrom (19289) | 0.0 | 33.7 |  |  | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | top |  |
| 11 | Hand of Justice (11815) | 6.5 | 25.3 |  |  | 31.8 | 31.6 | 31.8 | 32.1 | 32.2 | 31.8 | 31.8 | top |  |
| 12 | Second Wind (11819) | 4.9 | 25.4 |  |  | 30.3 | 30.0 | 30.3 | 30.2 | 30.2 | 30.3 | 30.3 | top |  |
| 13 | Seed of Eternity (278208) | 15.0 |  |  |  | 15.0 | 16.5 | 15.4 | 19.3 | 22.9 | 28.0 | 16.8 | top |  |
| 14 | Defender's Grip Stabilizer (272440) | 9.8 |  |  |  | 9.8 | 11.8 | 10.3 | 15.0 | 19.8 | 26.6 | 13.1 | top, guide |  |
| 15 | Cannonball Runner (13382) | 9.1 |  |  |  | 9.1 | 24.7 | 9.0 | 9.9 | 10.0 | 9.1 | 9.2 | top, unvalued: unmodelled use |  |
| 16 | Scalding Flamehoof (280074) | 19.7 |  |  |  | 19.7 | 19.9 | 19.9 | 22.0 | 21.1 | 21.2 | 19.6 | top |  |
| 17 | Smotts' Compass (4130) | 12.6 |  |  |  | 12.6 | 12.9 | 13.1 | 11.6 | 16.2 | 19.4 | 13.4 | top |  |
| 18 | Mark of Tyranny (13966) | 12.6 |  |  |  | 12.6 | 12.9 | 13.1 | 11.6 | 16.2 | 19.4 | 13.4 | top, guide |  |
| 19 | Stormpike Insignia Rank 3 (17901) | 12.6 |  |  |  | 12.6 | 12.9 | 13.1 | 11.6 | 16.2 | 19.4 | 13.4 | top, unvalued: unmodelled use |  |
| 20 | Stormpike Insignia Rank 4 (17902) | 12.6 |  |  |  | 12.6 | 12.9 | 13.1 | 11.6 | 16.2 | 19.4 | 13.4 | top, unvalued: unmodelled use |  |
| 21 | Stormpike Insignia Rank 5 (17903) | 12.6 |  |  |  | 12.6 | 12.9 | 13.1 | 11.6 | 16.2 | 19.4 | 13.4 | top, unvalued: unmodelled use |  |
| 22 | Arena Grand Master (19024) | 12.6 |  |  |  | 12.6 | 12.9 | 13.1 | 11.6 | 16.2 | 19.4 | 13.4 | top, unvalued: unmodelled use |  |
| 23 | Behemoth Bones (280065) | 18.3 |  |  |  | 18.3 | 17.7 | 18.3 | 19.2 | 19.4 | 18.3 | 18.3 | top |  |
| 24 | Cleansed Vilebranch Icon (270276) | 17.4 |  |  |  | 17.4 | 17.0 | 17.3 | 18.2 | 18.4 | 17.5 | 17.5 | top |  |
| 25 | Mark of the Chosen (17774) | 0.0 | 17.5 |  |  | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | 17.5 | top |  |
| 26 | Counterattack Lodestone (18537) | 16.2 |  |  |  | 16.2 | 15.6 | 16.2 | 16.9 | 17.1 | 16.2 | 16.2 | top |  |
| 27 | The Hanging Thread (278939) | 16.2 |  |  |  | 16.2 | 15.6 | 16.2 | 16.9 | 17.1 | 16.2 | 16.2 | top |  |
| 29 | Lucky Shovelnose Tuft (280060) | 14.9 |  |  |  | 14.9 | 14.6 | 15.1 | 15.6 | 15.5 | 15.2 | 15.3 | top |  |
| 30 | Bolt's Charged Eyeball (280032) | 0.0 | 15.0 |  |  | 15.0 | 15.0 | 15.0 | 15.0 | 15.0 | 15.0 | 15.0 | top |  |
| 35 | Vigilance Charm (18370) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | 12.2 | 12.4 | 12.0 | 12.0 | guide |  |
| 41 | Talisman of Arathor (20071) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | 9.3 | 9.1 | 9.0 | 8.1 | unvalued: unmodelled use |  |
| 44 | Hyper-Radiant Flame Reflector (18638) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | 6.7 | 5.5 | 5.7 | 5.0 | unvalued: unmodelled use |  |
| 46 | Infernal Lasso (219345) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | 7.7 | 7.6 | 7.8 | 7.8 | unvalued: unmodelled use |  |
| 47 | Talisman of Arathor (21117) | 7.4 |  |  |  | 7.4 | 7.4 | 7.4 | 7.8 | 7.6 | 7.5 | 6.8 | unvalued: unmodelled use |  |
| 57 | Ankh of Life (1713) | 2.3 |  |  |  | 2.3 | 2.4 | 2.4 | 2.3 | 2.0 | 2.3 | 2.3 | unvalued: unmodelled use |  |
| 60 | Thunderbrew's Boot Flask (744) | 1.5 |  |  |  | 1.5 | 1.6 | 1.6 | 1.5 | 1.4 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 66 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (32 of 591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 723.1 |  |  | 723.1 | 723.1 | 723.1 | 723.1 | 723.1 | 723.1 | 723.1 | top, current |  |
| 2 | Ironfoe (11684) | 0.0 | 131.8 | 193.3 |  | 325.1 | 325.1 | 325.1 | 325.1 | 325.1 | 325.1 | 325.1 | top, guide |  |
| 3 | Greenhammer (279261) | 38.6 |  | 217.1 |  | 255.7 | 287.5 | 255.7 | 261.1 | 259.8 | 258.5 | 255.1 | top, guide |  |
| 4 | Deathbringer (17068) | 0.0 | 22.4 | 258.8 |  | 281.2 | 281.2 | 281.2 | 281.2 | 281.2 | 281.2 | 281.2 | top |  |
| 5 | Deepscar Knucklebreaker (278555) | 28.9 |  | 248.2 |  | 277.2 | 276.9 | 277.2 | 279.1 | 279.2 | 277.4 | 276.4 | top |  |
| 6 | Dreadmire Hatchet (278227) | 22.5 |  | 248.1 |  | 270.6 | 270.1 | 270.6 | 271.7 | 271.6 | 271.0 | 270.1 | top |  |
| 7 | Eskhandar's Right Claw (18203) | 0.0 | 69.8 | 177.0 | 5.9 | 252.8 | 252.8 | 252.8 | 252.8 | 252.8 | 252.8 | 252.8 | top |  |
| 8 | Axe of the Deep Woods (811) | 0.0 | 40.7 | 203.2 |  | 243.9 | 243.9 | 243.9 | 243.9 | 243.9 | 243.9 | 243.9 | top |  |
| 9 | Bagh Nakh (250618) | 22.3 |  | 208.4 |  | 230.7 | 231.7 | 230.9 | 236.5 | 234.1 | 235.2 | 230.5 | top |  |
| 10 | Stormwraith's Talon (278220) | 29.3 |  | 198.2 |  | 227.4 | 228.0 | 227.5 | 231.6 | 230.5 | 229.7 | 226.6 | top |  |
| 11 | Stormstrike Hammer (19104) | 17.5 |  | 211.7 |  | 229.2 | 228.5 | 229.2 | 230.0 | 230.2 | 229.6 | 229.7 | top |  |
| 12 | Mass of McGowan (13006) | 19.1 |  | 204.1 |  | 223.2 | 222.7 | 223.2 | 224.1 | 224.0 | 223.6 | 222.8 | top |  |
| 13 | Guerrilla's Jagged Mace (271936) | 15.1 |  | 207.7 |  | 222.8 | 222.6 | 222.8 | 223.5 | 223.3 | 222.9 | 221.9 | top |  |
| 14 | Bandalar's Grasp (278209) | 102.1 |  | 118.0 |  | 220.1 | 214.6 | 219.7 | 218.4 | 217.6 | 220.2 | 219.3 | top |  |
| 15 | Demon's Claw of Magic (15240, suffix 990634) | 72.7 |  | 145.6 |  | 218.3 | 214.7 | 218.1 | 217.3 | 216.9 | 218.2 | 218.3 | top |  |
| 15 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 72.9 |  | 145.6 |  | 218.5 | 215.0 | 218.3 | 217.7 | 217.2 | 218.5 | 218.1 | top |  |
| 16 | Lightcrest Hammer (276419) | 0.0 | 52.5 | 162.6 |  | 215.1 | 215.1 | 215.1 | 215.1 | 215.1 | 215.1 | 215.1 | top |  |
| 17 | The Tangleclaw (278668) | 119.3 |  | 94.9 |  | 214.2 | 208.1 | 213.7 | 212.9 | 212.0 | 214.4 | 213.6 | top |  |
| 18 | Bloody Claws of Attack (280068) | 13.9 |  | 198.9 |  | 212.8 | 212.7 | 212.7 | 214.0 | 214.3 | 212.9 | 212.9 | top |  |
| 19 | Ripsaw (9478) | 5.4 | 64.1 | 141.1 |  | 210.6 | 210.4 | 210.6 | 210.8 | 210.9 | 210.6 | 210.6 | top |  |
| 20 | Willey's Back Scratcher (22404) | 17.6 |  | 187.6 |  | 205.2 | 204.9 | 205.2 | 206.0 | 205.9 | 205.3 | 204.4 | top |  |
| 33 | Demonfork (12621) | 0.0 |  | 187.6 |  | 187.6 | 187.6 | 187.6 | 187.6 | 187.6 | 187.6 | 187.6 | unvalued: unmodelled chance on hit |  |
| 43 | Hand of Edward the Odd (2243) | 108.2 | 1.2 | 64.7 |  | 174.1 | 168.7 | 173.9 | 172.5 | 171.7 | 174.0 | 174.1 | guide |  |
| 59 | Serenity (12781) | 0.0 |  | 158.9 |  | 158.9 | 158.9 | 158.9 | 158.9 | 158.9 | 158.9 | 158.9 | unvalued: unmodelled chance on hit |  |
| 63 | Masterwork Stormhammer (12794) | 0.0 | 14.3 | 142.3 |  | 156.6 | 156.6 | 156.6 | 156.6 | 156.6 | 156.6 | 156.6 | guide |  |
| 80 | Hurd Smasher (13198) | 0.0 |  | 132.6 |  | 132.6 | 132.6 | 132.6 | 132.6 | 132.6 | 132.6 | 132.6 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of Stone (17733) | 9.1 |  | 104.7 |  | 113.8 | 113.9 | 113.9 | 114.2 | 113.9 | 113.9 | 113.1 | unvalued: unmodelled chance on hit |  |
| 100 | Fist of the Damned (10804) | 1.5 |  | 109.9 |  | 111.4 | 111.7 | 111.5 | 112.2 | 112.9 | 114.0 | 111.9 | unvalued: unmodelled chance on hit |  |
| 102 | Fist of Stone (17943) | 2.1 |  | 103.9 |  | 106.0 | 106.0 | 106.0 | 105.9 | 105.7 | 105.7 | 105.7 | unvalued: unmodelled chance on hit |  |
| 135 | Keris of Zul'Serak (12582) | 0.0 | 9.3 | 28.2 |  | 37.5 | 37.5 | 37.5 | 37.5 | 37.5 | 37.5 | 37.5 | guide |  |
| 154 | Enchanted Azsharite Felbane Dagger (10697) | 9.7 |  | -3.0 |  | 6.8 | 6.4 | 6.8 | 7.2 | 7.3 | 6.8 | 6.8 | unvalued: unmodelled use |  |
| 158 | Julie's Dagger (6660) | 0.0 |  | 0.6 |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | unvalued: unmodelled chance on hit |  |

## offhand (45 of 2052 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 183.3 |  |  |  | 183.3 | 197.5 | 182.8 | 176.5 | 166.6 | 187.9 | 189.1 | top, top shield, current |  |
| 2 | Observer's Shield (18485) | 153.8 |  |  |  | 153.8 | 184.6 | 153.4 | 149.2 | 141.1 | 158.0 | 159.6 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 159.0 |  |  |  | 159.0 | 160.1 | 159.3 | 152.9 | 149.8 | 178.2 | 166.9 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 169.5 |  |  |  | 169.5 | 169.0 | 169.1 | 164.0 | 154.6 | 174.4 | 175.4 | top, top shield, guide |  |
| 5 | Bulwark of Lost Seasons (278216) | 139.7 |  |  |  | 139.7 | 141.4 | 139.8 | 136.6 | 131.4 | 159.8 | 149.5 | top, top shield |  |
| 6 | The Immovable Object (19321) | 133.0 |  |  |  | 133.0 | 132.9 | 132.7 | 127.4 | 118.1 | 151.1 | 153.2 | top, top shield |  |
| 7 | Rhombeard Protector (13205) | 143.4 |  |  |  | 143.4 | 142.5 | 143.2 | 136.8 | 128.3 | 147.5 | 149.6 | top, top shield |  |
| 8 | Masterwork Shield of Blocking (10271, suffix 1678) | 117.6 |  |  |  | 117.6 | 117.3 | 117.4 | 113.9 | 105.9 | 149.2 | 126.2 | top, top shield |  |
| 8 | Masterwork Shield of the Falcon (10271, suffix 446) | 135.9 |  |  |  | 135.9 | 136.5 | 135.8 | 134.7 | 124.9 | 144.7 | 143.1 | top |  |
| 9 | Hyperion Shield of Blocking (10367, suffix 1677) | 117.6 |  |  |  | 117.6 | 117.3 | 117.4 | 113.9 | 105.9 | 149.2 | 126.2 | top, top shield |  |
| 9 | Hyperion Shield of the Falcon (10367, suffix 446) | 135.9 |  |  |  | 135.9 | 136.5 | 135.8 | 134.7 | 124.9 | 144.7 | 143.1 | top, top shield |  |
| 10 | Exalted Shield of Blocking (14982, suffix 1678) | 117.6 |  |  |  | 117.6 | 117.3 | 117.4 | 113.9 | 105.9 | 149.2 | 126.2 | top, top shield |  |
| 10 | Exalted Shield of the Falcon (14982, suffix 446) | 135.9 |  |  |  | 135.9 | 136.5 | 135.8 | 134.7 | 124.9 | 144.7 | 143.1 | top, top shield |  |
| 11 | Crest of Supremacy (10835) | 136.6 |  |  |  | 136.6 | 137.4 | 136.7 | 135.8 | 128.9 | 149.2 | 143.3 | top, top shield |  |
| 12 | Raptorscale Bulwark (280014) | 138.3 |  |  |  | 138.3 | 137.6 | 138.2 | 131.4 | 126.3 | 147.6 | 146.0 | top, top shield |  |
| 13 | Mercurial Guard of Blocking (10158, suffix 1677) | 116.1 |  |  |  | 116.1 | 115.8 | 115.8 | 112.5 | 104.6 | 147.4 | 124.2 | top |  |
| 13 | Mercurial Guard of the Falcon (10158, suffix 446) | 134.3 |  |  |  | 134.3 | 134.9 | 134.3 | 133.2 | 123.5 | 142.8 | 141.2 | top |  |
| 14 | Draconian Deflector (12602) | 130.6 |  |  |  | 130.6 | 132.0 | 130.7 | 127.2 | 121.9 | 147.2 | 137.9 | top |  |
| 15 | Rattlecage Buckler (14528) | 139.3 |  |  |  | 139.3 | 138.8 | 139.1 | 133.0 | 124.5 | 143.8 | 145.4 | top, top shield |  |
| 16 | Intricately Runed Shield (18696) | 125.4 |  |  |  | 125.4 | 124.9 | 125.0 | 119.9 | 111.4 | 142.5 | 144.9 | top, top shield |  |
| 17 | Skullflame Shield (1168) | 124.1 | 15.6 |  |  | 139.7 | 139.6 | 139.4 | 131.4 | 122.0 | 142.2 | 143.9 | top, top shield, guide |  |
| 18 | Dreadguard's Protector (18756) | 137.1 |  |  |  | 137.1 | 136.2 | 136.8 | 131.5 | 123.4 | 142.2 | 143.8 | top |  |
| 19 | Triumphant Shield of the Falcon (15687, suffix 444) | 134.5 |  |  |  | 134.5 | 135.1 | 134.4 | 133.3 | 123.5 | 143.3 | 141.7 | top |  |
| 20 | Draconian Aegis of the Legion (22336) | 136.9 |  |  |  | 136.9 | 135.7 | 136.5 | 129.9 | 121.3 | 141.8 | 143.3 | top |  |
| 21 | Barrier Shield (18499) | 113.0 |  |  |  | 113.0 | 113.1 | 112.7 | 108.3 | 99.7 | 143.2 | 133.7 | top |  |
| 22 | Sacred Protector (16998) | 137.6 |  |  |  | 137.6 | 137.3 | 137.3 | 131.6 | 122.9 | 142.2 | 143.1 | top |  |
| 23 | Bloodfur Bulwark (280063) | 116.6 |  |  |  | 116.6 | 116.7 | 116.4 | 112.1 | 103.6 | 142.5 | 131.8 | top |  |
| 24 | Blackskull Shield (1169) | 139.8 |  |  |  | 139.8 | 138.2 | 139.4 | 135.5 | 127.9 | 141.1 | 142.3 | top, top shield |  |
| 25 | Demon Guard of the Falcon (10366, suffix 443) | 130.0 |  |  |  | 130.0 | 130.5 | 129.9 | 128.5 | 119.1 | 137.8 | 136.4 | top |  |
| 89 | Scepter of Interminable Focus (22329) | 41.0 |  |  |  | 41.0 | 56.7 | 41.1 | 44.0 | 44.4 | 41.2 | 41.3 | top held |  |
| 90 | Skull of Burning Shadows (13524) | 23.0 |  |  |  | 23.0 | 54.1 | 22.8 | 23.4 | 23.2 | 21.4 | 21.2 | top held |  |
| 92 | Cloud Stone (17737) | 25.9 |  |  |  | 25.9 | 50.6 | 25.8 | 27.2 | 27.4 | 25.8 | 25.9 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 46.5 |  |  |  | 46.5 | 45.3 | 46.6 | 46.8 | 46.2 | 46.5 | 46.0 | top held, unvalued: unmodelled use |  |
| 94 | Tome of Knowledge (13385) | 38.0 |  |  |  | 38.0 | 38.1 | 38.1 | 42.4 | 40.8 | 40.9 | 37.8 | top held |  |
| 95 | Despair's End (278405) | 39.5 |  |  |  | 39.5 | 38.6 | 39.5 | 40.1 | 39.6 | 39.5 | 38.5 | top held |  |
| 96 | Obsidian Bauble (18316) | 36.9 |  |  |  | 36.9 | 36.0 | 36.9 | 37.8 | 37.9 | 37.0 | 37.0 | top held |  |
| 97 | High Councillor's Scepter of the Falcon (15941, suffix 444) | 29.8 |  |  |  | 29.8 | 30.5 | 30.0 | 34.8 | 32.7 | 33.4 | 29.9 | top held |  |
| 98 | Master's Rod of the Falcon (15942, suffix 444) | 29.8 |  |  |  | 29.8 | 30.5 | 30.0 | 34.8 | 32.7 | 33.4 | 29.9 | top held |  |
| 99 | Eternal Rod of the Falcon (15989, suffix 444) | 29.8 |  |  |  | 29.8 | 30.5 | 30.0 | 34.8 | 32.7 | 33.4 | 29.9 | top held |  |
| 100 | Spellbound Tome (18695) | 32.7 |  |  |  | 32.7 | 32.3 | 32.8 | 33.5 | 33.1 | 32.7 | 32.4 | top held |  |
| 101 | Tome of the Lost (22253) | 33.4 |  |  |  | 33.4 | 32.2 | 33.4 | 33.5 | 33.2 | 33.4 | 32.9 | top held |  |
| 109 | Insurgent's Manifesto (271932) | 30.3 |  |  |  | 30.3 | 29.7 | 30.3 | 30.9 | 30.5 | 30.4 | 29.2 | top held |  |
| 113 | Book of the Dead (13353) | 28.9 |  |  |  | 28.9 | 28.9 | 29.2 | 29.6 | 29.1 | 28.9 | 28.4 | unvalued: unmodelled use |  |
| 145 | Furbolg Medicine Pouch (16768) | 7.4 |  |  |  | 7.4 | 7.4 | 7.4 | 7.8 | 7.6 | 7.5 | 6.8 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -11.4 |  |  |  | -11.4 | -12.4 | -11.3 | -17.7 | -15.4 | -16.5 | -11.6 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 19.0 |  |  | 19.0 | 19.0 | 19.0 | 19.0 | 19.0 | 19.0 | 19.0 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

