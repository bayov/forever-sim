# Shortlist: shaman_warden_max_survival

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a7f88bd64ff491817467`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.7% (above 8% hit), Defense 360.0 (below 440 Defense), miss+dodge+parry+block 60.3% (below uncrushable).

Final set: hit 9.5% (above 8% hit), Defense 374.0 (below 440 Defense), miss+dodge+parry+block 64.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 13.2713, Parry 12.9488, Dodge 11.4971, Crit 5.4638, Hit 5.2763, SpellHaste -2.0467
- below 8% hit: Expertise 22.3834, Hit 20.9202, Dodge 16.4885, Parry 16.2012, Crit 6.2705, MeleeHaste 5.0603
- above 8% hit: Expertise 12.0453, Parry 11.7640, Dodge 11.2216, Crit 5.8183, Hit 5.0635, Defense 1.9019
- below 440 Defense: Expertise 17.3175, Dodge 16.2720, Parry 15.9774, Hit 6.0244, MeleeHaste 4.9098, Crit 4.8716
- above 440 Defense: Expertise 17.6303, Parry 10.1400, Dodge 9.7480, MeleeHaste 5.4963, Crit 5.2228, Hit 5.1901
- below uncrushable: Parry 21.6672, Dodge 20.8062, Expertise 18.1991, Block 9.4109, Crit 7.3867, Hit 5.3445
- above uncrushable: Expertise 15.8027, Parry 11.4580, Dodge 10.2498, Crit 6.9816, Hit 5.2763, MeleeHaste 4.9836

## head (38 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 84.2 |  |  |  | 84.2 | 122.2 | 81.8 | 104.7 | 88.9 | 105.0 | 84.2 | top | yes |
| 2 | Mask of Festering Madness (278237) | 64.8 |  |  |  | 64.8 | 97.0 | 63.9 | 80.4 | 68.1 | 79.2 | 61.2 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 75.8 |  |  |  | 75.8 | 96.5 | 74.5 | 90.2 | 81.8 | 95.8 | 79.9 | top |  |
| 4 | Roostkeeper's Visage (278273) | 83.3 |  |  |  | 83.3 | 94.0 | 81.2 | 91.4 | 78.7 | 91.2 | 74.4 | top |  |
| 5 | Howling Peak Helm (279515) | 74.0 |  |  |  | 74.0 | 89.5 | 71.5 | 91.7 | 78.5 | 92.2 | 75.7 | top |  |
| 6 | Spiritcaller Headdress (280963) | 68.5 |  |  | 3.5 | 72.0 | 92.2 | 70.4 | 81.8 | 75.8 | 68.3 | 69.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Starsong Circlet (278457) | 59.2 |  |  |  | 59.2 | 90.5 | 57.5 | 67.2 | 63.0 | 55.4 | 56.6 | top |  |
| 8 | Mask of the Dreadmother (278936) | 76.7 |  |  |  | 76.7 | 85.1 | 75.5 | 86.3 | 70.3 | 89.2 | 66.0 | top |  |
| 9 | Helm of the Murkwatch (278417) | 64.8 |  |  |  | 64.8 | 88.5 | 62.6 | 73.7 | 67.8 | 65.0 | 67.0 | top |  |
| 10 | Spiritcaller Crown (280957) | 75.0 |  |  | 1.7 | 76.7 | 87.8 | 74.1 | 86.8 | 81.6 | 80.5 | 80.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Helm of Narv (2245) | 71.5 |  |  |  | 71.5 | 84.2 | 70.6 | 86.4 | 75.4 | 80.8 | 68.9 | top, current |  |
| 12 | Mask of the Unforgiven (13404) | 49.0 |  |  |  | 49.0 | 83.0 | 48.3 | 52.6 | 44.2 | 53.6 | 44.3 | top |  |
| 13 | Outlaw's Collar (279253) | 68.5 |  |  |  | 68.5 | 82.4 | 68.1 | 81.8 | 72.3 | 82.3 | 67.8 | top |  |
| 14 | Beaststalker's Cap (16677) | 63.1 |  |  | 3.9 | 67.0 | 79.5 | 65.2 | 81.7 | 71.0 | 79.8 | 67.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Black Dragonscale Helm (252605) | 60.2 |  |  |  | 60.2 | 72.1 | 57.3 | 72.7 | 63.1 | 79.8 | 68.2 | top |  |
| 16 | Dinofrill Casque (280019) | 64.9 |  |  |  | 64.9 | 77.5 | 64.4 | 77.8 | 68.2 | 76.3 | 64.3 | top, guide |  |
| 17 | Helmet of Ten Storms (16947) | 68.7 |  |  |  | 68.7 | 74.3 | 66.5 | 77.4 | 71.9 | 68.8 | 71.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Backwood Helm (18421) | 60.5 |  |  |  | 60.5 | 72.8 | 59.3 | 73.3 | 63.7 | 75.0 | 62.4 | top, guide |  |
| 19 | Warbear Helm (252485) | 60.5 |  |  |  | 60.5 | 70.1 | 59.8 | 71.8 | 63.8 | 67.0 | 58.6 | top |  |
| 20 | Shapeshifter's Helm (270117) | 54.9 |  |  |  | 54.9 | 63.7 | 53.1 | 64.5 | 51.3 | 70.5 | 49.2 | top |  |
| 21 | Savage Gladiator Helm (11729) | 57.2 |  |  | 1.8 | 59.0 | 68.5 | 58.2 | 70.4 | 62.0 | 65.2 | 57.3 | top, guide |  |
| 22 | Tattered Leather Hood (18698) | 47.3 |  |  |  | 47.3 | 70.4 | 46.5 | 56.9 | 50.1 | 51.8 | 45.4 | top |  |
| 23 | Phantomspeaker Mask (278450) | 61.8 |  |  |  | 61.8 | 67.5 | 59.6 | 69.3 | 64.6 | 64.9 | 67.0 | top |  |
| 24 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 55.0 |  |  |  | 55.0 | 67.0 | 54.3 | 68.5 | 58.4 | 66.2 | 53.1 | top |  |
| 25 | Face of The Five Thunders (227021) | 59.1 |  |  | 3.8 | 62.9 | 66.8 | 61.3 | 67.9 | 63.7 | 65.5 | 67.5 | top |  |
| 26 | Dreamcaller's Visage (278206) | 61.7 |  |  |  | 61.7 | 64.3 | 59.2 | 67.2 | 61.8 | 59.7 | 63.0 | top |  |
| 27 | Spiritcaller Helmet (280951) | 59.6 |  |  | 0.8 | 60.5 | 63.2 | 57.7 | 66.8 | 61.2 | 59.4 | 62.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Shadowcraft Cap (16707) | 50.5 |  |  | 3.9 | 54.4 | 65.4 | 53.4 | 66.7 | 57.8 | 65.4 | 52.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Coif of The Five Thunders (227002) | 56.1 |  |  | 3.8 | 59.9 | 64.3 | 58.1 | 66.3 | 62.8 | 61.7 | 63.4 | top |  |
| 35 | Crown of The Five Thunders (227013) | 53.0 |  |  | 3.8 | 56.9 | 61.9 | 55.2 | 63.2 | 59.1 | 59.4 | 60.9 | set partner |  |
| 50 | Coif of Elements (16667) | 47.2 |  |  | 4.4 | 51.6 | 55.0 | 49.3 | 57.8 | 53.8 | 53.1 | 55.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defias Enforcer's Mask (287019) | 44.8 |  |  |  | 44.8 | 56.4 | 43.1 | 52.7 | 50.3 | 48.0 | 46.1 | unvalued: set not in the sim |  |
| 100 | Wildheart Cowl (16720) | 31.1 |  |  | 5.8 | 36.8 | 38.8 | 34.8 | 40.9 | 38.6 | 37.7 | 40.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mask (16698) | 32.1 |  |  | 4.4 | 36.5 | 38.2 | 34.4 | 40.2 | 38.8 | 37.0 | 40.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 27.9 |  |  | 4.4 | 32.4 | 33.5 | 30.0 | 35.3 | 34.1 | 34.2 | 37.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Crown (16693) | 29.0 |  |  | 4.4 | 33.4 | 35.0 | 31.1 | 37.0 | 35.5 | 34.1 | 37.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Twilight Cultist Cowl (20408) | 4.3 |  |  |  | 4.3 | 4.8 | 4.2 | 5.1 | 4.4 | 4.5 | 4.3 | unvalued: set not in the sim |  |
| 185 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 30.4 |  |  |  | 30.4 | 61.1 | 29.6 | 37.6 | 31.9 | 37.0 | 29.0 | top |  |
| 2 | Locket of Forbidden Love (279498) | 40.5 |  |  |  | 40.5 | 55.8 | 39.5 | 48.8 | 46.0 | 53.7 | 44.1 | top |  |
| 3 | Gorget of Remorse (278475) | 35.5 |  |  |  | 35.5 | 54.1 | 33.9 | 41.6 | 40.6 | 39.9 | 38.0 | top |  |
| 4 | Great Bear's Mark (278323) | 41.9 |  |  |  | 41.9 | 51.8 | 40.2 | 47.2 | 42.5 | 48.2 | 39.4 | top |  |
| 5 | Oath of Elune (278538) | 40.8 |  |  |  | 40.8 | 46.8 | 40.0 | 47.1 | 35.5 | 51.2 | 34.1 | top, current | yes |
| 6 | Talisman of Evasion (13177) | 30.9 |  |  |  | 30.9 | 38.6 | 30.2 | 38.0 | 24.2 | 48.5 | 23.8 | top, guide |  |
| 7 | Skywarden Pendant (278298) | 26.1 |  |  |  | 26.1 | 48.0 | 25.8 | 32.4 | 27.4 | 34.9 | 25.9 | top |  |
| 8 | Horn of Ve'han (275736) | 26.1 |  |  |  | 26.1 | 46.9 | 25.4 | 27.8 | 22.1 | 27.9 | 20.9 | top |  |
| 9 | Onyxia Tooth Pendant (18404) | 25.0 |  |  |  | 25.0 | 45.0 | 24.9 | 28.9 | 25.8 | 30.6 | 25.6 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 30.8 |  |  |  | 30.8 | 39.0 | 30.4 | 39.1 | 32.6 | 42.0 | 29.6 | top, guide |  |
| 11 | Evil Eye Pendant (18381) | 28.1 |  |  |  | 28.1 | 33.5 | 27.4 | 32.9 | 22.8 | 41.4 | 20.9 | top, guide |  |
| 12 | Star of Mystaria (12103) | 16.4 |  |  |  | 16.4 | 37.3 | 15.3 | 18.6 | 17.1 | 16.2 | 17.2 | top |  |
| 13 | Verek's Collar (11755) | 25.9 |  |  |  | 25.9 | 31.1 | 25.3 | 31.1 | 21.7 | 36.2 | 21.6 | top, guide |  |
| 14 | Prismatic Pendant of Eluding (12048, suffix 1772) | 20.1 |  |  |  | 20.1 | 28.7 | 19.7 | 28.3 | 19.1 | 35.1 | 18.4 | top |  |
| 14 | Prismatic Pendant of the Defender (12048, suffix 990423) | 21.0 |  |  |  | 21.0 | 21.8 | 20.6 | 22.1 | 18.3 | 22.1 | 16.6 | top |  |
| 14 | Prismatic Pendant of the Monkey (12048, suffix 612) | 20.0 |  |  |  | 20.0 | 25.3 | 19.6 | 25.5 | 21.6 | 26.0 | 18.8 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 17.9 |  |  |  | 17.9 | 34.9 | 17.4 | 20.6 | 19.1 | 16.7 | 17.1 | top |  |
| 16 | Pendant of Celerity (22340) | 14.9 |  |  |  | 14.9 | 34.5 | 14.5 | 19.4 | 15.6 | 21.2 | 14.3 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 17.4 |  |  |  | 17.4 | 33.5 | 16.6 | 19.3 | 18.2 | 17.5 | 18.6 | top |  |
| 18 | Jungle Necklace of Eluding (12046, suffix 1769) | 19.2 |  |  |  | 19.2 | 27.4 | 18.8 | 27.0 | 18.0 | 33.5 | 17.5 | top |  |
| 19 | King's Covenant (278495) | 16.4 |  |  |  | 16.4 | 33.2 | 15.8 | 17.1 | 16.6 | 16.9 | 17.6 | top |  |
| 20 | Scout's Medallion (19534) | 23.9 |  |  |  | 23.9 | 30.8 | 23.4 | 30.9 | 25.7 | 32.4 | 22.4 | top |  |
| 21 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 18.2 |  |  |  | 18.2 | 26.0 | 17.9 | 25.6 | 17.0 | 31.9 | 16.6 | top |  |
| 22 | Swamp Pendant of Eluding (12045, suffix 1767) | 18.2 |  |  |  | 18.2 | 26.0 | 17.9 | 25.6 | 17.0 | 31.9 | 16.6 | top |  |
| 23 | Beads of Ogre Might (22150) | 15.2 |  |  |  | 15.2 | 31.2 | 14.9 | 16.6 | 15.2 | 14.4 | 14.8 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 26.1 |  |  |  | 26.1 | 25.9 | 25.5 | 25.9 | 17.4 | 30.9 | 16.6 | top |  |
| 25 | Arctic Pendant of Eluding (12044, suffix 1764) | 17.2 |  |  |  | 17.2 | 24.6 | 16.9 | 24.3 | 15.9 | 30.4 | 15.7 | top |  |
| 28 | Obsidian Pendant of Eluding (12035, suffix 1760) | 16.3 |  |  |  | 16.3 | 23.3 | 15.9 | 22.9 | 14.9 | 28.8 | 14.8 | top |  |
| 29 | Granite Necklace of Eluding (12036, suffix 1760) | 16.3 |  |  |  | 16.3 | 23.3 | 15.9 | 22.9 | 14.9 | 28.8 | 14.8 | top |  |
| 30 | Artifact Seeker's Pendant (277202) | 23.7 |  |  |  | 23.7 | 27.9 | 23.4 | 28.4 | 25.1 | 27.6 | 22.8 | top |  |
| 31 | Whisperchain Amulet (278453) | 26.1 |  |  |  | 26.1 | 27.6 | 26.2 | 27.8 | 27.1 | 23.6 | 24.1 | top |  |
| 33 | Shockseed Amulet (278546) | 25.2 |  |  |  | 25.2 | 27.2 | 25.4 | 27.2 | 27.1 | 23.8 | 23.6 | top |  |
| 39 | Woven Ivy Necklace (19159) | 19.9 |  |  |  | 19.9 | 24.3 | 19.6 | 24.6 | 21.2 | 24.8 | 19.1 | top |  |
| 40 | Mark of Captivity (287024) | 22.2 |  |  |  | 22.2 | 22.6 | 21.9 | 22.9 | 18.2 | 23.9 | 17.0 | top |  |
| 41 | Eskhandar's Collar (18205) | 19.9 |  |  | 2.0 | 21.9 | 23.5 | 22.1 | 22.6 | 22.1 | 22.5 | 22.6 | top |  |
| 42 | Umbrinoth's Heart (278913) | 20.6 |  |  |  | 20.6 | 21.5 | 19.4 | 22.6 | 22.0 | 19.9 | 21.6 | top |  |
| 43 | Lady Maye's Pendant (14558) | 19.4 |  |  |  | 19.4 | 20.1 | 17.9 | 21.1 | 20.8 | 20.1 | 22.4 | top |  |
| 45 | Riptide Pendant (278933) | 20.2 |  |  |  | 20.2 | 21.6 | 20.4 | 20.6 | 20.2 | 21.4 | 21.8 | top |  |
| 80 | Lei of Lilies (1315) | 10.5 |  |  |  | 10.5 | 11.5 | 10.1 | 12.3 | 11.7 | 9.2 | 9.9 | unvalued: unmodelled use |  |

## shoulder (41 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 66.0 |  |  |  | 66.0 | 95.2 | 64.0 | 80.8 | 69.5 | 79.2 | 67.3 | top |  |
| 2 | Spiritcaller Spaulders (280956) | 68.0 |  |  | 1.7 | 69.7 | 83.2 | 67.0 | 80.2 | 75.7 | 75.5 | 74.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 3 | Darkspear Epaulets (272106) | 63.9 |  |  |  | 63.9 | 79.5 | 63.5 | 79.2 | 67.0 | 82.8 | 63.5 | top, guide | yes |
| 4 | Defiler's Chain Pauldrons (20158) | 63.2 |  |  | 2.8 | 66.0 | 78.3 | 63.9 | 80.4 | 69.8 | 79.5 | 67.2 | top, current |  |
| 5 | Pauldrons of the Hollow God (278431) | 52.8 |  |  |  | 52.8 | 79.7 | 50.5 | 59.8 | 54.5 | 54.9 | 56.6 | top |  |
| 6 | Mantle of the Greatstag (278212) | 68.2 |  |  |  | 68.2 | 75.0 | 67.0 | 76.0 | 60.6 | 79.6 | 56.6 | top |  |
| 7 | Skullforged Pauldrons (278925) | 61.7 |  |  |  | 61.7 | 74.5 | 59.5 | 76.5 | 65.2 | 77.5 | 64.0 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 48.7 |  |  |  | 48.7 | 73.9 | 47.9 | 60.1 | 51.0 | 58.8 | 46.7 | top |  |
| 9 | Darkspear Pauldrons (272105) | 52.8 |  |  |  | 52.8 | 66.8 | 52.4 | 66.0 | 55.6 | 71.2 | 52.2 | top |  |
| 10 | Defiler's Mail Pauldrons (20203) | 59.0 |  |  | 2.8 | 61.7 | 68.5 | 59.4 | 70.8 | 63.0 | 68.2 | 64.0 | top |  |
| 11 | Defiler's Leather Shoulders (20194) | 55.0 |  |  | 2.8 | 57.8 | 68.5 | 57.1 | 69.8 | 60.3 | 68.2 | 56.0 | top |  |
| 12 | Spaulders of The Five Thunders (227019) | 52.5 |  |  | 3.8 | 56.4 | 68.7 | 54.0 | 65.5 | 62.0 | 62.2 | 60.9 | top |  |
| 13 | Pauldrons of The Five Thunders (227003) | 45.2 |  |  | 3.8 | 49.0 | 68.0 | 47.6 | 55.1 | 50.6 | 50.0 | 50.9 | top |  |
| 14 | Twin Fang Mantle (278660) | 51.4 |  |  |  | 51.4 | 67.1 | 49.9 | 61.0 | 53.5 | 60.5 | 52.5 | top |  |
| 15 | Auroral Epaulets (278607) | 32.9 |  |  |  | 32.9 | 66.7 | 31.6 | 36.3 | 33.2 | 34.2 | 34.9 | top |  |
| 16 | Defiler's Lizardhide Shoulders (20175) | 53.4 |  |  | 2.4 | 55.7 | 63.9 | 54.2 | 65.8 | 58.1 | 63.4 | 56.5 | top |  |
| 17 | Spiritcaller Mantle (280962) | 55.8 |  |  | 3.5 | 59.4 | 64.0 | 58.0 | 65.4 | 61.0 | 61.8 | 63.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Stratholme Militia Shoulderguard (18742) | 49.8 |  |  |  | 49.8 | 61.8 | 48.6 | 62.9 | 52.6 | 64.2 | 49.4 | top |  |
| 19 | Deepburn Mantle (278946) | 37.7 |  |  |  | 37.7 | 63.4 | 37.5 | 40.5 | 38.4 | 38.8 | 38.6 | top |  |
| 20 | Bone Golem Shoulders (18686) | 49.5 |  |  |  | 49.5 | 60.3 | 48.0 | 61.7 | 52.3 | 62.6 | 50.4 | top, guide |  |
| 21 | Skyhowl Spaulder (278959) | 43.8 |  |  |  | 43.8 | 62.0 | 42.6 | 50.0 | 46.1 | 42.1 | 42.2 | top |  |
| 22 | Savage Gladiator Shoulders (277117) | 41.1 |  |  | 1.8 | 42.9 | 62.0 | 42.2 | 48.8 | 44.0 | 42.5 | 42.5 | top |  |
| 23 | Beaststalker's Mantle (16679) | 47.5 |  |  | 3.9 | 51.5 | 59.9 | 50.2 | 61.8 | 54.4 | 58.2 | 51.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Gravesilk Mantle (278942) | 53.2 |  |  |  | 53.2 | 56.5 | 51.1 | 59.2 | 54.3 | 52.8 | 55.1 | top |  |
| 27 | Golem Fitted Pauldrons (22212) | 47.5 |  |  |  | 47.5 | 56.5 | 46.5 | 58.1 | 50.4 | 55.6 | 47.2 | top |  |
| 28 | Spiritcaller Epaulets (280944) | 50.0 |  |  | 0.8 | 50.9 | 54.9 | 49.0 | 58.0 | 53.1 | 51.1 | 53.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Spiritcaller Spaulders (273934) | 49.8 |  |  | 1.7 | 51.5 | 55.0 | 50.3 | 57.4 | 52.9 | 51.4 | 52.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 30 | Demondash Spaulders (18320) | 47.0 |  |  |  | 47.0 | 56.0 | 46.4 | 57.3 | 49.2 | 55.5 | 46.0 | top |  |
| 31 | Spiritcaller Mantle (276540) | 48.5 |  |  | 3.5 | 52.0 | 56.1 | 51.0 | 57.1 | 53.4 | 54.2 | 55.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Shadowcraft Spaulders (16708) | 39.3 |  |  | 3.9 | 43.2 | 57.1 | 42.6 | 54.5 | 45.7 | 56.8 | 41.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Darkspear Shoulderguards (272958) | 46.8 |  |  |  | 46.8 | 50.4 | 44.5 | 53.0 | 49.0 | 49.0 | 51.5 | top |  |
| 45 | Pauldrons of Elements (16669) | 40.2 |  |  | 4.4 | 44.6 | 48.2 | 43.1 | 51.0 | 47.2 | 44.0 | 45.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (273938) | 43.4 |  |  | 0.8 | 44.2 | 47.8 | 42.6 | 50.5 | 46.2 | 44.5 | 46.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Stormshroud Shoulders (15058) | 36.9 |  |  | 2.2 | 39.0 | 47.1 | 38.9 | 46.5 | 38.1 | 49.5 | 38.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Mantle of The Five Thunders (227011) | 38.8 |  |  | 3.8 | 42.5 | 46.2 | 41.0 | 48.5 | 44.5 | 43.2 | 44.5 | set partner |  |
| 93 | Wildheart Spaulders (16718) | 26.4 |  |  | 5.8 | 32.2 | 34.0 | 30.6 | 35.7 | 33.9 | 33.1 | 35.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Mantle (16701) | 26.1 |  |  | 4.4 | 30.6 | 32.2 | 29.2 | 33.5 | 32.2 | 30.7 | 32.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defias Enforcer's Shoulderpads (276741) | 26.7 |  |  |  | 26.7 | 29.0 | 26.6 | 29.2 | 27.2 | 26.6 | 26.8 | unvalued: set not in the sim |  |
| 120 | Magister's Mantle (16689) | 20.1 |  |  | 4.4 | 24.4 | 25.3 | 22.8 | 26.6 | 25.7 | 25.9 | 28.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Devout Mantle (16695) | 17.4 |  |  | 4.4 | 21.8 | 22.6 | 20.0 | 23.9 | 23.1 | 23.2 | 25.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 4.0 |  |  |  | 4.0 | 4.5 | 3.9 | 4.7 | 4.0 | 4.2 | 4.0 | unvalued: set not in the sim |  |

## back (33 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 51.1 |  |  |  | 51.1 | 66.3 | 48.6 | 58.6 | 52.2 | 62.2 | 48.6 | top | yes |
| 2 | Omenfur Pelt (278962) | 37.0 |  |  |  | 37.0 | 65.8 | 36.2 | 46.8 | 39.0 | 47.6 | 35.5 | top |  |
| 3 | Shifting Cloak (18511) | 38.6 |  |  |  | 38.6 | 51.6 | 37.9 | 51.5 | 38.9 | 58.1 | 36.0 | top, current |  |
| 4 | Regent's Veil (278550) | 38.6 |  |  |  | 38.6 | 56.1 | 37.9 | 42.2 | 36.4 | 39.2 | 34.0 | top |  |
| 5 | Cloak of the Unerring (278412) | 32.0 |  |  |  | 32.0 | 51.6 | 31.5 | 37.4 | 33.0 | 35.8 | 31.6 | top |  |
| 6 | Astral Veil (278539) | 28.2 |  |  |  | 28.2 | 46.5 | 27.1 | 31.1 | 29.3 | 28.3 | 29.6 | top |  |
| 7 | Eskhandar's Pelt (18204) | 25.8 |  |  | 2.0 | 27.8 | 45.5 | 27.8 | 29.8 | 28.1 | 28.9 | 28.8 | top |  |
| 8 | Stalwart Cloak (272415) | 27.1 |  |  |  | 27.1 | 45.1 | 26.6 | 31.3 | 28.2 | 26.2 | 26.3 | top |  |
| 9 | Decayer's Drape (278270) | 25.9 |  |  |  | 25.9 | 42.8 | 25.6 | 29.8 | 28.2 | 21.8 | 21.6 | top |  |
| 10 | Phantom Commander Cloak (278259) | 27.0 |  |  |  | 27.0 | 36.5 | 26.6 | 36.2 | 28.6 | 41.6 | 25.8 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 32.5 |  |  |  | 32.5 | 38.0 | 31.3 | 38.9 | 34.2 | 39.5 | 33.7 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 26.9 |  |  |  | 26.9 | 34.5 | 26.5 | 34.8 | 28.9 | 36.4 | 25.6 | top |  |
| 13 | Howler's Furs (272414) | 19.9 |  |  |  | 19.9 | 36.2 | 19.5 | 21.9 | 19.9 | 19.1 | 19.4 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 29.5 |  |  |  | 29.5 | 34.6 | 29.1 | 35.5 | 31.1 | 33.6 | 28.6 | top, guide |  |
| 15 | Redoubt Cloak (18495) | 30.9 |  |  |  | 30.9 | 32.1 | 30.2 | 32.6 | 25.6 | 33.5 | 23.6 | top, guide |  |
| 16 | Arcanoweave Cloak (272411) | 16.2 |  |  |  | 16.2 | 32.0 | 15.4 | 17.6 | 16.4 | 17.1 | 17.8 | top |  |
| 17 | Predator's Shroud (287044) | 26.3 |  |  |  | 26.3 | 31.4 | 25.9 | 32.0 | 27.9 | 30.8 | 25.0 | top |  |
| 18 | The Emperor's New Cape (11930) | 25.7 |  |  |  | 25.7 | 30.8 | 25.3 | 31.4 | 27.6 | 29.4 | 24.3 | top, guide |  |
| 19 | Cloak of the Tidemistress (276737) | 21.5 |  |  |  | 21.5 | 31.4 | 21.1 | 24.9 | 22.6 | 20.6 | 20.8 | top |  |
| 20 | Blisterbane Wrap (12552) | 23.1 |  |  |  | 23.1 | 29.4 | 22.8 | 30.0 | 24.6 | 30.5 | 20.5 | top |  |
| 21 | Cape of the Black Baron (13340) | 20.2 |  |  |  | 20.2 | 26.4 | 20.0 | 26.2 | 21.1 | 29.7 | 19.5 | top |  |
| 22 | Pale Moon Cloak (18734) | 24.0 |  |  |  | 24.0 | 29.6 | 23.7 | 26.9 | 25.0 | 20.1 | 20.9 | top |  |
| 23 | Cloak of Wild Majesty (280205) | 21.9 |  |  |  | 21.9 | 25.6 | 21.0 | 28.2 | 28.8 | 24.3 | 27.4 | top |  |
| 24 | Drape of the Black Thorn (278215) | 25.9 |  |  |  | 25.9 | 28.1 | 26.1 | 27.6 | 26.4 | 26.6 | 26.6 | top |  |
| 25 | Bloodmoon Cloak (12967) | 25.3 |  |  |  | 25.3 | 27.1 | 24.9 | 27.9 | 23.8 | 25.5 | 21.6 | top |  |
| 26 | Cloak of Warding (18413) | 24.3 |  |  |  | 24.3 | 25.9 | 23.9 | 26.4 | 20.0 | 27.8 | 19.9 | top |  |
| 27 | Master's Cloak of the Monkey (10249, suffix 611) | 21.7 |  |  |  | 21.7 | 26.9 | 21.4 | 27.4 | 23.2 | 27.2 | 20.6 | top |  |
| 28 | Masterwork Cape of the Monkey (10267, suffix 611) | 21.7 |  |  |  | 21.7 | 26.9 | 21.4 | 27.4 | 23.2 | 27.2 | 20.6 | top |  |
| 29 | Supreme Cape of the Monkey (15437, suffix 611) | 21.7 |  |  |  | 21.7 | 26.9 | 21.4 | 27.4 | 23.2 | 27.2 | 20.6 | top |  |
| 31 | Sapphiron Drape (17078) | 24.6 |  |  |  | 24.6 | 26.1 | 23.9 | 26.5 | 25.5 | 25.8 | 27.0 | top |  |
| 33 | Cloak of Earth and Sky (279270) | 23.8 |  |  |  | 23.8 | 25.4 | 23.2 | 26.9 | 25.4 | 21.9 | 22.8 | top |  |
| 35 | Fel Cape (279269) | 23.9 |  |  |  | 23.9 | 26.7 | 24.1 | 26.2 | 25.1 | 24.6 | 24.6 | top |  |
| 37 | Chromatic Cloak (18509) | 24.5 |  |  |  | 24.5 | 26.1 | 24.6 | 26.6 | 25.5 | 21.9 | 22.2 | top |  |

## chest (35 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 75.5 |  |  |  | 75.5 | 133.9 | 73.0 | 98.5 | 83.3 | 105.8 | 76.5 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 90.3 |  |  |  | 90.3 | 108.2 | 88.5 | 108.8 | 94.8 | 111.5 | 93.8 | top | yes |
| 3 | Tunic of the Restless (278449) | 75.0 |  |  |  | 75.0 | 111.1 | 73.8 | 93.8 | 79.4 | 90.5 | 69.7 | top |  |
| 4 | Wildfang Chainmail (278544) | 79.5 |  |  |  | 79.5 | 109.5 | 76.8 | 97.2 | 83.6 | 96.0 | 81.8 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 70.2 |  |  |  | 70.2 | 100.7 | 69.2 | 86.8 | 73.6 | 87.7 | 68.3 | top |  |
| 6 | Furbolg Rib Protector (280084) | 64.2 |  |  |  | 64.2 | 100.2 | 63.1 | 79.3 | 67.2 | 76.8 | 62.5 | top, guide |  |
| 7 | Onyxia Scale Breastplate (15141) | 81.8 |  |  |  | 81.8 | 94.5 | 80.0 | 96.3 | 84.8 | 94.8 | 85.3 | top, current |  |
| 8 | Blightbark Hauberk (278251) | 66.2 |  |  |  | 66.2 | 96.1 | 64.0 | 75.4 | 68.7 | 67.0 | 68.2 | top |  |
| 9 | Ritualforged Breastplate (280210) | 75.2 |  |  |  | 75.2 | 96.1 | 73.3 | 84.4 | 77.3 | 76.4 | 78.0 | top |  |
| 10 | Dreambound Husk (278429) | 80.7 |  |  |  | 80.7 | 88.0 | 79.5 | 89.0 | 71.5 | 94.7 | 69.2 | top |  |
| 11 | Vest of the Lightless Sky (278509) | 65.5 |  |  |  | 65.5 | 92.2 | 65.2 | 76.2 | 67.1 | 79.4 | 67.0 | top |  |
| 12 | Dawn Armor (252483) | 59.0 |  |  |  | 59.0 | 92.0 | 58.4 | 75.5 | 61.6 | 85.0 | 58.7 | top |  |
| 13 | Beaststalker's Tunic (16674) | 67.8 |  |  | 3.9 | 71.7 | 84.7 | 69.8 | 86.9 | 75.3 | 85.8 | 72.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Spiritcaller Embrace (280961) | 73.1 |  |  | 3.5 | 76.7 | 82.7 | 74.8 | 85.2 | 79.1 | 78.9 | 80.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Spiritcaller Armor (280955) | 75.5 |  |  | 1.7 | 77.2 | 82.7 | 75.5 | 84.9 | 78.7 | 80.2 | 82.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Tunic (16721) | 54.3 |  |  | 3.9 | 58.2 | 84.0 | 57.0 | 73.0 | 61.6 | 73.8 | 56.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Chain of the Dark Elder (278314) | 68.4 |  |  |  | 68.4 | 78.9 | 66.5 | 80.8 | 70.0 | 83.6 | 72.1 | top |  |
| 18 | Ogre Forged Hauberk (18530) | 67.0 |  |  |  | 67.0 | 80.0 | 66.0 | 80.5 | 69.8 | 82.4 | 68.8 | top, guide |  |
| 19 | Savage Gladiator Chain (11726) | 68.8 |  |  | 1.8 | 70.5 | 81.9 | 70.2 | 81.7 | 72.5 | 82.0 | 71.8 | top, guide |  |
| 20 | Spiritcaller Breastplate (280950) | 67.5 |  |  | 0.8 | 68.4 | 74.0 | 65.8 | 78.1 | 71.4 | 68.8 | 71.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Scales of the Devourer (282027) | 65.0 |  |  |  | 65.0 | 75.0 | 64.3 | 77.0 | 67.5 | 73.6 | 64.1 | top |  |
| 22 | Chain of The Five Thunders (227024) | 64.3 |  |  | 3.8 | 68.2 | 73.3 | 66.8 | 74.7 | 69.8 | 71.4 | 72.8 | top |  |
| 28 | Bloodmail Hauberk (14611) | 60.6 |  |  | 3.0 | 63.5 | 71.5 | 61.2 | 73.8 | 62.1 | 73.3 | 65.0 | top |  |
| 30 | Breastplate of the Drowned Moon (278931) | 65.5 |  |  |  | 65.5 | 71.2 | 63.9 | 72.1 | 67.4 | 70.6 | 71.8 | top |  |
| 31 | Vest of The Five Thunders (227004) | 58.5 |  |  | 3.8 | 62.3 | 67.0 | 59.9 | 71.5 | 66.7 | 60.6 | 62.6 | set partner |  |
| 35 | Tunic of The Five Thunders (227016) | 58.0 |  |  | 3.8 | 61.8 | 67.5 | 60.2 | 69.1 | 64.2 | 64.5 | 65.7 | top |  |
| 41 | Vest of Elements (16666) | 53.4 |  |  | 4.4 | 57.8 | 62.0 | 56.0 | 65.2 | 60.6 | 58.0 | 59.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defias Enforcer's Chest (287020) | 46.5 |  |  |  | 46.5 | 57.4 | 45.9 | 58.0 | 48.8 | 60.1 | 45.4 | unvalued: set not in the sim |  |
| 87 | Stormshroud Armor (15056) | 33.5 |  |  | 2.2 | 35.7 | 43.8 | 36.0 | 41.4 | 33.7 | 49.4 | 37.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 100 | Dragonscale Breastplate (8367) | 39.6 |  |  |  | 39.6 | 42.2 | 39.2 | 45.6 | 40.1 | 35.0 | 35.5 | unvalued: unmodelled use |  |
| 101 | Dreadmist Robe (16700) | 35.5 |  |  | 4.4 | 40.0 | 42.6 | 37.9 | 45.5 | 43.5 | 37.9 | 40.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Vest (16706) | 34.0 |  |  | 5.8 | 39.8 | 42.5 | 37.5 | 44.8 | 42.0 | 40.4 | 42.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 30.2 |  |  | 4.4 | 34.6 | 36.5 | 32.3 | 38.5 | 36.8 | 35.4 | 38.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Magister's Robes (16688) | 28.4 |  |  | 4.4 | 32.9 | 34.1 | 30.5 | 36.0 | 34.8 | 34.5 | 37.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 5.2 |  |  |  | 5.2 | 6.0 | 5.2 | 6.2 | 5.3 | 5.5 | 5.3 | unvalued: set not in the sim |  |

## wrist (38 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 52.7 |  |  |  | 52.7 | 78.9 | 51.1 | 65.2 | 55.6 | 65.3 | 53.2 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 42.0 |  |  |  | 42.0 | 74.8 | 41.1 | 52.9 | 44.1 | 53.5 | 40.5 | top |  |
| 3 | Stillwind's Bindings (278502) | 36.6 |  |  |  | 36.6 | 60.2 | 36.0 | 45.8 | 38.6 | 45.5 | 35.2 | top |  |
| 4 | Astral Bindings (278300) | 49.6 |  |  |  | 49.6 | 59.5 | 47.9 | 55.9 | 49.2 | 56.1 | 45.8 | top |  |
| 5 | Slashclaw Bracers (13211) | 29.8 |  |  |  | 29.8 | 50.4 | 29.1 | 36.4 | 31.2 | 34.0 | 29.1 | top, guide |  |
| 6 | Sky-Shorn Bracers (278473) | 37.2 |  |  |  | 37.2 | 45.4 | 35.8 | 46.5 | 39.4 | 48.0 | 38.8 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 35.1 |  |  |  | 35.1 | 44.0 | 34.6 | 44.2 | 36.9 | 46.8 | 34.1 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 28.4 |  |  |  | 28.4 | 46.7 | 27.9 | 33.1 | 29.7 | 27.7 | 27.8 | top |  |
| 9 | Beaststalker's Bindings (16681) | 32.0 |  |  | 3.9 | 35.9 | 44.0 | 35.5 | 44.6 | 37.9 | 45.1 | 34.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Blackmist Armguards (12966) | 28.1 |  |  |  | 28.1 | 45.1 | 27.6 | 31.9 | 29.1 | 25.1 | 25.6 | top |  |
| 11 | Dreamsap Wristguards (278542) | 26.0 |  |  |  | 26.0 | 43.0 | 24.7 | 29.4 | 27.1 | 26.3 | 27.6 | top |  |
| 12 | Bands of the Abyss (278435) | 32.2 |  |  |  | 32.2 | 40.4 | 31.8 | 40.7 | 34.0 | 42.4 | 30.9 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 30.9 |  |  |  | 30.9 | 38.8 | 30.4 | 39.0 | 32.5 | 41.3 | 29.9 | top |  |
| 14 | Bracers of Elsewhere (278943) | 35.7 |  |  |  | 35.7 | 38.5 | 34.9 | 41.3 | 38.8 | 32.5 | 32.8 | top |  |
| 15 | Bracers of Unending Watch (278978) | 31.4 |  |  |  | 31.4 | 37.1 | 30.6 | 40.7 | 40.1 | 35.0 | 38.1 | top |  |
| 16 | Moonwake Bands (278210) | 23.4 |  |  |  | 23.4 | 40.1 | 22.7 | 26.2 | 24.4 | 22.2 | 22.8 | top |  |
| 17 | Bracers of Natural Order (278458) | 36.2 |  |  |  | 36.2 | 38.5 | 35.1 | 40.1 | 37.2 | 36.9 | 38.4 | top |  |
| 18 | Vambraces of Echoing Stone (279494) | 36.9 |  |  |  | 36.9 | 40.0 | 36.5 | 40.0 | 37.8 | 39.2 | 39.4 | top |  |
| 19 | Snowdrift Bindings (278321) | 35.8 |  |  |  | 35.8 | 38.8 | 34.2 | 39.9 | 37.4 | 37.9 | 39.5 | top |  |
| 20 | Shadowcraft Bracers (16710) | 25.9 |  |  | 3.9 | 29.8 | 37.0 | 29.4 | 37.3 | 31.5 | 38.8 | 28.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Rubicund Armguards (11679) | 31.6 |  |  |  | 31.6 | 37.4 | 31.0 | 38.5 | 33.6 | 36.1 | 31.1 | top, guide |  |
| 22 | Tranquil Wristguards (279256) | 34.0 |  |  |  | 34.0 | 36.5 | 33.0 | 38.1 | 35.1 | 34.4 | 35.8 | top, guide |  |
| 23 | Bands of The Five Thunders (227017) | 29.6 |  |  | 3.8 | 33.4 | 35.4 | 32.5 | 36.8 | 34.4 | 33.9 | 35.0 | top |  |
| 24 | Satyrhide Armbands (270125) | 26.6 |  |  |  | 26.6 | 33.5 | 25.6 | 34.0 | 28.1 | 36.7 | 27.6 | top |  |
| 25 | Blackmaw Bindings (287030) | 27.4 |  |  |  | 27.4 | 34.4 | 27.0 | 34.8 | 28.9 | 36.6 | 26.9 | top |  |
| 26 | Marksman Bands (18296) | 29.0 |  |  |  | 29.0 | 35.9 | 28.6 | 36.5 | 30.7 | 36.4 | 28.0 | top |  |
| 27 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 29.1 |  |  |  | 29.1 | 35.4 | 28.7 | 36.1 | 30.9 | 35.0 | 28.1 | top |  |
| 28 | Bindings of The Five Thunders (227001) | 27.9 |  |  | 3.8 | 31.8 | 34.0 | 30.8 | 36.1 | 34.0 | 30.4 | 31.1 | top |  |
| 31 | Stormroot Bindings (278213) | 32.2 |  |  |  | 32.2 | 34.0 | 31.2 | 35.8 | 33.2 | 31.9 | 32.9 | top |  |
| 34 | Magistrate's Cuffs (18726) | 32.8 |  |  |  | 32.8 | 34.2 | 32.1 | 34.9 | 27.6 | 35.5 | 25.5 | top |  |
| 36 | Spiritbound Wristguards (278257) | 30.3 |  |  |  | 30.3 | 32.9 | 29.1 | 34.6 | 31.9 | 30.4 | 31.6 | top |  |
| 38 | Bindings of Elements (16671) | 23.3 |  |  | 4.4 | 27.7 | 34.3 | 26.6 | 31.2 | 28.9 | 28.0 | 28.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Rootsilk Cuffs (279511) | 29.6 |  |  |  | 29.6 | 32.0 | 28.4 | 33.5 | 31.1 | 29.9 | 31.1 | top |  |
| 45 | Bracers of The Five Thunders (227009) | 25.1 |  |  | 3.8 | 28.9 | 31.1 | 27.8 | 32.5 | 30.2 | 29.2 | 30.2 | set partner |  |
| 93 | Dreadmist Bracers (16703) | 17.5 |  |  | 4.4 | 21.9 | 23.0 | 20.9 | 24.1 | 23.2 | 21.9 | 23.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Wildheart Bracers (16714) | 12.7 |  |  | 5.8 | 18.4 | 18.8 | 17.3 | 19.6 | 18.8 | 20.0 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Bindings (16683) | 14.7 |  |  | 4.4 | 19.1 | 20.0 | 18.0 | 21.5 | 20.9 | 18.2 | 19.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Bracers (16697) | 13.9 |  |  | 4.4 | 18.4 | 19.2 | 17.4 | 20.1 | 19.4 | 18.2 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1765 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 76.8 |  |  |  | 76.8 | 100.4 | 73.7 | 90.8 | 80.3 | 96.5 | 75.2 | top | yes |
| 2 | Gloves of Bitter Service (278464) | 65.2 |  |  |  | 65.2 | 91.0 | 63.1 | 71.3 | 60.1 | 74.0 | 58.0 | top |  |
| 3 | Thunderwake Handguards (278510) | 51.8 |  |  |  | 51.8 | 77.4 | 50.4 | 58.7 | 53.8 | 51.9 | 52.9 | top |  |
| 4 | Legionmaster's Handgrips (278988) | 53.5 |  |  |  | 53.5 | 76.8 | 53.4 | 60.1 | 56.0 | 52.5 | 51.5 | top |  |
| 5 | Voone's Vice Grips (13963) | 45.8 |  |  |  | 45.8 | 76.2 | 44.9 | 55.1 | 47.8 | 50.9 | 44.5 | top, guide |  |
| 6 | Longwatch Handguards (278205) | 53.5 |  |  |  | 53.5 | 67.3 | 52.3 | 66.8 | 56.0 | 74.5 | 56.2 | top |  |
| 7 | Songwood Grasps (278941) | 39.8 |  |  |  | 39.8 | 73.8 | 38.5 | 48.5 | 46.6 | 42.6 | 45.5 | top |  |
| 8 | Mourning Handguards (279257) | 59.6 |  |  |  | 59.6 | 71.9 | 57.8 | 73.7 | 63.4 | 73.3 | 60.2 | top, current |  |
| 9 | Spiritcaller Gloves (280958) | 50.8 |  |  | 3.5 | 54.4 | 73.3 | 52.4 | 61.2 | 56.2 | 54.4 | 56.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Spiritcaller Grips (280952) | 53.0 |  |  | 1.7 | 54.6 | 73.1 | 53.1 | 60.5 | 55.6 | 55.0 | 56.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Raider Gloves (272099) | 51.9 |  |  |  | 51.9 | 64.9 | 51.1 | 65.5 | 54.9 | 68.1 | 50.0 | top |  |
| 12 | Godhunter Grips (278390) | 49.6 |  |  |  | 49.6 | 67.2 | 48.9 | 60.5 | 51.8 | 60.9 | 48.5 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 51.1 |  |  |  | 51.1 | 62.7 | 50.9 | 61.9 | 53.2 | 66.5 | 51.3 | top |  |
| 14 | Spiritcaller Gloves (276539) | 44.3 |  |  | 3.5 | 47.8 | 64.8 | 46.1 | 53.8 | 49.5 | 47.8 | 49.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Gauntlets of Deftness (22410) | 50.5 |  |  |  | 50.5 | 62.0 | 49.4 | 63.3 | 53.3 | 63.7 | 50.2 | top, guide |  |
| 16 | Gauntlets of The Five Thunders (227006) | 41.0 |  |  | 3.8 | 44.8 | 63.4 | 43.0 | 50.5 | 46.6 | 45.5 | 46.9 | top |  |
| 17 | Skyfury Gauntlets (20133) | 43.5 |  |  |  | 43.5 | 63.1 | 43.2 | 48.3 | 44.5 | 45.1 | 44.5 | top |  |
| 18 | Quickdraw Gloves (18377) | 49.1 |  |  |  | 49.1 | 56.0 | 47.7 | 56.6 | 43.5 | 63.0 | 43.2 | top |  |
| 19 | Desertstalkers's Gauntlets (20713) | 48.6 |  |  |  | 48.6 | 58.5 | 47.2 | 60.0 | 51.6 | 59.0 | 49.0 | top |  |
| 20 | Gauntlets of Accuracy (18349) | 35.9 |  |  |  | 35.9 | 59.6 | 35.0 | 45.6 | 37.5 | 46.0 | 35.3 | top |  |
| 21 | Raider Handguards (272101) | 50.9 |  |  |  | 50.9 | 55.2 | 48.9 | 57.9 | 53.2 | 52.5 | 54.2 | top |  |
| 22 | Raider Gloves (272100) | 43.9 |  |  |  | 43.9 | 54.9 | 43.2 | 55.4 | 46.4 | 57.8 | 42.4 | top |  |
| 23 | Starbreaker Gauntlets (278496) | 52.1 |  |  |  | 52.1 | 55.8 | 51.1 | 56.8 | 52.7 | 55.7 | 57.0 | top |  |
| 24 | Beaststalker's Gloves (16676) | 41.8 |  |  | 3.9 | 45.8 | 54.2 | 44.3 | 55.8 | 48.4 | 55.0 | 46.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Soulwake Gauntlets (278438) | 49.0 |  |  |  | 49.0 | 53.9 | 47.9 | 55.0 | 51.1 | 50.5 | 51.2 | top |  |
| 27 | Plaguebat Fur Gloves (18744) | 45.8 |  |  |  | 45.8 | 52.5 | 45.0 | 54.1 | 44.6 | 52.1 | 38.0 | top |  |
| 28 | Spiritcaller Gauntlets (280949) | 47.0 |  |  | 0.8 | 47.9 | 51.1 | 45.7 | 53.9 | 49.8 | 49.0 | 51.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Scalegut Clenchers (275616) | 43.7 |  |  |  | 43.7 | 51.5 | 43.1 | 53.1 | 46.0 | 49.4 | 42.0 | guide |  |
| 33 | Savage Gladiator Grips (11730) | 41.9 |  |  | 1.8 | 43.6 | 50.2 | 42.2 | 51.8 | 45.9 | 49.8 | 44.9 | set partner |  |
| 34 | Spiritcaller Grips (273933) | 44.1 |  |  | 1.7 | 45.8 | 48.4 | 44.5 | 50.6 | 46.9 | 46.1 | 48.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 35 | Gauntlets of Elements (16672) | 29.8 |  |  | 4.4 | 34.2 | 50.6 | 32.8 | 38.9 | 35.5 | 35.1 | 36.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Dreadmist Wraps (16705) | 25.1 |  |  | 4.4 | 29.6 | 46.9 | 28.2 | 33.4 | 31.1 | 29.1 | 30.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Spiritcaller Gauntlets (273937) | 40.8 |  |  | 0.8 | 41.6 | 44.5 | 39.7 | 46.9 | 43.3 | 42.5 | 44.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Fists of The Five Thunders (227022) | 39.1 |  |  | 3.8 | 43.0 | 46.3 | 42.3 | 46.5 | 43.9 | 45.6 | 46.3 | set partner |  |
| 51 | Shadowcraft Gloves (16712) | 33.6 |  |  | 3.9 | 37.5 | 44.9 | 36.9 | 45.6 | 39.5 | 45.7 | 36.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Bloodmail Gauntlets (14615) | 37.0 |  |  | 3.0 | 40.0 | 43.5 | 39.4 | 43.6 | 40.8 | 42.8 | 43.4 | set partner |  |
| 68 | Grasp of The Five Thunders (227014) | 32.7 |  |  | 3.8 | 36.5 | 39.4 | 35.0 | 41.5 | 38.3 | 36.9 | 38.1 | set partner |  |
| 86 | Stormshroud Gloves (21278) | 18.1 |  |  | 2.2 | 20.4 | 37.8 | 20.4 | 21.9 | 20.1 | 22.7 | 21.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 138 | Magister's Gloves (16684) | 19.1 |  |  | 4.4 | 23.5 | 24.6 | 22.1 | 25.9 | 24.9 | 23.8 | 25.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Devout Gloves (16692) | 17.6 |  |  | 4.4 | 22.1 | 23.2 | 20.8 | 24.4 | 23.4 | 21.9 | 23.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Wildheart Gloves (16717) | 13.2 |  |  | 5.8 | 18.9 | 19.9 | 17.8 | 21.1 | 19.9 | 19.6 | 20.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 73.2 |  |  |  | 73.2 | 85.0 | 71.9 | 85.1 | 65.2 | 95.4 | 60.4 | top, current | yes |
| 2 | Lover's Guile (278965) | 53.4 |  |  |  | 53.4 | 82.8 | 52.5 | 65.7 | 55.9 | 65.8 | 51.9 | top |  |
| 3 | Belt of Endless Marches (278256) | 55.8 |  |  |  | 55.8 | 69.4 | 53.8 | 70.8 | 59.4 | 74.0 | 56.9 | top |  |
| 4 | Moonsplitter Cord (278308) | 45.8 |  |  |  | 45.8 | 72.7 | 44.5 | 56.8 | 47.8 | 64.4 | 48.5 | top |  |
| 5 | Blackmaw Chain Belt (280067) | 52.9 |  |  |  | 52.9 | 67.6 | 52.0 | 68.3 | 53.6 | 72.5 | 50.1 | top, guide |  |
| 6 | Warbelt of the Wildlord (279497) | 54.5 |  |  |  | 54.5 | 70.3 | 53.0 | 60.6 | 55.8 | 55.1 | 57.0 | top |  |
| 7 | Waistband of Ala'ro (278320) | 51.0 |  |  |  | 51.0 | 70.2 | 49.2 | 57.5 | 53.1 | 51.1 | 52.6 | top |  |
| 8 | Marksman's Girdle (22232) | 40.1 |  |  |  | 40.1 | 65.3 | 39.2 | 50.8 | 41.1 | 53.8 | 39.2 | top |  |
| 9 | Wildkeeper's Cord (278204) | 39.0 |  |  |  | 39.0 | 62.6 | 37.0 | 41.8 | 38.5 | 38.0 | 40.5 | top |  |
| 10 | Girdle of The Five Thunders (227018) | 39.6 |  |  | 3.8 | 43.5 | 61.6 | 42.1 | 48.4 | 44.5 | 44.2 | 45.4 | top |  |
| 11 | Winterhide Cinch (278616) | 46.6 |  |  |  | 46.6 | 57.5 | 44.7 | 53.0 | 51.5 | 53.4 | 52.6 | top |  |
| 12 | Vosh'gajin's Strand (13962) | 40.8 |  |  |  | 40.8 | 47.5 | 40.4 | 46.3 | 33.9 | 55.1 | 35.3 | top |  |
| 13 | Starcaller Cord (279489) | 48.5 |  |  |  | 48.5 | 52.0 | 47.0 | 55.0 | 51.6 | 46.8 | 48.1 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 49.4 |  |  |  | 49.4 | 53.7 | 47.8 | 54.6 | 51.4 | 52.5 | 54.1 | top |  |
| 15 | Bloodmail Belt (14614) | 42.5 |  |  | 3.0 | 45.4 | 52.7 | 44.2 | 54.0 | 47.3 | 53.6 | 46.5 | top |  |
| 16 | Veilpiercer Girdle (280070) | 44.6 |  |  |  | 44.6 | 49.2 | 43.7 | 49.9 | 38.4 | 53.6 | 35.3 | top |  |
| 17 | Sash of the Grand Hunt (22207) | 43.2 |  |  |  | 43.2 | 52.2 | 42.1 | 53.5 | 45.9 | 52.5 | 42.9 | top |  |
| 18 | Scalegut Belt (275617) | 43.4 |  |  |  | 43.4 | 51.9 | 42.8 | 53.2 | 45.6 | 51.0 | 41.6 | top, guide |  |
| 19 | Warpwood Binding (18393) | 42.2 |  |  |  | 42.2 | 50.9 | 41.6 | 50.5 | 44.1 | 52.8 | 43.8 | top, guide |  |
| 20 | Dinosaur Hide Belt (287040) | 41.9 |  |  |  | 41.9 | 50.1 | 41.3 | 51.4 | 44.5 | 48.5 | 40.3 | top |  |
| 21 | Webwoven Sash (278659) | 34.0 |  |  |  | 34.0 | 51.3 | 32.3 | 38.0 | 35.7 | 34.0 | 36.0 | top |  |
| 22 | Grovemender's Cinch (278392) | 45.1 |  |  |  | 45.1 | 49.0 | 43.7 | 49.5 | 46.6 | 48.4 | 49.8 | top |  |
| 23 | Belt of the Trickster (22325) | 36.2 |  |  |  | 36.2 | 46.7 | 35.6 | 47.0 | 38.6 | 49.6 | 34.5 | top |  |
| 24 | Frostwolf Mail Belt (19088) | 40.5 |  |  |  | 40.5 | 48.1 | 39.1 | 49.5 | 42.9 | 48.6 | 41.5 | top, guide |  |
| 25 | Belt of Faded Steps (278416) | 45.0 |  |  |  | 45.0 | 48.7 | 44.0 | 49.2 | 46.0 | 47.9 | 49.2 | top |  |
| 29 | Beaststalker's Belt (16680) | 34.8 |  |  | 3.9 | 38.6 | 44.8 | 37.4 | 46.1 | 40.4 | 45.7 | 40.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Cord of The Five Thunders (227008) | 37.7 |  |  | 3.8 | 41.5 | 45.0 | 40.5 | 45.3 | 42.8 | 44.4 | 45.2 | top |  |
| 34 | Shadowcraft Belt (16713) | 32.8 |  |  | 3.9 | 36.8 | 43.9 | 36.1 | 44.7 | 38.6 | 44.8 | 35.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Sash of The Five Thunders (227010) | 36.2 |  |  | 3.8 | 40.0 | 43.4 | 38.6 | 44.7 | 41.8 | 41.4 | 42.6 | top |  |
| 39 | Stormseeker's Girdle (272399) | 38.4 |  |  |  | 38.4 | 41.0 | 36.4 | 43.1 | 40.3 | 40.1 | 42.5 | top |  |
| 45 | Defiler's Mail Girdle (20195) | 34.8 |  |  | 2.8 | 37.6 | 41.1 | 36.5 | 41.5 | 39.0 | 40.8 | 41.9 | top |  |
| 58 | Defiler's Chain Girdle (20150) | 33.8 |  |  | 2.8 | 36.5 | 39.7 | 36.6 | 39.5 | 36.8 | 38.0 | 37.6 | set partner |  |
| 60 | Cord of Elements (16673) | 29.8 |  |  | 4.4 | 34.1 | 36.2 | 32.6 | 38.5 | 36.0 | 34.2 | 36.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Defiler's Lizardhide Girdle (20171) | 28.6 |  |  | 2.4 | 31.0 | 33.8 | 29.9 | 33.8 | 32.0 | 34.3 | 35.5 | set partner |  |
| 91 | Defiler's Leather Girdle (20190) | 27.6 |  |  | 2.8 | 30.4 | 32.9 | 30.6 | 32.3 | 30.3 | 31.9 | 31.6 | set partner |  |
| 96 | Wildheart Belt (16716) | 22.8 |  |  | 5.8 | 28.6 | 30.1 | 26.9 | 31.6 | 30.1 | 29.2 | 31.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Belt (16702) | 21.8 |  |  | 4.4 | 26.1 | 27.4 | 24.8 | 28.9 | 28.0 | 25.6 | 27.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Belt (16685) | 19.1 |  |  | 4.4 | 23.5 | 24.2 | 21.9 | 25.6 | 25.0 | 24.1 | 26.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Belt (16696) | 15.8 |  |  | 4.4 | 20.2 | 20.9 | 18.6 | 22.1 | 21.4 | 21.6 | 23.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 83.2 |  |  |  | 83.2 | 118.4 | 82.3 | 103.4 | 87.2 | 107.2 | 82.3 | top, current | yes |
| 2 | Prestor's Stride (278553) | 80.0 |  |  |  | 80.0 | 111.3 | 77.8 | 98.7 | 84.5 | 97.3 | 80.6 | top |  |
| 3 | Dusksong Dungarees (278294) | 86.2 |  |  |  | 86.2 | 110.8 | 84.3 | 106.5 | 95.2 | 104.6 | 84.0 | top |  |
| 4 | Greatbear Legguards (278958) | 89.4 |  |  |  | 89.4 | 106.9 | 87.0 | 103.0 | 87.4 | 107.0 | 81.3 | top |  |
| 5 | Nightsaber Leggings (279488) | 72.0 |  |  |  | 72.0 | 103.2 | 70.8 | 89.7 | 76.5 | 87.7 | 68.9 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 76.5 |  |  |  | 76.5 | 92.8 | 75.0 | 95.0 | 80.1 | 94.8 | 74.5 | top, guide |  |
| 7 | Leggings of Borrowed Flesh (278436) | 69.2 |  |  |  | 69.2 | 86.1 | 67.2 | 86.1 | 72.5 | 94.5 | 73.3 | top |  |
| 8 | Outrider's Leather Pants (22740) | 73.7 |  |  |  | 73.7 | 90.2 | 73.0 | 90.3 | 78.0 | 91.5 | 72.2 | top |  |
| 9 | Overgrowth Leggings (279516) | 68.4 |  |  |  | 68.4 | 89.1 | 66.0 | 77.4 | 71.4 | 69.2 | 71.2 | top |  |
| 10 | Leggings of Forgotten Duty (278248) | 75.8 |  |  |  | 75.8 | 82.5 | 74.2 | 81.2 | 66.5 | 84.8 | 64.0 | top |  |
| 11 | Plaguehound Leggings (18736) | 52.9 |  |  |  | 52.9 | 82.8 | 52.0 | 68.2 | 56.0 | 71.6 | 50.9 | top |  |
| 12 | Leggings of the White Summit (278319) | 57.8 |  |  |  | 57.8 | 82.7 | 57.4 | 63.8 | 59.2 | 58.1 | 58.6 | top |  |
| 13 | Warstrife Leggings (11821) | 64.9 |  |  |  | 64.9 | 75.3 | 63.8 | 76.2 | 59.0 | 81.0 | 56.0 | top |  |
| 14 | Dreadspun Legwraps (278934) | 54.9 |  |  |  | 54.9 | 81.0 | 53.9 | 60.1 | 57.0 | 52.4 | 54.0 | top |  |
| 15 | Spiritcaller Leggings (273932) | 67.6 |  |  | 1.7 | 69.2 | 77.7 | 67.5 | 80.2 | 71.5 | 77.2 | 70.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Beaststalker's Pants (16678) | 58.2 |  |  | 3.9 | 62.1 | 75.8 | 60.4 | 77.2 | 65.3 | 79.8 | 62.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Kilt (280960) | 67.9 |  |  | 3.5 | 71.4 | 76.0 | 69.2 | 79.7 | 74.0 | 71.9 | 74.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Kaldorei Resistance Leggings (278511) | 67.8 |  |  |  | 67.8 | 76.5 | 65.9 | 79.0 | 70.5 | 75.0 | 70.2 | top |  |
| 19 | Spiritcaller Leggings (280954) | 70.0 |  |  | 1.7 | 71.7 | 76.7 | 70.2 | 78.6 | 73.0 | 74.2 | 76.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Leggings of Destruction (18524) | 65.2 |  |  |  | 65.2 | 76.3 | 63.9 | 77.2 | 68.5 | 76.2 | 67.4 | top, guide |  |
| 21 | Spiritcaller Pants (280947) | 68.0 |  |  | 0.8 | 68.8 | 74.7 | 66.7 | 77.2 | 71.5 | 71.1 | 73.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Outrider's Lizardhide Pants (22741) | 66.8 |  |  |  | 66.8 | 74.4 | 64.3 | 77.1 | 69.8 | 73.8 | 70.2 | top |  |
| 23 | Kilt of The Five Thunders (227005) | 52.9 |  |  | 3.8 | 56.7 | 76.3 | 54.6 | 64.1 | 58.9 | 57.8 | 59.2 | top |  |
| 26 | Tristam Legguards (12964) | 61.5 |  |  |  | 61.5 | 73.2 | 60.7 | 74.8 | 60.1 | 74.7 | 58.9 | top, guide |  |
| 27 | Leggings of Ancient Council (278443) | 67.3 |  |  |  | 67.3 | 73.3 | 66.2 | 74.1 | 69.5 | 70.9 | 71.6 | top |  |
| 28 | Spearfisher's Waders (287031) | 52.9 |  |  |  | 52.9 | 66.4 | 50.8 | 67.6 | 53.6 | 74.0 | 54.8 | top |  |
| 29 | Savage Gladiator Leggings (11728) | 59.1 |  |  | 1.8 | 60.9 | 72.2 | 60.0 | 73.8 | 63.7 | 71.6 | 59.5 | set partner |  |
| 30 | Bloodmail Legguards (14612) | 57.9 |  |  | 3.0 | 60.8 | 69.5 | 59.0 | 71.5 | 63.4 | 69.5 | 62.9 | set partner |  |
| 31 | Outrider's Mail Leggings (22676) | 65.7 |  |  |  | 65.7 | 69.3 | 63.2 | 71.0 | 65.8 | 67.7 | 71.0 | top |  |
| 33 | Kilt of Eternal Devotion (278967) | 62.9 |  |  |  | 62.9 | 68.4 | 60.5 | 70.3 | 65.5 | 66.6 | 68.8 | top |  |
| 35 | Spiritcaller Kilt (276538) | 58.0 |  |  | 3.5 | 61.5 | 65.5 | 59.6 | 68.6 | 63.8 | 62.0 | 64.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 36 | Legguards of Bitter Cold (278611) | 61.1 |  |  |  | 61.1 | 66.2 | 59.8 | 67.5 | 62.5 | 64.5 | 66.1 | top |  |
| 39 | Shadowcraft Pants (16709) | 48.4 |  |  | 3.9 | 52.4 | 65.0 | 51.4 | 66.0 | 55.8 | 67.0 | 50.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Spiritcaller Pants (273936) | 58.5 |  |  | 0.8 | 59.3 | 64.4 | 57.5 | 66.2 | 61.5 | 61.5 | 63.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 44 | Legplates of The Five Thunders (227020) | 54.4 |  |  | 3.8 | 58.2 | 62.1 | 56.4 | 64.8 | 60.0 | 59.6 | 61.7 | set partner |  |
| 56 | Leggings of The Five Thunders (227012) | 47.8 |  |  | 3.8 | 51.6 | 56.0 | 49.6 | 58.8 | 54.1 | 52.3 | 54.0 | set partner |  |
| 57 | Defias Enforcer's Legguards (276746) | 33.9 |  |  |  | 33.9 | 58.8 | 33.2 | 44.0 | 35.5 | 47.0 | 32.9 | unvalued: set not in the sim |  |
| 75 | Kilt of Elements (16668) | 40.9 |  |  | 4.4 | 45.2 | 48.6 | 43.5 | 51.7 | 47.9 | 45.0 | 46.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Leggings (16687) | 30.1 |  |  | 4.4 | 34.5 | 50.2 | 32.5 | 38.7 | 36.4 | 34.5 | 36.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Stormshroud Pants (15057) | 31.8 |  |  | 2.2 | 34.0 | 41.9 | 34.4 | 39.4 | 31.9 | 47.6 | 35.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 104 | Wildheart Kilt (16719) | 36.0 |  |  | 5.8 | 41.8 | 44.0 | 40.1 | 46.0 | 43.4 | 42.0 | 44.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Dreadmist Leggings (16699) | 29.4 |  |  | 4.4 | 33.9 | 35.7 | 32.1 | 37.6 | 36.0 | 33.4 | 35.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Skirt (16694) | 26.3 |  |  | 4.4 | 30.7 | 32.4 | 28.9 | 34.2 | 32.7 | 30.6 | 32.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 65.7 |  |  |  | 65.7 | 97.0 | 63.4 | 81.0 | 69.1 | 81.4 | 67.8 | top, current | yes |
| 2 | Ashleaf Treads (278409) | 61.2 |  |  |  | 61.2 | 82.7 | 60.1 | 66.2 | 55.5 | 64.0 | 53.1 | top |  |
| 3 | Summitrider Footpads (278274) | 47.1 |  |  |  | 47.1 | 79.6 | 45.1 | 53.5 | 49.3 | 47.0 | 49.0 | top |  |
| 4 | Pulsewalker Boots (278919) | 59.2 |  |  |  | 59.2 | 73.4 | 58.9 | 73.1 | 62.1 | 76.2 | 59.0 | top |  |
| 5 | Stillwater Striders (278930) | 55.1 |  |  |  | 55.1 | 69.0 | 54.7 | 68.3 | 58.2 | 72.5 | 54.4 | top |  |
| 6 | Bloodmail Boots (14616) | 45.4 |  |  | 3.0 | 48.4 | 70.1 | 47.0 | 56.7 | 50.0 | 54.4 | 49.8 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 50.5 |  |  |  | 50.5 | 65.0 | 49.8 | 65.5 | 53.9 | 68.9 | 48.3 | top |  |
| 8 | Windreaver Greaves (13967) | 42.6 |  |  |  | 42.6 | 68.5 | 41.6 | 54.2 | 44.5 | 56.5 | 42.5 | top |  |
| 9 | Ash Covered Boots (18716) | 50.1 |  |  |  | 50.1 | 62.4 | 49.2 | 62.8 | 47.8 | 68.5 | 44.8 | top |  |
| 10 | Foreststalker Treads (278480) | 53.1 |  |  |  | 53.1 | 65.3 | 52.8 | 64.9 | 56.1 | 67.0 | 52.5 | top |  |
| 11 | Defiler's Chain Greaves (20154) | 49.5 |  |  | 2.8 | 52.3 | 62.0 | 51.1 | 63.6 | 55.3 | 61.9 | 52.2 | top, guide |  |
| 12 | Defiler's Mail Greaves (20199) | 49.5 |  |  | 2.8 | 52.3 | 62.0 | 51.1 | 63.6 | 55.3 | 61.9 | 52.2 | top |  |
| 13 | Beaststalker's Boots (16675) | 46.0 |  |  | 3.9 | 49.9 | 61.3 | 49.0 | 62.2 | 52.6 | 63.5 | 49.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Drudge Boots (21532) | 52.4 |  |  |  | 52.4 | 60.9 | 51.6 | 62.6 | 54.0 | 61.0 | 50.4 | top |  |
| 15 | Grovewalker Treads (278211) | 36.9 |  |  |  | 36.9 | 61.5 | 36.2 | 46.7 | 38.1 | 50.1 | 36.3 | top |  |
| 16 | Spiritcaller Boots (280959) | 50.3 |  |  | 3.5 | 53.9 | 57.2 | 52.5 | 59.8 | 55.5 | 54.0 | 55.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Timmy's Galoshes (13402) | 47.6 |  |  |  | 47.6 | 58.0 | 46.3 | 59.4 | 50.5 | 59.7 | 48.1 | top, guide |  |
| 18 | Wind Dancer Boots (13260) | 41.0 |  |  |  | 41.0 | 53.1 | 40.0 | 53.9 | 40.8 | 58.4 | 39.3 | top |  |
| 19 | Octoclaw Chain Boots (280017) | 47.8 |  |  |  | 47.8 | 55.9 | 46.1 | 57.8 | 50.6 | 55.3 | 49.0 | top |  |
| 20 | Swiftdart Battleboots (13284) | 46.1 |  |  |  | 46.1 | 56.0 | 44.9 | 57.4 | 48.9 | 57.5 | 46.6 | top, guide |  |
| 21 | Savage Gladiator Greaves (11731) | 45.4 |  |  | 1.8 | 47.0 | 56.1 | 46.5 | 57.3 | 49.2 | 56.2 | 46.0 | top, guide |  |
| 22 | Spiritcaller Treads (280953) | 51.2 |  |  | 1.7 | 52.9 | 56.4 | 52.1 | 57.2 | 53.4 | 55.5 | 56.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Shadowcraft Boots (16711) | 38.0 |  |  | 3.9 | 42.0 | 57.0 | 41.4 | 52.9 | 44.4 | 54.8 | 40.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Spiritcaller Greaves (280945) | 47.6 |  |  | 0.8 | 48.5 | 52.1 | 46.8 | 55.0 | 50.5 | 48.5 | 50.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Flickerstep Treads (278937) | 47.1 |  |  |  | 47.1 | 50.5 | 45.4 | 52.9 | 48.5 | 48.7 | 50.8 | top |  |
| 30 | Defiler's Leather Boots (20186) | 41.1 |  |  | 2.8 | 43.9 | 51.6 | 43.4 | 52.8 | 46.0 | 50.5 | 42.5 | set partner |  |
| 31 | Spiritcaller Boots (276541) | 43.9 |  |  | 3.5 | 47.4 | 50.3 | 46.2 | 52.5 | 48.9 | 47.5 | 48.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Spiritcaller Treads (273935) | 45.8 |  |  | 1.7 | 47.4 | 50.2 | 46.1 | 52.5 | 48.5 | 47.8 | 49.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 33 | Treads of The Five Thunders (227023) | 44.2 |  |  | 3.8 | 48.0 | 49.8 | 46.4 | 51.8 | 48.0 | 48.0 | 50.3 | top |  |
| 34 | Slippers of The Five Thunders (227007) | 42.4 |  |  | 3.8 | 46.1 | 49.4 | 44.4 | 51.7 | 48.2 | 47.0 | 48.6 | set partner |  |
| 38 | Boots of Gentle Rain (279492) | 47.0 |  |  |  | 47.0 | 48.8 | 44.6 | 51.1 | 46.9 | 46.6 | 49.4 | top |  |
| 45 | Defiler's Lizardhide Boots (20167) | 40.0 |  |  | 2.4 | 42.4 | 48.4 | 41.3 | 49.9 | 44.4 | 47.1 | 42.6 | set partner |  |
| 50 | Spiritcaller Greaves (273939) | 41.2 |  |  | 0.8 | 42.1 | 45.3 | 40.6 | 47.8 | 43.9 | 42.1 | 43.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Greaves of The Five Thunders (227015) | 38.0 |  |  | 3.8 | 41.8 | 44.4 | 39.8 | 46.8 | 43.1 | 41.9 | 43.8 | set partner |  |
| 74 | Boots of Elements (16670) | 30.6 |  |  | 4.4 | 35.0 | 40.8 | 34.4 | 41.9 | 36.5 | 41.1 | 34.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dreadmist Sandals (16704) | 25.9 |  |  | 4.4 | 30.4 | 32.3 | 29.4 | 33.8 | 32.2 | 29.3 | 30.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Boots (16715) | 23.1 |  |  | 5.8 | 28.8 | 30.8 | 27.6 | 32.3 | 30.4 | 28.6 | 30.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 26.1 |  |  |  | 26.1 | 28.2 | 25.9 | 29.2 | 27.1 | 24.8 | 25.2 | unvalued: set not in the sim |  |
| 157 | Magister's Boots (16682) | 19.2 |  |  | 4.4 | 23.6 | 24.6 | 22.1 | 25.9 | 24.9 | 24.0 | 25.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Sandals (16691) | 18.6 |  |  | 4.4 | 22.9 | 24.3 | 21.8 | 25.6 | 24.4 | 22.8 | 24.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Stormcloth Boots (10039) | 19.4 |  |  |  | 19.4 | 20.6 | 19.3 | 21.5 | 20.2 | 18.6 | 18.9 | unvalued: set not in the sim |  |

## finger (40 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 32.6 |  |  |  | 32.6 | 62.5 | 31.9 | 40.5 | 34.5 | 39.8 | 31.1 | top, current |  |
| 2 | The Uncertain Circle (278945) | 42.5 |  |  |  | 42.5 | 59.8 | 40.9 | 55.3 | 48.8 | 58.4 | 43.0 | top | yes |
| 3 | Band of Fallen Ambition (280212) | 26.9 |  |  |  | 26.9 | 57.1 | 26.4 | 33.0 | 27.3 | 36.0 | 26.8 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 45.9 |  |  |  | 45.9 | 56.0 | 44.0 | 51.4 | 44.3 | 53.5 | 40.0 | top, guide | yes |
| 5 | Watcher's Signet of Vigilance (275980) | 44.0 |  |  |  | 44.0 | 53.9 | 42.1 | 49.2 | 42.2 | 51.8 | 38.2 | top, guide |  |
| 6 | Tracker's Signet of Vigilance (275975) | 40.1 |  |  |  | 40.1 | 50.0 | 38.4 | 45.2 | 39.1 | 47.6 | 35.4 | top, guide |  |
| 7 | Ring of Root and Star (278506) | 38.8 |  |  |  | 38.8 | 49.6 | 37.0 | 44.6 | 40.8 | 45.0 | 37.2 | top |  |
| 8 | Cutthroat's Signet (272408) | 26.2 |  |  |  | 26.2 | 48.2 | 25.7 | 33.4 | 27.9 | 34.5 | 25.0 | top, guide |  |
| 9 | Signet of Darkhallow (278981) | 25.8 |  |  |  | 25.8 | 45.1 | 24.8 | 28.9 | 27.6 | 23.6 | 24.6 | top |  |
| 10 | Initiate's Signet of Vigilance (275971) | 34.4 |  |  |  | 34.4 | 44.0 | 32.8 | 39.1 | 34.0 | 41.7 | 30.9 | top |  |
| 11 | Nordrassil's Ward (279518) | 40.5 |  |  |  | 40.5 | 42.1 | 39.9 | 42.9 | 34.5 | 43.6 | 32.5 | top, current |  |
| 12 | Drakeclaw Band of Eluding (10795, suffix 1769) | 26.9 |  |  |  | 26.9 | 34.9 | 26.4 | 34.3 | 22.1 | 43.5 | 21.6 | top |  |
| 12 | Drakeclaw Band of the Monkey (10795, suffix 609) | 25.9 |  |  |  | 25.9 | 30.4 | 25.4 | 30.4 | 23.6 | 33.5 | 21.1 | top |  |
| 13 | Band of the Better Half (284716) | 31.0 |  |  |  | 31.0 | 42.4 | 29.4 | 36.8 | 36.5 | 36.2 | 34.1 | top |  |
| 14 | Basaltus' Seal (278269) | 29.4 |  |  |  | 29.4 | 31.5 | 28.9 | 32.5 | 26.2 | 42.0 | 34.5 | top |  |
| 15 | Band of the Bound Wyrm (278395) | 19.2 |  |  |  | 19.2 | 40.0 | 18.8 | 21.1 | 19.7 | 18.4 | 18.7 | top |  |
| 16 | Warden's Signet of Ferocity (275981) | 23.2 |  |  |  | 23.2 | 39.7 | 22.9 | 25.4 | 23.6 | 21.7 | 22.4 | top |  |
| 17 | Don Julio's Band (19325) | 22.1 |  |  |  | 22.1 | 39.3 | 22.1 | 23.4 | 22.4 | 23.1 | 23.0 | top |  |
| 18 | Watcher's Signet of Ferocity (275976) | 21.7 |  |  |  | 21.7 | 38.1 | 21.4 | 23.8 | 22.1 | 20.3 | 20.9 | top |  |
| 19 | Ring of Last Light (278311) | 22.9 |  |  |  | 22.9 | 36.9 | 22.9 | 23.9 | 22.9 | 24.1 | 24.2 | top |  |
| 20 | Tarnished Elven Ring (18500) | 15.6 |  |  |  | 15.6 | 35.4 | 15.2 | 20.3 | 15.9 | 21.9 | 15.1 | top |  |
| 21 | Tracker's Signet of Ferocity (275972) | 19.0 |  |  |  | 19.0 | 35.3 | 18.6 | 20.9 | 19.4 | 17.9 | 18.3 | top |  |
| 22 | Prismatic Band of Eluding (12017, suffix 1772) | 20.1 |  |  |  | 20.1 | 28.7 | 19.7 | 28.3 | 19.1 | 35.1 | 18.4 | top |  |
| 23 | Venomvessel Ring (280015) | 16.9 |  |  |  | 16.9 | 35.1 | 16.2 | 19.4 | 17.8 | 15.7 | 16.1 | top |  |
| 24 | Ring of Violet Diamonds (278921) | 26.2 |  |  |  | 26.2 | 34.7 | 24.2 | 30.1 | 30.5 | 32.0 | 31.1 | top |  |
| 26 | Ring of Awareness (272409) | 29.5 |  |  |  | 29.5 | 29.5 | 28.9 | 29.6 | 21.8 | 33.6 | 21.0 | top |  |
| 27 | Nighthunt Signet (278547) | 28.1 |  |  |  | 28.1 | 32.1 | 27.2 | 32.7 | 29.5 | 33.5 | 28.9 | top |  |
| 28 | Jungle Ring of Eluding (12016, suffix 1771) | 19.2 |  |  |  | 19.2 | 27.4 | 18.8 | 27.0 | 18.0 | 33.5 | 17.5 | top |  |
| 30 | Dark Iron Ring of Eluding (11945, suffix 1766) | 18.2 |  |  |  | 18.2 | 26.0 | 17.9 | 25.6 | 17.0 | 31.9 | 16.6 | top |  |
| 31 | Arctic Ring of Eluding (12014, suffix 1766) | 18.2 |  |  |  | 18.2 | 26.0 | 17.9 | 25.6 | 17.0 | 31.9 | 16.6 | top |  |
| 33 | Innervating Band (18701) | 22.9 |  |  |  | 22.9 | 29.7 | 22.5 | 29.8 | 24.7 | 31.5 | 21.6 | top |  |
| 34 | Ezra's Seal of Authenticity (276396) | 25.8 |  |  |  | 25.8 | 28.9 | 25.3 | 29.2 | 22.8 | 31.1 | 22.0 | top |  |
| 35 | Myrmidon's Signet (2246) | 26.2 |  |  |  | 26.2 | 30.3 | 25.9 | 30.9 | 27.7 | 29.1 | 25.2 | top, guide |  |
| 36 | Band of the Steadfast Hero (22331) | 27.1 |  |  |  | 27.1 | 27.6 | 26.6 | 27.8 | 21.4 | 30.0 | 20.3 | top |  |
| 38 | Purified Loop (278927) | 26.6 |  |  |  | 26.6 | 27.4 | 25.6 | 27.9 | 22.4 | 29.4 | 21.9 | top |  |
| 39 | Naglering (11669) | 23.2 | 3.9 |  |  | 27.1 | 28.2 | 26.8 | 28.7 | 23.4 | 29.2 | 22.1 | top |  |
| 57 | Band of Flesh (13373) | 22.6 |  |  |  | 22.6 | 25.4 | 22.2 | 26.2 | 23.9 | 23.2 | 21.7 | top |  |
| 62 | Dragonslayer's Signet (18403) | 21.8 |  |  |  | 21.8 | 23.4 | 21.2 | 22.9 | 22.8 | 23.6 | 24.8 | top |  |
| 63 | Ring of Feral Hunger (279512) | 22.9 |  |  |  | 22.9 | 23.5 | 22.1 | 24.4 | 23.8 | 22.8 | 24.6 | top |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 28.6 |  |  |  | 28.6 | 31.1 | 27.0 | 30.6 | 18.4 | 41.7 | 19.8 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top, guide: unmodelled use | yes |
| 3 | Seed of Eternity (278208) | 28.9 |  |  |  | 28.9 | 29.1 | 28.3 | 29.1 | 20.6 | 33.5 | 19.2 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 25.3 |  |  |  | 25.3 | 24.4 | 24.7 | 23.8 | 13.4 | 32.5 | 13.5 | top, guide |  |
| 5 | Prism of Duality (278304) | 6.3 | 4.6 |  |  | 10.9 | 29.7 | 10.7 | 11.8 | 10.8 | 11.0 | 10.9 | top |  |
| 6 | Eye of the Beast (13968) | 5.5 | 22.1 |  |  | 27.6 | 28.4 | 27.9 | 27.0 | 27.4 | 29.5 | 29.1 | top |  |
| 7 | Adaptive Combat Assistant (272437) | 14.6 | 4.5 |  |  | 19.1 | 29.1 | 17.8 | 23.6 | 23.9 | 24.6 | 21.9 | top |  |
| 8 | Chained Essence of Eranikus (10455) | 0.0 | 28.4 |  |  | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | 28.4 | top, guide |  |
| 9 | The Hanging Thread (278939) | 21.5 |  |  |  | 21.5 | 21.4 | 21.4 | 23.4 | 22.2 | 15.7 | 16.9 | top |  |
| 10 | Smolderweb's Eye (13213) | 5.9 |  |  |  | 5.9 | 21.2 | 5.7 | 6.5 | 5.5 | 5.7 | 5.8 | top |  |
| 11 | Smotts' Compass (4130) | 11.5 |  |  |  | 11.5 | 16.5 | 11.2 | 16.2 | 9.8 | 20.8 | 10.2 | top |  |
| 12 | Mark of Tyranny (13966) | 11.5 |  |  |  | 11.5 | 16.5 | 11.2 | 16.2 | 9.8 | 20.8 | 10.2 | top, guide |  |
| 13 | Frostwolf Insignia Rank 3 (17906) | 11.5 |  |  |  | 11.5 | 16.5 | 11.2 | 16.2 | 9.8 | 20.8 | 10.2 | top, unvalued: unmodelled use |  |
| 14 | Frostwolf Insignia Rank 4 (17907) | 11.5 |  |  |  | 11.5 | 16.5 | 11.2 | 16.2 | 9.8 | 20.8 | 10.2 | top, unvalued: unmodelled use |  |
| 15 | Frostwolf Insignia Rank 5 (17908) | 11.5 |  |  |  | 11.5 | 16.5 | 11.2 | 16.2 | 9.8 | 20.8 | 10.2 | top, unvalued: unmodelled use |  |
| 16 | Arena Grand Master (19024) | 11.5 |  |  |  | 11.5 | 16.5 | 11.2 | 16.2 | 9.8 | 20.8 | 10.2 | top, unvalued: unmodelled use |  |
| 17 | Infernal Lasso (219345) | 2.5 | 18.1 |  |  | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | top |  |
| 18 | The Lion Horn of Stormwind (14557) | 15.6 |  |  |  | 15.6 | 14.9 | 15.2 | 14.7 | 8.2 | 20.0 | 8.3 | top |  |
| 19 | Blackhand's Breadth (13965) | 5.5 | 12.0 |  |  | 17.4 | 18.3 | 17.9 | 16.9 | 17.2 | 19.4 | 19.0 | top |  |
| 20 | Darkmoon Card: Heroism (19287) | 0.0 | 18.9 |  |  | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | top |  |
| 21 | Everlook Pathcarver (274759) | 2.5 | 16.2 |  |  | 18.7 | 17.6 | 18.7 | 18.1 | 17.7 | 17.8 | 18.2 | top |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 17.2 |  |  | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | top |  |
| 24 | Demon's Blood (10779) | 15.7 |  |  |  | 15.7 | 14.8 | 15.5 | 16.2 | 12.5 | 13.2 | 8.1 | top |  |
| 25 | Shen'dralar Relic (277559) | 13.5 |  |  |  | 13.5 | 13.8 | 13.4 | 15.2 | 13.9 | 10.2 | 11.0 | top |  |
| 26 | Fingerbreaker Stamp (276743) | 11.7 |  |  |  | 11.7 | 11.2 | 11.4 | 11.0 | 6.2 | 15.0 | 6.2 | top |  |
| 27 | Relentless Raider's Seal (272060) | 12.3 |  |  |  | 12.3 | 12.9 | 12.2 | 13.9 | 12.9 | 9.9 | 10.6 | top |  |
| 28 | Scalding Flamehoof (280074) | 10.5 |  |  |  | 10.5 | 12.3 | 10.1 | 12.7 | 11.2 | 12.9 | 10.9 | top |  |
| 29 | Defiler's Talisman (20072) | 11.3 |  |  |  | 11.3 | 12.4 | 11.2 | 12.9 | 12.2 | 10.2 | 10.6 | top, unvalued: unmodelled use |  |
| 31 | Ultra-Flash Shadow Reflector (18639) | 10.6 |  |  |  | 10.6 | 9.8 | 10.6 | 11.8 | 11.2 | 4.3 | 5.2 | unvalued: unmodelled use |  |
| 32 | Parachute-Priest Pager (274761) | 10.6 |  |  |  | 10.6 | 9.8 | 10.6 | 11.8 | 11.2 | 4.3 | 5.2 | top |  |
| 34 | Darkspear Voodoo Seal (272061) | 11.8 |  |  |  | 11.8 | 11.0 | 11.1 | 11.6 | 10.8 | 9.8 | 11.3 | top |  |
| 35 | Weakness Analyzer (272438) | 5.8 | 6.0 |  |  | 11.7 | 11.4 | 11.7 | 11.5 | 11.7 | 11.6 | 11.7 | top |  |
| 36 | Mark of the Chosen (17774) | 0.0 | 10.9 |  |  | 10.9 | 10.9 | 10.9 | 10.9 | 10.9 | 10.9 | 10.9 | top |  |
| 37 | Defiler's Talisman (21115) | 9.4 |  |  |  | 9.4 | 10.3 | 9.3 | 10.8 | 10.2 | 8.5 | 8.8 | unvalued: unmodelled use |  |
| 38 | Cannonball Runner (13382) | 2.6 |  |  |  | 2.6 | 10.4 | 2.5 | 3.0 | 2.6 | 2.6 | 2.6 | unvalued: unmodelled use |  |
| 46 | Flamebreak Talisman (280071) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | current |  |
| 64 | Vigilance Charm (18370) | 3.1 |  |  |  | 3.1 | 2.9 | 3.1 | 2.9 | 2.8 | 3.2 | 3.5 | guide |  |
| 74 | Heart of Noxxion (17744) | 1.4 |  |  |  | 1.4 | 0.8 | 1.4 | 1.1 | 0.8 | 0.9 | 1.2 | unvalued: unmodelled use |  |
| 77 | Ankh of Life (1713) | 0.8 |  |  |  | 0.8 | 0.9 | 0.6 | 1.2 | 1.1 | 0.6 | 0.8 | unvalued: unmodelled use |  |
| 80 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (32 of 599 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 200.2 |  |  | 200.2 | 200.2 | 200.2 | 200.2 | 200.2 | 200.2 | 200.2 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 33.5 |  | 59.5 |  | 93.0 | 106.8 | 91.6 | 101.0 | 99.0 | 102.2 | 95.5 | top |  |
| 3 | Greenhammer (279261) | 24.2 |  | 44.8 |  | 69.1 | 89.0 | 68.5 | 74.5 | 70.5 | 73.1 | 67.9 | top, guide |  |
| 4 | Secare'alas, Edge of Shattering Skies (278461) | 14.4 | 4.4 | 46.0 |  | 64.8 | 85.9 | 64.5 | 66.9 | 65.3 | 64.2 | 64.3 | top |  |
| 5 | Amalgamation Splitter (280207) | 21.9 |  | 53.0 |  | 74.9 | 81.3 | 74.5 | 81.5 | 76.7 | 82.9 | 73.6 | top |  |
| 6 | Eskhandar's Right Claw (18203) | 0.0 | 5.3 | 74.7 | 2.0 | 82.0 | 82.0 | 82.0 | 82.0 | 82.0 | 82.0 | 82.0 | top |  |
| 7 | Bandalar's Grasp (278209) | 42.8 |  | 21.2 |  | 64.0 | 80.4 | 63.5 | 64.6 | 64.5 | 62.9 | 63.5 | top |  |
| 8 | Edge of Obsession (278670) | 19.1 |  | 42.5 |  | 61.6 | 67.8 | 61.4 | 67.8 | 63.1 | 70.0 | 60.5 | top |  |
| 9 | Lefty's Brass Knuckle (22317) | 14.1 |  | 48.1 |  | 62.2 | 66.8 | 62.0 | 66.5 | 62.8 | 69.9 | 61.9 | top |  |
| 10 | Riftbite (278665) | 0.0 |  | 68.3 |  | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | top |  |
| 11 | Flurry Axe (871) | 0.0 | 22.0 | 45.5 |  | 67.5 | 67.5 | 67.5 | 67.5 | 67.5 | 67.5 | 67.5 | top |  |
| 12 | Dreadmire Hatchet (278227) | 10.4 |  | 56.4 |  | 66.8 | 67.1 | 66.7 | 67.4 | 66.9 | 66.2 | 66.8 | top |  |
| 13 | Dream's Divide (279513) | 46.8 |  | 5.0 |  | 51.8 | 67.2 | 50.9 | 53.4 | 52.9 | 50.9 | 52.5 | top |  |
| 14 | Beastbreaker (278222) | 9.1 |  | 56.5 |  | 65.5 | 66.0 | 65.5 | 66.2 | 65.8 | 64.8 | 65.1 | top |  |
| 15 | Hand of Edward the Odd (2243) | 33.9 | -0.1 | 29.8 |  | 63.5 | 62.2 | 62.2 | 63.2 | 64.2 | 63.8 | 65.9 | top, guide |  |
| 16 | Bone Slicing Hatchet (18737) | 17.2 |  | 39.8 |  | 57.0 | 62.6 | 56.6 | 62.5 | 58.3 | 64.7 | 56.0 | top |  |
| 17 | Bloodfist (11744) | 7.3 | 9.2 | 45.4 |  | 61.9 | 62.2 | 61.8 | 62.5 | 62.1 | 61.2 | 61.5 | top |  |
| 18 | Ironfoe (11684) | 0.0 | 28.9 | 32.9 |  | 61.8 | 61.8 | 61.8 | 61.8 | 61.8 | 61.8 | 61.8 | top, guide |  |
| 19 | Deepscar Knucklebreaker (278555) | 9.9 |  | 50.2 |  | 60.1 | 60.8 | 60.3 | 60.3 | 60.1 | 60.5 | 60.6 | top |  |
| 20 | The Jaw Breaker (22322) | 6.3 |  | 52.5 |  | 58.8 | 59.5 | 59.1 | 58.1 | 58.4 | 60.6 | 60.3 | top |  |
| 22 | Well Balanced Axe (18347) | 19.1 |  | 32.4 |  | 51.4 | 56.6 | 51.1 | 56.8 | 52.9 | 57.5 | 50.2 | top |  |
| 23 | Blood Talon (12795) | 0.0 | -3.6 | 59.9 |  | 56.2 | 56.2 | 56.2 | 56.2 | 56.2 | 56.2 | 56.2 | top |  |
| 27 | Masterwork Stormhammer (12794) | 0.0 | 6.2 | 48.5 |  | 54.6 | 54.6 | 54.6 | 54.6 | 54.6 | 54.6 | 54.6 | guide |  |
| 35 | Fist of Stone (17733) | 10.8 |  | 37.4 |  | 48.1 | 49.1 | 47.9 | 49.8 | 49.1 | 47.0 | 47.5 | unvalued: unmodelled chance on hit |  |
| 46 | Hurd Smasher (13198) | 0.0 |  | 45.8 |  | 45.8 | 45.8 | 45.8 | 45.8 | 45.8 | 45.8 | 45.8 | unvalued: unmodelled chance on hit |  |
| 68 | Fist of Stone (17943) | 2.7 |  | 38.6 |  | 41.3 | 41.7 | 41.3 | 41.9 | 41.4 | 41.5 | 41.4 | unvalued: unmodelled chance on hit |  |
| 102 | Julie's Dagger (6660) | 0.0 |  | 32.5 |  | 32.5 | 32.5 | 32.5 | 32.5 | 32.5 | 32.5 | 32.5 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of the Damned (10804) | 3.9 |  | 23.1 |  | 26.9 | 26.8 | 26.9 | 26.8 | 25.1 | 28.1 | 25.1 | unvalued: unmodelled chance on hit |  |
| 125 | Serenity (12781) | 0.0 |  | 27.0 |  | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | unvalued: unmodelled chance on hit |  |
| 141 | Demonfork (12621) | 0.0 |  | 23.9 |  | 23.9 | 23.9 | 23.9 | 23.9 | 23.9 | 23.9 | 23.9 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Dagger (10697) | 2.5 |  | 20.9 |  | 23.4 | 23.1 | 23.4 | 23.1 | 23.1 | 23.2 | 23.4 | unvalued: unmodelled use |  |
| 152 | Keris of Zul'Serak (12582) | 0.0 | -1.2 | 21.6 |  | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | 20.4 | guide |  |

## offhand (53 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 206.8 |  |  |  | 206.8 | 250.4 | 203.8 | 247.5 | 214.9 | 238.0 | 233.8 | top, top shield |  |
| 2 | Barrow Bastion (278992) | 207.8 |  |  |  | 207.8 | 238.6 | 205.3 | 249.3 | 207.6 | 247.4 | 223.4 | top, top shield, current | yes |
| 3 | Bulwark of Lost Seasons (278216) | 209.2 |  |  |  | 209.2 | 237.1 | 206.8 | 248.3 | 209.8 | 243.8 | 226.8 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 192.8 |  |  |  | 192.8 | 220.4 | 191.2 | 230.0 | 200.2 | 222.1 | 216.8 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 171.1 |  |  |  | 171.1 | 197.6 | 169.3 | 208.3 | 179.8 | 208.1 | 204.2 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 173.7 |  |  |  | 173.7 | 195.9 | 171.7 | 204.8 | 170.8 | 204.6 | 185.5 | top, top shield |  |
| 7 | Masterwork Shield of Blocking (10271, suffix 1678) | 143.1 |  |  |  | 143.1 | 178.8 | 141.8 | 186.6 | 130.9 | 201.4 | 159.9 | top, top shield |  |
| 7 | Masterwork Shield of the Defender (10271, suffix 990423) | 156.5 |  |  |  | 156.5 | 177.8 | 154.8 | 186.4 | 159.1 | 181.9 | 172.3 | top |  |
| 7 | Masterwork Shield of the Monkey (10271, suffix 612) | 155.4 |  |  |  | 155.4 | 181.3 | 153.8 | 189.8 | 162.4 | 185.8 | 174.4 | top |  |
| 8 | Hyperion Shield of Blocking (10367, suffix 1678) | 143.1 |  |  |  | 143.1 | 178.8 | 141.8 | 186.6 | 130.9 | 201.4 | 159.9 | top, top shield |  |
| 8 | Hyperion Shield of the Defender (10367, suffix 990423) | 156.5 |  |  |  | 156.5 | 177.8 | 154.8 | 186.4 | 159.1 | 181.9 | 172.3 | top |  |
| 8 | Hyperion Shield of the Monkey (10367, suffix 612) | 155.4 |  |  |  | 155.4 | 181.3 | 153.8 | 189.8 | 162.4 | 185.8 | 174.4 | top |  |
| 9 | Exalted Shield of Blocking (14982, suffix 1678) | 143.1 |  |  |  | 143.1 | 178.8 | 141.8 | 186.6 | 130.9 | 201.4 | 159.9 | top, top shield |  |
| 9 | Exalted Shield of the Defender (14982, suffix 990423) | 156.5 |  |  |  | 156.5 | 177.8 | 154.8 | 186.4 | 159.1 | 181.9 | 172.3 | top |  |
| 9 | Exalted Shield of the Monkey (14982, suffix 612) | 155.4 |  |  |  | 155.4 | 181.3 | 153.8 | 189.8 | 162.4 | 185.8 | 174.4 | top |  |
| 10 | Barrier Shield (18499) | 148.1 |  |  |  | 148.1 | 179.2 | 146.7 | 188.4 | 146.6 | 200.9 | 178.1 | top, top shield |  |
| 11 | Bloodfur Bulwark (280063) | 152.9 |  |  |  | 152.9 | 183.8 | 151.3 | 192.9 | 151.6 | 200.4 | 177.8 | top |  |
| 12 | Mercurial Guard of Blocking (10158, suffix 1678) | 141.1 |  |  |  | 141.1 | 176.4 | 139.8 | 184.2 | 128.8 | 198.8 | 157.4 | top |  |
| 13 | Darrowshire Strongguard (14002) | 166.2 |  |  |  | 166.2 | 188.2 | 164.3 | 197.7 | 167.4 | 193.7 | 182.2 | top, top shield |  |
| 14 | Observer's Shield (18485) | 159.8 |  |  |  | 159.8 | 197.7 | 157.2 | 192.2 | 166.2 | 185.3 | 182.4 | top, top shield |  |
| 15 | Skullflame Shield (1168) | 159.9 | 3.0 |  |  | 162.9 | 185.8 | 161.4 | 196.2 | 169.1 | 186.1 | 181.7 | top, top shield, guide |  |
| 16 | Sacred Protector (16998) | 163.0 |  |  |  | 163.0 | 186.2 | 160.6 | 196.1 | 170.1 | 187.8 | 184.8 | top, top shield |  |
| 17 | Antique Bulwark (281637) | 164.6 |  |  |  | 164.6 | 185.8 | 162.7 | 194.3 | 163.4 | 191.3 | 175.7 | top, top shield |  |
| 18 | Rattlecage Buckler (14528) | 161.7 |  |  |  | 161.7 | 183.9 | 159.3 | 194.2 | 168.4 | 185.2 | 182.5 | top, top shield |  |
| 19 | Raptorscale Bulwark (280014) | 160.4 |  |  |  | 160.4 | 183.8 | 158.2 | 192.9 | 163.6 | 191.2 | 181.1 | top |  |
| 20 | Draconian Aegis of the Legion (22336) | 160.0 |  |  |  | 160.0 | 182.7 | 158.4 | 192.1 | 166.2 | 185.2 | 180.8 | top |  |
| 21 | Triumphant Shield of the Monkey (15687, suffix 614) | 156.4 |  |  |  | 156.4 | 182.3 | 154.8 | 190.9 | 163.4 | 186.7 | 175.3 | top |  |
| 22 | Intricately Runed Shield (18696) | 155.6 |  |  |  | 155.6 | 179.7 | 154.1 | 189.5 | 163.3 | 190.8 | 187.1 | top, top shield |  |
| 23 | Avalanchion's Stony Hide (18673) | 156.5 |  |  |  | 156.5 | 180.1 | 154.9 | 189.7 | 164.0 | 185.2 | 181.6 | top |  |
| 24 | Husk of Nerub'enkan (13529) | 158.4 |  |  |  | 158.4 | 179.9 | 156.8 | 189.4 | 162.1 | 182.7 | 175.9 | top |  |
| 25 | Crest of Supremacy (10835) | 158.7 |  |  |  | 158.7 | 181.1 | 156.4 | 189.3 | 160.2 | 188.2 | 173.7 | top |  |
| 26 | Burrow Barricade (274418) | 156.4 |  |  |  | 156.4 | 179.2 | 154.8 | 188.4 | 162.9 | 178.8 | 174.8 | top |  |
| 27 | Argent Defender (13243) | 155.8 |  |  |  | 155.8 | 178.8 | 154.2 | 188.1 | 162.3 | 180.2 | 175.9 | top |  |
| 28 | Demon Guard of Blocking (10366, suffix 1675) | 138.2 |  |  |  | 138.2 | 169.4 | 136.9 | 177.1 | 130.1 | 186.9 | 154.9 | top |  |
| 29 | Dreadguard's Protector (18756) | 155.8 |  |  |  | 155.8 | 177.8 | 154.3 | 186.8 | 161.2 | 180.9 | 177.0 | top |  |
| 38 | Petrified Bark Shield (18352) | 145.2 |  |  |  | 145.2 | 167.8 | 143.8 | 177.3 | 151.8 | 180.6 | 176.8 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 20.9 |  |  |  | 20.9 | 26.4 | 20.6 | 26.6 | 22.6 | 26.9 | 19.6 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 20.9 |  |  |  | 20.9 | 26.4 | 20.6 | 26.6 | 22.6 | 26.9 | 19.6 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 20.9 |  |  |  | 20.9 | 26.4 | 20.6 | 26.6 | 22.6 | 26.9 | 19.6 | top held |  |
| 95 | Skull of Burning Shadows (13524) | 10.6 |  |  |  | 10.6 | 25.8 | 10.3 | 11.9 | 10.8 | 7.5 | 7.9 | top held |  |
| 96 | Tome of Knowledge (13385) | 20.4 |  |  |  | 20.4 | 24.1 | 19.6 | 24.6 | 21.6 | 25.6 | 21.4 | top held |  |
| 97 | Despair's End (278405) | 22.8 |  |  |  | 22.8 | 23.9 | 21.6 | 25.1 | 24.4 | 22.4 | 24.3 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 19.1 |  |  |  | 19.1 | 23.9 | 18.7 | 24.2 | 20.6 | 24.4 | 17.9 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 19.1 |  |  |  | 19.1 | 23.9 | 18.7 | 24.2 | 20.6 | 24.4 | 17.9 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 19.1 |  |  |  | 19.1 | 23.9 | 18.7 | 24.2 | 20.6 | 24.4 | 17.9 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 19.1 |  |  |  | 19.1 | 23.9 | 18.7 | 24.2 | 20.6 | 24.4 | 17.9 | top held |  |
| 102 | Tome of the Darkspear Prophecy (272087) | 20.9 |  |  |  | 20.9 | 22.4 | 20.2 | 23.4 | 22.5 | 19.9 | 21.2 | top held |  |
| 106 | Arachnidian Branch of Agility (15985, suffix 212) | 13.4 |  |  |  | 13.4 | 19.1 | 13.2 | 18.8 | 14.4 | 22.3 | 12.7 | top held |  |
| 109 | Ancient Cornerstone Grimoire (17067) | 19.5 |  |  |  | 19.5 | 19.9 | 18.2 | 20.9 | 20.8 | 19.7 | 21.6 | top held, unvalued: unmodelled use |  |
| 121 | Book of the Dead (13353) | 13.3 |  |  |  | 13.3 | 14.0 | 11.9 | 15.1 | 14.7 | 13.7 | 15.7 | unvalued: unmodelled use |  |
| 132 | Furbolg Medicine Pouch (16768) | 9.4 |  |  |  | 9.4 | 10.3 | 9.3 | 10.8 | 10.2 | 8.5 | 8.8 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 2.6 | 2.5 | 2.7 | 2.8 | 2.5 | 2.6 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -11.6 |  |  |  | -11.6 | -17.5 | -12.0 | -16.6 | -12.2 | -20.9 | -9.8 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

