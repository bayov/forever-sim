# Shortlist: shaman_warden_balanced

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3f0f32f7a5e690bb3ccc`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 11.0% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 58.9% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 351.0 (below 440 Defense), miss+dodge+parry+block 55.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 17.0743, Crit 12.0965, Dodge 9.4138, Parry 8.2476, MeleeHaste 7.4202, Block 1.7653
- below 8% hit: Hit 25.5911, Expertise 10.6613, MeleeHaste 9.4680, Crit 9.0110, Parry 7.7429, Dodge 6.4948
- above 8% hit: Expertise 17.0743, Crit 12.0965, Dodge 9.4138, Parry 8.2476, MeleeHaste 7.4202, Block 1.7653
- below 440 Defense: Parry 16.3607, Dodge 15.9143, Expertise 12.6750, Crit 9.3883, MeleeHaste 5.8234, Block 5.4194
- above 440 Defense: Expertise 14.1679, Crit 9.4659, MeleeHaste 8.6181, Parry 7.8888, Dodge 7.1677, Agility 1.1244
- below uncrushable: Dodge 16.0975, Parry 16.0219, Expertise 15.2233, Crit 12.2486, MeleeHaste 7.3616, Block 5.1521
- above uncrushable: Expertise 15.3759, Dodge 11.1527, Parry 10.4262, Crit 10.1813, MeleeHaste 7.0365, SpellPenetration 1.5175

## head (37 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 87.6 |  |  |  | 87.6 | 114.2 | 87.6 | 77.0 | 77.1 | 77.0 | 73.2 | top, current |  |
| 2 | Starsong Circlet (278457) | 58.8 |  |  |  | 58.8 | 106.8 | 58.8 | 48.0 | 48.2 | 47.4 | 51.8 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 100.1 |  |  |  | 100.1 | 86.2 | 100.1 | 84.8 | 86.9 | 92.3 | 84.9 | top | yes |
| 4 | Spiritcaller Headdress (280963) | 70.9 |  |  | 1.5 | 72.4 | 98.7 | 72.4 | 58.8 | 59.6 | 56.1 | 62.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Helm of the Murkwatch (278417) | 64.5 |  |  |  | 64.5 | 94.4 | 64.5 | 52.2 | 54.5 | 48.3 | 53.7 | top |  |
| 6 | Mask of Festering Madness (278237) | 66.6 |  |  |  | 66.6 | 92.9 | 66.6 | 60.6 | 59.5 | 61.3 | 56.6 | top |  |
| 7 | Spiritcaller Crown (280957) | 87.0 |  |  | 5.8 | 92.7 | 87.5 | 92.7 | 76.7 | 80.6 | 75.4 | 79.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Mask of the Unforgiven (13404) | 39.6 |  |  |  | 39.6 | 86.0 | 39.6 | 34.4 | 32.7 | 37.6 | 32.5 | top |  |
| 9 | Outlaw's Collar (279253) | 84.9 |  |  |  | 84.9 | 75.9 | 84.9 | 70.1 | 71.8 | 74.5 | 69.9 | top |  |
| 10 | Howling Peak Helm (279515) | 84.3 |  |  |  | 84.3 | 78.5 | 84.3 | 73.5 | 73.7 | 73.1 | 70.6 | top |  |
| 11 | Roostkeeper's Visage (278273) | 81.2 |  |  |  | 81.2 | 73.5 | 81.2 | 70.7 | 69.5 | 75.3 | 68.0 | top |  |
| 12 | Helm of Narv (2245) | 79.1 |  |  |  | 79.1 | 74.9 | 79.1 | 66.0 | 68.3 | 63.9 | 64.9 | top, guide |  |
| 13 | Crown of the Hollow Queen (278615) | 50.7 |  |  |  | 50.7 | 78.1 | 50.7 | 41.8 | 42.3 | 42.2 | 45.1 | top |  |
| 14 | Helmet of Ten Storms (16947) | 78.0 |  |  |  | 78.0 | 74.1 | 78.0 | 64.5 | 64.7 | 61.9 | 65.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Black Dragonscale Helm (252605) | 77.6 |  |  |  | 77.6 | 70.2 | 77.6 | 68.7 | 67.5 | 71.5 | 66.8 | top |  |
| 16 | Face of The Five Thunders (227021) | 72.9 |  |  | 3.9 | 76.8 | 73.5 | 76.8 | 63.7 | 65.7 | 63.4 | 64.9 | top |  |
| 17 | Dinofrill Casque (280019) | 76.3 |  |  |  | 76.3 | 68.8 | 76.3 | 63.0 | 64.7 | 63.8 | 62.2 | top, guide |  |
| 18 | Coif of The Five Thunders (227002) | 71.1 |  |  | 3.9 | 75.0 | 72.4 | 75.0 | 62.2 | 62.6 | 62.7 | 65.3 | top |  |
| 19 | Mask of the Dreadmother (278936) | 75.0 |  |  |  | 75.0 | 71.0 | 75.0 | 69.5 | 66.1 | 72.9 | 62.6 | top |  |
| 20 | Beaststalker's Cap (16677) | 70.3 |  |  | 4.5 | 74.7 | 70.1 | 74.7 | 64.5 | 65.3 | 63.4 | 62.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Skyfury Helm (20134) | 73.1 |  |  |  | 73.1 | 67.6 | 73.1 | 58.6 | 60.9 | 59.3 | 59.9 | top |  |
| 22 | Phantomspeaker Mask (278450) | 73.0 |  |  |  | 73.0 | 68.7 | 73.0 | 58.4 | 60.5 | 57.4 | 60.7 | top |  |
| 23 | Backwood Helm (18421) | 72.9 |  |  |  | 72.9 | 65.2 | 72.9 | 62.1 | 62.4 | 63.7 | 60.5 | top, guide |  |
| 24 | Warbear Helm (252485) | 69.0 |  |  |  | 69.0 | 66.6 | 69.0 | 57.4 | 59.9 | 57.1 | 56.4 | top |  |
| 25 | Tattered Leather Hood (18698) | 45.7 |  |  |  | 45.7 | 68.8 | 45.7 | 36.9 | 38.7 | 36.1 | 36.8 | top |  |
| 26 | Savage Gladiator Helm (11729) | 62.6 |  |  | 4.7 | 67.3 | 64.2 | 67.3 | 56.3 | 58.5 | 54.1 | 55.3 | top, guide |  |
| 27 | Crown of The Five Thunders (227013) | 62.7 |  |  | 3.9 | 66.6 | 62.4 | 66.6 | 54.0 | 55.8 | 53.4 | 55.9 | set partner |  |
| 35 | Spiritcaller Helmet (280951) | 60.1 |  |  | 1.0 | 61.1 | 59.5 | 61.1 | 48.8 | 50.8 | 45.2 | 50.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Shadowcraft Cap (16707) | 56.4 |  |  | 4.5 | 60.9 | 57.1 | 60.9 | 53.3 | 53.9 | 54.0 | 51.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Coif of Elements (16667) | 53.5 |  |  | 4.8 | 58.3 | 57.8 | 58.3 | 49.0 | 50.4 | 46.2 | 49.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Mask (287019) | 52.4 |  |  |  | 52.4 | 45.8 | 52.4 | 40.5 | 44.0 | 41.3 | 44.4 | unvalued: set not in the sim |  |
| 81 | Dreadmist Mask (16698) | 38.0 |  |  | 4.8 | 42.8 | 43.2 | 42.8 | 35.9 | 36.8 | 35.8 | 37.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Wildheart Cowl (16720) | 35.2 |  |  | 7.1 | 42.3 | 42.2 | 42.3 | 36.0 | 36.8 | 35.1 | 37.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Crown (16686) | 35.1 |  |  | 4.8 | 39.8 | 40.4 | 39.8 | 34.0 | 34.6 | 34.2 | 35.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Crown (16693) | 33.5 |  |  | 4.8 | 38.2 | 38.4 | 38.2 | 31.9 | 32.7 | 31.8 | 33.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Twilight Cultist Cowl (20408) | 4.1 |  |  |  | 4.1 | 3.8 | 4.1 | 3.3 | 3.5 | 2.5 | 3.2 | unvalued: set not in the sim |  |
| 185 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 25.4 |  |  |  | 25.4 | 64.3 | 25.4 | 22.3 | 22.4 | 23.7 | 21.3 | top |  |
| 2 | Locket of Forbidden Love (279498) | 57.2 |  |  |  | 57.2 | 44.5 | 57.2 | 45.9 | 47.7 | 53.9 | 49.0 | top | yes |
| 3 | Onyxia Tooth Pendant (18404) | 28.5 |  |  |  | 28.5 | 49.8 | 28.5 | 23.5 | 23.8 | 27.2 | 23.8 | top |  |
| 4 | Skywarden Pendant (278298) | 27.5 |  |  |  | 27.5 | 49.5 | 27.5 | 24.6 | 24.2 | 27.6 | 23.4 | top |  |
| 5 | Gorget of Remorse (278475) | 41.4 |  |  |  | 41.4 | 47.9 | 41.4 | 32.3 | 35.4 | 35.3 | 35.5 | top |  |
| 6 | Horn of Ve'han (275736) | 14.9 |  |  |  | 14.9 | 47.3 | 14.9 | 14.4 | 12.6 | 16.1 | 12.4 | top |  |
| 7 | King's Covenant (278495) | 15.0 |  |  |  | 15.0 | 44.3 | 15.0 | 14.3 | 14.0 | 14.8 | 14.7 | top |  |
| 8 | Star of Mystaria (12103) | 10.8 |  |  |  | 10.8 | 44.1 | 10.8 | 8.3 | 8.7 | 8.5 | 9.1 | top |  |
| 9 | Great Bear's Mark (278323) | 44.0 |  |  |  | 44.0 | 37.3 | 44.0 | 37.3 | 37.6 | 41.7 | 37.8 | top, current |  |
| 10 | Oath of Elune (278538) | 36.4 |  |  |  | 36.4 | 32.9 | 36.4 | 40.0 | 30.2 | 41.9 | 33.4 | top |  |
| 11 | Nacreous Shell Necklace (22403) | 15.2 |  |  |  | 15.2 | 41.2 | 15.2 | 12.5 | 13.0 | 12.8 | 13.4 | top |  |
| 12 | Beads of Ogre Might (22150) | 12.6 |  |  |  | 12.6 | 38.7 | 12.6 | 10.5 | 11.1 | 10.5 | 11.1 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 13.2 |  |  |  | 13.2 | 38.7 | 13.2 | 9.4 | 10.5 | 9.2 | 10.4 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 37.7 |  |  |  | 37.7 | 35.1 | 37.7 | 34.9 | 34.4 | 37.4 | 32.2 | top, guide |  |
| 15 | Talisman of Evasion (13177) | 24.6 |  |  |  | 24.6 | 19.5 | 24.6 | 34.1 | 21.5 | 37.6 | 24.8 | top, guide |  |
| 16 | Shockseed Amulet (278546) | 36.0 |  |  |  | 36.0 | 34.3 | 36.0 | 28.5 | 28.6 | 32.0 | 31.6 | top |  |
| 17 | Pendant of Celerity (22340) | 11.9 |  |  |  | 11.9 | 35.9 | 11.9 | 12.0 | 11.2 | 13.3 | 10.5 | top |  |
| 18 | Sentimental Locket (276740) | 6.6 |  |  |  | 6.6 | 33.2 | 6.6 | 8.0 | 6.2 | 7.1 | 6.3 | top |  |
| 19 | Eskhandar's Collar (18205) | 29.3 |  |  | 3.8 | 33.2 | 30.5 | 33.2 | 26.9 | 28.0 | 29.7 | 28.6 | top |  |
| 20 | Evil Eye Pendant (18381) | 24.5 |  |  |  | 24.5 | 21.0 | 24.5 | 28.0 | 23.1 | 32.6 | 21.9 | top, guide |  |
| 21 | Whisperchain Amulet (278453) | 32.1 |  |  |  | 32.1 | 30.0 | 32.1 | 27.3 | 26.3 | 28.9 | 27.5 | top |  |
| 22 | Riptide Pendant (278933) | 30.8 |  |  |  | 30.8 | 28.4 | 30.8 | 24.9 | 26.0 | 28.0 | 25.6 | top |  |
| 23 | Verek's Collar (11755) | 22.4 |  |  |  | 22.4 | 19.2 | 22.4 | 28.2 | 18.5 | 29.5 | 22.0 | top, guide |  |
| 24 | Artifact Seeker's Pendant (277202) | 28.2 |  |  |  | 28.2 | 27.2 | 28.2 | 24.1 | 24.8 | 25.1 | 23.4 | top |  |
| 25 | Prismatic Pendant of Eluding (12048, suffix 1772) | 20.1 |  |  |  | 20.1 | 15.8 | 20.1 | 26.7 | 17.3 | 28.0 | 20.6 | top |  |
| 25 | Prismatic Pendant of the Monkey (12048, suffix 612) | 23.2 |  |  |  | 23.2 | 21.4 | 23.2 | 20.4 | 20.5 | 21.6 | 19.4 | top |  |
| 26 | Scout's Medallion (19534) | 27.9 |  |  |  | 27.9 | 25.5 | 27.9 | 25.2 | 25.0 | 26.9 | 23.6 | top |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 18.9 |  |  |  | 18.9 | 14.7 | 18.9 | 25.5 | 16.2 | 26.7 | 19.5 | top |  |
| 28 | Lady Maye's Pendant (14558) | 24.7 |  |  |  | 24.7 | 25.4 | 24.7 | 20.5 | 21.1 | 21.2 | 22.0 | top |  |
| 29 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 17.7 |  |  |  | 17.7 | 13.7 | 17.7 | 24.3 | 15.0 | 25.4 | 18.5 | top |  |
| 30 | Swamp Pendant of Eluding (12045, suffix 1767) | 17.7 |  |  |  | 17.7 | 13.7 | 17.7 | 24.3 | 15.0 | 25.4 | 18.5 | top |  |
| 31 | Seed of Unreason (278271) | 25.1 |  |  |  | 25.1 | 22.9 | 25.1 | 21.6 | 21.6 | 25.1 | 22.9 | top |  |
| 33 | Woven Ivy Necklace (19159) | 23.8 |  |  |  | 23.8 | 22.6 | 23.8 | 20.9 | 21.2 | 22.1 | 20.0 | top |  |
| 90 | Lei of Lilies (1315) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | 7.3 | 8.0 | 7.2 | 8.1 | unvalued: unmodelled use |  |

## shoulder (43 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 67.5 |  |  |  | 67.5 | 91.0 | 67.5 | 58.1 | 58.7 | 56.6 | 56.0 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 50.8 |  |  |  | 50.8 | 88.5 | 50.8 | 42.2 | 43.4 | 38.8 | 43.0 | top |  |
| 3 | Spiritcaller Spaulders (280956) | 79.0 |  |  | 5.8 | 84.8 | 77.3 | 84.8 | 69.5 | 73.3 | 69.0 | 72.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 4 | Auroral Epaulets (278607) | 26.4 |  |  |  | 26.4 | 80.5 | 26.4 | 23.5 | 23.5 | 22.3 | 23.7 | top |  |
| 5 | Darkspear Epaulets (272106) | 76.8 |  |  |  | 76.8 | 67.7 | 76.8 | 66.9 | 66.8 | 69.0 | 63.6 | top, guide |  |
| 6 | Deepburn Mantle (278946) | 40.1 |  |  |  | 40.1 | 75.9 | 40.1 | 32.9 | 33.9 | 34.7 | 34.4 | top |  |
| 7 | Defiler's Chain Pauldrons (20158) | 71.2 |  |  | 4.3 | 75.5 | 70.9 | 75.5 | 65.5 | 66.1 | 64.4 | 63.5 | top, current |  |
| 8 | Pauldrons of The Five Thunders (227003) | 44.5 |  |  | 3.9 | 48.4 | 73.3 | 48.4 | 40.6 | 41.9 | 37.3 | 41.2 | top |  |
| 9 | Skyhowl Spaulder (278959) | 45.4 |  |  |  | 45.4 | 72.3 | 45.4 | 39.0 | 37.7 | 36.9 | 40.9 | top |  |
| 10 | Dreamless Sky Epaulets (278441) | 35.6 |  |  |  | 35.6 | 72.1 | 35.6 | 30.0 | 30.7 | 29.6 | 31.3 | top |  |
| 11 | Skullforged Pauldrons (278925) | 70.2 |  |  |  | 70.2 | 65.2 | 70.2 | 61.6 | 61.5 | 60.5 | 58.8 | top |  |
| 12 | Spaulders of Lost Paths (278421) | 47.8 |  |  |  | 47.8 | 69.6 | 47.8 | 41.4 | 41.8 | 41.9 | 39.5 | top |  |
| 13 | Defiler's Mail Pauldrons (20203) | 64.9 |  |  | 4.3 | 69.2 | 66.6 | 69.2 | 58.8 | 60.1 | 56.8 | 58.0 | top |  |
| 14 | Twin Fang Mantle (278660) | 58.2 |  |  |  | 58.2 | 68.9 | 58.2 | 50.8 | 51.5 | 51.2 | 48.9 | top |  |
| 15 | Spiritcaller Mantle (280962) | 67.2 |  |  | 1.5 | 68.7 | 64.6 | 68.7 | 55.5 | 57.6 | 54.9 | 57.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Shoulders (277117) | 38.4 |  |  | 4.7 | 43.1 | 67.8 | 43.1 | 35.1 | 37.2 | 31.8 | 35.1 | top |  |
| 17 | Defiler's Leather Shoulders (20194) | 62.5 |  |  | 4.3 | 66.8 | 63.1 | 66.8 | 58.6 | 59.4 | 57.5 | 56.6 | top |  |
| 18 | Darkspear Pauldrons (272105) | 66.0 |  |  |  | 66.0 | 57.8 | 66.0 | 58.2 | 57.7 | 62.4 | 55.4 | top |  |
| 19 | Spaulders of The Five Thunders (227019) | 61.2 |  |  | 3.9 | 65.1 | 58.1 | 65.1 | 53.0 | 56.0 | 52.4 | 55.7 | top |  |
| 20 | Defiler's Lizardhide Shoulders (20175) | 61.5 |  |  | 2.6 | 64.1 | 61.6 | 64.1 | 55.1 | 56.2 | 53.7 | 54.5 | top |  |
| 21 | Mantle of the Greatstag (278212) | 63.1 |  |  |  | 63.1 | 59.2 | 63.1 | 59.5 | 55.3 | 63.0 | 52.6 | top |  |
| 22 | Truestrike Shoulders (12927) | 24.2 |  |  |  | 24.2 | 62.3 | 24.2 | 19.5 | 20.7 | 17.8 | 20.0 | top |  |
| 23 | Spiritcaller Spaulders (273934) | 55.8 |  |  | 5.8 | 61.6 | 61.2 | 61.6 | 51.4 | 53.6 | 48.4 | 51.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 24 | Spiritcaller Mantle (276540) | 58.8 |  |  | 1.5 | 60.4 | 56.3 | 60.4 | 48.6 | 50.4 | 48.4 | 50.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 26 | Beaststalker's Mantle (16679) | 51.4 |  |  | 4.5 | 55.9 | 52.7 | 55.9 | 47.2 | 48.4 | 45.2 | 46.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Bone Golem Shoulders (18686) | 55.9 |  |  |  | 55.9 | 51.6 | 55.9 | 49.2 | 49.1 | 48.4 | 46.7 | top, guide |  |
| 28 | Stratholme Militia Shoulderguard (18742) | 55.8 |  |  |  | 55.8 | 51.0 | 55.8 | 49.7 | 49.4 | 49.1 | 46.5 | top |  |
| 29 | Gravesilk Mantle (278942) | 55.2 |  |  |  | 55.2 | 53.9 | 55.2 | 43.8 | 46.0 | 40.1 | 45.2 | top |  |
| 30 | Mantle of Malignant Ascension (279482) | 54.9 |  |  |  | 54.9 | 52.3 | 54.9 | 45.4 | 46.5 | 46.9 | 47.4 | top |  |
| 32 | Spiritcaller Epaulets (280944) | 52.6 |  |  | 1.0 | 53.7 | 52.3 | 53.7 | 43.1 | 45.0 | 39.7 | 44.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Darkspear Shoulderguards (272958) | 53.6 |  |  |  | 53.6 | 53.0 | 53.6 | 44.3 | 45.6 | 41.3 | 45.4 | top |  |
| 35 | Demondash Spaulders (18320) | 52.3 |  |  |  | 52.3 | 49.0 | 52.3 | 45.0 | 45.9 | 43.4 | 42.7 | top |  |
| 39 | Pauldrons of Elements (16669) | 44.7 |  |  | 4.8 | 49.5 | 49.1 | 49.5 | 40.4 | 41.4 | 38.0 | 41.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Shadowcraft Spaulders (16708) | 43.6 |  |  | 4.5 | 48.0 | 48.9 | 48.0 | 44.0 | 43.5 | 45.1 | 41.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Spiritcaller Epaulets (273938) | 45.6 |  |  | 1.0 | 46.7 | 45.5 | 46.7 | 37.5 | 39.1 | 34.5 | 38.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Mantle of The Five Thunders (227011) | 40.9 |  |  | 3.9 | 44.8 | 43.6 | 44.8 | 36.7 | 38.1 | 33.4 | 37.4 | set partner |  |
| 59 | Stormshroud Shoulders (15058) | 41.9 |  |  | 1.6 | 43.5 | 36.8 | 43.5 | 42.3 | 34.9 | 43.5 | 38.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 79 | Wildheart Spaulders (16718) | 29.9 |  |  | 7.1 | 37.0 | 36.8 | 37.0 | 31.5 | 32.2 | 30.5 | 32.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Mantle (16701) | 30.9 |  |  | 4.8 | 35.7 | 35.9 | 35.7 | 29.8 | 30.9 | 29.4 | 31.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defias Enforcer's Shoulderpads (276741) | 33.2 |  |  |  | 33.2 | 31.6 | 33.2 | 26.5 | 28.0 | 26.4 | 27.7 | unvalued: set not in the sim |  |
| 107 | Magister's Mantle (16689) | 25.1 |  |  | 4.8 | 29.9 | 30.2 | 29.9 | 25.9 | 26.2 | 25.9 | 27.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Mantle (16695) | 21.0 |  |  | 4.8 | 25.7 | 25.8 | 25.7 | 22.3 | 22.4 | 22.3 | 23.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 3.8 |  |  |  | 3.8 | 3.5 | 3.8 | 3.1 | 3.2 | 2.3 | 2.9 | unvalued: set not in the sim |  |

## back (29 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 34.8 |  |  |  | 34.8 | 64.9 | 34.8 | 31.4 | 31.1 | 32.9 | 29.3 | top |  |
| 2 | Cloak of the Unerring (278412) | 32.1 |  |  |  | 32.1 | 56.9 | 32.1 | 27.7 | 28.6 | 28.1 | 26.6 | top |  |
| 3 | Regent's Veil (278550) | 32.0 |  |  |  | 32.0 | 56.8 | 32.0 | 27.1 | 26.9 | 27.7 | 25.9 | top |  |
| 4 | Astral Veil (278539) | 27.0 |  |  |  | 27.0 | 55.8 | 27.0 | 22.7 | 23.4 | 22.4 | 23.7 | top |  |
| 5 | Eskhandar's Pelt (18204) | 29.2 |  |  | 3.8 | 33.0 | 55.5 | 33.0 | 26.7 | 27.8 | 28.9 | 28.2 | top |  |
| 6 | Decayer's Drape (278270) | 25.3 |  |  |  | 25.3 | 52.8 | 25.3 | 20.7 | 19.8 | 21.3 | 23.4 | top |  |
| 7 | Cloak of the Verdant Conclave (278446) | 52.7 |  |  |  | 52.7 | 41.4 | 52.7 | 45.3 | 45.0 | 51.4 | 45.9 | top, current | yes |
| 8 | Stalwart Cloak (272415) | 22.4 |  |  |  | 22.4 | 47.3 | 22.4 | 16.8 | 18.3 | 14.9 | 17.5 | top |  |
| 9 | Shifting Cloak (18511) | 40.8 |  |  |  | 40.8 | 34.9 | 40.8 | 44.6 | 35.4 | 46.2 | 37.7 | top, guide |  |
| 10 | Howler's Furs (272414) | 17.6 |  |  |  | 17.6 | 43.5 | 17.6 | 14.5 | 15.4 | 14.0 | 15.2 | top |  |
| 11 | Arcanoweave Cloak (272411) | 14.2 |  |  |  | 14.2 | 40.3 | 14.2 | 12.9 | 12.8 | 12.8 | 13.2 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 39.7 |  |  |  | 39.7 | 38.3 | 39.7 | 34.8 | 35.2 | 36.1 | 33.8 | top |  |
| 13 | Drape of the Black Thorn (278215) | 36.0 |  |  |  | 36.0 | 33.2 | 36.0 | 28.5 | 29.9 | 30.6 | 30.3 | top |  |
| 14 | Phantom Commander Cloak (278259) | 33.1 |  |  |  | 33.1 | 29.4 | 33.1 | 32.6 | 31.0 | 34.9 | 29.0 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 33.4 |  |  |  | 33.4 | 31.8 | 33.4 | 28.1 | 29.0 | 27.8 | 27.3 | top, guide |  |
| 16 | Sapphiron Drape (17078) | 33.1 |  |  |  | 33.1 | 31.6 | 33.1 | 27.2 | 27.4 | 28.1 | 28.5 | top |  |
| 17 | Cloak of Wild Majesty (280205) | 31.9 |  |  |  | 31.9 | 32.5 | 31.9 | 25.6 | 29.2 | 26.6 | 27.9 | top |  |
| 18 | Cloak of the Tidemistress (276737) | 19.5 |  |  |  | 19.5 | 31.7 | 19.5 | 14.5 | 15.9 | 13.1 | 15.2 | top |  |
| 19 | Fel Cape (279269) | 31.5 |  |  |  | 31.5 | 28.1 | 31.5 | 23.6 | 25.2 | 25.5 | 25.4 | top |  |
| 20 | Pale Moon Cloak (18734) | 22.9 |  |  |  | 22.9 | 31.5 | 22.9 | 20.5 | 19.6 | 18.8 | 19.2 | top |  |
| 21 | Shadow Prowler's Cloak (22269) | 31.0 |  |  |  | 31.0 | 28.2 | 31.0 | 28.0 | 27.8 | 29.4 | 26.1 | top |  |
| 22 | Predator's Shroud (287044) | 30.2 |  |  |  | 30.2 | 28.7 | 30.2 | 25.6 | 26.3 | 26.1 | 25.2 | top |  |
| 23 | Chromatic Cloak (18509) | 29.4 |  |  |  | 29.4 | 26.9 | 29.4 | 25.2 | 23.8 | 26.0 | 24.8 | top |  |
| 25 | The Emperor's New Cape (11930) | 28.5 |  |  |  | 28.5 | 26.9 | 28.5 | 23.4 | 24.3 | 23.6 | 23.2 | top, guide |  |
| 26 | Deathguard's Cloak (20068) | 28.2 |  |  |  | 28.2 | 27.8 | 28.2 | 24.3 | 25.0 | 24.3 | 24.4 | top |  |
| 27 | Cloak of Earth and Sky (279270) | 26.5 |  |  |  | 26.5 | 26.5 | 26.5 | 20.7 | 21.9 | 20.0 | 22.0 | top |  |
| 28 | Cape of the Black Baron (13340) | 25.4 |  |  |  | 25.4 | 23.2 | 25.4 | 24.9 | 23.9 | 26.3 | 22.6 | top |  |
| 29 | Blisterbane Wrap (12552) | 25.4 |  |  |  | 25.4 | 23.3 | 25.4 | 25.2 | 23.2 | 25.9 | 22.1 | top |  |
| 31 | Redoubt Cloak (18495) | 24.8 |  |  |  | 24.8 | 23.3 | 24.8 | 23.3 | 20.9 | 25.1 | 20.4 | top, guide |  |

## chest (38 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 77.4 |  |  |  | 77.4 | 114.5 | 77.4 | 70.3 | 69.7 | 75.3 | 67.0 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 110.0 |  |  |  | 110.0 | 99.0 | 110.0 | 93.4 | 94.2 | 95.7 | 91.4 | top, current | yes |
| 3 | Ritualforged Breastplate (280210) | 79.8 |  |  |  | 79.8 | 105.0 | 79.8 | 66.4 | 69.1 | 61.4 | 66.4 | top |  |
| 4 | Wildfang Chainmail (278544) | 83.4 |  |  |  | 83.4 | 103.3 | 83.4 | 72.1 | 72.5 | 70.0 | 69.4 | top |  |
| 5 | Blightbark Hauberk (278251) | 62.8 |  |  |  | 62.8 | 102.7 | 62.8 | 51.6 | 53.5 | 46.9 | 52.5 | top |  |
| 6 | Tunic of the Restless (278449) | 74.2 |  |  |  | 74.2 | 102.1 | 74.2 | 67.8 | 65.7 | 67.6 | 62.4 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 79.2 |  |  |  | 79.2 | 97.3 | 79.2 | 68.2 | 69.0 | 72.5 | 66.1 | top |  |
| 8 | Spiritcaller Armor (280955) | 91.3 |  |  | 5.8 | 97.1 | 93.2 | 97.1 | 80.6 | 83.4 | 79.0 | 81.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Breastplate of Bloodthirst (12757) | 75.7 |  |  |  | 75.7 | 96.4 | 75.7 | 67.6 | 67.8 | 68.9 | 63.3 | top |  |
| 10 | Onyxia Scale Breastplate (15141) | 96.1 |  |  |  | 96.1 | 88.5 | 96.1 | 81.0 | 82.4 | 79.5 | 79.1 | top |  |
| 11 | Furbolg Rib Protector (280084) | 61.1 |  |  |  | 61.1 | 94.5 | 61.1 | 52.7 | 53.4 | 50.7 | 49.8 | top, guide |  |
| 12 | Savage Gladiator Chain (11726) | 85.3 |  |  | 4.7 | 90.0 | 81.8 | 90.0 | 75.9 | 77.6 | 77.3 | 74.6 | top, guide |  |
| 13 | Robe of Withered Boughs (278236) | 37.1 |  |  |  | 37.1 | 89.1 | 37.1 | 31.6 | 32.3 | 30.8 | 32.7 | top |  |
| 14 | Spiritcaller Embrace (280961) | 85.2 |  |  | 1.5 | 86.8 | 82.2 | 86.8 | 70.2 | 72.8 | 68.2 | 72.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Dawn Armor (252483) | 68.3 |  |  |  | 68.3 | 84.0 | 68.3 | 63.6 | 61.4 | 68.8 | 58.3 | top |  |
| 16 | Chain of The Five Thunders (227024) | 79.5 |  |  | 3.9 | 83.4 | 79.9 | 83.4 | 69.3 | 71.6 | 68.1 | 70.3 | top |  |
| 17 | Breastplate of the Drowned Moon (278931) | 82.6 |  |  |  | 82.6 | 77.0 | 82.6 | 67.8 | 69.4 | 67.4 | 69.7 | top |  |
| 18 | Chain of the Dark Elder (278314) | 82.4 |  |  |  | 82.4 | 79.5 | 82.4 | 75.3 | 74.9 | 73.7 | 70.7 | top |  |
| 19 | Ogre Forged Hauberk (18530) | 81.2 |  |  |  | 81.2 | 73.4 | 81.2 | 69.6 | 70.2 | 70.6 | 67.3 | top, guide |  |
| 20 | Beaststalker's Tunic (16674) | 76.3 |  |  | 4.5 | 80.7 | 75.9 | 80.7 | 70.6 | 71.2 | 69.0 | 67.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreambound Husk (278429) | 78.9 |  |  |  | 78.9 | 75.2 | 78.9 | 75.5 | 70.7 | 79.3 | 66.4 | top |  |
| 22 | Shadowcraft Tunic (16721) | 55.8 |  |  | 4.5 | 60.2 | 75.5 | 60.2 | 54.4 | 53.9 | 55.3 | 51.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Scales of the Devourer (282027) | 73.4 |  |  |  | 73.4 | 70.5 | 73.4 | 63.3 | 64.8 | 60.6 | 60.9 | top |  |
| 26 | Spiritcaller Breastplate (280950) | 71.0 |  |  | 1.0 | 72.0 | 70.1 | 72.0 | 57.7 | 60.3 | 52.9 | 59.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Tunic of The Five Thunders (227016) | 67.5 |  |  | 3.9 | 71.3 | 66.8 | 71.3 | 57.8 | 59.8 | 56.3 | 59.5 | top |  |
| 28 | Vest of The Five Thunders (227004) | 66.6 |  |  | 3.9 | 70.4 | 70.9 | 70.4 | 58.2 | 58.2 | 55.4 | 61.4 | top |  |
| 29 | Breastplate of the Chosen (13090) | 69.6 |  |  |  | 69.6 | 66.2 | 69.6 | 59.8 | 60.7 | 57.5 | 57.6 | top |  |
| 31 | Bloodmail Hauberk (14611) | 61.5 |  |  | 5.7 | 67.2 | 63.0 | 67.2 | 63.6 | 56.8 | 59.8 | 59.1 | top |  |
| 33 | Vest of Elements (16666) | 60.7 |  |  | 4.8 | 65.4 | 65.3 | 65.4 | 54.9 | 55.8 | 51.4 | 56.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Timbermaw Tunic (252484) | 62.4 |  |  |  | 62.4 | 57.1 | 62.4 | 57.0 | 56.5 | 60.5 | 53.1 | top |  |
| 55 | Defias Enforcer's Chest (287020) | 54.6 |  |  |  | 54.6 | 50.9 | 54.6 | 49.4 | 49.3 | 50.4 | 45.8 | unvalued: set not in the sim |  |
| 77 | Stormshroud Armor (15056) | 44.3 |  |  | 1.6 | 46.0 | 36.0 | 46.0 | 45.0 | 36.8 | 48.8 | 41.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 90 | Dreadmist Robe (16700) | 41.1 |  |  | 4.8 | 45.9 | 46.6 | 45.9 | 36.7 | 37.4 | 36.9 | 40.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Wildheart Vest (16706) | 37.1 |  |  | 7.1 | 44.1 | 43.5 | 44.1 | 36.7 | 37.8 | 35.1 | 38.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Robes (16688) | 34.8 |  |  | 4.8 | 39.5 | 39.9 | 39.5 | 33.9 | 34.3 | 33.8 | 35.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Robe (16690) | 34.6 |  |  | 4.8 | 39.4 | 39.5 | 39.4 | 32.8 | 33.7 | 32.5 | 34.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Dragonscale Breastplate (8367) | 37.6 |  |  |  | 37.6 | 35.6 | 37.6 | 32.0 | 29.8 | 26.2 | 29.7 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 5.1 |  |  |  | 5.1 | 4.7 | 5.1 | 4.1 | 4.3 | 3.1 | 3.9 | unvalued: set not in the sim |  |

## wrist (35 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 54.0 |  |  |  | 54.0 | 75.6 | 54.0 | 47.4 | 47.4 | 47.4 | 45.2 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 38.8 |  |  |  | 38.8 | 73.7 | 38.8 | 35.0 | 34.7 | 36.0 | 32.5 | top |  |
| 3 | Stillwind's Bindings (278502) | 35.3 |  |  |  | 35.3 | 57.9 | 35.3 | 31.0 | 31.1 | 31.5 | 29.3 | top |  |
| 4 | Astral Bindings (278300) | 50.0 |  |  |  | 50.0 | 43.1 | 50.0 | 42.5 | 42.4 | 45.8 | 42.2 | top |  |
| 5 | Slashclaw Bracers (13211) | 25.7 |  |  |  | 25.7 | 49.3 | 25.7 | 21.7 | 22.1 | 20.5 | 20.8 | top, guide |  |
| 6 | Dreamsap Wristguards (278542) | 23.6 |  |  |  | 23.6 | 49.2 | 23.6 | 19.6 | 20.1 | 18.9 | 20.4 | top |  |
| 7 | Blackmist Armguards (12966) | 23.1 |  |  |  | 23.1 | 48.9 | 23.1 | 19.5 | 19.4 | 17.6 | 18.9 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 23.4 |  |  |  | 23.4 | 48.1 | 23.4 | 17.6 | 19.1 | 15.4 | 18.2 | top |  |
| 9 | Vambraces of Echoing Stone (279494) | 47.6 |  |  |  | 47.6 | 44.4 | 47.6 | 39.2 | 40.2 | 39.8 | 40.5 | top |  |
| 10 | Moonwake Bands (278210) | 19.8 |  |  |  | 19.8 | 45.6 | 19.8 | 16.1 | 16.8 | 15.5 | 16.8 | top |  |
| 11 | Bracers of Unending Watch (278978) | 43.4 |  |  |  | 43.4 | 43.4 | 43.4 | 34.7 | 39.6 | 34.1 | 36.9 | top |  |
| 12 | Snowdrift Bindings (278321) | 43.1 |  |  |  | 43.1 | 41.0 | 43.1 | 34.6 | 35.9 | 34.2 | 36.1 | top |  |
| 13 | Bracers of Natural Order (278458) | 42.7 |  |  |  | 42.7 | 42.8 | 42.7 | 35.7 | 37.1 | 33.8 | 35.7 | top |  |
| 14 | Bracers of Elsewhere (278943) | 41.5 |  |  |  | 41.5 | 42.8 | 41.5 | 33.8 | 33.4 | 32.7 | 36.6 | top |  |
| 15 | Sky-Shorn Bracers (278473) | 42.8 |  |  |  | 42.8 | 39.6 | 42.8 | 38.1 | 37.8 | 37.9 | 36.1 | top |  |
| 16 | Forest Stalker's Bracers (19587) | 41.9 |  |  |  | 41.9 | 38.9 | 41.9 | 38.5 | 38.1 | 39.9 | 35.4 | top |  |
| 17 | Black Court Bindings (279047) | 15.8 |  |  |  | 15.8 | 41.6 | 15.8 | 11.6 | 12.8 | 11.1 | 12.6 | top |  |
| 18 | Beaststalker's Bindings (16681) | 35.6 |  |  | 4.5 | 40.1 | 36.9 | 40.1 | 36.0 | 36.0 | 35.9 | 33.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Tranquil Wristguards (279256) | 39.3 |  |  |  | 39.3 | 39.2 | 39.3 | 32.1 | 33.8 | 30.3 | 32.3 | top, guide |  |
| 20 | Bands of The Five Thunders (227017) | 34.2 |  |  | 3.9 | 38.1 | 38.1 | 38.1 | 32.3 | 33.5 | 30.6 | 32.5 | top |  |
| 21 | Bands of the Abyss (278435) | 37.9 |  |  |  | 37.9 | 35.0 | 37.9 | 34.5 | 34.2 | 35.5 | 32.4 | top |  |
| 22 | Bindings of The Five Thunders (227001) | 32.4 |  |  | 3.9 | 36.3 | 36.8 | 36.3 | 30.2 | 30.1 | 29.1 | 32.1 | top |  |
| 23 | Forest Stalker's Bracers (19589) | 36.7 |  |  |  | 36.7 | 34.0 | 36.7 | 33.8 | 33.4 | 35.1 | 31.1 | top |  |
| 24 | Stormroot Bindings (278213) | 35.5 |  |  |  | 35.5 | 35.3 | 35.5 | 29.5 | 30.5 | 27.8 | 30.2 | top |  |
| 25 | Bindings of Elements (16671) | 23.3 |  |  | 4.8 | 28.0 | 35.2 | 28.0 | 23.5 | 24.2 | 21.9 | 24.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Rubicund Armguards (11679) | 34.6 |  |  |  | 34.6 | 32.5 | 34.6 | 28.6 | 29.6 | 27.7 | 28.1 | top, guide |  |
| 27 | Shadowcraft Bracers (16710) | 29.6 |  |  | 4.5 | 34.0 | 31.2 | 34.0 | 31.2 | 30.9 | 32.1 | 29.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Bracers of the Unmade King (280208) | 32.5 |  |  |  | 32.5 | 33.9 | 32.5 | 26.2 | 26.4 | 26.7 | 28.9 | top |  |
| 40 | Blackmaw Bindings (287030) | 31.2 |  |  |  | 31.2 | 28.5 | 31.2 | 29.2 | 28.4 | 29.2 | 26.8 | top |  |
| 41 | Satyrhide Armbands (270125) | 31.0 |  |  |  | 31.0 | 28.2 | 31.0 | 28.7 | 27.9 | 28.9 | 26.5 | top |  |
| 42 | Bracers of The Five Thunders (227009) | 26.5 |  |  | 3.9 | 30.4 | 29.8 | 30.4 | 25.2 | 26.1 | 23.4 | 25.8 | set partner |  |
| 72 | Dreadmist Bracers (16703) | 20.3 |  |  | 4.8 | 25.1 | 25.2 | 25.1 | 21.0 | 21.7 | 20.9 | 22.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Wildheart Bracers (16714) | 16.2 |  |  | 7.1 | 23.3 | 23.6 | 23.3 | 21.4 | 21.4 | 21.2 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Bindings (16683) | 17.9 |  |  | 4.8 | 22.7 | 23.3 | 22.7 | 19.0 | 18.8 | 19.5 | 20.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Bracers (16697) | 15.4 |  |  | 4.8 | 20.2 | 20.2 | 20.2 | 17.1 | 17.5 | 16.9 | 17.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (43 of 1765 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 41.8 |  |  |  | 41.8 | 91.1 | 41.8 | 34.2 | 38.1 | 34.3 | 36.4 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 58.7 |  |  |  | 58.7 | 86.9 | 58.7 | 47.4 | 47.8 | 47.6 | 50.2 | top |  |
| 3 | Spiritcaller Grips (280952) | 54.5 |  |  | 5.8 | 60.3 | 85.7 | 60.3 | 51.1 | 53.0 | 48.6 | 51.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 4 | Thunderwake Handguards (278510) | 49.2 |  |  |  | 49.2 | 84.5 | 49.2 | 39.9 | 41.8 | 36.8 | 41.0 | top |  |
| 5 | Talons of the Iron Raven (279503) | 84.0 |  |  |  | 84.0 | 68.7 | 84.0 | 73.2 | 73.2 | 80.7 | 72.8 | top | yes |
| 6 | Gloves of Bitter Service (278464) | 56.7 |  |  |  | 56.7 | 78.3 | 56.7 | 51.8 | 49.3 | 56.0 | 48.3 | top |  |
| 7 | Voone's Vice Grips (13963) | 40.4 |  |  |  | 40.4 | 76.1 | 40.4 | 33.3 | 34.5 | 31.4 | 32.4 | top, guide |  |
| 8 | Spiritcaller Gloves (280958) | 49.1 |  |  | 1.5 | 50.6 | 75.3 | 50.6 | 41.2 | 42.8 | 38.4 | 42.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Skyfury Gauntlets (20133) | 46.8 |  |  |  | 46.8 | 68.4 | 46.8 | 37.3 | 38.9 | 36.8 | 38.4 | top |  |
| 10 | Starbreaker Gauntlets (278496) | 68.4 |  |  |  | 68.4 | 65.3 | 68.4 | 57.6 | 58.9 | 57.6 | 57.8 | top |  |
| 11 | Gauntlets of The Five Thunders (227006) | 39.4 |  |  | 3.9 | 43.3 | 68.3 | 43.3 | 35.9 | 37.1 | 33.5 | 36.8 | top |  |
| 12 | Longwatch Handguards (278205) | 68.0 |  |  |  | 68.0 | 59.5 | 68.0 | 61.4 | 60.0 | 64.9 | 57.9 | top |  |
| 13 | Mourning Handguards (279257) | 67.4 |  |  |  | 67.4 | 62.9 | 67.4 | 58.3 | 58.8 | 57.8 | 56.2 | top, current |  |
| 14 | Spiritcaller Gloves (276539) | 42.6 |  |  | 1.5 | 44.2 | 66.4 | 44.2 | 36.0 | 37.4 | 33.6 | 37.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Gloves of Stolen Divinity (280209) | 65.7 |  |  |  | 65.7 | 59.0 | 65.7 | 57.9 | 57.8 | 61.9 | 55.2 | top |  |
| 16 | Godhunter Grips (278390) | 55.4 |  |  |  | 55.4 | 65.3 | 55.4 | 49.3 | 49.7 | 50.2 | 46.3 | top |  |
| 17 | Raider Gloves (272099) | 60.9 |  |  |  | 60.9 | 56.4 | 60.9 | 55.1 | 54.8 | 56.9 | 51.2 | top |  |
| 18 | Storm Gauntlets (12632) | 29.4 | 5.2 |  |  | 34.5 | 59.6 | 34.5 | 29.5 | 30.5 | 26.8 | 29.6 | top |  |
| 19 | Soulwake Gauntlets (278438) | 57.5 |  |  |  | 57.5 | 53.2 | 57.5 | 45.1 | 47.1 | 44.6 | 47.0 | top |  |
| 20 | Raider Handguards (272101) | 56.7 |  |  |  | 56.7 | 55.7 | 56.7 | 46.3 | 48.1 | 42.4 | 47.3 | top |  |
| 21 | Spiritcaller Grips (273933) | 50.6 |  |  | 5.8 | 56.4 | 56.3 | 56.4 | 47.7 | 49.5 | 45.6 | 48.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Gauntlets of Deftness (22410) | 56.1 |  |  |  | 56.1 | 51.4 | 56.1 | 49.3 | 49.4 | 48.2 | 46.4 | top, guide |  |
| 24 | Desertstalkers's Gauntlets (20713) | 54.5 |  |  |  | 54.5 | 50.8 | 54.5 | 46.8 | 47.3 | 46.0 | 45.2 | top |  |
| 25 | Fists of The Five Thunders (227022) | 50.5 |  |  | 3.9 | 54.4 | 51.0 | 54.4 | 45.1 | 46.5 | 45.6 | 46.0 | top |  |
| 26 | Albinofur Grips (280026) | 47.6 |  | 6.3 |  | 53.9 | 50.7 | 53.9 | 45.9 | 47.2 | 44.2 | 44.8 | top |  |
| 27 | Gemcutter's Grips (278918) | 53.4 |  |  |  | 53.4 | 49.0 | 53.4 | 43.1 | 44.1 | 42.2 | 42.8 | top |  |
| 28 | Bloodmail Gauntlets (14615) | 47.7 |  |  | 5.7 | 53.4 | 49.8 | 53.4 | 44.2 | 45.6 | 44.6 | 44.9 | top |  |
| 29 | Gauntlets of Elements (16672) | 26.4 |  |  | 4.8 | 31.2 | 53.3 | 31.2 | 26.4 | 27.0 | 24.1 | 26.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Spiritcaller Gauntlets (280949) | 51.9 |  |  | 1.0 | 52.9 | 52.1 | 52.9 | 43.0 | 44.7 | 40.5 | 44.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Savage Gladiator Grips (11730) | 47.4 |  |  | 4.7 | 52.1 | 49.9 | 52.1 | 44.6 | 45.6 | 43.4 | 43.9 | top |  |
| 35 | Raider Gloves (272100) | 51.6 |  |  |  | 51.6 | 47.8 | 51.6 | 46.8 | 46.5 | 48.4 | 43.4 | top |  |
| 36 | Gloves of Unbound Thought (279485) | 51.5 |  |  |  | 51.5 | 48.8 | 51.5 | 42.1 | 43.2 | 44.1 | 44.3 | top |  |
| 37 | Dreadmist Wraps (16705) | 21.4 |  |  | 4.8 | 26.1 | 51.4 | 26.1 | 21.1 | 22.1 | 20.6 | 22.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Beaststalker's Gloves (16676) | 46.4 |  |  | 4.5 | 50.8 | 47.5 | 50.8 | 44.6 | 44.7 | 43.8 | 43.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Quickdraw Gloves (18377) | 46.3 |  |  |  | 46.3 | 42.3 | 46.3 | 48.1 | 40.4 | 50.8 | 41.1 | top |  |
| 44 | Scalegut Clenchers (275616) | 46.8 |  |  |  | 46.8 | 43.7 | 46.8 | 38.6 | 39.9 | 37.1 | 37.7 | guide |  |
| 47 | Spiritcaller Gauntlets (273937) | 44.9 |  |  | 1.0 | 45.9 | 45.2 | 45.9 | 37.3 | 38.8 | 35.1 | 38.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Stormshroud Gloves (21278) | 19.3 |  |  | 1.6 | 20.9 | 42.8 | 20.9 | 16.8 | 17.1 | 18.2 | 17.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 59 | Shadowcraft Gloves (16712) | 38.3 |  |  | 4.5 | 42.8 | 40.3 | 42.8 | 38.5 | 38.6 | 39.0 | 36.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Grasp of The Five Thunders (227014) | 34.2 |  |  | 3.9 | 38.1 | 37.3 | 38.1 | 31.5 | 32.5 | 29.0 | 32.2 | set partner |  |
| 129 | Magister's Gloves (16684) | 22.0 |  |  | 4.8 | 26.8 | 26.9 | 26.8 | 22.7 | 23.2 | 22.6 | 23.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Gloves (16692) | 19.1 |  |  | 4.8 | 23.9 | 23.8 | 23.9 | 20.1 | 20.6 | 19.8 | 21.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Gloves (16717) | 13.6 |  |  | 7.1 | 20.7 | 20.3 | 20.7 | 18.6 | 18.5 | 17.7 | 18.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (41 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 54.9 |  |  |  | 54.9 | 82.1 | 54.9 | 48.8 | 49.1 | 50.0 | 45.9 | top |  |
| 2 | Warbelt of the Wildlord (279497) | 59.1 |  |  |  | 59.1 | 79.8 | 59.1 | 49.2 | 51.5 | 46.6 | 49.1 | top |  |
| 3 | Waistband of Ala'ro (278320) | 51.3 |  |  |  | 51.3 | 76.5 | 51.3 | 41.6 | 43.5 | 38.8 | 42.9 | top |  |
| 4 | Cord of Ancient Burden (278497) | 69.2 |  |  |  | 69.2 | 62.8 | 69.2 | 69.3 | 62.5 | 75.4 | 59.1 | top, current | yes |
| 5 | Moonsplitter Cord (278308) | 54.6 |  |  |  | 54.6 | 73.0 | 54.6 | 49.9 | 48.3 | 54.9 | 47.2 | top |  |
| 6 | Wildkeeper's Cord (278204) | 33.1 |  |  |  | 33.1 | 71.5 | 33.1 | 27.0 | 27.9 | 26.0 | 28.2 | top |  |
| 7 | Girdle of The Five Thunders (227018) | 39.4 |  |  | 3.9 | 43.3 | 68.7 | 43.3 | 36.5 | 37.8 | 34.3 | 36.7 | top |  |
| 8 | Belt of Endless Marches (278256) | 64.0 |  |  |  | 64.0 | 58.7 | 64.0 | 57.9 | 56.9 | 58.7 | 54.3 | top |  |
| 9 | Winterhide Cinch (278616) | 62.2 |  |  |  | 62.2 | 53.5 | 62.2 | 49.0 | 51.9 | 53.3 | 52.8 | top |  |
| 10 | Girdle of Soothing Winds (278295) | 60.9 |  |  |  | 60.9 | 57.2 | 60.9 | 48.9 | 50.6 | 49.2 | 51.0 | top |  |
| 11 | Webwoven Sash (278659) | 34.0 |  |  |  | 34.0 | 60.0 | 34.0 | 27.5 | 28.7 | 27.2 | 29.1 | top |  |
| 12 | Marksman's Girdle (22232) | 38.2 |  |  |  | 38.2 | 59.4 | 38.2 | 35.8 | 34.7 | 35.9 | 32.1 | top |  |
| 13 | Belt of Faded Steps (278416) | 57.9 |  |  |  | 57.9 | 54.6 | 57.9 | 47.0 | 48.9 | 47.6 | 47.9 | top |  |
| 14 | Starcaller Cord (279489) | 56.1 |  |  |  | 56.1 | 56.9 | 56.1 | 46.0 | 46.7 | 44.1 | 48.6 | top |  |
| 15 | Grovemender's Cinch (278392) | 56.1 |  |  |  | 56.1 | 52.6 | 56.1 | 45.7 | 46.9 | 46.0 | 47.4 | top |  |
| 16 | Blackmaw Chain Belt (280067) | 55.0 |  |  |  | 55.0 | 48.3 | 55.0 | 55.6 | 47.2 | 55.2 | 48.6 | top, guide |  |
| 17 | Bloodmail Belt (14614) | 49.3 |  |  | 5.7 | 55.1 | 52.7 | 55.1 | 48.7 | 49.2 | 48.1 | 46.9 | top |  |
| 18 | Warpwood Binding (18393) | 53.0 |  |  |  | 53.0 | 46.9 | 53.0 | 44.9 | 45.2 | 46.9 | 44.0 | top, guide |  |
| 19 | Cord of The Five Thunders (227008) | 48.3 |  |  | 3.9 | 52.2 | 48.6 | 52.2 | 42.9 | 44.1 | 43.5 | 44.4 | top |  |
| 20 | Ban'thok Sash (11662) | 23.4 |  |  |  | 23.4 | 49.3 | 23.4 | 19.2 | 19.9 | 19.0 | 20.2 | top |  |
| 21 | Defiler's Mail Girdle (20195) | 44.6 |  |  | 4.3 | 49.0 | 45.0 | 49.0 | 39.6 | 40.9 | 40.3 | 41.2 | top |  |
| 22 | Clutch of Andros (13956) | 23.1 |  |  |  | 23.1 | 48.7 | 23.1 | 18.4 | 19.2 | 18.3 | 19.7 | top |  |
| 23 | Sash of the Grand Hunt (22207) | 48.1 |  |  |  | 48.1 | 44.7 | 48.1 | 41.3 | 41.9 | 40.7 | 39.7 | top |  |
| 24 | Defiler's Chain Girdle (20150) | 43.8 |  |  | 4.3 | 48.1 | 44.6 | 48.1 | 39.7 | 41.1 | 39.9 | 40.8 | top |  |
| 25 | Vosh'gajin's Strand (13962) | 39.5 |  |  |  | 39.5 | 32.0 | 39.5 | 43.3 | 32.1 | 47.3 | 36.2 | top |  |
| 26 | Scalegut Belt (275617) | 46.9 |  |  |  | 46.9 | 43.5 | 46.9 | 39.6 | 40.5 | 38.9 | 38.2 | top, guide |  |
| 27 | Frostwolf Mail Belt (19088) | 45.6 |  |  |  | 45.6 | 42.8 | 45.6 | 39.0 | 39.5 | 38.2 | 38.0 | top, guide |  |
| 28 | Sash of The Five Thunders (227010) | 41.8 |  |  | 3.9 | 45.6 | 43.3 | 45.6 | 37.1 | 38.4 | 36.2 | 38.4 | top |  |
| 30 | Windseeker's Belt (272410) | 44.6 |  |  |  | 44.6 | 45.1 | 44.6 | 38.1 | 39.6 | 35.8 | 37.3 | top |  |
| 31 | Stormseeker's Girdle (272399) | 44.8 |  |  |  | 44.8 | 44.6 | 44.8 | 37.2 | 38.2 | 35.3 | 38.4 | top |  |
| 32 | Beaststalker's Belt (16680) | 39.5 |  |  | 4.5 | 43.9 | 41.8 | 43.9 | 39.1 | 39.2 | 38.3 | 37.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Might of the Timbermaw (19044) | 42.4 |  |  |  | 42.4 | 40.7 | 42.4 | 38.5 | 38.7 | 39.4 | 35.8 | top |  |
| 37 | Shadowcraft Belt (16713) | 37.5 |  |  | 4.5 | 42.0 | 39.6 | 42.0 | 37.9 | 37.9 | 38.5 | 35.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defiler's Leather Girdle (20190) | 37.5 |  |  | 4.3 | 41.8 | 38.6 | 41.8 | 34.9 | 36.0 | 35.8 | 36.0 | set partner |  |
| 43 | Defiler's Lizardhide Girdle (20171) | 38.4 |  |  | 2.6 | 41.0 | 37.3 | 41.0 | 33.2 | 34.0 | 34.5 | 34.7 | set partner |  |
| 48 | Veilpiercer Girdle (280070) | 37.7 |  |  |  | 37.7 | 34.4 | 37.7 | 37.1 | 32.9 | 40.1 | 31.7 | top |  |
| 49 | Cord of Elements (16673) | 34.9 |  |  | 4.8 | 39.7 | 39.9 | 39.7 | 33.6 | 33.8 | 32.5 | 34.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Wildheart Belt (16716) | 25.9 |  |  | 7.1 | 32.9 | 32.8 | 32.9 | 28.0 | 28.6 | 27.4 | 29.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Belt (16702) | 25.8 |  |  | 4.8 | 30.6 | 31.1 | 30.6 | 25.8 | 26.1 | 25.9 | 27.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Belt (16685) | 24.4 |  |  | 4.8 | 29.1 | 29.8 | 29.1 | 25.1 | 25.1 | 25.6 | 26.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Belt (16696) | 19.3 |  |  | 4.8 | 24.0 | 24.2 | 24.0 | 20.9 | 21.0 | 21.1 | 21.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 92.8 |  |  |  | 92.8 | 107.7 | 92.8 | 81.4 | 81.1 | 83.8 | 77.0 | top, current | yes |
| 2 | Prestor's Stride (278553) | 83.8 |  |  |  | 83.8 | 103.4 | 83.8 | 72.5 | 73.1 | 71.2 | 69.5 | top |  |
| 3 | Dusksong Dungarees (278294) | 101.3 |  |  |  | 101.3 | 86.9 | 101.3 | 88.2 | 87.1 | 92.9 | 86.5 | top |  |
| 4 | Overgrowth Leggings (279516) | 70.9 |  |  |  | 70.9 | 95.8 | 70.9 | 57.7 | 60.2 | 53.7 | 59.4 | top |  |
| 5 | Nightsaber Leggings (279488) | 74.6 |  |  |  | 74.6 | 94.6 | 74.6 | 64.2 | 65.2 | 64.9 | 61.5 | top |  |
| 6 | Dreadspun Legwraps (278934) | 56.8 |  |  |  | 56.8 | 93.4 | 56.8 | 48.3 | 47.5 | 48.9 | 48.9 | top |  |
| 7 | Leggings of the White Summit (278319) | 63.2 |  |  |  | 63.2 | 93.3 | 63.2 | 49.9 | 53.0 | 50.5 | 51.2 | top |  |
| 8 | Greatbear Legguards (278958) | 91.5 |  |  |  | 91.5 | 81.0 | 91.5 | 81.8 | 79.8 | 87.6 | 77.4 | top |  |
| 9 | Spiritcaller Leggings (280954) | 85.0 |  |  | 5.8 | 90.8 | 87.1 | 90.8 | 75.2 | 78.0 | 74.2 | 76.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Wildweave Pants (278389) | 48.1 |  |  |  | 48.1 | 89.8 | 48.1 | 39.8 | 41.2 | 39.3 | 41.8 | top |  |
| 11 | Outrider's Leather Pants (22740) | 87.9 |  |  |  | 87.9 | 79.0 | 87.9 | 74.7 | 75.7 | 77.7 | 72.6 | top |  |
| 12 | Leggings of Borrowed Flesh (278436) | 85.9 |  |  |  | 85.9 | 76.2 | 85.9 | 77.4 | 75.7 | 80.2 | 73.1 | top |  |
| 13 | Legguards of the Chromatic Defier (12903) | 85.9 |  |  |  | 85.9 | 79.5 | 85.9 | 77.3 | 75.7 | 76.4 | 71.7 | top, guide |  |
| 14 | Leggings of Ancient Council (278443) | 83.9 |  |  |  | 83.9 | 78.6 | 83.9 | 68.1 | 70.4 | 68.0 | 70.4 | top |  |
| 15 | Spiritcaller Leggings (273932) | 77.5 |  |  | 5.8 | 83.3 | 80.9 | 83.3 | 72.2 | 73.7 | 70.6 | 70.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Kilt of The Five Thunders (227005) | 52.2 |  |  | 3.9 | 56.1 | 80.8 | 56.1 | 46.7 | 48.2 | 43.0 | 47.5 | top |  |
| 17 | Spiritcaller Pants (280947) | 78.4 |  |  | 1.0 | 79.4 | 74.6 | 79.4 | 63.2 | 65.7 | 62.0 | 65.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 18 | Outrider's Lizardhide Pants (22741) | 78.8 |  |  |  | 78.8 | 77.5 | 78.8 | 67.3 | 68.9 | 66.3 | 66.6 | top |  |
| 19 | Leggings of Destruction (18524) | 77.9 |  |  |  | 77.9 | 71.0 | 77.9 | 64.4 | 65.9 | 65.0 | 64.2 | top, guide |  |
| 20 | Kaldorei Resistance Leggings (278511) | 77.9 |  |  |  | 77.9 | 75.6 | 77.9 | 65.7 | 67.7 | 63.0 | 64.3 | top |  |
| 21 | Moonscribe Trousers (278520) | 51.2 |  |  |  | 51.2 | 77.7 | 51.2 | 42.8 | 43.9 | 42.8 | 45.1 | top |  |
| 22 | Spiritcaller Kilt (280960) | 75.8 |  |  | 1.5 | 77.3 | 76.6 | 77.3 | 63.7 | 66.1 | 59.7 | 65.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Outrider's Mail Leggings (22676) | 76.7 |  |  |  | 76.7 | 72.4 | 76.7 | 61.2 | 63.7 | 60.4 | 62.9 | top |  |
| 24 | Legguards of Bitter Cold (278611) | 76.1 |  |  |  | 76.1 | 72.5 | 76.1 | 62.1 | 64.7 | 61.2 | 62.6 | top |  |
| 26 | Kilt of Eternal Devotion (278967) | 74.6 |  |  |  | 74.6 | 70.4 | 74.6 | 60.4 | 62.2 | 59.2 | 62.4 | top |  |
| 27 | Bloodmail Legguards (14612) | 66.4 |  |  | 5.7 | 72.1 | 69.5 | 72.1 | 62.5 | 63.7 | 60.6 | 60.8 | top |  |
| 28 | Savage Gladiator Leggings (11728) | 66.1 |  |  | 4.7 | 70.8 | 66.8 | 70.8 | 61.5 | 62.7 | 60.0 | 58.8 | set partner |  |
| 29 | Beaststalker's Pants (16678) | 66.0 |  |  | 4.5 | 70.5 | 65.1 | 70.5 | 64.2 | 63.4 | 63.9 | 60.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Leggings of Forgotten Duty (278248) | 69.6 |  |  |  | 69.6 | 64.2 | 69.6 | 64.7 | 60.6 | 69.1 | 58.5 | top |  |
| 31 | Spiritcaller Pants (273936) | 68.2 |  |  | 1.0 | 69.2 | 64.7 | 69.2 | 55.0 | 57.2 | 54.4 | 57.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Legplates of The Five Thunders (227020) | 62.7 |  |  | 3.9 | 66.6 | 66.2 | 66.6 | 55.8 | 57.9 | 52.4 | 56.1 | set partner |  |
| 34 | Spiritcaller Kilt (276538) | 64.8 |  |  | 1.5 | 66.3 | 65.7 | 66.3 | 54.6 | 56.7 | 51.3 | 56.1 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Warstrife Leggings (11821) | 60.1 |  |  |  | 60.1 | 54.4 | 60.1 | 61.8 | 51.1 | 63.4 | 52.9 | top |  |
| 38 | Tristam Legguards (12964) | 62.4 |  |  |  | 62.4 | 57.0 | 62.4 | 62.6 | 51.9 | 58.7 | 56.2 | top, guide |  |
| 45 | Shadowcraft Pants (16709) | 53.9 |  |  | 4.5 | 58.4 | 53.4 | 58.4 | 52.5 | 52.2 | 53.7 | 49.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Leggings (16687) | 28.2 |  |  | 4.8 | 33.0 | 55.9 | 33.0 | 27.4 | 28.2 | 27.0 | 28.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Legguards (276746) | 32.8 |  |  |  | 32.8 | 54.5 | 32.8 | 31.3 | 30.1 | 32.0 | 27.9 | unvalued: set not in the sim |  |
| 56 | Leggings of The Five Thunders (227012) | 50.4 |  |  | 3.9 | 54.2 | 52.9 | 54.2 | 44.3 | 46.0 | 40.5 | 45.3 | set partner |  |
| 69 | Kilt of Elements (16668) | 44.7 |  |  | 4.8 | 49.5 | 49.1 | 49.5 | 41.6 | 41.8 | 38.8 | 42.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Wildheart Kilt (16719) | 41.0 |  |  | 7.1 | 48.1 | 48.2 | 48.1 | 40.9 | 42.2 | 39.7 | 41.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Stormshroud Pants (15057) | 42.7 |  |  | 1.6 | 44.3 | 34.5 | 44.3 | 43.6 | 35.4 | 47.8 | 40.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 132 | Dreadmist Leggings (16699) | 32.9 |  |  | 4.8 | 37.7 | 37.8 | 37.7 | 31.2 | 32.3 | 30.8 | 32.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Devout Skirt (16694) | 28.7 |  |  | 4.8 | 33.5 | 33.4 | 33.5 | 27.8 | 28.6 | 27.4 | 29.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 67.7 |  |  |  | 67.7 | 93.6 | 67.7 | 59.6 | 59.5 | 58.9 | 56.9 | top, current |  |
| 2 | Summitrider Footpads (278274) | 41.7 |  |  |  | 41.7 | 90.2 | 41.7 | 33.5 | 35.0 | 32.1 | 35.1 | top |  |
| 3 | Ashleaf Treads (278409) | 51.4 |  |  |  | 51.4 | 80.7 | 51.4 | 45.7 | 44.2 | 46.8 | 42.1 | top |  |
| 4 | Bloodmail Boots (14616) | 45.5 |  |  | 5.7 | 51.3 | 74.8 | 51.3 | 44.5 | 45.4 | 42.8 | 43.3 | top |  |
| 5 | Pulsewalker Boots (278919) | 71.5 |  |  |  | 71.5 | 63.1 | 71.5 | 62.0 | 62.0 | 64.0 | 59.2 | top | yes |
| 6 | Spiritcaller Treads (280953) | 64.3 |  |  | 5.8 | 70.1 | 66.8 | 70.1 | 59.1 | 60.8 | 59.1 | 59.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Stillwater Striders (278930) | 68.4 |  |  |  | 68.4 | 60.4 | 68.4 | 59.5 | 59.5 | 63.6 | 57.1 | top |  |
| 8 | Foreststalker Treads (278480) | 65.5 |  |  |  | 65.5 | 58.2 | 65.5 | 55.7 | 56.3 | 59.1 | 54.3 | top |  |
| 9 | Windreaver Greaves (13967) | 42.1 |  |  |  | 42.1 | 63.3 | 42.1 | 38.9 | 37.9 | 38.4 | 35.3 | top |  |
| 10 | Grovewalker Treads (278211) | 37.7 |  |  |  | 37.7 | 59.9 | 37.7 | 36.1 | 35.0 | 37.1 | 32.2 | top |  |
| 11 | Greaves of Withering Despair (22240) | 34.4 |  |  |  | 34.4 | 59.4 | 34.4 | 28.0 | 29.2 | 25.5 | 28.6 | top |  |
| 12 | Defiler's Chain Greaves (20154) | 54.9 |  |  | 4.3 | 59.2 | 55.5 | 59.2 | 51.0 | 51.8 | 49.6 | 49.5 | top, guide |  |
| 13 | Defiler's Mail Greaves (20199) | 54.9 |  |  | 4.3 | 59.2 | 55.5 | 59.2 | 51.0 | 51.8 | 49.6 | 49.5 | top |  |
| 14 | Drudge Boots (21532) | 58.6 |  |  |  | 58.6 | 55.4 | 58.6 | 50.6 | 51.6 | 51.6 | 48.6 | top |  |
| 15 | Spiritcaller Treads (273935) | 52.1 |  |  | 5.8 | 57.9 | 57.7 | 57.9 | 49.0 | 50.8 | 46.5 | 49.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Boots of Hidden Tracks (278503) | 57.8 |  |  |  | 57.8 | 52.2 | 57.8 | 52.7 | 51.9 | 54.4 | 48.6 | top |  |
| 17 | Spiritcaller Boots (280959) | 56.0 |  |  | 1.5 | 57.5 | 57.0 | 57.5 | 47.7 | 49.5 | 44.6 | 48.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Beaststalker's Boots (16675) | 51.4 |  |  | 4.5 | 55.8 | 51.2 | 55.8 | 50.2 | 50.0 | 49.7 | 47.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Savage Gladiator Greaves (11731) | 50.8 |  |  | 4.7 | 55.5 | 52.2 | 55.5 | 48.8 | 49.5 | 47.7 | 46.4 | top, guide |  |
| 20 | Flickerstep Treads (278937) | 54.7 |  |  |  | 54.7 | 54.4 | 54.7 | 45.3 | 47.2 | 42.3 | 45.1 | top |  |
| 21 | Timmy's Galoshes (13402) | 53.7 |  |  |  | 53.7 | 49.7 | 53.7 | 47.0 | 47.1 | 46.3 | 44.7 | top, guide |  |
| 22 | Octoclaw Chain Boots (280017) | 53.2 |  |  |  | 53.2 | 50.3 | 53.2 | 44.6 | 45.6 | 43.0 | 43.9 | top |  |
| 23 | Ash Covered Boots (18716) | 48.6 |  |  |  | 48.6 | 42.4 | 48.6 | 51.4 | 41.5 | 52.7 | 43.7 | top |  |
| 24 | Treads of The Five Thunders (227023) | 48.6 |  |  | 3.9 | 52.5 | 52.2 | 52.5 | 44.2 | 45.6 | 41.5 | 44.4 | top |  |
| 25 | Swiftdart Battleboots (13284) | 52.0 |  |  |  | 52.0 | 48.2 | 52.0 | 45.3 | 45.5 | 44.7 | 43.3 | top, guide |  |
| 27 | Slippers of The Five Thunders (227007) | 47.3 |  |  | 3.9 | 51.2 | 50.7 | 51.2 | 43.0 | 44.2 | 40.2 | 43.9 | top |  |
| 28 | Spiritcaller Greaves (280945) | 50.1 |  |  | 1.0 | 51.1 | 50.0 | 51.1 | 41.3 | 43.0 | 38.2 | 42.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Spiritcaller Boots (276541) | 48.8 |  |  | 1.5 | 50.4 | 50.0 | 50.4 | 41.9 | 43.4 | 39.2 | 42.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Defiler's Leather Boots (20186) | 46.0 |  |  | 4.3 | 50.3 | 47.7 | 50.3 | 43.5 | 44.4 | 42.5 | 42.4 | top |  |
| 32 | Shadowcraft Boots (16711) | 41.6 |  |  | 4.5 | 46.1 | 49.7 | 46.1 | 42.2 | 41.7 | 43.2 | 39.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Defiler's Lizardhide Boots (20167) | 45.4 |  |  | 2.6 | 48.0 | 46.2 | 48.0 | 40.6 | 41.7 | 39.4 | 40.4 | set partner |  |
| 51 | Spiritcaller Greaves (273939) | 43.3 |  |  | 1.0 | 44.4 | 43.4 | 44.4 | 35.9 | 37.4 | 33.1 | 36.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Boots of Ferocity (22472) | 43.3 |  |  |  | 43.3 | 40.8 | 43.3 | 40.9 | 38.5 | 42.9 | 36.3 | top |  |
| 60 | Greaves of The Five Thunders (227015) | 38.7 |  |  | 3.9 | 42.6 | 41.4 | 42.6 | 34.9 | 36.0 | 32.0 | 35.7 | set partner |  |
| 82 | Boots of Elements (16670) | 32.9 |  |  | 4.8 | 37.7 | 35.4 | 37.7 | 34.4 | 34.0 | 32.7 | 32.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Sandals (16704) | 28.7 |  |  | 4.8 | 33.5 | 33.4 | 33.5 | 27.2 | 28.6 | 26.6 | 28.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Wildheart Boots (16715) | 24.3 |  |  | 7.1 | 31.4 | 30.9 | 31.4 | 26.3 | 27.1 | 25.1 | 27.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Defias Enforcer's Prowlers (287021) | 29.6 |  |  |  | 29.6 | 29.5 | 29.6 | 23.4 | 25.1 | 22.0 | 24.5 | unvalued: set not in the sim |  |
| 140 | Magister's Boots (16682) | 22.3 |  |  | 4.8 | 27.0 | 27.2 | 27.0 | 23.2 | 23.5 | 23.0 | 24.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Sandals (16691) | 20.1 |  |  | 4.8 | 24.8 | 24.7 | 24.8 | 20.7 | 21.3 | 20.3 | 21.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Stormcloth Boots (10039) | 22.7 |  |  |  | 22.7 | 23.0 | 22.7 | 19.1 | 19.7 | 18.4 | 19.7 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 28.6 |  |  |  | 28.6 | 64.8 | 28.6 | 24.9 | 25.1 | 26.4 | 23.9 | top, current |  |
| 2 | Band of Fallen Ambition (280212) | 24.7 |  |  |  | 24.7 | 64.2 | 24.7 | 24.6 | 23.7 | 26.8 | 21.7 | top |  |
| 3 | Signet of Darkhallow (278981) | 24.9 |  |  |  | 24.9 | 57.3 | 24.9 | 20.7 | 20.3 | 21.8 | 23.1 | top |  |
| 4 | The Uncertain Circle (278945) | 51.2 |  |  |  | 51.2 | 42.2 | 51.2 | 44.0 | 45.0 | 48.7 | 44.3 | top | yes |
| 5 | Band of the Bound Wyrm (278395) | 14.7 |  |  |  | 14.7 | 48.5 | 14.7 | 12.2 | 12.8 | 12.2 | 12.9 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 22.0 |  |  |  | 22.0 | 48.2 | 22.0 | 17.8 | 19.0 | 17.8 | 19.0 | top |  |
| 7 | Don Julio's Band (19325) | 25.4 |  |  |  | 25.4 | 48.2 | 25.4 | 19.8 | 20.7 | 22.6 | 21.4 | top |  |
| 8 | Cutthroat's Signet (272408) | 24.7 |  |  |  | 24.7 | 48.0 | 24.7 | 22.5 | 22.2 | 24.2 | 21.0 | top, guide |  |
| 9 | Watcher's Signet of Ferocity (275976) | 20.1 |  |  |  | 20.1 | 46.2 | 20.1 | 16.2 | 17.3 | 16.2 | 17.3 | top |  |
| 10 | Ring of Last Light (278311) | 28.2 |  |  |  | 28.2 | 46.1 | 28.2 | 22.5 | 23.5 | 25.5 | 23.4 | top |  |
| 11 | Warden's Signet of Vigilance (275984) | 42.9 |  |  |  | 42.9 | 35.1 | 42.9 | 37.2 | 35.9 | 42.4 | 36.7 | top, current | yes |
| 12 | Tracker's Signet of Ferocity (275972) | 16.7 |  |  |  | 16.7 | 42.7 | 16.7 | 13.4 | 14.3 | 13.3 | 14.3 | top |  |
| 13 | Ring of Root and Star (278506) | 41.3 |  |  |  | 41.3 | 33.8 | 41.3 | 33.9 | 34.8 | 38.2 | 35.5 | top |  |
| 14 | Watcher's Signet of Vigilance (275980) | 40.8 |  |  |  | 40.8 | 33.1 | 40.8 | 35.7 | 34.3 | 41.0 | 35.2 | top, guide |  |
| 15 | Initiate's Signet of Ferocity (275968) | 14.7 |  |  |  | 14.7 | 40.7 | 14.7 | 11.7 | 12.6 | 11.7 | 12.6 | top |  |
| 16 | Band of the Better Half (284716) | 39.7 |  |  |  | 39.7 | 32.7 | 39.7 | 31.2 | 34.1 | 34.5 | 34.4 | top |  |
| 17 | Rune Band of Wizardry (22339) | 13.9 |  |  |  | 13.9 | 39.3 | 13.9 | 11.3 | 11.2 | 10.9 | 11.7 | top |  |
| 18 | Venomvessel Ring (280015) | 11.2 |  |  |  | 11.2 | 39.2 | 11.2 | 8.0 | 8.9 | 7.9 | 8.8 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 37.9 |  |  |  | 37.9 | 30.3 | 37.9 | 32.8 | 31.8 | 37.8 | 32.7 | top, guide |  |
| 20 | Channeler's Ring (272406) | 11.2 |  |  |  | 11.2 | 37.4 | 11.2 | 10.2 | 9.9 | 10.8 | 10.8 | top |  |
| 21 | Blackstone Ring (17713) | 10.7 |  |  |  | 10.7 | 36.7 | 10.7 | 8.9 | 9.4 | 8.9 | 9.4 | top |  |
| 22 | Tarnished Elven Ring (18500) | 13.4 |  |  |  | 13.4 | 36.5 | 13.4 | 12.9 | 11.3 | 13.6 | 11.1 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 36.2 |  |  |  | 36.2 | 31.2 | 36.2 | 30.8 | 32.0 | 34.1 | 33.4 | top |  |
| 24 | Nighthunt Signet (278547) | 35.6 |  |  |  | 35.6 | 35.2 | 35.6 | 32.0 | 32.1 | 33.7 | 31.3 | top |  |
| 25 | Nordrassil's Ward (279518) | 35.1 |  |  |  | 35.1 | 33.7 | 35.1 | 32.6 | 30.2 | 34.5 | 29.0 | top |  |
| 26 | Drakeclaw Band of Eluding (10795, suffix 1769) | 22.7 |  |  |  | 22.7 | 17.9 | 22.7 | 31.2 | 19.7 | 33.9 | 23.1 | top |  |
| 27 | Basaltus' Seal (278269) | 26.2 |  |  |  | 26.2 | 25.4 | 26.2 | 25.5 | 24.2 | 33.2 | 29.3 | top |  |
| 28 | Initiate's Signet of Vigilance (275971) | 32.9 |  |  |  | 32.9 | 25.4 | 32.9 | 28.5 | 27.6 | 33.1 | 28.6 | top |  |
| 29 | Dragonslayer's Signet (18403) | 32.0 |  |  |  | 32.0 | 29.3 | 32.0 | 25.3 | 26.2 | 28.5 | 27.3 | top |  |
| 30 | Warden's Signet of Brilliance (275982) | 31.7 |  |  |  | 31.7 | 29.2 | 31.7 | 25.3 | 26.3 | 28.2 | 27.1 | top |  |
| 31 | Myrmidon's Signet (2246) | 31.0 |  |  |  | 31.0 | 30.3 | 31.0 | 26.0 | 27.1 | 26.9 | 25.7 | top, guide |  |
| 33 | Ring of Feral Hunger (279512) | 29.6 |  |  |  | 29.6 | 30.8 | 29.6 | 25.1 | 26.1 | 25.7 | 25.8 | top |  |
| 34 | Watcher's Signet of Brilliance (275977) | 28.8 |  |  |  | 28.8 | 26.2 | 28.8 | 23.0 | 23.9 | 25.9 | 24.6 | top |  |
| 35 | Prismatic Band of Eluding (12017, suffix 1772) | 20.1 |  |  |  | 20.1 | 15.8 | 20.1 | 26.7 | 17.3 | 28.0 | 20.6 | top |  |
| 36 | Ring of Awareness (272409) | 22.7 |  |  |  | 22.7 | 21.6 | 22.7 | 24.1 | 20.1 | 27.5 | 19.5 | top |  |
| 38 | Legionnaire's Band (19510) | 27.2 |  |  |  | 27.2 | 26.0 | 27.2 | 24.8 | 24.8 | 26.4 | 23.2 | top |  |
| 39 | Don Mauricio's Band of Domination (22433) | 27.0 |  |  |  | 27.0 | 24.3 | 27.0 | 21.3 | 22.2 | 24.1 | 22.9 | top |  |
| 40 | Innervating Band (18701) | 26.9 |  |  |  | 26.9 | 24.5 | 26.9 | 24.5 | 24.2 | 26.2 | 22.8 | top |  |
| 41 | Jungle Ring of Eluding (12016, suffix 1771) | 18.9 |  |  |  | 18.9 | 14.7 | 18.9 | 25.5 | 16.2 | 26.7 | 19.5 | top |  |
| 42 | Ezra's Seal of Authenticity (276396) | 24.2 |  |  |  | 24.2 | 22.6 | 24.2 | 25.3 | 20.5 | 26.6 | 21.7 | top |  |
| 43 | Loop of Lingering Echoes (278433) | 25.5 |  |  |  | 25.5 | 23.4 | 25.5 | 22.1 | 22.0 | 25.5 | 23.4 | top |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 2.3 |  |  | 2.3 | 33.0 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 18.8 |  |  |  | 18.8 | 13.0 | 18.8 | 31.8 | 14.3 | 32.2 | 22.3 | top, guide: unmodelled use |  |
| 3 | Onyxia Blood Talisman (18406) | 15.9 |  |  |  | 15.9 | 14.1 | 15.9 | 27.9 | 15.0 | 30.5 | 17.5 | top |  |
| 4 | Smolderweb's Eye (13213) | 0.4 |  |  |  | 0.4 | 25.9 | 0.4 | 0.3 | 0.3 | 0.5 | 0.3 | top |  |
| 5 | Seed of Eternity (278208) | 19.6 |  |  |  | 19.6 | 18.0 | 19.6 | 21.6 | 17.0 | 25.2 | 16.8 | top |  |
| 6 | The Hanging Thread (278939) | 22.1 |  |  |  | 22.1 | 23.8 | 22.1 | 21.6 | 19.3 | 19.9 | 20.2 | top |  |
| 7 | Defender's Grip Stabilizer (272440) | 12.4 |  |  |  | 12.4 | 10.3 | 12.4 | 18.7 | 11.6 | 23.5 | 11.5 | top, guide |  |
| 8 | Blackhand's Breadth (13965) | 12.1 | 10.6 |  |  | 22.7 | 19.7 | 22.7 | 20.0 | 20.1 | 22.9 | 20.8 | top | yes |
| 9 | Rune of the Guard Captain (19120) | 3.2 |  |  |  | 3.2 | 21.5 | 3.2 | 3.2 | 3.2 | 3.3 | 3.2 | top |  |
| 10 | Chained Essence of Eranikus (10455) | 0.0 | 21.2 |  |  | 21.2 | 21.2 | 21.2 | 21.2 | 21.2 | 21.2 | 21.2 | top, current | yes |
| 11 | Adaptive Combat Assistant (272437) | 18.8 | 2.4 |  |  | 21.2 | 14.1 | 21.2 | 16.3 | 18.0 | 19.1 | 19.3 | top, current |  |
| 12 | Heart of Wyrmthalak (22321) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | 16.3 | top |  |
| 13 | Smotts' Compass (4130) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top |  |
| 14 | Mark of Tyranny (13966) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top, guide |  |
| 15 | Frostwolf Insignia Rank 3 (17906) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top, unvalued: unmodelled use |  |
| 16 | Frostwolf Insignia Rank 4 (17907) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top, unvalued: unmodelled use |  |
| 17 | Frostwolf Insignia Rank 5 (17908) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top, unvalued: unmodelled use |  |
| 18 | Arena Grand Master (19024) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top, unvalued: unmodelled use |  |
| 19 | The Lion Horn of Stormwind (14557) | 7.6 |  |  |  | 7.6 | 6.4 | 7.6 | 11.5 | 7.2 | 14.5 | 7.1 | top |  |
| 20 | Darkmoon Card: Maelstrom (19289) | 0.0 | 13.5 |  |  | 13.5 | 13.5 | 13.5 | 13.5 | 13.5 | 13.5 | 13.5 | top |  |
| 21 | Demon's Blood (10779) | 8.9 |  |  |  | 8.9 | 9.4 | 8.9 | 13.4 | 8.0 | 13.2 | 8.8 | top |  |
| 22 | Shen'dralar Relic (277559) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | 11.1 | 9.8 | 10.0 | 10.5 | top |  |
| 23 | Darkmoon Card: Heroism (19287) | 0.0 | 13.0 |  |  | 13.0 | 13.0 | 13.0 | 13.0 | 13.0 | 13.0 | 13.0 | top |  |
| 24 | Scalding Flamehoof (280074) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | 11.5 | 11.5 | 12.2 | 11.1 | top |  |
| 25 | Infernal Lasso (219345) | 3.5 | 9.0 |  |  | 12.5 | 12.8 | 12.5 | 12.4 | 12.3 | 12.5 | 12.5 | top |  |
| 26 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 12.8 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 27 | Relentless Raider's Seal (272060) | 12.3 |  |  |  | 12.3 | 12.2 | 12.3 | 9.8 | 9.5 | 9.2 | 9.9 | top |  |
| 28 | Defiler's Talisman (20072) | 12.1 |  |  |  | 12.1 | 12.0 | 12.1 | 8.7 | 9.7 | 8.5 | 9.5 | top, unvalued: unmodelled use |  |
| 29 | Inverted Stopwatch (278975) | 9.8 |  |  |  | 9.8 | 10.5 | 9.8 | 7.5 | 11.7 | 9.5 | 9.2 | top |  |
| 30 | Mark of the Chosen (17774) | 0.0 | 11.2 |  |  | 11.2 | 11.2 | 11.2 | 11.2 | 11.2 | 11.2 | 11.2 | top |  |
| 32 | Hand of Justice (11815) | 2.8 | 7.8 |  |  | 10.6 | 10.8 | 10.6 | 10.5 | 10.5 | 10.6 | 10.6 | top |  |
| 33 | Ultra-Flash Shadow Reflector (18639) | 6.8 |  |  |  | 6.8 | 8.2 | 6.8 | 10.2 | 5.9 | 7.9 | 7.1 | unvalued: unmodelled use |  |
| 36 | Defiler's Talisman (21115) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | 7.2 | 8.1 | 7.0 | 7.9 | top, unvalued: unmodelled use |  |
| 37 | Darkspear Voodoo Seal (272061) | 10.1 |  |  |  | 10.1 | 9.9 | 10.1 | 7.1 | 7.7 | 7.0 | 7.9 | top |  |
| 39 | Royal Seal of Eldre'Thalas (18471) | 9.0 |  |  |  | 9.0 | 9.6 | 9.0 | 8.6 | 8.4 | 9.4 | 8.8 | top |  |
| 53 | Vigilance Charm (18370) | 5.0 |  |  |  | 5.0 | 5.5 | 5.0 | 4.9 | 5.0 | 5.1 | 4.4 | guide |  |
| 70 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 0.7 | 0.9 | 0.7 | 0.7 | 1.2 | 0.8 | unvalued: unmodelled use |  |
| 74 | Ankh of Life (1713) | 0.2 |  |  |  | 0.2 | 0.1 | 0.2 | 0.1 | -0.0 | 0.1 | 0.2 | unvalued: unmodelled use |  |
| 76 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 599 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 392.8 |  |  | 392.8 | 392.8 | 392.8 | 392.8 | 392.8 | 392.8 | 392.8 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 43.1 |  | 128.2 |  | 171.3 | 161.7 | 171.3 | 162.0 | 164.2 | 166.8 | 165.2 | top |  |
| 3 | Greenhammer (279261) | 21.6 |  | 122.4 |  | 144.0 | 168.3 | 144.0 | 140.7 | 141.1 | 141.5 | 140.3 | top, guide |  |
| 4 | Bandalar's Grasp (278209) | 49.3 |  | 86.2 |  | 135.5 | 167.4 | 135.5 | 132.7 | 132.3 | 133.5 | 133.7 | top |  |
| 5 | Deepscar Knucklebreaker (278555) | 15.3 |  | 146.9 |  | 162.2 | 161.0 | 162.2 | 159.3 | 159.8 | 160.8 | 160.2 | top |  |
| 6 | Amalgamation Splitter (280207) | 25.7 |  | 136.1 |  | 161.8 | 159.5 | 161.8 | 159.4 | 159.1 | 161.0 | 157.9 | top |  |
| 7 | Dreadmire Hatchet (278227) | 13.1 |  | 147.9 |  | 161.1 | 161.6 | 161.1 | 158.9 | 159.6 | 159.0 | 158.8 | top |  |
| 8 | Deathbringer (17068) | 0.0 | 9.7 | 151.2 |  | 160.9 | 160.9 | 160.9 | 160.9 | 160.9 | 160.9 | 160.9 | top |  |
| 9 | Eskhandar's Right Claw (18203) | 0.0 | 18.9 | 129.5 | 3.8 | 152.2 | 152.2 | 152.2 | 152.2 | 152.2 | 152.2 | 152.2 | top |  |
| 10 | Ironfoe (11684) | 0.0 | 42.0 | 103.6 |  | 145.6 | 145.6 | 145.6 | 145.6 | 145.6 | 145.6 | 145.6 | top, guide |  |
| 11 | Beastbreaker (278222) | 11.2 |  | 130.0 |  | 141.3 | 141.6 | 141.3 | 139.2 | 139.8 | 139.2 | 139.8 | top |  |
| 12 | The Tangleclaw (278668) | 59.5 |  | 76.5 |  | 136.0 | 140.9 | 136.0 | 131.2 | 130.0 | 133.0 | 134.0 | top |  |
| 13 | Secare'alas, Edge of Shattering Skies (278461) | 8.1 | 5.6 | 82.0 |  | 95.7 | 128.9 | 95.7 | 93.4 | 94.1 | 93.3 | 94.0 | top |  |
| 14 | Riftbite (278665) | 0.0 |  | 128.3 |  | 128.3 | 128.3 | 128.3 | 128.3 | 128.3 | 128.3 | 128.3 | top |  |
| 15 | Bagh Nakh (250618) | 20.5 |  | 105.4 |  | 125.9 | 123.8 | 125.9 | 124.6 | 124.1 | 126.2 | 123.0 | top |  |
| 16 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 35.8 |  | 87.9 |  | 123.7 | 126.1 | 123.7 | 120.8 | 120.7 | 121.6 | 121.9 | top |  |
| 17 | Axe of the Deep Woods (811) | 0.0 | 19.3 | 103.3 |  | 122.6 | 122.6 | 122.6 | 122.6 | 122.6 | 122.6 | 122.6 | top |  |
| 18 | Matron's Call (278551) | 38.7 |  | 78.9 |  | 117.6 | 119.9 | 117.6 | 113.9 | 114.0 | 114.6 | 115.2 | top |  |
| 19 | Frostbite (19103) | 7.6 |  | 110.4 |  | 118.0 | 118.7 | 118.0 | 117.8 | 117.9 | 118.1 | 117.1 | top |  |
| 20 | Cinderedge Crescent (280029) | 19.4 |  | 99.3 |  | 118.7 | 117.4 | 118.7 | 114.4 | 115.3 | 115.7 | 115.5 | top |  |
| 21 | Darkspear Skirmisher's Bludgeon (272091) | 15.7 |  | 101.8 |  | 117.5 | 117.6 | 117.5 | 113.6 | 114.8 | 113.5 | 114.6 | top |  |
| 23 | Flurry Axe (871) | 0.0 | 51.3 | 63.0 |  | 114.3 | 114.3 | 114.3 | 114.3 | 114.3 | 114.3 | 114.3 | top |  |
| 40 | Hand of Edward the Odd (2243) | 46.5 | 1.4 | 54.2 |  | 102.1 | 105.7 | 102.1 | 100.2 | 99.1 | 101.6 | 101.2 | guide |  |
| 58 | Masterwork Stormhammer (12794) | 0.0 | 7.8 | 85.3 |  | 93.1 | 93.1 | 93.1 | 93.1 | 93.1 | 93.1 | 93.1 | guide |  |
| 72 | Demonfork (12621) | 0.0 |  | 86.9 |  | 86.9 | 86.9 | 86.9 | 86.9 | 86.9 | 86.9 | 86.9 | unvalued: unmodelled chance on hit |  |
| 82 | Hurd Smasher (13198) | 0.0 |  | 79.0 |  | 79.0 | 79.0 | 79.0 | 79.0 | 79.0 | 79.0 | 79.0 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17733) | 11.2 |  | 61.4 |  | 72.5 | 72.4 | 72.5 | 69.3 | 70.3 | 69.2 | 70.2 | unvalued: unmodelled chance on hit |  |
| 98 | Serenity (12781) | 0.0 |  | 70.9 |  | 70.9 | 70.9 | 70.9 | 70.9 | 70.9 | 70.9 | 70.9 | unvalued: unmodelled chance on hit |  |
| 104 | Fist of the Damned (10804) | 1.9 |  | 64.5 |  | 66.4 | 66.1 | 66.4 | 67.4 | 66.3 | 68.1 | 66.3 | unvalued: unmodelled chance on hit |  |
| 115 | Fist of Stone (17943) | 2.6 |  | 62.3 |  | 64.9 | 64.7 | 64.9 | 64.4 | 64.5 | 63.9 | 64.3 | unvalued: unmodelled chance on hit |  |
| 148 | Keris of Zul'Serak (12582) | 0.0 | 3.0 | 31.5 |  | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | guide |  |
| 157 | Julie's Dagger (6660) | 0.0 |  | 27.4 |  | 27.4 | 27.4 | 27.4 | 27.4 | 27.4 | 27.4 | 27.4 | unvalued: unmodelled chance on hit |  |
| 163 | Enchanted Azsharite Felbane Dagger (10697) | 4.2 |  | 16.7 |  | 20.9 | 21.2 | 20.9 | 20.8 | 20.8 | 20.9 | 20.9 | unvalued: unmodelled use |  |

## offhand (47 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 200.9 |  |  |  | 200.9 | 213.1 | 200.9 | 164.8 | 173.0 | 142.7 | 172.8 | top, top shield | yes |
| 2 | Bulwark of Lost Seasons (278216) | 196.5 |  |  |  | 196.5 | 180.9 | 196.5 | 164.6 | 169.0 | 144.8 | 167.8 | top, top shield |  |
| 3 | Evergreen Shield (279262) | 195.7 |  |  |  | 195.7 | 179.6 | 195.7 | 158.4 | 166.9 | 139.9 | 166.4 | top, top shield, guide |  |
| 4 | Barrow Bastion (278992) | 194.9 |  |  |  | 194.9 | 177.6 | 194.9 | 169.9 | 166.3 | 151.4 | 169.1 | top, top shield, current |  |
| 5 | Observer's Shield (18485) | 153.1 |  |  |  | 153.1 | 167.7 | 153.1 | 124.9 | 131.3 | 107.5 | 131.2 | top, top shield |  |
| 6 | The Immovable Object (19321) | 167.2 |  |  |  | 167.2 | 154.6 | 167.2 | 136.3 | 144.7 | 122.4 | 150.0 | top, top shield |  |
| 7 | Sacred Protector (16998) | 161.2 |  |  |  | 161.2 | 149.9 | 161.2 | 130.6 | 137.9 | 112.8 | 137.6 | top, top shield |  |
| 8 | Draconian Deflector (12602) | 159.7 |  |  |  | 159.7 | 146.5 | 159.7 | 136.5 | 137.8 | 122.0 | 137.2 | top, top shield |  |
| 9 | Rattlecage Buckler (14528) | 158.7 |  |  |  | 158.7 | 148.3 | 158.7 | 131.4 | 136.5 | 113.1 | 136.9 | top, top shield |  |
| 10 | Skullflame Shield (1168) | 153.2 | 5.4 |  |  | 158.7 | 147.3 | 158.7 | 133.0 | 137.3 | 112.4 | 136.9 | top, top shield, guide |  |
| 11 | Draconian Aegis of the Legion (22336) | 158.1 |  |  |  | 158.1 | 147.2 | 158.1 | 129.8 | 136.5 | 111.8 | 136.1 | top, top shield |  |
| 12 | Darrowshire Strongguard (14002) | 156.6 |  |  |  | 156.6 | 144.1 | 156.6 | 130.6 | 134.7 | 114.6 | 134.2 | top |  |
| 13 | Triumphant Shield of the Monkey (15687, suffix 614) | 155.5 |  |  |  | 155.5 | 143.0 | 155.5 | 128.6 | 134.4 | 113.5 | 133.3 | top |  |
| 14 | Dreadguard's Protector (18756) | 155.1 |  |  |  | 155.1 | 144.5 | 155.1 | 127.7 | 134.4 | 110.1 | 132.7 | top |  |
| 15 | Raptorscale Bulwark (280014) | 154.8 |  |  |  | 154.8 | 143.4 | 154.8 | 133.3 | 134.5 | 115.7 | 135.0 | top |  |
| 16 | Masterwork Shield of Blocking (10271, suffix 1678) | 144.4 |  |  |  | 144.4 | 123.9 | 144.4 | 135.0 | 115.6 | 117.9 | 118.4 | top, top shield |  |
| 16 | Masterwork Shield of the Monkey (10271, suffix 612) | 154.4 |  |  |  | 154.4 | 142.0 | 154.4 | 127.8 | 133.6 | 112.8 | 132.5 | top |  |
| 17 | Hyperion Shield of Blocking (10367, suffix 1678) | 144.4 |  |  |  | 144.4 | 123.9 | 144.4 | 135.0 | 115.6 | 117.9 | 118.4 | top, top shield |  |
| 17 | Hyperion Shield of the Monkey (10367, suffix 612) | 154.4 |  |  |  | 154.4 | 142.0 | 154.4 | 127.8 | 133.6 | 112.8 | 132.5 | top |  |
| 18 | Exalted Shield of Blocking (14982, suffix 1678) | 144.4 |  |  |  | 144.4 | 123.9 | 144.4 | 135.0 | 115.6 | 117.9 | 118.4 | top, top shield |  |
| 18 | Exalted Shield of the Monkey (14982, suffix 612) | 154.4 |  |  |  | 154.4 | 142.0 | 154.4 | 127.8 | 133.6 | 112.8 | 132.5 | top |  |
| 19 | Crest of Supremacy (10835) | 153.8 |  |  |  | 153.8 | 142.1 | 153.8 | 130.4 | 133.3 | 116.9 | 132.1 | top, top shield |  |
| 20 | Avalanchion's Stony Hide (18673) | 153.2 |  |  |  | 153.2 | 142.0 | 153.2 | 124.2 | 131.8 | 109.5 | 134.1 | top |  |
| 21 | Antique Bulwark (281637) | 153.2 |  |  |  | 153.2 | 141.2 | 153.2 | 129.2 | 131.7 | 114.9 | 130.7 | top |  |
| 23 | Mercurial Guard of Blocking (10158, suffix 1678) | 142.5 |  |  |  | 142.5 | 122.1 | 142.5 | 133.4 | 113.9 | 116.4 | 116.6 | top, top shield |  |
| 23 | Mercurial Guard of the Monkey (10158, suffix 612) | 152.5 |  |  |  | 152.5 | 140.3 | 152.5 | 126.2 | 131.9 | 111.3 | 130.7 | top |  |
| 24 | Intricately Runed Shield (18696) | 152.4 |  |  |  | 152.4 | 141.1 | 152.4 | 125.3 | 132.6 | 112.8 | 137.9 | top, top shield |  |
| 29 | Bloodfur Bulwark (280063) | 150.8 |  |  |  | 150.8 | 134.4 | 150.8 | 130.9 | 125.5 | 116.5 | 130.4 | top |  |
| 42 | Barrier Shield (18499) | 145.2 |  |  |  | 145.2 | 128.5 | 145.2 | 127.7 | 121.8 | 114.8 | 128.9 | top |  |
| 92 | Skull of Burning Shadows (13524) | 3.4 |  |  |  | 3.4 | 29.7 | 3.4 | 5.1 | 3.0 | 3.9 | 3.5 | top held |  |
| 93 | Despair's End (278405) | 26.7 |  |  |  | 26.7 | 27.2 | 26.7 | 21.4 | 22.5 | 21.8 | 23.0 | top held |  |
| 94 | Scepter of Interminable Focus (22329) | 16.3 |  |  |  | 16.3 | 26.1 | 16.3 | 13.1 | 13.0 | 16.3 | 14.2 | top held |  |
| 95 | Tome of Knowledge (13385) | 25.7 |  |  |  | 25.7 | 24.9 | 25.7 | 22.9 | 23.0 | 24.3 | 22.2 | top held |  |
| 96 | Ancient Cornerstone Grimoire (17067) | 24.6 |  |  |  | 24.6 | 25.6 | 24.6 | 21.2 | 21.4 | 21.8 | 22.4 | top held, unvalued: unmodelled use |  |
| 97 | Cloud Stone (17737) | 5.6 |  |  |  | 5.6 | 25.4 | 5.6 | 4.6 | 3.6 | 4.3 | 4.6 | top held |  |
| 98 | Tome of the Darkspear Prophecy (272087) | 24.3 |  |  |  | 24.3 | 24.6 | 24.3 | 18.9 | 20.2 | 18.9 | 20.4 | top held |  |
| 99 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 24.2 |  |  |  | 24.2 | 22.4 | 24.2 | 21.1 | 21.3 | 22.3 | 20.2 | top held |  |
| 100 | Master's Rod of the Monkey (15942, suffix 614) | 24.2 |  |  |  | 24.2 | 22.4 | 24.2 | 21.1 | 21.3 | 22.3 | 20.2 | top held |  |
| 101 | Eternal Rod of the Monkey (15989, suffix 614) | 24.2 |  |  |  | 24.2 | 22.4 | 24.2 | 21.1 | 21.3 | 22.3 | 20.2 | top held |  |
| 102 | Elegant Scepter of the Monkey (15940, suffix 611) | 22.0 |  |  |  | 22.0 | 20.3 | 22.0 | 19.2 | 19.3 | 20.3 | 18.4 | top held |  |
| 103 | Bonecaster's Star of the Monkey (15986, suffix 611) | 22.0 |  |  |  | 22.0 | 20.3 | 22.0 | 19.2 | 19.3 | 20.3 | 18.4 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 22.0 |  |  |  | 22.0 | 20.3 | 22.0 | 19.2 | 19.3 | 20.3 | 18.4 | top held |  |
| 105 | Resplendent Orb of the Monkey (15988, suffix 611) | 22.0 |  |  |  | 22.0 | 20.3 | 22.0 | 19.2 | 19.3 | 20.3 | 18.4 | top held |  |
| 123 | Book of the Dead (13353) | 15.9 |  |  |  | 15.9 | 16.1 | 15.9 | 12.6 | 13.0 | 13.1 | 13.8 | unvalued: unmodelled use |  |
| 136 | Furbolg Medicine Pouch (16768) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | 7.2 | 8.1 | 7.0 | 7.9 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 2.7 |  |  |  | 2.7 | 2.9 | 2.7 | 2.6 | 2.5 | 2.7 | 2.7 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -15.0 |  |  |  | -15.0 | -12.7 | -15.0 | -15.6 | -14.7 | -17.2 | -13.0 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 11.3 |  |  | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

