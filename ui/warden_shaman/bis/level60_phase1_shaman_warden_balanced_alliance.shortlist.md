# Shortlist: shaman_warden_balanced

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `212e3115590900214621`, in 8m27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.3% (above 8% hit), Defense 387.0 (below 440 Defense), miss+dodge+parry+block 63.2% (below uncrushable).

Final set: hit 8.3% (above 8% hit), Defense 400.0 (below 440 Defense), miss+dodge+parry+block 65.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 9.2773, Crit 6.0351, Parry 5.7571, Dodge 4.8046, MeleeHaste 4.2747, Block -2.8472
- below 8% hit: Hit 16.2967, Expertise 8.5613, Crit 7.0534, Parry 5.3738, MeleeHaste 4.9123, Dodge 4.3467
- above 8% hit: Expertise 9.2773, Crit 6.0351, Parry 5.7571, Dodge 4.8046, MeleeHaste 4.2747, Block -2.8472
- below 440 Defense: Parry 29.5443, Dodge 28.7593, Expertise 14.0371, MeleeHaste 10.1109, Crit 9.8652, Block 4.9463
- above 440 Defense: Parry 21.7843, Dodge 20.7561, Crit 7.9570, MeleeHaste 7.5063, Expertise 5.4497, Defense 2.1984
- below uncrushable: Parry 23.2446, Dodge 22.7173, Block 8.6753, Crit 6.0642, Defense 4.1437, MeleeHaste 2.9454
- above uncrushable: Parry 34.7177, Dodge 33.5310, Block 20.5222, Crit 6.7352, MeleeHaste 5.9393, Defense 4.3829

