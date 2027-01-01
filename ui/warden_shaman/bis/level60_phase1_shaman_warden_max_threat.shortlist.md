# Shortlist: shaman_warden_max_threat

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b02627012ae26906bc66`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.2% (above 8% hit), Defense 325.0 (below 440 Defense), miss+dodge+parry+block 47.7% (below uncrushable).

Final set: hit 10.0% (above 8% hit), Defense 328.0 (below 440 Defense), miss+dodge+parry+block 47.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 7.4725, Crit 4.5373, Hit 4.5137, MeleeHaste 3.6797, Parry 3.2597, Dodge 2.7235
- below 8% hit: Hit 16.5771, Expertise 12.2967, MeleeHaste 6.4588, Crit 5.0476, Parry 4.1074, Dodge 3.8677
- above 8% hit: Expertise 8.3934, MeleeHaste 4.1783, Hit 4.0225, Crit 3.6920, Parry 2.8941, Dodge 2.4613
- below 440 Defense: Expertise 7.0035, Crit 3.9643, MeleeHaste 3.5384, Hit 3.0569, Parry 2.3352, Dodge 2.2186
- above 440 Defense: Expertise 7.0755, Hit 4.1665, Crit 3.7123, Parry 3.3990, Dodge 2.6420, MeleeHaste 2.4407
- below uncrushable: Expertise 8.1457, Parry 5.2817, Dodge 4.9519, Hit 4.8434, Crit 4.2878, MeleeHaste 3.9221
- above uncrushable: Expertise 8.1403, Hit 4.3182, Crit 4.2803, MeleeHaste 3.9223, Parry 2.1405, Dodge 1.9930

## head (42 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 34.5 |  |  |  | 34.5 | 58.7 | 34.2 | 36.3 | 32.1 | 32.1 | 26.6 | top |  |
| 2 | Starsong Circlet (278457) | 31.7 |  |  |  | 31.7 | 57.1 | 30.3 | 30.2 | 25.6 | 27.7 | 26.4 | top |  |
| 3 | Mask of the Unforgiven (13404) | 24.4 |  |  |  | 24.4 | 50.4 | 22.3 | 21.8 | 21.3 | 22.9 | 19.2 | top |  |
| 4 | Spiritcaller Headdress (280963) | 32.4 |  |  | 1.6 | 34.0 | 49.6 | 32.9 | 33.0 | 26.8 | 27.6 | 26.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Mask of Festering Madness (278237) | 27.3 |  |  |  | 27.3 | 49.2 | 27.6 | 30.4 | 26.2 | 26.6 | 21.6 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 36.9 |  |  |  | 36.9 | 48.8 | 37.0 | 38.7 | 34.0 | 35.2 | 32.0 | top | yes |
| 7 | Helm of the Murkwatch (278417) | 32.5 |  |  |  | 32.5 | 48.4 | 31.2 | 30.2 | 27.1 | 24.6 | 23.6 | top |  |
| 8 | Spiritcaller Crown (280957) | 36.6 |  |  | 2.0 | 38.6 | 44.5 | 38.8 | 37.8 | 33.2 | 30.8 | 30.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Roostkeeper's Visage (278273) | 33.9 |  |  |  | 33.9 | 41.5 | 34.4 | 36.0 | 30.4 | 29.9 | 25.0 | top |  |
| 10 | Crown of the Hollow Queen (278615) | 25.6 |  |  |  | 25.6 | 40.5 | 24.4 | 24.6 | 21.2 | 21.9 | 21.1 | top |  |
| 11 | Outlaw's Collar (279253) | 31.6 |  |  |  | 31.6 | 37.7 | 30.8 | 35.4 | 27.9 | 25.9 | 22.6 | top |  |
| 12 | Tattered Leather Hood (18698) | 22.9 |  |  |  | 22.9 | 37.5 | 22.5 | 24.3 | 19.9 | 17.8 | 15.7 | top |  |
| 13 | Howling Peak Helm (279515) | 28.3 |  |  |  | 28.3 | 35.7 | 28.3 | 30.9 | 26.0 | 25.0 | 20.8 | top |  |
| 14 | Helm of Narv (2245) | 30.1 |  |  |  | 30.1 | 35.1 | 30.4 | 34.0 | 26.1 | 22.7 | 19.8 | top, guide |  |
| 15 | Scarlet Executioner's Guise (284086) | 15.1 |  |  |  | 15.1 | 34.2 | 14.2 | 12.4 | 13.3 | 14.2 | 13.3 | top |  |
| 16 | Mask of the Dreadmother (278936) | 27.3 |  |  |  | 27.3 | 34.0 | 27.4 | 31.4 | 25.6 | 25.6 | 19.1 | top |  |
| 17 | Carrion Scorpid Helm (18479) | 20.9 |  |  |  | 20.9 | 33.9 | 20.3 | 19.6 | 17.3 | 15.7 | 14.9 | top |  |
| 18 | Helmet of Ten Storms (16947) | 32.4 |  |  |  | 32.4 | 33.6 | 30.4 | 31.1 | 26.0 | 23.8 | 22.9 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blue Dragonscale Helm (252604) | 19.8 |  |  |  | 19.8 | 33.4 | 18.7 | 15.9 | 16.9 | 17.2 | 16.4 | top |  |
| 20 | Face of The Five Thunders (227021) | 29.8 |  |  | 1.5 | 31.2 | 33.4 | 29.8 | 29.8 | 26.1 | 24.2 | 23.9 | top |  |
| 21 | Dinofrill Casque (280019) | 27.9 |  |  |  | 27.9 | 32.9 | 27.4 | 30.6 | 24.1 | 22.1 | 19.4 | top, guide |  |
| 22 | Coif of The Five Thunders (227002) | 27.4 |  |  | 1.5 | 28.9 | 32.0 | 27.1 | 27.0 | 23.1 | 23.9 | 23.6 | top |  |
| 23 | Warbear Helm (252485) | 27.8 |  |  |  | 27.8 | 32.0 | 28.0 | 31.7 | 24.4 | 20.9 | 18.6 | top |  |
| 25 | Beaststalker's Cap (16677) | 24.6 |  |  | 1.8 | 26.4 | 31.9 | 26.4 | 28.8 | 23.8 | 22.1 | 19.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Skyfury Helm (20134) | 29.9 |  |  |  | 29.9 | 31.6 | 28.0 | 28.6 | 24.2 | 22.2 | 21.9 | top |  |
| 28 | Black Dragonscale Helm (252605) | 24.6 |  |  |  | 24.6 | 31.2 | 23.1 | 23.1 | 22.7 | 24.6 | 21.3 | top, current |  |
| 29 | Phantomspeaker Mask (278450) | 29.8 |  |  |  | 29.8 | 31.2 | 27.8 | 27.8 | 23.9 | 21.6 | 21.4 | top |  |
| 30 | Backwood Helm (18421) | 24.8 |  |  |  | 24.8 | 30.4 | 24.0 | 26.1 | 21.9 | 21.6 | 18.7 | guide |  |
| 31 | Savage Gladiator Helm (11729) | 24.4 |  |  | 2.5 | 26.9 | 30.3 | 27.1 | 29.6 | 23.4 | 20.2 | 18.2 | top, guide |  |
| 33 | Crown of Tyranny (13359) | 28.2 |  |  |  | 28.2 | 29.4 | 27.2 | 28.6 | 22.8 | 19.5 | 19.2 | top |  |
| 34 | Defias Enforcer's Mask (287019) | 23.5 |  |  |  | 23.5 | 28.9 | 24.4 | 24.2 | 20.2 | 18.5 | 18.4 | unvalued: set not in the sim |  |
| 36 | Crown of The Five Thunders (227013) | 25.4 |  |  | 1.5 | 26.9 | 28.2 | 25.3 | 25.4 | 21.9 | 20.1 | 19.8 | top |  |
| 38 | Tempestwing Circlet (278280) | 25.7 |  |  |  | 25.7 | 27.8 | 23.4 | 23.8 | 21.8 | 21.1 | 20.9 | top |  |
| 42 | Shadowcraft Cap (16707) | 19.6 |  |  | 1.8 | 21.4 | 26.9 | 21.9 | 25.2 | 20.0 | 18.6 | 15.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Spiritcaller Helmet (280951) | 24.9 |  |  | 0.4 | 25.2 | 26.2 | 24.5 | 24.5 | 20.2 | 17.1 | 16.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Coif of Elements (16667) | 21.9 |  |  | 1.9 | 23.8 | 24.9 | 22.8 | 22.2 | 19.9 | 17.9 | 17.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Dreadmist Mask (16698) | 16.5 |  |  | 1.9 | 18.4 | 19.4 | 17.6 | 17.8 | 15.9 | 14.2 | 14.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Cowl (16720) | 14.7 |  |  | 2.8 | 17.5 | 18.2 | 16.6 | 16.4 | 15.0 | 13.8 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 14.8 |  |  | 1.9 | 16.7 | 17.6 | 15.7 | 15.2 | 14.7 | 13.7 | 13.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Crown (16693) | 14.5 |  |  | 1.9 | 16.4 | 17.1 | 15.5 | 15.6 | 14.1 | 12.7 | 12.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Twilight Cultist Cowl (20408) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 1.2 | 1.0 | 0.8 | 0.8 | unvalued: set not in the sim |  |
| 185 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 15.8 |  |  |  | 15.8 | 38.1 | 15.3 | 15.9 | 15.1 | 15.7 | 13.0 | top |  |
| 2 | Gorget of Remorse (278475) | 21.4 |  |  |  | 21.4 | 33.2 | 22.1 | 21.2 | 19.2 | 19.0 | 18.6 | top |  |
| 3 | Locket of Forbidden Love (279498) | 21.8 |  |  |  | 21.8 | 30.0 | 21.8 | 22.6 | 20.1 | 21.4 | 19.9 | top | yes |
| 4 | Onyxia Tooth Pendant (18404) | 14.8 |  |  |  | 14.8 | 29.2 | 13.7 | 14.5 | 13.4 | 14.2 | 12.6 | top |  |
| 5 | Horn of Ve'han (275736) | 11.8 |  |  |  | 11.8 | 28.6 | 11.1 | 11.1 | 11.0 | 12.0 | 9.2 | top |  |
| 6 | Skywarden Pendant (278298) | 12.9 |  |  |  | 12.9 | 28.6 | 12.4 | 13.4 | 12.7 | 13.8 | 11.4 | top |  |
| 7 | Star of Mystaria (12103) | 10.9 |  |  |  | 10.9 | 26.7 | 10.0 | 9.2 | 9.6 | 9.7 | 9.0 | top |  |
| 8 | Great Bear's Mark (278323) | 19.1 |  |  |  | 19.1 | 25.5 | 19.9 | 20.2 | 17.6 | 18.1 | 15.9 | top, current |  |
| 9 | King's Covenant (278495) | 10.8 |  |  |  | 10.8 | 25.4 | 10.2 | 8.7 | 10.3 | 11.3 | 10.6 | top |  |
| 10 | Nacreous Shell Necklace (22403) | 11.3 |  |  |  | 11.3 | 23.9 | 10.6 | 9.8 | 10.1 | 10.1 | 9.4 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 11.2 |  |  |  | 11.2 | 23.3 | 10.7 | 10.8 | 9.6 | 8.6 | 8.0 | top |  |
| 12 | Beads of Ogre Might (22150) | 10.4 |  |  |  | 10.4 | 22.9 | 9.9 | 9.5 | 9.3 | 9.2 | 8.6 | top |  |
| 13 | Pendant of Celerity (22340) | 6.8 |  |  |  | 6.8 | 21.6 | 6.7 | 6.8 | 7.3 | 8.8 | 6.8 | top |  |
| 14 | Sentimental Locket (276740) | 7.7 |  |  |  | 7.7 | 20.1 | 7.2 | 7.0 | 7.1 | 8.1 | 7.0 | top |  |
| 15 | Oath of Elune (278538) | 14.6 |  |  |  | 14.6 | 17.1 | 14.2 | 15.8 | 13.2 | 14.7 | 9.5 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 11.8 |  |  |  | 11.8 | 17.1 | 12.4 | 15.1 | 12.3 | 12.5 | 9.7 | top, guide |  |
| 17 | Shockseed Amulet (278546) | 14.5 |  |  |  | 14.5 | 17.0 | 13.7 | 15.5 | 11.2 | 12.4 | 12.2 | top |  |
| 18 | Whisperchain Amulet (278453) | 14.6 |  |  |  | 14.6 | 15.4 | 13.7 | 15.8 | 12.2 | 11.4 | 10.8 | top |  |
| 19 | Eskhandar's Collar (18205) | 12.8 |  |  | 1.5 | 14.3 | 15.2 | 13.4 | 14.7 | 12.2 | 11.3 | 11.3 | top |  |
| 20 | Riptide Pendant (278933) | 13.3 |  |  |  | 13.3 | 14.4 | 12.4 | 13.5 | 11.4 | 10.8 | 10.7 | top |  |
| 21 | Artifact Seeker's Pendant (277202) | 11.1 |  |  |  | 11.1 | 13.4 | 11.2 | 13.2 | 10.2 | 9.1 | 7.8 | top |  |
| 22 | Scout's Medallion (19534) | 8.7 |  |  |  | 8.7 | 12.6 | 9.2 | 11.5 | 9.0 | 8.8 | 6.5 | top |  |
| 23 | Lady Maye's Pendant (14558) | 10.9 |  |  |  | 10.9 | 11.7 | 10.3 | 10.4 | 9.6 | 8.6 | 8.6 | top |  |
| 24 | Talisman of Evasion (13177) | 5.5 |  |  |  | 5.5 | 10.2 | 5.5 | 6.5 | 6.9 | 11.5 | 4.8 | top, guide |  |
| 25 | Umbrinoth's Heart (278913) | 10.5 |  |  |  | 10.5 | 11.2 | 10.1 | 10.8 | 9.0 | 7.8 | 7.7 | top |  |
| 27 | Seed of Unreason (278271) | 9.7 |  |  |  | 9.7 | 11.0 | 8.7 | 8.6 | 8.7 | 9.5 | 9.5 | top |  |
| 28 | Prismatic Pendant of the Beast (12048, suffix 990309) | 8.9 |  |  |  | 8.9 | 10.9 | 9.1 | 10.8 | 8.3 | 7.3 | 6.2 | top |  |
| 29 | Abyssal War Beads (20695) | 9.7 |  |  |  | 9.7 | 9.9 | 9.6 | 10.8 | 8.1 | 6.2 | 6.2 | top |  |
| 30 | Frostwolf Legionnaire's Pendant (19095) | 9.4 |  |  |  | 9.4 | 9.7 | 9.4 | 10.7 | 7.9 | 6.0 | 6.0 | top |  |
| 35 | Evil Eye Pendant (18381) | 4.7 |  |  |  | 4.7 | 10.2 | 5.0 | 7.0 | 6.8 | 9.9 | 4.7 | top, guide |  |
| 36 | Verek's Collar (11755) | 8.1 |  |  |  | 8.1 | 10.2 | 7.8 | 8.3 | 7.7 | 9.9 | 5.7 | top, guide |  |
| 84 | Lei of Lilies (1315) | 5.2 |  |  |  | 5.2 | 5.2 | 5.1 | 6.0 | 4.1 | 2.9 | 2.9 | unvalued: unmodelled use |  |

## shoulder (44 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 28.1 |  |  |  | 28.1 | 46.5 | 27.4 | 28.0 | 25.1 | 24.8 | 21.2 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 27.1 |  |  |  | 27.1 | 46.4 | 25.5 | 23.0 | 22.9 | 22.2 | 21.1 | top |  |
| 3 | Auroral Epaulets (278607) | 19.4 |  |  |  | 19.4 | 46.1 | 18.1 | 15.0 | 17.4 | 18.8 | 17.5 | top |  |
| 4 | Deepburn Mantle (278946) | 23.4 |  |  |  | 23.4 | 43.2 | 21.8 | 21.1 | 20.3 | 20.5 | 19.4 | top |  |
| 5 | Spiritcaller Spaulders (280956) | 33.1 |  |  | 2.0 | 35.2 | 42.0 | 35.6 | 34.0 | 30.4 | 28.9 | 28.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 6 | Dreamless Sky Epaulets (278441) | 21.4 |  |  |  | 21.4 | 39.5 | 20.1 | 18.6 | 18.9 | 18.6 | 17.7 | top |  |
| 7 | Spaulders of Lost Paths (278421) | 20.6 |  |  |  | 20.6 | 37.4 | 20.6 | 22.3 | 19.2 | 18.7 | 15.4 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 22.6 |  |  | 1.5 | 24.0 | 37.1 | 23.0 | 21.6 | 20.4 | 19.2 | 18.4 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 21.1 |  |  | 2.5 | 23.6 | 36.0 | 22.9 | 22.5 | 19.8 | 17.8 | 17.1 | top |  |
| 10 | Truestrike Shoulders (12927) | 17.2 |  |  |  | 17.2 | 35.7 | 16.4 | 15.3 | 14.7 | 14.2 | 13.3 | top |  |
| 11 | Skyhowl Spaulder (278959) | 19.9 |  |  |  | 19.9 | 35.6 | 18.9 | 17.5 | 15.2 | 19.1 | 18.3 | top |  |
| 12 | Twin Fang Mantle (278660) | 23.6 |  |  |  | 23.6 | 34.2 | 23.4 | 24.8 | 21.7 | 20.9 | 18.4 | top |  |
| 13 | Spaulders of The Five Thunders (227019) | 25.5 |  |  | 1.5 | 27.0 | 32.8 | 27.4 | 25.6 | 23.2 | 22.4 | 22.2 | top |  |
| 14 | Defiler's Chain Pauldrons (20158) | 24.8 |  |  | 2.3 | 27.1 | 32.5 | 26.9 | 28.9 | 24.4 | 23.1 | 19.9 | top, guide |  |
| 15 | Darkspear Epaulets (272106) | 24.4 |  |  |  | 24.4 | 31.9 | 24.2 | 27.2 | 22.4 | 22.7 | 18.6 | top, current |  |
| 16 | Hermit's Pauldron (275737) | 14.6 |  |  |  | 14.6 | 30.8 | 13.8 | 11.8 | 12.1 | 12.5 | 11.7 | top |  |
| 17 | Spiritcaller Mantle (280962) | 27.2 |  |  | 1.6 | 28.9 | 30.4 | 27.4 | 27.4 | 23.8 | 21.6 | 21.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Defiler's Mail Pauldrons (20203) | 24.6 |  |  | 2.3 | 26.9 | 30.3 | 26.6 | 27.5 | 23.4 | 21.4 | 19.7 | top |  |
| 19 | Defiler's Leather Shoulders (20194) | 21.9 |  |  | 2.3 | 24.1 | 29.4 | 24.6 | 27.0 | 22.1 | 20.8 | 17.9 | top |  |
| 20 | Skullforged Pauldrons (278925) | 22.9 |  |  |  | 22.9 | 29.0 | 22.9 | 24.2 | 20.9 | 20.6 | 17.1 | top |  |
| 21 | Defiler's Lizardhide Shoulders (20175) | 22.9 |  |  | 2.3 | 25.1 | 29.0 | 25.1 | 26.4 | 22.4 | 20.8 | 18.8 | top |  |
| 23 | Mantle of the Greatstag (278212) | 22.6 |  |  |  | 22.6 | 28.4 | 22.6 | 26.1 | 21.3 | 21.9 | 15.3 | top |  |
| 24 | Darkspear Pauldrons (272105) | 20.6 |  |  |  | 20.6 | 28.1 | 20.5 | 24.0 | 19.8 | 20.4 | 16.4 | top |  |
| 25 | Spaulders of Containment (287022) | 22.8 |  |  |  | 22.8 | 27.9 | 23.5 | 22.7 | 19.1 | 17.8 | 17.6 | top |  |
| 27 | Spiritcaller Spaulders (273934) | 23.6 |  |  | 2.0 | 25.6 | 26.8 | 25.1 | 25.4 | 21.4 | 18.5 | 18.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Spiritcaller Mantle (276540) | 23.9 |  |  | 1.6 | 25.6 | 26.8 | 24.1 | 24.2 | 20.9 | 19.1 | 18.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Mantle of Malignant Ascension (279482) | 22.4 |  |  |  | 22.4 | 24.4 | 20.9 | 21.0 | 18.9 | 17.9 | 17.7 | top |  |
| 31 | Gravesilk Mantle (278942) | 23.2 |  |  |  | 23.2 | 24.1 | 22.6 | 22.9 | 18.6 | 15.4 | 15.2 | top |  |
| 32 | Beaststalker's Mantle (16679) | 19.0 |  |  | 1.8 | 20.8 | 23.8 | 20.8 | 22.2 | 18.0 | 16.1 | 14.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Shadowcraft Spaulders (16708) | 13.7 |  |  | 1.8 | 15.5 | 23.6 | 16.1 | 18.4 | 15.5 | 15.8 | 12.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Bone Golem Shoulders (18686) | 17.9 |  |  |  | 17.9 | 23.1 | 18.1 | 19.4 | 16.6 | 16.2 | 13.3 | guide |  |
| 39 | Spiritcaller Epaulets (280944) | 21.7 |  |  | 0.4 | 22.1 | 22.9 | 21.4 | 21.1 | 17.6 | 14.9 | 14.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Defiler's Epaulets (20176) | 19.0 |  |  | 2.3 | 21.2 | 22.2 | 20.7 | 21.0 | 17.9 | 15.5 | 15.3 | set partner |  |
| 45 | Pauldrons of Elements (16669) | 18.0 |  |  | 1.9 | 19.9 | 21.2 | 19.2 | 19.5 | 15.6 | 14.8 | 14.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (273938) | 18.9 |  |  | 0.4 | 19.2 | 19.9 | 18.6 | 18.4 | 15.4 | 13.0 | 12.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Stormshroud Shoulders (15058) | 16.4 |  |  | 0.8 | 17.2 | 18.9 | 16.0 | 16.6 | 14.2 | 15.2 | 12.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 57 | Mantle of The Five Thunders (227011) | 16.7 |  |  | 1.5 | 18.2 | 18.8 | 17.6 | 17.2 | 14.7 | 12.7 | 12.4 | set partner |  |
| 65 | Necropile Mantle (14633) | 14.1 |  |  | 2.9 | 17.0 | 17.6 | 16.6 | 17.4 | 14.6 | 12.4 | 12.3 | set partner |  |
| 78 | Dreadmist Mantle (16701) | 13.7 |  |  | 1.9 | 15.6 | 16.3 | 15.1 | 15.4 | 13.4 | 11.8 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Wildheart Spaulders (16718) | 12.4 |  |  | 2.8 | 15.3 | 15.9 | 14.6 | 14.3 | 13.2 | 12.0 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Defias Enforcer's Shoulderpads (276741) | 14.3 |  |  |  | 14.3 | 15.0 | 13.8 | 14.7 | 11.7 | 10.2 | 10.1 | unvalued: set not in the sim |  |
| 116 | Magister's Mantle (16689) | 10.4 |  |  | 1.9 | 12.3 | 13.1 | 11.6 | 11.1 | 10.9 | 10.3 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Devout Mantle (16695) | 8.5 |  |  | 1.9 | 10.4 | 10.9 | 9.7 | 9.1 | 9.2 | 8.8 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 1.4 |  |  |  | 1.4 | 1.4 | 1.3 | 1.1 | 0.9 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## back (28 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 16.4 |  |  |  | 16.4 | 36.8 | 16.4 | 17.6 | 16.2 | 17.0 | 13.6 | top |  |
| 2 | Regent's Veil (278550) | 18.8 |  |  |  | 18.8 | 31.9 | 18.1 | 19.0 | 16.4 | 15.3 | 13.0 | top |  |
| 3 | Cloak of the Unerring (278412) | 17.0 |  |  |  | 17.0 | 31.5 | 16.7 | 17.2 | 15.6 | 15.2 | 13.5 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 21.6 |  |  |  | 21.6 | 31.4 | 22.9 | 21.9 | 20.4 | 22.8 | 19.6 | top, current | yes |
| 5 | Eskhandar's Pelt (18204) | 16.9 |  |  | 1.5 | 18.4 | 31.2 | 17.0 | 17.0 | 15.8 | 15.8 | 15.2 | top |  |
| 6 | Astral Veil (278539) | 16.6 |  |  |  | 16.6 | 30.9 | 15.8 | 14.9 | 14.7 | 14.3 | 13.6 | top |  |
| 7 | Decayer's Drape (278270) | 13.7 |  |  |  | 13.7 | 28.6 | 13.2 | 13.7 | 10.3 | 13.5 | 12.8 | top |  |
| 8 | Stalwart Cloak (272415) | 14.7 |  |  |  | 14.7 | 26.8 | 14.1 | 13.9 | 12.1 | 10.6 | 10.0 | top |  |
| 9 | Howler's Furs (272414) | 12.3 |  |  |  | 12.3 | 24.9 | 11.8 | 11.3 | 10.8 | 10.4 | 9.9 | top |  |
| 10 | Arcanoweave Cloak (272411) | 9.9 |  |  |  | 9.9 | 22.9 | 9.2 | 7.7 | 9.1 | 9.9 | 9.3 | top |  |
| 11 | Cloak of Wild Majesty (280205) | 14.6 |  |  |  | 14.6 | 20.1 | 14.8 | 14.1 | 11.2 | 11.7 | 11.4 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 14.6 |  |  |  | 14.6 | 17.9 | 14.5 | 16.1 | 13.7 | 13.0 | 11.3 | top |  |
| 13 | Cloak of Flames (3475) | 5.7 |  |  |  | 5.7 | 17.8 | 5.2 | 4.1 | 5.0 | 5.5 | 5.0 | top |  |
| 14 | Shifting Cloak (18511) | 12.0 |  |  |  | 12.0 | 17.6 | 12.2 | 14.2 | 12.2 | 14.7 | 9.2 | top, guide |  |
| 15 | Cloak of the Tidemistress (276737) | 11.2 |  |  |  | 11.2 | 17.2 | 10.9 | 11.2 | 9.1 | 7.5 | 7.2 | top |  |
| 16 | Drape of the Black Thorn (278215) | 15.6 |  |  |  | 15.6 | 16.6 | 14.7 | 15.9 | 12.9 | 11.7 | 11.6 | top |  |
| 17 | Pale Moon Cloak (18734) | 12.4 |  |  |  | 12.4 | 16.4 | 12.2 | 13.6 | 10.5 | 9.3 | 8.6 | top |  |
| 18 | Stoneskin Gargoyle Cape (13397) | 12.8 |  |  |  | 12.8 | 15.2 | 12.9 | 14.7 | 11.4 | 9.9 | 8.7 | top, guide |  |
| 19 | Sapphiron Drape (17078) | 13.6 |  |  |  | 13.6 | 14.8 | 12.8 | 13.2 | 11.7 | 10.9 | 10.8 | top |  |
| 20 | Fel Cape (279269) | 14.0 |  |  |  | 14.0 | 14.4 | 13.1 | 14.6 | 11.2 | 9.6 | 9.5 | top |  |
| 21 | Chromatic Cloak (18509) | 13.2 |  |  |  | 13.2 | 13.6 | 12.2 | 14.2 | 10.7 | 10.2 | 9.4 | top |  |
| 23 | Predator's Shroud (287044) | 11.4 |  |  |  | 11.4 | 13.9 | 11.7 | 13.6 | 10.4 | 9.2 | 7.8 | top |  |
| 24 | Phantom Commander Cloak (278259) | 7.5 |  |  |  | 7.5 | 13.8 | 8.3 | 10.4 | 9.2 | 10.8 | 7.3 | top |  |
| 25 | Shadow Prowler's Cloak (22269) | 9.5 |  |  |  | 9.5 | 13.7 | 9.9 | 12.2 | 9.6 | 9.6 | 7.2 | top |  |
| 26 | The Emperor's New Cape (11930) | 11.2 |  |  |  | 11.2 | 13.2 | 11.3 | 13.4 | 9.9 | 8.3 | 7.1 | top, guide |  |
| 27 | Deathguard's Cloak (20068) | 11.2 |  |  |  | 11.2 | 13.1 | 11.3 | 12.6 | 10.1 | 9.1 | 8.3 | top |  |
| 28 | Cloak of Earth and Sky (279270) | 12.1 |  |  |  | 12.1 | 12.7 | 11.8 | 13.0 | 9.9 | 8.0 | 7.8 | top |  |
| 30 | Redoubt Cloak (18495) | 9.9 |  |  |  | 9.9 | 11.5 | 9.8 | 11.4 | 8.9 | 8.9 | 5.8 | guide |  |

## chest (41 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 30.9 |  |  |  | 30.9 | 70.3 | 32.2 | 31.9 | 31.6 | 36.5 | 29.8 | top |  |
| 2 | Tunic of the Restless (278449) | 30.4 |  |  |  | 30.4 | 54.1 | 30.6 | 34.2 | 28.8 | 29.1 | 23.1 | top |  |
| 3 | Blightbark Hauberk (278251) | 32.6 |  |  |  | 32.6 | 53.5 | 31.1 | 29.1 | 27.2 | 25.6 | 24.4 | top |  |
| 4 | Ritualforged Breastplate (280210) | 37.4 |  |  |  | 37.4 | 51.6 | 36.2 | 35.0 | 31.4 | 28.7 | 27.7 | top |  |
| 5 | Wildfang Chainmail (278544) | 32.8 |  |  |  | 32.8 | 51.2 | 32.0 | 32.6 | 29.4 | 28.9 | 24.8 | top |  |
| 6 | Vest of the Lightless Sky (278509) | 32.8 |  |  |  | 32.8 | 51.1 | 31.5 | 33.3 | 29.7 | 30.3 | 26.9 | top |  |
| 7 | Furbolg Rib Protector (280084) | 27.1 |  |  |  | 27.1 | 50.5 | 26.8 | 27.6 | 24.4 | 24.1 | 20.2 | top, guide |  |
| 8 | Robe of Withered Boughs (278236) | 24.6 |  |  |  | 24.6 | 50.3 | 23.2 | 21.3 | 21.9 | 21.9 | 20.6 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 29.7 |  |  |  | 29.7 | 50.0 | 30.1 | 33.0 | 28.4 | 28.2 | 23.2 | top |  |
| 10 | Cuirass of the Broken Oath (278275) | 38.0 |  |  |  | 38.0 | 46.1 | 36.9 | 39.7 | 33.6 | 32.9 | 28.6 | top | yes |
| 11 | Dawn Armor (252483) | 22.1 |  |  |  | 22.1 | 44.4 | 21.9 | 24.3 | 22.8 | 26.3 | 20.2 | top |  |
| 12 | Robes of Dark Summons (280057) | 20.9 |  |  |  | 20.9 | 43.6 | 20.0 | 19.0 | 18.2 | 17.6 | 16.5 | top |  |
| 13 | Spiritcaller Armor (280955) | 37.2 |  |  | 2.0 | 39.2 | 41.5 | 37.5 | 37.2 | 32.6 | 29.8 | 29.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Onyxia Scale Breastplate (15141) | 34.6 |  |  |  | 34.6 | 39.9 | 33.5 | 34.5 | 29.2 | 28.1 | 25.4 | top, current |  |
| 15 | Savage Gladiator Chain (11726) | 31.4 |  |  | 2.5 | 33.9 | 39.0 | 32.9 | 35.0 | 29.4 | 28.1 | 25.8 | top, guide |  |
| 16 | Shadowcraft Tunic (16721) | 20.6 |  |  | 1.8 | 22.4 | 38.9 | 22.7 | 25.1 | 21.7 | 22.1 | 17.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Embrace (280961) | 34.5 |  |  | 1.6 | 36.2 | 38.1 | 34.5 | 34.4 | 29.6 | 26.6 | 26.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Cutthroat Chestguard (276739) | 25.4 |  |  |  | 25.4 | 38.0 | 24.6 | 24.4 | 20.6 | 18.1 | 17.4 | top |  |
| 19 | Chain of The Five Thunders (227024) | 32.2 |  |  | 1.5 | 33.7 | 36.0 | 32.1 | 31.9 | 28.1 | 25.9 | 25.6 | top |  |
| 20 | Dreambound Husk (278429) | 27.9 |  |  |  | 27.9 | 35.2 | 27.9 | 31.1 | 26.6 | 27.9 | 20.6 | top |  |
| 21 | Breastplate of the Drowned Moon (278931) | 32.4 |  |  |  | 32.4 | 34.8 | 30.2 | 29.3 | 26.5 | 25.2 | 24.9 | top |  |
| 22 | Chain of the Dark Elder (278314) | 27.1 |  |  |  | 27.1 | 34.5 | 27.1 | 26.9 | 25.2 | 26.1 | 22.9 | top |  |
| 23 | Beaststalker's Tunic (16674) | 26.1 |  |  | 1.8 | 27.9 | 34.0 | 28.0 | 29.9 | 25.2 | 24.1 | 20.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ogre Forged Hauberk (18530) | 27.8 |  |  |  | 27.8 | 34.0 | 27.1 | 29.1 | 24.6 | 24.2 | 21.1 | top, guide |  |
| 25 | Scales of the Devourer (282027) | 27.0 |  |  |  | 27.0 | 32.0 | 27.3 | 28.9 | 23.7 | 21.8 | 19.3 | top |  |
| 26 | Spiritcaller Breastplate (280950) | 29.3 |  |  | 0.4 | 29.7 | 30.6 | 28.6 | 28.4 | 23.6 | 19.9 | 19.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Vest of The Five Thunders (227004) | 25.2 |  |  | 1.5 | 26.6 | 30.0 | 25.6 | 25.8 | 20.1 | 21.5 | 21.1 | top |  |
| 28 | Tunic of The Five Thunders (227016) | 27.1 |  |  | 1.5 | 28.6 | 29.9 | 26.9 | 26.9 | 23.1 | 21.0 | 20.7 | top |  |
| 29 | Starshaper Vestments (278307) | 27.3 |  |  |  | 27.3 | 29.8 | 25.8 | 25.6 | 23.2 | 21.9 | 21.6 | top |  |
| 30 | Royal Decorated Armor (11820) | 26.2 |  |  |  | 26.2 | 29.6 | 26.3 | 28.6 | 22.1 | 18.9 | 16.9 | top |  |
| 33 | Bloodmail Hauberk (14611) | 24.1 |  |  | 2.5 | 26.6 | 28.6 | 25.7 | 25.1 | 22.2 | 22.1 | 18.8 | set partner |  |
| 34 | Vest of Elements (16666) | 23.8 |  |  | 1.9 | 25.6 | 27.9 | 24.9 | 24.4 | 20.6 | 19.9 | 19.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defias Enforcer's Chest (287020) | 17.4 |  |  |  | 17.4 | 23.8 | 18.1 | 20.7 | 17.1 | 16.9 | 13.6 | unvalued: set not in the sim |  |
| 70 | Necropile Robe (14626) | 18.4 |  |  | 2.9 | 21.4 | 22.2 | 20.8 | 21.9 | 18.2 | 15.4 | 15.3 | set partner |  |
| 80 | Dreadmist Robe (16700) | 17.4 |  |  | 1.9 | 19.3 | 20.9 | 18.4 | 19.9 | 15.1 | 14.8 | 14.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Wildheart Vest (16706) | 15.6 |  |  | 2.8 | 18.4 | 18.9 | 17.6 | 17.6 | 15.4 | 13.7 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Armor (15056) | 15.6 |  |  | 0.8 | 16.4 | 18.6 | 14.3 | 14.2 | 13.5 | 16.6 | 13.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 14.9 |  |  | 1.9 | 16.8 | 17.5 | 15.9 | 15.9 | 14.3 | 12.9 | 12.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Robes (16688) | 14.5 |  |  | 1.9 | 16.4 | 17.4 | 15.4 | 14.9 | 14.3 | 13.4 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dragonscale Breastplate (8367) | 15.3 |  |  |  | 15.3 | 15.3 | 15.1 | 16.4 | 11.8 | 10.1 | 9.2 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 1.8 |  |  |  | 1.8 | 1.8 | 1.8 | 1.5 | 1.2 | 1.1 | 1.0 | unvalued: set not in the sim |  |

## wrist (38 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 18.6 |  |  |  | 18.6 | 41.6 | 18.4 | 19.4 | 18.1 | 18.9 | 15.3 | top |  |
| 2 | Kindred Bands (278499) | 22.2 |  |  |  | 22.2 | 39.5 | 21.9 | 22.9 | 20.7 | 20.9 | 17.4 | top, current | yes |
| 3 | Stillwind's Bindings (278502) | 16.0 |  |  |  | 16.0 | 31.9 | 15.9 | 17.1 | 15.2 | 15.3 | 12.4 | top |  |
| 4 | Blackmist Armguards (12966) | 15.4 |  |  |  | 15.4 | 27.6 | 14.8 | 15.3 | 13.1 | 12.1 | 11.1 | top |  |
| 5 | Slashclaw Bracers (13211) | 13.4 |  |  |  | 13.4 | 27.3 | 13.0 | 12.9 | 11.8 | 11.8 | 10.1 | top, guide |  |
| 6 | Astral Bindings (278300) | 21.1 |  |  |  | 21.1 | 27.2 | 21.8 | 22.2 | 19.1 | 19.2 | 16.5 | top |  |
| 7 | Dreamsap Wristguards (278542) | 14.3 |  |  |  | 14.3 | 27.1 | 13.4 | 12.4 | 12.4 | 12.2 | 11.6 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 14.8 |  |  |  | 14.8 | 26.9 | 14.2 | 13.9 | 12.1 | 10.7 | 10.1 | top |  |
| 9 | Moonwake Bands (278210) | 13.3 |  |  |  | 13.3 | 26.1 | 12.8 | 12.4 | 11.6 | 11.0 | 10.3 | top |  |
| 10 | Bracers of Unending Watch (278978) | 19.2 |  |  |  | 19.2 | 26.1 | 19.6 | 18.2 | 14.2 | 14.7 | 14.3 | top |  |
| 11 | Black Court Bindings (279047) | 11.6 |  |  |  | 11.6 | 23.9 | 10.9 | 10.7 | 10.1 | 9.4 | 8.6 | top |  |
| 12 | Vambraces of Echoing Stone (279494) | 18.9 |  |  |  | 18.9 | 20.6 | 17.8 | 17.6 | 15.7 | 14.9 | 14.7 | top |  |
| 13 | Bracers of Natural Order (278458) | 17.9 |  |  |  | 17.9 | 19.1 | 17.4 | 17.4 | 15.1 | 13.3 | 13.1 | top |  |
| 14 | Snowdrift Bindings (278321) | 17.8 |  |  |  | 17.8 | 18.6 | 16.6 | 16.5 | 14.5 | 13.1 | 12.9 | top |  |
| 15 | Bracers of Elsewhere (278943) | 15.6 |  |  |  | 15.6 | 18.5 | 15.2 | 16.1 | 11.1 | 12.9 | 12.7 | top |  |
| 16 | Forest Stalker's Bracers (19587) | 12.9 |  |  |  | 12.9 | 18.3 | 13.6 | 15.8 | 13.1 | 13.3 | 10.4 | top |  |
| 17 | Tranquil Wristguards (279256) | 16.9 |  |  |  | 16.9 | 17.6 | 16.4 | 16.7 | 13.9 | 11.9 | 11.7 | top, guide |  |
| 18 | Sky-Shorn Bracers (278473) | 13.4 |  |  |  | 13.4 | 17.6 | 13.4 | 14.2 | 12.6 | 12.8 | 10.4 | top |  |
| 19 | Beaststalker's Bindings (16681) | 11.1 |  |  | 1.8 | 12.9 | 16.9 | 13.3 | 15.1 | 12.3 | 12.1 | 9.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Bindings of Elements (16671) | 10.9 |  |  | 1.9 | 12.8 | 16.8 | 12.3 | 11.9 | 10.8 | 9.9 | 9.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Bands of The Five Thunders (227017) | 14.3 |  |  | 1.5 | 15.8 | 16.7 | 15.4 | 15.3 | 13.4 | 11.9 | 11.8 | top |  |
| 22 | Bands of the Abyss (278435) | 11.8 |  |  |  | 11.8 | 16.4 | 12.2 | 14.3 | 11.7 | 11.8 | 9.2 | top |  |
| 23 | Forest Stalker's Bracers (19589) | 11.2 |  |  |  | 11.2 | 16.1 | 11.8 | 13.8 | 11.4 | 11.7 | 9.1 | top |  |
| 24 | Stormroot Bindings (278213) | 14.6 |  |  |  | 14.6 | 15.7 | 14.2 | 14.1 | 12.1 | 10.6 | 10.4 | top |  |
| 25 | Bindings of The Five Thunders (227001) | 12.3 |  |  | 1.5 | 13.8 | 15.6 | 13.3 | 13.7 | 10.5 | 11.4 | 11.2 | top |  |
| 26 | Bracers of the Unmade King (280208) | 13.4 |  |  |  | 13.4 | 15.4 | 13.0 | 14.2 | 10.3 | 10.8 | 10.7 | top |  |
| 27 | Rubicund Armguards (11679) | 13.1 |  |  |  | 13.1 | 15.2 | 13.1 | 14.6 | 11.3 | 9.8 | 8.5 | top, guide |  |
| 28 | Yeti Hide Bracers (19113) | 12.4 |  |  |  | 12.4 | 14.8 | 12.6 | 14.3 | 11.1 | 9.8 | 8.4 | top |  |
| 29 | Shadowcraft Bracers (16710) | 8.8 |  |  | 1.8 | 10.6 | 14.6 | 11.1 | 12.9 | 10.7 | 10.8 | 8.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Rootsilk Cuffs (279511) | 13.9 |  |  |  | 13.9 | 14.4 | 13.4 | 13.7 | 11.3 | 9.5 | 9.3 | top |  |
| 32 | Windtalker's Wristguards (19582) | 13.6 |  |  |  | 13.6 | 14.3 | 13.2 | 13.1 | 11.2 | 10.1 | 9.9 | top |  |
| 33 | Demon Howl Wristguards (18394) | 13.4 |  |  |  | 13.4 | 13.6 | 13.3 | 14.2 | 10.6 | 8.1 | 8.0 | top |  |
| 38 | Necropile Cuffs (14629) | 10.3 |  |  | 2.9 | 13.2 | 13.7 | 12.8 | 13.3 | 11.6 | 10.2 | 10.1 | top |  |
| 45 | Bracers of The Five Thunders (227009) | 10.9 |  |  | 1.5 | 12.3 | 12.8 | 11.9 | 11.8 | 10.2 | 8.9 | 8.8 | set partner |  |
| 69 | Dreadmist Bracers (16703) | 9.1 |  |  | 1.9 | 11.0 | 11.4 | 10.6 | 10.9 | 9.5 | 8.3 | 8.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Bindings (16683) | 7.0 |  |  | 1.9 | 8.9 | 10.0 | 8.4 | 8.8 | 7.0 | 7.8 | 7.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Bracers (16714) | 6.2 |  |  | 2.8 | 9.1 | 9.7 | 8.6 | 7.8 | 8.3 | 8.4 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Bracers (16697) | 6.8 |  |  | 1.9 | 8.7 | 8.9 | 8.3 | 8.6 | 7.5 | 6.7 | 6.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (44 of 1765 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 27.0 |  |  |  | 27.0 | 55.8 | 26.3 | 23.4 | 22.3 | 23.8 | 22.4 | top |  |
| 2 | Storm Gauntlets (12632) | 16.2 | 22.8 |  |  | 39.0 | 52.0 | 38.5 | 37.3 | 36.5 | 35.8 | 35.0 | top, current | yes |
| 3 | Gloves of Bitter Service (278464) | 27.4 |  |  |  | 27.4 | 47.6 | 27.4 | 26.8 | 25.4 | 27.7 | 22.6 | top |  |
| 4 | Talons of the Iron Raven (279503) | 32.1 |  |  |  | 32.1 | 46.8 | 34.0 | 33.4 | 30.7 | 33.8 | 29.1 | top |  |
| 5 | Legionmaster's Handgrips (278988) | 27.6 |  |  |  | 27.6 | 45.5 | 26.1 | 26.0 | 21.6 | 23.9 | 22.9 | top |  |
| 6 | Thunderwake Handguards (278510) | 27.1 |  |  |  | 27.1 | 45.1 | 26.0 | 24.9 | 22.8 | 21.1 | 20.1 | top |  |
| 7 | Spiritcaller Grips (280952) | 27.1 |  |  | 2.0 | 29.1 | 42.7 | 28.1 | 27.0 | 25.1 | 23.4 | 22.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Voone's Vice Grips (13963) | 21.8 |  |  |  | 21.8 | 42.2 | 21.2 | 21.2 | 19.0 | 18.2 | 15.9 | top, guide |  |
| 9 | Spiritcaller Gloves (280958) | 24.9 |  |  | 1.6 | 26.5 | 39.5 | 25.4 | 24.4 | 22.2 | 20.5 | 19.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Skyfury Gauntlets (20133) | 23.4 |  |  |  | 23.4 | 36.6 | 21.9 | 21.4 | 19.3 | 18.5 | 17.8 | top |  |
| 11 | Gauntlets of The Five Thunders (227006) | 20.8 |  |  | 1.5 | 22.3 | 35.1 | 21.2 | 20.1 | 18.9 | 17.8 | 17.0 | top |  |
| 12 | Spiritcaller Gloves (276539) | 21.8 |  |  | 1.6 | 23.4 | 35.0 | 22.4 | 21.4 | 19.7 | 18.1 | 17.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Godhunter Grips (278390) | 21.4 |  |  |  | 21.4 | 33.0 | 21.6 | 23.9 | 20.2 | 19.9 | 16.6 | top |  |
| 14 | Mirewoven Mitts (278413) | 15.6 |  |  |  | 15.6 | 30.2 | 14.4 | 13.8 | 13.2 | 12.5 | 11.8 | top |  |
| 15 | Starbreaker Gauntlets (278496) | 27.4 |  |  |  | 27.4 | 29.8 | 25.9 | 25.4 | 22.9 | 21.9 | 21.6 | top |  |
| 16 | Gauntlets of Accuracy (18349) | 13.2 |  |  |  | 13.2 | 29.3 | 13.2 | 13.1 | 12.6 | 13.8 | 11.0 | top |  |
| 17 | Mourning Handguards (279257) | 23.1 |  |  |  | 23.1 | 28.9 | 23.2 | 25.6 | 21.1 | 19.9 | 16.6 | top, guide |  |
| 18 | Gloves of Stolen Divinity (280209) | 21.8 |  |  |  | 21.8 | 28.6 | 21.6 | 24.6 | 20.6 | 21.1 | 17.6 | top |  |
| 19 | Dreadmist Wraps (16705) | 14.3 |  |  | 1.9 | 16.2 | 28.4 | 15.3 | 15.1 | 13.9 | 13.0 | 12.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Darkspinner Claws (13532) | 17.2 |  |  |  | 17.2 | 28.1 | 16.6 | 16.9 | 14.0 | 13.1 | 11.7 | top |  |
| 23 | Gauntlets of Elements (16672) | 14.2 |  |  | 1.9 | 16.1 | 27.5 | 15.2 | 13.8 | 13.7 | 13.4 | 12.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Longwatch Handguards (278205) | 19.6 |  |  |  | 19.6 | 27.4 | 19.1 | 20.8 | 19.0 | 21.1 | 17.0 | top |  |
| 25 | Raider Gloves (272099) | 19.3 |  |  |  | 19.3 | 26.8 | 20.1 | 23.6 | 19.2 | 19.0 | 14.9 | top |  |
| 26 | Stormshroud Gloves (21278) | 11.6 |  |  | 0.8 | 12.4 | 25.0 | 11.0 | 10.0 | 10.4 | 11.4 | 10.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 27 | Soulwake Gauntlets (278438) | 23.9 |  |  |  | 23.9 | 24.9 | 22.5 | 23.3 | 19.0 | 16.7 | 16.4 | top |  |
| 28 | Spiritcaller Grips (273933) | 21.2 |  |  | 2.0 | 23.2 | 24.5 | 22.6 | 22.6 | 19.7 | 17.4 | 17.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 29 | Raider Handguards (272101) | 23.1 |  |  |  | 23.1 | 24.2 | 22.2 | 21.6 | 18.7 | 16.3 | 16.0 | top |  |
| 30 | Gloves of Flourishing Grace (278407) | 23.1 |  |  |  | 23.1 | 24.2 | 21.7 | 23.2 | 19.1 | 16.7 | 16.6 | top |  |
| 31 | Fists of The Five Thunders (227022) | 20.4 |  |  | 1.5 | 21.9 | 23.3 | 20.6 | 20.6 | 18.2 | 17.2 | 17.0 | top |  |
| 33 | Gauntlets of Deftness (22410) | 17.9 |  |  |  | 17.9 | 23.2 | 18.1 | 19.9 | 16.4 | 16.0 | 12.9 | guide |  |
| 34 | Savage Gladiator Grips (11730) | 17.8 |  |  | 2.5 | 20.3 | 23.0 | 20.1 | 21.1 | 17.9 | 16.5 | 15.0 | set partner |  |
| 35 | Bloodmail Gauntlets (14615) | 19.3 |  |  | 2.5 | 21.8 | 22.9 | 20.5 | 20.6 | 18.2 | 17.1 | 16.9 | top |  |
| 36 | Gloves of Unbound Thought (279485) | 21.2 |  |  |  | 21.2 | 22.9 | 19.7 | 19.9 | 17.9 | 16.9 | 16.7 | top |  |
| 37 | Albinofur Grips (280026) | 17.5 |  | 2.1 |  | 19.6 | 22.8 | 19.9 | 21.9 | 17.2 | 15.2 | 13.3 | top |  |
| 38 | Spiritcaller Gauntlets (280949) | 21.6 |  |  | 0.4 | 21.9 | 22.8 | 20.9 | 20.5 | 17.9 | 15.5 | 15.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Beaststalker's Gloves (16676) | 15.6 |  |  | 1.8 | 17.4 | 21.2 | 17.4 | 18.6 | 15.8 | 15.2 | 13.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Scalegut Clenchers (275616) | 17.6 |  |  |  | 17.6 | 20.4 | 17.7 | 19.8 | 15.1 | 12.8 | 11.1 | guide |  |
| 47 | Quickdraw Gloves (18377) | 15.4 |  |  |  | 15.4 | 20.1 | 15.1 | 16.4 | 14.9 | 17.2 | 11.5 | top |  |
| 50 | Spiritcaller Gauntlets (273937) | 18.6 |  |  | 0.4 | 19.1 | 19.8 | 18.2 | 17.9 | 15.6 | 13.4 | 13.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Shadowcraft Gloves (16712) | 12.8 |  |  | 1.8 | 14.7 | 18.6 | 15.0 | 16.9 | 13.9 | 13.6 | 11.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Grasp of The Five Thunders (227014) | 13.9 |  |  | 1.5 | 15.4 | 16.0 | 14.9 | 14.8 | 12.6 | 11.0 | 10.8 | set partner |  |
| 132 | Magister's Gloves (16684) | 9.4 |  |  | 1.9 | 11.3 | 11.8 | 10.8 | 10.8 | 9.8 | 8.9 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Gloves (16692) | 8.2 |  |  | 1.9 | 10.2 | 10.6 | 9.8 | 9.9 | 8.7 | 7.8 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Wildheart Gloves (16717) | 5.0 |  |  | 2.8 | 7.8 | 8.2 | 7.3 | 6.8 | 6.8 | 6.8 | 6.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 23.9 |  |  |  | 23.9 | 44.3 | 23.9 | 25.8 | 22.8 | 22.9 | 19.0 | top |  |
| 2 | Wildkeeper's Cord (278204) | 20.9 |  |  |  | 20.9 | 40.0 | 19.9 | 18.6 | 18.1 | 17.5 | 16.6 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 28.6 |  |  |  | 28.6 | 39.9 | 27.7 | 27.1 | 24.3 | 22.2 | 21.5 | top | yes |
| 4 | Waistband of Ala'ro (278320) | 26.3 |  |  |  | 26.3 | 39.5 | 25.2 | 24.5 | 22.1 | 20.0 | 19.2 | top |  |
| 5 | Moonsplitter Cord (278308) | 19.9 |  |  |  | 19.9 | 39.0 | 18.9 | 19.8 | 19.8 | 22.8 | 18.6 | top |  |
| 6 | Girdle of The Five Thunders (227018) | 20.9 |  |  | 1.5 | 22.4 | 35.4 | 21.4 | 20.2 | 19.1 | 18.1 | 17.4 | top |  |
| 7 | Webwoven Sash (278659) | 19.6 |  |  |  | 19.6 | 32.5 | 18.6 | 18.1 | 17.0 | 15.8 | 15.1 | top |  |
| 8 | Winterhide Cinch (278616) | 26.5 |  |  |  | 26.5 | 32.0 | 25.9 | 25.4 | 22.8 | 22.5 | 22.4 | top, current |  |
| 9 | Marksman's Girdle (22232) | 14.1 |  |  |  | 14.1 | 31.8 | 14.2 | 14.8 | 14.2 | 15.9 | 12.2 | top |  |
| 10 | Cord of Ancient Burden (278497) | 20.2 |  |  |  | 20.2 | 30.1 | 20.8 | 25.1 | 21.4 | 24.6 | 15.6 | top |  |
| 11 | Ban'thok Sash (11662) | 14.8 |  |  |  | 14.8 | 27.6 | 13.9 | 13.2 | 12.9 | 12.4 | 11.8 | top |  |
| 12 | Clutch of Andros (13956) | 14.7 |  |  |  | 14.7 | 27.0 | 13.6 | 12.6 | 12.7 | 12.2 | 11.6 | top |  |
| 13 | Belt of Endless Marches (278256) | 19.2 |  |  |  | 19.2 | 26.6 | 19.5 | 21.6 | 18.7 | 19.3 | 15.2 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 25.0 |  |  |  | 25.0 | 26.4 | 23.3 | 23.4 | 20.4 | 18.7 | 18.4 | top |  |
| 15 | Belt of Faded Steps (278416) | 23.9 |  |  |  | 23.9 | 25.3 | 22.4 | 22.6 | 19.6 | 18.1 | 17.9 | top |  |
| 16 | Starcaller Cord (279489) | 22.4 |  |  |  | 22.4 | 25.1 | 21.9 | 22.4 | 17.6 | 17.4 | 17.1 | top |  |
| 17 | Grovemender's Cinch (278392) | 22.5 |  |  |  | 22.5 | 24.0 | 20.9 | 20.6 | 18.4 | 17.4 | 17.1 | top |  |
| 18 | Bloodmail Belt (14614) | 17.6 |  |  | 2.5 | 20.1 | 23.9 | 20.1 | 21.2 | 18.4 | 17.6 | 15.6 | top |  |
| 19 | Blackmaw Chain Belt (280067) | 17.6 |  |  |  | 17.6 | 23.2 | 17.8 | 19.6 | 16.4 | 17.9 | 12.3 | top, guide |  |
| 20 | Warpwood Binding (18393) | 18.1 |  |  |  | 18.1 | 22.1 | 17.4 | 18.9 | 16.1 | 16.0 | 13.9 | top, guide |  |
| 21 | Cord of The Five Thunders (227008) | 19.4 |  |  | 1.5 | 20.9 | 22.1 | 19.5 | 19.4 | 17.3 | 16.4 | 16.1 | top |  |
| 22 | Defiler's Chain Girdle (20150) | 17.7 |  |  | 2.3 | 20.0 | 21.1 | 19.1 | 19.6 | 16.6 | 15.6 | 15.4 | top |  |
| 23 | Defiler's Mail Girdle (20195) | 18.0 |  |  | 2.3 | 20.3 | 21.1 | 18.8 | 18.7 | 16.8 | 15.8 | 15.6 | top |  |
| 25 | Scalegut Belt (275617) | 16.7 |  |  |  | 16.7 | 20.4 | 17.0 | 19.2 | 14.8 | 13.2 | 11.0 | top, guide |  |
| 26 | Windseeker's Belt (272410) | 18.5 |  |  |  | 18.5 | 20.2 | 18.4 | 18.6 | 15.8 | 14.1 | 13.8 | top |  |
| 27 | Dinosaur Hide Belt (287040) | 16.8 |  |  |  | 16.8 | 19.9 | 16.9 | 19.1 | 14.6 | 12.7 | 10.8 | top |  |
| 29 | Frostwolf Mail Belt (19088) | 16.1 |  |  |  | 16.1 | 19.4 | 16.0 | 17.1 | 14.3 | 13.3 | 11.4 | guide |  |
| 30 | Sash of The Five Thunders (227010) | 17.1 |  |  | 1.5 | 18.6 | 19.4 | 17.6 | 17.6 | 15.2 | 13.7 | 13.5 | top |  |
| 31 | Belt of the Archmage (18405) | 17.6 |  |  |  | 17.6 | 19.3 | 16.3 | 16.5 | 15.2 | 14.7 | 14.5 | top |  |
| 33 | Defiler's Cloth Girdle (20163) | 15.2 |  |  | 2.3 | 17.6 | 18.8 | 16.4 | 16.6 | 14.8 | 14.3 | 14.2 | top |  |
| 35 | Defiler's Leather Girdle (20190) | 15.0 |  |  | 2.3 | 17.4 | 18.4 | 16.4 | 16.8 | 14.6 | 14.1 | 13.9 | set partner |  |
| 37 | Beaststalker's Belt (16680) | 13.4 |  |  | 1.8 | 15.3 | 18.4 | 15.2 | 15.8 | 13.9 | 13.6 | 12.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Defiler's Lizardhide Girdle (20171) | 15.3 |  |  | 2.3 | 17.6 | 18.4 | 16.1 | 15.9 | 14.7 | 14.2 | 14.1 | set partner |  |
| 39 | Shadowcraft Belt (16713) | 12.6 |  |  | 1.8 | 14.3 | 18.4 | 14.7 | 16.7 | 13.8 | 13.4 | 11.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Cord of Elements (16673) | 13.4 |  |  | 1.9 | 15.3 | 16.8 | 14.6 | 14.4 | 12.2 | 12.7 | 12.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Wildheart Belt (16716) | 10.9 |  |  | 2.8 | 13.8 | 14.2 | 13.2 | 13.1 | 11.9 | 10.8 | 10.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Belt (16702) | 10.8 |  |  | 1.9 | 12.8 | 13.8 | 12.2 | 12.7 | 10.8 | 10.3 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Belt (16685) | 9.8 |  |  | 1.9 | 11.8 | 12.8 | 11.1 | 10.8 | 10.1 | 10.2 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Belt (16696) | 7.9 |  |  | 1.9 | 9.8 | 10.3 | 9.1 | 8.7 | 8.7 | 8.4 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 33.5 |  |  |  | 33.5 | 55.2 | 33.1 | 36.0 | 31.2 | 32.3 | 26.4 | top, current |  |
| 2 | Prestor's Stride (278553) | 32.9 |  |  |  | 32.9 | 52.0 | 32.5 | 34.2 | 29.8 | 29.1 | 24.5 | top |  |
| 3 | Dreadspun Legwraps (278934) | 31.8 |  |  |  | 31.8 | 51.5 | 29.8 | 30.4 | 27.2 | 26.6 | 24.9 | top |  |
| 4 | Leggings of the White Summit (278319) | 33.8 |  |  |  | 33.8 | 50.7 | 32.0 | 32.9 | 28.2 | 25.8 | 24.8 | top |  |
| 5 | Dusksong Dungarees (278294) | 37.1 |  |  |  | 37.1 | 50.0 | 38.0 | 41.9 | 34.4 | 35.4 | 30.4 | top | yes |
| 6 | Nightsaber Leggings (279488) | 30.4 |  |  |  | 30.4 | 49.7 | 30.6 | 34.4 | 28.2 | 26.8 | 22.0 | top |  |
| 7 | Wildweave Pants (278389) | 28.1 |  |  |  | 28.1 | 49.0 | 26.6 | 25.6 | 24.6 | 23.5 | 22.4 | top |  |
| 8 | Overgrowth Leggings (279516) | 34.2 |  |  |  | 34.2 | 47.9 | 32.9 | 31.9 | 28.6 | 25.8 | 24.9 | top |  |
| 9 | Greatbear Legguards (278958) | 34.4 |  |  |  | 34.4 | 45.9 | 35.5 | 38.0 | 32.4 | 33.5 | 26.9 | top |  |
| 10 | Kilt of The Five Thunders (227005) | 25.6 |  |  | 1.5 | 27.1 | 40.4 | 25.9 | 24.4 | 22.7 | 21.3 | 20.4 | top |  |
| 11 | Moonscribe Trousers (278520) | 26.4 |  |  |  | 26.4 | 40.1 | 24.9 | 23.8 | 23.1 | 22.0 | 21.2 | top |  |
| 12 | Plaguehound Leggings (18736) | 19.8 |  |  |  | 19.8 | 39.6 | 20.2 | 22.5 | 20.0 | 21.4 | 16.4 | top |  |
| 13 | Spiritcaller Leggings (280954) | 34.9 |  |  | 2.0 | 36.9 | 39.0 | 35.2 | 35.2 | 30.7 | 27.9 | 27.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Outrider's Leather Pants (22740) | 30.6 |  |  |  | 30.6 | 38.3 | 30.4 | 35.0 | 27.8 | 26.4 | 22.0 | top |  |
| 15 | Leggings of Ancient Council (278443) | 33.9 |  |  |  | 33.9 | 36.3 | 31.9 | 32.0 | 27.7 | 25.6 | 25.1 | top |  |
| 16 | Legguards of the Chromatic Defier (12903) | 27.6 |  |  |  | 27.6 | 36.2 | 28.2 | 31.8 | 26.1 | 25.8 | 20.8 | top, guide |  |
| 17 | Spiritcaller Leggings (273932) | 29.2 |  |  | 2.0 | 31.2 | 35.9 | 31.1 | 32.1 | 27.6 | 25.6 | 23.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Blademaster Leggings (12963) | 20.3 |  |  |  | 20.3 | 35.6 | 18.4 | 16.8 | 17.9 | 23.4 | 16.9 | top |  |
| 19 | Outrider's Lizardhide Pants (22741) | 30.9 |  |  |  | 30.9 | 35.1 | 30.3 | 31.5 | 27.1 | 24.9 | 23.1 | top |  |
| 20 | Spiritcaller Kilt (280960) | 31.4 |  |  | 1.6 | 33.0 | 34.9 | 32.1 | 31.8 | 27.5 | 24.0 | 23.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Leggings of Borrowed Flesh (278436) | 25.1 |  |  |  | 25.1 | 34.4 | 24.6 | 26.1 | 24.1 | 26.4 | 21.4 | top |  |
| 22 | Kaldorei Resistance Leggings (278511) | 30.3 |  |  |  | 30.3 | 34.0 | 29.9 | 31.1 | 26.0 | 23.4 | 21.6 | top |  |
| 23 | Leggings of Forgotten Duty (278248) | 27.6 |  |  |  | 27.6 | 34.0 | 27.6 | 29.4 | 25.2 | 26.4 | 20.1 | top |  |
| 24 | Spiritcaller Pants (280947) | 32.1 |  |  | 0.4 | 32.5 | 33.9 | 30.6 | 30.9 | 26.1 | 23.1 | 22.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Leggings of Destruction (18524) | 28.9 |  |  |  | 28.9 | 33.2 | 27.9 | 29.9 | 24.6 | 22.9 | 20.6 | top, guide |  |
| 26 | Outrider's Mail Leggings (22676) | 31.6 |  |  |  | 31.6 | 33.2 | 29.9 | 30.2 | 25.6 | 22.9 | 22.6 | top |  |
| 27 | Legguards of Bitter Cold (278611) | 31.2 |  |  |  | 31.2 | 33.0 | 29.6 | 29.7 | 25.6 | 23.4 | 23.0 | top |  |
| 28 | Kilt of Eternal Devotion (278967) | 29.9 |  |  |  | 29.9 | 31.6 | 27.9 | 27.4 | 24.2 | 22.3 | 21.9 | top |  |
| 29 | Savage Gladiator Leggings (11728) | 23.5 |  |  | 2.5 | 26.0 | 31.1 | 26.4 | 28.9 | 23.5 | 21.8 | 18.9 | set partner |  |
| 30 | Bloodmail Legguards (14612) | 24.6 |  |  | 2.5 | 27.1 | 31.1 | 26.9 | 27.9 | 24.1 | 22.4 | 20.4 | set partner |  |
| 31 | Spiritcaller Kilt (276538) | 26.9 |  |  | 1.6 | 28.5 | 30.1 | 27.8 | 27.5 | 23.8 | 20.8 | 20.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 33 | Defias Enforcer's Legguards (276746) | 12.4 |  |  |  | 12.4 | 29.8 | 12.6 | 13.3 | 12.8 | 14.7 | 11.1 | unvalued: set not in the sim |  |
| 34 | Magister's Leggings (16687) | 16.3 |  |  | 1.9 | 18.2 | 29.6 | 17.1 | 16.6 | 15.8 | 15.0 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Spiritcaller Pants (273936) | 28.0 |  |  | 0.4 | 28.4 | 29.6 | 26.6 | 26.9 | 22.8 | 20.2 | 20.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Legplates of The Five Thunders (227020) | 26.0 |  |  | 1.5 | 27.5 | 28.9 | 26.7 | 26.4 | 22.9 | 20.4 | 20.1 | set partner |  |
| 37 | Beaststalker's Pants (16678) | 19.9 |  |  | 1.8 | 21.6 | 28.9 | 22.0 | 23.9 | 20.8 | 21.4 | 17.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Tristam Legguards (12964) | 24.5 |  |  |  | 24.5 | 26.9 | 23.9 | 24.1 | 20.2 | 20.7 | 16.1 | guide |  |
| 50 | Shadowcraft Pants (16709) | 16.6 |  |  | 1.8 | 18.4 | 25.0 | 19.1 | 22.4 | 18.0 | 17.8 | 13.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Leggings of The Five Thunders (227012) | 20.6 |  |  | 1.5 | 22.1 | 22.9 | 21.3 | 21.1 | 17.8 | 15.4 | 15.2 | set partner |  |
| 74 | Wildheart Kilt (16719) | 17.5 |  |  | 2.8 | 20.3 | 21.4 | 19.7 | 19.9 | 17.4 | 15.7 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Necropile Leggings (14632) | 17.7 |  |  | 2.9 | 20.6 | 21.2 | 19.9 | 20.8 | 17.6 | 15.0 | 14.8 | set partner |  |
| 82 | Kilt of Elements (16668) | 16.9 |  |  | 1.9 | 18.8 | 20.6 | 18.1 | 17.6 | 14.7 | 14.8 | 14.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Pants (15057) | 15.0 |  |  | 0.8 | 15.8 | 18.0 | 13.8 | 13.7 | 13.1 | 16.2 | 13.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 124 | Dreadmist Leggings (16699) | 14.4 |  |  | 1.9 | 16.4 | 17.1 | 15.8 | 16.4 | 13.9 | 12.2 | 12.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Devout Skirt (16694) | 12.4 |  |  | 1.9 | 14.3 | 14.9 | 13.7 | 14.1 | 12.2 | 10.8 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 26.7 |  |  |  | 26.7 | 50.5 | 25.1 | 23.9 | 22.9 | 21.9 | 20.6 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 27.4 |  |  |  | 27.4 | 48.0 | 26.8 | 27.1 | 25.3 | 25.8 | 21.8 | top, current | yes |
| 3 | Ashleaf Treads (278409) | 26.9 |  |  |  | 26.9 | 43.8 | 26.0 | 27.2 | 23.8 | 23.2 | 18.9 | top |  |
| 4 | Bloodmail Boots (14616) | 21.2 |  |  | 2.5 | 23.8 | 38.5 | 23.1 | 22.6 | 21.1 | 20.7 | 18.8 | top |  |
| 5 | Windreaver Greaves (13967) | 15.8 |  |  |  | 15.8 | 33.1 | 15.7 | 15.8 | 15.3 | 16.9 | 13.3 | top |  |
| 6 | Grovewalker Treads (278211) | 14.5 |  |  |  | 14.5 | 32.2 | 14.7 | 15.2 | 14.8 | 16.8 | 13.2 | top |  |
| 7 | Greaves of Withering Despair (22240) | 18.6 |  |  |  | 18.6 | 31.4 | 17.8 | 16.6 | 15.6 | 14.7 | 13.9 | top |  |
| 8 | Pulsewalker Boots (278919) | 23.1 |  |  |  | 23.1 | 29.9 | 22.9 | 25.6 | 21.1 | 21.1 | 17.4 | top |  |
| 9 | Spiritcaller Treads (280953) | 25.7 |  |  | 2.0 | 27.7 | 29.8 | 26.4 | 26.1 | 23.4 | 22.1 | 21.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Stillwater Striders (278930) | 22.2 |  |  |  | 22.2 | 29.5 | 22.1 | 25.9 | 21.0 | 21.1 | 17.1 | top |  |
| 11 | Foreststalker Treads (278480) | 22.6 |  |  |  | 22.6 | 28.6 | 22.4 | 25.9 | 20.6 | 20.0 | 16.8 | top |  |
| 12 | Kayser's Boots of Precision (22231) | 15.9 |  |  |  | 15.9 | 28.4 | 14.8 | 13.9 | 13.8 | 13.2 | 12.6 | top |  |
| 13 | Shriekstep Slippers (278463) | 11.4 |  |  |  | 11.4 | 27.4 | 10.2 | 8.1 | 10.2 | 11.1 | 10.4 | top |  |
| 14 | Spiritcaller Boots (280959) | 23.0 |  |  | 1.6 | 24.6 | 26.2 | 24.1 | 23.8 | 20.6 | 18.1 | 17.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Drudge Boots (21532) | 21.1 |  |  |  | 21.1 | 26.1 | 21.6 | 24.3 | 19.4 | 17.6 | 15.0 | top |  |
| 16 | Defiler's Chain Greaves (20154) | 19.4 |  |  | 2.3 | 21.7 | 25.7 | 21.8 | 23.6 | 19.4 | 17.9 | 15.6 | top, guide |  |
| 17 | Defiler's Mail Greaves (20199) | 19.4 |  |  | 2.3 | 21.7 | 25.7 | 21.8 | 23.6 | 19.4 | 17.9 | 15.6 | top |  |
| 18 | Spiritcaller Treads (273935) | 21.7 |  |  | 2.0 | 23.7 | 25.1 | 23.2 | 23.1 | 20.1 | 17.8 | 17.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Boots of Hidden Tracks (278503) | 16.9 |  |  |  | 16.9 | 24.6 | 17.8 | 21.2 | 17.1 | 17.4 | 12.9 | top |  |
| 20 | Shadowcraft Boots (16711) | 13.7 |  |  | 1.8 | 15.4 | 24.6 | 15.9 | 18.1 | 15.4 | 15.8 | 12.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Savage Gladiator Greaves (11731) | 17.6 |  |  | 2.5 | 20.1 | 24.4 | 20.4 | 22.3 | 18.4 | 17.3 | 14.9 | top, guide |  |
| 22 | Flickerstep Treads (278937) | 22.7 |  |  |  | 22.7 | 23.8 | 21.9 | 21.5 | 18.7 | 16.5 | 16.2 | top |  |
| 23 | Beaststalker's Boots (16675) | 15.8 |  |  | 1.8 | 17.6 | 23.1 | 18.1 | 20.1 | 16.8 | 16.6 | 13.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Spiritcaller Boots (276541) | 20.1 |  |  | 1.6 | 21.7 | 23.1 | 21.2 | 21.0 | 18.2 | 16.1 | 15.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Treads of The Five Thunders (227023) | 19.9 |  |  | 1.5 | 21.4 | 22.9 | 21.0 | 20.8 | 18.1 | 16.1 | 15.8 | top |  |
| 27 | Defiler's Leather Boots (20186) | 16.8 |  |  | 2.3 | 19.1 | 22.5 | 19.4 | 21.4 | 17.2 | 15.7 | 13.8 | top |  |
| 28 | Timmy's Galoshes (13402) | 17.6 |  |  |  | 17.6 | 22.5 | 17.8 | 19.4 | 16.2 | 15.7 | 12.8 | guide |  |
| 29 | Snowrunners (278656) | 21.1 |  |  |  | 21.1 | 22.4 | 20.6 | 20.5 | 17.3 | 14.8 | 14.6 | top |  |
| 30 | Defiler's Lizardhide Boots (20167) | 17.5 |  |  | 2.3 | 19.8 | 22.2 | 19.6 | 20.9 | 17.4 | 15.7 | 14.3 | top |  |
| 31 | Slippers of The Five Thunders (227007) | 19.2 |  |  | 1.5 | 20.7 | 21.9 | 20.1 | 19.6 | 17.3 | 15.5 | 15.2 | top |  |
| 32 | Spiritcaller Greaves (280945) | 20.6 |  |  | 0.4 | 21.1 | 21.9 | 20.4 | 20.2 | 16.9 | 14.4 | 14.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Swiftdart Battleboots (13284) | 17.2 |  |  |  | 17.2 | 21.8 | 17.3 | 18.9 | 15.8 | 15.2 | 12.5 | guide |  |
| 35 | Ash Covered Boots (18716) | 15.8 |  |  |  | 15.8 | 20.9 | 15.8 | 17.8 | 15.0 | 17.1 | 10.9 | top |  |
| 36 | Shadowy Mail Greaves (18694) | 19.4 |  |  |  | 19.4 | 19.6 | 19.2 | 20.9 | 15.3 | 12.5 | 11.8 | top |  |
| 41 | Phasewalkers (278301) | 16.0 |  |  |  | 16.0 | 19.8 | 15.4 | 14.8 | 11.8 | 15.2 | 14.8 | top |  |
| 52 | Spiritcaller Greaves (273939) | 17.9 |  |  | 0.4 | 18.3 | 19.0 | 17.7 | 17.6 | 14.7 | 12.5 | 12.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Defiler's Cloth Boots (20159) | 15.7 |  |  | 2.3 | 18.0 | 18.6 | 17.6 | 18.1 | 15.1 | 12.8 | 12.7 | set partner |  |
| 64 | Greaves of The Five Thunders (227015) | 15.7 |  |  | 1.5 | 17.1 | 17.8 | 16.5 | 16.2 | 13.8 | 12.1 | 11.9 | set partner |  |
| 71 | Necropile Boots (14631) | 13.4 |  |  | 2.9 | 16.3 | 17.1 | 15.9 | 16.6 | 14.2 | 12.3 | 12.2 | set partner |  |
| 91 | Dreadmist Sandals (16704) | 13.2 |  |  | 1.9 | 15.1 | 15.6 | 14.7 | 15.7 | 12.7 | 10.6 | 10.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Boots of Elements (16670) | 10.1 |  |  | 1.9 | 12.0 | 15.1 | 12.2 | 12.3 | 10.9 | 11.2 | 9.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Defias Enforcer's Prowlers (287021) | 13.3 |  |  |  | 13.3 | 13.8 | 13.2 | 14.2 | 10.9 | 8.8 | 8.7 | unvalued: set not in the sim |  |
| 128 | Wildheart Boots (16715) | 10.4 |  |  | 2.8 | 13.2 | 13.6 | 12.8 | 13.0 | 11.1 | 9.8 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Magister's Boots (16682) | 9.3 |  |  | 1.9 | 11.3 | 11.9 | 10.8 | 10.7 | 9.8 | 9.1 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Devout Sandals (16691) | 8.8 |  |  | 1.9 | 10.7 | 11.0 | 10.2 | 10.5 | 9.1 | 8.0 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Stormcloth Boots (10039) | 10.1 |  |  |  | 10.1 | 10.9 | 10.0 | 10.4 | 8.6 | 7.3 | 7.2 | unvalued: set not in the sim |  |

## finger (30 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 16.6 |  |  |  | 16.6 | 38.0 | 16.2 | 17.1 | 15.8 | 16.1 | 13.4 | top |  |
| 2 | Band of Fallen Ambition (280212) | 13.9 |  |  |  | 13.9 | 37.5 | 13.6 | 13.4 | 14.4 | 16.6 | 13.7 | top |  |
| 3 | Signet of Darkhallow (278981) | 15.3 |  |  |  | 15.3 | 31.9 | 14.4 | 14.2 | 12.7 | 14.8 | 14.0 | top |  |
| 4 | Band of the Bound Wyrm (278395) | 12.6 |  |  |  | 12.6 | 28.9 | 11.9 | 11.2 | 11.3 | 11.2 | 10.5 | top |  |
| 5 | Don Julio's Band (19325) | 15.6 |  |  |  | 15.6 | 28.4 | 14.2 | 14.3 | 13.3 | 13.3 | 12.8 | top |  |
| 6 | Cutthroat's Signet (272408) | 11.9 |  |  |  | 11.9 | 27.6 | 11.9 | 13.0 | 12.0 | 12.7 | 10.1 | top, guide |  |
| 7 | Warden's Signet of Ferocity (275981) | 14.9 |  |  |  | 14.9 | 27.6 | 14.4 | 14.6 | 13.1 | 12.1 | 11.6 | top |  |
| 8 | The Uncertain Circle (278945) | 17.6 |  |  |  | 17.6 | 27.2 | 19.1 | 20.9 | 17.8 | 18.7 | 15.7 | top | yes |
| 9 | Watcher's Signet of Ferocity (275976) | 14.1 |  |  |  | 14.1 | 26.6 | 13.6 | 13.7 | 12.3 | 11.4 | 10.9 | top |  |
| 10 | Ring of Last Light (278311) | 15.8 |  |  |  | 15.8 | 26.4 | 14.6 | 14.9 | 13.7 | 13.6 | 13.1 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 12.4 |  |  |  | 12.4 | 24.9 | 11.9 | 11.9 | 10.9 | 10.3 | 9.8 | top |  |
| 12 | Warden's Signet of Vigilance (275984) | 18.1 |  |  |  | 18.1 | 24.7 | 18.8 | 19.6 | 16.9 | 17.9 | 14.4 | top, guide | yes |
| 13 | Ring of Root and Star (278506) | 18.1 |  |  |  | 18.1 | 24.6 | 19.0 | 19.1 | 16.6 | 17.1 | 15.2 | top |  |
| 14 | Band of the Better Half (284716) | 17.9 |  |  |  | 17.9 | 24.4 | 19.1 | 18.1 | 16.4 | 16.4 | 16.4 | top, current |  |
| 15 | Initiate's Signet of Ferocity (275968) | 11.6 |  |  |  | 11.6 | 23.9 | 11.1 | 10.9 | 10.2 | 9.7 | 9.1 | top |  |
| 16 | Venomvessel Ring (280015) | 10.7 |  |  |  | 10.7 | 23.9 | 10.1 | 10.0 | 9.2 | 8.5 | 7.8 | top |  |
| 17 | Watcher's Signet of Vigilance (275980) | 17.1 |  |  |  | 17.1 | 23.6 | 17.8 | 18.4 | 16.0 | 17.3 | 13.8 | top, guide |  |
| 18 | Rune Band of Wizardry (22339) | 10.5 |  |  |  | 10.5 | 23.1 | 10.0 | 9.8 | 9.4 | 9.3 | 8.7 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 15.8 |  |  |  | 15.8 | 22.2 | 16.6 | 16.9 | 14.9 | 16.1 | 13.1 | top, guide |  |
| 20 | Blackstone Ring (17713) | 9.5 |  |  |  | 9.5 | 21.9 | 9.0 | 8.5 | 8.5 | 8.5 | 8.0 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 15.1 |  |  |  | 15.1 | 21.4 | 15.8 | 13.8 | 14.4 | 15.8 | 15.7 | top, current |  |
| 24 | Initiate's Signet of Vigilance (275971) | 13.7 |  |  |  | 13.7 | 19.8 | 14.4 | 14.3 | 12.9 | 14.4 | 11.8 | top |  |
| 26 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 16.6 | 13.3 | 14.6 | 12.8 | 12.4 | 10.9 | top |  |
| 27 | Nordrassil's Ward (279518) | 14.2 |  |  |  | 14.2 | 16.3 | 13.9 | 15.8 | 12.7 | 12.5 | 9.0 | top |  |
| 28 | Myrmidon's Signet (2246) | 12.8 |  |  |  | 12.8 | 15.0 | 12.9 | 15.1 | 11.6 | 10.0 | 8.8 | top, guide |  |
| 30 | Warden's Signet of Brilliance (275982) | 13.7 |  |  |  | 13.7 | 14.9 | 12.8 | 13.9 | 11.6 | 10.8 | 10.7 | top |  |
| 31 | Dragonslayer's Signet (18403) | 13.7 |  |  |  | 13.7 | 14.7 | 12.4 | 13.2 | 11.6 | 10.9 | 10.8 | top |  |
| 32 | Ring of Feral Hunger (279512) | 13.2 |  |  |  | 13.2 | 14.4 | 12.9 | 13.4 | 11.8 | 10.5 | 10.3 | top |  |
| 34 | Basaltus' Seal (278269) | 11.2 |  |  |  | 11.2 | 12.9 | 11.0 | 12.7 | 9.9 | 11.8 | 9.6 | top |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (67 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 5.4 | -0.5 |  |  | 4.9 | 19.4 | 4.3 | 3.1 | 4.5 | 5.3 | 4.7 | top |  |
| 2 | Smolderweb's Eye (13213) | 4.6 |  |  |  | 4.6 | 16.7 | 4.2 | 3.1 | 4.2 | 4.9 | 4.4 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 8.2 | 1.4 |  |  | 9.6 | 14.8 | 10.6 | 9.1 | 9.1 | 10.3 | 10.3 | top, current | yes |
| 4 | Rune of the Guard Captain (19120) | 4.5 |  |  |  | 4.5 | 13.2 | 4.2 | 3.5 | 4.2 | 4.8 | 4.3 | top |  |
| 5 | The Hanging Thread (278939) | 10.8 |  |  |  | 10.8 | 11.3 | 10.9 | 12.8 | 9.4 | 8.7 | 7.8 | top |  |
| 6 | Inverted Stopwatch (278975) | 5.2 |  |  |  | 5.2 | 12.4 | 6.2 | 4.7 | 2.6 | 5.3 | 5.2 | top |  |
| 7 | Eye of the Beast (13968) | 4.5 | 7.0 |  |  | 11.6 | 12.1 | 10.8 | 11.1 | 10.8 | 11.3 | 11.3 | top | yes |
| 8 | Frostwolf Insignia Rank 6 (17909) | 5.5 |  |  |  | 5.5 | 7.8 | 4.9 | 4.5 | 5.3 | 9.9 | 4.0 | top, guide: unmodelled use |  |
| 9 | Onyxia Blood Talisman (18406) | 4.5 |  |  |  | 4.5 | 7.2 | 4.0 | 4.3 | 5.7 | 9.8 | 3.2 | top |  |
| 10 | Blackhand's Breadth (13965) | 4.5 | 4.5 |  |  | 8.9 | 9.5 | 8.2 | 8.4 | 8.2 | 8.7 | 8.7 | top |  |
| 11 | Seed of Eternity (278208) | 6.8 |  |  |  | 6.8 | 9.1 | 6.6 | 8.2 | 7.0 | 8.6 | 4.2 | top |  |
| 12 | Heart of Wyrmthalak (22321) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.3 | 8.2 | 8.2 | 8.2 | top |  |
| 13 | Cannonball Runner (13382) | 2.2 |  |  |  | 2.2 | 8.3 | 2.0 | 1.6 | 2.1 | 2.4 | 2.1 | top, unvalued: unmodelled use |  |
| 14 | Darkmoon Card: Maelstrom (19289) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | top |  |
| 15 | Shen'dralar Relic (277559) | 6.3 |  |  |  | 6.3 | 6.2 | 6.2 | 7.8 | 5.2 | 4.2 | 3.8 | top |  |
| 16 | Defender's Grip Stabilizer (272440) | 2.1 |  |  |  | 2.1 | 5.1 | 1.9 | 2.9 | 3.6 | 7.3 | 1.9 | top, guide |  |
| 17 | Relentless Raider's Seal (272060) | 6.1 |  |  |  | 6.1 | 6.1 | 6.0 | 7.3 | 5.0 | 3.8 | 3.5 | top |  |
| 18 | Defiler's Talisman (20072) | 6.2 |  |  |  | 6.2 | 6.2 | 6.2 | 7.2 | 5.0 | 3.5 | 3.4 | top, unvalued: unmodelled use |  |
| 19 | Infernal Lasso (219345) | 1.4 | 5.3 |  |  | 6.7 | 7.0 | 6.7 | 6.7 | 6.7 | 6.7 | 6.7 | top |  |
| 20 | Chained Essence of Eranikus (10455) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top, current |  |
| 21 | Defiler's Talisman (21115) | 5.2 |  |  |  | 5.2 | 5.2 | 5.2 | 6.0 | 4.2 | 2.9 | 2.9 | top, unvalued: unmodelled use |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | top |  |
| 23 | Scalding Flamehoof (280074) | 4.7 |  |  |  | 4.7 | 6.0 | 4.7 | 5.2 | 4.5 | 4.3 | 3.8 | top |  |
| 24 | Darkspear Voodoo Seal (272061) | 5.0 |  |  |  | 5.0 | 5.2 | 5.0 | 6.0 | 4.1 | 2.9 | 2.8 | top |  |
| 25 | Bolt's Charged Eyeball (280032) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | top |  |
| 26 | Everlook Pathcarver (274759) | 0.4 | 5.2 |  |  | 5.7 | 5.7 | 5.7 | 5.5 | 5.7 | 5.5 | 5.6 | top |  |
| 27 | Guardian Talisman (1490) | 4.7 |  |  |  | 4.7 | 4.7 | 4.7 | 5.4 | 3.8 | 2.6 | 2.5 | top |  |
| 28 | Ultra-Flash Shadow Reflector (18639) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | 5.4 | 3.3 | 3.9 | 2.8 | unvalued: unmodelled use |  |
| 29 | Parachute-Priest Pager (274761) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | 5.4 | 3.3 | 3.9 | 2.8 | top |  |
| 30 | Sayaad Charm (284231) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | 5.4 | 3.3 | 3.9 | 2.8 | top |  |
| 31 | Demon's Blood (10779) | 3.5 |  |  |  | 3.5 | 4.5 | 3.5 | 4.9 | 3.6 | 5.2 | 2.6 | top |  |
| 33 | Mark of Tyranny (13966) | 2.7 |  |  |  | 2.7 | 3.9 | 2.5 | 2.2 | 2.6 | 5.0 | 2.0 | guide |  |
| 34 | Frostwolf Insignia Rank 3 (17906) | 2.7 |  |  |  | 2.7 | 3.9 | 2.5 | 2.2 | 2.6 | 5.0 | 2.0 | top, unvalued: unmodelled use |  |
| 35 | Frostwolf Insignia Rank 4 (17907) | 2.7 |  |  |  | 2.7 | 3.9 | 2.5 | 2.2 | 2.6 | 5.0 | 2.0 | unvalued: unmodelled use |  |
| 36 | Frostwolf Insignia Rank 5 (17908) | 2.7 |  |  |  | 2.7 | 3.9 | 2.5 | 2.2 | 2.6 | 5.0 | 2.0 | unvalued: unmodelled use |  |
| 37 | Arena Grand Master (19024) | 2.7 |  |  |  | 2.7 | 3.9 | 2.5 | 2.2 | 2.6 | 5.0 | 2.0 | top, unvalued: unmodelled use |  |
| 38 | Hand of Justice (11815) | 1.1 | 3.5 |  |  | 4.5 | 4.8 | 4.6 | 4.5 | 4.5 | 4.6 | 4.6 | top |  |
| 42 | Flamebreak Talisman (280071) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.2 | 4.0 | 4.0 | 4.0 | top |  |
| 43 | Mark of the Chosen (17774) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top |  |
| 45 | Darkmoon Card: Heroism (19287) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 55 | Vigilance Charm (18370) | 2.1 |  |  |  | 2.1 | 2.5 | 2.1 | 2.1 | 2.0 | 2.1 | 2.0 | guide |  |
| 70 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | 0.1 | 0.2 | 0.1 | 0.2 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 1 | Iceblade Hacker (13952) | 0.0 | 184.5 |  |  | 184.5 | 184.5 | 184.5 | 184.5 | 184.5 | 184.5 | 184.5 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 17.6 |  | 72.7 |  | 90.3 | 97.4 | 91.0 | 91.2 | 88.8 | 89.3 | 88.4 | top |  |
| 3 | Greenhammer (279261) | 12.6 |  | 64.7 |  | 77.3 | 91.5 | 77.0 | 77.9 | 76.5 | 76.2 | 74.5 | top, guide |  |
| 4 | Bandalar's Grasp (278209) | 24.8 |  | 48.3 |  | 73.0 | 91.0 | 72.8 | 71.5 | 72.0 | 72.7 | 71.6 | top |  |
| 5 | Secare'alas, Edge of Shattering Skies (278461) | 10.0 | 4.7 | 50.7 |  | 65.4 | 81.0 | 64.8 | 64.2 | 64.2 | 64.0 | 63.3 | top |  |
| 6 | Eskhandar's Right Claw (18203) | 0.0 | 9.3 | 68.8 | 1.5 | 79.7 | 79.7 | 79.7 | 79.7 | 79.7 | 79.7 | 79.7 | top |  |
| 7 | Amalgamation Splitter (280207) | 8.0 |  | 68.1 |  | 76.0 | 79.7 | 76.5 | 78.7 | 76.3 | 76.2 | 74.2 | top |  |
| 8 | Ironfoe (11684) | 0.0 | 25.7 | 52.6 |  | 78.2 | 78.2 | 78.2 | 78.2 | 78.2 | 78.2 | 78.2 | top, guide |  |
| 9 | Beastbreaker (278222) | 5.3 |  | 71.8 |  | 77.0 | 77.3 | 77.0 | 77.6 | 76.3 | 75.5 | 75.5 | top |  |
| 10 | Deepscar Knucklebreaker (278555) | 6.5 |  | 68.4 |  | 75.0 | 75.5 | 74.5 | 75.0 | 74.0 | 73.7 | 73.7 | top |  |
| 11 | Dreadmire Hatchet (278227) | 6.2 |  | 68.4 |  | 74.6 | 75.0 | 74.5 | 75.2 | 73.8 | 73.0 | 72.9 | top |  |
| 12 | Deathbringer (17068) | 0.0 | 7.3 | 66.5 |  | 73.8 | 73.8 | 73.8 | 73.8 | 73.8 | 73.8 | 73.8 | top |  |
| 13 | The Tangleclaw (278668) | 23.1 |  | 44.1 |  | 67.2 | 73.3 | 67.3 | 67.5 | 65.1 | 67.1 | 66.5 | top |  |
| 14 | Flurry Axe (871) | 0.0 | 30.7 | 37.1 |  | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | top |  |
| 15 | Mastersmith's Hammer (18048) | 21.2 |  | 29.1 |  | 50.3 | 65.6 | 50.0 | 49.4 | 49.0 | 48.8 | 47.9 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | 65.2 |  | 65.2 | 65.2 | 65.2 | 65.2 | 65.2 | 65.2 | 65.2 | top |  |
| 17 | Demon's Claw of the Channeler (15240, suffix 990630) | 14.3 |  | 47.1 |  | 61.5 | 64.2 | 61.6 | 61.9 | 60.5 | 59.8 | 59.5 | top |  |
| 17 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 14.7 |  | 47.1 |  | 61.7 | 64.5 | 61.6 | 61.4 | 61.0 | 60.7 | 60.4 | top |  |
| 18 | Matron's Call (278551) | 16.1 |  | 45.0 |  | 61.1 | 64.1 | 61.1 | 61.2 | 60.0 | 59.4 | 59.1 | top |  |
| 19 | Hammer of the Vesper (18683) | 7.9 |  | 53.9 |  | 61.8 | 62.0 | 61.7 | 62.7 | 60.5 | 59.0 | 59.0 | top |  |
| 20 | Edge of Obsession (278670) | 6.4 |  | 52.1 |  | 58.5 | 62.1 | 59.0 | 60.9 | 59.1 | 59.4 | 57.3 | top |  |
| 21 | Cinderedge Crescent (280029) | 8.8 |  | 52.5 |  | 61.2 | 61.6 | 60.8 | 61.7 | 59.8 | 58.8 | 58.8 | top |  |
| 25 | Masterwork Stormhammer (12794) | 0.0 | 12.2 | 47.9 |  | 60.1 | 60.1 | 60.1 | 60.1 | 60.1 | 60.1 | 60.1 | top, guide |  |
| 27 | Hand of Edward the Odd (2243) | 17.9 | 0.7 | 36.8 |  | 55.4 | 60.0 | 55.4 | 54.1 | 55.1 | 56.0 | 55.5 | guide |  |
| 75 | Serenity (12781) | 0.0 |  | 44.5 |  | 44.5 | 44.5 | 44.5 | 44.5 | 44.5 | 44.5 | 44.5 | unvalued: unmodelled chance on hit |  |
| 80 | Fist of Stone (17733) | 5.7 |  | 36.5 |  | 42.2 | 42.2 | 42.2 | 43.1 | 41.1 | 39.7 | 39.6 | unvalued: unmodelled chance on hit |  |
| 83 | Hurd Smasher (13198) | 0.0 |  | 42.0 |  | 42.0 | 42.0 | 42.0 | 42.0 | 42.0 | 42.0 | 42.0 | unvalued: unmodelled chance on hit |  |
| 88 | Demonfork (12621) | 0.0 |  | 41.5 |  | 41.5 | 41.5 | 41.5 | 41.5 | 41.5 | 41.5 | 41.5 | unvalued: unmodelled chance on hit |  |
| 98 | Fist of the Damned (10804) | 0.3 |  | 38.2 |  | 38.6 | 39.0 | 38.5 | 38.7 | 38.8 | 39.4 | 38.5 | unvalued: unmodelled chance on hit |  |
| 118 | Fist of Stone (17943) | 0.9 |  | 33.9 |  | 34.8 | 34.9 | 34.8 | 34.7 | 34.5 | 34.5 | 34.4 | unvalued: unmodelled chance on hit |  |
| 139 | Keris of Zul'Serak (12582) | 0.0 | 7.4 | 18.9 |  | 26.4 | 26.4 | 26.4 | 26.4 | 26.4 | 26.4 | 26.4 | guide |  |
| 145 | Julie's Dagger (6660) | 0.0 |  | 24.1 |  | 24.1 | 24.1 | 24.1 | 24.1 | 24.1 | 24.1 | 24.1 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 1.7 |  | 15.1 |  | 16.8 | 17.1 | 16.8 | 16.8 | 16.7 | 16.8 | 16.8 | unvalued: unmodelled use |  |

## offhand (57 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 78.1 |  |  |  | 78.1 | 91.8 | 76.0 | 67.3 | 57.1 | 54.6 | 53.4 | top, top shield, current | yes |
| 2 | Evergreen Shield (279262) | 72.5 |  |  |  | 72.5 | 73.8 | 70.4 | 64.4 | 52.0 | 48.5 | 47.9 | top, top shield, guide |  |
| 3 | Observer's Shield (18485) | 60.3 |  |  |  | 60.3 | 73.0 | 58.4 | 51.1 | 43.8 | 42.1 | 41.0 | top, top shield |  |
| 4 | Barrow Bastion (278992) | 69.9 |  |  |  | 69.9 | 72.9 | 68.3 | 62.1 | 51.0 | 51.0 | 45.0 | top, top shield |  |
| 5 | Bulwark of Lost Seasons (278216) | 70.5 |  |  |  | 70.5 | 72.8 | 69.0 | 62.6 | 50.8 | 49.4 | 45.3 | top, top shield |  |
| 6 | The Immovable Object (19321) | 61.9 |  |  |  | 61.9 | 62.4 | 60.8 | 54.9 | 43.4 | 41.9 | 41.8 | top, top shield |  |
| 7 | Sacred Protector (16998) | 59.9 |  |  |  | 59.9 | 60.4 | 58.5 | 53.0 | 42.7 | 39.3 | 38.8 | top, top shield |  |
| 8 | Blackskull Shield (1169) | 54.7 |  |  |  | 54.7 | 59.9 | 54.7 | 48.0 | 40.0 | 38.6 | 38.0 | top, top shield |  |
| 9 | Rattlecage Buckler (14528) | 58.4 |  |  |  | 58.4 | 59.1 | 57.0 | 51.1 | 41.8 | 39.6 | 38.7 | top, top shield |  |
| 10 | Draconian Deflector (12602) | 56.1 |  |  |  | 56.1 | 58.8 | 54.9 | 49.7 | 40.9 | 41.2 | 36.5 | top, top shield |  |
| 11 | Draconian Aegis of the Legion (22336) | 57.5 |  |  |  | 57.5 | 58.8 | 56.5 | 50.4 | 41.0 | 38.7 | 38.1 | top, top shield |  |
| 12 | Triumphant Shield of the Monkey (15687, suffix 614) | 55.0 |  |  |  | 55.0 | 58.2 | 54.4 | 50.3 | 40.3 | 38.4 | 36.3 | top |  |
| 13 | Skullflame Shield (1168) | 55.1 | 2.4 |  |  | 57.5 | 58.0 | 56.5 | 50.5 | 40.8 | 39.2 | 38.1 | top, top shield, guide |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1678) | 51.9 |  |  |  | 51.9 | 52.6 | 50.8 | 48.0 | 40.7 | 42.6 | 32.9 | top, top shield |  |
| 14 | Masterwork Shield of the Monkey (10271, suffix 613) | 54.8 |  |  |  | 54.8 | 57.7 | 54.1 | 50.0 | 40.0 | 38.0 | 36.0 | top |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1678) | 51.9 |  |  |  | 51.9 | 52.6 | 50.8 | 48.0 | 40.7 | 42.6 | 32.9 | top, top shield |  |
| 15 | Hyperion Shield of the Monkey (10367, suffix 613) | 54.8 |  |  |  | 54.8 | 57.7 | 54.1 | 50.0 | 40.0 | 38.0 | 36.0 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1678) | 51.9 |  |  |  | 51.9 | 52.6 | 50.8 | 48.0 | 40.7 | 42.6 | 32.9 | top, top shield |  |
| 16 | Exalted Shield of the Monkey (14982, suffix 613) | 54.8 |  |  |  | 54.8 | 57.7 | 54.1 | 50.0 | 40.0 | 38.0 | 36.0 | top |  |
| 17 | Dreadguard's Protector (18756) | 56.5 |  |  |  | 56.5 | 57.6 | 55.5 | 49.4 | 40.4 | 38.2 | 37.6 | top |  |
| 18 | Darrowshire Strongguard (14002) | 56.0 |  |  |  | 56.0 | 57.5 | 54.9 | 49.2 | 40.0 | 38.8 | 36.1 | top |  |
| 19 | Crest of Supremacy (10835) | 54.1 |  |  |  | 54.1 | 57.5 | 53.0 | 48.5 | 40.2 | 39.9 | 36.4 | top |  |
| 20 | Avalanchion's Stony Hide (18673) | 57.1 |  |  |  | 57.1 | 57.5 | 56.1 | 51.1 | 40.3 | 37.8 | 37.4 | top, top shield |  |
| 21 | Antique Bulwark (281637) | 55.1 |  |  |  | 55.1 | 57.3 | 54.0 | 49.5 | 40.2 | 39.2 | 35.3 | top |  |
| 22 | Burrow Barricade (274418) | 56.8 |  |  |  | 56.8 | 57.1 | 55.7 | 50.6 | 40.1 | 36.4 | 35.9 | top, top shield |  |
| 23 | Mercurial Guard of Blocking (10158, suffix 1678) | 51.2 |  |  |  | 51.2 | 52.0 | 50.0 | 47.4 | 40.2 | 42.1 | 32.5 | top, top shield |  |
| 24 | Raptorscale Bulwark (280014) | 55.5 |  |  |  | 55.5 | 57.0 | 54.3 | 47.2 | 39.8 | 39.4 | 37.0 | top |  |
| 25 | Wall of the Dead (1979) | 55.8 |  |  |  | 55.8 | 56.5 | 54.9 | 50.1 | 40.1 | 36.6 | 36.0 | top |  |
| 26 | Intricately Runed Shield (18696) | 55.8 |  |  |  | 55.8 | 56.5 | 54.8 | 48.8 | 39.0 | 38.5 | 38.4 | top, top shield |  |
| 27 | Argent Defender (13243) | 55.8 |  |  |  | 55.8 | 56.1 | 54.8 | 49.1 | 39.1 | 36.1 | 35.6 | top |  |
| 28 | Plague Defiled Buckler (276456) | 55.1 |  |  |  | 55.1 | 56.1 | 54.2 | 48.4 | 39.2 | 36.8 | 36.2 | top |  |
| 30 | Demon Guard of Blocking (10366, suffix 1675) | 49.9 |  |  |  | 49.9 | 50.6 | 48.8 | 45.4 | 38.2 | 39.4 | 31.9 | top |  |
| 31 | Bloodfur Bulwark (280063) | 55.5 |  |  |  | 55.5 | 55.8 | 54.3 | 50.5 | 40.8 | 40.9 | 36.0 | top |  |
| 32 | Rhombeard Protector (13205) | 54.2 |  |  |  | 54.2 | 55.4 | 52.8 | 45.9 | 38.6 | 37.4 | 36.8 | top |  |
| 49 | Barrier Shield (18499) | 52.0 |  |  |  | 52.0 | 52.4 | 50.9 | 45.9 | 37.7 | 39.8 | 35.0 | top |  |
| 92 | Skull of Burning Shadows (13524) | 6.5 |  |  |  | 6.5 | 18.5 | 6.0 | 5.8 | 5.8 | 6.8 | 5.7 | top held |  |
| 93 | Cloud Stone (17737) | 5.5 |  |  |  | 5.5 | 15.2 | 4.8 | 4.0 | 5.0 | 5.7 | 5.2 | top held |  |
| 94 | Scepter of Interminable Focus (22329) | 8.4 |  |  |  | 8.4 | 15.1 | 7.0 | 6.6 | 7.2 | 8.3 | 8.0 | top held |  |
| 95 | Despair's End (278405) | 12.3 |  |  |  | 12.3 | 12.9 | 11.8 | 12.6 | 10.6 | 8.8 | 8.8 | top held |  |
| 96 | Tome of the Darkspear Prophecy (272087) | 11.6 |  |  |  | 11.6 | 12.0 | 11.3 | 12.4 | 9.8 | 7.7 | 7.6 | top held |  |
| 97 | Tome of Knowledge (13385) | 9.3 |  |  |  | 9.3 | 11.8 | 9.3 | 10.5 | 9.1 | 8.8 | 7.5 | top held |  |
| 98 | Ancient Cornerstone Grimoire (17067) | 10.6 |  |  |  | 10.6 | 11.8 | 10.2 | 10.2 | 9.5 | 8.8 | 8.7 | top held, unvalued: unmodelled use |  |
| 99 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.3 |  |  |  | 8.3 | 11.2 | 8.6 | 10.7 | 8.1 | 7.5 | 5.8 | top held |  |
| 100 | Master's Rod of the Monkey (15942, suffix 614) | 8.3 |  |  |  | 8.3 | 11.2 | 8.6 | 10.7 | 8.1 | 7.5 | 5.8 | top held |  |
| 101 | Eternal Rod of the Monkey (15989, suffix 614) | 8.3 |  |  |  | 8.3 | 11.2 | 8.6 | 10.7 | 8.1 | 7.5 | 5.8 | top held |  |
| 101 | Eternal Rod of the Physician (15989, suffix 990401) | 8.3 |  |  |  | 8.3 | 8.6 | 8.1 | 8.8 | 7.0 | 5.5 | 5.5 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 7.5 |  |  |  | 7.5 | 10.1 | 7.8 | 9.7 | 7.4 | 6.8 | 5.3 | top held |  |
| 106 | Brightly Glowing Stone (18523) | 8.9 |  |  |  | 8.9 | 9.4 | 8.9 | 10.1 | 7.5 | 5.8 | 5.7 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272088) | 9.3 |  |  |  | 9.3 | 9.6 | 9.1 | 10.1 | 7.8 | 6.1 | 6.0 | top held |  |
| 108 | Faintly Glowing Orb (279912) | 8.6 |  |  |  | 8.6 | 9.1 | 8.6 | 9.7 | 7.2 | 5.7 | 5.6 | top held |  |
| 109 | Tome of the Lost (22253) | 8.7 |  |  |  | 8.7 | 9.6 | 8.4 | 8.8 | 7.7 | 6.9 | 6.8 | top held |  |
| 120 | Spellbound Tome (18695) | 6.8 |  |  |  | 6.8 | 7.9 | 6.2 | 6.7 | 5.2 | 6.0 | 6.0 | top held |  |
| 121 | Obsidian Bauble (18316) | 6.7 |  |  |  | 6.7 | 7.8 | 6.0 | 5.7 | 6.1 | 6.6 | 6.5 | top held |  |
| 122 | Book of the Dead (13353) | 7.2 |  |  |  | 7.2 | 7.4 | 6.7 | 6.8 | 6.1 | 5.3 | 5.2 | unvalued: unmodelled use |  |
| 130 | Furbolg Medicine Pouch (16768) | 5.2 |  |  |  | 5.2 | 5.2 | 5.2 | 6.0 | 4.2 | 2.9 | 2.9 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 1.0 |  |  |  | 1.0 | 1.3 | 1.1 | 1.0 | 1.0 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.5 |  |  |  | -2.5 | -6.3 | -3.2 | -4.8 | -4.0 | -5.0 | -2.8 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

