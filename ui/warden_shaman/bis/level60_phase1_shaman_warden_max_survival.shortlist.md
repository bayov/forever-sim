# Shortlist: shaman_warden_max_survival

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a7f88bd64ff491817467`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.7% (above 8% hit), Defense 360.0 (below 440 Defense), miss+dodge+parry+block 60.3% (below uncrushable).

Final set: hit 9.5% (above 8% hit), Defense 374.0 (below 440 Defense), miss+dodge+parry+block 64.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 26.5426, Parry 25.8975, Dodge 22.9942, Crit 10.9276, Hit 10.5525, SpellHaste -4.0935
- below 8% hit: Expertise 44.7669, Hit 41.8405, Dodge 32.9770, Parry 32.4024, Crit 12.5409, MeleeHaste 10.1207
- above 8% hit: Expertise 24.0906, Parry 23.5280, Dodge 22.4432, Crit 11.6366, Hit 10.1270, Defense 3.8038
- below 440 Defense: Expertise 34.6349, Dodge 32.5440, Parry 31.9548, Hit 12.0487, MeleeHaste 9.8197, Crit 9.7431
- above 440 Defense: Expertise 35.2605, Parry 20.2799, Dodge 19.4960, MeleeHaste 10.9926, Crit 10.4456, Hit 10.3802
- below uncrushable: Parry 43.3344, Dodge 41.6125, Expertise 36.3983, Block 18.8219, Crit 14.7733, Hit 10.6890
- above uncrushable: Expertise 31.6054, Parry 22.9160, Dodge 20.4996, Crit 13.9631, Hit 10.5525, MeleeHaste 9.9671

## head (38 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 168.4 |  |  |  | 168.4 | 244.3 | 163.7 | 209.4 | 177.8 | 210.1 | 168.4 | top | yes |
| 2 | Mask of Festering Madness (278237) | 129.7 |  |  |  | 129.7 | 193.9 | 127.7 | 160.8 | 136.2 | 158.5 | 122.4 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 151.7 |  |  |  | 151.7 | 193.0 | 149.0 | 180.5 | 163.7 | 191.7 | 159.8 | top |  |
| 4 | Roostkeeper's Visage (278273) | 166.6 |  |  |  | 166.6 | 188.1 | 162.3 | 182.8 | 157.4 | 182.5 | 148.8 | top |  |
| 5 | Howling Peak Helm (279515) | 147.9 |  |  |  | 147.9 | 178.9 | 143.0 | 183.3 | 157.1 | 184.5 | 151.3 | top |  |
| 6 | Spiritcaller Headdress (280963) | 137.0 |  |  | 7.1 | 144.1 | 184.5 | 140.8 | 163.6 | 151.6 | 136.6 | 138.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Starsong Circlet (278457) | 118.4 |  |  |  | 118.4 | 181.1 | 115.0 | 134.3 | 126.1 | 110.7 | 113.2 | top |  |
| 8 | Mask of the Dreadmother (278936) | 153.3 |  |  |  | 153.3 | 170.2 | 150.9 | 172.6 | 140.7 | 178.5 | 131.9 | top |  |
| 9 | Helm of the Murkwatch (278417) | 129.7 |  |  |  | 129.7 | 176.9 | 125.2 | 147.4 | 135.6 | 130.1 | 133.9 | top |  |
| 10 | Spiritcaller Crown (280957) | 149.9 |  |  | 3.4 | 153.3 | 175.5 | 148.2 | 173.6 | 163.2 | 161.1 | 161.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Helm of Narv (2245) | 143.1 |  |  |  | 143.1 | 168.4 | 141.2 | 172.8 | 150.8 | 161.6 | 137.8 | top, current |  |
| 12 | Mask of the Unforgiven (13404) | 97.9 |  |  |  | 97.9 | 166.0 | 96.6 | 105.2 | 88.5 | 107.2 | 88.6 | top |  |
| 13 | Outlaw's Collar (279253) | 136.9 |  |  |  | 136.9 | 164.8 | 136.2 | 163.6 | 144.6 | 164.6 | 135.7 | top |  |
| 14 | Beaststalker's Cap (16677) | 126.2 |  |  | 7.8 | 134.1 | 159.0 | 130.3 | 163.3 | 142.0 | 159.6 | 134.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Black Dragonscale Helm (252605) | 120.5 |  |  |  | 120.5 | 144.2 | 114.6 | 145.3 | 126.3 | 159.7 | 136.3 | top |  |
| 16 | Dinofrill Casque (280019) | 129.8 |  |  |  | 129.8 | 154.9 | 128.8 | 155.7 | 136.4 | 152.7 | 128.6 | top, guide |  |
| 17 | Helmet of Ten Storms (16947) | 137.4 |  |  |  | 137.4 | 148.7 | 133.1 | 154.8 | 143.8 | 137.6 | 142.5 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Backwood Helm (18421) | 121.1 |  |  |  | 121.1 | 145.7 | 118.6 | 146.7 | 127.4 | 149.9 | 124.8 | top, guide |  |
| 19 | Warbear Helm (252485) | 121.1 |  |  |  | 121.1 | 140.2 | 119.5 | 143.7 | 127.6 | 134.1 | 117.2 | top |  |
| 20 | Shapeshifter's Helm (270117) | 109.8 |  |  |  | 109.8 | 127.4 | 106.3 | 128.9 | 102.6 | 141.0 | 98.4 | top |  |
| 21 | Savage Gladiator Helm (11729) | 114.5 |  |  | 3.5 | 118.0 | 137.0 | 116.5 | 140.8 | 124.1 | 130.4 | 114.6 | top, guide |  |
| 22 | Tattered Leather Hood (18698) | 94.6 |  |  |  | 94.6 | 140.8 | 92.9 | 113.8 | 100.2 | 103.6 | 90.7 | top |  |
| 23 | Phantomspeaker Mask (278450) | 123.6 |  |  |  | 123.6 | 134.9 | 119.2 | 138.7 | 129.2 | 129.8 | 134.0 | top |  |
| 24 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 110.1 |  |  |  | 110.1 | 133.9 | 108.6 | 136.9 | 116.7 | 132.5 | 106.3 | top |  |
| 25 | Face of The Five Thunders (227021) | 118.2 |  |  | 7.6 | 125.8 | 133.5 | 122.6 | 135.8 | 127.4 | 130.9 | 135.0 | top |  |
| 26 | Dreamcaller's Visage (278206) | 123.4 |  |  |  | 123.4 | 128.7 | 118.4 | 134.5 | 123.6 | 119.4 | 125.9 | top |  |
| 27 | Spiritcaller Helmet (280951) | 119.3 |  |  | 1.7 | 121.0 | 126.5 | 115.4 | 133.7 | 122.5 | 118.7 | 125.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Shadowcraft Cap (16707) | 101.0 |  |  | 7.8 | 108.8 | 130.8 | 106.8 | 133.4 | 115.5 | 130.8 | 104.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Coif of The Five Thunders (227002) | 112.2 |  |  | 7.6 | 119.8 | 128.7 | 116.2 | 132.6 | 125.6 | 123.4 | 126.7 | top |  |
| 35 | Crown of The Five Thunders (227013) | 106.1 |  |  | 7.6 | 113.7 | 123.7 | 110.4 | 126.5 | 118.3 | 118.8 | 121.8 | set partner |  |
| 50 | Coif of Elements (16667) | 94.4 |  |  | 8.8 | 103.2 | 110.1 | 98.6 | 115.6 | 107.5 | 106.3 | 111.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defias Enforcer's Mask (287019) | 89.5 |  |  |  | 89.5 | 112.8 | 86.3 | 105.4 | 100.6 | 96.0 | 92.3 | unvalued: set not in the sim |  |
| 100 | Wildheart Cowl (16720) | 62.1 |  |  | 11.5 | 73.6 | 77.5 | 69.5 | 81.7 | 77.3 | 75.4 | 80.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mask (16698) | 64.3 |  |  | 8.8 | 73.1 | 76.5 | 68.7 | 80.5 | 77.6 | 74.0 | 80.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Crown (16686) | 55.9 |  |  | 8.8 | 64.8 | 67.1 | 60.0 | 70.6 | 68.3 | 68.5 | 75.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Crown (16693) | 58.0 |  |  | 8.8 | 66.8 | 70.1 | 62.2 | 74.0 | 71.1 | 68.2 | 74.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Twilight Cultist Cowl (20408) | 8.6 |  |  |  | 8.6 | 9.7 | 8.5 | 10.2 | 8.8 | 9.0 | 8.7 | unvalued: set not in the sim |  |
| 185 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 60.7 |  |  |  | 60.7 | 122.3 | 59.3 | 75.2 | 63.9 | 74.0 | 58.0 | top |  |
| 2 | Locket of Forbidden Love (279498) | 81.0 |  |  |  | 81.0 | 111.5 | 79.0 | 97.6 | 92.0 | 107.4 | 88.3 | top |  |
| 3 | Gorget of Remorse (278475) | 70.9 |  |  |  | 70.9 | 108.2 | 67.7 | 83.2 | 81.2 | 79.8 | 76.0 | top |  |
| 4 | Great Bear's Mark (278323) | 83.8 |  |  |  | 83.8 | 103.5 | 80.4 | 94.4 | 85.0 | 96.4 | 78.7 | top |  |
| 5 | Oath of Elune (278538) | 81.5 |  |  |  | 81.5 | 93.6 | 79.9 | 94.3 | 71.1 | 102.4 | 68.3 | top, current | yes |
| 6 | Talisman of Evasion (13177) | 61.7 |  |  |  | 61.7 | 77.2 | 60.4 | 75.9 | 48.4 | 97.1 | 47.5 | top, guide |  |
| 7 | Skywarden Pendant (278298) | 52.3 |  |  |  | 52.3 | 95.9 | 51.6 | 64.7 | 54.7 | 69.7 | 51.7 | top |  |
| 8 | Horn of Ve'han (275736) | 52.1 |  |  |  | 52.1 | 93.8 | 50.8 | 55.6 | 44.2 | 55.9 | 41.7 | top |  |
| 9 | Onyxia Tooth Pendant (18404) | 50.0 |  |  |  | 50.0 | 90.0 | 49.8 | 57.8 | 51.6 | 61.3 | 51.3 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 61.6 |  |  |  | 61.6 | 78.1 | 60.7 | 78.3 | 65.3 | 84.0 | 59.1 | top, guide |  |
| 11 | Evil Eye Pendant (18381) | 56.1 |  |  |  | 56.1 | 67.0 | 54.9 | 65.8 | 45.5 | 82.8 | 41.7 | top, guide |  |
| 12 | Star of Mystaria (12103) | 32.7 |  |  |  | 32.7 | 74.6 | 30.6 | 37.3 | 34.3 | 32.4 | 34.5 | top |  |
| 13 | Verek's Collar (11755) | 51.7 |  |  |  | 51.7 | 62.2 | 50.6 | 62.1 | 43.4 | 72.4 | 43.3 | top, guide |  |
| 14 | Prismatic Pendant of Eluding (12048, suffix 1772) | 40.3 |  |  |  | 40.3 | 57.4 | 39.4 | 56.6 | 38.1 | 70.3 | 36.8 | top |  |
| 14 | Prismatic Pendant of the Defender (12048, suffix 990423) | 42.0 |  |  |  | 42.0 | 43.5 | 41.3 | 44.3 | 36.6 | 44.2 | 33.3 | top |  |
| 14 | Prismatic Pendant of the Monkey (12048, suffix 612) | 40.0 |  |  |  | 40.0 | 50.6 | 39.3 | 51.0 | 43.2 | 52.0 | 37.6 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 35.9 |  |  |  | 35.9 | 69.7 | 34.9 | 41.3 | 38.1 | 33.4 | 34.3 | top |  |
| 16 | Pendant of Celerity (22340) | 29.8 |  |  |  | 29.8 | 69.0 | 29.0 | 38.8 | 31.1 | 42.5 | 28.7 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 34.9 |  |  |  | 34.9 | 67.1 | 33.1 | 38.6 | 36.4 | 35.0 | 37.1 | top |  |
| 18 | Jungle Necklace of Eluding (12046, suffix 1769) | 38.4 |  |  |  | 38.4 | 54.7 | 37.5 | 54.0 | 36.0 | 67.1 | 35.0 | top |  |
| 19 | King's Covenant (278495) | 32.9 |  |  |  | 32.9 | 66.5 | 31.5 | 34.3 | 33.2 | 33.8 | 35.2 | top |  |
| 20 | Scout's Medallion (19534) | 47.7 |  |  |  | 47.7 | 61.5 | 46.9 | 61.8 | 51.4 | 64.7 | 44.8 | top |  |
| 21 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 36.4 |  |  |  | 36.4 | 52.0 | 35.7 | 51.3 | 34.0 | 63.9 | 33.2 | top |  |
| 22 | Swamp Pendant of Eluding (12045, suffix 1767) | 36.4 |  |  |  | 36.4 | 52.0 | 35.7 | 51.3 | 34.0 | 63.9 | 33.2 | top |  |
| 23 | Beads of Ogre Might (22150) | 30.4 |  |  |  | 30.4 | 62.4 | 29.9 | 33.2 | 30.5 | 28.9 | 29.6 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 52.2 |  |  |  | 52.2 | 51.9 | 51.0 | 51.7 | 34.9 | 61.9 | 33.1 | top |  |
| 25 | Arctic Pendant of Eluding (12044, suffix 1764) | 34.5 |  |  |  | 34.5 | 49.3 | 33.8 | 48.6 | 31.9 | 60.7 | 31.4 | top |  |
| 28 | Obsidian Pendant of Eluding (12035, suffix 1760) | 32.6 |  |  |  | 32.6 | 46.6 | 31.9 | 45.9 | 29.8 | 57.5 | 29.6 | top |  |
| 29 | Granite Necklace of Eluding (12036, suffix 1760) | 32.6 |  |  |  | 32.6 | 46.6 | 31.9 | 45.9 | 29.8 | 57.5 | 29.6 | top |  |
| 30 | Artifact Seeker's Pendant (277202) | 47.4 |  |  |  | 47.4 | 55.9 | 46.8 | 56.9 | 50.2 | 55.1 | 45.5 | top |  |
| 31 | Whisperchain Amulet (278453) | 52.1 |  |  |  | 52.1 | 55.2 | 52.4 | 55.6 | 54.3 | 47.2 | 48.2 | top |  |
| 33 | Shockseed Amulet (278546) | 50.5 |  |  |  | 50.5 | 54.4 | 50.9 | 54.4 | 54.1 | 47.5 | 47.2 | top |  |
| 39 | Woven Ivy Necklace (19159) | 39.9 |  |  |  | 39.9 | 48.6 | 39.3 | 49.2 | 42.4 | 49.6 | 38.2 | top |  |
| 40 | Mark of Captivity (287024) | 44.4 |  |  |  | 44.4 | 45.2 | 43.7 | 45.8 | 36.4 | 47.7 | 34.0 | top |  |
| 41 | Eskhandar's Collar (18205) | 39.7 |  |  | 4.1 | 43.7 | 47.0 | 44.2 | 45.2 | 44.3 | 45.0 | 45.3 | top |  |
| 42 | Umbrinoth's Heart (278913) | 41.1 |  |  |  | 41.1 | 43.0 | 38.8 | 45.2 | 44.0 | 39.9 | 43.3 | top |  |
| 43 | Lady Maye's Pendant (14558) | 38.8 |  |  |  | 38.8 | 40.1 | 35.8 | 42.3 | 41.5 | 40.1 | 44.8 | top |  |
| 45 | Riptide Pendant (278933) | 40.5 |  |  |  | 40.5 | 43.1 | 40.9 | 41.2 | 40.5 | 42.9 | 43.6 | top |  |
| 80 | Lei of Lilies (1315) | 21.0 |  |  |  | 21.0 | 23.0 | 20.1 | 24.6 | 23.3 | 18.5 | 19.8 | unvalued: unmodelled use |  |

## shoulder (41 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 132.1 |  |  |  | 132.1 | 190.4 | 128.0 | 161.6 | 139.0 | 158.5 | 134.6 | top |  |
| 2 | Spiritcaller Spaulders (280956) | 136.0 |  |  | 3.4 | 139.3 | 166.4 | 133.9 | 160.5 | 151.4 | 150.9 | 148.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 3 | Darkspear Epaulets (272106) | 127.8 |  |  |  | 127.8 | 159.0 | 126.9 | 158.4 | 134.1 | 165.7 | 127.1 | top, guide | yes |
| 4 | Defiler's Chain Pauldrons (20158) | 126.4 |  |  | 5.5 | 131.9 | 156.6 | 127.8 | 160.8 | 139.6 | 158.9 | 134.5 | top, current |  |
| 5 | Pauldrons of the Hollow God (278431) | 105.5 |  |  |  | 105.5 | 159.4 | 100.9 | 119.6 | 109.1 | 109.7 | 113.2 | top |  |
| 6 | Mantle of the Greatstag (278212) | 136.3 |  |  |  | 136.3 | 150.0 | 134.0 | 151.9 | 121.2 | 159.2 | 113.3 | top |  |
| 7 | Skullforged Pauldrons (278925) | 123.4 |  |  |  | 123.4 | 149.0 | 119.0 | 152.9 | 130.5 | 155.0 | 127.9 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 97.4 |  |  |  | 97.4 | 147.8 | 95.7 | 120.2 | 102.0 | 117.6 | 93.4 | top |  |
| 9 | Darkspear Pauldrons (272105) | 105.5 |  |  |  | 105.5 | 133.6 | 104.8 | 131.9 | 111.3 | 142.3 | 104.5 | top |  |
| 10 | Defiler's Mail Pauldrons (20203) | 117.9 |  |  | 5.5 | 123.4 | 136.9 | 118.8 | 141.6 | 126.0 | 136.4 | 128.1 | top |  |
| 11 | Defiler's Leather Shoulders (20194) | 110.1 |  |  | 5.5 | 115.6 | 137.0 | 114.2 | 139.7 | 120.6 | 136.5 | 112.0 | top |  |
| 12 | Spaulders of The Five Thunders (227019) | 105.1 |  |  | 7.6 | 112.7 | 137.3 | 107.9 | 131.0 | 124.0 | 124.5 | 121.8 | top |  |
| 13 | Pauldrons of The Five Thunders (227003) | 90.5 |  |  | 7.6 | 98.1 | 136.0 | 95.2 | 110.2 | 101.2 | 100.0 | 101.8 | top |  |
| 14 | Twin Fang Mantle (278660) | 102.7 |  |  |  | 102.7 | 134.2 | 99.8 | 122.0 | 107.1 | 120.9 | 105.1 | top |  |
| 15 | Auroral Epaulets (278607) | 65.7 |  |  |  | 65.7 | 133.3 | 63.1 | 72.6 | 66.4 | 68.4 | 69.7 | top |  |
| 16 | Defiler's Lizardhide Shoulders (20175) | 106.7 |  |  | 4.7 | 111.4 | 127.8 | 108.5 | 131.5 | 116.2 | 126.8 | 113.0 | top |  |
| 17 | Spiritcaller Mantle (280962) | 111.6 |  |  | 7.1 | 118.7 | 128.0 | 116.1 | 130.8 | 122.0 | 123.5 | 125.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Stratholme Militia Shoulderguard (18742) | 99.5 |  |  |  | 99.5 | 123.5 | 97.3 | 125.7 | 105.3 | 128.5 | 98.8 | top |  |
| 19 | Deepburn Mantle (278946) | 75.4 |  |  |  | 75.4 | 126.8 | 75.0 | 81.1 | 76.7 | 77.6 | 77.2 | top |  |
| 20 | Bone Golem Shoulders (18686) | 98.9 |  |  |  | 98.9 | 120.6 | 95.9 | 123.4 | 104.6 | 125.2 | 100.8 | top, guide |  |
| 21 | Skyhowl Spaulder (278959) | 87.5 |  |  |  | 87.5 | 124.0 | 85.2 | 100.1 | 92.3 | 84.3 | 84.4 | top |  |
| 22 | Savage Gladiator Shoulders (277117) | 82.2 |  |  | 3.5 | 85.7 | 124.0 | 84.4 | 97.5 | 88.0 | 84.9 | 85.0 | top |  |
| 23 | Beaststalker's Mantle (16679) | 95.1 |  |  | 7.8 | 103.0 | 119.7 | 100.5 | 123.5 | 108.7 | 116.4 | 102.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Gravesilk Mantle (278942) | 106.4 |  |  |  | 106.4 | 113.1 | 102.2 | 118.4 | 108.6 | 105.5 | 110.2 | top |  |
| 27 | Golem Fitted Pauldrons (22212) | 95.1 |  |  |  | 95.1 | 113.1 | 93.0 | 116.3 | 100.8 | 111.2 | 94.4 | top |  |
| 28 | Spiritcaller Epaulets (280944) | 100.1 |  |  | 1.7 | 101.8 | 109.8 | 97.9 | 116.0 | 106.2 | 102.2 | 106.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Spiritcaller Spaulders (273934) | 99.6 |  |  | 3.4 | 103.0 | 109.9 | 100.6 | 114.8 | 105.8 | 102.8 | 105.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 30 | Demondash Spaulders (18320) | 94.0 |  |  |  | 94.0 | 112.1 | 92.8 | 114.6 | 98.5 | 111.1 | 92.0 | top |  |
| 31 | Spiritcaller Mantle (276540) | 96.9 |  |  | 7.1 | 103.9 | 112.3 | 101.9 | 114.3 | 106.7 | 108.5 | 110.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Shadowcraft Spaulders (16708) | 78.6 |  |  | 7.8 | 86.4 | 114.2 | 85.2 | 109.1 | 91.4 | 113.5 | 83.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Darkspear Shoulderguards (272958) | 93.6 |  |  |  | 93.6 | 100.7 | 89.0 | 106.0 | 98.1 | 98.1 | 103.0 | top |  |
| 45 | Pauldrons of Elements (16669) | 80.5 |  |  | 8.8 | 89.3 | 96.5 | 86.2 | 102.0 | 94.4 | 88.1 | 91.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (273938) | 86.8 |  |  | 1.7 | 88.5 | 95.6 | 85.2 | 100.9 | 92.4 | 88.9 | 92.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Stormshroud Shoulders (15058) | 73.7 |  |  | 4.4 | 78.0 | 94.2 | 77.7 | 92.9 | 76.3 | 99.1 | 77.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Mantle of The Five Thunders (227011) | 77.5 |  |  | 7.6 | 85.1 | 92.4 | 82.0 | 96.9 | 89.1 | 86.5 | 89.1 | set partner |  |
| 93 | Wildheart Spaulders (16718) | 52.9 |  |  | 11.5 | 64.5 | 68.1 | 61.1 | 71.4 | 67.7 | 66.3 | 70.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Dreadmist Mantle (16701) | 52.3 |  |  | 8.8 | 61.1 | 64.4 | 58.5 | 67.1 | 64.4 | 61.4 | 65.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defias Enforcer's Shoulderpads (276741) | 53.4 |  |  |  | 53.4 | 58.0 | 53.3 | 58.5 | 54.5 | 53.3 | 53.5 | unvalued: set not in the sim |  |
| 120 | Magister's Mantle (16689) | 40.1 |  |  | 8.8 | 48.9 | 50.6 | 45.5 | 53.1 | 51.4 | 51.9 | 56.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Devout Mantle (16695) | 34.8 |  |  | 8.8 | 43.6 | 45.2 | 40.0 | 47.9 | 46.1 | 46.5 | 51.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 7.9 |  |  |  | 7.9 | 9.0 | 7.8 | 9.4 | 8.1 | 8.3 | 8.0 | unvalued: set not in the sim |  |

## back (33 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 102.2 |  |  |  | 102.2 | 132.6 | 97.3 | 117.2 | 104.4 | 124.5 | 97.2 | top | yes |
| 2 | Omenfur Pelt (278962) | 73.9 |  |  |  | 73.9 | 131.7 | 72.4 | 93.5 | 78.1 | 95.3 | 70.9 | top |  |
| 3 | Shifting Cloak (18511) | 77.3 |  |  |  | 77.3 | 103.2 | 75.8 | 103.1 | 77.7 | 116.2 | 72.0 | top, current |  |
| 4 | Regent's Veil (278550) | 77.2 |  |  |  | 77.2 | 112.3 | 75.7 | 84.5 | 72.7 | 78.4 | 68.0 | top |  |
| 5 | Cloak of the Unerring (278412) | 64.0 |  |  |  | 64.0 | 103.3 | 63.0 | 74.7 | 65.9 | 71.5 | 63.1 | top |  |
| 6 | Astral Veil (278539) | 56.5 |  |  |  | 56.5 | 93.0 | 54.2 | 62.3 | 58.6 | 56.6 | 59.1 | top |  |
| 7 | Eskhandar's Pelt (18204) | 51.6 |  |  | 4.1 | 55.6 | 90.9 | 55.6 | 59.5 | 56.1 | 57.9 | 57.5 | top |  |
| 8 | Stalwart Cloak (272415) | 54.1 |  |  |  | 54.1 | 90.3 | 53.1 | 62.6 | 56.5 | 52.5 | 52.6 | top |  |
| 9 | Decayer's Drape (278270) | 51.8 |  |  |  | 51.8 | 85.5 | 51.2 | 59.5 | 56.4 | 43.5 | 43.1 | top |  |
| 10 | Phantom Commander Cloak (278259) | 54.0 |  |  |  | 54.0 | 73.1 | 53.2 | 72.5 | 57.2 | 83.3 | 51.6 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 65.0 |  |  |  | 65.0 | 76.1 | 62.6 | 77.8 | 68.5 | 79.1 | 67.4 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 53.8 |  |  |  | 53.8 | 69.1 | 53.0 | 69.5 | 57.7 | 72.7 | 51.1 | top |  |
| 13 | Howler's Furs (272414) | 39.7 |  |  |  | 39.7 | 72.5 | 39.0 | 43.8 | 39.9 | 38.2 | 38.8 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 59.0 |  |  |  | 59.0 | 69.3 | 58.2 | 70.9 | 62.1 | 67.3 | 57.1 | top, guide |  |
| 15 | Redoubt Cloak (18495) | 61.7 |  |  |  | 61.7 | 64.2 | 60.5 | 65.3 | 51.3 | 67.0 | 47.2 | top, guide |  |
| 16 | Arcanoweave Cloak (272411) | 32.5 |  |  |  | 32.5 | 64.0 | 30.8 | 35.2 | 32.9 | 34.1 | 35.6 | top |  |
| 17 | Predator's Shroud (287044) | 52.6 |  |  |  | 52.6 | 62.8 | 51.9 | 64.0 | 55.8 | 61.5 | 50.0 | top |  |
| 18 | The Emperor's New Cape (11930) | 51.4 |  |  |  | 51.4 | 61.5 | 50.6 | 62.9 | 55.2 | 58.8 | 48.6 | top, guide |  |
| 19 | Cloak of the Tidemistress (276737) | 43.0 |  |  |  | 43.0 | 62.8 | 42.3 | 49.8 | 45.2 | 41.3 | 41.6 | top |  |
| 20 | Blisterbane Wrap (12552) | 46.1 |  |  |  | 46.1 | 58.9 | 45.5 | 60.0 | 49.3 | 61.0 | 41.0 | top |  |
| 21 | Cape of the Black Baron (13340) | 40.5 |  |  |  | 40.5 | 52.8 | 40.0 | 52.5 | 42.1 | 59.4 | 39.0 | top |  |
| 22 | Pale Moon Cloak (18734) | 48.0 |  |  |  | 48.0 | 59.1 | 47.4 | 53.7 | 50.0 | 40.1 | 41.9 | top |  |
| 23 | Cloak of Wild Majesty (280205) | 43.9 |  |  |  | 43.9 | 51.1 | 42.0 | 56.4 | 57.6 | 48.6 | 54.9 | top |  |
| 24 | Drape of the Black Thorn (278215) | 51.9 |  |  |  | 51.9 | 56.3 | 52.2 | 55.1 | 52.8 | 53.1 | 53.3 | top |  |
| 25 | Bloodmoon Cloak (12967) | 50.6 |  |  |  | 50.6 | 54.2 | 49.7 | 55.9 | 47.6 | 51.0 | 43.2 | top |  |
| 26 | Cloak of Warding (18413) | 48.6 |  |  |  | 48.6 | 51.8 | 47.8 | 52.9 | 40.0 | 55.6 | 39.9 | top |  |
| 27 | Master's Cloak of the Monkey (10249, suffix 611) | 43.4 |  |  |  | 43.4 | 53.9 | 42.7 | 54.7 | 46.5 | 54.4 | 41.1 | top |  |
| 28 | Masterwork Cape of the Monkey (10267, suffix 611) | 43.4 |  |  |  | 43.4 | 53.9 | 42.7 | 54.7 | 46.5 | 54.4 | 41.1 | top |  |
| 29 | Supreme Cape of the Monkey (15437, suffix 611) | 43.4 |  |  |  | 43.4 | 53.9 | 42.7 | 54.7 | 46.5 | 54.4 | 41.1 | top |  |
| 31 | Sapphiron Drape (17078) | 49.3 |  |  |  | 49.3 | 52.3 | 47.7 | 53.0 | 51.0 | 51.6 | 54.0 | top |  |
| 33 | Cloak of Earth and Sky (279270) | 47.5 |  |  |  | 47.5 | 50.8 | 46.5 | 53.8 | 50.8 | 43.9 | 45.6 | top |  |
| 35 | Fel Cape (279269) | 47.9 |  |  |  | 47.9 | 53.4 | 48.1 | 52.4 | 50.1 | 49.1 | 49.1 | top |  |
| 37 | Chromatic Cloak (18509) | 49.0 |  |  |  | 49.0 | 52.3 | 49.3 | 53.3 | 51.0 | 43.8 | 44.5 | top |  |

## chest (35 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 151.1 |  |  |  | 151.1 | 267.9 | 146.1 | 197.1 | 166.6 | 211.7 | 153.0 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 180.7 |  |  |  | 180.7 | 216.5 | 177.1 | 217.5 | 189.7 | 223.0 | 187.5 | top | yes |
| 3 | Tunic of the Restless (278449) | 150.1 |  |  |  | 150.1 | 222.2 | 147.6 | 187.6 | 158.8 | 180.9 | 139.3 | top |  |
| 4 | Wildfang Chainmail (278544) | 158.9 |  |  |  | 158.9 | 219.1 | 153.5 | 194.4 | 167.2 | 192.0 | 163.6 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 140.5 |  |  |  | 140.5 | 201.3 | 138.3 | 173.5 | 147.2 | 175.3 | 136.6 | top |  |
| 6 | Furbolg Rib Protector (280084) | 128.5 |  |  |  | 128.5 | 200.4 | 126.3 | 158.7 | 134.5 | 153.5 | 125.1 | top, guide |  |
| 7 | Onyxia Scale Breastplate (15141) | 163.5 |  |  |  | 163.5 | 189.1 | 160.0 | 192.6 | 169.7 | 189.5 | 170.6 | top, current |  |
| 8 | Blightbark Hauberk (278251) | 132.4 |  |  |  | 132.4 | 192.2 | 128.1 | 150.8 | 137.4 | 134.0 | 136.5 | top |  |
| 9 | Ritualforged Breastplate (280210) | 150.5 |  |  |  | 150.5 | 192.2 | 146.7 | 168.8 | 154.6 | 152.8 | 156.1 | top |  |
| 10 | Dreambound Husk (278429) | 161.3 |  |  |  | 161.3 | 176.0 | 158.9 | 178.0 | 143.0 | 189.4 | 138.4 | top |  |
| 11 | Vest of the Lightless Sky (278509) | 131.1 |  |  |  | 131.1 | 184.4 | 130.4 | 152.4 | 134.2 | 158.8 | 134.0 | top |  |
| 12 | Dawn Armor (252483) | 118.0 |  |  |  | 118.0 | 183.9 | 116.8 | 151.1 | 123.3 | 170.0 | 117.4 | top |  |
| 13 | Beaststalker's Tunic (16674) | 135.6 |  |  | 7.8 | 143.4 | 169.4 | 139.6 | 173.8 | 150.6 | 171.7 | 145.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Spiritcaller Embrace (280961) | 146.2 |  |  | 7.1 | 153.3 | 165.3 | 149.5 | 170.4 | 158.2 | 157.8 | 161.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Spiritcaller Armor (280955) | 151.0 |  |  | 3.4 | 154.4 | 165.4 | 151.0 | 169.8 | 157.3 | 160.4 | 164.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Tunic (16721) | 108.6 |  |  | 7.8 | 116.4 | 167.9 | 114.1 | 146.0 | 123.2 | 147.6 | 112.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Chain of the Dark Elder (278314) | 136.8 |  |  |  | 136.8 | 157.8 | 133.1 | 161.5 | 140.1 | 167.2 | 144.2 | top |  |
| 18 | Ogre Forged Hauberk (18530) | 134.0 |  |  |  | 134.0 | 160.1 | 132.0 | 160.9 | 139.5 | 164.8 | 137.6 | top, guide |  |
| 19 | Savage Gladiator Chain (11726) | 137.5 |  |  | 3.5 | 140.9 | 163.8 | 140.5 | 163.4 | 145.1 | 164.0 | 143.7 | top, guide |  |
| 20 | Spiritcaller Breastplate (280950) | 135.1 |  |  | 1.7 | 136.8 | 147.9 | 131.5 | 156.2 | 142.8 | 137.6 | 142.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Scales of the Devourer (282027) | 130.1 |  |  |  | 130.1 | 150.1 | 128.6 | 154.0 | 135.1 | 147.2 | 128.2 | top |  |
| 22 | Chain of The Five Thunders (227024) | 128.7 |  |  | 7.6 | 136.3 | 146.6 | 133.5 | 149.4 | 139.7 | 142.8 | 145.6 | top |  |
| 28 | Bloodmail Hauberk (14611) | 121.2 |  |  | 5.9 | 127.1 | 142.9 | 122.5 | 147.5 | 124.2 | 146.6 | 130.1 | top |  |
| 30 | Breastplate of the Drowned Moon (278931) | 130.9 |  |  |  | 130.9 | 142.5 | 127.7 | 144.2 | 134.8 | 141.2 | 143.5 | top |  |
| 31 | Vest of The Five Thunders (227004) | 117.0 |  |  | 7.6 | 124.6 | 134.0 | 119.8 | 143.0 | 133.3 | 121.2 | 125.2 | set partner |  |
| 35 | Tunic of The Five Thunders (227016) | 116.0 |  |  | 7.6 | 123.6 | 135.0 | 120.4 | 138.2 | 128.4 | 129.1 | 131.4 | top |  |
| 41 | Vest of Elements (16666) | 106.8 |  |  | 8.8 | 115.6 | 124.0 | 111.9 | 130.4 | 121.3 | 116.1 | 119.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defias Enforcer's Chest (287020) | 93.0 |  |  |  | 93.0 | 114.8 | 91.8 | 116.0 | 97.5 | 120.2 | 90.7 | unvalued: set not in the sim |  |
| 87 | Stormshroud Armor (15056) | 67.0 |  |  | 4.4 | 71.4 | 87.6 | 72.0 | 82.7 | 67.4 | 98.8 | 75.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 100 | Dragonscale Breastplate (8367) | 79.2 |  |  |  | 79.2 | 84.5 | 78.5 | 91.2 | 80.3 | 70.1 | 71.1 | unvalued: unmodelled use |  |
| 101 | Dreadmist Robe (16700) | 71.1 |  |  | 8.8 | 79.9 | 85.2 | 75.8 | 91.0 | 87.0 | 75.7 | 80.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Vest (16706) | 67.9 |  |  | 11.5 | 79.5 | 84.9 | 75.1 | 89.6 | 84.1 | 80.8 | 85.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 60.4 |  |  | 8.8 | 69.2 | 72.9 | 64.6 | 77.0 | 73.6 | 70.8 | 76.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Magister's Robes (16688) | 56.9 |  |  | 8.8 | 65.8 | 68.3 | 61.0 | 72.1 | 69.5 | 69.0 | 75.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 10.5 |  |  |  | 10.5 | 11.9 | 10.4 | 12.5 | 10.7 | 11.0 | 10.6 | unvalued: set not in the sim |  |

## wrist (38 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 105.4 |  |  |  | 105.4 | 157.8 | 102.2 | 130.5 | 111.2 | 130.7 | 106.5 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 84.0 |  |  |  | 84.0 | 149.6 | 82.3 | 105.7 | 88.3 | 107.0 | 80.9 | top |  |
| 3 | Stillwind's Bindings (278502) | 73.3 |  |  |  | 73.3 | 120.4 | 71.9 | 91.6 | 77.3 | 91.0 | 70.5 | top |  |
| 4 | Astral Bindings (278300) | 99.2 |  |  |  | 99.2 | 119.1 | 95.8 | 111.7 | 98.5 | 112.2 | 91.6 | top |  |
| 5 | Slashclaw Bracers (13211) | 59.6 |  |  |  | 59.6 | 100.7 | 58.1 | 72.8 | 62.4 | 67.9 | 58.2 | top, guide |  |
| 6 | Sky-Shorn Bracers (278473) | 74.4 |  |  |  | 74.4 | 90.8 | 71.6 | 93.0 | 78.8 | 96.1 | 77.5 | top |  |
| 7 | Forest Stalker's Bracers (19587) | 70.2 |  |  |  | 70.2 | 87.9 | 69.2 | 88.4 | 73.8 | 93.6 | 68.2 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 56.9 |  |  |  | 56.9 | 93.4 | 55.7 | 66.2 | 59.4 | 55.4 | 55.6 | top |  |
| 9 | Beaststalker's Bindings (16681) | 64.0 |  |  | 7.8 | 71.8 | 88.0 | 70.9 | 89.2 | 75.7 | 90.3 | 69.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Blackmist Armguards (12966) | 56.1 |  |  |  | 56.1 | 90.3 | 55.1 | 63.7 | 58.3 | 50.1 | 51.3 | top |  |
| 11 | Dreamsap Wristguards (278542) | 52.0 |  |  |  | 52.0 | 85.9 | 49.4 | 58.7 | 54.3 | 52.6 | 55.1 | top |  |
| 12 | Bands of the Abyss (278435) | 64.4 |  |  |  | 64.4 | 80.7 | 63.6 | 81.4 | 67.9 | 84.8 | 61.8 | top |  |
| 13 | Forest Stalker's Bracers (19589) | 61.7 |  |  |  | 61.7 | 77.5 | 60.8 | 78.0 | 64.9 | 82.6 | 59.8 | top |  |
| 14 | Bracers of Elsewhere (278943) | 71.4 |  |  |  | 71.4 | 76.9 | 69.8 | 82.6 | 77.6 | 64.9 | 65.6 | top |  |
| 15 | Bracers of Unending Watch (278978) | 62.9 |  |  |  | 62.9 | 74.3 | 61.3 | 81.4 | 80.2 | 70.0 | 76.2 | top |  |
| 16 | Moonwake Bands (278210) | 46.7 |  |  |  | 46.7 | 80.3 | 45.4 | 52.4 | 48.8 | 44.5 | 45.5 | top |  |
| 17 | Bracers of Natural Order (278458) | 72.4 |  |  |  | 72.4 | 77.0 | 70.2 | 80.3 | 74.5 | 73.7 | 76.7 | top |  |
| 18 | Vambraces of Echoing Stone (279494) | 73.7 |  |  |  | 73.7 | 79.9 | 72.9 | 80.0 | 75.6 | 78.5 | 78.8 | top |  |
| 19 | Snowdrift Bindings (278321) | 71.5 |  |  |  | 71.5 | 77.6 | 68.5 | 79.8 | 74.8 | 75.7 | 79.0 | top |  |
| 20 | Shadowcraft Bracers (16710) | 51.7 |  |  | 7.8 | 59.5 | 74.1 | 58.7 | 74.6 | 63.0 | 77.6 | 57.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Rubicund Armguards (11679) | 63.3 |  |  |  | 63.3 | 74.8 | 62.0 | 77.0 | 67.2 | 72.3 | 62.1 | top, guide |  |
| 22 | Tranquil Wristguards (279256) | 68.0 |  |  |  | 68.0 | 73.0 | 65.9 | 76.2 | 70.3 | 68.8 | 71.6 | top, guide |  |
| 23 | Bands of The Five Thunders (227017) | 59.1 |  |  | 7.6 | 66.7 | 70.8 | 64.9 | 73.5 | 68.7 | 67.7 | 69.9 | top |  |
| 24 | Satyrhide Armbands (270125) | 53.1 |  |  |  | 53.1 | 66.9 | 51.2 | 68.0 | 56.2 | 73.4 | 55.3 | top |  |
| 25 | Blackmaw Bindings (287030) | 54.9 |  |  |  | 54.9 | 68.7 | 54.0 | 69.6 | 57.7 | 73.3 | 53.7 | top |  |
| 26 | Marksman Bands (18296) | 58.0 |  |  |  | 58.0 | 71.7 | 57.2 | 73.0 | 61.4 | 72.7 | 56.0 | top |  |
| 27 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 58.2 |  |  |  | 58.2 | 70.7 | 57.4 | 72.3 | 61.7 | 70.0 | 56.2 | top |  |
| 28 | Bindings of The Five Thunders (227001) | 55.9 |  |  | 7.6 | 63.5 | 67.9 | 61.5 | 72.2 | 67.9 | 60.7 | 62.3 | top |  |
| 31 | Stormroot Bindings (278213) | 64.4 |  |  |  | 64.4 | 68.1 | 62.5 | 71.6 | 66.5 | 63.8 | 65.8 | top |  |
| 34 | Magistrate's Cuffs (18726) | 65.5 |  |  |  | 65.5 | 68.5 | 64.3 | 69.8 | 55.2 | 71.0 | 51.0 | top |  |
| 36 | Spiritbound Wristguards (278257) | 60.6 |  |  |  | 60.6 | 65.7 | 58.1 | 69.3 | 63.9 | 60.8 | 63.1 | top |  |
| 38 | Bindings of Elements (16671) | 46.6 |  |  | 8.8 | 55.4 | 68.6 | 53.3 | 62.4 | 57.8 | 56.0 | 57.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Rootsilk Cuffs (279511) | 59.1 |  |  |  | 59.1 | 64.0 | 56.7 | 67.0 | 62.2 | 59.7 | 62.3 | top |  |
| 45 | Bracers of The Five Thunders (227009) | 50.1 |  |  | 7.6 | 57.7 | 62.1 | 55.5 | 65.1 | 60.5 | 58.4 | 60.4 | set partner |  |
| 93 | Dreadmist Bracers (16703) | 35.0 |  |  | 8.8 | 43.8 | 46.0 | 41.7 | 48.2 | 46.4 | 43.8 | 46.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Wildheart Bracers (16714) | 25.3 |  |  | 11.5 | 36.8 | 37.6 | 34.6 | 39.1 | 37.6 | 40.0 | 43.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Bindings (16683) | 29.4 |  |  | 8.8 | 38.3 | 40.0 | 36.0 | 43.0 | 41.7 | 36.5 | 39.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Bracers (16697) | 27.9 |  |  | 8.8 | 36.7 | 38.5 | 34.8 | 40.3 | 38.8 | 36.5 | 38.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (41 of 1765 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 153.7 |  |  |  | 153.7 | 200.8 | 147.3 | 181.7 | 160.7 | 193.0 | 150.3 | top | yes |
| 2 | Gloves of Bitter Service (278464) | 130.3 |  |  |  | 130.3 | 182.0 | 126.3 | 142.7 | 120.2 | 148.0 | 116.0 | top |  |
| 3 | Thunderwake Handguards (278510) | 103.6 |  |  |  | 103.6 | 154.8 | 100.7 | 117.4 | 107.6 | 103.8 | 105.7 | top |  |
| 4 | Legionmaster's Handgrips (278988) | 107.1 |  |  |  | 107.1 | 153.5 | 106.7 | 120.3 | 111.9 | 104.9 | 102.9 | top |  |
| 5 | Voone's Vice Grips (13963) | 91.5 |  |  |  | 91.5 | 152.4 | 89.8 | 110.3 | 95.5 | 101.8 | 89.1 | top, guide |  |
| 6 | Longwatch Handguards (278205) | 107.0 |  |  |  | 107.0 | 134.7 | 104.6 | 133.6 | 112.0 | 149.0 | 112.5 | top |  |
| 7 | Songwood Grasps (278941) | 79.6 |  |  |  | 79.6 | 147.5 | 77.0 | 96.9 | 93.3 | 85.3 | 91.1 | top |  |
| 8 | Mourning Handguards (279257) | 119.2 |  |  |  | 119.2 | 143.8 | 115.6 | 147.4 | 126.7 | 146.6 | 120.5 | top, current |  |
| 9 | Spiritcaller Gloves (280958) | 101.6 |  |  | 7.1 | 108.7 | 146.6 | 104.8 | 122.4 | 112.5 | 108.7 | 112.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Spiritcaller Grips (280952) | 105.9 |  |  | 3.4 | 109.3 | 146.2 | 106.3 | 121.1 | 111.2 | 110.1 | 113.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Raider Gloves (272099) | 103.8 |  |  |  | 103.8 | 129.8 | 102.3 | 130.9 | 109.8 | 136.2 | 100.1 | top |  |
| 12 | Godhunter Grips (278390) | 99.2 |  |  |  | 99.2 | 134.3 | 97.7 | 120.9 | 103.5 | 121.8 | 96.9 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 102.2 |  |  |  | 102.2 | 125.4 | 101.7 | 123.8 | 106.4 | 132.9 | 102.6 | top |  |
| 14 | Spiritcaller Gloves (276539) | 88.6 |  |  | 7.1 | 95.6 | 129.6 | 92.3 | 107.6 | 98.9 | 95.6 | 98.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Gauntlets of Deftness (22410) | 100.9 |  |  |  | 100.9 | 124.0 | 98.7 | 126.6 | 106.6 | 127.4 | 100.4 | top, guide |  |
| 16 | Gauntlets of The Five Thunders (227006) | 82.0 |  |  | 7.6 | 89.6 | 126.7 | 86.1 | 101.1 | 93.2 | 90.9 | 93.8 | top |  |
| 17 | Skyfury Gauntlets (20133) | 86.9 |  |  |  | 86.9 | 126.2 | 86.5 | 96.6 | 88.9 | 90.2 | 88.9 | top |  |
| 18 | Quickdraw Gloves (18377) | 98.3 |  |  |  | 98.3 | 112.0 | 95.4 | 113.2 | 86.9 | 126.1 | 86.4 | top |  |
| 19 | Desertstalkers's Gauntlets (20713) | 97.2 |  |  |  | 97.2 | 116.9 | 94.5 | 119.9 | 103.2 | 118.0 | 97.9 | top |  |
| 20 | Gauntlets of Accuracy (18349) | 71.8 |  |  |  | 71.8 | 119.3 | 70.1 | 91.2 | 75.1 | 91.9 | 70.6 | top |  |
| 21 | Raider Handguards (272101) | 101.7 |  |  |  | 101.7 | 110.4 | 97.8 | 115.8 | 106.4 | 104.9 | 108.5 | top |  |
| 22 | Raider Gloves (272100) | 87.8 |  |  |  | 87.8 | 109.8 | 86.5 | 110.8 | 92.7 | 115.6 | 84.8 | top |  |
| 23 | Starbreaker Gauntlets (278496) | 104.2 |  |  |  | 104.2 | 111.6 | 102.2 | 113.5 | 105.4 | 111.4 | 114.0 | top |  |
| 24 | Beaststalker's Gloves (16676) | 83.6 |  |  | 7.8 | 91.5 | 108.4 | 88.6 | 111.5 | 96.8 | 110.1 | 92.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Soulwake Gauntlets (278438) | 97.9 |  |  |  | 97.9 | 107.8 | 95.8 | 109.9 | 102.3 | 100.9 | 102.5 | top |  |
| 27 | Plaguebat Fur Gloves (18744) | 91.5 |  |  |  | 91.5 | 104.9 | 90.1 | 108.2 | 89.2 | 104.2 | 76.0 | top |  |
| 28 | Spiritcaller Gauntlets (280949) | 94.0 |  |  | 1.7 | 95.7 | 102.3 | 91.4 | 107.8 | 99.6 | 98.0 | 103.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Scalegut Clenchers (275616) | 87.4 |  |  |  | 87.4 | 103.1 | 86.2 | 106.2 | 92.1 | 98.8 | 84.1 | guide |  |
| 33 | Savage Gladiator Grips (11730) | 83.7 |  |  | 3.5 | 87.2 | 100.4 | 84.4 | 103.6 | 91.7 | 99.6 | 89.8 | set partner |  |
| 34 | Spiritcaller Grips (273933) | 88.2 |  |  | 3.4 | 91.6 | 96.8 | 88.9 | 101.2 | 93.8 | 92.3 | 95.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 35 | Gauntlets of Elements (16672) | 59.6 |  |  | 8.8 | 68.4 | 101.2 | 65.5 | 77.8 | 70.9 | 70.3 | 72.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Dreadmist Wraps (16705) | 50.3 |  |  | 8.8 | 59.1 | 93.7 | 56.4 | 66.7 | 62.3 | 58.1 | 61.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Spiritcaller Gauntlets (273937) | 81.5 |  |  | 1.7 | 83.2 | 88.9 | 79.4 | 93.7 | 86.6 | 85.1 | 89.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 48 | Fists of The Five Thunders (227022) | 78.3 |  |  | 7.6 | 85.9 | 92.6 | 84.6 | 93.1 | 87.7 | 91.3 | 92.6 | set partner |  |
| 51 | Shadowcraft Gloves (16712) | 67.3 |  |  | 7.8 | 75.1 | 89.7 | 73.8 | 91.3 | 78.9 | 91.4 | 73.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Bloodmail Gauntlets (14615) | 74.1 |  |  | 5.9 | 80.0 | 86.9 | 78.7 | 87.3 | 81.6 | 85.5 | 86.8 | set partner |  |
| 68 | Grasp of The Five Thunders (227014) | 65.4 |  |  | 7.6 | 73.0 | 78.8 | 70.1 | 82.9 | 76.6 | 73.7 | 76.3 | set partner |  |
| 86 | Stormshroud Gloves (21278) | 36.3 |  |  | 4.4 | 40.7 | 75.6 | 40.8 | 43.8 | 40.3 | 45.4 | 43.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 138 | Magister's Gloves (16684) | 38.2 |  |  | 8.8 | 47.0 | 49.1 | 44.1 | 51.9 | 49.9 | 47.5 | 51.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Devout Gloves (16692) | 35.2 |  |  | 8.8 | 44.1 | 46.4 | 41.6 | 48.9 | 46.8 | 43.8 | 46.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Wildheart Gloves (16717) | 26.4 |  |  | 11.5 | 37.9 | 39.8 | 35.6 | 42.2 | 39.7 | 39.2 | 41.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 146.4 |  |  |  | 146.4 | 170.0 | 143.8 | 170.2 | 130.5 | 190.8 | 120.7 | top, current | yes |
| 2 | Lover's Guile (278965) | 106.8 |  |  |  | 106.8 | 165.6 | 104.9 | 131.3 | 111.7 | 131.6 | 103.7 | top |  |
| 3 | Belt of Endless Marches (278256) | 111.5 |  |  |  | 111.5 | 138.8 | 107.6 | 141.6 | 118.7 | 148.0 | 113.7 | top |  |
| 4 | Moonsplitter Cord (278308) | 91.5 |  |  |  | 91.5 | 145.4 | 89.0 | 113.5 | 95.5 | 128.8 | 97.1 | top |  |
| 5 | Blackmaw Chain Belt (280067) | 105.7 |  |  |  | 105.7 | 135.2 | 104.0 | 136.6 | 107.2 | 145.0 | 100.3 | top, guide |  |
| 6 | Warbelt of the Wildlord (279497) | 109.1 |  |  |  | 109.1 | 140.6 | 106.1 | 121.2 | 111.6 | 110.3 | 113.9 | top |  |
| 7 | Waistband of Ala'ro (278320) | 101.9 |  |  |  | 101.9 | 140.4 | 98.5 | 115.1 | 106.3 | 102.3 | 105.3 | top |  |
| 8 | Marksman's Girdle (22232) | 80.3 |  |  |  | 80.3 | 130.7 | 78.4 | 101.5 | 82.3 | 107.5 | 78.5 | top |  |
| 9 | Wildkeeper's Cord (278204) | 77.9 |  |  |  | 77.9 | 125.2 | 74.0 | 83.5 | 77.1 | 76.0 | 80.9 | top |  |
| 10 | Girdle of The Five Thunders (227018) | 79.3 |  |  | 7.6 | 86.9 | 123.2 | 84.2 | 96.8 | 89.1 | 88.5 | 90.8 | top |  |
| 11 | Winterhide Cinch (278616) | 93.3 |  |  |  | 93.3 | 115.1 | 89.4 | 106.1 | 103.1 | 106.8 | 105.3 | top |  |
| 12 | Vosh'gajin's Strand (13962) | 81.5 |  |  |  | 81.5 | 95.1 | 80.8 | 92.6 | 67.8 | 110.2 | 70.6 | top |  |
| 13 | Starcaller Cord (279489) | 96.9 |  |  |  | 96.9 | 103.9 | 94.0 | 109.9 | 103.2 | 93.5 | 96.2 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 98.8 |  |  |  | 98.8 | 107.4 | 95.6 | 109.2 | 102.8 | 104.9 | 108.2 | top |  |
| 15 | Bloodmail Belt (14614) | 84.9 |  |  | 5.9 | 90.8 | 105.4 | 88.5 | 107.9 | 94.6 | 107.2 | 92.9 | top |  |
| 16 | Veilpiercer Girdle (280070) | 89.3 |  |  |  | 89.3 | 98.5 | 87.4 | 99.8 | 76.7 | 107.3 | 70.6 | top |  |
| 17 | Sash of the Grand Hunt (22207) | 86.4 |  |  |  | 86.4 | 104.5 | 84.3 | 107.0 | 91.7 | 105.1 | 85.7 | top |  |
| 18 | Scalegut Belt (275617) | 86.7 |  |  |  | 86.7 | 103.8 | 85.5 | 106.5 | 91.3 | 102.0 | 83.2 | top, guide |  |
| 19 | Warpwood Binding (18393) | 84.4 |  |  |  | 84.4 | 101.7 | 83.3 | 101.0 | 88.2 | 105.5 | 87.6 | top, guide |  |
| 20 | Dinosaur Hide Belt (287040) | 83.8 |  |  |  | 83.8 | 100.3 | 82.6 | 102.8 | 88.9 | 97.0 | 80.6 | top |  |
| 21 | Webwoven Sash (278659) | 67.9 |  |  |  | 67.9 | 102.6 | 64.6 | 75.9 | 71.4 | 68.1 | 72.1 | top |  |
| 22 | Grovemender's Cinch (278392) | 90.2 |  |  |  | 90.2 | 97.9 | 87.4 | 99.1 | 93.2 | 96.8 | 99.5 | top |  |
| 23 | Belt of the Trickster (22325) | 72.4 |  |  |  | 72.4 | 93.4 | 71.3 | 94.0 | 77.3 | 99.2 | 69.1 | top |  |
| 24 | Frostwolf Mail Belt (19088) | 80.9 |  |  |  | 80.9 | 96.2 | 78.2 | 99.0 | 85.8 | 97.3 | 83.0 | top, guide |  |
| 25 | Belt of Faded Steps (278416) | 90.0 |  |  |  | 90.0 | 97.4 | 88.0 | 98.5 | 92.1 | 95.7 | 98.4 | top |  |
| 29 | Beaststalker's Belt (16680) | 69.5 |  |  | 7.8 | 77.3 | 89.5 | 74.8 | 92.2 | 80.8 | 91.4 | 79.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Cord of The Five Thunders (227008) | 75.4 |  |  | 7.6 | 83.0 | 89.9 | 81.1 | 90.6 | 85.6 | 88.8 | 90.5 | top |  |
| 34 | Shadowcraft Belt (16713) | 65.6 |  |  | 7.8 | 73.5 | 87.8 | 72.2 | 89.4 | 77.3 | 89.6 | 71.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Sash of The Five Thunders (227010) | 72.4 |  |  | 7.6 | 80.0 | 86.7 | 77.3 | 89.4 | 83.5 | 82.8 | 85.3 | top |  |
| 39 | Stormseeker's Girdle (272399) | 76.8 |  |  |  | 76.8 | 82.0 | 72.7 | 86.3 | 80.6 | 80.2 | 84.9 | top |  |
| 45 | Defiler's Mail Girdle (20195) | 69.6 |  |  | 5.5 | 75.2 | 82.2 | 72.9 | 82.9 | 77.9 | 81.6 | 83.8 | top |  |
| 58 | Defiler's Chain Girdle (20150) | 67.5 |  |  | 5.5 | 73.1 | 79.4 | 73.3 | 79.0 | 73.5 | 76.0 | 75.3 | set partner |  |
| 60 | Cord of Elements (16673) | 59.5 |  |  | 8.8 | 68.3 | 72.4 | 65.2 | 76.9 | 71.9 | 68.5 | 71.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Defiler's Lizardhide Girdle (20171) | 57.3 |  |  | 4.7 | 62.0 | 67.5 | 59.8 | 67.6 | 64.1 | 68.6 | 70.9 | set partner |  |
| 91 | Defiler's Leather Girdle (20190) | 55.2 |  |  | 5.5 | 60.7 | 65.7 | 61.1 | 64.6 | 60.6 | 63.9 | 63.2 | set partner |  |
| 96 | Wildheart Belt (16716) | 45.6 |  |  | 11.5 | 57.1 | 60.2 | 53.9 | 63.3 | 60.3 | 58.5 | 62.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Belt (16702) | 43.5 |  |  | 8.8 | 52.3 | 54.7 | 49.6 | 57.9 | 56.0 | 51.3 | 54.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Belt (16685) | 38.2 |  |  | 8.8 | 47.0 | 48.5 | 43.7 | 51.3 | 50.0 | 48.3 | 52.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Belt (16696) | 31.7 |  |  | 8.8 | 40.5 | 41.8 | 37.1 | 44.2 | 42.9 | 43.1 | 47.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 166.5 |  |  |  | 166.5 | 236.8 | 164.7 | 206.8 | 174.4 | 214.4 | 164.6 | top, current | yes |
| 2 | Prestor's Stride (278553) | 160.1 |  |  |  | 160.1 | 222.6 | 155.6 | 197.3 | 168.9 | 194.6 | 161.2 | top |  |
| 3 | Dusksong Dungarees (278294) | 172.4 |  |  |  | 172.4 | 221.7 | 168.7 | 213.0 | 190.3 | 209.2 | 167.9 | top |  |
| 4 | Greatbear Legguards (278958) | 178.8 |  |  |  | 178.8 | 213.8 | 173.9 | 206.0 | 174.8 | 214.0 | 162.6 | top |  |
| 5 | Nightsaber Leggings (279488) | 144.0 |  |  |  | 144.0 | 206.4 | 141.6 | 179.4 | 153.1 | 175.4 | 137.8 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 152.9 |  |  |  | 152.9 | 185.5 | 150.0 | 189.9 | 160.2 | 189.5 | 148.9 | top, guide |  |
| 7 | Leggings of Borrowed Flesh (278436) | 138.3 |  |  |  | 138.3 | 172.2 | 134.5 | 172.2 | 144.9 | 188.9 | 146.6 | top |  |
| 8 | Outrider's Leather Pants (22740) | 147.3 |  |  |  | 147.3 | 180.5 | 146.0 | 180.7 | 155.9 | 183.1 | 144.4 | top |  |
| 9 | Overgrowth Leggings (279516) | 136.8 |  |  |  | 136.8 | 178.2 | 132.1 | 154.8 | 142.8 | 138.4 | 142.5 | top |  |
| 10 | Leggings of Forgotten Duty (278248) | 151.7 |  |  |  | 151.7 | 165.0 | 148.3 | 162.3 | 133.1 | 169.5 | 128.0 | top |  |
| 11 | Plaguehound Leggings (18736) | 105.8 |  |  |  | 105.8 | 165.5 | 103.9 | 136.4 | 111.9 | 143.2 | 101.8 | top |  |
| 12 | Leggings of the White Summit (278319) | 115.6 |  |  |  | 115.6 | 165.3 | 114.7 | 127.5 | 118.4 | 116.2 | 117.2 | top |  |
| 13 | Warstrife Leggings (11821) | 129.8 |  |  |  | 129.8 | 150.6 | 127.6 | 152.3 | 117.9 | 162.1 | 112.0 | top |  |
| 14 | Dreadspun Legwraps (278934) | 109.8 |  |  |  | 109.8 | 162.1 | 107.7 | 120.3 | 113.9 | 104.8 | 108.0 | top |  |
| 15 | Spiritcaller Leggings (273932) | 135.2 |  |  | 3.4 | 138.5 | 155.3 | 135.1 | 160.5 | 142.9 | 154.3 | 141.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Beaststalker's Pants (16678) | 116.4 |  |  | 7.8 | 124.2 | 151.5 | 120.8 | 154.5 | 130.6 | 159.5 | 125.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Spiritcaller Kilt (280960) | 135.8 |  |  | 7.1 | 142.8 | 152.1 | 138.4 | 159.3 | 148.0 | 143.8 | 148.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Kaldorei Resistance Leggings (278511) | 135.6 |  |  |  | 135.6 | 152.9 | 131.8 | 158.1 | 141.0 | 150.0 | 140.3 | top |  |
| 19 | Spiritcaller Leggings (280954) | 140.0 |  |  | 3.4 | 143.3 | 153.4 | 140.4 | 157.2 | 146.0 | 148.4 | 152.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Leggings of Destruction (18524) | 130.3 |  |  |  | 130.3 | 152.7 | 127.7 | 154.5 | 136.9 | 152.5 | 134.8 | top, guide |  |
| 21 | Spiritcaller Pants (280947) | 136.0 |  |  | 1.7 | 137.7 | 149.4 | 133.4 | 154.3 | 143.0 | 142.2 | 146.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 22 | Outrider's Lizardhide Pants (22741) | 133.6 |  |  |  | 133.6 | 148.8 | 128.7 | 154.2 | 139.6 | 147.7 | 140.3 | top |  |
| 23 | Kilt of The Five Thunders (227005) | 105.8 |  |  | 7.6 | 113.4 | 152.6 | 109.3 | 128.2 | 117.7 | 115.5 | 118.4 | top |  |
| 26 | Tristam Legguards (12964) | 123.1 |  |  |  | 123.1 | 146.3 | 121.4 | 149.6 | 120.2 | 149.3 | 117.7 | top, guide |  |
| 27 | Leggings of Ancient Council (278443) | 134.6 |  |  |  | 134.6 | 146.7 | 132.4 | 148.2 | 139.0 | 141.8 | 143.2 | top |  |
| 28 | Spearfisher's Waders (287031) | 105.7 |  |  |  | 105.7 | 132.8 | 101.5 | 135.2 | 107.3 | 148.1 | 109.5 | top |  |
| 29 | Savage Gladiator Leggings (11728) | 118.2 |  |  | 3.5 | 121.7 | 144.4 | 120.1 | 147.5 | 127.4 | 143.2 | 118.9 | set partner |  |
| 30 | Bloodmail Legguards (14612) | 115.7 |  |  | 5.9 | 121.6 | 138.9 | 118.1 | 143.1 | 126.7 | 138.9 | 125.7 | set partner |  |
| 31 | Outrider's Mail Leggings (22676) | 131.4 |  |  |  | 131.4 | 138.6 | 126.5 | 142.0 | 131.5 | 135.3 | 142.1 | top |  |
| 33 | Kilt of Eternal Devotion (278967) | 125.7 |  |  |  | 125.7 | 136.8 | 121.0 | 140.6 | 130.9 | 133.2 | 137.6 | top |  |
| 35 | Spiritcaller Kilt (276538) | 116.1 |  |  | 7.1 | 123.1 | 130.9 | 119.3 | 137.2 | 127.5 | 123.9 | 128.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 36 | Legguards of Bitter Cold (278611) | 122.3 |  |  |  | 122.3 | 132.4 | 119.6 | 134.9 | 125.0 | 128.9 | 132.2 | top |  |
| 39 | Shadowcraft Pants (16709) | 96.8 |  |  | 7.8 | 104.7 | 130.1 | 102.7 | 132.1 | 111.6 | 134.0 | 100.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Spiritcaller Pants (273936) | 116.9 |  |  | 1.7 | 118.6 | 128.8 | 115.0 | 132.5 | 123.0 | 122.9 | 126.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 44 | Legplates of The Five Thunders (227020) | 108.8 |  |  | 7.6 | 116.4 | 124.3 | 112.7 | 129.6 | 120.1 | 119.2 | 123.4 | set partner |  |
| 56 | Leggings of The Five Thunders (227012) | 95.6 |  |  | 7.6 | 103.2 | 111.9 | 99.2 | 117.6 | 108.3 | 104.6 | 108.0 | set partner |  |
| 57 | Defias Enforcer's Legguards (276746) | 67.7 |  |  |  | 67.7 | 117.5 | 66.5 | 87.9 | 70.9 | 94.1 | 65.8 | unvalued: set not in the sim |  |
| 75 | Kilt of Elements (16668) | 81.7 |  |  | 8.8 | 90.5 | 97.3 | 87.0 | 103.4 | 95.7 | 90.1 | 92.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Leggings (16687) | 60.2 |  |  | 8.8 | 69.0 | 100.5 | 65.1 | 77.4 | 72.8 | 68.9 | 73.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Stormshroud Pants (15057) | 63.6 |  |  | 4.4 | 68.0 | 83.7 | 68.7 | 78.7 | 63.9 | 95.3 | 71.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 104 | Wildheart Kilt (16719) | 72.0 |  |  | 11.5 | 83.5 | 88.0 | 80.3 | 91.9 | 86.8 | 83.9 | 88.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Dreadmist Leggings (16699) | 58.8 |  |  | 8.8 | 67.7 | 71.4 | 64.2 | 75.3 | 72.0 | 66.7 | 71.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Skirt (16694) | 52.6 |  |  | 8.8 | 61.4 | 64.8 | 57.9 | 68.5 | 65.4 | 61.2 | 65.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 131.4 |  |  |  | 131.4 | 194.1 | 126.7 | 161.9 | 138.2 | 162.8 | 135.5 | top, current | yes |
| 2 | Ashleaf Treads (278409) | 122.5 |  |  |  | 122.5 | 165.4 | 120.3 | 132.4 | 111.1 | 128.1 | 106.3 | top |  |
| 3 | Summitrider Footpads (278274) | 94.3 |  |  |  | 94.3 | 159.2 | 90.2 | 106.9 | 98.6 | 94.1 | 98.0 | top |  |
| 4 | Pulsewalker Boots (278919) | 118.5 |  |  |  | 118.5 | 146.8 | 117.7 | 146.2 | 124.3 | 152.5 | 118.1 | top |  |
| 5 | Stillwater Striders (278930) | 110.2 |  |  |  | 110.2 | 138.1 | 109.4 | 136.7 | 116.5 | 144.9 | 108.7 | top |  |
| 6 | Bloodmail Boots (14616) | 90.8 |  |  | 5.9 | 96.7 | 140.2 | 94.0 | 113.4 | 100.0 | 108.8 | 99.5 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 101.0 |  |  |  | 101.0 | 130.0 | 99.5 | 131.0 | 107.8 | 137.8 | 96.6 | top |  |
| 8 | Windreaver Greaves (13967) | 85.3 |  |  |  | 85.3 | 137.0 | 83.3 | 108.5 | 89.0 | 113.1 | 85.1 | top |  |
| 9 | Ash Covered Boots (18716) | 100.2 |  |  |  | 100.2 | 124.7 | 98.4 | 125.5 | 95.5 | 137.0 | 89.5 | top |  |
| 10 | Foreststalker Treads (278480) | 106.3 |  |  |  | 106.3 | 130.7 | 105.5 | 129.8 | 112.3 | 134.1 | 105.0 | top |  |
| 11 | Defiler's Chain Greaves (20154) | 99.1 |  |  | 5.5 | 104.6 | 124.1 | 102.2 | 127.3 | 110.6 | 123.8 | 104.5 | top, guide |  |
| 12 | Defiler's Mail Greaves (20199) | 99.1 |  |  | 5.5 | 104.6 | 124.1 | 102.2 | 127.3 | 110.6 | 123.8 | 104.5 | top |  |
| 13 | Beaststalker's Boots (16675) | 92.0 |  |  | 7.8 | 99.8 | 122.6 | 98.1 | 124.5 | 105.2 | 126.9 | 98.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Drudge Boots (21532) | 104.7 |  |  |  | 104.7 | 121.8 | 103.3 | 125.2 | 107.9 | 121.9 | 100.7 | top |  |
| 15 | Grovewalker Treads (278211) | 73.7 |  |  |  | 73.7 | 123.0 | 72.5 | 93.4 | 76.3 | 100.3 | 72.6 | top |  |
| 16 | Spiritcaller Boots (280959) | 100.6 |  |  | 7.1 | 107.7 | 114.4 | 104.9 | 119.6 | 111.1 | 108.0 | 110.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Timmy's Galoshes (13402) | 95.3 |  |  |  | 95.3 | 116.0 | 92.6 | 118.7 | 101.0 | 119.4 | 96.2 | top, guide |  |
| 18 | Wind Dancer Boots (13260) | 81.9 |  |  |  | 81.9 | 106.2 | 80.0 | 107.8 | 81.6 | 116.7 | 78.6 | top |  |
| 19 | Octoclaw Chain Boots (280017) | 95.5 |  |  |  | 95.5 | 111.7 | 92.3 | 115.5 | 101.2 | 110.6 | 98.1 | top |  |
| 20 | Swiftdart Battleboots (13284) | 92.3 |  |  |  | 92.3 | 112.1 | 89.7 | 114.7 | 97.8 | 115.1 | 93.3 | top, guide |  |
| 21 | Savage Gladiator Greaves (11731) | 90.7 |  |  | 3.5 | 94.1 | 112.3 | 93.0 | 114.6 | 98.5 | 112.5 | 92.0 | top, guide |  |
| 22 | Spiritcaller Treads (280953) | 102.5 |  |  | 3.4 | 105.8 | 112.8 | 104.3 | 114.4 | 106.7 | 111.0 | 112.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Shadowcraft Boots (16711) | 76.1 |  |  | 7.8 | 83.9 | 113.9 | 82.7 | 105.7 | 88.7 | 109.6 | 80.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Spiritcaller Greaves (280945) | 95.3 |  |  | 1.7 | 97.0 | 104.3 | 93.5 | 110.0 | 101.0 | 97.1 | 100.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Flickerstep Treads (278937) | 94.2 |  |  |  | 94.2 | 101.1 | 90.8 | 105.8 | 97.0 | 97.4 | 101.6 | top |  |
| 30 | Defiler's Leather Boots (20186) | 82.3 |  |  | 5.5 | 87.8 | 103.2 | 86.7 | 105.5 | 92.0 | 101.0 | 84.9 | set partner |  |
| 31 | Spiritcaller Boots (276541) | 87.7 |  |  | 7.1 | 94.8 | 100.6 | 92.4 | 105.1 | 97.8 | 95.0 | 97.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Spiritcaller Treads (273935) | 91.5 |  |  | 3.4 | 94.8 | 100.4 | 92.3 | 105.0 | 97.1 | 95.5 | 98.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 33 | Treads of The Five Thunders (227023) | 88.5 |  |  | 7.6 | 96.1 | 99.5 | 92.7 | 103.6 | 96.0 | 96.0 | 100.6 | top |  |
| 34 | Slippers of The Five Thunders (227007) | 84.7 |  |  | 7.6 | 92.3 | 98.7 | 88.8 | 103.4 | 96.4 | 93.9 | 97.3 | set partner |  |
| 38 | Boots of Gentle Rain (279492) | 93.9 |  |  |  | 93.9 | 97.5 | 89.3 | 102.2 | 93.7 | 93.2 | 98.8 | top |  |
| 45 | Defiler's Lizardhide Boots (20167) | 80.1 |  |  | 4.7 | 84.7 | 96.8 | 82.6 | 99.7 | 88.8 | 94.2 | 85.2 | set partner |  |
| 50 | Spiritcaller Greaves (273939) | 82.5 |  |  | 1.7 | 84.2 | 90.6 | 81.3 | 95.5 | 87.7 | 84.3 | 87.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Greaves of The Five Thunders (227015) | 75.9 |  |  | 7.6 | 83.5 | 88.8 | 79.6 | 93.6 | 86.2 | 83.7 | 87.6 | set partner |  |
| 74 | Boots of Elements (16670) | 61.3 |  |  | 8.8 | 70.1 | 81.5 | 68.8 | 83.8 | 72.9 | 82.2 | 69.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dreadmist Sandals (16704) | 51.9 |  |  | 8.8 | 60.7 | 64.6 | 58.7 | 67.6 | 64.4 | 58.6 | 61.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Boots (16715) | 46.1 |  |  | 11.5 | 57.6 | 61.5 | 55.1 | 64.6 | 60.8 | 57.2 | 60.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 52.3 |  |  |  | 52.3 | 56.4 | 51.7 | 58.5 | 54.1 | 49.5 | 50.5 | unvalued: set not in the sim |  |
| 157 | Magister's Boots (16682) | 38.4 |  |  | 8.8 | 47.2 | 49.2 | 44.3 | 51.9 | 49.9 | 48.0 | 51.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Sandals (16691) | 37.1 |  |  | 8.8 | 45.9 | 48.6 | 43.5 | 51.3 | 48.8 | 45.5 | 48.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Stormcloth Boots (10039) | 38.8 |  |  |  | 38.8 | 41.2 | 38.6 | 43.0 | 40.4 | 37.2 | 37.7 | unvalued: set not in the sim |  |

## finger (40 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 65.3 |  |  |  | 65.3 | 125.0 | 63.9 | 80.9 | 69.0 | 79.5 | 62.3 | top, current |  |
| 2 | The Uncertain Circle (278945) | 84.9 |  |  |  | 84.9 | 119.5 | 81.7 | 110.6 | 97.6 | 116.8 | 85.9 | top | yes |
| 3 | Band of Fallen Ambition (280212) | 53.8 |  |  |  | 53.8 | 114.3 | 52.7 | 66.0 | 54.6 | 72.1 | 53.6 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 91.7 |  |  |  | 91.7 | 111.9 | 87.9 | 102.8 | 88.6 | 107.0 | 80.0 | top, guide | yes |
| 5 | Watcher's Signet of Vigilance (275980) | 87.9 |  |  |  | 87.9 | 107.8 | 84.2 | 98.5 | 84.5 | 103.6 | 76.4 | top, guide |  |
| 6 | Tracker's Signet of Vigilance (275975) | 80.2 |  |  |  | 80.2 | 99.9 | 76.7 | 90.5 | 78.3 | 95.2 | 70.8 | top, guide |  |
| 7 | Ring of Root and Star (278506) | 77.5 |  |  |  | 77.5 | 99.3 | 74.0 | 89.2 | 81.6 | 90.1 | 74.5 | top |  |
| 8 | Cutthroat's Signet (272408) | 52.5 |  |  |  | 52.5 | 96.5 | 51.4 | 66.8 | 55.7 | 68.9 | 50.0 | top, guide |  |
| 9 | Signet of Darkhallow (278981) | 51.5 |  |  |  | 51.5 | 90.3 | 49.5 | 57.7 | 55.3 | 47.1 | 49.1 | top |  |
| 10 | Initiate's Signet of Vigilance (275971) | 68.8 |  |  |  | 68.8 | 87.9 | 65.5 | 78.2 | 68.1 | 83.4 | 61.7 | top |  |
| 11 | Nordrassil's Ward (279518) | 81.0 |  |  |  | 81.0 | 84.2 | 79.7 | 85.7 | 68.9 | 87.3 | 65.0 | top, current |  |
| 12 | Drakeclaw Band of Eluding (10795, suffix 1769) | 53.9 |  |  |  | 53.9 | 69.7 | 52.8 | 68.6 | 44.3 | 87.1 | 43.3 | top |  |
| 12 | Drakeclaw Band of the Monkey (10795, suffix 609) | 51.8 |  |  |  | 51.8 | 60.8 | 50.8 | 60.9 | 47.3 | 67.1 | 42.3 | top |  |
| 13 | Band of the Better Half (284716) | 62.0 |  |  |  | 62.0 | 84.8 | 58.8 | 73.6 | 72.9 | 72.4 | 68.3 | top |  |
| 14 | Basaltus' Seal (278269) | 58.8 |  |  |  | 58.8 | 63.0 | 57.8 | 65.1 | 52.5 | 83.9 | 68.9 | top |  |
| 15 | Band of the Bound Wyrm (278395) | 38.4 |  |  |  | 38.4 | 80.1 | 37.6 | 42.2 | 39.4 | 36.9 | 37.4 | top |  |
| 16 | Warden's Signet of Ferocity (275981) | 46.4 |  |  |  | 46.4 | 79.4 | 45.7 | 50.8 | 47.2 | 43.4 | 44.7 | top |  |
| 17 | Don Julio's Band (19325) | 44.2 |  |  |  | 44.2 | 78.6 | 44.3 | 46.9 | 44.7 | 46.1 | 46.0 | top |  |
| 18 | Watcher's Signet of Ferocity (275976) | 43.4 |  |  |  | 43.4 | 76.3 | 42.7 | 47.6 | 44.2 | 40.6 | 41.8 | top |  |
| 19 | Ring of Last Light (278311) | 45.8 |  |  |  | 45.8 | 73.7 | 45.9 | 47.9 | 45.9 | 48.1 | 48.5 | top |  |
| 20 | Tarnished Elven Ring (18500) | 31.2 |  |  |  | 31.2 | 70.8 | 30.4 | 40.6 | 31.8 | 43.9 | 30.2 | top |  |
| 21 | Tracker's Signet of Ferocity (275972) | 38.0 |  |  |  | 38.0 | 70.6 | 37.3 | 41.8 | 38.7 | 35.7 | 36.6 | top |  |
| 22 | Prismatic Band of Eluding (12017, suffix 1772) | 40.3 |  |  |  | 40.3 | 57.4 | 39.4 | 56.6 | 38.1 | 70.3 | 36.8 | top |  |
| 23 | Venomvessel Ring (280015) | 33.7 |  |  |  | 33.7 | 70.2 | 32.5 | 38.8 | 35.6 | 31.3 | 32.3 | top |  |
| 24 | Ring of Violet Diamonds (278921) | 52.4 |  |  |  | 52.4 | 69.4 | 48.5 | 60.1 | 61.0 | 64.0 | 62.1 | top |  |
| 26 | Ring of Awareness (272409) | 59.0 |  |  |  | 59.0 | 59.0 | 57.8 | 59.2 | 43.5 | 67.3 | 42.0 | top |  |
| 27 | Nighthunt Signet (278547) | 56.2 |  |  |  | 56.2 | 64.3 | 54.4 | 65.4 | 59.0 | 67.1 | 57.7 | top |  |
| 28 | Jungle Ring of Eluding (12016, suffix 1771) | 38.4 |  |  |  | 38.4 | 54.7 | 37.5 | 54.0 | 36.0 | 67.1 | 35.0 | top |  |
| 30 | Dark Iron Ring of Eluding (11945, suffix 1766) | 36.4 |  |  |  | 36.4 | 52.0 | 35.7 | 51.3 | 34.0 | 63.9 | 33.2 | top |  |
| 31 | Arctic Ring of Eluding (12014, suffix 1766) | 36.4 |  |  |  | 36.4 | 52.0 | 35.7 | 51.3 | 34.0 | 63.9 | 33.2 | top |  |
| 33 | Innervating Band (18701) | 45.8 |  |  |  | 45.8 | 59.4 | 45.0 | 59.6 | 49.4 | 63.0 | 43.1 | top |  |
| 34 | Ezra's Seal of Authenticity (276396) | 51.5 |  |  |  | 51.5 | 57.8 | 50.6 | 58.4 | 45.5 | 62.1 | 44.0 | top |  |
| 35 | Myrmidon's Signet (2246) | 52.4 |  |  |  | 52.4 | 60.6 | 51.7 | 61.8 | 55.4 | 58.3 | 50.4 | top, guide |  |
| 36 | Band of the Steadfast Hero (22331) | 54.3 |  |  |  | 54.3 | 55.1 | 53.3 | 55.6 | 42.9 | 60.0 | 40.6 | top |  |
| 38 | Purified Loop (278927) | 53.3 |  |  |  | 53.3 | 54.7 | 51.3 | 55.9 | 44.9 | 58.9 | 43.9 | top |  |
| 39 | Naglering (11669) | 46.5 | 7.8 |  |  | 54.3 | 56.5 | 53.5 | 57.4 | 46.9 | 58.4 | 44.1 | top |  |
| 57 | Band of Flesh (13373) | 45.2 |  |  |  | 45.2 | 50.9 | 44.5 | 52.5 | 47.8 | 46.4 | 43.4 | top |  |
| 62 | Dragonslayer's Signet (18403) | 43.6 |  |  |  | 43.6 | 46.9 | 42.4 | 45.8 | 45.5 | 47.2 | 49.5 | top |  |
| 63 | Ring of Feral Hunger (279512) | 45.9 |  |  |  | 45.9 | 47.0 | 44.1 | 48.8 | 47.6 | 45.5 | 49.2 | top |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 57.1 |  |  |  | 57.1 | 62.3 | 54.0 | 61.3 | 36.8 | 83.4 | 39.5 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 46.0 |  |  |  | 46.0 | 66.0 | 44.9 | 65.1 | 39.0 | 83.2 | 41.0 | top, guide: unmodelled use | yes |
| 3 | Seed of Eternity (278208) | 57.8 |  |  |  | 57.8 | 58.1 | 56.6 | 58.2 | 41.1 | 67.0 | 38.4 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 50.6 |  |  |  | 50.6 | 48.7 | 49.4 | 47.6 | 26.8 | 65.1 | 27.0 | top, guide |  |
| 5 | Prism of Duality (278304) | 12.7 | 9.2 |  |  | 21.8 | 59.4 | 21.3 | 23.6 | 21.6 | 22.0 | 21.8 | top |  |
| 6 | Eye of the Beast (13968) | 10.9 | 44.3 |  |  | 55.2 | 56.8 | 55.9 | 54.0 | 54.7 | 59.0 | 58.2 | top |  |
| 7 | Adaptive Combat Assistant (272437) | 29.2 | 9.1 |  |  | 38.3 | 58.3 | 35.6 | 47.2 | 47.9 | 49.1 | 43.9 | top |  |
| 8 | Chained Essence of Eranikus (10455) | 0.0 | 56.8 |  |  | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | top, guide |  |
| 9 | The Hanging Thread (278939) | 43.0 |  |  |  | 43.0 | 42.8 | 42.8 | 46.8 | 44.5 | 31.3 | 33.8 | top |  |
| 10 | Smolderweb's Eye (13213) | 11.8 |  |  |  | 11.8 | 42.5 | 11.4 | 13.0 | 11.1 | 11.4 | 11.6 | top |  |
| 11 | Smotts' Compass (4130) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top |  |
| 12 | Mark of Tyranny (13966) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top, guide |  |
| 13 | Frostwolf Insignia Rank 3 (17906) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top, unvalued: unmodelled use |  |
| 14 | Frostwolf Insignia Rank 4 (17907) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top, unvalued: unmodelled use |  |
| 15 | Frostwolf Insignia Rank 5 (17908) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top, unvalued: unmodelled use |  |
| 16 | Arena Grand Master (19024) | 23.0 |  |  |  | 23.0 | 33.0 | 22.4 | 32.5 | 19.5 | 41.6 | 20.5 | top, unvalued: unmodelled use |  |
| 17 | Infernal Lasso (219345) | 5.1 | 36.2 |  |  | 41.3 | 41.1 | 41.3 | 41.1 | 41.3 | 41.2 | 41.3 | top |  |
| 18 | The Lion Horn of Stormwind (14557) | 31.2 |  |  |  | 31.2 | 29.9 | 30.4 | 29.3 | 16.5 | 40.0 | 16.6 | top |  |
| 19 | Blackhand's Breadth (13965) | 10.9 | 24.0 |  |  | 34.9 | 36.6 | 35.7 | 33.8 | 34.5 | 38.8 | 38.0 | top |  |
| 20 | Darkmoon Card: Heroism (19287) | 0.0 | 37.7 |  |  | 37.7 | 37.7 | 37.7 | 37.7 | 37.7 | 37.7 | 37.7 | top |  |
| 21 | Everlook Pathcarver (274759) | 4.9 | 32.5 |  |  | 37.4 | 35.1 | 37.4 | 36.3 | 35.4 | 35.6 | 36.5 | top |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 34.5 |  |  | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | 34.5 | top |  |
| 24 | Demon's Blood (10779) | 31.4 |  |  |  | 31.4 | 29.6 | 31.0 | 32.4 | 25.0 | 26.5 | 16.1 | top |  |
| 25 | Shen'dralar Relic (277559) | 27.0 |  |  |  | 27.0 | 27.6 | 26.8 | 30.3 | 27.8 | 20.3 | 22.0 | top |  |
| 26 | Fingerbreaker Stamp (276743) | 23.4 |  |  |  | 23.4 | 22.5 | 22.8 | 22.0 | 12.4 | 30.0 | 12.5 | top |  |
| 27 | Relentless Raider's Seal (272060) | 24.6 |  |  |  | 24.6 | 25.8 | 24.3 | 27.8 | 25.8 | 19.9 | 21.1 | top |  |
| 28 | Scalding Flamehoof (280074) | 21.0 |  |  |  | 21.0 | 24.7 | 20.1 | 25.4 | 22.4 | 25.9 | 21.9 | top |  |
| 29 | Defiler's Talisman (20072) | 22.6 |  |  |  | 22.6 | 24.8 | 22.3 | 25.9 | 24.5 | 20.4 | 21.2 | top, unvalued: unmodelled use |  |
| 31 | Ultra-Flash Shadow Reflector (18639) | 21.1 |  |  |  | 21.1 | 19.5 | 21.1 | 23.6 | 22.4 | 8.6 | 10.4 | unvalued: unmodelled use |  |
| 32 | Parachute-Priest Pager (274761) | 21.1 |  |  |  | 21.1 | 19.5 | 21.1 | 23.6 | 22.4 | 8.6 | 10.4 | top |  |
| 34 | Darkspear Voodoo Seal (272061) | 23.6 |  |  |  | 23.6 | 22.0 | 22.2 | 23.1 | 21.6 | 19.6 | 22.6 | top |  |
| 35 | Weakness Analyzer (272438) | 11.5 | 11.9 |  |  | 23.4 | 22.9 | 23.4 | 23.0 | 23.4 | 23.2 | 23.4 | top |  |
| 36 | Mark of the Chosen (17774) | 0.0 | 21.8 |  |  | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | top |  |
| 37 | Defiler's Talisman (21115) | 18.9 |  |  |  | 18.9 | 20.7 | 18.6 | 21.6 | 20.4 | 17.0 | 17.6 | unvalued: unmodelled use |  |
| 38 | Cannonball Runner (13382) | 5.3 |  |  |  | 5.3 | 20.9 | 5.1 | 6.0 | 5.2 | 5.3 | 5.3 | unvalued: unmodelled use |  |
| 46 | Flamebreak Talisman (280071) | 0.0 | 14.5 |  |  | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | current |  |
| 64 | Vigilance Charm (18370) | 6.3 |  |  |  | 6.3 | 5.8 | 6.3 | 5.8 | 5.6 | 6.5 | 7.1 | guide |  |
| 74 | Heart of Noxxion (17744) | 2.9 |  |  |  | 2.9 | 1.5 | 2.9 | 2.3 | 1.7 | 1.8 | 2.4 | unvalued: unmodelled use |  |
| 77 | Ankh of Life (1713) | 1.7 |  |  |  | 1.7 | 1.8 | 1.2 | 2.4 | 2.3 | 1.2 | 1.7 | unvalued: unmodelled use |  |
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
| 1 | Iceblade Hacker (13952) | 0.0 | 400.5 |  |  | 400.5 | 400.5 | 400.5 | 400.5 | 400.5 | 400.5 | 400.5 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 66.9 |  | 119.1 |  | 186.0 | 213.7 | 183.2 | 201.9 | 198.0 | 204.3 | 191.1 | top |  |
| 3 | Greenhammer (279261) | 48.5 |  | 89.6 |  | 138.2 | 178.1 | 137.1 | 149.0 | 141.1 | 146.2 | 135.8 | top, guide |  |
| 4 | Secare'alas, Edge of Shattering Skies (278461) | 28.8 | 8.8 | 92.1 |  | 129.7 | 171.8 | 128.9 | 133.8 | 130.7 | 128.4 | 128.7 | top |  |
| 5 | Amalgamation Splitter (280207) | 43.9 |  | 106.0 |  | 149.8 | 162.7 | 149.1 | 162.9 | 153.3 | 165.8 | 147.2 | top |  |
| 6 | Eskhandar's Right Claw (18203) | 0.0 | 10.7 | 149.3 | 4.1 | 164.0 | 164.0 | 164.0 | 164.0 | 164.0 | 164.0 | 164.0 | top |  |
| 7 | Bandalar's Grasp (278209) | 85.5 |  | 42.4 |  | 127.9 | 160.8 | 127.0 | 129.2 | 128.9 | 125.7 | 127.1 | top |  |
| 8 | Edge of Obsession (278670) | 38.2 |  | 85.1 |  | 123.3 | 135.6 | 122.7 | 135.6 | 126.3 | 139.9 | 121.1 | top |  |
| 9 | Lefty's Brass Knuckle (22317) | 28.1 |  | 96.3 |  | 124.4 | 133.6 | 124.0 | 133.1 | 125.6 | 139.8 | 123.7 | top |  |
| 10 | Riftbite (278665) | 0.0 |  | 136.6 |  | 136.6 | 136.6 | 136.6 | 136.6 | 136.6 | 136.6 | 136.6 | top |  |
| 11 | Flurry Axe (871) | 0.0 | 44.0 | 90.9 |  | 134.9 | 134.9 | 134.9 | 134.9 | 134.9 | 134.9 | 134.9 | top |  |
| 12 | Dreadmire Hatchet (278227) | 20.8 |  | 112.7 |  | 133.5 | 134.2 | 133.3 | 134.8 | 133.8 | 132.5 | 133.6 | top |  |
| 13 | Dream's Divide (279513) | 93.5 |  | 10.1 |  | 103.6 | 134.4 | 101.7 | 106.7 | 105.8 | 101.8 | 104.9 | top |  |
| 14 | Beastbreaker (278222) | 18.2 |  | 112.9 |  | 131.1 | 131.9 | 130.9 | 132.5 | 131.6 | 129.5 | 130.2 | top |  |
| 15 | Hand of Edward the Odd (2243) | 67.7 | -0.3 | 59.5 |  | 127.0 | 124.4 | 124.5 | 126.4 | 128.4 | 127.6 | 131.8 | top, guide |  |
| 16 | Bone Slicing Hatchet (18737) | 34.4 |  | 79.5 |  | 113.9 | 125.2 | 113.3 | 125.1 | 116.6 | 129.4 | 111.9 | top |  |
| 17 | Bloodfist (11744) | 14.7 | 18.3 | 90.8 |  | 123.8 | 124.5 | 123.6 | 125.1 | 124.3 | 122.4 | 123.0 | top |  |
| 18 | Ironfoe (11684) | 0.0 | 57.7 | 65.8 |  | 123.5 | 123.5 | 123.5 | 123.5 | 123.5 | 123.5 | 123.5 | top, guide |  |
| 19 | Deepscar Knucklebreaker (278555) | 19.9 |  | 100.4 |  | 120.3 | 121.5 | 120.6 | 120.6 | 120.2 | 121.0 | 121.2 | top |  |
| 20 | The Jaw Breaker (22322) | 12.6 |  | 104.9 |  | 117.5 | 119.0 | 118.3 | 116.2 | 116.8 | 121.3 | 120.6 | top |  |
| 22 | Well Balanced Axe (18347) | 38.1 |  | 64.7 |  | 102.8 | 113.2 | 102.2 | 113.6 | 105.8 | 115.0 | 100.5 | top |  |
| 23 | Blood Talon (12795) | 0.0 | -7.3 | 119.8 |  | 112.5 | 112.5 | 112.5 | 112.5 | 112.5 | 112.5 | 112.5 | top |  |
| 27 | Masterwork Stormhammer (12794) | 0.0 | 12.3 | 97.0 |  | 109.3 | 109.3 | 109.3 | 109.3 | 109.3 | 109.3 | 109.3 | guide |  |
| 35 | Fist of Stone (17733) | 21.5 |  | 74.8 |  | 96.3 | 98.3 | 95.8 | 99.6 | 98.2 | 94.0 | 94.9 | unvalued: unmodelled chance on hit |  |
| 46 | Hurd Smasher (13198) | 0.0 |  | 91.6 |  | 91.6 | 91.6 | 91.6 | 91.6 | 91.6 | 91.6 | 91.6 | unvalued: unmodelled chance on hit |  |
| 68 | Fist of Stone (17943) | 5.4 |  | 77.2 |  | 82.6 | 83.4 | 82.6 | 83.7 | 82.7 | 82.9 | 82.7 | unvalued: unmodelled chance on hit |  |
| 102 | Julie's Dagger (6660) | 0.0 |  | 65.0 |  | 65.0 | 65.0 | 65.0 | 65.0 | 65.0 | 65.0 | 65.0 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of the Damned (10804) | 7.8 |  | 46.1 |  | 53.9 | 53.6 | 53.7 | 53.5 | 50.3 | 56.1 | 50.3 | unvalued: unmodelled chance on hit |  |
| 125 | Serenity (12781) | 0.0 |  | 54.0 |  | 54.0 | 54.0 | 54.0 | 54.0 | 54.0 | 54.0 | 54.0 | unvalued: unmodelled chance on hit |  |
| 141 | Demonfork (12621) | 0.0 |  | 47.7 |  | 47.7 | 47.7 | 47.7 | 47.7 | 47.7 | 47.7 | 47.7 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Dagger (10697) | 5.0 |  | 41.7 |  | 46.8 | 46.3 | 46.8 | 46.3 | 46.1 | 46.5 | 46.8 | unvalued: unmodelled use |  |
| 152 | Keris of Zul'Serak (12582) | 0.0 | -2.4 | 43.2 |  | 40.8 | 40.8 | 40.8 | 40.8 | 40.8 | 40.8 | 40.8 | guide |  |

## offhand (53 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 413.6 |  |  |  | 413.6 | 500.9 | 407.7 | 495.0 | 429.8 | 476.0 | 467.7 | top, top shield |  |
| 2 | Barrow Bastion (278992) | 415.5 |  |  |  | 415.5 | 477.1 | 410.6 | 498.6 | 415.2 | 494.8 | 446.9 | top, top shield, current | yes |
| 3 | Bulwark of Lost Seasons (278216) | 418.4 |  |  |  | 418.4 | 474.2 | 413.7 | 496.7 | 419.7 | 487.5 | 453.5 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 385.5 |  |  |  | 385.5 | 440.9 | 382.4 | 460.0 | 400.4 | 444.1 | 433.7 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 342.1 |  |  |  | 342.1 | 395.1 | 338.6 | 416.7 | 359.5 | 416.2 | 408.4 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 347.4 |  |  |  | 347.4 | 391.8 | 343.4 | 409.6 | 341.7 | 409.1 | 371.0 | top, top shield |  |
| 7 | Masterwork Shield of Blocking (10271, suffix 1678) | 286.2 |  |  |  | 286.2 | 357.6 | 283.5 | 373.2 | 261.9 | 402.9 | 319.8 | top, top shield |  |
| 7 | Masterwork Shield of the Defender (10271, suffix 990423) | 313.0 |  |  |  | 313.0 | 355.5 | 309.6 | 372.9 | 318.2 | 363.9 | 344.6 | top |  |
| 7 | Masterwork Shield of the Monkey (10271, suffix 612) | 310.9 |  |  |  | 310.9 | 362.7 | 307.6 | 379.6 | 324.8 | 371.7 | 348.9 | top |  |
| 8 | Hyperion Shield of Blocking (10367, suffix 1678) | 286.2 |  |  |  | 286.2 | 357.6 | 283.5 | 373.2 | 261.9 | 402.9 | 319.8 | top, top shield |  |
| 8 | Hyperion Shield of the Defender (10367, suffix 990423) | 313.0 |  |  |  | 313.0 | 355.5 | 309.6 | 372.9 | 318.2 | 363.9 | 344.6 | top |  |
| 8 | Hyperion Shield of the Monkey (10367, suffix 612) | 310.9 |  |  |  | 310.9 | 362.7 | 307.6 | 379.6 | 324.8 | 371.7 | 348.9 | top |  |
| 9 | Exalted Shield of Blocking (14982, suffix 1678) | 286.2 |  |  |  | 286.2 | 357.6 | 283.5 | 373.2 | 261.9 | 402.9 | 319.8 | top, top shield |  |
| 9 | Exalted Shield of the Defender (14982, suffix 990423) | 313.0 |  |  |  | 313.0 | 355.5 | 309.6 | 372.9 | 318.2 | 363.9 | 344.6 | top |  |
| 9 | Exalted Shield of the Monkey (14982, suffix 612) | 310.9 |  |  |  | 310.9 | 362.7 | 307.6 | 379.6 | 324.8 | 371.7 | 348.9 | top |  |
| 10 | Barrier Shield (18499) | 296.2 |  |  |  | 296.2 | 358.4 | 293.3 | 376.8 | 293.2 | 401.8 | 356.1 | top, top shield |  |
| 11 | Bloodfur Bulwark (280063) | 305.8 |  |  |  | 305.8 | 367.5 | 302.7 | 385.9 | 303.1 | 400.8 | 355.7 | top |  |
| 12 | Mercurial Guard of Blocking (10158, suffix 1678) | 282.2 |  |  |  | 282.2 | 352.9 | 279.6 | 368.3 | 257.6 | 397.7 | 314.8 | top |  |
| 13 | Darrowshire Strongguard (14002) | 332.3 |  |  |  | 332.3 | 376.5 | 328.7 | 395.3 | 334.8 | 387.3 | 364.4 | top, top shield |  |
| 14 | Observer's Shield (18485) | 319.7 |  |  |  | 319.7 | 395.3 | 314.3 | 384.4 | 332.5 | 370.6 | 364.8 | top, top shield |  |
| 15 | Skullflame Shield (1168) | 319.8 | 6.0 |  |  | 325.8 | 371.6 | 322.8 | 392.4 | 338.2 | 372.2 | 363.3 | top, top shield, guide |  |
| 16 | Sacred Protector (16998) | 326.0 |  |  |  | 326.0 | 372.5 | 321.2 | 392.1 | 340.1 | 375.6 | 369.5 | top, top shield |  |
| 17 | Antique Bulwark (281637) | 329.1 |  |  |  | 329.1 | 371.5 | 325.3 | 388.6 | 326.9 | 382.6 | 351.4 | top, top shield |  |
| 18 | Rattlecage Buckler (14528) | 323.4 |  |  |  | 323.4 | 367.8 | 318.6 | 388.3 | 336.9 | 370.5 | 365.0 | top, top shield |  |
| 19 | Raptorscale Bulwark (280014) | 320.8 |  |  |  | 320.8 | 367.6 | 316.5 | 385.9 | 327.1 | 382.5 | 362.1 | top |  |
| 20 | Draconian Aegis of the Legion (22336) | 320.0 |  |  |  | 320.0 | 365.4 | 316.8 | 384.1 | 332.5 | 370.3 | 361.7 | top |  |
| 21 | Triumphant Shield of the Monkey (15687, suffix 614) | 312.8 |  |  |  | 312.8 | 364.7 | 309.5 | 381.8 | 326.8 | 373.4 | 350.7 | top |  |
| 22 | Intricately Runed Shield (18696) | 311.2 |  |  |  | 311.2 | 359.4 | 308.1 | 379.0 | 326.7 | 381.5 | 374.1 | top, top shield |  |
| 23 | Avalanchion's Stony Hide (18673) | 313.0 |  |  |  | 313.0 | 360.1 | 309.8 | 379.3 | 328.0 | 370.4 | 363.2 | top |  |
| 24 | Husk of Nerub'enkan (13529) | 316.8 |  |  |  | 316.8 | 359.8 | 313.5 | 378.8 | 324.2 | 365.3 | 351.8 | top |  |
| 25 | Crest of Supremacy (10835) | 317.4 |  |  |  | 317.4 | 362.2 | 312.9 | 378.7 | 320.4 | 376.3 | 347.3 | top |  |
| 26 | Burrow Barricade (274418) | 312.9 |  |  |  | 312.9 | 358.3 | 309.6 | 376.8 | 325.9 | 357.7 | 349.6 | top |  |
| 27 | Argent Defender (13243) | 311.6 |  |  |  | 311.6 | 357.6 | 308.4 | 376.2 | 324.6 | 360.3 | 351.9 | top |  |
| 28 | Demon Guard of Blocking (10366, suffix 1675) | 276.4 |  |  |  | 276.4 | 338.8 | 273.8 | 354.1 | 260.2 | 373.9 | 309.9 | top |  |
| 29 | Dreadguard's Protector (18756) | 311.6 |  |  |  | 311.6 | 355.6 | 308.6 | 373.7 | 322.4 | 361.8 | 354.0 | top |  |
| 38 | Petrified Bark Shield (18352) | 290.4 |  |  |  | 290.4 | 335.5 | 287.6 | 354.7 | 303.5 | 361.1 | 353.7 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 41.9 |  |  |  | 41.9 | 52.7 | 41.2 | 53.2 | 45.2 | 53.7 | 39.3 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 41.9 |  |  |  | 41.9 | 52.7 | 41.2 | 53.2 | 45.2 | 53.7 | 39.3 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 41.9 |  |  |  | 41.9 | 52.7 | 41.2 | 53.2 | 45.2 | 53.7 | 39.3 | top held |  |
| 95 | Skull of Burning Shadows (13524) | 21.1 |  |  |  | 21.1 | 51.6 | 20.7 | 23.9 | 21.6 | 15.0 | 15.8 | top held |  |
| 96 | Tome of Knowledge (13385) | 40.9 |  |  |  | 40.9 | 48.3 | 39.3 | 49.2 | 43.3 | 51.1 | 42.7 | top held |  |
| 97 | Despair's End (278405) | 45.6 |  |  |  | 45.6 | 47.9 | 43.2 | 50.1 | 48.7 | 44.9 | 48.6 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 38.1 |  |  |  | 38.1 | 47.9 | 37.4 | 48.4 | 41.1 | 48.8 | 35.8 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 38.1 |  |  |  | 38.1 | 47.9 | 37.4 | 48.4 | 41.1 | 48.8 | 35.8 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 38.1 |  |  |  | 38.1 | 47.9 | 37.4 | 48.4 | 41.1 | 48.8 | 35.8 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 38.1 |  |  |  | 38.1 | 47.9 | 37.4 | 48.4 | 41.1 | 48.8 | 35.8 | top held |  |
| 102 | Tome of the Darkspear Prophecy (272087) | 41.9 |  |  |  | 41.9 | 44.7 | 40.4 | 46.8 | 45.0 | 39.9 | 42.5 | top held |  |
| 106 | Arachnidian Branch of Agility (15985, suffix 212) | 26.9 |  |  |  | 26.9 | 38.1 | 26.4 | 37.5 | 28.9 | 44.6 | 25.4 | top held |  |
| 109 | Ancient Cornerstone Grimoire (17067) | 39.0 |  |  |  | 39.0 | 39.8 | 36.5 | 41.9 | 41.5 | 39.4 | 43.3 | top held, unvalued: unmodelled use |  |
| 121 | Book of the Dead (13353) | 26.7 |  |  |  | 26.7 | 28.0 | 23.9 | 30.2 | 29.3 | 27.4 | 31.4 | unvalued: unmodelled use |  |
| 132 | Furbolg Medicine Pouch (16768) | 18.9 |  |  |  | 18.9 | 20.7 | 18.6 | 21.6 | 20.4 | 17.0 | 17.6 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 5.3 |  |  |  | 5.3 | 5.2 | 5.0 | 5.4 | 5.5 | 4.9 | 5.2 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -23.1 |  |  |  | -23.1 | -35.0 | -24.0 | -33.3 | -24.3 | -41.9 | -19.6 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 11.4 |  |  | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | 11.4 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