## head (42 of 1930 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 130.6 |  |  |  | 130.6 | 125.6 | 130.6 | 130.0 | 123.9 | 134.0 | 163.7 | top, current | yes |
| 2 | Howling Peak Helm (279515) | 124.3 |  |  |  | 124.3 | 101.6 | 124.3 | 123.3 | 118.6 | 126.4 | 150.4 | top |  |
| 3 | Mask of the Dreadmother (278936) | 114.4 |  |  |  | 114.4 | 96.0 | 114.4 | 130.8 | 104.5 | 130.1 | 145.3 | top |  |
| 4 | Roostkeeper's Visage (278273) | 119.1 |  |  |  | 119.1 | 107.4 | 119.1 | 138.7 | 104.3 | 119.8 | 123.6 | top |  |
| 5 | Helm of Narv (2245) | 120.6 |  |  |  | 120.6 | 101.8 | 120.6 | 115.1 | 109.4 | 116.1 | 132.3 | top, guide |  |
| 6 | Premier Field Marshal's Flatmail Helm (274188) | 117.2 |  |  | 13.0 | 130.3 | 123.6 | 130.3 | 125.1 | 120.6 | 119.0 | 115.8 | top |  |
| 7 | Premier Field Marshal's Scalemail Helm (274203) | 117.2 |  |  | 13.0 | 130.3 | 123.8 | 130.3 | 125.0 | 121.0 | 118.5 | 115.2 | top |  |
| 8 | Beaststalker's Cap (16677) | 106.4 |  |  | 5.4 | 111.8 | 93.9 | 111.8 | 109.7 | 106.1 | 111.6 | 128.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Outlaw's Collar (279253) | 105.2 |  |  |  | 105.2 | 87.3 | 105.2 | 107.6 | 99.8 | 105.1 | 126.3 | top |  |
| 10 | Premier Field Marshal's Linkmail Helm (274211) | 112.6 |  |  | 13.0 | 125.6 | 117.9 | 125.6 | 116.3 | 114.8 | 113.7 | 109.2 | top |  |
| 11 | Spiritcaller Headdress (280963) | 110.3 |  |  | 1.1 | 111.5 | 124.8 | 111.5 | 102.0 | 102.3 | 101.0 | 99.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 12 | Mask of Festering Madness (278237) | 91.5 |  |  |  | 91.5 | 90.0 | 91.5 | 91.3 | 86.2 | 95.6 | 122.6 | top |  |
| 13 | Dinofrill Casque (280019) | 109.8 |  |  |  | 109.8 | 93.9 | 109.8 | 109.4 | 102.2 | 106.4 | 122.4 | top, guide |  |
| 14 | Spiritcaller Crown (280957) | 119.6 |  |  | 2.6 | 122.2 | 115.6 | 122.2 | 119.0 | 110.6 | 103.6 | 102.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Black Dragonscale Helm (252605) | 99.4 |  |  |  | 99.4 | 84.7 | 99.4 | 105.5 | 102.0 | 104.0 | 121.5 | top |  |
| 16 | Thaloruun, Crown of the Wild King (278488) | 106.0 |  |  |  | 106.0 | 90.4 | 106.0 | 115.7 | 99.9 | 97.6 | 120.1 | top |  |
| 17 | Backwood Helm (18421) | 101.6 |  |  |  | 101.6 | 86.4 | 101.6 | 104.3 | 99.2 | 102.1 | 118.9 | top, guide |  |
| 18 | Triumphant Skullcap of Agility (15684, suffix 370) | 85.0 |  |  |  | 85.0 | 64.5 | 85.0 | 86.9 | 81.1 | 90.1 | 117.5 | top |  |
| 19 | Masterwork Circlet of Agility (10272, suffix 370) | 84.3 |  |  |  | 84.3 | 63.9 | 84.3 | 86.3 | 80.5 | 89.5 | 117.0 | top |  |
| 20 | Shapeshifter's Helm (270117) | 82.3 |  |  |  | 82.3 | 65.2 | 82.3 | 97.0 | 78.7 | 97.9 | 116.3 | top |  |
| 21 | Mercurial Circlet of Agility (10160, suffix 369) | 82.2 |  |  |  | 82.2 | 62.5 | 82.2 | 84.1 | 78.4 | 87.2 | 113.6 | top |  |
| 22 | Magnificent Helmet of Agility (15670, suffix 369) | 81.6 |  |  |  | 81.6 | 61.9 | 81.6 | 83.5 | 77.9 | 86.6 | 113.0 | top |  |
| 23 | Hood of Fractured Halls (278972) | 90.7 |  |  |  | 90.7 | 101.9 | 90.7 | 90.1 | 86.7 | 93.9 | 112.2 | top |  |
| 24 | Helm of the Murkwatch (278417) | 96.4 |  |  |  | 96.4 | 110.9 | 96.4 | 90.0 | 89.8 | 87.7 | 83.1 | top |  |
| 27 | Helmet of Ten Storms (16947) | 107.2 |  |  |  | 107.2 | 103.1 | 107.2 | 104.4 | 103.1 | 98.0 | 93.4 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Savage Gladiator Helm (11729) | 98.0 |  |  | 3.0 | 101.0 | 87.3 | 101.0 | 95.8 | 91.4 | 96.2 | 106.4 | top, guide |  |
| 29 | Shadowcraft Cap (16707) | 79.7 |  |  | 5.4 | 85.1 | 68.5 | 85.1 | 84.2 | 81.3 | 87.7 | 106.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Spiritcaller Helmet (280951) | 101.7 |  |  | 0.7 | 102.4 | 96.9 | 102.4 | 96.9 | 98.4 | 94.2 | 88.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Starsong Circlet (278457) | 72.8 |  |  |  | 72.8 | 101.8 | 72.8 | 65.5 | 67.2 | 67.1 | 65.3 | top |  |
| 36 | Phantomspeaker Mask (278450) | 99.9 |  |  |  | 99.9 | 96.2 | 99.9 | 98.4 | 97.3 | 92.2 | 87.2 | top |  |
| 37 | Face of The Five Thunders (227021) | 94.1 |  |  | 5.4 | 99.5 | 96.2 | 99.5 | 98.1 | 95.7 | 92.7 | 89.1 | top |  |
| 48 | Coif of The Five Thunders (227002) | 89.3 |  |  | 5.4 | 94.7 | 94.1 | 94.7 | 92.9 | 92.1 | 88.4 | 85.3 | top |  |
| 57 | Crown of The Five Thunders (227013) | 85.8 |  |  | 5.4 | 91.2 | 88.2 | 91.2 | 90.4 | 89.2 | 84.5 | 80.3 | set partner |  |
| 67 | Coif of Elements (16667) | 78.0 |  |  | 5.5 | 83.5 | 80.2 | 83.5 | 79.8 | 80.8 | 78.1 | 73.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Defias Enforcer's Mask (287019) | 60.0 |  |  |  | 60.0 | 55.6 | 60.0 | 60.2 | 50.1 | 43.1 | 44.3 | unvalued: set not in the sim |  |
| 115 | Wildheart Cowl (16720) | 45.7 |  |  | 7.2 | 52.8 | 51.3 | 52.8 | 51.5 | 54.3 | 51.3 | 47.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Mask (16698) | 42.5 |  |  | 5.5 | 48.0 | 46.3 | 48.0 | 46.2 | 48.9 | 46.6 | 43.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Devout Crown (16693) | 38.0 |  |  | 5.5 | 43.5 | 42.0 | 43.5 | 42.3 | 45.4 | 42.7 | 38.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Crown (16686) | 37.2 |  |  | 5.5 | 42.7 | 41.4 | 42.7 | 41.7 | 44.0 | 42.0 | 39.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Band (13390) | 36.8 |  |  | 2.5 | 39.2 | 38.2 | 39.2 | 38.3 | 41.2 | 38.7 | 35.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 188 | Twilight Cultist Cowl (20408) | 10.1 |  |  |  | 10.1 | 9.5 | 10.1 | 9.4 | 8.9 | 8.8 | 8.4 | unvalued: set not in the sim |  |
| 190 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 620 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 30.8 |  |  |  | 30.8 | 22.7 | 30.8 | 68.4 | 45.8 | 62.3 | 82.8 | top, guide |  |
| 2 | Oath of Elune (278538) | 43.1 |  |  |  | 43.1 | 38.1 | 43.1 | 74.3 | 54.5 | 67.2 | 78.8 | top | yes |
| 3 | Evil Eye Pendant (18381) | 38.5 |  |  |  | 38.5 | 26.0 | 38.5 | 55.5 | 37.7 | 56.5 | 73.8 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 44.2 |  |  |  | 44.2 | 30.6 | 44.2 | 45.9 | 43.1 | 50.4 | 69.9 | top, guide |  |
| 5 | Prismatic Pendant of Eluding (12048, suffix 1772) | 17.8 |  |  |  | 17.8 | 11.6 | 17.8 | 43.4 | 34.1 | 39.2 | 59.4 | top |  |
| 5 | Prismatic Pendant of the Monkey (12048, suffix 612) | 28.9 |  |  |  | 28.9 | 20.3 | 28.9 | 29.1 | 27.3 | 31.5 | 42.8 | top |  |
| 6 | Great Bear's Mark (278323) | 46.5 |  |  |  | 46.5 | 41.6 | 46.5 | 58.8 | 38.6 | 41.9 | 45.1 | top |  |
| 7 | Verek's Collar (11755) | 23.3 |  |  |  | 23.3 | 20.7 | 23.3 | 52.3 | 37.3 | 45.6 | 56.9 | top, guide |  |
| 8 | Jungle Necklace of Eluding (12046, suffix 1769) | 16.4 |  |  |  | 16.4 | 10.8 | 16.4 | 41.7 | 32.7 | 37.4 | 56.5 | top |  |
| 9 | Locket of Forbidden Love (279498) | 45.8 |  |  |  | 45.8 | 38.7 | 45.8 | 56.3 | 43.2 | 36.8 | 50.4 | top, current |  |
| 10 | Sentinel's Medallion (19538) | 34.7 |  |  |  | 34.7 | 23.5 | 34.7 | 35.6 | 33.3 | 38.8 | 54.3 | top |  |
| 11 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 14.9 |  |  |  | 14.9 | 10.0 | 14.9 | 40.1 | 31.2 | 35.6 | 53.7 | top |  |
| 12 | Swamp Pendant of Eluding (12045, suffix 1768) | 14.9 |  |  |  | 14.9 | 10.0 | 14.9 | 40.1 | 31.2 | 35.6 | 53.7 | top |  |
| 13 | Medallion of Grand Marshal Morris (13091) | 33.1 |  |  |  | 33.1 | 28.0 | 33.1 | 52.4 | 29.7 | 49.4 | 51.6 | top |  |
| 14 | Arctic Pendant of Eluding (12044, suffix 1764) | 13.5 |  |  |  | 13.5 | 9.2 | 13.5 | 38.5 | 29.7 | 33.7 | 50.8 | top |  |
| 15 | Hunter's Trophy (278980) | 31.6 |  |  |  | 31.6 | 48.4 | 31.6 | 31.8 | 29.9 | 34.5 | 46.8 | top |  |
| 16 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 17 | Vermilion Necklace of Eluding (12027, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 17 | Vermilion Necklace of the Monkey (12027, suffix 611) | 27.4 |  |  |  | 27.4 | 19.5 | 27.4 | 27.5 | 25.8 | 29.7 | 39.9 | top |  |
| 18 | Obsidian Pendant of Eluding (12035, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 19 | Granite Necklace of Eluding (12036, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 19 | Granite Necklace of the Monkey (12036, suffix 611) | 27.4 |  |  |  | 27.4 | 19.5 | 27.4 | 27.5 | 25.8 | 29.7 | 39.9 | top |  |
| 20 | Skywarden Pendant (278298) | 29.6 |  |  |  | 29.6 | 37.1 | 29.6 | 32.8 | 29.9 | 33.7 | 47.4 | top |  |
| 24 | Sentinel's Medallion (19539) | 27.7 |  |  |  | 27.7 | 18.8 | 27.7 | 28.5 | 26.6 | 31.1 | 43.4 | top |  |
| 25 | Horn of Ve'han (275736) | 25.0 |  |  |  | 25.0 | 42.7 | 25.0 | 33.5 | 21.9 | 32.1 | 33.1 | top |  |
| 27 | Artifact Seeker's Pendant (277202) | 33.1 |  |  |  | 33.1 | 26.0 | 33.1 | 32.1 | 30.7 | 34.3 | 42.3 | top |  |
| 28 | Gorget of Remorse (278475) | 34.7 |  |  |  | 34.7 | 40.1 | 34.7 | 37.4 | 27.1 | 20.5 | 23.1 | top |  |
| 29 | Onyxia Tooth Pendant (18404) | 26.5 |  |  |  | 26.5 | 38.2 | 26.5 | 30.2 | 27.1 | 28.0 | 35.8 | top |  |
| 30 | Mark of Captivity (287024) | 28.8 |  |  |  | 28.8 | 25.3 | 28.8 | 37.2 | 25.6 | 35.7 | 36.7 | top |  |
| 31 | Shockseed Amulet (278546) | 30.6 |  |  |  | 30.6 | 32.1 | 30.6 | 30.7 | 29.8 | 28.6 | 29.5 | top |  |
| 32 | Star of Mystaria (12103) | 11.3 |  |  |  | 11.3 | 31.8 | 11.3 | 10.7 | 11.9 | 11.1 | 9.9 | top |  |
| 33 | Everstaring Abomination Eye (284097) | 16.8 |  |  |  | 16.8 | 31.5 | 16.8 | 14.9 | 15.1 | 15.1 | 14.4 | top |  |
| 34 | Nacreous Shell Necklace (22403) | 14.4 |  |  |  | 14.4 | 30.0 | 14.4 | 13.5 | 14.3 | 13.9 | 13.1 | top |  |
| 35 | Eskhandar's Collar (18205) | 25.3 |  |  | 2.2 | 27.5 | 26.9 | 27.5 | 29.4 | 27.1 | 25.6 | 26.1 | top |  |
| 36 | King's Covenant (278495) | 10.4 |  |  |  | 10.4 | 29.0 | 10.4 | 10.5 | 11.4 | 10.9 | 10.4 | top |  |
| 39 | Beads of Ogre Might (22150) | 13.1 |  |  |  | 13.1 | 28.5 | 13.1 | 12.0 | 11.8 | 12.0 | 11.9 | top |  |
| 40 | Whisperchain Amulet (278453) | 27.6 |  |  |  | 27.6 | 27.1 | 27.6 | 28.4 | 26.7 | 24.9 | 25.8 | top |  |
| 76 | Lei of Lilies (1315) | 13.0 |  |  |  | 13.0 | 12.0 | 13.0 | 11.9 | 13.2 | 12.3 | 10.9 | unvalued: unmodelled use |  |

## shoulder (43 of 1642 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Theramore Epaulets (271956) | 110.5 |  |  |  | 110.5 | 89.7 | 110.5 | 113.7 | 105.5 | 112.7 | 139.3 | top, current | yes |
| 2 | Mantle of the Greatstag (278212) | 101.2 |  |  |  | 101.2 | 85.0 | 101.2 | 120.0 | 92.1 | 118.2 | 130.8 | top |  |
| 3 | Highlander's Chain Pauldrons (20055) | 107.5 |  |  | 4.5 | 112.0 | 94.1 | 112.0 | 110.0 | 106.1 | 111.7 | 128.9 | top |  |
| 4 | Skullforged Pauldrons (278925) | 107.4 |  |  |  | 107.4 | 88.9 | 107.4 | 106.7 | 102.8 | 108.6 | 127.6 | top |  |
| 5 | Spaulders of the King's Hunt (278410) | 105.2 |  |  |  | 105.2 | 106.1 | 105.2 | 103.2 | 99.1 | 104.4 | 120.6 | top |  |
| 6 | Theramore Pauldrons (271955) | 84.3 |  |  |  | 84.3 | 64.9 | 84.3 | 89.3 | 82.2 | 89.8 | 117.4 | top |  |
| 7 | Highlander's Leather Shoulders (20059) | 94.4 |  |  | 4.5 | 98.9 | 82.7 | 98.9 | 96.5 | 91.6 | 97.8 | 114.6 | top |  |
| 8 | Doomwarden Spaulders (278987) | 95.9 |  |  |  | 95.9 | 86.8 | 95.9 | 114.4 | 82.0 | 91.7 | 95.1 | top |  |
| 9 | Premier Marshal's Flatmail Spaulders (274190) | 98.5 |  |  | 13.0 | 111.5 | 105.4 | 111.5 | 103.8 | 101.7 | 101.7 | 98.4 | top |  |
| 10 | Premier Marshal's Scalemail Spaulders (274205) | 97.8 |  |  | 13.0 | 110.9 | 104.4 | 110.9 | 103.0 | 101.1 | 100.5 | 96.9 | top |  |
| 11 | Stratholme Militia Shoulderguard (18742) | 87.9 |  |  |  | 87.9 | 70.2 | 87.9 | 87.7 | 83.1 | 90.0 | 110.6 | top |  |
| 12 | Spiritcaller Spaulders (280956) | 105.8 |  |  | 2.6 | 108.4 | 102.4 | 108.4 | 107.7 | 96.9 | 87.6 | 87.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Premier Marshal's Linkmail Spaulders (274213) | 93.4 |  |  | 13.0 | 106.4 | 100.4 | 106.4 | 99.4 | 98.4 | 97.0 | 92.7 | top |  |
| 14 | Bone Golem Shoulders (18686) | 86.7 |  |  |  | 86.7 | 71.0 | 86.7 | 86.2 | 82.5 | 88.0 | 104.9 | top, guide |  |
| 15 | Highlander's Mail Pauldrons (20056) | 97.3 |  |  | 3.5 | 100.8 | 89.7 | 100.8 | 97.4 | 95.7 | 97.8 | 103.6 | top |  |
| 16 | Highlander's Lizardhide Shoulders (20060) | 89.5 |  |  | 3.5 | 92.9 | 80.9 | 92.9 | 90.2 | 87.2 | 90.5 | 100.1 | top |  |
| 17 | Spiritcaller Mantle (280962) | 97.5 |  |  | 1.1 | 98.6 | 94.3 | 98.6 | 96.7 | 93.7 | 89.8 | 87.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Pauldrons of the Hollow God (278431) | 77.7 |  |  |  | 77.7 | 98.6 | 77.7 | 73.5 | 73.1 | 71.1 | 67.1 | top |  |
| 19 | Shadowcraft Spaulders (16708) | 63.8 |  |  | 5.4 | 69.2 | 55.9 | 69.2 | 70.2 | 66.0 | 73.7 | 95.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Spaulders of Lost Paths (278421) | 76.2 |  |  |  | 76.2 | 76.8 | 76.2 | 75.1 | 71.2 | 77.1 | 95.4 | top |  |
| 21 | Spiritcaller Spaulders (273934) | 92.3 |  |  | 2.6 | 94.9 | 89.6 | 94.9 | 94.5 | 84.7 | 76.3 | 76.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Wyrmtongue Shoulders (13358) | 67.3 |  |  |  | 67.3 | 49.9 | 67.3 | 68.3 | 63.9 | 71.9 | 94.8 | top |  |
| 23 | Masterwork Pauldrons of Agility (10274, suffix 363) | 70.8 |  |  |  | 70.8 | 55.1 | 70.8 | 71.8 | 67.1 | 73.8 | 94.1 | top |  |
| 24 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 70.8 |  |  |  | 70.8 | 55.1 | 70.8 | 71.8 | 67.1 | 73.8 | 94.1 | top |  |
| 25 | Demondash Spaulders (18320) | 83.0 |  |  |  | 83.0 | 69.8 | 83.0 | 80.4 | 76.2 | 81.3 | 93.9 | top |  |
| 27 | Beaststalker's Mantle (16679) | 82.7 |  |  | 5.4 | 88.1 | 76.6 | 88.1 | 84.9 | 82.4 | 85.1 | 93.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Spiritcaller Epaulets (280944) | 89.6 |  |  | 0.7 | 90.3 | 85.3 | 90.3 | 85.1 | 85.4 | 82.3 | 78.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 35 | Pauldrons of The Five Thunders (227003) | 69.7 |  |  | 5.4 | 75.1 | 88.0 | 75.1 | 70.7 | 69.6 | 68.4 | 65.5 | top |  |
| 36 | Gravesilk Mantle (278942) | 87.6 |  |  |  | 87.6 | 82.5 | 87.6 | 81.6 | 81.0 | 79.4 | 74.9 | top |  |
| 37 | Spiritcaller Mantle (276540) | 84.8 |  |  | 1.1 | 85.9 | 82.2 | 85.9 | 84.6 | 81.7 | 78.2 | 76.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 39 | Skyhowl Spaulder (278959) | 67.2 |  |  |  | 67.2 | 84.9 | 67.2 | 61.9 | 63.0 | 61.8 | 59.7 | top |  |
| 40 | Spaulders of The Five Thunders (227019) | 79.0 |  |  | 5.4 | 84.4 | 80.1 | 84.4 | 84.8 | 75.0 | 66.8 | 66.2 | set partner |  |
| 44 | Savage Gladiator Shoulders (277117) | 65.4 |  |  | 3.0 | 68.5 | 80.4 | 68.5 | 63.1 | 60.8 | 61.2 | 59.2 | set partner |  |
| 48 | Spiritcaller Epaulets (273938) | 77.8 |  |  | 0.7 | 78.5 | 74.2 | 78.5 | 74.0 | 74.2 | 71.5 | 68.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Pauldrons of Elements (16669) | 69.3 |  |  | 5.5 | 74.8 | 72.3 | 74.8 | 69.7 | 70.2 | 68.9 | 65.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Mantle of The Five Thunders (227011) | 67.6 |  |  | 5.4 | 73.0 | 69.5 | 73.0 | 69.0 | 69.1 | 66.9 | 62.9 | set partner |  |
| 66 | Stormshroud Shoulders (15058) | 46.5 |  |  | 0.9 | 47.4 | 45.2 | 47.4 | 71.8 | 60.6 | 60.8 | 71.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 110 | Wildheart Spaulders (16718) | 39.8 |  |  | 7.2 | 47.0 | 45.3 | 47.0 | 45.3 | 46.8 | 44.9 | 41.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Defias Enforcer's Shoulderpads (276741) | 43.0 |  |  |  | 43.0 | 40.8 | 43.0 | 41.5 | 39.3 | 38.5 | 37.9 | unvalued: set not in the sim |  |
| 126 | Dreadmist Mantle (16701) | 36.5 |  |  | 5.5 | 42.1 | 40.0 | 42.1 | 39.7 | 40.4 | 39.7 | 37.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Magister's Mantle (16689) | 27.4 |  |  | 5.5 | 33.0 | 32.1 | 33.0 | 32.3 | 33.9 | 32.4 | 30.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Mantle (16695) | 23.3 |  |  | 5.5 | 28.8 | 28.4 | 28.8 | 28.9 | 31.3 | 29.0 | 26.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Twilight Cultist Mantle (20406) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | 8.7 | 8.2 | 8.1 | 7.7 | unvalued: set not in the sim |  |

## back (42 of 1466 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 47.4 |  |  |  | 47.4 | 34.4 | 47.4 | 72.5 | 61.6 | 69.7 | 97.7 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 57.0 |  |  |  | 57.0 | 51.2 | 57.0 | 76.7 | 46.6 | 48.9 | 53.8 | top, current | yes |
| 3 | Phantom Commander Cloak (278259) | 43.3 |  |  |  | 43.3 | 28.0 | 43.3 | 46.8 | 43.3 | 51.1 | 74.7 | top |  |
| 4 | Omenfur Pelt (278962) | 47.0 |  |  |  | 47.0 | 54.7 | 47.0 | 47.9 | 44.8 | 51.3 | 69.6 | top |  |
| 5 | Shadow Prowler's Cloak (22269) | 42.0 |  |  |  | 42.0 | 30.0 | 42.0 | 42.8 | 40.0 | 45.8 | 62.0 | top |  |
| 6 | Shroud of Bygone Thrones (278514) | 47.0 |  |  |  | 47.0 | 38.1 | 47.0 | 47.0 | 45.9 | 49.7 | 59.6 | top |  |
| 7 | Regent's Veil (278550) | 47.7 |  |  |  | 47.7 | 59.0 | 47.7 | 51.8 | 41.9 | 50.6 | 50.7 | top |  |
| 8 | Redoubt Cloak (18495) | 43.4 |  |  |  | 43.4 | 38.1 | 43.4 | 54.7 | 38.2 | 52.3 | 53.4 | top, guide |  |
| 9 | Cloak of Warding (18413) | 46.2 |  |  |  | 46.2 | 42.4 | 46.2 | 54.2 | 41.3 | 50.5 | 50.4 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 47.4 |  |  |  | 47.4 | 39.5 | 47.4 | 45.4 | 43.3 | 46.6 | 54.0 | top, guide |  |
| 11 | Blisterbane Wrap (12552) | 33.2 |  |  |  | 33.2 | 22.8 | 33.2 | 34.4 | 32.3 | 37.3 | 52.9 | top |  |
| 12 | Cape of the Black Baron (13340) | 32.3 |  |  |  | 32.3 | 22.3 | 32.3 | 34.5 | 32.1 | 37.2 | 52.5 | top |  |
| 13 | Stalwart Cloak (272415) | 38.3 |  |  |  | 38.3 | 51.5 | 38.3 | 34.5 | 33.2 | 33.4 | 32.4 | top |  |
| 14 | Cloak of the Unerring (278412) | 40.3 |  |  |  | 40.3 | 50.1 | 40.3 | 39.0 | 37.4 | 40.7 | 47.2 | top |  |
| 15 | Predator's Shroud (287044) | 39.9 |  |  |  | 39.9 | 31.8 | 39.9 | 38.7 | 36.7 | 40.2 | 49.1 | top |  |
| 16 | Master's Cloak of Agility (10249, suffix 267) | 28.0 |  |  |  | 28.0 | 17.9 | 28.0 | 30.2 | 27.8 | 32.9 | 48.3 | top |  |
| 16 | Master's Cloak of the Defender (10249, suffix 990424) | 32.0 |  |  |  | 32.0 | 28.6 | 32.0 | 37.8 | 28.3 | 36.4 | 36.9 | top |  |
| 17 | Adventurer's Cape of Agility (10258, suffix 267) | 28.0 |  |  |  | 28.0 | 17.9 | 28.0 | 30.2 | 27.8 | 32.9 | 48.3 | top |  |
| 17 | Adventurer's Cape of the Defender (10258, suffix 990424) | 32.0 |  |  |  | 32.0 | 28.6 | 32.0 | 37.8 | 28.3 | 36.4 | 36.9 | top |  |
| 18 | Masterwork Cape of Agility (10267, suffix 267) | 28.0 |  |  |  | 28.0 | 17.9 | 28.0 | 30.2 | 27.8 | 32.9 | 48.3 | top |  |
| 18 | Masterwork Cape of the Defender (10267, suffix 990424) | 32.0 |  |  |  | 32.0 | 28.6 | 32.0 | 37.8 | 28.3 | 36.4 | 36.9 | top |  |
| 19 | Supreme Cape of Agility (15437, suffix 267) | 28.0 |  |  |  | 28.0 | 17.9 | 28.0 | 30.2 | 27.8 | 32.9 | 48.3 | top |  |
| 19 | Supreme Cape of the Defender (15437, suffix 990424) | 32.0 |  |  |  | 32.0 | 28.6 | 32.0 | 37.8 | 28.3 | 36.4 | 36.9 | top |  |
| 20 | Dark Phantom Cape (13122) | 28.0 |  |  |  | 28.0 | 18.1 | 28.0 | 30.4 | 28.7 | 33.3 | 48.2 | top |  |
| 21 | Mighty Cloak of Agility (10148, suffix 267) | 27.8 |  |  |  | 27.8 | 17.8 | 27.8 | 30.0 | 27.7 | 32.8 | 48.2 | top |  |
| 22 | Mercurial Cloak of Agility (10159, suffix 267) | 27.8 |  |  |  | 27.8 | 17.8 | 27.8 | 30.0 | 27.7 | 32.8 | 48.2 | top |  |
| 25 | Eskhandar's Pelt (18204) | 29.7 |  |  | 2.2 | 31.9 | 47.5 | 31.9 | 33.6 | 31.0 | 29.3 | 29.5 | top |  |
| 26 | Astral Veil (278539) | 30.4 |  |  |  | 30.4 | 47.0 | 30.4 | 28.5 | 29.1 | 28.5 | 27.2 | top |  |
| 27 | Decayer's Drape (278270) | 28.5 |  |  |  | 28.5 | 46.8 | 28.5 | 24.1 | 25.6 | 26.3 | 26.5 | top |  |
| 28 | The Emperor's New Cape (11930) | 39.2 |  |  |  | 39.2 | 31.3 | 39.2 | 37.4 | 35.5 | 38.8 | 46.6 | top, guide |  |
| 37 | Premier Sergeant's Cloak (272578) | 34.4 |  |  |  | 34.4 | 28.1 | 34.4 | 34.7 | 34.7 | 36.7 | 43.3 | top |  |
| 38 | Premier Sergeant's Cloak (272698) | 34.4 |  |  |  | 34.4 | 28.1 | 34.4 | 34.7 | 34.7 | 36.7 | 43.3 | top |  |
| 46 | Bloodmoon Cloak (12967) | 36.5 |  |  |  | 36.5 | 32.6 | 36.5 | 39.2 | 31.9 | 38.1 | 38.3 | top |  |
| 55 | Cloak of Wild Majesty (280205) | 33.5 |  |  |  | 33.5 | 29.6 | 33.5 | 38.2 | 38.5 | 30.4 | 31.2 | top |  |
| 56 | Premier Sergeant's Cape (272589) | 38.3 |  |  |  | 38.3 | 35.1 | 38.3 | 34.4 | 33.1 | 33.5 | 32.5 | top |  |
| 57 | Premier Sergeant's Cape (272699) | 38.3 |  |  |  | 38.3 | 35.1 | 38.3 | 34.4 | 33.1 | 33.5 | 32.5 | top |  |
| 59 | Stoneshield Cloak (12551) | 38.1 |  |  |  | 38.1 | 35.7 | 38.1 | 35.1 | 33.5 | 33.3 | 32.0 | top |  |
| 60 | Drape of the Black Thorn (278215) | 36.9 |  |  |  | 36.9 | 35.6 | 36.9 | 37.9 | 35.2 | 33.6 | 33.7 | top |  |
| 61 | Cloak of the Tidemistress (276737) | 32.3 |  |  |  | 32.3 | 37.8 | 32.3 | 29.1 | 28.0 | 28.3 | 27.4 | top |  |
| 62 | Howler's Furs (272414) | 22.4 |  |  |  | 22.4 | 37.3 | 22.4 | 20.7 | 20.1 | 20.2 | 19.8 | top |  |
| 64 | Phantasmal Cloak (18689) | 37.0 |  |  |  | 37.0 | 34.5 | 37.0 | 33.9 | 32.8 | 33.4 | 32.3 | top |  |
| 65 | Drape of the Black March (278917) | 32.9 |  |  |  | 32.9 | 33.1 | 32.9 | 36.9 | 34.2 | 31.0 | 31.1 | top |  |

## chest (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 152.3 |  |  |  | 152.3 | 129.8 | 152.3 | 155.4 | 146.7 | 151.7 | 176.1 | top, current | yes |
| 2 | Warhide Vest (278973) | 148.0 |  |  |  | 148.0 | 122.8 | 148.0 | 146.0 | 140.1 | 148.3 | 173.5 | top |  |
| 3 | Dreambound Husk (278429) | 121.6 |  |  |  | 121.6 | 103.8 | 121.6 | 142.7 | 111.9 | 141.2 | 155.5 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 144.8 |  |  |  | 144.8 | 130.2 | 144.8 | 144.3 | 138.7 | 139.6 | 149.8 | top |  |
| 5 | Wildfang Chainmail (278544) | 130.3 |  |  |  | 130.3 | 126.1 | 130.3 | 128.1 | 123.4 | 129.4 | 148.6 | top |  |
| 6 | Premier Field Marshal's Scalemail Armor (274202) | 133.1 |  |  | 13.0 | 146.2 | 139.1 | 146.2 | 140.2 | 135.5 | 132.6 | 128.7 | top |  |
| 7 | Premier Field Marshal's Flatmail Armor (274187) | 132.9 |  |  | 13.0 | 145.9 | 138.6 | 145.9 | 140.0 | 134.8 | 132.8 | 129.0 | top |  |
| 8 | Premier Field Marshal's Linkmail Armor (274210) | 130.9 |  |  | 13.0 | 144.0 | 136.7 | 144.0 | 138.1 | 133.3 | 130.4 | 126.5 | top |  |
| 9 | Tunic of the Restless (278449) | 106.5 |  |  |  | 106.5 | 103.2 | 106.5 | 105.6 | 99.7 | 110.4 | 141.4 | top |  |
| 10 | Beaststalker's Tunic (16674) | 117.4 |  |  | 5.4 | 122.8 | 104.2 | 122.8 | 120.8 | 116.6 | 122.4 | 140.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dawn Armor (252483) | 89.5 |  |  |  | 89.5 | 81.3 | 89.5 | 97.8 | 89.5 | 100.0 | 138.0 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 104.6 |  |  |  | 104.6 | 97.8 | 104.6 | 104.4 | 98.5 | 109.5 | 137.9 | top |  |
| 13 | Scarletfang Vest (278935) | 98.0 |  |  |  | 98.0 | 103.5 | 98.0 | 107.7 | 91.6 | 96.1 | 137.0 | top |  |
| 14 | Chain of the Dark Elder (278314) | 118.7 |  |  |  | 118.7 | 103.6 | 118.7 | 118.3 | 114.5 | 119.7 | 135.1 | top |  |
| 15 | Spiritcaller Armor (280955) | 132.3 |  |  | 2.6 | 135.0 | 129.1 | 135.0 | 131.4 | 127.8 | 124.1 | 120.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Ogre Forged Hauberk (18530) | 115.7 |  |  |  | 115.7 | 99.0 | 115.7 | 117.4 | 110.5 | 114.8 | 133.1 | top, guide |  |
| 17 | Ritualforged Breastplate (280210) | 120.2 |  |  |  | 120.2 | 130.5 | 120.2 | 112.5 | 110.3 | 109.6 | 104.9 | top |  |
| 18 | Masterwork Breastplate of Agility (10266, suffix 371) | 97.4 |  |  |  | 97.4 | 75.7 | 97.4 | 98.9 | 92.3 | 101.6 | 129.6 | top |  |
| 19 | Triumphant Chestpiece of Agility (15680, suffix 371) | 97.4 |  |  |  | 97.4 | 75.7 | 97.4 | 98.9 | 92.3 | 101.6 | 129.6 | top |  |
| 20 | Spiritcaller Embrace (280961) | 128.2 |  |  | 1.1 | 129.4 | 123.7 | 129.4 | 125.8 | 123.2 | 117.9 | 114.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Savage Gladiator Chain (11726) | 117.6 |  |  | 3.0 | 120.6 | 107.5 | 120.6 | 121.9 | 114.0 | 116.3 | 129.1 | top, guide |  |
| 22 | Mercurial Breastplate of Agility (10157, suffix 371) | 96.6 |  |  |  | 96.6 | 75.0 | 96.6 | 98.1 | 91.6 | 100.9 | 128.9 | top |  |
| 23 | Magnificent Breastplate of Agility (15669, suffix 370) | 93.6 |  |  |  | 93.6 | 72.6 | 93.6 | 95.0 | 88.7 | 97.6 | 124.7 | top |  |
| 25 | Spiritcaller Breastplate (280950) | 121.0 |  |  | 0.7 | 121.7 | 115.0 | 121.7 | 114.7 | 115.1 | 110.8 | 105.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 26 | Blightbark Hauberk (278251) | 100.2 |  |  |  | 100.2 | 121.6 | 100.2 | 94.1 | 93.7 | 91.0 | 85.9 | top |  |
| 28 | Scales of the Devourer (282027) | 112.6 |  |  |  | 112.6 | 98.3 | 112.6 | 108.0 | 103.2 | 108.3 | 120.1 | top |  |
| 30 | Furbolg Rib Protector (280084) | 102.4 |  |  |  | 102.4 | 108.9 | 102.4 | 99.8 | 94.1 | 100.8 | 119.2 | top, guide |  |
| 31 | Shadowcraft Tunic (16721) | 82.6 |  |  | 5.4 | 88.0 | 81.3 | 88.0 | 89.0 | 85.0 | 93.1 | 117.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Breastplate of the Chosen (13090) | 107.2 |  |  |  | 107.2 | 93.8 | 107.2 | 104.8 | 102.6 | 105.3 | 115.0 | top |  |
| 36 | Bloodmail Hauberk (14611) | 90.8 |  |  | 3.6 | 94.4 | 89.2 | 94.4 | 113.1 | 104.3 | 104.8 | 110.9 | top |  |
| 37 | Royal Decorated Armor (11820) | 109.4 |  |  |  | 109.4 | 95.1 | 109.4 | 103.5 | 98.6 | 103.2 | 113.0 | top |  |
| 41 | Chain of The Five Thunders (227024) | 106.9 |  |  | 5.4 | 112.3 | 108.4 | 112.3 | 110.0 | 106.6 | 103.7 | 100.1 | top |  |
| 45 | Breastplate of the Drowned Moon (278931) | 109.7 |  |  |  | 109.7 | 106.7 | 109.7 | 109.8 | 105.9 | 100.7 | 97.0 | top |  |
| 55 | Vest of The Five Thunders (227004) | 98.0 |  |  | 5.4 | 103.4 | 102.5 | 103.4 | 96.2 | 98.6 | 95.9 | 91.1 | set partner |  |
| 57 | Tunic of The Five Thunders (227016) | 97.5 |  |  | 5.4 | 102.9 | 99.3 | 102.9 | 101.2 | 99.2 | 94.5 | 90.1 | set partner |  |
| 59 | Defias Enforcer's Chest (287020) | 76.3 |  |  |  | 76.3 | 59.3 | 76.3 | 76.7 | 72.3 | 80.4 | 102.0 | unvalued: set not in the sim |  |
| 67 | Vest of Elements (16666) | 91.5 |  |  | 5.5 | 97.1 | 94.2 | 97.1 | 90.8 | 90.7 | 89.0 | 85.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dragonscale Breastplate (8367) | 74.4 |  |  |  | 74.4 | 70.0 | 74.4 | 68.2 | 67.1 | 65.0 | 64.9 | unvalued: unmodelled use |  |
| 105 | Stormshroud Armor (15056) | 42.9 |  |  | 0.9 | 43.8 | 44.0 | 43.8 | 73.7 | 60.7 | 58.5 | 69.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Cadaverous Armor (14637) | 53.0 |  |  | 1.0 | 53.9 | 51.1 | 53.9 | 62.6 | 56.9 | 57.8 | 61.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 126 | Wildheart Vest (16706) | 52.6 |  |  | 7.2 | 59.7 | 57.4 | 59.7 | 57.5 | 59.9 | 56.8 | 52.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Dreadmist Robe (16700) | 49.8 |  |  | 5.5 | 55.3 | 54.4 | 55.3 | 51.1 | 54.0 | 52.6 | 49.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Devout Robe (16690) | 40.9 |  |  | 5.5 | 46.4 | 44.8 | 46.4 | 45.0 | 48.0 | 45.2 | 41.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Magister's Robes (16688) | 38.5 |  |  | 5.5 | 44.0 | 42.9 | 44.0 | 43.2 | 46.0 | 43.4 | 39.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | The Postmaster's Tunic (13388) | 42.7 |  |  | 2.5 | 45.2 | 43.6 | 45.2 | 43.3 | 45.5 | 43.5 | 40.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 242 | Twilight Cultist Robe (20407) | 12.3 |  |  |  | 12.3 | 11.6 | 12.3 | 11.5 | 10.9 | 10.7 | 10.3 | unvalued: set not in the sim |  |

## wrist (41 of 1501 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 79.7 |  |  |  | 79.7 | 80.4 | 79.7 | 79.4 | 76.0 | 81.8 | 99.1 | top, current | yes |
| 2 | Sky-Shorn Bracers (278473) | 64.4 |  |  |  | 64.4 | 52.5 | 64.4 | 64.7 | 62.3 | 66.3 | 79.5 | top |  |
| 3 | Forest Stalker's Bracers (19587) | 55.7 |  |  |  | 55.7 | 41.7 | 55.7 | 56.8 | 53.5 | 60.5 | 79.5 | top |  |
| 4 | Nightwarden Bindings (278977) | 55.5 |  |  |  | 55.5 | 65.4 | 55.5 | 56.1 | 52.5 | 59.3 | 78.3 | top |  |
| 5 | Beaststalker's Bindings (16681) | 55.7 |  |  | 5.4 | 61.1 | 49.0 | 61.1 | 60.8 | 57.5 | 62.6 | 77.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Astral Bindings (278300) | 63.6 |  |  |  | 63.6 | 57.3 | 63.6 | 76.2 | 53.9 | 59.7 | 62.3 | top |  |
| 7 | Bands of the Abyss (278435) | 52.1 |  |  |  | 52.1 | 39.2 | 52.1 | 52.8 | 49.5 | 55.5 | 72.5 | top |  |
| 8 | Forest Stalker's Bracers (19589) | 49.0 |  |  |  | 49.0 | 36.5 | 49.0 | 50.1 | 47.1 | 53.3 | 70.3 | top |  |
| 9 | Stillwind's Bindings (278502) | 51.5 |  |  |  | 51.5 | 55.7 | 51.5 | 51.2 | 48.1 | 53.5 | 68.3 | top |  |
| 10 | Destructive Bindings (278948) | 53.6 |  |  |  | 53.6 | 59.4 | 53.6 | 59.8 | 56.4 | 53.0 | 66.6 | top |  |
| 11 | Shadowcraft Bracers (16710) | 42.1 |  |  | 5.4 | 47.5 | 36.2 | 47.5 | 48.2 | 45.4 | 50.7 | 65.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Premier Knight-Captain's Scalemail Bracers (274201) | 64.5 |  |  |  | 64.5 | 60.3 | 64.5 | 59.3 | 58.4 | 58.0 | 55.6 | top |  |
| 13 | Premier Knight-Captain's Flatmail Bracers (274186) | 64.3 |  |  |  | 64.3 | 59.9 | 64.3 | 59.1 | 57.8 | 58.1 | 55.8 | top |  |
| 14 | Blackmaw Bindings (287030) | 47.9 |  |  |  | 47.9 | 37.9 | 47.9 | 48.9 | 46.6 | 50.5 | 63.7 | top |  |
| 15 | Bracers of Unending Watch (278978) | 58.6 |  |  |  | 58.6 | 52.3 | 58.6 | 63.2 | 61.4 | 51.4 | 52.7 | top |  |
| 16 | Premier Knight-Captain's Linkmail Bracers (274209) | 63.2 |  |  |  | 63.2 | 58.9 | 63.2 | 58.2 | 57.4 | 56.9 | 54.3 | top |  |
| 17 | Marksman Bands (18296) | 51.1 |  |  |  | 51.1 | 40.9 | 51.1 | 50.3 | 47.3 | 51.4 | 62.9 | top |  |
| 18 | Pyremail Wristguards of Agility (11765, suffix 267) | 45.4 |  |  |  | 45.4 | 34.4 | 45.4 | 46.4 | 43.3 | 48.1 | 62.8 | top |  |
| 19 | Satyrhide Armbands (270125) | 46.8 |  |  |  | 46.8 | 36.6 | 46.8 | 48.1 | 46.0 | 49.8 | 62.8 | top |  |
| 20 | Masterwork Bracers of Agility (10265, suffix 267) | 44.9 |  |  |  | 44.9 | 33.9 | 44.9 | 46.0 | 42.9 | 47.7 | 62.4 | top |  |
| 21 | Triumphant Bracers of Agility (15679, suffix 267) | 44.6 |  |  |  | 44.6 | 33.6 | 44.6 | 45.7 | 42.6 | 47.4 | 62.2 | top |  |
| 22 | Mercurial Bracers of Agility (10156, suffix 267) | 44.3 |  |  |  | 44.3 | 33.3 | 44.3 | 45.4 | 42.3 | 47.2 | 61.9 | top |  |
| 23 | Magnificent Bracers of Agility (15668, suffix 267) | 43.6 |  |  |  | 43.6 | 32.7 | 43.6 | 44.8 | 41.7 | 46.6 | 61.4 | top |  |
| 24 | Vambraces of Echoing Stone (279494) | 59.1 |  |  |  | 59.1 | 57.8 | 59.1 | 59.5 | 56.8 | 54.1 | 52.8 | top |  |
| 25 | Bracers of Natural Order (278458) | 59.0 |  |  |  | 59.0 | 56.1 | 59.0 | 55.5 | 54.9 | 54.6 | 52.1 | top |  |
| 26 | Magistrate's Cuffs (18726) | 47.9 |  |  |  | 47.9 | 42.3 | 47.9 | 58.9 | 42.2 | 56.2 | 57.1 | top |  |
| 27 | Rubicund Armguards (11679) | 53.5 |  |  |  | 53.5 | 45.2 | 53.5 | 51.2 | 48.9 | 51.7 | 58.6 | top, guide |  |
| 29 | Bracers of Elsewhere (278943) | 57.7 |  |  |  | 57.7 | 58.2 | 57.7 | 51.7 | 52.9 | 52.7 | 51.4 | top |  |
| 32 | Snowdrift Bindings (278321) | 56.8 |  |  |  | 56.8 | 54.4 | 56.8 | 55.6 | 54.8 | 52.5 | 49.9 | top |  |
| 33 | Tranquil Wristguards (279256) | 56.4 |  |  |  | 56.4 | 53.1 | 56.4 | 52.7 | 51.9 | 51.9 | 49.5 | top, guide |  |
| 34 | Stormroot Bindings (278213) | 56.0 |  |  |  | 56.0 | 53.2 | 56.0 | 52.7 | 52.8 | 51.1 | 49.4 | top |  |
| 35 | Time-Forgotten Bindings (287041) | 41.6 |  |  |  | 41.6 | 54.9 | 41.6 | 38.0 | 37.0 | 36.6 | 35.0 | top |  |
| 38 | Bands of The Five Thunders (227017) | 48.7 |  |  | 5.4 | 54.1 | 51.6 | 54.1 | 51.0 | 50.5 | 50.2 | 48.1 | top |  |
| 39 | Slashclaw Bracers (13211) | 44.0 |  |  |  | 44.0 | 53.7 | 44.0 | 42.8 | 41.4 | 42.9 | 48.4 | top, guide |  |
| 51 | Bindings of The Five Thunders (227001) | 46.1 |  |  | 5.4 | 51.5 | 51.2 | 51.5 | 47.5 | 48.3 | 47.7 | 46.1 | top |  |
| 66 | Bracers of The Five Thunders (227009) | 41.8 |  |  | 5.4 | 47.2 | 45.2 | 47.2 | 44.9 | 45.6 | 43.8 | 41.1 | set partner |  |
| 73 | Bindings of Elements (16671) | 36.8 |  |  | 5.5 | 42.4 | 45.5 | 42.4 | 40.4 | 41.0 | 39.4 | 37.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Bracers (16703) | 23.6 |  |  | 5.5 | 29.1 | 27.8 | 29.1 | 27.8 | 28.9 | 27.9 | 26.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Wildheart Bracers (16714) | 18.9 |  |  | 7.2 | 26.1 | 25.8 | 26.1 | 26.1 | 27.1 | 26.0 | 24.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Magister's Bindings (16683) | 19.5 |  |  | 5.5 | 25.0 | 25.6 | 25.0 | 23.6 | 25.8 | 24.7 | 23.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Bracers (16697) | 18.5 |  |  | 5.5 | 24.0 | 23.2 | 24.0 | 23.2 | 24.6 | 23.4 | 21.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1772 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 90.8 |  |  |  | 90.8 | 72.3 | 90.8 | 97.2 | 91.0 | 96.9 | 123.0 | top |  |
| 2 | Felclaw Gauntlets (278655) | 101.4 |  |  |  | 101.4 | 82.8 | 101.4 | 100.4 | 96.2 | 102.7 | 122.4 | top |  |
| 3 | Mourning Handguards (279257) | 99.7 |  |  |  | 99.7 | 81.5 | 99.7 | 98.2 | 94.3 | 100.7 | 119.4 | top, guide |  |
| 4 | Talons of the Iron Raven (279503) | 95.1 |  |  |  | 95.1 | 81.6 | 95.1 | 117.3 | 81.7 | 84.8 | 100.3 | top, current | yes |
| 5 | Theramore Gloves (271948) | 82.3 |  |  |  | 82.3 | 61.7 | 82.3 | 83.2 | 78.3 | 88.3 | 115.2 | top |  |
| 6 | Mooncrusher Handguards (278924) | 95.3 |  |  |  | 95.3 | 86.6 | 95.3 | 111.2 | 81.7 | 90.1 | 92.8 | top |  |
| 7 | Gauntlets of Deftness (22410) | 90.3 |  |  |  | 90.3 | 73.5 | 90.3 | 89.3 | 84.7 | 90.9 | 109.3 | top, guide |  |
| 8 | Gloves of Stolen Divinity (280209) | 79.7 |  |  |  | 79.7 | 63.8 | 79.7 | 84.0 | 77.8 | 84.1 | 106.5 | top |  |
| 9 | Premier Lieutenant Commander's Flatmail Gauntlets (274184) | 90.0 |  |  | 13.0 | 103.0 | 97.4 | 103.0 | 96.0 | 94.4 | 94.4 | 91.3 | top |  |
| 10 | Quickdraw Gloves (18377) | 66.6 |  |  |  | 66.6 | 56.2 | 66.6 | 92.0 | 70.9 | 88.0 | 101.8 | top |  |
| 11 | Premier Lieutenant Commander's Scalemail Gauntlets (274199) | 88.0 |  |  | 13.0 | 101.1 | 95.5 | 101.1 | 94.2 | 93.0 | 92.3 | 89.0 | top |  |
| 12 | Gloves of Bitter Service (278464) | 79.4 |  |  |  | 79.4 | 89.6 | 79.4 | 99.8 | 69.1 | 83.5 | 86.5 | top |  |
| 13 | Spiritcaller Grips (280952) | 84.0 |  |  | 2.6 | 86.6 | 98.5 | 86.6 | 81.7 | 80.7 | 79.7 | 77.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Legionmaster's Handgrips (278988) | 78.6 |  |  |  | 78.6 | 98.1 | 78.6 | 75.3 | 72.7 | 70.9 | 70.2 | top |  |
| 15 | Theramore Gloves (271949) | 69.9 |  |  |  | 69.9 | 52.4 | 69.9 | 70.7 | 66.5 | 75.0 | 98.0 | top |  |
| 16 | Premier Lieutenant Commander's Linkmail Gauntlets (274207) | 84.0 |  |  | 13.0 | 97.0 | 91.5 | 97.0 | 90.4 | 89.9 | 88.5 | 84.7 | top |  |
| 17 | Desertstalkers's Gauntlets (20713) | 82.6 |  |  |  | 82.6 | 68.4 | 82.6 | 81.0 | 77.6 | 82.5 | 96.6 | top |  |
| 18 | Godhunter Grips (278390) | 74.6 |  |  |  | 74.6 | 67.4 | 74.6 | 74.1 | 70.2 | 77.7 | 96.1 | top |  |
| 19 | Spiritcaller Gloves (280958) | 80.3 |  |  | 1.1 | 81.4 | 93.4 | 81.4 | 76.8 | 77.3 | 74.5 | 71.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Thunderwake Handguards (278510) | 74.3 |  |  |  | 74.3 | 92.9 | 74.3 | 68.8 | 67.6 | 66.9 | 64.1 | top |  |
| 21 | Beaststalker's Gloves (16676) | 71.2 |  |  | 5.4 | 76.6 | 64.8 | 76.6 | 76.0 | 74.2 | 77.3 | 88.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Theramore Handguards (271950) | 88.6 |  |  |  | 88.6 | 84.1 | 88.6 | 83.2 | 82.3 | 80.5 | 76.3 | top |  |
| 23 | Masterwork Gauntlets of Agility (10268, suffix 363) | 64.0 |  |  |  | 64.0 | 48.6 | 64.0 | 65.4 | 61.0 | 67.8 | 88.3 | top |  |
| 24 | Triumphant Gauntlets of Agility (15682, suffix 363) | 64.0 |  |  |  | 64.0 | 48.6 | 64.0 | 65.4 | 61.0 | 67.8 | 88.3 | top |  |
| 25 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 72.9 |  |  |  | 72.9 | 59.5 | 72.9 | 71.0 | 67.0 | 72.2 | 86.3 | top |  |
| 26 | Plaguebat Fur Gloves (18744) | 65.2 |  |  |  | 65.2 | 52.4 | 65.2 | 71.4 | 60.0 | 72.2 | 86.2 | top |  |
| 27 | Spiritcaller Grips (273933) | 72.8 |  |  | 2.6 | 75.4 | 86.2 | 75.4 | 71.1 | 70.2 | 69.3 | 67.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Starbreaker Gauntlets (278496) | 85.9 |  |  |  | 85.9 | 83.8 | 85.9 | 85.5 | 82.9 | 80.4 | 77.5 | top |  |
| 29 | Scalegut Clenchers (275616) | 78.5 |  |  |  | 78.5 | 66.5 | 78.5 | 74.9 | 71.4 | 75.0 | 85.2 | guide |  |
| 33 | Spiritcaller Gauntlets (280949) | 81.8 |  |  | 0.7 | 82.5 | 77.9 | 82.5 | 78.0 | 78.0 | 75.6 | 72.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Voone's Vice Grips (13963) | 67.8 |  |  |  | 67.8 | 82.4 | 67.8 | 64.5 | 61.1 | 64.3 | 72.0 | top, guide |  |
| 36 | Spiritcaller Gloves (276539) | 69.8 |  |  | 1.1 | 70.9 | 81.8 | 70.9 | 66.9 | 67.3 | 64.9 | 62.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 38 | Skyfury Gauntlets (20133) | 65.8 |  |  |  | 65.8 | 79.5 | 65.8 | 64.8 | 60.9 | 58.8 | 57.7 | top |  |
| 39 | Soulwake Gauntlets (278438) | 79.3 |  |  |  | 79.3 | 76.1 | 79.3 | 78.0 | 76.0 | 72.3 | 69.1 | top |  |
| 40 | Savage Gladiator Grips (11730) | 70.5 |  |  | 3.0 | 73.6 | 64.2 | 73.6 | 71.2 | 69.1 | 71.6 | 78.4 | set partner |  |
| 41 | Gauntlets of The Five Thunders (227006) | 59.4 |  |  | 5.4 | 64.8 | 78.2 | 64.8 | 61.4 | 61.8 | 59.9 | 56.5 | top |  |
| 46 | Shadowcraft Gloves (16712) | 53.4 |  |  | 5.4 | 58.8 | 47.9 | 58.8 | 58.9 | 57.2 | 61.5 | 74.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Spiritcaller Gauntlets (273937) | 71.0 |  |  | 0.7 | 71.7 | 67.7 | 71.7 | 67.8 | 67.8 | 65.7 | 63.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 66 | Fists of The Five Thunders (227022) | 64.0 |  |  | 5.4 | 69.4 | 67.5 | 69.4 | 69.6 | 66.9 | 64.4 | 62.6 | set partner |  |
| 72 | Bloodmail Gauntlets (14615) | 62.2 |  |  | 3.6 | 65.8 | 63.7 | 65.8 | 66.1 | 63.2 | 60.9 | 59.0 | set partner |  |
| 76 | Gauntlets of Elements (16672) | 45.1 |  |  | 5.5 | 50.6 | 63.6 | 50.6 | 48.8 | 49.7 | 47.2 | 43.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Grasp of The Five Thunders (227014) | 54.6 |  |  | 5.4 | 60.0 | 57.6 | 60.0 | 57.2 | 58.3 | 55.8 | 51.9 | set partner |  |
| 122 | Dreadmist Wraps (16705) | 28.0 |  |  | 5.5 | 33.5 | 48.1 | 33.5 | 31.8 | 33.4 | 31.9 | 29.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Cadaverous Gloves (14640) | 41.0 |  |  | 1.0 | 41.9 | 39.7 | 41.9 | 39.1 | 37.8 | 37.7 | 36.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Stormshroud Gloves (21278) | 23.5 |  |  | 0.9 | 24.4 | 40.7 | 24.4 | 27.0 | 24.3 | 22.2 | 22.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 156 | Magister's Gloves (16684) | 25.3 |  |  | 5.5 | 30.8 | 30.1 | 30.8 | 30.2 | 32.5 | 30.4 | 27.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Wildheart Gloves (16717) | 20.9 |  |  | 7.2 | 28.1 | 28.1 | 28.1 | 28.3 | 30.6 | 27.9 | 24.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Devout Gloves (16692) | 23.4 |  |  | 5.5 | 29.0 | 28.2 | 29.0 | 28.2 | 30.4 | 28.4 | 25.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 1616 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 108.5 |  |  |  | 108.5 | 83.7 | 108.5 | 133.7 | 101.9 | 134.8 | 163.6 | top, current | yes |
| 2 | Darklash Girdle (278951) | 103.3 |  |  |  | 103.3 | 85.9 | 103.3 | 106.4 | 100.6 | 105.3 | 125.7 | top |  |
| 3 | Belt of Endless Marches (278256) | 93.2 |  |  |  | 93.2 | 73.0 | 93.2 | 95.1 | 91.6 | 99.0 | 123.6 | top |  |
| 4 | Blackmaw Chain Belt (280067) | 77.2 |  |  |  | 77.2 | 62.3 | 77.2 | 100.0 | 87.8 | 95.7 | 122.7 | top, guide |  |
| 5 | Lover's Guile (278965) | 74.5 |  |  |  | 74.5 | 77.3 | 74.5 | 74.2 | 70.1 | 78.1 | 98.8 | top |  |
| 6 | Moonsplitter Cord (278308) | 62.6 |  |  |  | 62.6 | 63.7 | 62.6 | 70.1 | 65.4 | 70.7 | 94.6 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 82.5 |  |  |  | 82.5 | 91.3 | 82.5 | 77.3 | 76.2 | 76.2 | 72.9 | top |  |
| 8 | Veilpiercer Girdle (280070) | 65.6 |  |  |  | 65.6 | 54.3 | 65.6 | 82.5 | 60.9 | 80.7 | 89.7 | top |  |
| 9 | Scalegut Belt (275617) | 77.5 |  |  |  | 77.5 | 63.9 | 77.5 | 75.0 | 71.2 | 75.8 | 89.5 | top, guide |  |
| 10 | Marksman's Girdle (22232) | 62.8 |  |  |  | 62.8 | 63.9 | 62.8 | 64.5 | 60.5 | 67.1 | 87.3 | top |  |
| 11 | Sash of the Grand Hunt (22207) | 73.5 |  |  |  | 73.5 | 60.2 | 73.5 | 72.0 | 68.6 | 73.5 | 87.1 | top |  |
| 12 | Premier Knight-Captain's Scalemail Waistband (274200) | 86.9 |  |  |  | 86.9 | 81.3 | 86.9 | 80.3 | 79.6 | 78.8 | 75.2 | top |  |
| 13 | Waistband of Ala'ro (278320) | 74.3 |  |  |  | 74.3 | 86.4 | 74.3 | 69.0 | 68.3 | 67.4 | 64.4 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 48.2 |  |  |  | 48.2 | 44.7 | 48.2 | 86.2 | 61.9 | 73.7 | 85.9 | top |  |
| 15 | Belt of the Trickster (22325) | 59.0 |  |  |  | 59.0 | 42.7 | 59.0 | 60.3 | 56.3 | 64.1 | 86.2 | top |  |
| 16 | Bloodmail Belt (14614) | 71.2 |  |  | 3.6 | 74.8 | 64.0 | 74.8 | 73.4 | 70.9 | 74.8 | 84.9 | top |  |
| 17 | Foresight Girdle of Agility (13387, suffix 362) | 61.2 |  |  |  | 61.2 | 46.6 | 61.2 | 62.6 | 58.4 | 64.8 | 84.4 | top |  |
| 17 | Foresight Girdle of the Monkey (13387, suffix 621) | 69.4 |  |  |  | 69.4 | 56.7 | 69.4 | 67.5 | 63.7 | 68.6 | 81.6 | top |  |
| 18 | Premier Knight-Captain's Flatmail Waistband (274185) | 83.4 |  |  |  | 83.4 | 77.8 | 83.4 | 76.9 | 75.5 | 75.6 | 72.5 | top |  |
| 19 | Warpwood Binding (18393) | 70.7 |  |  |  | 70.7 | 60.4 | 70.7 | 73.4 | 68.6 | 70.6 | 82.9 | top, guide |  |
| 20 | Masterwork Girdle of Agility (10269, suffix 362) | 58.8 |  |  |  | 58.8 | 44.3 | 58.8 | 60.4 | 56.3 | 62.7 | 82.4 | top |  |
| 21 | Mercurial Girdle of Agility (10154, suffix 362) | 58.4 |  |  |  | 58.4 | 43.9 | 58.4 | 59.9 | 55.8 | 62.3 | 82.0 | top |  |
| 22 | Triumphant Girdle of Agility (15683, suffix 362) | 57.9 |  |  |  | 57.9 | 43.4 | 57.9 | 59.5 | 55.4 | 61.9 | 81.6 | top |  |
| 23 | Dinosaur Hide Belt (287040) | 72.2 |  |  |  | 72.2 | 60.2 | 72.2 | 69.1 | 65.5 | 69.9 | 80.8 | top |  |
| 24 | Premier Knight-Captain's Linkmail Waistband (274208) | 80.0 |  |  |  | 80.0 | 74.7 | 80.0 | 73.8 | 73.6 | 72.2 | 68.4 | top |  |
| 25 | Stormpike Mail Girdle (19092) | 68.5 |  |  |  | 68.5 | 57.5 | 68.5 | 67.1 | 64.8 | 68.1 | 78.1 | top, guide |  |
| 27 | Girdle of Soothing Winds (278295) | 77.3 |  |  |  | 77.3 | 74.4 | 77.3 | 76.7 | 74.6 | 71.2 | 68.3 | top |  |
| 28 | Girdle of The Five Thunders (227018) | 58.2 |  |  | 5.4 | 63.6 | 76.9 | 63.6 | 60.0 | 59.3 | 58.7 | 56.2 | top |  |
| 29 | Starcaller Cord (279489) | 76.6 |  |  |  | 76.6 | 74.9 | 76.6 | 70.3 | 71.0 | 70.2 | 67.6 | top |  |
| 35 | Belt of Faded Steps (278416) | 72.7 |  |  |  | 72.7 | 70.1 | 72.7 | 72.5 | 69.9 | 67.6 | 65.2 | top |  |
| 36 | Shadowcraft Belt (16713) | 51.5 |  |  | 5.4 | 56.9 | 46.0 | 56.9 | 57.1 | 55.5 | 59.8 | 72.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Beaststalker's Belt (16680) | 59.0 |  |  | 5.4 | 64.4 | 55.9 | 64.4 | 64.0 | 63.1 | 65.0 | 72.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Nagmara's Whipping Belt (11866) | 57.0 |  |  |  | 57.0 | 50.6 | 57.0 | 72.1 | 50.8 | 68.9 | 70.2 | top |  |
| 40 | Grovemender's Cinch (278392) | 71.1 |  |  |  | 71.1 | 69.0 | 71.1 | 71.2 | 69.2 | 65.7 | 63.1 | top |  |
| 48 | Cord of The Five Thunders (227008) | 61.1 |  |  | 5.4 | 66.5 | 64.7 | 66.5 | 66.9 | 64.7 | 61.6 | 59.6 | top |  |
| 54 | Wildkeeper's Cord (278204) | 43.3 |  |  |  | 43.3 | 65.7 | 43.3 | 40.7 | 41.8 | 40.6 | 37.7 | top |  |
| 56 | Sash of The Five Thunders (227010) | 58.8 |  |  | 5.4 | 64.2 | 61.8 | 64.2 | 62.9 | 62.6 | 59.6 | 56.4 | set partner |  |
| 64 | Highlander's Chain Girdle (20043) | 58.0 |  |  | 4.5 | 62.5 | 60.4 | 62.5 | 62.5 | 58.7 | 56.6 | 55.8 | set partner |  |
| 66 | Highlander's Mail Girdle (20044) | 57.6 |  |  | 3.5 | 61.1 | 59.2 | 61.1 | 61.9 | 59.8 | 56.6 | 54.4 | set partner |  |
| 85 | Cord of Elements (16673) | 49.4 |  |  | 5.5 | 54.9 | 54.3 | 54.9 | 52.1 | 53.7 | 52.2 | 49.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Highlander's Leather Girdle (20045) | 46.2 |  |  | 4.5 | 50.7 | 49.6 | 50.7 | 51.8 | 48.5 | 46.4 | 46.0 | set partner |  |
| 94 | Highlander's Lizardhide Girdle (20046) | 45.9 |  |  | 3.5 | 49.3 | 48.3 | 49.3 | 51.2 | 49.5 | 46.3 | 44.5 | set partner |  |
| 96 | Cadaverous Belt (14636) | 40.2 |  |  | 1.0 | 41.2 | 38.6 | 41.2 | 50.2 | 45.1 | 46.2 | 50.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 118 | Wildheart Belt (16716) | 33.2 |  |  | 7.2 | 40.3 | 38.9 | 40.3 | 39.1 | 40.9 | 38.9 | 36.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Dreadmist Belt (16702) | 28.6 |  |  | 5.5 | 34.1 | 33.6 | 34.1 | 32.5 | 34.6 | 33.2 | 31.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Magister's Belt (16685) | 25.0 |  |  | 5.5 | 30.5 | 30.4 | 30.5 | 29.5 | 31.5 | 30.2 | 28.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Devout Belt (16696) | 20.1 |  |  | 5.5 | 25.6 | 25.4 | 25.6 | 25.8 | 28.3 | 26.1 | 23.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2011 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 134.3 |  |  |  | 134.3 | 123.7 | 134.3 | 137.8 | 128.1 | 138.0 | 172.5 | top |  |
| 2 | Legguards of the Chromatic Defier (12903) | 130.5 |  |  |  | 130.5 | 105.4 | 130.5 | 129.6 | 123.6 | 133.3 | 163.2 | top, guide |  |
| 3 | Leggings of Borrowed Flesh (278436) | 119.7 |  |  |  | 119.7 | 97.1 | 119.7 | 126.2 | 119.1 | 126.0 | 155.9 | top |  |
| 4 | Premier Marshal's Flatmail Leggings (274189) | 123.1 |  |  | 13.0 | 136.2 | 127.7 | 136.2 | 152.6 | 141.1 | 143.6 | 151.2 | top |  |
| 5 | Prestor's Stride (278553) | 129.0 |  |  |  | 129.0 | 122.7 | 129.0 | 126.9 | 121.4 | 129.2 | 152.3 | top |  |
| 6 | Sentinel's Leather Pants (22749) | 118.8 |  |  |  | 118.8 | 95.8 | 118.8 | 120.4 | 112.2 | 120.5 | 148.4 | top |  |
| 7 | Greatbear Legguards (278958) | 123.3 |  |  |  | 123.3 | 104.3 | 123.3 | 144.6 | 109.7 | 127.8 | 145.4 | top, current | yes |
| 8 | Nightsaber Leggings (279488) | 107.5 |  |  |  | 107.5 | 100.0 | 107.5 | 105.5 | 99.5 | 109.9 | 137.3 | top |  |
| 9 | Premier Marshal's Scalemail Leggings (274204) | 124.2 |  |  | 13.0 | 137.2 | 130.6 | 137.2 | 131.9 | 127.6 | 124.8 | 121.3 | top |  |
| 10 | Dusksong Dungarees (278294) | 115.2 |  |  |  | 115.2 | 93.6 | 115.2 | 122.3 | 106.1 | 105.3 | 135.7 | top |  |
| 11 | Premier Marshal's Linkmail Leggings (274212) | 122.0 |  |  | 13.0 | 135.0 | 128.2 | 135.0 | 129.7 | 125.3 | 122.6 | 119.0 | top |  |
| 12 | Beaststalker's Pants (16678) | 101.2 |  |  | 5.4 | 106.6 | 86.8 | 106.6 | 107.8 | 104.0 | 111.0 | 134.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Warstrife Leggings (11821) | 86.3 |  |  |  | 86.3 | 74.1 | 86.3 | 120.5 | 94.2 | 112.9 | 131.3 | top |  |
| 14 | Leggings of Forgotten Duty (278248) | 106.0 |  |  |  | 106.0 | 95.3 | 106.0 | 131.2 | 93.6 | 118.4 | 121.1 | top |  |
| 15 | Spiritcaller Leggings (280954) | 121.5 |  |  | 2.6 | 124.2 | 118.8 | 124.2 | 121.0 | 117.6 | 114.2 | 111.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Masterwork Legplates of Agility (10273, suffix 371) | 89.8 |  |  |  | 89.8 | 68.5 | 89.8 | 91.7 | 85.5 | 94.9 | 123.2 | top |  |
| 17 | Spearfisher's Waders (287031) | 82.7 |  |  |  | 82.7 | 69.1 | 82.7 | 103.4 | 94.0 | 99.5 | 122.8 | top |  |
| 18 | Savage Gladiator Leggings (11728) | 102.5 |  |  | 3.0 | 105.5 | 88.7 | 105.5 | 102.3 | 97.2 | 103.9 | 120.3 | top |  |
| 19 | Tristam Legguards (12964) | 88.7 |  |  |  | 88.7 | 82.9 | 88.7 | 118.3 | 103.3 | 106.1 | 119.9 | top, guide |  |
| 20 | Mercurial Legguards of Agility (10162, suffix 370) | 87.7 |  |  |  | 87.7 | 67.0 | 87.7 | 89.5 | 83.5 | 92.5 | 119.8 | top |  |
| 21 | Triumphant Legplates of Agility (15685, suffix 370) | 87.7 |  |  |  | 87.7 | 67.0 | 87.7 | 89.5 | 83.5 | 92.5 | 119.8 | top |  |
| 22 | Leggings of Freedom and Sorrow (270115) | 87.7 |  |  |  | 87.7 | 70.4 | 87.7 | 102.4 | 80.7 | 102.1 | 119.5 | top |  |
| 23 | Spiritcaller Kilt (280960) | 118.2 |  |  | 1.1 | 119.3 | 112.8 | 119.3 | 111.9 | 111.0 | 108.5 | 104.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Spiritcaller Pants (280947) | 117.3 |  |  | 0.7 | 118.0 | 112.6 | 118.0 | 115.3 | 113.7 | 108.1 | 103.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 26 | Leggings of Destruction (18524) | 109.4 |  |  |  | 109.4 | 95.8 | 109.4 | 109.3 | 103.7 | 105.8 | 117.6 | top, guide |  |
| 29 | Kaldorei Resistance Leggings (278511) | 114.8 |  |  |  | 114.8 | 102.6 | 114.8 | 109.9 | 106.8 | 109.9 | 116.1 | top |  |
| 30 | Overgrowth Leggings (279516) | 104.4 |  |  |  | 104.4 | 115.0 | 104.4 | 97.3 | 96.3 | 94.7 | 90.3 | top |  |
| 32 | Shadowcraft Pants (16709) | 78.3 |  |  | 5.4 | 83.7 | 64.7 | 83.7 | 84.7 | 81.3 | 88.9 | 112.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Leggings of Ancient Council (278443) | 110.2 |  |  |  | 110.2 | 106.5 | 110.2 | 109.0 | 104.6 | 100.3 | 97.4 | top |  |
| 37 | Bloodmail Legguards (14612) | 98.8 |  |  | 3.6 | 102.4 | 90.0 | 102.4 | 99.3 | 96.3 | 99.8 | 108.7 | set partner |  |
| 38 | Spiritcaller Leggings (273932) | 105.9 |  |  | 2.6 | 108.5 | 103.8 | 108.5 | 106.1 | 102.7 | 99.7 | 97.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 45 | Legguards of Bitter Cold (278611) | 102.6 |  |  |  | 102.6 | 98.5 | 102.6 | 100.6 | 97.2 | 94.8 | 91.2 | top |  |
| 46 | Kilt of Eternal Devotion (278967) | 102.3 |  |  |  | 102.3 | 98.9 | 102.3 | 101.1 | 99.9 | 94.6 | 89.5 | top |  |
| 48 | Spiritcaller Kilt (276538) | 101.0 |  |  | 1.1 | 102.1 | 96.5 | 102.1 | 95.8 | 95.1 | 92.9 | 89.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 49 | Spiritcaller Pants (273936) | 100.7 |  |  | 0.7 | 101.4 | 96.9 | 101.4 | 99.6 | 98.0 | 92.9 | 89.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Kilt of The Five Thunders (227005) | 82.1 |  |  | 5.4 | 87.5 | 100.0 | 87.5 | 82.8 | 82.8 | 80.3 | 75.9 | top |  |
| 59 | Legplates of The Five Thunders (227020) | 92.0 |  |  | 5.4 | 97.4 | 92.8 | 97.4 | 91.9 | 90.9 | 90.0 | 85.8 | set partner |  |
| 76 | Leggings of The Five Thunders (227012) | 81.8 |  |  | 5.4 | 87.2 | 83.2 | 87.2 | 82.6 | 83.2 | 80.2 | 75.1 | set partner |  |
| 102 | Kilt of Elements (16668) | 70.6 |  |  | 5.5 | 76.1 | 74.9 | 76.1 | 72.2 | 74.1 | 71.0 | 66.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Defias Enforcer's Legguards (276746) | 51.0 |  |  |  | 51.0 | 53.3 | 51.0 | 53.1 | 49.3 | 55.9 | 75.9 | unvalued: set not in the sim |  |
| 114 | Stormshroud Pants (15057) | 38.9 |  |  | 0.9 | 39.8 | 40.2 | 39.8 | 70.0 | 57.1 | 55.0 | 66.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 122 | Cadaverous Leggings (14638) | 58.5 |  |  | 1.0 | 59.4 | 55.6 | 59.4 | 66.9 | 61.2 | 62.4 | 66.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Wildheart Kilt (16719) | 53.6 |  |  | 7.2 | 60.8 | 58.4 | 60.8 | 58.1 | 59.5 | 57.9 | 54.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Leggings (16687) | 34.7 |  |  | 5.5 | 40.2 | 53.5 | 40.2 | 38.9 | 41.7 | 39.1 | 35.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Dreadmist Leggings (16699) | 39.8 |  |  | 5.5 | 45.3 | 43.7 | 45.3 | 43.4 | 46.2 | 43.7 | 40.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Devout Skirt (16694) | 35.0 |  |  | 5.5 | 40.5 | 39.3 | 40.5 | 39.3 | 42.4 | 39.6 | 35.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | The Postmaster's Trousers (13389) | 38.1 |  |  | 2.5 | 40.6 | 39.3 | 40.6 | 39.2 | 42.0 | 39.5 | 36.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (49 of 1682 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pulsewalker Boots (278919) | 102.0 |  |  |  | 102.0 | 83.4 | 102.0 | 105.0 | 97.3 | 103.5 | 127.2 | top, current | yes |
| 2 | Boots of Emerald Lightning (278444) | 102.4 |  |  |  | 102.4 | 103.8 | 102.4 | 102.0 | 98.2 | 104.2 | 123.4 | top |  |
| 3 | Boots of Hidden Tracks (278503) | 83.4 |  |  |  | 83.4 | 61.0 | 83.4 | 85.0 | 79.5 | 90.0 | 120.0 | top |  |
| 4 | Stillwater Striders (278930) | 86.9 |  |  |  | 86.9 | 67.6 | 86.9 | 91.1 | 84.1 | 91.5 | 118.1 | top |  |
| 5 | Ash Covered Boots (18716) | 66.5 |  |  |  | 66.5 | 53.6 | 66.5 | 95.4 | 77.7 | 90.2 | 114.3 | top |  |
| 6 | Drudge Boots (21532) | 94.9 |  |  |  | 94.9 | 78.4 | 94.9 | 92.8 | 89.1 | 94.3 | 112.5 | top |  |
| 7 | Beaststalker's Boots (16675) | 81.4 |  |  | 5.4 | 86.8 | 69.9 | 86.8 | 86.5 | 81.9 | 88.7 | 108.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 83.6 |  |  |  | 83.6 | 67.1 | 83.6 | 86.3 | 80.0 | 85.8 | 107.1 | top |  |
| 9 | Highlander's Chain Greaves (20050) | 85.7 |  |  | 4.5 | 90.2 | 76.2 | 90.2 | 87.8 | 84.2 | 88.8 | 101.9 | top, guide |  |
| 10 | Premier Knight-Champion's Scalemail Boots (274198) | 88.4 |  |  | 13.0 | 101.5 | 97.2 | 101.5 | 98.8 | 95.2 | 92.7 | 90.3 | top |  |
| 11 | Premier Knight-Champion's Flatmail Boots (274183) | 87.9 |  |  | 13.0 | 101.0 | 95.8 | 101.0 | 94.5 | 92.9 | 92.7 | 89.5 | top |  |
| 12 | Highlander's Mail Greaves (20051) | 85.7 |  |  | 3.5 | 89.2 | 75.2 | 89.2 | 86.8 | 83.2 | 87.8 | 100.9 | top |  |
| 13 | Wind Dancer Boots (13260) | 61.7 |  |  |  | 61.7 | 51.9 | 61.7 | 85.8 | 76.0 | 80.1 | 100.7 | top |  |
| 14 | Timmy's Galoshes (13402) | 82.4 |  |  |  | 82.4 | 67.3 | 82.4 | 81.7 | 78.0 | 83.4 | 99.6 | top, guide |  |
| 15 | Premier Knight-Champion's Linkmail Boots (274206) | 83.7 |  |  | 13.0 | 96.7 | 91.5 | 96.7 | 90.4 | 89.1 | 88.2 | 84.8 | top |  |
| 16 | Swiftdart Battleboots (13284) | 79.7 |  |  |  | 79.7 | 65.3 | 79.7 | 78.8 | 75.4 | 80.5 | 95.7 | top, guide |  |
| 17 | Savage Gladiator Greaves (11731) | 79.2 |  |  | 3.0 | 82.2 | 68.7 | 82.2 | 80.2 | 76.1 | 81.5 | 95.3 | top, guide |  |
| 18 | Ashleaf Treads (278409) | 81.9 |  |  |  | 81.9 | 93.4 | 81.9 | 92.4 | 72.6 | 89.4 | 89.7 | top |  |
| 19 | Fleetfoot Greaves (11627) | 72.0 |  |  |  | 72.0 | 57.1 | 72.0 | 72.3 | 68.5 | 74.4 | 92.2 | top |  |
| 20 | Mongoose Boots (18506) | 64.1 |  |  |  | 64.1 | 46.9 | 64.1 | 65.3 | 61.1 | 69.1 | 92.1 | top |  |
| 21 | Spiritcaller Treads (280953) | 89.4 |  |  | 2.6 | 92.0 | 88.9 | 92.0 | 91.2 | 88.1 | 85.0 | 83.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Windreaver Greaves (13967) | 69.7 |  |  |  | 69.7 | 71.0 | 69.7 | 70.8 | 66.6 | 72.7 | 91.6 | top |  |
| 23 | Masterwork Boots of Agility (10270, suffix 363) | 67.3 |  |  |  | 67.3 | 51.8 | 67.3 | 68.6 | 64.0 | 70.7 | 91.1 | top |  |
| 24 | Triumphant Sabatons of Agility (15678, suffix 363) | 67.3 |  |  |  | 67.3 | 51.8 | 67.3 | 68.6 | 64.0 | 70.7 | 91.1 | top |  |
| 25 | Shadowcraft Boots (16711) | 60.4 |  |  | 5.4 | 65.8 | 54.9 | 65.8 | 66.8 | 62.8 | 70.1 | 91.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Spiritcaller Boots (280959) | 88.5 |  |  | 1.1 | 89.6 | 84.9 | 89.6 | 84.1 | 83.1 | 81.3 | 78.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 28 | Octoclaw Chain Boots (280017) | 81.8 |  |  |  | 81.8 | 70.5 | 81.8 | 79.0 | 76.5 | 79.4 | 87.8 | top |  |
| 35 | Spiritcaller Greaves (280945) | 84.1 |  |  | 0.7 | 84.8 | 80.2 | 84.8 | 80.0 | 80.2 | 77.3 | 73.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 37 | Highlander's Leather Boots (20052) | 69.7 |  |  | 4.5 | 74.2 | 62.7 | 74.2 | 71.7 | 68.3 | 72.6 | 83.6 | set partner |  |
| 38 | Summitrider Footpads (278274) | 55.5 |  |  |  | 55.5 | 83.5 | 55.5 | 52.0 | 53.2 | 51.5 | 48.2 | top |  |
| 40 | Bloodmail Boots (14616) | 70.5 |  |  | 3.6 | 74.1 | 81.9 | 74.1 | 71.8 | 69.5 | 71.7 | 77.4 | top |  |
| 42 | Flickerstep Treads (278937) | 81.1 |  |  |  | 81.1 | 77.0 | 81.1 | 76.5 | 75.7 | 74.9 | 71.1 | top |  |
| 43 | Spiritcaller Treads (273935) | 78.4 |  |  | 2.6 | 81.0 | 78.4 | 81.0 | 80.7 | 77.8 | 74.8 | 73.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 49 | Spiritcaller Boots (276541) | 77.1 |  |  | 1.1 | 78.2 | 74.1 | 78.2 | 73.3 | 72.5 | 70.9 | 68.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 51 | Treads of The Five Thunders (227023) | 71.9 |  |  | 5.4 | 77.3 | 73.9 | 77.3 | 73.2 | 73.0 | 71.8 | 68.0 | top |  |
| 52 | Snowrunners (278656) | 77.1 |  |  |  | 77.1 | 73.0 | 77.1 | 71.9 | 70.8 | 69.7 | 66.6 | top |  |
| 56 | Slippers of The Five Thunders (227007) | 69.7 |  |  | 5.4 | 75.1 | 72.2 | 75.1 | 71.4 | 72.0 | 69.7 | 65.7 | top |  |
| 65 | Spiritcaller Greaves (273939) | 73.0 |  |  | 0.7 | 73.7 | 69.7 | 73.7 | 69.4 | 69.6 | 67.1 | 64.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 66 | Highlander's Lizardhide Boots (20053) | 66.4 |  |  | 3.5 | 69.9 | 61.1 | 69.9 | 67.2 | 65.0 | 67.4 | 73.6 | set partner |  |
| 78 | Greaves of The Five Thunders (227015) | 63.2 |  |  | 5.4 | 68.6 | 65.8 | 68.6 | 65.5 | 67.0 | 63.9 | 59.0 | set partner |  |
| 81 | Boots of Elements (16670) | 55.8 |  |  | 5.5 | 61.4 | 54.3 | 61.4 | 61.0 | 60.0 | 60.9 | 67.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Cadaverous Walkers (14641) | 55.2 |  |  | 1.0 | 56.1 | 52.1 | 56.1 | 51.2 | 49.4 | 49.7 | 48.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Wildheart Boots (16715) | 35.5 |  |  | 7.2 | 42.6 | 41.0 | 42.6 | 40.9 | 42.4 | 40.4 | 37.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Defias Enforcer's Prowlers (287021) | 42.2 |  |  |  | 42.2 | 39.2 | 42.2 | 38.5 | 37.2 | 37.5 | 36.5 | unvalued: set not in the sim |  |
| 146 | Dreadmist Sandals (16704) | 36.3 |  |  | 5.5 | 41.9 | 39.6 | 41.9 | 39.0 | 40.0 | 39.1 | 37.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | The Postmaster's Treads (13391) | 35.3 |  |  | 2.5 | 37.7 | 35.8 | 37.7 | 35.7 | 37.0 | 35.8 | 33.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 165 | Magister's Boots (16682) | 25.6 |  |  | 5.5 | 31.1 | 30.5 | 31.1 | 30.5 | 32.9 | 30.7 | 28.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Devout Sandals (16691) | 25.4 |  |  | 5.5 | 30.9 | 29.9 | 30.9 | 29.9 | 32.0 | 30.0 | 27.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Stormcloth Boots (10039) | 27.6 |  |  |  | 27.6 | 26.3 | 27.6 | 25.2 | 24.9 | 25.1 | 24.6 | unvalued: set not in the sim |  |

## finger (45 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 26.0 |  |  |  | 26.0 | 18.7 | 26.0 | 59.5 | 41.4 | 54.0 | 74.1 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 609) | 35.7 |  |  |  | 35.7 | 26.4 | 35.7 | 44.1 | 33.5 | 45.1 | 56.3 | top |  |
| 2 | The Uncertain Circle (278945) | 52.8 |  |  |  | 52.8 | 37.5 | 52.8 | 58.6 | 47.8 | 48.5 | 71.2 | top, current | yes |
| 3 | Warden's Signet of Vigilance (275984) | 53.1 |  |  |  | 53.1 | 46.4 | 53.1 | 71.0 | 43.9 | 52.7 | 56.7 | top, current | yes |
| 4 | Nordrassil's Ward (279518) | 58.3 |  |  |  | 58.3 | 51.9 | 58.3 | 70.8 | 51.7 | 68.1 | 69.0 | top |  |
| 5 | Basaltus' Seal (278269) | 41.0 |  |  |  | 41.0 | 35.9 | 41.0 | 50.4 | 38.6 | 67.2 | 70.3 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 49.2 |  |  |  | 49.2 | 43.0 | 49.2 | 67.6 | 40.6 | 49.3 | 53.3 | top, guide |  |
| 7 | Tracker's Signet of Vigilance (275975) | 44.2 |  |  |  | 44.2 | 38.7 | 44.2 | 60.9 | 36.2 | 42.9 | 46.7 | top, guide |  |
| 8 | Prismatic Band of Eluding (12017, suffix 1772) | 17.8 |  |  |  | 17.8 | 11.6 | 17.8 | 43.4 | 34.1 | 39.2 | 59.4 | top |  |
| 9 | Jungle Ring of Eluding (12016, suffix 1770) | 16.4 |  |  |  | 16.4 | 10.8 | 16.4 | 41.7 | 32.7 | 37.4 | 56.5 | top |  |
| 10 | Ring of Awareness (272409) | 37.6 |  |  |  | 37.6 | 32.6 | 37.6 | 54.3 | 33.8 | 52.0 | 53.9 | top |  |
| 11 | Dark Iron Ring of Eluding (11945, suffix 1766) | 14.9 |  |  |  | 14.9 | 10.0 | 14.9 | 40.1 | 31.2 | 35.6 | 53.7 | top |  |
| 12 | Arctic Ring of Eluding (12014, suffix 1766) | 14.9 |  |  |  | 14.9 | 10.0 | 14.9 | 40.1 | 31.2 | 35.6 | 53.7 | top |  |
| 13 | Swamp Ring of Eluding (12015, suffix 1766) | 14.9 |  |  |  | 14.9 | 10.0 | 14.9 | 40.1 | 31.2 | 35.6 | 53.7 | top |  |
| 14 | Innervating Band (18701) | 33.4 |  |  |  | 33.4 | 22.4 | 33.4 | 34.4 | 32.2 | 37.7 | 53.2 | top |  |
| 15 | Ring of Root and Star (278506) | 41.9 |  |  |  | 41.9 | 37.4 | 41.9 | 52.8 | 33.9 | 34.4 | 37.6 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 36.6 |  |  |  | 36.6 | 32.1 | 36.6 | 52.0 | 29.6 | 34.2 | 37.9 | top |  |
| 17 | Gloomrunner's Ring (278426) | 35.6 |  |  |  | 35.6 | 49.8 | 35.6 | 35.7 | 33.6 | 38.6 | 51.9 | top |  |
| 18 | Cutthroat's Signet (272408) | 30.6 |  |  |  | 30.6 | 36.7 | 30.6 | 31.7 | 29.6 | 34.7 | 49.2 | top, guide |  |
| 19 | Jasper Link of Eluding (11978, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 20 | Peridot Circle of Eluding (11979, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 21 | Opal Ring of Eluding (11980, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 24 | Obsidian Band of Eluding (12004, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 25 | Granite Ring of Eluding (12005, suffix 1760) | 12.0 |  |  |  | 12.0 | 8.4 | 12.0 | 36.9 | 28.2 | 31.9 | 47.9 | top |  |
| 26 | Nighthunt Signet (278547) | 36.3 |  |  |  | 36.3 | 29.5 | 36.3 | 36.5 | 36.0 | 39.2 | 47.6 | top |  |
| 27 | Band of the Steadfast Hero (22331) | 35.0 |  |  |  | 35.0 | 30.5 | 35.0 | 47.3 | 31.2 | 45.5 | 46.9 | top |  |
| 28 | Ezra's Seal of Authenticity (276396) | 28.5 |  |  |  | 28.5 | 25.4 | 28.5 | 44.6 | 33.6 | 41.2 | 47.0 | top |  |
| 29 | Band of Fallen Ambition (280212) | 26.3 |  |  |  | 26.3 | 43.4 | 26.3 | 28.8 | 27.0 | 32.4 | 46.8 | top |  |
| 30 | Ring of Binding (18813) | 33.2 |  |  |  | 33.2 | 29.8 | 33.2 | 46.6 | 29.5 | 36.3 | 39.8 | top |  |
| 39 | Purified Loop (278927) | 33.8 |  |  |  | 33.8 | 29.6 | 33.8 | 44.2 | 31.1 | 42.7 | 43.3 | top |  |
| 40 | Myrmidon's Signet (2246) | 36.3 |  |  |  | 36.3 | 29.4 | 36.3 | 34.6 | 33.3 | 36.7 | 43.6 | top, guide |  |
| 41 | Signet of Darkhallow (278981) | 22.6 |  |  |  | 22.6 | 43.3 | 22.6 | 20.0 | 21.9 | 21.9 | 21.4 | top |  |
| 42 | Naglering (11669) | 34.5 | 0.4 |  |  | 35.0 | 31.0 | 35.0 | 42.9 | 30.9 | 40.8 | 41.5 | top |  |
| 44 | Ring of Demonic Potency (18315) | 29.8 |  |  |  | 29.8 | 25.5 | 29.8 | 42.4 | 26.3 | 40.3 | 41.8 | top |  |
| 46 | Warden's Signet of Ferocity (275981) | 25.3 |  |  |  | 25.3 | 39.7 | 25.3 | 22.9 | 22.4 | 22.9 | 22.6 | top |  |
| 47 | Don Julio's Band (19325) | 21.3 |  |  |  | 21.3 | 37.3 | 21.3 | 23.5 | 21.3 | 19.8 | 20.2 | top |  |
| 49 | Watcher's Signet of Ferocity (275976) | 21.9 |  |  |  | 21.9 | 36.5 | 21.9 | 19.8 | 19.4 | 19.8 | 19.6 | top |  |
| 50 | Ring of Last Light (278311) | 23.5 |  |  |  | 23.5 | 36.2 | 23.5 | 25.7 | 23.5 | 22.4 | 22.8 | top |  |
| 52 | Ring of Protection (15855) | 35.6 |  |  |  | 35.6 | 33.1 | 35.6 | 32.5 | 31.1 | 31.1 | 30.0 | top |  |
| 53 | Ouroboros Ring (260216) | 35.4 |  |  |  | 35.4 | 32.8 | 35.4 | 32.2 | 31.1 | 31.6 | 30.7 | top |  |
| 54 | Band of the Bound Wyrm (278395) | 15.1 |  |  |  | 15.1 | 35.4 | 15.1 | 13.6 | 13.6 | 13.8 | 13.7 | top |  |
| 56 | Band of Flesh (13373) | 33.7 |  |  |  | 33.7 | 29.2 | 33.7 | 31.1 | 30.0 | 31.7 | 34.2 | top |  |
| 58 | Tracker's Signet of Ferocity (275972) | 18.3 |  |  |  | 18.3 | 33.1 | 18.3 | 16.5 | 16.2 | 16.5 | 16.3 | top |  |
| 112 | The Postmaster's Seal (13392) | 12.8 |  |  | 2.5 | 15.3 | 15.1 | 15.3 | 14.8 | 16.4 | 15.3 | 14.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (53 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 25.0 |  |  |  | 25.0 | 21.5 | 25.0 | 65.1 | 39.4 | 56.4 | 69.8 | top |  |
| 2 | Stormpike Insignia Rank 6 (17904) | 9.6 |  |  |  | 9.6 | 8.7 | 9.6 | 57.5 | 41.5 | 45.4 | 67.1 | top, guide: unmodelled use |  |
| 3 | The Lion Horn of Stormwind (14557) | 19.2 | 26.9 |  |  | 46.1 | 42.9 | 46.1 | 62.5 | 44.5 | 60.1 | 62.0 | top | yes |
| 4 | Defender's Grip Stabilizer (272440) | 31.2 | 2.5 |  |  | 33.7 | 28.4 | 33.7 | 60.3 | 31.1 | 56.3 | 59.5 | top, guide |  |
| 5 | Seed of Eternity (278208) | 37.0 |  |  |  | 37.0 | 31.5 | 37.0 | 55.7 | 32.9 | 52.8 | 55.0 | top, current | yes |
| 6 | Arena Grand Master (19024) | 4.8 | 6.6 |  |  | 11.4 | 11.0 | 11.4 | 35.4 | 27.4 | 29.4 | 40.2 | top |  |
| 7 | Darkmoon Card: Heroism (19287) | 0.0 | 40.1 |  |  | 40.1 | 40.1 | 40.1 | 40.1 | 40.1 | 40.1 | 40.1 | top |  |
| 8 | Mark of Tyranny (13966) | 4.8 | 0.5 |  |  | 5.3 | 4.8 | 5.3 | 29.2 | 21.2 | 23.2 | 34.0 | top, guide |  |
| 9 | Smotts' Compass (4130) | 4.8 |  |  |  | 4.8 | 4.3 | 4.8 | 28.8 | 20.8 | 22.7 | 33.5 | top |  |
| 10 | Stormpike Insignia Rank 3 (17901) | 4.8 |  |  |  | 4.8 | 4.3 | 4.8 | 28.8 | 20.8 | 22.7 | 33.5 | top, unvalued: unmodelled use |  |
| 11 | Stormpike Insignia Rank 4 (17902) | 4.8 |  |  |  | 4.8 | 4.3 | 4.8 | 28.8 | 20.8 | 22.7 | 33.5 | top, unvalued: unmodelled use |  |
| 12 | Stormpike Insignia Rank 5 (17903) | 4.8 |  |  |  | 4.8 | 4.3 | 4.8 | 28.8 | 20.8 | 22.7 | 33.5 | top, unvalued: unmodelled use |  |
| 13 | Vigilance Charm (18370) | 3.8 | 28.2 |  |  | 32.0 | 32.0 | 32.0 | 32.0 | 32.0 | 32.4 | 32.3 | top, current |  |
| 14 | Fingerbreaker Stamp (276743) | 14.4 |  |  |  | 14.4 | 12.0 | 14.4 | 26.7 | 13.2 | 24.9 | 26.3 | top |  |
| 15 | Prism of Duality (278304) | 0.0 | 2.9 |  |  | 2.9 | 22.5 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top |  |
| 16 | Adaptive Combat Assistant (272437) | 10.2 | 6.8 |  |  | 17.1 | 16.3 | 17.1 | 22.3 | 12.8 | 4.7 | 7.3 | top |  |
| 17 | Talisman of Arathor (20071) | 15.5 | 6.3 |  |  | 21.8 | 20.1 | 21.8 | 19.8 | 19.4 | 19.9 | 19.7 | top |  |
| 18 | The Hanging Thread (278939) | 21.3 |  |  |  | 21.3 | 20.2 | 21.3 | 18.6 | 18.9 | 18.8 | 19.2 | top |  |
| 19 | Everlook Pathcarver (274759) | 14.5 | 6.1 |  |  | 20.6 | 19.2 | 20.6 | 20.5 | 20.9 | 19.3 | 21.3 | top |  |
| 20 | Demon's Blood (10779) | 12.9 |  |  |  | 12.9 | 11.5 | 12.9 | 20.0 | 11.6 | 19.0 | 20.5 | top |  |
| 21 | Force of Will (11810) | 9.6 | 2.3 |  |  | 11.9 | 10.3 | 11.9 | 20.1 | 11.1 | 18.9 | 19.8 | top |  |
| 22 | Blackhand's Breadth (13965) | 6.0 | 9.8 |  |  | 15.8 | 16.8 | 15.8 | 19.7 | 17.7 | 15.8 | 16.5 | top |  |
| 23 | Smolderweb's Eye (13213) | 3.6 |  |  |  | 3.6 | 19.6 | 3.6 | 3.6 | 3.7 | 3.3 | 3.8 | top |  |
| 24 | Scalding Flamehoof (280074) | 13.7 |  |  |  | 13.7 | 10.8 | 13.7 | 14.1 | 14.3 | 15.4 | 18.8 | top |  |
| 25 | Talisman of Arathor (21117) | 12.9 | 5.1 |  |  | 18.1 | 16.6 | 18.1 | 16.4 | 16.1 | 16.5 | 16.3 | top |  |
| 26 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 17.9 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 27 | Cannonball Runner (13382) | 0.0 | 9.7 |  |  | 9.7 | 17.8 | 9.7 | 9.7 | 9.7 | 9.7 | 9.7 | top |  |
| 28 | Chained Essence of Eranikus (10455) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | 17.1 | top, guide |  |
| 29 | Volunteer's Lucky Seal (271906) | 16.8 |  |  |  | 16.8 | 15.3 | 16.8 | 14.7 | 14.9 | 14.7 | 15.1 | top |  |
| 31 | Wild God's Favor (278487) | 14.5 |  |  |  | 14.5 | 13.1 | 14.5 | 14.5 | 14.8 | 13.3 | 15.3 | top |  |
| 32 | Wild God's Blessing (291869) | 14.5 |  |  |  | 14.5 | 13.1 | 14.5 | 14.5 | 14.8 | 13.3 | 15.3 | top |  |
| 34 | Cleansed Vilebranch Medallion (270275) | 2.4 |  |  |  | 2.4 | 13.8 | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | top |  |
| 36 | Enriched Seal (271903) | 13.2 |  |  |  | 13.2 | 12.0 | 13.2 | 11.9 | 12.6 | 12.3 | 11.1 | top |  |
| 52 | Heart of Noxxion (17744) | 8.7 |  |  |  | 8.7 | 7.9 | 8.7 | 8.7 | 8.9 | 8.0 | 9.2 | unvalued: unmodelled use |  |
| 69 | Ultra-Flash Shadow Reflector (18639) | 4.4 |  |  |  | 4.4 | 4.7 | 4.4 | 2.9 | 3.8 | 3.2 | 4.0 | unvalued: unmodelled use |  |
| 90 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 118 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 602 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 213.4 |  |  | 213.4 | 213.4 | 213.4 | 213.4 | 213.4 | 213.4 | 213.4 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 31.9 | 21.1 | 95.3 |  | 148.3 | 138.0 | 148.3 | 149.2 | 147.1 | 152.3 | 166.7 | top |  |
| 3 | Premier Grand Marshal's Handaxe (272839) | 24.7 |  | 112.3 |  | 136.9 | 135.6 | 136.9 | 136.5 | 135.2 | 134.7 | 134.8 | top |  |
| 4 | Premier Grand Marshal's Right Hand Blade (272844) | 24.7 |  | 112.3 |  | 136.9 | 135.6 | 136.9 | 136.5 | 135.2 | 134.7 | 134.8 | top |  |
| 5 | Premier Grand Marshal's Punisher (272847) | 24.7 |  | 112.3 |  | 136.9 | 135.6 | 136.9 | 136.5 | 135.2 | 134.7 | 134.8 | top |  |
| 6 | Deathbringer (17068) | 0.0 | 16.4 | 115.9 |  | 132.3 | 132.3 | 132.3 | 132.3 | 132.3 | 132.3 | 132.3 | top |  |
| 7 | Stormwraith's Talon (278220) | 36.1 |  | 89.5 |  | 125.6 | 119.9 | 125.6 | 131.9 | 120.4 | 113.8 | 122.8 | top |  |
| 8 | Edge of Obsession (278670) | 28.0 |  | 81.7 |  | 109.7 | 99.8 | 109.7 | 111.1 | 109.1 | 114.1 | 128.6 | top |  |
| 9 | Deepscar Knucklebreaker (278555) | 12.5 |  | 110.8 |  | 123.4 | 123.3 | 123.4 | 124.5 | 123.4 | 122.6 | 122.8 | top |  |
| 10 | Dreadmire Hatchet (278227) | 13.6 |  | 110.0 |  | 123.5 | 122.6 | 123.5 | 122.4 | 122.2 | 122.9 | 122.7 | top |  |
| 11 | Deceit (228162) | 16.5 |  | 78.0 |  | 94.4 | 92.7 | 94.4 | 116.8 | 108.6 | 110.9 | 121.5 | top |  |
| 12 | Bandalar's Grasp (278209) | 38.7 |  | 63.1 |  | 101.8 | 120.8 | 101.8 | 99.8 | 101.2 | 100.9 | 100.8 | top |  |
| 13 | Greenhammer (279261) | 27.1 |  | 82.7 |  | 109.8 | 119.2 | 109.8 | 109.1 | 107.7 | 111.0 | 119.1 | top, guide |  |
| 14 | Ironfoe (11684) | 0.0 | 43.9 | 75.2 |  | 119.1 | 119.1 | 119.1 | 119.1 | 119.1 | 119.1 | 119.1 | top, guide |  |
| 15 | Bone Slicing Hatchet (18737) | 25.3 |  | 72.5 |  | 97.8 | 88.7 | 97.8 | 99.2 | 97.3 | 102.0 | 115.4 | top |  |
| 16 | Beastbreaker (278222) | 12.1 |  | 99.2 |  | 111.3 | 110.4 | 111.3 | 110.2 | 109.9 | 110.2 | 110.0 | top |  |
| 17 | Bagh Nakh (250618) | 25.3 |  | 66.2 |  | 91.5 | 82.4 | 91.5 | 92.9 | 91.0 | 95.7 | 109.1 | top |  |
| 18 | The Tangleclaw (278668) | 46.9 |  | 57.8 |  | 104.6 | 107.5 | 104.6 | 101.3 | 104.5 | 104.0 | 103.7 | top |  |
| 19 | Riftbite (278665) | 0.0 |  | 107.5 |  | 107.5 | 107.5 | 107.5 | 107.5 | 107.5 | 107.5 | 107.5 | top |  |
| 20 | Well Balanced Axe (18347) | 27.6 |  | 64.7 |  | 92.3 | 83.9 | 92.3 | 92.7 | 90.9 | 95.1 | 106.4 | top |  |
| 21 | Premier Grand Marshal's Warhammer (272857) | 39.4 |  | 66.2 |  | 105.6 | 105.1 | 105.6 | 103.3 | 105.3 | 104.5 | 102.9 | top |  |
| 22 | Secare'alas, Edge of Shattering Skies (278461) | 10.4 | 11.0 | 62.6 |  | 84.0 | 104.0 | 84.0 | 82.6 | 82.4 | 82.7 | 82.5 | top |  |
| 23 | Eskhandar's Right Claw (18203) | 0.0 | 12.8 | 87.7 | 2.2 | 102.7 | 102.7 | 102.7 | 102.7 | 102.7 | 102.7 | 102.7 | top |  |
| 24 | Guerrilla's Jagged Mace (271936) | 18.5 |  | 82.8 |  | 101.3 | 99.5 | 101.3 | 99.1 | 98.8 | 99.2 | 99.0 | top |  |
| 25 | Timeworn Mace (18376) | 24.9 |  | 75.2 |  | 100.0 | 98.1 | 100.0 | 97.7 | 97.0 | 97.6 | 97.0 | top |  |
| 60 | Hand of Edward the Odd (2243) | 32.5 | 0.3 | 40.6 |  | 73.4 | 75.7 | 73.4 | 73.6 | 77.3 | 75.1 | 73.2 | guide |  |
| 65 | Fist of Stone (17733) | 14.2 |  | 61.3 |  | 75.5 | 74.1 | 75.5 | 73.8 | 74.0 | 74.0 | 73.4 | unvalued: unmodelled chance on hit |  |
| 70 | Demonfork (12621) | 0.0 |  | 73.0 |  | 73.0 | 73.0 | 73.0 | 73.0 | 73.0 | 73.0 | 73.0 | unvalued: unmodelled chance on hit |  |
| 78 | Hurd Smasher (13198) | 0.0 |  | 71.6 |  | 71.6 | 71.6 | 71.6 | 71.6 | 71.6 | 71.6 | 71.6 | unvalued: unmodelled chance on hit |  |
| 96 | Masterwork Stormhammer (12794) | 0.0 | 5.0 | 62.4 |  | 67.4 | 67.4 | 67.4 | 67.4 | 67.4 | 67.4 | 67.4 | guide |  |
| 102 | Fist of Stone (17943) | 6.4 |  | 59.7 |  | 66.1 | 65.8 | 66.1 | 65.7 | 65.4 | 65.3 | 65.1 | unvalued: unmodelled chance on hit |  |
| 114 | Serenity (12781) | 0.0 |  | 61.5 |  | 61.5 | 61.5 | 61.5 | 61.5 | 61.5 | 61.5 | 61.5 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of the Damned (10804) | 4.8 |  | 49.2 |  | 54.0 | 53.2 | 54.0 | 58.1 | 53.6 | 57.5 | 58.0 | unvalued: unmodelled chance on hit |  |
| 147 | Keris of Zul'Serak (12582) | 0.0 | 0.3 | 44.7 |  | 45.0 | 45.0 | 45.0 | 45.0 | 45.0 | 45.0 | 45.0 | guide |  |
| 157 | Julie's Dagger (6660) | 0.0 |  | 38.3 |  | 38.3 | 38.3 | 38.3 | 38.3 | 38.3 | 38.3 | 38.3 | unvalued: unmodelled chance on hit |  |
| 175 | Enchanted Azsharite Felbane Dagger (10697) | 3.0 |  | 14.9 |  | 18.0 | 18.1 | 18.0 | 18.1 | 18.0 | 18.0 | 18.0 | unvalued: unmodelled use |  |

## offhand (58 of 2057 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 466.6 |  |  |  | 466.6 | 437.7 | 466.6 | 452.2 | 418.2 | 461.6 | 451.0 | top, top shield, current | yes |
| 2 | Barrow Bastion (278992) | 447.6 |  |  |  | 447.6 | 419.5 | 447.6 | 454.5 | 418.1 | 456.5 | 457.9 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 454.3 |  |  |  | 454.3 | 445.7 | 454.3 | 424.2 | 409.6 | 436.5 | 423.1 | top, top shield |  |
| 4 | Premier Grand Marshal's Barricade (278468) | 449.5 |  |  |  | 449.5 | 423.9 | 449.5 | 419.0 | 404.5 | 431.1 | 417.9 | top, top shield |  |
| 5 | Premier Grand Marshal's Aegis (272838) | 448.0 |  |  |  | 448.0 | 422.1 | 448.0 | 416.9 | 401.3 | 429.1 | 416.7 | top, top shield |  |
| 6 | Evergreen Shield (279262) | 430.9 |  |  |  | 430.9 | 407.6 | 430.9 | 405.3 | 388.4 | 412.0 | 400.8 | top, top shield, guide |  |
| 7 | The Immovable Object (19321) | 395.1 |  |  |  | 395.1 | 371.8 | 395.1 | 367.5 | 355.8 | 397.1 | 388.3 | top, top shield |  |
| 8 | Masterwork Shield of Blocking (10271, suffix 1678) | 315.0 |  |  |  | 315.0 | 309.6 | 315.0 | 324.8 | 296.2 | 350.6 | 388.9 | top, top shield |  |
| 9 | Hyperion Shield of Blocking (10367, suffix 1678) | 315.0 |  |  |  | 315.0 | 309.6 | 315.0 | 324.8 | 296.2 | 350.6 | 388.9 | top, top shield |  |
| 10 | Exalted Shield of Blocking (14982, suffix 1677) | 315.0 |  |  |  | 315.0 | 309.6 | 315.0 | 324.8 | 296.2 | 350.6 | 388.9 | top, top shield |  |
| 11 | Barrier Shield (18499) | 343.5 |  |  |  | 343.5 | 329.8 | 343.5 | 335.7 | 316.7 | 371.1 | 387.0 | top, top shield |  |
| 12 | Draconian Deflector (12602) | 383.7 |  |  |  | 383.7 | 359.2 | 383.7 | 379.7 | 344.4 | 387.0 | 379.3 | top, top shield |  |
| 13 | Mercurial Guard of Blocking (10158, suffix 1678) | 310.2 |  |  |  | 310.2 | 305.0 | 310.2 | 320.4 | 291.8 | 345.7 | 384.0 | top |  |
| 14 | Bloodfur Bulwark (280063) | 344.7 |  |  |  | 344.7 | 330.5 | 344.7 | 336.1 | 316.4 | 365.1 | 380.4 | top |  |
| 15 | Darrowshire Strongguard (14002) | 380.3 |  |  |  | 380.3 | 356.9 | 380.3 | 365.8 | 341.9 | 374.0 | 366.2 | top, top shield |  |
| 16 | Skullflame Shield (1168) | 369.3 | 3.2 |  |  | 372.5 | 352.3 | 372.5 | 347.3 | 334.4 | 356.7 | 346.6 | top, top shield, guide |  |
| 17 | Husk of Nerub'enkan (13529) | 368.8 |  |  |  | 368.8 | 346.6 | 368.8 | 348.5 | 331.6 | 356.4 | 348.5 | top |  |
| 18 | Sacred Protector (16998) | 367.9 |  |  |  | 367.9 | 346.8 | 367.9 | 342.9 | 331.0 | 353.1 | 342.2 | top |  |
| 19 | Raptorscale Bulwark (280014) | 365.9 |  |  |  | 365.9 | 345.6 | 365.9 | 356.9 | 339.8 | 363.2 | 361.0 | top, top shield |  |
| 20 | Draconian Aegis of the Legion (22336) | 365.4 |  |  |  | 365.4 | 345.3 | 365.4 | 340.7 | 328.2 | 351.2 | 341.2 | top |  |
| 21 | Intricately Runed Shield (18696) | 361.4 |  |  |  | 361.4 | 340.6 | 361.4 | 336.7 | 326.1 | 364.8 | 356.8 | top |  |
| 22 | Rattlecage Buckler (14528) | 361.3 |  |  |  | 361.3 | 341.6 | 361.3 | 337.2 | 326.1 | 347.5 | 336.9 | top |  |
| 23 | Antique Bulwark (281637) | 360.6 |  |  |  | 360.6 | 337.5 | 360.6 | 353.2 | 323.1 | 359.6 | 352.0 | top |  |
| 24 | Argent Defender (13243) | 359.6 |  |  |  | 359.6 | 338.9 | 359.6 | 334.8 | 322.0 | 344.7 | 334.7 | top |  |
| 25 | Demon Guard of Blocking (10366, suffix 1675) | 308.4 |  |  |  | 308.4 | 300.4 | 308.4 | 311.1 | 287.0 | 332.1 | 358.8 | top |  |
| 26 | Dreadguard's Protector (18756) | 358.6 |  |  |  | 358.6 | 338.9 | 358.6 | 334.9 | 322.4 | 345.4 | 335.3 | top |  |
| 27 | Avalanchion's Stony Hide (18673) | 357.7 |  |  |  | 357.7 | 336.5 | 357.7 | 332.5 | 321.0 | 351.7 | 343.0 | top |  |
| 30 | Petrified Bark Shield (18352) | 351.3 |  |  |  | 351.3 | 331.1 | 351.3 | 328.3 | 318.3 | 356.0 | 349.4 | top |  |
| 31 | Heroic Guard of Blocking (15887, suffix 1676) | 303.9 |  |  |  | 303.9 | 296.2 | 303.9 | 306.9 | 283.0 | 328.2 | 355.0 | top |  |
| 33 | Garrett Family Crest (13083) | 353.9 |  |  |  | 353.9 | 332.1 | 353.9 | 332.7 | 321.8 | 344.0 | 337.8 | top |  |
| 34 | Observer's Shield (18485) | 353.6 |  |  |  | 353.6 | 350.2 | 353.6 | 330.5 | 319.3 | 340.2 | 329.3 | top |  |
| 36 | Crest of Supremacy (10835) | 348.4 |  |  |  | 348.4 | 324.2 | 348.4 | 338.0 | 315.1 | 346.7 | 344.5 | top |  |
| 92 | High Councillor's Scepter of Agility (15941, suffix 358) | 23.2 |  |  |  | 23.2 | 12.8 | 23.2 | 26.0 | 23.8 | 29.3 | 46.0 | top held |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 30.2 |  |  |  | 30.2 | 21.5 | 30.2 | 30.2 | 28.4 | 32.6 | 43.9 | top held |  |
| 93 | Master's Rod of Agility (15942, suffix 358) | 23.2 |  |  |  | 23.2 | 12.8 | 23.2 | 26.0 | 23.8 | 29.3 | 46.0 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 30.2 |  |  |  | 30.2 | 21.5 | 30.2 | 30.2 | 28.4 | 32.6 | 43.9 | top held |  |
| 94 | Eternal Rod of Agility (15989, suffix 358) | 23.2 |  |  |  | 23.2 | 12.8 | 23.2 | 26.0 | 23.8 | 29.3 | 46.0 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 30.2 |  |  |  | 30.2 | 21.5 | 30.2 | 30.2 | 28.4 | 32.6 | 43.9 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 21.7 |  |  |  | 21.7 | 12.0 | 21.7 | 24.3 | 22.3 | 27.5 | 43.1 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 27.4 |  |  |  | 27.4 | 19.5 | 27.4 | 27.5 | 25.8 | 29.7 | 39.9 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 21.7 |  |  |  | 21.7 | 12.0 | 21.7 | 24.3 | 22.3 | 27.5 | 43.1 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 27.4 |  |  |  | 27.4 | 19.5 | 27.4 | 27.5 | 25.8 | 29.7 | 39.9 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 21.7 |  |  |  | 21.7 | 12.0 | 21.7 | 24.3 | 22.3 | 27.5 | 43.1 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 27.4 |  |  |  | 27.4 | 19.5 | 27.4 | 27.5 | 25.8 | 29.7 | 39.9 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 21.7 |  |  |  | 21.7 | 12.0 | 21.7 | 24.3 | 22.3 | 27.5 | 43.1 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 20.3 |  |  |  | 20.3 | 11.2 | 20.3 | 22.7 | 20.8 | 25.7 | 40.3 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 20.3 |  |  |  | 20.3 | 11.2 | 20.3 | 22.7 | 20.8 | 25.7 | 40.3 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 20.3 |  |  |  | 20.3 | 11.2 | 20.3 | 22.7 | 20.8 | 25.7 | 40.3 | top held |  |
| 103 | Ancient Cornerstone Grimoire (17067) | 21.4 | 16.7 |  |  | 38.1 | 37.8 | 38.1 | 37.5 | 39.7 | 38.3 | 36.5 | top held |  |
| 104 | Tome of Knowledge (13385) | 27.5 |  |  |  | 27.5 | 21.3 | 27.5 | 27.9 | 27.4 | 30.2 | 37.7 | top held |  |
| 107 | Book of the Dead (13353) | 15.1 | 17.4 |  |  | 32.5 | 31.9 | 32.5 | 32.3 | 34.6 | 33.0 | 30.9 | top held |  |
| 111 | Premier Grand Marshal's Tome of Power (278158) | 33.1 |  |  |  | 33.1 | 30.9 | 33.1 | 30.3 | 31.2 | 31.0 | 29.7 | top held |  |
| 113 | Despair's End (278405) | 27.0 |  |  |  | 27.0 | 25.3 | 27.0 | 25.0 | 26.0 | 25.6 | 24.3 | top held |  |
| 114 | Insurgent's Manifesto (271932) | 26.7 |  |  |  | 26.7 | 24.6 | 26.7 | 24.1 | 24.4 | 24.5 | 23.7 | top held |  |
| 115 | Premier Grand Marshal's Tome of Restoration (278157) | 21.2 |  |  |  | 21.2 | 20.2 | 21.2 | 20.2 | 22.4 | 20.9 | 18.8 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 12.9 |  |  |  | 12.9 | 11.5 | 12.9 | 11.2 | 11.0 | 11.3 | 11.1 | unvalued: unmodelled use |  |
| 157 | Testament of Hope (13315) | 1.9 |  |  |  | 1.9 | 2.2 | 1.9 | 2.1 | 2.7 | 2.2 | 1.8 | unvalued: unmodelled use |  |
| 166 | Lapidis Tankard of Tidesippe (4696) | -20.1 |  |  |  | -20.1 | -9.8 | -20.1 | -21.8 | -17.6 | -24.6 | -41.8 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

