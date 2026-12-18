# Shortlist: shaman_warden_max_threat

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b02627012ae26906bc66`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.2% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 47.7% (below uncrushable).

Final set: hit 10.0% (above 8% hit), Defense 328.0 (below 440 Defense), miss+dodge+parry+block 47.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 14.9449, Crit 9.0747, Hit 9.0274, MeleeHaste 7.3594, Parry 6.5194, Dodge 5.4469
- below 8% hit: Hit 33.1543, Expertise 24.5935, MeleeHaste 12.9175, Crit 10.0953, Parry 8.2147, Dodge 7.7354
- above 8% hit: Expertise 16.7868, MeleeHaste 8.3566, Hit 8.0451, Crit 7.3840, Parry 5.7881, Dodge 4.9226
- below 440 Defense: Expertise 14.0070, Crit 7.9286, MeleeHaste 7.0768, Hit 6.1138, Parry 4.6703, Dodge 4.4371
- above 440 Defense: Expertise 14.1511, Hit 8.3331, Crit 7.4247, Parry 6.7980, Dodge 5.2839, MeleeHaste 4.8813
- below uncrushable: Expertise 16.2914, Parry 10.5635, Dodge 9.9037, Hit 9.6867, Crit 8.5757, MeleeHaste 7.8442
- above uncrushable: Expertise 16.2806, Hit 8.6363, Crit 8.5606, MeleeHaste 7.8445, Parry 4.2810, Dodge 3.9860

## head (42 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 68.9 |  |  |  | 68.9 | 117.4 | 68.4 | 72.6 | 64.2 | 64.3 | 53.1 | top |  |
| 2 | Starsong Circlet (278457) | 63.4 |  |  |  | 63.4 | 114.2 | 60.6 | 60.4 | 51.3 | 55.4 | 52.8 | top |  |
| 3 | Mask of the Unforgiven (13404) | 48.7 |  |  |  | 48.7 | 100.7 | 44.6 | 43.6 | 42.6 | 45.9 | 38.4 | top |  |
| 4 | Spiritcaller Headdress (280963) | 64.8 |  |  | 3.3 | 68.1 | 99.2 | 65.8 | 66.1 | 53.6 | 55.3 | 53.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Mask of Festering Madness (278237) | 54.6 |  |  |  | 54.6 | 98.4 | 55.1 | 60.7 | 52.4 | 53.3 | 43.3 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 73.7 |  |  |  | 73.7 | 97.5 | 74.1 | 77.4 | 68.0 | 70.4 | 64.0 | top | yes |
| 7 | Helm of the Murkwatch (278417) | 65.1 |  |  |  | 65.1 | 96.8 | 62.4 | 60.5 | 54.2 | 49.1 | 47.1 | top |  |
| 8 | Spiritcaller Crown (280957) | 73.3 |  |  | 4.0 | 77.3 | 89.0 | 77.6 | 75.5 | 66.5 | 61.5 | 60.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Roostkeeper's Visage (278273) | 67.8 |  |  |  | 67.8 | 83.1 | 68.7 | 72.0 | 60.7 | 59.9 | 50.0 | top |  |
| 10 | Crown of the Hollow Queen (278615) | 51.1 |  |  |  | 51.1 | 81.0 | 48.8 | 49.2 | 42.5 | 43.7 | 42.2 | top |  |
| 11 | Outlaw's Collar (279253) | 63.1 |  |  |  | 63.1 | 75.4 | 61.5 | 70.8 | 55.7 | 51.7 | 45.2 | top |  |
| 12 | Tattered Leather Hood (18698) | 45.7 |  |  |  | 45.7 | 74.9 | 45.0 | 48.6 | 39.8 | 35.6 | 31.3 | top |  |
| 13 | Howling Peak Helm (279515) | 56.6 |  |  |  | 56.6 | 71.4 | 56.6 | 61.7 | 52.0 | 50.0 | 41.6 | top |  |
| 14 | Helm of Narv (2245) | 60.1 |  |  |  | 60.1 | 70.2 | 60.8 | 67.9 | 52.3 | 45.4 | 39.6 | top, guide |  |
| 15 | Scarlet Executioner's Guise (284086) | 30.2 |  |  |  | 30.2 | 68.4 | 28.5 | 24.9 | 26.7 | 28.5 | 26.6 | top |  |
| 16 | Mask of the Dreadmother (278936) | 54.6 |  |  |  | 54.6 | 67.9 | 54.9 | 62.8 | 51.2 | 51.2 | 38.1 | top |  |
| 17 | Carrion Scorpid Helm (18479) | 41.8 |  |  |  | 41.8 | 67.7 | 40.6 | 39.2 | 34.6 | 31.4 | 29.8 | top |  |
| 18 | Helmet of Ten Storms (16947) | 64.7 |  |  |  | 64.7 | 67.3 | 60.9 | 62.3 | 52.0 | 47.5 | 45.7 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blue Dragonscale Helm (252604) | 39.6 |  |  |  | 39.6 | 66.8 | 37.4 | 31.9 | 33.9 | 34.5 | 32.9 | top |  |
| 20 | Face of The Five Thunders (227021) | 59.6 |  |  | 3.0 | 62.5 | 66.8 | 59.5 | 59.6 | 52.3 | 48.4 | 47.7 | top |  |
| 21 | Dinofrill Casque (280019) | 55.9 |  |  |  | 55.9 | 65.8 | 54.9 | 61.1 | 48.1 | 44.1 | 38.7 | top, guide |  |
| 22 | Coif of The Five Thunders (227002) | 54.8 |  |  | 3.0 | 57.7 | 64.1 | 54.1 | 54.0 | 46.1 | 47.9 | 47.3 | top |  |
| 23 | Warbear Helm (252485) | 55.5 |  |  |  | 55.5 | 64.0 | 56.0 | 63.4 | 48.9 | 41.9 | 37.3 | top |  |
| 25 | Beaststalker's Cap (16677) | 49.2 |  |  | 3.6 | 52.9 | 63.7 | 52.9 | 57.6 | 47.5 | 44.3 | 38.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Skyfury Helm (20134) | 59.8 |  |  |  | 59.8 | 63.1 | 56.0 | 57.1 | 48.4 | 44.5 | 43.9 | top |  |
| 28 | Black Dragonscale Helm (252605) | 49.2 |  |  |  | 49.2 | 62.5 | 46.2 | 46.3 | 45.4 | 49.1 | 42.6 | top, current |  |
| 29 | Phantomspeaker Mask (278450) | 59.5 |  |  |  | 59.5 | 62.4 | 55.6 | 55.6 | 47.9 | 43.3 | 42.7 | top |  |
| 30 | Backwood Helm (18421) | 49.5 |  |  |  | 49.5 | 60.8 | 48.0 | 52.1 | 43.8 | 43.3 | 37.4 | guide |  |
| 31 | Savage Gladiator Helm (11729) | 48.8 |  |  | 5.1 | 53.8 | 60.6 | 54.1 | 59.2 | 46.7 | 40.5 | 36.5 | top, guide |  |
| 33 | Crown of Tyranny (13359) | 56.4 |  |  |  | 56.4 | 58.8 | 54.4 | 57.2 | 45.5 | 39.0 | 38.5 | top |  |
| 34 | Defias Enforcer's Mask (287019) | 47.0 |  |  |  | 47.0 | 57.7 | 48.7 | 48.5 | 40.4 | 37.0 | 36.7 | unvalued: set not in the sim |  |
| 36 | Crown of The Five Thunders (227013) | 50.9 |  |  | 3.0 | 53.9 | 56.5 | 50.6 | 50.8 | 43.8 | 40.1 | 39.5 | top |  |
| 38 | Tempestwing Circlet (278280) | 51.4 |  |  |  | 51.4 | 55.6 | 46.9 | 47.6 | 43.6 | 42.1 | 41.7 | top |  |
| 42 | Shadowcraft Cap (16707) | 39.2 |  |  | 3.6 | 42.9 | 53.7 | 43.8 | 50.4 | 40.0 | 37.3 | 31.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Spiritcaller Helmet (280951) | 49.7 |  |  | 0.8 | 50.5 | 52.5 | 49.0 | 49.0 | 40.5 | 34.1 | 33.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Coif of Elements (16667) | 43.7 |  |  | 3.8 | 47.5 | 49.9 | 45.6 | 44.4 | 39.7 | 35.9 | 35.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Mask (16698) | 33.0 |  |  | 3.8 | 36.8 | 38.8 | 35.1 | 35.6 | 31.8 | 28.5 | 28.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Cowl (16720) | 29.3 |  |  | 5.6 | 35.0 | 36.5 | 33.3 | 32.9 | 30.0 | 27.5 | 27.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 29.6 |  |  | 3.8 | 33.4 | 35.3 | 31.4 | 30.4 | 29.4 | 27.4 | 27.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Crown (16693) | 29.0 |  |  | 3.8 | 32.8 | 34.1 | 31.0 | 31.1 | 28.1 | 25.3 | 25.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Twilight Cultist Cowl (20408) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | 2.5 | 2.0 | 1.7 | 1.7 | unvalued: set not in the sim |  |
| 185 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 31.5 |  |  |  | 31.5 | 76.3 | 30.7 | 31.8 | 30.2 | 31.3 | 26.0 | top |  |
| 2 | Gorget of Remorse (278475) | 42.7 |  |  |  | 42.7 | 66.5 | 44.1 | 42.4 | 38.5 | 38.0 | 37.3 | top |  |
| 3 | Locket of Forbidden Love (279498) | 43.6 |  |  |  | 43.6 | 60.0 | 43.5 | 45.2 | 40.1 | 42.8 | 39.8 | top | yes |
| 4 | Onyxia Tooth Pendant (18404) | 29.7 |  |  |  | 29.7 | 58.4 | 27.4 | 29.0 | 26.9 | 28.4 | 25.2 | top |  |
| 5 | Horn of Ve'han (275736) | 23.7 |  |  |  | 23.7 | 57.3 | 22.2 | 22.1 | 22.0 | 24.0 | 18.3 | top |  |
| 6 | Skywarden Pendant (278298) | 25.9 |  |  |  | 25.9 | 57.3 | 24.9 | 26.8 | 25.4 | 27.7 | 22.8 | top |  |
| 7 | Star of Mystaria (12103) | 21.9 |  |  |  | 21.9 | 53.4 | 20.0 | 18.3 | 19.2 | 19.4 | 18.0 | top |  |
| 8 | Great Bear's Mark (278323) | 38.2 |  |  |  | 38.2 | 51.0 | 39.8 | 40.4 | 35.3 | 36.2 | 31.8 | top, current |  |
| 9 | King's Covenant (278495) | 21.5 |  |  |  | 21.5 | 50.9 | 20.3 | 17.3 | 20.6 | 22.6 | 21.2 | top |  |
| 10 | Nacreous Shell Necklace (22403) | 22.6 |  |  |  | 22.6 | 47.8 | 21.1 | 19.7 | 20.2 | 20.1 | 18.9 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 22.5 |  |  |  | 22.5 | 46.6 | 21.4 | 21.7 | 19.1 | 17.2 | 16.0 | top |  |
| 12 | Beads of Ogre Might (22150) | 20.8 |  |  |  | 20.8 | 45.7 | 19.8 | 19.0 | 18.6 | 18.3 | 17.2 | top |  |
| 13 | Pendant of Celerity (22340) | 13.7 |  |  |  | 13.7 | 43.1 | 13.4 | 13.5 | 14.7 | 17.6 | 13.6 | top |  |
| 14 | Sentimental Locket (276740) | 15.4 |  |  |  | 15.4 | 40.1 | 14.5 | 13.9 | 14.2 | 16.1 | 14.0 | top |  |
| 15 | Oath of Elune (278538) | 29.1 |  |  |  | 29.1 | 34.2 | 28.3 | 31.6 | 26.4 | 29.3 | 19.0 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 23.5 |  |  |  | 23.5 | 34.2 | 24.8 | 30.2 | 24.7 | 25.0 | 19.3 | top, guide |  |
| 17 | Shockseed Amulet (278546) | 29.0 |  |  |  | 29.0 | 34.0 | 27.3 | 31.0 | 22.5 | 24.8 | 24.5 | top |  |
| 18 | Whisperchain Amulet (278453) | 29.1 |  |  |  | 29.1 | 30.8 | 27.4 | 31.5 | 24.3 | 22.8 | 21.5 | top |  |
| 19 | Eskhandar's Collar (18205) | 25.6 |  |  | 3.0 | 28.6 | 30.4 | 26.9 | 29.4 | 24.5 | 22.7 | 22.6 | top |  |
| 20 | Riptide Pendant (278933) | 26.6 |  |  |  | 26.6 | 28.9 | 24.9 | 27.0 | 22.8 | 21.5 | 21.3 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 22.1 |  |  |  | 22.1 | 26.9 | 22.5 | 26.4 | 20.5 | 18.2 | 15.7 | top |  |
| 22 | Scout's Medallion (19534) | 17.4 |  |  |  | 17.4 | 25.2 | 18.4 | 23.0 | 18.0 | 17.6 | 13.1 | top |  |
| 23 | Lady Maye's Pendant (14558) | 21.9 |  |  |  | 21.9 | 23.4 | 20.6 | 20.8 | 19.2 | 17.2 | 17.1 | top |  |
| 24 | Talisman of Evasion (13177) | 11.1 |  |  |  | 11.1 | 20.4 | 11.0 | 13.0 | 13.8 | 23.0 | 9.6 | top, guide |  |
| 25 | Umbrinoth's Heart (278913) | 21.0 |  |  |  | 21.0 | 22.4 | 20.2 | 21.5 | 18.0 | 15.5 | 15.3 | top |  |
| 27 | Seed of Unreason (278271) | 19.4 |  |  |  | 19.4 | 22.0 | 17.3 | 17.1 | 17.4 | 19.0 | 19.0 | top |  |
| 28 | Prismatic Pendant of the Beast (12048, suffix 990309) | 17.9 |  |  |  | 17.9 | 21.8 | 18.2 | 21.6 | 16.6 | 14.6 | 12.4 | top |  |
| 29 | Abyssal War Beads (20695) | 19.3 |  |  |  | 19.3 | 19.9 | 19.2 | 21.7 | 16.2 | 12.5 | 12.4 | top |  |
| 30 | Frostwolf Legionnaire's Pendant (19095) | 18.9 |  |  |  | 18.9 | 19.4 | 18.8 | 21.3 | 15.8 | 12.1 | 12.0 | top |  |
| 35 | Evil Eye Pendant (18381) | 9.3 |  |  |  | 9.3 | 20.4 | 10.1 | 14.1 | 13.6 | 19.8 | 9.4 | top, guide |  |
| 36 | Verek's Collar (11755) | 16.2 |  |  |  | 16.2 | 20.3 | 15.5 | 16.7 | 15.3 | 19.9 | 11.3 | top, guide |  |
| 84 | Lei of Lilies (1315) | 10.4 |  |  |  | 10.4 | 10.4 | 10.2 | 12.1 | 8.2 | 5.7 | 5.7 | unvalued: unmodelled use |  |

## shoulder (44 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 56.1 |  |  |  | 56.1 | 93.0 | 54.9 | 56.0 | 50.3 | 49.5 | 42.4 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 54.1 |  |  |  | 54.1 | 92.7 | 51.0 | 46.0 | 45.7 | 44.4 | 42.3 | top |  |
| 3 | Auroral Epaulets (278607) | 38.7 |  |  |  | 38.7 | 92.2 | 36.1 | 30.0 | 34.8 | 37.6 | 35.0 | top |  |
| 4 | Deepburn Mantle (278946) | 46.7 |  |  |  | 46.7 | 86.4 | 43.6 | 42.2 | 40.6 | 41.0 | 38.9 | top |  |
| 5 | Spiritcaller Spaulders (280956) | 66.3 |  |  | 4.0 | 70.4 | 83.9 | 71.3 | 67.9 | 60.8 | 57.7 | 57.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 6 | Dreamless Sky Epaulets (278441) | 42.8 |  |  |  | 42.8 | 79.1 | 40.2 | 37.2 | 37.8 | 37.2 | 35.4 | top |  |
| 7 | Spaulders of Lost Paths (278421) | 41.3 |  |  |  | 41.3 | 74.8 | 41.3 | 44.6 | 38.4 | 37.4 | 30.9 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 45.1 |  |  | 3.0 | 48.0 | 74.3 | 46.0 | 43.1 | 40.7 | 38.4 | 36.8 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 42.1 |  |  | 5.1 | 47.1 | 72.1 | 45.8 | 45.0 | 39.5 | 35.6 | 34.1 | top |  |
| 10 | Truestrike Shoulders (12927) | 34.4 |  |  |  | 34.4 | 71.4 | 32.8 | 30.7 | 29.4 | 28.4 | 26.7 | top |  |
| 11 | Skyhowl Spaulder (278959) | 39.8 |  |  |  | 39.8 | 71.3 | 37.9 | 35.0 | 30.5 | 38.3 | 36.6 | top |  |
| 12 | Twin Fang Mantle (278660) | 47.3 |  |  |  | 47.3 | 68.5 | 46.8 | 49.6 | 43.4 | 41.8 | 36.7 | top |  |
| 13 | Spaulders of The Five Thunders (227019) | 51.0 |  |  | 3.0 | 54.0 | 65.5 | 54.8 | 51.3 | 46.5 | 44.9 | 44.4 | top |  |
| 14 | Defiler's Chain Pauldrons (20158) | 49.5 |  |  | 4.6 | 54.1 | 65.0 | 53.9 | 57.9 | 48.9 | 46.2 | 39.9 | top, guide |  |
| 15 | Darkspear Epaulets (272106) | 48.7 |  |  |  | 48.7 | 63.9 | 48.5 | 54.5 | 44.9 | 45.4 | 37.1 | top, current |  |
| 16 | Hermit's Pauldron (275737) | 29.1 |  |  |  | 29.1 | 61.6 | 27.6 | 23.5 | 24.2 | 25.0 | 23.3 | top |  |
| 17 | Spiritcaller Mantle (280962) | 54.5 |  |  | 3.3 | 57.8 | 60.9 | 54.8 | 54.7 | 47.5 | 43.2 | 42.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Defiler's Mail Pauldrons (20203) | 49.1 |  |  | 4.6 | 53.7 | 60.6 | 53.1 | 55.0 | 46.9 | 42.8 | 39.4 | top |  |
| 19 | Defiler's Leather Shoulders (20194) | 43.7 |  |  | 4.6 | 48.3 | 58.7 | 49.2 | 54.0 | 44.2 | 41.5 | 35.8 | top |  |
| 20 | Skullforged Pauldrons (278925) | 45.9 |  |  |  | 45.9 | 58.0 | 45.7 | 48.4 | 41.9 | 41.2 | 34.3 | top |  |
| 21 | Defiler's Lizardhide Shoulders (20175) | 45.7 |  |  | 4.6 | 50.3 | 58.0 | 50.1 | 52.8 | 44.8 | 41.5 | 37.6 | top |  |
| 23 | Mantle of the Greatstag (278212) | 45.1 |  |  |  | 45.1 | 56.7 | 45.2 | 52.2 | 42.6 | 43.7 | 30.7 | top |  |
| 24 | Darkspear Pauldrons (272105) | 41.1 |  |  |  | 41.1 | 56.2 | 41.0 | 48.0 | 39.6 | 40.9 | 32.7 | top |  |
| 25 | Spaulders of Containment (287022) | 45.5 |  |  |  | 45.5 | 55.9 | 47.0 | 45.4 | 38.3 | 35.6 | 35.2 | top |  |
| 27 | Spiritcaller Spaulders (273934) | 47.2 |  |  | 4.0 | 51.2 | 53.6 | 50.2 | 50.7 | 42.8 | 37.0 | 36.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Spiritcaller Mantle (276540) | 47.8 |  |  | 3.3 | 51.1 | 53.6 | 48.2 | 48.4 | 41.9 | 38.2 | 37.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Mantle of Malignant Ascension (279482) | 44.7 |  |  |  | 44.7 | 48.7 | 41.9 | 42.0 | 37.8 | 35.9 | 35.4 | top |  |
| 31 | Gravesilk Mantle (278942) | 46.5 |  |  |  | 46.5 | 48.2 | 45.2 | 45.7 | 37.3 | 30.9 | 30.3 | top |  |
| 32 | Beaststalker's Mantle (16679) | 38.0 |  |  | 3.6 | 41.6 | 47.6 | 41.5 | 44.5 | 36.0 | 32.2 | 28.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Shadowcraft Spaulders (16708) | 27.4 |  |  | 3.6 | 31.0 | 47.3 | 32.1 | 36.8 | 31.0 | 31.6 | 24.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Bone Golem Shoulders (18686) | 35.9 |  |  |  | 35.9 | 46.2 | 36.1 | 38.8 | 33.1 | 32.5 | 26.6 | guide |  |
| 39 | Spiritcaller Epaulets (280944) | 43.4 |  |  | 0.8 | 44.2 | 45.7 | 42.7 | 42.3 | 35.3 | 29.9 | 29.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Defiler's Epaulets (20176) | 38.0 |  |  | 4.6 | 42.5 | 44.4 | 41.4 | 42.0 | 35.9 | 31.0 | 30.6 | set partner |  |
| 45 | Pauldrons of Elements (16669) | 36.0 |  |  | 3.8 | 39.8 | 42.4 | 38.4 | 39.0 | 31.1 | 29.6 | 29.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (273938) | 37.7 |  |  | 0.8 | 38.5 | 39.7 | 37.2 | 36.9 | 30.8 | 26.0 | 25.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Stormshroud Shoulders (15058) | 32.8 |  |  | 1.6 | 34.4 | 37.7 | 32.0 | 33.3 | 28.4 | 30.5 | 24.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 57 | Mantle of The Five Thunders (227011) | 33.4 |  |  | 3.0 | 36.4 | 37.5 | 35.1 | 34.5 | 29.3 | 25.4 | 24.9 | set partner |  |
| 65 | Necropile Mantle (14633) | 28.2 |  |  | 5.8 | 34.0 | 35.1 | 33.1 | 34.8 | 29.2 | 24.9 | 24.7 | set partner |  |
| 78 | Dreadmist Mantle (16701) | 27.3 |  |  | 3.8 | 31.2 | 32.6 | 30.1 | 30.9 | 26.9 | 23.5 | 23.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Wildheart Spaulders (16718) | 24.9 |  |  | 5.6 | 30.6 | 31.8 | 29.2 | 28.7 | 26.3 | 24.0 | 23.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Defias Enforcer's Shoulderpads (276741) | 28.6 |  |  |  | 28.6 | 30.0 | 27.6 | 29.3 | 23.4 | 20.3 | 20.1 | unvalued: set not in the sim |  |
| 116 | Magister's Mantle (16689) | 20.9 |  |  | 3.8 | 24.7 | 26.1 | 23.2 | 22.2 | 21.8 | 20.7 | 20.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Devout Mantle (16695) | 17.0 |  |  | 3.8 | 20.9 | 21.9 | 19.4 | 18.2 | 18.3 | 17.7 | 17.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 2.7 |  |  |  | 2.7 | 2.7 | 2.6 | 2.3 | 1.9 | 1.6 | 1.5 | unvalued: set not in the sim |  |

## back (28 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 32.9 |  |  |  | 32.9 | 73.6 | 32.7 | 35.1 | 32.4 | 34.0 | 27.2 | top |  |
| 2 | Regent's Veil (278550) | 37.5 |  |  |  | 37.5 | 63.8 | 36.1 | 38.0 | 32.7 | 30.7 | 26.0 | top |  |
| 3 | Cloak of the Unerring (278412) | 34.0 |  |  |  | 34.0 | 63.0 | 33.4 | 34.5 | 31.2 | 30.4 | 27.0 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 43.3 |  |  |  | 43.3 | 62.7 | 45.9 | 43.8 | 40.8 | 45.5 | 39.3 | top, current | yes |
| 5 | Eskhandar's Pelt (18204) | 33.8 |  |  | 3.0 | 36.8 | 62.4 | 34.0 | 34.0 | 31.7 | 31.5 | 30.3 | top |  |
| 6 | Astral Veil (278539) | 33.2 |  |  |  | 33.2 | 61.8 | 31.5 | 29.8 | 29.4 | 28.6 | 27.1 | top |  |
| 7 | Decayer's Drape (278270) | 27.4 |  |  |  | 27.4 | 57.3 | 26.3 | 27.3 | 20.6 | 27.0 | 25.6 | top |  |
| 8 | Stalwart Cloak (272415) | 29.4 |  |  |  | 29.4 | 53.5 | 28.2 | 27.9 | 24.1 | 21.2 | 20.0 | top |  |
| 9 | Howler's Furs (272414) | 24.7 |  |  |  | 24.7 | 49.8 | 23.7 | 22.7 | 21.6 | 20.9 | 19.8 | top |  |
| 10 | Arcanoweave Cloak (272411) | 19.9 |  |  |  | 19.9 | 45.8 | 18.4 | 15.4 | 18.2 | 19.8 | 18.6 | top |  |
| 11 | Cloak of Wild Majesty (280205) | 29.2 |  |  |  | 29.2 | 40.2 | 29.6 | 28.2 | 22.3 | 23.3 | 22.8 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 29.1 |  |  |  | 29.1 | 35.9 | 29.0 | 32.1 | 27.3 | 26.0 | 22.6 | top |  |
| 13 | Cloak of Flames (3475) | 11.3 |  |  |  | 11.3 | 35.5 | 10.3 | 8.2 | 10.0 | 11.1 | 10.0 | top |  |
| 14 | Shifting Cloak (18511) | 24.0 |  |  |  | 24.0 | 35.1 | 24.5 | 28.4 | 24.4 | 29.3 | 18.3 | top, guide |  |
| 15 | Cloak of the Tidemistress (276737) | 22.5 |  |  |  | 22.5 | 34.5 | 21.8 | 22.5 | 18.2 | 15.0 | 14.3 | top |  |
| 16 | Drape of the Black Thorn (278215) | 31.1 |  |  |  | 31.1 | 33.1 | 29.4 | 31.9 | 25.9 | 23.4 | 23.2 | top |  |
| 17 | Pale Moon Cloak (18734) | 24.8 |  |  |  | 24.8 | 32.7 | 24.4 | 27.1 | 21.0 | 18.7 | 17.1 | top |  |
| 18 | Stoneskin Gargoyle Cape (13397) | 25.6 |  |  |  | 25.6 | 30.3 | 25.9 | 29.3 | 22.8 | 19.9 | 17.4 | top, guide |  |
| 19 | Sapphiron Drape (17078) | 27.1 |  |  |  | 27.1 | 29.6 | 25.6 | 26.4 | 23.3 | 21.9 | 21.6 | top |  |
| 20 | Fel Cape (279269) | 28.0 |  |  |  | 28.0 | 28.9 | 26.1 | 29.1 | 22.4 | 19.2 | 19.0 | top |  |
| 21 | Chromatic Cloak (18509) | 26.3 |  |  |  | 26.3 | 27.2 | 24.5 | 28.5 | 21.3 | 20.3 | 18.8 | top |  |
| 23 | Predator's Shroud (287044) | 22.8 |  |  |  | 22.8 | 27.8 | 23.3 | 27.1 | 20.9 | 18.5 | 15.7 | top |  |
| 24 | Phantom Commander Cloak (278259) | 15.1 |  |  |  | 15.1 | 27.5 | 16.7 | 20.8 | 18.3 | 21.5 | 14.7 | top |  |
| 25 | Shadow Prowler's Cloak (22269) | 19.0 |  |  |  | 19.0 | 27.3 | 19.9 | 24.3 | 19.2 | 19.1 | 14.3 | top |  |
| 26 | The Emperor's New Cape (11930) | 22.4 |  |  |  | 22.4 | 26.4 | 22.7 | 26.8 | 19.9 | 16.7 | 14.2 | top, guide |  |
| 27 | Deathguard's Cloak (20068) | 22.4 |  |  |  | 22.4 | 26.2 | 22.7 | 25.2 | 20.2 | 18.2 | 16.6 | top |  |
| 28 | Cloak of Earth and Sky (279270) | 24.1 |  |  |  | 24.1 | 25.4 | 23.7 | 26.0 | 19.9 | 15.9 | 15.6 | top |  |
| 30 | Redoubt Cloak (18495) | 19.9 |  |  |  | 19.9 | 23.0 | 19.5 | 22.8 | 17.9 | 17.8 | 11.7 | guide |  |

## chest (41 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 61.9 |  |  |  | 61.9 | 140.7 | 64.4 | 63.7 | 63.2 | 73.0 | 59.5 | top |  |
| 2 | Tunic of the Restless (278449) | 60.7 |  |  |  | 60.7 | 108.2 | 61.1 | 68.4 | 57.5 | 58.3 | 46.3 | top |  |
| 3 | Blightbark Hauberk (278251) | 65.2 |  |  |  | 65.2 | 106.9 | 62.3 | 58.2 | 54.4 | 51.3 | 48.8 | top |  |
| 4 | Ritualforged Breastplate (280210) | 74.8 |  |  |  | 74.8 | 103.3 | 72.5 | 69.9 | 62.7 | 57.4 | 55.4 | top |  |
| 5 | Wildfang Chainmail (278544) | 65.5 |  |  |  | 65.5 | 102.4 | 64.1 | 65.3 | 58.7 | 57.8 | 49.5 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 65.5 |  |  |  | 65.5 | 102.3 | 63.0 | 66.6 | 59.4 | 60.6 | 53.7 | top |  |
| 7 | Furbolg Rib Protector (280084) | 54.2 |  |  |  | 54.2 | 100.9 | 53.6 | 55.2 | 48.8 | 48.3 | 40.4 | top, guide |  |
| 8 | Robe of Withered Boughs (278236) | 49.2 |  |  |  | 49.2 | 100.6 | 46.5 | 42.6 | 43.7 | 43.9 | 41.3 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 59.4 |  |  |  | 59.4 | 100.0 | 60.1 | 66.0 | 56.8 | 56.5 | 46.5 | top |  |
| 10 | Cuirass of the Broken Oath (278275) | 76.1 |  |  |  | 76.1 | 92.3 | 73.7 | 79.4 | 67.2 | 65.8 | 57.2 | top | yes |
| 11 | Dawn Armor (252483) | 44.2 |  |  |  | 44.2 | 88.8 | 43.9 | 48.6 | 45.5 | 52.6 | 40.5 | top |  |
| 12 | Robes of Dark Summons (280057) | 41.8 |  |  |  | 41.8 | 87.2 | 40.0 | 38.0 | 36.5 | 35.3 | 33.0 | top |  |
| 13 | Spiritcaller Armor (280955) | 74.4 |  |  | 4.0 | 78.4 | 83.0 | 74.9 | 74.5 | 65.2 | 59.5 | 58.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Onyxia Scale Breastplate (15141) | 69.2 |  |  |  | 69.2 | 79.7 | 66.9 | 68.9 | 58.5 | 56.1 | 50.9 | top, current |  |
| 15 | Savage Gladiator Chain (11726) | 62.7 |  |  | 5.1 | 67.8 | 77.9 | 65.7 | 70.1 | 58.7 | 56.3 | 51.5 | top, guide |  |
| 16 | Shadowcraft Tunic (16721) | 41.1 |  |  | 3.6 | 44.7 | 77.7 | 45.4 | 50.2 | 43.4 | 44.2 | 35.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Embrace (280961) | 69.1 |  |  | 3.3 | 72.4 | 76.3 | 69.0 | 68.8 | 59.1 | 53.2 | 52.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Cutthroat Chestguard (276739) | 50.7 |  |  |  | 50.7 | 75.9 | 49.3 | 48.7 | 41.3 | 36.2 | 34.7 | top |  |
| 19 | Chain of The Five Thunders (227024) | 64.5 |  |  | 3.0 | 67.4 | 71.9 | 64.3 | 63.8 | 56.1 | 51.9 | 51.1 | top |  |
| 20 | Dreambound Husk (278429) | 55.7 |  |  |  | 55.7 | 70.5 | 55.9 | 62.3 | 53.2 | 55.8 | 41.2 | top |  |
| 21 | Breastplate of the Drowned Moon (278931) | 64.7 |  |  |  | 64.7 | 69.6 | 60.4 | 58.6 | 53.0 | 50.5 | 49.7 | top |  |
| 22 | Chain of the Dark Elder (278314) | 54.3 |  |  |  | 54.3 | 68.9 | 54.3 | 53.8 | 50.5 | 52.3 | 45.9 | top |  |
| 23 | Beaststalker's Tunic (16674) | 52.3 |  |  | 3.6 | 55.9 | 68.0 | 56.0 | 59.8 | 50.5 | 48.2 | 41.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ogre Forged Hauberk (18530) | 55.5 |  |  |  | 55.5 | 67.9 | 54.3 | 58.2 | 49.2 | 48.5 | 42.1 | top, guide |  |
| 25 | Scales of the Devourer (282027) | 54.0 |  |  |  | 54.0 | 64.0 | 54.6 | 57.8 | 47.4 | 43.5 | 38.6 | top |  |
| 26 | Spiritcaller Breastplate (280950) | 58.6 |  |  | 0.8 | 59.4 | 61.2 | 57.2 | 56.7 | 47.3 | 39.9 | 39.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Vest of The Five Thunders (227004) | 50.4 |  |  | 3.0 | 53.3 | 60.0 | 51.2 | 51.5 | 40.3 | 43.0 | 42.3 | top |  |
| 28 | Tunic of The Five Thunders (227016) | 54.2 |  |  | 3.0 | 57.2 | 59.9 | 53.9 | 53.7 | 46.1 | 42.0 | 41.4 | top |  |
| 29 | Starshaper Vestments (278307) | 54.6 |  |  |  | 54.6 | 59.6 | 51.5 | 51.3 | 46.4 | 43.8 | 43.1 | top |  |
| 30 | Royal Decorated Armor (11820) | 52.4 |  |  |  | 52.4 | 59.3 | 52.6 | 57.3 | 44.3 | 37.8 | 33.7 | top |  |
| 33 | Bloodmail Hauberk (14611) | 48.2 |  |  | 5.0 | 53.2 | 57.1 | 51.4 | 50.3 | 44.5 | 44.1 | 37.6 | set partner |  |
| 34 | Vest of Elements (16666) | 47.5 |  |  | 3.8 | 51.3 | 55.9 | 49.7 | 48.8 | 41.3 | 39.9 | 39.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defias Enforcer's Chest (287020) | 34.9 |  |  |  | 34.9 | 47.5 | 36.2 | 41.4 | 34.1 | 33.9 | 27.1 | unvalued: set not in the sim |  |
| 70 | Necropile Robe (14626) | 36.9 |  |  | 5.8 | 42.7 | 44.4 | 41.6 | 43.9 | 36.4 | 30.9 | 30.6 | set partner |  |
| 80 | Dreadmist Robe (16700) | 34.8 |  |  | 3.8 | 38.6 | 41.7 | 36.9 | 39.7 | 30.2 | 29.6 | 29.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Vest (16706) | 31.2 |  |  | 5.6 | 36.8 | 37.8 | 35.1 | 35.1 | 30.8 | 27.3 | 27.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Armor (15056) | 31.2 |  |  | 1.6 | 32.8 | 37.2 | 28.7 | 28.3 | 27.0 | 33.2 | 27.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 29.8 |  |  | 3.8 | 33.6 | 35.0 | 31.8 | 31.9 | 28.7 | 25.8 | 25.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Robes (16688) | 29.0 |  |  | 3.8 | 32.8 | 34.7 | 30.8 | 29.8 | 28.6 | 26.9 | 26.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dragonscale Breastplate (8367) | 30.6 |  |  |  | 30.6 | 30.6 | 30.2 | 32.9 | 23.5 | 20.1 | 18.3 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 3.6 |  |  |  | 3.6 | 3.6 | 3.5 | 3.0 | 2.5 | 2.1 | 2.0 | unvalued: set not in the sim |  |

## wrist (38 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 37.2 |  |  |  | 37.2 | 83.3 | 36.9 | 38.8 | 36.1 | 37.9 | 30.6 | top |  |
| 2 | Kindred Bands (278499) | 44.5 |  |  |  | 44.5 | 78.9 | 43.8 | 45.7 | 41.4 | 41.7 | 34.8 | top, current | yes |
| 3 | Stillwind's Bindings (278502) | 32.0 |  |  |  | 32.0 | 63.9 | 31.9 | 34.2 | 30.3 | 30.6 | 24.9 | top |  |
| 4 | Blackmist Armguards (12966) | 30.9 |  |  |  | 30.9 | 55.3 | 29.7 | 30.6 | 26.1 | 24.1 | 22.1 | top |  |
| 5 | Slashclaw Bracers (13211) | 26.8 |  |  |  | 26.8 | 54.6 | 26.0 | 25.8 | 23.6 | 23.5 | 20.2 | top, guide |  |
| 6 | Astral Bindings (278300) | 42.3 |  |  |  | 42.3 | 54.4 | 43.5 | 44.4 | 38.1 | 38.4 | 33.0 | top |  |
| 7 | Dreamsap Wristguards (278542) | 28.6 |  |  |  | 28.6 | 54.2 | 26.9 | 24.8 | 24.8 | 24.4 | 23.1 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 29.7 |  |  |  | 29.7 | 53.8 | 28.4 | 27.8 | 24.2 | 21.4 | 20.2 | top |  |
| 9 | Moonwake Bands (278210) | 26.6 |  |  |  | 26.6 | 52.1 | 25.5 | 24.8 | 23.1 | 22.0 | 20.6 | top |  |
| 10 | Bracers of Unending Watch (278978) | 38.4 |  |  |  | 38.4 | 52.1 | 39.1 | 36.4 | 28.3 | 29.3 | 28.6 | top |  |
| 11 | Black Court Bindings (279047) | 23.1 |  |  |  | 23.1 | 47.8 | 21.8 | 21.4 | 20.2 | 18.8 | 17.2 | top |  |
| 12 | Vambraces of Echoing Stone (279494) | 37.7 |  |  |  | 37.7 | 41.1 | 35.5 | 35.2 | 31.3 | 29.9 | 29.4 | top |  |
| 13 | Bracers of Natural Order (278458) | 35.8 |  |  |  | 35.8 | 38.2 | 34.9 | 34.8 | 30.1 | 26.6 | 26.1 | top |  |
| 14 | Snowdrift Bindings (278321) | 35.6 |  |  |  | 35.6 | 37.2 | 33.2 | 33.0 | 29.0 | 26.2 | 25.8 | top |  |
| 15 | Bracers of Elsewhere (278943) | 31.1 |  |  |  | 31.1 | 37.0 | 30.3 | 32.3 | 22.1 | 25.9 | 25.4 | top |  |
| 16 | Forest Stalker's Bracers (19587) | 25.9 |  |  |  | 25.9 | 36.6 | 27.1 | 31.6 | 26.2 | 26.6 | 20.8 | top |  |
| 17 | Tranquil Wristguards (279256) | 33.8 |  |  |  | 33.8 | 35.3 | 32.9 | 33.4 | 27.9 | 23.8 | 23.4 | top, guide |  |
| 18 | Sky-Shorn Bracers (278473) | 26.9 |  |  |  | 26.9 | 35.1 | 26.8 | 28.5 | 25.2 | 25.5 | 20.8 | top |  |
| 19 | Beaststalker's Bindings (16681) | 22.2 |  |  | 3.6 | 25.8 | 33.7 | 26.7 | 30.1 | 24.7 | 24.2 | 19.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Bindings of Elements (16671) | 21.8 |  |  | 3.8 | 25.6 | 33.6 | 24.6 | 23.8 | 21.5 | 19.8 | 19.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Bands of The Five Thunders (227017) | 28.6 |  |  | 3.0 | 31.6 | 33.4 | 30.9 | 30.7 | 26.8 | 23.9 | 23.5 | top |  |
| 22 | Bands of the Abyss (278435) | 23.5 |  |  |  | 23.5 | 32.9 | 24.5 | 28.6 | 23.4 | 23.6 | 18.4 | top |  |
| 23 | Forest Stalker's Bracers (19589) | 22.5 |  |  |  | 22.5 | 32.1 | 23.6 | 27.6 | 22.9 | 23.3 | 18.2 | top |  |
| 24 | Stormroot Bindings (278213) | 29.1 |  |  |  | 29.1 | 31.3 | 28.5 | 28.2 | 24.2 | 21.2 | 20.8 | top |  |
| 25 | Bindings of The Five Thunders (227001) | 24.6 |  |  | 3.0 | 27.6 | 31.2 | 26.6 | 27.4 | 21.0 | 22.8 | 22.5 | top |  |
| 26 | Bracers of the Unmade King (280208) | 26.8 |  |  |  | 26.8 | 30.9 | 26.0 | 28.4 | 20.7 | 21.7 | 21.4 | top |  |
| 27 | Rubicund Armguards (11679) | 26.1 |  |  |  | 26.1 | 30.4 | 26.2 | 29.1 | 22.6 | 19.5 | 17.0 | top, guide |  |
| 28 | Yeti Hide Bracers (19113) | 24.8 |  |  |  | 24.8 | 29.5 | 25.2 | 28.6 | 22.2 | 19.5 | 16.9 | top |  |
| 29 | Shadowcraft Bracers (16710) | 17.6 |  |  | 3.6 | 21.2 | 29.1 | 22.1 | 25.8 | 21.4 | 21.5 | 16.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Rootsilk Cuffs (279511) | 27.9 |  |  |  | 27.9 | 28.9 | 26.9 | 27.3 | 22.7 | 19.0 | 18.7 | top |  |
| 32 | Windtalker's Wristguards (19582) | 27.1 |  |  |  | 27.1 | 28.7 | 26.4 | 26.1 | 22.4 | 20.1 | 19.8 | top |  |
| 33 | Demon Howl Wristguards (18394) | 26.9 |  |  |  | 26.9 | 27.2 | 26.6 | 28.5 | 21.2 | 16.1 | 15.9 | top |  |
| 38 | Necropile Cuffs (14629) | 20.7 |  |  | 5.8 | 26.5 | 27.4 | 25.7 | 26.7 | 23.1 | 20.3 | 20.1 | top |  |
| 45 | Bracers of The Five Thunders (227009) | 21.8 |  |  | 3.0 | 24.7 | 25.6 | 23.9 | 23.6 | 20.3 | 17.9 | 17.6 | set partner |  |
| 69 | Dreadmist Bracers (16703) | 18.2 |  |  | 3.8 | 22.0 | 22.8 | 21.2 | 21.9 | 19.0 | 16.7 | 16.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Bindings (16683) | 14.1 |  |  | 3.8 | 17.9 | 20.0 | 16.9 | 17.7 | 14.1 | 15.7 | 15.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Bracers (16714) | 12.5 |  |  | 5.6 | 18.2 | 19.3 | 17.2 | 15.6 | 16.6 | 16.8 | 16.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Bracers (16697) | 13.5 |  |  | 3.8 | 17.3 | 17.9 | 16.7 | 17.1 | 15.0 | 13.4 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1765 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 54.0 |  |  |  | 54.0 | 111.6 | 52.6 | 46.9 | 44.6 | 47.6 | 44.9 | top |  |
| 2 | Storm Gauntlets (12632) | 32.5 | 45.5 |  |  | 78.0 | 103.9 | 76.9 | 74.6 | 72.9 | 71.6 | 70.1 | top, current | yes |
| 3 | Gloves of Bitter Service (278464) | 54.9 |  |  |  | 54.9 | 95.2 | 54.8 | 53.6 | 50.8 | 55.4 | 45.3 | top |  |
| 4 | Talons of the Iron Raven (279503) | 64.2 |  |  |  | 64.2 | 93.5 | 68.1 | 66.7 | 61.4 | 67.6 | 58.3 | top |  |
| 5 | Legionmaster's Handgrips (278988) | 55.3 |  |  |  | 55.3 | 90.9 | 52.1 | 52.0 | 43.3 | 47.7 | 45.8 | top |  |
| 6 | Thunderwake Handguards (278510) | 54.2 |  |  |  | 54.2 | 90.2 | 52.0 | 49.7 | 45.6 | 42.2 | 40.1 | top |  |
| 7 | Spiritcaller Grips (280952) | 54.3 |  |  | 4.0 | 58.3 | 85.4 | 56.3 | 54.0 | 50.1 | 46.8 | 45.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Voone's Vice Grips (13963) | 43.6 |  |  |  | 43.6 | 84.5 | 42.4 | 42.5 | 38.0 | 36.4 | 31.8 | top, guide |  |
| 9 | Spiritcaller Gloves (280958) | 49.7 |  |  | 3.3 | 53.0 | 79.0 | 50.7 | 48.7 | 44.5 | 41.0 | 39.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Skyfury Gauntlets (20133) | 46.9 |  |  |  | 46.9 | 73.3 | 43.9 | 42.9 | 38.6 | 37.0 | 35.5 | top |  |
| 11 | Gauntlets of The Five Thunders (227006) | 41.6 |  |  | 3.0 | 44.6 | 70.3 | 42.4 | 40.1 | 37.7 | 35.5 | 34.0 | top |  |
| 12 | Spiritcaller Gloves (276539) | 43.5 |  |  | 3.3 | 46.8 | 70.1 | 44.8 | 42.9 | 39.4 | 36.3 | 34.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Godhunter Grips (278390) | 42.7 |  |  |  | 42.7 | 66.0 | 43.3 | 47.7 | 40.5 | 39.7 | 33.2 | top |  |
| 14 | Mirewoven Mitts (278413) | 31.1 |  |  |  | 31.1 | 60.4 | 28.9 | 27.5 | 26.4 | 25.0 | 23.6 | top |  |
| 15 | Starbreaker Gauntlets (278496) | 54.9 |  |  |  | 54.9 | 59.5 | 51.9 | 50.8 | 45.9 | 43.9 | 43.3 | top |  |
| 16 | Gauntlets of Accuracy (18349) | 26.5 |  |  |  | 26.5 | 58.6 | 26.3 | 26.1 | 25.1 | 27.7 | 22.0 | top |  |
| 17 | Mourning Handguards (279257) | 46.3 |  |  |  | 46.3 | 57.7 | 46.4 | 51.1 | 42.1 | 39.7 | 33.2 | top, guide |  |
| 18 | Gloves of Stolen Divinity (280209) | 43.6 |  |  |  | 43.6 | 57.1 | 43.2 | 49.2 | 41.2 | 42.1 | 35.3 | top |  |
| 19 | Dreadmist Wraps (16705) | 28.6 |  |  | 3.8 | 32.4 | 56.8 | 30.6 | 30.1 | 27.9 | 26.0 | 24.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Darkspinner Claws (13532) | 34.5 |  |  |  | 34.5 | 56.2 | 33.3 | 33.7 | 28.0 | 26.1 | 23.4 | top |  |
| 23 | Gauntlets of Elements (16672) | 28.5 |  |  | 3.8 | 32.3 | 55.0 | 30.5 | 27.5 | 27.3 | 26.9 | 25.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Longwatch Handguards (278205) | 39.1 |  |  |  | 39.1 | 54.8 | 38.2 | 41.6 | 38.0 | 42.3 | 34.0 | top |  |
| 25 | Raider Gloves (272099) | 38.6 |  |  |  | 38.6 | 53.5 | 40.2 | 47.3 | 38.4 | 38.0 | 29.8 | top |  |
| 26 | Stormshroud Gloves (21278) | 23.2 |  |  | 1.6 | 24.8 | 50.0 | 22.0 | 20.0 | 20.9 | 22.9 | 21.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 27 | Soulwake Gauntlets (278438) | 47.8 |  |  |  | 47.8 | 49.8 | 45.0 | 46.6 | 38.0 | 33.4 | 32.9 | top |  |
| 28 | Spiritcaller Grips (273933) | 42.4 |  |  | 4.0 | 46.4 | 49.0 | 45.3 | 45.1 | 39.4 | 34.9 | 34.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 29 | Raider Handguards (272101) | 46.3 |  |  |  | 46.3 | 48.4 | 44.5 | 43.2 | 37.4 | 32.6 | 32.0 | top |  |
| 30 | Gloves of Flourishing Grace (278407) | 46.2 |  |  |  | 46.2 | 48.4 | 43.4 | 46.5 | 38.3 | 33.4 | 33.1 | top |  |
| 31 | Fists of The Five Thunders (227022) | 40.7 |  |  | 3.0 | 43.7 | 46.6 | 41.1 | 41.1 | 36.4 | 34.4 | 34.0 | top |  |
| 33 | Gauntlets of Deftness (22410) | 35.7 |  |  |  | 35.7 | 46.4 | 36.3 | 39.8 | 32.8 | 32.0 | 25.8 | guide |  |
| 34 | Savage Gladiator Grips (11730) | 35.5 |  |  | 5.1 | 40.6 | 46.0 | 40.1 | 42.2 | 35.9 | 33.0 | 30.0 | set partner |  |
| 35 | Bloodmail Gauntlets (14615) | 38.6 |  |  | 5.0 | 43.6 | 45.8 | 41.0 | 41.2 | 36.4 | 34.2 | 33.8 | top |  |
| 36 | Gloves of Unbound Thought (279485) | 42.5 |  |  |  | 42.5 | 45.8 | 39.4 | 39.8 | 35.8 | 33.8 | 33.4 | top |  |
| 37 | Albinofur Grips (280026) | 35.0 |  | 4.3 |  | 39.3 | 45.6 | 39.8 | 43.8 | 34.5 | 30.5 | 26.7 | top |  |
| 38 | Spiritcaller Gauntlets (280949) | 43.1 |  |  | 0.8 | 43.8 | 45.5 | 41.9 | 41.0 | 35.8 | 31.0 | 30.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Beaststalker's Gloves (16676) | 31.2 |  |  | 3.6 | 34.8 | 42.4 | 34.7 | 37.3 | 31.6 | 30.4 | 26.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Scalegut Clenchers (275616) | 35.1 |  |  |  | 35.1 | 40.8 | 35.4 | 39.5 | 30.1 | 25.7 | 22.2 | guide |  |
| 47 | Quickdraw Gloves (18377) | 30.8 |  |  |  | 30.8 | 40.1 | 30.1 | 32.9 | 29.8 | 34.5 | 23.0 | top |  |
| 50 | Spiritcaller Gauntlets (273937) | 37.3 |  |  | 0.8 | 38.1 | 39.5 | 36.4 | 35.7 | 31.1 | 26.9 | 26.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Shadowcraft Gloves (16712) | 25.6 |  |  | 3.6 | 29.3 | 37.3 | 30.0 | 33.9 | 27.9 | 27.1 | 22.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Grasp of The Five Thunders (227014) | 27.9 |  |  | 3.0 | 30.9 | 32.0 | 29.8 | 29.5 | 25.1 | 22.0 | 21.7 | set partner |  |
| 132 | Magister's Gloves (16684) | 18.8 |  |  | 3.8 | 22.6 | 23.7 | 21.5 | 21.7 | 19.6 | 17.9 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Gloves (16692) | 16.5 |  |  | 3.8 | 20.3 | 21.1 | 19.5 | 19.9 | 17.4 | 15.6 | 15.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Gloves (16717) | 9.9 |  |  | 5.6 | 15.6 | 16.3 | 14.7 | 13.7 | 13.5 | 13.5 | 13.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 47.8 |  |  |  | 47.8 | 88.6 | 47.9 | 51.6 | 45.6 | 45.8 | 38.0 | top |  |
| 2 | Wildkeeper's Cord (278204) | 41.7 |  |  |  | 41.7 | 80.1 | 39.7 | 37.3 | 36.3 | 35.0 | 33.1 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 57.2 |  |  |  | 57.2 | 79.7 | 55.4 | 54.2 | 48.6 | 44.5 | 43.0 | top | yes |
| 4 | Waistband of Ala'ro (278320) | 52.6 |  |  |  | 52.6 | 79.0 | 50.4 | 49.0 | 44.1 | 40.0 | 38.4 | top |  |
| 5 | Moonsplitter Cord (278308) | 39.8 |  |  |  | 39.8 | 78.0 | 37.9 | 39.6 | 39.6 | 45.5 | 37.2 | top |  |
| 6 | Girdle of The Five Thunders (227018) | 41.8 |  |  | 3.0 | 44.7 | 70.7 | 42.8 | 40.5 | 38.3 | 36.3 | 34.8 | top |  |
| 7 | Webwoven Sash (278659) | 39.3 |  |  |  | 39.3 | 65.0 | 37.2 | 36.3 | 34.0 | 31.5 | 30.2 | top |  |
| 8 | Winterhide Cinch (278616) | 53.0 |  |  |  | 53.0 | 64.0 | 51.9 | 50.7 | 45.6 | 45.0 | 44.7 | top, current |  |
| 9 | Marksman's Girdle (22232) | 28.1 |  |  |  | 28.1 | 63.5 | 28.5 | 29.5 | 28.3 | 31.8 | 24.4 | top |  |
| 10 | Cord of Ancient Burden (278497) | 40.4 |  |  |  | 40.4 | 60.1 | 41.6 | 50.3 | 42.9 | 49.2 | 31.1 | top |  |
| 11 | Ban'thok Sash (11662) | 29.6 |  |  |  | 29.6 | 55.1 | 27.9 | 26.5 | 25.9 | 24.9 | 23.6 | top |  |
| 12 | Clutch of Andros (13956) | 29.4 |  |  |  | 29.4 | 54.0 | 27.1 | 25.2 | 25.4 | 24.4 | 23.2 | top |  |
| 13 | Belt of Endless Marches (278256) | 38.4 |  |  |  | 38.4 | 53.1 | 39.0 | 43.2 | 37.4 | 38.6 | 30.4 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 50.0 |  |  |  | 50.0 | 52.7 | 46.6 | 46.7 | 40.8 | 37.4 | 36.9 | top |  |
| 15 | Belt of Faded Steps (278416) | 47.8 |  |  |  | 47.8 | 50.6 | 44.8 | 45.3 | 39.3 | 36.3 | 35.8 | top |  |
| 16 | Starcaller Cord (279489) | 44.9 |  |  |  | 44.9 | 50.3 | 43.7 | 44.9 | 35.3 | 34.8 | 34.1 | top |  |
| 17 | Grovemender's Cinch (278392) | 45.0 |  |  |  | 45.0 | 48.0 | 41.8 | 41.2 | 36.9 | 34.7 | 34.2 | top |  |
| 18 | Bloodmail Belt (14614) | 35.2 |  |  | 5.0 | 40.2 | 47.7 | 40.2 | 42.5 | 36.8 | 35.1 | 31.2 | top |  |
| 19 | Blackmaw Chain Belt (280067) | 35.3 |  |  |  | 35.3 | 46.4 | 35.6 | 39.3 | 32.8 | 35.8 | 24.6 | top, guide |  |
| 20 | Warpwood Binding (18393) | 36.3 |  |  |  | 36.3 | 44.3 | 34.9 | 37.9 | 32.1 | 32.0 | 27.9 | top, guide |  |
| 21 | Cord of The Five Thunders (227008) | 38.8 |  |  | 3.0 | 41.8 | 44.3 | 39.0 | 38.8 | 34.6 | 32.7 | 32.3 | top |  |
| 22 | Defiler's Chain Girdle (20150) | 35.4 |  |  | 4.6 | 40.0 | 42.3 | 38.2 | 39.1 | 33.3 | 31.2 | 30.9 | top |  |
| 23 | Defiler's Mail Girdle (20195) | 36.0 |  |  | 4.6 | 40.6 | 42.1 | 37.5 | 37.4 | 33.5 | 31.5 | 31.2 | top |  |
| 25 | Scalegut Belt (275617) | 33.4 |  |  |  | 33.4 | 40.7 | 34.0 | 38.4 | 29.7 | 26.4 | 22.0 | top, guide |  |
| 26 | Windseeker's Belt (272410) | 37.0 |  |  |  | 37.0 | 40.4 | 36.9 | 37.1 | 31.5 | 28.1 | 27.5 | top |  |
| 27 | Dinosaur Hide Belt (287040) | 33.5 |  |  |  | 33.5 | 39.7 | 33.9 | 38.2 | 29.1 | 25.3 | 21.5 | top |  |
| 29 | Frostwolf Mail Belt (19088) | 32.2 |  |  |  | 32.2 | 38.8 | 32.0 | 34.3 | 28.6 | 26.7 | 22.9 | guide |  |
| 30 | Sash of The Five Thunders (227010) | 34.3 |  |  | 3.0 | 37.2 | 38.7 | 35.2 | 35.3 | 30.4 | 27.3 | 27.0 | top |  |
| 31 | Belt of the Archmage (18405) | 35.3 |  |  |  | 35.3 | 38.6 | 32.6 | 33.0 | 30.3 | 29.3 | 29.0 | top |  |
| 33 | Defiler's Cloth Girdle (20163) | 30.5 |  |  | 4.6 | 35.1 | 37.6 | 32.9 | 33.1 | 29.7 | 28.7 | 28.3 | top |  |
| 35 | Defiler's Leather Girdle (20190) | 30.0 |  |  | 4.6 | 34.7 | 36.9 | 32.9 | 33.5 | 29.2 | 28.1 | 27.9 | set partner |  |
| 37 | Beaststalker's Belt (16680) | 26.9 |  |  | 3.6 | 30.6 | 36.7 | 30.4 | 31.6 | 27.8 | 27.2 | 24.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Defiler's Lizardhide Girdle (20171) | 30.6 |  |  | 4.6 | 35.2 | 36.7 | 32.2 | 31.8 | 29.3 | 28.4 | 28.1 | set partner |  |
| 39 | Shadowcraft Belt (16713) | 25.1 |  |  | 3.6 | 28.7 | 36.7 | 29.4 | 33.4 | 27.5 | 26.8 | 22.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Cord of Elements (16673) | 26.8 |  |  | 3.8 | 30.6 | 33.6 | 29.2 | 28.8 | 24.4 | 25.4 | 25.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Wildheart Belt (16716) | 21.9 |  |  | 5.6 | 27.6 | 28.5 | 26.3 | 26.1 | 23.8 | 21.6 | 21.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Belt (16702) | 21.7 |  |  | 3.8 | 25.6 | 27.7 | 24.5 | 25.3 | 21.5 | 20.7 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Belt (16685) | 19.7 |  |  | 3.8 | 23.6 | 25.7 | 22.1 | 21.7 | 20.2 | 20.5 | 20.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Belt (16696) | 15.8 |  |  | 3.8 | 19.6 | 20.6 | 18.2 | 17.3 | 17.4 | 16.8 | 16.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 67.0 |  |  |  | 67.0 | 110.5 | 66.3 | 72.1 | 62.5 | 64.6 | 52.8 | top, current |  |
| 2 | Prestor's Stride (278553) | 65.7 |  |  |  | 65.7 | 103.9 | 65.0 | 68.5 | 59.6 | 58.2 | 49.0 | top |  |
| 3 | Dreadspun Legwraps (278934) | 63.5 |  |  |  | 63.5 | 102.9 | 59.5 | 60.8 | 54.4 | 53.3 | 49.9 | top |  |
| 4 | Leggings of the White Summit (278319) | 67.5 |  |  |  | 67.5 | 101.4 | 64.1 | 65.7 | 56.5 | 51.5 | 49.6 | top |  |
| 5 | Dusksong Dungarees (278294) | 74.3 |  |  |  | 74.3 | 100.0 | 76.1 | 83.7 | 68.8 | 70.8 | 60.9 | top | yes |
| 6 | Nightsaber Leggings (279488) | 60.8 |  |  |  | 60.8 | 99.4 | 61.3 | 68.7 | 56.5 | 53.6 | 44.0 | top |  |
| 7 | Wildweave Pants (278389) | 56.3 |  |  |  | 56.3 | 97.9 | 53.3 | 51.1 | 49.2 | 47.0 | 44.8 | top |  |
| 8 | Overgrowth Leggings (279516) | 68.5 |  |  |  | 68.5 | 95.8 | 65.8 | 63.9 | 57.2 | 51.5 | 49.7 | top |  |
| 9 | Greatbear Legguards (278958) | 68.8 |  |  |  | 68.8 | 91.7 | 70.9 | 75.9 | 64.8 | 67.0 | 53.9 | top |  |
| 10 | Kilt of The Five Thunders (227005) | 51.2 |  |  | 3.0 | 54.2 | 80.7 | 51.8 | 48.7 | 45.4 | 42.6 | 40.9 | top |  |
| 11 | Moonscribe Trousers (278520) | 52.8 |  |  |  | 52.8 | 80.3 | 49.7 | 47.5 | 46.3 | 44.0 | 42.5 | top |  |
| 12 | Plaguehound Leggings (18736) | 39.5 |  |  |  | 39.5 | 79.3 | 40.4 | 45.0 | 40.0 | 42.8 | 32.7 | top |  |
| 13 | Spiritcaller Leggings (280954) | 69.7 |  |  | 4.0 | 73.7 | 78.0 | 70.5 | 70.5 | 61.4 | 55.9 | 55.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Outrider's Leather Pants (22740) | 61.1 |  |  |  | 61.1 | 76.6 | 60.8 | 70.1 | 55.5 | 52.7 | 44.0 | top |  |
| 15 | Leggings of Ancient Council (278443) | 67.7 |  |  |  | 67.7 | 72.6 | 63.9 | 64.1 | 55.4 | 51.2 | 50.3 | top |  |
| 16 | Legguards of the Chromatic Defier (12903) | 55.3 |  |  |  | 55.3 | 72.4 | 56.5 | 63.6 | 52.1 | 51.6 | 41.5 | top, guide |  |
| 17 | Spiritcaller Leggings (273932) | 58.5 |  |  | 4.0 | 62.5 | 71.7 | 62.1 | 64.2 | 55.3 | 51.2 | 47.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Blademaster Leggings (12963) | 40.6 |  |  |  | 40.6 | 71.3 | 36.8 | 33.5 | 35.7 | 46.9 | 33.8 | top |  |
| 19 | Outrider's Lizardhide Pants (22741) | 61.7 |  |  |  | 61.7 | 70.3 | 60.6 | 63.0 | 54.2 | 49.8 | 46.1 | top |  |
| 20 | Spiritcaller Kilt (280960) | 62.7 |  |  | 3.3 | 66.0 | 69.7 | 64.3 | 63.5 | 55.0 | 48.0 | 47.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Leggings of Borrowed Flesh (278436) | 50.3 |  |  |  | 50.3 | 68.8 | 49.1 | 52.2 | 48.1 | 52.7 | 42.9 | top |  |
| 22 | Kaldorei Resistance Leggings (278511) | 60.6 |  |  |  | 60.6 | 68.1 | 59.8 | 62.1 | 52.0 | 46.7 | 43.1 | top |  |
| 23 | Leggings of Forgotten Duty (278248) | 55.1 |  |  |  | 55.1 | 68.1 | 55.2 | 58.8 | 50.5 | 52.8 | 40.3 | top |  |
| 24 | Spiritcaller Pants (280947) | 64.3 |  |  | 0.8 | 65.1 | 67.8 | 61.3 | 61.7 | 52.2 | 46.2 | 45.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Leggings of Destruction (18524) | 57.8 |  |  |  | 57.8 | 66.5 | 55.7 | 59.7 | 49.3 | 45.9 | 41.3 | top, guide |  |
| 26 | Outrider's Mail Leggings (22676) | 63.2 |  |  |  | 63.2 | 66.4 | 59.8 | 60.4 | 51.3 | 45.9 | 45.2 | top |  |
| 27 | Legguards of Bitter Cold (278611) | 62.5 |  |  |  | 62.5 | 66.1 | 59.3 | 59.4 | 51.3 | 46.7 | 46.0 | top |  |
| 28 | Kilt of Eternal Devotion (278967) | 59.9 |  |  |  | 59.9 | 63.2 | 55.9 | 54.9 | 48.4 | 44.6 | 43.9 | top |  |
| 29 | Savage Gladiator Leggings (11728) | 47.0 |  |  | 5.1 | 52.0 | 62.3 | 52.8 | 57.8 | 47.0 | 43.5 | 37.7 | set partner |  |
| 30 | Bloodmail Legguards (14612) | 49.3 |  |  | 5.0 | 54.3 | 62.2 | 53.8 | 55.9 | 48.1 | 44.7 | 40.7 | set partner |  |
| 31 | Spiritcaller Kilt (276538) | 53.7 |  |  | 3.3 | 57.0 | 60.2 | 55.5 | 55.0 | 47.6 | 41.6 | 40.9 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 33 | Defias Enforcer's Legguards (276746) | 24.8 |  |  |  | 24.8 | 59.5 | 25.1 | 26.6 | 25.6 | 29.3 | 22.2 | unvalued: set not in the sim |  |
| 34 | Magister's Leggings (16687) | 32.6 |  |  | 3.8 | 36.4 | 59.3 | 34.3 | 33.2 | 31.5 | 30.0 | 28.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Spiritcaller Pants (273936) | 56.0 |  |  | 0.8 | 56.8 | 59.1 | 53.3 | 53.8 | 45.5 | 40.5 | 40.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Legplates of The Five Thunders (227020) | 52.0 |  |  | 3.0 | 55.0 | 57.9 | 53.4 | 52.7 | 45.9 | 40.8 | 40.1 | set partner |  |
| 37 | Beaststalker's Pants (16678) | 39.7 |  |  | 3.6 | 43.3 | 57.8 | 44.0 | 47.7 | 41.6 | 42.8 | 34.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Tristam Legguards (12964) | 49.0 |  |  |  | 49.0 | 53.7 | 47.8 | 48.1 | 40.4 | 41.4 | 32.1 | guide |  |
| 50 | Shadowcraft Pants (16709) | 33.3 |  |  | 3.6 | 36.9 | 50.0 | 38.2 | 44.8 | 36.0 | 35.5 | 27.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Leggings of The Five Thunders (227012) | 41.2 |  |  | 3.0 | 44.2 | 45.7 | 42.6 | 42.1 | 35.6 | 30.8 | 30.3 | set partner |  |
| 74 | Wildheart Kilt (16719) | 35.0 |  |  | 5.6 | 40.6 | 42.7 | 39.4 | 39.9 | 34.9 | 31.3 | 30.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Necropile Leggings (14632) | 35.4 |  |  | 5.8 | 41.2 | 42.4 | 39.7 | 41.6 | 35.1 | 30.0 | 29.7 | set partner |  |
| 82 | Kilt of Elements (16668) | 33.7 |  |  | 3.8 | 37.5 | 41.1 | 36.1 | 35.2 | 29.4 | 29.7 | 29.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Pants (15057) | 30.0 |  |  | 1.6 | 31.6 | 36.0 | 27.6 | 27.4 | 26.2 | 32.5 | 26.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 124 | Dreadmist Leggings (16699) | 28.9 |  |  | 3.8 | 32.7 | 34.3 | 31.5 | 32.7 | 27.9 | 24.3 | 24.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Devout Skirt (16694) | 24.8 |  |  | 3.8 | 28.7 | 29.9 | 27.4 | 28.1 | 24.3 | 21.6 | 21.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 53.4 |  |  |  | 53.4 | 101.0 | 50.3 | 47.7 | 45.7 | 43.7 | 41.3 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 54.9 |  |  |  | 54.9 | 96.0 | 53.6 | 54.3 | 50.6 | 51.6 | 43.5 | top, current | yes |
| 3 | Ashleaf Treads (278409) | 53.8 |  |  |  | 53.8 | 87.6 | 52.0 | 54.4 | 47.5 | 46.4 | 37.9 | top |  |
| 4 | Bloodmail Boots (14616) | 42.5 |  |  | 5.0 | 47.5 | 76.9 | 46.1 | 45.3 | 42.3 | 41.4 | 37.6 | top |  |
| 5 | Windreaver Greaves (13967) | 31.5 |  |  |  | 31.5 | 66.3 | 31.4 | 31.7 | 30.6 | 33.9 | 26.7 | top |  |
| 6 | Grovewalker Treads (278211) | 29.0 |  |  |  | 29.0 | 64.4 | 29.3 | 30.4 | 29.7 | 33.5 | 26.3 | top |  |
| 7 | Greaves of Withering Despair (22240) | 37.3 |  |  |  | 37.3 | 62.8 | 35.5 | 33.1 | 31.2 | 29.4 | 27.9 | top |  |
| 8 | Pulsewalker Boots (278919) | 46.1 |  |  |  | 46.1 | 59.7 | 45.7 | 51.2 | 42.1 | 42.3 | 34.9 | top |  |
| 9 | Spiritcaller Treads (280953) | 51.4 |  |  | 4.0 | 55.4 | 59.6 | 52.9 | 52.3 | 46.7 | 44.1 | 43.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Stillwater Striders (278930) | 44.4 |  |  |  | 44.4 | 59.0 | 44.3 | 51.8 | 42.0 | 42.2 | 34.3 | top |  |
| 11 | Foreststalker Treads (278480) | 45.2 |  |  |  | 45.2 | 57.1 | 44.7 | 51.7 | 41.3 | 40.0 | 33.6 | top |  |
| 12 | Kayser's Boots of Precision (22231) | 31.9 |  |  |  | 31.9 | 56.9 | 29.6 | 27.9 | 27.5 | 26.3 | 25.1 | top |  |
| 13 | Shriekstep Slippers (278463) | 22.9 |  |  |  | 22.9 | 54.8 | 20.3 | 16.1 | 20.3 | 22.2 | 20.8 | top |  |
| 14 | Spiritcaller Boots (280959) | 46.0 |  |  | 3.3 | 49.3 | 52.4 | 48.2 | 47.6 | 41.3 | 36.3 | 35.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Drudge Boots (21532) | 42.3 |  |  |  | 42.3 | 52.1 | 43.2 | 48.6 | 38.8 | 35.3 | 30.0 | top |  |
| 16 | Defiler's Chain Greaves (20154) | 38.7 |  |  | 4.6 | 43.4 | 51.4 | 43.5 | 47.1 | 38.8 | 35.9 | 31.1 | top, guide |  |
| 17 | Defiler's Mail Greaves (20199) | 38.7 |  |  | 4.6 | 43.4 | 51.4 | 43.5 | 47.1 | 38.8 | 35.9 | 31.1 | top |  |
| 18 | Spiritcaller Treads (273935) | 43.4 |  |  | 4.0 | 47.4 | 50.1 | 46.4 | 46.1 | 40.1 | 35.5 | 34.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Boots of Hidden Tracks (278503) | 33.7 |  |  |  | 33.7 | 49.3 | 35.5 | 42.5 | 34.2 | 34.8 | 25.8 | top |  |
| 20 | Shadowcraft Boots (16711) | 27.3 |  |  | 3.6 | 30.9 | 49.1 | 31.8 | 36.2 | 30.8 | 31.5 | 24.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Savage Gladiator Greaves (11731) | 35.1 |  |  | 5.1 | 40.2 | 48.7 | 40.9 | 44.6 | 36.8 | 34.6 | 29.8 | top, guide |  |
| 22 | Flickerstep Treads (278937) | 45.4 |  |  |  | 45.4 | 47.6 | 43.8 | 43.0 | 37.4 | 33.0 | 32.4 | top |  |
| 23 | Beaststalker's Boots (16675) | 31.6 |  |  | 3.6 | 35.2 | 46.3 | 36.1 | 40.1 | 33.5 | 33.2 | 26.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Spiritcaller Boots (276541) | 40.1 |  |  | 3.3 | 43.4 | 46.2 | 42.5 | 42.0 | 36.5 | 32.2 | 31.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Treads of The Five Thunders (227023) | 39.9 |  |  | 3.0 | 42.8 | 45.7 | 42.0 | 41.5 | 36.1 | 32.2 | 31.6 | top |  |
| 27 | Defiler's Leather Boots (20186) | 33.6 |  |  | 4.6 | 38.2 | 45.0 | 38.8 | 42.7 | 34.5 | 31.4 | 27.6 | top |  |
| 28 | Timmy's Galoshes (13402) | 35.3 |  |  |  | 35.3 | 45.0 | 35.5 | 38.8 | 32.4 | 31.3 | 25.7 | guide |  |
| 29 | Snowrunners (278656) | 42.3 |  |  |  | 42.3 | 44.7 | 41.2 | 41.0 | 34.6 | 29.7 | 29.1 | top |  |
| 30 | Defiler's Lizardhide Boots (20167) | 35.0 |  |  | 4.6 | 39.6 | 44.5 | 39.3 | 41.9 | 34.8 | 31.4 | 28.7 | top |  |
| 31 | Slippers of The Five Thunders (227007) | 38.5 |  |  | 3.0 | 41.4 | 43.9 | 40.1 | 39.2 | 34.6 | 31.0 | 30.4 | top |  |
| 32 | Spiritcaller Greaves (280945) | 41.3 |  |  | 0.8 | 42.1 | 43.8 | 40.7 | 40.5 | 33.9 | 28.9 | 28.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Swiftdart Battleboots (13284) | 34.4 |  |  |  | 34.4 | 43.6 | 34.6 | 37.7 | 31.5 | 30.3 | 25.0 | guide |  |
| 35 | Ash Covered Boots (18716) | 31.5 |  |  |  | 31.5 | 41.9 | 31.5 | 35.6 | 30.0 | 34.3 | 21.8 | top |  |
| 36 | Shadowy Mail Greaves (18694) | 38.9 |  |  |  | 38.9 | 39.3 | 38.5 | 41.9 | 30.7 | 25.0 | 23.5 | top |  |
| 41 | Phasewalkers (278301) | 32.0 |  |  |  | 32.0 | 39.6 | 30.8 | 29.5 | 23.6 | 30.3 | 29.6 | top |  |
| 52 | Spiritcaller Greaves (273939) | 35.8 |  |  | 0.8 | 36.6 | 38.0 | 35.4 | 35.2 | 29.4 | 25.0 | 24.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Defiler's Cloth Boots (20159) | 31.4 |  |  | 4.6 | 36.0 | 37.3 | 35.3 | 36.3 | 30.2 | 25.7 | 25.3 | set partner |  |
| 64 | Greaves of The Five Thunders (227015) | 31.3 |  |  | 3.0 | 34.3 | 35.5 | 33.0 | 32.5 | 27.7 | 24.2 | 23.8 | set partner |  |
| 71 | Necropile Boots (14631) | 26.9 |  |  | 5.8 | 32.6 | 34.1 | 31.8 | 33.2 | 28.3 | 24.7 | 24.4 | set partner |  |
| 91 | Dreadmist Sandals (16704) | 26.3 |  |  | 3.8 | 30.1 | 31.1 | 29.4 | 31.4 | 25.4 | 21.2 | 20.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Boots of Elements (16670) | 20.1 |  |  | 3.8 | 24.0 | 30.2 | 24.3 | 24.6 | 21.9 | 22.5 | 19.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Defias Enforcer's Prowlers (287021) | 26.7 |  |  |  | 26.7 | 27.6 | 26.5 | 28.5 | 21.9 | 17.5 | 17.3 | unvalued: set not in the sim |  |
| 128 | Wildheart Boots (16715) | 20.8 |  |  | 5.6 | 26.4 | 27.1 | 25.5 | 26.0 | 22.2 | 19.5 | 19.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Magister's Boots (16682) | 18.7 |  |  | 3.8 | 22.6 | 23.8 | 21.5 | 21.4 | 19.7 | 18.2 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Devout Sandals (16691) | 17.5 |  |  | 3.8 | 21.3 | 22.0 | 20.4 | 21.0 | 18.1 | 16.0 | 15.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Stormcloth Boots (10039) | 20.1 |  |  |  | 20.1 | 21.9 | 20.0 | 20.9 | 17.1 | 14.6 | 14.4 | unvalued: set not in the sim |  |

## finger (30 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 33.1 |  |  |  | 33.1 | 76.0 | 32.4 | 34.3 | 31.7 | 32.3 | 26.8 | top |  |
| 2 | Band of Fallen Ambition (280212) | 27.8 |  |  |  | 27.8 | 75.0 | 27.2 | 26.8 | 28.9 | 33.3 | 27.4 | top |  |
| 3 | Signet of Darkhallow (278981) | 30.6 |  |  |  | 30.6 | 63.9 | 28.9 | 28.4 | 25.4 | 29.5 | 28.0 | top |  |
| 4 | Band of the Bound Wyrm (278395) | 25.1 |  |  |  | 25.1 | 57.9 | 23.9 | 22.5 | 22.6 | 22.5 | 21.0 | top |  |
| 5 | Don Julio's Band (19325) | 31.1 |  |  |  | 31.1 | 56.7 | 28.4 | 28.6 | 26.7 | 26.7 | 25.6 | top |  |
| 6 | Cutthroat's Signet (272408) | 23.9 |  |  |  | 23.9 | 55.3 | 23.8 | 26.0 | 24.0 | 25.4 | 20.1 | top, guide |  |
| 7 | Warden's Signet of Ferocity (275981) | 29.9 |  |  |  | 29.9 | 55.1 | 28.9 | 29.2 | 26.2 | 24.2 | 23.1 | top |  |
| 8 | The Uncertain Circle (278945) | 35.3 |  |  |  | 35.3 | 54.4 | 38.2 | 41.7 | 35.6 | 37.4 | 31.4 | top | yes |
| 9 | Watcher's Signet of Ferocity (275976) | 28.1 |  |  |  | 28.1 | 53.2 | 27.1 | 27.3 | 24.7 | 22.9 | 21.8 | top |  |
| 10 | Ring of Last Light (278311) | 31.7 |  |  |  | 31.7 | 52.9 | 29.2 | 29.8 | 27.4 | 27.2 | 26.1 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 24.9 |  |  |  | 24.9 | 49.8 | 23.9 | 23.8 | 21.9 | 20.6 | 19.5 | top |  |
| 12 | Warden's Signet of Vigilance (275984) | 36.2 |  |  |  | 36.2 | 49.4 | 37.6 | 39.1 | 33.7 | 35.7 | 28.8 | top, guide | yes |
| 13 | Ring of Root and Star (278506) | 36.3 |  |  |  | 36.3 | 49.1 | 38.0 | 38.1 | 33.2 | 34.1 | 30.5 | top |  |
| 14 | Band of the Better Half (284716) | 35.9 |  |  |  | 35.9 | 48.8 | 38.1 | 36.3 | 32.7 | 32.9 | 32.7 | top, current |  |
| 15 | Initiate's Signet of Ferocity (275968) | 23.1 |  |  |  | 23.1 | 47.9 | 22.1 | 21.8 | 20.3 | 19.3 | 18.2 | top |  |
| 16 | Venomvessel Ring (280015) | 21.4 |  |  |  | 21.4 | 47.8 | 20.1 | 20.0 | 18.3 | 17.0 | 15.7 | top |  |
| 17 | Watcher's Signet of Vigilance (275980) | 34.1 |  |  |  | 34.1 | 47.3 | 35.6 | 36.7 | 32.0 | 34.6 | 27.7 | top, guide |  |
| 18 | Rune Band of Wizardry (22339) | 21.0 |  |  |  | 21.0 | 46.3 | 20.0 | 19.5 | 18.8 | 18.6 | 17.4 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 31.7 |  |  |  | 31.7 | 44.5 | 33.2 | 33.9 | 29.8 | 32.3 | 26.2 | top, guide |  |
| 20 | Blackstone Ring (17713) | 19.0 |  |  |  | 19.0 | 43.8 | 18.0 | 17.0 | 17.0 | 17.0 | 15.9 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 30.1 |  |  |  | 30.1 | 42.7 | 31.5 | 27.6 | 28.9 | 31.7 | 31.4 | top, current |  |
| 24 | Initiate's Signet of Vigilance (275971) | 27.3 |  |  |  | 27.3 | 39.6 | 28.8 | 28.6 | 25.9 | 28.9 | 23.7 | top |  |
| 26 | Nighthunt Signet (278547) | 26.4 |  |  |  | 26.4 | 33.3 | 26.6 | 29.2 | 25.6 | 24.8 | 21.9 | top |  |
| 27 | Nordrassil's Ward (279518) | 28.4 |  |  |  | 28.4 | 32.6 | 27.9 | 31.6 | 25.4 | 25.0 | 18.0 | top |  |
| 28 | Myrmidon's Signet (2246) | 25.6 |  |  |  | 25.6 | 30.0 | 25.9 | 30.1 | 23.2 | 20.0 | 17.7 | top, guide |  |
| 30 | Warden's Signet of Brilliance (275982) | 27.3 |  |  |  | 27.3 | 29.9 | 25.6 | 27.9 | 23.2 | 21.5 | 21.3 | top |  |
| 31 | Dragonslayer's Signet (18403) | 27.4 |  |  |  | 27.4 | 29.3 | 24.9 | 26.5 | 23.1 | 21.8 | 21.6 | top |  |
| 32 | Ring of Feral Hunger (279512) | 26.4 |  |  |  | 26.4 | 28.9 | 25.8 | 26.9 | 23.5 | 21.0 | 20.7 | top |  |
| 34 | Basaltus' Seal (278269) | 22.4 |  |  |  | 22.4 | 25.8 | 22.0 | 25.3 | 19.9 | 23.6 | 19.1 | top |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (67 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 10.8 | -1.0 |  |  | 9.8 | 38.8 | 8.6 | 6.3 | 9.0 | 10.6 | 9.4 | top |  |
| 2 | Smolderweb's Eye (13213) | 9.2 |  |  |  | 9.2 | 33.4 | 8.3 | 6.2 | 8.5 | 9.8 | 8.8 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 16.4 | 2.7 |  |  | 19.1 | 29.7 | 21.1 | 18.1 | 18.2 | 20.6 | 20.6 | top, current | yes |
| 4 | Rune of the Guard Captain (19120) | 8.9 |  |  |  | 8.9 | 26.3 | 8.3 | 6.9 | 8.4 | 9.5 | 8.7 | top |  |
| 5 | The Hanging Thread (278939) | 21.7 |  |  |  | 21.7 | 22.7 | 21.8 | 25.6 | 18.8 | 17.3 | 15.5 | top |  |
| 6 | Inverted Stopwatch (278975) | 10.5 |  |  |  | 10.5 | 24.9 | 12.4 | 9.3 | 5.3 | 10.7 | 10.3 | top |  |
| 7 | Eye of the Beast (13968) | 9.1 | 14.1 |  |  | 23.2 | 24.2 | 21.5 | 22.1 | 21.6 | 22.7 | 22.7 | top | yes |
| 8 | Frostwolf Insignia Rank 6 (17909) | 10.9 |  |  |  | 10.9 | 15.5 | 9.8 | 8.9 | 10.6 | 19.8 | 8.0 | top, guide: unmodelled use |  |
| 9 | Onyxia Blood Talisman (18406) | 9.1 |  |  |  | 9.1 | 14.5 | 8.1 | 8.7 | 11.3 | 19.6 | 6.5 | top |  |
| 10 | Blackhand's Breadth (13965) | 9.1 | 8.9 |  |  | 17.9 | 19.0 | 16.3 | 16.8 | 16.3 | 17.4 | 17.4 | top |  |
| 11 | Seed of Eternity (278208) | 13.6 |  |  |  | 13.6 | 18.1 | 13.2 | 16.4 | 14.0 | 17.1 | 8.5 | top |  |
| 12 | Heart of Wyrmthalak (22321) | 0.0 | 16.4 |  |  | 16.4 | 16.4 | 16.4 | 16.6 | 16.4 | 16.4 | 16.4 | top |  |
| 13 | Cannonball Runner (13382) | 4.5 |  |  |  | 4.5 | 16.6 | 4.0 | 3.1 | 4.2 | 4.8 | 4.3 | top, unvalued: unmodelled use |  |
| 14 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | 15.8 | top |  |
| 15 | Shen'dralar Relic (277559) | 12.6 |  |  |  | 12.6 | 12.5 | 12.5 | 15.6 | 10.4 | 8.4 | 7.6 | top |  |
| 16 | Defender's Grip Stabilizer (272440) | 4.2 |  |  |  | 4.2 | 10.2 | 3.8 | 5.7 | 7.3 | 14.7 | 3.7 | top, guide |  |
| 17 | Relentless Raider's Seal (272060) | 12.2 |  |  |  | 12.2 | 12.2 | 12.1 | 14.7 | 10.0 | 7.6 | 7.1 | top |  |
| 18 | Defiler's Talisman (20072) | 12.5 |  |  |  | 12.5 | 12.4 | 12.3 | 14.4 | 10.0 | 6.9 | 6.8 | top, unvalued: unmodelled use |  |
| 19 | Infernal Lasso (219345) | 2.7 | 10.6 |  |  | 13.3 | 14.1 | 13.4 | 13.3 | 13.3 | 13.4 | 13.4 | top |  |
| 20 | Chained Essence of Eranikus (10455) | 0.0 | 12.7 |  |  | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | top, current |  |
| 21 | Defiler's Talisman (21115) | 10.4 |  |  |  | 10.4 | 10.3 | 10.3 | 12.0 | 8.4 | 5.8 | 5.7 | top, unvalued: unmodelled use |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 12.0 |  |  | 12.0 | 12.0 | 12.0 | 12.0 | 12.0 | 12.0 | 12.0 | top |  |
| 23 | Scalding Flamehoof (280074) | 9.4 |  |  |  | 9.4 | 11.9 | 9.3 | 10.5 | 9.0 | 8.7 | 7.5 | top |  |
| 24 | Darkspear Voodoo Seal (272061) | 10.0 |  |  |  | 10.0 | 10.3 | 10.1 | 11.9 | 8.2 | 5.7 | 5.6 | top |  |
| 25 | Bolt's Charged Eyeball (280032) | 0.0 | 11.9 |  |  | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | top |  |
| 26 | Everlook Pathcarver (274759) | 0.8 | 10.5 |  |  | 11.3 | 11.4 | 11.3 | 11.0 | 11.3 | 11.1 | 11.2 | top |  |
| 27 | Guardian Talisman (1490) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | 10.8 | 7.5 | 5.2 | 5.1 | top |  |
| 28 | Ultra-Flash Shadow Reflector (18639) | 7.7 |  |  |  | 7.7 | 7.7 | 7.7 | 10.8 | 6.6 | 7.8 | 5.5 | unvalued: unmodelled use |  |
| 29 | Parachute-Priest Pager (274761) | 7.7 |  |  |  | 7.7 | 7.7 | 7.7 | 10.8 | 6.6 | 7.8 | 5.5 | top |  |
| 30 | Sayaad Charm (284231) | 7.7 |  |  |  | 7.7 | 7.7 | 7.7 | 10.8 | 6.6 | 7.8 | 5.5 | top |  |
| 31 | Demon's Blood (10779) | 7.1 |  |  |  | 7.1 | 8.9 | 6.9 | 9.8 | 7.2 | 10.4 | 5.2 | top |  |
| 33 | Mark of Tyranny (13966) | 5.4 |  |  |  | 5.4 | 7.7 | 4.9 | 4.4 | 5.3 | 9.9 | 4.0 | guide |  |
| 34 | Frostwolf Insignia Rank 3 (17906) | 5.4 |  |  |  | 5.4 | 7.7 | 4.9 | 4.4 | 5.3 | 9.9 | 4.0 | top, unvalued: unmodelled use |  |
| 35 | Frostwolf Insignia Rank 4 (17907) | 5.4 |  |  |  | 5.4 | 7.7 | 4.9 | 4.4 | 5.3 | 9.9 | 4.0 | unvalued: unmodelled use |  |
| 36 | Frostwolf Insignia Rank 5 (17908) | 5.4 |  |  |  | 5.4 | 7.7 | 4.9 | 4.4 | 5.3 | 9.9 | 4.0 | unvalued: unmodelled use |  |
| 37 | Arena Grand Master (19024) | 5.4 |  |  |  | 5.4 | 7.7 | 4.9 | 4.4 | 5.3 | 9.9 | 4.0 | top, unvalued: unmodelled use |  |
| 38 | Hand of Justice (11815) | 2.2 | 6.9 |  |  | 9.1 | 9.6 | 9.2 | 9.1 | 9.1 | 9.2 | 9.2 | top |  |
| 42 | Flamebreak Talisman (280071) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | 8.3 | 8.0 | 8.0 | 8.0 | top |  |
| 43 | Mark of the Chosen (17774) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 45 | Darkmoon Card: Heroism (19287) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | top |  |
| 55 | Vigilance Charm (18370) | 4.2 |  |  |  | 4.2 | 5.0 | 4.2 | 4.2 | 4.1 | 4.2 | 4.1 | guide |  |
| 70 | Heart of Noxxion (17744) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | 0.3 | 0.5 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.3 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.1 | -0.1 | 0.1 | -0.1 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 76 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (33 of 599 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 369.0 |  |  | 369.0 | 369.0 | 369.0 | 369.0 | 369.0 | 369.0 | 369.0 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 35.2 |  | 145.4 |  | 180.6 | 194.8 | 182.1 | 182.4 | 177.7 | 178.7 | 176.8 | top |  |
| 3 | Greenhammer (279261) | 25.2 |  | 129.4 |  | 154.7 | 182.9 | 154.1 | 155.8 | 152.9 | 152.4 | 148.9 | top, guide |  |
| 4 | Bandalar's Grasp (278209) | 49.5 |  | 96.6 |  | 146.0 | 182.0 | 145.7 | 142.9 | 144.0 | 145.4 | 143.2 | top |  |
| 5 | Secare'alas, Edge of Shattering Skies (278461) | 20.0 | 9.4 | 101.4 |  | 130.8 | 162.1 | 129.5 | 128.3 | 128.3 | 128.0 | 126.6 | top |  |
| 6 | Eskhandar's Right Claw (18203) | 0.0 | 18.7 | 137.7 | 3.0 | 159.4 | 159.4 | 159.4 | 159.4 | 159.4 | 159.4 | 159.4 | top |  |
| 7 | Amalgamation Splitter (280207) | 15.9 |  | 136.2 |  | 152.1 | 159.4 | 153.0 | 157.3 | 152.7 | 152.4 | 148.3 | top |  |
| 8 | Ironfoe (11684) | 0.0 | 51.4 | 105.2 |  | 156.5 | 156.5 | 156.5 | 156.5 | 156.5 | 156.5 | 156.5 | top, guide |  |
| 9 | Beastbreaker (278222) | 10.6 |  | 143.5 |  | 154.1 | 154.7 | 154.1 | 155.2 | 152.6 | 151.0 | 150.9 | top |  |
| 10 | Deepscar Knucklebreaker (278555) | 13.1 |  | 136.8 |  | 149.9 | 151.0 | 149.1 | 150.1 | 148.0 | 147.4 | 147.4 | top |  |
| 11 | Dreadmire Hatchet (278227) | 12.3 |  | 136.8 |  | 149.2 | 150.0 | 149.1 | 150.3 | 147.6 | 145.9 | 145.8 | top |  |
| 12 | Deathbringer (17068) | 0.0 | 14.7 | 132.9 |  | 147.6 | 147.6 | 147.6 | 147.6 | 147.6 | 147.6 | 147.6 | top |  |
| 13 | The Tangleclaw (278668) | 46.2 |  | 88.2 |  | 134.4 | 146.6 | 134.6 | 135.0 | 130.2 | 134.2 | 133.1 | top |  |
| 14 | Flurry Axe (871) | 0.0 | 61.4 | 74.3 |  | 135.7 | 135.7 | 135.7 | 135.7 | 135.7 | 135.7 | 135.7 | top |  |
| 15 | Mastersmith's Hammer (18048) | 42.5 |  | 58.1 |  | 100.6 | 131.2 | 100.1 | 98.7 | 97.9 | 97.6 | 95.8 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | 130.4 |  | 130.4 | 130.4 | 130.4 | 130.4 | 130.4 | 130.4 | 130.4 | top |  |
| 17 | Demon's Claw of the Channeler (15240, suffix 990630) | 28.7 |  | 94.2 |  | 122.9 | 128.3 | 123.2 | 123.8 | 121.0 | 119.5 | 118.9 | top |  |
| 17 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 29.3 |  | 94.2 |  | 123.4 | 129.1 | 123.3 | 122.7 | 121.9 | 121.4 | 120.8 | top |  |
| 18 | Matron's Call (278551) | 32.1 |  | 90.1 |  | 122.2 | 128.2 | 122.2 | 122.4 | 120.0 | 118.8 | 118.2 | top |  |
| 19 | Hammer of the Vesper (18683) | 15.8 |  | 107.7 |  | 123.5 | 124.0 | 123.4 | 125.4 | 121.0 | 118.0 | 117.9 | top |  |
| 20 | Edge of Obsession (278670) | 12.8 |  | 104.3 |  | 117.1 | 124.3 | 118.0 | 121.7 | 118.2 | 118.8 | 114.6 | top |  |
| 21 | Cinderedge Crescent (280029) | 17.5 |  | 104.9 |  | 122.4 | 123.3 | 121.5 | 123.4 | 119.5 | 117.6 | 117.5 | top |  |
| 25 | Masterwork Stormhammer (12794) | 0.0 | 24.5 | 95.8 |  | 120.3 | 120.3 | 120.3 | 120.3 | 120.3 | 120.3 | 120.3 | top, guide |  |
| 27 | Hand of Edward the Odd (2243) | 35.9 | 1.3 | 73.6 |  | 110.8 | 119.9 | 110.7 | 108.3 | 110.2 | 112.0 | 111.1 | guide |  |
| 75 | Serenity (12781) | 0.0 |  | 89.1 |  | 89.1 | 89.1 | 89.1 | 89.1 | 89.1 | 89.1 | 89.1 | unvalued: unmodelled chance on hit |  |
| 80 | Fist of Stone (17733) | 11.4 |  | 73.1 |  | 84.5 | 84.4 | 84.4 | 86.3 | 82.2 | 79.4 | 79.3 | unvalued: unmodelled chance on hit |  |
| 83 | Hurd Smasher (13198) | 0.0 |  | 84.1 |  | 84.1 | 84.1 | 84.1 | 84.1 | 84.1 | 84.1 | 84.1 | unvalued: unmodelled chance on hit |  |
| 88 | Demonfork (12621) | 0.0 |  | 83.0 |  | 83.0 | 83.0 | 83.0 | 83.0 | 83.0 | 83.0 | 83.0 | unvalued: unmodelled chance on hit |  |
| 98 | Fist of the Damned (10804) | 0.6 |  | 76.5 |  | 77.2 | 78.1 | 77.1 | 77.4 | 77.6 | 78.8 | 77.1 | unvalued: unmodelled chance on hit |  |
| 118 | Fist of Stone (17943) | 1.9 |  | 67.8 |  | 69.6 | 69.7 | 69.6 | 69.4 | 69.1 | 68.9 | 68.8 | unvalued: unmodelled chance on hit |  |
| 139 | Keris of Zul'Serak (12582) | 0.0 | 14.8 | 37.9 |  | 52.7 | 52.7 | 52.7 | 52.7 | 52.7 | 52.7 | 52.7 | guide |  |
| 145 | Julie's Dagger (6660) | 0.0 |  | 48.3 |  | 48.3 | 48.3 | 48.3 | 48.3 | 48.3 | 48.3 | 48.3 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 3.4 |  | 30.1 |  | 33.5 | 34.1 | 33.5 | 33.5 | 33.4 | 33.6 | 33.6 | unvalued: unmodelled use |  |

## offhand (57 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 156.2 |  |  |  | 156.2 | 183.5 | 152.1 | 134.7 | 114.3 | 109.2 | 106.7 | top, top shield, current | yes |
| 2 | Evergreen Shield (279262) | 144.9 |  |  |  | 144.9 | 147.5 | 140.8 | 128.8 | 103.9 | 97.1 | 95.7 | top, top shield, guide |  |
| 3 | Observer's Shield (18485) | 120.6 |  |  |  | 120.6 | 145.9 | 116.7 | 102.2 | 87.5 | 84.2 | 82.1 | top, top shield |  |
| 4 | Barrow Bastion (278992) | 139.8 |  |  |  | 139.8 | 145.8 | 136.7 | 124.3 | 102.0 | 102.1 | 89.9 | top, top shield |  |
| 5 | Bulwark of Lost Seasons (278216) | 140.9 |  |  |  | 140.9 | 145.6 | 138.1 | 125.3 | 101.6 | 98.7 | 90.6 | top, top shield |  |
| 6 | The Immovable Object (19321) | 123.8 |  |  |  | 123.8 | 124.7 | 121.5 | 109.7 | 86.7 | 83.8 | 83.5 | top, top shield |  |
| 7 | Sacred Protector (16998) | 119.8 |  |  |  | 119.8 | 120.8 | 117.0 | 105.9 | 85.4 | 78.6 | 77.5 | top, top shield |  |
| 8 | Blackskull Shield (1169) | 109.4 |  |  |  | 109.4 | 119.8 | 109.4 | 95.9 | 80.0 | 77.2 | 76.1 | top, top shield |  |
| 9 | Rattlecage Buckler (14528) | 116.7 |  |  |  | 116.7 | 118.3 | 113.9 | 102.2 | 83.5 | 79.2 | 77.4 | top, top shield |  |
| 10 | Draconian Deflector (12602) | 112.2 |  |  |  | 112.2 | 117.6 | 109.8 | 99.4 | 81.7 | 82.4 | 72.9 | top, top shield |  |
| 11 | Draconian Aegis of the Legion (22336) | 115.1 |  |  |  | 115.1 | 117.6 | 113.1 | 100.8 | 82.1 | 77.4 | 76.2 | top, top shield |  |
| 12 | Triumphant Shield of the Monkey (15687, suffix 614) | 109.9 |  |  |  | 109.9 | 116.4 | 108.7 | 100.6 | 80.6 | 76.7 | 72.6 | top |  |
| 13 | Skullflame Shield (1168) | 110.3 | 4.8 |  |  | 115.1 | 116.0 | 113.0 | 100.9 | 81.6 | 78.5 | 76.3 | top, top shield, guide |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1678) | 103.8 |  |  |  | 103.8 | 105.3 | 101.5 | 95.9 | 81.4 | 85.3 | 65.8 | top, top shield |  |
| 14 | Masterwork Shield of the Monkey (10271, suffix 613) | 109.5 |  |  |  | 109.5 | 115.4 | 108.2 | 99.9 | 80.0 | 75.9 | 72.1 | top |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1678) | 103.8 |  |  |  | 103.8 | 105.3 | 101.5 | 95.9 | 81.4 | 85.3 | 65.8 | top, top shield |  |
| 15 | Hyperion Shield of the Monkey (10367, suffix 613) | 109.5 |  |  |  | 109.5 | 115.4 | 108.2 | 99.9 | 80.0 | 75.9 | 72.1 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1678) | 103.8 |  |  |  | 103.8 | 105.3 | 101.5 | 95.9 | 81.4 | 85.3 | 65.8 | top, top shield |  |
| 16 | Exalted Shield of the Monkey (14982, suffix 613) | 109.5 |  |  |  | 109.5 | 115.4 | 108.2 | 99.9 | 80.0 | 75.9 | 72.1 | top |  |
| 17 | Dreadguard's Protector (18756) | 112.9 |  |  |  | 112.9 | 115.2 | 110.9 | 98.7 | 80.7 | 76.4 | 75.3 | top |  |
| 18 | Darrowshire Strongguard (14002) | 112.0 |  |  |  | 112.0 | 115.1 | 109.7 | 98.5 | 80.1 | 77.6 | 72.3 | top |  |
| 19 | Crest of Supremacy (10835) | 108.2 |  |  |  | 108.2 | 115.0 | 106.1 | 96.9 | 80.5 | 79.7 | 72.7 | top |  |
| 20 | Avalanchion's Stony Hide (18673) | 114.3 |  |  |  | 114.3 | 115.0 | 112.2 | 102.2 | 80.6 | 75.5 | 74.8 | top, top shield |  |
| 21 | Antique Bulwark (281637) | 110.2 |  |  |  | 110.2 | 114.6 | 107.9 | 99.1 | 80.4 | 78.4 | 70.6 | top |  |
| 22 | Burrow Barricade (274418) | 113.5 |  |  |  | 113.5 | 114.2 | 111.4 | 101.2 | 80.2 | 72.8 | 71.7 | top, top shield |  |
| 23 | Mercurial Guard of Blocking (10158, suffix 1678) | 102.4 |  |  |  | 102.4 | 103.9 | 100.1 | 94.7 | 80.4 | 84.3 | 64.9 | top, top shield |  |
| 24 | Raptorscale Bulwark (280014) | 111.1 |  |  |  | 111.1 | 113.9 | 108.6 | 94.5 | 79.6 | 78.7 | 73.9 | top |  |
| 25 | Wall of the Dead (1979) | 111.6 |  |  |  | 111.6 | 113.1 | 109.7 | 100.3 | 80.2 | 73.2 | 72.1 | top |  |
| 26 | Intricately Runed Shield (18696) | 111.6 |  |  |  | 111.6 | 113.0 | 109.5 | 97.6 | 78.1 | 77.0 | 76.7 | top, top shield |  |
| 27 | Argent Defender (13243) | 111.6 |  |  |  | 111.6 | 112.3 | 109.5 | 98.3 | 78.3 | 72.3 | 71.2 | top |  |
| 28 | Plague Defiled Buckler (276456) | 110.3 |  |  |  | 110.3 | 112.3 | 108.4 | 96.7 | 78.5 | 73.5 | 72.4 | top |  |
| 30 | Demon Guard of Blocking (10366, suffix 1675) | 99.7 |  |  |  | 99.7 | 101.3 | 97.6 | 90.7 | 76.5 | 78.7 | 63.9 | top |  |
| 31 | Bloodfur Bulwark (280063) | 110.9 |  |  |  | 110.9 | 111.6 | 108.6 | 100.9 | 81.6 | 81.8 | 72.1 | top |  |
| 32 | Rhombeard Protector (13205) | 108.4 |  |  |  | 108.4 | 110.8 | 105.6 | 91.7 | 77.3 | 74.7 | 73.6 | top |  |
| 49 | Barrier Shield (18499) | 103.9 |  |  |  | 103.9 | 104.7 | 101.7 | 91.8 | 75.4 | 79.5 | 70.1 | top |  |
| 92 | Skull of Burning Shadows (13524) | 12.9 |  |  |  | 12.9 | 37.0 | 11.9 | 11.7 | 11.6 | 13.6 | 11.4 | top held |  |
| 93 | Cloud Stone (17737) | 10.9 |  |  |  | 10.9 | 30.4 | 9.5 | 8.1 | 10.0 | 11.3 | 10.5 | top held |  |
| 94 | Scepter of Interminable Focus (22329) | 16.9 |  |  |  | 16.9 | 30.2 | 14.1 | 13.2 | 14.5 | 16.6 | 16.0 | top held |  |
| 95 | Despair's End (278405) | 24.6 |  |  |  | 24.6 | 25.9 | 23.7 | 25.2 | 21.1 | 17.7 | 17.5 | top held |  |
| 96 | Tome of the Darkspear Prophecy (272087) | 23.2 |  |  |  | 23.2 | 24.0 | 22.7 | 24.9 | 19.5 | 15.4 | 15.2 | top held |  |
| 97 | Tome of Knowledge (13385) | 18.7 |  |  |  | 18.7 | 23.7 | 18.7 | 21.0 | 18.1 | 17.5 | 15.0 | top held |  |
| 98 | Ancient Cornerstone Grimoire (17067) | 21.1 |  |  |  | 21.1 | 23.5 | 20.3 | 20.4 | 19.0 | 17.6 | 17.3 | top held, unvalued: unmodelled use |  |
| 99 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 16.6 |  |  |  | 16.6 | 22.3 | 17.2 | 21.3 | 16.2 | 15.0 | 11.7 | top held |  |
| 100 | Master's Rod of the Monkey (15942, suffix 614) | 16.6 |  |  |  | 16.6 | 22.3 | 17.2 | 21.3 | 16.2 | 15.0 | 11.7 | top held |  |
| 101 | Eternal Rod of the Monkey (15989, suffix 614) | 16.6 |  |  |  | 16.6 | 22.3 | 17.2 | 21.3 | 16.2 | 15.0 | 11.7 | top held |  |
| 101 | Eternal Rod of the Physician (15989, suffix 990401) | 16.7 |  |  |  | 16.7 | 17.2 | 16.1 | 17.6 | 14.0 | 11.1 | 11.0 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 15.1 |  |  |  | 15.1 | 20.2 | 15.7 | 19.3 | 14.8 | 13.7 | 10.7 | top held |  |
| 106 | Brightly Glowing Stone (18523) | 17.9 |  |  |  | 17.9 | 18.8 | 17.9 | 20.1 | 15.1 | 11.6 | 11.4 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272088) | 18.7 |  |  |  | 18.7 | 19.2 | 18.2 | 20.1 | 15.6 | 12.2 | 12.1 | top held |  |
| 108 | Faintly Glowing Orb (279912) | 17.2 |  |  |  | 17.2 | 18.2 | 17.1 | 19.3 | 14.5 | 11.4 | 11.2 | top held |  |
| 109 | Tome of the Lost (22253) | 17.3 |  |  |  | 17.3 | 19.1 | 16.9 | 17.5 | 15.4 | 13.8 | 13.5 | top held |  |
| 120 | Spellbound Tome (18695) | 13.7 |  |  |  | 13.7 | 15.8 | 12.5 | 13.3 | 10.4 | 12.1 | 12.0 | top held |  |
| 121 | Obsidian Bauble (18316) | 13.3 |  |  |  | 13.3 | 15.5 | 12.0 | 11.4 | 12.2 | 13.2 | 13.0 | top held |  |
| 122 | Book of the Dead (13353) | 14.4 |  |  |  | 14.4 | 14.8 | 13.3 | 13.7 | 12.2 | 10.6 | 10.5 | unvalued: unmodelled use |  |
| 130 | Furbolg Medicine Pouch (16768) | 10.4 |  |  |  | 10.4 | 10.3 | 10.3 | 12.0 | 8.4 | 5.8 | 5.7 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 2.0 |  |  |  | 2.0 | 2.6 | 2.1 | 2.0 | 2.0 | 2.1 | 2.0 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -5.0 |  |  |  | -5.0 | -12.7 | -6.5 | -9.6 | -7.9 | -9.9 | -5.5 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

